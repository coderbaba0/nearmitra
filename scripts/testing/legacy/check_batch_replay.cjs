const localAPI = require('./local-api.cjs').createLocalClient();
const fetch = localAPI.fetch;
// Current embedded Windows UI through installed Edge; no hardware/dependencies.
const fs = require('node:fs'), path = require('node:path'), assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const fixtures = require('../../../apps/windows/internal/ui/web/batch-replay-fixtures.js');
const experiments = require('../../../apps/windows/internal/ui/web/replay-experiment.js');
const root = path.resolve(__dirname, '../../..'), output = path.join(root, 'nearmitra-windows-app/build/replay-lab');
const base = 'http://127.0.0.1:43880', pause = ms => new Promise(resolve => setTimeout(resolve, ms));
async function until(fn) { for (let i = 0; i < 100; i++) { if (await fn()) return; await pause(100); } throw Error('Timed out'); }
async function json(url) { const r = await fetch(url); if (!r.ok) throw Error('HTTP ' + r.status); return r.json(); }
(async () => {
  fs.mkdirSync(output, { recursive: true });
  let ws, child; const pending = new Map(), requests = []; let id = 0;
  const cliParity = process.argv.includes('--cli-parity'), parityCases = [], parityErrors = [];
  const cli = path.join(root, 'integrations/cli/experiment/main.cjs');
  function cliCall(command, file) { return spawnSync(process.execPath, [cli, command, file], { encoding: 'utf8', timeout: 10000 }); }
  async function compareCLI(file, report, name) {
    const valid = cliCall('validate', file); assert.equal(valid.status, 0, valid.stderr);
    const result = cliCall('evaluate', file); assert.equal(result.status, 0, result.stderr); assert.equal(result.stderr, '');
    assert.deepEqual(JSON.parse(result.stdout), report);
    parityCases.push({ case: name, full_report_equal: true, validation_exit: valid.status, evaluation_exit: result.status, report });
  }
  try {
    await until(async () => { try { return (await fetch(base + '/batch-replay.js')).ok; } catch { return false; } });
    if (cliParity) {
      for (const asset of ['batch-replay.js', 'replay-experiment.js']) assert.equal(await (await fetch(base + '/' + asset)).text(), fs.readFileSync(path.join(root, 'apps/windows/internal/ui/web', asset), 'utf8'), 'Built UI and CLI must use current identical engine source');
      const python = spawnSync(process.env.NEARMITRA_TEST_PYTHON || 'python', [path.join(root, 'examples/experiment-sdk/from_csv.py'), '--node', process.execPath], { encoding: 'utf8', timeout: 20000 });
      assert.equal(python.status, 0, python.stderr);
    }
    const before = (await json(base + '/api/resources/workspace')).workspace;
    const profile = path.join(output, 'edge-' + Date.now());
    child = spawn('C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe', ['--headless=new', '--no-first-run', '--no-default-browser-check', '--remote-debugging-address=127.0.0.1', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { windowsHide: true, stdio: 'ignore' });
    await until(() => fs.existsSync(path.join(profile, 'DevToolsActivePort')));
    const port = fs.readFileSync(path.join(profile, 'DevToolsActivePort'), 'utf8').split('\n')[0];
    const targets = await json('http://127.0.0.1:' + port + '/json/list');
    ws = new WebSocket(targets.find(t => t.type === 'page').webSocketDebuggerUrl);
    await new Promise((resolve, reject) => { ws.onopen = resolve; ws.onerror = reject; });
    ws.onmessage = e => {
      const p = JSON.parse(e.data);
      if (p.method === 'Network.requestWillBeSent') requests.push({ url: p.params.request.url, method: p.params.request.method, initiator: JSON.stringify(p.params.initiator) });
      const item = pending.get(p.id);
      if (item) { pending.delete(p.id); clearTimeout(item.timer); p.error ? item.reject(Error(JSON.stringify(p.error))) : item.resolve(p.result); }
    };
    function send(method, params = {}) { return new Promise((resolve, reject) => { const n = ++id, timer = setTimeout(() => reject(Error('CDP timeout')), 15000); pending.set(n, { resolve, reject, timer }); ws.send(JSON.stringify({ id: n, method, params })); }); }
    async function evaluate(expression) { const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true }); if (r.exceptionDetails) throw Error(JSON.stringify(r.exceptionDetails)); return r.result.value; }
    await send('Page.enable'); await send('Network.enable'); await send('Page.navigate', { url: await localAPI.browserURL() });
    await until(() => evaluate("document.getElementById('batchReplayScenario')?.options.length === 7"));
    await evaluate("Array.from(document.querySelectorAll('button')).find(b => b.getAttribute('onclick') === \"switchTab('iot')\").click()");
    await evaluate("document.getElementById('workspaceReplayTab')?.click(); if(!document.getElementById('batchReplayLab').open)document.querySelector('#batchReplayLab > summary').click()");
    assert.equal(await evaluate("document.getElementById('batchReplayLab').open && document.getElementById('batchReplayRun').getBoundingClientRect().height > 0"), true);
    const cases = [];
    for (const scenario of fixtures.scenarios) {
      await evaluate(`document.getElementById('batchReplayScenario').value = ${JSON.stringify(scenario.id)}; document.getElementById('batchReplayScenario').dispatchEvent(new Event('change')); document.getElementById('batchReplayRun').click()`);
      const first = await evaluate("document.getElementById('batchReplayResult').textContent");
      const timeline = await evaluate("document.getElementById('batchReplayTimeline').textContent");
      const decision = JSON.parse(first);
      assert.equal(decision.status, scenario.expected);
      assert.equal(JSON.parse(timeline).mode, 'REPLAY ONLY');
      await evaluate("document.getElementById('batchReplayRun').click()");
      assert.equal(await evaluate("document.getElementById('batchReplayResult').textContent"), first);
      assert.equal(await evaluate("document.getElementById('batchReplayTimeline').textContent"), timeline);
      cases.push({ scenario: scenario.id, expected: scenario.expected, actual: decision, repeated_result_identical: true });
    }
    let interoperability;
    if (process.argv.includes('--experiments')) {
      const exportsDir = path.join(output, 'experiment-exports-' + Date.now());
      fs.mkdirSync(exportsDir, { recursive: true });
      await send('Browser.setDownloadBehavior', { behavior: 'allow', downloadPath: exportsDir });
      async function selectBundled(id) {
        await evaluate(`document.getElementById('batchReplayScenario').value = ${JSON.stringify(id)}; document.getElementById('batchReplayScenario').dispatchEvent(new Event('change')); document.getElementById('batchReplayRun').click()`);
      }
      async function importFile(file, success = true) {
        const doc = await send('DOM.getDocument');
        const input = await send('DOM.querySelector', { nodeId: doc.root.nodeId, selector: '#batchReplayImport' });
        await send('DOM.setFileInputFiles', { nodeId: input.nodeId, files: [file] });
        await until(() => evaluate(success ? "document.getElementById('batchReplayScenario').value === '__imported' && !batchReplayInputError" : "document.getElementById('batchReplayImportStatus').textContent.startsWith('Import/input error:')"));
      }
      await selectBundled('match');
      const bundled = JSON.parse(await evaluate("document.getElementById('batchReplayResult').textContent"));
      await evaluate("document.getElementById('batchReplayExportInputs').click(); document.getElementById('batchReplayExportReport').click()");
      const inputsPath = path.join(exportsDir, 'replay-replay-match-001.experiment.json');
      const reportPath = path.join(exportsDir, 'replay-replay-match-001.decision.json');
      await until(() => fs.existsSync(inputsPath) && fs.existsSync(reportPath));
      const savedInput = experiments.parse(fs.readFileSync(inputsPath, 'utf8'));
      const savedReport = JSON.parse(fs.readFileSync(reportPath, 'utf8'));
      assert.equal(savedReport.verification.independently_verified_by_nearmitra, false);
      await importFile(inputsPath);
      assert.equal(await evaluate("document.getElementById('batchReplayExportReport').disabled"), true);
      assert.match(await evaluate("document.getElementById('batchReplayInputSummary').textContent"), /not independently verified/);
      await evaluate("document.getElementById('batchReplayRun').click()");
      const reimported = JSON.parse(await evaluate("document.getElementById('batchReplayResult').textContent"));
      if (cliParity) await compareCLI(inputsPath, reimported, 'exported-then-reimported matching input');
      const keys = ['status', 'reason', 'camera_count', 'expected_weight_kg', 'measured_change_kg', 'difference_kg', 'tolerance_kg'];
      for (const key of keys) assert.equal(reimported[key], bundled[key]);
      assert.equal(reimported.input_origin, 'imported_file');
      const importedCases = [];
      for (const scenario of fixtures.scenarios) {
        const file = path.join(exportsDir, scenario.id + '.input.json');
        fs.writeFileSync(file, JSON.stringify(experiments.fromBatch(fixtures.get(scenario.id))));
        await importFile(file);
        await evaluate("document.getElementById('batchReplayRun').click()");
        const report = JSON.parse(await evaluate("document.getElementById('batchReplayResult').textContent"));
        assert.equal(report.status, scenario.expected);
        assert.equal(report.verification.independently_verified_by_nearmitra, false);
        if (cliParity) await compareCLI(file, report, scenario.id);
        importedCases.push({ scenario: scenario.id, expected: scenario.expected, observed: report.status });
      }
      const badUnits = JSON.parse(JSON.stringify(savedInput)); badUnits.units.weight = 'grams';
      const badVersion = JSON.parse(JSON.stringify(savedInput)); badVersion.schema_version = 2;
      const missingField = JSON.parse(JSON.stringify(savedInput)); delete missingField.batch.final;
      const invalidCases = [];
      for (const [name, body, expected] of [['malformed', '{bad', 'Malformed JSON'], ['version', JSON.stringify(badVersion), 'schema_version'], ['units', JSON.stringify(badUnits), 'Invalid units'], ['missing-field', JSON.stringify(missingField), 'batch.final']]) {
        const file = path.join(exportsDir, name + '.json'); fs.writeFileSync(file, body);
        await importFile(file, false);
        const message = await evaluate("document.getElementById('batchReplayImportStatus').textContent");
        assert.ok(message.includes(expected));
        assert.equal(await evaluate("document.getElementById('batchReplayRun').disabled && document.getElementById('batchReplayExportReport').disabled"), true);
        if (cliParity) {
          for (const command of ['validate', 'evaluate']) { const result = cliCall(command, file); assert.equal(result.status, 2); assert.equal(result.stdout, ''); const diagnostic = JSON.parse(result.stderr); assert.ok(message.includes(diagnostic.message)); }
          parityErrors.push({ case: name, ui_rejected: true, cli_validate_exit: 2, cli_evaluate_exit: 2, diagnostic_matches_ui: true });
        }
        invalidCases.push({ case: name, rejected: true, message });
      }
      await importFile(path.join(root, 'scripts/testing/legacy/replay-experiments/college-batch.experiment.json'));
      await evaluate("document.getElementById('batchReplayRun').click(); document.getElementById('batchReplayExportInputs').click(); document.getElementById('batchReplayExportReport').click()");
      const collegeReportPath = path.join(exportsDir, 'replay-college-lab-001.decision.json');
      await until(() => fs.existsSync(collegeReportPath));
      assert.deepEqual(JSON.parse(fs.readFileSync(collegeReportPath, 'utf8')), JSON.parse(fs.readFileSync(path.join(root, 'scripts/testing/legacy/replay-experiments/college-batch.decision.json'), 'utf8')));
      if (cliParity) {
        await compareCLI(path.join(root, 'scripts/testing/legacy/replay-experiments/college-batch.experiment.json'), JSON.parse(await evaluate("document.getElementById('batchReplayResult').textContent")), 'documented college JSON');
        const pythonInput = path.join(root, 'nearmitra-windows-app/build/experiment-sdk/python/experiment.json');
        await importFile(pythonInput); await evaluate("document.getElementById('batchReplayRun').click()");
        await compareCLI(pythonInput, JSON.parse(await evaluate("document.getElementById('batchReplayResult').textContent")), 'Python CSV generated input');
      }
      interoperability = { bundled_export_reimport_same_decision_and_numbers: true, imported_cases: importedCases, invalid_inputs: invalidCases, actual_download_directory: exportsDir, college_pair_matches_export: true };
    }
    const after = (await json(base + '/api/resources/workspace')).workspace;
    for (const name of ['scale', 'battery', 'ollama']) assert.deepEqual(after[name], before[name], 'Replay changed saved live ' + name);
    const forbidden = requests.filter(r => /\/api\/(iot\/scale|resources\/(scale\/read|check|select)|audio\/loopback|cctv\/box-crossing|ai\/generate)(\?|$)/.test(r.url) || r.method !== 'GET' && !r.url.endsWith('/api/resources/replay-result'));
    assert.deepEqual(forbidden, []);
    assert.equal(requests.filter(r => /^https?:/.test(r.url) && !r.url.endsWith('/api/resources/replay-result') && /batch-replay-ui.js|replay-experiment.js/.test(r.initiator)).length, 0);
    const localPublications = requests.filter(r => r.url.endsWith('/api/resources/replay-result')).length;
    const evidence = { mode: 'replay', built_desktop_ui: true, path: 'IoT > Resource Workspace > Replay mode — Camera + Scale Lab', cases, interoperability, cli_parity: cliParity ? { cases: parityCases, errors: parityErrors, ignored_report_fields: [], identical_built_engine_source: true } : undefined, forbidden_live_action_requests: 0, replay_initiated_network_requests: localPublications, local_result_publications: localPublications, replay_initiated_live_provider_requests: 0, saved_live_resources_unchanged: true, physical_camera_and_scale: 'NOT RUN; replay only' };
    const evidencePath = cliParity ? path.join(root, 'nearmitra-windows-app/build/experiment-sdk/ui-cli-parity.json') : path.join(output, interoperability ? 'experiment-ui-evidence.json' : 'ui-evidence.json');
    fs.writeFileSync(evidencePath, JSON.stringify(evidence, null, 2));
    console.log(cliParity ? JSON.stringify({ built_ui_cli_full_report_parity: parityCases.length, invalid_input_parity: parityErrors.length, ignored_fields: [], live_provider_requests: 0, evidence: evidencePath }) : JSON.stringify(evidence, null, 2));
  } finally {
    if (ws?.readyState === WebSocket.OPEN) ws.close();
    if (child) child.kill();
    for (const item of pending.values()) clearTimeout(item.timer);
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
