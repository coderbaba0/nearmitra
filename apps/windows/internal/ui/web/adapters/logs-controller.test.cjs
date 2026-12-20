'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const Controller=require('./logs-controller.js'),Schema=require('../framework/schema/contracts.js');
const NOW=Date.parse('2026-12-18T09:00:00Z'),tick=()=>new Promise(resolve=>setImmediate(resolve));
function fixture(custom){
  let sequence=1,clock=NOW,listener,refreshResult={status:'ok'},navResult={status:'ok'};
  let raw={logs:['[08:59:01] [CHAT] Incoming message saved.','[08:59:02] [WARN] PRIVATE_URL http://127.0.0.1:9999/PRIVATE_TOKEN','[08:59:03] [DEVICE CHECK] {"private":"PRIVATE_PAYLOAD"}'],voice:{active:false,ringing:false},cctv:{active:false},transfers:[],ai:{last_query:'PRIVATE_MESSAGE'},settings:{save_dir:'C:\\PRIVATE_DIRECTORY'}};
  let meta={connected:true,denied:false,stateRequestSequence:sequence,home:{metrics:{cpu:{value:0,state:'active',observedAt:new Date(NOW).toISOString()},ram:{value:41,state:'active',observedAt:new Date(NOW).toISOString()},storage:{value:82,state:'active',observedAt:new Date(NOW).toISOString()}}}};
  const requests=[],changes=[],navigations=[],listeners=new Set(),lifetime=new AbortController();let refreshes=0;
  const api=Controller.create({fetch:async(route,init)=>{requests.push({route,...init});return await custom?.(route,init)||new Response('',{status:200});},subscribeState(fn){listener=fn;listeners.add(fn);fn(raw,meta);return()=>listeners.delete(fn);},onChange:value=>changes.push(value),onNavigate:async destination=>{navigations.push(destination);return navResult;},onRefresh:async()=>{refreshes++;return typeof refreshResult==='function'?await refreshResult():refreshResult;},getStateRequestSequence:()=>sequence,signal:lifetime.signal,now:()=>clock});
  return {api,requests,changes,navigations,listeners,lifetime,start(){api.activate();},observe(next=raw,nextMeta={...meta,stateRequestSequence:sequence}){raw=next;meta=nextMeta;for(const fn of [...listeners])fn(raw,meta);},get raw(){return raw;},get meta(){return meta;},setRefresh(value){refreshResult=value;},setNavigate(value){navResult=value;},beginRead(){return ++sequence;},advance(ms){clock+=ms;},get refreshes(){return refreshes;},dispose(){api.dispose();}};
}
const act=(f,id,input={},options)=>f.api.actions.dispatch('ui.logs.'+id,input,options);

test('construction and activation reuse exactly one existing feed with no HTTP, polling or implicit tests',()=>{
 const f=fixture();try{assert.equal(f.requests.length,0);assert.equal(f.listeners.size,0);assert.equal(f.api.getSnapshot().state,'offline');f.start();assert.equal(f.listeners.size,1);assert.equal(f.requests.length,0);assert.equal(f.refreshes,0);assert.equal(f.api.getSnapshot().total,3);assert.equal(f.api.activate(),false);assert.equal(f.listeners.size,1);}finally{f.dispose();}
});

test('all known activity families project fixed summaries and raw bodies, JSON, URLs, paths and keys never escape',()=>{
 const f=fixture();try{f.start();const prefixes=['CHAT','NEARBY','DEVICE CHECK','WORKFLOW','BOX CROSSING','AUDIO','CCTV','SNAPSHOT','CALL','SIGNAL','WARN','ERROR','SECURITY','PROFILE','FILES','TRANSFER','AI','HARDWARE','PRINT'];f.observe({...f.raw,logs:prefixes.map(prefix=>'[12:00:00] ['+prefix+'] PRIVATE_SECRET 192.168.0.9 C:\\PRIVATE_DIRECTORY http://PRIVATE_HOST/PRIVATE_KEY {"key":"PRIVATE"}')});const m=f.api.getSnapshot();assert.equal(m.total,prefixes.length);assert.equal(m.rows[0].message,'Chat activity');assert.equal(m.rows[2].message,'Resource check observation');assert.equal(m.rows[3].level,'unknown');assert.equal(m.rows.find(row=>row.source==='security').message,'Media permission preference activity');assert.doesNotMatch(JSON.stringify(m),/PRIVATE|192\.168|https?:|C:\\/);assert.doesNotThrow(()=>Schema.data(m));assert.ok(Object.isFrozen(m.rows[0]));}finally{f.dispose();}
});

test('unknown, non-string and oversized event rows remain truthful generic entries instead of invented detail or missing counts',()=>{
 const f=fixture();try{f.start();f.observe({...f.raw,logs:['PRIVATE_UNKNOWN',{get token(){throw Error('must not run');}},'x'.repeat(32769),42,null,'[99:99:99] [CHAT] PRIVATE']});const m=f.api.getSnapshot();assert.equal(m.total,6);assert.ok(m.rows.every(row=>row.message==='Runtime diagnostic event'&&row.level==='unknown'&&row.time===''));assert.equal(m.counts.unknown,6);assert.doesNotMatch(JSON.stringify(m),/PRIVATE|token|9999/);}finally{f.dispose();}
});

test('200 rows are accepted without accumulation; malformed or over-limit snapshots never become a larger log store',()=>{
 const f=fixture();try{f.start();const logs=Array.from({length:200},(_,i)=>'[08:00:00] [CHAT] PRIVATE_'+i);for(let i=0;i<10;i++)f.observe({...f.raw,logs});assert.equal(f.api.getSnapshot().total,200);assert.equal(f.api.getSnapshot().bufferedTotal,200);f.observe({...f.raw,logs:[...logs,'oversized']});assert.equal(f.api.getSnapshot().total,200);assert.equal(f.api.getSnapshot().logsCurrent,false);f.observe({...f.raw,logs:null});assert.equal(f.api.getSnapshot().total,0);assert.equal(f.api.getSnapshot().logsCurrent,true);}finally{f.dispose();}
});

test('accessor-bearing records and sparse/accessor arrays do not execute getters',()=>{
 let accessed=0;const f=fixture();try{f.start();const sparse=Array(2);sparse[0]='[CHAT]';f.observe({...f.raw,logs:sparse});assert.equal(f.api.getSnapshot().logsCurrent,false);const logs=['ok'];Object.defineProperty(logs,'0',{get(){accessed++;throw Error('unsafe');}});f.observe({...f.raw,logs});assert.equal(accessed,0);assert.equal(f.api.getSnapshot().logsCurrent,false);const raw={...f.raw};Object.defineProperty(raw,'logs',{get(){accessed++;throw Error('unsafe');},enumerable:true});f.observe(raw);assert.equal(accessed,0);assert.equal(f.api.getSnapshot().connected,false);}finally{f.dispose();}
});

test('filtering operates only on safe summaries and updates bounded displayed counts without backend calls',()=>{
 const f=fixture();try{f.start();assert.equal(f.api.setLevel('warn'),true);assert.equal(f.api.getSnapshot().filteredTotal,1);assert.equal(f.api.getSnapshot().total,3);assert.equal(f.api.setSource('chat'),true);assert.equal(f.api.getSnapshot().filteredTotal,0);f.api.resetFilters();f.api.setQuery('chat');assert.equal(f.api.getSnapshot().rows[0].message,'Incoming chat message saved');f.api.setQuery('PRIVATE_URL');assert.equal(f.api.getSnapshot().filteredTotal,0);f.api.resetFilters();assert.equal(f.api.getSnapshot().filteredTotal,3);assert.equal(f.api.getSnapshot().counts.total,3);assert.equal(f.api.getSnapshot().analytics.find(row=>row.id==='chat').value,1);assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('all original tabs are closed navigation values; missing features do not start engines or create false reports',()=>{
 const f=fixture();try{f.start();for(const tab of Controller.TABS){assert.equal(f.api.setTab(tab),true);assert.equal(f.api.getSnapshot().tab,tab);}for(const value of ['javascript:run','/api/run','health-check-all',null])assert.equal(f.api.setTab(value),false);assert.equal(f.api.setLevel('detect'),false);assert.equal(f.api.setSource('PRIVATE_PEER'),false);assert.equal(f.api.setQuery('a'.repeat(129)),false);assert.equal(f.api.setQuery('unsafe\ntext'),false);assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('pause freezes only display while the one parent feed keeps its bounded current snapshot; resume catches up',()=>{
 const f=fixture();try{f.start();const before=JSON.stringify(f.api.getSnapshot().rows);assert.equal(f.api.setPaused(true),true);f.observe({...f.raw,logs:['[08:00:04] [CALL] PRIVATE']});assert.equal(JSON.stringify(f.api.getSnapshot().rows),before);assert.equal(f.api.getSnapshot().bufferedTotal,1);assert.equal(f.api.getSnapshot().counts.total,3);assert.equal(f.listeners.size,1);assert.equal(f.api.setPaused(false),true);assert.equal(f.api.getSnapshot().rows[0].message,'Call activity');assert.equal(f.api.getSnapshot().total,1);assert.equal(f.api.setFollow(false),true);assert.equal(f.api.getSnapshot().follow,false);assert.equal(f.api.setFollow('false'),false);assert.equal(f.api.setPaused(1),false);assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('existing CPU/RAM/application-volume values retain true zero, source time and stale/unknown distinction',()=>{
 const f=fixture();try{f.start();let m=f.api.getSnapshot();assert.deepEqual(m.metrics.map(row=>row.value),[0,41,82]);assert.ok(m.metrics.every(row=>row.state==='active'));f.advance(60001);f.observe();assert.ok(f.api.getSnapshot().metrics.every(row=>row.state==='stale'));f.observe(f.raw,{...f.meta,home:{metrics:{cpu:{value:101,state:'active'},ram:{value:NaN,state:'active'},storage:{value:2,state:'active',observedAt:'2099-01-01T00:00:00Z'}}}});m=f.api.getSnapshot();assert.equal(m.metrics[0].value,null);assert.equal(m.metrics[0].state,'unknown');assert.equal(m.metrics[1].value,null);assert.equal(m.metrics[2].state,'stale');assert.equal(m.metrics[2].observedAt,null);assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('owner checks are scoped observations without health, latency, delivery or physical-readiness claims',()=>{
 const f=fixture();try{f.start();f.observe({...f.raw,voice:{active:false,ringing:true},cctv:{active:true},transfers:[{FileName:'PRIVATE_FILE'}]});const m=f.api.getSnapshot();assert.equal(m.checks.find(row=>row.id==='call').state,'active');assert.equal(m.checks.find(row=>row.id==='camera').state,'active');assert.match(m.checks.find(row=>row.id==='transfers').detail,/1 progress rows/);assert.doesNotMatch(JSON.stringify(m),/PRIVATE_FILE|\bHealthy\b|\d+\s?ms\b|"uptime":|"resolved":/i);}finally{f.dispose();}
});

test('clear requires explicit confirmation and strict plain inputs; schemas cannot supply URLs, methods or executable callbacks',async()=>{
 const f=fixture();try{f.start();for(const input of [{},{approved:false},{approved:true,url:'/api/run'},{approved:true,method:'GET'},{approved:1},Object.create({approved:true})])assert.equal((await act(f,'clear',input)).status,'denied');let reads=0;const poison={};Object.defineProperty(poison,'approved',{get(){reads++;return true;},enumerable:true});assert.equal((await act(f,'clear',poison)).status,'denied');assert.equal(reads,0);assert.equal((await f.api.actions.dispatch('ui.logs.run',{approved:true})).status,'denied');assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('confirmed clear uses the exact existing POST, accepts empty200 and discloses clearing log plus transfer display only',async()=>{
 const f=fixture();try{f.start();assert.equal((await act(f,'clear',{approved:true})).status,'ok');assert.equal(f.requests.length,1);const r=f.requests[0];assert.equal(r.route,'/api/logs/clear');assert.equal(r.method,'POST');assert.equal(r.body,'{}');assert.equal(r.credentials,'omit');assert.equal(r.redirect,'error');assert.equal(r.headers['X-NearMitra-Workspace'],'user-action');const m=f.api.getSnapshot();assert.equal(m.rows.length,0);assert.equal(m.bufferedTotal,0);assert.match(m.notice,/transfer progress display/);assert.match(m.notice,/not deleted or cancelled/);assert.equal(f.refreshes,0);}finally{f.dispose();}
});

test('clear does not optimistically erase rows and duplicate actions remain busy until actual response retirement',async()=>{
 let release;const f=fixture(()=>new Promise(resolve=>{release=resolve;}));try{f.start();const task=act(f,'clear',{approved:true});await tick();assert.equal(f.api.getSnapshot().busy,true);assert.equal(f.api.getSnapshot().total,3);assert.equal((await act(f,'clear',{approved:true})).status,'busy');assert.equal((await act(f,'refresh')).status,'busy');release(new Response('',{status:200}));assert.equal((await task).status,'ok');assert.equal(f.api.getSnapshot().busy,false);assert.equal(f.requests.length,1);}finally{f.dispose();}
});

test('a pre-acknowledgement state read cannot resurrect cleared activity; a strictly newer read may show new actual events',async()=>{
 let release;const f=fixture(()=>new Promise(resolve=>{release=resolve;}));try{f.start();const task=act(f,'clear',{approved:true});await tick();const prior=f.beginRead();release(new Response('',{status:200}));await task;f.observe(f.raw,{...f.meta,stateRequestSequence:prior});assert.equal(f.api.getSnapshot().total,0);f.observe(f.raw,{...f.meta,stateRequestSequence:prior-1});assert.equal(f.api.getSnapshot().total,0);f.observe(f.raw,{...f.meta,stateRequestSequence:undefined});assert.equal(f.api.getSnapshot().total,0);const next=f.beginRead();f.observe({...f.raw,logs:['[09:00:01] [CHAT] Incoming message saved.']},{...f.meta,stateRequestSequence:next});assert.equal(f.api.getSnapshot().total,1);assert.equal(f.api.getSnapshot().rows[0].message,'Incoming chat message saved');}finally{f.dispose();}
});

test('clear while display is paused empties both snapshots and cannot restore old rows on resume',async()=>{
 const f=fixture();try{f.start();f.api.setPaused(true);await act(f,'clear',{approved:true});f.observe();f.api.setPaused(false);assert.equal(f.api.getSnapshot().total,0);f.beginRead();f.observe({...f.raw,logs:[]});assert.equal(f.api.getSnapshot().total,0);}finally{f.dispose();}
});

test('HTTP failure and network uncertainty preserve prior display, expose static failure, and never replay the clear',async()=>{
 for(const response of [()=>new Response('PRIVATE_FAILURE',{status:500}),()=>Promise.reject(Error('PRIVATE_NETWORK'))]){const f=fixture(response);try{f.start();assert.equal((await act(f,'clear',{approved:true})).status,'failed');assert.equal(f.api.getSnapshot().total,3);assert.match(f.api.getSnapshot().notice,/may already have been cleared/);assert.doesNotMatch(f.api.getSnapshot().notice,/PRIVATE/);for(let i=0;i<4;i++)f.observe();assert.equal(f.requests.length,1);}finally{f.dispose();}}
});

test('401/403 and LocalAccessError wipe retained display and metrics, retire authority and do not recover from repeated feed callbacks',async()=>{
 for(const response of [()=>new Response('PRIVATE_DENIED',{status:401}),()=>new Response('',{status:403}),()=>Promise.reject(Object.assign(Error('PRIVATE_ERROR'),{name:'LocalAccessError'}))]){const f=fixture(response);try{f.start();assert.equal((await act(f,'clear',{approved:true})).status,'denied');assert.equal(f.api.getSnapshot().state,'denied');assert.equal(f.api.getSnapshot().total,0);assert.ok(f.api.getSnapshot().metrics.every(row=>row.value===null));for(let i=0;i<3;i++)f.observe();assert.equal(f.api.getSnapshot().total,0);assert.equal((await act(f,'refresh')).status,'denied');assert.equal(f.requests.length,1);}finally{f.dispose();}}
});

test('feed access expiry independently wipes paused display and prevents requests',async()=>{
 const f=fixture();try{f.start();f.api.setPaused(true);f.observe(null,{connected:false,denied:true});assert.equal(f.api.getSnapshot().total,0);assert.equal(f.api.getSnapshot().bufferedTotal,0);assert.equal((await act(f,'clear',{approved:true})).status,'denied');assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('refresh delegates once to the shared owner and does not create direct state requests or scans',async()=>{
 const f=fixture();try{f.start();assert.equal((await act(f,'refresh')).status,'ok');assert.equal(f.refreshes,1);assert.equal(f.requests.length,0);assert.match(f.api.getSnapshot().notice,/No hardware scan/);f.setRefresh({status:'failed',message:'PRIVATE_BACKEND'});assert.equal((await act(f,'refresh')).status,'failed');assert.doesNotMatch(f.api.getSnapshot().notice,/PRIVATE/);assert.equal(f.refreshes,2);}finally{f.dispose();}
});

test('navigation stays a fixed existing P8 catalog and does not mark itself busy before shell transition',async()=>{
 const f=fixture();try{f.start();for(const destination of Controller.DESTINATIONS){assert.equal((await act(f,'open',{destination})).status,'ok');assert.equal(f.api.getSnapshot().busy,false);}assert.deepEqual(f.navigations,Controller.DESTINATIONS);for(const input of [{destination:'ai'},{destination:'logs'},{destination:'/api/run'},{destination:'resources',url:'/api/run'}])assert.equal((await act(f,'open',input)).status,'denied');assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('offline state retains historical summaries while blocking destructive commands; explicit shared refresh is allowed',async()=>{
 const f=fixture();try{f.start();f.observe(null,{connected:false});const m=f.api.getSnapshot();assert.equal(m.state,'offline');assert.equal(m.total,3);assert.equal(m.logsCurrent,false);assert.ok(m.metrics.every(row=>row.state==='stale'));assert.equal((await act(f,'clear',{approved:true})).status,'denied');await act(f,'refresh');assert.equal(f.refreshes,1);assert.equal(f.requests.length,0);}finally{f.dispose();}
});

test('deactivation aborts owned clear ingress, keeps actual pending ownership and ignores an uncancellable late completion',async()=>{
 let release;const f=fixture(()=>new Promise(resolve=>{release=resolve;}));try{f.start();const task=act(f,'clear',{approved:true});await tick();f.api.deactivate();assert.equal(f.requests[0].signal.aborted,true);assert.equal(f.listeners.size,0);assert.equal(f.api.getSnapshot().rows.length,0);assert.equal(f.api.actions.pending,1);assert.equal(f.api.activate(),false);release(new Response('',{status:200}));assert.equal((await task).status,'aborted');assert.equal(f.api.actions.pending,0);assert.equal(f.api.activate(),true);assert.equal(f.listeners.size,1);}finally{f.dispose();}
});

test('caller cancellation before dispatch sends no request; cancellation during clear preserves uncertainty without late success',async()=>{
 let release;const f=fixture(()=>new Promise(resolve=>{release=resolve;})),cancel=new AbortController();try{f.start();cancel.abort();assert.equal((await act(f,'clear',{approved:true},{signal:cancel.signal})).status,'aborted');assert.equal(f.requests.length,0);const next=new AbortController(),task=act(f,'clear',{approved:true},{signal:next.signal});await tick();next.abort();assert.equal(f.requests[0].signal.aborted,true);assert.equal(f.api.actions.pending,1);release(new Response('',{status:200}));assert.equal((await task).status,'aborted');assert.equal(f.api.getSnapshot().total,3);assert.doesNotMatch(f.api.getSnapshot().notice,/were cleared/);}finally{f.dispose();}
});

test('disposed or pre-aborted controllers cannot subscribe, mutate, navigate or publish late data',async()=>{
 const lifetime=new AbortController();lifetime.abort();let subscriptions=0;const pre=Controller.create({subscribeState(){subscriptions++;return()=>{};},signal:lifetime.signal});assert.equal(pre.activate(),false);assert.equal(subscriptions,0);const f=fixture();f.start();f.dispose();const count=f.changes.length;assert.equal(f.api.activate(),false);assert.equal(f.api.setTab('logs'),false);assert.equal(f.api.setQuery('query'),false);assert.equal((await act(f,'clear',{approved:true})).status,'denied');f.observe();assert.equal(f.changes.length,count);assert.equal(f.listeners.size,0);
});

test('source-backed static outcomes remain useful without leaking variable error, path or duration tails',()=>{
 const f=fixture();try{f.start();f.observe({...f.raw,logs:['[08:00:00] [CALL] Call answered.','[08:00:01] [AUDIO] Native capture failed: PRIVATE_ERROR','[08:00:02] [CCTV] Recording finalizing; duration=PRIVATE_DURATION','[08:00:03] [AI] Configuration saved.','[08:00:04] [AI] PRIVATE_FUTURE_EVENT']});const m=f.api.getSnapshot();assert.deepEqual(m.rows.map(row=>row.message),['Call answered','Native audio capture failed','Recording owner is finalizing','AI configuration saved','AI activity']);assert.deepEqual(m.rows.map(row=>row.level),['info','error','info','info','unknown']);assert.doesNotMatch(JSON.stringify(m),/PRIVATE/);}finally{f.dispose();}
});

test('telemetry accepts only strict source timestamps; parseable private date prose is never serialized',()=>{
 const f=fixture();try{f.start();f.observe(f.raw,{...f.meta,home:{metrics:{cpu:{value:20,state:'active',observedAt:'December 18 2026 PRIVATE 08:00:00 GMT'},ram:{value:40,state:'active',observedAt:'2026-12-18T08:59:59.123456789Z'}}}});const m=f.api.getSnapshot();assert.equal(m.metrics[0].observedAt,null);assert.equal(m.metrics[0].state,'stale');assert.equal(m.metrics[1].state,'active');assert.doesNotMatch(JSON.stringify(m),/PRIVATE/);}finally{f.dispose();}
});

test('clear has a bounded abort timer, retires the timer and retains a noncooperative request until actual completion',async()=>{
 const callbacks=new Map(),listeners=new Set(),requests=[];let seq=1,release,nextTimer=0;
 const api=Controller.create({fetch:async(route,init)=>{requests.push({route,init});return new Promise(resolve=>{release=resolve;});},subscribeState(fn){listeners.add(fn);fn({logs:['[08:00:00] [CHAT] Incoming message saved.']},{connected:true,stateRequestSequence:seq});return()=>listeners.delete(fn);},getStateRequestSequence:()=>seq,setTimeout(fn,ms){assert.equal(ms,12000);callbacks.set(++nextTimer,fn);return nextTimer;},clearTimeout(id){callbacks.delete(id);},now:()=>NOW});
 try{api.activate();const task=api.actions.dispatch('ui.logs.clear',{approved:true});await tick();assert.equal(callbacks.size,1);[...callbacks.values()][0]();assert.equal(requests[0].init.signal.aborted,true);assert.equal(api.actions.pending,1);assert.equal(api.getSnapshot().total,1);release(new Response('',{status:200}));assert.equal((await task).status,'aborted');assert.equal(api.actions.pending,0);assert.equal(callbacks.size,0);assert.match(api.getSnapshot().notice,/may already have been cleared/);assert.equal(api.getSnapshot().total,1);}finally{api.dispose();}
});

test('the same clear acknowledgement fence also protects the cleared transfer-progress display count',async()=>{
 const f=fixture();try{f.start();f.observe({...f.raw,transfers:[{FileName:'PRIVATE_OLD_FILE'}]});assert.match(f.api.getSnapshot().checks.find(row=>row.id==='transfers').detail,/1 progress rows/);await act(f,'clear',{approved:true});f.observe();assert.match(f.api.getSnapshot().checks.find(row=>row.id==='transfers').detail,/0 progress rows/);f.beginRead();f.observe({...f.raw,transfers:[]});assert.equal(f.api.getSnapshot().checks.find(row=>row.id==='transfers').state,'empty');}finally{f.dispose();}
});

test('unauthorized responses retire authority before a rejecting body cleanup can retain historical logs',async()=>{
 for(const status of [401,403]){const f=fixture(()=>({status,ok:false,body:{async cancel(){throw Error('PRIVATE_CLEANUP_ERROR');}}}));try{f.start();assert.equal((await act(f,'clear',{approved:true})).status,'denied');const m=f.api.getSnapshot();assert.equal(m.state,'denied');assert.equal(m.rows.length,0);assert.equal(m.bufferedTotal,0);assert.ok(m.metrics.every(row=>row.value===null));assert.doesNotMatch(JSON.stringify(m),/PRIVATE/);assert.equal((await act(f,'refresh')).status,'denied');assert.equal(f.requests.length,1);}finally{f.dispose();}}
});

test('unauthorized state is wiped immediately while slow body cleanup remains honestly pending',async()=>{
 let release;const f=fixture(()=>({status:401,ok:false,body:{cancel(){return new Promise(resolve=>{release=resolve;});}}}));try{f.start();const task=act(f,'clear',{approved:true});await tick();assert.equal(f.api.getSnapshot().state,'denied');assert.equal(f.api.getSnapshot().rows.length,0);assert.equal(f.api.actions.pending,1);assert.equal(f.requests[0].signal.aborted,true);release();assert.equal((await task).status,'denied');assert.equal(f.api.actions.pending,0);}finally{f.dispose();}
});
