package creative

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
	"unicode"

	"viralmind/internal/domain"
)

type compareDims struct{ Hook, Structure, Visual, Marketing string }

func dimsFromOutline(o domain.CreativeOutline) compareDims {
	var seg strings.Builder
	for _, s := range o.Segments {
		seg.WriteString(s.Label)
		seg.WriteString(" ")
		seg.WriteString(s.Content)
		seg.WriteString(" ")
	}
	return compareDims{Hook: o.Hook, Structure: o.Type + " " + o.Development + " " + o.Ending + " " + seg.String(), Visual: o.VisualNotes, Marketing: o.ProductFit + " " + strings.Join(o.Tags, " ") + " " + o.InnovationNotes}
}

func dimsFromAnalysis(a domain.CaseAnalysis) compareDims {
	return compareDims{Hook: a.Hook, Structure: a.Structure, Visual: strings.Join(a.Shots, " "), Marketing: a.Marketing + " " + a.ProductExpression}
}

func featureSet(s string) map[string]bool {
	out := map[string]bool{}
	var han []rune
	flush := func() {
		for i := 0; i+1 < len(han); i++ {
			out[string(han[i:i+2])] = true
		}
	}
	var word strings.Builder
	flushWord := func() {
		w := strings.ToLower(word.String())
		if len([]rune(w)) >= 2 {
			out[w] = true
		}
		word.Reset()
	}
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			flushWord()
			han = append(han, r)
			continue
		}
		if len(han) > 0 {
			flush()
			han = nil
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			word.WriteRune(r)
		} else {
			flushWord()
		}
	}
	flushWord()
	if len(han) > 0 {
		flush()
	}
	return out
}

func levelForScore(s float64) string {
	if s >= 0.55 {
		return "high"
	}
	if s >= 0.25 {
		return "medium"
	}
	if s > 0 {
		return "low"
	}
	return "none"
}
func rankLevel(s string) int {
	switch s {
	case "high":
		return 3
	case "medium":
		return 2
	case "low":
		return 1
	}
	return 0
}

func compareDimsFor(base, other compareDims) ([]domain.CompareDimension, string) {
	vals := []struct{ key, label, a, b string }{{"hook", "开场", base.Hook, other.Hook}, {"structure", "结构", base.Structure, other.Structure}, {"visual", "视觉", base.Visual, other.Visual}, {"marketing", "营销", base.Marketing, other.Marketing}}
	var out []domain.CompareDimension
	overall := "none"
	for _, v := range vals {
		a := featureSet(v.a)
		b := featureSet(v.b)
		inter := []string{}
		for k := range a {
			if b[k] {
				inter = append(inter, k)
			}
		}
		baseN := len(a) + len(b) - len(inter)
		score := 0.0
		if baseN > 0 {
			score = float64(len(inter)) / float64(baseN)
		}
		lvl := levelForScore(score)
		if rankLevel(lvl) > rankLevel(overall) {
			overall = lvl
		}
		sort.Slice(inter, func(i, j int) bool {
			if len(inter[i]) != len(inter[j]) {
				return len(inter[i]) > len(inter[j])
			}
			return inter[i] < inter[j]
		})
		if len(inter) > 6 {
			inter = inter[:6]
		}
		if inter == nil {
			inter = []string{}
		}
		out = append(out, domain.CompareDimension{Key: v.key, Label: v.label, Level: lvl, Matches: inter})
	}
	return out, overall
}

func truncateRunes(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

// CompareCreative performs an explicitly local, explainable candidate comparison.
// It never claims a percentage duplicate rate and never sends data to an external model.
func (s *Service) CompareCreative(ctx context.Context, versionID string) (domain.CompareReport, error) {
	base, err := s.GetVersion(ctx, versionID)
	if err != nil {
		return domain.CompareReport{}, err
	}
	rep := domain.CompareReport{VersionID: versionID, Candidates: []domain.CompareCandidate{}, Counts: map[string]int{}, GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano), Method: "本地结构特征与证据候选；不调用外部模型，不输出相似度百分比。", Limitations: "二字符/词形重叠仅用于候选召回和四维解释，不是抄袭或重复率结论；未分析案例只能作为原文关键词候选。"}
	bd := dimsFromOutline(base.Outline)
	type rawCand struct {
		cand     domain.CompareCandidate
		score    float64
		priority int
		dims     compareDims
	}
	var raw []rawCand
	seen := map[string]bool{}
	add := func(kind, id, title, group, excerpt, note string, dims compareDims, priority int) {
		key := kind + "|" + id
		if seen[key] || id == base.ID {
			return
		}
		seen[key] = true
		dd, ov := compareDimsFor(bd, dims)
		sc := 0.0
		for _, d := range dd {
			sc += float64(rankLevel(d.Level))
		}
		raw = append(raw, rawCand{domain.CompareCandidate{Kind: kind, ID: id, Title: title, Group: group, Excerpt: truncateRunes(excerpt, 280), Dimensions: dd, Overall: ov, Note: note}, sc, priority, dims})
	}
	versions, verr := s.ListCreativeVersions(ctx, domain.CreativeListFilter{ProductID: base.ProductID})
	if verr == nil {
		if len(versions) > 80 {
			versions = versions[:80]
		}
		for _, v := range versions {
			if v.ID == base.ID {
				continue
			}
			group := "history"
			priority := 3
			if v.TurnID == base.TurnID {
				group = "same_batch"
				priority = 0
			} else if v.CreativeID == base.CreativeID {
				group = "same_lineage"
				priority = 1
			}
			add("creative", v.ID, v.Outline.Title, group, v.Outline.Hook, "历史创意大纲四维比较（父链单列）。", dimsFromOutline(v.Outline), priority)
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.current_revision,r.title,r.raw_text,COALESCE(a.structured_json,''),COALESCE(a.analysis_id,'') FROM cases c JOIN case_revisions r ON r.case_id=c.id AND r.revision=c.current_revision LEFT JOIN case_analysis_current cur ON cur.case_id=c.id AND cur.revision=c.current_revision LEFT JOIN case_analyses a ON a.analysis_id=cur.analysis_id WHERE c.deleted_at IS NULL ORDER BY c.updated_at DESC LIMIT 300`)
	if err != nil {
		return rep, err
	}
	type caseRow struct {
		id, title, raw, analysisJSON, analysisID string
		rev                                      int
	}
	var cases []caseRow
	for rows.Next() {
		var x caseRow
		if err := rows.Scan(&x.id, &x.rev, &x.title, &x.raw, &x.analysisJSON, &x.analysisID); err != nil {
			rows.Close()
			return rep, err
		}
		cases = append(cases, x)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return rep, err
	}
	if err := rows.Close(); err != nil {
		return rep, err
	}
	for _, x := range cases {
		var d compareDims
		note := "未分析：仅原文关键词候选，不能视为结构判断。"
		if x.analysisID != "" && x.analysisJSON != "" {
			var a domain.CaseAnalysis
			if json.Unmarshal([]byte(x.analysisJSON), &a) == nil {
				d = dimsFromAnalysis(a)
				note = "基于当前有效分析版本的结构化四维比较。"
			}
		} else {
			d = compareDims{Hook: x.raw, Structure: x.raw, Visual: x.raw, Marketing: x.raw}
		}
		add("case", x.id, x.title, "case", x.raw, note, d, 4)
	}
	sort.SliceStable(raw, func(i, j int) bool {
		if raw[i].score != raw[j].score {
			return raw[i].score > raw[j].score
		}
		if raw[i].priority != raw[j].priority {
			return raw[i].priority < raw[j].priority
		}
		return raw[i].cand.Title < raw[j].cand.Title
	})
	limit := 12
	if len(raw) < limit {
		limit = len(raw)
	}
	for i := 0; i < limit; i++ {
		rep.Candidates = append(rep.Candidates, raw[i].cand)
		rep.Counts[raw[i].cand.Group]++
	}
	if rep.Counts == nil {
		rep.Counts = map[string]int{}
	}
	// Optional AI structural review of the top local candidates (max 4). The
	// candidate recall above stays local and deterministic; AI failure is shown
	// as a label and never turns the report into a false duplicate verdict.
	aiN := len(rep.Candidates)
	if aiN > 4 {
		aiN = 4
	}
	if aiN > 0 {
		inputs := make([]aiCompareCandidate, 0, aiN)
		for i := 0; i < aiN; i++ {
			inputs = append(inputs, aiCompareCandidate{ID: raw[i].cand.ID, Kind: raw[i].cand.Kind, Title: raw[i].cand.Title, BaseDims: bd, CandidateDims: raw[i].dims})
		}
		rep.AIAnalysis = s.compareWithModel(ctx, base, inputs)
	}
	return rep, nil
}

var _ = sql.ErrNoRows
var _ = errors.Is
