const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm');
function state(revision=1){return {revision,installed:true,enabled:false,pairing:'unpaired',connected:'unknown',availability:'disabled',last_check:{status:'not_checked',reason:'Pair first'}};}
function env(fetch){const nodes=new Map(),el=id=>{if(!nodes.has(id))nodes.set(id,{textContent:'',disabled:false,value:'',checked:false});return nodes.get(id)};const ctx=vm.createContext({fetch,document:{getElementById:el},Date,setTimeout:()=>1,clearTimeout(){}});vm.runInContext(fs.readFileSync(__dirname+'/extension-center.js','utf8'),ctx);return {ctx,el};}
function reply(s){return {ok:true,headers:{get:()=> 'application/json'},json:async()=>({version:1,extension:s})};}
test('external catalog is passive and pairing requires explicit scoped approval',async()=>{
 const calls=[],{ctx,el}=env(async(url,opt)=>{calls.push([url,opt]);return reply(state());});await vm.runInContext('loadExternalExtension()',ctx);assert.equal(calls[0][0],'/api/extensions/external?catalog=1');assert.equal(calls[0][1].method,undefined);assert.equal(el('externalRead').disabled,true);
 await vm.runInContext('pairExternalExtension()',ctx);assert.equal(calls.length,1);assert.match(el('externalActionStatus').textContent,/explicitly approve/);
});
test('paired saved value shows SIMULATED provenance; failed check retains stale reading',()=>{
 const {ctx,el}=env(()=>{throw Error('render cannot contact network')});const s={...state(),enabled:true,pairing:'paired',connected:'offline',availability:'unavailable',stale:true,verified_identity:'simulator.identity',last_check:{status:'offline',reason:'offline'},last_observation:{value:22.5,unit:'degC',observed_at:new Date().toISOString(),source_id:'simulator.identity.temperature'}};ctx.s=s;vm.runInContext('renderExternalExtension(s)',ctx);assert.match(el('externalObservation').textContent,/SIMULATED 22.5.*STALE.*simulator.identity.temperature/);assert.match(el('externalConnectionStatus').textContent,/offline/);
});
test('Remove access discards late UI read result and clears pairing secrets',async()=>{
 let finish;const {ctx,el}=env(async(url)=>url.endsWith('/read')?new Promise(r=>finish=r):reply({...state(5),last_check:{status:'removed',reason:'Access removed'}}));ctx.s={...state(2),enabled:true,pairing:'paired'};vm.runInContext('renderExternalExtension(s)',ctx);
 const pending=vm.runInContext("externalExtensionAction('read')",ctx);assert.equal(el('externalRemove').disabled,false);await vm.runInContext("externalExtensionAction('remove')",ctx);finish(reply({...state(4),enabled:true,pairing:'paired',last_check:{status:'success',reason:'Old result'}}));await pending;assert.match(el('externalPairingStatus').textContent,/unpaired/);assert.equal(el('externalRead').disabled,true);assert.doesNotMatch(el('externalActionStatus').textContent,/Old result/);
 el('externalPairingCode').value='secret';el('externalApproved').checked=true;await vm.runInContext("externalExtensionAction('pair',{})",ctx);assert.equal(el('externalPairingCode').value,'');assert.equal(el('externalApproved').checked,false);
});
test('local removal remains visible when saving the revoked preference fails',async()=>{
 const removed={...state(4),preference_error:'Could not save preference',last_check:{status:'removed',reason:'Disabled for this session'}};
 const {ctx,el}=env(async()=>({ok:false,headers:{get:()=> 'application/json'},json:async()=>({version:1,extension:removed,error:'Preference failed'})}));ctx.s={...state(1),enabled:true,pairing:'paired'};vm.runInContext('renderExternalExtension(s)',ctx);
 await vm.runInContext("externalExtensionAction('remove')",ctx);assert.match(el('externalPairingStatus').textContent,/unpaired/);assert.equal(el('externalRead').disabled,true);assert.match(el('externalActionStatus').textContent,/Preference failed/);
});
test('saved pairing reload shows the actual route and requires removal before editing it',()=>{
 const {ctx,el}=env(()=>{throw Error('render cannot probe')});ctx.s={...state(),enabled:true,pairing:'paired',host:'192.168.1.6',port:43917,verified_identity:'simulator.saved-key'};vm.runInContext('renderExternalExtension(s)',ctx);
 assert.equal(el('externalHost').value,'192.168.1.6');assert.equal(el('externalPort').value,43917);assert.equal(el('externalFingerprint').value,'saved-key');assert.equal(el('externalHost').disabled,true);assert.equal(el('externalPairingCode').disabled,true);
});
test('job status renders typed source time and stale result without a numeric or simulated claim',()=>{
 const {ctx,el}=env(()=>{throw Error('render must not read adapter')});ctx.s={...state(),enabled:true,pairing:'paired',stale:true,manifest:{id:'nearmitra.lab-job-status',capabilities:[{operation_id:'software.lab-job.status.read'}]},last_observation:{value_type:'job_status',job:{job_id:'job-001',status:'completed',source_timestamp:new Date().toISOString()},source_id:'adapter.public.lab-job-status',observed_at:new Date().toISOString()}};vm.runInContext('renderExternalExtension(s)',ctx);
 assert.match(el('externalObservation').textContent,/SOFTWARE STATUS.*job-001.*completed.*source timestamp.*STALE.*adapter.public/);assert.doesNotMatch(el('externalObservation').textContent,/SIMULATED|undefined|0 status/);assert.equal(el('externalRead').textContent,'Read job status');assert.equal(el('externalOperation').value,'software.lab-job.status.read');
});
