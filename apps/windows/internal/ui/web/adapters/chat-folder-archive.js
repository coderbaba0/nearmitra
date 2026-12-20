(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory(require('./chat-drop.js'));else root.NearMitraUIChatFolderArchive=factory(root.NearMitraUIChatDrop);})(globalThis,Drop=>{
  'use strict';
  // Stored ZIP64 is the existing folder wire container, assembled from original
  // File/Blob parts. No executable plugin, compression dependency or second send.
  const encoder=new TextEncoder(),table=new Uint32Array(256);
  for(let i=0;i<256;i++){let c=i;for(let j=0;j<8;j++)c=c&1?0xedb88320^(c>>>1):c>>>1;table[i]=c>>>0;}
  function bytes(size,values){const buffer=new ArrayBuffer(size),view=new DataView(buffer);for(const [offset,value,width]of values){if(width===8)view.setBigUint64(offset,BigInt(value),true);else if(width===2)view.setUint16(offset,value,true);else view.setUint32(offset,value,true);}return new Uint8Array(buffer);}
  const check=signal=>{if(signal?.aborted)throw new DOMException('Folder preparation cancelled','AbortError');};
  async function archive(folder,{signal}={}){
    // Reuse the exact browser manifest/name/size validation already used by LAN.
    Drop.formData(folder);check(signal);const parts=[],central=[];let offset=0,centralBytes=0;const entries=[...(folder.directories||[]).map(path=>({path:path+'/',file:null})),...folder.entries];
    for(const entry of entries)if(encoder.encode(entry.path).length>65535)throw new Drop.DropError('folder path exceeds the ZIP format limit');
    for(const entry of entries){check(signal);const name=encoder.encode(entry.path),file=entry.file,size=file?.size||0;let crc=0xffffffff;if(file)for(let at=0;at<size;at+=65536){const chunk=new Uint8Array(await file.slice(at,at+65536).arrayBuffer());check(signal);for(const byte of chunk)crc=table[(crc^byte)&255]^(crc>>>8);}crc=(crc^0xffffffff)>>>0;
      const extra=bytes(20,[[0,1,2],[2,16,2],[4,size,8],[12,size,8]]),local=bytes(30,[[0,0x04034b50],[4,45,2],[6,0x800,2],[14,crc],[18,0xffffffff],[22,0xffffffff],[26,name.length,2],[28,extra.length,2]]),extraCentral=bytes(28,[[0,1,2],[2,24,2],[4,size,8],[12,size,8],[20,offset,8]]),header=bytes(46,[[0,0x02014b50],[4,45,2],[6,45,2],[8,0x800,2],[16,crc],[20,0xffffffff],[24,0xffffffff],[28,name.length,2],[30,extraCentral.length,2],[38,file?0:0x10],[42,0xffffffff]]);
      parts.push(local,name,extra,...(file?[file]:[]));central.push(header,name,extraCentral);offset+=local.length+name.length+extra.length+size;centralBytes+=header.length+name.length+extraCentral.length;
    }
    const end=bytes(56,[[0,0x06064b50],[4,44,8],[12,45,2],[14,45,2],[24,entries.length,8],[32,entries.length,8],[40,centralBytes,8],[48,offset,8]]),locator=bytes(20,[[0,0x07064b50],[8,offset+centralBytes,8],[16,1]]),legacy=bytes(22,[[0,0x06054b50],[8,0xffff,2],[10,0xffff,2],[12,0xffffffff],[16,0xffffffff]]);check(signal);const result=new File([...parts,...central,end,locator,legacy],folder.name+'.zip',{type:'application/zip'});if(result.size>Drop.MAX_BYTES)throw new Drop.DropError('folder archive exceeds the existing 10 GB limit');return result;
  }
  return Object.freeze({archive});
});
