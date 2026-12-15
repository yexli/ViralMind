package main

import "viralmind/internal/domain"

func (a *App) WikiList(filter domain.WikiFilter) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Wiki.ListWiki(ctx, filter)
	if err != nil {
		return a.apiFail("WikiList", err)
	}
	return apiOK(v)
}

func (a *App) WikiGet(id string, revision int) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Wiki.GetWiki(ctx, id, revision)
	if err != nil {
		return a.apiFail("WikiGet", err)
	}
	return apiOK(v)
}

func (a *App) WikiRollback(id string, revision int) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Wiki.Rollback(ctx, id, revision)
	if err != nil {
		return a.apiFail("WikiRollback", err)
	}
	return apiOK(v)
}

func (a *App) WikiRepairStale() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	r, ar, err := a.runtime.Wiki.RepairStale(ctx)
	if err != nil {
		return a.apiFail("WikiRepairStale", err)
	}
	return apiOK(map[string]any{"repaired": r, "archived": ar})
}

func (a *App) WikiMergeNow(force bool) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	id, err := a.runtime.Wiki.EnqueueMerge(ctx, force)
	if err != nil {
		return a.apiFail("WikiMergeNow", err)
	}
	return apiOK(map[string]any{"jobId": id})
}

func (a *App) WikiCategories() APIResult { return apiOK(domain.ExperienceCategories) }
