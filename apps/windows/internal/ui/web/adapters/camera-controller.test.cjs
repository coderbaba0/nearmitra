'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const Controller=require('./camera-controller.js'),Schema=require('../framework/schema/contracts.js');

function state(){return {
 local_device:{id:'PRIVATE_LOCAL_DEVICE_ID',name:'Fixture Windows PC',platform:'Windows',ip:'192.0.2.1'},
 peers:[
  {id:'PRIVATE_PHONE_ID',internet_device_id:'PRIVATE_PHONE_CLAIM',ip:'192.0.2.11',name:'Fixture Phone Alpha',platform:'Android',avatar_emoji:'🎯',is_online:true},
  {id:'PRIVATE_LAPTOP_ID',ip:'192.0.2.12',name:'Fixture Laptop Beta',platform:'Windows',is_online:true}
 ],
 cctv:{active:false,is_recording:false,torch_on:false,selected_filter:'Normal Feed',fps:98765,resolution:'PRIVATE_UNVERIFIED_RESOLUTION',frame_url:'https://private.invalid/live',recording_path:'C:/PRIVATE_CAPTURE_STORAGE/video.mp4',recordings:89,storage_bytes:987654321}
};}
function fixture(options={}){
 let subscriber=null,lastSubscriber=null,subscribes=0,unsubscribes=0;
 const changes=[],navigations=[],abort=new AbortController();
 const api=Controller.create({subscribeState:fn=>{assert.equal(subscriber,null,'one parent state subscriber');subscriber=lastSubscriber=fn;subscribes++;return ()=>{assert.equal(subscriber,fn);subscriber=null;unsubscribes++;};},onChange:value=>changes.push(value),onNavigate:async intent=>{navigations.push(intent);return options.navigate?.(intent);},signal:abort.signal});
 const raw=state();
 return {api,raw,changes,navigations,abort,get subscribes(){return subscribes;},get unsubscribes(){return unsubscribes;},get subscribed(){return !!subscriber;},async observe(value=raw,meta={status:'ok'}){assert.ok(subscriber);await subscriber(value,meta);},async late(value=raw,meta={status:'ok'}){assert.ok(lastSubscriber);await lastSubscriber(value,meta);},source(name='Fixture Phone Alpha'){const value=api.getSnapshot().sources.find(item=>item.name===name);assert.ok(value,'reported source exists: '+name);return value;},select(name){const value=this.source(name);assert.equal(api.selectSource(value.id),true);return value.id;}};
}
const run=(f,control,sourceId=f.api.getSnapshot().selectedId)=>f.api.actions.dispatch('ui.camera.controls',{control,sourceId});

test('construction is inert and activation reuses one parent-owned subscriber',async()=>{
 const f=fixture();assert.equal(f.subscribed,false);assert.equal(f.subscribes,0);assert.equal(f.navigations.length,0);assert.equal((await run(f,'camera','camera-source-1')).status,'denied');
 assert.equal(f.api.activate(),true);assert.equal(f.api.activate(),false);assert.equal(f.subscribes,1);await f.observe();assert.equal(f.navigations.length,0);assert.equal(f.api.getSnapshot().connected,true);
 f.api.deactivate();assert.equal(f.unsubscribes,1);const changes=f.changes.length;await f.late({...f.raw,cctv:{active:true}});assert.equal(f.changes.length,changes);assert.equal((await run(f,'camera')).status,'denied');f.api.dispose();assert.equal(f.unsubscribes,1);
});

test('saved presentation is detached and excludes addresses, raw identity, paths, URLs and decorative metrics',async()=>{
 const f=fixture();f.api.activate();await f.observe();const model=f.api.getSnapshot(),serialized=JSON.stringify(model);assert.ok(Object.isFrozen(model));assert.ok(Object.isFrozen(model.sources));assert.ok(model.sources.length>=3);
 for(const value of ['PRIVATE_LOCAL_DEVICE_ID','PRIVATE_PHONE_ID','PRIVATE_PHONE_CLAIM','PRIVATE_LAPTOP_ID','192.0.2.11','192.0.2.12','https://private.invalid/live','PRIVATE_CAPTURE_STORAGE','PRIVATE_UNVERIFIED_RESOLUTION','987654321','98765'])assert.equal(serialized.includes(value),false,'no private or unverified projection: '+value);
 for(const item of model.sources)assert.match(item.id,/^camera-source-[1-9][0-9]*$/);
 f.raw.peers[0].name='Changed outside the accepted projection';assert.equal(model.sources.find(item=>item.name==='Fixture Phone Alpha')?.name,'Fixture Phone Alpha');assert.equal(f.navigations.length,0);f.api.dispose();
});

test('local controls open an explicit existing camera handoff without selecting a remote peer',async()=>{
 const f=fixture();f.api.activate();await f.observe();f.select('Fixture Windows PC');assert.equal((await run(f,'camera')).status,'ok');assert.deepEqual(f.navigations,[{page:'camera',focus:'camera',selection:null}]);f.api.dispose();
});

test('selected camera controls preserve the exact declared Nearby peer and address through visible navigation',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha');for(const control of ['camera','snapshot','record','settings'])assert.equal((await run(f,control,id)).status,'ok');assert.equal(f.navigations.length,4);
 for(const [index,intent] of f.navigations.entries()){assert.equal(intent.page,'camera');assert.equal(intent.focus,['camera','snapshot','record','camera-settings'][index]);assert.deepEqual(intent.selection,{id:'PRIVATE_PHONE_ID',ip:'192.0.2.11',name:'Fixture Phone Alpha',kind:'nearby'});}
 f.raw.peers[0].ip='192.0.2.99';assert.equal(f.navigations[0].selection.ip,'192.0.2.11');f.api.dispose();
});

test('screen sharing opens the existing call screen controls and recordings use the fixed original selector',async()=>{
 const f=fixture();f.api.activate();await f.observe();f.select('Fixture Phone Alpha');assert.equal((await run(f,'screen')).status,'ok');assert.deepEqual(f.navigations[0],{page:'audio',focus:'screen',selection:{id:'PRIVATE_PHONE_ID',ip:'192.0.2.11',name:'Fixture Phone Alpha',kind:'nearby'}});
 assert.equal((await run(f,'recordings')).status,'ok');assert.equal(f.navigations[1].page,'camera');assert.equal(f.navigations[1].focus,'recordings');f.api.dispose();
});

test('same-address replacement cannot adopt a retired source control or redirect its captured handoff',async()=>{
 const f=fixture();f.api.activate();await f.observe();const old=f.select('Fixture Phone Alpha');f.raw.peers[0]={...f.raw.peers[0],id:'PRIVATE_REPLACEMENT_ID',internet_device_id:'PRIVATE_REPLACEMENT_CLAIM',name:'Fixture replacement'};await f.observe();
 assert.notEqual((await run(f,'camera',old)).status,'ok');assert.equal(f.navigations.length,0);const replacement=f.source('Fixture replacement');assert.notEqual(replacement.id,old);assert.equal(f.api.selectSource(replacement.id),true);assert.equal((await run(f,'camera',replacement.id)).status,'ok');assert.equal(f.navigations[0].selection.id,'PRIVATE_REPLACEMENT_ID');f.api.dispose();
});

test('offline or expired local access blocks selected controls without a request or automatic fallback',async()=>{
 const f=fixture();f.api.activate();await f.observe();const selected=f.select('Fixture Phone Alpha');f.raw.peers[0].is_online=false;await f.observe();assert.notEqual((await run(f,'camera',selected)).status,'ok');assert.equal(f.navigations.length,0);
 await f.observe(f.raw,{status:'denied'});assert.equal(f.api.getSnapshot().connected,false);assert.notEqual((await run(f,'screen',selected)).status,'ok');assert.equal(f.navigations.length,0);f.api.dispose();
});

test('unsupported broadcast/link and arbitrary action payloads cannot name executable code or a URL',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha');assert.equal(f.api.actions.known('ui.camera.controls'),true);assert.equal(f.api.actions.known('ui.camera.execute'),false);
 for(const control of ['broadcast','link','https://private.invalid/live','toggleHostCameraStream'])assert.notEqual((await run(f,control,id)).status,'ok');
 for(const input of [{control:'camera',sourceId:id,url:'https://private.invalid/live'},{control:'camera',sourceId:id,handler:'toggleHostCameraStream'},{control:'camera',sourceId:'PRIVATE_PHONE_ID'},{control:'camera',sourceId:'camera-source-99999'}])assert.notEqual((await f.api.actions.dispatch('ui.camera.controls',input)).status,'ok');
 let getterReads=0;const poison={sourceId:id};Object.defineProperty(poison,'control',{enumerable:true,get(){getterReads++;return 'camera';}});assert.notEqual((await f.api.actions.dispatch('ui.camera.controls',poison)).status,'ok');assert.equal(getterReads,0);assert.equal(f.navigations.length,0);f.api.dispose();
});

test('deactivation and abort dispose one subscription and fence retained controls',async()=>{
 const f=fixture();f.api.activate();await f.observe();const selected=f.select('Fixture Phone Alpha');f.abort.abort();assert.equal(f.subscribed,false);assert.equal(f.unsubscribes,1);assert.notEqual((await run(f,'camera',selected)).status,'ok');assert.equal(f.api.activate(),false);f.api.dispose();assert.equal(f.unsubscribes,1);assert.equal(f.navigations.length,0);
});


test('filter, search, grid and sharing presentation state stay passive and reject executable layout values',async()=>{
 const f=fixture();f.api.activate();await f.observe();const selected=f.api.getSnapshot().selectedId;
 for(const tab of ['live','screen','multi','recordings','snapshots','settings']){f.api.setTab(tab);assert.equal(f.api.getSnapshot().tab,tab);}
 for(const filter of ['all','online','local']){f.api.setFilter(filter);assert.equal(f.api.getSnapshot().filter,filter);}
 f.api.setFilter('all');f.api.setQuery('Fixture Phone');assert.equal(f.api.getSnapshot().query,'Fixture Phone');assert.equal(f.api.getSnapshot().selectedId,selected);
 for(const grid of ['2x2','3x3','1+3','1+4']){f.api.setGrid(grid);assert.equal(f.api.getSnapshot().grid,grid);}
 for(const source of ['this-pc','device','window']){f.api.setSharingSource(source);assert.equal(f.api.getSnapshot().sharingSource,source);}
 const previous=f.api.getSnapshot();f.api.setTab('javascript:execute');f.api.setGrid('url(https://private.invalid)');f.api.setSharingSource('captureNow');const next=f.api.getSnapshot();assert.equal(next.tab,previous.tab);assert.equal(next.grid,previous.grid);assert.equal(next.sharingSource,previous.sharingSource);assert.equal(f.navigations.length,0);f.api.dispose();
});

test('equivalent accepted claims retain opaque source IDs across discovery reorder',async()=>{
 const f=fixture();f.api.activate();await f.observe();const phone=f.source('Fixture Phone Alpha').id,laptop=f.source('Fixture Laptop Beta').id,order=f.api.getSnapshot().sources.map(item=>item.id);f.api.selectSource(phone);f.raw.peers.reverse();await f.observe();assert.deepEqual(f.api.getSnapshot().sources.map(item=>item.id),order);assert.equal(f.source('Fixture Phone Alpha').id,phone);assert.equal(f.source('Fixture Laptop Beta').id,laptop);assert.equal(f.api.getSnapshot().selectedId,phone);f.api.dispose();
});


test('an explicit pending handoff retains its captured target without issuing network or media requests',async()=>{
 const originalFetch=globalThis.fetch;let fetchCalls=0,complete;globalThis.fetch=async()=>{fetchCalls++;throw Error('No adapter network requests');};
 const f=fixture({navigate:()=>new Promise(resolve=>{complete=resolve;})});
 try{
  f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha'),flight=run(f,'camera',id);await Promise.resolve();assert.equal(f.navigations.length,1);assert.ok(Object.isFrozen(f.navigations[0].selection));
  f.raw.peers[0]={...f.raw.peers[0],id:'PRIVATE_REPLACEMENT_ID',internet_device_id:'PRIVATE_REPLACEMENT_CLAIM'};await f.observe();assert.equal(f.navigations[0].selection.id,'PRIVATE_PHONE_ID');assert.equal(f.navigations[0].selection.ip,'192.0.2.11');assert.notEqual((await run(f,'camera',id)).status,'ok');assert.equal(f.navigations.length,1);assert.equal(fetchCalls,0);complete();await flight;
 }finally{complete?.();f.api.dispose();globalThis.fetch=originalFetch;}
});


test('a full256-peer feed stays within the presentation budget and omits hidden raw fields',async()=>{
 const f=fixture();f.raw.peers=Array.from({length:256},(_,index)=>({id:'PRIVATE_BOUNDED_ID_'+index,internet_device_id:'PRIVATE_BOUNDED_CLAIM_'+index,name:'Fixture camera peer '+index+' '.repeat(100),ip:'198.51.'+Math.floor(index/250)+'.'+(index%250+1),platform:index%2?'Android':'Windows',is_online:true,avatar_emoji:'??',frame_url:'https://PRIVATE_BOUNDED.invalid/'+index,session_token:'PRIVATE_BOUNDED_TOKEN_'+index}));f.api.activate();await f.observe();const model=f.api.getSnapshot();assert.equal(model.connected,true);assert.equal(model.sources.length,24);assert.ok(model.sources.some(item=>item.id===model.selectedId));
 const safe=Schema.data({snapshot:model});assert.ok(Object.isFrozen(safe));assert.equal(safe.snapshot.sources.length,24);const encoded=JSON.stringify(safe);for(const forbidden of ['PRIVATE_BOUNDED','198.51.','session_token','frame_url','peer_id','peer_ip'])assert.equal(encoded.includes(forbidden),false,forbidden);assert.equal(f.navigations.length,0);
 const order=model.sources.map(item=>item.id);f.raw.peers.reverse();await f.observe();assert.deepEqual(f.api.getSnapshot().sources.map(item=>item.id),order);assert.doesNotThrow(()=>Schema.data(f.api.getSnapshot()));f.api.dispose();
});

test('the real parent feed denied and disconnected booleans immediately remove action admission',async()=>{
 for(const meta of [{denied:true},{connected:false}]){const f=fixture();f.api.activate();await f.observe();const selected=f.select('Fixture Phone Alpha');await f.observe(f.raw,meta);const model=f.api.getSnapshot();assert.equal(model.connected,false);assert.equal(model.owner.known,false);assert.notEqual((await run(f,'camera',selected)).status,'ok');assert.equal(f.navigations.length,0);assert.doesNotThrow(()=>Schema.data(model));f.api.dispose();}
});


test('a deferred exact Home target beyond the first24 cards is retained in the bounded projection',async()=>{
 const f=fixture();f.raw.peers=Array.from({length:30},(_,index)=>({id:'PRIVATE_HOME_PEER_'+index,name:'Fixture target '+index,ip:'198.51.100.'+(index+1),platform:'Android',is_online:true}));const target=f.raw.peers[29];assert.equal(f.api.selectTarget({id:target.id,ip:target.ip,name:target.name,kind:'nearby'}),false);f.api.activate();await f.observe();const model=f.api.getSnapshot();assert.equal(model.sources.length,24);assert.equal(model.selected?.name,target.name);assert.ok(model.sources.some(row=>row.id===model.selectedId));assert.equal((await run(f,'camera')).status,'ok');assert.equal(f.navigations[0].selection.id,target.id);f.api.dispose();
});
