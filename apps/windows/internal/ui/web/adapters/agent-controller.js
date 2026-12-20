(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./ai-conversation.js'));else root.NearMitraUIAgentController=factory(root.NearMitraUIAIConversation);})(globalThis,Conversation=>{
  'use strict';
  // Presentation adapter for the existing Agent Connections owner. The model
  // below contains metadata only; questions, selected context and approval
  // identities are transient private ports and never enter layout documents.
  const MAX_BODY=256*1024,MAX_QUESTION=2000;
  const TABS=Object.freeze(['overview','agents','builder','tools','schedules','memory','marketplace']);
  const MODES=Object.freeze(['saved-context','my-ai','nearby-ai']);
  const DESTINATIONS=Object.freeze(['settings','resources','extensions','mcp','devices','logs']);
  const ACTIONS=Object.freeze(['refresh','context','ask','stop','job.prepare','job.execute','job.cancel','sharing.allow','sharing.revoke','open'].map(id=>'ui.agent.'+id));
  const own=(value,key)=>{const d=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
  function plain(value){return !!value&&typeof value==='object'&&!Array.isArray(value)&&[Object.prototype,null].includes(Object.getPrototypeOf(value))&&Reflect.ownKeys(value).every(key=>typeof key==='string'&&!['__proto__','prototype','constructor'].includes(key)&&Object.hasOwn(Object.getOwnPropertyDescriptor(value,key),'value'));}
  function array(value,max){if(!Array.isArray(value)||Object.getPrototypeOf(value)!==Array.prototype||value.length>max||Reflect.ownKeys(value).length!==value.length+1)return null;for(let i=0;i<value.length;i++)if(!Object.hasOwn(Object.getOwnPropertyDescriptor(value,String(i))||{},'value'))return null;return value;}
  const fields=(value,keys)=>plain(value)&&Reflect.ownKeys(value).length===keys.length&&keys.every(key=>Object.hasOwn(value,key));
  const clone=value=>JSON.parse(JSON.stringify(value));
  const freeze=value=>{if(value&&typeof value==='object'&&!Object.isFrozen(value)){Object.values(value).forEach(freeze);Object.freeze(value);}return value;};
  const bytes=value=>new TextEncoder().encode(value).length;
  const text=(value,max=256,empty=true)=>typeof value==='string'&&bytes(value)<=max&&!/[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f\u202a-\u202e\u2066-\u2069]/.test(value)&&(empty||value.trim().length>0)?value:null;
  const clean=(value,max=128)=>typeof value==='string'?value.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
  const reply=(status,message='')=>Object.freeze({status,message});
  const selectionValue=value=>fields(value,['extensions','readings','audio'])&&['extensions','readings','audio'].every(key=>typeof value[key]==='boolean')?{extensions:value.extensions,readings:value.readings,audio:value.audio}:null;
  function profileValue(value){if(!plain(value)||!['gemini','openai','groq','ollama',''].includes(own(value,'provider'))||text(own(value,'model'),512)===null||!['enabled','configured','remote'].every(key=>typeof own(value,key)==='boolean'))return null;const token=own(value,'token');if(typeof token!=='string'||token&&!/^[a-f0-9]{64}$/.test(token)||value.configured&&!token)return null;return {provider:value.provider,model:value.model,enabled:value.enabled,configured:value.configured,remote:value.remote,token};}
  const publicProfile=value=>value?{provider:value.provider,model:clean(value.model,128),enabled:value.enabled,configured:value.configured,remote:value.remote}:null;
  function create({fetch=globalThis.fetch,subscribeState,onChange=()=>{},onNavigate=()=>{},signal,now=Date.now}={}){
    if(typeof fetch!=='function'||typeof subscribeState!=='function'||typeof onChange!=='function'||typeof onNavigate!=='function'||typeof now!=='function'||typeof Conversation?.create!=='function')throw TypeError('Existing authenticated fetch, shared state and conversation ports are required');
    let active=false,closed=false,connected=false,denied=false,epoch=0,operation=0,pending=0,pendingKind=null,unsubscribe=null,loadNeeded=false,tab='overview',mode='saved-context',query='',notice='',model,latestRaw=null,latestMeta=null;
    let selection={extensions:true,readings:false,audio:false},question='',askedQuestion='',questionRejected=false,cloudConsent=false,profile=null,context=null,contextCurrent=false,reviewSequence=0,reviewId='',answer=null,jobTarget=null,jobApproval=null,jobResult=null,jobState='not_requested',activity=[],eventSequence=0,sub;
    const requests=new Set(),clock=()=>{const value=Number(now());return Number.isFinite(value)?value:Date.now();},stamp=value=>typeof value==='string'&&value.length<=64&&/^\d{4}-\d\d-\d\dT/.test(value)&&Number.isFinite(Date.parse(value))?value:null;
    const current=(captured,capturedOperation=operation)=>active&&!closed&&connected&&!denied&&captured===epoch&&capturedOperation===operation;
    const ready=()=>active&&!closed&&connected&&!denied;
    const validQuestion=()=>!questionRejected&&!!question.trim()&&bytes(question)<=MAX_QUESTION;
    const changedReview=(clearContext=false)=>{reviewId='agent-review-'+(++reviewSequence);cloudConsent=false;if(clearContext){context=null;contextCurrent=false;}if(answer)answer.current=false;};
    function record(kind,label,state){activity.unshift({id:'agent-activity-'+(++eventSequence),kind,label,state,at:new Date(clock()).toISOString()});activity=activity.slice(0,12);}
    function contextSummary(){const ext=context?.enabled_extensions||[],readings=[context?.phone_battery,context?.scale].filter(Boolean);return {ready:contextCurrent&&ready(),extensions:ext.length,readings:readings.length,audio:!!context?.audio,simulated:ext.filter(item=>item.simulated).length,stale:ext.filter(item=>item.stale).length+readings.filter(item=>item.stale).length,observedAt:contextCurrent?contextObservedAt:null};}
    let contextObservedAt=null;
    function project(){
      const other=mode!=='saved-context'?sub?.getSnapshot():null,busy=pending>0||!!other?.busy,contextMeta=contextSummary(),selectedProfile=ready()?(other?.profile||publicProfile(profile)):null,at=other?.answeredAt||answer?.answeredAt||null;
      model=freeze({active,connected:connected&&!denied,state:denied?'denied':connected?'active':'offline',busy,pendingKind:pendingKind||other?.pendingKind||null,notice:other?.notice||notice,tab,query,mode,profile:selectedProfile,
        selection:clone(selection),context:contextMeta,question:other?.question||{length:bytes(question),valid:validQuestion()},cloudConsent,hasAnswer:other?other.hasAnswer:!!answer,answeredAt:at,
        targets:other?.targets?clone(other.targets):[],selectedTargetId:other?.selectedTargetId||null,sharing:other?.sharing?clone(other.sharing):{known:false,allowed:null,sharingEnabled:null,aiEnabled:null},
        job:{eligible:ready()&&!!jobTarget,prepared:ready()&&!!jobApproval&&Date.parse(jobApproval.expiresAt)>clock(),expiresAt:jobApproval?.expiresAt||null,status:jobState,fresh:jobResult?.fresh===true},activity:clone(activity),
        stats:[{id:'configured',label:'Configured model',icon:'chip',value:selectedProfile?.configured?1:0,detail:'Saved configuration; inference is not verified by configuration.'},{id:'context',label:'Saved context sources',icon:'resources',value:contextMeta.ready?contextMeta.extensions+contextMeta.readings+(contextMeta.audio?1:0):null,detail:'Selected saved observations, not live device reads.'},{id:'pending',label:'Current request',icon:'play',value:busy?1:0,detail:'This page owns at most one request until actual response cleanup.'},{id:'automation',label:'Autonomous agents',icon:'agent',value:null,detail:'An autonomous agent runner is not implemented.'}],
        coverage:'Existing read-only saved-context assistant, My AI, Nearby AI and separately approved one-shot Job Status read. No autonomous tools, agent CRUD, scheduler, memory store or marketplace.'});return model;
    }
    function publish(){project();if(!closed)onChange(model);return model;}
    function abortRequests(){for(const controller of requests)controller.abort();}
    function wipePrivate(){question='';askedQuestion='';questionRejected=false;profile=null;context=null;contextCurrent=false;contextObservedAt=null;answer=null;jobTarget=null;jobApproval=null;jobResult=null;cloudConsent=false;changedReview();}
    function invalidate(access=false){connected=false;denied=denied||access;loadNeeded=false;epoch++;operation++;wipePrivate();notice=access?'Local access expired. Reopen NearMitra from the trusted launcher.':'Desktop state unavailable. Refresh before reviewing saved context.';abortRequests();publish();}
    async function request(route,body,limit=12000){
      const controller=new AbortController();requests.add(controller);if(signal?.aborted)controller.abort();let reader,complete=false;const timer=setTimeout(()=>controller.abort(),limit);
      try{
        if(controller.signal.aborted)throw Error('Cancelled');
        const init={method:body===undefined?'GET':'POST',signal:controller.signal,credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:{Accept:'application/json'}};
        if(body!==undefined){init.headers['Content-Type']='application/json';init.headers['X-NearMitra-Workspace']='user-action';init.body=JSON.stringify(body);if(bytes(init.body)>8192)throw Error('Request bound');}
        const response=await fetch(route,init);
        if([401,403].includes(response?.status)){invalidate(true);await response?.body?.cancel?.();throw Error('Denied');}
        if(controller.signal.aborted){await response?.body?.cancel?.();throw Error('Cancelled');}
        if(!response?.ok){await response?.body?.cancel?.();return {ok:false,status:response?.status,data:null};}
        if(!(response.headers?.get('content-type')||'').toLowerCase().startsWith('application/json')){await response.body?.cancel?.();throw Error('Invalid response type');}
        reader=response.body?.getReader?.();if(!reader)throw Error('Missing bounded response');let size=0,raw='';const decoder=new TextDecoder('utf-8',{fatal:true});
        for(;;){const part=await reader.read();if(part.done){complete=true;break;}size+=part.value.byteLength;if(size>MAX_BODY)throw Error('Response bound');raw+=decoder.decode(part.value,{stream:true});}
        raw+=decoder.decode();if(controller.signal.aborted)throw Error('Cancelled');const data=JSON.parse(raw);if(!plain(data))throw Error('Invalid response');return {ok:true,status:response.status,data};
      }catch(error){if(['LocalAccessError','NearMitraLocalAccessError'].includes(error?.name))invalidate(true);throw error;}
      finally{clearTimeout(timer);if(reader){if(!complete)try{await reader.cancel();}catch(_){}reader.releaseLock();}requests.delete(controller);}
    }
    function savedReading(value,source,unit){if(!plain(value)||value.source!==source||typeof value.configured!=='boolean'||typeof value.stale!=='boolean'||value.unit!==unit||text(value.latest_attempt,64)===null)return null;const out={source,configured:value.configured,unit,stale:value.stale,latest_attempt:value.latest_attempt};if(own(value,'value')!==undefined){if(!Number.isFinite(value.value))return null;out.value=value.value;}if(own(value,'observed_at')!==undefined){if(!stamp(value.observed_at))return null;out.observed_at=value.observed_at;}return out;}
    function contextValue(value,selected){
      if(!plain(value)||value.source!=='same_user_desktop_resource_workspace')return null;const out={source:value.source};
      if(selected.extensions){const raw=own(value,'enabled_extensions'),items=raw===undefined?[]:array(raw,32);if(!items)return null;out.enabled_extensions=[];for(const item of items){if(!plain(item)||text(item.extension_id,256,false)===null||text(item.device_id,256,false)===null||text(item.readiness,64,false)===null||typeof item.simulated!=='boolean'||typeof item.stale!=='boolean')return null;const next={extension_id:item.extension_id,device_id:item.device_id,readiness:item.readiness,simulated:item.simulated,stale:item.stale};for(const [key,max]of [['source_id',256],['value_type',64],['source_kind',64],['unit',64]])if(own(item,key)!==undefined){if(text(item[key],max)===null)return null;next[key]=item[key];}if(own(item,'observed_at')!==undefined){if(!stamp(item.observed_at))return null;next.observed_at=item.observed_at;}if(own(item,'value')!==undefined){if(!Number.isFinite(item.value)||item.stale||item.readiness!=='available'||item.value_type==='job_status')return null;next.value=item.value;}if(own(item,'job')!==undefined){const job=item.job;if(!plain(job)||text(job.job_id,256,false)===null||!['Queued','Running','Completed','Failed','Cancelled','Unknown','queued','running','completed','failed','cancelled','unknown'].includes(job.status)||!stamp(job.source_timestamp)||item.stale||item.readiness!=='available'||item.value_type!=='job_status')return null;next.job={job_id:job.job_id,status:job.status,source_timestamp:job.source_timestamp};}out.enabled_extensions.push(next);}}
      if(selected.readings){out.phone_battery=savedReading(own(value,'phone_battery'),'owner_approved_selected_phone_saved_snapshot','percent');out.scale=savedReading(own(value,'scale'),'configured_scale_gateway_saved_windows_receipt','kg');if(!out.phone_battery||!out.scale)return null;}
      if(selected.audio){const item=own(value,'audio');if(!plain(item)||item.source!=='desktop_wasapi_session_status_only'||typeof item.active!=='boolean'||text(item.activity,64,false)===null)return null;out.audio={source:item.source,active:item.active,activity:item.activity};}
      return bytes(JSON.stringify(out))<=64*1024?out:null;
    }
    function normalizeExternal(value){const state=own(value,'extension');if(!plain(state))return null;if(state.enabled!==true||state.pairing!=='paired')return {eligible:false};const manifest=own(state,'manifest'),caps=plain(manifest)?array(own(manifest,'capabilities'),32):null;if(!caps)return null;const eligible=caps.some(cap=>plain(cap)&&cap.operation_id==='software.lab-job.status.read');if(!eligible)return {eligible:false};if(text(state.verified_identity,512,false)===null||text(manifest.name,256,false)===null)return null;return {eligible:true,identity:state.verified_identity,extension:manifest.name};}
    async function refresh(){
      if(!ready())return reply('denied','Open the connected AI Agent page.');if(pending||sub?.getSnapshot().busy)return reply('busy','The current AI request still owns its response.');
      const captured=epoch,capturedOperation=++operation,capturedSelection=clone(selection);pending++;pendingKind='context';changedReview(true);jobTarget=null;jobApproval=null;jobResult=null;jobState='not_requested';notice='Reading selected saved context. No model or device request.';publish();
      try{
        const response=await request('/api/agents/context',{selection:capturedSelection});if(!current(captured,capturedOperation))return reply('stale');const nextProfile=response.ok?profileValue(own(response.data,'profile')):null,nextContext=response.ok&&own(response.data,'version')===1?contextValue(own(response.data,'context'),capturedSelection):null;
        if(!nextProfile||!nextContext)throw Error('Invalid saved context');profile=nextProfile;context=nextContext;contextCurrent=true;contextObservedAt=new Date(clock()).toISOString();changedReview();
        const external=await request('/api/extensions/external');if(!current(captured,capturedOperation))return reply('stale');const target=external.ok?normalizeExternal(external.data):null;jobTarget=target?.eligible?target:null;
        notice='Saved context ready. No sensor read, capture or model request was started.';if(!target)notice+=' Job Status eligibility could not be confirmed.';record('context','Saved context refreshed','saved');return reply('ok',notice);
      }catch(_){if(current(captured,capturedOperation)){contextCurrent=false;context=null;profile=null;jobTarget=null;notice='Saved context could not be confirmed. No model or fresh read was requested.';}return reply(denied?'denied':!current(captured,capturedOperation)?'stale':'failed',notice);}
      finally{pending--;pendingKind=null;if(!closed)publish();}
    }
    function loadInitial(){if(loadNeeded&&ready()&&!pending&&!sub?.getSnapshot().busy){loadNeeded=false;if(mode==='saved-context')void refresh();else void sub.actions.dispatch('ui.agent.refresh',{});}}
    function observe(raw,meta={}){if(!active||closed)return;latestRaw=raw;latestMeta=meta;if(own(meta,'denied')===true){sub?.observe(raw,meta);invalidate(true);return;}if(denied)return;if(own(meta,'connected')!==true||!plain(raw)){sub?.observe(raw,meta);invalidate();return;}connected=true;if(mode!=='saved-context')sub?.observe(raw,meta);publish();loadInitial();}
    async function ask(input){
      if(!contextCurrent||!profile?.configured||!validQuestion()||input.approved!==true||input.reviewId!==reviewId)return reply('denied','Refresh saved context and review the exact question and selected model.');
      if(profile.remote&&!cloudConsent)return reply('denied','Explicitly confirm sending this question and selected context to the remote provider.');
      const captured=epoch,capturedOperation=++operation,capturedReview=reviewId,capturedQuestion=question,capturedSelection=clone(selection),capturedProfile=clone(profile),capturedContext=JSON.stringify(context),consented=cloudConsent;cloudConsent=false;pending++;pendingKind='ask';askedQuestion=capturedQuestion;answer=null;notice='Waiting for the selected model. Saved observations remain separate from model text.';publish();
      try{
        const response=await request('/api/agents/ask',{selection:capturedSelection,question:capturedQuestion,cloud_consent:consented,profile_token:capturedProfile.token},40000);if(!current(captured,capturedOperation)||reviewId!==capturedReview)return reply('stale');
        const result=response.data,nextProfile=response.ok?profileValue(own(result,'profile')):null,nextContext=response.ok?contextValue(own(result,'context'),capturedSelection):null;
        if(!response.ok){notice=response.status===409?'The model or saved context changed. Refresh and review again; no answer was accepted.':'The model request was not confirmed. No answer or automatic retry was accepted.';contextCurrent=false;changedReview();return reply('failed',notice);}
        if(own(result,'version')!==1||own(result,'access')!=='read_only_saved_snapshot'||text(own(result,'answer'),16384,false)===null||!stamp(own(result,'answered_at'))||Date.parse(result.answered_at)>clock()+5000||!nextProfile||JSON.stringify(nextProfile)!==JSON.stringify(capturedProfile)||!nextContext||JSON.stringify(nextContext)!==capturedContext)throw Error('Invalid answer');
        answer={question:capturedQuestion,answer:result.answer,answeredAt:result.answered_at,access:'read_only_saved_snapshot',current:true};if(question===capturedQuestion){question='';questionRejected=false;}notice='Saved-snapshot model answer received. Model text is not a live reading or an executed action.';record('ask','Saved-context question answered','answered');changedReview();answer.current=true;return reply('ok',notice);
      }catch(_){if(current(captured,capturedOperation)){notice='The model request was not confirmed. No answer, action or automatic retry was accepted.';record('ask','Model answer not accepted','failed');changedReview();}return reply(denied?'denied':!current(captured,capturedOperation)?'stale':'failed',notice);}
      finally{pending--;pendingKind=null;if(!closed)publish();}
    }
    function jobReview(){return ready()&&!pending&&!sub?.getSnapshot().busy&&jobApproval&&Date.parse(jobApproval.expiresAt)>clock()?freeze({reviewId:jobApproval.reviewId,extension:jobApproval.extension,identity:jobApproval.identity,operationId:'software.lab-job.status.read',returns:jobApproval.returns,expiresAt:jobApproval.expiresAt}):null;}
    async function jobAction(action,input){
      if(action==='job-prepare'&&!jobTarget)return reply('denied','Pair and enable the existing Lab Job Status extension first.');
      if(action==='job-execute'&&(!jobApproval||input.approved!==true||input.reviewId!==jobApproval.reviewId||Date.parse(jobApproval.expiresAt)<=clock()))return reply('denied','Review the current unexpired one-read approval.');
      if(action==='job-cancel'&&!jobApproval)return reply('ok','No prepared read is waiting.');
      const captured=epoch,capturedOperation=++operation,target=jobTarget?clone(jobTarget):null,approval=jobApproval?clone(jobApproval):null;pending++;pendingKind=action;jobState='pending';jobApproval=null;if(action==='job-execute'){changedReview(true);answer=null;jobResult=null;}
      notice=action==='job-prepare'?'Preparing a one-read review. No adapter request is sent.':action==='job-execute'?'One approved Job Status read is pending. No model request is sent.':'Cancelling the prepared one-read approval.';publish();
      try{
        const response=await request('/api/agents/job-read/'+action.slice(4),action==='job-prepare'?{identity:target.identity}:action==='job-execute'?{approval_id:approval.id,approved:true}:{approval_id:approval.id},action==='job-execute'?40000:12000);if(!current(captured,capturedOperation))return reply('stale');if(!response.ok)throw Error('Read action failed');
        if(action==='job-prepare'){
          const a=own(response.data,'approval');if(!plain(a)||typeof own(a,'approval_id')!=='string'||!/^[a-f0-9]{64}$/.test(a.approval_id)||a.identity!==target.identity||text(a.extension,256,false)===null||a.operation_id!=='software.lab-job.status.read'||text(a.returns,1024,false)===null||!stamp(a.expires_at)||Date.parse(a.expires_at)<=clock()||Date.parse(a.expires_at)>clock()+65000)throw Error('Invalid approval');
          jobApproval={id:a.approval_id,reviewId:'agent-job-review-'+(++reviewSequence),extension:a.extension,identity:a.identity,returns:a.returns,expiresAt:a.expires_at};jobState='prepared';notice='Review this extension, identity and returned data. No adapter read has been sent.';record('job','One-read review prepared','review');
        }else if(action==='job-cancel'){if(own(response.data,'cancelled')!==true)throw Error('Invalid cancellation');jobState='cancelled';notice='Prepared read cancelled. No adapter request was sent.';record('job','Prepared read cancelled','cancelled');}
        else{if(typeof own(response.data,'fresh')!=='boolean'||text(own(response.data,'answer'),4096,false)===null)throw Error('Invalid read result');const state=own(response.data,'extension');if(!plain(state)||state.verified_identity!==approval.identity)throw Error('Changed read identity');if(response.data.fresh&&(response.data.access!=='one_approved_read_no_model_request'||state.stale!==false||own(state.last_check,'status')!=='success'||!plain(state.last_observation)||!plain(state.last_observation.job)))throw Error('Invalid fresh observation');jobResult={answer:response.data.answer,fresh:response.data.fresh,observedAt:stamp(own(state.last_observation,'observed_at'))};jobState=response.data.fresh?'fresh':'stale';notice=response.data.fresh?'One fresh reported job status was accepted by the existing Resource Workspace. No job was started and no model was queried.':'No fresh job status was accepted. Any previous observation is historical.';record('job',response.data.fresh?'Approved reported status received':'No fresh reported status accepted',response.data.fresh?'saved':'stale');}
        return reply('ok',notice);
      }catch(_){if(current(captured,capturedOperation)){jobState='failed';notice='The Job Status action was not confirmed. No read success, job execution or automatic retry is claimed.';record('job','Job Status action not confirmed','failed');}return reply(denied?'denied':!current(captured,capturedOperation)?'stale':'failed',notice);}
      finally{pending--;pendingKind=null;if(!closed)publish();}
    }
    async function dispatch(id,input={}){
      if(!ACTIONS.includes(id)||!plain(input))return reply('denied','Choose an existing AI Agent control.');const action=id.slice('ui.agent.'.length).replace(/^job\./,'job-'),keys=action==='ask'||action==='job-execute'||action.startsWith('sharing.')?['reviewId','approved']:action==='open'?['destination']:[];
      if(!fields(input,keys))return reply('denied','Invalid AI Agent input.');if(!ready())return reply('denied','Open the connected AI Agent page first.');
      if(action==='stop'){
        if(mode!=='saved-context'&&!pending){const result=await sub.actions.dispatch(id,input);publish();return result;}
        if(!pending)return reply('ok','No AI Agent request is pending.');operation++;changedReview();abortRequests();notice='Cancellation requested. Admission stays busy until actual response cleanup finishes.';publish();return reply('ok',notice);
      }
      if(pending||sub?.getSnapshot().busy)return reply('busy','The current request still owns its response and cleanup.');
      if(action==='open'){if(!DESTINATIONS.includes(input.destination))return reply('denied','Choose an existing application page.');const result=await onNavigate(input.destination);return reply(result?.status||'ok',result?.message||'Existing controls opened.');}
      if(action.startsWith('sharing.')){if(mode!=='nearby-ai')return reply('denied','Review sharing for the selected Nearby device.');const result=await sub.actions.dispatch(id,input);publish();return result;}
      if(mode!=='saved-context'&&['refresh','context','ask'].includes(action)){const result=await sub.actions.dispatch(action==='context'?'ui.agent.refresh':id,input);publish();return result;}
      if(action==='refresh'||action==='context')return refresh();if(action==='ask')return ask(input);return jobAction(action,input);
    }
    function activate(){if(closed||active||pending||sub?.getSnapshot().busy)return false;active=true;epoch++;loadNeeded=true;if(mode!=='saved-context')sub.activate();unsubscribe=subscribeState(observe)||null;publish();loadInitial();return true;}
    function deactivate(){if(!active)return;active=false;connected=false;loadNeeded=false;epoch++;operation++;wipePrivate();latestRaw=latestMeta=null;unsubscribe?.();unsubscribe=null;abortRequests();sub?.deactivate();publish();}
    function dispose(){if(closed)return;deactivate();closed=true;wipePrivate();sub?.dispose();signal?.removeEventListener('abort',dispose);}
    sub=Conversation.create({fetch,now,signal,onChange:()=>{if(mode!=='saved-context'&&!closed){if(sub?.getSnapshot().state==='denied'&&!denied)invalidate(true);else publish();}}});
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,getSnapshot:()=>model,
      setTab(value){if(closed||!TABS.includes(value))return false;tab=value;publish();return true;},
      setQuery(value){if(closed||typeof value!=='string')return false;query=clean(value,128);publish();return true;},
      setMode(value){if(!ready()||!MODES.includes(value)||pending||sub.getSnapshot().busy)return false;if(value===mode)return true;changedReview();if(mode!=='saved-context')sub.deactivate();mode=value;if(mode!=='saved-context'){sub.setMode(mode);sub.activate();if(latestRaw)sub.observe(latestRaw,latestMeta);loadNeeded=true;loadInitial();}publish();return true;},
      selectTarget(value){if(mode!=='nearby-ai'||!ready()||pending)return false;const result=sub.selectTarget(value);publish();return result;},
      setSelection(value){const next=selectionValue(value);if(!ready()||!next||pending||mode!=='saved-context')return false;if(JSON.stringify(next)===JSON.stringify(selection))return true;selection=next;changedReview(true);notice='Context selection changed. Refresh saved context before asking.';publish();return true;},
      setQuestion(value){if(!ready()||pending)return false;if(mode!=='saved-context'){const result=sub.setQuestion(value);publish();return result;}if(typeof value!=='string'||bytes(value)>MAX_QUESTION||text(value,MAX_QUESTION)===null){questionRejected=true;changedReview();publish();return false;}if(value!==question||questionRejected){question=value;questionRejected=false;changedReview();publish();}return true;},
      setCloudConsent(value){if(!ready()||pending||mode!=='saved-context'||typeof value!=='boolean'||!profile||!contextCurrent)return false;cloudConsent=value;publish();return true;},
      getPrivateReview(){if(!ready()||pending||sub?.getSnapshot().busy)return null;if(mode!=='saved-context')return sub.getPrivateReview();return freeze({reviewId,selection:clone(selection),profile:profile?{...publicProfile(profile),model:profile.model}:null,context:contextCurrent?clone(context):null,question,cloudConsent});},
      getPrivateConversation(){if(!ready())return null;if(mode!=='saved-context')return sub.getPrivateConversation();return freeze(answer?{...clone(answer),askedQuestion:answer.question}:{question:askedQuestion,askedQuestion,answer:'',answeredAt:null,access:'read_only_saved_snapshot',current:false});},
      getPrivateDraft(){if(!ready())return null;if(mode!=='saved-context'){const conversation=sub.getPrivateConversation();return freeze({question:typeof conversation?.question==='string'?conversation.question:''});}return freeze({question});},
      getPrivateSharingReview(allow){return ready()&&mode==='nearby-ai'&&!pending&&!sub.getSnapshot().busy&&typeof allow==='boolean'?sub.getPrivateSharingReview(allow):null;},
      getPrivateJobReview:jobReview,
      getPrivateJobResult(){return ready()&&jobResult?freeze(clone(jobResult)):null;},
      actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending+(sub?.actions.pending||0);}})});
  }
  return Object.freeze({create,ACTIONS,TABS,MODES,DESTINATIONS});
});
