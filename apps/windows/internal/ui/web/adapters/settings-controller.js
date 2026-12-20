(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./device-presentation.js'),require('../themes/accent.js'));else root.NearMitraUISettingsController=factory(root.NearMitraUIDevicePresentation,root.NearMitraUIAccent);})(globalThis,(Devices,Accent)=>{
  'use strict';
  // Presentation orchestration only. The existing config, media consent, protected
  // credential and Home theme owners remain authoritative for every operation.
  const CATEGORIES=Object.freeze(['general','devices','network','security','ai','storage','integrations','advanced']);
  const DESTINATIONS=Object.freeze(['home','devices','protocols','mcp','extensions','resources','audio','camera']);
  const ACTIONS=Object.freeze(['refresh','theme','accent','autostart','notifications','profile.save','profile.reset','security.save','trust.add','trust.remove','ai.save','ai.check','ai.share','folder.open','open'].map(id=>'ui.settings.'+id));
  const ACCENTS=Object.freeze(Accent.PALETTE.map(value=>value.id));
  const PROVIDERS=Object.freeze(['ollama','gemini','openai','groq']);
  const AI_FIELDS=Object.freeze(['provider','gemini_model','openai_model','groq_model','ollama_url','ollama_model','temperature','system_prompt','gemini_api_key','openai_api_key','groq_api_key']);
  const SECURITY_FIELDS=Object.freeze(['allow_camera','allow_audio','allow_screen','always_trust','trusted_devices']);
  const own=(value,key)=>{const d=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
  function plain(value){return !!value&&typeof value==='object'&&!Array.isArray(value)&&[Object.prototype,null].includes(Object.getPrototypeOf(value))&&Reflect.ownKeys(value).every(key=>typeof key==='string'&&!['__proto__','prototype','constructor'].includes(key)&&Object.hasOwn(Object.getOwnPropertyDescriptor(value,key),'value'));}
  function array(value,max){if(!Array.isArray(value)||Object.getPrototypeOf(value)!==Array.prototype||value.length>max||Reflect.ownKeys(value).length!==value.length+1)return null;for(let i=0;i<value.length;i++)if(!Object.hasOwn(Object.getOwnPropertyDescriptor(value,String(i))||{},'value'))return null;return value;}
  const fields=(value,keys)=>plain(value)&&Reflect.ownKeys(value).length===keys.length&&keys.every(key=>Object.hasOwn(value,key));
  const clean=(value,max=128)=>typeof value==='string'?value.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
  const valueText=(value,max,{empty=true,multiline=false}={})=>typeof value==='string'&&new TextEncoder().encode(value).length<=max&&(empty||!!value.trim())&&!(multiline?/[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f\u202a-\u202e\u2066-\u2069]/:/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/).test(value);
  const clone=value=>JSON.parse(JSON.stringify(value));
  const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
  const freeze=value=>{if(value&&typeof value==='object'&&!Object.isFrozen(value)){Object.values(value).forEach(freeze);Object.freeze(value);}return value;};
  const reply=(status,message='')=>Object.freeze({status,message});
  const FAILURE='Could not confirm the settings operation. Some changes may remain active for this session. Check local storage and review saved state before trying again.';
  function securityValue(value){
    if(!plain(value)||!SECURITY_FIELDS.slice(0,4).every(key=>typeof own(value,key)==='boolean'))return null;
    const trusted=own(value,'trusted_devices')===null?[]:array(own(value,'trusted_devices'),256);
    if(!trusted||!trusted.every(id=>valueText(id,512,{empty:false})))return null;
    return {allow_camera:value.allow_camera,allow_audio:value.allow_audio,allow_screen:value.allow_screen,always_trust:value.always_trust,trusted_devices:[...trusted]};
  }
  function aiValue(value){
    if(!plain(value)||!PROVIDERS.includes(own(value,'provider')))return null;
    const output={provider:value.provider};
    for(const key of ['gemini_model','openai_model','groq_model','ollama_url','ollama_model','system_prompt']){
      if(!valueText(own(value,key),key==='system_prompt'?32768:key==='ollama_url'?8192:512,{multiline:key==='system_prompt'}))return null;
      output[key]=value[key];
    }
    if(typeof own(value,'temperature')!=='number'||!Number.isFinite(value.temperature)||value.temperature<0||value.temperature>10)return null;
    if(!['gemini','openai','groq'].every(key=>typeof own(value,key+'_set')==='boolean')||typeof own(value,'share_ai')!=='boolean')return null;
    output.temperature=value.temperature;
    return {value:output,keySet:{gemini:value.gemini_set,openai:value.openai_set,groq:value.groq_set},sharing:value.share_ai};
  }
  function aiInput(value,baseline){
    if(!fields(value,AI_FIELDS)||!PROVIDERS.includes(value.provider))return null;
    const output={provider:value.provider};
    for(const key of AI_FIELDS.filter(key=>!['provider','temperature'].includes(key))){
      const limit=key==='system_prompt'?32768:key==='ollama_url'?8192:key.endsWith('_api_key')?4096:512;
      if(!valueText(value[key],limit,{multiline:key==='system_prompt'}))return null;
      // The existing merge endpoint uses empty strings as KEEP, not clear. Never
      // tell an editor that clearing a stored model, URL or prompt was applied.
      if(!key.endsWith('_api_key')&&baseline[key]&&!value[key])return null;
      output[key]=value[key];
    }
    if(typeof value.temperature!=='number'||!Number.isFinite(value.temperature)||value.temperature<0||value.temperature>10)return null;
    if(value.temperature===0&&baseline.temperature!==0)return null;
    // Omit an unchanged zero: the backend intentionally only accepts >0.
    if(value.temperature>0)output.temperature=value.temperature;
    return output;
  }
  function create({fetch=globalThis.fetch,subscribeState,onChange=()=>{},onNavigate=()=>{},onTheme=()=>reply('denied'),getAccent=()=>({id:'mint',saved:false,state:'default'}),onAccent=()=>reply('denied'),subscribeAccent=()=>()=>{},getStateRequestSequence=null,signal,now=Date.now}={}){
    if(![fetch,subscribeState,onChange,onNavigate,onTheme,getAccent,onAccent,subscribeAccent,now].every(value=>typeof value==='function'))throw TypeError('Existing settings fetch, parent feed, theme and appearance ports required');
    if(getStateRequestSequence!==null&&typeof getStateRequestSequence!=='function')throw TypeError('Trusted state read-order port required');
    let active=false,closed=false,denied=false,connected=false,epoch=0,pending=0,unsubscribe=null,category='general',query='',notice='',version=null;
    let preferences={autostart:null,notifications:null,theme:null},profile={name:'',emoji:''},saveDirectory='',security=null,securityCurrent=false,ai=null,aiCurrent=false;
    let local={state:'not_requested',observedAt:null,runtimeAnswered:null,modelFound:null},sequence=0,model;
    const requests=new Set(),drafts=new Map(),peerKeys=new Map(),trustKeys=new Map(),loadAttempted=new Set(),confirmedFields=new Map(),savedMetadata=new Map();let peers=new Map(),trustRows=new Map(),metadata=[],accentUnsubscribe=null;
    const newId=prefix=>prefix+'-'+(++sequence);
    const current=captured=>active&&!closed&&connected&&!denied&&captured===epoch;
    function invalidateDrafts(){drafts.clear();}
    const validSequence=value=>Number.isSafeInteger(value)&&value>=0;
    function acknowledge(field,value){
      // A state read begun before this acknowledgement can finish afterward.
      // The existing serial Home feed supplies its actual request-start cursor;
      // this is UI publication ordering, not a server revision or backend CAS.
      let sequence=null;try{sequence=getStateRequestSequence?.();}catch(_){}
      if(validSequence(sequence))confirmedFields.set(field,{sequence,value:clone(value)});else confirmedFields.delete(field);
      if(field==='profile')profile=clone(value);else preferences={...preferences,[field]:value};
    }
    function ordered(field,value,sequence){const fence=confirmedFields.get(field);if(!fence)return value;if(!validSequence(sequence)||sequence<=fence.sequence)return clone(fence.value);confirmedFields.delete(field);return value;}
    function appearance(){let value;try{value=getAccent();}catch(_){}const valid=plain(value)&&ACCENTS.includes(own(value,'id'))&&['saved','session','default','invalid'].includes(own(value,'state'))&&typeof own(value,'saved')==='boolean',choice=Accent.PALETTE.find(item=>item.id===(valid?value.id:'mint')),state=valid?value.state:'invalid';return {id:choice.id,label:choice.label,saved:valid&&value.saved===true&&state==='saved',state,notice:state==='session'?'Accent applied for this session; appearance could not be saved.':state==='invalid'?'Saved appearance could not be read. Choose an accent to save a new preference.':''};}
    function targets(raw,meta){
      const values=array(own(raw,'peers'),1000)||[],next=new Map(),nextKeys=new Map(),reported=[],records=[];
      for(const value of values){if(!plain(value))continue;const rawId=own(value,'id'),address=own(value,'ip');if(!valueText(rawId,512,{empty:false})||!valueText(address,256,{empty:false}))continue;
        const key=JSON.stringify([rawId,address]),id=peerKeys.get(key)||newId('settings-peer');nextKeys.set(key,id);
        if(next.size>=100)break;const label=clean(own(value,'name'),128),emoji=Devices.avatar(own(value,'avatar_emoji')),icon=Devices.deviceIcon(own(value,'platform'),own(value,'device_type')),online=typeof own(value,'is_online')==='boolean'?value.is_online:own(value,'online')===true;
        next.set(id,{deviceId:rawId,address,label:label||'Nearby device',emoji,icon,online});
        const alias=own(value,'internet_device_id');reported.push({source:'reported-id',deviceId:rawId,ids:[rawId,...(valueText(alias,512,{empty:false})&&alias!==rawId?[alias]:[])],address,label,emoji,icon});
      }peers=next;peerKeys.clear();for(const [key,id]of nextKeys)peerKeys.set(key,id);
      records.push(...reported);
      const wan=own(meta,'wanState'),saved=plain(wan)?array(own(wan,'trusted_devices'),1000)||[]:[];
      for(const value of saved){if(!plain(value))continue;const rawId=own(value,'id');if(!valueText(rawId,512,{empty:false}))continue;records.push({source:'saved-metadata',deviceId:rawId,ids:[rawId],address:'',label:clean(own(value,'name'),128),emoji:Devices.avatar(own(value,'avatar_emoji')),icon:Devices.deviceIcon(own(value,'platform'),own(value,'device_type'),'globe')});if(records.length>=356)break;}
      for(const value of array(own(raw,'lan_devices'),1000)||[]){if(!plain(value))continue;const address=own(value,'ip');if(!valueText(address,256,{empty:false})||reported.some(row=>row.address===address))continue;records.push({source:'lan',deviceId:'',ids:[],address,label:clean(own(value,'hostname'),128)||clean(own(value,'name'),128),emoji:Devices.avatar(own(value,'avatar_emoji')),icon:Devices.deviceIcon(own(value,'platform'),own(value,'device_type'))});if(records.length>=456)break;}
      metadata=records;
    }
    function matchMetadata(deviceId){
      const reported=metadata.filter(row=>row.source==='reported-id'&&row.ids.includes(deviceId)),saved=metadata.filter(row=>row.source==='saved-metadata'&&row.ids.includes(deviceId));
      let matches=reported.length?reported:saved,matchState=reported.length?'reported-id':'saved-metadata';
      if(!matches.length){matches=metadata.filter(row=>row.address===deviceId);matchState='legacy-address';}
      if(!matches.length){matches=metadata.filter(row=>row.label&&row.label===deviceId);matchState='legacy-name';}
      if(!matches.length)return null;
      const unique=new Map();for(const row of matches)unique.set(JSON.stringify([row.deviceId,row.address,row.label,row.emoji,row.icon]),row);
      if(unique.size!==1)return {label:'Ambiguous saved device',emoji:null,icon:'devices',matchState:'ambiguous'};
      const row=[...unique.values()][0];return row.label?{label:row.label,emoji:row.emoji,icon:row.icon,matchState}:null;
    }
    function remapTrust(){
      trustRows=new Map();const nextKeys=new Map(),kept=new Set();
      if(security)for(const deviceId of security.trusted_devices){const id=trustKeys.get(deviceId)||newId('settings-trust');nextKeys.set(deviceId,id);kept.add(deviceId);let detail=matchMetadata(deviceId);
        if(detail?.matchState==='ambiguous')savedMetadata.delete(deviceId);
        else if(detail)savedMetadata.set(deviceId,clone(detail));
        else if(savedMetadata.has(deviceId))detail={...savedMetadata.get(deviceId),matchState:'historical'};
        trustRows.set(id,{deviceId,...(detail||{label:'Unknown saved device',emoji:null,icon:'devices',matchState:'unknown'})});
      }
      for(const key of savedMetadata.keys())if(!kept.has(key))savedMetadata.delete(key);trustKeys.clear();for(const [key,id]of nextKeys)trustKeys.set(key,id);
    }
    function project(){
      remapTrust();
      model=freeze({active,connected:connected&&!denied,state:denied?'denied':connected?'active':'offline',busy:pending>0,category,query,notice,version,
        preferences:clone(preferences),appearance:appearance(),profile:{name:clean(profile.name,128),emoji:clean(profile.emoji,32)},hasSaveDirectory:!!saveDirectory,
        availableDevices:[...peers].map(([id,p])=>({id,label:p.label,emoji:p.emoji,online:p.online})),
        security:{loaded:!!security,current:securityCurrent&&connected&&!denied,allowCamera:security?.allow_camera??null,allowAudio:security?.allow_audio??null,allowScreen:security?.allow_screen??null,alwaysTrust:security?.always_trust??null,trustedCount:security?.trusted_devices.length??null,devices:[...trustRows].map(([id,row])=>({id,label:row.label,emoji:row.emoji,icon:row.icon,matchState:row.matchState}))},
        ai:{loaded:!!ai,current:aiCurrent&&connected&&!denied,provider:ai?.value.provider||null,models:ai?{gemini:clean(ai.value.gemini_model,128),openai:clean(ai.value.openai_model,128),groq:clean(ai.value.groq_model,128),ollama:clean(ai.value.ollama_model,128)}:{gemini:null,openai:null,groq:null,ollama:null},keySet:ai?clone(ai.keySet):{gemini:null,openai:null,groq:null},sharing:ai?.sharing??null,local:clone(local)},
        coverage:'Existing profile, appearance, startup, notifications, media preferences, legacy saved devices, protected AI configuration and received-folder opening. No new permission, automatic update, cleanup, telemetry, localization, system-theme or settings import/export backend.'});
      return model;
    }
    function publish(){project();if(!closed)onChange(model);return model;}
    function abortRequests(){for(const controller of requests)controller.abort();}
    function invalidate(access=false){connected=false;denied=denied||access;epoch++;securityCurrent=aiCurrent=false;invalidateDrafts();confirmedFields.clear();metadata=[];savedMetadata.clear();abortRequests();notice=access?'Local access expired. Reopen NearMitra from the trusted launcher.':'Desktop state unavailable. Retained settings may be historical.';publish();}
    async function request(route,body,{empty=false}={}){
      const controller=new AbortController();requests.add(controller);if(signal?.aborted)controller.abort();let reader,complete=false;
      try{
        if(controller.signal.aborted)throw Error('Cancelled');const init={method:body===undefined?'GET':'POST',signal:controller.signal,credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:{Accept:'application/json'}};
        if(body!==undefined){init.headers['Content-Type']='application/json';init.headers['X-NearMitra-Workspace']='user-action';init.body=JSON.stringify(body);if(new TextEncoder().encode(init.body).length>64*1024)throw Error('Request limit');}
        const response=await fetch(route,init);
        // Retire authority before response cleanup, including rejected or slow
        // cleanup. The pending request still owns that cleanup until it returns.
        if([401,403].includes(response?.status)){invalidate(true);try{await response?.body?.cancel?.();}catch(_){}throw Error('Denied');}
        if(controller.signal.aborted){await response?.body?.cancel?.();throw Error('Cancelled');}
        if(!response?.ok){await response?.body?.cancel?.();return {ok:false,data:null,status:response?.status};}
        if(empty){await response.body?.cancel?.();return {ok:true,data:null,status:response.status};}
        if(!(response.headers?.get('content-type')||'').toLowerCase().startsWith('application/json')){await response.body?.cancel?.();throw Error('Invalid response type');}
        reader=response.body?.getReader?.();if(!reader)throw Error('Missing bounded response');let size=0,text='';const decoder=new TextDecoder('utf-8',{fatal:true});
        for(;;){const part=await reader.read();if(part.done){complete=true;break;}size+=part.value.byteLength;if(size>512*1024)throw Error('Response limit');text+=decoder.decode(part.value,{stream:true});}
        text+=decoder.decode();if(controller.signal.aborted)throw Error('Cancelled');const data=JSON.parse(text);if(!plain(data))throw Error('Invalid metadata');return {ok:true,data,status:response.status};
      }catch(error){if(error?.name==='LocalAccessError')invalidate(true);throw error;}
      finally{if(reader){if(!complete)try{await reader.cancel();}catch(_){}reader.releaseLock();}requests.delete(controller);}
    }
    async function readSecurity(captured){const response=await request('/api/streaming/security');const next=response.ok?securityValue(response.data):null;if(!next)throw Error('Invalid security');if(current(captured)){security=next;securityCurrent=true;}return next;}
    async function readAI(captured,check=false){const response=await request('/api/ai/get-config'+(check?'?check_local_ollama=1':''));const next=response.ok?aiValue(response.data):null;if(!next)throw Error('Invalid AI settings');if(current(captured)){if(ai&&!same(ai.value,next.value)&&!check)local={state:'not_requested',observedAt:null,runtimeAnswered:null,modelFound:null};ai=next;aiCurrent=true;if(check){const observation=own(response.data,'local_ollama_capability'),at=own(observation,'observed_at');if(!plain(observation)||!['available','unavailable','unknown'].includes(own(observation,'status'))||typeof at!=='string'||!Number.isFinite(Date.parse(at))||Date.parse(at)>Number(now())||typeof own(observation,'runtime_answered')!=='boolean'||typeof own(observation,'model_found')!=='boolean')throw Error('Invalid local observation');local={state:observation.status,observedAt:at,runtimeAnswered:observation.runtime_answered,modelFound:observation.model_found};}}return next;}
    async function readPreference(kind,captured){const response=await request('/api/settings/'+kind);if(!response.ok||typeof own(response.data,kind)!=='boolean')throw Error('Invalid preference');if(current(captured))acknowledge(kind,response.data[kind]);return response.data[kind];}
    async function load(kind,explicit=false){
      if(!active||closed||!connected||denied||pending)return reply('denied');const captured=epoch;pending++;publish();
      try{if(kind==='security')await readSecurity(captured);else if(kind==='ai')await readAI(captured);else{await readPreference('autostart',captured);if(current(captured))await readPreference('notifications',captured);}
        if(!current(captured))return reply('stale');notice=explicit?'Saved settings refreshed. No resource, model or capture was started.':'';return reply('ok',notice);
      }catch(_){if(current(captured)){if(kind==='security')securityCurrent=false;else if(kind==='ai')aiCurrent=false;notice='Saved settings could not be refreshed. Retained values are historical; no changes were requested.';}return reply(denied?'denied':'failed',notice);}
      finally{pending--;if(!closed)publish();}
    }
    function loadCategory(){if(!active||!connected||denied||pending||!['security','ai'].includes(category)||loadAttempted.has(category))return;loadAttempted.add(category);void load(category);}
    function observe(raw,meta={}){
      if(!active||closed)return;if(own(meta,'denied')===true)return invalidate(true);if(denied)return;
      if(own(meta,'connected')!==true||!plain(raw)){if(connected)invalidate();return;}
      const settings=own(raw,'settings'),device=own(raw,'local_device');if(!plain(settings)||!plain(device)||!['autostart','notifications'].every(key=>typeof own(settings,key)==='boolean')||!['dark','light'].includes(own(settings,'theme'))||!valueText(own(device,'name'),512)||!valueText(own(device,'avatar_emoji'),128)){if(connected)invalidate();return;}
      const sequence=own(meta,'stateRequestSequence');connected=true;preferences={autostart:ordered('autostart',settings.autostart,sequence),notifications:ordered('notifications',settings.notifications,sequence),theme:ordered('theme',settings.theme,sequence)};profile=ordered('profile',{name:device.name,emoji:device.avatar_emoji},sequence);saveDirectory=valueText(own(settings,'save_dir'),8192)?settings.save_dir:'';
      if(valueText(own(meta,'version'),96))version=clean(meta.version,96)||null;targets(raw,meta);publish();loadCategory();
    }
    function getDraft(kind){
      if(!active||closed||!connected||denied||pending||!['profile','security','ai'].includes(kind))return null;
      let value;if(kind==='profile')value=clone(profile);else if(kind==='security'){if(!securityCurrent||!security)return null;value=clone(security);}else{if(!aiCurrent||!ai)return null;value={...clone(ai.value),gemini_api_key:'',openai_api_key:'',groq_api_key:''};}
      const draftId=newId('settings-draft'),baseline=kind==='ai'?clone(ai):clone(value);drafts.set(kind,{draftId,baseline,epoch});return freeze({draftId,value,...(kind==='ai'?{keySet:clone(ai.keySet)}:{})});
    }
    function checkedDraft(kind,input){const draft=drafts.get(kind);return draft&&draft.epoch===epoch&&draft.draftId===input.draftId?draft:null;}
    async function reconcile(kind,captured){if(!current(captured))return;try{if(kind==='security')await readSecurity(captured);else if(kind==='ai')await readAI(captured);else if(['autostart','notifications'].includes(kind))await readPreference(kind,captured);}catch(_){if(kind==='security')securityCurrent=false;else if(kind==='ai')aiCurrent=false;}}
    async function dispatch(id,input={}){
      if(!ACTIONS.includes(id)||!plain(input))return reply('denied','Choose an existing settings action.');
      const action=id.slice('ui.settings.'.length),expected=action==='open'?['destination']:action==='accent'?['accent']:action==='theme'?['theme']:['autostart','notifications'].includes(action)?['enabled']:action.endsWith('.save')?['draftId','value']:action==='profile.reset'?['draftId','approved']:action==='trust.add'?['targetId']:action==='trust.remove'?['id','approved']:action==='ai.share'?['enabled','approved']:[];
      if(!fields(input,expected)||!active||closed)return reply('denied','Open the Settings page first.');
      if(pending)return reply('busy','Wait for the current settings operation to complete.');
      // The closed accent action is presentation-only and may remain usable
      // offline. It never grants local API authority or enables other actions.
      if(action==='accent'){
        if(!ACCENTS.includes(input.accent))return reply('denied','Choose an available accent.');
        try{const result=await onAccent(input.accent);if(closed||!active)return reply('stale');if(own(result,'status')!=='ok'||appearance().id!==input.accent)return reply('failed','The appearance change could not be applied.');const selected=appearance();notice=selected.notice||(selected.saved?'Accent saved for this Windows UI.':'Accent applied to this Windows UI.');publish();return reply('ok',notice);}catch(_){return reply('failed','The appearance change could not be applied.');}
      }
      if(!connected||denied)return reply('denied','Open the connected Settings page first.');
      if(action==='open'){if(!DESTINATIONS.includes(input.destination))return reply('denied','Choose an existing page.');const value=await onNavigate(input.destination);return reply(value?.status||'ok',value?.message||'Existing settings controls opened.');}
      if(action==='refresh')return load(category==='security'?'security':category==='ai'?'ai':'preferences',true);
      if(action==='theme'&&!['dark','light'].includes(input.theme)||['autostart','notifications','ai.share'].includes(action)&&typeof input.enabled!=='boolean'||['profile.reset','trust.remove','ai.share'].includes(action)&&input.approved!==true)return reply('denied','Review the exact settings change first.');
      const kind=action.startsWith('profile.')?'profile':action.startsWith('security.')||action.startsWith('trust.')?'security':action.startsWith('ai.')?'ai':action;
      const draft=action.endsWith('.save')||action==='profile.reset'?checkedDraft(kind,input):null;
      if((action.endsWith('.save')||action==='profile.reset')&&!draft)return reply('stale','This settings review expired. Reopen it and review the current values.');
      let body,target;
      if(action==='profile.save'){if(!fields(input.value,['name','emoji'])||!valueText(input.value.name,512,{empty:false})||!valueText(input.value.emoji,128,{empty:false}))return reply('denied','Enter a bounded device name and avatar.');if(!same(profile,draft.baseline))return reply('conflict','The device profile changed. Reopen this review before saving.');body=clone(input.value);}
      if(action==='profile.reset'&&!same(profile,draft.baseline))return reply('conflict','The device profile changed. Reopen this review before resetting.');
      if(action==='security.save'){body=securityValue(input.value);if(!fields(input.value,SECURITY_FIELDS)||!body||body.always_trust!==draft.baseline.always_trust||!same(body.trusted_devices,draft.baseline.trusted_devices))return reply('denied','Only the reviewed media request preferences may change here. Saved devices use their explicit actions.');}
      if(action==='ai.save'){body=aiInput(input.value,draft.baseline.value);if(!body)return reply('denied','Review supported AI fields. Empty stored values and zero temperature cannot be cleared through this existing API.');}
      if(action==='ai.share'&&(!ai||!aiCurrent)||action.startsWith('trust.')&&(!security||!securityCurrent))return reply('denied','Refresh the current saved preferences before reviewing this change.');
      if(action==='trust.add'){target=peers.get(input.targetId);if(!target)return reply('stale','Choose a currently reported Nearby device.');body={device_id:target.deviceId,action:'add'};}
      if(action==='trust.remove'){target=trustRows.get(input.id);if(!target)return reply('stale','Choose a current saved device.');body={device_id:target.deviceId,action:'remove'};}
      const captured=epoch;pending++;publish();let mutationSent=false;
      try{
        if(action==='theme'){mutationSent=true;const value=await onTheme(input.theme);if(!current(captured))return reply('stale');if(!value||!['ok','aborted'].includes(value.status))throw Error('Theme failed');if(value.status==='aborted'){notice=FAILURE;return reply('aborted',notice);}acknowledge('theme',input.theme);notice='Appearance saved through the existing application theme owner.';return reply('ok',notice);}
        if(action==='security.save'){const fresh=await readSecurity(captured);if(!current(captured))return reply('stale');if(!same(fresh,draft.baseline)){notice='Media preferences changed while this review was open. Reopen the review; no changes were sent.';return reply('conflict',notice);}}
        if(action==='ai.save'){const fresh=await readAI(captured);if(!current(captured))return reply('stale');if(!same(fresh,draft.baseline)){notice='Saved AI configuration changed while this review was open. Reopen the review; no changes were sent.';return reply('conflict',notice);}}
        if(action==='ai.check'){await readAI(captured,true);if(!current(captured))return reply('stale');notice='Explicit local Ollama metadata checked. Availability is not inference, GPU execution or permission to share.';return reply('ok',notice);}
        const route=action==='profile.save'?'/api/profile/update':action==='profile.reset'?'/api/profile/reset':action==='security.save'?'/api/streaming/security':action.startsWith('trust.')?'/api/streaming/trust-device':action==='ai.save'?'/api/ai/set-config':action==='ai.share'?'/api/ai/share-toggle':action==='folder.open'?'/api/open-save-dir':'/api/settings/'+action;
        // This legacy native-open endpoint is deliberately GET-only in the
        // existing ingress compatibility policy. It still requires user intent.
        const value=action==='folder.open'?undefined:body||(action==='profile.reset'?{}:{enabled:input.enabled});
        mutationSent=true;const response=await request(route,value,{empty:action==='folder.open'});if(!current(captured))return reply('stale');if(!response.ok)throw Error('Settings save failed');
        if(['autostart','notifications'].includes(action)){if(typeof own(response.data,action)!=='boolean'||response.data[action]!==input.enabled)throw Error('Unexpected preference');acknowledge(action,response.data[action]);}
        else if(action.startsWith('profile.')){if(own(response.data,'success')!==true||!valueText(own(response.data,'device_name'),512,{empty:false})||!valueText(own(response.data,'avatar_emoji'),128,{empty:false}))throw Error('Invalid profile');acknowledge('profile',{name:response.data.device_name,emoji:response.data.avatar_emoji});drafts.delete('profile');}
        else if(action.startsWith('trust.')){const next=securityValue(response.data);if(!next)throw Error('Invalid saved device settings');security=next;securityCurrent=true;drafts.delete('security');}
        else if(action==='security.save'){if(own(response.data,'success')!==true)throw Error('Invalid media save');drafts.delete('security');await readSecurity(captured);}
        else if(action==='ai.save'){if(own(response.data,'success')!==true)throw Error('Invalid AI save');drafts.delete('ai');await readAI(captured);local={state:'not_requested',observedAt:null,runtimeAnswered:null,modelFound:null};}
        else if(action==='ai.share'){if(typeof own(response.data,'share_ai')!=='boolean'||response.data.share_ai!==input.enabled)throw Error('Invalid sharing save');if(ai)ai={...ai,sharing:response.data.share_ai};drafts.delete('ai');}
        if(!current(captured))return reply('stale');notice=action==='autostart'?'Startup preference saved. This configured preference is not proof that Windows will launch the application.':action==='folder.open'?'The received-files folder was opened using the existing Windows handler.':action.startsWith('profile.')?'Device profile saved. The existing explicit save also requests discovery refresh.':action==='security.save'||action==='trust.remove'?'Media preferences saved. Existing incoming media approval was revoked; future requests still require explicit consent.':action==='trust.add'?'Legacy device preference saved. This does not authenticate identity or bypass fresh media approval.':action==='ai.share'?'Nearby AI sharing preference saved. Existing peer permissions remain separate.':'Settings saved through the existing application owner.';
        return reply('ok',notice);
      }catch(_){if(current(captured)){if(action==='ai.check')local={...local,state:local.observedAt?'stale':'failed'};if(mutationSent)await reconcile(kind,captured);if(current(captured))notice=mutationSent?FAILURE:'The saved settings or explicit metadata action could not be confirmed. No automatic retry was attempted.';}return reply(denied?'denied':!current(captured)?'stale':'failed',notice);}
      finally{pending--;if(!closed)publish();}
    }
    function activate(){if(closed||active||pending)return false;active=true;epoch++;loadAttempted.clear();confirmedFields.clear();unsubscribe=subscribeState(observe)||null;accentUnsubscribe=subscribeAccent(()=>{if(active&&!closed)publish();})||null;publish();return true;}
    function deactivate(){if(!active)return;active=false;connected=false;epoch++;securityCurrent=aiCurrent=false;invalidateDrafts();confirmedFields.clear();metadata=[];savedMetadata.clear();peers.clear();peerKeys.clear();unsubscribe?.();unsubscribe=null;accentUnsubscribe?.();accentUnsubscribe=null;abortRequests();publish();}
    function dispose(){if(closed)return;deactivate();closed=true;saveDirectory='';security=ai=null;profile={name:'',emoji:''};peers.clear();trustRows.clear();peerKeys.clear();trustKeys.clear();metadata=[];savedMetadata.clear();abortRequests();signal?.removeEventListener('abort',dispose);}
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,getSnapshot:()=>model,getDraft,getPrivateDetails(){return active&&!closed&&connected&&!denied?freeze({saveDirectory}):null;},
      setCategory(value){if(closed||pending||!CATEGORIES.includes(value))return false;if(category!==value){category=value;invalidateDrafts();}publish();loadCategory();return true;},
      setQuery(value){if(closed||typeof value!=='string')return false;query=clean(value,128);publish();return true;},
      actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending;}})});
  }
  return Object.freeze({create,ACTIONS,CATEGORIES,DESTINATIONS,PROVIDERS,AI_FIELDS,SECURITY_FIELDS,ACCENTS});
});
