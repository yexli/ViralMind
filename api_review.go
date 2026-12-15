package main

import "viralmind/internal/domain"

func (a *App) ReviewPreview(scope domain.ReviewScopeRequest) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Reviews.PreviewReview(ctx, scope)
	if err != nil {
		return a.apiFail("ReviewPreview", err)
	}
	return apiOK(v)
}

func (a *App) ReviewStart(scope domain.ReviewScopeRequest) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Reviews.StartReview(ctx, scope)
	if err != nil {
		return a.apiFail("ReviewStart", err)
	}
	return apiOK(v)
}

func (a *App) ReviewList(limit int) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Reviews.ListReviews(ctx, limit)
	if err != nil {
		return a.apiFail("ReviewList", err)
	}
	return apiOK(v)
}

func (a *App) ReviewGet(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Reviews.GetReview(ctx, id)
	if err != nil {
		return a.apiFail("ReviewGet", err)
	}
	return apiOK(v)
}

func (a *App) ReviewPause(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Reviews.PauseReview(ctx, id); err != nil {
		return a.apiFail("ReviewPause", err)
	}
	return apiOK(nil)
}

func (a *App) ReviewResume(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Reviews.ResumeReview(ctx, id); err != nil {
		return a.apiFail("ReviewResume", err)
	}
	return apiOK(nil)
}

func (a *App) ReviewCancel(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Reviews.CancelReview(ctx, id); err != nil {
		return a.apiFail("ReviewCancel", err)
	}
	return apiOK(nil)
}

func (a *App) ReviewRetryFailed(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Reviews.RetryReviewFailed(ctx, id)
	if err != nil {
		return a.apiFail("ReviewRetryFailed", err)
	}
	return apiOK(v)
}
