(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'));else root.NearMitraUIMessageTools=factory(root.NearMitraUIComponents);})(globalThis,C=>{
  'use strict';
  const reactions=Object.freeze(['\u{1f44d}','\u2764\ufe0f','\u{1f602}','\u{1f62e}','\u{1f64f}','\u{1f680}']);
  // Source-bound actions only. Opaque message references never name a URL or function.
  function mount(document,anchor,scope,{reply,react,copy,forward,legacy,canReply=false,canReact=false,canForward=false,later=globalThis.setTimeout,cancel=globalThis.clearTimeout}={}){
    const node=C.element(document,'div','nm-message-tools'),bar=C.element(document,'div','nm-message-toolbar'),panel=C.element(document,'div','nm-message-menu'),palette=C.element(document,'div','nm-message-reactions');
    bar.setAttribute('role','toolbar');bar.setAttribute('aria-label','Message actions');panel.setAttribute('role','menu');panel.setAttribute('aria-label','Message options');panel.hidden=true;palette.hidden=true;palette.setAttribute('role','group');palette.setAttribute('aria-label','Choose a reaction');
    let held=null,start=null,suppressClick=false;
    const make=(label,icon,activate,enabled=true)=>{const button=C.iconButton(document,label,icon,scope,()=>{if(suppressClick){suppressClick=false;return;}close(false);activate?.();});button.disabled=!enabled;bar.append(button);return button;};
    if(canReply){const button=make('Reply','nearmitra-reply',reply);button.dataset.chatMessageAction='reply';}
    const reactButton=make('React thumbs up','nearmitra-emoji',()=>{palette.hidden=!palette.hidden;if(!palette.hidden)palette.querySelector('button')?.focus();},canReact);reactButton.dataset.chatMessageAction='react';reactButton.setAttribute('aria-expanded','false');
    scope.listen(reactButton,'click',()=>reactButton.setAttribute('aria-expanded',String(!palette.hidden)));
    for(const emoji of reactions){const button=C.button(document,emoji,scope,()=>{close(false);react?.(emoji);});button.setAttribute('aria-label','React '+emoji);button.disabled=!canReact;palette.append(button);}
    const copyButton=make('Copy message text','nearmitra-copy',copy,typeof copy==='function');copyButton.dataset.chatMessageAction='copy';
    if(canForward){const button=make('Forward','arrow-right',forward);button.dataset.chatMessageAction='forward';}
    const more=make('More message options','more',()=>open());more.setAttribute('aria-haspopup','menu');more.setAttribute('aria-expanded','false');
    const openExisting=C.button(document,'Message details',scope,()=>{close();legacy?.();},{icon:'chat-bubbles'});openExisting.setAttribute('role','menuitem');panel.append(openExisting);
    const remove=C.button(document,'Delete message',scope,()=>{}, {icon:'nearmitra-delete',disabledReason:'Per-message deletion is not supported by the existing backend. Use Clear this chat in conversation options for confirmed history removal.'});remove.setAttribute('role','menuitem');panel.append(remove);
    function close(returnFocus=true){panel.hidden=true;palette.hidden=true;node.dataset.open='false';more.setAttribute('aria-expanded','false');reactButton.setAttribute('aria-expanded','false');if(returnFocus&&more.isConnected)more.focus({preventScroll:true});}
    function position(event){const rect=anchor.getBoundingClientRect?.(),body=anchor.closest?.('.nm-chat-messages')?.getBoundingClientRect?.();if(!rect)return;node.dataset.below=String(body&&rect.top<body.top+38);if(event&&Number.isFinite(event.clientX)){const x=Math.max(0,Math.min(rect.width-170,event.clientX-rect.left));node.style.left=x+'px';node.style.right='auto';}else{node.style.left='';node.style.right='';}}
    function open(event){position(event);panel.hidden=false;palette.hidden=true;node.dataset.open='true';more.setAttribute('aria-expanded','true');openExisting.focus({preventScroll:true});}
    function stopHold(){if(held!==null)cancel(held);held=null;start=null;}
    scope.listen(anchor,'pointerenter',()=>position());scope.listen(anchor,'focusin',()=>position());
    scope.listen(anchor,'contextmenu',event=>{event.preventDefault();open(event);});
    scope.listen(anchor,'pointerdown',event=>{if(event.pointerType!=='touch'&&event.pointerType!=='pen')return;stopHold();start={x:event.clientX,y:event.clientY};held=later(()=>{held=null;suppressClick=true;open(event);},500);});
    scope.listen(anchor,'pointermove',event=>{if(start&&Math.hypot(event.clientX-start.x,event.clientY-start.y)>10)stopHold();});
    for(const type of ['pointerup','pointercancel','lostpointercapture'])scope.listen(anchor,type,stopHold);
    scope.listen(anchor,'click',event=>{if(suppressClick){event.preventDefault();event.stopPropagation();suppressClick=false;}});
    scope.listen(node,'keydown',event=>{if(event.key==='Escape'){event.preventDefault();event.stopPropagation();close();}if(event.key==='Tab')close(false);if(['ArrowLeft','ArrowRight','ArrowDown','ArrowUp','Home','End'].includes(event.key)){const active=!panel.hidden?panel:!palette.hidden?palette:bar,buttons=[...active.querySelectorAll('button')].filter(b=>!b.disabled),index=buttons.indexOf(document.activeElement);if(index<0||!buttons.length)return;event.preventDefault();const next=event.key==='Home'?0:event.key==='End'?buttons.length-1:(index+(['ArrowLeft','ArrowUp'].includes(event.key)?-1:1)+buttons.length)%buttons.length;buttons[next].focus();}});
    if(typeof document.addEventListener==='function')scope.listen(document,'pointerdown',event=>{if(!node.contains(event.target))close(false);});
    scope.own(()=>{stopHold();node.remove();});node.append(bar,palette,panel);anchor.append(node);return {node,open,close};
  }
  return Object.freeze({mount,reactions});
});
