(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../framework/lifecycle/scope.js').Scope);else root.NearMitraUIComponentSupport=factory(root.NearMitraUIComponents,root.NearMitraUIScope.Scope);})(globalThis,(C,Scope)=>{
  'use strict';
  function text(value,limit=512){return typeof value==='string'?value.slice(0,limit):typeof value==='boolean'||typeof value==='number'&&Number.isFinite(value)?String(value).slice(0,limit):'';}
  function integer(value,fallback,min,max){return Number.isInteger(value)&&value>=min&&value<=max?value:fallback;}
  function life(element,parentScope){
    if(parentScope&&parentScope.closed)throw Error('View disposed');
    const scope=new Scope();scope.own(()=>element.remove());
    if(parentScope)parentScope.own(()=>scope.dispose());return scope;
  }
  function notify(callback,...args){if(typeof callback==='function')return callback(...args);}
  return Object.freeze({C,Scope,text,integer,life,notify});
});
