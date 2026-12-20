(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../assets/icons/registry.js'));else root.NearMitraUIComponents=factory(root.NearMitraUIIcons);})(globalThis,I=>{
  'use strict';
  const states=new Set(['active','unknown','missing','stale','offline','denied','loading','empty','failed','unavailable','planned']);
  const stateIcons=Object.freeze({active:'check',unknown:'help',missing:'document',stale:'warning',offline:'link',denied:'lock',loading:'refresh',empty:'info',failed:'error',unavailable:'info',planned:'document'});
  // Only trusted code supplies tags/classes. Peer/model/descriptor text is inert.
  function element(document,tag,className,text){const node=document.createElement(tag);if(className)node.className=className;if(text!==undefined)node.textContent=typeof text==='string'?text.slice(0,512):typeof text==='boolean'||typeof text==='number'&&Number.isFinite(text)?String(text):'';return node;}
  function button(document,label,scope,activate,{primary=false,kind='secondary',icon=null,disabledReason=null}={}){
    const variant=primary?'primary':['primary','secondary','danger','quiet'].includes(kind)?kind:'secondary';
    const node=element(document,'button','nm-button nm-button-'+variant);node.type='button';
    if(icon)node.append(I.create(document,icon));node.append(element(document,'span','nm-button-label',label));
    if(disabledReason){node.disabled=true;node.title=String(disabledReason).slice(0,512);node.setAttribute('aria-description',node.title);}
    scope.listen(node,'click',event=>{if(!node.disabled&&node.getAttribute('aria-disabled')!=='true')activate(event);});return node;
  }
  function setButtonLabel(node,label){const target=node.querySelector('.nm-button-label');if(target)target.textContent=String(label).slice(0,128);}
  function iconButton(document,label,icon,scope,activate,options={}){const node=button(document,label,scope,activate,{...options,icon});node.classList.add('nm-icon-button');node.setAttribute('aria-label',String(label).slice(0,128));node.title=String(label).slice(0,128);node.querySelector('.nm-button-label').classList.add('nm-sr-only');return node;}
  function status(document,state,label){if(!states.has(state))state='unknown';const node=element(document,'span','nm-status');node.dataset.state=state;node.append(I.create(document,stateIcons[state],{size:16}),element(document,'span','nm-status-label',label||state));return node;}
  function card(document,title,description,{icon=null}={}){const node=element(document,'section','nm-card'),heading=element(document,'h2','nm-card-title');if(icon)heading.append(I.create(document,icon));heading.append(element(document,'span','',title));node.append(heading);if(description)node.append(element(document,'p','nm-description',description));return node;}
  function empty(document,title,detail,state='empty',{illustration='resources-empty',icon=null}={}){const node=card(document,title,detail,{icon});node.classList.add('nm-empty');node.prepend(I.create(document,illustration,{size:96}));node.append(status(document,state));return node;}
  function toolbar(document,label,start=[],end=[]){const node=element(document,'div','nm-toolbar');node.setAttribute('role','toolbar');node.setAttribute('aria-label',label);const leading=element(document,'div','nm-toolbar-group'),trailing=element(document,'div','nm-toolbar-group');leading.append(...start);trailing.append(...end);node.append(leading,trailing);return node;}
  return Object.freeze({element,button,setButtonLabel,iconButton,status,card,empty,toolbar});
});
