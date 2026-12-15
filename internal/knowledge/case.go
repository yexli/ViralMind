package knowledge

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"viralmind/internal/domain"
	"viralmind/internal/store/sqlite"
)

const (
	maxCaseRawRunes   = 200000
	maxCaseTitleRunes = 200
	maxCaseNoteRunes  = 5000
	maxCaseTagRunes   = 24
	maxCaseTags       = 20

	AnalysisPending  = "pending"
	AnalysisAnalyzed = "analyzed"
	AnalysisFailed   = "failed"
	AnalysisStale    = "stale"
)

type CaseService struct{ db *sqlite.DB }

func NewCaseService(db *sqlite.DB) *CaseService { return &CaseService{db: db} }

func caseNow() string { return time.Now().UTC().Format(time.RFC3339Nano) }

func sha256Hex(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }

func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func lastRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

func previewText(raw string) string { return firstRunes(strings.TrimSpace(raw), 160) }

func normalizeCaseTag(raw string) (normalized, display string, err error) {
	display = strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if display == "" {
		return "", "", domain.Err("INVALID_TAG", "标签不能为空。")
	}
	if utf8.RuneCountInString(display) > maxCaseTagRunes {
		return "", "", domain.Err("INVALID_TAG", "单个创意标签不能超过 24 个字符。")
	}
	return strings.ToLower(display), display, nil
}

type cleanCaseInput struct {
	ID, ProductID, Title, RawText, SourceURL, Note string
	Tags, NormalizedTags                           []string
	ConfirmDuplicate                               bool
	SHA256                                         string
}

func cleanCase(in domain.CaseSaveInput) (cleanCaseInput, error) {
	var c cleanCaseInput
	c.ID = strings.TrimSpace(in.ID)
	c.ProductID = strings.TrimSpace(in.ProductID)
	if c.ProductID == "" {
		return c, domain.Err(domain.CodeInvalid, "请先选择关联产品。")
	}
	c.RawText = in.RawText
	if strings.TrimSpace(c.RawText) == "" {
		return c, domain.Err(domain.CodeInvalid, "提示词原文不能为空。")
	}
	if !utf8.ValidString(c.RawText) {
		return c, domain.Err(domain.CodeInvalid, "原文不是有效的 UTF-8 文本。")
	}
	if utf8.RuneCountInString(c.RawText) > maxCaseRawRunes {
		return c, domain.Err(domain.CodeInvalid, "原文过长（最多 200000 字符），请拆分为多条案例。")
	}
	c.Title = strings.TrimSpace(in.Title)
	if utf8.RuneCountInString(c.Title) > maxCaseTitleRunes {
		return c, domain.Err(domain.CodeInvalid, "标题不能超过 200 个字符。")
	}
	c.Note = strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(c.Note) > maxCaseNoteRunes {
		return c, domain.Err(domain.CodeInvalid, "备注不能超过 5000 个字符。")
	}
	c.SourceURL = strings.TrimSpace(in.SourceURL)
	if err := validateSourceURL(c.SourceURL); err != nil {
		return c, err
	}
	seen := map[string]bool{}
	for _, raw := range in.Tags {
		norm, disp, err := normalizeCaseTag(raw)
		if err != nil {
			return c, err
		}
		if seen[norm] {
			continue
		}
		seen[norm] = true
		c.Tags = append(c.Tags, disp)
		c.NormalizedTags = append(c.NormalizedTags, norm)
	}
	if len(c.Tags) > maxCaseTags {
		return c, domain.Err(domain.CodeInvalid, "创意标签最多 20 个。")
	}
	c.ConfirmDuplicate = in.ConfirmDuplicate
	c.SHA256 = sha256Hex(c.RawText)
	return c, nil
}

func validateSourceURL(raw string) error {
	if raw == "" {
		return nil
	}
	if utf8.RuneCountInString(raw) > 2048 {
		return domain.Err(domain.CodeInvalid, "来源链接过长。")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return domain.Err(domain.CodeInvalid, "来源链接需为合法的 http(s) 地址。仅记录，不自动访问。")
	}
	return nil
}

// loadTagsForRevision returns case tags with their provenance in stable order.
func loadTagsForRevision(ctx context.Context, q queryer, caseID string, revision int) ([]domain.CaseTag, error) {
	rows, err := q.QueryContext(ctx, `SELECT t.id,t.display_name,crt.source FROM case_revision_tags crt JOIN tags t ON t.id=crt.tag_id WHERE crt.case_id=? AND crt.revision=? ORDER BY CASE crt.source WHEN 'manual' THEN 0 ELSE 1 END,t.normalized_name`, caseID, revision)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CaseTag{}
	for rows.Next() {
		var t domain.CaseTag
		if err := rows.Scan(&t.ID, &t.Name, &t.Source); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func loadRevisionSummaries(ctx context.Context, q queryer, caseID string) ([]domain.CaseRevisionSummary, error) {
	rows, err := q.QueryContext(ctx, `SELECT case_id,revision,title,raw_sha256,source_url,note,created_at FROM case_revisions WHERE case_id=? ORDER BY revision DESC`, caseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CaseRevisionSummary{}
	for rows.Next() {
		var r domain.CaseRevisionSummary
		if err := rows.Scan(&r.CaseID, &r.Revision, &r.Title, &r.RawSHA256, &r.SourceURL, &r.Note, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *CaseService) getDetail(ctx context.Context, q queryer, caseID string, revision int) (domain.CaseDetail, error) {
	var d domain.CaseDetail
	var current int
	if revision == 0 {
		err := q.QueryRowContext(ctx, `SELECT current_revision FROM cases WHERE id=? AND deleted_at IS NULL`, caseID).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) {
			return d, domain.Err(domain.CodeNotFound, "案例不存在或已删除。")
		}
		if err != nil {
			return d, err
		}
		revision = current
	}
	err := q.QueryRowContext(ctx, `SELECT c.id,c.product_id,p.name,c.current_revision,c.created_at,c.updated_at,r.title,r.raw_text,r.raw_sha256,r.source_url,r.note FROM cases c JOIN products p ON p.id=c.product_id AND p.deleted_at IS NULL JOIN case_revisions r ON r.case_id=c.id AND r.revision=? WHERE c.id=? AND c.deleted_at IS NULL`, revision, caseID).Scan(&d.ID, &d.ProductID, &d.ProductName, &current, &d.CreatedAt, &d.UpdatedAt, &d.Title, &d.RawText, &d.RawSHA256, &d.SourceURL, &d.Note)
	if errors.Is(err, sql.ErrNoRows) {
		return d, domain.Err(domain.CodeNotFound, "案例或指定修订不存在。")
	}
	if err != nil {
		return d, err
	}
	d.Revision = revision
	d.RawPreview = previewText(d.RawText)
	d.AnalysisStatus = AnalysisPending
	d.ChunkState = "pending"
	var currentAnalysis string
	if aerr := q.QueryRowContext(ctx, `SELECT analysis_id FROM case_analysis_current WHERE case_id=? AND revision=?`, caseID, revision).Scan(&currentAnalysis); aerr == nil {
		d.AnalysisStatus = AnalysisAnalyzed
	}
	if d.ProductTags, err = loadProductTags(ctx, q, d.ProductID); err != nil {
		return d, err
	}
	if d.Tags, err = loadTagsForRevision(ctx, q, caseID, revision); err != nil {
		return d, err
	}
	if d.Revisions, err = loadRevisionSummaries(ctx, q, caseID); err != nil {
		return d, err
	}
	d.RevisionCount = len(d.Revisions)
	return d, nil
}

func (s *CaseService) Get(ctx context.Context, id string) (domain.CaseDetail, error) {
	d, err := s.getDetail(ctx, s.db, id, 0)
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.CaseDetail{}, ae
		}
		return domain.CaseDetail{}, err
	}
	return d, nil
}

func (s *CaseService) GetRevision(ctx context.Context, id string, revision int) (domain.CaseDetail, error) {
	if revision < 1 {
		return domain.CaseDetail{}, domain.Err(domain.CodeInvalid, "修订号无效。")
	}
	d, err := s.getDetail(ctx, s.db, id, revision)
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return domain.CaseDetail{}, ae
		}
		return domain.CaseDetail{}, err
	}
	return d, nil
}

func (s *CaseService) listAllDetails(ctx context.Context) ([]domain.CaseDetail, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM cases WHERE deleted_at IS NULL ORDER BY updated_at DESC, created_at DESC`)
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
	out := make([]domain.CaseDetail, 0, len(ids))
	for _, id := range ids {
		d, err := s.getDetail(ctx, s.db, id, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func detailToListItem(d domain.CaseDetail) domain.CaseListItem {
	return domain.CaseListItem{ID: d.ID, Title: d.Title, ProductID: d.ProductID, ProductName: d.ProductName, ProductTags: d.ProductTags, Tags: d.Tags, RawPreview: d.RawPreview, RawSHA256: d.RawSHA256, SourceURL: d.SourceURL, Note: d.Note, Revision: d.Revision, RevisionCount: d.RevisionCount, AnalysisStatus: d.AnalysisStatus, ChunkState: d.ChunkState, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

func containsNormalized(needle string, tags []domain.Tag) bool {
	needle = strings.ToLower(strings.Join(strings.Fields(needle), " "))
	for _, t := range tags {
		if strings.ToLower(strings.Join(strings.Fields(t.Name), " ")) == needle {
			return true
		}
	}
	return false
}

func containsCaseTag(needle string, tags []domain.CaseTag) bool {
	needle = strings.ToLower(strings.Join(strings.Fields(needle), " "))
	for _, t := range tags {
		if strings.ToLower(strings.Join(strings.Fields(t.Name), " ")) == needle {
			return true
		}
	}
	return false
}

// List applies product filter, group OR / cross-group AND tag semantics and
// lightweight local text prefiltering. P2.1 adds ranked FTS5 retrieval.
func (s *CaseService) List(ctx context.Context, filter domain.CaseFilter) ([]domain.CaseListItem, error) {
	all, err := s.listAllDetails(ctx)
	if err != nil {
		var ae *domain.AppError
		if errors.As(err, &ae) {
			return nil, ae
		}
		return nil, domain.ErrWrap(domain.CodeInternal, "读取案例列表失败。", err)
	}
	if filter.Limit <= 0 {
		filter.Limit = 200
	}
	if filter.Limit > 1000 {
		filter.Limit = 1000
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	query := strings.ToLower(strings.TrimSpace(filter.Query))
	out := make([]domain.CaseListItem, 0, len(all))
	for _, d := range all {
		if filter.ProductID != "" && d.ProductID != filter.ProductID {
			continue
		}
		if filter.Status != "" && filter.Status != "all" && d.AnalysisStatus != filter.Status {
			continue
		}
		if len(filter.ProductTags) > 0 {
			ok := false
			for _, t := range filter.ProductTags {
				if containsNormalized(t, d.ProductTags) {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		if len(filter.CaseTags) > 0 {
			ok := false
			for _, t := range filter.CaseTags {
				if containsCaseTag(t, d.Tags) {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		if query != "" {
			hit := strings.Contains(strings.ToLower(d.Title), query) || strings.Contains(strings.ToLower(d.RawText), query) || strings.Contains(strings.ToLower(d.Note), query)
			for _, t := range d.Tags {
				if strings.Contains(strings.ToLower(t.Name), query) {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		out = append(out, detailToListItem(d))
	}
	if filter.Offset >= len(out) {
		return []domain.CaseListItem{}, nil
	}
	end := filter.Offset + filter.Limit
	if end > len(out) {
		end = len(out)
	}
	return out[filter.Offset:end], nil
}

func sortedCaseTags(tags []domain.CaseTag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.Name)
	}
	sort.Strings(out)
	return out
}

func loadProductTags(ctx context.Context, q queryer, productID string) ([]domain.Tag, error) {
	rows, err := q.QueryContext(ctx, `SELECT t.id,t.display_name FROM product_tags pt JOIN tags t ON t.id=pt.tag_id WHERE pt.product_id=? ORDER BY t.normalized_name`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Tag{}
	for rows.Next() {
		var t domain.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
