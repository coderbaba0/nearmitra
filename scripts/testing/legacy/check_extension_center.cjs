const localAPI = require('./local-api.cjs').createLocalClient();
const fetch = localAPI.fetch;
// Built Windows extension lifecycle + existing shared capability/MCP path.
const fs=require('node:fs'),path=require('node:path'),assert=require('node:assert/strict');
const {spawn}=require('node:child_process'),{createInterface}=require('node:readline');
const root=path.resolve(__dirname, '../../..'),out=path.join(root,'nearmitra-windows-app/build/extensions'),base='http://127.0.0.1:43880',id='nearmitra.sample-device-simulator';
const stage=process.argv.find(a=>a.startsWith('--stage='))?.slice(8)||'first';
const pause=ms=>new Promise(r=>setTimeout(r,ms));
async function until(fn){for(let i=0;i<120;i++){if(await fn())return;await pause(75);}throw Error('Condition timed out');}
async function get(url){const r=await fetch(base+url);if(!r.ok)throw Error('HTTP '+r.status);return r.json();}
async function action(url,body){return fetch(base+url,{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:JSON.stringify({id,...body})});}
(async()=>{
 fs.mkdirSync(out,{recursive:true});let mcp,edge,ws,rpcID=0,cdpID=0;const rpcPending=new Map(),pending=new Map(),shots=[],reads=[];
 try{
  await until(async()=>{try{return(await get('/api/extensions')).version===1;}catch{return false;}});
  mcp=spawn(path.join(out,'NearMitra-MCP.exe'),[],{windowsHide:true,stdio:['pipe','pipe','pipe']});mcp.stderr.on('data',()=>{});
  createInterface({input:mcp.stdout}).on('line',line=>{const p=JSON.parse(line),v=rpcPending.get(p.id);if(v){clearTimeout(v.timer);rpcPending.delete(p.id);p.error?v.reject(Error(JSON.stringify(p.error))):v.resolve(p.result);}});
  function rpc(method,params){return new Promise((resolve,reject)=>{const n=++rpcID,timer=setTimeout(()=>reject(Error('MCP timeout')),6000);rpcPending.set(n,{resolve,reject,timer});mcp.stdin.write(JSON.stringify({jsonrpc:'2.0',id:n,method,params})+'\n');});}
  await rpc('initialize',{protocolVersion:'2025-06-18',capabilities:{},clientInfo:{name:'extension-lifecycle',version:'1'}});mcp.stdin.write('{"jsonrpc":"2.0","method":"notifications/initialized"}\n');
  const tools=(await rpc('tools/list',{})).tools.map(t=>t.name);assert.equal(tools.length,4);
  const shared=async()=> (await rpc('tools/call',{name:'get_windows_resource_workspace',arguments:{}})).structuredContent.extension_capabilities||[];
  if(stage==='restart'){
   const state=(await get('/api/extensions')).extension;assert.equal(state.enabled,true);assert.equal(state.connected,'unknown');assert.equal(state.last_observation,undefined);assert.equal(state.mode,'online');
   for(let i=0;i<4;i++){const caps=await shared();assert.equal(caps.length,1);assert.equal(caps[0].simulated,true);assert.equal(caps[0].readiness,'unknown');assert.equal(caps[0].last_observation,undefined);}
   assert.equal((await action('/api/extensions/enabled',{enabled:false})).status,200);
   fs.writeFileSync(path.join(out,'restart-evidence.json'),JSON.stringify({enabled_preference_survived:true,connection_rechecked:false,discovery_started_no_read:true,disabled_for_next_restart:true},null,2));console.log('Enabled preference survived actual desktop restart; no connection/read invented.');return;
  }
  if(stage==='disabled-restart'){
   assert.equal((await get('/api/extensions')).extension.enabled,false);assert.deepEqual(await shared(),[]);assert.equal((await action('/api/extensions/test',{})).status,403);
   fs.writeFileSync(path.join(out,'disabled-restart-evidence.json'),JSON.stringify({disabled_preference_survived:true,capability_absent:true,read_status:403},null,2));console.log('Disabled preference survived actual desktop restart; read blocked.');return;
  }
  assert.equal((await get('/api/extensions')).extension.enabled,false);assert.deepEqual(await shared(),[]);
  const profile=path.join(out,'edge-'+Date.now());edge=spawn('C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe',['--headless=new','--no-first-run','--no-default-browser-check','--remote-debugging-address=127.0.0.1','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{windowsHide:true,stdio:'ignore'});
  await until(()=>fs.existsSync(path.join(profile,'DevToolsActivePort')));const port=fs.readFileSync(path.join(profile,'DevToolsActivePort'),'utf8').split('\n')[0];const targets=await(await fetch('http://127.0.0.1:'+port+'/json/list')).json();ws=new WebSocket(targets.find(t=>t.type==='page').webSocketDebuggerUrl);await new Promise((r,j)=>{ws.onopen=r;ws.onerror=j;});
  ws.onmessage=e=>{const p=JSON.parse(e.data),v=pending.get(p.id);if(v){clearTimeout(v.timer);pending.delete(p.id);p.error?v.reject(Error(JSON.stringify(p.error))):v.resolve(p.result);}};
  function send(method,params={}){return new Promise((resolve,reject)=>{const n=++cdpID,timer=setTimeout(()=>reject(Error('CDP timeout')),10000);pending.set(n,{resolve,reject,timer});ws.send(JSON.stringify({id:n,method,params}));});}
  async function evaluate(expression){const r=await send('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true});if(r.exceptionDetails)throw Error(JSON.stringify(r.exceptionDetails));return r.result.value;}
  async function shot(name,anchor='extensionCenterRoot'){await evaluate(`document.getElementById(${JSON.stringify(anchor)}).scrollIntoView({block:'start'});window.scrollTo(0,0)`);const image=await send('Page.captureScreenshot',{format:'png'});const file=path.join(out,name+'.png');fs.writeFileSync(file,Buffer.from(image.data,'base64'));shots.push(file);}
  await send('Page.enable');await send('Emulation.setDeviceMetricsOverride',{width:1440,height:1100,deviceScaleFactor:1,mobile:false});await send('Page.navigate',{url:await localAPI.browserURL()});
  await until(()=>evaluate("typeof loadExtensionCenter==='function'"));await evaluate("document.querySelector('[data-tab=extensions]').focus()");await send('Input.dispatchKeyEvent',{type:'keyDown',key:'Enter',code:'Enter',text:'\r',windowsVirtualKeyCode:13});await send('Input.dispatchKeyEvent',{type:'keyUp',key:'Enter',code:'Enter',windowsVirtualKeyCode:13});
  await until(()=>evaluate("extensionCenterView!==null && document.getElementById('tab-extensions').classList.contains('active')"));await shot('catalog-disabled');
  await evaluate("document.getElementById('extensionToggle').click()");await until(()=>evaluate('extensionCenterView.enabled && !extensionControlPending'));
  for(let i=0;i<3;i++){const caps=await shared();assert.equal(caps.length,1);assert.equal(caps[0].last_observation,undefined);assert.equal(caps[0].readiness,'unknown');}
  assert.equal((await get('/api/extensions')).extension.last_check.status,'not_checked');
  await evaluate("document.getElementById('extensionTest').click();document.getElementById('extensionTest').click()");await until(()=>evaluate('!extensionTestPending'));
  const first=(await get('/api/extensions')).extension;assert.equal(first.last_check.status,'success');assert.equal(first.last_observation.value,22.5);assert.equal(first.last_observation.value_type,'number');assert.equal(first.last_observation.unit,'degC');assert.equal(first.last_observation.simulated,true);assert.notEqual(first.device.id,first.manifest.id);assert.notEqual(first.route.id,first.device.id);await shot('online-simulated-reading');
  const capsBefore=await shared();for(let i=0;i<5;i++)assert.deepEqual(await shared(),capsBefore);assert.equal((await get('/api/extensions')).extension.last_observation.observed_at,first.last_observation.observed_at);
  await evaluate("switchTab('iot')");await until(()=>evaluate("document.getElementById('resourceWorkspaceExtensions').textContent.includes('SIMULATED')"));await shot('workspace-simulated-capability','resourceWorkspaceExtensions');await evaluate("switchTab('extensions')");
  for(const mode of ['offline','read_error']){
   await evaluate(`document.getElementById('extensionSimulatorMode').value=${JSON.stringify(mode)};document.getElementById('extensionSimulatorMode').dispatchEvent(new Event('change'))`);await until(()=>evaluate(`extensionCenterView.mode===${JSON.stringify(mode)}`));await evaluate("document.getElementById('extensionTest').click()");await until(()=>evaluate('!extensionTestPending'));
   const s=(await get('/api/extensions')).extension;assert.equal(s.last_check.status,mode);assert.equal(s.availability,'unavailable');assert.equal(s.last_observation.observed_at,first.last_observation.observed_at);assert.equal(s.stale,true);if(mode==='read_error')assert.equal(s.connected,'connected');reads.push({case:mode,connection:s.connected,availability:s.availability,prior_value_stale:true});await shot(mode+'-historical-value');
  }
  await evaluate("document.getElementById('extensionSimulatorMode').value='online';document.getElementById('extensionSimulatorMode').dispatchEvent(new Event('change'))");await until(()=>evaluate("extensionCenterView.mode==='online'"));await evaluate("document.getElementById('extensionTest').click()");await until(async()=> (await get('/api/extensions')).extension.busy);
  assert.equal(await evaluate("document.getElementById('extensionToggle').disabled"),false);await evaluate("document.getElementById('extensionToggle').click()");await until(()=>evaluate('!extensionCenterView.enabled && !extensionTestPending && !extensionControlPending'));
  const disabled=(await get('/api/extensions')).extension;assert.equal(disabled.last_observation.observed_at,first.last_observation.observed_at);assert.deepEqual(await shared(),[]);assert.equal((await action('/api/extensions/test',{})).status,403);await shot('disabled-pending-result-discarded');
  await send('Emulation.setDeviceMetricsOverride',{width:760,height:1100,deviceScaleFactor:1,mobile:false});await evaluate("localStorage.setItem('nearmitra_theme','light');applyAppTheme('light')");assert.equal(await evaluate("document.getElementById('extensionCenterRoot').scrollWidth<=document.getElementById('extensionCenterRoot').clientWidth+1"),true);await shot('light-narrow-disabled');
  await evaluate("document.getElementById('extensionToggle').click()");await until(()=>evaluate('extensionCenterView.enabled && !extensionControlPending'));
  await rpc('tools/call',{name:'get_windows_audio_activity',arguments:{}});await rpc('tools/call',{name:'get_windows_replay_result',arguments:{}});
  const evidence={keyboard_navigation:true,bundled_only:true,manifest:first.manifest,installed:true,enabled_not_connection:true,typed_simulated_observation:first.last_observation,identity_separate:{extension:first.manifest.id,device:first.device.id,route:first.route},cases:reads,disable_blocked_read:true,inflight_result_discarded:true,shared_capability:'ResourceWorkspace.extension_capabilities and existing get_windows_resource_workspace MCP',mcp_read_repeats:6,no_repeat_sensor_read:true,existing_mcp_tools:tools,screenshots:shots,enabled_for_restart:true,physical_hardware:'NOT RUN; simulator only'};
  fs.writeFileSync(path.join(out,'ui-evidence.json'),JSON.stringify(evidence,null,2));console.log(JSON.stringify({screenshots:shots.length,typed_value:'SIMULATED 22.5 degC',offline:true,read_error:true,disable_race:true,shared_mcp:true}));
 }finally{if(ws?.readyState===WebSocket.OPEN)ws.close();if(edge)edge.kill();if(mcp){mcp.stdin.end();setTimeout(()=>mcp.kill(),500).unref();}for(const v of pending.values())clearTimeout(v.timer);for(const v of rpcPending.values())clearTimeout(v.timer);}
})().catch(e=>{console.error(e);process.exitCode=1;});
