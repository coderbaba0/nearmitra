(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUICameraPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([
    ['stats','Camera and Screen views'],['live-view','Device Camera Controls'],
    ['quick-actions','Quick Actions'],['screen-share','Screen Sharing'],
    ['display-layout','Multi-Display / Multi-Camera Layout'],['sessions','Active Sessions']
  ].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'camera',title:'Camera and Screen',widgets:rows.map(([id,title])=>({id,type:'nearmitra.camera.'+id,version:1,title,binding:{resourceType:'ui.camera',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.camera',fields:[{id:'snapshot',label:'Existing camera owner and selected device controls',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
