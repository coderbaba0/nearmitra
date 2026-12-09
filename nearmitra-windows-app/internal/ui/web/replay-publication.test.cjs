const test=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm'),fs=require('node:fs'),path=require('node:path');
test('publication coalesces to latest, sends only compact local declarations and never retries by polling',async()=>{
 const calls=[],pending=[];
 const ctx=vm.createContext({crypto:{randomUUID:()=> 'publisher'},Date,AbortController,setTimeout,clearTimeout,replayText(){},fetch(url,options){calls.push({url,body:JSON.parse(options.body)});return new Promise(resolve=>pending.push(resolve));}});
 vm.runInContext(fs.readFileSync(path.join(__dirname,'replay-publication.js'),'utf8'),ctx);
 const report={batch_id:'one',status:'INCONCLUSIVE',reason:'unverified camera',input_origin:'imported_file',source:{label:'C:\\PRIVATE'},verification:{camera_declared_verified:false},events:['PRIVATE_EVENT']};
 ctx.report=report;vm.runInContext('publishReplayResult(report)',ctx);
 report.batch_id='two';vm.runInContext('publishReplayResult(report)',ctx);report.batch_id='three';vm.runInContext('publishReplayResult(report)',ctx);
 assert.equal(calls.length,1); pending.shift()({ok:true});await new Promise(r=>setImmediate(r));
 assert.equal(calls.length,2);assert.equal(calls[1].body.result.batch_id,'three');
 assert.equal(calls[0].url,'/api/resources/replay-result');assert.equal(JSON.stringify(calls).includes('PRIVATE'),false);
 assert.equal(calls[1].body.result.independently_verified_by_nearmitra,false);
 pending.shift()({ok:true});await new Promise(r=>setImmediate(r));assert.equal(vm.runInContext('replayPublishRunning',ctx),false);
});
