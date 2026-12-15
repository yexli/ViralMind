package creative

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"viralmind/internal/domain"
	"viralmind/internal/knowledge"
	"viralmind/internal/model"
	"viralmind/internal/platform"
	"viralmind/internal/platform/credentials"
	"viralmind/internal/product"
	"viralmind/internal/retrieval"
	"viralmind/internal/store/sqlite"
)

type chatFake struct {
	srv          *httptest.Server
	mu           sync.Mutex
	queue        []string
	agentReplies []string
	aiReplies    []string
	calls        int
	taskCalls    int
	agentCalls   int
	bodyLog      []string
}

func newChatFake(t *testing.T) *chatFake {
	t.Helper()
	f := &chatFake{}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[{"index":0,"embedding":[0.1,0.2,0.3]}]}`)
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body := string(b)
		var req struct {
			Stream bool `json:"stream"`
		}
		_ = json.Unmarshal(b, &req)
		f.mu.Lock()
		f.calls++
		isTask := strings.Contains(body, "【产品快照】") || strings.Contains(body, "原任务如下")
		var reply string
		if isTask {
			f.taskCalls++
			f.bodyLog = append(f.bodyLog, body)
			if len(f.queue) > 0 {
				reply = f.queue[0]
				f.queue = f.queue[1:]
			} else {
				reply = `{"reply":"missing fixture","creatives":[]}`
			}
		}
		agentReply := ""
		if !isTask && strings.Contains(body, `"tools"`) && len(f.agentReplies) > 0 {
			agentReply = f.agentReplies[0]
			f.agentReplies = f.agentReplies[1:]
			f.agentCalls++
		}
		aiReply := ""
		if !isTask && strings.Contains(body, "短视频创意结构复核员") && len(f.aiReplies) > 0 {
			aiReply = f.aiReplies[0]
			f.aiReplies = f.aiReplies[1:]
		}
		f.mu.Unlock()
		if aiReply != "" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": aiReply}, "finish_reason": "stop"}}})
			return
		}
		if agentReply != "" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, agentReply)
			return
		}
		if strings.Contains(body, `"tools"`) && !isTask {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"c1","type":"function","function":{"name":"viralmind_ping","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`)
			return
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			fl, _ := w.(http.Flusher)
			content := "OK"
			if isTask {
				content = reply
			}
			chunks := splitForTest(content, 36)
			for _, ch := range chunks {
				d, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": ch}}}})
				_, _ = io.WriteString(w, "data: "+string(d)+"\n\n")
				if fl != nil {
					fl.Flush()
				}
			}
			_, _ = io.WriteString(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`+"\n\n")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		content := "OK"
		if isTask {
			content = reply
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": content}, "finish_reason": "stop"}}})
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func splitForTest(s string, n int) []string {
	r := []rune(s)
	var out []string
	for i := 0; i < len(r); i += n {
		j := i + n
		if j > len(r) {
			j = len(r)
		}
		out = append(out, string(r[i:j]))
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

func (f *chatFake) setQueue(items ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queue = append(f.queue[:0], items...)
	f.taskCalls = 0
	f.bodyLog = nil
}
func (f *chatFake) setAgentReplies(items ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.agentReplies = append(f.agentReplies[:0], items...)
	f.agentCalls = 0
}

func (f *chatFake) setAICompareReplies(items ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.aiReplies = append(f.aiReplies[:0], items...)
}

func (f *chatFake) agentCallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.agentCalls
}

func (f *chatFake) bodies() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.bodyLog...)
}

type chatEnv struct {
	ctx        context.Context
	db         *sqlite.DB
	svc        *Service
	products   *product.Service
	cases      *knowledge.CaseService
	models     *model.Service
	fake       *chatFake
	product    domain.Product
	factID     string
	caseDetail domain.CaseDetail
	events     []map[string]any
	eventMu    sync.Mutex
}

func newChatEnv(t *testing.T) *chatEnv {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	paths, err := platform.ResolvePaths(filepath.Join(root, "data"))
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
	ps := product.NewService(db, paths)
	cases := knowledge.NewCaseService(db)
	search := retrieval.NewSearchService(db)
	creds, err := credentials.NewDPAPIStore(filepath.Join(root, "creds"))
	if err != nil {
		t.Fatal(err)
	}
	models := model.NewService(db, creds)
	img := image.NewRGBA(image.Rect(0, 0, 220, 220))
	for y := 0; y < 220; y++ {
		for x := 0; x < 220; x++ {
			img.Set(x, y, color.RGBA{250, 250, 250, 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	a, err := ps.ImportImage(ctx, buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	p, err := ps.Save(ctx, domain.ProductInput{Name: "折叠手持风扇", Description: "通勤与桌面使用。", ImageAssetID: a.ID, Tags: []string{"夏日出行", "小家电"}, Facts: []domain.ProductFactInput{{Kind: "confirmed", Text: "手柄可折叠，支持手持和桌面放置。"}, {Kind: "forbidden", Text: "静音无声、续航一整天。"}}})
	if err != nil {
		t.Fatal(err)
	}
	var factID string
	for _, f := range p.Facts {
		if f.Kind == "confirmed" {
			factID = f.ID
			break
		}
	}
	c, err := cases.Save(ctx, domain.CaseSaveInput{ProductID: p.ID, Title: "纸带悬念开场", RawText: "开场让纸带先动起来，镜头沿桌边寻找风源，最后出现折叠手持风扇放到桌面。", Tags: []string{"悬念开场", "近景"}})
	if err != nil {
		t.Fatal(err)
	}
	f := newChatFake(t)
	profile, err := models.Save(ctx, domain.ModelProfileInput{DisplayName: "对话假服务", Protocol: "openai", BaseURL: f.srv.URL + "/v1", Model: "chat-test", APIKey: "sk-chat-test", AllowLoopbackHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := models.Verify(ctx, profile.ID)
	if err != nil || !rep.Capabilities.Chat || !rep.Capabilities.Streaming {
		t.Fatalf("verify fake chat: %+v err=%v", rep, err)
	}
	if err := models.Assign(ctx, domain.RoleChat, profile.ID); err != nil {
		t.Fatal(err)
	}
	ce := &chatEnv{ctx: ctx, db: db, products: ps, cases: cases, models: models, fake: f, product: p, factID: factID, caseDetail: c}
	ce.svc = NewService(db, ps, search, models)
	ce.svc.Emit = func(event string, payload any) {
		ce.eventMu.Lock()
		defer ce.eventMu.Unlock()
		if m, ok := payload.(map[string]any); ok {
			cp := map[string]any{"event": event}
			for k, v := range m {
				cp[k] = v
			}
			ce.events = append(ce.events, cp)
		}
	}
	return ce
}

func validReplyForTest(factID string, evidenceIDs []string, duration int) string {
	segs := []map[string]any{{"startSec": 0, "endSec": 3, "label": "开场", "content": "纸带先飞起。"}, {"startSec": 3, "endSec": 12, "label": "展开", "content": "镜头沿桌面寻找风源。"}, {"startSec": 12, "endSec": duration, "label": "收尾", "content": "折叠手持风扇放上桌面。"}}
	if duration == 0 {
		segs = []map[string]any{}
	}
	c := map[string]any{"title": "风从哪里来", "type": "悬念开场", "hook": "纸带突然飘动。", "development": "镜头沿桌边找到风扇。", "ending": "风扇折起放在桌面。", "visualNotes": "手持近景与桌面全景。", "productFit": "展示可折叠与桌面放置。", "tags": []string{"悬念", "桌面"}, "evidenceIds": evidenceIDs, "innovationNotes": "换用纸带引导视线。", "uncertainty": "桌面实际环境待拍摄确认。", "segments": segs, "claimRefs": []string{factID}}
	if factID == "" {
		c["claimRefs"] = []string{}
	}
	b, _ := json.Marshal(map[string]any{"reply": "已根据产品事实与可用证据生成。", "creatives": []any{c}})
	return string(b)
}

func (e *chatEnv) waitTurn(t *testing.T, id string, timeout time.Duration) domain.TurnView {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		tv, err := e.svc.GetTurn(e.ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		switch tv.State {
		case "succeeded", "failed", "cancelled", "interrupted":
			return tv
		}
		if time.Now().After(deadline) {
			t.Fatalf("turn state stuck at %s", tv.State)
		}
		time.Sleep(8 * time.Millisecond)
	}
}

func TestChatStartUsesSnapshotEvidenceAndCommitsVersion(t *testing.T) {
	e := newChatEnv(t)
	e.fake.setQueue(validReplyForTest(e.factID, []string{"E1"}, 15))
	req := domain.ChatRequest{ProductID: e.product.ID, Message: "给折叠手持风扇写 15 秒通勤创意，不露脸不口播。", Mode: "smart", Scope: "smart", Strength: "smart", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15, Audience: "通勤人群", Restrictions: []string{"不露脸", "无口播"}}}
	started, err := e.svc.StartChat(e.ctx, req)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	tv := e.waitTurn(t, started.TurnID, 4*time.Second)
	if tv.State != "succeeded" || tv.Error != "" {
		t.Fatalf("turn failed: %+v", tv)
	}
	if len(tv.Creatives) != 1 {
		t.Fatalf("creatives=%d", len(tv.Creatives))
	}
	v := tv.Creatives[0]
	if v.Outline.Title != "风从哪里来" || v.VersionNo != 1 || v.ParentVersionID != "" || v.Status != "succeeded" {
		t.Fatalf("version: %+v", v)
	}
	if len(v.Evidence) != 1 || v.Evidence[0].SourceID != e.caseDetail.ID || v.Evidence[0].Revision != 1 || v.Evidence[0].Quote == "" {
		t.Fatalf("evidence: %+v", v.Evidence)
	}
	if v.Evidence[0].ExcerptHash != sha256HexText(v.Evidence[0].Quote) {
		t.Fatal("excerpt hash does not match quote")
	}
	if len(v.Outline.EvidenceIDs) != 1 || v.Outline.EvidenceIDs[0] != v.Evidence[0].ID {
		t.Fatalf("outline evidence ids not mapped: %+v", v.Outline.EvidenceIDs)
	}
	if v.Outline.ClaimRefs[0] != e.factID {
		t.Fatal("claim ref was not preserved")
	}
	if len(tv.FactsSnapshot) != 2 || tv.FactsSnapshot[0].Kind != "confirmed" {
		t.Fatalf("facts snapshot: %+v", tv.FactsSnapshot)
	}
	if tv.Scope != "current" || tv.StrengthUsed == "" {
		t.Fatalf("plan fields: scope=%s strength=%s", tv.Scope, tv.StrengthUsed)
	}
	if len(tv.References) != 1 || !tv.References[0].Used || tv.References[0].SourceID != e.caseDetail.ID {
		t.Fatalf("turn references: %+v", tv.References)
	}
	sess, err := e.svc.GetSession(e.ctx, started.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sess.Turns) != 1 || sess.Session.Title != "风从哪里来" || sess.Turns[0].Reply == "" {
		t.Fatalf("session: %+v", sess.Session)
	}
	bodies := e.fake.bodies()
	if len(bodies) != 1 {
		t.Fatalf("task calls=%d", len(bodies))
	}
	for _, want := range []string{"【产品快照】", e.factID, "不露脸", "无口播", "不可信原文", "E1"} {
		if !strings.Contains(bodies[0], want) {
			t.Fatalf("prompt missing %q", want)
		}
	}
	e.eventMu.Lock()
	defer e.eventMu.Unlock()
	sawDelta, sawSucceeded := false, false
	for _, ev := range e.events {
		if ev["event"] == "chat:delta" {
			sawDelta = true
		}
		if ev["event"] == "chat:state" && ev["state"] == "succeeded" {
			sawSucceeded = true
		}
	}
	if !sawDelta || !sawSucceeded {
		t.Fatalf("events missing: %+v", e.events)
	}
}

func TestChatAutonomousAndRepairAndInvalidNoVersion(t *testing.T) {
	e := newChatEnv(t)
	// New product with no cases: must stay autonomous rather than switch product.
	a, _ := e.products.ImportImage(e.ctx, pngBytes(t))
	p2, _ := e.products.Save(e.ctx, domain.ProductInput{Name: "无案例产品", ImageAssetID: a.ID, Tags: []string{"新品"}})
	_ = p2
	auto := validReplyForTest("", nil, 0)
	auto = strings.Replace(auto, "换用纸带引导视线。", "换个角度看桌面。", 1)
	auto = strings.Replace(auto, `"claimRefs":[""]`, `"claimRefs":[]`, 1)
	e.fake.setQueue(auto)
	st, err := e.svc.StartChat(e.ctx, domain.ChatRequest{ProductID: p2.ID, Message: "给这个新品想一个创意。", Mode: "quick", Scope: "smart", Strength: "smart", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	tv := e.waitTurn(t, st.TurnID, 3*time.Second)
	if tv.State != "succeeded" || len(tv.Creatives) != 1 {
		t.Fatalf("autonomous turn: %+v", tv)
	}
	if len(tv.Creatives[0].Evidence) != 0 || len(tv.References) != 0 || !strings.Contains(tv.Creatives[0].Outline.InnovationNotes, "自主") {
		t.Fatalf("autonomous markers missing: %+v", tv.Creatives[0])
	}
	if tv.Scope != "current" {
		t.Fatalf("autonomous scope broadened: %s", tv.Scope)
	}

	// First answer violates forbidden claim and duration; one repair must fix it.
	bad := strings.Replace(validReplyForTest(e.factID, []string{"E1"}, 15), "纸带突然飘动。", "静音无声，纸带突然飘动。", 1)
	bad = strings.Replace(bad, `"endSec":12`, `"endSec":11`, 1)
	bad = strings.Replace(bad, `"endSec":15`, `"endSec":14`, 1)
	e.fake.setQueue(bad, validReplyForTest(e.factID, []string{"E1"}, 15))
	st, err = e.svc.StartChat(e.ctx, domain.ChatRequest{ProductID: e.product.ID, Message: "用纸带和折叠手持风扇写一个通勤创意。", Mode: "quick", Scope: "current", Strength: "recombine", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv = e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "succeeded" || e.fake.taskCalls != 2 {
		t.Fatalf("repair flow: state=%s calls=%d err=%s", tv.State, e.fake.taskCalls, tv.Error)
	}

	// Two invalid answers: explicit failed turn, zero versions and a retryable error.
	before := countVersions(t, e.db)
	e.fake.setQueue(bad, bad)
	st, err = e.svc.StartChat(e.ctx, domain.ChatRequest{ProductID: e.product.ID, Message: "再用纸带和折叠手持风扇写一个创意。", Mode: "quick", Scope: "current", Strength: "recombine", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}})
	if err != nil {
		t.Fatal(err)
	}
	tv = e.waitTurn(t, st.TurnID, 4*time.Second)
	if tv.State != "failed" || tv.ErrorCode != "INVALID_MODEL_OUTPUT" || !tv.Retryable || tv.Error == "" {
		t.Fatalf("invalid outcomes: %+v", tv)
	}
	if after := countVersions(t, e.db); after != before {
		t.Fatalf("invalid output created versions: %d -> %d", before, after)
	}
	retry, err := e.svc.RetryTurn(e.ctx, st.TurnID)
	if err != nil || retry.TurnID == st.TurnID {
		t.Fatalf("retry start: %+v err=%v", retry, err)
	}
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 210, 210))
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
func countVersions(t *testing.T, db *sqlite.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM creative_versions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestValidateBatchRules(t *testing.T) {
	snap := domain.ProductSnapshot{ID: "p", Name: "风扇", Facts: []domain.ProductFact{{ID: "f1", Kind: "confirmed", Text: "手柄可折叠，电池 5000mAh。"}, {ID: "f2", Kind: "forbidden", Text: "静音无声、续航一整天。"}}}
	req := domain.ChatRequest{Count: 1, Brief: domain.CreativeBrief{DurationSec: 15}}
	ev := []evidenceItem{{PromptID: "E1"}}
	base := validReplyForTest("f1", []string{"E1"}, 15)
	var b batchOutput
	if err := json.Unmarshal([]byte(base), &b); err != nil {
		t.Fatal(err)
	}
	if errs := validateBatch(&b, req, snap, ev); len(errs) != 0 {
		t.Fatalf("valid batch rejected: %v", errs)
	}
	for name, mutate := range map[string]func(*batchOutput){
		"unknown evidence":    func(b *batchOutput) { b.Creatives[0].EvidenceIDs = []string{"E9"} },
		"unknown claim":       func(b *batchOutput) { b.Creatives[0].ClaimRefs = []string{"nope"} },
		"forbidden phrase":    func(b *batchOutput) { b.Creatives[0].Hook = "静音无声的享受" },
		"unsupported numeric": func(b *batchOutput) { b.Creatives[0].Hook = "续航 18 小时" },
		"duration mismatch":   func(b *batchOutput) { b.Creatives[0].Segments[2].StartSec = 11; b.Creatives[0].Segments[2].EndSec = 14 },
	} {
		var c batchOutput
		_ = json.Unmarshal([]byte(base), &c)
		mutate(&c)
		if errs := validateBatch(&c, req, snap, ev); len(errs) == 0 {
			t.Fatalf("%s accepted", name)
		}
	}
}
