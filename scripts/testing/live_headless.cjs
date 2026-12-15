'use strict';
// Same-PC synthetic fixture adapted from the immutable accepted P7 epoch.
// Configuration pins the new source/build/graph/scan epoch; no physical providers.
const fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto'),net=require('node:net');
const {spawn,execFile}=require('node:child_process');
const {StringDecoder}=require('node:string_decoder');
const {isDeepStrictEqual}=require('node:util');
const repository=fs.realpathSync(path.resolve(__dirname,'../..'));
const readJSON=file=>{try{return JSON.parse(fs.readFileSync(file,'utf8').replace(/^\uFEFF/,''));}catch{throw Object.assign(Error('INVALID_VALIDATION_JSON'),{qaCode:'INVALID_VALIDATION_JSON'});}};
requireCheck(process.argv.length===3&&path.isAbsolute(process.argv[2]),'ABSOLUTE_RUN_CONFIG_REQUIRED');
const configPath=path.resolve(process.argv[2]),config=readJSON(configPath);
requireCheck(config.schemaVersion===1&&path.resolve(config.repositoryRoot)===repository,'RUN_CONFIG_SCOPE');
const moduleRoot=repository,evidenceRoot=path.resolve(config.evidenceRoot);
const desktopPath=config.binaries?.core?.path,legacyDesktopPath=config.binaries?.desktop?.path,mcpPath=config.binaries?.mcp?.path,simulatorPath=config.binaries?.simulator?.path;
const {createLocalClient}=require(path.join(repository,'scripts/testing/legacy/local-api.cjs'));
let cliSequence=0;
const base='http://127.0.0.1:43880',local=createLocalClient({origin:base}),children=new Set();
const checks={status:'PENDING',mode:'same-PC resource-only runtime',physical_resources:0,two_machine_LAN:'NOT RUN',Direct_P2P:'NOT RUN'};
let desktop,mcp,runtime,adapter,env,evidenceWritable=false;
function requireCheck(ok,code){if(!ok)throw Object.assign(Error(code),{qaCode:code});}
const pause=ms=>new Promise(resolve=>setTimeout(resolve,ms));
function bounded(promise,ms,code){let timer;return Promise.race([promise,new Promise((_,reject)=>{timer=setTimeout(()=>reject(Object.assign(Error(code),{qaCode:code})),ms);})]).finally(()=>clearTimeout(timer));}
function hash(file){return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');}
function owned(executable,args,childEnv,stdio=['ignore','pipe','pipe']){const child=spawn(executable,args,{cwd:moduleRoot,env:childEnv,stdio,windowsHide:true});children.add(child);child.completed=new Promise(resolve=>{child.once('error',()=>resolve({failed:true}));child.once('exit',(code,signal)=>resolve({code,signal}));});child.stderr?.on('data',()=>{});return child;}
async function stopOwned(child){if(!child||!children.has(child))return;if(child.exitCode===null&&child.signalCode===null&&child.pid){child.stdin?.end();await bounded(child.completed,200,'EOF_PENDING').catch(()=>{});if(child.exitCode===null&&child.signalCode===null)child.kill();await bounded(child.completed,4000,'OWNED_STOP_FAILED');}}
function powershell(script,childEnv=env){return new Promise((resolve,reject)=>execFile('powershell.exe',['-NoProfile','-NonInteractive','-Command',script],{windowsHide:true,env:childEnv||process.env,timeout:7000,maxBuffer:8192},(err,stdout)=>err?reject(Object.assign(Error('LOCAL_OWNER_CHECK_FAILED'),{qaCode:'LOCAL_OWNER_CHECK_FAILED'})):resolve(stdout)));}
async function freePorts(){await powershell("if(@(Get-NetTCPConnection -State Listen -ErrorAction Stop|Where-Object {$_.LocalPort -in 43880,43889}).Count){exit 3}");}
async function until(fn,code,ms=12000){const start=Date.now();while(Date.now()-start<ms){if(await fn())return;await pause(100);}requireCheck(false,code);}
async function assertOwnedRuntime(){requireCheck(desktop&&desktop.exitCode===null&&desktop.signalCode===null,'OWNED_RUNTIME_NOT_ACTIVE');await powershell("$ErrorActionPreference='Stop';$taskOwnerPID=[int]$env:NEARMITRA_QA_PID;$taskListeners=@(Get-NetTCPConnection -State Listen -LocalPort 43880 -ErrorAction Stop);if($taskListeners.Count -ne 1 -or $taskListeners[0].OwningProcess -ne $taskOwnerPID){exit 4};$taskOwnedProcess=Get-Process -Id $taskOwnerPID -ErrorAction Stop;if([IO.Path]::GetFullPath($taskOwnedProcess.Path) -ine [IO.Path]::GetFullPath($env:NEARMITRA_QA_EXE)){exit 5}",{...env,NEARMITRA_QA_PID:String(desktop.pid),NEARMITRA_QA_EXE:desktopPath});}
async function api(route,body){await assertOwnedRuntime();const r=await local.fetch(base+route,{...(body?{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:JSON.stringify(body)}:{}),signal:AbortSignal.timeout(6000)});requireCheck(r.ok,'LOCAL_API_FAILED');return r.json();}
async function cli(operation,selection,expected=0){if(operation!=='status'&&operation!=='read_cached')await assertOwnedRuntime();const args=['--runtime-command',operation];if(selection)args.push('--selection',Buffer.from(JSON.stringify(selection)).toString('base64url'));const child=owned((++cliSequence%2)?desktopPath:legacyDesktopPath,args,env);let out='',overflow=false;child.stdout.on('data',chunk=>{if(overflow)return;const next=out+chunk.toString('utf8');if(Buffer.byteLength(next)>32768){overflow=true;out='';}else out=next;});const result=await bounded(child.completed,10000,'CLI_TIMEOUT');requireCheck(!overflow,'CLI_OUTPUT_BOUND');requireCheck(result.code===expected,'CLI_EXIT_'+operation.toUpperCase());let response;try{response=JSON.parse(out);}catch{requireCheck(false,'CLI_INVALID_JSON');}requireCheck(response.version===1&&response.mode==='headless','CLI_CONTRACT');requireCheck(!/grant_token|pairing_code|127\.0\.0\.1|nm_bootstrap|"token"|"ticket"|identity\.dpapi/.test(out),'PRIVATE_COMMAND_OUTPUT');return response;}
function stats(){try{return JSON.parse(fs.readFileSync(adapter.stats,'utf8').replace(/^\uFEFF/,''));}catch{return null;}}
async function sample(){const raw=await powershell("$p=Get-Process -Id ([int]$env:NEARMITRA_QA_PID) -ErrorAction Stop; $tcp=@(Get-NetTCPConnection -State Listen -ErrorAction Stop|Where-Object OwningProcess -eq $p.Id); $udp=@(Get-NetUDPEndpoint -ErrorAction Stop|Where-Object OwningProcess -eq $p.Id); if(@($tcp|Where-Object {$_.LocalPort -ne 43880 -or $_.LocalAddress -ne '127.0.0.1'}).Count -or $udp.Count){exit 4}; @{working_set_bytes=$p.WorkingSet64;private_bytes=$p.PrivateMemorySize64;cpu_seconds=$p.CPU;handles=$p.HandleCount;threads=$p.Threads.Count;tcp_listeners=$tcp.Count;udp_listeners=$udp.Count;main_window=[int64]$p.MainWindowHandle}|ConvertTo-Json -Compress",{...env,NEARMITRA_QA_PID:String(desktop.pid)});const value=JSON.parse(raw);requireCheck(value.main_window===0&&value.tcp_listeners===1&&value.udp_listeners===0,'HEADLESS_HAS_GUI_OR_NETWORK_OWNER');return value;}
async function startAdapter(){const server=net.createServer();await new Promise(resolve=>server.listen(0,'127.0.0.1',resolve));const port=server.address().port;await new Promise(resolve=>server.close(resolve));const statsFile=path.join(runtime,'counts.json');const child=owned(simulatorPath,['--listen','127.0.0.1:'+port,'--profile',path.join(runtime,'simulator'),'--stats-file',statsFile],env);let output='';child.stdout.on('data',chunk=>{output+=chunk.toString('utf8');if(output.length>8192)output='';});await until(()=>/Requested access: sensor\.read/.test(output)||child.exitCode!==null,'SIMULATOR_START');requireCheck(child.exitCode===null,'SIMULATOR_EXITED');const pin=/Fingerprint: ([0-9a-f]{64})/.exec(output)?.[1],secret=/One-time pairing secret: ([0-9a-f]{64})/.exec(output)?.[1],operation=/Operation: ([a-z0-9._-]+)\r?\n/.exec(output)?.[1];requireCheck(pin&&secret&&operation,'SIMULATOR_METADATA');output='';child.stdout.removeAllListeners('data');child.stdout.on('data',()=>{});return{child,port,pin,secret,operation,stats:statsFile};}
function startMCP(env) {
  const child = owned(mcpPath, [], env, ['pipe', 'pipe', 'pipe']);
  const decoder = new StringDecoder('utf8');
  const waiting = new Map();
  let sequence = 0, buffered = '', invalid = false;
  function fail() { invalid = true; for (const pending of waiting.values()) { clearTimeout(pending.timer); pending.reject(Object.assign(Error('MCP_PROTOCOL_FAILURE'), {qaCode: 'MCP_PROTOCOL_FAILURE'})); } waiting.clear(); }
  child.once('error', fail); child.once('exit', fail); child.stdin.on('error', fail);
  child.stdout.on('data', data => {
    buffered += decoder.write(data);
    if (Buffer.byteLength(buffered) > 1024 * 1024) return fail();
    for (;;) {
      const end = buffered.indexOf('\n'); if (end < 0) break;
      const line = buffered.slice(0, end); buffered = buffered.slice(end + 1);
      let response; try { response = JSON.parse(line); } catch { return fail(); }
      const item = waiting.get(response.id); if (!item) continue;
      waiting.delete(response.id); clearTimeout(item.timer);
      response.error ? item.reject(Object.assign(Error('MCP_REQUEST_FAILURE'), {qaCode: 'MCP_REQUEST_FAILURE'})) : item.resolve(response.result);
    }
  });
  return {child, request(method, params = {}) {
    requireCheck(!invalid, 'MCP_PROCESS_UNAVAILABLE');
    return new Promise((resolve, reject) => {
      const id = ++sequence, timer = setTimeout(() => { waiting.delete(id); reject(Object.assign(Error('MCP_TIMEOUT'), {qaCode: 'MCP_TIMEOUT'})); }, 8000);
      waiting.set(id, {resolve, reject, timer}); child.stdin.write(JSON.stringify({jsonrpc: '2.0', id, method, params}) + '\n');
    });
  }, async call(name) { const result = await this.request('tools/call', {name, arguments: {}}); requireCheck(!result.isError && result.structuredContent, 'INVALID_TOOL_RESULT'); return result.structuredContent; }};
}

// Pin the reviewed migration epoch before any process or loopback API activity.
function inside(file,root){const relative=path.relative(root,file);return relative!==''&&!relative.startsWith('..'+path.sep)&&relative!=='..'&&!path.isAbsolute(relative);}
function plainPath(file){requireCheck(typeof file==='string'&&path.isAbsolute(file),'ABSOLUTE_VALIDATION_PATH_REQUIRED');let current=path.resolve(file);for(;;){const stat=fs.lstatSync(current);requireCheck(!stat.isSymbolicLink(),'LINKED_VALIDATION_INPUT');const parent=path.dirname(current);if(parent===current)break;current=parent;}return path.resolve(file);}
function ref(value,label){requireCheck(value&&typeof value.path==='string'&&/^[0-9a-f]{64}$/.test(value.sha256||''),label);const file=plainPath(value.path);requireCheck(inside(file,path.join(repository,'build'))&&hash(file)===value.sha256,label);return readJSON(file);}
function freezeOf(receipt){return receipt.sourceFreezeSHA256||receipt.freezeSHA256||receipt.sourceFreeze?.freezeSHA256;}
function passed(receipt){return typeof receipt.status==='string'&&/^PASS(?: |$)/.test(receipt.status);}
function samePath(a,b){return path.resolve(a).toLowerCase()===path.resolve(b).toLowerCase();}
function verifyOwner(folder,token){requireCheck(/^[0-9a-f]{64}$/.test(token||''),'OWNER_TOKEN_REQUIRED');plainPath(folder);const marker=readJSON(plainPath(path.join(folder,'owner.json')));requireCheck(marker.purpose==='repository-migration-validation'&&marker.ownerToken===token,'VALIDATION_OWNER_MISMATCH');}
function guardedBuildInputs(){
 requireCheck(inside(evidenceRoot,path.join(repository,'build'))&&inside(configPath,evidenceRoot),'EVIDENCE_SCOPE');
 verifyOwner(evidenceRoot,config.ownerToken);
 requireCheck(!fs.existsSync(path.join(evidenceRoot,'live-headless-evidence.json')),'PRESERVE_PREVIOUS_LIVE_EVIDENCE');
 evidenceWritable=true;
 const frozen=ref(config.sourceFreeze,'SOURCE_FREEZE_CHANGED'),freezeSHA=config.sourceFreeze.sha256;
 const reviewed=readJSON(plainPath(path.join(evidenceRoot,'root-review.json')));
 requireCheck(reviewed.rootReviewed===true&&reviewed.liveFixtureApproved===true&&reviewed.sourceFreezeSHA256===freezeSHA&&reviewed.runConfigSHA256===hash(configPath)&&reviewed.scriptSHA256===hash(__filename),'ROOT_REVIEW_MISSING');
 requireCheck(frozen.rootApproved===true&&typeof frozen.epoch==='string'&&frozen.epoch.length>0&&Array.isArray(frozen.SDKPaths)&&frozen.SDKPaths.length===234&&frozen.hashes&&Object.keys(frozen.hashes).length>=234,'SOURCE_FREEZE_SCOPE');
 for(const [relative,digest]of Object.entries(frozen.hashes)){
  requireCheck(relative.length>0&&!path.isAbsolute(relative)&&!relative.includes('\\')&&!relative.includes(':')&&!relative.split('/').some(part=>part==='..'||part==='.'||part==='')&&!relative.endsWith('firebase_config.local.go')&&/^[0-9a-f]{64}$/.test(digest),'INVALID_SOURCE_PATH');
  const file=path.resolve(repository,relative);requireCheck(inside(file,repository)&&hash(plainPath(file))===digest,'CURRENT_SOURCE_CHANGED');
 }
 const actualSDK=[];function listSDK(folder){for(const name of fs.readdirSync(folder)){const file=plainPath(path.join(folder,name));if(fs.statSync(file).isDirectory())listSDK(file);else actualSDK.push(path.relative(repository,file).split(path.sep).join('/'));}}
 listSDK(path.join(repository,'third_party/mcp-go-sdk'));requireCheck(isDeepStrictEqual(actualSDK.sort(),[...frozen.SDKPaths].sort())&&actualSDK.every(file=>frozen.hashes[file]),'SDK_PATH_SET_CHANGED');
 const temporary=plainPath(config.temporaryRoot?.path);
 requireCheck(/^C:\\.*\\Temp\\NearMitra-Repository-Migration-[A-Za-z0-9_-]+$/i.test(temporary)&&!inside(temporary,repository),'TEMPORARY_BINARY_SCOPE');
 verifyOwner(temporary,config.temporaryRoot.ownerToken);
 for(const name of ['core','desktop','mcp','simulator']){
  const item=config.binaries[name];requireCheck(item&&/^[0-9a-f]{64}$/.test(item.sha256||''),'BINARY_HASH_REQUIRED');const file=plainPath(item.path);
  if(name==='core'||name==='simulator')requireCheck(inside(file,temporary),'TEMPORARY_BINARY_SCOPE');
  else requireCheck(samePath(file,path.join(repository,'nearmitra-windows-app/build/current',name==='desktop'?'NearMitra.exe':'NearMitra-MCP.exe')),'FIXED_BINARY_SCOPE');
  requireCheck(hash(file)===item.sha256,'CURRENT_BINARY_CHANGED');
 }
 const compiler=config.compiler;requireCheck(compiler?.version==='go1.26.12'&&compiler.sha256==='a8fad7a4f4d426b19d6b2e6def4f2b244f1829aabfc68c80ea315e59f6210665'&&hash(plainPath(compiler.path))===compiler.sha256&&samePath(compiler.path,path.join(repository,'build/p7-tools/go1.26.12/go/bin/go.exe')),'COMPILER_CHANGED');
 for(const key of ['goCache','goPath','moduleCache'])requireCheck(typeof compiler.cache?.[key]==='string'&&path.isAbsolute(compiler.cache[key]),'EXPLICIT_TOOL_CACHE_REQUIRED');
 const built=ref(config.receipts?.build,'BUILD_RECEIPT_CHANGED');requireCheck(passed(built)&&freezeOf(built)===freezeSHA&&built.goSHA256===compiler.sha256,'CURRENT_BUILD_RECEIPT_MISSING');
 for(const name of ['core','desktop','mcp','simulator'])requireCheck(built.binaries?.[name]?.sha256===config.binaries[name].sha256&&samePath(built.binaries[name].path,config.binaries[name].path),'BUILD_BINARY_MISMATCH');
 const graph=ref(config.receipts.graph,'GRAPH_RECEIPT_CHANGED');requireCheck(passed(graph)&&freezeOf(graph)===freezeSHA&&graph.noPrivateFirebaseSourceSelectedOrRead===true,'CORE_GRAPH_NOT_VERIFIED');
 for(const mode of ['source','core','desktop','mcp']){
  const scan=ref(config.receipts.scans?.[mode],'SCAN_RECEIPT_CHANGED');requireCheck(passed(scan)&&freezeOf(scan)===freezeSHA&&Array.isArray(scan.findingIDs)&&scan.findingIDs.length===0&&Array.isArray(scan.scannerErrors)&&scan.scannerErrors.length===0&&scan.command?.exitCode===0,'CURRENT_SCAN_NOT_PASSED');
  if(mode!=='source')requireCheck(scan.binarySHA256===config.binaries[mode].sha256,'SCAN_BINARY_MISMATCH');
 }
 const legacy=path.join(repository,'tests/compatibility/mcp-sdk-v1');requireCheck(samePath(config.legacyClientRoot,legacy),'LEGACY_CLIENT_SCOPE');
 const expectedLegacy={'go.mod':'75ea6fa94d61ced2620968db8be61a4bdfd05fd3344863da86183c0def73ba60','go.sum':'81c511352bc1dd954cf432005502383ac68ba480c49ebfabe2ae2e02d8c0c755','main.go':'c3b56cc6ab9d3fff229c9a6e0de6f72d0f2bbdd212fbfce86771ab3e2e71baf8'};
 for(const[name,digest]of Object.entries(expectedLegacy))requireCheck(hash(plainPath(path.join(legacy,name)))===digest,'LEGACY_CLIENT_CHANGED');
 requireCheck(!process.env.GOEXPERIMENT&&!process.env.GODEBUG&&!fs.existsSync(path.join(evidenceRoot,'running.json')),'ACCEPTANCE_COMMAND_STILL_RUNNING');
 checks.sourceFreezeSHA256=freezeSHA;checks.runConfigSHA256=hash(configPath);checks.buildCompiler='go1.26.12';checks.independently_compiled_core=true;checks.mixed_new_and_existing_CLI=true;checks.P7ScopedClosureApproved=true;checks.repository_migration_acceptance='PENDING';checks.P8_started=false;
}

async function main(){
 guardedBuildInputs();
 await freePorts();checks.hashes={desktop:hash(desktopPath),MCP:hash(mcpPath),simulator:hash(simulatorPath)};
 runtime=fs.mkdtempSync(path.join(evidenceRoot,'live-runtime-'));const appDir=path.join(runtime,'NearMitra');fs.mkdirSync(appDir);const tmp=path.join(runtime,'tmp');fs.mkdirSync(tmp);
 // Poison legacy config/schedules: resource-only startup must not inspect or
 // execute either. These are synthetic text files, not real user settings.
 const sentinels={'config.json':'not valid legacy settings','relay-schedules.json':'not executable fixture','wan_config.json':'not WAN configuration'};
 for(const [name,value] of Object.entries(sentinels))fs.writeFileSync(path.join(appDir,name),value);
 env={...process.env,APPDATA:runtime,LOCALAPPDATA:runtime,USERPROFILE:runtime,TEMP:tmp,TMP:tmp,NEARMITRA_FIREBASE_URL:'',NEARMITRA_FIREBASE_AUTH:''};
 for(const name of Object.keys(env))if(name.startsWith('NEARMITRA_'))delete env[name];env.NEARMITRA_FIREBASE_URL='';env.NEARMITRA_FIREBASE_AUTH='';
 desktop=owned(desktopPath,['--headless'],env);await until(async()=>{try{return(await cli('status')).status==='ok';}catch{return false;}},'HEADLESS_START');
 checks.no_legacy_config_or_schedule_initialization=Object.entries(sentinels).every(([name,value])=>fs.readFileSync(path.join(appDir,name),'utf8')===value);
 requireCheck(checks.no_legacy_config_or_schedule_initialization,'LEGACY_SENTINELS_CHANGED');
 const idle=await cli('status');requireCheck(!idle.workspace.audio.available&&idle.workspace.ollama.status==='unknown'&&!idle.selection,'UNHOSTED_STATE_NOT_UNKNOWN');
 adapter=await startAdapter();await until(()=>stats()?.read_requests===0,'INITIAL_COUNTS');const before=stats();requireCheck(before.total_requests===0,'STARTUP_NETWORK_READ');
 const paired=await api('/api/extensions/external/pair',{host:'127.0.0.1',port:adapter.port,fingerprint:adapter.pin,pairing_code:adapter.secret,approved:true,operation_id:adapter.operation});adapter.secret='';requireCheck(paired.extension.pairing==='paired','PAIR_FAILED');
 let selected=(await cli('status')).selection;requireCheck(selected?.operation.OperationID===adapter.operation,'SELECTION_MISSING');
 const first=await cli('read_selected',selected);requireCheck(first.status==='observed'&&first.observation.value===22.5&&first.observation.simulated===true,'EXPLICIT_READ_FAILED');await until(()=>stats()?.read_requests===1,'READ_COUNT');const counts=stats();
 mcp=startMCP(env);await mcp.request('initialize',{protocolVersion:'2025-06-18',capabilities:{},clientInfo:{name:'p6-headless',version:'1'}});mcp.child.stdin.write('{"jsonrpc":"2.0","method":"notifications/initialized"}\n');
 const tools=(await mcp.request('tools/list')).tools,projection=tools.map(({name,inputSchema,outputSchema})=>({name,inputSchema,outputSchema})).sort((a,b)=>a.name.localeCompare(b.name));const golden=JSON.parse(fs.readFileSync(path.join(repository,'integrations/mcp/testdata/tools-list-schema.v1.json'),'utf8'));requireCheck(isDeepStrictEqual(projection,golden),'MCP_CONTRACT_CHANGED');checks.MCP_tools=tools.length;
 const latencies=[];for(let i=0;i<6;i++){const start=performance.now();const [a,b]=await Promise.all([cli('read_cached'),cli('status')]);latencies.push(performance.now()-start);for(const reply of[a,b]){const cap=reply.workspace.extension_capabilities.find(c=>c.operation_id===adapter.operation);requireCheck(cap?.last_observation?.value===22.5&&!cap.stale,'CACHED_CLI_VALUE');}const saved=await mcp.call('get_windows_resource_workspace');const cap=saved.extension_capabilities.find(c=>c.operation_id===adapter.operation);requireCheck(cap?.last_observation?.observed_at===first.observation.observed_at,'MCP_SAVED_MISMATCH');}
 const toolRoot=path.dirname(path.dirname(config.compiler.path));
 const legacyEnv={...env,GOROOT:toolRoot,GOENV:'off',GOTOOLCHAIN:'local',GOWORK:'off',GOTELEMETRY:'off',GOPROXY:'off',GOSUMDB:'off',GONOPROXY:'',GONOSUMDB:'',GOPRIVATE:'',CGO_ENABLED:'0',GOPATH:config.compiler.cache.goPath,GOMODCACHE:config.compiler.cache.moduleCache,GOCACHE:config.compiler.cache.goCache,GOFLAGS:'-mod=readonly',PATH:path.join(toolRoot,'bin')+';'+process.env.PATH};
 const legacy=owned(path.join(toolRoot,'bin/go.exe'),['-C',config.legacyClientRoot,'run','.',mcpPath],legacyEnv);
  let legacyOutput='',legacyOverflow=false;legacy.stdout.on('data',chunk=>{if(legacyOverflow)return;const next=legacyOutput+chunk.toString('utf8');if(Buffer.byteLength(next)>8192){legacyOverflow=true;legacyOutput='';}else legacyOutput=next;});
 requireCheck((await bounded(legacy.completed,20000,'LEGACY_CLIENT_TIMEOUT')).code===0,'LEGACY_CLIENT_EXIT');
  requireCheck(!legacyOverflow,'LEGACY_OUTPUT_BOUND');
 const old=JSON.parse(legacyOutput);
 requireCheck(old.client_sdk==='v1.0.0'&&old.protocol==='2025-06-18'&&old.tools===4&&old.workspace_available===true&&old.simulated_value===22.5&&old.observed_at===first.observation.observed_at,'LEGACY_SAVED_CONTRACT');
 checks.original_SDK_client={version:old.client_sdk,protocol:old.protocol,tools:old.tools,saved_reads:old.saved_tool_calls,simulated_value:old.simulated_value};
 requireCheck(stats().total_requests===counts.total_requests&&stats().read_requests===1,'SAVED_READ_TRIGGERED_SOURCE');checks.two_concurrent_CLI_clients=12;checks.MCP_saved_reads=6;checks.additional_adapter_requests=0;checks.simulated_value=22.5;checks.unit=first.observation.unit;
 // Unbound old routes remain unavailable even to the manual setup session.
 for(const route of['read','remove','test']){await assertOwnedRuntime();const response=await local.fetch(base+'/api/extensions/external/'+route,{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:'{}'});requireCheck(response.status===503,'UNBOUND_ROUTE_OPEN');}
 const beforeRestart=stats();const oldSelection=selected;
 const firstShutdown=await cli('shutdown');requireCheck(firstShutdown.status==='shutdown_requested','FIRST_SHUTDOWN_ACK');requireCheck((await bounded(desktop.completed,5000,'FIRST_ROOT_DRAIN')).code===0,'FIRST_ROOT_EXIT');await freePorts();
 requireCheck((await mcp.call('get_windows_resource_workspace')).available===false,'BETWEEN_RUNS_NOT_UNAVAILABLE');
 desktop=owned(desktopPath,['--headless'],env);await until(async()=>{try{return(await cli('status')).status==='ok';}catch{return false;}},'RESTART_START');
 const restored=await cli('status');selected=restored.selection;requireCheck(selected&&selected.incarnation!==oldSelection.incarnation&&isDeepStrictEqual(selected.operation,oldSelection.operation),'RESTART_SELECTION_NOT_FRESH');
 requireCheck(restored.workspace.extension_capabilities.every(cap=>!cap.last_observation),'RESTART_RESTORED_LIVE_OBSERVATION');
 requireCheck(stats().total_requests===beforeRestart.total_requests,'RESTART_SENT_SOURCE_REQUEST');
 requireCheck((await cli('read_selected',oldSelection,1)).status==='selection_changed'&&stats().total_requests===beforeRestart.total_requests,'RESTART_ACCEPTED_OLD_SELECTION');
 const restartedRead=await cli('read_selected',selected);requireCheck(restartedRead.observation?.value===22.5,'RESTART_READ_FAILED');await until(()=>stats()?.read_requests===2,'RESTART_READ_COUNT');checks.restart_same_profile_fresh_selection=true;checks.restart_restored_live_state=false;checks.restart_auto_source_requests=0;checks.explicit_adapter_reads=2;
 const beforeRevoke=stats();const revoked=await cli('revoke_selected',selected);requireCheck(revoked.status==='revoked_local','REVOKE_FAILED');await until(()=>stats()?.total_requests>beforeRevoke.total_requests,'REVOKE_REQUEST_MISSING');const afterRevoke=stats();const denied=await cli('read_selected',selected,1);requireCheck(denied.status==='selection_changed','OLD_SELECTION_ACCEPTED');requireCheck(stats().total_requests===afterRevoke.total_requests,'DENIED_REQUEST_SENT');checks.revoke_and_old_selection_denial=true;
 checks.idle_samples=[await sample()];for(let i=0;i<3;i++){await pause(10000);checks.idle_samples.push(await sample());}checks.idle_seconds=30;checks.command_pair_latency_ms=latencies;
 const shutdown=await cli('shutdown');requireCheck(shutdown.status==='shutdown_requested','SHUTDOWN_ACK');const exit=await bounded(desktop.completed,5000,'ROOT_SHUTDOWN_PENDING');requireCheck(exit.code===0,'ROOT_SHUTDOWN_FAILED');checks.graceful_headless_exit_code=exit.code;await freePorts();
 const closed=await mcp.call('get_windows_resource_workspace');requireCheck(closed.available===false&&!!closed.reason,'CLOSED_RUNTIME_NOT_UNAVAILABLE');checks.closed_runtime_unavailable=true;mcp.child.stdin.end();requireCheck((await bounded(mcp.child.completed,3000,'MCP_EOF')).code===0,'MCP_EOF_FAILED');checks.MCP_clean_EOF=true;
 checks.status='PASS';
}
(async()=>{let code=0;try{await main();}catch(error){code=1;checks.status='FAIL';checks.failure=/^[A-Z0-9_]+$/.test(error.qaCode||'')?error.qaCode:'UNCLASSIFIED_LOCAL_CHECK';}finally{for(const child of[...children].reverse()){try{await stopOwned(child);}catch{code=1;checks.status='FAIL';checks.cleanup_failure=true;}}checks.owned_children_closed=[...children].every(child=>child.exitCode!==null||child.signalCode!==null);if(!checks.owned_children_closed){code=1;checks.status='FAIL';}checks.executed_at=new Date().toISOString();if(evidenceWritable){try{fs.writeFileSync(path.join(evidenceRoot,'live-headless-evidence.json'),JSON.stringify(checks,null,2),{flag:'wx'});}catch{code=1;checks.status='FAIL';checks.failure='EVIDENCE_WRITE_FAILED';}}console.log(JSON.stringify(checks,null,2));process.exitCode=code;}})();
