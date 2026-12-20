(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../framework/schema/contracts.js'));else root.NearMitraUIHomeLayout=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  // These positions describe presentation only. They cannot name a controller,
  // endpoint, permission, selected device or executable contribution.
  const WIDGET_IDS=Object.freeze(['summary-devices','summary-resources','summary-sessions','summary-extensions','devices','quick-actions','saved-workspace','capabilities','sessions','recent-activity']);
  const SLOT_IDS=Object.freeze(['summary-1','summary-2','summary-3','summary-4','primary','secondary-top','secondary-bottom','lower-1','lower-2','lower-3']);
  const TEMPLATE='home-original';
  class InvalidLayout extends Error {constructor(code){super('Invalid Home presentation layout');this.name='InvalidLayout';this.code=code;}}
  function need(ok,code){if(!ok)throw new InvalidLayout(code);}
  function object(value,fields){need(value&&typeof value==='object'&&!Array.isArray(value)&&Object.keys(value).length===fields.length&&fields.every(key=>Object.hasOwn(value,key)),'fields');}
  function integer(value,min,max){need(Number.isSafeInteger(value)&&value>=min&&value<=max,'size');}
  function weights(value,count){need(Array.isArray(value)&&value.length===count,'weights');for(const weight of value)integer(weight,64,4096);const total=value.reduce((a,b)=>a+b,0);need(value.every(weight=>weight/total>=(count===2?.2:count===3?.15:.1)),'weights');}
  function validate(input){
    const value=S.data(input);object(value,['schemaVersion','template','items','sizes']);need(value.schemaVersion===1,'version');need(value.template===TEMPLATE,'template');
    need(Array.isArray(value.items)&&value.items.length===WIDGET_IDS.length,'membership');const ids=new Set(),slots=new Set();
    for(const item of value.items){object(item,['id','slot','hidden']);need(WIDGET_IDS.includes(item.id)&&SLOT_IDS.includes(item.slot)&&typeof item.hidden==='boolean','membership');need(!ids.has(item.id)&&!slots.has(item.slot),'duplicate');ids.add(item.id);slots.add(item.slot);}
    object(value.sizes,['summaryHeight','middleHeight','quickHeight','bottomHeight','summaryWeights','mainWeights','bottomWeights']);
    integer(value.sizes.summaryHeight,66,240);integer(value.sizes.middleHeight,320,1600);integer(value.sizes.quickHeight,120,value.sizes.middleHeight-128);integer(value.sizes.bottomHeight,180,1200);
    weights(value.sizes.summaryWeights,4);weights(value.sizes.mainWeights,2);weights(value.sizes.bottomWeights,3);return value;
  }
  function defaultLayout(){return validate({schemaVersion:1,template:TEMPLATE,items:WIDGET_IDS.map((id,index)=>({id,slot:SLOT_IDS[index],hidden:false})),sizes:{summaryHeight:66,middleHeight:392,quickHeight:224,bottomHeight:235,summaryWeights:[324,356,330,327],mainWeights:[812,540],bottomWeights:[463,458,424]}});}
  function edit(input,command){
    const original=validate(input),value=JSON.parse(JSON.stringify(original)),change=S.data(command);need(change&&typeof change==='object'&&!Array.isArray(change),'command');
    function fields(names){object(change,['type',...names]);}
    function item(id){const result=value.items.find(entry=>entry.id===id);need(result,'membership');return result;}
    switch(change.type){
      case 'move':{fields(['id','targetId']);const source=item(change.id),target=item(change.targetId),slot=source.slot;source.slot=target.slot;target.slot=slot;break;}
      case 'reorder':{fields(['id','beforeId']);item(change.id);item(change.beforeId);if(change.id===change.beforeId)return original;const ordered=SLOT_IDS.map(slot=>value.items.find(entry=>entry.slot===slot));const index=ordered.findIndex(entry=>entry.id===change.id),source=ordered.splice(index,1)[0];ordered.splice(ordered.findIndex(entry=>entry.id===change.beforeId),0,source);ordered.forEach((entry,i)=>{entry.slot=SLOT_IDS[i];});break;}
      case 'hide':fields(['id']);item(change.id).hidden=true;break;
      case 'restore':fields(['id']);item(change.id).hidden=false;break;
      case 'resize':{
        fields(['region','height','weights']);need(['summary','middle','bottom','secondary'].includes(change.region),'region');
        if(change.region==='secondary'){need(change.weights===null,'weights');value.sizes.quickHeight=change.height;}
        else{const region=change.region;value.sizes[region==='summary'?'summaryHeight':region==='middle'?'middleHeight':'bottomHeight']=change.height;value.sizes[region==='summary'?'summaryWeights':region==='middle'?'mainWeights':'bottomWeights']=change.weights;}
        break;
      }
      case 'template':fields(['id']);need(change.id===TEMPLATE,'template');return defaultLayout();
      case 'import':fields(['layout']);return validate(change.layout);
      default:throw new InvalidLayout('command');
    }
    return validate(value);
  }
  function mount(document,host,widgetNodes,initial=defaultLayout(),parentScope=null){
    need(!parentScope?.closed,'disposed');const nodes=widgetNodes instanceof Map?new Map(widgetNodes):new Map(WIDGET_IDS.map(id=>[id,widgetNodes?.[id]]));
    need(nodes.size===WIDGET_IDS.length&&WIDGET_IDS.every(id=>nodes.get(id)?.nodeType===1)&&new Set(nodes.values()).size===WIDGET_IDS.length,'nodes');
    let closed=false,currentRoot=null;
    function group(className){const node=document.createElement('div');node.className=className;return node;}
    function update(input){
      need(!closed,'disposed');const layout=validate(input),bySlot=new Map(layout.items.map(item=>[item.slot,item])),root=group('nm-home-layout');root.dataset.homeTemplate=TEMPLATE;
      const summaries=group('nm-home-layout-summaries'),middle=group('nm-home-layout-middle'),right=group('nm-home-layout-secondary'),bottom=group('nm-home-layout-bottom'),hidden=group('nm-home-layout-hidden');hidden.hidden=true;
      root.append(summaries,middle,bottom,hidden);root.style.setProperty('--nm-home-layout-summary-height',layout.sizes.summaryHeight+'px');root.style.setProperty('--nm-home-layout-middle-height',layout.sizes.middleHeight+'px');root.style.setProperty('--nm-home-layout-quick-height',layout.sizes.quickHeight+'px');root.style.setProperty('--nm-home-layout-bottom-height',layout.sizes.bottomHeight+'px');
      function append(parent,slot){const item=bySlot.get(slot),wrapper=group('nm-home-layout-slot');wrapper.dataset.homeSlot=slot;wrapper.dataset.homeWidget=item.id;wrapper.hidden=item.hidden;wrapper.append(nodes.get(item.id));(item.hidden?hidden:parent).append(wrapper);return !item.hidden;}
      const summaryWeights=[];for(let i=0;i<4;i++)if(append(summaries,SLOT_IDS[i]))summaryWeights.push(layout.sizes.summaryWeights[i]);summaries.hidden=!summaryWeights.length;summaries.style.gridTemplateColumns=summaryWeights.map(weight=>'minmax(0,'+weight+'fr)').join(' ');
      const mainWeights=[];if(append(middle,'primary'))mainWeights.push(layout.sizes.mainWeights[0]);const quick=append(right,'secondary-top'),saved=append(right,'secondary-bottom');if(quick||saved){middle.append(right);mainWeights.push(layout.sizes.mainWeights[1]);right.dataset.split=quick&&saved?'true':'false';}middle.hidden=!mainWeights.length;middle.style.gridTemplateColumns=mainWeights.map(weight=>'minmax(0,'+weight+'fr)').join(' ');
      const bottomWeights=[];for(let i=0;i<3;i++)if(append(bottom,'lower-'+(i+1)))bottomWeights.push(layout.sizes.bottomWeights[i]);bottom.hidden=!bottomWeights.length;bottom.style.gridTemplateColumns=bottomWeights.map(weight=>'minmax(0,'+weight+'fr)').join(' ');
      host.append(root);currentRoot?.remove();currentRoot=root;return layout;
    }
    function dispose(){if(closed)return;closed=true;currentRoot?.remove();currentRoot=null;}
    update(initial);if(parentScope)parentScope.own(dispose);return Object.freeze({update,dispose,get element(){return currentRoot;}});
  }
  function apply(host,widgetNodes,layout=defaultLayout(),parentScope=null){return mount(host.ownerDocument,host,widgetNodes,layout,parentScope);}
  return Object.freeze({WIDGET_IDS,SLOT_IDS,TEMPLATE,InvalidLayout,defaultLayout,validate,edit,mount,apply});
});
