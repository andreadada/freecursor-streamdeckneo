package main

import (
 "encoding/base64"
 "fmt"
)

func icon(action, state string, phase int) string {
 return desktopIcon(action,state,phase,false,false)
}

func desktopIcon(action, state string, phase int, fullscreen, exclusiveHint bool) string {
 opacity, dash, label, top, bottom := "1", "", "LOCK", "#f0ffff", "#37c7f5"
 if state=="pass" || state=="hidden" {
  opacity,dash,label,top,bottom="0.46",` stroke-dasharray="7 6"`,"PASS","#d4ecfa","#7095b2"
 }
 if state=="pending" {
  top,bottom="#fff1cd","#e6a84d"
 }
 if state=="blocked" {label,top,bottom="CLIP","#fff1cd","#e6a84d"}
 if action=="taskbar" {
  switch state {case "hidden":label="HIDDEN";case "flash":label="FLASH";default:label="VISIBLE"}
 }
 glow:=[]string{"0.28","0.16","0.08","0.0"}[phase]
 screen:=fmt.Sprintf(`<rect x="17" y="23" width="110" height="74" rx="14" fill="none" stroke="#38d7ff" stroke-width="12" opacity="%s"/><rect x="17" y="23" width="110" height="74" rx="14" fill="#10212e" fill-opacity=".26" stroke="url(#rim)" stroke-width="5"%s/><path d="M58 110H86M72 97V110" fill="none" stroke="url(#rim)" stroke-width="4" stroke-linecap="round"%s/>`,glow,dash,dash)
 if action=="taskbar" {
  screen=fmt.Sprintf(`<rect x="17" y="23" width="110" height="74" rx="14" fill="none" stroke="url(#rim)" stroke-width="4"/><path d="M31 80H113" stroke="#38d7ff" stroke-width="14" opacity="%s" stroke-linecap="round"/><path d="M31 80H113" stroke="url(#rim)" stroke-width="7" stroke-linecap="round"%s/>`,glow,dash)
 }
 badge:=""
 if action=="cursor"&&fullscreen {
  text:="FULL"
  if exclusiveHint {text="D3D"}
  badge=fmt.Sprintf(`<rect x="46" y="4" width="52" height="18" rx="8" fill="#be842e"/><text x="72" y="17" fill="#fff" text-anchor="middle" font-family="Arial,sans-serif" font-size="11" font-weight="700">%s</text>`,text)
 }
 svg:=fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="144" height="144" viewBox="0 0 144 144"><defs><linearGradient id="rim" x1="0" y1="0" x2="1" y2="1"><stop stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs><rect width="144" height="144" rx="22" fill="#080e17"/><g opacity="%s">%s<text x="72" y="130" fill="%s" text-anchor="middle" font-family="Arial,sans-serif" font-weight="600" font-size="12" letter-spacing="2">%s</text></g>%s</svg>`,top,bottom,opacity,screen,top,label,badge)
 return "data:image/svg+xml;base64,"+base64.StdEncoding.EncodeToString([]byte(svg))
}
