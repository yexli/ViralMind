package wiki

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"viralmind/internal/domain"
	"viralmind/internal/model"
	"viralmind/internal/tasks"
)

type reviewWorkItem struct {
	Ordinal       int
	CaseID, Title string
	Revision      int
}

func (s *ReviewService) refreshReviewCounters(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE review_runs SET total=(SELECT count(*) FROM review_items WHERE review_id=review_runs.id),processed=(SELECT count(*) FROM review_items WHERE review_id=review_runs.id AND state='processed'),failed=(SELECT count(*) FROM review_items WHERE review_id=review_runs.id AND state='failed'),stale=(SELECT count(*) FROM review_items WHERE review_id=review_runs.id AND state='stale'),updated_at=? WHERE id=?`, wikiNow(), id)
	return err
}

func (s *ReviewService) markReviewItem(ctx context.Context, reviewID string, ordinal int, state, msg string) error {
	msg = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(msg, "\n", " "), "\r", " "))
	if utf8RuneCount(msg) > 400 {
		msg = string([]rune(msg)[:400])
	}
	_, err := s.db.ExecContext(ctx, `UPDATE review_items SET state=?,error=?,processed_at=? WHERE review_id=? AND ordinal=? AND state='pending'`, state, msg, wikiNow(), reviewID, ordinal)
	return err
}

func utf8RuneCount(s string) int { return len([]rune(s)) }

func reviewClip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

func reviewRetryOnly(err error) *tasks.TaskError {
	var ae *domain.AppError
	if errors.As(err, &ae) && ae.Code == domain.CodeNotConfigured {
		return &tasks.TaskError{Cause: err, Retryable: false, PauseReason: "model_not_configured"}
	}
	if errors.As(err, &ae) && ae.Code == domain.CodeUnauthorized {
		return &tasks.TaskError{Cause: err, Retryable: false, PauseReason: "auth_required"}
	}
	if errors.Is(err, errAnalysisInvalid) {
		return nil
	}
	var he *model.HTTPError
	if errors.As(err, &he) {
		retry, after, pause := model.RetryAdvice(err)
		if pause != "" || retry {
			return &tasks.TaskError{Cause: err, Retryable: retry, RetryAfter: after, PauseReason: pause}
		}
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return &tasks.TaskError{Cause: err, Retryable: true}
	}
	return &tasks.TaskError{Cause: err, Retryable: true}
}

func (s *ReviewService) reviewIsRunning(ctx context.Context, id string) bool {
	var st string
	if err := s.db.QueryRowContext(ctx, `SELECT state FROM review_runs WHERE id=?`, id).Scan(&st); err != nil {
		return false
	}
	return st == "running"
}

func (s *ReviewService) processReviewItem(ctx context.Context, reviewID string, it reviewWorkItem) error {
	var current int
	var deleted sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT current_revision,deleted_at FROM cases WHERE id=?`, it.CaseID).Scan(&current, &deleted)
	if err != nil || deleted.Valid || current != it.Revision {
		msg := "来源已修订或删除，快照项失效"
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			msg = err.Error()
		}
		return s.markReviewItem(ctx, reviewID, it.Ordinal, "stale", msg)
	}
	var analysisID string
	err = s.db.QueryRowContext(ctx, `SELECT cur.analysis_id FROM case_analysis_current cur JOIN case_analyses a ON a.analysis_id=cur.analysis_id WHERE cur.case_id=? AND cur.revision=? AND a.status='valid'`, it.CaseID, it.Revision).Scan(&analysisID)
	if errors.Is(err, sql.ErrNoRows) {
		v, aerr := s.analysis.AnalyzeNow(ctx, it.CaseID)
		if aerr != nil {
			if te := reviewRetryOnly(aerr); te != nil {
				return te
			}
			if e := s.markReviewItem(ctx, reviewID, it.Ordinal, "failed", aerr.Error()); e != nil {
				return e
			}
			return s.refreshReviewCounters(ctx, reviewID)
		}
		var rev2 int
		var del2 sql.NullString
		if e := s.db.QueryRowContext(ctx, `SELECT current_revision,deleted_at FROM cases WHERE id=?`, it.CaseID).Scan(&rev2, &del2); e != nil || del2.Valid || rev2 != it.Revision {
			return s.markReviewItem(ctx, reviewID, it.Ordinal, "stale", "生成分析期间来源修订，快照项失效")
		}
		analysisID = v.AnalysisID
	} else if err != nil {
		return err
	}
	var valid int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM case_analyses WHERE analysis_id=? AND case_id=? AND revision=? AND status='valid'`, analysisID, it.CaseID, it.Revision).Scan(&valid); err != nil {
		return err
	}
	if valid == 0 {
		return s.markReviewItem(ctx, reviewID, it.Ordinal, "stale", "分析版本不再对应当前快照")
	}
	res, err := s.db.ExecContext(ctx, `UPDATE review_items SET state='processed',analysis_id=?,error='',processed_at=? WHERE review_id=? AND ordinal=? AND state='pending'`, analysisID, wikiNow(), reviewID, it.Ordinal)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil
	}
	return s.refreshReviewCounters(ctx, reviewID)
}

// HandleReviewJob processes only the frozen snapshot. It resumes from item checkpoints;
// it never appends newly added cases after the review was created.
func (s *ReviewService) HandleReviewJob(ctx context.Context, job tasks.Job) error {
	var p struct {
		ReviewID string `json:"reviewId"`
	}
	if err := json.Unmarshal([]byte(job.PayloadJSON), &p); err != nil || p.ReviewID == "" {
		return &tasks.TaskError{Cause: fmt.Errorf("invalid review payload"), Retryable: false}
	}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !s.reviewIsRunning(ctx, p.ReviewID) {
			return nil
		}
		rows, err := s.db.QueryContext(ctx, `SELECT ordinal,case_id,title_snapshot,case_revision FROM review_items WHERE review_id=? AND state='pending' ORDER BY ordinal`, p.ReviewID)
		if err != nil {
			return err
		}
		var items []reviewWorkItem
		for rows.Next() {
			var it reviewWorkItem
			if err := rows.Scan(&it.Ordinal, &it.CaseID, &it.Title, &it.Revision); err != nil {
				rows.Close()
				return err
			}
			items = append(items, it)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if !s.reviewIsRunning(ctx, p.ReviewID) {
				return nil
			}
			if err := s.processReviewItem(ctx, p.ReviewID, it); err != nil {
				return err
			}
		}
	}
	if err := s.refreshReviewCounters(ctx, p.ReviewID); err != nil {
		return err
	}
	var total, processed, failed, stale int
	if err := s.db.QueryRowContext(ctx, `SELECT total,processed,failed,stale FROM review_runs WHERE id=?`, p.ReviewID).Scan(&total, &processed, &failed, &stale); err != nil {
		return err
	}
	report, err := s.buildReviewReport(ctx, p.ReviewID, total, processed, failed, stale)
	if err != nil {
		return &tasks.TaskError{Cause: err, Retryable: true}
	}
	b, _ := json.Marshal(report)
	final := "completed"
	if failed+stale > 0 {
		final = "partial"
	}
	now := wikiNow()
	res, err := s.db.ExecContext(ctx, `UPDATE review_runs SET state=?,report_json=?,processed=?,failed=?,stale=?,total=?,updated_at=?,completed_at=? WHERE id=? AND state='running'`, final, string(b), processed, failed, stale, total, now, now, p.ReviewID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil
	}
	return nil
}

type findingCount struct {
	F domain.ReviewFinding
	N int
}

func topFindings(m map[string]*findingCount, limit int) []domain.ReviewFinding {
	arr := make([]*findingCount, 0, len(m))
	for _, v := range m {
		arr = append(arr, v)
	}
	sort.SliceStable(arr, func(i, j int) bool {
		if arr[i].N != arr[j].N {
			return arr[i].N > arr[j].N
		}
		return arr[i].F.CaseTitle < arr[j].F.CaseTitle
	})
	if len(arr) > limit {
		arr = arr[:limit]
	}
	out := make([]domain.ReviewFinding, 0, len(arr))
	for _, v := range arr {
		out = append(out, v.F)
	}
	return out
}

func (s *ReviewService) buildReviewReport(ctx context.Context, id string, total, processed, failed, stale int) (domain.ReviewReport, error) {
	rep := domain.ReviewReport{GeneratedAt: wikiNow(), Total: total, Processed: processed, Failed: failed, Stale: stale, CoveragePercent: 0, CategoryFrequency: []domain.ReviewCountItem{}, CreativeTags: []domain.ReviewCountItem{}, Gaps: []domain.ReviewCountItem{}, TopHooks: []domain.ReviewFinding{}, TopStructures: []domain.ReviewFinding{}, Notes: []string{}}
	if total > 0 {
		rep.CoveragePercent = round1(float64(processed) * 100 / float64(total))
	}
	type proc struct{ caseID, title, json string }
	rows, err := s.db.QueryContext(ctx, `SELECT i.case_id,i.title_snapshot,COALESCE(a.structured_json,'') FROM review_items i LEFT JOIN case_analyses a ON a.analysis_id=i.analysis_id WHERE i.review_id=? AND i.state='processed' ORDER BY i.ordinal`, id)
	if err != nil {
		return rep, err
	}
	var ps []proc
	for rows.Next() {
		var p proc
		if err := rows.Scan(&p.caseID, &p.title, &p.json); err != nil {
			rows.Close()
			return rep, err
		}
		ps = append(ps, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return rep, err
	}
	if err := rows.Close(); err != nil {
		return rep, err
	}
	catCount := map[string]int{}
	tagCount := map[string]int{}
	hooks := map[string]*findingCount{}
	structs := map[string]*findingCount{}
	unclass := 0
	for _, p := range ps {
		var a domain.CaseAnalysis
		if p.json == "" || json.Unmarshal([]byte(p.json), &a) != nil {
			continue
		}
		seenCat := map[string]bool{}
		for _, c := range a.Categories {
			if domain.ValidAnalysisCategory(c) && !seenCat[c] {
				seenCat[c] = true
				catCount[c]++
			}
		}
		if len(seenCat) == 0 {
			unclass++
		}
		seenTag := map[string]bool{}
		for _, t := range a.CreativeTags {
			t = strings.TrimSpace(t)
			if t != "" && !seenTag[t] {
				seenTag[t] = true
				tagCount[t]++
			}
		}
		if h := strings.TrimSpace(a.Hook); h != "" {
			if _, ok := hooks[h]; !ok {
				hooks[h] = &findingCount{F: domain.ReviewFinding{CaseID: p.caseID, CaseTitle: p.title, Text: reviewClip(h, 260)}}
			}
			hooks[h].N++
		}
		if st := strings.TrimSpace(a.Structure); st != "" {
			if _, ok := structs[st]; !ok {
				structs[st] = &findingCount{F: domain.ReviewFinding{CaseID: p.caseID, CaseTitle: p.title, Text: reviewClip(st, 260)}}
			}
			structs[st].N++
		}
	}
	rep.UnclassifiedCount = unclass
	for _, cat := range domain.AnalysisCategories {
		n := catCount[cat.Code]
		item := domain.ReviewCountItem{Key: cat.Code, Label: cat.Label, Count: n}
		if processed > 0 {
			item.Share = round1(float64(n) * 100 / float64(processed))
		}
		rep.CategoryFrequency = append(rep.CategoryFrequency, item)
		if n == 0 {
			rep.Gaps = append(rep.Gaps, item)
		}
	}
	type kv struct {
		K string
		N int
	}
	tks := []kv{}
	for k, n := range tagCount {
		tks = append(tks, kv{k, n})
	}
	sort.SliceStable(tks, func(i, j int) bool {
		if tks[i].N != tks[j].N {
			return tks[i].N > tks[j].N
		}
		return tks[i].K < tks[j].K
	})
	if len(tks) > 15 {
		tks = tks[:15]
	}
	for _, x := range tks {
		it := domain.ReviewCountItem{Key: x.K, Label: x.K, Count: x.N}
		if processed > 0 {
			it.Share = round1(float64(x.N) * 100 / float64(processed))
		}
		rep.CreativeTags = append(rep.CreativeTags, it)
	}
	rep.TopHooks = topFindings(hooks, 5)
	rep.TopStructures = topFindings(structs, 5)
	fr, err := s.db.QueryContext(ctx, `SELECT case_id,title_snapshot,state,error FROM review_items WHERE review_id=? AND state IN ('failed','stale') ORDER BY ordinal`, id)
	if err != nil {
		return rep, err
	}
	for fr.Next() {
		var f domain.ReviewFailure
		if err := fr.Scan(&f.CaseID, &f.Title, &f.State, &f.Error); err != nil {
			fr.Close()
			return rep, err
		}
		rep.Failures = append(rep.Failures, f)
	}
	if err := fr.Close(); err != nil {
		return rep, err
	}
	if rep.Failures == nil {
		rep.Failures = []domain.ReviewFailure{}
	}
	completeWord := "不完整"
	if failed == 0 && stale == 0 && processed == total {
		completeWord = "完整"
	}
	rep.Summary = fmt.Sprintf("冻结快照共 %d 条有效案例；已处理 %d 条（覆盖率 %.1f%%），失败 %d 条，陈旧 %d 条，本次覆盖%s。", total, processed, rep.CoveragePercent, failed, stale, completeWord)
	rep.Notes = append(rep.Notes, "频次为多选：同一有效分析在每个类别只计一次，类别频次合计可超过已处理案例数。", "零观测类别仅表示当前快照缺口，不代表该方向无价值。", "失败或陈旧项目未计入频次；报告是当前快照的聚合，不是 Top-K 假称全库。", "活跃画像由实际当前案例分析计算；模型综合（若 completed）仅基于该冻结聚合且不回写 Wiki。")
	rep.ModelSynthesis = s.reviewModelSynthesis(ctx, rep)
	if ctx.Err() != nil {
		return rep, ctx.Err()
	}
	return rep, nil
}

func (s *ReviewService) reviewJobID(ctx context.Context, id string) (string, string, error) {
	var st, job string
	err := s.db.QueryRowContext(ctx, `SELECT state,job_id FROM review_runs WHERE id=?`, id).Scan(&st, &job)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", domain.Err(domain.CodeNotFound, "复盘任务不存在。")
	}
	return st, job, err
}

func (s *ReviewService) PauseReview(ctx context.Context, id string) error {
	st, job, err := s.reviewJobID(ctx, id)
	if err != nil {
		return err
	}
	if st == "paused" {
		return nil
	}
	if st != "running" {
		return domain.Err(domain.CodeConflict, "只有进行中的复盘可以暂停。")
	}
	if err := s.tasks.PauseJob(ctx, job); err != nil {
		if !errors.Is(err, tasks.ErrInvalidState) {
			return err
		}
		if _, e := s.tasks.Get(ctx, job); e != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, `UPDATE review_runs SET state='paused',updated_at=? WHERE id=? AND state='running'`, wikiNow(), id)
	return err
}

func (s *ReviewService) ResumeReview(ctx context.Context, id string) error {
	st, job, err := s.reviewJobID(ctx, id)
	if err != nil {
		return err
	}
	if st != "paused" {
		return domain.Err(domain.CodeConflict, "只有已暂停的复盘可以继续。")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE review_runs SET state='running',updated_at=? WHERE id=?`, wikiNow(), id); err != nil {
		return err
	}
	if err := s.tasks.ResumeJob(ctx, job); err != nil {
		if !errors.Is(err, tasks.ErrInvalidState) {
			_, _ = s.db.ExecContext(ctx, `UPDATE review_runs SET state='paused' WHERE id=?`, id)
			return err
		}
		var jst string
		if e := s.db.QueryRowContext(ctx, `SELECT state FROM jobs WHERE id=?`, job).Scan(&jst); e == nil && (jst == "queued" || jst == "running") {
			return nil
		}
		_, _ = s.db.ExecContext(ctx, `UPDATE review_runs SET state='paused' WHERE id=?`, id)
		return domain.Err(domain.CodeConflict, "任务当前状态无法继续，请重新开始或重试失败项。")
	}
	return nil
}

func (s *ReviewService) CancelReview(ctx context.Context, id string) error {
	st, job, err := s.reviewJobID(ctx, id)
	if err != nil {
		return err
	}
	if st != "running" && st != "paused" {
		return domain.Err(domain.CodeConflict, "只有进行中或已暂停的复盘可以取消。")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE review_runs SET state='cancelled',updated_at=? WHERE id=?`, wikiNow(), id); err != nil {
		return err
	}
	_ = s.tasks.CancelJob(ctx, job)
	return nil
}

func (s *ReviewService) RetryReviewFailed(ctx context.Context, id string) (domain.ReviewRunDetail, error) {
	st, job, err := s.reviewJobID(ctx, id)
	if err != nil {
		return domain.ReviewRunDetail{}, err
	}
	if st != "partial" {
		return domain.ReviewRunDetail{}, domain.Err(domain.CodeConflict, "只有部分完成的复盘可以重试失败项。")
	}
	var failed int
	_ = s.db.QueryRowContext(ctx, `SELECT count(*) FROM review_items WHERE review_id=? AND state='failed'`, id).Scan(&failed)
	if failed == 0 {
		return domain.ReviewRunDetail{}, domain.Err(domain.CodeConflict, "没有可重试的失败项。")
	}
	var newJob string
	err = s.db.WithWrite(ctx, func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(ctx, `UPDATE review_items SET state='pending',error='',processed_at='' WHERE review_id=? AND state='failed'`, id); e != nil {
			return e
		}
		if _, e := tx.ExecContext(ctx, `UPDATE review_runs SET state='running',report_json='',completed_at='',stale_at=stale_at,updated_at=? WHERE id=?`, wikiNow(), id); e != nil {
			return e
		}
		payload, _ := json.Marshal(map[string]any{"reviewId": id})
		var e error
		newJob, _, e = tasks.EnqueueTx(ctx, tx, "review", "review_retry:"+id+":"+wikiNow(), string(payload), time.Time{})
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, `UPDATE review_runs SET job_id=? WHERE id=?`, newJob, id)
		return e
	})
	_ = job
	if err != nil {
		return domain.ReviewRunDetail{}, err
	}
	if e := s.refreshReviewCounters(ctx, id); e != nil {
		return domain.ReviewRunDetail{}, e
	}
	return s.GetReview(ctx, id)
}
