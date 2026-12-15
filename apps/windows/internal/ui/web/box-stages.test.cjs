const { test } = require('node:test');
const assert = require('node:assert/strict');
const { SceneGuard, Detector, Tracker, LineCrossingCounter, Counter } = require('./box-counter.js');

test('crossing consumes observed track identity independently of pixels or provider', () => {
  const crossing = new LineCrossingCounter();
  const sample = (id,x,time) => crossing.update({id,x,y:0.5,seen:time});
  sample(1,0.2,0); sample(1,0.3,0.1);
  for(let i=0;i<25;i++)assert.equal(sample(1,0.5,0.2+i*0.1),null);
  sample(1,0.56,2.8);const event=sample(1,0.6,2.9);
  assert.equal(event.count,1);assert.equal(event.track_id,1);
  for(let i=0;i<20;i++)assert.equal(sample(1,0.55,3+i*0.1),null);
  sample(2,0.7,5);sample(2,0.8,5.1);
  assert.equal(crossing.count,1,'new identity already beyond line is not a crossing');
});

test('raw proposals cannot bridge a short gap into a different object', () => {
  const counter = new Counter();
  counter.update([{x:0.3,y:0.5}],0);counter.update([{x:0.4,y:0.5}],0.1);
  const id=counter.track.id;
  counter.update([],0.2);
  assert.equal(counter.diagnostics.association_code,2);
  assert.equal(counter.track,null);
  counter.update([{x:0.56,y:0.5}],0.3);counter.update([{x:0.6,y:0.5}],0.4);
  assert.notEqual(counter.track.id,id);
  assert.equal(counter.count,0,'geometry alone cannot prove the same box across a gap');
});

test('an ambiguous merge retires identity rather than counting a prediction', () => {
  const tracker=new Tracker();tracker.update([{x:0.3,y:0.5}],0);
  const first=tracker.track.id;
  const uncertain=tracker.update([{x:0.45,y:0.5},{x:0.5,y:0.5}],0.1);
  assert.equal(uncertain.track,null);assert.equal(tracker.code,3);
  const next=tracker.update([{x:0.6,y:0.5}],0.2);
  assert.notEqual(next.track.id,first);
});

test('scene guard is reusable without running candidate extraction or crossing', () => {
  const blank={width:32,height:32,data:new Uint8ClampedArray(32*32*4).fill(25)};
  const changed={width:32,height:32,data:new Uint8ClampedArray(32*32*4).fill(220)};
  const guard=new SceneGuard();guard.calibrate(blank);
  assert.equal(guard.observe(blank,0).mask.reduce((a,b)=>a+b,0),0);
  assert.throws(()=>guard.observe(changed,0.1),/exceeds 35%/);
  assert.equal(guard.diagnostics.stop_code,1);
  const proposals=new Detector(new SceneGuard());proposals.calibrate(blank);
  assert.deepEqual(proposals.detect(blank,0),[]);
});
