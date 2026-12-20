(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../assets/icons/registry.js'),require('../framework/lifecycle/scope.js').Scope,require('../framework/schema/contracts.js'),require('./activity-visual.js'));else root.NearMitraUINotificationCenter=factory(root.NearMitraUIComponents,root.NearMitraUIIcons,root.NearMitraUIScope.Scope,root.NearMitraUISchema,root.NearMitraUIActivityVisual);})(globalThis,(C,I,Scope,S,Activity)=>{
 'use strict';
 const LIMIT=20,VISIBLE=3;
 const glyphs=Object.freeze({call:'call',message:'chat-bubbles',request:'shield-check',info:'info'});
 const actionOrder=Object.freeze({decline:0,review:1,open:2,answer:3});
 const actions=Object.freeze({open:{label:'Open',icon:'chevron-right',kind:'secondary'},review:{label:'Review request',icon:'shield-check',kind:'secondary'},answer:{label:'Answer',icon:'call',kind:'primary'},decline:{label:'Decline',icon:'close',kind:'secondary'}});
 const allowed=Object.freeze({call:['open','review','answer','decline'],message:['open'],request:['review','decline'],info:['open','review']});
 const clean=(v,max=160)=>typeof v==='string'?v.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
 const validID=v=>typeof v==='string'&&/^[a-zA-Z0-9][a-zA-Z0-9:._-]{0,127}$/.test(v);
 function project(input){
  let value;try{value=S.data(input||{});}catch(_){value={};}
  if(!value||typeof value!=='object'||Array.isArray(value))value={};
  const rows=[],seen=new Set();
  for(const item of (Array.isArray(value.items)?value.items:[]).slice(0,256)){
   if(!item||!validID(item.id)||seen.has(item.id)||item.state==='closed')continue;
   const kind=typeof item.kind==='string'&&Object.hasOwn(glyphs,item.kind)?item.kind:'info',state=item.state==='pending'?'pending':'observed',commands=[],used=new Set();
   for(const entry of (Array.isArray(item.actions)?item.actions:[]).slice(0,8)){
    if(!entry||typeof entry.id!=='string'||!Object.hasOwn(actions,entry.id)||used.has(entry.id)||!allowed[kind].includes(entry.id)||state!=='pending'&&['answer','decline'].includes(entry.id))continue;
    used.add(entry.id);commands.push({id:entry.id,label:clean(entry.label,48)||actions[entry.id].label});
   }
   commands.sort((a,b)=>actionOrder[a.id]-actionOrder[b.id]);seen.add(item.id);
   rows.push({id:item.id,kind,state,title:clean(item.title,100)||({call:'Incoming call',message:'New message',request:'Permission request',info:'Activity'})[kind],detail:clean(item.detail,240),deviceName:clean(item.deviceName,96),count:Number.isSafeInteger(item.count)&&item.count>0?Math.min(item.count,999):1,actions:commands});
  }
  // Source order stays stable within each priority. A request cannot be pushed
  // behind a burst of ordinary informational messages.
  const priority=item=>item.state==='pending'&&item.kind==='call'?0:item.state==='pending'&&item.kind==='request'?1:2;
  rows.sort((a,b)=>priority(a)-priority(b));return {connected:value.connected===true,items:rows.slice(0,LIMIT)};
 }
 let sequence=0;
 function mount(document,parent,parentScope,{onAction,onDismiss=()=>{},onError=()=>{}}={}){
  if(!parent?.append||parentScope?.closed)throw TypeError('A live notification host is required');
  const scope=new Scope(),element=C.element(document,'section','nm-notification-center'),heading=C.element(document,'h2','nm-notification-heading','Activity'),summary=C.element(document,'div','nm-notification-summary'),list=C.element(document,'div','nm-notification-stack'),live=C.element(document,'div','nm-sr-only');
  const unique='nm-notifications-'+(++sequence),rows=new Map(),dismissed=new Set();let current=project(),expanded=false,disposed=false,actionOwner=null;
  heading.id=unique+'-title';element.setAttribute('aria-labelledby',heading.id);element.setAttribute('aria-label','Recent activity notifications');element.setAttribute('role','region');
  live.setAttribute('aria-live','polite');live.setAttribute('aria-atomic','true');list.id=unique+'-list';
  const more=C.button(document,'Show all',scope,()=>{expanded=!expanded;render();});more.classList.add('nm-notification-more');more.setAttribute('aria-controls',list.id);more.setAttribute('aria-expanded','false');summary.append(heading,more);element.append(summary,list);parent.append(element,live);
  function remove(id){const row=rows.get(id);if(!row)return;rows.delete(id);row.scope.dispose();row.node.remove();}
  function dismiss(id){if(disposed||scope.closed||!rows.has(id))return false;dismissed.add(id);const hadFocus=rows.get(id).node.contains(document.activeElement);render();try{Promise.resolve(onDismiss(id)).catch(()=>reportDismissFailure());}catch(_){reportDismissFailure();}if(hadFocus){const next=Array.from(element.querySelectorAll('button')).find(node=>!node.disabled&&node.getClientRects().length);next?.focus();}return true;}
  function reportDismissFailure(){if(disposed||scope.closed)return;try{onError('The notification could not be dismissed from the activity list.');}catch(_){}}
  function enabled(row,action){return current.connected&&typeof onAction==='function'&&actionOwner===null&&row.value.actions.some(item=>item.id===action.id);}
  function refresh(row){for(const item of row.commands.values()){item.node.disabled=!enabled(row,item.value);item.node.setAttribute('aria-busy',String(actionOwner===row.value.id));item.node.title=!current.connected?'Connect to review this notification.':item.value.label;}}
  function createRow(value){
   const rowScope=new Scope(),node=C.element(document,'article','nm-notification-card'),icon=C.element(document,'span','nm-notification-symbol'),content=C.element(document,'div','nm-notification-content'),top=C.element(document,'div','nm-notification-top'),title=C.element(document,'h3','nm-notification-title'),count=C.element(document,'span','nm-notification-count'),device=C.element(document,'p','nm-notification-device'),detail=C.element(document,'p','nm-notification-detail'),toolbar=C.element(document,'div','nm-notification-actions'),error=C.element(document,'p','nm-notification-error');
   const row={scope:rowScope,node,icon,activity:null,iconName:null,title,count,device,detail,toolbar,error,commands:new Map(),value,pending:false};
   title.id=unique+'-item-'+(rows.size+1)+'-'+(++sequence);node.setAttribute('aria-labelledby',title.id);node.setAttribute('role','group');top.append(title,count);content.append(top,device,detail,toolbar,error);node.append(icon,content);
   const close=C.iconButton(document,'Dismiss notification','close',rowScope,()=>dismiss(row.value.id));close.classList.add('nm-notification-dismiss');node.append(close);row.close=close;error.hidden=true;error.setAttribute('role','status');
   rowScope.listen(node,'keydown',event=>{if(event.key==='Escape'&&node.contains(document.activeElement)){event.preventDefault();event.stopPropagation();dismiss(row.value.id);}});
   list.append(node);rows.set(value.id,row);return row;
  }
  function updateRow(row,value){
   row.value=value;row.node.dataset.noticeId=value.id;row.node.dataset.kind=value.kind;row.node.dataset.state=value.state;
   if(row.iconName!==value.kind){row.icon.querySelector('.nm-icon')?.remove();row.icon.append(I.create(document,glyphs[value.kind],{size:24}));row.iconName=value.kind;}if(value.kind==='call'&&value.state==='pending'){if(!row.activity){row.activity=Activity.mount(document,row.icon,row.scope,{variant:'call'});row.activity.element.setAttribute('aria-hidden','true');}row.activity.update({state:'ringing',label:'Incoming call'});}else if(row.activity){row.activity.update({state:'idle'});row.activity.dispose();row.activity=null;}row.title.textContent=value.title;row.device.textContent=value.deviceName;row.device.hidden=!value.deviceName;row.detail.textContent=value.detail;row.detail.hidden=!value.detail;row.count.textContent=value.count>99?'99+':String(value.count);row.count.hidden=value.count<=1;
   row.close.title=value.state==='pending'?'Dismiss this notification; the request stays pending.':'Dismiss notification';row.close.setAttribute('aria-description',value.state==='pending'?'This hides the notification; it does not decline or approve the request.':'Hide this notification from the current stack.');
   const wanted=new Set(value.actions.map(action=>action.id));for(const [id,item]of row.commands)if(!wanted.has(id)){item.scope.dispose();item.node.remove();row.commands.delete(id);}
   for(const action of value.actions){let item=row.commands.get(action.id);if(!item){const actionScope=new Scope(),definition=actions[action.id];let button;button=C.button(document,action.label,actionScope,async()=>{
      const captured=row.value;if(scope.closed||rowScopeClosed(row)||rows.get(captured.id)!==row||button.disabled||!enabled(row,action))return;
      actionOwner=captured.id;row.pending=true;row.error.hidden=true;for(const other of rows.values())refresh(other);
      try{const result=await onAction(captured.id,action.id);if(!scope.closed&&rows.get(captured.id)===row&&result?.status&&!['ok','aborted'].includes(result.status)){row.error.textContent=result.status==='stale'?'This request changed. Review the latest notification.':result.status==='busy'?'Finish the current operation, then review this request.':'This action could not be completed. Open the related page to review it.';row.error.hidden=false;}}
      catch(_){if(!scope.closed&&rows.get(captured.id)===row){row.error.textContent='This action could not be completed. Open the related page to review it.';row.error.hidden=false;}}
      finally{row.pending=false;if(actionOwner===captured.id)actionOwner=null;if(!scope.closed)for(const other of rows.values())refresh(other);}
     },{kind:definition.kind,icon:definition.icon});button.dataset.noticeAction=action.id;row.scope.own(()=>actionScope.dispose());item={scope:actionScope,node:button,value:action};row.commands.set(action.id,item);}item.value=action;C.setButtonLabel(item.node,action.label);const reference=row.toolbar.children[value.actions.indexOf(action)];if(reference!==item.node){if(reference)row.toolbar.insertBefore(item.node,reference);else row.toolbar.append(item.node);}}
   row.toolbar.hidden=value.actions.length===0;refresh(row);
  }
  function rowScopeClosed(row){return row.scope.closed;}
  function render(){
   if(disposed||scope.closed)return;const values=current.items.filter(item=>!dismissed.has(item.id)),visible=expanded?values:values.slice(0,VISIBLE),wanted=new Set(visible.map(item=>item.id));
   for(const id of [...rows.keys()])if(!wanted.has(id))remove(id);for(const [index,value]of visible.entries()){const row=rows.get(value.id)||createRow(value);updateRow(row,value);const reference=list.children[index];if(reference!==row.node){if(reference)list.insertBefore(row.node,reference);else list.append(row.node);}}
   element.hidden=values.length===0;element.dataset.connected=String(current.connected);element.dataset.expanded=String(expanded);more.hidden=values.length<=VISIBLE;more.setAttribute('aria-expanded',String(expanded));C.setButtonLabel(more,expanded?'Show fewer':'Show all ('+values.length+')');
  }
  function update(input){if(disposed||scope.closed)return;const next=project(input),prior=new Set(current.items.map(item=>item.id)),ids=new Set(next.items.map(item=>item.id));for(const id of dismissed)if(!ids.has(id))dismissed.delete(id);const fresh=next.items.filter(item=>!prior.has(item.id)&&!dismissed.has(item.id));current=next;render();if(!current.items.length)live.textContent='';else if(fresh.length){const value=fresh[0];live.textContent=value.title+(value.deviceName?' from '+value.deviceName:'')+(fresh.length>1?'. '+(fresh.length-1)+' more notifications.':'');}}
  function visibility(){element.dataset.paused=String(document.visibilityState==='hidden');}
  scope.listen(document,'visibilitychange',visibility);visibility();scope.own(()=>{disposed=true;for(const id of [...rows.keys()])remove(id);dismissed.clear();element.remove();live.remove();});parentScope?.own(()=>scope.dispose());render();
  return Object.freeze({element,update,dismiss,setExpanded(value){if(disposed)return false;expanded=value===true;render();return true;},getSnapshot:()=>({connected:current.connected,count:current.items.filter(item=>!dismissed.has(item.id)).length,expanded,actionPending:actionOwner!==null,visible:Array.from(list.children,node=>node.dataset.noticeId)}),dispose:()=>scope.dispose()});
 }
 return Object.freeze({mount,project,LIMIT,VISIBLE});
});
