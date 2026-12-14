const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/app.js','utf8');

// Run the shipped controller without DOMContentLoaded, timers, media or network.
// The table double exposes the newly rendered buttons; it never evaluates HTML.
function fixture({missing=false,realAction=false,responseOK=true}={}){
 const calls=[],requests=[],toasts=[],effects=[];
 let markup='',buttons=[];
 const table={
  get innerHTML(){return markup;},
  set innerHTML(value){
   markup=String(value);
   buttons=Array.from(markup.matchAll(/<button\b[^>]*\bdata-ai-peer-permission(?:\s|=|>)/g),()=>({onclick:null}));
  },
  querySelectorAll(selector){assert.equal(selector,'button[data-ai-peer-permission]');return buttons;}
 };
 class InertProvider{}
 const ctx=vm.createContext({
  console,NearMitraCall:InertProvider,NearMitraAudioCapture:InertProvider,
  NearMitraChat:require('./chat-routing.js'),
  localStorage:{getItem:()=>null,setItem(){}},
  document:{addEventListener(){},getElementById:id=>id==='aiPeersTableBody'&&!missing?table:null,querySelectorAll:()=>[]},
  window:{addEventListener(){}},performance:{now:()=>0},
  setTimeout:()=>0,clearTimeout(){},setInterval:()=>0,clearInterval(){},
  navigator:{mediaDevices:{getUserMedia(){throw Error('fixture must not activate media');}}},
  captureToggle:(id,allow)=>calls.push({id,allow}),captureToast:text=>toasts.push(text),
  captureEffect:value=>effects.push(value),
  fetch:async(url,options)=>{
   assert.ok(realAction,'rendering must not issue a request');
   requests.push({url,method:options.method,headers:JSON.parse(JSON.stringify(options.headers)),body:JSON.parse(options.body)});
   return {ok:responseOK,json:async()=>({})};
  }
 });
 vm.runInContext(source,ctx,{filename:'app.js'});
 vm.runInContext("showToast=captureToast;loadAIAnalytics=()=>captureEffect('analytics refresh');nearbyAIKey=()=>'';",ctx);
 if(!realAction)vm.runInContext('togglePeerAIPermission=captureToggle;',ctx);
 return {
  ctx,calls,requests,toasts,effects,table,
  get markup(){return markup;},get buttons(){return buttons;},
  render(peers){ctx.fixturePeers=peers;vm.runInContext('renderAIPeersTable(fixturePeers)',ctx);}
 };
}

test('claimed peer identity never enters executable markup and clicks retain exact values',async()=>{
 const f=fixture();
 const poison="claimed');window.unwantedEffect=true;//\"<img src=x onerror=unwantedEffect()>";
 f.render([{id:poison,ip:'192.0.2.20',name:'Unverified candidate',allowed:false}]);
 assert.doesNotMatch(f.markup,/\bonclick\s*=/i,'peer actions must not be inline code');
 assert.ok(!f.markup.includes(poison),'claimed ID is data captured by the button, never markup');
 assert.equal(f.buttons.length,1);
 assert.equal(typeof f.buttons[0].onclick,'function');
 assert.deepEqual(f.calls,[]);
 assert.deepEqual(f.requests,[]);
 await f.buttons[0].onclick();
 assert.deepEqual(f.calls,[{id:poison,allow:true}]);
 assert.equal(vm.runInContext('window.unwantedEffect',f.ctx),undefined);
});

test('normal allow and revoke buttons preserve labels, classes, fallback identity and escaped text',async()=>{
 const f=fixture();
 f.render([
  {id:'allowed-peer',ip:'192.0.2.21',name:'<img src=x onerror=fail()> "name" & data',last_active:'<svg onload=fail()>',allowed:true},
  {id:'',ip:'192.0.2.22',name:'Second',allowed:false}
 ]);
 assert.equal(f.buttons.length,2);
 assert.match(f.markup,/badge-emerald/);assert.match(f.markup,/btn-secondary/);assert.match(f.markup,/Revoke/);
 assert.match(f.markup,/badge-danger/);assert.match(f.markup,/btn-primary/);assert.match(f.markup,/Allow/);
 assert.match(f.markup,/&lt;img src=x onerror=fail\(\)&gt; &quot;name&quot; &amp; data/);
 assert.match(f.markup,/&lt;svg onload=fail\(\)&gt;/);
 assert.doesNotMatch(f.markup,/<img\b|<svg\b/i);
 await f.buttons[0].onclick();await f.buttons[1].onclick();
 assert.deepEqual(f.calls,[{id:'allowed-peer',allow:false},{id:'192.0.2.22',allow:true}]);
 assert.deepEqual(f.requests,[]);
});

test('rerender captures the latest selection once without adding duplicate listeners or reads',async()=>{
 const f=fixture();
 const peer={id:'first-peer',ip:'192.0.2.23',name:'Same name',allowed:false};
 f.render([peer]);
 const previous=f.buttons[0];
 peer.id='mutated-before-next-render';peer.allowed=true;
 // The currently displayed row retains its exact rendered selection.
 await previous.onclick();
 assert.deepEqual(f.calls,[{id:'first-peer',allow:true}]);
 f.render([{id:'second-peer',ip:'192.0.2.24',name:'Same name',allowed:true}]);
 const current=f.buttons[0];
 assert.notEqual(current,previous);
 assert.equal(f.calls.length,1,'render must not trigger an action');
 await current.onclick();
 assert.deepEqual(f.calls,[{id:'first-peer',allow:true},{id:'second-peer',allow:false}]);
 assert.deepEqual(f.requests,[]);
});

test('empty and absent tables remain side effect free',()=>{
 const empty=fixture();empty.render([]);
 assert.match(empty.markup,/No mesh peers currently connected/);
 assert.match(empty.markup,/colspan="5"/);
 assert.deepEqual(empty.buttons,[]);assert.deepEqual(empty.calls,[]);assert.deepEqual(empty.requests,[]);
 const missing=fixture({missing:true});
 assert.doesNotThrow(()=>missing.render([{id:'unused',ip:'192.0.2.25',allowed:false}]));
 assert.deepEqual(missing.calls,[]);assert.deepEqual(missing.requests,[]);
});

test('bound click uses the existing settings save path once and failed save retains its error behavior',async()=>{
 const poison="quoted'peer\"<data>";
 for(const responseOK of [true,false]){
  const f=fixture({realAction:true,responseOK});
  f.render([{id:poison,ip:'192.0.2.26',name:'Selected peer',allowed:true}]);
  assert.equal(f.requests.length,0);
  assert.equal(f.buttons.length,1);
  await f.buttons[0].onclick();
  assert.deepEqual(f.requests,[{
   url:'/api/ai/peer-permission',method:'POST',headers:{'Content-Type':'application/json'},body:{peer_id:poison,allow:false}
  }]);
  if(responseOK){
   assert.deepEqual(f.effects,['analytics refresh']);
   assert.deepEqual(f.toasts,['AI Access Revoked for peer']);
  }else{
   assert.deepEqual(f.effects,[]);
   assert.equal(f.toasts.length,1);
   assert.match(f.toasts[0],/Could not confirm settings were saved/);
  }
 }
});
