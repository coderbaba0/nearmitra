# Original Audio and Calls - Windows implementation and review

## Current selected-call and global feedback - 17 December 2026

The selected peer is reused directly for Voice/Video/Listen/New Call. A missing or
local target retains the explicit chooser. Existing exact-target/current-owner
and post-permission fences remain; no repeated target confirmation is required.
`components/activity-visual` is the shared passive call/sharing/refresh visual:
state follows the actual owner, sharing requires live, hidden/reduced-motion and
forced colors remain static or paused, and periodic refresh never spins controls.

`components/notification-center` and `adapters/notification-controller` compose
one bottom-right shell surface over the same existing shared state/signal/media
owners. Calls expose explicit captured Answer/Decline without opening another
central call modal; request review retains the existing consent UI. Notices never
steal focus, sound, grant, capture or auto-answer. Dismiss hides presentation only.
The bell counts bounded current-window observations, not universal unread state.

Newest64 incoming non-AI metadata rides opt-in `chat_notice=1` on the existing
state route with independent `chat_notice_revision`. Cached history has one lock,
no new store/network/owner; unchanged revisions do not scan/copy history. No body,
file or attachment fields are projected. Initial history stays quiet; duplicates
are bounded/deduplicated. This fixes the visibility limit of oldest-first128 rows
without promising durable delivery or a complete notification inbox. Existing
state/history continuation responses are unchanged unless explicitly opted in.

Open Chat captures exact current/saved identity; offline history stays read-only.
A same-IP identity replacement disables its action. Unknown IP-only observations
remain informational, and no missing target falls back to another selected chat.
Review-to-Decline now works before page refresh by reusing the truthful connected
global media owner, while new starts still require fresh exact source references.
Its actual browser failure, corrected10 integration cases and earlier preparation/
fixture failures remain recorded. Activity mounting is lazy for pending call cards.

PASS645 Node/60files;21 actual isolated Edge checks and3 clean dark/light capture
checks;27 scoped Go notice/history tests each normal/race/minimum, zero race
warnings;4 secure embed/order checks per compiler. Browser media/signaling/data
are injected isolated fixtures, never live reference data or hardware proof.
Current Home28/Chat32/Camera21 browser preservation also PASS. The inherited
fixtures now supply valid empty passive SignalFeed metadata; Home checks the
new global notice, visible bell keyboard focus, Escape/dismiss/return and no
renotification. Other safety assertions remain. Current hostedCI NOT RUN;
historical8/8 and deferred integration requirements stay.

Clean screenshots: `build/p8-home-preview-20261215/browser-audio-feedback-2026-12-17T07-01-48-997Z`.
Running owned preview PID31332 serves59 source-matched assets at
`http://127.0.0.1:43880/p8.html`; existing `launch-preview.bat` remains reusable.
Evidence: `audio-feedback-browser-agent-result.json`, `audio-notice-projection-result.json`,
`audio-feedback-node-keyboard-final.json`, `audio-feedback-preservation.json`.
Rollback only the hash-matched `before-audio-feedback` owned patch/new-file set,
including shared integration/assets together. Never reset prior P8 work/history,
production binaries or user data. No next screen, cleanup, Git publication or P9.
Earlier direct/visual checkpoints below remain historical evidence.

## Current direct implementation - 17 December 2026

The maintainer requires existing Audio and Calls functionality to run inside P8.
That supersedes the earlier visible-handoff design. The current module has no
production legacy navigation port and never loads `index.html`, an iframe or the
old application controller. Seven widgets, presentation schema and configurable
layout stay intact. Theme-aware native dialogs support New Call, Audio Settings,
Incoming Call and Wireless Audio Request. Both request dialogs are deny-first;
X/Escape decline instead of approving. Dialogs fit1671px and900px Windows canvases.

| Existing supported function | Current direct implementation / existing API |
| --- | --- |
| Voice/video/listen/broadcast | Reused NearbyCall+AudioCapture; explicit selected target, `/api/call/invite`; actual WebRTC negotiation via SignalFeed and `/api/cctv/signal` |
| Incoming answer/decline/end | Opaque current invitation, explicit controls, captured existing flow/peer headers; `/api/call/answer`, `/api/call/decline`, `/api/call/end` |
| Mic mute and PTT | Actual current stream tracks plus existing `/api/voice/mute` and `/api/voice/ptt` metadata; hold/release, key/pointer cancellation, blur/pagehide release |
| Video and screen sharing | Existing connected-call reserved sender, actual browser picker/track replacement, local/remote video slots; no new media owner |
| Speaker and blocked autoplay | Actual HTML audio mute/play control; no fabricated output-route change |
| Mic selection/test | Explicit browser enumeration through opaque IDs; selected `getUserMedia`, actual analyser RMS/dBFS, Stop releases tracks/context |
| PC system/tab/mic/mixed audio | Existing WirelessAudio+AudioCapture+NativeAudio/worklet; explicit `/api/audio/loopback?device=...` with existing loopback header only for native capture |
| Phone mic / incoming wireless | Existing request/offer/answer/ICE protocol through scoped `/api/cctv/signal`; explicit local consent, actual volume/mute/resume/Stop |
| Windows outputs | Explicit `/api/audio/devices`, private IMM IDs mapped to opaque UI IDs; selects capture endpoint, not HTML playback sink |
| Activity workflow | Explicit GET and existing header-bound POST `/api/audio/activity-workflow`; preference status only, no inference/capture from enabling a screen |
| Call observations | Actual `getStats` RTP counters/levels and current-window observed call history; absent measurements stay unknown |

The new private `audio-media.js` orchestrates existing call/capture/signal owners.
`audio-wireless.js` wraps the existing wireless/native/capture engines, retaining
real capture/read/stats/send/context/cleanup promises without changing those
engines. `audio-controller.js` retains metadata, opaque target refs and the closed
`ui.audio.command` action port. Streams and raw routes/endpoints never enter
presentation schemas/layout storage. View media elements bind once and survive
widget rearrangement. Pending owners block leaving or replacement until Stop and
actual retirement; disposal force-unsubscribes the parent feed even when an OS
permission result cannot be canceled.

An explicit known offline/LAN target may be attempted as in the existing client;
absence of a current exact reference never falls back to another device. Admitted
setup revalidates its original private identity after permission and before sending
an invitation/offer. The late-target regression first reproduced an unwanted
invitation, then voice/incoming/wireless cases passed. An actual current call keeps
its captured owner; unrelated selection cannot change mute/End/ICE authority.
Backend mute/PTT endpoints are global metadata setters, without an immutable
browser call-reference parameter. Their flags are not a new authorization source;
actual track controls remain bound to the current browser session. Existing
legacy peer identity/trust limitations and integration requirements remain.

Stop releases actual media immediately, retains uncooperative permission/body/
getStats/context cleanup and captured signal release requests, and prevents a
successor from inheriting earlier work. Failed remote End is reported unconfirmed
and refuses fresh capture; no automatic retry, replay or claimed remote rollback.
A real consent focus RED fixed opening a wireless modal before Decline became
visible. Old failed receipts and source-epoch guard stops remain evidence.

Group rooms/join/scheduling/general audio recording and a generic multi-device
mixer have no existing backend and stay planned. No sample history/equalizer,
photos, E2E/codec/latency/loss badges or invented session durations become data.
History is bounded to50 observed current-window calls in memory; old localStorage
samples and private user settings are not imported, changed or deleted. Only actual
connected-session time and measured RTP/mic observations are displayed.

Current validation:564Node/55files;26direct actual Edge checks on final runtime
assets;6focused dialog checks; Home28/Chat32/Camera21 preservation;4Go asset/order
checks per exact compiler. Browser/media tests inject isolated fake devices and
existing API payloads; actual phone/OS capture/playback/screen-reader/deployed
certification was NOT RUN. HostedCI current epoch NOT RUN, historical8/8 and
deferred Android/identity/WAN/ZIP/hardware requirements remain unchanged.

Evidence: `build/p8-home-preview-20261215/audio-functional-final-result.json`.
Rollback: matched `before-audio-functional/ownership.json` and owned new adapters,
view and browser-test hashes together with explicit manifest/load-order entries.
Never reset cumulative P8/Core/default UI/private configuration/history. The
original nearby-call/signal/native/wireless/capture engine bytes and production
binaries are preserved. Only the owned development preview is rebuilt.

The following original presentation/handoff checkpoint is historical; its claims
and executed tests remain dated evidence and do not describe the current controls.

17 December 2026. Continuing the authorized next CONNECT original after Camera.
The new Windows presentation reuses the trusted schema/registry, existing shared
shell/layout and authenticated runtime feed. Existing default UI, Core and prior
screens remain. Final visual approval is pending; no next screen is authorized.

## Original and reusable composition

[Original06](../design/windows/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/06_Audio_and_Calls_Original.png)
supplies six tabs, five summaries/New Call, the calls/devices list and quick actions,
a central two-participant call stage, routing/output panels and a group-call footer.
The shared navy/light themes, typography, Microsoft/custom icon registry, sidebar,
assistant, focus and subtle hover surfaces are reused. Neutral participant glyphs
replace the reference photographs until the existing visible media owner supplies
actual media. No sample people, levels, rooms, timers or recording counts become
runtime facts.

Seven reusable `nearmitra.audio.*` definitions bind to the `ui.audio` projection:
`stats`, `active-calls`, `quick-actions`, `call-stage`, `audio-routing`,
`audio-devices`, `group-call`. The original arrangement is the customizable default.
The separate `nearmitra.ui.audio.layout.v1` record holds only the closed panel
order/visibility and calls-list width22-35% (default28%). Summary/list/stage remain
visible; four optional panels can move, hide and restore. Undo/redo, preview,
cancel, revision/conflict handling and bounded storage reuse the existing engine.
Node identity survives rearrangement; layout data cannot name APIs or start work.

## Existing working functionality

| Surface | Explicit functional path | Preserved requirement |
| --- | --- | --- |
| New Call / Start Call / selected device | Fixed visible existing Audio/Calls controller with exact online Nearby target or local selection | User chooses voice/video action in its existing controls; no call on mount or selection |
| Mic / video / speaker / End | Current call-owner controls, independent of unrelated selected device | Reported active/ringing owner required to offer controls; visible existing owner rechecks actual state |
| Screen sharing | Existing Calls setup and screen-sharing control | Existing connected-call requirement and OS browser picker remain |
| Local microphone / PTT / mute | Existing microphone test and source controls | Explicit OS consent, retained owner and actual cleanup; no synthetic meter |
| PC audio / phone microphone | Existing wireless/native audio controllers | Exact target where required, source/output choice, explicit connect/playback/Stop |
| Playback outputs | Explicit authenticated GET `/api/audio/devices` | Windows render-output metadata only; no capture, loopback POST or automatic selection |
| Audio activity / workflow | Passive accepted Resource Workspace WASAPI observation; explicit workflow-control handoff | Observation does not start capture; activity is not speech, audibility or device readiness |
| Settings / history | Fixed existing source/output settings and Recents Calls view | No invented history records; old supported controls stay reachable |
| Group/join/schedule/broadcast/general audio recording | Planned/unknown | No new group engine, automation, mixer, recording API or fabricated state |

The UI intentionally does not promise a new media owner: actual calls/tracks,
recorders, input/output selection and consent continue in the existing visible
controller after explicit handoff. No hidden legacy iframe or duplicate controller
runs under the new page. Its two-participant stage is honest control metadata,
not a fake video stream.

## Projection, identity and lifetime

The adapter subscribes only while Audio is active. Page transitions remove the old
Chat/Camera/Audio observer before activating the successor. Home retains one serial
feed and one existing incoming-media consent owner. The accepted audio observation
comes from the already fetched `/api/resources/workspace` response; no extra poll
or new backend route is added. Failed Workspace reads supply no retained observation
as fresh. Private endpoint IDs stay inside the adapter, never in schema/layout.

Only current `/api/state.voice` booleans and reported peer name are shown. There is
no immutable call ID, duration, universal call/session inventory, browser connection
state or measured quality in that contract. The active call participant uses the
reported peer, not the unrelated selection. Seeded legacy history, sinusoidal levels,
static codec/latency/loss/E2E labels and reference stats are excluded from the new
projection. Audio observations must be version1, internally coherent and no more
than30s old; active capture alone does not prove audio activity.

Device claims remain private; opaque monotonically assigned source/output IDs are
projected. Exact selected Home targets survive the24-row presentation cap; vanished
or changed identity/address remains stale rather than adopting a successor. Local
and current-owner handoffs carry no selected peer. Declared controls map only to
fixed trusted action IDs/selectors, never descriptor-provided URLs or functions.
Call History uses a source-owned Recents/Calls focus bridge; it only changes the
visible history tab and does not dispatch a call.

Output refresh is explicit, bounded to256KiB/256 returned records/24 visible rows,
with one pending owner retained through actual response-body retirement. Late,
retired, disconnected or denied results cannot publish. Failed/disconnected scans
retain names only as stale. A401/403 stops reuse and never replays. No output ID,
private error body or endpoint goes into layout storage. These are UI metadata
limits, not a new backend/device quota or process memory claim.

## Validation and remaining review

Scoped Node, exact asset-manifest/compiler and isolated real-browser checks are
recorded in the existing `build/p8-home-preview-20261215` evidence root. Results
and comparison paths are indexed in `audio-final-result.json` after acceptance.
The browser fixtures exercise actual shipped scripts with synthetic metadata only;
they never use actual user conversations, capture, calls, playback or devices.
Physical/native/deployed and screen-reader behavior are not newly certified.
Current hosted CI is NOT RUN; historical8/8 and remote settings remain unchanged.
All deferred Android/identity/WAN/ZIP/hardware/browser/deployed integration
requirements preserve their status. No P7/migration regression suites are repeated
for this presentation-only change.

Rollback uses hash-matched owned beforecopies under `before-audio` plus the owned
new Audio modules/tests/receipt, together with their explicit manifest/load entries.
Never reset cumulative P8/Core/Chat work, private data or user configuration.
Production binaries, SDK/license provenance, checkpoints1832088/d848020 and Git
history stay preserved. No cleanup, commit/push/merge/release/P9 or following screen.


## Executed acceptance and running preview

| Gate | Executed result |
| --- | --- |
| Affected Node contracts and UI |497PASS /0FAIL /0skip,53files, Node22.13.1; `audio-node-final.json` |
| Audio actual Edge functional |20checksPASS, `browser-audio-2026-12-17T04-56-56-337Z/result.json` |
| Targeted Audio title/default geometry |7checksPASS, four dark/light1671/900captures, `browser-audio-2026-12-17T04-59-16-726Z/result.json` |
| Shared-page preservation |Home28 / Camera21 / Chat32 actual Edge checks PASS |
| Exact Go1.26.12 asset manifest/order |4PASS; `audio-assets-normal-414bee3b/result.json` |
| Exact minimum Go1.25.0 asset manifest/order |4PASS; `audio-assets-minimum-dca334ec/result.json` |
| Built development preview |desktop/ok,46served assets equal source; `audio-live-verification.json` |

Independent review found and fixed the invalid hyphenated action name without
relaxing the trusted registry, unsupported icon-factory sizes, source-order slicing,
offline peer affordances and900px title wrap. Raw failed Node/preparation receipts
remain. Edge's initial GPU AccessDenied occurred before any UI assertion; the
same isolated fixture passed with ordinary reviewed subprocess permissions and
without disabling browser sandbox or weakening checks. The Browser skill connection
still fails before JavaScript with missing sandboxPolicy; existing isolated Edge/CDP
fallback was used. Browser instances retired; no actual user/hardware operation was
automated. Reports distinguish fixture-only native output metadata from real devices.

Current development preview PID22608, SHA256 `a9faeb55ccbb10c6e99e6ed0fc0547317ebe79d07be2d393535327dddd503e46`. The prior process was absent,
ports were free, and no installed app was stopped. Production binaries are unchanged.
Open `http://127.0.0.1:43880/p8.html` and choose CONNECT > Audio and Calls.
`launch-preview.bat` remains reusable. This is the already authorized normal desktop
composition and its configured services; individual call/capture/playback still
need explicit existing actions. Visual approval is pending.

Compare the reference and both themes in
`build/p8-home-preview-20261215/Audio-comparison.html`.
Screenshots use isolated labeled fixtures; the running application uses authentic
runtime facts or unknown states. No screenshot fixture is a production data source.
