(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUIForms=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,integer,life,notify}=S;let sequence=0;
  function frame(document,options,parentScope){
    const element=C.element(document,'div','nm-field'),scope=life(element,parentScope),id='nm-field-'+(++sequence);
    const label=C.element(document,'label','nm-field-label',text(options.label,128)),help=C.element(document,'p','nm-field-help',text(options.help));
    const error=C.element(document,'p','nm-field-error'),reason=C.element(document,'p','nm-field-reason');
    help.id=id+'-help';error.id=id+'-error';reason.id=id+'-reason';error.setAttribute('aria-live','polite');error.hidden=true;help.hidden=!help.textContent;reason.hidden=true;
    let control,disabled=!!options.disabled,pending=!!options.pending,errorText='',disabledReason=text(options.disabledReason);
    function render(){
      if(!control)return;control.disabled=disabled||pending;control.setAttribute('aria-invalid',errorText?'true':'false');
      element.setAttribute('aria-busy',pending?'true':'false');
      const message=pending?'Waiting for the current action.':disabled?disabledReason:'';
      reason.textContent=message;reason.hidden=!message;
      const ids=[!help.hidden&&help.id,errorText&&error.id,message&&reason.id].filter(Boolean);
      if(ids.length)control.setAttribute('aria-describedby',ids.join(' '));else control.removeAttribute('aria-describedby');
    }
    return {element,scope,label,help,error,reason,id,
      bind(node){control=node;node.id=id;label.htmlFor=id;element.append(label,node,help,error,reason);render();},
      blocked(){return scope.closed||disabled||pending;},
      setError(value){if(scope.closed)return;const next=text(value);if(next!==errorText){errorText=next;error.textContent=next;}error.hidden=!errorText;render();},
      setDisabled(value,why){if(scope.closed)return;disabled=!!value;if(why!==undefined)disabledReason=text(why);render();},
      setPending(value){if(scope.closed)return;pending=!!value;render();}
    };
  }
  function field(document,options={},parentScope){
    const f=frame(document,options,parentScope),input=C.element(document,options.multiline?'textarea':'input','nm-input');
    const maxLength=integer(options.maxLength,512,1,8192);
    if(!options.multiline)input.type=['text','search','email','password','url','tel','number'].includes(options.type)?options.type:'text';
    input.maxLength=maxLength;input.placeholder=text(options.placeholder,128);input.required=!!options.required;
    input.setAttribute('aria-required',input.required?'true':'false');input.value=text(options.value,maxLength);f.bind(input);
    function value(){return text(input.value,maxLength);}
    f.scope.listen(input,'input',event=>{if(!f.blocked()){input.value=value();notify(options.onInput,value(),event);}});
    f.scope.listen(input,'change',event=>{if(!f.blocked()){input.value=value();notify(options.onChange,value(),event);}});
    return Object.freeze({element:f.element,input,getValue:value,setValue(value){if(!f.scope.closed)input.value=text(value,maxLength);},setError:f.setError,setDisabled:f.setDisabled,setPending:f.setPending,dispose:()=>f.scope.dispose()});
  }
  function select(document,options={},parentScope){
    const choices=options.choices||[];
    if(!Array.isArray(choices)||choices.length>256)throw RangeError('At most 256 choices are supported');
    const values=new Map(),copied=choices.map(choice=>{
      if(!choice||typeof choice.value!=='string'||!choice.value||choice.value.length>128||values.has(choice.value))throw TypeError('Each choice needs a unique bounded value');
      const item={value:choice.value,label:text(choice.label,128),disabled:!!choice.disabled};values.set(item.value,item);return item;
    });
    const f=frame(document,options,parentScope),input=C.element(document,'select','nm-input');
    input.required=!!options.required;input.setAttribute('aria-required',input.required?'true':'false');
    const placeholder=C.element(document,'option','',text(options.placeholder,128)||'Select an option');placeholder.value='';input.append(placeholder);
    for(const item of copied){const node=C.element(document,'option','',item.label);node.value=item.value;node.disabled=item.disabled;input.append(node);}
    function setValue(value){if(!f.scope.closed)input.value=values.has(value)&&!values.get(value).disabled?value:'';}
    setValue(options.value);f.bind(input);
    f.scope.listen(input,'change',event=>{if(f.blocked())return;const choice=values.get(input.value);if(!choice||choice.disabled){input.value='';return;}notify(options.onChange,choice.value,event);});
    return Object.freeze({element:f.element,input,getValue:()=>input.value,setValue,setError:f.setError,setDisabled:f.setDisabled,setPending:f.setPending,dispose:()=>f.scope.dispose()});
  }
  function toggle(document,options={},parentScope){
    const f=frame(document,{...options,help:options.description||options.help},parentScope);
    let checked=!!options.checked;
    const input=C.button(document,'',f.scope,event=>{if(!f.blocked()){checked=!checked;render();notify(options.onChange,checked,event);}});
    input.classList.add('nm-toggle');input.setAttribute('role','switch');input.setAttribute('aria-label',text(options.label,128));
    function render(){input.setAttribute('aria-checked',checked?'true':'false');C.setButtonLabel(input,checked?'On':'Off');}
    f.bind(input);render();
    return Object.freeze({element:f.element,input,getChecked:()=>checked,setChecked(value){if(!f.scope.closed){checked=!!value;render();}},setError:f.setError,setDisabled:f.setDisabled,setPending:f.setPending,dispose:()=>f.scope.dispose()});
  }
  return Object.freeze({field,select,toggle});
});
