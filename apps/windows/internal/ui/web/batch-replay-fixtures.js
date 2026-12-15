// Bundled typed replay, not live recognition evidence. Source labels: the
// decoded box-pilot-fixture.html's forward/pause/linger crossings (3 eligible,
// reverse excluded). Scale contract/values: check_scale_workspace.cjs (0,12.75).
(function (root, factory) {
  const api = factory(typeof module === 'object' && module.exports ? require('./pilot-replay-inputs.js') : root.NearMitraPilotReplayInputs);
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.NearMitraBatchReplayFixtures = api;
})(typeof globalThis !== 'undefined' ? globalThis : this, function (inputs) {
  'use strict';
  const template = {
    batch_id: 'replay-batch-001', item_weight_kg: 4.25, tolerance_kg: 0.1,
    direction: 'right', max_age_ms: 60000, clock_ms: 6000,
    provenance: 'Manually labeled synthetic decoded-fixture crossing sequence, mapped to replay milliseconds; scale gateway fixture weight_kg contract. Verified labels apply only to this replay, never live object recognition.',
    baseline: { batch_id: 'replay-batch-001', at_ms: 0, weight_kg: inputs.scale.zero_kg },
    camera: { batch_id: 'replay-batch-001', at_ms: 4500, complete: true, verified: true, crossings: inputs.camera.crossings },
    final: { batch_id: 'replay-batch-001', at_ms: 5000, weight_kg: inputs.scale.positive_kg }
  };
  const scenarios = [
    { id: 'match', label: 'Matching three-item batch', expected: 'MATCH' },
    { id: 'mismatch', label: 'Weight mismatch', expected: 'MISMATCH' },
    { id: 'missing', label: 'Missing final scale reading', expected: 'INCONCLUSIVE' },
    { id: 'stale', label: 'Stale baseline on replay clock', expected: 'INCONCLUSIVE' },
    { id: 'wrong-batch', label: 'Final reading from another batch', expected: 'INCONCLUSIVE' },
    { id: 'duplicate', label: 'Duplicate crossing delivered twice', expected: 'MATCH' },
    { id: 'unverified', label: 'Unverified camera result', expected: 'INCONCLUSIVE' }
  ];
  function get(id) {
    if (!scenarios.some(s => s.id === id)) throw Error('Choose a bundled replay scenario.');
    const batch = JSON.parse(JSON.stringify(template));
    batch.batch_id = `replay-${id}-001`;
    for (const observation of [batch.baseline, batch.camera, batch.final, ...batch.camera.crossings]) observation.batch_id = batch.batch_id;
    if (id === 'mismatch') batch.final.weight_kg = 11.75;
    if (id === 'missing') batch.final = null;
    if (id === 'stale') batch.clock_ms = 61000;
    if (id === 'wrong-batch') batch.final.batch_id = 'another-batch';
    if (id === 'duplicate') batch.camera.crossings.push({ ...batch.camera.crossings[0] });
    if (id === 'unverified') batch.camera.verified = false;
    return batch;
  }
  return { scenarios, get };
});
