package retrieval_test

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/retrieval"
)

func vecForText(text string, dim int) []float64 {
	v := []float64{0.05, 0.05, 0.05, 0.05}
	if dim == 3 {
		v = []float64{0.05, 0.05, 0.05}
	}
	if strings.Contains(text, "风扇") || strings.Contains(strings.ToLower(text), "fan") || strings.Contains(text, "折叠") || strings.Contains(text, "桌面") || strings.Contains(text, "电脑") || strings.Contains(text, "降温") {
		v[0] += 1
	}
	if dim == 4 {
		if strings.Contains(text, "相机") || strings.Contains(strings.ToLower(text), "camera") || strings.Contains(text, "旅行") {
			v[1] += 1
		}
		if strings.Contains(text, "开场") || strings.Contains(text, "纸带") || strings.Contains(strings.ToLower(text), "hook") || strings.Contains(text, "悬念") {
			v[2] += 1
		}
		if strings.Contains(text, "音响") || strings.Contains(text, "节拍") || strings.Contains(text, "声音") || strings.Contains(strings.ToLower(text), "audio") {
			v[3] += 1
		}
	}
	return v
}

type vecProvider struct {
	srv            *httptest.Server
	failEmbeddings atomic.Bool
}

func newVectorProvider(t *testing.T) *vecProvider {
	t.Helper()
	vp := &vecProvider{}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&body)
		stream := false
		_ = json.Unmarshal(body["stream"], &stream)
		if stream {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, part := range []string{`{"choices":[{"delta":{"content":"O"}}]}`, `{"choices":[{"delta":{"content":"K"},"finish_reason":"stop"}]}`} {
				_, _ = io.WriteString(w, "data: "+part+"\n\n")
			}
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		if tools, ok := body["tools"]; ok && len(tools) > 0 {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"viralmind_ping","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`)
	})
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		if vp.failEmbeddings.Load() {
			http.Error(w, "embedding unavailable", 500)
			return
		}
		var req struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad", 400)
			return
		}
		dim := 4
		if req.Model == "embedding-small" {
			dim = 3
		}
		data := make([]map[string]any, len(req.Input))
		for i, text := range req.Input {
			v := vecForText(text, dim)
			data[i] = map[string]any{"index": i, "embedding": v}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
	mux.HandleFunc("/v1/rerank", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Documents []string `json:"documents"`
			TopN      int      `json:"top_n"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		results := make([]map[string]any, 0, len(req.Documents))
		for i := len(req.Documents) - 1; i >= 0; i-- {
			results = append(results, map[string]any{"index": i, "relevance_score": float64(i+1) / 10.0})
		}
		if req.TopN > 0 && len(results) > req.TopN {
			results = results[:req.TopN]
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	})
	vp.srv = httptest.NewServer(mux)
	t.Cleanup(vp.srv.Close)
	return vp
}

func (e *searchEnv) attachModels(t *testing.T) (*model.Service, *retrieval.VectorService) {
	t.Helper()
	creds, err := credentials.NewDPAPIStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ms := model.NewService(e.db, creds)
	vs := retrieval.NewVectorService(e.db, ms)
	e.search.Models = ms
	e.search.Vectors = vs
	return ms, vs
}

func (e *searchEnv) addEmbeddingProfile(t *testing.T, ms *model.Service, baseURL, modelID, key string) (domain.ModelProfile, domain.ModelTestReport) {
	t.Helper()
	ctx := e.ctx
	p, err := ms.Save(ctx, domain.ModelProfileInput{DisplayName: modelID, Protocol: "openai", BaseURL: baseURL, Model: modelID, APIKey: key, AllowLoopbackHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := ms.Verify(ctx, p.ID)
	if err != nil {
		t.Fatalf("verify embedding profile: %v", err)
	}
	if !rep.OK || !rep.Capabilities.Embedding {
		t.Fatalf("embedding verify failed: %+v", rep)
	}
	return p, rep
}

func TestVectorHybridSearchGenerationIsolationAndRerank(t *testing.T) {
	ctx := context.Background()
	env := newSearchEnv(t)
	ms, vs := env.attachModels(t)
	vp := newVectorProvider(t)
	base := vp.srv.URL + "/v1"
	p4, rep4 := env.addEmbeddingProfile(t, ms, base, "embedding-test", "sk-vector-test-key")
	if rep4.Dimension != 4 {
		t.Fatalf("dimension=%d", rep4.Dimension)
	}

	// No active generation: search must stay keyword-only and not claim vector.
	pre := env.mustSearch(t, domain.SearchRequest{Query: "电脑旁边必备的降温利器"})
	if pre.VectorUsed {
		t.Fatal("vector claimed before any generation")
	}
	if len(pre.Hits) != 0 {
		t.Fatalf("keyword unexpectedly matched semantic-only query: %+v", pre.Hits)
	}

	sw, err := vs.SwitchToProfile(ctx, p4.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sw.Status != "building" || sw.Generation.State != "building" || sw.Generation.Dimension != 4 {
		t.Fatalf("switch result: %+v", sw)
	}
	if active, _ := vs.ActiveGeneration(ctx); active != nil {
		t.Fatal("active generation changed before build verification")
	}
	if a, _ := ms.Assignments(ctx); a.Embedding == p4.ID {
		t.Fatal("embedding assignment switched before generation activation")
	}
	if err := vs.BuildGeneration(ctx, sw.Generation.ID); err != nil {
		t.Fatalf("build: %v", err)
	}
	active, _ := vs.ActiveGeneration(ctx)
	if active == nil || active.ID != sw.Generation.ID || active.State != "active" {
		t.Fatalf("not active: %+v", active)
	}
	if a, _ := ms.Assignments(ctx); a.Embedding != p4.ID {
		t.Fatalf("embedding assignment=%s", a.Embedding)
	}
	var totalChunks, embedded int
	_ = env.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks`).Scan(&totalChunks)
	_ = env.db.QueryRowContext(ctx, `SELECT count(*) FROM embeddings WHERE generation_id=?`, active.ID).Scan(&embedded)
	if totalChunks == 0 || embedded != totalChunks {
		t.Fatalf("embedding coverage %d/%d", embedded, totalChunks)
	}

	// Semantic-only query now reaches the product through vector candidates.
	sem := env.mustSearch(t, domain.SearchRequest{Query: "电脑旁边必备的降温利器"})
	if !sem.VectorUsed || sem.Mode != "hybrid-rrf" || !hitIDs(sem)[env.a1.ID] {
		t.Fatalf("semantic hybrid search: mode=%s vector=%v hits=%v", sem.Mode, sem.VectorUsed, hitIDs(sem))
	}
	if sem.Hits[0].MatchedBy != "hybrid-rrf" || sem.Hits[0].Score <= 0 {
		t.Fatalf("fused evidence: %+v", sem.Hits[0])
	}

	// FTS and vector paths both contribute, with no duplicate source document.
	mix := env.mustSearch(t, domain.SearchRequest{Query: "手持风扇"})
	seen := map[string]bool{}
	for _, h := range mix.Hits {
		if seen[h.SourceID] {
			t.Fatalf("duplicate source in fused result: %s", h.SourceID)
		}
		seen[h.SourceID] = true
	}
	if !mix.VectorUsed || !hitIDs(mix)[env.a1.ID] || !hitIDs(mix)[env.a2.ID] {
		t.Fatalf("fused mix=%v", hitIDs(mix))
	}
	for _, h := range mix.Hits {
		if h.SourceKind != "case" || h.ChunkID == "" || h.Revision != 1 {
			t.Fatalf("bad fused hit: %+v", h)
		}
	}

	// Scope and tag filters must apply before vector similarity is scored.
	out := env.mustSearch(t, domain.SearchRequest{Query: "电脑旁边必备的降温利器", Filter: domain.SearchFilter{Scope: "current", ProductID: env.pb.ID}})
	for _, h := range out.Hits {
		if h.ProductID != env.pb.ID {
			t.Fatalf("out-of-scope vector hit leaked: %+v", h)
		}
	}
	filtered := env.mustSearch(t, domain.SearchRequest{Query: "电脑旁边必备的降温利器", Filter: domain.SearchFilter{CaseTags: []string{"节奏"}}})
	for _, h := range filtered.Hits {
		if h.SourceID != env.c1.ID {
			t.Fatalf("tag filter bypassed by vector path: %+v", h)
		}
	}

	// Explicitly failed query embedding degrades to keyword results, never errors.
	vp.failEmbeddings.Store(true)
	deg := env.mustSearch(t, domain.SearchRequest{Query: "手持风扇"})
	vp.failEmbeddings.Store(false)
	if !deg.Degraded || deg.VectorUsed || len(deg.Hits) == 0 {
		t.Fatalf("degrade: %+v", deg)
	}

	// Incomplete generation cannot replace the active one.
	_, _ = env.db.ExecContext(ctx, `INSERT INTO embedding_generations(id,profile_id,provider,model,dimension,config_fingerprint,state,error,created_at,updated_at) VALUES('g-incomplete',?,?,?,?,?,'building','','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, p4.ID, p4.DisplayName, p4.Model, 4, p4.ConfigFingerprint)
	if err := vs.ActivateGeneration(ctx, "g-incomplete"); err == nil {
		t.Fatal("incomplete generation was activated")
	}
	if still, _ := vs.ActiveGeneration(ctx); still == nil || still.ID != sw.Generation.ID {
		t.Fatal("incomplete generation replaced the active one")
	}

	// Switching to a different dimension/profile builds in the background; the old
	// generation serves queries unchanged until the new one is valid, then retires.
	p3, rep3 := env.addEmbeddingProfile(t, ms, base, "embedding-small", "sk-vector-test-key")
	if rep3.Dimension != 3 {
		t.Fatalf("small dimension=%d", rep3.Dimension)
	}
	sw2, err := vs.SwitchToProfile(ctx, p3.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sw2.Status != "building" || sw2.Generation.Dimension != 3 {
		t.Fatalf("switch2: %+v", sw2)
	}
	if a, _ := ms.Assignments(ctx); a.Embedding != p4.ID {
		t.Fatalf("old embedding assignment switched too early: %+v", a)
	}
	oldResp := env.mustSearch(t, domain.SearchRequest{Query: "电脑旁边必备的降温利器"})
	if !oldResp.VectorUsed || !hitIDs(oldResp)[env.a1.ID] {
		t.Fatalf("old generation unavailable during build: %+v", oldResp)
	}
	if err := vs.BuildGeneration(ctx, sw2.Generation.ID); err != nil {
		t.Fatal(err)
	}
	active2, _ := vs.ActiveGeneration(ctx)
	if active2 == nil || active2.ID != sw2.Generation.ID || active2.Dimension != 3 {
		t.Fatalf("new active: %+v", active2)
	}
	if old, _ := vs.GetGeneration(ctx, sw.Generation.ID); old.State != "retired" {
		t.Fatalf("old generation state=%s", old.State)
	}
	if a, _ := ms.Assignments(ctx); a.Embedding != p3.ID {
		t.Fatalf("embedding assignment after switch: %+v", a)
	}
	newResp := env.mustSearch(t, domain.SearchRequest{Query: "手持风扇"})
	if !newResp.VectorUsed || len(newResp.Hits) == 0 {
		t.Fatalf("new generation search failed: %+v", newResp)
	}

	// Optional reranker, when assigned, reorders fused candidates and is reported.
	rp, err := ms.Save(ctx, domain.ModelProfileInput{DisplayName: "重排假服务", Protocol: "rerank", BaseURL: base, Model: "rerank-test", APIKey: "sk-vector-test-key", AllowLoopbackHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	rrep, err := ms.Verify(ctx, rp.ID)
	if err != nil || !rrep.Capabilities.Rerank {
		t.Fatalf("verify rerank: %+v err=%v", rrep, err)
	}
	preRerank := env.mustSearch(t, domain.SearchRequest{Query: "风扇"})
	if err := ms.Assign(ctx, domain.RoleRerank, rp.ID); err != nil {
		t.Fatal(err)
	}
	if preRerank.Reranked || preRerank.Mode != "hybrid-rrf" {
		t.Fatalf("before rerank: %+v", preRerank)
	}
	if len(preRerank.Hits) >= 2 {
		withRank := env.mustSearch(t, domain.SearchRequest{Query: "风扇"})
		if !withRank.Reranked || withRank.Mode != "hybrid-rrf+rerank" {
			t.Fatalf("rerank not applied: mode=%s reranked=%v", withRank.Mode, withRank.Reranked)
		}
		if withRank.Hits[0].SourceID != preRerank.Hits[len(preRerank.Hits)-1].SourceID {
			t.Fatalf("reverse reranker did not reorder top candidates")
		}
	}
	_ = math.Sqrt
}
