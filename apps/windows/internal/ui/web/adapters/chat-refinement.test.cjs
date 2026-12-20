'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),Controller=require('./chat-controller.js');
const stamp='2026-12-16T09:00:00Z',revision='a'.repeat(64),tick=()=>new Promise(resolve=>setImmediate(resolve));
const message=(id,peer='A',extra={})=>({id,peer_id:peer,peer_ip:peer==='A'?'192.0.2.1':'192.0.2.2',sender:peer,text:id,mine:false,at:stamp,status:'Delivered',...extra});
const reply=(value,status=200)=>new Response(JSON.stringify(value),{status,headers:{'Content-Type':'application/json'}});
const progress=(id,peer='A',extra={})=>({ID:id,PeerID:peer,PeerIP:peer==='A'?'192.0.2.1':'192.0.2.2',PeerName:peer,Direction:'download',FileName:id+'.bin',Active:true,BytesSent:25,BytesTotal:100,SpeedMBps:1.5,ETASeconds:3,StartTime:stamp,...extra});
const control=(id,peer='A',ref='1'.repeat(64))=>({id,peer_id:peer,peer_ip:peer==='A'?'192.0.2.1':'192.0.2.2',direction:'download',ref,cancel_requested:false});
function fixture({rows=[message('first')],fetcher,storage=new Map()}={}){
 let subscriber;const calls=[],writes=[];const state={peers:[{id:'A',ip:'192.0.2.1',name:'Alpha',platform:'Android',avatar_emoji:'\u{1f3af}'},{id:'B',ip:'192.0.2.2',name:'Beta',platform:'Windows'}],transfers:[],transfer_controls:[],chat_revision:revision,chat_page:{version:1,status:'page',revision,offset:0,next_offset:rows.length,total:rows.length,rows}};
 const api=Controller.create({fetch:async(path,options={})=>{calls.push({path,options});return fetcher?fetcher(path,options):reply({success:true});},subscribeState:fn=>{subscriber=fn;return ()=>{subscriber=null;};},storage:{getItem:key=>storage.get(key)??null,setItem:(key,value)=>{storage.set(key,value);writes.push({key,value});}}});
 return {api,state,calls,writes,storage,async observe(value=state){await subscriber(value,{connected:true,wanState:{trusted_devices:[]}});},select(name='Alpha'){if(!api.getSnapshot().conversations.some(c=>c.name===name))api.setFilter('devices');const row=api.getSnapshot().conversations.find(c=>c.name===name);assert.ok(row,'Requested fixture conversation must exist');assert.equal(api.selectConversation(row.id),true);return row.id;},setRows(rows,rev=state.chat_revision){state.chat_revision=rev;state.chat_page={version:1,status:'page',revision:rev,offset:0,next_offset:rows.length,total:rows.length,rows};}};
}

test('All shows saved conversations while Devices exposes explicit new-conversation targets without requests',async()=>{
 const f=fixture();f.api.activate();await f.observe();assert.deepEqual(f.api.getSnapshot().conversations.map(c=>c.name),['Alpha']);f.api.setFilter('devices');assert.deepEqual(f.api.getSnapshot().conversations.map(c=>c.name),['Alpha','Beta']);f.select('Beta');f.api.setFilter('all');assert.deepEqual(f.api.getSnapshot().conversations.map(c=>c.name),['Alpha','Beta']);assert.equal(f.calls.length,0);f.api.dispose();
});

test('right-panel tabs and collapse preserve main Chat tab, selected target, draft and messages',async()=>{
 const f=fixture();f.api.activate();await f.observe();const id=f.select();f.api.setDraft('keep composer');const before=f.api.getSnapshot().messages;for(const tab of ['files','shared','transfers']){f.api.setTransferTab(tab);const m=f.api.getSnapshot();assert.equal(m.transferTab,tab);assert.equal(m.tab,'chat');assert.equal(m.selectedId,id);assert.equal(m.composer.draft,'keep composer');assert.deepEqual(m.messages,before);}f.api.toggleAside();assert.equal(f.api.getSnapshot().asideCollapsed,true);f.api.toggleAside();assert.equal(f.api.getSnapshot().asideCollapsed,false);assert.equal(f.calls.length,0);f.api.dispose();
});

test('selected-peer files and transfers cannot expose another peer and cap after selection filtering',async()=>{
 const f=fixture({rows:[message('a-file','A',{kind:'file',text:'',file_name:'alpha.txt',file_path:'PRIVATE_ALPHA',file_size:4}),message('b-file','B',{kind:'file',text:'',file_name:'BETA_PRIVATE.txt',file_path:'PRIVATE_BETA'})]});f.state.transfers=[...Array.from({length:30},(_,i)=>progress('beta'+i,'B')),progress('alpha')];f.api.activate();await f.observe();f.select();const m=f.api.getSnapshot();assert.deepEqual(m.files.map(file=>file.name).sort(),['alpha.bin','alpha.txt']);assert.deepEqual(m.transfers.map(t=>t.name),['alpha.bin']);assert.doesNotMatch(JSON.stringify(m.files),/PRIVATE_ALPHA|PRIVATE_BETA|BETA_PRIVATE|beta[0-9]/);assert.equal((await f.api.actions.dispatch('ui.chat.openattachment',{messageId:m.files.find(file=>file.name==='alpha.txt').id})).status,'ok');f.api.dispose();
});

test('stale transfer button cannot cancel a reordered or replacement owner with reused remote message ID',async()=>{
 const f=fixture({fetcher:async()=>reply({status:'cancelling'},202)});f.state.transfers=[progress('one'),progress('two')];f.state.transfer_controls=[control('one'),control('two','A','2'.repeat(64))];f.api.activate();await f.observe();f.select();let m=f.api.getSnapshot();const id=m.transfers.find(t=>t.name==='one.bin').id,other=m.transfers.find(t=>t.name==='two.bin').id;f.state.transfers.reverse();await f.observe();m=f.api.getSnapshot();assert.equal(m.transfers.find(t=>t.name==='one.bin').id,id);assert.equal(m.transfers.find(t=>t.name==='two.bin').id,other);f.state.transfer_controls=[control('one','A','3'.repeat(64)),control('two','A','2'.repeat(64))];await f.observe();assert.notEqual(f.api.getSnapshot().transfers.find(t=>t.name==='one.bin').id,id);assert.equal((await f.api.actions.dispatch('ui.chat.transfercancel',{transferId:id})).status,'denied');assert.equal(f.calls.length,0);f.api.dispose();
});

test('cancel sends exact private owner ref and retains cancelling state until a real new snapshot retires it',async()=>{
 const f=fixture({fetcher:async()=>reply({status:'cancelling'},202)});f.state.transfers=[progress('incoming')];f.state.transfer_controls=[control('incoming')];f.api.activate();await f.observe();f.select();const t=f.api.getSnapshot().transfers[0];assert.equal(t.canCancel,true);assert.equal(t.canPause,false);assert.doesNotMatch(JSON.stringify(t),/192\.0\.2|peer_id|111111111111/);assert.equal((await f.api.actions.dispatch('ui.chat.transfercancel',{transferId:t.id})).status,'ok');assert.deepEqual(JSON.parse(f.calls[0].options.body),{ref:'1'.repeat(64),id:'incoming',peer_id:'A',peer_ip:'192.0.2.1',direction:'download'});const next=f.api.getSnapshot().transfers[0];assert.equal(next.status,'Cancelling');assert.equal(next.canCancel,false);assert.match(f.api.getSnapshot().transferError,/cleanup.*pending/);f.api.dispose();
});

test('transfer cancellation failure is visible and cannot claim completion',async()=>{
 const f=fixture({fetcher:async()=>reply({error:'PRIVATE'},500)});f.state.transfers=[progress('incoming')];f.state.transfer_controls=[control('incoming')];f.api.activate();await f.observe();f.select();assert.equal((await f.api.actions.dispatch('ui.chat.transfercancel',{transferId:f.api.getSnapshot().transfers[0].id})).status,'failed');const m=f.api.getSnapshot();assert.equal(m.transfers[0].status,'Active');assert.match(m.transferError,/not confirmed/);assert.doesNotMatch(m.transferError,/PRIVATE/);f.api.dispose();
});

test('a retained upload does not prevent cancellation of its exact current transfer owner',async()=>{
 let finish;const held=new Promise(resolve=>finish=resolve);const f=fixture({fetcher:async(path)=>path.startsWith('/api/send-file-upload')?{ok:true,status:200,text:()=>held}:reply({status:'cancelling'},202)});f.state.transfers=[progress('outgoing','A',{Direction:'upload'})];f.state.transfer_controls=[{...control('outgoing'),direction:'upload'}];f.api.activate();await f.observe();f.select();const sending=f.api.uploadFiles([new File(['data'],'upload.txt')]);await tick();assert.equal(f.api.actions.pending,1);const snapshot=f.api.getSnapshot(),cancelling=f.api.actions.dispatch('ui.chat.transfercancel',{transferId:snapshot.transfers[0].id});assert.equal((await cancelling).status,'ok');assert.equal(f.api.actions.pending,1);finish('');await sending;assert.equal(f.api.actions.pending,0);assert.equal(f.calls.length,2);f.api.dispose();
});

test('clear requires a single-use prepared confirmation and exact accepted revision; another peer history survives',async()=>{
 const f=fixture({rows:[message('a'),message('b','B')]});f.api.activate();await f.observe();const id=f.select(),intent=f.api.prepareClear(id);assert.ok(intent);assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'ok');assert.deepEqual(JSON.parse(f.calls[0].options.body),{peer_ids:['A'],expected_revision:revision});assert.equal(f.api.getSnapshot().messages.length,0);assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'denied');f.select('Beta');assert.equal(f.api.getSnapshot().messages[0].text,'b');assert.equal(f.calls.length,1);f.api.dispose();
});

test('clear refuses changed identity or newly accepted history before POST and consumes confirmation',async()=>{
 for(const change of ['identity','revision']){const f=fixture();f.api.activate();await f.observe();const id=f.select(),intent=f.api.prepareClear(id);if(change==='identity')f.state.peers[0].ip='192.0.2.99';else f.setRows([message('first'),message('arrived')],'b'.repeat(64));await f.observe();assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'stale');assert.equal(f.calls.length,0);assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'denied');f.api.dispose();}
});

test('failed or stale clear preserves accepted history and a stale server reply cannot masquerade as success',async()=>{
 for(const status of [409,500]){const f=fixture({fetcher:async()=>reply({error:'PRIVATE'},status)});f.api.activate();await f.observe();const intent=f.api.prepareClear(f.select()),outcome=await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId});assert.equal(outcome.status,status===409?'stale':'failed');assert.equal(f.api.getSnapshot().messages[0].text,'first');assert.doesNotMatch(outcome.message,/PRIVATE/);f.api.dispose();}
});

test('a page accepted after clear cannot resurrect previously deleted messages',async()=>{
 let release;const held=new Promise(resolve=>release=resolve),f=fixture({fetcher:async path=>path==='/api/chat/clear'?reply({success:true}):held});f.api.activate();await f.observe();f.select();const intent=f.api.prepareClear(f.api.getSnapshot().selectedId),rows=Array.from({length:129},(_,i)=>message('old'+i));f.state.chat_page={version:1,status:'page',revision:'b'.repeat(64),offset:0,next_offset:128,total:129,rows:rows.slice(0,128)};f.state.chat_revision='b'.repeat(64);const observing=f.observe();await tick();assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'ok');release(reply({chat_revision:'b'.repeat(64),chat_page:{version:1,status:'page',revision:'b'.repeat(64),offset:128,next_offset:129,total:129,rows:rows.slice(128)}}));await observing;assert.equal(f.api.getSnapshot().messages.length,0);f.api.dispose();
});

test('remove only hides the list row; new incoming content outside an old truncated marker restores it',async()=>{
 const rows=Array.from({length:40},(_,i)=>message('z-'+i.toString().padStart(3,'0'))),f=fixture({rows});f.api.activate();await f.observe();const id=f.select();assert.equal((await f.api.actions.dispatch('ui.chat.remove',{conversationId:id})).status,'ok');assert.equal(f.api.getSnapshot().selectedId,null);assert.equal(f.api.getSnapshot().conversations.length,0);assert.equal(f.calls.length,0);await f.observe();assert.equal(f.api.getSnapshot().conversations.length,0);f.setRows([...rows,message('a-new-incoming')],'b'.repeat(64));await f.observe();assert.deepEqual(f.api.getSnapshot().conversations.map(row=>row.id),[id]);f.select();assert.equal(f.api.getSnapshot().history.total,41);assert.ok(f.writes.some(row=>row.key==='nearmitra.ui.chat.hidden.v1'));f.api.dispose();
});

test('drop captures exact target before asynchronous directory enumeration and stops before upload after replacement',async()=>{
 let read;const entry={name:'folder',isDirectory:true,createReader:()=>({readEntries:resolve=>{read=resolve;}})},dataTransfer={items:[{kind:'file',webkitGetAsEntry:()=>entry}],files:[]},f=fixture();f.api.activate();await f.observe();f.select();const pending=f.api.uploadDrop(dataTransfer);assert.equal(typeof read,'function');assert.equal(f.api.actions.pending,1);f.state.peers[0].id='REPLACEMENT';await f.observe();read([]);assert.equal((await pending).status,'stale');assert.equal(f.calls.length,0);assert.equal(f.api.actions.pending,0);f.api.dispose();
});

test('multiple dropped files stop after the first uncertain result without redirecting or replaying remaining files',async()=>{
 const f=fixture({fetcher:async()=>reply({},500)});f.api.activate();await f.observe();f.select();const outcome=await f.api.uploadFiles([new File(['one'],'one.txt'),new File(['two'],'two.txt')]);assert.equal(outcome.status,'uncertain');assert.equal(f.calls.length,1);assert.match(f.calls[0].path,/send-file-upload\?ip=192\.0\.2\.1&peer_id=A$/);assert.equal(f.calls[0].options.body.get('file').name,'one.txt');f.api.dispose();
});

test('declared Nearby/WAN aliases clear atomically as exact IDs and retain unrelated same-address history',async()=>{
 const f=fixture({rows:[message('nearby'),message('linked','WAN_A'),message('other','B',{peer_ip:'192.0.2.1'})]});f.state.peers[0].internet_device_id='WAN_A';f.api.activate();await f.observe();const intent=f.api.prepareClear(f.select());assert.ok(intent);assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'ok');assert.deepEqual(JSON.parse(f.calls[0].options.body),{peer_ids:['A','WAN_A'],expected_revision:revision});f.select('Beta');assert.equal(f.api.getSnapshot().messages[0].text,'other');assert.equal(f.calls.length,1);f.api.dispose();
});

test('a prepared clear cannot silently expand into a newly declared alias before confirmation',async()=>{
 const f=fixture();f.api.activate();await f.observe();const intent=f.api.prepareClear(f.select());f.state.peers[0].internet_device_id='NEW_ALIAS';await f.observe();assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'stale');assert.equal(f.calls.length,0);f.api.dispose();
});

test('directory drop posts the bounded manifest first through the selected target multipart route',async()=>{
 const file=new File(['actual'],'nested.txt'),leaf={name:'nested.txt',isFile:true,isDirectory:false,file:resolve=>resolve(file)},empty={name:'Empty',isDirectory:true,isFile:false,createReader:()=>({readEntries:resolve=>resolve([])})};let rounds=0;const root={name:'Documents',isDirectory:true,createReader:()=>({readEntries:resolve=>resolve(rounds++?[ ]:[leaf,empty])})},f=fixture();f.api.activate();await f.observe();f.select();assert.equal((await f.api.uploadDrop({items:[{kind:'file',webkitGetAsEntry:()=>root}],files:[]})).status,'ok');assert.equal(f.calls.length,1);assert.equal(f.calls[0].path,'/api/send-folder-upload?ip=192.0.2.1&peer_id=A');const body=f.calls[0].options.body;assert.equal([...body.keys()][0],'manifest');assert.deepEqual(JSON.parse(body.get('manifest')),{version:1,name:'Documents',files:[{path:'nested.txt',field:'file0',size:6}],directories:['Empty']});assert.equal(body.get('file0').name,'nested.txt');assert.equal(await body.get('file0').text(),'actual');f.api.dispose();
});

test('clear confirmation cannot be reused after switching to a different selected conversation',async()=>{
 const f=fixture({rows:[message('a'),message('b','B')]});f.api.activate();await f.observe();const intent=f.api.prepareClear(f.select());f.select('Beta');assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'stale');assert.equal(f.calls.length,0);assert.equal(f.api.getSnapshot().messages[0].text,'b');f.api.dispose();
});

test('unattributed address-only history never becomes an address fallback in an exact-ID clear request',async()=>{
 const f=fixture({rows:[message('legacy','A',{peer_id:''})]});f.api.activate();await f.observe();const id=f.select();assert.equal(f.api.getSnapshot().messages.length,0);const intent=f.api.prepareClear(id);assert.ok(intent);assert.equal((await f.api.actions.dispatch('ui.chat.clear',{confirmationId:intent.confirmationId})).status,'ok');assert.deepEqual(JSON.parse(f.calls[0].options.body),{peer_ids:['A'],expected_revision:revision});assert.doesNotMatch(f.calls[0].options.body,/192\.0\.2|peer_ip|clear_all/);f.api.dispose();
});
