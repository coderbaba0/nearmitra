(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUIChatDrop=factory();})(globalThis,()=>{
  'use strict';
  // A bounded local multipart manifest, not a ZIP/extraction or permission policy.
  // Bytes stay in browser File objects until a separate explicit upload action.
  const MANIFEST_BYTES=1<<20,MAX_BYTES=10000000000,encoder=new TextEncoder();
  const reserved=/^(?:con|prn|aux|nul|com[1-9¹²³]|lpt[1-9¹²³])(?:\.|$)/i;
  class DropError extends Error{constructor(code){super('The selected files or folder could not be prepared: '+code+'.');this.name='DropError';this.code=code;}}
  function component(value){if(typeof value!=='string'||!value||value.length>255||value==='.'||value==='..'||/[\\/:*?"<>|\u0000-\u001f\u007f]/.test(value)||/[. ]$/.test(value)||reserved.test(value))throw new DropError('invalid name');return value;}
  function relative(value){if(typeof value!=='string'||value.length>32760)throw new DropError('invalid path');const parts=value.split('/');for(const part of parts)component(part);return parts.join('/');}
  function check(signal){if(signal?.aborted)throw new DOMException('File selection cancelled','AbortError');}
  function fileValue(file){if(!(file instanceof Blob)||typeof file.name!=='string'||!Number.isSafeInteger(file.size)||file.size<0||file.size>MAX_BYTES)throw new DropError('invalid file');component(file.name);return file;}
  async function callback(entry,method,signal){check(signal);const value=await new Promise((resolve,reject)=>{try{entry[method](resolve,reject);}catch(error){reject(error);}});check(signal);return value;}
  function folder(name){component(name);return {name,entries:[],directories:[],seen:new Set(),bytes:0,manifestBytes:encoder.encode(name).length+64};}
  function addName(target,path,isDirectory){relative(path);const key=path.toLocaleLowerCase('en-US');if(target.seen.has(key))throw new DropError('duplicate path');target.seen.add(key);target.manifestBytes+=encoder.encode(JSON.stringify(path)).length+40;if(target.manifestBytes>MANIFEST_BYTES)throw new DropError('folder manifest is too large');if(isDirectory)target.directories.push(path);}
  function addFile(target,path,file){fileValue(file);addName(target,path,false);if(target.bytes>MAX_BYTES-file.size)throw new DropError('folder exceeds the existing 10 GB limit');target.bytes+=file.size;target.entries.push({path,file});}
  async function walk(entry,target,prefix,signal){
    check(signal);component(entry.name);const path=prefix?prefix+'/'+entry.name:entry.name;
    if(entry.isFile===true&&entry.isDirectory!==true){addFile(target,path,await callback(entry,'file',signal));return;}
    if(entry.isDirectory!==true||entry.isFile===true||typeof entry.createReader!=='function')throw new DropError('unsupported directory entry');
    addName(target,path,true);const reader=entry.createReader();if(!reader||typeof reader.readEntries!=='function')throw new DropError('unsupported directory reader');
    for(;;){const entries=await callback(reader,'readEntries',signal);if(!Array.isArray(entries))throw new DropError('invalid directory entries');if(!entries.length)break;for(const child of entries)await walk(child,target,path,signal);}
  }
  async function collect({dataTransfer=null,files=null,signal}={}){
    check(signal);const roots=[],loose=[],folders=[],topNames=new Set(),raw=Array.from(files||dataTransfer?.files||[]);
    // Resolve every browser entry in the drop event before its first await.
    if(dataTransfer&&dataTransfer.items){for(const item of Array.from(dataTransfer.items)){if(item.kind!=='file')continue;let entry=null;if(typeof item.webkitGetAsEntry==='function')entry=item.webkitGetAsEntry();else if(typeof item.getAsEntry==='function')entry=item.getAsEntry();if(entry)roots.push(entry);else{const file=item.getAsFile?.();if(file)loose.push(file);}}}
    const unique=name=>{component(name);const key=name.toLocaleLowerCase('en-US');if(topNames.has(key))throw new DropError('duplicate top-level name');topNames.add(key);};
    if(roots.length){for(const entry of roots){check(signal);unique(entry.name);if(entry.isDirectory===true){const target=folder(entry.name),reader=entry.createReader();if(!reader||typeof reader.readEntries!=='function')throw new DropError('unsupported directory reader');for(;;){const batch=await callback(reader,'readEntries',signal);if(!Array.isArray(batch))throw new DropError('invalid directory entries');if(!batch.length)break;for(const child of batch)await walk(child,target,'',signal);}folders.push(target);}else if(entry.isFile===true)loose.push(await callback(entry,'file',signal));else throw new DropError('unsupported directory entry');}}
    else if(!loose.length){
      const groups=new Map();for(const file of raw){check(signal);fileValue(file);const path=typeof file.webkitRelativePath==='string'?file.webkitRelativePath:'';if(!path){loose.push(file);continue;}const parts=relative(path).split('/');if(parts.length<2)throw new DropError('missing folder root');const name=parts.shift();let target=groups.get(name);if(!target){unique(name);target=folder(name);groups.set(name,target);}addFile(target,parts.join('/'),file);}folders.push(...groups.values());
    }
    // Native entries already claimed their top-level file names above.
    const entryFileNames=new Set(roots.filter(entry=>entry.isFile===true).map(entry=>entry.name.toLocaleLowerCase('en-US')));
    for(const file of loose){fileValue(file);if(entryFileNames.has(file.name.toLocaleLowerCase('en-US')))entryFileNames.delete(file.name.toLocaleLowerCase('en-US'));else unique(file.name);}
    check(signal);if(!loose.length&&!folders.length)throw new DropError('no files selected');
    return Object.freeze({files:Object.freeze(loose),folders:Object.freeze(folders.map(target=>Object.freeze({name:target.name,entries:Object.freeze(target.entries.map(Object.freeze)),directories:Object.freeze(target.directories)})))});
  }
  function formData(value){const name=component(value.name),entries=Array.from(value.entries||[]),directories=Array.from(value.directories||[]),body=new FormData(),paths=new Set(),manifest={version:1,name,files:[],directories};let total=0;
    for(const path of directories){relative(path);const key=path.toLocaleLowerCase('en-US');if(paths.has(key))throw new DropError('duplicate path');paths.add(key);}
    entries.forEach((entry,index)=>{relative(entry.path);fileValue(entry.file);const key=entry.path.toLocaleLowerCase('en-US');if(paths.has(key))throw new DropError('duplicate path');paths.add(key);if(total>MAX_BYTES-entry.file.size)throw new DropError('folder exceeds the existing 10 GB limit');total+=entry.file.size;manifest.files.push({path:entry.path,field:'file'+index,size:entry.file.size});});
    const encoded=JSON.stringify(manifest);if(encoder.encode(encoded).length>MANIFEST_BYTES)throw new DropError('folder manifest is too large');body.append('manifest',encoded);entries.forEach((entry,index)=>body.append('file'+index,entry.file,entry.file.name));return body;
  }
  return Object.freeze({collect,formData,relative,DropError,MANIFEST_BYTES,MAX_BYTES});
});
