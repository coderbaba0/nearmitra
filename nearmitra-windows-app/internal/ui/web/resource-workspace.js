// Resource checks are explicit. The bounded POST response streams resource
// completions; there is no recurring workspace/phone/metadata polling.
var resourceWorkspaceGeneration = 0;
var resourceWorkspaceRequest = null;
var resourceScaleRequest = false;
var resourceScaleView = null;
var resourceScaleTimer = null;
var resourceWorkspaceLocalReading = null;
var resourceBatteryTimer = null;
var resourceWorkspaceCurrentView = null;
var resourceCompositeExpiry = null;

function showWorkspaceView(view) {
  const replay = view === 'replay';
  document.getElementById('workspaceLivePanel').hidden = replay;
  document.getElementById('workspaceReplayPanel').hidden = !replay;
  document.getElementById('workspaceLiveTab').setAttribute('aria-pressed', String(!replay));
  document.getElementById('workspaceReplayTab').setAttribute('aria-pressed', String(replay));
}
function workspacePhoneAction() {
  if (document.getElementById('resourceWorkspacePeer')?.value) checkResourceDevices();
  else document.getElementById('resourceWorkspacePeer')?.focus();
}
function openWorkspaceScaleSettings() {
  const input = document.getElementById('iotScaleURL');
  const details = input?.closest('details'); if (details) details.open = true;
  input?.scrollIntoView({ block: 'center' }); input?.focus();
}
function workspaceObserved(at) {
  return at && !at.startsWith('0001-') ? new Date(at).toLocaleString() : 'Not observed';
}
function workspaceAttemptLabel(status) { return String(status || 'not_requested').replaceAll('_', ' '); }

function renderResourceScale(scale) {
  if (!scale || (resourceScaleView && scale.revision < resourceScaleView.revision)) return;
  resourceScaleView = scale;
  if (resourceScaleTimer) globalThis.clearTimeout?.(resourceScaleTimer);
  const reading = scale.last_success, attempt = scale.latest_attempt || {};
  const expires = reading ? Date.parse(reading.received_at) + scale.fresh_for_seconds * 1000 : 0;
  const stale = !!reading && (scale.stale || Date.now() >= expires);
  const el = document.getElementById('resourceWorkspaceScale');
  if (el) el.textContent = `Gateway scale: ${scale.configured ? 'configured' : 'not configured'}. ` + (reading ? `${reading.weight_kg} kg • Windows received ${new Date(reading.received_at).toLocaleString()} • ${stale ? 'STALE previous reading' : 'FRESH observed reading'}. ` : 'No successful weight observation. ') + `Latest attempt: ${workspaceAttemptLabel(attempt.status)} • ${attempt.reason || ''} Measurement time and stability unknown.`;
  const button = document.getElementById('resourceWorkspaceScaleRead');
  if (button) { button.disabled = resourceScaleRequest || scale.pending || !scale.configured; button.textContent = resourceScaleRequest || scale.pending ? 'Reading scale…' : 'Read scale'; }
  // Local expiry only; no periodic gateway or workspace polling.
  if (reading && !stale && globalThis.setTimeout) resourceScaleTimer = globalThis.setTimeout(() => renderResourceScale(resourceScaleView), Math.max(1, expires - Date.now()));
}

async function readResourceScale() {
  if (resourceScaleRequest) return;
  resourceScaleRequest = true;
  const button = document.getElementById('resourceWorkspaceScaleRead');
  if (button) { button.disabled = true; button.textContent = 'Reading scale…'; }
  if (resourceScaleView) renderResourceScale({ ...resourceScaleView, stale: !!resourceScaleView.last_success, latest_attempt: { status: 'pending', reason: 'Reading gateway weight; previous observation shown until this attempt completes.' } });
  try {
    const response = await fetch('/api/resources/scale/read', { method: 'POST', headers: { 'X-NearMitra-Workspace': 'user-action' } });
    if (!response.ok) throw new Error(await response.text());
    renderResourceScale((await response.json()).scale);
  } catch (error) {
    const el = document.getElementById('resourceWorkspaceScale');
    if (resourceScaleView) renderResourceScale({ ...resourceScaleView, stale: !!resourceScaleView.last_success, latest_attempt: { status: 'request_failed', reason: 'No new weight accepted; reload Workspace to inspect the saved result.' } });
    else if (el) el.textContent = 'Scale request failed; no new weight accepted.';
  } finally {
    resourceScaleRequest = false;
    if (resourceScaleView) renderResourceScale(resourceScaleView);
    else if (button) button.disabled = false;
  }
}

function renderResourceWorkspace(view) {
  if (resourceCompositeExpiry !== null) globalThis.clearTimeout?.(resourceCompositeExpiry);
  resourceCompositeExpiry = null;
  let compositeRemaining = Infinity;
  const extensionText = document.getElementById('resourceWorkspaceExtensions');
  if (extensionText) extensionText.textContent = (view.extension_capabilities || []).map(c => {
    const o=c.last_observation,job=o?.value_type==='job_status';
    const derived=o?.source_kind==='derived_cached_report',sourceAt=derived?Date.parse(o.observed_at):NaN,sourceAge=Date.now()-sourceAt;
    const sourceValid=!derived||Number.isFinite(sourceAge)&&sourceAt>0&&sourceAge>=0;
    const stale=c.stale||!sourceValid||derived&&sourceAge>=60000;
    if(derived&&!stale)compositeRemaining=Math.min(compositeRemaining,60000-sourceAge);
    const value=o?(job?`Job ${o.job?.job_id}: ${o.job?.status}, source timestamp ${workspaceObserved(o.job?.source_timestamp)}`:`${o.value} ${o.unit}`):'No observation';
    const provenance=derived?'SIMULATED · DERIVED SAVED READING (cached input; no new sensor read)':o?.source_kind==='configured_http_report'?`${c.simulated?'SIMULATED · ':''}CONFIGURED HTTP REPORT (upstream declaration; measurement time unverified)`:c.simulated?'SIMULATED':job?'SOFTWARE STATUS (operator file)':'provenance unknown';
    return `${c.name} - ${c.extension_id} - ${provenance} - ${value} - ${derived?'Original source observed':'Adapter observed'} ${workspaceObserved(o?.observed_at)} - Source ${o?.source_id || c.device?.id || 'unknown'} - ${stale?'STALE - ':''}Readiness: ${derived&&stale?'unknown':c.readiness}`;
  }).join('\n') || 'No enabled extension resources. Open Extension Center to enable or pair an adapter.';
  resourceWorkspaceCurrentView = view;
  if(Number.isFinite(compositeRemaining)&&globalThis.setTimeout)resourceCompositeExpiry=globalThis.setTimeout(()=>{
    resourceCompositeExpiry=null;
    if(resourceWorkspaceCurrentView===view)renderResourceWorkspace(view);
  },Math.max(1,compositeRemaining));
  if (resourceBatteryTimer) globalThis.clearTimeout?.(resourceBatteryTimer);
  renderResourceScale(view.scale);
  const text = (id, value) => { const el = document.getElementById(id); if (el) el.textContent = value; };
  const peer = view.selected_peer, battery = view.battery || {}, attempt = battery.latest_attempt || {};
  text('resourceWorkspacePeerStatus', peer ? `${peer.name} • ${peer.reachable ? 'Nearby reachable' : 'Disconnected'} • ${peer.identity_scope === 'discovery_session' ? 'Discovery-session scope only' : 'App-reported identity; not cryptographically authenticated'}` : 'Select a discovered Nearby phone.');
  const audio = view.audio || {};
  text('resourceWorkspaceAudio', 'Windows — system audio: ' + (audio.active && audio.session ? `${audio.session.endpoint_id} • ${audio.session.activity}` : audio.available ? 'No current WASAPI capture' : 'Observation unknown'));
  const local = view.ollama || {};
  const localPending = view.pending && local.reason === 'Checking local metadata.';
  if (!localPending && local.observed_at && !local.observed_at.startsWith('0001-')) resourceWorkspaceLocalReading = local;
  const shownLocal = localPending && resourceWorkspaceLocalReading ? resourceWorkspaceLocalReading : local;
  text('resourceWorkspaceOllama', `Windows — local Ollama: ${shownLocal.status || 'unknown'} • ${shownLocal.model || 'model not checked'} • ${localPending ? 'Check in progress; previous observation retained.' : shownLocal.reason || 'Not checked'}`);
  text('resourceWorkspacePCObserved', `Local model last observed: ${workspaceObserved(shownLocal.observed_at)}. Desktop audio observation: ${workspaceObserved(audio.observed_at)}.`);
  const reading = battery.last_success;
  const expires = reading ? Date.parse(reading.observed_at) + 60000 : 0;
  const batteryStale = !!reading && (battery.stale || Date.now() >= expires);
  text('resourceWorkspaceBattery', reading ? `Phone — battery: ${reading.percent}%${reading.charging ? ' • charging' : ''} • ${batteryStale ? 'STALE previous reading' : 'last observed reading'} • ${new Date(reading.observed_at).toLocaleString()}` : 'Phone — battery: unknown; no successful observation for this selection.');
  text('resourceWorkspaceStatus', `${view.pending ? view.workflow ? 'Check pending. ' : 'Previous check is cancelling; retry shortly. ' : ''}${workspaceAttemptLabel(attempt.status)} • ${attempt.reason || 'No check requested.'}${batteryStale ? ' The previous reading has not been refreshed.' : ''}`);
  if (reading && !batteryStale && globalThis.setTimeout) {
    const generation = resourceWorkspaceGeneration;
    resourceBatteryTimer = globalThis.setTimeout(() => { if (generation === resourceWorkspaceGeneration && resourceWorkspaceCurrentView === view) renderResourceWorkspace(view); }, Math.max(1, expires - Date.now()));
  }
  text('resourceWorkspaceResult', view.workflow ? JSON.stringify(view.workflow, null, 2) : 'No check yet.');
  const button = document.getElementById('resourceWorkspaceCheck');
  if (button) { button.disabled = !!view.pending || !peer; button.textContent = view.pending ? 'Checking devices…' : 'Check devices'; }
  const action = document.getElementById('resourceWorkspacePhoneAction');
  if (action) { action.disabled = !!view.pending; action.textContent = !peer ? 'Select a phone' : 'Retry device check'; }
}

async function loadResourceWorkspace() {
  const generation = resourceWorkspaceGeneration;
  try {
    const response = await fetch('/api/resources/workspace');
    if (!response.ok) throw new Error('Could not read Resource Workspace');
    const data = await response.json();
    if (generation !== resourceWorkspaceGeneration) return;
    const select = document.getElementById('resourceWorkspacePeer');
    if (select) {
      select.replaceChildren();
      const placeholder = document.createElement('option'); placeholder.value = ''; placeholder.textContent = 'Select a discovered peer'; select.appendChild(placeholder);
      for (const peer of data.peers || []) {
        const option = document.createElement('option'); option.value = peer.discovery_id;
        option.textContent = `${peer.name}${peer.reachable ? '' : ' (disconnected)'}`; select.appendChild(option);
      }
      select.value = data.workspace.selected_peer?.discovery_id || '';
    }
    renderResourceWorkspace(data.workspace);
  } catch (error) { const el = document.getElementById('resourceWorkspaceStatus'); if (el) el.textContent = error.message; }
}

async function selectResourceWorkspacePeer(peerId) {
  const generation = ++resourceWorkspaceGeneration;
  if (resourceWorkspaceRequest) { resourceWorkspaceRequest.abort(); resourceWorkspaceRequest = null; }
  const button = document.getElementById('resourceWorkspaceCheck'); if (button) button.disabled = true;
  try {
    const response = await fetch('/api/resources/select', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-NearMitra-Workspace': 'user-action' }, body: JSON.stringify({ peer_id: peerId }) });
    if (!response.ok) throw new Error(await response.text());
    const data = await response.json(); if (generation === resourceWorkspaceGeneration) renderResourceWorkspace(data.workspace);
  } catch (error) { if (generation === resourceWorkspaceGeneration) { const el = document.getElementById('resourceWorkspaceStatus'); if (el) el.textContent = error.message; } }
}

async function checkResourceDevices() {
  if (resourceWorkspaceRequest) return;
  const generation = resourceWorkspaceGeneration, controller = new AbortController();
  resourceWorkspaceRequest = controller;
  const button = document.getElementById('resourceWorkspaceCheck'); if (button) { button.disabled = true; button.textContent = 'Checking devices…'; }
  try {
    const response = await fetch('/api/resources/check', { method: 'POST', headers: { 'X-NearMitra-Workspace': 'user-action' }, signal: controller.signal });
    if (!response.ok) throw new Error(await response.text());
    const reader = response.body.getReader(), decoder = new TextDecoder(); let pending = '';
    const consume = line => { if (line.trim() && generation === resourceWorkspaceGeneration) renderResourceWorkspace(JSON.parse(line).workspace); };
    while (true) {
      const { value, done } = await reader.read(); if (done) break;
      pending += decoder.decode(value, { stream: true });
      let newline; while ((newline = pending.indexOf('\n')) >= 0) { consume(pending.slice(0, newline)); pending = pending.slice(newline + 1); }
    }
    pending += decoder.decode(); if (pending.trim()) consume(pending);
  } catch (error) {
    if (generation === resourceWorkspaceGeneration && error.name !== 'AbortError') { const el = document.getElementById('resourceWorkspaceStatus'); if (el) el.textContent = error.message; }
  } finally {
    if (resourceWorkspaceRequest === controller) resourceWorkspaceRequest = null;
    if (generation === resourceWorkspaceGeneration && button) { button.disabled = !document.getElementById('resourceWorkspacePeer')?.value; button.textContent = 'Check devices'; }
  }
}
