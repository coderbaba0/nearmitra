(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIRulesPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Rules and Triggers'],['inventory','Rules'],['selection','Rule Studio'],['quick-actions','Triggers and Testing'],['observations','Integrations and Actions']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'rules',title:'Rules and Triggers',widgets:rows.map(([id,title])=>({id,type:'nearmitra.rules.'+id,version:1,title,binding:{resourceType:'ui.rules',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.rules',fields:[{id:'snapshot',label:'Existing narrow event and schedule observations, with explicit owner controls',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
