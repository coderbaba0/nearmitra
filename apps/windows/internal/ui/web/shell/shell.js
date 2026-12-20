(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../components/primitives.js'),require('./navigation.js'),require('../framework/lifecycle/scope.js'),require('../assets/icons/registry.js'));else root.NearMitraUIShell=factory(root.NearMitraUIComponents,root.NearMitraUINavigation,root.NearMitraUIScope,root.NearMitraUIIcons);})(globalThis,(C,N,L,I)=>{
  'use strict';
  const {Scope}=L;
  function mount(document,host,{onNavigate=()=>{}}={}){
    const scope=new Scope();host.dataset.nmUi='';host.dataset.theme='dark';host.classList.add('nm-shell');
    const skip=C.element(document,'a','nm-skip','Skip to page');skip.href='#nm-main';
    const sidebar=C.element(document,'aside','nm-sidebar');
    const brand=C.element(document,'div','nm-brand');brand.append(I.create(document,'nearmitra-mark',{size:48}),C.element(document,'span','','NearMitra'));sidebar.append(brand,C.element(document,'p','nm-brand-caption','WINDOWS DESKTOP · LOCAL CONTROL'));
    const nav=C.element(document,'nav','nm-nav');nav.setAttribute('aria-label','Main navigation');sidebar.append(nav);
    const header=C.element(document,'header','nm-header');
    const menu=C.iconButton(document,'Navigation','menu',scope,()=>{const expanded=host.dataset.navigation==='open';host.dataset.navigation=expanded?'closed':'open';menu.setAttribute('aria-expanded',String(!expanded));});menu.classList.add('nm-menu');menu.setAttribute('aria-expanded','false');menu.setAttribute('aria-controls','nm-navigation');nav.id='nm-navigation';
    const search=C.element(document,'input','nm-search');search.type='search';search.placeholder='Find a page';search.setAttribute('aria-label','Find a page');search.maxLength=128;
    const searchField=C.element(document,'div','nm-shell-search');searchField.append(I.create(document,'search'),search);
    const theme=C.iconButton(document,'Use light theme','sun',scope,()=>{const light=host.dataset.theme==='dark';host.dataset.theme=light?'light':'dark';const label=light?'Use dark theme':'Use light theme';C.setButtonLabel(theme,label);theme.setAttribute('aria-label',label);theme.title=label;theme.querySelector('.nm-icon').replaceWith(I.create(document,light?'moon':'sun'));});theme.dataset.action='theme';
    const notifications=C.iconButton(document,'Notifications','notifications',scope,()=>navigate('notifications',true));
    const legacy=C.element(document,'a','nm-button','Existing application');legacy.href='index.html';
    header.append(menu,searchField,notifications,theme,legacy);
    const main=C.element(document,'main','nm-main');main.id='nm-main';main.tabIndex=-1;
    const pageHeading=C.element(document,'div','nm-page-heading'),pageIcon=C.element(document,'div','nm-page-icon'),headingText=C.element(document,'div','nm-page-heading-text');
    const heading=C.element(document,'h1','nm-page-title','Home'),subtitle=C.element(document,'p','nm-page-subtitle','');const content=C.element(document,'div','nm-page-content');
    headingText.append(heading,subtitle);pageHeading.append(pageIcon,headingText);main.append(pageHeading,content);
    const footer=C.element(document,'footer','nm-footer','Presentation preview · Existing UI remains active · No background reads');
    let selected='home',links=[];
    function renderNavigation(){nav.replaceChildren();links=[];let last='';for(const item of N.search(search.value)){
      if(last!==item.group){nav.append(C.element(document,'h2','nm-nav-group',item.group));last=item.group;}
      const link=C.button(document,item.label,navScope,()=>navigate(item.id,true));link.className='nm-nav-item';link.dataset.page=item.id;
      link.prepend(I.create(document,item.icon,{size:20,selected:item.id===selected}));
      if(selected===item.id)link.setAttribute('aria-current','page');nav.append(link);links.push(link);
    }if(!links.length)nav.append(C.element(document,'p','nm-description','No matching pages.'));}
    function navigate(id,focus=false){const item=N.page(id);if(!item)throw Error('Unknown page');selected=id;heading.textContent=item.label;pageIcon.replaceChildren(I.create(document,item.icon,{size:32}));subtitle.textContent=item.id==='home'?'Devices, resources and workspaces, together.':item.source==='planned'?'Planned capability · existing controls remain available.':'Your '+item.label.toLowerCase()+' workspace · preview presentation.';for(const link of links){const active=link.dataset.page===id;if(active)link.setAttribute('aria-current','page');else link.removeAttribute('aria-current');link.querySelector('.nm-icon').replaceWith(I.create(document,link.dataset.page,{size:20,selected:active}));}host.dataset.navigation='closed';menu.setAttribute('aria-expanded','false');onNavigate(item,content,scope);if(focus)main.focus();}
    // Rebuilding navigation must retire old handlers immediately, not accumulate
    // per keystroke; each list gets its own view scope.
    let navScope=new Scope();
    function updateNavigation(){navScope.dispose();navScope=new Scope();renderNavigation();}
    scope.listen(search,'input',updateNavigation);
    scope.listen(host,'keydown',event=>{if(event.key==='Escape'&&host.dataset.navigation==='open'){host.dataset.navigation='closed';menu.setAttribute('aria-expanded','false');menu.focus();}});
    host.append(skip,sidebar,header,main,footer);updateNavigation();navigate('home');
    scope.own(()=>{navScope.dispose();host.replaceChildren();host.classList.remove('nm-shell');delete host.dataset.nmUi;delete host.dataset.theme;delete host.dataset.navigation;});
    return {scope,content,navigate,dispose:()=>scope.dispose(),get selected(){return selected;}};
  }
  return {mount};
});
