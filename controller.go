package main

import (
 "fmt"
 "time"
)

type rect struct{ Left, Top, Right, Bottom int32 }
type bar struct { hwnd uintptr; pid uint32; kind string }
type desktop interface {
 bounds() (rect, rect, error)
 clipRect() (rect, error)
 clip(*rect) error
 bars() map[bar]bool
 show(bar, bool) bool
}

// base is the requested lock state; owned tracks the clipping rectangle we applied.
// A temporary hold changes the effective state without overwriting base.
type controller struct {
 desk desktop
 base bool
 holds map[string]bool
 owned *rect
 hidden map[bar]bool
 flashUntil time.Time
 displayCheck time.Time
 retryAfter time.Time
}
func newController(d desktop) *controller {
 return &controller{desk:d, holds:map[string]bool{}, hidden:map[bar]bool{}}
}
func (c *controller) wantLock() bool {
 return c.base != (len(c.holds)>0)
}
// Release only a rectangle that still matches the one we applied. Win32 does not
// identify the owner of the current clipping rectangle.
func (c *controller) releaseCursor() error {
 if c.owned == nil { return nil }
 current, err:=c.desk.clipRect()
 if err!=nil { return err }
 if current==*c.owned {
  if err=c.desk.clip(nil);err!=nil { return err }
 }
 c.owned=nil
 return nil
}
func (c *controller) syncCursor(now time.Time) (err error) {
 if !c.wantLock() { return c.releaseCursor() }
 if now.Before(c.retryAfter) { return nil }
 defer func(){if err!=nil{c.retryAfter=now.Add(time.Second)}}()
 if c.owned!=nil {
  current,err:=c.desk.clipRect()
  if err!=nil{return err}
  if current!=*c.owned {
   c.owned=nil
  }else if now.Before(c.displayCheck) {
   return nil
  }else{
   primary,_,err:=c.desk.bounds()
   if err!=nil{return err}
   c.displayCheck=now.Add(time.Second)
   if primary==*c.owned{return nil}
   if err=c.releaseCursor();err!=nil{return err}
  }
 }
 primary,full,err:=c.desk.bounds()
 if err!=nil{return err}
 current,err:=c.desk.clipRect()
 if err!=nil{return err}
 // Another application appears to be confining the cursor. Keep our intent
 // and try again later instead of replacing its clip.
 if current!=full {
  c.retryAfter=now.Add(250*time.Millisecond)
  return nil
 }
 if err=c.desk.clip(&primary);err!=nil{return err}
 c.owned=&primary
 c.retryAfter=time.Time{}
 c.displayCheck=now.Add(time.Second)
 return nil
}
func (c *controller) toggle(now time.Time) error {
 c.base=!c.base
 c.retryAfter=time.Time{}
 return c.syncCursor(now)
}
func (c *controller) hold(id string, down bool, now time.Time) error {
 if c.holds[id]==down{return nil}
 if down { c.holds[id]=true } else { delete(c.holds,id) }
 c.retryAfter=time.Time{}
 return c.syncCursor(now)
}
// Explorer may restart or replace its windows while the plugin is running.
func (c *controller) pruneBars() {
 bars:=c.desk.bars()
 for b:=range c.hidden { if _,ok:=bars[b];!ok { delete(c.hidden,b) } }
}
func (c *controller) toggleBars() error {
 c.pruneBars()
 if len(c.hidden)>0 { return c.restoreBars() }
 c.flashUntil=time.Time{}
 failed:=false
 for b,visible:=range c.desk.bars() {
  if visible {
   if c.desk.show(b,false) {c.hidden[b]=true} else {failed=true}
  }
 }
 if failed{return fmt.Errorf("could not hide every taskbar")}
 return nil
}
func (c *controller) flash(now time.Time, duration time.Duration) error {
 c.pruneBars()
 if len(c.hidden)==0 { return nil }
 c.flashUntil=now.Add(duration)
 failed:=false
 for b:=range c.hidden { if !c.desk.show(b,true) {failed=true} }
 if failed{return fmt.Errorf("could not reveal every taskbar")}
 return nil
}
func (c *controller) restoreBars() error {
 c.flashUntil=time.Time{}
 c.pruneBars()
 for b:=range c.hidden {if c.desk.show(b,true) {delete(c.hidden,b)}}
 if len(c.hidden)>0{return fmt.Errorf("could not restore every taskbar")}
 return nil
}
func (c *controller) tick(now time.Time) error {
 err:=c.syncCursor(now)
 if !c.flashUntil.IsZero() && !now.Before(c.flashUntil) {
  c.flashUntil=time.Time{}
  c.pruneBars()
  for b:=range c.hidden { if !c.desk.show(b,false) && err==nil {err=fmt.Errorf("could not re-hide taskbar")} }
 }
 return err
}
func (c *controller) reset() error {
 c.base=false;clear(c.holds);c.retryAfter=time.Time{}
 err:=c.releaseCursor()
 barsErr:=c.restoreBars()
 if err!=nil{return err};return barsErr
}
