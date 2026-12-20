(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIDevicesPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const widgets=Object.freeze([['stats','Device overview'],['inventory','Devices'],['selection','Selected device'],['device-info','Device Info'],['quick-actions','Quick Actions'],['live-preview','Live Preview'],['resource-access','Resources']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'devices',title:'Devices',widgets:widgets.map(([id,title])=>({id,type:'nearmitra.devices.'+id,version:1,title,binding:{resourceType:'ui.devices',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.devices',fields:[{id:'snapshot',label:'Current device presentation',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(widgets.map(([id])=>id))});
});
