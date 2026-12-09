'use strict';
const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync(__dirname+'/app.js','utf8');
const header='X-NearMitra-IOT-Storage-Notice';
const configLoadFailure='Fixture: hardware settings load did not confirm saved state.';
const configSaveFailure='Fixture: hardware settings save did not confirm saved state.';
const scheduleSaveFailure='Fixture: relay schedules save did not confirm saved state.';
const config={relays:['http://relay-fixture.invalid/power','','',''],sensor_url:'http://sensor-fixture.invalid/reading',nfc_url:'',scale_url:''};
const schedules=[
  {id:'timer / one',channel:1,power:true,at:'2030-05-06T07:08:00Z',status:'pending'},
  {id:'timer / one_off',channel:1,power:false,at:'2030-05-06T07:23:00Z',status:'pending'},
  {id:'cancelled',channel:2,power:true,at:'2030-05-06T09:00:00Z',status:'cancelled'}
];

// Empty means an observed healthy state; null means the response has no observation.
function response(data,{notice='',status=200,withHeaders=true}={}) {
  const result=new Response(typeof data==='string'?data:JSON.stringify(data),{
    status,headers:notice===null?{}:{[header]:notice}
  });
  if(withHeaders)return result;
  return {ok:result.ok,json:()=>result.json(),text:()=>result.text()};
}

// Only the DOM operations used by the IoT notices and schedule controls are needed.
// Text-only elements reject innerHTML so a markup-based notice cannot pass these tests.
function element(tagName='div',{value='',allowHTML=false}={}) {
  let text='',markup='',buttons=[];
  const node={tagName:tagName.toUpperCase(),value,style:{},dataset:{},attributes:{},children:[],parentNode:null,
    setAttribute(name,value){this.attributes[name]=String(value);},
    removeAttribute(name){delete this.attributes[name];},
    prepend(child){child.remove();child.parentNode=this;this.children.unshift(child);},
    remove(){if(this.parentNode){this.parentNode.children=this.parentNode.children.filter(child=>child!==this);this.parentNode=null;}},
    querySelector(selector){return this.querySelectorAll(selector)[0]||null;},
    querySelectorAll(selector){
      if(selector==='[data-iot-storage-notice]')return this.children.filter(child=>child.dataset.iotStorageNotice!==undefined);
      if(selector==='[data-cancel-timer]')return buttons;
      throw Error('Unexpected selector: '+selector);
    },
    get innerText(){return text;},set innerText(value){text=String(value);},
    get textContent(){return text;},set textContent(value){text=String(value);},
    get innerHTML(){return markup;},
    set innerHTML(value){
      assert.ok(allowHTML,'Notice text must not be inserted with innerHTML');
      markup=String(value);text='';
      for(const child of this.children)child.parentNode=null;
      this.children=[];
      buttons=Array.from(markup.matchAll(/data-cancel-timer="([^"]*)"/g),match=>{
        const button=element('button');button.dataset.cancelTimer=match[1];return button;
      });
    }
  };
  return node;
}

function browser(fetcher=async path=>response(path==='/api/iot/schedule'?[]:config)) {
  const elements=new Map(),calls=[],toasts=[],created=[];
  const add=(id,options={})=>{const node=element('div',options);elements.set(id,node);return node;};
  const status=add('iotConfigStatus'),list=add('relayScheduleList',{allowHTML:true});
  for(let channel=1;channel<=4;channel++){
    add('iotRelayURL'+channel,{value:config.relays[channel-1]});
    add(channel===1?'btnPumpToggle':`btnRelay${channel}Toggle`);
    add('btnRelayOff'+channel);
  }
  for(const [id,key] of [['iotSensorURL','sensor_url'],['iotNFCURL','nfc_url'],['iotScaleURL','scale_url']])add(id,{value:config[key]});
  add('pumpBadgeOnline');
  const context=vm.createContext({
    console,Response,performance:{now:()=>0},
    NearMitraChat:require('./chat-routing.js'),NearMitraCall:require('./nearby-call.js'),
    NearMitraAudioCapture:require('./audio-capture.js'),
    localStorage:{getItem:()=>null,setItem(){}},
    document:{activeElement:null,addEventListener(){},getElementById:id=>elements.get(id)||null,querySelectorAll:()=>[],
      createElement:tag=>{assert.equal(tag,'p','Passive notices must not add controls');const node=element(tag);created.push(node);return node;}},
    window:{addEventListener(){}},setInterval:()=>0,clearInterval(){},setTimeout,clearTimeout,
    captureToast:value=>toasts.push(value),
    fetch:async(path,options={})=>{
      const call={path,method:options.method||'GET'};
      if(options.body!==undefined)call.body=JSON.parse(options.body);
      calls.push(call);return fetcher(path,options,calls.length);
    }
  });
  vm.runInContext(source,context,{filename:'app.js'});
  vm.runInContext('showToast=captureToast;resourceLoads=0;loadResourceWorkspace=async()=>{resourceLoads++;};',context);
  const run=code=>vm.runInContext(code,context);
  return {run,add,calls,toasts,status,list,created,elements,
    notice:()=>list.querySelector('[data-iot-storage-notice]'),
    health:()=>JSON.parse(run('JSON.stringify(iotStorageNotices)'))};
}

test('cached configuration HTTP 200 displays its last load failure without losing cached controls',async()=>{
  const e=browser(path=>response(path==='/api/iot/config'?config:[],{notice:path==='/api/iot/config'?configLoadFailure:''}));
  await e.run('loadIotConfiguration()');
  assert.equal(e.status.innerText,configLoadFailure);
  assert.equal(e.elements.get('iotRelayURL1').value,config.relays[0]);
  assert.equal(e.elements.get('iotSensorURL').value,config.sensor_url);
  assert.equal(e.elements.get('btnPumpToggle').disabled,false);
  assert.equal(e.elements.get('btnRelay2Toggle').disabled,true);
  assert.deepEqual(e.calls,[{path:'/api/iot/config',method:'GET'},{path:'/api/iot/schedule',method:'GET'}]);
  assert.deepEqual(e.toasts,[]);
});

test('explicit empty headers clear their own old notice and preserve the other file notice',async()=>{
  let configReads=0,scheduleReads=0;
  const e=browser(path=>{
    if(path==='/api/iot/config')return response(config,{notice:++configReads===1?configLoadFailure:''});
    return response(schedules,{notice:++scheduleReads===1?scheduleSaveFailure:''});
  });
  await e.run('loadIotConfiguration()');
  assert.deepEqual(e.health(),{config:configLoadFailure,schedule:scheduleSaveFailure});
  await e.run("iotRequest('/api/iot/config')");
  assert.equal(e.status.innerText,'');
  assert.equal(e.notice().textContent,scheduleSaveFailure);
  await e.run('loadRelaySchedules()');
  assert.equal(e.notice(),null);
  assert.deepEqual(e.health(),{config:'',schedule:''});
  assert.equal(e.calls.length,4);
  assert.deepEqual(e.toasts,[]);
});

for(const absent of [
  {name:'missing optional header',code:'{headers:{get:()=>null}}'},
  {name:'undefined header result',code:'{headers:{get:()=>undefined}}'},
  {name:'no headers API',code:'{}'}
]) {
  test(`${absent.name} preserves prior file notices without passive DOM changes or requests`,()=>{
    const e=browser(()=>{throw Error('Passive rendering must not fetch');});
    e.run(`observeIotStorage('/api/iot/config',{headers:{get:()=>${JSON.stringify(configLoadFailure)}}});
      observeIotStorage('/api/iot/schedule',{headers:{get:()=>${JSON.stringify(scheduleSaveFailure)}}});`);
    const notice=e.notice(),created=e.created.length;
    e.run(`observeIotStorage('/api/iot/config',${absent.code});observeIotStorage('/api/iot/schedule',${absent.code});`);
    assert.equal(e.status.innerText,configLoadFailure);
    assert.equal(e.notice(),notice);
    assert.equal(e.created.length,created);
    assert.deepEqual(e.health(),{config:configLoadFailure,schedule:scheduleSaveFailure});
    assert.deepEqual(e.calls,[]);
    assert.deepEqual(e.toasts,[]);
  });
}

for(const outcome of ['missing','unknown']) {
  test(`${outcome} storage headers remain visible alongside current-session config and schedules`,async()=>{
    const suffix=outcome==='missing'?'file was not found; current-session data is shown.':'storage has not been checked; current-session data is shown.';
    const configNotice='Hardware settings '+suffix,scheduleNotice='Relay schedules '+suffix;
    const e=browser(path=>response(path==='/api/iot/config'?config:schedules,{notice:path==='/api/iot/config'?configNotice:scheduleNotice}));
    await e.run('loadIotConfiguration()');
    assert.equal(e.status.innerText,configNotice);
    assert.equal(e.notice().textContent,scheduleNotice);
    assert.match(e.list.innerHTML,/CH-1/);
    assert.equal(e.list.querySelectorAll('[data-cancel-timer]').length,1);
    assert.equal(e.calls.length,2);
    assert.deepEqual(e.toasts,[]);
  });
}

test('hostile storage headers are text in both notice locations',async()=>{
  const hostile='<img src=x onerror="private_fixture()"> & <script>private_fixture()</script>';
  const e=browser(path=>response(path==='/api/iot/config'?config:schedules,{notice:hostile}));
  await e.run('loadIotConfiguration()');
  assert.equal(e.status.innerText,hostile);
  assert.equal(e.notice().textContent,hostile);
  assert.equal(e.notice().attributes.role,'status');
  assert.equal(e.notice().className,'hw-card-desc');
  assert.equal(e.list.innerHTML.includes(hostile),false);
  assert.equal(e.list.querySelectorAll('[data-cancel-timer]').length,1);
  assert.ok(e.created.every(node=>node.tagName==='P'));
  assert.equal(e.calls.length,2);
});

test('passive schedule notices preserve rows and existing cancel buttons without requests or new controls',async()=>{
  const e=browser(()=>response(schedules));
  await e.run('loadRelaySchedules()');
  const rows=e.list.innerHTML,button=e.list.querySelectorAll('[data-cancel-timer]')[0],onclick=button.onclick;
  const calls=e.calls.length;
  e.run(`observeIotStorage('/api/iot/schedule',{headers:{get:()=>${JSON.stringify(scheduleSaveFailure)}}});renderIotScheduleStorageNotice();`);
  assert.equal(e.list.innerHTML,rows);
  assert.equal(e.list.querySelectorAll('[data-cancel-timer]')[0],button);
  assert.equal(button.onclick,onclick);
  assert.equal(e.list.querySelectorAll('[data-iot-storage-notice]').length,1);
  assert.equal(e.notice().textContent,scheduleSaveFailure);
  assert.equal(e.calls.length,calls);
  assert.deepEqual(e.toasts,[]);
  assert.ok(e.created.every(node=>node.tagName==='P'));
});

test('failed schedule cancel updates passive notice and retains controls without reload or retry',async()=>{
  const e=browser((path,options)=>options.method==='DELETE'
    ?response('Schedule cancellation could not be saved',{status:400,notice:scheduleSaveFailure})
    :response(schedules));
  await e.run('loadRelaySchedules()');
  const rows=e.list.innerHTML,button=e.list.querySelectorAll('[data-cancel-timer]')[0];
  await button.onclick();
  assert.equal(e.notice().textContent,scheduleSaveFailure);
  assert.equal(e.list.innerHTML,rows);
  assert.equal(e.list.querySelectorAll('[data-cancel-timer]')[0],button);
  assert.deepEqual(e.calls,[{path:'/api/iot/schedule',method:'GET'},
    {path:'/api/iot/schedule?id=timer%20%2F%20one',method:'DELETE'}]);
  assert.deepEqual(e.toasts,['Schedule cancellation could not be saved']);
});

test('failed config save exposes its storage notice without making follow-up requests',async()=>{
  const e=browser(()=>response('Could not save settings',{status:400,notice:configSaveFailure}));
  await e.run('saveIotConfiguration()');
  assert.equal(e.status.innerText,'Could not save settings '+configSaveFailure);
  assert.deepEqual(e.calls,[{path:'/api/iot/config',method:'POST',body:config}]);
  assert.equal(e.run('resourceLoads'),0);
  assert.deepEqual(e.toasts,[]);
});

test('invalid config save without an observation preserves prior storage notices',async()=>{
  const e=browser(()=>response('Invalid device configuration fixture',{status:400,notice:null}));
  e.run(`observeIotStorage('/api/iot/config',{headers:{get:()=>${JSON.stringify(configLoadFailure)}}});
    observeIotStorage('/api/iot/schedule',{headers:{get:()=>${JSON.stringify(scheduleSaveFailure)}}});`);
  const notice=e.notice();
  await e.run('saveIotConfiguration()');
  assert.equal(e.status.innerText,'Invalid device configuration fixture '+configLoadFailure);
  assert.equal(e.notice(),notice);
  assert.deepEqual(e.health(),{config:configLoadFailure,schedule:scheduleSaveFailure});
  assert.deepEqual(e.calls,[{path:'/api/iot/config',method:'POST',body:config}]);
  assert.equal(e.run('resourceLoads'),0);
  assert.deepEqual(e.toasts,[]);
});

test('invalid schedule cancel without an observation preserves prior notice and existing rows',async()=>{
  const e=browser((path,options)=>options.method==='DELETE'
    ?response('Invalid schedule identifier fixture',{status:400,notice:null})
    :response(schedules,{notice:scheduleSaveFailure}));
  await e.run('loadRelaySchedules()');
  const notice=e.notice(),rows=e.list.innerHTML,button=e.list.querySelectorAll('[data-cancel-timer]')[0];
  await button.onclick();
  assert.equal(e.notice(),notice);
  assert.equal(e.list.innerHTML,rows);
  assert.equal(e.list.querySelectorAll('[data-cancel-timer]')[0],button);
  assert.equal(e.health().schedule,scheduleSaveFailure);
  assert.deepEqual(e.calls,[{path:'/api/iot/schedule',method:'GET'},
    {path:'/api/iot/schedule?id=timer%20%2F%20one',method:'DELETE'}]);
  assert.deepEqual(e.toasts,['Invalid schedule identifier fixture']);
});

for(const compatibility of [
  {name:'observed empty header',notice:'',withHeaders:true},
  {name:'legacy absent optional header',notice:null,withHeaders:true},
  {name:'legacy no headers API',notice:null,withHeaders:false}
]) {
  test(`config save retains POST then config/schedule GET sequence with ${compatibility.name}`,async()=>{
    const e=browser(path=>response(path==='/api/iot/schedule'?[]:config,compatibility));
    e.elements.get('iotRelayURL1').value='  '+config.relays[0]+'  ';
    e.elements.get('iotSensorURL').value=' '+config.sensor_url+' ';
    await e.run('saveIotConfiguration()');
    assert.deepEqual(e.calls,[{path:'/api/iot/config',method:'POST',body:config},
      {path:'/api/iot/config',method:'GET'},{path:'/api/iot/schedule',method:'GET'}]);
    assert.equal(e.status.innerText,'Device connections saved');
    assert.equal(e.notice(),null);
    assert.equal(e.list.innerHTML,'No relay schedules');
    assert.equal(e.run('resourceLoads'),1);
    assert.deepEqual(e.health(),{config:'',schedule:''});
    assert.deepEqual(e.toasts,[]);
  });
}

test('configuration notice rendering is passive and needs no schedule container',()=>{
  const e=browser(()=>{throw Error('Passive rendering must not fetch');});
  e.elements.delete('relayScheduleList');
  e.run(`observeIotStorage('/api/iot/config',{headers:{get:()=>${JSON.stringify(configLoadFailure)}}});renderIotScheduleStorageNotice();`);
  assert.equal(e.status.innerText,configLoadFailure);
  assert.deepEqual(e.calls,[]);
  assert.deepEqual(e.toasts,[]);
  assert.deepEqual(e.created,[]);
});

for(const sensorNotice of [null,'','Unrelated response must not become file health']) {
  const description=sensorNotice===null?'without a storage header':sensorNotice===''?'with an empty storage header':'with a nonempty storage header';
  test(`gateway and phone sensor reads ${description} preserve both file notices`,async()=>{
    const e=browser(path=>response(path==='/api/iot/sensors/poll'?{sensors:{}}:{moisture_pct:42,temp_c:20,humidity_pct:60},
      {notice:sensorNotice}));
    e.run(`observeIotStorage('/api/iot/config',{headers:{get:()=>${JSON.stringify(configLoadFailure)}}});
      observeIotStorage('/api/iot/schedule',{headers:{get:()=>${JSON.stringify(scheduleSaveFailure)}}});`);
    const notice=e.notice();
    await e.run('pollSensorData()');
    await e.run('pollRemoteSensors()');
    assert.equal(e.status.innerText,configLoadFailure);
    assert.equal(e.notice(),notice);
    assert.deepEqual(e.health(),{config:configLoadFailure,schedule:scheduleSaveFailure});
    assert.deepEqual(e.calls,[{path:'/api/iot/poll',method:'GET'},{path:'/api/iot/sensors/poll',method:'GET'}]);
    assert.deepEqual(e.toasts,[]);
  });
}
