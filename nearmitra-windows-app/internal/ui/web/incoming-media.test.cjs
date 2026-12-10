const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const {IncomingMedia}=require('./incoming-media.js');
const copy=value=>JSON.parse(JSON.stringify(value));
const deferred=()=>{let resolve,reject;const promise=new Promise((r,j)=>{resolve=r;reject=j;});return {promise,resolve,reject};};
const flush=async()=>{for(let i=0;i<12;i++)await Promise.resolve();};
function media(camera=true,microphone=true){
 const tracks=[...(camera?[{kind:'video',stops:0,stop(){this.stops++;},addEventListener(){}}]:[]),...(microphone?[{kind:'audio',stops:0,stop(){this.stops++;},addEventListener(){}}]:[])];
 return {getTracks:()=>tracks,getVideoTracks:()=>tracks.filter(t=>t.kind==='video'),getAudioTracks:()=>tracks.filter(t=>t.kind==='audio')};
}
function fixture(){
 const f={visible:true,clock:0,calls:[],captures:[],streams:[],pcs:[],timers:new Map(),sequence:0,revision:0,server:null,errorAction:'',delayAction:'',delayed:null,mediaDelay:null,pcDelay:'',pcDeferred:null};
 const binding={peer_ip:'192.168.1.8',claimed_id:'phone-claim',internet_id:'net-claim',discovery_session:7,resource_id:'windows.media.capture',camera:true,microphone:true,offer_hash:'offer-1'};
 const response=()=>({lease_ms:6000,revision:f.revision,request:copy(f.server)});
 f.offer=(scope={})=>{f.server={id:'request-'+(++f.sequence),state:'pending',reason:'Owner approval required',peer_name:'Phone <untrusted>',binding:{...binding,...scope},expires_at:'2030-01-01T00:01:00Z'};};
 const rpc=async body=>{
  f.calls.push(copy(body));
  f.revision++;
  if(body.action===f.errorAction)throw Error('Backend denied: expired, mismatched or unavailable');
  if(body.action==='attach')return {ui_id:'local-ui',lease_ms:6000,revision:f.revision,request:null};
  if(body.action==='detach')return {lease_ms:6000,revision:f.revision,request:null};
  if(body.action==='decide')f.server.state=body.allow?'approved':'closed';
  if(body.action==='consume')f.server.state='starting';
  if(body.action==='activate')f.server.state='active';
  if(body.action==='cancel')f.server.state='closed';
  let result=response();
  if(body.action==='decide'&&body.allow)result.approval_token='one-use';
  if(body.action==='consume')Object.assign(result,{offer:{sdp:'stored-backend-offer',sdp_type:'offer',stream_type:f.server.binding.camera?'camera':'audio',...(f.wireSessionID?{session_id:f.wireSessionID}:{})},ice:[{candidate:'early',sdp_mid:'0',sdp_mline_index:0}]});
  if(body.action===f.delayAction){f.delayed=deferred();await f.delayed.promise;}
  return result;
 };
 const c=new IncomingMedia({request:rpc,interfaceAvailable:()=>f.visible,now:()=>f.clock,
  setInterval:fn=>{f.interval=fn;return 1;},setTimeout:(fn,ms)=>{const id=++f.sequence;f.timers.set(id,fn);return id;},clearTimeout:id=>f.timers.delete(id),
  isOccupied:()=>false,render:()=>{},
  capture:async constraints=>{f.captures.push(copy(constraints));if(f.mediaDelay)return f.mediaDelay.promise;const stream=media(!!constraints.video,constraints.audio);f.streams.push(stream);return stream;},
  createPeerConnection:()=>{
   const pc={tracks:[],candidates:[],closed:0,connectionState:'new',addTrack(t){this.tracks.push(t);},close(){this.closed++;},
    async setRemoteDescription(value){this.remoteDescription=value;if(f.pcDelay==='remote'){f.pcDeferred=deferred();await f.pcDeferred.promise;}},
    async addIceCandidate(value){this.candidates.push(value);},async createAnswer(){if(f.pcDelay==='answer'){f.pcDeferred=deferred();await f.pcDeferred.promise;}return {sdp:'approved-answer',type:'answer'};},
    async setLocalDescription(value){this.localDescription=value;if(f.pcDelay==='local'){f.pcDeferred=deferred();await f.pcDeferred.promise;}}
   };f.pcs.push(pc);return pc;
  }});
 f.controller=c;f.ready=async(scope)=>{await c.start();f.offer(scope);await c.tick();};
 return f;
}
test('absent or hidden approval UI never attaches or captures',async()=>{
 const f=fixture();f.visible=false;await f.controller.start();await f.controller.tick();
 assert.equal(f.calls.length,0);assert.equal(f.captures.length,0);
 f.visible=true;await f.controller.tick();assert.equal(f.calls[0].action,'attach');
 f.visible=false;await f.controller.tick();assert.equal(f.calls.at(-1).action,'detach');
});
test('receiving and polling a pending offer never captures; explicit denial closes it',async()=>{
 const f=fixture();await f.ready();await f.controller.tick();await f.controller.tick();assert.equal(f.captures.length,0);
 await f.controller.decide(false);assert.equal(f.server.state,'closed');assert.equal(f.captures.length,0);
 assert.equal(f.calls.filter(c=>c.action==='decide').length,1);
});
test('audio-only approval consumes backend decision before exact-scope capture and answer',async()=>{
 const f=fixture();await f.ready({camera:false,microphone:true});await f.controller.decide(true);
 assert.deepEqual(f.captures,[{video:false,audio:true}]);assert.equal(f.pcs.length,1);
 assert.equal(f.pcs[0].tracks.length,1);assert.equal(f.pcs[0].tracks[0].kind,'audio');
 assert.equal(f.pcs[0].remoteDescription.sdp,'stored-backend-offer');assert.equal(f.pcs[0].candidates[0].candidate,'early');
 const actions=f.calls.map(c=>c.action);assert.ok(actions.indexOf('consume')<actions.indexOf('activate'));assert.equal(f.calls.filter(c=>c.action==='signal'&&c.signal.type==='stream_answer').length,1);
 assert.equal(f.calls.find(c=>c.action==='consume').binding.internet_id,'net-claim');
});
test('double-click and replayed Allow cannot send duplicate decisions or captures',async()=>{
 const f=fixture();await f.ready();f.delayAction='decide';const first=f.controller.decide(true);await flush();
 await f.controller.decide(true);assert.equal(f.calls.filter(c=>c.action==='decide').length,1);
 f.delayed.resolve();await first;await f.controller.decide(true);assert.equal(f.captures.length,1);
 assert.equal(f.calls.filter(c=>c.action==='signal'&&c.signal.type==='stream_answer').length,1);
});
test('cancel during browser permission wait stops the late returned stream before PC creation',async()=>{
 const f=fixture();await f.ready();f.mediaDelay=deferred();const pending=f.controller.decide(true);await flush();
 assert.equal(f.captures.length,1);await f.controller.stop('Owner cancelled');const late=media();f.mediaDelay.resolve(late);await pending;
 assert.ok(late.getTracks().every(t=>t.stops===1));assert.equal(f.pcs.length,0);assert.equal(f.calls.filter(c=>c.action==='signal').length,0);
});
test('late backend activate after Stop cannot attach or answer',async()=>{
 const f=fixture();await f.ready();f.delayAction='activate';const pending=f.controller.decide(true);await flush();await f.controller.stop('Stopped');f.delayed.resolve();await pending;
 assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));assert.equal(f.pcs.length,0);assert.equal(f.calls.filter(c=>c.action==='signal').length,0);
});
for(const stage of ['consume','activate'])test('backend rejects stale identity/expiry at '+stage+'; no answer survives',async()=>{
 const f=fixture();await f.ready();f.errorAction=stage;await f.controller.decide(true);
 assert.equal(f.calls.filter(c=>c.action==='signal').length,0);assert.equal(f.controller.session,null);
 if(stage==='consume')assert.equal(f.captures.length,0);else assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));
});
for(const stage of ['remote','answer','local'])test('Stop during '+stage+' await releases owned tracks and sends no late answer',async()=>{
 const f=fixture();await f.ready();f.pcDelay=stage;const pending=f.controller.decide(true);await flush();assert.ok(f.pcDeferred);await f.controller.stop('Stopped');f.pcDeferred.resolve();await pending;
 assert.equal(f.calls.filter(c=>c.action==='signal').length,0);assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));assert.equal(f.pcs[0].closed,1);
});
test('unexpected provider video in audio-only scope is stopped and never attached',async()=>{
 const f=fixture();await f.ready({camera:false});const extra=media(true,true);f.mediaDelay=deferred();f.mediaDelay.resolve(extra);await f.controller.decide(true);
 assert.equal(f.pcs.length,0);assert.ok(extra.getTracks().every(t=>t.stops===1));assert.equal(f.controller.session,null);
});
test('failed heartbeat and local lease watchdog fail closed and never stop unrelated media',async()=>{
 const f=fixture(),unrelated=media();await f.ready();await f.controller.decide(true);f.errorAction='status';await f.controller.tick();
 assert.equal(f.controller.session,null);assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));assert.ok(unrelated.getTracks().every(t=>t.stops===0));
 const g=fixture();await g.ready();await g.controller.decide(true);g.clock=6001;g.timers.get(g.controller.watchdog)();await flush();
 assert.equal(g.controller.session,null);assert.equal(g.controller.uiID,'');assert.ok(g.streams[0].getTracks().every(t=>t.stops===1));
});
test('remote Stop must match current observed peer and claimed identity',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);
 const event={peer_ip:'192.168.1.8',header:{type:'stream_stopped',sender_id:'wrong',internet_device_id:'net-claim'}};
 assert.equal(await f.controller.handleSignal(event),false);assert.notEqual(f.controller.session,null);
 event.header.sender_id='phone-claim';assert.equal(await f.controller.handleSignal(event),true);assert.equal(f.controller.session,null);
});
test('legacy Android ICE may omit optional internet identity but cannot contradict it',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);
 const event={peer_ip:'192.168.1.8',header:{type:'stream_ice',sender_id:'phone-claim',candidate:'legacy-ice',sdp_mid:'0',sdp_mline_index:0}};
 assert.equal(await f.controller.handleSignal(event),true);assert.equal(f.pcs[0].candidates.at(-1).candidate,'legacy-ice');
 event.header.internet_device_id='other-claim';assert.equal(await f.controller.handleSignal(event),false);
 assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='legacy-ice').length,1);assert.notEqual(f.controller.session,null);
});

function sessionSignal(type,sessionID,candidate='session-candidate'){
 const header={type,sender_id:'phone-claim',internet_device_id:'net-claim',candidate,sdp_mid:'0',sdp_mline_index:0};
 if(sessionID!==undefined)header.session_id=sessionID;
 return {peer_ip:'192.168.1.8',header};
}
for(const type of ['stream_ice','stream_stopped','stream_reset','stream_ended','stream_rejected'])test('explicit session contradiction is handed off without incoming effects: '+type,async()=>{
 const f=fixture();f.wireSessionID='approved-wire';await f.ready();await f.controller.decide(true);
 const current=f.controller.session,pc=f.pcs[0],candidates=pc.candidates.length,calls=f.calls.length;
 assert.equal(await f.controller.handleSignal(sessionSignal(type,'different-wire')),false);
 assert.equal(f.controller.session,current);assert.equal(pc.candidates.length,candidates);assert.equal(pc.closed,0);assert.equal(f.calls.length,calls);
 assert.ok(current.stream.getTracks().every(t=>t.stops===0));
});
for(const form of ['wire','local','empty','absent'])test('explicit session binding preserves accepted ICE: '+form,async()=>{
 const f=fixture();f.wireSessionID='approved-wire';await f.ready();await f.controller.decide(true);
 const ids={wire:'approved-wire',local:f.controller.request.id,empty:'',absent:undefined};
 const before=f.pcs[0].candidates.length;
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice',ids[form],'accepted-'+form)),true);
 assert.equal(f.pcs[0].candidates.length,before+1);assert.equal(f.pcs[0].candidates.at(-1).candidate,'accepted-'+form);
 assert.ok(f.streams[0].getTracks().every(t=>t.stops===0));
});
test('explicit session binding preserves wire, local and empty legacy Stop',async()=>{
 for(const form of ['wire','local','empty']){
  const f=fixture();f.wireSessionID='approved-wire';await f.ready();await f.controller.decide(true);
  const ids={wire:'approved-wire',local:f.controller.request.id,empty:''};
  assert.equal(await f.controller.handleSignal(sessionSignal('stream_stopped',ids[form])),true);
  assert.equal(f.controller.session,null);assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));
 }
});
test('explicit session binding is fixed by the consumed offer',async()=>{
 const f=fixture();f.wireSessionID='original-wire';await f.ready();await f.controller.decide(true);
 const current=f.controller.session;f.wireSessionID='later-unconsumed-wire';
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice','original-wire','original')),true);
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice','later-unconsumed-wire','later')),false);
 assert.equal(f.controller.session,current);assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='original').length,1);
 assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='later').length,0);
});
test('pre-consume explicit ICE is tentative until the stored offer resolves its session',async()=>{
 const f=fixture();f.wireSessionID='approved-wire';await f.ready();f.delayAction='consume';
 const approve=f.controller.decide(true);await flush();assert.equal(f.controller.session,null);assert.equal(f.captures.length,0);
 const localID=f.controller.request.id;
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice','approved-wire','matching-race')),false);
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice','wrong-wire','wrong-race')),false);
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice',localID,'local-race')),true);
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice',undefined,'legacy-race')),true);
 assert.equal(f.captures.length,0);
 f.delayed.resolve();await approve;
 for(const candidate of ['matching-race','local-race','legacy-race'])assert.equal(f.pcs[0].candidates.filter(c=>c.candidate===candidate).length,1);
 assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='wrong-race').length,0);
 assert.equal(f.controller.earlyCandidates.length,0);assert.equal(f.captures.length,1);
});
test('pre-consume unknown explicit Stop cannot cancel an approved request',async()=>{
 const f=fixture();f.wireSessionID='approved-wire';await f.ready();f.delayAction='consume';
 const approve=f.controller.decide(true);await flush();const current=f.controller.request,calls=f.calls.length;
 for(const type of ['stream_stopped','stream_reset','stream_ended','stream_rejected'])assert.equal(await f.controller.handleSignal(sessionSignal(type,'unknown-wire')),false);
 assert.equal(f.controller.request,current);assert.equal(f.calls.length,calls);assert.equal(f.captures.length,0);
 f.delayed.resolve();await approve;assert.notEqual(f.controller.session,null);assert.equal(f.captures.length,1);
});
test('pre-consume unknown explicit ICE is bounded without cancelling on overflow',async()=>{
 const f=fixture();await f.ready();f.server.state='approved';await f.controller.tick();
 const current=f.controller.request,calls=f.calls.length;
 for(let i=0;i<40;i++)assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice','unknown-'+i,'candidate-'+i)),false);
 assert.equal(f.controller.earlyCandidates.length,32);assert.equal(f.controller.request,current);assert.equal(f.controller.request.state,'approved');
 assert.equal(f.calls.length,calls);assert.equal(f.captures.length,0);
});
test('pre-consume tentative ICE cannot consume the confirmed candidate budget',async()=>{
 const f=fixture();await f.ready();f.server.state='approved';await f.controller.tick();
 for(let i=0;i<32;i++)await f.controller.handleSignal(sessionSignal('stream_ice','unconfirmed-'+i,'tentative-'+i));
 const current=f.controller.request,calls=f.calls.length;
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice',current.id,'confirmed-local')),true);
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice',undefined,'confirmed-legacy')),true);
 assert.equal(f.controller.request,current);assert.equal(f.controller.request.state,'approved');assert.equal(f.calls.length,calls);
 assert.equal(f.controller.earlyCandidates.length,32);
 for(const candidate of ['confirmed-local','confirmed-legacy'])assert.equal(f.controller.earlyCandidates.filter(c=>c.candidate===candidate).length,1);
 assert.equal(f.captures.length,0);
});
test('pre-consume tentative ICE stores bounded signaling fields only',async()=>{
 const f=fixture();await f.ready();f.server.state='approved';await f.controller.tick();
 for(const mutate of [h=>h.candidate='',h=>h.candidate='x'.repeat(4097),h=>h.candidate='Ã©'.repeat(2049),h=>h.session_id='x'.repeat(129),h=>h.session_id='Ã©'.repeat(65),h=>h.session_id={},h=>h.sdp_mid='x'.repeat(129),h=>h.sdp_mid='Ã©'.repeat(65),h=>h.sdp_mline_index=-1,h=>h.sdp_mline_index=33,h=>h.sdp_mline_index=0.5]){
  const event=sessionSignal('stream_ice','unconfirmed-wire');mutate(event.header);
  assert.equal(await f.controller.handleSignal(event),false);
 }
 assert.equal(f.controller.earlyCandidates.length,0);assert.equal(f.controller.request.state,'approved');
 const event=sessionSignal('stream_ice','unconfirmed-wire','bounded');event.header.unrelated_payload='not part of ICE';
 assert.equal(await f.controller.handleSignal(event),false);assert.equal(f.controller.earlyCandidates.length,1);
 assert.deepEqual(Object.keys(f.controller.earlyCandidates[0]).sort(),['candidate','sdp_mid','sdp_mline_index','session_id','type']);
});
test('explicit session events from an old request cannot affect a same-peer restart',async()=>{
 const f=fixture();f.wireSessionID='old-wire';await f.ready();await f.controller.decide(true);const old=f.controller.session;
 await f.controller.stop();f.wireSessionID='new-wire';f.offer({offer_hash:'new-offer'});await f.controller.tick();await f.controller.decide(true);
 const current=f.controller.session,pc=f.pcs.at(-1),candidates=pc.candidates.length,calls=f.calls.length;
 assert.notEqual(current.id,old.id);
 for(const oldID of ['old-wire',old.id])for(const type of ['stream_ice','stream_stopped'])assert.equal(await f.controller.handleSignal(sessionSignal(type,oldID,'old-candidate')),false);
 assert.equal(f.controller.session,current);assert.equal(pc.candidates.length,candidates);assert.equal(f.calls.length,calls);assert.equal(pc.closed,0);
 assert.ok(current.stream.getTracks().every(t=>t.stops===0));
});
test('ICE arriving while consume reply is pending is retained for that approved request',async()=>{
 const f=fixture();await f.ready();f.delayAction='consume';const approve=f.controller.decide(true);await flush();assert.equal(f.controller.session,null);
 const event={peer_ip:'192.168.1.8',header:{type:'stream_ice',sender_id:'phone-claim',candidate:'consume-race'}};
 assert.equal(await f.controller.handleSignal(event),true);f.delayed.resolve();await approve;
 assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='consume-race').length,1);assert.equal(f.controller.earlyCandidates.length,0);
});
test('pre-session ICE is bounded and discarded on Stop, replacement request and detach',async()=>{
 const f=fixture();await f.ready();f.server.state='approved';await f.controller.tick();
 const event={peer_ip:'192.168.1.8',header:{type:'stream_ice',sender_id:'phone-claim',candidate:'old'}};
 await f.controller.handleSignal(event);assert.equal(f.controller.earlyCandidates.length,1);f.offer();await f.controller.tick();assert.equal(f.controller.earlyCandidates.length,0);
 f.server.state='approved';await f.controller.tick();for(let i=0;i<33;i++)await f.controller.handleSignal(event);assert.equal(f.controller.request.state,'closed');assert.equal(f.controller.earlyCandidates.length,0);
 f.offer();await f.controller.tick();f.server.state='approved';await f.controller.tick();await f.controller.handleSignal(event);await f.controller.detach();assert.equal(f.controller.earlyCandidates.length,0);
});
test('backend closed snapshot terminates local capture and a new request starts fresh',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);const first=f.controller.session;f.server.state='closed';await f.controller.tick();
 assert.equal(f.controller.session,null);assert.equal(first.pc.closed,1);
 f.offer({offer_hash:'offer-new'});await f.controller.tick();await f.controller.decide(true);assert.notEqual(f.controller.session.id,first.id);assert.equal(f.captures.length,2);
 first.pc.onconnectionstatechange?.();assert.notEqual(f.controller.session,null);
});
test('a delayed older status cannot overwrite consumed or active authorization',async()=>{
 const f=fixture();await f.ready();f.delayAction='status';const status=f.controller.tick();await flush();const old=f.delayed;f.delayAction='';
 await f.controller.decide(true);const revision=f.controller.revision;assert.equal(f.controller.request.state,'active');old.resolve();await status;
 assert.equal(f.controller.request.state,'active');assert.equal(f.controller.revision,revision);assert.ok(f.streams[0].getTracks().every(t=>t.stops===0));
});
test('delayed replies do not extend the local Go-lease watchdog',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);f.delayAction='status';const status=f.controller.tick();await flush();f.clock=5500;f.delayed.resolve();await status;
 assert.equal(f.controller.deadline,6000);f.clock=6001;f.timers.get(f.controller.watchdog)();await flush();assert.equal(f.controller.session,null);assert.equal(f.controller.uiID,'');
});
test('a reply with only one second remaining cannot extend the aged Go lease',()=>{
 const f=fixture();f.clock=4500;f.controller.apply({revision:1,lease_ms:1000,_leaseDeadline:5500,request:null});assert.equal(f.controller.deadline,5500);
 f.clock=4750;f.controller.apply({revision:2,lease_ms:1000,_leaseDeadline:5500,request:null});assert.equal(f.controller.deadline,5500);
});
test('a consume response arriving after its lease cannot start capture',async()=>{
 const f=fixture();await f.ready();f.delayAction='consume';const approve=f.controller.decide(true);await flush();f.clock=6001;f.delayed.resolve();await approve;
 assert.equal(f.captures.length,0);assert.equal(f.controller.session,null);
});
test('late old ICE failure cannot stop a newer request on the same peer',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);const old=f.pcs[0];f.delayAction='signal';old.onicecandidate({candidate:{candidate:'old-delayed',sdpMid:'0',sdpMLineIndex:0}});await flush();const delayed=f.delayed;f.delayAction='';
 f.offer({offer_hash:'new-offer'});await f.controller.tick();await f.controller.decide(true);const current=f.controller.session;delayed.reject(Error('old ICE failed'));await flush();
 assert.equal(f.controller.session,current);assert.ok(current.stream.getTracks().every(t=>t.stops===0));
});
test('an old decision error cannot cancel a different pending request',async()=>{
 const f=fixture();await f.ready();f.delayAction='decide';const old=f.controller.decide(true);await flush();const delayed=f.delayed;f.delayAction='';f.offer({offer_hash:'different'});await f.controller.tick();const id=f.controller.request.id;
 delayed.reject(Error('old decision failed'));await old;assert.equal(f.controller.request.id,id);assert.equal(f.controller.request.state,'pending');assert.equal(f.captures.length,0);
});
test('an old cancel transport failure cannot detach a newly pending request',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);f.delayAction='cancel';const stop=f.controller.stop();await flush();const delayed=f.delayed;f.delayAction='';f.offer({offer_hash:'new'});await f.controller.tick();const id=f.controller.request.id;
 delayed.reject(Error('old cancel failed'));await stop;assert.equal(f.controller.uiID,'local-ui');assert.equal(f.controller.request.id,id);assert.equal(f.controller.request.state,'pending');
});
test('raw offer integration contains no capture and owner ICE/Stop is handled before old filter',()=>{
 const app=fs.readFileSync(path.join(__dirname,'app.js'),'utf8'),html=fs.readFileSync(path.join(__dirname,'index.html'),'utf8');
 const handler=app.slice(app.indexOf('async function handleIncomingStreamOffer(sig)'),app.indexOf('function initIncomingMediaAuthorization()'));
 assert.doesNotMatch(handler,/getUserMedia|addTrack|createAnswer/);assert.match(app,/initIncomingMediaAuthorization\(\);/);
 assert.ok(app.indexOf('incomingMediaController.handleSignal(sig)')<app.indexOf("if(hdr.type.startsWith('wireless_audio_'))"));
 assert.match(html,/src="incoming-media.js"/);assert.match(html,/id="incomingMediaDeny"/);assert.match(app,/Identity: UNVERIFIED/);
 assert.doesNotMatch(app,/Auto-authorized for local camera\/audio stream|you can choose "Always Trust"/);
 assert.match(app,/never bypasses explicit one-request Windows camera\/mic approval/);
});
function browserAdapter(nodes){
 const app=fs.readFileSync(path.join(__dirname,'app.js'),'utf8'),source=app.slice(app.indexOf('function initIncomingMediaAuthorization()'),app.indexOf('function disconnectRemoteCctv('));
 const effects={started:0,stopped:0,decisions:[],toasts:[],roles:[],visionStarts:0,visionStops:0};
 const context=vm.createContext({incomingMediaController:null,NearMitraIncomingMedia:{IncomingMedia:class {constructor(o){this.o=o;}start(){effects.started++;}stop(){effects.stopped++;}decide(allow){effects.decisions.push(allow);}}},
  document:{visibilityState:'visible',getElementById:id=>nodes[id]||null,activeElement:{focus(){}},addEventListener(){}},
  navigator:{mediaDevices:{getUserMedia(){throw Error('No real media in adapter test');}}},window:{addEventListener(){}},showToast:message=>effects.toasts.push(message),
  cctvStreamRole:'host',setStreamerRole:role=>effects.roles.push(role),startCctvVisionPipeline:()=>effects.visionStarts++,stopCctvVisionPipeline:()=>effects.visionStops++});
 vm.runInContext(source+';initIncomingMediaAuthorization();',context);return {context,effects};
}
test('browser adapter refuses to attach when approval controls are absent',()=>{
 const {context,effects}=browserAdapter({});assert.equal(context.incomingMediaController,null);assert.equal(effects.started,0);
});
test('existing-style dialog renders peer as text and active Stop remains reachable',()=>{
 const ids=['incomingMediaDialog','incomingMediaSummary','incomingMediaAllow','incomingMediaDeny','incomingMediaCancel','incomingMediaSession','incomingMediaStatus','incomingMediaStop'],nodes=Object.fromEntries(ids.map(id=>[id,{style:{},focus(){},addEventListener(){}}]));
 const {context,effects}=browserAdapter(nodes),controller=context.incomingMediaController;assert.equal(effects.started,1);assert.equal(controller.o.interfaceAvailable(),true);
 const pending={id:'request',state:'pending',peer_name:'<script>untrusted</script>',expires_at:'2030-01-01T00:00:00Z',binding:{camera:false,microphone:true,claimed_id:'claim',peer_ip:'192.168.1.8'}};
 controller.o.render({request:pending,action:null,busy:true,message:'Waiting'});assert.equal(nodes.incomingMediaDialog.style.display,'flex');assert.match(nodes.incomingMediaSummary.textContent,/<script>untrusted<\/script>.*Windows microphone/);assert.equal(nodes.incomingMediaSummary.innerHTML,undefined);
 nodes.incomingMediaDeny.onclick();assert.deepEqual(effects.decisions,[false]);
 controller.o.render({request:{...pending,state:'active'},action:null,busy:true,message:'Approved capture'});assert.equal(nodes.incomingMediaDialog.style.display,'none');assert.equal(nodes.incomingMediaSession.style.display,'block');assert.equal(nodes.incomingMediaStop.disabled,false);nodes.incomingMediaStop.onclick();assert.equal(effects.stopped,1);
});
test('incoming preview cleanup only clears its own video and leaves manual media untouched',()=>{
 const ids=['incomingMediaDialog','incomingMediaSummary','incomingMediaAllow','incomingMediaDeny','incomingMediaCancel','incomingMediaSession','incomingMediaStatus','incomingMediaStop','localCctvVideo'],nodes=Object.fromEntries(ids.map(id=>[id,{style:{},focus(){},addEventListener(){},play:async()=>{}}]));
 const {context,effects}=browserAdapter(nodes),owned=media(),manual=media();
 context.incomingMediaController.o.preview(owned,{camera:true});assert.equal(nodes.localCctvVideo.srcObject,owned);assert.deepEqual(effects.roles,['host']);
 nodes.localCctvVideo.srcObject=manual;context.incomingMediaController.o.clearPreview(owned);assert.equal(nodes.localCctvVideo.srcObject,manual);assert.equal(effects.visionStops,0);
 nodes.localCctvVideo.srcObject=owned;context.incomingMediaController.o.clearPreview(owned);assert.equal(nodes.localCctvVideo.srcObject,null);assert.equal(effects.visionStops,1);assert.ok(manual.getTracks().every(t=>t.stops===0));
});
function cctvHelpers(){
 const app=fs.readFileSync(path.join(__dirname,'app.js'),'utf8'),nodes=Object.fromEntries(['localCctvVideo','remoteCctvVideo','cctvPlaceholder','cctvStatusBadge','cctvLiveDot'].map(id=>[id,{style:{display:'none'},srcObject:null,classList:{active:false,add(){this.active=true;},remove(){this.active=false;}}}]));
 const context=vm.createContext({incomingMediaController:null,localHostCameraStream:null,remoteCctvStream:null,cctvStreamRole:'remote',isRemoteCctvConnected:false,
  document:{getElementById:id=>nodes[id]||null,querySelector:()=>null,fullscreenElement:null},populateCctvPeerSelect(){}});
 vm.runInContext(app.slice(app.indexOf('function getApprovedIncomingCameraStream()'),app.indexOf('async function toggleHostCameraStream()'))+app.slice(app.indexOf('function getActiveCctvStream()'),app.indexOf('function toggleCctvRecording()')),context);return {context,nodes};
}
test('host view and snapshot/record source reuse only the current approved camera stream',()=>{
 const {context:c,nodes}=cctvHelpers(),stream=media(),session={stream,binding:{camera:true}};
 c.incomingMediaController={session,stream,request:{state:'active'},current:s=>s===session};c.setStreamerRole('host');
 assert.equal(nodes.localCctvVideo.srcObject,stream);assert.equal(nodes.localCctvVideo.style.display,'block');assert.equal(nodes.cctvPlaceholder.style.display,'none');assert.equal(nodes.cctvLiveDot.classList.active,true);assert.match(nodes.cctvStatusBadge.innerText,/Approved Incoming Camera/);
 assert.equal(c.getActiveCctvStream().stream,stream);nodes.localCctvVideo.style.display='none';assert.equal(c.getActiveCctvStream().stream,stream);
 nodes.localCctvVideo.style.display='block';c.incomingMediaController.request.state='closed';assert.equal(c.getActiveCctvStream(),null);c.setStreamerRole('host');assert.equal(nodes.localCctvVideo.style.display,'none');assert.equal(nodes.cctvPlaceholder.style.display,'flex');assert.equal(nodes.cctvLiveDot.classList.active,false);
 c.incomingMediaController.request.state='active';session.binding.camera=false;assert.equal(c.getActiveCctvStream(),null);
 const manual=media();c.localHostCameraStream=manual;assert.equal(c.getActiveCctvStream().stream,manual);assert.ok(manual.getTracks().every(t=>t.stops===0));
});

function journalFixture(){
 const f=fixture(),original=f.controller.o.request;
 f.journalItems=[];f.journalOldest=1;f.journalReads=[];f.journalTransport=[];f.journalFailure=null;f.journalHold=null;f.journalModify=null;
 const metadata=(request,after=0)=>({version:1,requestID:request?.id,oldest:f.journalOldest,latest:f.journalItems.length,cursor:after,resync:false});
 f.controller.o.request=async(body,options)=>{
  f.journalTransport.push({body:copy(body),options:options?copy(options):undefined});
  if(body.action==='events'){
   f.calls.push(copy(body));f.journalReads.push(copy(body));
   const request=copy(f.server),meta=metadata(request,body.after),items=f.journalItems.slice(body.after,body.after+16).map(copy);
   meta.cursor=body.after+items.length;
   let result={revision:f.revision,lease_ms:6000,request,ice:items,_mediaEvents:meta};
   const failure=f.journalFailure,hold=f.journalHold;
   if(f.journalModify)result=f.journalModify(result,body);
   if(hold)await hold(body,result);
   if(failure)throw typeof failure==='function'?failure(body):failure;
   return result;
  }
  const result=await original(body);
  if(body.action==='attach')result._mediaEvents={version:1};
  if(body.action==='consume'){
   delete result.ice;
   result._mediaEvents=metadata(result.request,0);
   if(f.journalConsumeModify)f.journalConsumeModify(result);
  }
  return result;
 };
 f.journalICE=(candidate='journal-ice')=>({type:'stream_ice',candidate,sdp_mid:'0',sdp_mline_index:0});
 f.finishRead=async()=>{const pending=f.controller.session?.eventRead;if(pending)await pending;await flush();};
 return f;
}

test('journal attach negotiates once and reads only after remote SDP before answering',async()=>{
 const f=journalFixture();f.journalItems=[f.journalICE('journal-first')];
 f.journalHold=async()=>{assert.ok(f.pcs[0].remoteDescription);assert.equal(f.calls.filter(c=>c.action==='signal'&&c.signal.type==='stream_answer').length,0);};
 await f.ready();await f.controller.decide(true);
 assert.deepEqual(f.journalTransport.find(c=>c.body.action==='attach').options,{events:1});
 assert.equal(f.controller.eventVersion,1);assert.equal(f.controller.session.eventCursor,1);
 assert.deepEqual(f.pcs[0].candidates.map(c=>c.candidate),['journal-first']);
 assert.equal(f.journalReads[0].after,0);assert.equal(f.journalReads[0].request_id,f.controller.request.id);
 for(const item of f.journalTransport.filter(c=>c.body.action!=='attach'))assert.equal(item.options,undefined);
});

test('journal absent attach acknowledgement keeps the existing legacy flow',async()=>{
 const f=fixture();await f.ready();await f.controller.decide(true);
 assert.equal(f.controller.eventVersion,0);assert.equal(f.calls.filter(c=>c.action==='events').length,0);
 assert.equal(f.pcs[0].candidates[0].candidate,'early');
 assert.equal(await f.controller.handleSignal(sessionSignal('stream_ice',undefined,'legacy-live')),true);
 assert.equal(f.pcs[0].candidates.at(-1).candidate,'legacy-live');
});

test('journal invalid attach acknowledgement fails closed before capture',async()=>{
 const f=fixture(),original=f.controller.o.request;
 f.controller.o.request=async(body,options)=>{const result=await original(body,options);if(body.action==='attach')result._mediaEvents={version:2};return result;};
 await f.controller.start();assert.equal(f.controller.uiID,'');assert.equal(f.captures.length,0);assert.equal(f.controller.session,null);
});

test('journal consume rejects mixed delivery or malformed metadata before capture',async()=>{
 for(const mutate of [r=>r.ice=[{candidate:'legacy-mixed'}],r=>delete r._mediaEvents,r=>r._mediaEvents.requestID='another-request',r=>r._mediaEvents.cursor=1,r=>r._mediaEvents.oldest=2,r=>r._mediaEvents.resync=true]){
  const f=journalFixture();f.journalConsumeModify=mutate;await f.ready();await f.controller.decide(true);
  assert.equal(f.captures.length,0);assert.equal(f.controller.session,null);assert.equal(f.calls.filter(c=>c.action==='signal').length,0);
 }
});

test('journal bounded batches advance only once and sequential empty reads do not duplicate ICE',async()=>{
 const f=journalFixture();f.journalItems=Array.from({length:32},(_,i)=>f.journalICE('candidate-'+(i+1)));
 await f.ready();await f.controller.decide(true);
 assert.deepEqual(f.journalReads.map(c=>c.after),[0,16]);assert.equal(f.controller.session.eventCursor,32);assert.equal(f.pcs[0].candidates.length,32);
 await f.controller.readEvents(f.controller.session);
 assert.deepEqual(f.journalReads.map(c=>c.after),[0,16,32]);assert.equal(f.pcs[0].candidates.length,32);
});

test('journal lost reply retries the same cursor on a later heartbeat without duplicate application',async()=>{
 const f=journalFixture();f.journalItems=[f.journalICE('retained-event')];f.journalFailure=Error('simulated transport loss');
 await f.ready();await f.controller.decide(true);assert.notEqual(f.controller.session,null);assert.equal(f.controller.session.eventCursor,0);
 assert.equal(f.pcs[0].candidates.length,0);f.journalFailure=null;
 await f.controller.tick();await f.finishRead();
 assert.deepEqual(f.journalReads.map(c=>c.after),[0,0]);assert.equal(f.controller.session.eventCursor,1);
 assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='retained-event').length,1);
});

test('journal has one reader while slow candidate application does not block heartbeats',async()=>{
 const f=journalFixture();await f.ready();await f.controller.decide(true);const s=f.controller.session,gate=deferred(),originalAdd=f.pcs[0].addIceCandidate;
 f.journalItems=[f.journalICE('slow-apply')];f.pcs[0].addIceCandidate=async value=>{await gate.promise;return originalAdd.call(f.pcs[0],value);};
 const first=f.controller.readEvents(s);await flush();const reads=f.journalReads.length,second=f.controller.readEvents(s);
 f.clock=1000;await f.controller.tick();assert.equal(f.controller.polling,false);assert.equal(f.journalReads.length,reads);
 assert.equal(f.controller.deadline,7000);assert.equal(s.eventCursor,0);
 gate.resolve();await Promise.all([first,second]);assert.equal(s.eventCursor,1);
 assert.equal(f.pcs[0].candidates.filter(c=>c.candidate==='slow-apply').length,1);
});

test('journal event reads do not apply snapshots or extend the local authorization deadline',async()=>{
 const f=journalFixture();await f.ready();await f.controller.decide(true);
 const deadline=f.controller.deadline,revision=f.controller.revision,timers=f.timers.size,s=f.controller.session;
 f.clock=1000;f.journalItems=[f.journalICE('read-only-event')];
 f.journalModify=r=>({...r,revision:revision+1000,lease_ms:6000});
 await f.controller.readEvents(s);
 assert.equal(f.controller.deadline,deadline);assert.equal(f.controller.revision,revision);assert.equal(f.timers.size,timers);
 assert.equal(s.eventCursor,1);assert.notEqual(f.controller.session,null);
});

test('journal HTTP resync and malformed batches stop only the owning current capture',async()=>{
 const invalid=[r=>delete r._mediaEvents,r=>r._mediaEvents.version=2,r=>r._mediaEvents.requestID='different',r=>r._mediaEvents.cursor=-1,r=>r._mediaEvents.cursor=0.5,r=>r._mediaEvents.cursor=Number.MAX_SAFE_INTEGER+1,r=>r._mediaEvents.oldest=0,r=>r._mediaEvents.latest=-1,r=>r._mediaEvents.latest=0,r=>r._mediaEvents.cursor=0,r=>r._mediaEvents.oldest=2,r=>r._mediaEvents.resync=true,r=>r.ice=Array.from({length:17},()=>fillerICE()),r=>r.ice[0].candidate='',r=>r.ice[0].candidate='Ã©'.repeat(2049),r=>r.ice[0].type='stream_offer'];
 function fillerICE(){return {type:'stream_ice',candidate:'invalid-batch',sdp_mid:'0',sdp_mline_index:0};}
 for(const mutate of invalid){
  const f=journalFixture();await f.ready();await f.controller.decide(true);const unrelated=media();
  f.journalItems=[f.journalICE('not-applied')];f.journalModify=r=>{mutate(r);return r;};await f.controller.readEvents(f.controller.session);
  assert.equal(f.controller.session,null);assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));assert.ok(unrelated.getTracks().every(t=>t.stops===0));
  assert.equal(f.pcs[0].candidates.length,0);assert.equal(f.calls.filter(c=>c.action==='cancel').length,1);
 }
 for(const after of [0,2]){
  const f=journalFixture();await f.ready();await f.controller.decide(true);const s=f.controller.session;s.eventCursor=after;
  f.journalFailure=Object.assign(Error('resynchronization required'),{status:409,_mediaEvents:{version:1,requestID:s.id,oldest:2,latest:1,cursor:after,resync:true}});
  await f.controller.readEvents(s);assert.equal(f.controller.session,null);assert.equal(s.eventCursor,after);
 }
});

test('journal ICE application failure stops without advancing its failed sequence',async()=>{
 const f=journalFixture();await f.ready();await f.controller.decide(true);const s=f.controller.session;
 f.journalItems=[f.journalICE('failed-event')];f.pcs[0].addIceCandidate=async()=>{throw Error('mock candidate rejected');};
 await f.controller.readEvents(s);assert.equal(s.eventCursor,0);assert.equal(f.controller.session,null);assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));
});

test('journal mode never applies globally queued incoming ICE or Stop a second time',async()=>{
 const f=journalFixture();f.wireSessionID='journal-wire';await f.ready();await f.controller.decide(true);const s=f.controller.session,calls=f.calls.length;
 for(const id of [undefined,'',s.id,'journal-wire'])for(const type of ['stream_ice','stream_stopped','stream_reset','stream_ended','stream_rejected'])assert.equal(await f.controller.handleSignal(sessionSignal(type,id,'global-duplicate')),false);
 assert.equal(f.controller.session,s);assert.equal(f.calls.length,calls);assert.equal(f.pcs[0].candidates.length,0);assert.equal(f.controller.earlyCandidates.length,0);
 f.server.state='closed';await f.controller.tick();assert.equal(f.controller.session,null);assert.ok(f.streams[0].getTracks().every(t=>t.stops===1));
});

test('journal old replies cannot stop or advance a newer request on the same peer',async()=>{
 for(const failure of [null,Object.assign(Error('old resync'),{status:409}),Error('old transport failure')]){
  const f=journalFixture();await f.ready();await f.controller.decide(true);const old=f.controller.session,gate=deferred();
  f.journalHold=async body=>{if(body.request_id===old.id)await gate.promise;};f.journalFailure=failure;
  const read=f.controller.readEvents(old);await flush();await f.controller.stop();
  f.journalFailure=null;f.offer({offer_hash:'new-journal-request'});await f.controller.tick();await f.controller.decide(true);const current=f.controller.session;
  assert.notEqual(current.id,old.id);const calls=f.calls.length;gate.resolve();await read;
  assert.equal(f.controller.session,current);assert.equal(current.eventCursor,0);assert.equal(f.calls.length,calls);assert.ok(current.stream.getTracks().every(t=>t.stops===0));
 }
});

test('journal negotiation persists across Stop and new requests and resets only on detach',async()=>{
 const f=journalFixture();await f.ready();await f.controller.decide(true);await f.controller.stop();
 f.offer({offer_hash:'next-journal-request'});await f.controller.tick();await f.controller.decide(true);
 assert.equal(f.controller.eventVersion,1);assert.equal(f.journalTransport.filter(x=>x.body.action==='attach').length,1);
 await f.controller.detach();assert.equal(f.controller.eventVersion,0);assert.equal(f.controller.uiID,'');
});

function journalBrowserAdapter(){
 const ids=['incomingMediaDialog','incomingMediaSummary','incomingMediaAllow','incomingMediaDeny','incomingMediaCancel','incomingMediaSession','incomingMediaStatus','incomingMediaStop'];
 const nodes=Object.fromEntries(ids.map(id=>[id,{style:{},focus(){},addEventListener(){}}]));
 const result=browserAdapter(nodes);result.context.AbortController=AbortController;result.context.setTimeout=setTimeout;result.context.clearTimeout=clearTimeout;
 return result;
}
test('actual browser adapter negotiates only attach and parses private journal headers',async()=>{
 const {context}=journalBrowserAdapter(),sent=[];
 context.fetch=async(url,options)=>{sent.push({url,options});return {ok:true,status:200,headers:new Headers({'content-type':'application/json','X-NearMitra-Media-Events':'1','X-NearMitra-Media-Request':'request-a','X-NearMitra-Media-Oldest':'1','X-NearMitra-Media-Latest':'2','X-NearMitra-Media-Cursor':'2'}),json:async()=>({revision:1,lease_ms:6000,request:null,ice:[]})};};
 const request=context.incomingMediaController.o.request,result=await request({action:'attach'},{events:1});
 assert.equal(sent[0].options.headers['X-NearMitra-Media-Events'],'1');
 assert.deepEqual(copy(result._mediaEvents),{version:1,requestID:'request-a',oldest:1,latest:2,cursor:2,resync:false});
 await request({action:'events',ui_id:'ui',request_id:'request-a',binding:{},after:2});
 assert.equal(sent[1].options.headers['X-NearMitra-Media-Events'],undefined);assert.equal(JSON.parse(sent[1].options.body).after,2);
});
test('actual browser adapter preserves resync errors and rejects malformed journal headers',async()=>{
 const {context}=journalBrowserAdapter(),request=context.incomingMediaController.o.request;
 context.fetch=async()=>({ok:false,status:409,headers:new Headers({'content-type':'application/json','X-NearMitra-Media-Events':'1','X-NearMitra-Media-Request':'request-a','X-NearMitra-Media-Oldest':'2','X-NearMitra-Media-Latest':'3','X-NearMitra-Media-Cursor':'0','X-NearMitra-Media-Resync':'required'}),json:async()=>({error:'resync required',request:null})});
 await assert.rejects(request({action:'events',after:0}),e=>e.status===409&&e._mediaEvents?.resync===true&&e._mediaEvents.oldest===2);
 for(const [name,value]of [['Events','2'],['Cursor','1.5'],['Latest','9007199254740992'],['Oldest','-1'],['Resync','unknown']]){
  context.fetch=async()=>({ok:true,status:200,headers:new Headers({'content-type':'application/json','X-NearMitra-Media-Events':'1',['X-NearMitra-Media-'+name]:value}),json:async()=>({revision:1,request:null})});
  await assert.rejects(request({action:'attach'},{events:1}),e=>e.status===200);
 }
 context.fetch=async()=>({ok:true,status:200,headers:new Headers({'content-type':'application/json'}),json:async()=>({revision:1,request:null})});
 assert.equal((await request({action:'attach'},{events:1}))._mediaEvents,undefined);
});


test('journal rejects a contradictory response request without applying its candidates',async()=>{
 for(const mutate of [r=>r.request.id='other-request',r=>r.request.binding.camera=false,r=>r.request.state='closed']){
  const f=journalFixture();await f.ready();await f.controller.decide(true);
  f.journalItems=[f.journalICE('not-authorized-by-contradictory-reply')];f.journalModify=r=>{mutate(r);return r;};
  await f.controller.readEvents(f.controller.session);assert.equal(f.controller.session,null);assert.equal(f.pcs[0].candidates.length,0);
 }
});

test('journal commits each applied sequence and leaves a failed later sequence uncommitted',async()=>{
 const f=journalFixture();await f.ready();await f.controller.decide(true);const s=f.controller.session,add=f.pcs[0].addIceCandidate;
 f.journalItems=[f.journalICE('applied-first'),f.journalICE('rejected-second')];
 f.pcs[0].addIceCandidate=async value=>{if(value.candidate==='rejected-second')throw Error('mock second failure');return add.call(f.pcs[0],value);};
 await f.controller.readEvents(s);assert.equal(s.eventCursor,1);assert.equal(f.controller.session,null);
 assert.deepEqual(f.pcs[0].candidates.map(c=>c.candidate),['applied-first']);
});

test('initial journal wait permits the existing heartbeat and Stop discards its late result',async()=>{
 const f=journalFixture(),gate=deferred();f.journalItems=[f.journalICE('late-initial-ice')];f.journalHold=()=>gate.promise;
 await f.ready();const decision=f.controller.decide(true);await flush();const s=f.controller.session;
 assert.ok(s.eventRead);assert.equal(f.calls.filter(c=>c.action==='signal'&&c.signal.type==='stream_answer').length,0);
 f.clock=1000;await f.controller.tick();assert.equal(f.controller.polling,false);assert.equal(f.controller.deadline,7000);
 assert.equal(f.journalReads.length,1);await f.controller.stop();gate.resolve();await decision;
 assert.equal(s.eventCursor,0);assert.equal(f.controller.session,null);assert.equal(f.pcs[0].candidates.length,0);
 assert.equal(f.calls.filter(c=>c.action==='signal'&&c.signal.type==='stream_answer').length,0);
});
