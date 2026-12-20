(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUISidebarWave=factory();})(globalThis,()=>{
  'use strict';
  const ns='http://www.w3.org/2000/svg';let sequence=0;
  // Decorative source-owned geometry; never accepts imported SVG or schema data.
  function mount(document,parent,scope){
    const node=document.createElementNS(ns,'svg'),id='nm-sidebar-wave-'+(++sequence);
    const make=(tag,attributes)=>{const item=document.createElementNS(ns,tag);for(const [key,value]of Object.entries(attributes))item.setAttribute(key,value);return item;};
    node.classList.add('nm-sidebar-wave');node.setAttribute('viewBox','0 0 260 72');node.setAttribute('preserveAspectRatio','none');node.setAttribute('aria-hidden','true');node.setAttribute('focusable','false');
    const defs=make('defs',{}),gradient=make('linearGradient',{id,x1:'0%',y1:'0%',x2:'100%',y2:'0%'});
    for(const [offset,color]of [['0%','#2878ff'],['50%','#3cdcff'],['100%','#2878ff']])gradient.append(make('stop',{offset,'stop-color':color}));defs.append(gradient);node.append(defs);
    const shape='M-12 55 C48 82 94 4 162 25 S240 59 278 11';
    for(const name of ['glow','line','signal']){const path=make('path',{d:shape,fill:'none',stroke:'url(#'+id+')','pathLength':'260'});path.classList.add('nm-sidebar-wave-'+name);node.append(path);}
    function visibility(){node.dataset.paused=String(document.visibilityState==='hidden');}visibility();if(typeof document.addEventListener==='function')scope.listen(document,'visibilitychange',visibility);scope.own(()=>node.remove());parent.append(node);return node;
  }
  return Object.freeze({mount});
});
