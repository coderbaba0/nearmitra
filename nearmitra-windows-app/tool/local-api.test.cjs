const test=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const {execFileSync}=require('node:child_process');
const {createLocalClient}=require('./local-api.cjs');
function fixture(){
  const f={now:100000,tickets:0,calls:[],status:200};
  f.ticket={version:1,available:true,origin:'http://127.0.0.1:43880',ticket:'a'.repeat(64),expires_at:new Date(f.now+30000).toISOString()};
  f.client=createLocalClient({now:()=>f.now,readTicket:async()=>{f.tickets++;return {...f.ticket};},fetch:async(input,init={})=>{
    const url=String(input?.url||input);f.calls.push({url,init,input});
    if(url.endsWith('/api/local/session'))return new Response(JSON.stringify({version:1,token:'b'.repeat(64),expires_at:new Date(f.now+60000).toISOString()}),{status:f.exchangeStatus||200});
    return new Response('{}',{status:f.status});
  }});return f;
}
test('two saved reads share one explicit same-user bootstrap without retry',async()=>{
  const f=fixture();await Promise.all([f.client.fetch(f.ticket.origin+'/api/state'),f.client.fetch(f.ticket.origin+'/api/resources/workspace')]);
  assert.equal(f.tickets,1);assert.equal(f.calls.filter(x=>x.url.endsWith('/api/local/session')).length,1);
  const api=f.calls.filter(x=>!x.url.endsWith('/api/local/session'));assert.equal(api.length,2);
  for(const call of api){assert.equal(call.init.headers.get('X-NearMitra-Session'),'b'.repeat(64));assert.equal(call.init.redirect,'error');}
});
test('static assets and other origins never acquire or receive the bearer',async()=>{
  const f=fixture();await f.client.fetch(f.ticket.origin+'/native-audio-worklet.js');await f.client.fetch('http://127.0.0.1:55555/json/list');await f.client.fetch('https://provider.invalid/api/tags');
  assert.equal(f.tickets,0);assert.equal(f.calls.length,3);for(const c of f.calls)assert.equal(c.init.headers,undefined);
});
test('headers, bodies, abort signal and streaming Response remain intact',async()=>{
  const f=fixture(),abort=new AbortController(),form=new FormData();form.set('file','fixture');
  const response=await f.client.fetch(f.ticket.origin+'/api/send-file-upload',{method:'POST',headers:{'X-NearMitra-Workspace':'user-action'},body:form,signal:abort.signal});
  const c=f.calls.at(-1);assert.equal(c.init.body,form);assert.equal(c.init.signal,abort.signal);assert.equal(c.init.headers.get('Content-Type'),null);assert.equal(c.init.headers.get('X-NearMitra-Workspace'),'user-action');assert.equal(await response.text(),'{}');
  const request=new Request(f.ticket.origin+'/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});await f.client.fetch(request,{headers:{'X-Test':'yes'}});assert.equal(f.calls.at(-1).input,request);assert.equal(f.calls.at(-1).init.headers.get('Content-Type'),'application/json');assert.equal(f.calls.at(-1).init.headers.get('X-Test'),'yes');
});
test('expired local session reacquires before a later explicit operation',async()=>{
  const f=fixture();await f.client.fetch(f.ticket.origin+'/api/state');f.now+=61000;f.ticket.expires_at=new Date(f.now+30000).toISOString();await f.client.fetch(f.ticket.origin+'/api/state');assert.equal(f.tickets,2);assert.equal(f.calls.length,4);
});
test('401 invalidates cache but never duplicates the denied resource operation',async()=>{
  const f=fixture();f.status=401;assert.equal((await f.client.fetch(f.ticket.origin+'/api/resources/check',{method:'POST'})).status,401);assert.equal(f.calls.length,2);
  f.status=200;await f.client.fetch(f.ticket.origin+'/api/state');assert.equal(f.tickets,2);assert.equal(f.calls.length,4);
});
test('unavailable, expired, wrong-origin, or malformed bootstrap sends no HTTP request',async()=>{
  for(const patch of [{available:false},{expires_at:new Date(1).toISOString()},{origin:'http://127.0.0.1:9999'},{ticket:'bad'},{version:'1'}]){
    const f=fixture();Object.assign(f.ticket,patch);await assert.rejects(f.client.fetch('http://127.0.0.1:43880/api/state'),/bootstrap/);assert.equal(f.calls.length,0);
  }
});
test('failed session exchange sends no operation and does not disclose response content',async()=>{
  const f=fixture();f.exchangeStatus=403;await assert.rejects(f.client.fetch(f.ticket.origin+'/api/state'),/exchange denied/);assert.equal(f.calls.length,1);
});
test('malformed and oversized session metadata is bounded and excluded from errors',async()=>{
  for(const content of ['{"token":"private-marker", invalid JSON','x'.repeat(4097)]){
    const f=fixture();let calls=0;
    const c=createLocalClient({now:()=>f.now,readTicket:async()=>f.ticket,fetch:async()=>{calls++;return new Response(content);}});
    await assert.rejects(c.fetch(f.ticket.origin+'/api/state'),error=>/local session/.test(error.message)&&!error.message.includes('private-marker'));assert.equal(calls,1);
  }
});
test('cancelled operation does not dispatch after bootstrap wait',async()=>{
  const f=fixture(),abort=new AbortController();abort.abort();await assert.rejects(f.client.fetch(f.ticket.origin+'/api/chat/send',{method:'POST',signal:abort.signal}));assert.equal(f.tickets,0);assert.equal(f.calls.length,0);
});
test('reserved session header is stripped from foreign and static requests',async()=>{
  const f=fixture();await f.client.fetch('https://provider.invalid/api/tags',{headers:{'X-NearMitra-Session':'must-not-leak','X-Test':'yes'}});await f.client.fetch(new Request(f.ticket.origin+'/app.js',{headers:{'X-NearMitra-Session':'must-not-leak'}}));
  assert.equal(f.tickets,0);for(const c of f.calls)assert.equal(c.init.headers.get('X-NearMitra-Session'),null);assert.equal(f.calls[0].init.headers.get('X-Test'),'yes');
});
test('relative local API and static URLs resolve without changing their authority',async()=>{
  const f=fixture();await f.client.fetch('/api/state');await f.client.fetch('/app.js');assert.equal(f.calls.at(-2).url,f.ticket.origin+'/api/state');assert.equal(f.calls.at(-1).url,f.ticket.origin+'/app.js');assert.equal(f.tickets,1);
});
test('browser opening gets a fresh unconsumed fragment ticket independently of API session',async()=>{
  const f=fixture();await f.client.fetch(f.ticket.origin+'/api/state');const url=await f.client.browserURL();assert.equal(url,f.ticket.origin+'/#nm_bootstrap='+'a'.repeat(64));assert.equal(f.tickets,2);assert.equal(f.calls.length,2);
});
test('tool migration includes every existing nearMitra API or live UI harness',()=>{
  const root=__dirname;
  for(const name of fs.readdirSync(root).filter(n=>/^check_.*\.(?:cjs|ps1)$/.test(n))){
    const source=fs.readFileSync(path.join(root,name),'utf8');if(!source.includes('43880'))continue;
    if(name.endsWith('.cjs')){assert.match(source,/require\('\.\/local-api\.cjs'\)/,name);assert.doesNotMatch(source,/Page\.navigate[^\n]*(?:url:base|url: base|url:'http:\/\/127\.0\.0\.1:43880')/,name);}
    else{assert.match(source,/Join-Path \$PSScriptRoot 'local-api\.ps1'/,name);assert.doesNotMatch(source,/\bInvoke-(?:RestMethod|WebRequest)\b/,name);}
  }
});
test('PowerShell helper and migrated scripts parse without executing live harnesses',{skip:process.platform!=='win32'},()=>{
  const command="$errors=@(); Get-ChildItem -LiteralPath '"+__dirname.replace(/'/g,"''")+"' -Filter '*.ps1' | ForEach-Object { $parse=$null; $null=[Management.Automation.Language.Parser]::ParseFile($_.FullName,[ref]$null,[ref]$parse); if($parse){$errors+=$parse} }; if($errors){throw 'PowerShell parse failure'}; Write-Output 'PS_PARSE=PASS'";
  assert.match(execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-Command',command],{windowsHide:true,encoding:'utf8',timeout:10000}),/PS_PARSE=PASS/);
});
test('actual PowerShell pipe owner check and bounds use isolated synthetic pipe',{skip:process.platform!=='win32'},()=>{
  assert.match(execFileSync('powershell.exe',['-NoProfile','-NonInteractive','-ExecutionPolicy','Bypass','-File',path.join(__dirname,'local-api-pipe.test.ps1')],{windowsHide:true,encoding:'utf8',timeout:20000}),/LOCAL_PIPE_OWNER_AND_BOUNDS=PASS/);
});
