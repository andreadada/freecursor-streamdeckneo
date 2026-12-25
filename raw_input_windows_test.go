//go:build windows

package main

import "testing"

func TestRelevantHoldKey(t *testing.T){
 h:=hotkey{3,0}
 for _,v:=range []uint16{0x11,0x12,0xa2,0xa5}{if !relevantHoldKey(h,v){t.Fatal(v)}}
 for _,v:=range []uint16{0x10,0x41,0x5b}{if relevantHoldKey(h,v){t.Fatal(v)}}
 if relevantHoldKey(hotkey{},0x11){t.Fatal("disabled hold")}
 if !relevantHoldKey(hotkey{6,0x79},0x79){t.Fatal("function key")}
}
