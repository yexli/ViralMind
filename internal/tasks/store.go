package tasks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/store/sqlite"
)

var (
	ErrNotFound     = errors.New("job not found")
	ErrLeaseLost    = errors.New("job lease lost")
	ErrInvalidState = errors.New("invalid job state")
)

const timeLayout = "2006-01-02T15:04:05.000000000Z"

func fmtTime(t time.Time) string { return t.UTC().Format(timeLayout) }

func parseTime(s string) time.Time { t, _ := time.Parse(time.RFC3339Nano, s); return t }

var validKinds = map[string]bool{"index": true, "analyze": true, "wiki_merge": true, "rebuild": true, "review": true}

// Job is the durable unit of background work. LeaseToken is an internal
// fencing token returned only to the claiming worker and copied into DTOs only
// when an operation needs it.
type Job struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	IdempotencyKey  string `json:"idempotencyKey"`
	PayloadJSON     string `json:"payloadJson"`
	State           string `json:"state"`
	Attempts        int    `json:"attempts"`
	MaxAttempts     int    `json:"maxAttempts"`
	LeaseOwner      string `json:"leaseOwner,omitempty"`
	LeaseToken      string `json:"leaseToken,omitempty"`
	LeaseUntil      string `json:"leaseUntil,omitempty"`
	NextRun         string `json:"nextRun"`
	LastError       string `json:"lastError,omitempty"`
	Paused          bool   `json:"paused"`
	PauseReason     string `json:"pauseReason,omitempty"`
	CancelRequested bool   `json:"cancelRequested"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

type JobItem struct {
	JobID      string `json:"jobId"`
	ItemKey    string `json:"itemKey"`
	State      string `json:"state"`
	Checkpoint string `json:"checkpoint"`
	Error      string `json:"error,omitempty"`
	UpdatedAt  string `json:"updatedAt"`
}

type Store struct {
	db       *sqlite.DB
	Owner    string
	LeaseTTL time.Duration
	Now      func() time.Time
	Jitter   func(time.Duration) time.Duration
}

func NewStore(db *sqlite.DB, owner string) *Store {
	if strings.TrimSpace(owner) == "" {
		owner = "worker"
	}
	return &Store{db: db, Owner: owner, LeaseTTL: 45 * time.Second, Now: time.Now, Jitter: defaultJitter}
}

func defaultJitter(d time.Duration) time.Duration {
	if d <= 0 {
		return 0
	}
	return time.Duration(rand.Int64N(int64(d/4) + 1))
}

const jobCols = `id,kind,idempotency_key,payload_json,state,attempts,max_attempts,lease_owner,lease_token,COALESCE(lease_until,''),next_run,last_error,paused,pause_reason,cancel_requested,created_at,updated_at`

type rowScanner interface{ Scan(dest ...any) error }

func scanJob(sc rowScanner) (*Job, error) {
	var j Job
	var paused, cancel int
	if err := sc.Scan(&j.ID, &j.Kind, &j.IdempotencyKey, &j.PayloadJSON, &j.State, &j.Attempts, &j.MaxAttempts, &j.LeaseOwner, &j.LeaseToken, &j.LeaseUntil, &j.NextRun, &j.LastError, &paused, &j.PauseReason, &cancel, &j.CreatedAt, &j.UpdatedAt); err != nil {
		return nil, err
	}
	j.Paused = paused != 0
	j.CancelRequested = cancel != 0
	return &j, nil
}

func (s *Store) now() time.Time { return s.Now().UTC() }

func (s *Store) nowStr() string { return fmtTime(s.now()) }

// Enqueue inserts a durable job once per idempotency key. Duplicate calls
// return the existing job id and created=false without resetting its state.
func (s *Store) Enqueue(ctx context.Context, kind, idempotencyKey, payloadJSON string, at time.Time) (string, bool, error) {
	if !validKinds[kind] {
		return "", false, fmt.Errorf("invalid job kind %q", kind)
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		return "", false, errors.New("idempotency key is required")
	}
	if strings.TrimSpace(payloadJSON) == "" {
		payloadJSON = "{}"
	}
	if !json.Valid([]byte(payloadJSON)) {
		return "", false, errors.New("payload is not valid JSON")
	}
	if at.IsZero() {
		at = s.now()
	}
	id := uuid.NewString()
	now := s.nowStr()
	created := false
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO jobs(id,kind,idempotency_key,payload_json,state,next_run,created_at,updated_at) VALUES(?,?,?,?,'queued',?,?,?) ON CONFLICT(idempotency_key) DO NOTHING`, id, kind, idempotencyKey, payloadJSON, fmtTime(at), now, now)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 1 {
			created = true
			return nil
		}
		return tx.QueryRowContext(ctx, `SELECT id FROM jobs WHERE idempotency_key=?`, idempotencyKey).Scan(&id)
	})
	if err != nil {
		return "", false, err
	}
	return id, created, nil
}

func (s *Store) Get(ctx context.Context, id string) (*Job, error) {
	j, err := scanJob(s.db.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return j, err
}

// Claim atomically leases the oldest runnable job. It returns (nil, nil) when
// no job is currently claimable.
func (s *Store) Claim(ctx context.Context, kinds []string) (*Job, error) {
	if s.LeaseTTL <= 0 {
		s.LeaseTTL = 45 * time.Second
	}
	now := s.now()
	q := `SELECT ` + jobCols + ` FROM jobs WHERE state IN ('queued','retry_wait') AND paused=0 AND cancel_requested=0 AND next_run<=? AND attempts<max_attempts`
	args := []any{fmtTime(now)}
	if len(kinds) > 0 {
		for _, k := range kinds {
			if !validKinds[k] {
				return nil, fmt.Errorf("invalid job kind %q", k)
			}
		}
		q += ` AND kind IN (?` + strings.Repeat(",?", len(kinds)-1) + `)`
		for _, k := range kinds {
			args = append(args, k)
		}
	}
	q += ` ORDER BY next_run,created_at,id LIMIT 1`
	var out *Job
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, q, args...))
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		token := uuid.NewString()
		until := fmtTime(s.now().Add(s.LeaseTTL))
		res, err := tx.ExecContext(ctx, `UPDATE jobs SET state='running',attempts=attempts+1,lease_owner=?,lease_token=?,lease_until=?,updated_at=? WHERE id=? AND state IN ('queued','retry_wait') AND paused=0 AND cancel_requested=0`, s.Owner, token, until, fmtTime(s.now()), j.ID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			return ErrLeaseLost
		}
		j.State = "running"
		j.Attempts++
		j.LeaseOwner = s.Owner
		j.LeaseToken = token
		j.LeaseUntil = until
		j.UpdatedAt = fmtTime(s.now())
		out = j
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) Heartbeat(ctx context.Context, id, token string) error {
	now := s.now()
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET lease_until=?,updated_at=? WHERE id=? AND state='running' AND lease_token=?`, fmtTime(now.Add(s.LeaseTTL)), fmtTime(now), id, token)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return ErrLeaseLost
	}
	return nil
}

// CompleteWith commits the job as succeeded together with optional result writes.
// The callback runs inside the same SQLite transaction as the CAS completion.
func (s *Store) CompleteWith(ctx context.Context, id, token string, result func(tx *sql.Tx) error) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE jobs SET state='succeeded',lease_owner='',lease_token='',lease_until=NULL,paused=0,pause_reason='',last_error='',updated_at=? WHERE id=? AND state='running' AND lease_token=? AND cancel_requested=0 AND paused=0`, s.nowStr(), id, token)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n != 1 {
			var cancel, paused int
			err2 := tx.QueryRowContext(ctx, `SELECT cancel_requested, paused FROM jobs WHERE id=? AND state='running' AND lease_token=?`, id, token).Scan(&cancel, &paused)
			if err2 == nil {
				if cancel != 0 {
					return ErrCancelRequested
				}
				if paused != 0 {
					return ErrJobPaused
				}
			}
			return ErrLeaseLost
		}
		if result != nil {
			return result(tx)
		}
		return nil
	})
}

func (s *Store) Complete(ctx context.Context, id, token string) error {
	return s.CompleteWith(ctx, id, token, nil)
}

var ErrCancelRequested = errors.New("job cancellation was requested")

// ErrJobPaused means a handler returned success after a pause request was persisted.
// The caller must settle the job as paused (via Fail), not overwrite the pause.
var ErrJobPaused = errors.New("job pause was requested")

type FailOptions struct {
	Retryable   bool
	RetryAfter  time.Duration
	PauseReason string
}

// Fail settles a failed attempt. Cancellation and pause flags take precedence.
// Retryable errors back off exponentially, or use server supplied Retry-After.
func (s *Store) Fail(ctx context.Context, id, token, message string, opts FailOptions) error {
	message = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(message, "\r", " "), "\n", " "))
	if utf8.RuneCountInString(message) > 500 {
		message = string([]rune(message)[:500])
	}
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if j.State != "running" || j.LeaseToken != token {
			if j.State == "cancelled" {
				return nil
			}
			return ErrLeaseLost
		}
		now := s.now()
		if j.CancelRequested {
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='cancelled',lease_owner='',lease_token='',lease_until=NULL,paused=0,pause_reason='',last_error=?,updated_at=? WHERE id=? AND lease_token=?`, message, fmtTime(now), id, token)
			return err
		}
		if j.Paused || opts.PauseReason != "" {
			reason := j.PauseReason
			if opts.PauseReason != "" {
				reason = opts.PauseReason
			}
			if reason == "" {
				reason = "user"
			}
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='paused',paused=1,pause_reason=?,lease_owner='',lease_token='',lease_until=NULL,attempts=0,last_error=?,updated_at=? WHERE id=? AND lease_token=?`, reason, message, fmtTime(now), id, token)
			return err
		}
		if opts.Retryable && j.Attempts < j.MaxAttempts {
			delay := opts.RetryAfter
			if delay <= 0 {
				delay = backoff(j.Attempts)
			}
			if s.Jitter != nil {
				delay += s.Jitter(delay)
			}
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='retry_wait',next_run=?,lease_owner='',lease_token='',lease_until=NULL,last_error=?,updated_at=? WHERE id=? AND lease_token=?`, fmtTime(now.Add(delay)), message, fmtTime(now), id, token)
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='failed',lease_owner='',lease_token='',lease_until=NULL,last_error=?,updated_at=? WHERE id=? AND lease_token=?`, message, fmtTime(now), id, token)
		return err
	})
}

func backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 9 {
		attempt = 9
	}
	d := time.Duration(1<<uint(attempt-1)) * time.Second
	if d > 5*time.Minute {
		d = 5 * time.Minute
	}
	return d
}

func (s *Store) PauseJob(ctx context.Context, id string) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if j.State == "paused" {
			return nil
		}
		switch j.State {
		case "running":
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET paused=1,pause_reason='user',updated_at=? WHERE id=?`, s.nowStr(), id)
			return err
		case "queued", "retry_wait":
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='paused',paused=1,pause_reason='user',lease_owner='',lease_token='',lease_until=NULL,updated_at=? WHERE id=?`, s.nowStr(), id)
			return err
		default:
			return ErrInvalidState
		}
	})
}

func (s *Store) ResumeJob(ctx context.Context, id string) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		now := s.nowStr()
		if j.State == "paused" {
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='queued',paused=0,pause_reason='',next_run=?,updated_at=? WHERE id=?`, now, now, id)
			return err
		}
		if j.State == "running" && j.Paused {
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET paused=0,pause_reason='',updated_at=? WHERE id=?`, now, id)
			return err
		}
		return ErrInvalidState
	})
}

func (s *Store) CancelJob(ctx context.Context, id string) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		now := s.nowStr()
		switch j.State {
		case "succeeded", "failed", "cancelled", "superseded":
			return nil
		case "running":
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET cancel_requested=1,paused=0,pause_reason='',updated_at=? WHERE id=?`, now, id)
			return err
		default:
			_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='cancelled',paused=0,pause_reason='',cancel_requested=1,lease_owner='',lease_token='',lease_until=NULL,updated_at=? WHERE id=?`, now, id)
			return err
		}
	})
}

func (s *Store) RetryJob(ctx context.Context, id string) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if j.State != "failed" && j.State != "cancelled" {
			return ErrInvalidState
		}
		now := s.nowStr()
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET state='queued',attempts=0,paused=0,pause_reason='',cancel_requested=0,lease_owner='',lease_token='',lease_until=NULL,last_error='',next_run=?,updated_at=? WHERE id=?`, now, now, id)
		return err
	})
}

func (s *Store) recover(ctx context.Context, all bool) (int, error) {
	count := 0
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		q := `SELECT id,cancel_requested,paused,attempts,max_attempts FROM jobs WHERE state='running'`
		args := []any{}
		if !all {
			q += ` AND lease_until IS NOT NULL AND lease_until<=?`
			args = append(args, fmtTime(s.now()))
		}
		rows, err := tx.QueryContext(ctx, q, args...)
		if err != nil {
			return err
		}
		type row struct {
			id                            string
			cancel, paused, attempts, max int
		}
		var list []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.cancel, &r.paused, &r.attempts, &r.max); err != nil {
				rows.Close()
				return err
			}
			list = append(list, r)
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			return err
		}
		for _, r := range list {
			state := "queued"
			if r.cancel != 0 {
				state = "cancelled"
			} else if r.paused != 0 {
				state = "paused"
			} else if r.attempts >= r.max {
				state = "failed"
			}
			_, err := tx.ExecContext(ctx, `UPDATE jobs SET state=?,lease_owner='',lease_token='',lease_until=NULL,last_error=CASE WHEN state='running' THEN ? ELSE last_error END,updated_at=? WHERE id=? AND state='running'`, state, "worker lease interrupted; requeued", s.nowStr(), r.id)
			if err != nil {
				return err
			}
			count++
		}
		return nil
	})
	return count, err
}

// RecoverExpired requeues jobs whose lease expired (crash, sleep, hung worker).
func (s *Store) RecoverExpired(ctx context.Context) (int, error) { return s.recover(ctx, false) }

// RecoverOnStartup runs after the single-instance lock is held and before a
// worker starts: no other worker from this app can still own a live lease, so
// every leftover running job is an interrupted attempt.
func (s *Store) RecoverOnStartup(ctx context.Context) (int, error) { return s.recover(ctx, true) }

// Release puts a running job back to a runnable/paused/cancelled state without
// consuming an attempt. The worker uses it on graceful shutdown so a restart
// resumes from the persisted checkpoints.
func (s *Store) Release(ctx context.Context, id, token, message string) error {
	message = strings.TrimSpace(message)
	if utf8.RuneCountInString(message) > 500 {
		message = string([]rune(message)[:500])
	}
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		j, err := scanJob(tx.QueryRowContext(ctx, `SELECT `+jobCols+` FROM jobs WHERE id=?`, id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if j.State != "running" || j.LeaseToken != token {
			return ErrLeaseLost
		}
		state := "queued"
		if j.CancelRequested {
			state = "cancelled"
		} else if j.Paused {
			state = "paused"
		}
		now := s.nowStr()
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET state=?,lease_owner='',lease_token='',lease_until=NULL,next_run=CASE WHEN ?='queued' THEN ? ELSE next_run END,attempts=CASE WHEN ?='queued' AND attempts>0 THEN attempts-1 ELSE attempts END,last_error=?,updated_at=? WHERE id=? AND lease_token=?`, state, state, now, state, message, now, id, token)
		return err
	})
}

func (s *Store) List(ctx context.Context, limit int) ([]Job, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+jobCols+` FROM jobs ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *j)
	}
	return out, rows.Err()
}

// Supersede settles a running job whose source revision was replaced. Its fenced
// lease token must still match; the result is not an error and never gets retried.
func (s *Store) Supersede(ctx context.Context, id, token, message string) error {
	message = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(message, "\r", " "), "\n", " "))
	if utf8.RuneCountInString(message) > 500 {
		message = string([]rune(message)[:500])
	}
	res, err := s.db.ExecContext(ctx, `UPDATE jobs SET state='superseded',lease_owner='',lease_token='',lease_until=NULL,last_error=?,updated_at=? WHERE id=? AND state='running' AND lease_token=?`, message, s.nowStr(), id, token)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrLeaseLost
	}
	return nil
}

// EnqueueTx inserts a job inside an existing transaction so source writes and the
// outbox row commit atomically. It mirrors Store.Enqueue validation.
func EnqueueTx(ctx context.Context, tx *sql.Tx, kind, idempotencyKey, payloadJSON string, at time.Time) (string, bool, error) {
	if !validKinds[kind] {
		return "", false, fmt.Errorf("invalid job kind %q", kind)
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		return "", false, errors.New("idempotency key is required")
	}
	if strings.TrimSpace(payloadJSON) == "" {
		payloadJSON = "{}"
	}
	if !json.Valid([]byte(payloadJSON)) {
		return "", false, errors.New("payload is not valid JSON")
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	id := uuid.NewString()
	now := fmtTime(time.Now().UTC())
	res, err := tx.ExecContext(ctx, `INSERT INTO jobs(id,kind,idempotency_key,payload_json,state,next_run,created_at,updated_at) VALUES(?,?,?,?,'queued',?,?,?) ON CONFLICT(idempotency_key) DO NOTHING`, id, kind, idempotencyKey, payloadJSON, fmtTime(at), now, now)
	if err != nil {
		return "", false, err
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return id, true, nil
	}
	if err := tx.QueryRowContext(ctx, `SELECT id FROM jobs WHERE idempotency_key=?`, idempotencyKey).Scan(&id); err != nil {
		return "", false, err
	}
	return id, false, nil
}

// AddItems registers idempotent checkpointed sub-work for a job.
func (s *Store) AddItems(ctx context.Context, jobID string, keys []string) error {
	return s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		now := s.nowStr()
		for _, k := range keys {
			k = strings.TrimSpace(k)
			if k == "" {
				return errors.New("item key is required")
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO job_items(job_id,item_key,state,updated_at) VALUES(?,?,'pending',?) ON CONFLICT(job_id,item_key) DO NOTHING`, jobID, k, now); err != nil {
				return err
			}
		}
		return nil
	})
}

var validItemStates = map[string]bool{"pending": true, "running": true, "succeeded": true, "retry_wait": true, "failed": true, "cancelled": true, "stale": true}

func (s *Store) UpdateItem(ctx context.Context, jobID, itemKey, state, checkpoint, errText string) error {
	if !validItemStates[state] {
		return fmt.Errorf("invalid item state %q", state)
	}
	res, err := s.db.ExecContext(ctx, `UPDATE job_items SET state=?,checkpoint=?,error=?,updated_at=? WHERE job_id=? AND item_key=?`, state, checkpoint, errText, s.nowStr(), jobID, itemKey)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListItems(ctx context.Context, jobID string) ([]JobItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT job_id,item_key,state,checkpoint,error,updated_at FROM job_items WHERE job_id=? ORDER BY item_key`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []JobItem
	for rows.Next() {
		var it JobItem
		if err := rows.Scan(&it.JobID, &it.ItemKey, &it.State, &it.Checkpoint, &it.Error, &it.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) ItemSummary(ctx context.Context, jobID string) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT state,count(*) FROM job_items WHERE job_id=? GROUP BY state`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rows.Err()
}
