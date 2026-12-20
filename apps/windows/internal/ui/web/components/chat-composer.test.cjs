'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),Composer=require('./chat-composer.js'),{Scope}=require('../framework/lifecycle/scope.js'),{document,event}=require('./test-dom.cjs');
const click=node=>node.dispatchEvent(event('click')),button=(node,label)=>node.querySelectorAll('button').find(node=>(node.getAttribute('aria-label')||node.textContent)===label),tick=()=>new Promise(resolve=>setImmediate(resolve));
function fixture(extra={}){const d=document(),scope=new Scope(),calls=[],drafts=[],files=[],drops=[];let model={connected:true,selectedId:'conversation-1',selected:{name:'Alpha'},composer:{draft:'',enabled:true,pending:false}};const view=Composer.mount(d,scope,{getModel:()=>model,run:async(id,input)=>{calls.push({id,input});return {status:'ok'};},onDraft:value=>{drafts.push(value);model={...model,composer:{...model.composer,draft:value}};},onFiles:value=>files.push(value),onDrop:value=>drops.push(value),...extra});d.body.append(view.node);view.update(model);return {d,scope,view,calls,drafts,files,drops,update(value){model=value;view.update(model);},get model(){return model;}};}

test('one edit measures the composer once and unchanged publications never force its height layout',()=>{
 let h,reads=0;h=fixture({onDraft:value=>h.update({...h.model,composer:{...h.model.composer,draft:value}})});const input=h.view.input;Object.defineProperty(input,'scrollHeight',{configurable:true,get(){reads++;return 60;}});input.value='a new draft';input.dispatchEvent(event('input'));assert.equal(reads,1,'input plus synchronous controller publication shares one measurement');assert.equal(input.style.height,'60px');for(let i=0;i<30;i++)h.update({...h.model});assert.equal(reads,1,'unchanged background publications need no input geometry');assert.equal(h.calls.length,0);h.scope.dispose();
});

test('composer responds to width and font readiness without retained observers or late disposed layout work',async()=>{
 const d=document(),scope=new Scope();let resize,resizeEvent,resolveFonts,observed=null,disconnected=0,reads=0,measured=90;d.defaultView=new EventTarget();d.defaultView.ResizeObserver=class{constructor(callback){resize=callback;}observe(node){observed=node;}disconnect(){disconnected++;}};d.fonts={ready:new Promise(resolve=>{resolveFonts=resolve;})};const model={connected:true,selectedId:'conversation-1',selected:{name:'Alpha'},composer:{draft:'a wrapped draft',enabled:true,pending:false}},view=Composer.mount(d,scope,{getModel:()=>model,run:async()=>({status:'ok'})});d.body.append(view.node);Object.defineProperty(view.input,'scrollHeight',{configurable:true,get(){reads++;return measured;}});view.update(model);assert.equal(view.input.style.height,'78px');assert.equal(observed,view.input);measured=55;resize([{target:view.input,contentRect:{width:200}}]);assert.equal(view.input.style.height,'55px');const count=reads;resize([{target:view.input,contentRect:{width:200}}]);assert.equal(reads,count,'height-only observer delivery cannot create a resize loop');measured=64;resolveFonts();await tick();assert.equal(view.input.style.height,'64px');scope.dispose();assert.equal(disconnected,1);const retiredReads=reads;resize([{target:view.input,contentRect:{width:100}}]);d.defaultView.dispatchEvent(event('resize'));await tick();assert.equal(reads,retiredReads,'disposed view performs no late font/resize geometry work');
});

test('one attachment menu selects files, media or audio through the same multiple-file input without capture',()=>{
 const h=fixture(),root=h.view.node,input=root.querySelector('.nm-chat-upload-input');assert.equal(root.querySelectorAll('input').length,1);assert.equal(input.multiple,true);assert.equal(input.hidden,true);assert.equal(h.calls.length,0);for(const [label,accept]of [['Files',''],['Photos and videos','image/*,video/*'],['Audio files','audio/*']]){click(button(root,'Add attachment'));assert.equal(root.querySelector('.nm-chat-attachment-menu').hidden,false);click(button(root,label));assert.equal(input.accept,accept);assert.equal(root.querySelector('.nm-chat-attachment-menu').hidden,true);}const chosen=[{name:'one.wav'},{name:'two.wav'}];input.files=chosen;input.dispatchEvent(event('change'));assert.deepEqual(h.files,[chosen]);assert.equal(input.value,'');assert.equal(root.querySelector('.nm-chat-audio-input')===null,true);h.scope.dispose();
});

test('folder chooser is a distinct explicit menu intent and no data is sent on menu open',()=>{
 let folders=0;const h=fixture({onFolder:()=>folders++});click(button(h.view.node,'Add attachment'));assert.equal(folders,0);click(button(h.view.node,'Folder'));assert.equal(folders,1);assert.equal(h.calls.length,0);assert.equal(h.files.length,0);h.scope.dispose();
});

test('composer starts one line and clamps to three lines while retaining text and vertical-only overflow',()=>{
 const h=fixture(),input=h.view.input;assert.equal(input.rows,1);assert.equal(input.style.height,'38px');input.scrollHeight=60;input.value='one\ntwo';input.dispatchEvent(event('input'));assert.equal(input.style.height,'60px');assert.equal(input.style.overflowY,'hidden');input.scrollHeight=220;input.value='one\ntwo\nthree\nfour';input.dispatchEvent(event('input'));assert.equal(input.style.height,'78px');assert.equal(input.style.overflowY,'auto');assert.equal(h.drafts.at(-1),input.value);input.value='';input.scrollHeight=38;input.dispatchEvent(event('input'));assert.equal(input.style.height,'38px');h.scope.dispose();
});

test('emoji resides inside input field and insertion preserves caret position and existing draft',()=>{
 const h=fixture(),input=h.view.input,emoji=button(h.view.node,'Insert emoji');assert.equal(emoji.parentNode===input.parentNode,true);input.value='ab';input.selectionStart=1;input.selectionEnd=1;input.setSelectionRange=(start,end)=>{input.selectionStart=start;input.selectionEnd=end;};click(emoji);click(h.view.node.querySelector('.nm-chat-emoji-panel').querySelector('button'));assert.equal(input.value,'a\u{1f642}b');assert.equal(input.selectionStart,3);assert.equal(h.drafts.at(-1),input.value);h.scope.dispose();
});

test('Enter sends once, Shift Enter and IME do not send; accepted result clears only the captured draft',async()=>{
 const h=fixture();h.update({...h.model,composer:{...h.model.composer,draft:'hello'}});const input=h.view.input;input.dispatchEvent(event('keydown',{key:'Enter',shiftKey:true}));input.dispatchEvent(event('keydown',{key:'Enter',isComposing:true}));assert.equal(h.calls.length,0);input.dispatchEvent(event('keydown',{key:'Enter'}));await tick();assert.deepEqual(h.calls,[{id:'ui.chat.send',input:{text:'hello',conversationId:'conversation-1'}}]);assert.equal(input.value,'');assert.equal(h.drafts.at(-1),'');assert.equal(h.view.send.disabled,true);h.scope.dispose();
});

test('late accepted send cannot clear a changed target draft; disposal suppresses completion',async()=>{
 for(const dispose of [false,true]){let resolve;const held=new Promise(done=>resolve=done),h=fixture({run:()=>held});h.update({...h.model,composer:{...h.model.composer,draft:'old'}});click(h.view.send);if(dispose)h.scope.dispose();else h.update({...h.model,selectedId:'conversation-2',selected:{name:'Beta'},composer:{draft:'new target draft',enabled:true,pending:false}});resolve({status:'ok'});await tick();assert.equal(h.drafts.includes(''),false);if(!dispose)assert.equal(h.view.input.value,'new target draft');h.scope.dispose();}
});

test('drop passes browser transfer entries synchronously to its retained collector port and is inert when disabled/disposed',()=>{
 const h=fixture(),transfer={items:[{kind:'file'}],files:[]},drop=event('drop',{dataTransfer:transfer});h.view.node.dispatchEvent(drop);assert.equal(drop.defaultPrevented,true);assert.equal(h.drops[0]===transfer,true);h.update({...h.model,connected:false});h.view.node.dispatchEvent(event('drop',{dataTransfer:transfer}));assert.equal(h.drops.length,1);h.scope.dispose();h.view.node.dispatchEvent(event('drop',{dataTransfer:transfer}));assert.equal(h.drops.length,1);
});

test('menus support keyboard escape and outside dismissal without a duplicate toolbar',()=>{
 const h=fixture(),root=h.view.node,attach=button(root,'Add attachment');click(attach);assert.equal(attach.getAttribute('aria-expanded'),'true');root.dispatchEvent(event('keydown',{key:'Escape'}));assert.equal(root.querySelector('.nm-chat-attachment-menu').hidden,true);assert.equal(attach.getAttribute('aria-expanded'),'false');click(attach);h.d.dispatchEvent(event('pointerdown',{target:h.d.body}));assert.equal(root.querySelector('.nm-chat-attachment-menu').hidden,true);assert.equal(root.querySelectorAll('.nm-chat-send').length,1);h.scope.dispose();
});
