'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {pointsOf,project,create}=require('./chart.js'),{document}=require('./test-dom.cjs');

test('chart accepts only bounded copied finite scalar points without evaluating accessors',()=>{
  assert.equal(pointsOf(Array.from({length:120},(_,index)=>index)).length,120);assert.throws(()=>pointsOf(Array(121).fill(0)),RangeError);
  for(const value of [NaN,Infinity,-Infinity,'1',{},()=>1])assert.throws(()=>pointsOf([value]),TypeError);
  let reads=0;const poison=[0];Object.defineProperty(poison,'0',{get(){reads++;return 1;}});assert.throws(()=>pointsOf(poison),TypeError);assert.equal(reads,0);
  const source=[0,null,4],copied=pointsOf(source);source[0]=99;assert.deepEqual(copied,[0,null,4]);assert.ok(Object.isFrozen(copied));
});

test('chart geometry preserves unknown gaps, known zero and finite positions at extreme numeric ranges',()=>{
  assert.equal(project([]).state,'empty');assert.equal(project([null,undefined]).state,'unknown');assert.equal(project([0,0]).state,'active');
  const gaps=project([0,null,2,3,null,0]);assert.deepEqual(gaps.segments.map(segment=>segment.length),[1,2,1]);assert.equal(gaps.knownCount,4);
  for(const values of [[0,0],[-Number.MAX_VALUE,Number.MAX_VALUE],[Number.MIN_VALUE,Number.MIN_VALUE*2],[-4,-2,0]]){
    for(const segment of project(values).segments)for(const point of segment){assert.ok(Number.isFinite(point.x)&&Number.isFinite(point.y));assert.ok(point.x>=18&&point.x<=622&&point.y>=18&&point.y<=162);}
  }
});

test('chart paints fixed SVG geometry only, distinguishes empty/unknown and preserves valid data after rejection',()=>{
  const d=document(),chart=create(d,{label:'<img onerror=alert(1)>',points:[0,3,null,4]});d.body.append(chart.element);
  const svg=chart.element.querySelector('svg');assert.equal(svg.hasAttribute('hidden'),false);assert.equal(chart.getState(),'active');assert.equal(chart.element.querySelector('img'),null);
  assert.equal(svg.querySelectorAll('foreignObject,image,script,a').length,0);assert.equal(svg.querySelectorAll('circle').length,3);
  for(const node of svg.querySelectorAll('polyline'))assert.match(node.getAttribute('points'),/^[0-9., ]+$/);
  assert.throws(()=>chart.setPoints([Infinity]),TypeError);assert.equal(chart.getState(),'active');
  chart.setPoints([null]);assert.equal(chart.getState(),'unknown');assert.equal(svg.hasAttribute('hidden'),true);chart.setPoints([]);assert.equal(chart.getState(),'empty');assert.match(chart.element.textContent,/No samples/);
  chart.dispose();assert.equal(chart.setPoints([1]),false);assert.equal(chart.element.isConnected,false);
});
