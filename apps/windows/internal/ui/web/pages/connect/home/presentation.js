(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIHomePresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  // Declarative presentation. Bindings carry saved display data, never authority.
  const widgets=[['summary-devices','summary-devices','Trusted Devices'],['summary-resources','summary-resources','Available Resources'],['summary-sessions','summary-sessions','Active Sessions'],['summary-extensions','summary-extensions','Extensions'],['devices','devices','Devices & Resources'],['quick-actions','quick-actions','Quick Actions'],['saved-workspace','saved-workspace','Workspace & Agent'],['capabilities','capabilities','Capabilities'],['sessions','sessions','Active Sessions'],['recent-activity','recent-activity','Recent Activity']];
  const schema=S.presentation({schemaVersion:1,id:'home',title:'Home',widgets:widgets.map(([id,type,title])=>({id,type:'nearmitra.home.'+type,version:1,title,binding:{resourceType:'ui.home',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.home',fields:[{id:'snapshot',label:'Saved Home display model',kind:'structured'}]});
  return Object.freeze({schema,resource});
});
