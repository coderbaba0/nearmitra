(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../incoming-media.js'));else root.NearMitraHomeConsent=factory(root.NearMitraUIComponents,root.NearMitraIncomingMedia);})(globalThis,(C,Media)=>{
  'use strict';
  function mount(document,parent,scope,{fetch,onError=()=>{},onPending=()=>{},onRequest=()=>{},isOccupied=()=>false,capture,createPeerConnection,playRemote}={}){
    const win=document.defaultView,dialog=C.element(document,'dialog','nm-dialog nm-home-consent'),title=C.element(document,'h2','nm-dialog-title','Incoming media request'),summary=C.element(document,'p','nm-description'),buttons=C.element(document,'div','nm-dialog-actions'),active=C.element(document,'section','nm-home-incoming-session'),status=C.element(document,'p','nm-description'),video=C.element(document,'video','nm-home-incoming-video');
    title.id='nm-home-media-title';dialog.setAttribute('aria-labelledby',title.id);dialog.setAttribute('aria-describedby','nm-home-media-summary');summary.id='nm-home-media-summary';active.hidden=true;video.autoplay=true;video.muted=true;video.playsInline=true;video.hidden=true;
    let controller=null,closed=false,previous=null,shown='',enabled=false;
    const deny=C.button(document,'Deny',scope,()=>controller?.decide(false)),allow=C.button(document,'Allow requested media',scope,()=>controller?.decide(true),{primary:true}),cancel=C.button(document,'Cancel request',scope,()=>controller?.stop('Cancelled by Windows owner')),stop=C.button(document,'Stop incoming media',scope,()=>controller?.stop('Stopped by Windows owner'),{kind:'danger'});
    buttons.append(deny,allow,cancel);dialog.append(title,summary,buttons);active.append(status,stop,video);parent.append(dialog,active);
    const canCapture=typeof capture==='function'||typeof win.navigator?.mediaDevices?.getUserMedia==='function';
    function available(){return enabled&&canCapture&&!closed&&!scope.closed&&document.visibilityState!=='hidden'&&dialog.isConnected&&deny.isConnected&&allow.isConnected;}
    async function request(body,options){
      const abort=new AbortController(),timeout=win.setTimeout(()=>abort.abort(),2000);let reader;
      try{
        const headers={'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'};if(body.action==='attach'&&options?.events===1)headers['X-NearMitra-Media-Events']='1';
        const response=await fetch('/api/cctv/incoming-media',{method:'POST',headers,body:JSON.stringify(body),signal:abort.signal,keepalive:true,redirect:'error',credentials:'omit'});
        if(!response.ok||!(response.headers.get('content-type')||'').includes('application/json')){await response.body?.cancel?.();throw Error('Incoming media interface unavailable.');}
        reader=response.body.getReader();let text='',bytes=0;const decoder=new TextDecoder();for(;;){const part=await reader.read();if(abort.signal.aborted)throw Error('Incoming media request timed out.');if(part.done)break;bytes+=part.value.byteLength;if(bytes>256*1024){await reader.cancel();throw Error('Incoming media response exceeds its bound.');}text+=decoder.decode(part.value,{stream:true});}text+=decoder.decode();const value=JSON.parse(text);
        const version=response.headers.get('X-NearMitra-Media-Events');if(version!==null){if(version!=='1')throw Error('Incoming media event version is unsupported.');const meta={version:1},id=response.headers.get('X-NearMitra-Media-Request');if(id!==null)meta.requestID=id;for(const field of ['Oldest','Latest','Cursor']){const raw=response.headers.get('X-NearMitra-Media-'+field);if(raw!==null){if(!/^(0|[1-9][0-9]*)$/.test(raw)||!Number.isSafeInteger(Number(raw)))throw Error('Invalid incoming media cursor.');meta[field.toLowerCase()]=Number(raw);}}const resync=response.headers.get('X-NearMitra-Media-Resync');if(resync!==null&&resync!=='required')throw Error('Invalid incoming media resync.');meta.resync=resync==='required';value._mediaEvents=meta;}return value;
      }finally{win.clearTimeout(timeout);try{reader?.releaseLock();}catch(_){}}
    }
    function hide(){if(dialog.open)dialog.close();shown='';if(previous?.isConnected)previous.focus();previous=null;}
    function render(owner){
      if(closed)return;const r=owner.request,pending=r?.state==='pending';try{onRequest(pending?{id:r.id,name:'Nearby device',kind:r.binding?.camera&&r.binding?.microphone?'camera and microphone':r.binding?.camera?'camera':'microphone'}:null);}catch(_){}try{onPending(pending);}catch(_){}allow.disabled=deny.disabled=!!owner.action;
      if(pending&&available()){
        const binding=r.binding||{},kinds=[binding.camera&&'camera',binding.microphone&&'microphone'].filter(Boolean).join(' and ')||'media';summary.textContent='A peer requests this PC '+kinds+'. Allow applies only to this request and its existing permission scope.';
        if(shown!==r.id){shown=r.id;previous=document.activeElement;if(!dialog.open)dialog.showModal();deny.focus();}
      }else if(dialog.open)hide();
      active.hidden=!r||['pending','closed'].includes(r.state);status.textContent=typeof owner.message==='string'?owner.message.slice(0,512):'Incoming media';stop.disabled=!!owner.action;
    }
    controller=new Media.IncomingMedia({request,interfaceAvailable:available,isOccupied,setInterval:win.setInterval.bind(win),clearInterval:win.clearInterval.bind(win),setTimeout:win.setTimeout.bind(win),clearTimeout:win.clearTimeout.bind(win),
      capture:capture|| (constraints=>win.navigator.mediaDevices.getUserMedia(constraints)),createPeerConnection:createPeerConnection||(configuration=>new win.RTCPeerConnection(configuration)),
      playRemote:playRemote||(event=>{const audio=new win.Audio();audio.autoplay=true;audio.srcObject=event.streams?.[0]||new win.MediaStream([event.track]);audio.play().catch(()=>onError('Choose playback in the incoming media controls.'));return audio;}),
      preview:stream=>{video.srcObject=stream;video.hidden=!stream?.getVideoTracks?.().length;video.play().catch(()=>{});},clearPreview:stream=>{if(video.srcObject===stream){video.srcObject=null;video.hidden=true;}},render});
    scope.listen(dialog,'cancel',event=>{event.preventDefault();controller.decide(false);});
    scope.listen(dialog,'keydown',event=>{if(event.key==='Escape'){event.preventDefault();event.stopPropagation();controller.decide(false);}else if(event.key==='Tab'){const list=[deny,allow,cancel].filter(n=>!n.disabled),first=list[0],last=list.at(-1);if(event.shiftKey&&document.activeElement===first){event.preventDefault();last.focus();}else if(!event.shiftKey&&document.activeElement===last){event.preventDefault();first.focus();}}});
    scope.listen(document,'visibilitychange',()=>{if(document.visibilityState==='hidden')void controller.detach('Approval interface hidden');else if(enabled)void controller.tick();});
    scope.own(()=>{closed=true;enabled=false;if(controller.timer)win.clearInterval(controller.timer);controller.timer=null;hide();void controller.detach('Approval interface closed');dialog.remove();active.remove();});
    return Object.freeze({update(model){const next=model?.connected===true;if(next&&!enabled&&!closed){enabled=true;void controller.start();}else if(!next&&enabled){enabled=false;void controller.detach('Runtime disconnected');}},focusPending(){if(!closed&&dialog.open)deny.focus();},get busy(){return controller.busy;},controller,dialog});
  }
  return Object.freeze({mount});
});
