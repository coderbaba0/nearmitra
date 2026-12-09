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
  // Stored claims separate conversations; they do not authenticate a peer.
  // Keep this tuple aligned with Go history.sameMessageContext. Route changes
  // and display aliases cannot move mutations between different stored claims.
  function sameContext(a,b) {
    const owner=a.peer_id || '',other=b.peer_id || '';
    return owner===other && (a.mine===true)===(b.mine===true) &&
      (a.is_ai===true || a.isAi===true)===(b.is_ai===true || b.isAi===true) &&
      (!!owner || (a.peer_ip || '')===(b.peer_ip || ''));
  }
  function findUnique(messages,id,predicate=()=>true) {
    let found=null;
    for(const message of messages || []) if(message.id===id && predicate(message)) {
      if(found) return null;
      found=message;
    }
    return found;
  }
  function findInContext(messages,message) {
    return findUnique(messages,message.id,saved=>sameContext(saved,message));
  }
  function inStoredConversation(message,peerID,peerIP) {
    return peerID?message.peer_id===peerID:!!peerIP && (message.peer_id===peerIP || !message.peer_id && message.peer_ip===peerIP);
  }
  function upsert(messages,message) {
    const matches=messages.filter(saved=>message.id && saved.id===message.id && sameContext(saved,message));
    if(matches.length>1) return false;
    if(matches.length) Object.assign(matches[0],message);
    else messages.push(message);
    return true;
  }
  function merge(local, server) {
    const key=m=>m.id?JSON.stringify([m.id,m.peer_id || '',m.peer_id?'':m.peer_ip || '',m.mine===true,m.is_ai===true || m.isAi===true]):Symbol('unidentified');
    const groups=new Map(),observed=new Map();
    const add=(map,m)=>{const k=key(m);if(!map.has(k))map.set(k,[]);map.get(k).push(m);};
    for(const msg of local || []) {
      if(!msg.id && msg._serverSynced) continue;
      if(msg.is_wan || msg.is_p2p || !msg._serverSynced || ['Queued','Sending'].includes(msg.status))add(groups,msg);
    }
    for(const raw of server || [])add(observed,{...normalize(raw),_serverSynced:true});
    // Keep same-context duplicates ambiguous without accumulating more copies
    // each poll. Grouping by the full tuple also keeps merging linear in size.
    for(const [k,rows] of observed) {
      const previous=groups.get(k) || [];
      if(rows.length===1 && previous.length<=1)groups.set(k,[{...previous[0],...rows[0]}]);
      else if(rows.length>1 || !previous.length)groups.set(k,rows);
    }
    return [...groups.values()].flat().sort((a,b) => new Date(a.at) - new Date(b.at));
  }
  function presenceLabel(peer) {
    if (!peer || peer.is_online === false) return 'Disconnected';
    return peer.nearby_state === 'reachable' ? 'Reachable (TCP hello)' : 'Discovered (reachability unconfirmed)';
  }
  const api = {canonical, learn, resolve, matches, normalize, sameContext, findUnique, findInContext, inStoredConversation, upsert, merge, presenceLabel};
  if (typeof module !== 'undefined') module.exports = api;
  root.NearMitraChat = api;
})(typeof globalThis !== 'undefined' ? globalThis : this);
