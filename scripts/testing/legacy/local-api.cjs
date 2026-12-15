'use strict';
// QA helper only: a same-user, owner-verified bootstrap pipe supplies authority.
// No anonymous fallback, token logging, cross-origin injection or action retry.
const path = require('node:path');
const {execFile} = require('node:child_process');
const tokenPattern = /^[0-9a-f]{64}$/;
function originFor(value) {
  const url = new URL(value);
  if (url.protocol !== 'http:' || url.hostname !== '127.0.0.1' || !url.port || url.username || url.password ||
      url.pathname !== '/' || url.search || url.hash) throw Error('Use the canonical local NearMitra origin');
  return url.origin;
}
function readTicket(origin) {
  return new Promise((resolve, reject) => {
    execFile('powershell.exe', ['-NoProfile','-NonInteractive','-ExecutionPolicy','Bypass','-File',path.join(__dirname,'local-api.ps1'),'-Mode','Ticket','-BaseUri',origin],
      {windowsHide:true,timeout:5000,maxBuffer:16384,encoding:'utf8'}, (error, stdout) => {
        if (error) { reject(Error('Verified local bootstrap unavailable; start the current desktop as this Windows user')); return; }
        try { resolve(JSON.parse(stdout.replace(/^\uFEFF/,''))); }
        catch { reject(Error('Invalid local bootstrap response')); }
      });
  });
}
async function boundedJSON(response) {
  const parse = text => { try { return JSON.parse(text); } catch { throw Error('Invalid local session response'); } };
  const reader = response.body?.getReader();
  if (!reader) {
    const text = await response.text();
    if (Buffer.byteLength(text) > 4096) throw Error('Oversized local session response');
    return parse(text);
  }
  let length = 0; const chunks = [];
  try {
    for (;;) {
      const {done,value} = await reader.read();
      if (done) break;
      length += value.byteLength;
      if (length > 4096) throw Error('Oversized local session response');
      chunks.push(Buffer.from(value));
    }
    return parse(Buffer.concat(chunks).toString('utf8'));
  } finally { await reader.cancel().catch(() => {}); }
}
function createLocalClient(options = {}) {
  const origin = originFor(options.origin || 'http://127.0.0.1:43880');
  const nativeFetch = options.fetch || globalThis.fetch;
  const ticketProvider = options.readTicket || readTicket;
  const now = options.now || Date.now;
  let saved = null, pending = null;
  async function ticket() {
    const value = await ticketProvider(origin), expires = Date.parse(value.expires_at);
    if (value.version !== 1 || value.available !== true || value.origin !== origin || !tokenPattern.test(value.ticket || '') ||
        !Number.isFinite(expires) || expires <= now() || expires > now()+60000) throw Error('Invalid or expired local bootstrap');
    return value;
  }
  async function session() {
    if (saved && saved.expires > now()+100) return saved.token;
    if (!pending) pending = (async () => {
      const bootstrap = await ticket();
      const response = await nativeFetch(origin+'/api/local/session', {method:'POST',redirect:'error',
        headers:{'Content-Type':'application/json'},body:JSON.stringify({ticket:bootstrap.ticket}),signal:AbortSignal.timeout(2000)});
      if (!response.ok) throw Error('Local session exchange denied');
      const value = await boundedJSON(response), expires = Date.parse(value.expires_at);
      if (value.version !== 1 || !tokenPattern.test(value.token || '') || !Number.isFinite(expires) || expires <= now() || expires > now()+86400000) throw Error('Invalid local session');
      saved = {token:value.token,expires};
      return saved.token;
    })().finally(() => { pending = null; });
    return pending;
  }
  async function localFetch(input, init = {}) {
    const url = new URL(typeof input === 'string' || input instanceof URL ? input : input.url, origin);
    const resolvedInput = typeof input === 'string' ? url.href : input;
    const headers = new Headers(input?.headers);
    new Headers(init.headers).forEach((value,key) => headers.set(key,value));
    if (url.origin !== origin || !url.pathname.startsWith('/api/')) {
      if (headers.has('X-NearMitra-Session')) {
        headers.delete('X-NearMitra-Session');
        return nativeFetch(resolvedInput, {...init,headers});
      }
      return nativeFetch(resolvedInput, init);
    }
    const signal = init.signal || input?.signal;
    if (signal?.aborted) throw signal.reason || new DOMException('Aborted','AbortError');
    const credential = await session();
    if (signal?.aborted) throw signal.reason || new DOMException('Aborted','AbortError');
    headers.set('X-NearMitra-Session',credential);
    const response = await nativeFetch(resolvedInput, {...init,headers,redirect:'error'});
    if (response.status === 401) saved = null; // never retry a resource operation
    return response;
  }
  async function browserURL() {
    const bootstrap = await ticket();
    return origin+'/#nm_bootstrap='+bootstrap.ticket;
  }
  return {fetch:localFetch,browserURL};
}
module.exports = {createLocalClient};
