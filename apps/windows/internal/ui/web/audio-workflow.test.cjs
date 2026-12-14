const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

test('audio workflow control visibly reflects backend opt-in without probing AI', async () => {
  const source = fs.readFileSync(path.join(__dirname, 'app.js'), 'utf8');
  const code = source.slice(source.indexOf('async function loadAudioActivityWorkflow('), source.indexOf('async function loadWirelessOutputs('));
  const checkbox = {}, status = {}, calls = [];
  let enabled = false;
  const ctx = vm.createContext({
    callElement: id => id === 'audioActivityWorkflowEnabled' ? checkbox : status,
    fetch: async (url, options) => {
      calls.push(url);
      assert.equal(url, '/api/audio/activity-workflow');
      if (options.method === 'POST') {
        assert.equal(options.headers['X-NearMitra-Workflow'], 'local-ollama');
        enabled = JSON.parse(options.body).enabled;
      }
      return { ok: true, json: async () => ({ enabled }) };
    }
  });
  vm.runInContext(code, ctx);
  assert.equal(calls.length, 0);
  await vm.runInContext('loadAudioActivityWorkflow()', ctx);
  assert.equal(checkbox.checked, false);
  assert.match(status.textContent, /^OFF/);
  await vm.runInContext('setAudioActivityWorkflow(true)', ctx);
  assert.equal(checkbox.checked, true);
  assert.match(status.textContent, /^ON.*inference is not tested/);
});
