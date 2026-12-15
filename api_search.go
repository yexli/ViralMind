package main

import (
	"viralmind/internal/domain"
	"viralmind/internal/retrieval"
)

func (a *App) Search(req domain.SearchRequest) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	r, err := a.runtime.Search.Search(ctx, req)
	if err != nil {
		return a.apiFail("Search", err)
	}
	return apiOK(r)
}

func (a *App) SearchRebuild() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	n, err := retrieval.ReindexAllCases(ctx, a.runtime.DB)
	if err != nil {
		return a.apiFail("SearchRebuild", err)
	}
	return apiOK(n)
}
