package wiki_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"viralmind/internal/domain"
	"viralmind/internal/tasks"
	"viralmind/internal/wiki"
)

func TestReviewFrozenSnapshotCoverageReportStaleAndControls(t *testing.T) {
	e := newAnalysisEnv(t, false)
	ctx := e.ctx
	wikiEnqueueOff(t, e)
	ts := tasks.NewStore(e.db, "review-test")
	rs := wiki.NewReviewService(e.db, e.svc, e.models, ts)
	c2, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "第二案例", RawText: analysisRaw + "第二个镜头。", Tags: []string{"收尾"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "第三案例", RawText: analysisRaw + "第三个镜头。", Tags: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	pv, err := rs.PreviewReview(ctx, domain.ReviewScopeRequest{ProductID: e.product.ID})
	if err != nil {
		t.Fatal(err)
	}
	if pv.Total != 3 || len(pv.Samples) != 3 {
		t.Fatalf("preview: %+v", pv)
	}
	var n int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM review_runs`).Scan(&n)
	if n != 0 {
		t.Fatal("preview wrote a review run")
	}
	pvTag, _ := rs.PreviewReview(ctx, domain.ReviewScopeRequest{ProductID: e.product.ID, CaseTags: []string{"悬念开场"}})
	if pvTag.Total != 1 {
		t.Fatalf("case tag preview=%d", pvTag.Total)
	}
	pvPT, _ := rs.PreviewReview(ctx, domain.ReviewScopeRequest{ProductTags: []string{"夏日出行"}})
	if pvPT.Total != 3 {
		t.Fatalf("product tag preview=%d", pvPT.Total)
	}
	_, _ = rs.PreviewReview(ctx, domain.ReviewScopeRequest{CaseTags: []string{"不存在"}})

	// Reuse an existing valid analysis for case 1, then generate only the missing two.
	e.fake.setQueue(validAnalysisJSON())
	if _, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID); err != nil {
		t.Fatal(err)
	}
	detail, err := rs.StartReview(ctx, domain.ReviewScopeRequest{ProductID: e.product.ID, Title: "复盘测试"})
	if err != nil {
		t.Fatal(err)
	}
	if detail.Summary.State != "running" || detail.Summary.Total != 3 || detail.Summary.Pending != 3 {
		t.Fatalf("started review: %+v", detail.Summary)
	}
	unclass := strings.Replace(validAnalysisJSON(), `"categories":["real_life","story_twist"]`, `"categories":[]`, 1)
	e.fake.setQueue(validAnalysisJSON(), unclass)
	e.fake.setSynthReplies(validReviewSynthJSON())
	payload, _ := json.Marshal(map[string]string{"reviewId": detail.Summary.ID})
	if err := rs.HandleReviewJob(ctx, tasks.Job{PayloadJSON: string(payload)}); err != nil {
		t.Fatalf("review job: %v", err)
	}
	done, err := rs.GetReview(ctx, detail.Summary.ID)
	if err != nil {
		t.Fatal(err)
	}
	if done.Summary.State != "completed" || !done.Summary.Complete || done.Summary.Processed != 3 || done.Summary.Failed != 0 || done.Summary.Stale != 0 || done.Summary.CoveragePercent != 100 {
		t.Fatalf("completed summary: %+v", done.Summary)
	}
	r := done.Report
	if r == nil {
		t.Fatal("missing report")
	}
	if r.Processed != 3 || r.UnclassifiedCount != 1 || r.CoveragePercent != 100 {
		t.Fatalf("report: %+v", r)
	}
	gotReal, gotStory := 0, 0
	for _, c := range r.CategoryFrequency {
		if c.Key == "real_life" {
			gotReal = c.Count
		}
		if c.Key == "story_twist" {
			gotStory = c.Count
		}
	}
	if gotReal != 2 || gotStory != 2 {
		t.Fatalf("category freq: %+v", r.CategoryFrequency)
	}
	if len(r.Gaps) != 4 {
		t.Fatalf("gaps=%d", len(r.Gaps))
	}
	if len(r.TopHooks) == 0 || len(r.TopStructures) == 0 || len(r.CreativeTags) == 0 || len(r.Notes) == 0 {
		t.Fatalf("aggregate sections missing: %+v", r)
	}
	if r.ModelSynthesis == nil || r.ModelSynthesis.Status != "completed" {
		t.Fatalf("model synthesis missing: %+v", r.ModelSynthesis)
	}
	if r.ModelSynthesis.Summary == "" || len(r.ModelSynthesis.KeyFindings) == 0 || len(r.ModelSynthesis.Recommendations) == 0 || r.ModelSynthesis.TemplateVersion != "review-synthesis-v1" {
		t.Fatalf("model synthesis fields: %+v", r.ModelSynthesis)
	}
	if e.fake.synthCalls < 1 {
		t.Fatal("review synthesis was not actually called")
	}
	var reportBefore string
	_ = e.db.QueryRowContext(ctx, `SELECT report_json FROM review_runs WHERE id=?`, detail.Summary.ID).Scan(&reportBefore)
	if _, err := e.cases.Save(ctx, domain.CaseSaveInput{ID: e.caseDetail.ID, ProductID: e.product.ID, Title: "更新后的案例", RawText: analysisRaw + "后续有来源修订。", Tags: []string{"悬念开场"}}); err != nil {
		t.Fatal(err)
	}
	after, _ := rs.GetReview(ctx, detail.Summary.ID)
	if !after.Summary.IsStale || after.Summary.Complete || after.Summary.State != "completed" {
		t.Fatalf("stale marking: %+v", after.Summary)
	}
	var reportAfter string
	_ = e.db.QueryRowContext(ctx, `SELECT report_json FROM review_runs WHERE id=?`, detail.Summary.ID).Scan(&reportAfter)
	if reportBefore != reportAfter {
		t.Fatal("source edit rewrote the historical report")
	}
	if after.Report == nil || after.Report.Processed != 3 {
		t.Fatal("historical report lost after stale marking")
	}
	_ = c2

	// Pause/resume/cancel are real task state transitions for a pending review.
	r2, err := rs.StartReview(ctx, domain.ReviewScopeRequest{ProductID: e.product.ID, Title: "控制流测试"})
	if err != nil {
		t.Fatal(err)
	}
	if err := rs.PauseReview(ctx, r2.Summary.ID); err != nil {
		t.Fatalf("pause: %v", err)
	}
	p, _ := rs.GetReview(ctx, r2.Summary.ID)
	if p.Summary.State != "paused" {
		t.Fatalf("pause state=%s", p.Summary.State)
	}
	if err := rs.ResumeReview(ctx, r2.Summary.ID); err != nil {
		t.Fatalf("resume: %v", err)
	}
	p, _ = rs.GetReview(ctx, r2.Summary.ID)
	if p.Summary.State != "running" {
		t.Fatalf("resume state=%s", p.Summary.State)
	}
	if err := rs.CancelReview(ctx, r2.Summary.ID); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	p, _ = rs.GetReview(ctx, r2.Summary.ID)
	if p.Summary.State != "cancelled" {
		t.Fatalf("cancel state=%s", p.Summary.State)
	}
	list, err := rs.ListReviews(ctx, 20)
	if err != nil || len(list) != 2 {
		t.Fatalf("review list=%d err=%v", len(list), err)
	}
}

func validReviewSynthJSON() string {
	return `{"summary":"冻结快照共3条案例，已处理3条，覆盖率100%。生活场景与故事反转各出现2次，未分类1条仍需补充分类依据。","keyFindings":["生活场景类出现2次，故事反转出现2次，是最常见的两类结构。","未分类1条，说明部分案例目前缺少足够分类依据。"],"recommendations":["复核未分类案例并补充可验证的分类依据。","针对零观测方向补充真实案例，避免把当前快照缺口当作无价值。"]}`
}

// Regression: pausing a review while its handler is active must interrupt the
// handler and persist paused state, and Resume must actually continue to completion.
func TestReviewPauseWhileRunningThenResumeCompletes(t *testing.T) {
	ctx := context.Background()
	e := newAnalysisEnv(t, false)
	wikiEnqueueOff(t, e)
	ts := tasks.NewStore(e.db, "review-running-test")
	rs := wiki.NewReviewService(e.db, e.svc, e.models, ts)
	eng := tasks.NewEngine(ts, 1)
	eng.PollInterval = 5 * time.Millisecond
	if err := eng.Register("review", func(ctx context.Context, j tasks.Job) error { return rs.HandleReviewJob(ctx, j) }); err != nil {
		t.Fatal(err)
	}
	rs.SetTaskWorker(eng)
	if err := eng.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = eng.Stop(c)
	}()
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	e.fake.setHook(func() { once.Do(func() { close(entered) }); <-release })
	e.fake.setSynthReplies(validReviewSynthJSON())
	detail, err := rs.StartReview(ctx, domain.ReviewScopeRequest{ProductID: e.product.ID, Title: "运行中暂停回归"})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("review model call did not start")
	}
	if err := rs.PauseReview(ctx, detail.Summary.ID); err != nil {
		t.Fatalf("pause running: %v", err)
	}
	close(release)
	var jobID string
	if err := e.db.QueryRowContext(ctx, `SELECT job_id FROM review_runs WHERE id=?`, detail.Summary.ID).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		j, err := ts.Get(ctx, jobID)
		if err != nil {
			t.Fatal(err)
		}
		if j.State == "paused" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("review job state=%s want paused after running pause", j.State)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := rs.ResumeReview(ctx, detail.Summary.ID); err != nil {
		t.Fatalf("resume after running pause: %v", err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for {
		d, err := rs.GetReview(ctx, detail.Summary.ID)
		if err != nil {
			t.Fatal(err)
		}
		if d.Summary.State == "completed" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("review after resume: %s (want completed)", d.Summary.State)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
