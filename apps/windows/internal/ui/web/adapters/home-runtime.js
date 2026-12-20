(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUIHomeRuntime=api;})(globalThis,()=>{
  'use strict';
  // These existing GET handlers return saved projections. Never substitute
  // /api/state, discovery/find, diagnostics, select, check, test or read actions.
  // The caller supplies the existing local-session wrapped window.fetch.
  const endpoints=Object.freeze({workspace:'/api/resources/workspace',extensions:'/api/extensions'});
  const maxBodyBytes=262144;
  function freeze(value){if(value&&typeof value==='object'){for(const item of Object.values(value))freeze(item);Object.freeze(value);}return value;}
  function record(value){
    if(!value||typeof value!=='object'||Array.isArray(value)||![Object.prototype,null].includes(Object.getPrototypeOf(value)))return null;
    const result=Object.create(null);
    for(const [key,entry]of Object.entries(Object.getOwnPropertyDescriptors(value))){if(!('value'in entry)||['__proto__','constructor','prototype'].includes(key))return null;result[key]=entry.value;}
    return result;
  }
  function array(value,limit){
    if(!Array.isArray(value)||value.length>limit)return null;
    for(let i=0;i<value.length;i++){const entry=Object.getOwnPropertyDescriptor(value,String(i));if(!entry||!('value'in entry))return null;}
    return value;
  }
  function text(value,limit=128){return typeof value==='string'?value.slice(0,limit).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';}
  function timestamp(value,now){if(typeof value!=='string'||!/^\d{4}-\d\d-\d\dT/.test(value))return null;const time=Date.parse(value);return Number.isFinite(time)&&time>0&&time<=now?value:null;}
  function unavailable(reason){return {state:'unavailable',items:[],source:null,observedAt:null,lastError:null,reason};}
  function count(label,value=null,state='unavailable',scope='No authoritative total is exposed by the saved Home endpoints.'){
    return {label,value,state,detail:value===null?'Unavailable':scope,scope,complete:false};
  }
  function section(items,source,observedAt){return {state:items.length?'active':'empty',items,source,observedAt,lastError:null};}
  function emptyModel(){
    return {schemaVersion:1,version:null,source:'runtime',state:'unavailable',revision:0,observedAt:null,lastError:null,
      summaries:{devices:count('Cached peers'),resources:count('Saved entries'),sessions:count('Sessions'),extensions:count('Bundled extensions')},
      devices:{...unavailable('Cached peer observations are unavailable.'),groups:[]},resources:unavailable('Saved resource observations are unavailable.'),
      extensions:unavailable('The bundled extension catalog is unavailable.'),savedWorkspace:unavailable('Saved observations are unavailable.'),
      quickActions:{...unavailable('Use the existing application for these actions.'),allowedActions:[]},
      capabilities:{...unavailable('Capability details are unavailable in this Home view.'),implemented:[],planned:[]},
      sessions:unavailable('Session details are unavailable in this Home view.'),
      recentActivity:unavailable('Recent activity is unavailable in this Home view.'),
      service:{state:'unavailable',value:null,label:'Service status unavailable'},
      footer:{items:[{text:'Service status unavailable',state:'unavailable'},{text:'CPU unavailable',state:'unavailable'},{text:'RAM unavailable',state:'unavailable'},{text:'Storage unavailable',state:'unavailable'},{text:'Network rates unavailable',state:'unavailable'}]},
      metrics:Object.fromEntries(['cpu','ram','storage','upload','download'].map(key=>[key,{state:'unavailable',value:null,unit:null}]))};
  }
  function extensionReading(capability,now,index,revision){
    const cap=record(capability);if(!cap||!text(cap.name)||!text(cap.operation_id)||!text(cap.extension_id)||!text(cap.unit,32)||typeof cap.simulated!=='boolean'||!['number','job_status'].includes(cap.value_type))return null;
    const observation=record(cap.last_observation),kind=observation?text(observation.source_kind,64):'';
    const source=kind==='derived_cached_report'?'Derived cached report':kind==='configured_http_report'?'Configured HTTP report; measurement time unverified':cap.value_type==='job_status'?'Software status report':'Saved adapter observation';
    const observedAt=observation?timestamp(observation.observed_at,now):null;
    const compatible=!!observation&&observation.extension_id===cap.extension_id&&observation.operation_id===cap.operation_id&&observation.value_type===cap.value_type&&observation.unit===cap.unit&&observation.simulated===cap.simulated;
    let value=null;
    if(compatible&&cap.value_type==='number'&&typeof observation.value==='number'&&Number.isFinite(observation.value))value=observation.value;
    if(compatible&&cap.value_type==='job_status'){const job=record(observation.job);if(job&&text(job.status,64))value=text(job.status,64);}
    const stale=cap.stale===true||!!observation&&(!observedAt||kind==='derived_cached_report'&&now-Date.parse(observedAt)>=60000);
    const state=stale?'stale':value!==null&&['available','available_at_observation'].includes(cap.readiness)?'active':cap.readiness==='unavailable'?'unavailable':'unknown';
    return {id:'saved-'+revision+'-'+index,view:'workspace',icon:cap.value_type==='job_status'?'tasks':'resources',title:text(cap.name),
      detail:cap.simulated===true?'SIMULATED saved report; no new provider read.':'Saved report; no new provider read.',
      state,status:stale?'Stale saved observation':value===null?'No accepted saved value':'Saved observation',value,unit:value===null?null:text(cap.unit,32),
      source,observedAt,lastError:null,simulated:cap.simulated===true};
  }
  function savedReading(title,resource,valueKey,timeKey,unit,now,id,icon){
    const data=record(resource),reading=data&&record(data.last_success);
    const operation=valueKey==='percent'?'phone.battery.snapshot':'gateway.scale.read_weight';
    if(!data||data.operation_id!==operation||!reading)return null;
    const value=reading[valueKey],observedAt=timestamp(reading[timeKey],now);
    if(typeof value!=='number'||!Number.isFinite(value)||value<0||valueKey==='percent'&&(!Number.isInteger(value)||value>100))return null;
    const stale=data.stale===true||!observedAt||now-Date.parse(observedAt)>=60000;
    const attempt=record(data.latest_attempt),failed=attempt&&typeof attempt.status==='string'&&!['success','not_requested'].includes(attempt.status);
    return {id,view:'workspace',icon,title,detail:timeKey==='received_at'?'Windows receipt time; measurement time and stability are unknown.':'Saved owner-reported battery observation; identity is unverified.',
      state:stale||failed?'stale':'active',status:stale||failed?'Stale saved observation':'Saved observation',value,unit,source:'Saved Resource Workspace',observedAt,
      lastError:failed?'The latest resource attempt did not establish a new accepted reading.':null,simulated:false};
  }
  // Pure public projection. Unknown server fields (URLs, IPs, identities, grants,
  // paths, credentials, arbitrary errors and operational references) are dropped.
  // Row IDs are revision-local display handles and must never be action targets.
  function project(input={},options={}){
    const source=record(input)||{},now=Number.isFinite(options.now)?options.now:Date.now();
    const model=emptyModel(),revision=Number.isSafeInteger(options.revision)&&options.revision>=0?options.revision:0;model.revision=revision;
    const envelope=record(source.workspace),workspace=envelope&&record(envelope.workspace),peers=envelope&&array(envelope.peers,100);
    const peerRows=peers&&peers.map(record),validPeers=peerRows&&peerRows.every(peer=>peer&&typeof peer.name==='string'&&typeof peer.reachable==='boolean');
    let validWorkspace=false,validExtensions=false;
    if(workspace&&workspace.version===1&&workspace.available===true&&validPeers){
      validWorkspace=true;model.observedAt=timestamp(workspace.observed_at,now);
      const items=[];
      for(let i=0;i<peerRows.length;i++){
        const peer=peerRows[i];
        items.push({id:'peer-'+revision+'-'+i,group:'cached-nearby',name:text(peer.name)||'Unnamed cached peer',platform:'Application-reported peer',
          detail:'Cached reachability; app-reported identity is not cryptographically authenticated.',icon:'devices',trailing:[],
          online:typeof peer.reachable==='boolean'?peer.reachable:null,trust:{state:'unknown',label:'Identity unverified'},resources:[]});
      }
      model.devices={...section(items,endpoints.workspace,model.observedAt),groups:[{id:'cached-nearby',label:'Cached Nearby peers',icon:'groups'}]};
      model.summaries.devices=count('Cached peers',items.length,items.length?'active':'empty','Valid entries in the cached discovery list, capped at 100; not trusted-device or global-online totals.');
      const caps=workspace.extension_capabilities===undefined?[]:array(workspace.extension_capabilities,256);
      const readings=[];
      let validCapabilities=!!caps;
      if(caps){for(let i=0;i<caps.length;i++){const item=extensionReading(caps[i],now,i,revision);if(item)readings.push(item);else validCapabilities=false;}}
      const battery=savedReading('Phone battery',workspace.battery,'percent','observed_at','%',now,'battery-'+revision,'devices');
      const scale=savedReading('Gateway weight',workspace.scale,'weight_kg','received_at','kg',now,'scale-'+revision,'resources');
      if(battery)readings.push(battery);if(scale)readings.push(scale);
      if(validCapabilities){
        model.resources=section(readings,endpoints.workspace,model.observedAt);model.savedWorkspace=section(readings,endpoints.workspace,model.observedAt);
        model.summaries.resources=count('Saved entries',readings.length,readings.length?'active':'empty','Saved extension entries plus retained battery/scale readings; not a complete resource catalog or readiness count.');
      }else validWorkspace=false;
    }
    const bundled=record(source.extensions),extension=bundled&&record(bundled.extension),manifest=extension&&record(extension.manifest);
    if(bundled&&bundled.version===1&&extension&&manifest&&manifest.id==='nearmitra.sample-device-simulator'&&text(manifest.name)&&typeof extension.installed==='boolean'&&typeof extension.enabled==='boolean'){
      validExtensions=true;const installed=extension.installed,enabled=extension.enabled;
      const items=installed?[{id:'bundled-extension',title:text(manifest.name),name:text(manifest.name),icon:'extensions',state:enabled?'unknown':'unavailable',
        installed,enabled,status:enabled?'Enabled; saved status only':'Disabled',detail:'Bundled catalog entry; enabled does not establish connection or sensor readiness.',simulated:true}]:[];
      model.extensions=section(items,endpoints.extensions,null);
      model.summaries.extensions=count('Bundled extensions',items.length,items.length?'active':'empty','Bundled catalog only; external paired/disabled adapters and marketplace totals are not included.');
    }
    if(validWorkspace||validExtensions){model.state='active';model.partial=!(validWorkspace&&validExtensions);}
    return freeze(model);
  }
  const initialUnavailable=project();
  const staticFailure='The saved Home snapshot could not be loaded. Existing readings, if shown, are historical.';
  function failedSection(current,previous,state){
    const prior=previous&&previous.items.length?previous:null;
    return {...(prior||current),state:prior?'stale':state,items:prior?prior.items.map(item=>({...item,state:'stale'})):[],lastError:state==='denied'?'Local access is unavailable; reopen Home from the trusted application.':staticFailure};
  }
  function failedModel(projected,previous,failures){
    const result={...projected,summaries:{...projected.summaries}};
    for(const [key,sections]of [['workspace',['devices','resources','savedWorkspace']],['extensions',['extensions']]]){
      if(!failures[key])continue;
      for(const name of sections)result[name]=failedSection(projected[name],previous[name],failures[key]);
      for(const name of key==='workspace'?['devices','resources']:['extensions'])if(previous.summaries[name].value!==null)result.summaries[name]={...previous.summaries[name],state:'stale'};
    }
    if(failures.workspace||failures.extensions){result.lastError=staticFailure;if(projected.state!=='active')result.state=Object.values(failures).includes('denied')?'denied':'failed';result.partial=true;}
    return freeze(result);
  }
  async function readEnvelope(fetch,path,signal){
    let response,reader;
    try{
      if(signal.aborted)return {failure:'cancelled'};
      response=await fetch(path,{method:'GET',signal,cache:'no-store',credentials:'omit',redirect:'error',referrerPolicy:'no-referrer',headers:{Accept:'application/json'}});
      if(signal.aborted){await response?.body?.cancel?.();return {failure:'cancelled'};}
      if(!response||!response.ok){await response?.body?.cancel?.();return {failure:response&&[401,403].includes(response.status)?'denied':'failed'};}
      if(!(response.headers?.get('content-type')||'').toLowerCase().startsWith('application/json')){await response.body?.cancel?.();return {failure:'failed'};}
      if(!response.body||typeof response.body.getReader!=='function')return {failure:'failed'};
      reader=response.body.getReader();let bytes=0,body='';const decoder=new TextDecoder();
      while(true){
        const part=await reader.read();if(signal.aborted){await reader.cancel();return {failure:'cancelled'};}
        if(part.done)break;bytes+=part.value.byteLength;if(bytes>maxBodyBytes){await reader.cancel();return {failure:'failed'};}body+=decoder.decode(part.value,{stream:true});
      }
      body+=decoder.decode();return {data:JSON.parse(body)};
    }catch(_){return {failure:signal.aborted?'cancelled':'failed'};}
    finally{try{reader?.releaseLock();}catch(_){/* Cancellation still retains the operation until this read returns. */}}
  }
  function create({fetch=globalThis.fetch,signal,onChange=()=>{}}={}){
    if(typeof fetch!=='function'||typeof onChange!=='function')throw TypeError('Existing fetch and observer functions are required');
    let model=initialUnavailable,active=null,closed=false,generation=0;
    function publish(next){if(closed)return;model=next;try{onChange(next);}catch(_){/* A view observer cannot strand the owned request. */}}
    function dispose(){if(closed)return;closed=true;generation++;active?.controller.abort();signal?.removeEventListener('abort',dispose);}
    if(signal?.aborted)closed=true;else signal?.addEventListener('abort',dispose,{once:true});
    function refresh(){
      if(closed)return Promise.resolve(model);if(active)return active.promise;
      const controller=new AbortController(),epoch=++generation,previous=model;let finish;
      const promise=new Promise(resolve=>{finish=resolve;});const operation={controller,promise};active=operation;
      publish(freeze({...model,state:'loading',lastError:null}));
      (async()=>{
        try{
          const results=await Promise.all(Object.entries(endpoints).map(async([key,path])=>[key,await readEnvelope(fetch,path,controller.signal)]));
          if(closed||controller.signal.aborted||epoch!==generation)return;
          const input={},failures={};for(const [key,result]of results){if(result.failure)failures[key]=result.failure;else input[key]=result.data;}
          const projected=project(input,{revision:epoch});
          if(!failures.workspace&&(projected.devices.state==='unavailable'||projected.resources.state==='unavailable'))failures.workspace='failed';
          if(!failures.extensions&&projected.extensions.state==='unavailable')failures.extensions='failed';
          publish(failedModel(projected,previous,failures));
        }finally{if(active===operation)active=null;finish(model);}
      })();
      return promise;
    }
    return Object.freeze({refresh,dispose,getSnapshot:()=>model});
  }
  return Object.freeze({endpoints,initialUnavailable,project,withFailures:failedModel,create});
});
