(function(root,factory){if(typeof module==='object'&&module.exports)module.exports=factory();else root.NearMitraUITransferObservations=factory();})(globalThis,()=>{
  'use strict';
  const finite=v=>typeof v==='number'&&Number.isFinite(v)&&v>=0;
  function formatRate(value){if(!finite(value))return '\u2014';if(value>=1048576)return (value/1048576).toFixed(1)+' MiB/s';if(value>=1024)return (value/1024).toFixed(value>=102400?0:1)+' KiB/s';return Math.round(value)+' B/s';}
  function create(){
    const samples=new Map();let latest={upload:0,download:0,active:false,available:false};
    function observe(lan=[],wan=[],at=0,connected=false){
      if(!connected||!finite(at)){samples.clear();return latest=Object.freeze({upload:null,download:null,active:false,available:false});}
      let upload=0,download=0,uploadUnknown=false,downloadUnknown=false,active=false;const used=new Set();
      for(const item of Array.isArray(lan)?lan:[]){if(item?.Active!==true||!['upload','download'].includes(item.Direction))continue;active=true;if(finite(item.SpeedMBps)){if(item.Direction==='upload')upload+=item.SpeedMBps*1048576;else download+=item.SpeedMBps*1048576;}else if(item.Direction==='upload')uploadUnknown=true;else downloadUnknown=true;}
      for(const item of Array.isArray(wan)?wan.slice(0,2):[]){if(!item||!['outgoing','incoming'].includes(item.direction)||typeof item.id!=='string'||!finite(item.bytes))continue;active=true;const key=JSON.stringify([item.id,item.peerId,item.direction,item.startedAt]);used.add(key);let old=samples.get(key);if(!old||item.bytes<old.bytes||at<old.at){old={bytes:item.bytes,at,rate:null};samples.set(key,old);}else if(at-old.at>=250){old.rate=(item.bytes-old.bytes)*1000/(at-old.at);old.bytes=item.bytes;old.at=at;}
        const speed=at-old.at>3000?0:old.rate;if(finite(speed)){if(item.direction==='outgoing')upload+=speed;else download+=speed;}else if(item.direction==='outgoing')uploadUnknown=true;else downloadUnknown=true;
      }
      for(const key of samples.keys())if(!used.has(key))samples.delete(key);latest=Object.freeze({upload:uploadUnknown?null:upload,download:downloadUnknown?null:download,active,available:true});return latest;
    }
    return Object.freeze({observe,getSnapshot:()=>latest,clear(){samples.clear();latest=Object.freeze({upload:null,download:null,active:false,available:false});}});
  }
  return Object.freeze({create,formatRate});
});
