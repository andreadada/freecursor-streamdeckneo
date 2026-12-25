package main

import (
 "encoding/base64"
 "encoding/xml"
 "strings"
 "testing"
 "time"
)

type fakeDesktop struct{
 primary,full,current rect
 windows map[bar]bool
}
func (d *fakeDesktop)bounds()(rect,rect,error){return d.primary,d.full,nil}
func (d *fakeDesktop)clipRect()(rect,error){return d.current,nil}
func (d *fakeDesktop)clip(r *rect)error{if r==nil{d.current=d.full}else{d.current=*r};return nil}
func (d *fakeDesktop)bars()map[bar]bool{return d.windows}
func (d *fakeDesktop)show(b bar,v bool)bool{if _,ok:=d.windows[b];!ok{return false};d.windows[b]=v;return true}
func setup()(*controller,*fakeDesktop,time.Time){
 primary:=rect{0,0,1920,1080};full:=rect{-1280,0,1920,1080}
 d:=&fakeDesktop{primary,full,full,map[bar]bool{{1,1,"primary"}:true,{2,1,"secondary"}:true,{3,1,"other"}:false}}
 return newController(d),d,time.Unix(100,0)
}
func check(t *testing.T,err error){t.Helper();if err!=nil{t.Fatal(err)}}
func TestToggle(t *testing.T){
 c,d,n:=setup();check(t,c.toggle(n));if d.current!=d.primary{t.Fatal("not locked")}
 check(t,c.toggle(n));if d.current!=d.full{t.Fatal("not released")}
}
func TestHoldAndMultipleKeys(t *testing.T){
 c,d,n:=setup()
 check(t,c.toggle(n));check(t,c.hold("key1",true,n));check(t,c.hold("key2",true,n))
 if d.current!=d.full{t.Fatal("hold did not unlock")}
 check(t,c.hold("key1",false,n));if d.current!=d.full{t.Fatal("another key is held")}
 check(t,c.hold("key2",false,n));if d.current!=d.primary{t.Fatal("hold did not restore lock")}
 check(t,c.reset());if d.current!=d.full{t.Fatal("reset failed")}
 check(t,c.hold("key1",true,n));if d.current!=d.primary{t.Fatal("hold did not lock")}
 check(t,c.hold("key1",false,n));if d.current!=d.full{t.Fatal("hold did not release")}
}
func TestExternalClip(t *testing.T){
 c,d,n:=setup();foreign:=rect{100,100,300,300};d.current=foreign
 if c.toggle(n)==nil||d.current!=foreign{t.Fatal("overrode another application")}
 d.current=d.full;check(t,c.toggle(n));d.current=foreign
 check(t,c.tick(n));check(t,c.reset());if d.current!=foreign{t.Fatal("released another application's clip")}
}
func TestDisplayChange(t *testing.T){
 c,d,n:=setup();check(t,c.toggle(n));d.primary=rect{0,0,1280,720}
 check(t,c.tick(n.Add(time.Second)));if d.current!=d.full||c.owned!=nil{t.Fatal("not released on monitor change")}
}
func TestTaskbarFlashAndReset(t *testing.T){
 c,d,n:=setup();b:=bar{1,1,"primary"};other:=bar{3,1,"other"}
 check(t,c.toggleBars());if d.windows[b]{t.Fatal("not hidden")}
 check(t,c.flash(n,2*time.Second));if !d.windows[b]{t.Fatal("not revealed")}
 check(t,c.flash(n.Add(time.Second),2*time.Second))
 check(t,c.tick(n.Add(2*time.Second)));if !d.windows[b]{t.Fatal("flash did not extend")}
 check(t,c.tick(n.Add(3*time.Second)));if d.windows[b]{t.Fatal("not rehidden")}
 check(t,c.flash(n,2*time.Second));check(t,c.toggleBars());check(t,c.tick(n.Add(5*time.Second)))
 if !d.windows[b]||d.windows[other]{t.Fatal("taskbar restore altered initial hidden window")}
 check(t,c.toggleBars());delete(d.windows,bar{2,1,"secondary"});check(t,c.reset())
 if len(c.hidden)!=0||!d.windows[b]{t.Fatal("stale handle or failed reset")}
}
func TestHotkeys(t *testing.T){
 s:=defaults();keys,err:=s.keys();check(t,err)
 if keys[0]!=(hotkey{6,0x78}) {t.Fatal(keys)}
 s.CursorToggle=s.CursorHold;if _,err=s.keys();err==nil{t.Fatal("duplicate accepted")}
 for _,bad:=range []string{"Alt","Ctrl+Ctrl+F9","Ctrl+F12","Ctrl++A"}{if _,err=parseHotkey(bad);err==nil{t.Fatal(bad)}}
 if h,err:=parseHotkey("");err!=nil||h.key!=0{t.Fatal("disabled shortcut failed")}
}
func TestIcons(t *testing.T){
 for _,state:=range []string{"pass","lock","visible","hidden","flash"}{
  action:="cursor";if state!="pass"&&state!="lock"{action="taskbar"}
  for phase:=0;phase<=3;phase++{
   data,err:=base64.StdEncoding.DecodeString(strings.TrimPrefix(icon(action,state,phase),"data:image/svg+xml;base64,"));check(t,err)
   var svg struct{XMLName xml.Name};check(t,xml.Unmarshal(data,&svg))
   if svg.XMLName.Local!="svg"{t.Fatal("invalid icon")}
  }
 }
}
