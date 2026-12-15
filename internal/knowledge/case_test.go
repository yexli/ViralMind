package knowledge

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"viralmind/internal/domain"
)

func codeOf(err error) string {
	var ae *domain.AppError
	if errors.As(err, &ae) {
		return ae.Code
	}
	return ""
}

func TestCaseRevisionFidelityDuplicateConfirmFilterAndRestore(t *testing.T) {
	e := newKnowledgeEnv(t)
	ctx := e.ctx
	raw := "  第一行\n\n让纸带先动起来，镜头沿桌边寻找风源。🎈\n最后一行  "
	in := domain.CaseSaveInput{ProductID: e.mainProduct.ID, Title: "  纸带悬念  ", RawText: raw, SourceURL: "https://example.com/v/1", Note: "  保留原始空白  ", Tags: []string{"悬念开场", " 近景 ", "悬念开场"}}
	d := e.saveCase(t, in)
	if d.RawText != raw {
		t.Fatalf("raw text changed: %q", d.RawText)
	}
	if d.Title != "纸带悬念" || d.Note != "保留原始空白" || d.Revision != 1 || d.RevisionCount != 1 {
		t.Fatalf("detail: %+v", d)
	}
	if len(d.Tags) != 2 || d.Tags[0].Source != "manual" || len(d.ProductTags) != 2 {
		t.Fatalf("tags: %+v productTags=%+v", d.Tags, d.ProductTags)
	}
	if d.RawSHA256 != sha256Hex(raw) || d.AnalysisStatus != "pending" {
		t.Fatalf("hash/status: %s %s", d.RawSHA256, d.AnalysisStatus)
	}
	if len(d.Revisions) != 1 || d.Revisions[0].Revision != 1 {
		t.Fatalf("revisions: %+v", d.Revisions)
	}

	// Exact duplicate same product requires explicit confirmation.
	_, err := e.svc.Save(ctx, in)
	if codeOf(err) != domain.CodeConflict {
		t.Fatalf("duplicate err=%v code=%s", err, codeOf(err))
	}
	dupIn := in
	dupIn.ConfirmDuplicate = true
	dupIn.Title = "重复确认"
	dup := e.saveCase(t, dupIn)
	if dup.ID == d.ID || dup.Revision != 1 {
		t.Fatalf("confirmed duplicate: %+v", dup)
	}

	// The same raw text in a different product is allowed without confirmation.
	otherProduct := e.saveProduct(t, "随行保温杯", []string{"户外"}, "confirmed", "杯盖可单手开启。")
	cross := e.saveCase(t, domain.CaseSaveInput{ProductID: otherProduct.ID, Title: "跨产品同文", RawText: raw, Tags: []string{"跨品标签"}})
	if cross.ProductID != otherProduct.ID || cross.ID == d.ID {
		t.Fatal("cross-product same text was not accepted")
	}

	// No-op save does not create a revision.
	same := in
	same.ID = d.ID
	ds := e.saveCase(t, same)
	if ds.Revision != 1 || ds.RevisionCount != 1 {
		t.Fatalf("no-op revision=%d count=%d", ds.Revision, ds.RevisionCount)
	}

	// Editing raw text appends revision 2, old revision remains intact.
	edit := same
	edit.RawText = raw + "（修订）"
	edit.Tags = []string{"悬念开场"}
	edit.Title = "纸带悬念 v2"
	d2 := e.saveCase(t, edit)
	if d2.Revision != 2 || d2.RevisionCount != 2 || d2.RawText != edit.RawText {
		t.Fatalf("rev2: %+v", d2)
	}
	old, err := e.svc.GetRevision(ctx, d.ID, 1)
	if err != nil || old.RawText != raw || old.Title != "纸带悬念" || old.Revision != 1 {
		t.Fatalf("old revision changed: %+v err=%v", old, err)
	}
	if revs, _ := loadRevisionSummaries(ctx, e.db, d.ID); len(revs) != 2 || revs[0].Revision != 2 {
		t.Fatalf("revision order: %+v", revs)
	}

	// Rebind product and tag edit also append a revision, inheriting new product tags.
	rebind := edit
	rebind.ProductID = otherProduct.ID
	rebind.Tags = []string{"悬念开场", "新标签"}
	d3 := e.saveCase(t, rebind)
	if d3.Revision != 3 || d3.ProductID != otherProduct.ID || len(d3.ProductTags) != 1 || d3.ProductTags[0].Name != "户外" {
		t.Fatalf("rebind: %+v", d3)
	}

	// Restore v1 content creates revision 4 (never rewinds history) and returns to rev1 text.
	restored, err := e.svc.Restore(ctx, d.ID, 1)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if restored.Revision != 4 || restored.RawText != raw || restored.RevisionCount != 4 {
		t.Fatalf("restored: %+v", restored)
	}
	if restored.Title != "纸带悬念" || restored.ProductID != otherProduct.ID || restored.Tags[0].Source != "manual" {
		t.Fatalf("restored metadata (current product binding is kept): %+v", restored)
	}

	// Active list filter: product OR tags within group, AND across groups.
	list, err := e.svc.List(ctx, domain.CaseFilter{ProductID: e.mainProduct.ID})
	if err != nil || len(list) != 1 {
		t.Fatalf("main product list=%d err=%v (rebound case belongs to its new product)", len(list), err)
	}
	list, _ = e.svc.List(ctx, domain.CaseFilter{ProductTags: []string{"小家电", "户外"}})
	if len(list) != 3 {
		t.Fatalf("product tag OR list=%d", len(list))
	}
	list, _ = e.svc.List(ctx, domain.CaseFilter{ProductTags: []string{"小家电"}, CaseTags: []string{"不存在的标签"}})
	if len(list) != 0 {
		t.Fatalf("cross-group AND list=%d", len(list))
	}
	list, _ = e.svc.List(ctx, domain.CaseFilter{Query: "纸带"})
	if len(list) != 3 {
		t.Fatalf("query list=%d", len(list))
	}

	// Delete requires confirmation, hides from reads/lists. History remains in DB.
	if err := e.svc.Delete(ctx, d.ID, false); codeOf(err) != domain.CodeBlocked {
		t.Fatalf("delete not confirmed: %v", err)
	}
	if err := e.svc.Delete(ctx, d.ID, true); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := e.svc.Get(ctx, d.ID); codeOf(err) != domain.CodeNotFound {
		t.Fatalf("get after delete: %v", err)
	}
	var revCount int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM case_revisions WHERE case_id=?`, d.ID).Scan(&revCount)
	if revCount != 4 {
		t.Fatalf("revision history lost: %d", revCount)
	}

	// Deleting the last case releases product delete protection.
	list, _ = e.svc.List(ctx, domain.CaseFilter{ProductID: e.mainProduct.ID})
	for _, c := range list {
		if err := e.svc.Delete(ctx, c.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	impact, err := e.assets.DeleteImpact(ctx, e.mainProduct.ID)
	if err != nil || !impact.CanDelete {
		t.Fatalf("impact after case deletion: %+v err=%v", impact, err)
	}
}

func TestCaseValidationAndConcurrentAppend(t *testing.T) {
	e := newKnowledgeEnv(t)
	ctx := e.ctx
	for _, in := range []domain.CaseSaveInput{
		{ProductID: e.mainProduct.ID, RawText: "   \n "},
		{ProductID: e.mainProduct.ID, RawText: "x", SourceURL: "javascript:alert(1)"},
		{ProductID: "missing", RawText: "x"},
		{ProductID: e.mainProduct.ID, RawText: "x", Title: strings.Repeat("长", 201)},
	} {
		if _, err := e.svc.Save(ctx, in); codeOf(err) == "" {
			t.Fatalf("invalid input accepted: %+v", in)
		}
	}

	base := domain.CaseSaveInput{ProductID: e.mainProduct.ID, Title: "并发", RawText: "并发文本"}
	d := e.saveCase(t, base)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			in := base
			in.ID = d.ID
			in.RawText = base.RawText + strings.Repeat("!", i+1)
			_, _ = e.svc.Save(ctx, in)
		}(i)
	}
	wg.Wait()
	got, err := e.svc.Get(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.RevisionCount != got.Revision || got.Revision < 2 {
		t.Fatalf("concurrent revisions lost: rev=%d count=%d", got.Revision, got.RevisionCount)
	}
}
