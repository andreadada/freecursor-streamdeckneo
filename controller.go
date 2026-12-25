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

type controller struct {
 desk desktop
 base bool
 holds map[string]bool
 owned *rect
 hidden map[bar]bool
 flashUntil time.Time
 displayCheck time.Time
}
func newController(d desktop) *controller {
 return &controller{desk:d, holds:map[string]bool{}, hidden:map[bar]bool{}}
}
func (c *controller) observe(now time.Time) error {
 if c.owned == nil { return nil }
 current, err := c.desk.clipRect()
 if err != nil { return err }
 if current != *c.owned {
  c.owned=nil; c.base=false; clear(c.holds)
  return nil
 }
 if !now.Before(c.displayCheck) {
  c.displayCheck=now.Add(time.Second)
  primary, _, err := c.desk.bounds()
  if err != nil { return err }
  if primary != *c.owned {
   if err=c.releaseCursor(); err!=nil { return err }
   c.base=false; clear(c.holds)
  }
 }
 return nil
}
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
func (c *controller) syncCursor(now time.Time) error {
 want:=c.base != (len(c.holds)>0)
 if !want { return c.releaseCursor() }
 if c.owned!=nil { return nil }
 primary, full, err := c.desk.bounds()
 if err!=nil { return err }
 current, err:=c.desk.clipRect()
 if err!=nil { return err }
 if current!=full {
  c.base=false;clear(c.holds)
  return fmt.Errorf("cursor already confined by another application")
 }
 if err=c.desk.clip(&primary);err!=nil {c.base=false;clear(c.holds);return err}
 c.owned=&primary
 c.displayCheck=now.Add(time.Second)
 return nil
}
func (c *controller) toggle(now time.Time) error {
 if err:=c.observe(now);err!=nil{return err}
 c.base=!c.base
 return c.syncCursor(now)
}
func (c *controller) hold(id string, down bool, now time.Time) error {
 if err:=c.observe(now);err!=nil{return err}
 if down { c.holds[id]=true } else { delete(c.holds,id) }
 return c.syncCursor(now)
}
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
 err:=c.observe(now)
 if !c.flashUntil.IsZero() && !now.Before(c.flashUntil) {
  c.flashUntil=time.Time{}
  c.pruneBars()
  for b:=range c.hidden { if !c.desk.show(b,false) && err==nil {err=fmt.Errorf("could not re-hide taskbar")} }
 }
 return err
}
func (c *controller) reset() error {
 c.base=false;clear(c.holds)
 err:=c.releaseCursor()
 barsErr:=c.restoreBars()
 if err!=nil{return err};return barsErr
}
