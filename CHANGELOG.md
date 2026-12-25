# Changelog

## Unreleased

- Expanded setup, architecture, troubleshooting and regression-testing documentation.

## 1.0.9

- Replace gradient and text-based images with flat monochrome symbols on pure black.
- Preserve fullscreen and clip indicators using shapes rather than labels.
- Remove animation frames and redraw only on state changes.
- Fix a Windows compilation error in fullscreen detection.

## 1.0.8

- Display fullscreen status and remaining cursor confinement on the Cursor Lock key.
- Observe foreground and window location events without a new idle polling loop.
- Add bounded post-unlock status checks and focus handoff diagnostic messages.

## 1.0.7

- Add a physical Timed unlock mode.
- Add optional, experimental Windows focus handoff if a fullscreen application keeps the cursor confined after timed unlock.
- Add regression tests for focus handoff, cancellation, and automatic saving of the setting.

## 1.0.6

- Retry the initial Stream Deck connection.
- Record startup and communication failures in a local diagnostic log.
- Keep physical key actions and standard hotkeys available if Raw Input cannot start.
- Handle malformed incoming JSON without ending the connection.
- Recover missing action contexts on physical key events.

## 1.0.5

- Save global shortcut and duration changes automatically.
- Confirm settings changes from the plugin and restore accepted values when a draft fails.

## 1.0.4

- Replace keyboard hold with a configurable timed unlock. A single shortcut press starts the interval; another press extends it.

## 1.0.3

- Use event-driven Windows Raw Input for the cursor shortcut instead of periodic keyboard scanning.

## 1.0.2

- Record shortcuts directly in the property inspector.
- Support modifier-only combinations for the cursor shortcut.

## 1.0.1

- Preserve lock intent when Windows temporarily removes the clipping rectangle.

## 1.0.0

- Replace the Python helper with a native Windows Stream Deck plugin.
- Add cursor and taskbar actions, a property inspector and automated packaging.
