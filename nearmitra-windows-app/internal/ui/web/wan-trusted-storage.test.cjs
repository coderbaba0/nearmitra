'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/app.js','utf8');
const storageError='Local trusted-device data was not saved; current-session trust may differ from disk or backend.';
const storageWarning='Trusted-device list saved locally, but cleanup requires review. Backend trust is separate.';
function state(extra={}) {
  return {internet_mode_enabled:false,discovery_mode:'publicRadar',is_firebase_connected:false,
    is_presence_online:false,public_devices:[],trusted_devices:[],pending_requests:[],...extra};
}
function browser({initial=state(),refreshed=state(),health={},ok=true,withHeaders=true,confirm=true}={}) {
  const elements=new Map([
    ['masterItemsList',{innerHTML:'',querySelectorAll:()=>[]}],['wanPinCodeInput',{value:'123456'}],
    ['wanPinCodeStatusMsg',{innerText:'',style:{}}],['btnSubmitWanPin',{disabled:false}],
    ['incomingPairRequestModal',{style:{display:'flex'}}],['wanPinCodeModal',{style:{display:'flex'}}]
  ]);
  const calls=[],toasts=[],selected=[],timers=[];
  let closed=0,rawReads=0;
  const context=vm.createContext({
    console,Response,performance:{now:()=>0},AbortController,TextDecoder,Uint8Array,
    crypto:require('node:crypto').webcrypto,
    NearMitraChat:require('./chat-routing.js'),NearMitraCall:require('./nearby-call.js'),
    NearMitraAudioCapture:require('./audio-capture.js'),
    localStorage:{getItem:()=>null,setItem(){}},
    document:{addEventListener(){},getElementById:id=>elements.get(id)||null,querySelectorAll:()=>[]},
    window:{addEventListener(){}},setInterval:()=>0,clearInterval(){},
    setTimeout:(fn)=>{timers.push(fn);return 0;},clearTimeout(){},confirm:()=>confirm,
    fixtureState:initial,captureToast:value=>toasts.push(value),captureSelect:(...args)=>selected.push(args),captureClose:()=>closed++,
    fetch:async(url,options={})=>{
      calls.push({url,method:options.method||'GET',body:options.body?JSON.parse(options.body):undefined});
      if(url==='/api/wan/state')return {ok:true,json:async()=>refreshed};
      assert.ok(['/api/wan/trusted/remove','/api/wan/pair-code/claim','/api/wan/request/send','/api/wan/request/respond'].includes(url));
      const headers=withHeaders?{get:name=>health[name]??null}:undefined;
      return {ok,headers,json:async()=>ok?{id:'selected-peer',name:'Fixture peer',avatar_emoji:'fixture',platform:'windows'}:{error:'Peer declined'},
        text:async()=>{rawReads++;return 'private raw body';}};
    }
  });
  vm.runInContext(source,context,{filename:'app.js'});
  vm.runInContext(`appState.connectionMode='wan';appState.wanState=fixtureState;appState.activePeer=null;
    appState.savedLive={phone:{battery:42},scale:{weight_kg:1.5},simulator:{value:22.5}};
    showToast=captureToast;selectWanPeerForChat=captureSelect;closeWanWebRTC=captureClose;
    _currentIncomingWanRequest={request_id:'fixture-request',from_device_id:'selected-peer',from_device_name:'Fixture peer',from_platform:'windows',from_avatar_emoji:'fixture'};`,context);
  const run=code=>vm.runInContext(code,context),saved=run('JSON.stringify(appState.savedLive)');
  async function settle(){
    for(const timer of timers.splice(0))await timer();
    for(let i=0;i<5;i++)await Promise.resolve();
  }
  return {run,settle,calls,toasts,selected,saved,elements,html:()=>elements.get('masterItemsList').innerHTML,
    closed:()=>closed,rawReads:()=>rawReads};
}
for(const enabled of [false,true]) {
  test(`trusted storage notice is separate and visible while WAN ${enabled?'ON':'OFF'}`,()=>{
    const e=browser({initial:state({internet_mode_enabled:enabled,preference_error:'Preference-only issue',trusted_storage_warning:storageWarning})});
    e.run('renderMasterList()');
    assert.match(e.html(),/wan-storage-notice/);assert.match(e.html(),/wan-trusted-storage-notice/);
    assert.ok(e.html().includes('Preference-only issue'));assert.ok(e.html().includes(storageWarning));
    assert.match(e.html(),/Trusted-device list saved locally with a warning/);
    assert.deepEqual(e.calls,[]);assert.deepEqual(e.toasts,[]);
  });
}
test('trusted error has priority and renders hostile values as escaped text',()=>{
  const hostile='<img src=x onerror="private_fixture()"> & <script>private_fixture()</script>';
  const e=browser({initial:state({trusted_storage_error:hostile,trusted_storage_warning:'hidden warning'})});
  e.run('renderMasterList()');
  assert.match(e.html(),/Local trusted-device storage unavailable/);
  assert.ok(e.html().includes('&lt;img src=x onerror=&quot;private_fixture()&quot;&gt; &amp; &lt;script&gt;'));
  assert.equal(e.html().includes('<img'),false);assert.equal(e.html().includes('<script>'),false);
  assert.equal(e.html().includes('hidden warning'),false);assert.match(e.html(),/role="note"/);
});
test('empty or malformed optional trust fields preserve healthy markup',()=>{
  const healthy=browser();healthy.run('renderMasterList()');
  for(const value of [undefined,null,'',' \n ',false,5,[],{message:'wrong type'}]) {
    const e=browser({initial:state({trusted_storage_error:value,trusted_storage_warning:value})});
    e.run('renderMasterList()');assert.equal(e.html(),healthy.html());
  }
});
test('polling updates trust notice without toasts, writes or live-resource mutation',async()=>{
  const e=browser({refreshed:state({trusted_storage_error:storageError})});
  for(let i=0;i<3;i++)await e.run('fetchWanState()');
  assert.ok(e.html().includes(storageError));assert.deepEqual(e.toasts,[]);
  assert.equal(e.calls.length,3);assert.ok(e.calls.every(call=>call.method==='GET'&&call.url==='/api/wan/state'));
  assert.equal(e.run('JSON.stringify(appState.savedLive)'),e.saved);
});
test('response helper tolerates old clients and malformed optional headers',()=>{
  const e=browser();
  for(const value of ['undefined','null','{}','{headers:{}}','{headers:{get:42}}','{headers:{get:()=>42}}']) {
    assert.equal(e.run(`wanTrustedStorageResponseIssue(${value})`),null);
  }
});
const actions=[
  {name:'remove',code:"unpairWanPeer('selected-peer','Fixture peer')",url:'/api/wan/trusted/remove',body:{device_id:'selected-peer'},selected:0},
  {name:'PIN claim',code:'submitWanPinCode()',url:'/api/wan/pair-code/claim',body:{code:'123456'},selected:1},
  {name:'direct pair',code:"sendDirectWanPairRequest('selected-peer','Fixture peer','windows','fixture')",url:'/api/wan/request/send',body:{target_device_id:'selected-peer',target_name:'Fixture peer',target_platform:'windows',target_avatar:'fixture'},selected:1},
  {name:'accept',code:'respondIncomingPairRequest(true)',url:'/api/wan/request/respond',body:{request_id:'fixture-request',from_device_id:'selected-peer',from_device_name:'Fixture peer',from_platform:'windows',from_avatar:'fixture',accept:true},selected:1}
];
function assertAction(e,action) {
  assert.deepEqual(e.calls.filter(call=>call.method==='POST'),[{url:action.url,method:'POST',body:action.body}]);
  assert.equal(e.calls.filter(call=>call.url==='/api/wan/state').length,1);
  assert.equal(e.selected.length,action.selected);assert.equal(e.rawReads(),0);
  assert.equal(e.run('JSON.stringify(appState.savedLive)'),e.saved);
}
for(const action of actions) {
  for(const variant of ['error','warning','both']) {
    test(`${action.name} consumes ${variant} without an unqualified pairing or removal success`,async()=>{
      const health={};
      if(variant!=='warning')health['X-NearMitra-Trusted-Storage-Error']=storageError;
      if(variant!=='error')health['X-NearMitra-Trusted-Storage-Warning']=storageWarning;
      const e=browser({health,refreshed:state({trusted_storage_error:variant==='warning'?undefined:storageError,trusted_storage_warning:variant==='error'?undefined:storageWarning})});
      await e.run(action.code);await e.settle();
      const expected=variant==='warning'?storageWarning:storageError;
      assert.equal(e.toasts.at(-1),expected);
      assert.ok(e.toasts.every(message=>!/(Unpaired from|Paired with|Connected & paired|Accepted pairing)/.test(message)));
      assert.ok(e.html().includes(expected));assertAction(e,action);
      if(action.name==='PIN claim')assert.equal(e.elements.get('wanPinCodeStatusMsg').innerText,expected);
    });
  }
  test(`${action.name} retains healthy behavior when optional headers are absent`,async()=>{
    const e=browser({withHeaders:false});await e.run(action.code);await e.settle();
    assert.match(e.toasts.at(-1),/Unpaired from|Paired with|Connected & paired|Accepted pairing/);
    assertAction(e,action);
  });
  test(`${action.name} failed HTTP action with a storage header refreshes once without retry`,async()=>{
    const e=browser({ok:false,health:{'X-NearMitra-Trusted-Storage-Error':storageError},refreshed:state({trusted_storage_error:storageError})});
    await e.run(action.code);await e.settle();
    assert.equal(e.calls.filter(call=>call.method==='POST').length,1);
    assert.equal(e.calls.filter(call=>call.url==='/api/wan/state').length,1);
    assert.equal(e.selected.length,0);assert.equal(e.rawReads(),0);assert.ok(e.html().includes(storageError));
    const visible=e.toasts.join(' ')+' '+e.elements.get('wanPinCodeStatusMsg').innerText;
    assert.ok(visible.includes(storageError));assert.doesNotMatch(visible,/Paired successfully|Connected & paired|Accepted pairing|Unpaired from/);
  });
}
test('cancelled unpair makes no request and changes no reading',async()=>{
  const e=browser({confirm:false});await e.run("unpairWanPeer('selected-peer','Fixture peer')");await e.settle();
  assert.deepEqual(e.calls,[]);assert.deepEqual(e.toasts,[]);assert.equal(e.closed(),0);
  assert.equal(e.run('JSON.stringify(appState.savedLive)'),e.saved);
});
