(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIAgentPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','AI Agent'],['inventory','My Assistants'],['selection','Agent Playground'],['quick-actions','Quick Templates'],['observations','Agent Status']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'ai',title:'AI Agent',widgets:rows.map(([id,title])=>({id,type:'nearmitra.agent.'+id,version:1,title,binding:{resourceType:'ui.ai',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.ai',fields:[{id:'snapshot',label:'Existing AI operation and saved-context metadata',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
