# P8 Windows UI - feature parity and source map

## Current Logs lower-card layout correction

19 December 2026. Logs and Diagnostics' Analytics/Warnings cards retain natural
content height instead of shrinking into header strips below Diagnostic Tools.
Existing column/page scrolling now hands off vertically at the inner edge so
last content remains reachable above the footer. Shared font/icon sizes, trusted
widgets/layout IDs and all log/diagnostic actions remain unchanged.

118 affected tests and 15 real-browser fixture groups PASS across both laptop
themes/scales, complete card/body bounds, native keyboard/wheel reachability and
optional reorder/hide/show/undo. Earlier keyboard failures retain their status.
Same owned preview/317 assets only; prior full JS/Go/CI/deferred evidence keeps its
source epoch. Production/private data/history/four packages remain preserved.
No new backend/dependency/permission, IoT, cleanup, package or Git publication/
release/P9. Evidence/rollback:
build/p8-home-preview-20261215/logs-column-final-result.json and matching beforecopy/
scoped patch.

## Current contextual navigation and successful WAN Chat entry

19 December 2026. Confirmed direct/PIN/accepted incoming pairing and an actually
open current WAN channel now lead to the exact device's canonical Chat through
existing owners. Pending/failed/uncertain/declined/cancelled outcomes do not.
Nearby/LAN priority and offline text policy remain unchanged; no extra connection,
send, retry or permission is introduced by navigation. Same selected-conversation
entry preserves its valid reply/draft/history/typing state.

All 20 pages share a compact contextual Back button before their first controls,
outside tablists. Card/action entry creates a bounded memory-only page-ID trail;
initial/direct menu entry clears it. An active menu click does not reselect a
device. Existing busy/media/cleanup gates commit Back only after success. Newer
successful navigation cancels superseded deferred WAN redirects.

2,451 web tests and 15 functional browser groups PASS, including all 20 anchors,
nested pointer/keyboard Back, active-menu reset, both laptop themes, exact WAN
Chat transitions, prior wire/ACK and auth/cleanup. Same owned preview/317 assets
only; production, private data, history and four earlier packages are preserved.
Hosted CI and real physical/deferred gates retain their actual epoch; offline
attachments stay deferred. No new backend/dependency/permission, IoT, cleanup,
package, Git publication/release/P9. Evidence and scoped rollback:
build/p8-home-preview-20261215/context-navigation-final-result.json and matching
context-navigation-before.json/context-navigation-owned.patch.

## Current Camera preview toolbar correction

19 December 2026. The same ten current-camera controls now appear as a lightly
translucent vertical icon rail inside the preview at top-right. No bottom action
row consumes preview height. Native button names, state/availability, hover/focus,
tooltips, current media/consent ownership and Fullscreen are preserved. A bounded
scroll rail retains every action on short laptops; solid forced-color/reduced-
transparency fallbacks preserve visibility. Screen/call toolbar is unchanged.

30 Camera view tests and 24 direct functional browser groups PASS, including
both themes, laptop scaling, keyboard access and injected media/snapshot/record/
Stop cleanup. No physical action or new backend/dependency/permission. The same
owned preview/317 assets are updated; production, private data, four earlier
packages, history and hosted/deferred qualifications remain intact. No cleanup,
new package, IoT, publication/release/P9. Evidence/rollback is in
build/p8-home-preview-20261215/camera-toolbar-final-result.json and matching
camera-toolbar-before.json/camera-toolbar-owned.patch.

## Current WAN pairing integration correction

19 December 2026. Incoming WAN pairing now uses the existing shared notification
and authenticated WAN owners across pages, with a deny-first Accept/Decline dialog
when visible and unobstructed. Cancel is focused and sends nothing; exact private
request references retire on change/removal/auth loss. Backend polling preserves
an unchanged request's first-observed time and retires successful empty snapshots.
No remote identity, durable trust or complete inbox guarantee is inferred.

Outgoing direct/PIN pairing retains the existing backend approval flow with a
route-specific 90-second frontend deadline instead of the previous 15 seconds;
ordinary actions remain 15 seconds. Pending cleanup/unconfirmed outcomes never
trigger automatic retry. Compact footer/actions align with the sidebar bottom at
the existing two-row height, and narrow WAN controls fit both laptop themes.

2,433 web tests, affected WAN Go normal/minimum/race each 35 tests, and 12 WAN plus
18 Chat browser groups PASS. Same 317 assets and actual NearMitra AI preview title
verified; existing Chat performance/security/queue/media owners remain preserved.
Only the same owned preview changed; four earlier packages and production/private
data remain intact. Real two-device WAN/Android/deployed acceptance and current
hosted CI remain unexecuted/qualified. Offline file/folder queue remains deferred.
No new dependency/permission, IoT, cleanup, package, Git publication, release/P9.
See [pairing evidence and rollback](P8_CHAT_WAN_POLISH.md).

## Current Chat performance correction and title

19 December 2026. Existing trusted widgets, schema/registry/layout and backend
owners remain unchanged in scope. Per-projection history work drops194to1; parent
composition uses the supplied Chat snapshot. Shared safe immutable normalization,
keyed no-op views and one composer height measurement remove redundant draft
work while exact target/auth/actions remain fresh. Mutable/frozen-poison and
resize/focus/scroll/cleanup regressions pass. P8 window title is NearMitra AI.

2,426web and18 isolated integration browser groups PASS; a separate1,952-row,
60-conversation/64-visible-message browser fixture validates both themes. Typing
medians22.7/21.5ms, cached navigation59.9ms, scroll16.6/16.4ms; full incoming revision
672.7ms and maximum long task185ms remain explicit limits. These are synthetic
local observations, not physical or universal responsiveness acceptance. The
before-browser60s conversation-selection timeout and preparation/RED failures
remain recorded. Same preview/317assets verified; no new package or backend.
See [performance evidence and rollback](P8_CHAT_WAN_POLISH.md).

## Current shared-shell and Chat correction - local validation PASS

19 December 2026. Shared Windows footer uses eight balanced slots in two compact
rows at laptop widths, retaining its60px height and stable numeric geometry.
The existing monitoring action now uses the NearMitra logo. Header profile shows
saved avatar metadata or a PC fallback, with a restrained accent ring honoring
hidden/reduced-motion/forced-color settings. The notification badge is larger and
uses the shared accent. No future Bluetooth/COM/NFC state is manufactured.

WAN rows retain opaque order, selection, scroll and open-menu DOM/focus across
poll reorder, reachability and timestamp changes. Real removed/changed bindings
still retire. Cached Chat stays visible without list/thread loader flashes on
send or background refresh. Initial data and unresolved requested threads retain
truthful loading. Review reproduced a pending-send/navigation race: when an old
send finished before the next selected-target feed, the prior thread could become
actionable. Exact pending-target admission now remains fenced through resolution;
coherent absence retires it, incomplete history pages preserve it. No extra feed,
read owner, transport or backend was added.

Final2,419 web tests/150files PASS5.841s;142 affected tests PASS4.391s. Four new
Chat regressions pass, with3 original RED failures preserved. Eighteen isolated
browser groups PASS:317 frozen assets,26 screenshots, both laptop themes/DPRs,
zero page/API errors and owned-browser retirement. Actual Home fetch/body lease,
unfinished HTTP responses and CDP each have maximum1 in the final run. An earlier
intermittent CDPmax2 and diagnostic source-freeze failure remain recorded; no
threshold was relaxed and no unproved root cause is claimed. No Go/P7/migration
suite was repeated because their source did not change in this correction.

Only the same idle owned local preview was gracefully refreshed through
launch-preview.bat; all317 served assets match current source/MIME. Core/default
UI, production/physical-test outputs, private data/settings/keys, SDK/licenses and
Git history/index are preserved. Evidence/rollback: build/p8-home-preview-20261215/
footer-profile-loading-final-result.json and matching beforecopies/scoped patch.
Prior offline text/CAS, native WAN, selected-device tabs and all earlier pages
remain preserved. Offline file/folder queue implementation remains deferred;
[its policy](P8_OFFLINE_ATTACHMENT_QUEUE_PROPOSAL.md) is proposal only. Hosted CI
NOT RUN; historical8/8 and physical/Android/WAN/deployed/external-client/screen-reader/
deferred integration requirements retain their actual scope. No IoT, dependency,
permission, cleanup, package, publication, release or P9. Earlier entries retain
their original source epochs.

## Current offline text, WAN row actions and selected-device details - local validation PASS

19 December 2026. Offline text is saved as Queued through the SAME authenticated
Chat/history owner. When the exact route returns, the existing shared feed drains
confirmed queued text, including away from Chat. An atomic history Queued-to-Sending
claim prevents competing P8 windows admitting the same automatic attempt. Unknown
or lost delivery/claim outcomes never silently replay; this is not an exactly-once
remote delivery guarantee. Queue hydration is required after restart; no separate
startup queue poller was added. Offline reachability stays Offline and grants no
media, typing, pairing or resource permission.

Home's WAN settings is immediately LEFT of the lower original-size device search,
only in WAN mode. Saved WAN cards have actual in-card Pin/Remove menus; Public Radar
rows have Connect with only the exact operation review, not the full WAN manager.
Unchanged shared-feed updates preserve an open menu/focus; popup placement and
vertical items match both themes. Devices Resources/Sessions/Logs tabs remain on
Devices and show only exact-selected saved facts/owner observations. No unrelated
global logs, fabricated remote registry or new device requests are introduced.

Final2,410 web checks/150files PASS (4.167s,0fail/skip). Fifteen isolated browser
groups PASS:317 frozen assets,21screenshots, both short laptop/DPR sizes/themes,
actual menu anchoring/focus, offline text/background delivery and scoped inline tabs;
zero page/API errors, one shared feed and owned browser retired. Twenty-five
focused Go checks PASS each on approved1.26.12 normal, exactminimum1.25.0 and
pinned Windows race (zero race warnings). Four affected asset checks per compiler
PASS. Independent review's reproduced duplicate-attempt finding, browser menu
geometry/cache failures and fixture/preparation failures remain historical evidence.

The maintainer explicitly deferred offline file/folder queue implementation:
[storage and retention proposal](P8_OFFLINE_ATTACHMENT_QUEUE_PROPOSAL.md) is ready
for separate approval. Current offline attachments fail clearly without a fake
Queued status, payload traversal or old-UI navigation. Existing online file/folder
flows are preserved. Only the same owned preview is refreshed after these gates.

Evidence/rollback: build/p8-home-preview-20261215/offline-wan-inline-final-result.json,
offline-chat-claim-result.json and matching owned beforecopies/patches. Core/default
UI, production/physical-test outputs, private data/settings/keys, SDK/licenses and
Git history are preserved. Hosted CI NOT RUN; historical8/8 and all actual physical,
Android/WAN/deployed/external-client/screen-reader/deferred gates keep their scope.
No IoT, dependency/permission, cleanup, portable package, publication, release or P9.
Earlier entries below describe their original source epochs.

## Current WAN control placement and Online-dot correction

19 December 2026. WAN settings is now ONLY in Home's WAN-mode Devices and
Resources toolbar, immediately RIGHT of the lower device-search field. It is
absent from the common top search/header and hidden in LAN/P2P/other modes.
The same existing WAN dialog/controller and reviewed actions are reused.
Home's prior solid dot is restored; Chat list/header and WAN Online labels use
small plain green dots without verification checks. Message delivery ticks,
reachability semantics, loaders, menus, private media opening and footer facts
remain intact. No controller/backend/authority or saved preference changed.

72 affected component/navigation checks and13 isolated browser groups PASS:
317 frozen runtime assets,14 screenshots, both themes and short laptop/DPR sizes,
no page/API errors, one shared feed and actual owned-browser cleanup. Restricted
browser/preview preflight preparation failures remain recorded separately.
Only the same owned preview is refreshed; no new portable package or publication.
Hosted CI NOT RUN; historical8/8 and all physical/deferred gates retain their scope.
Evidence/rollback: build/p8-home-preview-20261215/wan-placement-dots-final-result.json,
wan-placement-dots-before.json, chat-presence-dot-before.json and
wan-placement-browser-before.json. Earlier sections describe prior source epochs.

## Current Chat/WAN/footer refinement

19 December 2026. Chat now shows actual pending list/thread loaders on entry,
re-entry and notification-target resolution; cached rows/drafts stay retained.
Conversation menus sit inside their cards. Online labels/checks are concise
reachability observations, not verified identity. Explicit saved raster-photo/
video clicks request Windows default-app Open through exact private message/path
fences; ordinary attachments retain review and no old UI or embedded fetch opens.

The shared WAN settings control sits left of search. Home shows On/Off plus
separate saved peers/Public Radar, reviewed requests and same-owner saved removal.
Configured first-use WAN defaults remain ON; existing saved OFF and unconfigured
service remain respected. Opening a page/settings dialog never enables or pairs.
Footer rates use actual LAN payload measurements/WAN byte-time deltas, with stable
laptop slots. Passive Windows default-route metadata provides standardized system
uplink type; it does not prove a selected peer's route. Protection is scoped:
LAN chat/files plain TCP, WAN DTLS and actual observed cipher when available;
separate media/IPC/TLS-adapter protection is never generalized into universal E2E.

Final2,385 web tests/150files PASS (4.888s,0fail/skip);13 isolated browser groups
PASS with317 frozen assets,10screenshots, both themes/two short laptop-DPR sizes,
prior-page header smoke, exact media/request/removal effects and one shared feed.
29 focused Home status checks plus four asset checks per approved exact1.26.12/
minimum1.25.0 PASS. Real header/footer clipping and green-tick cascade findings
were corrected and reverified. Earlier fixture/preparation failures are retained.
Same owned preview is running with all317 served source assets verified.

Core/default UI, production/test bundles, private settings/data, module/SDK/license
provenance and Git history are preserved. Hosted CI NOT RUN; historical8/8 and all
physical Android/two-laptop/WAN/deployed/external-client/screen-reader/deferred
integration requirements retain their actual scope. Forced-color text/labels and
focus were checked, not universal icon/assistive-technology certification. No IoT,
cleanup, portable package, dependency/permission, publication, release or P9.

Details, limits and rollback: [Chat/WAN refinement](P8_CHAT_WAN_POLISH.md).
Earlier entries below retain their historical source/checkpoint epochs.

## Current native Chat/WAN/files parity acceptance

19 December 2026. Notifications and the approved remaining native Chat/WAN/
received-file integrations are locally validated. Native Forward, saved attachment
review/Open/Show in Folder, global Received Files, reviewed Queued-text Outbox,
Share Link and exact P8 Camera/Call shortcuts run without old-UI navigation.
Internet controls provide existing enable/visibility, private code generate/cancel/
claim, exact pairing requests and explicit incoming data-channel acceptance.
One data-only WAN owner supports text/replies/reactions/typing, file/folder upload,
real progress and exact cancellation, using existing signaling/wire/history owners.

Final2,348 web tests/149files PASS (4.954s,0fail/skip);15 native Chat and10 native
WAN isolated real-browser groups PASS on the final316-asset source. Both themes,
three laptop/DPR sizes, deny-first reviews, ACK/save ordering, retained cleanup,
auth retirement and one shared state feed were exercised. Four affected secure-
asset tests per exact approved1.26.12/minimum1.25.0 PASS. Independent ZIP64/CRC
fixture PASS. Demonstrated shortcut/auth/cache-order failures and browser/approval
preparation failures remain recorded with their actual results.

The SAME owned interactive preview is running at http://127.0.0.1:43880/p8.html;
all316 served assets match current source. Launch again with launch-preview.bat.
Production and physical-test outputs, Core/default UI, SDK/licenses/module pins,
private data, HEAD/index and preserved Git history are unchanged. No new backend,
permission/dependency, hidden legacy document, cleanup or publication was added.

IoT remains excluded. Current hosted CI NOT RUN; historical8/8 retains its epoch.
Physical two-laptop/Android/WAN/provider/deployed/external-client/screen-reader and
all deferred identity/integration requirements remain NOT RUN/DEFERRED. WAN
receive buffering retains the existing RAM-backed transfer policy; no browser
memory cap, negotiated Pause or authenticated legacy peer identity is claimed.

Evidence, limits and rollback: [native integration review](P8_NATIVE_CHAT_WAN_INTEGRATION.md).
Earlier entries below are historical source/checkpoint snapshots.

## Current Notifications parity - Original20

19 December 2026. Original20 Notifications is implemented through five trusted
widgets, a closed customizable layout and eight source-aware category views.
The bell opens its full page. SAME notification/Settings/feed/media/consent owners
provide real call/request/message observations, exact existing Open/Review/Answer/
Decline, local read/dismiss/restore and the real desktop-notification preference.
Local read markers never mark chat read; dismissal never ends an operation. No
sample detections, workflow/AI/update events or durable inbox are invented.

Final2,159 web tests/142files PASS (3.825s,0fail/skip);101 affected controller/view/
layout checks PASS;16 isolated browser groups PASS, seven screenshots and both
themes/three laptop-DPR sizes. Call-view parking/restoration, native Chat opening,
local markers, exact Decline, shared Settings save/uncertainty, privacy/denial,
geometry and high contrast were exercised. Four secure-asset tests per approved
exact1.26.12/1.25.0 PASS. Same owned preview update follows accepted source gates;
307 runtime assets, no production/test package or private-data replacement.

Next authorized work is the remaining existing Chat, WAN, Chat Camera/Call shortcut
and received-file integration. IoT is explicitly excluded. Current hosted CI,
physical two-laptop/Android/provider/deployed/screen-reader and all deferred
requirements retain NOT RUN/DEFERRED status; historical8/8 retains its epoch.
Evidence and rollback: [Notifications review](P8_NOTIFICATIONS_ORIGINAL_REVIEW.md).

Earlier IN PROGRESS notes below are historical preparation snapshots.

## Current approved parity closure - IN PROGRESS

19 December 2026. Original20 Notifications is IN PROGRESS first. The maintainer
then explicitly authorizes remaining native Chat, WAN, Chat Camera/Call shortcut
and received-file integrations; IoT is excluded. Preserve the existing singular
notification/feed/Settings/media/consent owners, exact target and actual cleanup.
Current-window notification observations/read flags are not a durable complete
inbox or chat-read authority. Missing event/preference services remain planned.
No provider/capture/pair/send or permission mutation on mount, new dependency,
cleanup, portable package, publication, release or P9. Existing source acceptance
and deferred hosted/physical/integration requirements retain their original scope.
No completed validation is claimed for this newly started slice.


## Current Security and Trust parity - 19 December 2026

19 December 2026. Original17 now uses five trusted dynamic widgets, an independent
presentation schema and closed customizable layout. Four local views cover saved
media-device preferences, actual pending media observations, global incoming-request
preferences and bounded recent security activity. Names/avatars remain display
metadata; no sample fingerprint, universal trust score or secure verdict is invented.

Media save/add/remove delegates the SAME Settings owner, retaining private whole
records, current review/selection/preflight fences, fresh media consent and failed-
save uncertainty. A separate explicit WAN manager wraps existing cached list and
reviewed exact-target removal; headers/reimport/remote/key/restart limits remain
visible. AI access and pinned adapter grants open their existing P8 owners without
silently changing modes, targets or permission authorities. No capture/provider/
pair/mutation on mount. Settings/Logs/feed/consent owners remain singular.

A shared Settings auth-cleanup ordering defect was reproduced RED2 and corrected
GREEN2:401/403 now retires UI authority before slow/rejected body cleanup, while
pending cleanup stays owned. Final2,119 web tests/140files PASS (4.008s,0fail/skip),
17 isolated browser interaction groups PASS plus five final visual/dialog groups.
Both themes/three laptop-DPR sizes, actual reviews/Cancel, whole-record writes,
WAN uncertainty, shared owner/navigation, geometry, privacy/denial and high-contrast
text were checked. Four secure-asset tests per exact1.26.12/1.25.0 PASS. Same owned
preview updated with303 source assets; production/test packages/Core/default UI,
234 SDK files/licenses/private data and Git history preserved.

Hosted CI NOT RUN for this uncommitted P8 slice; historical8/8 retains its epoch.
Physical two-laptop/Android/provider/deployed/external-client/screen-reader and all
deferred identity/WAN/integration requirements keep their actual status. No new
backend/dependency/permission, cleanup/publication/release/P9 or following screen.

API scope, evidence, retained failures and rollback: [Security review](P8_SECURITY_TRUST_ORIGINAL_REVIEW.md). Owner visual/functional review is next; earlier entries are historical.

## Current System Health layout correction - 19 December 2026

19 December 2026. Removed the System Health Devices reported-view card only.
Resource Usage now spans its reclaimed lower-left region; the real history plot
fills the added height and its caption/collapsed metadata remain visible. Recent
System Logs stays below Service Observations. All five widget IDs, existing saved
geometry, resize/reorder/hide/show, backend/feed/permission owners and prior pages
are preserved. No controller/API/store change.

19 affected view tests PASS (0.185s), six focused real-browser groups PASS across
both themes/three laptop-DPR sizes, with actual internal-fit/caption/summary bounds,
optional geometry and metadata disclosure checks. No diagnostic/provider/control
request was introduced. Same owned preview updated; previous2,034 web tests/15
browser groups and exact-compiler asset checks retain their earlier scope and
were not repeated for this presentation correction. Hosted CI/physical/deferred
requirements, private data and Git history remain unchanged.

Evidence/rollback: existing build/p8-home-preview-20261215/health-height-before.json,
health-height-view-final.json, browser-health-height-2026-12-19T06-47-33-795Z/result.json,
health-height-final.json and health-height-owned.patch. No following screen or publication.

Earlier snapshots below retain their original executed scope.

## Current System Health parity - 19 December 2026

19 December 2026. Original16 now uses five trusted dynamic widgets, a separate
presentation schema and geometry-only customizable layout. Seven local views
show actual resource counters, reported owners, bounded log/alert summaries and
explicit diagnostic controls. CPU/RAM/application-volume data reuses the SAME
serial Home feed; a bounded60-sample plot contains only observations received in
this visit. No sample router speed/latency, GPU usage, uptime, agent/workflow count
or global healthy verdict is invented.

Explicit metadata refresh delegates the existing monitor owner. Explicit Windows
PnP scan uses the existing authenticated hardware-scan contract, bounded response,
source age, denial/abort/generation checks and retained body cleanup. Device/log/
resource/module controls remain directly reachable in P8. No scan, inference,
capture or physical control runs on page mount. Private PnP IDs/raw logs/targets
remain outside public models and layout persistence. Generic health suite,
connectivity benchmark and report export remain planned where backends are absent.

Final2,034 web tests/137files PASS (4.340s,0fail/skip),15 isolated Edge groups PASS,
nine screenshots/six type and geometry samples cover both themes/three laptop-DPR
sizes, actual navigation/customization/actions/access expiry, reduced motion and
forced-color icon foreground. Four secure asset tests per exact approved compiler
PASS. Same owned preview updated with298 source assets; production/test bundles,
Core/default UI,234 SDK files/licenses/private data and Git history preserved.
Current hosted CI/physical/provider/deployed/external client/screen-reader NOT RUN;
historical8/8 and deferred requirements retain their scope. No new backend,
dependency/permission, publication, release/P9 or following screen.

Scope, inherited limitations, retained preparation failures and scoped rollback: [System Health review](P8_SYSTEM_HEALTH_ORIGINAL_REVIEW.md). Owner visual review is next. Earlier entries are historical.

## Current Rules and Triggers parity - 19 December 2026

Original15 now uses five trusted customizable widgets over the SAME existing
Tasks/Audio/Replay/Camera owners. Reviewed Audio toggle/relay cancellation, same
P8 timer creation/Replay/pilot navigation and six truthful summary/tab views are
functional. No generic rule engine, sample alerts/counts, new polling/store or
backend/permission is invented. Captured reviews, no-CAS limits and uncertainty
remain.1,992 web tests and14 isolated browser groups PASS; same preview updated.
Hosted CI/physical/deployed retain prior qualifications. See [the Rules review](P8_RULES_TRIGGERS_ORIGINAL_REVIEW.md)
for API boundaries, source maps, failures and scoped rollback. No next screen.

## Current Tasks and Workflows parity - 19 December 2026

Original14 now uses five trusted customizable widgets, actual tab filters and
shared readable Windows themes. Existing relay schedule create/cancel, SAME Audio
activity workflow and declared Replay Lab import/run/export/A-B comparison and
compact publication are functional. Generic queue/graph/template/trigger execution
remains planned. Legacy relay preflight is not an atomic expected-record fence;
physical/save uncertainty stays explicit.1,945 web tests and15 isolated browser
groups PASS; same preview updated. Hosted CI/hardware/deployed retain prior scope.
See [the Tasks review](P8_TASKS_WORKFLOWS_ORIGINAL_REVIEW.md) for full coverage, limits and rollback. No following screen.

## Current Sessions parity - 18 December 2026

Original13 is implemented through five trusted customizable widgets over existing
call/camera/audio/transfer owners, exact Stop reviews, retained media bindings and
actual bounded completed records. Only the shared top Sessions heading remains.
No generic session engine, scheduler/templates/pause or per-session metrics was
invented.1,855 web tests and14 isolated browser groups PASS; same preview updated.
Hosted CI/physical/deployed gates retain their existing status. See [the Sessions review](P8_SESSIONS_ORIGINAL_REVIEW.md) for API coverage, limits, evidence and scoped rollback. No following screen.

18 December 2026 chat correction: ordinary AI Send/Enter is direct, with inline
remote saved-context consent and unchanged separately reviewed Job/access actions.
A shared bounded safe DOM Markdown renderer, clearer response typography and
compact composer replace raw formatting and repeated generic review dialogs.
Accepted drafts clear; failed/stopped drafts and private lifetimes remain owned.
Final1,793 web tests and18 real-browser groups PASS; same preview updated, owner
visual approval pending. No backend/dependency/new screen or publication.
See [the AI Agent review](P8_AI_AGENT_ORIGINAL_REVIEW.md); earlier per-message-modal wording is historical.


18 December 2026: AI Agent Original12 now uses five trusted dynamic widgets and
existing saved-context/My AI/Nearby AI APIs, reviewed local-AI device permissions
and separate approved Job Status reads. Scope, private drafts, consent/target/
profile/lifetime fences and existing P8 Settings ownership are retained. Generic
agent automation backends remain planned; no execution is inferred from model
text. Final1,769 web tests and17 isolated real-browser groups PASS; same owned
preview updated, owner visual approval pending. Shared types/themes, actual panel
customization and short-height controls verified. Hosted CI/physical NOT RUN;
historical8/8 and deferred integrations remain. No next screen or publication.
See [AI Agent Original/API review](P8_AI_AGENT_ORIGINAL_REVIEW.md) for exact evidence, limits and rollback.


18 December 2026 correction: the main-sidebar Workspace entry retained the
Home-only `onCustomize` special case. It now uses the shared page navigator like
other implemented screens. Home's footer Customize remains separate. No workspace
collection, layout, draft, runtime/resource owner, backend or permission changed.
The earlier18-group Workspace receipt started from a deep link and did not prove
sidebar entry; it retains that original scope, superseded here for navigation.

The actual reported sidebar failure was reproduced in the isolated real browser
before the fix. Final1,671 web tests/123 files and19 Edge groups PASS, including
Home/Settings entry, pointer/keyboard activation, collapsed rail, active-page
reclick, correct selected navigation and no customization dialog. Home Customize
still opens/closes normally. A preparation failure with incomplete native Enter
simulation is retained; the corrected fixture supplies the actual Enter character
without changing product keyboard behavior. All previous Workspace interactions,
privacy/revision/geometry/two-context and zero-resource-action guards remain.

Verified-idle owned preview20780 retired through authenticated graceful shutdown;
current runtime18660/visible Edge21900 serves all272 source assets byte-for-byte.
Same launcher/output/cache; no forced/installed stop, portable package or production
overwrite. No user setting, workspace layout or physical action was mutated by
live verification. Configured normal startup retains its earlier explicit approval.

Evidence: existing build/p8-home-preview-20261215/workspace-navigation-before.json
(1,495 known public inputs/10 beforetexts), workspace-navigation-node-final.json,
browser-workspace-2026-12-18T06-22-57-776Z/result.json, retained RED
browser-workspace-2026-12-18T06-21-06-594Z/result.json, workspace-navigation-preview-assets.json,
workspace-navigation-final-result.json and workspace-navigation-owned.patch.
Manifest/embed/MIME/order are unchanged, so prior exact-compiler asset checks are
retained, not rerun. Current hosted CI/physical NOT RUN; historical8/8, all deferred
integrations, private data, production/test bundles and Git history remain intact.
Owner visual review next; no following screen, cleanup, publication, release or P9.


18 December 2026. ORCHESTRATE Original11, Workspace, is implemented through
five trusted widgets, the existing schema/registry and a separate page layout.
The named presentation collection supports16 layouts, eight trusted templates,
create/rename/duplicate/remove/pin/lock, manual pointer/keyboard move and resize,
hide/show,50-entry draft undo/redo, Save/Discard, validated import/export and
reviewed Apply to Home. The canvas reuses actual HomeLayout geometry, including
all imported weights and the secondary split. No second Home/resource authority.

Only UI layout metadata is persisted, under a1MiB versioned record with actual
Web Locks revision/baseline checks, conflict/quota/corrupt recovery and explicit
session-only fallback. Built-in defaults do not claim a disk save. Apply captures
the collection, draft/selection and Home revision, then calls the existing Home
owner; stale reviews fail. Runtime device/resource facts are bounded read-only
projections of the existing shared feed and are never exported into layouts.
Denied runtime access wipes those facts while local layout editing remains usable.
No provider/picker/capture/inference/control runs on mount, template or import.
Generic executable projects/workflows/agents/datasets/model CRUD and deployment
backends remain planned; actual existing P8 resource/media/extension/settings
controls remain reachable. This is not full P8/docking/native-window acceptance.

Final1,671 web tests/123 files and18 isolated Edge groups PASS. Four secure
asset/embed/MIME/alias/load-order checks per exact Go1.26.12 (4.065s) and minimum
1.25.0 (3.348s) PASS; final manifest/order unchanged through JS/CSS corrections.
Six typography/12 geometry samples and14 screenshots cover both themes, three
laptop viewport/DPR combinations, actual pointer/keyboard geometry, dialogs,
collection persistence/16-limit, two real browser-context Web Locks conflicts,
quota/corrupt/session recovery, safe import/export and Home revision fencing.
Runtime mutation count0/max shared-state requests1 per document. API/native data
is synthetic; physical/deployed/screen-reader proof and current hosted CI NOT RUN.
Historical accepted8/8 and deferred integration scopes remain unchanged.

The denial-label regression was reproduced RED, then fixed/GREEN and covered by
the final browser. Initial native-summary/cross-realm fixture errors, undersized
canvas text and intermediate visual findings remain recorded with their actual
results. No schema/prototype guard was weakened. Header/search non-overlap and
actual primary SVG path foreground are now asserted in each theme/viewport.

Owned preview14652 was idle/path/hash verified and gracefully retired. An owned
intermediate preview4504 was refreshed for final SVG styling, after verifying its
recorded launcher parent/path/hash and idle state. Current runtime20780/visible
Edge17768 serves all272 public assets byte-for-byte from source, at the same
launcher/output/cache. No forced or installed-app stop, new portable package or
production overwrite. Verification issued no physical, settings or resource
mutation; normal configured desktop startup remains explicitly approved.

Evidence in existing build/p8-home-preview-20261215: workspace-before.json
(1,485 known public inputs/16 beforetexts), workspace-node-verified.json,
workspace-assets-initial.json, browser-workspace-2026-12-18T06-13-48-790Z/result.json,
workspace-denial-red.tap/green.tap, workspace-source-review.json,
workspace-preview-assets.json, workspace-original-comparison.html,
workspace-final-result.json and workspace-owned.patch. Core/SDK/licenses/designs,
production/three test bundles, private data, earlier work and Git HEAD/index/history
are preserved. Android/identity/WAN/ZIP/H:folder/hardware/deployed requirements
retain their deferred/unresolved scopes. No P7/migration suite was repeated.

See [Workspace Original/API review](P8_WORKSPACE_ORIGINAL_REVIEW.md). Owner visual review is next; no following screen, backend/dependency,
permission, cleanup, portable package, Git publication, release or P9. Earlier
entries below retain their source epochs.


18 December 2026. SYSTEM Original18, Logs and Diagnostics, is implemented through
five trusted widgets, presentation schemas and a separate customizable layout.
Nine reference tabs, bounded safe activity summaries, source/level/search filters,
pause/follow, scoped real CPU/RAM/application-volume observations and confirmed
clear reuse the single authenticated desktop feed. Existing diagnostic tests are
reachable through their functional P8 owners, with no duplicate provider or
permission logic. Full diagnostics/traces/crash/report/export/automatic fixes
remain planned; no sample Healthy/Resolved/results or 24-hour totals are invented.

Clear explicitly names BOTH recent logs and displayed transfer progress. Files,
chat and actual transfer owners are preserved. Lost/failed responses remain
uncertain; no automatic retry or optimistic success. A request-start fence keeps
older snapshots from resurrecting either cleared display. Raw private logs/state
and structured payloads are projected into fixed source-backed summaries, never
stored in layouts or exported. Unknown events remain generic counted rows.

Final1,588 web tests/120 files and15 isolated Edge groups PASS. Four secure
embed/MIME/alias/load-order tests per exact Go1.26.12 (33.921s) and minimum1.25.0
(26.415s) PASS on the unchanged final manifest/order. Final JS/CSS source bytes
are covered by Node/browser/live-asset checks. Six typography/12 geometry samples
and14 screenshots cover dark/light, three laptop viewport/DPR combinations,
keyboard/dialogs, filters/pause/follow, private data, clear failure/stale reads,
existing-owner navigation and401 retirement. The initial font/canvas issue,
manual-review follow positioning and401 body-cleanup ordering defect were fixed;
failed/preparation and intermediate receipts remain preserved. Metrics may start
unknown until the next existing parent-feed publication; that bounded phase adds
no telemetry request. Synthetic API/native fixtures are not physical/deployed or
screen-reader validation. Current hosted CI NOT RUN; historical8/8 unchanged.

After the owner exited installed NearMitra, port43880 was verified free. The old
recorded preview had already exited; no process was stopped by the assistant.
The same launcher/output/cache now runs runtime14652/visible Edge17768 and serves
all267 public assets byte-for-byte from source. No new portable package or
production overwrite. Normal configured startup remains explicitly approved;
verification sent no physical action or settings/log-clear mutation.

Evidence in existing build/p8-home-preview-20261215: logs-before.json (1,477 known
public inputs/16 beforetexts), logs-node-accepted.json, logs-assets-initial.json,
browser-logs-2026-12-18T05-47-37-333Z/result.json, logs-controller-independent-review.json,
logs-preview-assets.json, logs-original-comparison.html, logs-final-result.json
and logs-owned.patch. Production/three test bundles, Core/SDK/licenses/designs,
private data and Git HEAD/index/history remain preserved. Deferred Android,
identity/WAN/ZIP/H:folder/hardware/deployed requirements keep their actual status.

See [Logs Original/API review](P8_LOGS_ORIGINAL_REVIEW.md). Owner visual review is next; no following screen, backend/dependency,
cleanup, portable package, Git publication, release or P9. Earlier entries retain
their source epochs.


17 December 2026. The maintainer removes the duplicate internal Settings sidebar.
Only the eight existing top tabs now select categories. The form fills the entire
available workbench width, including short/scaled laptop viewports; the main app
sidebar and its19 entries/collapse behavior remain intact. Dynamic widgets/layout,
all settings actions, accent persistence,64-avatar picker, saved-device metadata,
private drafts and consent/Core/default UI retain their existing owners.

1,531 web tests/118 files and26 isolated Edge groups PASS. Both themes and three
viewport/DPR combinations assert no inner sidebar, exact form/workbench width,
top-tab keyboard/category access and unchanged global navigation. Six typography/
12 geometry samples and14 screenshots are synthetic API/native fixtures. Secure
asset/module/order inputs are unchanged; earlier exact Go asset PASS is retained,
not rerun. No P7/migration/hosted-CI or physical validation was repeated.

Idle path/hash/port-verified owned preview34312 gracefully retired through the
existing authenticated command. Runtime26776/visible Edge4520 now serves263
public assets byte-for-byte from source at the same output/cache/launcher. No
forced/installed stop, portable package or user-setting mutation was performed by
verification. Normal configured startup remains explicitly approved. Production
and three test packages, all prior work/private data/history/licenses are preserved.

Evidence: existing build/p8-home-preview-20261215, settings-tabs-before.json
(1,838 known public inputs/12 beforetexts), settings-tabs-node-final.json,
browser-settings-tabs-2026-12-17T13-55-38-892Z/result.json, settings-tabs-preview-assets.json,
settings-tabs-final-result.json and settings-tabs-owned.patch. The first browser
preparation incorrectly expected20 main-navigation entries; actual source has19,
with Notifications as a separate global screen. That failed receipt is retained;
corrected execution keeps all functional/layout assertions. Hosted CI NOT RUN;
historical8/8 and all deferred integration gates retain their accepted scope.

This explicit correction supersedes Original19 inner-sidebar fidelity only.
See [Settings review](P8_SETTINGS_ORIGINAL_REVIEW.md). No new screen or authority is introduced.

17 December 2026 maintainer correction: the large Settings banner is removed.
The reclaimed area now belongs to the category editor. A shared presentation-only
accent owner applies eight source-controlled accessible presets immediately across
all eleven implemented P8 pages, dialogs and shared controls in dark/light themes.
The bounded local preference is separate from runtime configuration, permissions
and layout records; invalid storage is preserved, and save failure reports session
mode. Cross-window updates and focus remain stable. Status danger/warning/success
and brand RGB retain their separate meanings. No OS-wide accent is changed.

Saved media preferences now show real names and validated avatars/device icons
from existing reported/WAN/LAN metadata. Exact IDs/known aliases take priority;
legacy IP/name matching requires an unambiguous existing observation and stays
qualified as unverified. Display matching never changes the original saved action
target or authenticates a peer. Metadata remembered only in the current Settings
lifetime helps known offline rows; unresolved identifiers remain Unknown saved
device. No second identity registry or persistent metadata store was introduced.

The reusable profile editor offers64 named Unicode avatar choices, custom emoji,
live name/icon preview, roving keyboard/scrolling and the existing explicit Save.
Changing a preview or cancelling sends no profile request. Captured drafts, secret
clearing, consent, pending cleanup and failed persistence behavior are preserved.

Final1,531 web tests/118 files and26 isolated Edge groups PASS. Four secure
embed/MIME/alias/load-order tests per exact Go1.26.12 (3.403s) and minimum1.25.0
(3.156s) PASS. Accent12, Settings controller44 and view/component41 focused tests
are included in the full suite. Real-browser checks cover global persisted color
across all eleven pages/reloads, avatar choice/preview/keyboard/cancel, actual saved
fixture names, both themes and three effective laptop viewports. Six typography/
12 geometry samples and14 screenshots are synthetic API/configuration evidence;
no real registry/Explorer/provider/device, deployed or screen-reader claim.

Verified-idle owned preview9856 retired through authenticated graceful shutdown.
Current runtime34312/visible Edge4520 serves all263 source assets byte-for-byte.
Same launcher/output/cache only; no forced/installed stop or new portable package.
Configured normal startup remains explicitly approved. Verification issued no
physical command. Production and three physical-test bundles remain preserved.

Evidence in existing build/p8-home-preview-20261215: settings-polish-before.json
(1,833 known public inputs/18 owned beforetexts), settings-polish-node-final.json,
settings-polish-assets-final.json, browser-settings-polish-2026-12-17T13-37-17-600Z/result.json,
settings-polish-preview-assets.json, settings-polish-final-result.json and
settings-polish-owned.patch. Preserve initial requirement-change/test-double and
browser fake-peer allowlist preparation failures. No successful P7/migration test
was repeated. Current hosted CI/physical NOT RUN; historical8/8 and all deferred
Android/trust/WAN/ZIP/H:folder/hardware/deployed requirements keep their scope.

The explicit banner removal supersedes Original19 hero fidelity; its remaining
category/editor/About/preferences structure is retained. Accent is implemented
for P8 presentation; system-theme following and OS-wide accent remain unavailable.
See [Settings refinement review](P8_SETTINGS_ORIGINAL_REVIEW.md). Owner visual approval next; no
following screen, cleanup, publication, release or P9.

17 December 2026. SYSTEM Original19, Settings, is implemented through five trusted
widgets, eight synchronized categories, presentation schemas and the existing
customizable layout. Existing authenticated controls now cover profile/avatar and
confirmed hardware-profile reset, dark/light theme, startup, notifications, complete
incoming-media preferences and legacy saved devices, received-folder Open and AI
provider/model/protected-key configuration, sharing and explicit local metadata.
Network and integrations open the existing functional P8 controllers. No new
backend, resource/permission owner, dependency or cloud/capture action on mount.

Final 1,496 web tests / 116 files and 23 isolated Edge groups PASS. Four secure
embed/MIME/alias/load-order checks per exact Go1.26.12 and minimum1.25.0 PASS.
Both themes, three effective laptop viewports at simulated DPR1/1.25/1.5, readable
shared typography, scrolling, private dialogs and keyboard/pointer access were
tested. Browser APIs/native/configuration effects are synthetic fixtures, not
actual Windows registry, Explorer, model, physical/deployed or screen-reader proof.
Hosted CI NOT RUN; accepted historical8/8 and deferred integration gates unchanged.

The Original hero/category/editor/About/preferences/maintenance hierarchy is the
customizable default; visual layout never stores settings or secrets. Missing
Original proposal controls remain planned. The existing Settings flows run directly
in P8; gateway/media/integration links reuse their existing P8 owners. See the
[Settings Original/API review](P8_SETTINGS_ORIGINAL_REVIEW.md). Same local preview updated; visual review
is next. No following screen, public SDK, cleanup or Git publication.

17 December 2026. BUILD Original10, MCP and SDK, is implemented through five
trusted widgets, presentation schemas and the existing customizable layout.
The existing authenticated Agent Connections APIs supply saved setup metadata,
explicit native executable selection and the reviewed finite local MCP diagnostic.
Manual Codex/Gemini/JSON setup is copyable text only; no client command or external
configuration write runs. Four source tools retain their exact contracts, including
the capability tool's explicit local metadata exception. Public Go/Python/Android
SDKs remain README-only P9 reservations, with no invented packages or downloads.

Final 1,432 web tests across 114 files and 20 isolated Edge groups PASS. Four secure
asset/MIME/alias/load-order tests per exact Go 1.26.12/minimum 1.25.0 also PASS;
their manifest/order is unchanged by the final JS privacy repair. Six typography
and 12 geometry samples/14 screenshots cover both themes, three laptop viewports,
keyboard/focus, scrollable review controls and assistant clearance. Browser APIs
are isolated fixtures: no real selected MCP process, native picker, external client,
hardware or screen-reader certification is claimed. Current hosted CI NOT RUN;
accepted historical 8/8 and all deferred integration requirements retain their epoch.

Browse/select, client setup Copy, reviewed local Test, stage status, fixed tool documentation and existing P8 Resource/Extension/Adapter navigation are connected. No server CRUD/log service or public SDK backend exists to expose.
See the [Original10 functional and visual review](P8_MCP_ORIGINAL_REVIEW.md). The same local preview
is updated; owner visual approval is next. No following screen or P9 implementation.

17 December 2026. BUILD Original09, Protocols and Adapters, is implemented through
five trusted widgets, presentation schemas and the existing customizable layout.
Source-backed protocol cards, searchable adapter table/grid, inspector tabs,
gateway configuration and explicit tests reuse the existing authenticated owners.
The page adds no protocol driver, backend, dependency, permission or resource/feed
owner. HTTP availability, configured endpoints, source support and physical
readiness remain distinct. MQTT/gRPC/general WebSocket, generic mapping/custom
protocol CRUD and dedicated Wi-Fi Direct/BLE control remain genuinely planned.

1,379 Node tests across112 web files,19 isolated Edge groups and four secure asset
checks per exact Go1.26.12/minimum1.25.0 PASS. Both themes and three effective
laptop viewports preserve14px tabs/13px body/12px secondary, useful scrolling lists,
keyboard/focus, bounded dialogs, pointer access and assistant clearance. Six type
and12 geometry samples/14 screenshots are synthetic browser evidence, not physical
or screen-reader certification. Current hostedCI/physical NOTRUN; historical8/8
and all deferred integration requirements keep their accepted source epoch.

See [Protocol/API feature review](P8_PROTOCOLS_ORIGINAL_REVIEW.md). Existing
functions stay with their current runtime owners; media/extension/resource
navigation enters the new P8 controllers. Local preview updated; earlier screen
inventories below retain their dates. Visual review precedes the next screen.

17 December 2026 current BUILD original08, Extension Center, is implemented through
five trusted widgets, presentation schemas and the existing customizable layout.
Browse/Installed/categories/search/grid/list/inspector show the actual local
catalog; bundled enable/mode/Test, reviewed pinned Pair, explicit interface Find,
identity Test, exact numeric Read/Remove and reviewed one-shot Job reads use their
existing authenticated owners. No marketplace/install/update/rating/download
facts, arbitrary code, new backend, permission or dependency were invented.

1,324 web Node tests/109files and18 isolated Edge groups PASS, with shared14/13/12px
typography, both themes, three effective laptop viewports, keyboard/dialog/focus,
real pointer, expiry, credential/failure and assistant-clearance checks. Four
secure asset tests PASS per exact1.26.12/minimum1.25.0 compiler. Initial parent-feed
composition/load race, failed-removal reconciliation and compact visual findings
remain recorded with corrected runs. Physical/current hostedCI NOTRUN; accepted
historical8/8 and all deferred integrations retain their actual scope.

See [Extension Center functional review](P8_EXTENSIONS_ORIGINAL_REVIEW.md).
The running local preview is updated; earlier screen inventories below retain
their historical epochs. No following screen or Git publication in this slice.

17 December 2026 current Resource Registry uses five trusted dynamic widgets and
the existing layout/schema/registry. Saved Workspace/extension projections,
selected-peer checks, scale, simulator, explicit local-model metadata, exact
numeric adapter read/revoke and reviewed one-shot Job reads are connected. No
resource/capture action runs on mount; current grants/owners stay authoritative.
Generic catalog/CRUD/sharing backends remain planned. Existing source settings
stay reachable through their owners. Current screens also receive short-height
list/action/dialog corrections without shrinking the accepted navigation scale.
1,275 web Node/20 Edge groups/4 asset checks per compiler PASS; physical/deployed/
current hostedCI NOTRUN, historical8/8 and deferred requirements unchanged. See
[Resource original/function review](P8_RESOURCES_ORIGINAL_REVIEW.md). The old
historical inventory below does not mean the new Resource presentation is absent.
No following screen/P9, new backend/dependency or Git publication.

17 December 2026 Camera correction: existing supported camera/stream/snapshot/
recording/filter/pilot and call/screen operations now run directly in Camera and
Screen, with no legacy navigation port. Six trusted widgets/schema/layout and
single state/signal/consent/call owners remain. Exact-target/late-work fences,
actual Stop/save retirement and permission-aware typed controls are preserved.
Other Device cannot open this PC's display picker. No new backend/dependency or
permission, sample live metrics, semantic classifier or generic multi-camera
service.737Node/64files,21Camera Edge+6capture and scoped asset gates PASS;
physical/deployed/current hostedCI NOTRUN, historical8/8/deferred gates unchanged.
Preview35404 is running. See [direct Camera review](P8_CAMERA_ORIGINAL_REVIEW.md). Older checkpoints retain
their dated epochs. No next screen, cleanup, commit/push/merge/release/P9.

17 December 2026 current Audio refinement: selected-device calls start directly;
a missing/local target retains the chooser. Shared activity visuals follow real
call/sharing phases and explicit pending refresh. One global bottom-right notice
surface reuses the existing state/signal/consent/media owners across P8 screens.
Captured Answer/Decline and exact Chat Open preserve permission/identity/lifecycle
fences; no mount capture, OS notification permission or new control authority.
Opt-in newest64 incoming body-free metadata on the existing state route resolves
the oldest-first history-page limitation; it is a bounded observation window,
not a durable inbox or complete unread count.645Node/60files,21Edge+3capture,
scoped Go normal/race/minimum and embed gates PASS. Owned preview31332 is running;
Core/default UI/production/private data/history remain preserved. Current hostedCI
NOTRUN; historical8/8 and all deferred integrations unchanged. See [current Audio review](P8_AUDIO_ORIGINAL_REVIEW.md).
No following screen, cleanup, commit/push/merge/release/P9. Earlier snapshots retain
their dated source epochs.

17 December 2026 current Audio and Calls supersedes its earlier handoff-only
checkpoint: all existing supported controls now execute directly inside P8 through
the reused call/native/wireless/capture/signaling owners and authenticated APIs.
New Call/Settings/incoming permission dialogs, actual media slots, PTT, mic test,
workflow and observed history/metrics stay reusable and schema-bound. No legacy
Audio UI opens.564Node,26direct Edge+6dialog checks and scoped asset gates PASS;
physical/phone interoperability is not newly certified. HostedCI current epoch
NOTRUN, historical8/8 and deferred requirements remain. See [direct Audio review](P8_AUDIO_ORIGINAL_REVIEW.md).
Other screens/default UI/Core are preserved. Earlier checkpoints below are historical.

17 December 2026 current Audio and Calls original is implemented as seven trusted
widgets over the existing schema/registry/layout and single authenticated runtime
feed. Explicit existing call/native/wireless/mic/output/workflow/history controls
remain reachable; passive WASAPI facts never imply capture or sound readiness.
Windows output refresh is explicit. No fabricated media, history, levels, group
rooms or recording library.497Node,20Audio+7visual,28Home/21Camera/32Chat Edge
and4asset checks per exact compiler PASS in their scoped layers. Current hostedCI
NOT RUN; historical8/8 and deferred integrations remain. Visual approval is pending;
no following screen. See [Audio review](P8_AUDIO_ORIGINAL_REVIEW.md). Earlier dated checkpoints
below are historical; previous screens/default UI/Core remain preserved.

16 December 2026 current original Camera and Screen uses six registered dynamic
widgets, the shared runtime/consent owner and closed customizable layout. Existing
camera/recording/snapshot controls use exact-target visible handoffs; screen share
uses existing connected calls and OS picking. No fabricated media/counts/storage,
automatic capture, new backend/dependency or duplicate owner.443Node,21Camera,
28Home/32Chat Edge and scoped asset gates PASS; current hostedCI NOTRUN, historical
8/8 and deferred requirements remain. See [Camera review](P8_CAMERA_ORIGINAL_REVIEW.md).
Camera visual approval precedes the next redesigned screen. Earlier checkpoints
below remain historical; previous Chat source/functionality are preserved.

16 December 2026 current selected-peer Chat refinement is implemented and under
running visual review. Right-panel tabs/collapse preserve the main composer; Home
avatars, pin/remove/confirmed revision-bound clear, one attachment menu,1-3line
input, multi-file/folder drop, external delivery ticks and latest scrolling use
trusted reusable modules. Real exact-owner cancellation and byte/speed/ETA progress
are supported; safe Pause needs separate peer-protocol compatibility approval.
410Node/32Chat/28Home/2capture checks and final affected504normal/504race/33minimum
checks PASS. Original UI/Core, history/private data and historical8/8 hosted status
remain; current hostedCI NOT RUN. See [current Chat review](P8_CHAT_ORIGINAL_REVIEW.md).
Earlier checkpoints below retain their original source epochs.

16 December 2026 current Chat refinement keeps the same trusted six-widget
composition and changes new-layout defaults to22% list width with a wider thread.
Stable canonical row order, safe existing avatars/bare pins, contextual hover/
focus/right-click/touch tools, explicit full-text Copy, actual unread/typing and
an audio-file chooser reuse existing contracts. New voice recording, per-message
delete and transfer pause remain unimplemented; advanced original controllers
stay reachable. Shared passive sidebar wave/smaller colorful assistant honor
themes/reduced motion.281 affected Node,24 Chat/28 Home Edge and2 clean captures
PASS; scoped asset/icon gates and failures are recorded in
[Chat review](P8_CHAT_ORIGINAL_REVIEW.md). Current hosted CI NOT RUN; historical8/8 and deferred gates
remain unchanged. Running visual approval precedes the next screen.

16 December 2026 current Chat and Files: six trusted widgets share the existing
shell/registry/layout and one private serial state/history subscriber. Native
Nearby text/reply/reaction/file/folder/upload controls use existing exact-target
contracts; coherent paging, storage failures and uncertain delivery remain.
Cached conversation/message/filename search and RAM drafts are separate from
Home projections/layout persistence. WAN WebRTC/outbox, advanced forwarding/
attachment review and full original controls remain reachable through visible
existing handoffs. Group/shared catalogs stay planned. This is a reviewed screen
slice, not complete native advanced parity or P8 exit. See [Chat review](P8_CHAT_ORIGINAL_REVIEW.md)
for current tests, source epochs, transport limitations and visual comparison.
Next screen awaits visual review; older screen-only notes retain their epochs.

16 December 2026 current Device Groups screen: eight trusted schema-bound widgets
and a separate closed layout profile implement the original arrangement. Tabs,
searchable planned descriptions and customization work; observed-device counts
come from existing saved state, never inferred group membership. Audited group
CRUD/sharing/join/run/automation backend is absent, so those operations/facts stay
planned/unavailable. Browse Devices preserves existing selected-target controls.
Shared root feed/consent remains; a cross-consumer401 timer-retirement regression
was fixed through typed local failure, without new authority.137 focused Node,
19 Groups/28 Home/29 Devices actual Edge and4 Go asset tests per compiler PASS.
See [Groups review](P8_GROUPS_ORIGINAL_REVIEW.md). Later screens await review;
the historical planning table below describes its original source epoch.

16 December 2026 current CONNECT Devices slice: seven trusted reusable widgets
and a bounded presentation layout now implement the original Devices composition.
Home/Devices reuse one desktop shell, authenticated controller/feed and retained
consent owner. Actual source observations drive search/filter/list/cards/pins/
selection; explicit Add Device/Rescan and existing visible Chat/File/Screen/Camera/
Mic/Call/PC Audio handoffs remain functional with exact-target fences. Missing
backend facts stay unknown/planned. No automatic capture or fabricated live data.
Customize supports order/visibility/width, undo/redo/cancel/save and storage
conflicts; pointer drag/resize is not claimed.91 focused Node,29 actual Devices
Edge,28 Home Edge and4 Go asset checks on each compiler PASS. See
[Devices review and comparison](P8_DEVICES_ORIGINAL_REVIEW.md). Other redesigned
screens await Devices visual review; earlier Home-only/planning notes retain their
epochs. No new backend/dependency or hosted-CI acceptance is implied.

16 December 2026 latest visual slice adds shared theme-aware hover/pressed and
soft container/selected-border tokens, preserving keyboard focus, passive static/
disabled views and all current dimensions/actions. The compact assistant uses
named resize/close icons, concise copy and the existing AI Agent navigation;
both themes are readable. No new inline chat/backend/provider operation.
12 affected Node/28 isolated Edge checks PASS. See [Home review](P8_HOME_ORIGINAL_REVIEW.md)
for current dark/light/assistant evidence. Other screens await Home approval.

16 December 2026 latest correction restores original menu text/icons/top brand
sizes. Only excess width/gap are reduced (260px expanded,20px icon/text gap);
the78px rail automatically collapses on shrink even after manual toggles. The
logo background is removed; small bright RGB LEDs/cores remain exactly centered
in the hollow original nodes. Existing light search, theme/notification controls,
stable telemetry and dynamic registry/layout remain.7 affected Node/25 isolated
Edge checks PASS; earlier counts retain their source epochs. See current
[Home review](P8_HOME_ORIGINAL_REVIEW.md). The smaller typography/boxed logo below
are historical rejected review versions. Other screens await Home approval.

16 December 2026 current Home refinement: compact224/208/196px expanded sidebar,
78px icon rail, tighter brand/menu spacing and readable light search/key hint.
Connecting things, reusable6s RGB LED brand, compact Home heading, short unboxed
actual version and clear collapse/expand chevron are implemented. Theme uses the
existing protected save controller; notification count covers only observed chat,
pending calls and the existing media-consent owner, with partial history unknown.
Fixed footer nodes/slots preserve0-to100 metric geometry; Connected · Local means
the actual loopback desktop attachment, independently of device transport views.
Standalone app windows receive900x640 minimum-content resize correction; ordinary
tabs retain the fallback canvas. No native-hook/multi-monitor claim.171 focused
Node/24 isolated Edge checks pass, including existing widget move/undo/redo/cancel
after compact styling. Earlier incomplete fixture and actual Escape failure remain
recorded; final scoped repair preserves consent precedence. Current evidence and
running preview are in [Home review](P8_HOME_ORIGINAL_REVIEW.md). Other screens
still await Home approval; the historical planning inventory below is not a
claim that the implemented Home layout is absent.

16 December 2026 Home polish: concise device status rows retain detailed trust
context in tooltips; trusted platform icons/validated text avatars and explicit
presentation-only pins are wired. Device/Capabilities regions consume spare
viewport height while retaining saved layout sizes as minima. Scrollbars are
thin; footer items align, navigation has theme-aware category accents, Add Device
uses one foreground ink, and WAN is labeled Internet. The content minimum is
900x640 with resize guidance/scrolling; the existing browser app window remains
resizable by Windows. Opt-in Home opens initially1440x900. CPU/RAM/application-
volume disk usage and actual build metadata use a narrow authenticated desktop
status projection; native failures/first CPU sample are unknown and old values
become stale. No model/device provider is queried for those metrics. Network
throughput remains unmeasured. See current status/evidence; other screens held.

15 December 2026 latest functional correction: Home now attaches to the existing
normal desktop runtime at43880 through the same bootstrap/session authority.
The maintainer explicitly approved configured startup services/schedules. Its
registry widgets expose actual devices and saved reports, scan/pair, six modes
with NFC after USB, explicit NFC read and real monitoring refresh. Smaller menu,
Home title, search and tabs are applied. Failed source refreshes mark old values
stale; expired authority stops the feed without replay. No reference fixture data
is embedded into the production entry.

Existing chat/files/media/audio/resource/AI/settings/log flows are reachable
through trusted actions and a visible original-controller handoff. Exact targets
are revalidated; navigation alone sends/captures/reads nothing. Incoming media on
Home reuses the existing owner and Deny-first consent UI with explicit Allow/Stop
and lifecycle cleanup. This is functional access through existing controllers,
not twenty completed P8-native replacements or physical/deployed certification.
143 focused Node and13 isolated Edge checks pass; affected Go entry/assets pass
on both exact compilers. Actual running Home shows Desktop API Connected.
See [functional audit](P8_HOME_FUNCTIONAL_PARITY_AUDIT.md),
[current report](P8_HOME_ORIGINAL_REVIEW.md) and [build audit](BUILD_DIRECTORY_AUDIT.md).
Other redesigned screens await Home approval. Earlier slice notes are historical.

15 December 2026 latest Home slice: ten registry widgets now render the original
Home template through presentation schemas and a customizable layout engine.
The sidebar version is bottom-fixed; an accessible icon-only rail and responsive
Windows reflow are implemented. Samples are isolated visual-test data only.
Production uses explicit saved-data Refresh or unavailable states; its operation
controllers remain unadapted/disabled. This is Home presentation acceptance for
visual review, not full operational feature parity. The existing functional UI
remains default. See [the current comparison and evidence](P8_HOME_ORIGINAL_REVIEW.md).
Only the necessary Home framework subset is active; other screens remain held.

15 December 2026 ? current scope is ONLY the original CONNECT Home, one screen
at a time. The [Home reference preview](P8_HOME_ORIGINAL_REVIEW.md) now has local
visual/asset checks; its sample values are visibly REFERENCE fixtures. This does
not establish real-data or operation feature parity. Existing functional UI stays
the default, and other screens/P8-B remain held. Earlier planning/foundation
statements below describe their recorded epochs.

15 December 2026 update: cleanup passed affected gates and P8-A through H are
approved incrementally. Original design references moved byte-for-byte to
docs/design/windows/NearMitra_AI_Desktop_UI. Earlier read-only statements below
describe the planning epoch; the existing functional UI remains active pending
replacement parity/browser gates. See DEVELOPMENT_STATUS.md for current work.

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
