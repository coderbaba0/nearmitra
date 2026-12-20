'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),W=require('./home-workspace.js'),L=require('../layouts/home-layout.js');
function memory(){const data=new Map();return {writes:0,getItem:key=>data.has(key)?data.get(key):null,setItem(key,value){this.writes++;data.set(key,value);},raw:data};}
function locks(){let previous=Promise.resolve();return {calls:0,request(name,options,callback){assert.equal(name,W.LOCK_NAME);assert.equal(options.mode,'exclusive');this.calls++;const current=previous.then(callback);previous=current.catch(()=>{});return current;}};}
const hide=id=>({type:'hide',id}),restore=id=>({type:'restore',id});
test('without Web Locks edits are explicit session-only and never overwrite durable localStorage',async()=>{
 const storage=memory(),controller=W.create({storage});assert.equal(controller.snapshot().persistence,'session-only');const preview=controller.preview(hide('devices'));assert.equal(preview.items.find(item=>item.id==='devices').hidden,true);assert.equal(controller.snapshot().revision,0);
 const result=await controller.apply(hide('devices'),0);assert.equal(result.revision,1);assert.equal(result.status,'session-only');assert.equal(storage.writes,0);assert.equal(storage.getItem(W.STORAGE_KEY),null);controller.dispose();
});
test('durable complete-record write happens under lock before publish and survives restart',async()=>{
 const storage=memory(),coordination=locks(),seen=[],controller=W.create({storage,locks:coordination,onChange:value=>seen.push({revision:value.revision,raw:storage.getItem(W.STORAGE_KEY)})});
 await controller.apply(hide('recent-activity'),0);assert.equal(coordination.calls,1);assert.equal(storage.writes,1);assert.equal(seen[0].revision,1);assert.equal(JSON.parse(seen[0].raw).revision,1);
 const restarted=W.create({storage,locks:coordination});assert.equal(restarted.snapshot().revision,1);assert.equal(restarted.snapshot().layout.items.find(item=>item.id==='recent-activity').hidden,true);assert.equal(restarted.snapshot().canUndo,true);controller.dispose();restarted.dispose();
});
test('two contexts claiming the same revision serialize: only one persists, stale context retains its last good layout',async()=>{
 const storage=memory(),coordination=locks(),a=W.create({storage,locks:coordination}),b=W.create({storage,locks:coordination});const result=await Promise.allSettled([a.apply(hide('devices'),0),b.apply(hide('sessions'),0)]);assert.equal(result.filter(item=>item.status==='fulfilled').length,1);assert.equal(result.filter(item=>item.status==='rejected')[0].reason.code,'conflict');assert.equal(storage.writes,1);assert.equal(b.snapshot().revision,0);assert.equal(b.snapshot().layout.items.find(item=>item.id==='sessions').hidden,false);assert.equal(b.snapshot().conflict,true);
 const reloaded=b.reload();assert.equal(reloaded.revision,1);assert.equal(reloaded.layout.items.find(item=>item.id==='devices').hidden,true);await b.apply(hide('sessions'),1);assert.equal(storage.writes,2);a.dispose();b.dispose();
});
test('undo/redo and restoring the template change presentation revisions without replaying operations',async()=>{
 const storage=memory(),controller=W.create({storage,locks:locks()});await controller.apply(hide('devices'),0);await controller.undo(1);assert.equal(controller.snapshot().layout.items.find(item=>item.id==='devices').hidden,false);assert.equal(controller.snapshot().canRedo,true);await controller.redo(2);assert.equal(controller.snapshot().layout.items.find(item=>item.id==='devices').hidden,true);await controller.restoreDefault(3);assert.deepEqual(controller.snapshot().layout,L.defaultLayout());assert.equal(controller.snapshot().revision,4);assert.equal(storage.writes,4);controller.dispose();
});
test('storage failure is not reported as success and does not alter revision, layout or history',async()=>{
 const storage=memory(),controller=W.create({storage,locks:locks()});storage.setItem=()=>{throw Error('quota private text');};await assert.rejects(controller.apply(hide('devices'),0),error=>error.code==='storage-write'&&!error.message.includes('private'));assert.equal(controller.snapshot().revision,0);assert.equal(controller.snapshot().canUndo,false);assert.equal(controller.snapshot().layout.items.find(item=>item.id==='devices').hidden,false);assert.equal(controller.snapshot().status,'storage-error');
 controller.useSessionOnly();await controller.apply(hide('devices'),0);assert.equal(controller.snapshot().revision,1);assert.equal(controller.snapshot().persistence,'session-only');controller.dispose();
});
test('corrupt/future-version records remain untouched and cannot be silently replaced',async()=>{
 for(const raw of ['not json',JSON.stringify({schemaVersion:2,revision:7,layout:L.defaultLayout(),undo:[],redo:[]})]){const storage=memory();storage.raw.set(W.STORAGE_KEY,raw);const controller=W.create({storage,locks:locks()});assert.equal(controller.snapshot().revision,0);await assert.rejects(controller.apply(hide('devices'),0),error=>error.code==='storage-corrupt');assert.equal(storage.getItem(W.STORAGE_KEY),raw);assert.equal(storage.writes,0);controller.dispose();}
});
test('import/export accepts only presentation data and invalid imports preserve the current workspace',async()=>{
 const controller=W.create();const exported=controller.exportLayout();assert.ok(!/token|credential|deviceId|endpoint|permission|sessionId/i.test(exported));const changed=L.edit(L.defaultLayout(),hide('capabilities'));await controller.importLayout(JSON.stringify(changed),0);assert.equal(controller.snapshot().layout.items.find(item=>item.id==='capabilities').hidden,true);
 for(const input of [{...changed,deviceId:'private'},JSON.stringify({...changed,schemaVersion:99}),{...changed,sizes:{...changed.sizes,url:'/api/read'}}])assert.throws(()=>controller.importLayout(input,1));assert.equal(controller.snapshot().revision,1);controller.dispose();
});
test('history is bounded at fifty real presentation changes and stays inside the record byte ceiling',async()=>{
 const storage=memory(),controller=W.create({storage,locks:locks()});for(let index=0;index<56;index++)await controller.apply(index%2?restore('devices'):hide('devices'),index);assert.equal(controller.snapshot().undoCount,50);assert.ok(Buffer.byteLength(storage.getItem(W.STORAGE_KEY))<W.RECORD_LIMIT);const restarted=W.create({storage,locks:locks()});assert.equal(restarted.snapshot().undoCount,50);controller.dispose();restarted.dispose();
});
test('external storage invalidates editing without replacing active UI; disposal removes the listener',async()=>{
 class Target extends EventTarget{constructor(){super();this.listeners=0;}addEventListener(...args){this.listeners++;super.addEventListener(...args);}removeEventListener(...args){this.listeners--;super.removeEventListener(...args);}}
 const storage=memory(),target=new Target(),controller=W.create({storage,locks:locks(),eventTarget:target});const event=new Event('storage');Object.defineProperties(event,{key:{value:W.STORAGE_KEY},storageArea:{value:storage},newValue:{value:'different'}});target.dispatchEvent(event);assert.equal(controller.snapshot().status,'conflict');assert.equal(controller.snapshot().revision,0);await assert.rejects(controller.apply(hide('devices'),0),error=>error.code==='conflict');controller.dispose();assert.equal(target.listeners,0);await assert.rejects(controller.apply(hide('devices'),0),error=>error.code==='disposed');
});
test('invalid revisions and commands perform no persistence, and disposal during lock wait cancels the write',async()=>{
 const storage=memory(),coordination=locks(),controller=W.create({storage,locks:coordination});await assert.rejects(controller.apply(hide('devices'),3),error=>error.code==='conflict');await assert.rejects(controller.apply({type:'read',id:'devices'},0));assert.equal(storage.writes,0);controller.dispose();
 let enter;const blocked={request(name,options,callback){return new Promise(resolve=>{enter=()=>resolve(Promise.resolve().then(callback));});}},waiting=W.create({storage,locks:blocked});const pending=waiting.apply(hide('devices'),0);waiting.dispose();enter();await assert.rejects(pending,error=>error.code==='disposed');assert.equal(storage.writes,0);
});
