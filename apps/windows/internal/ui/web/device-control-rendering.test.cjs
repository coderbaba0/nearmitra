const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const vm=require('node:vm');
const source=fs.readFileSync(process.env.NEARMITRA_RENDER_SOURCE||path.join(__dirname,'app.js'),'utf8');
const markers=['data-nearby-select','data-lan-select','data-device-pin','data-trusted-revoke','data-wan-connect','data-wan-select','data-wan-unpair'];
const poison="candidate');window.unwantedDeviceEffect=1;//\"\\tail";

// Execute the shipped controller with inert DOM/network/media/timer providers.
// This double finds static markers only; it does not parse/evaluate HTML or
// establish a live-browser exploit, keyboard behavior or peer authentication.
function container(){
 let markup='',elements=[];
 return {
  get innerHTML(){return markup;},
  set innerHTML(value){
   markup=String(value);elements=[];
   for(const tag of markup.matchAll(/<([a-z][a-z0-9]*)\b([^>]*)>/gi)){
    const found=markers.filter(marker=>new RegExp('(?:^|\\s)'+marker+'(?=\\s|=|$)').test(tag[2]));
    if(found.length)elements.push({tagName:tag[1].toUpperCase(),markers:found,onclick:null});
   }
  },
  querySelectorAll(selector){
   const match=/^\[([a-z-]+)\]$/.exec(selector);
   assert.ok(match&&markers.includes(match[1]),'fixture must observe an explicit static control marker');
   return elements.filter(element=>element.markers.includes(match[1]));
  }
 };
}

function fixture({missing=false,realPin=false,realTrusted=false,realUnpair=false,responseOK=true,confirmations=[]}={}){
 const master=container(),trusted=container(),calls=[],requests=[],storage=[],toasts=[],effects=[],dialogs=[];
 const capture=(action,...args)=>calls.push({action,args});
 class InertProvider{}
 const context=vm.createContext({
  console,NearMitraCall:InertProvider,NearMitraAudioCapture:InertProvider,NearMitraChat:require('./chat-routing.js'),
  localStorage:{getItem:()=>null,setItem:(key,value)=>storage.push({key,value})},
  document:{addEventListener(){},getElementById:id=>missing?null:id==='masterItemsList'?master:id==='trustedDevicesContainer'?trusted:null,querySelectorAll:()=>[]},
  window:{addEventListener(){}},performance:{now:()=>0},
  setTimeout:()=>0,clearTimeout(){},setInterval:()=>0,clearInterval(){},
  navigator:{mediaDevices:{getUserMedia(){throw Error('fixture must not activate media');}}},
  confirm:message=>{dialogs.push(message);assert.ok(confirmations.length,'unexpected confirmation');return confirmations.shift();},
  captureAction:capture,captureToast:message=>toasts.push(message),captureEffect:effect=>effects.push(effect),
  fetch:async(url,options={})=>{
   requests.push({url,method:options.method,headers:JSON.parse(JSON.stringify(options.headers||{})),body:options.body?JSON.parse(options.body):undefined});
   assert.ok(realTrusted||realUnpair,'rendering/selection must not start a request');
   return {ok:responseOK,headers:{get:()=>null},json:async()=>({trusted_devices:[]})};
  }
 });
 vm.runInContext(source,context,{filename:'app.js'});
 vm.runInContext(`
  showToast=captureToast;
  resolveChatRoute=()=>({mode:'offline'});
  selectPeerByIdOrIP=id=>captureAction('nearby',id);
  selectLANDeviceByIP=ip=>captureAction('lan',ip);
  sendDirectWanPairRequest=(...args)=>captureAction('wan-connect',...args);
  selectWanPeerForChat=(...args)=>captureAction('wan-select',...args);
  closeWanWebRTC=()=>captureEffect('close-wan');
  fetchWanState=()=>captureEffect('wan-refresh');
  renderChatMessages=()=>captureEffect('render-chat');
  appState.filterSegment='other';appState.searchQuery='';appState.pinnedDevices=[];
 `,context);
 if(!realPin)vm.runInContext('togglePinDevice=(key,event)=>captureAction("pin",key);',context);
 if(!realTrusted)vm.runInContext('revokeTrustedDevice=id=>captureAction("trusted-revoke",id);',context);
 if(!realUnpair)vm.runInContext('unpairWanPeer=(id,name,event)=>captureAction("wan-unpair",id,name);',context);
 function state(values){context.fixtureState=values;vm.runInContext('Object.assign(appState,fixtureState);',context);}
 function renderMaster(values){state(values);vm.runInContext('renderMasterList()',context);}
 return {
  context,master,trusted,calls,requests,storage,toasts,effects,dialogs,state,
  nearby:peers=>renderMaster({connectionMode:'p2p',peers,lanDevices:[],activePeer:null,activeLANDevice:null}),
  lan:devices=>renderMaster({connectionMode:'lan',peers:[],lanDevices:devices,activePeer:null,activeLANDevice:null}),
  wan:(publicDevices=[],trustedDevices=[])=>renderMaster({connectionMode:'wan',peers:[],activePeer:null,wanState:{internet_mode_enabled:true,is_firebase_connected:true,is_presence_online:true,discovery_mode:'publicRadar',public_devices:publicDevices,trusted_devices:trustedDevices,pending_requests:[]}}),
  renderTrusted:values=>{context.fixtureTrusted=values;vm.runInContext('renderTrustedDevices(fixtureTrusted)',context);}
 };
}

function controls(node,marker){return node.querySelectorAll('['+marker+']');}
function action(node,marker,index=0){
 const found=controls(node,marker);
 assert.ok(found[index],`missing ${marker} at ${index}`);
 assert.equal(typeof found[index].onclick,'function','rendered operator control must have a bound callback');
 return found[index];
}
function assertNoDynamicInline(node){
 assert.doesNotMatch(node.innerHTML,/\bonclick\s*=\s*["'][^"']*(?:selectPeerByIdOrIP|selectLANDeviceByIP|togglePinDevice|revokeTrustedDevice|sendDirectWanPairRequest|selectWanPeerForChat|unpairWanPeer)\s*\(/i);
 assert.doesNotMatch(node.innerHTML,/<(?:img|script)\b/i,'display data must remain escaped');
}
async function click(target,parent){
 const event={stopped:false,prevented:false,stopCount:0,preventCount:0,stopPropagation(){this.stopped=true;this.stopCount++;},preventDefault(){this.prevented=true;this.preventCount++;}};
 const result=target.onclick(event);
 // DOM bubbling occurs synchronously, before a returned promise resolves.
 if(parent&&!event.stopped)parent.onclick(event);
 await result;
 for(let i=0;i<4;i++)await Promise.resolve();
 return event;
}

test('Nearby card and pin targets are captured data, including quotes and peer mutation',async()=>{
 const f=fixture();const peer={id:poison,ip:'',name:'<img src=x onerror=fail()>',is_online:false};
 f.nearby([peer]);assertNoDynamicInline(f.master);
 assert.equal(controls(f.master,'data-nearby-select').length,1);assert.equal(controls(f.master,'data-device-pin').length,1);
 assert.deepEqual(f.requests,[]);assert.deepEqual(f.calls,[]);
 const row=action(f.master,'data-nearby-select'),pin=action(f.master,'data-device-pin');
 peer.id='mutated-after-render';peer.ip='198.51.100.2';
 await click(row);await click(pin);
 assert.deepEqual(f.calls,[{action:'nearby',args:[poison]},{action:'pin',args:[poison]}]);
 assert.equal(vm.runInContext('window.unwantedDeviceEffect',f.context),undefined);
 assert.deepEqual(f.requests,[]);
});

test('LAN card and pin preserve exact address while hostname stays display text',async()=>{
 const f=fixture();const device={ip:poison,hostname:'<img src=x onerror=fail()>',device_type:'computer'};
 f.lan([device]);assertNoDynamicInline(f.master);
 const row=action(f.master,'data-lan-select'),pin=action(f.master,'data-device-pin');
 device.ip='198.51.100.3';
 await click(row);await click(pin);
 assert.deepEqual(f.calls,[{action:'lan',args:[poison]},{action:'pin',args:[poison]}]);
 assert.deepEqual(f.requests,[]);
});

test('actual pin handler persists once and prevents parent selection in Nearby and LAN',async()=>{
 for(const mode of ['nearby','lan']){
  const f=fixture({realPin:true});
  if(mode==='nearby')f.nearby([{id:'fixture-peer',ip:'198.51.100.4',name:'Fixture'}]);
  else f.lan([{ip:'198.51.100.4',hostname:'Fixture',device_type:'computer'}]);
  const rowMarker=mode==='nearby'?'data-nearby-select':'data-lan-select';
  const first=await click(action(f.master,'data-device-pin'),action(f.master,rowMarker));
  assert.equal(first.stopCount,1);assert.equal(first.preventCount,1);assert.deepEqual(f.calls,[]);
  assert.deepEqual(f.storage,[{key:'nearmitra_pinned_devices',value:'["198.51.100.4"]'}]);
  // Pinning re-renders the tree; the replacement control toggles once.
  const next=await click(action(f.master,'data-device-pin'),action(f.master,rowMarker));
  assert.equal(next.stopCount,1);assert.equal(next.preventCount,1);assert.equal(f.storage.length,2);
  assert.equal(f.storage[1].value,'[]');assert.deepEqual(f.requests,[]);assert.deepEqual(f.calls,[]);
 }
});

test('trusted-device revoke uses unchanged explicit settings path with the exact legacy identity',async()=>{
 const f=fixture({realTrusted:true});f.renderTrusted([poison]);assertNoDynamicInline(f.trusted);
 assert.deepEqual(f.requests,[]);const button=action(f.trusted,'data-trusted-revoke');
 assert.equal(button.tagName,'BUTTON');await click(button);
 assert.deepEqual(f.requests,[{url:'/api/streaming/trust-device',method:'POST',headers:{'Content-Type':'application/json'},body:{device_id:poison,action:'remove'}}]);
 assert.match(f.trusted.innerHTML,/No saved legacy device preferences/);
 assert.deepEqual(f.calls,[]);
});

test('WAN Connect retains exact primitive metadata and existing empty defaults without automatic pairing',async()=>{
 const f=fixture();const peer={id:poison,name:'Fixture "quoted" name',platform:"win'32",avatar_emoji:"🙂'\""};
 f.wan([peer,{id:'defaults',name:'Defaults'}]);assertNoDynamicInline(f.master);
 const first=action(f.master,'data-wan-connect'),second=action(f.master,'data-wan-connect',1);
 peer.id='replacement';peer.name='changed';peer.platform='changed';peer.avatar_emoji='changed';
 assert.deepEqual(f.calls,[]);assert.deepEqual(f.requests,[]);
 await click(first);await click(second);
 assert.deepEqual(f.calls,[{action:'wan-connect',args:[poison,'Fixture "quoted" name',"win'32","🙂'\""]},{action:'wan-connect',args:['defaults','Defaults','','']}]);
 assert.deepEqual(f.requests,[]);
});

test('WAN trusted selection retains metadata order and phone fallback independently of unpair',async()=>{
 const f=fixture();const peer={id:poison,name:'Fixture "friend"',platform:"desk'top",avatar_emoji:"🙂'\""};
 f.wan([],[peer,{id:'default-friend',name:'Defaults'}]);assertNoDynamicInline(f.master);
 const first=action(f.master,'data-wan-select'),second=action(f.master,'data-wan-select',1);
 assert.equal(controls(f.master,'data-wan-unpair').length,2);
 peer.id='replacement';peer.name='changed';
 await click(first);await click(second);
 assert.deepEqual(f.calls,[{action:'wan-select',args:[poison,'Fixture "friend"',"🙂'\"","desk'top"]},{action:'wan-select',args:['default-friend','Defaults','','phone']}]);
 assert.deepEqual(f.requests,[]);
});

test('actual WAN Unpair confirmation cancels without I/O, then approves one request without selecting parent',async()=>{
 const f=fixture({realUnpair:true,confirmations:[false,true]});
 const name='Fixture "friend"';f.wan([],[{id:poison,name}]);
 f.state({activePeer:{id:poison,is_wan:true}});
 const button=action(f.master,'data-wan-unpair'),row=action(f.master,'data-wan-select');
 assert.equal(button.tagName,'BUTTON');assert.deepEqual(f.requests,[]);
 const cancelled=await click(button,row);
 assert.equal(cancelled.stopCount,1);assert.equal(cancelled.preventCount,1);assert.deepEqual(f.requests,[]);assert.deepEqual(f.calls,[]);assert.deepEqual(f.effects,[]);
 const approved=await click(button,row);
 assert.equal(approved.stopCount,1);assert.equal(approved.preventCount,1);
 assert.deepEqual(f.requests,[{url:'/api/wan/trusted/remove',method:'POST',headers:{'Content-Type':'application/json'},body:{device_id:poison}}]);
 assert.deepEqual(f.calls,[]);assert.deepEqual(f.effects,['close-wan','render-chat','wan-refresh']);
 assert.equal(f.dialogs.length,2);assert.ok(f.dialogs.every(message=>message.includes(name)));
 assert.equal(vm.runInContext('appState.activePeer',f.context),null);
});

test('repeated renders bind replacements once; empty or missing containers cause no work',async()=>{
 const f=fixture();f.nearby([{id:'first',ip:'198.51.100.5',name:'Fixture'}]);
 const old=action(f.master,'data-nearby-select');
 f.nearby([{id:'second',ip:'198.51.100.6',name:'Fixture'}]);
 const current=action(f.master,'data-nearby-select');assert.notEqual(current,old);
 await click(current);assert.deepEqual(f.calls,[{action:'nearby',args:['second']}]);
 f.nearby([]);assert.equal(controls(f.master,'data-nearby-select').length,0);assert.equal(controls(f.master,'data-device-pin').length,0);
 f.lan([]);assert.equal(controls(f.master,'data-lan-select').length,0);
 f.renderTrusted([]);assert.equal(controls(f.trusted,'data-trusted-revoke').length,0);
 f.wan([],[]);for(const marker of ['data-wan-connect','data-wan-select','data-wan-unpair'])assert.equal(controls(f.master,marker).length,0);
 assert.deepEqual(f.requests,[]);assert.deepEqual(f.storage,[]);assert.equal(f.calls.length,1);
 const missing=fixture({missing:true});
 assert.doesNotThrow(()=>{missing.nearby([{id:'unused',name:'Fixture'}]);missing.lan([{ip:'198.51.100.7'}]);missing.renderTrusted(['unused']);missing.wan([{id:'unused'}],[{id:'unused'}]);});
 assert.deepEqual(missing.requests,[]);assert.deepEqual(missing.calls,[]);assert.deepEqual(missing.storage,[]);
});

// These additional cases cover low-trust text entering HTML, separately from
// executable attributes. Marker counts model structure, not HTML execution.
test('device text: real emoji, static router art and ASCII initials remain compatible',()=>{
 const f=fixture();
 f.context.fixtureEmoji='\u{1f642}';
 const emoji=vm.runInContext('renderAvatarCircle("Fixture",fixtureEmoji,true,false,"phone")',f.context);
 assert.match(emoji,/card-avatar-emoji/);assert.ok(emoji.includes('\u{1f642}'));
 const initials=vm.runInContext('renderAvatarCircle("Field Lab","",true,false,"computer")',f.context);
 assert.match(initials,/>FL<\/div>/);assert.doesNotMatch(initials,/card-avatar-emoji/);
 f.context.fixtureRouterAvatar='<button data-device-pin>forged</button>';
 const router=vm.runInContext('renderAvatarCircle("Gateway",fixtureRouterAvatar,false,true,"router")',f.context);
 assert.match(router,/<svg\b/);assert.match(router,/bg-purple/);assert.ok(!router.includes('data-device-pin'));
 assert.deepEqual(f.requests,[]);assert.deepEqual(f.calls,[]);assert.deepEqual(f.storage,[]);
});

test('device text: forged Nearby avatar cannot add selection or pin markers',async()=>{
 const f=fixture();
 const avatar='<button data-nearby-select onclick="fixtureEffect()">forged</button><button data-device-pin>pin</button>';
 f.nearby([{id:'nearby-target',ip:'198.51.100.61',name:'Fixture',avatar_emoji:avatar}]);
 assert.equal(controls(f.master,'data-nearby-select').length,1,'avatar must not add a selectable row');
 assert.equal(controls(f.master,'data-device-pin').length,1,'avatar must not shift the real pin binding');
 assert.match(f.master.innerHTML,/&lt;button data-nearby-select/);
 assert.doesNotMatch(f.master.innerHTML,/<button\s+data-nearby-select\b/);
 await click(action(f.master,'data-nearby-select'));await click(action(f.master,'data-device-pin'));
 assert.deepEqual(f.calls,[{action:'nearby',args:['nearby-target']},{action:'pin',args:['198.51.100.61']}]);
 // Replacing the subtree still yields one callback for the next actual row.
 f.nearby([{id:'replacement-target',ip:'198.51.100.62',name:'Fixture',avatar_emoji:avatar}]);
 assert.equal(controls(f.master,'data-nearby-select').length,1);
 await click(action(f.master,'data-nearby-select'));
 assert.deepEqual(f.calls.at(-1),{action:'nearby',args:['replacement-target']});
 assert.equal(f.calls.length,3);assert.deepEqual(f.requests,[]);assert.deepEqual(f.storage,[]);
});

test('device text: matched LAN avatar cannot add selectors or replace the selected address',async()=>{
 const f=fixture();
 const avatar='<button data-lan-select>forged</button><button data-device-pin>forged pin</button>';
 f.state({connectionMode:'lan',peers:[{id:'matched-peer',ip:'198.51.100.63',name:'Matched fixture',avatar_emoji:avatar}],lanDevices:[{ip:'198.51.100.63',hostname:'Host',device_type:'computer',avatar_emoji:'\u{1f642}'}]});
 vm.runInContext('renderMasterList()',f.context);
 assert.equal(controls(f.master,'data-lan-select').length,1,'matched peer avatar must stay text');
 assert.equal(controls(f.master,'data-device-pin').length,1);
 assert.match(f.master.innerHTML,/&lt;button data-lan-select/);
 await click(action(f.master,'data-lan-select'));await click(action(f.master,'data-device-pin'));
 assert.deepEqual(f.calls,[{action:'lan',args:['198.51.100.63']},{action:'pin',args:['198.51.100.63']}]);
 assert.deepEqual(f.requests,[]);assert.deepEqual(f.storage,[]);
});

test('device text: WAN public avatar cannot forge a Connect control or trigger pairing',async()=>{
 const f=fixture();const avatar='<button data-wan-connect>forged connect</button>';
 f.wan([{id:'public-target',name:'Fixture public',platform:'desktop',avatar_emoji:avatar}]);
 assert.equal(controls(f.master,'data-wan-connect').length,1,'avatar cannot shift the real Connect binding');
 assert.match(f.master.innerHTML,/&lt;button data-wan-connect/);
 assert.deepEqual(f.calls,[]);assert.deepEqual(f.requests,[]);
 await click(action(f.master,'data-wan-connect'));
 assert.deepEqual(f.calls,[{action:'wan-connect',args:['public-target','Fixture public','desktop',avatar]}]);
 assert.deepEqual(f.requests,[]);
});

test('device text: WAN trusted avatar cannot forge selection or unpair controls',async()=>{
 const f=fixture();const avatar='<button data-wan-select>forged select</button><button data-wan-unpair>forged unpair</button>';
 f.wan([],[{id:'trusted-target',name:'Fixture trusted',avatar_emoji:avatar}]);
 assert.equal(controls(f.master,'data-wan-select').length,1,'avatar cannot shift the real row binding');
 assert.equal(controls(f.master,'data-wan-unpair').length,1);
 assert.match(f.master.innerHTML,/&lt;button data-wan-select/);
 assert.deepEqual(f.calls,[]);assert.deepEqual(f.requests,[]);
 await click(action(f.master,'data-wan-select'));await click(action(f.master,'data-wan-unpair'));
 assert.deepEqual(f.calls,[{action:'wan-select',args:['trusted-target','Fixture trusted',avatar,'phone']},{action:'wan-unpair',args:['trusted-target','Fixture trusted']}]);
 assert.deepEqual(f.requests,[]);assert.deepEqual(f.storage,[]);
});

test('device text: address and port text stays escaped while exact targets and numeric defaults remain',async()=>{
 const address='198.51.100.64<img src=x onerror=fixtureEffect()>';
 const port='<button data-device-pin>forged port</button>';
 const f=fixture();
 // Force only the existing display branch, using an inert route projection.
 vm.runInContext('resolveChatRoute=()=>({mode:"nearby"});',f.context);
 f.nearby([{id:'',ip:address,name:'Fixture',is_online:true}]);
 assert.doesNotMatch(f.master.innerHTML,/<img\b/i,'Nearby route address must be display text');
 assert.match(f.master.innerHTML,/198\.51\.100\.64&lt;img/);
 await click(action(f.master,'data-nearby-select'));
 assert.deepEqual(f.calls,[{action:'nearby',args:[address]}]);
 f.lan([{ip:address,hostname:'Fixture LAN',device_type:'computer',open_ports:[port]}]);
 assert.doesNotMatch(f.master.innerHTML,/<img\b/i,'LAN address must be display text');
 assert.equal(controls(f.master,'data-device-pin').length,1,'port text must not add a real pin button');
 assert.match(f.master.innerHTML,/TCP Port &lt;button data-device-pin/);
 await click(action(f.master,'data-lan-select'));await click(action(f.master,'data-device-pin'));
 assert.deepEqual(f.calls.slice(1),[{action:'lan',args:[address]},{action:'pin',args:[address]}]);
 f.lan([{ip:'198.51.100.65',hostname:'Numeric port',device_type:'computer',open_ports:[8080]}]);
 assert.match(f.master.innerHTML,/TCP Port 8080/);
 for(const ports of [[],[0]]){
  f.lan([{ip:'198.51.100.66',hostname:'Default port',device_type:'computer',open_ports:ports}]);
  assert.match(f.master.innerHTML,/TCP Port 80/);
  assert.equal(controls(f.master,'data-lan-select').length,1);assert.equal(controls(f.master,'data-device-pin').length,1);
 }
 assert.deepEqual(f.requests,[]);assert.deepEqual(f.storage,[]);assert.equal(f.calls.length,3);
});
