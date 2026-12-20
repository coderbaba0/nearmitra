'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const Accent=require('./accent.js'),T=require('../components/test-dom.cjs'),{Scope}=require('../framework/lifecycle/scope.js');
function fixture({raw=null,readError=false,writeError=false,noStorage=false}={}){
  const document=T.document(),host=document.createElement('div'),events=new EventTarget(),writes=[],state=new Map(raw===null?[]:[[Accent.STORAGE_KEY,raw]]);document.body.append(host);host.dataset.nmUi='';host.dataset.theme='dark';
  let adds=0,removes=0;const add=events.addEventListener.bind(events),remove=events.removeEventListener.bind(events);events.addEventListener=(...args)=>{adds++;return add(...args);};events.removeEventListener=(...args)=>{removes++;return remove(...args);};
  const storage=noStorage?null:{getItem(key){if(readError)throw Error('PRIVATE_STORAGE_ERROR');return state.get(key)??null;},setItem(key,value){if(writeError)throw Error('PRIVATE_STORAGE_ERROR');writes.push({key,value});state.set(key,value);}};
  const scope=new Scope(),manager=Accent.mount(document,host,{storage,eventTarget:events,parentScope:scope});
  return {document,host,events,writes,state,storage,scope,manager,counts:()=>({adds,removes}),event(key,newValue,storageArea=storage){events.dispatchEvent(T.event('storage',{key,newValue,storageArea}));}};
}
test('a fresh presentation uses one default palette without a storage write or backend side effect',()=>{
 const f=fixture();assert.equal(f.host.dataset.accent,'mint');assert.equal(f.host.dataset.theme,'dark');assert.deepEqual(f.manager.getSnapshot(),{id:'mint',label:'Mint',saved:false,state:'default',notice:'Default accent color.'});assert.equal(f.writes.length,0);assert.deepEqual(f.counts(),{adds:1,removes:0});assert.ok(Object.isFrozen(f.manager.getSnapshot()));f.scope.dispose();
});
test('eight immutable source presets are the only accepted choices and cannot carry executable CSS',()=>{
 const f=fixture(),before=f.manager.getSnapshot();assert.equal(Accent.PALETTE.length,8);assert.equal(new Set(Accent.PALETTE.map(x=>x.id)).size,8);assert.ok(Object.isFrozen(Accent.PALETTE));let getters=0;
 for(const entry of Accent.PALETTE){assert.ok(Object.isFrozen(entry));for(const key of ['dark','light','swatch'])assert.match(entry[key],/^#[0-9a-f]{6}$/);}
 for(const bad of [null,{},[],42,'#ff0000','url(https://private.invalid)','blue;display:none','BLUE','__proto__',{get id(){getters++;return 'blue';}}]){assert.equal(f.manager.setAccent(bad).status,'denied');assert.equal(f.manager.getSnapshot(),before);}
 assert.equal(getters,0);assert.equal(f.writes.length,0);assert.throws(()=>{Accent.PALETTE[0].dark='#fff';});f.scope.dispose();
});
test('an explicit accepted color updates one source selector and persists only its bounded presentation record',()=>{
 const f=fixture(),received=[],off=f.manager.subscribe(value=>received.push(value));assert.equal(received.length,0);
 const reply=f.manager.setAccent('violet');assert.equal(reply.status,'ok');assert.equal(reply.saved,true);assert.equal(f.host.dataset.accent,'violet');assert.equal(received.length,1);assert.deepEqual(JSON.parse(f.writes[0].value),{version:1,accent:'violet'});assert.equal(f.writes[0].key,Accent.STORAGE_KEY);assert.doesNotMatch(f.writes[0].value,/permission|url|path|token|theme|color|css/);assert.equal(f.manager.setAccent('violet').status,'ok');assert.equal(f.writes.length,1);off();f.manager.setAccent('blue');assert.equal(received.length,1);f.scope.dispose();
});
test('a saved preference restores immediately before a page renders without rewriting it',()=>{
 const f=fixture({raw:'{"version":1,"accent":"blue"}'});assert.equal(f.host.dataset.accent,'blue');assert.equal(f.manager.getSnapshot().saved,true);assert.equal(f.writes.length,0);f.scope.dispose();
});
test('invalid, oversized, cross-version and injected saved records are preserved and never interpreted as CSS',()=>{
 for(const raw of ['bad',JSON.stringify({version:2,accent:'blue'}),JSON.stringify({version:1,accent:'url(x)'}),JSON.stringify({version:1,accent:'pink',css:'display:none'}),'{"version":1,"accent":"mint","__proto__":{"theme":"light"}}',' '.repeat(257),JSON.stringify({version:1}),JSON.stringify(['blue'])]){
  const f=fixture({raw});assert.equal(f.host.dataset.accent,'mint');assert.equal(f.manager.getSnapshot().state,'invalid');assert.equal(f.manager.getSnapshot().saved,false);assert.equal(f.state.get(Accent.STORAGE_KEY),raw);assert.equal(f.writes.length,0);assert.equal(f.manager.setAccent('teal').status,'ok');assert.deepEqual(JSON.parse(f.state.get(Accent.STORAGE_KEY)),{version:1,accent:'teal'});f.scope.dispose();
 }
});
test('unavailable or failing storage leaves a functional session choice with honest static feedback',()=>{
 for(const options of [{noStorage:true},{readError:true,writeError:true},{writeError:true}]){
  const f=fixture(options),reply=f.manager.setAccent('orange');assert.equal(reply.status,'ok');assert.equal(reply.id,'orange');assert.equal(reply.saved,false);assert.equal(reply.state,'session');assert.equal(f.host.dataset.accent,'orange');assert.match(reply.notice,/could not be saved/i);assert.doesNotMatch(reply.notice,/PRIVATE_STORAGE/);assert.equal(f.writes.length,0);f.scope.dispose();
 }
});
test('cross-window changes update the shared presentation without writing back or adopting unknown data',()=>{
 const f=fixture({raw:'{"version":1,"accent":"blue"}'}),received=[];f.manager.subscribe(value=>received.push(value));f.event(Accent.STORAGE_KEY,'{"version":1,"accent":"pink"}');assert.equal(f.host.dataset.accent,'pink');assert.equal(f.manager.getSnapshot().saved,true);assert.equal(f.writes.length,0);
 f.event(Accent.STORAGE_KEY,'{"version":1,"accent":"url(x)"}');assert.equal(f.host.dataset.accent,'pink');assert.equal(f.manager.getSnapshot().state,'invalid');assert.equal(f.manager.getSnapshot().saved,false);assert.equal(f.writes.length,0);
 f.event('other-key','{"version":1,"accent":"amber"}');f.event(Accent.STORAGE_KEY,'{"version":1,"accent":"amber"}',{});assert.equal(f.host.dataset.accent,'pink');assert.equal(received.length,2);
 f.event(Accent.STORAGE_KEY,null);assert.equal(f.host.dataset.accent,'mint');assert.equal(f.manager.getSnapshot().state,'default');f.event(Accent.STORAGE_KEY,'{"version":1,"accent":"cyan"}');f.event(null,null);assert.equal(f.host.dataset.accent,'mint');assert.equal(f.writes.length,0);f.scope.dispose();
});
test('a broken subscriber cannot prevent application-wide updates or another subscriber',()=>{
 const f=fixture(),seen=[];f.manager.subscribe(()=>{throw Error('PRIVATE_VIEW_FAILURE');});f.manager.subscribe(value=>seen.push(value.id));assert.equal(f.manager.setAccent('amber').status,'ok');assert.equal(f.host.dataset.accent,'amber');assert.deepEqual(seen,['amber']);assert.doesNotMatch(JSON.stringify(f.manager.getSnapshot()),/PRIVATE_VIEW/);f.scope.dispose();
});
test('one owner and retained scope disposal remove only the owned selector and stop updates',()=>{
 const f=fixture();assert.throws(()=>Accent.mount(f.document,f.host,{storage:f.storage,eventTarget:f.events}));let calls=0;f.manager.subscribe(()=>calls++);f.manager.setAccent('cyan');f.scope.dispose();f.scope.dispose();assert.deepEqual(f.counts(),{adds:1,removes:1});assert.equal(f.host.dataset.accent,undefined);assert.equal(f.host.dataset.theme,'dark');assert.equal(f.host.dataset.nmUi,'');assert.equal(f.manager.setAccent('pink').status,'denied');f.event(Accent.STORAGE_KEY,'{"version":1,"accent":"pink"}');assert.equal(calls,1);assert.throws(()=>f.manager.subscribe(()=>{}));
 const next=Accent.mount(f.document,f.host,{storage:f.storage,eventTarget:f.events});assert.equal(next.getSnapshot().id,'cyan');next.dispose();
});
test('closed or invalid owner ports fail before changing a host',()=>{
 const document=T.document(),host=document.createElement('div'),scope=new Scope();scope.dispose();assert.throws(()=>Accent.mount(document,host,{parentScope:scope}));assert.equal(host.dataset.accent,undefined);assert.throws(()=>Accent.mount(document,host,{eventTarget:{addEventListener:true,removeEventListener:true}}));assert.equal(host.dataset.accent,undefined);assert.throws(()=>Accent.mount(T.document(),host));assert.equal(host.dataset.accent,undefined);
});
function luminance(hex){const channels=[1,3,5].map(i=>parseInt(hex.slice(i,i+2),16)/255).map(v=>v<=.04045?v/12.92:((v+.055)/1.055)**2.4);return channels.reduce((sum,v,i)=>sum+v*[.2126,.7152,.0722][i],0);}
function ratio(a,b){const values=[luminance(a),luminance(b)].sort((x,y)=>y-x);return(values[0]+.05)/(values[1]+.05);}
test('actual CSS presets preserve readable primary text, selected text and visible focus in both themes',()=>{
 const css=fs.readFileSync(path.join(__dirname,'accent.css'),'utf8');
 for(const entry of Accent.PALETTE)for(const light of [false,true]){
  const selector=light?'[data-nm-ui][data-theme=light][data-accent='+entry.id+']':'[data-nm-ui][data-accent='+entry.id+']',start=css.indexOf(selector+','+selector+' .nm-ref-canvas{');assert.ok(start>=0);const end=css.indexOf('}',start),block=css.slice(start,end),tokens=Object.fromEntries([...block.matchAll(/--nm-([a-z-]+):(#[0-9a-f]{6})/g)].map(m=>[m[1],m[2]])),background=light?'#ffffff':'#061521',text=light?'#172d3c':'#f0f4f7';
  for(const fill of ['accent','primary-hover','primary-pressed'])assert.ok(ratio(tokens[fill],tokens['accent-ink'])>=4.5,entry.id+' '+fill+' primary text contrast');
  for(const fill of ['home-selected-background','selected-hover','selected-pressed','hover-surface','pressed-surface'])assert.ok(ratio(tokens[fill],text)>=4.5,entry.id+' '+fill+' body contrast');
  assert.ok(ratio(tokens.accent,background)>=4.5,entry.id+' accent text contrast');assert.ok(ratio(tokens.focus,background)>=3,entry.id+' focus boundary contrast');
 }
});
test('shared CSS keeps semantic states, source swatches and forced colors independent from accent selection',()=>{
 const css=fs.readFileSync(path.join(__dirname,'accent.css'),'utf8');for(const entry of Accent.PALETTE)assert.ok(css.includes('[data-accent-choice='+entry.id+']{--nm-accent-swatch:'+entry.swatch+'}'));
 assert.match(css,/\.nm-status\[data-state=active\].*--nm-status-success/);assert.match(css,/@media\(forced-colors:active\)/);assert.match(css,/--nm-accent:Highlight;--nm-accent-ink:HighlightText;--nm-focus:Highlight/);assert.match(css,/button:focus-visible.*outline-color:var\(--nm-focus\)/);assert.doesNotMatch(css,/--nm-danger:|--nm-warning:|brand-mark|brand-node|animation:/);
});
