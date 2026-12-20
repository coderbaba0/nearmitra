(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUINotificationsPage=factory();})(globalThis,()=>{
  'use strict';
  // A presentation over the existing, bounded notification owner. Local read
  // markers never acknowledge a chat message, grant consent or end an operation.
  const TABS=Object.freeze(['all','alerts','activities','workflows','devices','ai','system','updates']);
  const FILTERS=Object.freeze(['all','visible','dismissed']);
  const DESTINATIONS=Object.freeze(['settings','security','devices','chat','audio','camera','ai','tasks','rules','logs','health','mcp']);
  const ACTIONS=Object.freeze(['act','mark.read','mark.all','dismiss','restore','preference','open','refresh'].map(id=>'ui.notifications.'+id));
  const LIMIT=64,CACHE_LIMIT=128;
  const own=(v,k)=>{const d=v&&typeof v==='object'?Object.getOwnPropertyDescriptor(v,k):null;return d&&Object.hasOwn(d,'value')?d.value:undefined;};
  const plain=v=>!!v&&typeof v==='object'&&!Array.isArray(v)&&[Object.prototype,null].includes(Object.getPrototypeOf(v))&&Reflect.ownKeys(v).every(k=>typeof k==='string'&&!['__proto__','prototype','constructor'].includes(k)&&Object.hasOwn(Object.getOwnPropertyDescriptor(v,k),'value'));
  const fields=(v,keys)=>plain(v)&&Reflect.ownKeys(v).length===keys.length&&keys.every(k=>Object.hasOwn(v,k));
  const text=(v,max=128)=>typeof v==='string'?v.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
  const identity=v=>typeof v==='string'&&!!v&&v.length<=128&&text(v,128)===v?v:null;
  const freeze=v=>{if(v&&typeof v==='object'&&!Object.isFrozen(v)){Object.values(v).forEach(freeze);Object.freeze(v);}return v;};
  const result=(status,message='')=>Object.freeze({status,message});
  function list(v,max){if(!Array.isArray(v)||Object.getPrototypeOf(v)!==Array.prototype||v.length>max||Reflect.ownKeys(v).length!==v.length+1)return null;for(let i=0;i<v.length;i++)if(!Object.hasOwn(Object.getOwnPropertyDescriptor(v,String(i))||{},'value'))return null;return v;}
  const tabLabels=Object.freeze({all:'All',alerts:'Alerts',activities:'Activities',workflows:'Workflows',devices:'Devices',ai:'AI',system:'System',updates:'Updates'});
  const actionRows=Object.freeze({open:{id:'open',label:'Open',icon:'arrow-right',kind:'secondary'},review:{id:'review',label:'Review request',icon:'shield-check',kind:'secondary'},answer:{id:'answer',label:'Answer',icon:'call',kind:'primary'},decline:{id:'decline',label:'Decline',icon:'call',kind:'danger'}});
  const kinds=Object.freeze({call:['open','answer','decline'],request:['review'],message:['open'],info:[]});
  function create({notifications,settings,onChange=()=>{},onNavigate=()=>result('denied'),signal,now=Date.now}={}){
    if(!notifications||!['getSnapshot','act','dismiss','restore'].every(key=>typeof notifications[key]==='function')||!settings||typeof settings.getSnapshot!=='function'||typeof settings.actions?.dispatch!=='function'||![onChange,onNavigate,now].every(fn=>typeof fn==='function'))throw TypeError('Existing notification and Settings owners required');
    let active=false,closed=false,denied=false,connected=false,pending=0,epoch=0,sequence=0,notice='',tab='all',query='',filter='all',unreadOnly=false,selectedId=null,model,settingsSource=null,sourceRows=[];
    const cache=new Map(),refs=new Map(),flights=new Set();
    function stamp(){try{const n=Number(now());return Number.isFinite(n)&&Math.abs(n)<=8640000000000000?new Date(n).toISOString():null;}catch(_){return null;}}
    function ownerSnapshot(owner){try{return owner.getSnapshot();}catch(_){return null;}}
    function invalidate(){denied=true;connected=false;epoch++;sourceRows=[];settingsSource=null;cache.clear();refs.clear();selectedId=null;query='';notice='Local access expired. Reopen NearMitra from the trusted launcher.';}
    function acceptSettings(value){
      if(denied||closed)return false;
      if(plain(value)&&(own(value,'state')==='denied'||own(value,'denied')===true)){invalidate();return false;}
      if(!plain(value)){settingsSource=null;return false;}
      const preferences=own(value,'preferences'),enabled=plain(preferences)?own(preferences,'notifications'):undefined;
      settingsSource={active:own(value,'active')===true,connected:own(value,'connected')===true,busy:own(value,'busy')===true,enabled:typeof enabled==='boolean'?enabled:null};return true;
    }
    function normalizeRow(value){
      if(!plain(value))return null;const rawId=identity(own(value,'id')),kind=own(value,'kind'),state=own(value,'state'),count=own(value,'count'),actions=list(own(value,'actions'),8);
      if(!rawId||!Object.hasOwn(kinds,kind)||!['pending','observed','closed'].includes(state)||!Number.isSafeInteger(count)||count<1||count>1000000000||!actions||typeof own(value,'dismissed')!=='boolean')return null;
      if((kind==='call'||kind==='request')&&state==='observed'||kind==='message'&&state==='pending')return null;
      const actionIds=new Set();for(const action of actions)if(plain(action)&&kinds[kind].includes(own(action,'id')))actionIds.add(action.id);
      const title=text(own(value,'title'),128)||(kind==='call'?'Incoming call':kind==='request'?'Incoming media request':kind==='message'?'Incoming message':'Observed notification'),deviceName=text(own(value,'deviceName'),128)||'Reported device';
      // Details are fixed metadata summaries. Never copy a future message body,
      // payload, raw error, private target or supplied executable descriptor.
      const detail=kind==='call'?'Answer or decline through the existing call owner.':kind==='request'?'Review the current request and its consent controls.':kind==='message'?'Incoming saved-message metadata. Open Chat to view the conversation.':'Current-window observation from the existing notification owner.';
      return {rawId,kind,state,count,title,detail,deviceName,category:kind==='call'||kind==='request'?'alerts':'activities',dismissed:value.dismissed,busy:own(value,'busy')===true,actionIds:state==='closed'?[]:[...actionIds],signature:JSON.stringify([kind,deviceName,kind==='message'?'message':title])};
    }
    function acceptNotifications(value){
      if(denied||closed)return false;
      if(plain(value)&&(own(value,'denied')===true||own(value,'state')==='denied')){invalidate();return false;}
      const history=plain(value)?own(value,'history'):undefined,rows=list(history===undefined?own(value,'items'):history,LIMIT);
      if(!plain(value)||typeof own(value,'connected')!=='boolean'||!rows){connected=false;notice='Current-window observations are unavailable. Retained observations may be historical.';return false;}
      const candidates=rows.map(normalizeRow).filter(Boolean),counts=new Map();for(const row of candidates)counts.set(row.rawId,(counts.get(row.rawId)||0)+1);
      sourceRows=[];connected=value.connected;
      for(const row of candidates){if(counts.get(row.rawId)!==1)continue;let known=cache.get(row.rawId);if(!known||known.signature!==row.signature){known={id:'notifications-row-'+(++sequence),signature:row.signature,read:false,count:row.count,observedAt:stamp()};cache.set(row.rawId,known);}else if(row.count>known.count){known.read=false;known.count=row.count;}
        cache.delete(row.rawId);cache.set(row.rawId,known);sourceRows.push({...row,local:known});
      }
      const current=new Set(sourceRows.map(row=>row.rawId));while(cache.size>CACHE_LIMIT){const victim=[...cache.keys()].find(id=>!current.has(id));if(victim===undefined)break;cache.delete(victim);}
      if(notice==='Current-window observations are unavailable. Retained observations may be historical.')notice='';return true;
    }
    function pull(){acceptSettings(ownerSnapshot(settings));if(!denied)acceptNotifications(ownerSnapshot(notifications));}
    function project(){
      refs.clear();const all=[];
      if(active&&!closed&&!denied)for(const row of sourceRows){const busy=row.busy||flights.has(row.local.id),actions=connected&&row.state!=='closed'&&!busy?row.actionIds.map(id=>({...actionRows[id],label:id==='open'&&row.kind==='call'?'Open Calls':id==='open'?'Open Chat':actionRows[id].label})):[];
        const item={id:row.local.id,title:row.title,detail:row.detail,deviceName:row.deviceName,kind:row.kind,category:row.category,state:row.state,count:row.count,read:row.local.read,dismissed:row.dismissed,observedAt:row.local.observedAt,actions,busy};all.push(item);refs.set(item.id,row);
      }
      const rows=all.filter(row=>(tab==='all'||row.category===tab)&&(filter==='all'||filter==='dismissed'&&row.dismissed||filter==='visible'&&!row.dismissed&&row.state!=='closed')&&(!unreadOnly||!row.read)&&(!query||[row.title,row.detail,row.deviceName].some(v=>v.toLowerCase().includes(query.toLowerCase())))),selected=rows.find(row=>row.id===selectedId)||rows[0]||null;
      selectedId=selected?.id||null;const canEdit=active&&!closed&&!denied&&connected&&settingsSource?.active===true&&settingsSource.connected&&typeof settingsSource.enabled==='boolean'&&!settingsSource.busy&&!pending;
      model=freeze({active,connected:active&&connected&&!closed&&!denied,state:denied?'denied':!active||closed||!connected?'offline':'active',busy:pending>0,notice,tab,query,filter,filters:TABS.map(id=>({id,label:tabLabels[id],count:['all','alerts','activities'].includes(id)?id==='all'?all.length:all.filter(row=>row.category===id).length:null,available:['all','alerts','activities'].includes(id)})),unreadOnly,rows,selectedId,selected,preferences:{desktopNotifications:!denied&&settingsSource?settingsSource.enabled:null,canEdit},stats:[{id:'retained',label:'Retained notices',icon:'notifications',value:all.length,detail:'Bounded current-window observations; not a durable inbox'},{id:'unread',label:'Unread locally',icon:'mail',value:all.filter(row=>!row.read).length,detail:'Local presentation markers only; chat read state is unchanged'},{id:'alerts',label:'Pending alerts',icon:'warning',value:all.filter(row=>row.category==='alerts'&&row.state==='pending').length,detail:'Observed calls and media requests, including dismissed notices'},{id:'messages',label:'Message notices',icon:'chat-bubbles',value:all.filter(row=>row.kind==='message').length,detail:'Grouped incoming saved-message metadata; no message bodies'},{id:'dismissed',label:'Dismissed locally',icon:'close',value:all.filter(row=>row.dismissed).length,detail:'Dismissal hides a notice; it never ends an operation'},{id:'source',label:'Event source',icon:'activity',value:active&&connected&&!denied?'Connected':null,detail:'Existing shared desktop feed and notification owner'}],coverage:'Current-window call/request observations and bounded incoming saved-message metadata only. Times are local first-observed times, not source event times. Read and dismissed markers do not acknowledge chat, approve requests or end owners. Device connection events, workflow/AI/system/update notification feeds and a durable universal inbox are not implemented.'});return model;
    }
    function publish(){project();if(!closed)try{onChange(model);}catch(_){}return model;}
    function observeNotifications(value){if(closed||denied)return false;const accepted=acceptNotifications(value);publish();return accepted;}
    function observeSettings(value){if(closed||denied)return false;const accepted=acceptSettings(value);publish();return accepted;}
    function enabled(){return active&&!closed&&!denied&&!signal?.aborted;}
    function currentRow(id){project();return refs.get(id)||null;}
    async function dispatch(id,input={},options={}){
      if(!ACTIONS.includes(id)||!plain(input))return result('denied','Choose an existing notification action.');
      const action=id.slice('ui.notifications.'.length),expected=action==='act'?['id','action']:['mark.read','dismiss','restore'].includes(action)?['id']:action==='preference'?['enabled']:action==='open'?['destination']:[];
      if(!fields(input,expected)||expected.includes('id')&&typeof input.id!=='string'||action==='act'&&!Object.hasOwn(actionRows,input.action)||action==='preference'&&typeof input.enabled!=='boolean'||action==='open'&&!DESTINATIONS.includes(input.destination))return result('denied','Invalid notification action input.');
      if(!enabled())return result('denied','Open Notifications through the trusted desktop launcher.');const actionSignal=own(options,'signal');if(actionSignal?.aborted)return result('aborted');pull();project();if(denied)return result('denied',notice);
      if(action==='refresh'){notice='Existing cached observations refreshed. No scan, provider call or notification history fetch was performed.';publish();return result('ok',notice);}
      if(action==='mark.all'){for(const row of sourceRows)row.local.read=true;notice='All retained notices marked read locally. Chat read state and current requests are unchanged.';publish();return result('ok',notice);}
      if(action==='open'){if(!connected)return result('denied','Connect to the desktop runtime.');try{const value=await onNavigate(input.destination);return outcome(value,'Existing controls opened.');}catch(_){return result('failed','Existing controls could not be opened.');}}
      if(action==='preference'){
        if(pending||settingsSource?.busy)return result('busy','The existing Settings owner is still completing its request.');
        if(!model.preferences.canEdit)return result('denied','Connect to the existing Settings owner before changing desktop notifications.');const captured=epoch;pending++;publish();
        try{const value=await settings.actions.dispatch('ui.settings.notifications',{enabled:input.enabled},{signal:actionSignal||signal});if(denied)return result('denied',notice);if(value?.status==='denied'||ownerSnapshot(settings)?.state==='denied'){invalidate();return result('denied',notice);}if(closed||!active||captured!==epoch)return result('stale','The existing Settings owner completed after this view changed. No automatic retry was sent.');acceptSettings(ownerSnapshot(settings));if(actionSignal?.aborted){notice='The saved notification preference is unconfirmed. No automatic retry was sent.';return result('aborted',notice);}const reply=outcome(value);notice=reply.status==='ok'?'Desktop notification preference accepted by the existing Settings owner.':reply.status==='stale'||reply.status==='conflict'?'The preference changed. Inspect its current value before trying again.':'The notification preference outcome or saved state is unconfirmed. No automatic retry was sent.';return result(reply.status,notice);
        }catch(error){if(error?.name==='LocalAccessError'){invalidate();return result('denied',notice);}if(!closed&&active&&captured===epoch)notice='The notification preference outcome or saved state is unconfirmed. No automatic retry was sent.';return result(closed||!active||captured!==epoch?'stale':'uncertain',notice);}finally{pending--;if(!closed)publish();else project();}
      }
      const row=currentRow(input.id);if(!row)return result('stale','That notification is no longer retained.');
      if(action==='mark.read'){row.local.read=true;publish();return result('ok','Marked read locally. Chat read state is unchanged.');}
      if(action==='dismiss'||action==='restore'){
        if(action==='restore'&&row.state==='closed')return result('stale','That operation is closed; its notification cannot be restored.');try{const accepted=notifications[action](row.rawId);if(accepted!==true)return result('stale','That notification changed.');acceptNotifications(ownerSnapshot(notifications));notice=action==='dismiss'?'Notice dismissed locally. Its operation, request and chat state are unchanged.':'Retained notice restored locally. No operation was started.';publish();return result('ok',notice);}catch(_){return result('failed','The existing notification owner could not change this local notice.');}
      }
      if(!connected||row.state==='closed'||!row.actionIds.includes(input.action))return result('stale','That notification action is no longer available.');if(row.busy||flights.has(input.id))return result('busy','That notification action is still pending.');
      // The global owner can navigate to Audio/Chat/consent synchronously. Keep
      // this row pending without locking that trusted navigation or its cleanup.
      flights.add(input.id);publish();try{const value=await notifications.act(row.rawId,input.action);if(denied)return result('denied',notice);if(!closed){pull();if(denied)return result('denied',notice);const current=cache.get(row.rawId);if(value?.status==='ok'&&current===row.local)current.read=true;}return outcome(value,'Existing notification action completed.');}catch(_){return result('failed','The existing notification action did not complete.');}finally{flights.delete(input.id);if(!closed)publish();else project();}
    }
    function outcome(value,ok=''){const status=own(value,'status');return result(['ok','failed','denied','stale','conflict','aborted','uncertain','busy','planned'].includes(status)?status:'uncertain',status==='ok'?ok:status==='aborted'?'The existing action was interrupted; no automatic retry was sent.':'The existing owner did not confirm this action.');}
    function activate(){if(active||closed||denied||pending||signal?.aborted)return false;active=true;epoch++;pull();publish();return true;}
    function deactivate(){if(!active)return;active=false;epoch++;notice='';publish();}
    function dispose(){if(closed)return;active=false;closed=true;connected=false;epoch++;cache.clear();refs.clear();sourceRows=[];settingsSource=null;selectedId=null;query='';signal?.removeEventListener('abort',dispose);project();}
    function setEnum(name,value,choices){if(closed||denied||!choices.includes(value))return false;if(name==='tab')tab=value;else filter=value;publish();return true;}
    project();signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,observeNotifications,observeSettings,getSnapshot:()=>model,setTab:v=>setEnum('tab',v,TABS),setFilter:v=>setEnum('filter',v,FILTERS),setQuery(value){if(closed||denied||typeof value!=='string'||value.length>128||text(value,128)!==value)return false;query=value;publish();return true;},setSelection(id){if(closed||denied||typeof id!=='string'||!model.rows.some(row=>row.id===id))return false;selectedId=id;publish();return true;},setUnreadOnly(value){if(closed||denied||typeof value!=='boolean')return false;unreadOnly=value;publish();return true;},actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending;}})});
  }
  return Object.freeze({create,ACTIONS,TABS,FILTERS,DESTINATIONS,LIMIT,CACHE_LIMIT});
});
