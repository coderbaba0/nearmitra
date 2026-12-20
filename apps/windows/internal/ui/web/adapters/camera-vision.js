(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../box-counter.js'));else root.NearMitraUICameraVision=factory(root.NearMitraBoxCounter);})(globalThis,Box=>{
 'use strict';
 // Pixel effects and the existing controlled foreground pilot. No model,
 // capture, source selection, recording or permission owner is created here.
 const FILTERS=Object.freeze({'Normal Feed':'Raw video','Night Vision IR Boost':'Green brightness effect','Thermal False-Color HUD':'False-color effect','AI Crop Disease / Leaf Scan':'Green/red color effect','Edge Contour Analysis':'Edge contours','Motion & Intruder Alert':'Frame difference','Theft Detection Zone':'Central frame difference'});
 const own=(v,k)=>{const d=v&&typeof v==='object'?Object.getOwnPropertyDescriptor(v,k):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
 const clean=v=>typeof v==='string'?v.slice(0,128).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
 const freeze=v=>{if(v&&typeof v==='object'&&!Object.isFrozen(v)){Object.values(v).forEach(freeze);Object.freeze(v);}return v;};
 const copy=v=>v==null?v:JSON.parse(JSON.stringify(v));
 const result=(status,message='')=>Object.freeze({status,message});
 function transform(image,filter,previous){
  const p=image.data,w=image.width,h=image.height,raw=new Uint8ClampedArray(p);let gray;
  if(filter==='Edge Contour Analysis'){gray=new Uint8ClampedArray(w*h);for(let i=0;i<gray.length;i++)gray[i]=.299*raw[i*4]+.587*raw[i*4+1]+.114*raw[i*4+2];}
  for(let y=0;y<h;y++)for(let x=0;x<w;x++){
   const i=(y*w+x)*4,r=raw[i],g=raw[i+1],b=raw[i+2],lum=.2126*r+.7152*g+.0722*b;
   if(filter==='Night Vision IR Boost'){const v=Math.min(255,Math.pow(lum/255,.55)*270);p[i]=v*.15;p[i+1]=v;p[i+2]=v*.22;}
   else if(filter==='Thermal False-Color HUD'){const t=(.299*r+.587*g+.114*b)/255;let a,c,d;if(t<.2){a=0;c=0;d=t/.2*180;}else if(t<.4){a=(t-.2)/.2*120;c=0;d=180+(t-.2)/.2*75;}else if(t<.6){a=120+(t-.4)/.2*135;c=(t-.4)/.2*80;d=255*(1-(t-.4)/.2);}else if(t<.8){a=255;c=80+(t-.6)/.2*140;d=0;}else{a=255;c=220+(t-.8)/.2*35;d=(t-.8)/.2*240;}p[i]=a;p[i+1]=c;p[i+2]=d;}
   else if(filter==='AI Crop Disease / Leaf Scan'){const v=(g-r)/(g+r+1);if(v>.12){p[i]=r-50;p[i+1]=g+80;p[i+2]=b+60;}else if(v<-.05){p[i]=r+70;p[i+1]=g-20;p[i+2]=b-50;}}
   else if(gray&&x>0&&x<w-1&&y>0&&y<h-1){const j=y*w+x,gx=-gray[j-w-1]+gray[j-w+1]-2*gray[j-1]+2*gray[j+1]-gray[j+w-1]+gray[j+w+1],gy=gray[j-w-1]+2*gray[j-w]+gray[j-w+1]-gray[j+w-1]-2*gray[j+w]-gray[j+w+1],v=Math.min(255,Math.hypot(gx,gy)*1.5)>45;p[i]=v?56:10;p[i+1]=v?189:14;p[i+2]=v?248:22;}
   else if((filter==='Motion & Intruder Alert'||filter==='Theft Detection Zone')&&previous?.length===p.length&&(filter!=='Theft Detection Zone'||x>=w*.22&&x<=w*.78&&y>=h*.2&&y<=h*.8)&&Math.abs(r-previous[i])+Math.abs(g-previous[i+1])+Math.abs(b-previous[i+2])>55){p[i]=239;p[i+1]=68;p[i+2]=68;}
  }
  return raw;
 }
 function create({fetch,onChange=()=>{},requestAnimationFrame:raf=globalThis.requestAnimationFrame?.bind(globalThis),cancelAnimationFrame:caf=globalThis.cancelAnimationFrame?.bind(globalThis),now=()=>globalThis.performance.now(),createCanvas=()=>globalThis.document.createElement('canvas'),createDetector=()=>new Box.Detector(),Counter=Box.Counter,newID=()=>globalThis.crypto.randomUUID(),setTimeout:later=globalThis.setTimeout,clearTimeout:cancel=globalThis.clearTimeout}={}){
  if(!Box||typeof onChange!=='function')throw TypeError('Existing foreground pilot engine required');
  let binding=null,closed=false,filter='Normal Feed',frame=null,lastEffect=-Infinity,previous=null,effectSource=null,notice='',detector=null,counter=null,calibration=null,run=null,running=false,message='Connect a remote camera and calibrate an empty fixed lane.',lastMedia=-1,lastFresh=0,lastWork=-Infinity,frames=0,milliseconds=0,diagnostics=null,logging=false,logController=null,logGeneration=0;
  let config={direction:'right',line:.5,region:{x:0,y:0,width:1,height:1}};const queue=[];
  function snapshot(){return freeze({filter,filterLabel:FILTERS[filter],notice,pending:logging||queue.length>0,pilot:{state:run?.state||'waiting',count:run?.count||0,running,calibrated:!!detector,recognitionValidated:false,message,frames,meanMs:frames?milliseconds/frames:null,diagnostics:copy(diagnostics),direction:config.direction,line:config.line,region:{...config.region},peerName:run?.peerName||'',sessionID:run?.sessionID||''}});}
  function publish(){if(!closed)onChange(snapshot());}
  function getSession(){try{return binding?.getSession?.()||null;}catch(_){return null;}}
  function sourceCurrent(){try{return !!binding&&binding.isCurrent?.(getSession())!==false;}catch(_){return false;}}
  function validVideo(){const v=binding?.video;return sourceCurrent()&&v?.srcObject&&v.readyState>=2&&v.videoWidth>0&&v.videoHeight>0&&v.srcObject.getVideoTracks?.().some(t=>t.readyState==='live'&&t.enabled!==false&&!t.muted);}
  function owns(s){const v=binding?.video;return !!s&&sourceCurrent()&&getSession()===s&&s.accepted===true&&s.pc?.connectionState==='connected'&&s.track?.readyState==='live'&&s.track.enabled!==false&&!s.track.muted&&v?.srcObject?.getVideoTracks?.().includes(s.track);}
  function calibrated(s){return !!calibration&&calibration.session===s&&calibration.pc===s?.pc&&calibration.track===s?.track&&calibration.stream===binding?.video?.srcObject;}
  function hideCanvas(){if(binding?.canvas)binding.canvas.hidden=true;previous=null;effectSource=null;}
  function clearOverlay(){const c=binding?.overlay;if(c){c.hidden=true;c.getContext?.('2d')?.clearRect(0,0,c.width,c.height);}}
  function stop(reason='Stopped by operator',lost=false){running=false;counter?.stop();if(run&&['waiting','active'].includes(run.state))run.state=lost?'lost_feed':'stopped';message=reason;if(lost){detector=null;calibration=null;}clearOverlay();publish();}
  function discardLogs(){logGeneration++;queue.length=0;logController?.abort();}
  function lost(reason){if(running||detector)stop(reason,true);discardLogs();}
  function reset(){if(running)return result('busy','Stop counting before resetting.');discardLogs();run=null;counter=null;detector=null;calibration=null;frames=0;milliseconds=0;diagnostics=null;message='New run: clear the lane, then set the empty background.';clearOverlay();publish();return result('ok');}
  function analysis(){const video=binding.video,crop=Box.cropRect(video.videoWidth,video.videoHeight,config.region),size=Box.dimensions(crop.width,crop.height),canvas=createCanvas();canvas.width=size.width;canvas.height=size.height;const context=canvas.getContext('2d',{willReadFrequently:true});if(!context)throw Error('Pixel access is unavailable.');context.drawImage(video,crop.x,crop.y,crop.width,crop.height,0,0,size.width,size.height);return context.getImageData(0,0,size.width,size.height);}
  function draw(objects=[]){const canvas=binding?.overlay,video=binding?.video;if(!canvas||!video?.videoWidth)return;canvas.width=video.videoWidth;canvas.height=video.videoHeight;const ctx=canvas.getContext('2d');if(!ctx)return;canvas.hidden=false;ctx.clearRect(0,0,canvas.width,canvas.height);ctx.strokeStyle='#38bdf8';ctx.lineWidth=2;const r=config.region,x=r.x*canvas.width,y=r.y*canvas.height,w=r.width*canvas.width,h=r.height*canvas.height;ctx.strokeRect(x,y,w,h);ctx.beginPath();if(['right','left'].includes(config.direction)){ctx.moveTo(x+w*config.line,y);ctx.lineTo(x+w*config.line,y+h);}else{ctx.moveTo(x,y+h*config.line);ctx.lineTo(x+w,y+h*config.line);}ctx.stroke();ctx.strokeStyle='#22c55e';for(const o of objects)ctx.strokeRect(x+(o.x-o.w/2)*w,y+(o.y-o.h/2)*h,o.w*w,o.h*h);}
  async function flush(){if(logging||closed)return;logging=true;publish();const generation=logGeneration;try{while(queue.length&&generation===logGeneration&&!closed){const item=queue.shift();if(!owns(item.owner)||run!==item.run){lost('The counted camera session changed.');break;}const controller=new AbortController();logController=controller;const timer=later(()=>controller.abort(),2000);try{if(typeof fetch!=='function')throw Error('Activity log is unavailable.');const response=await fetch('/api/cctv/box-crossing',{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Box-Pilot':'crossing'},body:JSON.stringify(item.event),signal:controller.signal,redirect:'error',credentials:'omit'});await response.body?.cancel?.();if(!response.ok)throw Error('Crossing log failed.');}catch(_){if(generation===logGeneration){if(run===item.run)stop('Crossing log failed; review this run.');queue.length=0;}break;}finally{cancel(timer);if(logController===controller)logController=null;}}}finally{logging=false;publish();if(queue.length&&!closed)void flush();}}
  function log(crossing,s){if(queue.length>=8){stop('Activity Log backlog; stop and review this run.');return;}const captured=run;queue.push({owner:s,run:captured,event:{video_session:captured.sessionID,run_id:captured.id,peer_id:captured.peerID,target_ip:captured.ip,direction:config.direction,line_position:config.line,region:{...config.region},count:crossing.count,recognition_validated:false,event_time:new Date().toISOString(),media_time:crossing.media_time,track_id:crossing.track_id}});void flush();}
  function effects(timestamp){const canvas=binding?.canvas,video=binding?.video;if(filter==='Normal Feed'||!canvas||!validVideo()){hideCanvas();return;}if(timestamp-lastEffect<100)return;lastEffect=timestamp;if(effectSource!==video.srcObject){previous=null;effectSource=video.srcObject;}const scale=Math.min(1,960/Math.max(video.videoWidth,video.videoHeight)),width=Math.max(1,Math.round(video.videoWidth*scale)),height=Math.max(1,Math.round(video.videoHeight*scale));if(canvas.width!==width||canvas.height!==height){canvas.width=width;canvas.height=height;previous=null;}const ctx=canvas.getContext('2d',{willReadFrequently:true});if(!ctx)return;ctx.drawImage(video,0,0,width,height);const pixels=ctx.getImageData(0,0,width,height);previous=transform(pixels,filter,previous);ctx.putImageData(pixels,0,0);canvas.hidden=false;}
  function observe(timestamp=now()){
   if(closed||!binding)return snapshot();
   const s=getSession();if(calibration&&(!owns(s)||!calibrated(s)))lost('Camera changed or its exact video track is no longer usable. Reset and recalibrate.');
   try{effects(timestamp);}catch(_){hideCanvas();notice='The pixel effect could not read the current decoded frame.';publish();}
   if(!running)return snapshot();const video=binding.video;if(!owns(s)||!calibrated(s)){lost('The counted video session ended.');return snapshot();}
   if(!validVideo()||video.currentTime<=lastMedia){if(timestamp-lastFresh>2000)lost('No fresh decoded frames for two seconds. Reset and recalibrate.');return snapshot();}
   if(timestamp-lastWork<100)return snapshot();lastWork=lastFresh=timestamp;lastMedia=video.currentTime;const started=now();
   try{const objects=detector.detect(analysis(),video.currentTime);diagnostics={...copy(detector.diagnostics),...counter.diagnostics,source_width:video.videoWidth,source_height:video.videoHeight,media_time:video.currentTime,candidate_count:objects.length};const crossing=counter.update(objects,video.currentTime);run.count=counter.count;run.state=objects.length>1?'waiting':'active';message=objects.length>1?'Multiple foreground objects: tracking discarded. Separate them.':'Counting observed foreground crossings; object recognition is unverified.';draw(objects);if(crossing)log(crossing,s);}catch(error){diagnostics=copy(detector?.diagnostics)||diagnostics;stop(clean(error?.message)||'Foreground analysis failed.');detector=null;calibration=null;}
   frames++;milliseconds+=Math.max(0,now()-started);publish();return snapshot();
  }
  // The injected clock may be Date.now; RAF supplies a different time origin.
  function loop(){frame=null;if(closed||!binding)return;observe(now());schedule();}
  function schedule(){if(!closed&&binding&&frame===null&&typeof raf==='function'&&(filter!=='Normal Feed'||detector||running))frame=raf(loop);}
  function unbind(){if(frame!==null)caf?.(frame);frame=null;if(binding){lost('Camera view was detached. Reset and recalibrate.');hideCanvas();clearOverlay();binding=null;}}
  function bind(value){if(closed||binding)throw Error('One camera view owns vision elements.');if(!value?.video||typeof value.getSession!=='function')throw TypeError('Actual decoded video and current session ports required');binding=value;schedule();let attached=true;return ()=>{if(attached){attached=false;if(binding===value)unbind();}};}
  function command(control,value){
   if(closed)return result('denied','Camera vision is closed.');notice='';
   if(control==='vision-filter'){if(!Object.hasOwn(FILTERS,value))return result('denied','Choose an existing pixel effect.');filter=value;previous=null;hideCanvas();schedule();publish();return result('ok');}
   if(control==='pilot-stop'){stop();return result('ok');}
   if(control==='pilot-reset')return reset();
   if(control==='pilot-config'){if(running||run||detector)return result('busy','Reset the pilot before changing its lane.');const direction=own(value,'direction'),line=own(value,'line'),raw=own(value,'region'),region={x:own(raw,'x'),y:own(raw,'y'),width:own(raw,'width'),height:own(raw,'height')};if(!['right','left','down','up'].includes(direction)||!Number.isFinite(line)||line<.1||line>.9)return result('denied','Choose a direction and line between 10% and 90%.');try{Box.cropRect(100,100,region);}catch(_){return result('denied','Choose a lane inside the frame, at least 10% wide and high.');}config={direction,line,region};publish();return result('ok');}
   if(!['pilot-calibrate','pilot-start'].includes(control))return result('planned','This vision operation is not implemented.');
   const s=getSession();if(!owns(s)||!validVideo())return result('denied','Connect the selected remote camera and wait for its live decoded video.');
   if(run)return result('busy','Reset the previous run before calibrating or starting.');
   if(control==='pilot-calibrate'){try{detector=createDetector();detector.calibrate(analysis());calibration={session:s,pc:s.pc,track:s.track,stream:binding.video.srcObject};message='Empty background set. Keep the camera and lighting fixed.';diagnostics=copy(detector.diagnostics);draw();schedule();publish();return result('ok');}catch(_){detector=null;calibration=null;return result('failed','The empty lane could not be calibrated from the decoded frame.');}}
   if(!detector||!calibrated(s))return result('denied','Set the current camera empty background before counting.');
   const {direction,line}=config;counter=new Counter({axis:['right','left'].includes(direction)?'x':'y',direction:['right','down'].includes(direction)?1:-1,line});run={id:newID(),sessionID:s.id,peerID:s.peerID,ip:s.ip,peerName:clean(s.name),count:0,state:'waiting'};running=true;lastMedia=-1;lastWork=-Infinity;lastFresh=now();frames=0;milliseconds=0;message='Waiting for a fresh decoded frame. One object at a time.';schedule();publish();return result('ok');
  }
  function dispose(){if(closed)return;unbind();closed=true;discardLogs();}
  return Object.freeze({bind,command,observe,reset,dispose,getSnapshot:snapshot});
 }
 return Object.freeze({create,FILTERS,transform});
});
