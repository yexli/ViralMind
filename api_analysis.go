package main

import (
	"viralmind/internal/domain"
)

func (a *App) CaseAnalysisGet(caseID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Analysis.GetCurrent(ctx, caseID)
	if err != nil {
		return a.apiFail("CaseAnalysisGet", err)
	}
	return apiOK(v)
}

func (a *App) CaseAnalyzeStart(caseID string, force bool) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	jobID, err := a.runtime.Analysis.Enqueue(ctx, caseID, force)
	if err != nil {
		return a.apiFail("CaseAnalyzeStart", err)
	}
	return apiOK(map[string]any{"jobId": jobID, "caseId": caseID})
}

func (a *App) AnalysisCategories() APIResult { return apiOK(domain.AnalysisCategories) }
