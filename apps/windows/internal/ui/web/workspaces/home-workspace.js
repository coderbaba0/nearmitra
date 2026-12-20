(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../framework/schema/contracts.js'),require('../layouts/home-layout.js'));else root.NearMitraUIHomeWorkspace=factory(root.NearMitraUISchema,root.NearMitraUIHomeLayout);})(globalThis,(S,L)=>{
  'use strict';
  const STORAGE_KEY='nearmitra.ui.home.workspace.v1',LOCK_NAME='nearmitra-ui-home-workspace-v1',HISTORY_LIMIT=50,RECORD_LIMIT=1024*1024;
  class WorkspaceError extends Error {constructor(code){super('Home presentation change did not complete');this.name='WorkspaceError';this.code=code;}}
  function need(ok,code){if(!ok)throw new WorkspaceError(code);}
  function initial(){return {schemaVersion:1,revision:0,layout:L.defaultLayout(),undo:[],redo:[]};}
  function record(input){
    const value=S.data(input);need(value&&typeof value==='object'&&!Array.isArray(value),'record');need(Object.keys(value).length===5&&['schemaVersion','revision','layout','undo','redo'].every(key=>Object.hasOwn(value,key)),'fields');need(value.schemaVersion===1,'version');need(Number.isSafeInteger(value.revision)&&value.revision>=0,'revision');
    const result={schemaVersion:1,revision:value.revision,layout:L.validate(value.layout),undo:[],redo:[]};
    // History is encoded as bounded layout strings so the single-record data
    // guard does not grow a deep object graph or accept executable objects.
    for(const key of ['undo','redo']){need(Array.isArray(value[key])&&value[key].length<=HISTORY_LIMIT,'history');for(const entry of value[key]){need(typeof entry==='string','history');result[key].push(L.validate(entry));}}
    return result;
  }
  function encode(value){const text=JSON.stringify({schemaVersion:1,revision:value.revision,layout:value.layout,undo:value.undo.map(layout=>JSON.stringify(layout)),redo:value.redo.map(layout=>JSON.stringify(layout))});need(new TextEncoder().encode(text).length<=RECORD_LIMIT,'bytes');return text;}
  function cloneHistory(history){return history.slice(-HISTORY_LIMIT);}
  function same(a,b){return JSON.stringify(a)===JSON.stringify(b);}
  function create(options={}){
    const storage=options.storage||null,locks=options.locks||null,target=options.eventTarget||null,onChange=typeof options.onChange==='function'?options.onChange:()=>{};
    let current=initial(),baseline=null,mode=storage&&typeof locks?.request==='function'?'durable':'session-only',status=mode==='durable'?'ready':'session-only',error=null,invalidated=false,closed=false,pending=false;
    function load(){
      if(!storage||typeof storage.getItem!=='function'){mode='session-only';status='session-only';return;}
      try{baseline=storage.getItem(STORAGE_KEY);if(baseline!==null)current=record(baseline);}
      catch(failure){error=failure?.code==='version'?'version':'storage-read';status=error==='version'?'incompatible':'storage-error';}
    }
    load();
    function snapshot(){return Object.freeze({revision:current.revision,layout:current.layout,undoCount:current.undo.length,redoCount:current.redo.length,canUndo:current.undo.length>0,canRedo:current.redo.length>0,persistence:mode,status,error,conflict:invalidated,pending});}
    function publish(){try{onChange(snapshot());}catch(_){/* A subscriber cannot undo an already completed storage write. */}}
    function revision(expected){need(Number.isSafeInteger(expected)&&expected>=0,'revision');need(current.revision===expected&&!invalidated,'conflict');need(current.revision<Number.MAX_SAFE_INTEGER,'revision');}
    function next(kind,value){
      let layout,undo=cloneHistory(current.undo),redo=cloneHistory(current.redo);
      if(kind==='undo'){need(undo.length,'empty-undo');layout=undo.pop();redo=cloneHistory([...redo,current.layout]);}
      else if(kind==='redo'){need(redo.length,'empty-redo');layout=redo.pop();undo=cloneHistory([...undo,current.layout]);}
      else{layout=L.edit(current.layout,value);if(same(layout,current.layout))return current;undo=cloneHistory([...undo,current.layout]);redo=[];}
      return {schemaVersion:1,revision:current.revision+1,layout,undo,redo};
    }
    async function transition(kind,value,expected){
      need(!closed,'disposed');need(!pending,'busy');revision(expected);
      // Validate command and compute the candidate before requesting storage.
      // This is a presentation preview; it performs no action dispatch.
      const candidate=next(kind,value);pending=true;
      try{
        if(mode==='durable'){
          try{await locks.request(LOCK_NAME,{mode:'exclusive'},()=>{
            need(!closed,'disposed');revision(expected);let actual;
            try{actual=storage.getItem(STORAGE_KEY);}catch(_){throw new WorkspaceError('storage-read');}
            // Both comparison and the one complete-record write occur while
            // holding the same browser-wide lock. localStorage alone is no CAS.
            need(actual===baseline,'conflict');let stored;
            try{stored=actual===null?initial():record(actual);}catch(_){throw new WorkspaceError('storage-corrupt');}
            need(stored.revision===expected,'conflict');if(candidate===current)return;
            const serialized=encode(candidate);try{storage.setItem(STORAGE_KEY,serialized);}catch(_){throw new WorkspaceError('storage-write');}
            baseline=serialized;current=candidate;
          });}catch(failure){if(failure instanceof WorkspaceError)throw failure;throw new WorkspaceError('coordination');}
        }else{need(!closed,'disposed');revision(expected);current=candidate;}
        status=mode==='durable'?'ready':'session-only';error=null;
      }catch(failure){error=failure instanceof WorkspaceError?failure.code:'invalid-change';if(error==='conflict'){invalidated=true;status='conflict';}else status='storage-error';throw failure;}
      finally{pending=false;publish();}
      return snapshot();
    }
    function storageChanged(event){
      if(closed||mode!=='durable'||event.key!==STORAGE_KEY||event.storageArea&&event.storageArea!==storage||event.newValue===baseline)return;
      invalidated=true;status='conflict';error='conflict';publish();
    }
    if(target?.addEventListener)target.addEventListener('storage',storageChanged);
    function reload(){need(!closed&&!pending,'busy');let raw;try{raw=storage?.getItem(STORAGE_KEY)??null;const loaded=raw===null?initial():record(raw);current=loaded;baseline=raw;invalidated=false;error=null;status=mode==='durable'?'ready':'session-only';publish();return snapshot();}catch(_){error='storage-read';status='storage-error';publish();throw new WorkspaceError('storage-read');}}
    function useSessionOnly(){need(!closed&&!pending,'busy');mode='session-only';invalidated=false;status='session-only';error=null;publish();return snapshot();}
    function dispose(){if(closed)return;closed=true;if(target?.removeEventListener)target.removeEventListener('storage',storageChanged);}
    if(options.scope)options.scope.own(dispose);
    return Object.freeze({snapshot,preview(command){need(!closed,'disposed');return L.edit(current.layout,command);},apply(command,expected){return transition('apply',command,expected);},undo(expected){return transition('undo',null,expected);},redo(expected){return transition('redo',null,expected);},restoreDefault(expected){return transition('apply',{type:'template',id:L.TEMPLATE},expected);},importLayout(input,expected){const layout=L.validate(input);return transition('apply',{type:'import',layout},expected);},exportLayout(){need(!closed,'disposed');return JSON.stringify(current.layout);},reload,useSessionOnly,dispose});
  }
  return Object.freeze({STORAGE_KEY,LOCK_NAME,HISTORY_LIMIT,RECORD_LIMIT,WorkspaceError,create});
});
