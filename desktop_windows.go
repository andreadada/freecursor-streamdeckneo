//go:build windows

package main

import (
 "fmt"
 "syscall"
 "unsafe"
)

var user32=syscall.NewLazyDLL("user32.dll")
var kernel32=syscall.NewLazyDLL("kernel32.dll")
var getClip=user32.NewProc("GetClipCursor")
var setClip=user32.NewProc("ClipCursor")
var monitorPoint=user32.NewProc("MonitorFromPoint")
var monitorInfo=user32.NewProc("GetMonitorInfoW")
var metrics=user32.NewProc("GetSystemMetrics")
var getShell=user32.NewProc("GetShellWindow")
var findWindow=user32.NewProc("FindWindowExW")
var windowPID=user32.NewProc("GetWindowThreadProcessId")
var isVisible=user32.NewProc("IsWindowVisible")
var showWindow=user32.NewProc("ShowWindowAsync")
var registerHotkey=user32.NewProc("RegisterHotKey")
var unregisterHotkey=user32.NewProc("UnregisterHotKey")
var asyncKey=user32.NewProc("GetAsyncKeyState")
var peekMessage=user32.NewProc("PeekMessageW")
var getMessage=user32.NewProc("GetMessageW")
var postMessage=user32.NewProc("PostThreadMessageW")
var setTimer=user32.NewProc("SetTimer")
var killTimer=user32.NewProc("KillTimer")
var threadID=kernel32.NewProc("GetCurrentThreadId")
var closeHandle=kernel32.NewProc("CloseHandle")
func instanceMutex()(uintptr,error){
 name:=wide("Local\\FreeCursor.StreamDeckNeo")
 h,_,e:=kernel32.NewProc("CreateMutexW").Call(0,0,uintptr(unsafe.Pointer(name)))
 if h==0{return 0,e}
 if e==syscall.Errno(183){closeHandle.Call(h);return 0,fmt.Errorf("FreeCursor is already running")}
 return h,nil
}

type nativeDesktop struct{}
type monitor struct{Size uint32; Monitor,Work rect; Flags uint32}
type message struct{ Hwnd uintptr; Message uint32; WParam,LParam uintptr; Time uint32; X,Y int32; Private uint32 }
func wide(s string)*uint16 {p,_:=syscall.UTF16PtrFromString(s);return p}
func initDPI() error {
 r,_,e:=user32.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3))
 if r!=0{return nil}
 ctx,_,_:=user32.NewProc("GetThreadDpiAwarenessContext").Call()
 aware,_,_:=user32.NewProc("GetAwarenessFromDpiAwarenessContext").Call(ctx)
 if aware==2{return nil};return fmt.Errorf("DPI awareness: %v",e)
}
func metric(i uintptr)int32 {r,_,_:=metrics.Call(i);return int32(r)}
func (nativeDesktop) bounds()(rect,rect,error){
 h,_,_:=monitorPoint.Call(0,1)
 m:=monitor{Size:uint32(unsafe.Sizeof(monitor{}))}
 r,_,e:=monitorInfo.Call(h,uintptr(unsafe.Pointer(&m)))
 if r==0{return rect{},rect{},fmt.Errorf("GetMonitorInfo: %v",e)}
 x,y:=metric(76),metric(77)
 return m.Monitor,rect{x,y,x+metric(78),y+metric(79)},nil
}
func (nativeDesktop)clipRect()(rect,error){
 var b rect
 r,_,e:=getClip.Call(uintptr(unsafe.Pointer(&b)))
 if r==0{return b,fmt.Errorf("GetClipCursor: %v",e)}
 return b,nil
}
func (nativeDesktop)clip(b *rect)error{
 r,_,e:=setClip.Call(uintptr(unsafe.Pointer(b)))
 if r==0{return fmt.Errorf("ClipCursor: %v",e)}
 return nil
}
func pid(h uintptr)uint32 {var p uint32;windowPID.Call(h,uintptr(unsafe.Pointer(&p)));return p}
func (nativeDesktop)bars()map[bar]bool{
 result:=map[bar]bool{}
 shell,_,_:=getShell.Call()
 if shell==0{return result}
 owner:=pid(shell)
 if owner==0{return result}
 for _,kind:=range []string{"Shell_TrayWnd","Shell_SecondaryTrayWnd"} {
  var after uintptr
  name:=wide(kind)
  for {
   h,_,_:=findWindow.Call(0,after,uintptr(unsafe.Pointer(name)),0)
   if h==0 || h==after {break}
   after=h
   if pid(h)!=owner{continue}
   v,_,_:=isVisible.Call(h)
   result[bar{h,owner,kind}]=v!=0
  }
 }
 return result
}
func(d nativeDesktop)show(b bar,visible bool)bool{
 if _,ok:=d.bars()[b];!ok{return false}
 var cmd uintptr
 if visible{cmd=8}
 r,_,_:=showWindow.Call(b.hwnd,cmd)
 return r!=0
}
func keyDown(v uintptr)bool{ r,_,_:=asyncKey.Call(v);return r&0x8000!=0}
func hotkeyDown(h hotkey)bool{
 if h==(hotkey{}){return false}
 if h.key!=0&&!keyDown(h.key){return false}
 if h.mods&1!=0 && !keyDown(0x12){return false}
 if h.mods&2!=0 && !keyDown(0x11){return false}
 if h.mods&4!=0 && !keyDown(0x10){return false}
 if h.mods&8!=0 && !keyDown(0x5b) && !keyDown(0x5c){return false}
 return true
}

type rawDevice struct{Page,Usage uint16; Flags uint32; Target uintptr}
// A message-only window receives keyboard events even when Stream Deck
// is not focused. Raw Input does not install a keyboard hook.
func openRawInput()(uintptr,error){
 h,_,e:=user32.NewProc("CreateWindowExW").Call(0,uintptr(unsafe.Pointer(wide("STATIC"))),0,0,0,0,0,0,^uintptr(2),0,0,0)
 if h==0{return 0,fmt.Errorf("raw input window: %v",e)}
 d:=rawDevice{1,6,0x100,h}
 r,_,e:=user32.NewProc("RegisterRawInputDevices").Call(uintptr(unsafe.Pointer(&d)),1,unsafe.Sizeof(d))
 if r==0{user32.NewProc("DestroyWindow").Call(h);return 0,fmt.Errorf("raw input registration: %v",e)}
 return h,nil
}
func closeRawInput(h uintptr){
 d:=rawDevice{1,6,1,0}
 user32.NewProc("RegisterRawInputDevices").Call(uintptr(unsafe.Pointer(&d)),1,unsafe.Sizeof(d))
 user32.NewProc("DestroyWindow").Call(h)
}
type rawHeader struct{Kind,Size uint32; Device,Param uintptr}
type rawKeyboard struct{Make,Flags,Reserved,VKey uint16; Message,Extra uint32}
func readRawKeyboard(handle uintptr)(rawKeyboard,bool){
 var packet struct{Header rawHeader; Key rawKeyboard}
 size:=uint32(unsafe.Sizeof(packet))
 r,_,_:=user32.NewProc("GetRawInputData").Call(handle,0x10000003,uintptr(unsafe.Pointer(&packet)),uintptr(unsafe.Pointer(&size)),unsafe.Sizeof(packet.Header))
 return packet.Key,r!=uintptr(0xffffffff)&&r>=unsafe.Sizeof(packet.Header)+unsafe.Sizeof(packet.Key)&&packet.Header.Kind==1
}
func relevantHoldKey(h hotkey,v uint16)bool{
 if h==(hotkey{}){return false}
 switch v {
 case 0x12,0xa4,0xa5:return h.mods&1!=0
 case 0x11,0xa2,0xa3:return h.mods&2!=0
 case 0x10,0xa0,0xa1:return h.mods&4!=0
 case 0x5b,0x5c:return h.mods&8!=0
 }
 return h.key!=0&&uintptr(v)==h.key
}
