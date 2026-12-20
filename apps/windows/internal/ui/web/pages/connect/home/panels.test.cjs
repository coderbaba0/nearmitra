'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const Panels=require('./panels.js'),{definitions}=require('../../../widgets/home-panels.js'),{WidgetRegistry}=require('../../../framework/registry/widgets.js'),{Scope}=require('../../../framework/lifecycle/scope.js'),{document,event}=require('../../../components/test-dom.cjs');
const reference=require('../../../../../../../../tests/fixtures/home-reference.cjs');
const {Dispatcher}=require('../../../framework/actions/dispatcher.js');
const tick=()=>new Promise(resolve=>setImmediate(resolve));
function actionHarness({run=()=>{},permitted=()=>true}={}){
  const calls=[],context={generation:1,selection:null};
  const actions=new Dispatcher(['ui.home.open','ui.home.rescan','ui.home.nfc.read'].map(id=>({id,validate:input=>id==='ui.home.open'?typeof input.page==='string'&&!Object.hasOwn(input,'url'):Object.keys(input).length===0,async run(input,captured,options){calls.push({id,input,captured,signal:options.signal});await run(id,input,options);}})),{capture:()=>({...context}),isCurrent:captured=>captured.generation===context.generation&&captured.selection===context.selection,permitted});
  return {actions,calls,context};
}

test('six built-in Home definitions declare fixed semantic actions and reject executable configuration',()=>{
  const registry=new WidgetRegistry();for(const definition of definitions){assert.equal(definition.version,1);assert.ok(definition.allowedActions.includes('ui.home.open'));assert.ok(definition.allowedActions.every(id=>['ui.home.open','ui.home.rescan','ui.home.nfc.read','ui.home.pin'].includes(id)));assert.equal(definition.validateConfig({}),true);assert.equal(definition.validateConfig({url:'https://example.invalid'}),false);assert.equal(definition.validateConfig({renderer:'run'}),false);assert.equal(definition.validateConfig(null),false);registry.register(definition);}registry.seal();assert.equal(definitions.length,6);assert.equal(registry.resolve('external.home',1),null);for(const definition of definitions)assert.equal(registry.resolve(definition.type,1).render,definition.render);
});

test('missing Home sections remain unavailable without sample devices, fabricated counts, requests or media activation',()=>{
  const d=document(),scope=new Scope(),previousFetch=global.fetch;let requests=0;global.fetch=()=>{requests++;throw Error('Presentation must not access providers');};
  try{
    for(const definition of definitions){const view=definition.render(d,{title:definition.type},scope);d.body.append(view.node);view.update({});assert.equal(view.node.dataset.state,'unavailable');assert.match(view.node.textContent,/unavailable/i);assert.doesNotMatch(view.node.textContent,/SM-M045F|K82001|28\.6|10:42 PM|\(2\)|\(20\)/);for(const button of view.node.querySelectorAll('.nm-home-panel-button'))assert.equal(button.disabled,true);assert.equal(view.node.querySelectorAll('audio,video,iframe,script,img').length,0);}
    assert.equal(requests,0);scope.dispose();assert.equal(d.body.children.length,0);
  }finally{global.fetch=previousFetch;scope.dispose();}
});

test('actual display rows preserve unknown trust and reachability while selection/filtering remain local',()=>{
  const d=document(),scope=new Scope(),view=Panels.devices(d,{title:'Devices & Resources'},scope);d.body.append(view.node);
  const snapshot={devices:{state:'active',groups:[{id:'cached',label:'Cached devices',icon:'groups'}],items:[{id:'revision-a-row-1',group:'cached',name:'Reported name',detail:'Cached reachability; unverified identity.',online:null,trust:{state:'unknown',label:'Trust unknown'}},{id:'revision-a-row-2',group:'cached',name:'Another cached peer',online:true,trust:{state:'unknown'}}]}};
  view.update(snapshot);assert.equal(view.getSelected(),'revision-a-row-1');assert.match(view.node.querySelector('.nm-home-inspector').textContent,/Trust unknown/);assert.equal(view.node.querySelector('.nm-home-inspector').querySelector('.nm-home-trusted'),null);assert.equal(view.node.querySelector('.nm-home-online-dot').dataset.state,'unknown');assert.equal(view.node.querySelectorAll('.nm-home-resource').length,0);
  const rows=view.node.querySelectorAll('.nm-home-device-row'),oldRow=rows[1];oldRow.dispatchEvent(event('click'));assert.equal(view.getSelected(),'revision-a-row-2');const search=view.node.querySelector('input');search.value='Reported name';search.dispatchEvent(event('input'));assert.equal(rows.filter(row=>!row.hidden).length,1);assert.equal(view.getSelected(),'revision-a-row-2');
  view.update({devices:{state:'stale',items:[{id:'revision-b-row-1',name:'Later cached row',online:false}],lastError:'Latest cache update did not complete.'}});assert.equal(view.getSelected(),'revision-b-row-1');assert.equal(view.node.dataset.state,'stale');assert.match(view.node.querySelector('.nm-home-state-label').textContent,/Stale/);oldRow.dispatchEvent(event('click'));assert.equal(view.getSelected(),'revision-b-row-1');
  const text=view.node.textContent;scope.dispose();view.update(reference);assert.equal(view.node.textContent,text);assert.equal(view.node.isConnected,false);
});

test('saved results retain known zero, units, original provenance, SIMULATED and current failure independently',()=>{
  const d=document(),view=Panels.savedWorkspace(d,{title:'Workspace & Agent'});d.body.append(view.node);const observedAt='2026-12-15T10:00:00Z';
  const model={savedWorkspace:{state:'stale',items:[{id:'saved',view:'workspace',title:'Owner report',detail:'Saved value; no new provider read.',value:0,unit:'kg',state:'stale',status:'Stale saved observation',source:'Saved owner cache',observedAt,simulated:true,lastError:'Latest explicit attempt failed.'}]}};
  view.update(model);assert.equal(view.node.querySelector('.nm-home-saved-value').textContent,'0 kg');assert.match(view.node.textContent,/SIMULATED/);assert.match(view.node.textContent,/Saved owner cache/);assert.match(view.node.textContent,new RegExp(observedAt));assert.match(view.node.textContent,/Latest explicit attempt failed/);
  model.savedWorkspace.items[0].value=100;const tabs=view.node.querySelectorAll('.nm-home-saved-tab');tabs[0].focus();tabs[0].dispatchEvent(event('keydown',{key:'ArrowRight'}));assert.equal(d.activeElement,tabs[1]);assert.equal(tabs[0].getAttribute('aria-selected'),'true');tabs[2].dispatchEvent(event('click'));assert.equal(view.node.querySelector('.nm-home-saved-value').textContent,'0 kg');view.update({savedWorkspace:{state:'empty',items:[]}});assert.equal(view.node.dataset.state,'empty');assert.match(view.node.textContent,/No saved results/);view.dispose();
});

test('device/model accessors and markup remain inert and unknown operational inventories never become zero',()=>{
  const d=document(),device=Panels.devices(d,{});let reads=0;const poisoned={};Object.defineProperty(poisoned,'devices',{get(){reads++;return reference.devices;}});device.update(poisoned);assert.equal(reads,0);assert.equal(device.node.dataset.state,'unavailable');
  const bad={state:'active',items:[]};Object.defineProperty(bad,'source',{enumerable:true,get(){reads++;return 'secret';}});device.update({devices:bad});assert.equal(reads,0);assert.equal(device.node.dataset.state,'unavailable');device.dispose();
  const sessions=Panels.sessions(d,{title:'Active Sessions'});sessions.update({sessions:{state:'unavailable'}});assert.doesNotMatch(sessions.node.querySelector('.nm-home-panel-title').textContent,/\(0\)/);sessions.update({sessions:{state:'empty',count:0,items:[]}});assert.match(sessions.node.querySelector('.nm-home-panel-title').textContent,/\(0\)/);sessions.dispose();
  const activity=Panels.recentActivity(d,{});activity.update({recentActivity:{state:'active',items:[{id:'x',label:'<img onerror=alert(1)>',time:'<script>run()</script>',state:'unknown'}]}});assert.equal(activity.node.querySelector('img'),null);assert.equal(activity.node.querySelector('script'),null);assert.match(activity.node.textContent,/<img/);activity.dispose();
});

test('original visual reference values exist only in isolated test data and can feed the same production definitions',()=>{
  const source=fs.readFileSync(path.join(__dirname,'panels.js'),'utf8')+fs.readFileSync(path.join(__dirname,'../../../widgets/home-panels.js'),'utf8');assert.doesNotMatch(source,/SM-M045F|K82001|192\.168\.1\.24|28\.6|10:42 PM|Temp Simulator|home-reference/);
  assert.ok(Object.isFrozen(reference));const d=document(),scope=new Scope();for(const definition of definitions){const view=definition.render(d,{},scope);d.body.append(view.node);view.update(reference);assert.equal(view.node.dataset.state,'active');}assert.match(d.body.textContent,/SM-M045F/);assert.match(d.body.textContent,/28\.6 °C/);assert.match(d.body.textContent,/Implemented \(20\)/);assert.match(d.body.textContent,/Active Sessions \(2\)/);scope.dispose();assert.equal(d.body.children.length,0);
});

test('trusted quick actions are available when connected, mount is inert and model fields cannot choose executable commands',async()=>{
  const d=document(),h=actionHarness(),view=Panels.quickActions(d,{},null,{actions:h.actions});d.body.append(view.node);view.update({connected:true,quickActions:{state:'active',items:[]}});
  const tiles=view.node.querySelectorAll('.nm-home-quick-tile');assert.equal(tiles.length,8);assert.ok(tiles.every(button=>!button.disabled));assert.equal(h.calls.length,0);
  tiles.find(button=>button.textContent==='Camera').dispatchEvent(event('click'));await tick();assert.equal(h.calls.length,1);assert.equal(h.calls[0].id,'ui.home.open');assert.deepEqual(JSON.parse(JSON.stringify(h.calls[0].input)),{page:'camera',focus:'camera'});
  view.update({connected:true,quickActions:{state:'active',items:[{id:'/api/capture',label:'Camera',icon:'camera',url:'/api/capture',action:'ui.home.nfc.read'}]}});const unknown=view.node.querySelector('.nm-home-quick-tile');assert.equal(unknown.disabled,true);unknown.dispatchEvent(event('click'));await tick();assert.equal(h.calls.length,1);
  view.update({connected:true,quickActions:{state:'active',items:[{id:'camera',label:'Camera',icon:'camera',url:'/api/capture',action:'ui.home.nfc.read'}]}});view.node.querySelector('.nm-home-quick-tile').dispatchEvent(event('click'));await tick();assert.equal(h.calls.length,2);assert.equal(h.calls[1].id,'ui.home.open');assert.equal(h.calls[1].input.page,'camera');view.dispose();
});

test('non-scalar action/resource IDs and poisoned connection fields stay inert without coercion or invoking getters',()=>{
  const d=document(),h=actionHarness(),quick=Panels.quickActions(d,{},null,{actions:h.actions}),devices=Panels.devices(d,{},null,{actions:h.actions});let reads=0;const poisoned={quickActions:{state:'active',items:[{id:'camera',label:'Camera'}]}};Object.defineProperty(poisoned,'connected',{get(){reads++;return true;}});quick.update(poisoned);assert.equal(reads,0);assert.equal(quick.node.querySelector('.nm-home-quick-tile').disabled,true);
  quick.update({connected:true,quickActions:{state:'active',items:[{id:{toString:'not executable'},label:'Unsafe identifier'}]}});assert.equal(quick.node.querySelector('.nm-home-quick-tile').disabled,true);
  devices.update({connected:true,networkMode:{toString:'not executable'},devices:{state:'active',items:[{id:'safe-row',name:'Saved row',resources:[{id:{toString:'not executable'},label:'Unknown resource'}]}]}});assert.equal(devices.node.querySelector('.nm-home-resource').disabled,true);assert.equal(h.calls.length,0);quick.dispose();devices.dispose();
});

test('device row selection is explicit and resource buttons only open fixed existing workflows without starting capture or granting trust',async()=>{
  const d=document(),h=actionHarness(),selected=[],view=Panels.devices(d,{},null,{actions:h.actions,onSelectDevice:id=>selected.push(id)});d.body.append(view.node);
  const resources=[{id:'camera',label:'Camera',icon:'camera'},{id:'nfc',label:'NFC',icon:'nfc'},{id:'arbitrary.endpoint',label:'Capture',icon:'camera',url:'/api/capture'}],model={connected:true,networkMode:'lan',devices:{state:'active',selectedId:null,items:[{id:'one',name:'One',online:true,trust:{state:'unknown',label:'Trust unknown'},resources},{id:'two',name:'Two',resources}]}};
  view.update(model);assert.equal(selected.length,0);assert.equal(h.calls.length,0);assert.equal(view.node.getAttribute('role'),'tabpanel');assert.equal(view.node.id,'nm-home-devices-panel');
  view.node.querySelectorAll('.nm-home-device-row')[1].dispatchEvent(event('click'));assert.deepEqual(selected,['two']);assert.equal(h.calls.length,0);
  model.devices.selectedId='one';view.update(model);assert.equal(view.getSelected(),'one');assert.deepEqual(selected,['two']);
  const buttons=view.node.querySelectorAll('.nm-home-resource');assert.equal(buttons[2].disabled,true);buttons[0].dispatchEvent(event('click'));await tick();assert.equal(h.calls[0].id,'ui.home.open');assert.deepEqual(JSON.parse(JSON.stringify(h.calls[0].input)),{page:'camera',focus:'camera'});assert.equal(Object.hasOwn(h.calls[0].input,'target'),false);
  const permission=view.node.querySelector('.nm-home-inspector-actions').querySelectorAll('button')[1];permission.dispatchEvent(event('click'));await tick();assert.equal(h.calls[1].input.page,'security');assert.equal(h.calls[1].input.focus,'permissions');
  const rescan=view.node.querySelectorAll('button').find(button=>button.getAttribute('aria-label')==='Rescan devices');rescan.dispatchEvent(event('click'));await tick();assert.equal(h.calls[2].id,'ui.home.rescan');view.dispose();
});

test('NFC mode never reads on render and displays a tag only from explicit real result data',async()=>{
  const d=document(),h=actionHarness(),view=Panels.devices(d,{},null,{actions:h.actions});d.body.append(view.node);view.update({connected:true,networkMode:'nfc',nfc:{state:'empty'},devices:{state:'empty',items:[]}});
  assert.match(view.node.textContent,/No NFC tag has been read/);assert.equal(h.calls.length,0);assert.equal(view.node.querySelectorAll('.nm-home-device-row').length,0);const button=view.node.querySelectorAll('button').find(button=>button.textContent==='Read NFC tag');assert.equal(button.disabled,false);button.dispatchEvent(event('click'));await tick();assert.equal(h.calls.length,1);assert.equal(h.calls[0].id,'ui.home.nfc.read');
  view.update({connected:true,networkMode:'nfc',nfc:{state:'active',tagId:'ACTUAL-TAG',data:{kind:'Actual read result'},observedAt:'2026-12-15T14:00:00Z'},devices:{state:'empty',items:[]}});assert.match(view.node.textContent,/Tag ID: ACTUAL-TAG/);assert.match(view.node.textContent,/Actual read result/);assert.equal(h.calls.length,1);view.dispose();
});

test('WAN settings belongs directly before compact device search only in WAN mode, with passive updates and plain Online dots',()=>{
  const d=document(),scope=new Scope();let opened=0;const view=Panels.devices(d,{},scope,{onWAN:()=>opened++});d.body.append(view.node);
  const model={connected:true,wan:{state:'enabled'},devices:{state:'active',items:[{id:'one',name:'Saved peer',online:true}]}};
  const settings=view.node.querySelector('.nm-home-wan-settings'),tools=view.node.querySelector('.nm-home-device-tools');assert.equal(tools.children[1].className,'nm-home-search');assert.equal(tools.children[0],settings);
  for(const networkMode of ['lan','p2p','bluetooth','usb','nfc']){view.update({...model,networkMode});assert.equal(settings.hidden,true);settings.dispatchEvent(event('click'));assert.equal(opened,0);}
  view.update({...model,networkMode:'wan'});assert.equal(settings.hidden,false);assert.equal(settings.dataset.state,'active');assert.match(settings.title,/Enabled/);assert.equal(opened,0);settings.dispatchEvent(event('click'));assert.equal(opened,1);
  const dot=view.node.querySelector('.nm-home-online-dot');assert.equal(dot.textContent,'');assert.equal(dot.getAttribute('aria-hidden'),'true');assert.equal(dot.querySelector('svg'),null);assert.equal(view.node.querySelector('.nm-home-pill-online').textContent,'Online');
  view.update({...model,wan:{state:'disabled'},networkMode:'wan'});assert.match(settings.title,/Disabled/);assert.equal(settings.dataset.state,'offline');assert.equal(opened,1);scope.dispose();settings.dispatchEvent(event('click'));assert.equal(opened,1);
});

test('saved WAN cards have real in-card pin/remove menus and public candidates have exact explicit Connect',async()=>{
  const d=document(),scope=new Scope(),effects=[];const view=Panels.devices(d,{},scope,{actions:{known:()=>true,async dispatch(id,input){effects.push({id,input});return {status:'ok'};}},onWANAction:(id,kind)=>effects.push({id,kind})});d.body.append(view.node);
  const snapshot={connected:true,networkMode:'wan',devices:{state:'active',items:[{id:'device-1',group:'wan',name:'Saved laptop',wanKind:'saved',online:false,pinAvailable:true,pinned:false},{id:'device-2',group:'wan-public',name:'Public laptop',wanKind:'public',online:true},{id:'device-3',group:'wan-public',name:'Offline public',wanKind:'public',online:false}]}};
  view.update(snapshot);assert.deepEqual(effects,[]);const menu=view.node.querySelector('.nm-home-device-menu'),row=menu.parentElement;assert.equal(row.classList.contains('nm-home-wan-saved-card'),true);assert.equal(row.querySelector('.nm-home-device-pin'),null);const items=menu.querySelectorAll('button').filter(n=>n.getAttribute('role')==='menuitem');assert.deepEqual(items.map(n=>n.textContent),['Pin device','Remove saved device']);
  menu.querySelector('button').dispatchEvent(event('click'));assert.equal(menu.querySelector('.nm-action-menu-panel').hidden,false);items[0].focus();view.update({...snapshot,devices:{...snapshot.devices,state:'loading'},footer:{items:[{id:'cpu',text:'CPU 30%'}]}});view.update(snapshot);assert.equal(view.node.querySelector('.nm-home-device-menu'),menu);assert.equal(menu.querySelector('.nm-action-menu-panel').hidden,false);assert.equal(d.activeElement,items[0]);items[0].dispatchEvent(event('click'));await tick();assert.deepEqual(effects,[{id:'ui.home.pin',input:{deviceId:'device-1'}}]);
  menu.querySelector('button').dispatchEvent(event('click'));items[1].dispatchEvent(event('click'));assert.deepEqual(effects.at(-1),{id:'device-1',kind:'saved'});const connect=view.node.querySelectorAll('.nm-home-wan-connect');assert.equal(connect.length,2);assert.equal(connect[1].disabled,true);connect[0].dispatchEvent(event('click'));assert.deepEqual(effects.at(-1),{id:'device-2',kind:'public'});
  scope.dispose();const total=effects.length;items[1].dispatchEvent(event('click'));assert.equal(effects.length,total);
});

test('WAN reachability and timestamp updates keep row, scroll, open menu and focus while removal retires old actions',()=>{const d=document(),scope=new Scope(),calls=[],view=Panels.devices(d,{},scope,{actions:{known:()=>true,dispatch:async()=>({status:'ok'})},onWANAction:(id,kind)=>calls.push({id,kind})});d.body.append(view.node);const item={id:'device-1',group:'wan',name:'Saved laptop',wanKind:'saved',online:true,pinAvailable:true,pinned:false,detail:'Online · WAN',observedAt:'2026-12-19T01:00:00Z'},snapshot={connected:true,networkMode:'wan',devices:{state:'active',selectedId:'device-1',items:[item]}};view.update(snapshot);const row=view.node.querySelector('.nm-home-device-row'),list=view.node.querySelector('.nm-home-device-list'),menu=view.node.querySelector('.nm-home-device-menu');list.scrollTop=80;menu.querySelector('button').dispatchEvent(event('click'));const remove=menu.querySelectorAll('button').find(node=>node.textContent==='Remove saved device');remove.focus();view.update({...snapshot,devices:{...snapshot.devices,items:[{...item,online:false,detail:'Offline · WAN',observedAt:'2026-12-19T01:01:00Z'}]}});assert.equal(view.node.querySelector('.nm-home-device-row'),row);assert.equal(list.scrollTop,80);assert.equal(d.activeElement,remove);assert.equal(menu.querySelector('.nm-action-menu-panel').hidden,false);assert.match(row.textContent,/Offline/);assert.equal(row.querySelector('.nm-home-online-dot').dataset.state,'offline');view.update({...snapshot,devices:{state:'empty',items:[]}});remove.dispatchEvent(event('click'));assert.deepEqual(calls,[]);scope.dispose();});

test('saved reads and View All routes reuse existing resources, sessions and logs instead of inventing fresh operation bindings',async()=>{
  const d=document(),h=actionHarness(),saved=Panels.savedWorkspace(d,{},null,{actions:h.actions}),sessions=Panels.sessions(d,{},null,{actions:h.actions}),activity=Panels.recentActivity(d,{},null,{actions:h.actions});d.body.append(saved.node,sessions.node,activity.node);
  saved.update({connected:true,savedWorkspace:{state:'active',items:[{id:'saved',title:'Saved value',value:0,state:'active',view:'workspace',operation_id:'/api/fresh',status:'Read'}]}});saved.node.querySelector('.nm-home-saved-more').dispatchEvent(event('click'));await tick();assert.equal(h.calls[0].id,'ui.home.open');assert.deepEqual(JSON.parse(JSON.stringify(h.calls[0].input)),{page:'resources',focus:'resources'});
  sessions.update({connected:true,sessions:{state:'empty',count:0,items:[]}});activity.update({connected:true,recentActivity:{state:'empty',items:[]}});sessions.node.querySelector('.nm-home-view-all').dispatchEvent(event('click'));await tick();activity.node.querySelector('.nm-home-view-all').dispatchEvent(event('click'));await tick();assert.equal(h.calls[1].input.page,'sessions');assert.equal(h.calls[2].input.page,'logs');assert.ok(h.calls.every(call=>call.id==='ui.home.open'));saved.dispose();sessions.dispose();activity.dispose();
});

test('permission denial never reaches controller work and disposed pending buttons retain the real action lease without late feedback',async()=>{
  const d=document(),denied=actionHarness({permitted:()=>false}),errors=[],view=Panels.quickActions(d,{},null,{actions:denied.actions,onError:message=>errors.push(message)});d.body.append(view.node);view.update({connected:true});view.node.querySelector('.nm-home-quick-tile').dispatchEvent(event('click'));await tick();assert.equal(denied.calls.length,0);assert.deepEqual(errors,['This action is unavailable or needs permission.']);view.dispose();
  let finish;const held=new Promise(resolve=>{finish=resolve;}),h=actionHarness({run:()=>held}),scope=new Scope(),pending=Panels.quickActions(d,{},scope,{actions:h.actions,onError:message=>errors.push(message)});d.body.append(pending.node);pending.update({connected:true});const button=pending.node.querySelector('.nm-home-quick-tile');button.dispatchEvent(event('click'));button.dispatchEvent(event('click'));assert.equal(h.calls.length,1);assert.equal(h.actions.pending,1);assert.equal(button.getAttribute('aria-busy'),'true');scope.dispose();assert.equal(h.calls[0].signal.aborted,true);assert.equal(h.actions.pending,1);finish();await tick();assert.equal(h.actions.pending,0);assert.equal(errors.length,1);assert.equal(pending.node.isConnected,false);
});

test('ordinary feed renders do not cancel an admitted NFC read or permit a duplicate while its actual work is pending',async()=>{
  const d=document();let finish;const held=new Promise(resolve=>{finish=resolve;}),h=actionHarness({run:()=>held}),view=Panels.devices(d,{},null,{actions:h.actions});d.body.append(view.node);
  const initial={connected:true,networkMode:'nfc',nfc:{state:'empty'},devices:{state:'empty',items:[]}};view.update(initial);view.node.querySelectorAll('button').find(button=>button.textContent==='Read NFC tag').dispatchEvent(event('click'));assert.equal(h.calls.length,1);assert.equal(h.actions.pending,1);
  view.update({...initial,nfc:{state:'loading'}});assert.equal(h.calls[0].signal.aborted,false);const replacement=view.node.querySelectorAll('button').find(button=>button.textContent==='Read NFC tag');assert.equal(replacement.disabled,true);replacement.dispatchEvent(event('click'));assert.equal(h.calls.length,1);
  finish();await tick();assert.equal(h.actions.pending,0);assert.equal(replacement.disabled,false);view.update({...initial,nfc:{state:'active',tagId:'REAL-READ-RESULT'}});assert.match(view.node.textContent,/REAL-READ-RESULT/);view.dispose();assert.equal(h.calls[0].signal.aborted,true);
});
