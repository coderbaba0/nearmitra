# P8 Home - existing controller and runtime parity audit

Subsequent implementation update, 15 December 2026: the maintainer explicitly
approved launching normal desktop/configured startup services and schedules.
Connected Home now runs on43880 through opt-in --p8-home;43881 remains layout-only.
Actual existing API/device/saved projections, scan/pair, NFC and explicit monitoring
are connected. Other working flows use fixed visible original-controller handoffs
with target validation; incoming media reuses the existing consent owner on Home.
143 focused Node/13 isolated Edge and affected entry/asset checks pass. Actual
runtime status and direct window capture confirm connected real-data Home.
This does not certify every P8-native page or physical integration. The audit
below records the source review before those changes; its original no-code-change
statement applies to that read-only audit, not the subsequent implementation.

15 December 2026. Read-only source review for the maintainer's functional Home
correction. The presentation-only preview currently on43881 does not construct
a resource runtime and deliberately answers its saved endpoints with503. That is
a preview-host limitation, not evidence that the existing application lacks these
features. No application code, provider, user settings or running process was
changed by this audit; no physical test or regression suite was executed.

The active existing application remains
[apps/windows/main.go](../../apps/windows/main.go),
[the Go launcher](../../apps/windows/internal/ui/launcher.go) and
[the authenticated HTTP surface](../../apps/windows/internal/ui/server.go).
The existing browser controllers remain under
[web/](../../apps/windows/internal/ui/web/).

## Functional source map

Names below identify trusted source functions and fixed API contracts. A widget
descriptor must not supply these function names, URLs, methods or a peer address.
Registered semantic actions must call reviewed adapter/controller code instead.

| Home family | Existing implementation to reuse | Actual behavior and gate | Current parity disposition |
| --- | --- | --- | --- |
| Devices / Nearby / P2P | app.js `setConnectionMode`, `renderMasterList`, `selectPeerByIdOrIP`, `selectLANDeviceByIP`, `scanLANSubnet`, `refreshDiscoveryState`; network discovery owner; GET `/api/lan/scan`, GET `/api/discovery/rescan`, POST `/api/manual-pair` | Discovery caches are real. Scan is an effect even though its historical method is GET. Pair must retain explicit target and request cancellation. Names/IPs/app-reported identity do not establish cryptographic trust. | Existing functionality; connect and expose its real state/actions. A missing runtime is **not connected**, not unimplemented. |
| WAN connectivity | `fetchWanState`, `toggleInternetMode`, `setWanDiscoveryMode`, pairing request/PIN functions, `connectWanWebRTC`; `/api/wan/state`, toggle/mode/pair/request/session handlers | Existing saved OFF/ON semantics, preference failures, trust revision and explicit pairing/acceptance remain authoritative. Preserve LAN/P2P/WAN routing distinction and deferred identity/backend requirements. | Existing limited WAN flow; no security/readiness promotion from a new tab. |
| Bluetooth | `loadHardwareDiagnostics` / `renderHardwareDiagnostics`; GET `/api/iot/hardware-scan`; `providers/iot/hardware_scan.go` Bluetooth radio/BLE observations; configured gateway support | Read reported Windows hardware facts. A radio being present does not establish a device connection, operation grant or generic Bluetooth chat transport. | Existing diagnostics/gateway integration; generic direct Bluetooth transport is not implemented. |
| USB | Same hardware summary, its `usb_devices`, audio/camera/scanner/serial lists and configured gateway adapters | USB is a hardware/resource category. Enumeration is different from opening/capturing/controlling a listed device. | Existing hardware/resource views; no generic USB networking/pairing API was found. |
| NFC | app.js `triggerNFCRead`; POST `/api/iot/nfc-read`; `local_device_reads.go` and `providers/iot` PC/SC/gateway implementations | Explicit local PC/SC tag UID read or explicitly configured NFC HTTP gateway. Native operation owns its worker/cleanup beyond its8s caller bound; busy/pending must remain truthful. | **Implemented**. Add the requested NFC tab after USB and expose its actual configured/detected/read/error states. It is not an NFC peer-network mode. |
| Chat | `sendChatMessage`, chat routing/history modules, reply/reaction/forward/typing/clear controls; POST `/api/chat/send`, react/forward/typing/clear and paged state/history contracts | Exact conversation/recipient capture, storage health, reply context and typed delivery state already exist. Preserve cancellation and uncertain delivery; no automatic resend or WAN fallback after ambiguity. | Existing functionality; expose the actual controller rather than label unavailable. |
| Files and folders | `triggerSendFile`, `triggerSendFolder`, attachment/drop controllers, `streamFileOverWan`, `chat-transfers.js`; GET `/api/send-file`, GET `/api/send-folder`, POST upload/cache/receive routes | Native picker GETs have side effects. Existing selected-recipient/route policy, ACK/history/storage/progress and delivery uncertainty are part of the feature. Reimplementing just one HTTP call would lose those guarantees. | Existing functionality; adapt/reuse the complete existing send flow. |
| Camera / CCTV | `toggleHostCameraStream`, `toggleRemoteCctvConnection`, `getStreamSignalFeed`, incoming-media controller, record/snapshot/fullscreen controls | Local capture uses browser permission and explicit start; remote media uses existing same-UI delivery/session/peer binding and incoming approval. Preserve Stop, late-track cleanup and media mutual exclusion. | Existing local/remote flows. Do not start capture when a widget or tab mounts. |
| Screen sharing | `toggleScreenShare`, `NearMitraCall` and `NearMitraAudioCapture`, browser `getDisplayMedia`, existing signaling | User must select a source using the existing browser/OS chooser. Preserve the current selected peer/session and cleanup on replacement/end. | Existing functionality; keep chooser and session ownership. |
| Audio / calls | `startSelectedAudioAction`, `startCallWithPeer`, `desktopCall`, `startWirelessPcAudio`, `requestWirelessPhoneMic`; nearby-call.js, audio-capture.js, wireless-audio.js, native-audio.js; call/signaling/audio APIs | Existing PC microphone/system audio, receiving phone microphone, playback/PTT/mute/speaker, invitation/accept/decline/Stop and activity workflow. Client and backend delivery headers/fences are required. | Existing WebRTC/native flows. Historical `/api/iot/audio-cast`, raw live-audio-stream, remote-mic and remote-cam501 responses are **not** proof these features are absent: their working paths use the audio/call/CCTV controllers. |
| Active sessions | `providers/calling/CallState.Snapshot`, CCTV owner snapshot, actual browser `desktopCall.session` / `wirelessAudio.session`, saved Workspace audio observation | Typed current owners exist. There is no single generic session inventory or safe universal count spanning all owners. The same audio work may appear in multiple projections; do not double-count or invent IDs. | Display actual known sessions and their appropriate existing Stop path. Generic session aggregation remains partial. |
| Resource management | resource-workspace.js; GET `/api/resources/workspace`; POST select/check/scale-read; existing Resource Workspace/Extension Manager owners | Saved GET remains passive. Select/check/read uses existing full refs, request headers, generation, grant/approval and pending ownership. Retain source time, zero, stale prior values and latest failure separately. | Existing functionality; reuse the domain workspace rather than create a new resource registry in UI. |
| Extension Center | extension-center.js; bundled enable/test/mode; scoped external pair/read/test/remove and nearby-find contracts | Same catalog, one existing grant slot, fingerprint/secret pairing and explicit test/read. Metadata selection grants no access. Existing simulator remains explicitly SIMULATED; Home reference fixtures are not runtime data. | Existing limited catalog/adapter flows; marketplace/arbitrary code installation remain unimplemented. |
| System monitoring | app.js `loadHardwareDiagnostics`, `scanHardwareNow`, `loadAIAnalytics`; GET/POST hardware scan, GET `/api/ai/analytics`; native diagnostics owners | Hardware summary and actual RAM usage, CPU/GPU names and installed/model metadata exist. Analytics invokes native queries and Ollama enumeration; GET does not mean passive. Link speed is capacity, not observed throughput. | Reuse actual measurements with their scope/time/error. No source was found for the reference's universal CPU18%, disk24%, or1.2/0.8MB/s status-strip values. |
| Logs / activity / transfers | server logs bounded200, actual transfer state, existing recents and history modules | Real diagnostic/transfer/history entries exist. New activity projection must not duplicate chat/private payloads or reinterpret log text as successful operation completion. | Existing source data, but no general durable notification/activity backend. |
| AI / Agent / MCP | My AI and Nearby AI controllers, Agent Connections, saved-context/read and reviewed one-shot Job read | Preserve context disclosure/remote consent, stored-key handling, cancellation, exact selected profile/ref and explicit job approval. Model text remains inert. | Existing limited functionality; the floating shell is not permission for autonomous resource actions. |
| Settings / trust | profile/theme/autostart/notification/security controls, pinned external grants, WAN trust | Use existing save/revoke results and storage errors. UI toggles cannot establish success, durable revocation or new identity guarantees. | Existing functionality with its recorded legacy trust limits. |

## Authentication and lifecycle requirements

[local-session.js](../../apps/windows/internal/ui/web/local-session.js) must load
first and remain the one browser attachment client. One-use bootstrap fragments
are scrubbed before requests;401 clears authority without automatic rebootstrap
or replay. The local HTTP host applies existing
[localingress](../../runtime/localingress/policy.go) method/host/origin/body rules,
and operation handlers retain their own grants, refs, consent and admission.

The existing trusted desktop attachment path is
`ui.ExistingAppURL(ctx)` → `audioipc.ReadUIBootstrap(ctx)` → `localBootstrapURL`;
the pipe owner is verified before a new authenticated window opens. A TCP port
responding200 is not equivalent to that proof. Do not log or export its ticket.
The independent Core remains UI-free.

Do not add another Manager, Workspace, grant store, runtime session registry or
provider owner merely to make Home functional. A UI adapter may retain a bounded
projection/subscription and trusted commands over the existing owners. Mounting
multiple widgets over one feed must not multiply pollers, subscriptions or fresh
provider requests.

## Important integration traps

- Normal `apps/windows/main.go` startup initializes saved configuration, diagnostics,
  discovery, transfer, calling, IoT schedules/automation and WAN before AppLauncher.
  Automatically starting that whole composition merely to fill Home can execute
  saved startup policies. Attach to an existing verified runtime first; any later
  startup change must preserve the maintainer's no-implicit-physical-action rule.
- GET `/api/state` calls `network.GetRouterDiagnostics` and reads config, AI,
  signaling, chat/history and transfers. It is not a clean saved-resource-only
  endpoint. GET hardware-scan may initialize/read the existing diagnostic cache;
  `?refresh=1` explicitly performs PnP scanning. GET `/api/ai/analytics` performs
  native memory/CPU/GPU queries and Ollama model enumeration.
- Existing `setConnectionMode('nearby')` performs a LAN scan. Separate presentation
  mode selection from an explicit scan action in the new schema/action catalog;
  do not invoke this global function merely because a descriptor rendered a tab.
- Existing `switchTab('iot')` loads diagnostics/config/Workspace, polls remote
  sensors and starts a10s sensor/schedule poller. Other tab loaders have effects
  too. A legacy page cannot be treated as an effect-free widget renderer.
- Do not put hidden `index.html` in an iframe to reuse globals. Its DOMContentLoaded
  starts state/WAN/signal pollers, microphone enumeration, loaders and a declared
  CCTV demo pipeline. It would create duplicate UI ownership and import sample
  router/call-history/voice/soil/CV values into the new view if used carelessly.
- The old application has no supported hash/query feature-routing contract today.
  If an interim explicit handoff to its working controls is used, add a narrowly
  validated semantic feature intent and consume it only after authenticated load.
  Preserve target identity and require final consent/start in the existing flow.
  Navigation must not become an arbitrary global function/URL dispatcher.

## Recommended implementation order within Home

1. Introduce a trusted Home action catalog with fixed semantic IDs and adapters.
   Project runtime connection separately from backend feature support. Keep supported
   controls labeled **Connect runtime**, **Select device**, **Configure**, **Permission
   required**, **Offline**, **Busy** or the actual error, rather than unsupported.
2. Attach to the existing verified desktop runtime and consume bounded real saved
   projections. Keep source age, identity/trust scope and errors. Add only necessary
   consumed server projections where an existing aggregate endpoint is unsuitable;
   no duplicate producer or resource authority.
3. Connect scan/manual pair, target selection, saved reads and resource/extension
   operations. Preserve authoritative request shapes and completion semantics.
4. Make every existing feature reachable through reviewed existing controllers.
   A visible explicit handoff to a legacy flow can preserve functionality while
   its P8-native component is being adapted; record that distinction honestly.
   Test chat/file route selection, history failure/uncertain delivery and media
   consent/cancellation with fakes before real physical operation.
5. Adapt media/audio/session widgets through existing pure/injected controllers
   and one shared feed owner. Native hardware or provider actions remain explicit.
   Generic groups/rules/workflow/session engines and direct Bluetooth/USB networking
   remain planned only where the backend is genuinely absent.
6. Execute meaningful affected Node/Go/real-browser checks for actual contracts:
   supported-vs-disconnected states, allowed action IDs, unauthorized/cancelled/stale
   target denial, no mount activation, cleanup and functional navigation. Real device,
   Android/WAN/identity/storage/deployed requirements retain their actual status.

Visual review remains necessary, but does not establish functional parity. The
Home parity matrix should distinguish connected P8-native actions, real existing
flows reached through an explicit handoff, supported-but-disconnected/configured
states, and genuinely planned backends. No full P8 acceptance is claimed here.
