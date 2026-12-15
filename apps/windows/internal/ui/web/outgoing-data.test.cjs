'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');

function outgoingBrowser(fetcher) {
 const calls=[],toasts=[],saved=[];
 const context={console,NearMitraChat:require('./chat-routing.js'),NearMitraCall:require('./nearby-call.js'),NearMitraAudioCapture:require('./audio-capture.js'),
  localStorage:{getItem:()=>null,setItem:(key,value)=>saved.push({key,value})},
  document:{addEventListener(){},getElementById:()=>null,querySelectorAll:()=>[],visibilityState:'hidden'},
  window:{addEventListener(){}},performance:{now:()=>0},setInterval:()=>0,clearInterval(){},setTimeout,clearTimeout,
  Blob,FormData,File,ArrayBuffer,Uint8Array,URL,crypto:require('node:crypto').webcrypto,
  fetch:async(url,options)=>{calls.push({url,options});return fetcher(url,options)},captureToast:message=>toasts.push(message)};
 vm.createContext(context);vm.runInContext(fs.readFileSync(__dirname+'/app.js','utf8'),context);
 vm.runInContext(`renderChatMessages=()=>{};showToast=captureToast;
 appState.messages=[{id:'selected-id',peer_id:'selected-peer',peer_ip:'192.0.2.17',mine:true,text:'synthetic',status:'Queued'}];
 appState.wanState={internet_mode_enabled:true};
 resolveChatRoute=()=>({mode:'nearby',nearby:{ip:'192.0.2.17'},internet:{id:'selected-wan-peer'}});`,context);
 return {context,calls,toasts,saved,run:code=>vm.runInContext(code,context),messages:()=>JSON.parse(vm.runInContext('JSON.stringify(appState.messages)',context))};
}

test('actual LAN outbox treats HTTP500 and lost responses as uncertain without WAN fallback or repeat',async()=>{
 for(const failure of ['500','abort','connection lost']) {
  const e=outgoingBrowser(async()=>{
   if(failure==='500')return new Response('cancelled or completion uncertain',{status:500});
   if(failure==='abort')throw Object.assign(new Error('synthetic abort'),{name:'AbortError'});
   throw new TypeError('synthetic lost response');
  });
  let wan=0;e.context.wanSend=async()=>{wan++};e.run('sendWanChatMessage=wanSend');
  await e.run('flushChatOutbox()');await e.run('flushChatOutbox()');
  assert.equal(e.calls.length,1,failure);assert.equal(wan,0,failure);
  assert.equal(e.messages()[0].status,'Delivery uncertain',failure);
  assert.equal(JSON.parse(e.calls[0].options.body).id,'selected-id');
  assert.equal(JSON.parse(e.calls[0].options.body).peer_id,'selected-peer');
  assert.match(e.toasts[0],/could not be confirmed/);
 }
});

test('actual LAN outbox keeps received ordinary502 WAN fallback and successful result behavior',async()=>{
 const e=outgoingBrowser(async()=>new Response('ordinary dial failure',{status:502}));
 const targets=[];e.context.wanSend=async(...args)=>targets.push(args);e.run('sendWanChatMessage=wanSend');
 await e.run('flushChatOutbox()');await e.run('flushChatOutbox()');
 assert.equal(e.calls.length,1);assert.equal(targets.length,1);assert.equal(targets[0][0],'selected-wan-peer');
 assert.equal(targets[0][2],'selected-id');assert.equal(e.messages()[0].status,'Sent');
});
