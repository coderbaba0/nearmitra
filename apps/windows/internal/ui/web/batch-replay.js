// Pure Replay Lab decision logic. No live state, clock, HTTP, video or storage.
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.NearMitraBatchReplay = api;
})(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  'use strict';
  // Integer micro-kilograms avoid floating point errors at tolerance boundaries.
  function mass(value) {
    if (!Number.isFinite(value) || value < 0) return null;
    const units = Math.round(value * 1e6);
    return Number.isSafeInteger(units) && Math.abs(units / 1e6 - value) < 1e-10 ? units : null;
  }
  const validTime = value => Number.isSafeInteger(value) && value >= 0;
  function evaluate(batch, clockMS) {
    const result = { mode: 'replay', batch_id: batch?.batch_id || '', evaluated_at_ms: clockMS, status: 'INCONCLUSIVE', reason: '', camera_count: null, expected_weight_kg: null, measured_change_kg: null, difference_kg: null, tolerance_kg: batch?.tolerance_kg ?? null };
    const fail = reason => ({ ...result, reason });
    if (!batch || typeof batch.batch_id !== 'string' || !batch.batch_id || !validTime(clockMS) || !validTime(batch.max_age_ms)) return fail('Invalid batch identity or replay clock/freshness configuration.');
    const perItem = mass(batch.item_weight_kg), tolerance = mass(batch.tolerance_kg);
    if (perItem === null || perItem === 0 || tolerance === null || batch.direction !== 'right') return fail('Configure a positive item weight, non-negative batch tolerance in kg and rightward direction.');
    const { camera, baseline, final } = batch;
    function observationError(name, observation) {
      if (!observation) return `Required ${name} observation is missing.`;
      if (observation.batch_id !== batch.batch_id) return `${name} observation belongs to another batch.`;
      if (!validTime(observation.at_ms) || observation.at_ms > clockMS) return `${name} observation has an invalid/future replay time.`;
      if (clockMS - observation.at_ms > batch.max_age_ms) return `${name} observation is stale on the replay clock.`;
      return '';
    }
    const cameraError = observationError('camera', camera);
    if (cameraError) return fail(cameraError);
    if (!Array.isArray(camera.crossings) || camera.crossings.length > 256) return fail('Camera crossing sequence is missing or exceeds the bounded replay limit.');
    const seen = new Map(); let count = 0;
    for (const event of camera.crossings) {
      if (!event || event.batch_id !== batch.batch_id) return fail('A camera crossing belongs to another batch.');
      if (typeof event.id !== 'string' || !event.id || !validTime(event.at_ms) || event.at_ms > camera.at_ms || typeof event.eligible !== 'boolean' || !['right', 'left'].includes(event.direction)) return fail('Invalid crossing identity, eligibility or replay time.');
      const signature = JSON.stringify([event.at_ms, event.direction, event.eligible]);
      if (seen.has(event.id)) {
        if (seen.get(event.id) !== signature) return fail('Conflicting observations use the same crossing ID.');
        continue;
      }
      seen.set(event.id, signature);
      if (event.eligible && event.direction === batch.direction) count++;
    }
    const expected = count * perItem;
    if (!Number.isSafeInteger(expected)) return fail('Expected weight exceeds the supported numeric range.');
    result.camera_count = count;
    result.expected_weight_kg = expected / 1e6;
    if (camera.verified !== true || camera.complete !== true) return fail('Camera result is unverified or incomplete; replay counts cannot establish a verified batch.');
    for (const [name, observation] of [['baseline', baseline], ['final', final]]) {
      const reason = observationError(name, observation);
      if (reason) return fail(reason);
    }
    const start = mass(baseline.weight_kg), end = mass(final.weight_kg);
    if (start === null || end === null) return fail('Scale data requires non-negative numeric weight_kg.');
    if (baseline.at_ms > camera.at_ms || camera.at_ms > final.at_ms || camera.crossings.some(e => e.at_ms < baseline.at_ms)) return fail('Baseline, crossings, camera completion and final reading are not ordered on the replay timeline.');
    result.measured_change_kg = (end - start) / 1e6;
    if (!Number.isSafeInteger(end - start - expected)) return fail('Weight difference exceeds the supported numeric range.');
    result.difference_kg = (end - start - expected) / 1e6;
    result.status = Math.abs(end - start - expected) <= tolerance ? 'MATCH' : 'MISMATCH';
    result.reason = result.status === 'MATCH' ? 'Measured weight change is within the configured absolute batch tolerance.' : 'Measured weight change exceeds the configured absolute batch tolerance.';
    return result;
  }
  return { evaluate };
});
