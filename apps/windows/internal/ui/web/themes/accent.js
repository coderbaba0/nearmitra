(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUIAccent=api;})(globalThis,()=>{
  'use strict';
  // This is a presentation preference, never resource or permission state.
  const STORAGE_KEY='nearmitra.ui.appearance.v1',LIMIT=256;
  const PALETTE=Object.freeze([
    ['mint','Mint','#42e0b0','#087353'],['blue','Blue','#72b7ff','#145ca8'],
    ['violet','Violet','#ba9bff','#6840b0'],['pink','Rose','#ff96c4','#a42a66'],
    ['orange','Orange','#ffb171','#a34d0b'],['amber','Amber','#f6cf59','#806000'],
    ['cyan','Cyan','#54d8e8','#086b7b'],['teal','Teal','#63d5c0','#0b7163']
  ].map(([id,label,dark,light])=>Object.freeze({id,label,swatch:dark,dark,light})));
  const owners=new WeakMap();
  const known=id=>typeof id==='string'&&PALETTE.some(entry=>entry.id===id);
  function parse(raw){
    if(raw===null)return {kind:'missing'};
    if(typeof raw!=='string'||raw.length>LIMIT)return {kind:'invalid'};
    try{const value=JSON.parse(raw);if(!value||Array.isArray(value)||typeof value!=='object'||Object.keys(value).length!==2||!Object.hasOwn(value,'version')||!Object.hasOwn(value,'accent')||value.version!==1||!known(value.accent))return {kind:'invalid'};return {kind:'valid',id:value.accent};}catch(_){return {kind:'invalid'};}
  }
  function snapshot(id,state,notice=''){
    const entry=PALETTE.find(value=>value.id===id);
    return Object.freeze({id:entry.id,label:entry.label,saved:state==='saved',state,notice});
  }
  function mount(document,host,{storage,eventTarget=document?.defaultView,parentScope}={}){
    if(!document||!host||host.ownerDocument!==document||!host.dataset||typeof host.setAttribute!=='function'||owners.has(host))throw TypeError('One accent owner per presentation host is required');
    if(parentScope?.closed)throw TypeError('Presentation scope is already disposed');
    if(parentScope&&typeof parentScope.own!=='function')throw TypeError('Presentation scope required');
    if(eventTarget&&(typeof eventTarget.addEventListener!=='function'||typeof eventTarget.removeEventListener!=='function'))throw TypeError('Presentation event target required');
    let closed=false,current=snapshot('mint','default','Default accent color.'),store=storage;
    const listeners=new Set();
    if(store===undefined)try{store=document.defaultView?.localStorage||null;}catch(_){store=null;}
    try{
      if(!store||typeof store.getItem!=='function')throw Error('Storage unavailable');
      const value=parse(store.getItem(STORAGE_KEY));
      if(value.kind==='valid')current=snapshot(value.id,'saved','Accent color saved on this computer.');
      else if(value.kind==='invalid')current=snapshot('mint','invalid','The saved accent preference could not be read. The default color is used; stored data was preserved.');
    }catch(_){current=snapshot('mint','session','Appearance is available for this session; local storage is unavailable.');}
    function apply(next){
      if(closed)return;
      const changed=JSON.stringify(current)!==JSON.stringify(next);current=next;
      // The attribute selects reviewed source CSS. Stored values never become CSS.
      host.dataset.accent=next.id;
      if(changed)for(const listener of [...listeners])if(listeners.has(listener))try{listener(current);}catch(_){/* A view failure cannot change the shared preference. */}
    }
    function setAccent(id){
      if(closed||!known(id))return Object.freeze({status:'denied',...current});
      if(id===current.id&&current.saved)return Object.freeze({status:'ok',...current});
      let next;
      try{
        if(!store||typeof store.setItem!=='function')throw Error('Storage unavailable');
        store.setItem(STORAGE_KEY,JSON.stringify({version:1,accent:id}));
        next=snapshot(id,'saved','Accent color saved on this computer.');
      }catch(_){next=snapshot(id,'session','Accent color applied for this session. It could not be saved on this computer.');}
      apply(next);return Object.freeze({status:'ok',...current});
    }
    function onStorage(event){
      if(closed||event.key!==STORAGE_KEY&&event.key!==null||event.storageArea&&store&&event.storageArea!==store)return;
      const value=parse(event.key===null?null:event.newValue);
      if(value.kind==='valid')apply(snapshot(value.id,'saved','Accent color updated from another NearMitra window.'));
      else if(value.kind==='missing')apply(snapshot('mint','default','The saved accent was removed. Default color restored.'));
      else apply(snapshot(current.id,'invalid','The saved accent preference is invalid. The last accepted color is retained; stored data was preserved.'));
    }
    function dispose(){if(closed)return;closed=true;eventTarget?.removeEventListener('storage',onStorage);listeners.clear();owners.delete(host);if(host.dataset.accent===current.id)delete host.dataset.accent;}
    const api=Object.freeze({getSnapshot:()=>current,setAccent,subscribe(listener){if(closed||typeof listener!=='function')throw TypeError('Active accent subscription required');listeners.add(listener);let active=true;return()=>{if(active){active=false;listeners.delete(listener);}};},dispose});
    owners.set(host,api);host.dataset.accent=current.id;eventTarget?.addEventListener('storage',onStorage);parentScope?.own(dispose);return api;
  }
  return Object.freeze({STORAGE_KEY,PALETTE,mount});
});
