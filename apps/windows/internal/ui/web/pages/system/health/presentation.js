(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIHealthPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','System observations'],['inventory','Resource Usage'],['selection','Service Observations'],['quick-actions','Recent System Logs'],['observations','Network and Diagnostics']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'health',title:'System Health',widgets:rows.map(([id,title])=>({id,type:'nearmitra.health.'+id,version:1,title,binding:{resourceType:'ui.health',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.health',fields:[{id:'snapshot',label:'Observed desktop counters and existing owners; not a universal health registry',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
