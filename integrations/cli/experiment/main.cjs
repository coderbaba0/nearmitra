#!/usr/bin/env node
'use strict';
const fs = require('node:fs'), path = require('node:path');
const sdk = require('../experiments/experiments.cjs');
class Failure extends Error { constructor(exitCode, code, message) { super(message); this.exitCode = exitCode; this.code = code; } }

// Bound bytes on the opened regular file, not just a pre-read path stat. A
// growing file cannot cause unbounded buffering; pipes/devices are not inputs.
function readExperiment(file) {
  const fd = fs.openSync(file, 'r');
  try {
    const stat = fs.fstatSync(fd);
    if (!stat.isFile()) throw new Failure(3, 'input_io', 'Input must be a local regular experiment file.');
    if (stat.size > sdk.MAX_BYTES) throw new Failure(2, 'invalid_input', 'Experiment exceeds the 64 KiB file limit. Reduce metadata/events.');
    const buffer = Buffer.alloc(sdk.MAX_BYTES + 1); let used = 0;
    while (used < buffer.length) { const n = fs.readSync(fd, buffer, used, buffer.length - used, null); if (!n) break; used += n; }
    if (used > sdk.MAX_BYTES) throw new Failure(2, 'invalid_input', 'Experiment exceeds the 64 KiB file limit. Reduce metadata/events.');
    // File.text() in the browser also decodes UTF-8 before the shared parse.
    return buffer.subarray(0, used).toString('utf8');
  } finally { fs.closeSync(fd); }
}
function options(args) {
  if (args.length === 1 && ['--help', '-h'].includes(args[0])) return { help: true };
  if (!['validate', 'evaluate'].includes(args[0]) || !args[1] || args[1].startsWith('--')) throw new Failure(64, 'usage', 'Use: node integrations/cli/experiment/main.cjs <validate|evaluate> FILE [--output FILE]. Use --help for JSON help.');
  const result = { command: args[0], input: args[1] };
  if (args.length === 4 && args[2] === '--output' && args[3]) result.output = args[3];
  else if (args.length !== 2) throw new Failure(64, 'usage', 'Expected one input file and optional --output FILE.');
  if (result.output && path.resolve(result.input).toLowerCase() === path.resolve(result.output).toLowerCase()) throw new Failure(64, 'usage', 'Output must differ from the experiment input file.');
  return result;
}
function main(args) {
  try {
    if (Number(process.versions.node.split('.')[0]) < 18) throw new Failure(3, 'runtime', 'Developer CLI requires Node.js 18 or newer; the Windows desktop does not require Node.');
    const opts = options(args); let result;
    if (opts.help) result = { kind: 'nearmitra.replay.cli_help', commands: ['validate FILE [--output FILE]', 'evaluate FILE [--output FILE]'], schema_version: sdk.VERSION, limits: { max_bytes: sdk.MAX_BYTES, max_events: sdk.MAX_EVENTS }, exit_codes: { 0: 'Success; MATCH, MISMATCH and INCONCLUSIVE are valid outcomes', 2: 'Invalid experiment input', 3: 'File I/O or execution failure', 64: 'Command usage error' } };
    else {
      const text = readExperiment(opts.input);
      try {
        if (opts.command === 'evaluate') result = sdk.evaluate(text);
        else {
          const normalized = sdk.validate(text);
          result = { kind: 'nearmitra.replay.validation', schema_version: sdk.VERSION, mode: 'replay', valid: true, batch_id: normalized.batch.batch_id, event_count: normalized.batch.camera?.crossings.length ?? 0, units: normalized.units, camera_present: normalized.batch.camera !== null, independently_verified_by_nearmitra: false, limits: { max_bytes: sdk.MAX_BYTES, max_events: sdk.MAX_EVENTS } };
        }
      } catch (err) { throw new Failure(2, 'invalid_input', err.message); }
    }
    const output = JSON.stringify(result, null, 2) + '\n';
    if (opts.output) fs.writeFileSync(opts.output, output, 'utf8');
    process.stdout.write(output);
    return 0;
  } catch (err) {
    process.stderr.write(JSON.stringify({ kind: 'nearmitra.replay.error', mode: 'replay', code: err.code || 'execution_error', message: err.message }) + '\n');
    return err.exitCode || 3;
  }
}
if (require.main === module) process.exitCode = main(process.argv.slice(2));
module.exports = { main };
