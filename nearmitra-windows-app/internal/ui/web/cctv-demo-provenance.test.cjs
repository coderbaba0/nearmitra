const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/app.js','utf8');
const html=fs.readFileSync(__dirname+'/index.html','utf8');

// Execute the actual shipped browser controller with inert providers and no
// DOMContentLoaded callback. No camera, model, gateway or network can activate.
function fixture(live=false){
 const nodes=new Map(),text=[],downloads=[],blobs=[],requests=[];
 const context=new Proxy({
  fillText(value){text.push(String(value));},
  createLinearGradient(){return {addColorStop(){}};},
  getImageData(){return {data:new Uint8ClampedArray(8*4*4)};}
 },{get(target,key){return key in target?target[key]:()=>{};}});
 const element=id=>{const node={style:{},innerText:'',textContent:'',classList:{add(){},remove(){},toggle(){}},getContext:()=>context};nodes.set(id,node);return node;};
 element('cctvProcessedCanvas');element('cctvVisionStatsText');element('cctvPlaceholder');
 element('cctvLiveGraphCanvas');element('scopeMotionVal');element('scopeObjectsVal');element('scopeSensorVal');
 const video=element('remoteCctvVideo');Object.assign(video,{srcObject:live?{}:null,paused:false,readyState:live?2:0,videoWidth:8,videoHeight:4});
 const container=element('cctvJsonEventLog');let markup='';
 Object.defineProperties(container,{
  innerHTML:{get(){return markup;},set(value){markup=value;}},
  children:{get(){return Array.from(markup.matchAll(/<div style="border-bottom:/g));}},
  lastElementChild:{get(){return {};}}
 });
 container.removeChild=()=>{markup=markup.slice(0,markup.lastIndexOf('<div style="border-bottom:'));};
 class InertProvider{constructor(options){this.o=options;}}
 const ctx=vm.createContext({console,performance:{now:()=>0},Date,Uint8ClampedArray,Uint8Array,
  NearMitraCall:InertProvider,NearMitraAudioCapture:InertProvider,
  localStorage:{getItem:()=>null,setItem(){}},window:{addEventListener(){}},
  document:{addEventListener(){},getElementById:id=>nodes.get(id)||null,querySelectorAll:()=>[],
   createElement:()=>({style:{},click(){downloads.push(this.download);}}),body:{appendChild(){},removeChild(){}}},
  navigator:{mediaDevices:{getUserMedia(){throw Error('test must not activate media');}}},
  requestAnimationFrame:()=>1,cancelAnimationFrame(){},setTimeout:()=>1,clearTimeout(){},setInterval:()=>1,clearInterval(){},
  URL:{createObjectURL(blob){blobs.push(blob);return 'blob:fixture';},revokeObjectURL(){}},Blob,
  fetch(...args){requests.push(args);throw Error('test must not contact any provider');}
 });
 vm.runInContext(source,ctx,{filename:'app.js'});
 vm.runInContext("cctvStreamRole='remote';showToast=value=>{window.lastToast=value;};",ctx);
 return {ctx,nodes,text,downloads,blobs,requests,container,run:code=>vm.runInContext(code,ctx)};
}

test('actual live and standby canvas paths label generated analytics separately from video',()=>{
 for(const live of [false,true]){
  const f=fixture(live);f.run('renderCctvVisionLoop(2000)');
  assert.match(f.text.join('\n'),/SIMULATED/);
  assert.match(f.nodes.get('cctvVisionStatsText').innerText,/SIMULATED.*not measurements/i);
  assert.match(f.text.join('\n'),live?/Live video preview/:/standby.*no live video/i);
  assert.equal(f.requests.length,0);
 }
});

test('every generated event and exported file explicitly declare simulation and unchecked readiness',async()=>{
 const f=fixture(true);
 for(const filter of ['Normal Feed','Multi-Class Object Detection','Theft Detection Zone','Person ID & Gender','Walk-in Trajectory','AI Crop Disease / Leaf Scan','Thermal False-Color HUD']){
  f.ctx.filter=filter;f.run('activeCvFilter=filter;emitVisionJsonTelemetry(true)');
  const payload=JSON.parse(f.run('JSON.stringify(appState.cctvVisionJsonLog[0])'));
  assert.equal(payload.simulated,true);
  assert.match(payload.provenance,/SIMULATED.*not measurements/i);
  assert.match(payload.source_device,/SIMULATED/);
  assert.equal(payload.vector_db_ready,false);
  assert.equal(typeof payload.filter_mode,'string');assert.equal(typeof payload.resolution,'string');assert.equal(typeof payload.fps,'number');
 }
 f.run('downloadVisionJsonLog()');
 assert.match(f.downloads[0],/simulated.*demo/i);
 assert.match(f.ctx.window.lastToast,/SIMULATED.*demo/i);
 const exported=JSON.parse(await f.blobs[0].text());
 assert.equal(exported.length,7);assert.ok(exported.every(row=>row.simulated===true&&row.vector_db_ready===false));
 assert.equal(f.requests.length,0);
});

test('console escapes hostile peer names and timestamp text before applying fixed highlighting',()=>{
 const f=fixture(true),hostile='<img src=x onerror=fixture> & "peer"';
 f.ctx.hostile=hostile;f.run("appState.activePeer={name:hostile,ip:'192.0.2.1'};emitVisionJsonTelemetry(true)");
 assert.ok(f.container.innerHTML.includes('&lt;img'));
 assert.ok(!f.container.innerHTML.includes('<img'));
 assert.match(f.container.innerHTML,/&amp;/);
 assert.ok(f.container.innerHTML.includes('<span style='),'fixed syntax highlighting remains');
 f.ctx.payload={timestamp:'01234567890<img>xxx',source_device:hostile,simulated:true};
 f.run('renderVisionJsonConsole(payload)');
 assert.ok(!f.container.innerHTML.includes('<img'));
 assert.equal(f.requests.length,0);
});

test('demo event and rendered-console retention remain bounded at the existing limits',()=>{
 const f=fixture();for(let i=0;i<140;i++)f.run('emitVisionJsonTelemetry(true)');
 assert.equal(f.run('appState.cctvVisionJsonLog.length'),100);
 assert.equal(f.container.children.length,25);
 assert.equal(f.requests.length,0);
});

test('existing graph and static analytics headings disclose simulation without adding controls',()=>{
 const f=fixture(true);f.run('cctvGraphHudVisible=true;renderCctvLiveGraph(2000)');
 assert.match(f.nodes.get('scopeObjectsVal').innerText,/SIMULATED/);
 assert.match(f.nodes.get('scopeMotionVal').innerText,/SIMULATED/);
 assert.match(f.nodes.get('scopeSensorVal').innerText,/SIMULATED/);
 assert.match(html,/SIMULATED demo analytics/);
 assert.match(html,/SIMULATED demo annotation JSON/);
 assert.match(html,/SIMULATED demo scope/);
 assert.equal(f.requests.length,0);
});

test('actual render loop sends the original decoded video to the pilot before display processing',()=>{
 const f=fixture(true),video=f.nodes.get('remoteCctvVideo'),events=[];
 const canvas=f.nodes.get('cctvProcessedCanvas'),context=canvas.getContext('2d');
 f.ctx.boxPilot={observe(input,time){
  assert.equal(input,video,'pilot receives the decoded video, never the processed canvas');
  assert.equal(time,2000,'pilot receives the render timestamp');
  events.push('pilot');
 }};
 context.drawImage=input=>{assert.equal(input,video);events.push('draw decoded video');};
 const readPixels=context.getImageData;
 context.getImageData=()=>{events.push('read display pixels');return readPixels();};
 context.putImageData=()=>events.push('write display filter');
 f.run("activeCvFilter='Night Vision IR Boost';renderCctvVisionLoop(2000)");
 assert.deepEqual(events,['pilot','draw decoded video','read display pixels','write display filter']);
 assert.equal(f.requests.length,0);
});

test('dormant AI helper prompts declare generated context without calling a provider',()=>{
 const f=fixture();
 for(const name of ['runCctvAiAudit','runCctvAiCustomQuery']){
  const body=f.run(name+'.toString()');
  assert.match(body,/SIMULATED/);assert.match(body,/not measurements, verified detections or facts/);
  assert.doesNotMatch(body,/using this live CCTV telemetry context|Analyze this real-time CCTV video telemetry/);
 }
 assert.equal(f.requests.length,0);
});
