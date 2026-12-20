'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),H=require('./legacy-navigation.js');
function storage(){let text=null;return {getItem:()=>text,setItem:(key,value)=>{assert.equal(key,H.KEY);text=value;},removeItem:()=>{text=null;}};}
test('handoff accepts only trusted navigation and inert bounded target data',()=>{const s=storage(),urls=[];H.open({page:'camera',focus:'camera',selection:{kind:'nearby',id:'peer',ip:'192.0.2.1',name:'Peer'}},{storage:s,location:{assign:url=>urls.push(url)},now:()=>100});assert.deepEqual(urls,['index.html?from_home=1']);assert.throws(()=>H.open({page:'https://evil.invalid'},{storage:s,now:()=>100}));assert.throws(()=>H.validate({version:1,page:'chat',focus:null,selection:null,at:100,url:'/api/send-file'},100));assert.throws(()=>H.validate({version:1,page:'chat',focus:null,selection:null,at:100},30101));});
test('exact current peer match restores selection then navigates without starting an operation',()=>{const s=storage();H.open({page:'camera',focus:'screen',selection:{kind:'nearby',id:'peer',ip:'192.0.2.1',name:'Peer'}},{storage:s,location:{assign(){}},now:()=>100});const events=[];const ports={storage:s,now:()=>101,ready:true,peers:[{id:'peer',ip:'192.0.2.1'}],selectPeer:id=>events.push(['select',id]),navigate:tab=>events.push(['view',tab]),focus:selector=>events.push(['focus',selector])};assert.equal(H.applyPending({...ports,ready:false}),false);assert.equal(H.applyPending(ports),true);assert.deepEqual(events,[['select','peer'],['view','cctv'],['focus','#btnCallScreen']]);assert.equal(H.applyPending(ports),false);});
test('changed IP, expired intent and poison never retarget or dispatch captures',()=>{const s=storage();H.open({page:'chat',selection:{kind:'nearby',id:'same-id',ip:'192.0.2.1',name:'Peer'}},{storage:s,location:{assign(){}},now:()=>100});let selected=0,warnings=0;H.applyPending({storage:s,now:()=>101,ready:true,peers:[{id:'same-id',ip:'192.0.2.2'}],selectPeer(){selected++;},navigate(){},notify(){warnings++;}});assert.equal(selected,0);assert.equal(warnings,1);let getters=0;const poison={};Object.defineProperty(poison,'version',{enumerable:true,get(){getters++;return 1;}});assert.throws(()=>H.validate(poison,100));assert.equal(getters,0);});

test('WAN chat handoff uses only the current trusted row and other pages never start a WAN chat connection',()=>{for(const page of ['chat','camera','audio','settings']){const s=storage(),events=[];H.open({page,selection:{kind:'wan',id:'wan',ip:'',name:'Old name'}},{storage:s,location:{assign(){}},now:()=>100});assert.equal(H.applyPending({storage:s,now:()=>101,ready:true,wanPeers:page==='chat'?[{id:'wan',name:'Current name',platform:'Android'}]:null,selectWanPeer:(...args)=>events.push(args),navigate:tab=>events.push(tab)}),true);assert.equal(events.length,page==='chat'?2:1);if(page==='chat')assert.deepEqual(events[0],['wan','Current name',undefined,'Android']);}});

test('media target handoff follows navigation and contains only an exact reported-online Nearby selection',()=>{
 for(const page of ['camera','audio']){
  const s=storage(),events=[];H.open({page,selection:{kind:'nearby',id:'peer-a',ip:'192.0.2.1',name:'Old display name'}},{storage:s,location:{assign(){}},now:()=>100});
  H.applyPending({storage:s,now:()=>101,ready:true,peers:[{id:'peer-a',ip:'192.0.2.1',is_online:true,secret:'must not pass'}],selectPeer:id=>events.push(['peer',id]),navigate:tab=>events.push(['navigate',tab]),selectMediaTarget:value=>{assert.equal(Object.isFrozen(value),true);assert.equal(Object.isFrozen(value.target),true);events.push(['target',value]);}});
  assert.deepEqual(events,[['peer','peer-a'],['navigate',page==='camera'?'cctv':'voice'],['target',{page,target:{id:'peer-a',ip:'192.0.2.1'}}]]);
 }
});
test('missing, offline, replacement, local/null and WAN handoffs explicitly clear the media target',()=>{
 for(const [selection,peers] of [
  [{kind:'nearby',id:'peer-a',ip:'192.0.2.1',name:'A'},[]],
  [{kind:'nearby',id:'peer-a',ip:'192.0.2.1',name:'A'},[{id:'peer-a',ip:'192.0.2.1',is_online:false}]],
  [{kind:'nearby',id:'peer-a',ip:'192.0.2.1',name:'A'},[{id:'replacement',ip:'192.0.2.1',is_online:true}]],
  [{kind:'nearby',id:'peer-a',ip:'192.0.2.1',name:'A'},[{id:'peer-a',ip:'192.0.2.2',is_online:true}]],
  [null,[{id:'peer-b',ip:'192.0.2.2',is_online:true}]],
  [{kind:'wan',id:'wan-a',ip:'',name:'WAN'},[]]
 ])for(const page of ['camera','audio']){
  const s=storage(),targets=[];H.open({page,selection},{storage:s,location:{assign(){}},now:()=>100});
  H.applyPending({storage:s,now:()=>101,ready:true,peers,selectPeer(){},navigate(){},selectMediaTarget:value=>targets.push(value)});
  assert.deepEqual(targets,[{page,target:null}]);
 }
});
test('non-media and expired handoffs never invoke the media target callback',()=>{
 for(const [page,at] of [['chat',101],['camera',30101]]){
  const s=storage();H.open({page},{storage:s,location:{assign(){}},now:()=>100});
  H.applyPending({storage:s,now:()=>at,ready:true,navigate(){},selectMediaTarget(){assert.fail('unexpected media target selection');}});
 }
});

// Run the actual legacy app helper and population functions against inert native
// selects. No HTML handlers execute, and all network/media/timer starts fail.
function mediaBrowser(){
 const fs=require('node:fs'),path=require('node:path'),vm=require('node:vm'),elements=new Map(),effects=[],toasts=[];
 function select(id){
  let options=[],value='';const listeners=new Set();
  const element={get options(){return options;},get firstChild(){return options[0]||null;},
   get value(){return value;},set value(next){value=options.some(option=>option.value===next)?next:'';},
   set innerHTML(html){options=[...html.matchAll(/<option value="([^"]*)"([^>]*)>([^<]*)<\/option>/g)].map(match=>({value:match[1],textContent:match[3],selected:/\bselected\b/.test(match[2])}));value=(options.find(option=>option.selected)||options[0])?.value||'';},
   insertBefore(option){options.unshift(option);},addEventListener(type,fn){assert.equal(type,'change');listeners.add(fn);},removeEventListener(type,fn){assert.equal(type,'change');listeners.delete(fn);},
   change(next,trusted=true){this.value=next;for(const listener of [...listeners])listener({isTrusted:trusted});},listeners};
  elements.set(id,element);return element;
 }
 const camera=select('cctvPeerSelect'),audio=select('audioPeerSelect');
 class InertProvider{}
 const context=vm.createContext({console,NearMitraCall:InertProvider,NearMitraAudioCapture:InertProvider,NearMitraChat:require('../chat-routing.js'),localStorage:{getItem:()=>null,setItem(){}},document:{addEventListener(){},getElementById:id=>elements.get(id)||null,querySelectorAll:()=>[],createElement:tag=>{assert.equal(tag,'option');return {value:'',textContent:''};}},window:{addEventListener(){}},performance:{now:()=>0},setTimeout:()=>0,clearTimeout(){},setInterval:()=>0,clearInterval(){},navigator:{mediaDevices:{getUserMedia(){effects.push('capture');assert.fail('media handoff must not capture');}}},fetch(){effects.push('request');assert.fail('media handoff must not request a provider');},captureToast:message=>toasts.push(message)});
 const source=fs.readFileSync(path.join(__dirname,'../app.js'),'utf8');vm.runInContext(source,context,{filename:'app.js'});
 vm.runInContext("showToast=captureToast;appState.peers=[{id:'peer-a',ip:'192.0.2.1',name:'A',is_online:true},{id:'peer-b',ip:'192.0.2.2',name:'B',is_online:true}];appState.lanDevices=[];appState.activePeer=appState.peers[1];populateCctvPeerSelect();populateAudioPeerSelect();",context);
 return {camera,audio,effects,toasts,source,run:code=>vm.runInContext(code,context)};
}
test('actual legacy media handoff selects exact target without change callbacks, capture or requests',()=>{
 const b=mediaBrowser();b.camera.value=b.audio.value='192.0.2.2';
 b.run("onCctvTargetPeerChanged=onAudioTargetPeerChanged=()=>{throw Error('handoff must not execute change handlers')};applyMediaHandoffTarget({page:'camera',target:{id:'peer-a',ip:'192.0.2.1'}});applyMediaHandoffTarget({page:'audio',target:{id:'peer-a',ip:'192.0.2.1'}});");
 assert.equal(b.camera.value,'192.0.2.1');assert.equal(b.audio.value,'192.0.2.1');assert.equal(b.run('getSelectedAudioTarget().id'),'peer-a');
 b.run('populateCctvPeerSelect();populateAudioPeerSelect()');assert.equal(b.camera.value,'192.0.2.1');assert.equal(b.audio.value,'192.0.2.1');assert.deepEqual(b.effects,[]);
 assert.match(b.source,/selectMediaTarget:applyMediaHandoffTarget/);
});
test('actual null handoff stays empty through population and prevents legacy call fallback',()=>{
 const b=mediaBrowser();b.run("applyMediaHandoffTarget({page:'camera',target:null});applyMediaHandoffTarget({page:'audio',target:null});populateCctvPeerSelect();populateAudioPeerSelect();startSelectedAudioAction('voice_call');");
 assert.equal(b.camera.value,'');assert.equal(b.audio.value,'');assert.equal(b.run('getSelectedAudioTarget()'),null);assert.match(b.audio.options[0].textContent,/Select a Nearby device/);assert.match(b.toasts.at(-1),/Select a Nearby device first/);assert.deepEqual(b.effects,[]);
});
test('actual handoff target loss or replacement clears both selectors instead of selecting another peer',()=>{
 for(const change of ["appState.peers[0].is_online=false", "appState.peers[0].id='replacement'", "appState.peers[0].ip='192.0.2.3'",'appState.peers.shift()']){
  const b=mediaBrowser();b.run("applyMediaHandoffTarget({page:'camera',target:{id:'peer-a',ip:'192.0.2.1'}});applyMediaHandoffTarget({page:'audio',target:{id:'peer-a',ip:'192.0.2.1'}});");
  b.run(change+";populateCctvPeerSelect();populateAudioPeerSelect();startSelectedAudioAction('voice_call');");
  assert.equal(b.camera.value,'');assert.equal(b.audio.value,'');assert.equal(b.run('getSelectedAudioTarget()'),null);assert.deepEqual(b.effects,[]);
 }
});
test('only an explicit trusted selector change releases the handoff fence; ordinary legacy choices remain',()=>{
 const b=mediaBrowser();b.run("applyMediaHandoffTarget({page:'camera',target:null});applyMediaHandoffTarget({page:'audio',target:null});");
 b.camera.change('192.0.2.2',false);b.audio.change('192.0.2.2',false);b.run('populateCctvPeerSelect();populateAudioPeerSelect()');assert.equal(b.camera.value,'');assert.equal(b.audio.value,'');
 b.camera.change('192.0.2.2');b.audio.change('192.0.2.2');b.run('populateCctvPeerSelect();populateAudioPeerSelect()');assert.equal(b.camera.value,'192.0.2.2');assert.equal(b.audio.value,'192.0.2.2');assert.equal(b.run('getSelectedAudioTarget().id'),'peer-b');assert.equal(b.camera.listeners.size,0);assert.equal(b.audio.listeners.size,0);assert.deepEqual(b.effects,[]);
 const normal=mediaBrowser();normal.camera.value=normal.audio.value='192.0.2.2';normal.run('populateCctvPeerSelect();populateAudioPeerSelect()');assert.equal(normal.camera.value,'192.0.2.2');assert.equal(normal.audio.value,'192.0.2.2');assert.deepEqual(normal.effects,[]);
});


test('Audio history is a fixed Recents Calls presentation handoff with no target or media dispatch',()=>{
 const storage=new Map(),calls=[],n=require('./legacy-navigation.js');storage.set(n.KEY,JSON.stringify({version:1,page:'audio',focus:'call-history',selection:null,at:100}));const store={getItem:key=>storage.get(key)??null,removeItem:key=>storage.delete(key)};
 assert.equal(n.applyPending({storage:store,now:()=>100,navigate:value=>calls.push(['navigate',value]),selectMediaTarget:value=>calls.push(['selection',value]),focus:value=>calls.push(['focus',value])}),true);assert.deepEqual(calls,[['navigate','recents'],['selection',{page:'audio',target:null}],['focus','#pillRecentsCalls']]);assert.equal(storage.size,0);
 for(const focus of ['video-call','local-mic','audio-output','audio-workflow','audio-settings','call-mute','call-camera','call-speaker','call-end'])assert.equal(n.validate({version:1,page:'audio',focus,selection:null,at:100},100).focus,focus);
 assert.throws(()=>n.validate({version:1,page:'audio',focus:'/api/audio/loopback',selection:null,at:100},100));
});
