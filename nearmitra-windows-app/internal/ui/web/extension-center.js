// Catalog/status reads do not invoke providers. Only Test Connection reads the
// bundled sensor; enable preference, device identity and route stay separate.
var extensionCenterView = null, extensionTestPending = false, extensionControlPending = false, extensionCenterExpiry = null, extensionCenterExpirySerial = 0;
function extensionText(id, value) { const el = document.getElementById(id); if (el) el.textContent = value; }
// Ordinary source timestamps remain display data. A derived saved reading also
// expires with its original source; a new receipt cannot renew cached input.
function extensionReceiptFreshness(state, eligible) {
  const observation = state.last_observation;
  const receipt = state.last_observation_received_at;
  const receivedAt = typeof receipt === 'string' && /^\d{4}-\d\d-\d\dT/.test(receipt) ? Date.parse(receipt) : NaN;
  const age = Date.now() - receivedAt;
  const valid = Number.isFinite(age) && receivedAt > 0 && age >= 0;
  const derived = observation?.source_kind === 'derived_cached_report';
  const sourceAt = derived && typeof observation.observed_at === 'string' ? Date.parse(observation.observed_at) : NaN;
  const sourceAge = Date.now() - sourceAt;
  const sourceValid = !derived || Number.isFinite(sourceAge) && sourceAt > 0 && sourceAge >= 0;
  const remaining = valid ? Math.max(0, 60000 - age) : 0;
  return {
    stale: !!observation && (!eligible || state.stale || !valid || age >= 60000 || !sourceValid || derived && sourceAge >= 60000),
    remaining: derived ? Math.min(remaining, sourceValid ? Math.max(0, 60000 - sourceAge) : 0) : remaining,
    receipt: valid ? new Date(receivedAt).toLocaleString() : 'unknown'
  };
}
function renderExtensionCenter(state) {
  if (!state || (extensionCenterView && state.revision < extensionCenterView.revision)) return;
  extensionCenterView = state;
  const manifest = state.manifest, check = state.last_check || {}, value = state.last_observation;
  const freshness = extensionReceiptFreshness(state, state.enabled);
  extensionText('extensionName', manifest.name);
  extensionText('extensionInstallState', `${state.installed ? 'Installed (bundled)' : 'Not installed'} · ${state.enabled ? 'Enabled' : 'Disabled'} · ${state.preference_error || 'Enabled preference is saved across restart.'}`);
  extensionText('extensionCapability', 'Capabilities: ' + manifest.capabilities.map(c => `${c.name} · ${c.access}-only · ${c.value_type} (${c.unit}) · ${c.simulated ? 'SIMULATED' : 'not simulated'}`).join('; '));
  extensionText('extensionPermissions', `Requested access: ${manifest.requested_permissions.join(', ')} — read generated sensor values only. No camera, microphone or network device access. ${state.enabled ? 'Granted for this enabled bundled extension.' : 'Not granted while disabled.'}`);
  extensionText('extensionManifestInfo', `Contract v${manifest.schema_version} · Extension ${manifest.id} · Version ${manifest.version} · Category ${manifest.category} · Host ${manifest.supported_hosts.join(', ')}`);
  extensionText('extensionIdentity', `Device: ${state.device.name} (${state.device.id}, SIMULATED) · Route: ${state.route.kind} (${state.route.id}). These are separate from extension identity.`);
  extensionText('extensionConnection', `Connection at last check: ${state.connected} · Sensor availability: ${freshness.stale && state.availability === 'available' ? 'unknown (stale observation)' : state.availability}. Enabled does not mean connected.`);
  const when = check.completed_at ? new Date(check.completed_at).toLocaleString() : 'not completed';
  extensionText('extensionLastCheck', `Last check: ${check.status.replaceAll('_', ' ')} · ${when} · ${check.reason}`);
  extensionText('extensionObservation', value ? `SIMULATED · ${value.value} ${value.unit} · ${freshness.stale ? 'STALE historical value' : 'saved observation'} · Adapter observed ${new Date(value.observed_at).toLocaleString()} · Windows received ${freshness.receipt} · Type: ${value.value_type} · Source ID: ${value.source_id}. Recent receipt does not establish measurement recency or independent execution.` : 'No simulated value observed. Test Connection is an explicit read.');
  const toggle = document.getElementById('extensionToggle');
  if (toggle) { toggle.disabled = extensionControlPending; toggle.textContent = state.enabled ? 'Disable' : 'Enable'; }
  const test = document.getElementById('extensionTest');
  if (test) { test.disabled = !state.enabled || state.busy || extensionTestPending; test.textContent = state.busy || extensionTestPending ? 'Testing simulated sensor…' : 'Test Connection'; }
  const mode = document.getElementById('extensionSimulatorMode'); if (mode) { mode.value = state.mode; mode.disabled = extensionControlPending; }
  extensionText('extensionCenterStatus', state.preference_error || 'Bundled catalog loaded. All sample sensor data is simulated. Checks run only when requested.');
  if (extensionCenterExpiry !== null) globalThis.clearTimeout?.(extensionCenterExpiry);
  extensionCenterExpiry = null;
  const serial = ++extensionCenterExpirySerial;
  if (value && !freshness.stale && globalThis.setTimeout) {
    extensionCenterExpiry = globalThis.setTimeout(() => {
      if (serial !== extensionCenterExpirySerial || extensionCenterView !== state) return;
      extensionCenterExpiry = null;
      renderExtensionCenter(state);
    }, Math.max(1, freshness.remaining));
  }
}
async function extensionRequest(path, body) {
  const response = await fetch(path, body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-NearMitra-Workspace': 'user-action' }, body: JSON.stringify(body) });
  if (!(response.headers.get('content-type') || '').includes('application/json')) throw Error('Extension request failed; reopen the Extension Center and retry.');
  const data = await response.json();
  if (data.version !== 1) throw Error('Unsupported extension catalog response.');
  renderExtensionCenter(data.extension);
  if (!response.ok) throw Error(data.error || 'Extension action failed.');
  return extensionCenterView;
}
async function loadExtensionCenter() {
  extensionText('extensionCenterStatus', 'Loading bundled extension status…');
  try { await extensionRequest('/api/extensions'); await loadExternalExtension(); await loadExternalDiscovery(); } catch (error) { extensionText('extensionCenterStatus', error.message); }
}
async function toggleBundledExtension() {
  if (!extensionCenterView || extensionControlPending) return;
  extensionControlPending = true; renderExtensionCenter(extensionCenterView);
  try {
    const state = await extensionRequest('/api/extensions/enabled', { id: extensionCenterView.manifest.id, enabled: !extensionCenterView.enabled });
    extensionText('extensionActionStatus', state.enabled ? 'Enabled. Run Test Connection to establish simulated sensor readiness.' : 'Disabled. Future reads are blocked and pending read results are discarded.');
  } catch (error) { extensionText('extensionActionStatus', error.message); }
  finally { extensionControlPending = false; if (extensionCenterView) renderExtensionCenter(extensionCenterView); }
}
async function changeExtensionSimulatorMode(mode) {
  if (!extensionCenterView || extensionControlPending) return;
  try { await extensionRequest('/api/extensions/mode', { id: extensionCenterView.manifest.id, mode }); extensionText('extensionActionStatus', 'Simulator case changed. Test again; no read was started by this selection.'); }
  catch (error) { extensionText('extensionActionStatus', error.message); }
}
async function testExtensionConnection() {
  if (!extensionCenterView?.enabled || extensionTestPending || extensionCenterView.busy) return;
  extensionTestPending = true; renderExtensionCenter(extensionCenterView);
  extensionText('extensionActionStatus', 'Testing the generated sensor. You can Disable while this check is pending.');
  try { const state = await extensionRequest('/api/extensions/test', { id: extensionCenterView.manifest.id }); extensionText('extensionActionStatus', state.enabled ? state.last_check.reason : 'Disabled; pending result discarded.'); }
  catch (error) { extensionText('extensionActionStatus', error.message); }
  finally { extensionTestPending = false; if (extensionCenterView) renderExtensionCenter(extensionCenterView); }
}
// One paired external adapter. Only the desktop's locally approved catalog
// supplies choices; discovery and remote manifests cannot register operations.
var externalExtensionView = null, externalExtensionPending = false, externalExtensionGeneration = 0, externalExtensionExpiry = null, externalExtensionExpirySerial = 0;
var externalApprovedManifestSignature = '';
function renderExternalApprovedManifests(manifests) {
  if (!Array.isArray(manifests) || !manifests.length || manifests.length > 32) return;
  const select = document.getElementById('externalOperation');
  if (!select || !document.createElement || !select.replaceChildren) return;
  const choices = [];
  for (const manifest of manifests) {
    const capability = manifest?.capabilities?.[0];
    if (!manifest || manifest.capabilities?.length !== 1 || typeof capability?.operation_id !== 'string') return;
    let label;
    if (manifest.id === 'nearmitra.external-temperature-simulator') label = 'SIMULATED temperature (sensor.read)';
    else if (manifest.id === 'nearmitra.lab-job-status') label = 'Lab Job Status (software.status.read)';
    else label = `${capability.simulated ? 'SIMULATED · ' : ''}${manifest.name} · ${capability.name} (${capability.unit}; read only)`;
    choices.push({value: capability.operation_id, label});
  }
  const signature = JSON.stringify(choices);
  if (signature === externalApprovedManifestSignature) return;
  const previous = select.value;
  const options = choices.map(choice => {
    const option = document.createElement('option');
    option.value = choice.value;
    option.textContent = choice.label;
    return option;
  });
  select.replaceChildren(...options);
  select.value = choices.some(choice => choice.value === previous) ? previous : choices[0].value;
  externalApprovedManifestSignature = signature;
}
function renderExternalExtension(state) {
  if (!state || (externalExtensionView && state.revision < externalExtensionView.revision)) return;
  externalExtensionView = state;
  const paired = state.enabled && state.pairing === 'paired';
  if(state.enabled && state.manifest?.capabilities?.[0])document.getElementById('externalOperation').value=state.manifest.capabilities[0].operation_id;
  if(state.enabled && state.host){document.getElementById('externalHost').value=state.host;document.getElementById('externalPort').value=state.port;document.getElementById('externalFingerprint').value=(state.verified_identity || '').replace(/^(simulator|adapter)\./,'');}
  for(const id of ['externalHost','externalPort','externalFingerprint','externalPairingCode','externalApproved','externalOperation']){const el=document.getElementById(id);if(el)el.disabled=state.enabled || externalExtensionPending;}
  const observation = state.last_observation;
  const freshness = extensionReceiptFreshness(state, paired), stale = freshness.stale;
  extensionText('externalPairingStatus', `Pairing: ${state.pairing}. Adapter installed: ${state.installed ? 'yes' : 'no'}. Read access: ${paired ? 'granted for this verified identity and selected operation only' : 'disabled'}. ${state.preference_error || ''}`);
  extensionText('externalConnectionStatus', `Verified identity: ${state.verified_identity || 'none'}. Connection at last explicit check: ${state.connected}. Readiness: ${stale ? 'stale observation' : state.availability}.`);
  const check = state.last_check || {};
  extensionText('externalLatestAttempt', `Latest attempt: ${check.status || 'not_checked'} - ${check.completed_at ? new Date(check.completed_at).toLocaleString() : 'not completed'} - ${check.reason || ''}`);
  const configuredReport = observation?.source_kind === 'configured_http_report';
  const derivedReport = observation?.source_kind === 'derived_cached_report';
  const reading=observation?.value_type==='job_status'?`SOFTWARE STATUS - job ${observation.job?.job_id} - ${observation.job?.status} - source timestamp ${new Date(observation.job?.source_timestamp).toLocaleString()} (operator status file)`:derivedReport?`SIMULATED · DERIVED SAVED READING ${observation.value} ${observation.unit} (cached input; no new sensor read)`:configuredReport?`${observation.simulated ? 'SIMULATED · ' : ''}CONFIGURED HTTP REPORT ${observation.value} ${observation.unit} (upstream declaration; measurement time unverified)`:`SIMULATED ${observation?.value} ${observation?.unit}`;
  extensionText('externalObservation', observation ? `${reading} - ${stale ? 'STALE historical reading' : 'saved observation'} - ${derivedReport ? 'Original source observed' : 'Adapter observed'} ${new Date(observation.observed_at).toLocaleString()} - Windows received ${freshness.receipt} - Source ${observation.source_id}. Recent receipt does not establish measurement recency or independent execution.` : 'No external observation saved.');
  for (const id of ['externalTest','externalRead']) {const el=document.getElementById(id);if(el)el.disabled=!paired || state.busy || externalExtensionPending;}
  const read=document.getElementById('externalRead');if(read)read.textContent=state.manifest?.id==='nearmitra.lab-job-status'?'Read job status':state.manifest?.id?.startsWith('nearmitra.cached-composite.')?'Read saved composite':state.manifest?.id?.startsWith('nearmitra.http-profile.')?'Read configured sensor':'Read simulated temperature';
  const pair=document.getElementById('externalPair');if(pair)pair.disabled=state.enabled || state.busy || externalExtensionPending;
  const remove=document.getElementById('externalRemove');if(remove)remove.disabled=!state.enabled && !state.busy && !externalExtensionPending;
  if(typeof renderExternalCandidates==='function' && externalDiscoveryView)renderExternalCandidates(externalDiscoveryView);
  if(externalExtensionExpiry !== null) globalThis.clearTimeout?.(externalExtensionExpiry);
  externalExtensionExpiry = null;
  const serial = ++externalExtensionExpirySerial, generation = externalExtensionGeneration;
  if(observation && !stale && globalThis.setTimeout) externalExtensionExpiry=globalThis.setTimeout(() => {
    if(serial !== externalExtensionExpirySerial || externalExtensionView !== state || generation !== externalExtensionGeneration) return;
    externalExtensionExpiry = null;
    renderExternalExtension(state);
  },Math.max(1,freshness.remaining));
}
async function externalExtensionRequest(action,body) {
  const response=await fetch('/api/extensions/external'+(action?'/'+action:'?catalog=1'),action?{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:JSON.stringify(body || {})}:{});
  if(!(response.headers.get('content-type') || '').includes('application/json'))throw Error('External extension action failed; review setup and try again.');
  const data=await response.json();if(data.version!==1)throw Error('Unsupported external extension response.');
  renderExternalApprovedManifests(data.approved_manifests);
  if(!response.ok){if(data.extension)renderExternalExtension(data.extension);throw Error(data.error || 'External extension action failed.');}return data.extension;
}
async function loadExternalExtension(){const generation=externalExtensionGeneration;try{const state=await externalExtensionRequest('');if(generation===externalExtensionGeneration)renderExternalExtension(state);}catch(error){extensionText('externalActionStatus',error.message);}}
async function pairExternalExtension(){
  if(externalExtensionPending)return;
  if(!document.getElementById('externalApproved').checked){extensionText('externalActionStatus','Verify the fingerprint and explicitly approve the selected read-only capability first.');return;}
  const body={operation_id:document.getElementById('externalOperation').value || 'simulator.external.temperature.read',host:document.getElementById('externalHost').value.trim(),port:Number(document.getElementById('externalPort').value),fingerprint:document.getElementById('externalFingerprint').value.trim(),pairing_code:document.getElementById('externalPairingCode').value.trim(),approved:true};
  await externalExtensionAction('pair',body);
}
async function externalExtensionAction(action,body){
  if(externalExtensionPending && action!=='remove')return;
  const generation=++externalExtensionGeneration;externalExtensionPending=true;if(externalExtensionView)renderExternalExtension(externalExtensionView);
  extensionText('externalActionStatus',action==='remove'?'Removing access and cancelling pending results...':'Explicit authenticated '+action+' in progress...');
  try{const state=await externalExtensionRequest(action,body);if(generation===externalExtensionGeneration){renderExternalExtension(state);extensionText('externalActionStatus',state.last_check.reason);}}
  catch(error){if(generation===externalExtensionGeneration)extensionText('externalActionStatus',error.message);}
  finally{if(action==='pair'){document.getElementById('externalPairingCode').value='';document.getElementById('externalApproved').checked=false;}if(generation===externalExtensionGeneration){externalExtensionPending=false;if(externalExtensionView)renderExternalExtension(externalExtensionView);}}
}
// Candidate discovery is opt-in and separate from the paired/saved resource.
var externalDiscoveryView=null, externalDiscoveryPending=false, externalCandidateExpiry=null;
function renderExternalCandidates(view){
  const list=document.getElementById('externalDiscoveryCandidates'),select=document.getElementById('externalDiscoveryInterface'),find=document.getElementById('externalDiscoveryFind');
  if(!list||!select)return;
  if(find)find.disabled=externalDiscoveryPending || !select.value;
  select.disabled=externalDiscoveryPending;
  if(!view){list.replaceChildren();return;}
  externalDiscoveryView=view;
  const candidates=(view.candidates || []).filter(c=>Date.parse(c.expires_at)>Date.now() && view.interface_ip===select.value);
  extensionText('externalDiscoveryStatus',externalDiscoveryPending?'Listening on selected LAN interface for 8 seconds... No pairing or sensor read.':`${view.reason} Candidates on ${view.interface_ip || 'no interface'}: ${candidates.length}.`);
  list.replaceChildren();
  for(const c of candidates){
    const row=document.createElement('div');row.className='external-candidate';row.setAttribute('role','listitem');
    const label=document.createElement('p');label.textContent=`${c.name} - ${c.host}:${c.port} - UNVERIFIED candidate. Claimed instance: ${c.instance_claim}. Expires ${new Date(c.expires_at).toLocaleTimeString()}.`;row.appendChild(label);
    const use=document.createElement('button');use.type='button';use.className='btn btn-secondary';use.textContent='Use candidate host/port';use.disabled=!!externalExtensionView?.enabled || externalDiscoveryPending;use.onclick=()=>selectExternalCandidate(c.candidate_id);row.appendChild(use);list.appendChild(row);
  }
  if(externalCandidateExpiry)clearTimeout(externalCandidateExpiry);
  if(candidates.length)externalCandidateExpiry=setTimeout(()=>renderExternalCandidates(externalDiscoveryView),Math.max(1,Math.min(...candidates.map(c=>Date.parse(c.expires_at)))-Date.now()+1));
}
async function loadExternalDiscovery(){
  try{const response=await fetch('/api/extensions/nearby');if(!response.ok)throw Error('Could not load LAN interfaces');const data=await response.json();const select=document.getElementById('externalDiscoveryInterface');if(!select)return;const chosen=select.value || data.discovery.interface_ip || '';
    select.replaceChildren();const empty=document.createElement('option');empty.value='';empty.textContent='Choose a LAN interface';select.appendChild(empty);
    for(const iface of data.interfaces || []){const option=document.createElement('option');option.value=iface.ip;option.textContent=iface.name+' - '+iface.ip;select.appendChild(option);}select.value=chosen;renderExternalCandidates(data.discovery);
  }catch(error){extensionText('externalDiscoveryStatus',error.message+'. Manual host/port setup remains available.');}
}
async function findNearbyExtensions(){
  const ip=document.getElementById('externalDiscoveryInterface').value;if(externalDiscoveryPending)return;
  if(!ip){extensionText('externalDiscoveryStatus','Choose a LAN interface first.');return;}
  externalDiscoveryPending=true;renderExternalCandidates(externalDiscoveryView || {candidates:[],interface_ip:ip,reason:''});
  try{const response=await fetch('/api/extensions/nearby/find',{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:JSON.stringify({interface_ip:ip})});const data=await response.json();if(!response.ok)throw Error(data.error || 'Discovery failed');externalDiscoveryView=data.discovery;
  }catch(error){externalDiscoveryView={...(externalDiscoveryView || {candidates:[],interface_ip:ip}),reason:error.message+'. Manual host/port setup remains available.'};}
  finally{externalDiscoveryPending=false;if(externalDiscoveryView)renderExternalCandidates(externalDiscoveryView);}
}
function selectExternalCandidate(id){
  if(externalExtensionView?.enabled){extensionText('externalCandidateSelection','Remove the existing paired access before choosing another endpoint.');return;}
  const c=(externalDiscoveryView?.candidates || []).find(c=>c.candidate_id===id && Date.parse(c.expires_at)>Date.now());
  if(!c || externalDiscoveryView.interface_ip!==document.getElementById('externalDiscoveryInterface').value){extensionText('externalCandidateSelection','Candidate expired or interface changed. Find again or use manual setup.');return;}
  document.getElementById('externalHost').value=c.host;document.getElementById('externalPort').value=c.port;
  document.getElementById('externalFingerprint').value='';document.getElementById('externalPairingCode').value='';document.getElementById('externalApproved').checked=false;
  extensionText('externalCandidateSelection',`Selected UNVERIFIED candidate ${c.name} at ${c.host}:${c.port}. Selection alone does not pair or read. Get the fingerprint and one-time secret from its trusted console.`);
  document.getElementById('externalFingerprint').focus();
}
