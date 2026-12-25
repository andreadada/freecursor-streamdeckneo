//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

const (
	wmDesktop = 0x8002
	eventForeground = 0x0003
	eventLocationChange = 0x800b
)

var (
	setWinEvent = user32.NewProc("SetWinEventHook")
	unhookWinEvent = user32.NewProc("UnhookWinEvent")
	getClientRect = user32.NewProc("GetClientRect")
	clientToScreen = user32.NewProc("ClientToScreen")
	queryNotificationState = syscall.NewLazyDLL("shell32.dll").NewProc("SHQueryUserNotificationState")
)

type point struct { X, Y int32 }

func clientScreenRect(h uintptr) (rect, bool) {
	var r rect
	ok, _, _ := getClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
	if ok == 0 { return rect{}, false }
	tl, br := point{r.Left,r.Top}, point{r.Right,r.Bottom}
	ok, _, _ = clientToScreen.Call(h,uintptr(unsafe.Pointer(&tl)))
	if ok == 0 { return rect{}, false }
	ok, _, _ = clientToScreen.Call(h,uintptr(unsafe.Pointer(&br)))
	if ok == 0 { return rect{}, false }
	return rect{tl.X,tl.Y,br.X,br.Y}, true
}

func windowCoversMonitor(h, monitorHandle uintptr) bool {
	if h == 0 || monitorHandle == 0 { return false }
	visible, _, _ := isVisible.Call(h)
	minimized, _, _ := isIconic.Call(h)
	if visible == 0 || minimized != 0 { return false }
	m := monitor{Size:uint32(unsafe.Sizeof(monitor{}))}
	ok, _, _ := monitorInfo.Call(monitorHandle,uintptr(unsafe.Pointer(&m)))
	if ok == 0 { return false }
	r, valid := clientScreenRect(h)
	return valid && coversDisplay(r, m.Monitor)
}

func (d nativeDesktop) status() desktopStatus {
	var s desktopStatus
	h := d.foreground()
	if h != 0 {
		m, _, _ := monitorWindow.Call(h,0)
		s.fullscreen = windowCoversMonitor(h,m)
		var notificationState uint32
		result, _, _ := queryNotificationState.Call(uintptr(unsafe.Pointer(&notificationState)))
		// The shell can report exclusive D3D fullscreen, but not every renderer.
		s.exclusiveHint = int32(result) == 0 && notificationState == 3
		s.fullscreen = s.fullscreen || s.exclusiveHint
	}
	_, full, err := d.bounds()
	if err == nil {
		current, err := d.clipRect()
		s.confined = err == nil && current != full
	}
	return s
}

// Out-of-context desktop notifications, not a keyboard or mouse hook.
// Windows invokes this callback on the registering message-loop thread.
type desktopWatch struct {
	thread, foregroundHook, locationHook, target uintptr
	queued bool
}

var activeDesktopWatch *desktopWatch
var desktopCallback = syscall.NewCallback(func(hook, event, hwnd, objectID, childID, eventThread, eventTime uintptr) uintptr {
	w := activeDesktopWatch
	if w == nil || hwnd == 0 { return 0 }
	if event == eventLocationChange && (hwnd != w.target || objectID != 0 || childID != 0) { return 0 }
	if !w.queued {
		ok, _, _ := postMessage.Call(w.thread,wmDesktop,0,0)
		w.queued = ok != 0
	}
	return 0
})

func (w *desktopWatch) start(thread uintptr) error {
	w.thread = thread
	activeDesktopWatch = w
	h, _, e := setWinEvent.Call(eventForeground,eventForeground,0,desktopCallback,0,0,0)
	w.foregroundHook = h
	if h == 0 { return fmt.Errorf("desktop foreground notifications: %v", e) }
	return w.rebind()
}

func (w *desktopWatch) rebind() error {
	h := (nativeDesktop{}).foreground()
	if h == w.target { return nil }
	if w.locationHook != 0 {
		unhookWinEvent.Call(w.locationHook)
		w.locationHook = 0
	}
	w.target = h
	if h == 0 { return nil }
	thread, _, _ := windowPID.Call(h,0)
	if thread == 0 { return nil }
	// Subscribe only to the current foreground window's thread.
	hook, _, e := setWinEvent.Call(eventLocationChange,eventLocationChange,0,desktopCallback,0,thread,0)
	w.locationHook = hook
	if hook == 0 { return fmt.Errorf("desktop location notifications: %v",e) }
	return nil
}

func (w *desktopWatch) close() {
	activeDesktopWatch = nil
	if w.locationHook != 0 { unhookWinEvent.Call(w.locationHook) }
	if w.foregroundHook != 0 { unhookWinEvent.Call(w.foregroundHook) }
}
