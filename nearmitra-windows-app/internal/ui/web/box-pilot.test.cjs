const {test} = require('node:test'), assert = require('node:assert/strict'), fs = require('node:fs'), vm = require('node:vm');
function browser() {
  const requests = [], pcs = [], elements = new Map();
  function element(id, value = '') {
    const e = { value, style:{}, classList:{add(){},remove(){},toggle(){},contains(){return false;}}, play:async()=>{}, getContext:()=>({clearRect(){}}) };
    elements.set(id,e); return e;
  }
  element('cctvPeerSelect','192.0.2.1'); element('remoteCctvVideo');
  element('boxPilotDirection','right'); element('boxPilotLine','50'); element('boxPilotStatus');
  class PC {
    constructor(){this.signalingState='stable';this.connectionState='new';pcs.push(this);}
    addTransceiver(){} async createOffer(){return {type:'offer',sdp:'fresh offer'};}
    async setLocalDescription(sdp){this.localDescription=sdp;this.signalingState='have-local-offer';}
    async setRemoteDescription(sdp){this.remoteDescription=sdp;this.signalingState='stable';}
    async addIceCandidate(){} close(){this.closed=true;this.connectionState='closed';}
  }
  const ctx = {NearMitraBoxCounter:require('./box-counter.js'), NearMitraTransfers:require('./chat-transfers.js'), NearMitraChat:require('./chat-routing.js'),NearMitraCall:require('./nearby-call.js'),NearMitraAudioCapture:require('./audio-capture.js'),
    crypto:require('node:crypto').webcrypto,performance,console,AbortSignal,RTCPeerConnection:PC,RTCSessionDescription:class {constructor(v){Object.assign(this,v);}},RTCIceCandidate:class{constructor(v){Object.assign(this,v);}},
    localStorage:{getItem:()=>null,setItem(){}},document:{addEventListener(){},getElementById:id=>elements.get(id)||null,querySelectorAll:()=>[]},window:{addEventListener(){}},setInterval:()=>1,clearInterval(){},setTimeout:()=>1,clearTimeout(){},requestAnimationFrame:()=>1,cancelAnimationFrame(){},
    fetch:async(path,options)=>{requests.push({path,body:typeof options?.body==='string'?JSON.parse(options.body):options?.body});return {ok:true};}};
  vm.createContext(ctx);
  for (const name of ['box-pilot.js','app.js']) vm.runInContext(fs.readFileSync(__dirname+'/'+name,'utf8'),ctx);
  vm.runInContext("showToast=message=>{lastToast=message};updateDetailViewForPeer=()=>{};startCctvVisionPipeline=()=>{};appState.peers=[{id:'a',name:'A',ip:'192.0.2.1'},{id:'b',name:'B',ip:'192.0.2.2'}];cctvStreamRole='remote';",ctx);
  return {ctx,requests,pcs,element,elements,run:code=>vm.runInContext(code,ctx)};
}
test('CCTV never falls back from explicitly selected peer to active or first peer',async()=>{
  const b=browser(); b.elements.get('cctvPeerSelect').value='192.0.2.99';
  b.run('appState.activePeer=appState.peers[0]');await b.run('toggleRemoteCctvConnection()');
  assert.equal(b.pcs.length,0);assert.equal(b.requests.length,0);
});
test('actual signaling rejects other peer/old answer; selection closes old PC and ignores late track',async()=>{
  const b=browser();await b.run('toggleRemoteCctvConnection()'); const old=b.pcs[0];
  await b.run("handleIncomingStreamSignal({peer_ip:'192.0.2.2',header:{type:'stream_answer',sdp:'wrong'}})");
  assert.equal(old.remoteDescription,undefined);
  b.elements.get('cctvPeerSelect').value='192.0.2.2'; b.run("onCctvTargetPeerChanged('192.0.2.2')");assert.ok(old.closed);
  await b.run('toggleRemoteCctvConnection()');const current=b.pcs[1];
  old.ontrack({track:{kind:'video'}});assert.equal(b.run('remoteCctvSession.track'),null);
  await b.run("handleIncomingStreamSignal({peer_ip:'192.0.2.2',received:'2000-01-01T00:00:00Z',header:{type:'stream_answer',sdp:'stale'}})");assert.equal(current.remoteDescription,undefined);
  await b.run("handleIncomingStreamSignal({peer_ip:'192.0.2.2',header:{type:'stream_answer',sdp:'current'}})");
  assert.equal(current.remoteDescription.sdp,'current');assert.equal(b.run('remoteCctvSession.accepted'),true);
  await b.run("handleIncomingStreamSignal({peer_ip:'192.0.2.1',header:{type:'stream_stopped'}})");assert.equal(current.closed,undefined);
  await b.run("handleIncomingStreamSignal({peer_ip:'192.0.2.2',header:{type:'stream_rejected',reason:'denied'}})");assert.ok(current.closed);
});
test('count cleanup keeps old session result; Stop counting leaves preview/audio tracks and recording alone',async()=>{
  const b=browser();await b.run('toggleRemoteCctvConnection()');const pc=b.pcs[0];pc.connectionState='connected';
  const video=b.elements.get('remoteCctvVideo'), track={kind:'video',readyState:'live',muted:false,addEventListener(){}};
  video.srcObject={getVideoTracks:()=>[track]};video.readyState=2;video.videoWidth=160;video.videoHeight=90;
  b.ctx.track=track;
  b.run('remoteCctvSession.accepted=true;remoteCctvSession.track=track;boxPilot.attach(remoteCctvSession);boxPilot.detector={};boxPilot.start()');
  const session=b.run('boxPilot.result.video_session');b.run('boxPilot.result.count=2;boxPilot.stop()');
  assert.equal(pc.closed,undefined);assert.equal(video.srcObject.getVideoTracks()[0],track);assert.equal(b.run('boxPilot.result.status'),'stopped');
  b.run('boxPilot.running=true;remotePeerConnection.connectionState="failed";remotePeerConnection.onconnectionstatechange()');
  assert.equal(b.run('boxPilot.result.status'),'lost_feed');assert.equal(b.run('boxPilot.result.count'),2);assert.equal(b.run('boxPilot.result.video_session'),session);
  assert.equal(b.run('boxPilot.running'),false);
  await b.run('toggleRemoteCctvConnection()');assert.notEqual(b.run('remoteCctvSession.id'),session);
  b.run('boxPilot.start()');assert.equal(b.run('boxPilot.result.video_session'),session);
  b.run('boxPilot.reset()');assert.equal(b.run('boxPilot.result'),null);
  assert.ok(!b.requests.some(r=>/record|snapshot/.test(r.path)));
});
test('raw-frame hook runs independently of simulated vision overlays and tracks cannot be inferred from an answer',()=>{
  const source=fs.readFileSync(__dirname+'/app.js','utf8');
  const hook=source.indexOf('boxPilot.observe('), filtering=source.indexOf('const filter = activeCvFilter');assert.ok(hook>0&&hook<filtering);
  const b=browser();b.run('renderCctvVisionLoop(100)');assert.equal(b.run('boxPilot.running'),false);
});

test('snapshot and recording still consume the original remote stream after counting Stop',async()=>{
  const b=browser(), video=b.elements.get('remoteCctvVideo'), stream={getVideoTracks:()=>[],getAudioTracks:()=>[]};
  video.srcObject=stream;video.videoWidth=1280;video.videoHeight=720;video.style.display='block';
  let drawn=null, recorded=null;
  b.ctx.document.createElement=()=>({getContext:()=>({drawImage:v=>{drawn=v;}}),toBlob:cb=>cb(new Blob(['png']))});
  b.ctx.Blob=Blob;
  class Recorder {constructor(s){recorded=s;this.state='inactive';}start(){this.state='recording';}stop(){this.state='inactive';this.ondataavailable({data:new Blob(['webm'])});this.onstop();}}
  b.ctx.MediaRecorder=Recorder;
  b.run('boxPilot.stop();captureCctvSnapshot();toggleCctvRecording()');
  assert.equal(drawn,video);assert.equal(recorded,stream);assert.equal(b.run('appState.cctv.isRecording'),true);
  b.run('toggleCctvRecording()');await new Promise(r=>setImmediate(r));
  assert.ok(b.requests.some(r=>r.path==='/api/cctv/upload-snapshot'));
  assert.ok(b.requests.some(r=>r.path.startsWith('/api/cctv/upload-recording')));
  assert.equal(b.run('appState.cctv.isRecording'),false);
});

test('startup track mute cannot orphan ownership; recovery never resumes counting',async()=>{
  const b=browser();await b.run('toggleRemoteCctvConnection()');const pc=b.pcs[0];pc.connectionState='connected';
  const track={kind:'video',readyState:'live',muted:true}, video=b.elements.get('remoteCctvVideo');
  video.srcObject={getVideoTracks:()=>[track]};b.ctx.track=track;
  b.run('remoteCctvSession.accepted=true;remoteCctvSession.track=track;boxPilot.attach(remoteCctvSession);boxPilot.lose("Video track interrupted")');
  assert.equal(b.run('boxPilot.owns(document.getElementById("remoteCctvVideo"))'),false);
  track.muted=false;
  assert.equal(b.run('boxPilot.owns(document.getElementById("remoteCctvVideo"))'),true);
  assert.equal(b.run('boxPilot.running'),false);assert.equal(b.run('boxPilot.detector'),null);
  b.run('remoteCctvSession=null');assert.equal(b.run('boxPilot.owns(document.getElementById("remoteCctvVideo"))'),false);
});

test('guard failure retains numeric triggering diagnostics after detector cleanup',async()=>{
  const b=browser();await b.run('toggleRemoteCctvConnection()');b.pcs[0].connectionState='connected';
  const video=b.elements.get('remoteCctvVideo'),track={kind:'video',readyState:'live',muted:false};
  video.srcObject={getVideoTracks:()=>[track]};video.readyState=2;video.videoWidth=160;video.videoHeight=90;video.currentTime=1;b.ctx.track=track;
  b.ctx.background={width:160,height:90,data:new Uint8ClampedArray(160*90*4).fill(25)};
  b.ctx.changed={width:160,height:90,data:new Uint8ClampedArray(160*90*4).fill(220)};
  b.run('remoteCctvSession.accepted=true;remoteCctvSession.track=track;boxPilot.attach(remoteCctvSession);boxPilot.detector=new NearMitraBoxCounter.Detector();boxPilot.detector.calibrate(background);boxPilot.read=()=>changed;boxPilot.start();boxPilot.observe(document.getElementById("remoteCctvVideo"),1000)');
  assert.equal(b.run('boxPilot.running'),false);assert.equal(b.run('boxPilot.detector'),null);
  assert.equal(b.run('boxPilot.result.diagnostics.foreground_fraction'),1);
  assert.equal(b.run('boxPilot.result.diagnostics.stop_code'),1);
  assert.equal(b.run('boxPilot.result.diagnostics.above_limit_ms'),0);
  assert.equal(b.run('boxPilot.result.diagnostics.source_width'),160);
  assert.match(b.elements.get('boxPilotStatus').textContent,/100\.0% exceeds 35%/);
});
test('calibration and detection share the exact frozen native-pixel lane crop',async()=>{
  const b=browser();await b.run('toggleRemoteCctvConnection()');b.pcs[0].connectionState='connected';
  const v=b.elements.get('remoteCctvVideo'),track={kind:'video',readyState:'live',muted:false};
  v.srcObject={getVideoTracks:()=>[track]};v.readyState=2;v.videoWidth=540;v.videoHeight=960;v.currentTime=1;b.ctx.track=track;
  for(const [suffix,value] of [['Left','5'],['Top','20'],['Right','65'],['Bottom','80']])b.element('boxPilotLane'+suffix,value);
  const draws=[];b.ctx.document.createElement=()=>({getContext:()=>({drawImage:(...args)=>draws.push(args),getImageData:(_,__,width,height)=>({width,height,data:new Uint8ClampedArray(width*height*4).fill(25)})})});
  b.run('providerCalls=0;boxPilot.createDetector=()=>{providerCalls++;return new NearMitraBoxCounter.Detector();};remoteCctvSession.accepted=true;remoteCctvSession.track=track;boxPilot.attach(remoteCctvSession);boxPilot.calibrate();boxPilot.start()');
  assert.equal(b.run('providerCalls'),1);
  assert.equal(b.run('boxPilot.result.recognition_validated'),false);
  assert.match(b.elements.get('boxPilotStatus').textContent,/unverified foreground crossings/);
  assert.equal(b.elements.get('boxPilotLaneRight').disabled,true);
  b.elements.get('boxPilotLaneRight').value='100'; // A programmatic edit must not move an active calibration.
  b.run('boxPilot.observe(document.getElementById("remoteCctvVideo"),1000)');
  assert.equal(draws.length,2);
  for(const args of draws)assert.deepEqual(args.slice(1),[27,192,324,576,0,0,108,192]);
  assert.equal(b.run('boxPilot.result.diagnostics.foreground_fraction'),0);
  assert.equal(b.run('boxPilot.result.region.width'),0.6);
  b.run('boxPilot.stop();boxPilot.reset()');assert.equal(b.elements.get('boxPilotLaneRight').disabled,false);
});
