'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {Dispatcher}=require('./dispatcher.js');
function fixture(run){let epoch=1,allowed=true;const dispatcher=new Dispatcher([{id:'ui.resource.read',validate:v=>v&&Object.keys(v).length===0,run}],{capture:()=>({epoch,selection:'fixture'}),isCurrent:c=>c.epoch===epoch,permitted:()=>allowed});return {dispatcher,replace(){epoch++;},deny(){allowed=false;}};}
test('unknown, poisoned, denied and pre-aborted inputs never dispatch or create authority',async()=>{
  let calls=0;const f=fixture(()=>calls++),abort=new AbortController();abort.abort();
  assert.equal((await f.dispatcher.dispatch('fetch',{})).status,'denied');
  assert.equal((await f.dispatcher.dispatch('ui.resource.read',{url:'/api/read'})).status,'denied');
  assert.equal((await f.dispatcher.dispatch('ui.resource.read',{}, {signal:abort.signal})).status,'aborted');
  f.deny();assert.equal((await f.dispatcher.dispatch('ui.resource.read',{})).status,'denied');assert.equal(calls,0);
});
test('cancellation retains pending ownership until actual uncooperative work retires',async()=>{
  let finish,calls=0;const f=fixture(()=>{calls++;return new Promise(resolve=>finish=resolve);}),abort=new AbortController();
  const action=f.dispatcher.dispatch('ui.resource.read',{}, {signal:abort.signal});abort.abort();
  assert.equal(f.dispatcher.pending,1);assert.equal((await f.dispatcher.dispatch('ui.resource.read',{})).status,'busy');
  finish();assert.equal((await action).status,'aborted');assert.equal(f.dispatcher.pending,0);assert.equal(calls,1);
});
test('old target and revocation cannot publish late success or replay',async()=>{
  for(const change of ['replace','deny']){let finish,calls=0;const f=fixture(()=>{calls++;return new Promise(resolve=>finish=resolve);});const action=f.dispatcher.dispatch('ui.resource.read',{});f[change]();finish();assert.equal((await action).status,'stale');assert.equal(calls,1);}
});
test('exceptions return static feedback without leaking provider/credential text',async()=>{
  const f=fixture(()=>{throw Error('PRIVATE fixture credential');});
  const result=await f.dispatcher.dispatch('ui.resource.read',{});assert.equal(result.status,'failed');assert.ok(!JSON.stringify(result).includes('PRIVATE'));assert.equal(f.dispatcher.pending,0);
});
