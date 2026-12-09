'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const vm=require('node:vm');
const fs=require('node:fs');
const revision='a'.repeat(64), nextRevision='b'.repeat(64);
const row={id:'saved',peer_id:'a',mine:true,text:'saved text',status:'Sent'};

function browser(replies){
 const calls=[],writes=[],toasts=[],nodes={},counts={merge:0,render:0};
 const routing=require('./chat-routing.js');
 const ctx={console,NearMitraChat:{...routing,merge(...args){counts.merge++;return routing.merge(...args)}},
  NearMitraCall:require('./nearby-call.js'),NearMitraAudioCapture:require('./audio-capture.js'),NearMitraTransfers:require('./chat-transfers.js'),
  localStorage:{getItem:()=>null,setItem:(key,value)=>writes.push({key,value})},
  document:{addEventListener(){},getElementById:id=>nodes[id]||null,querySelectorAll:()=>[],visibilityState:'hidden'},window:{addEventListener(){}},
  performance:{now:()=>0},setInterval:()=>0,clearInterval(){},setTimeout,clearTimeout,URL,Blob,FormData,File,ArrayBuffer,Uint8Array,
  crypto:require('node:crypto').webcrypto,confirm:()=>true,
  fetch:async(url,options)=>{calls.push(url);const response=replies.shift();return typeof response==='function'?response(url,options):new Response(JSON.stringify(response??{}));},
  captureToast:message=>toasts.push(message),chatRendered:()=>counts.render++};
 vm.createContext(ctx);vm.runInContext(fs.readFileSync(__dirname+'/app.js','utf8'),ctx);
 vm.runInContext(`actualChatRenderer=renderChatMessages;showToast=captureToast;renderChatMessages=chatRendered;updateDetailViewForPeer=()=>{};renderWirelessAudio=()=>{};renderPeerTyping=()=>{};renderTransfers=()=>{};syncIncomingIndicators=()=>{};populateCctvPeerSelect=()=>{};populateAudioPeerSelect=()=>{};renderMasterList=()=>{};fetchWanState=()=>{};
 appState.activePeer={id:'a',ip:'192.0.2.1'};appState.peers=[appState.activePeer];appState.messages=[];`,ctx);
 return {ctx,calls,writes,toasts,counts,nodes,chatWrites:()=>writes.filter(w=>w.key==='nearmitra_persisted_chat').length,run:code=>vm.runInContext(code,ctx),poll:()=>vm.runInContext('fetchState()',ctx),messages:()=>JSON.parse(vm.runInContext('JSON.stringify(appState.messages)',ctx))};
}

test('actual poll negotiates, applies a full cache, then skips unchanged chat work',async()=>{
 const e=browser([{chat_messages:[row],chat_revision:revision},{chat_revision:revision,chat_history_unchanged:true}]);
 await e.poll();assert.equal(e.calls[0],'/api/state?chat_revision=');
 const before={...e.counts,writes:e.chatWrites(),messages:e.messages()};
 await e.poll();assert.equal(e.calls[1],'/api/state?chat_revision='+revision);
 assert.equal(e.counts.merge,before.merge);assert.equal(e.counts.render,before.render+1);assert.equal(e.chatWrites(),before.writes);assert.deepEqual(e.messages(),before.messages);
});

test('unchanged saved cache keeps local pending, progress and uncertain messages',async()=>{
 const e=browser([{chat_messages:[row],chat_revision:revision},{chat_revision:revision,chat_history_unchanged:true}]);await e.poll();
 e.run(`appState.messages.push({id:'pending',peer_id:'a',mine:true,status:'Sending',attachment:{progress:37}},{id:'uncertain',peer_id:'a',mine:true,status:'Delivery uncertain'});`);
 const before=e.messages();await e.poll();assert.deepEqual(e.messages(),before);
});

test('changed revision applies new rows and legacy servers keep full polling',async()=>{
 const e=browser([{chat_messages:[row],chat_revision:revision},{chat_messages:[row,{...row,id:'next'}],chat_revision:nextRevision},{chat_messages:[row]},{}]);
 await e.poll();await e.poll();assert.equal(e.messages().some(m=>m.id==='next'),true);await e.poll();await e.poll();
 assert.equal(e.calls[2],'/api/state?chat_revision='+nextRevision);assert.equal(e.calls[3],'/api/state?chat_revision=');
 assert.equal(e.counts.merge,3);assert.equal(e.messages().some(m=>m.id==='next'),false);
});

test('storage health is shown on unchanged responses and a healthy retry refreshes',async()=>{
 const e=browser([{chat_messages:[row],chat_revision:revision},{chat_revision:revision,chat_history_unchanged:true,chat_history_error:'private diagnostic'},{chat_messages:[row],chat_revision:revision}]);
 await e.poll();const before=e.messages();await e.poll();assert.equal(e.run('appState.chatStorageError'),true);assert.deepEqual(e.messages(),before);assert.equal(e.toasts.length,1);
 await e.poll();assert.equal(e.calls[2],'/api/state?chat_revision=');assert.equal(e.run('appState.chatStorageError'),false);
});

test('unacknowledged and malformed unchanged responses force a full retry',async()=>{
 for(const bad of [{chat_revision:revision,chat_history_unchanged:true},{chat_revision:'invalid',chat_messages:[row]},{}]){
  const e=browser([bad,{}]);await e.poll();await e.poll();assert.equal(e.calls[1],'/api/state?chat_revision=');
 }
 const e=browser([{chat_revision:revision,chat_messages:[row]},{chat_revision:nextRevision,chat_history_unchanged:true},{}]);
 await e.poll();await e.poll();await e.poll();assert.equal(e.calls[2],'/api/state?chat_revision=');
});

test('successful clear invalidates cursor and a stale response cannot acknowledge it',async()=>{
 let complete;
 const e=browser([{chat_revision:revision,chat_messages:[row]},()=>new Promise(resolve=>complete=resolve),()=>new Response('{}'),{}]);
 await e.poll();const pending=e.poll();await e.run('clearActivePeerChat()');
 complete(new Response(JSON.stringify({chat_revision:nextRevision,chat_messages:[row]})));await pending;
 assert.deepEqual(e.messages(),[]);await e.poll();assert.equal(e.calls.at(-1),'/api/state?chat_revision=');
});

test('failed clear retains cursor while network and apply failures do not acknowledge a snapshot',async()=>{
 const e=browser([{chat_revision:revision,chat_messages:[row]},()=>new Response('failure',{status:500}),{chat_revision:revision,chat_history_unchanged:true}]);
 await e.poll();await e.run('clearActivePeerChat()');await e.poll();assert.equal(e.calls.at(-1),'/api/state?chat_revision='+revision);assert.equal(e.messages().length,1);
 for(const fail of [()=>{throw Error('offline')},()=>new Response('{'),()=>new Response('failed',{status:503})]){
  const e=browser([{chat_revision:revision,chat_messages:[row]},fail,{}]);await e.poll();await e.poll();await e.poll();assert.equal(e.calls[2],'/api/state?chat_revision=');
 }
 const throwing=browser([{chat_revision:revision,chat_messages:[row]},{}]);throwing.run("renderMasterList=()=>{throw Error('failed apply')}");await throwing.poll();throwing.run('renderMasterList=()=>{}');await throwing.poll();assert.equal(throwing.calls[1],'/api/state?chat_revision=');
});

test('actual renderer updates incoming transfer progress despite unchanged saved history',async()=>{
 const transfer={ID:'incoming',PeerID:'a',PeerIP:'192.0.2.1',Direction:'download',FileName:'box.txt',BytesTotal:100,BytesSent:20,Active:true};
 const e=browser([{chat_revision:revision,chat_messages:[row],transfers:[transfer]},{chat_revision:revision,chat_history_unchanged:true,transfers:[{...transfer,BytesSent:70}]}]);
 e.nodes.chatStream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.run('renderChatMessages=actualChatRenderer;syncNearbyAIConversation=()=>{}');
 await e.poll();assert.match(e.nodes.chatStream.innerHTML,/Receiving \(20%\)/);const writes=e.chatWrites();
 await e.poll();assert.match(e.nodes.chatStream.innerHTML,/Receiving \(70%\)/);assert.equal(e.chatWrites(),writes);assert.equal(e.counts.merge,1);
});

test('a changed empty snapshot removes saved LAN rows without retaining an old revision',async()=>{
 const e=browser([{chat_revision:revision,chat_messages:[row]},{chat_revision:nextRevision,chat_messages:[]},{chat_revision:nextRevision,chat_history_unchanged:true}]);
 await e.poll();await e.poll();assert.deepEqual(e.messages(),[]);await e.poll();assert.equal(e.calls[2],'/api/state?chat_revision='+nextRevision);assert.deepEqual(e.messages(),[]);
});

test('an ignored error payload is never acknowledged as applied history',async()=>{
 const e=browser([{chat_revision:revision,chat_messages:[row]},{chat_revision:nextRevision,chat_messages:[{...row,text:'ignored'}],chat_history_error:'unavailable'},{chat_revision:nextRevision,chat_history_unchanged:true},{}]);
 await e.poll();await e.poll();assert.equal(e.messages()[0].text,row.text);await e.poll();assert.equal(e.calls[2],'/api/state?chat_revision=');assert.equal(e.run('appState.chatStorageError'),true);
 await e.poll();assert.equal(e.calls[3],'/api/state?chat_revision=');
});

test('a stale unchanged reply after clear cannot revive history health or cursor',async()=>{
 let complete;
 const e=browser([{chat_revision:revision,chat_messages:[row]},()=>new Promise(resolve=>complete=resolve),()=>new Response('{}'),{}]);
 await e.poll();const pending=e.poll();await e.run('clearActivePeerChat()');
 complete(new Response(JSON.stringify({chat_revision:revision,chat_history_unchanged:true,chat_history_error:'old unavailable'})));await pending;
 assert.deepEqual(e.messages(),[]);assert.equal(!!e.run('appState.chatStorageError'),false);await e.poll();assert.equal(e.calls.at(-1),'/api/state?chat_revision=');
});

test('new page context requires full history even with previously persisted rows',async()=>{
 const e=browser([{chat_revision:revision,chat_history_unchanged:true},{}]);
 e.ctx.saved=[row];e.run('appState.messages=saved');await e.poll();await e.poll();
 assert.deepEqual(e.calls,['/api/state?chat_revision=','/api/state?chat_revision=']);assert.deepEqual(e.messages(),[row]);assert.equal(e.counts.merge,0);
});
