// Versioned replay file adapter. No file system, network, DOM or live providers.
(function (root, factory) {
  const api = factory(typeof module === 'object' && module.exports ? require('./batch-replay.js') : root.NearMitraBatchReplay);
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.NearMitraReplayExperiment = api;
})(typeof globalThis !== 'undefined' ? globalThis : this, function (evaluator) {
  'use strict';
  const VERSION = 1, MAX_BYTES = 65536, MAX_EVENTS = 256;
  const own = (v, key) => Object.prototype.hasOwnProperty.call(v, key);
  function object(value, path) {
    if (!value || typeof value !== 'object' || Array.isArray(value)) throw Error(`${path} must be a JSON object.`);
    return value;
  }
  function required(value, key, path) {
    if (!own(value, key)) throw Error(`Missing required field ${path}.${key}. Use null for a deliberately missing observation.`);
    return value[key];
  }
  function text(value, path, limit = 128) {
    if (typeof value !== 'string' || !value.trim() || value.length > limit) throw Error(`${path} must be non-empty text of at most ${limit} characters.`);
    return value;
  }
  function time(value, path) {
    if (!Number.isSafeInteger(value) || value < 0) throw Error(`${path} must be a non-negative integer in replay milliseconds.`);
    return value;
  }
  function weight(value, path, positive = false) {
    if (!Number.isFinite(value) || value < 0 || (positive && value === 0) || !Number.isSafeInteger(Math.round(value * 1e6)) || Math.abs(Math.round(value * 1e6) / 1e6 - value) >= 1e-10) throw Error(`${path} must be a ${positive ? 'positive' : 'non-negative'} numeric kg value with at most six decimal places in the supported range.`);
    return value;
  }
  function boolean(value, path) {
    if (typeof value !== 'boolean') throw Error(`${path} must be true or false.`);
    return value;
  }
  function scale(value, path) {
    if (value === null) return null;
    object(value, path);
    return { batch_id: text(value.batch_id, `${path}.batch_id`), at_ms: time(value.at_ms, `${path}.at_ms`), weight_kg: weight(value.weight_kg, `${path}.weight_kg`) };
  }
  function normalize(input) {
    object(input, 'experiment');
    if (input.schema_version !== VERSION) throw Error('Unsupported schema_version. Use schema_version: 1.');
    if (input.kind !== 'nearmitra.replay.experiment' || input.mode !== 'replay') throw Error('Use kind: "nearmitra.replay.experiment" and mode: "replay". Live inputs are not supported.');
    object(input.units, 'units');
    if (input.units.weight !== 'kg' || input.units.time !== 'ms') throw Error('Invalid units. Use units.weight: "kg" and units.time: "ms". Convert values before importing.');
    const source = object(input.source, 'source'), b = object(input.batch, 'batch');
    const batch = {
      batch_id: text(b.batch_id, 'batch.batch_id'),
      item_weight_kg: weight(b.item_weight_kg, 'batch.item_weight_kg', true),
      tolerance_kg: weight(b.tolerance_kg, 'batch.tolerance_kg'),
      direction: b.direction,
      max_age_ms: time(b.max_age_ms, 'batch.max_age_ms'), clock_ms: time(b.clock_ms, 'batch.clock_ms'),
      baseline: scale(required(b, 'baseline', 'batch'), 'batch.baseline'),
      final: scale(required(b, 'final', 'batch'), 'batch.final'), camera: null
    };
    if (batch.direction !== 'right') throw Error('batch.direction must be "right" for this replay version.');
    const camera = required(b, 'camera', 'batch');
    if (camera !== null) {
      object(camera, 'batch.camera');
      if (!Array.isArray(camera.crossings) || camera.crossings.length > MAX_EVENTS) throw Error(`batch.camera.crossings must be an array of at most ${MAX_EVENTS} events (including duplicates).`);
      batch.camera = {
        batch_id: text(camera.batch_id, 'batch.camera.batch_id'), at_ms: time(camera.at_ms, 'batch.camera.at_ms'),
        complete: boolean(camera.complete, 'batch.camera.complete'), verified: boolean(camera.verified, 'batch.camera.verified'),
        crossings: camera.crossings.map((e, i) => {
          const p = `batch.camera.crossings[${i}]`; object(e, p);
          if (!['right', 'left'].includes(e.direction)) throw Error(`${p}.direction must be "right" or "left".`);
          return { id: text(e.id, `${p}.id`), batch_id: text(e.batch_id, `${p}.batch_id`), at_ms: time(e.at_ms, `${p}.at_ms`), direction: e.direction, eligible: boolean(e.eligible, `${p}.eligible`) };
        }).sort((a, b) => a.at_ms - b.at_ms)
      };
    }
    // Explicit whitelist: no live URLs, extra fields or trust claims are carried
    // into the normalized experiment. Descriptions remain untrusted file text.
    return { kind: 'nearmitra.replay.experiment', schema_version: VERSION, mode: 'replay', units: { weight: 'kg', time: 'ms' }, source: { label: text(source.label, 'source.label', 256), verification_note: text(source.verification_note, 'source.verification_note', 2048) }, batch };
  }
  function parse(input) {
    if (typeof input !== 'string') throw Error('Choose a local UTF-8 JSON experiment file.');
    if (new TextEncoder().encode(input).length > MAX_BYTES) throw Error('Experiment exceeds the 64 KiB file limit. Reduce metadata/events.');
    let value;
    try { value = JSON.parse(input.replace(/^\uFEFF/, '')); } catch { throw Error('Malformed JSON. Check quotes, commas and closing braces.'); }
    return normalize(value);
  }
  function fromBatch(batch, label = 'Bundled replay fixture') {
    return normalize({ kind: 'nearmitra.replay.experiment', schema_version: VERSION, mode: 'replay', units: { weight: 'kg', time: 'ms' }, source: { label, verification_note: batch.provenance || 'Replay input declaration; not independent NearMitra verification.' }, batch });
  }
  function serialize(input) {
    const normalized = normalize(input), encoder = new TextEncoder();
    const pretty = JSON.stringify(normalized, null, 2) + '\n';
    if (encoder.encode(pretty).length <= MAX_BYTES) return pretty;
    // Pretty-printing a valid compact input can exceed the import bound. Keep
    // large exports compact so exported experiments remain importable.
    const compact = JSON.stringify(normalized);
    if (encoder.encode(compact).length > MAX_BYTES) throw Error('Normalized experiment exceeds 64 KiB. Reduce metadata/events before export.');
    return compact;
  }
  function report(input, origin = 'imported_file') {
    const experiment = normalize(input), decision = evaluator.evaluate(experiment.batch, experiment.batch.clock_ms);
    return { kind: 'nearmitra.replay.decision', schema_version: VERSION, experiment_schema_version: VERSION, ...decision, units: experiment.units, input_origin: origin === 'bundled_fixture' ? origin : 'imported_file', source: experiment.source,
      verification: { camera_declared_verified: experiment.batch.camera?.verified ?? null, independently_verified_by_nearmitra: false, basis: 'Input declaration only. Replay does not independently verify camera recognition or physical weight.' } };
  }
  return { VERSION, MAX_BYTES, MAX_EVENTS, normalize, parse, serialize, fromBatch, report };
});
