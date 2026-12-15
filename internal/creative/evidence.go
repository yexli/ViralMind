package creative

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"viralmind/internal/domain"
)

func evidenceFromHit(ctx context.Context, db *sql.DB, h domain.SearchHit) (evidenceItem, bool) {
	var quote, hash string
	var start, end int
	var err error
	switch h.SourceKind {
	case "case":
		err = db.QueryRowContext(ctx, `SELECT ch.text,ch.chunk_hash,ch.start_rune,ch.end_rune FROM chunks ch JOIN cases c ON c.id=ch.case_id AND c.deleted_at IS NULL AND c.current_revision=ch.case_revision WHERE ch.id=? AND ch.case_id=? AND ch.case_revision=?`, h.ChunkID, h.SourceID, h.Revision).Scan(&quote, &hash, &start, &end)
	case "wiki":
		err = db.QueryRowContext(ctx, `SELECT ch.text,ch.chunk_hash,ch.start_rune,ch.end_rune FROM chunks ch JOIN wiki_pages p ON p.id=ch.wiki_id AND p.current_revision=ch.wiki_revision AND p.state='ready' WHERE ch.id=? AND ch.wiki_id=? AND ch.wiki_revision=?`, h.ChunkID, h.SourceID, h.Revision).Scan(&quote, &hash, &start, &end)
	default:
		return evidenceItem{}, false
	}
	if err != nil || strings.TrimSpace(quote) == "" || sha256HexText(quote) != hash {
		return evidenceItem{}, false
	}
	h.Excerpt = quote
	h.StartRune = start
	h.EndRune = end
	h.ChunkHash = hash
	return evidenceItem{Hit: h, Quote: quote, ExcerptHash: hash}, true
}

func allowedProductForScope(ctx context.Context, db *sql.DB, scope, anchorProduct, pid string) bool {
	if scope == "all" {
		return true
	}
	if pid == anchorProduct {
		return true
	}
	if scope == "similar" {
		var n int
		_ = db.QueryRowContext(ctx, `SELECT count(*) FROM product_tags a JOIN product_tags b ON a.tag_id=b.tag_id WHERE a.product_id=? AND b.product_id=?`, anchorProduct, pid).Scan(&n)
		return n > 0
	}
	return false
}

func wikiScopeAllowed(ctx context.Context, db *sql.DB, scope, anchorProduct, wikiID string, rev int) bool {
	if scope == "all" {
		return true
	}
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT c.product_id FROM wiki_sources ws JOIN cases c ON c.id=ws.case_id AND c.current_revision=ws.case_revision AND c.deleted_at IS NULL WHERE ws.wiki_id=? AND ws.revision=?`, wikiID, rev)
	if err != nil {
		return false
	}
	var pids []string
	for rows.Next() {
		var pid string
		if err := rows.Scan(&pid); err != nil {
			rows.Close()
			return false
		}
		pids = append(pids, pid)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return false
	}
	if err := rows.Close(); err != nil {
		return false
	}
	if len(pids) == 0 {
		return false
	}
	// All subqueries happen only after closing the first result set: sqlite has one connection.
	for _, pid := range pids {
		if !allowedProductForScope(ctx, db, scope, anchorProduct, pid) {
			return false
		}
	}
	return true
}

func caseProductID(ctx context.Context, db *sql.DB, caseID string) (string, error) {
	var pid string
	err := db.QueryRowContext(ctx, `SELECT product_id FROM cases WHERE id=? AND deleted_at IS NULL`, caseID).Scan(&pid)
	return pid, err
}

// resolvePinHit enforces that a manual reference is still at the pinned revision,
// is active, and is fully inside the requested scope. It never silently widens scope.
func (s *Service) resolvePinHit(ctx context.Context, pin domain.SessionPinView, scope, anchorProduct string) (domain.SearchHit, error) {
	switch pin.SourceKind {
	case "case":
		var cur int
		var title, url, pid string
		err := s.db.QueryRowContext(ctx, `SELECT c.current_revision,r.title,COALESCE(r.source_url,''),c.product_id FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.id=? AND c.deleted_at IS NULL`, pin.SourceID).Scan(&cur, &title, &url, &pid)
		if errorsIsNoRows(err) {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, "指定案例已删除或不存在："+pin.Title)
		}
		if err != nil {
			return domain.SearchHit{}, err
		}
		if cur != pin.Revision {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, fmt.Sprintf("指定案例《%s》已修订到 v%d，指定时的 v%d 已失效。请重新指定或移除该项。", title, cur, pin.Revision))
		}
		if !allowedProductForScope(ctx, s.db.DB, scope, anchorProduct, pid) {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, fmt.Sprintf("指定案例《%s》超出本轮范围，请调整范围或移除该指定项。", title))
		}
		var h domain.SearchHit
		h.SourceKind = "case"
		h.SourceID = pin.SourceID
		h.Revision = cur
		h.Title = title
		h.SourceURL = url
		h.ProductID = pid
		err = s.db.QueryRowContext(ctx, `SELECT id,ordinal,text,start_rune,end_rune,chunk_hash FROM chunks WHERE case_id=? AND case_revision=? ORDER BY ordinal LIMIT 1`, pin.SourceID, cur).Scan(&h.ChunkID, &h.ChunkOrdinal, &h.Excerpt, &h.StartRune, &h.EndRune, &h.ChunkHash)
		if err != nil {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, "指定案例当前版本没有可读证据，请先重新分析或移除。")
		}
		h.MatchedBy = "manual-pin"
		return h, nil
	case "wiki":
		var cur int
		var title, state string
		err := s.db.QueryRowContext(ctx, `SELECT current_revision,title,state FROM wiki_pages WHERE id=?`, pin.SourceID).Scan(&cur, &title, &state)
		if errorsIsNoRows(err) {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, "指定经验已删除："+pin.Title)
		}
		if err != nil {
			return domain.SearchHit{}, err
		}
		if state != "ready" {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, fmt.Sprintf("指定经验《%s》已失效或归档，请修复后再指定或移除该项。", title))
		}
		if cur != pin.Revision {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, fmt.Sprintf("指定经验《%s》已更新到 v%d，指定时的 v%d 已失效。请重新指定或移除。", title, cur, pin.Revision))
		}
		if !wikiScopeAllowed(ctx, s.db.DB, scope, anchorProduct, pin.SourceID, cur) {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, fmt.Sprintf("指定经验《%s》的来源超出本轮范围，不能静默越界使用。请调整范围或移除。", title))
		}
		var h domain.SearchHit
		h.SourceKind = "wiki"
		h.SourceID = pin.SourceID
		h.Revision = cur
		h.Title = title
		err = s.db.QueryRowContext(ctx, `SELECT id,ordinal,text,start_rune,end_rune,chunk_hash FROM chunks WHERE wiki_id=? AND wiki_revision=? ORDER BY ordinal LIMIT 1`, pin.SourceID, cur).Scan(&h.ChunkID, &h.ChunkOrdinal, &h.Excerpt, &h.StartRune, &h.EndRune, &h.ChunkHash)
		if err != nil {
			return domain.SearchHit{}, domain.Err(domain.CodeConflict, "指定经验当前版本没有可读证据，请先修复或移除。")
		}
		h.MatchedBy = "manual-pin"
		return h, nil
	}
	return domain.SearchHit{}, domain.Err(domain.CodeInvalid, "未知的指定参考类型。")
}

func errorsIsNoRows(err error) bool { return err == sql.ErrNoRows }

func searchWikiHits(ctx context.Context, db *sql.DB, query, scope, anchorProduct string, limit int) []domain.SearchHit {
	if limit <= 0 {
		return nil
	}
	terms := queryTokens(query, 10)
	if len(terms) == 0 {
		return nil
	}
	where := make([]string, 0, len(terms))
	args := make([]any, 0, len(terms)*2+1)
	for _, t := range terms {
		where = append(where, "(instr(lower(ch.text),lower(?))>0 OR instr(lower(p.title),lower(?))>0)")
		args = append(args, t, t)
	}
	q := `SELECT ch.id,ch.wiki_id,ch.wiki_revision,ch.ordinal,ch.text,ch.start_rune,ch.end_rune,ch.chunk_hash,p.title,COALESCE(p.category,'') FROM chunks ch JOIN wiki_pages p ON p.id=ch.wiki_id AND p.current_revision=ch.wiki_revision AND p.state='ready' WHERE ch.wiki_id IS NOT NULL AND (` + strings.Join(where, " OR ") + `) ORDER BY p.updated_at DESC LIMIT 40`
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil
	}
	var raw []domain.SearchHit
	seen := map[string]bool{}
	for rows.Next() {
		var h domain.SearchHit
		var cat string
		if err := rows.Scan(&h.ChunkID, &h.SourceID, &h.Revision, &h.ChunkOrdinal, &h.Excerpt, &h.StartRune, &h.EndRune, &h.ChunkHash, &h.Title, &cat); err != nil {
			continue
		}
		if seen[h.ChunkID] {
			continue
		}
		seen[h.ChunkID] = true
		raw = append(raw, h)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil
	}
	// Close the full chunk result set before wikiScopeAllowed issues its own query.
	// Otherwise the single sqlite connection deadlocks while a turn is streaming.
	if err := rows.Close(); err != nil {
		return nil
	}
	out := make([]domain.SearchHit, 0, limit)
	for _, h := range raw {
		if !wikiScopeAllowed(ctx, db, scope, anchorProduct, h.SourceID, h.Revision) {
			continue
		}
		h.SourceKind = "wiki"
		h.MatchedBy = "wiki-local-match"
		out = append(out, h)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func queryTokens(q string, max int) []string {
	words := strings.FieldsFunc(q, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	seen := map[string]bool{}
	out := []string{}
	add := func(s string) {
		s = strings.TrimSpace(strings.ToLower(s))
		if s == "" || seen[s] {
			return
		}
		rr := []rune(s)
		if len(rr) < 2 {
			return
		}
		if len(rr) > 7 {
			rr = rr[:7]
		}
		s = string(rr)
		if seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for _, w := range words {
		add(w)
		rr := []rune(w)
		if len(rr) > 4 {
			for i := 0; i+2 <= len(rr) && i < 6; i++ {
				add(string(rr[i : i+2]))
			}
		}
	}
	if len(out) > max {
		out = out[:max]
	}
	return out
}

var _ = json.Marshal

// wikiCandidates merges local Wiki keyword hits with BGE-M3 semantic Wiki hits
// using Reciprocal Rank Fusion. Vector failure/no embedding just returns keyword
// hits, so the fixed bounded path stays usable. Both sources already enforce scope.
func (s *Service) wikiCandidates(ctx context.Context, query, scope, anchorProduct string, limit int) []domain.SearchHit {
	if limit <= 0 {
		return nil
	}
	kw := searchWikiHits(ctx, s.db.DB, query, scope, anchorProduct, limit*2)
	if s.search == nil {
		return kw
	}
	f := domain.SearchFilter{Scope: scope}
	if scope == "current" || scope == "similar" {
		f.ProductID = anchorProduct
	}
	vec, err := s.search.WikiVectorCandidates(ctx, domain.SearchRequest{Query: query, Filter: f}, limit*2)
	if err != nil || len(vec) == 0 {
		return kw
	}
	return fuseWikiCandidates(kw, vec, limit)
}

func fuseWikiCandidates(keywordHits, vectorHits []domain.SearchHit, limit int) []domain.SearchHit {
	scores := map[string]float64{}
	byID := map[string]domain.SearchHit{}
	for i, h := range keywordHits {
		key := h.ChunkID
		scores[key] += 1.0 / float64(60+i+1)
		if _, ok := byID[key]; !ok {
			byID[key] = h
		}
	}
	for i, h := range vectorHits {
		key := h.ChunkID
		scores[key] += 1.0 / float64(60+i+1)
		if _, ok := byID[key]; !ok {
			byID[key] = h
		}
	}
	type scored struct {
		hit   domain.SearchHit
		score float64
	}
	all := make([]scored, 0, len(scores))
	for id, sc := range scores {
		h := byID[id]
		h.Score = sc
		h.MatchedBy = "wiki-hybrid-rrf"
		h.MatchedChunks = 1
		all = append(all, scored{hit: h, score: sc})
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].hit.ChunkID < all[j].hit.ChunkID
	})
	if len(all) > limit {
		all = all[:limit]
	}
	out := make([]domain.SearchHit, 0, len(all))
	for _, x := range all {
		out = append(out, x.hit)
	}
	return out
}
