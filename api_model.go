package main

import (
	"encoding/json"
	"strings"
	"time"

	"viralmind/internal/domain"
)

func (a *App) ModelList() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Models.List(ctx)
	if err != nil {
		return a.apiFail("ModelList", err)
	}
	return apiOK(v)
}
func (a *App) ModelTest(input domain.ModelProfileInput) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Models.Test(ctx, input)
	if err != nil {
		return a.apiFail("ModelTest", err)
	}
	return apiOK(v)
}
func (a *App) ModelSave(input domain.ModelProfileInput) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Models.Save(ctx, input)
	if err != nil {
		return a.apiFail("ModelSave", err)
	}
	return apiOK(v)
}
func (a *App) ModelVerify(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Models.Verify(ctx, id)
	if err != nil {
		return a.apiFail("ModelVerify", err)
	}
	return apiOK(v)
}
func (a *App) ModelDelete(id string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if err := a.runtime.Models.Delete(ctx, id); err != nil {
		return a.apiFail("ModelDelete", err)
	}
	return apiOK(nil)
}

// ModelAssign keeps embedding-role changes on the generation-switch path: a new
// index is built and verified before the embedding assignment is switched.
func (a *App) ModelAssign(role, profileID string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	if strings.ToLower(strings.TrimSpace(role)) == domain.RoleEmbedding {
		res, err := a.runtime.Vectors.SwitchToProfile(ctx, profileID)
		if err != nil {
			return a.apiFail("ModelAssign", err)
		}
		if res.Status == "building" && res.Generation.ID != "" {
			payload, _ := json.Marshal(map[string]any{"type": "embedding", "generationId": res.Generation.ID})
			jobID, _, err := a.runtime.Tasks.Enqueue(ctx, "rebuild", "embedding-rebuild:"+res.Generation.ID, string(payload), time.Time{})
			if err != nil {
				return a.apiFail("ModelAssign", err)
			}
			res.JobID = jobID
		}
		return apiOK(res)
	}
	if err := a.runtime.Models.Assign(ctx, role, profileID); err != nil {
		return a.apiFail("ModelAssign", err)
	}
	return apiOK(nil)
}

func (a *App) EmbeddingGenerations() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Vectors.ListGenerations(ctx)
	if err != nil {
		return a.apiFail("EmbeddingGenerations", err)
	}
	return apiOK(v)
}
func (a *App) ModelAssignments() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Models.Assignments(ctx)
	if err != nil {
		return a.apiFail("ModelAssignments", err)
	}
	return apiOK(v)
}
func (a *App) SettingsGet() APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Settings.Get(ctx)
	if err != nil {
		return a.apiFail("SettingsGet", err)
	}
	return apiOK(v)
}
func (a *App) SettingsSave(in domain.AppSettings) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	v, err := a.runtime.Settings.Save(ctx, in)
	if err != nil {
		return a.apiFail("SettingsSave", err)
	}
	return apiOK(v)
}
