(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUIViewportGuard=factory();})(globalThis,()=>{
  'use strict';
  // CSS pixels describe the usable client area. Windows scaling on a smaller
  // laptop can leave less than 640px even when its physical display is 768px.
  const minimum=Object.freeze({width:900,height:560});
  function mount(window,document,scope){
    const standalone=window.matchMedia('(display-mode: standalone)').matches;
    let frame=null,lastAttempt='';
    function check(){
      frame=null;if(scope.closed||!standalone||document.visibilityState==='hidden'||document.fullscreenElement)return;
      const iw=window.innerWidth,ih=window.innerHeight,ow=window.outerWidth,oh=window.outerHeight;
      if(![iw,ih,ow,oh].every(value=>Number.isFinite(value)&&value>0))return;
      if(iw>=minimum.width&&ih>=minimum.height){lastAttempt='';return;}
      const availableWidth=Number.isFinite(window.screen?.availWidth)&&window.screen.availWidth>0?window.screen.availWidth:Infinity,availableHeight=Number.isFinite(window.screen?.availHeight)&&window.screen.availHeight>0?window.screen.availHeight:Infinity;
      // Respect the OS work area, including its taskbar. Never make an already
      // larger window smaller or repeatedly fight a display that cannot fit it.
      const width=Math.min(Math.max(ow,minimum.width+Math.max(0,ow-iw)),Math.max(ow,availableWidth)),height=Math.min(Math.max(oh,minimum.height+Math.max(0,oh-ih)),Math.max(oh,availableHeight)),signature=[iw,ih,ow,oh,availableWidth,availableHeight].join(':');
      if(width===ow&&height===oh)return;
      // A browser/display which refuses resizing must not create a feedback loop.
      if(signature===lastAttempt)return;lastAttempt=signature;
      try{window.resizeTo(width,height);}catch(_){/* The minimum canvas/resize hint remains usable. */}
    }
    function schedule(){if(scope.closed||frame!==null||!standalone)return;frame=window.requestAnimationFrame(check);}
    scope.listen(window,'resize',schedule);scope.listen(document,'visibilitychange',schedule);
    scope.own(()=>{if(frame!==null)window.cancelAnimationFrame(frame);frame=null;});schedule();
    return Object.freeze({standalone,minimum,check:schedule});
  }
  return Object.freeze({minimum,mount});
});
