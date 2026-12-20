(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUINotificationsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Observed notification summary'],['inventory','Recent Notifications'],['selection','Notification Details'],['quick-actions','Notification Filters'],['observations','Notification Preferences']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'notifications',title:'Notifications',widgets:rows.map(([id,title])=>({id,type:'nearmitra.notifications.'+id,version:1,title,binding:{resourceType:'ui.notifications',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.notifications',fields:[{id:'snapshot',label:'Current-window observations from the existing message, call and request owners',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
