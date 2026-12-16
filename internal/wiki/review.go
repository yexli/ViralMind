package wiki

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/store/sqlite"
	"viralmind/internal/tasks"
)

type ReviewService struct {
	db       *sqlite.DB
	analysis *AnalysisService
	models   *model.Service
	tasks    *tasks.Store
	worker   *tasks.Engine
}

func NewReviewService(db *sqlite.DB, analysis *AnalysisService, models *model.Service, taskStore *tasks.Store) *ReviewService {
	return &ReviewService{db: db, analysis: analysis, models: models, tasks: taskStore}
}

// SetTaskWorker wires the running Engine so pause/resume/cancel reach the active
// handler (the Store-only methods can set flags but cannot interrupt a claim).
func (s *ReviewService) SetTaskWorker(e *tasks.Engine) { s.worker = e }

func (s *ReviewService) pauseTask(ctx context.Context, id string) error {
	if s.worker != nil {
		return s.worker.PauseJob(ctx, id)
	}
	return s.tasks.PauseJob(ctx, id)
}

func (s *ReviewService) resumeTask(ctx context.Context, id string) error {
	if s.worker != nil {
		return s.worker.ResumeJob(ctx, id)
	}
	return s.tasks.ResumeJob(ctx, id)
}

func (s *ReviewService) cancelTask(ctx context.Context, id string) error {
	if s.worker != nil {
		return s.worker.CancelJob(ctx, id)
	}
	return s.tasks.CancelJob(ctx, id)
}

type reviewCase struct {
	ID, Title, RawSHA, ProductName string
	Revision                       int
}

func cleanScopeTags(in []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t == "" || seen[strings.ToLower(t)] {
			continue
		}
		seen[strings.ToLower(t)] = true
		out = append(out, t)
	}
	return out
}

func normalizeReviewScope(in domain.ReviewScopeRequest) domain.ReviewScopeRequest {
	in.ProductID = strings.TrimSpace(in.ProductID)
	in.ProductTags = cleanScopeTags(in.ProductTags)
	in.CaseTags = cleanScopeTags(in.CaseTags)
	in.Title = strings.TrimSpace(in.Title)
	if utf8.RuneCountInString(in.Title) > 100 {
		in.Title = string([]rune(in.Title)[:100])
	}
	return in
}

func (s *ReviewService) scopeCases(ctx context.Context, scope domain.ReviewScopeRequest) ([]reviewCase, error) {
	q := `SELECT c.id,c.current_revision,r.title,r.raw_sha256,p.name FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision JOIN products p ON p.id=c.product_id AND p.deleted_at IS NULL WHERE c.deleted_at IS NULL`
	args := []any{}
	if scope.ProductID != "" {
		q += ` AND c.product_id=?`
		args = append(args, scope.ProductID)
	}
	if len(scope.ProductTags) > 0 {
		q += ` AND EXISTS (SELECT 1 FROM product_tags pt JOIN tags tg ON tg.id=pt.tag_id WHERE pt.product_id=c.product_id AND lower(tg.display_name) IN (` + strings.TrimSuffix(strings.Repeat("?,", len(scope.ProductTags)), ",") + `))`
		for _, t := range scope.ProductTags {
			args = append(args, strings.ToLower(t))
		}
	}
	if len(scope.CaseTags) > 0 {
		q += ` AND EXISTS (SELECT 1 FROM case_revision_tags crt JOIN tags tg ON tg.id=crt.tag_id WHERE crt.case_id=c.id AND crt.revision=r.revision AND lower(tg.display_name) IN (` + strings.TrimSuffix(strings.Repeat("?,", len(scope.CaseTags)), ",") + `))`
		for _, t := range scope.CaseTags {
			args = append(args, strings.ToLower(t))
		}
	}
	q += ` ORDER BY c.updated_at DESC, c.id ASC`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []reviewCase
	for rows.Next() {
		var c reviewCase
		if err := rows.Scan(&c.ID, &c.Revision, &c.Title, &c.RawSHA, &c.ProductName); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *ReviewService) PreviewReview(ctx context.Context, scope domain.ReviewScopeRequest) (domain.ReviewPreview, error) {
	scope = normalizeReviewScope(scope)
	cases, err := s.scopeCases(ctx, scope)
	if err != nil {
		return domain.ReviewPreview{}, err
	}
	if scope.ProductID != "" {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM products WHERE id=? AND deleted_at IS NULL`, scope.ProductID).Scan(&n); err != nil {
			return domain.ReviewPreview{}, err
		}
		if n == 0 {
			return domain.ReviewPreview{}, domain.Err(domain.CodeNotFound, "产品不存在或已删除。")
		}
	}
	out := domain.ReviewPreview{Total: len(cases), Scope: scope, Samples: []domain.ReviewSample{}}
	for i, c := range cases {
		if i >= 5 {
			break
		}
		out.Samples = append(out.Samples, domain.ReviewSample{CaseID: c.ID, CaseRevision: c.Revision, Title: c.Title, ProductName: c.ProductName})
	}
	return out, nil
}

func defaultReviewTitle(scope domain.ReviewScopeRequest, n int) string {
	if scope.Title != "" {
		return scope.Title
	}
	return fmt.Sprintf("深度复盘 · %d 条案例", n)
}

func (s *ReviewService) StartReview(ctx context.Context, scope domain.ReviewScopeRequest) (domain.ReviewRunDetail, error) {
	scope = normalizeReviewScope(scope)
	cases, err := s.scopeCases(ctx, scope)
	if err != nil {
		return domain.ReviewRunDetail{}, err
	}
	if len(cases) == 0 {
		return domain.ReviewRunDetail{}, domain.Err(domain.CodeInvalid, "当前范围内没有可复盘的有效案例。")
	}
	if len(cases) > 10000 {
		return domain.ReviewRunDetail{}, domain.Err(domain.CodeInvalid, "复盘范围过大，请收窄范围。")
	}
	scopeJSON, _ := json.Marshal(scope)
	id := uuid.NewString()
	now := wikiNow()
	title := defaultReviewTitle(scope, len(cases))
	var jobID string
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO review_runs(id,title,scope_json,state,job_id,total,processed,failed,stale,report_json,error,stale_at,created_at,updated_at,completed_at) VALUES(?,?,?,'running','',?,0,0,0,'','','',?,?,'')`, id, title, string(scopeJSON), len(cases), now, now); err != nil {
			return err
		}
		for i, c := range cases {
			if _, err := tx.ExecContext(ctx, `INSERT INTO review_items(review_id,ordinal,case_id,case_revision,title_snapshot,raw_sha256,state,error,analysis_id,processed_at) VALUES(?,?,?,?,?,?,'pending','','','')`, id, i, c.ID, c.Revision, c.Title, c.RawSHA); err != nil {
				return err
			}
		}
		payload, _ := json.Marshal(map[string]any{"reviewId": id})
		var e error
		jobID, _, e = tasks.EnqueueTx(ctx, tx, "review", "review:"+id, string(payload), time.Time{})
		return e
	})
	if err != nil {
		return domain.ReviewRunDetail{}, err
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE review_runs SET job_id=? WHERE id=?`, jobID, id)
	return s.GetReview(ctx, id)
}

func (s *ReviewService) summaryFromRow(scan func(dest ...any) error) (domain.ReviewRunSummary, string, error) {
	var x domain.ReviewRunSummary
	var scopeJSON, jobID, reportJSON string
	var staleAt string
	err := scan(&x.ID, &x.Title, &scopeJSON, &x.State, &jobID, &x.Total, &x.Processed, &x.Failed, &x.Stale, &reportJSON, &x.Error, &staleAt, &x.CreatedAt, &x.UpdatedAt, &x.CompletedAt)
	if err != nil {
		return x, reportJSON, err
	}
	_ = json.Unmarshal([]byte(scopeJSON), &x.Scope)
	x.Pending = x.Total - x.Processed - x.Failed - x.Stale
	if x.Pending < 0 {
		x.Pending = 0
	}
	if x.Total > 0 {
		x.CoveragePercent = round1(float64(x.Processed) * 100 / float64(x.Total))
	}
	x.StaleAt = staleAt
	x.IsStale = staleAt != "" && x.State != "running"
	x.Complete = x.State == "completed" && !x.IsStale
	return x, reportJSON, nil
}

func (s *ReviewService) GetReview(ctx context.Context, id string) (domain.ReviewRunDetail, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id,title,scope_json,state,job_id,total,processed,failed,stale,report_json,error,stale_at,created_at,updated_at,completed_at FROM review_runs WHERE id=?`, id)
	sum, reportJSON, err := s.summaryFromRow(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ReviewRunDetail{}, domain.Err(domain.CodeNotFound, "复盘任务不存在。")
	}
	if err != nil {
		return domain.ReviewRunDetail{}, err
	}
	detail := domain.ReviewRunDetail{Summary: sum, Items: []domain.ReviewItemView{}}
	if reportJSON != "" {
		var r domain.ReviewReport
		if json.Unmarshal([]byte(reportJSON), &r) == nil {
			detail.Report = &r
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT ordinal,case_id,case_revision,title_snapshot,state,error,analysis_id,processed_at FROM review_items WHERE review_id=? ORDER BY ordinal`, id)
	if err != nil {
		return detail, err
	}
	defer rows.Close()
	for rows.Next() {
		var it domain.ReviewItemView
		if err := rows.Scan(&it.Ordinal, &it.CaseID, &it.CaseRevision, &it.Title, &it.State, &it.Error, &it.AnalysisID, &it.ProcessedAt); err != nil {
			return detail, err
		}
		detail.Items = append(detail.Items, it)
	}
	return detail, rows.Err()
}

func (s *ReviewService) ListReviews(ctx context.Context, limit int) ([]domain.ReviewRunSummary, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM review_runs ORDER BY created_at DESC,rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	out := []domain.ReviewRunSummary{}
	for _, id := range ids {
		var sum domain.ReviewRunSummary
		row := s.db.QueryRowContext(ctx, `SELECT id,title,scope_json,state,job_id,total,processed,failed,stale,report_json,error,stale_at,created_at,updated_at,completed_at FROM review_runs WHERE id=?`, id)
		sum, _, err = s.summaryFromRow(row.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, sum)
	}
	return out, nil
}

// MarkReviewCasesStaleTx appends an expiration marker after a source change; it
// never rewrites the stored report or the frozen item snapshot.
func MarkReviewCasesStaleTx(ctx context.Context, tx *sql.Tx, caseID string) error {
	_, err := tx.ExecContext(ctx, `UPDATE review_runs SET stale_at=? WHERE stale_at='' AND state IN ('completed','partial') AND EXISTS (SELECT 1 FROM review_items i WHERE i.review_id=review_runs.id AND i.case_id=?)`, wikiNow(), caseID)
	return err
}

var _ = utf8.RuneCountInString
