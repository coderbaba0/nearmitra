(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUINavigation=api;})(globalThis,()=>{
  'use strict';
  // Trusted screen IDs only. No descriptor-selected function, URL or controller.
  const rows=[
    ['connect','home','Home','partial'],['connect','devices','Devices','existing'],
    ['connect','groups','Device Groups','planned'],['connect','chat','Chat and Files','existing'],
    ['connect','camera','Camera and Screen','existing'],['connect','audio','Audio and Calls','existing'],
    ['build','resources','Resource Registry','partial'],['build','extensions','Extension Center','existing'],
    ['build','protocols','Protocols and Adapters','partial'],['build','mcp','MCP and SDK','partial'],
    ['orchestrate','workspace','Workspace','planned'],['orchestrate','ai','AI Agent','partial'],
    ['orchestrate','sessions','Sessions','partial'],['orchestrate','tasks','Tasks and Workflows','partial'],
    ['orchestrate','rules','Rules and Triggers','partial'],['system','health','System Health','partial'],
    ['system','security','Security and Trust','existing'],['system','logs','Logs and Diagnostics','existing'],
    ['system','settings','Settings','existing'],['global','notifications','Notifications','partial']
  ];
  const implementedPages=Object.freeze(['home','devices','groups','chat','camera','audio','resources','extensions','protocols','mcp','workspace','ai','sessions','tasks','rules','health','security','logs','settings','notifications']);
  const pages=Object.freeze(rows.map(([group,id,label,source])=>Object.freeze({group,id,label,icon:id,source})));
  function page(id){return pages.find(item=>item.id===id)||null;}
  function search(query){const text=String(query||'').slice(0,128).trim().toLowerCase();return pages.filter(item=>item.label.toLowerCase().includes(text));}
  // Presentation history contains trusted page IDs only; the page host commits
  // visits after its existing operation/media/cleanup gates succeed.
  function createTrail(initial='home'){
    if(!implementedPages.includes(initial))throw TypeError('Implemented initial page required');
    let current=initial;const trail=[];
    function getSnapshot(){return Object.freeze({current,back:trail.length?trail[trail.length-1]:null,depth:trail.length});}
    function visit(next,options={}){
      if(!implementedPages.includes(next)||options===null||typeof options!=='object'||Array.isArray(options))return false;
      let source;try{const prototype=Object.getPrototypeOf(options);if(prototype!==Object.prototype&&prototype!==null||Reflect.ownKeys(options).some(key=>key!=='source'))return false;const descriptor=Object.getOwnPropertyDescriptor(options,'source');if(descriptor&&!Object.hasOwn(descriptor,'value'))return false;source=descriptor?.value===undefined?'content':descriptor.value;}catch(_){return false;}
      if(!['content','menu','initial','back'].includes(source))return false;
      if(source==='back'){if(!trail.length||next!==trail[trail.length-1])return false;trail.pop();}
      else if(source==='menu'||source==='initial')trail.length=0;
      else if(next!==current){trail.push(current);if(trail.length>32)trail.shift();}
      current=next;return true;
    }
    return Object.freeze({getSnapshot,visit});
  }
  return Object.freeze({pages,page,search,implementedPages,createTrail});
});
