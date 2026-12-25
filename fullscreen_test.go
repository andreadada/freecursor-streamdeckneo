package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestCoversDisplay(t *testing.T) {
	display := rect{-1920,0,0,1080}
	for _, tc := range []struct{ name string; client rect; want bool }{
		{"fullscreen",display,true},
		{"one pixel rounding",rect{-1919,0,0,1080},true},
		{"maximized with taskbar",rect{-1920,0,0,1040},false},
		{"windowed",rect{-1500,100,-100,900},false},
		{"empty",rect{},false},
	} {
		t.Run(tc.name,func(t *testing.T){if coversDisplay(tc.client,display)!=tc.want{t.Fatal("incorrect coverage")}})
	}
}

func TestDesktopStatusIcons(t *testing.T) {
	s:=desktopStatus{fullscreen:true,confined:true}
	if s.cursorState(false,false)!="blocked" || s.cursorState(true,true)!="lock" || s.cursorState(true,false)!="pending" {t.Fatal("wrong cursor state")}
	s.confined=false
	if s.cursorState(false,false)!="pass"{t.Fatal("unconfined cursor should pass")}
	for _,tc:=range []struct{state string; exclusive bool; want string}{
		{"blocked",false,fullscreenCorners},
		{"pass",true,exclusiveMarker},
	}{
		image:=desktopIcon("cursor",tc.state,3,true,tc.exclusive)
		body,err:=base64.StdEncoding.DecodeString(strings.TrimPrefix(image,"data:image/svg+xml;base64,"))
		if err!=nil || !strings.Contains(string(body),tc.want){t.Fatal("missing fullscreen marker")}
		if strings.Contains(string(body),"<text") || strings.Contains(string(body),"linearGradient"){t.Fatal("icon must be text-free and flat")}
		if tc.state=="blocked"&&!strings.Contains(string(body),blockedGlyph){t.Fatal("missing clip warning")}
	}
}
