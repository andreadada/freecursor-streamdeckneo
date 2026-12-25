//go:build windows

package main

import (
 "unsafe"
 "encoding/json"
 "flag"
 "fmt"
 "log"
 "os"
 "runtime"
 "time"
)

const cursorAction="com.andreadada.freecursor.cursor"
const taskbarAction="com.andreadada.freecursor.taskbar"
const wmSocket=0x8001

type event struct{
 Event string `json:"event"`
 Action string `json:"action"`
 Context string `json:"context"`
 Device string `json:"device"`
 Payload struct{
  Settings json.RawMessage `json:"settings"`
  Global json.RawMessage `json:"global"`
 } `json:"payload"`
}
type keyContext struct{action,device,mode,last,state string; since time.Time}
type app struct{
 socket *socket
 uuid string
 controller *controller
 config settings
 keys [5]hotkey
 actions map[string]*keyContext
 timer uintptr
 rawAvailable bool
 settingsLoaded bool
 holdDown bool
 unlockUntil time.Time
 focus focusProbe
 desktop desktopStatus
 statusProbeAt time.Time
 statusProbes int
 sendError error
}
func(a *app)send(v any){if a.sendError==nil {a.sendError=a.socket.send(v)}}
func(a *app)emit(name,context string,payload any){
 m:=map[string]any{"event":name}
 if context!=""{m["context"]=context}
 if payload!=nil{m["payload"]=payload}
 a.send(m)
}
func(a *app)report(context string,err error){
 if err==nil{return}
 log.Print(err)
 a.emit("logMessage","",map[string]string{"message":err.Error()})
 if context!=""{a.emit("showAlert",context,nil)}
}
func registerKeys(keys [5]hotkey,rawAvailable bool)([5]hotkey,error){
 var installed [5]hotkey
 for i,h:=range keys{
  if i==1&&(rawAvailable||h.key==0){installed[i]=h;continue}
  if h.key==0{continue}
  r,_,err:=registerHotkey.Call(0,uintptr(i+1),h.mods|0x4000,h.key)
  if r==0{return installed,fmt.Errorf("hotkey %d unavailable: %v",i+1,err)}
  installed[i]=h
 }
 return installed,nil
}
func unregisterKeys(keys [5]hotkey,rawAvailable bool){
 for i,h:=range keys{if (i!=1||!rawAvailable)&&h.key!=0{unregisterHotkey.Call(0,uintptr(i+1))}}
}
func(a *app)applyConfig(cfg settings)error{
 keys,err:=cfg.keys();if err!=nil{return err}
 if !cfg.FocusHandoff{a.focus.cancel()}
 if keys==a.keys{a.config=cfg;return nil}
 a.unlockUntil=time.Time{};a.focus.cancel()
 if a.controller.holds["keyboard"]{if err=a.controller.hold("keyboard",false,time.Now());err!=nil{return err}}
 old:=a.keys
 unregisterKeys(old,a.rawAvailable)
 installed,err:=registerKeys(keys,a.rawAvailable)
 if err!=nil{
  unregisterKeys(installed,a.rawAvailable)
  restored,restoreErr:=registerKeys(old,a.rawAvailable)
  a.keys=restored
  if restoreErr!=nil{return fmt.Errorf("%v; previous hotkeys could not all be restored: %v",err,restoreErr)}
  return err
 }
 a.keys=installed;a.config=cfg;a.holdDown=hotkeyDown(keys[1])
 return nil
}
// Stream Deck stores the draft alongside the last confirmed settings. A draft
// is only promoted after parsing and installing its shortcuts successfully.
func(a *app)receiveGlobalSettings(raw json.RawMessage){
 if len(raw)==0{return}
 cfg,request,err:=decodeGlobalSettings(raw)
 if err!=nil{a.report("",err);return}
 // Own confirmation events must not re-install an older configuration.
 if a.settingsLoaded&&request.SaveRequest==""&&request.SaveAck!=""{return}
 if !a.settingsLoaded||request.SaveRequest==""{
  a.settingsLoaded=true
  a.report("",a.applyConfig(cfg))
 }
 if request.SaveRequest==""{return}
 next,err:=decodeSettings(request.Draft)
 if err==nil&&!a.rawAvailable{if k,keyErr:=next.keys();keyErr==nil&&k[1].mods!=0&&k[1].key==0{err=fmt.Errorf("Modifier-only Timed unlock is unavailable: Raw Input could not start")}}
 if err==nil{err=a.applyConfig(next)}
 result:=globalSettingsReply(a.config,request.SaveRequest,err)
 a.emit("setGlobalSettings",a.uuid,result)
 if err!=nil{a.report("",err)}
}
func modeFor(action string,raw json.RawMessage)string{
 var s struct{Mode string `json:"mode"`}
 _=json.Unmarshal(raw,&s)
 if action==cursorAction&&s.Mode=="hold"{return "hold"}
 if action==cursorAction&&s.Mode=="timed"{return "timed"}
 if action==taskbarAction&&s.Mode=="flash"{return "flash"}
 return "toggle"
}
// Sample desktop state after window events or explicit actions. Do not query
// window state for every raw keyboard message.
func(a *app)updateDesktop(now time.Time, probe bool){
 next:= (nativeDesktop{}).status()
 if next!=a.desktop{log.Printf("Desktop status: fullscreen=%t exclusiveD3D=%t confined=%t",next.fullscreen,next.exclusiveHint,next.confined)}
 a.desktop=next
 if probe{a.statusProbes=2;a.statusProbeAt=now.Add(50*time.Millisecond)}
}

// Keep the timer alive only while a lock, deadline, diagnostic sample or animation needs it.
// Keyboard input is handled separately by Windows messages.
func(a *app)refresh(now time.Time){
 active:=!a.unlockUntil.IsZero()||a.controller.wantLock()||a.controller.owned!=nil||!a.controller.flashUntil.IsZero()||!a.statusProbeAt.IsZero()
 for id,k:=range a.actions {
  action,state:="cursor","pass"
  if k.action==cursorAction {
   state=a.desktop.cursorState(a.controller.wantLock(),a.controller.owned!=nil)
  }else{
   action,state="taskbar","visible"
   if len(a.controller.hidden)>0{state="hidden"}
   if !a.controller.flashUntil.IsZero(){state="flash"}
  }
  if k.state!=state{k.state=state;k.since=now}
  phase:=int(now.Sub(k.since)/(70*time.Millisecond))
  if phase>3{phase=3}
  if phase<3{active=true}
  full:=action=="cursor"&&a.desktop.fullscreen
  d3d:=full&&a.desktop.exclusiveHint
  frame:=fmt.Sprintf("%s:%s:%d:%t:%t",action,state,phase,full,d3d)
  if k.last!=frame{
   k.last=frame
   a.emit("setImage",id,map[string]any{"image":desktopIcon(action,state,phase,full,d3d),"target":0})
  }
 }
 if active&&a.timer==0{
  a.timer,_,_=setTimer.Call(0,0,70,0)
 }else if !active&&a.timer!=0{killTimer.Call(0,a.timer);a.timer=0}
}
func(a *app)invoke(index int,context string,now time.Time){
 var err error
 switch index {
 case 1:
  a.unlockUntil=time.Time{};a.focus.cancel();delete(a.controller.holds,"keyboard");err=a.controller.toggle(now)
 case 2:
  // Reset the deadline on each press. The key does not need to stay down.
  if a.controller.base {
   fresh:=a.unlockUntil.IsZero()
   a.unlockUntil=now.Add(time.Duration(a.config.UnlockSeconds*float64(time.Second)))
   err=a.controller.hold("keyboard",true,now)
   if err==nil&&fresh&&a.config.FocusHandoff{a.focus.begin(nativeDesktop{},now);if a.focus.origin==0{log.Print("Focus handoff skipped: primary fullscreen window not detected")}}
  }
 case 3:err=a.controller.toggleBars()
 case 4:err=a.controller.flash(now,time.Duration(a.config.FlashSeconds*float64(time.Second)))
 case 5:a.unlockUntil=time.Time{};a.focus.cancel();err=a.controller.reset()
 }
 a.report(context,err)
 if index==1||index==2||index==5{a.updateDesktop(now,true)}
}
func(a *app)onEvent(e event,now time.Time){
 switch e.Event{
 case "willAppear":
  if e.Action!=cursorAction&&e.Action!=taskbarAction{return}
  a.actions[e.Context]=&keyContext{action:e.Action,device:e.Device,mode:modeFor(e.Action,e.Payload.Settings)}
 case "willDisappear":
  if a.controller.holds[e.Context]{a.report(e.Context,a.controller.hold(e.Context,false,now))};delete(a.actions,e.Context)
 case "deviceDidDisconnect":
  for id,k:=range a.actions{if k.device==e.Device{if a.controller.holds[id]{a.report("",a.controller.hold(id,false,now))};delete(a.actions,id)}}
 case "didReceiveSettings":
  if k:=a.actions[e.Context];k!=nil{
   next:=modeFor(k.action,e.Payload.Settings)
   if k.mode!=next{a.report(e.Context,a.controller.hold(e.Context,false,now));k.mode=next}
  }
 case "keyDown":
  k:=a.actions[e.Context]
  if k==nil&&(e.Action==cursorAction||e.Action==taskbarAction){
   // On a profile/device reconnect, a key event may precede willAppear.
   k=&keyContext{action:e.Action,device:e.Device,mode:modeFor(e.Action,e.Payload.Settings)};a.actions[e.Context]=k
  }
  if k==nil{return}
  if k.action==cursorAction {
   if k.mode=="hold"{a.report(e.Context,a.controller.hold(e.Context,true,now))}else if k.mode=="timed"{a.invoke(2,e.Context,now)}else{a.invoke(1,e.Context,now)}
  }else if k.mode=="flash"{a.invoke(4,e.Context,now)}else{a.invoke(3,e.Context,now)}
 case "keyUp":
  if a.controller.holds[e.Context]{a.report(e.Context,a.controller.hold(e.Context,false,now))}
 case "didReceiveGlobalSettings":
  a.receiveGlobalSettings(e.Payload.Settings)
 case "sendToPlugin":
  if len(e.Payload.Global)>0{
   cfg:=defaults()
   err:=json.Unmarshal(e.Payload.Global,&cfg)
   if err==nil{err=a.applyConfig(cfg)}
   status:="Saved"
   if err!=nil{status=err.Error();a.report(e.Context,err)}else{a.emit("setGlobalSettings",a.uuid,cfg)}
   a.send(map[string]any{"event":"sendToPropertyInspector","action":e.Action,"context":e.Context,"payload":map[string]string{"status":status}})
  }
 case "systemDidWakeUp":a.unlockUntil=time.Time{};a.focus.cancel();a.report("",a.controller.reset())
 }
}
func(a *app)run(registration string)error{
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 raw,rawErr:=openRawInput()
 a.rawAvailable=rawErr==nil
 if a.rawAvailable{defer closeRawInput(raw)}
 var m message
 peekMessage.Call(uintptr(unsafe.Pointer(&m)),0,0,0,0)
 thread,_,_:=threadID.Call()
 var watch desktopWatch
 defer watch.close()
 if err:=watch.start(thread);err!=nil{log.Print(err)}
 defer func(){
  if a.timer!=0{killTimer.Call(0,a.timer)}
  unregisterKeys(a.keys,a.rawAvailable)
  a.controller.reset()
 }()
 a.send(map[string]string{"event":registration,"uuid":a.uuid})
 if a.sendError!=nil{return a.sendError}
 log.Print("Stream Deck registration sent")
 if rawErr!=nil{a.report("",fmt.Errorf("Raw Input unavailable; standard shortcuts and hardware buttons remain active: %w",rawErr))}
 a.report("",a.applyConfig(defaults()))
 a.emit("getGlobalSettings",a.uuid,nil)
 a.updateDesktop(time.Now(),false)
 a.refresh(time.Now())
 // Network reads run off-thread. The message loop remains the sole owner
 // of the controller, action contexts and hotkey configuration.
 events:=make(chan event,64)
 receiveError:=make(chan error,1)
 done:=make(chan struct{});defer close(done)
 go func(){
  defer func(){close(events);postMessage.Call(thread,wmSocket,0,0)}()
  for{e,err:=a.socket.read();if err!=nil{receiveError<-err;return};select{case events<-e:case <-done:return};postMessage.Call(thread,wmSocket,0,0)}
 }()
 for a.sendError==nil{
  r,_,e:=getMessage.Call(uintptr(unsafe.Pointer(&m)),0,0,0)
  if int32(r)==-1{return e}
  if r==0{return nil}
  now:=time.Now()
  switch m.Message{
  case wmDesktop:
   watch.queued=false
   if err:=watch.rebind();err!=nil{log.Print(err)}
   a.updateDesktop(now,false)
  case wmSocket:
   drain:
   for{
    select{
    case ev,ok:=<-events:if !ok{select{case err:=<-receiveError:return err;default:return nil}};a.onEvent(ev,now);switch ev.Event{case "keyDown","keyUp","willDisappear","deviceDidDisconnect","systemDidWakeUp","didReceiveSettings":a.updateDesktop(now,true);case "willAppear":a.updateDesktop(now,false)}
    default:break drain
    }
   }
  case 0x0312:
   if m.WParam>=1&&m.WParam<=5&&(m.WParam!=2||!a.rawAvailable)&&a.keys[m.WParam-1].key!=0{a.invoke(int(m.WParam),"",now)}
  case 0x00ff:
   key,ok:=readRawKeyboard(m.LParam)
   if a.rawAvailable&&ok&&relevantHoldKey(a.keys[1],key.VKey){
    down:=hotkeyDown(a.keys[1])
    if down!=a.holdDown{a.holdDown=down;if down{a.invoke(2,"",now)}}
   }
   user32.NewProc("DefWindowProcW").Call(m.Hwnd,uintptr(m.Message),m.WParam,m.LParam)
  case 0x0113:
   if !a.unlockUntil.IsZero()&&!now.Before(a.unlockUntil){a.unlockUntil=time.Time{};a.focus.cancel();a.report("",a.controller.hold("keyboard",false,now));a.updateDesktop(now,true)}
   if !a.unlockUntil.IsZero()&&a.config.FocusHandoff{pending:=a.focus.origin!=0;attempt,err:=a.focus.check(nativeDesktop{},now);if attempt&&err==nil{log.Print("Requested fullscreen focus handoff to secondary display")};if pending&&a.focus.origin==0&&!attempt&&err==nil{log.Print("Focus handoff skipped: clip cleared or foreground changed")};a.report("",err)}
   a.report("",a.controller.tick(now))
   if !a.statusProbeAt.IsZero()&&!now.Before(a.statusProbeAt){
    a.updateDesktop(now,false);a.statusProbes--
    if a.statusProbes>0{a.statusProbeAt=now.Add(150*time.Millisecond)}else{a.statusProbeAt=time.Time{}}
   }
  }
  a.refresh(now)
 }
 return a.sendError
}
func main(){
 setupStartupLog()
 if err:=start();err!=nil{log.Print("FreeCursor stopped: ",err);os.Exit(1)}
}
func start()error{
 port:=flag.Int("port",0,"Stream Deck WebSocket port")
 uuid:=flag.String("pluginUUID","","registration UUID")
 register:=flag.String("registerEvent","","registration event")
 flag.String("info","","Stream Deck registration info")
 recoverDesktop:=flag.Bool("recover",false,"release cursor and restore Explorer taskbars")
 flag.Parse()
 h,err:=instanceMutex();if err!=nil{return err}
 defer closeHandle.Call(h)
 if err:=initDPI();err!=nil{return err}
 d:=nativeDesktop{}
 if *recoverDesktop{
  _=d.clip(nil)
  for b:=range d.bars(){d.show(b,true)}
  return nil
 }
 if *port<=0||*port>65535||*uuid==""||*register==""{return fmt.Errorf("missing Stream Deck launch arguments")}
 log.Print("FreeCursor 1.0.8 starting")
 s,err:=connectWithRetry(*port);if err!=nil{return err}
 defer s.close()
 a:=app{socket:s,uuid:*uuid,controller:newController(d),config:defaults(),actions:map[string]*keyContext{}}
 return a.run(*register)
}
