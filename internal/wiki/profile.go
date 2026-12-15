package wiki

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"viralmind/internal/domain"
)

func round1(v float64) float64 { return math.Round(v*10) / 10 }

// GetProfile computes the six-category creative portrait strictly from current,
// valid analyses of active case revisions. Total cases are the coverage denominator;
// pending and failed cases are never assumed to have zero tags.
func (s *Service) GetProfile(ctx context.Context, productID string) (domain.CreativeProfile, error) {
	prof := domain.CreativeProfile{ProductID: productID, DictionaryVersion: domain.AnalysisDictionaryVersion, Axes: []domain.ProfileAxis{}, Gaps: []domain.ProfileAxis{}, ComputedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	err := s.db.QueryRowContext(ctx, `SELECT name FROM products WHERE id=? AND deleted_at IS NULL`, productID).Scan(&prof.ProductName)
	if errors.Is(err, sql.ErrNoRows) {
		return prof, domain.Err(domain.CodeNotFound, "产品不存在或已删除。")
	}
	if err != nil {
		return prof, err
	}
	type row struct {
		ID       string
		Rev      int
		Analysis sql.NullString
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.current_revision,cur.analysis_id FROM cases c LEFT JOIN case_analysis_current cur ON cur.case_id=c.id AND cur.revision=c.current_revision WHERE c.product_id=? AND c.deleted_at IS NULL`, productID)
	if err != nil {
		return prof, err
	}
	var cases []row
	for rows.Next() {
		var c row
		if err := rows.Scan(&c.ID, &c.Rev, &c.Analysis); err != nil {
			rows.Close()
			return prof, err
		}
		cases = append(cases, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return prof, err
	}
	if err := rows.Close(); err != nil {
		return prof, err
	}
	prof.TotalCases = len(cases)
	counts := map[string]int{}
	caseRev := map[string]int{}
	for _, c := range cases {
		caseRev[c.ID] = c.Rev
		if !c.Analysis.Valid {
			continue
		}
		prof.AnalyzedCases++
		var axisRows int
		_ = s.db.QueryRowContext(ctx, `SELECT count(*) FROM analysis_axes ax JOIN case_analyses a ON a.analysis_id=ax.analysis_id WHERE ax.analysis_id=? AND a.status='valid'`, c.Analysis.String).Scan(&axisRows)
		if axisRows == 0 {
			prof.UnclassifiedCases++
			continue
		}
		ar, err := s.db.QueryContext(ctx, `SELECT ax.axis_code FROM analysis_axes ax JOIN case_analyses a ON a.analysis_id=ax.analysis_id WHERE ax.analysis_id=? AND a.status='valid'`, c.Analysis.String)
		if err != nil {
			return prof, err
		}
		for ar.Next() {
			var code string
			if err := ar.Scan(&code); err != nil {
				ar.Close()
				return prof, err
			}
			if domain.ValidAnalysisCategory(code) {
				counts[code]++
			} else {
				prof.OtherCases++
			}
		}
		ar.Close()
	}
	// The latest analyze job state for a still-unanalysed current revision separates failure from pending.
	failed := map[string]bool{}
	if jr, err := s.db.QueryContext(ctx, `SELECT state,payload_json FROM jobs WHERE kind='analyze' ORDER BY updated_at ASC, created_at ASC`); err == nil {
		for jr.Next() {
			var st, pj string
			if err := jr.Scan(&st, &pj); err != nil {
				continue
			}
			var p AnalyzePayload
			if json.Unmarshal([]byte(pj), &p) != nil || p.CaseID == "" {
				continue
			}
			rev, ok := caseRev[p.CaseID]
			if !ok || rev != p.Revision {
				continue
			}
			hasAnalysis := false
			for _, c := range cases {
				if c.ID == p.CaseID && c.Analysis.Valid {
					hasAnalysis = true
					break
				}
			}
			if hasAnalysis {
				continue
			}
			switch st {
			case "failed", "paused":
				failed[p.CaseID] = true
			case "queued", "running", "retry_wait":
				failed[p.CaseID] = false
			}
		}
		jr.Close()
	}
	for cid := range failed {
		if failed[cid] {
			prof.FailedCases++
		}
	}
	if p := prof.TotalCases - prof.AnalyzedCases - prof.FailedCases; p > 0 {
		prof.PendingCases = p
	}
	if prof.TotalCases > 0 {
		prof.CoveragePercent = round1(float64(prof.AnalyzedCases) * 100 / float64(prof.TotalCases))
	}
	for _, cat := range domain.AnalysisCategories {
		n := counts[cat.Code]
		ax := domain.ProfileAxis{Code: cat.Code, Label: cat.Label, Count: n, IsGap: n == 0}
		if prof.AnalyzedCases > 0 {
			ax.Share = round1(float64(n) * 100 / float64(prof.AnalyzedCases))
		}
		if n > prof.ScaleMax {
			prof.ScaleMax = n
		}
		prof.Axes = append(prof.Axes, ax)
	}
	for _, ax := range prof.Axes {
		if ax.IsGap {
			prof.Gaps = append(prof.Gaps, ax)
		}
	}
	return prof, nil
}
