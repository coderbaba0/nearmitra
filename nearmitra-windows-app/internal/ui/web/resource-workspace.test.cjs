const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

function environment(fetch) {
  const elements = new Map();
  const element = id => {
    if (!elements.has(id)) elements.set(id, { value: '', textContent: '', children: [], replaceChildren() { this.children = []; }, appendChild(child) { this.children.push(child); } });
    return elements.get(id);
  };
  const ctx = vm.createContext({ fetch, AbortController, TextDecoder, document: { getElementById: element, createElement: () => ({}) } });
  vm.runInContext(fs.readFileSync(path.join(__dirname, 'resource-workspace.js'), 'utf8'), ctx);
  return { ctx, element };
}
function view(id = 'phone-a') {
  return { selected_peer: { discovery_id: id, name: id, reachable: true }, audio: { available: true, active: false }, ollama: { status: 'unavailable', reason: 'Runtime unreachable' }, battery: { latest_attempt: { status: 'success', reason: 'Peer returned data' }, last_success: { percent: 73, observed_at: '2026-12-05T07:00:00Z' }, stale: false }, workflow: { status: 'complete', checked_peer: { discovery_id: id } } };
}

test('retry retains phone and PC observations and identifies real pending work', () => {
  const { ctx, element } = environment(() => { throw Error('render must not probe'); });
  ctx.value = view();ctx.value.ollama = { status:'available',model:'installed-model',observed_at:new Date().toISOString() };
  vm.runInContext('renderResourceWorkspace(value)',ctx);
  ctx.value.pending=true;ctx.value.ollama={status:'unknown',reason:'Checking local metadata.'};ctx.value.battery.latest_attempt={status:'pending',reason:'Waiting for phone approval'};
  vm.runInContext('renderResourceWorkspace(value)',ctx);
  assert.match(element('resourceWorkspaceOllama').textContent,/installed-model.*in progress/);
  assert.match(element('resourceWorkspaceBattery').textContent,/73%/);
  assert.match(element('resourceWorkspaceCheck').textContent,/Checking/);
  assert.equal(element('resourceWorkspaceCheck').disabled,true);
});

test('first scale transport failure remains visible after button cleanup', async () => {
  const { ctx, element } = environment(async () => { throw Error('Desktop connection lost'); });
  ctx.scale = { configured: true, revision: 1, latest_attempt: { status: 'not_requested' } };
  vm.runInContext('renderResourceScale(scale)', ctx);
  await vm.runInContext('readResourceScale()', ctx);
  const status = element('resourceWorkspaceScale').textContent;
  assert.match(status, /request failed/);
  assert.doesNotMatch(status, /not requested|0 kg/);
  assert.equal(element('resourceWorkspaceScaleRead').disabled, false);
});

test('scale zero, stale failure and old snapshots preserve independent phone results', () => {
  const { ctx, element } = environment(() => { throw Error('render must not fetch'); });
  ctx.scale = { configured: true, revision: 2, fresh_for_seconds: 60, last_success: { weight_kg: 0, received_at: new Date().toISOString() }, latest_attempt: { status: 'success' } };
  vm.runInContext('renderResourceScale(scale)', ctx);
  assert.match(element('resourceWorkspaceScale').textContent, /0 kg.*FRESH/);
  ctx.scale.revision = 3; ctx.scale.stale = true; ctx.scale.latest_attempt = { status: 'timeout', reason: 'Read timed out' };
  vm.runInContext('renderResourceScale(scale)', ctx);
  assert.match(element('resourceWorkspaceScale').textContent, /0 kg.*STALE.*timeout/);
  ctx.value = { ...view(), scale: { configured: true, revision: 1, latest_attempt: { status: 'pending' } } };
  vm.runInContext('renderResourceWorkspace(value)', ctx);
  assert.match(element('resourceWorkspaceScale').textContent, /0 kg.*STALE.*timeout/);
  assert.match(element('resourceWorkspaceBattery').textContent, /73%/);
});

test('Read scale has its own duplicate guard and makes only one explicit action', async () => {
  let finish; const calls = [];
  const { ctx, element } = environment((url, options) => {
    calls.push([url, options.method]);
    return new Promise(resolve => { finish = () => resolve({ ok: true, json: async () => ({ scale: { configured: true, revision: 1, latest_attempt: { status: 'invalid_data' } } }) }); });
  });
  const first = vm.runInContext('readResourceScale()', ctx);
  await vm.runInContext('readResourceScale()', ctx);
  assert.equal(element('resourceWorkspaceScaleRead').disabled, true);
  assert.deepEqual(calls, [['/api/resources/scale/read', 'POST']]);
  finish(); await first;
  assert.equal(element('resourceWorkspaceScaleRead').disabled, false);
  assert.match(element('resourceWorkspaceScale').textContent, /invalid data/);
});

test('workspace read and selection never trigger approval or inference', async () => {
  const calls = [];
  const { ctx, element } = environment(async (url, options = {}) => {
    calls.push([url, options.method || 'GET']);
    return { ok: true, json: async () => ({ workspace: view(), peers: [{ discovery_id: 'phone-a', name: '<Phone A>', reachable: true }] }) };
  });
  assert.equal(calls.length, 0);
  await vm.runInContext('loadResourceWorkspace()', ctx);
  await vm.runInContext("selectResourceWorkspacePeer('phone-a')", ctx);
  assert.deepEqual(calls, [['/api/resources/workspace', 'GET'], ['/api/resources/select', 'POST']]);
  assert.match(element('resourceWorkspaceBattery').textContent, /73%/);
  assert.match(element('resourceWorkspaceOllama').textContent, /unavailable/);
});

test('one explicit streamed device check renders independent results and blocks repeated clicks', async () => {
  let finish;
  const calls = [];
  const { ctx, element } = environment(async (url) => {
    calls.push(url);
    return { ok: true, body: { getReader: () => ({ read: () => new Promise(resolve => { finish = resolve; }) }) } };
  });
  element('resourceWorkspacePeer').value = 'phone-a';
  const first = vm.runInContext('checkResourceDevices()', ctx);
  await new Promise(resolve => setImmediate(resolve));
  await vm.runInContext('checkResourceDevices()', ctx);
  assert.equal(calls.length, 1);
  // Deliver one terminal NDJSON update, then close the stream.
  const bytes = new TextEncoder().encode(JSON.stringify({ workspace: view() }) + '\n');
  finish({ value: bytes, done: false });
  await new Promise(resolve => setImmediate(resolve));
  finish({ done: true });
  await first;
  assert.match(element('resourceWorkspaceBattery').textContent, /73%/);
  assert.match(element('resourceWorkspaceResult').textContent, /complete/);
});

test('changing phone selection suppresses late old-phone stream updates', async () => {
  let finish;
  const { ctx, element } = environment(async url => url === '/api/resources/check'
    ? { ok: true, body: { getReader: () => ({ read: () => new Promise(resolve => { finish = resolve; }) }) } }
    : { ok: true, json: async () => ({ workspace: { ...view('phone-b'), battery: { latest_attempt: { status: 'not_requested' } } } }) });
  const old = vm.runInContext('checkResourceDevices()', ctx);
  await new Promise(resolve => setImmediate(resolve));
  await vm.runInContext("selectResourceWorkspacePeer('phone-b')", ctx);
  finish({ value: new TextEncoder().encode(JSON.stringify({ workspace: view('phone-a') }) + '\n'), done: false });
  await new Promise(resolve => setImmediate(resolve));
  finish({ done: true }); await old;
  assert.match(element('resourceWorkspacePeerStatus').textContent, /phone-b/);
  assert.doesNotMatch(element('resourceWorkspaceBattery').textContent, /73%/);
});

test('stale prior readings and identifiable denial remain distinct', () => {
  const { ctx, element } = environment(() => { throw Error('render must not fetch'); });
  const stale = view(); stale.battery.stale = true; stale.battery.latest_attempt = { status: 'denied', reason: 'Phone owner declined sensor sharing' };
  ctx.value = stale; vm.runInContext('renderResourceWorkspace(value)', ctx);
  assert.match(element('resourceWorkspaceBattery').textContent, /STALE previous reading/);
  assert.match(element('resourceWorkspaceStatus').textContent, /denied/);
});
