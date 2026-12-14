const test = require('node:test'), assert = require('node:assert/strict');
const fs = require('node:fs'), os = require('node:os'), path = require('node:path');
const { spawnSync } = require('node:child_process');
const sdk = require('../experiments/experiments.cjs');
const fixtures = require('../../../apps/windows/internal/ui/web/batch-replay-fixtures.js');
const engine = require('../../../apps/windows/internal/ui/web/replay-experiment.js');
const root = path.resolve(__dirname, '../../..'), cli = path.join(__dirname, 'main.cjs');
function directory(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'NearMitra-experiment-cli-'));
  t.after(() => {
    const target = fs.realpathSync(dir);
    assert.equal(path.dirname(target).toLowerCase(), fs.realpathSync(os.tmpdir()).toLowerCase());
    assert.ok(path.basename(target).startsWith('NearMitra-experiment-cli-'));
    fs.rmSync(target, { recursive: true, force: true });
  });
  return dir;
}
function call(...args) { return spawnSync(process.execPath, [cli, ...args], { encoding: 'utf8', timeout: 10000 }); }
for (const scenario of fixtures.scenarios) {
  test(`CLI ${scenario.id}: valid outcome exits zero and equals shared report`, t => {
    const file = path.join(directory(t), 'experiment.json');
    const text = engine.serialize(engine.fromBatch(fixtures.get(scenario.id))); fs.writeFileSync(file, text);
    const valid = call('validate', file); assert.equal(valid.status, 0); assert.equal(valid.stderr, ''); assert.equal(JSON.parse(valid.stdout).valid, true);
    const result = call('evaluate', file); assert.equal(result.status, 0); assert.equal(result.stderr, '');
    assert.deepEqual(JSON.parse(result.stdout), sdk.evaluate(text));
    assert.equal(fs.readFileSync(file, 'utf8'), text);
  });
}
test('CLI invalid input, I/O, and usage are failures with empty stdout and actionable stderr', t => {
  const dir = directory(t), file = path.join(dir, 'input.json');
  for (const [body, message] of [
    ['{bad', 'Malformed JSON'],
    [' '.repeat(sdk.MAX_BYTES + 1), '64 KiB'],
    [JSON.stringify({ ...engine.fromBatch(fixtures.get('match')), schema_version: 999 }), 'schema_version'],
    [JSON.stringify({ ...engine.fromBatch(fixtures.get('match')), units: { weight: 'g', time: 'ms' } }), 'Invalid units']
  ]) {
    fs.writeFileSync(file, body);
    for (const command of ['validate', 'evaluate']) { const r = call(command, file); assert.equal(r.status, 2); assert.equal(r.stdout, ''); assert.ok(JSON.parse(r.stderr).message.includes(message)); }
  }
  const absent = call('evaluate', path.join(dir, 'absent.json')); assert.equal(absent.status, 3); assert.equal(absent.stdout, '');
  assert.equal(call('evaluate', dir).status, 3);
  assert.equal(call('unknown', file).status, 64);
  assert.equal(call('evaluate', file, '--output', file).status, 64);
});
test('CLI explicit output is UTF-8 JSON identical to stdout; no output file is implicit', t => {
  const dir = directory(t), input = path.join(dir, 'input.json'), output = path.join(dir, 'report.json');
  fs.writeFileSync(input, engine.serialize(engine.fromBatch(fixtures.get('match'))));
  assert.equal(call('evaluate', input).status, 0); assert.deepEqual(fs.readdirSync(dir), ['input.json']);
  const r = call('evaluate', input, '--output', output); assert.equal(r.status, 0); assert.equal(fs.readFileSync(output, 'utf8'), r.stdout);
  const failed = call('evaluate', input, '--output', path.join(dir, 'absent', 'report.json')); assert.equal(failed.status, 3); assert.equal(failed.stdout, '');
});
test('CLI works with network/process providers blocked and does not initialize Windows settings', t => {
  const dir = directory(t), preload = path.join(dir, 'offline.cjs'), input = path.join(dir, 'input.json'), config = path.join(dir, 'empty-appdata');
  fs.writeFileSync(input, engine.serialize(engine.fromBatch(fixtures.get('match'))));
  fs.writeFileSync(preload, "const M=require('node:module'),load=M._load;M._load=function(n,...a){if(/^(node:)?(https?|net|tls|child_process)$/.test(n))throw Error('Provider access blocked');return load.call(this,n,...a);};");
  const r = spawnSync(process.execPath, ['--require', preload, cli, 'evaluate', input], { encoding: 'utf8', env: { ...process.env, APPDATA: config, USERPROFILE: config }, timeout: 10000 });
  assert.equal(r.status, 0, r.stderr); assert.equal(JSON.parse(r.stdout).status, 'MATCH'); assert.equal(fs.existsSync(config), false);
});
test('Python CSV adapter generates v1 input and reads only NearMitra decisions', t => {
  const python = process.env.NEARMITRA_TEST_PYTHON || 'python';
  const version = spawnSync(python, ['--version'], { encoding: 'utf8' });
  if (version.error) { t.skip('Python example NOT RUN: local Python 3.9+ required'); return; }
  const dir = directory(t), script = path.join(root, 'examples/experiment-sdk/from_csv.py');
  for (const extra of [[], ['--tolerance-kg', '0', '--item-weight-kg', '4'], ['--no-camera-verified']]) {
    const r = spawnSync(python, [script, '--node', process.execPath, '--output-dir', dir, ...extra], { encoding: 'utf8', timeout: 20000 });
    assert.equal(r.status, 0, r.stderr);
    const text = fs.readFileSync(path.join(dir, 'experiment.json'), 'utf8'), report = JSON.parse(fs.readFileSync(path.join(dir, 'decision.json'), 'utf8'));
    assert.deepEqual(report, sdk.evaluate(text));
    assert.equal(report.status, extra.length === 0 ? 'MATCH' : extra.includes('--no-camera-verified') ? 'INCONCLUSIVE' : 'MISMATCH');
    assert.equal(report.verification.independently_verified_by_nearmitra, false);
  }
});
