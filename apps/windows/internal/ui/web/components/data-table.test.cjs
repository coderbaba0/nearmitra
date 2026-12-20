'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {columnsOf,rowsOf,deriveRows,create}=require('./data-table.js');
const {document,event}=require('./test-dom.cjs');
const columns=columnsOf([{key:'name',label:'Name'},{key:'value',label:'Value',type:'number'}]);

test('table input is bounded copied scalar data, with no getters or prototype keys',()=>{
  let reads=0;const poison={id:'bad',name:'Name'};Object.defineProperty(poison,'value',{get(){reads++;return 1;}});
  assert.throws(()=>rowsOf([poison],columns),TypeError);assert.equal(reads,0);
  assert.throws(()=>columnsOf([{key:'constructor',label:'Bad'}]),TypeError);assert.throws(()=>columnsOf(Array.from({length:13},(_,i)=>({key:'c'+i,label:'C'}))),RangeError);
  assert.throws(()=>rowsOf(Array.from({length:501},(_,i)=>({id:String(i)})),columns),RangeError);
  assert.throws(()=>rowsOf([{id:1},{id:'1'}],columns),TypeError);assert.throws(()=>rowsOf([{id:'x',name:{html:'bad'}}],columns),TypeError);
  const source={id:'x',name:'<img onerror=alert(1)>',value:0},rows=rowsOf([source],columns);source.name='Changed';
  assert.equal(rows[0].cells.name,'<img onerror=alert(1)>');assert.equal(rows[0].cells.value,0);assert.ok(Object.isFrozen(rows[0].cells));assert.equal(Object.getPrototypeOf(rows[0].cells),null);
});

test('stable numeric sorting distinguishes zero and leaves missing readings last in both directions',()=>{
  const rows=rowsOf([{id:'missing',name:'X'},{id:'first',name:'X',value:2},{id:'zero',name:'Z',value:0},{id:'second',name:'X',value:2},{id:'nan',name:'N',value:NaN}],columns);
  assert.deepEqual(deriveRows(rows,columns,{sortKey:'value'}).map(row=>row.id),['zero','first','second','missing','nan']);
  assert.deepEqual(deriveRows(rows,columns,{sortKey:'value',direction:'descending'}).map(row=>row.id),['first','second','zero','missing','nan']);
  assert.deepEqual(deriveRows(rows,columns,{filter:'z'}).map(row=>row.id),['zero']);assert.deepEqual(rows.map(row=>row.id),['missing','first','zero','second','nan']);
});

test('table replacement is atomic, paging clamps, and only an explicit enabled selection notifies',()=>{
  const d=document(),selected=[],table=create(d,{label:'Sample',columns,rows:Array.from({length:12},(_,i)=>({id:String(i),name:'Row '+i,value:i})),pageSize:5,selectable:true,onSelect:id=>selected.push(id)});d.body.append(table.element);
  assert.equal(table.getState().rowCount,12);assert.deepEqual(selected,[]);table.setPage(999);assert.equal(table.getState().page,3);
  table.setFilter('Row 11');assert.equal(table.getState().page,1);assert.match(table.element.textContent,/1–1 of 1/);
  const select=table.element.querySelector('tbody').querySelector('button');select.focus();select.dispatchEvent(event('click'));assert.deepEqual(selected,['11']);assert.notEqual(d.activeElement,select);assert.equal(d.activeElement,table.element.querySelector('tbody').querySelector('button'));assert.equal(d.activeElement.isConnected,true);
  assert.throws(()=>table.setRows([{id:'bad',name:[]}]),TypeError);assert.equal(table.getState().rowCount,12);assert.equal(table.getState().selectedId,'11');
  table.setPending(true);table.element.querySelector('tbody').querySelector('button').dispatchEvent(event('click'));assert.deepEqual(selected,['11']);
  table.setRows([{id:'new',name:'Replacement',value:0}]);assert.equal(table.getState().selectedId,null);table.dispose();assert.equal(table.element.isConnected,false);assert.equal(table.setRows([]),false);
});
