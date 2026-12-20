(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIExtensionsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([
    ['stats','Extension Center'],['inventory','Available Extensions'],['selection','Installed Extensions'],
    ['quick-actions','Quick Actions'],['observations','Extension Status']
  ].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'extensions',title:'Extension Center',widgets:rows.map(([id,title])=>({id,type:'nearmitra.extensions.'+id,version:1,title,binding:{resourceType:'ui.extensions',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.extensions',fields:[{id:'snapshot',label:'Locally approved extension metadata and explicit existing operations',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
