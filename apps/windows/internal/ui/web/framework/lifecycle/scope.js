(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUIScope=api;})(globalThis,()=>{
  'use strict';
  // View ownership only. Disposing a view never claims to stop a native job.
  class Scope {
    constructor(){this.closed=false;this.cleanups=[];this.controller=new AbortController();}
    get signal(){return this.controller.signal;}
    own(cleanup){if(typeof cleanup!=='function')throw TypeError('Cleanup required');if(this.closed)cleanup();else this.cleanups.push(cleanup);return cleanup;}
    listen(target,type,handler,options){if(this.closed)throw Error('View disposed');target.addEventListener(type,handler,options);this.own(()=>target.removeEventListener(type,handler,options));return handler;}
    dispose(){if(this.closed)return [];this.closed=true;this.controller.abort();const errors=[];for(const cleanup of this.cleanups.splice(0).reverse()){try{cleanup();}catch(error){errors.push(error);}}return errors;}
  }
  return {Scope};
});
