(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./data.js'));else root.NearMitraUIIcons=factory(root.NearMitraUIIconData);})(globalThis,catalog=>{
  'use strict';
  const namespace='http://www.w3.org/2000/svg';
  const sizes=new Set([16,20,24,32,40,48,64,96,128,160]);
  const aliases=Object.freeze({desktop:'devices',windows:'nearmitra-windows',network:'nearmitra-connect',nfc:'nearmitra-nfc',proximity:'nearmitra-proximity',usb:'nearmitra-usb',memory:'nearmitra-memory',terminal:'nearmitra-terminal','desktop-phone':'nearmitra-device-pair','chat-bubbles':'nearmitra-chat','check-success':'nearmitra-check-success',funnel:'nearmitra-filter',play:'nearmitra-play',light:'nearmitra-light','phone-mic':'nearmitra-phone-mic',workflow:'nearmitra-workflow',drive:'nearmitra-drive'});
  const names=Object.freeze([...new Set([...Object.values(catalog).map(item=>item.id),...Object.keys(aliases)])]);
  function resolve(name,selected=false){
    if(typeof name!=='string'||!/^[a-z][a-z0-9-]{0,63}$/.test(name))name='help';
    name=aliases[name]||name;
    return catalog[name+'@'+(selected?'filled':'regular')]||catalog[name+'@regular']||catalog['help@regular'];
  }
  function create(document,name,{size=20,selected=false,label=null}={}){
    if(!sizes.has(size))throw RangeError('Unsupported icon size');
    const entry=resolve(name,selected);
    function construct(definition){const node=document.createElementNS(namespace,definition.tag);for(const [key,value]of Object.entries(definition.attributes))node.setAttribute(key,value);for(const child of definition.children)node.append(construct(child));return node;}
    const node=construct(entry.tree);node.setAttribute('viewBox',entry.viewBox);node.setAttribute('width',String(size));node.setAttribute('height',String(size));node.setAttribute('fill',entry.tree.attributes.fill||'currentColor');
    node.setAttribute('focusable','false');node.classList.add('nm-icon');node.dataset.icon=entry.id;
    if(typeof label==='string'&&label.length){node.setAttribute('role','img');node.setAttribute('aria-label',label.slice(0,128));}
    else node.setAttribute('aria-hidden','true');
    return node;
  }
  return Object.freeze({names,resolve,create});
});
