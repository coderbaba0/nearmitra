'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),WAN=require('./wan-channel.js');
const File=globalThis.File||require('node:buffer').File;
const NOW=Date.parse('2026-12-19T12:00:00Z');
const gate=()=>{let resolve,reject;const promise=new Promise((a,b)=>{resolve=a;reject=b;});return {promise,resolve,reject};};
const settle=async()=>{await new Promise(resolve=>setImmediate(resolve));await new Promise(resolve=>setImmediate(resolve));};
const json=(value,status=200)=>new Response(JSON.stringify(value),{status,headers:{'Content-Type':'application/json'}});
const target=(id='PRIVATE_PAIR',name='Paired laptop')=>({id,name,kind:'wan'});
const message=(id='message-1',text='Hello')=>({id,text,sender:'Local device',mine:true,kind:'text',at:new Date(NOW).toISOString()});

function clock(){
  let now=NOW,id=0;const timers=new Map();
  return {now:()=>now,timers,later(fn,delay){const key=++id;timers.set(key,{fn,at:now+delay,delay});return key;},cancel(key){timers.delete(key);},
    async advance(ms){const until=now+ms;for(let i=0;i<1000;i++){const next=[...timers].filter(([,v])=>v.at<=until).sort((a,b)=>a[1].at-b[1].at)[0];if(!next)break;now=next[1].at;timers.delete(next[0]);next[1].fn();await settle();}now=until;await settle();}};
}
function fixture(options={}){
  const c=clock(),events=[],requests=[],pcs=[],stored=[],changes=[];
  const f={c,events,requests,pcs,stored,changes,state:{internet_mode_enabled:true,my_device_id:'PRIVATE_LOCAL',trusted_devices:[target(),target('PRIVATE_OTHER','Other laptop')]},selected:target(),custom:options.custom||null,offerGate:options.offerGate||null,autoAck:options.autoAck!==false,remoteAck:options.remoteAck!==false,autoHandshake:options.autoHandshake!==false};
  class DC{
    constructor(label){this.label=label;this.readyState=options.closedChannel?'connecting':'open';this.bufferedAmount=0;this.sent=[];this.closed=0;}
    send(value){if(this.readyState!=='open')throw Error('Channel closed');this.sent.push(value);const p=typeof value==='string'?JSON.parse(value):null;events.push(['wire',p?.type||'binary',p||value]);
      if(p?.type==='handshake_syn'&&f.autoHandshake)this.receive({type:'handshake_ack',deliveryAck:f.remoteAck});
      if(f.autoAck&&(p?.type==='text'||p?.type==='fileEnd'))this.receive({type:'delivery_ack',id:p.type==='text'?p.id:p.payload.transferId,status:'delivered'});
    }
    receive(value){this.onmessage?.({data:typeof value==='object'&&!(value instanceof ArrayBuffer)&&!(value instanceof Blob)?JSON.stringify(value):value});}
    open(){this.readyState='open';this.onopen?.();}
    close(){this.closed++;this.readyState='closed';this.onclose?.();}
  }
  class PC{
    constructor(config){this.config=config;this.connectionState='new';this.signalingState='stable';this.remoteDescription=null;this.closed=0;this.added=[];pcs.push(this);events.push(['pc']);}
    createDataChannel(label,init){this.channelInit=init;return this.dc=new DC(label);}
    async createOffer(){if(f.offerGate)await f.offerGate.promise;return {type:'offer',sdp:'fixture-offer'};}
    async createAnswer(){return {type:'answer',sdp:'fixture-answer'};}
    async setLocalDescription(value){this.localDescription=value;for(const candidate of options.localCandidates||[])this.onicecandidate?.({candidate});}
    async setRemoteDescription(value){this.remoteDescription=value;}
    async addIceCandidate(value){this.added.push(value);}
    close(){this.closed++;this.connectionState=this.signalingState='closed';}
    incomingChannel(label='nearmitra_wan_dc'){const dc=new DC(label);this.ondatachannel?.({channel:dc});return this.dc=dc;}
  }
  f.fetch=async(path,init={})=>{
    let body;if(init.body instanceof FormData)body=JSON.parse(init.body.get('message'));else if(init.body!==undefined)body=JSON.parse(init.body);
    const item={path,init,body};requests.push(item);events.push(['http',path,body]);
    const custom=await f.custom?.(item,f);if(custom!==undefined)return custom;
    if(path==='/api/chat/send')return json(body);
    if(path==='/api/chat/cache-attachment'||path==='/api/chat/receive-file')return json({...body,file_path:'PRIVATE_SAVED_PATH'});
    if(path==='/api/chat/react')return new Response(null,{status:200});
    if(path==='/api/wan/session/create')return json({session_id:body.session_id});
    if(path.startsWith('/api/wan/session/get?'))return json({answer:{type:'answer',sdp:'fixture-answer'},candidates:{}});
    if(path==='/api/wan/session/incoming')return json([]);
    return json({status:'ok'});
  };
  f.api=WAN.create({fetch:f.fetch,createPeerConnection:config=>new PC(config),getState:()=>f.state,getSelectedTarget:()=>f.selected,onStored:value=>{stored.push(value);events.push(['stored',value.id,value.status]);},onTyping:(peer,value)=>events.push(['typing',peer,value]),onChange:value=>{changes.push(value);options.onChange?.(value,f);},now:c.now,randomUUID:()=>String(pcs.length+1),setTimeout:c.later,clearTimeout:c.cancel});
  f.connect=async()=>{assert.equal((await f.api.connect(f.selected)).status,'ok');await settle();return f;};
  f.dc=()=>pcs.at(-1)?.dc;
  f.wire=type=>pcs.flatMap(pc=>pc.dc?.sent||[]).filter(v=>typeof v==='string').map(v=>JSON.parse(v)).filter(v=>!type||v.type===type);
  f.close=()=>f.api.close();
  return f;
}
const incoming=(extra={})=>({sessionId:'session-in',callerId:'PRIVATE_PAIR',callerName:'Paired laptop',callerPlatform:'windows',receiverId:'PRIVATE_LOCAL',status:'calling',createdAt:NOW,offer:{type:'offer',sdp:'incoming-offer'},...extra});

test('private connected target is absent until actual datachannel open and follows only the current generation',async()=>{
  const f=fixture({closedChannel:true});assert.equal(f.api.getConnectedTarget(),null);assert.equal(f.pcs.length,0);await f.connect();assert.equal(f.api.getConnectedTarget(),null,'signaling setup success is not a connected datachannel');f.dc().open();const first=f.api.getConnectedTarget();assert.ok(Object.isFrozen(first)&&Object.isFrozen(first.target));assert.deepEqual(first.target,{id:'PRIVATE_PAIR',ip:'wan://PRIVATE_PAIR',name:'Paired laptop',kind:'wan'});assert.ok(Number.isSafeInteger(first.generation));assert.equal(f.api.getConnectedTarget().generation,first.generation);assert.equal(f.stored.length,0);assert.doesNotMatch(JSON.stringify(f.api.getSnapshot()),/PRIVATE_PAIR|wan:\/\//);const old=f.dc();await f.close();assert.equal(f.api.getConnectedTarget(),null);await f.connect();old.open();assert.equal(f.api.getConnectedTarget(),null,'old channel open cannot publish a successor connection');f.dc().open();assert.ok(f.api.getConnectedTarget().generation>first.generation);f.state.trusted_devices=[];assert.equal(f.api.getConnectedTarget(),null);await f.close();
});

test('connected-target accessor retires immediately with local authority even while old cleanup is pending',async()=>{
  const held=gate(),f=fixture({offerGate:held});const work=f.api.connect(f.selected);await settle();f.dc().open();assert.ok(f.api.getConnectedTarget());f.api.retireAuthority();assert.equal(f.api.getConnectedTarget(),null);held.resolve();await work;await f.close();assert.equal(f.api.getConnectedTarget(),null);
});

test('construction creates no RTC timer request or stored message',async()=>{
  const f=fixture();assert.equal(f.pcs.length,0);assert.equal(f.requests.length,0);assert.equal(f.c.timers.size,0);assert.equal(f.stored.length,0);assert.equal(f.api.getSnapshot().state,'idle');await f.api.dispose();
});
test('disabled WAN untrusted and missing selection cannot acquire a channel',async()=>{
  const f=fixture();f.state.internet_mode_enabled=false;assert.equal((await f.api.connect(target())).status,'failed');
  f.state.internet_mode_enabled=true;assert.equal((await f.api.connect(target('NOT_SAVED'))).status,'failed');f.selected=null;assert.equal((await f.api.connectSelected()).status,'denied');assert.equal(f.requests.length,0);assert.equal(f.pcs.length,0);await f.api.dispose();
});
test('explicit connect uses one existing ordered datachannel and captured signaling target',async()=>{
  const f=fixture();try{await f.connect();assert.equal(f.pcs.length,1);assert.equal(f.dc().label,'nearmitra_wan_dc');assert.deepEqual(f.pcs[0].channelInit,{ordered:true});
    const create=f.requests.find(r=>r.path==='/api/wan/session/create');assert.equal(create.body.receiver_id,'PRIVATE_PAIR');assert.equal(create.body.offer.type,'offer');assert.ok(create.body.session_id.startsWith('s_'));assert.equal(create.init.credentials,'omit');assert.equal(create.init.redirect,'error');assert.equal(create.init.headers['X-NearMitra-Workspace'],'user-action');
    assert.equal(f.requests.some(r=>/cctv|call|audio|loopback/.test(r.path)),false);
  }finally{await f.close();}
});
test('text initial history save completes before any RTC or outgoing peer bytes',async()=>{
  const pending=gate(),f=fixture({custom:async r=>{if(r.path==='/api/chat/send'&&r.body.status==='Sending'){await pending.promise;return json(r.body);}}});
  const work=f.api.sendText(message(),target());await settle();assert.equal(f.requests[0].path,'/api/chat/send');assert.equal(f.pcs.length,0);assert.equal(f.api.getSnapshot().busy,true);
  pending.resolve();try{const answer=await work;assert.equal(answer.status,'ok');assert.ok(f.events.findIndex(e=>e[0]==='stored'&&e[2]==='Sending')<f.events.findIndex(e=>e[0]==='pc'));}finally{await f.close();}
});
test('initial history failure sends nothing to the peer and creates no RTC owner',async()=>{
  const f=fixture({custom:r=>r.path==='/api/chat/send'?json({error:'PRIVATE'},500):undefined});
  try{await assert.rejects(f.api.sendText(message(),target()));assert.equal(f.pcs.length,0);assert.equal(f.stored.length,0);assert.equal(f.requests.length,1);}finally{await f.close();}
});
test('negotiated ACK is required before final Sent history save',async()=>{
  const f=fixture({autoAck:false});const work=f.api.sendText(message(),target());await settle();
  assert.equal(f.wire('text').length,1);assert.equal(f.requests.filter(r=>r.path==='/api/chat/send').length,1);let finished=false;work.finally(()=>{finished=true;}).catch(()=>{});await settle();assert.equal(finished,false);
  f.dc().receive({type:'delivery_ack',id:'message-1',status:'delivered'});
  try{const answer=await work;assert.match(answer.message,/Receiver reported saved delivery/);assert.equal(f.requests.filter(r=>r.path==='/api/chat/send').at(-1).body.status,'Sent');}finally{await f.close();}
});
test('wrong message ACK cannot consume the exact channel waiter',async()=>{
  const f=fixture({autoAck:false}),work=f.api.sendText(message('captured'),target());await settle();f.dc().receive({type:'delivery_ack',id:'unrelated',status:'delivered'});await settle();assert.equal(f.requests.filter(r=>r.path==='/api/chat/send').length,1);
  f.dc().receive({type:'delivery_ack',id:'captured',status:'delivered'});try{assert.equal((await work).status,'ok');}finally{await f.close();}
});
test('peer without negotiated ACK is qualified as channel-send rather than receiver persistence',async()=>{
  const f=fixture({remoteAck:false});try{const answer=await f.api.sendText(message(),target());assert.match(answer.message,/did not negotiate.*acknowledgement/);assert.doesNotMatch(answer.message,/Receiver reported saved/);assert.equal(f.wire('text').length,1);}finally{await f.close();}
});
test('rejected ACK and final persistence failure remain uncertain without retry',async()=>{
  const failed=fixture({autoAck:false}),work=failed.api.sendText(message(),target());await settle();failed.dc().receive({type:'delivery_ack',id:'message-1',status:'failed'});
  try{await assert.rejects(work,e=>e.deliveryUncertain===true);assert.equal(failed.wire('text').length,1);assert.equal(failed.requests.filter(r=>r.path==='/api/chat/send').length,1);}finally{await failed.close();}
  const final=fixture({custom:r=>r.path==='/api/chat/send'&&r.body.status==='Sent'?json({error:'PRIVATE_SAVE'},500):undefined});
  try{await assert.rejects(final.api.sendText(message(),target()),e=>e.deliveryUncertain===true&&!e.message.includes('PRIVATE_SAVE'));assert.equal(final.wire('text').length,1);assert.equal(final.requests.filter(r=>r.path==='/api/chat/send').length,2);}finally{await final.close();}
});
test('incoming text ACK follows exact original-peer persistence even after unrelated selection changes',async()=>{
  const pending=gate(),f=fixture({custom:async r=>{if(r.path==='/api/chat/send'&&r.body.mine===false){await pending.promise;return json(r.body);}}});
  await f.connect();f.selected=target('PRIVATE_OTHER');f.dc().receive({protocolVersion:1,type:'TEXT',id:'incoming-1',timestamp:NOW,payload:{text:'Hello',replyToId:'quoted',isForwarded:true}});await settle();
  const saved=f.requests.find(r=>r.path==='/api/chat/send');assert.equal(saved.body.peer_id,'PRIVATE_PAIR');assert.equal(saved.body.mine,false);assert.equal(saved.body.reply_to_id,'quoted');assert.equal(f.wire('delivery_ack').length,0);
  pending.resolve();try{await settle();assert.equal(f.wire('delivery_ack')[0].id,'incoming-1');assert.equal(f.wire('delivery_ack')[0].status,'delivered');}finally{await f.close();}
});
test('incoming persistence failure reports failed delivery and does not emit success ACK',async()=>{
  const f=fixture({custom:r=>r.path==='/api/chat/send'&&r.body.mine===false?json({error:'PRIVATE_HISTORY'},500):undefined});
  try{await f.connect();f.dc().receive({type:'text',id:'incoming-fail',payload:{text:'hello'}});await settle();assert.equal(f.wire('delivery_ack').some(v=>v.status==='delivered'),false);assert.equal(f.wire('delivery_ack')[0].status,'failed');assert.equal(f.api.getSnapshot().notice.includes('PRIVATE_HISTORY'),false);}finally{await f.close();}
});
test('Android file metadata binary bytes and matching FILEEND persist before delivery ACK',async()=>{
  const pending=gate(),f=fixture({custom:async r=>{if(r.path==='/api/chat/receive-file'){await pending.promise;return json({...r.body,file_path:'PRIVATE_PATH'});}}});
  await f.connect();const dc=f.dc();dc.receive({type:'FILEMETA',payload:{transferId:'android-file',fileName:'tiny.txt',fileSize:3,mimeType:'text/plain',chunkSize:65536,totalChunks:1,folder:false}});dc.receive(new Uint8Array([1,2,3]).buffer);dc.receive({type:'FILEEND',payload:{transferId:'android-file'}});await settle();
  const received=f.requests.find(r=>r.path==='/api/chat/receive-file');assert.equal(received.init.body.get('file').size,3);assert.equal(received.body.file_size,3);assert.equal(received.body.peer_id,'PRIVATE_PAIR');assert.equal(received.body.mine,false);assert.equal(f.wire('delivery_ack').length,0);
  pending.resolve();try{await settle();assert.equal(f.wire('delivery_ack')[0].id,'android-file');assert.equal(f.wire('delivery_ack')[0].status,'delivered');assert.deepEqual(f.api.getProgress(),[]);}finally{await f.close();}
});
test('wrong transfer FILEEND cannot publish another file',async()=>{
  const f=fixture();try{await f.connect();f.dc().receive({type:'FILEMETA',payload:{transferId:'file-A',fileName:'a.txt',fileSize:1}});f.dc().receive(new Uint8Array([1]).buffer);f.dc().receive({type:'FILEEND',payload:{transferId:'file-B'}});await settle();assert.equal(f.requests.some(r=>r.path==='/api/chat/receive-file'),false);assert.ok(f.dc().closed>0);}finally{await f.close();}
});
test('incoming chunk overflow is rejected before multipart publication',async()=>{
  const f=fixture();try{await f.connect();f.dc().receive({type:'fileMeta',payload:{transferId:'small',fileName:'small.txt',fileSize:1}});f.dc().receive(new Uint8Array([1,2]).buffer);await settle();assert.equal(f.requests.some(r=>r.path==='/api/chat/receive-file'),false);assert.ok(f.dc().closed>0);}finally{await f.close();}
});
test('existing Android FILECANCEL retires current receiver bytes without saving',async()=>{
  const f=fixture();try{await f.connect();f.dc().receive({type:'fileMeta',payload:{transferId:'cancelled',fileName:'small.txt',fileSize:2}});f.dc().receive(new Uint8Array([1]).buffer);await settle();assert.equal(f.api.getProgress().find(v=>v.direction==='incoming').bytes,1);f.dc().receive({type:'FILECANCEL',payload:{transferId:'cancelled',reason:'User cancelled'}});await settle();assert.deepEqual(f.api.getProgress(),[]);assert.equal(f.requests.some(r=>r.path==='/api/chat/receive-file'),false);}finally{await f.close();}
});
test('Cancel binds exact private transfer and direction, emits existing Android cancellation and suppresses late receive save',async()=>{
  const f=fixture();try{await f.connect();f.dc().receive({type:'fileMeta',payload:{transferId:'active-transfer',fileName:'small.txt',fileSize:2}});f.dc().receive(new Uint8Array([1]).buffer);await settle();
    assert.equal(f.api.cancelTransfer('wrong','incoming').status,'stale');assert.equal(f.api.cancelTransfer('active-transfer','outgoing').status,'stale');assert.equal(f.wire('fileCancel').length,0);
    const answer=f.api.cancelTransfer('active-transfer','incoming');assert.equal(answer.status,'ok');assert.match(answer.message,/remote cancellation is not confirmed/i);assert.equal(f.wire('fileCancel')[0].payload.transferId,'active-transfer');assert.equal(f.api.getProgress()[0].cancelling,true);
    f.dc().receive(new Uint8Array([2]).buffer);f.dc().receive({type:'fileEnd',payload:{transferId:'active-transfer'}});await settle();assert.deepEqual(f.api.getProgress(),[]);assert.equal(f.requests.some(r=>r.path==='/api/chat/receive-file'),false);assert.equal(f.wire('delivery_ack').length,0);
  }finally{await f.close();}
});
test('cancelling exact outgoing transfer retains an admitted file read and never sends its late bytes',async()=>{
  const read=gate();let reading=false;class SlowFile extends File{slice(){return {arrayBuffer(){reading=true;return read.promise;}};}}
  const f=fixture(),work=f.api.sendFile(new SlowFile([new Uint8Array([1,2,3])],'slow.bin'),message('cancel-file'),target());work.catch(()=>{});await settle();assert.equal(reading,true);assert.equal(f.api.getProgress().find(v=>v.direction==='outgoing').id,'cancel-file');
  assert.equal(f.api.cancelTransfer('cancel-file','outgoing').status,'ok');assert.equal(f.api.getSnapshot().busy,true);assert.equal(f.wire('fileCancel')[0].payload.transferId,'cancel-file');read.resolve(new Uint8Array([1,2,3]).buffer);
  try{await assert.rejects(work,e=>e.deliveryUncertain===true);assert.equal(f.dc().sent.some(v=>v instanceof ArrayBuffer),false);assert.equal(f.wire('fileEnd').length,0);assert.equal(f.requests.some(r=>r.path==='/api/chat/send'&&r.body.status==='Sent'),false);assert.deepEqual(f.api.getProgress(),[]);}finally{await f.close();}
});
test('file source is cached before RTC and64KiB chunks precede exact file-end confirmation',async()=>{
  const f=fixture(),file=new File([new Uint8Array(70000)],'bytes.bin');
  try{const work=f.api.sendFile(file,message('out-file'),target());await settle();await f.c.advance(10);const answer=await work;assert.equal(answer.status,'ok');const cache=f.requests.find(r=>r.path==='/api/chat/cache-attachment');assert.equal(cache.init.body.get('file').size,70000);assert.ok(f.events.findIndex(e=>e[0]==='stored'&&e[2]==='Sending')<f.events.findIndex(e=>e[0]==='pc'));
    const binary=f.dc().sent.filter(v=>v instanceof ArrayBuffer);assert.deepEqual(binary.map(v=>v.byteLength),[65536,4464]);assert.equal(f.wire('fileMeta')[0].payload.transferId,'out-file');assert.equal(f.wire('fileEnd')[0].payload.transferId,'out-file');assert.equal(f.requests.filter(r=>r.path==='/api/chat/send').at(-1).body.status,'Sent');
  }finally{await f.close();}
});
test('Stop retires an ACK wait without replay and leaves sent uncertainty honest',async()=>{
  const f=fixture({autoAck:false}),work=f.api.sendText(message(),target());work.catch(()=>{});await settle();const dc=f.dc(),closed=f.close();
  await assert.rejects(work,e=>e.deliveryUncertain===true);await closed;assert.equal(f.wire('text').length,1);assert.ok(dc.closed>0);assert.equal(f.api.getSnapshot().busy,false);assert.equal(f.requests.filter(r=>r.path==='/api/wan/session/delete').length,1);
});
test('Stop remains pending until uncooperative incoming save body actually retires',async()=>{
  const body=gate(),cancel=gate();let requestSignal,readStarted=false,cancelStarted=false,released=false;const f=fixture({custom:r=>{if(r.path==='/api/chat/send'&&r.body.mine===false){requestSignal=r.init.signal;let emitted=false;return {ok:true,status:200,headers:new Headers({'Content-Type':'application/json'}),body:{getReader(){return {async read(){if(emitted)return {done:true};emitted=true;readStarted=true;await body.promise;return {done:false,value:new TextEncoder().encode(JSON.stringify(r.body))};},async cancel(){cancelStarted=true;await cancel.promise;},releaseLock(){released=true;}};}}};}}});
  await f.connect();f.dc().receive({type:'text',id:'slow-save',payload:{text:'hello'}});await settle();let closed=false;const closing=f.close().then(()=>{closed=true;});await settle();assert.equal(requestSignal.aborted,true);assert.equal(closed,false);assert.equal(f.api.getSnapshot().busy,true);assert.equal(f.requests.some(r=>r.path==='/api/wan/session/delete'),false);
  assert.equal(readStarted,true);body.resolve();await settle();assert.equal(cancelStarted,true);assert.equal(closed,false);assert.equal(released,false);cancel.resolve();await closing;assert.equal(released,true);assert.equal(f.wire('delivery_ack').some(v=>v.id==='slow-save'&&v.status==='delivered'),false);assert.equal(f.api.getSnapshot().busy,false);
});
test('Stop retains an in-progress File.arrayBuffer and never sends its late bytes or final Sent save',async()=>{
  const read=gate();let reading=false;class SlowFile extends File{slice(){return {arrayBuffer(){reading=true;return read.promise;}};}}
  const f=fixture(),file=new SlowFile([new Uint8Array([1,2,3])],'slow.bin'),work=f.api.sendFile(file,message('slow-file'),target());work.catch(()=>{});await settle();assert.equal(reading,true);assert.equal(f.wire('fileMeta').length,1);
  let closed=false;const closing=f.close().then(()=>{closed=true;});await settle();assert.equal(closed,false);assert.equal(f.api.getSnapshot().busy,true);assert.equal(f.dc().sent.some(v=>v instanceof ArrayBuffer),false);
  read.resolve(new Uint8Array([1,2,3]).buffer);await assert.rejects(work,e=>e.deliveryUncertain===true);await closing;assert.equal(f.dc().sent.some(v=>v instanceof ArrayBuffer),false);assert.equal(f.wire('fileEnd').length,0);assert.equal(f.requests.some(r=>r.path==='/api/chat/send'&&r.body.status==='Sent'),false);assert.equal(f.api.getSnapshot().busy,false);
});
test('Stop retains an uninterruptible offer and prevents a successor owner',async()=>{
  const offer=gate(),f=fixture({offerGate:offer}),connecting=f.api.connect(target());await settle();const closing=f.close();await settle();assert.equal((await f.api.connect(target('PRIVATE_OTHER'))).status,'failed');assert.equal(f.pcs.length,1);assert.equal(f.api.getSnapshot().busy,true);
  offer.resolve();await connecting;await closing;assert.equal(f.api.getSnapshot().busy,false);assert.equal(f.requests.some(r=>r.path==='/api/wan/session/create'),false);
});
test('idle Close does not latch an old resolved cleanup promise over a later channel',async()=>{
  const f=fixture();await f.close();await f.connect();const pc=f.pcs[0];await f.close();assert.ok(pc.closed>0,'new owner must close after an earlier idle Close');assert.equal(f.api.getSnapshot().connected,false);
});
test('denial wipes current public peer metadata before delayed response cancellation finishes',async()=>{
  const cancelled=gate(),f=fixture();await f.connect();f.custom=r=>r.path==='/api/wan/session/incoming'?{ok:false,status:401,body:{cancel:()=>cancelled.promise}}:undefined;
  const work=f.api.checkIncoming();await settle();assert.equal(f.api.getSnapshot().state,'denied');assert.equal(f.api.getSnapshot().peerName,'');assert.deepEqual(f.api.getSnapshot().incoming,[]);assert.equal(f.api.getSnapshot().connected,false);
  cancelled.resolve();await work;await f.close();
});
test('late incoming-list response cannot resurrect private rows after authority retirement',async()=>{
  const pending=gate(),f=fixture({custom:async r=>{if(r.path==='/api/wan/session/incoming'){await pending.promise;return json([incoming()]);}}});
  const work=f.api.checkIncoming();await settle();f.api.retireAuthority();assert.deepEqual(f.api.getSnapshot().incoming,[]);pending.resolve();await work;assert.equal(f.api.getSnapshot().state,'denied');assert.deepEqual(f.api.getSnapshot().incoming,[]);
  await f.close();
});
test('incoming polling does not create RTC until an exact trusted session is explicitly accepted',async()=>{
  const f=fixture({custom:r=>r.path==='/api/wan/session/incoming'?json([incoming(),incoming({sessionId:'wrong-receiver',receiverId:'OTHER'}),incoming({sessionId:'untrusted',callerId:'NOT_SAVED'})]):undefined});
  try{assert.equal((await f.api.checkIncoming()).status,'ok');assert.equal(f.api.getSnapshot().incoming.length,1);assert.equal(f.pcs.length,0);const id=f.api.getSnapshot().incoming[0].id;assert.equal((await f.api.acceptIncoming(id)).status,'ok');const accept=f.requests.find(r=>r.path==='/api/wan/session/accept');assert.equal(accept.body.session_id,'session-in');assert.equal(accept.body.answer.type,'answer');assert.equal(f.pcs.length,1);}finally{await f.close();}
});
test('changed incoming session invalidates the old opaque review without RTC',async()=>{
  let count=0;const f=fixture({custom:r=>r.path==='/api/wan/session/incoming'?json([incoming({offer:{type:'offer',sdp:++count===1?'first':'replacement'}})]):undefined});
  await f.api.checkIncoming();const id=f.api.getSnapshot().incoming[0].id;assert.equal((await f.api.acceptIncoming(id)).status,'stale');assert.equal(f.pcs.length,0);await f.close();
});
test('repeated listen(true) coalesces one timer loop and Stop listening leaves no orphan poll',async()=>{
  const pending=gate(),f=fixture({custom:async r=>{if(r.path==='/api/wan/session/incoming'){await pending.promise;return json([]);}}});
  f.api.listen(true);f.api.listen(true);await settle();assert.equal(f.requests.length,1);pending.resolve();await settle();assert.equal([...f.c.timers.values()].filter(v=>v.delay===3000).length,1);
  f.api.listen(false);const count=f.requests.length;await f.c.advance(4000);assert.equal(f.requests.length,count);await f.close();
});
test('session metadata polls are serial and exact duplicate remote candidates are applied once',async()=>{
  const pending=gate();let reads=0;const candidate={candidate:'fixture-candidate',sdpMid:'0',sdpMLineIndex:0};
  const f=fixture({custom:async r=>{if(r.path.startsWith('/api/wan/session/get?')){reads++;if(reads===1)await pending.promise;return json({answer:{type:'answer',sdp:'answer'},candidates:{receiver:{one:candidate,two:candidate}}});}}});
  await f.connect();await f.c.advance(2400);assert.equal(reads,1);pending.resolve();await settle();assert.equal(f.pcs[0].added.length,1);await f.c.advance(1200);assert.equal(reads,2);assert.equal(f.pcs[0].added.length,1);await f.close();
});
test('local ICE posts serialize and retain captured session role and candidate',async()=>{
  const pending=gate();let candidates=0;const f=fixture({localCandidates:[{candidate:'first'},{candidate:'second'}],custom:async r=>{if(r.path==='/api/wan/session/candidate'&&++candidates===1){await pending.promise;return json({status:'candidate_added'});}}});
  await f.connect();assert.equal(candidates,1);const first=f.requests.find(r=>r.path==='/api/wan/session/candidate');f.selected=target('PRIVATE_OTHER');assert.equal(first.body.role,'caller');assert.equal(first.body.candidate.candidate,'first');pending.resolve();await settle();assert.equal(candidates,2);const rows=f.requests.filter(r=>r.path==='/api/wan/session/candidate');assert.equal(rows[1].body.session_id,rows[0].body.session_id);assert.equal(rows[1].body.candidate.candidate,'second');await f.close();
});
test('wrongly labelled incoming datachannel is closed without accepting data',async()=>{
  const f=fixture({custom:r=>r.path==='/api/wan/session/incoming'?json([incoming()]):undefined});
  try{await f.api.checkIncoming();await f.api.acceptIncoming(f.api.getSnapshot().incoming[0].id);const wrong=f.pcs[0].incomingChannel('unrelated');assert.equal(wrong.closed,1);assert.equal(wrong.onmessage,undefined);}finally{await f.close();}
});
test('malformed known peer data closes its exact owner without executing fields',async()=>{
  const f=fixture();try{await f.connect();f.dc().receive('{"type":"TEXT","id":"m","payload":{"text":42}}');await settle();assert.ok(f.dc().closed>0);assert.equal(f.requests.some(r=>r.path==='/api/chat/send'),false);}finally{await f.close();}
});
test('a queued error from a retired channel cannot overwrite its successor presentation',async()=>{
  const f=fixture();try{await f.connect();const oldError=f.dc().onerror;await f.close();await f.connect();const before=f.api.getSnapshot(),publications=f.changes.length;oldError();assert.equal(f.api.getSnapshot().notice,before.notice);assert.equal(f.api.getSnapshot().connected,true);assert.equal(f.changes.length,publications,'a stale error must not emit another current-owner observation');}finally{await f.close();}
});

test('root-style denial feedback is idempotent and cannot recursively republish authority retirement',async()=>{
  let feedback=0;const f=fixture({onChange:(value,owner)=>{if(value.state==='denied'&&++feedback<10)owner.api.retireAuthority();}});
  try{await f.connect();f.api.retireAuthority();assert.ok(feedback>0&&feedback<=3,'one real retirement has a finite number of native close observations');assert.equal(f.api.getSnapshot().state,'denied');assert.equal(f.api.getSnapshot().peerName,'');assert.deepEqual(f.api.getSnapshot().incoming,[]);const count=f.changes.length;for(let i=0;i<20;i++)f.api.retireAuthority();assert.equal(f.changes.length,count,'subsequent projected denial must be a no-op');assert.equal(f.pcs.length,1);assert.equal(f.requests.some(r=>/pair-code|wan\/toggle/.test(r.path)),false);}finally{await f.close();}
});

test('remote exact FILECANCEL retains an admitted outgoing read and suppresses its late bytes',async()=>{
  const read=gate();let reading=false;class SlowFile extends File{slice(){return {arrayBuffer(){reading=true;return read.promise;}};}}
  const f=fixture(),work=f.api.sendFile(new SlowFile([new Uint8Array([1,2,3])],'slow-remote.bin'),message('remote-cancel-file'),target());work.catch(()=>{});await settle();assert.equal(reading,true);
  f.dc().receive({type:'FILECANCEL',payload:{transferId:'wrong-transfer',reason:'Unrelated'}});await settle();assert.equal(f.api.getProgress()[0].cancelling,false);
  f.dc().receive({type:'FILECANCEL',payload:{transferId:'remote-cancel-file',reason:'Receiver cancelled'}});await settle();assert.equal(f.api.getProgress()[0].cancelling,true);assert.equal(f.api.getSnapshot().busy,true);let retired=false;work.finally(()=>retired=true).catch(()=>{});await settle();assert.equal(retired,false,'an admitted native read remains owned after cancellation');
  read.resolve(new Uint8Array([1,2,3]).buffer);try{await assert.rejects(work,error=>error.deliveryUncertain===true);assert.equal(f.dc().sent.some(v=>v instanceof ArrayBuffer),false);assert.equal(f.wire('fileEnd').length,0);assert.equal(f.requests.some(r=>r.path==='/api/chat/send'&&r.body.status==='Sent'),false);assert.deepEqual(f.api.getProgress(),[]);assert.equal(f.api.getSnapshot().busy,false);}finally{await f.close();}
});

test('remote FILECANCEL releases only its matching file-end ACK wait without a final Sent save',async()=>{
  const f=fixture({autoAck:false}),work=f.api.sendFile(new File(['abc'],'await-ack.txt'),message('ack-cancel-file'),target());work.catch(()=>{});await settle();assert.equal(f.wire('fileEnd').length,1);assert.equal(f.api.getSnapshot().busy,true);let retired=false;work.finally(()=>retired=true).catch(()=>{});
  f.dc().receive({type:'FILECANCEL',payload:{transferId:'different-file'}});await settle();assert.equal(retired,false);assert.equal(f.api.getProgress()[0].cancelling,false);
  f.dc().receive({type:'FILECANCEL',payload:{transferId:'ack-cancel-file'}});try{await assert.rejects(work,error=>error.deliveryUncertain===true);assert.equal(f.wire('fileEnd').length,1);assert.equal(f.requests.some(r=>r.path==='/api/chat/send'&&r.body.status==='Sent'),false);assert.deepEqual(f.api.getProgress(),[]);assert.equal(f.api.getSnapshot().busy,false);assert.match(f.api.getSnapshot().notice,/requested transfer cancellation.*remains owned/);}finally{await f.close();}
});

test('explicit same-peer reconnect waits for the disconnected old run actual incoming save cleanup',async()=>{
  const pending=gate();let saving=false,reconnected=false;const f=fixture({custom:async r=>{if(r.path==='/api/chat/send'&&r.body.mine===false){saving=true;await pending.promise;return json(r.body);}}});let reconnect;
  try{await f.connect();const old=f.dc();old.receive({type:'text',id:'old-incoming-save',payload:{text:'Retained incoming save'}});await settle();assert.equal(saving,true);old.close();assert.equal(f.api.getSnapshot().state,'disconnected');reconnect=f.api.connectSelected().then(value=>{reconnected=true;return value;});await settle();assert.equal(reconnected,false,'explicit reconnect must retain the prior admitted save');assert.equal(f.pcs.length,1,'a successor cannot be created before the old run drains');pending.resolve();assert.equal((await reconnect).status,'ok');assert.equal(f.pcs.length,2);assert.ok(f.pcs[0].closed>0);assert.equal(f.api.getSnapshot().connected,true);assert.equal(f.wire('delivery_ack').some(value=>value.id==='old-incoming-save'&&value.status==='delivered'),false);}finally{pending.resolve();await f.close();await reconnect?.catch(()=>{});}
});

test('remote FILECANCEL is not blocked behind an opposite-direction incoming HTTP save',async()=>{
  const pending=gate();let saving=false,retired=false;const f=fixture({autoAck:false,custom:async r=>{if(r.path==='/api/chat/send'&&r.body.mine===false){saving=true;await pending.promise;return json(r.body);}}}),work=f.api.sendFile(new File(['abc'],'bidirectional.txt'),message('fast-cancel'),target());work.finally(()=>retired=true).catch(()=>{});
  try{await settle();assert.equal(f.wire('fileEnd').length,1);f.dc().receive({type:'text',id:'opposite-incoming-save',payload:{text:'Busy incoming save'}});await settle();assert.equal(saving,true);f.dc().receive({type:'FILECANCEL',payload:{transferId:'fast-cancel'}});await settle();assert.equal(retired,true,'transfer control must retire its matching ACK independently of incoming persistence');await assert.rejects(work,error=>error.deliveryUncertain===true);assert.equal(f.requests.some(r=>r.path==='/api/chat/send'&&r.body.status==='Sent'),false);assert.deepEqual(f.api.getProgress(),[]);}finally{pending.resolve();await f.close();await work.catch(()=>{});}
});

test('cipher observation is passive on the exact active transport and unknown remains unknown',async()=>{const f=fixture();assert.equal(await f.api.observeSecurity(),null);assert.equal(f.pcs.length,0);await f.connect();let reads=0;f.pcs[0].getStats=async()=>{reads++;return new Map([['transport',{type:'transport',dtlsState:'connected',dtlsCipher:'TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256'}],['notconnected',{type:'transport',dtlsState:'connecting',dtlsCipher:'PRIVATE_WRONG'}]]);};const value=await f.api.observeSecurity();assert.equal(reads,1);assert.equal(value.cipher,'TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256');assert.equal(f.api.getSnapshot().security.protocol,'DTLS');f.pcs[0].getStats=async()=>new Map();assert.equal((await f.api.observeSecurity()).cipher,null);assert.doesNotMatch(JSON.stringify(f.api.getSnapshot()),/PRIVATE_WRONG/);await f.close();});
test('delayed getStats stays owned through Stop and cannot publish retired cipher facts',async()=>{const f=fixture();await f.connect();const held=gate();f.pcs[0].getStats=()=>held.promise;const observation=f.api.observeSecurity();let stopped=false;const closing=f.close().then(()=>stopped=true);await settle();assert.equal(stopped,false);held.resolve(new Map([['transport',{type:'transport',dtlsState:'connected',dtlsCipher:'TLS_AES_256_GCM_SHA384'}]]));assert.equal(await observation,null);await closing;assert.equal(f.api.getSnapshot().security,null);});
