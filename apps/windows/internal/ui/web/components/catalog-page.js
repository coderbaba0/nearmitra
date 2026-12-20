(function(){
  'use strict';
  const C=globalThis.NearMitraUIComponents,I=globalThis.NearMitraUIIcons;
  const root=document.getElementById('nm-component-catalog'),scope=new globalThis.NearMitraUIScope.Scope();
  root.dataset.nmUi='';root.dataset.theme='dark';root.className='nm-catalog';
  const header=C.element(document,'header','nm-catalog-header'),brand=C.element(document,'div','nm-brand');brand.append(I.create(document,'nearmitra-mark',{size:40}),C.element(document,'strong','','NearMitra'));
  const theme=C.button(document,'Use light theme',scope,()=>{const light=root.dataset.theme==='dark';root.dataset.theme=light?'light':'dark';C.setButtonLabel(theme,light?'Use dark theme':'Use light theme');theme.querySelector('.nm-icon').replaceWith(I.create(document,light?'moon':'sun'));},{icon:'sun'});theme.dataset.action='theme';
  const preview=C.element(document,'a','nm-button','Desktop preview');preview.href='p8.html';
  header.append(brand,theme,preview);
  const main=C.element(document,'main','nm-catalog-main');main.append(C.element(document,'p','nm-eyebrow','WINDOWS DESKTOP · DESIGN SYSTEM'),C.element(document,'h1','nm-catalog-title','A common language for every screen'),C.element(document,'p','nm-description','Reusable controls and passive vector assets, built for the original 20-screen design. Everything on this page is a synthetic component specimen.'));
  const examples=C.card(document,'Collections, hierarchy and contextual actions','Presentation specimens. Selecting a row changes its local inspector only.',{icon:'devices'});
  const selection=globalThis.NearMitraUICollection.create(document,{label:'Specimen collection',rows:[{id:'device-card',label:'Device row specimen',icon:'devices',detail:'A selectable row and an inspector preserve stable identity without contacting a device.'},{id:'resource-card',label:'Resource row specimen',icon:'resources',detail:'A saved observation can show value, unit, source time and state after its adapter is validated.'},{id:'permission-card',label:'Permission row specimen',icon:'security',detail:'Presentation never grants camera, microphone or operation authority.'}]},scope);
  const feedback=C.element(document,'p','nm-description','No menu action selected.');feedback.id='nm-menu-feedback';
  const menu=globalThis.NearMitraUIActionMenu.create(document,{label:'Specimen actions',items:[{label:'Inspect specimen',icon:'info',activate(){feedback.textContent='Inspect selected: local presentation only.';}},{label:'Reset local selection',icon:'refresh',activate(){selection.select('device-card');feedback.textContent='Local selection reset; no backend action.';}},{label:'Unavailable operation',icon:'lock',disabledReason:'Requires a separately approved backend operation.',activate(){}}]},scope);
  const hierarchy=globalThis.NearMitraUICollection.tree(document,'Specimen hierarchy',[{label:'Presentation examples',icon:'folder',children:[{label:'Device row',icon:'devices'},{label:'Saved observation',icon:'resources'},{label:'Workspace panel',icon:'workspace'}]}],scope);
  examples.append(C.toolbar(document,'Collection specimen controls',[menu.node]),selection.node,feedback,hierarchy.node);main.append(examples);
  const iconCard=C.card(document,'One icon registry','Fluent Regular and selected Filled glyphs share a consistent baseline; NearMitra brand and state vectors use the same safe registry.',{icon:'extensions'}),icons=C.element(document,'div','nm-icon-specimens');
  for(const name of ['home','devices','groups','chat','camera','audio','resources','extensions','protocols','mcp','workspace','ai','sessions','tasks','rules','health','security','logs','settings','notifications']){const tile=C.element(document,'div','nm-icon-specimen');tile.append(I.create(document,name,{size:24}),I.create(document,name,{size:24,selected:true}),C.element(document,'span','',name));icons.append(tile);}
  iconCard.append(icons);main.append(iconCard);root.append(header,main);
  globalThis.NearMitraUIShowcase.mount(document,main,scope);
  scope.own(()=>root.replaceChildren());window.addEventListener('pagehide',()=>scope.dispose(),{once:true});
})();
