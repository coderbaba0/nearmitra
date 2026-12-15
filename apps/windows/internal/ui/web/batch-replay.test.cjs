const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const { evaluate } = require('./batch-replay.js');
const fixtures = require('./batch-replay-fixtures.js');

for (const scenario of fixtures.scenarios) {
  test(`replay ${scenario.id}: expected ${scenario.expected}, deterministic and immutable`, () => {
    const batch = fixtures.get(scenario.id), before = JSON.stringify(batch);
    const first = evaluate(batch, batch.clock_ms);
    assert.equal(first.status, scenario.expected);
    assert.ok(first.reason.length > 0);
    assert.equal(first.mode, 'replay');
    assert.deepEqual(evaluate(batch, batch.clock_ms), first);
    assert.equal(JSON.stringify(batch), before);
    assert.deepEqual(evaluate(fixtures.get(scenario.id), batch.clock_ms), first);
  });
}

test('three eligible crossings, reverse excluded and duplicate IDs counted once', () => {
  for (const name of ['match', 'duplicate']) {
    const b = fixtures.get(name), r = evaluate(b, b.clock_ms);
    assert.equal(r.camera_count, 3);
    assert.equal(r.expected_weight_kg, 12.75);
    assert.equal(r.measured_change_kg, 12.75);
    assert.equal(r.difference_kg, 0);
    assert.equal(r.tolerance_kg, 0.1);
  }
  const b = fixtures.get('mismatch'); assert.equal(evaluate(b, b.clock_ms).difference_kg, -1);
});

test('absolute tolerance boundary is inclusive and decimal arithmetic is deterministic', () => {
  const b = fixtures.get('match'); b.final.weight_kg = 12.85;
  assert.equal(evaluate(b, b.clock_ms).status, 'MATCH');
  b.final.weight_kg = 12.850001;
  assert.equal(evaluate(b, b.clock_ms).status, 'MISMATCH');
  b.final.weight_kg = 12.65;
  assert.equal(evaluate(b, b.clock_ms).status, 'MATCH');
});

test('freshness uses only supplied replay milliseconds, including baseline and camera', () => {
  const b = fixtures.get('match');
  assert.equal(evaluate(b, 60000).status, 'MATCH');
  assert.match(evaluate(b, 60001).reason, /baseline.*stale/);
  b.baseline.at_ms = 2000; b.camera.at_ms = 1000;
  assert.equal(evaluate(b, b.clock_ms).status, 'INCONCLUSIVE');
  b.camera.at_ms = 7000;
  assert.match(evaluate(b, b.clock_ms).reason, /future/);
});

test('wrong batch crossings, conflicting duplicate IDs and invalid weights cannot pass', () => {
  for (const change of [
    b => { b.camera.crossings[0].batch_id = 'old-session'; },
    b => { b.camera.crossings.push({ ...b.camera.crossings[0], at_ms: 1200 }); },
    b => { b.baseline.weight_kg = undefined; },
    b => { b.final.weight_kg = -1; },
    b => { b.final.weight_kg = NaN; },
    b => { b.camera.complete = false; },
    b => { b.camera.batch_id = 'other'; },
    b => { b.camera.crossings[0].at_ms = 5001; },
    b => { b.item_weight_kg = 0; },
    b => { b.tolerance_kg = -1; }
  ]) { const b = fixtures.get('match'); change(b); assert.equal(evaluate(b, b.clock_ms).status, 'INCONCLUSIVE'); }
});

test('zero final and a non-zero baseline use final minus baseline, never absolute final', () => {
  const b = fixtures.get('match'); b.baseline.weight_kg = 8; b.final.weight_kg = 20.75;
  assert.equal(evaluate(b, b.clock_ms).status, 'MATCH');
  b.camera.crossings = []; b.baseline.weight_kg = 0; b.final.weight_kg = 0;
  assert.equal(evaluate(b, b.clock_ms).status, 'MATCH');
});

test('actual replay UI runs twice without fetch, live state changes or real clocks', () => {
  const elements = new Map();
  const element = id => { if (!elements.has(id)) elements.set(id, { value: 'match', textContent: '', children: [], appendChild(v) { this.children.push(v); } }); return elements.get(id); };
  let ready; const live = { scale: { weight_kg: 99 }, camera: { active: false } };
  const ctx = vm.createContext({ resourceScaleView: live.scale, remoteCctvSession: live.camera,
    fetch() { throw Error('Replay contacted a live endpoint'); },
    Date: class { static now() { throw Error('Wall clock used'); } },
    document: { getElementById: element, createElement: () => ({}), addEventListener(name, fn) { assert.equal(name, 'DOMContentLoaded'); ready = fn; } }
  });
  for (const name of ['pilot-replay-inputs.js', 'batch-replay.js', 'batch-replay-fixtures.js', 'replay-experiment.js', 'batch-replay-ui.js']) vm.runInContext(fs.readFileSync(path.join(__dirname, name), 'utf8'), ctx);
  ready(); assert.equal(element('batchReplayScenario').children.length, 7);
  for (const scenario of fixtures.scenarios) {
    element('batchReplayScenario').value = scenario.id;
    vm.runInContext('runBatchReplay()', ctx);
    const first = element('batchReplayResult').textContent, timeline = element('batchReplayTimeline').textContent;
    assert.equal(JSON.parse(first).status, scenario.expected);
    assert.ok(element('batchReplaySummary').textContent.includes(scenario.expected));
    assert.ok(timeline.includes('REPLAY ONLY'));
    vm.runInContext('runBatchReplay()', ctx);
    assert.equal(element('batchReplayResult').textContent, first);
    assert.equal(element('batchReplayTimeline').textContent, timeline);
  }
  assert.deepEqual(live, { scale: { weight_kg: 99 }, camera: { active: false } });
});
