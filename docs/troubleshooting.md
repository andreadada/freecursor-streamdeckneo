# Troubleshooting

## The plugin does not respond after boot

1. Confirm that Stream Deck itself responds to other actions.
2. Exit Stream Deck from the notification area, then open it again.
3. Open Task Manager and check whether `freecursor.exe` is running.
4. Press Win + R and open `%LOCALAPPDATA%\FreeCursor\startup.log`.

The log records registration, startup failures and runtime errors from version 1.0.6 onward.

| Symptom | What to check |
| --- | --- |
| No log file | Whether the plugin executable was launched; the log directory may also be inaccessible. |
| Missing launch arguments | FreeCursor must normally be started by Stream Deck, not by opening the executable directly. |
| Already running | Check whether a previous FreeCursor process is still open. |
| Connection attempts failed | Stream Deck's local WebSocket server may not be ready or the port may be unavailable. |
| Raw Input unavailable | Standard shortcuts and physical keys should remain usable. Use a standard key combination instead of modifiers alone. |
| Hotkey unavailable | Another application may already own the combination. Choose a different one. |

For a useful bug report, include the Windows build, Stream Deck software version, plugin version, exact steps and relevant log lines. Redact personal paths or other sensitive information before attaching logs.

## A shortcut is not saved

The inspector saves changes automatically and waits for confirmation from the native plugin. It displays an error if confirmation does not arrive or the configuration is rejected.

Check for duplicate shortcuts, reserved combinations or durations outside the 0.1–30 second range. If a valid shortcut still fails, restart Stream Deck and inspect the startup log. Do not repeatedly reinstall before collecting diagnostics.

## Cursor or taskbar recovery

Use the configured Restore everything shortcut (Ctrl + Shift + F7 by default) before uninstalling or force-stopping the plugin.

If the process has stopped unexpectedly, exit Stream Deck completely. From the plugin's `bin` directory, run:

```powershell
.\freecursor.exe --recover
```

Recovery clears the current cursor clip and requests that all Explorer taskbars become visible, even those not hidden by FreeCursor. Close any other application that intentionally confines the mouse before using this recovery mode.

## Fullscreen games

If the button changes state but the cursor stays confined, the foreground application may have its own restriction. Prefer borderless mode. The optional Fullscreen focus handoff setting attempts to activate a visible app on another monitor once after timed unlock, without overriding its clipping rectangle. Windows may refuse or the fullscreen app may minimize. Keep an ordinary visible window on the secondary monitor for this test. If the handoff does not work, check the diagnostic log and use Alt+Tab manually. There is no automatic foreground restoration.

## Fullscreen indicator and logs

The Cursor Lock key shows four corner marks for a fullscreen-sized client area, with an additional diamond if the shell reports exclusive Direct3D fullscreen. A warning triangle indicates that the last status sample still found a restricted rectangle despite FreeCursor requesting no lock. Compare these symbols in windowed, borderless and fullscreen modes. If the optional focus handoff fails, inspect the startup log for `Focus handoff` or `fullscreen focus handoff` messages and nearby `Desktop status` entries. Do not treat the corner marks as a guarantee of exclusive fullscreen.

## Known limitations

- Cursor lock targets the primary monitor, not an arbitrary display.
- Windows taskbar visibility control is best-effort and may vary across Explorer versions.
- Game or anti-cheat compatibility is not guaranteed. Follow applicable game rules.
- A physical Hold action and keyboard Timed unlock are different operations.
- Modifier-only shortcuts require Raw Input. The fallback supports conventional hotkeys only.
- An abrupt termination cannot guarantee desktop restoration.
- Automated builds do not verify physical Stream Deck hardware, a full Windows reboot or every multi-monitor configuration.
