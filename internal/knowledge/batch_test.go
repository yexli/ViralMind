package knowledge

import (
	"strings"
	"testing"

	"viralmind/internal/domain"
)

func TestSplitBatchTextModesAndWhitespace(t *testing.T) {
	parts, err := splitBatchText("A\n --- \nB\n", "delimiter", "---")
	if err != nil || len(parts) != 2 || parts[0] != "A\n" || parts[1] != "B\n" {
		t.Fatalf("delimiter split=%q err=%v", parts, err)
	}
	parts, err = splitBatchText("  a  \n\n b\n c \r\n", "line", "")
	if err != nil || len(parts) != 3 || parts[0] != "  a  " || parts[1] != " b" || parts[2] != " c " {
		t.Fatalf("line split=%q err=%v", parts, err)
	}
	parts, _ = splitBatchText("A\n====\nB", "delimiter", "====")
	if len(parts) != 2 || parts[0] != "A\n" {
		t.Fatalf("custom delimiter=%q", parts)
	}
	parts, _ = splitBatchText("整份文件\n仍然是一条", "whole", "")
	if len(parts) != 1 || parts[0] != "整份文件\n仍然是一条" {
		t.Fatalf("whole=%q", parts)
	}
	parts, _ = splitBatchText("A\n\n---\n---\nB", "delimiter", "")
	if len(parts) != 2 {
		t.Fatalf("empty delimiter segments should be removed: %q", parts)
	}
}

func TestBatchPreviewCommitIdempotentSkipAndAllowDuplicates(t *testing.T) {
	e := newKnowledgeEnv(t)
	ctx := e.ctx
	text := "第一条\n---\n第二条\n---\n第一条\n"
	req := domain.BatchPreviewRequest{ProductID: e.mainProduct.ID, Text: text, Mode: "delimiter", Delimiter: "---"}
	pv, err := e.svc.PreviewBatch(ctx, req)
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if pv.Total != 3 || pv.NewCount != 2 || pv.DuplicateCount != 1 || pv.InvalidCount != 0 {
		t.Fatalf("preview counts: %+v", pv)
	}
	if pv.Items[0].RawText != "第一条\n" || pv.Items[1].RawText != "第二条\n" {
		t.Fatalf("raw split: %q / %q", pv.Items[0].RawText, pv.Items[1].RawText)
	}
	if pv.Items[2].State != "exact_duplicate" || pv.Items[2].DuplicateOrdinal != 1 {
		t.Fatalf("in-batch dup: %+v", pv.Items[2])
	}
	if pv.Items[0].ExcerptHead == "" || pv.Items[0].Length == 0 {
		t.Fatalf("preview metadata missing: %+v", pv.Items[0])
	}
	var before int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM cases`).Scan(&before)
	if before != 0 {
		t.Fatal("preview wrote cases")
	}

	commit := domain.BatchCommitRequest{BatchID: "batch-1", ProductID: e.mainProduct.ID, Text: text, Mode: "delimiter", Delimiter: "---"}
	res, err := e.svc.BatchCommit(ctx, commit)
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if res.Total != 3 || res.Created != 2 || res.Skipped != 1 || res.Failed != 0 || res.Invalid != 0 || res.Pending != 0 {
		t.Fatalf("commit result: %+v", res)
	}
	if len(res.Items) != 3 || res.Items[0].State != "created" || res.Items[2].State != "skipped" {
		t.Fatalf("items: %+v", res.Items)
	}
	var n int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM cases WHERE deleted_at IS NULL`).Scan(&n)
	if n != 2 {
		t.Fatalf("case count after commit=%d", n)
	}
	caseID := res.Items[0].CaseID
	d, err := e.svc.Get(ctx, caseID)
	if err != nil || d.RawText != "第一条\n" || d.SourceURL != "" {
		t.Fatalf("created case: %+v err=%v", d, err)
	}

	// Repeating the same batch is idempotent and does not duplicate cases.
	res2, err := e.svc.BatchCommit(ctx, commit)
	if err != nil || res2.Created != 2 || res2.Skipped != 1 {
		t.Fatalf("idempotent repeat: %+v err=%v", res2, err)
	}
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM cases WHERE deleted_at IS NULL`).Scan(&n)
	if n != 2 {
		t.Fatalf("idempotent repeat changed case count=%d", n)
	}

	// Explicit duplicate confirmation ignores dedupe for this batch.
	commit2 := commit
	commit2.BatchID = "batch-2"
	commit2.AllowDuplicates = true
	res3, err := e.svc.BatchCommit(ctx, commit2)
	if err != nil {
		t.Fatal(err)
	}
	if res3.Created != 3 || res3.Skipped != 0 {
		t.Fatalf("allow duplicates: %+v", res3)
	}
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM cases WHERE deleted_at IS NULL`).Scan(&n)
	if n != 5 {
		t.Fatalf("case count after allowed duplicates=%d", n)
	}

	// A preview after commit flags all existing exact duplicates.
	pv2, _ := e.svc.PreviewBatch(ctx, req)
	if pv2.NewCount != 0 || pv2.DuplicateCount != 3 {
		t.Fatalf("post-commit preview: %+v", pv2)
	}
}

func TestBatchValidationSameSourceAndRetryFailedItem(t *testing.T) {
	e := newKnowledgeEnv(t)
	ctx := e.ctx
	// Same source with different raw text is flagged but still allowed.
	src := "https://example.com/video/same-source"
	e.saveCase(t, domain.CaseSaveInput{ProductID: e.mainProduct.ID, RawText: "已有拆解", SourceURL: src, Tags: []string{"旧标签"}})
	pv, err := e.svc.PreviewBatch(ctx, domain.BatchPreviewRequest{ProductID: e.mainProduct.ID, Text: "另一种拆解\n---\n继续另一种拆解", Mode: "delimiter", SourceURL: src})
	if err != nil {
		t.Fatal(err)
	}
	if pv.SameSourceCount != 2 || pv.NewCount != 0 {
		t.Fatalf("same source preview: %+v", pv)
	}
	if pv.Items[0].State != "same_source" {
		t.Fatalf("state=%s", pv.Items[0].State)
	}
	res, err := e.svc.BatchCommit(ctx, domain.BatchCommitRequest{BatchID: "batch-src", ProductID: e.mainProduct.ID, Text: "另一种拆解\n---\n继续另一种拆解", Mode: "delimiter", SourceURL: src})
	if err != nil || res.Created != 2 {
		t.Fatalf("same source commit: %+v err=%v", res, err)
	}
	var sameSource int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision WHERE c.deleted_at IS NULL AND r.source_url=?`, src).Scan(&sameSource)
	if sameSource != 3 {
		t.Fatalf("same-source cases=%d want 3", sameSource)
	}

	// Mixed valid + oversized invalid item: one transaction per item, valid one persists.
	long := strings.Repeat("字", maxCaseRawRunes+1)
	mixed := "有效条目\n---\n" + long
	pv, err = e.svc.PreviewBatch(ctx, domain.BatchPreviewRequest{ProductID: e.mainProduct.ID, Text: mixed, Mode: "delimiter"})
	if err != nil {
		t.Fatal(err)
	}
	if pv.Total != 2 || pv.NewCount != 1 || pv.InvalidCount != 1 {
		t.Fatalf("mixed preview: total=%d new=%d invalid=%d", pv.Total, pv.NewCount, pv.InvalidCount)
	}
	res, err = e.svc.BatchCommit(ctx, domain.BatchCommitRequest{BatchID: "batch-mixed", ProductID: e.mainProduct.ID, Text: mixed, Mode: "delimiter"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 1 || res.Invalid != 1 || res.Failed != 0 {
		t.Fatalf("mixed commit: %+v", res)
	}

	// Simulate a transient failure after registration, then BatchRetry only revives that item.
	commit := domain.BatchCommitRequest{BatchID: "batch-retry", ProductID: e.mainProduct.ID, Text: "可重试一\n---\n可重试二", Mode: "delimiter"}
	r1, err := e.svc.BatchCommit(ctx, commit)
	if err != nil || r1.Created != 2 {
		t.Fatalf("retry seed commit: %+v err=%v", r1, err)
	}
	second := r1.Items[1]
	if _, err := e.db.ExecContext(ctx, `DELETE FROM cases WHERE id=?`, second.CaseID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.ExecContext(ctx, `UPDATE import_items SET state='failed',created_case_id=NULL,error='simulated timeout' WHERE batch_id='batch-retry' AND ordinal=2`); err != nil {
		t.Fatal(err)
	}
	r2, err := e.svc.BatchRetry(ctx, "batch-retry")
	if err != nil {
		t.Fatalf("batch retry: %v", err)
	}
	if r2.Created != 2 || r2.Failed != 0 {
		t.Fatalf("retry result: %+v", r2)
	}
	if r2.Items[0].CaseID != r1.Items[0].CaseID {
		t.Fatal("retry recreated already-created first item")
	}
	if r2.Items[1].CaseID == "" || r2.Items[1].CaseID == second.CaseID {
		t.Fatal("failed item was not retried into a new case")
	}

	// Invalid URLs are rejected before any batch rows are written.
	_, err = e.svc.PreviewBatch(ctx, domain.BatchPreviewRequest{ProductID: e.mainProduct.ID, Text: "x", Mode: "whole", SourceURL: "javascript:alert(1)"})
	if codeOf(err) != domain.CodeInvalid {
		t.Fatalf("invalid URL err=%v", err)
	}
}
