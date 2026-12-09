const {test}=require('node:test'),assert=require('node:assert/strict'),vm=require('node:vm'),fs=require('node:fs');
const warning='Saved chat history is unavailable. Existing messages have been kept; restore the history file and restart NearMitra.';
const clearFailure='Chat history could not be cleared. Existing messages have been kept.';
function browser(fetcher=async()=>new Response('{}')){
 const calls=[],toasts=[],writes=[],nodes={chatInput:{value:'keep draft'}};
 const ctx={console,NearMitraChat:require('./chat-routing.js'),NearMitraCall:require('./nearby-call.js'),NearMitraAudioCapture:require('./audio-capture.js'),
 localStorage:{getItem:()=>null,setItem:(key,value)=>writes.push({key,value})},document:{addEventListener(){},getElementById:id=>nodes[id]||null,querySelectorAll:()=>[],visibilityState:'hidden'},window:{addEventListener(){}},performance:{now:()=>0},
 setInterval:()=>0,clearInterval(){},setTimeout,clearTimeout,Blob,FormData,File,ArrayBuffer,Uint8Array,URL,crypto:require('node:crypto').webcrypto,confirm:()=>true,
 fetch:async(url,options)=>{calls.push({url,options});return fetcher(url,options)},captureToast:message=>toasts.push(message)};
 vm.createContext(ctx);vm.runInContext(fs.readFileSync(__dirname+'/app.js','utf8'),ctx);
 vm.runInContext(`actualRenderChatMessages=renderChatMessages;showToast=captureToast;renderChatMessages=()=>{};updateDetailViewForPeer=()=>{};renderWirelessAudio=()=>{};renderPeerTyping=()=>{};syncIncomingIndicators=()=>{};updateChatReplyPreview=()=>{};handleUserTyping=()=>{};
 appState.peers=[{id:'a',ip:'192.0.2.1',is_online:true}];appState.activePeer=appState.peers[0];appState.messages=[{id:'old',peer_id:'a',text:'keep message',mine:true,status:'Sent'},{id:'other',peer_id:'b',text:'keep other'}];`,ctx);
 return {ctx,calls,toasts,writes,nodes,run:code=>vm.runInContext(code,ctx),messages:()=>JSON.parse(vm.runInContext('JSON.stringify(appState.messages)',ctx))};
}
test('history failure from actual state refresh warns once, keeps messages, and still updates other state',()=>{
 const e=browser(),before=e.messages();
 e.ctx.packet={chat_history_error:'untrusted server detail',chat_messages:[],peers:[{id:'new',ip:'192.0.2.2'}]};
 e.run('updateUIFromState(packet);updateUIFromState(packet)');
 assert.deepEqual(e.messages(),before);assert.deepEqual(e.toasts,[warning]);assert.equal(e.run('appState.peers[0].id'),'new');assert.equal(e.run('appState.chatStorageError'),true);
 assert.equal(e.writes.filter(item=>item.key==='nearmitra_persisted_chat').length,0);
 e.ctx.packet={};e.run('updateUIFromState(packet)');assert.equal(e.run('appState.chatStorageError'),true);
 e.ctx.packet={chat_messages:[]};e.run('updateUIFromState(packet)');assert.equal(e.run('appState.chatStorageError'),false);
 e.ctx.packet={chat_history_error:'still unavailable',chat_messages:[]};e.run('updateUIFromState(packet)');assert.deepEqual(e.toasts,[warning,warning]);
});
for(const fail of ['HTTP','transport'])test('clear '+fail+' failure keeps browser rows and localStorage',async()=>{
 const e=browser(async()=>{if(fail==='transport')throw Error('private transport');return new Response('private raw body',{status:500})}),before=e.messages();
 await e.run('clearActivePeerChat()');assert.deepEqual(e.messages(),before);assert.deepEqual(e.toasts,[clearFailure]);
 assert.equal(e.calls.length,1);assert.equal(e.writes.filter(item=>item.key==='nearmitra_persisted_chat').length,0);
});
test('clear waits for successful backend completion before deleting only selected conversation',async()=>{
 let finish;const pending=new Promise(resolve=>finish=resolve),e=browser(()=>pending),before=e.messages();
 const clear=e.run('clearActivePeerChat()');await Promise.resolve();assert.deepEqual(e.messages(),before);assert.equal(e.toasts.length,0);
 finish(new Response('{}'));await clear;assert.deepEqual(e.messages().map(m=>m.id),['other']);assert.equal(e.toasts.length,1);assert.match(e.toasts[0],/cleaned/);
});
test('known history failure blocks chat actions and periodic outbox without network or composer loss',async()=>{
 const e=browser();e.run('appState.chatStorageError=true');const before=e.messages();
 for(const action of ["sendChatMessage()","toggleMessageReaction('old','x')",'clearActivePeerChat()',"triggerSendFile('file')",'triggerSendFolder()',"uploadDroppedFileToPeer(new File(['x'],'fixture.txt'),'192.0.2.1','a')",'flushChatOutbox()'])await e.run(action);
 assert.equal(e.calls.length,0);assert.equal(e.nodes.chatInput.value,'keep draft');assert.deepEqual(e.messages(),before);
 assert.ok(e.toasts.length>0);assert.ok(e.toasts.every(message=>message===warning));
});

test('WAN text saves Sending before channel acquisition and uses exactly one final save',async()=>{
 const order=[],e=browser(async(url,options)=>{order.push('save '+JSON.parse(options.body).status);return new Response('{}')});
 e.ctx.trace=value=>order.push(value);e.ctx.channel={send(){throw Error('unstubbed send')}};
 e.run("ensureWanChannel=async()=>{trace('channel');return channel};sendConfirmedWan=async()=>trace('send');");
 await e.run("sendWanChatMessage('a','hello','known-id')");
 assert.deepEqual(order,['save Sending','channel','send','save Sent']);assert.equal(e.calls.length,2);
 assert.equal(JSON.parse(e.calls[0].options.body).id,'known-id');assert.equal(JSON.parse(e.calls[0].options.body).is_wan,true);
});
test('WAN text initial save failure sends nothing and final failure reports uncertainty',async()=>{
 for(const final of [false,true]){
  let saves=0,sends=0,channels=0;const e=browser(async()=>new Response('{}',{status:++saves===(final?2:1)?500:200}));
  e.ctx.getChannel=async()=>{channels++;return {}};e.ctx.send=async()=>sends++;
  e.run('ensureWanChannel=getChannel;sendConfirmedWan=send');
  await assert.rejects(e.run("sendWanChatMessage('a','hello','known-id')"),error=>final?error.deliveryUncertain===true:!error.deliveryUncertain);
  assert.equal(channels,final?1:0);assert.equal(sends,final?1:0);assert.equal(saves,final?2:1);
 }
});
test('failed local reaction save prevents WAN reaction transmission',async()=>{
 const e=browser(async()=>new Response('private',{status:500}));let sends=0,channels=0;
 e.ctx.getChannel=async()=>{channels++;return {send(){sends++}}};
 e.run("resolveChatRoute=()=>({mode:'wan',id:'a'});ensureWanChannel=getChannel");
 await e.run("toggleMessageReaction('old','x')");assert.equal(channels,0);assert.equal(sends,0);assert.equal(e.messages()[0].local_reaction,undefined);
});

test('LAN storage failure stops WAN fallback and automatic retries',async()=>{
 const e=browser(async()=>new Response('private',{status:500}));let wanSends=0;
 e.ctx.wan=async()=>wanSends++;
 e.run("appState.messages[0].status='Queued';appState.wanState={internet_mode_enabled:true};resolveChatRoute=()=>({mode:'nearby',nearby:{ip:'192.0.2.1'},internet:{id:'wan-a'}});sendWanChatMessage=wan;");
 await e.run('flushChatOutbox();');await e.run('flushChatOutbox();');
 assert.equal(wanSends,0);assert.equal(e.calls.length,1);assert.equal(e.messages()[0].status,'Delivery uncertain');assert.match(e.toasts[0],/could not be confirmed/);
});

test('WAN attachment cache failure precedes channel creation and all sends',async()=>{
 const e=browser(async()=>new Response('private',{status:500}));let channels=0,sends=0;
 e.ctx.getChannel=async()=>{channels++;return {send(){sends++}}};e.run('ensureWanChannel=getChannel');
 const before=e.messages();await e.run("streamFileOverWanInternal(new File(['box'],'box.txt'),'a','Phone')");
 assert.equal(e.calls.length,1);assert.equal(e.calls[0].url,'/api/chat/cache-attachment');assert.equal(channels,0);assert.equal(sends,0);assert.deepEqual(e.messages(),before);
 assert.deepEqual(e.toasts,['Attachment could not be saved. Nothing was sent.']);
});

test('WAN attachment caches once then reuses saved path for final status',async()=>{
 for(const failFinal of [false,true]){
  const order=[];let savedFinal;const e=browser(async(url,options)=>{
   if(url==='/api/chat/cache-attachment'){
    const initial=JSON.parse(options.body.get('message'));assert.equal(initial.status,'Sending');order.push('cache');
    return new Response(JSON.stringify({...initial,file_path:'C:/fixture/box.txt'}));
   }
   const final=JSON.parse(options.body);savedFinal=final;assert.equal(final.status,'Sent');assert.equal(final.attachment.status,'Sent');assert.equal(final.attachment.progress,100);assert.equal(final.file_path,'C:/fixture/box.txt');order.push('final');
   return new Response('{}',{status:failFinal?500:200});
  });
  e.ctx.getChannel=async()=>{order.push('channel');return {readyState:'open',bufferedAmount:0,send:data=>order.push(typeof data==='string'?'meta':'bytes')}};
  e.ctx.confirmEnd=async()=>order.push('end');e.run('ensureWanChannel=getChannel;sendConfirmedWan=confirmEnd;updateFileProgressInUI=()=>{}');
  await e.run("streamFileOverWanInternal(new File(['box'],'box.txt'),'a','Phone')");
  assert.deepEqual(order,['cache','channel','meta','bytes','end','final']);assert.equal(e.calls.length,2);
  const last=e.messages().at(-1);assert.equal(last.status,failFinal?'Delivery uncertain':'Sent');
  assert.equal(e.toasts.some(message=>message.includes('successfully')),!failFinal);
  if(!failFinal){
   e.ctx.packet={chat_messages:[savedFinal]};e.run('updateUIFromState(packet)');
   const stream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.nodes.chatStream=stream;e.run('renderChatMessages=actualRenderChatMessages;syncNearbyAIConversation=()=>{};renderChatMessages()');
   assert.match(stream.innerHTML,/Sent ✓/);assert.ok(!stream.innerHTML.includes('Sending ('));
  }
 }
});

test('incoming WAN text is not Delivered or toasted before successful storage',async()=>{
 for(const saved of [false,true]){
  const e=browser(async()=>new Response('{}',{status:saved?200:500})),acks=[];
  e.ctx.dc={send:data=>acks.push(JSON.parse(data))};e.run("setupWanDataChannel(dc,'a','Phone')");const before=e.messages();
  e.ctx.dc.onmessage({data:JSON.stringify({type:'text',id:'incoming-known',text:'incoming private text'})});
  for(let i=0;i<8;i++)await new Promise(setImmediate);
  assert.equal(acks.at(-1).status,saved?'delivered':'failed');assert.equal(e.calls.length,1);
  if(saved){assert.equal(e.messages().at(-1).status,'Delivered');assert.match(e.toasts[0],/Phone/);}
  else {assert.deepEqual(e.messages(),before);assert.deepEqual(e.toasts,['Incoming message could not be saved. Existing messages have been kept.']);}
 }
});

test('failed repeat WAN text cannot mutate an existing browser row through the validation copy',async()=>{
 const e=browser(async()=>new Response('{}',{status:500})),acks=[];
 e.ctx.dc={send:data=>acks.push(JSON.parse(data))};
 e.run("appState.messages=[{id:'same-id',peer_id:'a',peer_ip:'wan://a',mine:false,text:'keep old',status:'Delivered'}];setupWanDataChannel(dc,'a','Phone')");
 const before=e.messages();e.ctx.dc.onmessage({data:JSON.stringify({type:'text',id:'same-id',text:'replacement'})});
 for(let i=0;i<8;i++)await new Promise(setImmediate);
 assert.deepEqual(e.messages(),before);assert.equal(acks.at(-1).status,'failed');
});

test('actual chat renderer persistently labels unavailable history and retained rows as stale',()=>{
 const e=browser();const stream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.nodes.chatStream=stream;
 e.run('renderChatMessages=actualRenderChatMessages;syncNearbyAIConversation=()=>{}');
 e.ctx.packet={chat_history_error:'<img src=x onerror=private()>',chat_messages:[]};
 e.run('updateUIFromState(packet)');
 assert.match(stream.innerHTML,/role="status"/);assert.match(stream.innerHTML,/history is unavailable/i);assert.match(stream.innerHTML,/last saved copy.*stale/);assert.match(stream.innerHTML,/keep message/);
 assert.ok(!stream.innerHTML.includes('private()'));assert.ok(!stream.innerHTML.includes('No message history'));
 e.run('appState.messages=[];renderChatMessages()');assert.match(stream.innerHTML,/History unavailable/);assert.ok(!stream.innerHTML.includes('No message history'));
 e.ctx.packet={chat_messages:[]};e.run('updateUIFromState(packet)');assert.ok(!stream.innerHTML.includes('history is unavailable'));assert.match(stream.innerHTML,/No message history/);
});

test('actual renderer never draws sent ticks or successful attachment progress for uncertain delivery',()=>{
 const e=browser(),stream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.nodes.chatStream=stream;
 e.run("renderChatMessages=actualRenderChatMessages;syncNearbyAIConversation=()=>{};appState.messages=[{id:'text',peer_id:'a',mine:true,text:'Uncertain text',status:'Delivery uncertain'},{id:'file',peer_id:'a',mine:true,attachment:{name:'box.txt',size:'3 B',progress:100,status:'Delivery uncertain'},status:'Delivery uncertain'}];renderChatMessages()");
 assert.match(stream.innerHTML,/Uncertain text/);assert.match(stream.innerHTML,/box.txt/);assert.match(stream.innerHTML,/Delivery uncertain/);
 assert.ok(!stream.innerHTML.includes('Sent ✓'));assert.ok(!stream.innerHTML.includes('✓✓'));assert.ok(!stream.innerHTML.includes('wan-progress-track'));
 e.run("appState.messages.forEach(message=>{message.status='Sent';if(message.attachment)message.attachment.status='Sent'});renderChatMessages()");
 assert.match(stream.innerHTML,/Sent ✓/);assert.match(stream.innerHTML,/✓✓/);
});

test('delayed healthy Sending snapshot cannot erase newer same-context uncertainty',async()=>{
 let finish;const pending=new Promise(resolve=>finish=resolve),e=browser(()=>pending);
 e.run("fetchWanState=()=>{};appState.messages=[{id:'old',peer_id:'a',mine:true,text:'keep',status:'Sending'}]");
 const polling=e.run('fetchState()');e.run("appState.messages[0].status='Delivery uncertain'");
 finish(new Response(JSON.stringify({chat_messages:[{id:'old',peer_id:'a',mine:true,status:'Sending',file_name:'box.txt',file_path:'C:/fixture/box.txt'},{id:'old',peer_id:'b',mine:true,status:'Sending'}]})));
 await polling;
 assert.equal(e.messages().find(message=>message.peer_id==='a').status,'Delivery uncertain');assert.equal(e.messages().find(message=>message.peer_id==='b').status,'Sending');
 assert.equal(e.messages().find(message=>message.peer_id==='a').file_path,'C:/fixture/box.txt');
 e.ctx.packet={chat_messages:[{id:'old',peer_id:'a',mine:true,status:'Sent'}]};e.run('updateUIFromState(packet)');assert.equal(e.messages().find(message=>message.peer_id==='a').status,'Sent');
});

test('WAN file final outcome updates the current row after a saved Sending poll replaced its object',async()=>{
 for(const success of [false,true]){
  let releaseFinal;const finalPending=new Promise(resolve=>releaseFinal=resolve);
  let observeFinal;const finalStarted=new Promise(resolve=>observeFinal=resolve);
  let initial;const e=browser(async(url,options)=>{
   if(url==='/api/chat/cache-attachment'){initial=JSON.parse(options.body.get('message'));return new Response(JSON.stringify({...initial,file_path:'C:/fixture/box.txt'}));}
   observeFinal();
   return finalPending;
  });
  e.ctx.channel={readyState:'open',bufferedAmount:0,send(){}};e.run('ensureWanChannel=async()=>channel;sendConfirmedWan=async()=>{};updateFileProgressInUI=()=>{}');
  const sending=e.run("streamFileOverWanInternal(new File(['box'],'box.txt'),'a','Phone')");await finalStarted;
  e.ctx.packet={chat_messages:[{...initial,status:'Sending',file_path:'C:/fixture/box.txt'}]};e.run('updateUIFromState(packet)');
  releaseFinal(new Response('{}',{status:success?200:500}));await sending;
  const current=e.messages().find(message=>message.id===initial.id);assert.equal(current.status,success?'Sent':'Delivery uncertain');assert.equal(current.attachment.status,current.status);
  const stream={innerHTML:'',scrollHeight:100,scrollTop:0,clientHeight:100};e.nodes.chatStream=stream;e.run('renderChatMessages=actualRenderChatMessages;syncNearbyAIConversation=()=>{};renderChatMessages()');
  if(success)assert.match(stream.innerHTML,/Sent ✓/);else{assert.match(stream.innerHTML,/Delivery uncertain/);assert.ok(!stream.innerHTML.includes('Sent ✓'));}
 }
});

test('outbox final storage failure updates current same-context row after a poll',async()=>{
 let finish;const pending=new Promise(resolve=>finish=resolve),e=browser(()=>pending);
 e.run("appState.messages[0].status='Queued';resolveChatRoute=()=>({mode:'nearby',nearby:{ip:'192.0.2.1'}})");
 const sending=e.run('flushChatOutbox()');e.ctx.packet={chat_messages:[{id:'old',peer_id:'a',mine:true,status:'Sending',text:'keep message'}]};e.run('updateUIFromState(packet)');
 finish(new Response('{}',{status:500}));await sending;
 assert.equal(e.messages().find(message=>message.id==='old').status,'Delivery uncertain');
});

test('pre-clear state response cannot resurrect deleted rows while other state still updates',async()=>{
 let finish;const pending=new Promise(resolve=>finish=resolve);
 const e=browser(async url=>new URL(url,'http://fixture').pathname==='/api/state'?pending:new Response('{}'));
 e.run('fetchWanState=()=>{}');const old=e.messages();const polling=e.run('fetchState()');
 await e.run('clearActivePeerChat()');assert.deepEqual(e.messages().map(message=>message.id),['other']);
 finish(new Response(JSON.stringify({chat_messages:old,peers:[{id:'new-peer',ip:'192.0.2.2'}]})));await polling;
 assert.deepEqual(e.messages().map(message=>message.id),['other']);assert.equal(e.run('appState.peers[0].id'),'new-peer');
 assert.equal(e.run('!!appState.chatStorageError'),false);
});

test('cached Sending poll keeps actual same-context live progress while terminal outcomes win',()=>{
 const e=browser();
 e.run("appState.messages=[{id:'file',peer_id:'a',mine:true,status:'Sending',attachment:{name:'box.txt',progress:60,status:'Sending'}},{id:'file',peer_id:'b',mine:true,status:'Sending',attachment:{name:'other.txt',progress:40,status:'Sending'}}]");
 e.ctx.packet={chat_messages:[{id:'file',peer_id:'a',mine:true,status:'Sending',attachment:{name:'box.txt',progress:0,status:'Sending'}}]};e.run('updateUIFromState(packet)');
 assert.equal(e.messages().find(message=>message.peer_id==='a').attachment.progress,60);assert.equal(e.messages().find(message=>message.peer_id==='b').attachment.progress,40);
 e.ctx.packet={chat_messages:[{id:'file',peer_id:'a',mine:true,status:'Sent',attachment:{name:'box.txt',progress:100,status:'Sent'}}]};e.run('updateUIFromState(packet)');
 const terminal=e.messages().find(message=>message.peer_id==='a');assert.equal(terminal.status,'Sent');assert.equal(terminal.attachment.progress,100);
 e.run("appState.messages[0].status='Sending';appState.messages[0].attachment.progress=Infinity");e.ctx.packet={chat_messages:[{id:'file',peer_id:'a',mine:true,status:'Sending',attachment:{name:'box.txt',progress:0,status:'Sending'}}]};e.run('updateUIFromState(packet)');
 assert.equal(e.messages().find(message=>message.peer_id==='a').attachment.progress,0);
});
