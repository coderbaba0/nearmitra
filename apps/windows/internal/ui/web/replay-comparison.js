(function (root, factory) {
  const api = factory(typeof module === 'object' && module.exports ? require('./replay-experiment.js') : root.NearMitraReplayExperiment);
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.NearMitraReplayComparison = api;
})(globalThis, function (experiments) {
  'use strict';
  function completed(input, report) {
    const experiment = experiments.normalize(input);
    const checked = experiments.report(experiment, report?.input_origin);
    for (const key of ['batch_id', 'status', 'reason', 'camera_count', 'expected_weight_kg', 'measured_change_kg', 'difference_kg', 'tolerance_kg']) {
      if (report?.[key] !== checked[key]) throw Error('Run the selected experiment before saving it for comparison.');
    }
    return { experiment, report: checked };
  }
  function compare(left, right) {
    const a = completed(left.experiment, left.report), b = completed(right.experiment, right.report);
    const fields = ['item_weight_kg', 'tolerance_kg', 'direction', 'max_age_ms', 'clock_ms', 'baseline', 'final', 'camera'];
    const comparable = value => JSON.stringify(value, (key, v) => key === 'batch_id' ? undefined : v);
    const differences = fields.filter(key => comparable(a.experiment.batch[key]) !== comparable(b.experiment.batch[key])).map(field => ({ field, left: a.experiment.batch[field], right: b.experiment.batch[field] }));
    const side = value => ({ batch_id: value.report.batch_id, source: value.report.source, input_origin: value.report.input_origin, verification: value.report.verification, parameters: { item_weight_kg: value.experiment.batch.item_weight_kg, tolerance_kg: value.experiment.batch.tolerance_kg }, outcome: value.report.status, reason: value.report.reason, camera_count: value.report.camera_count, expected_weight_kg: value.report.expected_weight_kg, measured_change_kg: value.report.measured_change_kg, difference_kg: value.report.difference_kg });
    // No run timestamps or mutable UI selections enter derived comparison data.
    return { kind: 'nearmitra.replay.comparison', schema_version: 1, mode: 'replay', left: side(a), right: side(b), differences };
  }
  return { completed, compare };
});
