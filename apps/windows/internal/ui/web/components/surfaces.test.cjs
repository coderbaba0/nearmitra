'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const {media,text,textState}=require('./surfaces.js'),{document}=require('./test-dom.cjs'),{Scope}=require('../framework/lifecycle/scope.js');

test('media frame mounts as a placeholder and borrows/restores only an existing controller display',()=>{
  const d=document(),scope=new Scope(),original=d.createElement('div'),video=d.createElement('video'),after=d.createElement('span');original.append(video,after);d.body.append(original);
  let touched=0;for(const property of ['src','srcObject'])Object.defineProperty(video,property,{get(){touched++;throw Error('Controller only');},set(){touched++;throw Error('Controller only');}});
  for(const method of ['play','pause','load'])video[method]=()=>{touched++;throw Error('Controller only');};
  const frame=media(d,{label:'Media'},scope);d.body.append(frame.element);assert.equal(frame.getAttached(),null);assert.equal(frame.element.querySelector('video'),null);
  assert.throws(()=>frame.attach(d.createElement('iframe')),TypeError);assert.throws(()=>frame.attach(document().createElement('video')),TypeError);
  frame.attach(video);assert.equal(frame.getAttached(),video);assert.equal(frame.element.querySelector('video'),video);assert.equal(touched,0);
  assert.equal(frame.detach(),video);assert.deepEqual(original.children,[video,after]);assert.equal(touched,0);
  frame.attach(video);scope.dispose();assert.deepEqual(original.children,[video,after]);assert.equal(frame.element.isConnected,false);assert.equal(touched,0);assert.equal(frame.attach(video),false);
});

test('media disposal never seizes a node handed to a newer owner or stops detached controller data',()=>{
  const d=document(),frame=media(d),video=d.createElement('video'),newOwner=d.createElement('div');d.body.append(frame.element,newOwner);frame.attach(video);newOwner.append(video);frame.dispose();assert.equal(video.parentNode,newOwner);
  const second=media(d),audio=d.createElement('audio');d.body.append(second.element);second.attach(audio);assert.equal(second.detach(),audio);assert.equal(audio.parentNode,null);second.dispose();
});

test('terminal and AI frames bound inert selectable text with distinct unknown/empty states',()=>{
  assert.equal(textState(null).state,'unknown');assert.equal(textState('').state,'empty');assert.throws(()=>textState({toString(){throw Error('Do not execute');}}),TypeError);
  const d=document(),scope=new Scope(),frame=text(d,{kind:'ai',label:'Result',value:'<script>execute()</script> https://example.invalid',maxChars:128},scope);d.body.append(frame.element);
  assert.equal(frame.element.querySelector('script'),null);assert.equal(frame.element.querySelector('a'),null);assert.match(frame.element.querySelector('pre').textContent,/<script>/);assert.equal(frame.element.querySelector('pre').tabIndex,0);assert.equal(frame.element.querySelector('pre').getAttribute('aria-live'),'off');
  frame.setText('x'.repeat(1000));assert.equal(frame.element.querySelector('pre').textContent.length,128);assert.match(frame.element.textContent,/Partial text/);assert.throws(()=>frame.setText({}),TypeError);assert.equal(frame.getState(),'active');
  frame.setText('');assert.equal(frame.getState(),'empty');frame.setText(undefined);assert.equal(frame.getState(),'unknown');scope.dispose();assert.equal(frame.setText('late'),false);assert.equal(frame.element.isConnected,false);
});
