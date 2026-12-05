// Adapter for the actual remote CCTV connection, decoded video, and Activity Logs.
// Called from the existing render loop before any display filters or fake HUDs.
var boxPilot = {
  session: null, result: null, detector: null, counter: null, running: false,
  lastMediaTime: -1, lastWork: -Infinity, lastFresh: 0, frames: 0, milliseconds: 0,
  logQueue: [], logging: false,
  createDetector: () => new NearMitraBoxCounter.Detector(),
  configuredRegion() {
    const value=(id,fallback)=>{const el=document.getElementById(id);return el ? Number(el.value)/100 : fallback;};
    const x=value('boxPilotLaneLeft',0),y=value('boxPilotLaneTop',0),right=value('boxPilotLaneRight',1),bottom=value('boxPilotLaneBottom',1);
    const region={x,y,width:right-x,height:bottom-y};
    NearMitraBoxCounter.cropRect(100,100,region); return region;
  },
  attach(session) {
    if (this.session !== session) { this.lose('Video session changed'); this.session = session; this.detector = null; }
    this.render();
  },
  owns(video) {
    const s = this.session;
    return s && typeof remoteCctvSession !== 'undefined' && remoteCctvSession === s &&
      remotePeerConnection === s.pc && s.accepted && s.pc.connectionState === 'connected' &&
      s.track && s.track.readyState === 'live' && !s.track.muted &&
      video.srcObject && video.srcObject.getVideoTracks().includes(s.track) &&
      document.getElementById('cctvPeerSelect')?.value === s.ip && cctvStreamRole === 'remote';
  },
  calibrate() {
    const video = document.getElementById('remoteCctvVideo');
    if (!this.owns(video) || video.readyState < 2) return showToast('Open the selected phone camera and wait for live decoded video');
    if (this.result) return showToast('Reset the previous run before calibrating a new background');
    try {
      this.region = this.configuredRegion(); // Frozen until Reset/recalibration.
      this.detector = this.createDetector();
      this.detector.calibrate(this.read(video));
      this.message = 'Empty background set. Keep the camera and lighting fixed.';
      this.preview();
    } catch (error) { this.detector = null; this.message = error.message; }
    this.render();
  },
  read(video) {
    if (!this.canvas) { this.canvas = document.createElement('canvas'); this.context = this.canvas.getContext('2d', { willReadFrequently: true }); }
    const crop=NearMitraBoxCounter.cropRect(video.videoWidth,video.videoHeight,this.region || this.configuredRegion());
    const size = NearMitraBoxCounter.dimensions(crop.width, crop.height);
    if (this.canvas.width !== size.width || this.canvas.height !== size.height) { this.canvas.width = size.width; this.canvas.height = size.height; }
    this.context.drawImage(video, crop.x, crop.y, crop.width, crop.height, 0, 0, size.width, size.height);
    return this.context.getImageData(0, 0, size.width, size.height);
  },
  start() {
    if (this.running) return;
    if (this.result) return showToast('Reset explicitly for a new run');
    const video = document.getElementById('remoteCctvVideo');
    if (!this.owns(video) || !this.detector) return showToast('Connect the selected camera and set its empty background first');
    const choice = document.getElementById('boxPilotDirection').value;
    const line = Number(document.getElementById('boxPilotLine').value) / 100;
    this.counter = new NearMitraBoxCounter.Counter({ axis: choice === 'right' || choice === 'left' ? 'x' : 'y', direction: choice === 'right' || choice === 'down' ? 1 : -1, line });
    this.result = { video_session: this.session.id, peer_id: this.session.peerID, peer_name: this.session.name, target_ip: this.session.ip, run_id: crypto.randomUUID(), direction: choice, line_position: line, region: this.region || this.configuredRegion(), count: 0, status: 'waiting' };
    this.result.recognition_validated = this.detector.recognitionValidated === true;
    this.running = true; this.lastMediaTime = -1; this.lastWork = -Infinity; this.lastFresh = performance.now(); this.frames = 0; this.milliseconds = 0;
    this.message = 'Waiting for a fresh decoded frame. One box at a time.'; this.render();
  },
  stop(reason = 'Stopped by operator') {
    this.running = false;
    if (this.counter) this.counter.stop();
    if (this.result && ['waiting', 'active'].includes(this.result.status)) this.result.status = 'stopped';
    this.message = reason; this.render();
  },
  lose(reason) {
    if (this.running) { this.stop(reason); this.result.status = 'lost_feed'; }
    // Keep the association through startup mute races. owns() still requires
    // the authoritative current PC/track to be live. Recovery never resumes a
    // run: Reset and calibration remain explicit.
    this.detector = null;
    this.clearOverlay(); this.render();
  },
  reset() {
    if (this.running) return showToast('Stop counting before resetting');
    this.result = null; this.counter = null; this.detector = null; this.region = null;
    this.frames = 0; this.milliseconds = 0; this.message = 'New run: clear the lane and set the empty background.';
    this.clearOverlay(); this.render();
  },
  observe(video, now) {
    if (!this.running) return;
    if (!this.owns(video)) { this.lose('Selected video track is no longer usable'); return; }
    if (video.readyState < 2 || video.currentTime <= this.lastMediaTime) {
      if (now - this.lastFresh > 2000) this.lose('No fresh decoded frames for two seconds');
      return;
    }
    if (now - this.lastWork < 100) return; // At most 10 checks/s; no work queue.
    this.lastWork = now; this.lastFresh = now; this.lastMediaTime = video.currentTime;
    const started = performance.now();
    const detector = this.detector;
    const recordDiagnostics=()=>{
      if (!detector.diagnostics) return;
      const region=this.region || this.configuredRegion(),crop=NearMitraBoxCounter.cropRect(video.videoWidth,video.videoHeight,region);
      this.result.diagnostics={...detector.diagnostics,source_width:video.videoWidth,source_height:video.videoHeight,source_region:[crop.x,crop.y,crop.width,crop.height],normalized_region:[region.x,region.y,region.width,region.height],media_time:video.currentTime};
      this.result.peak_foreground_fraction=Math.max(this.result.peak_foreground_fraction||0,detector.diagnostics.foreground_fraction);
    };
    try {
      const objects = detector.detect(this.read(video), video.currentTime);
      recordDiagnostics();
      const crossing = this.counter.update(objects, video.currentTime);
      this.result.diagnostics = { ...this.result.diagnostics, candidate_count: objects.length, ...this.counter.diagnostics };
      this.result.status = objects.length > 1 ? 'waiting' : 'active';
      this.message = objects.length > 1 ? 'Multiple foreground objects: tracking discarded. Separate the boxes.' : 'Processing decoded frames; only crossings in the chosen direction count.';
      this.result.count = this.counter.count;
      if (crossing) {
        const {video_session,run_id,peer_id,target_ip,direction,line_position,region,count}=this.result;
        this.log({video_session,run_id,peer_id,target_ip,direction,line_position,region,count,recognition_validated:this.result.recognition_validated,event_time:new Date().toISOString(),media_time:crossing.media_time,track_id:crossing.track_id});
      }
      this.draw(video, objects);
    } catch (error) { recordDiagnostics(); this.stop(error.message); this.detector = null; }
    this.frames++; this.milliseconds += performance.now() - started; this.render();
  },
  draw(video, objects) {
    const canvas = document.getElementById('boxPilotOverlay'); if (!canvas) return;
    // Same intrinsic aspect and CSS object-fit as the video, including resize/fullscreen.
    if (canvas.width !== video.videoWidth || canvas.height !== video.videoHeight) { canvas.width = video.videoWidth; canvas.height = video.videoHeight; }
    canvas.style.display = 'block';
    canvas.classList.toggle('fit-cover', video.classList.contains('fit-cover'));
    const choice = document.getElementById('boxPilotDirection').value;
    const ctx = canvas.getContext('2d'), c = this.counter || { axis: choice === 'right' || choice === 'left' ? 'x' : 'y', line: Number(document.getElementById('boxPilotLine').value) / 100 };
    const crop=NearMitraBoxCounter.cropRect(video.videoWidth,video.videoHeight,this.region || this.configuredRegion());
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.strokeStyle = '#fbbf24'; ctx.lineWidth = Math.max(1, canvas.width / 192);
    ctx.beginPath();
    if (c.axis === 'x') { ctx.moveTo(crop.x+c.line*crop.width,crop.y);ctx.lineTo(crop.x+c.line*crop.width,crop.y+crop.height); }
    else { ctx.moveTo(crop.x,crop.y+c.line*crop.height);ctx.lineTo(crop.x+crop.width,crop.y+c.line*crop.height); }
    ctx.stroke(); ctx.strokeStyle = '#34d399';
    for (const o of objects) ctx.strokeRect(crop.x+(o.x-o.w/2)*crop.width,crop.y+(o.y-o.h/2)*crop.height,o.w*crop.width,o.h*crop.height);
    ctx.strokeStyle='#38bdf8';ctx.strokeRect(crop.x,crop.y,crop.width,crop.height);
  },
  preview() { const video = document.getElementById('remoteCctvVideo'); if (this.session && video?.videoWidth) { try {this.draw(video, []);}catch(error){showToast(error.message);} } },
  clearOverlay() { const c = document.getElementById('boxPilotOverlay'); if (c) { c.style.display = 'none'; c.getContext('2d').clearRect(0, 0, c.width, c.height); } },
  render() {
    const text = document.getElementById('boxPilotStatus');
    if (text) text.textContent = `${this.result?.status || 'waiting'} • Count ${this.result?.count || 0}${this.result && !this.result.recognition_validated ? ' (unverified foreground crossings)' : ''} • ${this.message || 'Connect a phone and calibrate an empty lane.'}${this.result ? ` • ${this.result.peer_name} • session ${this.result.video_session} • run ${this.result.run_id}` : ''}${this.frames ? ` • ${this.frames} frames; ${(this.milliseconds / this.frames).toFixed(2)} ms mean processing` : ''}`;
    for (const id of ['boxPilotLine', 'boxPilotDirection']) { const el = document.getElementById(id); if (el) el.disabled = !!this.result; }
    for (const id of ['boxPilotLaneLeft','boxPilotLaneTop','boxPilotLaneRight','boxPilotLaneBottom']) {const el=document.getElementById(id);if(el)el.disabled=!!(this.result||this.detector);}
    const start = document.getElementById('boxPilotStart'); if (start) start.disabled = this.running || !!this.result;
    const stop = document.getElementById('boxPilotStop'); if (stop) stop.disabled = !this.running;
    const diagnostics = document.getElementById('boxPilotDiagnostics');
    if (diagnostics) diagnostics.textContent = this.result?.diagnostics ? JSON.stringify(this.result.diagnostics, null, 2) : 'No analyzed frame yet.';
  },
  log(event) {
    if (this.logQueue.length >= 8) { this.stop('Activity Log backlog; stop and review this run'); return; }
    this.logQueue.push(event); this.flushLog();
  },
  async flushLog() {
    if (this.logging) return; this.logging = true;
    while (this.logQueue.length) {
      const event = this.logQueue.shift();
      try {
        const response = await fetch('/api/cctv/box-crossing', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-NearMitra-Box-Pilot': 'crossing' }, body: JSON.stringify(event), signal: AbortSignal.timeout(2000) });
        if (!response.ok) throw new Error('Activity Log rejected crossing');
      } catch (error) { if (this.result?.run_id === event.run_id) this.stop('Crossing log failed; review this run'); }
    }
    this.logging = false;
  }
};
