package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "사용자 캐시 경로 확인 실패:", err)
		os.Exit(1)
	}
	if err := wails.Run(&options.App{
		Title:            "YouTube Player & Downloader",
		Width:            1440,
		Height:           900,
		MinWidth:         normalMinWidth,
		MinHeight:        normalMinHeight,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 17, G: 24, B: 39, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			WebviewUserDataPath: filepath.Join(cacheDir, "YouTube Player & Downloader", "webview2"),
		},
	}); err != nil {
		fmt.Fprintln(os.Stderr, "Wails 실행 실패:", err)
		os.Exit(1)
	}
}
