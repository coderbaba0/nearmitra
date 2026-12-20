'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),crypto=require('node:crypto');
const registry=require('./registry.js'),catalog=require('./data.js');
test('every Microsoft asset retains exact pinned source bytes and immutable registry provenance',()=>{
  const manifest=require('../../../../../../../third_party/fluentui-system-icons/manifest.json');
  assert.equal(manifest.commit,'acc9fdaa5aa29883ff9acf9b5c944c18d2eb7331');assert.equal(manifest.files.length,87);
  for(const item of manifest.files){
    const hash=crypto.createHash('sha256').update(fs.readFileSync(path.join(__dirname,'fluent',item.file))).digest('hex');
    assert.equal(hash,item.sha256);assert.equal(catalog[item.id+'@'+item.style].sha256,hash);
  }
  assert.equal(Object.keys(catalog).length,115);assert.ok(Object.isFrozen(catalog));assert.ok(Object.isFrozen(registry.names));
});
test('all20 screen icons resolve regular/active variants; unknown names cannot inject paths or code',()=>{
  const pages=require('../../shell/navigation.js').pages;
  for(const page of pages){assert.equal(registry.resolve(page.icon).id,page.id);assert.ok(registry.resolve(page.icon).source.endsWith('-regular.svg'));assert.ok(registry.resolve(page.icon,true).source.endsWith('-filled.svg'));}
  for(const poison of ['<svg onload=alert(1)>','javascript:alert(1)','https://example.invalid/x.svg','__proto__','../custom/foo.svg',null,{}])assert.equal(registry.resolve(poison).id,'help');
  assert.throws(()=>{catalog['bad@regular']={};},TypeError);
});
test('compiled SVG grammar contains passive geometry only, with theme-inherited colors',()=>{
  const tags=new Set(['svg','path','g','rect','circle','line','polyline','polygon','ellipse']);
  const attributes=new Set(['width','height','fill','fill-rule','clip-rule','d','stroke','stroke-width','stroke-linecap','stroke-linejoin','cx','cy','r','rx','ry','x','y','x1','x2','y1','y2','points','opacity']);
  function inspect(node){assert.ok(tags.has(node.tag));for(const [key,value]of Object.entries(node.attributes)){assert.ok(attributes.has(key));assert.ok(!/url\(|https?:|javascript:|data:/i.test(value));if(key==='fill'||key==='stroke')assert.ok(['none','currentColor'].includes(value));}for(const child of node.children)inspect(child);}
  for(const item of Object.values(catalog))inspect(item.tree);
});
test('icon DOM has no external references and separates decorative from informative naming',()=>{
  function node(tag){return {tag,attributes:{},children:[],dataset:{},classList:{add(){}},setAttribute(k,v){this.attributes[k]=v;},append(n){this.children.push(n);}};}
  const document={createElementNS(ns,tag){assert.equal(ns,'http://www.w3.org/2000/svg');return node(tag);}};
  const decorative=registry.create(document,'home');assert.equal(decorative.attributes['aria-hidden'],'true');assert.equal(decorative.attributes.focusable,'false');
  const informative=registry.create(document,'security',{label:'Permission required',size:24});assert.equal(informative.attributes.role,'img');assert.equal(informative.attributes['aria-label'],'Permission required');assert.equal(informative.attributes['aria-hidden'],undefined);
  assert.throws(()=>registry.create(document,'home',{size:1000000}),RangeError);
});
