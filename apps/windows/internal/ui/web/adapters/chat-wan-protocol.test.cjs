'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),Protocol=require('./chat-wan-protocol.js');
const NOW=1797667200000;
const packet=(type,payload={},extra={})=>({protocolVersion:1,id:'message-1',type,timestamp:NOW,payload,...extra});
const meta=(extra={})=>packet('FILEMETA',{transferId:'file-1',fileName:'report.txt',fileSize:70000,mimeType:'text/plain',chunkSize:65536,totalChunks:2,checksum:'',...extra});
const invalid=(input,code)=>assert.throws(()=>Protocol.decode(input),error=>error instanceof Protocol.InvalidWire&&error.message==='Invalid WAN message'&&(!code||error.code===code));

test('CommonJS and browser expose the same pure API without starting an owner',()=>{
  const source=fs.readFileSync(require.resolve('./chat-wan-protocol.js'),'utf8');let effects=0;
  const context={TextEncoder,fetch(){effects++;throw Error('Network forbidden');},setTimeout(){effects++;throw Error('Timer forbidden');},RTCPeerConnection(){effects++;throw Error('RTC forbidden');}};
  vm.runInNewContext(source,context);assert.equal(typeof context.NearMitraUIChatWANProtocol.decode,'function');
  assert.deepEqual(Object.keys(Protocol),['LIMITS','InvalidWire','decode','encode']);assert.equal(effects,0);
});
test('reuses existing control text and decimal transfer bounds',()=>{
  assert.equal(Protocol.LIMITS.bytes,1048576);assert.equal(Protocol.LIMITS.text,131072);assert.equal(Protocol.LIMITS.file,10000000000);assert.ok(Object.isFrozen(Protocol.LIMITS));
});
test('Flutter version1 TEXT preserves exact Unicode and camelCase reply metadata',()=>{
  const input=packet('TEXT',{text:'Hello 🌎\n**plain model text**',replyToId:'original',replyToSender:'Peer',replyToText:'Quote',isForwarded:true});
  const result=Protocol.decode(JSON.stringify(input));assert.equal(result.type,'text');assert.equal(result.id,'message-1');assert.equal(result.timestamp,NOW);assert.deepEqual(result.payload,input.payload);
});
test('legacy lowercase text supports top-level payload fallback and snake-case metadata',()=>{
  const result=Protocol.decode({type:'text',id:'old-1',text:' legacy ',reply_to_id:'quoted',reply_to_sender:'Name',reply_to_text:'Body',is_forwarded:true});
  assert.equal(result.timestamp,null);assert.deepEqual(result.payload,{text:' legacy ',replyToId:'quoted',replyToSender:'Name',replyToText:'Body',isForwarded:true});
});
test('top-level text fallback still takes quote metadata from an existing payload',()=>{
  const value=Protocol.decode({type:'text',id:'old-2',text:'root text',reply_to_text:'wrong root',payload:{replyToId:'quote-2',replyToText:'payload quote'}});
  assert.equal(value.payload.text,'root text');assert.equal(value.payload.replyToId,'quote-2');assert.equal(value.payload.replyToText,'payload quote');
});
test('text is preserved without HTML execution transformation or whitespace trimming',()=>{
  const value='<img src="private" onerror="run()">\n  ';assert.equal(Protocol.decode(packet('text',{text:value})).payload.text,value);
});
test('accepts exact UTF8 text bound and rejects an extra byte',()=>{
  assert.equal(Protocol.decode(packet('TEXT',{text:'x'.repeat(Protocol.LIMITS.text)})).payload.text.length,Protocol.LIMITS.text);
  invalid(packet('TEXT',{text:'x'.repeat(Protocol.LIMITS.text+1)}),'size');
});
test('checks multibyte UTF8 rather than only JavaScript string length',()=>{
  const value='🟢'.repeat(Protocol.LIMITS.text/4);assert.equal(Protocol.decode(packet('text',{text:value})).payload.text,value);
  invalid(packet('text',{text:value+'é'}),'size');
});
test('does not manufacture missing text IDs timestamps or nonempty content',()=>{
  invalid({type:'TEXT',payload:{text:'hello'}},'id');invalid(packet('TEXT',{text:''}),'text');invalid(packet('TEXT',{text:42}),'text');
});
test('handshake SYN and ACK preserve negotiated delivery capability only',()=>{
  assert.deepEqual(Protocol.decode({type:'HANDSHAKE_SYN',senderId:'claimed-id',deliveryAck:true}),{type:'handshake_syn',senderId:'claimed-id',deliveryAck:true});
  assert.deepEqual(Protocol.decode({type:'handshake_ack'}),{type:'handshake_ack',senderId:null,deliveryAck:false});
  invalid({type:'handshake_syn',deliveryAck:'true'},'boolean');
});
test('delivery ACK requires exact ID and meaningful reported status',()=>{
  assert.deepEqual(Protocol.decode({type:'delivery_ack',id:'saved-1',status:'delivered'}),{type:'delivery_ack',id:'saved-1',status:'delivered'});
  assert.equal(Protocol.decode({type:'DELIVERY_ACK',id:'saved-1',status:'failed'}).status,'failed');
  invalid({type:'delivery_ack',id:'saved-1',status:'read'},'ack');invalid({type:'delivery_ack',status:'delivered'},'id');
});
test('CONTROL typing and legacy TYPING normalize to one truthful boolean',()=>{
  assert.equal(Protocol.decode(packet('CONTROL',{action:'typing',isTyping:true})).payload.isTyping,true);
  assert.equal(Protocol.decode({type:'TYPING',isTyping:false}).payload.isTyping,false);
  assert.equal(Protocol.decode({type:'typing',payload:{}}).payload.isTyping,false);
  invalid(packet('control',{action:'typing',isTyping:'yes'}),'boolean');
});
test('CONTROL reaction retains exact original message and explicit reaction removal',()=>{
  const value=Protocol.decode(packet('control',{action:'reaction',messageId:'saved-2',reaction:'👍'}));
  assert.equal(value.type,'reaction');assert.deepEqual(value.payload,{messageId:'saved-2',reaction:'👍'});
  assert.equal(Protocol.decode(packet('CONTROL',{action:'reaction',messageId:'saved-2',reaction:null})).payload.reaction,'');
  invalid(packet('CONTROL',{action:'reaction',reaction:'👍'}),'id');
});
test('unknown control action and unknown type are inert',()=>{
  assert.equal(Protocol.decode(packet('CONTROL',{action:'execute',url:'http://untrusted'})),null);
  assert.equal(Protocol.decode(packet('FILECHUNK',{data:'not a binary chunk'})),null);
  assert.equal(Protocol.decode(packet('future-feature',{})),null);
});
test('future protocol versions remain unsupported rather than receiving current semantics',()=>{
  assert.equal(Protocol.decode(packet('TEXT',{text:'hello'},{protocolVersion:2})),null);
  assert.equal(Protocol.decode(packet('TEXT',{text:'hello'},{protocolVersion:'1'})),null);
});
test('FILEMETA matches Android fields and correct final partial chunk',()=>{
  const value=Protocol.decode(meta({folder:true,isForwarded:true}));assert.equal(value.type,'fileMeta');
  assert.deepEqual(value.payload,{transferId:'file-1',fileName:'report.txt',fileSize:70000,mimeType:'text/plain',chunkSize:65536,totalChunks:2,checksum:'',folder:true,isForwarded:true});
});
test('legacy file metadata aliases and absent chunk facts retain existing64KiB default',()=>{
  const value=Protocol.decode({type:'FILE_META',payload:{fileId:'old-file',name:'归档.zip',size:2}});
  assert.equal(value.id,null);assert.equal(value.payload.transferId,'old-file');assert.equal(value.payload.fileName,'归档.zip');assert.equal(value.payload.chunkSize,65536);assert.equal(value.payload.totalChunks,1);assert.equal(value.payload.mimeType,'application/octet-stream');
});
test('zero-byte and exact10GB metadata are valid existing transfers',()=>{
  const zero=Protocol.decode(meta({fileSize:0,totalChunks:0}));assert.equal(zero.payload.fileSize,0);
  const exact=Protocol.decode(meta({fileSize:Protocol.LIMITS.file,totalChunks:Math.ceil(Protocol.LIMITS.file/65536)}));assert.equal(exact.payload.fileSize,Protocol.LIMITS.file);
});
test('rejects invalid file sizes without inventing a smaller transfer limit',()=>{
  for(const fileSize of [-1,0.1,Infinity,NaN,'123',Protocol.LIMITS.file+1])invalid(meta({fileSize}));
});
test('requires exact safe file identity and coherent declared chunk counts',()=>{
  invalid(meta({transferId:''}),'id');invalid(meta({fileName:''}),'text');invalid(meta({chunkSize:0}),'chunk-size');invalid(meta({totalChunks:3}),'chunks');invalid(meta({totalChunks:1.1}),'chunks');
});
test('file metadata cannot silently coerce folder or forwarded claims',()=>{
  invalid(meta({folder:'true'}),'boolean');invalid(meta({isForwarded:1}),'boolean');
});
test('FILEEND requires current transfer identity without implying actual completion',()=>{
  assert.deepEqual(Protocol.decode({type:'FILE_END',payload:{transferId:'file-2',checksum:''}}),{type:'fileEnd',id:null,timestamp:null,payload:{transferId:'file-2',checksum:''}});
  invalid({type:'fileEnd',payload:{}},'id');
});
test('FILECANCEL matches existing Android transfer and reason format',()=>{
  const value=Protocol.decode(packet('FILECANCEL',{transferId:'file-2',reason:'User cancelled'}));assert.equal(value.type,'fileCancel');assert.equal(value.payload.transferId,'file-2');assert.equal(value.payload.reason,'User cancelled');
  assert.equal(Protocol.decode({type:'file_cancel',payload:{fileId:'old-file'}}).payload.reason,'');
});
test('PING and PONG contain only inert normalized packet metadata',()=>{
  assert.deepEqual(Protocol.decode({type:'PING',extra:'ignored'}),{type:'ping',id:null,timestamp:null,payload:{}});
  assert.equal(Protocol.decode(packet('PONG')).type,'pong');
});
test('rejects invalid timestamps and control characters in identities',()=>{
  for(const timestamp of [-1,1.5,'today',Number.MAX_SAFE_INTEGER])invalid(packet('TEXT',{text:'hello'},{timestamp}),'timestamp');
  invalid(packet('TEXT',{text:'hello'},{id:'a\nb'}),'id');
});
test('rejects oversized raw JSON before parsing and malformed JSON safely',()=>{
  invalid(' '.repeat(Protocol.LIMITS.bytes+1),'size');invalid('{PRIVATE_SECRET','json');
  assert.throws(()=>Protocol.decode('{PRIVATE_SECRET'),error=>!error.message.includes('PRIVATE_SECRET'));
});
test('rejects nested oversized escaped metadata and cyclic structures',()=>{
  invalid({type:'PING',extra:'\u0000'.repeat(180000)},'size');const cyclic={type:'PING'};cyclic.extra=cyclic;invalid(cyclic,'data');
});
test('rejects too-deep data and excessive property count before output',()=>{
  let value={};for(let i=0;i<18;i++)value={child:value};invalid({type:'PING',extra:value},'complexity');
  const huge={type:'PING'};for(let i=0;i<Protocol.LIMITS.nodes;i++)huge['a'+i]=i;invalid(huge,'complexity');
});
test('never invokes own getters or custom serialization',()=>{
  let calls=0;const getter={type:'PING'};Object.defineProperty(getter,'payload',{enumerable:true,get(){calls++;return {};}});invalid(getter,'accessor');
  invalid({type:'PING',toJSON(){calls++;return {}; }},'data');assert.equal(calls,0);
});
test('rejects custom prototypes forbidden keys and executable object fields',()=>{
  invalid(Object.assign(Object.create({}),{type:'PING'}),'prototype');
  invalid('{"type":"PING","__proto__":{"polluted":true}}','field');
  invalid({type:'PING',extra:()=>{}},'data');invalid({type:'PING',extra:Symbol('secret')},'data');
  assert.equal({}.polluted,undefined);
});
test('sparse arrays nonenumerable fields and symbol keys are rejected',()=>{
  invalid({type:'PING',extra:Array(2)},'array');const hidden={type:'PING'};Object.defineProperty(hidden,'secret',{value:'hidden'});invalid(hidden,'accessor');
  const symbol={type:'PING',[Symbol('private')]:'value'};invalid(symbol,'field');
});
test('does not expose ignored raw peer credentials routes or paths in normalized packets',()=>{
  const value=Protocol.decode(packet('TEXT',{text:'hello',file_path:'PRIVATE_PATH',session:'PRIVATE_SESSION'},{peer_id:'PRIVATE_PEER',token:'PRIVATE_TOKEN'}));
  assert.equal(JSON.stringify(value).includes('PRIVATE_'),false);
});
test('returned packets and nested payloads are immutable fresh values',()=>{
  const input=meta(),value=Protocol.decode(input);assert.ok(Object.isFrozen(value));assert.ok(Object.isFrozen(value.payload));input.payload.fileName='changed';assert.equal(value.payload.fileName,'report.txt');
  assert.throws(()=>{value.payload.fileName='mutate';},TypeError);
});
test('encodes text with compatible current wire and round trips normalized metadata',()=>{
  const value=Protocol.decode(packet('TEXT',{text:'hello',replyToId:'reply'})),wire=JSON.parse(Protocol.encode(value));
  assert.equal(wire.type,'text');assert.equal(wire.protocolVersion,1);assert.equal(wire.payload.replyToId,'reply');assert.deepEqual(Protocol.decode(JSON.stringify(wire)),value);
});
test('encodes typing and reaction as existing CONTROL messages',()=>{
  const typing=JSON.parse(Protocol.encode({type:'typing',payload:{isTyping:true}}));assert.equal(typing.type,'control');assert.deepEqual(typing.payload,{action:'typing',isTyping:true});
  const reaction=JSON.parse(Protocol.encode({type:'reaction',payload:{messageId:'m-1',reaction:'❤️'}}));assert.equal(reaction.type,'control');assert.equal(reaction.payload.action,'reaction');assert.equal(reaction.payload.messageId,'m-1');
});
test('encodes handshake and delivery acknowledgements without adding authority fields',()=>{
  assert.deepEqual(JSON.parse(Protocol.encode({type:'handshake_syn',senderId:'claimed',deliveryAck:true})),{type:'handshake_syn',senderId:'claimed',deliveryAck:true});
  assert.deepEqual(JSON.parse(Protocol.encode({type:'delivery_ack',id:'m-1',status:'failed'})),{type:'delivery_ack',id:'m-1',status:'failed'});
});
test('encodes file start end cancel and ping using the existing Flutter-compatible type names',()=>{
  for(const input of [meta(),packet('FILEEND',{transferId:'file-1'}),packet('FILECANCEL',{transferId:'file-1',reason:'Stop'}),packet('PING')]){
    const normalized=Protocol.decode(input),encoded=Protocol.encode(normalized);assert.deepEqual(Protocol.decode(encoded),normalized);
  }
  assert.throws(()=>Protocol.encode({type:'not-supported'}),error=>error.code==='unsupported');
});
