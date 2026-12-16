package main

import "viralmind/internal/tasks"

type taskView struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	State           string `json:"state"`
	Attempts        int    `json:"attempts"`
	MaxAttempts     int    `json:"maxAttempts"`
	NextRun         string `json:"nextRun"`
	LastError       string `json:"lastError,omitempty"`
	Paused          bool   `json:"paused"`
	PauseReason     string `json:"pauseReason,omitempty"`
	CancelRequested bool   `json:"cancelRequested"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

func taskViewFrom(j tasks.Job) taskView {
	return taskView{ID: j.ID, Kind: j.Kind, State: j.State, Attempts: j.Attempts, MaxAttempts: j.MaxAttempts, NextRun: j.NextRun, LastError: j.LastError, Paused: j.Paused, PauseReason: j.PauseReason, CancelRequested: j.CancelRequested, CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt}
}

func (a *App) TaskList(limit int) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	jobs, err := a.runtime.Tasks.List(ctx, limit)
	if err != nil {
		return a.apiFail("TaskList", err)
	}
	out := make([]taskView, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, taskViewFrom(j))
	}
	return apiOK(out)
}

func (a *App) TaskPause(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Worker.PauseJob(ctx, id); err != nil {
		return a.apiFail("TaskPause", err)
	}
	return apiOK(nil)
}
func (a *App) TaskResume(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Worker.ResumeJob(ctx, id); err != nil {
		return a.apiFail("TaskResume", err)
	}
	return apiOK(nil)
}
func (a *App) TaskCancel(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Worker.CancelJob(ctx, id); err != nil {
		return a.apiFail("TaskCancel", err)
	}
	return apiOK(nil)
}
func (a *App) TaskRetry(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Worker.RetryJob(ctx, id); err != nil {
		return a.apiFail("TaskRetry", err)
	}
	return apiOK(nil)
}
