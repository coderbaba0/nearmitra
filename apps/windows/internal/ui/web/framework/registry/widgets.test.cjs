'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');const {WidgetRegistry}=require('./widgets.js');
const definition=()=>({type:'nearmitra.metric',version:1,render(){},validateConfig(){return true;},allowedActions:[]});
test('namespace collisions, untrusted executable strings and post-seal registration fail closed',()=>{
  const registry=new WidgetRegistry();registry.register(definition());assert.throws(()=>registry.register(definition()),/collision/);
  assert.throws(()=>registry.register({...definition(),type:'foreign.metric'}),TypeError);
  assert.throws(()=>registry.register({...definition(),render:'fetch("/api/read")'}),TypeError);
  registry.seal();assert.throws(()=>registry.register({...definition(),version:2}),/sealed/);
  assert.equal(registry.resolve('nearmitra.metric',2),null);assert.equal(registry.resolve('unknown.widget',1),null);
  assert.ok(Object.isFrozen(registry.resolve('nearmitra.metric',1)));
});
