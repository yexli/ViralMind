//go:build live_test

package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"viralmind/internal/app"
	"viralmind/internal/domain"
)

func liveKey(t *testing.T) string {
	t.Helper()
	p := strings.TrimSpace(os.Getenv("VIRALMIND_LIVE_KEY_FILE"))
	if p == "" {
		t.Skip("live test opt-in: set VIRALMIND_LIVE_KEY_FILE")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal("read live key file: " + err.Error())
	}
	key := strings.TrimSpace(string(b))
	if key == "" {
		t.Fatal("live key file is empty")
	}
	return key
}

func livePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.RGBA{245, 245, 245, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func waitLiveTurn(t *testing.T, ctx context.Context, rt *app.Runtime, turnID string, max time.Duration) domain.TurnView {
	t.Helper()
	startedAt := time.Now()
	deadline := startedAt.Add(max)
	var last domain.TurnView
	lastLog := time.Time{}
	for {
		tv, err := rt.Studio.GetTurn(ctx, turnID)
		if err != nil {
			t.Fatalf("get turn: %v", err)
		}
		last = tv
		if time.Since(lastLog) > 15*time.Second {
			lastLog = time.Now()
			t.Logf("WAIT TURN state=%s elapsed=%s", tv.State, time.Since(startedAt).Round(time.Second))
		}
		switch tv.State {
		case "succeeded", "failed", "cancelled", "interrupted":
			t.Logf("TURN state=%s model=%s errorCode=%s error=%q retryable=%v reply=%q", tv.State, tv.Model, tv.ErrorCode, tv.Error, tv.Retryable, tv.Reply)
			return tv
		}
		if time.Now().After(deadline) {
			t.Fatalf("turn state=%s did not reach terminal within %s", last.State, max)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func TestLiveDeepSeekFlashWorkflow(t *testing.T) {
	key := liveKey(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	rt, err := app.Open(ctx, app.Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("open runtime: %v", err)
	}
	defer func() {
		c, cc := context.WithTimeout(context.Background(), 20*time.Second)
		defer cc()
		_ = rt.Close(c)
	}()
	if err := rt.Start(ctx); err != nil {
		t.Fatalf("start worker: %v", err)
	}
	var toolMu sync.Mutex
	var toolEvents []string
	origEmit := rt.Studio.Emit
	rt.Studio.Emit = func(event string, payload any) {
		if event == "chat:tool" {
			if m, ok := payload.(map[string]any); ok {
				toolMu.Lock()
				toolEvents = append(toolEvents, fmt.Sprintf("tool=%v ok=%v added=%v", m["tool"], m["ok"], m["added"]))
				toolMu.Unlock()
			}
		}
		if origEmit != nil {
			origEmit(event, payload)
		}
	}
	profile, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "DeepSeek Flash 真实测试", Protocol: "openai", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-flash", APIKey: key})
	if err != nil {
		t.Fatalf("save model: %v", err)
	}
	rep, err := rt.Models.Verify(ctx, profile.ID)
	if err != nil {
		t.Fatalf("verify model: %v", err)
	}
	for _, c := range rep.Checks {
		t.Logf("PROBE %s %s %dms %s", c.Key, c.Status, c.LatencyMs, c.Detail)
	}
	t.Logf("PROBE ok=%v caps=%+v error=%s/%s", rep.OK, rep.Capabilities, rep.ErrorCode, rep.ErrorMessage)
	if !rep.OK || !rep.Capabilities.Chat || !rep.Capabilities.Streaming {
		t.Fatalf("DeepSeek Flash probe did not report chat+streaming: %+v", rep)
	}
	if err := rt.Models.Assign(ctx, domain.RoleChat, profile.ID); err != nil {
		t.Fatalf("assign chat: %v", err)
	}
	asset, err := rt.Products.ImportImage(ctx, livePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	prod, err := rt.Products.Save(ctx, domain.ProductInput{Name: "折叠手持风扇（实测）", Description: "用于真实模型链路的合成产品，非用户资料。", ImageAssetID: asset.ID, Tags: []string{"夏日出行", "桌面好物"}, Facts: []domain.ProductFactInput{{Kind: "confirmed", Text: "手柄可折叠，支持手持和桌面放置。"}, {Kind: "confirmed", Text: "采用 USB-C 充电。"}, {Kind: "forbidden", Text: "静音无声、续航一整天。"}}})
	if err != nil {
		t.Fatalf("save product: %v", err)
	}
	texts := []string{
		"镜头先拍一条纸带在桌面飘动，镜头顺着纸带移动找到手持风扇。手拿起风扇按下折叠支架放在桌面，全程无口播只用环境声。",
		"通勤地铁里很闷，主角从包里拿出折叠风扇，先手持吹手腕，再把底部支架展开放在座位上，镜头只拍手和桌面，不露脸。",
		"桌面上三个物件：纸杯、便签、风扇。主播依次移动每个物件，最后把风扇折起收进抽屉。后半段展示折叠后的尺寸。",
	}
	caseIDs := make([]string, 0, len(texts))
	for i, txt := range texts {
		d, err := rt.Cases.Save(ctx, domain.CaseSaveInput{ProductID: prod.ID, Title: []string{"纸带悬念开场", "通勤地铁里的折叠风扇", "桌面物件测试"}[i], RawText: txt, Tags: []string{"悬念开场", "无口播"}[0:1]})
		if err != nil {
			t.Fatalf("save case %d: %v", i, err)
		}
		caseIDs = append(caseIDs, d.ID)
	}
	// Setting one manual pin also exercises real pin validation and manual evidence supply.
	_, _ = rt.Cases.Get(ctx, caseIDs[0])
	analysisDeadline := time.Now().Add(8 * time.Minute)
	for {
		all := true
		for _, id := range caseIDs {
			d, err := rt.Cases.Get(ctx, id)
			if err != nil {
				t.Fatalf("get case: %v", err)
			}
			if d.AnalysisStatus != "analyzed" {
				all = false
			}
		}
		if all {
			break
		}
		if time.Now().After(analysisDeadline) {
			jobs, _ := rt.Tasks.List(ctx, 100)
			for _, j := range jobs {
				t.Logf("JOB id=%s kind=%s state=%s attempts=%d error=%q pause=%s", j.ID, j.Kind, j.State, j.Attempts, j.LastError, j.PauseReason)
			}
			t.Fatal("cases were not all analyzed before deadline")
		}
		time.Sleep(750 * time.Millisecond)
	}
	for i, id := range caseIDs {
		an, err := rt.Analysis.GetCurrent(ctx, id)
		if err != nil {
			t.Fatalf("analysis get %d: %v", i, err)
		}
		t.Logf("ANALYSIS %d rev=%d cats=%v hook=%q evidenceN=%d template=%s modelFp=%s", i, an.Revision, an.Structured.Categories, an.Structured.Hook, len(an.Structured.Evidence), an.TemplateVersion, an.ModelFingerprint[:12])
	}
	// Wait for auto wiki_merge jobs to settle and list the real wiki pages.
	wikiDeadline := time.Now().Add(4 * time.Minute)
	var wiki []domain.WikiListItem
	lastWikiLog := time.Now()
	for {
		jobs, _ := rt.Tasks.List(ctx, 100)
		active := false
		for _, j := range jobs {
			if j.Kind == "wiki_merge" && (j.State == "queued" || j.State == "running" || j.State == "retry_wait") {
				active = true
			}
		}
		wiki, err = rt.Wiki.ListWiki(ctx, domain.WikiFilter{ProductID: prod.ID, Limit: 100})
		if err != nil {
			t.Fatal(err)
		}
		if time.Since(lastWikiLog) > 10*time.Second {
			lastWikiLog = time.Now()
			t.Logf("WAIT wiki pages=%d activeWiki=%v", len(wiki), active)
			for _, j := range jobs {
				if j.Kind == "wiki_merge" {
					t.Logf("WAIT job state=%s attempts=%d next=%s error=%q pause=%s", j.State, j.Attempts, j.NextRun, j.LastError, j.PauseReason)
				}
			}
		}
		if !active && len(wiki) > 0 {
			break
		}
		if time.Now().After(wikiDeadline) {
			for _, j := range jobs {
				t.Logf("JOB id=%s kind=%s state=%s attempts=%d error=%q pause=%s next=%s", j.ID, j.Kind, j.State, j.Attempts, j.LastError, j.PauseReason, j.NextRun)
			}
			t.Fatalf("wiki induction did not yield pages before deadline (pages=%d)", len(wiki))
		}
		time.Sleep(750 * time.Millisecond)
	}
	t.Logf("WIKI pages=%d", len(wiki))
	for _, w := range wiki {
		t.Logf("WIKI id=%s state=%s category=%s confidence=%s sourceCount=%d title=%q", w.ID, w.State, w.Category, w.ConfidenceKind, w.SourceCount, w.Title)
	}
	if sfPath := strings.TrimSpace(os.Getenv("VIRALMIND_LIVE_SF_KEY_FILE")); sfPath != "" {
		sfb, rerr := os.ReadFile(sfPath)
		if rerr != nil {
			t.Fatal("read sf key file: " + rerr.Error())
		}
		sfkey := strings.TrimSpace(string(sfb))
		eprof, eerr := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "SiliconFlow BGE-M3 联合实测", Protocol: "openai", BaseURL: "https://api.siliconflow.cn/v1", Model: "BAAI/bge-m3", APIKey: sfkey})
		if eerr != nil {
			t.Fatal(eerr)
		}
		ereport, eerr := rt.Models.Verify(ctx, eprof.ID)
		if eerr != nil {
			t.Fatal(eerr)
		}
		t.Logf("VECTOR_PROBE ok=%v capEmbedding=%v dimension=%d", ereport.OK, ereport.Capabilities.Embedding, ereport.Dimension)
		if !ereport.OK || !ereport.Capabilities.Embedding {
			t.Fatalf("bge-m3 verify failed: %+v", ereport)
		}
		esw, eerr := rt.Vectors.SwitchToProfile(ctx, eprof.ID)
		if eerr != nil {
			t.Fatal(eerr)
		}
		if esw.Status != "building" {
			t.Fatalf("embedding switch status=%s", esw.Status)
		}
		epayload, _ := json.Marshal(map[string]any{"type": "embedding", "generationId": esw.Generation.ID})
		if _, _, eerr = rt.Tasks.Enqueue(ctx, "rebuild", "embedding-joint:"+esw.Generation.ID, string(epayload), time.Time{}); eerr != nil {
			t.Fatal(eerr)
		}
		vecDeadline := time.Now().Add(3 * time.Minute)
		var egen domain.EmbeddingGeneration
		for {
			egen, eerr = rt.Vectors.GetGeneration(ctx, esw.Generation.ID)
			if eerr != nil {
				t.Fatal(eerr)
			}
			if egen.State == "active" || egen.State == "failed" {
				break
			}
			if time.Now().After(vecDeadline) {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
		if egen.State != "active" {
			t.Fatalf("embedding generation state=%s error=%s", egen.State, egen.Error)
		}
		var vecTotal, vecEmbedded, vecWiki int
		_ = rt.DB.QueryRowContext(ctx, `SELECT count(*)`+` FROM chunks`).Scan(&vecTotal)
		_ = rt.DB.QueryRowContext(ctx, `SELECT count(*) FROM embeddings WHERE generation_id=?`, egen.ID).Scan(&vecEmbedded)
		_ = rt.DB.QueryRowContext(ctx, `SELECT count(*) FROM embeddings e JOIN chunks ch ON ch.id=e.chunk_id WHERE e.generation_id=? AND ch.wiki_id IS NOT NULL`, egen.ID).Scan(&vecWiki)
		t.Logf("VECTOR_COVERAGE generation=%s state=%s dimension=%d chunks=%d embedded=%d wikiEmbedded=%d", egen.ID, egen.State, egen.Dimension, vecTotal, vecEmbedded, vecWiki)
		if vecEmbedded != vecTotal || vecWiki == 0 {
			t.Fatalf("vector coverage chunks=%d embedded=%d wiki=%d", vecTotal, vecEmbedded, vecWiki)
		}
		vw, verr := rt.Search.WikiVectorCandidates(ctx, domain.SearchRequest{Query: "用飘动纸带引导镜头发现桌面小折叠风扇", Filter: domain.SearchFilter{Scope: "current", ProductID: prod.ID}}, 5)
		if verr != nil {
			t.Fatal(verr)
		}
		for i, h := range vw {
			if i >= 3 {
				break
			}
			t.Logf("WIKI_VECTOR_HIT kind=%s id=%s title=%q matchedBy=%q score=%.5f", h.SourceKind, h.SourceID, h.Title, h.MatchedBy, h.Score)
		}
		if len(vw) == 0 {
			t.Fatal("WikiVectorCandidates returned no hits after real generation activation")
		}
	}
	sd, err := rt.Studio.CreateSession(ctx, prod.ID)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	pinRes, err := rt.Studio.SetPins(ctx, sd.Session.ID, []domain.PinInput{{SourceKind: "case", SourceID: caseIDs[0]}})
	if err != nil {
		t.Fatalf("set pins: %v", err)
	}
	t.Logf("PINS count=%d first=%s v%d", len(pinRes), pinRes[0].Title, pinRes[0].Revision)
	t.Logf("START_CHAT calling at %s", time.Now().Format(time.RFC3339))
	chatStart := time.Now()
	started, err := rt.Studio.StartChat(ctx, domain.ChatRequest{SessionID: sd.Session.ID, Message: "给折叠手持风扇写一条 15 秒通勤短视频创意，不露脸、无口播。", Mode: "smart", Scope: "smart", Strength: "smart", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15, Audience: "通勤人群", Restrictions: []string{"不露脸", "无口播"}}})
	t.Logf("START_CHAT returned after %s err=%v", time.Since(chatStart).Round(time.Millisecond), err)
	if err != nil {
		t.Fatalf("start chat: %v", err)
	}
	tv := waitLiveTurn(t, ctx, rt, started.TurnID, 5*time.Minute)
	if tv.State != "succeeded" {
		t.Fatalf("chat failed: %s %s", tv.ErrorCode, tv.Error)
	}
	if len(tv.Creatives) != 1 {
		t.Fatalf("expected exactly 1 creative, got %d", len(tv.Creatives))
	}
	cv := tv.Creatives[0]
	toolMu.Lock()
	toolSnapshot := append([]string(nil), toolEvents...)
	toolMu.Unlock()
	t.Logf("TOOL_EVENTS count=%d %v", len(toolSnapshot), toolSnapshot)
	if len(toolSnapshot) == 0 {
		t.Fatal("DeepSeek Flash reported Tools capability but the smart turn never invoked a whitelisted retrieval tool")
	}
	t.Logf("CREATIVE v%d title=%q type=%q hook=%q segments=%d evidence=%d parent=%q", cv.VersionNo, cv.Outline.Title, cv.Outline.Type, cv.Outline.Hook, len(cv.Outline.Segments), len(cv.Evidence), cv.ParentVersionID)
	t.Logf("CREATIVE_JSON %s", mustLiveJSON(cv.Outline))
	t.Logf("REFERENCES total=%d", len(tv.References))
	for _, r := range tv.References {
		t.Logf("REF kind=%s role=%s pinned=%v used=%v unused=%q title=%q", r.SourceKind, r.SourceRole, r.Pinned, r.Used, r.UnusedReason, r.Title)
	}
	if len(cv.Evidence) == 0 {
		t.Fatal("the creative emitted no evidence references")
	}
	if len(tv.References) == 0 {
		t.Fatal("no turn references recorded")
	}
	foundManual := false
	for _, r := range tv.References {
		if r.Pinned && r.SourceRole == "manual" {
			foundManual = true
		}
	}
	if !foundManual {
		t.Fatal("manual pinned reference not recorded in references")
	}
	ir, err := rt.Studio.IterateCreative(ctx, cv.ID, "sharpen_hook", "")
	if err != nil {
		t.Fatalf("iterate: %v", err)
	}
	tv2 := waitLiveTurn(t, ctx, rt, ir.TurnID, 5*time.Minute)
	if tv2.State != "succeeded" || len(tv2.Creatives) != 1 {
		t.Fatalf("iteration did not succeed: %+v", tv2)
	}
	child := tv2.Creatives[0]
	t.Logf("ITERATION parent=%s versionNo=%d child=%s parentVersion=%q instruction=%q", cv.ID, child.VersionNo, child.ID, child.ParentVersionID, child.UserInstruction)
	if child.ParentVersionID != cv.ID || child.VersionNo != cv.VersionNo+1 {
		t.Fatalf("iteration lineage incorrect")
	}
	cmp, err := rt.Studio.CompareCreative(ctx, child.ID)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	t.Logf("COMPARE candidates=%d counts=%v method=%q limitations=%q", len(cmp.Candidates), cmp.Counts, cmp.Method, cmp.Limitations)
	if cmp.AIAnalysis == nil || cmp.AIAnalysis.Status != "completed" {
		t.Fatalf("real AI compare did not complete: %+v", cmp.AIAnalysis)
	}
	t.Logf("COMPARE_AI status=%s model=%s template=%s summary=%q insights=%d", cmp.AIAnalysis.Status, cmp.AIAnalysis.Model, cmp.AIAnalysis.TemplateVersion, cmp.AIAnalysis.Summary, len(cmp.AIAnalysis.Insights))
	for _, in := range cmp.AIAnalysis.Insights {
		t.Logf("COMPARE_AI_INSIGHT candidate=%s title=%q summary=%q suggestions=%v", in.CandidateID, in.CandidateTitle, in.Summary, in.Suggestions)
		for _, d := range in.Dimensions {
			t.Logf("COMPARE_AI_DIM %s %s %s reason=%q", in.CandidateID, d.Key, d.Level, d.Reason)
		}
	}
	if len(cmp.AIAnalysis.Insights) == 0 {
		t.Fatal("AI compare returned no insights")
	}
	fb, err := rt.Studio.AddFeedback(ctx, domain.CreativeFeedbackInput{VersionID: child.ID, Views: intPtrLive(0), Note: "真实模型测试：首次观察，未填成交数"})
	if err != nil {
		t.Fatalf("feedback: %v", err)
	}
	t.Logf("FEEDBACK version=%s views=%v transactions=%v note=%q", fb.VersionID, ptrIntLive(fb.Views), ptrIntLive(fb.Transactions), fb.Note)
	preview, err := rt.Reviews.PreviewReview(ctx, domain.ReviewScopeRequest{ProductID: prod.ID})
	if err != nil {
		t.Fatalf("review preview: %v", err)
	}
	t.Logf("REVIEW preview total=%d samples=%d", preview.Total, len(preview.Samples))
	review, err := rt.Reviews.StartReview(ctx, domain.ReviewScopeRequest{ProductID: prod.ID, Title: "真实模型链路复盘"})
	if err != nil {
		t.Fatalf("review start: %v", err)
	}
	rd := time.Now().Add(4 * time.Minute)
	var rev domain.ReviewRunDetail
	for {
		rev, err = rt.Reviews.GetReview(ctx, review.Summary.ID)
		if err != nil {
			t.Fatal(err)
		}
		if rev.Summary.State != "running" && rev.Summary.State != "paused" {
			break
		}
		if time.Now().After(rd) {
			t.Fatalf("review did not finish: %+v", rev.Summary)
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Logf("REVIEW state=%s complete=%v total=%d processed=%d failed=%d stale=%d coverage=%.1f", rev.Summary.State, rev.Summary.Complete, rev.Summary.Total, rev.Summary.Processed, rev.Summary.Failed, rev.Summary.Stale, rev.Summary.CoveragePercent)
	if rev.Summary.State != "completed" || !rev.Summary.Complete {
		t.Fatalf("review was not complete: %+v", rev.Summary)
	}
	if rev.Report == nil {
		t.Fatal("missing review report")
	}
	t.Logf("REVIEW summary=%q gaps=%d topHooks=%d creativeTags=%d", rev.Report.Summary, len(rev.Report.Gaps), len(rev.Report.TopHooks), len(rev.Report.CreativeTags))
	if rev.Report.ModelSynthesis == nil || rev.Report.ModelSynthesis.Status != "completed" {
		t.Fatalf("real review model synthesis did not complete: %+v", rev.Report.ModelSynthesis)
	}
	ms := rev.Report.ModelSynthesis
	t.Logf("REVIEW_MODEL status=%s model=%s template=%s summary=%q findings=%d recommendations=%d", ms.Status, ms.Model, ms.TemplateVersion, ms.Summary, len(ms.KeyFindings), len(ms.Recommendations))
	for _, s := range ms.KeyFindings {
		t.Logf("REVIEW_MODEL_FINDING %q", s)
	}
	for _, s := range ms.Recommendations {
		t.Logf("REVIEW_MODEL_RECOMMENDATION %q", s)
	}
	if len(ms.KeyFindings) == 0 || len(ms.Recommendations) == 0 {
		t.Fatal("review synthesis missing findings/recommendations")
	}
	finalProd, _ := rt.Products.Get(ctx, prod.ID)
	t.Logf("PRODUCT counts case=%d experience=%d creative=%d", finalProd.CaseCount, finalProd.ExperienceCount, finalProd.CreativeCount)
}

func mustLiveJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}
func intPtrLive(v int) *int { return &v }
func ptrIntLive(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

// TestLiveDeepSeekFlashChatTurn isolates the real streaming creative path without
// background analysis/wiki jobs, so transport or schema failures are attributable.
func TestLiveDeepSeekFlashChatTurn(t *testing.T) {
	key := liveKey(t)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	rt, err := app.Open(ctx, app.Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("open runtime: %v", err)
	}
	defer func() {
		c, cc := context.WithTimeout(context.Background(), 20*time.Second)
		defer cc()
		_ = rt.Close(c)
	}()
	if err := rt.Start(ctx); err != nil {
		t.Fatal(err)
	}
	profile, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "DeepSeek Flash 对话实测", Protocol: "openai", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-flash", APIKey: key})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := rt.Models.Verify(ctx, profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK || !rep.Capabilities.Chat {
		t.Fatalf("probe failed: %+v", rep)
	}
	if err := rt.Models.Assign(ctx, domain.RoleChat, profile.ID); err != nil {
		t.Fatal(err)
	}
	asset, err := rt.Products.ImportImage(ctx, livePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	prod, err := rt.Products.Save(ctx, domain.ProductInput{Name: "折叠手持风扇（对话实测）", ImageAssetID: asset.ID, Tags: []string{"夏日出行"}, Facts: []domain.ProductFactInput{{Kind: "confirmed", Text: "手柄可折叠，支持手持和桌面放置。"}, {Kind: "forbidden", Text: "静音无声、续航一整天。"}}})
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Now()
	started, err := rt.Studio.StartChat(ctx, domain.ChatRequest{ProductID: prod.ID, Message: "给折叠手持风扇写一条 15 秒通勤短视频创意，不露脸、无口播。", Mode: "smart", Scope: "smart", Strength: "smart", Count: 1, Brief: domain.CreativeBrief{DurationSec: 15, Audience: "通勤人群", Restrictions: []string{"不露脸", "无口播"}}})
	t.Logf("START returned after %s err=%v", time.Since(t0).Round(time.Millisecond), err)
	if err != nil {
		t.Fatal(err)
	}
	tv := waitLiveTurn(t, ctx, rt, started.TurnID, 4*time.Minute)
	if tv.State != "succeeded" {
		t.Fatalf("real chat failed: code=%s error=%s", tv.ErrorCode, tv.Error)
	}
	if len(tv.Creatives) != 1 {
		t.Fatalf("creatives=%d", len(tv.Creatives))
	}
	t.Logf("SUCCESS title=%q hook=%q model=%s strength=%s scope=%s", tv.Creatives[0].Outline.Title, tv.Creatives[0].Outline.Hook, tv.Model, tv.StrengthUsed, tv.Scope)
}

// TestLiveDeepSeekFlashCancelAndUnauthorized checks real streaming cancellation and
// the 401 mapping with a deliberately invalid key (the valid key is never printed).
func TestLiveDeepSeekFlashCancelAndUnauthorized(t *testing.T) {
	key := liveKey(t)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Minute)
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
	bad := "sk-invalid-viralmind-live-test"
	report, err := rt.Models.Test(ctx, domain.ModelProfileInput{DisplayName: "bad-key", Protocol: "openai", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-flash", APIKey: bad})
	if err != nil {
		t.Fatalf("Test should return report, not error: %v", err)
	}
	t.Logf("REAL_401 ok=%v errorCode=%s message=%q retryAfterMs=%d checks=%d", report.OK, report.ErrorCode, report.ErrorMessage, report.RetryAfterMs, len(report.Checks))
	if report.OK || report.ErrorCode != domain.CodeUnauthorized {
		t.Fatalf("invalid key did not map to unauthorized: %+v", report)
	}
	profile, err := rt.Models.Save(ctx, domain.ModelProfileInput{DisplayName: "DeepSeek Flash 取消实测", Protocol: "openai", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-flash", APIKey: key})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := rt.Models.Verify(ctx, profile.ID)
	if err != nil || !rep.OK {
		t.Fatalf("verify: %+v err=%v", rep, err)
	}
	if err := rt.Models.Assign(ctx, domain.RoleChat, profile.ID); err != nil {
		t.Fatal(err)
	}
	asset, err := rt.Products.ImportImage(ctx, livePNG(t))
	if err != nil {
		t.Fatal(err)
	}
	prod, err := rt.Products.Save(ctx, domain.ProductInput{Name: "折叠手持风扇（取消实测）", ImageAssetID: asset.ID, Tags: []string{"夏日出行"}})
	if err != nil {
		t.Fatal(err)
	}
	started, err := rt.Studio.StartChat(ctx, domain.ChatRequest{ProductID: prod.ID, Message: "请生成三条 30 秒的复杂多段创意，要有完整分镜、五段结构和详细证据。", Count: 3, Brief: domain.CreativeBrief{DurationSec: 30}})
	if err != nil {
		t.Fatal(err)
	}
	if err := rt.Studio.CancelTurn(ctx, started.TurnID); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	tv := waitLiveTurn(t, ctx, rt, started.TurnID, 90*time.Second)
	if tv.State != "cancelled" {
		t.Fatalf("real cancel expected cancelled, got %s error=%s", tv.State, tv.Error)
	}
	if len(tv.Creatives) != 0 {
		t.Fatalf("cancelled turn wrote %d versions", len(tv.Creatives))
	}
	t.Logf("REAL_CANCEL state=%s creatives=%d error=%q", tv.State, len(tv.Creatives), tv.Error)
}
