# Testing

## Automated checks

From the repository root:

```powershell
go test ./...
node --test tests/settings-ui.test.cjs
```

The Go tests use a fake desktop so state transitions can be verified without changing the actual cursor or taskbar. They cover toggles, multiple holds, recovery after Windows releases clipping, external clipping, display changes, taskbar restoration, shortcut parsing and SVG generation.

The Node test runs the inspector script with a mocked DOM and WebSocket. It covers shortcut capture, automatic saving, stale acknowledgements and rejection.

GitHub Actions runs both suites on Windows, builds the native x64 executable and validates/packages the plugin with Elgato CLI. The latest 1.0.6 runtime build passed these checks. This is not a substitute for real hardware testing.

## Manual regression checklist

Test on a Windows machine with at least two displays and a physical Stream Deck. Record the Windows version, Stream Deck software version, plugin version and monitor layout. Mark each case only after observing the result.

| Case | Expected result |
| --- | --- |
| Fresh install | Both action types appear and respond on physical keys. |
| Stream Deck exit/reopen | Plugin reconnects; saved settings load; actions respond. |
| Full Windows restart | Plugin starts automatically with Stream Deck; both physical keys and hotkeys work. |
| Sleep and wake | Cursor restriction and taskbar state reset; actions remain usable. |
| Cursor toggle | Mouse remains within the primary monitor; second press frees movement. |
| Physical Hold | Lock is inverted while held; release restores the original intent. |
| Timed unlock | One press releases an active lock for the selected duration; no need to hold. |
| Repeated timed unlock | The deadline extends from the newest trigger. |
| Fullscreen indicator | Corner marks appear for a fullscreen-sized foreground client area, a diamond when Windows reports exclusive Direct3D fullscreen; a warning triangle indicates a remaining restriction after unlock. |
| Optional focus handoff | With a visible secondary-monitor app, a remaining fullscreen clip triggers one activation request. Normal unlock, manual focus change and cancellation do not. Refused activation is logged. |
| Modifier-only shortcut | A combination of modifiers triggers timed unlock if Raw Input is available. |
| Shortcut validation | Duplicate or unavailable hotkeys produce an error; prior settings remain usable where possible. |
| Automatic saving | Change a shortcut or duration, leave the inspector, reopen it and restart Stream Deck; accepted values persist. |
| Taskbar toggle and flash | Taskbars hidden by FreeCursor are restored or revealed for the selected duration. |
| Profile switch/disconnect | Any held action context removed from the device releases its hold. |
| Display layout change | Active lock adapts to changed primary monitor bounds. |
| Other clipping application | FreeCursor defers lock while a different clip is active. |
| Restore and clean exit | Cursor and taskbars return to an unrestricted state as applicable. |

Use Task Manager to observe CPU usage at idle and with an active lock. Record the hardware, state and measured interval rather than claiming a universal CPU usage figure.

## Packaging check

Follow the build commands in the README. Install the generated artifact on a test system and run the physical-key and full reboot cases before treating a build as verified. Record failures as issues with logs and reproduction steps.
