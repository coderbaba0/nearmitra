(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIResourcesPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([
    ['stats','Resource Registry'],['inventory','Registered Resources'],
    ['selection','Selected Resource'],['quick-actions','Quick Actions'],
    ['observations','Observation Status']
  ].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'resources',title:'Resource Registry',widgets:rows.map(([id,title])=>({id,type:'nearmitra.resources.'+id,version:1,title,binding:{resourceType:'ui.resources',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.resources',fields:[{id:'snapshot',label:'Saved resource observations and explicit existing operations',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
