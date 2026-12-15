// Explicit Replay mode: isolated local fixtures, no live resource APIs or writes.
var batchReplayImported = null;
var batchReplayLastReport = null;
var batchReplayInputError = false;
var batchReplayImportGeneration = 0;

function replayText(id, value) { const el = document.getElementById(id); if (el) el.textContent = value; }
function replayOutcome(outcome, reason, numbers = '') {
  replayText('batchReplayOutcome', outcome);
  replayText('batchReplayReason', reason);
  replayText('batchReplayNumbers', numbers);
  document.getElementById('batchReplayOutcome')?.closest?.('.workspace-result')?.setAttribute('data-outcome', outcome);
}

function selectedBatchReplayExperiment() {
  const id = document.getElementById('batchReplayScenario').value;
  if (id === '__imported') {
    if (!batchReplayImported) throw Error('Import a valid experiment first.');
    return NearMitraReplayExperiment.normalize(batchReplayImported);
  }
  return NearMitraReplayExperiment.fromBatch(NearMitraBatchReplayFixtures.get(id));
}

function reviewBatchReplaySelection() {
  batchReplayImportGeneration++;
  batchReplayInputError = false;
  batchReplayLastReport = null;
  if (typeof updateReplayComparisonButtons === 'function') updateReplayComparisonButtons(false);
  document.getElementById('batchReplayExportReport').disabled = true;
  document.getElementById('batchReplayResult').textContent = 'No replay run for this selection.';
  document.getElementById('batchReplaySummary').textContent = 'REPLAY • Review inputs, then Run replay.';
  document.getElementById('batchReplayTimeline').textContent = 'No replay run for this selection.';
  replayOutcome('Ready to run', 'Review the selected inputs, then run the replay.');
  replayText('batchReplayTimelineCompact', 'No replay run.');
  try {
    const experiment = selectedBatchReplayExperiment(), batch = experiment.batch;
    document.getElementById('batchReplayInputSummary').textContent = `Batch: ${batch.batch_id}\nSource: ${experiment.source.label}\nCamera events: ${batch.camera?.crossings.length ?? 'missing'} • Item weight: ${batch.item_weight_kg} kg\nScale baseline: ${batch.baseline ? batch.baseline.weight_kg + ' kg' : 'missing'} • Final: ${batch.final ? batch.final.weight_kg + ' kg' : 'missing'}\nBatch tolerance: ${batch.tolerance_kg} kg\nCamera verification: ${batch.camera?.verified ? 'declared verified' : 'unverified or missing'} — input declaration only; not independently verified by NearMitra.`;
    document.getElementById('batchReplayRun').disabled = false;
    document.getElementById('batchReplayExportInputs').disabled = false;
    document.getElementById('batchReplayImportStatus').textContent = document.getElementById('batchReplayScenario').value === '__imported' ? 'Local experiment imported. Review the declaration and inputs before running.' : 'Bundled replay selected.';
  } catch (error) { batchReplayImportFailure(error); }
}

function batchReplayImportFailure(error) {
  if (typeof updateReplayComparisonButtons === 'function') updateReplayComparisonButtons(false);
  batchReplayInputError = true;
  batchReplayLastReport = null;
  document.getElementById('batchReplayImportStatus').textContent = 'Import/input error: ' + error.message + ' Fix the file or select a bundled scenario.';
  for (const id of ['batchReplayRun', 'batchReplayExportInputs', 'batchReplayExportReport']) document.getElementById(id).disabled = true;
  document.getElementById('batchReplayInputSummary').textContent = 'No valid input accepted for this attempt.';
  document.getElementById('batchReplayResult').textContent = 'No replay run.';
  document.getElementById('batchReplaySummary').textContent = 'REPLAY • Invalid input; no decision made.';
  document.getElementById('batchReplayTimeline').textContent = 'No replay run.';
  replayOutcome('Invalid input', error.message);
  replayText('batchReplayTimelineCompact', 'No observations evaluated.');
}

async function importBatchReplayFile(input) {
  const file = input.files?.[0];
  if (!file) return; // Cancelling the picker changes nothing.
  input.value = ''; // Allow choosing the same file again after editing it.
  const generation = ++batchReplayImportGeneration;
  if (typeof updateReplayComparisonButtons === 'function') updateReplayComparisonButtons(false);
  batchReplayInputError = true;
  batchReplayLastReport = null;
  for (const id of ['batchReplayRun', 'batchReplayExportInputs', 'batchReplayExportReport']) document.getElementById(id).disabled = true;
  document.getElementById('batchReplayImportStatus').textContent = 'Reading local replay experiment…';
  try {
    if (file.size > NearMitraReplayExperiment.MAX_BYTES) throw Error('Experiment exceeds the 64 KiB file limit. Reduce metadata/events.');
    const experiment = NearMitraReplayExperiment.parse(await file.text());
    if (generation !== batchReplayImportGeneration) return;
    batchReplayImported = experiment;
    const select = document.getElementById('batchReplayScenario');
    if (!document.getElementById('batchReplayImportedOption')) {
      const option = document.createElement('option'); option.id = 'batchReplayImportedOption'; option.value = '__imported'; option.textContent = 'Imported local experiment'; select.appendChild(option);
    }
    select.value = '__imported';
    reviewBatchReplaySelection();
  } catch (error) {
    if (generation === batchReplayImportGeneration) batchReplayImportFailure(error);
  }
}

function exportBatchReplay(which) {
  try {
    if (batchReplayInputError) throw Error('Choose valid replay input before exporting.');
    const experiment = selectedBatchReplayExperiment();
    if (which !== 'inputs' && which !== 'report') throw Error('Choose inputs or report.');
    if (which === 'report' && !batchReplayLastReport) throw Error('Run the current replay before exporting its decision.');
    const payload = which === 'inputs' ? experiment : batchReplayLastReport;
    const blob = new Blob([which === 'inputs' ? NearMitraReplayExperiment.serialize(payload) : JSON.stringify(payload, null, 2) + '\n'], { type: 'application/json' });
    const url = URL.createObjectURL(blob), anchor = document.createElement('a');
    anchor.href = url;
    anchor.download = `replay-${experiment.batch.batch_id.replace(/[^a-zA-Z0-9_-]/g, '_').slice(0, 64)}.${which === 'inputs' ? 'experiment' : 'decision'}.json`;
    document.body.appendChild(anchor); anchor.click(); document.body.removeChild(anchor);
    URL.revokeObjectURL(url);
    document.getElementById('batchReplayImportStatus').textContent = `Replay ${which} exported locally. Camera verification remains an input declaration.`;
  } catch (error) { document.getElementById('batchReplayImportStatus').textContent = 'Export error: ' + error.message; }
}

function runBatchReplay() {
  const select = document.getElementById('batchReplayScenario');
  const result = document.getElementById('batchReplayResult');
  const summary = document.getElementById('batchReplaySummary');
  const timeline = document.getElementById('batchReplayTimeline');
  try {
    if (batchReplayInputError) throw Error('Choose valid replay input first.');
    const experiment = selectedBatchReplayExperiment(), batch = experiment.batch;
    const decision = NearMitraReplayExperiment.report(experiment, select.value === '__imported' ? 'imported_file' : 'bundled_fixture');
    const kg = value => value === null ? 'unknown' : `${value} kg`;
    summary.textContent = `REPLAY • ${decision.batch_id}\n${decision.status}: ${decision.reason}\nCamera count: ${decision.camera_count ?? 'unknown'} • Expected weight: ${kg(decision.expected_weight_kg)}\nMeasured weight change: ${kg(decision.measured_change_kg)} • Difference (measured − expected): ${kg(decision.difference_kg)}\nAbsolute batch tolerance: ${kg(decision.tolerance_kg)}\nCamera verification is an input declaration, not independent NearMitra verification.`;
    replayOutcome(decision.status, decision.reason, `Camera count: ${decision.camera_count ?? 'unknown'} · Expected: ${kg(decision.expected_weight_kg)} · Measured change: ${kg(decision.measured_change_kg)} · Difference: ${kg(decision.difference_kg)} · Tolerance: ${kg(decision.tolerance_kg)}`);
    const events = [];
    if (batch.baseline) events.push({ type: 'scale baseline', ...batch.baseline });
    for (const crossing of batch.camera?.crossings || []) events.push({ type: 'camera crossing', ...crossing });
    if (batch.camera) events.push({ type: 'camera completed', batch_id: batch.camera.batch_id, at_ms: batch.camera.at_ms, declared_verified: batch.camera.verified });
    if (batch.final) events.push({ type: 'scale final', ...batch.final });
    events.push({ type: 'evaluate', batch_id: batch.batch_id, at_ms: batch.clock_ms });
    events.sort((a, b) => a.at_ms - b.at_ms);
    const compact = document.getElementById('batchReplayTimelineCompact');
    if (compact) {
      compact.textContent = '';
      const seen = new Set();
      for (const event of events) {
        const li = document.createElement('li');
        let label = event.type;
        if (event.type === 'camera crossing') { label = seen.has(event.id) ? 'Repeated crossing delivery (deduplicated)' : `${event.direction === 'right' ? 'Rightward' : 'Leftward'} crossing${event.eligible ? ' · eligible' : ' · excluded'}`; seen.add(event.id); }
        if (event.weight_kg !== undefined) label += ` · ${event.weight_kg} kg`;
        li.textContent = `${event.at_ms / 1000}s — ${label}`;
        compact.appendChild(li);
      }
    }
    timeline.textContent = JSON.stringify({ mode: 'REPLAY ONLY', units: { weight: 'kg', time: 'milliseconds from replay start' }, batch_id: batch.batch_id, item_weight_kg: batch.item_weight_kg, absolute_batch_tolerance_kg: batch.tolerance_kg, freshness_limit_ms: batch.max_age_ms, source_declaration: experiment.source, events }, null, 2);
    result.textContent = JSON.stringify(decision, null, 2);
    batchReplayLastReport = decision;
    if (typeof updateReplayComparisonButtons === 'function') updateReplayComparisonButtons(true);
    document.getElementById('batchReplayExportReport').disabled = false;
    if (typeof publishReplayResult === 'function') publishReplayResult(decision);
  } catch (error) {
    batchReplayLastReport = null;
    if (typeof updateReplayComparisonButtons === 'function') updateReplayComparisonButtons(false);
    document.getElementById('batchReplayExportReport').disabled = true;
    summary.textContent = 'REPLAY • INCONCLUSIVE: ' + error.message;
    result.textContent = 'INCONCLUSIVE: ' + error.message;
    timeline.textContent = 'No replay executed.';
    replayOutcome('INCONCLUSIVE', error.message);
  }
}

document.addEventListener('DOMContentLoaded', function () {
  const select = document.getElementById('batchReplayScenario');
  if (!select) return;
  for (const scenario of NearMitraBatchReplayFixtures.scenarios) {
    const option = document.createElement('option');
    option.value = scenario.id; option.textContent = scenario.label;
    select.appendChild(option);
  }
  reviewBatchReplaySelection();
});
