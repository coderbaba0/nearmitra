const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/extension-center.js','utf8');
const epoch=Date.parse('2026-12-06T12:00:00.000Z');
function fixture(){
 const f={now:epoch,timers:new Map(),all:new Map(),next:0,network:0,nodes:new Map()};
 f.el=id=>{if(!f.nodes.has(id))f.nodes.set(id,{textContent:'',disabled:false,value:'',checked:false});return f.nodes.get(id);};
 class ClockDate extends Date {static now(){return f.now;}}
 f.ctx=vm.createContext({Date:ClockDate,fetch(){f.network++;throw Error('Rendering and expiry must not fetch');},document:{getElementById:f.el},
  setTimeout(fn,delay){assert.ok(Number.isFinite(delay)&&delay>0&&delay<=60000,'timer must be bounded by the existing sixty-second lifetime');const id=++f.next,item={fn,delay,due:f.now+delay};f.timers.set(id,item);f.all.set(id,item);return id;},
  clearTimeout(id){f.timers.delete(id);}});
 vm.runInContext(source,f.ctx);
 f.render=(kind,state)=>{f.ctx.input=state;vm.runInContext(kind==='bundled'?'renderExtensionCenter(input)':'renderExternalExtension(input)',f.ctx);};
 f.text=kind=>f.el(kind==='bundled'?'extensionObservation':'externalObservation').textContent;
 f.advance=at=>{f.now=at;for(const [id,item]of [...f.timers])if(item.due<=at){f.timers.delete(id);item.fn();}};
 f.fireOld=id=>f.all.get(id).fn();
 return f;
}
function state(kind='external',offset=0,revision=1){
 const bundled=kind==='bundled';
 return {revision,installed:true,enabled:true,busy:false,stale:false,pairing:'paired',verified_identity:'simulator.fixture',connected:'connected',availability:'available',mode:'online',
  manifest:{schema_version:1,id:bundled?'nearmitra.sample-device-simulator':'nearmitra.external-device-simulator',name:'Simulator fixture',version:'1.0.0',category:'simulator',supported_hosts:['windows'],capabilities:[{operation_id:'simulator.temperature.read',name:'Temperature',access:'read',value_type:'number',unit:'degC',simulated:true}],requested_permissions:['sensor.read']},
  device:{id:'simulator.fixture',name:'Fixture'},route:{kind:'in_process',id:'fixture'},last_check:{status:'success',reason:'Read accepted',completed_at:new Date(epoch).toISOString()},
  last_observation_received_at:new Date(epoch).toISOString(),last_observation:{value:22.5,unit:'degC',value_type:'number',simulated:true,source_id:'simulator.fixture.temperature',observed_at:new Date(epoch+offset).toISOString()}};
}

for(const kind of ['bundled','external']){
 for(const offset of [-55000,4000])test(kind+' receipt lifetime ignores remote source offset '+offset,()=>{
  const f=fixture(),s=state(kind,offset);f.render(kind,s);
  assert.doesNotMatch(f.text(kind),/STALE/);assert.match(f.text(kind),/Adapter observed.*Windows received/);assert.match(f.text(kind),/does not establish measurement recency or independent execution/);
  assert.equal(f.timers.size,1);assert.equal([...f.timers.values()][0].due,epoch+60000);
  f.advance(epoch+59999);f.render(kind,s);assert.doesNotMatch(f.text(kind),/STALE/);assert.equal(f.timers.size,1);assert.equal([...f.timers.values()][0].delay,1);
  f.advance(epoch+60000);assert.match(f.text(kind),/STALE/);assert.equal(f.timers.size,0);assert.equal(f.network,0);
  const connection=f.el(kind==='bundled'?'extensionConnection':'externalConnectionStatus').textContent;assert.match(connection,/stale observation/);if(kind==='bundled')assert.match(connection,/unknown \(stale observation\)/);
 });
 test(kind+' missing, invalid or future Windows receipt makes saved observation stale',()=>{
  for(const receipt of [undefined,null,'','not-a-time','0001-01-01T00:00:00Z',42,new Date(epoch+1).toISOString()]){
   const f=fixture(),s=state(kind);s.last_observation_received_at=receipt;f.render(kind,s);
   assert.match(f.text(kind),/STALE/);assert.match(f.text(kind),/Windows received unknown/);assert.equal(f.timers.size,0);assert.equal(f.network,0);
  }
 });
 test(kind+' metadata checks and re-renders never restart receipt lifetime',()=>{
  const f=fixture(),s=state(kind,-55000);f.render(kind,s);
  f.advance(epoch+20000);const metadata={...s,revision:2,last_check:{status:'success',reason:'Identity and manifest checked; no read',completed_at:new Date(f.now).toISOString()}};
  f.render(kind,metadata);assert.equal([...f.timers.values()][0].due,epoch+60000);
  f.advance(epoch+45000);f.render(kind,metadata);assert.equal([...f.timers.values()][0].delay,15000);assert.equal(f.timers.size,1);
  f.advance(epoch+60000);assert.match(f.text(kind),/STALE/);assert.equal(f.timers.size,0);assert.equal(f.network,0);
 });
 test(kind+' server stale and disabled state override a recent receipt',()=>{
  for(const overrides of [{stale:true},{enabled:false},...(kind==='external'?[{pairing:'identity_mismatch'},{pairing:'unpaired'}]:[])]){
   const f=fixture(),s={...state(kind),...overrides};f.render(kind,s);assert.match(f.text(kind),/STALE/);assert.equal(f.timers.size,0);
  }
  const f=fixture(),s=state(kind);delete s.last_observation;f.render(kind,s);assert.match(f.text(kind),/No .*observ/);assert.equal(f.timers.size,0);
  if(kind==='bundled'){const failed=fixture();failed.render(kind,{...state(kind),stale:true,availability:'unavailable'});assert.match(failed.el('extensionConnection').textContent,/Sensor availability: unavailable/);}
 });
 test(kind+' old timer and lower revision cannot replace a newer observation',()=>{
  const f=fixture(),first=state(kind,0,1);f.render(kind,first);const old=[...f.timers.keys()][0];
  f.advance(epoch+10000);const newer={...state(kind,0,2),last_observation_received_at:new Date(f.now).toISOString(),last_observation:{...first.last_observation,value:30}};
  f.render(kind,newer);const current=[...f.timers.keys()][0];assert.equal(f.timers.size,1);
  f.render(kind,first);f.fireOld(old);assert.equal(f.timers.size,1);assert.equal([...f.timers.keys()][0],current);assert.match(f.text(kind),/30/);assert.doesNotMatch(f.text(kind),/22.5/);
  f.advance(epoch+60000);assert.doesNotMatch(f.text(kind),/STALE/);
  f.advance(epoch+70000);assert.match(f.text(kind),/STALE/);assert.equal(f.timers.size,0);assert.equal(f.network,0);
 });
}

test('bundled and external views retain one independent timer each without network calls',()=>{
 const f=fixture(),bundled=state('bundled'),external=state();f.render('bundled',bundled);f.render('external',external);assert.equal(f.timers.size,2);
 for(let i=0;i<10;i++){f.now+=100;f.render('bundled',bundled);f.render('external',external);assert.equal(f.timers.size,2);}
 f.advance(epoch+60000);assert.equal(f.timers.size,0);assert.match(f.text('bundled'),/STALE/);assert.match(f.text('external'),/STALE/);assert.equal(f.network,0);
});

test('external generation change makes an old expiry callback inert',()=>{
 const f=fixture(),s=state();f.render('external',s);const old=[...f.timers.keys()][0],previous=f.text('external');
 vm.runInContext('externalExtensionGeneration++',f.ctx);f.now=epoch+60000;f.fireOld(old);assert.equal(f.text('external'),previous);assert.equal(f.network,0);
 const removed={...s,revision:2,enabled:false,pairing:'unpaired',stale:true};f.render('external',removed);assert.equal(f.timers.size,0);assert.match(f.text('external'),/STALE/);
});

test('reported job timestamps remain displayed declarations when receipt expires',()=>{
 const f=fixture(),s=state();s.manifest.id='nearmitra.lab-job-status';s.last_observation={value_type:'job_status',observed_at:new Date(epoch-55000).toISOString(),source_id:'adapter.fixture.lab-job-status',job:{job_id:'job-001',status:'completed',source_timestamp:'2000-01-01T00:00:00Z'}};
 f.render('external',s);assert.match(f.text('external'),/SOFTWARE STATUS.*job-001.*completed.*source timestamp.*operator status file.*Windows received/);assert.doesNotMatch(f.text('external'),/SIMULATED|undefined|0 status/);
 f.advance(epoch+60000);assert.match(f.text('external'),/STALE/);assert.match(f.text('external'),/does not establish measurement recency or independent execution/);assert.equal(s.last_observation.job.source_timestamp,'2000-01-01T00:00:00Z');assert.equal(f.network,0);
});
