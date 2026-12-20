(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../framework/schema/contracts.js'),require('../layouts/home-layout.js'),require('../workspaces/presentation-workspaces.js'));else root.NearMitraUIWorkspaceController=factory(root.NearMitraUISchema,root.NearMitraUIHomeLayout,root.NearMitraUIPresentationWorkspaces);})(globalThis,(S,L,Collection)=>{
  'use strict';
  const TABS=Object.freeze(['workspace','projects','workflows','agents','datasets','models','simulators','deploy']);
  const DESTINATIONS=Object.freeze(['home','devices','resources','extensions','protocols','mcp','audio','camera','settings','logs']);
  const ACTIONS=Object.freeze(['create','select','rename','duplicate','remove','pin','lock','save','apply','open','reload','session'].map(id=>'ui.workspace.'+id));
  const HISTORY_LIMIT=50;
  const clean=(value,max=128)=>typeof value==='string'?value.slice(0,max).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';
  const same=(a,b)=>JSON.stringify(a)===JSON.stringify(b);
  const reply=(status,message='')=>Object.freeze({status,message});
  const clone=value=>S.data(value);
  const validId=value=>typeof value==='string'&&/^workspace-[1-9][0-9]*$/.test(value);
  function safe(input){try{return S.data(input);}catch(_){return null;}}
  function fields(value,keys){return !!value&&typeof value==='object'&&!Array.isArray(value)&&Object.keys(value).length===keys.length&&keys.every(key=>Object.hasOwn(value,key));}
  function homeProjection(input){
    const accepted=safe(input),model=accepted?.state==='denied'||accepted?.connection?.state==='denied'?{}:accepted||{},rows=(value,max)=>Array.isArray(value)?value.slice(0,max):[],state=value=>['active','empty','unknown','stale','unavailable','offline','failed','denied'].includes(value)?value:'unknown';
    return clone({
      devices:rows(model.devices?.items,8).map(item=>({label:clean(item.name,100)||'Reported device',icon:clean(item.icon,64)||'devices',emoji:clean(item.avatar,32),state:model.connected===true&&item.online===true?'active':item.online===false?'offline':'unknown'})),
      resources:rows(model.savedWorkspace?.items,6).map(item=>({label:clean(item.title||item.name,100)||'Saved resource',value:typeof item.value==='number'&&Number.isFinite(item.value)?item.value:clean(item.value,96)||null,unit:clean(item.unit,24),state:state(item.state),simulated:item.simulated===true})),
      metrics:['cpu','ram','storage'].map(id=>{const item=model.metrics?.[id],value=typeof item?.value==='number'&&Number.isFinite(item.value)&&item.value>=0&&item.value<=100?item.value:null;return {id,label:{cpu:'CPU',ram:'RAM',storage:'App volume'}[id],value,state:value===null?'unknown':model.connected===true?state(item.state):'stale'};}),
      sessions:rows(model.sessions?.items,6).map(item=>({label:clean(item.title,100)||'Reported session',state:state(item.state)})),
      activity:rows(model.recentActivity?.items,6).map(item=>({label:clean(item.label,128)||'Runtime activity',time:clean(item.time,32),state:state(item.state)}))
    });
  }
  function create({storage=null,locks=null,eventTarget=null,onChange=()=>{},onNavigate=()=>reply('denied'),getHomeRevision=()=>null,onApplyHome=()=>Promise.reject(Error('Home layout owner unavailable')),signal,now=Date.now}={}){
    if(![onChange,onNavigate,getHomeRevision,onApplyHome,now].every(value=>typeof value==='function'))throw TypeError('Existing presentation and navigation ports required');
    let store=null,active=false,closed=false,pending=0,tab='workspace',query='',notice='',selectedId=null,base=null,draft=null,template='default',baseTemplate='default',undo=[],redo=[],review=null,sequence=0,draftConflict=false;
    let home=homeProjection(null),connected=false,model;
    function selected(){return store?.snapshot().items.find(item=>item.id===store.snapshot().selectedId)||null;}
    function dirty(){return !!draft&&(!same(base,draft)||template!==baseTemplate);}
    function sync(){
      if(!store)return;const entry=selected(),layout=store.selectedLayout();if(!entry||!layout)return;
      if(selectedId!==entry.id||!draft){selectedId=entry.id;base=layout;draft=layout;template=baseTemplate=entry.template;undo=[];redo=[];draftConflict=false;review=null;}
      else if(!same(layout,base)||entry.template!==baseTemplate){
        if(!dirty()||same(layout,draft)&&entry.template===template){base=layout;draft=layout;template=baseTemplate=entry.template;undo=[];redo=[];draftConflict=false;review=null;}
        else{draftConflict=true;review=null;notice='The saved workspace changed. Your draft is retained. Discard it or reload saved state before saving.';}
      }
    }
    function project(){
      const state=store?.snapshot();model=clone({active,connected,busy:pending>0||state?.pending===true,tab,query,notice,workspaces:state?.items||[],selectedId:state?.selectedId||'',layout:draft||L.defaultLayout(),template,dirty:dirty(),undoCount:undo.length,redoCount:redo.length,persisted:state?.persisted===true,persistence:state?.persistence||'session-only',status:state?.status||'session-only',conflict:state?.conflict===true||draftConflict,templates:Collection.TEMPLATES.map(({id,label,description,icon})=>({id,label,description,icon})),home});return model;
    }
    function publish(){if(closed)return;project();try{onChange(model);}catch(_){/* Observer cannot reverse a completed UI write. */}}
    store=Collection.create({storage,locks,eventTarget,now,onChange(){sync();publish();}});sync();project();
    function editable(){return active&&!closed&&!pending&&!store.snapshot().pending&&!store.snapshot().conflict&&!draftConflict&&!selected()?.locked;}
    function stage(layout,nextTemplate=template){
      if(!editable())return reply('denied','Unlock the presentation workspace and resolve pending/conflicting changes before editing.');
      const next=L.validate(layout);if(same(next,draft)&&nextTemplate===template)return reply('ok');
      undo=[...undo,{layout:draft,template}].slice(-HISTORY_LIMIT);redo=[];draft=next;template=nextTemplate;review=null;notice='Layout preview only. Save keeps this workspace; Apply to Home separately changes the Home presentation.';publish();return reply('ok');
    }
    function edit(command){try{return stage(L.edit(draft,command));}catch(_){notice='That change is outside the trusted layout or geometry limits. The current draft is retained.';publish();return reply('invalid',notice);}}
    function history(kind){if(!editable())return reply('denied');const source=kind==='undo'?undo:redo;if(!source.length)return reply('unchanged');const next=source.pop(),current={layout:draft,template};if(kind==='undo')redo=[...redo,current].slice(-HISTORY_LIMIT);else undo=[...undo,current].slice(-HISTORY_LIMIT);draft=next.layout;template=next.template;review=null;notice='Presentation '+kind+' only. No resource or permission action was replayed.';publish();return reply('ok');}
    function cancel(){if(closed||!active||pending)return reply('busy');base=store.selectedLayout();draft=base;template=baseTemplate=selected().template;undo=[];redo=[];draftConflict=false;review=null;notice='Unsaved layout preview discarded.';publish();return reply('ok');}
    function importLayout(text){try{if(typeof text!=='string'||new TextEncoder().encode(text).length>S.LIMITS.bytes)throw Error('size');return stage(L.validate(text),'custom');}catch(_){notice='Import rejected. Use a supported presentation-only Home layout within the size and schema limits.';publish();return reply('invalid',notice);}}
    function getApplyReview(){
      if(!active||closed||pending||dirty()||draftConflict||store.snapshot().conflict)return null;
      let revision;try{revision=getHomeRevision();}catch(_){}if(!Number.isSafeInteger(revision)||revision<0)return null;
      review={reviewId:'workspace-apply-'+(++sequence),homeRevision:revision,collectionRevision:store.snapshot().revision,selectedId,draft:L.validate(draft)};
      return Object.freeze({reviewId:review.reviewId,homeRevision:review.homeRevision});
    }
    async function dispatch(id,input={}){
      const value=safe(input),action=typeof id==='string'&&id.startsWith('ui.workspace.')?id.slice(13):'';
      if(!ACTIONS.includes(id)||!value||!active||closed||pending||store.snapshot().pending)return reply('denied','Open the presentation workspace and wait for the current action.');
      const keys={create:['name','template'],select:['id'],rename:['id','name'],duplicate:['id','name'],remove:['id','approved'],pin:['id','value'],lock:['id','value'],save:[],apply:['approved','reviewId'],open:['destination'],reload:[],session:[]}[action];
      if(!fields(value,keys)||['select','rename','duplicate','remove','pin','lock'].includes(action)&&!validId(value.id)||action==='remove'&&value.approved!==true||['pin','lock'].includes(action)&&typeof value.value!=='boolean'||action==='apply'&&(value.approved!==true||typeof value.reviewId!=='string'))return reply('denied','Invalid presentation action.');
      if(action==='open'){
        if(!DESTINATIONS.includes(value.destination)||!connected&&value.destination!=='home')return reply('denied','Open the connected existing module first.');
        try{return await onNavigate(value.destination)||reply('ok');}catch(_){return reply('failed','The existing module could not be opened.');}
      }
      if(['rename','duplicate','remove'].includes(action)&&value.id!==selectedId)return reply('stale','The selected workspace changed. Open this review again.');
      if(['create','select','duplicate','remove','reload'].includes(action)&&dirty()){notice='Save or discard the current layout preview before changing workspaces.';publish();return reply('dirty',notice);}
      if(action==='save'&&(!editable()||draftConflict))return reply('denied','The saved layout changed or is locked. Review it before saving.');
      if(action==='lock'&&value.id===selectedId&&value.value&&dirty())return reply('dirty','Save or discard the current preview before locking this workspace.');
      let captured;
      if(action==='apply'){
        captured=review;review=null;
        if(!captured||captured.reviewId!==value.reviewId||captured.selectedId!==selectedId||captured.collectionRevision!==store.snapshot().revision||dirty()||draftConflict||store.snapshot().conflict)return reply('stale','The workspace changed. Review Apply to Home again.');
        let homeRevision;try{homeRevision=getHomeRevision();}catch(_){}if(homeRevision!==captured.homeRevision)return reply('stale','Home changed after this review. Review the current layout before applying.');
      }else review=null;
      pending++;publish();
      try{
        if(action==='apply'){
          await onApplyHome(captured.draft,captured.homeRevision);if(closed)return reply('aborted');notice='Home presentation updated through its existing layout owner. Resource state, grants and sessions were not changed.';
        }else if(action==='reload'){store.reload();sync();notice='Saved presentation collection reloaded.';}
        else if(action==='session'){store.useSessionOnly();notice='Workspace changes are session-only in this window.';}
        else{
          const command=action==='save'?{type:'save',id:selectedId,layout:L.validate(draft),template}:{type:action,...value};delete command.approved;
          await store.transition(command,store.snapshot().revision);if(closed)return reply('aborted');sync();notice=store.snapshot().persistence==='durable'?'Presentation workspace saved locally.':'Presentation changed for this session only.';
        }
        return reply('ok',notice);
      }catch(_){if(!closed)notice='The presentation change was not saved. The current draft and prior accepted layout are retained. Review storage, locking or conflicting-window state before trying again.';return reply(closed?'aborted':'failed',notice);}
      finally{pending--;if(!closed)publish();}
    }
    function activate(){if(closed)return false;active=true;publish();return true;}
    function deactivate(){if(pending)return false;active=false;connected=false;home=homeProjection(null);review=null;publish();return true;}
    function dispose(){if(closed)return;closed=true;active=false;connected=false;review=null;home=homeProjection(null);store.dispose();project();signal?.removeEventListener('abort',dispose);}
    signal?.addEventListener('abort',dispose,{once:true});if(signal?.aborted)dispose();
    return Object.freeze({activate,deactivate,dispose,getSnapshot:()=>model,
      observeHome(input,notify=false){if(closed||!active)return;const value=safe(input);connected=value?.connected===true;home=homeProjection(value);if(notify)publish();else project();},
      setTab(value){if(closed||!TABS.includes(value))return false;tab=value;publish();return true;},
      setQuery(value){if(closed||typeof value!=='string'||value.length>128)return false;query=clean(value,128);publish();return true;},
      edit,selectTemplate(id){try{return stage(Collection.templateLayout(id),id);}catch(_){return reply('invalid','Unknown presentation template.');}},
      undo:()=>history('undo'),redo:()=>history('redo'),cancel,importLayout,
      getExport(){if(closed)return '';return JSON.stringify(L.validate(draft),null,2);},getApplyReview,
      actions:Object.freeze({known:id=>ACTIONS.includes(id),dispatch,get pending(){return pending;}})
    });
  }
  return Object.freeze({create,TABS,ACTIONS,DESTINATIONS,HISTORY_LIMIT,homeProjection});
});
