(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../components/primitives.js'),require('../components/forms.js'),require('../framework/lifecycle/scope.js').Scope,require('./home-layout.js'));else root.NearMitraUIHomeEditor=factory(root.NearMitraUIComponents,root.NearMitraUIForms,root.NearMitraUIScope.Scope,root.NearMitraUIHomeLayout);})(globalThis,(C,F,Scope,L)=>{
  'use strict';
  let sequence=0;
  const labels=Object.freeze({'summary-devices':'Device summary','summary-resources':'Resource summary','summary-sessions':'Session summary','summary-extensions':'Extension summary',devices:'Devices and Resources','quick-actions':'Quick Actions','saved-workspace':'Workspace and Agent',capabilities:'Capabilities',sessions:'Active Sessions','recent-activity':'Recent Activity'});
  function mount(document,canvas,parentScope,{workspace,nodes,onPreview=()=>{},onClose=()=>{}}){
    if(parentScope?.closed)throw Error('View disposed');
    const scope=new Scope(),element=C.element(document,'dialog','nm-dialog nm-home-layout-editor'),id='nm-home-editor-'+(++sequence),heading=C.element(document,'h2','nm-dialog-title','Customize Home'),description=C.element(document,'p','nm-description','Preview presentation changes here. Save applies this layout only; resource operations and permissions are unchanged.');
    heading.id=id+'-title';description.id=id+'-description';element.setAttribute('aria-labelledby',heading.id);element.setAttribute('aria-describedby',description.id);element.setAttribute('aria-modal','false');
    const note=C.element(document,'p','nm-home-editor-note'),error=C.element(document,'p','nm-field-error');error.setAttribute('role','alert');error.hidden=true;
    const body=C.element(document,'div','nm-home-editor-body'),widgetSection=C.element(document,'section','nm-home-editor-section'),sizeSection=C.element(document,'section','nm-home-editor-section'),history=C.element(document,'div','nm-home-editor-toolbar'),transfer=C.element(document,'details','nm-home-editor-transfer'),footer=C.element(document,'div','nm-dialog-actions');
    widgetSection.append(C.element(document,'h3','','Widget placement'));sizeSection.append(C.element(document,'h3','','Row sizes and column ratios'));const help=C.element(document,'p','nm-field-help','Use the move handles on Home, or select a widget and destination here. A focused handle also supports Arrow Up and Arrow Down.');help.id=id+'-move-help';widgetSection.append(help);
    let opened=false,invoker=null,baseRevision=0,draft=L.defaultLayout(),undo=[],redo=[],pending=false,generation=0,dragScope=null,dragSource=null;
    const nodeMap=nodes instanceof Map?nodes:new Map(L.WIDGET_IDS.map(key=>[key,nodes?.[key]]));
    if(nodeMap.size!==L.WIDGET_IDS.length||!L.WIDGET_IDS.every(key=>nodeMap.get(key)?.nodeType===1)||new Set(nodeMap.values()).size!==L.WIDGET_IDS.length)throw TypeError('Trusted Home widget nodes required');
    const choices=L.WIDGET_IDS.map(value=>({value,label:labels[value]}));
    const selected=F.select(document,{label:'Widget',choices,value:'devices',onChange:()=>refreshControls()},scope),target=F.select(document,{label:'Destination widget',choices,value:'quick-actions'},scope);selected.input.classList.add('nm-home-editor-widget');target.input.classList.add('nm-home-editor-target');
    const widgetFields=C.element(document,'div','nm-home-editor-fields');widgetFields.append(selected.element,target.element);widgetSection.append(widgetFields);
    function button(label,className,callback,kind='secondary'){const button=C.button(document,label,scope,callback,{kind});button.classList.add(className);return button;}
    const move=button('Swap positions','nm-home-editor-move',()=>change({type:'move',id:selected.getValue(),targetId:target.getValue()})),before=button('Place before','nm-home-editor-before',()=>change({type:'reorder',id:selected.getValue(),beforeId:target.getValue()})),hide=button('Hide widget','nm-home-editor-hide',()=>change({type:'hide',id:selected.getValue()})),restore=button('Show widget','nm-home-editor-restore',()=>change({type:'restore',id:selected.getValue()}));
    const widgetActions=C.element(document,'div','nm-home-editor-toolbar');widgetActions.append(move,before,hide,restore);widgetSection.append(widgetActions);
    const region=F.select(document,{label:'Layout region',choices:[{value:'summary',label:'Summary row'},{value:'middle',label:'Main panels'},{value:'secondary',label:'Right-hand split'},{value:'bottom',label:'Lower panels'}],value:'middle',onChange:()=>sizeValues()},scope),height=F.field(document,{label:'Height (pixels)',type:'number',value:'392',maxLength:4},scope),sizeFields=C.element(document,'div','nm-home-editor-fields');region.input.classList.add('nm-home-editor-region');height.input.classList.add('nm-home-editor-height');height.input.step='1';sizeFields.append(region.element,height.element);
    const weightFields=Array.from({length:4},(_,index)=>F.field(document,{label:'Column '+(index+1)+' weight',type:'number',value:'100',maxLength:4,help:'Relative width; minimum 64.'},scope));for(const field of weightFields){field.input.min='64';field.input.max='4096';field.input.step='1';sizeFields.append(field.element);}sizeSection.append(sizeFields);
    const resize=button('Preview sizes','nm-home-editor-resize',()=>{const key=region.getValue(),count=key==='summary'?4:key==='middle'?2:key==='bottom'?3:0;change({type:'resize',region:key,height:Number(height.getValue()),weights:count?weightFields.slice(0,count).map(field=>Number(field.getValue())):null});});sizeSection.append(resize);
    const undoButton=button('Undo preview','nm-home-editor-undo',()=>{if(!opened||pending||!undo.length)return;redo.push(draft);draft=undo.pop();preview();}),redoButton=button('Redo preview','nm-home-editor-redo',()=>{if(!opened||pending||!redo.length)return;undo.push(draft);draft=redo.pop();preview();}),reset=button('Restore original template','nm-home-editor-reset',()=>change({type:'template',id:L.TEMPLATE}));history.append(undoButton,redoButton,reset);
    const summary=C.element(document,'summary','','Import or export layout'),layoutText=F.field(document,{label:'Presentation layout JSON',multiline:true,maxLength:8192,help:'Only the ten trusted Home widget IDs and bounded layout sizes are accepted. No resource data is exported.'},scope);layoutText.input.rows=8;layoutText.input.spellcheck=false;layoutText.input.classList.add('nm-home-editor-json');
    const exportButton=button('Export draft to text','nm-home-editor-export',()=>layoutText.setValue(JSON.stringify(draft,null,2))),importButton=button('Import into preview','nm-home-editor-import',()=>{try{change({type:'import',layout:L.validate(layoutText.getValue())});}catch(_){fail('The imported layout is invalid or incompatible. Your current preview is preserved.');}}),transferActions=C.element(document,'div','nm-home-editor-toolbar');transferActions.append(exportButton,importButton);transfer.append(summary,layoutText.element,transferActions);
    const reload=button('Reload saved layout','nm-home-editor-reload',()=>{if(!opened||pending)return;try{workspace.reload();capture();preview();}catch(_){fail('The saved layout could not be loaded. Your current preview is preserved.');}}),cancel=button('Cancel','nm-home-editor-cancel',()=>close()),save=button('Save layout','nm-home-editor-save',()=>saveDraft(),'primary');footer.append(reload,cancel,save);body.append(widgetSection,sizeSection,history,transfer);element.append(heading,description,note,body,error,footer);canvas.append(element);
    function fail(message){error.textContent=message;error.hidden=false;}
    function capture(){const current=workspace.snapshot();baseRevision=current.revision;draft=current.layout;undo=[];redo=[];error.hidden=true;layoutText.setValue('');}
    function sizeValues(){
      const key=region.getValue(),sizes=draft.sizes,count=key==='summary'?4:key==='middle'?2:key==='bottom'?3:0,weights=key==='summary'?sizes.summaryWeights:key==='middle'?sizes.mainWeights:key==='bottom'?sizes.bottomWeights:[];
      height.setValue(sizes[key==='summary'?'summaryHeight':key==='middle'?'middleHeight':key==='bottom'?'bottomHeight':'quickHeight']);height.input.min=key==='summary'?'66':key==='middle'?'320':key==='bottom'?'180':'120';height.input.max=key==='summary'?'240':key==='middle'?'1600':key==='bottom'?'1200':String(sizes.middleHeight-128);
      weightFields.forEach((field,index)=>{field.element.hidden=index>=count;field.setValue(weights[index]??64);});
    }
    function refreshControls(){
      const item=draft.items.find(item=>item.id===selected.getValue());hide.disabled=pending||!item||item.hidden;restore.disabled=pending||!item||!item.hidden;undoButton.disabled=pending||!undo.length;redoButton.disabled=pending||!redo.length;
      const state=workspace.snapshot();note.textContent=pending?'Saving presentation layout. Wait for the result before closing.':state.persistence==='session-only'?'Session-only layout: durable browser coordination is unavailable. Save changes this window only.':'Save uses the captured layout revision. Changes from another window require reloading.';
      element.setAttribute('aria-busy',pending?'true':'false');
    }
    function preview(){if(!opened||scope.closed)return;error.hidden=true;const focused=document.activeElement;onPreview(draft);if(focused?.isConnected)focused.focus({preventScroll:true});refreshControls();sizeValues();}
    function change(command){
      if(!opened||pending||scope.closed)return false;
      try{const next=L.edit(draft,command);if(JSON.stringify(next)===JSON.stringify(draft))return true;undo=[...undo,draft].slice(-50);redo=[];draft=next;preview();return true;}catch(_){fail('This presentation change is outside the allowed Home layout sizes or widget positions.');return false;}
    }
    function setPending(value){pending=value;for(const control of element.querySelectorAll('button,input,select,textarea'))control.disabled=value;refreshControls();}
    async function saveDraft(){
      if(!opened||pending||scope.closed)return;const epoch=generation,state=workspace.snapshot();
      if(state.revision!==baseRevision||state.conflict){fail('The layout changed in another window. Export your draft or reload the saved layout before saving.');return;}
      setPending(true);error.hidden=true;
      try{await workspace.apply({type:'import',layout:draft},baseRevision);if(scope.closed||generation!==epoch)return;setPending(false);close();}
      catch(failure){if(scope.closed||generation!==epoch)return;setPending(false);fail(failure?.code==='conflict'?'The layout changed in another window. Export your draft or reload the saved layout before saving.':'The layout could not be saved. Your preview is retained; the saved layout is unchanged.');}
    }
    function endHandles(){dragSource=null;if(dragScope){dragScope.dispose();dragScope=null;}}
    function handles(){
      endHandles();dragScope=new Scope();
      for(const [key,node]of nodeMap){
        const previous=node.dataset.homeEditing;node.dataset.homeEditing='true';const handle=C.iconButton(document,'Move '+labels[key],'menu',dragScope,()=>{selected.setValue(key);refreshControls();});handle.classList.add('nm-home-layout-handle');handle.setAttribute('aria-describedby',help.id);handle.title='Move '+labels[key]+'. Drag to another widget, or use Arrow Up and Arrow Down.';node.append(handle);
        dragScope.own(()=>{handle.remove();if(previous===undefined)delete node.dataset.homeEditing;else node.dataset.homeEditing=previous;});
        let moving=null,ghost=null;
        function endMove(){if(moving&&handle.hasPointerCapture(moving.id))handle.releasePointerCapture(moving.id);moving=null;dragSource=null;ghost?.remove();ghost=null;}
        dragScope.listen(handle,'pointerdown',event=>{if(!opened||pending||event.button!==0)return;event.preventDefault();moving={id:event.pointerId,x:event.clientX,y:event.clientY};dragSource=key;handle.setPointerCapture(event.pointerId);handle.focus();});
        dragScope.listen(document,'pointermove',event=>{if(!moving||moving.id!==event.pointerId)return;if(!ghost&&Math.hypot(event.clientX-moving.x,event.clientY-moving.y)>=5){ghost=C.element(document,'div','nm-home-drag-preview',labels[key]);ghost.setAttribute('aria-hidden','true');canvas.append(ghost);}if(ghost){ghost.style.left=Math.max(0,Math.min(document.defaultView.innerWidth-180,event.clientX+12))+'px';ghost.style.top=Math.max(0,Math.min(document.defaultView.innerHeight-40,event.clientY+12))+'px';}});
        dragScope.listen(document,'pointerup',event=>{if(!moving||moving.id!==event.pointerId)return;const hit=document.elementFromPoint(event.clientX,event.clientY),destination=[...nodeMap].find(([,view])=>view.contains(hit));const didMove=!!ghost;endMove();if(didMove&&destination&&destination[0]!==key)change({type:'move',id:key,targetId:destination[0]});});
        dragScope.listen(document,'pointercancel',endMove);dragScope.own(endMove);
        dragScope.listen(handle,'keydown',event=>{if(!opened||pending||!['ArrowUp','ArrowDown'].includes(event.key))return;event.preventDefault();event.stopPropagation();const ordered=L.SLOT_IDS.map(slot=>draft.items.find(item=>item.slot===slot)).filter(item=>!item.hidden),index=ordered.findIndex(item=>item.id===key),other=ordered[index+(event.key==='ArrowUp'?-1:1)];if(other)change({type:'move',id:key,targetId:other.id});});
        // Sizes belong to bounded layout regions. Pointer movement previews a
        // scalar only; commit one layout command on release, not one per pixel.
        const resizeHandle=C.iconButton(document,'Resize '+labels[key],'expand',dragScope,()=>{});resizeHandle.classList.add('nm-home-layout-resize');resizeHandle.title='Resize panel row. Drag vertically, or use Arrow Up and Arrow Down.';resizeHandle.setAttribute('aria-describedby',help.id);node.append(resizeHandle);let pointer=null;
        function sizeChange(delta){const item=draft.items.find(item=>item.id===key),slot=item.slot,sizes=draft.sizes;let region,height,weights;
          if(slot.startsWith('summary-')){region='summary';height=Math.max(66,Math.min(240,sizes.summaryHeight+delta));weights=sizes.summaryWeights;}
          else if(slot.startsWith('lower-')){region='bottom';height=Math.max(180,Math.min(1200,sizes.bottomHeight+delta));weights=sizes.bottomWeights;}
          else if(slot==='primary'){region='middle';height=Math.max(sizes.quickHeight+128,320,Math.min(1600,sizes.middleHeight+delta));weights=sizes.mainWeights;}
          else{region='secondary';height=Math.max(120,Math.min(sizes.middleHeight-128,sizes.quickHeight+(slot==='secondary-bottom'?-delta:delta)));weights=null;}
          return {type:'resize',region,height:Math.round(height),weights};
        }
        dragScope.listen(resizeHandle,'pointerdown',event=>{if(!opened||pending||event.button!==0)return;event.preventDefault();pointer={id:event.pointerId,y:event.clientY,delta:0};resizeHandle.setPointerCapture(event.pointerId);resizeHandle.focus();});
        dragScope.listen(document,'pointermove',event=>{if(!pointer||pointer.id!==event.pointerId)return;pointer.delta=event.clientY-pointer.y;resizeHandle.setAttribute('aria-label','Resize '+labels[key]+' to '+sizeChange(pointer.delta).height+' pixels');});
        dragScope.listen(document,'pointerup',event=>{if(!pointer||pointer.id!==event.pointerId)return;const delta=event.clientY-pointer.y;pointer=null;if(resizeHandle.hasPointerCapture(event.pointerId))resizeHandle.releasePointerCapture(event.pointerId);change(sizeChange(delta));});
        dragScope.listen(document,'pointercancel',()=>{pointer=null;});
        dragScope.listen(resizeHandle,'keydown',event=>{if(!opened||pending||!['ArrowUp','ArrowDown'].includes(event.key))return;event.preventDefault();event.stopPropagation();change(sizeChange(event.key==='ArrowUp'?-16:16));});
        dragScope.own(()=>{if(pointer&&resizeHandle.hasPointerCapture(pointer.id))resizeHandle.releasePointerCapture(pointer.id);pointer=null;resizeHandle.remove();});
      }
    }
    function open(){
      if(scope.closed||opened||!element.isConnected||typeof element.show!=='function')return false;capture();invoker=document.activeElement;opened=true;generation++;element.show();preview();handles();cancel.focus();return true;
    }
    function close(){
      if(!opened||pending)return false;opened=false;generation++;endHandles();if(element.open)element.close();if(!scope.closed){onPreview(workspace.snapshot().layout);onClose();}if(invoker?.isConnected)invoker.focus();invoker=null;return true;
    }
    scope.listen(element,'cancel',event=>{event.preventDefault();close();});
    scope.listen(element,'close',()=>{if(opened&&!pending)close();});
    // A disabled history button can return focus to body. Keep Escape available
    // there, while an incoming-consent/dialog handler keeps its prior ownership.
    scope.listen(document,'keydown',event=>{if(opened&&!event.defaultPrevented&&event.key==='Escape'){event.preventDefault();event.stopPropagation();close();}});
    scope.own(()=>{endHandles();opened=false;generation++;if(element.open)element.close();element.remove();if(invoker?.isConnected)invoker.focus();invoker=null;});if(parentScope)parentScope.own(()=>scope.dispose());
    return Object.freeze({open,close,element,dispose:()=>scope.dispose()});
  }
  return Object.freeze({mount});
});
