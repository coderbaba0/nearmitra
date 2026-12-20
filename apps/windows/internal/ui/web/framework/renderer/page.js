(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../schema/contracts.js'),require('../lifecycle/scope.js'),require('../../components/primitives.js'));else root.NearMitraUIRenderer=factory(root.NearMitraUISchema,root.NearMitraUIScope,root.NearMitraUIComponents);})(globalThis,(S,L,C)=>{
  'use strict';
  function mount(document,parent,input,{registry,actions,snapshots=new Map(),layout}={}){
    if(!registry?.sealed)throw TypeError('Sealed trusted registry required');
    const schema=S.presentation(input),scope=new L.Scope(),views=[],fragment=document.createDocumentFragment(),nodes=new Map();
    try{
      for(const widget of schema.widgets){
        const definition=registry.resolve(widget.type,widget.version);
        let view,widgetNode;
        if(definition){
          if(definition.validateConfig(widget.config||Object.freeze({}))!==true)throw new S.InvalidSchema('config');
          view=definition.render(document,widget,scope);if(!view?.node||typeof view.update!=='function')throw TypeError('Invalid trusted widget');
          widgetNode=view.node;
          if(widget.actions?.length){widgetNode=C.element(document,'div','nm-widget-with-actions');widgetNode.append(view.node);}
          for(const id of widget.actions||[]){
            if(!definition.allowedActions.includes(id)||!actions?.known(id)){widgetNode.append(C.status(document,'denied','Action unavailable'));continue;}
            const button=C.button(document,id,scope,async()=>{
              button.disabled=true;const result=await actions.dispatch(id,{}, {signal:scope.signal});
              if(!scope.closed){feedback.textContent=result.message;button.disabled=false;}
            });
            const feedback=C.element(document,'p','nm-description');feedback.setAttribute('role','status');widgetNode.append(button,feedback);
          }
        }else view={node:C.empty(document,widget.title,'This widget type/version is not installed. Its data and actions are not executed.','unavailable'),update(){}};
        views.push({widget,view});nodes.set(widget.id,widgetNode||view.node);if(typeof view.dispose==='function')scope.own(()=>view.dispose());
      }
      const assigned=new Set();
      const surface=C.element(document,'div','nm-presentation');
      for(const container of schema.containers||[]){const section=C.card(document,container.title),grid=C.element(document,'div','nm-grid');for(const id of container.widgets){grid.append(nodes.get(id));assigned.add(id);}section.append(grid);fragment.append(section);}
      const grid=C.element(document,'div','nm-grid');for(const widget of schema.widgets)if(!assigned.has(widget.id))grid.append(nodes.get(widget.id));if(grid.childNodes.length)fragment.append(grid);
      if(!schema.widgets.length)fragment.append(C.empty(document,schema.title,'No widgets are configured.'));
      surface.append(fragment);
      // Layout is a trusted code port, never an executable schema field. Validate
      // the complete candidate before replacing the previously working page.
      if(layout)layout(surface,nodes);
      function update(next){
        if(scope.closed)return;if(!(next instanceof Map))throw TypeError('Saved snapshot map required');
        const values=new Map();
        for(const {widget}of views)if(widget.binding&&!values.has(widget.binding.resourceType)){
          const value=Map.prototype.get.call(next,widget.binding.resourceType);
          values.set(widget.binding.resourceType,value===undefined?undefined:S.data(value));
        }
        for(const {widget,view}of views)view.update(widget.binding?values.get(widget.binding.resourceType):undefined);
      }
      update(snapshots);parent.replaceChildren(surface);
      scope.own(()=>surface.remove());return {schema,nodes,surface,update,dispose:()=>scope.dispose()};
    }catch(error){scope.dispose();throw error;}
  }
  return {mount};
});
