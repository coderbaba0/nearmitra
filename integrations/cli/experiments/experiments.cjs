// Local Node entry point. The browser's existing adapter and evaluator remain
// the single source of truth; this module starts no UI, services or providers.
'use strict';
const engine = require('../../../apps/windows/internal/ui/web/replay-experiment.js');
function validate(jsonText) { return engine.parse(jsonText); }
function evaluate(jsonText) { return engine.report(validate(jsonText), 'imported_file'); }
module.exports = Object.freeze({
  VERSION: engine.VERSION, MAX_BYTES: engine.MAX_BYTES, MAX_EVENTS: engine.MAX_EVENTS,
  validate, evaluate, serialize: engine.serialize
});
