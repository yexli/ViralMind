package main

import (
	"context"
	"embed"
	"errors"
	"os"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	appPkg "viralmind/internal/app"
	"viralmind/internal/platform"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	rt, err := appPkg.Open(context.Background(), appPkg.Options{
		DataDir:     os.Getenv("VIRALMIND_DATA_DIR"),
		AcquireLock: true,
	})
	if err != nil {
		if errors.Is(err, platform.ErrAlreadyRunning) {
			platform.ShowMessage("ViralMind AI", "ViralMind AI 已在运行。请切换到已打开的窗口。", false)
		} else {
			platform.ShowMessage("ViralMind AI 启动失败", "无法初始化本地数据目录：\n"+err.Error(), true)
		}
		os.Exit(1)
	}
	app := NewApp(rt)
	runErr := wails.Run(&options.App{
		Title:            "ViralMind AI",
		Width:            1200,
		Height:           900,
		MinWidth:         960,
		MinHeight:        720,
		Frameless:        true,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 247, G: 249, B: 253, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
	})
	_ = rt.CloseWithTimeout(5 * time.Second)
	if runErr != nil {
		platform.ShowMessage("ViralMind AI 运行失败", runErr.Error(), true)
		os.Exit(1)
	}
}
