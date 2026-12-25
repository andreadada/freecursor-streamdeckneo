package main

import (
 "log"
 "os"
 "path/filepath"
)

// Only lifecycle and error messages are logged; keyboard input is never logged.
func setupStartupLog(){
 root:=os.Getenv("LOCALAPPDATA")
 if root==""{return}
 dir:=filepath.Join(root,"FreeCursor")
 if err:=os.MkdirAll(dir,0700);err!=nil{return}
 path:=filepath.Join(dir,"startup.log")
 if info,err:=os.Stat(path);err==nil&&info.Size()>256*1024{
  _=os.Remove(filepath.Join(dir,"startup.previous.log"))
  _=os.Rename(path,filepath.Join(dir,"startup.previous.log"))
 }
 file,err:=os.OpenFile(path,os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600)
 if err==nil{log.SetOutput(file);log.SetFlags(log.LstdFlags|log.Lmicroseconds)}
}
