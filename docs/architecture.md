# Architecture

FreeCursor is a Windows-only native Stream Deck plugin. It has no Go module dependencies outside the standard library. The property inspector runs in Stream Deck's embedded web view.

## Execution model

```mermaid
flowchart TD
    SD[Stream Deck] <-->|Local WebSocket| WS[WinHTTP client]
    PI[Property inspector] <-->|Settings via Stream Deck| SD
    WS --> LOOP[Windows message loop]
    INPUT[Windows hotkey and Raw Input messages] --> LOOP
    TIMER[Active-state timer] --> LOOP
    LOOP --> C[Cursor and taskbar controller]
    C --> API[Win32 desktop APIs]
    LOOP --> WS
```

The main goroutine locks to an OS thread for the Windows message loop. A separate goroutine receives socket messages, queues decoded events and posts a wake-up message to that thread. The controller and settings are mutated on the message-loop thread, so they do not need a mutex for each action.

### Source layout

| File | Responsibility |
| --- | --- |
| `main_windows.go` | Lifecycle, dispatch, timers, settings updates and button rendering |
| `desktop_windows.go` | Win32 calls, hotkey registration and Raw Input |
| `controller.go` | Cursor ownership and lock intent; taskbar visibility and flash state |
| `settings.go` | Defaults, shortcut validation and settings protocol |
| `websocket_windows.go` | Local WinHTTP WebSocket connection and JSON messages |
| `startup_log.go` | Local diagnostic log and rotation |
| `icons.go` | State-dependent SVG button images |
| `controller_test.go` | State machine, shortcut parsing and icon tests |
| `com.andreadada.freecursor.sdPlugin/ui/settings.html` | Property inspector and shortcut capture |
| `tests/settings-ui.test.cjs` | Inspector protocol regression test |

## Startup and shutdown

Stream Deck launches the executable with a port, a plugin UUID and a registration event. FreeCursor creates a session-local singleton mutex, configures DPI awareness and connects to the supplied port on 127.0.0.1 using WinHTTP.

The initial connection has up to five attempts, with increasing delays between failures. FreeCursor sends the registration event and requests global settings. If Raw Input registration fails, the physical keys and standard registered hotkeys remain available; modifier-only timed unlock requires Raw Input.

A closed WebSocket ends the plugin's message loop. The cleanup path unregisters hotkeys, releases cursor restrictions owned by the controller and restores taskbars hidden by it. A forcibly terminated process cannot execute this cleanup. Stream Deck manages the executable lifecycle; FreeCursor has no separate background service.

The startup log is appended under LocalAppData and rotated when it exceeds 256 KiB at startup. The connection is local; no telemetry endpoint or keyboard input log is implemented.

## Cursor state

The controller separates lock intent (`base`) from clipping ownership (`owned`).

- Toggle changes the persistent lock intent for the current process.
- One or more active Hold contexts invert that intent. Multiple held keys do not repeatedly invert it.
- Timed unlock adds a dedicated temporary keyboard Hold context when base lock is active. Repeated triggers replace the expiry with a fresh deadline.
- The controller checks the current Windows clipping rectangle before acquiring or releasing a restriction. It defers acquisition while another application's rectangle differs from the full virtual desktop.
- The check is necessarily based on rectangle equality: Win32 does not expose a clipping owner ID. A matching rectangle is not proof of ownership.
- If Windows drops a restriction, the controller retains intent and can reapply it. Changes to the primary monitor bounds are detected while locking is active.

The lock state is not persisted across process restarts. Only settings are stored by Stream Deck.

## Input and timing

Standard shortcuts use `RegisterHotKey` with the no-repeat flag. Timed unlock normally uses `WM_INPUT` from Windows Raw Input. Matching key events cause a check of the configured combination through `GetAsyncKeyState`; the action runs on the transition from released to pressed. There is no periodic keyboard scan, global keyboard hook or input injection.

There is a separate 70 ms Windows timer while cursor lock, timed unlock, taskbar flash or a bounded diagnostic sample requires it. It checks cursor ownership and expiry deadlines. Button images are rendered only on state changes; there is no animation timer. This timer stops when there is no timed or active state to maintain. Deadline resolution and lock recovery are consequently not real-time guarantees.

## Optional fullscreen focus handoff

The global `focusHandoff` setting defaults to false. On the first timed unlock, the plugin remembers a foreground window that covers the primary monitor. The existing timer checks once (at least 50 ms later) whether the clip is still restricted and whether the same window is still in the foreground. If so, it selects a visible, non-minimized, non-cloaked ordinary application window on a secondary monitor and requests foreground activation via `SetForegroundWindow`. A refusal or missing target is logged, without retries or input injection. Repeated unlock presses extend the deadline without repeating the focus request. A manual focus change, reset, setting disable or timeout cancels a pending check. The original window is never automatically reactivated.

## Fullscreen status

The cursor key has independent mode and clip indicators. Four corner marks mean a foreground client area covers the monitor; an additional diamond indicates the shell's exclusive Direct3D state, not a guarantee of how every renderer presents. A warning triangle means a desktop sample still shows a restriction while FreeCursor does not request one.

FreeCursor subscribes to out-of-context WinEvent foreground notifications and location notifications scoped to the current foreground window's thread. Events are coalesced into a message on the existing message loop. It samples desktop status on startup, relevant events and explicit actions, with two delayed samples after changes. There is no new periodic keyboard scan or injected hook. Not every exclusive-mode transition or clip change produces a Windows notification, so this is best-effort; status may update on a later relevant event. Logs report state transitions without window names or typed keys.

## Taskbar state

The desktop adapter enumerates Explorer taskbar windows and verifies their process ID against the shell process. The controller records only taskbars it has hidden, using the handle, PID and class name to identify them.

Flash temporarily reveals those taskbars. On expiry the controller hides them again. Restore removes entries only after the visibility operation succeeds. Stale handles are pruned. This is best-effort Explorer integration, not a supported Windows taskbar configuration API.

## Settings protocol

Per-button mode is stored in Stream Deck action settings. Keyboard shortcuts and durations use global settings.

The inspector sends a draft together with the last acknowledged configuration and a unique save request identifier:

```json
{
  "cursorToggle": "Ctrl+Shift+F9",
  "cursorHold": "Ctrl+Shift+F10",
  "taskbarToggle": "Ctrl+Shift+F11",
  "taskbarFlash": "Ctrl+Shift+F8",
  "restore": "Ctrl+Shift+F7",
  "unlockSeconds": 3,
  "flashSeconds": 2,
  "saveRequest": "example-1",
  "draft": {
    "cursorToggle": "Ctrl+Shift+F9",
    "cursorHold": "Ctrl+Alt",
    "taskbarToggle": "Ctrl+Shift+F11",
    "taskbarFlash": "Ctrl+Shift+F8",
    "restore": "Ctrl+Shift+F7",
    "unlockSeconds": 4,
    "flashSeconds": 2
  }
}
```

The plugin validates the draft before applying it. If registration fails, it attempts to restore the previous hotkeys. The reply contains the accepted settings and matching `saveAck`, plus `saveError` on failure. The inspector disregards acknowledgements for replaced requests. An unconfirmed saved draft can be retried on startup.

Shortcut validation rejects duplicates, repeated modifiers, unsupported keys and invalid durations. Conventional shortcuts require a modifier and an alphanumeric or supported function key; only timed unlock accepts modifier-only combinations.

## API references

- [Elgato WebSocket reference](https://docs.elgato.com/streamdeck/sdk/v1/references/websocket/plugin/)
- [ClipCursor](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clipcursor)
- [RegisterHotKey](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-registerhotkey)
- [Raw Input](https://learn.microsoft.com/en-us/windows/win32/inputdev/raw-input)
