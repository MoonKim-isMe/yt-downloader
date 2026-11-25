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
	monitorFromWindow = user32.NewProc("MonitorFromWindow")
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

// Snapshot the active monitor from the actual HWND before unmaximising or
// resizing. MonitorFromWindow selects the monitor with the greatest overlap.
func currentWorkArea(hwnd uintptr) (windowBounds, error) {
	monitor, _, _ := monitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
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

func nativeDPI(hwnd uintptr) (int, error) {
	if err := getDPIForWindow.Find(); err != nil {
		return 0, fmt.Errorf("창 DPI 조회 실패: %w", err)
	}
	dpi, _, err := getDPIForWindow.Call(hwnd)
	if dpi == 0 {
		return 0, fmt.Errorf("창 DPI 조회 실패: %w", err)
	}
	return int(dpi), nil
}

func nativeFrameSize(hwnd uintptr, outer windowBounds, fromDPI, targetDPI int) (int, int, error) {
	var client winRect
	ok, _, err := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	if ok == 0 {
		return 0, 0, fmt.Errorf("창 내부 크기 확인 실패: %w", err)
	}
	bounds := client.bounds()
	return rescaleWindowPixels(max(0, outer.width-bounds.width), fromDPI, targetDPI),
		rescaleWindowPixels(max(0, outer.height-bounds.height), fromDPI, targetDPI), nil
}

func moveNativeWindow(hwnd uintptr, bounds windowBounds) error {
	// SWP_NOZORDER | SWP_NOACTIVATE keeps always-on-top unchanged.
	flags := uintptr(0x0004 | 0x0010)
	ok, _, err := setWindowPos.Call(hwnd, 0, uintptr(bounds.x), uintptr(bounds.y),
		uintptr(bounds.width), uintptr(bounds.height), flags)
	if ok == 0 {
		return fmt.Errorf("창 크기 또는 위치 변경 실패: %w", err)
	}
	return nil
}

func placeNativeWindow(hwnd uintptr, requested, area windowBounds) error {
	target := fitWindowBounds(requested, area)
	for attempt := 0; attempt < 3; attempt++ {
		if err := moveNativeWindow(hwnd, target); err != nil {
			return err
		}
		// WM_DPICHANGED or minimum constraints may adjust the native bounds.
		// Reapply both size and position against the same destination monitor;
		// never choose another monitor using the newly adjusted coordinates.
		actual, err := readNativeBounds(hwnd)
		if err != nil {
			return err
		}
		if windowFits(actual, area) {
			return nil
		}
	}
	return fmt.Errorf("현재 모니터의 작업 영역 안에 창을 배치하지 못했습니다")
}

func applyNativeBounds(ctx context.Context, hwnd uintptr, target, area windowBounds, dpi, minWidth, minHeight int) error {
	outer, err := readNativeBounds(hwnd)
	if err != nil {
		return err
	}
	fromDPI, err := nativeDPI(hwnd)
	if err != nil {
		return err
	}
	frameWidth, frameHeight, err := nativeFrameSize(hwnd, outer, fromDPI, dpi)
	if err != nil {
		return err
	}
	w, h := windowMinimumForArea(area, dpi, frameWidth, frameHeight, minWidth, minHeight)
	wailsruntime.WindowSetMinSize(ctx, w, h)
	return placeNativeWindow(hwnd, target, area)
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

func restoreNormalWindow(ctx context.Context, hwnd uintptr, previous *normalWindowState, visible, area windowBounds, dpi int) error {
	wasMaximised := nativeMaximised(hwnd)
	if err := restoreNativeWindow(hwnd); err != nil {
		return err
	}
	target := restoredWindowBounds(*previous, visible, area, dpi)
	if err := applyNativeBounds(ctx, hwnd, target, area, dpi, normalMinWidth, normalMinHeight); err != nil {
		// Keep the mini UI usable on the same monitor when restoration fails.
		if rollbackErr := applyNativeBounds(ctx, hwnd, visible, area, dpi, miniMinWidth, normalMinHeight); rollbackErr != nil {
			return fmt.Errorf("%v; 미니 플레이어 복원 실패: %w", err, rollbackErr)
		}
		if wasMaximised {
			showWindow.Call(hwnd, 3)
		}
		return err
	}
	if previous.maximised {
		// Maximise only after the normal window is contained in the current
		// monitor, so Windows selects that monitor instead of the old one.
		showWindow.Call(hwnd, 3)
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
	// Both transitions capture the monitor before any operation that could
	// restore a maximised window to its old coordinates.
	visible, err := readNativeBounds(hwnd)
	if err != nil {
		return nil, err
	}
	area, err := currentWorkArea(hwnd)
	if err != nil {
		return nil, err
	}
	dpi, err := nativeDPI(hwnd)
	if err != nil {
		return nil, err
	}
	if !enabled {
		if err := restoreNormalWindow(ctx, hwnd, previous, visible, area, dpi); err != nil {
			return nil, err
		}
		return nil, nil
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
	normalDPI, err := nativeDPI(hwnd)
	if err != nil {
		if maximised { showWindow.Call(hwnd, 3) }
		return nil, err
	}
	saved := &normalWindowState{bounds: normal, maximised: maximised, dpi: normalDPI}
	frameWidth, _, err := nativeFrameSize(hwnd, normal, normalDPI, dpi)
	if err != nil {
		if maximised { showWindow.Call(hwnd, 3) }
		return nil, err
	}
	outerWidth := scaleWindowPixels(miniClientWidth(sidebarWidth), dpi) + frameWidth
	height := rescaleWindowPixels(normal.height, normalDPI, dpi)
	target := windowBounds{visible.x+visible.width-outerWidth, visible.y, outerWidth, height}

	if err := applyNativeBounds(ctx, hwnd, target, area, dpi, miniMinWidth, normalMinHeight); err != nil {
		// Roll back on the captured monitor, not the old pre-maximise monitor.
		rollback := restoredWindowBounds(*saved, visible, area, dpi)
		if restoreErr := applyNativeBounds(ctx, hwnd, rollback, area, dpi, normalMinWidth, normalMinHeight); restoreErr != nil {
			return nil, fmt.Errorf("%v; 원래 창 복원 실패: %w", err, restoreErr)
		}
		if maximised { showWindow.Call(hwnd, 3) }
		return nil, err
	}
	return saved, nil
}
