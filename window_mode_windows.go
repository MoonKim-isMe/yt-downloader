package main

import (
	"context"
	"fmt"
	"os"
	goruntime "runtime"
	"syscall"
	"unsafe"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	findWindowEx = user32.NewProc("FindWindowExW")
	getWindowProcess = user32.NewProc("GetWindowThreadProcessId")
	getWindowRect = user32.NewProc("GetWindowRect")
	getClientRect = user32.NewProc("GetClientRect")
	getDPIForWindow = user32.NewProc("GetDpiForWindow")
	setThreadDPIContext = user32.NewProc("SetThreadDpiAwarenessContext")
	monitorFromRect = user32.NewProc("MonitorFromRect")
	getMonitorInfo = user32.NewProc("GetMonitorInfoW")
	setWindowPos = user32.NewProc("SetWindowPos")
	isZoomed = user32.NewProc("IsZoomed")
	showWindow = user32.NewProc("ShowWindow")
)

type winRect struct { left, top, right, bottom int32 }
type winMonitorInfo struct {
	size uint32
	monitor, work winRect
	flags uint32
}

func (r winRect) bounds() windowBounds {
	return windowBounds{int(r.left), int(r.top), int(r.right-r.left), int(r.bottom-r.top)}
}

func (b windowBounds) rect() winRect {
	return winRect{int32(b.x), int32(b.y), int32(b.x+b.width), int32(b.y+b.height)}
}

// Find only the main top-level window belonging to this process, not another
// running copy of the app with the same title.
func mainWindowHandle() (uintptr, error) {
	title, err := syscall.UTF16PtrFromString(appWindowTitle)
	if err != nil {
		return 0, err
	}
	var after uintptr
	for {
		hwnd, _, _ := findWindowEx.Call(0, after, 0, uintptr(unsafe.Pointer(title)))
		if hwnd == 0 {
			return 0, fmt.Errorf("앱의 Windows 창을 찾을 수 없습니다")
		}
		var pid uint32
		getWindowProcess.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == uint32(os.Getpid()) {
			return hwnd, nil
		}
		after = hwnd
	}
}

func readNativeBounds(hwnd uintptr) (windowBounds, error) {
	var rect winRect
	ok, _, err := getWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect)))
	if ok == 0 {
		return windowBounds{}, fmt.Errorf("창 위치 확인 실패: %w", err)
	}
	bounds := rect.bounds()
	if bounds.width <= 0 || bounds.height <= 0 {
		return windowBounds{}, fmt.Errorf("창 크기가 올바르지 않습니다")
	}
	return bounds, nil
}

func nearestWorkArea(bounds windowBounds) (windowBounds, error) {
	rect := bounds.rect()
	// MONITOR_DEFAULTTONEAREST: also recovers windows after a monitor disconnects.
	monitor, _, _ := monitorFromRect.Call(uintptr(unsafe.Pointer(&rect)), 2)
	if monitor == 0 {
		return windowBounds{}, fmt.Errorf("사용 가능한 모니터를 찾을 수 없습니다")
	}
	info := winMonitorInfo{size: uint32(unsafe.Sizeof(winMonitorInfo{}))}
	ok, _, err := getMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return windowBounds{}, fmt.Errorf("모니터 작업 영역 확인 실패: %w", err)
	}
	area := info.work.bounds()
	if area.width <= 0 || area.height <= 0 {
		return windowBounds{}, fmt.Errorf("모니터 작업 영역이 올바르지 않습니다")
	}
	return area, nil
}

func moveNativeWindow(hwnd uintptr, bounds windowBounds, positionOnly bool) error {
	// SWP_NOZORDER | SWP_NOACTIVATE keeps always-on-top unchanged.
	flags := uintptr(0x0004 | 0x0010)
	if positionOnly {
		flags |= 0x0001 // SWP_NOSIZE
	}
	ok, _, err := setWindowPos.Call(hwnd, 0, uintptr(bounds.x), uintptr(bounds.y),
		uintptr(bounds.width), uintptr(bounds.height), flags)
	if ok == 0 {
		return fmt.Errorf("창 크기 또는 위치 변경 실패: %w", err)
	}
	return nil
}

func placeNativeWindow(hwnd uintptr, requested, area windowBounds) error {
	target := fitWindowBounds(requested, area)
	if err := moveNativeWindow(hwnd, target, false); err != nil {
		return err
	}
	// Minimum size restrictions or WM_DPICHANGED can alter the actual size.
	actual, err := readNativeBounds(hwnd)
	if err != nil {
		return err
	}
	safe := fitWindowPosition(actual, area)
	if safe.x != actual.x || safe.y != actual.y {
		return moveNativeWindow(hwnd, safe, true)
	}
	return nil
}

func nativeMaximised(hwnd uintptr) bool {
	value, _, _ := isZoomed.Call(hwnd)
	return value != 0
}

func restoreNativeWindow(hwnd uintptr) error {
	if nativeMaximised(hwnd) {
		showWindow.Call(hwnd, 9) // SW_RESTORE
		if nativeMaximised(hwnd) {
			return fmt.Errorf("최대화된 창을 복원하지 못했습니다")
		}
	}
	return nil
}

func restoreNormalWindow(ctx context.Context, hwnd uintptr, previous *normalWindowState) error {
	area, err := nearestWorkArea(previous.bounds)
	if err != nil {
		return err
	}
	if err := restoreNativeWindow(hwnd); err != nil {
		return err
	}
	wailsruntime.WindowSetMinSize(ctx, normalMinWidth, normalMinHeight)
	if err := placeNativeWindow(hwnd, previous.bounds, area); err != nil {
		return err
	}
	if previous.maximised {
		showWindow.Call(hwnd, 3) // SW_MAXIMIZE
	}
	return nil
}

func changeWindowMode(ctx context.Context, enabled bool, sidebarWidth int, previous *normalWindowState) (*normalWindowState, error) {
	// GetWindowRect and monitor work areas must use the same absolute physical
	// desktop coordinate space, even on monitors with different DPI settings.
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()
	if err := setThreadDPIContext.Find(); err != nil {
		return nil, fmt.Errorf("Windows DPI 좌표 초기화 실패: %w", err)
	}
	oldDPI, _, err := setThreadDPIContext.Call(^uintptr(3)) // PER_MONITOR_AWARE_V2 (-4)
	if oldDPI == 0 {
		oldDPI, _, err = setThreadDPIContext.Call(^uintptr(2)) // PER_MONITOR_AWARE (-3)
		if oldDPI == 0 {
			return nil, fmt.Errorf("Windows DPI 좌표 설정 실패: %w", err)
		}
	}
	defer setThreadDPIContext.Call(oldDPI)

	hwnd, err := mainWindowHandle()
	if err != nil {
		return nil, err
	}
	if !enabled {
		if err := restoreNormalWindow(ctx, hwnd, previous); err != nil {
			return nil, err
		}
		return nil, nil
	}

	visible, err := readNativeBounds(hwnd)
	if err != nil {
		return nil, err
	}
	area, err := nearestWorkArea(visible)
	if err != nil {
		return nil, err
	}
	if err := getDPIForWindow.Find(); err != nil {
		return nil, fmt.Errorf("창 DPI 조회 실패: %w", err)
	}
	dpi, _, err := getDPIForWindow.Call(hwnd)
	if dpi == 0 {
		return nil, fmt.Errorf("창 DPI 조회 실패: %w", err)
	}

	maximised := nativeMaximised(hwnd)
	if err := restoreNativeWindow(hwnd); err != nil {
		return nil, err
	}
	normal, err := readNativeBounds(hwnd)
	if err != nil {
		if maximised { showWindow.Call(hwnd, 3) }
		return nil, err
	}
	saved := &normalWindowState{bounds: normal, maximised: maximised}

	// Convert CSS client width to physical pixels and account for the native
	// non-client frame, which is not included in getBoundingClientRect().
	var client winRect
	ok, _, callErr := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	if ok == 0 {
		if maximised { showWindow.Call(hwnd, 3) }
		return nil, fmt.Errorf("창 내부 크기 확인 실패: %w", callErr)
	}
	normalDPI, _, _ := getDPIForWindow.Call(hwnd)
	if normalDPI == 0 { normalDPI = dpi }
	frameWidth := max(0, normal.width-client.bounds().width)
	frameWidth = (frameWidth*int(dpi)+int(normalDPI)/2)/int(normalDPI)
	outerWidth := scaleWindowPixels(miniClientWidth(sidebarWidth), int(dpi)) + frameWidth
	target := windowBounds{visible.x+visible.width-outerWidth, visible.y, outerWidth, normal.height}

	wailsruntime.WindowSetMinSize(ctx, miniMinWidth, normalMinHeight)
	if err := placeNativeWindow(hwnd, target, area); err != nil {
		// A failed transition must not leave the UI in normal mode with mini bounds.
		if restoreErr := restoreNormalWindow(ctx, hwnd, saved); restoreErr != nil {
			return nil, fmt.Errorf("%v; 원래 창 복원 실패: %w", err, restoreErr)
		}
		return nil, err
	}
	return saved, nil
}
