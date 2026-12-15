const localAPI = require('./local-api.cjs').createLocalClient();
const fetch = localAPI.fetch;
// Milestone 12 built desktop/stdio MCP test. All hardware observations below
// are local fixtures; screenshots never establish physical recognition/weight.
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict'),http=require('node:http');
const {spawn}=require('node:child_process'),{createInterface}=require('node:readline');
const experiments=require('../../../apps/windows/internal/ui/web/replay-experiment.js'),fixtures=require('../../../apps/windows/internal/ui/web/batch-replay-fixtures.js');
const root=path.resolve(__dirname, '../../..'),out=path.join(root,'nearmitra-windows-app/build/research-lab'),base='http://127.0.0.1:43880';
const pause=ms=>new Promise(r=>setTimeout(r,ms));
async function until(fn){for(let i=0;i<120;i++){if(await fn())return;await pause(100);}throw Error('Condition timed out');}
async function json(url,options){const r=await fetch(url,options);if(!r.ok)throw Error('HTTP '+r.status);return r.json();}
(async()=>{
 fs.mkdirSync(out,{recursive:true});let edge,ws,mcp,oldConfig;let mode='positive',gatewayRequests=0,controlRequests=0;const screenshots=[],requests=[],pending=new Map();let id=0;
 const gateway=http.createServer((r,w)=>{gatewayRequests++;if(r.method!=='GET')controlRequests++;if(mode==='failure'){w.writeHead(503);w.end();}else w.end('{"weight_kg":12.75}');});
 await new Promise(r=>gateway.listen(0,'127.0.0.1',r));
 let rpcID=0;const rpcPending=new Map();
 function rpc(method,params){return new Promise((resolve,reject)=>{const n=++rpcID,timer=setTimeout(()=>reject(Error('MCP timeout')),6000);rpcPending.set(n,{resolve,reject,timer});mcp.stdin.write(JSON.stringify({jsonrpc:'2.0',id:n,method,params})+'\n');});}
 const readReplay=async()=> (await rpc('tools/call',{name:'get_windows_replay_result',arguments:{}})).structuredContent;
 try{
  await until(async()=>{try{return(await fetch(base+'/replay-publication.js')).ok;}catch{return false;}});
  oldConfig=await json(base+'/api/iot/config');
  const configure=scale_url=>json(base+'/api/iot/config',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({...oldConfig,scale_url})});
  mcp=spawn(path.join(out,'NearMitra-MCP.exe'),[],{windowsHide:true,stdio:['pipe','pipe','pipe']});mcp.stderr.on('data',()=>{});
  createInterface({input:mcp.stdout}).on('line',line=>{const p=JSON.parse(line),v=rpcPending.get(p.id);if(v){clearTimeout(v.timer);rpcPending.delete(p.id);p.error?v.reject(Error(JSON.stringify(p.error))):v.resolve(p.result);}});
  await rpc('initialize',{protocolVersion:'2025-06-18',capabilities:{},clientInfo:{name:'workspace-research',version:'1'}});mcp.stdin.write('{"jsonrpc":"2.0","method":"notifications/initialized"}\n');
  const tools=(await rpc('tools/list',{})).tools.map(t=>t.name);assert.equal(tools.length,4);
  assert.equal((await readReplay()).status,'no_completed_replay');
  const profile=path.join(out,'edge-'+Date.now());edge=spawn('C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',['--headless=new','--no-first-run','--no-default-browser-check','--remote-debugging-address=127.0.0.1','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{windowsHide:true,stdio:'ignore'});
  await until(()=>fs.existsSync(path.join(profile,'DevToolsActivePort')));const port=fs.readFileSync(path.join(profile,'DevToolsActivePort'),'utf8').split('\n')[0];
  const targets=await json('http://127.0.0.1:'+port+'/json/list');ws=new WebSocket(targets.find(t=>t.type==='page').webSocketDebuggerUrl);await new Promise((r,j)=>{ws.onopen=r;ws.onerror=j;});
  ws.onmessage=e=>{const p=JSON.parse(e.data);if(p.method==='Network.requestWillBeSent')requests.push({url:p.params.request.url,method:p.params.request.method});const v=pending.get(p.id);if(v){clearTimeout(v.timer);pending.delete(p.id);p.error?v.reject(Error(JSON.stringify(p.error))):v.resolve(p.result);}};
  function send(method,params={}){return new Promise((resolve,reject)=>{const n=++id,timer=setTimeout(()=>reject(Error('CDP timeout')),15000);pending.set(n,{resolve,reject,timer});ws.send(JSON.stringify({id:n,method,params}));});}
  async function evaluate(expression){const r=await send('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true});if(r.exceptionDetails)throw Error(JSON.stringify(r.exceptionDetails));return r.result.value;}
  async function screenshot(name,anchor){await evaluate(`document.getElementById(${JSON.stringify(anchor)}).scrollIntoView({block:'start'})`);await pause(80);const theme=name.includes('-dark')?'dark':name.includes('-light')?'light':null;if(theme){const r=await fetch(base+'/api/set-theme',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({theme})});assert.equal(r.ok,true);await evaluate(`localStorage.setItem('nearmitra_theme',${JSON.stringify(theme)});applyAppTheme(${JSON.stringify(theme)})`);}const png=await send('Page.captureScreenshot',{format:'png'});if(theme)assert.equal(await evaluate(`document.body.classList.contains(${JSON.stringify(theme+'-theme')})`),true);const file=path.join(out,name+'.png');fs.writeFileSync(file,Buffer.from(png.data,'base64'));screenshots.push(file);}
  async function importFile(file){const d=await send('DOM.getDocument');const n=await send('DOM.querySelector',{nodeId:d.root.nodeId,selector:'#batchReplayImport'});await send('DOM.setFileInputFiles',{nodeId:n.nodeId,files:[file]});}
  await send('Page.enable');await send('Network.enable');await send('Emulation.setDeviceMetricsOverride',{width:1440,height:1100,deviceScaleFactor:1,mobile:false});await send('Page.navigate',{url:await localAPI.browserURL()});
  await until(()=>evaluate("document.getElementById('batchReplayScenario')?.options.length===7"));
  await evaluate("Array.from(document.querySelectorAll('button')).find(b=>b.getAttribute('onclick')===\"switchTab('iot')\").click()");
  await configure('');await evaluate('loadResourceWorkspace()');
  assert.match(await evaluate("document.getElementById('resourceWorkspaceScale').textContent"),/not configured/);
  await evaluate("applyAppTheme('dark')");await screenshot('phase1-live-dark-normal','resourceWorkspaceRoot');
  // Keyboard: native Enter activates the focused view button; Tab keeps a
  // visible focus outline. These are real browser key events, not click calls.
  await evaluate("document.getElementById('workspaceReplayTab').focus()");await send('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',text:'\r',windowsVirtualKeyCode:13});await send('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
  assert.equal(await evaluate("document.getElementById('workspaceReplayPanel').hidden"),false);
  await send('Input.dispatchKeyEvent',{type:'keyDown',key:'Tab',code:'Tab',windowsVirtualKeyCode:9});await send('Input.dispatchKeyEvent',{type:'keyUp',key:'Tab',code:'Tab',windowsVirtualKeyCode:9});
  const keyboard=await evaluate("({id:document.activeElement.id||document.activeElement.tagName,outline:getComputedStyle(document.activeElement).outlineStyle})");assert.notEqual(keyboard.outline,'none');
  const narrowChecks=[];
  for(const theme of ['dark','light']){await evaluate(`document.body.className=${JSON.stringify(theme+'-theme')}`);for(const width of [1440,760]){await send('Emulation.setDeviceMetricsOverride',{width,height:1100,deviceScaleFactor:1,mobile:false});await evaluate("showWorkspaceView('live')");const noOverflow=await evaluate("document.getElementById('resourceWorkspaceRoot').scrollWidth<=document.getElementById('resourceWorkspaceRoot').clientWidth+1");assert.equal(noOverflow,true);narrowChecks.push({theme,width,no_workspace_overflow:noOverflow});await screenshot(`phase1-live-${theme}-${width}`,'resourceWorkspaceRoot');}}
  await send('Emulation.setDeviceMetricsOverride',{width:1440,height:1100,deviceScaleFactor:1,mobile:false});await evaluate("document.body.className='dark-theme';showWorkspaceView('live')");
  await configure('http://127.0.0.1:'+gateway.address().port+'/scale');await evaluate('loadResourceWorkspace()');
  await evaluate("document.getElementById('resourceWorkspaceScaleRead').click()");await until(()=>evaluate('!resourceScaleRequest'));mode='failure';await evaluate("document.getElementById('resourceWorkspaceScaleRead').click()");await until(()=>evaluate('!resourceScaleRequest'));
  assert.match(await evaluate("document.getElementById('resourceWorkspaceScale').textContent"),/12.75 kg.*STALE.*gateway failure/);
  await screenshot('phase1-scale-failure-after-success','resourceWorkspaceScale');
  // Staged renderer fixture, explicitly not a real phone approval/read.
  await evaluate(`(async()=>{const view=(await(await fetch('/api/resources/workspace')).json()).workspace;view.selected_peer={name:'Phone UI fixture',reachable:false,identity_scope:'discovery_session'};view.battery={last_success:{percent:73,observed_at:'2026-01-01T00:00:00Z'},stale:true,latest_attempt:{status:'disconnected',reason:'Staged UI fixture: phone disconnected'}};renderResourceWorkspace(view)})()`);
  assert.match(await evaluate("document.getElementById('resourceWorkspaceBattery').textContent"),/73%.*STALE/);await screenshot('phase1-stale-phone-ui-fixture','resourceWorkspaceBattery');
  await evaluate("showWorkspaceView('replay')");await importFile(path.join(root,'scripts/testing/legacy/replay-experiments/college-batch.experiment.json'));await until(()=>evaluate("!batchReplayInputError && document.getElementById('batchReplayScenario').value==='__imported'"));
  await screenshot('phase1-import-review','batchReplayLab');
  const invalid=path.join(out,'invalid-import.json');fs.writeFileSync(invalid,'{bad');await importFile(invalid);await until(()=>evaluate("document.getElementById('batchReplayRun').disabled"));await screenshot('phase1-invalid-import','batchReplayImportStatus');
  await evaluate("document.getElementById('batchReplayScenario').value='match';reviewBatchReplaySelection();runBatchReplay();saveReplayComparison('A')");
  const variant=experiments.fromBatch(fixtures.get('mismatch'));variant.batch.item_weight_kg=4;variant.batch.tolerance_kg=0.2;
  const file=path.join(out,'imported-variant.json');fs.writeFileSync(file,experiments.serialize(variant));await importFile(file);await until(()=>evaluate("!batchReplayInputError && document.getElementById('batchReplayScenario').value==='__imported'"));
  await evaluate("document.getElementById('batchReplayRun').click();document.getElementById('replaySaveB').click()");await until(()=>evaluate('!replayPublishRunning'));
  assert.match(await evaluate("document.getElementById('replayComparisonStatus').textContent"),/Item weight.*Batch tolerance/);
  assert.equal(await evaluate("document.getElementById('batchReplayOutcome').textContent"),'MISMATCH');await screenshot('phase2-completed-result','batchReplayOutcome');await screenshot('phase2-comparison','replayComparisonTitle');
  const comparison=await evaluate('NearMitraReplayComparison.compare(replayComparisonA,replayComparisonB)');assert.deepEqual(await evaluate('NearMitraReplayComparison.compare(replayComparisonA,replayComparisonB)'),comparison);
  const downloads=path.join(out,'downloads-'+Date.now());fs.mkdirSync(downloads,{recursive:true});await send('Browser.setDownloadBehavior',{behavior:'allow',downloadPath:downloads});await evaluate("document.getElementById('replayComparisonExport').click()");await until(()=>fs.existsSync(path.join(downloads,'nearmitra-replay-comparison.v1.json')));assert.deepEqual(JSON.parse(fs.readFileSync(path.join(downloads,'nearmitra-replay-comparison.v1.json'),'utf8')),comparison);
  for(const theme of ['dark','light']){await evaluate(`document.body.className=${JSON.stringify(theme+'-theme')}`);await send('Emulation.setDeviceMetricsOverride',{width:760,height:1100,deviceScaleFactor:1,mobile:false});assert.equal(await evaluate("document.getElementById('resourceWorkspaceRoot').scrollWidth<=document.getElementById('resourceWorkspaceRoot').clientWidth+1"),true);await screenshot('phase2-comparison-'+theme+'-narrow','replayComparisonTitle');}
  const countBefore=gatewayRequests,runSequenceBefore=await evaluate('replayPublishSequence'),backendBefore=(await json(base+'/api/resources/workspace')).workspace;
  const first=await readReplay();assert.equal(first.status,'completed');assert.equal(first.result.source,'imported_file');assert.equal(first.result.camera_declared_verified,true);assert.equal(first.result.independently_verified_by_nearmitra,false);assert.equal(first.result.outcome,'MISMATCH');
  for(let i=0;i<8;i++)assert.deepEqual(await readReplay(),first);
  assert.equal(await evaluate('replayPublishSequence'),runSequenceBefore);
  await rpc('tools/call',{name:'get_windows_resource_workspace',arguments:{}});await rpc('tools/call',{name:'get_windows_audio_activity',arguments:{}});
  const backendAfter=(await json(base+'/api/resources/workspace')).workspace;assert.deepEqual(backendAfter.scale,backendBefore.scale);assert.deepEqual(backendAfter.battery,backendBefore.battery);assert.equal(gatewayRequests,countBefore);assert.equal(gatewayRequests,2);assert.equal(controlRequests,0);
  assert.equal(requests.filter(r=>/\/api\/resources\/check/.test(r.url)).length,0);
  await configure(oldConfig.scale_url);oldConfig=null;
  const pid=Number(process.argv.find(a=>a.startsWith('--desktop-pid='))?.slice(14));assert.ok(Number.isSafeInteger(pid)&&pid>0);process.kill(pid);await pause(200);
  const closed=await readReplay();assert.equal(closed.status,'desktop_unavailable');
  const evidence={phase1:{keyboard,narrowChecks,screenshots,phone:'staged renderer fixture; not real phone',scale:{success_kg:12.75,next_attempt:'gateway_failure',prior_stale:true,gateway_requests:gatewayRequests,tare_requests:controlRequests}},phase2:{comparison,repeat_equal:true,downloaded_export_equal:true},phase3:{tools,completed:first,closed,repeated_reads:9,additional_gateway_reads:0,phone_requests:0,no_replay_rerun:true},physical_camera_recognition:'NOT RUN',physical_scale_accuracy:'NOT RUN'};
  fs.writeFileSync(path.join(out,'ui-mcp-evidence.json'),JSON.stringify(evidence,null,2));console.log(JSON.stringify({screenshots:screenshots.length,tools,comparison:'passed',mcp:'no_completed / completed / closed passed',gateway_requests:gatewayRequests,tare_requests:controlRequests}));
 }finally{
  if(oldConfig)await json(base+'/api/iot/config',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(oldConfig)}).catch(()=>{});
  if(ws?.readyState===WebSocket.OPEN)ws.close();if(edge)edge.kill();if(mcp){mcp.stdin.end();setTimeout(()=>mcp.kill(),500).unref();}
  for(const p of pending.values())clearTimeout(p.timer);for(const p of rpcPending.values())clearTimeout(p.timer);gateway.closeAllConnections();await new Promise(r=>gateway.close(r));
 }
})().catch(e=>{console.error(e);process.exitCode=1;});
