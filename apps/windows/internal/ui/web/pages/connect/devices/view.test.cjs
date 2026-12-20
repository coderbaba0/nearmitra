'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const View=require('./view.js'),Presentation=require('./presentation.js');
const {WidgetRegistry}=require('../../../framework/registry/widgets.js'),{Scope}=require('../../../framework/lifecycle/scope.js'),{document,event}=require('../../../components/test-dom.cjs');
const tick=()=>new Promise(resolve=>setImmediate(resolve));
const ids=['stats','inventory','selection','device-info','quick-actions','live-preview','resource-access'];
function fixture(){return {connected:true,networkMode:'lan',selectedId:'device-2',devices:{state:'active',selectedId:'device-2',items:[
  {id:'device-1',group:'local',name:'Test workstation',platform:'Windows',icon:'laptop',online:true,address:'192.0.2.1',actionable:true,pinAvailable:true,pinned:false},
  {id:'device-2',group:'nearby',name:'Test handset',platform:'Android',icon:'phone',online:true,address:'192.0.2.2',actionable:true,pinAvailable:true,pinned:false},
  {id:'device-3',group:'nearby',name:'Offline handset',platform:'Android',icon:'phone',online:false,address:'192.0.2.3',actionable:false,pinAvailable:true,pinned:false},
  {id:'device-4',group:'lan',name:'Reported router',platform:'LAN',icon:'network',online:null,address:'192.0.2.4',actionable:false,pinAvailable:true,pinned:false}
]},sessions:{state:'empty',items:[],count:0}};}
function harness(extra={}){const calls=[],selected=[],errors=[],nav=[];return {calls,selected,errors,nav,options:{actions:{known:id=>['ui.home.open','ui.home.rescan','ui.home.pin','ui.home.pair'].includes(id),async dispatch(id,input,options){calls.push({id,input,signal:options.signal});return {status:'ok'};}},onSelectDevice:id=>selected.push(id),onError:message=>errors.push(message),...extra}};}
function mount(key,h=harness()){const d=document(),scope=new Scope(),definition=View.createDefinitions(h.options).find(item=>item.type==='nearmitra.devices.'+key),view=definition.render(d,Presentation.schema.widgets.find(widget=>widget.id===key),scope);d.body.append(view.node);return {d,scope,view,h};}
function rows(node){return node.querySelectorAll('.nm-devices-device-row');}
function filter(node,key,value){const select=node.querySelectorAll('select').find(item=>item.dataset.filter===key);select.value=value;select.dispatchEvent(event('change'));return select;}
function action(node,key){return node.querySelectorAll('.nm-devices-quick-action').find(button=>button.dataset.deviceAction===key);}

test('seven Devices widgets use fixed registry types and structured bindings with no executable contribution',()=>{
  const registry=new WidgetRegistry(),definitions=View.createDefinitions();
  assert.deepEqual(Presentation.WIDGET_IDS,ids);assert.equal(Presentation.schema.id,'devices');
  for(const definition of definitions){registry.register(definition);assert.equal(definition.version,1);assert.equal(definition.validateConfig({}),true);assert.equal(definition.validateConfig({url:'/api/capture'}),false);assert.equal(definition.validateConfig({renderer:'run'}),false);assert.equal(definition.validateConfig(Object.create({})),false);assert.ok(definition.allowedActions.every(id=>['ui.home.open','ui.home.rescan','ui.home.pin','ui.home.pair'].includes(id)));}
  registry.seal();for(const widget of Presentation.schema.widgets){assert.equal(widget.type,'nearmitra.devices.'+widget.id);assert.deepEqual({...widget.binding},{resourceType:'ui.devices',field:'snapshot'});assert.ok(registry.resolve(widget.type,1));}assert.equal(registry.resolve('external.devices',1),null);
});

test('mount and feed updates are passive, all observations are real inputs and no media is created',()=>{
  const d=document(),scope=new Scope(),h=harness(),originalFetch=global.fetch;let requests=0;global.fetch=()=>{requests++;throw Error('Rendering must be passive');};
  try{for(const definition of View.createDefinitions(h.options)){const widget=Presentation.schema.widgets.find(item=>item.type===definition.type),view=definition.render(d,widget,scope);d.body.append(view.node);view.update(fixture());assert.equal(view.node.dataset.connected,'true');assert.equal(view.node.dataset.deviceWidget,widget.id);assert.equal(view.node.querySelectorAll('audio,video,iframe,script,img').length,0);}assert.equal(requests,0);assert.equal(h.calls.length,0);assert.equal(h.selected.length,0);assert.doesNotMatch(d.body.textContent,/SM-M045F|K82001|28\.6|10:42 PM|Lab Devices|Temp Simulator/);scope.dispose();assert.equal(d.body.children.length,0);}finally{global.fetch=originalFetch;scope.dispose();}
});

test('stats report only actual current rows and distinguish offline, unknown, identity and planned groups',()=>{
  const {view,scope}=mount('stats');view.update(fixture());const values=Object.fromEntries(view.node.querySelectorAll('.nm-devices-stat').map(card=>[card.dataset.stat,card.querySelector('.nm-devices-stat-value').textContent]));assert.deepEqual(values,{all:'4',online:'2',offline:'1',unknown:'1',trusted:'Unverified',groups:'Planned'});view.update({connected:true});assert.equal(view.node.querySelector('.nm-devices-stat-value').textContent,'—');view.update({...fixture(),connected:false});assert.equal(view.node.querySelector('.nm-devices-stat-value').textContent,'—');assert.match(view.node.textContent,/Unverified/);scope.dispose();
});

test('inventory filters actual name/address/type/status and keeps local selection, filters, view and scroll across updates',()=>{
  const {view,d,scope,h}=mount('inventory');const model=fixture();view.update(model);assert.equal(rows(view.node).length,4);assert.equal(rows(view.node)[1].getAttribute('aria-pressed'),'true');assert.equal(h.selected.length,0);
  const search=view.node.querySelector('input');search.value='192.0.2.2';search.dispatchEvent(event('input'));assert.equal(rows(view.node).length,1);assert.equal(rows(view.node)[0].dataset.deviceId,'device-2');
  search.value='';search.dispatchEvent(event('input'));filter(view.node,'source','nearby');filter(view.node,'type','phone');filter(view.node,'status','offline');assert.equal(rows(view.node).length,1);assert.equal(rows(view.node)[0].dataset.deviceId,'device-3');
  rows(view.node)[0].dispatchEvent(event('click'));assert.deepEqual(h.selected,['device-3']);assert.equal(h.calls.length,0);
  view.node.querySelectorAll('button').find(button=>button.getAttribute('aria-label')==='Card view').dispatchEvent(event('click'));const body=view.node.querySelector('.nm-devices-inventory-body');body.scrollTop=83;rows(view.node)[0].focus();model.devices.items[2].name='Renamed handset';view.update(model);assert.equal(body.scrollTop,83);assert.equal(d.activeElement.dataset.deviceId,'device-3');assert.equal(d.activeElement.isConnected,true);assert.deepEqual(view.getState(),{query:'',source:'nearby',type:'phone',status:'offline',view:'cards'});assert.equal(body.dataset.view,'cards');assert.match(rows(view.node)[0].textContent,/Renamed handset/);scope.dispose();
});

test('inventory keyboard traversal and group folding keep focus and selection separate',()=>{
  const {view,d,scope,h}=mount('inventory');view.update(fixture());let current=rows(view.node);assert.equal(current.filter(row=>row.tabIndex===0).length,1);current[1].focus();current[1].dispatchEvent(event('keydown',{key:'ArrowDown'}));assert.equal(d.activeElement.dataset.deviceId,'device-3');assert.equal(h.selected.length,0);d.activeElement.dispatchEvent(event('keydown',{key:'End'}));assert.equal(d.activeElement.dataset.deviceId,'device-4');const group=view.node.querySelectorAll('.nm-devices-group-toggle').find(button=>button.textContent.includes('Nearby'));group.focus();group.dispatchEvent(event('click'));assert.equal(d.activeElement.getAttribute('aria-expanded'),'false');view.update(fixture());assert.equal(d.activeElement.getAttribute('aria-expanded'),'false');assert.equal(h.selected.length,0);scope.dispose();
});

test('pin is an explicit trusted action with an opaque ID and disposed row listeners cannot publish',async()=>{
  const {view,scope,h}=mount('inventory');view.update(fixture());const oldRow=rows(view.node)[1],pin=view.node.querySelectorAll('.nm-devices-pin').find(button=>button.dataset.deviceId==='device-2');pin.dispatchEvent(event('click'));await tick();assert.equal(h.calls.length,1);assert.equal(h.calls[0].id,'ui.home.pin');assert.deepEqual(h.calls[0].input,{deviceId:'device-2'});assert.equal(h.calls[0].signal.aborted,false);scope.dispose();oldRow.dispatchEvent(event('click'));pin.dispatchEvent(event('click'));assert.equal(h.selected.length,0);assert.equal(h.calls.length,1);assert.equal(h.calls[0].signal.aborted,true);
});

test('quick actions require an explicit current actionable target and keep WAN media separate from chat/files',async()=>{
  const {view,scope,h}=mount('quick-actions');const model=fixture();model.selectedId=model.devices.selectedId=null;view.update(model);assert.ok(view.node.querySelectorAll('button').every(button=>button.disabled));assert.equal(h.calls.length,0);model.selectedId='device-4';view.update(model);assert.ok(view.node.querySelectorAll('button').every(button=>button.disabled));model.selectedId='device-3';view.update(model);assert.match(action(view.node,'camera').title,/offline/);model.selectedId='device-2';view.update(model);assert.ok(view.node.querySelectorAll('button').every(button=>!button.disabled));action(view.node,'screen').dispatchEvent(event('click'));await tick();assert.deepEqual(h.calls[0].input,{page:'camera',focus:'screen'});assert.equal(h.calls[0].id,'ui.home.open');assert.equal(Object.hasOwn(h.calls[0].input,'target'),false);
  model.devices.items[1].group='wan';view.update(model);assert.equal(action(view.node,'files').disabled,false);assert.equal(action(view.node,'camera').disabled,true);assert.equal(action(view.node,'call').disabled,true);assert.match(action(view.node,'camera').title,/WAN route/);action(view.node,'camera').dispatchEvent(event('click'));action(view.node,'files').dispatchEvent(event('click'));await tick();assert.equal(h.calls.length,2);assert.deepEqual(h.calls[1].input,{page:'chat',focus:'files'});scope.dispose();
});

test('trusted navigation callbacks preserve fixed routes and mounting a preview never starts capture',async()=>{
  const nav=[],h=harness({onNavigate:(page,focus)=>{nav.push({page,focus});return {status:'ok'};}}),{view,scope}=mount('live-preview',h);view.update(fixture());assert.match(view.node.textContent,/No preview is running/);assert.equal(nav.length,0);view.node.querySelector('.nm-devices-preview-open').dispatchEvent(event('click'));await tick();assert.deepEqual(nav,[{page:'camera',focus:'camera'}]);assert.equal(h.calls.length,0);assert.equal(view.node.querySelector('video'),null);scope.dispose();
});

test('device detail tabs stay inline and never replace a selected device with global data',async()=>{
  const h=harness(),info=mount('device-info',h),resources=mount('resource-access',h),selection=mount('selection',h),model=fixture();model.selectedId='device-4';for(const harness of [info,resources,selection])harness.view.update(model);assert.match(info.view.node.textContent,/192\.0\.2\.4/);assert.match(info.view.node.textContent,/BatteryNot reportedStorageNot reportedUptimeNot reported/);assert.match(resources.view.node.textContent,/Access not checked/);assert.equal(resources.view.node.querySelectorAll('input').length,0);
  const tabs=selection.view.node.querySelectorAll('.nm-devices-detail-tab');for(const key of ['resources','sessions','logs']){const tab=tabs.find(tab=>tab.dataset.deviceDetailTab===key);assert.equal(tab.disabled,false);tab.dispatchEvent(event('click'));await tick();assert.equal(tab.getAttribute('aria-selected'),'true');assert.equal(selection.view.node.dataset.detailTab,key);assert.match(selection.view.node.querySelector('.nm-devices-detail-content').textContent,/Reported router/);}
  assert.equal(h.calls.length,0);assert.equal(h.nav.length,0);assert.match(selection.view.node.textContent,/Identity unverified/);for(const harness of [info,resources,selection])harness.scope.dispose();
});

test('untrusted accessors, markup and arbitrary action fields are inert and snapshots cannot retarget a fixed command',async()=>{
  const {view,scope,h}=mount('inventory');let reads=0;const poison={connected:true};Object.defineProperty(poison,'devices',{get(){reads++;throw Error('getter');}});view.update(poison);assert.equal(reads,0);assert.equal(rows(view.node).length,0);const model=fixture();Object.defineProperty(model.devices.items[1],'url',{enumerable:true,get(){reads++;return '/api/capture';}});view.update(model);assert.equal(reads,0);assert.equal(rows(view.node).length,0);
  const clean=fixture();clean.devices.items[1].name='<img src=x onerror=run()>';clean.devices.items[1].url='/api/capture';clean.devices.items[1].action='ui.home.nfc.read';clean.devices.items[1].avatar='https://example.invalid/pixel.png';view.update(clean);assert.match(view.node.textContent,/<img/);assert.equal(view.node.querySelector('img'),null);rows(view.node)[1].dispatchEvent(event('click'));assert.deepEqual(h.selected,['device-2']);assert.equal(h.calls.length,0);scope.dispose();
});

test('pending actions survive ordinary feed renders, reject duplicates and abort only on actual widget disposal',async()=>{
  let release;const held=new Promise(resolve=>{release=resolve;}),calls=[],errors=[];const h=harness({actions:{known:()=>true,async dispatch(id,input,options){calls.push({id,input,signal:options.signal});await held;return {status:'failed'};}},onError:message=>errors.push(message)}),{view,scope}=mount('stats',h);view.update(fixture());let rescan=view.node.querySelectorAll('button').find(button=>button.getAttribute('aria-label')==='Rescan devices');rescan.dispatchEvent(event('click'));assert.equal(calls.length,1);view.update(fixture());rescan=view.node.querySelectorAll('button').find(button=>button.getAttribute('aria-label')==='Rescan devices');assert.equal(rescan.disabled,true);assert.equal(rescan.getAttribute('aria-busy'),'true');assert.equal(calls[0].signal.aborted,false);rescan.dispatchEvent(event('click'));assert.equal(calls.length,1);scope.dispose();assert.equal(calls[0].signal.aborted,true);release();await tick();assert.equal(errors.length,0);assert.equal(view.node.isConnected,false);
});


test('selected-device Resources Sessions and Logs expose only the matching bounded projection',()=>{
  const {view,scope,h}=mount('selection'),m=fixture();m.deviceDetail={deviceId:'device-2',resources:{state:'active',items:[{title:'Phone battery',value:67,unit:'%',source:'Saved owner'}]},sessions:{state:'active',items:[{title:'Outgoing file transfer',status:'Active',detail:'100 / 200 bytes reported.'}]},logs:{state:'active',items:[{title:'Transfer observation',status:'Active'}]}};m.resources={items:[{title:'PRIVATE_OTHER_RESOURCE'}]};m.sessions={items:[{title:'PRIVATE_OTHER_SESSION'}]};m.recentActivity={items:[{label:'PRIVATE_GLOBAL_LOG'}]};view.update(m);
  const content=view.node.querySelector('.nm-devices-detail-content'),tabs=view.node.querySelectorAll('.nm-devices-detail-tab');for(const [key,expected]of [['resources','67 %'],['sessions','100 / 200'],['logs','Transfer observation']]){tabs.find(tab=>tab.dataset.deviceDetailTab===key).dispatchEvent(event('click'));assert.match(content.textContent,new RegExp(expected));assert.doesNotMatch(content.textContent,/PRIVATE_/);}
  assert.equal(h.calls.length,0);m.selectedId='device-3';view.update(m);assert.match(content.textContent,/Offline handset/);assert.doesNotMatch(content.textContent,/Transfer observation|100 \/ 200|67 %/);m.deviceDetail={deviceId:'device-3',logs:{state:'active',items:[{title:'New selected observation'}]}};view.update(m);assert.match(content.textContent,/New selected observation/);scope.dispose();
});

test('inline detail navigation supports roving keyboard focus without an action or a tab change on focus alone',()=>{
  const {view,d,scope,h}=mount('selection');view.update(fixture());const tabs=view.node.querySelectorAll('.nm-devices-detail-tab');assert.ok(tabs.every(tab=>tab.getAttribute('role')==='tab'));assert.equal(tabs.filter(tab=>tab.tabIndex===0).length,1);tabs[0].focus();tabs[0].dispatchEvent(event('keydown',{key:'ArrowRight'}));assert.equal(d.activeElement,tabs[1]);assert.equal(view.node.dataset.detailTab,'overview');tabs[1].dispatchEvent(event('click'));assert.equal(view.node.dataset.detailTab,'resources');assert.equal(tabs[1].tabIndex,0);assert.equal(tabs[0].tabIndex,-1);tabs[1].dispatchEvent(event('keydown',{key:'End'}));assert.equal(d.activeElement,tabs[4]);tabs[4].dispatchEvent(event('keydown',{key:'Home'}));assert.equal(d.activeElement,tabs[0]);assert.equal(h.calls.length,0);scope.dispose();tabs[1].dispatchEvent(event('click'));assert.equal(view.node.dataset.detailTab,'resources');
});

test('revocation clears inline facts and malicious structured values remain inert',()=>{
  const {view,scope}=mount('selection'),m=fixture();m.deviceDetail={deviceId:'device-2',resources:{items:[{title:'<img src=x onerror=run()>',value:0,unit:'%',detail:'Saved fact'}]}};view.update(m);view.node.querySelectorAll('.nm-devices-detail-tab').find(tab=>tab.dataset.deviceDetailTab==='resources').dispatchEvent(event('click'));const content=view.node.querySelector('.nm-devices-detail-content');assert.match(content.textContent,/<img/);assert.match(content.textContent,/0 %/);assert.equal(content.querySelector('img'),null);view.update({...m,connected:false});assert.doesNotMatch(content.textContent,/Saved fact|0 %|<img/);assert.match(content.textContent,/Current details unavailable/);scope.dispose();
});


test('overview battery comes only from the same selected saved resource observation',()=>{
 const {view,scope}=mount('device-info'),m=fixture();m.deviceDetail={deviceId:'device-2',resources:{items:[{title:'Phone battery',value:67,unit:'%',status:'Saved observation'}]}};view.update(m);assert.match(view.node.textContent,/Battery67 % \(saved\)/);m.selectedId='device-3';view.update(m);assert.match(view.node.textContent,/BatteryNot reported/);assert.doesNotMatch(view.node.textContent,/67/);scope.dispose();
});
