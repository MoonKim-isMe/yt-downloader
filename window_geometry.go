package main

const (
	normalMinWidth = 1100
	normalMinHeight = 700
	miniMinWidth = 460
	miniInitialMinWidth = 500
	miniInitialMaxWidth = 560
	miniExtraWidth = 64
	appWindowTitle = "YouTube Player & Downloader"
)

type windowBounds struct { x, y, width, height int }
type normalWindowState struct {
	bounds windowBounds
	maximised bool
}

// The measured sidebar is a CSS width. Leave extra room for card padding,
// scrollbars, header actions and the resize frame.
func miniClientWidth(sidebarWidth int) int {
	return min(miniInitialMaxWidth, max(miniInitialMinWidth, sidebarWidth+miniExtraWidth))
}

func scaleWindowPixels(logical, dpi int) int {
	return (logical*dpi + 48)/96
}

// Fit the requested outer window to the monitor work area (not its full screen).
// Negative desktop coordinates are valid for secondary monitors.
func fitWindowBounds(w, area windowBounds) windowBounds {
	w.width = min(max(1, w.width), area.width)
	w.height = min(max(1, w.height), area.height)
	w.x = max(area.x, min(w.x, area.x+area.width-w.width))
	w.y = max(area.y, min(w.y, area.y+area.height-w.height))
	return w
}

// If the OS minimum size exceeds the work area, keep at least the top-left
// and title bar reachable rather than shifting the window off-screen.
func fitWindowPosition(w, area windowBounds) windowBounds {
	w.x = max(area.x, min(w.x, area.x+area.width-w.width))
	w.y = max(area.y, min(w.y, area.y+area.height-w.height))
	return w
}
