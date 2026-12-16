package main

import (
	"context"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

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
	if a.runtime.Studio != nil {
		a.runtime.Studio.Emit = func(event string, payload any) {
			if ctx.Err() == nil {
				wailsruntime.EventsEmit(ctx, event, payload)
			}
		}
	}
	if err := a.runtime.Start(ctx); err != nil && a.runtime.Logger != nil {
		a.runtime.Logger.Warn("worker start failed", "error", err.Error())
	}
	// The window is frameless with a 4:3 layout. Fit the initial logical size
	// to the current monitor, then install the WM_SIZING subclass that keeps
	// the aspect ratio while the user drags an edge/corner.
	fitInitialWindow(ctx)
	if err := installWindowAspectRatio(); err != nil {
		if a.runtime.Logger != nil {
			a.runtime.Logger.Warn("window.aspect_hook_failed", "error", err.Error())
		}
	} else if a.runtime.Logger != nil {
		a.runtime.Logger.Info("window.aspect_hook_installed")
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
