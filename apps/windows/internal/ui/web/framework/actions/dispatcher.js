(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../schema/contracts.js'));else root.NearMitraUIActions=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  // UI routing and duplicate-intent containment. The existing backend still
  // authorizes every operation. No URL/method/function can come from a schema.
  class Dispatcher {
    #catalog=new Map();#pending=new Set();
    constructor(catalog,{capture,isCurrent,permitted,maxPending=16}){
      if(typeof capture!=='function'||typeof isCurrent!=='function'||typeof permitted!=='function'||!Number.isInteger(maxPending)||maxPending<1||maxPending>16)throw TypeError('Existing controller ports required');
      for(const entry of catalog){if(!/^ui\.[a-z][a-z0-9.]*$/.test(entry.id)||this.#catalog.has(entry.id)||typeof entry.validate!=='function'||typeof entry.run!=='function')throw TypeError('Trusted action definition required');this.#catalog.set(entry.id,Object.freeze({...entry}));}
      this.capture=capture;this.isCurrent=isCurrent;this.permitted=permitted;this.maxPending=maxPending;
    }
    known(id){return this.#catalog.has(id);}
    get pending(){return this.#pending.size;}
    async dispatch(id,input,{signal}={}){
      const entry=this.#catalog.get(id);
      if(!entry)return {status:'denied',message:'Unsupported action.'};
      if(signal?.aborted)return {status:'aborted',message:'Action cancelled.'};
      if(this.#pending.has(id)||this.#pending.size>=this.maxPending)return {status:'busy',message:'An action is still pending.'};
      let context,value;
      try{value=S.data(input);if(entry.validate(value)!==true)return {status:'denied',message:'Invalid action input.'};context=S.data(this.capture());if(!this.isCurrent(context)||!this.permitted(id,context))return {status:'denied',message:'Action is unavailable or permission is required.'};}
      catch(_){return {status:'denied',message:'Action could not be validated.'};}
      this.#pending.add(id);
      try{
        if(signal?.aborted)return {status:'aborted',message:'Action cancelled.'};
        // Keep pending until the real controller promise returns, even if the
        // caller aborts and a native/provider operation ignores cancellation.
        await entry.run(value,context,{signal});
        if(signal?.aborted)return {status:'aborted',message:'Action cancelled.'};
        if(!this.isCurrent(context)||!this.permitted(id,context))return {status:'stale',message:'The selected target or permission changed.'};
        return {status:'ok',message:'Action completed.'};
      }catch(_){return {status:signal?.aborted?'aborted':'failed',message:signal?.aborted?'Action cancelled.':'Action did not complete.'};}
      finally{this.#pending.delete(id);}
    }
  }
  return {Dispatcher};
});
