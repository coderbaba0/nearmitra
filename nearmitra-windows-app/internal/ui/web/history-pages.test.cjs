'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const pages=require('./history-pages.js');
const rev='a'.repeat(64),other='b'.repeat(64);
const row=(id)=>({id,text:'saved',timestamp:'2026-12-08T00:00:00Z'});
const wire=(rows,offset,total,extra={})=>({chat_revision:rev,chat_page:{version:1,status:'page',revision:rev,offset,next_offset:offset+rows.length,total,rows},...extra});
function fixture(replies,options={}){
 const calls=[],states=[];
 return {calls,states,load:()=>pages.load({fetch:async(url,init)=>{
  calls.push({url,init});const reply=replies.shift();
  return typeof reply==='function'?reply(url,init):new Response(JSON.stringify(reply));
 },onState:data=>states.push(data),yieldControl:async()=>{},...options})};
}
test('complete stored-order snapshot supports duplicate/empty IDs and tied timestamps',async()=>{
 const rows=Array.from({length:300},(_,i)=>row(i<2?'':i<4?'duplicate':String(300-i)));
 const f=fixture([wire(rows.slice(0,128),0,300,{typing_peers:['peer']}),wire(rows.slice(128,256),128,300),wire(rows.slice(256),256,300)]);
 const result=await f.load();assert.equal(result.kind,'snapshot');assert.deepEqual(result.messages,rows);
 assert.equal(f.calls.length,3);assert.match(f.calls[0].url,/chat_page=1&chat_revision=$/);assert.match(f.calls[1].url,new RegExp('chat_revision='+rev+'&chat_offset=128$'));
 assert.equal(f.states.length,1);assert.equal(f.states[0].chat_messages,undefined);assert.deepEqual(f.states[0].typing_peers,['peer']);
});
test('matching revision returns unchanged; empty snapshot and one large valid row remain valid',async()=>{
 const unchanged={chat_revision:rev,chat_page:{version:1,status:'unchanged',revision:rev,rows:null}};
 assert.equal((await fixture([unchanged],{previousRevision:rev}).load()).kind,'unchanged');
 assert.equal((await fixture([unchanged]).load()).kind,'fallback');
 assert.deepEqual((await fixture([wire([],0,0)]).load()).messages,[]);
 const giant={...row('one'),text:'x'.repeat(1024*1024)};
 assert.equal((await fixture([wire([giant],0,1)]).load()).messages[0].text.length,giant.text.length);
});
test('old server response is returned once without applying a partial callback',async()=>{
 const data={chat_messages:[row('legacy')],chat_revision:rev},f=fixture([data]);
 assert.deepEqual(await f.load(),{kind:'legacy',data});assert.equal(f.calls.length,1);assert.equal(f.states.length,0);
});
test('revision, offsets, counts and invalid health metadata fail without exposing partial rows',async()=>{
 const full=Array.from({length:128},(_,i)=>row(String(i)));
 const invalid=[
  {chat_revision:other,chat_page:{version:1,status:'restart',revision:other,rows:null}},
  wire([row('bad')],128,129,{chat_revision:other}),
  wire([row('bad')],127,129),wire([row('bad')],128,130),
  wire([],128,129),wire(Array.from({length:129},()=>row('bad')),128,257),
  wire([null],128,129),wire([row('bad')],128,129,{chat_history_error:true}),
  wire([row('bad')],128,129,{chat_history_limit_exceeded:'yes'}),
  wire([row('bad')],128,129,{chat_messages:[]})
 ];
 for(const bad of invalid){
  const f=fixture([wire(full,0,129),bad]);const result=await f.load();
  assert.equal(result.kind,'fallback');assert.equal(result.messages,undefined);assert.equal(f.calls.length,2);
 }
});
test('storage error remains health information and is never a successful empty snapshot',async()=>{
 const data={chat_revision:rev,chat_history_error:'private diagnostic',chat_history_limit_exceeded:true,chat_page:{version:1,status:'unavailable',revision:rev,rows:null}};
 assert.equal((await fixture([data]).load()).kind,'health');
 assert.equal((await fixture([{...data,chat_history_error:undefined}]).load()).kind,'fallback');
});
test('generation cancellation between pages discards partial rows without another fetch',async()=>{
 let current=true;const f=fixture([wire([row('partial')],0,2)],{isCurrent:()=>current,yieldControl:async()=>{current=false;}});
 assert.deepEqual(await f.load(),{kind:'cancelled'});assert.equal(f.calls.length,1);
});
test('page and elapsed-time budgets stop the attempt and release partial assembly',async()=>{
 let next=0;const replies=Array.from({length:pages.MAX_PAGES+1},()=>()=>new Response(JSON.stringify(wire([row(String(next))],next++,1000))));
 const f=fixture(replies);assert.deepEqual(await f.load(),{kind:'fallback',reason:'budget'});assert.equal(f.calls.length,pages.MAX_PAGES);
 let clock=0;const timed=fixture([wire([row('partial')],0,2)],{now:()=>clock,yieldControl:async()=>{clock=3001;}});
 assert.deepEqual(await timed.load(),{kind:'fallback',reason:'budget'});assert.equal(timed.calls.length,1);
});
test('network, JSON and HTTP failures fall back without forwarding raw errors',async()=>{
 for(const reply of [()=>{throw Error('private')},()=>new Response('{'),()=>new Response('private',{status:503})]){
  assert.deepEqual(await fixture([reply]).load(),{kind:'fallback',reason:'request'});
 }
});
