package wiki

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/retrieval"
	"viralmind/internal/store/sqlite"
	"viralmind/internal/tasks"
)

type Service struct {
	db     *sqlite.DB
	models *model.Service
	search *retrieval.SearchService
	mu     sync.Mutex
}

func NewService(db *sqlite.DB, models *model.Service, search *retrieval.SearchService) *Service {
	return &Service{db: db, models: models, search: search}
}

const wikiTemplateVersion = "wiki-induction-v1"

func wikiNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func wikiPreview(v string) string {
	r := []rune(strings.TrimSpace(v))
	if len(r) > 160 {
		r = r[:160]
	}
	return string(r)
}

func normalizeWikiTopic(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(s)), " "))
}

func sha256Text(s string) string { x := sha256.Sum256([]byte(s)); return hex.EncodeToString(x[:]) }

func quoteRuneOffsets(raw, quote string) (int, int, bool) {
	i := strings.Index(raw, quote)
	if i < 0 {
		return 0, 0, false
	}
	s := utf8.RuneCountInString(raw[:i])
	return s, s + utf8.RuneCountInString(quote), true
}

func confidenceForSources(srcs []domain.WikiSourceItem) string {
	seen := map[string]bool{}
	for _, s := range srcs {
		seen[s.CaseID] = true
	}
	if len(seen) > 1 {
		return "multi_case_observation"
	}
	return "single_case"
}

func (s *Service) ListWiki(ctx context.Context, f domain.WikiFilter) ([]domain.WikiListItem, error) {
	listSQL := `SELECT p.id,p.title,p.category,p.state,p.current_revision,COALESCE(r.method,''),COALESCE(r.confidence_kind,''),p.created_at,p.updated_at FROM wiki_pages p LEFT JOIN wiki_revisions r ON r.wiki_id=p.id AND r.revision=p.current_revision`
	var listArgs []any
	if pid := strings.TrimSpace(f.ProductID); pid != "" {
		listSQL += ` WHERE EXISTS (SELECT 1 FROM wiki_sources ws JOIN cases c ON c.id=ws.case_id AND c.current_revision=ws.case_revision AND c.deleted_at IS NULL WHERE ws.wiki_id=p.id AND ws.revision=p.current_revision AND c.product_id=?)`
		listArgs = append(listArgs, pid)
	}
	listSQL += ` ORDER BY CASE p.state WHEN 'ready' THEN 0 WHEN 'stale' THEN 1 ELSE 2 END, p.updated_at DESC`
	rows, err := s.db.QueryContext(ctx, listSQL, listArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	state := strings.ToLower(strings.TrimSpace(f.State))
	category := strings.ToLower(strings.TrimSpace(f.Category))
	query := strings.ToLower(strings.TrimSpace(f.Query))
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	var all []domain.WikiListItem
	for rows.Next() {
		var x domain.WikiListItem
		if err := rows.Scan(&x.ID, &x.Title, &x.Category, &x.State, &x.CurrentRevision, &x.Method, &x.ConfidenceKind, &x.CreatedAt, &x.UpdatedAt); err != nil {
			return nil, err
		}
		if state != "" && state != "all" && x.State != state {
			continue
		}
		if category != "" && category != "all" && x.Category != category {
			continue
		}
		x.CategoryLabel = domain.ExperienceCategoryLabel(x.Category)
		x.Preview = wikiPreview(x.Method)
		if query != "" {
			hay := strings.ToLower(x.Title + " " + x.Method + " " + x.CategoryLabel)
			if !strings.Contains(hay, query) {
				continue
			}
		}
		all = append(all, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range all {
		_ = s.db.QueryRowContext(ctx, `SELECT count(DISTINCT case_id) FROM wiki_sources WHERE wiki_id=? AND revision=?`, all[i].ID, all[i].CurrentRevision).Scan(&all[i].SourceCount)
	}
	if f.Offset >= len(all) {
		return []domain.WikiListItem{}, nil
	}
	end := f.Offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[f.Offset:end], nil
}

type wikiRevisionRow struct {
	Title, Method, Conditions, Transfer, Limitations, ConfidenceKind, Model, TemplateVersion, CreatedAt string
	Revision                                                                                            int
	WikiID                                                                                              string
}

func scanWikiRevision(sc interface{ Scan(...any) error }) (wikiRevisionRow, error) {
	var r wikiRevisionRow
	err := sc.Scan(&r.WikiID, &r.Revision, &r.Title, &r.Method, &r.Conditions, &r.Transfer, &r.Limitations, &r.ConfidenceKind, &r.Model, &r.TemplateVersion, &r.CreatedAt)
	return r, err
}

func (s *Service) wikiRevisions(ctx context.Context, wikiID string) ([]domain.WikiRevisionSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,model,template_version,created_at FROM wiki_revisions WHERE wiki_id=? ORDER BY revision DESC`, wikiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.WikiRevisionSummary{}
	for rows.Next() {
		r, err := scanWikiRevision(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.WikiRevisionSummary{WikiID: r.WikiID, Revision: r.Revision, Title: r.Title, Method: r.Method, Conditions: r.Conditions, Transfer: r.Transfer, Limitations: r.Limitations, ConfidenceKind: r.ConfidenceKind, Model: r.Model, TemplateVersion: r.TemplateVersion, CreatedAt: r.CreatedAt})
	}
	return out, rows.Err()
}

func (s *Service) loadWikiSources(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, wikiID string, rev int) ([]domain.WikiSourceItem, error) {
	rows, err := q.QueryContext(ctx, `SELECT ws.ordinal,ws.case_id,COALESCE(cr.title,''),ws.case_revision,ws.start_rune,ws.end_rune,ws.excerpt_hash,ws.quote FROM wiki_sources ws LEFT JOIN case_revisions cr ON cr.case_id=ws.case_id AND cr.revision=ws.case_revision WHERE ws.wiki_id=? AND ws.revision=? ORDER BY ws.ordinal`, wikiID, rev)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.WikiSourceItem{}
	for rows.Next() {
		var x domain.WikiSourceItem
		if err := rows.Scan(&x.Ordinal, &x.CaseID, &x.CaseTitle, &x.CaseRevision, &x.StartRune, &x.EndRune, &x.ExcerptHash, &x.Quote); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Service) loadWikiLinks(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, wikiID string, rev int) ([]domain.WikiLinkItem, error) {
	rows, err := q.QueryContext(ctx, `SELECT l.target_wiki_id,p.title,target.current_revision,p.state,l.relation FROM wiki_links l JOIN wiki_pages p ON p.id=l.target_wiki_id JOIN wiki_pages target ON target.id=p.id WHERE l.wiki_id=? AND l.revision=? ORDER BY l.relation,p.title`, wikiID, rev)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.WikiLinkItem{}
	seen := map[string]bool{}
	for rows.Next() {
		var x domain.WikiLinkItem
		if err := rows.Scan(&x.TargetID, &x.TargetTitle, &x.TargetRevision, &x.TargetState, &x.Relation); err != nil {
			return nil, err
		}
		key := x.TargetID + "|" + x.Relation
		if !seen[key] {
			seen[key] = true
			out = append(out, x)
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// Include ready incoming conflict links so both sides of a disagreement are visible.
	ir, err := q.QueryContext(ctx, `SELECT l.wiki_id,p.title,p.current_revision,p.state,l.relation FROM wiki_links l JOIN wiki_pages p ON p.id=l.wiki_id JOIN wiki_revisions r ON r.wiki_id=l.wiki_id AND r.revision=l.revision WHERE l.target_wiki_id=? AND l.relation='conflicts' AND p.state='ready'`, wikiID)
	if err != nil {
		return out, nil
	}
	defer ir.Close()
	for ir.Next() {
		var x domain.WikiLinkItem
		if err := ir.Scan(&x.TargetID, &x.TargetTitle, &x.TargetRevision, &x.TargetState, &x.Relation); err != nil {
			continue
		}
		key := x.TargetID + "|" + x.Relation
		if !seen[key] && x.TargetID != wikiID {
			seen[key] = true
			out = append(out, x)
		}
	}
	return out, nil
}

func (s *Service) GetWiki(ctx context.Context, id string, revision int) (domain.WikiDetail, error) {
	var d domain.WikiDetail
	var current int
	err := s.db.QueryRowContext(ctx, `SELECT id,title,category,state,current_revision,created_at,updated_at FROM wiki_pages WHERE id=?`, id).Scan(&d.ID, &d.Title, &d.Category, &d.State, &current, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return d, domain.Err(domain.CodeNotFound, "创作经验不存在。")
	}
	if err != nil {
		return d, err
	}
	if revision <= 0 {
		revision = current
	}
	d.CurrentRevision = current
	d.CategoryLabel = domain.ExperienceCategoryLabel(d.Category)
	var rr wikiRevisionRow
	err = s.db.QueryRowContext(ctx, `SELECT wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,model,template_version,created_at FROM wiki_revisions WHERE wiki_id=? AND revision=?`, id, revision).Scan(&rr.WikiID, &rr.Revision, &rr.Title, &rr.Method, &rr.Conditions, &rr.Transfer, &rr.Limitations, &rr.ConfidenceKind, &rr.Model, &rr.TemplateVersion, &rr.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return d, domain.Err(domain.CodeNotFound, "经验版本不存在。")
	}
	if err != nil {
		return d, err
	}
	d.Title = rr.Title
	d.Method = rr.Method
	d.Conditions = rr.Conditions
	d.Transfer = rr.Transfer
	d.Limitations = rr.Limitations
	d.ConfidenceKind = rr.ConfidenceKind
	d.Model = rr.Model
	d.TemplateVersion = rr.TemplateVersion
	if d.Sources, err = s.loadWikiSources(ctx, s.db, id, revision); err != nil {
		return d, err
	}
	if d.Links, err = s.loadWikiLinks(ctx, s.db, id, revision); err != nil {
		return d, err
	}
	if d.Revisions, err = s.wikiRevisions(ctx, id); err != nil {
		return d, err
	}
	return d, nil
}

// MarkCaseSourcesStaleTx removes affected ready experiences from current recall
// and marks them stale in the SAME transaction as a case revision/delete.
func MarkCaseSourcesStaleTx(ctx context.Context, tx *sql.Tx, caseID string, activeRevision int) (int, error) {
	q := `SELECT DISTINCT p.id FROM wiki_pages p JOIN wiki_sources ws ON ws.wiki_id=p.id AND ws.revision=p.current_revision WHERE ws.case_id=? AND p.state='ready'`
	args := []any{caseID}
	if activeRevision > 0 {
		q += ` AND ws.case_revision<>?`
		args = append(args, activeRevision)
	}
	rows, err := tx.QueryContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	now := wikiNow()
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE wiki_pages SET state='stale',updated_at=? WHERE id=?`, now, id); err != nil {
			return 0, err
		}
		if err := retrieval.RemoveWikiIndexTx(ctx, tx, id); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

type staleSource struct {
	CaseID                           string
	CaseRevision, StartRune, EndRune int
	ExcerptHash, Quote, CaseTitle    string
}

func (s *Service) revalidateStale(ctx context.Context, wikiID string) (bool, bool, error) {
	var cur int
	var err error
	if err = s.db.QueryRowContext(ctx, `SELECT current_revision FROM wiki_pages WHERE id=? AND state='stale'`, wikiID).Scan(&cur); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, false, nil
		}
		return false, false, err
	}
	srcs, err := s.loadWikiSources(ctx, s.db, wikiID, cur)
	if err != nil {
		return false, false, err
	}
	var valid []domain.WikiSourceItem
	for _, src := range srcs {
		var raw string
		var rev int
		var deleted sql.NullString
		err := s.db.QueryRowContext(ctx, `SELECT c.current_revision,r.raw_text,c.deleted_at FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.id=?`, src.CaseID).Scan(&rev, &raw, &deleted)
		if err != nil || deleted.Valid {
			continue
		}
		if _, _, ok := quoteRuneOffsets(raw, src.Quote); !ok {
			continue
		}
		st, en, _ := quoteRuneOffsets(raw, src.Quote)
		valid = append(valid, domain.WikiSourceItem{CaseID: src.CaseID, CaseRevision: rev, StartRune: st, EndRune: en, ExcerptHash: src.ExcerptHash, Quote: src.Quote, CaseTitle: src.CaseTitle})
	}
	repaired, archived := false, false
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		var state string
		var current int
		err := tx.QueryRowContext(ctx, `SELECT state,current_revision FROM wiki_pages WHERE id=?`, wikiID).Scan(&state, &current)
		if err != nil {
			return err
		}
		if state != "stale" {
			return nil
		}
		if len(valid) == 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE wiki_pages SET state='archived',updated_at=? WHERE id=?`, wikiNow(), wikiID); err != nil {
				return err
			}
			if err := retrieval.RemoveWikiIndexTx(ctx, tx, wikiID); err != nil {
				return err
			}
			archived = true
			return nil
		}
		var old wikiRevisionRow
		if err := tx.QueryRowContext(ctx, `SELECT wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,model,template_version,created_at FROM wiki_revisions WHERE wiki_id=? AND revision=?`, wikiID, current).Scan(&old.WikiID, &old.Revision, &old.Title, &old.Method, &old.Conditions, &old.Transfer, &old.Limitations, &old.ConfidenceKind, &old.Model, &old.TemplateVersion, &old.CreatedAt); err != nil {
			return err
		}
		newRev := current + 1
		now := wikiNow()
		conf := confidenceForSources(valid)
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_revisions(wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,created_at,model,template_version) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, wikiID, newRev, old.Title, old.Method, old.Conditions, old.Transfer, old.Limitations, conf, now, old.Model, wikiTemplateVersion); err != nil {
			return err
		}
		for i, vs := range valid {
			if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_sources(wiki_id,revision,ordinal,case_id,case_revision,start_rune,end_rune,excerpt_hash,quote,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, wikiID, newRev, i, vs.CaseID, vs.CaseRevision, vs.StartRune, vs.EndRune, vs.ExcerptHash, vs.Quote, now); err != nil {
				return err
			}
		}
		if err := copyWikiLinksTx(ctx, tx, wikiID, current, newRev); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE wiki_pages SET current_revision=?,state='ready',updated_at=? WHERE id=?`, newRev, now, wikiID); err != nil {
			return err
		}
		if err := indexWikiReadyTx(ctx, tx, wikiID, newRev); err != nil {
			return err
		}
		repaired = true
		return nil
	})
	if err != nil {
		return false, false, err
	}
	return repaired, archived, nil
}

func copyWikiLinksTx(ctx context.Context, tx *sql.Tx, wikiID string, fromRev, toRev int) error {
	_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO wiki_links(wiki_id,revision,target_wiki_id,relation) SELECT wiki_id,?,target_wiki_id,relation FROM wiki_links WHERE wiki_id=? AND revision=? AND target_wiki_id<>wiki_id AND target_wiki_id IN (SELECT id FROM wiki_pages)`, toRev, wikiID, fromRev)
	return err
}

func indexWikiReadyTx(ctx context.Context, tx *sql.Tx, wikiID string, rev int) error {
	var title, category, method, conditions, transfer, limitations, createdAt string
	err := tx.QueryRowContext(ctx, `SELECT p.title,p.category,r.method,r.conditions,r.transfer,r.limitations,r.created_at FROM wiki_pages p JOIN wiki_revisions r ON r.wiki_id=p.id AND r.revision=? WHERE p.id=?`, rev, wikiID).Scan(&title, &category, &method, &conditions, &transfer, &limitations, &createdAt)
	if err != nil {
		return err
	}
	return retrieval.IndexWikiRevisionTx(ctx, tx, retrieval.WikiIndexInput{WikiID: wikiID, Revision: rev, Title: title, CategoryLabel: domain.ExperienceCategoryLabel(category), Method: method, Conditions: conditions, Transfer: transfer, Limitations: limitations, Tags: []string{domain.ExperienceCategoryLabel(category)}, CreatedAt: createdAt})
}

// RepairStale deterministically revalidates evidence against current raw text.
// If quotes remain, a new ready revision is created with updated source revisions;
// if all evidence vanished, the page is archived instead of pretending to be valid.
func (s *Service) RepairStale(ctx context.Context) (int, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.repairStaleLocked(ctx)
}
func (s *Service) repairStaleLocked(ctx context.Context) (int, int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM wiki_pages WHERE state='stale' ORDER BY created_at`)
	if err != nil {
		return 0, 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return 0, 0, err
	}
	repaired, archived := 0, 0
	for _, id := range ids {
		r, a, err := s.revalidateStale(ctx, id)
		if err != nil {
			return repaired, archived, err
		}
		if r {
			repaired++
		}
		if a {
			archived++
		}
	}
	return repaired, archived, nil
}

// Rollback creates a new revision from older content only after every evidence
// quote still exists in current raw text. It never rewinds history.
func (s *Service) Rollback(ctx context.Context, wikiID string, toRevision int) (domain.WikiDetail, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var current int
	var state string
	if err := s.db.QueryRowContext(ctx, `SELECT current_revision,state FROM wiki_pages WHERE id=?`, wikiID).Scan(&current, &state); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.WikiDetail{}, domain.Err(domain.CodeNotFound, "创作经验不存在。")
		}
		return domain.WikiDetail{}, err
	}
	if toRevision == current {
		return domain.WikiDetail{}, domain.Err(domain.CodeInvalid, "目标版本已是当前版本。")
	}
	var old wikiRevisionRow
	if err := s.db.QueryRowContext(ctx, `SELECT wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,model,template_version,created_at FROM wiki_revisions WHERE wiki_id=? AND revision=?`, wikiID, toRevision).Scan(&old.WikiID, &old.Revision, &old.Title, &old.Method, &old.Conditions, &old.Transfer, &old.Limitations, &old.ConfidenceKind, &old.Model, &old.TemplateVersion, &old.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.WikiDetail{}, domain.Err(domain.CodeNotFound, "经验版本不存在。")
		}
		return domain.WikiDetail{}, err
	}
	srcs, err := s.loadWikiSources(ctx, s.db, wikiID, toRevision)
	if err != nil {
		return domain.WikiDetail{}, err
	}
	if len(srcs) == 0 {
		return domain.WikiDetail{}, domain.Err(domain.CodeUnverified, "历史版本没有可核验的证据来源，不能回滚。")
	}
	valid := make([]domain.WikiSourceItem, 0, len(srcs))
	for _, src := range srcs {
		var raw string
		var rev int
		var deleted sql.NullString
		err := s.db.QueryRowContext(ctx, `SELECT c.current_revision,r.raw_text,c.deleted_at FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.id=?`, src.CaseID).Scan(&rev, &raw, &deleted)
		if err != nil || deleted.Valid {
			return domain.WikiDetail{}, domain.Err(domain.CodeUnverified, "来源案例已删除或旧证据当前无法核实，回滚未执行。")
		}
		st, en, ok := quoteRuneOffsets(raw, src.Quote)
		if !ok {
			return domain.WikiDetail{}, domain.Err(domain.CodeUnverified, "旧证据不在当前原文中，回滚未执行。")
		}
		valid = append(valid, domain.WikiSourceItem{CaseID: src.CaseID, CaseRevision: rev, StartRune: st, EndRune: en, ExcerptHash: src.ExcerptHash, Quote: src.Quote, CaseTitle: src.CaseTitle})
	}
	newRev := current + 1
	now := wikiNow()
	conf := confidenceForSources(valid)
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_revisions(wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,created_at,model,template_version) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, wikiID, newRev, old.Title, old.Method, old.Conditions, old.Transfer, old.Limitations, conf, now, old.Model, wikiTemplateVersion); err != nil {
			return err
		}
		for i, vs := range valid {
			if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_sources(wiki_id,revision,ordinal,case_id,case_revision,start_rune,end_rune,excerpt_hash,quote,created_at) VALUES(?,?,?,?,?,?,?,?,?,?)`, wikiID, newRev, i, vs.CaseID, vs.CaseRevision, vs.StartRune, vs.EndRune, vs.ExcerptHash, vs.Quote, now); err != nil {
				return err
			}
		}
		if err := copyWikiLinksTx(ctx, tx, wikiID, toRevision, newRev); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE wiki_pages SET current_revision=?,state='ready',updated_at=? WHERE id=?`, newRev, now, wikiID); err != nil {
			return err
		}
		return indexWikiReadyTx(ctx, tx, wikiID, newRev)
	})
	if err != nil {
		return domain.WikiDetail{}, err
	}
	return s.GetWiki(ctx, wikiID, 0)
}

// EnqueueMerge schedules the serial wiki induction worker. Automatic calls use
// an analysis-specific key; force adds a nonce for an explicit user rebuild.
func (s *Service) EnqueueMerge(ctx context.Context, force bool) (string, error) {
	key := "wiki_merge:auto"
	if force {
		key += ":" + uuid.NewString()
	}
	return s.enqueueMergeKey(ctx, key, map[string]any{"mode": "merge"})
}
func (s *Service) enqueueMergeKey(ctx context.Context, key string, payload map[string]any) (string, error) {
	if payload == nil {
		payload = map[string]any{"mode": "merge"}
	}
	b, _ := json.Marshal(payload)
	var id string
	err := s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		var e error
		id, _, e = tasks.EnqueueTx(ctx, tx, "wiki_merge", key, string(b), time.Time{})
		return e
	})
	return id, err
}
