(function(root){
 'use strict';
 const MAX_ROWS=128,MAX_PAGES=256,MAX_MILLISECONDS=3000;
 const revision=value=>typeof value==='string'&&/^[a-f0-9]{64}$/.test(value);
 const object=value=>value!==null&&typeof value==='object'&&!Array.isArray(value);
 const integer=value=>Number.isSafeInteger(value)&&value>=0;
 const failed=data=>typeof data.chat_history_error==='string'&&data.chat_history_error.length>0;
 // Assemble one complete saved snapshot. Partial rows never reach the cache,
 // renderer or storage. This bounds rows/attempts, not a giant legacy row's bytes.
 async function load(options){
  const now=options.now||(()=>performance.now()),isCurrent=options.isCurrent||(()=>true);
  const yieldControl=options.yieldControl||(()=>new Promise(resolve=>setTimeout(resolve,0)));
  const started=now(),previous=revision(options.previousRevision)?options.previousRevision:'';
  let offset=0,expected='',total=-1,messages=[];
  const fallback=reason=>{messages.length=0;return {kind:'fallback',reason};};
  try{
   for(let attempt=0;attempt<MAX_PAGES;attempt++){
    if(!isCurrent())return {kind:'cancelled'};
    const remaining=MAX_MILLISECONDS-(now()-started);
    if(remaining<=0)return fallback('budget');
    const cursor=offset?expected:previous;
    const url='/api/state?chat_page=1&chat_revision='+encodeURIComponent(cursor)+(offset?'&chat_offset='+offset:'');
    const signal=typeof AbortSignal!=='undefined'&&typeof AbortSignal.timeout==='function'?AbortSignal.timeout(Math.max(1,Math.ceil(remaining))):undefined;
    const response=await options.fetch(url,{signal});
    if(!response.ok)return fallback('request');
    const data=await response.json();
    if(!object(data))return fallback('metadata');
    if(attempt===0&&!Object.hasOwn(data,'chat_page'))return {kind:'legacy',data};
    // Other desktop state stays live while a changed history is being read.
    if(attempt===0&&options.onState)options.onState({...data,chat_messages:undefined,chat_history_unchanged:undefined});
    if(!isCurrent())return {kind:'cancelled'};
    if(now()-started>MAX_MILLISECONDS)return fallback('budget');
    const page=data.chat_page;
    if(!object(page)||page.version!==1||!revision(page.revision)||data.chat_revision!==page.revision||Object.hasOwn(data,'chat_messages'))return fallback('metadata');
    if(data.chat_history_error!==undefined&&typeof data.chat_history_error!=='string')return fallback('metadata');
    if(data.chat_history_limit_exceeded!==undefined&&typeof data.chat_history_limit_exceeded!=='boolean')return fallback('metadata');
    if(failed(data))return {kind:'health',data};
    if(page.status==='unavailable'||data.chat_history_limit_exceeded===true)return fallback('metadata');
    if(page.status==='restart')return fallback('changed');
    if(page.status==='unchanged'){
     if(offset!==0||!previous||previous!==page.revision||page.rows!==null)return fallback('metadata');
     return {kind:'unchanged',revision:page.revision};
    }
    if(page.status!=='page'||!integer(page.offset)||page.offset!==offset||!integer(page.total)||!integer(page.next_offset)||!Array.isArray(page.rows)||page.rows.length>MAX_ROWS||!page.rows.every(object))return fallback('metadata');
    if(page.next_offset!==offset+page.rows.length||page.next_offset>page.total||page.next_offset===offset&&page.next_offset!==page.total)return fallback('metadata');
    if(attempt===0){expected=page.revision;total=page.total;}
    if(page.revision!==expected||page.total!==total)return fallback('changed');
    for(const row of page.rows)messages.push(row);
    if(page.next_offset===total)return {kind:'snapshot',revision:expected,messages};
    offset=page.next_offset;
    await yieldControl();
   }
   return fallback('budget');
  }catch(_){return isCurrent()?fallback('request'):{kind:'cancelled'};}
 }
 const api=Object.freeze({load,MAX_ROWS,MAX_PAGES,MAX_MILLISECONDS});
 if(typeof module!=='undefined')module.exports=api;
 root.NearMitraHistoryPages=api;
})(globalThis);
