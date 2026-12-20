# Original Camera and Screen - Windows implementation and review

## Current direct implementation - 17 December 2026

The maintainer rejected handoff-only Camera functionality. The new module now
runs the existing supported operations directly; production Camera composition
has no legacy navigation port, iframe or dependency on old app.js. Its six trusted
widgets, presentation schema and configurable layout remain. Setup/settings/media
storage dialogs reuse themes, icons, activity and lifecycle components.

| Existing capability | Direct implementation and preserved contract |
| --- | --- |
| Local camera and microphone | Explicit `getUserMedia`, actual video/audio tracks, real enumeration/opaque camera choice, switch, mic mute, Stop; no capture on mount |
| Remote camera | Same SignalFeed delivery owner, captured `stream_offer`/answer/ICE/Stop protocol through `/api/cctv/signal`; actual accepted/connected/live track only |
| Remote hardware | Existing `/api/cctv/remote-ctrl` switch/torch/mic commands for the captured current peer; HTTP acknowledgment is not proof of physical state |
| Snapshot | Raw current video canvas PNG and `/api/cctv/upload-snapshot`; source rechecked before upload; save success only on confirmed response |
| Recording | Existing raw MediaRecorder formats/chunks and `/api/cctv/upload-recording?ext=...&dur=...`; stop/save/error/uncertain ownership retained |
| Saved media and folder | Actual successful current-window items, existing `/api/open-recordings` only on explicit action; no invented file catalog/count/storage usage |
| Pixel effects | Actual raw-pixel transforms plus explicit existing `/api/cctv/filter` metadata synchronization; legacy IDs use truthful effect labels, no semantic AI claims |
| Fixed-camera pilot | Existing byte-preserved BoxCounter, actual frames and calibration/region/direction/line/start/stop/reset; existing `/api/cctv/box-crossing` declaration, unverified recognition |
| Screen/call sharing | Same global AudioMedia/Call owner and browser picker inside Camera; explicit call setup/control/End and sharing, no navigation to old UI or separate call engine |
| Incoming camera | Single existing consent/lease/immutable binding and approved stream; direct preview/Stop, no copied approval flag or second capture |
| Fit/mirror/fullscreen/layout | Presentation only; appearance reset does not restart capture, separately labeled Reconnect does |

`camera-media.js` owns only the current UI camera session and delegates existing
artifact/vision/call contracts. `camera-artifacts.js` retains actual snapshot,
recorder and final-save work; `camera-vision.js` consumes actual pixels and the
existing foreground counter. `camera-controller.js` exposes only trusted fixed
`ui.camera.command` inputs in production. Routes, bearer/signal/permission owners,
stream protocol, Core, backend storage and dependencies remain unchanged.

Local Start discloses camera plus microphone; a selected exact target starts
directly. Raw stream/device/route/session/credential objects never enter schema
or layout storage. Opaque source IDs cannot adopt a same-address replacement.
Setup rechecks its original target after OS permission and before sending offers.
Remote media remains private until the original PC has accepted/connected and its
exact live track is eligible. Legacy companions do not echo a camera session ID;
IP/fresh-PC/received-time continuity preserves the existing compatibility limit,
not a new authenticated peer identity or universal session guarantee.

Stop closes actual capture/PC promptly, then retains recorder stop/chunks/upload,
signal release and uncooperative promises. A later Stop cancels a pending reconnect.
Source loss invalidates old vision calibration and queued crossing publications.
Failed/unconfirmed cleanup fences fresh Camera and Audio admission; local retirement
is not remote acknowledgment. Incoming/wireless player transitions bind only after
view commit, preserving one active player; pending detachment does not grant audio.
The real default-player binding failure and corrected regression are retained.

Screen Sharing's Other Device choice cannot launch a LOCAL display picker: its
owner must start sharing from its own call controls. This PC/App Window use the
existing connected-call picker. No missing remote-screen-control API was invented.
Group/multi-camera engines, generic camera catalog, broadcast/view-link service,
recording library/storage statistics and semantic AI scene recognition stay planned.
Legacy seeded AI/demo annotations are not live facts. Effects and recordings use
raw pixels/streams as before; a preview visualization is not a processed saved video.
Foreground counts are unverified crossings, not inventory, object identity or a
new classifier. Recording remains RAM-backed with the existing bulk save behavior;
no new media quota/upload deadline, streamed-upload backend or hard RAM bound.

PASS737Node/64files;21 actual isolated Edge direct-flow checks+6 clean captures,
all239 asset hashes equal current source.4 secure embed/order checks per exact
compiler. Actual media/PC/recorders and API data are injected isolated fixtures;
physical camera/phone/display/WASAPI/deployed/screen-reader certification NOT RUN.
HostedCI current epoch NOTRUN; historical8/8 and deferred integration gates remain.
Full P7/migration/Flutter/SDK regression suites were not repeated for this slice.

Current owned preview PID35404, source-matched at `http://127.0.0.1:43880/p8.html`.
Use `launch-preview.bat`, then Camera and Screen. Clean captures are under
`build/p8-home-preview-20261215/browser-camera-direct-2026-12-17T07-43-21-248Z`.
Authoritative evidence: `camera-functional-final-result.json`, `camera-final-node.json`,
`camera-direct-browser-source-verification-filter.json` and compiler receipts in
that existing evidence root. Rollback only matched `before-camera-functional`
owned files/new-file hashes/shared embedding and integration hunks. Preserve all
prior P8/Core/default UI/private data/history. No cleanup/Git publication/release,
P9 or following screen; running visual/manual review remains next.

The earlier Camera presentation/handoff checkpoint below is historical. Its source
epoch and test outcomes remain intact and do not describe the direct controls.

16 December 2026. The maintainer requested the next CONNECT original after Chat.
This implements the Camera and Screen presentation at
`apps/windows/internal/ui/web/pages/connect/camera/`, over the existing trusted
schema/registry/layout and shared authenticated desktop feed. Production default
UI/Core and all previous screens remain. This is scoped technical acceptance;
visual review is pending, not final P8-E/P8-H, physical or release acceptance.

## Reference and reusable composition

[Original05](../design/windows/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/05_Camera_and_Screen_Original.png)
supplies the six-tab row, five summaries/Start Session, large left camera area,
lower-left quick actions and three right panels. Existing Windows typography,
icons, flat navy/light surfaces, subtle outlines, sidebar scale and assistant are
reused. Header uses Camera & Screen on one line. The live-area footprint exceeds
Quick Actions by more than2x at1671px; actions remain compact rather than reserving
an entire column height. Both themes and900/1366/1671px views are checked.

Six source-owned widget definitions are registered as `nearmitra.camera.*`:
`stats`, `live-view`, `quick-actions`, `screen-share`, `display-layout`, `sessions`.
The original arrangement is a default presentation profile, not one permanent
HTML dashboard. Its versioned `nearmitra.ui.camera.layout.v1` record contains only
order/visibility/width. Live view, quick actions and summaries stay mandatory;
right panels can move/hide/restore; width45-70%, undo/redo, cancel, revision checks
and saved-layout conflict handling reuse the existing layout engine. Layout edits
retain exact component nodes and cannot create camera or permission operations.
Tile choices2x2/3x3/1+3/1+4 change presentation only; custom multi-stream operation
remains planned. No new monolithic app.js/style.css, dependency or renderer stack.

## Existing functionality and truthful limits

| Surface | Current functional path | Preserved boundary |
| --- | --- | --- |
| Live View / Start Session | Select current device and explicitly open existing CCTV controls | No capture or remote signaling on mount; existing local/remote controls remain the actual media owners |
| Snapshot / recording | Exact source handoff focuses existing `captureCctvSnapshot()` / `toggleCctvRecording()` controls | No canvas capture, recorder or microphone automatically created by the new widgets |
| Recordings | Explicit handoff focuses existing `openRecordingsFolder()` button | User still invokes the folder action; no fabricated recording catalog or render-time Explorer launch |
| Screen Share | Visible Audio/Calls handoff, `focus:screen` | Existing connected-call requirement and browser display picker remain; a hidden CCTV control is not treated as screen sharing |
| Camera Settings / advanced controls | Visible original CCTV controls, selected peer preserved | Filters, pilot/demo provenance, switch/mute/Stop/consent and cleanup remain with their original owners |
| Multi-camera / layouts | Arrange metadata/control tiles | Generic multi-camera/multi-display engine, IP-camera catalog, broadcast and view-link service remain planned |
| Active Sessions | Only known camera/call owner flags | No universal session inventory, duration, live track count or stream-health claim |

The new grid shows device camera controls and honest no-track placeholders; native
media tracks are still displayed by the existing visible controller after handoff.
A discovered device is not a verified available camera. `/api/state.cctv` supplies
only owner `active`, `selected_filter`, `is_recording`, `torch_on`; its flags do not
reliably represent browser-local getUserMedia/MediaRecorder state. Summary labels
explicitly scope them to reported desktop owners. Camera/screen counts, storage,
recording lists, FPS/resolution and media readiness remain unknown when not
reported. Decorative defaults/generated filter values in the old provider are
not imported as observed facts. No sample image, source URL, camera feed or sample
metric is shipped as live application data.

## Action, identity and lifecycle contracts

The private Camera adapter subscribes only while its page is active. Page changes
remove the Chat/Camera observer before activating its successor, retaining the
single serial runtime feed and existing single incoming-media lease/dialog.
No new poller, permission/session authority, getUserMedia/getDisplayMedia call,
media element, capture/recording worker or backend API is added by this page.
Deactivation clears actionable refs/connection state; a fresh feed is required
before reopening a control. Denied/invalid metadata fails closed.

The trusted action vocabulary is only `ui.camera.controls` with an exact fixed
control plus current opaque source ID. Private peer ID/address/claim stay outside
widget schemas and persisted layouts. Source IDs are monotonic, stable across
peer reorder and never retarget an old button to a new address occupant. Projection
is bounded to24 cards, retaining the explicitly selected target before applying
that bound. An exact Home-selected target beyond card24 reproduced a RED failure;
the corrected ordering preserves it. Unknown fields/accessors are rejected.
Selection, query, filters, tab and tile-layout changes are passive. Async navigation
stays pending until it returns, and retired controls cannot dispatch. Camera,
snapshot, record, settings and recordings intents go directly to the visible
legacy controller, avoiding a navigation loop into this new page. Screen intents
go to Audio/Calls. The existing advisory handoff TTL/target checks and final
resource/media consent remain mandatory; layout state never authorizes capture.

## Executed checks

Evidence reuses `build/p8-home-preview-20261215`.

| Check | Actual result | Receipt |
| --- | --- | --- |
| Affected Node / Nodev22.13.1 |443PASS/0skip across51files |`camera-node-accepted.json` |
| Camera adapter / widgets |15 /16 focused PASS, included above |`camera-controller-agent-result.json`, `camera-view-agent-result-v2.json` |
| Actual isolated Edge Camera |21PASS |`browser-camera-2026-12-16T11-42-03-880Z/result.json` |
| Clean default geometry + dark/light images |3PASS |`browser-camera-2026-12-16T11-42-51-857Z/result.json` |
| Home preservation |28PASS |`browser-functional-2026-12-16T11-43-20-721Z/result.json` |
| Chat preservation |32PASS |`browser-chat-2026-12-16T11-43-21-186Z/result.json` |
| ExactGo1.26.12 secure asset/order checks |4PASS |`camera-assets-normal-a7590eb5/result.json` |
| ExactminimumGo1.25.0 asset/order checks |4PASS |`camera-assets-minimum-c5220325/result.json` |
| Built current preview / actual served sources |desktop/ok;42asset hashes equal disk |`camera-launch-result.json`, `camera-live-verification.json` |

Browser checks cover source order/selection/fences, filter/search, tabs, exact
handoffs and actual legacy target panes, no capture/Explorer, one feed/consent,
layout conflicts, themes/hover/geometry/focus/forced colors/reduced motion, denial
and existing prior-page roundtrips. All use synthetic API fixtures. The known
Browser connection fails before JavaScript (missing sandboxPolicy); established
isolated Edge/CDP fallback is used without installing dependencies. Physical
camera, actual recording/snapshot, Explorer, display picking, Android, browser
interoperability and deployed behavior were not newly tested or certified.

Retain initial profile-registration/test-fixture failures, Unicode preparation
failure, target-cap RED and earlier geometry-pass epoch. Visual inspection found
the real generic100%-height inheritance bug: Quick Actions grew excessively;
Camera-specific intrinsic height plus a bounding regression fixed it. All earlier
failed receipts retain their actual status. These scoped UI gates do not repeat
P7/migration or become a new full application/race/hosted-CI run.

## Running preview, preservation and rollback

Old exact owned preview26520 gracefully exited0. Only the same ignored development
output was rebuilt with approvedGo1.26.12. Current owned PID5088, SHA256
`e908acd1c15d6342b10672c3a58214d7b6275bc317857e3c8eaeb79eb1de213d`, desktop/ok.
Open `http://127.0.0.1:43880/p8.html` > CONNECT > Camera and Screen, or use the
existing double-click `launch-preview.bat`. Normal runtime startup retains the
maintainer's earlier approval and configured services; the new page adds no
implicit media activation. `Camera-comparison.html` contains original/current
views. Review captures use isolated fixtures; actual application uses its runtime.

Production outputs, previous Chat implementation/backend, Core/platform/protocols,
SDK234, pinned icon87/licenses, private configuration, existing history/checkpoints
and Git staged content are protected by `camera-preservation.json`. Current hosted
CI NOT RUN; historical8/8, remote settings and deferred integration requirements
remain unchanged. No cleanup, staging/commit/push/merge/release/P9 or next screen.

Rollback only hash-matched `before-camera` copies/new modules or selected owned
hunks together, including adapter/view/layout/entry/embedding. Never reset cumulative
P8 work or remove private configs/user media/history. Rebuild only the same preview
path if needed. Current hashes/receipts are indexed in `camera-final-result.json`.
Next action is visual review of this running Camera screen; Audio and Calls is held.
