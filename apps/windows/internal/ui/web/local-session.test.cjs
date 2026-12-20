const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const {LocalSession,install}=require('./local-session.js');

test('local access errors are typed and bounded while ordinary transport failures retain their type',async()=>{
 const {LocalAccessError}=require('./local-session.js'),f=fixture('');f.seed();f.response=new Response('denied',{status:401});await f.client.fetch('/api/state');await assert.rejects(f.client.fetch('/api/state'),error=>error instanceof LocalAccessError&&error.name==='NearMitraLocalAccessError'&&!error.message.includes('denied'));assert.equal(f.calls.length,1);const failed=fixture('');failed.seed();const transport=new TypeError('transport');failed.options.fetch=async()=>{throw transport;};await assert.rejects(failed.client.fetch('/api/state'),error=>error===transport);
});
const ticket='a'.repeat(64),token='b'.repeat(64),key='nearmitra.local-session.v1',origin='http://127.0.0.1:43880';
const deferred=()=>{let resolve,reject;const promise=new Promise((r,j)=>{resolve=r;reject=j;});return {promise,resolve,reject};};
const flush=async()=>{for(let i=0;i<8;i++)await Promise.resolve();};
function fixture(hash='#nm_bootstrap='+ticket){
 const f={clock:1000,calls:[],messages:[],replacements:[],saved:new Map(),timers:new Map(),timerID:0,mode:'ok',delay:null};
 f.data=()=>({version:1,token,expires_at:new Date(61000).toISOString()});
 const storage={getItem:k=>f.saved.get(k)??null,setItem:(k,v)=>f.saved.set(k,v),removeItem:k=>f.saved.delete(k)};
 f.options={location:{href:origin+'/?view=resources'+hash},history:{state:{keep:true},replaceState:(state,title,url)=>f.replacements.push({state,url})},storage,
  now:()=>f.clock,notice:message=>f.messages.push(message),setTimeout:(fn,ms)=>{const id=++f.timerID;f.timers.set(id,{fn,ms});return id;},clearTimeout:id=>f.timers.delete(id),
  fetch:async(input,options)=>{
   f.calls.push({input,options});const url=input instanceof Request?input.url:String(input);
   if(url.endsWith('/api/local/session')){
    assert.equal(f.replacements.length,1,'ticket scrub must precede exchange');
    if(f.delay)await f.delay.promise;
    if(f.mode==='network')throw Error('private transport failure '+ticket);
    if(f.mode==='status')return new Response('private '+ticket,{status:403});
    if(f.mode==='malformed')return new Response('{',{headers:{'Content-Type':'application/json'}});
    return Response.json(f.data());
   }
   return f.response||new Response('ok');
  }};
 f.client=new LocalSession(f.options);
 f.seed=value=>f.saved.set(key,JSON.stringify(value||{...f.data(),origin}));return f;
}
test('ticket is scrubbed synchronously and early API requests wait for exactly one bootstrap',async()=>{
 const f=fixture();f.delay=deferred();const a=f.client.fetch('/api/state'),b=f.client.fetch('/api/cctv/poll-signals');await flush();
 assert.equal(f.calls.length,1);assert.equal(f.replacements[0].url,'/?view=resources');assert.deepEqual(f.replacements[0].state,{keep:true});
 const bootstrap=f.calls[0];assert.equal(bootstrap.options.method,'POST');assert.deepEqual(JSON.parse(bootstrap.options.body),{ticket});assert.equal(bootstrap.options.redirect,'error');assert.equal(bootstrap.options.credentials,'omit');
 assert.equal(f.timers.values().next().value.ms,2000);f.delay.resolve();await Promise.all([a,b]);
 assert.equal(f.calls.length,3);for(const call of f.calls.slice(1))assert.equal(call.input.headers.get('X-NearMitra-Session'),token);
 assert.equal(JSON.parse(f.saved.get(key)).origin,origin);assert.equal(f.timers.size,0);
});
for(const hash of ['', '#nm_bootstrap=invalid','#nm_bootstrap='+ticket+'&nm_bootstrap='+ticket])test('missing or invalid ticket grants no anonymous authority: '+(hash||'empty'),async()=>{
 const f=fixture(hash);await assert.rejects(f.client.fetch('/api/state'),/Reopen this window/);assert.equal(f.calls.length,0);assert.equal(f.saved.has(key),false);assert.equal(f.messages.length,1);
 assert.equal(f.replacements.length,hash?1:0);assert.ok(f.messages.every(m=>!m.includes(ticket)));
});
test('reload reuses only an unexpired origin-bound v1 stored session',async()=>{
 const f=fixture('');f.seed();await f.client.fetch('/api/state');assert.equal(f.calls.length,1);assert.equal(f.calls[0].input.headers.get('X-NearMitra-Session'),token);
 for(const override of [{origin:'http://localhost:43880'},{expires_at:new Date(1000).toISOString()},{version:2},{token:'bad'}]){
  const g=fixture('');g.seed({...g.data(),origin,...override});await assert.rejects(g.client.fetch('/api/state'));assert.equal(g.calls.length,0);assert.equal(g.saved.has(key),false);
 }
});
test('fresh ticket supersedes a saved session and is not repeated for later reads',async()=>{
 const f=fixture();f.seed({...f.data(),origin,token:'c'.repeat(64)});await f.client.fetch('/api/state');await f.client.fetch('/api/state');
 assert.equal(f.calls.filter(c=>String(c.input).endsWith('/api/local/session')).length,1);assert.equal(f.calls[1].input.headers.get('X-NearMitra-Session'),token);
});
for(const mode of ['network','status','malformed'])test('bootstrap '+mode+' fails closed without leaking response or transport secrets',async()=>{
 const f=fixture();f.mode=mode;await assert.rejects(f.client.fetch('/api/state'),error=>!error.message.includes(ticket)&&/Reopen/.test(error.message));
 assert.equal(f.calls.length,1);assert.equal(f.saved.has(key),false);assert.ok(f.messages.every(m=>!m.includes(ticket)));
});
test('invalid bootstrap metadata is rejected',async()=>{
 for(const data of [{version:2,token,expires_at:new Date(61000).toISOString()},{version:1,token:'bad',expires_at:new Date(61000).toISOString()},{version:1,token,expires_at:'not-a-time'},{version:1,token,expires_at:new Date(500).toISOString()}]){
  const f=fixture();f.data=()=>data;await assert.rejects(f.client.fetch('/api/state'));assert.equal(f.calls.length,1);assert.equal(f.saved.has(key),false);
 }
});
test('two-second bootstrap abort cannot accept a late token or send the queued operation',async()=>{
 const f=fixture();f.delay=deferred();const pending=f.client.fetch('/api/state');await flush();f.timers.values().next().value.fn();assert.equal(f.calls[0].options.signal.aborted,true);
 f.delay.resolve();await assert.rejects(pending);assert.equal(f.calls.length,1);assert.equal(f.saved.has(key),false);
});
test('cancelling one queued request does not cancel bootstrap or another caller',async()=>{
 const f=fixture();f.delay=deferred();const abort=new AbortController(),first=f.client.fetch('/api/cctv/incoming-media',{method:'POST',signal:abort.signal}),second=f.client.fetch('/api/state');
 abort.abort();await assert.rejects(first,{name:'AbortError'});assert.equal(f.calls[0].options.signal.aborted,false);f.delay.resolve();await second;
 assert.equal(f.calls.length,2);assert.equal(f.calls[1].input.url,origin+'/api/state');
});
test('Request options, custom headers, body and cancellation survive authenticated wrapping',async()=>{
 const f=fixture('');f.seed();const abort=new AbortController();const original=new Request(origin+'/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json','X-Existing':'yes'},body:'{"text":"hi"}',signal:abort.signal,cache:'no-store',credentials:'omit',redirect:'follow'});
 await f.client.fetch(original);const sent=f.calls[0].input;assert.equal(sent.method,'POST');assert.equal(sent.headers.get('X-Existing'),'yes');assert.equal(sent.headers.get('Content-Type'),'application/json');assert.equal(sent.headers.get('X-NearMitra-Session'),token);assert.equal(await sent.text(),'{"text":"hi"}');assert.equal(sent.cache,'no-store');assert.equal(sent.credentials,'omit');assert.equal(sent.redirect,'error');
 abort.abort();assert.equal(sent.signal.aborted,true);
});
test('FormData keeps its generated multipart boundary and fields',async()=>{
 const f=fixture('');f.seed();const form=new FormData();form.append('message','metadata');form.append('file',new Blob(['fixture']),'fixture.txt');
 await f.client.fetch('/api/send-file-upload?ip=192.0.2.1',{method:'POST',body:form,headers:{'X-Existing':'yes'}});const request=f.calls[0].input;
 assert.match(request.headers.get('Content-Type'),/^multipart\/form-data; boundary=/);const result=await request.formData();assert.equal(result.get('message'),'metadata');assert.equal(await result.get('file').text(),'fixture');
});
test('streaming responses are returned without reading or buffering them',async()=>{
 const f=fixture('');f.seed();const stream=new ReadableStream({start(c){c.enqueue(new Uint8Array([1,2,3]));}});f.response=new Response(stream,{headers:{'X-Audio-Sample-Rate':'48000'}});
 const response=await f.client.fetch('/api/audio/loopback',{method:'POST',headers:{'X-NearMitra-Audio':'loopback'}});assert.equal(response,f.response);assert.equal(response.bodyUsed,false);assert.equal(response.body.locked,false);await response.body.cancel();
});
test('other origins, non-API assets and similarly named paths receive no session authority',async()=>{
 const f=fixture();for(const url of ['https://example.invalid/api/state',origin+'/native-audio-worklet.js',origin+'/api-not-state'])await f.client.fetch(url);
 assert.equal(f.calls.length,3);assert.equal(f.replacements.length,0);
 for(const call of f.calls)assert.equal(call.options?.headers,undefined);
 await f.client.fetch('https://example.invalid/api/state',{headers:{'X-NearMitra-Session':token,'X-Existing':'yes'}});assert.equal(f.calls[3].options.headers.has('X-NearMitra-Session'),false);assert.equal(f.calls[3].options.headers.get('X-Existing'),'yes');
});
test('HTTP401 clears saved authority and does not retry, bootstrap or replay a resource action',async()=>{
 const f=fixture('');f.seed();f.response=new Response('unauthorized',{status:401});const response=await f.client.fetch('/api/resources/check',{method:'POST'});assert.equal(response.status,401);assert.equal(f.calls.length,1);assert.equal(f.saved.has(key),false);
 await assert.rejects(f.client.fetch('/api/resources/check',{method:'POST'}));assert.equal(f.calls.length,1);assert.equal(f.messages.length,2);
});
test('an expired RAM session cannot send another operation',async()=>{
 const f=fixture('');f.seed();await f.client.fetch('/api/state');f.clock=61000;await assert.rejects(f.client.fetch('/api/chat/send',{method:'POST'}));assert.equal(f.calls.length,1);assert.equal(f.saved.has(key),false);
});
test('fragment scrub failure cannot bootstrap or use a stored credential',async()=>{
 const f=fixture();f.seed();f.options.history.replaceState=()=>{throw Error('blocked');};await assert.rejects(f.client.fetch('/api/state'));assert.equal(f.calls.length,0);assert.equal(f.saved.has(key),false);
});
test('automatic install uses an existing-style text-only notice and starts before application scripts',async()=>{
 const f=fixture(''),elements=new Map(),listeners=[];const browser={location:f.options.location,history:f.options.history,sessionStorage:f.options.storage,fetch:f.options.fetch,
  document:{body:null,getElementById:id=>elements.get(id),createElement:()=>({style:{},setAttribute(){}}),addEventListener:(event,fn)=>listeners.push(fn)}};
 install(browser);await flush();assert.equal(f.calls.length,0);assert.equal(listeners.length,1);browser.document.body={appendChild:e=>elements.set(e.id,e)};listeners[0]();const notice=elements.get('nearmitraLocalSessionNotice');assert.match(notice.textContent,/NearMitra app or system tray/);assert.equal(notice.innerHTML,undefined);
 const html=fs.readFileSync(path.join(__dirname,'index.html'),'utf8');assert.ok(html.indexOf('src="local-session.js"')<html.indexOf('src="incoming-media.js"'));assert.ok(html.indexOf('src="local-session.js"')<html.indexOf('fonts.googleapis.com'));
});
