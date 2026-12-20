(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUIDialog=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,life,notify}=S;let sequence=0;
  function create(document,options={},parentScope){
    const element=C.element(document,'dialog','nm-dialog'),scope=life(element,parentScope),id='nm-dialog-'+(++sequence);
    const heading=C.element(document,'h2','nm-dialog-title',text(options.title,128)),description=C.element(document,'p','nm-description',text(options.description));
    heading.id=id+'-title';description.id=id+'-description';element.setAttribute('aria-labelledby',heading.id);
    if(description.textContent)element.setAttribute('aria-describedby',description.id);else description.hidden=true;
    const body=C.element(document,'div','nm-dialog-body'),footer=C.element(document,'div','nm-dialog-actions'),error=C.element(document,'p','nm-field-error'),pendingNote=C.element(document,'p','nm-description');
    error.setAttribute('role','alert');error.hidden=true;pendingNote.textContent='The action is pending. Closing this dialog does not prove that the operation stopped.';pendingNote.hidden=true;
    if(options.content&&typeof options.content==='object'&&options.content.nodeType===1)body.append(options.content);else if(options.content!==undefined)body.textContent=text(options.content,4096);
    let invoker=null,manualPending=false,pendingPromise=null,generation=0;
    function isPending(){return manualPending||pendingPromise!==null;}
    function renderPending(){const pending=isPending();confirm.disabled=pending;element.setAttribute('aria-busy',pending?'true':'false');pendingNote.hidden=!pending;}
    function failed(){if(scope.closed)return;error.textContent='The action did not complete. Review its current state before trying again.';error.hidden=false;}
    const cancel=C.button(document,text(options.cancelLabel,64)||'Cancel',scope,()=>cancelAction());
    const confirm=C.button(document,text(options.confirmLabel,64)||'Apply',scope,()=>{
      if(scope.closed||isPending()||!element.open)return;
      // The controller retains actual work. A returned Promise keeps this view
      // pending until it settles; cancellation/disposal never implies completion.
      error.hidden=true;const epoch=generation;
      try{
        const result=notify(options.onConfirm);
        if(result&&typeof result.then==='function'){
          const owned=Promise.resolve(result);pendingPromise=owned;renderPending();
          owned.then(value=>settled(owned,epoch,true,value),()=>settled(owned,epoch,false));
        }else if(result!==false)close();
      }catch{failed();}
    },{kind:options.danger?'danger':'primary'});
    footer.append(cancel,confirm);element.append(heading,description,body,error,pendingNote,footer);cancel.autofocus=true;
    function settled(owned,epoch,success,value){
      if(pendingPromise!==owned)return;pendingPromise=null;if(scope.closed)return;renderPending();
      if(epoch!==generation||!element.open)return;
      if(!success)failed();else if(value!==false)close();
    }
    function close(){if(!element.open)return false;element.close();restoreFocus();return true;}
    function restoreFocus(){const target=invoker;invoker=null;if(target&&target.isConnected&&typeof target.focus==='function')target.focus();}
    function cancelAction(){if(scope.closed||!element.open)return;close();notify(options.onCancel);}
    scope.listen(element,'cancel',event=>{event.preventDefault();cancelAction();});
    scope.listen(element,'close',()=>{generation++;restoreFocus();});
    scope.listen(element,'keydown',event=>{
      if(scope.closed||!element.open)return;
      if(event.key==='Escape'){event.preventDefault();event.stopPropagation();cancelAction();return;}
      if(event.key!=='Tab')return;
      const focusable=Array.from(element.querySelectorAll('button,input,select,textarea,a[href],[tabindex]')).filter(node=>{
        if(node.disabled||node.tabIndex<0)return false;
        for(let parent=node;parent&&parent!==element;parent=parent.parentElement){if(parent.hidden||parent.inert)return false;}
        return !node.getClientRects||node.getClientRects().length>0;
      });
      if(!focusable.length){event.preventDefault();element.focus();return;}
      const first=focusable[0],last=focusable[focusable.length-1],current=document.activeElement;
      if(event.shiftKey&&(current===first||!element.contains(current))){event.preventDefault();last.focus();}
      else if(!event.shiftKey&&(current===last||!element.contains(current))){event.preventDefault();first.focus();}
    });
    scope.own(()=>{if(element.open)element.close();restoreFocus();});
    return Object.freeze({element,confirm,cancel,open(){
      if(scope.closed||element.open)return false;
      if(!element.isConnected||typeof element.showModal!=='function')return false;
      invoker=document.activeElement;generation++;error.hidden=true;element.showModal();renderPending();cancel.focus();return true;
    },close,setPending(value){if(scope.closed)return;manualPending=!!value;renderPending();},dispose:()=>scope.dispose()});
  }
  return Object.freeze({create});
});
