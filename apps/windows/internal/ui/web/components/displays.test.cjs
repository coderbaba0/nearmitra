'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {formatStructured,gaugeState,gauge,log}=require('./displays.js'),{progressState}=require('./feedback.js'),{document}=require('./test-dom.cjs');

test('known zero is distinct from unknown, nonfinite, out-of-range or invalid scale readings',()=>{
  assert.deepEqual(progressState(0),{known:true,value:0,max:100,percent:0});assert.equal(gaugeState(0).known,true);
  for(const value of [null,undefined,NaN,Infinity,-1,101,'0']){assert.equal(progressState(value).known,false);assert.equal(gaugeState(value).known,false);}
  assert.equal(progressState(1,0).known,false);assert.equal(gaugeState(1,5,1).known,false);
  const d=document(),view=gauge(d,{label:'Reading',value:null});assert.equal(view.element.querySelector('meter').hidden,true);assert.match(view.element.textContent,/Unknown/);view.update(0);assert.equal(view.element.querySelector('meter').hidden,false);assert.match(view.element.textContent,/0/);view.dispose();
});

test('structured text never runs getters, toJSON or custom stringification and bounds cycles/depth/size',()=>{
  let invoked=0;const value={text:'<svg onload=alert(1)>',toJSON(){invoked++;return 'bad';}};Object.defineProperty(value,'secret',{get(){invoked++;return 'bad';}});value.self=value;
  const result=formatStructured(value);assert.equal(invoked,0);assert.match(result.text,/<svg onload=alert\(1\)>/);assert.match(result.text,/Accessor omitted/);assert.match(result.text,/Circular reference/);assert.match(result.text,/Unsupported value/);
  const custom=Object.create({toString(){invoked++;return 'bad';}});assert.match(formatStructured(custom).text,/Unsupported object/);assert.equal(invoked,0);
  const large=formatStructured({value:'x'.repeat(20000)},{maxChars:64});assert.equal(large.truncated,true);assert.ok(large.text.length<=64);
  assert.equal(formatStructured({a:{b:{c:1}}},{maxDepth:1}).truncated,true);assert.equal(formatStructured([1,2,3],{maxEntries:2}).truncated,true);
});

test('log view retains a bounded inert projection and disposal blocks further appends',()=>{
  const d=document(),view=log(d,{maxEntries:2,maxChars:512});d.body.append(view.element);
  view.append({message:'first'});view.append({message:'<img onerror=alert(1)>\nsecond',level:'error'});view.append({message:'last',level:'info'});
  assert.equal(view.getCount(),2);assert.doesNotMatch(view.element.textContent,/first/);assert.match(view.element.textContent,/1 earlier entries omitted/);assert.equal(view.element.querySelector('img'),null);assert.equal(view.element.querySelector('pre').getAttribute('aria-live'),'off');
  for(let i=0;i<10;i++)view.append({message:'x'.repeat(2048)});assert.equal(view.getCount(),1);assert.ok(view.element.querySelector('pre').textContent.length<=512);assert.match(view.element.querySelector('pre').textContent,/…$/);view.dispose();assert.equal(view.append('late'),false);
});
