var replayComparisonA = null, replayComparisonB = null;
function updateReplayComparisonButtons(ready) {
  for (const id of ['replaySaveA', 'replaySaveB']) { const el = document.getElementById(id); if (el) el.disabled = !ready; }
}
function saveReplayComparison(side) {
  try {
    if (!batchReplayLastReport || batchReplayInputError) throw Error('Complete a replay first.');
    const saved = NearMitraReplayComparison.completed(selectedBatchReplayExperiment(), batchReplayLastReport);
    if (side === 'A') replayComparisonA = saved;
    else if (side === 'B') replayComparisonB = saved;
    else throw Error('Choose comparison A or B.');
    renderReplayComparison();
  } catch (error) { replayText('replayComparisonStatus', error.message); }
}
function renderReplayComparison() {
  for (const [id, value] of [['replayComparisonA', replayComparisonA], ['replayComparisonB', replayComparisonB]]) {
    const r = value?.report;
    replayText(id, r ? `${r.batch_id}\n${r.status}: ${r.reason}\nCamera count: ${r.camera_count ?? 'unknown'}\nExpected: ${r.expected_weight_kg ?? 'unknown'} kg\nMeasured change: ${r.measured_change_kg ?? 'unknown'} kg\nTolerance: ${r.tolerance_kg} kg\nItem weight: ${value.experiment.batch.item_weight_kg} kg\nSource declaration: ${r.source.label} (${r.input_origin})\nCamera verification is a declaration only.` : 'No completed run saved.');
  }
  const ready = !!(replayComparisonA && replayComparisonB);
  document.getElementById('replayComparisonExport').disabled = !ready;
  if (!ready) { replayText('replayComparisonStatus', 'Run an experiment and save A, then run a second experiment and save B. Both stay in this app session.'); return; }
  const comparison = NearMitraReplayComparison.compare(replayComparisonA, replayComparisonB);
  const names = { item_weight_kg: 'Item weight', tolerance_kg: 'Batch tolerance', direction: 'Counted direction', max_age_ms: 'Freshness limit', clock_ms: 'Replay evaluation time', baseline: 'Scale baseline', final: 'Final scale reading', camera: 'Camera events or verification' };
  replayText('replayComparisonStatus', comparison.differences.length ? 'Inputs differ: ' + comparison.differences.map(d => names[d.field]).join(', ') + '. Compare these parameters before interpreting outcomes.' : 'The evaluation inputs are identical.');
  replayText('replayComparisonDetails', JSON.stringify(comparison, null, 2));
}
function exportReplayComparison() {
  try {
    if (!replayComparisonA || !replayComparisonB) throw Error('Save both completed runs first.');
    const report = NearMitraReplayComparison.compare(replayComparisonA, replayComparisonB);
    const url = URL.createObjectURL(new Blob([JSON.stringify(report, null, 2) + '\n'], { type: 'application/json' }));
    const anchor = document.createElement('a'); anchor.href = url; anchor.download = 'nearmitra-replay-comparison.v1.json';
    document.body.appendChild(anchor); anchor.click(); document.body.removeChild(anchor); URL.revokeObjectURL(url);
    replayText('replayComparisonStatus', 'Comparison exported locally. Both results remain replay declarations.');
  } catch (error) { replayText('replayComparisonStatus', error.message); }
}
