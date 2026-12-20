(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./support.js'));else root.NearMitraUISurfaces=factory(root.NearMitraUIComponentSupport);})(globalThis,S=>{
  'use strict';
  const {C,text,integer,life}=S;
  function media(document,options={},parentScope){
    const element=C.element(document,'section','nm-media-frame'),scope=life(element,parentScope),heading=C.element(document,'h3','nm-field-label',text(options.label,128)||'Media display'),viewport=C.element(document,'div','nm-media-viewport'),placeholder=C.element(document,'div','nm-media-placeholder'),note=C.element(document,'p','nm-description','Playback, capture and resource ownership remain with the existing controller.');
    let borrowed=null,origin=null,marker=null;
    const message=C.element(document,'p','nm-description',text(options.description)||'No controller-owned media element is attached.');placeholder.append(message);viewport.append(placeholder);element.append(heading,viewport,note);
    function setState(state,description){
      if(scope.closed)return false;if(marker)marker.remove();const safeState=['active','unknown','missing','stale','offline','denied','loading','empty','failed','unavailable','planned'].includes(state)?state:'unknown';
      marker=C.status(document,safeState);placeholder.prepend(marker);if(description!==undefined)message.textContent=text(description);element.dataset.state=safeState;return true;
    }
    function detach(){
      const node=borrowed;if(!node)return null;
      borrowed=null;const previous=origin;origin=null;
      // Borrow presentation only. Never seize a node already handed to another
      // owner, stop playback, inspect tracks or change any source attribute.
      if(node.parentNode===viewport){if(previous.parent){if(previous.next&&previous.next.parentNode===previous.parent)previous.parent.insertBefore(node,previous.next);else previous.parent.append(node);}else node.remove();}
      placeholder.hidden=false;if(!scope.closed)setState('unavailable','No controller-owned media element is attached.');return node;
    }
    function attach(node){
      if(scope.closed)return false;
      if(!node||node.nodeType!==1||node.ownerDocument!==document||!['VIDEO','AUDIO'].includes(node.tagName))throw TypeError('An existing same-document audio or video element is required');
      if(node===borrowed)return true;detach();origin={parent:node.parentNode,next:node.nextSibling};borrowed=node;viewport.append(node);placeholder.hidden=true;setState('active','Controller display attached.');return true;
    }
    scope.own(detach);setState(options.state||'unavailable');
    return Object.freeze({element,attach,detach,setState,getAttached:()=>borrowed,dispose:()=>scope.dispose()});
  }
  function textState(value,maxChars=8192){
    const limit=integer(maxChars,8192,128,32768);
    if(value===null||value===undefined)return Object.freeze({state:'unknown',text:'No text available.',truncated:false});
    if(typeof value!=='string')throw TypeError('Text frames accept inert text strings only');
    if(!value.length)return Object.freeze({state:'empty',text:'No text in this result.',truncated:false});
    return Object.freeze({state:'active',text:value.length>limit?value.slice(0,limit-1)+'…':value,truncated:value.length>limit});
  }
  function textFrame(document,options={},parentScope){
    const kind=options.kind==='terminal'?'terminal':'ai',element=C.element(document,'section','nm-text-frame nm-text-frame-'+kind),scope=life(element,parentScope),heading=C.element(document,'h3','nm-field-label',text(options.label,128)||(kind==='terminal'?'Terminal text':'AI result text')),pre=C.element(document,'pre'),notice=C.element(document,'p','nm-description');
    const maxChars=integer(options.maxChars,8192,128,32768);let current=textState(options.value,maxChars);
    pre.tabIndex=0;pre.setAttribute('aria-label',heading.textContent);pre.setAttribute('aria-live','off');element.append(heading,pre,notice);
    function render(){pre.textContent=current.text;element.dataset.state=current.state;notice.textContent=current.truncated?'Partial text: display limit reached.':kind==='terminal'?'Text display only. No shell, process or command input is connected.':'Model text is inert. It cannot grant permissions or dispatch actions.';}
    render();return Object.freeze({element,setText(value){if(scope.closed)return false;const candidate=textState(value,maxChars);current=candidate;render();return true;},getState:()=>current.state,dispose:()=>scope.dispose()});
  }
  return Object.freeze({media,text:textFrame,textState});
});
