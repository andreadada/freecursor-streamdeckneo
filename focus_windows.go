//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	getForeground = user32.NewProc("GetForegroundWindow")
	setForeground = user32.NewProc("SetForegroundWindow")
	getWindowRect = user32.NewProc("GetWindowRect")
	getTopWindow = user32.NewProc("GetTopWindow")
	getWindow = user32.NewProc("GetWindow")
	getWindowLong = user32.NewProc("GetWindowLongPtrW")
	monitorWindow = user32.NewProc("MonitorFromWindow")
	isIconic = user32.NewProc("IsIconic")
)

func (nativeDesktop) foreground() uintptr {
	h, _, _ := getForeground.Call()
	return h
}

func windowRect(h uintptr) (rect, bool) {
	var r rect
	ok, _, _ := getWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r, ok != 0
}

func (d nativeDesktop) fullscreenPrimary(h uintptr) bool {
	primary, full, err := d.bounds()
	if err != nil || primary == full {
		return false
	}
	r, ok := windowRect(h)
	if !ok {
		return false
	}
	// DPI-aware bounds; a fullscreen surface covers its monitor.
	// This is a geometric test, not a detection of a particular game.
	return r.Left <= primary.Left && r.Top <= primary.Top &&
		r.Right >= primary.Right && r.Bottom >= primary.Bottom
}

func (d nativeDesktop) handoffToSecondary(origin uintptr) error {
	if d.foreground() != origin {
		return fmt.Errorf("foreground window changed")
	}
	primary, _, _ := monitorPoint.Call(0, 1)
	originPID := pid(origin)
	shell, _, _ := getShell.Call()
	shellPID := pid(shell)
	if primary == 0 || originPID == 0 {
		return fmt.Errorf("could not identify foreground monitor or window")
	}

	// Select the highest visible, regular app window on another monitor.
	// Do not open applications, restore minimized windows, or focus shell UI.
	h, _, _ := getTopWindow.Call(0)
	for n := 0; h != 0 && n < 512; n++ {
		next, _, _ := getWindow.Call(h, 2) // GW_HWNDNEXT
		if h != origin {
			visible, _, _ := isVisible.Call(h)
			minimized, _, _ := isIconic.Call(h)
			owner, _, _ := getWindow.Call(h, 4) // GW_OWNER
			exStyle, _, _ := getWindowLong.Call(h, ^uintptr(19)) // GWL_EXSTYLE (-20)
			m, _, _ := monitorWindow.Call(h, 0)
			windowProcess := pid(h)
			r, valid := windowRect(h)
			if visible != 0 && minimized == 0 && owner == 0 &&
				exStyle & (0x80 | 0x08000000) == 0 && // TOOLWINDOW, NOACTIVATE
				m != 0 && m != primary && windowProcess != 0 &&
				windowProcess != originPID && windowProcess != shellPID &&
				valid && r.Right > r.Left && r.Bottom > r.Top {
				if windowIsCloaked(h) {
					h = next
					continue
				}
				if d.foreground() != origin {
					return fmt.Errorf("foreground window changed")
				}
				ok, _, _ := setForeground.Call(h)
				if ok == 0 {
					return fmt.Errorf("Windows declined focus change; use Alt+Tab or borderless mode")
				}
				return nil
			}
		}
		if h == next {
			break
		}
		h = next
	}
	return fmt.Errorf("no visible application on another monitor")
}

var dwmGetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")

func windowIsCloaked(h uintptr) bool {
	var cloaked uint32
	result, _, _ := dwmGetWindowAttribute.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked))
	return int32(result) == 0 && cloaked != 0
}
