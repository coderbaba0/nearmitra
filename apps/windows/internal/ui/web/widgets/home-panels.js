(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../pages/connect/home/panels.js'));else root.NearMitraUIHomeWidgets=factory(root.NearMitraUIHomePanels);})(globalThis,Panels=>{
  'use strict';
  function validateConfig(config){return !!config&&typeof config==='object'&&!Array.isArray(config)&&[Object.prototype,null].includes(Object.getPrototypeOf(config))&&Reflect.ownKeys(config).length===0;}
  function createDefinitions(options={}){
    return Object.freeze([
      ['nearmitra.home.devices','devices'],['nearmitra.home.quick-actions','quickActions'],['nearmitra.home.saved-workspace','savedWorkspace'],['nearmitra.home.capabilities','capabilities'],['nearmitra.home.sessions','sessions'],['nearmitra.home.recent-activity','recentActivity']
    ].map(([type,method])=>Object.freeze({type,version:1,validateConfig,allowedActions:Object.freeze(method==='devices'?['ui.home.open','ui.home.rescan','ui.home.nfc.read','ui.home.pin']:['ui.home.open']),render(document,widget,scope){return Panels[method](document,widget,scope,options);}})));
  }
  return Object.freeze({definitions:createDefinitions(),createDefinitions});
});
