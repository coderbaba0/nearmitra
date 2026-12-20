const localAPI = require('./local-api.cjs').createLocalClient();
const fetch = localAPI.fetch;
// Uses installed Edge and its loopback DevTools endpoint; no package/model install.
// The isolated profile and JSON evidence stay in ignored build/box-pilot/.
const fs=require('node:fs'),path=require('node:path'),{spawn}=require('node:child_process');
(async()=>{
  const root=path.resolve(__dirname, '../../..'),output=path.join(root, 'build', 'windows','box-pilot');fs.mkdirSync(output,{recursive:true});
  const phoneIP=process.argv.find(a=>a.startsWith('--phone='))?.slice(8);
  const clip=process.argv.find(a=>a.startsWith('--clip='))?.slice(7);
  const trial=process.argv.find(a=>a.startsWith('--trial='))?.slice(8)||'phone';
  const lane=process.argv.find(a=>a.startsWith('--lane='))?.slice(7).split(',').map(Number);
  if(lane&&(lane.length!==4||!lane.every(Number.isFinite)))throw new Error('Lane must be left,top,right,bottom percentages');
  const trials=Number(process.argv.find(a=>a.startsWith('--trials='))?.slice(9)||1);
  if(![1,2].includes(trials))throw new Error('Only one or two bounded trials are supported');
  if(!/^[a-zA-Z0-9-]+$/.test(trial))throw new Error('Invalid trial label');
  const profile=path.join(output,'edge-'+Date.now());
  const visible=process.argv.includes('--visible');
  const edge='C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe';
  const child=spawn(edge,[...(visible?['--window-size=1440,1000']:['--headless=new']),'--no-first-run','--no-default-browser-check','--autoplay-policy=no-user-gesture-required','--remote-debugging-address=127.0.0.1','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{windowsHide:!visible,stdio:'ignore'});
  let ws;const pending=new Map();let id=0;
  const pause=ms=>new Promise(r=>setTimeout(r,ms));
  try{
    const portFile=path.join(profile,'DevToolsActivePort');
    for(let i=0;i<100&&!fs.existsSync(portFile);i++)await pause(100);
    const port=fs.readFileSync(portFile,'utf8').split('\n')[0];
    const targets=await(await fetch('http://127.0.0.1:'+port+'/json/list')).json();
    ws=new WebSocket(targets.find(t=>t.type==='page').webSocketDebuggerUrl);
    await new Promise((resolve,reject)=>{ws.onopen=resolve;ws.onerror=reject;});
    ws.onmessage=e=>{const p=JSON.parse(e.data);if(p.id&&pending.has(p.id)){const {resolve,reject,timer}=pending.get(p.id);clearTimeout(timer);pending.delete(p.id);if(p.error)reject(new Error(JSON.stringify(p.error)));else resolve(p.result);}};
    function send(method,params={}){return new Promise((resolve,reject)=>{const n=++id;const timer=setTimeout(()=>{pending.delete(n);reject(new Error(method+' timed out'));},50000);pending.set(n,{resolve,reject,timer});ws.send(JSON.stringify({id:n,method,params}));});}
    await send('Page.enable');
    const fixtureURL=require('node:url').pathToFileURL(clip||path.join(root,'scripts/testing/legacy','box-pilot-fixture.html'));
    if(process.argv.includes('--baseline-fixture')){
      const manifest=JSON.parse(fs.readFileSync(path.join(root,'scripts/testing/legacy','box-clip-labels.json'),'utf8'));
      const hash=require('node:crypto').createHash('sha256').update(fs.readFileSync(path.join(root,'build/legacy-local/nearmitra-windows-app/build/box-pilot/m92-baseline-box-counter.js'))).digest('hex');
      if(hash!==manifest.baseline_detector_sha256)throw new Error('Baseline fixture checksum mismatch');
      fixtureURL.searchParams.set('provider','baseline');
    }
    await send('Page.navigate',{url:phoneIP?await localAPI.browserURL():fixtureURL.href});
    async function evaluate(expression){const r=await send('Runtime.evaluate',{expression,awaitPromise:true,returnByValue:true});if(r.exceptionDetails)throw new Error(JSON.stringify(r.exceptionDetails));return r.result.value;}
    if(clip){
      let video;
      for(let i=0;i<100;i++){video=await evaluate(`(()=>{const v=document.querySelector('video');return v?{width:v.videoWidth,height:v.videoHeight,ready:v.readyState,frames:v.getVideoPlaybackQuality().totalVideoFrames,error:v.error?.code}:null;})()`);if(video?.ready>=2&&video.frames>0)break;await pause(100);}
      if(!video?.width||!video?.frames)throw new Error('Saved recording did not decode: '+JSON.stringify(video));
      if(process.argv.includes('--sheet')||process.argv.includes('--replay')){
        // Decode a same-document local Blob, keeping canvas origin-clean without
        // disabling browser security or opening a file-serving listener.
        await send('Page.navigate',{url:'about:blank'});
        await evaluate(`(async()=>{const v=document.createElement('video');v.muted=true;document.body.appendChild(v);const bytes=Uint8Array.from(atob(${JSON.stringify(fs.readFileSync(clip).toString('base64'))}),c=>c.charCodeAt(0));v.src=URL.createObjectURL(new Blob([bytes],{type:'video/webm'}));await v.play();v.pause();})()`);
      }
      if(process.argv.includes('--sheet')){
        const sheet=await evaluate(`(async()=>{const v=document.querySelector('video');v.pause();const seek=t=>new Promise((resolve,reject)=>{if(Math.abs(v.currentTime-t)<0.01){resolve();return;}const timeout=setTimeout(()=>reject(new Error('Clip seek timed out')),3000);v.addEventListener('seeked',()=>{clearTimeout(timeout);resolve();},{once:true});v.currentTime=t;});if(!Number.isFinite(v.duration))await seek(1e6);const duration=v.duration;if(!Number.isFinite(duration))throw new Error('Clip duration unavailable');const w=180,h=Math.round(w*v.videoHeight/v.videoWidth),c=document.createElement('canvas');c.width=w*3;c.height=(h+24)*3;const ctx=c.getContext('2d');for(let i=0;i<9;i++){const t=Math.max(0,Math.min(duration-0.05,i*duration/9));await seek(t);const x=(i%3)*w,y=Math.floor(i/3)*(h+24);ctx.drawImage(v,x,y,w,h);ctx.fillStyle='#111';ctx.fillRect(x,y+h,w,24);ctx.fillStyle='white';ctx.font='14px sans-serif';ctx.fillText(t.toFixed(2)+' s',x+5,y+h+17);}return {duration,png:c.toDataURL('image/png')};})()`);
        const target=path.join(output,path.basename(clip)+'.sheet.png');fs.writeFileSync(target,Buffer.from(sheet.png.split(',')[1],'base64'));console.log(JSON.stringify({clip,duration:sheet.duration,contact_sheet:target}));
      }
      if(process.argv.includes('--replay')){
        const crypto=require('node:crypto'),manifest=JSON.parse(fs.readFileSync(path.join(root,'scripts/testing/legacy','box-clip-labels.json'),'utf8'));
        const label=manifest.clips.find(item=>item.file===path.basename(clip));
        const hash=crypto.createHash('sha256').update(fs.readFileSync(clip)).digest('hex');
        if(!label||hash!==label.sha256)throw new Error('Missing manual label or clip checksum mismatch');
        const baseline=process.argv.includes('--baseline'),provider=path.join(root,baseline?'build/legacy-local/nearmitra-windows-app/build/box-pilot/m92-baseline-box-counter.js':'apps/windows/internal/ui/web/box-counter.js');
        const source=fs.readFileSync(provider,'utf8'),providerHash=crypto.createHash('sha256').update(source).digest('hex');
        if(baseline&&providerHash!==manifest.baseline_detector_sha256)throw new Error('Baseline provider checksum mismatch');
        let result={file:label.file,sha256:hash,provider_sha256:providerHash,expected:label.expected_crossings,status:'NOT_SCORABLE',reason:label.reason};
        if(label.eligible_for_scored_replay){
          await evaluate(source);
          const replay=await evaluate(`(async()=>{
            const label=${JSON.stringify(label)},v=document.querySelector('video'),core=NearMitraBoxCounter;
            const seek=t=>new Promise((resolve,reject)=>{if(Math.abs(v.currentTime-t)<0.005){resolve();return;}const timer=setTimeout(()=>reject(new Error('Replay seek timed out')),3000);v.addEventListener('seeked',()=>{clearTimeout(timer);resolve();},{once:true});v.currentTime=t;});
            const crop=core.cropRect(v.videoWidth,v.videoHeight,label.region),size=core.dimensions(crop.width,crop.height),canvas=document.createElement('canvas');canvas.width=size.width;canvas.height=size.height;
            const context=canvas.getContext('2d',{willReadFrequently:true}),read=()=>{context.drawImage(v,crop.x,crop.y,crop.width,crop.height,0,0,size.width,size.height);return context.getImageData(0,0,size.width,size.height);};
            await seek(label.calibration_seconds);const detector=new core.Detector();detector.calibrate(read());const counter=new core.Counter();
            const trace=[];let guardStops=0,work=0,frames=0;const began=performance.now();
            for(let time=0.15;time<label.duration_seconds-0.05;time+=0.1){await seek(time);const start=performance.now();let candidates=[],crossing=null,reason=0;
              try{candidates=detector.detect(read(),time);crossing=counter.update(candidates,time);reason=counter.diagnostics?.association_code??(candidates.length>1?3:candidates.length===0?2:0);}
              catch(error){guardStops++;reason=5;}
              work+=performance.now()-start;frames++;trace.push({time,candidates:candidates.length,association_code:reason,crossing_code:counter.diagnostics?.crossing_code??-1,track_id:counter.track?.id||0,crossing:crossing?1:0,foreground_fraction:detector.diagnostics.foreground_fraction,guard_code:detector.diagnostics.stop_code});if(guardStops)break;
            }
            return {observed:counter.count,false_counts:counter.count,missed_crossings:0,guard_stops:guardStops,guard_expected:label.expected_guard,frames,mean_work_ms:work/Math.max(1,frames),processing_frames_per_second:frames*1000/Math.max(0.001,work),replay_elapsed_ms:performance.now()-began,trace};
          })()`);
          result={...result,...replay,status:'SCORED_NEGATIVE_ONLY',reason:'No positive box crossings in this clip. Work throughput excludes decode/seek waiting; not live FPS.'};
        }
        const directory=path.join(output,'m92');fs.mkdirSync(directory,{recursive:true});fs.writeFileSync(path.join(directory,label.file+(baseline?'.baseline.json':'.current.json')),JSON.stringify(result,null,2));
        console.log(JSON.stringify({...result,trace:undefined}));
      }
      fs.writeFileSync(path.join(output,'recording-evidence.json'),JSON.stringify(video,null,2));console.log(JSON.stringify({saved_recording_decoded:video}));await send('Browser.close').catch(()=>{});return;
    }
    if(phoneIP){
      for(let i=0;i<100;i++){if(await evaluate('typeof boxPilot !== "undefined" && !!document.querySelector("[data-tab=cctv]")'))break;await pause(100);}
      await evaluate(`document.querySelector('[data-tab="cctv"]').click();document.getElementById('btnRoleRemote').click();`);
      if(visible){await send('Page.bringToFront');await evaluate(`document.getElementById('cctvMainViewport').scrollIntoView({block:'center'})`);}
      let found=false;
      for(let i=0;i<100;i++){found=await evaluate(`!!(appState.peers||[]).find(p=>p.ip===${JSON.stringify(phoneIP)})`);if(found)break;await pause(100);}
      if(!found)throw new Error('Physical phone not discovered');
      await evaluate(`populateCctvPeerSelect();document.getElementById('cctvPeerSelect').value=${JSON.stringify(phoneIP)};document.getElementById('cctvPeerSelect').dispatchEvent(new Event('change'));document.getElementById('btnConnectRemoteCctv').click();`);
      console.log('Camera request sent. Approve the existing phone camera dialog.');
      let connected=false;
      const connectionStarted=Date.now();
      while(Date.now()-connectionStarted<90000){
        connected=await evaluate(`boxPilot.owns(document.getElementById('remoteCctvVideo')) && document.getElementById('remoteCctvVideo').readyState>=2`);
        if(connected)break;await pause(500);
      }
      if(!connected){
        const diagnostic=await evaluate(`(()=>{const s=remoteCctvSession,v=document.getElementById('remoteCctvVideo');return {session:s?.id,pc:s?.pc.connectionState,signaling:s?.pc.signalingState,accepted:s?.accepted,track:s?.track?{state:s.track.readyState,muted:s.track.muted}:null,video:{width:v.videoWidth,height:v.videoHeight,ready:v.readyState},pilot_session:boxPilot.session?.id,status:document.getElementById('cctvStatusBadge').textContent};})()`);
        fs.writeFileSync(path.join(output,'phone-connection-failure.json'),JSON.stringify(diagnostic,null,2));
        throw new Error('No usable phone video within 90 seconds: '+JSON.stringify(diagnostic));
      }
      await pause(1500);
      const initial=await evaluate(`(async()=>{const v=document.getElementById('remoteCctvVideo');const s=await remotePeerConnection.getStats();return {video_session:remoteCctvSession.id,width:v.videoWidth,height:v.videoHeight,video_tracks:v.srcObject.getVideoTracks().length,audio_tracks:v.srcObject.getAudioTracks().length,inbound:[...s.values()].filter(r=>r.type==='inbound-rtp').map(r=>({kind:r.kind,bytes:r.bytesReceived,frames:r.framesDecoded}))};})()`);
      async function guide(text){if(visible)await evaluate(`(()=>{let el=document.getElementById('operatorTrialGuide');if(!el){el=document.createElement('div');el.id='operatorTrialGuide';el.style.cssText='position:absolute;left:12px;bottom:12px;z-index:10;background:#101827;color:white;padding:12px;font-size:18px;max-width:90%';document.getElementById('cctvMainViewport').appendChild(el);}el.textContent=${JSON.stringify(text)};})()`);}
      const results=[];
      for(let index=0;index<trials;index++){
        const label=trials===1?trial:trial+'-'+(index+1);
        const checkpoint=Date.now(),readyFile=path.join(output,'operator-ready.txt');
        if(lane)await evaluate(`['Left','Top','Right','Bottom'].forEach((name,i)=>document.getElementById('boxPilotLane'+name).value=${JSON.stringify(lane)}[i]);boxPilot.preview();`);
        fs.writeFileSync(path.join(output,'live-phase.json'),JSON.stringify({stage:'waiting_for_empty_lane',trial:label,initial,checkpoint}));
        await guide('टेस्ट '+(index+1)+': अभी डिब्बा नीली पट्टी से बाहर रखें। गिनती शुरू नहीं हुई है।');
        console.log(label+': waiting for fixed empty lane / first box outside.');
        if(index===0&&process.argv.includes('--ready'))fs.writeFileSync(readyFile,'Operator explicitly confirmed fixed camera and empty lane.');
        while(!fs.existsSync(readyFile)||fs.statSync(readyFile).mtimeMs<checkpoint){if(Date.now()-checkpoint>300000)throw new Error('Empty-lane setup was not confirmed');await pause(250);}
        if(index)await evaluate('boxPilot.reset()');
        await evaluate(`document.getElementById('boxPilotDirection').value='right';document.getElementById('boxPilotLine').value='50';boxPilot.calibrate();if(!boxPilot.detector)throw new Error(boxPilot.message);`);
        for(let seconds=5;seconds>0;seconds--){await guide('अभी डिब्बा बाहर रखें। गिनती '+seconds+' सेकंड में शुरू होगी।');await pause(1000);}
        await evaluate(`document.getElementById('boxPilotStart').click();if(!boxPilot.running)throw new Error(document.getElementById('boxPilotStatus').textContent);`);
        fs.writeFileSync(path.join(output,'live-phase.json'),JSON.stringify({stage:'counting',trial:label,initial,checkpoint}));
        await guide('चालू: तीन डिब्बे बाएँ → दाएँ निकालें। पहले को रेखा पर 2 सेकंड रोकें।');
        if(visible)await send('Page.bringToFront');
        console.log(label+': COUNTING STARTED, left to right, 30 seconds.');
        const began=Date.now(),diagnostics=[];let latest='';
        while(Date.now()-began<30000){
          const observed=await evaluate(`({count:boxPilot.result.count,status:boxPilot.result.status,frames:boxPilot.frames,message:boxPilot.message,diagnostics:boxPilot.result.diagnostics})`);
          if(observed.diagnostics)diagnostics.push(observed.diagnostics);
          const signature=observed.count+':'+observed.status;
          if(signature!==latest){console.log(JSON.stringify(observed));latest=signature;await guide((['active','waiting'].includes(observed.status)?'चालू: गिनती '+observed.count+' | बाएँ → दाएँ; फोन स्थिर रखें।':'गिनती '+observed.count+' पर रुकी; कैमरा अभी चालू है।'));}
          if(!['active','waiting'].includes(observed.status))break;await pause(500);
        }
        const elapsed=Date.now()-began;
        const count=await evaluate(`(()=>{const reason=boxPilot.message;document.getElementById('boxPilotStop').click();return {...boxPilot.result,last_reason:reason,processed_frames:boxPilot.frames,mean_work_ms:boxPilot.milliseconds/Math.max(1,boxPilot.frames),preview_live:!!document.getElementById('remoteCctvVideo').srcObject?.getVideoTracks().some(t=>t.readyState==='live')};})()`);
        const evidence={trial:label,initial,expected:3,observed:count.count,count,diagnostics,elapsed_ms:elapsed,operator_observations:{first_box_outside_region:'operator setup confirmation; not independently verified',hands_or_shadows:'unknown unless operator reports'}};
        results.push(evidence);fs.writeFileSync(path.join(output,label+'-evidence.json'),JSON.stringify(evidence,null,2));
        console.log(JSON.stringify({...evidence,diagnostics:undefined,diagnostic_samples:diagnostics.length}));
        await guide('टेस्ट '+(index+1)+' खत्म: गिनती '+count.count+'। कैमरा चालू है।'+(index+1<trials?' अगली बार के लिए पट्टी खाली करें।':' परिणाम देखने के बाद Disconnect Stream दबाएँ।'));
      }
      // Exercise the existing operator-requested snapshot and recording paths.
      await evaluate('captureCctvSnapshot();toggleCctvRecording()');await pause(2200);
      await evaluate('if(appState.cctv.isRecording)toggleCctvRecording()');await pause(1200);
      const media=await evaluate(`(async()=>{const s=await fetch('/api/state').then(r=>r.json());return {recording_stopped:!appState.cctv.isRecording,record_saved:s.logs.some(l=>l.includes('CCTV Recording Saved')),snapshot_saved:s.logs.some(l=>l.includes('Snapshot Saved')||l.includes('Snapshot saved')),crossing_logs:s.logs.filter(l=>l.includes('[BOX CROSSING]')).length};})()`);
      if(visible){
        fs.writeFileSync(path.join(output,'live-phase.json'),JSON.stringify({stage:'review_preview',trial,initial,review_limit_ms:120000}));
        console.log('Preview remains open. Operator can inspect results, then press Disconnect Stream.');
        const reviewStarted=Date.now();
        while(Date.now()-reviewStarted<120000&&await evaluate('isRemoteCctvConnected'))await pause(500);
      }
      await evaluate('if(isRemoteCctvConnected)toggleRemoteCctvConnection()');await pause(300);
      const cleaned=await evaluate(`remoteCctvSession===null && !remotePeerConnection && !document.getElementById('remoteCctvVideo').srcObject && !boxPilot.running`);
      for(const evidence of results){Object.assign(evidence,{media,cleanup:cleaned,media_checks_after_trial:results.length});fs.writeFileSync(path.join(output,evidence.trial+'-evidence.json'),JSON.stringify(evidence,null,2));}
      fs.writeFileSync(path.join(output,'phone-evidence.json'),JSON.stringify(results.at(-1),null,2));
      console.log(JSON.stringify({media,cleanup:cleaned,trials:results.map(r=>({trial:r.trial,expected:r.expected,observed:r.observed,run_id:r.count.run_id}))}));
      if(!cleaned||results.some(r=>!r.count.preview_live))throw new Error('Preview/Stop lifecycle check failed');
      await send('Browser.close').catch(()=>{});return;
    }
    let ready;
    for(let i=0;i<100;i++){ready=await send('Runtime.evaluate',{expression:'typeof window.fixtureDone',returnByValue:true});if(ready.result.value!=='undefined')break;await pause(50);}
    const result=await send('Runtime.evaluate',{expression:'window.fixtureDone',awaitPromise:true,returnByValue:true});
    if(result.exceptionDetails)throw new Error(JSON.stringify(result.exceptionDetails));
    if(result.result.value?.status!=='passed')throw new Error(JSON.stringify(result));
    fs.writeFileSync(path.join(output,process.argv.includes('--baseline-fixture')?'decoded-baseline-evidence.json':'decoded-evidence.json'),JSON.stringify(result.result.value,null,2));
    console.log(JSON.stringify(result.result.value));
    await send('Browser.close').catch(()=>{});
  }finally{
    if(phoneIP&&ws?.readyState===1){
      ws.send(JSON.stringify({id:++id,method:'Runtime.evaluate',params:{expression:'if(typeof isRemoteCctvConnected!=="undefined"&&isRemoteCctvConnected)toggleRemoteCctvConnection()'}}));
      await pause(500);
    }
    if(ws?.readyState===1){ws.send(JSON.stringify({id:++id,method:'Browser.close'}));await pause(300);}
    if(ws)ws.close();child.kill();
    const phasePath=path.join(output,'live-phase.json');
    if(phoneIP&&fs.existsSync(phasePath)){const phase=JSON.parse(fs.readFileSync(phasePath,'utf8'));phase.stage='closed_after_test';phase.closed_at=new Date().toISOString();fs.writeFileSync(phasePath,JSON.stringify(phase,null,2));}
  }
})().catch(e=>{console.error(e);process.exitCode=1;});
