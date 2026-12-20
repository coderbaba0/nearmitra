# P8 Chat loading, WAN presentation and runtime footer

## Current WAN pairing and compact alignment correction

19 December 2026. Direct pairing/PIN claim now wait up to 90 seconds through the
existing owner instead of aborting after 15 seconds during the backend's existing
45-second approval window. Other actions retain 15 seconds. There is no shorter
Go handler/write deadline. Actual pending cleanup and unconfirmed outcomes remain
visible, with no automatic retry or success claim.

The same global notification/feed owner now presents incoming WAN pairing across
pages. A visible, unobstructed application opens the exact Accept/Decline review,
initially focused on Cancel; neither mount nor Cancel grants trust. Current private
request references fence the actions and retire on replacement/removal/auth loss.
Stable first-observed backend timestamps prevent unchanged polls from invalidating
the review. Successful empty snapshots retire removed requests; failed reads retain
the last observation. No new route, wire, permission or identity guarantee exists.

Compact footer strip/logo/Customize share 60px and align with the sidebar bottom;
only outer bottom padding is removed. Narrow WAN controls wrap without shrinking
accepted typography. Same trusted widgets/layout and Chat/RTC/media owners remain.

PASS: 2,433 web/150 files; affected WAN normal/minimum/race each 35 tests with zero
fail/skip/race warnings; 12 WAN plus 18 Chat browser groups, both themes and laptop
scaling, on 317 exact assets. Four expected UI RED failures, Go timestamp RED and
corrected visible-label/footer/fixture failures remain recorded. Only the same
owned idle preview was refreshed and its actual title/assets verified. Production,
private data and four prior packages are preserved; no new package or physical
WAN acceptance is claimed. Hosted CI/deferred integrations retain their epoch;
offline attachments remain deferred. No IoT, cleanup, dependency/permission or
Git publication/release/P9.

Evidence in build/p8-home-preview-20261215: wan-pairing-alignment-final-result.json,
wan-pairing-alignment-before.json and matching wan-pairing-alignment-owned.patch;
wan-pairing-web-final.json and wan-pairing-go-{normal,minimum,race}-final.json;
browser-native-wan-2026-12-19T13-06-48-648Z and
browser-chat-polish-2026-12-19T13-08-12-886Z. Roll back only owned matching hunks.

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
See [performance evidence and rollback](P8_UI_FEATURE_PARITY.md).

Current proof is in the SAME build/p8-home-preview-20261215 root:
chat-performance-controller-result.json (2,048-row work-budget RED/GREEN),
chat-performance-view-result.json and benchmark (safe normalization/DOM/layout),
chat-performance-web-final.json (2,426PASS), chat-performance-final-result.json,
browser-chat-performance-after-2026-12-19T12-17-02-376Z/result.json and
browser-chat-polish-2026-12-19T12-17-48-940Z/result.json (18 existing integration
groups). All benchmark inputs are isolated fixtures; no private messages or live
resource activation are used. Bounded fake-DOM listener diagnostics remain in TAP.

Rollback: matching owned beforetexts in chat-performance-shell-before.json,
chat-performance-controller-before.json and chat-performance-view-before.json,
or selected chat-performance-owned.patch hunks; the new browser fixture is owned
in chat-performance-browser-ownership.json. Never restore cumulative source or
private stores from an older whole-tree snapshot. Current preview owner and317
served assets are recorded separately. Prior physical-test EXE/ZIP hashes remain
unchanged; no new portable package was generated. Hosted/physical/deferred scope
and offline file/folder queue policy remain unchanged.

## Current compact footer, profile and stable loading correction

19 December 2026. Existing reusable footer/header/Home/Chat components are refined;
no new page, authority or feed is introduced. Laptop footer has eight fixed slots
in balanced4x2 rows within60px. Its monitoring button uses the existing NearMitra
SVG. Saved profile avatar or PC fallback, subtle accent ring and larger accent
badge share theme/accessibility settings. WAN polling preserves row/menu/focus/
scroll and opaque order while genuine identity removal retires old actions.
Chat loaders are limited to initial hydration or unresolved requested threads;
cached sends/background reads remain quiet. Exact requested-target admission
stays fenced when an earlier pending send completes before target resolution.

Final2,419web/142affected tests and18 isolated browser groups PASS;317assets,
26screenshots, laptop themes/DPRs and actual owner/HTTP/CDP single-flight checked.
The same owned preview is refreshed, with all317 source bytes verified. Earlier
CDPmax2 and source-freeze diagnostic failures remain evidence, without threshold
relaxation or unproved cause. Existing offline text/CAS and all previous features
remain preserved; offline file/folder payload queuing remains a separate proposal.
Hosted CI/physical/deferred gates keep their actual epoch. No IoT/backend/new
permission/dependency/cleanup/package/publication/release/P9.
See [current review and rollback](P8_UI_FEATURE_PARITY.md).

Final evidence in the SAME build/p8-home-preview-20261215 root:
footer-profile-loading-final-result.json, footer-profile-loading-web-final.json,
footer-profile-loading-focused-final.json, chat-target-retirement-result.json and
browser-chat-polish-2026-12-19T11-47-03-018Z/result.json. The browser includes actual
fetch/body-reader leases, unfinished HTTP lifetimes and CDP traces; all final
maxima are1, with zero page/API errors and owned Edge retired. Review caught and
retained the3 failing Chat target tests before the4 new passing regressions.

Rollback uses only hash-matched owned beforetexts from
footer-profile-loading-before.json, earlier footer-profile-wan-stability-before.json
for Home ordering, browser/counter beforecopies and selected
footer-profile-loading-owned.patch hunks. Preserve later shared changes, previous
Core/P8 work, private state and all prior acceptance evidence. Preview ownership
and all317 served bytes are recorded in footer-profile-loading-preview-owner.json
and footer-profile-loading-preview-assets.json; the canonical current-preview.json
points to the SAME output. Prior focused Go normal/minimum/race acceptance is
retained unchanged rather than unnecessarily repeated for this JS/CSS correction.

## Current correction - offline text, WAN row actions and selected-device detail

19 December 2026. SCOPED LOCAL VALIDATION PASS. This section supersedes the
presentation-only and pre-queue descriptions below for the newly requested scope.

- WAN settings appears only in Home WAN mode, immediately LEFT of the original
  compact device-search (maximum176CSSpx). It is absent from the common header.
- Saved WAN cards expose an accessible in-card Pin/Remove menu; Public Radar rows
  have an explicit Connect button. The same refreshed target/fingerprint and
  one-use WAN review are used without opening the full manager. No automatic
  pairing, saved preference update or resource grant occurs on render.
- Home rows retain the open menu and keyboard focus across unchanged/transient
  loading feed updates. Genuine target/identity/selection changes still retire
  old bindings. Scoped theme styles anchor a vertical popup beside its own dots.
- Devices Resources/Sessions/Logs remain inline. Only exact selected-device saved
  observations, uniquely matched transfer/call facts and clearly scoped summaries
  appear. Global raw logs are not attributed to remote devices. The existing
  layout/widget IDs and saved presentation records remain unchanged.

The old audited UI queues text in its browser history; it does not provide a
verified durable file/folder payload queue. Native P8 now uses the SAME backend
history owner and authenticated send route instead of another browser store.
`queue_only:true` admits a new known-recipient text row as Queued only after
successful guarded persistence. Atomic insert rejects duplicate-ID rewind.
`queue_attempt:true` atomically claims the exact saved Queued row as Sending
before Nearby transport or WAN channel bytes. Other P8 clients cannot win the
same concurrent claim. Busy WAN ownership defers admission; uncertain/failed
claims do not silently replay. Normal unflagged requests and existing wire remain
compatible. The ordinary send completion helper is reused, preserving existing
save-before-send, cancellation, confirmed/uncertain and final-save classification.

The SAME shared feed triggers bounded single-flight text delivery when the exact
route returns, including while Chat is not mounted. No second feed, startup
worker, timer, automatic pairing or media owner is introduced. After restart,
queued history must first be hydrated. Atomic local attempt admission does not
promise exactly-once remote delivery or authenticated legacy device identity.
Read-only notification navigation can now expose explicit offline text queuing;
it never sends on mount or turns Offline into Online. Working delivery ticks,
loaders, exact notification targets and private media Open remain intact.

The maintainer approved completing these fixes and preparing, not implementing,
[the offline file/folder queue policy](P8_OFFLINE_ATTACHMENT_QUEUE_PROPOSAL.md).
Unsupported offline attachment/drop attempts return a clear denial before payload
traversal; no fake Queued status, catalog/old-UI detour or new payload store appears.

Final2,410web tests/150files PASS4.167s/0fail/skip. Final browser:
`browser-chat-polish-2026-12-19T11-10-03-515Z/result.json`:15groups PASS,
317frozenassets,21screenshots, both themes and1024x576/1366x650 laptop/DPR sizes,
zero page/API errors, one shared feed and actual owned-browser retirement.
Actual popup anchoring/vertical opaque menus and refresh/focus retention were
visually inspected.25 focused Go checks PASS normal1.26.12/9.234s,
minimum1.25.0/10.817s and race1.26.12/15.732s,0race warnings/skips.
Four secure-asset/load-order checks per compiler PASS. The maximum Devices
100-row/32-result/32-transfer schema test also passes the unchanged4096node limit.

The independent two-window duplicate-attempt reproduction was fixed through the
same history claim and checked with32server/20+UI concurrent actors. Earlier
pre-claim tests, menu-cache/NFC/geometry findings, source-freeze and fixture timing
failures remain in the SAME evidence root with their actual results.
No completed P7/migration or full application regression suite was repeated.

Evidence/rollback in build/p8-home-preview-20261215:
`offline-wan-inline-final-result.json`, `offline-chat-claim-result.json`,
`offline-wan-inline-before.json`, `offline-chat-parity-before.json`,
`device-scoped-tabs-before.json`, `offline-wan-browser-before.json` and matching
scoped patches. Restore only matching owned hunks/new files; never reset cumulative
Core/P8/private data. Only the same owned preview is refreshed after acceptance.
Production/test bundles, SDK/licenses/modules, private data and Git history remain
preserved. Hosted CI NOT RUN; all earlier physical/deferred limitations remain.
No IoT, new dependency/permission, cleanup, package, publication, release or P9.


## Latest correction - WAN-only lower toolbar and plain dots

19 December 2026. The latest instruction supersedes the original shared-search
placement/checkmark wording below. WAN settings appears immediately RIGHT of
Home's lower device-search, only in WAN mode; it is removed from the top header
and hidden in LAN/P2P/other modes. It opens the same existing WAN dialog, without
new state or settings mutation on render. Compact laptop layouts preserve the
adjacent search/button and existing filter/group/rescan controls.

Home's previous11px solid reachability dot is restored, with no glyph. Chat's
list/header use7px green dots; WAN dialog uses8px dots. Online remains a reachability
label, not identity verification. Message delivery ticks are unchanged.

72 affected component/navigation checks PASS. Browser receipt:
`browser-chat-polish-2026-12-19T10-27-20-584Z/result.json`:13groups PASS,
317assets,14screenshots, zero page/API errors and one shared feed. Both themes,
1024x576/1366x650effective laptop sizes/DPRs, mode visibility, exact lower-search
placement, dots, native media/WAN effects and previous-page geometry were checked.
The in-app Browser connection remains blocked before JavaScript by missing
sandboxPolicy; the established isolated Edge/CDP fixture was used. Restricted
browser preparation timeout and preview-preflight AccessDenied remain preserved;
normal authorized execution passed. No P7/migration/whole-app suite was rerun.

Rollback/evidence in the SAME build/p8-home-preview-20261215 root:
wan-placement-dots-before.json, chat-presence-dot-before.json,
wan-placement-browser-before.json, wan-placement-dots-node-result.json,
wan-placement-dots-owned.patch and wan-placement-dots-final-result.json.
Only matching owned hunks may be restored; retain cumulative source/private data.
The same local preview is refreshed after this acceptance. Hosted CI/physical/
deferred limitations below remain unchanged. Earlier acceptance below is historical.


19 December 2026. IMPLEMENTED; SCOPED LOCAL VALIDATION PASS.
This correction follows the accepted native Chat/WAN integration. It preserves
the existing dynamic widgets/schema/layout, authenticated feed and private
history/WAN/media/consent/cleanup owners. IoT remains excluded.

Chat now displays real pending conversations/history indicators on initial entry,
re-entry and exact notification-target resolution, rather than an empty flash.
Existing cached rows and drafts are retained. Three-dot controls are visually
inside each card without nesting interactive buttons. Online checks indicate
reachability only; names, avatars and ticks are not authenticated identity.

Explicit saved photo/video clicks request the existing Windows default app using
the exact private saved path and current message/selection signature. This follows
the maintainer's explicit direct-media interaction instruction. A small raster/
video allowlist excludes SVG/HTML/executable/URL/alternate-stream substitutions;
other attachments keep their separate review. Windows file associations determine
the application. HTTP200 means launch requested, not proof of Photos/player startup
or atomic file identity. No inline media fetch or old document is loaded.

The common WAN settings button sits beside shared search. Home shows WAN On/Off,
Saved WAN Devices and Public Radar separately. Public candidates have only an
explicit existing pairing request, without resource/chat grants. Saved removal
uses the SAME WAN controller, exact captured review/preflight/one POST/readback,
storage warnings and reimport/remote/restart uncertainty. No separate authority or
saved-peer store was added. The configured existing WAN first-use default remains
ON; missing/unconfigured service and explicit saved OFF remain respected. Merely
mounting a page never overwrites a saved preference or starts pairing.

The common footer shows actual NearMitra file payload throughput in each direction.
LAN uses existing runtime SpeedMBps measurements; WAN derives byte deltas from the
same active channel/transfer owner over measured elapsed time. Unknown/startup
measurement is a dash, idle is zero; this is not total network-interface traffic.
Stable numeric slots preserve alignment, with a compact two-row layout for laptops.
The refresh control performs a real explicit refresh; a restrained connection-color
animation pauses on hidden/reduced-motion views.

The existing Windows home-status response now includes only standardized active
network medium facts (Ethernet/Wi-Fi/cellular/Bluetooth when actually identifiable).
Passive default-route plus interface metrics/operational flags determine the
single physical adapter. Equal-cost, split-family, virtual, unavailable or malformed
metadata stays unknown. No network probe, custom interface name, address, MAC, GUID
or new dependency/endpoint is introduced.

Transport protection remains accurately scoped: current Nearby LAN chat/files
are plain TCP; WAN RTC data is SCTP over DTLS; WebRTC media uses DTLS-SRTP; pinned
external adapters and protected local IPC have separate existing protection.
Exact WAN cipher labels come only from the current connection's connected
RTCTransportStats, with retired/stale/ambiguous observations suppressed. No static
AES256, universal E2E or authenticated legacy identity claim is invented. Passive
getStats belongs to the same channel and remains retained through actual cleanup;
it adds no poller and does not block auth retirement or the shared state feed.

Evidence/rollback stays in existing build/p8-home-preview-20261215:
chat-polish-root-before.json, chat-polish-before.json,
chat-polish-wan-before.json and chat-polish-telemetry-before.json capture exact
owned source beforetexts. Initial fixture/compiler/browser preparation failures
remain separate from executed PASS results. Final Node2,385 PASS (150files,4.888s,0fail/skip) and29 focused
Home status checks per approved exact Go1.26.12/minimum1.25.0 PASS; four affected
secure-asset checks per compiler PASS. Final browser receipt:
`browser-chat-polish-2026-12-19T09-18-41-976Z/result.json`13 groups PASS,
317 frozen assets,10 screenshots, one shared feed and0page/API errors. Both
short laptop sizes/DPRs/themes, loading, exact native media/WAN effects, prior-page
header geometry, footer bounds, green ticks, hidden/reduced motion and forced-color
text were checked. Pre-existing icon glyph limitations in forced colors remain;
this is not universal high-contrast/screen-reader certification.

`chat-polish-node-visual-final.json`, `chat-polish-assets-accepted.json` and
`chat-polish-home-status-tests-accepted.json` preserve actual commands/results.
`chat-polish-preview-relaunch.json` verifies the exact idle owned prior runtime was
gracefully retired. `chat-polish-preview-assets.json` verifies all317 current
served asset bytes/MIMEs. `chat-polish-final-result.json` and
`chat-polish-owned.patch` contain final preservation and scoped rollback records.
No physical interoperability claim follows synthetic browser fixtures.

The running preview uses the same `build/windows/preview/NearMitra-Desktop-Preview.exe`,
SHA256 `eec71c796997eacd01977d9ea6f5c5676a4a5c4d44e1352ec32369c07a92ac6d`.
Open `./launch-preview.bat`; URL `http://127.0.0.1:43880/p8.html`.

Production/test bundles, private settings/keys/data, Core/default UI, module and
license/SDK provenance and Git history remain protected. Hosted CI NOT RUN for
uncommitted P8; historical8/8 retains its epoch. Physical two-laptop/Android/WAN,
deployed/external-client/screen-reader and deferred identity/integration gates
remain NOT RUN/DEFERRED. No cleanup, new package, publication, release or P9.
