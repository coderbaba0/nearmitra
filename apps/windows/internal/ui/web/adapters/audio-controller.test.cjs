'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const Controller=require('./audio-controller.js'),Schema=require('../framework/schema/contracts.js');

const NOW=Date.parse('2026-12-16T12:00:00Z');
function state(){return {
 local_device:{id:'PRIVATE_AUDIO_LOCAL_ID',name:'Fixture Windows PC',platform:'Windows',ip:'192.0.2.1'},
 peers:[
  {id:'PRIVATE_AUDIO_PHONE_ID',internet_device_id:'PRIVATE_AUDIO_PHONE_CLAIM',ip:'192.0.2.11',name:'Fixture Phone Alpha',platform:'Android',avatar_emoji:'\u{1f3af}',is_online:true},
  {id:'PRIVATE_AUDIO_LAPTOP_ID',ip:'192.0.2.12',name:'Fixture Laptop Beta',platform:'Windows',is_online:true}
 ],
 voice:{active:true,ptt:false,muted:false,is_video:false,peer_name:'Fixture Phone Alpha',peer_ip:'192.0.2.11',ringing:false,duration:'PRIVATE_SAMPLE_DURATION',latency:87654,levels:[89,100],secure_e2e:true,recordings:77777,group_rooms:99999,stream_url:'https://PRIVATE_AUDIO.invalid/stream'},
 call_history:[{name:'PRIVATE_SAMPLE_CALL',duration:87654}]
};}
function audioObservation(){return {version:1,available:true,active:true,observed_at:new Date(NOW).toISOString(),session:{endpoint_id:'PRIVATE_AUDIO_ENDPOINT_ID',started_at:'2026-12-16T11:59:00Z',activity:'quiet',latest_transition_at:'2026-12-16T11:59:30Z'}};}
function fixture(options={}){
 let subscriber=null,lastSubscriber=null,subscribes=0,unsubscribes=0;
 const raw=state(),changes=[],navigations=[],requests=[],abort=new AbortController();
 const api=Controller.create({fetch:async(url,init={})=>{requests.push({url,init});return options.fetch?options.fetch(url,init):new Response(JSON.stringify({devices:[{id:'PRIVATE_AUDIO_RENDER_ID',name:'Fixture Windows output',is_default:true}]}),{status:200,headers:{'Content-Type':'application/json'}});},subscribeState:fn=>{assert.equal(subscriber,null,'one parent-owned audio subscriber');subscriber=lastSubscriber=fn;subscribes++;return ()=>{assert.equal(subscriber,fn);subscriber=null;unsubscribes++;};},onChange:value=>changes.push(value),onNavigate:async intent=>{navigations.push(intent);return options.navigate?.(intent);},signal:abort.signal,now:()=>NOW});
 return {api,raw,changes,navigations,requests,abort,get subscribes(){return subscribes;},get unsubscribes(){return unsubscribes;},get subscribed(){return !!subscriber;},async observe(value=raw,meta={connected:true,denied:false}){assert.ok(subscriber);await subscriber(value,meta);},async late(value=raw,meta={connected:true,denied:false}){assert.ok(lastSubscriber);await lastSubscriber(value,meta);},source(name='Fixture Phone Alpha'){const value=api.getSnapshot().sources.find(item=>item.name===name);assert.ok(value,'reported audio control source exists: '+name);return value;},select(name){const value=this.source(name);assert.equal(api.selectSource(value.id),true);return value.id;}};
}
const run=(f,control,sourceId=f.api.getSnapshot().selectedId)=>f.api.actions.dispatch('ui.audio.controls',{control,sourceId});
const refresh=f=>f.api.actions.dispatch('ui.audio.devices.refresh',{});
const settle=()=>new Promise(resolve=>setImmediate(resolve));

test('Audio construction and page activation are passive and reuse exactly one parent subscriber',async()=>{
 const f=fixture();assert.equal(f.subscribes,0);assert.equal(f.requests.length,0);assert.equal((await run(f,'call','audio-source-1')).status,'denied');assert.equal(f.api.activate(),true);assert.equal(f.api.activate(),false);assert.equal(f.subscribes,1);await f.observe();assert.equal(f.api.getSnapshot().connected,true);assert.equal(f.requests.length,0);assert.equal(f.navigations.length,0);
 f.api.deactivate();assert.equal(f.unsubscribes,1);const n=f.changes.length;await f.late();assert.equal(f.changes.length,n);assert.notEqual((await run(f,'call')).status,'ok');f.api.dispose();assert.equal(f.unsubscribes,1);
});

test('Audio model is detached and omits private identities, routes, sample history and fabricated quality',async()=>{
 const f=fixture();f.api.activate();await f.observe();const model=f.api.getSnapshot(),encoded=JSON.stringify(model);assert.ok(Object.isFrozen(model));assert.ok(Object.isFrozen(model.sources));
 for(const value of ['PRIVATE_AUDIO','PRIVATE_SAMPLE','192.0.2.','87654','77777','99999','secure_e2e','stream_url','peer_ip'])assert.equal(encoded.includes(value),false,value);
 for(const source of model.sources)assert.match(source.id,/^audio-source-[1-9][0-9]*$/);f.raw.peers[0].name='Mutation outside accepted projection';assert.equal(model.sources.find(item=>item.name==='Fixture Phone Alpha')?.name,'Fixture Phone Alpha');assert.doesNotThrow(()=>Schema.data(model));assert.equal(f.requests.length,0);f.api.dispose();
});

test('Audio control navigation captures only the exact selected Nearby target and fixed focus vocabulary',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha'),pairs=[['call','call'],['video','video-call'],['microphone','local-mic'],['phone-mic','phone-mic'],['pc-audio','pc-audio'],['output','audio-output'],['screen','screen'],['workflow','audio-workflow'],['settings','audio-settings'],['history','call-history'],['mute','call-mute'],['camera','call-camera'],['speaker','call-speaker'],['end','call-end']];
 for(const [control,focus]of pairs){assert.equal((await run(f,control,id)).status,'ok',control);const intent=f.navigations.at(-1);const targetControls=['call','video','phone-mic','pc-audio'];assert.deepEqual(intent,{page:'audio',focus,selection:targetControls.includes(control)?{id:'PRIVATE_AUDIO_PHONE_ID',ip:'192.0.2.11',name:'Fixture Phone Alpha',kind:'nearby'}:null});assert.ok(Object.isFrozen(intent));if(intent.selection)assert.ok(Object.isFrozen(intent.selection));}
 f.raw.peers[0].ip='192.0.2.99';assert.equal(f.navigations[0].selection.ip,'192.0.2.11');assert.equal(f.requests.length,0);f.api.dispose();
});

test('Existing-call and local controls never reselect a different device when its current owner differs',async()=>{
 const f=fixture();f.raw.voice.peer_name='Fixture Laptop Beta';f.raw.voice.peer_ip='192.0.2.12';f.api.activate();await f.observe();f.select('Fixture Phone Alpha');for(const control of ['screen','mute','camera','speaker','end','history','microphone','output','workflow','settings']){assert.equal((await run(f,control)).status,'ok',control);assert.equal(f.navigations.at(-1).selection,null,control+' preserves existing/local owner');}assert.equal(f.api.getSnapshot().call.peerName,'Fixture Laptop Beta');assert.equal(f.requests.length,0);f.api.dispose();
});

test('Local microphone and output controls open the original local flow without adopting a remote target',async()=>{
 const f=fixture();f.api.activate();await f.observe();f.select('Fixture Windows PC');for(const control of ['microphone','output','settings'])assert.equal((await run(f,control)).status,'ok');assert.ok(f.navigations.every(intent=>intent.page==='audio'&&intent.selection===null));assert.equal(f.requests.length,0);f.api.dispose();
});

test('Unimplemented group, join, schedule, recording and broadcast cannot manufacture an operation',async()=>{
 const f=fixture();f.api.activate();await f.observe();f.select('Fixture Phone Alpha');for(const control of ['join','schedule','record','broadcast','group'])assert.equal((await run(f,control)).status,'planned',control);assert.equal(f.navigations.length,0);assert.equal(f.requests.length,0);f.api.dispose();
});

test('A reused address or changed declared identity cannot retarget an old Audio button',async()=>{
 const f=fixture();f.api.activate();await f.observe();const old=f.select('Fixture Phone Alpha');f.raw.peers[0]={...f.raw.peers[0],id:'PRIVATE_AUDIO_REPLACEMENT_ID',internet_device_id:'PRIVATE_AUDIO_REPLACEMENT_CLAIM',name:'Fixture replacement'};await f.observe();assert.notEqual((await run(f,'call',old)).status,'ok');assert.equal(f.navigations.length,0);const replacement=f.source('Fixture replacement');assert.notEqual(replacement.id,old);f.api.selectSource(replacement.id);assert.equal((await run(f,'video')).status,'ok');assert.equal(f.navigations[0].selection.id,'PRIVATE_AUDIO_REPLACEMENT_ID');f.api.dispose();
});

test('Offline, denied and disconnected observations close action admission without automatic fallback',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha');f.raw.peers[0].is_online=false;await f.observe();assert.notEqual((await run(f,'call',id)).status,'ok');assert.equal(f.navigations.length,0);
 for(const meta of [{denied:true},{connected:false}]){await f.observe(f.raw,meta);assert.equal(f.api.getSnapshot().connected,false);assert.notEqual((await run(f,'end',id)).status,'ok');assert.notEqual((await refresh(f)).status,'ok');}
 assert.equal(f.requests.length,0);f.api.dispose();
});

test('Action payloads reject unknown fields, URLs, raw IDs and accessors without reading executable values',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha');assert.equal(f.api.actions.known('ui.audio.controls'),true);assert.equal(f.api.actions.known('ui.audio.devices.refresh'),true);assert.equal(f.api.actions.known('ui.audio.execute'),false);
 for(const input of [{control:'call',sourceId:id,url:'/api/call/invite'},{control:'call',sourceId:id,handler:'startCallWithPeer'},{control:'https://private.invalid',sourceId:id},{control:'call',sourceId:'PRIVATE_AUDIO_PHONE_ID'}])assert.notEqual((await f.api.actions.dispatch('ui.audio.controls',input)).status,'ok');
 let reads=0;const poison={sourceId:id};Object.defineProperty(poison,'control',{enumerable:true,get(){reads++;return 'call';}});assert.notEqual((await f.api.actions.dispatch('ui.audio.controls',poison)).status,'ok');assert.equal(reads,0);assert.notEqual((await f.api.actions.dispatch('ui.audio.devices.refresh',{url:'https://private.invalid'})).status,'ok');assert.equal(f.navigations.length,0);assert.equal(f.requests.length,0);f.api.dispose();
});

test('Audio tabs, cached filtering and search never enumerate devices, capture or signal',async()=>{
 const f=fixture();f.api.activate();await f.observe();const selected=f.api.getSnapshot().selectedId;for(const tab of ['calls','routing','group','history','recordings','settings']){f.api.setTab(tab);assert.equal(f.api.getSnapshot().tab,tab);}for(const filter of ['all','online','local']){f.api.setFilter(filter);assert.equal(f.api.getSnapshot().filter,filter);}f.api.setFilter('all');f.api.setQuery('Fixture Phone');assert.equal(f.api.getSnapshot().query,'Fixture Phone');assert.equal(f.api.getSnapshot().selectedId,selected);const previous=f.api.getSnapshot().tab;f.api.setTab('javascript:run');assert.equal(f.api.getSnapshot().tab,previous);assert.equal(f.requests.length,0);assert.equal(f.navigations.length,0);f.api.dispose();
});

test('Source order is stable and a deferred Home target beyond the24-card bound stays actionable',async()=>{
 const f=fixture();f.raw.peers=Array.from({length:256},(_,i)=>({id:'PRIVATE_AUDIO_BOUNDED_'+i,internet_device_id:'PRIVATE_AUDIO_CLAIM_'+i,name:'Fixture audio peer '+i,ip:'198.51.'+Math.floor(i/250)+'.'+(i%250+1),platform:'Android',is_online:true}));const target=f.raw.peers[255];f.api.selectTarget({id:target.id,ip:target.ip,name:target.name,kind:'nearby'});f.api.activate();await f.observe();const before=f.api.getSnapshot();assert.equal(before.sources.length,24);assert.equal(before.selected?.name,target.name);assert.ok(before.sources.some(item=>item.id===before.selectedId));assert.doesNotThrow(()=>Schema.data(before));assert.equal((await run(f,'call')).status,'ok');assert.equal(f.navigations[0].selection.id,target.id);
 f.raw.peers.reverse();await f.observe();assert.deepEqual(f.api.getSnapshot().sources.map(item=>item.id),before.sources.map(item=>item.id));assert.equal(JSON.stringify(f.api.getSnapshot()).includes('PRIVATE_AUDIO'),false);f.api.dispose();
});

test('Only measured Workspace audio observations supply scoped WASAPI activity and never expose endpoint IDs',async()=>{
 const f=fixture();f.api.activate();await f.observe();assert.equal(f.api.getSnapshot().audio.state,'unknown');await f.observe(f.raw,{connected:true,audioObservation:audioObservation()});let model=f.api.getSnapshot();assert.equal(model.audio.available,true);assert.equal(model.audio.active,true);assert.equal(model.audio.state,'quiet');assert.equal(JSON.stringify(model).includes('PRIVATE_AUDIO_ENDPOINT_ID'),false);
 const observed=audioObservation();observed.session.activity='active';await f.observe(f.raw,{connected:true,audioObservation:observed});assert.equal(f.api.getSnapshot().audio.state,'active');observed.active=false;delete observed.session;await f.observe(f.raw,{connected:true,audioObservation:observed});assert.equal(f.api.getSnapshot().audio.state,'idle');assert.equal(f.requests.length,0);f.api.dispose();
});

test('Call owner scalars are distinct from transport/media readiness and getter-bearing metadata stays inert',async()=>{
 const f=fixture();f.api.activate();await f.observe();const model=f.api.getSnapshot();assert.equal(model.call.known,true);assert.equal(model.call.active,true);assert.equal(model.call.peerName,'Fixture Phone Alpha');assert.equal(model.call.video,false);assert.equal(model.call.muted,false);let reads=0;const bad={...f.raw,voice:{...f.raw.voice}};Object.defineProperty(bad.voice,'active',{enumerable:true,get(){reads++;return true;}});await f.observe(bad);assert.equal(reads,0);assert.equal(f.api.getSnapshot().call.known,false);f.api.dispose();
});

test('Refresh outputs is one explicit authenticated-metadata request with a closed, private projection',async()=>{
 const f=fixture();f.api.activate();await f.observe();assert.equal(f.requests.length,0);assert.equal((await refresh(f)).status,'ok');assert.equal(f.requests.length,1);assert.equal(f.requests[0].url,'/api/audio/devices');assert.ok(!f.requests[0].init.method||f.requests[0].init.method==='GET');const model=f.api.getSnapshot();assert.equal(model.devices.items.length,1);assert.equal(model.devices.items[0].name,'Fixture Windows output');assert.equal(model.devices.items[0].isDefault,true);assert.notEqual(model.devices.items[0].id,'PRIVATE_AUDIO_RENDER_ID');assert.equal(JSON.stringify(model).includes('PRIVATE_AUDIO_RENDER_ID'),false);assert.doesNotThrow(()=>Schema.data(model));f.api.dispose();
});

test('A held output-response body retains pending ownership and late data cannot reactivate a disposed view',async()=>{
 let body;const stream=new ReadableStream({start(value){body=value;}}),f=fixture({fetch:async()=>new Response(stream,{status:200})});f.api.activate();await f.observe();const flight=refresh(f);await settle();assert.equal(f.requests.length,1);assert.equal(f.api.getSnapshot().pending,true);assert.notEqual((await refresh(f)).status,'ok');f.api.deactivate();const changes=f.changes.length;assert.equal(f.api.actions.pending,1);body.enqueue(new TextEncoder().encode(JSON.stringify({devices:[{id:'PRIVATE_AUDIO_LATE_ID',name:'Late fixture output',is_default:true}]})));body.close();await flight;assert.equal(f.api.actions.pending,0);assert.ok(f.changes.length<=changes+1,'only pending-retirement notification may follow deactivation');assert.equal(f.api.getSnapshot().connected,false);assert.equal(f.api.getSnapshot().pending,false);assert.equal(JSON.stringify(f.api.getSnapshot()).includes('Late fixture output'),false);f.api.dispose();
});

test('Expired output refresh cancels the error body, fails closed and never retries or displays raw details',async()=>{
 let cancelled=0;const stream=new ReadableStream({cancel(){cancelled++;}}),f=fixture({fetch:async()=>new Response(stream,{status:401})});f.api.activate();await f.observe();assert.notEqual((await refresh(f)).status,'ok');assert.equal(cancelled,1);assert.equal(f.api.getSnapshot().connected,false);assert.equal(f.requests.length,1);assert.notEqual((await refresh(f)).status,'ok');assert.equal(f.requests.length,1);assert.equal(f.navigations.length,0);f.api.dispose();
});

test('Abort and disposal unsubscribe once and leave no retained Audio control capable of navigation',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha');f.abort.abort();assert.equal(f.unsubscribes,1);assert.equal(f.subscribed,false);assert.notEqual((await run(f,'call',id)).status,'ok');assert.equal(f.api.activate(),false);const count=f.changes.length;await f.late();assert.equal(f.changes.length,count);f.api.dispose();assert.equal(f.unsubscribes,1);assert.equal(f.requests.length,0);assert.equal(f.navigations.length,0);
});

test('Pending explicit navigation retains its exact captured target without an implicit device request',async()=>{
 let complete;const f=fixture({navigate:()=>new Promise(resolve=>{complete=resolve;})});try{f.api.activate();await f.observe();const id=f.select('Fixture Phone Alpha'),flight=run(f,'phone-mic',id);await settle();assert.equal(f.navigations.length,1);assert.ok(Object.isFrozen(f.navigations[0].selection));f.raw.peers[0]={...f.raw.peers[0],id:'PRIVATE_AUDIO_REPLACEMENT_ID',internet_device_id:'PRIVATE_AUDIO_REPLACEMENT_CLAIM'};await f.observe();assert.equal(f.navigations[0].selection.id,'PRIVATE_AUDIO_PHONE_ID');assert.notEqual((await run(f,'call',id)).status,'ok');assert.equal(f.requests.length,0);complete();await flight;}finally{complete?.();f.api.dispose();}
});


test('Malformed, stale and future audio metadata never become a live activity claim',async()=>{
 const f=fixture();f.api.activate();for(const bad of [{...audioObservation(),observed_at:new Date(NOW-30001).toISOString()},{...audioObservation(),observed_at:new Date(NOW+1000).toISOString()},{...audioObservation(),version:2},{...audioObservation(),session:null}]){await f.observe(f.raw,{connected:true,audioObservation:bad});assert.equal(f.api.getSnapshot().audio.state,'unknown');}f.api.dispose();
});

test('Native output enumeration is bounded and cannot leak an oversized response or native error detail',async()=>{
 let cancelled=0;const bytes=new TextEncoder().encode(JSON.stringify({devices:[{id:'PRIVATE_OVERSIZE_OUTPUT',name:'PRIVATE_OUTPUT_DETAIL'.repeat(20000),is_default:true}]}));const stream=new ReadableStream({start(c){c.enqueue(bytes);},cancel(){cancelled++;}}),f=fixture({fetch:async()=>new Response(stream,{status:200})});f.api.activate();await f.observe();assert.notEqual((await refresh(f)).status,'ok');assert.equal(cancelled,1);assert.equal(f.api.getSnapshot().devices.items.length,0);assert.equal(JSON.stringify(f.api.getSnapshot()).includes('PRIVATE_OUTPUT_DETAIL'),false);assert.equal(f.api.actions.pending,0);f.api.dispose();
});


test('Existing-owner and local controls accept a null target after selected device retirement without retargeting',async()=>{
 const f=fixture();f.api.activate();await f.observe();f.select('Fixture Phone Alpha');f.raw.peers=[];await f.observe();for(const control of ['mute','camera','speaker','end','screen','history','microphone','output','workflow','settings']){assert.equal((await run(f,control,null)).status,'ok',control);assert.equal(f.navigations.at(-1).selection,null);}for(const control of ['call','video','phone-mic','pc-audio'])assert.notEqual((await run(f,control,null)).status,'ok');assert.equal(f.requests.length,0);f.api.dispose();
});

test('Reported inactive call controls cannot pretend to mutate a call, while screen sharing setup remains reachable',async()=>{
 const f=fixture();f.raw.voice.active=false;f.raw.voice.ringing=false;f.api.activate();await f.observe();for(const control of ['mute','camera','speaker','end'])assert.notEqual((await run(f,control,null)).status,'ok',control);assert.equal(f.navigations.length,0);assert.equal((await run(f,'screen',null)).status,'ok');assert.equal(f.navigations.at(-1).focus,'screen');assert.equal(f.navigations.at(-1).selection,null);assert.equal(f.requests.length,0);f.api.dispose();
});
