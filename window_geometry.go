package main

const (
	normalMinWidth      = 1100
	normalMinHeight     = 700
	miniMinWidth        = 340
	miniInitialMinWidth = 340
	miniInitialMaxWidth = 440
	miniExtraWidth      = 8
	appWindowTitle      = "YouTube Player & Downloader"
)

type windowBounds struct{ x, y, width, height int }
type normalWindowState struct {
	bounds    windowBounds
	maximised bool
	dpi       int
}

// The sidebar width is measured in CSS pixels. Add only 8px of UI clearance.
func miniClientWidth(sidebarWidth int) int {
	return min(miniInitialMaxWidth, max(miniInitialMinWidth, sidebarWidth)) + miniExtraWidth
}

func scaleWindowPixels(logical, dpi int) int {
	return (logical*dpi + 48) / 96
}

func rescaleWindowPixels(value, fromDPI, toDPI int) int {
	if fromDPI <= 0 {
		fromDPI = 96
	}
	return (value*toDPI + fromDPI/2) / fromDPI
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

func windowFits(w, area windowBounds) bool {
	return w.width > 0 && w.height > 0 && w.x >= area.x && w.y >= area.y &&
		w.x+w.width <= area.x+area.width && w.y+w.height <= area.y+area.height
}

// Restore size at the destination DPI; use only the current mini window as the
// position anchor. Saved absolute coordinates must never pick the destination.
func restoredWindowBounds(saved normalWindowState, current, area windowBounds, dpi int) windowBounds {
	width := rescaleWindowPixels(saved.bounds.width, saved.dpi, dpi)
	height := rescaleWindowPixels(saved.bounds.height, saved.dpi, dpi)
	return fitWindowBounds(windowBounds{current.x + current.width - width, current.y, width, height}, area)
}

// Limit the logical minimum size to the available physical client space, so a
// smaller/high-DPI monitor cannot force the outer window outside its work area.
func windowMinimumForArea(area windowBounds, dpi, frameWidth, frameHeight, width, height int) (int, int) {
	dpi = max(1, dpi)
	return min(width, max(1, (area.width-max(0, frameWidth))*96/dpi)),
		min(height, max(1, (area.height-max(0, frameHeight))*96/dpi))
}
