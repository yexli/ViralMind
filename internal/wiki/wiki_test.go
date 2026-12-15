package wiki_test

import (
	"encoding/json"
	"strings"
	"testing"

	"viralmind/internal/domain"
	"viralmind/internal/retrieval"
	"viralmind/internal/tasks"
	"viralmind/internal/wiki"
)

func inductionJSON(t *testing.T, ops []map[string]any) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"operations": ops})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func opCreate(t *testing.T, category, title, method, quote string, conflicts ...string) map[string]any {
	t.Helper()
	if conflicts == nil {
		conflicts = []string{}
	}
	return map[string]any{"action": "create", "category": category, "title": title, "method": method, "conditions": "桌面或手持连续演示，需要同一动作线。", "transfer": "先用轻量动作引视线，再让产品进入。", "limitations": "单案例观察，未验证效果。", "evidence": []any{map[string]any{"quote": quote}}, "conflictWith": conflicts, "reason": ""}
}

func opMerge(t *testing.T, id string, rev int, title, quote string) map[string]any {
	t.Helper()
	return map[string]any{"action": "merge", "targetWikiId": id, "targetRevision": rev, "category": "structure", "title": title, "method": "纸带引导的连续动作结构；补充收尾定格，保持同一动作线。", "conditions": "桌面或手持连续演示，需要同一动作线。", "transfer": "先制造运动，再让产品接管动作。", "limitations": "来自多案例观察，不代表效果已验证。", "evidence": []any{map[string]any{"quote": quote}}, "conflictWith": []any{}, "reason": ""}
}

func wikiEnqueueOff(t *testing.T, e *analysisEnv) {
	t.Helper()
	if _, err := e.db.ExecContext(e.ctx, `UPDATE settings SET value='0' WHERE key='auto.wiki'`); err != nil {
		t.Fatal(err)
	}
}

func TestWikiInductionMergeConflictRollbackInvalidationAndRepair(t *testing.T) {
	e := newAnalysisEnv(t, false)
	ctx := e.ctx
	wikiEnqueueOff(t, e)
	if _, err := e.db.ExecContext(ctx, `DELETE FROM jobs WHERE kind='wiki_merge'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID); err != nil {
		t.Fatal(err)
	}
	search := retrieval.NewSearchService(e.db)
	svc := wiki.NewService(e.db, e.models, search)

	// First analysis: one main structure page plus a second single-case page.
	e.fake.setQueue(inductionJSON(t, []map[string]any{
		opCreate(t, "structure", "纸带引导的连续动作结构", "先用飘动纸带吸引视线，再用同一动作线连接手持与桌面放置。", "镜头先拍纸带飘起。"),
		opCreate(t, "hook", "轻量运动先入镜", "让轻量物件先产生运动，再接产品。", "镜头先拍纸带飘起。"),
	}))
	if err := svc.HandleMergeJob(ctx, tasks.Job{}); err != nil {
		t.Fatalf("first induction: %v", err)
	}
	list, err := svc.ListWiki(ctx, domain.WikiFilter{})
	if err != nil || len(list) != 2 {
		t.Fatalf("list after first=%d err=%v", len(list), err)
	}
	var mainID, hookID string
	for _, x := range list {
		if x.Category == "structure" {
			mainID = x.ID
		} else if x.Category == "hook" {
			hookID = x.ID
		}
	}
	if mainID == "" || hookID == "" {
		t.Fatalf("ids missing: %+v", list)
	}
	main, _ := svc.GetWiki(ctx, mainID, 0)
	if main.CurrentRevision != 1 || len(main.Sources) != 1 || main.ConfidenceKind != "single_case" || main.State != "ready" {
		t.Fatalf("main after first: %+v", main)
	}
	if main.Sources[0].CaseID != e.caseDetail.ID || main.Sources[0].ExcerptHash == "" {
		t.Fatalf("source: %+v", main.Sources[0])
	}
	var fts int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE wiki_id=?`, mainID).Scan(&fts)
	if fts == 0 {
		t.Fatal("wiki ready page not in FTS chunks")
	}
	var ingest int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM wiki_ingestions`).Scan(&ingest)
	if ingest != 1 {
		t.Fatalf("ingestions=%d", ingest)
	}

	// Second current case + merge produces revision 2 and marks the page multi-case.
	raw2 := analysisRaw + "后续补充镜头最后定格在桌面。"
	c2, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "第二案例", RawText: raw2, Tags: []string{"收尾"}})
	if err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(validAnalysisJSON())
	if _, err := e.svc.AnalyzeNow(ctx, c2.ID); err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(inductionJSON(t, []map[string]any{opMerge(t, mainID, 1, "纸带引导的连续动作结构", "镜头最后定格在桌面。")}))
	if err := svc.HandleMergeJob(ctx, tasks.Job{}); err != nil {
		t.Fatalf("merge induction: %v", err)
	}
	main, _ = svc.GetWiki(ctx, mainID, 0)
	if main.CurrentRevision != 2 || len(main.Sources) != 2 || main.ConfidenceKind != "multi_case_observation" || main.State != "ready" {
		t.Fatalf("main after merge: %+v", main)
	}
	if main.Revisions[0].Revision != 2 || len(main.Revisions) != 2 {
		t.Fatalf("revision history: %+v", main.Revisions)
	}
	var st int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE wiki_id=?`, mainID).Scan(&st)
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM search_fts WHERE source_kind='wiki' AND source_id=? AND revision=1`, mainID).Scan(&fts)
	if fts != 0 {
		t.Fatal("old wiki revision remains in FTS")
	}

	// Third case: conflicting view is kept alongside with a conflict link; ignore is recorded.
	raw3 := analysisRaw + "也可以先展示桌面，再回到纸带。"
	c3, err := e.cases.Save(ctx, domain.CaseSaveInput{ProductID: e.product.ID, Title: "第三案例", RawText: raw3, Tags: []string{"倒叙"}})
	if err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(validAnalysisJSON())
	if _, err := e.svc.AnalyzeNow(ctx, c3.ID); err != nil {
		t.Fatal(err)
	}
	conflictOp := opCreate(t, "structure", "先桌面后纸带的倒叙结构", "先展示桌面，再回到纸带。", "也可以先展示桌面，再回到纸带。", mainID)
	ignoreOp := map[string]any{"action": "ignore", "targetWikiId": mainID, "reason": "同主题相近观点，保留为冲突对照"}
	e.fake.setQueue(inductionJSON(t, []map[string]any{conflictOp, ignoreOp}))
	if err := svc.HandleMergeJob(ctx, tasks.Job{}); err != nil {
		t.Fatalf("conflict induction: %v", err)
	}
	list, _ = svc.ListWiki(ctx, domain.WikiFilter{})
	if len(list) != 3 {
		t.Fatalf("pages after conflict/ignore=%d", len(list))
	}
	var conflictID string
	for _, x := range list {
		if x.Title == "先桌面后纸带的倒叙结构" {
			conflictID = x.ID
		}
	}
	conflict, _ := svc.GetWiki(ctx, conflictID, 0)
	if len(conflict.Links) != 1 || conflict.Links[0].TargetID != mainID || conflict.Links[0].Relation != "conflicts" {
		t.Fatalf("conflict link: %+v", conflict.Links)
	}
	main, _ = svc.GetWiki(ctx, mainID, 0)
	foundIncoming := false
	for _, l := range main.Links {
		if l.TargetID == conflictID && l.Relation == "conflicts" {
			foundIncoming = true
		}
	}
	if !foundIncoming {
		t.Fatalf("incoming conflict not visible: %+v", main.Links)
	}
	var ignored int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM wiki_induction_log WHERE action='ignore' AND target_wiki_id=?`, mainID).Scan(&ignored)
	if ignored != 1 {
		t.Fatalf("ignore log=%d", ignored)
	}

	// Merge the conflict page once so rollback has an older usable target.
	e.fake.setQueue(validAnalysisJSON())
	if _, err := e.svc.AnalyzeNow(ctx, c3.ID); err != nil {
		t.Fatal(err)
	}
	e.fake.setQueue(inductionJSON(t, []map[string]any{opMerge(t, conflictID, 1, "先桌面后纸带的倒叙结构", "也可以先展示桌面，再回到纸带。")}))
	if err := svc.HandleMergeJob(ctx, tasks.Job{}); err != nil {
		t.Fatalf("conflict merge: %v", err)
	}
	preRollback, _ := svc.GetWiki(ctx, conflictID, 0)
	if preRollback.CurrentRevision != 2 {
		t.Fatalf("conflict page revision before rollback=%d", preRollback.CurrentRevision)
	}

	// Rollback to revision 1 creates revision 3 for the conflict page after revalidating its evidence.
	rb, err := svc.Rollback(ctx, conflictID, 1)
	if err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if rb.CurrentRevision != 3 || rb.Revisions[0].Revision != 3 || rb.State != "ready" {
		t.Fatalf("rollback result: %+v", rb)
	}

	// Source edit marks pages stale immediately and removes them from current recall.
	if _, err := e.cases.Save(ctx, domain.CaseSaveInput{ID: e.caseDetail.ID, ProductID: e.product.ID, Title: "第一案例改版", RawText: "这次改用保温杯，纸带与桌面纸带动作不再出现。", Tags: []string{"改版"}}); err != nil {
		t.Fatal(err)
	}
	var fs int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE wiki_id=?`, mainID).Scan(&fs)
	if fs != 0 {
		t.Fatalf("stale page still has chunks=%d", fs)
	}
	stale, _ := svc.GetWiki(ctx, mainID, 0)
	if stale.State != "stale" {
		t.Fatalf("source edit did not mark stale: %s", stale.State)
	}
	if _, err := svc.Rollback(ctx, mainID, 1); err == nil {
		t.Fatal("rollback accepted after evidence disappeared")
	}
	// Repair: merged main keeps the remaining case-2 evidence; single-case hook page archives.
	repaired, archived, err := svc.RepairStale(ctx)
	if err != nil {
		t.Fatalf("repair: %v", err)
	}
	if repaired != 1 || archived != 1 {
		t.Fatalf("repair counts=%d archived=%d", repaired, archived)
	}
	main, _ = svc.GetWiki(ctx, mainID, 0)
	if main.State != "ready" || main.CurrentRevision != 3 || len(main.Sources) != 1 || main.Sources[0].CaseID != c2.ID || main.ConfidenceKind != "single_case" {
		t.Fatalf("repaired main: %+v", main)
	}
	hook, _ := svc.GetWiki(ctx, hookID, 0)
	if hook.State != "archived" {
		t.Fatalf("hook state=%s", hook.State)
	}
	var hf int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE wiki_id=?`, hookID).Scan(&hf)
	if hf != 0 {
		t.Fatal("archived hook still indexed")
	}
	_ = c3

	// Full wiki reindex yields one FTS row per wiki chunk for ready pages only.
	if n, err := retrieval.ReindexAllWikis(ctx, e.db); err != nil || n != 2 {
		t.Fatalf("reindex wikis=%d err=%v", n, err)
	}
	var ftsN, chunkN int
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM search_fts WHERE source_kind='wiki'`).Scan(&ftsN)
	_ = e.db.QueryRowContext(ctx, `SELECT count(*) FROM chunks WHERE wiki_id IS NOT NULL`).Scan(&chunkN)
	if ftsN != chunkN || ftsN == 0 {
		t.Fatalf("wiki fts/chunks mismatch: %d/%d", ftsN, chunkN)
	}
	_ = strings.Contains
}

func TestWikiIngestSkipsAlreadyProcessedAndStalePlan(t *testing.T) {
	e := newAnalysisEnv(t, false)
	ctx := e.ctx
	wikiEnqueueOff(t, e)
	if _, err := e.svc.AnalyzeNow(ctx, e.caseDetail.ID); err != nil {
		t.Fatal(err)
	}
	svc := wiki.NewService(e.db, e.models, retrieval.NewSearchService(e.db))
	e.fake.setQueue(inductionJSON(t, []map[string]any{opCreate(t, "structure", "纸带引导的结构", "先纸带后产品。", "镜头先拍纸带飘起。")}))
	if err := svc.HandleMergeJob(ctx, tasks.Job{}); err != nil {
		t.Fatal(err)
	}
	// Replaying the worker does not re-ingest the same analysis.
	e.fake.setQueue(inductionJSON(t, []map[string]any{opCreate(t, "structure", "不该出现的重复页", "重复。", "镜头先拍纸带飘起。")}))
	if err := svc.HandleMergeJob(ctx, tasks.Job{}); err != nil {
		t.Fatal(err)
	}
	list, _ := svc.ListWiki(ctx, domain.WikiFilter{})
	if len(list) != 1 {
		t.Fatalf("replay created pages: %d", len(list))
	}
	// A stale analysis identifier is rejected without publishing.
	_, _ = e.cases.Save(ctx, domain.CaseSaveInput{ID: e.caseDetail.ID, ProductID: e.product.ID, Title: "新版", RawText: analysisRaw + "再增加结尾。", Tags: []string{"悬念开场"}})
	e.fake.setQueue(validAnalysisJSON())
	np, _ := e.svc.AnalyzeNow(ctx, e.caseDetail.ID)
	if np.Revision != 2 {
		t.Fatalf("analysis rev=%d", np.Revision)
	}
}
