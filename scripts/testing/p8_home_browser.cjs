#!/usr/bin/env node
'use strict';
// Dependency-free real Edge/CDP fixture after the in-app Browser connection
// failed before JavaScript (missing sandboxPolicy). No real app/API/user profile.
const fs=require('node:fs'),path=require('node:path'),http=require('node:http');
const {spawn}=require('node:child_process'),{once}=require('node:events');
const assert=require('node:assert/strict'),crypto=require('node:crypto');
const root=path.resolve(__dirname,'../..'),web=path.join(root,'apps/windows/internal/ui/web');
const out=path.join(root,'build/p8-home-original-20261215','browser-'+new Date().toISOString().replace(/[:.]/g,'-'));
const edge='C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe';
const pause=ms=>new Promise(resolve=>setTimeout(resolve,ms));
async function main(){
  assert.ok(fs.existsSync(edge),'Existing Edge is required; no automatic install');
  fs.mkdirSync(out,{recursive:false});
  const owner=crypto.randomUUID(),profile=path.join(out,'profile');
  fs.writeFileSync(path.join(out,'owner.json'),JSON.stringify({owner,purpose:'isolated-synthetic-Home-reference-browser'}));
  const manifestSource=fs.readFileSync(path.join(root,'apps/windows/internal/ui/assets.go'),'utf8');
  const manifest=new Map([...manifestSource.matchAll(/"(\/[^"\n]+)"\s*:\s*"([^"\n]+)"/g)].map(m=>[m[1],m[2]]));
  assert.ok(manifest.has('/p8.html'));
  fs.writeFileSync(path.join(out,'public-asset-hashes.json'),JSON.stringify(Object.fromEntries([...manifest.keys()].map(url=>[url,crypto.createHash('sha256').update(fs.readFileSync(path.join(web,url.slice(1)))).digest('hex')])),null,2));
  const requests=[],pageErrors=[],checks=[],networkURLs=[];
  const server=http.createServer((req,res)=>{
    const url=new URL(req.url,'http://fixture.invalid');requests.push(url.pathname);
    const mime=manifest.get(url.pathname);
    if(!mime||/%|\\|\/\//.test(req.url)){res.writeHead(404);res.end();return;}
    res.writeHead(200,{'Content-Type':mime,'Cache-Control':'no-store','X-Content-Type-Options':'nosniff'});
    res.end(fs.readFileSync(path.join(web,url.pathname.slice(1))));
  });
  server.listen(0,'127.0.0.1');await once(server,'listening');
  const origin='http://127.0.0.1:'+server.address().port;
  const child=spawn(edge,['--headless=new','--no-first-run','--no-default-browser-check','--disable-background-networking','--disable-component-update','--remote-debugging-address=127.0.0.1','--remote-debugging-port=0','--user-data-dir='+profile,'about:blank'],{windowsHide:true,stdio:['ignore','ignore','pipe']});
  let browserDiagnostic='';child.stderr.on('data',data=>{if(browserDiagnostic.length<8192)browserDiagnostic+=data.toString().slice(0,8192-browserDiagnostic.length);});
  const completed=new Promise(resolve=>{child.once('exit',(code,signal)=>resolve({code,signal}));child.once('error',error=>resolve({error:error.message}));});
  let ws,send,success=false,failure;const pending=new Map(),protocol=[];let id=0;
  try{
    const active=path.join(profile,'DevToolsActivePort');
    for(let i=0;i<100&&!fs.existsSync(active);i++)await pause(100);
    assert.ok(fs.existsSync(active),'Owned Edge did not expose its local test endpoint');
    const port=Number(fs.readFileSync(active,'utf8').split('\n')[0]);assert.ok(port>0&&port<65536);
    const targets=await(await fetch('http://127.0.0.1:'+port+'/json/list')).json();
    const endpoint=targets.find(t=>t.type==='page').webSocketDebuggerUrl;
    assert.equal(new URL(endpoint).hostname,'127.0.0.1');
    ws=new WebSocket(endpoint);await new Promise((resolve,reject)=>{ws.onopen=resolve;ws.onerror=reject;});
    ws.onmessage=event=>{
      const value=JSON.parse(event.data);
      if(protocol.length<100)protocol.push({id:value.id,method:value.method,error:value.error});
      if(value.method==='Runtime.exceptionThrown')pageErrors.push(value.params.exceptionDetails.exception?.description||value.params.exceptionDetails.text);
      if(value.method==='Network.requestWillBeSent')networkURLs.push(value.params.request.url);
      if(value.id&&pending.has(value.id)){const item=pending.get(value.id);clearTimeout(item.timer);pending.delete(value.id);value.error?item.reject(Error(value.error.message)):item.resolve(value.result);}
    };
    send=(method,params={})=>new Promise((resolve,reject)=>{const n=++id,timer=setTimeout(()=>{pending.delete(n);reject(Error(method+' timed out'));},10000);pending.set(n,{resolve,reject,timer});protocol.push({sentId:n,sentMethod:method});ws.send(JSON.stringify({id:n,method,params}));});
    async function evaluate(expression){const result=await send('Runtime.evaluate',{expression,returnByValue:true,awaitPromise:true});assert.ok(!result.exceptionDetails,JSON.stringify(result.exceptionDetails));return result.result.value;}
    async function click(selector){const rect=await evaluate(`(()=>{const e=document.querySelector(${JSON.stringify(selector)});if(!e)throw Error('Missing control');e.scrollIntoView({block:'center'});const r=e.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2};})()`);for(const type of ['mousePressed','mouseReleased'])await send('Input.dispatchMouseEvent',{type,button:'left',clickCount:1,...rect});}
    async function clickText(label){const rect=await evaluate(`(()=>{const e=[...document.querySelectorAll('button')].find(e=>e.textContent.trim()===${JSON.stringify(label)}||e.getAttribute('aria-label')===${JSON.stringify(label)});if(!e)throw Error('Missing named control');e.scrollIntoView({block:'center'});const r=e.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2};})()`);for(const type of ['mousePressed','mouseReleased'])await send('Input.dispatchMouseEvent',{type,button:'left',clickCount:1,...rect});}
    async function key(key,code=key){
      const keyCode={Enter:13,Escape:27,Tab:9,ArrowLeft:37,ArrowUp:38,ArrowRight:39,ArrowDown:40,Home:36,End:35,' ':32}[key]||0;
      const details={key,code,windowsVirtualKeyCode:keyCode,nativeVirtualKeyCode:keyCode};
      await send('Input.dispatchKeyEvent',{type:'keyDown',...details,...(key==='Enter'?{text:'\r',unmodifiedText:'\r'}:{})});await send('Input.dispatchKeyEvent',{type:'keyUp',...details});
    }
    await send('Page.enable');await send('Runtime.enable');await send('Network.enable');
    await send('Network.setBlockedURLs',{urls:['https://*']});
    await send('Page.addScriptToEvaluateOnNewDocument',{source:`sessionStorage.setItem('nearmitra.local-session.v1',JSON.stringify({version:1,origin:location.origin,token:'${'0'.repeat(64)}',expires_at:'2099-01-01T00:00:00Z'}));`});
    await send('Emulation.setDeviceMetricsOverride',{width:1671,height:941,deviceScaleFactor:1,mobile:false});
    await send('Page.navigate',{url:origin+'/p8.html'});
    for(let i=0;i<100&&!await evaluate('!!document.querySelector(".nm-home-panels")');i++)await pause(30);
    assert.equal(await evaluate('document.querySelector("h1").textContent'),'Home');
    assert.equal(await evaluate('document.querySelectorAll(".nm-ref-nav-item").length'),19);
    assert.ok(await evaluate('[...document.querySelectorAll(".nm-ref-nav-item:not([aria-current])")].every(b=>b.disabled)'));
    assert.equal(await evaluate('document.querySelector(".nm-home-reference-badge").textContent'),'REFERENCE');
    checks.push('Home-only reference;19 sidebar entries, other screens held; fixtures visibly marked');
    const geometry=await evaluate('(()=>{const selectors={sidebar:".nm-ref-sidebar",header:".nm-ref-header",network:".nm-ref-modes",summary:".nm-ref-summaries",devices:".nm-home-devices",quick:".nm-home-quick",workspace:".nm-home-workspace",bottom:".nm-home-bottom",footer:".nm-ref-footer",assistant:".nm-assistant-launcher"};return Object.fromEntries(Object.entries(selectors).map(([k,s])=>{const r=document.querySelector(s).getBoundingClientRect();return [k,{x:r.x,y:r.y,width:r.width,height:r.height}];}));})()');
    const expected={sidebar:{x:0,y:0,width:280,height:941},header:{x:280,y:0,height:60},network:{x:292,y:68,width:998,height:47},summary:{x:292,y:125,height:66},devices:{x:292,y:202,width:812,height:392},quick:{x:1118,y:202,width:540,height:226},workspace:{x:1118,y:433,width:540,height:161},bottom:{x:292,y:604,height:235},footer:{x:292,y:869,height:49},assistant:{x:1579,y:795,width:72,height:72}};
    for(const [region,target]of Object.entries(expected))for(const [key,value]of Object.entries(target))assert.ok(Math.abs(geometry[region][key]-value)<=3,region+'.'+key+'='+geometry[region][key]+' expected '+value);
    fs.writeFileSync(path.join(out,'geometry.json'),JSON.stringify({measured:geometry,reference:expected,tolerancePixels:3},null,2));checks.push('native1671x941 region geometry matches original within3px');
    async function shot(name){await evaluate('document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))))');const result=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});fs.writeFileSync(path.join(out,name+'.png'),Buffer.from(result.data,'base64'));}
    const textMetrics=await evaluate('[...document.querySelectorAll(".nm-home-capability-list li")].map(n=>({text:n.textContent,width:n.clientWidth,scroll:n.scrollWidth,font:getComputedStyle(n).fontSize,weight:getComputedStyle(n).fontWeight,variation:getComputedStyle(n).fontVariationSettings}))');fs.writeFileSync(path.join(out,'text-metrics.json'),JSON.stringify(textMetrics,null,2));assert.ok(textMetrics.every(n=>n.scroll<=n.width+1),'Capability labels must fit without clipping');
    const iconPaint=await evaluate('[...document.querySelectorAll(".nm-ref-title svg,.nm-ref-summary svg,.nm-home-inspector-icon svg")].map(n=>{const p=n.querySelector("path"),r=n.getBoundingClientRect();return {id:n.dataset.icon,color:getComputedStyle(n).color,fill:p?getComputedStyle(p).fill:null,d:p?.getAttribute("d")?.length,rect:{x:r.x,y:r.y,w:r.width,h:r.height}}})');fs.writeFileSync(path.join(out,'icon-paint.json'),JSON.stringify(iconPaint,null,2));
    await shot('home-bahnschrift-1671x941');
    await evaluate('document.querySelector(".nm-ref-canvas").style.fontFamily="Segoe UI Variable Text, Segoe UI, sans-serif";document.querySelector(".nm-ref-canvas").style.fontVariationSettings="normal"');await shot('home-segoe-comparison-1671x941');
    await evaluate('document.querySelector(".nm-ref-canvas").style.fontFamily="";document.querySelector(".nm-ref-canvas").style.fontVariationSettings=""');
    assert.ok(await evaluate('document.querySelector(".nm-ref-brand svg").dataset.icon==="nearmitra-connect"'));
    assert.ok(await evaluate('[...document.querySelectorAll(".nm-ref-canvas svg.nm-icon")].every(n=>n.getAttribute("aria-hidden")==="true")'));checks.push('central SVGs include original connected-node brand and distinct Home glyphs');
    await click('[data-device-id="phone"]');assert.equal(await evaluate('document.querySelector(".nm-home-inspector h3").textContent'),'SM-M045F');
    await evaluate('document.querySelector(".nm-home-search input").focus()');await send('Input.insertText',{text:'Simulator'});
    assert.equal(await evaluate('[...document.querySelectorAll(".nm-home-device-row")].filter(n=>!n.hidden).length'),1);
    await evaluate('document.querySelector(".nm-home-search input").value="";document.querySelector(".nm-home-search input").dispatchEvent(new Event("input"))');
    await click('[data-device-id="pc"]');checks.push('device selection/inspector and search update reference fixtures only');
    assert.ok(await evaluate('[...document.querySelectorAll(".nm-home-resource,.nm-home-quick-tile,.nm-ref-mode")].every(n=>n.disabled)'));checks.push('capture,network,read and permission actions remain non-executable in reference view');
    await click('.nm-assistant-launcher');assert.equal(await evaluate('document.querySelector(".nm-assistant").hidden'),false);await key('Escape');assert.equal(await evaluate('document.querySelector(".nm-assistant").hidden'),true);assert.ok(await evaluate('document.activeElement.classList.contains("nm-assistant-launcher")'));checks.push('72px floating assistant opens/closes with keyboard focus return');
    for(const size of [{width:1200,height:780},{width:1920,height:1080}]){
      await send('Emulation.setDeviceMetricsOverride',{...size,deviceScaleFactor:1,mobile:false});await pause(100);
      assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth+1'));
      await shot('home-'+size.width+'x'+size.height);
    }checks.push('Windows desktop1200 and1920 viewports retain whole reference composition');
    assert.deepEqual(pageErrors,[]);assert.equal(requests.filter(p=>p.startsWith('/api/')).length,0);
    assert.ok(networkURLs.every(url=>url.startsWith(origin+'/')&&manifest.has(new URL(url).pathname)));checks.push('zero API,provider,capture,model or external-font requests; no JS exceptions');success=true;
  }catch(error){failure=error.stack;throw error;}
  finally{
    for(const item of pending.values()){clearTimeout(item.timer);item.reject(Error('Browser fixture closed'));}pending.clear();
    if(send&&ws?.readyState===WebSocket.OPEN){try{await send('Browser.close');}catch(_){}ws.close();}
    let stopped=await Promise.race([completed,pause(5000).then(()=>null)]);
    if(!stopped){child.kill();stopped=await Promise.race([completed,pause(5000).then(()=>null)]);}
    await new Promise(resolve=>server.close(resolve));
    const result={status:success&&stopped?'PASS':'FAIL',checks,failure,pageErrors,requestedAssets:requests,ownedBrowserRetired:!!stopped,profileRetained:true,fixtureApiRequests:requests.filter(p=>p.startsWith('/api/')).length,pageNetworkURLs:networkURLs,inAppBrowser:'BLOCKED before JS: missing sandboxPolicy; existing Edge/CDP isolated fallback',sourceManifestSHA256:crypto.createHash('sha256').update(manifestSource).digest('hex'),newDependencies:false,hardwareRealProfileOrApp:false,limitations:'Synthetic Windows Desktop browser fixture; no physical/native/deployed or screen-reader/OS-DPI certification'};
    fs.writeFileSync(path.join(out,'protocol-metadata.json'),JSON.stringify(protocol,null,2));fs.writeFileSync(path.join(out,'browser.stderr'),browserDiagnostic);
    fs.writeFileSync(path.join(out,'result.json'),JSON.stringify(result,null,2));console.log(JSON.stringify({status:result.status,evidence:path.relative(root,out),checks:checks.length,ownedBrowserRetired:result.ownedBrowserRetired}));
  }
}
main().catch(error=>{console.error(error.message);process.exitCode=1;});
