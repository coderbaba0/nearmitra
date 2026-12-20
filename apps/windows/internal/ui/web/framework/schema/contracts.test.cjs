'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),S=require('./contracts.js');
const widget=(id='temperature')=>({id,type:'nearmitra.metric',version:1,title:'Temperature',binding:{resourceType:'sensor.temperature',field:'value'},config:{precision:1}});
const page=()=>({schemaVersion:1,id:'home',title:'Home',widgets:[widget()]});
test('distinct resource, operation and presentation contracts are immutable data',()=>{
  const resource=S.resource({schemaVersion:1,type:'sensor.temperature',fields:[{id:'value',label:'Temperature',kind:'number',unit:'celsius'}]});
  const operation=S.operation({schemaVersion:1,id:'read_cached',access:'cached',permissionRequired:true,inputs:[],outputs:resource.fields});
  const view=S.presentation(JSON.stringify(page()));assert.equal(operation.access,'cached');assert.equal(view.widgets[0].config.precision,1);
  assert.ok(Object.isFrozen(view.widgets[0].config));assert.equal(Object.getPrototypeOf(view),null);
  assert.throws(()=>S.resource(operation));assert.throws(()=>S.operation(view));
});
test('getters, toJSON, prototypes, holes, functions, cycles and poison keys are rejected without executing',()=>{
  let calls=0;const getter={};Object.defineProperty(getter,'id',{enumerable:true,get(){calls++;return 'home';}});
  const cycle={};cycle.self=cycle;
  const sparse=[];sparse.length=4;
  for(const value of [getter,{toJSON(){calls++;return page();}},Object.create({id:'home'}),{run:()=>calls++},cycle,sparse,{number:Infinity},new Date(),JSON.parse('{"__proto__":{"polluted":true}}'),JSON.parse('{"constructor":{}}')])assert.throws(()=>S.data(value),S.InvalidSchema);
  assert.equal(calls,0);assert.equal({}.polluted,undefined);
});
test('unknown versions/fields/URLs, duplicate IDs/references and invalid binding cannot replace a valid page',()=>{
  const original=page(),frozen=S.presentation(original);
  const cases=[{...page(),schemaVersion:2},{...page(),url:'/api/read'}, {...page(),widgets:[widget(),widget()]}, {...page(),widgets:[{...widget(),url:'/api/read'}]}, {...page(),widgets:[{...widget(),binding:{resourceType:'sensor.temperature',field:'value',deviceId:'peer'}}]}, {...page(),containers:[{id:'group',title:'Group',widgets:['missing']}]}, {...page(),containers:[{id:'group',title:'Group',widgets:['temperature','temperature']}]}];
  for(const input of cases)assert.throws(()=>S.presentation(input),S.InvalidSchema);
  assert.equal(frozen.widgets.length,1);assert.deepEqual(original,page());
});
test('exact widget/container/label boundaries pass and one over fails',()=>{
  const maximum={...page(),title:'a'.repeat(128),widgets:Array.from({length:128},(_,i)=>widget('w'+i)),containers:Array.from({length:32},(_,i)=>({id:'c'+i,title:'Group',widgets:['w'+i]}))};
  assert.equal(S.presentation(maximum).widgets.length,128);
  for(const input of [{...maximum,title:'a'.repeat(129)},{...maximum,widgets:[...maximum.widgets,widget('extra')]},{...maximum,containers:[...maximum.containers,{id:'extra',title:'Extra',widgets:[]}]}])assert.throws(()=>S.presentation(input),S.InvalidSchema);
});
test('byte, depth and node budgets bound UTF8 and object input before use',()=>{
  const exact='"'+'a'.repeat(S.LIMITS.bytes-2)+'"';assert.equal(S.data(exact).length,S.LIMITS.bytes-2);
  assert.throws(()=>S.data('"'+'a'.repeat(S.LIMITS.bytes-1)+'"'),S.InvalidSchema);
  assert.throws(()=>S.data('"'+'💡'.repeat(300000)+'"'),S.InvalidSchema);
  let deep=0;for(let i=0;i<17;i++)deep={child:deep};assert.throws(()=>S.data(deep),S.InvalidSchema);
  assert.throws(()=>S.data(Array.from({length:4096},()=>0)),S.InvalidSchema);
});
