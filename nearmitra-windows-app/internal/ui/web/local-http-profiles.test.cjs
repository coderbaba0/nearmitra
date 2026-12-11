const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

function environment(fetch = () => { throw Error('render must not make a request'); }) {
  const elements = new Map();
  const element = () => ({textContent:'', value:'', checked:false, disabled:false, children:[],
    replaceChildren(...children) { this.children = children; }, appendChild(child) { this.children.push(child); },
    set innerHTML(_) { throw Error('untrusted text rendered as HTML'); }});
  const el = id => { if (!elements.has(id)) elements.set(id, element()); return elements.get(id); };
  const ctx = vm.createContext({fetch, document:{getElementById:el, createElement:element}, Date,
    setTimeout:()=>1, clearTimeout(){}});
  vm.runInContext(fs.readFileSync(__dirname+'/extension-center.js','utf8'),ctx);
  vm.runInContext(fs.readFileSync(__dirname+'/resource-workspace.js','utf8'),ctx);
  return {ctx, el};
}
function manifests() {
  return [
    {id:'nearmitra.external-temperature-simulator', name:'External Temperature Simulator', capabilities:[{operation_id:'simulator.external.temperature.read', simulated:true}]},
    {id:'nearmitra.lab-job-status', name:'Lab Job Status', capabilities:[{operation_id:'software.lab-job.status.read', simulated:false}]},
    {id:'nearmitra.http-profile.humidity',name:'<img src=x onerror=throw>',capabilities:[{operation_id:'configured.http.humidity.digest.read',name:'<Read sensor>',unit:'percent',simulated:true}]}
  ];
}
function state(simulated=true) {
  return {revision:1, installed:true, enabled:true, pairing:'paired', connected:'connected', availability:'available',
    verified_identity:'adapter.fixture', manifest:manifests()[2], last_check:{status:'success',reason:'Read accepted'},
    last_observation_received_at:new Date().toISOString(), last_observation:{value:0,unit:'percent',value_type:'number',
      simulated,source_kind:'configured_http_report',source_id:'adapter.fixture.humidity.digest',observed_at:new Date().toISOString()}};
}

test('approved local metadata populates existing choices as text and preserves selection',()=>{
  const {ctx,el}=environment();ctx.approved=manifests();
  el('externalOperation').value='software.lab-job.status.read';
  vm.runInContext('renderExternalApprovedManifests(approved)',ctx);
  const choices=el('externalOperation').children;
  assert.equal(choices.length,3);
  assert.equal(choices[0].textContent,'SIMULATED temperature (sensor.read)');
  assert.equal(choices[1].textContent,'Lab Job Status (software.status.read)');
  assert.match(choices[2].textContent,/SIMULATED.*<img src=x onerror=throw>.*<Read sensor>.*percent/);
  assert.equal(el('externalOperation').value,'software.lab-job.status.read');
  vm.runInContext('renderExternalApprovedManifests(approved)',ctx);
  assert.equal(el('externalOperation').children,choices,'unchanged polling should not rebuild a focused control');
});

test('remote state manifest is not registered as an approved local choice',async()=>{
  const response={version:1,approved_manifests:manifests().slice(0,2),extension:{...state(),enabled:false,pairing:'unpaired',manifest:{id:'remote.unapproved',capabilities:[{operation_id:'remote.unapproved.read'}]}}};
  const calls=[],{ctx,el}=environment(async(url,options)=>{calls.push({url,options});return {ok:true,headers:{get:()=> 'application/json'},json:async()=>response};});
  await vm.runInContext('loadExternalExtension()',ctx);
  assert.equal(calls.length,1);assert.equal(calls[0].url,'/api/extensions/external?catalog=1');
  assert.equal(el('externalOperation').children.length,2);
  assert.ok(el('externalOperation').children.every(option=>option.value!=='remote.unapproved.read'));
  await vm.runInContext('pairExternalExtension()',ctx);
  assert.equal(calls.length,1,'a local catalog is not pairing approval');
  assert.match(el('externalActionStatus').textContent,/explicitly approve/);
});

test('configured numeric observations preserve zero and distinguish simulated declarations',()=>{
  const {ctx,el}=environment();ctx.current=state(true);
  vm.runInContext('renderExternalExtension(current)',ctx);
  assert.match(el('externalObservation').textContent,/SIMULATED.*CONFIGURED HTTP REPORT 0 percent.*measurement time unverified/);
  assert.equal(el('externalRead').textContent,'Read configured sensor');
  ctx.current={...state(false),revision:2,stale:true};
  vm.runInContext('renderExternalExtension(current)',ctx);
  assert.match(el('externalObservation').textContent,/CONFIGURED HTTP REPORT 0 percent.*upstream declaration.*STALE/);
  assert.doesNotMatch(el('externalObservation').textContent,/SIMULATED|temperature|independently verified/);
});

test('saved Workspace uses configured-report provenance without reading providers',()=>{
  const {ctx,el}=environment();const observation=state(false).last_observation;
  ctx.view={extension_capabilities:[{name:'Humidity',extension_id:'nearmitra.http-profile.humidity',simulated:false,readiness:'unknown',stale:true,last_observation:observation}]};
  vm.runInContext('renderResourceWorkspace(view)',ctx);
  assert.match(el('resourceWorkspaceExtensions').textContent,/CONFIGURED HTTP REPORT.*upstream declaration.*measurement time unverified.*0 percent.*STALE/);
  assert.doesNotMatch(el('resourceWorkspaceExtensions').textContent,/SIMULATED|provenance unknown/);
  ctx.view.extension_capabilities[0].simulated=true;
  vm.runInContext('renderResourceWorkspace(view)',ctx);
  assert.match(el('resourceWorkspaceExtensions').textContent,/SIMULATED.*CONFIGURED HTTP REPORT/);
});
