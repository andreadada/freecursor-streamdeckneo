import argparse
import ctypes
from ctypes import wintypes as w
import json
import math
from pathlib import Path
import sys
import time

MODIFIERS = {"ALT": (1, 0x12), "CTRL": (2, 0x11),
             "SHIFT": (4, 0x10), "WIN": (8, 0x5B, 0x5C)}
ACTIONS = ("cursor_toggle", "cursor_hold", "taskbar_toggle", "taskbar_flash", "exit")


def parse_hotkey(value):
    if not isinstance(value, str):
        raise ValueError("Hotkeys must be strings")
    parts = [part.strip().upper() for part in value.split("+")]
    if len(parts) < 2 or len(set(parts)) != len(parts):
        raise ValueError(f"Use a modifier + key: {value}")
    flags = 0
    for part in parts[:-1]:
        if part not in MODIFIERS:
            raise ValueError(f"Unknown modifier: {part}")
        flags |= MODIFIERS[part][0]
    key = parts[-1]
    if len(key) == 1 and key in "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789":
        vk = ord(key)
    elif key in {f"F{i}" for i in range(1, 25)} and key != "F12":
        vk = 0x70 + int(key[1:]) - 1
    else:
        raise ValueError(f"Use A-Z, 0-9 or F1-F24 (except F12): {key}")
    return flags, vk


def load_config(path):
    data = json.loads(path.read_text(encoding="utf-8-sig"))
    if not isinstance(data, dict) or set(data) != set(ACTIONS) | {"flash_seconds"}:
        raise ValueError("Invalid config keys")
    hotkeys = {name: parse_hotkey(data[name]) for name in ACTIONS}
    if len(set(hotkeys.values())) != len(hotkeys):
        raise ValueError("Hotkeys must be distinct")
    seconds = data["flash_seconds"]
    if isinstance(seconds, bool) or not isinstance(seconds, (int, float)):
        raise ValueError("flash_seconds must be a number")
    if not math.isfinite(seconds) or not 0.1 <= seconds <= 30:
        raise ValueError("flash_seconds must be between 0.1 and 30")
    return hotkeys, seconds


class Controller:
    def __init__(self, desktop, flash_seconds, clock=time.monotonic):
        self.desktop = desktop
        self.flash_seconds = flash_seconds
        self.clock = clock
        self.base_locked = False
        self.held = False
        self.owned_clip = None
        self.hidden = set()
        self.flash_until = None
        self.next_display_check = 0

    def observe_cursor(self):
        if self.owned_clip is not None and self.desktop.clip_rect() != self.owned_clip:
            self.owned_clip = None
            self.base_locked = self.held = False

    def sync_cursor(self):
        if self.base_locked != self.held:
            if self.owned_clip is None:
                primary, desktop = self.desktop.bounds()
                if self.desktop.clip_rect() != desktop:
                    print("Cursor already confined by another application; skipping.", flush=True)
                    self.base_locked = self.held = False
                    return
                self.desktop.clip(primary)
                self.owned_clip = primary
                self.next_display_check = self.clock() + 1
        elif self.owned_clip is not None:
            self.release_cursor()

    def release_cursor(self):
        if self.owned_clip is not None:
            if self.desktop.clip_rect() == self.owned_clip:
                self.desktop.clip(None)
            self.owned_clip = None

    def cursor_toggle(self):
        self.observe_cursor()
        self.base_locked = not self.base_locked
        self.sync_cursor()

    def cursor_hold(self, pressed):
        self.observe_cursor()
        if self.held != pressed:
            self.held = pressed
            self.sync_cursor()

    def taskbar_toggle(self):
        self.hidden.intersection_update(self.desktop.taskbars())
        if self.hidden:
            self.restore_taskbars()
        else:
            self.flash_until = None
            for bar in self.desktop.taskbars():
                if self.desktop.visible(bar) and self.desktop.show(bar, False):
                    self.hidden.add(bar)

    def taskbar_flash(self):
        self.hidden.intersection_update(self.desktop.taskbars())
        if self.hidden:
            for bar in self.hidden:
                self.desktop.show(bar, True)
            self.flash_until = self.clock() + self.flash_seconds

    def restore_taskbars(self):
        self.flash_until = None
        for bar in tuple(self.hidden):
            if bar not in self.desktop.taskbars() or self.desktop.show(bar, True):
                self.hidden.remove(bar)

    def tick(self, hold_down):
        self.observe_cursor()
        if self.owned_clip is not None and self.clock() >= self.next_display_check:
            self.next_display_check = self.clock() + 1
            if self.desktop.bounds()[0] != self.owned_clip:
                self.release_cursor()
                self.base_locked = self.held = False
        if self.held and not hold_down:
            self.cursor_hold(False)
        if self.flash_until is not None and self.clock() >= self.flash_until:
            self.flash_until = None
            self.hidden.intersection_update(self.desktop.taskbars())
            for bar in self.hidden:
                self.desktop.show(bar, False)

    def close(self):
        try:
            self.release_cursor()
        finally:
            self.restore_taskbars()
            if self.hidden:
                print("Taskbar restore failed; run --recover if needed.", flush=True)


class MonitorInfo(ctypes.Structure):
    _fields_ = [("cbSize", w.DWORD), ("rcMonitor", w.RECT),
                ("rcWork", w.RECT), ("dwFlags", w.DWORD)]


class Message(ctypes.Structure):
    _fields_ = [("hwnd", w.HWND), ("message", w.UINT), ("wParam", w.WPARAM),
                ("lParam", w.LPARAM), ("time", w.DWORD), ("pt", w.POINT),
                ("lPrivate", w.DWORD)]


def rect_tuple(rect):
    return rect.left, rect.top, rect.right, rect.bottom


class Win32:
    def __init__(self):
        self.u = ctypes.WinDLL("user32", use_last_error=True)
        self.k = ctypes.WinDLL("kernel32", use_last_error=True)
        self.monitor_proc = ctypes.WINFUNCTYPE(w.BOOL, w.HANDLE, w.HDC,
                                                ctypes.POINTER(w.RECT), w.LPARAM)
        self.window_proc = ctypes.WINFUNCTYPE(w.BOOL, w.HWND, w.LPARAM)
        signatures = {
            "SetProcessDpiAwarenessContext": ([w.HANDLE], w.BOOL),
            "GetThreadDpiAwarenessContext": ([], w.HANDLE),
            "GetAwarenessFromDpiAwarenessContext": ([w.HANDLE], ctypes.c_int),
            "EnumDisplayMonitors": ([w.HDC, ctypes.POINTER(w.RECT), self.monitor_proc, w.LPARAM], w.BOOL),
            "GetMonitorInfoW": ([w.HANDLE, ctypes.POINTER(MonitorInfo)], w.BOOL),
            "ClipCursor": ([ctypes.POINTER(w.RECT)], w.BOOL),
            "GetClipCursor": ([ctypes.POINTER(w.RECT)], w.BOOL),
            "RegisterHotKey": ([w.HWND, ctypes.c_int, w.UINT, w.UINT], w.BOOL),
            "UnregisterHotKey": ([w.HWND, ctypes.c_int], w.BOOL),
            "GetAsyncKeyState": ([ctypes.c_int], ctypes.c_short),
            "PeekMessageW": ([ctypes.POINTER(Message), w.HWND, w.UINT, w.UINT, w.UINT], w.BOOL),
            "EnumWindows": ([self.window_proc, w.LPARAM], w.BOOL),
            "GetClassNameW": ([w.HWND, w.LPWSTR, ctypes.c_int], ctypes.c_int),
            "GetShellWindow": ([], w.HWND),
            "GetWindowThreadProcessId": ([w.HWND, ctypes.POINTER(w.DWORD)], w.DWORD),
            "IsWindowVisible": ([w.HWND], w.BOOL),
            "ShowWindowAsync": ([w.HWND, ctypes.c_int], w.BOOL),
        }
        for name, (args, result) in signatures.items():
            fn = getattr(self.u, name)
            fn.argtypes, fn.restype = args, result
        self.k.CreateMutexW.argtypes = [ctypes.c_void_p, w.BOOL, w.LPCWSTR]
        self.k.CreateMutexW.restype = w.HANDLE
        self.k.CloseHandle.argtypes, self.k.CloseHandle.restype = [w.HANDLE], w.BOOL
        if not self.u.SetProcessDpiAwarenessContext(w.HANDLE(-4)):
            if self.u.GetAwarenessFromDpiAwarenessContext(self.u.GetThreadDpiAwarenessContext()) != 2:
                raise ctypes.WinError(ctypes.get_last_error())

    def bounds(self):
        monitors = []

        @self.monitor_proc
        def collect(handle, hdc, rect, param):
            info = MonitorInfo()
            info.cbSize = ctypes.sizeof(info)
            if not self.u.GetMonitorInfoW(handle, ctypes.byref(info)):
                return False
            monitors.append((rect_tuple(info.rcMonitor), bool(info.dwFlags & 1)))
            return True

        if not self.u.EnumDisplayMonitors(None, None, collect, 0) or not monitors:
            raise ctypes.WinError(ctypes.get_last_error())
        primary = next(rect for rect, flag in monitors if flag)
        rects = [rect for rect, _ in monitors]
        desktop = (min(r[0] for r in rects), min(r[1] for r in rects),
                   max(r[2] for r in rects), max(r[3] for r in rects))
        return primary, desktop

    def clip_rect(self):
        rect = w.RECT()
        if not self.u.GetClipCursor(ctypes.byref(rect)):
            raise ctypes.WinError(ctypes.get_last_error())
        return rect_tuple(rect)

    def clip(self, bounds):
        rect = w.RECT(*bounds) if bounds is not None else None
        if not self.u.ClipCursor(ctypes.byref(rect) if rect is not None else None):
            raise ctypes.WinError(ctypes.get_last_error())

    def pid(self, hwnd):
        pid = w.DWORD()
        self.u.GetWindowThreadProcessId(hwnd, ctypes.byref(pid))
        return pid.value

    def taskbars(self):
        shell = self.u.GetShellWindow()
        if not shell:
            return set()
        pid = self.pid(shell)
        result = set()

        @self.window_proc
        def collect(hwnd, param):
            name = ctypes.create_unicode_buffer(256)
            if (pid and self.pid(hwnd) == pid
                    and self.u.GetClassNameW(hwnd, name, len(name))
                    and name.value in ("Shell_TrayWnd", "Shell_SecondaryTrayWnd")):
                result.add((hwnd, pid, name.value))
            return True

        if not self.u.EnumWindows(collect, 0):
            raise ctypes.WinError(ctypes.get_last_error())
        return result

    def visible(self, bar):
        return bool(self.u.IsWindowVisible(bar[0]))

    def show(self, bar, visible):
        if bar not in self.taskbars():
            return False
        return bool(self.u.ShowWindowAsync(bar[0], 8 if visible else 0))

    def held(self, hotkey):
        flags, key = hotkey
        down = lambda code: bool(self.u.GetAsyncKeyState(code) & 0x8000)
        return down(key) and all(any(down(code) for code in codes)
                                for flag, *codes in MODIFIERS.values() if flags & flag)

    def acquire_instance(self):
        ctypes.set_last_error(0)
        mutex = self.k.CreateMutexW(None, False, "Local\\FreeCursor.StreamDeckNeo")
        if not mutex:
            raise ctypes.WinError(ctypes.get_last_error())
        if ctypes.get_last_error() == 183:
            self.k.CloseHandle(mutex)
            raise RuntimeError("FreeCursor is already running")
        return mutex

    def recover(self):
        mutex = self.acquire_instance()
        try:
            try:
                self.clip(None)
            finally:
                results = [self.show(bar, True) for bar in self.taskbars()]
                if not all(results):
                    raise RuntimeError("Could not restore a taskbar")
        finally:
            self.k.CloseHandle(mutex)

    def run(self, hotkeys, seconds):
        mutex = self.acquire_instance()
        registered = []
        controller = Controller(self, seconds)
        try:
            msg = Message()
            self.u.PeekMessageW(ctypes.byref(msg), None, 0, 0, 0)
            for index, name in enumerate(ACTIONS, 1):
                flags, key = hotkeys[name]
                if not self.u.RegisterHotKey(None, index, flags | 0x4000, key):
                    raise RuntimeError(f"Cannot register {name}: {ctypes.WinError(ctypes.get_last_error())}")
                registered.append(index)
            print("FreeCursor ready. Use the exit hotkey or Ctrl+C to stop.", flush=True)
            while True:
                while self.u.PeekMessageW(ctypes.byref(msg), None, 0, 0, 1):
                    if msg.message != 0x0312 or msg.wParam not in registered:
                        continue
                    action = ACTIONS[msg.wParam - 1]
                    if action == "exit":
                        return
                    if action == "cursor_hold":
                        controller.cursor_hold(self.held(hotkeys[action]))
                    else:
                        getattr(controller, action)()
                controller.tick(self.held(hotkeys["cursor_hold"]))
                time.sleep(0.02)
        finally:
            try:
                controller.close()
            finally:
                for index in registered:
                    self.u.UnregisterHotKey(None, index)
                self.k.CloseHandle(mutex)


def main():
    parser = argparse.ArgumentParser(description="FreeCursor for Windows 11")
    parser.add_argument("--config", type=Path, default=Path(__file__).resolve().with_name("config.json"))
    parser.add_argument("--recover", action="store_true", help="Release cursor and show all Explorer taskbars")
    args = parser.parse_args()
    if sys.platform != "win32":
        parser.error("Windows only")
    try:
        desktop = Win32()
        if args.recover:
            desktop.recover()
        else:
            desktop.run(*load_config(args.config))
    except KeyboardInterrupt:
        return 0
    except (OSError, RuntimeError, ValueError) as error:
        print(f"FreeCursor: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
