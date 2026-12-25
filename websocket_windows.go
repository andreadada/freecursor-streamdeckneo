//go:build windows

package main

import (
 "unsafe"
 "encoding/json"
 "fmt"
 "io"
 "log"
 "time"
 "syscall"
)

var winhttp=syscall.NewLazyDLL("winhttp.dll")
//go:uintptrescapes
func http(name string,args ...uintptr)(uintptr,error){
 r,_,e:=winhttp.NewProc(name).Call(args...)
 if r==0{return 0,fmt.Errorf("%s: %v",name,e)}
 return r,nil
}
func closeHTTP(h uintptr){if h!=0{winhttp.NewProc("WinHttpCloseHandle").Call(h)}}
type socket struct{session,connect,ws uintptr}
func openSocket(port int)(s *socket,err error){
 s=&socket{}
 // WinHTTP uses the direct localhost connection, never the system proxy.
 s.session,err=http("WinHttpOpen",uintptr(unsafe.Pointer(wide("FreeCursor"))),1,0,0,0)
 if err!=nil{return nil,err}
 original:=s
 defer func(){if err!=nil{original.close()}}()
 if _,err=http("WinHttpSetTimeouts",s.session,5000,5000,5000,5000);err!=nil{return nil,err}
 s.connect,err=http("WinHttpConnect",s.session,uintptr(unsafe.Pointer(wide("127.0.0.1"))),uintptr(port),0)
 if err!=nil{return nil,err}
 req,err:=http("WinHttpOpenRequest",s.connect,uintptr(unsafe.Pointer(wide("GET"))),uintptr(unsafe.Pointer(wide("/"))),0,0,0,0)
 if err!=nil{return nil,err}
 defer closeHTTP(req)
 if _,err=http("WinHttpSetOption",req,114,0,0);err!=nil{return nil,err}
 if _,err=http("WinHttpSendRequest",req,0,0,0,0,0,0);err!=nil{return nil,err}
 if _,err=http("WinHttpReceiveResponse",req,0);err!=nil{return nil,err}
 // Bound the handshake, then allow an idle WebSocket to wait indefinitely.
 if _,err=http("WinHttpSetTimeouts",req,5000,5000,5000,0);err!=nil{return nil,err}
 s.ws,err=http("WinHttpWebSocketCompleteUpgrade",req,0)
 if err!=nil{return nil,err}
 return s,nil
}
func connectWithRetry(port int)(*socket,error){
 var err error
 for attempt:=0;attempt<5;attempt++{
  var s *socket
  s,err=openSocket(port)
  if err==nil{return s,nil}
  log.Printf("Stream Deck connection attempt %d failed: %v",attempt+1,err)
  if attempt<4{time.Sleep(time.Duration(attempt+1)*500*time.Millisecond)}
 }
 return nil,fmt.Errorf("could not connect to Stream Deck: %w",err)
}
func(s *socket)close(){closeHTTP(s.ws);closeHTTP(s.connect);closeHTTP(s.session)}
func(s *socket)send(v any)error{
 data,err:=json.Marshal(v);if err!=nil{return err}
 r,_,_:=winhttp.NewProc("WinHttpWebSocketSend").Call(s.ws,2,uintptr(unsafe.Pointer(&data[0])),uintptr(len(data)))
 if r!=0{return fmt.Errorf("WebSocket send: %d",r)}
 return nil
}
func(s *socket)read()(event,error){
 var data []byte
 var buf [8192]byte
 for {
  var n,kind uint32
  r,_,_:=winhttp.NewProc("WinHttpWebSocketReceive").Call(s.ws,uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),uintptr(unsafe.Pointer(&n)),uintptr(unsafe.Pointer(&kind)))
  if r!=0{return event{},fmt.Errorf("WebSocket receive: %d",r)}
  if kind==4{return event{},io.EOF}
  if kind!=2 && kind!=3{return event{},fmt.Errorf("unexpected WebSocket message type %d",kind)}
  if n>uint32(len(buf)) || len(data)+int(n)>1024*1024{return event{},fmt.Errorf("oversized message")}
  data=append(data,buf[:n]...)
  if kind==2{
   var e event
   if err:=json.Unmarshal(data,&e);err!=nil{log.Print("Ignored malformed Stream Deck event");data=nil;continue}
   return e,nil
  }
 }
}
