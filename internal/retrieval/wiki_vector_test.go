package retrieval_test

import (
	"database/sql"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/retrieval"
)

func sealTestWiki(t *testing.T, e *searchEnv, id, title, body string, seedCaseID string, seedCaseRev int, state string) {
	t.Helper()
	ctx := e.ctx
	now := "2026-12-16T00:00:00Z"
	err := e.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_pages(id,normalized_topic,category,current_revision,state,title,created_at,updated_at) VALUES(?,?,?,1,?,?,?,?)`, id, "topic-"+id, "hook", state, title, now, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_revisions(wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,created_at,model,template_version) VALUES(?,1,?,?,?,?,?,'single_case',?,'fake','wiki-induction-v1')`, id, title, body, "适用条件：测试", "迁移：测试", "局限：测试", now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_sources(wiki_id,revision,ordinal,case_id,case_revision,start_rune,end_rune,excerpt_hash,quote,created_at) VALUES(?,1,0,?,?,0,4,'h','测试原文',?)`, id, seedCaseID, seedCaseRev, now); err != nil {
			return err
		}
		if state != "ready" {
			return nil
		}
		return retrieval.IndexWikiRevisionTx(ctx, tx, retrieval.WikiIndexInput{WikiID: id, Revision: 1, Title: title, CategoryLabel: "开场", Method: body, Conditions: "适用条件：测试", Transfer: "迁移：测试", Limitations: "局限：测试", CreatedAt: now})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestWikiChunksJoinVectorGenerationAndSemanticCandidates(t *testing.T) {
	e := newSearchEnv(t)
	ctx := e.ctx
	ms, vs := e.attachModels(t)
	vp := newVectorProvider(t)
	p, rep := e.addEmbeddingProfile(t, ms, vp.srv.URL+"/v1", "embedding-test", "sk-vector-test-key")
	if rep.Dimension != 4 {
		t.Fatalf("dimension=%d", rep.Dimension)
	}
	sealTestWiki(t, e, "wiki-a", "风扇纸带开场", "纸带先飘动，镜头发现桌面折叠风扇，电脑旁降温的悬念开场。", e.a1.ID, e.a1.Revision, "ready")
	sealTestWiki(t, e, "wiki-b", "相机旅行开场", "旅行途中用相机拍摄转场，开场由相机快门声带入。", e.b1.ID, e.b1.Revision, "ready")
	var wikiChunks int
	if err := e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE wiki_id IS NOT NULL`).Scan(&wikiChunks); err != nil {
		t.Fatal(err)
	}
	if wikiChunks == 0 {
		t.Fatal("wiki indexing made no chunks")
	}
	sw, err := vs.SwitchToProfile(ctx, p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := vs.BuildGeneration(ctx, sw.Generation.ID); err != nil {
		t.Fatalf("build generation including wiki: %v", err)
	}
	var wikiEmb int
	if err := e.db.QueryRowContext(ctx, `SELECT count(*) FROM embeddings e JOIN chunks ch ON ch.id=e.chunk_id WHERE e.generation_id=? AND ch.wiki_id IS NOT NULL`, sw.Generation.ID).Scan(&wikiEmb); err != nil {
		t.Fatal(err)
	}
	if wikiEmb != wikiChunks {
		t.Fatalf("wiki vector coverage=%d/%d", wikiEmb, wikiChunks)
	}
	t.Logf("WIKI_VECTOR_COVERAGE embedded=%d/%d", wikiEmb, wikiChunks)
	hits, err := e.search.WikiVectorCandidates(ctx, domain.SearchRequest{Query: "电脑旁边必备的降温利器", Filter: domain.SearchFilter{Scope: "current", ProductID: e.pa.ID}}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) == 0 {
		t.Fatal("semantic wiki query returned no hits")
	}
	foundA, foundB := false, false
	for _, h := range hits {
		if h.SourceKind != "wiki" {
			t.Fatalf("unexpected kind %q", h.SourceKind)
		}
		if h.SourceID == "wiki-a" {
			foundA = true
			if h.MatchedBy != "wiki-vector" || h.Score <= 0 {
				t.Fatalf("bad wiki hit: %+v", h)
			}
		}
		if h.SourceID == "wiki-b" {
			foundB = true
		}
	}
	if !foundA {
		t.Fatalf("wiki-a semantic hit missing: %+v", hits)
	}
	if foundB {
		t.Fatalf("scope=current leaked wiki-b: %+v", hits)
	}
	allHits, err := e.search.WikiVectorCandidates(ctx, domain.SearchRequest{Query: "相机 旅行 风扇 降温", Filter: domain.SearchFilter{Scope: "all"}}, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range allHits {
		if h.SourceID == "wiki-b" {
			foundB = true
		}
	}
	if !foundB {
		t.Fatalf("scope=all missing wiki-b: %+v", allHits)
	}
	// Stale wiki chunks must not be returned by semantic candidates.
	if _, err := e.db.ExecContext(ctx, `UPDATE wiki_pages SET state='stale' WHERE id=?`, "wiki-a"); err != nil {
		t.Fatal(err)
	}
	staleHits, err := e.search.WikiVectorCandidates(ctx, domain.SearchRequest{Query: "电脑旁边必备的降温利器", Filter: domain.SearchFilter{Scope: "all"}}, 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range staleHits {
		if h.SourceID == "wiki-a" {
			t.Fatalf("stale wiki-a returned: %+v", h)
		}
	}
}
