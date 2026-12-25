package main

import (
	"fmt"
	"time"
)

// focusDesktop is deliberately limited to ordinary desktop operations.
// No game process access, input injection, or foreground-lock workaround.
type focusDesktop interface {
	bounds() (rect, rect, error)
	clipRect() (rect, error)
	foreground() uintptr
	fullscreenPrimary(uintptr) bool
	handoffToSecondary(uintptr) error
}

// A timed unlock gets at most one focus handoff. Wait for the next existing
// timer tick to distinguish a released clip from one still held by Windows.
type focusProbe struct {
	origin uintptr
	after  time.Time
}

func (p *focusProbe) cancel() { *p = focusProbe{} }

func (p *focusProbe) begin(d focusDesktop, now time.Time) {
	p.cancel()
	origin := d.foreground()
	if origin != 0 && d.fullscreenPrimary(origin) {
		p.origin = origin
		p.after = now.Add(50 * time.Millisecond)
	}
}

// check never retries a refused foreground change or overrides another clip.
func (p *focusProbe) check(d focusDesktop, now time.Time) (bool, error) {
	if p.origin == 0 || now.Before(p.after) {
		return false, nil
	}
	origin := p.origin
	p.cancel()
	if d.foreground() != origin {
		return false, nil
	}
	primary, full, err := d.bounds()
	if err != nil {
		return false, err
	}
	if primary == full {
		return false, nil
	}
	current, err := d.clipRect()
	if err != nil {
		return false, err
	}
	if current == full {
		return false, nil
	}
	if err := d.handoffToSecondary(origin); err != nil {
		return true, fmt.Errorf("fullscreen focus handoff: %w", err)
	}
	return true, nil
}
