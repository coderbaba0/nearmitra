(function(root) {
  'use strict';
  const clean = value => String(value || '').replace(/^wan:\/\//, '');
  const addressIdentity = (id, ip) => !id || id === ip || id === 'manual_' + ip;
  const addressOnly = id => !id || id === 'unknown_device_id' || /^manual_/.test(id) || /^(?:\d{1,3}\.){3}\d{1,3}$/.test(id) || (id.includes(':') && /^[0-9a-f:.]+$/i.test(id));
  function canonical(id, links) { id = clean(id); return addressOnly(id) ? id : (links || {})[id] || id; }
  function learn(peers, links) {
    for (const peer of peers || []) {
      if (!addressOnly(peer.id) && peer.internet_device_id && peer.internet_device_id !== 'unknown_device_id') links[peer.id] = peer.internet_device_id;
    }
    return links;
  }
  function resolve(peer, peers, wan, links, connectedID) {
    if (!peer) return {mode:'offline'};
    const id = canonical(peer.internet_device_id || peer.id, links);
    const nearby = (peers || []).find(p => p.is_online !== false && p.ip && !p.ip.startsWith('wan') &&
      (canonical(p.internet_device_id || p.id, links) === id ||
       (!peer.is_wan && peer.ip && addressIdentity(peer.id, peer.ip) && p.ip === peer.ip)));
    const internet = ((wan && wan.trusted_devices) || []).find(p => p.id === id);
    return {id, nearby, internet, mode:nearby ? 'nearby' : wan && wan.internet_mode_enabled && internet && (internet.is_online || connectedID === id) ? 'wan' : 'offline'};
  }
  function matches(message, peer, peers, links) {
    if (!peer) return false;
    const id = canonical(peer.internet_device_id || peer.id, links);
    const owner = canonical(message.peer_id || message.peer_ip, links);
    // Old address-only history has no continuity marker. Even another IP-only
    // peer cannot safely inherit it. Keep it stored, but do not attribute it.
    return !addressOnly(id) && !addressOnly(owner) && owner === id;
  }
  function normalize(message) {
    const result = {...message};
    result.reply_to_id = message.reply_to_id || message.replyToId || '';
    result.reply_to_sender = message.reply_to_sender || message.replyToSender || '';
    result.reply_to_text = message.reply_to_text || message.replyToText || '';
    result.is_forwarded = message.is_forwarded === true || message.isForwarded === true;
    result.reaction = message.reaction || "";
    result.local_reaction = message.local_reaction || "";
    result.reactions = {};
    for (const emoji of [message.reaction, message.local_reaction]) {
      if (emoji) result.reactions[emoji] = (result.reactions[emoji] || 0) + 1;
    }
    if (!result.attachment && result.file_name) result.attachment = {
      name:result.file_name, size:result.file_size, type:result.kind || 'file', status:result.status, progress:['Sending','Queued'].includes(result.status)?0:100
    };
    return result;
  }
  function merge(local, server) {
    const result = new Map();
    for (const msg of local || []) {
      if (msg.is_wan || msg.is_p2p || !msg._serverSynced || ['Queued','Sending'].includes(msg.status)) result.set(msg.id, msg);
    }
    for (const msg of server || []) result.set(msg.id, {...result.get(msg.id), ...normalize(msg), _serverSynced:true});
    return [...result.values()].sort((a,b) => new Date(a.at) - new Date(b.at));
  }
  function presenceLabel(peer) {
    if (!peer || peer.is_online === false) return 'Disconnected';
    return peer.nearby_state === 'reachable' ? 'Reachable (TCP hello)' : 'Discovered (reachability unconfirmed)';
  }
  const api = {canonical, learn, resolve, matches, normalize, merge, presenceLabel};
  if (typeof module !== 'undefined') module.exports = api;
  root.NearMitraChat = api;
})(typeof globalThis !== 'undefined' ? globalThis : this);
