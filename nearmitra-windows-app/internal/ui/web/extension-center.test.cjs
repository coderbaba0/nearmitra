const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
function state(enabled=false,revision=1){return {manifest:{schema_version:1,id:'nearmitra.sample-device-simulator',name:'Sample Device Simulator',version:'1.0.0',category:'simulator',supported_hosts:['windows'],capabilities:[{name:'Read simulated temperature',access:'read',value_type:'number',unit:'degC',simulated:true}],requested_permissions:['sensor.read']},installed:true,enabled,revision,connected:'unknown',availability:enabled?'unknown':'disabled',device:{id:'simulator.device-001',name:'Generated sample device'},route:{kind:'in_process',id:'builtin:sample-device'},mode:'online',busy:false,last_check:{status:'not_checked',reason:'No test requested'}};}
function env(fetch){const elements=new Map();const el=id=>{if(!elements.has(id))elements.set(id,{textContent:'',disabled:false,value:''});return elements.get(id);};const ctx=vm.createContext({fetch,document:{getElementById:el}});vm.runInContext(fs.readFileSync(path.join(__dirname,'extension-center.js'),'utf8'),ctx);return {ctx,el};}
const reply=s=>({ok:true,headers:{get:()=> 'application/json'},json:async()=>({version:1,extension:s})});
test('catalog loads without a sensor read and disabled test cannot issue a request',async()=>{
 const calls=[];const {ctx,el}=env(async(url,opts)=>{calls.push([url,opts]);return reply(state());});await vm.runInContext('loadExtensionCenter();',ctx);await vm.runInContext('testExtensionConnection()',ctx);
 assert.deepEqual(calls.map(c=>c[0]),['/api/extensions','/api/extensions/external?catalog=1','/api/extensions/nearby']);assert.equal(el('extensionTest').disabled,true);assert.equal(el('extensionToggle').textContent,'Enable');assert.match(el('extensionCapability').textContent,/SIMULATED/);
});
test('enable changes preference only; explicit test displays typed simulated provenance',async()=>{
 const calls=[];const {ctx,el}=env(async(url,opts)=>{calls.push({url,body:opts?.body});const s=state(true,calls.length+1);if(url.endsWith('/test')){s.connected='connected';s.availability='available';s.last_check={status:'success',reason:'Simulated success',completed_at:new Date().toISOString()};s.last_observation={value:22.5,unit:'degC',value_type:'number',source_id:'sensor-1',observed_at:new Date().toISOString(),simulated:true};}return reply(s);});
 ctx.initial=state();vm.runInContext('renderExtensionCenter(initial)',ctx);await vm.runInContext('toggleBundledExtension()',ctx);assert.equal(calls.length,1);assert.equal(calls[0].url,'/api/extensions/enabled');assert.match(el('extensionObservation').textContent,/No simulated value/);
 await vm.runInContext('testExtensionConnection()',ctx);assert.match(el('extensionObservation').textContent,/SIMULATED.*22.5.*sensor-1/);assert.equal(calls.length,2);
});
test('disable stays operable during pending check; a late successful response cannot replace disabled state',async()=>{
 let finish;const {ctx,el}=env(async url=>url.endsWith('/test')?new Promise(r=>{finish=r;}):reply(state(false,5)));
 ctx.initial=state(true,2);vm.runInContext('renderExtensionCenter(initial)',ctx);const pending=vm.runInContext('testExtensionConnection()',ctx);assert.equal(el('extensionTest').disabled,true);assert.equal(el('extensionToggle').disabled,false);
 await vm.runInContext('toggleBundledExtension()',ctx);const old=state(true,4);old.last_check={status:'success',reason:'old successful check'};finish(reply(old));await pending;
 assert.equal(el('extensionToggle').textContent,'Enable');assert.equal(el('extensionTest').disabled,true);assert.doesNotMatch(el('extensionActionStatus').textContent,/successful/);
});
test('failed case shows stale historical value and preserves connection/readiness separation as text',()=>{
 const {ctx,el}=env(()=>{throw Error('render must not read');});const s=state(true,3);s.connected='connected';s.availability='unavailable';s.stale=true;s.last_check={status:'read_error',reason:'simulated sensor read failed'};s.last_observation={value:22.5,unit:'degC',value_type:'number',source_id:'sensor-1',observed_at:new Date().toISOString(),simulated:true};ctx.s=s;vm.runInContext('renderExtensionCenter(s)',ctx);assert.match(el('extensionObservation').textContent,/SIMULATED.*STALE/);assert.match(el('extensionConnection').textContent,/connected.*unavailable/);
});
