// Browser authority for the loopback UI. This is not remote-peer authentication.
(function(root, factory) {
  'use strict';
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else { root.NearMitraLocalSession = api; api.install(root); }
})(typeof globalThis !== 'undefined' ? globalThis : this, function() {
  'use strict';
  const storageKey = 'nearmitra.local-session.v1';
  const headerName = 'X-NearMitra-Session';
  const hex = value => typeof value === 'string' && /^[a-f0-9]{64}$/i.test(value);
  const unavailable = 'NearMitra local access is unavailable. Reopen this window from the NearMitra app or system tray.';
  const abortError = () => new DOMException('The request was aborted.', 'AbortError');

  // A bounded local failure lets shared readers stop after another consumer has
  // already cleared the same authority, without inspecting text or adding a grant.
  class LocalAccessError extends Error {
    constructor() { super(unavailable); this.name = 'NearMitraLocalAccessError'; }
  }

  class LocalSession {
    constructor(options) {
      this.o = options; this.session = null; this.ready = null;
      this.origin = new URL(options.location.href).origin;
      this.now = options.now || Date.now;
    }
    valid(value) {
      return value?.version === 1 && value.origin === this.origin && hex(value.token) &&
        typeof value.expires_at === 'string' && /^\d{4}-\d\d-\d\dT/.test(value.expires_at) && Date.parse(value.expires_at) > this.now();
    }
    removeSaved() { try { this.o.storage?.removeItem(storageKey); } catch(_) {} }
    clear(message = unavailable) {
      this.session = null; this.removeSaved(); this.o.notice?.(message);
    }
    start() {
      if (!this.ready) {
        this.ready = this.initialize();
        // Startup may fail before the application's first API call is made.
        this.ready.catch(() => {});
      }
      return this.ready;
    }
    async initialize() {
      const url = new URL(this.o.location.href);
      const parameters = new URLSearchParams(url.hash.slice(1));
      const tickets = parameters.getAll('nm_bootstrap');
      const ticket = tickets.length === 1 && hex(tickets[0]) ? tickets[0] : null;
      // Remove all fragment contents before any network request or UI polling.
      try { if (url.hash) this.o.history.replaceState(this.o.history.state, '', url.pathname + url.search); }
      catch(_) { this.clear(); throw new LocalAccessError(); }
      if (ticket) return this.bootstrap(ticket);
      try {
        const raw = this.o.storage?.getItem(storageKey);
        if (typeof raw === 'string' && raw.length <= 2048) {
          const value = JSON.parse(raw);
          if (this.valid(value)) { this.session = value; return; }
        }
      } catch(_) {}
      this.clear(); throw new LocalAccessError();
    }
    async bootstrap(ticket) {
      this.session = null; this.removeSaved();
      const abort = new AbortController();
      const timer = (this.o.setTimeout || setTimeout)(() => abort.abort(), 2000);
      try {
        const response = await this.o.fetch(this.origin + '/api/local/session', {
          method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify({ticket}),
          signal:abort.signal, credentials:'omit', cache:'no-store', redirect:'error', referrerPolicy:'no-referrer'
        });
        if (!response.ok || abort.signal.aborted) throw new LocalAccessError();
        const data = await response.json();
        if (abort.signal.aborted) throw new LocalAccessError();
        const value = {version:data.version, origin:this.origin, token:data.token, expires_at:data.expires_at};
        if (!this.valid(value)) throw new LocalAccessError();
        this.session = value;
        try { this.o.storage?.setItem(storageKey, JSON.stringify(value)); } catch(_) {}
      } catch(_) { this.clear(); throw new LocalAccessError(); }
      finally { (this.o.clearTimeout || clearTimeout)(timer); }
    }
    wait(signal) {
      this.start();
      if (signal?.aborted) return Promise.reject(abortError());
      return new Promise((resolve,reject) => {
        const aborted = () => { signal?.removeEventListener('abort',aborted); reject(abortError()); };
        signal?.addEventListener('abort',aborted,{once:true});
        this.ready.then(() => { signal?.removeEventListener('abort',aborted); resolve(); }, error => {
          signal?.removeEventListener('abort',aborted); reject(error);
        });
      });
    }
    async fetch(input, options) {
      const url = new URL(input instanceof Request ? input.url : String(input), this.o.location.href);
      const api = url.origin === this.origin && url.pathname.startsWith('/api/');
      if (!api) {
        // A caller-supplied reserved header must not escape to other origins or assets.
        const headers = new Headers(options?.headers || (input instanceof Request ? input.headers : undefined));
        if (!headers.has(headerName)) return this.o.fetch(input,options);
        headers.delete(headerName);
        return this.o.fetch(input,{...options,headers});
      }
      const request = new Request(input instanceof Request ? input : url.href, options);
      await this.wait(request.signal);
      if (request.signal.aborted) throw abortError();
      if (!this.valid(this.session)) { this.clear(); throw new LocalAccessError(); }
      const token = this.session.token, headers = new Headers(request.headers);
      headers.set(headerName,token);
      const response = await this.o.fetch(new Request(request,{headers,redirect:'error'}));
      if (response.status === 401 && this.session?.token === token) this.clear();
      return response;
    }
  }
  function install(browser) {
    const nativeFetch = browser.fetch.bind(browser);
    const notice = message => {
      const show = () => {
        if (!browser.document.body) return;
        let element = browser.document.getElementById('nearmitraLocalSessionNotice');
        if (!element) {
          element = browser.document.createElement('div'); element.id='nearmitraLocalSessionNotice';
          element.className='wireless-audio-consent'; element.setAttribute('role','alert');
          element.style.cssText='position:fixed;bottom:24px;left:24px;right:24px;z-index:10001;padding:16px;background:var(--bg-card,#202531);color:var(--text-primary,#fff);border:1px solid var(--border-color,#667);border-radius:8px;';
          browser.document.body.appendChild(element);
        }
        element.textContent=message;
      };
      if (browser.document.body) show();
      else browser.document.addEventListener('DOMContentLoaded',show,{once:true});
    };
    let storage;
    try { storage=browser.sessionStorage; } catch(_) {}
    const client = new LocalSession({fetch:nativeFetch,location:browser.location,history:browser.history,storage,notice});
    browser.fetch=(input,options)=>client.fetch(input,options);
    client.start();
    return client;
  }
  return {LocalSession,LocalAccessError,install};
});
