package main

import (
	"context"
	"time"

	appPkg "viralmind/internal/app"
)

// App is the Wails bridge root. UI DTOs and use-case methods are added as
// work packages progress; infrastructure stays in internal/app and internal/*.
type App struct {
	ctx     context.Context
	runtime *appPkg.Runtime
}

func NewApp(runtime *appPkg.Runtime) *App { return &App{runtime: runtime} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := a.runtime.Start(ctx); err != nil && a.runtime.Logger != nil {
		a.runtime.Logger.Warn("worker start failed", "error", err.Error())
	}
}

func (a *App) shutdown(ctx context.Context) {
	_ = ctx
	if a.runtime != nil {
		_ = a.runtime.CloseWithTimeout(5 * time.Second)
	}
}

// GetHealth is a safe infrastructure probe used by the shell at boot.
func (a *App) GetHealth() map[string]any {
	result := map[string]any{"status": "ready", "version": appPkg.Version, "schemaVersion": 0, "dataDir": ""}
	if a.runtime == nil {
		result["status"] = "unavailable"
		return result
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	schema, err := a.runtime.DB.SchemaVersion(ctx)
	if err != nil {
		result["status"] = "degraded"
		result["error"] = "database unavailable"
	}
	result["schemaVersion"] = schema
	result["dataDir"] = a.runtime.Paths.Root
	return result
}
