const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

test('My AI local check is explicit, metadata-only and displays the checked model', async () => {
  const source = fs.readFileSync(path.join(__dirname, 'app.js'), 'utf8');
  const action = source.slice(source.indexOf('async function checkLocalOllama()'), source.indexOf('async function testAIConnection()'));
  const calls = [];
  const button = { disabled: false }, output = { textContent: '' };
  const context = vm.createContext({
    document: { getElementById: id => id === 'checkLocalOllamaButton' ? button : output },
    fetch: async url => {
      calls.push(url);
      assert.equal(button.disabled, true);
      return { ok: true, json: async () => ({ local_ollama_capability: {
        status: 'available', model: 'checked:latest', reason: 'Inference has not been tested.', observed_at: '2026-12-05T06:00:00Z'
      } }) };
    }
  });
  vm.runInContext(action, context);
  assert.equal(calls.length, 0);
  await vm.runInContext('checkLocalOllama()', context);
  assert.deepEqual(calls, ['/api/ai/get-config?check_local_ollama=1']);
  assert.match(output.textContent, /available.*checked:latest.*Inference has not been tested/);
  assert.equal(button.disabled, false);
});
