(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../assets/icons/registry.js'));else root.NearMitraUIHeaderControls=factory(root.NearMitraUIComponents,root.NearMitraUIIcons);})(globalThis,(C,I)=>{
  'use strict';
  function profile(document,scope,onOpen=()=>{}){
    const element=C.element(document,'a','nm-ref-profile'),ring=C.element(document,'span','nm-profile-ring'),face=C.element(document,'span','nm-profile-face');element.href='index.html';element.title='Open profile settings';element.setAttribute('aria-label','Open profile settings');ring.setAttribute('aria-hidden','true');face.setAttribute('aria-hidden','true');element.append(ring,face);let current=null;
    scope.listen(element,'click',event=>{event.preventDefault();onOpen();});
    function update(value){if(scope.closed)return;const field=value&&typeof value==='object'?Object.getOwnPropertyDescriptor(value,'avatar'):null,raw=field&&'value'in field?field.value:null,avatar=typeof raw==='string'&&raw.length<=32&&/\p{Extended_Pictographic}|\p{Regional_Indicator}/u.test(raw)&&/^(?:\p{Extended_Pictographic}|\p{Emoji_Modifier}|\p{Regional_Indicator}|\uFE0F|\u200D|\u20E3)+$/u.test(raw)?raw:null;if(current===avatar&&face.children.length)return;current=avatar;face.replaceChildren(avatar?C.element(document,'span','nm-profile-avatar',avatar):I.create(document,'devices',{size:20}));element.dataset.avatar=avatar?'saved':'default';}
    update(null);scope.own(()=>element.remove());return Object.freeze({element,update});
  }
  function mount(document,parent,scope,{onTheme=()=>{},onNavigate=()=>{},onMedia=()=>{},onNotifications=null}={}){
    const element=C.element(document,'div','nm-header-controls'),popover=C.element(document,'section','nm-header-notifications'),heading=C.element(document,'h2','','Notifications'),summary=C.element(document,'p','nm-description'),list=C.element(document,'div','nm-header-notification-list');
    popover.id='nm-home-notifications';popover.setAttribute('role','dialog');popover.setAttribute('aria-label','Notifications');popover.hidden=true;
    let theme='dark',connected=false,changing=false,mediaPending=0,model=null,noticeCount=null;
    const themeButton=C.iconButton(document,'Switch to light theme','sun',scope,async()=>{if(changing||!connected)return;changing=true;themeButton.disabled=true;themeButton.setAttribute('aria-busy','true');try{await onTheme(theme==='dark'?'light':'dark');}finally{changing=false;if(!scope.closed){themeButton.disabled=!connected;themeButton.setAttribute('aria-busy','false');}}});
    themeButton.classList.add('nm-header-theme');
    const bell=C.iconButton(document,'Notifications','notifications',scope,()=>{if(typeof onNotifications==='function'){const shown=onNotifications();bell.setAttribute('aria-expanded',String(shown===true));return;}popover.hidden=!popover.hidden;bell.setAttribute('aria-expanded',String(!popover.hidden));if(!popover.hidden)close.focus();});bell.classList.add('nm-header-bell');bell.setAttribute('aria-haspopup',typeof onNotifications==='function'?'false':'dialog');bell.setAttribute('aria-controls',typeof onNotifications==='function'?'nm-global-notifications':popover.id);bell.setAttribute('aria-expanded','false');
    const badge=C.element(document,'span','nm-header-count','—');badge.setAttribute('aria-hidden','true');bell.append(badge);
    function hide(){if(popover.hidden)return;popover.hidden=true;bell.setAttribute('aria-expanded','false');bell.focus();}
    const close=C.button(document,'Close',scope,hide);close.classList.add('nm-header-notifications-close');
    const subtitle=C.element(document,'p','nm-description','Messages and requests observed while Home is open.');popover.append(heading,close,summary,subtitle,list);element.append(themeButton,bell);parent.append(popover);
    const rows=[['Messages','chat'],['Incoming calls','audio'],['Media approval','media']].map(([label,page])=>{const button=C.button(document,label,scope,()=>{hide();if(page==='media')onMedia();else onNavigate(page);});list.append(button);return {button,label,page};});
    scope.listen(document,'pointerdown',event=>{if(!popover.hidden&&!popover.contains(event.target)&&!bell.contains(event.target)){popover.hidden=true;bell.setAttribute('aria-expanded','false');}});
    scope.listen(popover,'keydown',event=>{if(event.key==='Escape'){event.preventDefault();hide();}});
    function render(){
      if(scope.closed)return;const next=model?.theme==='light'?'light':'dark';if(theme!==next||!themeButton.dataset.theme){theme=next;themeButton.dataset.theme=theme;themeButton.querySelector('.nm-icon').replaceWith(I.create(document,theme==='dark'?'sun':'moon'));themeButton.setAttribute('aria-label',theme==='dark'?'Switch to light theme':'Switch to dark theme');themeButton.title=themeButton.getAttribute('aria-label');}
      connected=model?.connected===true;themeButton.disabled=!connected||changing;
      themeButton.title=themeButton.getAttribute('aria-label')+(model?.themeSaveState==='failed'?' — Last save failed; current appearance is retained.':'');
      const messages=Number.isSafeInteger(model?.notifications?.unreadChat)?Math.max(0,model.notifications.unreadChat):0,calls=Number.isSafeInteger(model?.notifications?.pendingCalls)?Math.max(0,model.notifications.pendingCalls):0,count=noticeCount===null?messages+calls+mediaPending:noticeCount;
      badge.textContent=connected?(count>99?'99+':String(count)):'—';badge.dataset.state=count?'pending':'empty';bell.setAttribute('aria-label',connected?'Notifications: '+count+(noticeCount===null?' observed unread messages and pending requests':' observed messages and pending requests'):'Notifications: runtime disconnected');summary.textContent=connected?count?'You have '+count+' observed messages or requests.':'No new messages or requests observed.':'Connect the desktop runtime to view requests.';
      bell.title=bell.getAttribute('aria-label');subtitle.textContent=model?.notifications?.chatState==='observed'?'Messages and requests observed while Home is open.':'Open Chat for unread history. Incoming requests update here while Home is open.';
      for(const row of rows){const amount=row.page==='chat'?messages:row.page==='audio'?calls:mediaPending;row.button.hidden=!amount;row.button.disabled=!connected;C.setButtonLabel(row.button,row.label+' · '+amount);}
    }
    scope.own(()=>{element.remove();popover.remove();});render();
    return Object.freeze({element,themeButton,bell,badge,popover,update(next){model=next;render();},setMediaPending(value){mediaPending=value===true?1:0;render();},setNotificationCount(value){noticeCount=Number.isSafeInteger(value)&&value>=0?Math.min(9999,value):null;render();}});
  }
  return Object.freeze({mount,profile});
});
