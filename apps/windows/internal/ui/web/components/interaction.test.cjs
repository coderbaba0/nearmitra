'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {document,event}=require('./test-dom.cjs'),{Scope}=require('../framework/lifecycle/scope.js');
const Forms=require('./forms.js'),Tabs=require('./tabs.js'),Dialog=require('./dialog.js'),Feedback=require('./feedback.js');

test('fields associate labels, errors and disabled reasons without mounting or synthetic-event effects',()=>{
  const d=document(),scope=new Scope();let calls=0;
  const field=Forms.field(d,{label:'Name',help:'Explain the value',maxLength:8,onInput:()=>calls++},scope);d.body.append(field.element);
  assert.equal(calls,0);assert.equal(field.element.querySelector('label').htmlFor,field.input.id);
  field.setError('A required value is missing.');assert.equal(field.input.getAttribute('aria-invalid'),'true');assert.match(field.input.getAttribute('aria-describedby'),/-help .*?-error/);
  field.input.value='<img src=x>';field.input.dispatchEvent(event('input'));assert.equal(field.getValue(),'<img src');assert.equal(calls,1);assert.equal(field.element.querySelector('img'),null);
  field.setPending(true);field.input.dispatchEvent(event('input'));assert.equal(calls,1);assert.equal(field.input.disabled,true);assert.equal(field.element.getAttribute('aria-busy'),'true');
  field.setPending(false);field.setDisabled(true,'No approved target.');assert.match(field.element.textContent,/No approved target/);field.input.dispatchEvent(event('input'));assert.equal(calls,1);
  field.setDisabled(false);field.setValue('Changed');assert.equal(calls,1);field.setError('');assert.equal(field.input.getAttribute('aria-invalid'),'false');
  scope.dispose();field.input.dispatchEvent(event('input'));assert.equal(calls,1);assert.equal(field.element.isConnected,false);
});

test('select and toggle require explicit valid interaction; updates and disabled events grant nothing',()=>{
  const d=document();let selected=[],switched=[];
  assert.throws(()=>Forms.select(d,{choices:[{value:'a',label:'A'},{value:'a',label:'Again'}]}),TypeError);
  const select=Forms.select(d,{label:'Source',choices:[{value:'a',label:'A'},{value:'b',label:'B',disabled:true}],value:'not-present',onChange:value=>selected.push(value)});
  assert.equal(select.getValue(),'');select.setValue('a');assert.deepEqual(selected,[]);
  select.input.dispatchEvent(event('change'));assert.deepEqual(selected,['a']);select.input.value='b';select.input.dispatchEvent(event('change'));assert.deepEqual(selected,['a']);assert.equal(select.getValue(),'');
  const toggle=Forms.toggle(d,{label:'Example',onChange:value=>switched.push(value)});toggle.setChecked(true);assert.deepEqual(switched,[]);assert.equal(toggle.input.getAttribute('aria-checked'),'true');
  toggle.setPending(true);toggle.input.dispatchEvent(event('click'));assert.deepEqual(switched,[]);toggle.setPending(false);toggle.input.dispatchEvent(event('click'));assert.deepEqual(switched,[false]);toggle.dispose();toggle.input.dispatchEvent(event('click'));assert.deepEqual(switched,[false]);select.dispose();
});

test('manual tabs separate keyboard focus from selection and skip disabled entries',()=>{
  const d=document(),changes=[];
  const tabs=Tabs.create(d,{tabs:[{id:'a',label:'A'},{id:'b',label:'B',disabled:true},{id:'c',label:'C'}],onSelect:id=>changes.push(id)});d.body.append(tabs.element);
  const buttons=tabs.element.querySelectorAll('button');buttons[0].focus();buttons[0].dispatchEvent(event('keydown',{key:'ArrowRight'}));
  assert.equal(d.activeElement,buttons[2]);assert.equal(tabs.getSelected(),'a');assert.deepEqual(changes,[]);assert.equal(buttons[2].tabIndex,0);
  buttons[2].dispatchEvent(event('keydown',{key:'Enter'}));assert.equal(tabs.getSelected(),'c');assert.deepEqual(changes,['c']);
  buttons[2].dispatchEvent(event('keydown',{key:'Home'}));assert.equal(d.activeElement,buttons[0]);assert.equal(tabs.getSelected(),'c');
  assert.equal(tabs.select('b'),false);tabs.select('a');assert.deepEqual(changes,['c']);tabs.dispose();buttons[2].dispatchEvent(event('click'));assert.equal(tabs.getSelected(),'a');
});

test('native modal opens cancel-first, traps edge focus, restores invoker and never confirms pending work',()=>{
  const d=document(),scope=new Scope(),opener=d.createElement('button');d.body.append(opener);opener.focus();let confirmed=0,cancelled=0;
  const dialog=Dialog.create(d,{title:'Review',onConfirm:()=>confirmed++,onCancel:()=>cancelled++},scope);d.body.append(dialog.element);
  assert.equal(dialog.open(),true);assert.equal(d.activeElement,dialog.cancel);assert.equal(confirmed,0);assert.equal(cancelled,0);
  dialog.confirm.focus();const tab=event('keydown',{key:'Tab'});dialog.element.dispatchEvent(tab);assert.equal(tab.defaultPrevented,true);assert.equal(d.activeElement,dialog.cancel);
  dialog.setPending(true);dialog.confirm.dispatchEvent(event('click'));assert.equal(confirmed,0);assert.equal(dialog.element.open,true);
  dialog.element.dispatchEvent(event('keydown',{key:'Escape'}));assert.equal(cancelled,1);assert.equal(confirmed,0);assert.equal(dialog.element.open,false);assert.equal(d.activeElement,opener);
  dialog.setPending(false);dialog.open();dialog.confirm.dispatchEvent(event('click'));assert.equal(confirmed,1);assert.equal(dialog.element.open,false);assert.equal(d.activeElement,opener);
  dialog.open();scope.dispose();assert.equal(cancelled,1);assert.equal(dialog.element.isConnected,false);assert.equal(d.activeElement,opener);
});

test('modal refuses detached/unsupported modal mode and bounded toasts retire evicted views',()=>{
  const d=document(),dialog=Dialog.create(d,{title:'Review'});assert.equal(dialog.open(),false);d.body.append(dialog.element);dialog.element.showModal=undefined;assert.equal(dialog.open(),false);dialog.dispose();
  const toasts=Feedback.toasts(d,{limit:2});d.body.append(toasts.element);const first=toasts.push({title:'First'});toasts.push({title:'Second'});toasts.push({title:'Third'});assert.equal(toasts.getCount(),2);assert.equal(toasts.dismiss(first),false);assert.doesNotMatch(toasts.element.textContent,/First/);toasts.dispose();assert.equal(toasts.getCount(),0);assert.equal(toasts.push({title:'Closed'}),null);
  const missing=Feedback.banner(d,{state:'missing',title:'Missing value'});assert.equal(missing.element.dataset.state,'missing');missing.dispose();
});

function deferred(){let resolve,reject;const promise=new Promise((accept,decline)=>{resolve=accept;reject=decline;});return {promise,resolve,reject};}

test('async modal confirmation retains pending ownership and reports rejection without exposing raw errors',async()=>{
  const d=document(),work=deferred();let confirms=0;
  const modal=Dialog.create(d,{title:'Review',onConfirm:()=>{confirms++;return work.promise;}});d.body.append(modal.element);modal.open();modal.confirm.dispatchEvent(event('click'));
  assert.equal(modal.element.open,true);assert.equal(modal.confirm.disabled,true);assert.equal(modal.element.getAttribute('aria-busy'),'true');modal.confirm.dispatchEvent(event('click'));assert.equal(confirms,1);
  work.reject(new Error('SECRET endpoint credential'));await Promise.resolve();
  assert.equal(modal.element.open,true);assert.equal(modal.confirm.disabled,false);assert.equal(modal.element.getAttribute('aria-busy'),'false');assert.match(modal.element.querySelector('.nm-field-error').textContent,/did not complete/);assert.doesNotMatch(modal.element.textContent,/SECRET/);modal.dispose();
});

test('cancelled/reopened dialog fences late async success and disposal makes no decision callback',async()=>{
  const d=document(),work=deferred(),scope=new Scope();let cancelled=0;
  const modal=Dialog.create(d,{title:'Review',onConfirm:()=>work.promise,onCancel:()=>cancelled++},scope);d.body.append(modal.element);modal.open();modal.confirm.dispatchEvent(event('click'));modal.cancel.dispatchEvent(event('click'));assert.equal(cancelled,1);
  modal.open();assert.equal(modal.confirm.disabled,true);work.resolve(true);await Promise.resolve();assert.equal(modal.element.open,true);assert.equal(modal.confirm.disabled,false);
  scope.dispose();assert.equal(cancelled,1);assert.equal(modal.element.isConnected,false);
});

test('async completion after modal disposal is handled without reviving or invoking cancelled decision',async()=>{
  const d=document(),work=deferred();let cancelled=0;
  const modal=Dialog.create(d,{title:'Review',onConfirm:()=>work.promise,onCancel:()=>cancelled++});d.body.append(modal.element);modal.open();modal.confirm.dispatchEvent(event('click'));modal.dispose();work.reject(new Error('Private error'));await Promise.resolve();assert.equal(cancelled,0);assert.equal(modal.element.isConnected,false);assert.equal(modal.element.open,false);
});

test('synthetic specimen gallery mounts without network/media elements and parent disposal removes its view',()=>{
  const d=document(),scope=new Scope(),{mount}=require('./showcase.js');const originalFetch=global.fetch;let calls=0;
  global.fetch=()=>{calls++;throw Error('No network allowed during component mount');};
  try{
    const gallery=mount(d,d.body,scope);assert.equal(calls,0);assert.match(gallery.element.textContent,/synthetic presentation data/);assert.equal(gallery.element.querySelectorAll('audio,video,img,iframe,script').length,0);
    assert.equal(gallery.element.querySelector('dialog').open,false);scope.dispose();assert.equal(d.body.children.length,0);assert.equal(calls,0);
  }finally{global.fetch=originalFetch;scope.dispose();}
});
