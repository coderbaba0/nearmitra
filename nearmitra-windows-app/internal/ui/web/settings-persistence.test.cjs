const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const source = fs.readFileSync(__dirname + '/app.js', 'utf8');
const failureMessage = 'Could not confirm settings were saved. Some changes may remain active for this session. Check local settings storage and try again.';
const actions = [
  ['stream permissions', 'updateStreamingSecurity()'],
  ['trust add', 'addActivePeerToTrusted()'],
  ['trust revoke', "revokeTrustedDevice('fixture-peer')"],
  ['AI model', "setAIModel('ollama','fixture-model')"],
  ['manual model', "onManualModelInputChanged('fixture-model')"],
  ['quick AI configuration', 'saveQuickApiKeyModal()'],
  ['inline key', 'saveInlineApiKey()'],
  ['full AI configuration', 'saveAIConfig()'],
  ['AI sharing', 'toggleShareAI(false)'],
  ['peer permission', "togglePeerAIPermission('fixture-peer',false)"],
  ['selected sharing', 'toggleSelectedAISharing()'],
  ['theme', 'toggleAppTheme()'],
  ['autostart', 'toggleAutoStart(false)'],
  ['notifications', 'toggleNotifications(false)'],
  ['profile reset', 'resetProfileToHardwareDefaults()'],
  ['profile save', 'saveDeviceProfile()'],
];

function environment(ok, failAt = 0, reject = false) {
  const nodes = new Map(), calls = [], toasts = [], effects = [];
  let rawReads = 0;
  function element(id) {
    if (!nodes.has(id)) nodes.set(id, {value: '', checked: false, style: {}, classList: {add(){},remove(){},toggle(){}}, innerText: '', textContent: '', innerHTML: ''});
    return nodes.get(id);
  }
  const ctx = vm.createContext({
    console, NearMitraChat: require('./chat-routing.js'), NearMitraCall: require('./nearby-call.js'), NearMitraAudioCapture: require('./audio-capture.js'),
    localStorage: {getItem:()=>null,setItem(){}},
    document: {body:{className:''}, addEventListener(){}, getElementById:element, querySelectorAll:()=>[], querySelector:()=>({value:'ollama'})},
    window:{addEventListener(){}}, setInterval:()=>0, clearInterval(){}, setTimeout:()=>0, clearTimeout(){}, performance:{now:()=>0},
    AbortController,TextDecoder,Uint8Array,crypto:require('node:crypto').webcrypto,
    fetch:async(url,options)=>{
      calls.push({url,options});
      if(reject)throw new Error('private-transport-error');
      return {ok:failAt?calls.length!==failAt:ok, json:async()=>({trusted_devices:['fixture-peer'],share_ai:false,autostart:false,notifications:false,device_name:'Saved fixture',avatar_emoji:'fixture-icon'}), text:async()=>{rawReads++;return '<img src=x onerror=private_fixture()> secret-provider-body';}};
    },
    captureToast:message=>toasts.push(message), captureEffect:name=>effects.push(name),
  });
  vm.runInContext(source,ctx);
  vm.runInContext(`
    showToast=captureToast;
    updateAIChatHeader=()=>captureEffect('header');updateAIKeyStatusBadge=()=>captureEffect('key status');
    renderTrustedDevices=()=>captureEffect('trust render');loadAIConfig=()=>captureEffect('AI reload');loadAIAnalytics=()=>captureEffect('analytics');
    closeQuickApiKeyModal=()=>captureEffect('quick close');closeDeviceProfileModal=()=>captureEffect('profile close');
    onProfileNameChange=()=>captureEffect('profile name');selectProfileEmoji=()=>captureEffect('profile emoji');
    renderNearbyAISharing=()=>{};loadSelectedAISharing=async()=>captureEffect('sharing reload');
    appState.ai.provider='groq';appState.ai.model='old-model';appState.ai.shareAI=true;
    appState.activePeer={id:'fixture-peer',name:'Fixture phone',ip:'192.0.2.44'};
    appState.localNodeName='Previous fixture';appState.localNodeAvatarEmoji='previous-icon';
    quickModalActiveProvider='ollama';_selectedProfileEmoji='fixture-icon';
    nearbyAISharing={allowed:false,sharing_enabled:false,ai_enabled:true};
    savedLiveFixture={phone:{battery:42},scale:{weight_kg:1.5},simulator:{value:22.5}};
  `,ctx);
  for (const id of ['inlineKeyInput','quickModalApiKeyInput']) element(id).value='fixture-key';
  for (const id of ['quickModalModelInput','cfgGeminiModel','cfgOpenAIModel','cfgGroqModel','cfgOllamaModel']) element(id).value='fixture-model';
  element('cfgOllamaURL').value='http://127.0.0.1:11434';element('cfgTemperature').value='0.7';element('profileDeviceNameInput').value='Fixture PC';
  const saved = vm.runInContext('JSON.stringify(savedLiveFixture)',ctx);
  return {ctx,element,calls,toasts,effects,saved,rawReads:()=>rawReads};
}

for (const [name,action] of actions) {
  test(name + ': failed save shows one fixed error and no success UI',async()=>{
    const e=environment(false);
    await vm.runInContext(action,e.ctx);
    await new Promise(resolve=>setImmediate(resolve));
    assert.equal(e.calls.length,1,'a failed action must not continue into another save/read');
    assert.deepEqual(e.toasts,[failureMessage]);
    assert.equal(e.rawReads(),0,'raw failure responses must not be read or rendered');
    assert.equal(e.element('inlineKeyInput').value,'fixture-key');
    assert.equal(e.element('quickModalApiKeyInput').value,'fixture-key');
    assert.equal(e.effects.includes('quick close'),false);assert.equal(e.effects.includes('profile close'),false);
    assert.equal(e.effects.includes('sharing reload'),false);assert.equal(e.effects.includes('trust render'),false);
    assert.equal(vm.runInContext('JSON.stringify(savedLiveFixture)',e.ctx),e.saved);
  });
}

test('successful saves keep existing key/profile/sharing flows',async()=>{
  for(const action of ['saveInlineApiKey()','saveQuickApiKeyModal()','saveDeviceProfile()','resetProfileToHardwareDefaults()','toggleShareAI(false)','toggleNotifications(false)']) {
    const e=environment(true);await vm.runInContext(action,e.ctx);await new Promise(resolve=>setImmediate(resolve));
    assert.ok(e.toasts.length>0);assert.equal(e.toasts.includes(failureMessage),false);assert.equal(e.rawReads(),0);
    assert.equal(vm.runInContext('JSON.stringify(savedLiveFixture)',e.ctx),e.saved);
    if(action==='saveInlineApiKey()')assert.equal(e.element('inlineKeyInput').value,'');
    if(action==='saveDeviceProfile()')assert.ok(e.effects.includes('profile close'));
  }
});

test('transport failure is redacted and leaves input available for retry',async()=>{
  const e=environment(false,0,true);
  await vm.runInContext('saveInlineApiKey()',e.ctx);
  assert.deepEqual(e.toasts,[failureMessage]);assert.equal(e.calls.length,1);assert.equal(e.rawReads(),0);
  assert.equal(e.element('inlineKeyInput').value,'fixture-key');assert.equal(e.effects.includes('key status'),false);
});

test('failed second selected-sharing step never claims a completed grant',async()=>{
  const e=environment(true,2);
  await vm.runInContext('toggleSelectedAISharing()',e.ctx);
  assert.equal(e.calls.length,2);assert.equal(e.calls[0].url,'/api/ai/share-toggle');assert.equal(e.calls[1].url,'/api/ai/peer-permission');
  assert.deepEqual(e.toasts,[failureMessage]);assert.equal(e.rawReads(),0);assert.equal(e.effects.includes('sharing reload'),false);
  assert.equal(vm.runInContext('nearbyAIShareLoading',e.ctx),false);
});
