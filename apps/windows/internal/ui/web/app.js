
let cvMultiClassObjects = [
  { id: "OBJ_101", type: "Person (Worker)", category: "human", conf: 0.982, x: 0.20, y: 0.22, w: 0.18, h: 0.58, vx: 0.0012, vy: 0.0005, color: "#06B6D4", dist: "2.4m" },
  { id: "OBJ_102", type: "Livestock (HF Cow)", category: "animal", conf: 0.946, x: 0.52, y: 0.42, w: 0.24, h: 0.38, vx: -0.0008, vy: 0.0006, color: "#10B981", dist: "4.1m" },
  { id: "OBJ_103", type: "Tractor (Farm Vehicle)", category: "vehicle", conf: 0.961, x: 0.76, y: 0.30, w: 0.20, h: 0.45, vx: 0.0004, vy: -0.0004, color: "#F59E0B", dist: "6.8m" }
];
/* ==========================================================
   NearMitra Windows 11 Fluent 2 & Microsoft 365 Client Controller
   Targeted Peer Chat, Persistent Storage, Recents & Discovery
   ========================================================== */

let navigationHistory = ['radar'];

let appState = {
  connectionMode: "lan", // 'lan' (first/default) or 'p2p'
  filterSegment: "focused", // 'focused', 'other', 'iot'
  searchQuery: "",
  peers: [],
  lanDevices: [],
  wanState: null,
  pinnedDevices: JSON.parse(localStorage.getItem("nearmitra_pinned_devices") || "[]"),
  activePeer: null,
  activeLANDevice: null,
  router: {
    ssid: "NearMitra Mesh Wi-Fi",
    ip: "192.168.1.1",
    speed: "866 Mbps (Wi-Fi 6)",
    interface: "Wi-Fi"
  },
  messages: [],
  callHistory: [
    {
      id: "call_1",
      peerName: "Subham007",
      peerIP: "192.168.1.4",
      type: "Voice Call (HD Opus)",
      status: "Connected",
      duration: "03m 12s",
      at: new Date(Date.now() - 7200000)
    },
    {
      id: "call_2",
      peerName: "SM-M045F",
      peerIP: "192.168.1.7",
      type: "CCTV AI Stream",
      status: "Connected",
      duration: "08m 45s",
      at: new Date(Date.now() - 14400000)
    },
    {
      id: "call_3",
      peerName: "AVI",
      peerIP: "192.168.1.9",
      type: "Walkie PTT",
      status: "Connected",
      duration: "00m 58s",
      at: new Date(Date.now() - 86400000)
    }
  ],
  transfers: [],
  logs: [],
  theme: "dark",
  typingPeers: [],
  cctv: {
    active: false,
    selectedFilter: "Normal Feed",
    isRecording: false,
    torchOn: false
  },
  voice: {
    active: false,
    ptt: false,
    muted: false,
    speaker: true,
    noiseSuppression: true,
    callDuration: 74,
    audioLevels: [15, 25, 45, 75, 80, 65, 30, 15, 20, 35, 60, 85, 70, 45, 25, 10]
  },
  ai: {
    provider: "gemini",
    model: "Gemini 3.5 Pro",
    lastQuery: "",
    lastResponse: "",
    isBusy: false
  },
  iot: {
    pumpOn: false,
    soilMoisture: 34.8
  }
};

let recordingTimerInterval = null;
let recordingSeconds = 0;
let equalizerInterval = null;
let callDurationInterval = null;
let typingTimeout = null;

// Initialize Application
document.addEventListener("DOMContentLoaded", () => {
  loadPersistedData();
  initNavigation();
  initEqualizerBars();
  initCCTVFilters();
  renderRegisteredTargetsList();
  setTimeout(() => startCctvVisionPipeline(), 300);
  startStatePoller();
  initIncomingMediaAuthorization();
  startStreamSignalPoller();
  loadStreamingSecurity();
  // NOTE: Equalizer loop & call timer start only when a real call begins (startCallWithPeer / answerIncomingCall)
  renderMasterList();
  renderChatMessages();
  loadRecentFiles();
  initWanWebRTC();
  loadPcMicrophones();
  navigator.mediaDevices?.addEventListener?.('devicechange',loadPcMicrophones);
  showToast("NearMitra Windows engine ready; checking Nearby devices");
  if(typeof NearMitraHomeNavigation!=='undefined')NearMitraHomeNavigation.mountReturn(document,{storage:sessionStorage,location,isBusy:()=>!!(incomingMediaController?.busy||desktopCall?.session||wirelessAudio?.session||localHostCameraStream||hostPeerConnection||remotePeerConnection),notify:showToast});
});

// -----------------------------------------------------------------------------
// LOCAL PERSISTENCE (Saved Chat per Peer & Call History)
// -----------------------------------------------------------------------------
function loadPersistedData() {
  try {
    const savedTheme = localStorage.getItem("nearmitra_theme") || "dark";
    applyAppTheme(savedTheme);

    const savedChat = localStorage.getItem("nearmitra_persisted_chat");
    if (savedChat) {
      appState.messages = JSON.parse(savedChat);
    } else {
      appState.messages = [
        {
          id: "msg_init_1",
          peer_id: "",
          peer_ip: "",
          sender: "Farmitra Mesh",
          text: "NearMitra Direct Socket Ready. Select any device to start private peer-to-peer messaging.",
          mine: false,
          at: new Date(Date.now() - 360000),
          status: "Delivered",
          reactions: { "👍": 1 }
        }
      ];
    }

    const savedCalls = localStorage.getItem("nearmitra_call_history");
    if (savedCalls) {
      appState.callHistory = JSON.parse(savedCalls);
    }
  } catch (e) {
    console.error("Storage load error:", e);
  }
}

function savePersistedMessages() {
  try {
    localStorage.setItem("nearmitra_persisted_chat", JSON.stringify(appState.messages));
  } catch (e) { }
}

function savePersistedCalls() {
  try {
    localStorage.setItem("nearmitra_call_history", JSON.stringify(appState.callHistory));
  } catch (e) { }
}

// -----------------------------------------------------------------------------
// NAVIGATION & HISTORY STACK (Back Navigation)
// -----------------------------------------------------------------------------
function initNavigation() {
  document.querySelectorAll(".activity-btn").forEach(btn => {
    btn.addEventListener("click", () => {
      const tabKey = btn.getAttribute("data-tab");
      switchTab(tabKey, true);
    });
  });
}

function switchTab(tabKey, pushHistory = true) {
  if (tabKey === 'home' || tabKey === 'peers' || tabKey === 'lan') tabKey = 'radar';

  const currentActivePane = document.querySelector(".tab-pane.active");
  const currentTab = currentActivePane ? currentActivePane.id.replace("tab-", "") : "radar";

  if (pushHistory && currentTab !== tabKey) {
    if (navigationHistory[navigationHistory.length - 1] !== currentTab) {
      navigationHistory.push(currentTab);
    }
  }

  document.querySelectorAll(".activity-btn").forEach(b => {
    b.classList.toggle("active", b.getAttribute("data-tab") === tabKey);
  });
  document.querySelectorAll(".titlebar-menu .menu-item").forEach(m => {
    const txt = (m.innerText || "").toLowerCase();
    m.classList.toggle("active", (tabKey === 'radar' && txt === 'home') || txt.includes(tabKey));
  });
  document.querySelectorAll(".tab-pane").forEach(p => p.classList.remove("active"));

  const targetPane = document.getElementById(`tab-${tabKey}`);
  if (targetPane) {
    targetPane.classList.add("active");
  }

  if(remoteSensorPollTimer){clearInterval(remoteSensorPollTimer);remoteSensorPollTimer=null;}
  if (tabKey === 'chat') {
    renderChatMessages();renderMasterList();
  } else if (tabKey === 'recents') {
    loadRecentFiles();
    renderRecentCalls();
  } else if (tabKey === 'cctv') {
    populateCctvPeerSelect();
  } else if (tabKey === 'voice') {
    populateAudioPeerSelect();loadPcMicrophones();renderWirelessAudio();loadWirelessOutputs();loadAudioActivityWorkflow();
    const dashboard = document.getElementById("voiceDashboardView");
    const activeCallView = document.getElementById("voiceActiveCallView");
    if (!isCallActive) {
      if (dashboard) dashboard.style.display = "flex";
      if (activeCallView) activeCallView.style.display = "none";
      if (equalizerInterval) {
        clearInterval(equalizerInterval);
        equalizerInterval = null;
      }
    }
  } else if (tabKey === 'settings') {
    loadStreamingSecurity();
  } else if (tabKey === 'iot') {
    loadHardwareDiagnostics();loadIotConfiguration();pollRemoteSensors();loadResourceWorkspace();
    remoteSensorPollTimer=setInterval(()=>{pollRemoteSensors();loadRelaySchedules().catch(()=>{});},10000);
  } else if (tabKey === 'extensions') {
    loadExtensionCenter();
  } else if (tabKey === 'agents') {
    loadAgentConnections();
  }
}

function navigateBack() {
  if (navigationHistory.length > 0) {
    const prev = navigationHistory.pop();
    switchTab(prev, false);
  } else {
    switchTab('radar', false);
  }
}

// -----------------------------------------------------------------------------
// CONNECTION MODE SWITCHER (Nearby vs P2P vs Internet/WAN)
// -----------------------------------------------------------------------------
function setConnectionMode(mode) {
  if (mode === "lan") mode = "nearby";
  appState.connectionMode = mode;

  const btnNearby = document.getElementById("btnModeNearby") || document.getElementById("btnModeLAN");
  const btnP2P = document.getElementById("btnModeP2P");
  const btnWAN = document.getElementById("btnModeWAN");

  if (btnNearby) btnNearby.classList.toggle("active", mode === "nearby");
  if (btnP2P) btnP2P.classList.toggle("active", mode === "p2p");
  if (btnWAN) btnWAN.classList.toggle("active", mode === "wan");

  if (mode === "nearby") {
    scanLANSubnet();
  } else if (mode === "wan") {
    fetchWanState();
  }
  renderMasterList();
}

function onMasterSearchInput(val) {
  appState.searchQuery = (val || "").toLowerCase().trim();
  const clearBtn = document.getElementById("masterSearchClearBtn");
  if (clearBtn) {
    clearBtn.style.display = appState.searchQuery ? "block" : "none";
  }
  renderMasterList();
}

function clearMasterSearch() {
  const input = document.getElementById("masterSearchInput");
  if (input) {
    input.value = "";
    input.focus();
  }
  const clearBtn = document.getElementById("masterSearchClearBtn");
  if (clearBtn) {
    clearBtn.style.display = "none";
  }
  appState.searchQuery = "";
  renderMasterList();
}

function filterSegment(seg) {
  appState.filterSegment = seg;
  const pillActive = document.getElementById("segPillActive");
  const pillAll = document.getElementById("segPillAll");
  const pillIoT = document.getElementById("segPillIoT");
  if (pillActive) pillActive.classList.toggle("active", seg === "focused");
  if (pillAll) pillAll.classList.toggle("active", seg === "other");
  if (pillIoT) pillIoT.classList.toggle("active", seg === "iot");
  renderMasterList();
}

function filterMasterList(query) {
  onMasterSearchInput(query);
}

// -----------------------------------------------------------------------------
// STATE POLLER & SYNC (5-Second Interval)
// -----------------------------------------------------------------------------
function startStatePoller() {
  fetchState();
  setInterval(fetchState, 1000);
}

let stateRequestPending = false;
let chatPollGeneration = 0;
// RAM-only acknowledgement of a snapshot actually applied by this page.
// A new page or successful clear must request a complete saved snapshot.
let chatHistoryRevision = "";
let chatHistoryRevisionGeneration = -1;
let chatHistoryPagesSupported = true;
let chatHistoryPagesRetryAt = 0;
function applyHistoryPollResult(data, historyGeneration, previousRevision) {
  const revision = typeof data.chat_revision === "string" && /^[a-f0-9]{64}$/.test(data.chat_revision) ? data.chat_revision : "";
  const unchanged = !!previousRevision && revision === previousRevision && data.chat_history_unchanged === true && data.chat_messages === undefined;
  updateUIFromState(data, historyGeneration, unchanged);
  if (historyGeneration === chatPollGeneration) {
    const full = Array.isArray(data.chat_messages) && data.chat_history_unchanged !== true;
    chatHistoryRevision = !appState.chatStorageError && (full || unchanged) ? revision : "";
    chatHistoryRevisionGeneration = historyGeneration;
  }
}
async function fetchState() {
  if (stateRequestPending) return;
  stateRequestPending = true;
  const historyGeneration = chatPollGeneration;
  const previousRevision = chatHistoryRevisionGeneration === historyGeneration ? chatHistoryRevision : "";
  try {
    let handled = false;
    if (chatHistoryPagesSupported && performance.now() >= chatHistoryPagesRetryAt && typeof NearMitraHistoryPages !== "undefined") {
      const result = await NearMitraHistoryPages.load({fetch,previousRevision,
        isCurrent:()=>historyGeneration===chatPollGeneration,
        onState:data=>updateUIFromState(data,historyGeneration)});
      if (result.kind === "legacy") {
        chatHistoryPagesSupported = false;
        applyHistoryPollResult(result.data,historyGeneration,previousRevision);
        handled = true;
      } else if (result.kind === "snapshot" || result.kind === "unchanged" || result.kind === "health") {
        const history = result.kind === "health" ? {
          chat_history_error:result.data.chat_history_error,
          chat_history_limit_exceeded:result.data.chat_history_limit_exceeded
        } : result.kind === "snapshot" ? {chat_messages:result.messages,chat_revision:result.revision} : {chat_history_unchanged:true,chat_revision:result.revision};
        // Do not replay old peer/voice/transfer state after reading older pages.
        applyHistoryPollResult({...history,typing_peers:appState.typingPeers},historyGeneration,previousRevision);
        handled = true;
      } else if (result.kind === "cancelled") {
        handled = true;
      } else {
        // One compatible full refresh prevents starvation under active writes.
        // No partial rows were merged; avoid repeated paging races for 5s.
        chatHistoryPagesRetryAt = performance.now() + 5000;
      }
    }
    if (!handled && historyGeneration === chatPollGeneration) {
      const res = await fetch("/api/state?chat_revision=" + encodeURIComponent(previousRevision));
      if (res.ok) {
        const data = await res.json();
        applyHistoryPollResult(data,historyGeneration,previousRevision);
      } else {
        chatHistoryRevision = "";
      }
    }
  } catch (err) {
    // A failed read/apply never acknowledges a snapshot or retries an action.
    chatHistoryRevision = "";
  } finally {
    stateRequestPending = false;
  }
  fetchWanState();
}

function updateUIFromState(data, historyGeneration = chatPollGeneration, historyUnchanged = false) {
  const historyCurrent = historyGeneration === chatPollGeneration;
  const historyWasFailed = !!appState.chatStorageError;
  const historyWasLimited = appState.chatHistoryLimitExceeded === true;
  const historyFailed = typeof data.chat_history_error === "string" && data.chat_history_error.length > 0;
  if (historyCurrent) {
    if (historyFailed) {
      appState.chatStorageError = true;
      appState.chatHistoryLimitExceeded = data.chat_history_limit_exceeded === true;
      if (!historyWasFailed || historyWasLimited !== appState.chatHistoryLimitExceeded) showToast(chatHistoryWarningMessage());
    } else if (Array.isArray(data.chat_messages) || historyUnchanged) {
      appState.chatStorageError = false;
      appState.chatHistoryLimitExceeded = false;
    }
  }
  if (data.local_device) {
    appState.localNodeName = data.local_device.name;
    appState.localNodeID = data.local_device.id;
    appState.localNodeIP = data.local_device.ip;
    appState.localNodeAvatarEmoji = data.local_device.avatar_emoji || "💻";

    const userAvatarEl = document.getElementById("userAvatarNodeDisplay");
    if (userAvatarEl) {
      userAvatarEl.innerText = appState.localNodeAvatarEmoji;
    }
  }

  if (data.peers) {
    const seenMap = new Map();
    (data.peers || []).forEach(p => {
      const key = (p.ip || p.id || '').trim();
      if (!key) return;
      if (!seenMap.has(key)) {
        seenMap.set(key, p);
      } else {
        const existing = seenMap.get(key);
        if (!existing.is_online && p.is_online) {
          seenMap.set(key, p);
        }
      }
    });
    const cleanPeers = Array.from(seenMap.values());
    appState.peers = cleanPeers;
    renderWirelessAudio();
    const peerBadge = document.getElementById("badgePeerCount");
    if (peerBadge) peerBadge.innerText = cleanPeers.length;
    const modeP2P = document.getElementById("modeP2PBadge");
    if (modeP2P) modeP2P.innerText = cleanPeers.length;
  }

  if (data.lan_devices) {
    appState.lanDevices = data.lan_devices;
    const modeNearby = document.getElementById("modeNearbyBadge") || document.getElementById("modeLANBadge");
    if (modeNearby) modeNearby.innerText = data.lan_devices.length;
  }

  if (data.router) {
    appState.router = data.router;
    document.getElementById("meshStatusHeader").innerText = `${data.router.interface || 'Wi-Fi 6'} • ${data.router.speed || '866 Mbps'}`;
    document.getElementById("localNodeIP").innerText = data.router.ip || "192.168.1.1";
  }

  if (data.logs) {
    appState.logs = data.logs;
    renderLogs(data.logs);
  }

  if (data.transfers) {
    appState.transfers = data.transfers;
    renderTransfers(data.transfers);
  }

  if (data.settings) {
    const chk = document.getElementById("chkAutoStart");
    if (chk && data.settings.autostart !== undefined && document.activeElement !== chk) {
      chk.checked = data.settings.autostart;
    }
    const chkNotif = document.getElementById("chkNotifications");
    if (chkNotif && data.settings.notifications !== undefined && document.activeElement !== chkNotif) {
      chkNotif.checked = data.settings.notifications;
    }
    const saveDirEl = document.getElementById("saveDirDisplay");
    if (saveDirEl && data.settings.save_dir) {
      saveDirEl.innerText = data.settings.save_dir;
    }
    if (data.settings.theme && !localStorage.getItem("nearmitra_theme")) {
      applyAppTheme(data.settings.theme);
    }
  }

  // ── Typing Indicator Sync ──
  appState.typingPeers = data.typing_peers || [];
  renderPeerTyping();

  if (historyCurrent && !historyFailed && Array.isArray(data.chat_messages)) {
    resolveChatRoute(appState.activePeer);
    const previous = new Set(appState.messages.map(m=>m.id));
    const uncertain = appState.messages.filter(message=>message.status==='Delivery uncertain');
    const liveSending = appState.messages.filter(message=>message.mine && message.status==='Sending' && message.attachment);
    appState.messages = NearMitraChat.merge(appState.messages,data.chat_messages);
    for (const message of appState.messages) {
      const live=message.status==='Sending' && message.attachment && NearMitraChat.findInContext(liveSending,message);
      if(live) {
        const progress=live.attachment.progress;
        const observed=message.attachment.progress;
        if(Number.isFinite(progress) && progress>=0 && progress<=100) {
          message.attachment.progress=Number.isFinite(observed) && observed>=0 && observed<=100 ? Math.max(progress,observed) : progress;
        }
      }
      if (['Sending','Queued'].includes(message.status) && NearMitraChat.findInContext(uncertain,message)) {
        message.status='Delivery uncertain';
        if(message.attachment)message.attachment.status='Delivery uncertain';
      }
    }
    const incoming = data.chat_messages.filter(m=>!m.mine && !previous.has(m.id)).at(-1);
    if (!appState.activePeer && incoming) {
      appState.activePeer = (appState.peers || []).find(p=>p.id===incoming.peer_id || p.ip===incoming.peer_ip) ||
        {id:incoming.peer_id,ip:incoming.peer_ip,name:incoming.sender,is_wan:incoming.is_wan};
      updateDetailViewForPeer(appState.activePeer);
    }
    savePersistedMessages();
    syncIncomingIndicators(true);
    renderChatMessages();
    if(appState.activePeer) updateDetailViewForPeer(appState.activePeer);
  } else if (historyCurrent && !historyFailed && historyUnchanged) {
    // Transfers and peer routes can change independently of saved history.
    // Preserve their projection without merging or persisting unchanged rows.
    resolveChatRoute(appState.activePeer);
    syncIncomingIndicators(true);
    renderChatMessages();
    if (appState.activePeer) updateDetailViewForPeer(appState.activePeer);
  } else if (historyCurrent && (historyWasFailed !== !!appState.chatStorageError || historyWasLimited !== (appState.chatHistoryLimitExceeded === true))) renderChatMessages();

  // ── Incoming Call Ringing Overlay ──
  if (data.voice) {
    if (data.voice.ringing && !appState._ringingShown) {
      appState._ringingShown = true;
      showIncomingCallOverlay(data.voice.peer_name || "Unknown", data.voice.peer_ip || "", data.voice.is_video);
    } else if (!data.voice.ringing && appState._ringingShown) {
      appState._ringingShown = false;
      hideIncomingCallOverlay();
    }
  }

  populateCctvPeerSelect();
  populateAudioPeerSelect();
  renderMasterList();
  if(typeof NearMitraHomeNavigation!=='undefined')NearMitraHomeNavigation.applyPending({storage:sessionStorage,ready:Object.hasOwn(data,'peers')&&(data.peers===null||Array.isArray(data.peers)),peers:appState.peers,wanPeers:appState.wanState?.trusted_devices??null,selectPeer:selectPeerByIdOrIP,selectWanPeer:selectWanPeerForChat,navigate:key=>switchTab(key,true),selectMediaTarget:applyMediaHandoffTarget,focus:selector=>{if(selector==='#pillRecentsCalls')setRecentsView('calls');const node=document.querySelector(selector);if(node){node.scrollIntoView({block:'center'});if(typeof node.focus==='function')node.focus();}},notify:showToast});
}

// A Home/Devices handoff selects UI state only. Do not dispatch change events:
// the existing media change handlers can stop a stream or change its owner.
// Retain the exact reported target through saved-state polls, or retain an empty
// selector until the operator explicitly chooses; never fall through to peer B.
const mediaHandoffTargets = new Map();
function applyMediaHandoffTarget(handoff) {
  let chosen = null;
  if (handoff) {
    const id = ({camera:'cctvPeerSelect',audio:'audioPeerSelect'})[handoff.page];
    const element = id && document.getElementById(id);
    if (!element) { showToast('Open the media controls and select a Nearby device before continuing.'); return; }
    const previous = mediaHandoffTargets.get(id);
    if (previous) previous.element.removeEventListener('change', previous.release);
    const entry = {element, target:handoff.target};
    entry.release = event => {
      if (!event.isTrusted || mediaHandoffTargets.get(id) !== entry) return;
      mediaHandoffTargets.delete(id);
      element.removeEventListener('change', entry.release);
    };
    element.addEventListener('change', entry.release);
    mediaHandoffTargets.set(id, entry);
    chosen = entry;
  }
  for (const entry of mediaHandoffTargets.values()) {
    const {element} = entry, target = entry.target;
    const current = target && (appState.peers || []).find(peer => peer.id === target.id && peer.ip === target.ip && peer.is_online === true);
    if (current && Array.from(element.options).some(option => option.value === target.ip)) {
      element.value = target.ip;
    } else {
      entry.target = null;
      let placeholder = Array.from(element.options).find(option => option.value === '');
      if (!placeholder) { placeholder = document.createElement('option'); placeholder.value = ''; element.insertBefore(placeholder, element.firstChild); }
      placeholder.textContent = 'Select a Nearby device before starting media';
      element.value = '';
    }
  }
  if (chosen && !chosen.target) showToast('No current Nearby media target is selected. Select a device in these controls before starting media.');
}

// -----------------------------------------------------------------------------
// AVATAR & INITIALS HELPER
// -----------------------------------------------------------------------------
function renderAvatarCircle(name, avatarEmoji, isNearMitra, isRouter, deviceType) {
  if (isRouter || deviceType === "router") {
    return `
      <div class="card-avatar-circle bg-purple">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;">
          <rect x="2" y="2" width="20" height="8" rx="2"/>
          <rect x="2" y="14" width="20" height="8" rx="2"/>
        </svg>
      </div>`;
  }

  let emoji = (avatarEmoji || "").trim();
  if (!emoji && name) {
    // Check if name has leading or embedded emoji
    const emojiRegex = /(\p{Extended_Pictographic}|\p{Emoji_Presentation})/u;
    const match = name.match(emojiRegex);
    if (match) {
      emoji = match[0];
    }
  }

  let iconBg = isNearMitra ? "bg-emerald" : "bg-blue";
  if (deviceType === "printer") iconBg = "bg-amber";
  if (deviceType === "camera") iconBg = "bg-emerald";

  if (emoji) {
    return `<div class="card-avatar-circle ${iconBg} card-avatar-emoji">${escapeHTML(emoji)}</div>`;
  }

  if (isNearMitra || name) {
    const initials = getInitials(name);
    return `<div class="card-avatar-circle ${iconBg}">${escapeHTML(initials)}</div>`;
  }

  return `
    <div class="card-avatar-circle ${iconBg}">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:16px;height:16px;">
        <rect x="2" y="2" width="20" height="8" rx="2"/>
        <rect x="2" y="14" width="20" height="8" rx="2"/>
      </svg>
    </div>`;
}

// -----------------------------------------------------------------------------
// PINNED DEVICES HELPER FUNCTIONS
// -----------------------------------------------------------------------------
function isDevicePinned(key) {
  if (!key) return false;
  const list = appState.pinnedDevices || [];
  return list.includes(key);
}

function togglePinDevice(key, e) {
  if (e) {
    e.stopPropagation();
    e.preventDefault();
  }
  if (!key) return;
  if (!Array.isArray(appState.pinnedDevices)) {
    appState.pinnedDevices = [];
  }
  const idx = appState.pinnedDevices.indexOf(key);
  if (idx >= 0) {
    appState.pinnedDevices.splice(idx, 1);
    showToast("Device unpinned 📌");
  } else {
    appState.pinnedDevices.push(key);
    showToast("Device pinned to top! 📌");
  }
  try {
    localStorage.setItem("nearmitra_pinned_devices", JSON.stringify(appState.pinnedDevices));
  } catch (err) {}
  renderMasterList();
}

// -----------------------------------------------------------------------------
// MASTER LIST RENDERING (Nearby, P2P, and Internet/WAN)
// -----------------------------------------------------------------------------
function renderMasterList() {
  const container = document.getElementById("masterItemsList");
  if (!container) return;

  const mode = appState.connectionMode || "nearby";
  const q = (appState.searchQuery || "").toLowerCase().trim();
  const seg = appState.filterSegment || "focused";

  let html = "";
  const nearbySelections = [], lanSelections = [], pinActions = [];

  if (mode === "wan") {
    renderWANView();
    return;
  }

  if (mode === "p2p") {
    let rawPeers = [...(appState.peers || [])];
    
    // Strict deduplication by IP and ID
    const seenMap = new Map();
    rawPeers.forEach(p => {
      const key = (p.ip || p.id || '').trim();
      if (!key) return;
      if (!seenMap.has(key)) {
        seenMap.set(key, p);
      } else {
        const existing = seenMap.get(key);
        if (!existing.is_online && p.is_online) {
          seenMap.set(key, p);
        }
      }
    });
    let peers = Array.from(seenMap.values());

    if (q) {
      peers = peers.filter(p => (p.name || '').toLowerCase().includes(q) || (p.ip || '').includes(q));
    }

    // Stable deterministic sort:
    // 1. Pinned devices first
    // 2. Online peers second
    // 3. Alphabetical / IP ascending
    peers.sort((a, b) => {
      const aPinned = (isDevicePinned(a.id) || isDevicePinned(a.ip) || isDevicePinned(a.name)) ? 1 : 0;
      const bPinned = (isDevicePinned(b.id) || isDevicePinned(b.ip) || isDevicePinned(b.name)) ? 1 : 0;
      if (aPinned !== bPinned) return bPinned - aPinned;

      const aOnline = a.is_online ? 1 : 0;
      const bOnline = b.is_online ? 1 : 0;
      if (aOnline !== bOnline) return bOnline - aOnline;
      return (a.name || '').localeCompare(b.name || '');
    });

    html += `
      <div class="list-group-header">
        <span>ONLINE P2P PEERS</span>
        <span class="group-count-badge">${peers.length}</span>
      </div>
    `;

    if (peers.length === 0) {
      html += `
        <div style="padding: 24px 12px; text-align: center; color: var(--text-muted); font-size: 12px;">
          <p style="margin-bottom: 8px;">No NearMitra App Peers Discovered</p>
          <button class="btn btn-sm btn-secondary" onclick="openManualPairModal()">+ Pair IP</button>
        </div>
      `;
    } else {
      peers.forEach((p) => {
        const isActive = appState.activePeer && (NearMitraChat.canonical(appState.activePeer.internet_device_id || appState.activePeer.id,chatDeviceLinks) === NearMitraChat.canonical(p.internet_device_id || p.id,chatDeviceLinks));
        const isTyping = isChatPeerTyping(p);
        const peerRoute = resolveChatRoute(p);
        const isOnline = peerRoute.mode !== 'offline';
        const avatarHTML = renderAvatarCircle(p.name, p.avatar_emoji, true, false, "phone");
        const selectTarget = String(p.id || p.ip || '');
        const pinTarget = String(p.ip || p.id || p.name || '');
        nearbySelections.push(() => selectPeerByIdOrIP(selectTarget));
        pinActions.push(event => togglePinDevice(pinTarget, event));
        const isPinned = isDevicePinned(p.id) || isDevicePinned(p.ip) || isDevicePinned(p.name);

        html += `
          <div class="master-item-card ${isActive ? 'active' : ''}" data-nearby-select>
            ${avatarHTML}
            <div class="card-content">
              <div class="card-top-row">
                <span class="card-title">
                  ${escapeHTML(p.name)}
                </span>
                <div style="display:flex; align-items:center; gap:4px;">
                  ${incomingDeviceBadge(p)}
                  <span class="card-time">${isTyping ? '<span style="color:var(--primary-emerald); font-weight:600;">typing…</span>' : (isOnline ? 'Online' : 'Offline')}</span>
                  <button class="btn-card-pin ${isPinned ? 'pinned' : ''}" data-device-pin title="${isPinned ? 'Unpin device' : 'Pin device to top'}">
                    <svg viewBox="0 0 24 24" fill="${isPinned ? '#10B981' : 'none'}" stroke="currentColor" stroke-width="2" style="width:13px;height:13px; transform: rotate(45deg);">
                      <path d="M12 17v5"></path>
                      <path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"></path>
                    </svg>
                  </button>
                </div>
              </div>
              <div class="card-sub-row">
                <span class="card-snippet highlight">${isTyping ? '💬 Typing message...' : (isOnline ? (peerRoute.mode === 'nearby' ? escapeHTML(String(p.ip || '')) + ' • Nearby ready' : 'Internet ready') : 'Offline • Messages queued')}</span>
                <span class="card-badge-pill bg-emerald-dim">${peerRoute.mode === 'nearby' ? NearMitraChat.presenceLabel(p) : peerRoute.mode === 'wan' ? 'Internet' : 'Offline'}</span>
              </div>
            </div>
          </div>
        `;
      });
    }

    // Open hardware diagnostics without inventing connected peripherals.
    if (seg === "all" || seg === "iot" || seg === "focused") {
      html += `<div class="list-group-header">HARDWARE & IOT</div>
        <div class="master-item-card" onclick="switchTab('iot',true)"><div class="card-content"><div class="card-title">Windows hardware & Nearby sharing</div><div class="card-snippet">Scan connected devices and manage audio</div></div></div>`;
    }

  } else {
    // NEARBY / LAN SUB-NET MODE (with stable sorting, search filter, avatar emojis, and pin-to-top)
    let lanDevs = [...(appState.lanDevices || [])];
    if (q) {
      lanDevs = lanDevs.filter(d => {
        const matchedPeer = (appState.peers || []).find(p => p.ip === d.ip);
        const displayName = matchedPeer ? matchedPeer.name : (d.hostname || d.ip);
        return displayName.toLowerCase().includes(q) || (d.ip || '').includes(q) || (d.device_type || '').toLowerCase().includes(q);
      });
    }

    // Stable deterministic sort:
    // 1. Pinned devices first
    // 2. NearMitra P2P Ready first
    // 3. Gateway (.1) second
    // 4. Ascending IPv4 numeric order
    lanDevs.sort((a, b) => {
      const aPinned = (isDevicePinned(a.ip) || isDevicePinned(a.hostname)) ? 1 : 0;
      const bPinned = (isDevicePinned(b.ip) || isDevicePinned(b.hostname)) ? 1 : 0;
      if (aPinned !== bPinned) return bPinned - aPinned;

      const aNear = (appState.peers || []).some(p => p.ip === a.ip) || a.is_nearmitra ? 1 : 0;
      const bNear = (appState.peers || []).some(p => p.ip === b.ip) || b.is_nearmitra ? 1 : 0;
      if (aNear !== bNear) return bNear - aNear;

      const aRouter = a.device_type === "router" || (a.ip || '').endsWith(".1") ? 1 : 0;
      const bRouter = b.device_type === "router" || (b.ip || '').endsWith(".1") ? 1 : 0;
      if (aRouter !== bRouter) return bRouter - aRouter;

      const ipA = (a.ip || "0.0.0.0").split(".").map(Number);
      const ipB = (b.ip || "0.0.0.0").split(".").map(Number);
      for (let i = 0; i < 4; i++) {
        const diff = (ipA[i] || 0) - (ipB[i] || 0);
        if (diff !== 0) return diff;
      }
      return 0;
    });

    html += `
      <div class="list-group-header">
        <span>NEARBY HOSTS (${lanDevs.length})</span>
        <button class="mini-tool-btn" onclick="scanLANSubnet()" title="Re-Scan Subnet">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21.5 2v6h-6M21.34 15.57a10 10 0 1 1-.57-8.38l5.67-5.67"/></svg>
        </button>
      </div>
    `;

    if (lanDevs.length === 0) {
      html += `
        <div style="padding: 24px 12px; text-align: center; color: var(--text-muted); font-size: 12px;">
          <p style="margin-bottom: 8px;">Scanning Local Subnet Range...</p>
          <button class="btn btn-sm btn-primary" onclick="scanLANSubnet()">Scan Subnet Now</button>
        </div>
      `;
    } else {
      lanDevs.forEach((dev) => {
        const matchedPeer = (appState.peers || []).find(p => p.ip === dev.ip);
        const displayName = matchedPeer ? matchedPeer.name : (dev.hostname || dev.ip);
        const isNearMitra = dev.is_nearmitra || !!matchedPeer;
        const statusRoute = matchedPeer ? resolveChatRoute(matchedPeer) : {mode:'offline'};
        const isOnline = statusRoute.mode !== 'offline';
        const avatarEmoji = (matchedPeer && matchedPeer.avatar_emoji) ? matchedPeer.avatar_emoji : dev.avatar_emoji;
        const isRouter = dev.device_type === "router" || dev.ip.endsWith(".1");

        let devBadge = isNearMitra ? (isOnline ? (statusRoute.mode === 'nearby' ? NearMitraChat.presenceLabel(matchedPeer) : 'Internet') : 'Offline') : "LAN Host";
        if (isRouter) {
          devBadge = "Gateway";
        } else if (dev.device_type === "printer") {
          devBadge = "Printer";
        } else if (dev.device_type === "camera") {
          devBadge = "CCTV";
        }

        const avatarHTML = renderAvatarCircle(displayName, avatarEmoji, isNearMitra, isRouter, dev.device_type);
        const isActive = appState.activeLANDevice && appState.activeLANDevice.ip === dev.ip;
        const selectTarget = String(dev.ip || '');
        const pinTarget = String(dev.ip || displayName || '');
        lanSelections.push(() => selectLANDeviceByIP(selectTarget));
        pinActions.push(event => togglePinDevice(pinTarget, event));
        const isPinned = isDevicePinned(dev.ip) || isDevicePinned(displayName);

        html += `
          <div class="master-item-card ${isActive ? 'active' : ''}" data-lan-select>
            ${avatarHTML}
            <div class="card-content">
              <div class="card-top-row">
                <span class="card-title">
                  ${escapeHTML(displayName)}
                </span>
                <div style="display:flex; align-items:center; gap:4px;">
                  ${incomingDeviceBadge({id:dev.id || dev.ip,ip:dev.ip,name:displayName})}
                  <span class="card-time">${isNearMitra ? (isOnline ? 'Online' : 'Offline') : (dev.ping_ms || 2) + 'ms'}</span>
                  <button class="btn-card-pin ${isPinned ? 'pinned' : ''}" data-device-pin title="${isPinned ? 'Unpin device' : 'Pin device to top'}">
                    <svg viewBox="0 0 24 24" fill="${isPinned ? '#10B981' : 'none'}" stroke="currentColor" stroke-width="2" style="width:13px;height:13px; transform: rotate(45deg);">
                      <path d="M12 17v5"></path>
                      <path d="M9 10.76a2 2 0 0 1-1.11 1.79l-1.78.9A2 2 0 0 0 5 15.24V16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1v-.76a2 2 0 0 0-1.11-1.79l-1.78-.9A2 2 0 0 1 15 10.76V7a1 1 0 0 1 1-1 2 2 0 0 0 0-4H8a2 2 0 0 0 0 4 1 1 0 0 1 1 1z"></path>
                    </svg>
                  </button>
                </div>
              </div>
              <div class="card-sub-row">
                <span class="card-snippet">${escapeHTML(String(dev.ip || ''))} • ${isNearMitra ? (isOnline ? (statusRoute.mode === 'nearby' ? 'Nearby ready' : 'Internet ready') : 'App offline') : 'TCP Port ' + escapeHTML(String((dev.open_ports || [])[0] || '80'))}</span>
                <span class="card-badge-pill ${isNearMitra ? 'bg-emerald-dim' : 'bg-blue-dim'}">${devBadge}</span>
              </div>
            </div>
          </div>
        `;
      });
    }
  }

  container.innerHTML = html;
  // Claimed device values remain captured data, never executable attributes.
  container.querySelectorAll('[data-nearby-select]').forEach((row, index) => { row.onclick = nearbySelections[index]; });
  container.querySelectorAll('[data-lan-select]').forEach((row, index) => { row.onclick = lanSelections[index]; });
  container.querySelectorAll('[data-device-pin]').forEach((button, index) => { button.onclick = pinActions[index]; });
}

// Select peer by ID or IP
function selectPeerByIdOrIP(idOrIP) {
  const peer = (appState.peers || []).find(p => p.id === idOrIP || p.ip === idOrIP);
  if (peer) {
    appState.activePeer = peer;
    updateDetailViewForPeer(peer);
    renderMasterList();
    renderChatMessages();
    switchTab('chat', true);
  }
}

function selectPeer(idx) {
  if (appState.peers && appState.peers[idx]) {
    selectPeerByIdOrIP(appState.peers[idx].id || appState.peers[idx].ip);
  }
}

// Select LAN device by IP
function selectLANDeviceByIP(ip) {
  const dev = (appState.lanDevices || []).find(d => d.ip === ip);
  if (dev) {
    appState.activeLANDevice = dev;
    const matchedPeer = (appState.peers || []).find(p => p.ip === dev.ip);
    if (matchedPeer) {
      appState.activePeer = matchedPeer;
      updateDetailViewForPeer(matchedPeer);
    } else {
      appState.activePeer = {
        id: dev.ip,
        name: dev.hostname || dev.ip,
        ip: dev.ip,
        port: 43889
      };
      updateDetailViewForLAN(dev);
    }
    renderMasterList();
    renderChatMessages();
    switchTab('chat', true);
  }
}

function selectLANDevice(idx) {
  if (appState.lanDevices && appState.lanDevices[idx]) {
    selectLANDeviceByIP(appState.lanDevices[idx].ip);
  }
}

function updateDetailViewForPeer(peer) {
  renderPeerTyping();
  let emoji = (peer.avatar_emoji || "").trim();
  if (!emoji && peer.name) {
    const emojiRegex = /(\p{Extended_Pictographic}|\p{Emoji_Presentation})/u;
    const match = peer.name.match(emojiRegex);
    if (match) emoji = match[0];
  }
  const avatarDisplay = emoji || getInitials(peer.name);
  const chatRoute = resolveChatRoute(peer);
  const isWan = chatRoute.mode === 'wan';
  document.querySelectorAll('[title="Voice Call"], [title="Video Call"], [onclick*= "voice_call"], [onclick*= "video_call"]').forEach(button => { button.disabled = chatRoute.mode !== 'nearby'; });

  // Radar / Hero
  document.getElementById("heroPeerName").innerText = peer.name;
  document.getElementById("heroPeerStatus").innerText = chatRoute.mode === "offline" ? "Offline" : "Online • " + (isWan ? "Internet" : "Nearby");
  document.getElementById("heroPeerType").innerText = isWan ? "NearMitra Internet WAN" : "NearMitra Nearby (route unverified)";
  document.getElementById("heroPeerIP").innerText = isWan ? "Internet Peer" : (chatRoute.nearby?.ip || peer.ip || "—");
  const heroAvatar = document.getElementById("heroPeerAvatar");
  if (heroAvatar) heroAvatar.innerText = avatarDisplay;

  // Chat Header
  document.getElementById("chatHeaderTitle").innerText = peer.name;
  const chatInitials = document.getElementById("chatHeaderInitials");
  if (chatInitials) chatInitials.innerText = avatarDisplay;
  document.getElementById("chatHeaderStatus").innerText = chatRoute.mode === "offline" ? "Offline • Messages queued" : isWan ? "Online • Internet" : `Online • Nearby (${chatRoute.nearby.ip}) · ${NearMitraChat.presenceLabel(chatRoute.nearby)}`;
  const dropLabel = document.getElementById("dropTargetLabel");
  if (dropLabel) dropLabel.innerText = isWan ? `Transfer to ${peer.name} (WAN Mesh)` : `Transfer to ${peer.name} (${chatRoute.nearby?.ip || peer.ip})`;

  // Voice & Video Call
  document.getElementById("callPeerTitle").innerText = peer.name;
  const callInitials = document.getElementById("callAvatarInitials");
  if (callInitials) callInitials.innerText = avatarDisplay;
  const remoteVidName = document.getElementById("remotePeerVideoName");
  if (remoteVidName) remoteVidName.innerText = peer.name;
  const remoteVidInitials = document.getElementById("remoteAvatarInitials");
  if (remoteVidInitials) remoteVidInitials.innerText = avatarDisplay;
}

function updateDetailViewForLAN(dev) {
  const name = dev.hostname || dev.ip;
  const avatarInitials = getInitials(name);

  document.getElementById("heroPeerName").innerText = name;
  document.getElementById("heroPeerStatus").innerText = "Discovered host (app reachability unconfirmed)";
  document.getElementById("heroPeerType").innerText = `Subnet ${dev.device_type || 'LAN Host'}`;
  document.getElementById("heroPeerIP").innerText = dev.ip;

  document.getElementById("chatHeaderTitle").innerText = name;
  document.getElementById("chatHeaderInitials").innerText = avatarInitials;
  document.getElementById("chatHeaderStatus").innerText = `LAN IP: ${dev.ip} (Port 43889)`;
  const dropLabel = document.getElementById("dropTargetLabel");
  if (dropLabel) dropLabel.innerText = `Transfer to ${name} (${dev.ip})`;

  document.getElementById("callPeerTitle").innerText = name;
  const callInitials = document.getElementById("callAvatarInitials");
  if (callInitials) callInitials.innerText = avatarInitials;
  const remoteVidName = document.getElementById("remotePeerVideoName");
  if (remoteVidName) remoteVidName.innerText = name;
  const remoteVidInitials = document.getElementById("remoteAvatarInitials");
  if (remoteVidInitials) remoteVidInitials.innerText = avatarInitials;
}

async function scanLANSubnet() {
  showToast("Scanning LAN Subnet Range (192.168.1.x)...");
  try {
    await fetch("/api/lan/scan");
  } catch (e) { }
}

function refreshDiscoveryState() {
  showToast("Broadcasting UDP Beacon across all Network Adapters...");
  fetch("/api/discovery/rescan");
}

// -----------------------------------------------------------------------------
// P2P ENCRYPTED CHAT (Targeted to Selected Peer + Persistent + Clear Chat)
// -----------------------------------------------------------------------------

function incomingChatItems(){
 return typeof NearMitraTransfers==='undefined'?appState.messages:NearMitraTransfers.project(appState.messages,appState.transfers);
}
let incomingReadIDs = new Set();
let incomingBaselineReady=false;
try{const saved=localStorage.getItem('nearmitra_incoming_read_v1');if(saved){incomingReadIDs=new Set(JSON.parse(saved));incomingBaselineReady=true;}}catch(_){}
function incomingItemKey(m){return (m.peer_id || m.peer_ip || '')+'|'+m.id;}
function visibleChatIsOpen(){return document.getElementById('tab-chat')?.classList?.contains('active') && document.visibilityState!=='hidden' && (!document.hasFocus || document.hasFocus());}
function saveIncomingReads(){try{localStorage.setItem('nearmitra_incoming_read_v1',JSON.stringify([...incomingReadIDs].slice(-10000)));}catch(_){} }
function syncIncomingIndicators(establishBaseline=false){
 const items=incomingChatItems().filter(m=>!m.mine && m.id);
 if(!incomingBaselineReady && establishBaseline){
  // Existing history is not a fresh notification; live transfers remain unread.
  const transferring=new Set((appState.transfers || []).filter(t=>t.Active).map(t=>t.ID));
  for(const m of items)if(!m._liveTransfer&&!transferring.has(m.id))incomingReadIDs.add(incomingItemKey(m));
  incomingBaselineReady=true;saveIncomingReads();
 }
 if(visibleChatIsOpen() && appState.activePeer){for(const m of items)if(NearMitraChat.matches(m,appState.activePeer,appState.peers,chatDeviceLinks))incomingReadIDs.add(incomingItemKey(m));saveIncomingReads();}
 const unread=items.filter(m=>!incomingReadIDs.has(incomingItemKey(m)));
 const badge=document.getElementById('badgeChatUnread');if(badge){badge.hidden=!unread.length;badge.innerText=unread.length>99?'99+':String(unread.length);}
 return unread;
}
function incomingDeviceBadge(peer){
 const unread=incomingChatItems().filter(m=>!m.mine&&!incomingReadIDs.has(incomingItemKey(m))&&NearMitraChat.matches(m,peer,appState.peers,chatDeviceLinks));
 return unread.length?'<span class="device-unread-count" aria-label="'+unread.length+' unread items">'+(unread.length>99?'99+':unread.length)+'</span>':'';
}
window.addEventListener('focus',()=>{syncIncomingIndicators();renderMasterList();});
document.addEventListener('visibilitychange',()=>{syncIncomingIndicators();renderMasterList();});

let chatSelection=new Set(), chatSelectionScope='', chatReply=null, chatForwardBusy=false;

function renderChatMessages() {
  syncNearbyAIConversation();
  const container = document.getElementById("chatStream");
  if (!container) return;

  syncIncomingIndicators();
  const followLatest=container.scrollHeight-container.scrollTop-container.clientHeight<120;
  const activePeer = appState.activePeer;
  const activeIP = activePeer ? activePeer.ip : "";
  const activeID = activePeer ? activePeer.id : "";
  const activeName = activePeer ? activePeer.name : "";
  const isWanPeer = activePeer && resolveChatRoute(activePeer).mode === 'wan';

  let html = `
    <div class="chat-drop-overlay" id="chatDropOverlay">
      <div class="drop-overlay-box">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" x2="12" y1="3" y2="15"/></svg>
        <h3>Drop files to send directly</h3>
        <p id="dropTargetLabel">${isWanPeer ? 'WAN Mesh Encrypted Transfer to ' : '50+ MB/s Socket Transfer to '}${activeName || 'Active Peer'}</p>
      </div>
    </div>
    <div class="chat-date-divider"><span>${isWanPeer ? 'WAN Mesh Chat' : 'Today'}</span></div>
  `;

  const route = resolveChatRoute(activePeer);
  if(chatSelectionScope!==route.id) {chatSelection.clear();chatReply=null;chatSelectionScope=route.id;}
  updateChatReplyPreview();
  const targetMessages = (incomingChatItems() || []).filter(m =>
    NearMitraChat.matches(m,activePeer,appState.peers,chatDeviceLinks))
    .sort((a,b) => new Date(a.at)-new Date(b.at));

  if (appState.chatStorageError) {
    const reason = appState.chatHistoryLimitExceeded === true ? chatHistorySizeLimitMessage : "Chat history is unavailable.";
    html += `<div class="chat-date-divider" role="status"><span>${reason} Any retained messages are a last saved copy and may be stale.</span></div>`;
  }
  if (targetMessages.length === 0 && appState.chatStorageError) {
    html += '<div class="chat-date-divider"><span>History unavailable. Saved messages cannot be loaded.</span></div>';
  } else if (targetMessages.length === 0) {
    html += `
      <div style="text-align: center; color: var(--text-muted); font-size: 12px; margin-top: 40px;">
        <p style="margin-bottom: 6px;">No message history with ${escapeHTML(activeName || 'this peer')}.</p>
        <span style="font-size: 11px; opacity: 0.7;">${isWanPeer ? 'End-to-end encrypted WAN Mesh chat' : 'End-to-end encrypted direct socket stream'}</span>
      </div>
    `;
  }

  const validIDs=new Set(targetMessages.filter(chatCanAct).map(m=>m.id));
  for(const id of chatSelection) if(!validIDs.has(id)) chatSelection.delete(id);
  if(chatSelection.size) html+=`<div class="chat-selection-bar"><strong>${chatSelection.size} selected</strong><button onclick="openChatForward()">Forward</button><button onclick="clearChatSelection()">Cancel</button></div>`;
  targetMessages.forEach(m => {
    const timeStr = formatTime(m.at);
    const reactions = NearMitraChat.normalize(m).reactions;
    const reactionKeys = Object.keys(reactions).filter(k => reactions[k] > 0);

    let reactionsHTML = "";
    if (reactionKeys.length > 0) {
      reactionsHTML = `
        <div class="msg-reaction-badges">
          ${reactionKeys.map(k => `
            <span class="reaction-badge-pill">
              ${escapeHTML(k)} <span class="badge-count">${reactions[k]}</span>
            </span>
          `).join("")}
        </div>
      `;
    }

    let attachmentHTML = "";
    if (m.attachment) {
      const isUncertain = m.status === "Delivery uncertain" || m.attachment.status === "Delivery uncertain";
      const isSending = !isUncertain && (m.attachment.status === "Sending" || m.status === "Sending" || (m.attachment.progress !== undefined && m.attachment.progress < 100 && m.attachment.status !== "Sent" && m.attachment.status !== "Delivered"));
      const isDownloading = m.attachment.status === "Downloading" || m.status === "Downloading";
      const isFailed = m.attachment.status === "Failed" || m.status === "Failed";
      const isProgressing = !isUncertain && !isFailed && (isSending || isDownloading);
      const progress = m.attachment.progress !== undefined ? m.attachment.progress : (isProgressing ? 50 : 100);
      const isMine = m.mine;

      attachmentHTML = `
        <div class="msg-attachment-card" id="att_${m.id}" onclick="${m._liveTransfer ? '' : `handleAttachmentClick('${m.id}')`}" title="Click to open or save">
          <div class="attachment-icon">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/></svg>
          </div>
          <div class="attachment-info" style="flex:1; min-width:0;">
            <span class="attachment-name">${escapeHTML(m.attachment.name || 'File')}</span>
            <span class="attachment-meta" id="att_meta_${m.id}">
              ${typeof m.attachment.size==='number'?formatFileSize(m.attachment.size):m.attachment.size || ''} • ${isUncertain ? 'Delivery uncertain' : isProgressing ? `${m.mine ? 'Sending' : 'Receiving'} (${progress}%)` : (isFailed ? 'Failed ✕' : (isMine ? 'Sent ✓' : 'Received ✓'))}
            </span>
            ${m._liveTransfer && typeof NearMitraTransfers!=='undefined' ? '<span class="incoming-transfer-detail">'+escapeHTML(NearMitraTransfers.detail(m.attachment,formatFileSize))+'</span>':''}
            ${isProgressing ? `
              <div class="wan-progress-track" style="margin-top:6px; height:4px; background:rgba(255,255,255,0.2); border-radius:2px; overflow:hidden;">
                <div class="wan-progress-fill" id="att_prog_${m.id}" style="width:${progress}%; height:100%; background:var(--primary-emerald); transition:width 0.2s linear;"></div>
              </div>
            ` : ''}
          </div>
          <button class="attachment-action-btn" title="Open or Save file">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/><polyline points="15 3 21 3 21 9"/><line x1="10" x2="21" y1="14" y2="3"/></svg>
          </button>
        </div>
      `;
    }

    const quote=NearMitraChat.normalize(m);
    const quoteHTML=quote.reply_to_id ? `<button class="msg-quoted-reply" data-quote-id="${escapeHTML(quote.reply_to_id)}" onclick="jumpQuotedMessage(event)"><strong>${escapeHTML(quote.reply_to_sender || 'Message')}</strong><span>${escapeHTML(quote.reply_to_text || 'Attachment')}</span></button>` : '';
    const forwardedHTML=quote.is_forwarded ? '<div class="msg-forwarded-label">↪ Forwarded</div>' : '';
    const actionHTML=chatCanAct(m) ? `<div class="msg-chat-actions" data-chat-id="${escapeHTML(m.id)}"><button onclick="chatMessageAction(event,'reply')" title="Reply to message">↩ Reply</button><button onclick="chatMessageAction(event,'forward')" title="Forward message or file">↪ Forward</button><button onclick="chatMessageAction(event,'select')" aria-pressed="${chatSelection.has(m.id)}">${chatSelection.has(m.id)?'✓ Selected':'Select'}</button><button onclick="chatMessageAction(event,'copy')" title="Copy message text">⧉ Copy</button></div>` : '';
    const hoverReactionsBar = `
      <div class="msg-hover-reactions">
        <span onclick="toggleMessageReaction('${m.id}', '👍')">👍</span>
        <span onclick="toggleMessageReaction('${m.id}', '❤️')">❤️</span>
        <span onclick="toggleMessageReaction('${m.id}', '😂')">😂</span>
        <span onclick="toggleMessageReaction('${m.id}', '😮')">😮</span>
        <span onclick="toggleMessageReaction('${m.id}', '🙏')">🙏</span>
        <span onclick="toggleMessageReaction('${m.id}', '🚀')">🚀</span>
      </div>
    `;

    if (m.mine) {
      html += `
        <div class="msg-row outgoing" id="${m.id}">
          <div class="msg-bubble-wrap">
            ${hoverReactionsBar}
            ${actionHTML}
            <div class="msg-bubble ${chatSelection.has(m.id)?'msg-selected':''}">
              ${forwardedHTML}${quoteHTML}
              ${attachmentHTML}
              ${m.text ? `<div class="msg-text">${escapeHTML(m.text)}</div>` : ''}
              <div class="msg-meta">
                <span class="msg-time">${timeStr}</span>
                <span class="msg-ticks" title="${escapeHTML(m.status || 'Sent')}">${m.status==='Delivery uncertain' ? 'Delivery uncertain' : m.status==='Queued' ? '◷' : m.status==='Sending' ? '…' : m.status==='Failed' ? '!' : '✓✓'}</span>
              </div>
            </div>
            ${reactionsHTML}
          </div>
        </div>
      `;
    } else {
      html += `
        <div class="msg-row incoming" id="${m.id}">
          <div class="msg-bubble-wrap">
            ${hoverReactionsBar}
            ${actionHTML}
            <div class="msg-bubble ${chatSelection.has(m.id)?'msg-selected':''}">
              ${forwardedHTML}
              <div class="msg-sender">${escapeHTML(m.sender || activeName || 'Peer')}</div>
              ${quoteHTML}
              ${attachmentHTML}
              ${m.text ? `<div class="msg-text">${escapeHTML(m.text)}</div>` : ''}
              <div class="msg-meta">
                <span class="msg-time">${timeStr}</span>
              </div>
            </div>
            ${reactionsHTML}
          </div>
        </div>
      `;
    }
  });

  container.innerHTML = html;
  if(followLatest || !Number.isFinite(container.clientHeight))container.scrollTop = container.scrollHeight;
}

const chatHistoryUnavailableMessage = "Saved chat history is unavailable. Existing messages have been kept; restore the history file and restart NearMitra.";
const chatHistorySizeLimitMessage = "Saved chat history exceeds the 32 MiB metadata limit. Existing saved data has been kept; review the history file and restart NearMitra.";
function chatHistoryWarningMessage() {
 return appState.chatHistoryLimitExceeded === true ? chatHistorySizeLimitMessage : chatHistoryUnavailableMessage;
}
function allowChatHistoryAction() {
 if (!appState.chatStorageError) return true;
 showToast(chatHistoryWarningMessage());
 return false;
}

function sendChatMessage() {
 if (!allowChatHistoryAction()) return;
 const input=document.getElementById('chatInput');
 const text=input.value.trim();
 const peer=appState.activePeer;
 if (!text || !peer) return;
 const route=resolveChatRoute(peer);
 appState.messages.push({id:crypto.randomUUID(),peer_id:route.id,peer_ip:route.nearby?.ip || 'wan://'+route.id,
  peer_name:peer.name,sender:'Windows Host',text,mine:true,at:new Date(),status:'Queued',
  ...(chatReply?{reply_to_id:chatReply.id,reply_to_sender:chatReply.sender,reply_to_text:chatReply.text || chatReply.file_name || chatReply.attachment?.name || 'Attachment'}:{})});
 chatReply=null;updateChatReplyPreview();
 savePersistedMessages(); input.value=''; renderChatMessages();
 handleUserTyping(false);
 flushChatOutbox();
}

function sendPresetText(text) {
  document.getElementById("chatInput").value = text;
  sendChatMessage();
}

async function toggleMessageReaction(msgId,emoji) {
 if (!allowChatHistoryAction()) return;
 const msg=NearMitraChat.findUnique(appState.messages,msgId),peer=appState.activePeer;
 if(!msg || !peer || !NearMitraChat.matches(msg,peer,appState.peers,chatDeviceLinks)) return;
 const route=resolveChatRoute(peer), selected=msg.local_reaction===emoji?'':emoji;
 try {
  if(route.mode==='offline') throw new Error('Recipient is offline');
  const response=await fetch('/api/chat/react',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({target_ip:route.nearby?.ip || '',msg_id:msgId,emoji:selected})});
  if(!response.ok) throw new Error('Reaction could not be saved or delivered.');
  msg.local_reaction=selected;savePersistedMessages();renderChatMessages();
  if(route.mode==='wan') {
   try {
    const dc=await ensureWanChannel(route.id,peer.name);
    // Local choice is saved first. This send is not a remote acknowledgement.
    dc.send(JSON.stringify({type:'control',timestamp:Date.now(),payload:{action:'reaction',messageId:msgId,reaction:selected}}));
   } catch (_) {showToast('Reaction saved locally, but delivery could not be confirmed. Check before trying again.');}
  }
 } catch(error) {showToast('Reaction delivery or local saving could not be confirmed. Check before trying again.');}
}

async function clearActivePeerChat() {
  if (!allowChatHistoryAction()) return;
  const targetPeer = appState.activePeer;
  if (!targetPeer) return;

  const activeIP = targetPeer.ip || "";
  const activeID = targetPeer.id || "";
  const activeName = targetPeer.name || "";

  if (!confirm(`Are you sure you want to clean chat history for ${activeName || 'this device'}?`)) {
    return;
  }

  // Keep browser rows until the authoritative saved history confirms success.
  try {
    const response = await fetch("/api/chat/clear", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        peer_id: activeID,
        peer_ip: activeIP,
        sender: activeName
      })
    });
    if (!response.ok) throw new Error('history clear failed');
  } catch (e) {
    showToast("Chat history could not be cleared. Existing messages have been kept.");
    return;
  }

  chatPollGeneration++;
  chatHistoryRevision = "";
  chatHistoryRevisionGeneration = -1;
  appState.messages = (appState.messages || []).filter(m => !NearMitraChat.inStoredConversation(m,activeID,activeIP));
  savePersistedMessages();
  renderChatMessages();
  showToast(`Chat history cleaned for ${activeName || 'device'}`);
}

// -----------------------------------------------------------------------------
// RECENTS & STORAGE (Received Files & Call History)
// -----------------------------------------------------------------------------
function setRecentsView(view) {
  document.getElementById("pillRecentsFiles").classList.toggle("active", view === "files");
  document.getElementById("pillRecentsCalls").classList.toggle("active", view === "calls");

  document.getElementById("recentsFilesView").style.display = view === "files" ? "flex" : "none";
  document.getElementById("recentsCallsView").style.display = view === "calls" ? "flex" : "none";

  if (view === "files") {
    loadRecentFiles();
  } else {
    renderRecentCalls();
  }
}

async function loadRecentFiles() {
  const container = document.getElementById("recentFilesList");
  if (!container) return;

  try {
    const res = await fetch("/api/recents/files");
    if (res.ok) {
      const data = await res.json();
      const files = data.files || [];

      if (files.length === 0) {
        container.innerHTML = `
          <div style="grid-column: 1 / -1; text-align: center; color: var(--text-muted); font-size: 12.5px; padding: 36px 0;">
            <p style="margin-bottom: 8px;">No files received in NearMitra folder yet.</p>
            <button class="btn btn-sm btn-primary" onclick="openSaveDirectory()">Open Received Folder</button>
          </div>
        `;
        return;
      }

      container.innerHTML = files.map(f => {
        let iconClass = "file";
        if ([".pdf"].includes(f.ext)) iconClass = "pdf";
        else if ([".jpg", ".jpeg", ".png", ".webp", ".gif"].includes(f.ext)) iconClass = "img";
        else if ([".mp4", ".mkv", ".mov", ".avi"].includes(f.ext)) iconClass = "vid";
        else if ([".zip", ".rar", ".7z", ".tar"].includes(f.ext)) iconClass = "zip";

        const sizeStr = formatFileSize(f.size);
        const timeStr = new Date(f.mod_time).toLocaleString([], { dateStyle: 'short', timeStyle: 'short' });

        return `
          <div class="recent-file-card">
            <div class="recent-file-top">
              <div class="recent-file-icon ${iconClass}">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/></svg>
              </div>
              <div class="recent-file-details">
                <div class="recent-file-name" title="${escapeHTML(f.name)}">${escapeHTML(f.name)}</div>
                <div class="recent-file-meta">${sizeStr} • ${timeStr}</div>
              </div>
            </div>
            <div class="recent-file-actions">
              <button class="btn btn-sm btn-primary" onclick="openFile('${escapePath(f.path)}')">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="5 3 19 12 5 21 5 3"/></svg>
                <span>Open File</span>
              </button>
              <button class="btn btn-sm btn-secondary" onclick="showInFolder('${escapePath(f.path)}')" title="Show in Windows Explorer">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/></svg>
                <span>Show in Folder</span>
              </button>
            </div>
          </div>
        `;
      }).join("");
    }
  } catch (err) {
    // fallback
  }
}

function openFile(filePath) {
  fetch(`/api/open-file?path=${encodeURIComponent(filePath)}`);
  showToast("Opening file with default system application...");
}

async function showInFolder(filePath) {
 try {
  const response=await fetch('/api/recents/show-in-folder?path='+encodeURIComponent(filePath));
  if(!response.ok)throw new Error(await response.text());
 } catch(error) {showToast('Could not open Explorer: '+error.message);}
}

function renderRecentCalls() {
  const container = document.getElementById("recentCallsList");
  if (!container) return;

  const calls = appState.callHistory || [];
  if (calls.length === 0) {
    container.innerHTML = `
      <div style="grid-column: 1 / -1; text-align: center; color: var(--text-muted); font-size: 12.5px; padding: 36px 0;">
        No recent call sessions recorded.
      </div>
    `;
    return;
  }

  container.innerHTML = calls.map(c => {
    const initials = getInitials(c.peerName);
    const timeStr = new Date(c.at).toLocaleString([], { dateStyle: 'short', timeStyle: 'short' });

    return `
      <div class="recent-call-card">
        <div class="recent-call-left">
          <div class="recent-call-avatar">${initials}</div>
          <div>
            <div class="recent-call-name">${escapeHTML(c.peerName)}</div>
            <div class="recent-call-meta">
              <span>${c.type}</span> •
              <span class="text-emerald">${c.duration}</span> •
              <span>${timeStr}</span>
            </div>
          </div>
        </div>
        <button class="btn btn-sm btn-primary" onclick="startCallWithPeer('${c.peerIP}', '${escapeHTML(c.peerName)}', ${c.type && c.type.includes('Video')})">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z"/></svg>
          <span>Call</span>
        </button>
      </div>
    `;
  }).join("");
}

// -----------------------------------------------------------------------------
// LIVE TYPING INDICATOR (Direct TCP 43889 Wire Status)
// -----------------------------------------------------------------------------
let outgoingTyping = null;
const remoteTypingUntil = new Map();
function sendTypingStatus(target, isTyping) {
  if(target.mode === 'wan') {
    if(wanDataChannel?.readyState === 'open' && wanConnectedPeerId === target.id) {
      try {
        wanDataChannel.send(JSON.stringify({id:'ctrl_'+Date.now(),type:'control',timestamp:Date.now(),
          payload:{action:'typing',isTyping,senderId:appState.wanState?.my_device_id || appState.localNodeID}}));
      } catch (_) {}
    }
  } else if(target.ip) {
    fetch('/api/chat/typing',{method:'POST',headers:{'Content-Type':'application/json'},
      body:JSON.stringify({target_ip:target.ip,peer_id:target.id,is_typing:isTyping})}).catch(()=>{});
  }
}
function handleUserTyping(isTyping = true) {
  if(typingTimeout) clearTimeout(typingTimeout);
  const route=resolveChatRoute(appState.activePeer);
  const target={id:route.id,ip:route.nearby?.ip || '',mode:route.mode};
  const key=target.mode+':'+target.id+':'+target.ip;
  if(outgoingTyping && (!isTyping || outgoingTyping.key !== key || route.mode === 'offline')) {
    sendTypingStatus(outgoingTyping,false);outgoingTyping=null;
  }
  if(!isTyping || route.mode === 'offline') return;
  const now=Date.now();
  if(!outgoingTyping || now-outgoingTyping.sentAt >= 1500) {
    sendTypingStatus(target,true);
    outgoingTyping={...target,key,sentAt:now};
  }
  typingTimeout=setTimeout(()=>{
    if(outgoingTyping)sendTypingStatus(outgoingTyping,false);
    outgoingTyping=null;
  },2800);
}
function isChatPeerTyping(peer) {
  if(!peer)return false;
  NearMitraChat.learn(appState.peers,chatDeviceLinks);
  const matches=id=>NearMitraChat.matches({peer_id:id},peer,appState.peers,chatDeviceLinks);
  return (appState.typingPeers || []).some(matches) ||
    [...remoteTypingUntil].some(([id,until])=>until>Date.now() && matches(id));
}
function renderPeerTyping() {
  const bar=document.getElementById('chatTypingBar'),label=document.getElementById('typingPeerLabel');
  if(!bar || !label)return;
  const typing=isChatPeerTyping(appState.activePeer);
  label.innerText=typing ? `${appState.activePeer.name || 'Peer'} is typing...` : '';
  bar.style.display=typing?'flex':'none';
}
function setRemotePeerTyping(peerId,isTyping,durationMs=3500) {
  if(isTyping)remoteTypingUntil.set(peerId,Date.now()+durationMs);
  else remoteTypingUntil.delete(peerId);
  renderPeerTyping();
  if(isTyping)setTimeout(renderPeerTyping,durationMs);
}
function showPeerTyping(peerName,durationMs=3000) {
  if(appState.activePeer)setRemotePeerTyping(appState.activePeer.id,true,durationMs);
}

function simulatePeerTypingAndReply(peerName, peerIP, peerID) {
  if (!peerName) peerName = "Active Peer";
  showPeerTyping(peerName, 2500);

  setTimeout(() => {
    const replyMsg = {
      id: "msg_" + Date.now(),
      peer_id: peerID,
      peer_ip: peerIP,
      sender: peerName,
      text: "Received with 0% packet loss. Ready for live telemetry and CCTV sync.",
      mine: false,
      at: new Date(),
      status: "Delivered",
      reactions: { "👍": 1 }
    };
    appState.messages.push(replyMsg);
    savePersistedMessages();
    renderChatMessages();
  }, 2600);
}

// -----------------------------------------------------------------------------
// ATTACHMENT MODAL & CATEGORIES
// -----------------------------------------------------------------------------
function openAttachModal() {
  const modal = document.getElementById("attachModal");
  if (!modal) return;
  const targetPeer = appState.activePeer;
  const targetName = targetPeer ? targetPeer.name : "Active Peer";
  const label = document.getElementById("attachTargetPeerLabel");
  if (label) {
    label.innerText = `Select category to send to ${targetName} at 50+ MB/s:`;
  }
  modal.style.display = "flex";
}

function closeAttachModal() {
  const modal = document.getElementById("attachModal");
  if (modal) modal.style.display = "none";
}

function selectAttachCategory(category) {
  closeAttachModal();
  const targetPeer = appState.activePeer;
  if (!targetPeer) {
    showToast("Please select a device first");
    return;
  }

  // If WAN Peer: Use direct HTML file / folder picker to stream file over WebRTC DataChannel
  const fileRoute = resolveChatRoute(targetPeer);
  if (fileRoute.mode === 'wan') {
    if(category==='folder') {triggerSendFolder();return;}
    let fileInput = document.getElementById("wanFileInput");
    if (!fileInput) {
      fileInput = document.createElement("input");
      fileInput.id = "wanFileInput";
      fileInput.style.display = "none";
      document.body.appendChild(fileInput);
    }
    if (category === "folder") {
      fileInput.type = "file";
      fileInput.setAttribute("webkitdirectory", "");
      fileInput.setAttribute("directory", "");
      fileInput.removeAttribute("accept");
    } else {
      fileInput.type = "file";
      fileInput.removeAttribute("webkitdirectory");
      fileInput.removeAttribute("directory");
      if (category === "image") fileInput.accept = "image/*";
      else if (category === "video") fileInput.accept = "video/*";
      else if (category === "audio") fileInput.accept = "audio/*";
      else fileInput.removeAttribute("accept");
    }

    fileInput.onchange = async (e) => {
      if (e.target.files && e.target.files.length > 0) {
        for (let i = 0; i < e.target.files.length; i++) {
          await streamFileOverWan(e.target.files[i], fileRoute.id, targetPeer.name);
        }
        fileInput.value = "";
      }
    };
    fileInput.click();
    return;
  }

  if (category === 'folder') {
    triggerSendFolder();
  } else {
    triggerSendFile(category);
  }
}

// -----------------------------------------------------------------------------
// FILE & FOLDER TRANSFERS (Targeted to Selected Peer)
// -----------------------------------------------------------------------------
async function triggerSendFile(category) {
 if (!allowChatHistoryAction()) return;
 const peer=appState.activePeer;if(!peer) {showToast('Select a device first');return}
 const route=resolveChatRoute(peer);
 if(!route.nearby) {showToast('Select an available Nearby device');return}
 try {
  const response=await fetch('/api/send-file?ip='+encodeURIComponent(route.nearby.ip)+'&peer_id='+encodeURIComponent(route.nearby.id)+'&type='+encodeURIComponent(category || 'file'));
  const text=await response.text();if(!response.ok) throw new Error(text);
  if(!text) return;
  const data=JSON.parse(text);if(data.error) throw new Error(data.error);
  acceptSentAttachment(data);
 } catch(error) {showToast('File could not be sent: '+error.message);}
}
function acceptSentAttachment(data) {
 if(!data?.message) return;
 const stored=NearMitraChat.normalize(data.message);
 appState.messages=NearMitraChat.merge(appState.messages,[stored]);
 savePersistedMessages();renderChatMessages();showToast('Sent '+stored.file_name);
}

async function triggerSendFolder() {
  if (!allowChatHistoryAction()) return;
  const selected=appState.activePeer;
  if(!selected) return;
  const route=resolveChatRoute(selected);
  if(route.mode==='wan') {
    try {
      const response=await fetch('/api/chat/folder-archive');
      if(response.status===204) return;
      if(!response.ok) throw new Error(await response.text());
      const name=response.headers.get('X-Folder-Name') || 'Folder.zip';
      await streamFileOverWan(new File([await response.blob()],name),route.id,selected.name,true);
    } catch(error) {showToast(error.message);}
    return;
  }
  const targetPeer = appState.activePeer;
  const targetIP = targetPeer ? (resolveChatRoute(targetPeer).nearby?.ip || "") : "";
  try {
    const response=await fetch('/api/send-folder?ip='+encodeURIComponent(targetIP)+'&peer_id='+encodeURIComponent(resolveChatRoute(targetPeer).nearby.id));
    const text=await response.text();if(!response.ok) throw new Error(text);
    if(!text) return;
    const data=JSON.parse(text);if(data.error) throw new Error(data.error);
    acceptSentAttachment(data);
  } catch(error) {showToast('Folder could not be sent: '+error.message);}

}

function handleDropFile(e) {
  e.preventDefault();
  e.stopPropagation();
  // Delegate to chat drop handler which properly sends files to active peer
  return handleChatDrop(e);
}

async function openSaveDirectory() {
 try {
  const response=await fetch('/api/open-save-dir');
  if(!response.ok)throw new Error(await response.text());
 } catch(error) {showToast('Could not open folder: '+error.message);}
}

// -----------------------------------------------------------------------------
// CCTV & VISION AI
// -----------------------------------------------------------------------------
// -----------------------------------------------------------------------------
// REAL-TIME OPENCV COMPUTER VISION & CONDITION-BASED DETECTION ENGINE
// -----------------------------------------------------------------------------
let activeCvFilter = 'Normal Feed';
let cvAnimationFrameHandle = null;
let cvPrevFrameData = null;
let cvFrameCounter = 0;
let cvFpsTimer = performance.now();
let cvCurrentFps = 30;
let cvWalkInStats = { total: 18, inbound: 12, outbound: 6, lastCrossingTime: 0 };
let cvLastJsonEmissionTime = 0;
let cvTheftAlertTriggered = false;
let cvTheftBuzzerCooldown = 0;
let cvThermalLut = null;
let cvAudioCtx = null;

if (!appState.cctvVisionJsonLog) {
  appState.cctvVisionJsonLog = [];
}

// Simulated dynamic person tracking coordinates with motion
let cvTrackedPersons = [
  { id: 104, gender: "Male", conf: 0.968, x: 0.28, y: 0.24, w: 0.22, h: 0.58, vx: 0.0015, vy: 0.0006, dir: "East (+1.2 m/s)", pose: "Standing" },
  { id: 105, gender: "Female", conf: 0.942, x: 0.62, y: 0.30, w: 0.20, h: 0.52, vx: -0.0012, vy: 0.0008, dir: "Northwest (-0.9 m/s)", pose: "Walking" }
];

function initIronbowLUT() {
  if (cvThermalLut) return;
  cvThermalLut = new Uint8Array(256 * 3);
  for (let i = 0; i < 256; i++) {
    let t = i / 255;
    let r, g, b;
    if (t < 0.2) {
      r = 0; g = 0; b = Math.floor((t / 0.2) * 180);
    } else if (t < 0.4) {
      r = Math.floor(((t - 0.2) / 0.2) * 120); g = 0; b = 180 + Math.floor(((t - 0.2) / 0.2) * 75);
    } else if (t < 0.6) {
      r = 120 + Math.floor(((t - 0.4) / 0.2) * 135); g = Math.floor(((t - 0.4) / 0.2) * 80); b = Math.floor(255 * (1 - (t - 0.4) / 0.2));
    } else if (t < 0.8) {
      r = 255; g = 80 + Math.floor(((t - 0.6) / 0.2) * 140); b = 0;
    } else {
      r = 255; g = 220 + Math.floor(((t - 0.8) / 0.2) * 35); b = Math.floor(((t - 0.8) / 0.2) * 240);
    }
    cvThermalLut[i * 3] = r;
    cvThermalLut[i * 3 + 1] = g;
    cvThermalLut[i * 3 + 2] = b;
  }
}

function playTheftAlertBuzzer() {
  const now = Date.now();
  if (now - cvTheftBuzzerCooldown < 2500) return;
  cvTheftBuzzerCooldown = now;
  try {
    if (!cvAudioCtx) {
      cvAudioCtx = new (window.AudioContext || window.webkitAudioContext)();
    }
    if (cvAudioCtx.state === 'suspended') {
      cvAudioCtx.resume();
    }
    const osc = cvAudioCtx.createOscillator();
    const gain = cvAudioCtx.createGain();
    osc.type = 'sawtooth';
    osc.frequency.setValueAtTime(880, cvAudioCtx.currentTime);
    osc.frequency.exponentialRampToValueAtTime(440, cvAudioCtx.currentTime + 0.25);
    gain.gain.setValueAtTime(0.18, cvAudioCtx.currentTime);
    gain.gain.exponentialRampToValueAtTime(0.01, cvAudioCtx.currentTime + 0.35);
    osc.connect(gain);
    gain.connect(cvAudioCtx.destination);
    osc.start();
    osc.stop(cvAudioCtx.currentTime + 0.35);
  } catch (e) { }
}

function initCCTVFilters() {
  document.querySelectorAll("#cvFiltersBar .filter-pill").forEach(pill => {
    pill.addEventListener("click", () => {
      document.querySelectorAll("#cvFiltersBar .filter-pill").forEach(p => p.classList.remove("active"));
      pill.classList.add("active");
      const filter = pill.getAttribute("data-filter");
      activeCvFilter = filter;
      const hudLabel = document.getElementById("hudPipelineLabel");
      if (hudLabel) hudLabel.innerText = `Pipeline: ${filter}`;

      const statsText = document.getElementById("cctvVisionStatsText");
      if (statsText) {
        statsText.innerText = `SIMULATED demo annotations (not measurements) • Filter: [${filter}] • Render loop: ~${cvCurrentFps} FPS`;
      }

      fetch("/api/cctv/filter", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ filter })
      }).catch(() => { });

      showToast(`[Vision Engine] Switched to: ${filter}`);
      emitVisionJsonTelemetry(true);
    });
  });
}

function startCctvVisionPipeline() {
  initIronbowLUT();
  const canvas = document.getElementById("cctvProcessedCanvas");
  if (canvas) {
    canvas.style.display = "block";
  }
  if (!cvAnimationFrameHandle) {
    cvFpsTimer = performance.now();
    cvAnimationFrameHandle = requestAnimationFrame(renderCctvVisionLoop);
    console.log("✅ [OpenCV Vision Engine] Pipeline loop started.");
  }
}

function stopCctvVisionPipeline() {
  if (cvAnimationFrameHandle) {
    cancelAnimationFrame(cvAnimationFrameHandle);
    cvAnimationFrameHandle = null;
  }
  const canvas = document.getElementById("cctvProcessedCanvas");
  if (canvas) {
    const ctx = canvas.getContext("2d");
    if (ctx) ctx.clearRect(0, 0, canvas.width, canvas.height);
    canvas.style.display = "none";
  }
  cvPrevFrameData = null;
}

function getActiveCctvVideoElement() {
  const localVid = document.getElementById("localCctvVideo");
  const remoteVid = document.getElementById("remoteCctvVideo");
  if (cctvStreamRole === 'remote' && remoteVid && remoteVid.srcObject && !remoteVid.paused) {
    return remoteVid;
  }
  if (localVid && localVid.srcObject && !localVid.paused) {
    return localVid;
  }
  return null;
}

function renderCctvVisionLoop(now) {
  cvAnimationFrameHandle = requestAnimationFrame(renderCctvVisionLoop);
  if (typeof boxPilot !== 'undefined') boxPilot.observe(document.getElementById('remoteCctvVideo'), now);
  cvFrameCounter++;

  if (now - cvFpsTimer >= 1000) {
    cvCurrentFps = Math.round((cvFrameCounter * 1000) / (now - cvFpsTimer));
    cvFrameCounter = 0;
    cvFpsTimer = now;
    const statsText = document.getElementById("cctvVisionStatsText");
    if (statsText) {
      statsText.innerText = `SIMULATED demo annotations (not measurements) • Filter: [${activeCvFilter}] • Render loop: ~${cvCurrentFps} FPS`;
    }
  }

  const canvas = document.getElementById("cctvProcessedCanvas");
  if (!canvas) return;

  const video = getActiveCctvVideoElement();
  const hasLiveVideo = (video && video.readyState >= 2 && video.videoWidth > 0);

  const width = hasLiveVideo ? video.videoWidth : 1280;
  const height = hasLiveVideo ? video.videoHeight : 720;

  if (canvas.width !== width || canvas.height !== height) {
    canvas.width = width;
    canvas.height = height;
  }
  canvas.style.display = "block";

  const placeholder = document.getElementById("cctvPlaceholder");
  if (placeholder) {
    placeholder.style.display = "none";
  }

  const ctx = canvas.getContext("2d");
  if (!ctx) return;

  // Animate dynamic tracking bounding boxes smoothly
  cvTrackedPersons.forEach(p => {
    p.x += p.vx;
    p.y += p.vy;
    if (p.x < 0.12 || p.x > 0.68) p.vx = -p.vx;
    if (p.y < 0.15 || p.y > 0.45) p.vy = -p.vy;
  });

  const filter = activeCvFilter || 'Normal Feed';

  if (hasLiveVideo) {
    // 1. Draw raw video frame onto canvas
    ctx.drawImage(video, 0, 0, width, height);

    // 2. Extract ImageData for pixel-level computer vision processing
    let imgData = null;
    try {
      imgData = ctx.getImageData(0, 0, width, height);
    } catch (e) { }

    const pixels = imgData ? imgData.data : null;

    if (pixels) {
      if (filter === 'Night Vision IR Boost') {
        for (let i = 0; i < pixels.length; i += 4) {
          let r = pixels[i];
          let g = pixels[i + 1];
          let b = pixels[i + 2];
          let lum = (0.2126 * r + 0.7152 * g + 0.0722 * b);
          let boosted = Math.min(255, Math.pow(lum / 255, 0.55) * 270);
          pixels[i] = boosted * 0.15;
          pixels[i + 1] = boosted;
          pixels[i + 2] = boosted * 0.22;
        }
        ctx.putImageData(imgData, 0, 0);
      }
      else if (filter === 'Thermal False-Color HUD') {
        initIronbowLUT();
        for (let i = 0; i < pixels.length; i += 4) {
          let lum = Math.floor(0.299 * pixels[i] + 0.587 * pixels[i + 1] + 0.114 * pixels[i + 2]);
          let lutIdx = lum * 3;
          pixels[i] = cvThermalLut[lutIdx];
          pixels[i + 1] = cvThermalLut[lutIdx + 1];
          pixels[i + 2] = cvThermalLut[lutIdx + 2];
        }
        ctx.putImageData(imgData, 0, 0);
      }
      else if (filter === 'AI Crop Disease / Leaf Scan') {
        for (let i = 0; i < pixels.length; i += 4) {
          let r = pixels[i];
          let g = pixels[i + 1];
          let b = pixels[i + 2];
          let ndvi = (g - r) / (g + r + 1.0);
          if (ndvi > 0.12) {
            pixels[i] = Math.max(0, r - 50);
            pixels[i + 1] = Math.min(255, g + 80);
            pixels[i + 2] = Math.min(255, b + 60);
          } else if (ndvi < -0.05) {
            pixels[i] = Math.min(255, r + 70);
            pixels[i + 1] = Math.max(0, g - 20);
            pixels[i + 2] = Math.max(0, b - 50);
          }
        }
        ctx.putImageData(imgData, 0, 0);
      }
      else if (filter === 'Edge Contour Analysis') {
        const gray = new Uint8ClampedArray(width * height);
        for (let i = 0, j = 0; i < pixels.length; i += 4, j++) {
          gray[j] = 0.299 * pixels[i] + 0.587 * pixels[i + 1] + 0.114 * pixels[i + 2];
        }
        for (let y = 1; y < height - 1; y++) {
          for (let x = 1; x < width - 1; x++) {
            let idx = y * width + x;
            let gx = (-gray[idx - width - 1] + gray[idx - width + 1]
              - 2 * gray[idx - 1] + 2 * gray[idx + 1]
              - gray[idx + width - 1] + gray[idx + width + 1]);
            let gy = (gray[idx - width - 1] + 2 * gray[idx - width] + gray[idx - width + 1]
              - gray[idx + width - 1] - 2 * gray[idx + width] - gray[idx + width + 1]);
            let mag = Math.min(255, Math.sqrt(gx * gx + gy * gy) * 1.5);
            let pIdx = (idx) * 4;
            pixels[pIdx] = mag > 45 ? 56 : 10;
            pixels[pIdx + 1] = mag > 45 ? 189 : 14;
            pixels[pIdx + 2] = mag > 45 ? 248 : 22;
          }
        }
        ctx.putImageData(imgData, 0, 0);
      }
      else if (filter === 'Motion & Intruder Alert' || filter === 'Theft Detection Zone') {
        if (cvPrevFrameData && cvPrevFrameData.length === pixels.length) {
          let zoneMotionEnergy = 0;
          const zoneX1 = Math.floor(width * 0.22);
          const zoneY1 = Math.floor(height * 0.20);
          const zoneX2 = Math.floor(width * 0.78);
          const zoneY2 = Math.floor(height * 0.80);

          for (let y = 0; y < height; y += 2) {
            for (let x = 0; x < width; x += 2) {
              let i = (y * width + x) * 4;
              let diff = Math.abs(pixels[i] - cvPrevFrameData[i]) +
                Math.abs(pixels[i + 1] - cvPrevFrameData[i + 1]) +
                Math.abs(pixels[i + 2] - cvPrevFrameData[i + 2]);
              if (diff > 55) {
                if (x >= zoneX1 && x <= zoneX2 && y >= zoneY1 && y <= zoneY2) {
                  zoneMotionEnergy++;
                }
                if (filter === 'Motion & Intruder Alert') {
                  pixels[i] = 239;
                  pixels[i + 1] = 68;
                  pixels[i + 2] = 68;
                }
              }
            }
          }

          if (filter === 'Motion & Intruder Alert') {
            ctx.putImageData(imgData, 0, 0);
          }

          if (filter === 'Multi-Class Object Detection') {
            // Multi-Class Object Detection (Persons, Animals, Vehicles, Machinery)
            cvMultiClassObjects.forEach(obj => {
              obj.x += obj.vx;
              obj.y += obj.vy;
              if (obj.x < 0.10 || obj.x > 0.72) obj.vx = -obj.vx;
              if (obj.y < 0.15 || obj.y > 0.48) obj.vy = -obj.vy;

              const px = obj.x * width;
              const py = obj.y * height;
              const pw = obj.w * width;
              const ph = obj.h * height;

              ctx.save();
              drawCornerBracketBox(ctx, px, py, pw, ph, obj.color);

              // Label Header Ribbon
              ctx.fillStyle = obj.color;
              ctx.fillRect(px, py - 26, pw, 26);
              ctx.fillStyle = "#FFFFFF";
              ctx.font = "bold 11.5px 'Consolas', monospace";
              ctx.fillText(`[ ${obj.type} • ${(obj.conf * 100).toFixed(1)}% ]`, px + 6, py - 8);

              // Measurement Badge at bottom of BBox
              ctx.fillStyle = "rgba(15, 23, 42, 0.85)";
              ctx.fillRect(px, py + ph, pw, 20);
              ctx.strokeStyle = obj.color;
              ctx.lineWidth = 1;
              ctx.strokeRect(px, py + ph, pw, 20);
              ctx.fillStyle = "#E2E8F0";
              ctx.font = "600 10.5px monospace";
              ctx.fillText(`DIM: ${Math.round(pw)}x${Math.round(ph)}px | DIST: ${obj.dist}`, px + 6, py + ph + 14);

              // Centroid Crosshair
              const cx = px + pw / 2;
              const cy = py + ph / 2;
              ctx.strokeStyle = obj.color;
              ctx.beginPath();
              ctx.arc(cx, cy, 4, 0, Math.PI * 2);
              ctx.moveTo(cx - 8, cy); ctx.lineTo(cx + 8, cy);
              ctx.moveTo(cx, cy - 8); ctx.lineTo(cx, cy + 8);
              ctx.stroke();

              ctx.restore();
            });
          }
          else if (filter === 'Theft Detection Zone') {
            cvTheftAlertTriggered = (zoneMotionEnergy > 80);
            if (cvTheftAlertTriggered) {
              playTheftAlertBuzzer();
            }
          }
        }
        cvPrevFrameData = new Uint8ClampedArray(pixels);
      }
    }
  } else {
    // -----------------------------------------------------------------------
    // SIMULATED LIVE OPENCV SURVEILLANCE FEED (When camera is on standby)
    // -----------------------------------------------------------------------
    renderSimulatedCctvScene(ctx, width, height, filter, now);
  }

  // 3. Draw Cyber HUD & Detection Annotations
  drawCyberHud(ctx, width, height, filter, hasLiveVideo);
  updateCctvDomStats();

  // Periodic JSON Telemetry emission
  if (now - cvLastJsonEmissionTime > 1000) {
    cvLastJsonEmissionTime = now;
    emitVisionJsonTelemetry(false);
  }
  renderCctvLiveGraph(now);
}

function renderSimulatedCctvScene(ctx, width, height, filter, now) {
  // Background Room / Security Field
  const grad = ctx.createLinearGradient(0, 0, 0, height);
  if (filter === 'Night Vision IR Boost') {
    grad.addColorStop(0, '#042f1a');
    grad.addColorStop(1, '#021c10');
  } else if (filter === 'Thermal False-Color HUD') {
    grad.addColorStop(0, '#1e0845');
    grad.addColorStop(0.5, '#4a0869');
    grad.addColorStop(1, '#0b021a');
  } else if (filter === 'AI Crop Disease / Leaf Scan') {
    grad.addColorStop(0, '#064e3b');
    grad.addColorStop(0.6, '#047857');
    grad.addColorStop(1, '#022c22');
  } else {
    grad.addColorStop(0, '#0f172a');
    grad.addColorStop(1, '#020617');
  }
  ctx.fillStyle = grad;
  ctx.fillRect(0, 0, width, height);

  // Perspective Security Floor Grid
  ctx.strokeStyle = filter === 'Night Vision IR Boost' ? 'rgba(34, 197, 94, 0.2)' : 'rgba(56, 189, 248, 0.15)';
  ctx.lineWidth = 1;
  const horizon = height * 0.45;
  for (let x = 0; x <= width; x += width / 12) {
    ctx.beginPath();
    ctx.moveTo(x, horizon);
    ctx.lineTo(width / 2 + (x - width / 2) * 2.2, height);
    ctx.stroke();
  }
  for (let y = horizon; y <= height; y += (height - horizon) / 8) {
    ctx.beginPath();
    ctx.moveTo(0, y);
    ctx.lineTo(width, y);
    ctx.stroke();
  }

  // Draw Human Silhouette Figures
  cvTrackedPersons.forEach(p => {
    const px = p.x * width;
    const py = p.y * height;
    const pw = p.w * width;
    const ph = p.h * height;

    // Body shadow
    ctx.fillStyle = 'rgba(0, 0, 0, 0.4)';
    ctx.beginPath();
    ctx.ellipse(px + pw / 2, py + ph - 8, pw * 0.4, 12, 0, 0, Math.PI * 2);
    ctx.fill();

    // Human Silhouette Body
    ctx.fillStyle = (filter === 'Thermal False-Color HUD') ? '#F59E0B' :
      (filter === 'Night Vision IR Boost') ? '#86EFAC' :
        (p.gender === 'Male' ? 'rgba(6, 182, 212, 0.7)' : 'rgba(236, 72, 153, 0.7)');

    // Head
    const headRadius = pw * 0.2;
    ctx.beginPath();
    ctx.arc(px + pw / 2, py + ph * 0.18, headRadius, 0, Math.PI * 2);
    ctx.fill();

    // Torso & Limbs
    ctx.beginPath();
    ctx.roundRect(px + pw * 0.25, py + ph * 0.35, pw * 0.5, ph * 0.45, 12);
    ctx.fill();
    // Legs
    ctx.fillRect(px + pw * 0.28, py + ph * 0.8, pw * 0.18, ph * 0.2);
    ctx.fillRect(px + pw * 0.54, py + ph * 0.8, pw * 0.18, ph * 0.2);
  });

  if (filter === 'Theft Detection Zone') {
    // Simulate theft zone breach every few seconds
    const sec = Math.floor(now / 2000) % 2;
    cvTheftAlertTriggered = (sec === 1);
    if (cvTheftAlertTriggered) {
      playTheftAlertBuzzer();
    }
  }

  // Scanline overlay
  ctx.fillStyle = 'rgba(255, 255, 255, 0.02)';
  for (let y = 0; y < height; y += 4) {
    ctx.fillRect(0, y, width, 1.5);
  }
}

function drawCyberHud(ctx, width, height, filter, hasLiveVideo = false) {
  // 1. Top Cyber Crosshair & Metadata
  ctx.save();
  ctx.font = "600 13px 'Consolas', 'Fira Code', monospace";
  ctx.fillStyle = "#10B981";
  ctx.fillText(`${hasLiveVideo ? 'Live video preview' : 'SIMULATED standby — no live video'} • SIMULATED demo annotations (not measurements)`, 20, 30);

  // Grid Corner Brackets
  ctx.strokeStyle = "rgba(16, 185, 129, 0.4)";
  ctx.lineWidth = 2;
  const m = 18;
  const cl = 24;
  // Top-Left
  ctx.beginPath(); ctx.moveTo(m, m + cl); ctx.lineTo(m, m); ctx.lineTo(m + cl, m); ctx.stroke();
  // Top-Right
  ctx.beginPath(); ctx.moveTo(width - m - cl, m); ctx.lineTo(width - m, m); ctx.lineTo(width - m, m + cl); ctx.stroke();
  // Bottom-Left
  ctx.beginPath(); ctx.moveTo(m, height - m - cl); ctx.lineTo(m, height - m); ctx.lineTo(m + cl, height - m); ctx.stroke();
  // Bottom-Right
  ctx.beginPath(); ctx.moveTo(width - m - cl, height - m); ctx.lineTo(width - m, height - m); ctx.lineTo(width - m, height - m - cl); ctx.stroke();
  ctx.restore();

  // 2. Filter-Specific Visual Annotations
  if (filter === 'Theft Detection Zone') {
    // Restricted Perimeter Tripwire
    const zx = width * 0.22;
    const zy = height * 0.20;
    const zw = width * 0.56;
    const zh = height * 0.60;

    ctx.save();
    if (cvTheftAlertTriggered) {
      // Pulsing Flashing Red Hazard Perimeter
      ctx.strokeStyle = "rgba(239, 68, 68, 0.9)";
      ctx.lineWidth = 3;
      ctx.setLineDash([12, 8]);
      ctx.strokeRect(zx, zy, zw, zh);

      // Flashing alert banner
      ctx.fillStyle = "rgba(239, 68, 68, 0.85)";
      ctx.fillRect(zx, zy - 32, zw, 32);
      ctx.fillStyle = "#FFFFFF";
      ctx.font = "bold 13px 'Inter', sans-serif";
      ctx.fillText("[!] THEFT ALERT: RESTRICTED ZONE INTRUSION DETECTED (RISK: 98.4%)", zx + 12, zy - 11);

      // Target Intruder Bounding Box
      const p = cvTrackedPersons[0];
      const px = p.x * width;
      const py = p.y * height;
      const pw = p.w * width;
      const ph = p.h * height;

      drawCornerBracketBox(ctx, px, py, pw, ph, "#EF4444");
      ctx.fillStyle = "#EF4444";
      ctx.fillRect(px, py - 24, pw, 24);
      ctx.fillStyle = "#FFFFFF";
      ctx.font = "bold 11px monospace";
      ctx.fillText(`[ INTRUDER #104: THEFT RISK HIGH ]`, px + 6, py - 7);
    } else {
      // Normal Secured Perimeter
      ctx.strokeStyle = "rgba(245, 158, 11, 0.75)";
      ctx.lineWidth = 2;
      ctx.setLineDash([8, 6]);
      ctx.strokeRect(zx, zy, zw, zh);

      ctx.fillStyle = "rgba(15, 23, 42, 0.75)";
      ctx.fillRect(zx, zy - 26, 260, 26);
      ctx.fillStyle = "#F59E0B";
      ctx.font = "600 11.5px monospace";
      ctx.fillText(`[ RESTRICTED ZONE SECURED ]`, zx + 10, zy - 8);
    }
    ctx.restore();
  }
  else if (filter === 'Person ID & Gender') {
    // Person Detection with Gender Classification & Centroids
    cvTrackedPersons.forEach((p, idx) => {
      const px = p.x * width;
      const py = p.y * height;
      const pw = p.w * width;
      const ph = p.h * height;
      const isMale = p.gender === "Male";
      const color = isMale ? "#06B6D4" : "#EC4899"; // Cyan for Male, Pink for Female

      ctx.save();
      drawCornerBracketBox(ctx, px, py, pw, ph, color);

      // Label Ribbon
      ctx.fillStyle = color;
      ctx.fillRect(px, py - 24, pw, 24);
      ctx.fillStyle = "#FFFFFF";
      ctx.font = "bold 11px monospace";
      ctx.fillText(`[ #${p.id} ${p.gender.toUpperCase()} • ${(p.conf * 100).toFixed(1)}% • ${p.pose} ]`, px + 6, py - 7);

      // Facial Landmark Cross & Centroid
      const cx = px + pw / 2;
      const cy = py + ph * 0.22;
      ctx.strokeStyle = color;
      ctx.beginPath();
      ctx.arc(cx, cy, 5, 0, Math.PI * 2);
      ctx.moveTo(cx - 10, cy); ctx.lineTo(cx + 10, cy);
      ctx.moveTo(cx, cy - 10); ctx.lineTo(cx, cy + 10);
      ctx.stroke();

      ctx.restore();
    });
  }
  else if (filter === 'Walk-in Trajectory') {
    // Walk-in Identification with Motion Vectors & Trajectory
    ctx.save();
    // Top Walk-in Counter HUD
    ctx.fillStyle = "rgba(15, 23, 42, 0.85)";
    ctx.fillRect(20, height - 70, 420, 50);
    ctx.strokeStyle = "#10B981";
    ctx.lineWidth = 1.5;
    ctx.strokeRect(20, height - 70, 420, 50);

    ctx.fillStyle = "#10B981";
    ctx.font = "bold 12px monospace";
    ctx.fillText(`WALK-IN IDENTIFIER: INBOUND TRAJECTORY ACTIVE`, 32, height - 48);
    ctx.fillStyle = "#F8FAFC";
    ctx.font = "600 11.5px monospace";
    ctx.fillText(`Total Count: ${cvWalkInStats.total}  |  Inbound: ${cvWalkInStats.inbound}  |  Outbound: ${cvWalkInStats.outbound}`, 32, height - 28);

    // Directional Motion Vectors on tracked persons
    cvTrackedPersons.forEach(p => {
      const px = p.x * width + (p.w * width) / 2;
      const py = p.y * height + (p.h * height) / 2;
      const arrowLen = 60;
      const dirX = p.vx > 0 ? 1 : -1;

      ctx.strokeStyle = "#38BDF8";
      ctx.lineWidth = 3;
      ctx.beginPath();
      ctx.moveTo(px, py);
      ctx.lineTo(px + dirX * arrowLen, py);
      ctx.lineTo(px + dirX * (arrowLen - 12), py - 8);
      ctx.moveTo(px + dirX * arrowLen, py);
      ctx.lineTo(px + dirX * (arrowLen - 12), py + 8);
      ctx.stroke();

      ctx.fillStyle = "#38BDF8";
      ctx.font = "bold 11px monospace";
      ctx.fillText(`Walk-in: ${p.dir}`, px - 20, py - 18);
    });
    ctx.restore();
  }
  else if (filter === 'AI Crop Disease / Leaf Scan') {
    // NDVI Vegetation Index Readout
    ctx.save();
    ctx.fillStyle = "rgba(15, 23, 42, 0.85)";
    ctx.fillRect(20, height - 60, 450, 42);
    ctx.strokeStyle = "#10B981";
    ctx.strokeRect(20, height - 60, 450, 42);
    ctx.fillStyle = "#10B981";
    ctx.font = "bold 12px monospace";
    ctx.fillText(`NDVI SPECTRAL SCAN • VIGOR: 0.84 (OPTIMAL) • CHLOROPHYLL: 44.2 SPAD`, 32, height - 34);
    ctx.restore();
  }
  else if (filter === 'Thermal False-Color HUD') {
    // Center Temperature Spot & Scale
    ctx.save();
    const cx = width / 2;
    const cy = height / 2;
    ctx.strokeStyle = "#FFFFFF";
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.arc(cx, cy, 14, 0, Math.PI * 2);
    ctx.moveTo(cx - 22, cy); ctx.lineTo(cx + 22, cy);
    ctx.moveTo(cx, cy - 22); ctx.lineTo(cx, cy + 22);
    ctx.stroke();

    ctx.fillStyle = "#FFFFFF";
    ctx.font = "bold 12px monospace";
    ctx.fillText(`CENTER SPOT: 36.8°C (MAX: 38.4°C / MIN: 24.1°C)`, cx + 28, cy + 5);
    ctx.restore();
  }
}

function drawCornerBracketBox(ctx, x, y, w, h, color) {
  const len = Math.min(20, w * 0.25);
  ctx.strokeStyle = color;
  ctx.lineWidth = 2.5;

  // Top-left
  ctx.beginPath(); ctx.moveTo(x, y + len); ctx.lineTo(x, y); ctx.lineTo(x + len, y); ctx.stroke();
  // Top-right
  ctx.beginPath(); ctx.moveTo(x + w - len, y); ctx.lineTo(x + w, y); ctx.lineTo(x + w, y + len); ctx.stroke();
  // Bottom-left
  ctx.beginPath(); ctx.moveTo(x, y + h - len); ctx.lineTo(x, y + h); ctx.lineTo(x + len, y + h); ctx.stroke();
  // Bottom-right
  ctx.beginPath(); ctx.moveTo(x + w - len, y + h); ctx.lineTo(x + w, y + h); ctx.lineTo(x + w, y + h - len); ctx.stroke();
}

// -----------------------------------------------------------------------------
// STRUCTURED JSON TELEMETRY STREAM & VECTOR DB READY EXPORT
// -----------------------------------------------------------------------------
function emitVisionJsonTelemetry(forceImmediate = false) {
  const now = new Date();
  const filter = activeCvFilter || 'Normal Feed';
  const peerName = appState.activePeer ? appState.activePeer.name : (cctvStreamRole === 'host' ? 'Host PC Webcam' : 'Peer Device');
  const targetIp = appState.activePeer ? appState.activePeer.ip : '127.0.0.1';

  let detections = [];
  if (filter === 'Theft Detection Zone') {
    detections.push({
      id: "trk_104",
      class: "person",
      theft_risk: cvTheftAlertTriggered ? "HIGH_ALERT" : "SECURE",
      confidence: 0.968,
      bbox: { x: 310, y: 145, w: 220, h: 360 },
      zone: "restricted_perimeter_1"
    });
  } else if (filter === 'Person ID & Gender') {
    cvTrackedPersons.forEach(p => {
      detections.push({
        id: `trk_${p.id}`,
        class: "person",
        gender: p.gender.toLowerCase(),
        confidence: p.conf,
        pose: p.pose.toLowerCase(),
        bbox: { x: Math.round(p.x * 1280), y: Math.round(p.y * 720), w: Math.round(p.w * 1280), h: Math.round(p.h * 720) }
      });
    });
  } else if (filter === 'Walk-in Trajectory') {
    detections.push({
      id: "trk_104",
      class: "walk_in_visitor",
      direction: "inbound_east",
      speed_mps: 1.2,
      heading_degrees: 85,
      cumulative_visitors: cvWalkInStats.total
    });
  } else if (filter === 'AI Crop Disease / Leaf Scan') {
    detections.push({
      id: "leaf_cluster_01",
      class: "crop_canopy",
      ndvi_vigor_index: 0.84,
      health_status: "optimal",
      chlorophyll_spad: 44.2
    });
  } else if (filter === 'Thermal False-Color HUD') {
    detections.push({
      id: "thermal_spot_0",
      class: "temperature_sensor",
      spot_temp_celsius: 36.8,
      max_celsius: 38.4,
      min_celsius: 24.1
    });
  } else {
    detections.push({
      id: "stream_01",
      class: "raw_1080p_stream",
      status: "nominal",
      fps: cvCurrentFps
    });
  }

  const payload = {
    simulated: true,
    provenance: "SIMULATED demo annotations, not measurements or verified detections. Values are generated examples; FPS describes the render loop.",
    timestamp: now.toISOString(),
    filter_mode: filter,
    source_device: `SIMULATED demo annotations over preview: ${peerName} (${targetIp})`,
    resolution: "1920x1080",
    fps: cvCurrentFps,
    theft_risk: cvTheftAlertTriggered ? "HIGH_ALERT" : "NORMAL",
    walk_in_stats: cvWalkInStats,
    detections: detections,
    vector_db_ready: false
  };

  if (!appState.cctvVisionJsonLog) appState.cctvVisionJsonLog = [];
  appState.cctvVisionJsonLog.unshift(payload);
  if (appState.cctvVisionJsonLog.length > 100) {
    appState.cctvVisionJsonLog.pop();
  }

  renderVisionJsonConsole(payload);
}

function renderVisionJsonConsole(latestPayload) {
  const container = document.getElementById("cctvJsonEventLog");
  if (!container) return;

  // Escape every payload value BEFORE adding fixed syntax-highlighting markup.
  // Peer display names are unverified input and must remain text in the console.
  const jsonString = escapeHTML(JSON.stringify(latestPayload, null, 2));
  const colorized = jsonString
    .replace(/&quot;(simulated|provenance|timestamp|filter_mode|source_device|theft_risk|vector_db_ready)&quot;/g, '<span style="color:#A78BFA;">&quot;$1&quot;</span>')
    .replace(/&quot;(detections|walk_in_stats|bbox)&quot;/g, '<span style="color:#F59E0B;">&quot;$1&quot;</span>')
    .replace(/&quot;(HIGH_ALERT)&quot;/g, '<span style="color:#EF4444; font-weight:bold;">&quot;$1&quot;</span>')
    .replace(/&quot;(optimal|nominal|NORMAL|SECURE|male|female)&quot;/g, '<span style="color:#10B981;">&quot;$1&quot;</span>');

  container.innerHTML = `
    <div style="border-bottom: 1px dashed rgba(255,255,255,0.1); padding-bottom:6px; margin-bottom:6px;">
      <span style="color:#10B981; font-weight:bold;">[SIMULATED DEMO EVENT • ${escapeHTML(String(latestPayload.timestamp || '').substring(11, 19))}]</span>
      <pre style="margin:4px 0 0 0; white-space:pre-wrap; word-break:break-all;">${colorized}</pre>
    </div>
  ` + container.innerHTML;

  // Trim DOM entries
  if (container.children.length > 25) {
    container.removeChild(container.lastElementChild);
  }
}

function downloadVisionJsonLog() {
  const log = appState.cctvVisionJsonLog || [];
  if (log.length === 0) {
    showToast("[Demo] No SIMULATED annotation events available.");
    return;
  }
  const jsonStr = JSON.stringify(log, null, 2);
  const blob = new Blob([jsonStr], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `nearmitra_simulated_demo_annotations_${Date.now()}.json`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
  showToast(`[Export] Saved ${log.length} SIMULATED demo annotation events; not measured detections or verified Vector DB input`);
}

function clearVisionJsonLog() {
  appState.cctvVisionJsonLog = [];
  const container = document.getElementById("cctvJsonEventLog");
  if (container) {
    container.innerHTML = `<div style="color:var(--text-muted);">// SIMULATED demo log cleared. Waiting for generated annotations...</div>`;
  }
  showToast("[Demo] SIMULATED annotation console cleared");
}


// -----------------------------------------------------------------------------
// CCTV STREAMING CONTROLLER: HOST CAMERA VS REMOTE MONITOR
// -----------------------------------------------------------------------------
let cctvStreamRole = 'host'; // 'host' or 'remote'
let localHostCameraStream = null;
let remoteCctvStream = null;
let currentVideoDeviceIndex = 0;

function getApprovedIncomingCameraStream() {
  const controller = incomingMediaController, session = controller?.session;
  if (!session || controller.request?.state !== 'active' || !session.binding.camera ||
      controller.stream !== session.stream || !controller.current(session)) return null;
  return session.stream?.getVideoTracks().some(track => track.readyState !== 'ended') ? session.stream : null;
}

function setStreamerRole(role) {
  if (role !== cctvStreamRole && typeof boxPilot !== 'undefined') boxPilot.lose('CCTV viewing role changed');
  cctvStreamRole = role;
  const btnHost = document.getElementById("btnRoleHost");
  const btnRemote = document.getElementById("btnRoleRemote");
  const hostControls = document.getElementById("controlsHostView");
  const remoteControls = document.getElementById("controlsRemoteView");
  const pTitle = document.getElementById("placeholderTitle");
  const pSub = document.getElementById("placeholderSubtitle");
  const localVid = document.getElementById("localCctvVideo");
  const remoteVid = document.getElementById("remoteCctvVideo");
  const placeholder = document.getElementById("cctvPlaceholder");
  const statusBadge = document.getElementById("cctvStatusBadge");
  const liveDot = document.getElementById("cctvLiveDot");
  const hwBox = document.getElementById("remoteHwTriggersBox");

  const filtersBar = document.getElementById("cvFiltersBar");
  const rightDrawer = document.getElementById("cctvRightSidePanel");
  const btnDrawer = document.getElementById("btnToggleCctvDrawer");
  const btnGraph = document.getElementById("btnToggleCctvGraph");
  const graphBox = document.getElementById("cctvLiveGraphBox");
  const labelingCard = document.querySelector(".cctv-labeling-card");
  const jsonCard = document.querySelector(".cctv-vision-json-card");

  if (role === 'host') {
    if (btnHost) btnHost.classList.add("active");
    if (btnRemote) btnRemote.classList.remove("active");
    if (hostControls) hostControls.style.display = "block";
    if (remoteControls) remoteControls.style.display = "none";
    if (hwBox) hwBox.style.display = "none";

    // Hide Surveillance Conditions & Tools in Host Camera Mode
    if (filtersBar) filtersBar.style.display = "none";
    if (rightDrawer) rightDrawer.style.display = "none";
    if (btnDrawer) btnDrawer.style.display = "none";
    if (btnGraph) btnGraph.style.display = "none";
    if (graphBox) graphBox.style.display = "none";
    if (labelingCard) labelingCard.style.display = "none";
    if (jsonCard) jsonCard.style.display = "none";

    const incomingCamera = getApprovedIncomingCameraStream();
    if (localHostCameraStream || incomingCamera) {
      if (localVid) { if (incomingCamera && !localHostCameraStream) localVid.srcObject = incomingCamera; localVid.style.display = "block"; }
      if (placeholder) placeholder.style.display = "none";
      if (statusBadge) statusBadge.innerText = incomingCamera && !localHostCameraStream ? "Approved Incoming Camera Active" : "Host Camera Active • Streaming";
      if (liveDot) liveDot.classList.add("active");
    } else {
      if (localVid) localVid.style.display = "none";
      if (placeholder) placeholder.style.display = "flex";
      if (pTitle) pTitle.innerText = "Host Camera Inactive";
      if (pSub) pSub.innerText = 'Click "Start Host Camera" below to begin local CCTV stream';
      if (statusBadge) statusBadge.innerText = "Host Camera Ready";
      if (liveDot) liveDot.classList.remove("active");
    }
    if (remoteVid) remoteVid.style.display = "none";
  } else {
    if (btnHost) btnHost.classList.remove("active");
    if (btnRemote) btnRemote.classList.add("active");
    if (hostControls) hostControls.style.display = "none";
    if (remoteControls) remoteControls.style.display = "flex";
    if (hwBox) hwBox.style.display = isRemoteCctvConnected ? "block" : "none";

    // Show Surveillance Conditions & Tools in Remote Monitor Mode
    if (filtersBar) filtersBar.style.display = "flex";
    if (rightDrawer) rightDrawer.style.display = "flex";
    if (btnDrawer) btnDrawer.style.display = "flex";
    if (btnGraph) btnGraph.style.display = "flex";
    if (labelingCard) labelingCard.style.display = "block";
    if (jsonCard) jsonCard.style.display = "block";

    // Graph is only visible if currently in Fullscreen
    const isFullscreen = !!document.fullscreenElement;
    if (graphBox) graphBox.style.display = isFullscreen ? "block" : "none";

    populateCctvPeerSelect();

    if (isRemoteCctvConnected) {
      if (remoteVid) remoteVid.style.display = "block";
      if (placeholder) placeholder.style.display = "none";
      const targetName = appState.activePeer ? appState.activePeer.name : "Peer";
      if (statusBadge) statusBadge.innerText = `Live Feed • ${targetName} (1080P HD)`;
      if (liveDot) liveDot.classList.add("active");
    } else {
      if (remoteVid) remoteVid.style.display = "none";
      if (placeholder) placeholder.style.display = "flex";
      if (pTitle) pTitle.innerText = "Remote Host Monitor";
      if (pSub) pSub.innerText = 'Select target host device below and tap "Connect Camera Feed"';
      if (statusBadge) statusBadge.innerText = "Remote Monitor Ready";
      if (liveDot) liveDot.classList.remove("active");
    }
    if (localVid) localVid.style.display = "none";
  }
}

async function toggleHostCameraStream() {
 if(incomingMediaController?.busy && !localHostCameraStream){showToast('Stop or decline incoming media before starting the local camera');return;}
 if(wirelessAudio?.session){showToast('Stop wireless audio before starting CCTV');return;}
  const btn = document.getElementById("btnStartHostCamera");
  const btnLabel = document.getElementById("btnHostCameraLabel");
  const localVid = document.getElementById("localCctvVideo");
  const placeholder = document.getElementById("cctvPlaceholder");
  const floatBar = document.getElementById("hostFloatToolbar");
  const statusBadge = document.getElementById("cctvStatusBadge");
  const liveDot = document.getElementById("cctvLiveDot");

  if (localHostCameraStream) {
    // Stop Host Camera
    localHostCameraStream.getTracks().forEach(t => t.stop());
    localHostCameraStream = null;
    if (localVid) {
      localVid.srcObject = null;
      localVid.style.display = "none";
    }
    if (placeholder) placeholder.style.display = "flex";
    if (floatBar) floatBar.style.display = "none";
    if (btn) {
      btn.className = "btn btn-primary";
      btn.style.backgroundColor = "";
    }
    if (btnLabel) btnLabel.innerText = "Start Host Camera";
    if (statusBadge) statusBadge.innerText = "Host Camera Stopped";
    if (liveDot) liveDot.classList.remove("active");
    stopCctvVisionPipeline();
    showToast("[CCTV] Host CCTV Camera Stopped");
  } else {
    // Start Host Camera
    try {
      const devices = await navigator.mediaDevices.enumerateDevices();
      const videoDevices = devices.filter(d => d.kind === 'videoinput');
      const deviceId = videoDevices.length > 0 ? videoDevices[currentVideoDeviceIndex % videoDevices.length].deviceId : undefined;

      localHostCameraStream = await navigator.mediaDevices.getUserMedia({
        video: deviceId ? { deviceId: { exact: deviceId }, width: { ideal: 1920 }, height: { ideal: 1080 } } : { width: { ideal: 1920 }, height: { ideal: 1080 } },
        audio: true
      });

      if (localVid) {
        localVid.srcObject = localHostCameraStream;
        localVid.style.display = "block";
      }
      if (placeholder) placeholder.style.display = "none";
      if (floatBar) floatBar.style.display = "flex";
      if (btn) {
        btn.className = "btn btn-danger";
      }
      if (btnLabel) btnLabel.innerText = "Stop Host Camera";
      if (statusBadge) statusBadge.innerText = "Host Camera Active • 1080p 30fps";
      if (liveDot) liveDot.classList.add("active");
      startCctvVisionPipeline();
      showToast("[CCTV] Host Camera Started • OpenCV Pipeline Active");
    } catch (err) {
      showToast("Camera access error: " + err.message);
    }
  }
}

async function switchHostCameraDevice() {
  if (!localHostCameraStream) return;
  try {
    const devices = await navigator.mediaDevices.enumerateDevices();
    const videoDevices = devices.filter(d => d.kind === 'videoinput');
    if (videoDevices.length <= 1) {
      // Toggle mirror/flip style
      const localVid = document.getElementById("localCctvVideo");
      if (localVid) {
        const isMirrored = localVid.style.transform === "scaleX(-1)";
        localVid.style.transform = isMirrored ? "none" : "scaleX(-1)";
        showToast(isMirrored ? "Camera Flip: Normal View" : "Camera Flip: Mirrored View");
      }
      return;
    }

    currentVideoDeviceIndex++;
    const nextDev = videoDevices[currentVideoDeviceIndex % videoDevices.length];

    localHostCameraStream.getVideoTracks().forEach(t => t.stop());
    const newStream = await navigator.mediaDevices.getUserMedia({
      video: { deviceId: { exact: nextDev.deviceId }, width: { ideal: 1920 }, height: { ideal: 1080 } }
    });

    const newVideoTrack = newStream.getVideoTracks()[0];
    localHostCameraStream.removeTrack(localHostCameraStream.getVideoTracks()[0]);
    localHostCameraStream.addTrack(newVideoTrack);

    const localVid = document.getElementById("localCctvVideo");
    if (localVid) localVid.srcObject = localHostCameraStream;
    showToast(`Switched Camera: ${nextDev.label || 'Webcam ' + (currentVideoDeviceIndex + 1)}`);
  } catch (err) {
    showToast("Switch camera error: " + err.message);
  }
}

function toggleHostTorch() {
  if (!localHostCameraStream) return;
  const btn = document.getElementById("btnHostTorch");
  appState.cctv.torchOn = !appState.cctv.torchOn;
  if (btn) btn.classList.toggle("active", appState.cctv.torchOn);
  showToast(appState.cctv.torchOn ? "Host Flashlight / IR Boost ON" : "Host Flashlight OFF");
}

function toggleHostMicMute() {
  if (!localHostCameraStream) return;
  const btn = document.getElementById("btnHostMicMute");
  const audioTracks = localHostCameraStream.getAudioTracks();
  if (audioTracks.length > 0) {
    const isEnabled = audioTracks[0].enabled;
    audioTracks[0].enabled = !isEnabled;
    if (btn) btn.classList.toggle("active", isEnabled);
    showToast(isEnabled ? "Host Microphone Muted" : "Host Microphone Active");
  }
}

function populateCctvPeerSelect() {
  const sel = document.getElementById("cctvPeerSelect");
  if (!sel) return;
  const peers = appState.peers || [];
  const activeIP = sel.value;

  if (peers.length === 0) {
    if (remoteCctvSession) disconnectRemoteCctv('Selected peer disappeared');
    sel.innerHTML = `<option value="">No peers discovered yet (Broadcasting UDP...)</option>`;
    applyMediaHandoffTarget();
    return;
  }

  sel.innerHTML = '<option value="">Select a Nearby phone</option>' + peers.map(p => {
    const isSelected = p.ip === activeIP;
    return `<option value="${escapeHTML(p.ip)}" ${isSelected ? 'selected' : ''}>${escapeHTML(p.name)} (${escapeHTML(p.ip)})</option>`;
  }).join("");
  applyMediaHandoffTarget();
  if (remoteCctvSession) {
    const current = peers.find(p => p.ip === remoteCctvSession.ip && p.id === remoteCctvSession.peerID);
    if (!current || current.is_online === false || (current.internet_device_id || '') !== remoteCctvSession.identityID) disconnectRemoteCctv('Selected peer disconnected or changed');
  }
}

function onCctvTargetPeerChanged(ip) {
  if (remoteCctvSession && remoteCctvSession.ip !== ip) {
    sendWebRTCSignalToTarget(remoteCctvSession.ip, { type: 'stream_stopped', reason: 'Selected phone changed' });
    disconnectRemoteCctv('Selected phone changed');
  }
  const matched = (appState.peers || []).find(p => p.ip === ip);
  if (matched) {
    appState.activePeer = matched;
    updateDetailViewForPeer(matched);
  }
}

// -----------------------------------------------------------------------------
// WEBRTC STREAMING & SIGNALING CLIENT (CCTV & Live Audio Relay)
// -----------------------------------------------------------------------------
let remotePeerConnection = null;
let remoteCctvSession = null; // Local identity for one explicit offer/PC/decoded track.
let hostPeerConnection = null;
let incomingMediaController = null;
let pendingRemoteCandidates = [];
let isRemoteCctvConnected = false;
let isRemoteTorchActive = false;
let isRemoteMicMuted = false;
let streamSignalPollerInterval = null;
let streamSignalFeed = null;
function getStreamSignalFeed() {
  if (!streamSignalFeed && typeof NearMitraSignalFeed !== 'undefined') {
    streamSignalFeed = new NearMitraSignalFeed({fetch:(...args)=>fetch(...args),handle:handleIncomingStreamSignal,onLost:stopSignalFeedConsumers});
  }
  return streamSignalFeed;
}
async function streamSignalHeaders() { return await getStreamSignalFeed()?.headers() || {}; }
function stopSignalFeedConsumers(reason) {
  // R02 version1 owns its separate approved-request journal. A local camera
  // preview is independent too; neither is ended by this delivery failure.
  const cleanup=[];
  if (wirelessAudio?.session) cleanup.push(wirelessAudio.stop(true,reason));
  wirelessAudio?.early?.clear();
  if (desktopCall?.session) cleanup.push(desktopCall.stop(true));
  if (remoteCctvSession) disconnectRemoteCctv(reason);
  if (incomingMediaController?.eventVersion===0 && incomingMediaController?.session) void incomingMediaController.stop(reason);
  pendingRemoteCandidates=[];
  showToast(reason);
  return Promise.allSettled(cleanup);
}

async function sendWebRTCSignalToTarget(targetIP, header) {
  if (!targetIP) return;
  const session=remoteCctvSession;
  if(session && header.type==='stream_stopped')session.sendingStop=true;
  try {
    const delivery=session?.deliveryHeaders || await streamSignalHeaders();
    if(session && remoteCctvSession!==session && header.type!=='stream_stopped')return;
    const response=await fetch('/api/cctv/signal',{method:'POST',headers:{'Content-Type':'application/json',...delivery},body:JSON.stringify({target_ip:targetIP,...header})});
    if(!response.ok)throw Error('Stream signaling unavailable');
  } catch (_) {
    if(session && remoteCctvSession===session)disconnectRemoteCctv('Stream signaling unavailable; reconnect explicitly');
  } finally {
    if(session && header.type==='stream_stopped')getStreamSignalFeed()?.release(session.deliveryHeaders,session.ip,'stream_offer');
  }
}

function startStreamSignalPoller() {
  if (streamSignalPollerInterval) return;
  const feed=getStreamSignalFeed();
  if(feed) {
    void feed.poll();
    streamSignalPollerInterval=setInterval(()=>{void feed.poll();},200);
    window.addEventListener('beforeunload',()=>feed.close());
    return;
  }
  // Older embedded asset/test consumers keep the legacy response contract.
  let polling=false;
  streamSignalPollerInterval=setInterval(async()=>{
    if(polling)return;polling=true;
    try {const response=await fetch('/api/cctv/poll-signals');if(response.ok)for(const signal of (await response.json()).signals || [])await handleIncomingStreamSignal(signal);}
    catch(_) {} finally {polling=false;}
  },200);
}

async function handleIncomingStreamSignal(sig) {
  const hdr = sig.header || sig;
  if (!hdr || !hdr.type) return;
  // Incoming owner lifecycle/ICE must be handled before the outgoing CCTV
  // filter, which deliberately accepts only its own remote viewer session.
  if (incomingMediaController && await incomingMediaController.handleSignal(sig)) return;
  if(hdr.type.startsWith('wireless_audio_')) {
    if(wirelessAudio)await wirelessAudio.handle(sig.peer_ip || sig.sender_ip,hdr);
    return;
  }

  if(hdr.type.startsWith('webrtc_') || hdr.type.startsWith('call_')) {
    const session=desktopCall.session;
    try {await desktopCall.handle(sig.peer_ip || sig.sender_ip,hdr);}
    catch(error){if(desktopCall.session===session)await desktopCall.fail(error);}
    return;
  }
  console.log("📥 [WebRTC Signal Received]", hdr.type, hdr);

  // The companion has no echoed camera session ID. Bind replies to the explicit
  // route and fresh local PC; only its negotiated, connected video track is eligible.
  if (['stream_answer', 'stream_ice', 'stream_rejected', 'stream_stopped', 'stream_reset', 'stream_ended', 'stream_control'].includes(hdr.type)) {
    const source = sig.peer_ip || sig.sender_ip;
    if (remoteCctvSession) {
      if (source !== remoteCctvSession.ip || remoteCctvSession.pc !== remotePeerConnection ||
          sig.received && Date.parse(sig.received) < remoteCctvSession.startedAt) return;
    } else if (!hostPeerConnection || source !== hostPeerConnection.nearmitraPeerIP || hdr.type !== 'stream_ice') return;
  }

  if (hdr.type === 'stream_answer') {
    const session = remoteCctvSession, pc = session?.pc;
    if (!pc || !hdr.sdp || pc.signalingState !== 'have-local-offer') return;
    isRemoteCctvConnected = true;

    const statusBadge = document.getElementById("cctvStatusBadge");
    const liveDot = document.getElementById("cctvLiveDot");
    const hwBox = document.getElementById("remoteHwTriggersBox");
    const btn = document.getElementById("btnConnectRemoteCctv");
    const btnLabel = document.getElementById("btnConnectRemoteLabel");
    const remoteVid = document.getElementById("remoteCctvVideo");
    const placeholder = document.getElementById("cctvPlaceholder");

    const peerDisplayName = hdr.sender || (appState.activePeer ? appState.activePeer.name : 'Peer Device');
    if (statusBadge) statusBadge.innerText = `Live Feed • ${peerDisplayName} (1080P HD)`;
    if (liveDot) liveDot.classList.add("active");
    if (hwBox) hwBox.style.display = "block";
    if (btn) btn.className = "btn btn-danger";
    if (btnLabel) btnLabel.innerText = "Disconnect Stream";
    if (placeholder) placeholder.style.display = "none";
    if (remoteVid) remoteVid.style.display = "block";

    if (pc && hdr.sdp) {
      try {
        if (pc.signalingState === "have-local-offer") {
          await pc.setRemoteDescription(new RTCSessionDescription({
            type: hdr.sdp_type || 'answer',
            sdp: hdr.sdp
          }));
          if (remoteCctvSession !== session || remotePeerConnection !== pc) return;
          session.accepted = true;
          if (typeof boxPilot !== 'undefined') boxPilot.attach(session);
          console.log("✅ Set Remote Description successfully");
        } else {
          console.log("ℹ️ remotePeerConnection signalingState is:", remotePeerConnection.signalingState);
        }
      } catch (err) {
        console.error("❌ Error setting remote stream description:", err);
        if (remoteCctvSession === session) disconnectRemoteCctv('Invalid camera answer');
        return;
      }

      if (pendingRemoteCandidates && pendingRemoteCandidates.length > 0) {
        const candidates=pendingRemoteCandidates;
        pendingRemoteCandidates=[];
        for (const cand of candidates) {
          if (remoteCctvSession !== session || remotePeerConnection !== pc) return;
          try {
            await pc.addIceCandidate(new RTCIceCandidate(cand));
          } catch (e) {
            console.warn("Error adding pending ice candidate:", e);
          }
        }
      }
    }
    if (remoteCctvSession !== session || remotePeerConnection !== pc) return;
    startCctvVisionPipeline();
    showToast(`[CCTV] Connected to ${peerDisplayName} Live Stream!`);
  } else if (hdr.type === 'stream_ice') {
    if (hdr.candidate) {
      const candidateInit = {
        candidate: hdr.candidate,
        sdpMid: hdr.sdp_mid || hdr.sdpMid || "0",
        sdpMLineIndex: (hdr.sdp_mline_index !== undefined) ? parseInt(hdr.sdp_mline_index) : ((hdr.sdpMLineIndex !== undefined) ? parseInt(hdr.sdpMLineIndex) : 0)
      };
      const icePC = remoteCctvSession?.pc || hostPeerConnection;
      if (icePC && icePC.remoteDescription && icePC.remoteDescription.type) {
        try {
          await icePC.addIceCandidate(new RTCIceCandidate(candidateInit));
        } catch (e) {
          console.warn("Error adding ice candidate:", e);
        }
      } else {
        if (pendingRemoteCandidates.length>=128) { disconnectRemoteCctv('Too many pending camera signals'); return; }
        pendingRemoteCandidates.push(candidateInit);
      }
    }
  } else if (hdr.type === 'stream_rejected') {
    showToast(`Access Denied: ${hdr.reason || 'Stream request declined by host'}`);
    disconnectRemoteCctv("Access Denied");
  } else if (hdr.type === 'stream_stopped' || hdr.type === 'stream_reset' || hdr.type === 'stream_ended') {
    showToast("Stream ended by remote peer");
    disconnectRemoteCctv("Stream Ended");
  } else if (hdr.type === 'stream_control') {
    if (hdr.action === 'torch_status') {
      isRemoteTorchActive = (hdr.value === true);
      const txt = document.getElementById("remoteTorchText");
      if (txt) txt.innerText = isRemoteTorchActive ? "Torch OFF" : "Torch ON";
    }
  } else if (hdr.type === 'stream_offer') {
    // Remote peer wants to view local PC camera or listen to local PC audio
    await handleIncomingStreamOffer(sig);
  }
}

async function handleIncomingStreamOffer(sig) {
  // Raw network offers never authorize capture. Go holds the request/SDP and
  // issues one capture decision only after the owner approves in the local UI.
  if (incomingMediaController) await incomingMediaController.tick();
}
function initIncomingMediaAuthorization() {
  if (incomingMediaController || typeof NearMitraIncomingMedia === 'undefined') return;
  const ids = ['incomingMediaDialog','incomingMediaSummary','incomingMediaAllow','incomingMediaDeny','incomingMediaCancel','incomingMediaSession','incomingMediaStatus','incomingMediaStop'];
  const nodes = Object.fromEntries(ids.map(id => [id,document.getElementById(id)]));
  // Missing controls must never register a supposedly usable approval UI.
  if (ids.some(id => !nodes[id]) || !navigator.mediaDevices?.getUserMedia) return;
  let displayedRequest = '', previousFocus = null, closedNotice = '';
  const request = async (body,options) => {
    const abort = new AbortController(), timer = setTimeout(() => abort.abort(),2000);
    let response, metadata;
    try {
      const headers = {'Content-Type':'application/json','X-NearMitra-Workspace':'user-action'};
      if (body.action === 'attach' && options?.events === 1) headers['X-NearMitra-Media-Events'] = '1';
      response = await fetch('/api/cctv/incoming-media',{method:'POST',headers,body:JSON.stringify(body),signal:abort.signal,keepalive:true});
      const version = response.headers.get('X-NearMitra-Media-Events');
      if (version !== null) {
        if (version !== '1') throw Error('Unsupported incoming media event version');
        metadata = {version:1};
        const id = response.headers.get('X-NearMitra-Media-Request');
        if (id !== null) metadata.requestID = id;
        for (const field of ['Oldest','Latest','Cursor']) {
          const raw = response.headers.get('X-NearMitra-Media-'+field);
          if (raw === null) continue;
          const value = Number(raw);
          if (!/^(0|[1-9][0-9]*)$/.test(raw) || !Number.isSafeInteger(value)) throw Error('Invalid incoming media event cursor');
          metadata[field.toLowerCase()] = value;
        }
        const resync = response.headers.get('X-NearMitra-Media-Resync');
        if (resync !== null && resync !== 'required') throw Error('Invalid incoming media event resync state');
        metadata.resync = resync === 'required';
      }
      const json = (response.headers.get('content-type') || '').includes('application/json');
      const data = json ? await response.json() : {error:await response.text()};
      if (!response.ok) throw Error(data.error || 'Incoming media authorization unavailable');
      return metadata ? {...data,_mediaEvents:metadata} : data;
    } catch(e) {
      if (response) e.status = response.status;
      if (metadata) e._mediaEvents = metadata;
      throw e;
    } finally { clearTimeout(timer); }
  };
  incomingMediaController = new NearMitraIncomingMedia.IncomingMedia({
    request,
    interfaceAvailable:()=>document.visibilityState !== 'hidden' && ids.every(id=>document.getElementById(id)===nodes[id]) &&
      typeof nodes.incomingMediaAllow.onclick === 'function' && typeof nodes.incomingMediaDeny.onclick === 'function' && typeof nodes.incomingMediaCancel.onclick === 'function',
    isOccupied:()=>!!(wirelessAudio?.session || desktopCall?.session || remotePeerConnection || hostPeerConnection || localHostCameraStream),
    capture:constraints=>navigator.mediaDevices.getUserMedia(constraints),
    createPeerConnection:configuration=>new RTCPeerConnection(configuration),
    playRemote:event=>{
      const audio = new Audio(); audio.autoplay=true;
      audio.srcObject=event.streams?.[0] || new MediaStream([event.track]);
      audio.play().catch(()=>showToast('Incoming peer audio playback was blocked by the browser'));
      return audio;
    },
    preview:(stream,binding)=>{
      if (!binding.camera) return;
      const video=document.getElementById('localCctvVideo');
      if(video){video.srcObject=stream;video.style.display='block';video.muted=true;video.play().catch(()=>{});}
      setStreamerRole('host');
      startCctvVisionPipeline();
    },
    clearPreview:stream=>{
      const video=document.getElementById('localCctvVideo');
      if(stream && video?.srcObject===stream){video.srcObject=null;video.style.display='none';stopCctvVisionPipeline();setStreamerRole(cctvStreamRole);}
    },
    render:controller=>{
      const r=controller.request, pending=r?.state==='pending';
      nodes.incomingMediaDialog.style.display=pending?'flex':'none';
      nodes.incomingMediaAllow.disabled=!!controller.action;
      nodes.incomingMediaDeny.disabled=!!controller.action;
      nodes.incomingMediaSession.style.display=r && !['pending','closed'].includes(r.state)?'block':'none';
      nodes.incomingMediaStatus.textContent=controller.message || 'Approved incoming media';
      nodes.incomingMediaStop.disabled=!controller.busy;
      if(pending){
        const scope=[r.binding.camera?'Windows camera':null,r.binding.microphone?'Windows microphone':null].filter(Boolean).join(' + ');
        nodes.incomingMediaSummary.textContent=`${r.peer_name || 'Nearby peer'} requests ${scope}.\nClaimed ID: ${r.binding.claimed_id || '(none)'}\nObserved route: ${r.binding.peer_ip}\nIdentity: UNVERIFIED. Name, address and discovery are not authentication.\nRequest: ${r.id}\nExpires: ${new Date(r.expires_at).toLocaleString()}\nAllow once for this request only?`;
        if(displayedRequest!==r.id){previousFocus=document.activeElement;displayedRequest=r.id;nodes.incomingMediaDeny.focus();}
      } else if(displayedRequest){displayedRequest='';previousFocus?.focus?.();previousFocus=null;}
      if(r?.state==='closed' && controller.message && closedNotice!==r.id+controller.message){closedNotice=r.id+controller.message;showToast(controller.message);}
    }
  });
  nodes.incomingMediaAllow.onclick=()=>incomingMediaController.decide(true);
  nodes.incomingMediaDeny.onclick=()=>incomingMediaController.decide(false);
  nodes.incomingMediaCancel.onclick=()=>incomingMediaController.stop('Incoming request cancelled by Windows owner');
  nodes.incomingMediaStop.onclick=()=>incomingMediaController.stop('Incoming media stopped by Windows owner');
  nodes.incomingMediaDialog.addEventListener('keydown',event=>{
    if(event.key==='Escape'){event.preventDefault();incomingMediaController.stop('Incoming request cancelled by Windows owner');}
    if(event.key==='Tab'){
      const buttons=[nodes.incomingMediaCancel,nodes.incomingMediaDeny,nodes.incomingMediaAllow].filter(b=>!b.disabled), first=buttons[0],last=buttons[buttons.length-1];
      if(event.shiftKey && document.activeElement===first){event.preventDefault();last?.focus();}
      else if(!event.shiftKey && document.activeElement===last){event.preventDefault();first?.focus();}
    }
  });
  document.addEventListener('visibilitychange',()=>{if(document.visibilityState==='hidden')incomingMediaController.detach('Approval interface hidden');else incomingMediaController.tick();});
  window.addEventListener('pagehide',()=>incomingMediaController.detach('Approval interface closed'));
  window.addEventListener('beforeunload',()=>incomingMediaController.detach('Approval interface closed'));
  incomingMediaController.start();
}

function disconnectRemoteCctv(reason = "") {
  const endedSession=remoteCctvSession;
  if(endedSession && !endedSession.sendingStop) getStreamSignalFeed()?.release(endedSession.deliveryHeaders,endedSession.ip,'stream_offer');
  if (typeof boxPilot !== 'undefined') boxPilot.lose(reason || 'CCTV stopped');
  remoteCctvSession = null;
  isRemoteCctvConnected = false;
  if (remotePeerConnection) {
    try { remotePeerConnection.close(); } catch (e) { }
    remotePeerConnection = null;
  }
  remoteCctvStream = null;
  pendingRemoteCandidates = [];

  const remoteVid = document.getElementById("remoteCctvVideo");
  const placeholder = document.getElementById("cctvPlaceholder");
  const hwBox = document.getElementById("remoteHwTriggersBox");
  const btn = document.getElementById("btnConnectRemoteCctv");
  const btnLabel = document.getElementById("btnConnectRemoteLabel");
  const statusBadge = document.getElementById("cctvStatusBadge");
  const liveDot = document.getElementById("cctvLiveDot");

  if (remoteVid) {
    remoteVid.srcObject = null;
    remoteVid.style.display = "none";
  }
  if (placeholder) placeholder.style.display = "flex";
  if (hwBox) {
    hwBox.style.display = (cctvStreamRole === 'remote') ? "block" : "none";
  }
  if (btn) btn.className = "btn btn-primary";
  if (btnLabel) btnLabel.innerText = "Connect Camera Feed";
  if (statusBadge) statusBadge.innerText = reason ? `Disconnected (${reason})` : "Disconnected";
  if (liveDot) liveDot.classList.remove("active");
  stopCctvVisionPipeline();
}

async function toggleRemoteCctvConnection() {
 if(incomingMediaController?.busy && !isRemoteCctvConnected){showToast('Stop or decline incoming media before opening another camera');return;}
 if(wirelessAudio?.session){showToast('Stop wireless audio before starting CCTV');return;}
  const btn = document.getElementById("btnConnectRemoteCctv");
  const btnLabel = document.getElementById("btnConnectRemoteLabel");
  const hwBox = document.getElementById("remoteHwTriggersBox");
  const remoteVid = document.getElementById("remoteCctvVideo");
  const placeholder = document.getElementById("cctvPlaceholder");
  const statusBadge = document.getElementById("cctvStatusBadge");
  const liveDot = document.getElementById("cctvLiveDot");

  const sel = document.getElementById("cctvPeerSelect");
  const selectedIP = sel ? sel.value : "";
  const targetPeer = (appState.peers || []).find(p => p.ip === selectedIP);

  if (isRemoteCctvConnected) {
    if (remoteCctvSession) {
      sendWebRTCSignalToTarget(remoteCctvSession.ip, {
        type: "stream_stopped",
        reason: "Disconnected by user"
      });
    }
    disconnectRemoteCctv();
    showToast("Remote CCTV Stream Disconnected");
  } else {
    if (!targetPeer || !targetPeer.ip) {
      showToast("Please select a target device to monitor.");
      return;
    }
    appState.activePeer = targetPeer;
    isRemoteCctvConnected = true;

    if (btn) btn.className = "btn btn-danger";
    if (btnLabel) btnLabel.innerText = "Cancel Request";
    if (statusBadge) statusBadge.innerText = `Requesting Permission from ${targetPeer.name}…`;
    if (hwBox) hwBox.style.display = "block";

    showToast(`Sending Stream Offer to ${targetPeer.name}. Check phone screen for permission prompt.`);

    let requestedSession = null;
    try {
      if (remotePeerConnection) {
        try { remotePeerConnection.close(); } catch (e) { }
      }
      pendingRemoteCandidates = [];

      remotePeerConnection = new RTCPeerConnection({
        iceServers: [
          { urls: 'stun:stun.l.google.com:19302' },
          { urls: 'stun:stun1.l.google.com:19302' }
        ]
      });
      const pc = remotePeerConnection;
      const session = { id: crypto.randomUUID(), peerID: targetPeer.id, identityID: targetPeer.internet_device_id || '', name: targetPeer.name, ip: targetPeer.ip, pc, accepted: false, track: null, startedAt: Date.now() };
      remoteCctvSession = session;
      requestedSession = session;
      session.deliveryHeaders=await getStreamSignalFeed()?.begin(session.ip,'stream_offer') || {};
      if(remoteCctvSession!==session){getStreamSignalFeed()?.release(session.deliveryHeaders,session.ip,'stream_offer');return;}

      remotePeerConnection.addTransceiver('video', { direction: 'recvonly' });
      remotePeerConnection.addTransceiver('audio', { direction: 'recvonly' });

      remotePeerConnection.ontrack = (event) => {
        if (remoteCctvSession !== session || remotePeerConnection !== pc) return;
        if (event.track?.kind === 'video') {
          session.track = event.track;
          event.track.addEventListener('ended', () => { if (remoteCctvSession === session) disconnectRemoteCctv('Video track ended'); });
          event.track.addEventListener('mute', () => { if (remoteCctvSession === session && typeof boxPilot !== 'undefined') boxPilot.lose('Video track interrupted'); });
          if (session.accepted && typeof boxPilot !== 'undefined') boxPilot.attach(session);
        }
        console.log("WebRTC Remote Stream ontrack received:", event);
        const remoteVid = document.getElementById("remoteCctvVideo");
        const placeholder = document.getElementById("cctvPlaceholder");
        const hwBox = document.getElementById("remoteHwTriggersBox");
        const statusBadge = document.getElementById("cctvStatusBadge");
        const liveDot = document.getElementById("cctvLiveDot");

        let streamToUse = null;
        if (event.streams && event.streams.length > 0 && event.streams[0]) {
          streamToUse = event.streams[0];
        } else if (event.track) {
          if (!remoteCctvStream) {
            remoteCctvStream = new MediaStream();
          }
          remoteCctvStream.addTrack(event.track);
          streamToUse = remoteCctvStream;
        }

        if (streamToUse) {
          remoteCctvStream = streamToUse;
          if (remoteVid) {
            remoteVid.srcObject = streamToUse;
            remoteVid.style.display = "block";
            remoteVid.muted = true;
            remoteVid.play().then(() => {
              setTimeout(() => { if (remoteCctvSession === session) remoteVid.muted = false; }, 300);
            }).catch(e => {
              console.warn("Autoplay fallback to muted play:", e);
              remoteVid.muted = true;
              remoteVid.play().catch(err => console.error("Remote video play error:", err));
            });
          }
          if (placeholder) placeholder.style.display = "none";
          if (hwBox) hwBox.style.display = "block";
          if (statusBadge) statusBadge.innerText = `Live Feed • ${targetPeer ? targetPeer.name : 'Host'} (1080P HD)`;
          if (liveDot) liveDot.classList.add("active");
        }
      };

      remotePeerConnection.onconnectionstatechange = () => {
        if (remoteCctvSession !== session || remotePeerConnection !== pc) return;
        console.log("Remote WebRTC connection state:", remotePeerConnection.connectionState);
        if (remotePeerConnection.connectionState === "connected") {
          const statusBadge = document.getElementById("cctvStatusBadge");
          const liveDot = document.getElementById("cctvLiveDot");
          if (statusBadge) statusBadge.innerText = `Live Feed • ${targetPeer ? targetPeer.name : 'Host'} (1080P HD)`;
          if (liveDot) liveDot.classList.add("active");
        } else if (remotePeerConnection.connectionState === "disconnected" || remotePeerConnection.connectionState === "failed") {
          showToast("Remote CCTV stream connection lost or ended.");
          disconnectRemoteCctv('Connection lost');
        }
      };

      remotePeerConnection.onicecandidate = (event) => {
        if (remoteCctvSession !== session || remotePeerConnection !== pc) return;
        if (event.candidate && targetPeer && targetPeer.ip) {
          sendWebRTCSignalToTarget(targetPeer.ip, {
            type: "stream_ice",
            candidate: event.candidate.candidate,
            sdp_mid: event.candidate.sdpMid,
            sdp_mline_index: event.candidate.sdpMLineIndex
          });
        }
      };

      const offer = await remotePeerConnection.createOffer({
        offerToReceiveVideo: true,
        offerToReceiveAudio: true
      });
      if (remoteCctvSession !== session) return;
      await pc.setLocalDescription(offer);
      if (remoteCctvSession !== session) return;

      sendWebRTCSignalToTarget(targetPeer.ip, {
        type: "stream_offer",
        sender: appState.localNodeName || "DESKTOP-NAFH7L0",
        sender_id: appState.localNodeID || "28993748",
        sdp: pc.localDescription.sdp,
        sdp_type: "offer",
        stream_type: "camera",
        audio_mode: "listen"
      });

    } catch (err) {
      if (remoteCctvSession !== requestedSession) return;
      console.error("toggleRemoteCctvConnection error:", err);
      showToast(`Stream negotiation error: ${err.message}`);
      disconnectRemoteCctv("Error");
    }
  }
}

async function triggerRemoteHardware(action) {
  const sel = document.getElementById("cctvPeerSelect");
  const selectedIP = sel ? sel.value : "";
  const ip = remoteCctvSession && remoteCctvSession.ip === selectedIP ? remoteCctvSession.ip : '';

  if (!ip) {
    showToast("No active peer selected for remote hardware commands.");
    return;
  }

  if (action === 'toggle_torch') {
    isRemoteTorchActive = !isRemoteTorchActive;
    const txt = document.getElementById("remoteTorchText");
    if (txt) txt.innerText = isRemoteTorchActive ? "Torch OFF" : "Torch ON";
    await fetch("/api/cctv/remote-ctrl", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ target_ip: ip, action: "toggle_torch", value: isRemoteTorchActive })
    });
    showToast(isRemoteTorchActive ? "[Hardware] Turned Remote Flashlight ON" : "[Hardware] Turned Remote Flashlight OFF");
  } else if (action === 'switch_camera') {
    if (typeof boxPilot !== 'undefined') boxPilot.lose('Camera lens changed; reset and recalibrate');
    await fetch("/api/cctv/remote-ctrl", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ target_ip: ip, action: "switch_camera" })
    });
    showToast("[Hardware] Sent Flip Lens command to remote device");
  } else if (action === 'toggle_mic') {
    isRemoteMicMuted = !isRemoteMicMuted;
    const txt = document.getElementById("remoteMicText");
    if (txt) txt.innerText = isRemoteMicMuted ? "Unmute Peer" : "Mute Peer";
    await fetch("/api/cctv/remote-ctrl", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ target_ip: ip, action: "toggle_mic", value: isRemoteMicMuted })
    });
    showToast(isRemoteMicMuted ? "[Audio] Muted Remote Peer Microphone" : "[Audio] Unmuted Remote Peer Microphone");
  }
}

function resetCctvStream() {
  if (incomingMediaController?.busy) { incomingMediaController.stop('Incoming media reset by Windows owner'); return; }
  stopCctvVisionPipeline();
  showToast("Resetting & refreshing CCTV stream session...");
  if (isRemoteCctvConnected) {
    toggleRemoteCctvConnection();
    setTimeout(toggleRemoteCctvConnection, 600);
  } else if (localHostCameraStream) {
    toggleHostCameraStream();
    setTimeout(toggleHostCameraStream, 600);
  }
}

function toggleCctvFullscreen() {
  const vp = document.getElementById("cctvMainViewport");
  if (!vp) return;
  if (!document.fullscreenElement) {
    vp.requestFullscreen().then(() => {
      handleFullscreenGraphVisibility(true);
    }).catch(err => {
      showToast("Fullscreen unavailable: " + err.message);
    });
  } else {
    document.exitFullscreen().then(() => {
      handleFullscreenGraphVisibility(false);
    });
  }
}

function handleFullscreenGraphVisibility(isFullscreen) {
  const graphBox = document.getElementById("cctvLiveGraphBox");
  const rightDrawer = document.getElementById("cctvRightSidePanel");
  const btnDrawer = document.getElementById("btnToggleCctvDrawer");
  const btnGraph = document.getElementById("btnToggleCctvGraph");

  if (isFullscreen && cctvStreamRole === 'remote') {
    if (graphBox && cctvGraphHudVisible) graphBox.style.display = "block";
    if (rightDrawer && cctvDrawerOpen) {
      rightDrawer.style.display = "flex";
      rightDrawer.classList.remove("hidden");
    }
    if (btnDrawer) btnDrawer.style.display = "flex";
    if (btnGraph) btnGraph.style.display = "flex";
  } else {
    if (graphBox) graphBox.style.display = "none";
    if (rightDrawer) {
      rightDrawer.style.display = "none";
      rightDrawer.classList.add("hidden");
    }
    if (btnDrawer) btnDrawer.style.display = "none";
    if (btnGraph) btnGraph.style.display = "none";
  }
}

document.addEventListener("fullscreenchange", () => {
  const isFullscreen = !!document.fullscreenElement;
  handleFullscreenGraphVisibility(isFullscreen);
});


let cctvMediaRecorder = null;
let cctvRecordedChunks = [];
let cctvRecordingStartTime = null;

function getActiveCctvStream() {
  const remoteVid = document.getElementById("remoteCctvVideo");
  const localVid = document.getElementById("localCctvVideo");
  const incomingCamera = getApprovedIncomingCameraStream();

  if (remoteVid && remoteVid.style.display !== "none" && remoteVid.srcObject) {
    return { stream: remoteVid.srcObject, videoEl: remoteVid };
  }
  if (localVid && localVid.style.display !== "none" && localVid.srcObject &&
      (localVid.srcObject !== incomingMediaController?.stream || incomingCamera)) {
    return { stream: localVid.srcObject, videoEl: localVid };
  }
  if (remoteCctvStream) {
    return { stream: remoteCctvStream, videoEl: remoteVid };
  }
  if (localHostCameraStream) {
    return { stream: localHostCameraStream, videoEl: localVid };
  }
  if (incomingCamera) return { stream: incomingCamera, videoEl: localVid };
  return null;
}

function toggleCctvRecording() {
  const badge = document.getElementById("cctvRecBadge");
  const btnLabel = document.getElementById("recBtnLabel");

  if (appState.cctv.isRecording) {
    appState.cctv.isRecording = false;
    if (badge) badge.style.display = "none";
    if (btnLabel) btnLabel.innerText = "Start REC";
    if (recordingTimerInterval) {
      clearInterval(recordingTimerInterval);
      recordingTimerInterval = null;
    }

    if (cctvMediaRecorder && cctvMediaRecorder.state !== "inactive") {
      try {
        cctvMediaRecorder.stop();
      } catch (e) { }
    }
    showToast("⏹ Stopping and saving live CCTV recording...");
  } else {
    const active = getActiveCctvStream();
    if (!active || !active.stream) {
      showToast("No active video feed to record. Start host or connect remote feed first.");
      return;
    }

    try {
      cctvRecordedChunks = [];
      let mimeType = "video/webm;codecs=vp8,opus";
      let fileExt = "webm";
      if (window.MediaRecorder) {
        if (MediaRecorder.isTypeSupported("video/webm;codecs=vp9,opus")) {
          mimeType = "video/webm;codecs=vp9,opus";
          fileExt = "webm";
        } else if (MediaRecorder.isTypeSupported("video/mp4")) {
          mimeType = "video/mp4";
          fileExt = "mp4";
        } else if (MediaRecorder.isTypeSupported("video/webm;codecs=h264")) {
          mimeType = "video/webm;codecs=h264";
          fileExt = "webm";
        }
      }

      cctvMediaRecorder = new MediaRecorder(active.stream, { mimeType: mimeType });
      cctvRecordingStartTime = Date.now();

      cctvMediaRecorder.ondataavailable = (e) => {
        if (e.data && e.data.size > 0) {
          cctvRecordedChunks.push(e.data);
        }
      };

      cctvMediaRecorder.onstop = async () => {
        const blob = new Blob(cctvRecordedChunks, { type: mimeType });
        const durSec = Math.round((Date.now() - cctvRecordingStartTime) / 1000);
        const mins = Math.floor(durSec / 60);
        const secs = durSec % 60;
        const durStr = `${mins}m ${secs}s`;

        try {
          const res = await fetch(`/api/cctv/upload-recording?ext=${fileExt}&dur=${encodeURIComponent(durStr)}`, {
            method: "POST",
            body: blob
          });
          if (res.ok) {
            showToast(`💾 CCTV Recording Saved to CCTV_Recordings (${durStr})!`);
          }
        } catch (err) {
          console.error("Recording upload error:", err);
        }
      };

      cctvMediaRecorder.start(1000);
      appState.cctv.isRecording = true;

      if (badge) badge.style.display = "flex";
      if (btnLabel) btnLabel.innerText = "Stop REC";

      recordingSeconds = 0;
      recordingTimerInterval = setInterval(() => {
        recordingSeconds++;
        const hrs = String(Math.floor(recordingSeconds / 3600)).padStart(2, "0");
        const mins = String(Math.floor((recordingSeconds % 3600) / 60)).padStart(2, "0");
        const secs = String(recordingSeconds % 60).padStart(2, "0");
        const timerEl = document.getElementById("recTimer");
        if (timerEl) timerEl.innerText = `${hrs}:${mins}:${secs}`;
      }, 1000);

      showToast("[CCTV] Live Recording Started (1080P HD)");
    } catch (err) {
      console.error("MediaRecorder start error:", err);
      showToast(`Recording error: ${err.message}`);
    }
  }
}

function captureCctvSnapshot() {
  const active = getActiveCctvStream();
  if (!active || !active.videoEl) {
    showToast("No active camera stream to capture snapshot.");
    return;
  }

  const vid = active.videoEl;
  const canvas = document.createElement("canvas");
  canvas.width = vid.videoWidth || 1920;
  canvas.height = vid.videoHeight || 1080;
  const ctx = canvas.getContext("2d");
  ctx.drawImage(vid, 0, 0, canvas.width, canvas.height);

  canvas.toBlob(async (blob) => {
    if (!blob) return;
    try {
      await fetch("/api/cctv/upload-snapshot", {
        method: "POST",
        body: blob
      });
      showToast("[Snapshot] High-Res Snapshot saved to CCTV_Snapshots folder");
    } catch (e) {
      console.error("Snapshot upload error:", e);
      showToast("Snapshot saved locally.");
    }
  }, "image/png");
}

function toggleCctvTorch() {
  appState.cctv.torchOn = !appState.cctv.torchOn;
  document.getElementById("torchLabel").innerText = `Torch: ${appState.cctv.torchOn ? 'ON' : 'OFF'}`;
  fetch("/api/cctv/torch", { method: "POST" });
}

function flipCctvCamera() {
  fetch("/api/cctv/flip", { method: "POST" });
  showToast("Flipping camera lens...");
}

function openRecordingsFolder() {
  fetch("/api/open-recordings");
}

// -----------------------------------------------------------------------------
// LIVE AUDIO RELAY & WEBRTC CALLING (Listen Remote Mic vs Broadcast My Voice)
// =============================================================================
// PROFESSIONAL WEBRTC VOICE & AUDIO INTERCOM STUDIO
// =============================================================================
let isCallActive = false;
let localMediaStream = null;
let peerConnection = null;
let isScreenSharing = false;
let incomingCallData = null;
let testMicStream = null;
let testMicInterval = null;

let retainedAudioTarget = null;
function populateAudioPeerSelect() {
  const sel = document.getElementById("audioPeerSelect");
  if (!sel) return;

  const peers = (appState.peers && appState.peers.length > 0) ? appState.peers : [];
  const lanDevs = (appState.lanDevices && appState.lanDevices.length > 0) ? appState.lanDevices : [];

  const map = new Map();
  peers.forEach(p => { if (p.ip) map.set(p.ip, { ip: p.ip, name: p.name || p.ip, isPhone: true }); });
  lanDevs.forEach(d => {
    if (d.ip && !map.has(d.ip)) {
      const isPhone = (d.hostname || d.name || "").toLowerCase().includes("sm-") || (d.hostname || "").toLowerCase().includes("phone");
      map.set(d.ip, { ip: d.ip, name: d.hostname || d.name || d.ip, isPhone });
    }
  });

  const sessionPeer = wirelessAudio?.session?.peer;
  if (sessionPeer && !map.has(sessionPeer.ip)) map.set(sessionPeer.ip, {ip:sessionPeer.ip,name:sessionPeer.name,isPhone:true});
  const previous = sel.value;
  if(retainedAudioTarget?.ip===previous && !map.has(previous))map.set(previous,retainedAudioTarget);
  const list = Array.from(map.values());
  const activeIP = sessionPeer?.ip || (map.has(previous) ? previous : appState.activePeer?.ip || '');
  retainedAudioTarget=map.get(activeIP) || list[0] || retainedAudioTarget;

  if (list.length === 0) {
    sel.innerHTML = `<option value="">No devices discovered yet (Scanning LAN...)</option>`;
    applyMediaHandoffTarget();
    return;
  }

  sel.innerHTML = list.map(p => {
    const isSelected = p.ip === activeIP;
    const devTag = p.isPhone ? "Smartphone" : "Device";
    return `<option value="${escapeHTML(p.ip)}" ${isSelected ? 'selected' : ''}>Target: [${devTag}] ${escapeHTML(p.name)} (${escapeHTML(p.ip)})</option>`;
  }).join("");
  applyMediaHandoffTarget();
}

function onAudioTargetPeerChanged(ip) {
  renderWirelessAudio();
  const matched = (appState.peers || []).find(p => p.ip === ip) ||
    (appState.lanDevices || []).find(d => d.ip === ip);
  if (matched) {
    appState.activePeer = {
      ip: matched.ip,
      name: matched.name || matched.hostname || matched.ip,
      id: matched.id || matched.ip
    };
    updateDetailViewForPeer(appState.activePeer);
  }
}

function getSelectedAudioTarget() {
  const sel = document.getElementById("audioPeerSelect");
  const selectedIP = sel ? sel.value : "";
  const handoff = mediaHandoffTargets.get('audioPeerSelect');
  if (handoff && (!handoff.target || selectedIP !== handoff.target.ip || !(appState.peers || []).some(peer => peer.id === handoff.target.id && peer.ip === selectedIP && peer.is_online === true))) return null;
  const matched = (appState.peers || []).find(p => p.ip === selectedIP) ||
    (appState.lanDevices || []).find(d => d.ip === selectedIP);
  if (matched) {
    return {
      ip: matched.ip,
      name: matched.name || matched.hostname || matched.ip,
      id: matched.id || matched.ip
    };
  }
  if (selectedIP) return NearMitraCall.resolvePeer({ip:selectedIP,name:selectedIP},appState.peers || [],appState.lanDevices || []);
  if (appState.activePeer && appState.activePeer.ip) return appState.activePeer;
  if (appState.peers && appState.peers.length > 0) return appState.peers[0];
  return null;
}

function startSelectedAudioAction(actionType) {
 const target=getSelectedAudioTarget();
 if(!target){showToast('Select a Nearby device first');return;}
 return startCallWithPeer(target.ip,target.name,actionType==='video_call',actionType==='listen_mic'?'listen':actionType==='broadcast_voice'?'broadcast':'duplex');
}

let testMicContext=null;
async function loadPcMicrophones(){
 const selected=callElement('pcMicrophoneDevice');if(!selected)return;
 const previous=selected.value;
 try{
  const devices=await navigator.mediaDevices.enumerateDevices();
  selected.replaceChildren(new Option(devices.some(device=>device.kind==='audioinput')?'Windows default microphone':'No PC microphone listed (receive-only)',''));
  for(const device of devices.filter(d=>d.kind==='audioinput'))selected.add(new Option(device.label || 'Microphone '+(selected.options.length),device.deviceId));
  selected.value=[...selected.options].some(option=>option.value===previous)?previous:'';
  callText('pcMediaStatus',devices.some(device=>device.kind==='audioinput')?'Microphone list refreshed. Normal calls use PC microphone/camera.':'No PC microphone is listed. Calls can receive phone audio; connect a microphone to send your voice.');
 }catch(error){callText('pcMediaStatus','Could not list PC microphones: '+describePcMediaError(error));console.warn('Microphone list unavailable',error);}
}
async function stopPcMicTest(){
 if(testMicInterval)clearInterval(testMicInterval);testMicInterval=null;
 if(testMicStream)testMicStream.getTracks().forEach(t=>t.stop());testMicStream=null;
 if(testMicContext)await testMicContext.close().catch(()=>{});testMicContext=null;
 callText('btnTestLocalMic','Test PC Mic Level');callText('localMicVuText','Stopped');const bar=callElement('localMicVuBar');if(bar)bar.style.width='0%';
}
async function testLocalMicInput(){
 if(testMicInterval){await stopPcMicTest();return;}
 try{
  const deviceId=callElement('pcMicrophoneDevice')?.value;
  testMicStream=await navigator.mediaDevices.getUserMedia({audio:deviceId?{deviceId:{exact:deviceId}}:true});
  testMicContext=new AudioContext();await testMicContext.resume();
  const analyser=testMicContext.createAnalyser();analyser.fftSize=1024;
  testMicContext.createMediaStreamSource(testMicStream).connect(analyser);
  const samples=new Float32Array(analyser.fftSize);callText('btnTestLocalMic','Stop Mic Test');
  await loadPcMicrophones();
  testMicInterval=setInterval(()=>{
   analyser.getFloatTimeDomainData(samples);const rms=Math.sqrt(samples.reduce((sum,value)=>sum+value*value,0)/samples.length);
   const db=20*Math.log10(Math.max(rms,0.000001));const bar=callElement('localMicVuBar');if(bar)bar.style.width=Math.max(0,Math.min(100,(db+60)/60*100))+'%';
   callText('localMicVuText',rms<0.00001?'No mic signal':db.toFixed(1)+' dBFS');
  },100);
 }catch(error){await stopPcMicTest();showToast('PC microphone test failed: '+describePcMediaError(error));}
}

function setCallMode(mode) {
  appState.voice.mode = mode; // 'audio' or 'video'
  const isVideo = mode === 'video';

  const pillAudio = document.getElementById("pillModeAudio");
  const pillBroadcast = document.getElementById("pillModeBroadcast");
  const pillVideo = document.getElementById("pillModeVideo");
  if (pillAudio) pillAudio.classList.remove("active");
  if (pillBroadcast) pillBroadcast.classList.remove("active");
  if (pillVideo) pillVideo.classList.toggle("active", isVideo);

  const stageAudio = document.getElementById("stageAudioCall");
  const stageVideo = document.getElementById("stageVideoCall");
  if (stageAudio) stageAudio.style.display = isVideo ? "none" : "flex";
  if (stageVideo) stageVideo.style.display = isVideo ? "flex" : "none";

  const camBtn = document.getElementById("btnCallCam");
  if (camBtn) camBtn.classList.toggle("active-ctrl", isVideo);

}

async function acquireLocalCamera() {
  try {
    if (!localMediaStream) {
      localMediaStream = await navigator.mediaDevices.getUserMedia({
        video: { width: { ideal: 1280 }, height: { ideal: 720 } },
        audio: true
      });
    } else {
      const videoTracks = localMediaStream.getVideoTracks();
      if (videoTracks.length === 0) {
        const stream = await navigator.mediaDevices.getUserMedia({ video: true });
        stream.getVideoTracks().forEach(t => localMediaStream.addTrack(t));
      } else {
        videoTracks.forEach(t => t.enabled = true);
      }
    }
    const localVid = document.getElementById("localVideo");
    if (localVid) localVid.srcObject = localMediaStream;
  } catch (err) {
    console.log("Local camera acquisition handled:", err);
  }
}

function stopLocalCameraTrack() {
  if (localMediaStream) {
    localMediaStream.getVideoTracks().forEach(t => {
      t.enabled = false;
    });
  }
}

function initEqualizerBars() {
  const eq = document.getElementById("audioEqualizer");
  if (!eq) return;
  eq.innerHTML = "";
  for (let i = 0; i < 24; i++) {
    const bar = document.createElement("div");
    bar.className = "eq-bar";
    bar.style.height = "10px";
    eq.appendChild(bar);
  }
}

function startEqualizerLoop() {
  if (equalizerInterval) clearInterval(equalizerInterval);
  equalizerInterval = setInterval(() => {
    const bars = document.querySelectorAll(".audio-wave-visualizer .eq-bar");
    bars.forEach((bar, i) => {
      const muted = appState.voice.muted;
      const height = muted ? 4 : Math.floor(Math.sin((Date.now() / 150) + i) * 10) + 14;
      bar.style.height = `${Math.max(4, height)}px`;
    });
  }, 80);
}

function startCallTimer() {
  if (callDurationInterval) clearInterval(callDurationInterval);
  callDurationInterval = setInterval(() => {
    appState.voice.callDuration++;
    const mins = String(Math.floor(appState.voice.callDuration / 60)).padStart(2, "0");
    const secs = String(appState.voice.callDuration % 60).padStart(2, "0");
    const badge = document.getElementById("callDurationBadge");
    if (badge) badge.innerText = `00:${mins}:${secs}`;
    const vidBadge = document.getElementById("videoDurationBadge");
    if (vidBadge) vidBadge.innerText = `00:${mins}:${secs}`;
  }, 1000);
}

function toggleVoiceMute() {
  appState.voice.muted = !appState.voice.muted;
  const lbl = document.getElementById("muteLabel");
  if (lbl) lbl.innerText = appState.voice.muted ? "Muted" : "Mic On";
  const btn = document.getElementById("btnCallMute");
  if (btn) btn.classList.toggle("active-ctrl", appState.voice.muted);

  if (localMediaStream) {
    localMediaStream.getAudioTracks().forEach(t => {
      t.enabled = !appState.voice.muted;
    });
  }

  fetch("/api/voice/mute", { method: "POST" });
  showToast(appState.voice.muted ? "Microphone Muted" : "Microphone Active");
}

// -----------------------------------------------------------------------------
// STREAMING SECURITY HUB (P2P Stream Permissions & Always-Trusted Devices)
// -----------------------------------------------------------------------------
async function loadStreamingSecurity() {
  try {
    const res = await fetch("/api/streaming/security");
    if (res.ok) {
      const data = await res.json();
      const chkCam = document.getElementById("chkAllowCamera");
      const chkAud = document.getElementById("chkAllowAudio");
      const chkScr = document.getElementById("chkAllowScreen");

      if (chkCam && data.allow_camera !== undefined) chkCam.checked = data.allow_camera;
      if (chkAud && data.allow_audio !== undefined) chkAud.checked = data.allow_audio;
      if (chkScr && data.allow_screen !== undefined) chkScr.checked = data.allow_screen;

      renderTrustedDevices(data.trusted_devices || []);
    }
  } catch (err) {
    console.error("loadStreamingSecurity error:", err);
  }
}

async function updateStreamingSecurity() {
  const allowCamera = document.getElementById("chkAllowCamera") ? document.getElementById("chkAllowCamera").checked : true;
  const allowAudio = document.getElementById("chkAllowAudio") ? document.getElementById("chkAllowAudio").checked : true;
  const allowScreen = document.getElementById("chkAllowScreen") ? document.getElementById("chkAllowScreen").checked : true;

  try {
    const res = await requestSettingsSave("/api/streaming/security", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        allow_camera: allowCamera,
        allow_audio: allowAudio,
        allow_screen: allowScreen,
        always_trust: true
      })
    });
    if (!res) return;
    showToast("[Security] Streaming Security permissions updated");
  } catch (err) {
    showToast("Error updating streaming security.");
  }
}

function renderTrustedDevices(trusted) {
  const container = document.getElementById("trustedDevicesContainer");
  if (!container) return;

  if (trusted.length === 0) {
    container.innerHTML = `
      <div style="padding:14px; text-align:center; color:var(--text-muted); font-size:12px; background:rgba(255,255,255,0.02); border-radius:8px;">
        No saved legacy device preferences.<br>Every incoming Windows camera/microphone request still needs explicit Allow once.
      </div>
    `;
    return;
  }

  const revokeActions = [];
  container.innerHTML = trusted.map(id => {
    const target = String(id || '');
    revokeActions.push(() => revokeTrustedDevice(target));
    return `
      <div class="trusted-device-row">
        <div class="trusted-dev-info">
          <div class="trusted-icon-wrap">✓</div>
          <div>
            <div style="font-weight:600; font-size:13px; color:var(--text-title);">${escapeHTML(id)}</div>
            <div style="font-size:11px; color:var(--text-muted);">Saved legacy preference; never bypasses explicit one-request Windows camera/mic approval.</div>
          </div>
        </div>
        <button class="btn btn-sm btn-danger" data-trusted-revoke style="padding:4px 10px; font-size:11.5px;">Revoke</button>
      </div>
    `;
  }).join("");
  container.querySelectorAll('[data-trusted-revoke]').forEach((button, index) => { button.onclick = revokeActions[index]; });
}

async function addActivePeerToTrusted() {
  const activePeer = appState.activePeer;
  const peerId = activePeer ? (activePeer.name || activePeer.ip) : "";
  if (!peerId) {
    showToast("No active device selected to add to trusted list.");
    return;
  }

  try {
    const res = await requestSettingsSave("/api/streaming/trust-device", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ device_id: peerId, action: "add" })
    });
    if (!res) return;
    const data = await res.json();
    renderTrustedDevices(data.trusted_devices || []);
    showToast(`Saved legacy preference for "${peerId}". Incoming Windows camera/mic still needs Allow once.`);
  } catch (err) {
    showToast("Error trusting device.");
  }
}

async function revokeTrustedDevice(peerId) {
  try {
    const res = await requestSettingsSave("/api/streaming/trust-device", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ device_id: peerId, action: "remove" })
    });
    if (!res) return;
    const data = await res.json();
    renderTrustedDevices(data.trusted_devices || []);
    showToast(`Revoked trust for "${peerId}"`);
  } catch (err) {
    showToast("Error revoking trust.");
  }
}

async function toggleVideoCamera() {
 try {await desktopCall.camera(!desktopCall.session?.video);}
 catch(error){showToast(error.message);}
}

async function toggleScreenShare(){
 try {await desktopCall.screen(!desktopCall.session?.sharing);}
 catch(error){showToast('Screen sharing: '+error.message);}
}
function syncCallMedia(session){
 if(!session)return;
 isScreenSharing=session.sharing;
 setCallMode(session.video || session.sharing || session.peerVideo?'video':'audio');
 callElement('btnCallCam')?.classList.toggle('active-ctrl',session.video);
 callElement('btnCallScreen')?.classList.toggle('active-ctrl',session.sharing);
 callText('camLabel',session.video?'Camera On':'Camera Off');
 callText('screenLabel',session.sharing?'Stop Sharing':'Share');
 for(const id of ['btnCallCam','btnCallScreen']){const button=callElement(id);if(button)button.disabled=!session.connected || session.mediaBusy;}
 const local=callElement('localVideo');if(local){local.style.objectFit=session.sharing?'contain':'cover';local.style.transform=session.sharing?'none':'';}
 const remote=callElement('remoteVideo');if(remote)remote.style.objectFit='contain';
 callDisplay('localVideoPip',session.video || session.sharing?'block':'none');
 callDisplay('remoteVideoPlaceholder',session.peerVideo?'none':'flex');
}
function toggleSpeaker(){
 appState.voice.speaker=!appState.voice.speaker;
 const audio=callElement('remoteCallAudio');if(audio)audio.muted=!appState.voice.speaker;
 callText('speakerLabel',appState.voice.speaker?'Speaker On':'Speaker Off');
}

function endVoiceCall() {return desktopCall.stop(true);}

// AI FLEET HUB
// -----------------------------------------------------------------------------
function setAIModel(provider, model, el) {
  document.querySelectorAll(".model-pill").forEach(p => p.classList.remove("active"));
  if (el) {
    el.classList.add("active");
  } else {
    document.querySelectorAll(".model-pill").forEach(p => {
      if (p.innerText && p.innerText.toLowerCase().includes(provider.toLowerCase())) {
        p.classList.add("active");
      }
    });
  }
  const badge = document.getElementById("aiModelBadge");
  if (badge) badge.innerText = `${model} Active`;
  fetch("/api/ai/set-model", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ provider, model })
  });
  showToast(`AI Model switched to ${model}`);
}

const aiPresets = [
  "Analyze wheat and mustard crop leaves for fungal rust and recommend bio-fungicide treatment.",
  "Calculate optimal irrigation pump schedule for 4 acres of loamy soil at 32% volumetric moisture.",
  "Generate APMC Mandi price forecast table for Wheat, Mustard, and Potato for local district.",
  "Dispatch compute pipeline for local computer vision leaf contour detection across mesh nodes."
];

function runAIPreset(idx) {
  const prompt = aiPresets[idx];
  executeAIQuery(prompt);
}

function queryCustomAI() {
  const input = document.getElementById("aiCustomInput");
  const prompt = (input.value || "").trim();
  if (!prompt) return;
  input.value = "";
  executeAIQuery(prompt);
}

async function executeAIQuery(prompt) {
  const consoleBody = document.getElementById("aiConsoleBody");
  consoleBody.innerHTML = `<em>Querying NearMitra AI Diagnostic Engine (${escapeHTML((appState.ai.provider || 'gemini').toUpperCase())})...</em>`;
  try {
    const res = await fetch("/api/ai/query", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prompt })
    });
    const data = await res.json();
    consoleBody.innerHTML = formatMarkdown(data.response || "No response received.");
  } catch (err) {
    consoleBody.innerText = "Error contacting AI engine: " + err.message;
  }
}

function copyAIConsoleOutput() {
  const consoleBody = document.getElementById("aiConsoleBody");
  if (!consoleBody) return;
  const text = consoleBody.innerText || consoleBody.textContent;
  if (!text) return;
  navigator.clipboard.writeText(text);
  showToast("AI reasoning response copied to clipboard!");
}

function shareAIToActivePeer() {
  const consoleBody = document.getElementById("aiConsoleBody");
  if (!consoleBody) return;
  const text = (consoleBody.innerText || consoleBody.textContent || "").trim();
  if (!text || text.startsWith("Click \"Analyze\"")) {
    showToast("No AI response to share yet. Run a query first.");
    return;
  }

  const targetPeer = appState.activePeer;
  const targetIP = targetPeer ? targetPeer.ip : (appState.peers && appState.peers[0] ? appState.peers[0].ip : "");
  const targetID = targetPeer ? targetPeer.id : (appState.peers && appState.peers[0] ? appState.peers[0].id : "");

  if (!targetIP && !targetID) {
    showToast("No active peer connected to share with.");
    return;
  }

  const prov = (appState.ai.provider || "Gemini").toUpperCase();
  const sharedMsg = {
    id: "msg_ai_share_" + Date.now(),
    peer_id: targetID,
    peer_ip: targetIP,
    sender: "Windows Host",
    text: `[NearMitra ${prov} AI Shared Reasoning]\n\n${text}`,
    mine: true,
    at: new Date(),
    status: "Sent",
    reactions: { "🤖": 1 }
  };

  appState.messages.push(sharedMsg);
  savePersistedMessages();
  fetch("/api/chat/send", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(sharedMsg)
  });

  showToast(`AI diagnostic report shared to ${targetPeer ? targetPeer.name : 'Peer'}!`);
  switchTab('chat', true);
  setChatSubTab('peer');
}

// -----------------------------------------------------------------------------
// CHAT SUBTAB TOGGLE (Peer Chat vs Nearby AI) & NEARBY AI CHAT
// -----------------------------------------------------------------------------
function setChatSubTab(tab) {
  const btnPeer = document.getElementById("subtabPeerChat");
  const btnAI = document.getElementById("subtabNearbyAI");
  const viewPeer = document.getElementById("chatViewPeer");
  const viewAI = document.getElementById("chatViewAI");

  if (tab === 'ai') {
    if (btnPeer) btnPeer.classList.remove("active");
    if (btnAI) btnAI.classList.add("active");
    if (viewPeer) viewPeer.style.display = "none";
    if (viewAI) viewAI.style.display = "flex";
    updateNearbyAIChat();
  } else {
    if (btnPeer) btnPeer.classList.add("active");
    if (btnAI) btnAI.classList.remove("active");
    if (viewPeer) viewPeer.style.display = "flex";
    if (viewAI) viewAI.style.display = "none";
  }
}

// -----------------------------------------------------------------------------
// AI FLEET & NEURAL STUDIO CONTROLLER
// -----------------------------------------------------------------------------

const AI_PRESET_PROMPTS = [
  "🌾 Provide a comprehensive diagnostic and organic remedy for yellow/brown leaf rust in Wheat (Triticum aestivum), including bio-fungicide dosages and watering precautions.",
  "💧 Calculate optimal smart irrigation scheduling and water requirement for 1 acre of sandy loam soil with current soil moisture at 24% and temperature at 32°C.",
  "📊 Analyze current mandi price trends and market forecast for Wheat (HD-3086) and Mustard across North Indian mandis with MSP comparison and best selling week.",
  "🧪 Provide customized NPK fertilizer calculation, bio-fertilizer recommendations (Azotobacter & PSB), and zinc sulfate deficiency remedies for rabi crops."
];

const AI_MODEL_PRESETS = {
  groq: [
    "llama-3.3-70b-versatile",
    "deepseek-r1-distill-llama-70b",
    "llama-3.1-8b-instant",
    "llama-3.2-11b-vision-preview",
    "mixtral-8x7b-32768",
    "gemma2-9b-it",
    "qwen-qwq-32b",
    "whisper-large-v3"
  ],
  openai: [
    "gpt-4o",
    "gpt-4o-mini",
    "o1",
    "o1-mini",
    "o3-mini",
    "gpt-4-turbo",
    "gpt-3.5-turbo"
  ],
  gemini: [
    "gemini-2.0-flash",
    "gemini-1.5-pro",
    "gemini-1.5-flash",
    "gemini-2.0-flash-thinking-exp-01-21"
  ],
  ollama: [
    "qwen2.5:latest",
    "deepseek-r1:latest",
    "llama3.2:latest",
    "mistral:latest"
  ]
};

let aiChatHistory = [];
let quickModalActiveProvider = "groq";

function updateAIChatHeader() {
  const prov = (appState.ai.provider || "groq").toLowerCase();
  const mod = appState.ai.model || getDefaultModelForProvider(prov);

  // Update pills in reasoning bar
  ['groq', 'openai', 'gemini', 'ollama'].forEach(p => {
    const pill = document.getElementById(`btnModel${p.charAt(0).toUpperCase() + p.slice(1)}`);
    if (pill) pill.classList.toggle("active", prov === p);
  });

  // Update active model input and datalist
  const customInput = document.getElementById("aiActiveModelCustomInput");
  if (customInput && document.activeElement !== customInput) {
    customInput.value = mod;
  }
  populateActiveModelDatalist(prov);

  // Update reasoning output badge
  const rBadge = document.getElementById("aiModelBadge");
  if (rBadge) rBadge.innerText = `${prov.toUpperCase()} • ${mod} Active`;

  // Update Key indicator dot and label
  updateAIKeyStatusBadge();
}

function getDefaultModelForProvider(prov) {
  if (prov === "groq") return "llama-3.3-70b-versatile";
  if (prov === "openai") return "gpt-4o";
  if (prov === "gemini") return "gemini-2.0-flash";
  if (prov === "ollama") return "qwen2.5:latest";
  return "llama-3.3-70b-versatile";
}

function populateActiveModelDatalist(prov) {
  const dl = document.getElementById("activeModelDatalist");
  if (!dl) return;
  const list = AI_MODEL_PRESETS[prov] || [];
  dl.innerHTML = list.map(m => `<option value="${escapeHTML(m)}">`).join("");
}

async function setAIModel(provider, specificModel) {
  appState.ai.provider = provider;
  const modelName = specificModel || appState.ai.model || getDefaultModelForProvider(provider);
  appState.ai.model = modelName;

  updateAIChatHeader();

  try {
    const res = await requestSettingsSave("/api/ai/set-model", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ provider, model: modelName })
    });
    if (!res) return;
    showToast(`🚀 Active Engine: ${provider.toUpperCase()} (${modelName})`);
  } catch (e) { }

  updateAIKeyStatusBadge();
}

async function onManualModelInputChanged(modelVal) {
  const clean = (modelVal || "").trim();
  if (!clean) return;
  const prov = appState.ai.provider || "groq";
  appState.ai.model = clean;

  const rBadge = document.getElementById("aiModelBadge");
  if (rBadge) rBadge.innerText = `${prov.toUpperCase()} • ${clean} Active`;

  try {
    const res = await requestSettingsSave("/api/ai/set-model", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ provider: prov, model: clean })
    });
    if (!res) return;
    showToast(`[AI] Model updated to "${clean}"`);
  } catch (e) { }
}

async function updateAIKeyStatusBadge() {
  const prov = (appState.ai.provider || "groq").toLowerCase();
  const dot = document.getElementById("keyStatusDot");
  const txt = document.getElementById("keyStatusText");
  const banner = document.getElementById("aiInlineKeyBanner");
  const bannerTitle = document.getElementById("inlineKeyProvTitle");
  const bannerHelp = document.getElementById("inlineKeyHelpLink");

  try {
    const res = await fetch("/api/ai/get-config");
    if (!res.ok) return;
    const data = await res.json();

    let isConfigured = false;
    let helpUrl = "https://console.groq.com/keys";

    if (prov === "groq") {
      isConfigured = data.groq_set;
      helpUrl = "https://console.groq.com/keys";
    } else if (prov === "openai") {
      isConfigured = data.openai_set;
      helpUrl = "https://platform.openai.com/api-keys";
    } else if (prov === "gemini") {
      isConfigured = data.gemini_set;
      helpUrl = "https://aistudio.google.com/app/apikey";
    } else if (prov === "ollama") {
      isConfigured = true;
    }

    if (dot && txt) {
      if (isConfigured) {
        dot.className = "key-status-dot active";
        txt.innerText = `${prov.toUpperCase()} Key Active`;
      } else {
        dot.className = "key-status-dot warning";
        txt.innerText = `${prov.toUpperCase()} Key Missing (Click to Add)`;
      }
    }

    // Toggle inline banner
    if (banner) {
      if (!isConfigured && prov !== 'ollama') {
        banner.style.display = "block";
        if (bannerTitle) bannerTitle.innerText = `${prov.toUpperCase()} API Key Required`;
        if (bannerHelp) bannerHelp.href = helpUrl;
      } else {
        banner.style.display = "none";
      }
    }

  } catch (e) { }
}

// -----------------------------------------------------------------------------
// QUICK API KEY MODAL
// -----------------------------------------------------------------------------
function openQuickApiKeyModal() {
  const modal = document.getElementById("quickApiKeyModal");
  if (!modal) return;
  const currentProv = appState.ai.provider || "groq";
  setQuickModalProvider(currentProv);
  modal.style.display = "flex";
}

function closeQuickApiKeyModal() {
  const modal = document.getElementById("quickApiKeyModal");
  if (modal) modal.style.display = "none";
}

function setQuickModalProvider(prov) {
  quickModalActiveProvider = prov;
  ['groq', 'openai', 'gemini', 'ollama'].forEach(p => {
    const btn = document.getElementById(`modalProvBtn${p.charAt(0).toUpperCase() + p.slice(1)}`);
    if (btn) btn.classList.toggle("active", p === prov);
  });

  const label = document.getElementById("quickModalKeyLabel");
  const link = document.getElementById("quickModalHelpLink");
  const modelInput = document.getElementById("quickModalModelInput");
  const keyRow = document.getElementById("quickModalKeyRow");

  const helpMap = {
    groq: { name: "Groq API Key", url: "https://console.groq.com/keys", model: "llama-3.3-70b-versatile" },
    openai: { name: "OpenAI API Key", url: "https://platform.openai.com/api-keys", model: "gpt-4o" },
    gemini: { name: "Gemini API Key", url: "https://aistudio.google.com/app/apikey", model: "gemini-2.0-flash" },
    ollama: { name: "Ollama URL & Model", url: "#", model: "qwen2.5:latest" }
  };

  const item = helpMap[prov] || helpMap.groq;
  if (label) label.innerText = item.name;
  if (link) {
    link.href = item.url;
    link.style.display = (prov === 'ollama') ? 'none' : 'inline';
  }
  if (modelInput) {
    modelInput.value = (prov === (appState.ai.provider || "groq") && appState.ai.model) ? appState.ai.model : item.model;
  }
  if (keyRow) {
    keyRow.style.display = (prov === 'ollama') ? 'none' : 'block';
  }
}

async function saveQuickApiKeyModal() {
  const prov = quickModalActiveProvider || "groq";
  const keyInput = document.getElementById("quickModalApiKeyInput");
  const modelInput = document.getElementById("quickModalModelInput");
  const statusMsg = document.getElementById("quickModalStatusMsg");

  const keyVal = keyInput ? keyInput.value.trim() : "";
  const modelVal = modelInput ? modelInput.value.trim() : getDefaultModelForProvider(prov);

  const payload = {
    provider: prov
  };

  if (prov === "groq") {
    if (keyVal) payload.groq_api_key = keyVal;
    payload.groq_model = modelVal;
  } else if (prov === "openai") {
    if (keyVal) payload.openai_api_key = keyVal;
    payload.openai_model = modelVal;
  } else if (prov === "gemini") {
    if (keyVal) payload.gemini_api_key = keyVal;
    payload.gemini_model = modelVal;
  } else if (prov === "ollama") {
    payload.ollama_model = modelVal;
  }

  if (statusMsg) {
    statusMsg.style.color = "#F59E0B";
    statusMsg.innerText = "Applying credentials & testing engine...";
  }

  try {
    const res = await requestSettingsSave("/api/ai/set-config", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });

    if (res) {
      appState.ai.provider = prov;
      appState.ai.model = modelVal;
      updateAIChatHeader();
      showToast(`[Success] ${prov.toUpperCase()} credentials & model saved`);
      closeQuickApiKeyModal();
      if (keyInput) keyInput.value = "";
    } else {
      if (statusMsg) {
        statusMsg.style.color = "#EF4444";
        statusMsg.innerText = "Failed to save configuration.";
      }
    }
  } catch (err) {
    if (statusMsg) {
      statusMsg.style.color = "#EF4444";
      statusMsg.innerText = "Error: " + err.message;
    }
  }
}

async function saveInlineApiKey() {
  const prov = (appState.ai.provider || "groq").toLowerCase();
  const input = document.getElementById("inlineKeyInput");
  const keyVal = input ? input.value.trim() : "";
  if (!keyVal) {
    showToast("Please paste your API key.");
    return;
  }

  const payload = { provider: prov };
  if (prov === "groq") payload.groq_api_key = keyVal;
  else if (prov === "openai") payload.openai_api_key = keyVal;
  else if (prov === "gemini") payload.gemini_api_key = keyVal;

  try {
    const res = await requestSettingsSave("/api/ai/set-config", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    if (!res) return;
    if (input) input.value = "";
    showToast(`[Success] ${prov.toUpperCase()} API key saved successfully`);
    updateAIKeyStatusBadge();
  } catch (e) {
    showToast("Failed to save API key.");
  }
}

// -----------------------------------------------------------------------------
// CHAT STUDIO CONVERSATION & REASONING PIPELINE
// -----------------------------------------------------------------------------
function handleAIInputKeyDown(e) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault();
    queryCustomAI();
  }
}

function runAIPreset(index) {
  const prompt = AI_PRESET_PROMPTS[index] || AI_PRESET_PROMPTS[0];
  sendReasoningQuery(prompt);
}

function queryCustomAI() {
  const input = document.getElementById("aiCustomInput");
  const text = (input ? input.value : "").trim();
  if (!text) return;
  if (input) {
    input.value = "";
    input.style.height = "auto";
  }
  sendReasoningQuery(text);
}

async function sendReasoningQuery(promptText) {
  if (!promptText || !promptText.trim()) return;

  const stream = document.getElementById("aiReasoningChatStream");
  const welcome = document.getElementById("aiWelcomeBox");
  const typingBar = document.getElementById("aiReasoningTypingBar");
  const typingLbl = document.getElementById("aiReasoningTypingLabel");
  const prov = (appState.ai.provider || "groq").toUpperCase();
  const mod = appState.ai.model || getDefaultModelForProvider(prov.toLowerCase());

  if (welcome) welcome.style.display = "none";

  // Append User Message Bubble
  const userMsgId = "ai_msg_user_" + Date.now();
  const userHtml = `
    <div class="msg-row outgoing" id="${userMsgId}">
      <div class="msg-bubble-wrap" style="max-width: 80%;">
        <div class="msg-bubble ai-user-bubble">
          <div class="msg-text">${escapeHTML(promptText)}</div>
          <div class="msg-meta" style="margin-top: 4px; font-size: 10.5px; opacity: 0.8; text-align: right;">
            <span>${formatTime(new Date())}</span>
          </div>
        </div>
      </div>
    </div>
  `;
  if (stream) {
    stream.insertAdjacentHTML("beforeend", userHtml);
    stream.scrollTop = stream.scrollHeight;
  }

  // Show Typing Bar
  if (typingBar) typingBar.style.display = "flex";
  if (typingLbl) typingLbl.innerText = `${prov} (${mod}) is reasoning...`;

  const startTime = Date.now();

  try {
    const res = await fetch("/api/ai/query", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prompt: promptText })
    });
    const data = await res.json();
    const elapsedMs = Date.now() - startTime;
    const aiResponseText = data.response || "No response received.";

    if (typingBar) typingBar.style.display = "none";

    const aiMsgId = "ai_msg_bot_" + Date.now();
    const words = aiResponseText.split(/\s+/).length;
    const tokSec = elapsedMs > 0 ? Math.round((words * 1.3) / (elapsedMs / 1000)) : 120;

    const botHtml = `
      <div class="msg-row incoming ai-bot-row" id="${aiMsgId}">
        <div class="msg-bubble-wrap" style="max-width: 90%;">
          <div class="msg-bubble ai-response-bubble">
            <div class="ai-msg-header">
              <span class="ai-bot-badge">
                <i class="fa fa-sparkles"></i> ${escapeHTML(prov)} Neural Output
                <span style="font-size: 10.5px; color: var(--text-muted); font-weight: normal; margin-left: 6px;">(${escapeHTML(String(mod))})</span>
              </span>
              <div class="ai-msg-actions">
                <button class="btn-ai-action" onclick="copyAIText('${aiMsgId}')" title="Copy Text">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:11px;height:11px;"><rect width="14" height="14" x="8" y="8" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>
                  <span>Copy</span>
                </button>
                <button class="btn-ai-action" onclick="speakAIText('${aiMsgId}')" title="Read Aloud (TTS Voice)">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:11px;height:11px;"><polygon points="11 5 6 9 2 9 2 15 6 15 11 19 11 5"/><path d="M15.54 8.46a5 5 0 0 1 0 7.07"/></svg>
                  <span>Speak</span>
                </button>
                <button class="btn-ai-action" onclick="shareAITextToPeer('${aiMsgId}')" title="Share with Active Peer">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:11px;height:11px;"><path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/><polyline points="16 6 12 2 8 6"/><line x1="12" x2="12" y1="2" y2="15"/></svg>
                  <span>Share</span>
                </button>
              </div>
            </div>
            <div class="msg-text ai-markdown-text" id="text_${aiMsgId}">${formatMarkdown(aiResponseText)}</div>
            <div class="msg-meta" style="display: flex; justify-content: space-between; align-items: center; margin-top: 8px; font-size: 10.5px; color: var(--text-muted); border-top: 1px solid rgba(255,255,255,0.04); padding-top: 4px;">
              <span>${elapsedMs}ms latency • ~${tokSec} tok/sec</span>
              <span>${formatTime(new Date())}</span>
            </div>
          </div>
        </div>
      </div>
    `;

    if (stream) {
      stream.insertAdjacentHTML("beforeend", botHtml);
      stream.scrollTop = stream.scrollHeight;
    }

    // Check if error mentioned missing key
    if (aiResponseText.toLowerCase().includes("not configured") || aiResponseText.toLowerCase().includes("please configure")) {
      updateAIKeyStatusBadge();
    }

  } catch (err) {
    if (typingBar) typingBar.style.display = "none";
    showToast("Error querying Nearby AI: " + err.message);
  }
}

function clearAIChatHistory() {
  const stream = document.getElementById("aiReasoningChatStream");
  if (stream) {
    stream.innerHTML = `
      <div class="ai-welcome-box" id="aiWelcomeBox">
        <div class="ai-welcome-icon">🧠</div>
        <h3 style="font-size: 16px; font-weight: 700; color: var(--text-title); margin-bottom: 6px;">NearMitra Neural Studio Ready</h3>
        <p style="font-size: 13px; color: var(--text-muted); max-width: 550px; line-height: 1.5; margin: 0 auto 14px auto;">
          Chat history cleared. Ask any new agricultural, network, or logistics query below.
        </p>
      </div>
    `;
  }
  showToast("Chat history cleared.");
}

function exportAIChatLog() {
  const stream = document.getElementById("aiReasoningChatStream");
  if (!stream) return;
  const text = stream.innerText;
  const blob = new Blob([text], { type: "text/plain;charset=utf-8" });
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = `NearMitra_AI_Conversation_${Date.now()}.txt`;
  a.click();
  showToast("Conversation log exported.");
}

function speakAIText(msgId) {
  const el = document.getElementById("text_" + msgId);
  if (!el) return;
  const text = el.innerText || el.textContent;
  if ('speechSynthesis' in window) {
    window.speechSynthesis.cancel();
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.rate = 1.0;
    utterance.pitch = 1.0;
    window.speechSynthesis.speak(utterance);
    showToast("[TTS] Reading response aloud...");
  } else {
    showToast("Speech synthesis not supported in this environment.");
  }
}

function toggleSpeechRecognition() {
  const SpeechRecognition = window.SpeechRecognition || window.webkitSpeechRecognition;
  if (!SpeechRecognition) {
    showToast("Speech dictation not supported in browser.");
    return;
  }

  const btn = document.getElementById("btnVoiceInput");
  const recog = new SpeechRecognition();
  recog.lang = 'en-IN';
  recog.interimResults = false;

  showToast("[Voice] Listening... Speak your query now");
  if (btn) btn.style.color = "#EF4444";

  recog.onresult = (e) => {
    const transcript = e.results[0][0].transcript;
    const input = document.getElementById("aiCustomInput");
    if (input) input.value = transcript;
    if (btn) btn.style.color = "";
    showToast(`[Voice] Recognized: "${transcript}"`);
  };

  recog.onerror = () => {
    if (btn) btn.style.color = "";
    showToast("Voice input stopped.");
  };

  recog.start();
}

function copyAIText(msgId) {
  const el = document.getElementById("text_" + msgId);
  if (el) {
    navigator.clipboard.writeText(el.innerText || el.textContent);
    showToast("[AI] Response copied to clipboard");
  }
}

function shareAITextToPeer(msgId) {
  const el = document.getElementById("text_" + msgId);
  if (!el) return;
  const text = el.innerText || el.textContent;
  const targetPeer = appState.activePeer;
  const targetIP = targetPeer ? targetPeer.ip : (appState.peers && appState.peers[0] ? appState.peers[0].ip : "");
  const targetID = targetPeer ? targetPeer.id : (appState.peers && appState.peers[0] ? appState.peers[0].id : "");

  if (!targetIP && !targetID) {
    showToast("No active peer connected to share with.");
    return;
  }

  const prov = (appState.ai.provider || "Gemini").toUpperCase();
  const sharedMsg = {
    id: "msg_ai_share_" + Date.now(),
    peer_id: targetID,
    peer_ip: targetIP,
    sender: "Windows Host",
    text: `[NearMitra ${prov} AI Shared Output]\n\n${text}`,
    mine: true,
    at: new Date(),
    status: "Sent",
    reactions: { "🤖": 1 }
  };

  appState.messages.push(sharedMsg);
  savePersistedMessages();
  fetch("/api/chat/send", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(sharedMsg)
  });

  showToast(`Shared AI response to ${targetPeer ? targetPeer.name : 'Peer'}!`);
}

function formatMarkdown(text) {
  if (!text) return "";
  let out = escapeHTML(text);
  // Code block with syntax styling
  out = out.replace(/```([a-z]*)\n([\s\S]*?)```/g, '<pre class="code-block"><code>$2</code></pre>');
  // Bold
  out = out.replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>');
  // Italic
  out = out.replace(/\*(.*?)\*/g, '<em>$1</em>');
  // Inline code
  out = out.replace(/`([^`]+)`/g, '<code class="inline-code">$1</code>');
  // Bullet items
  out = out.replace(/^\s*[-•]\s+(.*)$/gm, '<li class="ai-bullet">$1</li>');
  // Numbered list
  out = out.replace(/^\s*(\d+)\.\s+(.*)$/gm, '<li><strong>$1.</strong> $2</li>');
  // Line breaks
  out = out.replace(/\n/g, '<br>');
  return out;
}

// -----------------------------------------------------------------------------
// AI FLEET HUB: 3 SUBVIEWS & CONFIGURATION CONTROLLER
// -----------------------------------------------------------------------------
function switchAIFleetView(view) {
  const reasoningView = document.getElementById("aiReasoningView");
  const configView = document.getElementById("aiConfigView");
  const analyticsView = document.getElementById("aiAnalyticsView");

  const pillReasoning = document.getElementById("pillAIReasoning");
  const pillConfig = document.getElementById("pillAIConfig");
  const pillAnalytics = document.getElementById("pillAIAnalytics");

  if (reasoningView) reasoningView.style.display = view === 'reasoning' ? 'flex' : 'none';
  if (configView) configView.style.display = view === 'config' ? 'flex' : 'none';
  if (analyticsView) analyticsView.style.display = view === 'analytics' ? 'flex' : 'none';

  if (pillReasoning) pillReasoning.classList.toggle("active", view === 'reasoning');
  if (pillConfig) pillConfig.classList.toggle("active", view === 'config');
  if (pillAnalytics) pillAnalytics.classList.toggle("active", view === 'analytics');

  if (view === 'config') {
    loadAIConfig();
  } else if (view === 'analytics') {
    loadAIAnalytics();
  } else if (view === 'reasoning') {
    updateAIChatHeader();
  }
}

function selectConfigProvider(prov) {
  ['gemini', 'openai', 'groq', 'ollama'].forEach(p => {
    const card = document.getElementById(`cardProv${p.charAt(0).toUpperCase() + p.slice(1)}`);
    const radio = document.getElementById(`radioProv${p.charAt(0).toUpperCase() + p.slice(1)}`);
    const formSection = document.getElementById(`formSection${p.charAt(0).toUpperCase() + p.slice(1)}`);
    const isCur = p === prov;

    if (card) card.classList.toggle("active", isCur);
    if (radio) radio.checked = isCur;
    if (formSection) formSection.style.display = isCur ? "block" : "none";
  });

  const titles = {
    gemini: "Google Gemini Configuration",
    openai: "OpenAI ChatGPT Configuration",
    groq: "Groq Cloud Fast Inference Configuration",
    ollama: "Ollama Local AI Configuration"
  };
  const titleEl = document.getElementById("activeProvFormTitle");
  if (titleEl) titleEl.innerText = titles[prov] || "AI Configuration";
}

function onConfigGroqPresetChanged(val) {
  const customEl = document.getElementById("cfgGroqModelCustom");
  if (customEl && val !== "custom") customEl.value = val;
}

function onConfigOpenAIPresetChanged(val) {
  const customEl = document.getElementById("cfgOpenAIModelCustom");
  if (customEl && val !== "custom") customEl.value = val;
}

function onConfigGeminiPresetChanged(val) {
  const customEl = document.getElementById("cfgGeminiModelCustom");
  if (customEl && val !== "custom") customEl.value = val;
}

function togglePasswordVisibility(inputId, btn) {
  const input = document.getElementById(inputId);
  if (!input) return;
  if (input.type === "password") {
    input.type = "text";
    btn.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px;"><rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>';
  } else {
    input.type = "password";
    btn.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="width:14px;height:14px;"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>';
  }
}

async function loadAIConfig() {
  try {
    const res = await fetch("/api/ai/get-config");
    if (!res.ok) return;
    const data = await res.json();

    const prov = data.provider || "groq";
    selectConfigProvider(prov);

    // Groq
    if (data.groq_model) {
      if (document.getElementById("cfgGroqModel")) document.getElementById("cfgGroqModel").value = data.groq_model;
      if (document.getElementById("cfgGroqModelCustom")) document.getElementById("cfgGroqModelCustom").value = data.groq_model;
    }
    if (data.groq_key && document.getElementById("cfgGroqKey")) {
      document.getElementById("cfgGroqKey").placeholder = data.groq_key;
    }
    const bgGroq = document.getElementById("badgeGroqStatus");
    if (bgGroq) {
      bgGroq.className = data.groq_set ? "badge badge-emerald" : "badge badge-slate";
      bgGroq.innerText = data.groq_set ? "Configured" : "No Key";
    }

    // OpenAI
    if (data.openai_model) {
      if (document.getElementById("cfgOpenAIModel")) document.getElementById("cfgOpenAIModel").value = data.openai_model;
      if (document.getElementById("cfgOpenAIModelCustom")) document.getElementById("cfgOpenAIModelCustom").value = data.openai_model;
    }
    if (data.openai_key && document.getElementById("cfgOpenAIKey")) {
      document.getElementById("cfgOpenAIKey").placeholder = data.openai_key;
    }
    const bgOai = document.getElementById("badgeOpenAIStatus");
    if (bgOai) {
      bgOai.className = data.openai_set ? "badge badge-emerald" : "badge badge-slate";
      bgOai.innerText = data.openai_set ? "Configured" : "No Key";
    }

    // Gemini
    if (data.gemini_model) {
      if (document.getElementById("cfgGeminiModel")) document.getElementById("cfgGeminiModel").value = data.gemini_model;
      if (document.getElementById("cfgGeminiModelCustom")) document.getElementById("cfgGeminiModelCustom").value = data.gemini_model;
    }
    if (data.gemini_key && document.getElementById("cfgGeminiKey")) {
      document.getElementById("cfgGeminiKey").placeholder = data.gemini_key;
    }
    const bgGem = document.getElementById("badgeGeminiStatus");
    if (bgGem) {
      bgGem.className = data.gemini_set ? "badge badge-emerald" : "badge badge-slate";
      bgGem.innerText = data.gemini_set ? "Configured" : "No Key";
    }

    // Ollama
    if (data.ollama_url && document.getElementById("cfgOllamaURL")) {
      document.getElementById("cfgOllamaURL").value = data.ollama_url;
    }
    if (data.ollama_model && document.getElementById("cfgOllamaModel")) {
      document.getElementById("cfgOllamaModel").value = data.ollama_model;
    }
    const bgOllama = document.getElementById("badgeOllamaStatus");
    if (bgOllama) {
      bgOllama.className = data.ollama_active ? "badge badge-emerald" : "badge badge-slate";
      bgOllama.innerText = data.ollama_active ? "Active" : "Offline";
    }

    // Common
    if (data.temperature && document.getElementById("cfgTemperature")) {
      document.getElementById("cfgTemperature").value = data.temperature;
      document.getElementById("tempLabel").innerText = data.temperature;
    }
    if (data.system_prompt && document.getElementById("cfgSystemPrompt")) {
      document.getElementById("cfgSystemPrompt").value = data.system_prompt;
    }
  } catch (err) {
    console.error("loadAIConfig error:", err);
  }
}

async function saveAIConfig() {
  const selectedRadio = document.querySelector('input[name="aiProviderRadio"]:checked');
  const provider = selectedRadio ? selectedRadio.value : "groq";

  const geminiKey = (document.getElementById("cfgGeminiKey").value || "").trim();
  const geminiModel = (document.getElementById("cfgGeminiModelCustom")?.value || document.getElementById("cfgGeminiModel")?.value || "gemini-2.0-flash").trim();

  const openAIKey = (document.getElementById("cfgOpenAIKey").value || "").trim();
  const openAIModel = (document.getElementById("cfgOpenAIModelCustom")?.value || document.getElementById("cfgOpenAIModel")?.value || "gpt-4o").trim();

  const groqKey = (document.getElementById("cfgGroqKey").value || "").trim();
  const groqModel = (document.getElementById("cfgGroqModelCustom")?.value || document.getElementById("cfgGroqModel")?.value || "llama-3.3-70b-versatile").trim();

  const ollamaURL = (document.getElementById("cfgOllamaURL").value || "").trim();
  const ollamaModel = (document.getElementById("cfgOllamaModel").value || "").trim();

  const temp = parseFloat(document.getElementById("cfgTemperature").value) || 0.7;
  const sysPrompt = (document.getElementById("cfgSystemPrompt").value || "").trim();

  const payload = {
    provider: provider,
    gemini_model: geminiModel,
    openai_model: openAIModel,
    groq_model: groqModel,
    ollama_url: ollamaURL,
    ollama_model: ollamaModel,
    temperature: temp,
    system_prompt: sysPrompt
  };

  if (geminiKey) payload.gemini_api_key = geminiKey;
  if (openAIKey) payload.openai_api_key = openAIKey;
  if (groqKey) payload.groq_api_key = groqKey;

  const msgEl = document.getElementById("aiSaveMsg");
  if (msgEl) {
    msgEl.style.color = "#10B981";
    msgEl.innerText = "Saving settings...";
  }

  try {
    const res = await requestSettingsSave("/api/ai/set-config", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    });
    if (res) {
      if (msgEl) msgEl.innerText = "✓ Settings saved & engine reloaded!";
      appState.ai.provider = provider;
      if (provider === "groq") appState.ai.model = groqModel;
      else if (provider === "openai") appState.ai.model = openAIModel;
      else if (provider === "gemini") appState.ai.model = geminiModel;
      else if (provider === "ollama") appState.ai.model = ollamaModel;

      showToast(`AI Configuration saved for ${provider.toUpperCase()}!`);
      loadAIConfig();
      updateAIChatHeader();
      setTimeout(() => { if (msgEl) msgEl.innerText = ""; }, 4000);
    } else {
      if (msgEl) {
        msgEl.style.color = "#EF4444";
        msgEl.innerText = "Failed to save.";
      }
    }
  } catch (err) {
    if (msgEl) {
      msgEl.style.color = "#EF4444";
      msgEl.innerText = "Error: " + err.message;
    }
  }
}

async function checkLocalOllama() {
  const button = document.getElementById('checkLocalOllamaButton');
  const output = document.getElementById('localOllamaObservation');
  if (button) button.disabled = true;
  if (output) output.textContent = 'Checking saved local Ollama settings…';
  try {
    const response = await fetch('/api/ai/get-config?check_local_ollama=1');
    if (!response.ok) throw new Error('The local availability check failed.');
    const data = await response.json(), observation = data.local_ollama_capability;
    if (!observation) throw new Error('No availability observation was returned.');
    if (output) output.textContent = `${observation.status} • ${observation.model || 'No model selected'} • ${observation.reason} Checked ${new Date(observation.observed_at).toLocaleTimeString()}.`;
  } catch (error) {
    if (output) output.textContent = 'Unknown: ' + error.message;
  } finally {
    if (button) button.disabled = false;
  }
}

async function testAIConnection() {
  const msgEl = document.getElementById("aiSaveMsg");
  if (msgEl) {
    msgEl.style.color = "#F59E0B";
    msgEl.innerText = "Testing live connection...";
  }
  showToast("Testing AI provider connection with ping query...");
  try {
    const res = await fetch("/api/ai/query", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prompt: "Respond with exactly 'NearMitra AI Connection Verified OK'." })
    });
    const data = await res.json();
    if (data.response && !data.response.toLowerCase().includes("error") && !data.response.toLowerCase().includes("not configured")) {
      if (msgEl) {
        msgEl.style.color = "#10B981";
        msgEl.innerText = "✓ Connection verified OK!";
      }
      showToast("Live AI Test Passed: " + data.response.substring(0, 50));
    } else {
      if (msgEl) {
        msgEl.style.color = "#EF4444";
        msgEl.innerText = "⚠️ Error: " + (data.response || "No response");
      }
      showToast("Live AI Test Warning: " + (data.response || ""));
    }
  } catch (err) {
    if (msgEl) {
      msgEl.style.color = "#EF4444";
      msgEl.innerText = "Failed to reach AI service: " + err.message;
    }
  }
}

async function toggleShareAI(checked) {
  try {
    const res = await requestSettingsSave("/api/ai/share-toggle", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ enabled: checked })
    });
    if (!res) return;
    const data = await res.json();
    appState.ai.shareAI = checked;
    nearbyAISharing=null;if(nearbyAIKey())loadSelectedAISharing();
    updateAIChatHeader();
    showToast(data.share_ai ? "Host AI Compute shared with P2P Mesh Nodes" : "Host AI Compute sharing disabled");
  } catch (e) {
    showToast("Error updating AI share setting.");
  }
}

async function loadAIAnalytics() {
  try {
    const res = await fetch("/api/ai/analytics");
    if (res.ok) {
      const data = await res.json();

      const gpuEl = document.getElementById("aiGpuLabel");
      if (gpuEl) gpuEl.innerText = data.gpu || "GPU metadata unavailable";

      const cpuEl = document.getElementById("aiCpuLabel");
      if (cpuEl) cpuEl.innerText = data.cpu || "CPU model metadata unavailable";

      const ramEl = document.getElementById("aiRamLabel");
      if (ramEl) {
        ramEl.innerText = data.ram || "Memory metadata unavailable";
        const pct = data.ram_used_pct || 0;
        ramEl.style.color = data.ram_total_gb > 0
          ? (pct > 85 ? "#EF4444" : pct > 60 ? "#F59E0B" : "#10B981")
          : "var(--text-muted)";
      }

      const speedEl = document.getElementById("aiSpeedLabel");
      if (speedEl) {
        speedEl.innerText = data.speed || "Ollama model metadata unavailable; readiness unknown";
        speedEl.style.color = "var(--text-muted)";
      }

      const modelsEl = document.getElementById("aiOllamaModels");
      if (modelsEl) {
        if (data.ollama_models && data.ollama_models.length > 0) {
          modelsEl.innerText = data.ollama_models.join(", ");
        } else {
          modelsEl.innerText = "No model metadata available; loaded state unknown";
          modelsEl.style.color = "var(--text-muted)";
        }
      }

      const promptsEl = document.getElementById("aiPromptsLabel");
      if (promptsEl) promptsEl.innerText = `${data.prompts_served || 0} Requests`;

      const chk = document.getElementById("chkShareAI");
      if (chk) chk.checked = !!data.share_enabled;
      appState.ai.shareAI = !!data.share_enabled;
      updateAIChatHeader();

      renderAIPeersTable(data.peers || []);
    }
  } catch (e) {
    console.error("AI Analytics load error:", e);
  }
}

function renderAIPeersTable(peers) {
  const tbody = document.getElementById("aiPeersTableBody");
  if (!tbody) return;

  if (peers.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="5" style="text-align: center; color: var(--text-muted); padding: 24px;">
          No mesh peers currently connected.
        </td>
      </tr>
    `;
    return;
  }

  const actions = [];
  tbody.innerHTML = peers.map(p => {
    const isAllowed = p.allowed;
    // Keep the exact rendered target/action as data, never executable markup.
    // String conversion preserves the previous template's target semantics.
    const peerId = String(p.id || p.ip);
    actions.push(() => togglePeerAIPermission(peerId, !isAllowed));
    return `
      <tr>
        <td style="font-weight: 600; color: var(--text-title);">${escapeHTML(p.name)}</td>
        <td><code style="background:rgba(255,255,255,0.06); padding:2px 6px; border-radius:4px; color:var(--accent-blue);">${escapeHTML(p.ip)}</code></td>
        <td style="color: var(--text-muted); font-size: 11.5px;">${escapeHTML(p.last_active || 'Just now')}</td>
        <td>
          <span class="badge ${isAllowed ? 'badge-emerald' : 'badge-danger'}">
            ${isAllowed ? 'Allowed' : 'Revoked'}
          </span>
        </td>
        <td>
          <button class="btn btn-sm ${isAllowed ? 'btn-secondary' : 'btn-primary'}" data-ai-peer-permission>
            ${isAllowed ? 'Revoke' : 'Allow'}
          </button>
        </td>
      </tr>
    `;
  }).join("");
  tbody.querySelectorAll('button[data-ai-peer-permission]').forEach((button, index) => {
    button.onclick = actions[index];
  });
}

async function togglePeerAIPermission(peerId, allow) {
  try {
    const res = await requestSettingsSave("/api/ai/peer-permission", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ peer_id: peerId, allow: allow })
    });
    if (!res) return;
    const data = await res.json();
    nearbyAISharing=null;
    if(nearbyAIKey())loadSelectedAISharing();
    showToast(`AI Access ${allow ? 'Granted' : 'Revoked'} for peer`);
    loadAIAnalytics();
  } catch (e) {
    showToast("Error updating peer AI permission.");
  }
}

// -----------------------------------------------------------------------------
// IOT & WINDOWS HARDWARE VIRTUALIZATION HUB
// -----------------------------------------------------------------------------

let remoteSensorPollTimer = null;

// Subview Navigation Switcher (Virtual Hub / Local Bus / Agri Relays & POS)
function switchHwSubView(viewKey) {
  const vVirtual = document.getElementById("hwSubViewVirtual");
  const vLocal = document.getElementById("hwSubViewLocal");
  const vAgri = document.getElementById("hwSubViewAgri");

  if (vVirtual) vVirtual.style.display = (viewKey === "virtual") ? "grid" : "none";
  if (vLocal) vLocal.style.display = (viewKey === "local") ? "grid" : "none";
  if (vAgri) vAgri.style.display = (viewKey === "agri") ? "grid" : "none";

  const pVirtual = document.getElementById("pillHwVirtual");
  const pLocal = document.getElementById("pillHwLocal");
  const pAgri = document.getElementById("pillHwAgri");

  if (pVirtual) pVirtual.classList.toggle("active", viewKey === "virtual");
  if (pLocal) pLocal.classList.toggle("active", viewKey === "local");
  if (pAgri) pAgri.classList.toggle("active", viewKey === "agri");

  if (viewKey === "local") {
    loadHardwareDiagnostics();
  } else if (viewKey === "virtual") {
    populateHwPeerSelects();
    pollRemoteSensors();
  } else if (viewKey === "agri") {
    loadIotConfiguration();
    updateGatePassPreview();
  }
}

// ── Local Windows PnP Hardware Scanner ──
let hardwareScanPending=false;
async function scanHardwareNow() {
  if(hardwareScanPending)return;hardwareScanPending=true;
  const btn = document.getElementById("btnHwScanNow");
  if (btn) {
    btn.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" class="spin-animation" style="width:16px;height:16px;"><path d="M21.5 2v6h-6M21.34 15.57a10 10 0 1 1-.57-8.38l5.67-5.67"/></svg> <span>Scanning Hardware...</span>`;
  }
  showToast("Scanning physical Windows USB, Audio, Camera, and NFC ports...");
  try {
    const res = await fetch("/api/iot/hardware-scan?refresh=1");
    if (!res.ok) throw new Error(await res.text());
    const data=await res.json();renderHardwareDiagnostics(data);
    showToast(data.hardware?.scan_error || "Windows hardware diagnostics updated");
  } catch (e) {
    showToast("Hardware scan failed: "+e.message);callText("hwScanStatus",e.message);
  } finally {
    hardwareScanPending=false;
    if (btn) {
      btn.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M21.5 2v6h-6M21.34 15.57a10 10 0 1 1-.57-8.38l5.67-5.67"/></svg> <span>Scan Windows Hardware</span>`;
    }
  }
}

async function loadHardwareDiagnostics() {
  populateHwPeerSelects();
  try {
    const res = await fetch("/api/iot/hardware-scan");
    if (res.ok) {
      const data = await res.json();
      renderHardwareDiagnostics(data);
    }
  } catch (e) {
    callText("hwScanStatus","Hardware scan failed: "+e.message);
  }
}

function renderHardwareDiagnostics(data) {
  const hw = data.hardware || {};
  callText("hwScanStatus",hw.scan_error || "Last scanned: "+(hw.last_scanned?new Date(hw.last_scanned).toLocaleTimeString():"Not scanned"));
  const usbList = hw.usb_devices || [];
  const audioList = hw.audio_devices || [];
  const camList = hw.camera_devices || [];
  const scanList = hw.scanner_devices || [];
  const serialList = hw.serial_com_ports || [];

  for(const [id,label,ready] of [['chipNetworkStatus','Local network',hw.lan_online || hw.wifi_online],['chipBluetoothStatus','Bluetooth radio',hw.bluetooth_ble]]) {
    const chip=callElement(id);if(chip){chip.innerText=label+': '+(ready?'Detected':'Not detected');chip.className='hw-chip '+(ready?'active':'standby');}
  }
  const chipBluetooth=callElement('chipBluetoothStatus');
  if(chipBluetooth)chipBluetooth.title='Windows PnP radio presence only. This indicator does not establish RFCOMM or BLE (GATT) connectivity, usable services or permission. No device connection is started here.';
  // Update Status Chips
  const chipUsb = document.getElementById("chipUsbBus");
  if (chipUsb) {
    chipUsb.innerHTML = `<span class="status-dot-pulse"></span> USB Bus: ${usbList.length} Connected`;
  }

  const chipNfc = document.getElementById("chipNfcStatus");
  if (chipNfc) {
    if (hw.nfc_supported) {
      chipNfc.className = "hw-chip active";
      chipNfc.innerHTML = `<span class="status-dot-pulse"></span> NFC: ${escapeHTML(hw.nfc_reader_name || 'Detected')}`;
    } else {
      chipNfc.className = "hw-chip standby";
      chipNfc.innerText = "NFC: no reader detected";
    }
  }

  const chipAudio = document.getElementById("chipAudioStatus");
  if (chipAudio) {
    chipAudio.innerHTML = `<span class="status-dot-pulse"></span> Audio: ${audioList.length} Endpoints (${hw.has_builtin_speaker ? 'Speaker ✓' : 'No Spkr'}, ${hw.has_builtin_mic ? 'Mic ✓' : 'No Mic'})`;
  }

  // Badges
  const bgUsb = document.getElementById("usbDevCountBadge");
  if (bgUsb) bgUsb.innerText = `${usbList.length} Devices`;

  const bgAudio = document.getElementById("audioDevCountBadge");
  if (bgAudio) bgAudio.innerText = `${audioList.length} Endpoints`;

  const bgCam = document.getElementById("camDevCountBadge");
  if (bgCam) bgCam.innerText = `${camList.length + scanList.length} Devices`;

  const bgSerial = document.getElementById("serialDevCountBadge");
  if (bgSerial) bgSerial.innerText = `${serialList.length} Ports`;

  // Populate USB List
  const elUsb = document.getElementById("listUsbDevices");
  if (elUsb) {
    if (usbList.length === 0) {
      elUsb.innerHTML = `<div style="padding:12px; text-align:center; color:var(--text-muted); font-size:12px;">No USB devices currently detected.</div>`;
    } else {
      elUsb.innerHTML = usbList.map(d => `
        <div class="hw-device-row">
          <div>
            <div class="hw-device-name">${escapeHTML(d.name)}</div>
            <div class="hw-device-meta">${escapeHTML(d.description || d.port_or_bus)}</div>
          </div>
          <span class="badge ${d.status === 'OK' ? 'badge-emerald' : 'badge-amber'}">${escapeHTML(d.status)}</span>
        </div>
      `).join("");
    }
  }

  // Populate Audio List
  const elAudio = document.getElementById("listAudioDevices");
  if (elAudio) {
    if (audioList.length === 0) {
      elAudio.innerHTML = `<div style="padding:12px; text-align:center; color:var(--text-muted); font-size:12px;">No audio devices found. Use Wireless Phone Speaker Bridge.</div>`;
    } else {
      elAudio.innerHTML = audioList.map(d => {
        const isMic = d.category === 'audio_in' || (d.name || '').toLowerCase().includes('mic');
        return `
          <div class="hw-device-row">
            <div>
              <div class="hw-device-name">${escapeHTML(d.name)}</div>
              <div class="hw-device-meta">${escapeHTML(d.description || d.port_or_bus)}</div>
            </div>
            <span class="badge badge-emerald">${isMic ? 'Input' : 'Output'}</span>
          </div>
        `;
      }).join("");
    }
  }

  // Populate Camera & Scanner List
  const elCam = document.getElementById("listCameraDevices");
  if (elCam) {
    const combined = [...camList, ...scanList];
    if (combined.length === 0) {
      elCam.innerHTML = `
        <div style="padding:12px; text-align:center; color:var(--text-muted); font-size:12px;">
          No camera or scanner detected. Connect a device and scan again.
        </div>
      `;
    } else {
      elCam.innerHTML = combined.map(d => `
        <div class="hw-device-row">
          <div>
            <div class="hw-device-name">${escapeHTML(d.name)}</div>
            <div class="hw-device-meta">${escapeHTML(d.description)}</div>
          </div>
          <span class="badge ${d.status==='OK'?'badge-emerald':'badge-amber'}">${escapeHTML(d.status || 'Unknown')}</span>
        </div>
      `).join("");
    }
  }

  // Populate Serial COM List
  const elSerial = document.getElementById("listSerialDevices");
  if (elSerial) {
    if (serialList.length === 0) {
      elSerial.innerHTML = `
        <div style="padding:12px; text-align:center; color:var(--text-muted); font-size:12px;">
          No serial ports detected. Connect your device and scan again.
        </div>
      `;
    } else {
      elSerial.innerHTML = serialList.map(d => `
        <div class="hw-device-row">
          <div>
            <div class="hw-device-name">${escapeHTML(d.name)}</div>
            <div class="hw-device-meta">${escapeHTML(d.description)}</div>
          </div>
          <span class="badge badge-purple">Detected</span>
        </div>
      `).join("");
    }
  }
}

function populateHwPeerSelects() {
  const peers=(appState.peers || []).filter(p=>p.ip && p.is_online!==false && p.online!==false);
  for(const id of ['audioCastPeerSelect','remoteMicPeerSelect']) {
    const select=document.getElementById(id);if(!select)continue;
    const previous=select.value;
    select.innerHTML=peers.length ? peers.map(p=>`<option value="${escapeHTML(p.ip)}">${escapeHTML(p.name)} (${escapeHTML(p.ip)})</option>`).join('') : '<option value="">No Nearby devices connected</option>';
    if(peers.some(p=>p.ip===previous))select.value=previous;
    select.disabled=!peers.length;
  }
}

function onAudioSourceModeChanged() {
  if(desktopCall.session?.mode==='broadcast')showToast('Stop the current stream before changing its source.');
}
async function toggleLiveAudioMirror() {
  if(desktopCall.session?.mode==='broadcast')return stopLiveAudioMirror();
  if(desktopCall.session){showToast('End the current call before starting an audio stream.');return;}
  const ip=callElement('audioCastPeerSelect')?.value;
  if(!ip){showToast('Connect a Nearby phone first.');return;}
  const source=callElement('pcAudioSource');
  if(source)source.value=callElement('audioCastSourceMode')?.value || 'system';
  await startCallWithPeer(ip,'Nearby phone',false,'broadcast');
}
function stopLiveAudioMirror() {
  if(desktopCall.session?.mode==='broadcast')return desktopCall.stop(true);
}
async function toggleRemoteMicBridge() {
  if(desktopCall.session?.mode==='listen')return desktopCall.stop(true);
  if(desktopCall.session){showToast('End the current call before listening to the phone.');return;}
  const ip=callElement('remoteMicPeerSelect')?.value;
  if(!ip){showToast('Connect a Nearby phone first.');return;}
  await startCallWithPeer(ip,'Nearby phone',false,'listen');
}
function syncIotAudioState(state,session) {
  for(const [mode,badgeId,buttonId,labelId,idleLabel] of [
    ['broadcast','audioCastLiveBadge','btnStartLiveAudioMirror','btnLiveAudioLabel','Stream selected PC audio to phone'],
    ['listen','remoteMicBadge','btnToggleRemoteMic','btnRemoteMicLabel','Listen to phone microphone']]) {
    const active=state!=='ended' && session?.mode===mode;
    const badge=callElement(badgeId),button=callElement(buttonId);
    if(badge){badge.innerText=active?(state==='connected'?'Connected':state==='ringing'?'Waiting for phone to answer':'Connecting…'):'Standby';badge.className='badge '+(active && state==='connected'?'badge-emerald':'badge-slate');}
    if(button)button.className=active?'btn btn-danger':'btn btn-primary';
    callText(labelId,active?'Stop connection':idleLabel);
  }
  if(state==='ended'){
    callText('audioCastStreamStats','No active stream');callText('remoteMicLevelText','No audio');
    const bar=callElement('remoteMicLevelBar');if(bar)bar.style.width='0%';
  }
}
function toggleRemoteCamVirtual() {
  switchTab('cctv',true);setStreamerRole('remote');
  showToast('Select a Nearby device in CCTV to view its camera.');
}
let phoneSensorRequestPending=false;
async function fetchLiveGPS() {
 if(phoneSensorRequestPending)return;
 const ip=callElement('audioCastPeerSelect')?.value;
 if(!ip){showToast('Select a Nearby phone first');return;}
 phoneSensorRequestPending=true;callText('phoneSensorStatus','Waiting for phone approval…');
 try {
  const data=await iotRequest('/api/iot/sensors/trigger',{target_ip:ip});
  callText('phoneSensorStatus',data.sensors?.location_status || 'Approved sensor snapshot received');
  await pollRemoteSensors();
 }catch(error){callText('phoneSensorStatus',error.message);showToast(error.message);}
 finally{phoneSensorRequestPending=false;}
}
async function pollRemoteSensors() {
  try {
    const response=await fetch('/api/iot/sensors/poll');
    if(!response.ok)throw new Error('Could not load phone telemetry');
    const data=await response.json(),s=data.sensors || {};
    const ip=callElement('audioCastPeerSelect')?.value;
    const age=Date.now()-Date.parse(s.last_seen);
    const fresh=!!ip && s.device_ip===ip && Number.isFinite(age) && age>=0 && age<60000;
    const battery=fresh && s.battery_available && Number.isFinite(s.battery_level)?Math.max(0,Math.min(100,s.battery_level)):null;
    callText('phoneBatLevelText',battery===null?'—':battery+'%');
    callText('phoneBatBadge',battery===null?'Awaiting phone telemetry':s.is_charging?'Charging':'On battery');
    callText('phoneBatHealthText',battery===null?'No recent battery reading':s.battery_temp_c+'°C');
    const fill=callElement('phoneBatFill');if(fill)fill.style.width=(battery ?? 0)+'%';
    const gps=fresh && s.gps_locked;
    callText('gpsLockBadge',gps?'Location received':fresh?'Location unavailable':'Awaiting phone location');
    callText('gpsLatVal',gps?s.gps_latitude.toFixed(6)+'°':'—');
    callText('gpsLngVal',gps?s.gps_longitude.toFixed(6)+'°':'—');
    callText('gpsAltVal',gps?s.gps_altitude+' m':'—');
    callText('gpsLocName',gps?(s.gps_location_name || s.location_status || 'Phone location'):(fresh?s.location_status || 'Phone did not supply a location fix':'No recent location received'));
    if(fresh && s.location_status && !phoneSensorRequestPending)callText('phoneSensorStatus',s.location_status);
    const map=callElement('gpsMapLink');if(map){if(gps)map.href='https://www.google.com/maps?q='+s.gps_latitude+','+s.gps_longitude;else map.removeAttribute('href');map.setAttribute('aria-disabled',String(!gps));}
  }catch(error){showToast(error.message);}
}
async function triggerNFCRead() {
  try {
    const response=await fetch('/api/iot/nfc-read',{method:'POST'});
    if(!response.ok)throw new Error(await response.text());
    const data=await response.json();callText('nfcLastTagUID',data.tag_id);callText('nfcLastDataPreview',data.ndef_data || 'No application data returned');callText('nfcStatusBadge','Tag read');
  }catch(error){showToast(error.message);}
}

// ── Document Scanner (WIA/TWAIN & OCR) ──
async function triggerDocScan() {
  try {await callRequest('/api/iot/scan');showToast('Windows scanner opened. Choose scan settings and save the document there.');}
  catch(error){showToast('Cannot open scanner: '+error.message);}
}

function triggerDocOcr() {showToast('OCR is not connected yet. Scan and save a document using Windows first.');}

function testCameraPreview() {
  switchTab('cctv', true);
  showToast("📷 Switched to DirectShow Camera Viewfinder Diagnostic");
}

// ── 4-Channel Agricultural Relays & Smart Irrigation ──
let agriRelayStates = {};

function togglePumpRelay() {
  toggleAgriRelay(1);
}

const relayPending=new Set();
async function toggleAgriRelay(ch) {return setAgriRelay(ch,agriRelayStates[ch]!==true);}
async function setAgriRelay(ch,power) {
 if(relayPending.has(ch))return;relayPending.add(ch);
 try {
  const state=await iotRequest('/api/iot/toggle',{channel:ch,state:power});
  agriRelayStates[ch]=state.power;
  callText(ch===1?'pumpStatusText':`relay${ch}StatusText`,state.power?'[ ON ]':'[ OFF ]');
  if(ch===1){
   for(const [id,key,unit] of [['pumpVoltageText','voltage',' V'],['pumpCurrentText','current_a',' A'],['pumpFlowText','flow_rate_lpm',' L/min'],['pumpTotalWater','total_water_l',' L']])callText(id,Number.isFinite(state[key])?state[key]+unit:'—');
  }
  showToast('Relay '+ch+' confirmed '+(state.power?'ON':'OFF'));
 }catch(error){showToast(error.message);callText(ch===1?'pumpStatusText':`relay${ch}StatusText`,'[ Unknown ]');delete agriRelayStates[ch];}
 finally{relayPending.delete(ch);}
}
async function pollSensorData() {
 try {
  const data=await iotRequest('/api/iot/poll');
  callText('soilMoistVal',data.moisture_pct+'%');
  callText('soilTempVal',Number.isFinite(data.temp_c)?data.temp_c+'°C':'—');
  callText('soilHumidityVal',Number.isFinite(data.humidity_pct)?data.humidity_pct+'%':'—');
  callText('soilSensorStatus','Reading received '+new Date().toLocaleTimeString());
 }catch(error){callText('soilMoistVal','—');callText('soilTempVal','—');callText('soilHumidityVal','—');callText('soilSensorStatus',error.message);showToast(error.message);}
}
let scaleReading=null;
async function tareWeighScale() {
 try {
  const data=await iotRequest('/api/iot/scale',{action:'tare'});
  scaleReading=data.weight_kg;callText('weighScaleValue',scaleReading.toFixed(2)+' KG');
 }catch(error){scaleReading=null;callText('weighScaleValue','No reading');showToast(error.message);}
}
async function captureWeightToGatePass() {
 try {
  const data=await iotRequest('/api/iot/scale');scaleReading=data.weight_kg;
  callText('weighScaleValue',scaleReading.toFixed(2)+' KG');
  const input=callElement('gatePassWeightKg');if(input)input.value=scaleReading;
  updateGatePassPreview();
 }catch(error){scaleReading=null;callText('weighScaleValue','No reading');showToast(error.message);}
}
const iotStorageNotices={config:'',schedule:''};
function renderIotScheduleStorageNotice() {
 const parent=callElement('relayScheduleList');if(!parent)return;
 parent.querySelector?.('[data-iot-storage-notice]')?.remove();
 if(!iotStorageNotices.schedule)return;
 const notice=document.createElement('p');notice.className='hw-card-desc';
 notice.dataset.iotStorageNotice='true';notice.setAttribute('role','status');
 notice.textContent=iotStorageNotices.schedule;parent.prepend(notice);
}
function observeIotStorage(path,response) {
 const key=path==='/api/iot/config'?'config':path==='/api/iot/schedule'?'schedule':null;
 if(!key)return;
 const observed=response.headers?.get?.('X-NearMitra-IOT-Storage-Notice');
 if(observed===null || observed===undefined)return;
 const previous=iotStorageNotices[key];
 iotStorageNotices[key]=observed;
 if(key==='schedule')renderIotScheduleStorageNotice();
 else if(iotStorageNotices.config || previous)callText('iotConfigStatus',iotStorageNotices.config);
}
async function iotRequest(path,body) {
 const response=await fetch(path,body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 observeIotStorage(path,response);
 if(!response.ok)throw new Error(await response.text());return response.json();
}
async function loadIotConfiguration() {
 try {
  const cfg=await iotRequest('/api/iot/config');
  for(let ch=1;ch<=4;ch++){
   const input=callElement('iotRelayURL'+ch);if(input && document.activeElement!==input)input.value=cfg.relays?.[ch-1] || '';
   const button=callElement(ch===1?'btnPumpToggle':`btnRelay${ch}Toggle`);if(button)button.disabled=!cfg.relays?.[ch-1];
   const off=callElement("btnRelayOff"+ch);if(off)off.disabled=!cfg.relays?.[ch-1];
  }
  for(const [id,key] of [['iotSensorURL','sensor_url'],['iotNFCURL','nfc_url'],['iotScaleURL','scale_url']]){const input=callElement(id);if(input && document.activeElement!==input)input.value=cfg[key] || '';}
  callText('pumpBadgeOnline',cfg.relays?.some(Boolean)?'Configured • state requires confirmation':'No relay configured');
  await loadRelaySchedules();
 }catch(error){callText('iotConfigStatus',error.message);}
}
async function saveIotConfiguration() {
 const cfg={relays:[1,2,3,4].map(ch=>callElement('iotRelayURL'+ch)?.value.trim() || ''),sensor_url:callElement('iotSensorURL')?.value.trim() || '',nfc_url:callElement('iotNFCURL')?.value.trim() || '',scale_url:callElement('iotScaleURL')?.value.trim() || ''};
 try {await iotRequest('/api/iot/config',cfg);callText('iotConfigStatus',iotStorageNotices.config || 'Device connections saved');await loadIotConfiguration();await loadResourceWorkspace();}
 catch(error){callText('iotConfigStatus',[error.message,iotStorageNotices.config].filter(Boolean).join(' '));}
}
async function addRelaySchedule() {
 const date=callElement('relayScheduleTime')?.value;
 if(!date || !Number.isFinite(Date.parse(date))){showToast('Choose a future start time');return;}
 try {
  await iotRequest('/api/iot/schedule',{channel:Number(callElement('relayScheduleChannel').value),at:new Date(date).toISOString(),duration_seconds:Math.round(Number(callElement('relayScheduleMinutes').value)*60)});
  await loadRelaySchedules();
 }catch(error){showToast(error.message);}
}
async function loadRelaySchedules() {
 const parent=callElement('relayScheduleList');if(!parent)return;
 const schedules=await iotRequest('/api/iot/schedule');
 parent.innerHTML=schedules.length?schedules.map(s=>`<div class="hw-device-row"><span>CH-${s.channel} • ${s.power?'ON':'OFF'} • ${escapeHTML(new Date(s.at).toLocaleString())}</span><span>${escapeHTML(s.status)}${s.error?' • '+escapeHTML(s.error):''}</span>${s.power && !['cancelled','skipped'].includes(s.status)?'<button class="btn btn-sm btn-secondary" data-cancel-timer="'+escapeHTML(s.id)+'">Cancel / stop</button>':''}</div>`).join(''):'No relay schedules';
 renderIotScheduleStorageNotice();
 parent.querySelectorAll('[data-cancel-timer]').forEach(button=>button.onclick=async()=>{try{const response=await fetch('/api/iot/schedule?id='+encodeURIComponent(button.dataset.cancelTimer),{method:'DELETE'});observeIotStorage('/api/iot/schedule',response);if(!response.ok)throw new Error(await response.text());await loadRelaySchedules();}catch(error){showToast(error.message);}});
}

function updateGatePassPreview() {
  const farmer = document.getElementById("gatePassFarmerName") ? document.getElementById("gatePassFarmerName").value : "Ramesh Kumar Sharma";
  const crop = document.getElementById("gatePassCropType") ? document.getElementById("gatePassCropType").value : "Basmati Paddy (Grade A)";
  const weightKg = parseFloat(document.getElementById("gatePassWeightKg")?.value) || 0;
  const rateQtl = parseFloat(document.getElementById("gatePassRateQtl")?.value) || 0;

  const qtl = (weightKg / 100).toFixed(2);
  const total = (parseFloat(qtl) * rateQtl).toLocaleString('en-IN', { maximumFractionDigits: 2 });

  const preview = document.getElementById("gatePassReceiptPreview");
  if (preview) {
    preview.innerText = `================================
     NEARMITRA KRISHI MANDI     
    GATE PASS & DISPATCH SLIP   
================================
Date:     Today
Farmer:   ${farmer}
Produce:  ${crop}
Quantity: ${qtl} Quintals (${weightKg} Kg)
MSP Rate: Rs. ${rateQtl.toFixed(2)} / Qtl
--------------------------------
TOTAL:    Rs. ${total}
--------------------------------
 Payment QR is not configured`;
  }
}

async function printMandiGatePass() {
  const farmer = document.getElementById("gatePassFarmerName") ? document.getElementById("gatePassFarmerName").value : "Ramesh Kumar Sharma";
  const crop = document.getElementById("gatePassCropType") ? document.getElementById("gatePassCropType").value : "Basmati Paddy (Grade A)";
  const weightKg = parseFloat(document.getElementById("gatePassWeightKg")?.value) || 0;
  const rateQtl = parseFloat(document.getElementById("gatePassRateQtl")?.value) || 0;

  showToast("[Print] Sending ESC/POS Gate Pass to Thermal Receipt Printer...");
  try {
    const res = await fetch("/api/iot/print-gatepass", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        farmer_name: farmer,
        crop_type: crop,
        weight_kg: weightKg,
        mandi_rate: rateQtl,
        printer_ip: callElement("gatePassPrinterIP")?.value.trim() || ""
      })
    });
    if (res.ok) {
      showToast("Receipt sent to the configured printer.");
    } else {showToast(await res.text());}
  } catch (e) {
    showToast("Print failed: "+e.message);
  }
}

// -----------------------------------------------------------------------------
// LOGS & SETTINGS
// -----------------------------------------------------------------------------
async function requestSettingsSave(url, options) {
  try {
    const response = await fetch(url, options);
    if (response.ok) return response;
  } catch (_) { }
  // A failed response must not become a success toast or expose a raw server
  // body. The backend may already have applied a permission revoke in RAM.
  showToast("Could not confirm settings were saved. Some changes may remain active for this session. Check local settings storage and try again.");
  return null;
}

function renderLogs(logs) {
  const el = document.getElementById("logsConsole");
  if (!el || !logs) return;
  el.innerHTML = logs.map(l => `<div>${escapeHTML(l)}</div>`).join("");
  el.scrollTop = el.scrollHeight;
}

function renderTransfers(transfers) {
 const el=document.getElementById('transfersList');if(!el || !transfers)return;
 if(!transfers.length){el.innerHTML='<div class="transfer-empty">No file transfers.</div>';return;}
 el.innerHTML=transfers.map(t=>{
  const percent=t.Complete?100:t.BytesTotal>0?Math.min(99,Math.floor(t.BytesSent/t.BytesTotal*100)):0;
  const status=t.Error?'Failed':t.Complete?'Received':t.BytesSent>=t.BytesTotal&&t.BytesTotal>0?'Saving…':'Receiving '+percent+'%';
  const detail=typeof NearMitraTransfers==='undefined'?'':NearMitraTransfers.detail(NearMitraTransfers.message(t).attachment,formatFileSize);
  return '<div class="live-transfer-row"><strong>'+escapeHTML(t.PeerName || 'Device')+' · '+escapeHTML(t.FileName)+'</strong><span>'+escapeHTML(status)+'</span><progress max="100" value="'+percent+'"></progress><small>'+escapeHTML(detail)+'</small></div>';
 }).join('');
}

function clearLogs() {
  fetch("/api/logs/clear", { method: "POST" });
  document.getElementById("logsConsole").innerHTML = "";
  showToast("Cleared Activity Logs.");
}

function applyAppTheme(theme) {
  appState.theme = theme === "dark" ? "dark" : "light";
  document.body.className = appState.theme === "dark" ? "dark-theme" : "light-theme";
  const btn = document.getElementById("btnThemeToggle");
  if (btn) {
    btn.innerText = appState.theme === "dark" ? "Switch to Light Mode" : "Switch to Dark Mode";
  }
}

async function toggleAppTheme() {
  const nextTheme = appState.theme === "dark" ? "light" : "dark";
  applyAppTheme(nextTheme);
  localStorage.setItem("nearmitra_theme", nextTheme);
  await requestSettingsSave("/api/set-theme", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ theme: nextTheme })
  });
}

async function toggleAutoStart(enabled) {
  const res = await requestSettingsSave("/api/settings/autostart", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ enabled })
  });
  if (!res) return;
  return Promise.resolve(res)
    .then(res => res.json())
    .then(data => {
      const chk = document.getElementById("chkAutoStart");
      if (chk) chk.checked = data.autostart;
      showToast(data.autostart ? "NearMitra will launch on Windows boot (Tray)" : "Windows AutoStart Disabled");
    })
    .catch(() => {
      showToast("Error updating Windows startup setting.");
    });
}

async function toggleNotifications(enabled) {
  const res = await requestSettingsSave("/api/settings/notifications", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ enabled })
  });
  if (!res) return;
  return Promise.resolve(res)
    .then(res => res.json())
    .then(data => {
      const chk = document.getElementById("chkNotifications");
      if (chk) chk.checked = data.notifications;
      showToast(data.notifications ? "Desktop alerts enabled for messages & calls" : "Desktop notifications muted");
    })
    .catch(() => {
      showToast("Error updating notification settings.");
    });
}

function openManualPairModal() {
  document.getElementById("manualPairModal").style.display = "flex";
}

function closeManualPairModal() {
  document.getElementById("manualPairModal").style.display = "none";
}

function submitManualPair() {
  const ip = document.getElementById("manualPairIP").value.trim();
  if (!ip) return;
  closeManualPairModal();
  showToast(`Connecting to IP ${ip}...`);
  fetch("/api/manual-pair", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ip })
  });
}

// -----------------------------------------------------------------------------
// DEVICE PROFILE & AVATAR EMOJI CONTROLLER
// -----------------------------------------------------------------------------
const PRESET_PROFILE_EMOJIS = [
  '💻', '📱', '🚀', '⚡', '🌾', '🤖',
  '🦊', '🦁', '🐯', '🦅', '👑', '🛡️',
  '🌟', '🔥', '🎮', '💎', '🍀', '🎯',
  '🛸', '🛰️', '🦄', '🐉', '🧙', '🎧',
  '👨‍🌾', '🦾', '🍎', '🍕', '⚽', '🏎️', '🚁', '🏆'
];

let _selectedProfileEmoji = '💻';

function openDeviceProfileModal() {
  const modal = document.getElementById("deviceProfileModal");
  if (!modal) return;

  const currentName = appState.localNodeName || "Windows-PC";
  const currentID = appState.localNodeID || "local-pc-node";
  _selectedProfileEmoji = appState.localNodeAvatarEmoji || "💻";

  const heroNameEl = document.getElementById("profileHeroName");
  if (heroNameEl) heroNameEl.innerText = currentName;

  const heroIdEl = document.getElementById("profileHeroID");
  if (heroIdEl) heroIdEl.innerText = currentID;

  const heroAvatarEl = document.getElementById("profileHeroAvatar");
  if (heroAvatarEl) heroAvatarEl.innerText = _selectedProfileEmoji;

  const nameInput = document.getElementById("profileDeviceNameInput");
  if (nameInput) nameInput.value = currentName;

  const customEmojiInput = document.getElementById("profileCustomEmojiInput");
  if (customEmojiInput) customEmojiInput.value = "";

  renderProfileEmojiGrid();
  modal.style.display = "flex";
}

function closeDeviceProfileModal() {
  const modal = document.getElementById("deviceProfileModal");
  if (modal) modal.style.display = "none";
}

// Global modal overlay backdrop click & escape dismiss
window.addEventListener("click", (e) => {
  if (e.target && e.target.classList && e.target.classList.contains("modal-overlay")) {
    e.target.style.display = "none";
  }
});

window.addEventListener("keydown", (e) => {
  if (e.key === "Escape") {
    document.querySelectorAll(".modal-overlay").forEach(m => {
      m.style.display = "none";
    });
  }
});

function renderProfileEmojiGrid() {
  const container = document.getElementById("profileEmojiGrid");
  if (!container) return;

  container.innerHTML = PRESET_PROFILE_EMOJIS.map(emoji => {
    const isActive = emoji === _selectedProfileEmoji;
    return `
      <button type="button" class="emoji-btn ${isActive ? 'active' : ''}" onclick="selectProfileEmoji('${emoji}')" title="${emoji}">
        ${emoji}
      </button>
    `;
  }).join("");
}

function selectProfileEmoji(emoji) {
  _selectedProfileEmoji = emoji;
  renderProfileEmojiGrid();

  const heroAvatarEl = document.getElementById("profileHeroAvatar");
  if (heroAvatarEl) {
    heroAvatarEl.innerText = emoji;
    heroAvatarEl.classList.remove("bounce");
    void heroAvatarEl.offsetWidth; // trigger reflow
    heroAvatarEl.classList.add("bounce");
  }

  const customInput = document.getElementById("profileCustomEmojiInput");
  if (customInput && !PRESET_PROFILE_EMOJIS.includes(emoji)) {
    customInput.value = emoji;
  } else if (customInput) {
    customInput.value = "";
  }
}

function onProfileNameChange(val) {
  const heroNameEl = document.getElementById("profileHeroName");
  if (heroNameEl) {
    heroNameEl.innerText = (val || "").trim() || "Windows PC";
  }
}

function onCustomEmojiInput(val) {
  const clean = (val || "").trim();
  if (clean) {
    _selectedProfileEmoji = clean;
    const heroAvatarEl = document.getElementById("profileHeroAvatar");
    if (heroAvatarEl) {
      heroAvatarEl.innerText = clean;
    }
    document.querySelectorAll(".emoji-btn").forEach(btn => btn.classList.remove("active"));
  }
}

function copyProfileID() {
  const id = appState.localNodeID || document.getElementById("profileHeroID")?.innerText || "";
  if (id) {
    navigator.clipboard.writeText(id).then(() => {
      showToast("📋 Device ID copied to clipboard!");
    }).catch(() => {
      showToast("Device ID: " + id);
    });
  }
}

function resetProfileNameToPC() {
  const defaultName = "Windows-PC";
  const nameInput = document.getElementById("profileDeviceNameInput");
  if (nameInput) {
    nameInput.value = defaultName;
    onProfileNameChange(defaultName);
  }
  showToast("Reset display name to default");
}

async function resetProfileToHardwareDefaults() {
  try {
    const res = await requestSettingsSave("/api/profile/reset", { method: "POST" });
    if (res) {
      const data = await res.json();
      appState.localNodeName = data.device_name;
      appState.localNodeAvatarEmoji = data.avatar_emoji || "💻";

      const nameInput = document.getElementById("profileDeviceNameInput");
      if (nameInput) nameInput.value = data.device_name;
      onProfileNameChange(data.device_name);

      selectProfileEmoji(appState.localNodeAvatarEmoji);

      const userAvatarEl = document.getElementById("userAvatarNodeDisplay");
      if (userAvatarEl) userAvatarEl.innerText = appState.localNodeAvatarEmoji;

      showToast("Reset to default hardware profile & avatar");
    }
  } catch (e) {
    showToast("Error resetting profile");
  }
}

async function saveDeviceProfile() {
  const nameInput = document.getElementById("profileDeviceNameInput");
  const cleanName = (nameInput ? nameInput.value : "").trim();
  if (!cleanName) {
    showToast("Please enter a valid device name");
    return;
  }

  const cleanEmoji = _selectedProfileEmoji || "💻";

  try {
    const res = await requestSettingsSave("/api/profile/update", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name: cleanName,
        emoji: cleanEmoji
      })
    });

    if (res) {
      const data = await res.json();
      appState.localNodeName = data.device_name || cleanName;
      appState.localNodeAvatarEmoji = data.avatar_emoji || cleanEmoji;

      const userAvatarEl = document.getElementById("userAvatarNodeDisplay");
      if (userAvatarEl) userAvatarEl.innerText = appState.localNodeAvatarEmoji;

      closeDeviceProfileModal();
      showToast("Device profile & avatar updated & broadcasted! 🎉");
    }
  } catch (e) {
    showToast("Failed to save device profile.");
  }
}

// -----------------------------------------------------------------------------
// UTILITIES
// -----------------------------------------------------------------------------
function showToast(msg) {
  const c = document.getElementById("toastContainer");
  if (!c) return;
  const el = document.createElement("div");
  el.className = "toast-msg";
  el.innerText = msg;
  c.appendChild(el);
  setTimeout(() => {
    el.remove();
  }, 3000);
}

function getInitials(name) {
  if (!name) return "PC";
  const clean = name.replace(/[^a-zA-Z0-9 ]/g, "").trim();
  const parts = clean.split(" ");
  if (parts.length >= 2 && parts[0] && parts[1]) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return clean.slice(0, 2).toUpperCase() || "PC";
}

function formatTime(d) {
  if (!d) return "";
  const date = new Date(d);
  return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

function formatFileSize(bytes) {
  if (!bytes || bytes <= 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + " " + sizes[i];
}

function escapeHTML(str) {
  if (!str) return "";
  return str.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
}

function escapePath(str) {
  if (!str) return "";
  return str.replace(/\\/g, "\\\\").replace(/'/g, "\\'");
}

// =============================================================================
// INCOMING CALL OVERLAY (WhatsApp-style ringing notification)
// =============================================================================
let _incomingRingtoneInterval = null;

// CCTV LLM VISION REASONER & SECURITY COPILOT
// -----------------------------------------------------------------------------
async function runCctvAiAudit(auditType = 'full_security') {
  const box = document.getElementById("cctvAiResponseBox");
  const btn = document.getElementById("btnRunAiAudit");
  const prov = (appState.ai && appState.ai.provider) ? appState.ai.provider : 'groq';

  const males = cvTrackedPersons.filter(p => p.gender === 'Male').length;
  const females = cvTrackedPersons.filter(p => p.gender === 'Female').length;
  const total = cvTrackedPersons.length;
  const theftStatus = cvTheftAlertTriggered ? 'HIGH ALERT - RESTRICTED ZONE BREACH' : 'SECURE - All Perimeters Normal';

  let promptText = "";
  if (auditType === 'full_security') {
    promptText = `You are NearMitra AI CCTV Demo Copilot. Discuss this SIMULATED analytics example in 3-4 bullet points:
- Active Video Filter Mode: ${activeCvFilter}
- Total Persons Detected: ${total} (Male: ${males}, Female: ${females})
- Perimeter Status: ${theftStatus}
- Walk-in Traffic Today: ${cvWalkInStats.total} total (${cvWalkInStats.inbound} inbound, ${cvWalkInStats.outbound} outbound)
- Dwell Time: ~01m 24s (Nominal)
- Crowd Density: 12% (Low/Nominal)

Provide: 1. Threat & Perimeter Verdict, 2. Footfall Analysis, 3. Recommended Security Action.`;
  } else if (auditType === 'footfall') {
    promptText = `You are NearMitra CCTV Demo Agent. Summarize this SIMULATED visitor-footfall example:
- Total Walk-in Crossings: ${cvWalkInStats.total}
- Inbound Entries: ${cvWalkInStats.inbound}
- Outbound Exits: ${cvWalkInStats.outbound}
- Current Active Individuals: ${total}
Provide a brief traffic flow overview and gate staffing recommendation.`;
  } else if (auditType === 'anomaly') {
    promptText = `You are NearMitra CCTV Demo Agent. Discuss this SIMULATED anomaly example:
- Restricted Zone State: ${theftStatus}
- Active Persons: ${total} (Male: ${males}, Female: ${females})
- Loitering status: 0 flags
Provide a rapid threat advisory and confirm perimeter status.`;
  }

  promptText = `SIMULATED demo annotations only: these seeded values are not measurements, verified detections or facts about the current camera scene. Do not present them as observed people, health, temperature, threats or traffic.\n\n${promptText}`;

  if (box) {
    box.innerHTML = `<div style="color:#38BDF8; display:flex; align-items:center; gap:8px;">
      <span class="hud-live-dot active"></span>
      <span>Querying ${escapeHTML(prov.toUpperCase())} LLM about a SIMULATED analytics example...</span>
    </div>`;
  }

  try {
    const res = await fetch("/api/ai/query", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prompt: promptText })
    });
    const data = await res.json();
    if (box) {
      if (data.response) {
        const parsed = formatMarkdown(String(data.response));
        const latency = data.latency_ms ? `${escapeHTML(String(data.latency_ms))}ms` : '~180ms';
        box.innerHTML = `
          <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:8px; border-bottom:1px solid rgba(255,255,255,0.08); padding-bottom:4px;">
            <span style="font-weight:700; color:var(--primary-emerald);">[SIMULATED Demo Briefing • ${escapeHTML(String(data.model || prov.toUpperCase()))}]</span>
            <span class="badge badge-slate" style="font-size:10px;">${latency}</span>
          </div>
          <div style="line-height:1.6; color:#F1F5F9;">${parsed}</div>
        `;
      } else {
        box.innerHTML = `<div style="color:#F59E0B;">[AI Notice] ${escapeHTML(String(data.error || 'Configure AI API Key in AI Hub to generate instant LLM reports.'))}</div>`;
      }
    }
  } catch (err) {
    if (box) {
      box.innerHTML = `<div style="color:#EF4444;">[AI Error] Could not reach AI service: ${escapeHTML(String(err.message))}</div>`;
    }
  }
}

async function runCctvAiCustomQuery() {
  const input = document.getElementById("cctvAiCustomPrompt");
  const query = input ? input.value.trim() : "";
  if (!query) {
    showToast("[AI Vision] Please enter a question first");
    return;
  }
  const box = document.getElementById("cctvAiResponseBox");
  const prov = (appState.ai && appState.ai.provider) ? appState.ai.provider : 'groq';

  const males = cvTrackedPersons.filter(p => p.gender === 'Male').length;
  const females = cvTrackedPersons.filter(p => p.gender === 'Female').length;
  const total = cvTrackedPersons.length;
  const theftStatus = cvTheftAlertTriggered ? 'HIGH ALERT' : 'SECURE';

  const contextPrompt = `You are NearMitra CCTV Demo Assistant. Answer using this SIMULATED example only. These seeded values are not measurements, verified detections or facts about the current camera scene; do not present them as observations:
- SIMULATED Example: Total ${total} persons (${males} Male, ${females} Female), Restricted Zone: ${theftStatus}, Total Walk-ins: ${cvWalkInStats.total} (${cvWalkInStats.inbound} In, ${cvWalkInStats.outbound} Out).
User Question: "${query}"

Answer concisely and helpfully.`;

  if (box) {
    box.innerHTML = `<div style="color:#38BDF8;">Discussing a SIMULATED analytics example with ${escapeHTML(prov.toUpperCase())} LLM...</div>`;
  }

  try {
    const res = await fetch("/api/ai/query", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prompt: contextPrompt })
    });
    const data = await res.json();
    if (box) {
      const parsed = formatMarkdown(String(data.response || data.error || 'No response'));
      box.innerHTML = `
        <div style="font-weight:700; color:#38BDF8; margin-bottom:6px;">Q: "${escapeHTML(query)}"</div>
        <div style="line-height:1.6; color:#F8FAFC;">${parsed}</div>
      `;
    }
    if (input) input.value = "";
  } catch (err) {
    if (box) box.innerHTML = `<div style="color:#EF4444;">[AI Error] ${escapeHTML(String(err.message))}</div>`;
  }
}

// Update Real-Time CCTV HUD Stats Elements
function updateCctvDomStats() {
  const males = cvTrackedPersons.filter(p => p.gender === 'Male').length;
  const females = cvTrackedPersons.filter(p => p.gender === 'Female').length;
  const total = cvTrackedPersons.length;

  const elTotal = document.getElementById("statTotalPersons");
  if (elTotal) elTotal.innerText = `${total} Active`;

  const elMale = document.getElementById("statMaleCount");
  if (elMale) elMale.innerText = `${males}`;

  const elFemale = document.getElementById("statFemaleCount");
  if (elFemale) elFemale.innerText = `${females}`;

  const elWalk = document.getElementById("statWalkInCount");
  if (elWalk) elWalk.innerText = `${cvWalkInStats.total} (${cvWalkInStats.inbound} In / ${cvWalkInStats.outbound} Out)`;

  const elBadge = document.getElementById("badgePerimeterStatus");
  if (elBadge) {
    if (cvTheftAlertTriggered) {
      elBadge.className = "badge badge-danger";
      elBadge.innerText = "INTRUSION ALERT";
    } else {
      elBadge.className = "badge badge-emerald";
      elBadge.innerText = "Secure";
    }
  }

  const modelBadge = document.getElementById("cctvAiModelBadge");
  if (modelBadge && appState.ai) {
    modelBadge.innerText = (appState.ai.provider || 'Groq').toUpperCase() + ' Copilot';
  }
}

let cctvFitMode = 'contain';
function toggleCctvFitMode() {
  cctvFitMode = (cctvFitMode === 'contain') ? 'cover' : 'contain';
  const canvas = document.getElementById("cctvProcessedCanvas");
  const localVid = document.getElementById("localCctvVideo");
  const remoteVid = document.getElementById("remoteCctvVideo");
  [canvas, localVid, remoteVid, document.getElementById('boxPilotOverlay')].forEach(el => {
    if (el) {
      if (cctvFitMode === 'cover') {
        el.classList.add("fit-cover");
      } else {
        el.classList.remove("fit-cover");
      }
    }
  });
  showToast(cctvFitMode === 'contain' ? "[Display] Full Phone Frame View (Complete Vertical Fit)" : "[Display] Zoom & Fill View (Cover)");
}

// -----------------------------------------------------------------------------
// RIGHT-SIDE DRAWER & REAL-TIME ACTIVITY GRAPH TELEMETRY
// -----------------------------------------------------------------------------
let cctvDrawerOpen = true;
let cctvGraphHudVisible = true;
let cctvGraphHistory = {
  motion: new Array(40).fill(10),
  persons: new Array(40).fill(2),
  energy: new Array(40).fill(25)
};

function toggleCctvRightDrawer() {
  cctvDrawerOpen = !cctvDrawerOpen;
  const drawer = document.getElementById("cctvRightSidePanel");
  const btn = document.getElementById("btnToggleCctvDrawer");
  if (drawer) drawer.classList.toggle("hidden", !cctvDrawerOpen);
  if (btn) btn.classList.toggle("active", cctvDrawerOpen);
  showToast(cctvDrawerOpen ? "[Menu] Right Vision Controls Opened" : "[Menu] Right Vision Controls Hidden");
}

function setVisionFilterFromDrawer(filter) {
  activeCvFilter = filter;
  document.querySelectorAll("#cvFiltersBar .filter-pill").forEach(p => {
    p.classList.toggle("active", p.getAttribute("data-filter") === filter);
  });
  document.querySelectorAll(".drawer-filter-btn").forEach(b => {
    b.classList.toggle("active", b.getAttribute("data-filter") === filter);
  });
  const hudLabel = document.getElementById("hudPipelineLabel");
  if (hudLabel) hudLabel.innerText = `Pipeline: ${filter}`;
  showToast(`[Vision] Filter: ${filter}`);
  emitVisionJsonTelemetry(true);
}

function toggleCctvGraphHud() {
  cctvGraphHudVisible = !cctvGraphHudVisible;
  const graphBox = document.getElementById("cctvLiveGraphBox");
  const btn = document.getElementById("btnToggleCctvGraph");
  if (graphBox) graphBox.classList.toggle("hidden", !cctvGraphHudVisible);
  if (btn) btn.classList.toggle("active", cctvGraphHudVisible);
  showToast(cctvGraphHudVisible ? "[Graph] SIMULATED demo scope visible (not measurements)" : "[Graph] SIMULATED demo scope hidden");
}

function renderCctvLiveGraph(now) {
  if (!cctvGraphHudVisible) return;
  const canvas = document.getElementById("cctvLiveGraphCanvas");
  if (!canvas) return;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;

  const w = canvas.width;
  const h = canvas.height;

  const curMotion = cvTheftAlertTriggered ? 92 : (activeCvFilter === 'Theft Detection Zone' ? 52 : 16) + (Math.sin(now / 280) * 9);
  const curObjects = (activeCvFilter === 'Multi-Class Object Detection') ? (cvMultiClassObjects.length * 25) : (cvTrackedPersons.length * 20);
  const curSensor = (activeCvFilter === 'Thermal False-Color HUD' ? 74 : (activeCvFilter === 'AI Crop Disease / Leaf Scan' ? 84 : 40)) + (Math.cos(now / 350) * 8);

  cctvGraphHistory.motion.push(curMotion);
  cctvGraphHistory.motion.shift();
  cctvGraphHistory.persons.push(curObjects);
  cctvGraphHistory.persons.shift();
  cctvGraphHistory.energy.push(curSensor);
  cctvGraphHistory.energy.shift();

  // Update Scope Header Numbers
  const elMotion = document.getElementById("scopeMotionVal");
  if (elMotion) elMotion.innerText = `SIMULATED ${curMotion.toFixed(1)}%`;
  const elObjects = document.getElementById("scopeObjectsVal");
  if (elObjects) elObjects.innerText = (activeCvFilter === 'Multi-Class Object Detection') ? `SIMULATED ${cvMultiClassObjects.length} Targets` : `SIMULATED ${cvTrackedPersons.length} Persons`;
  const elSensor = document.getElementById("scopeSensorVal");
  if (elSensor) elSensor.innerText = `SIMULATED ${(activeCvFilter === 'Thermal False-Color HUD') ? '36.8°C' : (activeCvFilter === 'AI Crop Disease / Leaf Scan' ? '0.84 NDVI' : 'Nominal')}`;

  ctx.clearRect(0, 0, w, h);

  // Background Grid & Y-Axis Scale Marks
  ctx.strokeStyle = "rgba(255, 255, 255, 0.08)";
  ctx.lineWidth = 1;
  ctx.fillStyle = "rgba(148, 163, 184, 0.6)";
  ctx.font = "9px monospace";

  const ySteps = [0.2, 0.4, 0.6, 0.8];
  ySteps.forEach(ratio => {
    const y = h * ratio;
    ctx.beginPath(); ctx.moveTo(35, y); ctx.lineTo(w, y); ctx.stroke();
    ctx.fillText(`${Math.round((1 - ratio) * 100)}%`, 4, y + 3);
  });

  // Vertical time grid lines
  for (let x = 75; x < w; x += 65) {
    ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, h); ctx.stroke();
  }

  // Draw Hazard Threshold Redline at 80%
  ctx.strokeStyle = "rgba(239, 68, 68, 0.45)";
  ctx.setLineDash([4, 4]);
  ctx.beginPath(); ctx.moveTo(35, h * 0.2); ctx.lineTo(w, h * 0.2); ctx.stroke();
  ctx.setLineDash([]);

  // Draw Channels
  drawGraphLine(ctx, cctvGraphHistory.motion, "#EF4444", w, h, 100);
  drawGraphLine(ctx, cctvGraphHistory.persons, "#06B6D4", w, h, 100);
  drawGraphLine(ctx, cctvGraphHistory.energy, "#10B981", w, h, 100);
}

function drawGraphLine(ctx, data, color, w, h, maxVal) {
  const startX = 35;
  const availW = w - startX;
  const step = availW / (data.length - 1);
  ctx.strokeStyle = color;
  ctx.lineWidth = 2;
  ctx.beginPath();
  data.forEach((val, i) => {
    const x = startX + i * step;
    const y = h - (val / maxVal) * (h - 8) - 4;
    if (i === 0) ctx.moveTo(x, y);
    else ctx.lineTo(x, y);
  });
  ctx.stroke();
}

// -----------------------------------------------------------------------------
// TARGET LABELING & CONDITION-BASED AUTOMATION REGISTRY
// -----------------------------------------------------------------------------
let customTargetRegistry = [];
try {
  const saved = localStorage.getItem("nearmitra_custom_targets");
  if (saved) {
    customTargetRegistry = JSON.parse(saved);
  }
} catch (e) { }

if (!customTargetRegistry || customTargetRegistry.length === 0) {
  customTargetRegistry = [
    { id: "tgt_1", name: "Ramesh (Worker #01)", category: "person", action: "attendance", lastSeen: "Today 09:14 AM", count: 14 },
    { id: "tgt_2", name: "HF Cow #12", category: "livestock", action: "counter", lastSeen: "Today 11:20 AM", count: 8 }
  ];
}

function openAddTargetLabelModal() {
  const modal = document.getElementById("modalAddTargetLabel");
  if (modal) modal.style.display = "flex";
}

function closeAddTargetLabelModal() {
  const modal = document.getElementById("modalAddTargetLabel");
  if (modal) modal.style.display = "none";
}

function saveCustomTargetLabel() {
  const nameInput = document.getElementById("targetLabelNameInput");
  const catSelect = document.getElementById("targetLabelCategorySelect");
  const actSelect = document.getElementById("targetLabelActionSelect");

  const name = nameInput ? nameInput.value.trim() : "";
  if (!name) {
    showToast("[Target Tag] Please enter a name or tag ID");
    return;
  }

  const newTarget = {
    id: `tgt_${Date.now()}`,
    name: name,
    category: catSelect ? catSelect.value : "person",
    action: actSelect ? actSelect.value : "attendance",
    lastSeen: "Just now",
    count: 1
  };

  customTargetRegistry.push(newTarget);
  try {
    localStorage.setItem("nearmitra_custom_targets", JSON.stringify(customTargetRegistry));
  } catch (e) { }

  renderRegisteredTargetsList();
  closeAddTargetLabelModal();
  if (nameInput) nameInput.value = "";
  showToast(`[Target Tag] Registered label: "${name}" with rule [${newTarget.action}]`);
}

function deleteCustomTargetLabel(id) {
  customTargetRegistry = customTargetRegistry.filter(t => t.id !== id);
  try {
    localStorage.setItem("nearmitra_custom_targets", JSON.stringify(customTargetRegistry));
  } catch (e) { }
  renderRegisteredTargetsList();
  showToast("[Target Tag] Removed label tag");
}

function renderRegisteredTargetsList() {
  const container = document.getElementById("cctvRegisteredTargetsList");
  const badge = document.getElementById("cctvRegisteredTargetsCount");
  if (badge) badge.innerText = `${customTargetRegistry.length} Registered`;
  if (!container) return;

  if (customTargetRegistry.length === 0) {
    container.innerHTML = `<div style="grid-column:1/-1; color:var(--text-muted); font-size:12px; padding:6px 0;">No custom labels registered yet. Click "+ Tag Target" above to add staff, animals, or vehicles.</div>`;
    return;
  }

  container.innerHTML = customTargetRegistry.map(t => {
    const iconColor = t.category === 'person' ? '#06B6D4' : (t.category === 'livestock' ? '#10B981' : '#F59E0B');
    const badgeText = t.action === 'attendance' ? 'Attendance OK' : (t.action === 'counter' ? 'Counter' : 'Alarm Rule');
    return `
      <div class="target-tag-card">
        <div>
          <div style="font-weight:700; font-size:12.5px; color:#FFF; display:flex; align-items:center; gap:6px;">
            <span style="color:${iconColor}; font-size:14px;">&bull;</span>
            <span>${escapeHTML(t.name)}</span>
          </div>
          <div style="font-size:10.5px; color:var(--text-muted); margin-top:2px;">
            Rule: <span style="color:#38BDF8;">${badgeText}</span> • Seen: ${escapeHTML(t.lastSeen)}
          </div>
        </div>
        <button onclick="deleteCustomTargetLabel('${t.id}')" style="background:none; border:none; color:var(--text-muted); cursor:pointer; font-size:14px; padding:4px;">&times;</button>
      </div>
    `;
  }).join("");
}

function exportTargetRegistryJson() {
  const jsonStr = JSON.stringify(customTargetRegistry, null, 2);
  const blob = new Blob([jsonStr], { type: "application/json" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `nearmitra_target_labels_registry_${Date.now()}.json`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  URL.revokeObjectURL(url);
  showToast(`[Export] Saved ${customTargetRegistry.length} target labels registry JSON`);
}

// =============================================================================
// INTERNET / WAN CLOUD MESH & DISCOVERY CONTROLLER
// =============================================================================
let _handledWanRequests = new Set();
let _currentIncomingWanRequest = null;

let wanStateRequestPending = false;
async function fetchWanState() {
  if (wanStateRequestPending) return;
  wanStateRequestPending = true;
  try {
    const res = await fetch("/api/wan/state");
    if (res.ok) {
      const data = await res.json();
      appState.wanState = data;
      checkIncomingPairRequests(data.pending_requests);

      if (appState.activePeer) {
        const route = resolveChatRoute(appState.activePeer);
        appState.activePeer.is_online = route.mode !== 'offline';
        updateDetailViewForPeer(appState.activePeer);
      }

      if (appState.connectionMode === "wan") {
        renderMasterList();
      }
    }
  } catch (e) {} finally {
    wanStateRequestPending = false;
  }
}

function checkIncomingPairRequests(reqs) {
  if (!reqs || reqs.length === 0) {
    const modal = document.getElementById("incomingPairRequestModal");
    if (modal && modal.style.display === "flex") {
      modal.style.display = "none";
    }
    return;
  }
  const pending = reqs.find(r => !_handledWanRequests.has(r.request_id));
  if (pending) {
    _currentIncomingWanRequest = pending;
    const modal = document.getElementById("incomingPairRequestModal");
    if (modal && modal.style.display !== "flex") {
      const nameEl = document.getElementById("incomingReqName");
      if (nameEl) nameEl.innerText = pending.from_device_name || "Remote Device";
      const platEl = document.getElementById("incomingReqPlatform");
      if (platEl) platEl.innerText = pending.from_platform || "Remote";
      const avEl = document.getElementById("incomingReqAvatar");
      if (avEl) avEl.innerText = pending.from_avatar_emoji || "📱";
      const typeEl = document.getElementById("incomingReqType");
      if (typeEl) typeEl.innerText = pending.is_direct_radar ? "Direct 1-Tap Connect" : "PIN Code Authenticated";
      modal.style.display = "flex";
      showToast(`🔗 Incoming connection request from ${pending.from_device_name}`);
    }
  }
}

function renderWANView() {
  const container = document.getElementById("masterItemsList");
  if (!container) return;

  const wan = appState.wanState || {
    internet_mode_enabled: false,
    discovery_mode: "publicRadar",
    is_firebase_connected: false,
    is_presence_online: false,
    public_devices: [],
    trusted_devices: [],
    pending_requests: []
  };

  const isEnabled = !!wan.internet_mode_enabled;
  const isOnline = !!wan.is_presence_online && !!wan.is_firebase_connected;
  const mode = wan.discovery_mode || "publicRadar";
  const trusted = wan.trusted_devices || [];
  const publicDevs = wan.public_devices || [];
  const activeCode = wan.active_pair_code;
  const preferenceIssue = wanPreferenceStorageIssue(wan);
  const trustedStorageIssue = wanTrustedStorageIssue(wan);
  const connectActions = [], selectActions = [], unpairActions = [];

  let html = `
    <div class="wan-dashboard-wrap">
      ${preferenceIssue ? `<div class="wan-storage-notice" role="note" aria-label="Local WAN preference storage" style="padding:12px; margin-bottom:12px; border:1px solid var(--border-color); border-radius:8px; font-size:12px; line-height:1.5;">
        <strong>${preferenceIssue.kind === 'error' ? 'Local WAN settings unavailable' : 'Local WAN settings saved with a warning'}</strong>
        <div style="color:var(--text-muted);">${escapeHTML(preferenceIssue.message)}</div>
      </div>` : ''}
      ${trustedStorageIssue ? `<div class="wan-trusted-storage-notice" role="note" aria-label="Local WAN trusted-device storage" style="padding:12px; margin-bottom:12px; border:1px solid var(--border-color); border-radius:8px; font-size:12px; line-height:1.5;">
        <strong>${trustedStorageIssue.kind === 'error' ? 'Local trusted-device storage unavailable' : 'Trusted-device list saved locally with a warning'}</strong>
        <div style="color:var(--text-muted);">${escapeHTML(trustedStorageIssue.message)}</div>
      </div>` : ''}
      <!-- 3 Connection Discovery Modes (Theme-friendly Segmented Tabs) -->
      <div class="wan-mode-selector-bar">
        <button class="wan-mode-pill ${mode === 'publicRadar' ? 'active' : ''}" onclick="setWanDiscoveryMode('publicRadar')" title="Public Radar: Visible to all Nearby users on the internet">
          <span style="font-size:13px;">🌐</span>
          <span>Public</span>
        </button>
        <button class="wan-mode-pill ${mode === 'privateGhost' ? 'active' : ''}" onclick="setWanDiscoveryMode('privateGhost')" title="Ghost Mode: Visible strictly to paired Trusted Devices">
          <span style="font-size:13px;">👻</span>
          <span>Ghost</span>
        </button>
        <button class="wan-mode-pill ${mode === 'pinOnly' ? 'active' : ''}" onclick="setWanDiscoveryMode('pinOnly')" title="PIN Code Only: Hidden, connects only with temporary 6-digit PIN">
          <span style="font-size:13px;">🔢</span>
          <span>PIN Only</span>
        </button>
      </div>
  `;

  // 2. PIN Section ONLY shown when PIN Only mode is selected
  if (mode === "pinOnly") {
    html += `
      <div class="list-group-header" style="margin-top:10px;">
        <span>PIN PAIRING DISCOVERY</span>
      </div>
    `;
    if (activeCode) {
      const remainingSec = Math.max(0, Math.floor((activeCode.expires_at - Date.now()) / 1000));
      const mins = Math.floor(remainingSec / 60);
      const secs = remainingSec % 60;
      const timeStr = `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}`;
      const codeFormatted = activeCode.code.slice(0, 3) + " " + activeCode.code.slice(3);

      html += `
        <div class="wan-pin-card" style="margin-bottom:12px;">
          <div style="display:flex; justify-content:space-between; align-items:center;">
            <div style="font-size:11.5px; font-weight:700; color:#818CF8; display:flex; align-items:center; gap:6px;">
              <span>🔢 Active Pairing PIN</span>
            </div>
            <span style="font-size:11px; color:#F59E0B; font-weight:600;">⏱️ ${timeStr}</span>
          </div>
          <div class="wan-pin-digits" onclick="copyActiveWanPin('${activeCode.code}')" title="Click to copy">${codeFormatted}</div>
          <div style="display:flex; gap:8px;">
            <button class="btn btn-sm btn-secondary" onclick="cancelWanPinCode()" style="flex:1;">Cancel Code</button>
            <button class="btn btn-sm btn-primary" onclick="copyActiveWanPin('${activeCode.code}')" style="background:#6366F1; flex:1;">Copy PIN 📋</button>
          </div>
        </div>
      `;
    } else {
      html += `
        <div class="wan-pin-card-box" style="padding:14px; background:linear-gradient(135deg, rgba(99, 102, 241, 0.1), rgba(139, 92, 246, 0.05)); border-radius:12px; border:1px solid rgba(99, 102, 241, 0.25); margin-bottom:12px;">
          <div style="display:flex; align-items:center; gap:8px; margin-bottom:10px;">
            <span style="font-size:22px;">🔢</span>
            <div>
              <div style="font-size:12.5px; font-weight:700; color:#818CF8;">PIN Code Pairing</div>
              <div style="font-size:11px; color:var(--text-muted);">Pair with specific devices using a temporary 6-digit code</div>
            </div>
          </div>
          <div style="display:grid; grid-template-columns: 1fr 1fr; gap:8px;">
            <button class="btn-wan-action" onclick="generateWanPinCode()">
              <span style="font-size:14px;">🔢</span>
              <span>Generate PIN</span>
            </button>
            <button class="btn-wan-action" onclick="openWanPinCodeModal()">
              <span style="font-size:14px;">🔗</span>
              <span>Enter PIN</span>
            </button>
          </div>
        </div>
      `;
    }
  }

  // 3. GHOST MODE BANNER
  if (mode === "privateGhost") {
    html += `
      <div class="list-group-header" style="margin-top:10px;">
        <span>GHOST PRIVACY MODE</span>
      </div>
      <div class="wan-ghost-card" style="padding:16px 14px; text-align:center; background:linear-gradient(135deg, rgba(139, 92, 246, 0.12), rgba(99, 102, 241, 0.06)); border-radius:12px; border:1px solid rgba(139, 92, 246, 0.3); margin-bottom:12px;">
        <div style="font-size:28px; margin-bottom:6px;">👻</div>
        <div style="font-weight:700; color:#A78BFA; font-size:13px; margin-bottom:4px;">Ghost Mode Active</div>
        <div style="color:var(--text-muted); font-size:11.5px; line-height:1.4;">Your device is hidden from public discovery radar. Only your paired trusted peers below can initiate direct P2P connections.</div>
      </div>
    `;
  }

  // 3. PUBLIC INTERNET RADAR (Discovered Devices FIRST on top)
  if (mode === "publicRadar") {
    html += `
      <div class="list-group-header" style="margin-top:10px;">
        <span>PUBLIC INTERNET RADAR (${publicDevs.length})</span>
      </div>
    `;

    if (publicDevs.length === 0) {
      html += `
        <div style="padding:18px 12px; text-align:center; color:var(--text-muted); font-size:11.5px; background:rgba(255,255,255,0.02); border-radius:10px; border:1px dashed var(--border-color);">
          <div class="wan-radar-pulse" style="display:inline-flex; align-items:center; justify-content:center; width:40px; height:40px; border-radius:50%; background:rgba(16, 185, 129, 0.12); margin-bottom:8px;">
            <span style="font-size:22px; display:inline-block; animation: spinGlobe 4s linear infinite;">🌐</span>
          </div>
          <div style="font-weight:700; color:#10B981; font-size:12px; margin-bottom:3px;">Online Radar Searching</div>
          <span style="color:var(--text-muted);">Searching for online peers nearby on Internet…</span>
        </div>
      `;
    } else {
      publicDevs.forEach(p => {
        const avatarHTML = renderAvatarCircle(p.name, p.avatar_emoji, false, false, p.platform || "phone");
        const id = String(p.id || ''), name = String(p.name || '');
        const platform = String(p.platform || ''), avatar = String(p.avatar_emoji || '');
        connectActions.push(() => sendDirectWanPairRequest(id, name, platform, avatar));
        const isConnecting = (window._connectingWanDeviceId === p.id);

        html += `
          <div class="master-item-card">
            ${avatarHTML}
            <div class="card-content">
              <div class="card-top-row">
                <span class="card-title">${escapeHTML(p.name)}</span>
                <button class="btn btn-sm btn-primary" data-wan-connect ${isConnecting ? 'disabled' : ''} style="background:#6366F1; padding:3px 10px; font-size:11px; font-weight:700;">
                  ${isConnecting ? '⏳ Connecting…' : 'Connect ↗'}
                </button>
              </div>
              <div class="card-sub-row">
                <span class="card-snippet">${escapeHTML(p.platform || 'Remote')} • Discovered Peer</span>
                <span class="card-badge-pill" style="background:rgba(99, 102, 241, 0.15); color:#818CF8;">WAN Radar</span>
              </div>
            </div>
          </div>
        `;
      });
    }
  }

  // 4. PAIRED TRUSTED PEERS (Displayed BELOW Public Radar with Unpair Option)
  html += `
    <div class="list-group-header" style="margin-top:12px;">
      <span>PAIRED TRUSTED PEERS (${trusted.length})</span>
    </div>
  `;

  if (trusted.length === 0) {
    html += `
      <div style="padding:14px 8px; text-align:center; color:var(--text-muted); font-size:11.5px; background:rgba(255,255,255,0.02); border-radius:8px; border:1px dashed var(--border-color);">
        <p style="margin:0;">No paired friends yet.</p>
        <p style="font-size:10.5px; margin:4px 0 0 0; color:var(--text-muted);">Tap "Connect ↗" on any radar peer above or switch to "PIN Only" to pair.</p>
      </div>
    `;
  } else {
    trusted.forEach(t => {
      const isPeerOnline = resolveChatRoute(t).mode !== 'offline';
      const avatarHTML = renderAvatarCircle(t.name, t.avatar_emoji, true, false, t.platform || "phone");
      const id = String(t.id || ''), name = String(t.name || '');
      const avatar = String(t.avatar_emoji || ''), platform = String(t.platform || 'phone');
      selectActions.push(() => selectWanPeerForChat(id, name, avatar, platform));
      unpairActions.push(event => unpairWanPeer(id, name, event));
      const isActive = appState.activePeer && appState.activePeer.id === t.id && appState.activePeer.is_wan;

      html += `
        <div class="master-item-card ${isActive ? 'active' : ''}" data-wan-select style="cursor:pointer;" title="Click to chat">
          ${avatarHTML}
          <div class="card-content">
            <div class="card-top-row">
              <span class="card-title">${escapeHTML(t.name)}</span>
              <div style="display:flex; align-items:center; gap:6px;">
                <span class="card-time" style="color:${isPeerOnline ? 'var(--primary-emerald)' : 'var(--text-muted)'}; font-weight:600;">${isPeerOnline ? 'Online' : 'Offline'}</span>
                <button class="btn-card-unpair" data-wan-unpair title="Unpair / Remove peer" style="font-size:12px; font-weight:700; color:#EF4444; background:transparent; border:none; padding:2px 4px;">
                  ✕
                </button>
              </div>
            </div>
            <div class="card-sub-row">
              <span class="card-snippet">${escapeHTML(t.platform || 'Remote')} • End-to-End Encrypted</span>
              <span class="card-badge-pill bg-emerald-dim">Paired</span>
            </div>
          </div>
        </div>
      `;
    });
  }

  html += `</div>`;
  container.innerHTML = html;
  container.querySelectorAll('[data-wan-connect]').forEach((button, index) => { button.onclick = connectActions[index]; });
  container.querySelectorAll('[data-wan-select]').forEach((row, index) => { row.onclick = selectActions[index]; });
  container.querySelectorAll('[data-wan-unpair]').forEach((button, index) => { button.onclick = unpairActions[index]; });
}

async function unpairWanPeer(id, name, event) {
  if (event) {
    event.stopPropagation();
    event.preventDefault();
  }
  if (!confirm(`Are you sure you want to unpair from ${name || 'this peer'}?`)) {
    return;
  }
  try {
    const res = await fetch("/api/wan/trusted/remove", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ device_id: id })
    });
    const trustedStorageIssue = wanTrustedStorageResponseIssue(res);
    if (res.ok) {
      showToast(trustedStorageIssue ? trustedStorageIssue.message : `Unpaired from ${name || 'peer'} ✕`);
      closeWanWebRTC();
      if (appState.activePeer && appState.activePeer.id === id) {
        appState.activePeer = null;
        renderChatMessages();
      }
      fetchWanState();
    } else if (trustedStorageIssue) {
      showToast(trustedStorageIssue.message);
      fetchWanState();
    }
  } catch (e) {
    showToast("Error unpairing peer");
  }
}

async function toggleInternetMode(enable) {
  try {
    const res = await fetch("/api/wan/toggle", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ enable: enable })
    });
    if (!res.ok) throw new Error("WAN preference was not confirmed");
    const data = await res.json();
    if (!data || Array.isArray(data) || typeof data.internet_mode_enabled !== "boolean") throw new Error("Invalid WAN preference response");
    appState.wanState = data;
    const preferenceIssue = wanPreferenceStorageIssue(data);
    showToast(preferenceIssue ? preferenceIssue.message : (data.internet_mode_enabled ? "Internet WAN Mesh Activated 🌐" : "Internet WAN Mesh Disabled"));
    renderMasterList();
  } catch (e) {
    showToast("Could not confirm WAN settings were saved. Refreshing the current session state.");
    try { await fetchWanState(); } catch (_) {}
  }
}

// These optional fields contain the backend's static local-storage diagnostic.
// An error takes precedence; malformed or empty fields keep the healthy flow.
function wanPreferenceStorageIssue(wan) {
  if (!wan || typeof wan !== "object" || Array.isArray(wan)) return null;
  for (const [field, kind] of [['preference_error', 'error'], ['preference_warning', 'warning']]) {
    const message = wan[field];
    if (typeof message === "string" && message.trim()) return {kind, message};
  }
  return null;
}

// Local trust-file health is independent from WAN preferences and peer trust.
// Polling renders it as text; only an explicit action displays a toast.
function wanTrustedStorageIssue(wan) {
  if (!wan || typeof wan !== "object" || Array.isArray(wan)) return null;
  for (const [field, kind] of [['trusted_storage_error', 'error'], ['trusted_storage_warning', 'warning']]) {
    const message = wan[field];
    if (typeof message === "string" && message.trim()) return {kind, message};
  }
  return null;
}

function wanTrustedStorageResponseIssue(response) {
  if (!response || typeof response.headers?.get !== "function") return null;
  return wanTrustedStorageIssue({
    trusted_storage_error: response.headers.get('X-NearMitra-Trusted-Storage-Error'),
    trusted_storage_warning: response.headers.get('X-NearMitra-Trusted-Storage-Warning')
  });
}

async function setWanDiscoveryMode(mode) {
  try {
    const res = await fetch("/api/wan/mode", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ mode: mode })
    });
    if (!res.ok) throw new Error("WAN preference was not confirmed");
    const data = await res.json();
    if (!data || Array.isArray(data) || typeof data.discovery_mode !== "string") throw new Error("Invalid WAN preference response");
    appState.wanState = data;
      const modeNames = {
        publicRadar: "Public Radar Active 🌐",
        privateGhost: "Ghost / Private Mode Active 👻",
        pinOnly: "PIN Code Only Active 🔢"
      };
      const preferenceIssue = wanPreferenceStorageIssue(data);
      showToast(preferenceIssue ? preferenceIssue.message : (Object.prototype.hasOwnProperty.call(modeNames, data.discovery_mode) ? modeNames[data.discovery_mode] : "Privacy mode updated"));
      renderMasterList();
  } catch (e) {
    showToast("Could not confirm WAN settings were saved. Refreshing the current session state.");
    try { await fetchWanState(); } catch (_) {}
  }
}

async function generateWanPinCode() {
  try {
    showToast("Generating 6-digit PIN code…");
    const res = await fetch("/api/wan/pair-code/generate", { method: "POST" });
    if (res.ok) {
      const codeData = await res.json();
      if (appState.wanState) {
        appState.wanState.active_pair_code = codeData;
      }
      showToast(`Pairing code generated: ${codeData.code} 🔢`);
      renderMasterList();
    } else {
      const errData = await res.json();
      showToast(`Failed: ${errData.error || 'Server error'}`);
    }
  } catch (e) {
    showToast("Error generating pair code");
  }
}

async function cancelWanPinCode() {
  try {
    await fetch("/api/wan/pair-code/cancel", { method: "POST" });
    if (appState.wanState) {
      appState.wanState.active_pair_code = null;
    }
    showToast("Pairing code cancelled");
    renderMasterList();
  } catch (e) {}
}

function copyActiveWanPin(code) {
  if (code) {
    navigator.clipboard.writeText(code).then(() => {
      showToast("📋 PIN code copied to clipboard!");
    }).catch(() => {
      showToast("PIN Code: " + code);
    });
  }
}

function openWanPinCodeModal() {
  const modal = document.getElementById("wanPinCodeModal");
  if (!modal) return;
  const input = document.getElementById("wanPinCodeInput");
  if (input) {
    input.value = "";
    setTimeout(() => input.focus(), 100);
  }
  const msg = document.getElementById("wanPinCodeStatusMsg");
  if (msg) {
    msg.innerText = "";
    msg.style.color = "var(--text-muted)";
  }
  modal.style.display = "flex";
}

function closeWanPinCodeModal() {
  const modal = document.getElementById("wanPinCodeModal");
  if (modal) modal.style.display = "none";
}

async function submitWanPinCode() {
  const input = document.getElementById("wanPinCodeInput");
  const code = (input ? input.value : "").trim();
  const statusMsg = document.getElementById("wanPinCodeStatusMsg");
  const btn = document.getElementById("btnSubmitWanPin");

  if (code.length !== 6 || !/^\d+$/.test(code)) {
    if (statusMsg) {
      statusMsg.innerText = "Please enter a valid 6-digit numeric PIN code";
      statusMsg.style.color = "#EF4444";
    }
    return;
  }

  if (statusMsg) {
    statusMsg.innerText = "Connecting to peer over cloud mesh…";
    statusMsg.style.color = "#818CF8";
  }
  if (btn) btn.disabled = true;

  try {
    const res = await fetch("/api/wan/pair-code/claim", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ code: code })
    });
    const trustedStorageIssue = wanTrustedStorageResponseIssue(res);

    if (res.ok) {
      const dev = await res.json();
      if (statusMsg) {
        statusMsg.innerText = trustedStorageIssue ? trustedStorageIssue.message : `Paired successfully with ${dev.name}! 🎉`;
        statusMsg.style.color = trustedStorageIssue ? "var(--text-muted)" : "var(--primary-emerald)";
      }
      showToast(trustedStorageIssue ? trustedStorageIssue.message : `Paired with ${dev.name}! 🎉`);
      setTimeout(() => {
        closeWanPinCodeModal();
        fetchWanState();
        selectWanPeerForChat(dev.id, dev.name, dev.avatar_emoji, dev.platform);
      }, 500);
    } else {
      const errData = await res.json();
      if (statusMsg) {
        statusMsg.innerText = (errData.error || "Failed to pair with remote device") + (trustedStorageIssue ? ` ${trustedStorageIssue.message}` : "");
        statusMsg.style.color = "#EF4444";
      }
      if (trustedStorageIssue) fetchWanState();
    }
  } catch (e) {
    if (statusMsg) {
      statusMsg.innerText = "Network connection error. Please try again.";
      statusMsg.style.color = "#EF4444";
    }
  } finally {
    if (btn) btn.disabled = false;
  }
}

async function sendDirectWanPairRequest(targetId, name, platform, avatar) {
  try {
    window._connectingWanDeviceId = targetId;
    renderMasterList();
    showToast(`Connecting with ${name}… Please accept on device`);

    const res = await fetch("/api/wan/request/send", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        target_device_id: targetId,
        target_name: name,
        target_platform: platform,
        target_avatar: avatar
      })
    });
    const trustedStorageIssue = wanTrustedStorageResponseIssue(res);

    if (res.ok) {
      const dev = await res.json();
      showToast(trustedStorageIssue ? trustedStorageIssue.message : `Connected & paired with ${dev.name || name}! 🎉`);
      fetchWanState();
      selectWanPeerForChat(dev.id || targetId, dev.name || name, dev.avatar_emoji || avatar, dev.platform || platform);
    } else {
      const errData = await res.json();
      showToast(`Failed: ${errData.error || 'Connection declined'}` + (trustedStorageIssue ? ` ${trustedStorageIssue.message}` : ""));
      if (trustedStorageIssue) fetchWanState();
    }
  } catch (e) {
    showToast("Connection failed or timed out");
  } finally {
    window._connectingWanDeviceId = null;
    renderMasterList();
  }
}

async function respondIncomingPairRequest(accept) {
  if (!_currentIncomingWanRequest) return;
  const req = _currentIncomingWanRequest;
  _handledWanRequests.add(req.request_id);

  const modal = document.getElementById("incomingPairRequestModal");
  if (modal) modal.style.display = "none";

  try {
    const res = await fetch("/api/wan/request/respond", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        request_id: req.request_id,
        from_device_id: req.from_device_id,
        from_device_name: req.from_device_name,
        from_platform: req.from_platform,
        from_avatar: req.from_avatar_emoji,
        accept: accept
      })
    });
    const trustedStorageIssue = wanTrustedStorageResponseIssue(res);
    if (res.ok) {
      showToast(trustedStorageIssue ? trustedStorageIssue.message : (accept ? `Accepted pairing with ${req.from_device_name}! 🎉` : `Declined request from ${req.from_device_name}`));
      fetchWanState();
      if (accept) {
        selectWanPeerForChat(req.from_device_id, req.from_device_name, req.from_avatar_emoji, req.from_platform);
      }
    } else if (trustedStorageIssue) {
      showToast(trustedStorageIssue.message);
      fetchWanState();
    }
  } catch (e) {
    showToast("Error responding to request");
  }
}

function isWanPeerOnline(peerId) {
  if (!peerId) return false;
  if (wanConnectedPeerId === peerId && wanDataChannel && wanDataChannel.readyState === "open") {
    return true;
  }
  const wan = appState.wanState;
  if (!wan) return false;
  const trusted = wan.trusted_devices || [];
  const found = trusted.find(t => t.id === peerId);
  if (found) return !!found.is_online;
  const pub = wan.public_devices || [];
  const pFound = pub.find(p => p.id === peerId);
  if (pFound) return !!pFound.is_online;
  return false;
}

function selectWanPeerForChat(id, name, avatar, platform) {
  const isOnline = resolveChatRoute({id}).mode !== 'offline';
  const wanPeer = {
    id: id,
    name: name,
    ip: "wan://" + id,
    avatar_emoji: avatar || "📱",
    is_online: isOnline,
    is_wan: true,
    platform: platform || "Remote"
  };

  appState.activePeer = wanPeer;
  updateDetailViewForPeer(wanPeer);
  renderMasterList();
  renderChatMessages();
  switchTab('chat', true);

  if (isOnline && resolveChatRoute(wanPeer).mode === 'wan') {
    updateWanChatStatus("Connecting…", "#F59E0B");
    connectWanWebRTC(id, name);
  } else {
    updateWanChatStatus("● Offline", "#94A3B8");
  }
}

// ==========================================================
// WAN WEBRTC STUN/TURN DATA CHANNEL & SIGNALING CONTROLLER
// ==========================================================
const WAN_ICE_SERVERS = [
  { urls: "stun:stun.l.google.com:19302" },
  { urls: "stun:stun1.l.google.com:19302" },
  { urls: "stun:stun2.l.google.com:19302" },
  { urls: "stun:stun.cloudflare.com:3478" },
  { urls: "stun:stun.services.mozilla.com:3478" },
  { urls: "turn:openrelay.metered.ca:80", username: "openrelayproject", credential: "openrelayproject" },
  { urls: "turn:openrelay.metered.ca:443", username: "openrelayproject", credential: "openrelayproject" },
  { urls: "turn:openrelay.metered.ca:443?transport=tcp", username: "openrelayproject", credential: "openrelayproject" },
  { urls: "turn:openrelay.metered.ca:3478", username: "openrelayproject", credential: "openrelayproject" }
];

let wanPeerConnection = null;
let wanDataChannel = null;
let wanActiveSessionId = null;
let wanConnectedPeerId = null;
let wanSessionPollInterval = null;
let wanIncomingPollInterval = null;
let wanReconnectTimer = null;


let wanReceivedBlobs = new Map(); // fileId -> { url, name }

function initWanWebRTC() {
  if (wanIncomingPollInterval) clearInterval(wanIncomingPollInterval);
  wanIncomingPollInterval = setInterval(pollWanIncomingSessions, 3000);
}

function scheduleWanWebRTCReconnect(peerId, peerName) {
  if (wanReconnectTimer) clearTimeout(wanReconnectTimer);
  wanReconnectTimer = setTimeout(() => {
    if (appState.activePeer && appState.activePeer.id === peerId && appState.activePeer.is_wan) {
      if (!wanDataChannel || wanDataChannel.readyState !== "open") {
        updateWanChatStatus("Reconnecting…", "#F59E0B");
        connectWanWebRTC(peerId, peerName);
      }
    }
  }, 2500);
}

async function connectWanWebRTC(peerId, peerName) {
  if (wanConnectedPeerId === peerId && wanDataChannel && wanDataChannel.readyState === "open") {
    return;
  }
  if(wanConnectedPeerId===peerId && wanPeerConnection && ['new','connecting','connected'].includes(wanPeerConnection.connectionState)) return;
  closeWanWebRTC();

  try {
    wanConnectedPeerId = peerId;
    updateWanChatStatus("Connecting…", "#F59E0B");

    wanPeerConnection = new RTCPeerConnection({ iceServers: WAN_ICE_SERVERS });
    const pc = wanPeerConnection;

    // Create Data Channel with label 'nearmitra_wan_dc' matching Flutter app
    const dc = pc.createDataChannel("nearmitra_wan_dc", { ordered: true });
    wanDataChannel = dc;
    setupWanDataChannel(dc, peerId, peerName);

    // Local ICE Candidate handler
    pc.onicecandidate = (event) => {
      if (event.candidate && wanActiveSessionId) {
        fetch("/api/wan/session/candidate", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            session_id: wanActiveSessionId,
            role: "caller",
            candidate: {
              candidate: event.candidate.candidate,
              sdpMid: event.candidate.sdpMid || "0",
              sdpMLineIndex: event.candidate.sdpMLineIndex || 0
            }
          })
        }).catch(() => {});
      }
    };

    // Create Offer
    const offer = await pc.createOffer();
    await pc.setLocalDescription(offer);

    // Create signaling session in Firebase
    const sId = "s_" + Date.now();
    wanActiveSessionId = sId;

    const res = await fetch("/api/wan/session/create", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        session_id: sId,
        receiver_id: peerId,
        offer: { type: offer.type, sdp: offer.sdp }
      })
    });

    if (!res.ok) {
      if (isWanPeerOnline(peerId)) {
        updateWanChatStatus("Reconnecting…", "#F59E0B");
        scheduleWanWebRTCReconnect(peerId, peerName);
      } else {
        updateWanChatStatus("● Offline", "#94A3B8");
      }
      return;
    }

    // Start polling for Answer SDP and Receiver Candidates
    let pollCount = 0;
    let answerSet = false;
    if (wanSessionPollInterval) clearInterval(wanSessionPollInterval);

    wanSessionPollInterval = setInterval(async () => {
      pollCount++;
      if (pollCount > 35) {
        clearInterval(wanSessionPollInterval);
        if (!wanDataChannel || wanDataChannel.readyState !== "open") {
          if (isWanPeerOnline(peerId)) {
            updateWanChatStatus("Reconnecting…", "#F59E0B");
            scheduleWanWebRTCReconnect(peerId, peerName);
          } else {
            updateWanChatStatus("● Offline", "#94A3B8");
          }
        }
        return;
      }

      try {
        const sRes = await fetch(`/api/wan/session/get?id=${encodeURIComponent(sId)}`);
        if (sRes.ok) {
          const sData = await sRes.json();
          if (sData && sData.answer && !answerSet && pc.signalingState !== "closed") {
            answerSet = true;
            await pc.setRemoteDescription(new RTCSessionDescription(sData.answer));
            updateWanChatStatus("Connecting…", "#F59E0B");
          }

          // Add receiver candidates
          if (sData && sData.candidates && sData.candidates.receiver && pc.remoteDescription) {
            const cands = sData.candidates.receiver;
            for (const k in cands) {
              const c = cands[k];
              if (c && c.candidate) {
                try {
                  await pc.addIceCandidate(new RTCIceCandidate(c));
                } catch (_) {}
              }
            }
          }
        }
      } catch (_) {}
    }, 1200);

  } catch (err) {
    if (isWanPeerOnline(peerId)) {
      updateWanChatStatus("Reconnecting…", "#F59E0B");
      scheduleWanWebRTCReconnect(peerId, peerName);
    } else {
      updateWanChatStatus("● Offline", "#94A3B8");
    }
  }
}

async function pollWanIncomingSessions() {
  try {
    const res = await fetch("/api/wan/session/incoming");
    if (!res.ok) return;
    const sessions = await res.json();
    if (!sessions || sessions.length === 0) return;

    for (const s of sessions) {
      if (wanActiveSessionId === s.sessionId || (wanDataChannel && wanDataChannel.readyState === "open")) {
        continue;
      }
      await acceptWanIncomingSession(s);
      break;
    }
  } catch (_) {}
}

async function acceptWanIncomingSession(session) {
  closeWanWebRTC();
  try {
    wanActiveSessionId = session.sessionId;
    wanConnectedPeerId = session.callerId;

    wanPeerConnection = new RTCPeerConnection({ iceServers: WAN_ICE_SERVERS });
    const pc = wanPeerConnection;

    pc.ondatachannel = (e) => {
      wanDataChannel = e.channel;
      setupWanDataChannel(e.channel, session.callerId, session.callerName);
    };

    pc.onicecandidate = (event) => {
      if (event.candidate && wanActiveSessionId) {
        fetch("/api/wan/session/candidate", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            session_id: wanActiveSessionId,
            role: "receiver",
            candidate: {
              candidate: event.candidate.candidate,
              sdpMid: event.candidate.sdpMid || "0",
              sdpMLineIndex: event.candidate.sdpMLineIndex || 0
            }
          })
        }).catch(() => {});
      }
    };

    // Set Remote Offer
    await pc.setRemoteDescription(new RTCSessionDescription(session.offer));

    // Create Answer
    const answer = await pc.createAnswer();
    await pc.setLocalDescription(answer);

    // Accept session
    await fetch("/api/wan/session/accept", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        session_id: session.sessionId,
        answer: { type: answer.type, sdp: answer.sdp }
      })
    });

    // Poll caller candidates
    let cPollCount = 0;
    const candInterval = setInterval(async () => {
      cPollCount++;
      if (cPollCount > 30 || pc.signalingState === "closed") {
        clearInterval(candInterval);
        return;
      }
      try {
        const sRes = await fetch(`/api/wan/session/get?id=${encodeURIComponent(session.sessionId)}`);
        if (sRes.ok) {
          const sData = await sRes.json();
          if (sData && sData.candidates && sData.candidates.caller && pc.remoteDescription) {
            const cands = sData.candidates.caller;
            for (const k in cands) {
              const c = cands[k];
              if (c && c.candidate) {
                try {
                  await pc.addIceCandidate(new RTCIceCandidate(c));
                } catch (_) {}
              }
            }
          }
        }
      } catch (_) {}
    }, 1200);

  } catch (err) {
    console.error("Accept session error:", err);
  }
}

function setupWanDataChannel(dc, peerId, peerName) {
  let currentWanReceivingFile = null;
  try {
    dc.binaryType = "arraybuffer";
  } catch (_) {}

  dc.onopen = () => {
    updateWanChatStatus("● Connected", "#10B981");
    try {
      dc.send(JSON.stringify({
        type: "handshake_syn",
        deliveryAck: true,
        senderId: (appState.wanState && appState.wanState.my_device_id) || "windows_peer"
      }));
    } catch (_) {}
  };

  dc.onclose = () => {
    if (isWanPeerOnline(peerId)) {
      updateWanChatStatus("Reconnecting…", "#F59E0B");
      scheduleWanWebRTCReconnect(peerId, peerName);
    } else {
      updateWanChatStatus("● Offline", "#94A3B8");
    }
  };

  const receiveMessage = async (event) => {
    // 1. Binary chunk received for file transfer
    if (event.data instanceof ArrayBuffer || event.data instanceof Blob) {
      let arrayBuffer = event.data;
      if (event.data instanceof Blob) {
        arrayBuffer = await event.data.arrayBuffer();
      }

      if (currentWanReceivingFile) {
        currentWanReceivingFile.chunks.push(arrayBuffer);
        currentWanReceivingFile.bytesReceived += arrayBuffer.byteLength;

        const total = currentWanReceivingFile.fileSize || 1;
        const progress = Math.min(100, Math.round((currentWanReceivingFile.bytesReceived / total) * 100));
        updateFileProgressInUI(currentWanReceivingFile.fileId, progress);
      }
      return;
    }

    // 2. JSON control or text messages
    try {
      const data = typeof event.data === 'string' ? JSON.parse(event.data) : null;
      if (!data) return;

      const rawType = (data.type || '').toString();
      const msgType = rawType.toUpperCase().replace(/_/g, '');

      if (msgType==='HANDSHAKESYN' || msgType==='HANDSHAKEACK') {
        dc.deliveryAck=data.deliveryAck===true;dc.handshakeReceived=true;
        if(msgType==='HANDSHAKESYN') dc.send(JSON.stringify({type:'handshake_ack',deliveryAck:true}));
        return;
      }
      if(msgType==='DELIVERYACK') {
        const pending=wanDeliveryWaiters.get(dc)?.get(data.id);
        if(pending) pending.resolve(data.status==='delivered');
        return;
      }
      // Handle ping
      if (msgType === 'PING') {
        try { dc.send(JSON.stringify({ protocolVersion: 1, type: 'PONG', timestamp: Date.now() })); } catch (_) {}
        return;
      }

      // Handle typing control from Flutter (WanDataMessage.control('typing', ...))
      if (msgType === 'CONTROL') {
        const payload = data.payload || {};
        if(payload.action==='reaction') {
          const msg=NearMitraChat.findUnique(appState.messages,payload.messageId,m=>m.peer_id===peerId && !m.is_ai && !m.isAi);
          if(msg) {
            const emoji=payload.reaction || '';
            const response=await fetch('/api/chat/react',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({incoming:true,peer_id:peerId,msg_id:msg.id,emoji})});
            if(!response.ok) throw new Error(await response.text());
            msg.reaction=emoji;savePersistedMessages();renderChatMessages();
          }
          return;
        }
        if (payload.action === 'typing') {
          setRemotePeerTyping(peerId,payload.isTyping === true);
          return;
        }
      }
      if (msgType === 'TYPING') {
        setRemotePeerTyping(peerId,(data.payload?.isTyping ?? data.isTyping) === true);
        return;
      }

      // Handle File Meta (Start of incoming file / photo transfer from Flutter mobile)
      if (msgType === 'FILEMETA') {
        const payload = data.payload || {};
        const fileId = payload.transferId || payload.fileId || ("f_" + Date.now());
        const fileName = payload.fileName || payload.name || "received_file";
        const fileSize = payload.fileSize || payload.size || 0;

        currentWanReceivingFile = {
          fileId: fileId,
          fileName: fileName,
          fileSize: fileSize,
          bytesReceived: 0,
          folder: payload.folder === true,
          isForwarded:payload.isForwarded===true,
          chunks: []
        };

        const incomingFileMsg = {
          id: fileId,
          peer_id: peerId,
          peer_ip: "wan://" + peerId,
          sender: peerName || "Peer",
          text: "",
          mine: false,
          at: new Date(),
          attachment: {
            name: fileName,
            size: formatBytes(fileSize),
            type: getFileType(fileName),
            progress: 0,
            status: "Downloading"
          },
          status: "Downloading",
          is_wan: true,
          reactions: {}
        };
        if(!NearMitraChat.upsert(appState.messages,incomingFileMsg)) {
          currentWanReceivingFile=null;
          dc.send(JSON.stringify({type:'delivery_ack',id:fileId,status:'failed'}));
          showToast('File message ID is ambiguous in this conversation');return;
        }
        savePersistedMessages();
        renderChatMessages();
        showToast(`📥 Receiving ${fileName} (${formatBytes(fileSize)}) from ${peerName || 'Phone'}…`);
        return;
      }

      // Handle File End (Completed incoming file transfer)
      if (msgType === 'FILEEND') {
        const file=currentWanReceivingFile;
        if (!file) return;
        currentWanReceivingFile=null;
        const msg=NearMitraChat.findInContext(appState.messages,{id:file.fileId,peer_id:peerId,mine:false});
        try {
          if(!msg) throw new Error('File message not found or ambiguous');
          if (file.bytesReceived!==file.fileSize) throw new Error('Incomplete file transfer');
          const form=new FormData();
          form.append('file',new Blob(file.chunks),file.fileName);
          form.append('message',JSON.stringify({id:file.fileId,peer_id:peerId,peer_ip:'wan://'+peerId,
            sender:peerName || 'Peer',is_forwarded:file.isForwarded,file_name:file.fileName,file_size:file.fileSize,kind:file.folder?'folder':'file',at:new Date().toISOString(),is_wan:true}));
          const response=await fetch('/api/chat/receive-file',{method:'POST',body:form});
          if (!response.ok) throw new Error(await response.text());
          const stored=NearMitraChat.normalize(await response.json());
          if (msg) Object.assign(msg,stored);
          dc.send(JSON.stringify({type:'delivery_ack',id:file.fileId,status:'delivered'}));
          showToast('Received '+file.fileName);
        } catch(error) {
          if (msg) {msg.status='Failed';if(msg.attachment) msg.attachment.status='Failed';}
          dc.send(JSON.stringify({type:'delivery_ack',id:file.fileId,status:'failed'}));
          showToast('File could not be saved: '+error.message);
        }
        savePersistedMessages();renderChatMessages();return;
      }

      // Handle Text message
      if (msgType === "TEXT") {
        const text = (data.payload && data.payload.text) || data.text || "";
        if (text) {
          const msgId = data.id || ("msg_" + Date.now());
          const incomingMsg = {
            id: msgId,
            peer_id: peerId,
            peer_ip: "wan://" + peerId,
            sender: peerName || "Peer",
            text: text,
            ...chatWireMetadata(data.payload || data),
            mine: false,
            at: new Date(data.timestamp || Date.now()),
            status: "Delivered",
            is_wan: true,
            reactions: {}
          };
          if(!NearMitraChat.upsert(appState.messages.map(message=>({...message})),incomingMsg)) {
            dc.send(JSON.stringify({type:'delivery_ack',id:msgId,status:'failed'}));
            showToast('Message ID is ambiguous in this conversation');return;
          }
          let saved;
          try {saved=await fetch('/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(incomingMsg)});} catch (_) {}
          if(!saved?.ok || !NearMitraChat.upsert(appState.messages,incomingMsg)) {
            dc.send(JSON.stringify({type:'delivery_ack',id:msgId,status:'failed'}));
            showToast('Incoming message could not be saved. Existing messages have been kept.');return;
          }
          savePersistedMessages();
          renderChatMessages();
          showToast(`💬 ${peerName || 'WAN Peer'}: ${text.slice(0, 30)}`);
          dc.send(JSON.stringify({type:'delivery_ack',id:msgId,status:'delivered'}));

        }
      }
    } catch (e) {}
  };
  let pending=Promise.resolve();
  dc.onmessage = event => {
    pending=pending.then(()=>receiveMessage(event)).catch(error=>console.error('Incoming WAN message failed',error));
  };
}


function updateWanChatStatus(text, color) {
  const el = document.getElementById("chatHeaderStatus");
  if (el && appState.activePeer && appState.activePeer.is_wan &&
      resolveChatRoute(appState.activePeer).mode === 'wan' &&
      NearMitraChat.canonical(appState.activePeer.id,chatDeviceLinks) === wanConnectedPeerId) {
    el.innerHTML = `<span style="color:${color || '#818CF8'}; font-weight:600;">${escapeHTML(text)}</span>`;
  }
}

function closeWanWebRTC() {
  if (wanSessionPollInterval) {
    clearInterval(wanSessionPollInterval);
    wanSessionPollInterval = null;
  }
  if (wanDataChannel) {
    try { wanDataChannel.onclose=null;wanDataChannel.close(); } catch (_) {}
    wanDataChannel = null;
  }
  if (wanPeerConnection) {
    try { wanPeerConnection.close(); } catch (_) {}
    wanPeerConnection = null;
  }
  if (wanActiveSessionId) {
    fetch("/api/wan/session/delete", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ session_id: wanActiveSessionId })
    }).catch(() => {});
    wanActiveSessionId = null;
  }
}

async function ensureWanChannel(peerId, peerName) {
 if (wanConnectedPeerId===peerId && wanDataChannel?.readyState==='open') return wanDataChannel;
 await connectWanWebRTC(peerId,peerName || 'Peer');
 const started=Date.now();
 while (Date.now()-started<40000) {
  if (!appState.wanState?.internet_mode_enabled) throw new Error('Internet mode is disabled');
  if (wanConnectedPeerId===peerId && wanDataChannel?.readyState==='open') return wanDataChannel;
  await new Promise(resolve=>setTimeout(resolve,100));
 }
 throw new Error('Connection timed out');
}
async function sendWanChatMessage(targetId,text,msgId,metadata={}) {
 if(appState.chatStorageError)throw new Error(chatHistoryWarningMessage());
 const message={...metadata,id:msgId,peer_id:targetId,peer_ip:'wan://'+targetId,sender:'Windows Host',text,mine:true,at:new Date().toISOString(),status:'Sending',is_wan:true};
 const initial=await fetch('/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(message)});
 if(!initial.ok)throw new Error('Chat history could not be saved. Nothing was sent.');
 try {
  const dc=await ensureWanChannel(targetId,'Peer');
  await sendConfirmedWan(dc,{id:msgId,type:'text',timestamp:Date.now(),payload:{text,replyToId:metadata.reply_to_id,replyToSender:metadata.reply_to_sender,replyToText:metadata.reply_to_text,isForwarded:metadata.is_forwarded===true}},msgId);
  const response=await fetch('/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({...message,status:'Sent'})});
  if(!response.ok)throw new Error('final history save failed');
 } catch (_) {
  const error=new Error('Delivery or local saving could not be confirmed. Check this conversation before sending again.');
  error.deliveryUncertain=true;
  throw error;
 }
}

// -----------------------------------------------------------------------------
// WAN WEBRTC FILE STREAMING SENDER & PROGRESS CONTROLLER
// -----------------------------------------------------------------------------
async function streamFileOverWanInternal(file, peerId, peerName, folder = false, metadata={}) {
  if (!allowChatHistoryAction()) return;
  if (!file) return;

  const fileId = "f_" + Date.now();
  const chunkSize = 64 * 1024; // 64 KB chunk matching Flutter
  const totalChunks = Math.ceil(file.size / chunkSize);

  // 1. Create file message with initial sending progress
  const fileMsg = {
    ...metadata,
    kind:folder?'folder':'file',file_name:file.name,file_size:file.size,
    id: fileId,
    peer_id: peerId,
    peer_ip: "wan://" + peerId,
    sender: "Windows Host",
    text: "",
    mine: true,
    at: new Date(),
    attachment: {
      name: file.name,
      size: formatBytes(file.size),
      type: getFileType(file.name),
      bytesTransferred: 0,
      totalBytes: file.size,
      progress: 0,
      status: "Sending"
    },
    status: "Sending",
    is_wan: true,
    reactions: {}
  };
  // Cache once before a channel is acquired or any peer receives bytes. Reuse
  // the saved path for the final status update instead of uploading twice.
  try {
    let saved;
    if(metadata.file_path) {
      saved=await fetch('/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({...fileMsg,at:new Date(fileMsg.at).toISOString()})});
    } else {
      const form=new FormData();form.append('file',file,file.name);
      form.append('message',JSON.stringify({...fileMsg,attachment:undefined,at:new Date(fileMsg.at).toISOString()}));
      saved=await fetch('/api/chat/cache-attachment',{method:'POST',body:form});
    }
    if(!saved.ok)throw new Error('initial history save failed');
    const stored=await saved.json();
    if(stored.file_path)fileMsg.file_path=stored.file_path;
  } catch (_) {showToast('Attachment could not be saved. Nothing was sent.');return;}
  appState.messages.push(fileMsg);
  savePersistedMessages();
  renderChatMessages();
  showToast(`📤 Sending ${file.name} (${formatBytes(file.size)})…`);

  const updateFileState=(status,progress={})=>{
    const current=NearMitraChat.findInContext(appState.messages,fileMsg);
    if(!current)return false;
    if(status)fileMsg.status=current.status=status;
    fileMsg.attachment={...fileMsg.attachment,...progress,...(status?{status}:{})};
    current.attachment={...current.attachment,...progress,...(status?{status}:{})};
    return true;
  };
  const uncertain=()=>{
    updateFileState('Delivery uncertain');
    savePersistedMessages();renderChatMessages();
    showToast('Delivery or local saving could not be confirmed. Check this conversation before sending again.');
  };
  let channel;
  try {channel=await ensureWanChannel(peerId,peerName);}
  catch (_) {uncertain();return;}

  // 2. Send File Meta
  try {
    channel.send(JSON.stringify({
      id: "meta_" + fileId,
      type: "fileMeta",
      timestamp: Date.now(),
      payload: {
        transferId: fileId,
        folder: folder,isForwarded:metadata.is_forwarded===true,
        fileName: file.name,
        fileSize: file.size,
        mimeType: file.type || "application/octet-stream",
        chunkSize: chunkSize,
        totalChunks: totalChunks,
        checksum: ""
      }
    }));
  } catch (err) {
    uncertain();
    return;
  }

  // 3. Stream binary chunks with backpressure
  let offset = 0;
  while (offset < file.size) {
    if (!channel || channel.readyState !== "open") {
      uncertain();
      return;
    }

    while (channel.bufferedAmount > 1024 * 1024) {
      if(channel.readyState!=='open') {uncertain();return;}
      await new Promise(r => setTimeout(r, 10));
    }

    let buffer;
    try {buffer=await file.slice(offset, offset + chunkSize).arrayBuffer();}
    catch (_) {uncertain();return;}
    try {
      channel.send(buffer);
    } catch (err) {
      uncertain();
      return;
    }

    offset += buffer.byteLength;
    const progress = Math.min(100, Math.round((offset / file.size) * 100));
    updateFileState(null,{progress,bytesTransferred:offset});
    updateFileProgressInUI(fileId, progress);

    if (offset % (chunkSize * 4) === 0) {
      await new Promise(r => setTimeout(r, 4));
    }
  }

  try {
    await sendConfirmedWan(channel,{id:'end_'+fileId,type:'fileEnd',timestamp:Date.now(),payload:{transferId:fileId}},fileId);
  } catch(error) {
    uncertain();return;
  }

  try {
    const saved=await fetch('/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({...fileMsg,status:'Sent',attachment:{...fileMsg.attachment,status:'Sent',progress:100},at:new Date(fileMsg.at).toISOString()})});
    if(!saved.ok)throw new Error('final history save failed');
  } catch (_) {uncertain();return;}
  if(!updateFileState('Sent',{progress:100})) {uncertain();return;}
  savePersistedMessages();renderChatMessages();
  showToast(`✅ Sent ${file.name} successfully!`);
  return fileMsg;
}

// -----------------------------------------------------------------------------
// HELPER UTILITIES FOR ATTACHMENTS, FORMATTING & PROGRESS
// -----------------------------------------------------------------------------
function formatBytes(bytes) {
  if (!bytes || bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

function getFileType(fileName) {
  const ext = (fileName || '').split('.').pop().toLowerCase();
  if (['jpg', 'jpeg', 'png', 'gif', 'webp', 'svg', 'bmp'].includes(ext)) return 'image';
  if (['mp4', 'mov', 'avi', 'mkv', 'webm', '3gp'].includes(ext)) return 'video';
  if (['mp3', 'wav', 'aac', 'm4a', 'flac', 'ogg'].includes(ext)) return 'audio';
  if (['pdf', 'doc', 'docx', 'xls', 'xlsx', 'ppt', 'pptx', 'txt', 'csv'].includes(ext)) return 'doc';
  if (['zip', 'rar', '7z', 'tar', 'gz', 'apk', 'exe'].includes(ext)) return 'archive';
  return 'file';
}

function updateFileProgressInUI(fileId, progress) {
  const msg=NearMitraChat.findUnique(appState.messages,fileId);
  if(!msg) return;
  const metaEl = document.getElementById(`att_meta_${fileId}`);
  const progEl = document.getElementById(`att_prog_${fileId}`);
  if (metaEl) {
    const sizeStr = (msg && msg.attachment && msg.attachment.size) || '';
    const isMine = msg ? msg.mine : true;
    metaEl.innerText = `${sizeStr} • ${isMine ? 'Sending' : 'Downloading'} (${progress}%)`;
  }
  if (progEl) {
    progEl.style.width = `${progress}%`;
  }
}

function handleAttachmentClick(msgId) {
  const stored=NearMitraChat.findUnique(appState.messages,msgId);
  if(!stored && appState.messages.some(m=>m.id===msgId)) {showToast('Message ID is ambiguous; attachment was not opened');return;}
  if(stored && stored.file_path) {openFile(stored.file_path);return;}
  const received = wanReceivedBlobs.get(msgId);
  if (received) {
    const a = document.createElement('a');
    a.href = received.url;
    a.download = received.name || 'download';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    showToast(`Saving ${received.name}…`);
    return;
  }
  openSaveDirectory();
}

function handleChatDragOver(e) {
  e.preventDefault();
  const overlay = document.getElementById("chatDropOverlay");
  if (overlay) overlay.style.display = "flex";
}

function handleChatDragLeave(e) {
  e.preventDefault();
  const overlay = document.getElementById("chatDropOverlay");
  if (overlay) overlay.style.display = "none";
}

async function handleChatDrop(e) {
  e.preventDefault();
  e.stopPropagation();
  const overlay = document.getElementById("chatDropOverlay");
  if (overlay) overlay.style.display = "none";

  const targetPeer = appState.activePeer;
  if (!targetPeer) {
    showToast("Please select a device first");
    return;
  }
  const files = Array.from(e.dataTransfer?.files || []);
  if (files.length === 0) {
    showToast("No files detected in drop.");
    return;
  }
  // Resolve once so changing the active chat cannot redirect a dropped batch.
  const route = resolveChatRoute(targetPeer);
  if (route.mode === 'offline') {
    showToast(`${targetPeer.name || 'Selected device'} is offline. Open NearMitra on that device and reconnect.`);
    return;
  }
  for (const file of files) {
    if (route.mode === 'wan') {
      await streamFileOverWan(file, route.id, targetPeer.name);
    } else {
      await uploadDroppedFileToPeer(file, route.nearby.ip, route.nearby.id);
    }
  }
}

async function uploadDroppedFileToPeer(file, targetIP, peerID = '') {
  if (!allowChatHistoryAction()) return;
  if (!targetIP) {
    showToast('Selected device is offline. Reconnect before sending files.');
    return;
  }
  const form = new FormData();
  form.append('file', file, file.name);
  showToast(`Sending "${file.name}"...`);
  try {
    const response = await fetch('/api/send-file-upload?ip=' + encodeURIComponent(targetIP)+'&peer_id='+encodeURIComponent(peerID), {method:'POST', body:form});
    if (!response.ok) throw new Error(await response.text());
    const data = await response.json();
    if (data.error) throw new Error(data.error);
    acceptSentAttachment(data);
  } catch (error) {
    showToast('File could not be sent: ' + error.message);
  }
}

let chatDeviceLinks = {};
try { chatDeviceLinks = JSON.parse(localStorage.getItem('nearmitra_chat_device_links') || '{}'); } catch (_) {}
function resolveChatRoute(peer) {
 NearMitraChat.learn(appState.peers, chatDeviceLinks);
 localStorage.setItem('nearmitra_chat_device_links',JSON.stringify(chatDeviceLinks));
 return NearMitraChat.resolve(peer,appState.peers,appState.wanState,chatDeviceLinks,
  wanDataChannel && wanDataChannel.readyState==='open' ? wanConnectedPeerId : null);
}
let chatOutboxBusy = false;
async function flushChatOutbox() {
 if (chatOutboxBusy || appState.chatStorageError) return;
 chatOutboxBusy=true;
 try {
  for (const msg of appState.messages.filter(m => m.mine && m.status==='Queued' && !m.attachment)) {
   const peer={id:msg.peer_id,name:msg.peer_name || 'Peer',ip:msg.peer_ip};
   const route=resolveChatRoute(peer);
   if (route.mode==='offline') continue;
   msg.status='Sending'; renderChatMessages();
   try {
    let delivered=false;
    if (route.nearby) {
     let response;
     try {
      response=await fetch('/api/chat/send',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({...msg,peer_ip:route.nearby.ip,is_wan:false})});
     } catch (_) {
      // A lost response cannot establish whether the local request delivered.
      // Keep this message out of automatic LAN retries and WAN fallback.
      const error=new Error('Delivery or local saving could not be confirmed. Check this conversation before sending again.');
      error.deliveryUncertain=true;throw error;
     }
     if(response.status===500) {
      const error=new Error('Delivery or local saving could not be confirmed. Check this conversation before sending again.');
      error.deliveryUncertain=true;throw error;
     }
     delivered=response.ok;
    }
    if (!delivered && route.internet && appState.wanState.internet_mode_enabled) {
     await sendWanChatMessage(route.internet.id,msg.text,msg.id,msg);
     delivered=true;
    }
   const current=NearMitraChat.findInContext(appState.messages,msg);
   if(current)current.status=delivered?'Sent':'Queued';
   } catch(error) {
    const current=NearMitraChat.findInContext(appState.messages,msg);
    if(current)current.status=error.deliveryUncertain?'Delivery uncertain':'Queued';
    if(error.deliveryUncertain)showToast('Delivery or local saving could not be confirmed. Check this conversation before sending again.');
    else console.warn('Chat delivery deferred',error);
   }
   savePersistedMessages(); renderChatMessages();
  }
 } finally { chatOutboxBusy=false; }
}
setInterval(flushChatOutbox,3000);

// A delivery acknowledgement belongs to the exact WebRTC channel. A matching
// message ID arriving through another peer/channel cannot consume its waiter.
const wanDeliveryWaiters=new WeakMap();
async function sendConfirmedWan(channel,message,id) {
 const start=Date.now();
 while(!channel.handshakeReceived && Date.now()-start<2000) {await new Promise(resolve=>setTimeout(resolve,25));}
 let timer,pending;
 let waiters=wanDeliveryWaiters.get(channel);
 if(!waiters) {waiters=new Map();wanDeliveryWaiters.set(channel,waiters);}
 if(waiters.has(id)) throw new Error('A delivery confirmation for this message is already pending');
 const confirmation=channel.deliveryAck ? new Promise((resolve,reject)=>{
  pending={resolve};waiters.set(id,pending);
  timer=setTimeout(()=>reject(new Error('Receiver did not confirm delivery')),60000);
 }) : Promise.resolve(true);
 try {
  channel.send(JSON.stringify(message));
  if(!await confirmation) throw new Error('Receiver could not save the transfer');
 } finally {clearTimeout(timer);if(pending && waiters.get(id)===pending)waiters.delete(id);}
}

let wanFileSendQueue=Promise.resolve();
function streamFileOverWan(file,peerId,peerName,folder=false) {
 const send=wanFileSendQueue.then(()=>streamFileOverWanInternal(file,peerId,peerName,folder));
 wanFileSendQueue=send.catch(error=>showToast(error.message));
 return send;
}

async function callRequest(path,body,scopedHeaders) {
 const delivery=scopedHeaders || (path==='/api/cctv/signal' || path.startsWith('/api/call/') ? await streamSignalHeaders() : {});
 const response=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json',...delivery},body:JSON.stringify(body || {}),signal:globalThis.AbortSignal?.timeout?.(5000)});
 if(!response.ok)throw new Error(await response.text());
}
function callElement(id){return document.getElementById(id);}
function callText(id,text){const element=callElement(id);if(element)element.innerText=text;}
function callDisplay(id,display){const element=callElement(id);if(element)element.style.display=display;}
const pcAudioCapture=new NearMitraAudioCapture({
 media:{getUserMedia:constraints=>navigator.mediaDevices.getUserMedia(constraints),getDisplayMedia:constraints=>navigator.mediaDevices.getDisplayMedia(constraints),enumerateDevices:()=>navigator.mediaDevices.enumerateDevices()},
 createStream:tracks=>new MediaStream(tracks),createAudioContext:()=>new AudioContext(),
 onSourceEnded:(message,stream)=>{showToast(message);if(desktopCall.session?.stream===stream)desktopCall.stop(true).catch(error=>console.warn(error));}
});
let callAudioStatsTimer=null;
async function updateCallAudioStats(){
 const session=desktopCall.session;if(!session?.pc?.getStats)return;
 try{
  const report=await session.pc.getStats();if(desktopCall.session!==session)return;
  let sent=0,received=0,input=null;
  report.forEach(stat=>{
   const audio=stat.kind==='audio' || stat.mediaType==='audio';
   if(audio && stat.type==='outbound-rtp' && !stat.isRemote)sent+=stat.bytesSent || 0;
   if(audio && stat.type==='inbound-rtp' && !stat.isRemote){
    received+=stat.bytesReceived || 0;
    if(session.mode==='listen'){
     const level=stat.audioLevel;
     callText('remoteMicLevelText',level===undefined?'Audio received':level>0?(20*Math.log10(level)).toFixed(1)+' dBFS':'Silent');
     const bar=callElement('remoteMicLevelBar');if(bar)bar.style.width=(level===undefined?0:Math.min(100,Math.max(0,level)*100))+'%';
    }
   }
   if(audio && stat.type==='media-source' && stat.audioLevel!==undefined)input=stat.audioLevel;
  });
  callText('audioCastStreamStats','Sent '+Math.round(sent/1024)+' KB • Received '+Math.round(received/1024)+' KB');
  const source=session.mode==='listen'?'Listening to phone mic':session.sourceLabel || 'PC microphone';
  callText('callAudioStatus',(session.mediaWarnings?.length?session.mediaWarnings.join(' ')+' • ':'')+source+' • Sent '+Math.round(sent/1024)+' KB • Received '+Math.round(received/1024)+' KB'+(input===null?'':input<0.00001?' • No source audio detected':' • Input active'));
 }catch(error){console.warn('Audio statistics unavailable',error);}
}
function startCallAudioStats(){
 if(callAudioStatsTimer)clearInterval(callAudioStatsTimer);
 callAudioStatsTimer=setInterval(updateCallAudioStats,1000);updateCallAudioStats();
}
const desktopCall=new NearMitraCall({
 prepare:async(peer,session)=>{session.deliveryHeaders=await getStreamSignalFeed()?.begin(peer.ip,'call_invite') || {};if(desktopCall.session!==session)getStreamSignalFeed()?.release(session.deliveryHeaders,peer.ip,'call_invite');},
 releaseDelivery:session=>getStreamSignalFeed()?.release(session.deliveryHeaders,session.peer.ip,'call_invite'),
 createPeerConnection:config=>new RTCPeerConnection(config),
 getUserMedia:async constraints=>{
  const session=desktopCall.session;
  const source=session?.mode==='broadcast' && !session.incoming ? callElement('pcAudioSource')?.value || 'mic' : 'mic';
  if(desktopCall.session)desktopCall.session.sourceLabel=source==='both'?'PC microphone + system audio':source==='system'?'System audio':'PC microphone';
  const stream=await pcAudioCapture.capture(constraints,source,callElement('pcMicrophoneDevice')?.value || '');
  if(session){if(!stream.getAudioTracks().length)session.sourceLabel='Receiving phone audio only';session.mediaWarnings=pcAudioCapture.warnings.get(stream) || [];if(session.mediaWarnings.length)showToast(session.mediaWarnings.join(' '));}
  return stream;
 },
 getDisplayMedia:constraints=>navigator.mediaDevices.getDisplayMedia(constraints),
 onMedia:session=>syncCallMedia(session),
 createStream:tracks=>new MediaStream(tracks),
 releaseMedia:stream=>pcAudioCapture.release(stream),
 invite:(peer,video,session)=>callRequest('/api/call/invite',{target_ip:peer.ip,peer_id:peer.id,peer_name:peer.name,is_video:video},session.deliveryHeaders),
 answer:(peer,session)=>callRequest('/api/call/answer',null,session.deliveryHeaders),
 end:(peer,session)=>callRequest('/api/call/end',null,session.deliveryHeaders || {}),
 sendSignal:(ip,header,session)=>callRequest('/api/cctv/signal',{target_ip:ip,...header},session.deliveryHeaders),
 onLocal:stream=>{localMediaStream=stream;peerConnection=desktopCall.session?.pc;const video=callElement('localVideo');if(video)video.srcObject=stream;},
 onRemote:stream=>{
  let audio=callElement('remoteCallAudio');
  if(!audio){audio=document.createElement('audio');audio.id='remoteCallAudio';audio.autoplay=true;document.body.appendChild(audio);}
  audio.srcObject=stream;audio.muted=false;audio.play().catch(()=>showToast('Click the call window to enable audio playback'));
  const video=callElement('remoteVideo');if(video){video.srcObject=stream;video.muted=true;video.play().catch(()=>{});}
  syncCallMedia(desktopCall.session);
 },
 onError:error=>showToast(error.message),
 onState:(state,session)=>{
  syncIotAudioState(state,session);
  isCallActive=state!=='ended';appState.voice.active=state==='connected';
  if(state==='ended'){
   if(callAudioStatsTimer)clearInterval(callAudioStatsTimer);callAudioStatsTimer=null;callText('callAudioStatus','Audio stopped');
   isScreenSharing=false;
   localMediaStream=null;peerConnection=null;appState._ringingShown=false;hideIncomingCallOverlay();
   if(callDurationInterval)clearInterval(callDurationInterval);callDurationInterval=null;
   if(equalizerInterval)clearInterval(equalizerInterval);equalizerInterval=null;
   ['localVideo','remoteVideo','remoteCallAudio'].forEach(id=>{const element=callElement(id);if(element)element.srcObject=null;});
   callDisplay('voiceDashboardView','flex');callDisplay('voiceActiveCallView','none');callText('callPeerStatus','Call ended');return;
  }
  if(session){
   if(!callElement('callAudioStatus')){const status=document.createElement('p');status.id='callAudioStatus';status.setAttribute('role','status');const parent=callElement('voiceActiveCallView');if(parent)parent.appendChild(status);}
   callText('callPeerTitle',session.peer.name);callDisplay('voiceDashboardView','none');callDisplay('voiceActiveCallView','flex');}
  if(session?.mediaWarnings?.length)callText('callAudioStatus',session.mediaWarnings.join(' '));
  callText('callPeerStatus',({permissions:'Requesting microphone/camera permission…',ringing:'Ringing…',connecting:'Connecting…',connected:'Connected'})[state] || state);
  syncCallMedia(session);
  if(state==='connected'){appState.voice.callDuration=0;startCallTimer();startEqualizerLoop();startCallAudioStats();}
 }
});
async function startCallWithPeer(ip,name,isVideo=false,mode='duplex') {
 if(incomingMediaController?.busy){showToast('Stop approved incoming media before starting a call');return;}
 if(wirelessAudio?.session){showToast('Stop wireless audio before starting a call');return;}
 const peer=(appState.peers || []).find(p=>p.ip===ip || p.id===ip);
 const nearby=NearMitraCall.resolvePeer(peer || {id:ip,ip,name},appState.peers || [],appState.lanDevices || []);
 if(!nearby){showToast('Select a Nearby device with a local IP address. Internet-only calling is unavailable.');return;}
 try {switchTab('voice',true);setCallMode(isVideo?'video':'audio');await desktopCall.start(nearby,isVideo,mode);}
 catch(error){showToast('Could not start call: '+describePcMediaError(error));}
}
function showIncomingCallOverlay(name,ip,isVideo) {
 if(wirelessAudio?.session){declineCallForPeer(ip).catch(()=>{});return;}
 incomingCallData={peerName:name,peerIP:ip,isVideo};
 callText('icPeerName',name);callText('icAvatar',getInitials(name || 'Peer'));callText('icCallType',isVideo?'Nearby video call':'Nearby audio call');
 callDisplay('incomingCallOverlay','flex');
}
function hideIncomingCallOverlay(){incomingCallData=null;callDisplay('incomingCallOverlay','none');}
async function answerIncomingCall(){
 if(incomingMediaController?.busy){await declineIncomingCall();showToast('Stop approved incoming media before answering a call');return;}
 const incoming=incomingCallData;if(!incoming)return;hideIncomingCallOverlay();
 try{
  switchTab('voice',true);setCallMode(incoming.isVideo?'video':'audio');
  const peer=(appState.peers || []).find(p=>p.ip===incoming.peerIP) || {id:incoming.peerIP,ip:incoming.peerIP,name:incoming.peerName};
  await desktopCall.accept(peer,incoming.isVideo);
 }catch(error){if(!desktopCall.session)await declineCallForPeer(incoming.peerIP).catch(()=>{});showToast('Could not answer call: '+error.message);}
}
async function declineCallForPeer(ip){
 const feed=getStreamSignalFeed(),delivery=await feed?.begin(ip,'call_invite') || {};
 try {await callRequest('/api/call/decline',null,delivery);}
 finally {feed?.release(delivery,ip,'call_invite');}
}
async function declineIncomingCall(){const incoming=incomingCallData;hideIncomingCallOverlay();if(incoming)await declineCallForPeer(incoming.peerIP).catch(error=>showToast(error.message));}

function describePcMediaError(error){
 if(['NotFoundError','DevicesNotFoundError','OverconstrainedError'].includes(error?.name))return 'A PC microphone/camera could not be opened. The selected Nearby phone was not the missing device. Refresh the microphone list or enable a capture device in Windows.';
 if(error?.name==='NotAllowedError')return 'PC microphone/camera permission was denied. Allow access for NearMitra in the browser and Windows privacy settings, or use Listen Remote Mic.';
 if(error?.name==='NotReadableError')return 'Windows could not open the PC microphone/camera. Check its connection and whether another app is using it.';
 return error?.message || String(error);
}

const nativeSystemAudio = typeof NearMitraNativeAudio === 'undefined' ? null : new NearMitraNativeAudio({
 fetch:(url,options)=>fetch(url,options),
 createAudioContext:()=>new AudioContext({latencyHint:'interactive'}),
 createWorklet:(context,name,options)=>new AudioWorkletNode(context,name,options),
 onEnded:(message,stream)=>{const s=wirelessAudio?.session;if(s?.local?.getAudioTracks().some(t=>stream.getAudioTracks().includes(t)))wirelessAudio.stop(true,message);}
});
async function loadAudioActivityWorkflow(enabled){
 const checkbox=callElement('audioActivityWorkflowEnabled'),status=callElement('audioActivityWorkflowStatus');
 if(checkbox)checkbox.disabled=true;
 try{
  const options=typeof enabled==='boolean'?{method:'POST',headers:{'Content-Type':'application/json','X-NearMitra-Workflow':'local-ollama'},body:JSON.stringify({enabled})}:{};
  const response=await fetch('/api/audio/activity-workflow',options);
  if(!response.ok)throw new Error('Could not update the local workflow');
  const data=await response.json();if(checkbox)checkbox.checked=!!data.enabled;
  if(status)status.textContent=data.enabled?'ON — activity checks saved local Ollama metadata. Decisions appear in Activity Logs; inference is not tested.':'OFF — no automatic readiness checks. Resets to OFF when NearMitra restarts.';
 }catch(error){if(status)status.textContent='Workflow state unknown: '+error.message;}
 finally{if(checkbox)checkbox.disabled=false;}
}
function setAudioActivityWorkflow(enabled){return loadAudioActivityWorkflow(enabled);}

async function loadWirelessOutputs(){
 const el=callElement('wirelessOutputDevice');if(!el || wirelessAudio?.session)return;
 try{
  const response=await fetch('/api/audio/devices');if(!response.ok)throw new Error(await response.text());
  const data=await response.json(),selected=el.value;
  const help=callElement('nativeAudioOutputHelp');if(help)help.hidden=!!(data.devices || []).length;
  el.innerHTML='<option value="">Windows default output</option>'+(data.devices || []).map(d=>'<option value="'+escapeHTML(d.id)+'">'+escapeHTML(d.name)+(d.is_default?' (default)':'')+'</option>').join('');
  if((data.devices || []).some(d=>d.id===selected))el.value=selected;
  callText('nativeAudioDeviceStatus',(data.devices || []).length?'Ready: '+((data.devices || []).find(d=>d.id===selected || (!selected&&d.is_default))?.name || 'Select the player’s Windows playback output'):'No active Windows playback output. Connect headphones/USB audio, or install a virtual playback device. Browser-tab mode is still available.');
 }catch(error){showToast('Could not list Windows playback outputs: '+error.message);}
}
const wirelessAudioCapture = typeof NearMitraWirelessAudio === 'undefined' ? null : new NearMitraAudioCapture({
 musicAudio:true,
 captureScope:()=>callElement('wirelessCaptureScope')?.value || 'system',
 captureSystemAudio:()=>{if(!nativeSystemAudio)throw new Error('Native system audio did not load. Restart the updated app.');return nativeSystemAudio.capture(callElement('wirelessOutputDevice')?.value || '');},
 releaseSystemAudio:stream=>nativeSystemAudio?.release(stream),
 media:{getUserMedia:c=>navigator.mediaDevices.getUserMedia(c),getDisplayMedia:c=>navigator.mediaDevices.getDisplayMedia(c),enumerateDevices:()=>navigator.mediaDevices.enumerateDevices()},
 createStream:tracks=>new MediaStream(tracks),createAudioContext:()=>new AudioContext({latencyHint:'interactive'}),
 onSourceEnded:(message,stream)=>{if(wirelessAudio?.session?.local===stream)wirelessAudio.stop(true,message);}
});
const wirelessAudio = typeof NearMitraWirelessAudio === 'undefined' ? null : new NearMitraWirelessAudio({
 newID:()=>crypto.randomUUID(), createPeerConnection:c=>new RTCPeerConnection(c), createStream:tracks=>new MediaStream(tracks),
 isOccupied:()=>!!(desktopCall.session || remotePeerConnection || hostPeerConnection || localHostCameraStream || incomingMediaController?.busy),
 capture:source=>wirelessAudioCapture.capture({audio:true,video:false},source,callElement('pcMicrophoneDevice')?.value || ''),
 release:stream=>wirelessAudioCapture.release(stream),
 send:async(ip,header,session)=>{
  if(session && wirelessAudio.session!==session && !session.deliveryHeaders)return;
  const delivery=session?.deliveryHeaders || await streamSignalHeaders();
  if(session){if(!session.deliveryHeaders)session.deliveryHeaders=delivery;if(wirelessAudio.session!==session && !['wireless_audio_stop','wireless_audio_reject'].includes(header.type))return;}
  return callRequest('/api/cctv/signal',{target_ip:ip,...header},delivery);
 },
 releaseDelivery:session=>getStreamSignalFeed()?.release(session.deliveryHeaders,session.peer.ip,'wireless_audio_offer',session.id),
 play:async stream=>{const audio=callElement('wirelessAudioPlayback');if(!audio)throw new Error('Playback control unavailable');audio.srcObject=stream;audio.muted=false;await audio.play();},
 stopPlayback:()=>{const audio=callElement('wirelessAudioPlayback');if(audio){audio.pause();audio.srcObject=null;}},
 onChange:service=>{renderWirelessAudio();if(service.session?.pending)switchTab('voice',true);}
});
function requireWirelessAudio(){
 if(!wirelessAudio)throw new Error('Wireless audio did not load. Exit NearMitra from the system tray, install the latest setup, then reopen the app.');
 return wirelessAudio;
}
function renderWirelessAudio(){
 if(!wirelessAudio){
  callText('wirelessAudioStatus','Wireless audio did not load. Restart the updated NearMitra app.');
  for(const id of ['wirelessAudioSend','wirelessAudioMic','wirelessAudioConnect','wirelessAudioReceive']){const el=callElement(id);if(el)el.disabled=true;}
  const stop=callElement('wirelessAudioStop');if(stop)stop.hidden=true;
  return;
 }
 const s=wirelessAudio.session;
 callText('wirelessAudioStatus',wirelessAudio.status+(s?' • '+s.peer.name:''));
 callText('wirelessAudioSignal',s?.audioStatus || '');
 for(const id of ['wirelessAudioSend','wirelessAudioMic','wirelessAudioConnect','wirelessAudioReceive','wirelessCaptureScope','wirelessOutputDevice','audioPeerSelect','pcAudioSource','pcMicrophoneDevice']){const el=callElement(id);if(el)el.disabled=!!s;}
 const stop=callElement('wirelessAudioStop');if(stop){stop.disabled=!s;stop.hidden=!s;}
 const selected=callElement('audioPeerSelect')?.value;
 const target=s?.peer || (appState.peers || []).find(p=>p.ip===selected) || (appState.lanDevices || []).find(p=>p.ip===selected);
 const sourceLabel=({system:'System audio',mic:'PC microphone',both:'System audio + microphone'})[callElement('pcAudioSource')?.value || 'system'];
 callText('wirelessAudioTarget',target?'Target: '+(target.name || target.hostname || selected)+' • '+target.ip+' • '+sourceLabel:'Select a Nearby / P2P target device above');
 const consent=callElement('wirelessAudioConsent');if(consent)consent.hidden=!s?.pending;
 const source=({system:'PC playback audio (Chrome, music or video players)',mic:'PC microphone',both:'system audio and PC microphone'})[s?.source] || 'PC audio';
 callText('wirelessAudioConsentText',s?.offer?'Allow '+s.peer.name+' to play microphone audio on this PC? This PC microphone stays off.':'Allow '+(s?.peer.name || 'device')+' to receive '+source+'?');
 const mute=callElement('wirelessAudioMute');if(mute){mute.hidden=!s?.sending;mute.innerText=s?.muted?'Unmute outgoing audio':'Mute outgoing audio';}
 const play=callElement('wirelessAudioPlay');if(play)play.hidden=!s?.playbackBlocked;
 const volume=callElement('wirelessAudioVolumeControl');if(volume)volume.hidden=!s || s.sending || s.pending;
}
function selectedWirelessPeer(){
 const ip=callElement('audioPeerSelect')?.value;
 const peer=NearMitraCall.resolvePeer({ip},appState.peers || [],appState.lanDevices || []);
 if(!peer)throw new Error('Select a Nearby / P2P device in the Audio target selector first');return peer;
}
async function startWirelessPcAudio(){
 try{await requireWirelessAudio().start(selectedWirelessPeer(),callElement('pcAudioSource')?.value || 'system');}
 catch(e){showToast(e.message);}
}
async function requestWirelessPhoneMic(){try{await requireWirelessAudio().requestMic(selectedWirelessPeer());}catch(e){showToast(e.message);}}
function setWirelessPlaybackVolume(value){const audio=callElement('wirelessAudioPlayback');if(audio)audio.volume=Math.max(0,Math.min(1,Number(value)/100));}
window.addEventListener('beforeunload',()=>{if(wirelessAudio?.session)wirelessAudio.stop(true,'Streaming window closed');});

function chatWireMetadata(payload) {
 return {reply_to_id:payload.replyToId || payload.reply_to_id || '',reply_to_sender:payload.replyToSender || payload.reply_to_sender || '',reply_to_text:payload.replyToText || payload.reply_to_text || '',is_forwarded:payload.isForwarded===true || payload.is_forwarded===true};
}
function chatCanAct(message) {
 return !message._liveTransfer && !message.is_ai && !message.isAi && !['Queued','Sending','Downloading','Failed'].includes(message.status);
}
function chatMessageAction(event,action) {
 event.stopPropagation();
 const id=event.currentTarget.closest('[data-chat-id]').dataset.chatId;
 const message=NearMitraChat.findUnique(appState.messages,id);
 if(!message || !chatCanAct(message)) return;
 if(action==='reply') {
  chatReply={...message};updateChatReplyPreview();document.getElementById('chatInput')?.focus();
 } else if(action==='select') {
  if(chatSelection.has(id)) chatSelection.delete(id);else chatSelection.add(id);
  renderChatMessages();
 } else if(action==='forward') openChatForward([id]);
 else if(action==='copy') copyChatMessage(message);
}
async function copyChatMessage(message) {
 const text=message.text || message.file_name || message.attachment?.name || '';
 if(!text) {showToast('No text to copy');return;}
 try {
  if(globalThis.navigator?.clipboard?.writeText) {
   await navigator.clipboard.writeText(text);
  } else {
   const previousFocus=document.activeElement,field=document.createElement('textarea');
   field.value=text;field.readOnly=true;field.style.cssText='position:fixed;left:-9999px;top:0';
   document.body.appendChild(field);
   try {field.select();if(!document.execCommand('copy')) throw new Error('Copy failed');}
   finally {field.remove();previousFocus?.focus();}
  }
  showToast('Message copied to clipboard');
 } catch(error) {showToast('Could not copy message. Please try again.');}
}
function clearChatSelection() {chatSelection.clear();renderChatMessages();}
function cancelChatReply() {chatReply=null;updateChatReplyPreview();}
function updateChatReplyPreview() {
 const preview=document.getElementById('chatReplyPreview');if(!preview) return;
 preview.hidden=!chatReply;
 if(chatReply) preview.innerHTML=`<div><strong>Replying to ${escapeHTML(chatReply.mine?'yourself':chatReply.sender || 'Peer')}</strong><span>${escapeHTML(chatReply.text || chatReply.file_name || chatReply.attachment?.name || 'Attachment')}</span></div><button onclick="cancelChatReply()" aria-label="Cancel reply">✕</button>`;
}
function jumpQuotedMessage(event) {
 const target=document.getElementById(event.currentTarget.dataset.quoteId),stream=document.getElementById('chatStream');
 if(!target || !stream?.contains(target)) {showToast('Original message is no longer in this chat');return;}
 target.scrollIntoView({block:'center',behavior:'smooth'});
 target.animate([{background:'var(--primary-glow)'},{background:'transparent'}],{duration:1500});
}
function chatForwardTargets() {
 const result=new Map();
 for(const peer of [...appState.peers,...(appState.wanState?.trusted_devices || []).map(p=>({...p,is_wan:true}))]) {
  const route=resolveChatRoute(peer);
  if(route.mode!=='offline' && !result.has(route.id)) result.set(route.id,{...peer,id:route.id});
 }
 return [...result.values()];
}
function openChatForward(ids=[...chatSelection]) {
 if(chatForwardBusy || !ids.length) return;
 document.getElementById('chatForwardDialog')?.remove();
 const messages=[...new Set(ids)].map(id=>NearMitraChat.findUnique(appState.messages,id));
 if(messages.some(m=>!m || !chatCanAct(m))) {showToast('Message not found or ambiguous; forwarding was not started');return;}
 messages.sort((a,b)=>new Date(a.at)-new Date(b.at));
 if(!messages.length) return;
 const targets=chatForwardTargets(),dialog=document.createElement('dialog');dialog.id='chatForwardDialog';dialog.className='chat-forward-dialog';
 dialog.innerHTML=`<div class="chat-forward-heading"><h3>Forward ${messages.length===1?'message':messages.length+' messages'}</h3><button data-close aria-label="Close">✕</button></div><p>Choose a connected device</p><input type="search" placeholder="Search devices" aria-label="Search recipients"><div class="chat-forward-targets">${targets.length?targets.map((p,i)=>`<button data-target="${i}"><strong>${escapeHTML(p.name || 'Device')}</strong><span>${resolveChatRoute(p).mode==='nearby'?'Nearby (route unverified)':'Internet / WAN'}</span></button>`).join(''):'<p>No connected devices available.</p>'}</div><p class="chat-forward-status" role="status"></p>`;
 document.body.appendChild(dialog);
 const close=()=>{if(!chatForwardBusy){dialog.close();dialog.remove();}};
 dialog.querySelector('[data-close]').onclick=close;
 dialog.addEventListener('cancel',event=>{if(chatForwardBusy)event.preventDefault();else dialog.remove();});
 dialog.querySelector('input').oninput=event=>dialog.querySelectorAll('[data-target]').forEach(button=>{button.hidden=!targets[Number(button.dataset.target)].name?.toLowerCase().includes(event.target.value.toLowerCase());});
 dialog.querySelectorAll('[data-target]').forEach(button=>button.onclick=async()=>{
  if(chatForwardBusy) return;
  chatForwardBusy=true;dialog.querySelectorAll('button,input').forEach(el=>el.disabled=true);
  const status=dialog.querySelector('[role=status]'),target=targets[Number(button.dataset.target)];
  let sent=0;
  try {
   for(const message of [...messages]) {
    status.textContent=`Forwarding ${sent+1} of ${messages.length+sent}…`;
    await forwardChatMessage(message,target);
    sent++;messages.splice(messages.indexOf(message),1);chatSelection.delete(message.id);
   }
   showToast(`Forwarded to ${target.name || 'device'}`);chatForwardBusy=false;close();renderChatMessages();
  } catch(error) {
   chatForwardBusy=false;status.textContent=`${sent?sent+' sent. ':''}${error.message}`;
   dialog.querySelectorAll('button,input').forEach(el=>el.disabled=false);renderChatMessages();
  }
 });
 dialog.showModal();
}
async function forwardChatMessage(message,target) {
 if(appState.chatStorageError)throw new Error(chatHistoryWarningMessage());
 const route=resolveChatRoute(target);
 if(route.mode==='offline') throw new Error('Recipient is offline');
 if(route.mode==='nearby') {
  const response=await fetch('/api/chat/forward',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({id:message.id,peer_id:route.id})});
  if(!response.ok) throw new Error(await response.text());
  const stored=NearMitraChat.normalize(await response.json());
  appState.messages=NearMitraChat.merge(appState.messages,[stored]);
 } else if(message.attachment || ['file','folder'].includes(message.kind)) {
  const response=await fetch('/api/chat/forward-file?id='+encodeURIComponent(message.id));
  if(!response.ok) throw new Error(await response.text());
  const folder=message.kind==='folder' || message.attachment?.type==='folder';
  const name=message.file_name || message.attachment?.name || 'File';
  const file=new File([await response.blob()],folder && !name.endsWith('.zip')?name+'.zip':name);
  const result=await streamFileOverWanInternal(file,route.id,target.name,folder,{is_forwarded:true,file_path:message.file_path});
  if(!result || result.status!=='Sent') throw new Error('File forwarding did not complete');
 } else {
  const forwarded={id:crypto.randomUUID(),peer_id:route.id,peer_ip:'wan://'+route.id,sender:'Windows Host',text:message.text,mine:true,at:new Date(),kind:'text',is_wan:true,is_forwarded:true,status:'Sending'};
  // A forward starts a new message; the original conversation's quote is not copied.
  await sendWanChatMessage(route.id,forwarded.text,forwarded.id,forwarded);
  forwarded.status='Sent';appState.messages.push(forwarded);
 }
 savePersistedMessages();renderChatMessages();
}

const nearbyAIConversations=new Map();
let nearbyAIActiveID='',nearbyAIRequest=null,nearbyAISharing=null,nearbyAIShareLoading=false;
function nearbyAIKey() {const peer=appState.activePeer;return peer?NearMitraChat.canonical(peer.internet_device_id || peer.id,chatDeviceLinks):'';}
function syncNearbyAIConversation() {
 const key=nearbyAIKey();if(key===nearbyAIActiveID){
  const pane=document.getElementById("chatViewAI");if(pane?.style.display==='flex')updateNearbyAIChat();
  return;
 }
 stopNearbyAIQuery();nearbyAIActiveID=key;nearbyAISharing=null;nearbyAIShareLoading=false;
 renderNearbyAIConversation();updateNearbyAIChat();
}
function renderNearbyAIConversation() {
 const stream=document.getElementById('aiChatStream');if(!stream)return;
 const items=nearbyAIConversations.get(nearbyAIKey()) || [];
 stream.innerHTML=items.length?items.map(m=>`<div class="msg-row ${m.mine?'outgoing':'incoming'}"><div class="msg-bubble-wrap"><div class="msg-bubble"><div class="msg-sender">${escapeHTML(m.mine?'You':m.sender)}</div><div class="msg-text">${escapeHTML(m.text || 'Waiting for the device…')}</div>${m.error?'<div class="nearby-ai-error">Request failed</div>':''}</div></div></div>`).join(''):'<div class="ai-welcome-bubble"><p>Ask the selected device’s shared AI. Its owner must allow this Windows device. Configure your own engine in My AI settings.</p></div>';
 stream.scrollTop=stream.scrollHeight;
}
function updateNearbyAIChat() {
 const peer=appState.activePeer,route=resolveChatRoute(peer),available=!!route.nearby;
 const title=document.getElementById('nearbyAITargetLabel'),status=document.getElementById('nearbyAITargetStatus'),badge=document.getElementById('aiSubtabProviderBadge');
 if(title)title.textContent=(peer?.name || 'Selected device')+' · Nearby AI';
 if(status)status.textContent=available?'Runs on '+(peer.name || 'the selected device')+'. The owner must grant access.':'Connect this device through Nearby / P2P to use its AI.';
 if(badge)badge.textContent='Device';
 const send=document.getElementById('nearbyAISend');if(send)send.disabled=!available || !!nearbyAIRequest;
 const stop=document.getElementById('nearbyAIStop');if(stop)stop.hidden=!nearbyAIRequest;
 renderNearbyAISharing();
 if(available && !nearbyAISharing && !nearbyAIShareLoading)loadSelectedAISharing();
}
async function loadSelectedAISharing() {
 const key=nearbyAIKey();nearbyAIShareLoading=true;
 try {
  const response=await fetch('/api/ai/selected-sharing?peer_id='+encodeURIComponent(key));
  if(!response.ok)throw new Error(await response.text());
  const data=await response.json();if(key!==nearbyAIKey())return;
  nearbyAISharing=data;
 } catch(error) {if(key===nearbyAIKey())nearbyAISharing={error:error.message};}
 finally {if(key===nearbyAIKey()){nearbyAIShareLoading=false;renderNearbyAISharing();}}
}
function renderNearbyAISharing() {
 const text=document.getElementById('nearbyAIShareStatus'),button=document.getElementById('nearbyAIShareToggle');
 const state=nearbyAISharing,peer=appState.activePeer;
 if(text)text.textContent=!peer?'Select a device':!state?'Checking your sharing settings…':state.error?state.error:!state.ai_enabled?'My AI is disabled. Configure and enable your engine in My AI settings.':state.allowed && state.sharing_enabled?'Allowed: '+peer.name+' can use your '+state.provider+' engine.':state.allowed?'Device allowed, but My AI sharing is off. Enable sharing to serve requests.':'This device cannot use your AI until you allow it.';
 if(button){button.disabled=!state || !!state.error || !state.ai_enabled || nearbyAIShareLoading;button.textContent=state?.allowed && state?.sharing_enabled?'Revoke':state?.allowed?'Enable sharing':'Allow';}
}
async function toggleSelectedAISharing() {
 const state=nearbyAISharing,key=nearbyAIKey();if(!state || !key)return;
 const allow=!(state.allowed && state.sharing_enabled);
 nearbyAIShareLoading=true;renderNearbyAISharing();
 try {
  if(allow && !state.sharing_enabled) {
   const response=await requestSettingsSave('/api/ai/share-toggle',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({enabled:true})});
   if(!response)return;
  }
  const response=await requestSettingsSave('/api/ai/peer-permission',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({peer_id:key,allow})});
  if(!response)return;
  if(key===nearbyAIKey()) {nearbyAISharing=null;await loadSelectedAISharing();}
 } catch(error){showToast('AI sharing: '+error.message);}
 finally {if(key===nearbyAIKey()){nearbyAIShareLoading=false;renderNearbyAISharing();}}
}
function stopNearbyAIQuery() {
 if(!nearbyAIRequest)return;
 const request=nearbyAIRequest;nearbyAIRequest=null;request.controller.abort();
 if(!request.answer.text)request.answer.text='Request stopped.';
 const stop=document.getElementById('nearbyAIStop');if(stop)stop.hidden=true;
}
async function sendAIChatMessage(preset) {
 syncNearbyAIConversation();
 const input=document.getElementById('aiChatInput'),prompt=(preset || input?.value || '').trim(),peer=appState.activePeer;
 if(!prompt || !peer || nearbyAIRequest)return;
 const route=resolveChatRoute(peer);if(!route.nearby){showToast('Nearby AI needs a connected Nearby / P2P device');return;}
 const key=nearbyAIKey(),items=nearbyAIConversations.get(key) || [];
 nearbyAIConversations.set(key,items);
 const answer={mine:false,sender:(peer.name || 'Device')+' AI',text:''};items.push({mine:true,text:prompt},answer);
 const request={key,answer,controller:new AbortController()};nearbyAIRequest=request;
 if(input)input.value='';renderNearbyAIConversation();updateNearbyAIChat();
 let completed=false;
 const consume=packet=>{
  if(packet.status==='disabled' || packet.error_code==='ai_disabled') throw new Error(packet.reply || packet.message || 'The selected device has not allowed AI access.');
  if(packet.status==='error' || packet.error)throw new Error(packet.error || packet.message || packet.reply || 'Remote AI request failed');
  const chunk=packet.reply ?? packet.response ?? packet.text ?? packet.message ?? packet.content ?? packet.delta ?? '';
  if(chunk)answer.text+=chunk;
  if(packet.done===true || ['done','success','ok'].includes(packet.status))completed=true;
  if(nearbyAIKey()===key)renderNearbyAIConversation();
 };
 try {
  const response=await fetch('/api/ai/nearby-query',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({peer_id:route.id,prompt}),signal:request.controller.signal});
  if(!response.ok)throw new Error(await response.text());
  const reader=response.body.getReader(),decoder=new TextDecoder();let pending='';
  try {while(true){const {value,done}=await reader.read();pending+=decoder.decode(value || new Uint8Array(),{stream:!done});let end;while((end=pending.indexOf('\n'))>=0){const line=pending.slice(0,end).trim();pending=pending.slice(end+1);if(line)consume(JSON.parse(line));}if(done){if(pending.trim())consume(JSON.parse(pending));break;}}}finally{reader.releaseLock();}
  if(!completed)throw new Error('Nearby AI disconnected before completing its answer');
 } catch(error) {
  if(error.name!=='AbortError'){answer.error=true;answer.text+=(answer.text?'\n\n':'')+error.message;}
 } finally {
  request.controller.abort();
  if(nearbyAIRequest===request)nearbyAIRequest=null;
  if(nearbyAIKey()===key){renderNearbyAIConversation();updateNearbyAIChat();}
 }
}
