// Bounded local handoff of a completed replay declaration. This never probes a
// provider; separate MCP reads only the desktop's cached snapshot over IPC.
var replayPublishSequence = 0, replayPublishPending = null, replayPublishRunning = false;
var replayPublisherID = crypto.randomUUID();
function publishReplayResult(report) {
  replayPublishPending = { publisher: replayPublisherID, sequence: ++replayPublishSequence, result: {
    schema_version: 1, mode: 'replay', batch_id: report.batch_id, outcome: report.status,
    reason: report.reason, camera_count: report.camera_count, expected_weight_kg: report.expected_weight_kg,
    measured_change_kg: report.measured_change_kg, difference_kg: report.difference_kg, tolerance_kg: report.tolerance_kg,
    source: report.input_origin, camera_declared_verified: report.verification.camera_declared_verified,
    independently_verified_by_nearmitra: false, run_time: new Date().toISOString()
  } };
  if (!replayPublishRunning) void flushReplayPublication();
}
async function flushReplayPublication() {
  replayPublishRunning = true;
  while (replayPublishPending) {
    const payload = replayPublishPending; replayPublishPending = null;
    const controller = new AbortController(), timeout = setTimeout(() => controller.abort(), 2500);
    try {
      const response = await fetch('/api/resources/replay-result', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-NearMitra-Workspace': 'user-action' }, body: JSON.stringify(payload), signal: controller.signal });
      if (!response.ok) throw Error('Desktop did not accept the compact result');
      if (!replayPublishPending) replayText('replayPublicationStatus', 'Latest completed replay is available to local MCP clients as an input declaration.');
    } catch {
      if (!replayPublishPending) replayText('replayPublicationStatus', 'Replay completed locally; the MCP snapshot could not be updated. Run again to retry the local handoff.');
    } finally { clearTimeout(timeout); }
  }
  replayPublishRunning = false;
}
