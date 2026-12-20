'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),Renderer=require('./page.js'),{WidgetRegistry}=require('../registry/widgets.js'),T=require('../../components/test-dom.cjs');
function setup(){const document=T.document(),create=document.createElement.bind(document);document.createElement=tag=>{const node=create(tag);Object.defineProperty(node,'childNodes',{get:()=>node.children});return node;};document.createDocumentFragment=()=>document.createElement('fixture-fragment');const parent=document.createElement('main');document.body.append(parent);return {document,parent};}
const schema={schemaVersion:1,id:'test',title:'Test',widgets:[{id:'metric',type:'nearmitra.test',version:1,title:'Metric',binding:{resourceType:'ui.saved',field:'value'}}]};
function registry(updates=[],disposals=[]){return new WidgetRegistry().register({type:'nearmitra.test',version:1,allowedActions:[],validateConfig:config=>Object.keys(config).length===0,render(document){const node=document.createElement('section');return {node,update(data){updates.push(data);node.textContent=data?.value??'Unavailable';},dispose(){disposals.push(true);}};}}).seal();}
test('invalid schema/config/layout preserve the prior mounted page and retire candidate ownership',()=>{
 const {document,parent}=setup(),updates=[],disposals=[],r=registry(updates,disposals);const view=Renderer.mount(document,parent,schema,{registry:r,snapshots:new Map([['ui.saved',{value:'Saved'}]])});const old=view.surface;
 assert.throws(()=>Renderer.mount(document,parent,{...schema,schemaVersion:2},{registry:r}));assert.equal(parent.children[0],old);
 assert.throws(()=>Renderer.mount(document,parent,{...schema,widgets:[{...schema.widgets[0],config:{url:'/api/capture'}}]},{registry:r}));assert.equal(parent.children[0],old);
 assert.throws(()=>Renderer.mount(document,parent,schema,{registry:r,layout(){throw Error('layout');}}));assert.equal(parent.children[0],old);assert.equal(disposals.length,1);view.dispose();
});
test('all bound snapshots validate before any update and getters or custom Map methods never execute',()=>{
 const {document,parent}=setup(),updates=[],r=registry(updates),input={...schema,widgets:[...schema.widgets,{...schema.widgets[0],id:'second',binding:{resourceType:'ui.other',field:'value'}}]};const view=Renderer.mount(document,parent,input,{registry:r});const before=updates.length;let calls=0;const poison={};Object.defineProperty(poison,'value',{enumerable:true,get(){calls++;return 'bad';}});
 assert.throws(()=>view.update(new Map([['ui.saved',{value:'Next'}],['ui.other',poison]])));assert.equal(calls,0);assert.equal(updates.length,before);
 const map=new Map([['ui.saved',{value:'Safe'}]]);map.get=()=>{calls++;throw Error('getter');};view.update(map);assert.equal(calls,0);assert.ok(Object.isFrozen(updates[updates.length-2]));view.dispose();
});
test('unknown widget/action stays inert, text remains text and old disposal preserves new page',()=>{
 const {document,parent}=setup(),r=registry();const unknown=Renderer.mount(document,parent,{...schema,widgets:[{...schema.widgets[0],type:'unknown.widget',title:'<script>poison</script>'}]},{registry:r});assert.match(parent.textContent,/not installed/);assert.equal(parent.querySelectorAll('script').length,0);
 const current=Renderer.mount(document,parent,{...schema,widgets:[{...schema.widgets[0],actions:['ui.capture']}]},{registry:r});assert.match(parent.textContent,/Action unavailable/);unknown.dispose();assert.equal(parent.children[0],current.surface);current.dispose();assert.equal(parent.children.length,0);
});
