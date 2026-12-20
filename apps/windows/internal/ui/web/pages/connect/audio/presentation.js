(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIAudioPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([
    ['stats','Audio and Calls views'],['active-calls','Calls and Devices'],
    ['quick-actions','Quick Actions'],['call-stage','Call Controls'],
    ['audio-routing','Audio Routing'],['audio-devices','Audio Devices'],
    ['group-call','Group Call']
  ].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'audio',title:'Audio and Calls',widgets:rows.map(([id,title])=>({id,type:'nearmitra.audio.'+id,version:1,title,binding:{resourceType:'ui.audio',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.audio',fields:[{id:'snapshot',label:'Existing call, audio observations and explicit controls',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
