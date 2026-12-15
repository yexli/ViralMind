package main

import (
	"context"
)

// App is the Wails bridge. Business logic is added through the application layer.
type App struct {
	ctx context.Context
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) shutdown(ctx context.Context) {
	_ = ctx
}

func (a *App) GetHealth() map[string]any {
	return map[string]any{"status": "ready", "version": "1.3.1", "service": "ViralMind AI"}
}
