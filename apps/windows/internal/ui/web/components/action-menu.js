(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../framework/lifecycle/scope.js'));else root.NearMitraUIActionMenu=factory(root.NearMitraUIComponents,root.NearMitraUIScope);})(globalThis,(C,L)=>{
  'use strict';
  function create(document,{label='Actions',items=[],compact=false,icon='chevron-down'}={},parentScope){
    if(!Array.isArray(items)||items.length>12||!items.every(item=>typeof item.label==='string'&&typeof item.activate==='function'))throw TypeError('Trusted bounded menu items required');
    const scope=new L.Scope();if(parentScope)parentScope.own(()=>scope.dispose());
    const node=C.element(document,'div','nm-action-menu'),panel=C.element(document,'div','nm-action-menu-panel');panel.setAttribute('role','menu');panel.setAttribute('aria-label',label);panel.hidden=true;
    const trigger=compact?C.iconButton(document,label,icon,scope,()=>panel.hidden?open():close()):C.button(document,label,scope,()=>panel.hidden?open():close(),{icon});trigger.setAttribute('aria-haspopup','menu');trigger.setAttribute('aria-expanded','false');
    const buttons=items.map(item=>{const button=C.button(document,item.label,scope,()=>{close();item.activate();},{icon:item.icon,disabledReason:item.disabledReason});button.setAttribute('role','menuitem');button.tabIndex=-1;panel.append(button);return button;});
    const enabled=()=>buttons.filter(button=>!button.disabled);
    function open(){panel.hidden=false;if(typeof trigger.getBoundingClientRect==='function'){const r=trigger.getBoundingClientRect(),w=document.defaultView;panel.style.position='fixed';panel.style.left=Math.max(8,Math.min((w?.innerWidth||1024)-228,r.right-220))+'px';panel.style.top=Math.max(8,Math.min((w?.innerHeight||768)-items.length*38-16,r.bottom+4))+'px';panel.style.zIndex='90';}trigger.setAttribute('aria-expanded','true');enabled()[0]?.focus();}
    function close(returnFocus=true){panel.hidden=true;trigger.setAttribute('aria-expanded','false');if(returnFocus&&trigger.isConnected)trigger.focus();}
    scope.listen(node,'keydown',event=>{
      if(panel.hidden&&event.target===trigger&&['ArrowDown','ArrowUp'].includes(event.key)){event.preventDefault();open();if(event.key==='ArrowUp')enabled().at(-1)?.focus();return;}
      if(panel.hidden)return;const controls=enabled(),index=controls.indexOf(document.activeElement);let next=null;
      if(event.key==='ArrowDown')next=(index+1)%controls.length;if(event.key==='ArrowUp')next=(index+controls.length-1)%controls.length;if(event.key==='Home')next=0;if(event.key==='End')next=controls.length-1;
      if(next!==null&&controls.length){event.preventDefault();controls[next].focus();}if(event.key==='Escape'){event.preventDefault();event.stopPropagation();close();}if(event.key==='Tab')close(false);
    });
    scope.listen(document,'pointerdown',event=>{if(!panel.hidden&&!node.contains(event.target))close(false);});
    scope.own(()=>node.remove());node.append(trigger,panel);return {node,trigger,panel,open,close,dispose:()=>scope.dispose()};
  }
  return {create};
});
