'use strict';
const {test} = require('node:test');
const assert = require('node:assert/strict');
const vm = require('node:vm');
const fs = require('node:fs');
const generic = 'Saved chat history is unavailable. Existing messages have been kept; restore the history file and restart NearMitra.';
const limited = 'Saved chat history exceeds the 32 MiB metadata limit. Existing saved data has been kept; review the history file and restart NearMitra.';
const hostile = '<img src=x onerror=PRIVATE_native_error()>';

function browser() {
 const calls = [], toasts = [], writes = [], nodes = {}, counts = {render:0};
 const context = vm.createContext({
  console, NearMitraChat:require('./chat-routing.js'), NearMitraCall:require('./nearby-call.js'), NearMitraAudioCapture:require('./audio-capture.js'),
  localStorage:{getItem:()=>null, setItem:(key,value)=>writes.push({key,value})},
  document:{addEventListener(){},getElementById:id=>nodes[id] || null,querySelectorAll:()=>[],visibilityState:'hidden'},window:{addEventListener(){}},
  performance:{now:()=>0},setInterval:()=>0,clearInterval(){},setTimeout,clearTimeout,URL,Blob,FormData,File,ArrayBuffer,Uint8Array,
  crypto:require('node:crypto').webcrypto,confirm:()=>true,
  fetch:async(url, options)=>{calls.push({url,options});return new Response('{}');},
  captureToast:message=>toasts.push(message),captureRender:()=>counts.render++
 });
 vm.runInContext(fs.readFileSync(__dirname+'/app.js','utf8'),context);
 vm.runInContext(`actualChatRenderer=renderChatMessages;showToast=captureToast;renderChatMessages=captureRender;updateDetailViewForPeer=()=>{};renderWirelessAudio=()=>{};renderPeerTyping=()=>{};renderTransfers=()=>{};syncIncomingIndicators=()=>{};populateCctvPeerSelect=()=>{};populateAudioPeerSelect=()=>{};renderMasterList=()=>{};
 appState.activePeer={id:'a',ip:'192.0.2.1'};appState.peers=[appState.activePeer];appState.messages=[{id:'saved',peer_id:'a',mine:true,text:'keep saved row',status:'Sent'}];`,context);
 return {context,calls,toasts,writes,nodes,counts,run:code=>vm.runInContext(code,context),apply(packet,generation){context.packet=packet;context.generation=generation;return vm.runInContext('updateUIFromState(packet,generation)',context);},
  messages:()=>JSON.parse(vm.runInContext('JSON.stringify(appState.messages)',context))};
}

test('typed current failure gives a fixed 32 MiB reason without rendering native text',()=>{
 const e=browser(), before=e.messages();
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});
 assert.deepEqual(e.toasts,[limited]);assert.equal(e.run('appState.chatStorageError'),true);assert.equal(e.run('appState.chatHistoryLimitExceeded'),true);assert.deepEqual(e.messages(),before);
 e.nodes.chatStream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.run('renderChatMessages=actualChatRenderer;syncNearbyAIConversation=()=>{};renderChatMessages()');
 assert.match(e.nodes.chatStream.innerHTML,/32 MiB metadata limit/);assert.match(e.nodes.chatStream.innerHTML,/saved data has been kept/);assert.match(e.nodes.chatStream.innerHTML,/last saved copy.*stale/);assert.ok(!e.nodes.chatStream.innerHTML.includes('PRIVATE_native_error'));
 assert.equal(e.writes.filter(x=>x.key==='nearmitra_persisted_chat').length,0);
});

for (const value of ['true',1,{},false,undefined]) {
 test('size limit flag requires strict true: '+String(value),()=>{
  const e=browser();e.apply({chat_history_error:hostile,chat_history_limit_exceeded:value});
  assert.deepEqual(e.toasts,[generic]);assert.equal(e.run('appState.chatStorageError'),true);assert.equal(e.run('appState.chatHistoryLimitExceeded'),false);
 });
}

test('a flag without failed health cannot assert or clear the current failure',()=>{
 const e=browser();e.apply({chat_history_limit_exceeded:true});assert.equal(!!e.run('appState.chatStorageError'),false);assert.equal(e.toasts.length,0);
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});
 for(const packet of [{chat_history_limit_exceeded:false},{chat_history_limit_exceeded:'true'},{chat_history_error:42,chat_history_limit_exceeded:true},{}])e.apply(packet);
 assert.equal(e.run('appState.chatStorageError'),true);assert.equal(e.run('appState.chatHistoryLimitExceeded'),true);assert.deepEqual(e.toasts,[limited]);
});

test('current generic and limit failures update the existing reason only when it changes',()=>{
 const e=browser();e.apply({chat_history_error:'unavailable'});const first=e.counts.render;
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});assert.equal(e.counts.render,first+1);
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});assert.equal(e.counts.render,first+1);
 e.apply({chat_history_error:'generic again'});assert.deepEqual(e.toasts,[generic,limited,generic]);assert.equal(e.run('appState.chatStorageError'),true);assert.equal(e.run('appState.chatHistoryLimitExceeded'),false);
});

test('healthy full and validated unchanged states clear the old size reason',()=>{
 for(const unchanged of [false,true]){
  const e=browser();e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});
  if(unchanged)e.run('packet={};updateUIFromState(packet,chatPollGeneration,true)');else e.apply({chat_messages:[],chat_history_limit_exceeded:true});
  assert.equal(e.run('appState.chatStorageError'),false);assert.equal(e.run('appState.chatHistoryLimitExceeded'),false);
 }
});

test('stale error/full responses cannot replace either health or the size reason',()=>{
 const e=browser();e.run('chatPollGeneration++');
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true},0);assert.equal(!!e.run('appState.chatStorageError'),false);assert.equal(e.toasts.length,0);
 e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});
 e.apply({chat_messages:[],chat_history_limit_exceeded:false},0);assert.equal(e.run('appState.chatStorageError'),true);assert.equal(e.run('appState.chatHistoryLimitExceeded'),true);assert.deepEqual(e.toasts,[limited]);
});

test('existing action guard gives the fixed limit notice and does not send anything',async()=>{
 const e=browser();e.apply({chat_history_error:hostile,chat_history_limit_exceeded:true});e.toasts.length=0;
 for(const action of ['sendChatMessage()','clearActivePeerChat()',"toggleMessageReaction('saved','x')"]){await e.run(action);}
 assert.deepEqual(e.toasts,[limited,limited,limited]);assert.equal(e.calls.length,0);
 await assert.rejects(e.run("sendWanChatMessage('a','test','id')"),error=>error.message===limited);assert.equal(e.calls.length,0);
});
