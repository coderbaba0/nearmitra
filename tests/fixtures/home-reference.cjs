'use strict';
// Isolated visual-test data from 01_Home_Original.png. No production module
// imports this file, and it is never embedded or served by the Go application.
const resources=[['camera','Camera'],['audio','Mic'],['speaker','Speaker'],['desktop','Screen'],['flashlight','Flashlight'],['nfc','NFC'],['proximity','Proximity'],['protocols','Sensors'],['folder','Files']].map(([icon,label])=>({id:icon,icon,label,state:'active'}));
const model={
  schemaVersion:1,version:'v0.19',
  summaries:{
    devices:{value:'4',detail:'(4 Online)',state:'active'},
    resources:{value:'',detail:'Camera · Mic · Audio · Screen · Sensors',state:'active'},
    sessions:{value:'2',detail:'(Running)',state:'active'},
    extensions:{value:'3',detail:'(Enabled)',state:'active'}
  },
  devices:{state:'active',groups:[{id:'mine',label:'My Devices (2)',icon:'devices'},{id:'team',label:'Team Devices (1)',icon:'groups'},{id:'adapters',label:'External Adapters (2)',icon:'extensions'}],items:[
    {id:'pc',group:'mine',name:'This PC',platform:'Windows 11',detail:'Online · You',icon:'laptop',inspectorIcon:'windows',trailing:['desktop','speaker'],address:'192.168.1.24',online:true,trust:{state:'active',label:'Trusted'},resourcesState:'active',resources},
    {id:'phone',group:'mine',name:'SM-M045F',platform:'Android 14',detail:'Online · Trusted',icon:'phone',trailing:['camera','audio'],address:'192.168.1.25',online:true,trust:{state:'active',label:'Trusted'},resourcesState:'active',resources},
    {id:'team',group:'team',name:'K82001',platform:'Android 13',detail:'Online · Trusted',icon:'phone',trailing:['camera','audio'],address:'192.168.1.26',online:true,trust:{state:'active',label:'Trusted'},resourcesState:'active',resources},
    {id:'camera',group:'adapters',name:'USB Camera',platform:'',detail:'Adapter · Ready',icon:'camera',trailing:[],online:true,trust:{state:'active',label:'Trusted'},resourcesState:'active',resources:[resources[0]]},
    {id:'simulator',group:'adapters',name:'Temp Simulator',platform:'',detail:'Extension · Read-only',icon:'protocols',trailing:[],online:true,trust:{state:'active',label:'Trusted'},resourcesState:'active',resources:[resources[7]]}
  ]},
  quickActions:{state:'active',items:[['Chat','chat'],['Send Files','document'],['Camera','camera'],['Screen','desktop'],['Phone Mic','phone-mic'],['PC Audio','speaker'],['Call','call',true],['More','more',true]].map(([label,icon,wide],index)=>({id:'action-'+index,label,icon,wide:!!wide,reason:'Isolated reference fixture. No controller action is connected.'}))},
  savedWorkspace:{state:'active',items:[
    {id:'temperature',view:'workspace',icon:'temperature',title:'Temperature (Simulator)',detail:'Source: temp-sim  |  Last read: 10:42 PM',source:'temp-sim',observedAt:'10:42 PM',status:'Read',state:'active',value:'28.6 °C'},
    {id:'lab',view:'workspace',icon:'lab',title:'Lab Job Status (Adapter)',detail:'Source: lab-job  |  Last read: 10:39 PM',source:'lab-job',observedAt:'10:39 PM',status:'Stale',state:'stale',value:'Running'},
    {id:'agent',view:'agent',icon:'ai',title:'Saved context only',detail:'Reference fixture · No model request',status:'Read-only',state:'active',value:'Fixture'}
  ]},
  capabilities:{state:'active',implementedCount:20,plannedCount:12,
    implemented:['Device discovery & trust pairing','Multi-device resource sharing','P2P & LAN communication','File transfer & real-time chat'].map((label,index)=>({id:'implemented-'+index,label,state:'active'})),
    planned:['Distributed compute (CPU/GPU)','Multi-camera (3D / depth / fusion)','MSP Agent (behavior learning)','On-device AI models & automation'].map((label,index)=>({id:'planned-'+index,label,state:'planned'}))
  },
  sessions:{state:'active',count:2,items:[
    {id:'camera',icon:'camera',title:'Camera Stream',detail:'SM-M045F → This PC',status:'Running',state:'active'},
    {id:'audio',icon:'speaker',title:'Audio Output',detail:'This PC → SM-M045F',status:'Running',state:'active'},
    {id:'multi',icon:'devices',title:'Multi-Device Session',detail:'Combine multiple devices',status:'Planned',state:'planned',planned:true}
  ]},
  recentActivity:{state:'active',items:[
    {id:'temperature',icon:'check',label:'Saved: Temperature = 28.6 °C',time:'10:42 PM',state:'active'},
    {id:'job',icon:'check',label:'Lab job status: running',time:'10:39 PM',state:'active'},
    {id:'device',icon:'info',label:'Device K82001 connected',time:'10:35 PM',state:'unknown'},
    {id:'mcp',icon:'info',label:'MCP tool accessed: read_resource',time:'10:33 PM',state:'unknown'}
  ]},
  footer:{items:[
    {text:'NearMitra Service: Running',state:'active'},{text:'Devices: 4 Online'},{text:'Sessions: 2'},{text:'Adapters: 2'},{text:'Extensions: 3'},
    {text:'CPU 18%',icon:'chip'},{text:'RAM 41%',icon:'memory'},{text:'Storage 24%',icon:'drive'},{text:'1.2 MB/s',icon:'upload'},{text:'0.8 MB/s',icon:'download'}
  ]}
};
function freeze(value){if(value&&typeof value==='object'&&!Object.isFrozen(value)){for(const child of Object.values(value))freeze(child);Object.freeze(value);}return value;}
module.exports=freeze(model);
