(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUIActivityVisual=api;})(globalThis,()=>{
  'use strict';
  const states=new Set(['idle','permissions','calling','ringing','connecting','connected','sharing','stopping','failed']);
  const refreshes=new WeakMap();
  const own=(value,key)=>{const item=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,key):null;return item&&Object.hasOwn(item,'value')?item.value:undefined;};
  const label=value=>typeof value==='string'?value.slice(0,128).replace(/[\u0000-\u001f\u007f]/g,''):'';
  const hidden=document=>document.hidden===true||document.visibilityState==='hidden';
  function mount(document,parent,scope,options={}){
    if(!document?.createElement||!parent?.append||!scope?.own||scope.closed)throw TypeError('An active presentation scope is required');
    const element=document.createElement('span'),arc=document.createElement('span'),halo=document.createElement('span'),flow=document.createElement('span');
    element.className='nm-activity-visual';element.dataset.variant=own(options,'variant')==='sharing'?'sharing':'call';
    arc.className='nm-activity-arc';halo.className='nm-activity-halo';flow.className='nm-activity-flow';
    for(const part of ['start','line','signal','end']){const node=document.createElement('span');node.className='nm-activity-'+part;flow.append(node);}
    element.append(halo,arc,flow);element.setAttribute('role','img');parent.append(element);
    let closed=false;
    const visibility=()=>{if(!closed)element.dataset.motionHidden=String(hidden(document));};
    document.addEventListener('visibilitychange',visibility);visibility();
    function update(value={}){if(closed)return;const state=own(value,'state'),next=states.has(state)?state:'idle';element.dataset.state=next;element.dataset.direction=own(value,'direction')==='receive'?'receive':'send';element.hidden=next==='idle';element.setAttribute('aria-label',label(own(value,'label'))||label(own(options,'label'))||'Activity');}
    function dispose(){if(closed)return;closed=true;document.removeEventListener('visibilitychange',visibility);element.remove();}
    scope.own(dispose);update();return Object.freeze({element,update,dispose});
  }
  function setBusy(button,busy){
    if(!button?.classList||!button?.setAttribute)throw TypeError('A presentation button is required');
    const document=button.ownerDocument;
    if(busy===true){button.classList.add('nm-control-refreshing');if(!refreshes.has(button)&&document?.addEventListener){const visibility=()=>{button.dataset.motionHidden=String(hidden(document));};document.addEventListener('visibilitychange',visibility);refreshes.set(button,()=>document.removeEventListener('visibilitychange',visibility));visibility();}}
    else{button.classList.remove('nm-control-refreshing');refreshes.get(button)?.();refreshes.delete(button);}
    button.setAttribute('aria-busy',String(busy===true));return button;
  }
  return Object.freeze({mount,setBusy});
});
