package main

import (
	"viralmind/internal/domain"
)

func (a *App) StudioSessions() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.ListSessions(ctx)
	if err != nil {
		return a.apiFail("StudioSessions", err)
	}
	return apiOK(v)
}

func (a *App) StudioStartSession(productID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.CreateSession(ctx, productID)
	if err != nil {
		return a.apiFail("StudioStartSession", err)
	}
	return apiOK(v)
}

func (a *App) StudioSession(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.GetSession(ctx, id)
	if err != nil {
		return a.apiFail("StudioSession", err)
	}
	return apiOK(v)
}

func (a *App) StudioRenameSession(id, title string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Studio.RenameSession(ctx, id, title); err != nil {
		return a.apiFail("StudioRenameSession", err)
	}
	return apiOK(nil)
}

func (a *App) StudioChatStart(req domain.ChatRequest) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.StartChat(ctx, req)
	if err != nil {
		return a.apiFail("StudioChatStart", err)
	}
	return apiOK(v)
}

func (a *App) StudioChatCancel(turnID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Studio.CancelTurn(ctx, turnID); err != nil {
		return a.apiFail("StudioChatCancel", err)
	}
	return apiOK(nil)
}

func (a *App) StudioChatRetry(turnID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.RetryTurn(ctx, turnID)
	if err != nil {
		return a.apiFail("StudioChatRetry", err)
	}
	return apiOK(v)
}

func (a *App) StudioTurn(turnID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.GetTurn(ctx, turnID)
	if err != nil {
		return a.apiFail("StudioTurn", err)
	}
	return apiOK(v)
}

func (a *App) StudioCreativeVersions(filter domain.CreativeListFilter) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.ListCreativeVersions(ctx, filter)
	if err != nil {
		return a.apiFail("StudioCreativeVersions", err)
	}
	return apiOK(v)
}

func (a *App) StudioCreativeVersion(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.GetVersion(ctx, id)
	if err != nil {
		return a.apiFail("StudioCreativeVersion", err)
	}
	return apiOK(v)
}

func (a *App) StudioCreativeSetSaved(id string, saved bool) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Studio.SetVersionSaved(ctx, id, saved)
	if err != nil {
		return a.apiFail("StudioCreativeSetSaved", err)
	}
	return apiOK(v)
}
