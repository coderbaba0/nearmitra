'use strict';
const {test} = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const source = fs.readFileSync(__dirname + '/app.js', 'utf8');
const start = source.indexOf('async function triggerRemoteHardware(action) {');
const end = source.indexOf('\nfunction resetCctvStream()', start);
assert.ok(start >= 0 && end > start, 'test must execute the shipped remote-control function');
const actualFunction = source.slice(start, end);

// Only the actual shipped function is evaluated. Fetch and UI/pilot effects are
// inert observations: no camera, microphone, provider or network is available.
// A matching session object is routing state, not proof of approval or identity.
function fixture({selected = '192.0.2.17', session = {ip:'192.0.2.17'}, withSelector = true, pending = false} = {}) {
  const selector = {value:selected}, torch = {innerText:'Torch ON'}, mic = {innerText:'Mute Peer'};
  const requests = [], toasts = [], losses = [];
  let complete;
  const wait = new Promise(resolve => { complete = resolve; });
  const context = vm.createContext({
    document:{getElementById(id) {
      return id === 'cctvPeerSelect' ? (withSelector ? selector : null) :
        id === 'remoteTorchText' ? torch : id === 'remoteMicText' ? mic : null;
    }},
    remoteCctvSession:session, isRemoteTorchActive:false, isRemoteMicMuted:false,
    boxPilot:{lose:reason => losses.push(reason)}, showToast:message => toasts.push(message),
    fetch(url, options) {
      requests.push({url, method:options.method, headers:{...options.headers}, body:JSON.parse(options.body)});
      return pending ? wait : Promise.resolve({ok:true});
    }
  });
  vm.runInContext(actualFunction, context, {filename:'app.js:triggerRemoteHardware'});
  return {context, selector, torch, mic, requests, toasts, losses, complete,
    act:action => context.triggerRemoteHardware(action)};
}

for (const action of ['toggle_torch', 'switch_camera', 'toggle_mic']) {
  for (const [name, options] of [
    ['missing selection element', {withSelector:false}],
    ['empty selection', {selected:''}],
    ['no active session', {session:null}],
    ['selection changed to another peer', {selected:'192.0.2.99'}],
    ['disconnected old session', {selected:'192.0.2.17', session:null}]
  ]) {
    test(`${action}: ${name} sends no request and changes no control/pilot state`, async () => {
      const f = fixture(options);
      await f.act(action);
      assert.equal(f.requests.length, 0);
      assert.equal(f.context.isRemoteTorchActive, false);
      assert.equal(f.context.isRemoteMicMuted, false);
      assert.equal(f.torch.innerText, 'Torch ON');
      assert.equal(f.mic.innerText, 'Mute Peer');
      assert.deepEqual(f.losses, []);
      assert.equal(f.toasts.length, 1);
      assert.match(f.toasts[0], /No active peer selected/);
    });
  }
}

for (const [action, property, label, on, off] of [
  ['toggle_torch', 'isRemoteTorchActive', 'torch', 'Torch OFF', 'Torch ON'],
  ['toggle_mic', 'isRemoteMicMuted', 'mic', 'Unmute Peer', 'Mute Peer']
]) {
  test(`${action}: matching selected session sends exactly one existing POST per explicit click`, async () => {
    const f = fixture();
    await f.act(action);
    assert.deepEqual(f.requests, [{url:'/api/cctv/remote-ctrl',method:'POST',headers:{'Content-Type':'application/json'},
      body:{target_ip:'192.0.2.17',action,value:true}}]);
    assert.equal(f.context[property], true);
    assert.equal(f[label].innerText, on);
    assert.deepEqual(f.losses, []);
    await f.act(action);
    assert.equal(f.requests.length, 2);
    assert.deepEqual(f.requests[1].body, {target_ip:'192.0.2.17',action,value:false});
    assert.equal(f.context[property], false);
    assert.equal(f[label].innerText, off);
  });
}

test('switch_camera: matching session preserves lens-change pilot invalidation and request mapping', async () => {
  const f = fixture();
  await f.act('switch_camera');
  assert.deepEqual(f.requests, [{url:'/api/cctv/remote-ctrl',method:'POST',headers:{'Content-Type':'application/json'},
    body:{target_ip:'192.0.2.17',action:'switch_camera'}}]);
  assert.deepEqual(f.losses, ['Camera lens changed; reset and recalibrate']);
  assert.equal(f.context.isRemoteTorchActive, false);
  assert.equal(f.context.isRemoteMicMuted, false);
});

for (const action of ['toggle_torch', 'switch_camera', 'toggle_mic']) {
  test(`${action}: changing peer while awaiting response does not retarget or resend`, async () => {
    const f = fixture({pending:true});
    const operation = f.act(action);
    assert.equal(f.requests.length, 1, 'request starts against the current selection');
    f.selector.value = '192.0.2.99';
    f.context.remoteCctvSession = {ip:'192.0.2.99'};
    f.complete({ok:true});
    await operation;
    assert.equal(f.requests.length, 1);
    assert.equal(f.requests[0].body.target_ip, '192.0.2.17');
    assert.equal(f.requests[0].body.action, action);
  });
}

test('unknown action with a matching session sends nothing and changes no control/pilot state', async () => {
  const f = fixture();
  await f.act('unknown-hardware-action');
  assert.deepEqual(f.requests, []);
  assert.deepEqual(f.losses, []);
  assert.equal(f.context.isRemoteTorchActive, false);
  assert.equal(f.context.isRemoteMicMuted, false);
  assert.equal(f.torch.innerText, 'Torch ON');
  assert.equal(f.mic.innerText, 'Mute Peer');
  assert.deepEqual(f.toasts, []);
});
