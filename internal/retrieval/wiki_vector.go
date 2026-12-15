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

// WikiVectorCandidates returns semantic (cosine) candidates from current ready
// Wiki chunks only. It is used by the creative Wiki evidence lookup and does not
// change the public case-oriented Search contract. Scope is enforced with the same
// product/tag meaning as case retrieval; stale/archived Wiki rows are never read.
func (s *SearchService) WikiVectorCandidates(ctx context.Context, req domain.SearchRequest, limit int) ([]domain.SearchHit, error) {
	if limit <= 0 || s.Models == nil || s.Vectors == nil || strings.TrimSpace(req.Query) == "" {
		return nil, nil
	}
	active, err := s.Vectors.ActiveGeneration(ctx)
	if err != nil || active == nil {
		return nil, nil
	}
	p, key, err := s.Models.Resolve(ctx, domain.RoleEmbedding)
	if err != nil {
		return nil, nil
	}
	if active.ConfigFingerprint != p.ConfigFingerprint || active.Dimension != p.Dimension {
		return nil, nil
	}
	scope := strings.ToLower(strings.TrimSpace(req.Filter.Scope))
	if scope == "" {
		scope = "all"
	}
	anchor := strings.TrimSpace(req.Filter.ProductID)
	if scope == "smart" {
		scope = "current"
	}
	if (scope == "current" || scope == "similar") && anchor == "" {
		return nil, nil
	}
	if scope != "all" && scope != "current" && scope != "similar" {
		return nil, nil
	}
	embedCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	client := modelpkg.NewClient(p.BaseURL, key, p.Model)
	qvecs, eerr := client.Embed(embedCtx, []string{req.Query})
	cancel()
	if eerr != nil || len(qvecs) != 1 || len(qvecs[0]) != active.Dimension {
		return nil, nil
	}
	qvec := qvecs[0]
	qnorm := 0.0
	for _, x := range qvec {
		qnorm += float64(x) * float64(x)
	}
	qnorm = math.Sqrt(qnorm)
	if qnorm == 0 || math.IsNaN(qnorm) || math.IsInf(qnorm, 0) {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT ch.id,ch.wiki_id,ch.wiki_revision,ch.ordinal,ch.text,ch.start_rune,ch.end_rune,ch.chunk_hash,COALESCE(NULLIF(wp.title,''),wr.title),e.vector,e.norm FROM chunks ch JOIN wiki_pages wp ON wp.id=ch.wiki_id AND wp.current_revision=ch.wiki_revision AND wp.state='ready' JOIN wiki_revisions wr ON wr.wiki_id=ch.wiki_id AND wr.revision=ch.wiki_revision JOIN embeddings e ON e.chunk_id=ch.id AND e.generation_id=? WHERE ch.wiki_id IS NOT NULL`, active.ID)
	if err != nil {
		return nil, err
	}
	type wikiVec struct {
		hit  domain.SearchHit
		blob []byte
		norm float64
	}
	all := make([]wikiVec, 0, 64)
	for rows.Next() {
		var w wikiVec
		if err := rows.Scan(&w.hit.ChunkID, &w.hit.SourceID, &w.hit.Revision, &w.hit.ChunkOrdinal, &w.hit.Excerpt, &w.hit.StartRune, &w.hit.EndRune, &w.hit.ChunkHash, &w.hit.Title, &w.blob, &w.norm); err != nil {
			rows.Close()
			return nil, err
		}
		all = append(all, w)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	out := make([]domain.SearchHit, 0, limit)
	for _, w := range all {
		if !s.wikiVectorScopeAllowed(ctx, scope, anchor, w.hit.SourceID, w.hit.Revision) {
			continue
		}
		vec, derr := decodeVector(w.blob)
		if derr != nil || len(vec) != active.Dimension || w.norm <= 0 || math.IsNaN(w.norm) || math.IsInf(w.norm, 0) {
			continue
		}
		dot := 0.0
		for i, x := range vec {
			dot += float64(x) * float64(qvec[i])
		}
		cos := dot / (w.norm * qnorm)
		if math.IsNaN(cos) || math.IsInf(cos, 0) {
			continue
		}
		h := w.hit
		h.SourceKind = "wiki"
		h.MatchedBy = "wiki-vector"
		h.Score = cos
		h.MatchedChunks = 1
		out = append(out, h)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].ChunkID < out[j].ChunkID
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// wikiVectorScopeAllowed returns true only when every current source product of
// the Wiki still satisfies the requested scope. Missing/invalid sources fail closed.
func (s *SearchService) wikiVectorScopeAllowed(ctx context.Context, scope, anchor, wikiID string, rev int) bool {
	if scope == "all" {
		return true
	}
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT c.product_id FROM wiki_sources ws JOIN cases c ON c.id=ws.case_id AND c.current_revision=ws.case_revision AND c.deleted_at IS NULL WHERE ws.wiki_id=? AND ws.revision=?`, wikiID, rev)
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
	for _, pid := range pids {
		if pid == anchor {
			continue
		}
		if scope == "current" {
			return false
		}
		if scope == "similar" {
			var shared int
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM product_tags a JOIN product_tags b ON a.tag_id=b.tag_id WHERE a.product_id=? AND b.product_id=?`, anchor, pid).Scan(&shared); err != nil || shared == 0 {
				return false
			}
		}
	}
	return true
}
