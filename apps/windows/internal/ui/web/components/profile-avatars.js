(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./primitives.js'),require('../framework/lifecycle/scope.js').Scope);else root.NearMitraUIProfileAvatars=factory(root.NearMitraUIComponents,root.NearMitraUIScope.Scope);})(globalThis,(C,Scope)=>{
  'use strict';
  // Source-owned Unicode choices use the existing profile emoji field. They are
  // presentation data, never paths, executable icon contributions or identity.
  const CATALOG=Object.freeze([
    ['laptop','Laptop',0x1f4bb],['desktop','Desktop',0x1f5a5],['phone','Mobile phone',0x1f4f1],['rocket','Rocket',0x1f680],
    ['diamond','Diamond',0x1f48e],['target','Target',0x1f3af],['robot','Robot',0x1f916],['satellite','Satellite',0x1f6f0],
    ['antenna','Satellite antenna',0x1f4e1],['camera','Camera',0x1f4f7],['video','Video camera',0x1f4f9],['headphones','Headphones',0x1f3a7],
    ['microphone','Microphone',0x1f3a4],['speaker','Speaker',0x1f50a],['battery','Battery',0x1f50b],['plug','Electric plug',0x1f50c],
    ['bulb','Light bulb',0x1f4a1],['compass','Compass',0x1f9ed],['gear','Gear',0x2699],['tools','Tools',0x1f6e0],
    ['shield','Shield',0x1f6e1],['key','Key',0x1f511],['lock','Lock',0x1f512],['puzzle','Puzzle',0x1f9e9],
    ['globe','Globe',0x1f30d],['moon','Moon',0x1f319],['sun','Sun',0x2600],['star','Star',0x2b50],
    ['sparkles','Sparkles',0x2728],['comet','Comet',0x2604],['fire','Fire',0x1f525],['rainbow','Rainbow',0x1f308],
    ['seedling','Seedling',0x1f331],['tree','Tree',0x1f333],['cactus','Cactus',0x1f335],['clover','Clover',0x1f340],
    ['flower','Flower',0x1f33b],['leaf','Leaf',0x1f343],['mushroom','Mushroom',0x1f344],['mountain','Mountain',0x1f3d4],
    ['fox','Fox',0x1f98a],['lion','Lion',0x1f981],['tiger','Tiger',0x1f42f],['eagle','Eagle',0x1f985],
    ['owl','Owl',0x1f989],['panda','Panda',0x1f43c],['koala','Koala',0x1f428],['whale','Whale',0x1f40b],
    ['dolphin','Dolphin',0x1f42c],['butterfly','Butterfly',0x1f98b],['bee','Honeybee',0x1f41d],['turtle','Turtle',0x1f422],
    ['dragon','Dragon',0x1f409],['unicorn','Unicorn',0x1f984],['crown','Crown',0x1f451],['trophy','Trophy',0x1f3c6],
    ['medal','Medal',0x1f3c5],['game','Game controller',0x1f3ae],['palette','Artist palette',0x1f3a8],['music','Music',0x1f3b5],
    ['book','Book',0x1f4d6],['plane','Airplane',0x2708],['bike','Bicycle',0x1f6b2],['car','Car',0x1f697]
  ].map(([id,label,code])=>Object.freeze({id,label,symbol:String.fromCodePoint(code)})));
  function mount(document,{name='',value='',onChange=()=>{},parentScope}={}){
    if(typeof onChange!=='function')throw TypeError('Avatar draft callback required');
    const scope=new Scope(),element=C.element(document,'section','nm-profile-avatars'),preview=C.element(document,'div','nm-profile-avatar-preview'),glyph=C.element(document,'span','nm-profile-avatar-preview-symbol'),copy=C.element(document,'div'),caption=C.element(document,'strong','nm-profile-avatar-preview-name'),hint=C.element(document,'span','nm-profile-avatar-hint','Choose a preset or enter a custom emoji.'),grid=C.element(document,'div','nm-profile-avatar-grid');
    let current='',currentName='',index=0;const buttons=[];glyph.setAttribute('aria-hidden','true');copy.append(caption,hint);preview.append(glyph,copy);grid.setAttribute('role','radiogroup');grid.setAttribute('aria-label','Preset profile avatars');element.append(preview,grid);parentScope?.own(()=>scope.dispose());scope.own(()=>{current=currentName='';glyph.textContent=caption.textContent='';element.remove();});
    function render(){const selected=CATALOG.findIndex(entry=>entry.symbol===current);if(selected>=0)index=selected;glyph.textContent=current||'PC';caption.textContent=currentName||'Your device';for(const [i,button]of buttons.entries()){const active=i===selected;button.setAttribute('aria-checked',String(active));button.setAttribute('aria-pressed',String(active));button.tabIndex=i===index?0:-1;}preview.setAttribute('aria-label','Profile preview');}
    function choose(next,focus=false){if(scope.closed)return;index=next;current=CATALOG[index].symbol;render();if(focus){buttons[index].focus();buttons[index].scrollIntoView?.({block:'nearest',inline:'nearest'});}onChange(current);}
    for(const [i,entry]of CATALOG.entries()){const button=C.button(document,entry.label+' avatar',scope,()=>choose(i));button.classList.add('nm-profile-avatar-choice');button.dataset.profileAvatar=entry.id;button.textContent=entry.symbol;button.title=entry.label;button.setAttribute('aria-label',entry.label+' avatar');button.setAttribute('role','radio');grid.append(button);buttons.push(button);}
    scope.listen(grid,'keydown',event=>{if(!['ArrowLeft','ArrowRight','ArrowUp','ArrowDown','Home','End'].includes(event.key))return;const focused=buttons.indexOf(document.activeElement);if(focused<0)return;event.preventDefault();const next=event.key==='Home'?0:event.key==='End'?buttons.length-1:(focused+({'ArrowLeft':-1,'ArrowRight':1,'ArrowUp':-8,'ArrowDown':8}[event.key])+buttons.length)%buttons.length;choose(next,true);});
    function update(input={}){if(scope.closed)return false;if(typeof input.name==='string')currentName=input.name.slice(0,512);if(typeof input.value==='string')current=input.value.slice(0,128);render();return true;}
    update({name,value});return Object.freeze({element,update,getValue:()=>current,dispose:()=>scope.dispose()});
  }
  return Object.freeze({CATALOG,mount});
});
