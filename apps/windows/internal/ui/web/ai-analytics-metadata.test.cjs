const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/app.js','utf8');

// Exercise the actual analytics controller with one mocked metadata GET. No
// DOMContentLoaded callback, OS command, model request or media provider runs.
function fixture(data){
 const nodes=new Map(),requests=[],headers=[],peerRenders=[],htmlWrites=[];
 for(const id of ['aiGpuLabel','aiCpuLabel','aiRamLabel','aiSpeedLabel','aiOllamaModels','aiPromptsLabel','chkShareAI']){
  const node={innerText:'previous observation',textContent:'',style:{},checked:false};
  Object.defineProperty(node,'innerHTML',{set(value){htmlWrites.push({id,value});throw Error('metadata must render as text');}});
  nodes.set(id,node);
 }
 class InertProvider{}
 const ctx=vm.createContext({
  console,NearMitraCall:InertProvider,NearMitraAudioCapture:InertProvider,
  localStorage:{getItem:()=>null,setItem(){}},window:{addEventListener(){}},
  document:{addEventListener(){},getElementById:id=>nodes.get(id)||null,querySelectorAll:()=>[]},
  navigator:{hardwareConcurrency:32,mediaDevices:{getUserMedia(){throw Error('test must not activate media');}}},
  performance:{now:()=>0},setTimeout:()=>0,clearTimeout(){},setInterval:()=>0,clearInterval(){},
  captureHeader:()=>headers.push(true),capturePeers:value=>peerRenders.push(JSON.parse(JSON.stringify(value))),
  fetch:async(url,options)=>{
   requests.push({url,options});
   assert.equal(url,'/api/ai/analytics');assert.equal(options,undefined);
   return {ok:true,json:async()=>data};
  }
 });
 vm.runInContext(source,ctx,{filename:'app.js'});
 vm.runInContext('updateAIChatHeader=captureHeader;renderAIPeersTable=capturePeers;',ctx);
 return {ctx,nodes,requests,headers,peerRenders,htmlWrites,load:()=>vm.runInContext('loadAIAnalytics()',ctx)};
}

function assertOneMetadataGet(f){
 assert.deepEqual(f.requests,[{url:'/api/ai/analytics',options:undefined}]);
 assert.deepEqual(f.htmlWrites,[]);
}

test('missing metadata remains unknown instead of fabricated GPU, CPU, RAM or installation state',async()=>{
 const f=fixture({});await f.load();
 assert.equal(f.nodes.get('aiGpuLabel').innerText,'GPU metadata unavailable');
 assert.equal(f.nodes.get('aiCpuLabel').innerText,'CPU model metadata unavailable');
 assert.equal(f.nodes.get('aiRamLabel').innerText,'Memory metadata unavailable');
 assert.equal(f.nodes.get('aiRamLabel').style.color,'var(--text-muted)');
 assert.equal(f.nodes.get('aiSpeedLabel').innerText,'Ollama model metadata unavailable; readiness unknown');
 assert.equal(f.nodes.get('aiSpeedLabel').style.color,'var(--text-muted)');
 assert.equal(f.nodes.get('aiOllamaModels').innerText,'No model metadata available; loaded state unknown');
 assert.equal(f.nodes.get('aiPromptsLabel').innerText,'0 Requests');
 assert.equal(f.headers.length,1);assert.deepEqual(f.peerRenders,[[]]);
 assertOneMetadataGet(f);
});

test('listed model metadata uses the server observation without implying inference or GPU execution',async()=>{
 const speed='Ollama model metadata listed; inference readiness and loaded state unknown';
 const peers=[{id:'fixture-peer',name:'Fixture peer',ip:'192.0.2.30',allowed:false}];
 const f=fixture({gpu:'Reported graphics adapter',cpu:'Reported processor',ram:'16.0 GB Total',ram_total_gb:16,ram_used_pct:90,
  speed,ollama_installed:true,ollama_models:['fixture-model:latest','other-model:small'],prompts_served:7,share_enabled:true,peers});
 await f.load();
 assert.equal(f.nodes.get('aiGpuLabel').innerText,'Reported graphics adapter');
 assert.equal(f.nodes.get('aiCpuLabel').innerText,'Reported processor');
 assert.equal(f.nodes.get('aiRamLabel').innerText,'16.0 GB Total');
 assert.equal(f.nodes.get('aiRamLabel').style.color,'#EF4444');
 assert.equal(f.nodes.get('aiSpeedLabel').innerText,speed);
 assert.equal(f.nodes.get('aiSpeedLabel').style.color,'var(--text-muted)');
 assert.equal(f.nodes.get('aiOllamaModels').innerText,'fixture-model:latest, other-model:small');
 assert.equal(f.nodes.get('aiPromptsLabel').innerText,'7 Requests');
 assert.equal(f.nodes.get('chkShareAI').checked,true);
 assert.equal(vm.runInContext('appState.ai.shareAI',f.ctx),true);
 assert.deepEqual(f.peerRenders,[peers]);assert.equal(f.headers.length,1);
 assertOneMetadataGet(f);
});

test('empty or failed model enumeration does not reinterpret the executable flag as installed or loaded',async()=>{
 for(const ollamaInstalled of [true,false]){
  const speed='Model metadata check did not establish an answer; readiness unknown';
  const f=fixture({gpu:'',cpu:'',ram:'',ram_total_gb:0,ram_used_pct:0,speed,ollama_installed:ollamaInstalled,ollama_models:[]});
  await f.load();
  assert.equal(f.nodes.get('aiSpeedLabel').innerText,speed);
  assert.equal(f.nodes.get('aiSpeedLabel').style.color,'var(--text-muted)');
  assert.equal(f.nodes.get('aiOllamaModels').innerText,'No model metadata available; loaded state unknown');
  assert.equal(f.nodes.get('aiRamLabel').innerText,'Memory metadata unavailable');
  assert.equal(f.nodes.get('aiRamLabel').style.color,'var(--text-muted)');
  assert.doesNotMatch(f.nodes.get('aiSpeedLabel').innerText,/not installed|installed.*No models|✓/i);
  assertOneMetadataGet(f);
 }
});

test('provider and model metadata are displayed only as text while retaining one explicit refresh',async()=>{
 const poison='<img src=x onerror=unwantedEffect()> "reported" & metadata';
 const speed='Metadata reported; loaded state, inference and acceleration remain unknown';
 const f=fixture({gpu:poison,cpu:poison,ram:'Memory metadata unavailable',ram_total_gb:0,speed,
  ollama_installed:true,ollama_models:[poison],share_enabled:false,prompts_served:0,peers:[]});
 await f.load();
 assert.equal(f.nodes.get('aiGpuLabel').innerText,poison);
 assert.equal(f.nodes.get('aiCpuLabel').innerText,poison);
 assert.equal(f.nodes.get('aiOllamaModels').innerText,poison);
 assert.equal(f.nodes.get('aiSpeedLabel').innerText,speed);
 assert.equal(vm.runInContext('window.unwantedEffect',f.ctx),undefined);
 assert.equal(f.nodes.get('chkShareAI').checked,false);
 assertOneMetadataGet(f);
});
