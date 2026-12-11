'use strict';
const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm');

function environment() {
  let clock=Date.parse('2026-12-11T10:00:00Z'), sequence=0, fetches=0;
  const pending=new Map(), nodes=new Map();
  const element=()=>({textContent:'',value:'',checked:false,disabled:false,children:[],
    set innerHTML(_) { throw Error('HTML is forbidden for imported metadata'); },
    replaceChildren(...children){this.children=children;},appendChild(child){this.children.push(child);},setAttribute(){}});
  const el=id=>{if(!nodes.has(id))nodes.set(id,element());return nodes.get(id);};
  class ClockDate extends Date { constructor(...args){super(...(args.length?args:[clock]));} static now(){return clock;} }
  const ctx=vm.createContext({Date:ClockDate,document:{getElementById:el,createElement:element},
    fetch(){fetches++;throw Error('Rendering saved observations cannot make requests');},
    setTimeout(fn,delay){const id=++sequence;pending.set(id,{fn,delay});return id;},clearTimeout(id){pending.delete(id);}});
  for(const file of ['extension-center.js','resource-workspace.js'])vm.runInContext(fs.readFileSync(__dirname+'/'+file,'utf8'),ctx);
  return {ctx,el,pending,now:()=>clock,advance(ms){clock+=ms;},fetches:()=>fetches};
}

function state(now,age=45000){
  return {revision:1,installed:true,enabled:true,pairing:'paired',availability:'available',connected:'connected',
    verified_identity:'adapter.synthetic-key',manifest:{id:'nearmitra.cached-composite.saved-temperature',name:'Saved conversion',capabilities:[{operation_id:'composite.cached.saved-temperature.digest.read',name:'Read saved value',unit:'degF',simulated:true}]},
    last_check:{status:'success',reason:'Saved input transformed without a new sensor request.'},last_observation_received_at:new Date(now).toISOString(),
    last_observation:{extension_id:'nearmitra.cached-composite.saved-temperature',operation_id:'composite.cached.saved-temperature.digest.read',value_type:'number',value:72.5,unit:'degF',simulated:true,source_kind:'derived_cached_report',source_id:'adapter.synthetic-key.saved-temperature.digest',observed_at:new Date(now-age).toISOString()}};
}

test('derived saved readings show simulated provenance, original source time and explicit read action',()=>{
  const env=environment();env.ctx.current=state(env.now());
  vm.runInContext('renderExternalExtension(current)',env.ctx);
  assert.match(env.el('externalObservation').textContent,/SIMULATED · DERIVED SAVED READING 72\.5 degF.*cached input; no new sensor read/);
  assert.match(env.el('externalObservation').textContent,/Original source observed/);
  assert.equal(env.el('externalRead').textContent,'Read saved composite');
  assert.equal(env.fetches(),0);
  const timers=[...env.pending.values()];assert.equal(timers.length,1);assert.equal(timers[0].delay,15000);
});

test('new receipt cannot renew an expired, missing or future cached source timestamp',()=>{
  const env=environment();
  for(const observedAt of [new Date(env.now()-60000).toISOString(),'invalid',undefined,new Date(env.now()+1000).toISOString()]){
    const current=state(env.now());current.last_observation.observed_at=observedAt;
    const freshness=env.ctx.extensionReceiptFreshness(current,true);
    assert.equal(freshness.stale,true);assert.equal(freshness.remaining,0);
  }
  const ordinary=state(env.now(),120000);ordinary.last_observation.source_kind='configured_http_report';
  assert.equal(env.ctx.extensionReceiptFreshness(ordinary,true).stale,false,'existing HTTP timestamp display policy changed');
});

test('local expiry makes the open composite view stale without a provider request',()=>{
  const env=environment();env.ctx.current=state(env.now(),59000);
  vm.runInContext('renderExternalExtension(current)',env.ctx);
  const [id,timer]=[...env.pending.entries()][0];assert.equal(timer.delay,1000);
  env.pending.delete(id);env.advance(1000);timer.fn();
  assert.match(env.el('externalObservation').textContent,/STALE historical reading/);
  assert.equal(env.pending.size,0);assert.equal(env.fetches(),0);
});

test('Workspace uses the same original-time expiry and does not render a composite as fresh hardware',()=>{
  const env=environment(),s=state(env.now(),59000);
  env.ctx.view={extension_capabilities:[{name:'Saved conversion',extension_id:s.manifest.id,simulated:true,readiness:'available',stale:false,last_observation:s.last_observation}]};
  vm.runInContext('renderResourceWorkspace(view)',env.ctx);
  assert.match(env.el('resourceWorkspaceExtensions').textContent,/SIMULATED · DERIVED SAVED READING.*72\.5 degF.*Original source observed/);
  const [id,timer]=[...env.pending.entries()][0];assert.equal(timer.delay,1000);
  env.pending.delete(id);env.advance(1000);timer.fn();
  assert.match(env.el('resourceWorkspaceExtensions').textContent,/STALE - Readiness: unknown/);
  assert.equal(env.pending.size,0);assert.equal(env.fetches(),0);
});

test('approved composite names stay text and cannot create automatic pairing or reads',()=>{
  const env=environment(),s=state(env.now());s.manifest.name='<img src=x onerror=bad>';
  env.ctx.approved=[s.manifest];vm.runInContext('renderExternalApprovedManifests(approved)',env.ctx);
  assert.match(env.el('externalOperation').children[0].textContent,/SIMULATED.*<img src=x onerror=bad>/);
  assert.equal(env.fetches(),0);
});
