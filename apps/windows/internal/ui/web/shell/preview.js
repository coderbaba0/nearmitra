(function(){
  'use strict';
  const C=globalThis.NearMitraUIComponents;
  const shell=globalThis.NearMitraUIShell.mount(document,document.getElementById('nm-preview'),{onNavigate(page,content){
    content.replaceChildren();
    content.append(C.element(document,'p','nm-eyebrow',page.group+' / '+page.label));
    if(page.id==='home'){
      const intro=C.card(document,'Your connected workspace','Devices, resources and workflows in one place. Existing controls stay available while each replacement is validated.',{icon:'workspace'});
      intro.append(C.status(document,'loading','Preview — no runtime data loaded'));
      const grid=C.element(document,'div','nm-grid nm-summary-strip');
      for(const [label,detail,state,icon] of [
        ['Devices','No device state loaded.','unknown','devices'],
        ['Saved resources','No saved observations loaded.','unknown','resources'],
        ['Sessions','Generic inventory unavailable.','unavailable','sessions'],
        ['Extensions','No extension state loaded.','unknown','extensions']
      ]){const card=C.card(document,label,detail,{icon});card.append(C.status(document,state));grid.append(card);}
      const design=C.card(document,'Made for your workspace','Reusable controls, clear states and keyboard access form the foundation. Layout editing and feature replacements remain in their incremental validation stages.',{icon:'workspace'});
      const components=C.element(document,'a','nm-button','Explore components');components.href='components.html';design.append(components);
      content.append(intro,grid,design);
    }else{
      content.append(C.empty(document,page.label,page.source==='planned'?'This capability is planned. No backend operation is created by its navigation entry.':'Existing controls remain available in the working application. This page has not replaced them; feature-parity adaptation is pending.',page.source==='planned'?'planned':'unavailable',{icon:page.icon,illustration:page.id==='devices'?'devices-empty':page.id==='security'?'permission-review':'resources-empty'}));
    }
  }});
  globalThis.NearMitraUIAssistant.mount(document,document.getElementById('nm-preview'),shell.scope,()=>shell.navigate('ai',true));
  window.addEventListener('pagehide',()=>shell.dispose(),{once:true});
})();
