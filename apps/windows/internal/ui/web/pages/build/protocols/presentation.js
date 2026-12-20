(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIProtocolsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([
    ['stats','Protocols and Adapters'],['inventory','Communication Protocols'],
    ['selection','Selected Adapter'],['quick-actions','Quick Test'],['observations','Operation Status']
  ].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'protocols',title:'Protocols and Adapters',widgets:rows.map(([id,title])=>({id,type:'nearmitra.protocols.'+id,version:1,title,binding:{resourceType:'ui.protocols',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.protocols',fields:[{id:'snapshot',label:'Existing protocol support, saved adapters and explicit operations',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
