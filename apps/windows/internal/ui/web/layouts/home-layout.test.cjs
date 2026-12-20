'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),L=require('./home-layout.js'),T=require('../components/test-dom.cjs'),{Scope}=require('../framework/lifecycle/scope.js');
function drawing(){const document=T.document(),create=document.createElement.bind(document);document.createElement=tag=>{const node=create(tag);node.style={setProperty(key,value){this[key]=value;}};return node;};const host=document.createElement('div');document.body.append(host);const nodes=new Map(L.WIDGET_IDS.map(id=>{const node=document.createElement('section');node.textContent=id;return [id,node];}));return {document,host,nodes};}
test('default Home template is immutable, versioned and contains exactly the trusted ten widgets',()=>{
 const value=L.defaultLayout();assert.equal(value.schemaVersion,1);assert.equal(value.template,'home-original');assert.deepEqual(new Set(value.items.map(item=>item.id)),new Set(L.WIDGET_IDS));assert.equal(new Set(value.items.map(item=>item.slot)).size,10);assert.ok(Object.isFrozen(value.sizes.mainWeights));assert.deepEqual([...value.sizes.mainWeights],[812,540]);assert.equal(value.sizes.middleHeight-value.sizes.quickHeight-8,160);
});
test('unknown versions, executable/config fields, duplicate IDs and missing or duplicate slots fail closed',()=>{
 const base=JSON.parse(JSON.stringify(L.defaultLayout()));
 for(const value of [{...base,schemaVersion:2},{...base,template:'other'},{...base,deviceId:'private'},{...base,items:base.items.slice(1)},{...base,items:base.items.map((item,index)=>index===1?{...item,id:base.items[0].id}:item)},{...base,items:base.items.map((item,index)=>index===1?{...item,slot:base.items[0].slot}:item)},{...base,items:base.items.map((item,index)=>index===1?{...item,action:'/api/capture'}:item)}])assert.throws(()=>L.validate(value));
 let calls=0;const poison={};Object.defineProperty(poison,'schemaVersion',{enumerable:true,get(){calls++;return 1;}});assert.throws(()=>L.validate(poison));assert.equal(calls,0);assert.throws(()=>L.validate('{"__proto__":{}}'));
});
test('move/reorder/hide/restore/resize change presentation only and original remains reusable',()=>{
 const original=L.defaultLayout(),moved=L.edit(original,{type:'move',id:'devices',targetId:'sessions'});assert.equal(moved.items.find(item=>item.id==='devices').slot,'lower-2');assert.equal(original.items.find(item=>item.id==='devices').slot,'primary');
 const reordered=L.edit(original,{type:'reorder',id:'recent-activity',beforeId:'summary-devices'});assert.equal(reordered.items.find(item=>item.id==='recent-activity').slot,'summary-1');assert.equal(reordered.items.find(item=>item.id==='summary-devices').slot,'summary-2');
 const hidden=L.edit(original,{type:'hide',id:'quick-actions'});assert.equal(hidden.items.find(item=>item.id==='quick-actions').hidden,true);assert.equal(L.edit(hidden,{type:'restore',id:'quick-actions'}).items.find(item=>item.id==='quick-actions').hidden,false);
 const resized=L.edit(original,{type:'resize',region:'middle',height:600,weights:[700,500]});assert.equal(resized.sizes.middleHeight,600);assert.deepEqual([...resized.sizes.mainWeights],[700,500]);assert.equal(L.edit(resized,{type:'template',id:'home-original'}).sizes.middleHeight,392);
 assert.deepEqual(L.edit(original,{type:'reorder',id:'devices',beforeId:'devices'}),original);
});
test('bounded sizing and a closed command vocabulary reject invalid ratios, zero/NaN and runtime actions',()=>{
 for(const command of [{type:'capture',id:'devices'},{type:'move',id:'devices',targetId:'unknown'},{type:'hide',id:'devices',token:'secret'},{type:'resize',region:'middle',height:100,weights:[812,540]},{type:'resize',region:'middle',height:500,weights:[4096,64]},{type:'resize',region:'middle',height:NaN,weights:[812,540]},{type:'resize',region:'secondary',height:300,weights:null},{type:'resize',region:'secondary',height:224,weights:[1]}])assert.throws(()=>L.edit(L.defaultLayout(),command));
});
test('mount and customization move the same registry nodes, without mounting or dispatching them again',()=>{
 const {document,host,nodes}=drawing(),scope=new Scope(),view=L.mount(document,host,nodes,L.defaultLayout(),scope);assert.equal(host.querySelectorAll('.nm-home-layout-slot').length,10);const device=nodes.get('devices');
 view.update(L.edit(L.defaultLayout(),{type:'move',id:'devices',targetId:'sessions'}));assert.equal(device.parentNode.dataset.homeSlot,'lower-2');assert.equal(device,host.querySelectorAll('.nm-home-layout-slot').find(slot=>slot.dataset.homeWidget==='devices').children[0]);
 view.update(L.edit(L.defaultLayout(),{type:'hide',id:'devices'}));assert.equal(device.parentNode.hidden,true);assert.equal(view.element.querySelector('.nm-home-layout-middle').style.gridTemplateColumns,'minmax(0,540fr)');scope.dispose();assert.equal(host.children.length,0);assert.throws(()=>view.update(L.defaultLayout()),L.InvalidLayout);
});
test('invalid layout or node membership cannot replace an existing rendered layout',()=>{
 const {document,host,nodes}=drawing(),view=L.mount(document,host,nodes),element=view.element;assert.throws(()=>view.update({...L.defaultLayout(),schemaVersion:2}));assert.equal(view.element,element);assert.equal(nodes.get('devices').isConnected,true);assert.throws(()=>L.mount(document,host,new Map([...nodes].slice(1))));assert.equal(view.element,element);view.dispose();view.dispose();
});
