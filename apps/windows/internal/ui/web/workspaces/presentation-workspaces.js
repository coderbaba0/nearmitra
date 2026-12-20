(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../framework/schema/contracts.js'),require('../layouts/home-layout.js'));else root.NearMitraUIPresentationWorkspaces=factory(root.NearMitraUISchema,root.NearMitraUIHomeLayout);})(globalThis,(S,L)=>{
  'use strict';
  // Named UI layouts only. Resource observations, targets, grants, credentials
  // and executable project/workflow definitions have no place in this record.
  const STORAGE_KEY='nearmitra.ui.workspaces.v1',LOCK_NAME='nearmitra-ui-workspaces-v1',MAX_WORKSPACES=16,RECORD_LIMIT=1024*1024,NAME_LIMIT=80;
  const TEMPLATES=Object.freeze([
    ['default','Default','The original Home arrangement, as a presentation layout.','home'],
    ['developer','Developer','Prioritize saved resources and activity. No developer service starts.','mcp'],
    ['research','Research Lab','Arrange saved reports for review. No experiment or model runs.','lab'],
    ['iot','IoT','Prioritize device and resource observations. No sensor read or relay action.','chip'],
    ['multi-camera','Multi-Camera','A media-oriented presentation arrangement. No multi-camera service or stream is created.','camera'],
    ['physical-ai','Physical AI','Arrange reported resources and capabilities. No inference, capture or physical action.','ai'],
    ['industrial','Industrial','Prioritize reported devices and capabilities. No workflow or control engine starts.','resources'],
    ['custom','Custom','Start with hidden presentation panels and add the existing trusted widgets explicitly.','workspace']
  ].map(([id,label,description,icon])=>Object.freeze({id,label,description,icon})));
  const TEMPLATE_IDS=Object.freeze(TEMPLATES.map(item=>item.id));
  class WorkspaceError extends Error{constructor(code){super('Presentation workspace change did not complete');this.name='WorkspaceError';this.code=code;}}
  function need(ok,code){if(!ok)throw new WorkspaceError(code);}
  const freeze=value=>{if(value&&typeof value==='object'&&!Object.isFrozen(value)){Object.values(value).forEach(freeze);Object.freeze(value);}return value;};
  const bytes=value=>new TextEncoder().encode(value).length;
  function object(value,keys){need(value&&typeof value==='object'&&!Array.isArray(value)&&Object.keys(value).length===keys.length&&keys.every(key=>Object.hasOwn(value,key)),'fields');}
  function name(value){need(typeof value==='string'&&value.trim()===value&&value.length>0&&Array.from(value).length<=NAME_LIMIT&&bytes(value)<=NAME_LIMIT*4&&!/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/.test(value)&&!Array.from(value).some(char=>{const point=char.codePointAt(0);return point>=0xd800&&point<=0xdfff;}),'name');return value;}
  function idNumber(value){need(typeof value==='string'&&/^workspace-[1-9][0-9]{0,15}$/.test(value),'id');const number=Number(value.slice(10));need(Number.isSafeInteger(number)&&number>0,'id');return number;}
  function template(value){need(typeof value==='string'&&TEMPLATE_IDS.includes(value),'template');return value;}
  function timestamp(value){need(typeof value==='string'&&/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$/.test(value)&&Number.isFinite(Date.parse(value))&&new Date(value).toISOString()===value,'timestamp');return value;}
  function templateLayout(value){
    template(value);let layout=L.defaultLayout();
    const hide=ids=>{for(const id of ids)layout=L.edit(layout,{type:'hide',id});};
    const swap=(id,targetId)=>{layout=L.edit(layout,{type:'move',id,targetId});};
    if(value==='developer'){swap('devices','saved-workspace');hide(['sessions']);}
    else if(value==='research'){swap('devices','saved-workspace');swap('quick-actions','capabilities');hide(['summary-sessions','sessions']);}
    else if(value==='iot'){swap('quick-actions','capabilities');hide(['sessions','summary-sessions']);}
    else if(value==='multi-camera'){swap('quick-actions','sessions');hide(['saved-workspace']);}
    else if(value==='physical-ai'){swap('devices','saved-workspace');swap('quick-actions','capabilities');}
    else if(value==='industrial'){swap('quick-actions','capabilities');hide(['recent-activity']);}
    else if(value==='custom')hide(L.WIDGET_IDS);
    return L.validate(JSON.stringify(layout));
  }
  const layoutString=value=>JSON.stringify(L.validate(value));
  function record(input){
    need(typeof input==='string','record');need(bytes(input)<=RECORD_LIMIT,'bytes');let value;
    try{value=S.data(input);}catch(_){throw new WorkspaceError('record');}
    object(value,['schemaVersion','revision','selectedId','nextId','items']);need(value.schemaVersion===1,'version');need(Number.isSafeInteger(value.revision)&&value.revision>=0,'revision');need(Number.isSafeInteger(value.nextId)&&value.nextId>=2,'id');
    need(Array.isArray(value.items)&&value.items.length>=1&&value.items.length<=MAX_WORKSPACES,'count');const ids=new Set(),items=[];
    for(const item of value.items){object(item,['id','name','template','pinned','locked','layout','updatedAt']);const ordinal=idNumber(item.id);need(ordinal<value.nextId&&!ids.has(item.id),'id');ids.add(item.id);need(typeof item.pinned==='boolean'&&typeof item.locked==='boolean'&&typeof item.layout==='string','fields');items.push({id:item.id,name:name(item.name),template:template(item.template),pinned:item.pinned,locked:item.locked,layout:layoutString(item.layout),updatedAt:timestamp(item.updatedAt)});}
    need(typeof value.selectedId==='string'&&ids.has(value.selectedId),'selection');const result={schemaVersion:1,revision:value.revision,selectedId:value.selectedId,nextId:value.nextId,items};need(bytes(JSON.stringify(result))<=RECORD_LIMIT,'bytes');return result;
  }
  function encode(value){const serialized=JSON.stringify(value);need(bytes(serialized)<=RECORD_LIMIT,'bytes');return serialized;}
  function create({storage=null,locks=null,eventTarget=null,onChange=()=>{},now=Date.now,scope}={}){
    need(typeof onChange==='function'&&typeof now==='function','ports');
    function stamp(){const value=Number(now());need(Number.isFinite(value)&&value>=0&&value<=253402300799999,'timestamp');return new Date(value).toISOString();}
    function initial(){return {schemaVersion:1,revision:0,selectedId:'workspace-1',nextId:2,items:[{id:'workspace-1',name:'Default workspace',template:'default',pinned:false,locked:false,layout:layoutString(templateLayout('default')),updatedAt:stamp()}]};}
    let current=initial(),baseline=null,mode=storage&&typeof storage.getItem==='function'&&typeof storage.setItem==='function'&&typeof locks?.request==='function'?'durable':'session-only',status=mode==='durable'?'ready':'session-only',error=null,conflict=false,pending=false,closed=false,persisted=false;
    if(storage&&typeof storage.getItem==='function')try{baseline=storage.getItem(STORAGE_KEY);if(baseline!==null){current=record(baseline);persisted=mode==='durable';}}catch(failure){error=failure?.code==='version'?'version':'storage-read';status=error==='version'?'incompatible':'storage-error';}
    function snapshot(){return freeze({revision:current.revision,items:current.items.map(({id,name,template,pinned,locked,updatedAt})=>({id,name,template,pinned,locked,updatedAt})),selectedId:current.selectedId,persistence:mode,persisted,status,error,conflict,pending});}
    function publish(){if(closed)return;try{onChange(snapshot());}catch(_){/* A view cannot roll back a completed write. */}}
    function revision(expected){need(Number.isSafeInteger(expected)&&expected>=0,'revision');need(current.revision===expected&&!conflict,'conflict');need(current.revision<Number.MAX_SAFE_INTEGER,'revision');}
    function candidate(command){
      let change;try{change=S.data(command);}catch(_){throw new WorkspaceError('command');}need(change&&typeof change==='object'&&!Array.isArray(change),'command');const value=record(encode(current)),kind=change.type;
      const keys={create:['name','template'],select:['id'],rename:['id','name'],duplicate:['id','name'],remove:['id'],pin:['id','value'],lock:['id','value'],save:['id','layout','template']};need(typeof kind==='string'&&Object.hasOwn(keys,kind),'command');object(change,['type',...keys[kind]]);
      let item;if(kind!=='create'){idNumber(change.id);item=value.items.find(row=>row.id===change.id);need(item,'membership');if(['rename','remove','save'].includes(kind))need(!item.locked,'locked');}
      const append=(title,templateId,layout)=>{need(value.items.length<MAX_WORKSPACES,'count');need(value.nextId<Number.MAX_SAFE_INTEGER,'id');const id='workspace-'+value.nextId++;value.items.push({id,name:name(title),template:template(templateId),pinned:false,locked:false,layout:layoutString(layout),updatedAt:stamp()});value.selectedId=id;};
      if(kind==='create')append(change.name,change.template,templateLayout(change.template));
      else if(kind==='select')value.selectedId=item.id;
      else if(kind==='rename'){item.name=name(change.name);if(item.name!==current.items.find(row=>row.id===item.id).name)item.updatedAt=stamp();}
      else if(kind==='duplicate')append(change.name,item.template,item.layout);
      else if(kind==='remove'){need(value.items.length>1,'last-workspace');value.items=value.items.filter(row=>row.id!==item.id);if(value.selectedId===item.id)value.selectedId=value.items[0].id;}
      else if(kind==='pin'||kind==='lock'){need(typeof change.value==='boolean','command');item[kind==='pin'?'pinned':'locked']=change.value;}
      else if(kind==='save'){const layout=layoutString(change.layout),selectedTemplate=template(change.template);if(layout!==item.layout||selectedTemplate!==item.template){item.layout=layout;item.template=selectedTemplate;item.updatedAt=stamp();}}
      if(JSON.stringify({...value,revision:current.revision})===JSON.stringify(current))return current;
      value.revision=current.revision+1;return record(encode(value));
    }
    async function transition(command,expectedRevision){
      need(!closed,'disposed');need(!pending,'busy');revision(expectedRevision);const next=candidate(command);pending=true;publish();
      try{
        if(mode==='durable'){
          try{await locks.request(LOCK_NAME,{mode:'exclusive'},()=>{
            need(!closed,'disposed');revision(expectedRevision);let actual;try{actual=storage.getItem(STORAGE_KEY);}catch(_){throw new WorkspaceError('storage-read');}need(actual===baseline,'conflict');let stored;try{stored=actual===null?initial():record(actual);}catch(_){throw new WorkspaceError('storage-corrupt');}need(stored.revision===expectedRevision,'conflict');need(!closed,'disposed');revision(expectedRevision);
            if(next===current)return;const serialized=encode(next);try{storage.setItem(STORAGE_KEY,serialized);}catch(_){throw new WorkspaceError('storage-write');}baseline=serialized;current=next;persisted=true;
          });}catch(failure){if(failure instanceof WorkspaceError)throw failure;throw new WorkspaceError('coordination');}
        }else{need(!closed,'disposed');revision(expectedRevision);current=next;persisted=false;}
        status=mode==='durable'?'ready':'session-only';error=null;
      }catch(failure){error=failure instanceof WorkspaceError?failure.code:'invalid-change';if(error==='conflict'){conflict=true;status='conflict';}else status='storage-error';throw failure;}
      finally{pending=false;publish();}
      return snapshot();
    }
    function reload(){need(!closed,'disposed');need(!pending,'busy');try{const raw=storage&&typeof storage.getItem==='function'?storage.getItem(STORAGE_KEY):null;const value=raw===null?initial():record(raw);current=value;baseline=raw;persisted=raw!==null&&mode==='durable';conflict=false;error=null;status=mode==='durable'?'ready':'session-only';publish();return snapshot();}catch(_){persisted=false;error='storage-read';status='storage-error';publish();throw new WorkspaceError('storage-read');}}
    function useSessionOnly(){need(!closed,'disposed');need(!pending,'busy');mode='session-only';persisted=false;conflict=false;error=null;status='session-only';publish();return snapshot();}
    function storageChanged(event){if(closed||mode!=='durable'||event.key!==STORAGE_KEY||event.storageArea&&event.storageArea!==storage||event.newValue===baseline)return;persisted=false;conflict=true;error='conflict';status='conflict';publish();}
    if(eventTarget?.addEventListener)eventTarget.addEventListener('storage',storageChanged);
    function dispose(){if(closed)return;closed=true;eventTarget?.removeEventListener?.('storage',storageChanged);}
    if(scope?.own)scope.own(dispose);
    return Object.freeze({snapshot,selectedLayout(){need(!closed,'disposed');return L.validate(current.items.find(item=>item.id===current.selectedId).layout);},transition,reload,useSessionOnly,dispose});
  }
  return Object.freeze({STORAGE_KEY,LOCK_NAME,MAX_WORKSPACES,RECORD_LIMIT,NAME_LIMIT,TEMPLATES,TEMPLATE_IDS,WorkspaceError,templateLayout,create});
});
