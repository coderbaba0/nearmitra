(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../assets/icons/registry.js'),require('../framework/lifecycle/scope.js'));else root.NearMitraUICollection=factory(root.NearMitraUIComponents,root.NearMitraUIIcons,root.NearMitraUIScope);})(globalThis,(C,I,L)=>{
  'use strict';
  function validateRows(rows){
    if(!Array.isArray(rows)||rows.length>256)throw TypeError('Bounded rows required');
    const ids=new Set();return rows.map(row=>{
      if(!row||typeof row!=='object'||![Object.prototype,null].includes(Object.getPrototypeOf(row)))throw TypeError('Plain labeled rows required');
      const values=Object.create(null);for(const key of ['id','label','detail','icon']){const property=Object.getOwnPropertyDescriptor(row,key);if(property&&!Object.hasOwn(property,'value'))throw TypeError('Row accessors are unsupported');values[key]=property?.value;}
      if(typeof values.id!=='string'||!values.id||values.id.length>64||ids.has(values.id)||typeof values.label!=='string'||values.label.length>128)throw TypeError('Unique labeled rows required');
      ids.add(values.id);return Object.freeze({id:values.id,label:values.label,detail:typeof values.detail==='string'?values.detail.slice(0,512):'',icon:typeof values.icon==='string'?values.icon:'devices'});
    });
  }
  function create(document,{label='Items',rows=[],onSelect=()=>{}}={},parentScope){
    const scope=new L.Scope();if(parentScope)parentScope.own(()=>scope.dispose());
    const node=C.element(document,'div','nm-collection'),list=C.element(document,'div','nm-collection-list'),inspector=C.element(document,'section','nm-inspector');
    list.setAttribute('role','listbox');list.setAttribute('aria-label',label);inspector.setAttribute('aria-label','Selected item details');
    node.append(list,inspector);let selected=null,current=[],rowScope=new L.Scope();
    function display(){list.replaceChildren();inspector.replaceChildren();rowScope.dispose();rowScope=new L.Scope();
      if(!current.length){list.append(C.element(document,'p','nm-description','No items.'));inspector.append(C.element(document,'p','nm-description','Choose an item to see its details.'));return;}
      const buttons=[];
      for(const row of current){const button=C.button(document,row.label,rowScope,()=>select(row.id,true),{icon:row.icon});button.className='nm-collection-row';button.setAttribute('role','option');button.setAttribute('aria-selected',String(row.id===selected));button.tabIndex=row.id===selected||(!selected&&buttons.length===0)?0:-1;list.append(button);buttons.push(button);
        rowScope.listen(button,'keydown',event=>{const index=buttons.indexOf(button);let next=null;if(event.key==='ArrowDown')next=(index+1)%buttons.length;if(event.key==='ArrowUp')next=(index+buttons.length-1)%buttons.length;if(event.key==='Home')next=0;if(event.key==='End')next=buttons.length-1;if(next!==null){event.preventDefault();for(const item of buttons)item.tabIndex=-1;buttons[next].tabIndex=0;buttons[next].focus();}});
      }
      const row=current.find(item=>item.id===selected);
      if(row)inspector.append(I.create(document,row.icon,{size:32}),C.element(document,'h3','nm-card-title',row.label),C.element(document,'p','nm-description',row.detail));
      else inspector.append(C.element(document,'p','nm-description','Choose an item to see its details.'));
    }
    function select(id,notify=false){const row=current.find(item=>item.id===id);if(!row)throw TypeError('Unknown row');selected=id;display();if(notify){list.querySelector('[aria-selected="true"]')?.focus();onSelect(id);}}
    function update(next){const valid=validateRows(next);current=valid;if(!current.some(row=>row.id===selected))selected=null;display();}
    update(rows);scope.own(()=>{rowScope.dispose();node.remove();});return {node,update,select,get selected(){return selected;},dispose:()=>scope.dispose()};
  }
  function tree(document,label,items,parentScope){
    const scope=new L.Scope();if(parentScope)parentScope.own(()=>scope.dispose());let count=0;
    function branch(rows,depth){if(!Array.isArray(rows)||depth>8)throw TypeError('Bounded hierarchy required');const list=C.element(document,'ul','nm-tree');for(const row of rows){if(++count>256||!row||typeof row.label!=='string'||row.label.length>128)throw TypeError('Bounded labeled hierarchy required');const item=C.element(document,'li','nm-tree-item');if(row.children){const details=C.element(document,'details',''),summary=C.element(document,'summary','');summary.append(I.create(document,row.icon||'folder'),C.element(document,'span','',row.label));details.append(summary,branch(row.children,depth+1));item.append(details);}else item.append(I.create(document,row.icon||'document'),C.element(document,'span','',row.label));list.append(item);}return list;}
    const node=C.element(document,'section','nm-tree-container');node.setAttribute('aria-label',label);node.append(branch(items,0));scope.own(()=>node.remove());return {node,dispose:()=>scope.dispose()};
  }
  return {validateRows,create,tree};
});
