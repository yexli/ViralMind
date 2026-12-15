package wiki_test

import (
	"bytes"
	"context"
	"database/sql"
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
	"viralmind/internal/store/sqlite"
	"viralmind/internal/tasks"
	"viralmind/internal/wiki"
)

const analysisRaw = "镜头先拍纸带飘起。随后手持折叠风扇进入画面，再折起放在桌面。全程无口播，只用环境声。"

func validAnalysisJSON() string {
	return `{"summary":"用纸带引导视线，连续动作展示折叠与桌面放置。","hook":"镜头先拍纸带飘起。","structure":"随后手持折叠风扇进入画面，再折起放在桌面。","shots":["纸带近景","手持到桌面的连续动作"],"marketing":"无口播的真实场景演示","productExpression":"折叠与桌面放置","creativeTags":["悬念开场","连续动作"],"categories":["real_life","story_twist"],"evidence":[{"field":"hook","quote":"镜头先拍纸带飘起。"},{"field":"structure","quote":"随后手持折叠风扇进入画面，再折起放在桌面。"}],"limitations":"单案例观察，不代表效果已验证。"}`
}

type analysisFake struct {
	srv          *httptest.Server
	mu           sync.Mutex
	queue        []string
	synthReplies []string
	taskCalls    int
	synthCalls   int
	hook         func()
}

func newAnalysisFake(t *testing.T) *analysisFake {
	t.Helper()
	f := &analysisFake{}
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
		isTask := strings.Contains(body, "短视频案例结构分析器") || strings.Contains(body, "自研 Wiki 经验归纳器")
		f.mu.Lock()
		var reply string
		var hook func()
		synthReply := ""
		if strings.Contains(body, "复盘综合员") && len(f.synthReplies) > 0 {
			synthReply = f.synthReplies[0]
			f.synthReplies = f.synthReplies[1:]
			f.synthCalls++
		}
		if isTask {
			f.taskCalls++
			if len(f.queue) > 0 {
				reply = f.queue[0]
				f.queue = f.queue[1:]
			} else {
				reply = validAnalysisJSON()
			}
			hook = f.hook
		}
		f.mu.Unlock()
		if synthReply != "" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": synthReply}, "finish_reason": "stop"}}})
			return
		}
		if hook != nil {
			hook()
		}
		if strings.Contains(body, `"tools"`) && !isTask {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":null,"tool_calls":[{"id":"t1","type":"function","function":{"name":"viralmind_ping","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`)
			return
		}
		if isTask {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": reply}, "finish_reason": "stop"}}})
			return
		}
		if req.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, `data: {"choices":[{"delta":{"content":"OK"}}]}`+"\n\n")
			_, _ = io.WriteString(w, `data: {"choices":[{"delta":{},"finish_reason":"stop"}]}`+"\n\n")
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"OK"},"finish_reason":"stop"}]}`)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func (f *analysisFake) setQueue(items ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queue = append(f.queue[:0], items...)
	f.taskCalls = 0
}
func (f *analysisFake) setHook(h func()) { f.mu.Lock(); defer f.mu.Unlock(); f.hook = h }

func (f *analysisFake) setSynthReplies(items ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.synthReplies = append(f.synthReplies[:0], items...)
}

type analysisEnv struct {
	ctx        context.Context
	db         *sqlite.DB
	svc        *wiki.AnalysisService
	cases      *knowledge.CaseService
	models     *model.Service
	fake       *analysisFake
	product    domain.Product
	caseDetail domain.CaseDetail
}

func newAnalysisEnv(t *testing.T, autoAnalyze bool) *analysisEnv {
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
	if !autoAnalyze {
		if _, err := db.ExecContext(ctx, `UPDATE settings SET value='0' WHERE key='auto.analyze'`); err != nil {
			t.Fatal(err)
		}
	}
	ps := product.NewService(db, paths)
	cs := knowledge.NewCaseService(db)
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
	p, err := ps.Save(ctx, domain.ProductInput{Name: "折叠手持风扇", ImageAssetID: a.ID, Tags: []string{"夏日出行"}})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cs.Save(ctx, domain.CaseSaveInput{ProductID: p.ID, Title: "纸带悬念开场", RawText: analysisRaw, Tags: []string{"悬念开场"}})
	if err != nil {
		t.Fatal(err)
	}
	fake := newAnalysisFake(t)
	creds, err := credentials.NewDPAPIStore(filepath.Join(root, "creds"))
	if err != nil {
		t.Fatal(err)
	}
	ms := model.NewService(db, creds)
	prof, err := ms.Save(ctx, domain.ModelProfileInput{DisplayName: "分析假服务", Protocol: "openai", BaseURL: fake.srv.URL + "/v1", Model: "analysis-test", APIKey: "sk-analysis-test", AllowLoopbackHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := ms.Verify(ctx, prof.ID)
	if err != nil || !rep.Capabilities.Chat {
		t.Fatalf("verify: %+v err=%v", rep, err)
	}
	if err := ms.Assign(ctx, domain.RoleChat, prof.ID); err != nil {
		t.Fatal(err)
	}
	return &analysisEnv{ctx: ctx, db: db, svc: wiki.NewAnalysisService(db, ms), cases: cs, models: ms, fake: fake, product: p, caseDetail: c}
}

func TestAnalysisValidationEvidenceAxesAndCurrentPointer(t *testing.T) {
	e := newAnalysisEnv(t, false)
	ctx := e.ctx
	v, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if v.Revision != 1 || len(v.Structured.Categories) != 2 || v.Structured.Hook == "" {
		t.Fatalf("view=%+v", v)
	}
	if len(v.Structured.Evidence) != 2 || v.Structured.Evidence[0].Quote == "" {
		t.Fatalf("evidence=%+v", v.Structured.Evidence)
	}
	var axes int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM analysis_axes WHERE analysis_id=?`, v.AnalysisID).Scan(&axes)
	if axes != 2 {
		t.Fatalf("axes=%d", axes)
	}
	d, _ := e.cases.Get(ctx, e.caseDetail.ID)
	if d.AnalysisStatus != "analyzed" {
		t.Fatalf("analysis status=%s", d.AnalysisStatus)
	}
	var ptr int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM case_analysis_current WHERE case_id=? AND revision=1`, e.caseDetail.ID).Scan(&ptr)
	if ptr != 1 {
		t.Fatal("current pointer not one")
	}

	// Reanalysis replaces the single current pointer but keeps history immutable.
	v2, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v2.AnalysisID == v.AnalysisID {
		t.Fatal("reanalysis reused analysis id")
	}
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM case_analysis_current WHERE case_id=? AND revision=1`, e.caseDetail.ID).Scan(&ptr)
	if ptr != 1 {
		t.Fatalf("current pointers=%d", ptr)
	}
	var total int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM case_analyses WHERE case_id=?`, e.caseDetail.ID).Scan(&total)
	if total != 2 {
		t.Fatalf("history analyses=%d", total)
	}
}

func TestAnalysisRejectsUnmatchedEvidenceAndStaleRevision(t *testing.T) {
	e := newAnalysisEnv(t, false)
	ctx := e.ctx
	bad := strings.ReplaceAll(validAnalysisJSON(), "镜头先拍纸带飘起。", "原文没有这句。")
	e.fake.setQueue(bad, bad)
	if _, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID); err == nil {
		t.Fatal("unmatched evidence accepted")
	}
	var n int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM case_analysis_current WHERE case_id=?`, e.caseDetail.ID).Scan(&n)
	if n != 0 {
		t.Fatal("invalid analysis set a current pointer")
	}

	// Unknown category also fails validation.
	e.fake.setQueue(strings.Replace(validAnalysisJSON(), `"real_life"`, `"invented_category"`, 1), strings.Replace(validAnalysisJSON(), `"real_life"`, `"invented_category"`, 1))
	if _, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID); err == nil {
		t.Fatal("invalid category accepted")
	}

	// A response that arrives after a source revision cannot publish.
	e.fake.setQueue(validAnalysisJSON())
	e.fake.setHook(func() {
		_, _ = e.cases.Save(ctx, domain.CaseSaveInput{ID: e.caseDetail.ID, ProductID: e.product.ID, Title: "改版", RawText: analysisRaw + "随后镜头再切回桌面。", Tags: []string{"悬念开场"}})
	})
	_, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID)
	e.fake.setHook(nil)
	if err == nil {
		t.Fatal("stale analysis response was accepted")
	}
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM case_analysis_current WHERE case_id=? AND revision=2`, e.caseDetail.ID).Scan(&n)
	if n != 0 {
		t.Fatal("old response published onto new revision")
	}

	jobErr := e.svc.HandleJob(ctx, tasks.Job{PayloadJSON: `{"caseId":"` + e.caseDetail.ID + `","revision":1,"templateVersion":"case-analysis-v1"}`})
	var te *tasks.TaskError
	if !errorsAs(jobErr, &te) || !te.Supersede {
		t.Fatalf("stale job handling=%v", jobErr)
	}
}

func TestAutoAnalyzeJobRetriesThenPublishes(t *testing.T) {
	e := newAnalysisEnv(t, true)
	ctx := e.ctx
	// newAnalysisEnv created the case before model assignment; drop that pre-model job
	// and enqueue one with the assigned chat fingerprint for this retry test.
	if _, err := e.db.ExecContext(ctx, `DELETE FROM jobs WHERE kind='analyze'`); err != nil {
		t.Fatal(err)
	}
	jobID, err := e.svc.Enqueue(ctx, e.caseDetail.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(`{not json`, `{still invalid`, validAnalysisJSON())
	store := tasks.NewStore(e.db, "test-analysis-worker")
	store.Jitter = func(time.Duration) time.Duration { return 0 }
	eng := tasks.NewEngine(store, 1)
	eng.PollInterval = 10 * time.Millisecond
	if err := eng.Register("analyze", e.svc.HandleJob); err != nil {
		t.Fatal(err)
	}
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = eng.Stop(c)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		j, err := store.Get(ctx, jobID)
		if err != nil {
			t.Fatal(err)
		}
		if j.State == "succeeded" {
			if j.Attempts != 2 {
				t.Fatalf("attempts=%d", j.Attempts)
			}
			break
		}
		if j.State == "failed" {
			t.Fatalf("job failed early: %+v", j)
		}
		if time.Now().After(deadline) {
			t.Fatalf("job state=%s attempts=%d", j.State, j.Attempts)
		}
		time.Sleep(20 * time.Millisecond)
	}
	v, err := e.svc.GetCurrent(ctx, e.caseDetail.ID)
	if err != nil || v.Revision != 1 {
		t.Fatalf("published analysis: %+v err=%v", v, err)
	}
}

func errorsAs(err error, target **tasks.TaskError) bool {
	for err != nil {
		if te, ok := err.(*tasks.TaskError); ok {
			*target = te
			return true
		}
		type unwrapper interface{ Unwrap() error }
		if u, ok := err.(unwrapper); ok {
			err = u.Unwrap()
		} else {
			return false
		}
	}
	return false
}

var _ = sql.ErrNoRows
