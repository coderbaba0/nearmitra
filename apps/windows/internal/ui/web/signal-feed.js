// Local delivery ownership is not remote identity or permission to capture.
(function(root){
 'use strict';
 const prefix='X-NearMitra-Signal-';
 const integer=value=>typeof value==='string' && /^(0|[1-9][0-9]*)$/.test(value) && Number.isSafeInteger(Number(value));
 const token=value=>typeof value==='string' && /^[a-f0-9]{64}$/.test(value);
 class SignalFeed {
  constructor(options){this.o=options;this.generation=0;this.ui=this.newID();this.session=null;this.ready=null;this.reading=null;this.failures=0;this.closed=false;this.begins=new Set();}
  newID(){return this.o.id?this.o.id():Array.from(crypto.getRandomValues(new Uint8Array(32)),n=>n.toString(16).padStart(2,'0')).join('');}
  async request(headers,keepalive=false){
   const controller=new AbortController(),timer=(this.o.setTimeout || setTimeout)(()=>controller.abort(),3000);
   try{
    const response=await this.o.fetch('/api/cctv/poll-signals',{headers,signal:controller.signal,cache:'no-store',keepalive});
    // Bound the body read too, not just the arrival of HTTP headers.
    const reader=response.body?.getReader();let bytes=0,text='';
    if(reader){const decoder=new TextDecoder();try{for(;;){const part=await reader.read();if(part.done)break;bytes+=part.value.byteLength;if(bytes>3*1024*1024)throw Error('Signal batch too large');text+=decoder.decode(part.value,{stream:true});}text+=decoder.decode();}finally{await reader.cancel().catch(()=>{});}}
    else text=await response.text();
    if(controller.signal.aborted)throw new DOMException('Signal request timed out','AbortError');
    const data=JSON.parse(text);
    return {ok:response.ok,headers:response.headers,json:async()=>data};
   }
   finally{(this.o.clearTimeout || clearTimeout)(timer);}
  }
  headersFor(s=this.session){return s?.legacy?{}:{[prefix+'Events']:'1',[prefix+'UI']:this.ui,...(s?{[prefix+'Token']:s.token,[prefix+'Epoch']:String(s.epoch)}:{})};}
  metadata(response,attach=false){
   const get=name=>response.headers.get(prefix+name);
   if(get('Events')===null && attach)return {legacy:true,cursor:0};
   if(get('Events')!=='1' || get('UI')!==this.ui || get('Resync')!==null || !response.ok)throw Error('Signal delivery requires resynchronization');
   for(const name of ['Epoch','Oldest','Latest','Cursor'])if(!integer(get(name)))throw Error('Invalid signal cursor');
   const value={epoch:Number(get('Epoch')),oldest:Number(get('Oldest')),latest:Number(get('Latest')),cursor:Number(get('Cursor'))};
   if(value.epoch<1 || value.oldest<1 || value.oldest>value.latest+1 || value.cursor>value.latest || value.cursor<value.oldest-1)throw Error('Signal history unavailable');
   if(attach){if(!token(get('Token')))throw Error('Invalid signal delivery token');value.token=get('Token');}
   else if(value.epoch!==this.session?.epoch)throw Error('Signal delivery epoch changed');
   return value;
  }
  ensure(){
   if(this.closed)return Promise.reject(Error('Signal delivery closed'));
   if(this.session)return Promise.resolve(this.session);
   if(!this.ready){
    const generation=this.generation;
    const ready=(async()=>{
     const response=await this.request(this.headersFor());
     if(generation!==this.generation || this.closed)return null;
     const s=this.metadata(response,true);
     if(!response.ok)throw Error('Signal delivery unavailable');
     // Attach never consumes pending signals, including legacy compatibility.
     const data=await response.json();
     if(!Array.isArray(data.signals) || !s.legacy && data.signals.length)throw Error('Invalid signal attach response');
     if(s.legacy)s.initial=data;
     if(generation!==this.generation || this.closed)return null;
     this.session=s;this.failures=0;return s;
    })();
    this.ready=ready;
    ready.catch(()=>{if(this.ready===ready)this.ready=null;});
   }
   return this.ready;
  }
  async headers(){const generation=this.generation,s=await this.ensure();if(!s || generation!==this.generation || this.closed)throw Error('Signal delivery changed; retry the operation explicitly');return this.headersFor(s);}
  async begin(peer,kind){
   const key=peer+'/'+kind;
   if(this.begins.has(key))throw Error('Previous stream setup is still finishing; retry explicitly');
   this.begins.add(key);
   try {
    const generation=this.generation,headers=await this.headers();
    if(generation!==this.generation || this.closed)throw Error('Signal delivery changed');
    if(!headers[prefix+'Events'])return {};
    const flow=this.newID(),scoped={...headers,[prefix+'Peer']:peer,[prefix+'Type']:kind,[prefix+'Flow']:flow};
    const response=await this.request({...scoped,[prefix+'Action']:'begin'});
    if(generation!==this.generation || this.closed)throw Error('Signal delivery changed');
    this.metadata(response);
    return scoped;
   } finally {this.begins.delete(key);}
  }

  release(headers,peer,kind,session=''){
   if(!headers?.[prefix+'Token'])return;
   // Captured headers are essential: cleanup cannot acquire replacement scope.
   void this.request({...headers,[prefix+'Peer']:peer,[prefix+'Type']:kind,[prefix+'Session']:session,[prefix+'Action']:'release'},true).catch(()=>{});
  }
  poll(){
   if(this.reading || this.closed)return this.reading || Promise.resolve();
   const generation=this.generation;
   const work=this.read(generation);this.reading=work;
   work.finally(()=>{if(this.reading===work)this.reading=null;}).catch(()=>{});return work;
  }
  async read(generation){
   let applying=false;
   try{
    const s=await this.ensure();if(!s || generation!==this.generation || this.closed)return;
    const headers=this.headersFor(s);if(!s.legacy)headers[prefix+'After']=String(s.cursor);
    const initial=s.initial;delete s.initial;
    const response=initial?{ok:true,json:async()=>initial}:await this.request(headers);
    if(generation!==this.generation || this.closed)return;
    const meta=s.legacy?null:this.metadata(response);
    if(!response.ok)throw Error('Signal delivery unavailable');
    const data=await response.json();if(generation!==this.generation || this.closed)return;
    if(!Array.isArray(data.signals) || !s.legacy && data.signals.length>16)throw Error('Invalid signal batch');
    let previous=s.cursor;
    if(meta && meta.cursor<previous)throw Error('Signal cursor moved backwards');
    // Validate the entire batch before applying any side effect.
    if(meta)for(const event of data.signals){if(!Number.isSafeInteger(event.seq) || event.seq<=previous || event.seq>meta.cursor)throw Error('Invalid signal order');previous=event.seq;}
    for(const event of data.signals){
     if(generation!==this.generation || this.closed)return;
     applying=true;await this.o.handle(event);applying=false;
     if(generation!==this.generation || this.closed)return;
     if(meta)s.cursor=event.seq;
    }
    if(meta)s.cursor=meta.cursor;
    this.failures=0;
   }catch(error){
    if(generation!==this.generation || this.closed)return;
    // A lost HTTP reply can safely retry its cursor. Ambiguous application
    // errors or explicit resync stop owned consumers instead of replaying actions.
    if(applying || !['TypeError','AbortError'].includes(error?.name) || ++this.failures>=3)this.lose();
   }
  }
  lose(){
   const prior=this.session,headers=prior?this.headersFor(prior):null;
   ++this.generation;this.session=null;this.ready=null;this.failures=0;if(prior)this.ui=this.newID();
   const cleanup=this.o.onLost?.('Stream signaling was interrupted; reconnect the stream explicitly');
   if(headers && !prior.legacy)void Promise.resolve(cleanup).catch(()=>{}).then(()=>this.request({...headers,[prefix+'Action']:'detach'},true)).catch(()=>{});
  }
  close(){if(this.closed)return;this.closed=true;this.lose();}
 }
 if(typeof module!=='undefined')module.exports={SignalFeed};
 root.NearMitraSignalFeed=SignalFeed;
})(typeof globalThis!=='undefined'?globalThis:this);
