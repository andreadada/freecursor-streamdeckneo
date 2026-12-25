package main

import (
	"errors"
	"testing"
	"time"
)

type fakeFocusDesktop struct {
	primary, full, clip rect
	active uintptr
	fullscreen bool
	calls int
	failure error
}

func (d *fakeFocusDesktop) bounds() (rect, rect, error) { return d.primary, d.full, nil }
func (d *fakeFocusDesktop) clipRect() (rect, error) { return d.clip, nil }
func (d *fakeFocusDesktop) foreground() uintptr { return d.active }
func (d *fakeFocusDesktop) fullscreenPrimary(uintptr) bool { return d.fullscreen }
func (d *fakeFocusDesktop) handoffToSecondary(uintptr) error { d.calls++; return d.failure }

func TestFocusProbe(t *testing.T) {
	now := time.Unix(100, 0)
	primary := rect{0, 0, 1920, 1080}
	full := rect{0, 0, 3840, 1080}
	for _, tc := range []struct {
		name string
		fullscreen bool
		clip rect
		changeForeground bool
		cancel bool
		fail bool
		want int
	}{
		{name:"still confined", fullscreen:true, clip:primary, want:1},
		{name:"normal unlock", fullscreen:true, clip:full},
		{name:"windowed", clip:primary},
		{name:"manual switch", fullscreen:true, clip:primary, changeForeground:true},
		{name:"cancel", fullscreen:true, clip:primary, cancel:true},
		{name:"denied", fullscreen:true, clip:primary, fail:true, want:1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &fakeFocusDesktop{primary:primary, full:full, clip:tc.clip, active:42, fullscreen:tc.fullscreen}
			if tc.fail { d.failure = errors.New("denied") }
			var p focusProbe
			p.begin(d, now)
			if attempt, err := p.check(d, now.Add(10*time.Millisecond)); attempt || err != nil { t.Fatal("probe ran early") }
			if tc.changeForeground { d.active = 99 }
			if tc.cancel { p.cancel() }
			attempt, err := p.check(d, now.Add(70*time.Millisecond))
			if attempt != (tc.want != 0) || (err != nil) != tc.fail { t.Fatalf("attempt %v, error %v", attempt, err) }
			p.check(d, now.Add(140*time.Millisecond))
			if d.calls != tc.want { t.Fatalf("handoff count = %d, want %d", d.calls, tc.want) }
		})
	}
}
