//go:build windows

package main

import (
	"context"
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

const wmSizing = 0x0214

var (
	user32WindowDLL              = windows.NewLazySystemDLL("user32.dll")
	procSetWindowLongPtrVModal   = user32WindowDLL.NewProc("SetWindowLongPtrW")
	procCallWindowProcVModal     = user32WindowDLL.NewProc("CallWindowProcW")
	procFindWindowVModal         = user32WindowDLL.NewProc("FindWindowW")
	procGetWindowThreadProcessID = user32WindowDLL.NewProc("GetWindowThreadProcessId")
	procRtlMoveMemory            = windows.NewLazySystemDLL("kernel32.dll").NewProc("RtlMoveMemory")

	overlayWndProc       = syscall.NewCallback(windowAspectWndProc)
	overlayHookMu        sync.Mutex
	overlayOriginalProc  uintptr
	overlayHookInstalled bool
)

type sizingRect struct{ Left, Top, Right, Bottom int32 }

// windowAspectWndProc is a tiny subclass that constrains only interactive
// resizing. All other messages go straight back to the Wails window procedure.
func windowAspectWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if msg == wmSizing && lparam != 0 && wparam >= wmszLeft && wparam <= wmszBottomRight {
		var r sizingRect
		_, _, _ = procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&r)), lparam, unsafe.Sizeof(r))
		l, t, rt, b := constrainWindowRectToFourThree(wparam, r.Left, r.Top, r.Right, r.Bottom)
		r.Left, r.Top, r.Right, r.Bottom = l, t, rt, b
		_, _, _ = procRtlMoveMemory.Call(lparam, uintptr(unsafe.Pointer(&r)), unsafe.Sizeof(r))
		return 1
	}
	result, _, _ := procCallWindowProcVModal.Call(overlayOriginalProc, hwnd, msg, wparam, lparam)
	return result
}

func mainWindowHandle() (uintptr, error) {
	className, _ := syscall.UTF16PtrFromString("wailsWindow")
	title, _ := syscall.UTF16PtrFromString("ViralMind AI")
	hwnd, _, _ := procFindWindowVModal.Call(uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		return 0, fmt.Errorf("ViralMind window not found yet")
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 || pid != uint32(syscall.Getpid()) {
		return 0, fmt.Errorf("window does not belong to this process")
	}
	return hwnd, nil
}

// installWindowAspectRatio installs the WM_SIZING subclass once, after Wails
// has created the main window. Failure is non-fatal but is returned for logs.
func installWindowAspectRatio() error {
	overlayHookMu.Lock()
	defer overlayHookMu.Unlock()
	if overlayHookInstalled {
		return nil
	}
	hwnd, err := mainWindowHandle()
	if err != nil {
		return err
	}
	old, _, callErr := procSetWindowLongPtrVModal.Call(hwnd, ^uintptr(3), overlayWndProc)
	if old == 0 {
		return fmt.Errorf("SetWindowLongPtrW failed: %v", callErr)
	}
	overlayOriginalProc = old
	overlayHookInstalled = true
	return nil
}

// fitInitialWindow chooses a 4:3 logical size that fits the current monitor.
// 1200x900 is the maximum default; smaller screens get a proportionally smaller window.
func fitInitialWindow(ctx context.Context) {
	screens, err := wailsruntime.ScreenGetAll(ctx)
	if err != nil || len(screens) == 0 {
		return
	}
	pick := screens[0]
	for _, s := range screens {
		if s.IsCurrent {
			pick = s
			break
		}
	}
	sw, sh := pick.Size.Width, pick.Size.Height
	if sw == 0 || sh == 0 {
		sw, sh = pick.Width, pick.Height
	}
	if sw <= 0 || sh <= 0 {
		return
	}
	w, h := windowSizeForScreen(sw, sh)
	wailsruntime.WindowSetSize(ctx, w, h)
	wailsruntime.WindowCenter(ctx)
}
