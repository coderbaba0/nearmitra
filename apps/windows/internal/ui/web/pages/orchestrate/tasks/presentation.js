(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUITasksPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Tasks and Workflows'],['inventory','My Workflows'],['selection','Workflow Studio'],['quick-actions','Quick Actions'],['observations','Workflow Overview']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'tasks',title:'Tasks and Workflows',widgets:rows.map(([id,title])=>({id,type:'nearmitra.tasks.'+id,version:1,title,binding:{resourceType:'ui.tasks',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.tasks',fields:[{id:'snapshot',label:'Supported workflow observations and explicit reviewed controls',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
