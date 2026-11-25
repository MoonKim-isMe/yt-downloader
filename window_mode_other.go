//go:build !windows

package main

import (
	"context"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Windows is the supported desktop target. Retain the Wails-only fallback
// for development on other operating systems.
func changeWindowMode(ctx context.Context, enabled bool, sidebarWidth int, previous *normalWindowState) (*normalWindowState, error) {
	if enabled {
		visibleWidth, _ := runtime.WindowGetSize(ctx)
		visibleX, visibleY := runtime.WindowGetPosition(ctx)
		maximised := runtime.WindowIsMaximised(ctx)
		if maximised {
			runtime.WindowUnmaximise(ctx)
		}
		width, height := runtime.WindowGetSize(ctx)
		x, y := runtime.WindowGetPosition(ctx)
		saved := &normalWindowState{bounds: windowBounds{x, y, width, height}, maximised: maximised}
		miniWidth := miniClientWidth(sidebarWidth)
		runtime.WindowSetMinSize(ctx, miniMinWidth, normalMinHeight)
		runtime.WindowSetSize(ctx, miniWidth, height)
		runtime.WindowSetPosition(ctx, visibleX+max(0, visibleWidth-miniWidth), visibleY)
		return saved, nil
	}
	if runtime.WindowIsMaximised(ctx) {
		runtime.WindowUnmaximise(ctx)
	}
	runtime.WindowSetMinSize(ctx, normalMinWidth, normalMinHeight)
	runtime.WindowSetSize(ctx, previous.bounds.width, previous.bounds.height)
	runtime.WindowCenter(ctx)
	if previous.maximised {
		runtime.WindowMaximise(ctx)
	}
	return nil, nil
}
