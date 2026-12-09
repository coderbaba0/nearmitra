'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const vm=require('node:vm'),fs=require('node:fs');
const rev='a'.repeat(64),other='b'.repeat(64);
const row=id=>({id,peer_id:'a',mine:true,text:'saved '+id,status:'Sent'});
const wire=(rows,offset,total,extra={})=>({chat_revision:rev,chat_page:{version:1,status:'page',revision:rev,offset,next_offset:offset+rows.length,total,rows},...extra});
const unchanged=()=>({chat_revision:rev,chat_page:{version:1,status:'unchanged',revision:rev,rows:null}});
function browser(replies){
 const calls=[],writes=[],counts={merge:0,wan:0},nodes={},toasts=[];
 const routing=require('./chat-routing.js');let clock=0;
 const ctx={console,NearMitraChat:{...routing,merge(...args){counts.merge++;return routing.merge(...args)}},
  NearMitraCall:require('./nearby-call.js'),NearMitraAudioCapture:require('./audio-capture.js'),NearMitraTransfers:require('./chat-transfers.js'),
  localStorage:{getItem:()=>null,setItem:(key,value)=>writes.push({key,value})},
  document:{addEventListener(){},getElementById:id=>nodes[id]||null,querySelectorAll:()=>[],visibilityState:'hidden'},window:{addEventListener(){}},
  performance:{now:()=>clock},setInterval:()=>0,clearInterval(){},setTimeout,clearTimeout,URL,Blob,FormData,File,ArrayBuffer,Uint8Array,AbortSignal,
  crypto:require('node:crypto').webcrypto,confirm:()=>true,captureToast:message=>toasts.push(message),countWan:()=>counts.wan++,
  fetch:async(url,options)=>{calls.push(url);const response=replies.shift();if(response===undefined)throw Error('unexpected fetch '+url);return typeof response==='function'?response(url,options):new Response(JSON.stringify(response));}};
 vm.createContext(ctx);vm.runInContext(fs.readFileSync(__dirname+'/history-pages.js','utf8'),ctx);vm.runInContext(fs.readFileSync(__dirname+'/app.js','utf8'),ctx);
 vm.runInContext(`actualChatRenderer=renderChatMessages;showToast=captureToast;renderChatMessages=()=>{};updateDetailViewForPeer=()=>{};renderWirelessAudio=()=>{};renderPeerTyping=()=>{};renderTransfers=()=>{};syncIncomingIndicators=()=>{};populateCctvPeerSelect=()=>{};populateAudioPeerSelect=()=>{};renderMasterList=()=>{};fetchWanState=countWan;
 appState.activePeer={id:'a',ip:'192.0.2.1'};appState.peers=[appState.activePeer];appState.messages=[];`,ctx);
 return {ctx,calls,writes,counts,nodes,toasts,replies,clock:value=>{clock=value},run:code=>vm.runInContext(code,ctx),poll:()=>vm.runInContext('fetchState()',ctx),messages:()=>JSON.parse(vm.runInContext('JSON.stringify(appState.messages)',ctx)),chatWrites:()=>writes.filter(w=>w.key==='nearmitra_persisted_chat').length};
}
test('actual UI assembles pages once, keeps other state live and skips unchanged merge',async()=>{
 let complete;const rows=[row('one'),row('two')];
 const e=browser([wire(rows.slice(0,1),0,2,{typing_peers:['a'],transfers:[{ID:'progress'}]}),()=>new Promise(resolve=>complete=resolve),unchanged()]);
 e.run(`appState.messages=[{id:'old',peer_id:'a',mine:true,text:'old',status:'Sent',_serverSynced:true},{id:'uncertain',peer_id:'a',mine:true,status:'Delivery uncertain'},{id:'pending',peer_id:'a',mine:true,status:'Sending',attachment:{progress:37}}]`);
 const pending=e.poll();while(!complete)await new Promise(resolve=>setTimeout(resolve,1));
 assert.equal(e.counts.merge,0);assert.equal(e.chatWrites(),0);assert.equal(e.run('appState.typingPeers[0]'),'a');assert.equal(e.run('appState.transfers[0].ID'),'progress');
 complete(new Response(JSON.stringify(wire(rows.slice(1),1,2))));await pending;
 assert.equal(e.counts.merge,1);assert.equal(e.chatWrites(),1);assert.equal(e.counts.wan,1);
 assert.equal(e.messages().some(m=>m.id==='old'),false);assert.equal(e.messages().some(m=>m.id==='pending'&&m.attachment.progress===37),true);assert.equal(e.messages().some(m=>m.id==='uncertain'),true);
 const before=e.messages();await e.poll();assert.equal(e.counts.merge,1);assert.equal(e.chatWrites(),1);assert.deepEqual(e.messages(),before);assert.equal(e.counts.wan,2);
});
test('revision race uses one legacy fallback, then backoff, then resumes pages',async()=>{
 const e=browser([wire([row('partial')],0,2),{chat_revision:other,chat_page:{version:1,status:'restart',revision:other,rows:null}},
  {chat_revision:rev,chat_messages:[row('complete')]},{chat_revision:rev,chat_history_unchanged:true},unchanged()]);
 await e.poll();assert.equal(e.calls.length,3);assert.equal(e.calls[2],'/api/state?chat_revision=');assert.equal(e.counts.merge,1);assert.deepEqual(e.messages().map(r=>r.id),['complete']);
 await e.poll();assert.equal(e.calls[3],'/api/state?chat_revision='+rev);e.clock(5001);await e.poll();assert.match(e.calls[4],/chat_page=1/);assert.equal(e.counts.merge,1);
});
test('old server and unloaded module keep existing full response behavior',async()=>{
 const e=browser([{chat_messages:[row('legacy')],chat_revision:rev},{chat_revision:rev,chat_history_unchanged:true}]);
 await e.poll();await e.poll();assert.equal(e.calls.length,2);assert.equal(e.calls[1],'/api/state?chat_revision='+rev);assert.equal(e.counts.merge,1);
 const unloaded=browser([{chat_messages:[],chat_revision:rev}]);unloaded.run('NearMitraHistoryPages=undefined');await unloaded.poll();assert.equal(unloaded.calls[0],'/api/state?chat_revision=');
});
test('clear during continuation cancels assembly and cannot revive rows or health',async()=>{
 let complete;const e=browser([wire([row('old')],0,2),()=>new Promise(resolve=>complete=resolve),{},wire([],0,0)]);
 e.run('appState.messages=[{id:"old",peer_id:"a",mine:true}]');const pending=e.poll();while(!complete)await new Promise(resolve=>setTimeout(resolve,1));
 await e.run('clearActivePeerChat()');complete(new Response(JSON.stringify(wire([row('late')],1,2,{chat_history_error:'old error'}))));await pending;
 assert.deepEqual(e.messages(),[]);assert.equal(e.run('!!appState.chatStorageError'),false);assert.equal(e.calls.length,3);await e.poll();assert.match(e.calls[3],/chat_page=1&chat_revision=$/);assert.deepEqual(e.messages(),[]);
});
test('failed clear and busy poll preserve current cursor without duplicate requests',async()=>{
 let complete;const e=browser([wire([row('saved')],0,1),()=>new Response('failed',{status:500}),()=>new Promise(resolve=>complete=resolve)]);
 await e.poll();await e.run('clearActivePeerChat()');const pending=e.poll();await e.poll();assert.equal(e.calls.length,3);assert.match(e.calls[2],new RegExp('chat_revision='+rev+'$'));
 complete(new Response(JSON.stringify(unchanged())));await pending;assert.equal(e.messages()[0].id,'saved');assert.equal(e.counts.merge,1);
});
test('storage health retains saved messages and clears acknowledgement until healthy',async()=>{
 const e=browser([wire([row('saved')],0,1),{chat_revision:rev,chat_history_error:'private',chat_history_limit_exceeded:true,chat_page:{version:1,status:'unavailable',revision:rev,rows:null}},wire([row('saved')],0,1)]);
 await e.poll();await e.poll();assert.equal(e.messages()[0].id,'saved');assert.equal(e.run('appState.chatStorageError'),true);assert.equal(e.run('appState.chatHistoryLimitExceeded'),true);assert.equal(e.counts.merge,1);
 assert.equal(e.toasts.some(t=>t.includes('private')),false);await e.poll();assert.match(e.calls.at(-1),/chat_revision=$/);assert.equal(e.run('appState.chatStorageError'),false);
});
test('invalid initial metadata cannot acknowledge history and healthy fallback clears warning',async()=>{
 const e=browser([{chat_revision:rev,chat_history_error:'private',chat_page:{version:999,status:'unavailable',revision:rev,rows:null}},
  {chat_messages:[row('healthy')],chat_revision:rev}]);
 await e.poll();assert.equal(e.calls.length,2);assert.equal(e.counts.merge,1);assert.equal(e.run('chatHistoryRevision'),rev);
 assert.equal(e.run('appState.chatStorageError'),false);assert.equal(e.messages()[0].id,'healthy');assert.equal(e.toasts.some(t=>t.includes('private')),false);
});
test('failed fallback and apply error never acknowledge pages or leave polling stuck',async()=>{
 for(const fail of [()=>{throw Error('offline')},()=>new Response('{'),()=>new Response('fail',{status:503})]){
  const e=browser([()=>new Response('failed',{status:503}),fail,{chat_messages:[],chat_revision:rev}]);await e.poll();assert.equal(e.run('chatHistoryRevision'),'');await e.poll();assert.equal(e.run('stateRequestPending'),false);assert.equal(e.counts.wan,2);
 }
 const e=browser([wire([row('saved')],0,1),{chat_messages:[],chat_revision:rev}]);e.run('renderMasterList=()=>{throw Error("apply failed")}');await e.poll();assert.equal(e.run('chatHistoryRevision'),'');assert.equal(e.run('stateRequestPending'),false);
});
test('incoming transfer renderer advances on unchanged page without history storage work',async()=>{
 const transfer={ID:'incoming',PeerID:'a',PeerIP:'192.0.2.1',Direction:'download',FileName:'box.txt',BytesTotal:100,BytesSent:20,Active:true};
 const e=browser([wire([row('saved')],0,1,{transfers:[transfer]}),{...unchanged(),transfers:[{...transfer,BytesSent:70}]}]);
 e.nodes.chatStream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.run('renderChatMessages=actualChatRenderer;syncNearbyAIConversation=()=>{}');await e.poll();assert.match(e.nodes.chatStream.innerHTML,/Receiving \(20%\)/);const writes=e.chatWrites();
 await e.poll();assert.match(e.nodes.chatStream.innerHTML,/Receiving \(70%\)/);assert.equal(e.counts.merge,1);assert.equal(e.chatWrites(),writes);
});
