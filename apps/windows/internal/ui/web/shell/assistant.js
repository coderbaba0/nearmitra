(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../components/primitives.js'),require('../assets/icons/registry.js'));else root.NearMitraUIAssistant=factory(root.NearMitraUIComponents,root.NearMitraUIIcons);})(globalThis,(C,I)=>{
  'use strict';
  function mount(document,parent,scope,onOpenAI){
    const launcher=C.iconButton(document,'AI assistant','nearmitra-assistant',scope,()=>open());launcher.classList.add('nm-assistant-launcher');launcher.querySelector('.nm-icon').classList.add('nm-assistant-avatar');const motion=()=>{launcher.dataset.paused=String(document.visibilityState==='hidden');};motion();if(typeof document.addEventListener==='function')scope.listen(document,'visibilitychange',motion);launcher.setAttribute('aria-expanded','false');launcher.setAttribute('aria-controls','nm-assistant');
    const panel=C.element(document,'section','nm-assistant');panel.id='nm-assistant';panel.dataset.size='compact';panel.hidden=true;panel.setAttribute('role','dialog');panel.setAttribute('aria-modal','false');panel.setAttribute('aria-labelledby','nm-assistant-title');
    const header=C.element(document,'header','nm-assistant-header'),badge=C.element(document,'span','nm-assistant-badge');badge.append(I.create(document,'nearmitra-assistant',{size:24}));
    const heading=C.element(document,'h2','nm-assistant-title','AI assistant');heading.id='nm-assistant-title';
    const close=C.iconButton(document,'Close assistant','close',scope,()=>hide(),{kind:'quiet'});
    const expand=C.iconButton(document,'Expand assistant','expand',scope,()=>{
      const expanded=panel.dataset.size!=='expanded';panel.dataset.size=expanded?'expanded':'compact';panel.style.width='';panel.style.height='';const label=expanded?'Restore assistant size':'Expand assistant';expand.setAttribute('aria-label',label);expand.title=label;expand.setAttribute('aria-pressed',String(expanded));C.setButtonLabel(expand,label);expand.querySelector('.nm-icon').replaceWith(I.create(document,expanded?'collapse':'expand'));
    },{kind:'quiet'});expand.classList.add('nm-assistant-expand');expand.setAttribute('aria-pressed','false');
    header.append(badge,heading,expand,close);
    const body=C.element(document,'div','nm-assistant-body'),emblem=C.element(document,'span','nm-assistant-emblem');emblem.append(I.create(document,'ai',{size:32}));body.append(emblem,C.element(document,'h3','nm-assistant-subtitle','Your AI workspace'),C.element(document,'p','nm-description','My AI and Nearby AI'));
    const footer=C.element(document,'footer','nm-assistant-footer'),openAI=C.button(document,'Open AI Agent',scope,()=>{hide();onOpenAI();},{primary:true,icon:'chevron-right'});footer.append(openAI);panel.append(header,body,footer);
    let previous=null;
    function open(){if(scope.closed||!panel.hidden)return;previous=document.activeElement;panel.hidden=false;launcher.setAttribute('aria-expanded','true');close.focus();}
    function hide(){if(panel.hidden)return;panel.hidden=true;launcher.setAttribute('aria-expanded','false');if(previous?.isConnected)previous.focus();}
    scope.listen(panel,'keydown',event=>{if(event.key==='Escape'){event.preventDefault();event.stopPropagation();hide();}});
    scope.own(()=>{hide();launcher.remove();panel.remove();});parent.append(launcher,panel);
    return {open,hide,panel,launcher};
  }
  return {mount};
});
