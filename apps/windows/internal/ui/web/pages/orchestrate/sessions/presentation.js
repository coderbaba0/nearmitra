(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUISessionsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Sessions'],['inventory','Session Inventory'],['selection','Session Details'],['quick-actions','Session Preview and Resources'],['observations','Session Activity']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'sessions',title:'Sessions',widgets:rows.map(([id,title])=>({id,type:'nearmitra.sessions.'+id,version:1,title,binding:{resourceType:'ui.sessions',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.sessions',fields:[{id:'snapshot',label:'Existing operation owner observations and explicit controls',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
