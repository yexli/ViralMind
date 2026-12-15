package creative

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/product"
	"viralmind/internal/retrieval"
	"viralmind/internal/store/sqlite"
)

type Service struct {
	db       *sqlite.DB
	products *product.Service
	search   *retrieval.SearchService
	models   *model.Service

	Emit func(event string, payload any)

	rootCtx    context.Context
	rootCancel context.CancelFunc
	closing    atomic.Bool
	mu         sync.Mutex
	active     map[string]context.CancelFunc
	wg         sync.WaitGroup
}

func NewService(db *sqlite.DB, products *product.Service, search *retrieval.SearchService, models *model.Service) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	return &Service{db: db, products: products, search: search, models: models, rootCtx: ctx, rootCancel: cancel, active: map[string]context.CancelFunc{}}
}

func chatNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func (s *Service) emit(event string, payload any) {
	if s.Emit != nil {
		s.Emit(event, payload)
	}
}

func cleanOneLine(v string, max int) string {
	v = strings.Join(strings.Fields(strings.TrimSpace(v)), " ")
	r := []rune(v)
	if len(r) > max {
		return string(r[:max])
	}
	return v
}

// RecoverInterrupted turns leftovers from a previous process into honest,
// non-publishable interrupted records. No partial output becomes a version.
func (s *Service) RecoverInterrupted(ctx context.Context) (int, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE turns SET state='interrupted',error='应用上次退出时生成中断，未完成内容未写入正式版本。',error_code='INTERRUPTED',updated_at=? WHERE state IN ('queued','streaming')`, chatNow())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (s *Service) Close(ctx context.Context) error {
	if s.closing.CompareAndSwap(false, true) {
		s.rootCancel()
	}
	done := make(chan struct{})
	go func() { s.wg.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Service) CreateSession(ctx context.Context, productID string) (domain.SessionDetail, error) {
	productID = strings.TrimSpace(productID)
	if _, err := s.products.Get(ctx, productID); err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.SessionDetail{}, ae
		}
		return domain.SessionDetail{}, domain.ErrWrap(domain.CodeInternal, "无法读取所选产品。", err)
	}
	id := uuid.NewString()
	now := chatNow()
	if err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO sessions(id,title,product_id,created_at,updated_at) VALUES(?,'',?,?,?)`, id, productID, now, now)
		return err
	}); err != nil {
		return domain.SessionDetail{}, err
	}
	return s.GetSession(ctx, id)
}

func (s *Service) sessionSummary(ctx context.Context, id string) (domain.SessionSummary, error) {
	var x domain.SessionSummary
	err := s.db.QueryRowContext(ctx, `SELECT s.id,s.title,s.product_id,p.name,s.created_at,s.updated_at FROM sessions s JOIN products p ON p.id=s.product_id WHERE s.id=?`, id).Scan(&x.ID, &x.Title, &x.ProductID, &x.ProductName, &x.CreatedAt, &x.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return x, domain.Err(domain.CodeNotFound, "会话不存在。")
	}
	if err != nil {
		return x, err
	}
	if strings.TrimSpace(x.Title) == "" {
		x.Title = "新创意"
	}
	_ = s.db.QueryRowContext(ctx, `SELECT count(*) FROM turns WHERE session_id=?`, id).Scan(&x.TurnCount)
	var last string
	_ = s.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT content FROM messages WHERE session_id=? ORDER BY created_at DESC, rowid DESC LIMIT 1),(SELECT user_text FROM turns WHERE session_id=? ORDER BY created_at DESC, rowid DESC LIMIT 1),'')`, id, id).Scan(&last)
	x.LastPreview = cleanOneLine(last, 90)
	return x, nil
}

func (s *Service) ListSessions(ctx context.Context) ([]domain.SessionSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM sessions ORDER BY updated_at DESC, created_at DESC`)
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
	out := make([]domain.SessionSummary, 0, len(ids))
	for _, id := range ids {
		x, err := s.sessionSummary(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, nil
}

func (s *Service) RenameSession(ctx context.Context, id, title string) error {
	title = cleanOneLine(title, 100)
	if title == "" {
		title = "新创意"
	}
	res, err := s.db.ExecContext(ctx, `UPDATE sessions SET title=?,updated_at=? WHERE id=?`, title, chatNow(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return domain.Err(domain.CodeNotFound, "会话不存在。")
	}
	return nil
}

func (s *Service) GetSession(ctx context.Context, id string) (domain.SessionDetail, error) {
	sum, err := s.sessionSummary(ctx, id)
	if err != nil {
		return domain.SessionDetail{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM turns WHERE session_id=? ORDER BY created_at ASC, rowid ASC`, id)
	if err != nil {
		return domain.SessionDetail{}, err
	}
	var turnIDs []string
	for rows.Next() {
		var tid string
		if err := rows.Scan(&tid); err != nil {
			rows.Close()
			return domain.SessionDetail{}, err
		}
		turnIDs = append(turnIDs, tid)
	}
	if err := rows.Close(); err != nil {
		return domain.SessionDetail{}, err
	}
	detail := domain.SessionDetail{Session: sum, Turns: []domain.TurnView{}, Pins: []domain.SessionPinView{}}
	if detail.Pins, err = s.GetPins(ctx, id); err != nil {
		return domain.SessionDetail{}, err
	}
	for _, tid := range turnIDs {
		tv, err := s.GetTurn(ctx, tid)
		if err != nil {
			return domain.SessionDetail{}, err
		}
		detail.Turns = append(detail.Turns, tv)
	}
	return detail, nil
}

func (s *Service) GetTurn(ctx context.Context, id string) (domain.TurnView, error) {
	var tv domain.TurnView
	var factsJSON, briefJSON string
	var retry int
	err := s.db.QueryRowContext(ctx, `SELECT id,session_id,user_text,state,mode,effective_scope,strength_requested,strength_used,error,error_code,retryable,model,facts_snapshot,brief_json,created_at,updated_at FROM turns WHERE id=?`, id).Scan(&tv.ID, &tv.SessionID, &tv.UserText, &tv.State, &tv.Mode, &tv.Scope, &tv.StrengthRequested, &tv.StrengthUsed, &tv.Error, &tv.ErrorCode, &retry, &tv.Model, &factsJSON, &briefJSON, &tv.CreatedAt, &tv.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return tv, domain.Err(domain.CodeNotFound, "对话轮次不存在。")
	}
	if err != nil {
		return tv, err
	}
	tv.Retryable = retry != 0
	var snap domain.ProductSnapshot
	if json.Unmarshal([]byte(factsJSON), &snap) == nil {
		tv.FactsSnapshot = snap.Facts
	}
	if tv.FactsSnapshot == nil {
		tv.FactsSnapshot = []domain.ProductFact{}
	}
	_ = json.Unmarshal([]byte(briefJSON), &tv.Brief)
	_ = s.db.QueryRowContext(ctx, `SELECT content FROM messages WHERE turn_id=? AND role='assistant' ORDER BY created_at DESC, rowid DESC LIMIT 1`, id).Scan(&tv.Reply)
	tv.Creatives = []domain.CreativeVersionView{}
	crows, err := s.db.QueryContext(ctx, `SELECT id FROM creative_versions WHERE turn_id=? ORDER BY created_at ASC, version_no ASC`, id)
	if err != nil {
		return tv, err
	}
	var cids []string
	for crows.Next() {
		var cid string
		if err := crows.Scan(&cid); err != nil {
			crows.Close()
			return tv, err
		}
		cids = append(cids, cid)
	}
	if err := crows.Close(); err != nil {
		return tv, err
	}
	for _, cid := range cids {
		vv, err := s.GetVersion(ctx, cid)
		if err != nil {
			return tv, err
		}
		tv.Creatives = append(tv.Creatives, vv)
	}
	tv.References = []domain.TurnReferenceView{}
	rrows, err := s.db.QueryContext(ctx, `SELECT id,turn_id,source_kind,source_id,revision,title_snapshot,pinned,supplied,source_role,unused_reason,quote,chunk_id,start_rune,end_rune FROM turn_references WHERE turn_id=? ORDER BY created_at ASC, rowid ASC`, id)
	if err != nil {
		return tv, err
	}
	for rrows.Next() {
		var r domain.TurnReferenceView
		var pinned, supplied int
		if err := rrows.Scan(&r.ID, &r.TurnID, &r.SourceKind, &r.SourceID, &r.Revision, &r.Title, &pinned, &supplied, &r.SourceRole, &r.UnusedReason, &r.Quote, &r.ChunkID, &r.StartRune, &r.EndRune); err != nil {
			rrows.Close()
			return tv, err
		}
		r.Pinned = pinned != 0
		r.Supplied = supplied != 0
		r.Used = r.UnusedReason == ""
		tv.References = append(tv.References, r)
	}
	_ = rrows.Close()
	return tv, nil
}

func (s *Service) GetVersion(ctx context.Context, id string) (domain.CreativeVersionView, error) {
	var v domain.CreativeVersionView
	var outlineJSON string
	var saved int
	err := s.db.QueryRowContext(ctx, `SELECT id,creative_id,COALESCE(parent_version_id,''),version_no,turn_id,product_id,session_id,outline_json,user_instruction,model,status,saved,COALESCE(saved_at,''),created_at FROM creative_versions WHERE id=?`, id).Scan(&v.ID, &v.CreativeID, &v.ParentVersionID, &v.VersionNo, &v.TurnID, &v.ProductID, &v.SessionID, &outlineJSON, &v.UserInstruction, &v.Model, &v.Status, &saved, &v.SavedAt, &v.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return v, domain.Err(domain.CodeNotFound, "创意版本不存在。")
	}
	if err != nil {
		return v, err
	}
	v.Saved = saved != 0
	if err := json.Unmarshal([]byte(outlineJSON), &v.Outline); err != nil {
		return v, domain.ErrWrap(domain.CodeInternal, "创意版本数据损坏。", err)
	}
	v.Evidence = []domain.EvidenceRef{}
	rows, err := s.db.QueryContext(ctx, `SELECT id,evidence_type,source_id,revision,chunk_id,excerpt_hash,source_role,field,purpose,start_rune,end_rune,quote,source_title,source_url FROM evidence_refs WHERE owner_kind='creative_version' AND owner_id=? ORDER BY created_at,id`, id)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var e domain.EvidenceRef
		if err := rows.Scan(&e.ID, &e.EvidenceType, &e.SourceID, &e.Revision, &e.ChunkID, &e.ExcerptHash, &e.SourceRole, &e.Field, &e.Purpose, &e.StartRune, &e.EndRune, &e.Quote, &e.SourceTitle, &e.SourceURL); err != nil {
			return v, err
		}
		v.Evidence = append(v.Evidence, e)
	}
	return v, rows.Err()
}

func (s *Service) GetVersionEvidence(ctx context.Context, id string) (domain.CreativeVersionView, error) {
	return s.GetVersion(ctx, id)
}

// ListCreativeVersions lists immutable versions (newest first) for archive, saved
// and creative-history views. Filtering happens in SQL + case-insensitive contains.
func (s *Service) ListCreativeVersions(ctx context.Context, f domain.CreativeListFilter) ([]domain.CreativeVersionView, error) {
	q := `SELECT v.id FROM creative_versions v JOIN creatives c ON c.id=v.creative_id WHERE v.status='succeeded'`
	var args []any
	if f.ProductID != "" {
		q += ` AND v.product_id=?`
		args = append(args, f.ProductID)
	}
	if f.SessionID != "" {
		q += ` AND v.session_id=?`
		args = append(args, f.SessionID)
	}
	if f.SavedOnly {
		q += ` AND v.saved=1`
	}
	q += ` ORDER BY v.created_at DESC, v.rowid DESC`
	rows, err := s.db.QueryContext(ctx, q, args...)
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
	out := make([]domain.CreativeVersionView, 0, len(ids))
	query := strings.ToLower(strings.TrimSpace(f.Query))
	for _, id := range ids {
		v, err := s.GetVersion(ctx, id)
		if err != nil {
			return nil, err
		}
		if query != "" {
			hay := strings.ToLower(v.Outline.Title + " " + v.Outline.Type + " " + strings.Join(v.Outline.Tags, " ") + " " + v.UserInstruction)
			if !strings.Contains(hay, query) {
				continue
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Service) SetVersionSaved(ctx context.Context, id string, saved bool) (domain.CreativeVersionView, error) {
	savedAt := ""
	if saved {
		savedAt = chatNow()
	}
	n := 0
	if saved {
		n = 1
	}
	res, err := s.db.ExecContext(ctx, `UPDATE creative_versions SET saved=?,saved_at=? WHERE id=?`, n, savedAt, id)
	if err != nil {
		return domain.CreativeVersionView{}, err
	}
	if r, _ := res.RowsAffected(); r != 1 {
		return domain.CreativeVersionView{}, domain.Err(domain.CodeNotFound, "创意版本不存在。")
	}
	return s.GetVersion(ctx, id)
}

func (s *Service) ListCreativeFamilies(ctx context.Context, productID string, limit int) ([]domain.CreativeVersionView, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	f := domain.CreativeListFilter{ProductID: productID}
	all, err := s.ListCreativeVersions(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]domain.CreativeVersionView, 0)
	seen := map[string]bool{}
	for _, v := range all {
		if seen[v.CreativeID] {
			continue
		}
		seen[v.CreativeID] = true
		out = append(out, v)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
