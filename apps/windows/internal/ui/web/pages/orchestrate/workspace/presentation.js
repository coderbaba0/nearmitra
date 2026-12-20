(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIWorkspacePresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Workspace'],['inventory','Workspace Hub'],['selection','Presentation Canvas'],['quick-actions','Quick Templates'],['observations','Reported Devices and Resources']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'workspace',title:'Workspace',widgets:rows.map(([id,title])=>({id,type:'nearmitra.workspace.'+id,version:1,title,binding:{resourceType:'ui.workspace',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.workspace',fields:[{id:'snapshot',label:'Presentation workspaces and saved runtime display facts',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
