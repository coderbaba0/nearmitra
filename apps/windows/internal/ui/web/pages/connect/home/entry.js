(function(){
  'use strict';
  let storage;try{storage=window.localStorage;}catch(_){/* Explicit session-only layout fallback. */}
  const home=NearMitraUIHomeApp.mount(document,document.getElementById('nm-preview'),{fetch:window.fetch.bind(window),storage,locks:navigator.locks,initialPage:NearMitraUINavigation.implementedPages.includes(new URLSearchParams(location.search).get('page'))?new URLSearchParams(location.search).get('page'):'home'});
  home.connect();
  window.addEventListener('pagehide',()=>home.dispose(),{once:true});
})();
