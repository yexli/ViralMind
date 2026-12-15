package retrieval

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"viralmind/internal/domain"
	modelpkg "viralmind/internal/model"
	"viralmind/internal/store/sqlite"
)

type SearchService struct {
	db      *sqlite.DB
	Models  *modelpkg.Service
	Vectors *VectorService
}

func NewSearchService(db *sqlite.DB) *SearchService { return &SearchService{db: db} }

var queryStopWords = map[string]bool{
	"的": true, "了": true, "吗": true, "呢": true, "啊": true, "在": true, "和": true, "与": true, "及": true, "请": true, "帮": true,
	"a": true, "an": true, "the": true, "to": true, "of": true, "in": true, "on": true, "for": true, "and": true, "or": true, "with": true,
	"how": true, "what": true, "why": true, "is": true, "are": true, "can": true, "do": true, "does": true, "i": true, "you": true, "we": true, "it": true, "this": true, "that": true,
}

var zhStopPhrases = []string{"请问", "帮我", "怎么用", "怎么样", "怎么", "如何", "什么", "哪些", "可以", "能否", "有没有", "一下", "关于", "通过", "我想", "想要", "适合", "用于", "进行", "一个", "这个", "那个", "我们", "他们", "以及", "还有", "并且"}

func hasCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func addUnique(dst *[]string, seen map[string]bool, s string) {
	if s == "" || seen[s] {
		return
	}
	seen[s] = true
	*dst = append(*dst, s)
}

// analyzeQuery turns punctuation-separated queries into safe lookup terms. Long
// Chinese questions also add bounded trigram lookups for recall; matching still
// uses bound FTS5 phrases, never raw SQL or raw MATCH expressions.
func analyzeQuery(q string) (display, ftsTerms, shortTerms []string) {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return nil, nil, nil
	}
	raw := strings.FieldsFunc(q, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	seen := map[string]bool{}
	for _, tok := range raw {
		if tok == "" || queryStopWords[tok] {
			continue
		}
		candidates := []string{tok}
		if utf8.RuneCountInString(tok) >= 6 && hasCJK(tok) {
			cleaned := tok
			for _, sw := range zhStopPhrases {
				cleaned = strings.ReplaceAll(cleaned, sw, " ")
			}
			for _, sub := range strings.Fields(cleaned) {
				if sub != "" && !queryStopWords[sub] {
					candidates = append(candidates, sub)
				}
			}
		}
		for _, cand := range candidates {
			if !hasCJK(cand) && queryStopWords[cand] {
				continue
			}
			addUnique(&display, seen, cand)
		}
	}
	if len(display) > 12 {
		display = display[:12]
	}
	ftsSeen := map[string]bool{}
	shortSeen := map[string]bool{}
	for _, term := range display {
		n := utf8.RuneCountInString(term)
		if n <= 2 {
			addUnique(&shortTerms, shortSeen, term)
			continue
		}
		addUnique(&ftsTerms, ftsSeen, term)
		if n > 6 && hasCJK(term) {
			r := []rune(term)
			for i := 0; i+3 <= len(r) && i < 24; i++ {
				addUnique(&ftsTerms, ftsSeen, string(r[i:i+3]))
			}
		}
	}
	if len(ftsTerms) > 40 {
		ftsTerms = ftsTerms[:40]
	}
	return display, ftsTerms, shortTerms
}

func quoteFTS(term string) string { return `"` + strings.ReplaceAll(term, `"`, `""`) + `"` }

type searchCandidate struct {
	hit   domain.SearchHit
	score float64
	by    map[string]bool
}

const candidateSelect = `SELECT ch.id,ch.case_id,ch.case_revision,ch.ordinal,ch.text,ch.start_rune,ch.end_rune,ch.chunk_hash,r.title,COALESCE(r.source_url,''),cs.product_id,p.name`
const candidateFrom = ` FROM chunks ch JOIN cases cs ON cs.id=ch.case_id AND cs.deleted_at IS NULL AND cs.current_revision=ch.case_revision JOIN case_revisions r ON r.case_id=ch.case_id AND r.revision=ch.case_revision JOIN products p ON p.id=cs.product_id AND p.deleted_at IS NULL`

func scanCandidate(sc interface{ Scan(...any) error }, score float64) (searchCandidate, error) {
	var c searchCandidate
	var h domain.SearchHit
	err := sc.Scan(&h.ChunkID, &h.SourceID, &h.Revision, &h.ChunkOrdinal, &h.Excerpt, &h.StartRune, &h.EndRune, &h.ChunkHash, &h.Title, &h.SourceURL, &h.ProductID, &h.ProductName)
	if err != nil {
		return c, err
	}
	h.SourceKind = "case"
	h.MatchedBy = "fts5-trigram"
	h.Score = score
	c.hit = h
	c.score = score
	c.by = map[string]bool{"fts5-trigram": true}
	return c, nil
}

func mergeCandidate(m map[string]*searchCandidate, c searchCandidate) {
	if existing, ok := m[c.hit.ChunkID]; ok {
		if c.score > existing.score {
			existing.score = c.score
			existing.hit.Score = c.score
		}
		for k := range c.by {
			existing.by[k] = true
		}
		return
	}
	cp := c
	m[cp.hit.ChunkID] = &cp
}

func (s *SearchService) ftsCandidates(ctx context.Context, query string, limit int) ([]searchCandidate, error) {
	rows, err := s.db.QueryContext(ctx, candidateSelect+`,bm25(search_fts,0,0,0,0,5.0,1.0,3.0) AS bm FROM search_fts JOIN search_fts_map sm ON sm.fts_rowid=search_fts.rowid JOIN chunks ch ON ch.id=sm.chunk_id JOIN cases cs ON cs.id=ch.case_id AND cs.deleted_at IS NULL AND cs.current_revision=ch.case_revision JOIN case_revisions r ON r.case_id=ch.case_id AND r.revision=ch.case_revision JOIN products p ON p.id=cs.product_id AND p.deleted_at IS NULL WHERE search_fts MATCH ? AND search_fts.source_kind='case' ORDER BY bm LIMIT ?`, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []searchCandidate
	for rows.Next() {
		var c searchCandidate
		var h domain.SearchHit
		var bm float64
		if err := rows.Scan(&h.ChunkID, &h.SourceID, &h.Revision, &h.ChunkOrdinal, &h.Excerpt, &h.StartRune, &h.EndRune, &h.ChunkHash, &h.Title, &h.SourceURL, &h.ProductID, &h.ProductName, &bm); err != nil {
			return nil, err
		}
		h.SourceKind = "case"
		h.MatchedBy = "fts5-trigram"
		h.Score = -bm
		c.hit = h
		c.score = -bm
		c.by = map[string]bool{"fts5-trigram": true}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *SearchService) substringCandidates(ctx context.Context, label, clause string, args []any, score float64, limit int) ([]searchCandidate, error) {
	q := candidateSelect + candidateFrom + ` WHERE ` + clause + ` LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []searchCandidate
	for rows.Next() {
		c, err := scanCandidate(rows, score)
		if err != nil {
			return nil, err
		}
		c.by = map[string]bool{label: true}
		c.hit.MatchedBy = label
		out = append(out, c)
	}
	return out, rows.Err()
}

type caseMeta struct {
	productTags []domain.Tag
	caseTags    []domain.CaseTag
}

func loadProductTags(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, productID string) ([]domain.Tag, error) {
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

func (s *SearchService) metaFor(ctx context.Context, cache map[string]caseMeta, c searchCandidate) (caseMeta, error) {
	if m, ok := cache[c.hit.SourceID]; ok {
		return m, nil
	}
	pt, err := loadProductTags(ctx, s.db, c.hit.ProductID)
	if err != nil {
		return caseMeta{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT t.id,t.display_name,crt.source FROM case_revision_tags crt JOIN tags t ON t.id=crt.tag_id WHERE crt.case_id=? AND crt.revision=? ORDER BY t.normalized_name`, c.hit.SourceID, c.hit.Revision)
	if err != nil {
		return caseMeta{}, err
	}
	ct := []domain.CaseTag{}
	for rows.Next() {
		var t domain.CaseTag
		if err := rows.Scan(&t.ID, &t.Name, &t.Source); err != nil {
			rows.Close()
			return caseMeta{}, err
		}
		ct = append(ct, t)
	}
	if err := rows.Close(); err != nil {
		return caseMeta{}, err
	}
	m := caseMeta{productTags: pt, caseTags: ct}
	cache[c.hit.SourceID] = m
	return m, nil
}

func normName(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func tagGroupMatches(wants []string, names []string) bool {
	if len(wants) == 0 {
		return true
	}
	set := map[string]bool{}
	for _, n := range names {
		set[normName(n)] = true
	}
	for _, w := range wants {
		if set[normName(w)] {
			return true
		}
	}
	return false
}

func makeExcerpt(text string, terms []string, maxRunes int) string {
	lower := strings.ToLower(text)
	posByte := -1
	for _, t := range terms {
		if i := strings.Index(lower, strings.ToLower(t)); i >= 0 && (posByte < 0 || i < posByte) {
			posByte = i
		}
	}
	if posByte < 0 {
		return trimExcerpt(text, maxRunes)
	}
	runes := []rune(text)
	before := utf8.RuneCountInString(text[:posByte])
	start := before - 55
	if start < 0 {
		start = 0
	}
	end := start + maxRunes
	if end > len(runes) {
		end = len(runes)
	}
	out := string(runes[start:end])
	if start > 0 {
		out = "…" + out
	}
	if end < len(runes) {
		out += "…"
	}
	return out
}

func (s *SearchService) searchKeyword(ctx context.Context, req domain.SearchRequest) (domain.SearchResponse, error) {
	resp := domain.SearchResponse{Query: req.Query, Terms: []string{}, Hits: []domain.SearchHit{}}
	display, ftsTerms, shortTerms := analyzeQuery(req.Query)
	resp.Terms = display
	if len(display) == 0 {
		resp.Mode = "empty"
		return resp, nil
	}
	scope := strings.ToLower(strings.TrimSpace(req.Filter.Scope))
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "current" && scope != "similar" && scope != "smart" {
		return resp, domain.Err(domain.CodeInvalid, "不支持的检索范围。")
	}
	if (scope == "current" || scope == "similar") && strings.TrimSpace(req.Filter.ProductID) == "" {
		return resp, domain.Err(domain.CodeInvalid, "当前范围检索需要先选择产品。")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	const pool = 1500
	cands := map[string]*searchCandidate{}
	usedFTS, usedShort, usedTag := false, false, false
	if len(ftsTerms) > 0 {
		quoted := make([]string, 0, len(ftsTerms))
		for _, t := range ftsTerms {
			quoted = append(quoted, quoteFTS(t))
		}
		list, err := s.ftsCandidates(ctx, strings.Join(quoted, " OR "), pool)
		if err != nil {
			return resp, err
		}
		for _, c := range list {
			mergeCandidate(cands, c)
		}
		usedFTS = len(list) > 0 || true
	}
	for _, term := range shortTerms {
		usedShort = true
		clause := `(instr(lower(ch.text),lower(?))>0 OR instr(lower(r.title),lower(?))>0 OR EXISTS (SELECT 1 FROM case_revision_tags crt JOIN tags t ON t.id=crt.tag_id WHERE crt.case_id=ch.case_id AND crt.revision=ch.case_revision AND instr(lower(t.display_name),lower(?))>0))`
		list, err := s.substringCandidates(ctx, "short-substring", clause, []any{term, term, term}, 2.0, pool)
		if err != nil {
			return resp, err
		}
		for _, c := range list {
			mergeCandidate(cands, c)
		}
	}
	// Product tags are searchable by name without needing an index rewrite whenever product tags change.
	for _, term := range display {
		clause := `EXISTS (SELECT 1 FROM product_tags pt JOIN tags t ON t.id=pt.tag_id WHERE pt.product_id=cs.product_id AND instr(lower(t.display_name),lower(?))>0)`
		list, err := s.substringCandidates(ctx, "tag-substring", clause, []any{term}, 1.0, pool)
		if err != nil {
			return resp, err
		}
		if len(list) > 0 {
			usedTag = true
		}
		for _, c := range list {
			mergeCandidate(cands, c)
		}
	}
	// Scope anchor tags for similar searches.
	var anchorTags []string
	if scope == "similar" {
		if req.Filter.ProductID != "" {
			tags, err := loadProductTags(ctx, s.db, req.Filter.ProductID)
			if err != nil {
				return resp, err
			}
			for _, t := range tags {
				anchorTags = append(anchorTags, normName(t.Name))
			}
		} else {
			for _, t := range req.Filter.ProductTags {
				anchorTags = append(anchorTags, normName(t))
			}
		}
		if len(anchorTags) == 0 {
			return resp, domain.Err(domain.CodeInvalid, "相似产品检索需要产品标签或当前产品。")
		}
	}
	metaCache := map[string]caseMeta{}
	aggs := map[string]*searchCandidate{}
	matchedChunks := map[string]map[string]bool{}
	for _, c := range cands {
		if scope == "current" && c.hit.ProductID != req.Filter.ProductID {
			continue
		}
		if scope == "smart" && req.Filter.ProductID != "" && c.hit.ProductID != req.Filter.ProductID {
			continue
		}
		m, err := s.metaFor(ctx, metaCache, *c)
		if err != nil {
			return resp, err
		}
		ptNames := make([]string, 0, len(m.productTags))
		for _, t := range m.productTags {
			ptNames = append(ptNames, t.Name)
		}
		ctNames := make([]string, 0, len(m.caseTags))
		for _, t := range m.caseTags {
			ctNames = append(ctNames, t.Name)
		}
		if !tagGroupMatches(req.Filter.ProductTags, ptNames) || !tagGroupMatches(req.Filter.CaseTags, ctNames) {
			continue
		}
		if scope == "similar" && !tagGroupMatches(anchorTags, ptNames) {
			continue
		}
		labels := make([]string, 0, len(c.by))
		for k := range c.by {
			labels = append(labels, k)
		}
		sort.Strings(labels)
		h := c.hit
		h.ProductTags = m.productTags
		h.CaseTags = m.caseTags
		h.MatchedBy = strings.Join(labels, "+")
		h.Score = c.score
		h.Excerpt = makeExcerpt(h.Excerpt, display, 320)
		if old, ok := aggs[h.SourceID]; !ok {
			aggs[h.SourceID] = &searchCandidate{hit: h, score: c.score, by: c.by}
			matchedChunks[h.SourceID] = map[string]bool{h.ChunkID: true}
		} else {
			if c.score > old.score {
				old.score = c.score
				old.hit = h
			}
			matchedChunks[h.SourceID][h.ChunkID] = true
		}
	}
	aggList := make([]*searchCandidate, 0, len(aggs))
	for _, a := range aggs {
		a.hit.MatchedChunks = len(matchedChunks[a.hit.SourceID])
		aggList = append(aggList, a)
	}
	sort.SliceStable(aggList, func(i, j int) bool {
		if aggList[i].score != aggList[j].score {
			return aggList[i].score > aggList[j].score
		}
		return aggList[i].hit.SourceID < aggList[j].hit.SourceID
	})
	resp.Total = len(aggList)
	for i := 0; i < len(aggList) && i < limit; i++ {
		resp.Hits = append(resp.Hits, aggList[i].hit)
	}
	resp.UsedShortWords = usedShort
	switch {
	case usedFTS && usedShort:
		resp.Mode = "mixed"
	case usedFTS:
		resp.Mode = "fts5-trigram"
	case usedShort:
		resp.Mode = "short-substring"
	case usedTag:
		resp.Mode = "tag-substring"
	default:
		resp.Mode = "fts5-trigram"
	}
	if usedShort {
		resp.Note = "一至二字段落改用受限子串匹配；其余使用 FTS5 trigram。"
	}
	if scope == "smart" {
		resp.Note = strings.TrimSpace(resp.Note + " 智能范围在 P5.1 接入策略选择。")
	}
	return resp, nil
}
