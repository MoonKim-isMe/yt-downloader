package main

import "testing"

func TestMiniClientWidth(t *testing.T) {
	for _, tt := range []struct{ sidebar, want int }{{340,500},{440,504},{500,560}} {
		if got := miniClientWidth(tt.sidebar); got != tt.want { t.Errorf("sidebar %d: got %d, want %d", tt.sidebar, got, tt.want) }
	}
	if got := scaleWindowPixels(500,144); got != 750 { t.Errorf("150%% DPI: got %d",got) }
}

func TestFitWindowBounds(t *testing.T) {
	for _, tt := range []struct { name string; window, area, want windowBounds }{
		{"unchanged", windowBounds{100,50,1440,900}, windowBounds{0,0,1920,1040}, windowBounds{100,50,1440,900}},
		{"right overflow", windowBounds{1600,100,1100,700}, windowBounds{0,0,1920,1040}, windowBounds{820,100,1100,700}},
		{"negative secondary", windowBounds{-1920,-40,500,900}, windowBounds{-1920,0,1920,1040}, windowBounds{-1920,0,500,900}},
		{"disconnected monitor", windowBounds{2100,100,1440,900}, windowBounds{0,0,1920,1040}, windowBounds{480,100,1440,900}},
		{"smaller screen", windowBounds{500,200,1440,900}, windowBounds{0,0,1024,720}, windowBounds{0,0,1024,720}},
		{"right anchored mini", windowBounds{1036,50,504,900}, windowBounds{0,0,1920,1040}, windowBounds{1036,50,504,900}},
	} { t.Run(tt.name,func(t *testing.T){if got:=fitWindowBounds(tt.window,tt.area); got!=tt.want {t.Errorf("got %+v, want %+v",got,tt.want)}}) }
}

func TestFitWindowPositionOversized(t *testing.T) {
	got:=fitWindowPosition(windowBounds{1200,900,1400,900},windowBounds{0,0,1024,720})
	if got!=(windowBounds{0,0,1400,900}) {t.Fatalf("got %+v",got)}
}
