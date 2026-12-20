(function(root,factory){
  if(typeof module==='object'&&module.exports)module.exports=factory();
  else root.NearMitraUIChatWANProtocol=factory();
})(globalThis,()=>{
  'use strict';
  // Existing local control envelope, accepted P8 text and transfer limits.
  // These are packet bounds, not a browser RAM cap or a new peer protocol.
  const LIMITS=Object.freeze({bytes:1<<20,text:128<<10,file:10000000000,depth:16,nodes:4096});
  const encoder=new TextEncoder(),forbidden=new Set(['__proto__','prototype','constructor']);
  class InvalidWire extends Error{
    constructor(code){super('Invalid WAN message');this.name='InvalidWire';this.code=code;}
  }
  const fail=code=>{throw new InvalidWire(code);};
  const own=(value,key)=>Object.hasOwn(value,key)?value[key]:undefined;
  const object=value=>value!==null&&typeof value==='object'&&!Array.isArray(value);
  function bytes(value,max=LIMITS.bytes){
    if(typeof value!=='string'||value.length>max||encoder.encode(value).length>max)fail('size');
    return value;
  }
  function frozen(value){
    if(value&&typeof value==='object'){
      for(const item of Object.values(value))frozen(item);
      Object.freeze(value);
    }
    return value;
  }
  // Do not call getters, toJSON, supplied functions or custom prototypes.
  // Unknown JSON fields are bounded and ignored rather than executed/copied out.
  function data(input){
    if(typeof input==='string'){
      bytes(input);
      try{input=JSON.parse(input);}catch(_){fail('json');}
    }
    const seen=new WeakSet();let nodes=0,total=0;
    function clone(value,depth){
      if(++nodes>LIMITS.nodes||depth>LIMITS.depth)fail('complexity');
      if(value===null||typeof value==='boolean')return value;
      if(typeof value==='string'){
        bytes(value);total+=encoder.encode(value).length;
        if(total>LIMITS.bytes)fail('size');return value;
      }
      if(typeof value==='number'){if(!Number.isFinite(value))fail('number');return value;}
      if(typeof value!=='object'||seen.has(value))fail('data');
      const array=Array.isArray(value),prototype=Object.getPrototypeOf(value);
      if(array?prototype!==Array.prototype:prototype!==Object.prototype&&prototype!==null)fail('prototype');
      const properties=Object.getOwnPropertyDescriptors(value),keys=Reflect.ownKeys(properties);
      if(keys.length>LIMITS.nodes)fail('complexity');
      if(array&&(value.length>LIMITS.nodes||keys.length!==value.length+1))fail('array');
      seen.add(value);const result=array?[]:Object.create(null);
      for(const key of keys){
        if(array&&key==='length')continue;
        if(typeof key!=='string'||forbidden.has(key))fail('field');
        if(array&&(!/^(0|[1-9][0-9]*)$/.test(key)||Number(key)>=value.length))fail('array');
        const descriptor=properties[key];
        if(!descriptor.enumerable||!Object.hasOwn(descriptor,'value'))fail('accessor');
        bytes(key);total+=encoder.encode(key).length;
        if(total>LIMITS.bytes)fail('size');
        result[key]=clone(descriptor.value,depth+1);
      }
      seen.delete(value);return result;
    }
    const value=clone(input,0);
    bytes(JSON.stringify(value));
    if(!object(value))fail('message');return value;
  }
  function text(value,{empty=true,max=LIMITS.bytes}={}){
    if(typeof value!=='string'||!empty&&!value.length)fail('text');
    return bytes(value,max);
  }
  function id(value,required=true){
    if(value===null||value===undefined){if(required)fail('id');return null;}
    text(value,{empty:false});
    if(/[\u0000-\u001f\u007f]/.test(value))fail('id');
    return value;
  }
  function integer(value,min,max,code='number'){
    if(!Number.isSafeInteger(value)||value<min||value>max)fail(code);return value;
  }
  function optionalText(value,fallback='',max=LIMITS.bytes){
    return value===null||value===undefined?fallback:text(value,{max});
  }
  function boolean(value,fallback=false){
    if(value===null||value===undefined)return fallback;
    if(typeof value!=='boolean')fail('boolean');return value;
  }
  function first(...values){return values.find(value=>value!==undefined&&value!==null&&value!=='');}
  function metadata(payload){
    return {
      replyToId:id(first(payload.replyToId,payload.reply_to_id),false)||'',
      replyToSender:optionalText(first(payload.replyToSender,payload.reply_to_sender)),
      replyToText:optionalText(first(payload.replyToText,payload.reply_to_text),'',LIMITS.text),
      isForwarded:boolean(payload.isForwarded)||boolean(payload.is_forwarded)
    };
  }
  function decode(input){
    const value=data(input),rawType=own(value,'type');
    if(typeof rawType!=='string')fail('type');
    if(own(value,'protocolVersion')!==undefined&&value.protocolVersion!==1)return null;
    const kind=rawType.replace(/_/g,'').toLowerCase();
    const supported=['handshakesyn','handshakeack','deliveryack','text','control','typing','reaction','filemeta','fileend','filecancel','ping','pong'];
    if(!supported.includes(kind))return null;
    const rawPayload=own(value,'payload'),payload=rawPayload===null||rawPayload===undefined?Object.create(null):rawPayload;
    if(!object(payload))fail('payload');
    if(kind==='handshakesyn'||kind==='handshakeack')return frozen({type:kind==='handshakesyn'?'handshake_syn':'handshake_ack',deliveryAck:boolean(own(value,'deliveryAck')),senderId:id(own(value,'senderId'),false)});
    if(kind==='deliveryack'){
      const status=own(value,'status');if(status!=='delivered'&&status!=='failed')fail('ack');
      return frozen({type:'delivery_ack',id:id(own(value,'id')),status});
    }
    const timestamp=own(value,'timestamp')===null||own(value,'timestamp')===undefined?null:integer(value.timestamp,0,8640000000000000,'timestamp');
    const messageID=id(own(value,'id'),false);
    if(kind==='text')return frozen({type:'text',id:id(messageID),timestamp,payload:{text:text(first(payload.text,own(value,'text')),{empty:false,max:LIMITS.text}),...metadata(rawPayload===null||rawPayload===undefined?value:payload)}});
    const action=kind==='control'?own(payload,'action'):kind;
    if(action==='typing')return frozen({type:'typing',id:messageID,timestamp,payload:{isTyping:boolean(first(own(payload,'isTyping'),own(value,'isTyping')))}});
    if(action==='reaction')return frozen({type:'reaction',id:messageID,timestamp,payload:{messageId:id(own(payload,'messageId')),reaction:optionalText(own(payload,'reaction'))}});
    if(kind==='control')return null;
    if(kind==='filemeta'){
      const fileSize=integer(first(payload.fileSize,payload.size),0,LIMITS.file,'file-size');
      const chunkSize=own(payload,'chunkSize')===undefined?65536:integer(payload.chunkSize,1,LIMITS.file,'chunk-size');
      const totalChunks=own(payload,'totalChunks')===undefined?Math.ceil(fileSize/chunkSize):integer(payload.totalChunks,0,LIMITS.file,'chunks');
      if(totalChunks!==Math.ceil(fileSize/chunkSize))fail('chunks');
      return frozen({type:'fileMeta',id:messageID,timestamp,payload:{transferId:id(first(payload.transferId,payload.fileId)),fileName:text(first(payload.fileName,payload.name),{empty:false}),fileSize,mimeType:optionalText(payload.mimeType,'application/octet-stream'),chunkSize,totalChunks,checksum:optionalText(payload.checksum),folder:boolean(payload.folder),isForwarded:boolean(payload.isForwarded)}});
    }
    if(kind==='fileend')return frozen({type:'fileEnd',id:messageID,timestamp,payload:{transferId:id(first(payload.transferId,payload.fileId)),checksum:optionalText(payload.checksum)}});
    if(kind==='filecancel')return frozen({type:'fileCancel',id:messageID,timestamp,payload:{transferId:id(first(payload.transferId,payload.fileId)),reason:optionalText(payload.reason)}});
    return frozen({type:kind,id:messageID,timestamp,payload:{}});
  }
  function encode(input){
    const value=decode(input);if(!value)fail('unsupported');
    let wire;
    if(value.type==='handshake_syn'||value.type==='handshake_ack')wire={type:value.type,deliveryAck:value.deliveryAck,...(value.senderId?{senderId:value.senderId}:{})};
    else if(value.type==='delivery_ack')wire={type:'delivery_ack',id:value.id,status:value.status};
    else{
      const control=value.type==='typing'||value.type==='reaction';
      wire={protocolVersion:1,...(value.id?{id:value.id}:{}),type:control?'control':value.type,...(value.timestamp!==null?{timestamp:value.timestamp}:{}),payload:control?{action:value.type,...value.payload}:value.payload};
    }
    return bytes(JSON.stringify(wire));
  }
  return Object.freeze({LIMITS,InvalidWire,decode,encode});
});
