(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIMCPPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','MCP and SDK'],['inventory','Quick Start'],['selection','Local MCP and Tools'],['quick-actions','Public SDK Status'],['observations','Local Test Status']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'mcp',title:'MCP and SDK',widgets:rows.map(([id,title])=>({id,type:'nearmitra.mcp.'+id,version:1,title,binding:{resourceType:'ui.mcp',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.mcp',fields:[{id:'snapshot',label:'Existing MCP configuration, source contract and explicit local diagnostic',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
