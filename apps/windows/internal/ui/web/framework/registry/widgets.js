(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUIRegistry=api;})(globalThis,()=>{
  'use strict';
  class WidgetRegistry {
    #entries=new Map();#sealed=false;
    register(definition){
      if(this.#sealed)throw Error('Registry sealed');
      if(!definition||!/^nearmitra\.[a-z][a-z0-9.-]*$/.test(definition.type)||!Number.isSafeInteger(definition.version)||definition.version<1||typeof definition.render!=='function'||typeof definition.validateConfig!=='function')throw TypeError('Trusted built-in definition required');
      const key=definition.type+'@'+definition.version;if(this.#entries.has(key))throw Error('Widget collision');
      const allowedActions=Object.freeze([...(definition.allowedActions||[])]);
      if(!allowedActions.every(id=>typeof id==='string'&&/^ui\.[a-z][a-z0-9.]*$/.test(id)))throw TypeError('Trusted action IDs required');
      this.#entries.set(key,Object.freeze({type:definition.type,version:definition.version,render:definition.render,validateConfig:definition.validateConfig,allowedActions}));return this;
    }
    seal(){this.#sealed=true;return this;}
    resolve(type,version){return this.#entries.get(type+'@'+version)||null;}
    get sealed(){return this.#sealed;}
  }
  return {WidgetRegistry};
});
