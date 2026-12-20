(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('../framework/schema/contracts.js'));else root.NearMitraHomeNavigation=factory(root.NearMitraUISchema);})(globalThis,S=>{
  'use strict';
  const KEY='nearmitra.ui.home.navigation.v1',TTL=30000;
  const pages=Object.freeze({devices:'radar',chat:'chat',camera:'cctv',audio:'voice',resources:'iot',extensions:'extensions',protocols:'iot',mcp:'agents',workspace:'iot',ai:'ai',sessions:'voice',tasks:'iot',rules:'iot',health:'iot',security:'settings',logs:'logs',settings:'settings',notifications:'settings'});
  const focuses=Object.freeze({chat:'.chat-input-text',files:'[onclick="openAttachModal()"]',camera:'#cctvPeerSelect',snapshot:'[onclick="captureCctvSnapshot()"]',record:'[onclick="toggleCctvRecording()"]',recordings:'[onclick="openRecordingsFolder()"]','camera-settings':'#cctvPeerSelect',screen:'#btnCallScreen','phone-mic':'#wirelessAudioReceive','pc-audio':'#wirelessAudioConnect',call:'#audioPeerSelect','video-call':'[onclick="startSelectedAudioAction(\'video_call\')"]','local-mic':'#btnTestLocalMic','audio-output':'#wirelessOutputDevice','audio-workflow':'#audioActivityWorkflowEnabled','audio-settings':'#pcAudioSource','call-history':'#pillRecentsCalls','call-mute':'#btnCallMute','call-camera':'#btnCallCam','call-speaker':'#btnCallSpeaker','call-end':'[onclick="endVoiceCall()"]',nfc:'#nfcStatusBadge',hardware:'#chipNfcStatus',resources:'#resourceWorkspaceRoot',permissions:'#tab-settings',logs:'#tab-logs'});
  function validate(input,now=Date.now()){
    const v=S.data(input);if(!v||v.version!==1||!Object.hasOwn(pages,v.page)||!Number.isFinite(v.at)||now-v.at<0||now-v.at>TTL||Object.keys(v).some(k=>!['version','page','focus','selection','at'].includes(k)))throw TypeError('Invalid Home navigation');
    if(v.focus!==null&&!Object.hasOwn(focuses,v.focus))throw TypeError('Invalid Home focus');
    if(v.selection!==null){const p=v.selection;if(!p||!['nearby','wan'].includes(p.kind)||!['id','ip','name','kind'].every(k=>typeof p[k]==='string'&&p[k].length<=256)||!p.id||Object.keys(p).some(k=>!['id','ip','name','kind'].includes(k)))throw TypeError('Invalid Home selection');}
    return v;
  }
  function open({page,focus=null,selection=null},{storage,location,now=Date.now}={}){
    const intent=validate({version:1,page,focus,selection,at:now()},now());storage.setItem(KEY,JSON.stringify(intent));location.assign('index.html?from_home=1');
  }
  // One visible old-controller handoff. Stored navigation is advisory and cannot
  // authorize a send/capture/read, restore a token, or name executable code.
  function applyPending({storage,now=Date.now,ready=false,peers=[],wanPeers=[],selectPeer,selectWanPeer,navigate,selectMediaTarget=()=>{},focus=()=>{},notify=()=>{}}){
    let value;try{const raw=storage.getItem(KEY);if(!raw)return false;value=validate(raw,now());}catch(_){try{storage.removeItem(KEY);}catch(_){}return false;}
    if(value.selection&&!ready)return false;
    const restoreWAN=value.selection?.kind==='wan'&&value.page==='chat';
    if(restoreWAN&&!Array.isArray(wanPeers))return false;
    storage.removeItem(KEY);
    const p=value.selection;let mediaTarget=null;
    if(p&&(p.kind==='nearby'||restoreWAN)){const current=(p.kind==='wan'?wanPeers:peers).find(item=>item&&item.id===p.id&&(p.kind==='wan'||item.ip===p.ip));if(current){if(p.kind==='wan')selectWanPeer(current.id,current.name,current.avatar_emoji,current.platform);else{selectPeer(current.id);if(current.is_online===true)mediaTarget=Object.freeze({id:p.id,ip:p.ip});}}else notify('The selected device changed or disconnected. Select the target again before continuing.');}
    navigate(value.page==='audio'&&value.focus==='call-history'?'recents':pages[value.page]);
    // The existing screen has now populated its selector. This optional port
    // receives only an exact, reported-online Nearby target or null. It
    // selects presentation data; it cannot authorize or start media.
    if(value.page==='camera'||value.page==='audio')selectMediaTarget(Object.freeze({page:value.page,target:mediaTarget}));
    if(value.focus)focus(focuses[value.focus]);return true;
  }
  function mountReturn(document,{storage,location,isBusy=()=>false,notify=()=>{}}){
    let wanted=false;try{wanted=!!storage.getItem(KEY)||new URLSearchParams(location.search).get('from_home')==='1';}catch(_){}if(!wanted)return null;
    const button=document.createElement('a');button.href='p8.html';button.textContent='Back to dynamic Home';button.setAttribute('aria-label','Back to dynamic Home');button.style.cssText='position:fixed;right:16px;top:42px;z-index:1000;padding:7px 12px;background:#08291f;color:#d6ffe9;border:1px solid #00bf82;border-radius:6px;font:13px Segoe UI;text-decoration:none';button.addEventListener('click',event=>{if(isBusy()){event.preventDefault();notify('Stop the active call or media stream before returning to Home.');}});document.body.append(button);return button;
  }
  return Object.freeze({KEY,pages,focuses,validate,open,applyPending,mountReturn});
});
