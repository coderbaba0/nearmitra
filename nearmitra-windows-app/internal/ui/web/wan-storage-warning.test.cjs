'use strict';
const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const source = fs.readFileSync(__dirname + '/app.js', 'utf8');
const saveWarning = 'WAN preference was saved, but storage cleanup needs review.';
const saveError = 'Local WAN preference storage is unavailable; review recovery evidence.';
const actionFailure = 'Could not confirm WAN settings were saved. Refreshing the current session state.';

function state(extra = {}) {
  return {internet_mode_enabled:false, discovery_mode:'publicRadar', is_firebase_connected:false,
    is_presence_online:false, public_devices:[], trusted_devices:[], pending_requests:[], ...extra};
}

function browser({initial = state(), response = state(), refreshed = state(), failed = false} = {}) {
  const elements = new Map([['masterItemsList', {innerHTML:'',querySelectorAll:()=>[]}]]);
  const requests = [], toasts = [];
  let errorBodyReads = 0;
  const context = vm.createContext({
    console, Response, performance:{now:()=>0}, AbortController, TextDecoder, Uint8Array,
    crypto:require('node:crypto').webcrypto,
    NearMitraChat:require('./chat-routing.js'), NearMitraCall:require('./nearby-call.js'),
    NearMitraAudioCapture:require('./audio-capture.js'),
    localStorage:{getItem:()=>null,setItem(){}},
    document:{addEventListener(){},getElementById:id=>elements.get(id)||null,querySelectorAll:()=>[]},
    window:{addEventListener(){}}, setInterval:()=>0,clearInterval(){},setTimeout:()=>0,clearTimeout(){},
    fixtureState:initial, captureToast:message=>toasts.push(message),
    fetch:async(url,options={})=>{
      requests.push({url,method:options.method||'GET',body:options.body?JSON.parse(options.body):undefined});
      if (url === '/api/wan/state') return {ok:true,json:async()=>refreshed};
      if (url !== '/api/wan/toggle' && url !== '/api/wan/mode') throw Error('Unexpected request from WAN preference UI');
      return {ok:!failed,json:async()=>response,text:async()=>{errorBodyReads++;return '<img src=x> private-provider-body';}};
    }
  });
  vm.runInContext(source,context,{filename:'app.js'});
  vm.runInContext(`appState.connectionMode='wan';appState.wanState=fixtureState;appState.activePeer=null;
    appState.savedLive={phone:{battery:42},scale:{weight_kg:1.5},simulator:{value:22.5}};showToast=captureToast;`,context);
  const run = code=>vm.runInContext(code,context);
  const saved = run('JSON.stringify(appState.savedLive)');
  return {run,requests,toasts,saved,errorBodyReads:()=>errorBodyReads,
    html:()=>elements.get('masterItemsList').innerHTML};
}

for (const enabled of [false,true]) {
  test(`WAN storage warning remains visible with Internet mode ${enabled?'ON':'OFF'}`,()=>{
    const e=browser({initial:state({internet_mode_enabled:enabled,preference_warning:saveWarning})});
    for (const mode of ['publicRadar','privateGhost','pinOnly']) {
      e.run(`appState.wanState.discovery_mode=${JSON.stringify(mode)};renderMasterList()`);
      assert.match(e.html(),/wan-storage-notice/);
      assert.ok(e.html().includes(saveWarning));
      assert.match(e.html(),/Local WAN settings saved with a warning/);
    }
    assert.deepEqual(e.requests,[]);
    assert.deepEqual(e.toasts,[]);
  });
}

test('WAN storage error has priority and hostile text is escaped in the existing list',()=>{
  const message='<img src=x onerror="private_fixture()"> & <script>private_fixture()</script>';
  const e=browser({initial:state({preference_error:message,preference_warning:'must-not-display-warning'})});
  e.run('renderMasterList()');
  assert.match(e.html(),/Local WAN settings unavailable/);
  assert.ok(e.html().includes('&lt;img src=x onerror=&quot;private_fixture()&quot;&gt; &amp; &lt;script&gt;'));
  assert.equal(e.html().includes('<img'),false);
  assert.equal(e.html().includes('<script>'),false);
  assert.equal(e.html().includes('must-not-display-warning'),false);
  assert.match(e.html(),/role="note"/);
  assert.deepEqual(e.toasts,[]);
});

test('absent, empty and malformed optional diagnostics preserve healthy WAN markup',()=>{
  const healthy=browser();healthy.run('renderMasterList()');
  for (const value of [undefined,null,'',' \n\t',false,42,[],{message:'not a status string'}]) {
    const e=browser({initial:state({preference_error:value,preference_warning:value})});
    e.run('renderMasterList()');
    assert.equal(e.html(),healthy.html());
    assert.deepEqual(e.toasts,[]);
  }
});

test('healthy WAN refresh removes an earlier storage notice without a notification',async()=>{
  const e=browser({initial:state({preference_warning:saveWarning}),refreshed:state()});
  e.run('renderMasterList()');assert.ok(e.html().includes(saveWarning));
  await e.run('fetchWanState()');
  assert.equal(e.html().includes('wan-storage-notice'),false);
  assert.deepEqual(e.toasts,[]);
  assert.deepEqual(e.requests,[{url:'/api/wan/state',method:'GET',body:undefined}]);
});

test('repeated WAN polling keeps the notice without toasts, retries or resource changes',async()=>{
  const e=browser({refreshed:state({preference_error:saveError,preference_warning:saveWarning})});
  for (let i=0;i<3;i++) await e.run('fetchWanState()');
  assert.ok(e.html().includes(saveError));
  assert.equal(e.html().includes(saveWarning),false);
  assert.deepEqual(e.toasts,[]);
  assert.equal(e.requests.length,3);
  assert.ok(e.requests.every(request=>request.url==='/api/wan/state' && request.method==='GET'));
  assert.equal(e.run('JSON.stringify(appState.savedLive)'),e.saved);
});

const actions=[
  {name:'Internet toggle',code:'toggleInternetMode(true)',url:'/api/wan/toggle',body:{enable:true}},
  {name:'Privacy mode',code:"setWanDiscoveryMode('privateGhost')",url:'/api/wan/mode',body:{mode:'privateGhost'}}
];
for (const action of actions) {
  for (const diagnostic of ['warning','error','both']) {
    test(`${action.name} displays returned ${diagnostic} instead of a success claim`,async()=>{
      const extra={internet_mode_enabled:true,discovery_mode:'privateGhost'};
      if (diagnostic!=='error') extra.preference_warning=saveWarning;
      if (diagnostic!=='warning') extra.preference_error=saveError;
      const e=browser({response:state(extra)});
      await e.run(action.code);
      const expected=diagnostic==='warning'?saveWarning:saveError;
      assert.deepEqual(e.toasts,[expected]);
      assert.ok(e.html().includes(expected));
      assert.deepEqual(e.requests,[{url:action.url,method:'POST',body:action.body}]);
      assert.equal(e.run('JSON.stringify(appState.savedLive)'),e.saved);
      assert.equal(e.errorBodyReads(),0);
    });
  }
  test(`${action.name} HTTP failure refreshes the visible storage error without resending`,async()=>{
    const e=browser({failed:true,refreshed:state({preference_error:saveError})});
    await e.run(action.code);
    assert.deepEqual(e.toasts,[actionFailure]);
    assert.ok(e.html().includes(saveError));
    assert.deepEqual(e.requests,[{url:action.url,method:'POST',body:action.body},{url:'/api/wan/state',method:'GET',body:undefined}]);
    assert.equal(e.errorBodyReads(),0);
    assert.equal(e.run('JSON.stringify(appState.savedLive)'),e.saved);
  });
}
