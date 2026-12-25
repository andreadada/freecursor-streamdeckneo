# FreeCursor · Stream Deck Neo

Native Windows 11 Stream Deck plugin. One hidden executable, no Python, Node.js runtime, terminal or separate tray utility. Stream Deck manages its lifecycle.

## Install

1. Download **FreeCursor-Windows** from the latest successful [build](https://github.com/andreadada/freecursor-streamdeckneo/actions/workflows/build.yml).
2. Extract the artifact and double-click the `.streamDeckPlugin` file.
3. Add **FreeCursor → Cursor Lock** or **Taskbar** to a key. Choose Toggle, Hold or Flash in the property inspector.

**LOCK** shows a bright solid monitor; **PASS** is dimmed and dashed. Toggle persists across normal clicks and focus changes. If another application confines the cursor, LOCK turns amber and resumes automatically when that application releases it. Icons pulse briefly when their state changes.

| Keyboard shortcut (editable in Stream Deck) | Action |
| --- | --- |
| Ctrl + Shift + F9 | Cursor toggle |
| Ctrl + Shift + F10 | Timed unlock (default 3 seconds, press again to extend) |
| Ctrl + Shift + F11 | Taskbar toggle |
| Ctrl + Shift + F8 | Taskbar flash |
| Ctrl + Shift + F7 | Restore everything |

Shortcut and duration changes save automatically through Stream Deck global settings. Invalid or unavailable shortcuts restore the last accepted settings. Leave any hotkey blank to disable it. The physical Stream Deck buttons remain available. Timed unlock uses Windows Raw Input events, with no periodic keyboard polling. No keyboard injection, hooks, administrator access or Explorer restart. Taskbar hiding is best-effort on Windows 11. Anti-cheat compatibility is not guaranteed; follow game rules.

Exit Stream Deck to stop the plugin. Use **Restore everything** before uninstalling or force-stopping it. If needed, stop the plugin and run its executable with `--recover` to release the cursor and show all Explorer taskbars.

## Build

Windows x64, Go 1.22+, Node.js only for the packaging CLI:

```powershell
go test ./...
New-Item -ItemType Directory -Force com.andreadada.freecursor.sdPlugin/bin | Out-Null
go build -trimpath -ldflags="-s -w -H=windowsgui" -o com.andreadada.freecursor.sdPlugin/bin/freecursor.exe .
npm install -g @elgato/cli
streamdeck pack com.andreadada.freecursor.sdPlugin --output dist
```

[Elgato SDK](https://docs.elgato.com/streamdeck/sdk/v1/references/websocket/plugin/) · [ClipCursor](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clipcursor)

## Startup troubleshooting

FreeCursor starts with Stream Deck. If the keys stop responding, exit and reopen Stream Deck from the system tray. Diagnostic messages are recorded in `%LOCALAPPDATA%\\FreeCursor\\startup.log` (no keyboard input is recorded). Raw Input failures no longer prevent physical buttons or standard shortcuts from working.
