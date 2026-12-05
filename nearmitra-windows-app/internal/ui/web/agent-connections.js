var agentProfile = null, agentPreview = null, agentQuestionPending = false, agentMCPPending = false;
var agentContextGeneration = 0;
function agentText(id, text) { const el = document.getElementById(id); if (el) el.textContent = text; }
function agentSelection() { return { extensions: !!document.getElementById('agentIncludeExtensions').checked, readings: !!document.getElementById('agentIncludeReadings').checked, audio: !!document.getElementById('agentIncludeAudio').checked }; }
async function agentRequest(path, body) {
  const r = await fetch(path, body === undefined ? {} : { method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:JSON.stringify(body) });
  const json = (r.headers.get('content-type') || '').includes('application/json'); const data = json ? await r.json() : { error: await r.text() };
  if (!r.ok) throw Error(data.error || 'Agent Connections request failed.'); return data;
}
function agentSetupText(path, client) {
  // PowerShell single-quote escaping prevents $(), backtick and quote expansion.
  const quoted = "'" + path.replaceAll("'", "''") + "'";
  if (client === 'codex') return 'codex mcp add nearmitra -- ' + quoted + '\n\ncodex mcp list';
  if (client === 'gemini') return 'gemini mcp add --scope user --transport stdio nearmitra ' + quoted + '\n\ngemini mcp list';
  return JSON.stringify({ mcpServers: { nearmitra: { command: path, args: [] } } }, null, 2);
}
function updateAgentSetup() {
  const path = document.getElementById('agentMCPPath').value.trim();
  agentText('agentSetup', path ? agentSetupText(path, document.getElementById('agentClient').value) : 'Select the actual NearMitra-MCP.exe path.');
  agentText('agentMCPStatus','Setup preview only. Local MCP test and actual Codex/Gemini client verification are separate. Client verification: NOT RUN.');
}
async function copyAgentSetup() { try { await navigator.clipboard.writeText(document.getElementById('agentSetup').textContent); agentText('agentMCPStatus','Setup copied. Review and apply it yourself; NearMitra did not modify client configuration.'); } catch { agentText('agentMCPStatus','Clipboard unavailable. Select and copy the setup text below.'); } }
async function pickAgentMCP() { try { const data = await agentRequest('/api/agents/pick-mcp',{}); if(data.path){document.getElementById('agentMCPPath').value=data.path;updateAgentSetup();} } catch(e){agentText('agentMCPStatus',e.message);} }
async function testLocalAgentMCP() {
  if(agentMCPPending)return;agentMCPPending=true;document.getElementById('agentMCPTest').disabled=true;agentText('agentMCPStatus','Testing selected local executable: initialize → tools/list → saved Workspace read…');
  try { const result=await agentRequest('/api/agents/test-mcp',{path:document.getElementById('agentMCPPath').value.trim()});agentText('agentMCPStatus',(result.local_test_passed?'Local MCP test passed.':'Local MCP test failed.')+' Actual Codex/Gemini client verification: NOT RUN.');agentText('agentMCPChecks',result.checks.map(c=>`${c.name}: ${c.status}${c.reason?' — '+c.reason:''}`).join('\n')); }
  catch(e){agentText('agentMCPStatus',e.message);}finally{agentMCPPending=false;document.getElementById('agentMCPTest').disabled=false;}
}
async function refreshAgentContext() {
  const generation = ++agentContextGeneration;
  agentPreview=null;document.getElementById('agentCloudConsent').checked=false;agentText('agentAnswer','No answer for this context.');agentText('agentAskStatus','Reading saved same-user desktop state only…');
  try {
    const data=await agentRequest('/api/agents/context',{selection:agentSelection()});if(generation!==agentContextGeneration)return;agentProfile=data.profile;agentPreview=data.context;
    agentText('agentModel',`${agentProfile.provider || 'No provider'} · ${agentProfile.model || 'No model'} · ${agentProfile.reason}`);
    agentText('agentDisclosure',agentProfile.remote?'Remote provider: your question and the selected context below will be sent to '+agentProfile.provider+'. Confirm before asking.':'Local configured model: your question and selected saved context are sent to its configured loopback endpoint.');
    document.getElementById('agentCloudConsentRow').hidden=!agentProfile.remote;
    agentText('agentContext',JSON.stringify(agentPreview,null,2));agentText('agentAskStatus','Saved context ready. No sensor read, phone request or capture was started.');
  }catch(e){if(generation===agentContextGeneration){agentText('agentAskStatus',e.message);agentText('agentContext','Desktop context unavailable.');}}
}
async function loadAgentConnections() {
  try { const settings=await agentRequest('/api/agents/settings');if(!document.getElementById('agentMCPPath').value)document.getElementById('agentMCPPath').value=settings.mcp_path;updateAgentSetup(); }catch(e){agentText('agentMCPStatus',e.message);}
  await refreshAgentContext();
  await loadAgentJobExtension();
}
async function askNearMitraAgent() {
  if(agentQuestionPending)return;
  if(!agentProfile || !agentPreview){agentText('agentAskStatus','Refresh and review saved context first.');return;}
  if(agentProfile.remote&&!document.getElementById('agentCloudConsent').checked){agentText('agentAskStatus','Confirm sending the question and selected context to this remote provider.');return;}
  const generation=agentContextGeneration;
  agentQuestionPending=true;document.getElementById('agentAsk').disabled=true;agentText('agentAnswer','');agentText('agentAskStatus','Waiting for the configured model…');
  try {
    const data=await agentRequest('/api/agents/ask',{question:document.getElementById('agentQuestion').value,selection:agentSelection(),cloud_consent:document.getElementById('agentCloudConsent').checked,profile_token:agentProfile.token});
    if(generation!==agentContextGeneration)return;agentText('agentAnswer',data.answer);agentText('agentContext',JSON.stringify(data.context,null,2));
    agentText('agentAskStatus',`Saved-snapshot answer · ${data.profile.provider} / ${data.profile.model} · ${new Date(data.answered_at).toLocaleString()}. Model text is not a live reading; sources below are authoritative. Refresh before asking about changed resources.`);
  }catch(e){if(generation===agentContextGeneration){agentText('agentAnswer','No accepted answer.');agentText('agentAskStatus',e.message);}}finally{agentQuestionPending=false;document.getElementById('agentAsk').disabled=false;}
}

// Fresh reads are explicit operator actions, never inferred from a model question.
var agentJobApproval = null, agentJobPending = false;
function agentJobBusy(busy) {
  agentJobPending = busy;
  for (const id of ['agentJobPrepare','agentJobApprove','agentJobCancel','agentJobExtension']) document.getElementById(id).disabled = busy;
}
async function loadAgentJobExtension() {
  const select = document.getElementById('agentJobExtension');
  try {
    const data = await agentRequest('/api/extensions/external'), s = data.extension;
    select.replaceChildren();
    const option = document.createElement('option');
    const eligible = s.enabled && s.pairing === 'paired' && s.manifest.capabilities.some(c => c.operation_id === 'software.lab-job.status.read');
    option.value = eligible ? s.verified_identity : '';
    option.textContent = eligible ? s.manifest.name + ' - ' + s.verified_identity : 'No paired, enabled Lab Job Status extension; open Extensions to pair';
    select.appendChild(option);
    document.getElementById('agentJobPrepare').disabled = !eligible || agentJobPending;
    if (!eligible) {
      agentJobApproval = null;
      document.getElementById('agentJobConfirmation').hidden = true;
      agentText('agentJobAnswer','No current reported job status: extension access is disabled, absent or unverified.');
      agentText('agentJobStatus',s.last_check.reason);
    } else if (s.stale && s.last_observation && s.last_observation.job) {
      const old = s.last_observation;
      agentText('agentJobAnswer',`Previous reported job status (STALE): ${old.job.job_id} is ${old.job.status}. Source: ${old.source_id}. Adapter observation: ${old.observed_at}. No fresh result accepted.`);
      agentText('agentJobStatus',s.last_check.reason);
    }
  } catch(e) { agentText('agentJobStatus',e.message); }
}
async function prepareAgentJobRead() {
  if (agentJobPending) return;
  agentJobBusy(true);
  agentText('agentJobAnswer','');
  try {
    const data = await agentRequest('/api/agents/job-read/prepare',{identity:document.getElementById('agentJobExtension').value});
    agentJobApproval = data.approval;
    agentText('agentJobApprovalSummary',`${agentJobApproval.extension}\nIdentity: ${agentJobApproval.identity}\nCapability: ${agentJobApproval.operation_id}\nReturns: ${agentJobApproval.returns}\nOne read only. Approval expires: ${new Date(agentJobApproval.expires_at).toLocaleString()}`);
    document.getElementById('agentJobConfirmation').hidden = false;
    agentText('agentJobStatus','Review the selected extension and data. No adapter request sent.');
    document.getElementById('agentJobApprove').focus();
  } catch(e) { agentText('agentJobStatus',e.message); }
  finally { agentJobBusy(false); }
}
async function cancelAgentJobRead() {
  if (agentJobPending || !agentJobApproval) return;
  const a = agentJobApproval; agentJobApproval = null;
  document.getElementById('agentJobConfirmation').hidden = true;
  agentJobBusy(true);
  try { await agentRequest('/api/agents/job-read/cancel',{approval_id:a.approval_id}); agentText('agentJobStatus','Cancelled. No adapter read sent.'); }
  catch(e) { agentText('agentJobStatus',e.message); }
  finally { agentJobBusy(false); }
}
async function executeAgentJobRead() {
  if (agentJobPending || !agentJobApproval) return;
  const a = agentJobApproval; agentJobApproval = null;
  document.getElementById('agentJobConfirmation').hidden = true;
  agentJobBusy(true); agentText('agentJobAnswer','');
  agentText('agentJobStatus','One approved authenticated read in progress...');
  // Clear reviewed context and remote consent before any new context could be sent.
  ++agentContextGeneration; agentPreview = null;
  document.getElementById('agentCloudConsent').checked = false;
  try {
    const result = await agentRequest('/api/agents/job-read/execute',{approval_id:a.approval_id,approved:true});
    agentText('agentJobAnswer',result.answer);
    agentText('agentJobStatus',result.fresh ? 'Fresh reported job status saved to Resource Workspace. No model request sent.' : result.reason);
    await refreshAgentContext();
  } catch(e) { agentText('agentJobStatus',e.message); agentText('agentJobAnswer','No fresh result accepted.'); }
  finally { agentJobBusy(false); await loadAgentJobExtension(); }
}
