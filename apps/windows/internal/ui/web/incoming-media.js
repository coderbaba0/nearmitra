// User-approved incoming PC media only. The Go backend owns request/approval
// state. This client owns only its own capture/PC, never operator-started media.
(function(root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.NearMitraIncomingMedia = api;
})(typeof globalThis !== 'undefined' ? globalThis : this, function() {
  'use strict';
  const clone = value => value == null ? value : JSON.parse(JSON.stringify(value));
  const terminal = request => !request || request.state === 'closed';
  const bindingKey = binding => JSON.stringify(Object.keys(binding || {}).sort().map(k => [k, binding[k]]));
  const sessionIDMatches = (header, localID, wireID) => header.session_id == null || header.session_id === '' ||
    typeof header.session_id === 'string' && (header.session_id === localID || !!wireID && header.session_id === wireID);
  // Match the existing Go ICE/offer byte bounds before retaining an explicit
  // wire ID that the delayed consume response has not yet confirmed.
  const tentativeICE = header => {
    const bytes = value => new TextEncoder().encode(value).byteLength;
    const mid = header.sdp_mid ?? '', line = header.sdp_mline_index ?? 0;
    if (typeof header.session_id !== 'string' || header.session_id.length > 128 || bytes(header.session_id) > 128 ||
        typeof header.candidate !== 'string' || !header.candidate.length || header.candidate.length > 4096 || bytes(header.candidate) > 4096 ||
        typeof mid !== 'string' || mid.length > 128 || bytes(mid) > 128 || !Number.isInteger(line) || line < 0 || line > 32) return null;
    return {type:'stream_ice',candidate:header.candidate,sdp_mid:mid,sdp_mline_index:line,session_id:header.session_id};
  };
  const eventProtocolError = () => Object.assign(Error('Incoming media event resync required; stop and approve a new request'),{mediaProtocol:true});
  const eventMetadata = (result, id) => {
    const meta = result?._mediaEvents;
    if (!meta || meta.version !== 1 || meta.requestID !== id || meta.resync ||
        ![meta.oldest,meta.latest,meta.cursor].every(Number.isSafeInteger) || meta.oldest < 1 || meta.latest < 0 || meta.cursor < 0 ||
        meta.oldest !== Math.max(1,meta.latest-31) || meta.cursor > meta.latest) throw eventProtocolError();
    return meta;
  };
  const validEventICE = header => header && header.type === 'stream_ice' &&
    tentativeICE({...header,session_id:''}) !== null;
  class IncomingMedia {
    constructor(options) {
      this.o = options; this.uiID = ''; this.request = null; this.session = null;
      this.generation = 0; this.action = null; this.polling = false;
      this.deadline = 0; this.timer = null; this.watchdog = null; this.message = '';
      this.revision = -1;
      this.earlyCandidates = [];
      this.eventVersion = 0;
    }
    get busy() { return !terminal(this.request); }
    get stream() { return this.session?.stream || null; }
    now() { return this.o.now ? this.o.now() : performance.now(); }
    render() { this.o.render?.(this); }
    available() { return this.o.interfaceAvailable?.() === true; }
    async rpc(body, options) {
      const started = this.now(), result = await this.o.request(body, options);
      // Start the local deadline at request dispatch, conservatively subtracting
      // the complete round trip instead of extending a Go lease after a delay.
      return {...result,_leaseDeadline:started + Math.min(6000,Number(result.lease_ms) || 0)};
    }
    touch(result) {
      const lease = Math.min(6000, Number(result.lease_ms) || 0,result._leaseDeadline - this.now());
      if (lease <= 0) throw Error('Incoming media observation lease unavailable');
      this.deadline = this.now() + lease;
      if (this.watchdog) (this.o.clearTimeout || clearTimeout)(this.watchdog);
      this.watchdog = (this.o.setTimeout || setTimeout)(() => {
        if (this.now() >= this.deadline) this.detach('Approval interface lease expired');
      }, lease);
    }
    apply(result) {
      if (!Number.isSafeInteger(result.revision) || result.revision < 0) throw Error('Invalid media authorization revision');
      if (result.revision < this.revision) return false;
      this.touch(result);
      this.revision = result.revision;
      const next = clone(result.request || null), s = this.session;
      if (terminal(next) || next.id !== this.request?.id || bindingKey(next.binding) !== bindingKey(this.request?.binding)) this.earlyCandidates = [];
      if (this.request?.id && next?.id !== this.request.id) { this.generation++; this.action = null; }
      if (s && (terminal(next) || next.id !== s.id || bindingKey(next.binding) !== bindingKey(s.binding))) this.cleanup();
      this.request = next;
      if (next?.reason) this.message = next.reason;
      this.render();
      return true;
    }
    async start() {
      if (!this.timer) this.timer = (this.o.setInterval || setInterval)(() => this.tick(), 1000);
      await this.tick();
    }
    async tick() {
      if (this.polling) return;
      if (!this.available()) { if (this.uiID) await this.detach('Approval interface unavailable'); return; }
      this.polling = true;
      const generation = this.generation;
      try {
        if (!this.uiID) {
          const result = await this.rpc({action:'attach'},{events:1});
          if (generation !== this.generation || !this.available()) {
            if (result.ui_id) this.rpc({action:'detach',ui_id:result.ui_id}).catch(() => {});
            return;
          }
          if (!result.ui_id) throw Error('Approval interface attachment failed');
          this.uiID = result.ui_id;
          if (result._mediaEvents && result._mediaEvents.version !== 1) throw eventProtocolError();
          this.eventVersion = result._mediaEvents ? 1 : 0;
          this.apply(result);
        } else {
          const result = await this.rpc({action:'status',ui_id:this.uiID});
          if (generation === this.generation && this.available()) this.apply(result);
        }
      } catch(e) {
        if (generation === this.generation) await this.detach('Incoming media unavailable: ' + e.message);
      } finally { this.polling = false; }
      // Do not let a slow ICE application block the existing lease heartbeat.
      const s = this.session;
      if (this.eventVersion === 1 && s?.hasRemote) void this.readEvents(s);
    }
    fields(request = this.request) {
      return {ui_id:this.uiID,request_id:request.id,binding:clone(request.binding)};
    }
    current(s) {
      const valid = this.session === s && s.generation === this.generation && this.available() && this.now() < this.deadline &&
        !terminal(this.request) && this.request.id === s.id && bindingKey(this.request.binding) === bindingKey(s.binding);
      if (!valid && this.session === s) { this.cleanup(); this.detach('Incoming capture authorization is no longer current'); }
      return valid;
    }
    async decide(allow) {
      const request = this.request;
      if (this.action || request?.state !== 'pending' || !this.available() || this.now() >= this.deadline) return;
      const action = {}; this.action = action;
      this.render();
      const generation = this.generation, fields = this.fields(request);
      try {
        const decision = await this.rpc({action:'decide',...fields,allow:allow === true});
        if (generation !== this.generation || !this.available()) return;
        this.apply(decision);
        if (!allow || this.request?.state !== 'approved') return;
        if (this.o.isOccupied?.()) throw Error('Stop the current call or stream before allowing incoming media');
        const consumed = await this.rpc({action:'consume',...fields,approval_token:decision.approval_token});
        if (generation !== this.generation || !this.available()) return;
        this.apply(consumed);
        if (this.request?.state !== 'starting' || !consumed.offer?.sdp) throw Error('No valid capture authorization');
        if (this.eventVersion === 1) {
          const meta = eventMetadata(consumed,request.id);
          if (meta.cursor !== 0 || meta.oldest !== 1 || consumed.ice !== undefined && (!Array.isArray(consumed.ice) || consumed.ice.length)) throw eventProtocolError();
          this.earlyCandidates = [];
        }
        const wireSessionID = typeof consumed.offer.session_id === 'string' ? consumed.offer.session_id : '';
        const s = {id:request.id,wireSessionID,binding:clone(request.binding),generation,stream:null,pc:null,candidates:[],receivedCandidates:this.earlyCandidates.splice(0).filter(header=>sessionIDMatches(header,request.id,wireSessionID)),hasRemote:false,answerSent:false,remoteTracks:[],playback:null,eventCursor:0,eventRead:null};
        this.session = s; this.render();
        // Media scope comes exclusively from the backend's immutable binding.
        const stream = await this.o.capture({video:s.binding.camera ? {width:{ideal:1920},height:{ideal:1080}} : false,audio:s.binding.microphone === true});
        if (!this.current(s)) { this.release(stream); return; }
        s.stream = stream;
        const tracks = stream.getTracks();
        if (tracks.some(t => !['audio','video'].includes(t.kind) || t.kind === 'video' && !s.binding.camera || t.kind === 'audio' && !s.binding.microphone) ||
            s.binding.camera && !stream.getVideoTracks().length || s.binding.microphone && !stream.getAudioTracks().length) throw Error('Capture did not match the approved media scope');
        if (this.o.isOccupied?.()) throw Error('Another local media session started; incoming capture discarded');
        const activated = await this.rpc({action:'activate',...fields});
        if (!this.current(s)) return;
        this.apply(activated);
        if (!this.current(s) || this.request.state !== 'active') throw Error('Capture authorization ended');
        const pc = this.o.createPeerConnection({iceServers:[{urls:'stun:stun.l.google.com:19302'}]}); s.pc = pc;
        for (const track of tracks) {
          track.addEventListener?.('ended', () => { if (this.current(s)) this.stop('Captured media ended'); });
          pc.addTrack(track, stream);
        }
        pc.onicecandidate = event => {
          if (!this.current(s) || !event.candidate) return;
          const signal = {type:'stream_ice',candidate:event.candidate.candidate,sdp_mid:event.candidate.sdpMid,sdp_mline_index:event.candidate.sdpMLineIndex};
          if (!s.answerSent) { if (s.candidates.length >= 32) { this.stop('Too many local media candidates'); return; } s.candidates.push(signal); }
          else this.signal(s, signal).catch(e => { if (this.session === s) this.stop(e.message); });
        };
        pc.onconnectionstatechange = () => {
          if (this.session === s && ['failed','disconnected','closed'].includes(pc.connectionState)) this.stop('Incoming media connection ended');
        };
        pc.ontrack = event => {
          if (!this.current(s) || event.track.kind !== 'audio') { event.track.stop?.(); return; }
          s.remoteTracks.push(event.track);
          if (!s.playback) s.playback = this.o.playRemote?.(event);
        };
        await pc.setRemoteDescription({type:consumed.offer.sdp_type || 'offer',sdp:consumed.offer.sdp});
        if (!this.current(s)) return;
        s.hasRemote = true;
        if (this.eventVersion === 1) {
          await this.readEvents(s);
          if (!this.current(s)) return;
        } else {
          for (const header of [...(consumed.ice || []),...s.receivedCandidates.splice(0)]) { await pc.addIceCandidate(this.candidate(header)); if (!this.current(s)) return; }
        }
        const answer = await pc.createAnswer(); if (!this.current(s)) return;
        await pc.setLocalDescription(answer); if (!this.current(s)) return;
        await this.signal(s,{type:'stream_answer',sdp:answer.sdp,sdp_type:'answer'}); if (!this.current(s)) return;
        s.answerSent = true;
        for (const signal of s.candidates.splice(0)) { await this.signal(s,signal); if (!this.current(s)) return; }
        this.o.preview?.(stream,s.binding); this.message = 'Approved incoming media is active. Peer identity is UNVERIFIED.'; this.render();
      } catch(e) {
        if (generation === this.generation) await this.stop('Incoming media stopped: ' + e.message);
      } finally { if (this.action === action) this.action = null; this.render(); }
    }
    candidate(header) { return {candidate:header.candidate,sdpMid:header.sdp_mid || '0',sdpMLineIndex:header.sdp_mline_index ?? 0}; }
    readEvents(s) {
      if (this.eventVersion !== 1 || !s?.hasRemote || !this.current(s)) return Promise.resolve(false);
      if (s.eventRead) return s.eventRead;
      const read = Promise.resolve().then(() => this.readEventBatches(s));
      s.eventRead = read;
      // The promise and cursor belong to this exact session, never its successor.
      const clear = () => { if (s.eventRead === read) s.eventRead = null; };
      void read.then(clear,clear);
      return read;
    }
    async readEventBatches(s) {
      try {
        for (let page=0;page<2;page++) {
          const after = s.eventCursor;
          let result;
          try {
            result = await this.o.request({action:'events',ui_id:this.uiID,request_id:s.id,binding:clone(s.binding),after});
          } catch(e) {
            // A lost response does not consume events. Only these read requests
            // may retry on a later heartbeat, within the unchanged Go lease.
            if (!this.current(s)) return false;
            if (e.status || e.mediaProtocol || e._mediaEvents?.resync) throw e;
            return false;
          }
          if (!this.current(s)) return false;
          const meta = eventMetadata(result,s.id), ice = result.ice === undefined ? [] : result.ice;
          if (result.request?.id !== s.id || bindingKey(result.request.binding) !== bindingKey(s.binding) ||
              !['starting','active'].includes(result.request.state) || !Array.isArray(ice) || ice.length>16 || meta.oldest>after+1 ||
              meta.cursor !== after+ice.length || ice.length !== Math.min(16,meta.latest-after) || !ice.every(validEventICE)) throw eventProtocolError();
          // Validate the entire bounded batch before applying any of it.
          for (const header of ice) {
            await s.pc.addIceCandidate(this.candidate(header));
            if (!this.current(s)) return false;
            s.eventCursor++;
          }
          if (meta.cursor === meta.latest) return true;
        }
        return true;
      } catch(_) {
        if (this.session === s && this.current(s)) await this.stop('Incoming media events unavailable or lost; approve a new request');
        return false;
      }
    }
    async signal(s, signal) {
      if (!this.current(s)) throw Error('Incoming session authorization expired');
      const result = await this.rpc({action:'signal',ui_id:this.uiID,request_id:s.id,binding:clone(s.binding),signal});
      if (this.session === s) this.apply(result);
    }
    async handleSignal(event) {
      // Go owns Stop/permission state and this request's journal. A stale copy
      // in the legacy queue must not affect an opted-in incoming session.
      if (this.eventVersion === 1) return false;
      const request = this.request, header = event.header || event;
      if (terminal(request) || (event.peer_ip || event.sender_ip) !== request.binding.peer_ip ||
          String(header.sender_id || header.id || '') !== String(request.binding.claimed_id || '')) return false;
      // Legacy Android signaling may omit this optional claim. The backend
      // still checks current peer continuity; reject an explicit contradiction.
      if (request.binding.internet_id && header.internet_device_id && header.internet_device_id !== request.binding.internet_id) return false;
      if (!sessionIDMatches(header,request.id,this.session?.wireSessionID)) {
        // The offer's wire ID is unavailable until consume returns. Retain only
        // bounded tentative ICE, then filter against that exact consumed offer.
        // Do not cancel on unknown Stop/overflow or steal another flow's signal.
        if (!this.session && header.type === 'stream_ice' && ['approved','starting'].includes(request.state) && this.earlyCandidates.length < 32) {
          const candidate = tentativeICE(header);
          if (candidate) this.earlyCandidates.push(candidate);
        }
        return false;
      }
      if (['stream_stopped','stream_reset','stream_ended','stream_rejected'].includes(header.type)) { await this.stop('Remote peer ended incoming media'); return true; }
      if (header.type !== 'stream_ice') return false;
      // Go may begin forwarding ICE before the consume HTTP response returns.
      // Retain it only for this already-approved request, never a future one.
      if (!this.session) {
        if (!['approved','starting'].includes(request.state)) return false;
        // Unknown wire IDs must not exhaust the existing confirmed ICE budget.
        if (this.earlyCandidates.length >= 32) {
          const tentative = this.earlyCandidates.findIndex(candidate=>!sessionIDMatches(candidate,request.id,''));
          if (tentative >= 0) this.earlyCandidates.splice(tentative,1);
        }
        if (this.earlyCandidates.length >= 32) await this.stop('Too many incoming media candidates');
        else this.earlyCandidates.push(clone(header));
        return true;
      }
      const s = this.session;
      if (!s.hasRemote) {
        if (s.receivedCandidates.length >= 32) await this.stop('Too many incoming media candidates');
        else s.receivedCandidates.push(clone(header));
        return true;
      }
      try { await s.pc.addIceCandidate(this.candidate(header)); }
      catch(e) { if (this.session === s) await this.stop('Invalid incoming media candidate'); }
      return true;
    }
    release(stream) { try { for (const track of stream?.getTracks() || []) { try { track.stop(); } catch(_) {} } } catch(_) {} }
    cleanup() {
      const s = this.session; this.session = null;
      if (!s) return;
      try { this.o.clearPreview?.(s.stream); } catch(_) {}
      this.release(s.stream);
      for (const track of s.remoteTracks) { try { track.stop(); } catch(_) {} }
      if (s.playback) { try { s.playback.pause(); s.playback.srcObject = null; } catch(_) {} }
      if (s.pc) { s.pc.onicecandidate = s.pc.ontrack = s.pc.onconnectionstatechange = null; try { s.pc.close(); } catch(_) {} }
    }
    async stop(reason = 'Stopped by Windows owner') {
      const request = clone(this.request), uiID = this.uiID;
      const stoppedGeneration = ++this.generation; this.action = null; this.cleanup();
      this.earlyCandidates = [];
      this.message = reason;
      if (request) this.request = {...request,state:'closed',reason};
      this.render();
      if (!uiID || terminal(request)) return;
      try { const result = await this.rpc({action:'cancel',ui_id:uiID,request_id:request.id,binding:request.binding,reason}); if (this.uiID === uiID && this.generation === stoppedGeneration) this.apply(result); }
      catch(_) { if (this.uiID === uiID && this.generation === stoppedGeneration) await this.detach(reason); }
    }
    async detach(reason = 'Approval interface closed') {
      const uiID = this.uiID; this.uiID = ''; this.generation++; this.action = null;
      this.eventVersion = 0;
      this.deadline = 0; this.cleanup(); this.request = null; this.message = reason;
      this.earlyCandidates = [];
      this.revision = -1;
      if (this.watchdog) (this.o.clearTimeout || clearTimeout)(this.watchdog); this.watchdog = null;
      this.render();
      if (uiID) { try { await this.rpc({action:'detach',ui_id:uiID}); } catch(_) {} }
    }
  }
  return {IncomingMedia};
});
