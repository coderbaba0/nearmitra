(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUILogsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Logs and Diagnostics'],['inventory','Runtime Logs'],['selection','Diagnostic Tools'],['quick-actions','Buffered Log Analytics'],['observations','Recent Warnings and Errors']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'logs',title:'Logs and Diagnostics',widgets:rows.map(([id,title])=>({id,type:'nearmitra.logs.'+id,version:1,title,binding:{resourceType:'ui.logs',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.logs',fields:[{id:'snapshot',label:'Bounded safe diagnostic summaries from the existing desktop state owner',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
