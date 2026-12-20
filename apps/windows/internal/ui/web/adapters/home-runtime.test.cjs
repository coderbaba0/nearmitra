'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const Home=require('./home-runtime.js');
const now=Date.parse('2026-12-15T14:00:00Z'),at='2026-12-15T13:59:50Z';
function fixtures(){
  return {workspace:{workspace:{version:1,available:true,observed_at:at,selected_peer:{identity_id:'PRIVATE_ID',route_ip:'PRIVATE_ROUTE'},
    battery:{operation_id:'phone.battery.snapshot',last_success:{percent:57,charging:true,observed_at:at,target_ip:'PRIVATE_ROUTE'},latest_attempt:{status:'success'},stale:false},
    scale:{operation_id:'gateway.scale.read_weight',last_success:{weight_kg:0,received_at:at},latest_attempt:{status:'success'},stale:false},
    extension_capabilities:[{name:'Generated temperature',operation_id:'sensor.read',extension_id:'simulator',unit:'degC',value_type:'number',simulated:true,
      readiness:'available',stale:false,device:{id:'PRIVATE_DEVICE'},route:{id:'PRIVATE_ROUTE'},granted_permission:'PRIVATE_GRANT',
      last_observation:{extension_id:'simulator',operation_id:'sensor.read',unit:'degC',value_type:'number',value:0,simulated:true,observed_at:at,source_id:'PRIVATE_SOURCE'}}],
    workflow:{reason:'PRIVATE_ERROR'},reason:'PRIVATE_ERROR',audio:{session:{endpoint_id:'PRIVATE_ENDPOINT'}}},
    peers:[{discovery_id:'PRIVATE_DEVICE',identity_id:'PRIVATE_ID',route_ip:'PRIVATE_ROUTE',name:'Nearby phone',reachable:true,identity_scope:'app_identity_unverified'}]},
    extensions:{version:1,extension:{manifest:{id:'nearmitra.sample-device-simulator',name:'Bundled simulator'},installed:true,enabled:true,
      preference_error:'PRIVATE_ERROR',host:'PRIVATE_HOST',token:'PRIVATE_TOKEN'},error:'PRIVATE_ERROR'}};
}
function response(body,status=200,mime='application/json'){return new Response(JSON.stringify(body),{status,headers:{'content-type':mime}});}
function deferred(){let resolve;return {promise:new Promise(done=>{resolve=done;}),resolve:value=>resolve(value)};}
function fixtureFetcher(data,calls=[]){return (path,options)=>{calls.push({path,options});return Promise.resolve(response(path===Home.endpoints.workspace?data.workspace:data.extensions));};}

test('construction is inert, unsupported Home facts are unavailable and initial state is deeply immutable',()=>{
  let requests=0,changes=0;const adapter=Home.create({fetch:()=>{requests++;},onChange:()=>changes++});
  assert.equal(requests,0);assert.equal(changes,0);assert.equal(adapter.getSnapshot(),Home.initialUnavailable);
  const model=adapter.getSnapshot();assert.equal(model.version,null);assert.equal(model.summaries.sessions.value,null);assert.equal(model.service.value,null);
  for(const metric of Object.values(model.metrics))assert.equal(metric.value,null);
  assert.equal(model.sessions.state,'unavailable');assert.equal(model.recentActivity.state,'unavailable');assert.equal(model.quickActions.allowedActions.length,0);
  assert.throws(()=>{model.devices.items.push({});},TypeError);assert.throws(()=>{model.metrics.cpu.value=18;},TypeError);adapter.dispose();
});

test('saved projection retains real zero values and source times without inventing totals, trust, live readiness or private metadata',()=>{
  const model=Home.project(fixtures(),{now,revision:3});
  assert.equal(model.state,'active');assert.equal(model.summaries.devices.value,1);assert.equal(model.summaries.devices.complete,false);
  assert.match(model.summaries.devices.detail,/not trusted-device/);assert.equal(model.summaries.resources.value,3);
  assert.equal(model.devices.items[0].trust.state,'unknown');assert.equal(model.devices.items[0].online,true);assert.equal(model.devices.items[0].id,'peer-3-0');
  assert.equal(model.savedWorkspace.items[0].value,0);assert.equal(model.savedWorkspace.items[0].simulated,true);assert.equal(model.savedWorkspace.items[0].observedAt,at);
  assert.equal(model.savedWorkspace.items.find(row=>row.title==='Gateway weight').value,0);
  assert.equal(model.extensions.items[0].state,'unknown');assert.match(model.extensions.items[0].detail,/enabled does not establish/);
  assert.equal(model.version,null);assert.equal(model.service.state,'unavailable');assert.equal(model.sessions.items.length,0);
  assert.doesNotMatch(JSON.stringify(model),/PRIVATE_|target_ip|granted_permission|identity_id|route_ip|endpoint_id/);
});

test('empty cached lists report scoped zero while unsupported global facts remain unknown',()=>{
  const data=fixtures();data.workspace.peers=[];data.workspace.workspace.battery={};data.workspace.workspace.scale={};delete data.workspace.workspace.extension_capabilities;
  data.extensions.extension.installed=false;data.extensions.extension.enabled=false;
  const model=Home.project(data,{now});assert.equal(model.devices.state,'empty');assert.equal(model.summaries.devices.value,0);
  assert.equal(model.summaries.resources.value,0);assert.equal(model.summaries.extensions.value,0);assert.equal(model.summaries.sessions.value,null);
});

test('foreign versions, oversized collections, accessors and non-data labels cannot enter the display model',()=>{
  const data=fixtures();data.workspace.workspace.version=2;assert.equal(Home.project(data,{now}).devices.state,'unavailable');
  const huge=fixtures();huge.workspace.peers=Array.from({length:101},()=>({name:'Peer'}));assert.equal(Home.project(huge,{now}).devices.state,'unavailable');
  const caps=fixtures();caps.workspace.workspace.extension_capabilities=Array.from({length:257},()=>({}));assert.equal(Home.project(caps,{now}).resources.state,'unavailable');
  let executions=0;const poison={};Object.defineProperty(poison,'workspace',{get(){executions++;return fixtures().workspace;}});
  assert.equal(Home.project(poison,{now}).devices.state,'unavailable');assert.equal(executions,0);
  const label=fixtures();label.workspace.peers[0].name={toString(){executions++;return 'Unsafe';}};
  assert.equal(Home.project(label,{now}).devices.state,'unavailable');assert.equal(Home.project(label,{now}).summaries.devices.value,null);assert.equal(executions,0);
  const markup=fixtures();markup.workspace.peers[0].name='<img src=x onerror=alert(1)>';
  assert.equal(Home.project(markup,{now}).devices.items[0].name,'<img src=x onerror=alert(1)>');
});

test('mismatched observation bindings and absent/invalid numbers never become fabricated zero readings',()=>{
  for(const change of [o=>delete o.value,o=>{o.value='0';},o=>{o.value=Infinity;},o=>{o.operation_id='different.read';},o=>{o.extension_id='other';},o=>{o.simulated=false;}]){
    const data=fixtures();change(data.workspace.workspace.extension_capabilities[0].last_observation);
    const row=Home.project(data,{now}).savedWorkspace.items[0];assert.equal(row.value,null);assert.equal(row.state,'unknown');
  }
});

test('stale, invalid, future and expired derived timestamps retain historical values without a readiness promotion',()=>{
  for(const change of [c=>{c.stale=true;},c=>{c.last_observation.observed_at='2026-12-16T00:00:00Z';},c=>{c.last_observation.observed_at='0001-01-01T00:00:00Z';},c=>{c.last_observation.source_kind='derived_cached_report';c.last_observation.observed_at='2026-12-15T13:58:00Z';}]){
    const data=fixtures();change(data.workspace.workspace.extension_capabilities[0]);const row=Home.project(data,{now}).savedWorkspace.items[0];
    assert.equal(row.state,'stale');assert.equal(row.value,0);
  }
  const data=fixtures();data.workspace.workspace.battery.last_success.observed_at='2026-12-15T13:58:00Z';
  data.workspace.workspace.scale.latest_attempt.status='gateway_failure';const model=Home.project(data,{now});
  assert.equal(model.savedWorkspace.items.find(row=>row.title==='Phone battery').state,'stale');
  assert.equal(model.savedWorkspace.items.find(row=>row.title==='Gateway weight').state,'stale');
  assert.match(model.savedWorkspace.items.find(row=>row.title==='Gateway weight').lastError,/latest resource attempt/);
});

test('structured job reports remain software state rather than a sensor number or active operation',()=>{
  const data=fixtures(),cap=data.workspace.workspace.extension_capabilities[0];cap.value_type='job_status';cap.simulated=false;cap.unit='status';
  cap.last_observation={extension_id:cap.extension_id,operation_id:cap.operation_id,value_type:'job_status',unit:'status',simulated:false,observed_at:at,job:{status:'completed',job_id:'PRIVATE_JOB'}};
  const model=Home.project(data,{now});assert.equal(model.savedWorkspace.items[0].value,'completed');assert.equal(model.savedWorkspace.items[0].source,'Software status report');
  assert.equal(model.sessions.state,'unavailable');assert.doesNotMatch(JSON.stringify(model),/PRIVATE_JOB/);
});

test('explicit refresh calls only the two fixed passive GETs through supplied fetch and keeps authentication with local-session',async()=>{
  const calls=[],changes=[],adapter=Home.create({fetch:fixtureFetcher(fixtures(),calls),onChange:model=>changes.push(model)});
  await adapter.refresh();assert.deepEqual(calls.map(call=>call.path),['/api/resources/workspace','/api/extensions']);
  for(const {options}of calls){assert.equal(options.method,'GET');assert.equal(options.redirect,'error');assert.equal(options.cache,'no-store');assert.equal(options.credentials,'omit');assert.deepEqual(options.headers,{Accept:'application/json'});assert.ok(options.signal instanceof AbortSignal);}
  assert.deepEqual(changes.map(model=>model.state),['loading','active']);assert.equal(adapter.getSnapshot(),changes.at(-1));adapter.dispose();
});

test('concurrent refreshes coalesce and retain ownership until both native fetch promises actually settle',async()=>{
  const held=deferred(),calls=[],data=fixtures();
  const adapter=Home.create({fetch:async(path,options)=>{calls.push({path,options});await held.promise;return response(path===Home.endpoints.workspace?data.workspace:data.extensions);}});
  const first=adapter.refresh(),second=adapter.refresh();assert.equal(first,second);assert.equal(calls.length,2);
  held.resolve();await first;await new Promise(resolve=>setImmediate(resolve));assert.equal(calls.length,2);adapter.dispose();
});

test('failed refresh retains prior displayed values as stale and hides raw server errors',async()=>{
  let failing=false;const data=fixtures(),adapter=Home.create({fetch:async(path)=>failing?response({error:'PRIVATE_FAILURE'},500):response(path===Home.endpoints.workspace?data.workspace:data.extensions)});
  await adapter.refresh();failing=true;const model=await adapter.refresh();
  assert.equal(model.state,'failed');assert.equal(model.devices.state,'stale');assert.equal(model.savedWorkspace.items[0].value,0);assert.equal(model.savedWorkspace.items[0].state,'stale');
  assert.equal(model.summaries.devices.value,1);assert.equal(model.summaries.devices.state,'stale');assert.doesNotMatch(JSON.stringify(model),/PRIVATE_FAILURE/);adapter.dispose();
});

test('authorization failures are denied without retry or automatic credential recovery',async()=>{
  let calls=0;const adapter=Home.create({fetch:async()=>{calls++;return response({error:'PRIVATE_DENIAL'},401);}});
  const model=await adapter.refresh();assert.equal(calls,2);assert.equal(model.state,'denied');assert.equal(model.devices.state,'denied');
  assert.match(model.devices.lastError,/trusted application/);assert.doesNotMatch(JSON.stringify(model),/PRIVATE_DENIAL/);adapter.dispose();
});

test('an aborted parent starts no requests; disposal fences late results and later refreshes',async()=>{
  const parent=new AbortController();parent.abort();let calls=0;const stopped=Home.create({signal:parent.signal,fetch:async()=>{calls++;return response({});}});
  await stopped.refresh();assert.equal(calls,0);
  const held=deferred(),changes=[],signals=[],data=fixtures(),adapter=Home.create({fetch:async(path,{signal})=>{calls++;signals.push(signal);await held.promise;return response(path===Home.endpoints.workspace?data.workspace:data.extensions);},onChange:model=>changes.push(model)});
  const pending=adapter.refresh();adapter.dispose();assert.ok(signals.every(signal=>signal.aborted));const changeCount=changes.length;
  held.resolve();await pending;await adapter.refresh();assert.equal(changes.length,changeCount);assert.equal(calls,2);
});

test('bad MIME, malformed JSON and excessive body bytes fail closed without raw response disclosure',async()=>{
  for(const make of [()=>response({error:'PRIVATE_RESPONSE'},200,'text/html'),()=>new Response('{broken PRIVATE_RESPONSE',{headers:{'content-type':'application/json'}}),()=>response({oversized:'PRIVATE_RESPONSE'+'.'.repeat(262144)})]){
    const adapter=Home.create({fetch:async()=>make()});const model=await adapter.refresh();assert.equal(model.state,'failed');assert.equal(model.devices.items.length,0);assert.doesNotMatch(JSON.stringify(model),/PRIVATE_RESPONSE/);adapter.dispose();
  }
});

test('observer exceptions cannot strand a completed operation or authorize any action',async()=>{
  const calls=[],adapter=Home.create({fetch:fixtureFetcher(fixtures(),calls),onChange(){throw Error('Observer failed');}});
  await adapter.refresh();await adapter.refresh();assert.equal(calls.length,4);assert.equal(adapter.getSnapshot().quickActions.allowedActions.length,0);adapter.dispose();
});
