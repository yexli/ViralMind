package main

import (
	"viralmind/internal/domain"
)

func (a *App) CaseList(filter domain.CaseFilter) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	items, err := a.runtime.Cases.List(ctx, filter)
	if err != nil {
		return a.apiFail("CaseList", err)
	}
	return apiOK(items)
}

func (a *App) CaseGet(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	d, err := a.runtime.Cases.Get(ctx, id)
	if err != nil {
		return a.apiFail("CaseGet", err)
	}
	return apiOK(d)
}

func (a *App) CaseGetRevision(id string, revision int) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	d, err := a.runtime.Cases.GetRevision(ctx, id, revision)
	if err != nil {
		return a.apiFail("CaseGetRevision", err)
	}
	return apiOK(d)
}

func (a *App) CaseSave(input domain.CaseSaveInput) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	d, err := a.runtime.Cases.Save(ctx, input)
	if err != nil {
		return a.apiFail("CaseSave", err)
	}
	return apiOK(d)
}

func (a *App) CaseDelete(id string, confirmed bool) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Cases.Delete(ctx, id, confirmed); err != nil {
		return a.apiFail("CaseDelete", err)
	}
	return apiOK(nil)
}

func (a *App) CaseRestore(id string, revision int) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	d, err := a.runtime.Cases.Restore(ctx, id, revision)
	if err != nil {
		return a.apiFail("CaseRestore", err)
	}
	return apiOK(d)
}

func (a *App) BatchPreview(req domain.BatchPreviewRequest) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	p, err := a.runtime.Cases.PreviewBatch(ctx, req)
	if err != nil {
		return a.apiFail("BatchPreview", err)
	}
	return apiOK(p)
}

func (a *App) BatchCommit(req domain.BatchCommitRequest) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	r, err := a.runtime.Cases.BatchCommit(ctx, req)
	if err != nil {
		return a.apiFail("BatchCommit", err)
	}
	return apiOK(r)
}

func (a *App) BatchStatus(batchID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	r, err := a.runtime.Cases.BatchStatus(ctx, batchID)
	if err != nil {
		return a.apiFail("BatchStatus", err)
	}
	return apiOK(r)
}

func (a *App) BatchRetry(batchID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	r, err := a.runtime.Cases.BatchRetry(ctx, batchID)
	if err != nil {
		return a.apiFail("BatchRetry", err)
	}
	return apiOK(r)
}
