package main

import (
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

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
	next, err := changeWindowMode(ctx, enabled, sidebarWidth, a.miniWindow)
	if err != nil {
		return err
	}
	a.miniWindow = next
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
