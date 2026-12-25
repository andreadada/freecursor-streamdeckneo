const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
test('native auto-save, capture, stale acknowledgement and rejection', () => {
 const html=fs.readFileSync('com.andreadada.freecursor.sdPlugin/ui/settings.html','utf8');
 const elements={};const messages=[];
 for(const m of html.matchAll(/<(?:input|select|div|small) id="([^"]+)"([^>]*)>/g)){
  const callbacks={};
  elements[m[1]]={value:m[2].match(/value="([^"]*)"/)?.[1]||'',disabled:false,textContent:'',
    addEventListener:(name,fn)=>callbacks[name]=fn,emit:(name,event)=>callbacks[name]?.(event),blur(){},select(){},add(){},checkValidity(){return true;}};
 }
 let ws; class Socket {static OPEN=1;constructor(){this.readyState=1;ws=this;}send(message){messages.push(JSON.parse(message));}}
 const context={document:{getElementById:id=>elements[id]},window:{},WebSocket:Socket,Option:function(){},setTimeout:()=>1,clearTimeout(){}};
 vm.runInNewContext(html.split('<script>')[1].split('</script>')[0],context);
 context.window.connectElgatoStreamDeckSocket(1234,'pi-id','registerPropertyInspector','{}',JSON.stringify({context:'action-id',action:'com.andreadada.freecursor.cursor'}));
 ws.onopen();
 function receive(settings){ws.onmessage({data:JSON.stringify({event:'didReceiveGlobalSettings',payload:{settings}})});}
 receive({});
 const el=elements.cursorHold;
 const key=(key,ctrlKey,altKey)=>({key,ctrlKey,altKey,preventDefault(){},stopPropagation(){}});
 el.emit('focus');el.emit('keydown',key('Control',true,false));el.emit('keydown',key('Alt',true,true));
 assert.equal(messages.length,2,'no save before capture finishes');
 el.emit('keyup',key('Alt',true,false));
 let first=messages.at(-1);
 assert.equal(first.event,'setGlobalSettings');assert.equal(first.context,'pi-id');
 assert.equal(first.payload.draft.cursorHold,'Ctrl+Alt');
 elements.unlockSeconds.value='4';elements.unlockSeconds.emit('change');
 let second=messages.at(-1);
 assert.equal(second.payload.draft.unlockSeconds,4);
 receive({...first.payload.draft,saveAck:first.payload.saveRequest});
 assert.equal(elements.unlockSeconds.value,'4');
 receive({...second.payload.draft,saveAck:second.payload.saveRequest});
 assert.equal(elements.status.textContent,'Saved');
 el.emit('focus');el.emit('keydown',key('Backspace',false,false));
 let third=messages.at(-1);assert.equal(third.payload.draft.cursorHold,'');
 receive({...second.payload.draft,saveAck:third.payload.saveRequest,saveError:'Rejected'});
 assert.equal(elements.cursorHold.value,'Ctrl+Alt');assert.equal(elements.status.textContent,'Rejected');
 elements.focusHandoff.checked=true;elements.focusHandoff.emit('change');
 const fourth=messages.at(-1);assert.equal(fourth.payload.draft.focusHandoff,true);
 receive({...fourth.payload.draft,saveAck:fourth.payload.saveRequest});
 assert.equal(elements.focusHandoff.checked,true);assert.equal(elements.status.textContent,'Saved');
});
