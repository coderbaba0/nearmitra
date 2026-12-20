(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIChatPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const rows=Object.freeze([['stats','Chat and Files views'],['inventory','Chats'],['selection','Conversation'],['thread','Messages'],['transfers','Files and Transfer'],['quick-actions','Quick Actions']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'chat',title:'Chat and Files',widgets:rows.map(([id,title])=>({id,type:'nearmitra.chat.'+id,version:1,title,binding:{resourceType:'ui.chat',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.chat',fields:[{id:'snapshot',label:'Existing selected conversation and transfer observations',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(rows.map(([id])=>id))});
});
