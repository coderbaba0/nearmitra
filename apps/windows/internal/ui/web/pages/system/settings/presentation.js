(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUISettingsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Settings categories'],['inventory','NearMitra Settings'],['selection','About NearMitra'],['quick-actions','System Preferences'],['observations','Data and Maintenance']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'settings',title:'Settings',widgets:rows.map(([id,title])=>({id,type:'nearmitra.settings.'+id,version:1,title,binding:{resourceType:'ui.settings',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.settings',fields:[{id:'snapshot',label:'Existing Windows preferences and explicit settings controls',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
