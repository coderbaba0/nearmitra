(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./device-presentation.js'));else root.NearMitraUICameraController=factory(root.NearMitraUIDevicePresentation);})(globalThis,Device=>{
  'use strict';
  // Presentation of existing metadata only. Media tracks, capture permissions,
  // peer routes and live operations stay with their original retained owners.
  const TABS=Object.freeze(['live','screen','multi','recordings','snapshots','settings']);
  const GRIDS=Object.freeze(['2x2','3x3','1+3','1+4']);
  const FILTERS=Object.freeze(['all','online','local']);
  const SHARING=Object.freeze(['this-pc','device','window']);
  const CONTROLS=Object.freeze(['camera','screen','snapshot','record','recordings','settings','broadcast','link']);
  function own(value,key){const d=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;}
  function plain(value){return value&&typeof value==='object'&&!Array.isArray(value)&&[Object.prototype,null].includes(Object.getPrototypeOf(value));}
  function clean(value,max=128){return typeof value==='string'?value.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';}
  function identity(value){return typeof value==='string'&&value.length>0&&value.length<=256&&clean(value,256)===value?value:'';}
  function address(value){if(typeof value!=='string'||value.length>128)return '';if(/^\d{1,3}(?:\.\d{1,3}){3}$/.test(value))return value.split('.').every(part=>Number(part)<=255&&(part.length===1||part[0]!=='0'))?value:'';if(!/^[a-f0-9:]+$/i.test(value)||!value.includes(':'))return '';try{return new URL('http://['+value+']/').hostname?value:'';}catch(_){return '';}}
  function fields(value){return plain(value)&&Reflect.ownKeys(value).length===2&&['control','sourceId'].every(key=>typeof own(value,key)==='string')&&CONTROLS.includes(own(value,'control'));}
  function frozen(value){if(value&&typeof value==='object'&&!Object.isFrozen(value)){for(const item of Object.values(value))frozen(item);Object.freeze(value);}return value;}
  const result=(status,message='')=>Object.freeze({status,message});
  function create({subscribeState,onChange=()=>{},onNavigate=()=>{},media=null,mediaObservedGlobally=false,signal}={}){
    if(typeof subscribeState!=='function'||typeof onChange!=='function'||typeof onNavigate!=='function')throw TypeError('Existing desktop feed and navigation ports required');
    let active=false,closed=false,connected=false,unsubscribe=null,tab='live',filter='all',query='',grid='2x2',sharingSource='this-pc',selectedId=null,sequence=0,epoch=0,pending=0,notice='';
    let requestedTarget=null;
    let owner={known:false,active:null,recording:null,torch:null},callActive=null,sources=[],model;
    const ids=new Map(),refs=new Map();
    function project(){
      const direct=media?.getSnapshot();
      const visible=sources.filter(item=>(filter!=='local'||item.kind==='local')&&(filter!=='online'||item.online===true)&&(!query||item.name.toLowerCase().includes(query.toLowerCase()))),selected=sources.find(item=>item.id===selectedId)||null;
      const stats=[{id:'cameras',label:'Available Cameras',icon:'camera',value:null,detail:'Choose in camera controls',state:'unknown'},{id:'screens',label:'Available Screens',icon:'desktop',value:null,detail:'Choose in the display picker',state:'unknown'},{id:'owner',label:'Camera Owner',icon:'play',value:owner.known?(owner.active?'Active':'Idle'):null,detail:'Reported desktop owner',state:owner.known?'active':'unknown'},{id:'recording',label:'Recording',icon:'circle',value:owner.known?(owner.recording?'Reported on':'Reported off'):null,detail:'Owner flag; browser state separate',state:owner.known?'active':'unknown'},{id:'storage',label:'Storage',icon:'drive',value:null,detail:'Review saved recordings',state:'unknown'}];
      const sessions=[];if(connected&&owner.active===true)sessions.push({id:'camera-owner',title:'Camera / CCTV owner',detail:'Open existing camera controls for actual media state.',status:'Reported active'});if(connected&&callActive===true)sessions.push({id:'call-owner',title:'Call owner',detail:'Screen sharing is controlled inside the connected call.',status:'Reported active'});
      if(direct){stats[0]={...stats[0],value:['active','empty'].includes(direct.cameras?.state)?direct.cameras.items.length:null,detail:'Explicit browser camera metadata'};stats[2]={...stats[2],value:direct.active?'Active':'Idle',detail:'Current browser camera owner'};stats[3]={...stats[3],value:direct.artifacts?.recording?'Recording':direct.artifacts?.pending?'Saving':'Off',detail:'Actual recorder state'};sessions.length=0;if(direct.active)sessions.push({id:'camera-owned',title:direct.role==='remote'?'Remote camera':'Local camera',detail:direct.peerName||'Current camera',status:direct.state});if(direct.call?.active)sessions.push({id:'call-owned',title:'Video / screen call',detail:direct.call.peerName,status:direct.call.connected?'Connected':direct.call.state});}
      model=frozen({...(direct?{media:direct}:{}),active,connected,tab,filter,query,grid,sharingSource,selectedId,selected:selected?{...selected,selected:true}:null,owner:{...owner},sources:visible.map(item=>({...item,selected:item.id===selectedId})),stats,sessions,notice,pending:pending>0});
      return model;
    }
    function publish(){project();if(!closed)onChange(model);return model;}
    function unknown(message){if(!mediaObservedGlobally)media?.observe(null,{connected:false});connected=false;owner={known:false,active:null,recording:null,torch:null};callActive=null;notice=message;refs.clear();sources=sources.map(item=>({...item,online:null,detail:'Runtime status unavailable'}));return publish();}
    function observe(raw,meta={}){
      if(closed||!active)return;
      if(own(meta,'denied')===true||own(meta,'connected')===false||['denied','failed','unavailable','stale'].includes(own(meta,'status'))||!plain(raw))return unknown(own(meta,'denied')===true||own(meta,'status')==='denied'?'Local access expired. Reopen the desktop preview.':'Desktop status is unavailable.');
      if(!mediaObservedGlobally)media?.observe(raw,meta);
      const local=own(raw,'local_device'),peers=own(raw,'peers');if(!plain(local)||peers!==null&&(!Array.isArray(peers)||peers.length>256))return unknown('Desktop status could not be validated.');
      const current=new Map(),claims=new Set(),next=[];
      function add(kind,peer){
        if(!plain(peer))return;const peerID=kind==='local'?identity(own(peer,'id'))||'local':identity(own(peer,'id')),ip=kind==='local'?'':address(own(peer,'ip'));if(!peerID||kind==='peer'&&!ip)return;
        const key=JSON.stringify([kind,peerID,ip,identity(own(peer,'internet_device_id'))]);if(claims.has(key))return;claims.add(key);let id=ids.get(key);if(!id){id='camera-source-'+(++sequence);ids.set(key,id);}
        const name=clean(own(peer,'name'))||(kind==='local'?'This PC':'Nearby device'),online=kind==='local'?true:own(peer,'is_online')===true,platform=clean(own(peer,'platform'),32),avatar=Device.avatar(own(peer,'avatar_emoji'))||'';
        current.set(id,{key,kind,peerID,ip,identityID:identity(own(peer,'internet_device_id')),online,name});next.push({id,name,avatar,icon:Device.deviceIcon(platform,own(peer,'device_type')),kind,online,selected:id===selectedId,detail:kind==='local'?'Local camera controls':online?'Nearby camera controls':'Device reported offline'});
      }
      add('local',local);for(let i=0;i<(peers?.length||0);i++){const descriptor=Object.getOwnPropertyDescriptor(peers,String(i));if(!descriptor||!Object.hasOwn(descriptor,'value'))return unknown('Desktop devices could not be validated.');add('peer',descriptor.value);}
      for(const key of ids.keys())if(!claims.has(key))ids.delete(key);refs.clear();for(const [id,ref]of current)refs.set(id,ref);sources=next.sort((a,b)=>Number(a.id.slice(14))-Number(b.id.slice(14)));
      // A vanished selection stays stale. Never adopt a new address occupant.
      if(requestedTarget){const match=[...refs].find(([,ref])=>ref.kind==='peer'&&ref.peerID===requestedTarget.id&&ref.ip===requestedTarget.ip&&ref.online);if(match){selectedId=match[0];requestedTarget=null;}}else if(selectedId===null)selectedId=next.find(item=>item.kind==='local')?.id||null;
      if(sources.length>24){const selected=sources.find(item=>item.id===selectedId);sources=sources.slice(0,24);if(selected&&!sources.includes(selected))sources[23]=selected;}
      const cctv=own(raw,'cctv'),known=plain(cctv)&&['active','is_recording','torch_on'].every(key=>typeof own(cctv,key)==='boolean');owner={known,active:known?own(cctv,'active'):null,recording:known?own(cctv,'is_recording'):null,torch:known?own(cctv,'torch_on'):null};callActive=plain(own(raw,'voice'))&&typeof own(own(raw,'voice'),'active')==='boolean'?own(own(raw,'voice'),'active'):null;connected=true;notice='';return publish();
    }
    function activate(){if(closed||active)return false;active=true;epoch++;media?.activate();if(mediaObservedGlobally)connected=media?.getSnapshot().connected===true;try{unsubscribe=subscribeState(observe);}catch(error){active=false;throw error;}publish();return true;}
    function deactivate(){if(!active)return;if(media?.deactivate()===false)return false;active=false;epoch++;unsubscribe?.();unsubscribe=null;unknown('Refresh desktop status to use camera controls.');}
    function selectSource(id){if(closed||!active||pending||media?.busy||!refs.has(id))return false;selectedId=id;requestedTarget=null;notice='';publish();return true;}
    function selectTarget(target){if(closed||pending)return false;if(target===null){requestedTarget=null;selectedId=sources.find(item=>item.kind==='local')?.id||null;publish();return true;}if(!plain(target)||own(target,'kind')!=='nearby'||!identity(own(target,'id'))||!address(own(target,'ip'))){requestedTarget={id:'',ip:''};selectedId=null;notice='Choose an available Nearby device or This PC.';publish();return false;}requestedTarget={id:own(target,'id'),ip:own(target,'ip')};selectedId=null;const match=[...refs].find(([,ref])=>ref.kind==='peer'&&ref.peerID===requestedTarget.id&&ref.ip===requestedTarget.ip&&ref.online);if(match){selectedId=match[0];requestedTarget=null;}publish();return !!match;}
    async function dispatch(id,input){
      if(id==='ui.camera.command'){
        if(!media||closed||!active||signal?.aborted||!connected)return result('denied','Connect to the desktop runtime.');
        if(!plain(input)||Reflect.ownKeys(input).some(key=>!['control','sourceId','value'].includes(key))||typeof own(input,'control')!=='string'||!(own(input,'sourceId')===null||typeof own(input,'sourceId')==='string'))return result('denied','Choose an existing camera control.');
        if(Object.hasOwn(input,'value')&&!Object.hasOwn(Object.getOwnPropertyDescriptor(input,'value')||{},'value'))return result('denied');
        const control=input.control;if(control==='screen'&&sharingSource==='device')return result('planned','The other device must start sharing from its own call controls.');const targeted=['start','call-video'].includes(control),ref=targeted?refs.get(input.sourceId):null;
        if(targeted&&(!ref||input.sourceId!==selectedId||ref.online!==true||control==='call-video'&&ref.kind==='local'))return result('stale','Select the exact current camera device.');
        if(!targeted&&input.sourceId!==null)return result('denied','Current camera controls do not accept another selected target.');
        if(pending&&!['stop','call-end','record'].includes(control))return result('busy','Wait for the current camera action or Stop it.');
        const captured=ref,guard=()=>!closed&&active&&connected&&(!captured||refs.get(input.sourceId)?.key===captured.key),peer=targeted?{id:ref.peerID,ip:ref.ip,name:ref.name,kind:ref.kind,identityID:ref.identityID}:null;pending++;publish();
        try{return await media.command(control,{peer,isCurrent:guard,...(Object.hasOwn(input,'value')?{value:input.value}:{})});}finally{pending--;if(!closed)publish();}
      }
      if(media)return result('denied','Choose a direct camera control.');
      if(id!=='ui.camera.controls'||closed||!active||signal?.aborted||!connected)return result('denied','Connect to the desktop runtime.');
      if(!fields(input))return result('denied','Choose an existing camera control.');if(pending)return result('busy','A navigation action is still pending.');
      const ref=refs.get(input.sourceId);if(!ref||input.sourceId!==selectedId||ref.online!==true)return result('stale','Select an available current device again.');
      if(['broadcast','link'].includes(input.control))return result('planned','Generic camera broadcast and view links are not implemented.');
      const generation=epoch,captured=ref,selection=ref.kind==='peer'?frozen({id:ref.peerID,ip:ref.ip,name:ref.name,kind:'nearby'}):null;
      const focus={camera:'camera',screen:'screen',snapshot:'snapshot',record:'record',recordings:'recordings',settings:'camera-settings'}[input.control];
      const intent=frozen({page:input.control==='screen'?'audio':'camera',focus,selection});pending++;publish();
      try{if(closed||signal?.aborted||!active||epoch!==generation||refs.get(input.sourceId)!==captured)return result('stale','The selected device changed.');await onNavigate(intent);return result('ok');}
      catch(_){notice='The existing controls could not be opened. Review the selected device.';return result('failed',notice);}
      finally{pending--;if(!closed)publish();}
    }
    function set(field,value,allowed){if(closed||!allowed.includes(value))return false;if(field==='tab')tab=value;else if(field==='filter')filter=value;else if(field==='grid')grid=value;else sharingSource=value;publish();return true;}
    function dispose(){if(closed)return;media?.dispose();if(active){active=false;unsubscribe?.();unsubscribe=null;}closed=true;refs.clear();ids.clear();signal?.removeEventListener('abort',dispose);}
    const actions=Object.freeze({known:id=>media?id==='ui.camera.command':id==='ui.camera.controls',dispatch,get pending(){return pending;}});
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,getSnapshot:()=>model,selectSource,selectTarget,setTab:value=>set('tab',value,TABS),setFilter:value=>set('filter',value,FILTERS),setGrid:value=>set('grid',value,GRIDS),setSharingSource:value=>set('sharingSource',value,SHARING),refreshMedia:publish,get busy(){return !!media?.busy;},setQuery:value=>{if(!closed){query=clean(value,128);publish();}},actions,dispose});
  }
  return Object.freeze({create,TABS,GRIDS,FILTERS,SHARING});
});
