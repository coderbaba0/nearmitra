# NearMitra M20 architecture audit — 6 December 2026

Status: documentation-only; proposals await maintainer review. No implementation approval is implied.

This report follows the complete `NearMitra_Master_Architecture_v3_FINAL.md` (590 lines), `NearMitra_Codex_Start_M20.md` and its identically instructed `(1)` copy. The specification supersedes previous milestone numbering. Yesterday's committed approved-Job-read feature is existing behavior and is preserved.

## 1. Baseline and evidence

- Branch `develop`, HEAD `c2f026bf9148683ca50de7c4137145319ccef250`, tracking `origin/develop`.
- Entry: tracked tree clean; three untracked maintainer inputs, the master and two Start files. These were not edited. No reset, stash, commit, fetch or push.
- Audit additions: this report and `ARCHITECTURE_ADRS_M20_2026-12-06.md`. No production/dependency/build-configuration changes or tool installs.
- Observed toolchain: Go `go1.27.0 windows/amd64`; module Go `1.23.0`; Node `v22.13.1`; Python `3.13.1`; installed Flutter `3.41.4`, Dart `3.11.1`. Go 1.23 compatibility is not established by testing Go 1.27.
- `go.mod:3`: direct go-winio `v0.6.2`, official MCP Go SDK `v1.0.0`, x/sys `v0.10.0`; indirect jsonschema-go `v0.3.0`, uritemplate/v3 `v3.0.2`. No newly selected dependencies. Vulnerability/license certification NOT RUN.
- Windows/amd64, CGO disabled, gcc/clang not found on PATH. Environment reports Intel64 Family 6 Model 151 and 12 logical processors. CIM CPU-model/RAM inspection was access-denied; no performance conclusion follows.
- Evidence labels: **S** inspected active source; **T** existing automated test executed now; **H** historical report, not rerun; **P** proposed. Security findings are source-backed, not attacks against user files/devices.
- No full desktop/release/Android/adapter build: standing no-extra-build instruction preserved. Existing Go MCP smoke test internally builds a temporary executable; that test compile is distinguished from release/desktop builds.
- No physical phone/camera/scale/NFC/BLE/serial, two-machine LAN, reconnect or Direct P2P trials. Previous physical camera failures remain failures. No new positive recognition claim.

## 2. Conclusion

An independent authoritative Resource Kernel does **not yet exist**. The checkout has useful resource observations, narrow providers and lifecycle guards embedded in a Windows desktop process. `internal/capabilities` aggregates fixed observations; it is not a generic registry/admission/policy service. UI owns resource orchestration/native audio, and MCP imports UI just to enumerate endpoints. Tray-only operation exists; portable, independently executable headless resource authority does not.

Keep working providers and extract boundaries incrementally. Reuse pinned external authentication, typed observations, epoch/token guards, current-user IPC and the pure replay engine. Do not promote unauthenticated Nearby hello to trusted identity. Android's automatically started arbitrary-path file-preview server and Windows' incoming-camera auto-capture path require a security decision before broader distribution. Functional test success does not certify these paths as secure.

## 3. Current map and dependencies

Paths below are relative to `nearmitra-windows-app/` unless prefixed `../`. File:line anchors refer to this HEAD.

```mermaid
flowchart TD
  Main[main.go Windows process] --> Globals[config / chat / ai / network / transfer / wan]
  Main --> Launcher[ui.AppLauncher / tray / browser]
  Launcher --> HTTP[ui.HTTPServer :43880 loopback]
  HTTP --> W[ui.resourceWorkspace / workspaceScale]
  HTTP --> A[ui.loopback / detector / workflow]
  HTTP --> E[extensions.Manager / ExternalManager]
  HTTP --> Browser[embedded HTML / JavaScript]
  Browser --> Media[WebRTC / decoded video / replay / recording]
  Launcher --> IPC[audioipc SID-scoped snapshot pipes]
  W --> IPC
  A --> IPC
  MCP[stdio MCP] --> IPC
  MCP --> UIAudio[ui.DiscoverWindowsAudio]
  MCP --> Probe[capabilities.Discover / Ollama tags]
  E --> TLS[pinned TLS / scoped grant]
  TLS --> Adapter[adapterhost / temperature or Lab Job]
  Globals --> LAN[UDP discovery / plaintext TCP :43889]
  LAN --> Android[Flutter NearbyService / retained FlutterEngine]
  Android --> Native[Kotlin telemetry / audio / Wi-Fi Direct / OS permissions]
```

Arrows show ownership/dependencies, not authenticated channels. In particular, the Nearby arrow is not identity authentication.

| Concern | Active paths/symbols | Established behavior |
| --- | --- | --- |
| Composition | `main.go:38 main`, `:57` single-instance probe; `internal/ui/launcher.go:41 NewAppLauncher`, `:77 Run` | Discovery/TCP/IoT/WAN initialized before UI HTTP/tray; no separate ResourceKernel |
| Local API | `internal/ui/server.go:41 HTTPServer`, `:219 routes`, `:342 Start` | Embedded assets, loopback HTTP, many domain handlers; no uniform authenticated facade |
| Observations | `internal/capabilities/windows.go:13 AudioEndpoint`, `:48 WindowsView`, `:47 Discover`; `resource_workspace.go:64 ResourceWorkspace` | Fixed audio/Ollama/battery/scale/extension views, not dynamic registration |
| Discovery/routes | `internal/network/discovery.go:66 Start`, `:243 ManualPair`, `:284 RegisterPeer`, `:427 handleBeacon`; `presence.go:80 ConfirmTransferPeer` | Claimed app identities, reachability/session epochs, no cryptographic hello |
| Nearby control/data | `internal/transfer/server.go:68 Start`, `:119 handleConnection`, `:391 receiveFileStream`; `client.go`, `telemetry.go` | Chat/files/AI/calls/media/sensors share TCP framing/dispatch |
| Media | `internal/ui/loopback.go:248 openNativeLoopback`, `:385 handleAudioLoopback`; `web/app.js:2801 toggleRemoteCctvConnection` | Go WASAPI; browser WebRTC/decoded frames/recording |
| Extensions | `internal/extensions/contract.go`, `adapter.go:26 AdapterProvider`, `external_manager.go:38 NewExternalManager`; `internal/adapterhost/host.go:26 Run` | Bundled provider plus one external pairing slot, fixed two-type external catalog |
| Persistence | `internal/config/config.go:122 saveUnsafe`; `internal/chat/history.go:54 saveUnsafe`; `extensions/secret_windows.go:16 protectedSave`; `internal/wan/wan_service.go:103 saveConfigLocked` | Multiple independent stores; no repository interface boundary |
| IPC/MCP | `internal/audioipc/pipe_windows.go:46 listenJSONAt`, `:94 readJSONAt`, `:161 verifyOwner`; `cmd/nearmitra-mcp/main.go:20 main` | Three v1 snapshot pipes; four tools; discovery tool can probe metadata |
| Agent | `internal/ui/agent_connections.go:106 handleAgentContext`, `:124 handleAgentAsk`; `agent_job_read.go:11 handleAgentJobRead` | Saved-context questions plus separate approved fresh read |
| Android | `../lib/main.dart:30 main`; `../lib/services/network_runtime.dart:16 NetworkRuntime`; `../android/app/src/main/kotlin/com/farmitra/nearby/NearbyEngineHost.kt:14` | Retained, viewless FlutterEngine networking, not native-independent kernel |
| Replay | `web/batch-replay.js:15 evaluate`; `web/replay-experiment.js:39 normalize`; `sdk/experiments.cjs:6 evaluate`; `internal/ui/replay_result.go:11 handleReplayResult` | UI/CLI share pure evaluator; IPC report is a UI declaration |

`go list -f '{{.ImportPath}} {{.Imports}}' ./internal/... ./cmd/...` succeeded: no Go import cycle. Coupling: `capabilities -> ai -> config -> models`; capabilities also imports audioipc/extensions. `transfer -> ai/calling/config/network`; `streaming -> transfer`; `cmd/nearmitra-mcp -> ui`; UI imports almost all domains. Config/network/extensions/IoT/IPC/UI have Windows-specific dependencies. There is no demonstrated OS-neutral domain core.

Static size, not a performance result: server.go 2,158 lines; app.js 7,722; style.css 5,439; wan_service.go 1,135. Historical native window.go/views.go coexist with the active browser launcher: do not treat them as the current UI or delete them without reachability review.

Duplication/coupling to characterize before consolidation: busy/cancel/epoch handling is repeated in extensions.Manager, ExternalManager, resourceWorkspace and workspaceScale; local Origin/header guards differ across resourceAction, WASAPI and audio workflow; Workspace IPC JSON parsing/version checks occur in both cmd/nearmitra-mcp and agentconnections.ReadWorkspace. Browser calls/CCTV/wireless audio each own related PC/ICE/cleanup state. My AI, shared streaming and Agent generation use different request paths (`ai/service.go`, `stream.go`, `agent.go`). Some differences are intentional permission/cancellation/compatibility semantics: characterize them with fixtures before sharing code, rather than mechanically merging them. Browser/Windows/Android histories also have separate persistence owners; new kernel storage must not add another competing authority.

## 4. Capability/transport inventory

Implemented means code exists, not all hardware combinations passed now.

| Surface | Status/evidence | Limits |
| --- | --- | --- |
| LAN discovery/manual IP | Implemented S/T, discovery.go/presence.go, UDP 43888/TCP hello | Claimed IDs; reachability != authentication. Physical recovery in NEARBY_CONNECTIONS.md is H |
| LAN chat/files | Implemented S/T, transfer server/client/storage | Delivery ack/staging; no authenticated LAN envelope or global admission |
| WAN | Implemented optional Firebase/WebRTC data channels S/T | Existing data handlers are chat/files/control metadata, not kernel WAN resource export. Deployment auth/rules unverified |
| Windows Wi-Fi Direct | Partial: consumes existing reachable IP route | No Windows group-owner/peer negotiation found; physical P2P NOT RUN |
| Android Wi-Fi Direct | Implemented platform path: wifi_direct_service.dart:16; MainActivity.kt:299, :457 | WifiP2pManager roles/permissions; hardware interoperability NOT RUN |
| Bluetooth Classic | Absent operation provider | PnP labels != RFCOMM; feasibility deferred |
| BLE | Partial PnP diagnostics only, hardware_scan.go:126/:216 | No active GATT read/notify provider found in inspected app source |
| USB host/accessory | Partial presence diagnostics | No host/accessory app protocol provider found; cable/VID/PID != trusted identity |
| USB serial | Partial port enumeration | No COM open/framing/read provider found; no implied ESP/scale support |
| NFC | Implemented PC/SC UID read, iot/nfc_windows.go:16 | Host chooses reader; not general NDEF; hardware NOT RUN |
| HTTP gateways | Implemented configured scale/sensor/relay/NFC, gateway.go | URL configuration != adapter identity/grant; relay control exists outside read-only extension scope |
| MQTT/CoAP/Modbus/ONVIF/RTSP | Absent active first-party adapters | Text/enums are not provider support; separate future adapters |
| WASAPI | Implemented discovery/capture/activity/session S/T | Presence != readiness; started != audible; live default-device/tone checks NOT RUN |
| Android CCTV/mic/screen/calls | Implemented WebRTC/OS consent paths S/T | Browser/Activity dependencies; no multi-device orchestration/sync proof |
| Phone snapshots | Implemented transfer/telemetry.go:40 + PhoneTelemetry.kt | Owner approval; wire may return battery/location, Workspace retains battery; no remote-dialog cancellation packet |
| Local Ollama | Metadata readiness S/T | Real Ollama/inference NOT RUN; tags != generation/GPU/permission |
| External temperature/Lab Job | Implemented pinned TLS, pair/read/revoke S/T | One external slot, fixed types; two-machine LAN NOT RUN |
| Bundled simulator | Implemented S/T, SIMULATED 22.5 C | Enabled preference separate from availability; not physical sensor |
| Replay/CLI shim | Implemented S/T | Replay declaration, not independent recognition; preserve CJS shim without creating a public JS SDK |

Discovery, reachability, operation readiness, authorization and actual transfer route remain distinct. IP shape, Wi-Fi label, discovery, SDP candidates and TURN availability do not establish Direct P2P.

Additional scope distinctions: PhoneTelemetry.request/snapshot (`../android/app/src/main/kotlin/com/farmitra/nearby/PhoneTelemetry.kt:34/:63`) establishes battery/location, not NFC/proximity/BLE readings merely because a Windows sensor type has such fields. Phone flashlight/flip are camera controls, not independent trusted resources. Printer/receipt code exists in `internal/iot/virtual_hub.go`; generic Manager.ToggleRelay/TriggerTestPrint/TriggerScan return unsupported errors while configured gateway paths are separate. Do not advertise unsupported manager methods as working generic drivers.

### Existing contract/version inventory

| Contract | Current request/response and boundary |
| --- | --- |
| Nearby LAN | UDP JSON discovery; newline JSON WireHeader on TCP 43889 followed by operation-specific file/stream payload. Optional legacy fields/message aliases; no common authenticated version negotiation. Golden existing protocol tests must remain compatible |
| External v1 | TLS 1.3 minimum. POST `/extension/v1/pair`: version/operation_id/pairing_code; reply version/instance_id/manifest/operation_id/grant_token. Authenticated GET `/manifest`, GET `/read`, POST `/revoke`; bearer grant checked before provider dispatch. GET query/body rejected; typed whitelisted observation, no remote path. Fixed version 1; no transparent major-version negotiation |
| Manifest v1 | Stable lowercase ID, release major.minor.patch, Windows-only host; general validator permits 1–8 read-only number/job_status declarations, but external protocol requires **one supported catalog capability** and matching permission. `extensions/contract.go:117 ValidateManifest`, `external_protocol.go:71 validateExternalManifest`; broad manifest validation alone is not authorization |
| Snapshot IPC v1 | `NearMitra.AudioActivity.v1.<SID>`, `NearMitra.ResourceWorkspace.v1.<SID>`, `NearMitra.ReplayResult.v1.<SID>`; one bounded JSON snapshot then close, no command protocol |
| MCP v1 server | Four unchanged tools: `list_windows_capabilities`, `get_windows_audio_activity`, `get_windows_resource_workspace`, `get_windows_replay_result`. Tested stdio initialize protocol 2025-06-18; stdout protocol/stderr logs; no new listener |
| Replay experiment v1 | `replay-experiment.js:8`: <=64 KiB/256 camera events; kg/ms units, batch identity/replay clock, ID dedup/conflict handling; reports keep file-declared verification distinct. UI/CLI share engine, IPC compact result is a declaration |

My AI/Agent support configured Gemini, OpenAI, Groq and Ollama (`ai/service.go:129`, `ai/agent.go:33`). Local capability readiness covers only loopback Ollama metadata, not a scheduler or inference engine. Nearby AI serving checks SharedAccess before dispatch and rechecks before streamed deltas (`transfer/server.go:255/:311`); socket close cancels streaming. Current launcher does not install a separate OnAIRequest callback. Preserve these serving checks when extracting providers; a model listed by discovery never grants a peer access.

## 5. Four active flows

### 5.1 Discovery/pair/revoke

Nearby: Start -> beacon/hello -> RegisterPeer/SetPeerIdentity -> reachability -> nearbyRecipient/ConfirmTransferPeer -> send. `presence.go:73` explicitly says hello is not a new authentication scheme. Epochs reduce accidental DHCP history/permission inheritance; hostile claims of someone else's ID remain possible. Windows `ai/access.go:10 PeerAllowed` refuses IP-only grants, but the claimed ID is unauthenticated.

External: explicit Find receives <=1 KiB announcements on selected interface, <=64 candidates, 15-second expiry (`extension_discovery.go:24`, `:164`). Candidate hash/name/address is not a grant. Selection fills endpoint only. `handleExternalExtension -> PairForOperation -> externalCall(pair)` uses trusted-console SPKI pin and one-time secret; server binds token hash to operation (`external_server.go:196`). Current-user DPAPI protects saved identities/grants. Reconnect checks the pin; replacement fails before HTTP. Address change is not automatic grant migration.

```mermaid
stateDiagram-v2
  [*] --> Candidate: explicit discovery / unverified
  Candidate --> Paired: approved pin + secret + scoped grant
  Paired --> Reading: explicit read
  Reading --> Paired: accepted typed observation
  Reading --> Stale: timeout / invalid / provider failure
  Stale --> Reading: explicit retry with grant
  Paired --> Blocked: identity mismatch / rejection
  Paired --> Removed: remove grant / epoch++
  Reading --> Removed: cancel / discard late result
```

`external_manager.go:127 run` releases lock before network I/O, uses a 3-second context and validates results. Failure retains prior observation as stale. `:261 Remove` blocks local future reads and attempts bounded remote revoke; unconfirmed remote revoke is visible. An unreachable adapter cannot confirm invalidation of copied remote tokens; this client still blocks access. Server supports one grant, not multi-principal grants.

### 5.2 Camera/audio lifecycle

Phone CCTV: `app.js:2801 toggleRemoteCctvConnection` selects explicit peer/new local PC/session -> `/api/cctv/signal` -> transfer signaling -> Android NearbyService -> `HomeScreen.onStreamOffer` (`home_screen.dart:234`). Deny/Allow Once/Always Allow or saved trust governs Android response, plus OS permissions. `_respondToStreamOffer (:358)` creates tracks/answer; Windows checks selected IP/current PC/receipt time (`app.js:2587`), attaches ontrack (`:2860`). Decoded frames exist in browser video; `renderCctvVisionLoop (:1633) -> boxPilot.observe/read` processes them before display filters. No working Go OpenCV detector found. Stop/disconnect/track end clears PC/session/pilot (`:2767`). Companion does not echo camera session ID; this is local association, not cryptographic feed ownership.

Android consent callbacks live in widgets. No attached consent UI is not an approval. Always Allow stores ID **and IP** (`home_screen.dart:325`), unlike Windows AI's no-IP-grant rule. No central revoke coordinator guarantees active stream teardown. Windows incoming PC-camera handling is a separate weaker path (R02).

WASAPI: POST header/Origin guard (`loopback.go:373`) -> TryLock -> resolved default/explicit endpoint (`:260`) -> native IAudioClient startup -> session/token -> HTTP PCM. Format: interleaved stereo float32 LE, eight bytes/frame, actual mix rate (`:196 encode`). Session endpoint ID is fixed. Detector: 10 ms windows, RMS activation 0.01/150 ms, quiet 0.005/500 ms (`audio_activity.go:13`). Typed transition updates logs/state; optional readiness check is bounded and off PCM path (`audio_workflow.go:89`). Missing audio/Stop is not measured quiet.

```mermaid
stateDiagram-v2
  [*] --> Idle
  Idle --> Starting: guarded request / capture lock
  Starting --> Idle: native startup failure
  Starting --> Unknown: native Start succeeds / fixed endpoint / token
  Unknown --> ActiveSignal: sustained valid signal
  Unknown --> Quiet: valid quiet classification
  ActiveSignal --> Quiet: sustained valid quiet
  Quiet --> ActiveSignal: sustained valid signal
  Unknown --> Cleanup: Stop / cancel / failure
  ActiveSignal --> Cleanup: Stop / cancel / failure
  Quiet --> Cleanup: Stop / cancel / failure
  Cleanup --> Idle: native close / End token / detector reset
```

`audioipc.State` rejects busy Start and ignores old-token transitions/cleanup (`state.go:43/:55/:66`). Good local lifecycle guards exist; HTTP writes and global shutdown still lack an authoritative lease manager.

### 5.3 Lab Job explicit read/stale result

Extension Center Read -> `/api/extensions/external/read` -> ExternalManager.Read/run -> externalCall (literal private/loopback IPv4, no DNS/proxy/redirect, pinned TLS, <=16 KiB response) -> authenticated GET `/extension/v1/read` -> scoped grant check -> JobFileProvider.Read -> typed observation -> shared Workspace.

`lab_job_windows.go:35 NewJobFileAdapter` accepts one operator-configured local file, rejects UNC/network drives. `:50 Read` validates symlink resolution/regular file/SameFile; <=4 KiB, strict JSON/EOF, predefined fields/statuses, restricted <=64-character job ID and required timestamp. No remote file path or command. Source time >5 seconds future rejected; old source time allowed. Reported status is a file declaration, not workload execution proof.

Failures keep LastObservation, set readValid false, show latest error separately; age >one minute is stale (`external_manager.go:68`). Saved grant/preferences are durable; readings are RAM, not restored after restart. Freshness currently relies on adapter wall clock: local receipt/monotonic age is a future improvement.

Existing approved read is preserved: `job_read_approval.go:23 PrepareJobRead`, `external_manager.go:129`, `ui/agent_job_read.go:11`. Single-use, epoch/identity/capability-bound, 60-second expiry; no model request; expired/disabled/revoked/mismatched approval cannot execute. It is not today's audit implementation.

### 5.4 Cached MCP/Agent reads

`resourceWorkspace.snapshot` (`resource_workspace.go:177`) reads discovery cache and saved scale/extension/audio state; no provider fetch. Launcher publishes via ResourceWorkspace v1 pipe. MCP workspace tool and `Agent /context -> agentconnections.ReadWorkspace -> Project` share it. Projection excludes credentials/endpoints/unselected data and stale/disabled readings as current.

`/api/agents/ask` captures AI configuration, requires matching provider token and remote consent, sends selected saved context, discards model answer if context/provider changes (`agent_connections.go:124`). Text questions never implicitly read a provider. Separate approved action updates the same observation and clears reviewed cloud consent in UI.

IPC: current-user DACL, network-logon deny, remote-client rejection and actual owner SID validation (`pipe_windows.go:27/:46/:96/:161`); four server slots, two-second bounds; audio/replay <=4 KiB, Workspace <=16 KiB. This protects the Windows user boundary, not against hostile code running as that same user.

**Tool distinction:** `list_windows_capabilities` performs on-demand WASAPI enumeration and loopback Ollama tags metadata. It is read-only but not cached-only. The other three MCP tools read desktop snapshots without new adapter requests/capture/inference. Separate MCP discovery correctly reports desktop session unknown.

## 6. Risk register

P0 = security/release gate; P1 = foundation blocker; P2 = reliability/scale work. Confidence describes source evidence, not demonstrated exploitation. No automatic fix was made.

| ID/priority | Evidence / failure condition | Impact / next treatment |
| --- | --- | --- |
| R01 P0 privacy, high S | `../lib/main.dart:51` initializes StreamingService. `../lib/services/streaming_service.dart:93 _startRangeServer` binds anyIPv4:43890; `:109 _handleRangeRequest` opens query `path`, no authentication/allowed-root/share grant | A network-reachable caller can request a known app-readable path if deployed as source. Android sandbox limits readable files, not requester. No real file was requested. Contain unused auto-start listener; future preview requires scoped authorization |
| R02 P0 privacy, high S | `transfer/server.go:372` forwards stream_offer; `web/app.js:2695 handleIncomingStreamOffer` directly requests getUserMedia(video+audio), attaches tracks/answers, with no streaming-policy/owner-approval check | If browser OS consent already exists, remote offer may activate PC media without a new NearMitra decision. OS prompt != peer authorization. Need serving-boundary request approval, no-UI fail-closed |
| R03 P1 trust, high S | `transfer/server.go:75` plaintext listener; `:150` identity from header; `presence.go:41 exchangePeerHello` checks type/claimed ID only | Spoofed IDs may bypass ID-scoped legacy permission assumptions. DHCP checks prevent accidental reuse, not hostile impersonation. Authenticate negotiated channels, preserve explicit legacy trust level, no silent downgrade |
| R04 P1 permissions, high S | `../lib/screens/home_screen.dart:260` trusts ID or IP; `:325` stores both; consent/lifecycle callbacks in widgets | Reused address may inherit streaming trust. Settings revoke does not centrally ensure active teardown. Remove address-as-grant in an approved migration; keep owner approval semantics |
| R05 P1 local API, high S | `ui/server.go:342` plain http.Serve, no common Host/auth/deadline middleware. Legacy handlers e.g. :568/:904/:1145 lack resourceAction; new `resource_workspace_handlers.go:31` checks optional Origin/header only | Loopback != same-user authentication. Inconsistent CSRF/method/Host defenses; rebinding/local-user threat needs testing. Add uniform validated local ingress while retaining UI contract; reuse ACL IPC for stronger user boundary |
| R06 P1 availability, high S | `transfer/server.go:116` goroutine per accepted connection; `:125` unbounded ReadBytes newline / fallback ReadAll, no initial deadline. Stop closes listener, not accepted sockets | Slow/header-flood clients retain sockets/goroutines/memory. Bound framing/deadlines/admission; track/close accepted sessions. Do not call listener-close complete shutdown |
| R07 P1 storage/secrets, high S | `config.go:123` writes AIConfig including keys as JSON; `:90` ignores unmarshal error and rewrites config. `chat/history.go:53` rewrites full history under lock | Plaintext credentials, partial-write/corruption and contention. Windows inherited ACLs not audited: mode 0644 is not proof of world-readability. Use credential refs, repository interfaces, atomic writes/errors and migration copies |
| R08 P1 headless/lifecycle, high S | `launcher.go:77 Run` owns pipes/server, :130 select forever, :180 tray exit os.Exit after WAN.Stop. `main.go:125 log.Fatalf` bypasses defers | No portable service authority or coordinated shutdown. Root context, start rollback, listener shutdown and waits required; tray-only is not independent headless |
| R09 P1 extension isolation, high S | `external_server.go:149 ServeHTTP` holds mutex through body parsing, :216 Provider.Read, response and onCount; adapterhost HTTP deadlines cannot preempt provider Go code | Slow/noncooperative provider blocks metadata/revoke; incoming handshakes/waiters not globally admitted. Present trusted small provider reduces exposure, but not a safe arbitrary-provider runtime. Dispatch outside state lock with generation checks; process quotas later |
| R10 P1 coupling, high S | capabilities imports AI/IPC/extensions; `cmd/nearmitra-mcp/main.go:16` imports UI; orchestration/native capture in UI | Kernel consumers inherit UI/Windows/provider-specific dependencies. Extract one seam at a time; preserve legacy JSON/stdio projections |
| R11 P2 events/retention, high S | `ui/server.go:146` appends streamSignals without bound; :992 destructively drains it; `launcher.go:336` retains transfer entries; Windows history retained indefinitely | No browser can grow signals; a second browser consumes shared control messages. Need bounded session events/cursors/resync, retention/pagination. Logs already cap 200; not every queue is unbounded |
| R12 P2 scaling, high S | `web/app.js:312` polls /state every second; `server.go:365` serializes whole history/state; `discovery.go:678` 64-worker subnet sweep and :131 five-second beacons | Cost grows with history/peers; periodic scans burden LAN. Incremental/paginated state and bounded cancellable scans. No measured saturation/capacity result |
| R13 P1 observation correctness, high S | `discovery.go:146` static load 18/capability/model additions; :577 RAM is literal 16 GB; :582 static GPU text; `streaming/cctv.go:72` dummy filter scores; browser animated tracking/simulated scenes | Do not authorize/schedule or claim detection/GPU/readiness from demo metadata. Preserve presentation but clearly label simulated/unknown. Actual box pilot is a separate path; physical positives remain unverified |
| R14 P2 concurrency, source pattern | `server.go:411` reads cctv fields under hs.mu while StreamState writes use ss.mu (`streaming/cctv.go:72/:84`); config GetConfig returns shallow slices (`config.go:133`) | Unsynchronized read/write pattern and mutable alias risk. Runtime race proof NOT RUN. Snapshot accessors/immutable config and race tests needed; no blanket singleton-race claim |
| R15 P2 disk limits, high S | `storage.go:17` receives declared size, :98 extracts ZIP with path/symlink checks but no expanded-byte/count quota. `server.go:497` ParseMultipartForm(200 MiB) described as max | Disk/decompression exhaustion. Multipart memory threshold is not total request-body limit. Keep traversal/staging defenses and add quotas/limits/cancellation |
| R16 P2 clock/error semantics, high S | `external_manager.go:68` age from remote observed_at; resource-specific status/error strings differ | Cross-machine clock skew can reject or mis-age valid observations; use local receipt age and typed reasons additively; keep source timestamp independent |
| R17 P1 WAN trust, deployment unknown | `wan/firebase_client.go:49 Get`, :82 Put attach no end-user auth; URL-addressed trust records. `../config/firebase-emulator/database.rules.json:3` is open for emulator only | Production Firebase auth/rules not inspected/certified. Do not infer emulator rules are deployed. No new WAN resource exports; review deployment trust before treating cloud IDs as authenticated |
| R18 P2 native cancellation, high S | `ui/server.go:1572` NFC HTTP wait ends after eight seconds; `iot/nfc_windows.go:16` has no context/SCardCancel. COM enumeration checks cancellation only before native call | Request deadline != native cancellation. Preserve native busy guard until completion; no stale UID reuse or false stopped claim; unplug/timeouts need hardware tests |
| R19 P1 selection, high S | `ui/server.go:933` missing CCTV target falls back to first discovered peer | Actual pilot UI requires a selected peer and bound track, but generic signaling route can silently select another device. Kernel operations must reject missing explicit resource/session rather than inherit this fallback |
| R20 P1 storage identity, high S | `chat/history.go:65 AddMessage` replaces an existing record by message ID alone, not issuer/conversation; incoming IDs are header-supplied (`transfer/server.go:205`) | Claimed duplicate ID can overwrite unrelated history if collision/replay is accepted. Scope deduplication to authenticated issuer/conversation during a compatibility migration; preserve legitimate delivery-status updates |
| R21 P2 audit privacy, high S | `ui/launcher.go:297` includes incoming chat text in Activity Logs; malformed TCP header logs raw bytes (`transfer/server.go:144`); app.log has no rotation and Sync on every log write | Payload leakage/retention and synchronous log I/O need policy. Keep user chat history intentional, but separate redacted request/session audit from content; no new payload telemetry |

Additional **hypotheses**, not observed failures: Workspace.runCheck waits for both worker channels without a ctx.Done select (`resource_workspace.go:219`), so a provider ignoring context can retain busy state. Workflow emits callbacks under its mutex (`audio_workflow.go:89/:137`): keep callbacks tiny/nonreentrant or move publication behind a bounded boundary. No deadlock observed in tests.

## 7. Storage inventory and migration

| Data | Current owner/store | Proposed boundary / preservation |
| --- | --- | --- |
| Device/AI/streaming settings | `%APPDATA%/NearMitra/config.json`, ConfigManager; whole-file rewrite | ConfigRepository, credential references; versioning/backup; no regenerated identity/trust on corruption |
| Chats/attachments | chat_history.json, SentAttachments, configured received-files directory | ChatRepository with pagination/retention; preserve IDs/files; explicit media policy |
| WAN settings/trust | `%LOCALAPPDATA%/NearMitra/wan_config.json`, wan_trusted.json | Optional WAN repository, preserve OFF and relationships; no automatic cloud migration |
| Hardware/schedules | hardware.json, relay-schedules.json | Provider config and schedule repositories; no automatic migrated actuator replay |
| Extension preference | extensions.json, temp+rename | Desired enabled distinct from connected/ready |
| Adapter identity/grant | User-scoped DPAPI files, `secret_windows.go:16` | CredentialStore abstraction reuses DPAPI; no decrypted tokens in DB/SDK/logs |
| Observations/sessions/replay | RAM in managers/Workspace/audioipc | Restart unknown/inactive; never restore active capture from historical observation |
| Browser UI | localStorage theme/chat/calls/pins (`app.js:21/:124`) | Presentation/layout repository outside trust authority; retain compatible legacy state |
| Android | SharedPreferences; `history_service.dart:34` caps 800 messages, serializes writes | Platform repository/credential seam; retain Flutter bridge initially |
| Logs/media | app.log append + Sync each write (`main.go:28`); explicit recordings/snapshots | Bounded redacted audit sink; media/datasets separate from kernel persistence |

Prefer narrow domain repositories around existing files first. SQLite remains a candidate, not a chosen dependency. Benefits: transactions, indexes/pagination and migrations; costs: single-writer contention, checkpoints/backup, packaging/CGO/license decisions and migration. WAL is local storage, not a shared LAN database or permission service. RAM is right for active sessions but not durable grants. Model weights, extension datasets and recordings remain optional separate stores/files.

Migration gates: backup/export legacy files, schema/version validation, test on copies, one authoritative writer/cutover, corruption/disk-full/interrupted-write/restart/restore tests. No divergent trust dual-write. Rollback restores compatible prior binary plus untouched legacy backup; older code must not consume an incompatible upgraded schema. Choose driver/encryption only after packaging measurements and credential/retention threat-model review.

## 8. Proposed Resource Kernel (P)

```mermaid
flowchart TD
  C[Desktop / CLI / MCP / optional Agent] --> API[authenticated local API adapters]
  API --> R[ResourceService / modular Go runtime]
  R --> P[Identity / Policy / Consent]
  R --> O[Descriptors / observations / health]
  R --> S[Admission / session lifecycle / bounded events]
  P --> Store[narrow repositories / credential store]
  O --> Providers[bounded provider dispatch]
  S --> Providers
  Providers --> Native[native WASAPI / PCSC / Android bridge]
  Providers --> Ext[existing authenticated external protocol]
  Providers --> Legacy[explicit legacy Nearby adapter]
  Providers --> Future[future approved BLE / serial / profiles]
  Providers -. authorized session binding .-> Data[media / bulk data plane]
```

Logical ownership, not mandatory new processes/packages now. Start modular monolith. Domain rules must not import UI, MCP, x/sys, Flutter, codecs or SQL-driver types. Inject platform/provider/storage/transport at composition. Do not erase BLE message operations or media timing into a universal byte-stream interface.

| Internal contract proposal | Invariants / existing compatibility |
| --- | --- |
| Identity/Principal | Issuer namespace + stable key + trust level (`unverified_claim`, `authenticated_adapter`, `local_user`), rotation/revoke generation; name/IP/COM/BLE address remain routes. No silent upgrade of Nearby claims |
| ResourceRef/descriptor | Provider identity + local resource ID + operation/version, owner/consumer, typed input/output, unit, limits/capacity. Map current endpoint/operation IDs additively |
| Observation | Typed bounded value, source time/quality, local receipt, latest success vs latest attempt/error, provenance/simulation/declaration. Presence/readiness/permission/freshness independent |
| Registry/cache | Describe/read_cached perform no activation/fresh network operation. Immutable revisioned/indexed snapshots; bounded retention; registration never grants access |
| Policy/Consent | Principal/resource/action/context -> allow/deny/approval_required with scoped decision/lease and revoke generation. One-shot/session/durable scopes; no widget callback in policy. No consent channel -> approval_required |
| Provider | Describe/health and capability-specific read/acquire/stream; bounded dispatch, context/completion reason. Retain existing GET read and approved legacy wire behavior through adapters |
| Session manager | Atomic per-resource capacity; unique ID/generation; requested→authorizing→acquiring→active→closing→closed/failed. Idempotent release, cancel/revoke/timeout/provider loss, honest native cancellation state |
| Control transport | Identity-bound envelope, versions, correlation/session IDs, deadlines/limits/typed errors; explicit legacy compatibility and no security downgrade |
| Data plane | Session-bound media/bulk, independent buffering/drop/backpressure; close on session end; no raw media in registry/MCP/events or whole-device grants |
| Events | Bounded per-session ordering/cursors, overflow/resync; no exactly-once/reliable-restart claim without durable design |
| Storage | Trust/grant/config/extension/history repositories, CredentialStore and bounded audit sink; active monotonic leases in RAM; no concrete database in contracts |

Keep existing public v1 JSON and four tools. Proposed internal error taxonomy: invalid_input, unsupported_version, unknown_resource, denied, approval_required, revoked, busy, timeout, cancelled, identity_mismatch, provider_unavailable, invalid_observation, stale, shutting_down. Preserve retryability, prior observation and latest failure separately. Never turn failed reads into zero/default success. Golden fixtures cover field casing, numeric zero, structured job output and legacy missing OperationID = temperature only. A broad future schema cannot bypass today's strict capability grant.

**Headless:** root context/composition owns startup rollback, readiness, providers/listeners, shutdown and waits. GUI attachment must not own authorized jobs. Browser capture remains a UI-dependent provider until separately replaced; absent GUI/OS consent returns unavailable/approval_required, never silently captures. Windows system-service/session-0 audio behavior requires hardware/platform validation. Android can retain FlutterEngine/bridge initially; no bypass of Activity, foreground service or MediaProjection restrictions.

**Future groups:** explicit independent resource/grant/session references; required/optional membership, all-required rollback or best-effort partial result. No silent viewpoint/actuator replacement. Separate timing service records source clock/offset/drift/jitter/capture phase; single-device use independent. Actual 2/4-device sync tests precede any tolerance claim.

## 9. Extension and UI boundaries (P)

Reuse AdapterDefinition/AdapterProvider, manifest v1, TLS protocol, DPAPI and epochs. Current SupportedAdapterManifests is a two-entry core allowlist: a third type requires core/UI changes. No-core-change general extension integration is **not implemented**. Retain that safe allowlist until validated registration/profiles are approved.

Future forms: configuration-only profile for an installed protocol; isolated programmable provider; composite dependency DAG with required/optional members and no cycles. Manifest needs supported core/protocol range, OS/arch, config/operation schemas, scoped network/file/device access, provider kind, provenance/digest. Installed/enabled desired state differs from initializing/ready/degraded/disconnected. Disable invalidates late results and dispatch. Separate process is not a sandbox. No arbitrary Go plugins, remote install, scripts or executable UI contributions.

Proposed no-core-change fixture, NOT IMPLEMENTED: one installed read-only numeric HTTP adapter maps two explicitly configured lab sensor profiles with distinct IDs/units/grants. Second profile requires configuration only. Conformance rejects unsupported versions/mappings/operations, malformed/oversized values, namespace conflicts and reused-address grants; no eval. Disabled profile opens no connection. Preserve current temperature and Job fixtures rather than forcibly rewriting them into a speculative profile runtime.

Connectivity feasibility follows OS roles and explicit application auth: Classic RFCOMM service, BLE UUID/read/notify/MTU, USB host/accessory and serial driver/framing/exclusive-open/reconnect. Start read-only, approved fixtures. USB tethering/IP is just another route. MQTT needs broker auth/TLS/ACL and retained-value provenance; subscription is not fresh read. No transport dependency installed in M20.

UI: reuse current CSS tokens/themes, status/source/stale renderers, dialogs, keyboard controls and replay review/comparison. Current static DOM/global JS/direct endpoint calls are not a schema renderer. Existing gradients/fixed panels do not satisfy future flat navy/floating-assistant requirements; current A/B view is not a general window/dashboard manager. Accessibility certification and built-UI review were NOT RUN today.

Separate resource, operation and optional presentation schemas. Trusted widget registry and bounded safe structured fallback; imported/extension values as text, no HTML/JS injection. Bound schema bytes/nesting/fields/action bindings. Opening a page/template never acquires hardware or permission. Layout mutations use revision, preview, validated apply, cancel/undo; manual and later agent share the dispatcher. Layout permissions cannot change resource grants. Versioned layouts/templates contain no secrets and live outside kernel trust/media storage. Assistant floating, collapsed by default, resizable and keyboard-closeable; native detachable windows need separate feasibility review. Preserve offline/manual behavior and current read-only MCP.

Data Studio/Big Data/vision/AI/robotics/compute are optional backlog. Later typed source/processor/sink hooks require grants, quotas/backpressure/lineage/retention. Kernel owns identity/control/config, not all datasets/media/models. Public SDKs and complete developer docs come last; existing CJS replay tooling stays supported without creating a new public JS SDK.

## 10. Executed baseline and proposed experiments

Go downloads disabled (`GOPROXY=off`, `GOTOOLCHAIN=local`). Test APPDATA/LOCALAPPDATA/USERPROFILE redirected to ignored `build/architecture-audit-2026-12-06/{roaming,local,profile}` because existing singleton tests write config. Tests serialized with `-p 1`. Isolated test files/cache writes are not production edits. Flutter used `--no-pub`. No live harness that toggles settings/WAN/records media was run.

After testing, the newly created isolated audit directory (180,516,530 bytes, primarily Go cache) was removed after verifying its absolute target remained under the intended Windows build directory and was not a reparse point. No existing build output was removed. Only the two small audit Markdown deliverables remain as new audit files.

| Command | Exit/result; elapsed |
| --- | --- |
| `go test -p 1 -count=1 ./...` from Windows module | **0 PASS**, 158.244 s including cold compilation. Root/adapterhost/lab/simulator/models/streaming/tool have no tests |
| `go vet ./...` same isolation | **1 FAIL**, 31.969 s; six unsafe.Pointer warnings; no fixes |
| `go test -race ./...` | **2 BLOCKED**, requires CGO; CGO_ENABLED=0, no compiler found on PATH; no installation attempted |
| `node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs` | **0 PASS**, 247 tests, 3.614 s |
| `flutter test --no-pub --reporter compact` from root | **0 PASS**, 128 tests; 68.948 s command / ~49 s reporter |
| `go list -f '{{.ImportPath}} {{.Imports}}' ./internal/... ./cmd/...` | **0 PASS**, dependency inventory, no cycle |
| `git diff --check`, `git diff --exit-code HEAD -- .` | **0 PASS** before documentation; repeated finally; production tracked tree unchanged |
| Desktop/adapter/release builds, Android APK | **NOT RUN**, standing no-extra-build instruction. Existing MCP temporary compile/stdio smoke test **PASS** |
| Independent headless idle/soak/registry benchmark, multi-device/hardware | **NOT RUN**, no isolated kernel benchmark/Benchmark declarations found |

Vet: `internal/ui/explorer.go:78:54`, `:113:34`; `internal/ui/loopback.go:59:48`, `:286:33`, `:291:59`, `:345:32`. These require native pointer-lifetime/correctness review, not a claim of six proven corruptions or blanket suppression. Go test's default vet subset passing != full go vet passing.

Executed M19 regression coverage: extensions external_test/lab_job_test/manager_test exercise TLS scopes, invalid/unreadable status files, stale prior values, disabled access, replacement, revoke, protected persistence and temperature compatibility. Existing job_read_approval_test and ui/agent_job_read_test cover later approved-read behavior. cmd/nearmitra-mcp/main_test performs real temporary stdio initialize/list/call with fake metadata and IPC snapshots. JS covers UI/replay/consent; Flutter covers network/media lifecycle without a phone. Existing lab-job-evidence.json/agent-job-evidence.json are **historical**, not rerun built-UI evidence today.

No throughput/percentiles/headless savings follow from pass counts. An existing desktop process had ~75.7 MB working set in one observation: not a controlled idle/headless measurement, excludes browser/children, not a capacity budget. CIM RAM/model access was blocked. No vulnerability scanner installed or dependency/CVE claim made.

Proposed experiments, not executed results:

| Load/scenario | Measure | Required invariant before numeric SLA selection |
| --- | --- | --- |
| 10/100/1,000 devices; 100/1,000/10,000 resources | p50/p95/p99 lookup/update, allocations/RAM | Stable namespace IDs; zero provider calls from cache; bounded retention |
| 10/50/100 control sessions, 20 concurrent exclusive acquires | Admission latency, goroutines/handles | At most one exclusive holder/capacity; no cross-principal grant |
| 1,000 lifecycle cycles; optional 30-minute soak | Settled memory/socket/goroutine growth | One terminal state, no retained handles/positive growth slope after grace |
| Slow/noncooperative/invalid/crashed provider | Deadline, cancellation/completion, unrelated-control latency | Bounded dispatch; stale prior reading; honest incomplete native cancellation |
| Slow/absent/two event clients | Queue loss, per-session order/cursor | Bounded buffers, explicit overflow/resync; no stealing another session's events |
| Corruption/disk-full/kill-write/backup restore | Data/grant integrity, checkpoint/write latency | Previous valid state or explicit error; no silent expanded grant; reversible migration |
| DHCP reuse/reconnect, BLE disconnect, serial unplug, broker failure/stale MQTT | Identity and recovery timings | Re-auth before fresh read, no inherited grant/history; no real actuator commands |
| Actual 2/4 cameras and 2/4 speakers later | CPU/RAM/bandwidth/control latency/jitter/drift/sync | Record source/clock quality; no promised FPS/tolerance without hardware evidence |
| GUI absent, two clients, attach/detach/restart/revoke/shutdown | Authority consistency and idle CPU/RAM | No auto-approval, same snapshot/policy, no orphan sessions/credential leakage |

Record machine/toolchain/commit, provider counts, duration, real vs synthetic, transport/bitrate, monotonic clocks, cold/warm cache and noise. Derive budgets from measurement, not invented SLA. Hardware readiness/recognition and scalability remain unverified beyond listed tests.

## 11. Phased roadmap (each requires separate approval)

| Order | Scope | Exit / rollback |
| --- | --- | --- |
| 0 M20 audit | Findings, baseline, ADR review | Docs only; no production rollback |
| 1a security containment | R01; then separate R02 consent, R05 local ingress, R06 bounded TCP slices | Denial before data/activation, existing regressions; isolated revert with security warning |
| 1b minimal core seam | Extract one cached observation/provider facade from UI, immutable identity/observation types | Same legacy JSON/stdio; zero implicit reads; domain free of UI/AI; retain legacy facade |
| 2 transport boundaries | Native LAN/auth migration; Classic/BLE/USB/serial feasibility | Compatibility/no downgrade; selected approved read-only fixtures; unsupported explicit |
| 3 storage | Repositories around existing files, measured SQLite evaluation | Crash/restart/disk-full/migration/backup rollback; OS-backed credentials |
| 4 policy/sessions | Resource/action scopes, consent channel, admission/leases/revoke/bounded events/groups | Single authority, idempotent cleanup, partial rollback, native limitations recorded |
| 5 extension runtime | Versioned profiles/registration/provider isolation | Second compatible profile without core edit; strict schema/conflict/revoke; M19 compatible |
| 6 headless service/CLI | Root composition, lifecycle/API/IPC, optional tray/browser | GUI/model-free permitted metadata/cache/read, no-UI approval_required, clean shutdown/two clients |
| 7 UI framework | Components/schemas/safe fallback/window-layout seams | Theme/focus/narrow view; no executable extension UI or activation on render |
| 8 workspace/templates | Versioned layouts, preview/apply/undo, floating assistant/later proposals | Manual offline parity, revision conflict and permission separation |
| 9 stabilization | Integration/security/performance/native checks | Risk dispositions, measured budgets, compatibility matrix, release gates resolved |
| 10 FINAL SDK phase | Public **Go, Python, Android only**, clients/providers/conformance | Shared golden messages/errors/auth/cancel/lifecycle; existing replay shim compatible |
| 11 FINAL documentation/release | Complete protocol/API/security/extension/SDK/headless/MCP/testing/migration guides | Reproducible quickstarts/minimal samples, supported versions/limitations |
| Future optional | Data/research/vision/AI/robotics/compute | Separately scoped grants/retention/tests, never mandatory kernel dependency |

## 12. One recommended smallest next slice — NOT IMPLEMENTED

**Contain the unused automatic Android arbitrary-path preview listener (R01) before extraction/new capabilities.** Highest-confidence narrow privacy reduction found; no protocol/framework rewrite. Preserve TCP chat/file and approved WebRTC paths.

Source: StreamingService.init loads settings then always starts range server. Search found `getFileStreamUrl` only at its definition (`streaming_service.dart:162`), no active caller. This supports containment but cannot prove unknown external clients do not depend on it: maintainer must confirm that compatibility boundary.

Proposed touched files after approval:

- `../lib/services/streaming_service.dart`: preserve permission/trust initialization; remove automatic range-listener startup. Raw-path preview unavailable until separately approved authenticated scoped sharing exists. Do not add a second pairing/token protocol. Keep unsupported helper behavior explicit, not a misleading URL.
- New `../test/streaming_range_security_test.dart`: temporary-file/test-seam negatives; no real private file requested.
- Internal maintenance note: temporary unsupported legacy preview endpoint and authenticated-session requirement. No new dependency, Android permission, public SDK, Windows or MCP schema changes.

Acceptance: (1) settings initialization opens no :43890 listener; (2) raw/encoded/traversal/known test-file path yields no data; (3) sharing preferences still load/persist; (4) 128 existing Flutter tests plus new negatives pass; (5) Go/247 JS regressions remain compatible; (6) later authorized phone chat/file/approved CCTV/Stop test remains available, explicitly NOT RUN now. No real actuator/camera activation in security tests.

Rollback: one isolated commit, no storage migration. Preserve original files/settings. Revert **only that commit**, deploy prior compatible app via existing build flow when requested. Rollback reopens a known source-backed risk: keep affected preview network access contained pending a corrected patch. No repository-wide reset or silent broad re-enable. If a real dependent client is identified, stop and design an authorized preview migration rather than blindly removing a working integration.

After security containment, the first kernel-specific extraction is a narrow cached observation facade behind existing consumers, with zero activation during lookup. This is roadmap context, not another implementation authorization.

## 13. Acceptance checklist and review gate

Checked means audit/design evidence delivered, not implementation complete.

Master §12:

- [x] Real architecture/packages/versioned surfaces (§3–4).
- [x] Four flows, policy/cancel/lifecycle (§5).
- [x] Exact baseline outcomes/failures/build exceptions (§10).
- [x] Resource/session/identity/versioning/control/data/SDK design (§8).
- [x] Ranked source-backed risks, benchmark hypotheses (§6/10).
- [x] Temperature/Lab Job stale/cached Agent/MCP regression matrix (§5/10).
- [x] Future groups, partial failure and timing boundary (§8), not current support.
- [x] No production edits; only new documentation and isolated test artifacts.
- [ ] Maintainer review/approval of ADRs and next slice — **PENDING**.

Master §15.6:

- [x] LAN/WAN/P2P/Classic/BLE/USB/serial/NFC matrix and seams (§4/8/9).
- [x] No-core-change second-profile fixture proposed, not executed (§9).
- [x] Storage/WAL/keys/retention/restart/migration/rollback (§7).
- [x] Only final Go/Python/Android SDKs; common conformance (§8/11).
- [x] Failure/queue/revoke/shutdown/recovery semantics (§6/8).
- [x] Denial/unplug/BLE/broker/version/stale/crash test plan; no real control (§10).
- [x] Large-load measurements explicitly NOT RUN (§10).
- [x] Open questions recorded; no production package/feature added.

Master §22:

- [x] Current headless limits, service proposal/no-UI consent (§3/8).
- [x] UI reuse/gaps/safe schema/core separation (§9).
- [x] Manual/agent layout, templates/revisions/preview/undo/floating assistant (§9).
- [x] Kernel vs optional data/media persistence (§7/9).
- [x] SDKs and complete public developer docs last (§11).
- [x] M19 behavior/user inputs preserved; vet/race/hardware gaps not called success.

Verified now: source flow/dependencies, Go/JS/Flutter pass, local DPAPI/TLS/IPC fixture tests, full-vet warnings; race testing blocked. Review assumptions: unknown preview clients, deployed Firebase auth, service mode/user threat model, credential recovery/retention. Open physical checks: positive camera recognition; approved media/Stop after future policy changes; scale accuracy; NFC unplug/native cancel; BLE/serial/USB roles; two-machine adapter discovery/pair/reconnect/revoke and Direct P2P. Minimum-Go and dependency vulnerability/license matrices not certified. External research links remain conceptual reading backlog; no standard-conformance/dependency adoption claim.

**STOP for maintainer review. No implementation proceeds under this audit.**
