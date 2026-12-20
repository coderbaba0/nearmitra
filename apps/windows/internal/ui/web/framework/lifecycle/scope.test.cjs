'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {Scope}=require('./scope.js');
test('view disposal aborts first, retires every listener, and is idempotent',()=>{
  const scope=new Scope(),target=new EventTarget(),events=[];
  scope.listen(target,'change',()=>events.push('change'));
  scope.own(()=>{assert.equal(scope.signal.aborted,true);events.push('last');});
  target.dispatchEvent(new Event('change'));assert.deepEqual(scope.dispose(),[]);
  target.dispatchEvent(new Event('change'));scope.dispose();assert.deepEqual(events,['change','last']);
  assert.throws(()=>scope.listen(target,'change',()=>{}),/disposed/);
});
test('failed cleanup cannot lose the remaining owners',()=>{
  const scope=new Scope(),events=[],failure=Error('fixture');
  scope.own(()=>events.push('first'));scope.own(()=>{throw failure;});scope.own(()=>events.push('last'));
  assert.deepEqual(scope.dispose(),[failure]);assert.deepEqual(events,['last','first']);
  scope.own(()=>events.push('immediate'));assert.deepEqual(events,['last','first','immediate']);
  assert.throws(()=>scope.own(null),TypeError);
});
