(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUICameraArtifacts=factory();})(globalThis,()=>{
 'use strict';
 // Canvas and response bounds do not create a recording quota or a replacement
 // for existing authenticated upload/consent owners. Like the retained browser
 // recorder, chunks and the final Blob use RAM until their save settles.
 const MAX_PIXELS=33554432,MAX_EDGE=8192,REPLY_LIMIT=16384;
 const MIME_TYPES=Object.freeze([['video/webm;codecs=vp9,opus','webm'],['video/mp4','mp4'],['video/webm;codecs=h264','webm']]);
 const result=(status,message='')=>Object.freeze({status,message});
 function create({fetch,createCanvas=()=>globalThis.document.createElement('canvas'),Recorder=globalThis.MediaRecorder,Blob:BlobType=globalThis.Blob,now=Date.now,onChange=()=>{},setTimeout:later=globalThis.setTimeout,clearTimeout:cancel=globalThis.clearTimeout,signal}={}){
  if(typeof fetch!=='function'||typeof createCanvas!=='function'||typeof BlobType!=='function'||typeof now!=='function'||typeof onChange!=='function'||typeof later!=='function'||typeof cancel!=='function')throw TypeError('Authenticated camera artifact ports required');
  let closed=false,owner=null,snapshotOwner=null,folderOwner=null,closePromise=null,sequence=0,lastState='idle',notice='';
  const items=[];
  const clock=()=>{const value=Number(now());if(!Number.isFinite(value)||value<0||value>8640000000000000)throw Error('Invalid artifact clock');return value;};
  const current=guard=>{try{return typeof guard==='function'&&guard()===true;}catch(_){return false;}};
  function videoTracks(stream){try{const tracks=stream?.getVideoTracks?.();return Array.isArray(tracks)&&tracks.length>0&&tracks.length<=32&&tracks.some(track=>track?.kind==='video'&&track.readyState==='live')?tracks:null;}catch(_){return null;}}
  function recorderStopped(){return !owner||owner.recorder.state==='inactive';}
  function getSnapshot(){return Object.freeze({recording:!recorderStopped(),pending:!!snapshotOwner||!!folderOwner||!!owner&&owner.phase!=='recording',state:owner?.uncertain?'uncertain':owner?.phase==='recording'?'recording':owner?'saving':snapshotOwner?'saving':lastState,notice,items:Object.freeze(items.map(item=>Object.freeze({...item})))});}
  function publish(){if(!closed)try{onChange(getSnapshot());}catch(_){/* A presentation observer cannot retire artifact ownership. */}}
  function outcome(state,message,status=state){lastState=state;notice=message;publish();return result(status,message);}
  function saved(kind,seconds){const item={id:'camera-artifact-'+(++sequence),kind,name:kind==='snapshot'?'Snapshot':'Recording',at:new Date(clock()).toISOString()};if(kind==='recording')item.seconds=seconds;items.unshift(item);items.splice(20);lastState='saved';notice=kind==='snapshot'?'Snapshot saved to CCTV_Snapshots.':'Recording saved to CCTV_Recordings.';publish();return result('ok',notice);}
  function listen(target,type,handler){if(typeof target?.addEventListener==='function'&&typeof target?.removeEventListener==='function'){target.addEventListener(type,handler);return()=>target.removeEventListener(type,handler);}const key='on'+type,previous=target[key];target[key]=handler;return()=>{if(target[key]===handler)target[key]=previous;};}
  async function cancelBody(response){try{await response?.body?.cancel?.();}catch(_){/* Never expose an error body or a private filesystem path. */}}
  async function confirmation(response){
   if(!/^application\/json(?:\s*;|$)/i.test(response.headers?.get?.('Content-Type')||'')||!response.body?.getReader){await cancelBody(response);return false;}
   const reader=response.body.getReader(),chunks=[];let length=0,done=false;
   try{for(;;){const part=await reader.read();if(part.done){done=true;break;}if(!(part.value instanceof Uint8Array))return false;length+=part.value.byteLength;if(length>REPLY_LIMIT)return false;chunks.push(part.value);}const joined=new Uint8Array(length);let offset=0;for(const chunk of chunks){joined.set(chunk,offset);offset+=chunk.byteLength;}const value=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(joined));return !!value&&typeof value==='object'&&!Array.isArray(value)&&Object.hasOwn(value,'success')&&value.success===true;}catch(_){return false;}finally{if(!done)try{await reader.cancel();}catch(_){}try{reader.releaseLock();}catch(_){}}
  }
  async function request(path,body){
   // No widget, filter or backend response may supply a URL, method or header.
   if(!['/api/cctv/upload-snapshot','/api/open-recordings'].includes(path)&&!/^\/api\/cctv\/upload-recording\?ext=(?:webm|mp4)&dur=\d+m%20\d+s$/.test(path))return result('denied','Choose an existing camera artifact action.');
   // Existing uploads have no whole-transfer duration limit. Closing a view or
   // an informational stop timer must not abort a possibly persisted save.
   try{const response=await fetch(path,{method:body?'POST':'GET',...(body?{body}:{}),cache:'no-store',credentials:'omit',redirect:'error'});if(!response?.ok){await cancelBody(response);return result([401,403].includes(response?.status)?'denied':'failed','The camera artifact request was rejected.');}if(!body){await cancelBody(response);return result('ok');}if(!await confirmation(response))return result('uncertain','The save response could not be confirmed. Check the existing folder before trying again.');return result('ok');}
   catch(_){return result('uncertain',body?'The save could not be confirmed. Check the existing folder before trying again.':'The recordings folder request could not be confirmed.');}
  }
  async function snapshot(stream,{video,filter,isCurrent=()=>true}={}){
   if(closed||signal?.aborted)return result('denied','Camera artifacts are closed.');if(snapshotOwner)return result('busy','A snapshot is still being prepared or saved.');
   // The legacy snapshot contract saves raw video, independently of any demo
   // preview filter. Never convert filter labels into CSS, URLs or executable IO.
   void filter;
   const width=video?.videoWidth,height=video?.videoHeight;
   if(!current(isCurrent)||!videoTracks(stream)||video?.srcObject!==stream)return result('stale','Choose the current live camera stream again.');
   if(!Number.isSafeInteger(width)||!Number.isSafeInteger(height)||width<1||height<1||width>MAX_EDGE||height>MAX_EDGE||width*height>MAX_PIXELS||typeof video.readyState==='number'&&video.readyState<2)return result('denied','Wait for an actual camera frame before taking a snapshot.');
   const task={canvas:null};let complete;task.done=new Promise(resolve=>{complete=resolve;});snapshotOwner=task;notice='Preparing the actual camera frame.';publish();
   void (async()=>{let canvas;
    try{canvas=createCanvas();task.canvas=canvas;if(!canvas||typeof canvas.toBlob!=='function')throw Error('Canvas unavailable');canvas.width=width;canvas.height=height;const context=canvas.getContext('2d');if(!context||typeof context.drawImage!=='function')throw Error('Canvas unavailable');context.drawImage(video,0,0,width,height);
     const blob=await new Promise((resolve,reject)=>{let settled=false;const timer=later(()=>{settled=true;reject(Error('Frame encoding did not complete'));},10000);try{canvas.toBlob(value=>{if(settled)return;settled=true;cancel(timer);resolve(value);},'image/png');}catch(error){settled=true;cancel(timer);reject(error);}});
     if(!(blob instanceof BlobType)||blob.type!=='image/png'||!Number.isSafeInteger(blob.size)||blob.size<1)return outcome('failed','The camera frame could not be encoded.');
     if(!current(isCurrent)||!videoTracks(stream)||video.srcObject!==stream)return outcome('failed','The camera source changed before the snapshot was saved.','stale');
     const answer=await request('/api/cctv/upload-snapshot',blob);return answer.status==='ok'?saved('snapshot'):outcome(answer.status==='uncertain'?'uncertain':'failed',answer.message,answer.status);
    }catch(_){return outcome('failed','The camera snapshot could not be prepared.');}
    finally{if(canvas)try{canvas.width=0;canvas.height=0;}catch(_){}if(snapshotOwner===task)snapshotOwner=null;publish();}
   })().then(complete,()=>complete(outcome('failed','The camera snapshot could not be prepared.')));return task.done;
  }
  function tick(record){if(owner!==record||record.phase!=='recording')return;publish();record.tick=later(()=>tick(record),1000);}
  function detach(record){if(record.tick!==null)cancel(record.tick);if(record.waitTimer!==null)cancel(record.waitTimer);record.tick=record.waitTimer=null;for(const release of record.releases.splice(0))try{release();}catch(_){}record.chunks.length=0;}
  async function finalize(record){
   if(record.finalizing)return;record.finalizing=true;record.phase='saving';if(record.tick!==null)cancel(record.tick);record.tick=null;publish();let answer;
   try{const seconds=Math.max(0,Math.round(((record.stoppedAt??clock())-record.started)/1000));
    if(record.failed)answer=outcome('failed','The camera recorder failed; a complete recording was not saved.');
    else if(!record.bytes)answer=outcome('failed','The recorder produced no video data; nothing was saved.');
    else if(!current(record.guard))answer=outcome('failed','The camera source changed before the recording was saved.','stale');
    else{const blob=new BlobType(record.chunks,{type:record.mime});if(!Number.isSafeInteger(blob.size)||blob.size<1)throw Error('Invalid recording Blob');const duration=Math.floor(seconds/60)+'m '+seconds%60+'s';const response=await request('/api/cctv/upload-recording?ext='+record.ext+'&dur='+encodeURIComponent(duration),blob);answer=response.status==='ok'?saved('recording',seconds):outcome(response.status==='uncertain'?'uncertain':'failed',response.message,response.status);}
   }catch(_){answer=outcome('failed','The camera recording could not be prepared for saving.');}
   finally{detach(record);if(owner===record)owner=null;record.resolve(answer||result('failed','Recording finalization did not complete.'));publish();}
  }
  function stopRecording(){
   const record=owner;if(!record)return Promise.resolve(result('ok'));
   const retry=record.stopRequested&&record.uncertain&&!record.finalizing&&record.recorder.state!=='inactive';
   if(retry){record.wait=new Promise(resolve=>{record.resolveWait=resolve;});record.done.then(record.resolveWait);record.uncertain=false;if(record.waitTimer!==null)cancel(record.waitTimer);}
   if(!record.stopRequested||retry){record.stopRequested=true;record.stoppedAt=clock();record.phase='stopping';if(record.tick!==null)cancel(record.tick);record.tick=null;publish();
    record.waitTimer=later(()=>{if(owner!==record)return;record.uncertain=true;notice='Recorder stop or save is still unconfirmed. Wait for this owner to finish before starting another recording.';publish();record.resolveWait(result('uncertain',notice));},30000);
    try{if(record.recorder.state!=='inactive')record.recorder.stop();}catch(_){if(record.recorder.state!=='inactive')record.stoppedAt=null;record.uncertain=true;notice='The recorder stop could not be confirmed.';publish();record.resolveWait(result('uncertain',notice));}
   }
   return record.wait;
  }
  async function toggleRecording(stream,{isCurrent=()=>true}={}){
   // Stop always addresses the retained recording, never a newly selected stream.
   if(owner)return stopRecording();if(closed||signal?.aborted)return result('denied','Camera artifacts are closed.');if(typeof Recorder!=='function')return result('denied','Video recording is unavailable in this browser.');
   if(!current(isCurrent)||!videoTracks(stream))return result('stale','Choose the current live camera stream again.');
   let record;
   try{let mime='video/webm;codecs=vp8,opus',ext='webm';if(typeof Recorder.isTypeSupported==='function')for(const choice of MIME_TYPES)if(Recorder.isTypeSupported(choice[0])){[mime,ext]=choice;break;}
    const recorder=new Recorder(stream,{mimeType:mime});record={recorder,mime,ext,guard:isCurrent,chunks:[],bytes:0,started:clock(),stoppedAt:null,phase:'recording',failed:false,uncertain:false,stopRequested:false,finalizing:false,releases:[],tick:null,waitTimer:null};record.done=new Promise(resolve=>{record.resolve=resolve;});record.wait=new Promise(resolve=>{record.resolveWait=resolve;});record.done.then(record.resolveWait);owner=record;
    record.releases.push(listen(recorder,'dataavailable',event=>{if(owner!==record||record.finalizing)return;const data=event?.data;if(!(data instanceof BlobType)||!Number.isSafeInteger(data.size)||data.size<0||!Number.isSafeInteger(record.bytes+data.size)){record.failed=true;void stopRecording();return;}if(!data.size)return;record.chunks.push(data);record.bytes+=data.size;}));
    record.releases.push(listen(recorder,'stop',()=>{if(owner!==record)return;if(record.stoppedAt===null)record.stoppedAt=clock();void finalize(record);}));
    record.releases.push(listen(recorder,'error',()=>{if(owner!==record)return;record.failed=true;void stopRecording();}));
    for(const track of videoTracks(stream)||[])if(typeof track?.addEventListener==='function')record.releases.push(listen(track,'ended',()=>{if(owner===record&&!videoTracks(stream))void stopRecording();}));
    recorder.start(1000);notice='Recording the actual camera stream.';lastState='recording';if(owner===record&&record.phase==='recording')tick(record);publish();return result('ok');
   }catch(_){if(record&&owner===record){record.failed=true;if(record.recorder.state!=='inactive'){void stopRecording();return outcome('uncertain','Recorder startup failed and stop is being confirmed.','failed');}detach(record);owner=null;record.resolve(result('failed'));}return outcome('failed','The camera recorder could not start.');}
  }
  function openRecordings(){if(closed||signal?.aborted)return Promise.resolve(result('denied','Camera artifacts are closed.'));if(folderOwner)return Promise.resolve(result('busy','The recordings folder request is still pending.'));const task={};let complete;task.done=new Promise(resolve=>{complete=resolve;});folderOwner=task;publish();void (async()=>{try{const answer=await request('/api/open-recordings');if(answer.status!=='ok')outcome(answer.status==='uncertain'?'uncertain':'failed',answer.message,answer.status);else{notice='Recordings folder opened by the existing desktop handler.';publish();}return answer;}finally{if(folderOwner===task)folderOwner=null;publish();}})().then(complete,()=>complete(outcome('uncertain','The recordings folder request could not be confirmed.')));return task.done;}
  function dispose(){if(closePromise)return closePromise;closed=true;signal?.removeEventListener('abort',dispose);const stopping=stopRecording();closePromise=Promise.allSettled([owner?.done||stopping,snapshotOwner?.done,folderOwner?.done]).then(()=>undefined);return closePromise;}
  signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)void dispose();
  return Object.freeze({snapshot,toggleRecording,stopRecording,openRecordings,getSnapshot,dispose,get busy(){return !!owner||!!snapshotOwner||!!folderOwner;},get recorderStopped(){return recorderStopped();}});
 }
 return Object.freeze({create});
});
