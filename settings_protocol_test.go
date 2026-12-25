package main

import (
 "encoding/json"
 "errors"
 "testing"
)

func TestGlobalSettingsDraft(t *testing.T) {
 raw:=json.RawMessage(`{"cursorHold":"Ctrl+Shift+F10","saveRequest":"req1","draft":{"cursorHold":"Ctrl+Alt","unlockSeconds":4}}`)
 old,req,err:=decodeGlobalSettings(raw);check(t,err)
 if old.CursorHold!="Ctrl+Shift+F10"||req.SaveRequest!="req1"{t.Fatal(old,req)}
 draft,err:=decodeSettings(req.Draft);check(t,err)
 _,err=draft.keys();check(t,err)
 if draft.CursorHold!="Ctrl+Alt"||draft.UnlockSeconds!=4||draft.FlashSeconds!=2{t.Fatal(draft)}
 reply,err:=json.Marshal(globalSettingsReply(draft,req.SaveRequest,nil));check(t,err)
 restored,ack,err:=decodeGlobalSettings(reply);check(t,err)
 if restored!=draft||ack.SaveAck!="req1"||ack.SaveRequest!=""{t.Fatal(string(reply))}
 reply,err=json.Marshal(globalSettingsReply(old,req.SaveRequest,errors.New("duplicate hotkey")));check(t,err)
 restored,ack,err=decodeGlobalSettings(reply);check(t,err)
 if restored!=old||ack.SaveAck!="req1"{t.Fatal(string(reply))}
 var result map[string]any
 check(t,json.Unmarshal(reply,&result))
 if result["saveError"]!="duplicate hotkey"{t.Fatal(result)}
}
