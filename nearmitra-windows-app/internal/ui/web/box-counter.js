// Controlled fixed-camera pilot, not a semantic object classifier. No models,
// recording, or network access. All coordinates are normalized decoded pixels.
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.NearMitraBoxCounter = api;
})(typeof globalThis !== 'undefined' ? globalThis : this, function () {
  'use strict';
  const MAX_EDGE = 192, DIFFERENCE = 28, BAND = 0.035, GAP_SECONDS = 0.5;
  function dimensions(width, height) {
    const scale = MAX_EDGE / Math.max(width, height);
    return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) };
  }
  function cropRect(width, height, region) {
    const { x, y, width: w, height: h } = region;
    if (![x,y,w,h].every(Number.isFinite) || x < 0 || y < 0 || w < 0.1 || h < 0.1 || x+w > 1.000001 || y+h > 1.000001) throw new Error('Choose a lane inside the frame, at least 10% wide and high');
    const left=Math.floor(x*width), top=Math.floor(y*height);
    return { x:left, y:top, width:Math.min(width,Math.ceil((x+w)*width))-left, height:Math.min(height,Math.ceil((y+h)*height))-top };
  }
  function gray(image) {
    const out = new Uint8Array(image.width * image.height);
    for (let i = 0; i < out.length; i++) {
      const j = i * 4;
      out[i] = (image.data[j] * 77 + image.data[j + 1] * 150 + image.data[j + 2] * 29) >> 8;
    }
    return out;
  }
  // Stability is independent of candidate recognition. A replacement detector
  // can reuse this same guard without changing decoded input or the UI.
  class SceneGuard {
    calibrate(image) {
      if (image.width > MAX_EDGE || image.height > MAX_EDGE) throw new Error('Frame exceeds pilot limit');
      this.width = image.width; this.height = image.height; this.background = gray(image);
      this.mask = new Uint8Array(this.background.length);
      this.cells = new Uint8Array(this.background.length); this.cellSizes = new Uint32Array(9);
      for (let i = 0; i < this.cells.length; i++) {
        const cell = Math.floor((i % this.width) * 3 / this.width) + 3 * Math.floor(Math.floor(i / this.width) * 3 / this.height);
        this.cells[i] = cell; this.cellSizes[cell]++;
      }
      this.aboveSince = null;
      this.diagnostics = { analysis_width: this.width, analysis_height: this.height, region: [0, 0, this.width, this.height], foreground_fraction: 0, limit: 0.35, above_limit_ms: 0, above_limit_samples: 0, stop_code: 0, grid_fractions: Array(9).fill(0) };
    }
    observe(image, mediaTime = 0) {
      if (!this.background || image.width !== this.width || image.height !== this.height) {
        if (this.diagnostics) this.diagnostics = { ...this.diagnostics, stop_code: 2, input_width: image.width, input_height: image.height };
        throw new Error('Calibrate the empty lane again');
      }
      const current = gray(image), mask = this.mask, width = this.width, height = this.height;
      let changed = 0; const cellChanged = new Uint32Array(9);
      for (let i = 0; i < mask.length; i++) {
        mask[i] = Math.abs(current[i] - this.background[i]) >= DIFFERENCE ? 1 : 0;
        changed += mask[i];
        cellChanged[this.cells[i]] += mask[i];
      }
      const above = changed > mask.length * 0.35;
      if (!above) this.aboveSince = null;
      else if (this.aboveSince === null) this.aboveSince = mediaTime;
      this.diagnostics = { ...this.diagnostics, input_width: image.width, input_height: image.height, foreground_pixels: changed, min_component_pixels: Math.ceil(Math.max(24, mask.length * 0.003)), foreground_fraction: changed / mask.length,
        above_limit_ms: above ? Math.max(0, (mediaTime - this.aboveSince) * 1000) : 0,
        above_limit_samples: above ? this.diagnostics.above_limit_samples + 1 : 0,
        stop_code: above ? 1 : 0, grid_fractions: Array.from(cellChanged, (n, i) => this.cellSizes[i] ? n / this.cellSizes[i] : 0) };
      if (above) throw new Error(`Foreground ${(100 * this.diagnostics.foreground_fraction).toFixed(1)}% exceeds 35% of the active lane (first over-limit sample, ${this.diagnostics.above_limit_ms.toFixed(0)} ms observed). Reset and recalibrate the fixed empty lane.`);
      return { mask, width, height };
    }
  }
  // Legacy foreground proposals. This is explicitly NOT a box/hand classifier.
  class Detector {
    constructor(guard = new SceneGuard()) { this.guard = guard; this.recognitionValidated = false; }
    get diagnostics() { return this.guard.diagnostics; }
    calibrate(image) { this.guard.calibrate(image); this.queue = new Int32Array(image.width * image.height); }
    detect(image, mediaTime = 0) {
      const { mask, width, height } = this.guard.observe(image, mediaTime);
      const objects = [];
      for (let seed = 0; seed < mask.length; seed++) {
        if (!mask[seed]) continue;
        let head = 0, tail = 1, area = 0, minX = width, maxX = 0, minY = height, maxY = 0;
        this.queue[0] = seed; mask[seed] = 0;
        while (head < tail) {
          const p = this.queue[head++], x = p % width, y = Math.floor(p / width);
          area++; minX = Math.min(minX, x); maxX = Math.max(maxX, x); minY = Math.min(minY, y); maxY = Math.max(maxY, y);
          // Four-connected foreground; each pixel enters the fixed queue once.
          const visit = n => { if (mask[n]) { mask[n] = 0; this.queue[tail++] = n; } };
          if (x > 0) visit(p - 1); if (x + 1 < width) visit(p + 1);
          if (y > 0) visit(p - width); if (y + 1 < height) visit(p + width);
        }
        const w = maxX - minX + 1, h = maxY - minY + 1;
        if (area >= Math.max(24, mask.length * 0.003) && w / h >= 0.35 && w / h <= 3 && area / (w * h) >= 0.6) {
          objects.push({ x: (minX + maxX + 1) / (2 * width), y: (minY + maxY + 1) / (2 * height), w: w / width, h: h / height });
          if (objects.length > 1) return objects; // One separated box in the lane.
        }
      }
      return objects;
    }
  }
  class Tracker {
    constructor() { this.track = null; this.sequence = 0; this.lastTime = -Infinity; this.code = 0; }
    update(objects, mediaTime) {
      if (!Number.isFinite(mediaTime) || mediaTime <= this.lastTime) { this.code = 1; return { fresh: false }; }
      if (mediaTime - this.lastTime > GAP_SECONDS) this.track = null;
      this.lastTime = mediaTime;
      if (objects.length !== 1) {
        this.track = null; // Never bridge an empty/ambiguous lane to another box.
        this.code = objects.length > 1 ? 3 : 2;
        return { fresh: true, track: null };
      }
      const object = objects[0];
      let t = this.track;
      if (!t || Math.hypot(t.x - object.x, t.y - object.y) > 0.18) {
        t = this.track = { id: ++this.sequence }; this.code = 4;
      } else {
        this.code = 0;
      }
      t.x = object.x; t.y = object.y; t.seen = mediaTime;
      return { fresh: true, track: t };
    }
    stop() { this.track = null; }
  }
  class LineCrossingCounter {
    constructor({ axis = 'x', direction = 1, line = 0.5 } = {}) {
      if (!['x', 'y'].includes(axis) || ![1, -1].includes(direction) || !(line >= 0.1 && line <= 0.9)) throw new Error('Invalid counting line');
      this.axis = axis; this.direction = direction; this.line = line;
      this.count = 0; this.state = null; this.code = 0;
    }
    update(track) {
      if (!track) { this.state = null; this.code = 1; return null; }
      const side = (track[this.axis] - this.line) * this.direction;
      if (!this.state || this.state.id !== track.id) this.state = { id: track.id, eligible: side < -BAND, armed: false, counted: false, source: 0, destination: 0 };
      const t = this.state;
      this.code = !t.eligible ? 2 : t.counted ? 3 : 0;
      if (side < -BAND) { t.source++; t.destination = 0; if (t.eligible && t.source >= 2) t.armed = true; }
      else if (side > BAND) {
        t.destination++;
        if (t.armed && !t.counted && t.destination >= 2) {
          t.counted = true; this.count++;
          this.code = 4;
          return { count: this.count, track_id: t.id, media_time: track.seen };
        }
      } else { t.destination = 0; }
      return null;
    }
    stop() { this.state = null; } // Never manufactures a crossing.
  }
  // Compatibility adapter used by the existing UI and decoded fixture. Replacing
  // proposals or association does not require rewriting the CCTV session path.
  class Counter {
    constructor(options) { this.tracker = new Tracker(); this.crossing = new LineCrossingCounter(options); }
    get count() { return this.crossing.count; }
    get track() { return this.tracker.track ? { ...this.tracker.track, ...this.crossing.state } : null; }
    get lastTime() { return this.tracker.lastTime; }
    get diagnostics() { return { association_code: this.tracker.code, crossing_code: this.crossing.code, track_id: this.tracker.track?.id || 0 }; }
    update(objects, mediaTime) { const result = this.tracker.update(objects, mediaTime); return result.fresh ? this.crossing.update(result.track) : null; }
    stop() { this.tracker.stop(); this.crossing.stop(); }
  }
  return { SceneGuard, Detector, Tracker, LineCrossingCounter, Counter, dimensions, cropRect, constants: { MAX_EDGE, DIFFERENCE, BAND, GAP_SECONDS } };
});
