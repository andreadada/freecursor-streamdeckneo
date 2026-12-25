package main

import (
 "fmt"
 "encoding/json"
 "strconv"
 "strings"
 "math"
)
type hotkey struct{mods,key uintptr}
type settings struct{
 CursorToggle string `json:"cursorToggle"`
 CursorHold string `json:"cursorHold"`
 TaskbarToggle string `json:"taskbarToggle"`
 TaskbarFlash string `json:"taskbarFlash"`
 Restore string `json:"restore"`
 UnlockSeconds float64 `json:"unlockSeconds"`
 FlashSeconds float64 `json:"flashSeconds"`
 FocusHandoff bool `json:"focusHandoff"`
}
func defaults()settings{return settings{"Ctrl+Shift+F9","Ctrl+Shift+F10","Ctrl+Shift+F11","Ctrl+Shift+F8","Ctrl+Shift+F7",3,2,false}}
func parseHotkey(value string)(hotkey,error){
 if strings.TrimSpace(value)==""{return hotkey{},nil}
 parts:=strings.Split(strings.ToUpper(value),"+")
 if len(parts)<2{return hotkey{},fmt.Errorf("use a modifier and a key")}
 var h hotkey
 for _,p:=range parts[:len(parts)-1]{
  m:=map[string]uintptr{"ALT":1,"CTRL":2,"SHIFT":4,"WIN":8}[strings.TrimSpace(p)]
  if m==0 || h.mods&m!=0{return hotkey{},fmt.Errorf("invalid modifier in %s",value)}
  h.mods|=m
 }
 key:=strings.TrimSpace(parts[len(parts)-1])
 if m:=map[string]uintptr{"ALT":1,"CTRL":2,"SHIFT":4,"WIN":8}[key];m!=0 {
  if h.mods&m!=0{return hotkey{},fmt.Errorf("duplicate modifier")};h.mods|=m;return h,nil
 }
 if len(key)==1 && ((key[0]>='A'&&key[0]<='Z')||(key[0]>='0'&&key[0]<='9')){h.key=uintptr(key[0])
 }else if strings.HasPrefix(key,"F"){
  n,e:=strconv.Atoi(key[1:])
  if e!=nil || n<1 || n>24 || n==12{return hotkey{},fmt.Errorf("invalid function key %s",key)}
  h.key=uintptr(0x6f+n)
 }else{return hotkey{},fmt.Errorf("invalid key %s",key)}
 return h,nil
}
func(s settings)keys()([5]hotkey,error){
 var keys [5]hotkey
 seen:=map[hotkey]bool{}
 for i,v:=range []string{s.CursorToggle,s.CursorHold,s.TaskbarToggle,s.TaskbarFlash,s.Restore}{
  h,e:=parseHotkey(v);if e!=nil{return keys,e}
  if h.key==0&&h.mods!=0&&i!=1{return keys,fmt.Errorf("modifier-only shortcuts are supported for Cursor hold only")}
  if h!=(hotkey{})&&seen[h]{return keys,fmt.Errorf("duplicate hotkey")}
  seen[h]=true;keys[i]=h
 }
 if math.IsNaN(s.UnlockSeconds)||math.IsInf(s.UnlockSeconds,0)||s.UnlockSeconds<0.1||s.UnlockSeconds>30{return keys,fmt.Errorf("unlock duration must be 0.1–30 seconds")}
 if math.IsNaN(s.FlashSeconds)||math.IsInf(s.FlashSeconds,0)||s.FlashSeconds<0.1||s.FlashSeconds>30{return keys,fmt.Errorf("flash duration must be 0.1–30 seconds")}
 return keys,nil
}

// Global settings protocol: the root is the last accepted configuration, a
// draft is a request from the inspector, and saveAck confirms its outcome.
type globalSettingsRequest struct {
 SaveRequest string `json:"saveRequest"`
 SaveAck string `json:"saveAck"`
 Draft json.RawMessage `json:"draft"`
}
type globalSettingsResponse struct {
 settings
 SaveAck string `json:"saveAck"`
 SaveError string `json:"saveError,omitempty"`
}
func decodeSettings(raw json.RawMessage)(settings,error){
 cfg:=defaults()
 if len(raw)==0||strings.TrimSpace(string(raw))=="null"{return cfg,fmt.Errorf("missing settings")}
 err:=json.Unmarshal(raw,&cfg)
 return cfg,err
}
func decodeGlobalSettings(raw json.RawMessage)(settings,globalSettingsRequest,error){
 cfg,err:=decodeSettings(raw)
 var req globalSettingsRequest
 if err==nil{err=json.Unmarshal(raw,&req)}
 return cfg,req,err
}
func globalSettingsReply(cfg settings,id string,err error)globalSettingsResponse{
 response:=globalSettingsResponse{settings:cfg,SaveAck:id}
 if err!=nil{response.SaveError=err.Error()}
 return response
}
