package model

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"viralmind/internal/domain"
	"viralmind/internal/platform"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/store/sqlite"
)

const testModelKey = "sk-test-model-key-not-real"

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func newGoodProvider(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+testModelKey {
			writeJSON(w, 401, map[string]any{"error": map[string]string{"message": "bad credential"}})
			return
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		body := string(bodyBytes)
		var req struct {
			Stream bool   `json:"stream"`
			Tools  []any  `json:"tools"`
			Model  string `json:"model"`
		}
		_ = json.Unmarshal(bodyBytes, &req)
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			for _, part := range []string{`{"choices":[{"delta":{"role":"assistant","content":"O"}}]}`, `{"choices":[{"delta":{"content":"K"}}]}`, `{"choices":[{"delta":{},"finish_reason":"stop"}]}`} {
				_, _ = io.WriteString(w, "data: "+part+"\n\n")
				if flusher != nil {
					flusher.Flush()
				}
			}
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		if strings.Contains(body, "image_url") {
			writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "red"}}}})
			return
		}
		if len(req.Tools) > 0 {
			writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"finish_reason": "tool_calls", "message": map[string]any{"role": "assistant", "content": nil, "tool_calls": []any{map[string]any{"id": "call_1", "type": "function", "function": map[string]any{"name": "viralmind_ping", "arguments": "{}"}}}}}}})
			return
		}
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "OK"}, "finish_reason": "stop"}}})
	})
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+testModelKey {
			writeJSON(w, 401, map[string]any{"error": map[string]string{"message": "bad credential"}})
			return
		}
		writeJSON(w, 200, map[string]any{"data": []any{map[string]any{"index": 0, "embedding": []float64{0.1, 0.2, 0.3}}}})
	})
	mux.HandleFunc("/v1/rerank", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"results": []any{map[string]any{"index": 1, "relevance_score": 0.9}, map[string]any{"index": 0, "relevance_score": 0.2}}})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestClientStreamingToolCallAccumulationAndIncompleteStream(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, part := range []string{
			`{"choices":[{"delta":{"content":"Hel"}}]}`,
			`{"choices":[{"delta":{"content":"lo"}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"search","arguments":"{\"q\":"}}]}}]}`,
			`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"x\"}"}}]}}]}`,
			`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		} {
			_, _ = io.WriteString(w, "data: "+part+"\n\n")
		}
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()
	c := NewClient(srv.URL, testModelKey, "stream-model")
	c.HTTP = srv.Client()
	var deltas []StreamDelta
	res, err := c.ChatStream(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, func(d StreamDelta) error { deltas = append(deltas, d); return nil })
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if !res.Streamed || res.Content != "Hello" || len(res.ToolCalls) != 1 || res.ToolCalls[0].Function.Arguments != `{"q":"x"}` || res.FinishReason != "tool_calls" {
		t.Fatalf("stream result: %+v", res)
	}
	if res.ToolCalls[0].ID != "call_1" || res.ToolCalls[0].Function.Name != "search" {
		t.Fatalf("tool identity: %+v", res.ToolCalls[0])
	}
	if len(deltas) < 4 {
		t.Fatalf("deltas not passed through: %d", len(deltas))
	}

	// Stream terminated after an unfinished chunk: error, and partial data stays only in memory.
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"partial"}}]}`+"\n\n")
	}))
	defer srv2.Close()
	c2 := NewClient(srv2.URL, "k", "m")
	c2.HTTP = srv2.Client()
	if _, err := c2.ChatStream(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, nil); err == nil {
		t.Fatal("incomplete stream was accepted")
	}

	// A provider that ignores stream=true with JSON is not marked as streamed.
	srv3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "plain"}}}})
	}))
	defer srv3.Close()
	c3 := NewClient(srv3.URL, "k", "m")
	c3.HTTP = srv3.Client()
	r3, err := c3.ChatStream(context.Background(), ChatRequest{Messages: []ChatMessage{{Role: "user", Content: "hi"}}}, nil)
	if err != nil || r3.Streamed || r3.Content != "plain" {
		t.Fatalf("json fallback: %+v err=%v", r3, err)
	}
}

func TestProbeAllCapabilitiesAndVisionAuthorization(t *testing.T) {
	srv := newGoodProvider(t)
	cfg := domain.ModelProfileInput{DisplayName: "Local Fake", Protocol: "openai", BaseURL: srv.URL + "/v1", Model: "good-model", AllowLoopbackHTTP: true}
	report := ProbeCapabilities(context.Background(), cfg, testModelKey, true)
	if !report.OK || !report.Capabilities.Chat || !report.Capabilities.Streaming || !report.Capabilities.Tools || !report.Capabilities.Vision || !report.Capabilities.Embedding {
		t.Fatalf("capabilities missing: %+v checks=%+v", report.Capabilities, report.Checks)
	}
	if report.Dimension != 3 {
		t.Fatalf("dimension=%d", report.Dimension)
	}
	if report.ErrorCode != "" {
		t.Fatalf("unexpected error %s %s", report.ErrorCode, report.ErrorMessage)
	}
	if len(report.Checks) < 5 {
		t.Fatalf("checks=%d", len(report.Checks))
	}

	reportNoVision := ProbeCapabilities(context.Background(), cfg, testModelKey, false)
	if reportNoVision.Capabilities.Vision {
		t.Fatal("vision was probed without upload authorization")
	}
	foundSkipped := false
	for _, ck := range reportNoVision.Checks {
		if ck.Key == "vision" && ck.Status == "skipped" {
			foundSkipped = true
		}
	}
	if !foundSkipped {
		t.Fatalf("vision authorization skip not recorded: %+v", reportNoVision.Checks)
	}

	rcfg := cfg
	rcfg.Protocol = "rerank"
	rr := ProbeCapabilities(context.Background(), rcfg, testModelKey, false)
	if !rr.OK || !rr.Capabilities.Rerank || rr.Capabilities.Chat {
		t.Fatalf("rerank report: %+v", rr)
	}
}

func TestProbe401429TimeoutCancelAndRetryAdvice(t *testing.T) {
	cfgBase := domain.ModelProfileInput{DisplayName: "Fake", Protocol: "openai", BaseURL: "", Model: "m", AllowLoopbackHTTP: true}
	authSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 401, map[string]any{"error": map[string]string{"message": "invalid api key"}})
	}))
	defer authSrv.Close()
	cfg := cfgBase
	cfg.BaseURL = authSrv.URL + "/v1"
	r := ProbeCapabilities(context.Background(), cfg, testModelKey, false)
	if r.OK || r.ErrorCode != domain.CodeUnauthorized {
		t.Fatalf("401 report: ok=%v code=%s msg=%s", r.OK, r.ErrorCode, r.ErrorMessage)
	}
	if strings.Contains(r.ErrorMessage, testModelKey) {
		t.Fatal("secret leaked in report")
	}
	retry, _, pause := RetryAdvice(&HTTPError{StatusCode: 401, Code: ErrCodeUnauthorized})
	if retry || pause != "auth_required" {
		t.Fatalf("401 advice retry=%v pause=%s", retry, pause)
	}

	var rateCalls atomic.Int32
	rateSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rateCalls.Add(1)
		w.Header().Set("Retry-After", "2")
		writeJSON(w, 429, map[string]any{"error": map[string]string{"message": "slow down"}})
	}))
	defer rateSrv.Close()
	cfg = cfgBase
	cfg.BaseURL = rateSrv.URL + "/v1"
	r = ProbeCapabilities(context.Background(), cfg, "k", false)
	if r.OK || r.ErrorCode != domain.CodeRateLimited || r.RetryAfterMs != 2000 {
		t.Fatalf("429 report: %+v", r)
	}
	if rateCalls.Load() != 1 {
		t.Fatalf("probe did not abort after 429: calls=%d", rateCalls.Load())
	}
	retry, after, _ := RetryAdvice(&HTTPError{Code: ErrCodeRateLimited, RetryAfter: 2 * time.Second})
	if !retry || after != 2*time.Second {
		t.Fatalf("429 advice retry=%v after=%v", retry, after)
	}

	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
		w.WriteHeader(200)
	}))
	defer slowSrv.Close()
	cfg = cfgBase
	cfg.BaseURL = slowSrv.URL + "/v1"
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Millisecond)
	r = ProbeCapabilities(ctx, cfg, "k", false)
	cancel()
	if r.OK || r.ErrorCode != domain.CodeTimeout {
		t.Fatalf("timeout report: %+v", r)
	}
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	r = ProbeCapabilities(ctx2, cfg, "k", false)
	if r.OK || r.ErrorCode != domain.CodeCancelled {
		t.Fatalf("cancel report: %+v", r)
	}
}

func newModelServiceTest(t *testing.T) (*Service, *sqlite.DB, *credentials.DPAPIStore) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	paths, err := platform.ResolvePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sqlite.Open(ctx, paths.DBFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Migrate(ctx, ""); err != nil {
		t.Fatal(err)
	}
	creds, err := credentials.NewDPAPIStore(paths.Credentials)
	if err != nil {
		t.Fatal(err)
	}
	return NewService(db, creds), db, creds
}

func TestModelServiceSaveVerifyAssignAndCredentialSafety(t *testing.T) {
	ctx := context.Background()
	svc, db, creds := newModelServiceTest(t)
	srv := newGoodProvider(t)
	base := srv.URL + "/v1"
	_, err := svc.Save(ctx, domain.ModelProfileInput{DisplayName: "No", Protocol: "openai", BaseURL: base, Model: "good-model", APIKey: "k"})
	if err == nil {
		t.Fatal("HTTP loopback without explicit flag accepted")
	}
	_, err = svc.Save(ctx, domain.ModelProfileInput{DisplayName: "No", Protocol: "openai", BaseURL: "http://example.com/v1", Model: "good-model", APIKey: "k", AllowLoopbackHTTP: true})
	if err == nil {
		t.Fatal("non-loopback HTTP accepted")
	}

	p, err := svc.Save(ctx, domain.ModelProfileInput{DisplayName: "Synthetic Good", Protocol: "openai-compatible", BaseURL: base, Model: "good-model", APIKey: testModelKey, AllowLoopbackHTTP: true})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if !p.HasCredential || p.HasCredential == false || p.CredentialMask == "" || p.VerifiedAt != "" {
		t.Fatalf("profile after save: %+v", p)
	}
	list, _ := svc.List(ctx)
	blob, _ := json.Marshal(list)
	if strings.Contains(string(blob), testModelKey) {
		t.Fatal("list leaked API key")
	}
	var ref string
	_ = db.QueryRowContext(ctx, `SELECT credential_ref FROM model_profiles WHERE id=?`, p.ID).Scan(&ref)
	if ref == "" || strings.Contains(ref, testModelKey) {
		t.Fatalf("credential ref invalid: %q", ref)
	}
	var rawRows string
	_ = db.QueryRowContext(ctx, `SELECT group_concat(display_name||protocol||base_url||model||credential_ref||capabilities_json,'|') FROM model_profiles`).Scan(&rawRows)
	if strings.Contains(rawRows, testModelKey) {
		t.Fatal("DB row leaked API key")
	}

	// Unsaved candidate test does not change persisted profile or capabilities.
	r, err := svc.Test(ctx, domain.ModelProfileInput{DisplayName: "Synthetic Good", Protocol: "openai", BaseURL: base, Model: "good-model", APIKey: testModelKey, AllowLoopbackHTTP: true})
	if err != nil || !r.OK || !r.Capabilities.Embedding {
		t.Fatalf("unsaved test: %+v err=%v", r, err)
	}
	p2, _ := svc.Get(ctx, p.ID)
	if p2.VerifiedAt != "" || p2.Capabilities.Chat {
		t.Fatal("unsaved Test mutated profile")
	}

	// Vision capability requires explicit upload setting at verification time.
	if err := svc.Assign(ctx, domain.RoleChat, p.ID); err == nil {
		t.Fatal("assigned before verification")
	}
	_, _ = db.ExecContext(ctx, `UPDATE settings SET value='1' WHERE key='vision.upload_enabled'`)
	v, err := svc.Verify(ctx, p.ID)
	if err != nil || !v.OK || !v.Capabilities.Vision || v.Dimension != 3 {
		t.Fatalf("verify: %+v err=%v", v, err)
	}
	p3, _ := svc.Get(ctx, p.ID)
	if p3.VerifiedAt == "" || !p3.Capabilities.Chat || !p3.Capabilities.Embedding {
		t.Fatalf("verified profile not persisted: %+v", p3)
	}
	for _, role := range []string{domain.RoleChat, domain.RoleEmbedding, domain.RoleVision} {
		if err := svc.Assign(ctx, role, p.ID); err != nil {
			t.Fatalf("assign %s: %v", role, err)
		}
	}
	if err := svc.Assign(ctx, domain.RoleRerank, p.ID); err == nil {
		t.Fatal("rerank assigned without capability")
	}
	a, _ := svc.Assignments(ctx)
	if a.Chat != p.ID || a.Embedding != p.ID || a.Vision != p.ID || a.Rerank != "" {
		t.Fatalf("assignments: %+v", a)
	}
	if _, key, err := svc.Resolve(ctx, domain.RoleChat); err != nil || key != testModelKey {
		t.Fatalf("resolve chat: err=%v match=%v", err, key == testModelKey)
	}
	if err := svc.Delete(ctx, p.ID); codeOfModelErr(err) != domain.CodeInUse {
		t.Fatalf("delete assigned err=%v", err)
	}

	// Changing endpoint without a new key must not forward the old credential.
	other := newGoodProvider(t)
	_, err = svc.Save(ctx, domain.ModelProfileInput{ID: p.ID, DisplayName: "Synthetic Good", Protocol: "openai", BaseURL: other.URL + "/v1", Model: "good-model", AllowLoopbackHTTP: true})
	if err == nil {
		t.Fatal("endpoint change without new API key accepted")
	}
	old, _ := svc.Get(ctx, p.ID)
	if old.BaseURL != base || old.VerifiedAt == "" {
		t.Fatalf("failed update altered config: %+v", old)
	}
	changed, err := svc.Save(ctx, domain.ModelProfileInput{ID: p.ID, DisplayName: "Synthetic Good", Protocol: "openai", BaseURL: other.URL + "/v1", Model: "good-model", APIKey: testModelKey, AllowLoopbackHTTP: true})
	if err != nil {
		t.Fatalf("endpoint change with new key: %v", err)
	}
	if changed.VerifiedAt != "" || changed.Capabilities.Chat {
		t.Fatalf("changed endpoint kept old capabilities: %+v", changed)
	}
	a, _ = svc.Assignments(ctx)
	if a.Chat != "" || a.Embedding != "" || a.Vision != "" {
		t.Fatalf("assignments not cleared after endpoint change: %+v", a)
	}
	if ok, _ := creds.Exists(ctx, ref); ok {
		t.Fatal("old credential was not deleted after replacement")
	}

	for _, role := range domain.ModelRoles {
		if err := svc.Assign(ctx, role, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Delete(ctx, p.ID); err != nil {
		t.Fatalf("delete unassigned: %v", err)
	}
	if _, err := svc.Get(ctx, p.ID); codeOfModelErr(err) != domain.CodeNotFound {
		t.Fatalf("get after delete err=%v", err)
	}
}

func codeOfModelErr(err error) string {
	var ae *domain.AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}
