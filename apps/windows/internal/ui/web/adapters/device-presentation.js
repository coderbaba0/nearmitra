(function(root,factory){const api=factory();if(typeof module==='object'&&module.exports)module.exports=api;else root.NearMitraUIDevicePresentation=api;})(globalThis,()=>{
  'use strict';
  // Pure presentation metadata, shared by saved Home and Chat projections.
  // It grants no identity, route, permission or resource authority.
  function text(value,limit){return typeof value==='string'?value.slice(0,limit).replace(/[\u0000-\u001f\u007f\u202a-\u202e\u2066-\u2069]/g,'').trim():'';}
  function avatar(value){return typeof value==='string'&&value.length<=32&&/^(?:\p{Extended_Pictographic}|\p{Emoji_Modifier}|\p{Regional_Indicator}|\uFE0F|\u200D|\u20E3)+$/u.test(value)?value:null;}
  function deviceIcon(platform,type,fallback='devices'){
    const value=text(platform,64).toLowerCase(),kind=text(type,32).toLowerCase();
    if(/android|iphone|ios|phone|mobile/.test(value)||['phone','mobile','tablet'].includes(kind))return 'phone';
    if(/windows|linux|macos|mac os|desktop/.test(value)||['pc','computer','laptop','desktop'].includes(kind))return 'laptop';
    return ({camera:'camera',router:'network',printer:'document',server:'devices'})[kind]||(['devices','globe','laptop','phone'].includes(fallback)?fallback:'devices');
  }
  return Object.freeze({avatar,deviceIcon});
});
