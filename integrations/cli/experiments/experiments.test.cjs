const test = require('node:test'), assert = require('node:assert/strict');
const fs = require('node:fs'), path = require('node:path');
const sdk = require('./experiments.cjs');
const browserEngine = require('../../../apps/windows/internal/ui/web/replay-experiment.js');
const fixtures = require('../../../apps/windows/internal/ui/web/batch-replay-fixtures.js');
for (const scenario of fixtures.scenarios) {
  test(`SDK ${scenario.id} uses exactly the UI validator and evaluator`, () => {
    const text = browserEngine.serialize(browserEngine.fromBatch(fixtures.get(scenario.id)));
    assert.deepEqual(sdk.validate(text), browserEngine.parse(text));
    assert.deepEqual(sdk.evaluate(text), browserEngine.report(browserEngine.parse(text)));
    assert.equal(sdk.evaluate(text).status, scenario.expected);
    assert.equal(sdk.evaluate(text).verification.independently_verified_by_nearmitra, false);
    assert.deepEqual(sdk.evaluate(sdk.serialize(sdk.validate(text))), sdk.evaluate(text));
  });
}
test('SDK and UI use identical v1 byte/event limits and invalid-field messages', () => {
  assert.equal(sdk.MAX_BYTES, browserEngine.MAX_BYTES); assert.equal(sdk.MAX_EVENTS, browserEngine.MAX_EVENTS);
  const file = browserEngine.fromBatch(fixtures.get('match'));
  file.batch.camera.crossings = Array(sdk.MAX_EVENTS + 1).fill(file.batch.camera.crossings[0]);
  for (const input of ['{bad', ' '.repeat(sdk.MAX_BYTES + 1), JSON.stringify(file)]) {
    let message;
    try { browserEngine.parse(input); } catch (error) { message = error.message; }
    assert.throws(() => sdk.validate(input), { message });
    assert.throws(() => sdk.evaluate(input), { message });
  }
});
test('SDK reads the documented example with unchanged exported decision semantics', () => {
  const dir = path.resolve(__dirname, '../../../scripts/testing/legacy/replay-experiments');
  assert.deepEqual(sdk.evaluate(fs.readFileSync(path.join(dir, 'college-batch.experiment.json'), 'utf8')), JSON.parse(fs.readFileSync(path.join(dir, 'college-batch.decision.json'), 'utf8')));
});
