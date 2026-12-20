(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUISchema=api;})(globalThis,()=>{
  'use strict';
  const LIMITS=Object.freeze({bytes:1024*1024,depth:16,nodes:4096,widgets:128,containers:32,label:128,text:512});
  const identifier=/^[a-z][a-z0-9_-]{0,63}$/;
  const qualified=/^[a-z][a-z0-9_-]*(?:[.:][a-z][a-z0-9_-]*)+$/;
  const forbidden=new Set(['__proto__','prototype','constructor']);
  class InvalidSchema extends Error {constructor(code){super('Invalid presentation data');this.name='InvalidSchema';this.code=code;}}
  function requireValue(ok,code){if(!ok)throw new InvalidSchema(code);}
  function bytes(text){return new TextEncoder().encode(text).length;}
  // Clone data before inspecting schema fields. Never call a descriptor getter,
  // toJSON, function, custom prototype or executable contribution.
  function data(input){
    if(typeof input==='string'){
      requireValue(bytes(input)<=LIMITS.bytes,'bytes');
      try{input=JSON.parse(input);}catch(_){throw new InvalidSchema('json');}
    }
    let nodes=0;const ancestors=new WeakSet();
    function copy(value,depth){
      requireValue(++nodes<=LIMITS.nodes&&depth<=LIMITS.depth,'complexity');
      if(value===null||typeof value==='boolean')return value;
      if(typeof value==='string'){requireValue(bytes(value)<=LIMITS.bytes,'bytes');return value;}
      if(typeof value==='number'){requireValue(Number.isFinite(value),'number');return value;}
      requireValue(typeof value==='object'&&!ancestors.has(value),'data');
      const array=Array.isArray(value),prototype=Object.getPrototypeOf(value);
      requireValue(array?prototype===Array.prototype:prototype===Object.prototype||prototype===null,'prototype');
      const descriptors=Object.getOwnPropertyDescriptors(value),keys=Reflect.ownKeys(descriptors);
      requireValue(keys.length<=LIMITS.nodes,'complexity');
      const result=array?[]:Object.create(null);ancestors.add(value);
      if(array)requireValue(value.length<=LIMITS.nodes&&keys.length===value.length+1,'array');
      for(const key of keys){
        if(array&&key==='length')continue;
        requireValue(typeof key==='string'&&!forbidden.has(key),'key');
        if(array)requireValue(/^(0|[1-9][0-9]*)$/.test(key)&&Number(key)<value.length,'array');
        const descriptor=descriptors[key];requireValue(descriptor.enumerable&&Object.hasOwn(descriptor,'value'),'accessor');
        result[key]=copy(descriptor.value,depth+1);
      }
      ancestors.delete(value);return Object.freeze(result);
    }
    const result=copy(input,0);requireValue(bytes(JSON.stringify(result))<=LIMITS.bytes,'bytes');return result;
  }
  function object(value,allowed,required=[]){requireValue(value&&typeof value==='object'&&!Array.isArray(value),'object');requireValue(Object.keys(value).every(key=>allowed.includes(key))&&required.every(key=>Object.hasOwn(value,key)),'fields');}
  function text(value,max=LIMITS.label){requireValue(typeof value==='string'&&value.length>0&&value.length<=max,'text');}
  function id(value){requireValue(typeof value==='string'&&identifier.test(value),'id');}
  function type(value){text(value);requireValue(qualified.test(value),'type');}
  function fields(value){
    requireValue(Array.isArray(value)&&value.length<=64,'fields');const seen=new Set();
    for(const field of value){object(field,['id','label','kind','unit'],['id','label','kind']);id(field.id);text(field.label);requireValue(!seen.has(field.id),'duplicate');seen.add(field.id);requireValue(['number','text','boolean','structured'].includes(field.kind),'kind');if(field.unit!==undefined)text(field.unit,32);}
  }
  function resource(input){const value=data(input);object(value,['schemaVersion','type','fields'],['schemaVersion','type','fields']);requireValue(value.schemaVersion===1,'version');type(value.type);fields(value.fields);return value;}
  function operation(input){const value=data(input);object(value,['schemaVersion','id','access','inputs','outputs','permissionRequired'],['schemaVersion','id','access','inputs','outputs','permissionRequired']);requireValue(value.schemaVersion===1,'version');id(value.id);requireValue(['cached','explicit'].includes(value.access)&&typeof value.permissionRequired==='boolean','access');fields(value.inputs);fields(value.outputs);return value;}
  function presentation(input){
    const value=data(input);object(value,['schemaVersion','id','title','widgets','containers'],['schemaVersion','id','title','widgets']);requireValue(value.schemaVersion===1,'version');id(value.id);text(value.title);
    requireValue(Array.isArray(value.widgets)&&value.widgets.length<=LIMITS.widgets,'widgets');const seen=new Set();
    for(const widget of value.widgets){
      object(widget,['id','type','version','title','binding','config','actions'],['id','type','version','title']);id(widget.id);type(widget.type);text(widget.title);requireValue(Number.isSafeInteger(widget.version)&&widget.version>0&&widget.version<=65535,'version');requireValue(!seen.has(widget.id),'duplicate');seen.add(widget.id);
      if(widget.binding!==undefined){object(widget.binding,['resourceType','field'],['resourceType','field']);type(widget.binding.resourceType);id(widget.binding.field);}
      if(widget.config!==undefined){object(widget.config,Object.keys(widget.config));for(const val of Object.values(widget.config))requireValue(val===null||['string','number','boolean'].includes(typeof val),'config');for(const val of Object.values(widget.config))if(typeof val==='string')requireValue(val.length<=LIMITS.text,'text');}
      if(widget.actions!==undefined){requireValue(Array.isArray(widget.actions)&&widget.actions.length<=8&&new Set(widget.actions).size===widget.actions.length,'actions');for(const action of widget.actions)type(action);}
    }
    if(value.containers!==undefined){
      requireValue(Array.isArray(value.containers)&&value.containers.length<=LIMITS.containers,'containers');const containers=new Set(),assigned=new Set();
      for(const container of value.containers){object(container,['id','title','widgets'],['id','title','widgets']);id(container.id);text(container.title);requireValue(!containers.has(container.id)&&!seen.has(container.id),'duplicate');containers.add(container.id);requireValue(Array.isArray(container.widgets)&&container.widgets.length<=LIMITS.widgets,'containers');for(const ref of container.widgets){requireValue(seen.has(ref)&&!assigned.has(ref),'binding');assigned.add(ref);}}
    }
    return value;
  }
  return Object.freeze({LIMITS,InvalidSchema,data,resource,operation,presentation});
});
