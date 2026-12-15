# P8 Windows UI - feature parity and source map

14 December 2026. **READ-ONLY PREPARATION; P8 IMPLEMENTATION NOT STARTED.** Source checkpoint `d848020b70d32286295a3ef1fdc5bad5186fcaef` preserves accepted migration, parent1832088 and the independent Core. This is a replacement checklist for [the proposed P8 plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md), not a report that the new screens exist or pass tests.

The active desktop is embedded HTML/CSS/plain JavaScript opened by Edge/Chrome app mode. There are 11 existing panes: radar, chat, CCTV, voice, AI, agents, extensions, IoT, recents, logs and settings. The reviewed UI inventory has156Go files (105testfiles),26webJavaScript modules,50webCJS fixtures, one HTML and one CSS source. Counts describe the checkpoint, not coverage/quality or newly executed tests. The existing full JS baseline includes other installer/CLI fixtures as well.

Sources: [index.html](../../apps/windows/internal/ui/web/index.html), [app.js](../../apps/windows/internal/ui/web/app.js), [style.css](../../apps/windows/internal/ui/web/style.css), [server/routes/assets](../../apps/windows/internal/ui/server.go), [launcher](../../apps/windows/internal/ui/launcher.go). Line references below are checkpoint locations, not ranges to edit indiscriminately.

## Twenty-screen mapping

EXISTING/PARTIAL describe currently inspected source surfaces, not hardware/deployed readiness. A planned screen is not permission to implement its missing backend. Every existing function must retain a reachable path until replacement validation.

| Target screen | Current source status / evidence | Preserve and proposed presentation | Security / ownership constraint |
| --- | --- | --- | --- |
| Home | PARTIAL | Keep existing master/detail entry and explicit actions; add truthful overview and customizable Home. No configurable layout exists. | Do not auto-scan/read/capture through widget creation; current non-UI authority remains backend. |
| Devices | EXISTING | Retain Nearby/P2P/WAN modes, peer/LAN selection, pins/search/filter, manual pairing, profile/avatar, online/offline and safe target capture. | Display names/IP/routes are not authenticated identity; preserve legacy trust limits. |
| Device Groups | PLANNED UI | Disabled/planned screen until actual approved group APIs exist; do not manufacture group control or synchronization. | Independent per-resource/session authorization remains mandatory. |
| Chat and Files | EXISTING | Preserve peer scoping/reply/reactions/forward/typing, attachment/native picker/folder/dragdrop/recents, transfer state/history/paging/outbox and delivery uncertainty. | Lost response or HTTP500 cannot become automatic WAN fallback/replay; preserve selection/generation and storage failures. |
| Camera and Screen | EXISTING MIXED | Preserve host/remote camera, consent/Stop, media controls, recording/snapshot/fullscreen, declared demo overlays and fixed-camera pilot. Group/multicam/newclassification remain planned. | Backend approval consumed before capture, exact session/peer binding, owned cleanup; no capture on mount/render/import. |
| Audio and Calls | EXISTING | Preserve voice/video/call invitation, PTT/mute/speaker/screenshare, PCmic/system audio source/output, wireless phone mic/playback and audio activity workflow. | Preserve existing OS consent, explicit target, cancellation/late-track release, Stop and actual audio-observation semantics. |
| Resource Registry | PARTIAL | Project existing local/selected-phone/scale/extension observations as available resources; generic full catalog and new registration are not implemented. | GET saved projection remains passive; explicit POST checks, generation fences, stale/prior result/error/source time separate. |
| Extension Center | EXISTING LIMITED | Retain bundled simulator enable/test/failures, local approved profiles/composites, discovery/manual endpoint+fingerprint+one-time secret pairing, scoped read/test/remove. | One existing paired slot/catalog authority; candidate selection is unverified and grants nothing. No marketplace/plugin install implied. |
| Protocols and Adapters | PARTIAL | Organize existing configured gateway/serial/adapter metadata; future protocol drivers/transport reservations stay NOT IMPLEMENTED. | Transport mechanics, protocol semantics and operation grants remain distinct; no implicit device request on page open. |
| MCP and SDK | PARTIAL | Retain selected executable setup/copy/manual client config and finite local initialize/list/saved-read test. Show public SDKs reserved/P9. | No automatic external client configuration writes or public SDK code; local smoke !=actual Codex/Gemini client verification. |
| Workspace | TWO DISTINCT CONCEPTS | Keep domain Resource Workspace name/data separately mapped; implement new presentation-only layout workspaces/templates/manual editor/preview/revision/undo after approval. | Visual layout state must never become resource/session/grant authority or persist tokens/live media. |
| AI Agent | EXISTING LIMITED | Retain MyAI provider/key/model config/local metadata/analytics, NearbyAI shared conversations/revoke/streamStop, saved-context read-only Agent and explicit one-shot reviewed Job read. Add collapsed floating assistant shell, no autonomous resource actions. | Remote context consent/profile token preserved; model text inert; layout proposals need preview/review and distinct permission, no expanded current MCP. |
| Sessions | PARTIAL | Display actual known active operation owners only; no generic authoritative session inventory/API yet. Planned entries must not fabricate sessions. | UI may observe/cancel only through approved operation path; caller timeout is not provider/native completion. |
| Tasks and Workflows | PARTIAL NARROW | Keep current declared replay, explicit audio workflow and relay schedules; generic workflow/job engine remains future. | No new automation just to populate navigation; physical actions retain original approval/policy. |
| Rules and Triggers | PARTIAL NARROW | Represent current supported timers/preferences accurately; mark generalized rules/conditions/editor unavailable. | Importing/enabling UI schema cannot start automation, publish control or manufacture grants. |
| System Health | PARTIAL | Reuse actual CPU/GPU/RAM/device/metadata facts with unknown/stale/source-time states. Sample router/call initial values must not become real dashboard metrics. | Configured/installed/listed !=loaded/inferencing/physical readiness; diagnostics reads remain explicit/current existing contract. |
| Security and Trust | EXISTING LIMITED | Retain camera/audio/screen allow preferences, trusted device save/revoke, external pinned grants and visible legacy scope warnings. No identity migration in P8. | UI styling cannot upgrade claimed-ID/IP trust, durable revoke or WAN backend security. |
| Logs and Diagnostics | EXISTING | Preserve redacted diagnostic log/clear, transfer progress/state and storage notices; add view filters on bounded existing data. | Do not duplicate chat/media/private payloads into logs or add unbounded UI buffers. |
| Settings | EXISTING | Retain dark/light preference, profile/avatar/reset, save folder, autostart, notifications, streaming security, MyAI and gateway settings. | Failed save !=success; preserve fixed redacted errors/current-session uncertainty; layout export excludes credentials/paths/device IDs. |
| Notifications | PARTIAL | Preserve accessible incoming approval/Stop/call controls, desktop notifications/preferences/toasts/unread states; centralized durable notification center is not implemented. | Foreground/focus/lease semantics cannot silently approve capture; toasts are not authoritative operation completion. |

## Source anchors by target screen

| Screen | Existing code anchor |
| --- | --- |
| Home | radar pane/index.html285; app.js180 switchTab,613 renderMasterList |
| Devices | index.html144-201, tab-radar285; app.js535-973,6242 renderWANView |
| Device Groups | No dedicated pane, route or group controller in current UI |
| Chat and Files | tab-chat365; chat-routing.js,chat-transfers.js,history-pages.js; app.js1003-1609,6830-7675,7904-8016 |
| Camera and Screen | tab-cctv491; app.js2406-3425; incoming-media.js; box-counter.js,box-pilot.js; call screen sharing app.js3778 |
| Audio and Calls | tab-voice971; nearby-call.js,audio-capture.js,native-audio.js,wireless-audio.js; app.js3430-3802,7678-7902 |
| Resource Registry | Resource Workspace nested tab-iot/index1823; resource-workspace.js; resource_workspace_handlers.go |
| Extension Center | tab-extensions1753; extension-center.js; localapi/existing extension handlers |
| Protocols and Adapters | IoT connection/compatibility details/index1920+; extension-center.js; existing profiles |
| MCP and SDK | Agents external setup/index1727; agent-connections.js4-40; integrations/mcp |
| Workspace | Resource Workspace existing in IoT; no visual layout/window workspace manager |
| AI Agent | tab-ai1258 and tab-agents1724; app.js3984-4941,8019-8116; agent-connections.js |
| Sessions | Existing call/media/WirelessAudio session UI and ResourceWorkspace pending/attempt views |
| Tasks and Workflows | audio activity workflow; replay lab/index1858; IoT relay schedule controls app.js5342 |
| Rules and Triggers | Existing relay schedule and audio workflow controls; no generic rules pane |
| System Health | IoT Windows hardware diagnostics app.js4975-5140; local Ollama/AI metadata app.js4753-4875; state/stream status |
| Security and Trust | Settings streaming hub/index2596; app.js3658-3770; extension scoped pairing; WAN trust UI |
| Logs and Diagnostics | tab-logs2497; app.js5426-5448; server.go229 logs bounded200; recents/source diagnostics |
| Settings | tab-settings2522; profile/modal/settings handlers; app.js5415-5723; AI/IoT config |
| Notifications | TrayManager notifications, incoming-call/media overlays, header/unread badges and showToast app.js5725 |

## Action/effect catalog to complete before adaptation

This is a source-backed classification checklist, not a new generic permission API. For every replacement bind a trusted action ID to one existing controller and request/response contract. Do not accept a function name, URL, HTTP method or peer address from a widget descriptor. GET or page-open is not evidence of a passive operation.

| Family | Existing behavior to preserve | Mount/render versus explicit action |
| --- | --- | --- |
| Device state/selection | Search/filter/pin, Nearby/P2P/WAN route labels, manual pairing, exact peer/generation capture | Render saved facts only; rescan/pair/probe remain explicitly classified effects |
| Saved resources/extensions | Snapshot freshness, original source time, SIMULATED labels, prior good value and latest error | Cached projection may be allowed; Test/Read/check/revoke need exact explicit existing action |
| Chat/files | Conversation identity, paging/revision, typing, reply/reaction/forward, native picker, upload/folder, outbox/history and progress | Preserve deliberate send intent; network uncertainty does not create retry/WAN replay |
| Media/calls | Incoming approval, selected target/source/output, capture/record/snapshot, PTT/mute/speaker, Stop and late cleanup | No capture/record/stream on layout or view mount; active approved work keeps its real owner |
| My AI/Nearby AI/Agent | Provider config, protected key handling, context selection/disclosure, request cancellation, peer grant/revoke, one-shot approved Job read | No model query or fresh reading from widget render; remote context consent and profile/ref checks preserved |
| IoT/diagnostics | Gateway settings, typed sensor/scale observations, relay schedule persistence, real/unknown hardware metadata | Existing navigation can poll devices; adapt to explicit documented read policy before generic composition |
| Settings/trust | Dark/light, profile, folder, startup/notification/stream permission preferences, protected store failures | Save/reset/revoke are commands; success only after actual outcome, never inferred from local toggles |
| Replay/pilot | Existing bounded import/replay/comparison, saved publication and fixed-camera pilot provenance | Preserve declared simulation versus observed inputs; no new classifier/workflow/physical action |
| Notifications/logs | Incoming consent/call UI, toasts, unread badges, tray notices, bounded server logs | Views display state; notification text never grants authority or proves native completion |

## Reuse and lifecycle rules

Reuse [local-session.js](../../apps/windows/internal/ui/web/local-session.js) before any API access: one-use bootstrap fragment scrubbing, origin-bound credential, off-origin header removal, caller cancellation and401withoutautomaticreplay. Shared components must not replace this authority with a second token/store.

Keep existing pure/injected controller seams: chat-routing/transfers, history-pages, signal-feed, incoming-media, nearby-call, audio-capture, native-audio, wireless-audio, resource-workspace, extension-center and agent-connections. Existing replay/pilot modules remain their current limited capabilities. New UI adapters wrap these seams before any carefully scoped extraction from global app.js.

Use one UI subscription owner for each existing feed and share saved projections between widgets. Dispose view-owned timers/listeners/observers/readers and suppress stale-generation completions; do not implicitly Stop a separately authorized headless job. Incoming media's deny-first focus, Tab/Escape/focus return, expiry and hidden/pagehide detach remain mandatory. Never run both old/new media controllers for a preview or fallback.

Existing `switchTab` calls loaders; IoT schedules remote sensor polling, while global state/media/WAN polling has separate ownership. Do not call these functions by descriptor-supplied names. A renderer/provider-call-zero invariant applies to the new presentation path and reviewed saved adapters, not a retroactive claim that all old tabs are effect-free.

Current sample router/call-history/voice/soil values and decorative ready/version labels are not authoritative observations. New dashboards initialize unknown/loading and render source data or labeled simulated fixtures. Retain old functional behavior without importing misleading sample metrics into the new status model.

## Existing test anchors and proposed additions

The existing [web test directory](../../apps/windows/internal/ui/web/) contains local-session, incoming-media, signal-feed, call/audio, resource-workspace, extension/freshness/profile/composite, Agent, rendering poison, history/storage, delivery uncertainty, settings and replay/pilot tests. Server asset/handler, local authority/ingress, resource completion and root lifecycle tests remain beside their Go owners. The migration acceptance report contains their last executed source epoch; no suites were repeated for this plan.

After plan approval, add meaningful schema/registry poison/boundary and widget state tests, mount/dispose/shared-feed tests, exact-target/revoke/abort action tests, and workspace revision/import/storage/undo/conflict tests. Retain the existing poison/consent/provider-count assertions. Execute real-browser focus/keyboard/pointer/CSS/zoom/visual tests as a separate layer; Node VM DOM doubles cannot establish those properties.

No existing source, route, module, dependency, asset, private configuration or design image was edited by this inventory. General groups, workflow/rules engines, a universal session/catalog API, marketplace, public SDKs and native multi-window behavior remain unimplemented unless separately authorized. P8 plan approval is still required.
