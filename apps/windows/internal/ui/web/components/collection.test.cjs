'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');const {validateRows}=require('./collection.js');
test('selectable rows have bounded stable unique identities and inert display fields',()=>{
  assert.equal(validateRows(Array.from({length:256},(_,i)=>({id:String(i),label:'Fixture '+i}))).length,256);
  assert.throws(()=>validateRows(Array.from({length:257},(_,i)=>({id:String(i),label:'Fixture'}))),TypeError);
  assert.throws(()=>validateRows([{id:'same',label:'One'},{id:'same',label:'Two'}]),TypeError);
  assert.throws(()=>validateRows([{id:'x',label:'a'.repeat(129)}]),TypeError);
  const row=validateRows([{id:'x',label:'<img onerror=alert(1)>',detail:'d'.repeat(1024),icon:'https://example.invalid'}])[0];
  assert.equal(row.label,'<img onerror=alert(1)>');assert.equal(row.detail.length,512);assert.ok(Object.isFrozen(row));
  let calls=0;const poison={id:'safe',label:'Safe'};Object.defineProperty(poison,'detail',{get(){calls++;return 'unsafe';}});assert.throws(()=>validateRows([poison]),TypeError);assert.equal(calls,0);
});
