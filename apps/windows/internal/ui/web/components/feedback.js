(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUIFeedback=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,integer,life,notify}=S;
  function banner(document,options={},parentScope){
    const element=C.element(document,'div','nm-banner'),scope=life(element,parentScope),body=C.element(document,'div','nm-banner-body'),heading=C.element(document,'strong'),message=C.element(document,'p','nm-description');
    let marker=null;body.append(heading,message);element.append(body);
    if(options.dismissible){const dismiss=C.iconButton(document,'Dismiss message','close',scope,()=>{if(scope.closed)return;scope.dispose();notify(options.onDismiss);});element.append(dismiss);}
    function update(value={}){if(scope.closed)return;if(marker)marker.remove();const state=['active','unknown','missing','stale','offline','denied','loading','empty','failed','unavailable','planned'].includes(value.state)?value.state:'unknown';
      marker=C.status(document,state);element.prepend(marker);element.dataset.state=state;heading.textContent=text(value.title,128);message.textContent=text(value.message,1024);message.hidden=!message.textContent;
      element.setAttribute('role',['failed','denied'].includes(state)?'alert':'status');
    }update(options);return Object.freeze({element,update,dispose:()=>scope.dispose()});
  }
  function progressState(value,max=100){const known=typeof value==='number'&&Number.isFinite(value)&&typeof max==='number'&&Number.isFinite(max)&&max>0&&value>=0&&value<=max;return Object.freeze({known,value:known?value:null,max:typeof max==='number'&&Number.isFinite(max)&&max>0?max:100,percent:known?Math.round(value/max*100):null});}
  function progress(document,options={},parentScope){
    const element=C.element(document,'div','nm-progress'),scope=life(element,parentScope),heading=C.element(document,'div','nm-progress-heading'),label=C.element(document,'span','',text(options.label,128)||'Progress'),valueLabel=C.element(document,'span','nm-description'),bar=C.element(document,'progress'),description=C.element(document,'p','nm-description');
    bar.setAttribute('aria-label',label.textContent);heading.append(label,valueLabel);element.append(heading,bar,description);
    function update(value,max=100,detail){if(scope.closed)return;const state=progressState(value,max);bar.max=state.max;
      if(state.known){bar.value=state.value;valueLabel.textContent=state.percent+'%';}else{bar.removeAttribute('value');valueLabel.textContent='In progress';}
      description.textContent=text(detail);description.hidden=!description.textContent;bar.setAttribute('aria-valuetext',state.known?state.percent+' percent':'Completion unknown');
    }update(options.value,options.max,options.description);
    return Object.freeze({element,update,dispose:()=>scope.dispose()});
  }
  function toasts(document,options={},parentScope){
    const element=C.element(document,'section','nm-toasts'),scope=life(element,parentScope),limit=integer(options.limit,3,1,5),items=[];let sequence=0;
    element.setAttribute('aria-label',text(options.label,128)||'Notifications');
    function dismiss(id){const index=items.findIndex(item=>item.id===id);if(index<0)return false;items.splice(index,1)[0].view.dispose();return true;}
    function push(value={}){if(scope.closed)return null;while(items.length>=limit)dismiss(items[0].id);const id=++sequence;
      const view=banner(document,{...value,dismissible:true,onDismiss:()=>{const index=items.findIndex(item=>item.id===id);if(index>=0)items.splice(index,1);}},null);
      items.push({id,view});element.append(view.element);return id;
    }
    scope.own(()=>{for(const item of items.splice(0))item.view.dispose();});
    return Object.freeze({element,push,dismiss,getCount:()=>items.length,dispose:()=>scope.dispose()});
  }
  return Object.freeze({banner,progress,progressState,toasts});
});
