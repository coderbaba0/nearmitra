'use strict';
const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const source = fs.readFileSync(__dirname + '/app.js', 'utf8');
const start = source.indexOf('async function toggleInternetMode(enable) {');
const end = source.indexOf('\nasync function generateWanPinCode()', start);
assert.ok(start >= 0 && end > start, 'run the actual shipped WAN preference actions');
const functions = source.slice(start, end);
const warning = 'Could not confirm WAN settings were saved. Refreshing the current session state.';
const privateBody = '<img src=x onerror=private_fixture()> private-provider-error';
const oldState = {internet_mode_enabled:true, discovery_mode:'publicRadar'};
const refreshedState = {internet_mode_enabled:false, discovery_mode:'privateGhost'};

function fixture({ok = true, network = false, malformed = false, response = oldState} = {}) {
  const calls = [], toasts = [];
  let renders = 0, refreshes = 0, jsonReads = 0, rawReads = 0;
  const context = vm.createContext({
    appState:{wanState:{...oldState}, savedLive:{phone:{battery:42}, scale:{weight_kg:1.5}, simulated:{value:22.5}}},
    showToast:message => toasts.push(message),
    renderMasterList:() => { renders++; },
    fetch:async(url, options) => {
      calls.push({url, method:options.method, headers:{...options.headers}, body:JSON.parse(options.body)});
      if (network) throw new Error(privateBody);
      return {
        ok,
        json:async() => { jsonReads++; if (malformed) throw new Error(privateBody); return response; },
        text:async() => { rawReads++; return privateBody; }
      };
    },
    // A read-only refresh, never another POST or a provider action.
    fetchWanState:async() => { refreshes++; context.appState.wanState = {...refreshedState}; }
  });
  vm.runInContext(functions, context, {filename:'app.js:WAN preference actions'});
  const saved = JSON.stringify(context.appState.savedLive);
  return {calls, toasts, context, saved, snapshot:() => JSON.parse(JSON.stringify(context.appState.wanState)),
    metrics:() => ({renders, refreshes, jsonReads, rawReads})};
}

const actions = [
  {name:'Internet mode', invoke:f => f.context.toggleInternetMode(false), url:'/api/wan/toggle', body:{enable:false}},
  {name:'Privacy mode', invoke:f => f.context.setWanDiscoveryMode('privateGhost'), url:'/api/wan/mode', body:{mode:'privateGhost'}}
];

function assertSingleAction(f, action) {
  assert.deepEqual(f.calls, [{url:action.url, method:'POST', headers:{'Content-Type':'application/json'}, body:action.body}]);
  assert.equal(JSON.stringify(f.context.appState.savedLive), f.saved, 'WAN preferences must not change saved live resources');
}

for (const enabled of [false, true]) {
  test(`Internet mode successful ${enabled} preserves response and render contracts`, async () => {
    const response = {internet_mode_enabled:enabled, discovery_mode:'privateGhost', extra:'preserved'};
    const f = fixture({response});
    await f.context.toggleInternetMode(enabled);
    assert.deepEqual(f.snapshot(), response);
    assert.deepEqual(f.toasts, [enabled ? 'Internet WAN Mesh Activated 🌐' : 'Internet WAN Mesh Disabled']);
    assert.deepEqual(f.metrics(), {renders:1, refreshes:0, jsonReads:1, rawReads:0});
    assertSingleAction(f, {...actions[0], body:{enable:enabled}});
  });
}

test('Internet mode toast uses actual returned OFF state after requested ON', async () => {
  const response = {internet_mode_enabled:false, discovery_mode:'privateGhost'};
  const f = fixture({response});
  await f.context.toggleInternetMode(true);
  assert.deepEqual(f.toasts, ['Internet WAN Mesh Disabled']);
  assert.deepEqual(f.snapshot(), response);
  assert.equal(f.metrics().refreshes, 0);
  assertSingleAction(f, {...actions[0], body:{enable:true}});
});

const modeNames = {
  publicRadar:'Public Radar Active 🌐',
  privateGhost:'Ghost / Private Mode Active 👻',
  pinOnly:'PIN Code Only Active 🔢'
};
for (const [mode, label] of Object.entries(modeNames)) {
  test(`Privacy mode ${mode} keeps its existing valid mapping`, async () => {
    const response = {internet_mode_enabled:false, discovery_mode:mode};
    const f = fixture({response});
    await f.context.setWanDiscoveryMode(mode);
    assert.deepEqual(f.toasts, [label]);
    assert.deepEqual(f.snapshot(), response);
    assert.deepEqual(f.metrics(), {renders:1, refreshes:0, jsonReads:1, rawReads:0});
    assertSingleAction(f, {...actions[1], body:{mode}});
  });
}

test('Privacy mode toast uses actual returned normalized mode', async () => {
  const response = {internet_mode_enabled:false, discovery_mode:'publicRadar'};
  const f = fixture({response});
  await f.context.setWanDiscoveryMode('privateGhost');
  assert.deepEqual(f.toasts, [modeNames.publicRadar]);
  assert.deepEqual(f.snapshot(), response);
  assertSingleAction(f, actions[1]);
});

test('Future returned privacy label keeps generic text and is never interpolated', async () => {
  const response = {internet_mode_enabled:false, discovery_mode:privateBody};
  const f = fixture({response});
  await f.context.setWanDiscoveryMode('privateGhost');
  assert.deepEqual(f.toasts, ['Privacy mode updated']);
  assert.deepEqual(f.snapshot(), response);
  assertSingleAction(f, actions[1]);
});

for (const mode of ['__proto__', 'constructor', 'toString']) {
  test(`Inherited map key ${mode} is treated as an unknown privacy mode`, async () => {
    const f = fixture({response:{internet_mode_enabled:false, discovery_mode:mode}});
    await f.context.setWanDiscoveryMode('privateGhost');
    assert.deepEqual(f.toasts, ['Privacy mode updated']);
    assertSingleAction(f, actions[1]);
  });
}

for (const action of actions) {
  for (const [reason, options, jsonReads] of [
    ['HTTP 500', {ok:false}, 0],
    ['network failure', {network:true}, 0],
    ['invalid JSON', {malformed:true}, 1]
  ]) {
    test(`${action.name}: ${reason} warns, refreshes once and never resends`, async () => {
      const f = fixture(options);
      await action.invoke(f);
      assert.deepEqual(f.toasts, [warning]);
      assert.deepEqual(f.snapshot(), refreshedState);
      assert.deepEqual(f.metrics(), {renders:0, refreshes:1, jsonReads, rawReads:0});
      assert.ok(f.toasts.every(message => !message.includes('private_fixture') && !message.includes('private-provider-error')));
      assertSingleAction(f, action);
    });
  }
}

for (const action of actions) {
  const invalidResponses = action === actions[0] ? [null, [], {}, {internet_mode_enabled:'false'}] : [null, [], {}, {discovery_mode:42}];
  for (const [index, response] of invalidResponses.entries()) {
    test(`${action.name}: invalid response shape ${index} cannot claim success`, async () => {
      const f = fixture({response});
      await action.invoke(f);
      assert.deepEqual(f.toasts, [warning]);
      assert.deepEqual(f.snapshot(), refreshedState);
      assert.deepEqual(f.metrics(), {renders:0, refreshes:1, jsonReads:1, rawReads:0});
      assertSingleAction(f, action);
    });
  }
}
