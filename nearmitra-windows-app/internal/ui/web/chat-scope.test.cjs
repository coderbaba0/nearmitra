const {test}=require('node:test'),assert=require('node:assert/strict');
const chat=require('./chat-routing.js'),transfers=require('./chat-transfers.js');
const fs=require('node:fs'),vm=require('node:vm');

test('Saved browser messages with colliding IDs keep conversation, direction and AI context',()=>{
 const first={id:'same',peer_id:'a',mine:true,text:'first',at:'2026-12-07'},second={...first,peer_id:'b',text:'second'};
 const result=chat.merge([first,second,{...first,mine:false,text:'incoming'},{...first,is_ai:true,text:'AI'}],[{...second,status:'Delivered',peer_ip:'new-route'}]);
 assert.equal(result.length,4);assert.equal(result.find(m=>m.peer_id==='a'&&m.mine&&!m.is_ai).text,'first');
 assert.equal(result.find(m=>m.peer_id==='b').status,'Delivered');assert.equal(result.find(m=>m.is_ai).text,'AI');
 assert.equal(chat.findUnique(result,'same'),null);
 assert.equal(chat.findInContext(result,second).text,'second');
});

test('Duplicate saved rows remain ambiguous rather than being silently erased',()=>{
 const row={id:'m',peer_id:'a',text:'saved'};
 const merged=chat.merge([row,{...row,text:'duplicate'}],[]);
 assert.equal(merged.length,2);assert.equal(chat.findInContext(merged,row),null);
 assert.equal(chat.upsert(merged,{...row,text:'overwrite'}),false);
 assert.deepEqual(merged.map(m=>m.text),['saved','duplicate']);
 assert.equal(chat.merge(chat.merge(merged,[row,{...row,text:'duplicate'}]),[row,{...row,text:'duplicate'}]).length,2);
});

test('A changed address does not change a declared context; an address does not join different claims',()=>{
 const rows=[{id:'m',peer_id:'a',peer_ip:'192.0.2.1',text:'a'}];
 assert.equal(chat.upsert(rows,{id:'m',peer_id:'a',peer_ip:'192.0.2.2',text:'updated'}),true);
 assert.equal(chat.upsert(rows,{id:'m',peer_id:'b',peer_ip:'192.0.2.2',text:'b'}),true);
 assert.equal(rows.length,2);assert.equal(rows[0].text,'updated');
 assert.equal(chat.sameContext({peer_ip:'192.0.2.1'},{peer_ip:'192.0.2.2'}),false);
});

test('Transfer projection preserves same-ID messages and peer-scoped live transfers',()=>{
 const row={id:'m',peer_id:'a'};
 const result=transfers.project([row,{...row,peer_id:'b'}],[{ID:'m',PeerID:'a',Direction:'download'},{ID:'m',PeerID:'c',Direction:'download'}]);
 assert.equal(result.length,3);assert.deepEqual(result.map(m=>m.peer_id),['a','b','c']);
});

function browser(){
 const calls=[];
 const ctx={console,NearMitraChat:chat,NearMitraCall:require('./nearby-call.js'),NearMitraAudioCapture:require('./audio-capture.js'),localStorage:{getItem:()=>null,setItem:()=>{}},
 document:{addEventListener(){},getElementById:()=>null,querySelectorAll:()=>[]},window:{addEventListener(){}},performance:{now:()=>0},
 setInterval:()=>0,clearInterval(){},setTimeout:(fn,ms)=>setTimeout(fn,ms===60000?1000:ms),clearTimeout,Blob,FormData,File,ArrayBuffer,Uint8Array,URL,
 fetch:async(url,options)=>{calls.push({url,options});return new Response('{}');},crypto:require('node:crypto').webcrypto};
 vm.createContext(ctx);vm.runInContext(fs.readFileSync(__dirname+'/app.js','utf8'),ctx);
 vm.runInContext("showToast=()=>{};renderChatMessages=()=>{};openFile=()=>{throw new Error('opened ambiguous file')};appState.peers=[{id:'a',ip:'192.0.2.1'}];appState.activePeer=appState.peers[0]",ctx);
 return {ctx,calls};
}
async function settle(){for(let i=0;i<8;i++)await new Promise(setImmediate);}

test('Actual browser blocks ambiguous reaction, file opening and forwarding before side effects',async()=>{
 const {ctx,calls}=browser();
 vm.runInContext("appState.messages=[{id:'m',peer_id:'a',file_path:'one'},{id:'m',peer_id:'b',file_path:'two'}]",ctx);
 await vm.runInContext("toggleMessageReaction('m','x')",ctx);
 vm.runInContext("handleAttachmentClick('m');openChatForward(['m'])",ctx);
 assert.equal(calls.length,0);
});

test('Actual WAN text updates only its explicit peer and incoming direction',async()=>{
 const {ctx}=browser();ctx.dc={send(){}};
 vm.runInContext("appState.messages=[{id:'m',peer_id:'other',text:'other'},{id:'m',peer_id:'phone',mine:true,text:'outgoing'}];setupWanDataChannel(dc,'phone','Phone')",ctx);
 ctx.dc.onmessage({data:JSON.stringify({id:'m',type:'text',text:'incoming'})});await settle();
 assert.deepEqual(JSON.parse(vm.runInContext('JSON.stringify(appState.messages.map(m=>m.text))',ctx)),['other','outgoing','incoming']);
});

test('Clear Chat keeps other claims at a reused address or display name',async()=>{
 const {ctx,calls}=browser();ctx.confirm=()=>true;
 vm.runInContext("appState.messages=[{id:'selected',peer_id:'a',peer_ip:'192.0.2.1',sender:'Same'},{id:'a',peer_id:'b',peer_ip:'192.0.2.1',sender:'Same'},{id:'legacy',peer_id:'192.0.2.1'}]",ctx);
 await vm.runInContext('clearActivePeerChat()',ctx);
 assert.deepEqual(JSON.parse(vm.runInContext('JSON.stringify(appState.messages.map(m=>m.id))',ctx)),['a','legacy']);
 assert.equal(calls[0].url,'/api/chat/clear');
 assert.equal(chat.inStoredConversation({peer_id:'b',peer_ip:'192.0.2.1'},'','192.0.2.1'),false);
});

test('WAN file completion updates its own incoming context and keeps a colliding other peer unchanged',async()=>{
 const {ctx,calls}=browser(),acks=[];ctx.dc={send:data=>acks.push(JSON.parse(data))};
 vm.runInContext("appState.messages=[{id:'f',peer_id:'other',text:'keep'}];setupWanDataChannel(dc,'phone','Phone')",ctx);
 ctx.dc.onmessage({data:JSON.stringify({type:'fileMeta',payload:{transferId:'f',fileName:'empty.txt',fileSize:0}})});
 ctx.dc.onmessage({data:JSON.stringify({type:'fileEnd'})});await settle();
 assert.equal(calls.filter(c=>c.url==='/api/chat/receive-file').length,1);
 assert.equal(vm.runInContext('appState.messages[0].text',ctx),'keep');
 assert.equal(acks[0].status,'delivered');
});

test('WAN acknowledgements stay on the exact channel and duplicate pending IDs cannot overwrite a waiter',async()=>{
 const {ctx}=browser();ctx.first={handshakeReceived:true,deliveryAck:true,send(){}};ctx.second={send(){}};
 vm.runInContext("setupWanDataChannel(first,'a','A');setupWanDataChannel(second,'b','B')",ctx);
 const pending=vm.runInContext("sendConfirmedWan(first,{id:'m'},'m')",ctx);
 await assert.rejects(vm.runInContext("sendConfirmedWan(first,{id:'m'},'m')",ctx),/pending|duplicate/i);
 ctx.second.onmessage({data:JSON.stringify({type:'delivery_ack',id:'m',status:'delivered'})});await settle();
 assert.equal(vm.runInContext("wanDeliveryWaiters.get(first).has('m')",ctx),true);
 ctx.first.onmessage({data:JSON.stringify({type:'delivery_ack',id:'m',status:'delivered'})});await pending;
 assert.equal(vm.runInContext("wanDeliveryWaiters.get(first).size",ctx),0);
});
