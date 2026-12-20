(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../assets/icons/registry.js'));else root.NearMitraUIBrandMark=factory(root.NearMitraUIIcons);})(globalThis,defaultIcons=>{
  'use strict';
  const namespace='http://www.w3.org/2000/svg';
  function tag(node){return String(node.localName||node.tagName||'').toLowerCase();}
  // Read only the fixed line grammar of the installed trusted network icon.
  // Geometry stays owned by its existing registry asset, not a second logo copy.
  function lines(value){
    if(typeof value!=='string')return null;
    const segments=value.match(/M[^M]+/g);
    if(!segments||segments.length!==3)return null;
    const result=[];
    for(const segment of segments){
      const match=/^M([\d.]+)\s+([\d.]+)(?:L([\d.]+)\s+([\d.]+)|H([\d.]+))$/.exec(segment.trim());
      if(!match)return null;
      const points=[Number(match[1]),Number(match[2]),Number(match[3]??match[5]),Number(match[4]??match[2])];
      if(!points.every(point=>Number.isFinite(point)&&point>=0&&point<=48))return null;
      result.push(points);
    }
    return result;
  }
  function create(document,scope,{icons=defaultIcons}={}){
    if(!scope||scope.closed||typeof scope.own!=='function'||typeof scope.listen!=='function')throw TypeError('Live brand presentation scope required');
    const svg=icons.create(document,'network',{size:48});
    svg.classList.add('nm-brand-mark');svg.dataset.animation='static';
    scope.own(()=>svg.remove());
    const wire=[...svg.children].find(node=>tag(node)==='path'),nodes=[...svg.children].filter(node=>tag(node)==='circle'),edges=lines(wire?.getAttribute('d'));
    // An updated asset may use different geometry. Its passive original remains
    // usable rather than guessing an animation or replacing the trusted asset.
    const centers=nodes.map(node=>['cx','cy','r'].map(name=>Number(node.getAttribute(name))));
    if(nodes.length!==3||!edges||!centers.every(([x,y,r])=>[x,y,r].every(value=>Number.isFinite(value)&&value>=0&&value<=48)&&r>0))return svg;
    function shape(name,attributes,className){const node=document.createElementNS(namespace,name);for(const [key,value]of Object.entries(attributes))node.setAttribute(key,String(value));node.classList.add(className);return node;}
    // Keep the original open mark. Small centered LEDs add decoration without
    // a background plate or changing the trusted node/wire geometry.
    wire.classList.add('nm-brand-wire');
    for(const [index,name]of ['top','left','right'].entries()){
      nodes[index].classList.add('nm-brand-node','nm-brand-node-'+name);
      nodes[index].setAttribute('fill','none');
      const [cx,cy,r]=centers[index],lens=shape('circle',{cx,cy,r:Number((r*.25).toFixed(3)),fill:'currentColor'},'nm-brand-led'),highlight=shape('circle',{cx,cy,r:Number((r*.065).toFixed(3)),fill:'currentColor'},'nm-brand-led-highlight');
      lens.classList.add('nm-brand-led-'+name);highlight.classList.add('nm-brand-led-highlight-'+name);svg.append(lens,highlight);
    }
    const sequence=[edges[0],edges[2],[edges[1][2],edges[1][3],edges[1][0],edges[1][1]]];
    for(let i=0;i<sequence.length;i++){
      const [x1,y1,x2,y2]=sequence[i],signal=document.createElementNS(namespace,'path');
      signal.setAttribute('d','M'+x1+' '+y1+'L'+x2+' '+y2);
      signal.setAttribute('pathLength','100');signal.setAttribute('fill','none');
      signal.setAttribute('stroke','currentColor');signal.setAttribute('stroke-width','2.5');signal.setAttribute('stroke-linecap','round');
      signal.classList.add('nm-brand-signal','nm-brand-signal-'+(i+1));svg.append(signal);
    }
    svg.dataset.animation='signal';
    function visibility(){svg.dataset.paused=document.visibilityState==='hidden'?'true':'false';}
    scope.listen(document,'visibilitychange',visibility);visibility();
    return svg;
  }
  return Object.freeze({create});
});
