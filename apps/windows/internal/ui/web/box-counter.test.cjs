const { test } = require('node:test');
const assert = require('node:assert/strict');
const { performance } = require('node:perf_hooks');
const { Detector, Counter, dimensions, cropRect } = require('./box-counter.js');

function frame(x = null, y = 45) {
  const width = 160, height = 90, data = new Uint8ClampedArray(width * height * 4);
  for (let i = 0; i < data.length; i += 4) { data[i] = data[i + 1] = data[i + 2] = 25; data[i + 3] = 255; }
  if (x !== null) for (let yy = y - 9; yy < y + 9; yy++) for (let xx = x - 6; xx < x + 6; xx++) {
    const i = (yy * width + xx) * 4; data[i] = data[i + 1] = data[i + 2] = 220;
  }
  return { width, height, data };
}
function fixture() {
  const detector = new Detector(); detector.calibrate(frame());
  const counter = new Counter(); let time = 0;
  return { counter, detector, sample(x) { time += 0.1; return counter.update(detector.detect(frame(x)), time); }, clear() { for (let i = 0; i < 7; i++) this.sample(null); } };
}
test('pixel fixture: three forward boxes, reverse, lingering, pause, repeats and initially beyond line', t => {
  const f = fixture(), events = [];
  const run = xs => xs.forEach(x => { const event = f.sample(x); if (event) events.push(event); });
  run([120, 128, 136, 144]); f.clear(); // Already beyond when starting: zero.
  run([16, 24, 32, 40, 48, 56, 64, 72, 80, 88, 96, 104, 112, 120, 128, 136, 144]); f.clear();
  run([144, 136, 128, 120, 112, 104, 96, 88, 80, 72, 64, 56, 48, 40, 32, 24, 16]); f.clear();
  run([16, 24, 32, 40, 48, 56, 56, 56, 56, 56, 64, 72, 80, 88, 96, 104, 112]); f.clear();
  run([16, 24, 32, 40, 48, 56, 64, 72, 78, 80, 82, 80, 78, 82, 80, 88, 96, 104, 96, 88, 96, 104]);
  assert.deepEqual(events.map(e => e.count), [1, 2, 3]);
  assert.equal(f.counter.count, 3);
  const old = f.counter.lastTime;
  for (let i = 0; i < 20; i++) assert.equal(f.counter.update(f.detector.detect(frame(104)), old), null);
  assert.equal(f.counter.count, 3);
  f.counter.stop(); assert.equal(f.counter.count, 3); assert.equal(f.counter.track, null);
  t.diagnostic('Expected 3 forward crossings; observed 3. Reverse/lingering/repeated frames add 0.');
});
test('direction, vertical axis, missing samples, ambiguous objects and frame gap', () => {
  for (const [axis, direction] of [['x', -1], ['y', 1], ['y', -1]]) {
    const c = new Counter({ axis, direction });
    const positions = direction > 0 ? [0.2, 0.25, 0.4, 0.55, 0.6] : [0.8, 0.75, 0.6, 0.45, 0.4];
    positions.forEach((p, i) => c.update([{x:0.5, y:0.5, [axis]:p}], i * 0.1));
    assert.equal(c.count, 1);
  }
  const c = new Counter();
  c.update([{x:0.3,y:0.5}],0); c.update([{x:0.35,y:0.5}],0.1);
  c.update([],0.7); c.update([{x:0.6,y:0.5}],0.8); c.update([{x:0.65,y:0.5}],0.9);
  assert.equal(c.count,0);
  c.update([{x:0.3,y:0.5},{x:0.7,y:0.5}],1);
  assert.equal(c.track,null);
});
test('normalized line is invariant under landscape, portrait and preview resizing', () => {
  assert.deepEqual(dimensions(1920,1080), {width:192,height:108});
  assert.deepEqual(dimensions(1080,1920), {width:108,height:192});
  assert.deepEqual(dimensions(960,540), dimensions(1920,1080));
  const d = new Detector(); d.calibrate(frame());
  assert.throws(() => d.detect({width:90,height:160,data:new Uint8Array(57600)}), /Calibrate/);
});
test('large scene change fails explicitly instead of fabricating a crossing', () => {
  const d = new Detector(); d.calibrate(frame());
  const changed = frame();
  for (let i = 0; i < changed.data.length; i += 4) changed.data[i] = changed.data[i+1] = changed.data[i+2] = 220;
  assert.throws(() => d.detect(changed, 12), /exceeds 35%/);
  assert.equal(d.diagnostics.foreground_fraction, 1);
  assert.equal(d.diagnostics.above_limit_ms, 0);
  assert.equal(d.diagnostics.above_limit_samples, 1);
  assert.equal(d.diagnostics.stop_code, 1);
  assert.deepEqual(d.diagnostics.region, [0, 0, 160, 90]);
  assert.deepEqual(d.diagnostics.grid_fractions, Array(9).fill(1));
});
test('same configured crop excludes outside changes but preserves lighting/movement guards inside', () => {
  const region={x:0.1,y:0.2,width:0.8,height:0.6},original=frame(),outside=frame();
  const crop=image=>{
    const r=cropRect(image.width,image.height,region),data=new Uint8ClampedArray(r.width*r.height*4);
    for(let y=0;y<r.height;y++)data.set(image.data.subarray(((r.y+y)*image.width+r.x)*4,((r.y+y)*image.width+r.x+r.width)*4),y*r.width*4);
    return {width:r.width,height:r.height,data};
  };
  for(let y=0;y<90;y++)for(let x=0;x<160;x++)if(y<18||y>=72){const p=(y*160+x)*4;outside.data[p]=outside.data[p+1]=outside.data[p+2]=220;}
  const full=new Detector();full.calibrate(original);assert.throws(()=>full.detect(outside),/exceeds 35%/);
  assert.equal(full.diagnostics.foreground_fraction,0.4);
  const lane=new Detector();lane.calibrate(crop(original));assert.deepEqual(lane.detect(crop(outside)),[]);
  assert.equal(lane.diagnostics.foreground_fraction,0);assert.equal(lane.diagnostics.stop_code,0);
  const lit=crop(original);lit.data.fill(220);assert.throws(()=>lane.detect(lit,2),/exceeds 35%/);
  const textured=frame(),moved=frame();
  for(let y=0;y<90;y++)for(let x=0;x<160;x++){
    const p=(y*160+x)*4,v=((Math.floor(x/5)+Math.floor(y/5))%2)?220:25;
    for(let c=0;c<3;c++){textured.data[p+c]=v;moved.data[p+c]=245-v;}
  }
  lane.calibrate(crop(textured));assert.throws(()=>lane.detect(crop(moved),3),/exceeds 35%/);
  assert.deepEqual(cropRect(540,960,{x:0.05,y:0.2,width:0.6,height:0.6}),{x:27,y:192,width:324,height:576});
  assert.throws(()=>cropRect(100,100,{x:0.8,y:0,width:0.5,height:1}),/Choose a lane/);
});
test('bounded pixel processing measurement on this machine', t => {
  const d = new Detector(); d.calibrate(frame()); const image = frame(64);
  for (let i = 0; i < 100; i++) d.detect(image);
  const start = performance.now(), count = 1000;
  for (let i = 0; i < count; i++) d.detect(image);
  const ms = performance.now() - start;
  t.diagnostic(`${count} 160x90 synthetic pixel frames in ${ms.toFixed(1)} ms; ${(count*1000/ms).toFixed(1)} processing frames/s (not decoded/live FPS).`);
});
module.exports = { frame };
