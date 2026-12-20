(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUIMCPController=factory();})(globalThis,()=>{
  'use strict';
  // Existing Agent Connections API only. A selected path/setup stays private to
  // the explicit trusted controls; there is no server registry or process owner.
  const MAX_BODY=256*1024,MAX_PATH=2048;
  const TABS=Object.freeze(['overview','servers','sdks','docs','examples','integrations']);
  const STEPS=Object.freeze(['select','setup','test','tools','verify']);
  const CLIENTS=Object.freeze(['codex','gemini','json']);
  const DESTINATIONS=Object.freeze(['resources','extensions','protocols']);
  const ACTIONS=Object.freeze(['refresh','pick','test','open'].map(id=>'ui.mcp.'+id));
  const CHECK_NAMES=Object.freeze(['initialize','tools/list','get_windows_resource_workspace']);
  const own=(value,key)=>{const d=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
  function plain(value){return !!value&&typeof value==='object'&&!Array.isArray(value)&&[Object.prototype,null].includes(Object.getPrototypeOf(value))&&Reflect.ownKeys(value).every(key=>typeof key==='string'&&!['__proto__','prototype','constructor'].includes(key)&&Object.hasOwn(Object.getOwnPropertyDescriptor(value,key),'value'));}
  function array(value,max){if(!Array.isArray(value)||Object.getPrototypeOf(value)!==Array.prototype||value.length>max||Reflect.ownKeys(value).length!==value.length+1)return null;for(let i=0;i<value.length;i++)if(!Object.hasOwn(Object.getOwnPropertyDescriptor(value,String(i))||{},'value'))return null;return value;}
  const fields=(value,keys)=>plain(value)&&Reflect.ownKeys(value).length===keys.length&&keys.every(key=>Object.hasOwn(value,key));
  const bytes=value=>new TextEncoder().encode(value).length;
  const clean=(value,max=128)=>typeof value==='string'?value.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
  const clone=value=>JSON.parse(JSON.stringify(value));
  const freeze=value=>{if(value&&typeof value==='object'&&!Object.isFrozen(value)){Object.values(value).forEach(freeze);Object.freeze(value);}return value;};
  const reply=(status,message='')=>Object.freeze({status,message});
  function pathValue(value){return typeof value==='string'&&bytes(value)<=MAX_PATH&&!/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/.test(value)&&bytes(JSON.stringify({path:value}))<=4096;}
  function executableShape(value){return pathValue(value)&&/^[a-z]:[\\/]/i.test(value)&&!value.startsWith('\\\\')&&/(?:^|[\\/])NearMitra-MCP\.exe$/i.test(value);}
  function formatSetup(path,client){
    if(!executableShape(path)||!CLIENTS.includes(client))return '';
    // Preserve the existing Agent Connections PowerShell literal escaping.
    const quoted="'"+path.replaceAll("'","''")+"'";
    if(client==='codex')return 'codex mcp add nearmitra -- '+quoted+'\n\ncodex mcp list';
    if(client==='gemini')return 'gemini mcp add --scope user --transport stdio nearmitra '+quoted+'\n\ngemini mcp list';
    return JSON.stringify({mcpServers:{nearmitra:{command:path,args:[]}}},null,2);
  }
  const TOOLS=freeze([
    {id:'windows-capabilities',name:'list_windows_capabilities',icon:'devices',description:'Read-only local audio and configured loopback Ollama metadata. No capture, inference or resource grant.',access:'read_only',arguments:{},effect:'local_metadata',metadataException:true},
    {id:'windows-audio',name:'get_windows_audio_activity',icon:'audio',description:'Saved current-user desktop audio activity through protected local IPC. Does not start capture or playback.',access:'read_only',arguments:{},effect:'saved_snapshot',metadataException:false},
    {id:'windows-workspace',name:'get_windows_resource_workspace',icon:'resources',description:'Saved Resource Workspace through the existing same-user runtime. No fresh sensor or provider read.',access:'read_only',arguments:{},effect:'saved_snapshot',metadataException:false},
    {id:'windows-replay',name:'get_windows_replay_result',icon:'play',description:'Saved accepted replay result and its declared provenance. Does not start replay or a device operation.',access:'read_only',arguments:{},effect:'saved_snapshot',metadataException:false}
  ]);
  const SDKS=freeze([
    {id:'go',name:'Go SDK',language:'Go',status:'reserved',phase:'P9',implemented:false},
    {id:'python',name:'Python SDK',language:'Python',status:'reserved',phase:'P9',implemented:false},
    {id:'android',name:'Android SDK',language:'Android',status:'reserved',phase:'P9',implemented:false}
  ]);
  function checkDetail(name,status){
    if(status==='not_run')return 'This stage was not run.';
    if(name==='initialize')return status==='passed'?'The selected process completed initialization and reported the expected server name. This is not binary authentication.':'The selected local executable did not complete the required initialization.';
    if(name==='tools/list')return status==='passed'?'The process listed tools including the existing Resource Workspace tool; exact four-tool or binary identity verification is separate.':'The tool list or required Resource Workspace tool was not confirmed.';
    return status==='passed'?'A usable saved same-user desktop Workspace snapshot was returned. No provider read was requested.':'A usable saved desktop Workspace snapshot was not confirmed.';
  }
  function emptyChecks(){return CHECK_NAMES.map(name=>({name,status:'not_run',detail:checkDetail(name,'not_run')}));}
  function create({fetch=globalThis.fetch,subscribeState,onChange=()=>{},onNavigate=()=>{},signal,now=Date.now}={}){
    if(typeof fetch!=='function'||typeof subscribeState!=='function'||typeof onChange!=='function'||typeof onNavigate!=='function'||typeof now!=='function')throw TypeError('Existing authenticated fetch, parent state and navigation ports are required');
    let active=false,closed=false,connected=false,denied=false,epoch=0,pending=0,unsubscribe=null,loadNeeded=false,seeded=false,settingsCurrent=false,notice='',tab='overview',step='select',client='codex',query='',path='',source='default',pathAvailable=null,selectionSequence=0,selectionId='mcp-selection-0',lastTest=null,historical=false,checks=emptyChecks(),model;
    const requests=new Set();let knownListed=new Set(),inputRejected=false;
    const clock=()=>{const value=Number(now());return Number.isFinite(value)?value:Date.now();};
    const stamp=value=>typeof value==='string'&&value.length<=64&&/^\d{4}-\d\d-\d\dT/.test(value)&&Number.isFinite(Date.parse(value))&&Date.parse(value)>0&&Date.parse(value)<=clock()?value:null;
    const current=captured=>active&&!closed&&connected&&!denied&&captured===epoch;
    function changeSelection(){selectionId='mcp-selection-'+(++selectionSequence);historical=!!lastTest;}
    function project(){
      const shapeValid=!inputRejected&&executableShape(path),testCurrent=!!lastTest&&lastTest.selectionId===selectionId&&!historical&&active&&connected&&!denied;
      model=freeze({active,connected:connected&&!denied,state:denied?'denied':connected?'active':'offline',busy:pending>0,notice,tab,step,client,query,selectionId,settingsCurrent,
        selected:{id:selectionId,filename:path?'NearMitra-MCP.exe':null,hasPath:!!path,shapeValid,pathAvailable,source},
        tools:TOOLS.map(tool=>({...clone(tool),listed:testCurrent&&knownListed.has(tool.name)})),sdks:clone(SDKS),checks:clone(checks),
        lastTest:lastTest?{...lastTest,current:testCurrent}:null,clientVerified:false,
        stats:[{id:'targets',label:'Selected local target',icon:'mcp',value:path?1:0,detail:'A setup target, not a running server registry'},
          {id:'tools',label:'Shipped tool contract',icon:'resources',value:TOOLS.length,detail:'Four existing read-only tools; selected-file verification remains separate'},
          {id:'sdks',label:'Public SDKs implemented',icon:'mcp',value:0,detail:'Go, Python and Android are reserved for P9'},
          {id:'local-test',label:'Current selected-file test',icon:'check',value:testCurrent&&lastTest.passed?1:null,detail:'Point-in-time local diagnostic only; actual external client verification NOT RUN'}],
        coverage:'Existing Agent Connections setup, explicit trusted local executable test and four read-only shipped tool contracts. No managed server CRUD, automatic client configuration, new tools or public SDK implementation.'});return model;
    }
    function publish(){project();if(!closed)onChange(model);return model;}
    function abortRequests(){for(const request of requests)request.abort();}
    function invalidate(access=false){if(access)loadNeeded=false;connected=false;denied=denied||access;settingsCurrent=false;epoch++;changeSelection();notice=access?'Local access expired. Reopen the desktop application.':'Desktop state is unavailable. Prior local test results are historical.';abortRequests();publish();}
    async function request(route,body){
      const controller=new AbortController();requests.add(controller);if(signal?.aborted)controller.abort();let reader,complete=false;
      try{
        if(controller.signal.aborted)throw Error('Cancelled');
        const init={method:body===undefined?'GET':'POST',signal:controller.signal,credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:{Accept:'application/json'}};
        if(body!==undefined){init.headers['Content-Type']='application/json';init.headers['X-NearMitra-Workspace']='user-action';init.body=JSON.stringify(body);}
        const response=await fetch(route,init);
        if(controller.signal.aborted){await response?.body?.cancel?.();throw Error('Cancelled');}
        if([401,403].includes(response?.status)){await response?.body?.cancel?.();invalidate(true);throw Error('Denied');}
        if(!response?.ok){await response?.body?.cancel?.();return {ok:false,status:response?.status,data:null};}
        if(!(response.headers?.get('content-type')||'').toLowerCase().startsWith('application/json')){await response.body?.cancel?.();throw Error('Invalid response type');}
        reader=response.body?.getReader?.();if(!reader)throw Error('Missing bounded response');
        let size=0,text='';const decoder=new TextDecoder('utf-8',{fatal:true});
        for(;;){const part=await reader.read();if(part.done){complete=true;break;}size+=part.value.byteLength;if(size>MAX_BODY)throw Error('Metadata limit');text+=decoder.decode(part.value,{stream:true});}
        text+=decoder.decode();if(controller.signal.aborted)throw Error('Cancelled');const data=JSON.parse(text);if(!plain(data))throw Error('Invalid metadata');return {ok:true,status:response.status,data};
      }catch(error){if(error?.name==='LocalAccessError')invalidate(true);throw error;}
      finally{if(reader){if(!complete)try{await reader.cancel();}catch(_){}reader.releaseLock();}requests.delete(controller);}
    }
    function loadInitial(){if(!loadNeeded||!active||!connected||closed||denied||pending)return;loadNeeded=false;void refresh();}
    async function refresh(){
      const captured=epoch;pending++;publish();
      try{
        const response=await request('/api/agents/settings');if(!current(captured))return reply('stale');const value=response.data;
        if(!response.ok||own(value,'version')!==1||!pathValue(own(value,'mcp_path'))||typeof own(value,'path_available')!=='boolean')throw Error('Invalid settings');
        // Discard profile, provider/token metadata and backend prose completely.
        if(!seeded&&source==='default'&&!path){path=value.mcp_path;pathAvailable=value.path_available;changeSelection();}
        else if(path===value.mcp_path)pathAvailable=value.path_available;
        seeded=true;settingsCurrent=true;notice='Saved local setup metadata refreshed. No executable, picker, tool or model was started.';return reply('ok',notice);
      }catch(_){if(current(captured)){settingsCurrent=false;historical=!!lastTest;notice='Local setup metadata could not be refreshed. The private selection is retained; no process or client change was requested.';}return reply(denied?'denied':'failed',notice);}
      finally{pending--;if(!closed){publish();loadInitial();}}
    }
    function observe(raw,meta={}){if(!active||closed)return;if(own(meta,'denied')===true)return invalidate(true);if(denied)return;if(own(meta,'connected')!==true||!plain(raw))return invalidate();connected=true;publish();loadInitial();}
    function normalizeTest(value,capturedSelection){
      if(!plain(value)||typeof own(value,'local_test_passed')!=='boolean'||own(value,'actual_client_verified')!==false||typeof own(value,'desktop_available')!=='boolean'||!stamp(own(value,'observed_at')))return null;
      const records=array(own(value,'checks'),3);if(!records||records.length!==3)return null;
      const next=[];let stopped=false,failed=false;
      for(let i=0;i<3;i++){const item=records[i],status=own(item,'status');if(!plain(item)||own(item,'name')!==CHECK_NAMES[i]||!['passed','failed','not_run'].includes(status)||stopped&&status!=='not_run'||!stopped&&status==='not_run')return null;if(status==='failed'){stopped=true;failed=true;}next.push({name:CHECK_NAMES[i],status,detail:checkDetail(CHECK_NAMES[i],status)});}
      const passed=value.local_test_passed;if(passed?(failed||next.some(c=>c.status!=='passed')||!value.desktop_available):!failed)return null;
      const names=own(value,'tools')===undefined?[]:array(value.tools,128);if(!names||!names.every(name=>typeof name==='string'&&bytes(name)<=128))return null;
      const known=new Set(names.filter(name=>TOOLS.some(tool=>tool.name===name))),unexpected=names.filter(name=>!TOOLS.some(tool=>tool.name===name)).length;
      if(passed&&!known.has('get_windows_resource_workspace'))return null;
      return {checks:next,known,lastTest:{passed,desktopAvailable:value.desktop_available,observedAt:value.observed_at,selectionId:capturedSelection,knownToolCount:known.size,unexpectedToolCount:unexpected}};
    }
    async function dispatch(id,input={}){
      if(!ACTIONS.includes(id)||!plain(input))return reply('denied','Choose an existing MCP setup action.');
      const action=id.slice('ui.mcp.'.length),keys=action==='test'?['selectionId','approved']:action==='open'?['destination']:[];
      if(!fields(input,keys))return reply('denied','Invalid MCP setup input.');
      if(closed||!active||!connected||denied)return reply('denied','Open the connected desktop MCP and SDK page first.');
      if(pending)return reply('busy','The existing picker or local test still owns its response.');
      if(action==='open'){if(!DESTINATIONS.includes(input.destination))return reply('denied','Choose an existing control.');const result=await onNavigate(input.destination);return reply(result?.status||'ok',result?.message||'Existing controls opened.');}
      if(action==='refresh')return refresh();
      if(action==='test'&&(inputRejected||!executableShape(path)||input.selectionId!==selectionId||input.approved!==true))return reply('denied','Review and explicitly trust the exact current local executable before testing.');
      const captured=epoch,capturedSelection=selectionId,capturedPath=path;pending++;publish();
      try{
        const response=await request(action==='pick'?'/api/agents/pick-mcp':'/api/agents/test-mcp',action==='pick'?{}:{path:capturedPath});
        if(!current(captured)||selectionId!==capturedSelection)return reply('stale','The setup context changed; no late result was applied.');
        if(!response.ok)throw Error('Action failed');
        if(action==='pick'){
          const next=own(response.data,'path');if(!pathValue(next)||next&&!executableShape(next))throw Error('Invalid picked path');
          if(next){path=next;inputRejected=false;source='picker';pathAvailable=true;seeded=true;changeSelection();notice='Local executable selected. File checks do not authenticate its signature or provenance; test only a build you trust.';}
          else notice='Executable selection was cancelled. The previous private selection is unchanged.';
          return reply('ok',notice);
        }
        const normalized=normalizeTest(response.data,capturedSelection);if(!normalized)throw Error('Invalid diagnostic result');checks=normalized.checks;knownListed=normalized.known;lastTest=normalized.lastTest;historical=false;
        notice=lastTest.passed?'Local initialize, required-tool listing and saved Workspace check passed. Actual external client verification remains NOT RUN.':'The local diagnostic did not pass all stages. A failed Workspace check is not a successful connection.';
        if(lastTest.unexpectedToolCount)notice+=' Additional reported tool names were not adopted into the shipped four-tool contract.';
        return reply(lastTest.passed?'ok':'failed',notice);
      }catch(_){if(current(captured)){if(action==='test')historical=!!lastTest;notice=action==='pick'?'Executable selection was not confirmed. The prior private selection is retained; a native dialog may still require the user to close it.':'The local MCP diagnostic was not confirmed. No retry, external client verification or process-running status is claimed.';}return reply(denied?'denied':!current(captured)?'stale':'failed',notice);}
      finally{pending--;if(!closed)publish();}
    }
    function activate(){if(closed||active||pending)return false;active=true;epoch++;loadNeeded=true;unsubscribe=subscribeState(observe)||null;publish();loadInitial();return true;}
    function deactivate(){if(!active)return;active=false;connected=false;settingsCurrent=false;loadNeeded=false;epoch++;changeSelection();unsubscribe?.();unsubscribe=null;abortRequests();publish();}
    function dispose(){if(closed)return;deactivate();closed=true;abortRequests();signal?.removeEventListener('abort',dispose);path='';}
    function set(name,value,allowed){if(closed||!allowed.includes(value)||name==='client'&&pending)return false;if(name==='tab')tab=value;else if(name==='step')step=value;else client=value;publish();return true;}
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,getSnapshot:()=>model,
      setTab:value=>set('tab',value,TABS),setStep:value=>set('step',value,STEPS),setClient:value=>set('client',value,CLIENTS),
      setQuery(value){if(closed||typeof value!=='string')return false;query=clean(value,128);publish();return true;},
      setPath(value){if(closed||!active||!connected||denied||pending||typeof value!=='string')return false;if(!pathValue(value)){inputRejected=true;changeSelection();notice='Executable input exceeded the supported review bounds or contained control characters. Re-enter the complete local path before testing.';publish();return false;}if(value===path&&!inputRejected)return true;path=value;inputRejected=false;source='manual';pathAvailable=null;seeded=true;changeSelection();notice='Private local target changed. Review this exact executable before any test.';publish();return true;},
      getPrivateSetup(){return active&&!closed&&connected&&!denied&&!pending?Object.freeze({path,client,setup:inputRejected?'':formatSetup(path,client)}):null;},
      getTestReview(){return active&&!closed&&connected&&!denied&&!pending&&!inputRejected&&executableShape(path)?Object.freeze({selectionId,path,filename:'NearMitra-MCP.exe'}):null;},
      actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending;}})});
  }
  return Object.freeze({create,ACTIONS,TABS,STEPS,CLIENTS,DESTINATIONS,TOOLS,SDKS,formatSetup});
});
