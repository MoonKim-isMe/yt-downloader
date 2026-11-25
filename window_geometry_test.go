package main

import "testing"

func TestMiniClientWidth(t *testing.T) {
	for _, tt := range []struct{ sidebar, want int }{{0, 348}, {340, 348}, {400, 408}, {440, 448}, {500, 448}} {
		if got := miniClientWidth(tt.sidebar); got != tt.want {
			t.Errorf("sidebar %d: got %d, want %d", tt.sidebar, got, tt.want)
		}
	}
	if got := scaleWindowPixels(408, 144); got != 612 {
		t.Errorf("150%% DPI: got %d", got)
	}
}

func TestFitWindowBounds(t *testing.T) {
	for _, tt := range []struct {
		name               string
		window, area, want windowBounds
	}{
		{"unchanged", windowBounds{100, 50, 1440, 900}, windowBounds{0, 0, 1920, 1040}, windowBounds{100, 50, 1440, 900}},
		{"right overflow", windowBounds{1600, 100, 1100, 700}, windowBounds{0, 0, 1920, 1040}, windowBounds{820, 100, 1100, 700}},
		{"negative secondary", windowBounds{-1920, -40, 500, 900}, windowBounds{-1920, 0, 1920, 1040}, windowBounds{-1920, 0, 500, 900}},
		{"disconnected monitor", windowBounds{2100, 100, 1440, 900}, windowBounds{0, 0, 1920, 1040}, windowBounds{480, 100, 1440, 900}},
		{"smaller screen", windowBounds{500, 200, 1440, 900}, windowBounds{0, 0, 1024, 720}, windowBounds{0, 0, 1024, 720}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := fitWindowBounds(tt.window, tt.area); got != tt.want || !windowFits(got, tt.area) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRestoreOnCurrentMonitor(t *testing.T) {
	saved := normalWindowState{bounds: windowBounds{100, 50, 1440, 900}, dpi: 96}
	for _, tt := range []struct {
		name                string
		current, area, want windowBounds
		dpi                 int
	}{
		{"same monitor", windowBounds{1132, 50, 408, 900}, windowBounds{0, 0, 1920, 1040}, windowBounds{100, 50, 1440, 900}, 96},
		{"right monitor", windowBounds{3000, 50, 408, 900}, windowBounds{1920, 0, 1920, 1040}, windowBounds{1968, 50, 1440, 900}, 96},
		{"left monitor", windowBounds{-600, 100, 408, 900}, windowBounds{-1920, 0, 1920, 1040}, windowBounds{-1632, 100, 1440, 900}, 96},
		{"higher DPI smaller monitor", windowBounds{2200, 10, 612, 850}, windowBounds{1920, 0, 1600, 900}, windowBounds{1920, 0, 1600, 900}, 144},
		{"upper monitor", windowBounds{100, -850, 408, 700}, windowBounds{0, -1080, 1920, 1040}, windowBounds{0, -940, 1440, 900}, 96},
		{"cross edge", windowBounds{1800, 900, 408, 700}, windowBounds{0, 0, 1920, 1040}, windowBounds{480, 140, 1440, 900}, 96},
		{"lower DPI", windowBounds{1300, 50, 340, 600}, windowBounds{0, 0, 1920, 1040}, windowBounds{200, 50, 1440, 900}, 96},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := restoredWindowBounds(saved, tt.current, tt.area, tt.dpi); got != tt.want || !windowFits(got, tt.area) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
	if got := rescaleWindowPixels(2160, 144, 96); got != 1440 {
		t.Fatalf("downscale got %d", got)
	}
}

func TestMinimumForSmallHighDPIMonitor(t *testing.T) {
	w, h := windowMinimumForArea(windowBounds{1920, 0, 1280, 720}, 144, 24, 60, 1100, 700)
	if w != 837 || h != 440 {
		t.Fatalf("got %d x %d", w, h)
	}
	if scaleWindowPixels(w, 144)+24 > 1280 || scaleWindowPixels(h, 144)+60 > 720 {
		t.Fatal("minimum exceeds work area")
	}
}
