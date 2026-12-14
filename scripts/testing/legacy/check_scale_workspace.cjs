const localAPI = require('./local-api.cjs').createLocalClient();
const fetch = localAPI.fetch;
// Opt-in current desktop + real stdio MCP + installed Edge test. No packages,
// hardware, model downloads, camera, tare, or control requests are involved.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const http = require('node:http');
const { spawn } = require('node:child_process');
const { createInterface } = require('node:readline');
const scaleInputs = require('../../../apps/windows/internal/ui/web/pilot-replay-inputs.js').scale;
const root = path.resolve(__dirname, '../../..'), output = path.join(root, 'nearmitra-windows-app/build/scale-workspace');
const base = 'http://127.0.0.1:43880';
const pause = ms => new Promise(resolve => setTimeout(resolve, ms));
async function json(url, options) { const r = await fetch(url, options); if (!r.ok) throw Error('HTTP ' + r.status); return r.json(); }
async function until(fn) { for (let i = 0; i < 140; i++) { if (await fn()) return; await pause(100); } throw Error('Condition timed out'); }
(async () => {
  fs.mkdirSync(output, { recursive: true });
  let mode = 'positive', requests = [], evidence = [], ws, edge, mcp, oldConfig;
  const fixture = http.createServer((req, res) => {
    requests.push({ method: req.method, path: req.url, mode });
    if (req.method !== 'GET') { res.writeHead(405); res.end(); return; }
    if (mode === 'timeout') { const timer = setTimeout(() => res.end('{"weight_kg":99}'), 6500); timer.unref(); return; }
    res.setHeader('Content-Type', 'application/json');
    if (mode === 'failure') { res.writeHead(503); res.end('PRIVATE_BODY'); return; }
    res.end(mode === 'invalid' ? '{"other":1}' : mode === 'malformed' ? 'bad JSON' : JSON.stringify({ weight_kg: mode === 'zero' ? scaleInputs.zero_kg : scaleInputs.positive_kg, private: 'PRIVATE_BODY' }));
  });
  await new Promise(resolve => fixture.listen(0, '127.0.0.1', resolve));
  const fixtureURL = 'http://127.0.0.1:' + fixture.address().port + '/scale';
  let id = 0, pending = new Map();
  try {
    await until(async () => { try { return !!(await json(base + '/api/resources/workspace')).workspace.scale; } catch { return false; } });
    oldConfig = await json(base + '/api/iot/config');
    const configure = endpoint => json(base + '/api/iot/config', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...oldConfig, scale_url: endpoint }) });
    await configure(fixtureURL);
    mcp = spawn(path.join(output, 'NearMitra-MCP.exe'), [], { windowsHide: true, stdio: ['pipe', 'pipe', 'pipe'] });
    let rpcID = 0; const rpcPending = new Map(); let stderr = '';
    mcp.stderr.on('data', data => { stderr += data; });
    createInterface({ input: mcp.stdout }).on('line', line => {
      const p = JSON.parse(line), item = rpcPending.get(p.id);
      if (item) { clearTimeout(item.timer); rpcPending.delete(p.id); p.error ? item.reject(Error(JSON.stringify(p.error))) : item.resolve(p.result); }
    });
    function rpc(method, params) { return new Promise((resolve, reject) => {
      const n = ++rpcID, timer = setTimeout(() => reject(Error('MCP timeout')), 5000);
      rpcPending.set(n, { resolve, reject, timer }); mcp.stdin.write(JSON.stringify({ jsonrpc: '2.0', id: n, method, params }) + '\n');
    }); }
    await rpc('initialize', { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: 'scale-fixture', version: '1' } });
    mcp.stdin.write('{"jsonrpc":"2.0","method":"notifications/initialized"}\n');
    const tools = await rpc('tools/list', {}); for (const name of ['get_windows_resource_workspace','get_windows_audio_activity','list_windows_capabilities']) assert.ok(tools.tools.some(t => t.name === name));
    const saved = async () => (await rpc('tools/call', { name: 'get_windows_resource_workspace', arguments: {} })).structuredContent;
    assert.equal((await saved()).scale.last_success, undefined);
    assert.equal(requests.length, 0);

    const profile = path.join(output, 'edge-' + Date.now());
    edge = spawn('C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe', ['--headless=new', '--no-first-run', '--no-default-browser-check', '--remote-debugging-address=127.0.0.1', '--remote-debugging-port=0', '--user-data-dir=' + profile, 'about:blank'], { windowsHide: true, stdio: 'ignore' });
    await until(() => fs.existsSync(path.join(profile, 'DevToolsActivePort')));
    const port = fs.readFileSync(path.join(profile, 'DevToolsActivePort'), 'utf8').split('\n')[0];
    const targets = await json('http://127.0.0.1:' + port + '/json/list');
    ws = new WebSocket(targets.find(t => t.type === 'page').webSocketDebuggerUrl);
    await new Promise((resolve, reject) => { ws.onopen = resolve; ws.onerror = reject; });
    ws.onmessage = e => { const p = JSON.parse(e.data), item = pending.get(p.id); if (item) { clearTimeout(item.timer); pending.delete(p.id); p.error ? item.reject(Error(JSON.stringify(p.error))) : item.resolve(p.result); } };
    function send(method, params = {}) { return new Promise((resolve, reject) => { const n = ++id, timer = setTimeout(() => reject(Error('CDP timeout')), 15000); pending.set(n, { resolve, reject, timer }); ws.send(JSON.stringify({ id: n, method, params })); }); }
    async function evaluate(expression) { const r = await send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true }); if (r.exceptionDetails) throw Error(JSON.stringify(r.exceptionDetails)); return r.result.value; }
    await send('Page.enable'); await send('Page.navigate', { url: await localAPI.browserURL() });
    await until(() => evaluate("typeof loadResourceWorkspace === 'function'"));
    await evaluate("Array.from(document.querySelectorAll('button')).find(b => b.getAttribute('onclick') === \"switchTab('iot')\").click()");
    await until(() => evaluate("!document.getElementById('resourceWorkspaceScaleRead').disabled"));
    for (const [name, expected, weight] of [['positive','success',12.75], ['failure','gateway_failure',12.75], ['zero','success',0], ['invalid','invalid_data',0], ['malformed','invalid_data',0], ['timeout','timeout',0]]) {
      mode = name; const before = requests.length;
      await evaluate("document.getElementById('resourceWorkspaceScaleRead').click(); document.getElementById('resourceWorkspaceScaleRead').click()");
      await until(() => evaluate('resourceScaleRequest === false'));
      const first = await saved(); assert.equal(first.available, true); assert.equal(first.scale.latest_attempt.status, expected); assert.equal(first.scale.last_success.weight_kg, weight);
      assert.equal(first.scale.stale, expected !== 'success');
      for (let i = 0; i < 3; i++) { assert.deepEqual((await saved()).scale, first.scale); }
      await json(base + '/api/resources/workspace'); assert.equal(requests.length - before, 1);
      const text = await evaluate("document.getElementById('resourceWorkspaceScale').textContent");
      assert.ok(text.includes(expected.replaceAll('_', ' '))); assert.ok(text.includes(weight + ' kg'));
      assert.ok(!JSON.stringify(first.scale).includes('PRIVATE_BODY')); assert.ok(!JSON.stringify(first.scale).includes(fixtureURL));
      evidence.push({ case: name, expected, observed: first.scale.latest_attempt.status, weight_kg: weight, stale: first.scale.stale, gateway_requests: requests.length - before, repeated_mcp_reads: 4, additional_requests_from_mcp: 0, ui: text });
    }
    mode = 'timeout'; const before = requests.length;
    await evaluate("document.getElementById('resourceWorkspaceScaleRead').click()");
    await until(() => requests.length > before);
    await configure(fixtureURL + '-changed');
    const changed = await saved(); assert.equal(changed.scale.last_success, undefined);
    await until(() => evaluate('resourceScaleRequest === false'));
    const after = await saved(); assert.equal(after.scale.last_success, undefined); assert.equal(after.scale.latest_attempt.status, 'not_requested');
    evidence.push({ case: 'configuration changed during request', observed: 'old result discarded', gateway_requests: requests.length - before });
    assert.ok(requests.every(r => r.method === 'GET' && r.path.startsWith('/scale')));
    const result = { built_desktop: true, actual_workspace_button: true, stdio_tools: tools.tools.map(t => t.name), evidence, total_gateway_requests: requests.length, tare_or_control_requests: 0, physical_scale: 'NOT RUN' };
    fs.writeFileSync(path.join(output, 'fixture-evidence.json'), JSON.stringify(result, null, 2));
    console.log(JSON.stringify(result, null, 2));
  } finally {
    if (oldConfig) await json(base + '/api/iot/config', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(oldConfig) });
    if (ws?.readyState === WebSocket.OPEN) ws.close();
    if (edge) edge.kill();
    if (mcp) { mcp.stdin.end(); setTimeout(() => mcp.kill(), 500).unref(); }
    fixture.closeAllConnections(); await new Promise(resolve => fixture.close(resolve));
    for (const item of pending.values()) clearTimeout(item.timer);
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
