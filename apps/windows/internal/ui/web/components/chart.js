(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUIChart=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,life}=S,namespace='http://www.w3.org/2000/svg',MAX_POINTS=120;let sequence=0;
  function pointsOf(points){
    if(!Array.isArray(points)||points.length>MAX_POINTS)throw RangeError('A chart supports at most 120 samples');
    const copied=[];
    for(let index=0;index<points.length;index++){
      const descriptor=Object.getOwnPropertyDescriptor(points,String(index));
      if(descriptor&&!('value'in descriptor))throw TypeError('Chart samples cannot be accessors');
      const value=descriptor?.value;
      if(value!==null&&value!==undefined&&(typeof value!=='number'||!Number.isFinite(value)))throw TypeError('Chart readings must be finite numbers or missing');
      copied.push(value??null);
    }return Object.freeze(copied);
  }
  function project(points){
    const values=pointsOf(points),known=values.filter(value=>value!==null),state=!values.length?'empty':known.length?'active':'unknown';
    if(!known.length)return Object.freeze({state,values,knownCount:0,min:null,max:null,segments:Object.freeze([])});
    const min=Math.min(...known),max=Math.max(...known),scale=Math.max(Math.abs(min),Math.abs(max));
    const low=scale?min/scale:0,range=scale?max/scale-low:0,segments=[];let segment=[];
    for(let index=0;index<values.length;index++){
      const value=values[index];
      if(value===null){if(segment.length)segments.push(Object.freeze(segment));segment=[];continue;}
      const ratio=range?Math.min(1,Math.max(0,(value/scale-low)/range)):.5;
      const point=Object.freeze({x:18+(values.length>1?index/(values.length-1):.5)*604,y:18+(1-ratio)*144});segment.push(point);
    }
    if(segment.length)segments.push(Object.freeze(segment));
    return Object.freeze({state,values,knownCount:known.length,min,max,segments:Object.freeze(segments)});
  }
  function create(document,options={},parentScope){
    let current=project(options.points||[]);
    const element=C.element(document,'figure','nm-chart'),scope=life(element,parentScope),label=C.element(document,'figcaption','nm-field-label',text(options.label,128)||'Saved sample chart'),summary=C.element(document,'p','nm-description'),marker=C.element(document,'div','nm-chart-state'),svg=document.createElementNS(namespace,'svg');
    const titleId='nm-chart-'+(++sequence);svg.setAttribute('viewBox','0 0 640 180');svg.setAttribute('role','img');svg.setAttribute('aria-labelledby',titleId);svg.setAttribute('focusable','false');svg.classList.add('nm-chart-plot');
    const details=C.element(document,'details','nm-chart-values'),detailsLabel=C.element(document,'summary','','View sample values'),list=C.element(document,'ol');details.append(detailsLabel,list);element.append(label,marker,svg,summary,details);
    function shape(tag,attributes){const node=document.createElementNS(namespace,tag);for(const [key,value]of Object.entries(attributes))node.setAttribute(key,String(value));return node;}
    function render(){
      svg.replaceChildren();marker.replaceChildren();list.replaceChildren();element.dataset.state=current.state;if(current.state==='active')svg.removeAttribute('hidden');else svg.setAttribute('hidden','');details.hidden=!current.values.length;
      const unit=text(options.unit,32),suffix=unit?' '+unit:'';
      if(current.state==='empty'){marker.append(C.status(document,'empty','No samples'));summary.textContent='No sample series has been supplied.';}
      else if(current.state==='unknown'){marker.append(C.status(document,'unknown','Readings unknown'));summary.textContent=current.values.length+' supplied samples have no known reading.';}
      else{
        const missing=current.values.length-current.knownCount;summary.textContent=current.knownCount+' known readings'+(missing?', '+missing+' unknown':'')+' · Range '+current.min+'–'+current.max+suffix+'.';
        const title=shape('title',{id:titleId});title.textContent=label.textContent+'. '+summary.textContent;svg.append(title,shape('line',{x1:18,y1:162,x2:622,y2:162,class:'nm-chart-axis'}));
        for(const segment of current.segments){
          if(segment.length>1)svg.append(shape('polyline',{points:segment.map(point=>point.x.toFixed(2)+','+point.y.toFixed(2)).join(' '),class:'nm-chart-line',fill:'none'}));
          for(const point of segment)svg.append(shape('circle',{cx:point.x.toFixed(2),cy:point.y.toFixed(2),r:3,class:'nm-chart-point'}));
        }
      }
      for(const [index,value]of current.values.entries())list.append(C.element(document,'li','',String(index+1)+': '+(value===null?'Unknown':String(value)+suffix)));
    }render();
    return Object.freeze({element,setPoints(points){if(scope.closed)return false;const candidate=project(points);current=candidate;render();return true;},getState:()=>current.state,dispose:()=>scope.dispose()});
  }
  return Object.freeze({create,pointsOf,project,MAX_POINTS});
});
