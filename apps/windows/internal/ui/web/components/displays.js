(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUIDisplays=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,integer,life}=S;
  function gaugeState(value,min=0,max=100){const known=typeof value==='number'&&Number.isFinite(value)&&typeof min==='number'&&Number.isFinite(min)&&typeof max==='number'&&Number.isFinite(max)&&max>min&&value>=min&&value<=max;return Object.freeze({known,value:known?value:null,min,max});}
  function gauge(document,options={},parentScope){
    const element=C.element(document,'div','nm-gauge'),scope=life(element,parentScope),label=C.element(document,'span','nm-field-label',text(options.label,128)||'Reading'),valueLabel=C.element(document,'strong','nm-gauge-value'),meter=C.element(document,'meter'),detail=C.element(document,'p','nm-description');
    meter.setAttribute('aria-label',label.textContent);element.append(label,valueLabel,meter,detail);
    function update(value,settings={}){if(scope.closed)return;const min=settings.min??options.min??0,max=settings.max??options.max??100,state=gaugeState(value,min,max);
      meter.hidden=!state.known;valueLabel.textContent=state.known?text(value)+(text(settings.unit??options.unit,32)?' '+text(settings.unit??options.unit,32):''):'Unknown';
      if(state.known){meter.min=min;meter.max=max;meter.value=value;meter.setAttribute('aria-valuetext',valueLabel.textContent);}
      else{meter.removeAttribute('value');meter.removeAttribute('aria-valuetext');}
      detail.textContent=text(settings.description??options.description);detail.hidden=!detail.textContent;element.dataset.state=state.known?'active':'unknown';
    }update(options.value);return Object.freeze({element,update,dispose:()=>scope.dispose()});
  }
  // Deliberately ignores getters, toJSON and custom object prototypes. This is a
  // bounded text projection of already-owned data, never an HTML/JSON evaluator.
  function formatStructured(value,options={}){
    const maxDepth=integer(options.maxDepth,4,1,8),maxEntries=integer(options.maxEntries,80,1,500),maxChars=integer(options.maxChars,4096,64,16384);
    let output='',entries=0,truncated=false;const seen=new WeakSet();
    function emit(part){if(output.length>=maxChars){truncated=true;return;}const room=maxChars-output.length;if(part.length>room){output+=part.slice(0,room);truncated=true;}else output+=part;}
    function quoted(value){return JSON.stringify(value.slice(0,maxChars));}
    function visit(item,depth){
      if(output.length>=maxChars){truncated=true;return;}
      if(item===null){emit('null');return;}if(item===undefined){emit('[Missing]');return;}
      if(typeof item==='string'){emit(quoted(item));if(item.length>maxChars)truncated=true;return;}
      if(typeof item==='boolean'){emit(String(item));return;}if(typeof item==='number'){emit(Number.isFinite(item)?String(item):'[Unknown number]');return;}
      if(typeof item!=='object'){emit('[Unsupported value]');return;}
      if(seen.has(item)){emit('[Circular reference]');return;}if(depth>=maxDepth){emit('[Depth limit]');truncated=true;return;}
      const array=Array.isArray(item),prototype=Object.getPrototypeOf(item);
      if(!array&&prototype!==Object.prototype&&prototype!==null){emit('[Unsupported object]');return;}
      seen.add(item);emit(array?'[':'{');
      const keys=array?null:Object.getOwnPropertyNames(item),count=array?Object.getOwnPropertyDescriptor(item,'length').value:keys.length;
      for(let index=0;index<count;index++){
        if(entries>=maxEntries||output.length>=maxChars){if(index)emit(', ');emit('[Entry limit]');truncated=true;break;}
        if(index)emit(', ');entries++;const key=array?String(index):keys[index],descriptor=Object.getOwnPropertyDescriptor(item,key);
        if(!array){emit(quoted(key));emit(': ');}
        if(!descriptor)emit('[Missing]');else if(!('value'in descriptor))emit('[Accessor omitted]');else visit(descriptor.value,depth+1);
      }emit(array?']':'}');seen.delete(item);
    }
    try{visit(value,0);}catch{output='[Value unavailable]';truncated=true;}
    if(truncated&&output.length>=maxChars)output=output.slice(0,maxChars-1)+'…';
    return Object.freeze({text:output,truncated});
  }
  function structured(document,options={},parentScope){
    const element=C.element(document,'section','nm-structured'),scope=life(element,parentScope),label=C.element(document,'h3','nm-field-label',text(options.label,128)||'Structured text'),pre=C.element(document,'pre'),notice=C.element(document,'p','nm-description');
    pre.tabIndex=0;pre.setAttribute('aria-label',label.textContent);element.append(label,pre,notice);
    function update(value){if(scope.closed)return;const result=formatStructured(value,options);pre.textContent=result.text;notice.textContent=result.truncated?'Partial view: display limit reached.':'';notice.hidden=!result.truncated;}
    update(options.value);return Object.freeze({element,update,dispose:()=>scope.dispose()});
  }
  function log(document,options={},parentScope){
    const element=C.element(document,'section','nm-log'),scope=life(element,parentScope),heading=C.element(document,'div','nm-log-heading'),title=C.element(document,'h3','nm-field-label',text(options.label,128)||'Log view'),count=C.element(document,'p','nm-description'),pre=C.element(document,'pre');
    const maxEntries=integer(options.maxEntries,100,1,500),maxChars=integer(options.maxChars,12000,512,32768);let lines=[],characters=0,omitted=0;
    pre.setAttribute('role','log');pre.setAttribute('aria-live','off');pre.setAttribute('aria-label',title.textContent);pre.tabIndex=0;
    const clear=C.button(document,'Clear view',scope,()=>{if(scope.closed)return;lines=[];characters=0;omitted=0;render();},{kind:'quiet',icon:'close'});
    heading.append(title,clear);element.append(heading,pre,count);
    function render(){pre.textContent=lines.length?lines.join('\n'):'No entries in this view.';count.textContent=lines.length+' visible entries'+(omitted?' · '+omitted+' earlier entries omitted':'');clear.disabled=!lines.length;}
    function append(entry){if(scope.closed)return false;
      const value=typeof entry==='string'?{message:entry}:entry||{},level=['info','warning','error','debug'].includes(value.level)?value.level:'info';
      const time=text(value.time,64),message=text(value.message,2048).replace(/[\r\n]+/g,' '),rawLine=(time?'['+time+'] ':'')+level.toUpperCase()+' '+message,line=rawLine.length>=maxChars?rawLine.slice(0,maxChars-2)+'…':rawLine;
      lines.push(line);characters+=line.length+1;
      while(lines.length>maxEntries||characters>maxChars){characters-=lines.shift().length+1;omitted++;}
      render();return true;
    }render();return Object.freeze({element,append,getCount:()=>lines.length,dispose:()=>scope.dispose()});
  }
  function stat(document,options={},parentScope){
    const element=C.element(document,'div','nm-stat'),scope=life(element,parentScope),label=C.element(document,'span','nm-description',text(options.label,128)),value=C.element(document,'strong','nm-stat-value'),detail=C.element(document,'span','nm-description');element.append(label,value,detail);
    function update(next,description){if(scope.closed)return;const projected=text(next,128),known=next!==null&&next!==undefined&&projected!=='';value.textContent=known?projected:'Unknown';element.dataset.state=known?'active':'unknown';detail.textContent=text(description);detail.hidden=!detail.textContent;}
    update(options.value,options.description);return Object.freeze({element,update,dispose:()=>scope.dispose()});
  }
  return Object.freeze({gauge,gaugeState,structured,formatStructured,log,stat});
});
