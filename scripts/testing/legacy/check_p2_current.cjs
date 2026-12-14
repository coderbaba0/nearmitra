'use strict';
// Opt-in QA for the one current-source build. No provider actions or settings writes.
// Parent must first launch/stop the isolated desktop; this script never starts it.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const {spawn, execFile} = require('node:child_process');
const {isDeepStrictEqual} = require('node:util');
const {StringDecoder} = require('node:string_decoder');
const {createLocalClient} = require('./local-api.cjs');

const repository = path.resolve(__dirname, '../../..');
const moduleRoot = path.join(repository, 'nearmitra-windows-app');
const runtimeRoot = path.resolve(moduleRoot, '..', 'build', 'p2-live');
const outputRoot = path.join(moduleRoot, 'build', 'current');
const desktopExe = path.join(outputRoot, 'NearMitra.exe');
const mcpExe = path.resolve(process.argv[3] || path.join(outputRoot, 'NearMitra-MCP.exe'));
const stage = process.argv[2];
const origin = 'http://127.0.0.1:43880';
const evidencePath = path.join(outputRoot, 'p2-live-evidence.json');
const screenshotPath = path.join(outputRoot, 'p2-ui.png');
const profile = process.env.NEARMITRA_P2_PROFILE && path.resolve(process.env.NEARMITRA_P2_PROFILE);
const historyUnavailable = process.env.NEARMITRA_P3_HISTORY_UNAVAILABLE === '1';
const historyLimitExceeded = process.env.NEARMITRA_P3_HISTORY_LIMIT_EXCEEDED === '1';
const children = new Set();
const pause = ms => new Promise(resolve => setTimeout(resolve, ms));
let step = 'arguments', mcp, browser, socket, lock;
const checks = {};

function requireCheck(ok, code) {
  if (!ok) throw Object.assign(new Error(code), {p2Code: code});
}
function timeout(promise, ms, code) {
  let timer;
  return Promise.race([promise, new Promise((_, reject) => {
    timer = setTimeout(() => reject(Object.assign(new Error(code), {p2Code: code})), ms);
  })]).finally(() => clearTimeout(timer));
}
async function until(condition, code, ms = 15000) {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if (await condition()) return;
    await pause(100);
  }
  requireCheck(false, code);
}
function processStarted(executable, args, options = {}) {
  const child = spawn(executable, args, {windowsHide: true, ...options});
  children.add(child);
  child.completed = new Promise(resolve => {
    child.once('error', () => resolve({code: null, failed: true}));
    child.once('exit', (code, signal) => resolve({code, signal}));
  });
  return child;
}
function exec(executable, args, options = {}) {
  return new Promise((resolve, reject) => execFile(executable, args,
    {windowsHide: true, timeout: 6000, maxBuffer: 16384, ...options}, error => {
      error ? reject(Object.assign(new Error('PROCESS_CHECK_FAILED'), {p2Code: 'PROCESS_CHECK_FAILED'})) : resolve();
    }));
}
async function stopOwned(child) {
  if (!child || child.exitCode !== null || child.signalCode !== null) return;
  child.stdin?.end();
  await timeout(child.completed, 1200, 'CHILD_STOP_PENDING').catch(() => {});
  if (child.exitCode === null && child.signalCode === null && child.pid && children.has(child)) {
    // Only this script's live child subtree, never a process selected by name.
    await exec('taskkill.exe', ['/PID', String(child.pid), '/T', '/F']).catch(() => {});
    await timeout(child.completed, 2000, 'OWNED_CHILD_DID_NOT_STOP');
  }
}
function cachedState(value) {
  const result = structuredClone(value);
  delete result.observed_at;
  // Audio State.Snapshot timestamps the read, even with no active capture.
  if (result.audio) delete result.audio.observed_at;
  return result;
}
async function readJSON(response) {
  requireCheck(response.ok, 'LOCAL_READ_FAILED');
  const reader = response.body.getReader(), parts = [];
  let bytes = 0;
  try {
    for (;;) {
      const next = await reader.read();
      if (next.done) break;
      bytes += next.value.byteLength;
      requireCheck(bytes <= 1024 * 1024, 'LOCAL_RESPONSE_TOO_LARGE');
      parts.push(Buffer.from(next.value));
    }
    return JSON.parse(Buffer.concat(parts).toString('utf8'));
  } finally { await reader.cancel().catch(() => {}); }
}
async function verifyDesktopOwner() {
  // The SID IPC path is shared across profiles. Verify the actual HTTP owner so
  // a still-running installed desktop cannot silently become this test target.
  const wanted = process.env.NEARMITRA_P2_DESKTOP_PID;
  requireCheck(stage !== 'desktop' || /^[1-9][0-9]*$/.test(wanted || ''), 'EXPLICIT_DESKTOP_PID_REQUIRED');
  const command = stage === 'desktop'
    ? "$ErrorActionPreference='Stop'; $taskPid=[int]$env:NEARMITRA_P2_DESKTOP_PID; $taskProcess=Get-Process -Id $taskPid; if($taskProcess.Path -ne $env:NEARMITRA_P2_EXPECTED_EXE){exit 2}; $taskListeners=@(Get-NetTCPConnection -State Listen -ErrorAction Stop | Where-Object LocalPort -eq 43880); if(-not $taskListeners.Count -or @($taskListeners | Where-Object OwningProcess -ne $taskPid).Count){exit 3}"
    : "$ErrorActionPreference='Stop'; if(@(Get-NetTCPConnection -State Listen -ErrorAction Stop | Where-Object LocalPort -eq 43880).Count){exit 3}";
  await exec('powershell.exe', ['-NoProfile', '-NonInteractive', '-Command', command], {
    env: {...process.env, NEARMITRA_P2_EXPECTED_EXE: desktopExe}
  });
}
function startMCP() {
  const child = processStarted(mcpExe, [], {stdio: ['pipe', 'pipe', 'pipe'], env: {
    ...process.env, APPDATA: profile, LOCALAPPDATA: profile, USERPROFILE: profile
  }});
  child.stderr.on('data', () => {}); // Never emit backend logs or provider data.
  let sequence = 0, buffered = '', invalid = false;
  const decoder = new StringDecoder('utf8');
  const waiting = new Map();
  function failAll() {
    invalid = true;
    for (const item of waiting.values()) { clearTimeout(item.timer); item.reject(new Error('MCP_PROTOCOL_FAILURE')); }
    waiting.clear();
  }
  child.stdin.on('error', failAll);
  child.once('error', failAll);
  child.once('exit', failAll);
  child.stdout.on('data', data => {
    buffered += decoder.write(data);
    if (Buffer.byteLength(buffered) > 1024 * 1024) return failAll();
    for (;;) {
      const end = buffered.indexOf('\n');
      if (end < 0) break;
      const line = buffered.slice(0, end); buffered = buffered.slice(end + 1);
      let response;
      try { response = JSON.parse(line); } catch { failAll(); return; }
      const item = waiting.get(response.id);
      if (!item) continue;
      waiting.delete(response.id); clearTimeout(item.timer);
      response.error ? item.reject(new Error('MCP_REQUEST_FAILED')) : item.resolve(response.result);
    }
  });
  return {child, request(method, params = {}) {
    requireCheck(!invalid, 'MCP_PROCESS_UNAVAILABLE');
    return new Promise((resolve, reject) => {
      const id = ++sequence;
      const timer = setTimeout(() => { waiting.delete(id); reject(new Error('MCP_TIMEOUT')); }, 8000);
      waiting.set(id, {resolve, reject, timer});
      child.stdin.write(JSON.stringify({jsonrpc: '2.0', id, method, params}) + '\n');
    });
  }, async call(name) {
    const value = await this.request('tools/call', {name, arguments: {}});
    requireCheck(!value.isError && value.structuredContent && typeof value.structuredContent === 'object', 'INVALID_TOOL_RESULT');
    return value.structuredContent;
  }, async close() {
    child.stdin.end();
    const result = await timeout(child.completed, 2500, 'MCP_EOF_DID_NOT_EXIT');
    requireCheck(result.code === 0, 'MCP_EOF_EXIT_FAILED');
    checks.mcp_clean_eof = true;
  }};
}
async function checkMCP() {
  mcp = startMCP();
  await mcp.request('initialize', {protocolVersion: '2025-06-18', capabilities: {}, clientInfo: {name: 'p2-current-local-check', version: '1'}});
  mcp.child.stdin.write('{"jsonrpc":"2.0","method":"notifications/initialized"}\n');
  const list = await mcp.request('tools/list');
  const projection = list.tools.map(({name, inputSchema, outputSchema}) => ({name, inputSchema, outputSchema})).sort((a, b) => a.name.localeCompare(b.name));
  const golden = JSON.parse(fs.readFileSync(path.join(repository, 'integrations', 'mcp', 'testdata', 'tools-list-schema.v1.json'), 'utf8'));
  requireCheck(isDeepStrictEqual(projection, golden), 'FOUR_TOOL_SCHEMA_CHANGED');
  checks.mcp_initialize = true; checks.mcp_four_tool_schemas = true;

  if (stage === 'desktop') {
    const capabilities = await mcp.call('list_windows_capabilities');
    requireCheck(capabilities.audio && capabilities.ollama && capabilities.desktop_capture_session?.status === 'unknown' && capabilities.permissions?.status === 'not_evaluated', 'CAPABILITY_BOUNDARIES_CHANGED');
    checks.readonly_capability_metadata = true;
    requireCheck(['endpoints_present', 'no_active_endpoints', 'enumeration_failed', 'unknown'].includes(capabilities.audio.status), 'INVALID_AUDIO_METADATA_STATUS');
    checks.audio_enumeration_status = capabilities.audio.status;
  }
  const audio = await mcp.call('get_windows_audio_activity');
  const workspace = await mcp.call('get_windows_resource_workspace');
  const replay = await mcp.call('get_windows_replay_result');
  if (stage === 'desktop') {
    requireCheck(audio.available === true && audio.active === false && !audio.session, 'DESKTOP_AUDIO_NOT_IDLE');
    requireCheck(workspace.available === true && workspace.pending === false && !workspace.selected_peer && !workspace.workflow && !workspace.battery?.last_success, 'ISOLATED_WORKSPACE_NOT_IDLE');
    requireCheck(replay.available === true && replay.status === 'no_completed_replay' && !replay.result, 'REPLAY_NOT_EMPTY');
    for (let i = 0; i < 3; i++) {
      const repeated = await mcp.call('get_windows_resource_workspace');
      requireCheck(isDeepStrictEqual(cachedState(repeated), cachedState(workspace)), 'CACHED_WORKSPACE_CHANGED');
    }
    checks.desktop_audio_idle = true; checks.replay_no_completed_run = true;
    checks.cached_workspace_reads = 4; checks.cached_state_unchanged = true;
  } else {
    requireCheck(audio.available === false && audio.active === false && !!audio.reason, 'CLOSED_AUDIO_NOT_UNAVAILABLE');
    requireCheck(workspace.available === false && !!workspace.reason, 'CLOSED_WORKSPACE_NOT_UNAVAILABLE');
    requireCheck(replay.available === false && replay.status === 'desktop_unavailable' && !!replay.reason, 'CLOSED_REPLAY_NOT_UNAVAILABLE');
    checks.closed_saved_tools_unavailable = true;
  }
  await mcp.close();
}
async function checkUI(local) {
  requireCheck(typeof WebSocket === 'function', 'NODE_WEBSOCKET_REQUIRED');
  const edgePath = [process.env['ProgramFiles(x86)'], process.env.ProgramFiles].filter(Boolean)
    .map(base => path.join(base, 'Microsoft', 'Edge', 'Application', 'msedge.exe')).find(file => fs.existsSync(file));
  requireCheck(edgePath, 'INSTALLED_EDGE_NOT_FOUND');
  const edgeProfile = path.join(runtimeRoot, 'edge');
  fs.mkdirSync(edgeProfile, {recursive: true});
  const activePort = path.join(edgeProfile, 'DevToolsActivePort');
  if (fs.existsSync(activePort)) fs.unlinkSync(activePort); // One task-owned file, no recursive cleanup.
  browser = processStarted(edgePath, ['--headless=new', '--no-first-run', '--no-default-browser-check', '--disable-background-networking', '--disable-component-update', '--disable-sync', '--remote-debugging-address=127.0.0.1', '--remote-debugging-port=0', '--user-data-dir=' + edgeProfile, 'about:blank'], {stdio: 'ignore'});
  await until(() => fs.existsSync(activePort), 'EDGE_CDP_START_TIMEOUT');
  const port = fs.readFileSync(activePort, 'utf8').split('\n')[0].trim();
  requireCheck(/^[1-9][0-9]{0,4}$/.test(port) && Number(port) <= 65535, 'INVALID_CDP_PORT');
  const targets = await readJSON(await fetch('http://127.0.0.1:' + port + '/json/list', {signal: AbortSignal.timeout(3000)}));
  const target = targets.find(item => item.type === 'page');
  requireCheck(target && new URL(target.webSocketDebuggerUrl).hostname === '127.0.0.1', 'INVALID_LOCAL_CDP_TARGET');
  socket = new WebSocket(target.webSocketDebuggerUrl);
  await timeout(new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = () => reject(new Error('CDP_CONNECTION_FAILED')); }), 5000, 'CDP_CONNECTION_TIMEOUT');
  let sequence = 0, checkRequests = 0, actionRequests = 0;
  const pending = new Map();
  function rejectPending() { for (const item of pending.values()) { clearTimeout(item.timer); item.reject(new Error('CDP_CLOSED')); } pending.clear(); }
  socket.onclose = rejectPending;
  socket.onmessage = event => {
    if (typeof event.data !== 'string' || event.data.length > 4 * 1024 * 1024) return rejectPending();
    let message;
    try { message = JSON.parse(event.data); } catch { return rejectPending(); }
    if (message.method === 'Network.requestWillBeSent') {
      const request = message.params.request, url = new URL(request.url);
      if (url.origin === origin && url.pathname === '/api/resources/check') checkRequests++;
      let mediaPresenceOnly = false;
      if (url.pathname === '/api/cctv/incoming-media') {
        try { mediaPresenceOnly = ['attach', 'status', 'detach'].includes(JSON.parse(request.postData || '{}').action); } catch {}
      }
      if (url.origin === origin && request.method !== 'GET' && request.method !== 'HEAD' &&
          !['/api/local/session', '/api/agents/context'].includes(url.pathname) && !mediaPresenceOnly) actionRequests++;
    }
    const item = pending.get(message.id);
    if (!item) return;
    pending.delete(message.id); clearTimeout(item.timer);
    message.error ? item.reject(new Error('CDP_REQUEST_FAILED')) : item.resolve(message.result);
  };
  function send(method, params = {}) {
    return new Promise((resolve, reject) => {
      const id = ++sequence, timer = setTimeout(() => { pending.delete(id); reject(new Error('CDP_TIMEOUT')); }, 6000);
      pending.set(id, {resolve, reject, timer}); socket.send(JSON.stringify({id, method, params}));
    });
  }
  socket.closeBrowser = () => send('Browser.close').catch(() => {});
  async function evaluate(expression) {
    const result = await send('Runtime.evaluate', {expression, awaitPromise: true, returnByValue: true});
    requireCheck(!result.exceptionDetails, 'BUILT_UI_EVALUATION_FAILED');
    return result.result.value;
  }
  await send('Page.enable'); await send('Network.enable');
  await send('Emulation.setDeviceMetricsOverride', {width: 1440, height: 1000, deviceScaleFactor: 1, mobile: false});
  for (const name of ['camera', 'microphone']) await send('Browser.setPermission', {permission: {name}, setting: 'denied', origin});
  await send('Page.navigate', {url: await local.browserURL()}); // One-use ticket never logged.
  await until(() => evaluate("typeof switchTab==='function' && document.querySelector('.tab-pane.active')!==null"), 'BUILT_UI_LOAD_TIMEOUT');
  await until(() => evaluate(`!!appState.chatStorageError===${historyUnavailable}`), 'CHAT_HISTORY_STATE_TIMEOUT');
  await evaluate("document.querySelector('.activity-btn[data-tab=chat]').click();renderChatMessages()");
  await until(() => evaluate("document.getElementById('tab-chat').classList.contains('active') && !!document.getElementById('chatStream')"), 'CHAT_HISTORY_VIEW_TIMEOUT');
  if (historyUnavailable) {
    const reason = historyLimitExceeded ? "Saved chat history exceeds the 32 MiB metadata limit. Existing saved data has been kept; review the history file and restart NearMitra." : "Chat history is unavailable.";
    const notice = reason + " Any retained messages are a last saved copy and may be stale.";
    const unavailableNotice = `(()=>{renderChatMessages();const stream=document.getElementById('chatStream');return !!appState.chatStorageError && (appState.chatHistoryLimitExceeded===true)===${historyLimitExceeded} && stream.querySelector('[role=status]')?.textContent===${JSON.stringify(notice)} && !stream.textContent.includes('No message history with ')})()`;
    // The notice belongs to the persistent renderer, not only a transient toast.
    checks.chat_history_unavailable_notice = await evaluate(unavailableNotice) && await evaluate(unavailableNotice);
    requireCheck(checks.chat_history_unavailable_notice, 'CHAT_HISTORY_UNAVAILABLE_NOTICE_MISSING');
  } else {
    checks.chat_history_available = await evaluate("!appState.chatStorageError && !document.getElementById('chatStream').textContent.includes('Chat history is unavailable.')");
    requireCheck(checks.chat_history_available, 'HEALTHY_CHAT_HISTORY_NOT_AVAILABLE');
  }
  if (process.env.NEARMITRA_P3_HISTORY_PAGED === '1') {
    requireCheck(!historyUnavailable, 'PAGED_CHECK_REQUIRES_HEALTHY_HISTORY');
    await until(() => evaluate('!stateRequestPending'), 'HISTORY_POLL_BUSY');
    checks.chat_paged_production = await evaluate(`(async()=>{
      if(typeof NearMitraHistoryPages==='undefined')return {passed:false};
      const saved={fetch:globalThis.fetch,chat:NearMitraChat,setItem:Storage.prototype.setItem};
      const requests=[];let merges=0,writes=0;
      try {
        NearMitraChat={...saved.chat,merge(...args){merges++;return saved.chat.merge(...args)}};
        Storage.prototype.setItem=function(key,value){if(key==='nearmitra_persisted_chat')writes++;return saved.setItem.call(this,key,value)};
        globalThis.fetch=async(...args)=>{
          const response=await saved.fetch(...args),url=new URL(args[0],location.href);
          if(url.pathname==='/api/state'){
            const data=await response.clone().json();
            requests.push({paged:url.searchParams.get('chat_page')==='1',offset:Number(url.searchParams.get('chat_offset')||0),status:data.chat_page?.status,rows:data.chat_page?.rows?.length||0,total:data.chat_page?.total,legacyRows:Object.hasOwn(data,'chat_messages')});
          }
          return response;
        };
        chatHistoryRevision='';chatHistoryRevisionGeneration=-1;chatHistoryPagesRetryAt=0;chatHistoryPagesSupported=true;
        await fetchState();
        const first=requests.splice(0),firstMerges=merges,firstWrites=writes;
        const total=first[0]?.total;
        const full=Number.isInteger(total)&&total>128&&first.length===Math.ceil(total/128)&&first.every((p,i)=>p.paged&&!p.legacyRows&&p.status==='page'&&p.offset===i*128&&p.rows<=128&&p.total===total)&&first.reduce((n,p)=>n+p.rows,0)===total;
        await fetchState();
        const unchanged=requests.length===1&&requests[0].paged&&requests[0].status==='unchanged'&&!requests[0].legacyRows&&merges===firstMerges&&writes===firstWrites;
        return {passed:full&&unchanged&&firstMerges===1&&firstWrites===1,total,pages:first.length,rows:first.map(p=>p.rows),merges:firstMerges,chatWrites:firstWrites,unchangedSkippedMergeAndWrite:unchanged};
      } finally {globalThis.fetch=saved.fetch;NearMitraChat=saved.chat;Storage.prototype.setItem=saved.setItem;}
    })()`);
    requireCheck(checks.chat_paged_production.passed, 'PRODUCTION_HISTORY_PAGING_FAILED');
  }
  await evaluate("document.querySelector('.activity-btn[data-tab=extensions]').click()");
  await until(() => evaluate("document.getElementById('tab-extensions').classList.contains('active') && extensionCenterView!==null"), 'EXTENSIONS_VIEW_TIMEOUT');
  checks.extension_center_rendered = await evaluate("!!document.getElementById('extensionToggle') && document.getElementById('extensionCapability').textContent.includes('SIMULATED')");
  await evaluate("document.querySelector('.activity-btn[data-tab=agents]').click()");
  await until(() => evaluate("document.getElementById('tab-agents').classList.contains('active') && agentPreview!==null"), 'AGENT_SAVED_CONTEXT_TIMEOUT');
  checks.agent_connections_saved_context = await evaluate("!!document.getElementById('agentMCPTest') && !agentQuestionPending && document.getElementById('agentAskStatus').textContent.includes('Saved context ready')");
  await evaluate("document.querySelector('.activity-btn[data-tab=iot]').click()");
  await until(() => evaluate("document.getElementById('tab-iot').classList.contains('active') && document.getElementById('chipBluetoothStatus').title.includes('PnP') && resourceWorkspaceCurrentView?.available===true"), 'IOT_WORKSPACE_VIEW_TIMEOUT');
  checks.bluetooth_presence_only = await evaluate("document.getElementById('chipBluetoothStatus').title.includes('does not establish RFCOMM') && document.getElementById('chipBluetoothStatus').textContent.startsWith('Bluetooth radio:')");
  checks.workspace_rendered = await evaluate("!!document.getElementById('resourceWorkspaceCheck') && !resourceWorkspaceCurrentView.pending && !resourceWorkspaceCurrentView.workflow");
  checks.chat_scope_built = await evaluate(`(async()=>{
    const saved={messages:appState.messages,peer:appState.activePeer,chatStorageError:appState.chatStorageError,fetch:globalThis.fetch,openFile,ensureWanChannel,showToast};
    let effects=0;
    try {
      const first={id:'p2-synthetic-collision',peer_id:'p2-fixture-a',mine:false,file_path:'synthetic-a',text:'A'};
      const second={...first,peer_id:'p2-fixture-b',file_path:'synthetic-b',text:'B'};
      const merged=NearMitraChat.merge([first,second],[{...second,status:'Delivered'}]);
      if(merged.length!==2 || merged[0].text!=='A' || merged[1].status!=='Delivered')return false;
      appState.messages=merged;appState.activePeer={id:'p2-fixture-a',ip:'192.0.2.1'};appState.chatStorageError=false;
      globalThis.fetch=async()=>{effects++;throw new Error('unexpected synthetic request')};
      openFile=()=>{effects++};ensureWanChannel=async()=>{effects++;throw new Error('unexpected synthetic channel')};showToast=()=>{};
      await toggleMessageReaction(first.id,'x');handleAttachmentClick(first.id);openChatForward([first.id]);
      return effects===0 && appState.chatStorageError===false && NearMitraChat.findUnique(merged,first.id)===null;
    } finally {
      appState.messages=saved.messages;appState.activePeer=saved.peer;appState.chatStorageError=saved.chatStorageError;globalThis.fetch=saved.fetch;
      openFile=saved.openFile;ensureWanChannel=saved.ensureWanChannel;showToast=saved.showToast;
    }
  })()`);
  await evaluate("document.getElementById('resourceWorkspaceRoot').scrollIntoView({block:'start'})");
  requireCheck(checks.extension_center_rendered && checks.agent_connections_saved_context && checks.bluetooth_presence_only && checks.workspace_rendered && checks.chat_scope_built, 'BUILT_UI_ASSERTION_FAILED');
  requireCheck(checkRequests === 0 && actionRequests === 0, 'UNEXPECTED_UI_ACTION');
  const clip = await evaluate("(()=>{const r=document.getElementById('resourceWorkspaceRoot').getBoundingClientRect();return {x:Math.max(0,r.left),y:0,width:Math.min(r.width,innerWidth-Math.max(0,r.left)),height:innerHeight,scale:1}})()");
  const screenshot = await send('Page.captureScreenshot', {format: 'png', clip});
  fs.writeFileSync(screenshotPath, Buffer.from(screenshot.data, 'base64'));
  checks.ui_check_devices_requests = checkRequests; checks.ui_unrequested_actions = actionRequests;
}

(async () => {
  let evidence;
  try {
    requireCheck(['desktop', 'closed'].includes(stage), 'STAGE_MUST_BE_DESKTOP_OR_CLOSED');
    requireCheck(profile && path.isAbsolute(profile) && (profile.toLowerCase() === runtimeRoot.toLowerCase() || profile.toLowerCase().startsWith(runtimeRoot.toLowerCase() + path.sep)), 'EXPLICIT_TASK_PROFILE_REQUIRED');
    requireCheck(fs.statSync(profile).isDirectory(), 'TASK_PROFILE_NOT_FOUND');
    const actualRuntime = fs.realpathSync(runtimeRoot).toLowerCase();
    const actualProfile = fs.realpathSync(profile).toLowerCase();
    const actualWorkspace = fs.realpathSync(repository).toLowerCase();
    requireCheck(actualRuntime.startsWith(actualWorkspace + path.sep) && (actualProfile === actualRuntime || actualProfile.startsWith(actualRuntime + path.sep)), 'TASK_PROFILE_OUTSIDE_WORKSPACE');
    requireCheck(mcpExe.toLowerCase() === path.join(outputRoot, 'NearMitra-MCP.exe').toLowerCase(), 'FIXED_CURRENT_MCP_REQUIRED');
    const hashes = {desktop: crypto.createHash('sha256').update(fs.readFileSync(desktopExe)).digest('hex'), mcp: crypto.createHash('sha256').update(fs.readFileSync(mcpExe)).digest('hex')};
    lock = fs.openSync(path.join(runtimeRoot, 'p2-check.lock'), 'wx');
    evidence = {version: 1, binaries_sha256: hashes};
    if (stage === 'closed' && fs.existsSync(evidencePath)) {
      const previous = JSON.parse(fs.readFileSync(evidencePath, 'utf8'));
      if (isDeepStrictEqual(previous.binaries_sha256, hashes)) evidence = previous;
    }
    step = 'verify_target_process'; await verifyDesktopOwner(); checks.target_process_verified = true;
    if (stage === 'desktop') {
      step = 'local_api_boundary';
      const anonymous = await fetch(origin + '/api/resources/workspace', {redirect: 'error', signal: AbortSignal.timeout(4000)});
      const status = anonymous.status; await anonymous.body?.cancel();
      requireCheck(status === 401, 'ANONYMOUS_LOCAL_API_NOT_DENIED'); checks.anonymous_api_denied = true;
      const local = createLocalClient();
      const wan = await readJSON(await local.fetch(origin + '/api/wan/state', {signal: AbortSignal.timeout(5000)}));
      requireCheck(wan.internet_mode_enabled === false, 'WAN_MUST_REMAIN_OFF'); checks.wan_off = true;
      const state = await readJSON(await local.fetch(origin + '/api/state', {signal: AbortSignal.timeout(5000)}));
      requireCheck(typeof state.local_device?.id === 'string' && !!state.local_device.id && Array.isArray(state.chat_messages) && state.settings && typeof state.settings === 'object', 'DESKTOP_STATE_UNAVAILABLE');
      const failedHistory = typeof state.chat_history_error === 'string' && state.chat_history_error.length > 0;
      requireCheck(failedHistory === historyUnavailable, 'CHAT_HISTORY_API_STATE_MISMATCH');
      requireCheck((state.chat_history_limit_exceeded === true) === historyLimitExceeded, 'CHAT_HISTORY_LIMIT_STATE_MISMATCH');
      checks.chat_history_api = historyUnavailable ? 'unavailable' : 'available';
      step = 'mcp_contract_and_saved_reads'; await checkMCP();
      step = 'built_browser_ui'; await checkUI(local);
    } else { step = 'closed_desktop_mcp'; await checkMCP(); }
    evidence[stage] = {status: 'PASS', checked_at: new Date().toISOString(), checks};
  } catch (error) {
    const code = error.p2Code || 'CHECK_FAILED';
    if (evidence) {
      evidence[stage] = {status: 'FAIL', checked_at: new Date().toISOString(), failed_check: step, code, checks};
    }
    console.error(`P2 ${['desktop', 'closed'].includes(stage) ? stage : 'arguments'} check FAIL at ${step} (${code}).`);
    process.exitCode = 1;
  } finally {
    let cleanupFailed = false;
    if (socket && socket.readyState === 1) await socket.closeBrowser?.();
    if (socket) socket.close();
    for (const child of children) await stopOwned(child).catch(() => { cleanupFailed = true; });
    try { if (lock !== undefined) { fs.closeSync(lock); fs.unlinkSync(path.join(runtimeRoot, 'p2-check.lock')); } }
    catch { cleanupFailed = true; }
    checks.owned_subprocess_cleanup = !cleanupFailed;
    if (cleanupFailed) {
      process.exitCode = 1;
      if (evidence?.[stage]?.status === 'PASS') evidence[stage] = {status: 'FAIL', checked_at: new Date().toISOString(), failed_check: 'cleanup', code: 'OWNED_CLEANUP_FAILED', checks};
      console.error('P2 owned subprocess cleanup FAIL.');
    }
    if (evidence) fs.writeFileSync(evidencePath, JSON.stringify(evidence, null, 2) + '\n');
    if (!process.exitCode) console.log(JSON.stringify({stage, status: 'PASS', checks}));
  }
})();
