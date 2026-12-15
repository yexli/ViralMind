package wiki_test

import (
	"strings"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/retrieval"
	"viralmind/internal/wiki"
)

func profileAxis(prof domain.CreativeProfile, code string) domain.ProfileAxis {
	for _, a := range prof.Axes {
		if a.Code == code {
			return a
		}
	}
	return domain.ProfileAxis{}
}

func TestProfileCountsDenominatorUnclassifiedFailedAndGaps(t *testing.T) {
	e := newAnalysisEnv(t, false)
	ctx := e.ctx
	wikiEnqueueOff(t, e)
	svc := wiki.NewService(e.db, e.models, retrieval.NewSearchService(e.db))
	p0, err := svc.GetProfile(ctx, e.product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p0.TotalCases != 1 || p0.AnalyzedCases != 0 || p0.PendingCases != 1 || p0.FailedCases != 0 || p0.CoveragePercent != 0 || len(p0.Axes) != 6 || len(p0.Gaps) != 6 {
		t.Fatalf("initial profile: %+v", p0)
	}
	for _, a := range p0.Axes {
		if a.Count != 0 || !a.IsGap {
			t.Fatalf("initial axis: %+v", a)
		}
	}

	e.fake.setQueue(validAnalysisJSON())
	if _, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID); err != nil {
		t.Fatal(err)
	}
	p1, _ := svc.GetProfile(ctx, e.product.ID)
	if p1.AnalyzedCases != 1 || p1.PendingCases != 0 || p1.CoveragePercent != 100 || p1.ScaleMax != 1 {
		t.Fatalf("after first analysis: %+v", p1)
	}
	if profileAxis(p1, "real_life").Count != 1 || profileAxis(p1, "story_twist").Count != 1 || profileAxis(p1, "humor_persona").IsGap != true {
		t.Fatalf("axes: %+v", p1.Axes)
	}

	c2, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "画像第二案例", RawText: analysisRaw + "第二个镜头。", Tags: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(validAnalysisJSON())
	if _, err := e.svc.AnalyzeNow(ctx, c2.ID); err != nil {
		t.Fatal(err)
	}
	p2, _ := svc.GetProfile(ctx, e.product.ID)
	if p2.AnalyzedCases != 2 || profileAxis(p2, "real_life").Count != 2 || profileAxis(p2, "real_life").Share != 100 {
		t.Fatalf("after second analysis: %+v", p2)
	}

	c3, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "画像失败案例", RawText: analysisRaw + "第三个镜头。", Tags: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	jobID, err := e.svc.Enqueue(ctx, c3.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.ExecContext(ctx, `UPDATE jobs SET state='failed',attempts=1,last_error='schema rejected' WHERE id=?`, jobID); err != nil {
		t.Fatal(err)
	}
	p3, _ := svc.GetProfile(ctx, e.product.ID)
	if p3.TotalCases != 3 || p3.AnalyzedCases != 2 || p3.FailedCases != 1 || p3.PendingCases != 0 || p3.CoveragePercent != 66.7 {
		t.Fatalf("failed profile: %+v", p3)
	}

	c4, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "画像未分类案例", RawText: analysisRaw + "第四个镜头。", Tags: []string{}})
	if err != nil {
		t.Fatal(err)
	}
	unclassified := strings.Replace(validAnalysisJSON(), `"categories":["real_life","story_twist"]`, `"categories":[]`, 1)
	e.fake.setQueue(unclassified)
	if _, err := e.svc.AnalyzeNow(ctx, c4.ID); err != nil {
		t.Fatal(err)
	}
	p4, _ := svc.GetProfile(ctx, e.product.ID)
	if p4.TotalCases != 4 || p4.AnalyzedCases != 3 || p4.UnclassifiedCases != 1 || p4.FailedCases != 1 || p4.CoveragePercent != 75 {
		t.Fatalf("final profile: %+v", p4)
	}
	if profileAxis(p4, "real_life").Count != 2 || profileAxis(p4, "real_life").Share != 66.7 || p4.ScaleMax != 2 {
		t.Fatalf("final axis/scale: %+v", p4)
	}
	if len(p4.Gaps) != 4 {
		t.Fatalf("gaps=%d", len(p4.Gaps))
	}
	prod, err := e.cases.Get(ctx, e.caseDetail.ID)
	if err != nil || prod.AnalysisStatus != "analyzed" {
		t.Fatalf("case detail still not analyzed: %v %+v", err, prod)
	}
	if _, err := svc.GetProfile(ctx, "missing-product"); err == nil {
		t.Fatal("missing product profile did not fail")
	}
}
