const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm'),fs=require('node:fs'),path=require('node:path');
function env(fetch){const els=new Map(),el=id=>{if(!els.has(id))els.set(id,{value:'',checked:false,textContent:'',disabled:false,hidden:false});return els.get(id);};const ctx=vm.createContext({fetch,document:{getElementById:el}});vm.runInContext(fs.readFileSync(path.join(__dirname,'agent-connections.js'),'utf8'),ctx);return {ctx,el};}
const reply=data=>({ok:true,headers:{get:()=> 'application/json'},json:async()=>data});
test('setup uses selected path, escapes PowerShell metacharacters and does not write client config',()=>{const {ctx}=env(()=>{throw Error('setup must not fetch');});ctx.file="C:\\lab space\\a'$(x)\\NearMitra-MCP.exe";const codex=vm.runInContext('agentSetupText(file,"codex")',ctx);assert.ok(codex.includes("a''$(x)"));assert.ok(codex.includes('codex mcp add'));const generic=JSON.parse(vm.runInContext('agentSetupText(file,"generic")',ctx));assert.equal(generic.mcpServers.nearmitra.command,ctx.file);});
test('local test keeps actual client verification separate',async()=>{const {ctx,el}=env(async()=>reply({local_test_passed:true,checks:[{name:'initialize',status:'passed'},{name:'tools/list',status:'passed'},{name:'get_windows_resource_workspace',status:'passed'}]}));await vm.runInContext('testLocalAgentMCP()',ctx);assert.match(el('agentMCPStatus').textContent,/Local MCP test passed.*actual.*NOT RUN/i);});
test('remote question cannot send without explicit consent',async()=>{let calls=0;const {ctx,el}=env(async()=>{calls++;throw Error('should not send');});vm.runInContext('agentProfile={remote:true,token:"t"};agentPreview={}',ctx);el('agentQuestion').value='Read simulated sensor';await vm.runInContext('askNearMitraAgent()',ctx);assert.equal(calls,0);assert.match(el('agentAskStatus').textContent,/Confirm sending/);});
test('a late context preview cannot restore old enabled simulator data',async()=>{const finishes=[];const {ctx,el}=env(()=>new Promise(r=>finishes.push(r)));const old=vm.runInContext('refreshAgentContext()',ctx),current=vm.runInContext('refreshAgentContext()',ctx);finishes[1](reply({profile:{remote:false},context:{source:'workspace'}}));await current;finishes[0](reply({profile:{remote:false},context:{old_simulated_value:22.5}}));await old;assert.doesNotMatch(el('agentContext').textContent,/22.5/);});

test('fresh-read review and cancel never execute or ask a model',async()=>{
 const calls=[];const {ctx,el}=env(async(url,opts)=>{calls.push([url,JSON.parse(opts.body)]);return reply(url.endsWith('/prepare')?{approval:{approval_id:'one',extension:'Lab <script>',identity:'adapter.a',operation_id:'software.lab-job.status.read',returns:'Job ID and status',expires_at:'2030-01-01T00:00:00Z'}}:{cancelled:true});});
 el('agentJobApprove').focus=()=>{};el('agentJobExtension').value='adapter.a';
 await vm.runInContext('prepareAgentJobRead()',ctx);
 assert.match(el('agentJobApprovalSummary').textContent,/Lab <script>.*\nIdentity: adapter.a/);
 assert.equal(el('agentJobConfirmation').hidden,false);
 await vm.runInContext('cancelAgentJobRead()',ctx);
 await vm.runInContext('executeAgentJobRead()',ctx);
 assert.deepEqual(calls.map(c=>c[0]),['/api/agents/job-read/prepare','/api/agents/job-read/cancel']);
 assert.equal(el('agentJobConfirmation').hidden,true);
});
test('fresh-read approval double click executes once and clears cloud consent',async()=>{
 let resolve,executions=0;const {ctx,el}=env(async(url)=>{assert.equal(url,'/api/agents/job-read/execute');executions++;return new Promise(r=>resolve=r);});
 vm.runInContext('agentJobApproval={approval_id:"once"};agentPreview={old:true};refreshAgentContext=async()=>{};loadAgentJobExtension=async()=>{}',ctx);
 el('agentCloudConsent').checked=true;
 const pending=vm.runInContext('executeAgentJobRead()',ctx);
 await vm.runInContext('executeAgentJobRead()',ctx);
 assert.equal(executions,1);assert.equal(el('agentCloudConsent').checked,false);
 assert.equal(vm.runInContext('agentPreview',ctx),null);
 resolve(reply({fresh:true,answer:'Reported job status: job-a is completed.'}));await pending;
 assert.match(el('agentJobAnswer').textContent,/Reported job status.*completed/);
 await vm.runInContext('executeAgentJobRead()',ctx);assert.equal(executions,1);
});
test('ordinary latest-status question only calls saved model question path',async()=>{
 const calls=[];const {ctx,el}=env(async(url)=>{calls.push(url);return reply({answer:'Saved running',context:{},profile:{provider:'fixture',model:'test'},answered_at:'2030-01-01T00:00:00Z'});});
 vm.runInContext('agentProfile={remote:false,token:"t"};agentPreview={}',ctx);
 el('agentQuestion').value='What is the latest Job Status?';await vm.runInContext('askNearMitraAgent()',ctx);
 assert.deepEqual(calls,['/api/agents/ask']);
});
test('returning to Agent clears revoked result and labels failed old result stale',async()=>{
 let state={enabled:false,pairing:'unpaired',manifest:{capabilities:[]},last_check:{reason:'Access removed'}};
 const {ctx,el}=env(async()=>reply({extension:state}));
 ctx.document.createElement=()=>({});el('agentJobExtension').replaceChildren=()=>{};el('agentJobExtension').appendChild=()=>{};
 el('agentJobAnswer').textContent='Fresh completed';vm.runInContext('agentJobApproval={approval_id:"old"}',ctx);
 await vm.runInContext('loadAgentJobExtension()',ctx);
 assert.match(el('agentJobAnswer').textContent,/No current/);assert.equal(vm.runInContext('agentJobApproval',ctx),null);
 state={enabled:true,pairing:'paired',verified_identity:'adapter.a',manifest:{name:'Lab',capabilities:[{operation_id:'software.lab-job.status.read'}]},last_check:{reason:'Timed out'},stale:true,last_observation:{job:{job_id:'a',status:'completed'},source_id:'adapter.a.job',observed_at:'2030-01-01'}};
 await vm.runInContext('loadAgentJobExtension()',ctx);
 assert.match(el('agentJobAnswer').textContent,/STALE.*completed/);assert.match(el('agentJobStatus').textContent,/Timed out/);
});
