(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUITabs=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,life,notify}=S;let sequence=0;
  function create(document,options={},parentScope){
    if(!Array.isArray(options.tabs)||!options.tabs.length||options.tabs.length>32)throw RangeError('One to 32 tabs are required');
    const ids=new Set();
    for(const item of options.tabs){if(!item||typeof item.id!=='string'||!item.id||item.id.length>64||ids.has(item.id))throw TypeError('Unique bounded tab IDs required');ids.add(item.id);}
    const element=C.element(document,'section','nm-tabs'),scope=life(element,parentScope),bar=C.element(document,'div','nm-tab-list'),prefix='nm-tabs-'+(++sequence);
    const vertical=options.orientation==='vertical';bar.setAttribute('role','tablist');bar.setAttribute('aria-label',text(options.label,128)||'Views');bar.setAttribute('aria-orientation',vertical?'vertical':'horizontal');
    element.append(bar);const entries=new Map();let selectedId=null,focusId=null;
    for(const [index,item] of options.tabs.entries()){
      const button=C.button(document,text(item.label,128),scope,()=>select(item.id,{notify:true,focus:true})),panel=C.element(document,'div','nm-tab-panel');
      button.classList.add('nm-tab');button.id=prefix+'-tab-'+index;button.setAttribute('role','tab');button.disabled=!!item.disabled;
      panel.id=prefix+'-panel-'+index;panel.setAttribute('role','tabpanel');panel.setAttribute('aria-labelledby',button.id);panel.tabIndex=0;
      button.setAttribute('aria-controls',panel.id);
      if(item.content&&typeof item.content==='object'&&item.content.nodeType===1)panel.append(item.content);else if(item.content!==undefined)panel.textContent=text(item.content,4096);
      entries.set(item.id,{button,panel,disabled:!!item.disabled});bar.append(button);element.append(panel);
      scope.listen(button,'keydown',event=>{
        if(scope.closed||event.altKey||event.metaKey||event.ctrlKey)return;
        const enabled=Array.from(entries).filter(([,entry])=>!entry.disabled).map(([id])=>id),position=enabled.indexOf(item.id);let next;
        if(event.key===(vertical?'ArrowDown':'ArrowRight'))next=enabled[(position+1)%enabled.length];
        if(event.key===(vertical?'ArrowUp':'ArrowLeft'))next=enabled[(position-1+enabled.length)%enabled.length];
        if(event.key==='Home')next=enabled[0];if(event.key==='End')next=enabled[enabled.length-1];
        if(next){event.preventDefault();focusId=next;render();entries.get(next).button.focus();}
        if(event.key==='Enter'||event.key===' '){event.preventDefault();select(item.id,{notify:true,focus:true});}
      });
    }
    function render(){for(const [id,entry]of entries){entry.button.setAttribute('aria-selected',id===selectedId?'true':'false');entry.button.tabIndex=!entry.disabled&&id===focusId?0:-1;entry.panel.hidden=id!==selectedId;}}
    function select(id,settings={}){
      const entry=entries.get(id);if(scope.closed||!entry||entry.disabled)return false;
      const changed=selectedId!==id;selectedId=id;focusId=id;render();if(settings.focus)entry.button.focus();
      if(changed&&settings.notify)notify(options.onSelect,id);return true;
    }
    const initial=entries.has(options.selectedId)&&!entries.get(options.selectedId).disabled?options.selectedId:Array.from(entries).find(([,entry])=>!entry.disabled)?.[0];
    if(initial!==undefined)select(initial);else render();
    return Object.freeze({element,select,getSelected:()=>selectedId,dispose:()=>scope.dispose()});
  }
  return Object.freeze({create});
});
