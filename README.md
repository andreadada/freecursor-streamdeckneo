# FreeCursor

<img src="com.andreadada.freecursor.sdPlugin/imgs/plugin.png" width="72" alt="FreeCursor icon">

[![Windows build](https://github.com/andreadada/freecursor-streamdeckneo/actions/workflows/build.yml/badge.svg)](https://github.com/andreadada/freecursor-streamdeckneo/actions/workflows/build.yml)

A Stream Deck plugin for keeping the mouse on your primary monitor and controlling the Windows taskbar.

FreeCursor runs as a native Go executable managed by Stream Deck. There is no separate tray application or Python or Node.js runtime to install.

## Installation

- Windows 10/11, x64 (Windows 11 is the main target; Windows 10 compatibility needs further testing).
- Stream Deck software 6.6 or newer.
- A Stream Deck with keypad buttons.

1. Open the latest successful [Windows build](https://github.com/andreadada/freecursor-streamdeckneo/actions/workflows/build.yml).
2. Download the `FreeCursor-Windows` artifact and extract it.
3. Double-click the `.streamDeckPlugin` installer.
4. Drag **FreeCursor → Cursor Lock** or **Taskbar** onto a key.

The GitHub Actions artifact may require a GitHub login and is not a permanent release archive.

## Actions

| Cursor Lock | Taskbar |
| :---: | :---: |
| <img src="com.andreadada.freecursor.sdPlugin/imgs/cursor-pass.svg" width="84" alt="Cursor pass icon"> | <img src="com.andreadada.freecursor.sdPlugin/imgs/taskbar-visible.svg" width="84" alt="Taskbar visible icon"> |
| Restrict the cursor to the primary display. | Hide or reveal Explorer taskbars. |

Each key has its own mode in the Stream Deck property inspector.

| Action | Mode | Behaviour |
| --- | --- | --- |
| Cursor Lock | Toggle | Switch between locked and unrestricted cursor movement. |
| Cursor Lock | Hold | Invert the current lock while the physical key is held. |
| Cursor Lock | Timed unlock | Release an active lock for the configured duration with one press. |
| Taskbar | Toggle | Hide visible Explorer taskbars or restore those hidden by FreeCursor. |
| Taskbar | Flash | Temporarily reveal taskbars already hidden by FreeCursor. |

The monochrome cursor key uses a closed padlock for an active lock, an open padlock for pass-through, a clock for a pending lock, and a warning triangle when a restriction remains after unlock. The taskbar key uses a solid bar, dashed bar or clock to indicate visible, hidden or temporarily revealed.

### Keyboard shortcuts

Shortcuts are shared by all FreeCursor buttons.

| Action | Default shortcut |
| --- | --- |
| Toggle cursor lock | `Ctrl + Shift + F9` |
| Timed unlock | `Ctrl + Shift + F10` |
| Toggle taskbar | `Ctrl + Shift + F11` |
| Flash taskbar | `Ctrl + Shift + F8` |
| Restore everything | `Ctrl + Shift + F7` |

Click a shortcut field in Stream Deck and press the desired combination. Backspace clears it; Escape cancels the recording. Timed unlock also accepts two or more modifier keys alone, such as Ctrl + Alt.

**Timed unlock is not a hold action.** If the cursor is locked, pressing the shortcut once releases it for the configured duration (three seconds by default). Pressing it again extends the interval. The physical Hold mode still requires holding the Stream Deck key.

Unlock and flash durations can be set between 0.1 and 30 seconds. Settings are saved automatically; if a shortcut is rejected, the inspector reports the error and restores the last accepted values.

### Fullscreen focus handoff (experimental)

Enable **Fullscreen focus handoff** in the property inspector to try a normal Windows focus transfer when a fullscreen app keeps the cursor confined after timed unlock. FreeCursor attempts it once, targeting an already visible application on another monitor. This is disabled by default; Windows can refuse activation, and exclusive fullscreen games may minimize. The plugin does not automatically focus the original application again. Borderless mode remains preferable for uninterrupted display.

### Fullscreen indicator

Four corner marks indicate a fullscreen-sized foreground window (including borderless fullscreen); an additional small diamond indicates that the Windows shell reports exclusive Direct3D fullscreen. These are best-effort desktop signals, not game identification. A warning triangle means the latest desktop sample still found a restricted cursor even though FreeCursor does not request a lock. Status is refreshed on window notifications and explicit cursor actions, with two bounded follow-up samples. The indicator does not remove another application's restriction.

## Troubleshooting

If neither the hardware keys nor the shortcuts work, exit Stream Deck completely from the notification area and reopen it. FreeCursor writes startup and error messages to:

```text
%LOCALAPPDATA%\FreeCursor\startup.log
```

Include the log when reporting a problem. FreeCursor does not record keyboard input. Read the [troubleshooting guide](docs/troubleshooting.md) for recovery steps and known limitations.

## Development

Builds use Go 1.22 or later. Node.js is needed only for the UI tests and Elgato packaging CLI.

```powershell
go test ./...
node --test tests/settings-ui.test.cjs

New-Item -ItemType Directory -Force com.andreadada.freecursor.sdPlugin/bin | Out-Null
$env:CGO_ENABLED = "0"
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o com.andreadada.freecursor.sdPlugin/bin/freecursor.exe .

npm install -g @elgato/cli@1.10.7
streamdeck pack com.andreadada.freecursor.sdPlugin --output dist
```

The [architecture notes](docs/architecture.md) describe the Windows APIs, state machine, settings protocol and timer behaviour. The [testing guide](docs/testing.md) covers automated checks and manual Windows verification.

## Project

- [Changelog](CHANGELOG.md)
- [Contributing](CONTRIBUTING.md)
- [Report an issue](https://github.com/andreadada/freecursor-streamdeckneo/issues)

FreeCursor is an independent project, not affiliated with Elgato. Development has included AI-assisted coding and documentation; automated checks do not replace review and real-device testing.

The repository is publicly readable. No explicit software license has been selected yet.
