#!/usr/bin/env node
'use strict';
// Dependency-free real Edge/CDP fixture after the in-app Browser connection
// failed before JavaScript (missing sandboxPolicy). No real app/API/user profile.
const fs=require('node:fs'),path=require('node:path'),http=require('node:http');
const {spawn}=require('node:child_process'),{once}=require('node:events');
const assert=require('node:assert/strict'),crypto=require('node:crypto');
const root=path.resolve(__dirname,'../..'),web=path.join(root,'apps/windows/internal/ui/web');
const out=path.join(root,'build/p8-a-visual-completion-20261215','browser-'+new Date().toISOString().replace(/[:.]/g,'-'));
const edge='C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe';
const pause=ms=>new Promise(resolve=>setTimeout(resolve,ms));
async function main(){
  assert.ok(fs.existsSync(edge),'Existing Edge is required; no automatic install');
  fs.mkdirSync(out,{recursive:false});
  const owner=crypto.randomUUID(),profile=path.join(out,'profile');
  fs.writeFileSync(path.join(out,'owner.json'),JSON.stringify({owner,purpose:'isolated-synthetic-P8-browser'}));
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
    await send('Network.setBlockedURLs',{urls:['https://*','http://fonts.googleapis.com/*']});
    // Only synthetic fixture authority, never valid against a production server.
    await send('Page.addScriptToEvaluateOnNewDocument',{source:`sessionStorage.setItem('nearmitra.local-session.v1',JSON.stringify({version:1,origin:location.origin,token:'${'0'.repeat(64)}',expires_at:'2099-01-01T00:00:00Z'}));`});
    await send('Emulation.setDeviceMetricsOverride',{width:1200,height:780,deviceScaleFactor:1,mobile:false});
    await send('Page.navigate',{url:origin+'/p8.html'});
    for(let i=0;i<100&&!await evaluate('!!document.querySelector(".nm-assistant-launcher")');i++)await pause(30);
    assert.equal(await evaluate('document.querySelectorAll(".nm-nav-item").length'),20);
    assert.equal(await evaluate('document.querySelector(".nm-assistant").hidden'),true);checks.push('20 screens; assistant initially collapsed');
    await click('.nm-assistant-launcher');assert.equal(await evaluate('document.activeElement.textContent'),'Close assistant');
    await click('.nm-assistant button:nth-last-child(2)');
    assert.ok(await evaluate('document.querySelector(".nm-assistant").getBoundingClientRect().width')>380);
    await key('Escape');assert.equal(await evaluate('document.querySelector(".nm-assistant").hidden'),true);
    assert.ok(await evaluate('document.activeElement.classList.contains("nm-assistant-launcher")'));checks.push('actual pointer open/resize; Escape and focus return');
    await evaluate('document.querySelector(".nm-search").focus()');await send('Input.insertText',{text:'camera'});
    assert.deepEqual(await evaluate('[...document.querySelectorAll(".nm-nav-item")].map(n=>n.dataset.page)'),['camera']);
    await click('[data-page="camera"]');assert.equal(await evaluate('document.querySelector("h1").textContent'),'Camera and Screen');
    await evaluate('document.querySelector(".nm-search").value="";document.querySelector(".nm-search").dispatchEvent(new Event("input"))');
    for(const page of require('../../apps/windows/internal/ui/web/shell/navigation.js').pages){await click('[data-page="'+page.id+'"]');assert.equal(await evaluate('document.querySelector("h1").textContent'),page.label);}
    await click('[data-page="home"]');checks.push('search and all20 actual navigation clicks; one selected page');
    await evaluate(`(()=>{const n=NearMitraUIComponents.card(document,'<img src=x onerror=alert(1)>','<script>window.poison=true</script>');n.id='poison';document.querySelector('.nm-page-content').append(n);})()`);
    assert.equal(await evaluate('document.querySelectorAll("#poison img,#poison script").length'),0);
    assert.equal(await evaluate('window.poison===true'),false);await evaluate('document.getElementById("poison").remove()');checks.push('untrusted labels remain inert DOM text');
    const contrast=(a,b)=>{const lum=c=>{const rgb=c.match(/[\d.]+/g).slice(0,3).map(x=>{const v=Number(x)/255;return v<=.04045?v/12.92:((v+.055)/1.055)**2.4;});return rgb[0]*.2126+rgb[1]*.7152+rgb[2]*.0722;};const x=lum(a),y=lum(b);return(Math.max(x,y)+.05)/(Math.min(x,y)+.05);};
    for(const theme of ['dark','light']){
      if(theme==='light')await click('[data-action="theme"]');
      const palette=await evaluate('(()=>{const s=getComputedStyle(document.querySelector(".nm-card")),p=getComputedStyle(document.querySelector(".nm-description"));return {text:s.color,background:s.backgroundColor,muted:p.color,flat:s.backgroundImage};})()');
      assert.ok(contrast(palette.text,palette.background)>=4.5);assert.ok(contrast(palette.muted,palette.background)>=4.5);assert.equal(palette.flat,'none');
      const screenshot=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});fs.writeFileSync(path.join(out,'home-'+theme+'.png'),Buffer.from(screenshot.data,'base64'));
    }checks.push('dark/light measured text contrast >=4.5; flat cards; no remote font dependency');
    await send('Emulation.setEmulatedMedia',{features:[{name:'prefers-reduced-motion',value:'reduce'}]});
    assert.equal(await evaluate('matchMedia("(prefers-reduced-motion: reduce)").matches'),true);
    const matrix=[{width:1024,height:768,scale:1},{width:1920,height:1080,scale:1},{width:3840,height:2160,scale:1},{width:960,height:624,scale:1.25},{width:800,height:520,scale:1.5},{width:600,height:390,scale:2},{width:360,height:740,scale:1}];
    for(const size of matrix){
      await send('Emulation.setDeviceMetricsOverride',{width:size.width,height:size.height,deviceScaleFactor:size.scale,mobile:false});
      assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth'),'Horizontal overflow at '+size.width);
    }checks.push('7 effective CSS viewport/DPI simulations; no horizontal overflow; actual OS/browser zoom not certified');
    await click('.nm-menu');assert.equal(await evaluate('document.querySelector("#nm-preview").dataset.navigation'),'open');
    await click('[data-page="settings"]');assert.equal(await evaluate('document.activeElement.id'),'nm-main');checks.push('narrow navigation and page focus');
    const collapsedTree=await send('Accessibility.getFullAXTree');
    assert.ok(collapsedTree.nodes.some(n=>n.role?.value==='main'));
    assert.ok(!collapsedTree.nodes.some(n=>n.role?.value==='navigation'&&n.name?.value==='Main navigation'),'Collapsed narrow navigation must not stay interactive');
    await click('.nm-menu');
    const tree=await send('Accessibility.getFullAXTree');
    assert.ok(tree.nodes.some(n=>n.role?.value==='navigation'&&n.name?.value==='Main navigation'));await key('Escape');
    await evaluate('(()=>{const r=document.createRange();r.selectNodeContents(document.querySelector(".nm-description"));const s=getSelection();s.removeAllRanges();s.addRange(r);})()');
    assert.ok((await evaluate('getSelection().toString()')).length>10);checks.push('browser accessibility landmarks and selectable text; not screen-reader certification');
    await send('Emulation.setDeviceMetricsOverride',{width:1200,height:780,deviceScaleFactor:1,mobile:false});
    await click('[data-page="home"]');
    assert.equal(await evaluate('document.querySelectorAll(".nm-nav-item > svg.nm-icon").length'),20);
    assert.equal(await evaluate('document.querySelectorAll(".nm-nav-icon").length'),0);
    assert.ok(await evaluate('[...document.querySelectorAll(".nm-icon-button")].every(n=>!!n.getAttribute("aria-label"))'));
    assert.equal(await evaluate('document.querySelector(".nm-brand svg").dataset.icon'),'nearmitra-mark');
    assert.equal(await evaluate('document.querySelector(".nm-assistant-launcher rect").getAttribute("width")'),'16');
    assert.equal(await evaluate('document.querySelector(".nm-assistant-launcher rect").getAttribute("height")'),'13');
    checks.push('20 Fluent navigation glyphs; custom brand/assistant; named icon buttons; no letter placeholders');
    await send('Emulation.setEmulatedMedia',{features:[{name:'forced-colors',value:'active'},{name:'prefers-reduced-motion',value:'reduce'}]});
    const forced=await evaluate('(()=>{const icon=document.querySelector(".nm-nav-item[aria-current] svg"),s=getComputedStyle(icon),b=getComputedStyle(document.querySelector(".nm-sidebar"));return {active:matchMedia("(forced-colors: active)").matches,color:s.color,background:b.backgroundColor,width:icon.getBoundingClientRect().width};})()');
    assert.equal(forced.active,true);assert.ok(forced.width>=20);assert.ok(contrast(forced.color,forced.background)>=3);checks.push('forced-colors selected icon remains visible with measured contrast>=3');
    await send('Emulation.setEmulatedMedia',{features:[]});
    await send('Page.navigate',{url:origin+'/components.html'});
    for(let i=0;i<100&&!await evaluate('!!document.querySelector(".nm-showcase")');i++)await pause(30);
    assert.equal(await evaluate('document.querySelectorAll(".nm-showcase").length'),1);
    assert.ok((await evaluate('document.querySelector(".nm-showcase-intro").textContent')).includes('synthetic'));
    const field=await evaluate('(()=>{const e=document.querySelector("[aria-invalid=true]");return {described:e.getAttribute("aria-describedby"),label:document.querySelector("label[for="+JSON.stringify(e.id)+"]")?.textContent};})()');
    assert.ok(field.described&&field.label);checks.push('labeled fields/error-help association; synthetic showcase');
    await evaluate('document.querySelector("[role=switch]").focus()');await key(' ','Space');
    assert.equal(await evaluate('document.querySelector("[role=switch]").getAttribute("aria-checked")'),'false');
    await evaluate('document.querySelector("[role=tab]").focus()');await key('ArrowRight');
    assert.equal(await evaluate('document.querySelector("[role=tab][aria-selected=true]").textContent'),'Summary');
    await key('Enter');assert.equal(await evaluate('document.querySelector("[role=tab][aria-selected=true]").textContent'),'Details');checks.push('switch via keyboard; manual tab focus separate from activation');
    await clickText('Open example dialog');assert.equal(await evaluate('document.activeElement.textContent'),'Cancel');
    for(let i=0;i<6;i++){await key('Tab');assert.ok(await evaluate('document.querySelector("dialog[open]").contains(document.activeElement)'));}
    const modalImage=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});fs.writeFileSync(path.join(out,'dialog-dark.png'),Buffer.from(modalImage.data,'base64'));
    await key('Escape');assert.equal(await evaluate('document.querySelectorAll("dialog[open]").length'),0);assert.equal(await evaluate('document.activeElement.textContent'),'Open example dialog');checks.push('native modal cancel-first, real Tab containment, Escape and focus return');
    await click('.nm-sort-button');assert.equal(await evaluate('document.querySelector("th").getAttribute("aria-sort")'),'ascending');
    await click('.nm-sort-button');assert.equal(await evaluate('document.querySelector("th").getAttribute("aria-sort")'),'descending');
    await clickText('Next');assert.ok((await evaluate('document.querySelector(".nm-table-status").textContent')).includes('Page 2'));
    await evaluate('document.querySelector(".nm-table-search").focus()');await send('Input.insertText',{text:'Example panel 03'});
    assert.equal(await evaluate('document.querySelectorAll("tbody tr[data-row-id]").length'),1);
    await click('tbody button');assert.ok(await evaluate('document.activeElement===document.querySelector("tbody [aria-pressed=true]")'));checks.push('bounded table sort/filter/page/select preserves keyboard focus');
    await click('[role=option]');assert.equal(await evaluate('document.querySelector("[role=option][aria-selected=true]").textContent'),'Device row specimen');
    await key('ArrowDown');assert.equal(await evaluate('document.querySelector("[role=option][aria-selected=true]").textContent'),'Device row specimen');assert.equal(await evaluate('document.activeElement.textContent'),'Resource row specimen');
    await key('Enter');assert.equal(await evaluate('document.querySelector("[role=option][aria-selected=true]").textContent'),'Resource row specimen');
    await click('.nm-tree summary');assert.equal(await evaluate('document.querySelector(".nm-tree details").open'),true);
    await click('.nm-action-menu > button');assert.equal(await evaluate('document.activeElement.textContent'),'Inspect specimen');await key('Escape');assert.equal(await evaluate('document.querySelector(".nm-action-menu-panel").hidden'),true);
    await key('ArrowDown');await key('Enter');assert.ok((await evaluate('document.querySelector("#nm-menu-feedback").textContent')).includes('local presentation only'));
    checks.push('selectable list/inspector and disclosure hierarchy; menu arrow/Enter/Escape');
    await evaluate('(()=>{const scope=new NearMitraUIScope.Scope(),menu=NearMitraUIActionMenu.create(document,{label:"Empty menu",items:[]},scope);document.querySelector("#nm-component-catalog").append(menu.node);menu.node.id="empty-menu-fixture";window.emptyMenuFixture={scope,menu};menu.trigger.focus();menu.open();})()');
    await key('Escape');assert.equal(await evaluate('emptyMenuFixture.menu.panel.hidden'),true);await evaluate('emptyMenuFixture.scope.dispose();delete window.emptyMenuFixture');checks.push('empty menu Escape edge case and disposal');
    assert.equal(await evaluate('document.querySelectorAll(".nm-structured img,.nm-structured script,video,audio,iframe").length'),0);
    assert.ok(await evaluate('[...document.querySelectorAll("progress")].some(p=>p.hasAttribute("value")&&p.value===35)&&[...document.querySelectorAll("progress")].some(p=>!p.hasAttribute("value"))'));
    assert.ok(await evaluate('[...document.querySelectorAll(".nm-status")].some(p=>p.dataset.state==="missing")&&[...document.querySelectorAll(".nm-status")].some(p=>p.dataset.state==="unknown")'));checks.push('inert structured displays; no media elements; known/unknown progress and states');
    await evaluate('scrollTo(0,0)');
    for(const theme of ['dark','light']){
      if(theme==='light')await click('[data-action="theme"]');
      const control=await evaluate('(()=>{const s=getComputedStyle(document.querySelector(".nm-input"));return {border:s.borderTopColor,background:s.backgroundColor,font:s.fontFamily};})()');
      assert.ok(contrast(control.border,control.background)>=3);assert.ok(control.font.includes('Segoe UI'));
      const image=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});fs.writeFileSync(path.join(out,'components-'+theme+'.png'),Buffer.from(image.data,'base64'));
      const count=await evaluate('document.querySelectorAll(".nm-section-heading").length');
      for(let i=0;i<count;i++){
        await evaluate(`document.querySelectorAll('.nm-section-heading')[${i}].scrollIntoView({block:'start'})`);
        const specimen=await send('Page.captureScreenshot',{format:'png',captureBeyondViewport:false});fs.writeFileSync(path.join(out,'components-'+theme+'-section-'+i+'.png'),Buffer.from(specimen.data,'base64'));
      }
      await evaluate('scrollTo(0,0)');
    }
    checks.push('both-theme input boundary contrast>=3; Segoe/system font fallback; all specimen sections captured');
    for(const zoom of [1.25,1.5,2]){
      await evaluate(`document.querySelector('#nm-component-catalog').style.zoom='${zoom}'`);
      assert.ok(await evaluate('document.documentElement.scrollWidth<=innerWidth+1'),'Component overflow with CSS text/visual zoom '+zoom);
    }await evaluate('document.querySelector("#nm-component-catalog").style.zoom="1"');checks.push('component CSS zoom125/150/200%; desktop browser layout, not OS DPI certification');
    assert.deepEqual(pageErrors,[]);assert.equal(requests.filter(p=>p.startsWith('/api/')).length,0);
    assert.ok(networkURLs.every(url=>url.startsWith(origin+'/')&&manifest.has(new URL(url).pathname)));checks.push('all page network requests stay in local asset manifest; zero API/provider/capture/model calls');success=true;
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
