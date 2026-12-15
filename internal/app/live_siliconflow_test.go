//go:build live_test

package app_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"viralmind/internal/app"
	"viralmind/internal/domain"
	"viralmind/internal/retrieval"
)

func liveSFKey(t *testing.T) string {
	t.Helper()
	p := strings.TrimSpace(os.Getenv("VIRALMIND_LIVE_SF_KEY_FILE"))
	if p == "" {
		t.Skip("live test opt-in: set VIRALMIND_LIVE_SF_KEY_FILE")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal("read sf key file: " + err.Error())
	}
	key := strings.TrimSpace(string(b))
	if key == "" {
		t.Fatal("empty sf key file")
	}
	return key
}

// TestLiveSiliconFlowVectorWorkflow exercises the real SiliconFlow BAAI/bge-m3 API
// through the same switch -> rebuild -> activate -> hybrid-search path used by UI/API.
func TestLiveSiliconFlowVectorWorkflow(t *testing.T) {
	key := liveSFKey(t)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	rt, err := app.Open(ctx, app.Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cc := context.WithTimeout(context.Background(), 20*time.Second)
		defer cc()
		_ = rt.Close(c)
	}()
	if err := rt.Start(ctx); err != nil {
		t.Fatal(err)
	}
	set, err := rt.Settings.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	set.AutoAnalyze = false
	set.AutoWiki = false
	if _, err := rt.Settings.Save(ctx, set); err != nil {
		t.Fatal(err)
	}
	asset, err := rt.Products.ImportImage(ctx, livePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	prod, err := rt.Products.Save(ctx, domain.ProductInput{Name: "随身小风扇（向量实测）", ImageAssetID: asset.ID, Tags: []string{"夏日出行", "户外"}})
	if err != nil {
		t.Fatal(err)
	}
	otherAsset, _ := rt.Products.ImportImage(ctx, livePNG(t))
	other, err := rt.Products.Save(ctx, domain.ProductInput{Name: "露营灯（范围外对照）", ImageAssetID: otherAsset.ID, Tags: []string{"夜间照明"}})
	if err != nil {
		t.Fatal(err)
	}
	texts := []string{
		"周末去公园散步，太阳很晒，主角从小包拿出随身风扇，一边走一边对着脖子吹。",
		"办公室里空调坏了，同事热得用手扇风，她打开抽屉里的折叠小风扇放在键盘旁边，桌面支架稳稳立住。",
		"露营的下午很闷，帐篷里像蒸笼，一家人围坐时打开便携风扇，把风对着孩子吹。",
		"夜里露营把灯挂在帐篷顶上，冷白光照明桌面，不需要任何插线。",
	}
	caseIDs := make([]string, 0, 3)
	for i := 0; i < 3; i++ {
		d, err := rt.Cases.Save(ctx, domain.CaseSaveInput{ProductID: prod.ID, Title: []string{"公园散步的小风扇", "办公室支架演示", "露营帐篷里的风"}[i], RawText: texts[i], Tags: []string{"场景演示"}[0:1]})
		if err != nil {
			t.Fatal(err)
		}
		caseIDs = append(caseIDs, d.ID)
	}
	if _, err := rt.Cases.Save(ctx, domain.CaseSaveInput{ProductID: other.ID, Title: "帐篷灯", RawText: texts[3], Tags: []string{"照明"}}); err != nil {
		t.Fatal(err)
	}
	// Add one ready Wiki page sourced from the first current case so the same
	// generation covers both case and Wiki chunks.
	firstCase, err := rt.Cases.Get(ctx, caseIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	const liveWikiID = "wiki-live-vector-1"
	nowWiki := "2026-12-16T00:00:00Z"
	wikiErr := rt.DB.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_pages(id,normalized_topic,category,current_revision,state,title,created_at,updated_at) VALUES(?,?,?,1,?,?,?,?)`, liveWikiID, "live-vector-topic", "hook", "ready", "纸带引路的桌面风扇开场", nowWiki, nowWiki); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_revisions(wiki_id,revision,title,method,conditions,transfer,limitations,confidence_kind,created_at,model,template_version) VALUES(?,1,?,?,?,?,?,'single_case',?,'live-test','wiki-induction-v1')`, liveWikiID, "纸带引路的桌面风扇开场", "先让一条轻纸带在桌面飘动，镜头顺着纸带寻找，再出现折叠风扇。", "桌面和通勤场景", "把纸条引导用于其他清凉小物", "合成测试页", nowWiki); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO wiki_sources(wiki_id,revision,ordinal,case_id,case_revision,start_rune,end_rune,excerpt_hash,quote,created_at) VALUES(?,1,0,?,?,0,4,'live-hash','合成测试原文',?)`, liveWikiID, firstCase.ID, firstCase.Revision, nowWiki); err != nil {
			return err
		}
		return retrieval.IndexWikiRevisionTx(ctx, tx, retrieval.WikiIndexInput{WikiID: liveWikiID, Revision: 1, Title: "纸带引路的桌面风扇开场", CategoryLabel: "开场", Method: "先让一条轻纸带在桌面飘动，镜头顺着纸带寻找，再出现折叠风扇。", Conditions: "桌面和通勤场景", Transfer: "把纸条引导用于其他清凉小物", Limitations: "合成测试页", CreatedAt: nowWiki})
	})
	if wikiErr != nil {
		t.Fatalf("seal live wiki: %v", wikiErr)
	}
	prof, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "SiliconFlow BGE-M3 实测", Protocol: "openai", BaseURL: "https://api.siliconflow.cn/v1", Model: "BAAI/bge-m3", APIKey: key})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := rt.Models.Verify(ctx, prof.ID)
	if err != nil {
		t.Fatalf("verify embedding: %v", err)
	}
	for _, c := range rep.Checks {
		t.Logf("EMBED_PROBE %s %s %dms %s", c.Key, c.Status, c.LatencyMs, c.Detail)
	}
	t.Logf("EMBED_PROBE ok=%v caps=%+v dimension=%d", rep.OK, rep.Capabilities, rep.Dimension)
	if !rep.OK || !rep.Capabilities.Embedding || rep.Dimension <= 0 {
		t.Fatalf("embedding probe failed: %+v", rep)
	}
	if rep.Dimension != 1024 {
		t.Logf("NOTE BGE-M3 dimension is %d (expected commonly 1024)", rep.Dimension)
	}
	sw, err := rt.Vectors.SwitchToProfile(ctx, prof.ID)
	if err != nil {
		t.Fatalf("switch to embedding profile: %v", err)
	}
	t.Logf("EMBED_SWITCH status=%s generation=%s state=%s note=%q", sw.Status, sw.Generation.ID, sw.Generation.State, sw.Note)
	if sw.Status != "building" || sw.Generation.ID == "" {
		t.Fatalf("expected new embedding generation building, got %+v", sw)
	}
	payload, _ := json.Marshal(map[string]any{"type": "embedding", "generationId": sw.Generation.ID})
	jobID, _, err := rt.Tasks.Enqueue(ctx, "rebuild", "embedding-rebuild:"+sw.Generation.ID, string(payload), time.Time{})
	if err != nil {
		t.Fatalf("enqueue vector rebuild: %v", err)
	}
	t.Logf("EMBED_ENQUEUE job=%s generation=%s", jobID, sw.Generation.ID)
	deadline := time.Now().Add(3 * time.Minute)
	var gen domain.EmbeddingGeneration
	for {
		gen, err = rt.Vectors.GetGeneration(ctx, sw.Generation.ID)
		if err != nil {
			t.Fatal(err)
		}
		if gen.State == "active" || gen.State == "failed" {
			break
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(700 * time.Millisecond)
	}
	t.Logf("EMBED_GENERATION id=%s state=%s dimension=%d model=%s error=%q", gen.ID, gen.State, gen.Dimension, gen.Model, gen.Error)
	if gen.State != "active" {
		jobs, _ := rt.Tasks.List(ctx, 100)
		for _, j := range jobs {
			t.Logf("JOB id=%s kind=%s state=%s attempts=%d error=%q pause=%s", j.ID, j.Kind, j.State, j.Attempts, j.LastError, j.PauseReason)
		}
		_ = jobID
		t.Fatalf("embedding generation not active: %s %s", gen.State, gen.Error)
	}
	var embCount, chunkCount, wikiEmbCount int
	_ = rt.DB.QueryRowContext(ctx, `SELECT count(*) FROM embeddings WHERE generation_id=?`, gen.ID).Scan(&embCount)
	_ = rt.DB.QueryRowContext(ctx, `SELECT count(*) FROM chunks`).Scan(&chunkCount)
	_ = rt.DB.QueryRowContext(ctx, `SELECT count(*) FROM embeddings e JOIN chunks ch ON ch.id=e.chunk_id WHERE e.generation_id=? AND ch.wiki_id=?`, gen.ID, liveWikiID).Scan(&wikiEmbCount)
	t.Logf("EMBED_COUNTS embedded=%d allChunks=%d wikiEmbedded=%d", embCount, chunkCount, wikiEmbCount)
	if embCount != chunkCount || embCount == 0 || wikiEmbCount == 0 {
		t.Fatalf("embedding coverage mismatch %d/%d wiki=%d", embCount, chunkCount, wikiEmbCount)
	}
	active, err := rt.Vectors.ActiveGeneration(ctx)
	if err != nil || active == nil || active.ID != gen.ID {
		t.Fatalf("active generation mismatch: %+v err=%v", active, err)
	}
	assign, _ := rt.Models.Assignments(ctx)
	t.Logf("ASSIGNMENTS embedding=%s chat=%s", assign.Embedding, assign.Chat)
	// Semantic query: no exact fan / 风扇 keyword, forcing actual vector contribution.
	q := "在拥挤车厢里排队觉得暑热难耐时，怎样用一个小电器让自己凉快一些？"
	resp, err := rt.Search.Search(ctx, domain.SearchRequest{Query: q, Filter: domain.SearchFilter{Scope: "current", ProductID: prod.ID}, Limit: 10})
	if err != nil {
		t.Fatalf("hybrid search: %v", err)
	}
	t.Logf("SEARCH mode=%s vectorUsed=%v degraded=%v reranked=%v total=%d note=%q terms=%v", resp.Mode, resp.VectorUsed, resp.Degraded, resp.Reranked, resp.Total, resp.Note, resp.Terms)
	for i, h := range resp.Hits {
		if i >= 5 {
			break
		}
		t.Logf("HIT[%d] kind=%s case=%s title=%q matchedBy=%q score=%.5f excerpt=%q", i, h.SourceKind, h.SourceID, h.Title, h.MatchedBy, h.Score, trimLive(h.Excerpt, 120))
	}
	if !resp.VectorUsed || resp.Degraded {
		t.Fatalf("hybrid vector path not used: vectorUsed=%v degraded=%v note=%s", resp.VectorUsed, resp.Degraded, resp.Note)
	}
	if resp.Mode != "hybrid-rrf" {
		t.Fatalf("unexpected search mode %q", resp.Mode)
	}
	if len(resp.Hits) == 0 {
		t.Fatal("no semantic hits")
	}
	for _, h := range resp.Hits {
		if h.SourceID == other.ID {
			t.Fatalf("scope=current leaked other product hit %s", h.SourceID)
		}
	}
	// Wiki semantic candidates use their own current-ready/scope-filtered path.
	wikiHits, err := rt.Search.WikiVectorCandidates(ctx, domain.SearchRequest{Query: "用随风飘动的纸条把视线引向桌边的小电器", Filter: domain.SearchFilter{Scope: "current", ProductID: prod.ID}}, 10)
	if err != nil {
		t.Fatalf("wiki vector candidates: %v", err)
	}
	foundLiveWiki := false
	for _, h := range wikiHits {
		t.Logf("WIKI_VECTOR_HIT kind=%s id=%s title=%q matchedBy=%q score=%.5f", h.SourceKind, h.SourceID, h.Title, h.MatchedBy, h.Score)
		if h.SourceKind == "wiki" && h.SourceID == liveWikiID {
			foundLiveWiki = true
		}
	}
	if !foundLiveWiki {
		t.Fatalf("real Wiki vector candidate not found: %+v", wikiHits)
	}

	// Optional rerank with SiliconFlow bge-reranker-v2-m3 on the same provider.
	rprof, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "SiliconFlow Reranker 实测", Protocol: "rerank", BaseURL: "https://api.siliconflow.cn/v1", Model: "BAAI/bge-reranker-v2-m3", APIKey: key})
	if err != nil {
		t.Fatalf("save rerank profile: %v", err)
	}
	rrep, err := rt.Models.Verify(ctx, rprof.ID)
	if err != nil {
		t.Fatalf("verify rerank: %v", err)
	}
	for _, c := range rrep.Checks {
		t.Logf("RERANK_PROBE %s %s %dms %s", c.Key, c.Status, c.LatencyMs, c.Detail)
	}
	t.Logf("RERANK_PROBE ok=%v caps=%+v error=%s/%s", rrep.OK, rrep.Capabilities, rrep.ErrorCode, rrep.ErrorMessage)
	if !rrep.OK || !rrep.Capabilities.Rerank {
		t.Fatalf("reranker probe failed: %+v", rrep)
	}
	if err := rt.Models.Assign(ctx, domain.RoleRerank, rprof.ID); err != nil {
		t.Fatalf("assign rerank: %v", err)
	}
	respR, err := rt.Search.Search(ctx, domain.SearchRequest{Query: q, Filter: domain.SearchFilter{Scope: "current", ProductID: prod.ID}, Limit: 10})
	if err != nil {
		t.Fatalf("rerank search: %v", err)
	}
	t.Logf("SEARCH_WITH_RERANK mode=%s reranked=%v degraded=%v total=%d note=%q", respR.Mode, respR.Reranked, respR.Degraded, respR.Total, respR.Note)
	for i, h := range respR.Hits {
		if i >= 5 {
			break
		}
		t.Logf("RERANK_HIT[%d] title=%q matchedBy=%q score=%.5f", i, h.Title, h.MatchedBy, h.Score)
	}
	if !respR.Reranked || respR.Mode != "hybrid-rrf+rerank" || respR.Degraded {
		t.Fatalf("real rerank path not used: %+v", respR)
	}

	// Keyword-only fallback must remain available after unbinding embedding role.
	if _, err := rt.Vectors.SwitchToProfile(ctx, ""); err != nil {
		t.Fatalf("unbind embedding: %v", err)
	}
	// The same semantic query with the embedding role unbound must not use vector search.
	respNoVec, err := rt.Search.Search(ctx, domain.SearchRequest{Query: q, Filter: domain.SearchFilter{Scope: "current", ProductID: prod.ID}, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SEARCH_AFTER_UNBIND_SAME_QUERY mode=%s vectorUsed=%v degraded=%v total=%d", respNoVec.Mode, respNoVec.VectorUsed, respNoVec.Degraded, respNoVec.Total)
	if respNoVec.VectorUsed {
		t.Fatalf("unbind still used vectors: %+v", respNoVec)
	}
	// Vector is unbound now, so vectorCandidates marks graceful degradation while keyword search still runs.
	if !respNoVec.Degraded {
		t.Logf("note: no-embedding search did not set degraded flag")
	}
	if respNoVec.Total != 0 {
		t.Fatalf("semantic query still found hits after unbind (keyword unexpectedly matched): %+v", hitMatchedBy(respNoVec.Hits))
	}
	resp2, err := rt.Search.Search(ctx, domain.SearchRequest{Query: "露营 帐篷 风扇", Filter: domain.SearchFilter{Scope: "current", ProductID: prod.ID}, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("SEARCH_AFTER_UNBIND mode=%s vectorUsed=%v degraded=%v total=%d", resp2.Mode, resp2.VectorUsed, resp2.Degraded, resp2.Total)
	if resp2.VectorUsed || resp2.Total == 0 {
		t.Fatalf("unbind keyword fallback failed: %+v", resp2)
	}
}

func trimLive(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}
func hitMatchedBy(hs []domain.SearchHit) []string {
	out := []string{}
	for _, h := range hs {
		out = append(out, h.MatchedBy)
	}
	sort.Strings(out)
	return out
}

var _ = fmt.Sprintf
