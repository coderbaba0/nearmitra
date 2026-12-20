(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUISecurityPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Trust overview'],['inventory','Saved Device Preferences'],['selection','Device Details and Incoming Requests'],['quick-actions','Recent Access Observations'],['observations','Access Policy']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'security',title:'Security and Trust',widgets:rows.map(([id,title])=>({id,type:'nearmitra.security.'+id,version:1,title,binding:{resourceType:'ui.security',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.security',fields:[{id:'snapshot',label:'Existing incoming request preferences, legacy saved devices and bounded observations',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
