'use strict';
const {test}=require('node:test'),assert=require('node:assert/strict');
const Home=require('./home-controller.js');

test('footer slot identities remain stable across unknown, zero, maximum, stale and offline states',async()=>{
  const at='2026-12-16T10:00:00Z',now=Date.parse(at),ids=['desktop','devices','sessions','cpu','ram','disk','network','transport-security'];
  let percent=0,failed=false,offline=false;
  const response=(value,status=200)=>new Response(JSON.stringify(value),{status,headers:{'content-type':'application/json'}});
  const controller=Home.create({now:()=>now,setTimeout:()=>1,clearTimeout(){},fetch:async path=>{
    if(path.startsWith('/api/state'))return offline?response({},503):response({local_device:{name:'Owned test host'},peers:[],lan_devices:[],voice:{},cctv:{},logs:[]});
    if(path===Home.routes.status)return failed?response({},503):response({version:1,build_version:'Development',observed_at:at,cpu_used_pct:percent,ram_used_pct:percent,disk_used_pct:percent});
    if(path===Home.routes.workspace)return response({workspace:{version:1,available:true,observed_at:at,extension_capabilities:[],battery:{},scale:{}},peers:[]});
    if(path===Home.routes.extensions)return response({version:1,extension:{manifest:{id:'nearmitra.sample-device-simulator',name:'Bundled simulator'},installed:true,enabled:false}});
    throw Error('Unexpected test request');
  }});
  function check(){const model=controller.getSnapshot();assert.deepEqual(model.footer.items.map(item=>item.id),ids);assert.equal(new Set(model.footer.items.map(item=>item.id)).size,ids.length);assert.ok(Object.isFrozen(model.footer.items));return model;}
  try{
    check();await controller.connect();let model=check();assert.equal(model.footer.items.find(item=>item.id==='cpu').text,'CPU 0%');assert.equal(model.footer.items[0].text,'Connected · Local');assert.match(model.footer.items[0].tooltip,/HTTP loopback/);await controller.setMode('p2p');assert.equal(check().footer.items[0].text,'Connected · Local');
    percent=100;await controller.refresh();model=check();assert.equal(model.footer.items.find(item=>item.id==='ram').text,'RAM 100%');
    failed=true;await controller.refresh();model=check();assert.equal(model.footer.items.find(item=>item.id==='disk').state,'stale');assert.match(model.footer.items.find(item=>item.id==='disk').text,/100%.*stale/);
    offline=true;await controller.refresh();model=check();assert.equal(model.footer.items[0].state,'offline');assert.equal(model.footer.items[0].text,'Disconnected');
  }finally{controller.dispose();}
});

test('footer shows actual network kind and NearMitra rates without inventing an encryption cipher',async()=>{const at='2026-12-19T12:00:00Z',now=Date.parse(at);let transport={wanConnected:false},network='wifi';const c=Home.create({now:()=>now,getTransportState:()=>transport,setTimeout:()=>1,clearTimeout(){},fetch:async path=>{const value=path.startsWith('/api/state')?{local_device:{name:'PC'},peers:[],lan_devices:[],voice:{},cctv:{},logs:[],transfers:[{Active:true,Direction:'upload',SpeedMBps:1.5},{Active:true,Direction:'download',SpeedMBps:2}]}:path===Home.routes.status?{version:1,build_version:'Development',observed_at:at,network_type:network,network_state:'observed'}:path===Home.routes.workspace?{workspace:{version:1,available:true,observed_at:at,extension_capabilities:[],battery:{},scale:{}},peers:[]}:{version:1,extension:{manifest:{id:'nearmitra.sample-device-simulator'},installed:true,enabled:false}};return new Response(JSON.stringify(value),{headers:{'Content-Type':'application/json'}});}});try{await c.connect();let items=c.getSnapshot().footer.items;assert.match(items[0].text,/Wi-Fi/);assert.equal(items.find(i=>i.id==='network').text,'\u2191 1.5 MiB/s  \u2193 2.0 MiB/s');assert.match(items.find(i=>i.id==='transport-security').text,/plain TCP/);transport={wanConnected:true,wan:{cipher:null}};await c.refresh();items=c.getSnapshot().footer.items;assert.equal(items.find(i=>i.id==='transport-security').text,'WAN \u00b7 DTLS');transport={wanConnected:true,wan:{cipher:'TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256'}};await c.refresh();assert.equal(c.getSnapshot().footer.items.find(i=>i.id==='transport-security').text,'AES-128-GCM');network='PRIVATE_INTERFACE_NAME';await c.refresh();assert.doesNotMatch(c.getSnapshot().footer.items[0].text,/PRIVATE_INTERFACE_NAME/);}finally{c.dispose();}});
