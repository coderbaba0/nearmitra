'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),W=require('./presentation-workspaces.js'),L=require('../layouts/home-layout.js'),{Scope}=require('../framework/lifecycle/scope.js');
const AT='2026-12-18T07:00:00.000Z',NOW=Date.parse(AT);
function memory(){const data=new Map();return {writes:0,reads:0,getItem(key){assert.equal(key,W.STORAGE_KEY);this.reads++;return data.get(key)??null;},setItem(key,value){assert.equal(key,W.STORAGE_KEY);this.writes++;data.set(key,value);},raw:data};}
function locks(){let previous=Promise.resolve();return {calls:0,inside:false,request(key,options,callback){assert.equal(key,W.LOCK_NAME);assert.equal(options.mode,'exclusive');this.calls++;const work=previous.then(()=>{this.inside=true;try{return callback();}finally{this.inside=false;}});previous=work.catch(()=>{});return work;}};}
function fixture(options={}){const storage=memory(),coordination=locks(),changes=[],scope=new Scope(),owner=W.create({storage,locks:coordination,now:()=>NOW,onChange:value=>changes.push(value),scope,...options});return {owner,storage,coordination,changes,scope,async act(command){return owner.transition(command,owner.snapshot().revision);},dispose(){scope.dispose();owner.dispose();}};}
const hide=id=>L.edit(L.defaultLayout(),{type:'hide',id});
const create=(name='My workspace',template='default')=>({type:'create',name,template});

test('initial collection is one actual UI layout, immutable metadata and no persistence on mount',()=>{
 const f=fixture();try{const model=f.owner.snapshot();assert.equal(f.storage.writes,0);assert.equal(f.changes.length,0);assert.equal(model.revision,0);assert.equal(model.items.length,1);assert.equal(model.selectedId,'workspace-1');assert.equal(model.items[0].name,'Default workspace');assert.equal(model.items[0].layout,undefined);assert.equal(model.pending,false);assert.equal(model.persistence,'durable');assert.ok(Object.isFrozen(model.items[0]));assert.deepEqual(f.owner.selectedLayout(),L.defaultLayout());assert.throws(()=>model.items.push({}));}finally{f.dispose();}
});

test('eight source templates return only the validated trusted Home layout vocabulary',()=>{
 assert.equal(W.TEMPLATES.length,8);assert.deepEqual(W.TEMPLATE_IDS,['default','developer','research','iot','multi-camera','physical-ai','industrial','custom']);for(const row of W.TEMPLATES){assert.ok(Object.isFrozen(row));const layout=W.templateLayout(row.id);assert.deepEqual(L.validate(layout),layout);assert.equal(layout.items.length,10);assert.deepEqual([...layout.items.map(x=>x.id)].sort(),[...L.WIDGET_IDS].sort());assert.doesNotMatch(JSON.stringify(layout),/endpoint|https?:|token|credential|deviceId|sessionId|permission|execute|workflow/i);}assert.ok(W.templateLayout('custom').items.every(row=>row.hidden));assert.throws(()=>W.templateLayout('__proto__'));assert.throws(()=>W.templateLayout('http://example.invalid'));
});

test('create/select/rename/pin/lock are explicit revisioned collection commands and survive restart',async()=>{
 const f=fixture();try{await f.act(create('Research desk','research'));let state=f.owner.snapshot();assert.equal(state.revision,1);assert.equal(state.items.length,2);assert.equal(state.selectedId,'workspace-2');assert.deepEqual(f.owner.selectedLayout(),W.templateLayout('research'));await f.act({type:'rename',id:'workspace-2',name:'Renamed desk'});await f.act({type:'pin',id:'workspace-2',value:true});await f.act({type:'lock',id:'workspace-2',value:true});assert.equal(f.owner.snapshot().items[1].locked,true);const restarted=W.create({storage:f.storage,locks:f.coordination,now:()=>NOW});assert.deepEqual(restarted.snapshot(),f.owner.snapshot());restarted.dispose();await f.act({type:'select',id:'workspace-1'});assert.equal(f.owner.snapshot().selectedId,'workspace-1');assert.deepEqual(f.owner.selectedLayout(),L.defaultLayout());assert.equal(f.storage.writes,5);}finally{f.dispose();}
});

test('duplicate creates an independent unlocked layout with fresh monotonic ID and no executable state',async()=>{
 const f=fixture();try{await f.act({type:'save',id:'workspace-1',layout:hide('sessions'),template:'custom'});await f.act({type:'lock',id:'workspace-1',value:true});await f.act({type:'duplicate',id:'workspace-1',name:'Copied desk'});assert.equal(f.owner.snapshot().selectedId,'workspace-2');assert.equal(f.owner.snapshot().items[1].locked,false);assert.equal(f.owner.snapshot().items[1].pinned,false);await f.act({type:'save',id:'workspace-2',layout:hide('devices'),template:'custom'});await f.act({type:'select',id:'workspace-1'});assert.equal(f.owner.selectedLayout().items.find(row=>row.id==='sessions').hidden,true);assert.equal(f.owner.selectedLayout().items.find(row=>row.id==='devices').hidden,false);await f.act({type:'remove',id:'workspace-2'});await f.act(create('Another'));assert.equal(f.owner.snapshot().selectedId,'workspace-3');assert.doesNotMatch(f.storage.getItem(W.STORAGE_KEY),/resourceId|targetId|incarnation|pairing_generation|"actions"|"permission"/);}finally{f.dispose();}
});

test('locked records reject rename/remove/save while selection, duplicate and explicit unlock remain available',async()=>{
 const f=fixture();try{await f.act(create());await f.act({type:'lock',id:'workspace-1',value:true});const before=f.owner.snapshot(),writes=f.storage.writes;for(const command of [{type:'rename',id:'workspace-1',name:'Forbidden'},{type:'remove',id:'workspace-1'},{type:'save',id:'workspace-1',layout:L.defaultLayout(),template:'default'}])await assert.rejects(f.act(command),error=>error.code==='locked');assert.equal(f.storage.writes,writes);assert.deepEqual(f.owner.snapshot(),before);await f.act({type:'select',id:'workspace-1'});await f.act({type:'lock',id:'workspace-1',value:false});await f.act({type:'rename',id:'workspace-1',name:'Unlocked'});assert.equal(f.owner.snapshot().items[0].name,'Unlocked');}finally{f.dispose();}
});

test('last workspace cannot be removed and removing a selected record chooses a real remaining record',async()=>{
 const f=fixture();try{await assert.rejects(f.act({type:'remove',id:'workspace-1'}),error=>error.code==='last-workspace');await f.act(create());await f.act({type:'remove',id:'workspace-2'});assert.equal(f.owner.snapshot().selectedId,'workspace-1');assert.equal(f.owner.snapshot().items.length,1);assert.deepEqual(f.owner.selectedLayout(),L.defaultLayout());}finally{f.dispose();}
});

test('unchanged metadata commands do not manufacture revisions, timestamps or writes',async()=>{
 const f=fixture();try{for(const command of [{type:'select',id:'workspace-1'},{type:'rename',id:'workspace-1',name:'Default workspace'},{type:'pin',id:'workspace-1',value:false},{type:'lock',id:'workspace-1',value:false},{type:'save',id:'workspace-1',layout:L.defaultLayout(),template:'default'}])await f.act(command);assert.equal(f.owner.snapshot().revision,0);assert.equal(f.owner.snapshot().items[0].updatedAt,AT);assert.equal(f.storage.writes,0);}finally{f.dispose();}
});

test('all writes occur under the shared lock before a new revision is published',async()=>{
 const storage=memory(),coordination=locks(),set=storage.setItem.bind(storage),seen=[];storage.setItem=(key,value)=>{assert.equal(coordination.inside,true);set(key,value);};const owner=W.create({storage,locks:coordination,now:()=>NOW,onChange:s=>seen.push({revision:s.revision,pending:s.pending,stored:storage.getItem(W.STORAGE_KEY)})});try{await owner.transition(create(),0);assert.equal(seen.find(row=>row.revision===1).pending,false);assert.equal(JSON.parse(seen.find(row=>row.revision===1).stored).revision,1);assert.equal(storage.writes,1);assert.equal(coordination.calls,1);}finally{owner.dispose();}
});

test('two actual collection contexts serialize equal revisions and stale context cannot overwrite the winner',async()=>{
 const storage=memory(),coordination=locks(),a=W.create({storage,locks:coordination,now:()=>NOW}),b=W.create({storage,locks:coordination,now:()=>NOW});try{const outcomes=await Promise.allSettled([a.transition(create('First'),0),b.transition(create('Second'),0)]);assert.equal(outcomes.filter(row=>row.status==='fulfilled').length,1);assert.equal(outcomes.filter(row=>row.status==='rejected')[0].reason.code,'conflict');assert.equal(storage.writes,1);assert.equal(b.snapshot().revision,0);assert.equal(b.snapshot().items.length,1);assert.equal(b.snapshot().conflict,true);assert.equal(b.reload().revision,1);await b.transition(create('After reload'),1);assert.equal(storage.writes,2);assert.equal(b.snapshot().items.length,3);}finally{a.dispose();b.dispose();}
});

test('external storage changes invalidate collection commands without replacing current layout or leaking listeners',async()=>{
 class Target extends EventTarget{constructor(){super();this.count=0;}addEventListener(...args){this.count++;super.addEventListener(...args);}removeEventListener(...args){this.count--;super.removeEventListener(...args);}}
 const target=new Target(),f=fixture({eventTarget:target});const event=(key,value,area=f.storage)=>{const e=new Event('storage');Object.defineProperties(e,{key:{value:key},newValue:{value},storageArea:{value:area}});return e;};target.dispatchEvent(event('another-key','ignored'));assert.equal(f.owner.snapshot().conflict,false);target.dispatchEvent(event(W.STORAGE_KEY,'ignored',{}));assert.equal(f.owner.snapshot().conflict,false);target.dispatchEvent(event(W.STORAGE_KEY,'new record'));assert.equal(f.owner.snapshot().conflict,true);assert.equal(f.owner.snapshot().items.length,1);await assert.rejects(f.act(create()),error=>error.code==='conflict');f.dispose();assert.equal(target.count,0);
});

test('quota failure preserves prior selection/layout/revision and requires explicit session-only recovery',async()=>{
 const f=fixture();try{await f.act(create('Saved'));const raw=f.storage.getItem(W.STORAGE_KEY),before=f.owner.snapshot();f.storage.setItem=()=>{throw Error('PRIVATE_QUOTA_DETAIL');};await assert.rejects(f.act({type:'rename',id:'workspace-2',name:'Not saved'}),error=>error.code==='storage-write'&&!error.message.includes('PRIVATE'));const after=f.owner.snapshot();assert.equal(after.revision,before.revision);assert.deepEqual(after.items,before.items);assert.equal(after.selectedId,before.selectedId);assert.equal(f.storage.getItem(W.STORAGE_KEY),raw);assert.equal(after.status,'storage-error');f.owner.useSessionOnly();await f.act({type:'rename',id:'workspace-2',name:'This session'});assert.equal(f.owner.snapshot().persistence,'session-only');assert.equal(f.storage.getItem(W.STORAGE_KEY),raw);}finally{f.dispose();}
});

test('without browser-wide locks collection editing stays session-only and never touches an existing durable record',async()=>{
 const storage=memory(),a=W.create({storage,locks:locks(),now:()=>NOW});await a.transition(create('Saved desk'),0);a.dispose();const raw=storage.getItem(W.STORAGE_KEY),writes=storage.writes,b=W.create({storage,now:()=>NOW});try{assert.equal(b.snapshot().persistence,'session-only');assert.equal(b.snapshot().items.length,2);await b.transition(create('Session desk'),1);assert.equal(b.snapshot().items.length,3);assert.equal(storage.writes,writes);assert.equal(storage.getItem(W.STORAGE_KEY),raw);}finally{b.dispose();}
});

test('corrupt, incompatible and oversized stored records remain unchanged with no silent replacement',async()=>{
 for(const raw of ['not json',JSON.stringify({schemaVersion:2,revision:0,selectedId:'workspace-1',nextId:2,items:[]}),JSON.stringify({schemaVersion:1,revision:0,selectedId:'workspace-1',nextId:2,items:[]}), ' '.repeat(W.RECORD_LIMIT+1)]){const storage=memory();storage.raw.set(W.STORAGE_KEY,raw);const owner=W.create({storage,locks:locks(),now:()=>NOW});try{assert.equal(owner.snapshot().revision,0);await assert.rejects(owner.transition(create(),0),error=>error.code==='storage-corrupt');assert.equal(storage.getItem(W.STORAGE_KEY),raw);assert.equal(storage.writes,0);assert.throws(()=>owner.reload());assert.equal(storage.getItem(W.STORAGE_KEY),raw);}finally{owner.dispose();}}
});

test('malformed stored IDs, duplicate records, unknown fields and executable layouts are rejected before storage',async()=>{
 const f=fixture();await f.act(create());const original=JSON.parse(f.storage.getItem(W.STORAGE_KEY));f.dispose();const mutations=[v=>v.items[1].id=v.items[0].id,v=>v.selectedId='workspace-99',v=>v.items[0].layout=JSON.stringify({...L.defaultLayout(),url:'/api/run'}),v=>v.items[0].permission='camera.capture',v=>v.items[0].name='',v=>v.items[0].updatedAt='yesterday',v=>v.nextId=1,v=>v.items[0].layout=L.defaultLayout()];for(const mutate of mutations){const storage=memory(),value=structuredClone(original);mutate(value);const raw=JSON.stringify(value);storage.raw.set(W.STORAGE_KEY,raw);const owner=W.create({storage,locks:locks(),now:()=>NOW});try{assert.equal(owner.snapshot().revision,0);await assert.rejects(owner.transition(create(),0),error=>error.code==='storage-corrupt');assert.equal(storage.getItem(W.STORAGE_KEY),raw);assert.equal(storage.writes,0);}finally{owner.dispose();}}
});

test('workspace count is bounded at sixteen without dropping or overwriting existing work',async()=>{
 const f=fixture();try{for(let i=2;i<=W.MAX_WORKSPACES;i++)await f.act(create('Workspace '+i));assert.equal(f.owner.snapshot().items.length,16);const raw=f.storage.getItem(W.STORAGE_KEY),revision=f.owner.snapshot().revision;await assert.rejects(f.act(create('Seventeenth')),error=>error.code==='count');await assert.rejects(f.act({type:'duplicate',id:'workspace-1',name:'Overflow'}),error=>error.code==='count');assert.equal(f.owner.snapshot().revision,revision);assert.equal(f.storage.getItem(W.STORAGE_KEY),raw);assert.ok(Buffer.byteLength(raw)<=W.RECORD_LIMIT);const loaded=W.create({storage:f.storage,locks:f.coordination,now:()=>NOW});assert.equal(loaded.snapshot().items.length,16);loaded.dispose();}finally{f.dispose();}
});

test('Unicode names accept eighty scalar values but reject oversize, invalid UTF-16, controls and blank names',async()=>{
 const f=fixture();try{await f.act(create(String.fromCodePoint(0x1f680).repeat(80)));assert.equal(Array.from(f.owner.snapshot().items[1].name).length,80);for(const value of ['', ' ', ' leading', 'trailing ', 'a'.repeat(81), '\ud800', 'bad\nname', 'bad\u202ename'])await assert.rejects(f.act({type:'rename',id:'workspace-2',name:value}),error=>error.code==='name');assert.equal(Array.from(f.owner.snapshot().items[1].name).length,80);}finally{f.dispose();}
});

test('command poison getters and unknown executable fields remain inert and never reach persistence',async()=>{
 const f=fixture();try{let gets=0;const poison={type:'create',template:'default'};Object.defineProperty(poison,'name',{enumerable:true,get(){gets++;return 'run';}});await assert.rejects(f.act(poison));assert.equal(gets,0);for(const command of [{...create(),url:'/api/run'},{type:'run',id:'workspace-1'},{type:'read',deviceId:'PRIVATE'},{type:'save',id:'workspace-1',layout:{...L.defaultLayout(),token:'PRIVATE'},template:'custom'},{type:'pin',id:'workspace-1',value:1},Object.assign(Object.create({approved:true}),create()),JSON.parse('{"type":"create","name":"Bad","template":"default","__proto__":{}}')])await assert.rejects(f.act(command));assert.equal(f.storage.writes,0);assert.equal(f.owner.snapshot().revision,0);}finally{f.dispose();}
});

test('invalid or stale expected revisions reject before locks and unknown record IDs cannot retarget a layout',async()=>{
 const f=fixture();try{for(const expected of [-1,NaN,1.5,'0',2,Number.MAX_SAFE_INTEGER])await assert.rejects(f.owner.transition(create(),expected));for(const id of ['workspace-0','workspace-01','workspace-99','workspace-Infinity','constructor','../workspace-1'])await assert.rejects(f.act({type:'select',id}));assert.equal(f.coordination.calls,0);assert.equal(f.storage.writes,0);}finally{f.dispose();}
});

test('disposal during lock wait blocks late writes and retains pending ownership until the lock callback retires',async()=>{
 let release;const storage=memory(),coordination={request(key,options,callback){return new Promise(resolve=>{release=()=>resolve(Promise.resolve().then(callback));});}},scope=new Scope(),owner=W.create({storage,locks:coordination,scope,now:()=>NOW});const pending=owner.transition(create(),0);assert.equal(owner.snapshot().pending,true);scope.dispose();assert.equal(owner.snapshot().pending,true);release();await assert.rejects(pending,error=>error.code==='disposed');assert.equal(owner.snapshot().pending,false);assert.equal(storage.writes,0);await assert.rejects(owner.transition(create(),0),error=>error.code==='disposed');assert.throws(()=>owner.selectedLayout(),error=>error.code==='disposed');
});

test('pending collection mutation rejects duplicate commands and recovery until actual completion',async()=>{
 let release;const storage=memory(),coordination={request(key,options,callback){return new Promise(resolve=>{release=()=>resolve(Promise.resolve().then(callback));});}},owner=W.create({storage,locks:coordination,now:()=>NOW});try{const pending=owner.transition(create(),0);await assert.rejects(owner.transition(create(),0),error=>error.code==='busy');assert.throws(()=>owner.reload(),error=>error.code==='busy');assert.throws(()=>owner.useSessionOnly(),error=>error.code==='busy');release();await pending;assert.equal(storage.writes,1);assert.equal(owner.snapshot().items.length,2);}finally{owner.dispose();}
});

test('storage-read and lock-coordination failures expose static errors and leave the active collection unchanged',async()=>{
 const f=fixture({locks:{request(){throw Error('PRIVATE_LOCK_DETAIL');}}});try{await assert.rejects(f.act(create()),error=>error.code==='coordination'&&!error.message.includes('PRIVATE'));assert.equal(f.storage.writes,0);assert.equal(f.owner.snapshot().items.length,1);}finally{f.dispose();}const owner=W.create({storage:{getItem(){throw Error('PRIVATE_STORAGE_DETAIL');},setItem(){throw Error('no');}},locks:locks(),now:()=>NOW});try{assert.equal(owner.snapshot().status,'storage-error');await assert.rejects(owner.transition(create(),0),error=>error.code==='storage-read');assert.doesNotMatch(JSON.stringify(owner.snapshot()),/PRIVATE/);}finally{owner.dispose();}
});

test('selected layouts and metadata cannot mutate the collection through returned references',async()=>{
 const f=fixture();try{const layout=f.owner.selectedLayout();assert.ok(Object.isFrozen(layout.items[0]));assert.throws(()=>{layout.items[0].hidden=true;});const model=f.owner.snapshot();assert.throws(()=>{model.items[0].name='Changed';});await f.act({type:'save',id:'workspace-1',layout:JSON.stringify(hide('sessions')),template:'custom'});const raw=JSON.parse(f.storage.getItem(W.STORAGE_KEY));assert.equal(typeof raw.items[0].layout,'string');assert.equal(raw.items[0].updatedAt,AT);assert.equal(JSON.parse(raw.items[0].layout).items.find(row=>row.id==='sessions').hidden,true);assert.equal(raw.undo,undefined);assert.equal(raw.redo,undefined);}finally{f.dispose();}
});

test('stored records must be serialized JSON and duplicate item getters cannot become a second storage channel',async()=>{
 const source=fixture();await source.act(create());const object=JSON.parse(source.storage.getItem(W.STORAGE_KEY));source.dispose();const storage=memory();storage.raw.set(W.STORAGE_KEY,object);const owner=W.create({storage,locks:locks(),now:()=>NOW});try{assert.equal(owner.snapshot().status,'storage-error');await assert.rejects(owner.transition(create(),0),error=>error.code==='storage-corrupt');assert.equal(storage.raw.get(W.STORAGE_KEY),object);assert.equal(storage.writes,0);}finally{owner.dispose();}
});

test('external invalidation while waiting for the browser lock prevents stale writes without losing the local layout',async()=>{
 let release;const storage=memory(),target=new EventTarget(),coordination={request(key,options,callback){return new Promise(resolve=>{release=()=>resolve(Promise.resolve().then(callback));});}},owner=W.create({storage,locks:coordination,eventTarget:target,now:()=>NOW});try{const pending=owner.transition(create(),0),event=new Event('storage');Object.defineProperties(event,{key:{value:W.STORAGE_KEY},newValue:{value:'different'},storageArea:{value:storage}});target.dispatchEvent(event);release();await assert.rejects(pending,error=>error.code==='conflict');assert.equal(storage.writes,0);assert.equal(owner.snapshot().items.length,1);assert.equal(owner.snapshot().revision,0);assert.equal(owner.snapshot().conflict,true);}finally{owner.dispose();}
});

test('invalid injected clocks cannot introduce invalid or expanded-year timestamps into collection storage',()=>{
 for(const value of [NaN,-1,Infinity,253402300800000])assert.throws(()=>W.create({now:()=>value}),error=>error.code==='timestamp');
});

test('durable capability does not label the untouched built-in default as a persisted collection',async()=>{
 const f=fixture();try{assert.equal(f.owner.snapshot().persistence,'durable');assert.equal(f.owner.snapshot().persisted,false);assert.equal(f.storage.writes,0);await f.act({type:'save',id:'workspace-1',layout:L.defaultLayout(),template:'default'});assert.equal(f.storage.writes,0);assert.equal(f.owner.snapshot().persisted,false);await f.act(create());assert.equal(f.storage.writes,1);assert.equal(f.owner.snapshot().persisted,true);const restarted=W.create({storage:f.storage,locks:f.coordination,now:()=>NOW});assert.equal(restarted.snapshot().persisted,true);restarted.dispose();f.owner.useSessionOnly();assert.equal(f.owner.snapshot().persisted,false);await f.act({type:'rename',id:'workspace-2',name:'This session'});assert.equal(f.owner.snapshot().persisted,false);assert.equal(f.owner.reload().persisted,false);}finally{f.dispose();}
});

test('unverified external replacement and failed reload retire the persisted display claim while retaining accepted layouts',async()=>{
 const target=new EventTarget(),f=fixture({eventTarget:target});try{await f.act(create());const accepted=f.owner.selectedLayout();assert.equal(f.owner.snapshot().persisted,true);const event=new Event('storage');Object.defineProperties(event,{key:{value:W.STORAGE_KEY},newValue:{value:'changed elsewhere'},storageArea:{value:f.storage}});target.dispatchEvent(event);assert.equal(f.owner.snapshot().persisted,false);assert.deepEqual(f.owner.selectedLayout(),accepted);assert.equal(f.owner.reload().persisted,true);f.storage.raw.set(W.STORAGE_KEY,'corrupt replacement');assert.throws(()=>f.owner.reload());assert.equal(f.owner.snapshot().persisted,false);assert.deepEqual(f.owner.selectedLayout(),accepted);}finally{f.dispose();}
});
