const test = require('node:test'), assert = require('node:assert/strict');
const compare = require('./replay-comparison.js'), experiments = require('./replay-experiment.js'), fixtures = require('./batch-replay-fixtures.js');
function run(id, origin = 'bundled_fixture') { const input = experiments.fromBatch(fixtures.get(id)); return compare.completed(input, experiments.report(input, origin)); }
test('bundled baseline and imported mismatch have deterministic side-by-side numbers and provenance', () => {
  const a = run('match'), b = run('mismatch', 'imported_file');
  const first = compare.compare(a, b);
  assert.deepEqual(compare.compare(a, b), first);
  assert.equal(first.left.outcome, 'MATCH'); assert.equal(first.right.outcome, 'MISMATCH');
  assert.equal(first.left.camera_count, 3); assert.equal(first.right.measured_change_kg, 11.75);
  assert.equal(first.right.input_origin, 'imported_file');
  assert.equal(first.right.verification.independently_verified_by_nearmitra, false);
  assert.ok(first.differences.some(d => d.field === 'final'));
});
test('item weight and tolerance differences are explicit; saved runs detach from later edits', () => {
  const a = run('match'), raw = experiments.fromBatch(fixtures.get('match'));
  raw.batch.item_weight_kg = 4; raw.batch.tolerance_kg = 0.8;
  const b = compare.completed(raw, experiments.report(raw, 'imported_file'));
  raw.batch.item_weight_kg = 999;
  const report = compare.compare(a, b);
  assert.equal(report.right.parameters.item_weight_kg, 4);
  assert.equal(report.right.parameters.tolerance_kg, 0.8);
  assert.ok(report.differences.some(d => d.field === 'item_weight_kg'));
  assert.ok(report.differences.some(d => d.field === 'tolerance_kg'));
});
test('inconclusive is a completed result; unfinished/mismatched reports cannot be saved', () => {
  assert.equal(compare.compare(run('match'), run('missing')).right.outcome, 'INCONCLUSIVE');
  const file = experiments.fromBatch(fixtures.get('match'));
  assert.throws(() => compare.completed(file, null), /Run the selected/);
  const report = experiments.report(file); report.camera_count = 999;
  assert.throws(() => compare.completed(file, report), /Run the selected/);
});
test('different batch identities alone do not imply different measurement parameters', () => {
  const a=run('match'),input=experiments.normalize(a.experiment);
  input.batch.batch_id='another-run';for(const v of [input.batch.camera,input.batch.baseline,input.batch.final,...input.batch.camera.crossings])v.batch_id='another-run';
  const b=compare.completed(input,experiments.report(input,'imported_file'));
  assert.equal(compare.compare(a,b).differences.length,0);
});
