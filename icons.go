package main

import "encoding/base64"

const (
	pointerGlyph = `<path fill="#fff" d="M37 29v65l16-15 12 25 12-6-13-25h23z" stroke="#fff" stroke-width="3" stroke-linejoin="round"/>`
	closedLockGlyph = `<rect x="83" y="81" width="31" height="28" rx="6" fill="#fff"/><path d="M89 82v-8a9.5 9.5 0 0 1 19 0v8" fill="none" stroke="#fff" stroke-width="6" stroke-linecap="round"/><circle cx="98.5" cy="94" r="3" fill="#000"/>`
	openLockGlyph = `<rect x="83" y="81" width="31" height="28" rx="6" fill="#fff"/><path d="M89 82v-8a9.5 9.5 0 0 1 19 0" fill="none" stroke="#fff" stroke-width="6" stroke-linecap="round"/><circle cx="98.5" cy="94" r="3" fill="#000"/>`
	pendingGlyph = `<circle cx="98" cy="92" r="16" stroke="#fff" stroke-width="5" fill="#000"/><path d="M98 82v10l7 4" stroke="#fff" stroke-width="5" stroke-linecap="round" fill="none"/>`
	blockedGlyph = `<path d="M98 74l18 33H80z" fill="#fff" stroke="#fff" stroke-width="3" stroke-linejoin="round"/><path d="M98 85v10" stroke="#000" stroke-width="4" stroke-linecap="round"/><circle cx="98" cy="101" r="2" fill="#000"/>`
	taskbarFrame = `<rect x="28" y="35" width="88" height="74" rx="10" stroke="#fff" stroke-width="7" fill="none"/>`
	visibleBar = `<rect x="41" y="88" width="62" height="10" rx="5" fill="#fff"/>`
	hiddenBar = `<path d="M43 93h58" stroke="#777" stroke-width="6" stroke-linecap="round" stroke-dasharray="7 9"/>`
	flashBar = `<rect x="41" y="88" width="62" height="10" rx="5" fill="#fff"/><circle cx="111" cy="35" r="15" fill="#000" stroke="#fff" stroke-width="5"/><path d="M111 26v9l6 4" stroke="#fff" stroke-width="4" stroke-linecap="round" fill="none"/>`
	fullscreenCorners = `<g fill="none" stroke="#fff" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"><path d="M18 37V18h19M107 18h19v19M126 107v19h-19M37 126H18v-19"/></g>`
	exclusiveMarker = `<path d="M72 12l6 6-6 6-6-6z" fill="#fff"/>`
)

func icon(action, state string, phase int) string {
	return desktopIcon(action,state,phase,false,false)
}

// State is communicated by shape, not text, colour or an animated glow.
// The phase argument remains for callers but no longer changes the image.
func desktopIcon(action, state string, _ int, fullscreen, exclusiveHint bool) string {
	var body string
	switch action {
	case "taskbar":
		body = taskbarFrame
		switch state {
		case "hidden": body += hiddenBar
		case "flash": body += flashBar
		default: body += visibleBar
		}
	default:
		body = pointerGlyph
		switch state {
		case "lock": body += closedLockGlyph
		case "pending": body += pendingGlyph
		case "blocked": body += blockedGlyph
		default: body += openLockGlyph
		}
		if fullscreen {
			body += fullscreenCorners
			if exclusiveHint { body += exclusiveMarker }
		}
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="144" height="144" viewBox="0 0 144 144"><rect width="144" height="144" fill="#000"/>` + body + `</svg>`
	return "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString([]byte(svg))
}
