package retrieval

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"viralmind/internal/domain"
	modelpkg "viralmind/internal/model"
)

func effectiveSearchLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func clampHits(hits []domain.SearchHit, limit int) []domain.SearchHit {
	if len(hits) > limit {
		return hits[:limit]
	}
	return hits
}

func appendSearchNote(note, extra string) string {
	if extra == "" {
		return note
	}
	if note == "" {
		return extra
	}
	return note + " " + extra
}

// vectorCandidates embeds the query with the currently assigned embedding model
// and computes exact cosine similarity only over chunks allowed by the scope and
// tag filters. A mismatch between active generation fingerprint/dimension and the
// assigned model degrades to keyword search instead of mixing vector spaces.
func (s *SearchService) vectorCandidates(ctx context.Context, req domain.SearchRequest, limit int) (hits []domain.SearchHit, attempted bool, degradedNote string) {
	if s.Models == nil || s.Vectors == nil || strings.TrimSpace(req.Query) == "" {
		return nil, false, ""
	}
	active, err := s.Vectors.ActiveGeneration(ctx)
	if err != nil {
		return nil, true, "向量索引不可用，已降级为本地全文检索。"
	}
	if active == nil {
		return nil, false, ""
	}
	p, key, err := s.Models.Resolve(ctx, domain.RoleEmbedding)
	if err != nil {
		return nil, true, "向量模型尚未就绪，已降级为本地全文检索。"
	}
	if active.ConfigFingerprint != p.ConfigFingerprint || active.Dimension != p.Dimension {
		return nil, true, "向量模型与当前索引代际不一致，已降级为本地全文检索。"
	}
	display, _, _ := analyzeQuery(req.Query)
	embedCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	client := modelpkg.NewClient(p.BaseURL, key, p.Model)
	qvecs, eerr := client.Embed(embedCtx, []string{req.Query})
	cancel()
	if eerr != nil {
		if ctx.Err() != nil {
			return nil, true, "检索已取消或超时，已降级为本地全文检索。"
		}
		return nil, true, "向量服务调用失败，已降级为本地全文检索。"
	}
	if len(qvecs) != 1 || len(qvecs[0]) != active.Dimension {
		return nil, true, "查询向量维度与当前索引代际不一致，已降级为本地全文检索。"
	}
	qvec := qvecs[0]
	qnorm := 0.0
	for _, x := range qvec {
		qnorm += float64(x) * float64(x)
	}
	qnorm = math.Sqrt(qnorm)
	if qnorm == 0 || math.IsNaN(qnorm) || math.IsInf(qnorm, 0) {
		return nil, true, "查询向量无效，已降级为本地全文检索。"
	}

	scope := strings.ToLower(strings.TrimSpace(req.Filter.Scope))
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "current" && scope != "similar" && scope != "smart" {
		return nil, false, ""
	}
	if (scope == "current" || scope == "similar") && strings.TrimSpace(req.Filter.ProductID) == "" {
		return nil, false, ""
	}
	var anchorTags []string
	if scope == "similar" {
		tags, err := loadProductTags(ctx, s.db, req.Filter.ProductID)
		if err != nil {
			return nil, true, "相似产品筛选失败，已降级为本地全文检索。"
		}
		for _, t := range tags {
			anchorTags = append(anchorTags, normName(t.Name))
		}
		if len(anchorTags) == 0 {
			return nil, true, "相似产品缺少共享标签，已降级为本地全文检索。"
		}
	}

	rows, err := s.db.QueryContext(ctx, candidateSelect+candidateFrom)
	if err != nil {
		return nil, true, "向量候选读取失败，已降级为本地全文检索。"
	}
	var all []searchCandidate
	for rows.Next() {
		c, err := scanCandidate(rows, 0)
		if err != nil {
			rows.Close()
			return nil, true, "向量候选读取失败，已降级为本地全文检索。"
		}
		c.hit.Excerpt = ""
		all = append(all, c)
	}
	if err := rows.Close(); err != nil {
		return nil, true, "向量候选读取失败，已降级为本地全文检索。"
	}
	// The original chunk text is needed for excerpts; retry only the allowed subset below.
	metaCache := map[string]caseMeta{}
	allowed := make([]searchCandidate, 0, len(all))
	for _, c := range all {
		if scope == "current" && c.hit.ProductID != req.Filter.ProductID {
			continue
		}
		if scope == "smart" && req.Filter.ProductID != "" && c.hit.ProductID != req.Filter.ProductID {
			continue
		}
		m, err := s.metaFor(ctx, metaCache, c)
		if err != nil {
			continue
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
		c.hit.ProductTags = m.productTags
		c.hit.CaseTags = m.caseTags
		allowed = append(allowed, c)
	}
	type vecRow struct {
		blob []byte
		norm float64
	}
	emb := map[string]vecRow{}
	for start := 0; start < len(allowed); start += 300 {
		end := start + 300
		if end > len(allowed) {
			end = len(allowed)
		}
		args := make([]any, 0, 1+(end-start))
		args = append(args, active.ID)
		for _, c := range allowed[start:end] {
			args = append(args, c.hit.ChunkID)
		}
		ph := strings.Repeat(",?", end-start)
		ph = ph[1:]
		q := `SELECT chunk_id,vector,norm FROM embeddings WHERE generation_id=? AND chunk_id IN (` + ph + `)`
		erows, err := s.db.QueryContext(ctx, q, args...)
		if err != nil {
			continue
		}
		for erows.Next() {
			var cid string
			var v vecRow
			if err := erows.Scan(&cid, &v.blob, &v.norm); err == nil {
				emb[cid] = v
			}
		}
		_ = erows.Close()
	}

	// Re-read only allowed chunk text; scanCandidate above intentionally blanks excerpts
	// for the broad filter probe to keep memory bounded.
	// (Use a direct helper to get chunk text for the allowed chunks.)
	for i := range allowed {
		if allowed[i].hit.Excerpt != "" {
			continue
		}
		_ = s.db.QueryRowContext(ctx, `SELECT text FROM chunks WHERE id=?`, allowed[i].hit.ChunkID).Scan(&allowed[i].hit.Excerpt)
	}

	var scored []searchCandidate
	for _, c := range allowed {
		v, ok := emb[c.hit.ChunkID]
		if !ok || v.norm <= 0 || math.IsNaN(v.norm) || math.IsInf(v.norm, 0) {
			continue
		}
		vec, err := decodeVector(v.blob)
		if err != nil || len(vec) != active.Dimension {
			continue
		}
		dot := 0.0
		for i, x := range vec {
			dot += float64(x) * float64(qvec[i])
		}
		cos := dot / (v.norm * qnorm)
		if math.IsNaN(cos) || math.IsInf(cos, 0) {
			continue
		}
		h := c.hit
		h.Score = cos
		h.MatchedBy = "vector"
		h.Excerpt = makeExcerpt(h.Excerpt, display, 320)
		h.MatchedChunks = 1
		scored = append(scored, searchCandidate{hit: h, score: cos, by: map[string]bool{"vector": true}})
	}
	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		return scored[i].hit.ChunkID < scored[j].hit.ChunkID
	})
	if len(scored) > limit {
		scored = scored[:limit]
	}
	out := make([]domain.SearchHit, 0, len(scored))
	for _, c := range scored {
		out = append(out, c.hit)
	}
	return out, true, ""
}

// Search is the public hybrid retrieval entry point. It always computes keyword
// candidates, adds vector candidates when an active compatible generation exists,
// fuses by Reciprocal Rank Fusion (k=60), then optionally reranks the top 20.
func (s *SearchService) Search(ctx context.Context, req domain.SearchRequest) (domain.SearchResponse, error) {
	limit := effectiveSearchLimit(req.Limit)
	kwReq := req
	kwReq.Limit = 30
	kw, err := s.searchKeyword(ctx, kwReq)
	if err != nil {
		return kw, err
	}
	if s.Models == nil || s.Vectors == nil || strings.TrimSpace(req.Query) == "" {
		kw.Hits = clampHits(kw.Hits, limit)
		return kw, nil
	}
	vecHits, attempted, note := s.vectorCandidates(ctx, req, 30)
	if !attempted {
		kw.Hits = clampHits(kw.Hits, limit)
		return kw, nil
	}
	if len(vecHits) == 0 {
		kw.Hits = clampHits(kw.Hits, limit)
		if note != "" {
			kw.Degraded = true
			kw.Note = appendSearchNote(kw.Note, note)
		} else {
			kw.Note = appendSearchNote(kw.Note, "向量检索没有额外命中，已保留关键词结果。")
		}
		return kw, nil
	}

	type fusedDoc struct {
		hit              domain.SearchHit
		score            float64
		fromFTS, fromVec bool
		ftsRank, vecRank int
	}
	fused := map[string]*fusedDoc{}
	for i := 0; i < len(kw.Hits) && i < 30; i++ {
		h := kw.Hits[i]
		f, ok := fused[h.SourceID]
		if !ok {
			f = &fusedDoc{hit: h}
			fused[h.SourceID] = f
		}
		f.fromFTS = true
		f.ftsRank = i + 1
		f.score += 1.0 / float64(60+i+1)
	}
	for i := 0; i < len(vecHits) && i < 30; i++ {
		h := vecHits[i]
		f, ok := fused[h.SourceID]
		if !ok {
			f = &fusedDoc{hit: h}
			fused[h.SourceID] = f
		}
		f.fromVec = true
		f.vecRank = i + 1
		f.score += 1.0 / float64(60+i+1)
		if !f.fromFTS || len(h.Excerpt) > len(f.hit.Excerpt) {
			if !f.fromFTS {
				f.hit = h
			}
		}
	}
	docs := make([]*fusedDoc, 0, len(fused))
	for _, f := range fused {
		docs = append(docs, f)
	}
	sort.SliceStable(docs, func(i, j int) bool {
		if docs[i].score != docs[j].score {
			return docs[i].score > docs[j].score
		}
		return docs[i].hit.SourceID < docs[j].hit.SourceID
	})
	resp := kw
	resp.Mode = "hybrid-rrf"
	resp.VectorUsed = true
	resp.Degraded = false
	resp.Reranked = false
	resp.Hits = make([]domain.SearchHit, 0, len(docs))
	resp.Total = len(docs)
	if note != "" {
		resp.Note = appendSearchNote(resp.Note, note)
	}
	for _, f := range docs {
		h := f.hit
		h.Score = f.score
		h.MatchedBy = "hybrid-rrf"
		h.MatchedChunks += 0
		if h.MatchedChunks < 1 {
			h.MatchedChunks = 1
		}
		resp.Hits = append(resp.Hits, h)
	}
	// Optional rerank of at most 20 fused candidates. Missing reranker or a rerank
	// failure leaves the RRF order untouched (clearly noted when it was attempted).
	if rp, rkey, rerr := s.Models.Resolve(ctx, domain.RoleRerank); rerr == nil && len(resp.Hits) > 0 {
		topN := 20
		if topN > len(resp.Hits) {
			topN = len(resp.Hits)
		}
		docsText := make([]string, topN)
		for i := 0; i < topN; i++ {
			docsText[i] = resp.Hits[i].Title + "\n" + resp.Hits[i].Excerpt
		}
		rctx, rcancel := context.WithTimeout(ctx, 30*time.Second)
		rr, rerr2 := modelpkg.NewClient(rp.BaseURL, rkey, rp.Model).Rerank(rctx, req.Query, docsText, topN)
		rcancel()
		if rerr2 == nil && len(rr) > 0 {
			reordered := make([]domain.SearchHit, 0, len(resp.Hits))
			used := make([]bool, topN)
			for _, item := range rr {
				if item.Index < 0 || item.Index >= topN || used[item.Index] {
					continue
				}
				used[item.Index] = true
				h := resp.Hits[item.Index]
				h.Score = item.RelevanceScore
				h.MatchedBy = "hybrid-rrf+rerank"
				reordered = append(reordered, h)
			}
			for i := 0; i < topN; i++ {
				if !used[i] {
					reordered = append(reordered, resp.Hits[i])
				}
			}
			reordered = append(reordered, resp.Hits[topN:]...)
			resp.Hits = reordered
			resp.Reranked = true
			resp.Mode = "hybrid-rrf+rerank"
		} else if rerr2 != nil {
			resp.Degraded = true
			resp.Note = appendSearchNote(resp.Note, "重排服务不可用，已保留 RRF 融合顺序。")
		}
	}
	resp.Hits = clampHits(resp.Hits, limit)
	return resp, nil
}
