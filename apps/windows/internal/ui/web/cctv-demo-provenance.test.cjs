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
 const element=id=>{const node={style:{},innerHTML:'',innerText:'',textContent:'',classList:{add(){},remove(){},toggle(){}},getContext:()=>context,
  insertAdjacentHTML(position,value){assert.equal(position,'beforeend');this.innerHTML+=value;}};nodes.set(id,node);return node;};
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
 return {ctx,nodes,text,downloads,blobs,requests,container,element,run:code=>vm.runInContext(code,ctx)};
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

// These tests exercise the actual async controller functions, not copies of
// their rendering logic. fetch is an in-memory stub and no UI startup runs.
const hostile='<img src=x onerror="fixture()"> & "untrusted"';
function escapeExpected(value){return value.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');}
function aiFixture(reply,{exception,withMarked=true}={}){
 const f=fixture();
 f.element('cctvAiResponseBox');f.element('btnRunAiAudit');f.element('cctvAiCustomPrompt');
 f.element('aiReasoningChatStream');f.element('aiWelcomeBox');f.element('aiReasoningTypingBar');f.element('aiReasoningTypingLabel');
 f.ctx.provider=hostile;f.ctx.model=hostile;
 f.run('appState.ai.provider=provider;appState.ai.model=model');
 f.ctx.fetch=async(...args)=>{f.requests.push(args);if(exception)throw Error(exception);return {json:async()=>reply};};
 f.markedCalls=0;
 if(withMarked)f.ctx.marked={parse(value){f.markedCalls++;return '<marquee onmouseover="fixture()">'+value+'</marquee>';}};
 return f;
}
function assertPlainMarkup(markup,value=hostile){
 assert.ok(markup.includes(escapeExpected(value)),'untrusted text is visible as escaped text');
 assert.ok(!markup.includes(value),'untrusted text is never inserted as HTML');
 assert.doesNotMatch(markup,/<(?:img|script|marquee)\b/i);
}
function assertOneQuery(f){
 assert.equal(f.requests.length,1,'one explicit invocation makes one model request');
 assert.equal(f.requests[0][0],'/api/ai/query');
 assert.equal(f.requests[0][1].method,'POST');
 assert.equal(f.requests[0][1].headers['Content-Type'],'application/json');
 return JSON.parse(f.requests[0][1].body).prompt;
}

test('audit helper escapes provider progress and model/latency labels while using safe markdown',async()=>{
 const f=aiFixture({response:'**Report**\n`'+hostile+'`\n'+hostile,model:hostile,latency_ms:hostile});
 const pending=f.run('runCctvAiAudit()');
 assertPlainMarkup(f.nodes.get('cctvAiResponseBox').innerHTML,hostile.toUpperCase());
 assert.match(f.nodes.get('cctvAiResponseBox').innerHTML,/SIMULATED/);
 await pending;
 const markup=f.nodes.get('cctvAiResponseBox').innerHTML;
 assertPlainMarkup(markup);
 assert.ok(markup.includes(escapeExpected(hostile)+'ms'),'latency text cannot introduce markup');
 assert.match(markup,/<strong>Report<\/strong><br>/);
 assert.ok(markup.includes('<code class="inline-code">'+escapeExpected(hostile)+'</code>'));
 assert.match(markup,/SIMULATED Demo Briefing/);
 assert.equal(f.markedCalls,0,'global raw-HTML markdown parser must not run');
 const prompt=assertOneQuery(f);
 assert.match(prompt,/SIMULATED demo annotations only/);
 assert.match(prompt,/not measurements, verified detections or facts/);
});

test('audit helper escapes notices and thrown errors with no external markdown parser',async()=>{
 for(const options of [{reply:{error:hostile},label:'AI Notice'},{exception:hostile,label:'AI Error'}]){
  const f=aiFixture(options.reply||{}, {...options,withMarked:false});
  await f.run('runCctvAiAudit("footfall")');
  assertPlainMarkup(f.nodes.get('cctvAiResponseBox').innerHTML);
  assert.ok(f.nodes.get('cctvAiResponseBox').innerHTML.includes(options.label));
  assert.match(assertOneQuery(f),/SIMULATED.*visitor-footfall/);
 }
});

test('custom helper keeps question and response inert, preserves formatting and simulation disclosure',async()=>{
 const f=aiFixture({response:'**Answer**\n`'+hostile+'`\n'+hostile});
 const input=f.nodes.get('cctvAiCustomPrompt');input.value='  '+hostile+'  ';
 const pending=f.run('runCctvAiCustomQuery()');
 assertPlainMarkup(f.nodes.get('cctvAiResponseBox').innerHTML,hostile.toUpperCase());
 await pending;
 const markup=f.nodes.get('cctvAiResponseBox').innerHTML;
 assertPlainMarkup(markup);
 assert.match(markup,/<strong>Answer<\/strong><br>/);
 assert.ok(markup.includes('<code class="inline-code">'+escapeExpected(hostile)+'</code>'));
 assert.equal(f.markedCalls,0);
 assert.equal(input.value,'','successful custom prompt still clears the input');
 const prompt=assertOneQuery(f);
 assert.match(prompt,/SIMULATED example only/);
 assert.match(prompt,/not measurements, verified detections or facts/);
 assert.ok(prompt.includes('User Question: "'+hostile+'"'),'provider receives the original question as data');
});

test('custom helper handles provider errors and exceptions without rendering their HTML',async()=>{
 for(const options of [{reply:{error:'**Notice**\n'+hostile}},{exception:hostile}]){
  const f=aiFixture(options.reply||{}, {...options,withMarked:false});
  f.nodes.get('cctvAiCustomPrompt').value='What does this simulated example show?';
  await f.run('runCctvAiCustomQuery()');
  const markup=f.nodes.get('cctvAiResponseBox').innerHTML;
  assertPlainMarkup(markup);
  if(!options.exception)assert.match(markup,/<strong>Notice<\/strong><br>/);
  else assert.match(markup,/AI Error/);
  assertOneQuery(f);
 }
 const empty=aiFixture({response:'unused'});empty.nodes.get('cctvAiCustomPrompt').value='  ';
 await empty.run('runCctvAiCustomQuery()');
 assert.equal(empty.requests.length,0,'empty question still does not submit a request');
 assert.match(empty.ctx.window.lastToast,/enter a question/i);
});

test('active reasoning escapes configured provider/model headers and preserves response formatting',async()=>{
 const f=aiFixture({response:'**Answer**\n`'+hostile+'`\n'+hostile});
 f.ctx.prompt=hostile;
 await f.run('sendReasoningQuery(prompt)');
 const markup=f.nodes.get('aiReasoningChatStream').innerHTML;
 assertPlainMarkup(markup);
 assert.ok(markup.includes(escapeExpected(hostile.toUpperCase())),'configured provider label is escaped');
 assert.ok(markup.includes('('+escapeExpected(hostile)+')'),'configured model label is escaped');
 assert.match(markup,/<strong>Answer<\/strong><br>/);
 assert.ok(markup.includes('<code class="inline-code">'+escapeExpected(hostile)+'</code>'));
 assert.equal(f.markedCalls,0);
 assert.equal(assertOneQuery(f),hostile,'reasoning request still submits the unchanged prompt');
 assert.equal(f.nodes.get('aiReasoningTypingBar').style.display,'none');
 assert.equal(f.nodes.get('aiReasoningTypingLabel').innerText,hostile.toUpperCase()+' ('+hostile+') is reasoning...');
});

test('dormant diagnostic console escapes its configured provider before the request completes',async()=>{
 const f=aiFixture({response:'**Answer**\n'+hostile});
 const consoleBody=f.element('aiConsoleBody');
 const pending=f.run('executeAIQuery("fixture diagnostic question")');
 assertPlainMarkup(consoleBody.innerHTML,hostile.toUpperCase());
 await pending;
 assertPlainMarkup(consoleBody.innerHTML);
 assert.match(consoleBody.innerHTML,/<strong>Answer<\/strong><br>/);
 assert.equal(assertOneQuery(f),'fixture diagnostic question');
 assert.equal(f.markedCalls,0);
});
