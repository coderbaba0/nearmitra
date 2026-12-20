(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../components/primitives.js'),require('../../../components/dialog.js'));else root.NearMitraUIGatewayDialog=factory(root.NearMitraUIComponents,root.NearMitraUIDialog);})(globalThis,(C,Dialog)=>{
  'use strict';
  // Existing saved gateway configuration only. Endpoints live in this explicit
  // editor; they are never presentation bindings, layout records or diagnostics.
  const keys=Object.freeze(['sensor_url','nfc_url','scale_url']);
  function draft(value){if(!value||typeof value!=='object'||Array.isArray(value)||!Array.isArray(value.relays)||value.relays.length!==4||!value.relays.every(v=>typeof v==='string')||!keys.every(k=>typeof value[k]==='string'))return null;return {relays:[...value.relays],...Object.fromEntries(keys.map(k=>[k,value[k]]))};}
  function open(document,{config,host,onSave,onClose=()=>{}}={},parentScope){
    const initial=draft(config);if(!initial||typeof onSave!=='function')return null;
    const content=C.element(document,'div','nm-gateway-fields'),fields=[];
    for(const [key,label,index]of [['sensor_url','Sensor endpoint'],['nfc_url','NFC endpoint'],['scale_url','Scale endpoint'],...Array.from({length:4},(_,i)=>['relays','Relay '+(i+1)+' endpoint',i])]){
      const field=C.element(document,'label','nm-gateway-field'),caption=C.element(document,'span','',label),input=C.element(document,'input');input.type='text';input.inputMode='url';input.autocomplete='off';input.spellcheck=false;input.maxLength=8192;input.dataset.gatewayField=key==='relays'?'relay-'+index:key;input.value=key==='relays'?initial.relays[index]:initial[key];field.append(caption,input);content.append(field);fields.push({key,index,input});
    }
    const note=C.element(document,'p','nm-gateway-note','Empty fields leave that endpoint unconfigured. Saving changes configuration; device tests remain separate explicit actions.'),error=C.element(document,'p','nm-field-error');error.setAttribute('role','alert');error.hidden=true;content.append(note,error);
    const clear=()=>{for(const field of fields)field.input.value='';initial.relays.fill('');for(const key of keys)initial[key]='';};
    const dialog=Dialog.create(document,{title:'Configure HTTP gateway',description:'Review existing sensor, NFC, scale and relay endpoints.',content,confirmLabel:'Save configuration',onConfirm:async()=>{
      const value={relays:['','','',''],sensor_url:'',nfc_url:'',scale_url:''};for(const field of fields){const text=field.input.value;if(field.key==='relays')value.relays[field.index]=text;else value[field.key]=text;}
      error.hidden=true;let result;try{result=await onSave(value);}catch(_){result={status:'failed'};}
      if(result?.status==='ok')return true;
      error.textContent=result?.status==='conflict'?'The saved configuration changed. Your draft is retained; close and reopen this review before saving.':result?.status==='denied'?'Local access or configuration input was rejected. Review the fields and current application access.':result?.status==='busy'?'Another operation is pending. Wait for its actual completion.':'Saving was not confirmed. Your draft is retained; review the current saved state before trying again.';error.hidden=false;return false;
    }},parentScope);
    dialog.element.classList.add('nm-gateway-dialog');(host?.nodeType===1?host:document.querySelector?.('[data-nm-ui]')||document.body).append(dialog.element);
    let closed=false;const dispose=()=>{if(closed)return;closed=true;clear();dialog.dispose();dialog.element.remove();onClose();};dialog.element.addEventListener('close',dispose,{once:true});parentScope?.own(dispose);
    if(!dialog.open()){dispose();return null;}return Object.freeze({element:dialog.element,close:()=>dialog.close(),dispose});
  }
  return Object.freeze({open});
});
