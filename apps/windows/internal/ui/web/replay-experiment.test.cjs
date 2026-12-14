const test = require('node:test'), assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path'), vm = require('node:vm');
const experiment = require('./replay-experiment.js'), fixtures = require('./batch-replay-fixtures.js');
const { evaluate } = require('./batch-replay.js');
const sample = () => experiment.fromBatch(fixtures.get('match'));

test('college lab documented import/export pair is executable and current', () => {
  const dir = path.resolve(__dirname, '../../../../../scripts/testing/legacy/replay-experiments');
  const input = experiment.parse(fs.readFileSync(path.join(dir, 'college-batch.experiment.json'), 'utf8'));
  const expected = JSON.parse(fs.readFileSync(path.join(dir, 'college-batch.decision.json'), 'utf8'));
  assert.deepEqual(experiment.report(input), expected);
  assert.equal(expected.status, 'MATCH');
});

for (const scenario of fixtures.scenarios) {
  test(`import path ${scenario.id}: ${scenario.expected}, exports reimport without numeric drift`, () => {
    const original = fixtures.get(scenario.id), file = experiment.fromBatch(original);
    const imported = experiment.parse(JSON.stringify(file));
    const report = experiment.report(imported);
    assert.equal(report.status, scenario.expected);
    for (const key of ['status', 'reason', 'camera_count', 'expected_weight_kg', 'measured_change_kg', 'difference_kg', 'tolerance_kg']) assert.equal(report[key], evaluate(original, original.clock_ms)[key]);
    assert.deepEqual(experiment.parse(JSON.stringify(imported)), imported);
    assert.deepEqual(experiment.report(experiment.parse(JSON.stringify(imported))), report);
    assert.equal(report.schema_version, 1);
    assert.equal(report.verification.independently_verified_by_nearmitra, false);
    assert.equal(report.verification.camera_declared_verified, original.camera.verified);
    assert.equal(report.input_origin, 'imported_file');
    assert.ok(imported.batch.camera.crossings.every((e, i, arr) => i === 0 || e.at_ms >= arr[i - 1].at_ms));
  });
}

test('declarations and unknown trust claims cannot become independent verification', () => {
  const file = sample(); file.source.independently_verified_by_nearmitra = true; file.batch.camera.trusted = true; file.gateway_url = 'http://PRIVATE';
  const parsed = experiment.parse(JSON.stringify(file)), report = experiment.report(parsed, 'untrusted');
  assert.equal(report.verification.independently_verified_by_nearmitra, false);
  assert.equal(report.input_origin, 'imported_file');
  assert.equal(parsed.source.independently_verified_by_nearmitra, undefined);
  assert.equal(parsed.batch.camera.trusted, undefined);
  assert.equal(JSON.stringify(parsed).includes('PRIVATE'), false);
});

test('malformed JSON, unsupported version, units and field paths have actionable errors', () => {
  assert.throws(() => experiment.parse('{broken'), /Malformed JSON/);
  for (const [change, message] of [
    [v => { v.schema_version = 2; }, /schema_version/],
    [v => { v.units.weight = 'g'; }, /units.*kg/],
    [v => { v.units.time = 'seconds'; }, /units.*ms/],
    [v => { delete v.batch.baseline; }, /batch.baseline/],
    [v => { delete v.batch.camera; }, /batch.camera/],
    [v => { delete v.batch.item_weight_kg; }, /batch.item_weight_kg/],
    [v => { delete v.source; }, /source/],
    [v => { v.batch.item_weight_kg = '4.25'; }, /numeric kg/],
    [v => { v.batch.item_weight_kg = 0; }, /positive/],
    [v => { v.batch.tolerance_kg = -1; }, /batch.tolerance_kg/],
    [v => { v.batch.final.weight_kg = 0.0000001; }, /six decimal/],
    [v => { v.batch.final.weight_kg = 1e20; }, /supported range/],
    [v => { v.batch.camera.crossings[0].at_ms = -1; }, /crossings\[0\].at_ms/],
    [v => { v.batch.camera.verified = 'true'; }, /verified.*true or false/],
    [v => { v.batch.batch_id = 'a'.repeat(129); }, /128/],
    [v => { v.batch.camera.crossings = Array(257).fill(v.batch.camera.crossings[0]); }, /256/]
  ]) { const v = sample(); change(v); assert.throws(() => experiment.parse(JSON.stringify(v)), message); }
});

test('missing observations are explicit null and yield INCONCLUSIVE; zero remains valid', () => {
  for (const key of ['baseline', 'final', 'camera']) {
    const v = sample(); v.batch[key] = null;
    assert.equal(experiment.report(experiment.parse(JSON.stringify(v))).status, 'INCONCLUSIVE');
  }
  const v = sample(); v.batch.camera.crossings = []; v.batch.final.weight_kg = 0;
  assert.equal(experiment.report(experiment.parse(JSON.stringify(v))).status, 'MATCH');
});

test('UTF-8 byte size is bounded before parsing and normalized input is detached', () => {
  assert.throws(() => experiment.parse(' '.repeat(65537)), /64 KiB/);
  assert.throws(() => experiment.parse('é'.repeat(32769)), /64 KiB/);
  const v = sample(), copy = experiment.normalize(v); copy.batch.camera.crossings[0].id = 'changed';
  assert.notEqual(v.batch.camera.crossings[0].id, 'changed');
  assert.equal(experiment.parse('\uFEFF' + JSON.stringify(v)).batch.batch_id, v.batch.batch_id);
});

test('a compact experiment near the size bound exports within the same import limit', () => {
  const v = sample(), event = v.batch.camera.crossings[0];
  v.batch.camera.crossings = Array.from({ length: 256 }, (_, i) => ({ ...event, id: ('event-' + i).padEnd(90, 'x'), at_ms: 1000 + i }));
  const compact = JSON.stringify(v);
  assert.ok(Buffer.byteLength(compact) <= experiment.MAX_BYTES);
  assert.ok(Buffer.byteLength(JSON.stringify(v, null, 2)) > experiment.MAX_BYTES);
  const parsed = experiment.parse(compact), exported = experiment.serialize(parsed);
  assert.ok(Buffer.byteLength(exported) <= experiment.MAX_BYTES);
  assert.deepEqual(experiment.parse(exported), parsed);
});

function environment() {
  const ids = ['batchReplayScenario', 'batchReplayResult', 'batchReplaySummary', 'batchReplayTimeline', 'batchReplayInputSummary', 'batchReplayImportStatus', 'batchReplayRun', 'batchReplayExportInputs', 'batchReplayExportReport'];
  const elements = new Map(); let ready, downloads = [], created = 0, revoked = [];
  function element() { return { value: '', textContent: '', disabled: false, children: [], appendChild(child) { this.children.push(child); if (child.id) elements.set(child.id, child); }, click() { downloads.push(this); } }; }
  ids.forEach(id => elements.set(id, element())); elements.get('batchReplayScenario').value = 'match';
  const blobs = new Map(), live = { last_success: { weight_kg: 88 } };
  const ctx = vm.createContext({ TextEncoder, Blob, resourceScaleView: live,
    fetch() { throw Error('Unexpected gateway/network request'); },
    URL: { createObjectURL(blob) { const url = 'blob:' + (++created); blobs.set(url, blob); return url; }, revokeObjectURL(url) { revoked.push(url); } },
    document: { getElementById: id => elements.get(id) || null, createElement: element, body: { appendChild() {}, removeChild() {} }, addEventListener(name, fn) { ready = fn; } }
  });
  for (const name of ['pilot-replay-inputs.js', 'batch-replay.js', 'batch-replay-fixtures.js', 'replay-experiment.js', 'batch-replay-ui.js']) vm.runInContext(fs.readFileSync(path.join(__dirname, name), 'utf8'), ctx);
  ready();
  async function importText(text) {
    ctx.input = { value: 'file.json', files: [{ size: Buffer.byteLength(text), text: async () => text }] };
    await vm.runInContext('importBatchReplayFile(input)', ctx);
  }
  return { ctx, elements, live, downloads, blobs, revoked, importText };
}

test('operator import reviews first; explicit input/report exports preserve declaration and outcome', async () => {
  const e = environment(); await e.importText(JSON.stringify(sample()));
  assert.match(e.elements.get('batchReplayInputSummary').textContent, /input declaration only/);
  assert.equal(e.elements.get('batchReplayExportReport').disabled, true);
  assert.equal(e.downloads.length, 0);
  vm.runInContext('runBatchReplay(); exportBatchReplay("inputs"); exportBatchReplay("report")', e.ctx);
  assert.equal(e.downloads.length, 2);
  const input = experiment.parse(await e.blobs.get(e.downloads[0].href).text());
  const report = JSON.parse(await e.blobs.get(e.downloads[1].href).text());
  assert.equal(report.status, 'MATCH'); assert.equal(report.verification.independently_verified_by_nearmitra, false);
  assert.deepEqual(experiment.report(input), report);
  assert.equal(e.revoked.length, 2);
  assert.deepEqual(e.live, { last_success: { weight_kg: 88 } });
});

test('invalid import blocks stale run/export and valid bundled selection recovers', async () => {
  const e = environment(); vm.runInContext('runBatchReplay()', e.ctx);
  await e.importText('{bad');
  assert.match(e.elements.get('batchReplayImportStatus').textContent, /Malformed JSON/);
  assert.equal(e.elements.get('batchReplayRun').disabled, true);
  vm.runInContext('exportBatchReplay("report")', e.ctx); assert.equal(e.downloads.length, 0);
  e.elements.get('batchReplayScenario').value = 'match';
  vm.runInContext('reviewBatchReplaySelection(); runBatchReplay()', e.ctx);
  assert.equal(JSON.parse(e.elements.get('batchReplayResult').textContent).status, 'MATCH');
});

test('oversize selection is not read and a late local file cannot overwrite a new selection', async () => {
  const e = environment();
  e.ctx.input = { files: [{ size: 65537, text() { throw Error('oversize file read'); } }] };
  await vm.runInContext('importBatchReplayFile(input)', e.ctx);
  assert.match(e.elements.get('batchReplayImportStatus').textContent, /64 KiB/);
  let finish;
  e.ctx.input = { files: [{ size: 100, text: () => new Promise(resolve => { finish = resolve; }) }] };
  const pending = vm.runInContext('importBatchReplayFile(input)', e.ctx);
  e.elements.get('batchReplayScenario').value = 'mismatch';
  vm.runInContext('reviewBatchReplaySelection()', e.ctx);
  finish(JSON.stringify(sample())); await pending;
  vm.runInContext('runBatchReplay()', e.ctx);
  assert.equal(JSON.parse(e.elements.get('batchReplayResult').textContent).status, 'MISMATCH');
});
