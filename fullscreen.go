package main

// coversDisplay uses the client area, not the invisible resize frame.
// A window covering a display may be borderless; it is not proof of exclusive mode.
func coversDisplay(client, display rect) bool {
	if client.Right <= client.Left || client.Bottom <= client.Top ||
		display.Right <= display.Left || display.Bottom <= display.Top { return false }
	const tolerance int32 = 1
	return client.Left <= display.Left+tolerance && client.Top <= display.Top+tolerance &&
		client.Right >= display.Right-tolerance && client.Bottom >= display.Bottom-tolerance
}

type desktopStatus struct {
	fullscreen, exclusiveHint, confined bool
}

func (s desktopStatus) cursorState(wantLock, owned bool) string {
	if wantLock {
		if owned { return "lock" }
		return "pending"
	}
	if s.confined { return "blocked" }
	return "pass"
}
