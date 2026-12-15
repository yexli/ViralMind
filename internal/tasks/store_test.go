package tasks

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"viralmind/internal/store/sqlite"
)

type testClock struct{ t time.Time }

func (c *testClock) Now() time.Time          { return c.t }
func (c *testClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestStore(t *testing.T) (*Store, *testClock) {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "viralmind.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	c := &testClock{t: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}
	s := NewStore(db, "test-owner")
	s.Now = c.Now
	s.Jitter = func(time.Duration) time.Duration { return 0 }
	return s, c
}

func mustEnqueue(t *testing.T, s *Store, kind, key string) string {
	t.Helper()
	id, created, err := s.Enqueue(context.Background(), kind, key, `{"x":1}`, time.Time{})
	if err != nil || !created {
		t.Fatalf("enqueue %s: created=%v err=%v", key, created, err)
	}
	return id
}

func mustClaim(t *testing.T, s *Store) *Job {
	t.Helper()
	j, err := s.Claim(context.Background(), nil)
	if err != nil || j == nil {
		t.Fatalf("claim: job=%v err=%v", j, err)
	}
	return j
}

func TestClaimLeaseExpiryCompleteAndIdempotency(t *testing.T) {
	ctx := context.Background()
	s, c := newTestStore(t)
	id, created, err := s.Enqueue(ctx, "analyze", "analyze:case-1:rev-1", `{"caseId":"c1"}`, time.Time{})
	if err != nil || !created {
		t.Fatalf("first enqueue: %v %v", created, err)
	}
	id2, created2, err := s.Enqueue(ctx, "analyze", "analyze:case-1:rev-1", `{"ignored":true}`, time.Time{})
	if err != nil || created2 || id2 != id {
		t.Fatalf("idempotent enqueue: id=%s created=%v err=%v", id2, created2, err)
	}
	if _, _, err := s.Enqueue(ctx, "analyze", "bad-json", "{", time.Time{}); err == nil {
		t.Fatal("invalid JSON payload accepted")
	}

	j, err := s.Claim(ctx, nil)
	if err != nil || j == nil {
		t.Fatalf("claim: %v %v", j, err)
	}
	if j.ID != id || j.State != "running" || j.Attempts != 1 || j.LeaseToken == "" || j.LeaseOwner != "test-owner" {
		t.Fatalf("bad claim: %+v", j)
	}
	if again, err := s.Claim(ctx, nil); err != nil || again != nil {
		t.Fatalf("second claim should be empty: %v %v", again, err)
	}
	if err := s.Heartbeat(ctx, id, j.LeaseToken); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	if err := s.Heartbeat(ctx, id, "wrong-token"); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("wrong token heartbeat = %v", err)
	}

	c.Advance(46 * time.Second)
	n, err := s.RecoverExpired(ctx)
	if err != nil || n != 1 {
		t.Fatalf("recover expired n=%d err=%v", n, err)
	}
	after, _ := s.Get(ctx, id)
	if after.State != "queued" || after.LeaseToken != "" || after.LeaseUntil != "" {
		t.Fatalf("not requeued after expiry: %+v", after)
	}
	j2 := mustClaim(t, s)
	if j2.Attempts != 2 || j2.LeaseToken == j.LeaseToken {
		t.Fatalf("new lease not fenced: %+v", j2)
	}
	if err := s.Complete(ctx, id, j.LeaseToken); !errors.Is(err, ErrLeaseLost) {
		t.Fatalf("stale token completion = %v", err)
	}
	if err := s.Complete(ctx, id, j2.LeaseToken); err != nil {
		t.Fatalf("complete: %v", err)
	}
	got, _ := s.Get(ctx, id)
	if got.State != "succeeded" {
		t.Fatalf("state after complete = %s", got.State)
	}
	if n, _ := s.RecoverExpired(ctx); n != 0 {
		t.Fatalf("succeeded job recovered: %d", n)
	}
}

func TestPauseResumeCancelAndRetry(t *testing.T) {
	ctx := context.Background()
	s, c := newTestStore(t)
	id := mustEnqueue(t, s, "review", "review:1")
	if err := s.PauseJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	if j, _ := s.Get(ctx, id); j.State != "paused" || !j.Paused || j.PauseReason == "" {
		t.Fatalf("pause queued: %+v", j)
	}
	if j, _ := s.Claim(ctx, nil); j != nil {
		t.Fatalf("claimed paused job: %+v", j)
	}
	if err := s.ResumeJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	j := mustClaim(t, s)
	if err := s.PauseJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	if j2, _ := s.Get(ctx, id); !j2.Paused {
		t.Fatal("running job was not flagged paused")
	}
	if err := s.Fail(ctx, id, j.LeaseToken, "operator pause", FailOptions{Retryable: true}); err != nil {
		t.Fatal(err)
	}
	if j3, _ := s.Get(ctx, id); j3.State != "paused" {
		t.Fatalf("fail after pause -> %s", j3.State)
	}
	if err := s.ResumeJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	j = mustClaim(t, s)
	if err := s.CancelJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	if jc, _ := s.Get(ctx, id); !jc.CancelRequested {
		t.Fatalf("running cancel not requested: %+v", jc)
	}
	if err := s.Complete(ctx, id, j.LeaseToken); !errors.Is(err, ErrCancelRequested) {
		t.Fatalf("complete after cancel = %v", err)
	}
	if err := s.Fail(ctx, id, j.LeaseToken, "cancelled", FailOptions{}); err != nil {
		t.Fatal(err)
	}
	if j4, _ := s.Get(ctx, id); j4.State != "cancelled" {
		t.Fatalf("state after cancel fail=%s", j4.State)
	}
	if err := s.RetryJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	if j5, _ := s.Get(ctx, id); j5.State != "queued" || j5.Attempts != 0 || j5.CancelRequested {
		t.Fatalf("retry reset wrong: %+v", j5)
	}
	if err := s.CancelJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	if j6, _ := s.Get(ctx, id); j6.State != "cancelled" {
		t.Fatalf("cancel queued: %s", j6.State)
	}
	_ = c
}

func TestRetryBackoffAuthPauseAndTerminalFailure(t *testing.T) {
	ctx := context.Background()
	s, c := newTestStore(t)
	id := mustEnqueue(t, s, "index", "index:1")
	j := mustClaim(t, s)
	if err := s.Fail(ctx, id, j.LeaseToken, "429 too many", FailOptions{Retryable: true, RetryAfter: 90 * time.Second}); err != nil {
		t.Fatal(err)
	}
	r, _ := s.Get(ctx, id)
	if r.State != "retry_wait" || r.NextRun != fmtTime(c.t.Add(90*time.Second)) {
		t.Fatalf("retry_wait wrong: %+v now=%s", r, fmtTime(c.t))
	}
	c.Advance(89 * time.Second)
	if x, _ := s.Claim(ctx, nil); x != nil {
		t.Fatal("claimed before Retry-After elapsed")
	}
	c.Advance(2 * time.Second)
	j = mustClaim(t, s)
	if j.Attempts != 2 {
		t.Fatalf("attempts=%d", j.Attempts)
	}
	if err := s.Fail(ctx, id, j.LeaseToken, "unauthorized", FailOptions{PauseReason: "auth_required"}); err != nil {
		t.Fatal(err)
	}
	p, _ := s.Get(ctx, id)
	if p.State != "paused" || p.PauseReason != "auth_required" {
		t.Fatalf("auth pause: %+v", p)
	}
	if x, _ := s.Claim(ctx, nil); x != nil {
		t.Fatal("claimed auth-paused job")
	}
	if err := s.ResumeJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		j = mustClaim(t, s)
		if err := s.Fail(ctx, id, j.LeaseToken, "network down", FailOptions{Retryable: true}); err != nil {
			t.Fatal(err)
		}
		c.Advance(10 * time.Minute)
	}
	f, _ := s.Get(ctx, id)
	if f.State != "failed" {
		t.Fatalf("exhausted job state=%s", f.State)
	}
	if err := s.RetryJob(ctx, id); err != nil {
		t.Fatal(err)
	}
	if j, _ := s.Get(ctx, id); j.State != "queued" || j.Attempts != 0 {
		t.Fatalf("retry reset: %+v", j)
	}
}

func TestRecoverOnStartupAndAtomicCompletion(t *testing.T) {
	ctx := context.Background()
	s, c := newTestStore(t)
	id := mustEnqueue(t, s, "rebuild", "rebuild:1")
	j := mustClaim(t, s)
	if n, err := s.RecoverOnStartup(ctx); err != nil || n != 1 {
		t.Fatalf("recover startup n=%d err=%v", n, err)
	}
	if r, _ := s.Get(ctx, id); r.State != "queued" || r.LeaseUntil != "" {
		t.Fatalf("startup recovery: %+v", r)
	}
	j = mustClaim(t, s)
	boom := errors.New("result write failed")
	if err := s.CompleteWith(ctx, id, j.LeaseToken, func(tx *sql.Tx) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("result error = %v", err)
	}
	if after, _ := s.Get(ctx, id); after.State != "running" {
		t.Fatalf("rolled back completion changed state: %s", after.State)
	}
	if err := s.CompleteWith(ctx, id, j.LeaseToken, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO settings(key,value,updated_at) VALUES('test.completed','yes',?)`, fmtTime(c.t))
		return err
	}); err != nil {
		t.Fatalf("atomic completion: %v", err)
	}
	var v string
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='test.completed'`).Scan(&v); err != nil || v != "yes" {
		t.Fatalf("result write missing: %v %q", err, v)
	}
}

func TestJobItemsCheckpoint(t *testing.T) {
	ctx := context.Background()
	s, _ := newTestStore(t)
	id := mustEnqueue(t, s, "analyze", "items:1")
	if err := s.AddItems(ctx, id, []string{"case-1", "case-2", "case-1"}); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListItems(ctx, id)
	if err != nil || len(items) != 2 {
		t.Fatalf("items=%v err=%v", items, err)
	}
	if err := s.UpdateItem(ctx, id, "case-1", "succeeded", "chunk=2", ""); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateItem(ctx, id, "missing", "failed", "", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing item err=%v", err)
	}
	if err := s.UpdateItem(ctx, id, "case-1", "bogus", "", ""); err == nil {
		t.Fatal("invalid item state accepted")
	}
	sum, err := s.ItemSummary(ctx, id)
	if err != nil || sum["pending"] != 1 || sum["succeeded"] != 1 {
		t.Fatalf("summary=%v err=%v", sum, err)
	}
}
