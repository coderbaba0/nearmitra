(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUILogsController=factory();})(globalThis,()=>{
  'use strict';
  // A presentation projection of the existing authenticated desktop feed. This
  // controller never retains raw diagnostic prose, constructs a poller or
  // interprets an event as proof of physical completion or durable persistence.
  const TABS=Object.freeze(['overview','logs','live','diagnostics','health','traces','reports','crashes','export']);
  const DESTINATIONS=Object.freeze(['protocols','resources','devices','extensions','mcp','audio','camera','settings']);
  const ACTIONS=Object.freeze(['ui.logs.refresh','ui.logs.clear','ui.logs.open']);
  const LEVELS=Object.freeze(['all','info','warn','error','unknown']);
  const SOURCES=Object.freeze([['runtime','Runtime'],['chat','Chat'],['devices','Devices'],['media','Camera and screen'],['audio','Audio'],['calls','Calls'],['resources','Resources'],['ai','AI'],['security','Security'],['settings','Settings'],['workflow','Workflow'],['transfers','Transfers']].map(([id,label])=>Object.freeze({id,label})));
  const RULES=Object.freeze([
    ['[CHAT]','chat','info','Chat activity'],['[NEARBY]','devices','info','Device connection activity'],
    ['[DEVICE CHECK]','resources','unknown','Resource check observation'],['[WORKFLOW]','workflow','unknown','Workflow observation'],
    ['[BOX CROSSING]','media','unknown','Camera pilot observation'],['[AUDIO]','audio','unknown','Audio activity'],
    ['[CCTV]','media','info','Camera activity'],['[SNAPSHOT]','media','info','Snapshot activity'],
    ['[CALL]','calls','info','Call activity'],['[SIGNAL]','media','info','Media signaling activity'],
    ['[WARN]','runtime','warn','Runtime warning'],['[ERROR]','runtime','error','Runtime error'],
    ['[SECURITY]','security','info','Media permission preference activity'],['[PROFILE]','settings','info','Device profile activity'],
    ['[FILES]','transfers','info','File action activity'],['[TRANSFER]','transfers','info','File transfer activity'],
    ['[AI]','ai','unknown','AI activity'],['[HARDWARE]','devices','unknown','Hardware control activity'],['[PRINT]','devices','unknown','Printer activity']
  ].map(Object.freeze));
  // Only source-backed literal outcomes are made more specific. Variable tails
  // (addresses, paths, error text, structured observations) are never rendered.
  const DETAILS=Object.freeze([
    ['[CHAT] Incoming message saved.',false,'info','Incoming chat message saved'],
    ['[CHAT] Incoming reaction could not be saved; chat history requires review.',false,'warn','Incoming reaction storage requires review'],
    ['[CHAT] All conversation history deleted permanently.',false,'info','All chat history cleared'],
    ['[CHAT] Selected conversation history cleared.',false,'info','Selected conversation history cleared'],
    ['[CALL] Call answered.',false,'info','Call answered'],['[CALL] Incoming call declined.',false,'info','Incoming call declined'],
    ['[CALL] WebRTC ',true,'info','Outgoing call requested'],
    ['[PROFILE] Device identity updated.',false,'info','Device display profile updated'],
    ['[PROFILE] Device identity reset to hardware defaults.',false,'info','Device display profile reset'],
    ['[CCTV] Filter setting updated.',false,'info','Camera filter preference updated'],
    ['[CCTV] Recording started.',false,'info','Recording owner started'],
    ['[CCTV] Recording finalizing; duration=',true,'info','Recording owner is finalizing'],
    ['[CCTV] Recording saved; bytes=',true,'info','Recording saved by the existing owner'],
    ['[SNAPSHOT] Snapshot saved; bytes=',true,'info','Snapshot saved by the existing owner'],
    ['[SNAPSHOT] Snapshot save attempted.',false,'unknown','Snapshot save attempted'],
    ['[AUDIO] Native capture failed:',true,'error','Native audio capture failed'],
    ['[AUDIO] Native capture ended:',true,'warn','Native audio capture ended'],
    ['[AUDIO] Native capture inactive:',true,'unknown','Native audio owner is inactive; physical stop is unverified'],
    ['[AUDIO] Native playback capture:',true,'unknown','Native playback capture started; audibility is unknown'],
    ['[AI] Model settings saved.',false,'info','AI model settings saved'],
    ['[AI] Configuration saved.',false,'info','AI configuration saved'],
    ['[AI] Peer access approval requested.',false,'info','AI peer approval requested'],
    ['[AI] Peer access removal requested.',false,'info','AI peer access removal requested'],
    ['[TRANSFER] File send requested.',false,'info','File send requested'],
    ['[FILES] Open file requested.',false,'info','Open file requested'],
    ['[NEARBY] Manual pairing attempted.',false,'unknown','Manual pairing attempted']
  ].map(Object.freeze));
  const own=(value,key)=>{const d=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
  const plain=value=>!!value&&typeof value==='object'&&!Array.isArray(value)&&[Object.prototype,null].includes(Object.getPrototypeOf(value))&&Reflect.ownKeys(value).every(key=>typeof key==='string'&&!['__proto__','prototype','constructor'].includes(key)&&Object.hasOwn(Object.getOwnPropertyDescriptor(value,key),'value'));
  function array(value,max){if(!Array.isArray(value)||Object.getPrototypeOf(value)!==Array.prototype||value.length>max||Reflect.ownKeys(value).length!==value.length+1)return null;for(let i=0;i<value.length;i++)if(!Object.hasOwn(Object.getOwnPropertyDescriptor(value,String(i))||{},'value'))return null;return value;}
  const fields=(value,keys)=>plain(value)&&Reflect.ownKeys(value).length===keys.length&&keys.every(key=>Object.hasOwn(value,key));
  const freeze=value=>{if(value&&typeof value==='object'&&!Object.isFrozen(value)){Object.values(value).forEach(freeze);Object.freeze(value);}return value;};
  const reply=(status,message='')=>Object.freeze({status,message});
  const validSequence=value=>Number.isSafeInteger(value)&&value>=0;
  const percent=value=>typeof value==='number'&&Number.isFinite(value)&&value>=0&&value<=100?value:null;
  const FAILURE='Clearing the activity display was not confirmed. Logs or transfer progress may already have been cleared. Refresh saved state to review; no automatic retry was sent.';
  function summarize(value,index){
    if(typeof value!=='string'||value.length>32768)return {id:'log-'+index,time:'',source:'runtime',level:'unknown',message:'Runtime diagnostic event'};
    const match=/^\[((?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d)\]\s*/.exec(value),time=match?match[1]:'',content=match?value.slice(match[0].length):value;
    const rule=RULES.find(([prefix])=>content===prefix||content.startsWith(prefix+' ')),detail=DETAILS.find(([value,prefix])=>prefix?content.startsWith(value):content===value);
    return {id:'log-'+index,time,source:rule?.[1]||'runtime',level:detail?.[2]||rule?.[2]||'unknown',message:detail?.[3]||rule?.[3]||'Runtime diagnostic event'};
  }
  function create({fetch=globalThis.fetch,subscribeState,onChange=()=>{},onNavigate=()=>reply('denied'),onRefresh=()=>reply('unavailable'),getStateRequestSequence=null,signal,now=Date.now,setTimeout:later=globalThis.setTimeout,clearTimeout:cancelTimer=globalThis.clearTimeout}={}){
    if(![fetch,subscribeState,onChange,onNavigate,onRefresh,now,later,cancelTimer].every(value=>typeof value==='function')||getStateRequestSequence!==null&&typeof getStateRequestSequence!=='function')throw TypeError('Existing logs feed, action and read-order ports required');
    let active=false,closed=false,connected=false,denied=false,epoch=0,pending=0,unsubscribe=null,tab='overview',query='',level='all',source='all',paused=false,follow=true,notice='',lastSequence=null,clearFence=null,receivedAt=null,logsCurrent=false;
    let buffered=[],displayed=[],metrics=[],ownerFacts={call:null,camera:null,transfers:null},model;
    const requests=new Set();
    const current=captured=>active&&!closed&&connected&&!denied&&captured===epoch;
    function timestamp(){const value=Number(now());return Number.isFinite(value)?new Date(value).toISOString():null;}
    function metricProjection(meta){
      const home=own(meta,'home'),values=plain(home)?own(home,'metrics'):null;
      return [['cpu','CPU','chip','cpu'],['ram','RAM','memory','ram'],['disk','Disk','drive','storage']].map(([id,label,icon,key])=>{const entry=plain(values)?own(values,key):null,value=plain(entry)?percent(own(entry,'value')):null,at=plain(entry)?own(entry,'observedAt'):null,validAt=typeof at==='string'&&/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?Z$/.test(at)&&Number.isFinite(Date.parse(at))&&Date.parse(at)<=Number(now());return {id,label,icon,value,unit:'%',state:value===null?'unknown':connected&&own(entry,'state')==='active'&&validAt&&Number(now())-Date.parse(at)<60000?'active':'stale',observedAt:validAt?at:null};});
    }
    function project(){
      const rows=displayed.filter(row=>(level==='all'||row.level===level)&&(source==='all'||row.source===source)&&(!query||[row.message,row.time,row.source,row.level].some(value=>value.toLowerCase().includes(query.toLowerCase()))));
      const counts={total:displayed.length,info:0,warn:0,error:0,unknown:0};for(const row of displayed)counts[row.level]++;
      const status=denied?'denied':connected?'active':'offline';
      const checks=[
        {id:'desktop',label:'Desktop API',state:connected?'active':status,detail:connected?'Existing authenticated desktop feed is connected.':'Current desktop state is unavailable.'},
        {id:'activity',label:'Activity buffer',state:connected&&logsCurrent?(buffered.length?'active':'empty'):'unknown',detail:logsCurrent?'Latest bounded in-memory activity only; not a persistent or complete audit.':'No current bounded log snapshot was accepted.'},
        {id:'call',label:'Call owner',state:connected&&ownerFacts.call!==null?(ownerFacts.call?'active':'idle'):'unknown',detail:ownerFacts.call===true?'Existing call owner reports active or ringing.':'No active call is established by the current observation.'},
        {id:'camera',label:'Camera owner',state:connected&&ownerFacts.camera!==null?(ownerFacts.camera?'active':'idle'):'unknown',detail:ownerFacts.camera===true?'Existing camera owner reports active.':'No active camera is established by the current observation.'},
        {id:'transfers',label:'Transfer display',state:connected&&ownerFacts.transfers!==null?(ownerFacts.transfers?'active':'empty'):'unknown',detail:ownerFacts.transfers===null?'Transfer display is unavailable.':String(ownerFacts.transfers)+' progress rows in the existing display; not active-session or delivery proof.'}
      ];
      model=freeze({active,connected:connected&&!denied,state:status,busy:pending>0,notice,tab,query,level,source,paused,follow,rows:rows.map(row=>({...row})),total:displayed.length,filteredTotal:rows.length,bufferedTotal:buffered.length,counts,analytics:SOURCES.map(entry=>({id:entry.id,label:entry.label,value:displayed.filter(row=>row.source===entry.id).length})),metrics:metrics.length?metrics.map(row=>({...row,state:connected?row.state:row.value===null?'unknown':'stale'})):[['cpu','CPU','chip'],['ram','RAM','memory'],['disk','Disk','drive']].map(([id,label,icon])=>({id,label,icon,value:null,unit:'%',state:'unknown',observedAt:null})),checks,sources:SOURCES.map(entry=>({...entry})),observedAt:receivedAt,logsCurrent:logsCurrent&&connected,coverage:'Safe summaries of the latest 200 desktop activity entries. Counts describe the displayed buffer, not 24-hour totals, complete system health or authoritative operation completion.'});return model;
    }
    function publish(){project();if(!closed)try{onChange(model);}catch(_){} }
    function abortRequests(){for(const request of requests)request.abort();}
    function invalidate(access=false){connected=false;logsCurrent=false;epoch++;if(access){denied=true;buffered=[];displayed=[];receivedAt=null;metrics=[];ownerFacts={call:null,camera:null,transfers:null};}notice=access?'Local access expired. Reopen the desktop application.':'Desktop status is unavailable. Retained activity is historical.';abortRequests();publish();}
    function observe(raw,meta={}){
      if(!active||closed)return;if(own(meta,'denied')===true)return invalidate(true);if(denied)return;
      if(own(meta,'connected')!==true||!plain(raw)){if(connected)invalidate();return;}
      connected=true;const seq=own(meta,'stateRequestSequence');if(validSequence(seq))lastSequence=seq;
      // A pre-clear state read may finish after POST acknowledgement. Wait for
      // a strictly newer request-start cursor, not an invented server revision.
      const afterClear=clearFence===null||validSequence(seq)&&seq>clearFence;
      metrics=metricProjection(meta);const voice=own(raw,'voice'),camera=own(raw,'cctv'),transfers=own(raw,'transfers'),transferRows=transfers===null?[]:array(transfers,10000);
      ownerFacts={call:plain(voice)&&typeof own(voice,'active')==='boolean'&&typeof own(voice,'ringing')==='boolean'?voice.active||voice.ringing:null,camera:plain(camera)&&typeof own(camera,'active')==='boolean'?camera.active:null,transfers:afterClear?(transferRows?transferRows.length:null):ownerFacts.transfers};
      if(afterClear){const input=own(raw,'logs'),rows=input===null?[]:array(input,200);if(rows){buffered=rows.map(summarize).filter(Boolean);logsCurrent=true;receivedAt=timestamp();if(!paused)displayed=buffered.map(row=>({...row}));clearFence=null;}else logsCurrent=false;}
      publish();
    }
    async function clear(captured,actionSignal){
      const request=new AbortController(),abort=()=>request.abort();requests.add(request);actionSignal?.addEventListener('abort',abort,{once:true});if(actionSignal?.aborted||signal?.aborted)request.abort();const timeout=later(abort,12000);
      try{
        if(request.signal.aborted)return reply('aborted','Action cancelled.');
        const response=await fetch('/api/logs/clear',{method:'POST',signal:request.signal,cache:'no-store',credentials:'omit',redirect:'error',referrerPolicy:'no-referrer',headers:{Accept:'application/json','Content-Type':'application/json','X-NearMitra-Workspace':'user-action'},body:'{}'});
        // Retire permission immediately, before even a rejecting or slow body
        // cleanup. Transport cleanup must never hide an authentication failure.
        if([401,403].includes(response?.status)){invalidate(true);try{await response?.body?.cancel?.();}catch(_){}return reply('denied',notice);}
        await response?.body?.cancel?.();
        if(!current(captured)||request.signal.aborted){if(current(captured)){notice=FAILURE;publish();}return reply(request.signal.aborted?'aborted':'stale',FAILURE);}
        if(response?.status!==200||response?.ok!==true)throw Error('Clear failed');
        let cursor=null;try{cursor=getStateRequestSequence?.();}catch(_){}clearFence=validSequence(cursor)?cursor:validSequence(lastSequence)?lastSequence:Number.MAX_SAFE_INTEGER;
        buffered=[];displayed=[];ownerFacts={...ownerFacts,transfers:0};logsCurrent=true;receivedAt=timestamp();notice='Activity logs and the transfer progress display were cleared. Files, chat history and active transfer owners were not deleted or cancelled.';publish();return reply('ok',notice);
      }catch(error){if(error?.name==='LocalAccessError'){invalidate(true);return reply('denied',notice);}if(current(captured)){notice=FAILURE;publish();}return reply(!current(captured)?'stale':request.signal.aborted?'aborted':'failed',current(captured)?FAILURE:'The activity context changed; clearing was not confirmed.');}
      finally{cancelTimer(timeout);requests.delete(request);actionSignal?.removeEventListener('abort',abort);}
    }
    async function dispatch(id,input={},options={}){
      if(!ACTIONS.includes(id)||!plain(input))return reply('denied','Choose an existing activity action.');
      const action=id.slice('ui.logs.'.length),keys=action==='clear'?['approved']:action==='open'?['destination']:[];
      if(!fields(input,keys)||action==='clear'&&input.approved!==true||action==='open'&&!DESTINATIONS.includes(input.destination))return reply('denied','Invalid activity action input.');
      if(closed||!active||denied||action!=='refresh'&&!connected)return reply('denied','Open the connected Logs and Diagnostics page first.');
      const actionSignal=own(options,'signal');if(actionSignal?.aborted)return reply('aborted','Action cancelled.');if(pending)return reply('busy','The existing activity action still owns its response.');
      const captured=epoch;
      // Navigation must not lock the page before the shared shell can leave it.
      if(action==='open'){try{const answer=await onNavigate(input.destination);return closed?reply('stale'):reply(answer?.status||'ok',answer?.message||'Existing controls opened. No diagnostic or physical action was started.');}catch(_){return reply('failed','Existing controls could not be opened.');}}
      pending++;publish();
      try{
        if(action==='clear')return await clear(captured,actionSignal);
        const answer=await onRefresh();if(closed||!active||epoch!==captured)return reply('stale');if(actionSignal?.aborted)return reply('aborted','Action cancelled.');if(answer&&answer.status&&!['ok','active','unchanged'].includes(answer.status)){notice='Saved desktop state could not be refreshed. Retained observations remain historical.';return reply(answer.status==='denied'?'denied':'failed',notice);}notice=connected?'Saved desktop state refreshed. No hardware scan, model request or resource operation was started.':'Desktop state remains unavailable.';return reply(connected?'ok':'failed',notice);
      }catch(error){if(error?.name==='LocalAccessError'){invalidate(true);return reply('denied',notice);}if(active&&!closed&&epoch===captured)notice='The activity action was not confirmed. No automatic retry was sent.';return reply(epoch===captured?'failed':'stale',notice);}
      finally{pending--;if(!closed)publish();else project();}
    }
    function activate(){if(closed||active||pending||signal?.aborted)return false;active=true;epoch++;unsubscribe=subscribeState(observe)||null;publish();return true;}
    function deactivate(){if(!active)return;active=false;connected=false;logsCurrent=false;epoch++;unsubscribe?.();unsubscribe=null;abortRequests();buffered=[];displayed=[];receivedAt=null;metrics=[];ownerFacts={call:null,camera:null,transfers:null};publish();}
    function dispose(){if(closed)return;deactivate();closed=true;abortRequests();signal?.removeEventListener('abort',dispose);}
    function set(name,value,allowed){if(closed||!allowed.includes(value))return false;if(name==='tab')tab=value;else if(name==='level')level=value;else source=value;publish();return true;}
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,getSnapshot:()=>model,setTab:value=>set('tab',value,TABS),setLevel:value=>set('level',value,LEVELS),setSource:value=>set('source',value,['all',...SOURCES.map(entry=>entry.id)]),
      setQuery(value){if(closed||typeof value!=='string'||value.length>128||/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/.test(value))return false;query=value;publish();return true;},
      setPaused(value){if(closed||typeof value!=='boolean')return false;paused=value;if(!paused)displayed=buffered.map(row=>({...row}));publish();return true;},
      setFollow(value){if(closed||typeof value!=='boolean')return false;follow=value;publish();return true;},
      resetFilters(){if(closed)return false;query='';level='all';source='all';publish();return true;},
      actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending;}})});
  }
  return Object.freeze({create,ACTIONS,TABS,LEVELS,SOURCES,DESTINATIONS});
});
