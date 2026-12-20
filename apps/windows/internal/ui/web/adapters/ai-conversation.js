(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUIAIConversation=factory();})(globalThis,()=>{
  'use strict';
  // Explicit presentation adapter for the existing My AI / Nearby AI contracts.
  // The parent owns the single desktop feed. No polling, storage, config writes,
  // model tools, fallback route or resource authority is introduced here.
  const MODES=Object.freeze(['my-ai','nearby-ai']);
  const ACTIONS=Object.freeze(['ask','stop','refresh','sharing.allow','sharing.revoke'].map(id=>'ui.agent.'+id));
  const LIMITS=Object.freeze({question:2000,json:256*1024,stream:1024*1024,line:64*1024,answer:256*1024,peers:100});
  const own=(v,k)=>{const d=v&&typeof v==='object'?Object.getOwnPropertyDescriptor(v,k):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
  const plain=v=>!!v&&typeof v==='object'&&!Array.isArray(v)&&[Object.prototype,null].includes(Object.getPrototypeOf(v))&&Reflect.ownKeys(v).every(k=>typeof k==='string'&&!['__proto__','prototype','constructor'].includes(k)&&Object.hasOwn(Object.getOwnPropertyDescriptor(v,k),'value'));
  const fields=(v,keys)=>plain(v)&&Reflect.ownKeys(v).length===keys.length&&keys.every(k=>Object.hasOwn(v,k));
  const bytes=v=>new TextEncoder().encode(v).length;
  const clean=(v,max=128)=>typeof v==='string'?v.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
  const text=(v,max,empty=true)=>typeof v==='string'&&bytes(v)<=max&&(empty||!!v.trim())&&!/[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f\u202a-\u202e\u2066-\u2069]/.test(v);
  const clone=v=>JSON.parse(JSON.stringify(v));
  const frozen=v=>{if(v&&typeof v==='object'&&!Object.isFrozen(v)){Object.values(v).forEach(frozen);Object.freeze(v);}return v;};
  const reply=(status,message='')=>Object.freeze({status,message});
  const initialProfile=()=>({provider:'none',model:'',configured:false,remote:true,enabled:false});
  function profileValue(value){
    if(!plain(value)||!['','none','ollama','gemini','openai','groq'].includes(own(value,'provider'))||!text(own(value,'model'),512)||!text(own(value,'token'),512,!own(value,'configured'))||!['configured','remote','enabled'].every(key=>typeof own(value,key)==='boolean'))return null;
    return {provider:value.provider||'none',model:clean(value.model,128),configured:value.configured,remote:value.remote,enabled:value.enabled,token:value.token};
  }
  function create({fetch=globalThis.fetch,onChange=()=>{},signal,now=Date.now}={}){
    if(![fetch,onChange,now].every(v=>typeof v==='function'))throw TypeError('Existing authenticated fetch and parent observation ports required');
    let active=false,closed=false,connected=false,denied=false,mode='my-ai',epoch=0,pending=0,pendingKind='',notice='',question='',answer='',askedQuestion='',answeredAt=null,complete=false,stopped=false,profile=null,review=null,sharingReview=null,reviewCounter=0,targetCounter=0,selectedTargetId='',targets=new Map(),sharing=null,sharingUncertain=false,sharingSaveUnconfirmed=false,model;
    const requests=new Set();
    const validQuestion=()=>text(question,LIMITS.question,false);
    const selected=()=>targets.get(selectedTargetId)||null;
    const current=captured=>active&&!closed&&connected&&!denied&&epoch===captured;
    function project(){const p=profile||initialProfile();model=frozen({active,connected:connected&&!denied,state:denied?'denied':connected?'active':'offline',mode,busy:pending>0,pendingKind,notice,profile:{provider:p.provider,model:p.model,configured:p.configured,remote:p.remote,enabled:p.enabled},question:{length:bytes(question),valid:validQuestion()},targets:[...targets.values()].map(t=>({id:t.id,label:t.label,avatar:t.avatar,online:true})),selectedTargetId,hasAnswer:complete&&!!answer,answeredAt,sharing:sharing?{...sharing,uncertain:sharingUncertain}:{known:false,allowed:false,sharingEnabled:false,aiEnabled:false,uncertain:sharingUncertain}});return model;}
    function publish(){project();if(closed)return;try{onChange(model);}catch(_){/* View observers cannot release the request owner. */}}
    function abortRequests(){for(const request of requests)request.abort();}
    function clearConversation(){answer='';askedQuestion='';answeredAt=null;complete=false;stopped=false;review=null;}
    function invalidate(accessDenied=false){epoch++;connected=false;denied=denied||accessDenied;profile=null;sharing=null;sharingReview=null;review=null;targets.clear();selectedTargetId='';clearConversation();if(accessDenied)question='';abortRequests();notice=denied?'Desktop access is unavailable. Reopen the connected application before sending a prompt.':'Desktop connection changed. Refresh the selected AI context before asking again.';publish();}
    async function body(request,response,consume,limit){
      let reader,finished=false;
      try{
        if([401,403].includes(response?.status)){invalidate(true);throw Error('Access denied');}
        if(!response?.ok){try{await response?.body?.cancel?.();}catch(_){}throw Error('Request failed');}
        if(!response.body?.getReader)throw Error('Readable response required');reader=response.body.getReader();let size=0;
        while(true){const part=await reader.read();if(request.signal.aborted)throw Error('Cancelled');if(part.done){finished=true;await consume(null,true);break;}size+=part.value.byteLength;if(size>limit)throw Error('Response limit');await consume(part.value,false);}
      }finally{if(reader){if(!finished)try{await reader.cancel();}catch(_){}reader.releaseLock();}else if(response?.body)try{await response.body.cancel();}catch(_){}}
    }
    async function json(route,input,captured){
      const request=new AbortController();requests.add(request);const timeout=setTimeout(()=>request.abort(),40000);
      try{
        const response=await fetch(route,{method:input===undefined?'GET':'POST',credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:input===undefined?{}:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},...(input===undefined?{}:{body:JSON.stringify(input)}),signal:request.signal});let raw='';const decoder=new TextDecoder('utf-8',{fatal:true});
        await body(request,response,(part,done)=>{raw+=decoder.decode(part||new Uint8Array(),{stream:!done});},LIMITS.json);
        if(!current(captured)||request.signal.aborted||!response.headers?.get('content-type')?.toLowerCase().includes('application/json'))throw Error('Stale or invalid response');const value=JSON.parse(raw);if(!plain(value))throw Error('Invalid response');return value;
      }catch(error){if(['LocalAccessError','NearMitraLocalAccessError'].includes(error?.name))invalidate(true);throw error;}finally{clearTimeout(timeout);requests.delete(request);}
    }
    async function refresh(){
      if(!active||closed||!connected||denied)return reply('denied');if(pending)return reply('busy');const captured=epoch;pending++;pendingKind='refresh';publish();
      try{
        review=null;sharingReview=null;complete=false;const data=await json('/api/agents/settings',undefined,captured),next=profileValue(own(data,'profile'));if(!next||data.version!==1)throw Error('Invalid profile');if(!current(captured))return reply('stale');profile=next;
        const target=selected();sharing=null;
        if(mode==='nearby-ai'&&target){const data=await json('/api/ai/selected-sharing?peer_id='+encodeURIComponent(target.peerId),undefined,captured);if(!current(captured)||selected()?.fingerprint!==target.fingerprint)return reply('stale');sharing=sharingValue(data,target);if(!sharing)throw Error('Invalid sharing metadata');sharingUncertain=false;}
        notice=mode==='my-ai'?'Configured model metadata refreshed. No prompt, inference or resource request was sent.':'Nearby metadata refreshed. The remote owner still decides whether your prompt is allowed. Local sharing settings describe the opposite direction.';if(sharingSaveUnconfirmed)notice+=' A previous sharing save was unconfirmed; current metadata is not proof of restart persistence.';return reply('ok',notice);
      }catch(_){if(current(captured)){profile=null;review=null;sharing=null;notice='AI metadata could not be confirmed. No prompt was sent. Review settings and refresh before asking.';}return reply(denied?'denied':current(captured)?'failed':'stale',notice);}
      finally{pending--;if(!pending)pendingKind='';publish();}
    }
    async function nearby(captured,target,prompt){
      const request=new AbortController();requests.add(request);const timeout=setTimeout(()=>request.abort(),310000);let buffered='',receivedDone=false,receivedError=false;const decoder=new TextDecoder('utf-8',{fatal:true});
      function consumeLine(line){if(!line.trim())return;if(receivedDone||bytes(line)>LIMITS.line)throw Error('Packet limit or trailing response');const packet=JSON.parse(line);if(!plain(packet))throw Error('Invalid packet');if(['disabled','error'].includes(own(packet,'status'))||own(packet,'error_code')==='ai_disabled'||own(packet,'error')){receivedError=true;throw Error('Remote request failed');}const chunk=packet.reply??packet.response??packet.text??packet.message??packet.content??packet.delta??'';if(typeof chunk!=='string'||bytes(answer)+bytes(chunk)>LIMITS.answer)throw Error('Answer limit');if(!current(captured)||selected()?.fingerprint!==target.fingerprint)throw Error('Stale target');answer+=chunk;if(packet.done===true||['done','success','ok'].includes(packet.status))receivedDone=true;publish();}
      try{
        const response=await fetch('/api/ai/nearby-query',{method:'POST',credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:{'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:JSON.stringify({peer_id:target.peerId,prompt}),signal:request.signal});
        await body(request,response,(part,done)=>{buffered+=decoder.decode(part||new Uint8Array(),{stream:!done});let end;while((end=buffered.indexOf('\n'))>=0){const line=buffered.slice(0,end);buffered=buffered.slice(end+1);consumeLine(line);}if(bytes(buffered)>LIMITS.line)throw Error('Packet limit');if(done&&buffered.trim()){consumeLine(buffered);buffered='';}},LIMITS.stream);
        if(!receivedDone||receivedError||request.signal.aborted)throw Error('Incomplete response');
      }catch(error){if(['LocalAccessError','NearMitraLocalAccessError'].includes(error?.name))invalidate(true);throw error;}finally{clearTimeout(timeout);requests.delete(request);}
    }
    async function ask(input){
      if(!fields(input,['reviewId','approved'])||input.approved!==true||!review||input.reviewId!==review.reviewId||!validQuestion())return reply('denied','Review the current prompt and destination before sending.');
      const approved=review;review=null;if(approved.epoch!==epoch||approved.mode!==mode||approved.question!==question||approved.profileToken!==(profile?.token||'')||approved.targetFingerprint!==(selected()?.fingerprint||''))return reply('stale','The selected AI context changed. Review it again.');
      if(mode==='my-ai'&&!profile?.configured||mode==='nearby-ai'&&!selected())return reply('denied','Choose a configured model or connected Nearby device.');
      const captured=epoch,target=selected(),prompt=question;pending++;pendingKind='ask';clearConversation();askedQuestion=prompt;publish();
      try{
        if(mode==='my-ai'){
          // Keep the original /query payload and semantics. Unlike strict saved
          // Agent /ask, this legacy endpoint has no atomic profile-token fence;
          // before/after metadata checks suppress changed-context presentation.
          const before=await json('/api/agents/settings',undefined,captured),currentProfile=profileValue(own(before,'profile'));if(!currentProfile||currentProfile.token!==approved.profileToken)throw Error('Profile changed');
          const data=await json('/api/ai/query',{prompt},captured);if(!text(own(data,'response'),LIMITS.answer,false))throw Error('Invalid answer');const candidate=data.response;
          const after=await json('/api/agents/settings',undefined,captured),afterProfile=profileValue(own(after,'profile'));if(!afterProfile||afterProfile.token!==approved.profileToken)throw Error('Profile changed');
          if(!current(captured))return reply('stale');answer=candidate;
        }else await nearby(captured,target,prompt);
        if(!current(captured))return reply('stale');complete=true;answeredAt=new Date(Number(now())).toISOString();if(question===prompt)question='';notice=mode==='my-ai'?'Configured provider response received. Text is not a verified device observation or an executed action.':'Nearby response completed. This does not authenticate device identity or grant resource authority.';return reply('ok',notice);
      }catch(_){if(current(captured)){complete=false;notice=stopped?'Prompt stopped. Partial text is incomplete; provider cleanup may still be pending.':'No complete AI response was confirmed. No automatic retry or alternate provider request was sent.';}return reply(denied?'denied':!current(captured)?'stale':stopped?'aborted':'failed',notice);}
      finally{pending--;if(!pending)pendingKind='';publish();}
    }
    function observe(raw,meta={}){
      if(closed||!active)return;if(own(meta,'denied')===true)return invalidate(true);if(denied)return;if(own(meta,'connected')!==true||!plain(raw))return invalidate();connected=true;
      const peers=own(raw,'peers'),next=new Map(),oldByFingerprint=new Map([...targets.values()].map(t=>[t.fingerprint,t]));
      if(Array.isArray(peers)&&peers.length<=10000){for(let i=0;i<Math.min(peers.length,LIMITS.peers);i++){const peer=own(peers,String(i));if(!plain(peer)||own(peer,'is_online')!==true)continue;const peerId=own(peer,'id'),ip=own(peer,'ip'),port=own(peer,'port')??43889;if(!text(peerId,512,false)||peerId==='unknown_device_id'||!text(ip,128,false)||!Number.isSafeInteger(port)||port<1||port>65535)continue;const fingerprint=JSON.stringify([peerId,ip,port]),old=oldByFingerprint.get(fingerprint),id=old?.id||'ai-target-'+(++targetCounter);next.set(id,{id,peerId,fingerprint,label:clean(own(peer,'name'),100)||'Nearby device',avatar:clean(own(peer,'avatar_emoji'),32)});}}
      if(selectedTargetId&&!next.has(selectedTargetId)){epoch++;review=null;sharingReview=null;sharing=null;if(pendingKind==='sharing')sharingUncertain=true;clearConversation();abortRequests();selectedTargetId='';notice='The selected Nearby route changed or disconnected. Choose the current device again.'+(sharingUncertain?' Local sharing changes may be unconfirmed; refresh after choosing the device again.':'');}
      targets=next;publish();
    }
    function setMode(value){if(closed||pending||!MODES.includes(value))return false;if(value!==mode){mode=value;epoch++;review=null;sharingReview=null;sharing=null;question='';clearConversation();notice='Review the prompt destination before sending.';}publish();return true;}
    function selectTarget(value){if(!active||closed||pending||!connected||denied||typeof value!=='string'||value&&!targets.has(value))return false;if(value!==selectedTargetId){selectedTargetId=value;epoch++;review=null;sharingReview=null;sharing=null;clearConversation();}publish();return true;}
    function setQuestion(value){if(closed||pending||typeof value!=='string'||!text(value,LIMITS.question))return false;question=value;review=null;publish();return true;}
    function getReview(){if(!active||closed||!connected||denied||pending||!validQuestion()||mode==='my-ai'&&!profile?.configured||mode==='nearby-ai'&&!selected())return null;review={reviewId:'ai-conversation-review-'+(++reviewCounter),epoch,mode,question,profileToken:profile?.token||'',targetFingerprint:selected()?.fingerprint||''};return frozen({reviewId:review.reviewId,mode,question,profile:profile?{provider:profile.provider,model:profile.model,configured:profile.configured,remote:profile.remote,enabled:profile.enabled}:initialProfile(),device:selected()?{label:selected().label}:null,disclosure:mode==='nearby-ai'?'This prompt is sent to the selected Nearby device. Its owner must allow access.':profile.remote?'This prompt is sent to the configured remote provider.':'This prompt is sent to the configured loopback model endpoint.'});}
    function sharingValue(data,target){return plain(data)&&data.peer_id===target.peerId&&['allowed','sharing_enabled','ai_enabled'].every(key=>typeof own(data,key)==='boolean')?{known:true,allowed:data.allowed,sharingEnabled:data.sharing_enabled,aiEnabled:data.ai_enabled}:null;}
    function getPrivateSharingReview(allow){if(typeof allow!=='boolean'||!active||closed||!connected||denied||pending||mode!=='nearby-ai'||!selected()||!profile||!sharing?.known||sharingUncertain||allow&&(sharing.allowed||!sharing.sharingEnabled||!sharing.aiEnabled)||!allow&&!sharing.allowed)return null;sharingReview={reviewId:'ai-sharing-review-'+(++reviewCounter),epoch,allow,targetFingerprint:selected().fingerprint,profileToken:profile.token,expectedAllowed:sharing.allowed};return frozen({reviewId:sharingReview.reviewId,allow,label:selected().label,provider:profile.provider,direction:'local_ai_serves_selected_peer',sharingEnabled:sharing.sharingEnabled,aiEnabled:sharing.aiEnabled});}
    async function changeSharing(action,input){
      const allow=action==='sharing.allow',approved=sharingReview;sharingReview=null;
      if(!fields(input,['reviewId','approved'])||input.approved!==true||!approved||input.reviewId!==approved.reviewId||approved.allow!==allow||approved.epoch!==epoch||approved.targetFingerprint!==selected()?.fingerprint||approved.profileToken!==profile?.token)return reply('denied','Review this exact local AI sharing change again.');
      const target=selected(),captured=epoch;pending++;pendingKind='sharing';let wrote=false;notice='Checking the selected device and saved local sharing settings. No remote AI permission is granted.';publish();
      try{
        const settings=await json('/api/agents/settings',undefined,captured),p=profileValue(own(settings,'profile'));if(!p||p.token!==approved.profileToken)throw Error('Changed model');
        const before=sharingValue(await json('/api/ai/selected-sharing?peer_id='+encodeURIComponent(target.peerId),undefined,captured),target);if(!before||before.allowed!==approved.expectedAllowed||allow&&(!before.aiEnabled||!before.sharingEnabled)||!current(captured)||selected()?.fingerprint!==target.fingerprint)throw Error('Sharing changed');
        sharing=null;sharingUncertain=true;sharingSaveUnconfirmed=true;review=null;wrote=true;publish();
        const result=await json('/api/ai/peer-permission',{peer_id:target.peerId,allow},captured);if(result.peer_id!==target.peerId||result.allowed!==allow)throw Error('Unconfirmed save');
        const after=sharingValue(await json('/api/ai/selected-sharing?peer_id='+encodeURIComponent(target.peerId),undefined,captured),target);if(!after||after.allowed!==allow||!current(captured)||selected()?.fingerprint!==target.fingerprint)throw Error('Unconfirmed sharing');sharing=after;sharingUncertain=false;sharingSaveUnconfirmed=false;profile=p;
        notice=allow?'Selected device may use this computer\'s shared AI while global sharing is enabled. This does not grant access to that device\'s AI.':'Local AI access removal was saved and refreshed for the selected device. Global sharing and other device permissions were unchanged.';return reply('ok',notice);
      }catch(_){if(current(captured)){sharing=null;sharingUncertain=wrote;notice=wrote?'The sharing save was not confirmed. Some session settings may have changed; refresh saved state before deciding the permission status. No retry was sent.':'The sharing review is no longer current. Refresh and review this device again; no permission write was sent.';}return reply(denied?'denied':!current(captured)?'stale':'failed',notice);}
      finally{pending--;if(!pending)pendingKind='';publish();}
    }
    async function dispatch(id,input={}){
      if(!ACTIONS.includes(id)||!plain(input))return reply('denied');const action=id.slice(9);
      if(action==='stop'){if(!fields(input,[])||!pending)return reply('denied');stopped=true;review=null;complete=false;abortRequests();notice=pendingKind==='sharing'?'Sharing cancellation requested. Settings may already have changed; no rollback is claimed. The response remains owned until actual cleanup finishes.':'Stopping the prompt. The current response remains owned until its actual cleanup finishes.';publish();return reply('ok',notice);}
      if(!active||closed||!connected||denied)return reply('denied');if(pending)return reply('busy');if(action==='refresh')return fields(input,[])?refresh():reply('denied');if(action.startsWith('sharing.'))return changeSharing(action,input);return ask(input);
    }
    function activate(){if(closed||active||pending||signal?.aborted)return false;active=true;epoch++;publish();return true;}
    function deactivate(){if(!active)return;active=false;invalidate();question='';publish();}
    function dispose(){if(closed)return;deactivate();closed=true;abortRequests();question='';profile=null;targets.clear();clearConversation();project();signal?.removeEventListener('abort',dispose);}
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,observe,setMode,selectTarget,setQuestion,getSnapshot:()=>model,getReview,getPrivateReview:getReview,getPrivateSharingReview,getPrivateConversation(){return active&&!closed&&connected&&!denied?frozen({mode,question,askedQuestion,answer,answeredAt,access:mode==='my-ai'?'configured_provider_response':'nearby_device_response',complete,stopped}):null;},actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending;}})});
  }
  return Object.freeze({create,MODES,ACTIONS,LIMITS});
});
