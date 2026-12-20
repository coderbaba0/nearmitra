(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./device-presentation.js'));else root.NearMitraUIAudioController=factory(root.NearMitraUIDevicePresentation);})(globalThis,Device=>{
  'use strict';
  // Presentation of existing metadata only. Media tracks, capture permissions,
  // peer routes and live operations stay with their original retained owners.
  const TABS=Object.freeze(['calls','routing','group','history','recordings','settings']);
  const FILTERS=Object.freeze(['all','online','local']);
  const CONTROLS=Object.freeze(['call','video','microphone','phone-mic','pc-audio','output','screen','workflow','settings','history','mute','camera','speaker','end','join','schedule','record','broadcast','group']);
  const FOCUS=Object.freeze({call:'call',video:'video-call',microphone:'local-mic','phone-mic':'phone-mic','pc-audio':'pc-audio',output:'audio-output',screen:'screen',workflow:'audio-workflow',settings:'audio-settings',history:'call-history',mute:'call-mute',camera:'call-camera',speaker:'call-speaker',end:'call-end'});
  const PEER_CONTROLS=new Set(['call','video','phone-mic','pc-audio']);
  const LIMIT=256*1024;
  function own(value,key){const d=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;}
  function plain(value){return value&&typeof value==='object'&&!Array.isArray(value)&&[Object.prototype,null].includes(Object.getPrototypeOf(value));}
  function clean(value,max=128){return typeof value==='string'?value.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';}
  function identity(value){return typeof value==='string'&&value.length>0&&value.length<=256&&clean(value,256)===value?value:'';}
  function address(value){if(typeof value!=='string'||value.length>128)return '';if(/^\d{1,3}(?:\.\d{1,3}){3}$/.test(value))return value.split('.').every(part=>Number(part)<=255&&(part.length===1||part[0]!=='0'))?value:'';if(!/^[a-f0-9:]+$/i.test(value)||!value.includes(':'))return '';try{return new URL('http://['+value+']/').hostname?value:'';}catch(_){return '';}}
  function fields(value){return plain(value)&&Reflect.ownKeys(value).length===2&&typeof own(value,'control')==='string'&&(typeof own(value,'sourceId')==='string'||own(value,'sourceId')===null)&&CONTROLS.includes(own(value,'control'));}
  function frozen(value){if(value&&typeof value==='object'&&!Object.isFrozen(value)){for(const item of Object.values(value))frozen(item);Object.freeze(value);}return value;}
  const result=(status,message='')=>Object.freeze({status,message});
  function create({fetch=globalThis.fetch,subscribeState,onChange=()=>{},onNavigate=()=>{},signal,now=Date.now,media=null,mediaObservedGlobally=false}={}){
    if(typeof subscribeState!=='function'||typeof onChange!=='function'||typeof onNavigate!=='function')throw TypeError('Existing desktop feed and navigation ports required');
    let active=false,closed=false,connected=false,unsubscribe=null,tab='calls',filter='all',query='',selectedId=null,sequence=0,epoch=0,pending=0,notice='';
    let requestedTarget=null;
    let call={known:false,active:null,ringing:null,muted:null,video:null,ptt:null,peerName:''},audio={state:'unknown',available:null,active:null,observedAt:null},devices={state:'unknown',items:[],total:null,error:''},sources=[],model,denied=false;const requests=new Set(),outputIDs=new Map();let outputSequence=0;
    const ids=new Map(),refs=new Map();
    function project(){
      const direct=media?.getSnapshot(),outputState=direct?.settings?.outputsState,directDevices=direct?{state:outputState||'unknown',items:direct.settings.outputs||[],total:direct.settings.outputsTotal??null,error:direct.settings.outputsError||''}:devices;
      const visible=sources.filter(item=>(filter!=='local'||item.kind==='local')&&(filter!=='online'||item.online===true)&&(!query||item.name.toLowerCase().includes(query.toLowerCase()))),selected=sources.find(item=>item.id===selectedId)||null;
      const stats=[{id:'calls',label:'Active Calls',icon:'call',value:call.known?(call.active||call.ringing?1:0):null,detail:'Reported call owner'},{id:'rooms',label:'Group Rooms',icon:'network',value:null,detail:'Group calling is planned'},{id:'devices',label:'Audio Devices',icon:'speaker',value:['active','empty'].includes(directDevices.state)?directDevices.total:null,detail:'Explicit Windows output scan'},{id:'streams',label:'Native Capture',icon:'audio',value:audio.observedAt?(audio.active?'Active':'Idle'):null,detail:'WASAPI owner only'},{id:'recordings',label:'Recordings',icon:'circle',value:null,detail:'Audio library is planned'}];
      model=frozen({active,connected:connected&&!denied,tab,filter,query,selectedId,selected:selected?{...selected,selected:true}:null,call:{...call},audio:{...audio},devices:{...directDevices,items:directDevices.items.map(item=>({...item}))},sources:visible.map(item=>({...item,selected:item.id===selectedId})),stats,notice,pending:pending>0,media:direct||null});return model;
    }
    function publish(){project();if(!closed)onChange(model);return model;}
    function unknown(message){if(!mediaObservedGlobally)media?.observe(null,{connected:false,denied});connected=false;epoch++;call={known:false,active:null,ringing:null,muted:null,video:null,ptt:null,peerName:''};audio={state:'unknown',available:null,active:null,observedAt:null};notice=message;devices={...devices,state:devices.items.length?'stale':'unknown',error:devices.items.length?'Retained output names need an explicit refresh.':''};refs.clear();sources=sources.map(item=>({...item,online:null,detail:'Runtime status unavailable'}));return publish();}
    function observe(raw,meta={}){
      if(closed||!active)return;
      if(denied)return unknown('Local access expired. Reopen the desktop preview.');
      if(own(meta,'denied')===true||own(meta,'connected')===false||['denied','failed','unavailable','stale'].includes(own(meta,'status'))||!plain(raw))return unknown(own(meta,'denied')===true||own(meta,'status')==='denied'?'Local access expired. Reopen the desktop preview.':'Desktop status is unavailable.');
      const local=own(raw,'local_device'),peers=own(raw,'peers');if(!plain(local)||peers!==null&&(!Array.isArray(peers)||peers.length>256))return unknown('Desktop status could not be validated.');
      const current=new Map(),claims=new Set(),next=[];
      function add(kind,peer){
        if(!plain(peer))return;const peerID=kind==='local'?identity(own(peer,'id'))||'local':identity(own(peer,'id'))||(kind==='lan'?'lan:'+address(own(peer,'ip')):''),ip=kind==='local'?'':address(own(peer,'ip'));if(!peerID||kind==='peer'&&!ip)return;
        const key=JSON.stringify([kind,peerID,ip,identity(own(peer,'internet_device_id'))]);if(claims.has(key))return;claims.add(key);let id=ids.get(key);if(!id){id='audio-source-'+(++sequence);ids.set(key,id);}
        const name=clean(own(peer,'name'))||(kind==='local'?'This PC':'Nearby device'),online=kind==='local'?true:own(peer,'is_online')===true,platform=clean(own(peer,'platform'),32),avatar=Device.avatar(own(peer,'avatar_emoji'))||'';
        current.set(id,{key,kind,peerID,ip,online,name});next.push({id,name,avatar,icon:Device.deviceIcon(platform,own(peer,'device_type')),kind:kind==='local'?'local':'peer',online,selected:id===selectedId,detail:kind==='local'?'Local audio controls':kind==='lan'?'LAN observation; explicit direct call':online?'Nearby call and audio controls':'Device reported offline'});
      }
      add('local',local);for(let i=0;i<(peers?.length||0);i++){const descriptor=Object.getOwnPropertyDescriptor(peers,String(i));if(!descriptor||!Object.hasOwn(descriptor,'value'))return unknown('Desktop devices could not be validated.');add('peer',descriptor.value);}if(media){const lan=own(raw,'lan_devices');if(lan!==null&&lan!==undefined&&(!Array.isArray(lan)||lan.length>256))return unknown('LAN observations could not be validated.');for(let index=0;index<(lan?.length||0);index++){const descriptor=Object.getOwnPropertyDescriptor(lan,String(index));if(!descriptor||!Object.hasOwn(descriptor,'value'))return unknown('LAN observations could not be validated.');const row=descriptor.value;if(![...current.values()].some(ref=>ref.ip===address(own(row,'ip'))))add('lan',row);}}
      for(const key of ids.keys())if(!claims.has(key))ids.delete(key);refs.clear();for(const [id,ref]of current)refs.set(id,ref);sources=next.sort((a,b)=>Number(a.id.slice(13))-Number(b.id.slice(13)));
      // A vanished selection stays stale. Never adopt a new address occupant.
      if(requestedTarget){const match=[...refs].find(([,ref])=>ref.kind==='peer'&&ref.peerID===requestedTarget.id&&ref.ip===requestedTarget.ip&&ref.online);if(match){selectedId=match[0];requestedTarget=null;}}else if(selectedId===null)selectedId=next.find(item=>item.kind==='local')?.id||null;
      if(sources.length>24){const selected=sources.find(item=>item.id===selectedId);sources=sources.slice(0,24);if(selected&&!sources.includes(selected))sources[23]=selected;}
      const voice=own(raw,'voice'),known=plain(voice)&&['active','ringing','muted','is_video','ptt'].every(key=>typeof own(voice,key)==='boolean');call={known,active:known?own(voice,'active'):null,ringing:known?own(voice,'ringing'):null,muted:known?own(voice,'muted'):null,video:known?own(voice,'is_video'):null,ptt:known?own(voice,'ptt'):null,peerName:known?clean(own(voice,'peer_name')):''};
      audio=projectAudio(own(meta,'audioObservation'));connected=true;notice='';if(!mediaObservedGlobally)media?.observe(raw,meta);return publish();
    }
    function activate(){if(closed||active)return false;active=true;epoch++;media?.activate();if(mediaObservedGlobally)connected=media?.getSnapshot().connected===true&&!denied;try{unsubscribe=subscribeState(observe);}catch(error){active=false;throw error;}publish();return true;}
    function deactivate(){if(!active)return;if(media?.deactivate()===false)return false;active=false;epoch++;unsubscribe?.();unsubscribe=null;unknown('Refresh desktop status to use audio controls.');}
    function selectSource(id){if(closed||!active||pending||media?.busy||!refs.has(id))return false;selectedId=id;requestedTarget=null;notice='';publish();return true;}
    function selectTarget(target){if(closed||pending||media?.busy)return false;if(target===null){requestedTarget=null;selectedId=sources.find(item=>item.kind==='local')?.id||null;publish();return true;}if(!plain(target)||own(target,'kind')!=='nearby'||!identity(own(target,'id'))||!address(own(target,'ip'))){requestedTarget={id:'',ip:''};selectedId=null;notice='Choose an available Nearby device or This PC.';publish();return false;}requestedTarget={id:own(target,'id'),ip:own(target,'ip')};selectedId=null;const match=[...refs].find(([,ref])=>ref.kind==='peer'&&ref.peerID===requestedTarget.id&&ref.ip===requestedTarget.ip&&ref.online);if(match){selectedId=match[0];requestedTarget=null;}publish();return !!match;}
    function projectAudio(value){
      const empty={state:'unknown',available:null,active:null,observedAt:null},clock=Number(now()),at=Date.parse(own(value,'observed_at'));
      if(!plain(value)||own(value,'version')!==1||typeof own(value,'available')!=='boolean'||typeof own(value,'active')!=='boolean'||!Number.isFinite(at)||at<=0||at>clock||clock-at>30000)return empty;
      if(own(value,'available')!==true)return {...empty,available:false};
      if(own(value,'active')!==true)return {state:'idle',available:true,active:false,observedAt:own(value,'observed_at')};
      const session=own(value,'session'),began=Date.parse(own(session,'started_at')),activity=own(session,'activity');if(!plain(session)||!identity(own(session,'endpoint_id'))||!Number.isFinite(began)||began<=0||began>at||!['unknown','quiet','active'].includes(activity))return empty;
      return {state:activity,available:true,active:true,observedAt:own(value,'observed_at')};
    }
    async function readMetadata(response){
      const reader=response.body?.getReader?.();if(!reader){const text=await response.text();if(new TextEncoder().encode(text).length>LIMIT)throw Error('metadata limit');return JSON.parse(text);}
      let bytes=0,complete=false;const chunks=[];try{for(;;){const item=await reader.read();if(item.done){complete=true;break;}bytes+=item.value.byteLength;if(bytes>LIMIT)throw Error('metadata limit');chunks.push(item.value);}const data=new Uint8Array(bytes);let offset=0;for(const chunk of chunks){data.set(chunk,offset);offset+=chunk.byteLength;}return JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(data));}finally{if(!complete)try{await reader.cancel();}catch(_){}reader.releaseLock();}
    }
    async function refreshDevices(input){
      if(!plain(input)||Reflect.ownKeys(input).length||typeof fetch!=='function')return result('denied','Choose the existing Windows audio refresh.');if(pending)return result('busy','An audio operation is still pending.');
      const generation=epoch,request=new AbortController(),abort=()=>request.abort();requests.add(request);signal?.addEventListener('abort',abort,{once:true});if(signal?.aborted)request.abort();pending++;devices={...devices,state:'loading',error:''};publish();
      try{const response=await fetch('/api/audio/devices',{method:'GET',signal:request.signal,cache:'no-store',credentials:'omit',redirect:'error'});if(!response.ok){await response.body?.cancel?.();if([401,403].includes(response.status)){denied=true;unknown('Local access expired. Reopen the desktop preview.');return result('denied','Local access expired.');}throw Error('metadata unavailable');}
        const value=await readMetadata(response);if(closed||!active||!connected||denied||generation!==epoch||request.signal.aborted)return result('stale','The audio view changed; the result was not applied.');
        const list=own(value,'devices');if(!Array.isArray(list)||list.length>256)throw Error('invalid output metadata');const seen=new Set(),items=[];for(let i=0;i<list.length;i++){const descriptor=Object.getOwnPropertyDescriptor(list,String(i)),item=descriptor&&Object.hasOwn(descriptor,'value')?descriptor.value:null,id=identity(own(item,'id')),name=clean(own(item,'name'),256);if(!plain(item)||!id||!name||seen.has(id)||typeof own(item,'is_default')!=='boolean')throw Error('invalid output metadata');seen.add(id);let opaque=outputIDs.get(id);if(!opaque){opaque='audio-output-'+(++outputSequence);outputIDs.set(id,opaque);}items.push({id:opaque,name,isDefault:own(item,'is_default')});}for(const id of outputIDs.keys())if(!seen.has(id))outputIDs.delete(id);items.sort((a,b)=>Number(a.id.slice(13))-Number(b.id.slice(13)));devices={state:items.length?'active':'empty',items:items.slice(0,24),total:items.length,error:''};return result('ok');
      }catch(error){if(error?.name==='LocalAccessError'){denied=true;unknown('Local access expired. Reopen the desktop preview.');return result('denied','Local access expired.');}if(closed||!active||generation!==epoch||request.signal.aborted)return result('aborted');devices={...devices,state:'failed',error:'Windows audio outputs could not be refreshed. Retained names may be stale.'};return result('failed',devices.error);}
      finally{requests.delete(request);signal?.removeEventListener('abort',abort);pending--;if(!closed)publish();}
    }
    async function dispatch(id,input){
      if(!['ui.audio.controls','ui.audio.devices.refresh','ui.audio.command'].includes(id)||closed||!active||signal?.aborted||!connected||denied)return result('denied','Connect to the desktop runtime.');
      if(media){
        if(id==='ui.audio.devices.refresh'){if(!plain(input)||Reflect.ownKeys(input).length)return result('denied','Choose the existing audio refresh.');return media.command('devices-refresh');}
        if(!plain(input)||!['control','sourceId','value'].every(key=>!Object.hasOwn(input,key)||Object.hasOwn(Object.getOwnPropertyDescriptor(input,key)||{},'value'))||Reflect.ownKeys(input).some(key=>!['control','sourceId','value'].includes(key))||typeof input.control!=='string'||!(input.sourceId===null||typeof input.sourceId==='string'))return result('denied','Choose an existing audio control.');
        const peerActions=['call','video','listen','broadcast','pc-audio','phone-mic'],targeted=peerActions.includes(input.control),ref=input.sourceId===null?null:refs.get(input.sourceId);
        if(targeted&&(!ref||ref.kind==='local'||input.sourceId!==selectedId))return result('stale','Select the exact current Nearby or LAN target.');
        if(!targeted&&input.sourceId!==null)return result('denied','Current audio controls do not accept a selected peer.');
        const reply=await media.command(input.control,{peer:targeted?{id:ref.peerID,ip:ref.ip,name:ref.name}:null,...(targeted?{isCurrent:()=>!closed&&active&&connected&&refs.get(input.sourceId)?.key===ref.key}:{}),...(Object.hasOwn(input,'value')?{value:input.value}:{})});publish();return reply;
      }
      if(id==='ui.audio.command')return result('denied','The direct audio controller is not available.');
      if(id==='ui.audio.devices.refresh')return refreshDevices(input);
      if(!fields(input))return result('denied','Choose an existing audio control.');if(pending)return result('busy','An audio operation is still pending.');
      if(!Object.hasOwn(FOCUS,input.control))return result('planned','Group, scheduling, recording and broadcast services are planned.');const ref=input.sourceId===null?null:refs.get(input.sourceId);if(PEER_CONTROLS.has(input.control)&&(!ref||input.sourceId!==selectedId||ref.online!==true)||!PEER_CONTROLS.has(input.control)&&input.sourceId!==null&&(!ref||input.sourceId!==selectedId))return result('stale','Select an available current device again.');if(['mute','camera','speaker','end'].includes(input.control)&&!(call.known&&(call.active||call.ringing)))return result('denied','Start or join a call in the existing controls.');
      const generation=epoch,captured=ref,selection=PEER_CONTROLS.has(input.control)&&ref.kind==='peer'?frozen({id:ref.peerID,ip:ref.ip,name:ref.name,kind:'nearby'}):null,intent=frozen({page:'audio',focus:FOCUS[input.control],selection});pending++;publish();
      try{if(closed||signal?.aborted||!active||epoch!==generation||captured&&refs.get(input.sourceId)!==captured)return result('stale','The selected device changed.');await onNavigate(intent);return result('ok');}catch(_){notice='The existing audio controls could not be opened.';return result('failed',notice);}finally{pending--;if(!closed)publish();}
    }
    function set(field,value,allowed){if(closed||!allowed.includes(value))return false;if(field==='tab')tab=value;else filter=value;publish();return true;}
    function dispose(){if(closed)return;media?.dispose();if(active){active=false;epoch++;unsubscribe?.();unsubscribe=null;}closed=true;for(const request of requests)request.abort();refs.clear();ids.clear();outputIDs.clear();signal?.removeEventListener('abort',dispose);}
    const actions=Object.freeze({known:id=>['ui.audio.controls','ui.audio.devices.refresh',...(media?['ui.audio.command']:[])].includes(id),dispatch,get pending(){return pending;}});
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,getSnapshot:()=>model,selectSource,selectTarget,setTab:value=>set('tab',value,TABS),setFilter:value=>set('filter',value,FILTERS),setQuery:value=>{if(!closed){query=clean(value,128);publish();}},actions,refreshMedia:()=>publish(),get busy(){return !!media?.busy;},dispose});
  }
  return Object.freeze({create,TABS,FILTERS});
});
