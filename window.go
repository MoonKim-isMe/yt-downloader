package main

import (
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	normalMinWidth = 1100
	normalMinHeight = 700
	miniMinWidth = 340
	miniMaxInitialWidth = 440
)

type normalWindowState struct {
	width, height int
	x, y int
	maximised bool
}

// SetMiniPlayer changes the native window without creating another WebView.
func (a *App) SetMiniPlayer(enabled bool, sidebarWidth int) error {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()

	a.mu.RLock()
	ctx := a.ctx
	a.mu.RUnlock()
	if ctx == nil {
		return fmt.Errorf("앱 창이 준비되지 않았습니다")
	}
	if enabled == (a.miniWindow != nil) {
		return nil
	}
	if enabled {
		// Anchor to the visible right edge before unmaximising changes the bounds.
		visibleWidth, _ := runtime.WindowGetSize(ctx)
		visibleX, visibleY := runtime.WindowGetPosition(ctx)
		maximised := runtime.WindowIsMaximised(ctx)
		if maximised {
			runtime.WindowUnmaximise(ctx)
		}
		width, height := runtime.WindowGetSize(ctx)
		x, y := runtime.WindowGetPosition(ctx)
		a.miniWindow = &normalWindowState{width: width, height: height, x: x, y: y, maximised: maximised}
		sidebarWidth = max(miniMinWidth, min(miniMaxInitialWidth, sidebarWidth))
		runtime.WindowSetMinSize(ctx, miniMinWidth, normalMinHeight)
		runtime.WindowSetSize(ctx, sidebarWidth, height)
		// The sidebar occupies the rightmost part of the original window.
		// Keep its right edge and top aligned instead of leaving the mini
		// player at the old navigation column's position.
		runtime.WindowSetPosition(ctx, visibleX+max(0, visibleWidth-sidebarWidth), visibleY)
		return nil
	}

	previous := a.miniWindow
	if runtime.WindowIsMaximised(ctx) {
		runtime.WindowUnmaximise(ctx)
	}
	runtime.WindowSetMinSize(ctx, normalMinWidth, normalMinHeight)
	runtime.WindowSetSize(ctx, previous.width, previous.height)
	runtime.WindowSetPosition(ctx, previous.x, previous.y)
	if previous.maximised {
		runtime.WindowMaximise(ctx)
	}
	a.miniWindow = nil
	return nil
}

// SetAlwaysOnTop is independent of the mini-player layout.
func (a *App) SetAlwaysOnTop(enabled bool) error {
	a.windowMu.Lock()
	defer a.windowMu.Unlock()
	a.mu.RLock()
	ctx := a.ctx
	a.mu.RUnlock()
	if ctx == nil {
		return fmt.Errorf("앱 창이 준비되지 않았습니다")
	}
	runtime.WindowSetAlwaysOnTop(ctx, enabled)
	return nil
}
