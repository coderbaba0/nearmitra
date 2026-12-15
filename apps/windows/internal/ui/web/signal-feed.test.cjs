const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs');
const {SignalFeed}=require('./signal-feed.js'),NearbyCall=require('./nearby-call.js');
const prefix='X-NearMitra-Signal-';
const deferred=()=>{let resolve,reject;const promise=new Promise((a,b)=>{resolve=a;reject=b;});return {promise,resolve,reject};};
const flush=async()=>{for(let n=0;n<15;n++)await Promise.resolve();};
function fixture(){
 const f={requests:[],seen:[],lost:[],records:[],latest:0,mode:'normal',ids:0};
 f.reply=(options,events=[],extra={},status=200)=>new Response(JSON.stringify({signals:events}),{status,headers:{[prefix+'Events']:'1',[prefix+'UI']:options.headers[prefix+'UI'],[prefix+'Token']:'a'.repeat(64),[prefix+'Epoch']:'1',[prefix+'Oldest']:'1',[prefix+'Latest']:String(f.latest),[prefix+'Cursor']:String(f.latest),...extra}});
 f.fetch=async(path,options)=>{
  f.requests.push({path,options});
  if(f.override)return f.override(path,options);
  if(f.mode==='network')throw new TypeError('offline');
  if(f.mode==='legacy')return new Response(JSON.stringify({signals:f.records.splice(0)}));
  const after=options.headers[prefix+'After'];
  return f.reply(options,after===undefined?[]:f.records.filter(e=>e.seq>Number(after)));
 };
 f.feed=new SignalFeed({id:()=>(++f.ids).toString(16).padStart(64,'0'),fetch:(...args)=>f.fetch(...args),handle:async e=>{f.seen.push(e.seq || e.header.type);if(f.handle)await f.handle(e);},onLost:reason=>{f.lost.push(reason);return f.cleanup?.();}});
 f.event=(kind='wireless_audio_offer')=>{const event={seq:++f.latest,peer_ip:'192.0.2.1',header:{type:kind,session_id:'wa-12345678'},received:'2030-01-01T00:00:00Z'};f.records.push(event);return event;};
 return f;
}
test('attach is coalesced before outgoing headers; discovery sends no media or action request',async()=>{
 const f=fixture();const [a,b]=await Promise.all([f.feed.headers(),f.feed.headers()]);assert.deepEqual(a,b);assert.equal(f.requests.length,1);assert.equal(f.requests[0].path,'/api/cctv/poll-signals');assert.equal(f.requests[0].options.method,undefined);assert.equal(f.seen.length,0);
});
test('pending events remain deliverable and successful cursor application has no duplicates',async()=>{
 const f=fixture();f.event();await f.feed.ensure();f.feed.session.cursor=0;await f.feed.poll();await f.feed.poll();assert.deepEqual(f.seen,[1]);assert.equal(f.feed.session.cursor,1);
});
test('lost HTTP response retries the same cursor; no outbound operation is retried',async()=>{
 const f=fixture();await f.feed.ensure();f.event();f.mode='network';await f.feed.poll();assert.equal(f.feed.session.cursor,0);assert.equal(f.lost.length,0);f.mode='normal';await f.feed.poll();assert.deepEqual(f.seen,[1]);assert.equal(f.requests.filter(x=>x.options.method==='POST').length,0);
});
test('one asynchronous consumer commits each cursor only after application and polls never overlap',async()=>{
 const f=fixture();await f.feed.ensure();f.event();f.event();const block=deferred();f.handle=e=>e.seq===1?block.promise:undefined;
 const read=f.feed.poll();assert.equal(f.feed.poll(),read);await flush();assert.equal(f.feed.session.cursor,0);block.resolve();await read;assert.deepEqual(f.seen,[1,2]);assert.equal(f.feed.session.cursor,2);
});
test('backend-filtered ownership gaps can advance the cursor without applying another session event',async()=>{
 const f=fixture();await f.feed.ensure();f.latest=3;f.override=async(p,o)=>f.reply(o,[{seq:2,header:{type:'x'}}]);await f.feed.poll();assert.deepEqual(f.seen,[2]);assert.equal(f.feed.session.cursor,3);
});
for(const kind of ['overflow','future','epoch','order','malformed','unknown-version'])test('invalid '+kind+' requires explicit reconnect and never applies a batch',async()=>{
 const f=fixture();await f.feed.ensure();f.event();f.override=async(p,o)=>{
  if(o.headers[prefix+'Action']==='detach')return f.reply(o);
  if(kind==='malformed')return new Response('invalid');
  const extras=kind==='overflow'?{[prefix+'Resync']:'required'}:kind==='future'?{[prefix+'Cursor']:'2'}:kind==='epoch'?{[prefix+'Epoch']:'2'}:kind==='unknown-version'?{[prefix+'Events']:'2'}:{};
  return f.reply(o,kind==='order'?[f.records[0],f.records[0]]:f.records,extras,kind==='overflow'?409:200);
 };await f.feed.poll();assert.equal(f.seen.length,0);assert.equal(f.lost.length,1);assert.equal(f.feed.session,null);
});
test('old delayed poll reply cannot update a new delivery generation',async()=>{
 const f=fixture();await f.feed.ensure();f.event();const blocked=deferred();let oldOptions;
 f.override=async(p,o)=>{if(o.headers[prefix+'After']!==undefined){oldOptions=o;return blocked.promise;}return f.reply(o);};
 const old=f.feed.poll();await flush();f.feed.lose();const newer=await f.feed.ensure();blocked.resolve(f.reply(oldOptions,f.records));await old;assert.equal(f.feed.session,newer);assert.equal(f.seen.length,0);
});
test('application failure stops owned consumers rather than replaying a partially applied action',async()=>{
 const f=fixture();await f.feed.ensure();f.event();f.handle=()=>{throw Error('provider failed');};await f.feed.poll();assert.equal(f.lost.length,1);assert.equal(f.seen.length,1);assert.equal(f.feed.session,null);
});
test('three network failures stop a consumer without inferring measured silence',async()=>{
 const f=fixture();await f.feed.ensure();f.mode='network';await f.feed.poll();await f.feed.poll();assert.equal(f.lost.length,0);await f.feed.poll();assert.equal(f.lost.length,1);assert.match(f.lost[0],/interrupted/);
});
test('old headerless server first destructive legacy batch is applied exactly once',async()=>{
 const f=fixture();f.mode='legacy';f.records=[{header:{type:'pending-old'}}];await f.feed.poll();assert.deepEqual(f.seen,['pending-old']);assert.equal(f.requests.length,1);await f.feed.poll();assert.deepEqual(f.seen,['pending-old']);assert.deepEqual(await f.feed.headers(),{});
});
test('body stalls are aborted while the request timer is still armed',async()=>{
 const f=fixture();let timer;f.feed.o.setTimeout=fn=>(timer=fn,1);f.feed.o.clearTimeout=()=>{};
 f.override=async(p,o)=>new Response(new ReadableStream({start(controller){o.signal.addEventListener('abort',()=>controller.error(new DOMException('aborted','AbortError')));}}));
 const attaching=f.feed.ensure();await flush();assert.equal(typeof timer,'function');timer();await assert.rejects(attaching,{name:'AbortError'});assert.equal(f.feed.session,null);
});
test('oversized body is rejected before parsing or applying',async()=>{
 const f=fixture();f.override=async()=>new Response('x'.repeat(3*1024*1024+1));await assert.rejects(f.feed.ensure(),/too large/);assert.equal(f.seen.length,0);
});
test('explicit begin and old cleanup retain captured exact flow headers without reattaching',async()=>{
 const f=fixture();const headers=await f.feed.begin('192.0.2.1','call_invite');assert.match(headers[prefix+'Flow'],/^[a-f0-9]{64}$/);assert.equal(f.requests.at(-1).options.headers[prefix+'Action'],'begin');
 const oldUI=headers[prefix+'UI'];f.feed.lose();f.feed.release(headers,'192.0.2.1','call_invite');await flush();const release=f.requests.findLast(r=>r.options.headers[prefix+'Action']==='release');assert.equal(release.options.headers[prefix+'UI'],oldUI);
});
test('unload marks the feed closed before cleanup and cannot start another attach',async()=>{
 const f=fixture();await f.feed.ensure();let rejected;f.cleanup=async()=>{try{await f.feed.headers();}catch(e){rejected=e;}};f.feed.close();await flush();assert.match(rejected.message,/closed/);assert.equal(f.requests.filter(r=>!r.options.headers[prefix+'Token']).length,1);
});
test('actual call open waits for delivery begin before constructing its peer connection',async()=>{
 const order=[],block=deferred(),track={kind:'audio',stop(){order.push('stop');}},stream={getTracks:()=>[track],getAudioTracks:()=>[track],getVideoTracks:()=>[]};
 const call=new NearbyCall({createStream:()=>stream,getUserMedia:async()=>{order.push('explicit-media');return stream;},prepare:async()=>{order.push('begin');await block.promise;},createPeerConnection:()=>{order.push('pc');throw Error('mock startup');},onState(){},onError(){}});
 const starting=call.open({ip:'192.0.2.1'},false,false);await flush();assert.deepEqual(order,['explicit-media','begin']);await call.stop(false);block.resolve();await starting;assert.equal(order.includes('pc'),false);assert.equal(order.at(-1),'stop');
});
test('built page includes the feed and real wiring binds reservation, cleanup and old errors',()=>{
 const app=fs.readFileSync(__dirname+'/app.js','utf8'),html=fs.readFileSync(__dirname+'/index.html','utf8');
 assert(html.indexOf('signal-feed.js')<html.indexOf('app.js'));assert.match(app,/session\.deliveryHeaders=await getStreamSignalFeed\(\)\?\.begin\(session\.ip,'stream_offer'\)/);assert.match(app,/prepare:async\(peer,session\)/);assert.match(app,/end:\(peer,session\)=>callRequest\('\/api\/call\/end',null,session\.deliveryHeaders/);assert.match(app,/if\(desktopCall.session===session\)await desktopCall.fail/);assert.match(app,/if \(pendingRemoteCandidates.length>=128\)/);
});

test('old call open continuation cannot invite or answer using a replacement session',async()=>{
 for(const action of ['start','accept']){
  let sends=0;const call=new NearbyCall({invite:async()=>{sends++;},answer:async()=>{sends++;}}),blocked=deferred(),old={peer:{ip:'192.0.2.1'}},newer={peer:{ip:'192.0.2.1'}};
  call.session=old;call.open=()=>blocked.promise;const pending=call[action](old.peer,false);call.session=newer;blocked.resolve(old);await pending;assert.equal(sends,0);assert.equal(call.session,newer);
 }
});
test('CCTV ICE completion cannot release the scope while Stop is still in flight',async()=>{
 const vm=require('node:vm'),source=fs.readFileSync(__dirname+'/app.js','utf8'),ice=deferred(),stop=deferred(),releases=[];
 const session={ip:'192.0.2.1',deliveryHeaders:{owner:'old'}};
 const ctx={remoteCctvSession:session,getStreamSignalFeed:()=>({release:(...args)=>releases.push(args)}),streamSignalHeaders:()=>{throw Error('must use captured scope');},disconnectRemoteCctv:()=>{},fetch:async(p,o)=>JSON.parse(o.body).type==='stream_ice'?ice.promise:stop.promise};
 vm.createContext(ctx);vm.runInContext(source.slice(source.indexOf('async function sendWebRTCSignalToTarget('),source.indexOf('function startStreamSignalPoller()')),ctx);
 const sendingICE=ctx.sendWebRTCSignalToTarget(session.ip,{type:'stream_ice'}),sendingStop=ctx.sendWebRTCSignalToTarget(session.ip,{type:'stream_stopped'});
 ice.resolve({ok:true});await sendingICE;assert.equal(releases.length,0);stop.resolve({ok:true});await sendingStop;assert.equal(releases.length,1);assert.equal(releases[0][0],session.deliveryHeaders);
});
test('same-route begin is bounded with no queued stale setup that could replace a newer session',async()=>{
 const f=fixture();await f.feed.ensure();const blocked=deferred();f.override=async(p,o)=>o.headers[prefix+'Action']==='begin'?blocked.promise:f.reply(o);
 const first=f.feed.begin('192.0.2.1','stream_offer');await flush();await assert.rejects(f.feed.begin('192.0.2.1','stream_offer'),/still finishing/);
 const options=f.requests.at(-1).options;blocked.resolve(f.reply(options));await first;assert.equal(f.feed.begins.size,0);
});

test('actual incoming call Decline obtains only its route-bound delivery flow and preserves provider denial',async()=>{
 const vm=require('node:vm'),source=fs.readFileSync(__dirname+'/app.js','utf8'),events=[],headers={owner:'captured'},feed={begin:async(ip,kind)=>{events.push(['begin',ip,kind]);return headers;},release:(...args)=>events.push(['release',...args])};
 const ctx={incomingCallData:{peerIP:'192.0.2.3'},getStreamSignalFeed:()=>feed,hideIncomingCallOverlay:()=>events.push(['hide']),callRequest:async(path,body,h)=>events.push(['send',path,h]),showToast:()=>{}};
 vm.createContext(ctx);const start=source.indexOf('async function declineCallForPeer('),end=source.indexOf('\nfunction describePcMediaError',start);vm.runInContext(source.slice(start,end),ctx);await ctx.declineIncomingCall();assert.deepEqual(events.map(e=>e[0]),['hide','begin','send','release']);assert.equal(events[2][2],headers);
 events.length=0;feed.begin=async()=>{throw Error('other window owns call');};await ctx.declineIncomingCall();assert.deepEqual(events.map(e=>e[0]),['hide']);
});
