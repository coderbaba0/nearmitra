(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../../../framework/schema/contracts.js'));else root.NearMitraUIGroupsPresentation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const widgets=Object.freeze([['stats','Group overview'],['inventory','Groups'],['selection','Device Groups'],['topology','Group Topology'],['group-info','Group Info'],['capabilities','Group Capabilities'],['automations','Automations'],['activity','Recent Activity']].map(Object.freeze));
  const schema=S.presentation({schemaVersion:1,id:'groups',title:'Device Groups',widgets:widgets.map(([id,title])=>({id,type:'nearmitra.groups.'+id,version:1,title,binding:{resourceType:'ui.groups',field:'snapshot'},config:{},actions:[]}))});
  const resource=S.resource({schemaVersion:1,type:'ui.groups',fields:[{id:'snapshot',label:'Existing device observations and planned group presentation',kind:'structured'}]});
  return Object.freeze({schema,resource,WIDGET_IDS:Object.freeze(widgets.map(([id])=>id))});
});
