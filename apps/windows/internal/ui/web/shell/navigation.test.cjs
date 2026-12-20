'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const N=require('./navigation.js');

test('shell, page host and deep-link catalog share the same closed implemented pages including Resource Registry',()=>{
 const Shell=require('./desktop.js'),App=require('../pages/connect/home/app.js');assert.equal(Shell.implementedPages,N.implementedPages);assert.equal(App.implementedPages,N.implementedPages);assert.ok(Object.isFrozen(N.implementedPages));assert.equal(N.implementedPages.includes('resources'),true);assert.equal(new Set(N.implementedPages).size,N.implementedPages.length);for(const id of N.implementedPages)assert.ok(N.page(id));assert.equal(N.implementedPages.includes('extensions'),true);assert.equal(N.implementedPages.includes('protocols'),true);assert.equal(N.implementedPages.includes('mcp'),true);assert.equal(N.implementedPages.includes('settings'),true);assert.equal(N.implementedPages.includes('logs'),true);assert.equal(N.implementedPages.includes('__proto__'),false);assert.equal(Shell.navIcons.resources,'resources');
});
test('all twenty reference screens have unique immutable trusted IDs',()=>{
  assert.equal(N.pages.length,20);assert.equal(new Set(N.pages.map(p=>p.id)).size,20);
  assert.deepEqual(['connect','build','orchestrate','system','global'].map(group=>N.pages.filter(p=>p.group===group).length),[6,4,5,4,1]);
  assert.equal(N.page('groups').source,'planned');assert.equal(N.page('workspace').source,'planned');
  for(const item of N.pages){assert.ok(Object.isFrozen(item));assert.equal(N.page(item.id),item);assert.equal(item.url,undefined);assert.equal(item.execute,undefined);}
  assert.throws(()=>N.pages.push({id:'poison'}),TypeError);assert.equal(N.page('__proto__'),null);
});

test('Workspace is a trusted implemented UI page without manufacturing a workflow backend',()=>{
 assert.equal(N.implementedPages.includes('workspace'),true);assert.equal(N.page('workspace').group,'orchestrate');assert.equal(N.page('workspace').source,'planned');assert.equal(N.page('workspace').url,undefined);
});
test('page filtering cannot resolve a function name, HTML, URL or unknown action',()=>{
  assert.deepEqual(N.search('  CAMerA  ').map(p=>p.id),['camera']);
  for(const value of ['<img onerror=alert(1)>','https://example.invalid','constructor','fetch','read_fresh'])assert.deepEqual(N.search(value),[]);
  assert.equal(N.page('switchTab'),null);assert.equal(N.search('').length,20);
});


test('AI Agent is a trusted implemented page while generic agent backends stay absent',()=>{assert.equal(N.implementedPages.includes('ai'),true);assert.equal(N.page('ai').group,'orchestrate');assert.equal(N.page('ai').source,'partial');assert.equal(N.page('ai').url,undefined);});

test('context trail follows nested page actions and only accepts its current Back destination',()=>{
 const trail=N.createTrail();assert.deepEqual(trail.getSnapshot(),{current:'home',back:null,depth:0});
 for(const page of ['sessions','audio','camera'])assert.equal(trail.visit(page),true);
 assert.deepEqual(trail.getSnapshot(),{current:'camera',back:'audio',depth:3});
 assert.equal(trail.visit('home',{source:'back'}),false);assert.equal(trail.getSnapshot().depth,3);
 for(const [page,back,depth]of [['audio','sessions',2],['sessions','home',1],['home',null,0]]){
  assert.equal(trail.visit(page,{source:'back'}),true);assert.deepEqual(trail.getSnapshot(),{current:page,back,depth});
 }
 assert.equal(trail.visit('home',{source:'back'}),false);
});

test('menu and initial entry clear a contextual trail even on the same page',()=>{
 const trail=N.createTrail('camera');assert.deepEqual(trail.getSnapshot(),{current:'camera',back:null,depth:0});
 assert.equal(trail.visit('sessions'),true);assert.equal(trail.visit('sessions'),true);assert.equal(trail.getSnapshot().depth,1);
 assert.equal(trail.visit('sessions',{source:'menu'}),true);assert.deepEqual(trail.getSnapshot(),{current:'sessions',back:null,depth:0});
 trail.visit('chat');trail.visit('audio');assert.equal(trail.visit('settings',{source:'menu'}),true);assert.deepEqual(trail.getSnapshot(),{current:'settings',back:null,depth:0});
 trail.visit('logs');assert.equal(trail.visit('camera',{source:'initial'}),true);assert.deepEqual(trail.getSnapshot(),{current:'camera',back:null,depth:0});
});

test('context trail rejects untrusted page/source shapes without changing its current route',()=>{
 let reads=0;const poison={toString(){reads++;return 'chat';}},trail=N.createTrail('sessions'),initial=trail.getSnapshot();
 for(const id of ['__proto__','constructor','https://example.invalid','switchTab','',null,undefined,0,poison]){
  assert.equal(trail.visit(id),false);assert.deepEqual(trail.getSnapshot(),initial);if(id!==undefined)assert.throws(()=>N.createTrail(id),TypeError);
 }
 const getter={};Object.defineProperty(getter,'source',{get(){reads++;return 'menu';}});
 for(const options of [null,[],{source:'unknown'},{source:0},{source:poison},Object.create({source:'menu'}),getter,{source:'content',url:'/api/capture'}]){
  assert.equal(trail.visit('chat',options),false);assert.deepEqual(trail.getSnapshot(),initial);
 }
 assert.equal(reads,0);assert.equal(trail.visit('chat',Object.assign(Object.create(null),{source:'content'})),true);
});

test('context trail retains only its latest 32 page IDs and never exposes mutable history',()=>{
 const trail=N.createTrail(),original=trail.getSnapshot();
 for(let i=0;i<70;i++)assert.equal(trail.visit(i%2?'home':'sessions'),true);
 assert.equal(trail.getSnapshot().depth,32);assert.equal(Object.isFrozen(trail),true);
 for(let i=32;i>0;i--){const state=trail.getSnapshot();assert.equal(Object.isFrozen(state),true);assert.deepEqual(Object.keys(state),['current','back','depth']);assert.throws(()=>{state.back='settings';},TypeError);assert.equal(trail.visit(state.back,{source:'back'}),true);assert.equal(trail.getSnapshot().depth,i-1);}
 assert.deepEqual(original,{current:'home',back:null,depth:0});assert.equal(trail.getSnapshot().back,null);assert.equal(trail.visit('home',{source:'back'}),false);
});
