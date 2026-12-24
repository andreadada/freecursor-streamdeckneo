# FreeCursor · Stream Deck Neo

A lightweight Windows 11 utility for confining the cursor to your primary monitor and controlling Explorer's taskbars. No extra Stream Deck plugin, administrator rights or Python packages required.

## Quick start

1. Install [Python 3.10+ for Windows](https://www.python.org/downloads/windows/).
2. [Download the project](https://github.com/andreadada/freecursor-streamdeckneo/archive/refs/heads/main.zip) and extract it.
3. Run this from PowerShell in the extracted folder:

   ```powershell
   py -3 freecursor.py
   ```

## Controls

| Action | Default shortcut |
| --- | --- |
| Cursor lock / unlock (toggle) | Ctrl + Shift + F9 |
| Cursor hold (temporarily invert the lock) | Ctrl + Shift + F10 |
| Taskbar visibility toggle | Ctrl + Shift + F11 |
| Reveal hidden taskbars for 2 seconds | Ctrl + Shift + F8 |
| Exit and restore | Ctrl + Shift + F7 |

Edit [config.json](config.json) and restart to customize shortcuts or flash duration. Use modifiers with A–Z, 0–9 or F1–F24 (except F12). Hold confines the cursor when unlocked, or releases it temporarily when locked.

In [Stream Deck](https://www.elgato.com/downloads), add **System → Hotkey** to a Neo key and assign the corresponding shortcut. Toggle and flash work with tap actions. Hold requires a keyboard or an action that actually keeps the full shortcut pressed; a tap-only action cannot provide hold behavior. [Elgato Hotkey guide](https://help.elgato.com/hc/en-us/articles/360028234471-Elgato-Stream-Deck-System-Actions-Hotkey-Open-Website-Multimedia).

## Safety and limitations

Uses [ClipCursor](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clipcursor), global Windows hotkeys and Explorer window visibility; no input injection, process injection or Explorer restart. Taskbar hiding is best-effort on Windows 11 and does not change Windows auto-hide settings or reserve/remove workspace. No anti-cheat compatibility guarantee; follow game rules and do not use it where prohibited.

Exit using the exit shortcut or Ctrl+C. If forced termination leaves the cursor/taskbar in an unexpected state, stop the utility first, then run `py -3 freecursor.py --recover` to release the cursor and show all Explorer taskbars.

## Tests

```powershell
py -3 -m unittest discover -s tests -v
```

State-machine tests run without Windows; physical monitor, Explorer and Stream Deck behavior require Windows 11 testing.
