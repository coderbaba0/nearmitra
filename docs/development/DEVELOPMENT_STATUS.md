# Development status

## Current architecture reconciliation - documented; implementation held

20 December 2026. The maintainer requested the source-backed current architecture
reconciliation as a dated document, then requested GitHub publication before
resuming implementation later. See [the complete reconciliation](ARCHITECTURE_RECONCILIATION_2026-12-20.md)
for the original-versus-execution phase map, requirement dispositions, source/test
evidence, remaining acceptance, P1 Registry prerequisites and dependency roadmap.
The original platform vision remains unchanged. Existing scoped P1/P4/P5/P7
acceptance does not close broader registry/identity/policy/session/group/extension
or cross-platform requirements. The P1 design remains subject to review; no
architecture implementation is authorized by documenting or publishing it.

The requested checkpoint includes only the reviewed report and pending current
P8 package-helper/guide/continuity changes on feature/p8-dynamic-ui. Publication
evidence is recorded separately at build/p8-home-preview-20261215/
github-architecture-reconciliation-20261220.json, including actual commit and
independent remote hashes. Current hosted CI remains NOT RUN unless executed;
earlier local/hosted/source/physical qualifications retain their exact scope.
No new application implementation, test/build/package, runtime/hardware action,
private-data change, cleanup, main/develop merge or release accompanies this
publication. Further architecture/P1 work is held for a later maintainer request.

## Current P8 Windows test package - package validation PASS

20 December 2026. The requested current Windows x64 test EXE and transferable ZIP
are ready from accepted application checkpoint44ec166959ecaf81656062cad9ed64929f4e27b5.
The existing approved offline Go1.26.12 compiler and embedded desktop host select
P8 by default through a test-only overlay. A separate existing overlay excludes
owner-only WAN initialization without reading, hashing or copying private config.
Production entry/source defaults, the running preview and four prior test bundles
remain unchanged. No installer, release, firewall or configuration change occurred.

Package directory: build/windows/testing/20261220-101900-edee36/NearMitra-P8-Windows-x64.
EXE: NearMitra-P8-Test.exe (18,272,768bytes /17.43MiB).
ZIP: build/windows/testing/20261220-101900-edee36/NearMitra-P8-Windows-x64.zip
(7,716,513bytes /7.36MiB). Transfer/extract the complete ZIP and run
Start-LAN-Test.cmd. The guide, public licenses/notices, manifest and checksums are
included; the receiving laptop needs its supported browser, not Go/Node/source.

EXE SHA256: 8928491d80a0d6a680e5b62e12e18cb326778f17dc2ff3897ea4c55481b4fa7b.
ZIP SHA256: eb4c7756fd9287e4c8fbfdf8fe821539e24d2bee4ef58d048f286cda9ee054cd.

PASS: exact compiler,1,583 accepted application/SDK/module inputs,317 embedded
assets,622 selected inputs,3 package-entry/default/private-init tests, build info,
negative-mode loader (expected exit2 before startup, no profile writes),36-file
payload/checksums/ZIP integrity and archive byte equality. Latest Logs/context
browser/full-web evidence is reused at its recorded epochs. Only two recorded
terminal CSS blank-line removals differ from those browser asset hashes; exact
before/current bytes and published checkpoint hashes are verified. Packaging
helper/documentation edits do not change compiled application inputs. Successful
P7/migration/full regressions were not rerun for this artifact.

Normal receiving-account settings/services/schedules still apply. No owner keys,
credentials, history, profile, Android APK or private WAN defaults are supplied;
fresh-laptop WAN testing requires its own valid backend configuration. Physical
two-laptop/Android/WAN interoperability remains operator testing, NOT RUN here.
Hosted CI for this artifact is NOT RUN; historical8/8 and all deferred integration,
offline file/folder queue, IoT and release/P9 requirements keep their actual scope.

HEAD/index/history, production binaries, preview EXE/receipt and all four earlier
packages retain their hashes. No normal desktop/hardware launch, cleanup, commit
or push was performed for packaging. Evidence/rollback:
build/windows/testing/20261220-101900-edee36/result.json and evidence/;
build/p8-home-preview-20261215/portable-20261220-before.json and
portable-20261220-final.json. Restore only matching packaging/docs hunks; never
reset history or touch private data/earlier outputs.

## Current P8 GitHub checkpoint - feature branch publication verified

20 December 2026. The maintainer requested updating GitHub's existing
feature/p8-dynamic-ui branch. The checkpoint contains the previously approved
legacy-root cleanup, modular Windows P8 framework/screens, existing supported
backend integrations, refinements, public design references, tests and reports.
It preserves the independent Core/default UI and every earlier Git ancestor,
including1832088. No develop/main merge, force push, branch deletion, remote
settings change, release, new feature, IoT or P9 is authorized by this operation.
Checkpoint44ec166959ecaf81656062cad9ed64929f4e27b5 was normally pushed and
independently read back at that exact feature-branch hash. main and develop stayed
unchanged. The complete receipt is github-p8-checkpoint-final.json below.

Publication review verifies exact source receipts, private/generated exclusions,
42 byte-preserved design moves, five preserved canonical duplicate assets, all
234 unchanged MCP SDK files and87 pinned Fluent SVGs with license/provenance.
Unrelated nearmitrawebsite/ remains outside the checkpoint. Python bytecode is
ignored, retained locally and excluded from staging. Two additional public
Sessions/Tasks browser fixtures match their own final acceptance receipts; their
omission from the later aggregate inventory is not a source regression.

Existing local validation is reused at its recorded source epochs: full2,451 web
tests/150files, affected Go normal/minimum/race gates, current118 Logs tests and
15 final Logs browser groups, plus the recorded preceding screen/security/layout
checks. No successful P7/migration regression was repeated for publication. The
source checkpoint does not declare final P8 visual, physical or release readiness.
Offline file/folder queuing, native detachable windows, physical two-laptop/
Android/WAN/deployed/external-client and other deferred gates keep their status.

Current hosted CI is NOT RUN. Existing workflow push filters select main,
develop and chore/**; a feature-only push does not trigger those workflows.
Historical8/8 remains evidence for its earlier commit. Commit/push and independent
remote hash verification receipts belong in the ignored existing evidence root
build/p8-home-preview-20261215/github-p8-checkpoint-*.json. The same running owned
preview, production outputs, four physical-test packages and private data remain
unchanged. Earlier no-publication notes below describe their historical slices.

## Current Logs right-column card correction - local validation PASS

19 December 2026. Buffered Log Analytics and Recent Warnings and Errors inherited
flex growth with zero minimum height below the tall Diagnostic Tools card. Their
100%-height children could collapse into clipped header strips. Logs-only CSS
now retains intrinsic optional-card heights and prevents panel shrink, preserving
the existing dynamic layout, typography, content and owners.

Short-height keyboard checks also exposed the final note behind the footer when
the inner column reached its end. Vertical scroll can now hand off to the existing
outer page; horizontal overscroll remains contained. No extra padding, smaller
fonts, new scroll owner, JavaScript/controller or backend change was introduced.
All cards remain reachable by native wheel and End/PageDown keys. Optional panel
reorder/hide/show/undo and existing layout records remain supported.

PASS: 118 affected Logs/controller/layout tests and 15 isolated browser groups on
317 frozen assets. Both themes at 1366x768/DPR1, 1280x720/DPR1.25 and
1024x600/DPR1.5 retain complete card content and last-note reachability above the
footer. Analytics measured 226.6-244.6px and Warnings 264px in these fixtures;
neither card internally clips content. Clear/cancel/failure uncertainty, private
data projection, auth retirement and one shared feed remain verified. Earlier
geometry PASS and two failing keyboard-scroll runs remain recorded at their
actual CSS epochs; the final run verifies the corrected handoff.

Only the verified-idle owned preview is refreshed; all 317 served assets/MIME are
checked against source. Core/default UI, WAN/Chat/Back/Camera integrations, private
data, Git index/history, licenses/234 SDK files and four physical-test packages
are preserved. Prior full 2,451-web/Go/P7/migration evidence is reused for unchanged
code. Current hosted CI is NOT RUN; historical 8/8 and physical/deferred gates keep
their actual scope. No new dependency/permission, backend, IoT, cleanup, portable
package, Git publication, release or P9.

Evidence/rollback: build/p8-home-preview-20261215/logs-column-final-result.json,
logs-column-before.json, logs-column-owned.patch, logs-column-focused-final.json
and browser-logs-2026-12-19T13-48-28-390Z (20 screenshots). Restore only matching
owned hunks; never reset cumulative work, private state or Git history.

## Current contextual Back and WAN-to-Chat integration - local validation PASS

19 December 2026. Confirmed direct/PIN pairing and an explicitly accepted incoming
pairing now close their reviewed WAN dialog and open that exact saved device's
canonical Chat. An actual current data-channel open also selects its conversation;
successful signaling setup alone is insufficient. Cancel, Decline, failed/stale/
uncertain outcomes and storage warnings do not trigger this navigation. Existing
Nearby/LAN preference, offline text behavior, exact target/action fences and
transport ownership remain intact. Opening Chat introduces no new channel, send,
retry, provider action or permission; existing queued-message policy is unchanged.

Every implemented page can show one shared Back arrow at the left of its first
tabs/control row when reached from another page's card/action. It is a separate
named button outside tablists, with native keyboard/focus/theme behavior. Initial
deep links and direct sidebar/Connect-menu entries show no Back. Clicking the
already-active sidebar item clears the trail without reselecting a Home device.
The bounded trail stores at most 32 trusted page IDs in memory, with no private
targets, browser-history traversal or persistence. Visits/Back commit only after
the existing operation/media/cleanup admission gates succeed. Controller state
and parked media retain their original owners and lifetime rules.

Automatic WAN navigation uses one-use exact pairing references/current-channel
generation and current saved-peer checks. A newer successful content, Back or menu
navigation supersedes a deferred WAN transition, preventing a late redirect away
from the user's newer destination. Reopening an already-valid canonical Chat is
a no-op for its reply, draft, history window and typing state.

PASS: 2,451 web tests/150 files (zero fail/skip), including trail, private pairing
completion, canonical routing and prior Chat/media/security regressions; 15
isolated browser groups on 317 frozen assets. Browser checks exercise all 20 Back
anchors, pointer/keyboard nested return, same-page menu reset, laptop scaling and
both themes, PIN/direct/incoming exact Chat transitions, Cancel/Decline retention,
native synthetic text/file/ACK, auth retirement and one shared state owner.
Expected trail/Chat RED and the corrected test-preparation failure remain retained.
The first browser PASS is an earlier epoch; the final rerun includes the active-
Chat sidebar regression. No unrelated P7/migration or Go suite was repeated.

Only the same verified-idle owned preview is gracefully refreshed. Production/
default UI, Core, private data, Git index/history, licenses/234 SDK files and four
earlier physical-test packages remain preserved. Current hosted CI was NOT RUN;
historical 8/8 and physical/WAN/Android/deployed/deferred requirements retain their
actual scope. Offline file/folder queuing remains deferred. No new backend,
dependency/permission, IoT, cleanup, portable package, Git publication, release/P9.

Evidence/rollback: build/p8-home-preview-20261215/context-navigation-final-result.json,
context-navigation-before.json, context-navigation-owned.patch,
context-navigation-web-final-v2.json, trail/Chat/WAN focused receipts and
browser-native-wan-2026-12-19T13-38-44-820Z. Restore only matching owned hunks;
never reset cumulative work, user state or Git history.

## Current Camera preview toolbar correction - local validation PASS

19 December 2026. Camera and Screen's ten existing preview actions now form an
icon column inside the preview's top-right corner, replacing its horizontal
bottom row. The lightly translucent surface follows both themes; icons stay
opaque with existing hover/focus states and descriptive tooltips. Fullscreen
includes the controls. Short laptop heights constrain the rail to the preview
and scroll it independently, keeping the last action reachable by wheel/keyboard
without shrinking icons. Forced colors and reduced transparency use a solid
surface. Separate screen/call controls remain unchanged.

All existing Setup, Stop, Snapshot, Recording, Switch, Torch, Microphone, Refresh,
Reconnect and Fullscreen bindings retain their original current-owner, consent,
availability and cleanup behavior. No capture, enumeration or action occurs on
mount. Trusted widgets/schema/layout, media elements and shared feed are reused.

PASS: 30 existing Camera view tests and 24 isolated functional browser groups.
The browser checks include light/dark 1366x650 at DPR1.25 and 1024x576 at DPR1.5,
all ten labels/actions, top-right bounds, translucency, short-height scrolling,
keyboard reachability/focus, forced colors, actual injected local/remote capture,
recording/snapshot/mute/Stop, exact peer replacement and owned cleanup. These
fixtures activate no physical camera, microphone or real peer. No unrelated
regression/P7/migration suite was repeated. Same 317 embedded assets remain
explicitly allowlisted; production, private data, history and earlier packages
are preserved. Current hosted CI and physical/deferred acceptance retain their
original qualified status; no backend/dependency/permission, IoT, cleanup,
portable package, Git publication, release or P9 change.

Only the verified-idle owned preview is refreshed through the same launcher and
EXE path after these gates. Evidence/rollback:
build/p8-home-preview-20261215/camera-toolbar-final-result.json,
camera-toolbar-before.json, camera-toolbar-owned.patch,
camera-toolbar-view-final.json and
browser-camera-direct-2026-12-19T13-21-30-151Z. Restore only matching owned hunks;
do not reset cumulative source or private state.

## Current WAN pairing and compact alignment correction - local validation PASS

19 December 2026. Outgoing direct pairing and PIN claim previously shared a
15-second frontend deadline, shorter than the existing 45-second peer approval
window. Only these two actions now receive a finite 90-second deadline for the
existing network/trust/cleanup phases. Ordinary actions retain 15 seconds. Go
ingress clears its body-read deadline before dispatch and imposes no shorter
handler/write deadline. Timeout remains an unconfirmed outcome, never permission
to resend; admitted work remains owned until actual completion.

Incoming WAN requests now reach the existing global notification owner through
the same authenticated feed and WAN cache. A visible, unobstructed application
surfaces the exact current Accept/Decline review with Cancel focused. Opening or
closing it sends no approval. Notification actions retain the exact private
request tuple and retire when that request changes, disappears or loses local
authority. No extra polling, automatic trust or new permission is introduced.
The existing backend cache now preserves first-observed time for an unchanged
request and retires removed requests after a successful empty/null snapshot;
failed/cancelled reads preserve the previous observation. This timestamp is not
an authenticated remote creation time or a new wire/identity guarantee.

At compact widths the footer strip, NearMitra monitoring button and Customize
share the existing 60px two-row height and meet the sidebar bottom without outer
bottom padding. WAN peer controls wrap inside the dialog at laptop sizes. Shared
text/icon sizes, trusted widgets, layout, Chat performance and previous features
are preserved.

PASS: 2,433 web tests across 150 files; affected WAN Go normal/minimum 1.25.0/race
each 35 tests, zero failures/skips/race warnings; 12 WAN and 18 Chat integration
browser groups on the same 317 assets. Browser checks cover global incoming
Cancel/Accept/Decline, exact action counts, both themes, scaling, footer alignment,
auth retirement and existing Chat/WAN/queue/media ownership. The initial RED
failures and corrected waiting-label, footer-specificity and unrelated fixture
preparation failures remain recorded. No successful P7/migration suite was rerun.

Only the verified-idle owned local preview was gracefully refreshed. Its actual
window title is NearMitra AI, and all 317 served assets/MIME match current source.
Production/default UI, Core, all private data and four earlier physical-test
packages are preserved. The other laptop's old EXE does not update automatically.
Actual two-device WAN delivery/approval, Android/backend deployment and other
deferred integration requirements remain NOT RUN in this synthetic slice. Current
hosted CI was not run; historical 8/8 acceptance retains its original epoch.
Offline file/folder queuing remains deferred. No new dependency, permission,
IoT, cleanup, package, Git publication, release or P9.

Evidence/rollback: build/p8-home-preview-20261215/wan-pairing-alignment-final-result.json,
wan-pairing-alignment-before.json, wan-pairing-alignment-owned.patch,
wan-pairing-{web,go-normal,go-minimum,go-race}-final receipts,
browser-native-wan-2026-12-19T13-06-48-648Z and
browser-chat-polish-2026-12-19T13-08-12-886Z. Restore matching owned hunks only;
never reset cumulative work, Git history or private state.

## Current Chat responsiveness and desktop title correction - local validation PASS

19 December 2026. The maintainer reported slow typing, incoming updates, scrolling
and entering/leaving Chat. A representative2,048-message controller fixture
reproduced194 complete-history merge/normalize/sort passes per snapshot or draft.
Each of64 visible messages independently rechecked whole-history uniqueness three
times. The fix uses one fresh projection-local history and unique-ID index, with
unchanged fresh action-time checks; no persistent authority/history cache is added.
Snapshot+draft CPU observation fell4,713.382ms to24.148ms in that Node fixture.

The Home composition reuses the Chat callback snapshot rather than requesting two
more projections. Six trusted Chat widgets share one validated deeply immutable
model per publication. Mutable/shallow-frozen input and poisoned getters retain
fresh safe validation. Unchanged list/thread/selection/transfer DOM and scroll
geometry no longer refresh for draft-only changes. Only changed row timestamps
format. Composer growth reads height once per edit, retaining scoped width/font/
resize cleanup. Thirty synthetic draft publications reduced widget validations
180to30, timestamp constructions1,800to0 and unchanged-thread geometry reads120to0.
The P8 HTML and actual Windows app-window title now read exactly NearMitra AI.

Final2,426web tests/150files PASS4.662s (0fail/skip);63 controller and42 view/composer
checks PASS. Two view RED regressions and the controller work-budget RED remain
recorded. Existing bounded Node DOM-double listener-threshold warnings remain
visible in TAP; they are not suppressed or native-browser leak certification.
Eighteen isolated Chat/WAN/footer/auth/lifecycle browser groups PASS on317 frozen
assets. Separate real-browser performance uses1,952 history rows,60 conversations
and64 visible messages, both themes: synchronous typing medians22.7/21.5ms,
cached navigation median59.9ms and scroll medians16.6/16.4ms. No redundant public
snapshot read occurred inside input handlers; zero page/API errors and maximum1
unfinished state request. All owned fixture browsers/servers retired.

These are bounded fixture observations, not a universal latency/60FPS or physical
claim. Full new-history revision arrival took672.7ms; initial hydration503.9ms;
12 long tasks were observed, maximum185ms. The frozen before-browser reached Chat
but timed out60s during conversation selection; no before-typing metric is
invented. Authentication/count-sampling preparation failures are retained with
their actual status. No validation threshold, schema budget or safety gate was
relaxed to obtain these results.

Only the same verified-idle owned preview was gracefully refreshed. Actual window
title and all317 served source bytes/MIME match. Chat draft/target/auth/queued-text/
WAN/delivery/permission/media/cleanup contracts, previous pages, Core/default UI,
private data, production and all four previous physical-test bundles are preserved.
No Go/backend/dependency/permission change, new poller, IoT, cleanup, portable
package, Git publication, release or P9. Prior Go/P7/migration evidence is reused;
current hosted CI and physical/deployed/external-client/screen-reader/deferred
requirements retain their actual scope. The previously supplied test package
keeps its recorded source epoch; this correction updates the local preview only.

Evidence/rollback in build/p8-home-preview-20261215: chat-performance-final-result.json,
chat-performance-{shell,controller,view}-before.json, controller/view RED/GREEN/
benchmark receipts and matching scoped patch; browser-chat-performance-after-
2026-12-19T12-17-02-376Z and browser-chat-polish-2026-12-19T12-17-48-940Z.
Restore only matching owned hunks; never reset cumulative source/history/private
state. Earlier entries retain their original source/validation epochs.

## Current owner-requested test package and safe cache cleanup - PASS

19 December 2026. The maintainer explicitly requested a current P8 Windows EXE
for another laptop and safe removal of unnecessary build artifacts. This request
supersedes earlier no-package/no-cleanup wording only for this bounded operation.
No feature, IoT, permission/dependency, signing/install, firewall, Git publication,
release or P9 work is implied.

Current unsigned Windows x64 test package:
`build/windows/testing/20261219-173116-68c2a6/NearMitra-P8-Windows-x64/`.
EXE18,249,728bytes; complete ZIP7,708,306bytes. The package matches the current
footer/profile/WAN/Chat acceptance, all317 public assets and1,582 accepted code
inputs.622 selected compilation inputs are frozen separately. Three focused
entry/default/private-WAN-exclusion tests, GUI build metadata, invalid-mode loader
smoke,35 public payload checksums and ZIP byte/integrity checks PASS. No normal
startup/capture/pairing/hardware test was performed. Existing2,419web/18browser
source acceptance is reused; P7/migration/application suites were not repeated.

Test-only Go overlays select existing P8 by default and omit the ignored owner WAN
initializer without reading/copying it. Public licenses/notices are included; no
private configuration/profile/key or Android APK is bundled. Fresh receiving
laptops can perform LAN tests; WAN needs their own valid configuration. Existing
receiving-user settings/services/schedules are retained. Close an older running
NearMitra via tray Exit, extract the whole ZIP and run Start-LAN-Test.cmd.
See [operator guide](../guides/windows/P8_PHYSICAL_TESTING.md).

Fresh build inventory observed17,160,916,528bytes/258,341files, with75 ACL-denied
directories and5 reparse entries preserved/skipped. Only four exact ignored,
untracked, inactive historical Go caches were deleted after containment, no-reparse,
fresh metadata/attributes, exclusive-handle and compiler-idle checks:7,300files /
612,205,067logical bytes (583.84MiB). Unique logs/screenshots/acceptance/rollback,
private profiles/data, compilers/tools, compatibility archives, APKs/releases,
production, running preview and all prior test bundles remain preserved. No ACL
or process was changed. Observed free space13,411,368,960bytes after cleanup;
the619,659,264byte observed change is distinct from logical cache bytes removed.

Evidence/rollback: build/p8-home-preview-20261215/package-cleanup-20261219-before.json,
package-20261219-verification.json, package-cleanup-20261219-final-result.json and
audit-output/cleanup-regenerable-20261219-*; package-specific evidence/result is
beside the supplied bundle. Source/doc rollback uses matching owned hunks only;
caches are regenerated, not restored from unique evidence. Core/default UI,
production/preview/prior packages, SDK/licenses/modules, Git history/index remain
preserved. Current hosted CI and operator physical interoperability NOT RUN;
historical8/8 and all deferred integration gates keep their actual scope.

## Current compact footer, profile, stable WAN and quiet Chat loading - local validation PASS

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

## Current Chat/WAN/footer correction - local validation PASS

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

## Current native Chat/WAN integration - local validation PASS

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

## Current native Chat/WAN integration - validation in progress

19 December 2026. Notifications is accepted. Native Forward, attachment review,
received-file catalog/Open/Show in Folder, Outbox, Share Link and exact P8 Camera/
Call shortcuts are implemented. Native Chat interaction/browser checks pass;
current WAN controls/datachannel/file integration is undergoing combined validation.
No final WAN or physical interoperability PASS is claimed. Same preview refresh
will follow affected acceptance. IoT is excluded; Core/default UI/private data,
Git history, historical8/8 and deferred hosted/physical requirements are preserved.
See [native integration evidence and remaining gates](P8_NATIVE_CHAT_WAN_INTEGRATION.md).

## Current Notifications - Original20 implemented; native integration next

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

## Current Notifications and remaining native integration - IN PROGRESS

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


## Current Security and Trust - Original17 ready for review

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

## Current System Health correction - device card removed; Resource Usage expanded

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

## Current System Health - Original16 ready for review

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

## Current Rules and Triggers - Original15 ready for review

19 December 2026. Five trusted dynamic widgets, a presentation schema and an
independent geometry-only customizable layout implement Original15's six summary
cards/tabs, control list, policy diagram/details, observations/test/integrations.
One shared page heading, compact actions, readable themes and short-height
scrolling preserve the existing UI scale. Known Audio preference/relay ON and OFF
records are real observations; generic rule engine/24h totals remain planned/unknown.

Rules reuses the SAME Tasks/Audio/Replay/Camera owners, with no extra fetch,
polling/store/scheduler. Reviewed Audio toggle and exact relay Cancel/Stop delegate
the existing private Tasks review and preflight, preserving immediate-OFF disclosure,
legacy no-CAS limits and save/physical uncertainty. New Rule chooses existing P8
controls; relay create stays in the same Tasks schedules form, Replay opens the
same explicit lab, Camera opens its existing consent/pilot controls. No provider/
physical action on mount, fabricated alerts/rule history or generic CRUD engine.

An independent review found inherited Agent cleanup clearing unrelated listener/
parked-media slots; the owned one-line correction now clears only its Agent slot.
All prior features/default UI/Core/private data/history remain. Final1,992 web tests/
135files PASS (3.268s,0fail/skip),14 isolated browser groups PASS,6 screenshots and
6 type/geometry samples across both themes/three laptop-DPR sizes. Actual navigation,
owner sharing, dynamic geometry, review/Cancel, Replay and authority retirement
verified. Four secure asset checks per exact1.26.12 (3.326s) and minimum1.25.0
(3.381s) PASS. No completed P7/migration/full application/race/hardware reruns.

Verified-idle owned runtime12008 gracefully retired; same launcher/output/cache now
runs3684/visible Edge17984, serving all294 public source assets exactly. No installed
app stopped or portable package created. Production/three test bundles,234 SDK
files, licenses/modules, private data and Git HEAD/index/history preserved. Hosted
CI/physical/provider/deployed/external clients/screen-reader NOT RUN here;
historical8/8 and deferred requirements stay qualified. No new backend/dependency/
permission/publication/release/P9 or following screen.

Coverage, inherited limits, retained preparation failures and exact scoped rollback:
[Rules and Triggers review](P8_RULES_TRIGGERS_ORIGINAL_REVIEW.md), existing
build/p8-home-preview-20261215/rules-* receipts. Owner review is next.

## Current Tasks visual correction - hero chip removed

19 December 2026. Removed only the hero's Workflow Studio chip and its unused
styles. The central Workflow Studio panel title and all existing controls remain.
23 affected view tests PASS; same verified-idle owned preview updated, all290 live
assets match source. Prior1,945-test/15-browser-group acceptance remains historical,
not rerun or relabeled. No backend/permission/dependency, physical action, following
screen or publication. Evidence/rollback: existing
build/p8-home-preview-20261215/tasks-chip-final.json and tasks-chip-owned.patch.

## Current Tasks and Workflows - Original14 ready for review

19 December 2026. Original14 now uses five trusted reusable dynamic widgets,
presentation schemas and an independent customizable geometry-only layout. Seven
compact tabs filter actual supported workflows/tasks/relay schedules/automation/
observations; general templates/triggers/queue/graph execution remain planned.
The shared header remains the sole title; shared readable themes/accent and
short-laptop scrolling preserve the established UI scale.

Existing relay schedule GET/POST/DELETE, SAME runtime Audio activity workflow
owner and pure Replay Lab are directly integrated. Relay create has a separate
configured-endpoint/time/duration review and validates the returned ON/OFF pair;
Cancel reviews the exact ON/recovery records and may immediately send physical
OFF under existing policy. Private preflight checks do not upgrade legacy APIs
to atomic expected-config/record fences. Storage/400/network uncertainty stays
explicit; no retry or false durable success. No physical/provider action on mount.

Direct Replay Lab supports bounded explicit JSON import, pure Run, normalized
input/result export, A/B comparison and the existing compact local MCP declaration
publication. These are labeled replay declarations, never live measurements.
Private inputs/endpoint/IDs/errors stay outside schemas/layouts/logs; denial wipes
private state and retained requests report actual cleanup rather than timeout success.

Final1,945 web tests/133files PASS (3.424s,0fail/skip),15 isolated real Edge groups
PASS with7 screenshots,6 type/geometry samples across both themes/three laptop-DPR
sizes. Actual nav, dynamic geometry, review/Cancel/create/delete, safe import/real
export, publication, failure uncertainty/no retry and authority retirement verified.
Four secure asset tests per exact1.26.12 (4.819s) and minimum1.25.0 (4.982s) PASS.
No completed P7/migration/full application/race/hardware suites were repeated.

Prior recorded preview11112 already exited; unchanged output/free port verified.
Same launcher/output/cache now runs15408/visible Edge17984 and serves all290 current
public source assets exactly. No installed app stopped or portable package created.
Production/default UI/Core, three physical-test bundles,234 SDK files, licenses,
private data and Git HEAD/index/history preserved. Hosted CI, physical/external
clients/provider/deployed/screen-reader NOT RUN here; historical8/8/deferred scopes
remain qualified. No backend/dependency/permission/publication/release/P9.

Evidence, exact coverage/limits and scoped rollback:
[Tasks and Workflows review](P8_TASKS_WORKFLOWS_ORIGINAL_REVIEW.md) and existing
build/p8-home-preview-20261215/tasks-* receipts. Initial fixture-hook and compiler
cache preparation failures remain recorded. Owner review is next; no following
screen was implemented.

## Current Sessions toolbar - empty row removed

18 December 2026 correction. Session tabs and existing Templates/Schedule/New
Session controls now share one compact aligned toolbar; the separate empty action
row is removed. Small windows retain readable sizes, thin horizontal tab scrolling
and matching keyboard order. A stale disconnected notice found during screenshot
review now clears only when fresh connected state arrives; Stop/cleanup notices
remain intact. No backend/permission/layout-store or other-screen behavior changed.

49 affected controller/view tests PASS;5 isolated Edge groups PASS with6 screenshots
across both themes/three laptop viewport-DPR settings. No full regression/P7/CI
rerun. Same verified-idle owned preview refreshed; all283 live assets match source.
Production/private data/history and previous acceptance remain preserved. Evidence:
build/p8-home-preview-20261215/sessions-toolbar-final.json and the
[Sessions review](P8_SESSIONS_ORIGINAL_REVIEW.md). No next screen/publication.

## Current Sessions - Original13 functional dynamic view ready for review

18 December 2026. Sessions now uses five trusted reusable widgets, presentation
schemas and a customizable geometry-only layout. Actual call/camera/audio and
transfer owners provide current/cleanup-pending and bounded completed observations,
filters/details, existing module controls and deny-first exact-owner End/Stop/Cancel.
The shared top Sessions heading remains; the duplicate lower heading/description
were removed by the maintainer's latest correction. Shared typography/themes,
local timestamp display and usable short-laptop scrolling remain.

Private opaque handles fence media Stop to its exact captured owner, rejecting
successor/ABA attempts. Audio/Camera to Sessions and back retains the same existing
media elements/controllers, with no extra stream/feed or implicit Stop. Transfer
202 stays pending across page re-entry;200 stops only its exact owner,409 is stale
and500/abort cleanup remains unconfirmed. Completed call/transfer rows use actual
bounded records. Host metrics are not per-session attribution. Generic registry,
scheduler/templates/pause/workflow engines and unavailable metrics remain planned.
No capture/call/provider/picker/control runs on page mount.

Final1,855 web tests/129 files PASS (3.134s,0fail/skip),14 isolated actual Edge groups
PASS on frozen final assets,6 screenshots and6 typography/geometry samples across
both themes and three effective laptop/DPR sizes. Direct dialogs, retained media,
actual navigation, dynamic geometry,202 semantics, private retirement and a single
serial parent state feed verified. Four secure asset checks per approved1.26.12
(3.926s) and minimum1.25.0 (4.061s) PASS; no full P7/migration/race/hardware rerun.

The verified-idle owned runtime11896 retired through authenticated graceful
shutdown; the same preview launcher/output/cache now serves all283 current source
assets exactly. No installed app was stopped or portable package produced.
Production/default UI/Core, three physical-test bundles,234 SDK files, licenses,
private data and Git HEAD/index/history preserved. Hosted CI, screen reader,
actual external clients, physical/provider/deployed validation NOT RUN here;
historical8/8 and all deferred gates remain qualified. No publication/release/P9.

Evidence, retained failures and scoped rollback are in the existing
build/p8-home-preview-20261215/sessions-* receipts and
[Sessions review](P8_SESSIONS_ORIGINAL_REVIEW.md). The initial compiler-cache/browser
preparation failures, screenshot-detected clipping and cancellation re-entry issue
remain recorded; corrected gates passed without suppressions or policy changes.
Owner visual/functional review is next; no following screen started.

## Current AI chat correction - direct Send and Markdown ready for review

18 December 2026 correction. Ordinary AI messages now use direct Send/Enter
without a repeated request-review modal; Shift+Enter inserts a new line. The same
explicit gesture captures the existing opaque provider/context/target admission.
Remote saved-context consent remains inline and single-use. Job Status reads and
local AI Allow/Revoke retain deny-first identity/operation review dialogs. No
backend or authorization check was relaxed and model output remains non-executable.

A reusable dependency-free safe DOM Markdown component supports headings,
paragraphs, emphasis, lists, blockquotes, tables, fenced/inline code and explicit
protected http(s) links. HTML stays text and images do not auto-load. Admitted
answers up to the existing256KiB conversation limit retain complete text; complex
formatting falls back visibly to complete plain text. Separate depth/node/work/
line budgets bound formatting; out-of-contract input is visibly limited. This is
a supported Markdown subset, not full CommonMark or programmable content.

The chat now has a wider reading region, restrained assistant presentation,
source/time/explicit Copy using the existing icon/clipboard port, readable shared
typography, a compact one-to-three-line composer and concise pending/error states.
Routine warning paragraphs and the repeated request badge were removed. Successful
current responses clear only their accepted draft; failed/stopped drafts remain.
Typing and unchanged state updates retain the answer DOM and text selection.
Copy/scroll uses actual reachable controls without smooth-scroll focus traps.

Final1,793 web tests/127 files PASS (4.228s,0fail/skip), including65 controller
and55 Markdown/view checks.18 isolated real Edge groups PASS on a frozen source
epoch: direct click/Enter without dialogs in all three modes, Shift Enter,
Markdown/code/table/XSS/no-image-load, explicit Copy, draft success/Stop behavior,
inline remote consent, unchanged Job/permission reviews, actual dynamic geometry,
both themes, three laptop viewport/DPR combinations and denial/private retirement.
Six typography/geometry samples,9 screenshots,279 current public assets and one
serial parent state request per document. Four secure asset/embed/MIME/order
checks per exact Go1.26.12 (8.097s) and minimum1.25.0 (6.693s) PASS. No full
P7/migration/application/race/hardware run was repeated or relabeled.

The verified-idle owned preview24504 retired through authenticated graceful
shutdown. Current runtime11896/visible Edge21900 serves all279 source assets
byte-for-byte at the same launcher/output/cache. No installed app was stopped,
new portable package produced, real model/device request or settings mutation
issued by live verification. Configured startup retains prior explicit approval.
Production/three test bundles,234 SDK files, licenses, private data and Git
HEAD/index/history remain preserved. Hosted CI/provider/device/deployed and
screen-reader validation NOT RUN; historical8/8 and deferred scopes unchanged.

Evidence in existing build/p8-home-preview-20261215: ai-chat-polish-before.json
(1,866 public baseline inputs/26 beforetexts), ai-chat-polish-node-final.json,
ai-chat-polish-assets-initial.json, browser-ai-chat-polish-2026-12-18T07-23-49-839Z/result.json,
ai-chat-polish-preview-assets.json, ai-chat-polish-comparison.html,
ai-chat-polish-final-result.json and ai-chat-polish-owned.patch. Initial obsolete
modal assertions/test-encoding preparation and the actual Copy scroll failure
remain recorded with their FAIL scope; corrected runs pass without skipped
security checks or relaxed backend policies. Owner visual review is next.
No next screen, dependency/backend, cleanup, publication, release or P9.

## Current AI Agent - Original12 ready for visual review

18 December 2026. ORCHESTRATE Original12, AI Agent, is implemented through
five trusted reusable widgets, presentation schemas and the existing customizable
layout engine. The Original hierarchy now includes Hub, assistant modes, central
Playground, templates, status and bounded request activity with shared readable
Windows typography, themes/accent and short-height scrolling.

Saved-context Agent, My AI and streamed Nearby AI use existing authenticated
controllers/APIs directly. Scope/provider/target review, explicit remote consent,
Stop, current-context fences, private drafts and one-shot approved Job Status reads
remain separate from model text. Reviewed per-device local AI Allow/Revoke uses
the existing preference owner; global sharing never auto-enables. Settings opens
the existing P8 AI category. No old-UI handoff, new backend/authority/dependency,
model-executed command or fabricated agent state. Generic autonomous agents,
builder/schedules/memory/marketplace remain planned. Legacy My AI lacks the strict
saved-Agent backend's atomic profile-token fence; before/after UI checks do not
upgrade that backend contract. Reported device identity keeps its legacy limits.

Final1,769 web tests/126 files PASS (3.456s,0skip/fail);17 isolated real Edge groups
PASS on one frozen source epoch,277 public assets,15 screenshots across dark/light
and effective laptop/DPR combinations. Tests cover actual sidebar pointer/Enter/
collapsed rail, all three AI modes, consent/Stop/stream/permission/Job flows,
layout width/reorder, private data retirement and a single serial parent state
feed. Four secure asset checks per exact Go1.26.12 (3.902s) and minimum1.25.0
(3.372s) PASS. Final JS/CSS revisions retain exact manifest/order; final browser
and live compiled bytes are verified. P7/migration/full application/race/hardware
suites were not repeated. Earlier test preparation and source-freeze stops retain
their actual FAIL scope; no guard was bypassed.

Verified-idle owned preview18660 gracefully retired. Current runtime24504/visible
Edge21900 uses the same launcher/output/cache and serves all277 current source
assets byte-for-byte. Production/three physical-test bundles,234 SDK files,
licenses, private data and Git HEAD/index/history are preserved. No installed app
was stopped and no new portable package was made. Live verification sends no AI,
resource or settings command; configured startup retains prior explicit approval.

Evidence stays in build/p8-home-preview-20261215: ai-agent-before.json (1,856 known
public input hashes/16 beforetexts), ai-agent-node-acceptance.json,
ai-agent-assets-initial.json, browser-ai-agent-2026-12-18T06-54-32-125Z/result.json,
ai-agent-preview-assets.json, ai-agent-original-comparison.html,
ai-agent-final-result.json and ai-agent-owned.patch. Current hosted CI and real
provider/device/deployed/screen-reader validation NOT RUN. Historical accepted8/8
and Android/identity/WAN/ZIP/H:folder/hardware deferrals retain their actual scope.
Owner visual review is next; no following screen, cleanup, Git publication,
release/P9 or new backend permission is authorized by this slice.

## Current Workspace navigation - actual sidebar route verified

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


## Current Workspace - Original11 ready for visual review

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

## Current Logs and Diagnostics - Original18 ready for visual review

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

## Current Settings - top tabs and full-width form ready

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

See [Settings review](P8_SETTINGS_ORIGINAL_REVIEW.md). Owner visual review next;
no following screen, backend/dependency, cleanup, Git publication, release or P9.
Earlier current-status sections are historical snapshots.

## Current Settings refinement - shared accent, saved avatars and compact editor ready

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

See [updated Settings review](P8_SETTINGS_ORIGINAL_REVIEW.md). Core/default UI,
prior screens, private data/SDK/licenses/Originals and Git history are preserved.
Owner visual review is next; no next screen, backend/dependency/permission, cleanup,
Git publication, release or P9. Earlier current-status sections are historical.

## Current SYSTEM Settings - Original19 functional preview ready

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

Captured private drafts preserve full hidden records and detect some conflicts;
there is no backend atomic CAS. Failed persistence may leave session changes active.
Startup preference is not proof of next-login launch. Profile save/reset requests
discovery refresh. Legacy saved media preferences do not authenticate peers or
bypass fresh camera/microphone approval. Blank AI keys mean KEEP; unsupported key/
prompt clearing and zero-temperature changes are not fabricated.

Private paths, prompts, keys/prefixes and saved identifiers stay outside public
schemas/layouts/logs. The existing Home owner now supplies an internal serial read
cursor: a response started before Save acknowledgement cannot roll a confirmed
setting/profile back. The next truly fresh read is accepted, including another
writer's changes. This adds no poller, persisted revision or backend authority.
The cursor negative control retained32PASS/2expectedFAIL; final controller34PASS,
view28PASS and Home29PASS are included in the final web suite.

Missing update/language/accent/system-theme/telemetry/performance/cache/import/
reset-all services remain clearly planned. The same verified-idle owned preview
was gracefully retired and relaunched; current runtime9856/Edge4520
serves all260 public assets from source. No forced or installed-app stop, new
portable package or production/test-bundle replacement. Verification issued no
physical command.
Normal configured startup remains explicitly approved. Open SYSTEM > Settings.

Evidence: existing build/p8-home-preview-20261215, settings-before.json (1,825 known
public inputs), settings-ordering-before.json (two additional exact beforetexts),
settings-node-accepted-final.json, settings-assets-final.json,
browser-settings-2026-12-17T13-20-35-512Z/result.json, settings-preview-assets.json,
settings-final-result.json and settings-owned.patch. See the
[Original/API review](P8_SETTINGS_ORIGINAL_REVIEW.md). Original-comparison screenshots
are isolated fixtures. Failed registry-ID and browser preparation receipts remain;
no failed execution was relabeled PASS. Core/default UI, prior P8, private data,
licenses/SDK/designs, production/three test bundles and complete Git history remain.
Owner visual review is next; no following screen, cleanup/publication/release/P9.

## Current Original10 MCP and SDK - functional preview ready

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

Private executable paths, generated setup and unrelated AI profile/token data never
enter public schemas, layouts or logs. A captured opaque selection guards each
review against path changes/ABA; rejected edits cannot execute the previous target.
Tests require explicit trust confirmation and the existing authenticated backend.
Reported name/existence is not binary authentication; local test PASS is not actual
Codex/Gemini verification. All three diagnostic stages and partial failures stay
distinct. Unrecognized tool names never register actions. Native picker cancellation
and caller timeout do not prove native/process completion; retained owners remain.

The first browser run exposed a 17px action icon, corrected to shared 18px. Independent
review reproduced an open private trust dialog surviving access expiry; RED retained,
then cleared path/trust and closed the dialog on disconnect (23 focused PASS).
A separate compact-browser preparation expected offscreen actions to be visible;
the corrected fixture scrolls them into view before measuring, retaining hit tests.
All failed receipts remain intact. No successful P7/migration suites were repeated.

Verified idle owned preview 22616 retired through authenticated graceful shutdown;
runtime 17760 and visible Edge 4520 now serve all 256 assets byte-for-byte from source.
The same launch-preview.bat/output/cache is reused, with no new portable EXE/ZIP.
No installed app was stopped. Normal configured startup remains explicitly approved;
verification issued no physical action. Open BUILD > MCP and SDK for owner review.

Evidence/rollback: existing build/p8-home-preview-20261215, mcp-before.json (1,817
known public inputs), mcp-node-accepted-final.json, mcp-assets-final.json,
browser-mcp-2026-12-17T12-57-53-614Z/result.json, mcp-preview-relaunch.json,
mcp-preview-assets.json, mcp-final-result.json and mcp-owned.patch. See the
[Original/API review](P8_MCP_ORIGINAL_REVIEW.md). Core/default UI, all prior P8 pages,
private data, SDK/licenses/Originals, production/three test bundles and Git history
are preserved. Next gate is owner visual review; no following screen, new backend,
dependency/permission, cleanup, Git publication, release or P9.

## Current Protocols and Adapters - Original09 functional preview ready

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

All seven existing gateway URLs stay private to the controller and explicit
review. Whole-record save preserves untouched values, query/path spaces and
storage warnings. The original editor baseline survives Refresh/conflict; repeated
Save cannot silently rebase an old draft. A pre-save GET detects some conflicts,
but the backend has no atomic CAS. Failed writes reconcile saved state once and
never auto-retry. Sensor Test projects only validated moisture; scale Read uses
the same ResourceRegistry. Hardware enumeration is explicit, not a mount GET.

NFC opens its existing Home controls (configured gateway or native PC/SC UID).
Camera/Audio/Chat/Extension/Resource entries open their already functional P8
owners. Serial/RFCOMM selected metadata CLI clients are correctly recorded as
existing; an HTTP/UI channel opener is absent. Generic drivers, mappings, streams,
versions and running states are not fabricated. No capture or tag read on mount.

Path/hash/port/idle-verified owned preview12360 gracefully retired through the
existing authenticated shutdown command; no force or installed-app stop. Runtime
22616 and visible Edge4520 now serve all252 public assets byte-for-byte from source.
Same launcher/output/cache, no new portable EXE/ZIP. Normal configured startup
remains explicitly approved; verification issued no physical action. Open BUILD >
Protocols and Adapters in the running preview. Owner visual review is next.

Evidence/rollback: existing build/p8-home-preview-20261215, protocols-before.json
(1,807 known public inputs), protocols-node-accepted-final.json,
protocols-assets-final.json, browser-protocols-2026-12-17T12-22-23-693Z/result.json,
protocols-preview-relaunch.json, protocols-preview-assets.json and
protocols-owned.patch. See [Original/API review](P8_PROTOCOLS_ORIGINAL_REVIEW.md).
Initial controller/editor regressions, fixture preparation/diagnostic failures
and dialog theme/scroll findings remain recorded with corrected runs. Preserve
previous P8/Core/default UI, private data, all three test bundles, SDK/licenses/
Originals, Git HEAD/index and history. No following screen, cleanup, publication,
release or P9 in this slice.

## Current Extension Center - functional original08 and local preview ready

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

The single ResourceRegistry remains the parent feed's sole active-page subscriber;
Extension Center receives its existing bounded callback, without another poll or
authority. Numeric Read/valid paired Remove use complete current runtime selection
fences. Existing identity Test and invalid-grant/pending-Pair repair Remove retain
their older global-slot API limits; no new server-side atomic guarantee is claimed.
Failed save/reconciliation never becomes durable revoke success. Saved values,
latest failures, source time and SIMULATED labels remain separate.

Our path/hash/port-verified idle preview30432 was gracefully requested to stop;
no force or installed-app stop. Runtime12360 and visible Edge4520 now serve all247
public assets byte-for-byte from current source. Same launch-preview.bat and local
output, approved compiler/shared cache; no portable EXE/ZIP was generated. Normal
configured startup remains explicitly approved; no tool-triggered physical action
was executed. The window is running: BUILD > Extension Center.

Evidence/rollback: existing build/p8-home-preview-20261215, extension-center-before.json,
extension-center-node-final-source.json, extension-center-assets-final.json,
browser-extensions-2026-12-17T11-47-18-282Z/result.json, extension-center-preview-assets.json,
extension-center-preview-relaunch.json and extension-center-owned.patch. See
[Extension Center review](P8_EXTENSIONS_ORIGINAL_REVIEW.md) for API coverage,
security limits and Original/current comparison. Reverse only matched owned
hunks/new modules together, preserving previous P8/Core/default UI/private data,
SDK/licenses/Originals, binaries/test bundles and all Git history. No following
screen, cleanup, Git publication, release or P9. Owner visual review is next.

## Current Resource typography correction - local preview updated

17 December 2026. Maintainer rejected Resource Registry text being smaller than
Audio and Calls. The family was already inherited consistently; Resource-only
compact overrides shrank main tabs14->11px and some detail/caption text to9px.
Shared semantic type/icon tokens now drive page tabs, commands, controls and
readable table/secondary text. Main tabs14px/icons20px, detail tabs12px/icons18px,
table13px and secondary/control text12px. Audio/Camera tab token substitutions
preserve their prior computed sizes; accepted sidebar/title sizes stay intact.

Short clients wrap/scroll instead of shrinking text. Status words stay on one
line; filters/quick actions adapt, details keep accessible scrolling tabs and
inspector scrolling. Assistant clearance includes visible quick actions and the
peer chooser. Trusted widgets/schema/layout/actions/feed/Core and backend logic
are unchanged. This is visual consistency, not a second UI implementation.

PASS21 isolated Edge groups, including all20 existing Resource/interaction/height
checks plus computed typography parity at1366x768/1280x720/1024x600 in both themes.
Six type samples,42 geometry samples,20 fixture screenshots; all243 runtime asset
hashes frozen. Initial14px primary versus measured15px Audio failure retained;
visual review additionally caught wrapped status words and assistant overlap,
then stronger nowrap/clearance checks passed. In-app browser connection still
failed before JS; the existing isolated Edge fixture was used without new tools.
No fresh full Node/P7/migration/hostedCI or physical acceptance is claimed.

The prior owned preview PID5904 was path/hash/idle verified, then gracefully
requested shutdown through the existing authenticated CLI; no force-stop or
installed app stop. New runtime PID30432 and visible Edge window4520 serve the
current HTML and all six changed CSS assets byte-for-byte. Same launcher/output,
shared user cache; no portable EXE/ZIP, permission/dependency/backend or following
screen was created. Passive preflight retained only busy/idle flags, no tokens,
message bodies, names or readings. Normal configured startup remains as approved.

Evidence/rollback: existing P8 evidence root, `resource-type-before.json`,
`resource-type-browser.before.cjs`, `resource-type-preview-relaunch.json`,
`resource-type-preview-assets.json` and `browser-resources-2026-12-17T10-56-40-892Z/result.json`.
See updated [Resource review](P8_RESOURCES_ORIGINAL_REVIEW.md) and original/current
comparison. Reverse only matched type/document/harness hunks; preserve loader,
prior P8 work, private data, production/test artifacts, Git history, historical8/8
and deferred integrations. Current hostedCI/physical NOTRUN. Next: owner visual
review of the refreshed preview. No cleanup, Git publication, release or P9.

## Current local P8 preview - running on this Windows computer

17 December 2026. Maintainer correction: show the current interactive UI locally
first. Do not generate a portable test EXE/ZIP for each UI iteration; those bundles
are for separately requested physical tests. Existing test packages stay intact.
Started the existing `launch-preview.bat` with normal configured startup services
under the prior explicit authorization. Runtime PID5904 owns43880/43889; Edge
PID4520 has the visible NearMitra Dynamic UI preview window. Current public HTML
and Resource JS/CSS served on43880 match source byte-for-byte. No authenticated
API/private data, pairing/capture/call or consent action was invoked by tools.

Command: `.\launch-preview.bat`; local URL `http://127.0.0.1:43880/p8.html`.
Choose BUILD -> Resource Registry. The existing preview output is rebuilt in
place; production binaries and all earlier transferable bundles are unchanged.
Launcher reuses the normal per-user Go cache instead of growing a second cache
on the project drive. An occupied runtime still receives a safe authenticated
attach attempt; exit its tray owner explicitly before expecting source updates.
No installed app was stopped and no new portable package was created.

Resource requests now show one retained compact loader in the existing status
space, driven only by actual pending/check/scale state. It survives row rebuilds,
hides at idle, preserves layout height, deduplicates live announcements and
retires visibility listeners. Shared refresh/call/sharing feedback stays reused.
Focused Resource view16/0 PASS; loader RED14PASS/2expectedFAIL and unsupported-icon
preparation failure remain recorded. Earlier1275 Node/20 isolated Edge and scoped
asset evidence retain their source epoch; full P7/migration/hostedCI/physical
checks were not repeated or relabeled. Existing historical8/8/deferred gates stay.

Evidence/rollback: existing P8 evidence root, `local-preview-launch-before.json`,
`local-preview-20261217-161028.json`, `local-preview-running-20261217.json` and
`resource-local-preview-loader-owned.patch`/ownership/focused receipts. Reverse
only these owned launcher/document/loader hunks; preserve cumulative P8, private
data and history. Next: owner interaction/visual review of the running UI. No
following screen, cleanup, Git publication, release or P9.

## Current Resource Registry and laptop height fixes - local validation PASS

17 December 2026. The maintainer requested useful device lists on smaller Windows
laptops, compact lower actions/professional dialogs and the first BUILD original.
Resource Registry now uses five trusted schema widgets and a customizable layout.
It shares the existing saved feed and directly connects selected-peer checks,
scale, simulator enable/Test, explicit local-model metadata, selected numeric
adapter read/revoke and reviewed one-shot Job reads. No new backend/permission/
dependency/provider/poll or generic catalog/sharing authority. Missing generic
registration/CRUD stays planned; actual pairing/extension configuration remains
reachable through existing owners. Core/default UI and prior screens stay intact.

PASS1,275 Node/107webfiles;20 isolated Edge groups/42 geometry observations in both
themes at1366x768/1280x720/1024x600, plus original-size captures;4 secure Go asset
checks per exact1.26.12/minimum1.25.0. Browser inputs are local fixtures, never
fabricated live data. Audio list232-247px, compact six-action card, visible End,
bounded dialog headers/actions and assistant clearance are checked. Standalone
minimum900x560 respects the OS work area; smaller work areas have scroll guidance.
No physical/device/WASAPI/deployed/screen-reader certification is claimed.

Resource errors survive passive saved refreshes without promoting prior values;
late older snapshots cannot undo scale/simulator revisions. Raw errors and private
Job approval tokens stay out of widgets. Complete current selection is acquired
before numeric read/revoke and atomically checked by the existing backend; row-
render generation continuity and a new atomic select-and-check are not claimed.
Actual raw peer serialization is respected without changing a Go wire field.
Job execute/follow-up HTTP/network errors now retain per-row uncertainty; late
responses after stop/revoke cannot claim acceptance. Consumed review dialogs
close and restore focus, requiring fresh approval for retry. Job RED4/GREEN37
and dialog RED1/GREEN14 are retained; final browser includes those real flows.
The generated-build ignore rule now permits only the Windows pages/build source
directory while binary/private negative controls stay ignored. Concurrent unrelated
website additions are preserved and outside this acceptance.

Evidence/rollback: `build/p8-home-preview-20261215/before-resource-registry/`,
`resource-registry-job-final-result.json` and
`browser-resources-2026-12-17T10-32-08-518Z/result.json`. Initial browser preparation,
missing shell whitelist, invalid Job fixture,152px list/cropped actions and
failure-latch RED4 remain recorded; corrected gates passed without weakening them.
See [Resource Registry review](P8_RESOURCES_ORIGINAL_REVIEW.md) and its comparison.
Updated private test bundle PASS: `build/windows/testing/20261217-160345-8cf2d6/`,
36 files; EXE16,848,384bytes / ZIP7,363,960bytes. EXE SHA256
`e01fd551b0232463bd6ecc10187d15cca1621eefe00025e97dc4ff1c566fae24`; ZIP
`9842ae84423e9470a1abc1cadb9e4659825fc1f312c890bf28d7b772b9f57d5b`.
546 selected public build inputs/1,461 accepted app inputs match. Three isolated
entry tests, negative-mode exit2/no profile startup, actual PE64 GUI/DPI/icon/
unsigned checks and ZIP byte/license allowlist PASS. No normal app was launched.
Both earlier private bundles and production/preview outputs remain preserved;
use the new package on both laptops after exiting the older tray owner. Current
hostedCI NOTRUN; historical8/8 and all
deferred identity/Android/WAN/ZIP/hardware/integration gates retain scope. No user
process stopped, physical action, cleanup, Git stage/commit/push/merge/release/P9
or following BUILD screen. Next: owner visual/manual review of this screen.

## Current build cleanup - 2.871GB regenerable artifacts removed safely

17 December 2026. The maintainer requested the EXE path and deletion of unnecessary
old testing artifacts. Removed24 exact verified roots: preview Go cache, two
pre-P8 compiler caches and21 legacy root Flutter/plugin/CMake/test-asset trees.
31,745 files /2,871,167,638 logical bytes removed; observed drive free space is now
10,038,480,896 bytes (9.349GiB). The former cache-retention wording is superseded
only for those regenerable bytes; beforecopies, graphs and unique evidence stay.

PASS: exact resolved build containment, no reparse/tracked files, unchanged
metadata, idle compiler/build tools and exclusive-open checks.588 accepted
application inputs,8 protected artifact/index hashes and ancestors1832088/d848020
preserved. No private profiles/keys/data, APKs/releases, tools, current/preview
binaries, test EXE/ZIP, logs/screenshots/acceptance/rollback/compatibility inputs
removed. No process stopped, ACL/global configuration changed or Git publication.
No application tests/builds repeated; current hostedCI NOTRUN, historical8/8 and
all deferred integrations retain status. Future source builds can recreate caches;
running the test EXE itself does not require them.

EXE remains `build/windows/testing/20261217-142422-10e81f/NearMitra-P8-Windows-x64/NearMitra-P8-Test.exe`.
See [updated build audit](BUILD_DIRECTORY_AUDIT.md); exact manifest/result and
preservation are in `build/p8-home-preview-20261215/audit-output/` with prefix
`cleanup-regenerable-20261217-`. Matched document beforecopies are in
`before-cleanup-20261217/`. No new screen/P9 or physical activation.

## Current private P8 Windows test package - built; physical trials pending

17 December 2026. The maintainer requested a transferable EXE for two Windows
laptops and the existing Android companion. The current Camera/Audio/P8 desktop
is packaged under `build/windows/testing/20261217-142422-10e81f/` as
`NearMitra-P8-Windows-x64.zip` (7,335,701 bytes) with a 16,734,720-byte
`NearMitra-P8-Test.exe`, LAN launcher, manual checklist, manifest, SHA256 sums,
root GPL license, all23 existing Go license/patent texts and Fluent/SDK provenance.
This is an unsigned private x64 test artifact, not an installer or release.

Only this artifact uses Go overlays: the existing P8 entry defaults ON for desktop
startup, while headless/CLI and invalid combinations retain their contracts; the
ignored owner-only WAN init is replaced with `package wan`. No private file was
read/copied/hashed for packaging. Original entry source/private configuration,
production/default binaries and preview PID35404 remain unchanged. The launcher
clears the Firebase environment override only for its child; existing profile
settings/services/schedules still apply. Users must keep their own identity/data
profiles and may turn saved WAN OFF for the LAN baseline; profile isolation and
zero Internet traffic are not claimed.

PASS: approved exactGo1.26.12/amd64v1/CGO0 offline build, selected graph/input guard,
3 focused entry/private-default tests, actual loader invalid-mode exit2 before
startup with no profile-file change, ZIP CRC/byte hashes and original binary/index/
HEAD preservation. Independent PE inspection confirms x64 GUI, embedded icons,
PerMonitorV2 DPI, no elevation request and Authenticode NotSigned; static imports
contain only kernel32.dll.542 selected public-or-replacement application inputs frozen;
accepted Camera/UI application inputs remain byte-identical. This is not a new
full-repository regression epoch. The initial sandboxed Go-cache AccessDenied
preparation receipt remains; the approved cache-access build passed. Completed
P7/migration/737Node/browser tests were not repeated for packaging.

EXE SHA256 `5cbcade0debd0e801c5d1132c4b7d8a6c11b085798554236b1a2d038449b3fb8`.
ZIP SHA256 `9f81b1917a89d0c275c29bc6a036056be912051e078b5ab6d9c1f8f8935a96d0`.
See [physical test guide](../guides/windows/P8_PHYSICAL_TESTING.md) for extraction,
exact IP pairing, existing Private/LocalSubnet program-firewall scope and the
A/B/Android pairwise matrix. Three devices can be discovered; media remains one
peer/session at a time. Actual Windows/Android/physical interoperability NOT RUN.
No automatic pairing/capture/firewall/install/Android rebuild/signing occurred.
Current hostedCI NOTRUN, historical8/8 and deferred identity/Android/WAN/ZIP/
hardware/deployed gates retain their actual status. No next screen/P9 or Git
staging/commit/push/merge/release. Rebuild recipe:
`python scripts/windows/build-p8-test-package.py`; evidence/rollback beforecopies
and command outputs are in that package run's `evidence/` directory. Older blocks
below describe their dated source epochs.

## Current Camera and Screen - direct functional module; preview running

17 December 2026. The maintainer rejected Camera's old-controller handoffs. All
existing supported camera operations now run directly inside its six trusted P8
widgets and themed setup/settings/storage dialogs. Selected Start uses the exact
source; local capture explicitly requests camera+microphone. Local/remote live
video, mic mute, local camera enumeration/switch, remote switch/torch/mic requests,
Stop/reconnect/fullscreen, raw snapshots/recordings/folder and existing visual
filters/foreground box pilot operate without opening index.html. Explicit pixel
choices/reset also update the existing `/api/cctv/filter` metadata owner.

Screen/call controls stay inside Camera and reuse the SAME global AudioMedia and
SignalFeed: video-call setup, current call controls and connected-call display
picker. Other Device never opens this PC's picker; its owner must start sharing.
Approved incoming video reuses the single original consent session. No capture,
recording, upload, model query, Explorer or picker starts on mount/tab/layout.
Default UI/Core, Audio/global notifications, prior screens and exact authority
remain preserved. No new backend/dependency/permission or competing media feed.

Stop immediately closes actual camera tracks/PC while retaining recorder chunks,
upload/body/permission/delivery cleanup until actual completion. Exact identity,
PC/track/stream/received-time and post-permission guards fence stale work. A later
Stop cancels pending reconnect. Failed cleanup blocks fresh capture across Camera
and Audio; busy/uncertain never becomes completed. Reset Appearance is passive
presentation; Reconnect explicitly restarts capture. Actual default AudioWireless
binding, local mic and direction regressions are covered; failed receipts remain.

PASS737 affected Node/64files,21 isolated Edge direct Camera checks+6 clean
approval checks;4 secure asset/order checks per exactGo1.26.12/minimum1.25.0.
Current Home/Chat/Audio preservation is recorded in the final receipt. Browser
media/PC/recorder inputs are isolated fixtures; physical camera/phone/WASAPI,
actual device interoperability, deployed and screen-reader certification NOT RUN.
Current hostedCI NOTRUN; historical8/8, remote settings and all deferred Android/
identity/WAN/ZIP/hardware/integration requirements retain their actual status.

Generic multi-camera/catalog/broadcast/view-link/storage-library backends remain
planned. Saved media observations are current-window only, not a disk catalog.
Pixel effects do not diagnose objects/health/temperature; foreground crossings
remain unverified. Existing RAM-backed recording/upload behavior is retained,
without imposing a new recording quota or claiming a hard RAM/capacity bound.

Running preview PID35404, `http://127.0.0.1:43880/p8.html` > Camera and Screen;
Go1.26.12 SHA256 `fd9c79c76ec7dee4b043b9c759b3c5ab4379a5b4ae72b65a0cb9ab17f65d6418`.
Only exact owned previews31332/11440/35412 were stopped gracefully. Production
binaries/private configuration/SDK/licenses/Git history stay unchanged. Evidence:
`build/p8-home-preview-20261215/camera-functional-final-result.json`; rollback
`before-camera-functional`. See [direct Camera review](P8_CAMERA_ORIGINAL_REVIEW.md).
Next: visual/manual review of this running module, no following screen or P9.
No cleanup/staging/commit/push/merge/release. Older blocks retain dated epochs.

## Current Audio feedback - direct selected calls and global notices, preview running

17 December 2026. Selected-device Voice/Video/Listen/New Call now dispatch directly
through the existing exact target; only an absent/local target opens the chooser.
A reusable activity component renders actual permission/calling/ringing/connected
and sharing phases. Directional audio flow requires the real existing engine's
live state. Explicit clicked refresh controls animate only while their owned
request is pending. Both themes, hidden views and reduced/forced-color motion
rules are preserved; no decorative animation claims measured audio activity.

One global bottom-right notification component displays current call, message and
media/audio request observations across the existing P8 screens. Calls name the
reported device and offer explicit Answer/Decline through the same call owner.
Message Open binds the exact known or saved conversation; offline history stays
read-only, changed identities cannot redirect it, unresolved targets have no Open
action, and failed/busy navigation retains the notice. Presentation dismissal
never declines or approves a request. No focus stealing, OS notification/sound
permission or automatic capture/playback/call is added.

Reuse the single shared state observation, SignalFeed, call/wireless and incoming
consent owners. A necessary opt-in read-only `chat_notices` projection rides the
SAME authenticated state route and cached history: newest64 incoming non-AI
metadata only, no message body/attachment, independent revision and quiet initial
baseline. The old oldest-first128 page cannot see arrivals in longer histories.
This bounded observation window is not a durable event journal, complete unread
count or new send/control endpoint/store/provider/permission. Defaults and history
continuations retain their existing contracts.

A real browser regression exposed immediate Home > wireless Review > Decline
being rejected until the new page refresh. Corrected by projecting the already
connected global owner when Audio activates; new calls still need fresh exact
source refs. The failed browser receipt and its held-page-state regression remain.
PASS:645 Node/60files;21 isolated Edge functional checks plus3 clean approval
capture checks on identical UI assets; Go1.26.12 normal/race/minimum1.25.0 each27
notice/history tests, zero race warnings;4 secure asset/order checks per compiler.
Current Home28/Chat32/Camera21 preservation also PASS after narrow passive-feed
fixture/global-bell expectation updates. Bell focus skips hidden controls and
Escape/dismiss returns to the bell; no weakening of consent or private-body checks.
Hardware/phone/native WASAPI/deployed/screen-reader certification was NOT RUN.

Updated owned preview PID31332, `http://127.0.0.1:43880/p8.html` > Audio and Calls,
Go1.26.12 SHA256 `607c527ffd304957bff903084437df2145579f16584d5965b31ac20509604994`;
59 served assets match current source and authenticated desktop status is OK.
Only exact owned previews18956/4568 were stopped gracefully. Production outputs/Core/
default UI/private data/SDK/licenses/Git history remain preserved. Current hosted
CI NOT RUN; historical8/8 and all deferred integrations keep their prior status.
See [Audio review](P8_AUDIO_ORIGINAL_REVIEW.md); evidence/owned rollback under
`build/p8-home-preview-20261215/audio-feedback-*` and `before-audio-feedback`.
No cleanup/staging/commit/push/merge/release/P9/following screen. Earlier dated
checkpoints below retain their actual source epochs and outcomes.

## Current Audio and Calls - direct functional P8 controls, preview running

17 December 2026. The maintainer explicitly rejected legacy Audio UI handoffs and
authorized all existing Audio/Calls functionality inside this P8 module. That direct
integration is implemented. Voice/video/listen/broadcast, Answer/Decline, actual
local/remote media, track mute, PTT hold/release, speaker/playback, camera/screen,
mic selection/test/Stop, native/tab/system/mixed PC audio, phone microphone,
wireless approval/mute/volume/Stop and the existing activity workflow now operate
inside the new seven-widget screen and its theme-aware native dialogs. The
production Audio composition has no legacy navigation port. Prior handoff-only
acceptance below is historical and does not describe the current Audio module.

Reuse actual NearbyCall, SignalFeed, AudioCapture, NativeAudio and WirelessAudio
engines and authenticated existing APIs; no duplicate backend/permission owner,
new dependency/protocol or Core change. Opaque refs retain exact known targets,
including explicitly selected offline/LAN routes under existing compatibility.
New setup rechecks identity after OS permission and before invitation/audio offer;
meaningful late-target RED retained, corrected voice/incoming/wireless tests PASS.
Current-owner actions never adopt another selection. Stop cancels actual tracks,
retains pending permission/body/stats/context/delivery cleanup and reports remote
uncertainty honestly. Both incoming dialogs default to Decline; hidden-control focus
RED and browser failures remain. PTT releases on key/pointer cancellation and blur.

Actual RMS/dBFS and RTP bytes/levels are shown only when measured. History records
observed calls in this window only; no seeded/durable/universal history claim.
Windows output selection chooses native capture endpoint, not a browser sink.
Missing group/scheduling/general recording/mixer backends remain planned. No
reference data/capture/playback/call is activated by mounting, tabs or layout edits.

PASS:564 affected Node/55files;26 actual isolated Edge direct-flow checks plus6
focused dialog/theme/1671/900px checks; Home28/Chat32/Camera21 preservation.4 secure
asset/order checks per exactGo1.26.12/minimum1.25.0. Final preview Go1.26.12,
PID18956, desktop/ok;54 served assets equal source; SHA256 `0ab5813762783d26e65b4dc416812a94832b83474a5cb56d0fca23c2a502deeb`.
Only verified owned development previews6120 and14952 were stopped gracefully;
production binaries/private configs/Core/default UI/SDK/licenses/history preserved.
No actual microphone/call/playback/hardware/phone interoperability was automated;
media/browser tests use isolated injected devices and existing-API fixtures.
Current hostedCI NOT RUN; historical8/8 and all deferred integration gates unchanged.

Open `http://127.0.0.1:43880/p8.html` > CONNECT > Audio and Calls, or use
`launch-preview.bat`. Review New Call and Audio Settings directly in P8. Evidence:
`build/p8-home-preview-20261215/audio-functional-final-result.json`, rollback under
`before-audio-functional`/owned new-module hashes. See [direct Audio review](P8_AUDIO_ORIGINAL_REVIEW.md).
No cleanup/staging/commit/push/merge/release/P9/following screen. Running visual and
real-device user review is next; earlier dated blocks retain their source epochs.

## Current CONNECT Audio and Calls - running preview ready for review

17 December 2026. Continuing the authorized next CONNECT original after Camera.
Audio and Calls now has seven trusted schema-bound widgets, six tabs and the
original three-column arrangement. Calls/devices, quick actions, the participant
control stage, routing, explicit Windows outputs and planned group-call panels
reuse the modular registry/schema/layout. Default calls-list width28% (22-35%),
optional order/visibility, undo/redo and revision-safe save remain customizable.
Both themes, the icon rail, single-line title and900px canvas are checked.

Existing call/video, mic/PTT, screen, PC/phone audio, output, workflow, settings
and history remain reachable through fixed explicit visible controller handoffs.
Current-call controls do not inherit an unrelated selected peer. One shared feed
supplies accepted passive WASAPI activity; Windows output enumeration requires
explicit Refresh. No capture/playback/call on mount, duplicate owner, new backend,
permission or dependency. Missing group/mixer/scheduling/general audio recording
stay planned; no reference people/history/levels/E2E or counts become live data.

PASS:497 affected Node/53files;20 Audio functional and7 targeted visual/geometry
checks in isolated real Edge;28 Home/21 Camera/32 Chat preservation;4 secure Go
asset/order checks on each exact Go1.26.12 and minimum1.25.0. Initial registry-name,
icon-size and source-order failures plus Edge preparation AccessDenied are retained;
corrected runs passed. The900px title-wrap correction passed both-theme checks.
These are scoped UI gates, not full P7/migration/race/physical/deployed acceptance.
Current hostedCI NOT RUN; historical8/8, remote settings and all deferred integration
requirements remain unchanged.

The prior preview process was absent and ports free; no user app was stopped.
Only the development preview output rebuilt with approvedGo1.26.12. Current owned
PID22608, desktop/ok,46 served assets match source; SHA256 `a9faeb55ccbb10c6e99e6ed0fc0547317ebe79d07be2d393535327dddd503e46`.
Open `http://127.0.0.1:43880/p8.html` > CONNECT > Audio and Calls; reusable
`launch-preview.bat` remains. Production outputs, Core/SDK/licenses/private data,
staged content/history/checkpoints1832088/d848020 remain preserved. Evidence/rollback:
`build/p8-home-preview-20261215/before-audio`, `audio-final-result.json` and
[Audio review](P8_AUDIO_ORIGINAL_REVIEW.md). Running visual approval is next.
No cleanup, staging/commit/push/merge/release/P9 or following-screen implementation.
Earlier blocks retain their original dated source epochs.

## Current CONNECT Camera and Screen - running preview ready for review

16 December 2026. Maintainer authorized the next original after Chat. Camera and
Screen now has six trusted schema-bound widgets: tabs/summaries, device camera
controls, quick actions, screen sharing, layout choices and reported sessions.
Original05 geometry, both themes, existing sidebar/icons and compact one-line title
are retained. The default60% camera area and right-panel order/visibility are
customizable with the existing closed layout record/editor/undo/revision handling.

Existing camera/snapshot/recording/settings/recordings controls remain functional
through explicit exact-target visible handoffs. Screen Share correctly opens the
existing Audio/Calls flow and retains connected-call/OS-picker requirements. New
grid placeholders do not fabricate live tracks, camera catalogs, FPS/storage or
recording lists. Backend owner flags are scoped separately from browser media.
No capture on page/layout/import; no new backend, authority, media owner or feed.
All prior screens/default UI/Core stay. Source24 bound preserves exact selected
Home targets; meaningful RED fixed selection beyond that bound. Initial profile/
fixture failures and the corrected Quick Actions height regression are retained.

PASS:443 affected Node/51files;21 actual Camera Edge;3 clean geometry/dark/light
checks;28 Home and32 Chat preservation;4 secure Go asset/order checks on each exact
Go1.26.12 and minimum1.25.0. These are scoped UI layers, not fresh P7/migration,
full application/race, physical/deployed or hosted-CI certification. Current hosted
CI NOT RUN; historical8/8, remote settings and deferred integrations unchanged.

Only exact owned preview26520 retired gracefully/exit0; same development output
rebuilt Go1.26.12. Current PID5088 desktop/ok,42 served assets match source; SHA256
`e908acd1c15d6342b10672c3a58214d7b6275bc317857e3c8eaeb79eb1de213d`.
Open `http://127.0.0.1:43880/p8.html` > CONNECT > Camera and Screen. Existing
`launch-preview.bat` remains. Production outputs, Chat backend, Core/SDK/private
data/index/history/checkpoints preserved. Evidence/rollback reuse
`build/p8-home-preview-20261215/before-camera`; see [Camera review](P8_CAMERA_ORIGINAL_REVIEW.md)
and `camera-final-result.json`. No cleanup/commit/push/merge/release/P9. Running
Camera visual review is next; no Audio and Calls redesign started. Earlier status
blocks below retain their original dated source epochs.

## Current Chat/Files refinement - connected preview ready for visual review

16 December 2026. The selected-peer file pane now has independent tabs and a
hide/show control; neither changes the main thread/composer. Narrower aside,
shared Home avatars, stable conversation rows and three-dot pin/remove menus
preserve exact targets. All shows saved/explicit conversations; Devices exposes
available peers. Remove hides the local list entry, retains messages/pairing and
restores it on new incoming content. Clear chat is deny-first confirmed and uses
atomic explicit IDs plus the accepted history revision; stale identities, arrivals,
replayed confirmations and failed persistence never broaden or claim deletion.

One reusable attachment menu supports files/media/audio selection, multi-file
upload and file/folder drop through authenticated retained owners. Composer starts
at one line, grows to three, keeps emoji inside and has no horizontal thread bar.
Initial selection follows latest; sender/text stay in the bubble, time/status and
sent/delivery ticks below. Working full-text Copy, reply/reactions, unread/typing,
legacy advanced handoffs, original UI and Core remain. Quiet pattern and actual
byte/speed/ETA progress respect themes/motion. Cancel targets an ephemeral exact
owner and retains cleanup uncertainty; Pause is disabled because the existing
wire/deadlines have no safe pause/resume agreement. No fake read receipts/recording.

Final PASS:410 Node/49files,32 actual Edge Chat,28 Home preservation and2 clean
captures; affected UI+transfer504 normal and504 race/zero warnings; exactminimum
focused33; affected vet0. Earlier four-package573 normal/race and Core109excluded
paths/118method cases under three authority states remain scoped executed checks.
Review reproduced/fixed source/archive cancellation cleanup reporting, quadratic
folder-path validation and attachment identity re-lookup. Original RED/failures,
fixture corrections and allocation limits are preserved; no full P7/migration rerun.

Only exact owned prior preview25456 was gracefully stopped, exit0; same development
output rebuilt with approvedGo1.26.12. Current owned PID26520, desktop/ok,37 served
assets equal source; SHA256 `85e995342d71b41fb5fd419934b61c4cd91102b89dafd31328ed17e743e99c7a`.
Open `http://127.0.0.1:43880/p8.html` > CONNECT > Chat and Files, or double-click
`launch-preview.bat`. Production binaries/pins/SDK234/private data/history remain.
Index has no staged changes. Hosted CI current epoch NOT RUN; historical8/8,
remote settings and deferred integrations unchanged. No cleanup/push/merge/release/
P9/next screen. Evidence/rollback: `build/p8-home-preview-20261215/before-chat-refinement`
and `chat-refinement-final-result.json`; [Chat review](P8_CHAT_ORIGINAL_REVIEW.md).
Earlier status blocks below are historical checkpoints. Visual approval is next.

## Current Chat polish - running preview updated; visual review next

16 December 2026. Maintainer-requested Chat/sidebar/assistant corrections are
implemented through existing trusted widgets, presentation layouts and shared
components. Discovery order no longer reorders accepted conversation rows. New
default list width22% and a narrower aside give the thread more space; saved v1
layouts22-35% remain valid and are not overwritten. Rows retain identity/scroll,
safe existing avatars, compact previews and bare session pin icons.

Message actions appear on hover/focus, right-click or touch long press. Reply,
six existing reactions and full accepted-text Copy use fixed opaque references;
advanced Forward/attachment controls still use the visible existing handoff.
Existing read-marker IDs and exact peer typing drive unread counts/typing bubbles.
Typing sends only after explicit input, throttled/coalesced through the existing
target-bound control, with one retained request/intent and timer cleanup. The
voice/audio chooser sends an existing user-selected audio file. New microphone
recording and per-message deletion are NOT implemented; the disabled delete item
cannot clear history. No new backend/authority/capture/dependency is introduced.

A shared source-owned curved cyan/blue SVG accent and48px colorful assistant
respect both themes, hidden documents, reduced motion and forced colors. Accepted
sidebar scale/collapse behavior and assistant dialog ownership remain. Seven new
custom passive glyphs use the existing offline centralized icon compiler; pinned
Microsoft/license files remain unchanged. All visual sample data stays isolated.

PASS:281 affected Node,24 actual Edge Chat,28 Home preservation,2 clean dark/light
captures;4 icon-compiler tests and4 Go asset/order/security checks on each approved
exact compiler. These are scoped executions, not a new full regression/race run.
Preserve initial expectation failures and the later real duplicate-error-toast
regression: it obscured a subsequent uncertain-send click. Send errors now stay
in the existing composer notice; Copy denial alone uses its separate feedback.
Its focused regression and final browser checks PASS; failed receipts remain.
Browser skill bootstrap still fails before JavaScript (missing sandboxPolicy);
the established isolated Edge/CDP fallback was used, without installing tools.

Only verified task-owned preview PID29592 was gracefully retired (exit0), then
rebuilt with exactGo1.26.12 at the same ignored path. Current owned PID25456,
desktop/ok,31 public served-source hashes match; preview SHA256
`acdb2370d6361d90ac2b095c8bc03b9ff8fb34174c1b670490d4296922aff5bf`.
Open `http://127.0.0.1:43880/p8.html` through the running preview, then CONNECT >
Chat and Files; reusable `launch-preview.bat` remains. Production default/binaries,
Core/SDK/pins/private data/index/history are preserved. Hosted CI current epoch
NOT RUN; historical8/8, remote settings and deferred integrations unchanged.
No cleanup/commit/push/merge/release/P9 or next screen. Evidence/rollback reuse
`build/p8-home-preview-20261215/before-chat-polish`; see
[Chat review](P8_CHAT_ORIGINAL_REVIEW.md) and `chat-polish-final-result.json`.
Visual approval of this running screen remains the next step.

## Current CONNECT Chat and Files - functional presentation ready for review

16 December 2026. The maintainer requested the next CONNECT original. Six trusted
schema-bound widgets now provide conversations, thread/composer, transfer facts
and explicit actions in the shared dynamic shell. Separate Chat projection keeps
message bodies/paths/targets out of Home and saved layouts. One awaited active
subscriber reuses the existing serial state/history feed; no second timer. The
27% default three-column layout is customizable within22-35%, with mandatory
thread/composer and separate bounded persistence. No pointer drag/docking claim.

Native Nearby text, reply/reaction, file/folder chooser and user-selected uploads
use fixed existing authenticated contracts and exact targets. Coherent history,
storage failures, pending/body ownership, retained drafts and delivery uncertainty
remain explicit. Cached name/message/filename search sends no extra requests.
WAN WebRTC/outbox/advanced forward/attachment/full controls retain visible old-
controller handoffs; saving WAN history is never presented as WAN delivery.
Group/shared catalogs remain planned. Actual runtime facts only; no sample data.

261focused Node,17actual Edge Chat and prior-screen preservation gates PASS; exact
counts/receipts are in [Chat review](P8_CHAT_ORIGINAL_REVIEW.md) and
`build/p8-home-preview-20261215/chat-final-result.json`. Four Go asset/order/security
checks pass on each approved exact compiler. Preserve all initial failures and
the search RED/GREEN. Headerless TCP loss controls show browser same-UUID HTTP
retransmission in both legacy-shaped and new paths despite one application fetch;
no end-to-end at-most-once claim. Partial-response loss remains uncertain with
no application retry/fallback. Actual/physical transport guarantees are unchanged.

Updated owned preview is running at `http://127.0.0.1:43880/p8.html`; choose
CONNECT > Chat and Files. Approved compiler rebuild/status/public-source guards
PASS. Original default/binaries/Core/SDK/pins/private data/index/history remain;
evidence/rollback reuse the Home root. Hosted CI current epoch NOT RUN; historical
8/8, remote settings and all deferred integrations unchanged. No P7/migration/full-
app/race rerun, cleanup/commit/push/merge/release/P9. Advanced native parity/final
P8 acceptance are not claimed. Next redesigned screen awaits this visual review.

## Current CONNECT Device Groups - dynamic presentation ready for review

16 December 2026. The maintainer requested the next CONNECT original after
Devices. Eight trusted widgets reproduce the Group list/overview/topology/info/
capabilities/automation/activity arrangement as a customizable default. Tabs,
template-description search, keyboard navigation and separate22-40% layout width,
reorder/hide/undo/redo/cancel/save work through the shared framework. Groups has
its own bounded layout key/lock; Devices v1 remains compatible. No pointer drag/
resize or general docking claim. One shell/feed/consent owner serves all3pages.

The backend audit confirms no production group CRUD/membership/share/join/run/
automation service. These controls/facts remain explicitly planned/unavailable;
no sample group, fake topology, membership store or group permission is invented.
Actual current-view device observations are qualified. Existing individual flows
remain reachable through Devices and its exact-target/permission/consent controls.

Actual browser checks exposed a denied-authority retry-timer gap when media
consent received401 first. The local wrapper already blocked further requests;
typed bounded local-access failure now reaches the controller's existing denied
path and retires the empty retry timer. RED offline!=denied and GREEN retained;
no authority/permission/backend change. Earlier harness media/modal/focus/search
expectation failures remain separate from this actual source fix.

PASS:137 focused Node,19 actual isolated Edge Groups,28 Home and29 Devices checks;
4 Go asset/order/security checks on each exact1.26.12/1.25.0. Both themes/3widths,
keyboard/forced colors, layout conflicts/isolation/single-panel geometry, original
consent ownership and401/no replay are covered. No broad P7/migration/full-app/race
rerun. Hosted CI current epoch NOT RUN; historical8/8/remote settings/deferred
integrations retain their actual status.

Current owned preview is rebuilt/running at `http://127.0.0.1:43880/p8.html`;
choose CONNECT > Device Groups. Authenticated desktop/ok and15public served hashes
match source. Production binaries/Core/SDK/pins/private data/history remain.
Evidence/beforecopies reuse the Home evidence root. No cleanup/commit/push/merge/
release/P9. See [Groups review and comparison](P8_GROUPS_ORIGINAL_REVIEW.md);
next redesigned screen awaits this review. Earlier Devices-only notes are
historical, superseded for this Groups presentation slice only.

## Current CONNECT Devices - functional dynamic screen ready for review

16 December 2026. The maintainer approved moving from Home to the next original
CONNECT screen, Devices. Seven trusted schema-bound widgets compose the reference
counter strip, searchable/filterable inventory, selected device and four overview
panels. Shared shell/themes/icons, one authenticated controller/feed and the same
incoming consent owner survive Home/Devices navigation. Existing Home remains;
the production default UI and independent Core are preserved.

Real existing state/WAN/hardware data supplies source views, list/cards, pins,
selection and honest online/offline/unknown counts. Add Device/Rescan and existing
Chat/File/Screen/Camera/Mic/Call/PC Audio controls are connected through explicit
fixed actions and visible working controllers. Exact media target handoffs survive
polling and clear on identity replacement; no fallback peer or automatic capture.
Missing battery/storage/uptime/groups/session facts stay qualified, not fabricated.

Customize supports bounded panel order/visibility/inventory width, undo/redo,
cancel/reset/save and conflict/quota protection. Only presentation IDs/order/width/
revision persist. Pointer drag/resize and general docking are not claimed. The
Home snapshot still excludes raw peer addresses; Devices uses a separate scoped
projection. New assets are explicitly embedded/whitelisted in dependency order.

PASS:91 focused Node,29 isolated actual Edge Devices checks,28 preserved Home
browser checks and4 asset/security checks on each exactGo1.26.12/1.25.0. Browser
checks cover both themes/three widths, keyboard/forced colors/motion, layout
conflict/poison/quota, stale targets, existing controller handoffs,401/no replay
and one retained deny-first consent lease without capture. Initial preparation,
fixture and actual editor-layering failures remain recorded. No broad P7/migration
or full-app regression/race rerun. Hosted CI current epoch NOT RUN; historical8/8,
remote settings and deferred integrations retain their actual status.

The rebuilt owned interactive preview is running at
`http://127.0.0.1:43880/p8.html`; select CONNECT > Devices. Authenticated status is
desktop/ok and eleven public served asset hashes match current source. Production
binaries/Core/SDK/pins/private data/HEAD/unstaged index/history are preserved. No
cleanup, commit/push/merge/release/P9. Devices visual approval precedes the next
redesigned screen. See [Devices review, screenshots and rollback](P8_DEVICES_ORIGINAL_REVIEW.md).
Evidence reuses `build/p8-home-preview-20261215`; earlier Home-only restrictions
below are historical, superseded for this authorized Devices slice only.

## Current Home - subtle surfaces, interaction feedback and themed assistant

16 December 2026. Styling-only Home refinement: shared semantic border/hover/
pressed/selection tokens replace harsh card outlines. Containers use subtle
boundaries and surface separation; existing clickable controls, modes, menu,
summary cards and links show hover/pressed feedback without moving. Disabled
and static panels stay passive; selected fills/markers, keyboard focus, forced
colors and reduced motion remain distinct. Menu sizes/spacing, responsive rail,
layout schemas/widgets and all controller/permission contracts are preserved.

The reusable assistant now has a340x236 compact layout,420x292 expanded state,
named expand/restore/close icons, short My AI and Nearby AI copy and one existing
Open AI Agent handoff. Theme surfaces/ink replace the hardcoded dark popup.
Native CSS resizing, Escape/focus return and Scope cleanup remain; opening or
resizing never requests a model or physical resource. No inline AI/chat/backend
feature is invented by this shell refinement.

PASS:12 affected Node checks and28 isolated actual Edge checks, including real
hover/press/keyboard states and unchanged geometry in both themes, passive
disabled/static views, subtle container boundaries, readable assistant text,
expand/restore/Escape, high contrast/reduced motion and retained Home behavior.
Current evidence: `build/p8-home-preview-20261215/browser-functional-2026-12-16T06-49-23-049Z`.
Initial pointer targeting in a scrollable fixture, a Windows codepage assertion
failure and selected/primary hover cascade correction remain recorded; final
checks retain their assertions. Prior171-test/P7/migration/Go gates retain their
epochs; no broad rerun. Existing exactGo1.26.12 rebuild updates only the developer
preview. Assets/whitelist/load order are unchanged; no new runtime dependency.

Updated interactive Home is at `http://127.0.0.1:43880/p8.html`. Only the verified
owned preview is gracefully retired; production binaries/default UI/Core/SDK/
pins/history remain. Evidence/owned beforecopies reuse the Home root under
`before-home-surface-feedback`. In-app browser metadata blocker and isolated Edge
fallback stay explicit. Hosted CI NOT RUN/current epoch; historical8/8, remote
settings and deferred integrations unchanged. No cleanup/push/merge/release/P9;
other redesigned screens still await Home approval. Earlier notes are historical.

## Current Home correction - original menu scale and responsive rail restored

16 December 2026. Maintainer rejected the reduced menu/icon/brand sizes and logo
plate. Restore16px menu text,24px navigation icons,48px brand mark,20px brand
title and prior top spacing. Expanded width is260px (only20px below the original
280); icon/text gap is20px (previously32). Remove the224/208/196px typography-
shrinking breakpoints. Keep the78px rail and existing navigation scroll.

Manual toggle previously disabled automatic resize handling for the view lifetime.
The scoped width state now collapses at1100px, including after a manual toggle
or further shrink following temporary narrow-window expansion. Growing above
that threshold restores the menu; same-width/height-only changes retain manual
choice. Unchanged mode avoids redundant icon replacement. No backend authority.

Logo plate/rect is removed entirely. Hollow cyan nodes retain their trusted
geometry; a tiny RGB lens and white core sit at each exact node center. Brighter
light falloff with gradual attack/decay follows the existing6s signal sequence.
Hidden/reduced-motion/forced-color behavior remains. Theme, observed notification
count, short version, stable footer and minimum-content guard are preserved.

PASS:7 affected Node checks and25 isolated actual Edge checks, including exact
restored sizes, no plate/centered LED geometry, RGB phases, manual-toggle/shrink/
grow behavior, five desktop widths, existing customizable widget lifecycle and
light-search contrast. Evidence: `build/p8-home-preview-20261215/browser-functional-2026-12-16T06-29-52-822Z`.
Prior171 focused tests and Go asset/backend gates retain their original epochs;
no successful P7/migration/full-app gate was repeated. In-app browser remains
blocked before JS by sandboxPolicy metadata; the existing isolated Edge fallback
is recorded. Hosted CI for this epoch NOT RUN; historical8/8/remote settings and
deferred integrations unchanged. Only the owned development preview is rebuilt;
production binaries/default UI, Core/SDK/pins/history remain. Current source/live
and rollback receipts reuse the Home evidence root, with owned beforecopies in
`before-home-spacing-correction`. No cleanup/push/merge/release/P9 or next screen.
Earlier density/boxed-logo notes below describe the superseded review epoch.

## Current Home - compact Windows shell and functional header refinement

16 December 2026. Continued only original Home. Expanded navigation is now224px
(previously280),208px at laptop widths and196px on smaller widths; the collapsed
rail remains78px. Icon/text gaps, brand height and group spacing are reduced;
existing labels remain reachable and unclipped. Light search text, placeholder
and shortcut hint have explicit readable contrast. Home title/icon are smaller;
the fixed sidebar footer shows a short unboxed actual version with full build
metadata in its tooltip. The subtitle is Connecting things.

The reusable trusted SVG brand now has a subtle bezel, RGB LED lenses/highlights
and a visible6s sequential signal/glow. It is decorative, not connection status;
hidden views pause it, reduced motion and forced colors render statically. No
unrelated widget animations, timers, network traffic or replacement icon catalog.
Top-right theme control uses the existing authenticated empty-response theme API;
only successful saves update the local preference. Failure retains prior session
appearance with a failure hint; no backend rollback guarantee. The notification
badge projects observed unread chat/pending calls plus the existing incoming-media
owner. Partial history remains unknown; this is not a general notification inbox.

Footer nodes/slots persist across0-to100 metric changes without moving neighbors.
Connected · Local describes the actual HTTP-loopback desktop attachment; selected
LAN/P2P/WAN/device metadata does not establish the computer's network medium.
A scoped standalone-app viewport guard corrects its own undersized window to a
900x640 content minimum. Actual headed Edge repeat-resize/dispose proof passes
at DPR1; ordinary tabs retain minimum-canvas scrolling/guidance. This is browser
resize correction, not a Win32 border-tracking, multi-monitor or multi-DPI claim.

PASS:171 focused Node checks and24 isolated actual Edge checks, including RGB
phases/reduced motion, existing theme-action contract, observed notification count/consent,
stable footer identity/geometry, light-search contrast, five desktop/laptop sizes
and customizable widget move/undo/redo/cancel/focus return. Current browser receipt:
`build/p8-home-preview-20261215/browser-functional-2026-12-16T06-19-19-939Z`.
Expanded checks first exposed seven incomplete editor DOM-fixture failures and
an actual Escape failure after Undo/Redo disabled the focused control. Retain
both failed receipts. The fixture now models retained pointer/document events;
the scoped editor Escape listener works from body while preserving already-
handled consent/dialog events. Final checks pass without dropping assertions.

The five new runtime assets retain explicit Go embed/whitelist/load order;
four affected asset checks on each exact1.26.12/1.25.0 compiler passed before
the final CSS refinement, with registration unchanged. Only the development
preview is rebuilt for current assets. Prior backend normal/race/minimum gates
retain their original epochs; no P7/migration/full-app rerun. In-app browser is
still blocked before JavaScript by missing sandboxPolicy; actual isolated Edge
fallback is recorded separately. Hosted CI for this epoch NOT RUN; historical
8/8, remote settings and deferred integration requirements remain unchanged.

Updated interactive Home runs at `http://127.0.0.1:43880/p8.html`, launched through
[launch-preview.bat](../../launch-preview.bat). Only the verified task-owned
preview is gracefully retired/rebuilt; no installed app is stopped. Actual
runtime status/assets and private window capture are retained in the existing
Home evidence root: runtimePID14636 reports desktop/ok; ten served assets equal
current source and direct Edge window review confirms the compact connected UI.
Production binaries/default UI, Core/runtime/protocols/pins,
SDK234 and all history remain preserved. Rollback: owned beforecopies in
`before-header-enhancement`, `before-compact-enhancement` and
`sidebar-density-before.css`, with source hashes in the final receipt; reverse
only matching hunks, retaining cumulative P8 work. No further build cleanup,
commit/push/merge/release/P9. Other redesigned screens await Home approval.
Earlier sections below retain their original source epochs.

## Current Home polish and approved regenerable build cleanup

16 December 2026. Screenshot corrections implemented on the existing dynamic
Home: concise status descriptions with detailed trust context in tooltips;
trusted platform icons/validated text avatars; separate accessible pin controls
using the bounded existing presentation store; lighter green selection, category
navigation accents, theme-aware Add Device ink and thin5px scrollbars. Devices
and Capabilities fill spare viewport height; saved region sizes remain minima.
The footer aligns compact metrics on one row and WAN reads Internet. The content
minimum is900x640 with scrolling/resize guidance; opt-in Home starts1440x900.
The underlying Edge/Chrome window can still be resized by Windows: this is a
minimum presentation canvas, not a claimed native OS resize restriction.

CPU/RAM/application-volume disk usage and build version now use the existing
authenticated analytics route's `view=home-status` projection. It reuses the
memory reader, OS system counters/free-space metadata and actual build info;
no model/device/network probe or new permission/resource owner. CPU first sample
and native failures are unknown; zero is retained, old/failed readings are stale.
Network throughput remains unmeasured. Development builds show their actual dev
revision/dirty state, not an invented release version.

Actual preview review caught the initially proposed new status path being denied
by the exact ingress allowlist. That live failure is preserved; the final design
uses the existing allowlisted/authenticated analytics path and bypasses unrelated
analytics work only for its fixed Home view. No ingress policy was relaxed and
Core/runtime/protocol/provider/transport/platform source and pins stay unchanged.
A regression now exercises the complete authenticated ingress, including401
without a session and no peer/model payload. Independent review also found an
escaped oversized pin-key write; it is rejected before mutation, with the old
shared pin store preserved and regression coverage retained.

PASS:146 focused Node checks;17 isolated actual Edge checks including pins,
telemetry/version, viewport fill, compact controls, both theme inks, minimum-size
guidance, existing-flow navigation, consent, delayed NFC and401/no replay. Current
browser receipt: `build/p8-home-preview-20261215/browser-functional-2026-12-16T05-26-17-906Z`.
Go1.26.12 normal12 Home/ingress checks; pinned Windows race6 selected telemetry/
ingress checks including concurrent native snapshots; exact1.25.0 current2 ingress
checks plus prior3 telemetry contracts PASS. Preparation failures (default cache
AccessDenied, runner argument/CGO setup), initial resize timing failure and all
earlier failed receipts remain distinct from passing test executions. No full
P7/migration/application regression was repeated. Hosted CI for this epoch NOT RUN;
prior8/8, remote settings and all deferred integration requirements remain.

The maintainer subsequently explicitly authorized removal of unnecessary build
artifacts. Exact manifests/path/no-reparse/untracked/exclusive-open checks passed;
removed only `build/app/intermediates/` and the obsolete
`build/core-race-fix-20261215/go-build-cache/`:9,419 files,
3,258,468,002 logical bytes (3.258GB/3.035GiB). APK outputs, all P8/pre-P8 work,
rollback/accepted/failed receipts, private data/configuration/keys, active tools,
current/preview binaries, releases and compatibility resources remain. See
[audit and cleanup receipt](BUILD_DIRECTORY_AUDIT.md). The old full-size snapshot
is historical; ongoing cache growth prevents subtracting it into an exact current
disk-usage claim. No other build tree was deleted or relocated.

The installed app occupied43880; the maintainer closed it explicitly. The agent
stopped only its own later development preview for the verified telemetry fix,
using authenticated graceful shutdown and actual process retirement. The updated
interactive preview is verified/running at `http://127.0.0.1:43880/p8.html`:
runtimePID4824, authenticated status exit0/desktop/ok and four served assets equal
current source. Direct owned-window capture (EdgePID13928/handle1312120) confirms
actual CPU/RAM/application-disk values and build version; it stays private/ignored.
Use [launch-preview.bat](../../launch-preview.bat); production defaults/binaries
and independent Core remain. Home approval is pending before another redesigned
screen. Evidence/rollback stays in the existing `build/p8-home-preview-20261215`;
branch feature/p8-dynamic-ui/HEADc972a1d/index empty, no commit/push/merge/release/P9.
Earlier sections below preserve their original source epochs.

## Current Home - connected desktop preview; functional review pending

15 December 2026. Latest maintainer correction requires working Home controls,
smaller menu/title/search/tab text and NFC after USB. The maintainer explicitly
approved normal desktop startup, including configured services/schedules. The
updated opt-in `--p8-home` entry uses the existing desktop composition, same-user
bootstrap/session and Edge/Chrome window mechanism; no second Core, authority,
resource producer or permission store. The normal production entry stays on the
existing UI. Root [launch-preview.bat](../../launch-preview.bat) now launches the
connected preview at `http://127.0.0.1:43880/p8.html`; `--layout-only` retains the
separate43881 presentation host. See [launch instructions](../guides/windows/HOME_PREVIEW.md).

Ten registry widgets and the customizable original template remain. Home now
uses one serial authenticated state feed, saved Workspace/Extension projections,
exact device selection, explicit discovery/manual pairing, six mode-specific
views, explicit NFC read and explicit real RAM/CPU/GPU metadata refresh. Backend
errors, stale values/source times, expired authority and pending actions remain
distinct. Nil discovery collections are accepted as empty without accepting
missing/malformed fields. Failed saved-source refreshes preserve prior values
as stale; failed/disconnected/aged monitoring is not displayed as a live reading.
Reference samples remain exclusively in isolated visual fixtures.

Existing Chat/Files, Camera/Screen, Audio/Calls, resources/extensions, AI, settings,
logs and other working controls are reachable through fixed trusted semantic
actions and an explicit visible handoff to the original controllers. Targets are
revalidated by current ID/IP; no arbitrary URL/function or hidden iframe. WAN
selection is restored only for Chat. This preserves access to the working flows;
it is not completion of every P8-native screen. Home reuses the existing incoming
media owner with Deny-first approval, explicit Allow/Stop, hidden/pagehide detach
and an active-media navigation guard. No test activated physical capture, sent
files/messages, called a real peer or read a physical NFC tag.

Validation PASS:143 focused Node tests (Home adapters/panels, actions, session
authority and existing incoming-media lifecycle);13 isolated real Edge checks
for authenticated navigation/modes, delayed NFC, consent, compact layout,
Windows reflow, serial feed and401 stop/no replay. Both exactGo1.26.12 and1.25.0
passed2 desktop-entry and8 UI asset/entry checks. Final browser receipt:
`build/p8-home-preview-20261215/browser-functional-2026-12-15T14-34-41-382Z`.
The failed cross-document server-count assertion remains: a retired legacy
request overlapped a new document; the corrected check measures each Home
document's actual requests and retains the separate server-wide count. Other
preparation/RED/failure receipts are preserved. In-app browser remains blocked
before JavaScript by missing sandboxPolicy; the isolated existing Edge fallback
ran these checks. No P7/migration/full application suite was repeated.

Actual final previewPID13088: existing authenticated CLI status exit0/desktop/ok;
three served Home assets match current source. Direct owned-window capture
confirms Desktop API Connected with actual device/saved-entry data. EdgePID16512,
windowhandle1378122 responds; Windows did not confirm foreground focus. The
running preview remains open for maintainer interaction. The initial screen-copy
did not prove the target window; the corrected direct HWND capture is retained
locally as `Home-owned-window.png` and is private runtime evidence, not publishable
fixture data. Existing production desktop/MCP binary hashes are unchanged.

The [read-only build audit](BUILD_DIRECTORY_AUDIT.md) covers all observable root
build entries:14,754,502,743 logical bytes/13.741GiB,191,098 files,240 major
directories;75 denied ACL fixture directories and5 untraversed reparse entries
make this an observed lower bound. All build files remain ignored/untracked.
Per-directory sizes, dependency/protection classifications, regeneration candidates
and retention proposal are recorded. No build file was deleted or relocated.

Evidence/rollback remains under existing `build/p8-home-preview-20261215`, with
prior cleanup/P8 beforecopies and checkpoints intact. Branch feature/p8-dynamic-ui,
HEADc972a1d, index empty; no commit/push/merge/release/P9. HostedCI for this epoch
NOT RUN; accepted8/8 retains its original source epoch. Remote settings and all
Android/identity/WAN/storage/hardware/browser/deployed integration requirements
retain their actual deferred/unresolved status. Home visual/functional approval
is pending before another redesigned screen. Earlier sections are historical.

## Current interactive Home preview launch

15 December2026. Maintainer explicitly requested a running Windows desktop Home,
the exact command/URL and a double-click launcher. Added root launch-preview.bat
and a thin apps/windows/cmd/nearmitra-preview entry. It reuses existing Go embedded
assets, localserver lifecycle, loopback ingress/session authority and the trusted
Edge/Chrome app-window launcher. Dedicated address: http://127.0.0.1:43881/p8.html.
Actual launch verified: hostPID23040 owns loopback43881; p8.html returns200 with
the production Home entry/no fixture hook. EdgePID29184 window titled
"NearMitra - Dynamic UI preview" is responding and was brought to foreground
(nativehandle2294224). Running intentionally for maintainer interaction; no owned
preview/browser process was terminated after this requested launch.
This presentation-only process constructs no Core/resource/config/store/provider
or IPC owner; saved API requests truthfully return unavailable. No sample data.
The independent Core and production entry/default/binaries remain unchanged.

Preview runs in its own console; Ctrl+C stops the owned HTTP host. Closing only
the app window leaves that console running; stop it before launching another
instance. An occupied port is reported without stopping another process. Build
uses the already approved exactGo1.26.12, readonly/offline pins and an ignored
build/windows/preview executable/cache. No tool installation or global change.

Host/security validation PASS6top/10nested on exact1.26.12 and minimum1.25.0;
one-use attachment, source/fixture/encoded aliases, host/origin/body/method gates,
denied operational routes, no profile/global-owner mutation and actual HTTP
retirement covered. Failed test-fixture preparation (absolute request URL and
wrong method for an existing route) remains recorded; ingress was not relaxed.
Evidence:build/p8-home-preview-20261215 and build/p8-home-preview-launch-20261215.
See [launch instructions](../guides/windows/HOME_PREVIEW.md). Current visual review
is of Home only; no next-screen/production replacement/physical/hosted acceptance.
No commit/push/merge, remote settings, release or P9; deferred integrations remain.

## Current Home - dynamic original layout; visual approval pending

15 December 2026. Latest maintainer instruction authorizes the Home-specific
registry/schema/layout subset of the preserved framework. Ten trusted reusable
widgets now render the original Home arrangement as a versioned default template.
Customize supports drag/swap/reorder, show/hide, bounded pointer/keyboard/form
resizing, preview/cancel, undo/redo, original-template reset and presentation-only
import/export. Save uses a captured revision under Web Locks; stale contexts
cannot overwrite it. Without coordination, edits are explicitly session-only.

The sidebar expands/collapses to an accessible icon rail; version is fixed in its
bottom footer. Missing actual version displays unavailable. Windows widths reflow
without whole-page zoom. The reference font is unknown; visual Bahnschrift/Segoe
matching remains an approximation, not exact font recovery or final approval.

Production contains no reference device/count/metric fixtures. Explicit Refresh
uses only proven saved GETs /api/resources/workspace and /api/extensions through
the existing local-session client. No initial/render/layout request, fresh read,
capture/model action, polling, retry, new authority or backend was added. Scoped
cached counts preserve their meaning; global trust/session/service/version/CPU/
RAM/storage facts remain unavailable where unsupported. Operational Home controls
remain disabled until their existing trusted controllers are adapted. The old
functional index/app/style remain byte-identical and active by default.

PASS:51 focused framework/Home Node checks (adapter14 rechecked after final text
changes);14 actual isolated Edge checks, including pointer drag/drop, resize,
keyboard focus, persistence/reload, two document contexts, poison import, label
fit, high contrast/reduced motion and835/900/1200/1920 desktop widths. Seven Go
asset/MIME/alias/embed/load-order checks PASS on each exact1.26.12 and1.25.0.
869 protected non-UI/pin inputs, including all234 SDK files, remain byte-preserved.
Limited public source guard PASS/0 findings; no full security clearance implied.

Initial dependency-order, test-frame/selector, gesture tracking and text clipping
failures remain in timestamped receipts. Renderer denial feedback now survives
widget updates. No failed assertion was suppressed. No P7/migration/full app
suites were repeated. Hosted CI for this epoch NOT RUN; prior8/8 retains its old
source epoch. Remote settings and deferred integration requirements are unchanged.

Evidence/owned rollback: build/p8-home-dynamic-20261215. Final browser receipt:
browser-2026-12-15T13-46-36-331Z. Side-by-side comparison, collapsed-sidebar and
production-unavailable screenshots are recorded in [the Home report](P8_HOME_ORIGINAL_REVIEW.md).
Only Home is ready for visual review. Other screens and broader P8 remain held;
no final visual acceptance or operational replacement parity is claimed. Branch
feature/p8-dynamic-ui, HEADc972a1d, index empty; all changes remain local and
uncommitted. No push/merge/release/P9. Earlier Home snapshots below are historical.

## Current Home original reconstruction - local visual/affected gates PASS

15 December 2026. Latest maintainer direction is one screen/mode at a time:
ONLY Originals/01_CONNECT/01_Home_Original.png. The Home preview now matches the
reference composition, connected-node logo, contextual icons, dense panels,
navy/green palette and tuned Windows typography. Native1671x941 major regions
match reviewed reference geometry within3px. User selected visual font matching
because the original family is unknown; Bahnschrift/Segoe fallbacks are used.
No claim of a recovered exact typeface or maintainer final visual sign-off.

All device/status/count/readings are explicitly labeled REFERENCE fixtures;
selection/filter/group/tab changes stay local. Network, read, capture, permission
and customize commands are disabled. Existing index/app/style remain byte-identical
and the working default. Other screens, general component expansion and P8-B
remain held. Earlier partial chart/media/gallery work is preserved/unvalidated;
none of its incomplete behavior is included in this Home verdict.

PASS:30 focused Node;7 Go UI asset/whitelist tests on exact1.26.12 and1.25.0 each;
4 offlineSVG checks;8 actual isolated Edge Home checks, zeroAPI/provider/model/
capture/external-font requests; selected10glyph pixel coverage and screenshot
visual review. Native geometry, label overflow and desktop1200/1920 scale checked.
Initial unavailable icon-path requests, capability clipping and SVG inherited-color
paint issue retain failure/diagnostic receipts; corrected native result passed.
No completed P7/migration/full application suites were repeated.

Core/runtime/protocol/Android/SDK234/pins and paused8 B source files are byte-
preserved. Current branch feature/p8-dynamic-ui, HEADc972a1d, index unchanged;
all cleanup/P8 changes remain local/uncommitted. No push/merge/release/P9. Hosted
CI for this epoch NOT RUN; accepted8/8 remains its historical source result.
Remote settings and all deferred integration requirements are unchanged.

See [Home review/evidence](P8_HOME_ORIGINAL_REVIEW.md). Evidence/owned rollback:
build/p8-home-original-20261215; final screenshot/receipt at
browser-2026-12-15T13-12-50-439Z. Next is visual review/refinement of this Home;
do not resume broader pages/B from older autonomous instructions. Browser skill
connection remains blocked beforeJS; approved owned Edge fallback was used.

## Current P8-A visual acceptance REOPENED; P8-B stopped

15 December 2026. Latest maintainer instruction adds Microsoft Fluent UI System
Icons, custom NearMitra SVG assets, a centralized icon registry and a professional
component library reconciled with all20 original screen designs. Complete and
validate these P8-A requirements before proceeding with B. Earlier P8-A PASS
records remain scoped technical results, not final visual acceptance.

Preserve/reuse the existing modular foundation and old functional default UI.
Partial B schema/registry/dispatcher/renderer/widget source is retained locally;
it is not embedded, loaded or accepted, and no further B implementation proceeds.
Work remains exclusively on Windows Desktop. No Core/backend/Android changes,
new runtime dependencies, remote push/merge/release or P9. Baseline/rollback:
build/p8-a-visual-completion-20261215. Icon provenance/license review,20-screen
visual/component audit and affected security/browser/visual checks are in progress.

## Current P8-A foundation PASS; P8-B declarative framework in progress

15 December 2026. Safe legacy cleanup PASS (details below). Implemented real
modular themes/components/view lifetime/shell/navigation/assistant under
apps/windows/internal/ui/web. Optional /p8.html is a presentation preview;
existing index.html/app.js/style.css remain byte-identical and the active default.
All20 reference destinations are present with honest pending/unavailable states;
none is claimed as a feature replacement. The assistant starts collapsed, supports
pointer/keyboard resize controls and Escape/focus return. No API/provider/capture
call occurs during preview rendering/navigation.

P8-A local gates PASS:24 Node tests including existing local-session regressions,
six Go exact-embed/whitelist/MIME/alias/load-order tests, nine real Edge browser
checks with owned synthetic profile. Actual clicks/search/all20 pages, measured
dark/light text contrast>=4.5, inert poison labels, seven effective CSS viewport/
DPI simulations, collapsed/reopened accessibility landmarks and selectable text
passed. Screenshots visually reviewed; navigation/main now scroll independently.
This is not screen-reader/physical/installed/OS-zoom certification.

Original in-app Browser connection fails before JS (missing sandboxPolicy).
Existing isolated Edge/CDP fallback passed; all owned browser processes retired.
Initial sandboxed CDP timeout, a shell strict-mode syntax error and the mobile
accessibility fixture's incorrect hidden-navigation expectation remain recorded.
The syntax and fixture were corrected; no product assertion was suppressed.
Exact runtime files replace wildcard embedding; tests/private/unregistered files
are neither embedded nor served. Same local-session authority loads first.

Next: P8-B bounded distinct schemas, sealed trusted widget registry, pure renderer
and typed action dispatcher with poison/lifecycle/denied/stale/abort tests. Then
P8-C through H follow their approved affected gates. No new dependencies, backend
owner, permissions, stack or native detachable windows. Changes remain local and
uncommitted on feature/p8-dynamic-ui; no push/merge/release/P9. Prior8/8 hosted
acceptance is preserved for its epoch; this new epoch has hostedCI NOT RUN.
Remote settings and all deferred integration requirements remain unchanged.
Evidence/beforecopies/rollback: build/p8-dynamic-ui-20261215 and the separate
build/pre-p8-cleanup-20261215. Earlier current entries below are historical.

## Current pre-P8 cleanup PASS; incremental P8 implementation authorized

15 December 2026. Latest maintainer approval authorizes final safe cleanup and
P8-A through P8-H on feature/p8-dynamic-ui after each affected gate. HEAD remains
c972a1d44354c6d3441bf6614520ce3fb0f35c85; local changes are uncommitted. No push,
develop/main merge, release or P9. Earlier plan-only/held entries are historical.

All eight named legacy roots are absent. Forty-two original design/reference
files moved byte-for-byte to docs/design/windows/NearMitra_AI_Desktop_UI. Five
verified duplicate public asset copies are locally preserved; canonical copies
remain. Five argument/exit/export-compatible forwarders and their README now
live in tests/compatibility/legacy-windows. Current fixed outputs moved intact
to ignored build/windows/current; canonical build and strict live-fixture paths
were updated together. External private client settings were not read/rewritten.
The dormant native window icon fallback now points to its canonical asset; its
resource-first and local-file fallbacks/ABI remain unchanged.

Protected Windows artifacts/profiles/logs: 52,900 files/4,065,662,264 bytes moved
intact to ignored build/legacy-local/nearmitra-windows-app with relative names,
sizes, write times and attributes preserved. Root Android diagnostics/cache,
generated Flutter/plugin/Dart state are separately archived, not merged into
active apps. Only freshly verified zero-file scaffolds were removed; no private
content, key, credential, source, user store or unknown executable was deleted.

Affected validation PASS: 35 Node tests/0 fail/0 skip; three BAT forwarding stubs
preserve arguments and exit37; CJS export/help/usage/I/O-error parity; changed
Node syntax and12 PowerShell parse-only checks; three Go UI asset tests; both
exact1.26.12/1.25.0 retain44 application packages and five identical per-compiler
graphs; SDK234/licenses/workflows/module pins preserved; limited public source
safeguards0 findings. Full P7/migration/Flutter suites were not repeated.

Preparation failures retained: initial relocation order was corrected by restoring
Windows staging before consumer transitions; one verification assertion expected
a literal instead of the actual strict path.join; shared cache AccessDenied
prevented initial graph discovery. Corrected source inspection and owned-cache
runs passed without assertion weakening, global configuration or dependency changes.

P8-A starts next: real modular themes/components/shell and secure per-file asset
manifest, with old UI still the active default. P8-B through H remain pending
their own gates. Browser connection failure is retained; actual-browser fallback
must use an owned isolated fixture, never user profiles or physical resources.
Existing8/8 hosted acceptance remains tied to its accepted source epoch; new
cleanup/P8 changes have hostedCI NOT RUN. Remote settings and all deferred
Android/identity/Nearby/WAN/ZIP/H:transfer/hardware/deployed requirements remain.
Evidence/rollback: build/pre-p8-cleanup-20261215; inverse exact path manifest and
owned hunks only, no reset/stash/history rewrite. Complete cleanup details are in
[the inventory](LEGACY_ROOT_CLEANUP_INVENTORY.md).

## Current GitHub integration COMPLETE - validated main/develop; P8 implementation held

15 December 2026. All eight required hosted checks PASS on final correction source
f055d4b185b24e5fa7435cb14270c8bd7d903d20, its corrective PR, actual merged develop,
the main promotion PR AND actual merged main. Five automatic workflows supply
these eight contexts; the manual Synthetic benchmarks workflow was NOT RUN.
Historical failed runs remain FAIL with their exact receipts and source epochs.
No successful local regression was repeated for this documentation-only finish.

- [PR15](https://github.com/coderbaba0/nearmitra/pull/15) merged migration into
  develop 38bb319fc53228f8fc64ac5d014378e06989e42c; parents 75fe397 and f055d4b.
- [PR16](https://github.com/coderbaba0/nearmitra/pull/16) merged verified develop
  into main 2972970e56a55a98c6d0ae18ac55ebf7c59e89bc; parents f3bacc5 and 38bb319.
- Both actual merge trees equal validated 56bec526c987ea6091e4ae9d86d3255010b75e6c.
  Checkpoints 1832088/d848020, main's 19 previously unique commits, all existing
  history and every branch are preserved; no force/rebase/squash/delete/release.
- feature/p8-dynamic-ui was created and normally pushed from exact verified
  develop 38bb319. The subsequent continuity checkpoint changes only these three
  development documents; all production, test, dependency, SDK 234/license and
  workflow inputs remain byte-identical. Final feature tip and independent remote
  readback are recorded in build/ci-ingress-close-fix-20261215/final-remote-verification.json.

The feature documentation push has hosted CI NOT RUN under unchanged push filters
(main/develop/chore branches); it is not a new source-test PASS. Limited public
source safeguards, changed-document links/whitespace and unchanged-input hashes
are checked for this finish. Source normal/race/minimum: 1,593 top-level passes
each; SDK normal/race: 451 each; actual MCP child: 2. Their executed results were
independently retained in source-hosted-acceptance.
These are scoped source/synthetic/hosted results, not hardware/deployed capacity.

Remote settings remain unchanged: branch rules/protections remain absent; hosted
secret scanning, push protection and Dependabot security updates remain disabled.
All eight project gates were enforced manually; disabled services are not PASS.
Accepted restructuring/README-only reservations, source/license/private/generated
exclusions and independent Core/existing functional UI remain preserved.

P8 IMPLEMENTATION NOT STARTED. Next action is maintainer approval/correction of
[the P8 implementation plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md). Do not infer UI,
public SDK/platform implementation, release or integration approval from branch
creation. All Android identity/legacy trust/Nearby/WAN/ZIP/H: transfer/hardware/
two-machine/browser/deployed/distribution requirements retain their existing
DEFERRED/NOT RUN/UNRESOLVED scope in [the accepted P7 report](P7_INDEPENDENT_CORE_ACCEPTANCE.md).
Evidence: build/ci-ingress-close-fix-20261215 plus preserved prior failure roots.
Earlier current/candidate/STOP entries below are historical source snapshots.

## Current ingress correction - exact reset reproduced; affected validation PASS

15 December 2026. Candidate6004d04's final hosted matrix is seven PASS/one FAIL.
Normal AND race now pass, including the explicit nil-certificate rejection; the
sole minimum-Go failure is the unchanged UI test
TestLocalIngressRejectsOversizeChunkedControlWithoutWaitingForFinalChunk. It gets
an immediate Windows connection reset while reading413, not a final-chunk timeout.
The same original fixture reproduces a reset in a bounded local count200 run.
Both failed receipts remain FAIL; no corrective PR or further merge has occurred.

The shared ingress used LimitReader to detect overflow but did not notify
net/http's response owner. Its expired-deadline body Close can finish without
marking earlyClose; unread/continuing chunk framing then permits an immediate TCP
reset to discard the response. Pinned stdlib server/request source documents this
boundary. Eagerly ReadAll through [MaxBytesReader](https://pkg.go.dev/net/http#MaxBytesReader)
now reports the existing limit to net/http; its typed overflow still returns the
same static413/Connection:close before dispatch. The whole-body preflight remains,
so a valid JSON prefix cannot bypass the cap. Limits1MiB/1KiB/4KiB, actual maximum
limit+1 read, authorization/binding order, bulk exemptions, read-error/deadline
handling and actual original body Close remain. net/http's existing500ms graceful
close path is engaged; no custom sleep/retry, timeout increase or new drain owner.

The exact existing wire fixture is byte-unchanged, including post-payload CRLF,
missing terminating chunk, open caller socket, three-second deadline, mandatory
413/close and zero dispatch. Minimum-Go count100 now PASS54.405s; a reset is never
accepted as PASS. Whole ingress/independent ResourceHost/desktop UI normal363
PASS30.358s, minimum363 PASS14.176s, race363 PASS135.449s/zero warnings,
vet0/1.506s and gofmt PASS. Independent review confirms original ResponseWriter
forwarding in both actual compositions, same error precedence and retained cleanup.
No source/test assertion, golden, compiler/dependency pin or permission was weakened.
This correction concerns the demonstrated overflow response; it is not universal
TCP delivery, broader untrusted-input or deployed readiness certification.

Evidence/beforecopies: build/ci-ingress-close-fix-20261215; original hosted
job152445391824/run49516780203 logs remain in build/ci-nil-certificate-fix-20261215.
After this affected acceptance and independent review, publish only the complete narrow
candidate on the existing migration branch and require all eight actual source,
PR and merged-develop checks. Mainf3bacc5/develop75fe397,1832088/d848020/all history,
SDK234/licenses/private/generated exclusions and deferred integrations stay.
No P8 implementation, release or remote settings. Earlier entries retain their
actual source epochs and failures, not a claim that this candidate is hosted PASS.

## Current nil-certificate correction - affected suites PASS; hosted acceptance pending

15 December 2026. Continuation diagnoses candidate07618c8's normal AND race hosted
failures at TestIdentityContractNilCertificateStillPanics in runtime/extensions.
Both abort with 'exception dispatched below goroutine stack bottom'; the later
unsafe.Slice fault is in runtime traceback printing. The private wrapper directly
dereferences the intentional nil input. Approved Go1.26.12 contains this exact
Windows exception-stack fatal guard; [upstream Go issue81238](https://github.com/golang/go/issues/81238)
documents the matching failure class. This runner's CPU is unverified; do not
claim a demonstrated AMX host, preceding-memory-corruption exclusion or a repaired
Go runtime. A local unchanged-test count2000 passed, so the hosted fatal itself
was NOT reproduced locally. Original hosted failures remain FAIL.

The private fingerprint wrapper now explicitly panics on nil BEFORE dereference.
Nil still receives no fingerprint; valid/empty SPKI hashing, TLS/pin/identity and
grant policy remain unchanged. Only the invalid private call's previously
unspecified panic value becomes a fixed string. The original panic assertion is
retained and strengthened to require that explicit Go panic. Deterministic RED
records the old runtime.errorString; GREEN covers all five identity contracts
count200/1,000 top-level PASS. No stack padding, suppression, skip, retry, timeout
increase, compiler/runtime patch or dependency change is used.

Final affected extension+portable-identity acceptance PASS: normalGo1.26.12
215/23.461s, exactminimumGo1.25.0 215/28.985s, raceGo1.26.12 215/48.550s with zero
race warnings; vet0/1.321s and gofmt PASS. Independent source/caller and cumulative
corrective-PR reviews find no demonstrated blocker. Other reviewed project test
owners have no matching intentional recovered hardware nil dereference requiring
this correction; this is scoped review, not proof against unrelated native faults.

Evidence/beforecopies: build/ci-nil-certificate-fix-20261215; original job152437418668
and Windows run49514475157 logs remain in build/ci-two-gates-fix-20261215/hosted.
The preceding candidate's final hosted result is six PASS/two FAIL: minimum,
portable2, runtime/MCP, security and Android PASS. Its normal/race failures
name runtime/extensions only and do not repeat the earlier resource, native-close
or cancellation assertion. Stages after the failed full command were NOT RUN.

Next: publish only this complete five-path reviewed correction on the existing
migration branch; verify all eight actual source checks, then corrective PR checks
and merged develop before any main promotion or feature branch. Preserve1832088,
d848020/all history, develop75fe397/mainf3bacc5 and private/generated exclusions.
Hosted acceptance is PENDING, not inferred from local PASS. No P8 implementation,
UI change, release, remote setting or deferred integration waiver. Older current/
STOP sections below preserve their historical evidence and source epochs.

## Current two-gate correction - both failures reproduced; affected validation PASS

15 December 2026. Maintainer continuation explicitly requests correcting both
remaining hosted failures. Exact diagnostic RED now captures the native close
stall locally: three of five finite minimum-Go diagnostic executions return
Accept errno995 after Close starts, with acceptDone true but raw Close/drained
still pending and the library listener back at its outer select. The original
hosted stack is preserved; this local observation supplies the missing errno.
The first384-owner diagnostic passed and did not establish a repair; later RED
receipts remain FAIL. No native/library source or dependency pin was altered.

The snapshot ingress now explicitly serializes native Accept and fences later
acceptance at stop. One owned connection to the exact same-user pipe wakes an
already pending Accept and is held until actual return; shutdown connections are
closed before callback admission. Existing protected ACL, reject-remote policy,
owner verification, buffers, listener/parent ownership and two-second budgets stay.
Only after acceptance/wake cleanup actually finishes is raw Close called once.
Failed wake retains pending ownership rather than racing Close, retrying or
claiming timeout success. Verification/Close errors remain static faults; no new
provider request, snapshot on stop, registry, endpoint or permission is introduced.

Cancellation RED is deterministic: cancel during SetDeadline, wait for the actual
cancel-hook Close, then return net.ErrClosed. The old branch returned unavailable.
The three-line correction returns ctx.Err when actually cancelled; a live caller's
ordinary/timeout/protocol/unauthorized deadline-setup errors remain ErrUnavailable.
No TLS/wire/pin/challenge/identity policy, fallback or attempt-count change.

Final affected local acceptance PASS: audioipc29 normal7.050s; nearbycontrol28
normal2.898s (separate executions), both packages57 minimumGo1.25.0 21.365s and
57 raceGo1.26.12 30.965s/zero race warnings; vet0/1.885s and gofmt PASS. Native
diagnostic initially verifies1,920 owners after the new shutdown sequence; final
normal/minimum/race suites each verify384 fresh native owners and all original
bootstrap/security/drain/cancellation regressions. These are sequential fixture
counts, not installed capacity or hardware/deployed readiness. Deterministic
ingress tests cover queued acceptance, exactly-once Close/wake, pending/failed wake,
actual wake Close, owner/accepted-Close faults and idle zero work.

An early helper revision incorrectly ignored a real wake failure if independent
Accept completed first; its new fault regression failed, then error handling was
tightened and final affected suites pass. An initial sandboxed nearby identity
execution failed DPAPI setup; the same source and synthetic profiles passed under
the actual user token. Preserve both receipts without changing user data, global
configuration or ACLs. Independent code/lifecycle review finds no demonstrated
blocker. Public safeguards enumerate1,464 files/zero listed findings; all234SDK,
module/minimum/dependency pins/licenses and unrelated application source preserved.

Evidence/beforecopies: build/ci-two-gates-fix-20261215. Publish only this complete
reviewed correction on the existing migration branch, then require actual hosted
source/PR/merged-develop checks. Main/feature creation stays gated; no P8, release,
remote configuration or deferred-integration waiver. Keep1832088/d848020, current
develop75fe397 and every failed historical checkpoint. Earlier STOP sections below
record preceding observations and are superseded only by this explicit fix scope.

## Current CI STOP - race-fixture correction published; two other hosted gates fail

15 December 2026, 14:47 IST. Reviewed correction
`8523cff3231cb666415632c255c5e7ba5ac1fe83` is committed and normally pushed to the
existing migration branch; independent remote readback matches. Its test-only
mutex correction and bounded reporter are locally validated as recorded below.
The actual new hosted run is NOT accepted: six PASS, two FAIL, none pending or
missing. Android/native PASS. No corrective PR, further merge or push.

[Windows run49503758004](https://github.com/coderbaba0/nearmitra/actions/runs/49503758004)
now exposes exact failure context through the corrected reporter:

- Minimum Go1.25.0: platform/windows/audioipc times out at the unchanged120s bound
  in TestUIBootstrapInvalidProviderResultsAreSanitized/unavailable_with_ticket.
  The test has reached deferred listener.Close; snapshot Shutdown waits for drain,
  raw go-winio Close waits for doneCh, and its listenerRoutine is back at its outer
  select. Exact Accept error/errno is absent, so this is an observed native cleanup
  stall, not an established dependency/Windows root cause or permission waiver.
- Race Go1.26.12: protocols/nearbycontrol
  TestControlClientCancellationAndNoPlaintextFallback/active_cancellation expects
  context.Canceled but gets the static 'nearby control channel unavailable' error
  at control_test.go457. This is a cancellation-error contract assertion failure,
  not a reported DATA RACE or demonstrated metadata disclosure. The complete
  untruncated failure-event list names this package only; it does not repeat the
  earlier resource fixture race.

Both portable lanes, normal Windows, runtime/MCP, security and Android PASS. The original
resource race RED and its fixed count20 GREEN remain their actual executions;
new failures do not relabel those receipts. Later SDK/actual-child race stages
after the failing full command are NOT RUN on this candidate. No retry-to-green,
assertion removal, timeout increase, Go/dependency change or new workaround.

Apply the explicit failed-check stop rule. Main remains
`f3bacc5d810135ee17be8b64f9f86360b839c872`; develop remains
`75fe39730bd533e85d28fad67532416ca387ce19`. No develop-to-main PR or P8 feature
branch exists. No P8 implementation. Preserve all history and1832088/d848020.

Prepared next diagnostic scope, pending continuation:

1. Capture raw native Accept/Close entry/return, actual error classification,
   acceptDone/drained and a stack through a TEST-ONLY listener proxy at the existing
   injected factory. Keep the current client path and exact deadlines; bounded
   pending cleanup is FAIL/pending, never successful closure. The source-consistent
   consumed-stop/nonterminal-Accept scenario is only a hypothesis until captured.
2. Reproduce the active-cancellation error mapping with controlled transport gates
   and inspect its actual return path. Preserve cancellation identity, one transport
   attempt, no plaintext fallback and existing wire/trust/permission policy.
3. Select only evidence-justified corrections, validate affected normal/race/minimum,
   then require all eight source/PR/merged-develop gates before main/feature work.

Evidence: build/core-race-fix-20261215/{baseline,candidate-review,checkpoint,
push-result,scope-review}, original/fixed local race receipts and reporter controls;
hosted/152400518421-minimum-job.log, minimum-failure-diagnostics.json,
49503758004-failed.log and8523cff snapshots. Independent read-only IPC review
confirms the stack topology and qualifies the missing errno; no IPC/protocol code
was edited or tested after these new failures. Current continuity updates remain
local/uncommitted. Remote settings and all deferred integration requirements remain
unchanged. Earlier candidate/STOP sections below are historical observations.

## Local correction and publication evidence - actual resource race fixed

15 December 2026. The maintainer explicitly requests fixing the sole failed
merged-develop race check. Its original package-only FAIL remains historical FAIL.
A bounded local diagnostic on the unchanged core/resource source reproduces a
real DATA RACE in
`TestWorkspacePhonePortDiscardsLateResultsAfterCancelOrReselection`, reselection
subcase: runCheck refreshes selected under Workspace.mu while the test reads
selected/epoch directly before the local provider has finished. A blocked phone
provider does not stop the independent local completion. The original hosted
stack is unavailable, so this is the captured matching local failure, pending
actual hosted confirmation rather than a reconstructed original receipt.

Only that test observation changes: evaluate the same route, discovery-session
and exact originalEpoch+2 assertion under the existing mutex, unlock, then report
failure. Every late-result/provider-count/history/cancellation/ownership assertion
remains. Production Go, permissions, modules, SDK, wire schemas and UI are unchanged.

CI reporting now retains bounded structured failure events, failed-package output
including named tests, recent observed test-run names and reassembled panic/race
context. Escaped JSON byte budgets and recent-marker priority prevent long stacks,
Unicode or earlier passing-test marker logs from losing the terminal cause.
Exit codes and existing failure/race gates remain unchanged. No environment/profile
export, artifact upload, new action/dependency or retry-to-green mechanism.

Local acceptance PASS: full resource package race count20, 2,060 top-level PASS,
35.864s/zero race warnings; normal Go1.26.12 103/15.558s; minimum Go1.25.0
103/18.001s; package vet0/1.478s and changed-test gofmt PASS. Existing opt-in
TestP7WorkloadMeasurements stays skipped (once per repetition), not measurement
PASS. Twelve actual-runner synthetic/replay controls pass, including the captured
real race log with exit1 retained. Earlier reporter RED and marker-flood RED remain.
An initial post-fix run was blocked during setup by external C: cache AccessDenied;
the corrected run uses an owned process-local workspace GOCACHE, with no global
configuration/ACL change. It does not relabel that preparation failure PASS.

Independent test/source and reporter review find no demonstrated blocker. Evidence
and beforecopies: build/core-race-fix-20261215. Publish only the complete reviewed
six-path candidate on the existing migration branch, then require actual hosted
checks and a new corrective PR/merged-develop validation. Main promotion and
feature creation remain gated; no P8 implementation, release or remote setting
change. Preserve develop75fe397, checkpoints1832088/d848020, all failed receipts
and existing history. Earlier STOP sections below describe the preceding checkpoint.

## Current integration STOP - merged develop race failure; main and P8 branch held

15 December 2026, 08:52 UTC. Source `2681488` and migration
[PR14](https://github.com/coderbaba0/nearmitra/pull/14) each passed all eight hosted
checks before the authorized two-parent merge. Remote develop is now
`75fe39730bd533e85d28fad67532416ca387ce19`, parents 0342bbd/2681488, with the exact
validated tree `a0c5fd952a29f7599a659469855f60cc2bbd2280`. Checkpoints 1832088 and
d848020 and all history remain ancestors. Local HEAD stays on migration2681488.

The merged develop commit's independent
[Windows race check FAILED](https://github.com/coderbaba0/nearmitra/actions/runs/49499631370/job/152386503052):
the full Go1.26.12 race command exits1 and reports
`FAIL nearmitra-windows-app/core/resource 0.215s`. This package's tree is unchanged
from source2681488. All eight original native staging ACL variants pass every
strict phase in this failed full-suite execution. The available receipt does NOT
identify the exact test, an assertion/panic, a DATA RACE warning or root cause;
do not call it flaky, a new ACL failure or an established production diagnosis.

Reporting gap: validate.py selects output by exact failed (Package, Test) tuples.
A package-only failure can exclude the named-test output carrying the underlying
error. Only the package FAIL reached hosted output here. The completed run has
zero uploaded artifacts, and its annotation only repeats exit1; the ephemeral
full.stdout cannot be recovered through those APIs. Failed logs and the empty
artifact listing are preserved, not rewritten or silently rerun.

Final observed merged-develop status: seven PASS, one FAIL, none pending/missing.
Both portable lanes, normal/minimum Windows, runtime/MCP, security and Android
run49499631334 PASS. Android success does not clear the failed race gate.
Main remains exactly
`f3bacc5d810135ee17be8b64f9f86360b839c872`; migration remains
`26814885301c5c337a486366a39a8ae727884f68`. Remote hashes independently read back.
No develop-to-main PR or feature/p8-dynamic-ui branch was created. No further merge,
push, rerun, application fix or P8 implementation followed the failure.

Exact next steps after maintainer continuation:

1. Review a bounded reporting-only change that retains structured failure events
   and failed-package output when an exact named-test failure is absent. Verify
   synthetic package-only/panic/race/fragmentation/bounds controls without changing
   exit status, assertions, application pins, flags, stress limits or goldens.
2. Capture the actual failing race evidence in a controlled diagnostic execution;
   do not repeat already successful suites merely to obtain a green result.
3. Diagnose the actual failure; implement only the correction justified by captured
   evidence, then require successful PR and merged-develop validation. Preserve
   every failure.
4. Resume main promotion and feature creation only after those gates PASS, using
   history-preserving merge commits and the verified updated develop base.

Evidence: build/native-acl-fix-20261215/target-refresh, especially merge-pr-14,
pr-14, hosted/75fe39730bd5 snapshots, hosted/49499631370-failed.log,
develop-failed-artifacts.json and stop-state receipts. Only four documentation
files are being updated locally for continuity/runner-description accuracy; no
staging/commit/push of these pending notes. Remote branch protections/enforced
contexts, secret scanning, push protection and Dependabot security updates remain
disabled as audited, unchanged. No bypass, history rewrite, branch deletion,
release or deferred integration waiver. Earlier sections below are historical
source-epoch/checkpoint evidence, not current permission to continue integration.

## Source and PR evidence - native Windows correction passes all eight checks

15 December 2026. Exact source checkpoint
`26814885301c5c337a486366a39a8ae727884f68` passes all eight required hosted checks:
both portable Go lanes, full Windows normal/race/minimum, runtime/MCP
compatibility, source/patched-SDK security and Flutter/native Android.

Full Windows executes 1,585 top-level tests in EACH independent lane:
Go1.26.12 normal 138.625s/race 403.156s and minimum Go1.25.0 124.609s.
All eight original strict staging variants pass every phase in all three lanes.
Actual race-instrumented MCP child PASS 2/9.438s; SDK race PASS 451/57.422s,
normal PASS 451/42.734s. Both portable lanes PASS 104 each. Flutter PASS 136,
analyzer zero issues; native Gradle PASS 11/zero failures/errors/skips. Existing
Android/native compiler warnings remain recorded; device/backend validation is NOT RUN.

[Windows validation](https://github.com/coderbaba0/nearmitra/actions/runs/49495370222),
[portable Core](https://github.com/coderbaba0/nearmitra/actions/runs/49495370283),
[protocol compatibility](https://github.com/coderbaba0/nearmitra/actions/runs/49495370153),
[security](https://github.com/coderbaba0/nearmitra/actions/runs/49495370320) and
[Android companion](https://github.com/coderbaba0/nearmitra/actions/runs/49495370165).
Logs/metrics: build/native-acl-fix-20261215/target-refresh/hosted.
Historical protection/stage-only candidates and failed receipts remain FAIL.

The native preservation finding is resolved for this executed source/synthetic
Windows scope. The correction verifies an exactly preserved legacy target DACL
before ordinary ReplaceFileW. Additional WRITE_DAC, the documented obsolete API
choice and cooperating-writer boundary remain explicit. No privilege/ownership
workaround, permission waiver or generalized effective-access claim. Actual
AccessCheck and backup future inheritance remain NOT RUN. The separate historical
H: transfer-folder incident remains unresolved. DEV-180 retains the full limits.

Migration [PR14](https://github.com/coderbaba0/nearmitra/pull/14) passes all eight
independent PR checks and is MERGED as develop
`75fe39730bd533e85d28fad67532416ca387ce19`, with parents 0342bbd/2681488 and
validated source tree `a0c5fd952a29f7599a659469855f60cc2bbd2280` unchanged.
Remote hash/tree/ancestry are verified. Its independent postmerge verdict is now
seven PASS/one race FAIL as detailed in the current stop section above. Main
remains `f3bacc5d810135ee17be8b64f9f86360b839c872`.
Main/feature work is stopped pending the actual failure evidence and correction.
Only after those gates create/push feature/p8-dynamic-ui from verified develop.
Stop on failed checks, changed scope/base/head, conflict or missing permission.
Preserve checkpoints 1832088/d848020 and all history. Remote protections/security
features remain as audited, unchanged; absent enforcement is not permission to
bypass these eight project checks. P8 implementation is NOT STARTED; public SDKs,
releases and all deferred integration requirements retain their existing gates.
Earlier sections below are immutable historical checkpoint observations.

## Native Windows replacement - preservation route demonstrated; actual correction in validation

15 December 2026. Same-parent hosted mechanism evidence on e9366cb shows raw and
stage-only replacements change3 entries into6, while target DACL refresh keeps3.
The legacy SetFileSecurityW copied-descriptor request preserves the actual target
control0x8004, every ACE/principal/byte/identity/creation field and final3-entry
policy, unlike a modern target update which changes stored AI. This is observed
behavior, not a claimed complete attribution of Windows internals.

New correction prepares only a legacy AI-clear target containing inherited ACEs:
retain a read-sharing object snapshot, obtain existing WRITE_DAC without enabling
privileges, refresh only the captured DACL through the demonstrated legacy API,
and verify full captured controls INCLUDING AI plus every ordered ACE/principal and
stable file metadata unchanged. Verify path/object identity around the setter and
close all handles before ordinary ReplaceFile(flags0). Protected/modern/wholly
explicit targets do not request additional DAC access. Any preparation error maps
to static recovery uncertainty, never a1175/1176 cleanup classification. The
disproved stage-only I/O helper is retained only as a test experiment.

The additional DAC requirement for legacy inherited targets is a compatibility
limit: deny safely if unavailable, with no ownership/privilege workaround.
SetFileSecurityW is documented but obsolete; it is chosen only for this bounded
legacy-preservation behavior, with exact postconditions. This retains the existing
cooperating-writer/nonhostile-directory boundary; it is not security CAS against
independent name/ACL changes or a promise of unchanged audit/security-change time.
Captured policy is owner/group/DACL and descriptor controls; SACL ACE contents and
security labels are not queried. The DACL-only API leaves unrequested security
information unchanged without enabling a security privilege.

Local five-variant propagation observation confirms reference/raw/modern-target/
legacy-AI-request/legacy-exact all lose the neutral inherited SID entry after parent
removal; both legacy refreshes keep original stored controls before replacement.
Actual AccessCheck is NOT RUN, and this is not broad effective-access clearance.
An initial parent setup guard failed before its intended forced-legacy setup was
recorded; failed receipt/drafts remain. The actual local token has BA deny-only,
not owner-capable; no BA fixture or privilege change was attempted in that probe.

Evidence: build/native-acl-fix-20261215/mechanism/hosted/metrics-*.json,
mechanism/propagation/result-20261215-133006-18b05889.json and target-refresh/baseline.
Next gates: exact refresh, held readers/denied DAC, native failure/recovery and
parent-inheritance regressions; complete affected normal/race/minimum/strict/vet,
independent review and all8 hosted checks on the actual correction. No merge/P8.

Actual correction local acceptance now PASS: complete config107top-level on
Go1.26.12 normal11.760s/race24.503s and minimum1.25.0 13.138s, no skip/race warnings.
Complete config+DPAPI strictcheckptr2 PASS112/19.610s, configvet0/0.896s. Owned H:
target/strict-stage subset PASS9/1.686s; this does not clear the separate historical
transfer-folder incident. New8 groups cover exact literal refresh/AI, compatible
held readers and final backup/creation/bytes, genuine denied WRITE_DAC, no-DAC skip
paths, unsupported objects/writer contention, recovery/no retry/fresh refusal,
injected1175/1176 after verified actual refresh and reference-vs-published neutral
parent-entry removal. The native1175/1176 calls are injected outcomes, not actual
OS failure reproduction. Backup future propagation and actual AccessCheck remain
unexecuted; initial backup preservation is tested. Independent final review found
no demonstrated blocker and verified both old stage functions moved verbatim to
test-only code. Every original exact ACL gate remains unchanged. Publish only this
complete reviewed correction for final hosted validation; no PASS inferred yet.

## Native Windows permission preservation - stage-only candidates disproved; source-boundary diagnosis

15 December 2026. Hosted minimum on cfa823a FAILS the unchanged exact ACL gates.
The new boundary log proves stored stage AI did change0x8004->0x8404, yet raw final
target policy still becomes3 inherited entries ->6. Stage bookkeeping alone is
therefore not the established fix. V2 removes the additional protection-induced
ordinary-save failures; the original supported-Core ACL finding remains OPEN.
Preserve both failed candidates and all logs; do not integrate either as repaired.

Next is a same-parent diagnosis-only matrix using the raw flags0 native call:
untouched replacement, stage-only DACL, explicit unprotected stage, target-only
DACL, both, and target-only copied AI metadata. Target changes are TEST-ONLY on
generated files; no production target/parent rewrite is approved or implemented.
Require exact policy/principals/metadata before each operation and report actual
stored controls/final exact preservation, with every existing strict assertion
unchanged. This will distinguish original-target inheritance state from stage
state before another production correction is selected. No merge/P8/release.

The complete diagnosis-only matrix is now implemented in
platform/windows/config/replacement_inheritance_mechanism_windows_test.go:
one untouched owned parent, six fresh target/stage/backup sets, exact empty-stage
and pre-replacement policy/principals/metadata, raw ReplaceFile(flags0), final
literal ACL result plus mandatory bytes/identity/creation/principal/backup checks.
Parent permissions must remain unchanged. TEST-ONLY target updates do not authorize
production target normalization, which could require new WRITE_DAC on the target,
affect future inheritance or leave changed metadata after an uncommitted failure.

Final diagnostic execution PASS1top/6variants each: normal2.117s, minimum2.204s,
strictcheckptr2 1.983s; initial executions remain separate receipts. This proves
safe local execution, not native repair: the
ordinary local raw case also passes. Exact-test bounded CI reporting emits at most
12 rows/2304characters each, reassembles fragmented test2json Output lines before
applying row bounds, preserves genuine command failures and filters other
tests/markers; synthetic positive/failure/overflow controls PASS. An initial
report-control worker exceeded Windows command-line length before execution;
corrected owned-file payload/control passed, with original preparation evidence
retained. No production source/pin/dependency/permission changes in this diagnostic
slice. Evidence/beforecopies: build/native-acl-fix-20261215/mechanism. Hosted
same-parent phase evidence is required before selecting the next actual repair.

Current normally published candidate: `cfa823a0f2021eff69ca39fb6d0a23f2064ab3fd`,
verified remote migration head; parent689ee46 and all accepted history preserved.
Both portable Core checks PASS on this exact commit; other hosted checks are
running. [Windows run49489263106](https://github.com/coderbaba0/nearmitra/actions/runs/49489263106).
Revised candidate full local config98 normal/race/minimum and strict config+DPAPI
103/19.503s plus vet0/0.541s PASS. Publication/review receipts are under
build/native-acl-fix-20261215/v2. This observation is local/uncommitted pending
the actual hosted verdict; no merge, feature branch or P8 implementation.

15 December 2026. Hosted689ee46 normal/minimum FAIL: temporary stage protection
does not stop natural-parent3->6 entry duplication. Additional ordinary-save
failures are retained. A new9-case owned probe reproduces their mechanism:
protecting an already duplicated6-entry stage canonicalizes it to3 explicit
entries, correctly rejected by the strict guard. DACL-only persistence instead
retains all6 ordered entries; on a natural3-entry stage it stores AI0x8404 while
keeping every inherited marker. Evidence: duplicate-probe/result-*.json under
build/native-acl-fix-20261215. The protection approach is withdrawn, not accepted.

The revised candidate only establishes actual inheritance bookkeeping through
SetSecurityInfo(DACL_SECURITY_INFORMATION) on the completed owned stage. Require
literal original ACE bytes/order/count/markers, protection, principals/defaults
and metadata before publication; only AI bookkeeping may differ. Already protected
or current-model stages stay untouched. No target/parent mutation, normalizing of
duplicates, privilege, new replacement API or permission exception. New six-entry
regression and direct null/empty policy controls accompany the change. Local
config98 normal18.995s/race31.247s/exact-minimum20.325s PASS; strict native checks
are recorded separately on the identical candidate. Exact hosted repair is UNPROVED.
Current baseline/beforecopies: build/native-acl-fix-20261215/v2. No integration/P8.

### Historical first correction candidate - hosted FAIL

15 December 2026. Complete reviewed native correction checkpoint
`689ee469970a354ad023ff9f294d637af0867cab` was normally pushed to the existing
migration branch; independent remote readback matches exactly. Parent8242c24,
accepted1832088/d848020 and all history preserved. Main/develop remain unchanged,
feature/p8-dynamic-ui absent. All8 hosted checks started on this exact commit;
no failed gate has been bypassed. Hosted verdict is PENDING, not fixed/PASS yet.
[Windows CI49487335096](https://github.com/coderbaba0/nearmitra/actions/runs/49487335096).
Receipts: build/native-acl-fix-20261215/checkpoint.json/push-result.json/hosted.
This running-status paragraph is local documentation pending final observed results.

15 December 2026. The maintainer explicitly asks to fix the demonstrated hosted
Windows permission failure correctly. Resume diagnosis and a narrow, evidenced
native correction from8242c24; preserve the three inherited uncommitted closeout
documents and every earlier receipt. Baseline/beforecopies/public tracked hashes:
build/native-acl-fix-20261215/baseline.json. No merge or P8 implementation starts
before the required validation gates pass.

First isolate parent inheritance from natural-vs-legacy descriptor preparation:
the previous generated legacy parent also changed its ACL. Test same-parent
fixtures and exact opened-object policy/owner/group before payload and after
publication. Investigate only the owned stage, keeping original target/parent
permissions unchanged. A candidate must preserve final ordered ACEs/rights/flags,
protection, principals, file identity/complete bytes, creation metadata, backup and
pending recovery behavior. No privilege enablement, deduplication of failed policy,
ignore-ACL flags, dependency/tool-pin changes or real-user file operations.

Review the concrete native proposal before adoption. Validate the reproduced
failure and focused package normal/race/exact-minimum/native safety tests, then
the necessary current-candidate and hosted gates. Prior5PASS/3FAIL stays historical;
this new authorization is not a PASS or approval of a particular unproved fix.

The reviewed candidate now protects only the completed unpublished stage inside
native replace, then uses the same flags0 ReplaceFileW. Its same opened-object
checks retain identity, byte extent, creation/write metadata, principals and every
ordered ACE except permitted temporary inherited-marker clearing/protection.
The original target/parent, initial empty stage, locks, markers, first-create and
recovery rules stay unchanged. Final published DACL/protection/inherited markers
remain subject to every existing strict assertion; no duplicate is accepted.

Local complete config98top-level tests PASS on Go1.26.12 normal7.511s/race27.703s
and exact minimum1.25.0 normal8.587s, zero skip/race warnings. Complete config+DPAPI
strictcheckptr2 PASS103top/8.464s; configvet PASS0/0.782s. New native coverage checks
target/backup policy, identity/bytes/creation time, stage idempotence, sharing and
unsupported-object refusal, retained recovery/fresh-owner refusal/no retry, and
negative ACE/principal/default/control changes. Existing8 stage experiments are
byte-unchanged. Independent code/recovery review found no demonstrated blocker.

Initial restricted local run FAILED: current-user DPAPI cases and two new sharing
tests. The sharing tests exposed security-only opens not establishing payload
exclusion; the helper now requests GENERIC_READ|WRITE_DAC, already required by
ReplaceFile. Final isolated actual-user runs pass. Preserve the failed receipt;
no production credential policy changed. The 48-case standalone matrix establishes
local compatibility only: ordinary replacement also passed locally and hosted
duplication was not reproduced. Hosted natural-parent checks remain decisive.

Evidence: build/native-acl-fix-20261215/proposal.json, repro, local-*.json,
strict-*.json, baseline/beforecopies and review/checkpoint receipts. Candidate files:
platform/windows/config/persistence_native_windows.go plus new private
replacement_stage_windows.go/replacement_stage_windows_test.go and the three
continuity documents. Publish only this complete reviewed candidate for the eight
required hosted contexts; keep any new failure FAIL. No merge/P8/settings/release.

## Integration STOPPED at required hosted failure - replacement boundary identified

15 December 2026. Latest normally published and independently verified migration
checkpoint: `8242c2470afdd9827c8ab1396d55a178360a424c`, parent16ae8cc, branch
chore/monorepo-migration-20261214. Checkpoints1832088/d848020 and all history remain.
Fresh remote main/develop still equal f3bacc5/0342bbd; feature/p8-dynamic-ui is absent.
No PR/merge, force push, branch deletion, settings change, release or P8 code.
The maintainer's failed-CI stop condition prevents the conditional integrations.

SDK-cache correction is now confirmed by the complete hosted protocol/MCP PASS:
[run49477681851](https://github.com/coderbaba0/nearmitra/actions/runs/49477681851).
Both portable Core lanes, security and Android/Flutter PASS. Final result:
5 of8 required checks PASS; Windows normal/minimum/race FAIL:
[run49477681839](https://github.com/coderbaba0/nearmitra/actions/runs/49477681839).
All8 checks have completed on8242c24; none is missing or pending. Current Android
success is [run49477681828](https://github.com/coderbaba0/nearmitra/actions/runs/49477681828),
independently verified after its earlier running snapshot. Previous16ae8cc results
remain separate historical evidence.

The new strict hosted diagnostic localizes the native failure: all descriptor
variants preserve the exact empty-stage DACL/principals before payload; the natural
inherited fixture changes3 entries into6 only after ReplaceFileW. Captured, AI-aware,
DACL-only and explicit-principal copies all fail that final check. All four forced
legacy variants pass, so neither the descriptor's visible legacy bits nor local
unprivileged PASS alone faithfully explains the hosted natural-parent condition.
No clone variant is an established fix. No production storage/permission code
has been changed, no duplicate entry has been accepted, and the blocker is OPEN.

Evidence: build/github-ci-resume-20261215/hosted/*-job.log and timestamped8242c24
snapshots; staging-checkpoint/checkpoint.json/push-result.json/review.json;
review/staging-regression-review.json; native-config/staging-regression. The actual
empty-stage/publication test is
platform/windows/config/native_staging_acl_windows_test.go. All eight experiment
outcomes are reported even when successful variants share a failed package.
Local diagnostic runs pass normal/minimum/strict checks but do not clear hosted
Windows. All earlier failed attempts and successful accepted results are preserved.

Exact next work after this stop is a reviewed preservation proposal based on the
hosted replacement/parent-inheritance behavior. Establish natural-parent ACL/control
and effective inheritance behavior, actual owner/group and legacy-vs-natural
differences before selecting an implementation. Preserve exact requested policy,
owner/group, atomic identity/bytes, creation metadata, sharing and recovery rules.
Do not blindly deduplicate ACEs, ignore merge errors, switch replacement APIs,
enable privileges, alter user ACLs or exclude the failing tests. A proposed native
change must demonstrate the failing context and pass its focused normal/race/
minimum/native gates plus all8 hosted checks before any integration resumes.

Final hosted snapshot and closeout manifest:
build/github-ci-resume-20261215/integration-stop.json. Remote main/develop/migration
hashes were read again unchanged; no feature/p8-dynamic-ui remote branch exists.
Current closeout notes in status/decisions/risk are local and uncommitted; index
empty. No further code/publication is performed after reporting this blocking
required failure. Remote already-started CI may finish independently. Local owned
test processes have completed; no installed app was stopped. All deferred
integration requirements remain unchanged. P8 plan approval is still required.

## Current hosted gate - four PASS; native ACL preservation remains blocking

15 December 2026. Reviewed test/tooling checkpoint
`16ae8ccc5c9c774aba678171dfa52692a3e8d96f` was normally pushed and independently
verified on chore/monorepo-migration-20261214. All prior checkpoints/history are
preserved. No PR/merge, feature/p8-dynamic-ui branch or P8 implementation.
Local prospective develop/main merge trees are clean and equal the candidate,
but that does not authorize promotion with failed validation.

Final hosted16ae8cc result: **4PASS/4FAIL**. Both portable Core lanes, the complete
source/mapped-SDK security job and Flutter/native Android job PASS. The XML getter
correction is confirmed by hosted Android success. Protocol contract checks PASS78;
the next SDK-suite setup fails because the cold cache lacks already-pinned
go-cmp0.7.0/x-tools0.42.0 test sources. A complete preparation fix is locally proven
on Go1.26.12/1.25.0 with isolated cached sources, unchanged manifests and234SDKfiles:
prefetch the actual two SDK packages' test graph before offline validation. It is
currently uncommitted in protocol-ci.yml and the Windows race preparation only.
Do not download unrelated full-graph modules or add unused checksums.

All three Windows lanes FAIL on a further, genuinely different native condition:
the existing inherited DACL changes from3 inherited ACEs to6 entries (3 explicit
plus the original3 inherited). The strengthened comparison correctly rejects
this; do not deduplicate it or waive inheritance preservation. This is a supported
Core storage finding, distinct from the deferred H: transfer-folder incident.
Earlier local descriptor-field/zero-link findings remain valid but do not resolve
this new hosted delta. Production code has not been changed for it. A bounded
local matrix preserved exact stage/published policy in24 cases;12 attempts to
prepare an Administrators-owned target stopped with INVALID_OWNER before staging.
No privilege/token change was attempted, and those preparation failures are not
PASS. Local AI-aware copying is therefore not a verified production correction.

A complete diagnosis-only regression now checks natural and deterministic legacy
fixtures across4 independent descriptor variants (8subcases). It inspects the
actual empty stage before payload and the published object after ReplaceFile,
requiring exact DACL/principals/identity/bytes. Test-only legacy fixture setup is
confined to owned temp files. Focused normal/minimum and strict-checkptr pass;
that does not clear the hosted defect. Bounded variant outcome reporting is kept
visible even if that probe passes while another test fails. The next reviewed
checkpoint combines this reporting/regression with the completed SDK-cache fix;
it supplies hosted phase evidence without a speculative production permission
change. No broad grants, new privilege, user-store migration or test suppression.

Evidence: [Windows run49474082013](https://github.com/coderbaba0/nearmitra/actions/runs/49474082013),
[protocol run49474082011](https://github.com/coderbaba0/nearmitra/actions/runs/49474082011),
[Android PASS49474081969](https://github.com/coderbaba0/nearmitra/actions/runs/49474081969),
[security PASS49474082364](https://github.com/coderbaba0/nearmitra/actions/runs/49474082364),
[Core PASS49474082095](https://github.com/coderbaba0/nearmitra/actions/runs/49474082095).
Local receipts: build/github-ci-resume-20261215/hosted, sdk-test-cache and
native-config. Current risk is recorded in [the risk register](DEVELOPMENT_RISK_REGISTER.md).
Next: establish the exact stage/replacement cause, preserve the requested DACL
before payload/publication with a reviewed narrow fix, validate it and the complete
candidate, then obtain all8 hosted PASS results before any conditional integration.
All prior successful tests/failures and deferred integration requirements remain.

## Resumed by maintainer - complete the hosted CI corrections before integration

15 December 2026. The maintainer explicitly resumed the work paused below. HEAD
and independently refreshed origin migration remain
`1739ba749ed898aed342d2a1a46d65b12352236f`; remote main/develop still match the
recorded f3bacc5/0342bbd heads. The inherited four pending test/tooling files and
the pause-status update are preserved, with an empty index. No PR/merge, feature
branch or P8 implementation has started. Complete/review fixes before publishing;
all required hosted checks still gate the authorized integration sequence.

Final hosted1739ba7 result is now observed: **3PASS/5FAIL**. Both portable Core
lanes and the complete security job PASS. Windows normal/race/minimum and protocol
FAIL as recorded below. Android also FAILS: its NDK setup, Flutter analyze/tests
and Gradle native build/unit-test task completed successfully, but the following
PowerShell report check failed. Existing JUnit XML has a `name` attribute;
PowerShell's XML adapter returns that attribute through `.Name`, whereas
`.get_Name()` returns the actual `testsuite` element tag. The one-line checker
correction passed the existing11-test reports and negative
controls, retaining all count/failure/error/skip gates. This does not relabel the
old hosted job PASS. See [Android run49303518798](https://github.com/coderbaba0/nearmitra/actions/runs/49303518798).

The unchanged HTTP profile/composite/Job file tests reproduce3FAIL under an owned
directory's 8.3 alias and3PASS through its canonical path. Runner normalization
addresses that proven mechanism; actual hosted TEMP spelling still needs
observation. Retain the already-passing normal/race/minimum focused IPC ACL runs.

Native comparison failures were subsequently reproduced with a default C: temp
fixture containing OWNER_RIGHTS entries, after the initial four local parent-ACL
variants had not reproduced them. Published ACE bytes/order/rights and explicitly
queried owner/group were unchanged; DACL-only GetSecurityInfo returned different
incidental O/G descriptor fields. Removing the last backup name also cleared only
INHERITED_ACE on the same zero-link held object, with principals and rights intact.
The test correction compares the requested DACL's presence/null/defaulted state,
protection/AR controls, descriptor/ACL revision and ordered raw ACE bytes, retaining
the existing AI bookkeeping exception. It separately verifies explicit owner/group
and defaulted flags on identity-checked opened objects. Only observed ID clearing
on the same verified zero-link old handle is accepted; added markers, linked-file
changes, other flags, rights/SID/entry/order/principal changes remain rejected.
Byte/identity/in-place-write/recovery assertions and production storage are intact.
Synthetic RED/negative controls and whole config-package Go1.26.12 normal/race,
exact Go1.25.0 PASS93top each (7.166s/24.076s/19.636s), zero failures/warnings/skips.
This supersedes the interim diagnostic-only investigation; old receipts remain.
Focused strict checkptr=2 PASS12top across both modified packages (18.996s) covers
the new unsafe test helpers; no failed/skip/race-warning events.
Hosted confirmation remains required; no old failed job is relabeled PASS.

Production file guards, permissions, dependencies/SDK and accepted regression
receipts remain unchanged. No full passing suite is repeated without a technical
reason. Next: finish exact candidate/source/private/license review, publish only
the complete reviewed test/tooling correction and collect required hosted evidence.
No P8 code; merges remain blocked until every required check actually passes.

Resume evidence: `build/github-ci-resume-20261215/resume-baseline.json`, with exact
inherited file hashes and beforecopies, plus per-investigation receipts below
that root. Correction to the historical pause note: the prior turn was interrupted
after saving the Markdown; `ci-diagnosis/pause-state.json` was never written.
The new receipt records the actual resumed state and does not reconstruct a
missing historical manifest. All earlier failures/receipts remain intact.
Remote security settings and all deferred integration requirements are unchanged.

## PAUSED by maintainer - CI diagnosis and exact resume checkpoint

14 December 2026, 19:40 IST (14:10 UTC). **Work is paused at the maintainer's
explicit request.** Preserve every committed/uncommitted change and all history.
No further implementation, tests, commit/push, PR merge or branch creation while
paused. Do not push the incomplete working tree. Resume only on maintainer
instruction; P8 implementation still requires separate plan approval.

Current branch: `chore/monorepo-migration-20261214`; HEAD and last independently
verified origin migration head: `1739ba749ed898aed342d2a1a46d65b12352236f`.
Its parent is `137d2706c5841ecaa1412fdaac73558678c571b8`; accepted migration
`d848020b70d32286295a3ef1fdc5bad5186fcaef` and protected P7 checkpoint
`1832088c8a0d3b7b8123e4ddea0442dffdaa2c3d` remain ancestors. No history rewrite.
Last audited remote main: `f3bacc5d810135ee17be8b64f9f86360b839c872`;
develop: `0342bbd24291164388ba23c98fe4586cc5460bb0`. Refresh these on resume;
local main/develop differ from their origin snapshots and must not be assumed
current. No migration/develop/main PR or merge, release or feature/p8-dynamic-ui
branch was created. The earlier conditional merge authorization remains gated.

Completed and already published in1739ba7, BEFORE the pause:

- Fixed race compiler preparation for the pinned upstream archive's one exact
  zero-byte directory alias `share/nsis/Bin/` and `share/nsis/bin/`. Archive/compiler
  hashes,9703entries/762570034expanded bytes/9446files remain checked. Original
  rejection reproduced; corrected listing and10 unsafe-input controls passed.
- Prefetched the existing selected module graph metadata before offline SDK
  analysis. Isolated-cache RED/GREEN established the missing metadata and17-module
  graph; no dependency/manifests/SDK changes or network inside offline analysis.
- Prepared existing NDK27.0.12077973 and28.2.13676358 only in the disposable hosted
  runner, verifying exact revisions. No workstation installation, automatic license
  acceptance or Gradle auto-download. Wrapper/dependency/11native-test gates remain.
- Added bounded JSON-escaped subprocess failure logs. Nine CI/continuity files
  reviewed, focused negative/static controls passed;1,214 application inputs and
  all234SDK files unchanged at that commit. Normal push and exact remote readback
  passed. Older failed runs/receipts remain intact; successful local regressions
  were not repeated wholesale.

Latest OBSERVED hosted state for1739ba7, before pausing:

| Required check | Observed result / evidence |
| --- | --- |
| Portable Core Go1.25.0 and1.26.12 | Both PASS; [Core run49303518779](https://github.com/coderbaba0/nearmitra/actions/runs/49303518779) |
| Source, local SDK and dependency security | Complete job PASS, including mapped SDK analysis; [security run49303518737](https://github.com/coderbaba0/nearmitra/actions/runs/49303518737). This is scoped scanner evidence, not global/history/legal clearance. |
| Windows normal, race and exact minimum | All3 FAIL; [Windows run49303518816](https://github.com/coderbaba0/nearmitra/actions/runs/49303518816). Actual failed-test output is retained; no waiver/skip. |
| Runtime and MCP compatibility | FAIL at audioipc ACL assertions after compiler setup passed; [protocol run49303518873](https://github.com/coderbaba0/nearmitra/actions/runs/49303518873) |
| Flutter/native Android | Last observed IN_PROGRESS at native Gradle unit tests; Flutter analyze/tests and both NDK setup checks passed. Final native result NOT YET OBSERVED; [Android run49303518798](https://github.com/coderbaba0/nearmitra/actions/runs/49303518798). |

Already-started hosted jobs may finish while this work is paused. Their later
results have not been fetched or assumed PASS. No new job/rerun/cancellation was
requested for the pause. Local focused test processes completed; no installed
user process was stopped and no owned local test command remains running.

Failure analysis and current uncommitted work:

1. **Confirmed ACL display mismatch:** the hosted Windows account is rendered as
   `LA` in `O:LAD:P(D;;FA;;;NU)(A;;FA;;;LA)`. Two tests compared SDDL display text
   against a numeric SID. Pending test-only changes compare binary owner/ACE SIDs,
   protected DACL, exact deny-NETWORK/allow-user order, masks, flags and entry count.
   Files: `platform/windows/audioipc/pipe_windows_test.go`,
   `ui_bootstrap_windows_test.go`, and new `pipe_security_windows_test.go` in that
   same directory. Four focused groups PASS on Go1.26.12 normal/race and exact
   Go1.25.0; alias controls plus20 invalid ACL cases preserve/strengthen assertions.
   Initial sandbox cache AccessDenied and an incorrect arbitrary-domain RID500
   fixture failure were retained; the final fixture resolves Windows' actual LA
   SID in memory and passed. Production IPC permissions are unchanged.
2. **Profile/composite/job file failures:** Windows jobs rejected generated local
   files; downstream Job approval test panicked after its read returned no value.
   These paths share the intentional EvalSymlinks/exact-path/ordinary-file guards.
   A public 8.3 alias locally reproduces the lexical mismatch. Hosted TEMP alias
   remains a hypothesis because the failed runner did not print its temp root.
   Pending `scripts/ci/validate.py` canonicalizes the existing temp parent before
   creating the owned fixture root and prints original/canonical paths. Production
   file guards stay unchanged. That runner change still needs hosted confirmation;
   it is not a claimed fix of all file failures. Pending reporting also includes
   Go build-output events so setup failures remain visible.
3. **UNRESOLVED native inherited access:** config tests fail inherited-DACL
   preservation and held-snapshot access checks. A display alias alone does not
   establish their cause. Affected tests are
   `TestHistoryPublicationEvidenceNativeFirstCreateAndReplacement`,
   `TestGuardedHistoryNativePublicationAndLegacySemantics`,
   `TestNativeConfigNormalizesInheritedACLFixture` and
   `TestConfigSnapshotRemainsCoherentAcrossGuardedReplacement` in
   `platform/windows/config`. Existing comparisons remain unchanged. Adding
   before/after synthetic DACL diagnostics was proposed but NOT applied before
   pause. Do not normalize away changed ACEs, weaken comparisons or change
   production storage permissions without establishing the actual delta.

At pause the index is empty. Retain the four pending source/tooling files above
plus this status update as uncommitted work; do not stage or discard the new
test helper. No production Go/UI/Android/SDK code or dependency pin was changed.
Paused-working-tree hashes and the exact modified/untracked inventory are saved
locally in `build/github-merge-audit-20261214/ci-diagnosis/pause-state.json`.

Exact next steps AFTER an explicit resume:

1. Read this section and pause-state.json; verify branch/HEAD/index/working-tree
   hashes before editing. Refresh actual remote heads and the last Android result.
   Preserve all failed attempts. Do not rerun already-passing focused tests without
   a changed source or specific concern.
2. Review the pending ACL test/helper and temp-path harness changes. Confirm the
   hosted original/canonical temp path and reproduce the file guard failure before
   calling it resolved. Inspect the full retained Windows failures, including the
   normal audioipc120s timeout and Job-test nil panic; neither is separately cleared.
3. Establish native config before/after DACL/ACE/control differences using scoped
   synthetic diagnostics or a faithful local fixture. Classify real permission
   drift versus representation differences; complete and validate a narrow fix
   while preserving every access/identity/old-snapshot assertion. Do not publish
   the current incomplete candidate as a completed fix.
4. Review the complete final diff/private/generated/license exclusions and current
   source/SDK preservation. Only after a complete reviewed candidate is ready,
   use the authorized normal checkpoint/publication workflow and verify exact
   remote hash. Obtain all8 required hosted PASS results on the applicable
   candidate; never bypass failed/cancelled/missing checks.
5. Only then refresh permissions/rules/ancestry and perform live conflict/scope
   review. Conditional sequence remains PR merge commit migration -> develop,
   validate merged develop, PR merge commit develop -> main and verify, then
   create/push feature/p8-dynamic-ui from updated develop. Stop/report any failed
   gate, missing permission or conflict. No force push, branch deletion or release.

Evidence root: `build/github-merge-audit-20261214/ci-diagnosis`; original remote
audit is in `authenticated-resume/remote-audit.json`. Keep checkpoint.json,
push-result.json, timestamped hosted snapshots,49303518816/49303518873 failure logs,
compiler/result.json, sdk/cache-proof-*/result.json, sdk/file-path-diagnosis,
android-static-review/result.json, acl/focused-result.json and merge-scope-review.json.
The focused ACL receipts point to exact commands/source epochs under
`build/repository-migration-20261214/validation/ci-acl-focused-*`.

Repository settings are unchanged: branches unprotected/no enforced contexts;
secret scanning, push protection and Dependabot security updates disabled at the
audit. Project checks still apply. Main's19 unique historical commits have zero
net file changes from the common ancestor, but live mergeability remains untested.
Independent Core, functional existing UI, licenses/private exclusions and all
Android/identity/Nearby-WAN/ZIP/H:transfer/hardware/browser/two-machine/deployed
integration deferrals remain preserved. **P8 remains preparation only.** Earlier
progress sections below are historical and do not override this explicit pause.

## Current GitHub integration gate - failed hosted CI under investigation

14 December 2026. Published migration/planning checkpoint
`137d2706c5841ecaa1412fdaac73558678c571b8` is verified on origin. The maintainer
conditionally authorizes PR merge commits migration -> develop -> main, followed
by feature/p8-dynamic-ui from validated develop. All required checks must pass;
failed checks, conflicts or missing permissions stop dependent Git operations.
No PR/merge or P8 feature branch has been created at this audit checkpoint.

Actual first hosted execution: portable Core Go1.25.0 and1.26.12 PASS; Windows
normal/race/minimum, protocol, mapped-SDK security and native Android jobs FAIL.
These failures supersede earlier NOT RUN statements for this published epoch.
Race/protocol preparation rejects the pinned archive's case-alias directory;
native Android lacks existing required NDK pins on the runner. Full Windows and
mapped-SDK subprocess errors were hidden in runner-local receipts; diagnostic
reporting and exact preparation are being repaired without weakening gates.
Flutter analysis/tests and the application source security scan passed their
individual steps; the containing jobs remain FAIL. No security finding clearance
or full Windows pass is inferred from preparation errors.

Remote heads at the audit: main f3bacc5, develop0342bbd, migration137d270.
Account has push/admin access; branches are unprotected with no enforced status
contexts. Secret scanning, push protection and Dependabot security updates are
disabled. Settings remain unchanged; project CI requirements still apply.
Accepted local regression results and1832088/d848020/history remain intact.
Evidence: build/github-merge-audit-20261214. All integration deferrals remain;
P8 implementation still needs plan approval. No releases or force pushes.

## Current sharing scope - accepted Core/migration and P8 plan on GitHub

14 December 2026. The maintainer explicitly requests publishing the completed
accepted Windows Headless Core work to GitHub. Authorized delivery is a reviewed
documentation checkpoint and normal push of current branch
`chore/monorepo-migration-20261214` to the existing origin. This carries scoped P7,
accepted migration/reservations, and the read-only P8 plan; no P8 implementation.
Protected ancestors d848020 and1832088 remain intact. Earlier no-push restrictions
below are superseded only for this requested publication; no merge, force push,
remote settings, release or additional restructuring is authorized.

Content review verifies private/generated exclusions, licenses, 1,214 unchanged
application inputs and234SDKfiles. No successful regression rerun or app/browser/
hardware activation. Exact commit/parent/tree and independent remote-head readback
are recorded in local build/github-push-20261214 receipts. A successful Git push
does not certify hostedCI: its execution/result must be reported separately.
Remote account/security settings remain UNVERIFIED/UNCHANGED; deferred identity/
Android/Nearby-WAN/ZIP/H:transfer/hardware/browser/two-machine/deployed requirements
keep their recorded status. P8 plan approval is still the next development gate:
[implementation plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md).

## Current checkpoint - accepted migration committed locally; P8 plan ready for review

14 December 2026. Final approved LOCAL migration checkpoint:
`d848020b70d32286295a3ef1fdc5bad5186fcaef`, parent
`1832088c8a0d3b7b8123e4ddea0442dffdaa2c3d`, branch
`chore/monorepo-migration-20261214`. Parent/tree/ancestry and all 1,449 staged public
blobs were verified; index/worktree clean immediately after commit. No push or
remote settings change. Git identity was unset; the prior clearly labeled local
checkpoint author was reused process-only, without Git configuration changes.
Private configurations/generated outputs excluded; licenses, 234 SDK files and
1,214 application inputs preserved. Final content and documentation reviews passed.
No successful regression suites were repeated. Evidence:
build/repository-migration-20261214/final-checkpoint/checkpoint.json.

Read-only P8 preparation is complete; implementation NOT STARTED. Review
[the proposed implementation plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md),
[20-screen feature parity](P8_UI_FEATURE_PARITY.md) and
[design/source review](../architecture/P8_UI_DESIGN_REVIEW.md).
The complete master/Section17/P8 requirements, actual 11-pane Windows UI, all20
original design mockups/index and11historical screenshots were reviewed. The plan
retains HTML/CSS/plain JS, one authoritative Core, existing UI until validation,
safe declarative rendering/registry/actions, presentation workspaces/in-app panels,
phased parity migration and actual browser/accessibility gates. Native detachable
windows/new dependencies remain separate feasibility decisions; SDKs stay P9.

Only this plan/review/continuity documentation follows the migration commit; it is
uncommitted for maintainer review. Source/design assets/build/CI remain unchanged.
No app/browser/hardware/model launch, tests, builds or tool/dependency setup during
P8 preparation. Source/hash/link checks verify documentation only; saved source/
design review records are not executable acceptance or implementation approval.
Evidence: build/p8-preparation-20261214.
Hosted CI NOT RUN, remote settings UNVERIFIED/UNCHANGED. All P7 identity/Android/
Nearby-WAN/ZIP/H:transfer/hardware/browser/two-machine/deployed deferrals retain
actual status; changed-UI browser validation is a future P8 exit gate, not waived.
Next action: maintainer approval/corrections of the P8 plan. No implementation,
further restructuring, public SDK/platform development, release or remote push.
Earlier snapshots below remain historical.

## Latest maintainer decision - migration accepted; final local checkpoint authorized

14 December 2026. The maintainer accepts completed restructuring,15README-only
future leaf reservations and existing local validation. Final staged/unstaged
content/privacy/license/artifact/docs review and a local migration checkpoint
are explicitly approved. Preserve1832088/history; no remote push/settings changes.
No successful regression rerun or further restructuring without technical cause.
See [checkpoint scope and review](REPOSITORY_MIGRATION_CHECKPOINT.md).

After checkpoint verification, prepare a read-only P8 review/implementation plan
from the full master specification, Section17, current execution plan, actual
Windows UI and available design references. Existing functional UI and independent
Core remain unchanged. No P8 implementation until the maintainer approves the plan.
HostedCI NOT RUN, remote settings UNVERIFIED/UNCHANGED; all accepted P7 integration
deferrals retain their actual status. Earlier pending-review/no-commit snapshots
below describe earlier authority, superseded only by this explicit instruction.

## Current documentation slice - reserved future paths, implementation deferred

14 December 2026. Maintainer-approved README-only reservations: four future OS
bindings, three P9 public SDKs, four dedicated transports and four dedicated
providers. All15leaf paths are NOT IMPLEMENTED; sdk/ is a reserved parent. Parent
READMEs explain protocol/extension/example/benchmark responsibilities without
inventing unnamed child folders. See [complete tree/module status](../architecture/REPOSITORY_STRUCTURE.md).

Working Core/runtime/apps, dependencies, manifests, SDK patch and workflows remain
unchanged. No package/module/build/CI targets are introduced. This slice verifies
documentation links, source hashes and unchanged package/graph discovery only;
it does not rerun or relabel migration's completed regression/race/hardware tests.
Original P7/migration validation, checkpoint1832088 and staged index are preserved.
Evidence/rollback: build/repository-migration-20261214/reserved-structure.
No commit/push, future implementation, P8, public SDK development or release.
Earlier completed-migration notes below remain historical evidence.

Current slice verification PASS: both exact compilers retain44application packages
and identical per-compiler graphs;15reserved leaves contain README only;257public
directories mapped;170local links checked with0broken. Source/workflow/hash guards
preserve all1214application inputs,234SDKfiles and the existing staged Git index.
The initial minimum-compiler cache AccessDenied and generated bytecode guard stop
remain recorded as preparation failures; corrected runs passed without source or
global configuration changes. No full application tests were rerun for docs only.

## Current migration - local technical validation PASS; maintainer review next

14 December 2026. Approved M0-M7 implementation and required local validation are
complete. See [the migration report](REPOSITORY_MIGRATION_ACCEPTANCE.md),
[path inventory](REPOSITORY_MIGRATION_PATHS.tsv) and
[dependency report](REPOSITORY_MIGRATION_GRAPH.md). Local P7 checkpoint1832088;
branch chore/monorepo-migration-20261214. Migration is staged/uncommitted; no push.

PASS: full Windows Go37/1565 normal and race (zero race warnings), exact minimum
Go1.25.0 full37/1565, vet0, actual MCP child race, SDK451 normal/race/bounded fuzz,
checkptr5packages/119, max16MiB/4KiB0.211s normal/2.199s race with decoder retirement,
JS54files/632, Flutter136/analyzer0, actual nativeGradle11. Fresh public Git-index
checkout independently passed fullGo/JS/Flutter/nativeGradle offline; final portable
SDK1.0 fixture passed on both compilers. Historical failures/skips are qualified.
Current source/Core/desktop/MCP and mappedSDK scans:0findingIDs in executed scope.
Four dependency graphs equal prior closures; all234SDK files preserved and780-file
review finds zero productionbody/API/authority/ABI changes. One authoritative Core.
Actual current Core/CLI/fourMCP/oldSDK client: cached reads0extra source requests;
explicit simulated reads/restart/revoke/exit0/closed/EOF PASS, all children closed.

1288 public tracked moves;16generated logs de-tracked/local retained;9approved
private local configs byte-preserved/ignored/untracked. No global tool/dependency
change. Six configured workflows passed local checks; hostedCI NOT RUN and remote
settings unchanged. Original P7 receipts and deferred identity/Android/WAN/ZIP/
H:transfer/browser/hardware/deployed risks retain their actual status. No P8/public
SDK/release/destructive Git. Next action is maintainer review, then separate P8
approval. Earlier progress notes below describe prior checkpoints.

## Current migration ? full normal/race passed; M7 final gates running

14 December2026. Approved migration implemented:1288 public path moves, same Go
module/minimum/dependencies, private Windows UI and one authoritative Core. Local
checkpoint1832088; branch chore/monorepo-migration-20261214; no push/remote settings.
Nine private config files moved byte-for-byte by explicit approval; all ignored/
untracked, no contents logged.16generated logs untracked with local/history retained.

Current PASS: fullGo37/1565normal147.994s, fullrace37/1565 400.309s/zero warnings,
actualMCPchildrace2cases13.405s, SDKrace451/53.405s, boundedSDKfuzz with exactpin/
source parity, strictcheckptr5/119, JS632/0skip, Flutter136/analyzer0 and nativeGradle
11/0fail. Exactmax16MiB/4KiB0.211snormal/2.199srace with decoder retirement. Independent
780Go-file review confirmszero productionbody/API/authority/ABI changes;234SDKbytes,
licenses/goldens preserved. Graphs216/220/206/245 equal old closures after pathmap.
QualifiedmappedSDKscan259packages/2721sourcefields/0gaps/0IDs. HostedCI NOTRUN.

Exactminimum Go1.25.0, finalclean-source build/tests, actualsource/binaryscans and
CLI/MCP live parity are running/pending; final migration verdict is NOT YET PASS.
See REPOSITORY_MIGRATION_ACCEPTANCE.md and build/repository-migration-20261214.
Frozen1214publicinputs/all234SDK SHA4724a227c2f5419a0a8fef422c90bb1b4cd3864ce3476a5e31c74cb13da75554.
P7 scoped acceptance and deferred integration risks remain unchanged; no P8/SDK/
release/push/destructive Git. Earlier status snapshots below are historical.


## Current migration ? approved plan; M0 checkpoint verified

14 December 2026. The maintainer approved docs/REPOSITORY_RESTRUCTURING_PLAN.md
and incremental migration/validation, with no push, remote settings, P8 or release.
Verified local scoped-P7 checkpoint: 1832088c8a0d3b7b8123e4ddea0442dffdaa2c3d;
branch chore/monorepo-migration-20261214. Reviewed 57 exact checkpoint paths and
actual staged blobs for private/config/generated/unrelated material; no pattern
findings in that limited review. A whole-history secret clearance is not claimed.
Author was explicitly process-local NearMitra Local Checkpoint <checkpoint@localhost>
because repository identity was unset; global/local Git configuration unchanged.

M1 portability/boundary scripts and CI/governance are in progress. M2 public Flutter
move is authorized after baseline PASS (analyzer0,136tests, supplementalJVM11);
private ignored local files remain untouched pending exact handling. Root-relative
Go ignore directives were proven on both exact1.25.0 and approved1.26.12 with a
broken evidence-package negative control; root module promotion retains full
recursive test coverage. No dependency/minimum/global tool change. Checkpoint,
move-map/beforehashes and stage outcomes: build/repository-migration-20261214.
Earlier planning-only/correction holds below are historical, superseded only by
this explicit approval. P7 evidence and deferred integration risks remain intact.


## Current maintainer decision — scoped P7 closure approved

14 December 2026. The maintainer explicitly states: **"I approve the scoped P7 final closure."**
P7 is **SCOPED COMPLETE — Independent Windows Headless Resource Core Readiness**,
on the accepted source/test epoch in [the final report](P7_INDEPENDENT_CORE_ACCEPTANCE.md).
This supersedes the earlier correction hold and pending-closure status below;
all historical PASS/FAIL/DEFERRED results and integration requirements are preserved.
It does not certify hardware, browser, Android, WAN, deployed or release readiness.

The next authorized step is repository audit and a reviewable migration proposal,
following the complete [GitHub management document](../governance/NearMitra_GitHub_Management.md).
See [the repository audit and migration plan](../REPOSITORY_RESTRUCTURING_PLAN.md).
**PLAN ONLY: no file moves, branch/commit/push, P8, public SDK or release work.**
The maintainer must approve the restructuring plan first; migration and its validation
must finish before a separate P8 decision. No runtime test/build was rerun for this
documentation update. All closure-pending statements below are historical snapshots.

## Historical decision — correction hold superseded by explicit closure approval

14 December 2026. The maintainer selected **Keep P7 open for corrections**.
Status: **OPEN — CORRECTIONS REQUESTED; closure is not approved.** The scope
remains Independent Windows Headless Resource Core Readiness. Specific correction
items have not yet been supplied; a concise clarification request is pending.
Do not invent a correction list or infer approval from the earlier technical
assessment. Preserve all source, checkpoints and executed PASS/FAIL/DEFERRED evidence.
The engineering assessment below remains subject to the requested corrections.
No P8, public SDKs, GitHub restructuring or release preparation may start.
This decision changes documentation status only; no test or build was rerun.


## Historical pre-approval checkpoint — independent Core technically ready

14 December2026. Explicit revised P7 scope is Independent Windows Headless
Resource Core Readiness. Controlled Go1.26.12 builds/security/validation completed;
minimum1.25.0 and global Go unchanged. TECHNICALLY READY_FOR_CLOSURE_REVIEW;
P7 remains OPEN until maintainer approves P7_INDEPENDENT_CORE_ACCEPTANCE.md.
No P8/public SDK/GitHub restructuring/release preparation.

Independent cmd/nearmitra-core now shares original CLI/parsers/ResourceHost owners;
combined desktop main/defaultGUI preserved. Core compiled graph excludes UI/WAN/
privateFirebase/discovery/transfer-ZIP/AI/native capture.107excluded desktop paths/
116method cases fail under absent/command/browser authority. Core has one manager/
workspace/authority/fence. MCP saved tools use same IPC; explicit capabilities tool
retains its documented read-only local metadata exception, no capture/inference.

Fixed actual native first-use preference-parent ordering bug (RED6/GREEN retained);
corrupt/pending/read-only/missingprofile fail closed. New Core entry exact pure-
cancel handling preserves joined cleanup failure as exit1 (RED retained).

Current one-epoch full Go37/1565 normal 149.554s, full race37/1565
372.585s/0warnings, exactminimum full37 156.399s, actual
MCPchildrace, SDKnormal/race/fuzz, strictcheckptr5, vet0/modules/JS632 PASS.
Maximum16MiB/4KiB race 1.954823s/PING/actual decoder retired;
original1.27.5FAIL remains historical. Current source/Core/desktop/MCP scans0IDs;
mapped exactSDK analysis259packages/101public+52SDKfiles/zero gaps/0IDs.
Actual SDK(devel)version attribution and frame-scratch/wholeRAM limits explicit.

H: actual Core native/DPAPI normal/race/newcomposition PASS. Historical transfer
folder RenameAccessDenied remains unproved/integration-scoped;20repeats PASS does
not resolve it. ZIP aggregate policy is now DEFERRED only after graph/route proof.
Android/legacy migration/WAN/physical/browser/deployed are explicitly DEFERRED,
not PASS; no excluded provider/route/import grants authority to supported Core.

Same existing desktop/MCP outputs rebuilt Go1.26.12; independent Core was a single
owned temporary C: binary, scanned/live-tested and removed exactly. Actual same-PC
mixedCLI/fourMCP/SDK1/cache0extra/2explicitSIMULATED/restart/revoke/exit0/closed/EOF/
owned children PASS. Source freeze971/all234SDK SHA316b85a9e5036e5a5be8c18cf9bdf53d02d725d9c320e56736c6c73721e8b45d.
Evidence build/p7-independent-core-readiness; no commit/push/reset/stash/data/backend/
hardware changes. Preserve all previous work. At this historical checkpoint the next action was final maintainer closure
review. That approval is now granted; current next work is the repository plan above.

## Current checkpoint - safe archive fixes integrated; full P7 remains OPEN

14December2026. HEAD0342bbd/develop, index empty/no new commit/push. Original
full-scope P7 remains IN_PROGRESS; no risk/failed-test/physical deferral accepted.
P8/public SDK/release preparation stay held. Completed current safe work:

- Archive temp-removal failure faults existing outgoing admission AFTER original
  cancellation/ACK classification and BEFORE capacity release; no readmission/
  same-owner restart or repeated cleanup while the failure remains. Expected RED4 retained.
- Observed source symlink/nonregular entries are rejected BEFORE ZIP header/open;
  actual Windows file/directory symlink RED2 reproduced, then GREEN with ordinary
  files preserved. TOCTOU/ancestor/junction/aggregate-policy scope remains OPEN.
- Seven shared public JCA corpus/test assets, four immutable DER certificates,
  fixed historical TEST clock and actual strict-v1/pin/expiry/replacement checks.
  No production identity/Android/dependency/key/clock change or TLS/OEM claim.

PASS: focused5groupsx3 normal/race each15top+48leaf executions,0skip/0race;
full affected2packages normal/C:11.446s, exactminimum1.25.0 two15.443s;
affected4-package race137.958s/522top; fullGo35/1554top152.587s;
fullvet0/22.257s; independent review/current source freeze964inputs/234SDK.
Initial H: package run FAIL at folder rename AccessDenied is retained. Returning
to established C: test-temp fixes harness topology, not H: root cause; no source
retry/AV/ACL change or H: clearance. No JS/native source changed; prior JS632/
native/checkptr/SDK-fuzz evidence remains dated, not needlessly rerun.

Only existing desktop rebuilt with APPROVED Go1.27.5. MCP compiled graph excludes
transfer; all selected MCP source/embeds/module pins match accepted B1, so its
binary stays unchanged. Current source/desktop scans and actual CLI/fourMCP/
originalSDK1.0/saved/restart/revoke/shutdown/closed/EOF/owned-child cleanup PASS.
Exact binary hashes and bounded idle samples are in M27/current-runtime receipts.

Fresh SDK BASE1.9.1+exactcurrent234-file patch source analysis completed using
EVALUATION Go1.26.12:0IDs/errors,204raw advisory records,52compiledSDKfiles/
10packages,317public app files, no import differences. Private Firebase source
is excluded/unread; source/caller coverage and actual localSDK version attribution
limits remain explicit. No production metadata/SDK identity forgery or new deps.

BLOCKED: automatic review rejected actual Go1.26.12 selection/build because prior
explicit permission was evaluation only. That command did not execute; no indirect
retry. Prepared notice names/index restored exactly to1.27.5. Explicit compiler
question pending. Original1.27.5 fragmented race FAIL remains OPEN.

Other concrete prerequisites are in P7_PENDING_APPROVALS.md: A authenticated
identity/permission/Nearby/WAN cutover; B exact ZIP aggregate quotas; C narrow
Android hold lift/BC1.87 pinned3JAR9.082MiB/strict-v1/JVM+D8. Their approval question
and selected device/backend resource question are pending; no new policies,
Android source/dependencies, user migration/backend changes or activation inferred.
Browser8-case mock fixture is prepared/syntax-only; real browser NOT RUN because
required tool connection fails before JavaScript (missing sandboxPolicy).

Evidence build/p7-seven-workstreams. Four owned transfer source/tests + seven new
public test/assets and new decisions document; all prior source/user/maintainer
work preserved. Resume only authorized independent work; compiler/policy/device/
browser blockers apply to dependent gates. No full-seven/P7 completion claim.

## Historical start checkpoint - archive cleanup fault and shared public DER

While explicit compiler selection is pending, use already-approved Go1.27.5
for independent source/test work. R15 existing cleanup uncertainty failed to
fault outgoing data admission; retain real tiny temporary ZIP in new regression,
then fault inside release AFTER original cancellation/ACK classification and
BEFORE capacity decrement. Existing quota/wire/grant policy unchanged. Test-first
RED must fail only at the new missing terminal-fault checks; preserve outcomes.

Add seven shared PUBLIC JCA certificate corpus/test files (no private assets)
to strict-v1 existing validator/pin checks at fixed recorded historical time;
production time/identity/permissions and Android hold remain unchanged. These are
cross-encoder conformance assets, not Android Keystore/TLS/OEM certification.
Files: outgoing_data.go/test (two owned beforecopies), seven new test/assets.
Review expected RED, focused normal/race, full affected/minimum/vet and source
evidence before any completion claim. Browser mock tests proceed independently.
No new compiler selection/fixed binary build is authorized until explicit reply;
automatic rejection and existing Go1.27.5 output hashes remain preserved.
Evidence build/p7-seven-workstreams/safe-slices-baseline.json and safe-checks.


## Current blocker correction - compiler selection needs explicit approval

Automatic approval review rejected selecting Go1.26.12 and overwriting the two
existing application binaries: prior authorization was isolated evaluation only.
The attempted build DID NOT EXECUTE; both fixed outputs remain prior Go1.27.5
hashes. The general instruction to finish all seven was interpreted too broadly
for that specific selection. No workaround or indirect build will be attempted.
A concrete explicit approval question is pending. The prepared Go1.26 graph is evaluation only. Ten same-byte notice filenames
and their index were restored exactly to current1.27.5 while approval is pending;
the unchanged proposal manifest remains in ignored evidence. No production
selection or completion is claimed. All tests/failures/history remain intact.
Independent bounded existing-policy security work and concrete prerequisite
preparation continue. P7 original scope stays OPEN; no risk exception/P8/release.
Evidence build/p7-seven-workstreams/compiler-build-approval-blocked.json.

## Current work - complete seven original-scope P7 workstreams

14 December2026. Maintainer explicitly requested all seven professionally after
the concrete compiler-selection proposal and status table. Proceed with the
already-reviewed installed Go1.26.12 project build/test compiler selection and
same two output paths; preserve global/default Go, minimum/dependencies and prior
failures. This is not a P7 waiver. No new installation is needed.

Immediate slice: retain old all957 source hashes, notice/runtime inventory and
both fixed-output hashes; update only compiler-origin notice index/10same-byte
notice filenames, freeze that exact documentation delta, build with1.26.12,
verify actual build info/production graph, source+binary scans and current
CLI/fourMCP/oldclient/restart/revoke/EOF parity. Existing current-code candidate
full35normal/race/SDK/fuzz/vet/probe results remain applicable to unchanged code.

Parallel read-only reviews prepare concrete identity/Android/Nearby/WAN, ZIP and
SDK/browser/physical proposals. No durable/wire/Android-held/quota/backend/user-
data/physical changes inferred from the general instruction. Implement compatible
safe fixes autonomously; ask one concrete prerequisite package when prepared.
Never call unexecuted hardware checks or failed stress PASS. P7 remains OPEN;
P8/publicSDK/release prep remain held. No new staging/commit/push.

Evidence build/p7-seven-workstreams:15owned beforecopies/all1380starting hashes,
10same-byte notice moves, inherited8dirty paths. All earlier source/checkpoints,
maintainer documents, real settings and installed app processes are preserved.
Next: notice inventory/fresh freeze, reviewed selected-compiler fixed builds.


## Current slice - SDK batch charging accepted; compiler evaluation PASS

14 December 2026. P7 remains IN_PROGRESS under ORIGINAL FULL SCOPE; no risk or
failed-test exception accepted. P8/public SDK/release preparation remain held.
HEAD0342bbd/develop, index empty; no new commit/push. Eight changed paths include
the prior one-line My AI request-context fix and this three-path SDK correction.

R23-B1 scoped acceptance PASS: a singleton legacy cancellation array now uses
the already-approved whole-batch quota. Existing parsed batch bool is relayed
through two private production sites; standalone cancellation still progresses.
No parser/quota/public API/permission/dependency change. RED4fail/8positive leaves
retained; GREEN36normal+36race leaves, independent review and actual worker/budget
retirement PASS. Whole SDK two-package suites PASS on1.27.5 and1.26.12.

Current frozen application: full35normal PASS on both compilers; full35race PASS
on candidate1.26.12. Primary1.27.5 relevant3-package race and separately inherited
actual MCP child race PASS; these are distinct executions. Full vet0/source scan
0finding IDs on both; SDK version-attribution gap remains. Bounded10s/two-worker
SDK framing fuzz PASS after two retained pre-test harness restrictions. No test
was skipped to resolve a failure. Platform/opt-in skips remain explicitly listed.

Approved isolated Go1.26.12 evaluation PASS: archive+tools297.342MiB under583.72MiB,
official hash/paths/actual expansion/license/exact compiler verified. Original
false GOENV assertion retained and corrected against official local compiler
source: input GOENV=off correctly reports empty go env GOENV. No global change.
Post-B1 exact16MiB/4KiB SDK input returns PING in0.297s normal/1.975s race;
oversize rejects at cap in0.066s/1.182s with actual decoder retirement.

Both SAME fixed outputs rebuilt with currently approved Go1.27.5; actual binary
scans0IDs in stated scope, CLI/fourMCP/originalSDK1.0/saved-read/restart/revoke/
shutdown/closed/EOF PASS;7saved reads add0source calls,2explicit simulated reads,
all owned children closed. Current hashes/evidence are in M27 and
build/p7-sdk-cancel-batch-closure. My AI full affected/live acceptance also PASS.

Go1.26.12 remains EVALUATION ONLY. Production-toolchain selection proposal is
reviewable in M27; earlier Go1.27.5 maximum-fragment race FAIL is still OPEN.
No exception/sole-cause/secure-deployed or P7-complete claim. Legacy identity/
grant migration, held Android, Nearby/WAN, ZIP aggregate policy, remaining SDK
coverage and physical/browser/two-machine/deployed gates remain required.
Next dependent action: explicit compiler selection, then same-output candidate
build/scans/live parity; no new installation or default/minimum/dependency change.

## Current slice - approved Go1.26.12 evaluation and remaining context acceptance

14 December2026. User explicitly approved isolated candidate setup/tests and is
closing installed NearMitra. Ports43880/43889 verified free; remaining UI+AI
normal/race acceptance resumes with approved PRODUCTION Go1.27.5. Source context
fix is unchanged; do not repeat passing focused/minimum/vet/JS without a reason.
After affected PASS, rebuild only existing current desktop with1.27.5 and run
saved-state/CLI/fourMCP/old-client/restart/revoke/EOF parity. MCP stays unchanged.

Go1.26.12 approval is EVALUATION ONLY: official pinned ZIP75,203,661bytes,
512MiB extracted ceiling/583.72MiB total logical archive+tool budget, shared cache
growth separate. Verify official metadata/hash/ZIP paths/types/actual bytes/license
and exact absolute compiler before tests. One isolated build/p7-tools/go1.26.12
root; no global PATH/defaultGo/module minimum/dependency/production compiler change.

Then execute guard-adapted SAME stdlib/actualSDK maximum fragmented normal/race
diagnostics with30s bound and actual retirement assertions; no experiment/parser/
quota/deadline change. Preserve1.27.5 FAIL and1.25 comparison as historical facts.
Run candidate existing MCP/Agent compatibility only after diagnostic evidence;
production toolchain selection needs separate reviewed decision, not assumed.

Context acceptance now PASS: whole UI+AI normal15.481s/race101.684s, Go1.27.5,
zero race warnings; existing desktop rebuilt only at current path, SHA3d93fee0...
efd9d16a. Same-PC CLI/fourMCP/oldSDK/restart/revoke/EOF/ownedcleanup PASS;7saved
reads add0source calls,2explicit simulated reads. MCP unchanged/no newEXE. Earlier
PID5540 blocker resolved by maintainer; the agent stopped no installed process.

Manual SDK review found one P2 policy-correctness mismatch: a one-cancel legacy
batch uses standalone-control exemption, contrary to documented whole-batch
charging. Existing batch flag permits a narrow fix after frozen comparison;
current SDK source is unchanged. No unbounded queue/memory escape/DoS established.
Keep finding OPEN, no risk exception. New tool setup final verification is being
reconciled against Go's actual disabled-GOENV output; no candidate tests yet.

Fresh4docbeforecopies/all1380source hashes at HEAD0342bbd, inherited5dirty paths
preserved. Evidence build/p7-go126-evaluation; source context acceptance remains
in build/p7-http-context-completion. Other agents only prepare ignored scripts or
read the approved SDK patch; no source/Android/permission/backend/user-data change.
P7 original full scope remains IN_PROGRESS, no risk/failed-test exceptions;
P8/public SDK/release preparation and held identity/ZIP/hardware gates remain.
No new staging/commit/push. Next: full affected checks, reviewed candidate setup,
then sequential timing probes without competing tests; update actual evidence.


## Current slice - context fix implemented; targeted gates PASS, full acceptance BLOCKED

14 December 2026. HEAD0342bbd/develop; no new staging/commit/push. P7 remains
IN_PROGRESS under ORIGINAL FULL SCOPE. All proposed risk/failed-test exceptions
were rejected. P8/public SDK/release preparation remain held.

One production change: internal/ui/server.go passes r.Context() to the EXISTING
GenerateResponseContext. Exact one-line substitution verified; committed context
fixture/AI service/dependencies unchanged. Prior RED6fail/2positive is preserved.
No provider/parser/policy/permission/schema/settings or Android change.

| Current check | Result |
| --- | --- |
| Focused UI+AI normal x3 | PASS48top-level executions,24context leaves;56.161s |
| Filtered UI+AI race x3 | PASS48top-level executions,24context leaves,0race warnings;59.795s |
| Exactminimum1.25 filtered | PASS16top-level executions,8context leaves;37.232s; compatibility only |
| Full go vet / gofmt / exact diff / independent source review | PASS0warnings32.288s / PASS / PASS / PASS |
| MCP dependency graph | PASS256including itself, noUI;1.090s |
| Full UI+AI normal/race | BLOCKED before test execution: installedPID5540 owns43880/43889 |
| Existing desktop rebuild/current-binary CLI+MCP parity | NOT RUN pending full affected acceptance; both fixed outputs unchanged |
| JavaScript/full35/module-wide race | Previous PASS632/full35 retained as historical, no fresh claim/rerun |

User was asked to close installed NearMitra; final port recheck still PID5540.
No installed process was stopped. Only the known test-owned stuck PowerShell
preflight was stopped; subsequent diagnostic processes exited normally.

Consolidated seven-workstream implementation/approval/device plan is now in M27.
No Android hold, identity/grant/WAN migration or ZIP quota is approved by the plan.

R23: same finite stdlib workload with only version guard adapted to installed1.25
PASS5normal+5race;16MiB/4KiB0.1201852s/1.7353554s, unchanged30s await, exact bytes/
actual retirement/Close1. Original1.27.5 performance FAIL remains OPEN. Corrected
retry preserves the failed preflight, uses plain-string metadata and bounded
watchdogs; no production tool/parser/experiment change. Exact supported1.26.12
evaluation proposal is in M27, with official ZIP/hash/size/budget and acceptance.
New-tool approval requested and PENDING; no tool archive downloaded/installed.

R24: BASE1.9.1+exact234-file patch analysis verifies52compiled SDK files/10packages;
source scan0IDs/errors (204metadata, DB11December). Separate actual desktop/MCP
source scan0IDs/errors, but SDK is a versionless local path. Sanitized snapshot
excludes ignored owner-only Firebase Go config; values not copied/inspected.
These qualified scopes do not clear the full app/binary/custom patch. Manual/
fuzz/conformance/production-identity/physical/deployed/legal gaps remain explicit.

Changed only server.go and4continuity/report files. Evidence root
build/p7-http-context-completion owns5beforecopies/all1380starting hashes,
source freeze/reused RED/current commands/results/reviews/scoped rollback.
All1375other starting paths and both fixed binaries are byte-preserved.
R23 evidence:build/p7-fragment-minimum-comparison-retry1; SDK analysis:
build/p7-sdk-security-review. No new application EXE, dependency/tool install,
model/media/hardware/Flutter/Android/user-data migration/cloud config or release.

Next exact action: after installed app closes, run run-checks.ps1 go then race;
only after PASS run existing desktop build-current.ps1 and live-headless.cjs.
Do not overwrite prior result files; preserve failures. After explicit1.26.12
tool-evaluation approval, verify/download/setup only the proposed isolated tool
and execute unchanged-bound diagnostic/SDK compatibility gates; no production
toolchain selection inferred. Keep all other plan prerequisites and P7 open.

## Current checkpoint - 14 December 2026, GitHub WIP backup authorized

Maintainer explicitly requested committing and pushing today's accumulated work.
This authorizes the scoped checkpoint on develop/origin/develop and supersedes
the earlier no-commit/push restriction for this operation only. Source work is
paused for this checkpoint; no production fix or additional test run is implied.

P7 remains IN_PROGRESS under its ORIGINAL FULL SCOPE. The limited-source closure
proposal and risk/failed-test deferrals were REJECTED. No exceptions are accepted;
P8, public SDK development and release preparation remain held.

Checkpoint scope: 384 changed/new paths, all under nearmitra-windows-app,
including completed P6/P7 source/tests, approved local SDK patch and notices,
continuity reports and the existing maintainer plan whitespace edit unchanged.
Build tools/EXEs/raw evidence/test profiles/private configuration remain ignored.

Known new WIP: TestAIQueryRequestContext reproduced six failing leaves and two
passing leaves (RED exit1, 4.744s). The production GenerateResponseContext wiring
has NOT been applied. Earlier full Go35/race/minimum1.25/vet0/JS632 results remain
valid historical evidence; the newly added RED test prevents a current full-PASS
claim. R23 maximum fragmented race performance FAIL also remains unresolved.

Checks for this backup: change inventory and apparent-secret/artifact review.
Owned app paths pass diff whitespace checks; complete staged diff retains 50
whitespace findings in byte-preserved upstream SDK/license text. No upstream
notice/source normalization is performed; exact disposition is in the manifest. No test suite rerun or application build for the checkpoint.
Evidence/manifest: build/github-checkpoint-2026-12-14 (ignored local records).
Implementation checkpoint 43567106e2d898f79c13caf8afd9162225dffc64 was pushed
to origin/develop on 14 December; remote develop was independently read back at
the exact same hash. Working tree/index were clean after that push. This status
confirmation may be a subsequent documentation-only commit. Normal push only;
no force push or global Git/toolchain change. Receipt is in the evidence root.

Resume after backup: finish the consolidated full-scope pending-work plan, apply
the bounded My AI request-context fix, and run GREEN/affected acceptance checks.
Keep identity/Android/WAN/ZIP-policy/device/SDK-review approval gates explicit.


## Current slice - P7 ORIGINAL FULL SCOPE retained; pending plan and safe implementation IN_PROGRESS

13 December / maintainer decision. Limited-source closure and all proposed risk/
failed-test deferrals are REJECTED. P7 stays open under original full scope; R23
FAIL/security risks are not accepted exceptions. P8/public SDK/release preparation
remain held. Preserve completed checkpoints and final regular passing results.

Consolidate R23 performance; legacy identity/grant migration; Android identity/
interop; Nearby/WAN trust; desktop ZIP aggregate policy; hardware/browser/two-
machine/deployed validation; full dependency/SDK security review. Separate safe
implementation/testing from explicit approval/device gates; no new migration,
dependency/tool install, real provider/device/cloud action inferred.

Safe independent slice: actual local My AI HTTP handler currently calls a
Background generation API and drops request cancellation. Switch only that call
to existing GenerateResponseContext(r.Context(),prompt). Test pre-cancel/expired
deadline provider0 and preserved saved state; cooperative cancellation and blocked
late provider/body cleanup retaining ownership/busy until actual completion; no
accepted late answer/count. Preserve JSON/static error/credential advice and
successful/manual Ollama client-timeout Offline behavior when parent remainslive.
Fresh5beforecopies/allstarting hashes+1absenttest:build/p7-full-scope-resume.

Acceptance:actual isolated handler RED/GREEN, whole affected UI+AI normal/race,
exactminimum focused compatibility and independent review/diff/preservation;
update only existing desktop development output after source acceptance if needed.
No hardware/provider/model/user settings, Android/Flutter/dependencies, credential/
grant migration, backend configuration, commit/push/stage/reset/stash or release.
Next exact action:author meaningful RED context fixtures, then one-line propagation;
finish consolidated full-scope plan and specific reviewable approval proposals.

## Previous checkpoint - P7 FINAL REVIEW COMPLETE; original exit BLOCKED on scope decision

13 December / DEV-152. Ordinary implementation is frozen. All runnable regular
final checks completed on the current source; no more automatic minor slices are
queued. This does not mark original full-scope P7 complete or start P8.

| Final check on frozen current source | Actual result |
| --- | --- |
| Full Go1.27.5 normal | PASS35test packages+6no-test, 158.881s |
| Full Go1.27.5 Windows race | PASS35test packages+6no-test, 360.780s;0race warnings |
| Actual MCP child with inherited race | PASSinitialize/list/call/admission/unread-stdout/EOF, 13.103s |
| ExactminimumGo1.25.0 full suite | PASS35test packages+6no-test, 173.202s; compatibility only |
| Full vet / JavaScript54files | PASS0warnings 23.735s /632PASS0skip 4.085s |
| Selected module graph / cached module verification | PASS17modules / PASSoffline; no downloads or dependency edits |
| Source/currentdesktop/currentMCP advisory scans | 0finding IDs in recorded scope; local SDK version unidentified |
| Approved SDK/notices | Exact3changed base files of229;23license texts retained; no legal/release clearance |
| Domain/resourcehost/MCP dependency graph | Domain89stdlib deps; resourcehost226deps excludes UI/AI/network/transfer/native media/WAN; MCPexcludesUI |
| Current binary consumer/soak evidence, unchanged hashes | Prior PASS4MCP/oldSDK/cached0source/2explicitSIMULATEDreads;357.799s idle31samples/6restarts/exit0/EOF |
| Lifecycle evidence included in current full suites | 1000served independentHost cycles with4fakeIPC stages; not realIPC/device capacity |
| Maximum16MiB/4KiB fragmented race stress | Retained FAILat30s, also stdlib-only; no fix/waiver or new PASS |
| Real hardware/two-machine/browser/deployed/Android | NOT RUN here; prior source/Flutter evidence preserved, no activation |

Actual pending decisions are finite: R23 special stress failure; legacy trust/
issuer and desktop archive policy scope; physical/deployed validation acceptance.
R12/R13/R16/R18/R21/R22 and license/scan limits are dispositioned with evidence,
not treated as an endless list of cosmetic/code prerequisites. Full matrix and
the exact limited-source acceptance proposal are in MILESTONE_27_P7_CORE_READINESS.md
under Final P7 closeout and scope decision. No approval inferred from urgency.

Next exact action: maintainer selects the named limited Windows-source scope with
explicit exceptions, or keeps original scope/holds. On acceptance, first verify
the frozen hashes, then record the decision and limited gate state; no rerun or
new feature is needed unless source changes. Until then P7 EXIT BLOCKED/P8 gated.

Evidence:build/p7-final-closeout. Four document beforecopies/all1379starting hashes;
all1375other paths/production/tests/fixedoutputs preserved, HEADa77553c5develop,
index empty. No application build/new EXE path/dependency/tool install/data or
identity migration/Android/Flutter/hardware/settings/commit/push/stage/reset/stash/
deploy/release. Both fixed output hashes unchanged. Rollback only4hash-matched
document hunks; never reset cumulative source or user data. Current regular tests
use approvedGo1.27.5/pinnedCC and isolated synthetic profiles, readonly/offline app
dependencies; advisory metadata is public. Go1.25.0 is compatibility-only.

## Previous checkpoint - P7 independent host served lifecycle evidence PASS

13 December / R10/R08/R14 / DEV-151. Added only
internal/resourcehost/served_lifecycle_windows_test.go. Each of1000sequential
fresh Host.Run instances serves one real ephemeral-loopback fallbackGET503, then
requires successful accepted-socketClose, rootcancel/context.Canceled Run return,
HTTP ServeDone/Done already closed and successful listenerClose already observed.
Four fakeIPC stages close once in reverse order, stopped snapshots unavailable,
injected preference/access store reads remain1each/writes0. Generated t.TempDir
exists: this is not zero filesystem activity, actual SID pipes or device/model I/O.

Entire resourcehost package 10groups PASS with final fixture:
normalGo1.27.5 2.825s; fullpackage race
5.844s; exactminimumGo1.25.0 fullpackage
3.215s.1000served cycles/4000fakeIPCclosers in EACH
execution; independent executions are not3000concurrenthosts. Same-port rebind
diagnostics: normal-verified:rebind1000/0,listenerCloseCalls1000; race-verified:rebind1000/0,listenerCloseCalls1000; minimum-verified:rebind1000/0,listenerCloseCalls1000. No retries/reuseflags or inferred OS root cause. Actual
objectClose/owner return gates are independent of TCP TIME_WAIT/port reuse.
Initial passing runs retained; independent review strengthened Close-error and
before-Run-return assertions, then allthree final suites reran PASS. No new
production code, registry/authority/grant, dependency, route, feature or contract.

All1374other starting paths and fixed desktop/MCP hashes preserved; HEAD/index
unchanged. Prior DEV150 fullGo35/JS632/vet0/UI+AIrace/filteredminimum and current
357.799s post-revocation idle31samples+6restart CLI/MCP/oldclient/EOF evidence
remain scoped; no full-repo/race/JS/build/scan/soak rerun for this test-only change.
Current resourcehost package normal/race/minimum is additional evidence, not one
new consolidated full35race run. No peak/leak/active-session/physical/deployed
capacity claim. Camera/audio/model/Android/Flutter not activated.

Evidence build/p7-host-lifecycle-soak:4beforecopies/all1378starting hashes,
originaldraft/pre-executionpolicy, newtest, initial and final rawJSON/results,
final review/metrics/ownership/slice.patch. Rollback only4matching document hunks
and this one owned newtest, never productionfiles/userdata or wholeworktree.
No build/EXE path/settings/data migration/commit/push/stage/reset/stash/release.

Next exact action: consolidate remaining automated risk dispositions from the
current source/evidence (R12/R13/R15/R16/R20/R21/R22 and R24 scan identity), then
prepare the final current-graph regression/race/actual MCP-child exit review after
source stabilization. Keep active-load/failure soak distinct from completed idle
soak. R23maximum fragmented race FAIL still needs verified supported mitigation;
do not alter verified tools/parser/experiments/quotas merely to pass. Held
identity/Android/WAN and physical/deployed validation require their existing
explicit decisions; no deferral or P7exit/P8/publicSDK/release approval inferred.

## Previous checkpoint - P7 local My AI error projection PASS

13 December / R21 / DEV-150. handleAIQuery now projects arbitrary generation
errors to the existing bounded generic Error: response; exact ErrUnavailable
identity maps to its trusted constant advice, never raw err.Error(). Only the
final projection and credentials import in ui/server.go changed. Internal AI
errors/types/Is/As, query/state/count/closure and manual Offline success paths
are unchanged. HTTP200/applicationJSON/single response field preserved. Actual
current error envelopes are90/121ASCII bytes incl newline, not an endpoint-wide
success/memory quota. Manual Offline/body-as-success/malformed200 remain residual.
Handler still uses GenerateResponse Background; no request-disconnect cancel claim.

RED5disclosuresFAIL/6compatibilityPASS; new11leaf cases GREEN x3=33PASS, focused
6.886s. Full current Go35+6no-test 123.105s; full affected UI+AIrace2
119.720s; exact minimum1.25.0 FILTERED UI+AI handler/credential/provider groups
23.895s (not full affected minimum suites); fullvet0 20.378s; JS632
4.432s. Independent review/gofmt/exact2hunk diff/ownership PASS.
Actual handler and AI singleton run in3hidden child modes with generated profiles,
memoryHTTP and one temporary protected credential record; no real provider/model/
user settings/hardware. Tests prove actual local state/count and typed errors.

Only existing fixed desktop rebuilt with approvedGo1.27.5/CGO0/offline readonly:
SHA256 456553e111a81521e1613224e5aaad278966f2697824007df32bec5f1eb265da.
MCP unchanged 9c11e36c3105ce77de4572f1c3d2eb1c62c088045ae0c580a416f57394d5244b;
compiled MCP graph excludes UI. Zero new EXE paths. Current same-PC CLI/fourMCP/
oldSDK cached reads/restart/revoke/closed/EOF PASS:12commands/7saved reads add0
source requests,2explicit SIMULATED22.5degC reads, no restored live observations
or autoreads, exit0/all owned children closed. Post-revocation idle soak spans
357.799actualseconds/31samples (300nominal sleep seconds),
0extra source requests and5extra graceful restarts beyond the original one
(6total restarts/7runtime instances). Initial12cached CLI commands are separate
from additional restart CLI calls. No peaks/leak/active-session/native/physical
capacity or deployed proof.
Current source/desktop scans0finding IDs; unchanged MCP prior scan retained.
Local SDK remains version-unidentified; official-base scan/reviewed patch are
separate, not full patched callgraph/security/legal/deployed clearance.

Evidence build/p7-local-ai-error-privacy:5beforecopies/all1377starting hashes,
newtest/RED/GREEN/fullGo/race/minimum/vet/JS/graph/scans/build/live/review/analysis/
ownership/slice.patch. All1372other paths/HEAD/empty index and prior P6/P7/maintainer
inputs/schema goldens preserved. Changed source server.go + new
internal/ui/ai_query_error_privacy_test.go; four continuity/report docs updated.
Rollback only5hash-matched beforecopies+1newtest or selected later hunks. Rebuild
only existing fixed path if explicitly rolling back. No dependency/data/identity
migration, Android/Flutter, hardware, commit/push/stage/reset/stash/deploy/release.

Next exact action: baseline a separate composition evidence slice. Preserve
the current1000 UI HTTP bind/stop and1000cached snapshots PASS; they do not serve
requests or cycle independent resourcehost.Run. Review the prepared ignored
candidate before adoption: Windows TCP TIME_WAIT after served Connection:close
is separate from listener/Run retirement; do not equate a failed same-port rebind
with an owner leak. Fresh baseline before adding any module test. Then1000fresh
hosts/one loopback503 each/actual Run+HTTP retirement and reverse once-only fakeIPC
cleanup; port reuse outcome recorded separately, no retries/reuse flags. Current
fixed-binary300nominalsecond/31sample soak and5extra restart cycles now PASS;
no need repeat them absent new source changes or unresolved concerns.
No new production listener/permission/provider/EXE path. R23 fragmented race FAIL,
held identity/Android/WAN, aggregate archive/clock/broader residual/physical/
deployed/exit decisions remain. P7 IN_PROGRESS; no P8/public SDK/release waiver.

## Previous checkpoint - P7 terminal cloud-provider error containment PASS

13 December / R21 / DEV-149. Gemini/OpenAI/Groq terminal non-200 responses now
return empty answer + bounded static error. Only three return statements changed
in internal/ai/service.go. Provider bodies no longer become successful shared
answers or accepted-answer counts; real errors reach DEV-148's final peer envelope.
No answer prefix filtering: intentional successful 'Error:' / 'PRIVATE' text stays
exact. Same Gemini fallback/deadline/closure and grant/cancel/Stop/response fields.
Local cloud failures follow existing response/error projection, retain prior
lastResponse/count; lastQuery remains attempted question and busy still clears.
Public local state is source-reviewed/existing-suite evidence, not a new direct
local HTTP test. Manual Offline, malformed200/body-read/transport-error residuals
remain; no global privacy clearance.

RED16failed/6passed leaves retained. New22leaf cases GREEN x3=66PASS; focused
AI+transfer 6.481s; fullGo35+6no-test 119.893s; fullaffected race2
31.101s; exactminimum1.25.0 affected2 27.671s; fullvet0 14.733s;
JS632/54files 3.645s. Independent review, exact3-statement diff,
gofmt/diff/ownership PASS. Tests use memory-only HTTP clients/config snapshots;
response bodies Close exactly once, failure emits0 and preserves seeded counter.
No cloud/model/physical provider operation or real user settings were accessed.

Both existing fixed outputs rebuilt with approvedGo1.27.5/CGO0/offline readonly
because AI is in both compiled closures. Desktop SHA256 7aaa0246bf0c20f460589a58bcd97e8dddf4ce04bb4a469fcca80e86bb4881b4;
MCP 9c11e36c3105ce77de4572f1c3d2eb1c62c088045ae0c580a416f57394d5244b. NewEXEpaths0.
Current same-PC PASS:12two-client CLI commands,6new+1oldSDK saved reads add0adapter
requests,2explicit SIMULATED22.5degC reads, restart fresh selection/no restored live
observations or autoread, revoke/stale-selection denial, exit0/ports closed/desktop
unavailable/MCP EOF/all owned children closed. Four30s idle samples retained as
bounded observations, not peak/leak/native or physical capacity evidence.

Source/desktop/MCP scans each0finding IDs in recorded database/configuration;
local SDK version remains (devel)/unidentified, so separate official-base scan
and reviewed pinned patch remain necessary. This is not complete patched-SDK
callgraph, legal, deployed or general security clearance. Historical R23 FAILs
and earlier advisory findings remain intact. No full35race rerun in this slice;
prior full35race and current affected2 are separate executions.

Evidence root build/p7-cloud-error-privacy:5beforecopies/all1376starting hashes,
newtest/RED/GREEN/Go/race/minimum/vet/JS/compiledgraph/scans/build/live/review,
analysis/ownership/slice.patch. All1371 other starting paths/HEAD/empty index and
prior peer error fix/maintainer inputs/schema goldens preserved. Changed source:
service.go + new cloud_error_privacy_test.go; four continuity/report docs updated.
Rollback only5hash-matched beforecopies+1new test, or selected hunks after later
edits; rebuild only existing fixed paths if explicitly rolling back. No durable
format/dependency/credential/identity migration, Android/Flutter/hardware,
commit/push/stage/reset/stash/deploy or release.

Next exact action: inspect remaining legacy unprotected provider transport errors
at the client.Do error branches and generateConfiguredContext; compare local UI,
shared peer and Agent projections before selecting a narrow redaction slice.
Preserve errors.Is/As, caller cancellation, actual cleanup and manual Ollama Offline;
do not add response/archive quotas or change fallback/200 semantics implicitly.
R15 aggregate archive policy, remote-clock/soak/held identity/Android/WAN and
physical/deployed exit dispositions remain open. R23 large fragmented race FAIL
still needs a verified supported fix or reviewed compatible mitigation. No P7
waiver; P8/public SDKs/release remain gated.

## Previous checkpoint - P7 remote AI error privacy source tests PASS; current-binary smoke PASS

13 December / R21 / DEV-148. Final default Nearby AI error envelope now emits
"Host AI request did not complete." (33 ASCII bytes) instead of raw provider or
request errors. Exact production diff: one statement in internal/transfer/server.go.
New internal/transfer/ai_error_privacy_test.go reproduces six disclosure failures
before the fix; all nine cases pass afterward, including successful/partial text,
denied-peer no dispatch, custom callback ownership and default malformed URL with
zero HTTP requests. Existing grant/revoke/cancel/Stop/child/send fields unchanged.
The 512-byte assertion covers generated fixture envelopes, not variable metadata.

PASS: focused x3 5.242s; full Go 35 test packages (+6 no-test) 135.722s; full affected
transfer+AI race 24.284s; exact minimum Go1.25.0 affected2 29.823s; full vet0 17.771s;
JS632/54files 3.286s; independent review/root exact-diff/gofmt/ownership/diff checks.
Initial JS631/1 and failed profile retries retained. Complete synthetic Windows
AppData/Local + Roaming paths restored .NET workflow persistence resolution;
unchanged tests then passed with no skips or real profile/job-store fallback.
Source/current-desktop scans have0 finding IDs (200/200 raw metadata records).
Local SDK version remains unidentified by scanner; prior official-base scan and
reviewed patch are separate evidence, not global/security/legal/deployed clearance.

Only existing fixed desktop overwritten: SHA256
10f78d2cf3b630eadd95380749770c7763fdd6b020bd6cb2e645265df30c82aa.
MCP remains892e8218e0565d57aae87dcb5b6b5668d26a44abe427fc6e6af6ac8f5958f2d6;
compiled MCP graph excludes transfer, so no redundant MCP rebuild. New EXE paths0.
Current-binary same-PC CLI/MCP/restart/revoke/closed smoke: PASS.
Initial fixture stopped at preflight; no owned child or installed app was stopped.
Current fixed-build parity now PASS after maintainer Exit:12two-client commands,
6new+1oldSDK saved reads add0requests;2explicit SIMULATED22.5degC reads, fresh
restart/no restored live state/autoread, revoke/old-selection denial, exit0, closed
runtime unavailable and clean MCP EOF. All owned children closed. Four30s idle
samples are bounded observations, not peak/leak/native/hardware proof.

Evidence root build/p7-ai-error-privacy:5beforecopies/all1375starting hashes,
RED/GREEN/full/race/minimum/vet/JS/scans/build/analysis/review and ownership.
All1370 other starting paths, maintainer files/old schema goldens, HEAD and empty
index preserved. Rollback only five hash-matched beforecopies plus this one new
test; after later edits reverse selected slice.patch hunks. Rebuild at the same
fixed path if explicitly rolling back. No user-data/dependency/identity migration,
physical provider, Android/Flutter, commit/push/stage/reset/stash or release.

Next exact action: fresh baseline for Gemini/OpenAI/Groq terminal error-as-success
branches; empty-answer+static-error RED tests, preserving intentional text/manual
Ollama Offline/fallback behavior. R21 remains PARTIAL beyond the final envelope.
Initial blocked smoke retained as live-headless-blocked-evidence.json; current
successful result and all child cleanup captured in live-headless-evidence.json.
R23 fragmented race FAIL, held identity/Android/WAN, archive/clock/soak/physical/
deployed/exit dispositions remain open. P7 IN_PROGRESS; P8/public SDKs gated.

## Previous checkpoint - P7 stdlib-only reproduction complete; R23 performance FAIL/open

13 December / R23 / DEV-147. Same maximum16MiB/4096fragment timeout reproduced
using only encoding/json.Decoder.Decode(RawMessage), with noMCP/SDK/application
code in fixture. Dependencygraph135packages=132stdlib+3generatedtestpackages.
Normal5PASS; race natural16MiB1.094s and1/2/4MiBfragmented0.200/1.148/3.641s
PASS;16MiBfragmented30.000s/callerdeadlineFAIL. NoDATA RACEwarning recorded.
This demonstrates SDKadmission/queues are not required for this failing fixture;
it is not a complete attribution of CPUcost or global production-safety claim.

Finitecontrolledinput<=16MiB, initialReadgate0bytes,30sawait unchanged. Decode
has no context API: callerdeadline was followed by ownedReaderClose, actual
Decode return/error and workerlabel1->0. All10workersretired/activeReads0/Close1,
both ownedprocess/temp cleanupsPASS, no watchdog. Failedcase read12,771,328bytes
at immediatepostawait sample and12,775,424afterClose; counters are not atomically
sampled as a group/exactdeadline instant. Profiles only16MiB; smaller cases are
single unprofiled samples, not percentiles/scalinglaw/capacity/peakRAM evidence.

Officialsource/release review found no verified matching issue/fix/released
replacement in boundedsearch; GitHubissue/APIsearch unavailable. Current listed
stable1.27.5 and observed master/release retain relevantcopybranch. No newtool,
parser/JSONexperiment/raceflag/cap/dependency change, upstream posting or waiver.
Root build/p7-stdlib-fragment-repro has4beforecopies/all1375startinghashes,
frozenstdlibprobe/runner,5normalPASS+4racePASS/1FAILJSON,4CPUprofiles/pproftops,
graph/sourcehashes/upstreamreview/independentreview/summary/ownership. All1371
otherpaths/fixedEXEs/4verifiedstdlibsources/HEAD/index preserved. No appsource,
SDK/testsource/hardware/Flutter/Android/realsettings/applicationbuild change.

Next exact independent slice: contain rawprovider/configuredURL/body error text
at existing remoteAI error-envelope boundary (R21), preserve streaming/grant/
cancel/Stop ownership and fields. Fresh baseline; synthetic secret-bearing
callback and malformedURL before anyHTTP operation must failRED then static
bounded peerreason GREEN. Keep successfulmodelcontent/internalerrors unchanged.
R23 remainsOPEN for externaldecoder performance/upstreammitigation; continue
only authorizedwork while trust/heldAndroid/WAN/archive/clock/physical/deployed/
soak/exit gates remain. P7 IN_PROGRESS; P8/publicSDK/release staygated.

## Previous checkpoint - P7 fragment diagnosis complete; R23 race performance FAIL/open

13 December / R23 / DEV-146. Bounded memory-only diagnostics reproduced both
maximum16MiB/4KiB race deadlines at30s on approvedGo1.27.5. Normal4casesPASS;
race naturalexact0.842s/ping and naturaloversize0.138s/frame_limit; fragmented
exact30.000s andoversize30.000s/contextdeadline FAIL. HistoricalFAIL retained.
No DATA RACE warning recorded; a timeout is still a failing performance gate.

All8cases started with0bytes behind an initial read gate; identical30s context
starts immediately before release/read. Configured16pending/32MiB/16MiBframe
limits unchanged. Normal+race naturaloversize reject at exactly16MiB. Failed
fragmentedoversize did not reach that boundary, so its bytecap verdict is not
established by this timeout. No aggregate rejection occurred in these cases.
CPU profiles/deadline stacks locate actualJSONv2/jsontext refill/copy path;
92% CPU samples are unsymbolized ExternalCode, not fully attributed rootcause.
Earlier v1stream.go source inventory is superseded for selected1.27.5 code.

Complete runtime/case-labelled profiles show eachdecoder1->0 afterClose,0active
underlyingReads/onceClose; both ownedtestprocesses exited, both exactempty temp
roots cleaned nonrecursively. No watchdog or provider/listener/realIPC/hardware.
Read/memory counters are post-close samples, not exacttimeout checkpoints; this
instrumented run is not capacity/peakRAM/native-stop or harmless-production proof.

Root build/p7-mcp-fragment-diagnostic holds4beforecopies/all1375startinghashes,
probe/runnerfreeze,normalPASS/raceFAILJSON,8CPUprofiles+offlinepproftops/stacks,
selectedGoenv/source inventory/review/summary/ownership. All1371other starting
paths and both fixedEXEs preserved; no app/SDK/testsource/dependency/flags/cap
change or new persistent applicationEXE. Only4continuity/report docs changed.
Prior exactminimum1.25full35/vet and H:/C:100each remainPASS, oldH:causeUNKNOWN.

Next exact action: isolate the selected stdlib decoder with a minimal bounded
memory fixture, then review an upstream-supported fix or compatible mitigation.
Retain30s budget and all old contracts; do not suppress race/flip JSONexperiments,
patch the verified compiler, replace parsers or alterlimits just to getPASS.
Any new tool/dependency/compatibility decision keeps its existing approval gate.
Optionalunbudgetedhistoricalcontrol NOTRUN: currentfailures precede completed
outerframe/admission; no quota-effect comparison claimed. Remaining trust/
heldAndroid/WAN/archive/clock/soak/physical/deployed/exit decisions stayopen.
P7 IN_PROGRESS/P8/publicSDKgated. No commit/push/release or realsettings change.

## Previous checkpoint - P7 exact-minimum compiler and ZIP publication checks scoped PASS

13 December / R24,R15,R08 / DEV-144,145. Explicit approval superseded the compiler
installation hold. Official Go1.25.0 ZIP verified before extraction:67,418,204bytes,
pinned SHA256,14,496 safe entries and tagged LICENSE match. Actual expanded files
208,848,167bytes; archive+tools276,266,371bytes/263.47MiB, below576.3MiB approved
logical budget. Filesystem overhead/shared-cache growth separate and recorded.
Absolute isolated executable reports go1.25.0 windows/amd64. Global default/PATH,
production dependencies/minimum and both fixed application binaries unchanged.

Exact-minimum compatibility PASS: full35Windows test packages (CGO0), retained
SDK MCP+JSONRPC2 suites, focused domain/host/API/MCP/Agent including actual IPC
child, old schemas/legacy stdio/admission/finite Agent fixtures,12native-memory
groups with strictcheckptr=2, fullvet0. FullGo wall161.110s;
SDK81.352s; focused14.815s.
Tests are offline/readonly with synthetic profiles/temp and hardware opt-outs.
Old compiler is compatibility-only, not security/race/deployed approval. Approved
Go1.27.5 remains app build toolchain; previous full35race/632JS evidence retained.

Initial full1.25 run FAIL178.652s:34test packages passed, UI test compilation hit
an internal SSA disjointTypes panic in native mix-format fixture. One existing
test file now separates typed native allocation/once cleanup from unchanged
copy/parse/explicitfree/assertions. No production change, flags/suppression/skip
or weaker assertions. Optimized12groupsx3 and strict12groups then PASS on1.25;
same12groupsx3 PASS on approved1.27.5race; final full1.25 PASS. InitialFAIL kept.

Initial focused preflight BLOCKED before tests: installed user app owned43880/89.
No process stopped/contacted; maintainer closed it, ports verified free, resumed
focused+full gates PASS. Initial telemetry env probe reportedlocal; official
go telemetry off was then applied ONLY in synthetic APPDATA, actualoff verified
before all tests. No global telemetry/default/profile change. Initial evidence kept.

Independent next disposition PASS: actual ZIP/StoreReceivedFile published and
verified exact contents100/100 times on H: and100/100 on matched C: (Go1.27.5).
Existing H: cancellation/quota/archive guards x3PASS. All three exact owned temp
roots removed nonrecursively after Go test cleanup. No production retry/quota/ACL/
AV change. Historical H:AccessDenied cause remains OPEN/UNKNOWN; passing repeats
are current scoped evidence, not a fix, storage reliability or root-cause proof.

Evidence: build/p7-minimum-go-validation (4document+1test beforecopies/all1375starting
hashes/tool manifest/verification/tests/review/cache snapshots/ownership) and
build/p7-zip-publication-disposition (unchanged source copies/logs/review/summary).
All1370other starting paths and fixed EXEs preserved; HEADa77553c/develop/indexempty.
No source/store migration, extra persistent app EXE, hardware/Android/Flutter,
commit/push/deploy. No JS/fullrace/scanner rerun for this production-preserving slice.

Next exact action: inspect retained maximum16MiB/4KiB fragmented-parser stress
and private read/parse ownership with bounded fixtures; preserve its historical
30s race FAIL until new evidence resolves it. Remaining gates: legacy identity/
heldAndroid/WAN trust, archive aggregate budgets/remoteclock, broader residual/
soak and H:failure disposition, physical/deployed and explicit P7 exit decisions.
Do not infer approval for new quotas/identity migration/waivers. P7 IN_PROGRESS;
P8/publicSDK remain gated. Stop process-local1.25 selection for tool rollback;
owned cleanup only after tool-manifest/path checks, never shared/global tools.

## Previous checkpoint - P7 minimum-Go installation HELD by maintainer

12 December / R24. Maintainer requested read-only discovery instead of assuming
a runner path. Actual absolute-path `go version` probes found only:
- C:/Program Files/Go/bin/go.exe: go1.27.0 windows/amd64.
- root build/p7-tools/go1.27.5/go/bin/go.exe: go1.27.5 windows/amd64.

Search PASS in stated scope; exact Go1.25.0 NOT FOUND and minimum-version
compatibility NOT RUN/BLOCKED.39unique PATH directories,process/user/machine
GOROOT/GOPATH/GOMODCACHE/GOENV metadata,Go env tool-location keys,standard software/
drive-level/WinGet/Scoop/Chocolatey roots,Go/uninstall registry,default+isolated
toolchain caches,userSDK/wrappers/projecttools and available local runner metadata
inspected. No access errors. No registered/configured accessible dev runner or
WSL distro identified; running wslservice alone is not a compiler/runner. No
unconfigured remote-runner or whole-disk absence claim. No VM/service/job started.

Version probes forced process-local GOTOOLCHAIN=local/GOENV=off/GOTELEMETRY=off/
GOPROXY=off/GOSUMDB=off. No auto-toolchain fetch, download, installation, tests,
app build or production source/dependency/minimum/default Go/global PATH change.
Two fixed EXEs/source/goldens/master inputs byte-preserved;HEADa77553c/indexempty.
Earlier35Go/35race/632JS/SDK/MCP evidence retained, not rerun for discovery.

Latest maintainer decision12December: "अभी installation रोकें; minimum-Go gate
खुला रखें" (DEV-143). Installation/download HELD, not authorized. Exact-minimum
compatibility remains NOT RUN / OPEN; this is not accepted deferral, PASS or P7
exit waiver. No archive was downloaded and no setup is running to cancel.

Next exact action: retain the installation hold. Do not download/setup a compiler
or infer permission from a later generic continue. Resume this gate only after
explicit changed authorization, or a newly supplied/verified existing runner under
the recorded offline test plan. Fixed app builds remain approved1.27.5. Existing
official archive/size/hash/footprint proposal is historical and HELD, not an action
to execute. Other independently authorized P7 slices may continue; this decision
does not pause the whole plan or authorize P8/publicSDK/release.

Evidence root build/p7-minimum-go-search:4docbeforecopies/all1375starting paths,
read-only search scripts/local+cache+runner/backend+registry inventories/version
outputs/hashes/summary/ownership.1371other starting files and fixed binaries
preserved. Rollback matching4document hunks only; discovery changed no installation
or cache to undo. Other previously recorded P7 risks remain open.

## Previous checkpoint - P7 device display text containment scoped PASS

12 December / R22,R05. Five text escapes in renderAvatarCircle/renderMasterList:
unvalidated remote avatar now text, not HTML/forged control markers; initials
(already ASCII-sanitized), address and numeric-port display also escaped. Normal
IP is transport/scan-sourced and ports Go integers, so those are hardening. Same
emoji/initials/router SVG/classes, captured selection/pin/WAN targets/defaults,
sort/filter/disabled/confirm/propagation, all actions/providers/grants unchanged.
All source outside these two functions is byte-identical. No new UI or probe.

Six new VM cases RED1PASS/5FAIL ->GREEN6; all14device cases/fullJS632/54files
PASS/3.803s; relevant UI/resourcehost/Agent/MCP/root Go5 PASS/25.373s;
fullvet0/20.304s. Independent production review PASS (reviewer authored tests;
root reviewed tests). VM/static marker structure is not live-browser exploitation,
keyboard/global-XSS/authenticated-device/deployed proof. Current Go source/SDK
unchanged, so preceding full35Go/full35race/19SDKgroups x3race/instrumented child
remain applicable; no new full/race command claimed in this renderer slice.

Only existing desktop35395773...B94C1423 rebuilt; exact362390app.js bytes embedded.
MCP unchanged892E8218...5958F2D6. Current same-PC fourMCP+oldSDK1/CLI/IPC PASS:
12two-client commands/7saved reads add0requests,2explicitSIMULATED reads,restart/
fresh selection/revoke/stop/closed/EOF/all owned children closed. Desktop scan0
finding IDs in recorded scope; localSDKversion unidentifiable, official1.9.1 base
version scan0 + reviewed patch retained, not complete patched SDK reachability.

Root build/p7-device-text-baseline:6beforecopies/no new app paths/2sourcefreeze,
RED/GREEN/review/provenance/tests/exactasset/build/live/scans/ownership/patch;
1369other starting paths preserved including all R23SDK source/notices/goldens.
Rollback only matching6beforecopies or selected later hunks; preserve cumulative
work/master docs/user stores. No Flutter/Android/hardware/realsettings/dependency/
extraEXE/commit/push/P8/publicSDK. H:/C:50/50synthetic renames PASS with exact
cleanup; actual ZIP/StoreReceivedFile failure cause remains OPEN/UNKNOWN.

Next exact prerequisite: maintainer selected an EXISTING Go1.25.0 runner and
will provide its path. Absolute Windows go.exe path or accessible runner identifier
is PENDING; exact minimum compiler tests remain NOT RUN. No additional compiler
download/setup is authorized or performed. Archive proposal below is not selected.
When path arrives: inspect/verify version+runner, use process-local GOROOT and
GOTOOLCHAIN=local/CGO0/offline readonly dependencies/isolated synthetic profile;
focused compatibility first, normal full module if PASS. Keep approved1.27.5
fixed-output builds. Do not infer location/access or download a substitute tool.

P7 remaining gates: maximum-fragment parser performance; actual min-Go compiler;
legacy identity/heldAndroid/WAN trust; archive/remote-clock/remaining failure/soak
disposition and actual H: publication cause; physical/two-machine/deployed checks
and explicit exit/defer decisions. No waiver inferred; P7 IN_PROGRESS/P8 gated.

## Previous checkpoint - P7 bounded MCP admission scoped PASS

12 December / R23. Approved16 pending messages/32MiB retained input now active on
stdio server and Agent CommandTransport; existing16MiB frame cap remains. Uses
pinned official SDK1.9.1 local patch nearmitra-admission-1 at the SAME IO/JSONRPC
owners, no replacement parser/transport/listener/tool/grant. Only3upstream
production files changed;226base files including wire types/tests stay identical.
Full cached upstream229files/2,759,288bytes/license retained,4newGo files+patch note.
Pending responses also occupy slots; full encoded capacity/unknown fields/params/
results/ID/error backing charged. Shared batches stay owned through last worker
AND actual final write. EOF/overflow cancels calls AND notifications and closes
carrier; uncooperative work remains pending. Standalone cancel is synchronous,
static cause/log, no bypass queue or retained uncharged peer reason.

PASS19new SDK groups x3race/20.542s (including100 sequential real legacy MCP
requests), full retained MCP+JSONRPC suites/41.556s on same production source
before last test-only addition; actual stdio17-message batch/unread-stdout exits1
with one static log. Current app fullGo35/138.450s,fullrace35/387.592s,
actual race-instrumented MCP handshake+overload child/13.232s; JS626/54files;
fullvet0/14.300s. Independent source/lifetime review+root review PASS. All
earlier setup/fixture/public-message-shape failures retained and corrected.

Same fixed desktop D7BB57E1...71FA890C and MCP892E8218...5958F2D6 rebuilt; no new
persistent EXE path. Current same-PC CLI/IPC/fourMCP/originalSDK1client PASS:
12two-client commands/7savedreads add0requests,2explicitSIMULATED reads,restart/
freshselection/revoke/stop/closed/EOF/all owned children closed. Source/current
binary scans0finding IDs, but local SDK version is unidentified by scanner;
separate official1.9.1 base VERSION scan0findings + reviewed exact patch retained.
This is not full patched-SDK advisory reachability, global/legal/deployed clearance.

Evidence root build/p7-mcp-admission-baseline:10beforecopies/236newowned paths,
13sourcefreeze/SDKmanifest+patch/tests/review/build/live/scans/ownership. Only3
base production edits among234localSDKfiles; preserve1129other starting paths.
Rollback matching owned beforecopies/new paths together or selected later hunks;
never remove parent third_party/existing licenses or reset cumulative work.
No realsettings/credentials/hardware/Flutter/Android/commit/push/P8/publicSDK.

R23 aggregate admission source gate scoped PASS; maximum16MiB/4KiB fragmented
parser race stress remains historical FAIL/CPU-latency OPEN, not hidden by full
suite PASS.32MiB is admitted input backing, not hard process RAM/CPU: parser/control
scratch/output/caller-owned decoded results separate. Actual minimumGo1.25,
heldidentity/Android/WAN,archive budgets/remoteclock/H:failure cause,physical/
deployed/final-soak gates remain. Parallel H:/C: rename disposition has its own
root build/p7-rename-disposition evidence; do not infer a production fix.

Parallel rename probe PASS H:50/50,C:50/50,100verified publications/0retries and
exact nonrecursive cleanup, Go1.27.5. This raw-directory fixture excluded ZIP and
StoreReceivedFile; historical AccessDenied cause remains OPEN. Zero-time samples
19H/2C prevent a timing/comparative performance claim. No filesystem policy changed.

Next bounded source slice: confirmed R22 remote avatar text can still inject
HTML/forged markers despite scoped inline-handler containment. Escape avatar
text; initials are already ASCII-sanitized, and normal IP/ports are socket/scan
values and Go integers, so escaping those is defense in depth. Preserve SVG/native
controls/targets/valid display; poison metadata RED->GREEN plus JS/relevant Go/
current desktop parity. Broader HTML safety remains unclaimed.
P7 IN_PROGRESS; P8 and public SDKs remain gated.

## Previous checkpoint - P7 device controls renderer containment scoped PASS

12 December / R22,R05. Nearby/LAN selection and pin, trusted revoke and WAN
connect/select/unpair now use fixed markers and captured primitive callbacks.
Same targets/defaults/sort/filter/disabled native buttons/confirmation and real
event propagation; existing action functions/settings POST/backend grants and
all code outside the three renderers preserved. No new UI/probe/identity/grant.

PASS actual-controller VM8groups RED0pass8fail ->GREEN8; fullJS626/54files/3.101s;
relevant UI/resourcehost/Agent/MCP/root Go5/18.869s; fullvet0/13.533s. Root scoped
source/test review PASS; delegated final review NOT RUN (workspace-credit error).
Prior fullGo35/current fullrace35 and instrumented MCPchild apply to unchanged
Go source; no new full/race command in this renderer slice. VM is not live-browser,
keyboard, global XSS-free or authenticated peer identity evidence.

Existing desktop only overwritten25DB2FCC...1E62476D, exact changed app.js bytes
present; MCP unchanged76FF2549...E71730EB. Current same-PC headless/CLI/IPC/fourMCP
and old SDK1 client PASS:12two-client commands/7saved reads add0requests,2explicit
SIMULATED reads,restart/freshselection/revoke/stop/closed/EOF/all children closed.
Binary scan0finding IDs in recorded scope, not deployed/global security clearance.
No extraEXE/dependency/Flutter/hardware/realsettings/commit/push/P8/publicSDK.

Evidence root build/p7-device-controls-baseline:8before/one newtest/5sourcefreeze,
RED/GREEN/unchanged surrounding source/reviews/tests/build/exactasset/live/scans/
ownership/patch. Preserve1130other starting paths. Rollback only matching owned
beforecopies/newtest or selected later hunks; never restore cumulative files.

Maintainer explicitly approved R23 policy AND narrow pinned SDK1.9.1 local patch
if an upstream hook is insufficient:16ordinary pending messages/32MiB retained
input per connection, close on overflow. Next exact action: capture fresh baseline,
inspect official admission/cancellation/batch/write ownership, implement at the
existing connection owner with bounded control handling and old-client contracts.
No quota/SDK code changed yet. Approval does not waive tests/physical/held identity/
Android/WAN/minGo/H:FS/archive/remote-clock/final-soak gates. P7 IN_PROGRESS.

## Previous checkpoint - P7 truthful analytics / current full race scoped PASS

12December/R13,R21. Existing legacy analytics now reports metadata only: no
invented Direct3D12/physicalcore/installed-or-loaded/inference claims; failedRAM
is unknown, validzero retained. Same WMI/CLI/memory probes/route/JSONfieldtypes/
permissions/config/counters, no new probe or readiness provider. Browseruses
server labels as text/neutral metadata instead of green readiness. OnlyGPUheading
renamed; no newUI/GPU integration/P8. Old CLIerror/empty metadata remain
indistinguishable; legacyollama_installed bool is candidate lookup, not readiness.

PASS3pureGo groupsx3/28.893s;4actual-controllerJS RED4fail ->
GREEN4; fullJS618/53files. FullGo35/123.885s (same production source, before test-only ordering fix;
30targeted normal repeats after) and current FULLrace35/
298.063s,zero racewarnings; separate actualMCPchild instrumentation
PASS/8.071s; fullvet0/17.116s. Source/currentdesktop scans
0finding IDs in recorded scope. Cross-review of production/otheragentGo fixtures
PASS; JSfixture author reviewed production, not independent JS test authorship.

Current SAME-path desktop54DC9A95...1CE540FC; MCPunchanged76FF2549...E71730EB. Exact
app.js/index bytes embedded. Current headless/CLI/IPC/fourMCP+SDK1client PASS12
two-client commands/7savedreads add0requests;2explicitSIMULATED reads,restart/
freshselection/revoke/stop/closed/EOF/all owned children closed. No extraEXE,
Flutter/hardware/realsettings/deps/commit/push/publicSDK. Earlier reviewcredit
BLOCKED and fixtureFAILs remain resolved history; maxfragment16MiB/4KiB race
stress FAIL remains OPEN R23, not hidden by this fullsuite PASS.

Evidence root build/p7-analytics-label-baseline:8before/3new/7sourcefreeze,
unchangedprobes/JSON/permission tail/outsideanalytics/browser/HTMLlabel proof,
tests/scans/reviews/currentasset/live/ownership/patch. Preserve all1135starting
paths except8owned. Rollback only verified8before/3new or selected later hunks;
never restore whole cumulative files or user stores.

Next exact independent source slice: contain the remaining confirmed R22 inline
contexts in renderMasterList (Nearby/LANselect+pin),renderTrustedDevices(revoke),
renderWANView(connect/select/unpair). Fresh baseline, primitive captures/fixed
markers/closures, preserve existing targets/confirm/bubbling/grant checks; actual
controller poison fixtures beforepatch. No newUI or genericdispatcher.
Resolve pending R23 decision before editing SDK/dependencies
or adding queue limits; proposed16messages/32MiB retained input/close-overflow plus
maintained pinnedSDKpatch if official hook insufficient, separate explicit
approval per ExecutionPlan4. No answer inferred from elapsedtime/continue.
Independent R15 decoder measurement now recorded:100/1000/10000emptyentries
use34880/286992/2808720median allocated bytes before payload quota; no extraction,
transfer capacity or hardbudget claim. Existing10GB decimal policy unchanged.
Remaining review: aggregate budget policy,
remote clock-boundary disposition and final security/soak evidence. Do not choose
new limits or change clock/grant semantics without compatibility authorization.
MinimumGo1.25 compilerNOTRUN; Androidheld/R03-R04legacyidentity/R17WAN/H:FS/
physical/deployed/longerscale gates remain. P7 IN_PROGRESS/no P8; supported
headless package independent but combineddesktop/legacyproviders stillUI-linked.

## Previous checkpoint - P7 peer-ID renderer containment scoped PASS

12 December / R22,R05. Actual renderAIPeersTable no longer interpolates claimed
peerID into executable onclick. Same native button/labels/classes; fixed marker
and property closures capture String(existingIDorIP)/action at render. Existing
toggle/settings POST/backend grant checks and all other app.js bytes unchanged.
No rendering-triggered read/action, identity upgrade, new UI, listener or provider.

PASS5actual-controllerVM cases RED1pass4fail ->GREEN5; fullJS614/52files; relevant
UI/resourcehost/Agent/MCP/root Go5 PASS18.379s; fullvet0/12.366s; independent scoped
review. FullGo35/current affectedrace5 from preceding same-source Go slice retained;
not rerun because this slice changes only renderer/test, not Go production.
Existing current desktop C7D9B86F...57F2EC21 overwritten only, exact361039app.js
bytes present; MCPunchanged76FF2549...E71730EB. Current headless/CLI/IPC/4MCP+SDK1
PASS12two-client commands/7savedreads add0requests;restart/revoke/closed/EOF/all
owned children closed. Binary scan0finding IDs in scope. No extraEXE/userdata/
Flutter/hardware/dependency/commit/push/P8/SDK. VM is not live browser/keyboard
exploit proof; claimedID/IP grants remain unverified. Initial runner relative-path
error corrected; fullJS then PASS, no source test failure hidden.

Root build/p7-peer-render-baseline:5before/one newtest/2sourcefreeze/RED/GREEN/
outside-function equivalence/scoped review/results/current asset/live/ownership/
patch. Preserve all1134starting paths except5owned; before ResourceHost checks
remain historical and source preserved. Rollback only hash-matched5before/one new
test or selected later hunks; never fullreset. Rebuild existing output only.

Next safe independent R13 slice: legacy AI analytics invents Direct3D12 fallback
and loaded/installed claims from WMI name/executable/list metadata. Preserve
existing route/fields/types, providers/permissions and exact probe calls; use
truthful unknown/metadata wording in Go and actual browser consumer with mocked
tests, no additional system/model probes. R23quota/fork pending; heldAndroid/
identity/WAN/minGo/H:FS/aggregatebudget/physical/deployed/final readiness remain.
P7 IN_PROGRESS; no new product UI/publicSDK or gate waiver.

## Previous checkpoint - P7 independent resource-only host scoped PASS

12 December. develop/HEADa77553c/index empty unchanged. Actual --headless now
constructs internal/resourcehost directly: no HTTPServer/AppLauncher/globalUI
owner. Desktop shares localapi handlers/extensionhost protected stores and keeps
its existing owners. Same Manager/Workspace/Authority/Fence/localserver/runtimehost,
9routes/global guard/5SID-scoped IPC listeners, selected grants and4MCP contracts.
No second daemon/registry/grant/transport/dependency/settings format or new UI.

PASS9host+6APIgroups x3normal/race; oldUIfocused x3/5.186s;
fullGo35/124.135s,affectedrace5/116.263s,JS609,fullvet0.
Compiled graph227packages/18local/6external; no UI/assets/AI/discovery/transfer/
nativecapture/IoT/WAN. Independent source/test review PASS (no independent rerun).
Actual previous/current fixed binaries21HTTPcases/session shape identical;
new headless/CLI/IPC/4MCP+oldSDKclient PASS12two-client commands/7savedreads add0
adapter requests;2explicitSIMULATED22.5C reads,restart/newselection/revoke/exit0/
closed/EOF/all owned children closed. Source/desktop scans0finding IDs in scope.
Current desktop4182D129...87F4C910 overwritten at SAME path; MCPunchanged76FF2549...
E71730EB; no extraEXE. Combined desktop entry still importsUI; Windows-only
composition is not service/session0, binary-size, native/hardware or release proof.

Earlier automatic-review credit BLOCKED and agent fixtureFAILs remain historical:
capacity restored through normal review; corrected absoluteURL/plain401 tests
now PASS, no production guard weakened. No Flutter/hardware/realsettings/credentials/
dependencyinstall/commit/push/P8/publicSDK. Root build/p7-resource-host-baseline:
11before/7new/14sourcefreeze/independent21casegolden/ownership/patch/results.

Next independent authorized slice: R22 peer-table renderer interpolates claimed
peer ID into inline onclick (app.js renderAIPeersTable). Fresh baseline, actual
controller RED fixture, replace only executable interpolation with fixed marker/
closure, preserve exact selected ID/action/POST and grant checks; no new UI or
authentication semantics. R13 metadata labels follow separately if evidence
supports. R23 quota/localSDKpatch pending; Android/identity/WAN/minGo/H:filesystem/
aggregate budgets/physical/deployed and finalR01-R21 readiness disposition remain.
P7 IN_PROGRESS; no P8 gate waiver. R10 supported headless package independent,
legacy desktop/provider composition remainsUI-linked and is recorded as residual.

Rollback only this slice: hash-check ownership.json, restore7source+4doc before
copies/remove7matching new files, or reverse selected patch hunks after later work.
Never reset earlier P6/P7/maintainer files or real stores. Current EXE can be
rebuilt only at existing path from selected source; no rollback binary copy.

## Previous checkpoint - P7 HTTP listener lifecycle PASS (12 December)

HEAD develop/a77553c and empty index unchanged. Root build/p7-local-server-baseline
captures12beforecopies/all1125starting hashes,10source freeze,review/results and
isolated rollback patch. Stdlib internal/localserver now owns the actual listener,
request context,10attempt retry, startup/Serve/drain barriers and one stop worker.
UI retains sole serveMu admission and concrete workflow/background callbacks;
no copied authority/resource/session/registry, route/grant/store/dependency change.

PASS10newgroups x3normal/race,9oldHTTP+6workflow groups retained, actual compatibility
x3; fullGo33/165.697s, affectedrace5/138.386s,
JS609,fullvet0. Independent scoped source/test review PASS; reviewer inspected raw
results, did not rerun tests. Graph7direct stdlib imports/191dependencies/no UI.
Failed/partial/panicking startup and pending timeout retain true ownership;
late listeners close;20concurrentStarts ->1start; HTTP drain precedes child cleanup.
Pre-Start cancellation now skips child construction, preserving retained cleanup.

Current desktop97B68BE5...2E0C6970 overwritten at SAME existing path; MCP unchanged
76FF2549...E71730EB; source/desktop scan0findingIDs in recorded scope. Actual
headless/CLI/IPC/fourMCP+SDK1client checks PASS12two-client commands/7saved reads
add0requests;2explicit simulated reads,restart/fresh selection/revoke/exit0/closed/
EOF/all owned children closed. No new EXE path/Flutter/physical/real settings/
dependency install/commit/push. Initial sandbox JS-script/listener-inspection
checks BLOCKED by execution/CIM permissions; approved normal-test escalation
resolved them. No source-test failure hidden. R10PARTIAL/P7IN_PROGRESS/no P8/SDK.

| Remaining P7 gate group | Actual status / next action |
| --- | --- |
| Independent host composition (R10) | PARTIAL: listener/authority/ingress/commands/lifecycle extracted; ResourceHost/main still construct HTTPServer/UI/assets/provider bindings. Next move the resource-only composition behind existing consumers, with one owner and output goldens. No claim that this slice makes the full host independent. |
| MCP aggregate admission (R23) | OPEN: approved SDK frame bound exists; queue/count/retained-byte limits and overload/fork policy require the previously requested explicit decision.16MiB/4KiB maximum-fragment race stress FAIL retained; middleware is too late. No new quota/fork implemented. |
| Identity and deployment trust (R03/R04/R17) | OPEN/HELD: Android secure profile/dependency held; legacy claimedID/IP grants unverified; production WAN trust/re-import not certified. No migration/downgrade/expanded grant. Required containment or explicit deferral needed before exit. |
| Remaining automated disposition | PARTIAL: actual minimum Go1.25 compiler NOT RUN (tests use1.27.5); H:Rename AccessDenied unresolved; broader R12/R13/R15/R16/R20/R21/R22 residual inventory and final current-graph regression/soak/exit review remain. Prior full28-package race plus current affected5 are separate executions, not one full33-package race. Existing measured workloads retained, not installed capacity claims. |
| Physical/deployed evidence and exit decision | NOT RUN: two-machine LAN/DirectP2P/native media/scale/serial/BLE/USB/NFC/sync/deployed builds. A supported source-ready scope needs explicit acceptance of any deferred validation; it is not a PASS or release-ready certification. P8 stays gated. |

Next exact independent action: baseline the existing resource-only composition
(headless_runtime.go, extensions.go, resource_workspace.go/handlers and local
services) and define the minimal shared backend binding. Reuse existing manager,
Workspace, authority, guards and lifecycle; preserve selected-generation/approval/
same-user IPC/4MCP goldens. Do not add another daemon/registry or move legacy media
and all providers at once. This next slice is NOT IMPLEMENTED. R23 decision still
pending; no repeated permission inferred from generic continue.

## Previous checkpoint - P7 local HTTP ingress extraction PASS (12 December)

develop/HEADa77553c and empty index unchanged. Root build/p7-local-ingress-baseline:
six beforecopies/all1120starting hashes/seven-source freeze and independent116route
before-policy capture. Stdlib-only internal/localingress now owns real method/
transport/origin/proxy/auth/body guard and rejection deadlines. UI retains unchanged
HTTP server constructor/routes and same authority/principal callback. No second
authority/resource registry/listener/grant/dependency/UI/persistent format.

Production order preserved: transport/route -> auth -> principal binding -> body
check -> provider. Binder precedes body guard; it only attaches existing authority.
Same116routes/method strings, headers/status/reasons,1MiB/1024/4096limits, bulk
exemptions, read/close/reset deadlines and unwrapped streaming writer. Before/new
transport/body code equivalent after name/constant substitution; constructor
suffix and route golden identical. Missing authority in new Wrap fails401 for
protected API. Explicit TransportOnly preserves old pure-test behavior; unused
anonymous UI production helper removed. No production nil-authority caller found.

PASS12guard groupsx3normal/race,6oldpure groups moved;3old UIintegration groups
(ASTroutes/server+assets/real incomplete-chunk close) retained plus3newadapter
groups; existing auth/command/audio/headless testsx3/7.139s. FullGo32/137.916s,
JS609,fullvet0/14.426s; ingress/UI/IPC/root race4/114.489s. Import graph:
8direct stdlib imports/191stdlib dependencies, no project/external/UI/authority
imports. Final root self-review/equivalence checks PASS; delegated final review
NOT RUN after agent capacity failure, not counted as independent approval.

Current desktop11A8C148...3963CA4A overwritten at existing path; MCP unchanged
76FF2549...E71730EB. Current source/desktop scans0finding IDs in scope. Actual
same-PC headless/CLI/IPC/four-MCP+oldSDK1 client PASS12two-client commands/7saved
MCP reads add0requests;2explicit SIMULATED reads, restart/fresh selection/no
restored observations/autoreads, revoke/oldselection denial, exit0/closed/EOF/all
owned children closed. No new EXE path/Flutter/hardware/real settings/dependency
install/commit/push. R10 PARTIAL/P7 IN_PROGRESS/no P8/public SDK.

Next exact independent R10 resume: inventory lower-level local_http_runtime.go
listener/request/drain owner against already extracted runtimehost. It still owns
concrete audio workflow/background children and HTTPServer.serveMu admission;
propose ports for existing child lifetimes rather than copying a server/owner.
Preserve partial-start barrier,10bind attempts/cancel-aware retry, cancel-first
ingress, actual Serve/Shutdown and retained pending cleanup. Do not move full
ResourceHost or introduce another daemon/registry in one step. This next slice is
NOT IMPLEMENTED. R23 quota/local SDK patch remains pending, maximum-fragment
stress FAIL/held identity/Android/minGo/physical/deployed gates retained. Exact
rollback/ownership/results: root build/p7-local-ingress-baseline.

## Previous checkpoint - P7 local authority owner extraction PASS (12 December)

develop/HEADa77553c and empty index unchanged. Root build/p7-local-authority-
baseline retains seven beforecopies/all1116starting hashes and seven-source freeze.
Maps/mutex/digests/entropy/expiry/purpose/header+command scope now live in stdlib-
only internal/localauthority. UI holds only its one core pointer behind existing
HTTPServer.sync.Once and maps neutral ticket/session values to unchanged v1 DTOs.
No second authority, resource grant, peer identity, protocol, persistence, listener,
dependency or UI. Shared opaque-token helpers preserve audio/signaling behavior.

PASS12pure groupsx3normal/race; retained7UI groups+3newadapter groups and command/
ingress/headless fixturesx3/10.154s; fullGo31/136.006s; authority/UI/IPC/root
race4packages/129.878s; JS609/fullvet0/17.899s. Owner graph:8direct stdlib
imports/191stdlib dependencies; no UI/IPC/resource/project/external dependency.
Eight core/helper bodies match after renames; HTTP/JSON/launcher suffix identical.
Private map tests/unsupported-purpose case moved into owner; no debug map API.
Initial cache setup BLOCKED, retries PASS with approved sharedcache escalation;
104583027bytes of verified owned disposable cache/compiler files removed, no
duplicate cache retained. Source/tests/historical raw evidence preserved.

Current fixed desktop FB680B87...8871533D rebuilt only at existing output; MCP
unchanged76FF2549...E71730EB. Current source+desktop scans0finding IDs in scope.
Actual same-PC headless/CLI/IPC/four-MCP/oldSDK1client PASS12two-client commands,
7saved MCP reads add0adapter requests;2explicit simulated reads, fresh restart
selection/no restored observations/autoreads, revoke/oldselection denial, exit0,
closed unavailable/EOF/all owned children closed. No hardware/Flutter/real settings/
credentials/dependency install/extra application EXE/commit/push.

Fixed existing policy: ticket/command30s, browser8h,64tickets+64sessions,3entropy
attempts, nonrenewal; wrong origin/unsupported purpose leave ticket, eligible
exchange consumes before capacity/entropy failure; browser command access and
caller-only command detach unchanged. Core is not an HTTP firewall: Origin,
RemoteAddr/proxy checks and same-user IPC owner verification remain existing
adapters. Valid token shape/digest is not authorization or remote-peer identity.
Main/ResourceHost still imports UI; R10 PARTIAL/P7 IN_PROGRESS/no P8/publicSDK.

Next exact independent R10 resume: fresh baseline for local_ingress.go guard/
method inventory extraction into stdlib-only internal/localingress. Keep concrete
localHTTPServer/routes and existing authority/principal bindings in UI. Preserve
transport/route -> auth -> principal injection -> body check -> dispatch ordering;
binding currently occurs BEFORE body validation. Keep bulk exemptions/limits,
rejection deadlines and explicit transport-only test helper behavior; production
must supply real authority. Move pure tests, retain route coverage/actual server/
authority/audio tests. Next extraction NOT IMPLEMENTED; do not move full HTTP
composition/native lifetimes in one step. R23 quota/local SDK patch still pending;
new generic next-part instruction grants neither. Held identity/Android/minGo/
physical/deployed and maximum-fragment stress gates remain. Exact ownership/
selective rollback/results: root build/p7-local-authority-baseline.

## Previous checkpoint - P7 runtime-command backend extraction PASS (12 December)

develop/HEADa77553c and empty index unchanged. Fresh root build/p7-runtime-control-
baseline captures six beforecopies/all1111starting hashes and seven-source freeze.
Runtime command parsing/dispatch and SAME64-entry/1-minute duplicate fence moved
from UI to internal/runtimecontrol. UI supplies lazy callbacks to the existing
localAuthority, Workspace, ExternalManager and root shutdown; type alias/once
keeps one lazy fence perHTTPServer. No new authority/registry/route/provider/store/
dependency/quota/SDK change or eager initialization. R23 approval still pending.

PASS16backend groupsx3normal+race; old UI command/response and new4composition
groupsx3/18.381s; fullGo30/151.139s; entire backend/UI/root race/124.857s;
JS609/fullvet0/27.185s; independent source review and import graph. Invalid,
expired/wrong-purpose tokens0dispatch/bodyreads; cancelled0owners;16concurrent
same-ID requests ->1action/15duplicates. Browser and command purposes unchanged.
Four old MCP tools/goldens remain; actual current-source headless/CLI/IPC/SDK1.0
fixture PASS12two-client commands/7saved MCP reads add0source requests;2explicit
simulated reads, restart/fresh selection/no restored observations/autoreads,
revoke/oldselection denial, exit0/closed/EOF/all owned children closed.

Only existing current desktop EXE overwritten (74282332...898C0DF9); MCP unchanged
76FF2549...E71730EB; no new application EXE path. Current source/desktop scans
0finding IDs in recorded scope. Backend has no UI/AI/audio/discovery import;
existing extensions/resource/runtimeapi contracts still bring DPAPI/x/sys. It is
application control, not a newly pure domain or fully independent host.
Combined main/ResourceHost still imports UI; R10 PARTIAL/P7 IN_PROGRESS/no P8.
No Flutter/hardware/user settings/credential migration/commit/push.

R23 policy/local SDK patch question remains pending; generic continue was not
treated as approval. Preserve current16MiB frame cap/SDK1.9.1 and retained maximum
fragment stress FAIL. No new aggregate limits/fork before the explicit decision.
Independent next R10 resume: fresh baseline, extract the existing per-process
localAuthority map/mutex/entropy/expiry/purpose owner into stdlib-only internal/
localauthority. Keep exact HTTP request checks inside that owner, not adapter-
supplied authorization booleans. Neutral ticket/session returns must be mapped
to existing IPC/HTTP DTOs in the current adapters; do not import audioipc or
instantiate a second authority. Keep shared randomLocalToken/localTokenKey
format behavior for audio admission/signaling. Split mixed pure/adaptation tests
carefully and preserve browser8h/command30s/ticket30s/64+64capacity/three entropy
attempts/nonrenewal/exchange consumption/caller-only detach. This next extraction
is NOT IMPLEMENTED and R10 does not become complete merely by moving it.
Scoped ownership/rollback/results: root build/p7-runtime-control-baseline.

## Previous checkpoint - P7 local-service lifecycle extraction PASS (12 December)

develop/HEADa77553c and empty index unchanged. Fresh root build/p7-runtime-host-
baseline retains seven beforecopies, all1109starting-file hashes and five-source
freeze. New internal/runtimehost owns the SAME existing five-stage startup/
rollback/shutdown lifetime; UI supplies unchanged concrete HTTP/IPC bindings and
static optional-error logging. Desktop and ResourceHost use that same owner.
No second registry, listener, permission, dependency, store or product UI.

PASS9pure owner groups/three repeats normal+race; existing UI launcher/headless/
busy/bootstrap tests/three repeats; full Go29packages/104.233s; affected entire
owner+UI+root race/105.120s (UI82.928s); JS609; fullvet0/12.310s. Import graph:
four direct stdlib imports/context/errors/io/sync,48stdlib dependencies, no other
project/external package. Before/after binding suffix and ownership reviewed
independently. Actual current-source headless/CLI/four-MCP/oldSDK1 client PASS:
12two-client commands and7saved MCP reads add0source requests;2explicit simulator
reads, restart/fresh selection/no restored live state, revoke, exit0, closed/
EOF and all owned children closed. Only existing desktop output overwritten;
MCP remains76FF2549...E71730EB. Source+new desktop scans0finding IDs in scope.

R10 remainsPARTIAL: combined main/ResourceHost composition STILL imports internal/ui
and links existing assets/native APIs. This slice extracts the lifecycle owner,
not the whole backend. R23 aggregate admission/max-fragment performance and held
identity/Android/minimum-compiler/physical/deployed gates remain; P7 IN_PROGRESS,
no P8/publicSDK. No Flutter/hardware/user settings/dependencies/commit/push.

Maintainer input pending: R23 question explicitly covers both quotas/overflow and
maintenance of a pinned local SDK patch; no answer or approval inferred.
Next exact action: obtain the R23 admission-policy/dependency decision documented
under the single P7 report's "Next R23 decision - bounded SDK admission"; no SDK
fork, wrapper, quota or compatibility change before that answer. Independent next
R10 inventory is complete for the next seam: runtime_commands.go handler and its
bounded duplicate fence can move together into internal/runtimecontrol. Inject
the same localAuthority.authorized/detach, Workspace.Snapshot, lazy extension
ExternalManager, mode and shutdown callback; do not clone HTTPServer/state owners
or initialize providers early. Preserve current ingress, exact envelopes/limits,
64-entry/1-minute fence, selected-generation checks and shutdown ordering. This is
NOT IMPLEMENTED; start a fresh owned baseline before that independent slice.
Exact scoped ownership/selective rollback: root build/p7-runtime-host-baseline.

## Previous checkpoint - P7 approved MCP dependency compatibility slice PASS (12 December)

HEAD develop/a77553c unchanged; index empty. Explicitly approved SDK1.9.1,
x/sys0.44.0, required indirect modules/notices and minimum Go1.25 implemented.
Root build/p7-mcp-upgrade-baseline retains12possible-path beforecopies, all1077
starting-file hashes, source freezes and selective patch/ownership evidence.
Earlier P6/P7 source, original schema golden and maintainer plan edit preserved.

Four unchanged tools use captured explicit v1 schemas and a server-local typed
tools/list projection; normal SDK parsing/validation/cancel/stdio remain. Full
initialize+tools/list JSON equal at all3oldversions; actual SDK1.0 client PASS.
Server and Agent select16MiB inbound frames; Agent explicitly keeps2025-06-18.
No new listener, provider operation, authority, grant or global tool setting.

PASS full Go28packages/182.449s, full race28/271.544s/zero race warnings,
separately instrumented actual MCP child/7.853s, final affected normal MCP+
Agent/4.637s, JS609 and full vet0/40.053s. Final test-only small
fragmented-overcap cases also receive focused MCP race evidence. Initial schema
RED, TLS fixture failure and forced4KiB/16MiB race deadlines are retained.
Natural-fill16MiB boundary/oversize and small1/7/4096 fragmentation/cap PASS;
maximum fragmented-frame CPU/latency is NOT established. No production limit or
TLS rule/deadline relaxed. Original TLS verifier evidence fixed only in its test.

Source and both fixed-binary govulncheck0findings for this database/configuration;
selected graph17modules, used production closure10external modules/35packages,
23byte-exact license/patent texts retained. Not legal/release/deployed clearance.
Only existing desktop3F39B5CD...A9BE6699/MCP76FF2549...E71730EB paths overwritten.
Actual same-PC:12two-client commands/six updated+one original SDK MCP saved reads
add0adapter requests;2explicit reads, restart/fresh selection/no restored live
state, revoke/old-selection denial, exit0, closed unavailable/EOF and all owned
children closed. No hardware, user settings, Flutter, commit or push.

P7 remains IN_PROGRESS: R23 aggregate admission/fragmented-input performance,
R10 combined host/UI coupling, held Android/identity and minimum-toolchain/
physical/deployed gates remain explicit. No P8/public SDK. Exact next authorized
action: fresh baseline, extract only existing stdlib local-service lifecycle owner
from internal/ui to internal/runtimehost behind the same composition facade;
preserve five-listener policy and rollback/retained-close semantics. R23 has no
SDK public admission option; middleware is too late. Prepare a concrete compatible
policy/hook proposal before any new queue cap, transport wrapper or fork.

## Previous checkpoint - P7 approved isolated security/race tools (12 December)

Maintainer approved separate Go1.27.5, compatible MinGW-w64 and govulncheck1.11.0
test tools. No app dependency/go.mod/global PATH/settings change is authorized.
Fresh root build/p7-tool-validation-baseline captures four continuity/report
beforecopies and all starting source hashes; preserve P6/native/allocation/
renderer work and the maintainer plan edit. Disk before setup: H about5.2GB,
C about23.9GB free. Keep one isolated tools folder; compiler/source/license/hash
review precedes execution. No physical resources, Flutter, commit or push.

Plan: pin/verify/extract tools; verify compiler synchronization runtime; run focused
race then required full Windows Go/security/vet tests with isolated settings,
temporary process-only environment and cached app dependencies. Run govulncheck
source/current fixed binaries, distinguish findings from setup errors, fix only
authorized bounded regressions, and overwrite existing app EXE paths only after
checks justify it. Save exact results/tool footprints and selective rollback.
Other P7/R23/R10/identity/hardware gates remain open; P8/UI/SDK do not start.

Setup PASS: official Go archive SHA256 verified; portable compiler upstream digest
verified and extracted with Windows tar (SFX never executed). GCC16.2.0/MinGW14,
libsynchronization.a resolved; govulncheck1.11.0 built with Go1.27.5. Isolated
tree1,206,626,023 logical bytes including two retained archives. Process-only
PATH/CC/CGO; normal installed Go remains unchanged. PASS race preflight31.579s,
domain/pollcache/runtimeapi25.126s, native mock17.356s. Full race28 packages PASS
332.407s/zero warnings; UI86.504s completed normally, no process interrupted.
Actual MCP child instrumentation/handshake PASS9.786s; fullvet0 PASS22.807s.
Production-like CGO0 patched full Go28 PASS137.747s. Fixed desktop/MCP rebuilt
with Go1.27.5 at the same two paths, no extra EXE paths; final live check PASS:
12 two-client commands/six saved MCP reads add0requests; fresh restart selection,
revoke/old-selection rejection, exit0/closed/EOF and all owned children closed.
New binary scans confirm embedded1.27.5 and five dependency issues each, versus
26IDs in each prior1.27.0 binary. Security gate still FINDINGS, not clean PASS.

Source scanner completed19.557s onGo1.27.5: no stdlib findings, five dependency
issues remain reported. Four unreviewed SDK records have no package/symbol list,
so the scanner treats every SDK symbol as affected; generic function traces do
not prove absent HTTP/SSE mechanisms. x/sys has module/package-level match only.
Old fixed Go1.27.0 binaries scan with26 issues; retain before results, rebuild
only existing outputs after regression. No advisory exploit was executed.

Separate approval requested for a bounded official SDK1.9.1+x/sys0.44/minGo1.25
evaluation. No production dependency change before that answer. The report's
"Next dependency compatibility proposal" records exact scope, added dependencies/
license change, old-tool/client/schema acceptance and rollback; R23 aggregate
queue and R10/held identity/hardware gates remain independent.

Tool slice complete: four document paths owned, all1073 other starting paths
hash-preserved, empty index/HEADa77553c unchanged. Default Go still ProgramFiles;
no app dependencies, production source, user settings or credentials changed.
Source/binary scans completed with findings (security-readiness FAIL/open), not
a clean result. Full module graph remains BLOCKED offline; minimumGo/physical/
deployed checks NOT RUN. Exact resume: reconcile the pending dependency answer,
create a fresh owned baseline before any authorized change, preserve current
build/scan/race evidence. No install/upgrade implied by elapsed time or silence.

## Previous checkpoint - P7 renderer containment and dependency gate review (12 December)

State: IN_PROGRESS; source/test slices PASS, required readiness checks still open.
Six text-rendering security regressions reproduced then passed using the existing
escape-first formatter; 13 focused and full 609 JS tests PASS. Six affected Go
packages PASS, final embedded-asset test PASS; prior full 28-package Go, checkptr
and full vet (zero warnings) remain recorded. Native/allocation/P6 changes and
maintainer files preserved. No Flutter, physical resource or real settings used.

Current fixed desktop SHA256 9833AC69...0DB46AC embeds the exact final app.js;
MCP unchanged at 19627479...8225186. No new EXE paths. Actual headless/four-MCP,
two-client, saved-read, restart, revoke, exit0, closed-runtime/EOF checks PASS;
all owned children closed. Twelve commands/six saved reads added zero requests.

Offline cached-module verification PASS. Public version-matched metadata/manual
source review found real open gates: Go1.27.0 matches reviewed runtime advisories
(active JSON/multipart/Range APIs); this snapshot requires Go1.27.5 or newer fixes.
SDK1.0.0 parser case-folding is also on the active path. HTTP-only SDK mechanisms
are absent from our stdio integration; a broad NUL-key match has an absent later
parser mechanism. These qualifications are not scanner clearance. No dependency
or toolchain changed. SDK1.4.1 would raise minimum Go to1.25/add dependencies;
do not silently upgrade the project's1.23 contract.

R23: actual MCP accepted a bounded 2098359-byte initialization message, zero tool
calls. Message/queued-request budgets remain an unimplemented compatibility
decision. Race compiler unavailable; govulncheck absent; minimum-Go/full graph,
license notices, R10 host extraction and physical/deployed checks remain open.
Next exact action: obtain one consolidated test-tool prerequisite decision for
isolated patched Go, compatible Windows race compiler and pinned govulncheck,
then run security/race/regression evidence. Existing runner is an alternative.
MILESTONE_27_P7_CORE_READINESS.md has the concrete scope/acceptance and R01-R21
reconciliation. No P8/UI/SDK, installs, dependency changes, commit or push.
Evidence/rollback: root build/p7-render-boundary-baseline, six owned beforecopies;
reverse only owned hunks, retaining earlier app.js/P6 edits. HEADa77553c/indexempty.

Maintainer decision requested: isolated developer test-tool setup. Await the
reply; do not install tools or substitute a waived PASS. Full module-graph query
was rechecked after cache verification and remains BLOCKED with GOPROXY=off.

## Previous checkpoint - P7 cached-peer allocation correction (12 December)

P6 source/synthetic exit remains complete. P7 is IN_PROGRESS. Native ABI fixes
and the allocation correction pass their source/test gates. SelectPeer and
refreshLocked now retain only the matching peer copy, preserving first-match,
identity, route, selection epoch and cancellation behavior. No registry or limit
changed. The real cached selection/snapshot test at 10/100/1000 peers dropped from
43/313/3013 allocations to 16/16/16; provider calls stayed zero.

PASS: 17 focused groups, three repeats; six affected Go packages (30.757s),
603 JavaScript tests (2.685s), full go vet with zero warnings (30.450s).
The preceding native slice passed all 28 Go packages and strict checkptr.
Same QPC workload: 1000-peer p50 171.6 to 42.5 microseconds; traversal remains
linear. These are local synthetic measurements, not an installed-device SLA.

Both existing build/current outputs rebuilt successfully; zero new EXE paths.
PASS current-source headless/CLI/four-MCP smoke: 12 concurrent-client commands,
six saved MCP reads, zero extra adapter requests; fresh restart identity, revoke,
exit 0, closed-runtime unavailable and clean MCP EOF. All owned children closed.
Evidence and
selective rollback: root build/p7-peer-allocation-baseline (five beforecopies,
one new test); native slice and all unrelated files remain protected. HEAD
a77553c, empty index; no dependencies, real settings, Flutter, hardware, commit
or push. Next: finish live compatibility, finalize this slice, then complete the
P7 risk/dependency gate review. Race compiler, minimum Go, full dependency and
license/security review, physical checks and R10 host coupling remain open.
No P8 UI or public SDK work until the core gate passes or deferral is explicit.

## Previous checkpoint - P7 native/lifetime/load slice PASS; allocation fix next (12 December)

All6nativevetwarnings correctedwithout suppression: typedouts/taggedunion pointer
views, compiler uintptrescapes +KeepAlive, directtypedExplorer child pointer,
boundedLPWSTR/fullBSTR; exact24byteABI andpacked18byteformat preserved.2nativepacket
REDs retained thenGREEN:0frames !=silence/error; ReleaseHRESULT failure discardsPCM,
unreadmetadata releases0. Noactualcapture/newExplorerwindow/hardware. PASS16default
newgroups/3repeats7.411s, checkptr57.548s, fullGo28/177.705s, JS603/3.856s, fullvet
0warnings35.826s, independentreview/gofmt/diff. Test-onlyQPC clock correction after
fullGo followedtargeteddefault/focused+metrics; productionfrozen. No deps/install/
Flutter/settings/SDK/UI/commit/push. CurrentfixedEXE stillP6hash untilconsolidated
rebuild afterfollowing allocation slice. No extraEXEpaths. HEADa77553c/indexempty.

12measured syntheticcases:QPC10MHz100nstick,64rounds/8warmups; provider/physical0.
Cachedpeer10/100/1000; injectedDTO100/1000/10000 notinstalledregistry; admission
requests10/50/100 at32cap =>accepted10/32/32, restbusy, not100active sessions.
Initialtime.Now9of12zeromedians inconclusive retained; correctedQPC0zero256pairs,
300nsmedianpairincludesoverhead. Metrics/artifacts inrootbuild/p7-native-baseline,
rollback11ownedpaths(before7/new4), allunrelatedstartingfilespreserved. P7notpassed:
race/compiler/minGo/fullgraph/security/license/physical/R10hostcoupling open.

Exact next: fresh baseline before resource/workspace_runtime.go +newallocation
test/4docs. Same1000peer pipeline allocates~3017objects/~289KB/round; compileescape
proves retained&candidate inSelectPeer/refreshLocked causespervisitedallocation.
Copy onlythematchedvalue insidebranch thenretainaddress; noindex/cache/newregistry,
identity/route/order/epoch/selection/cancel behavior unchanged. Addreal AllocsPerRun
RED->GREEN budget/oldsemantic regressions, sameQPC12cases before/after, relevantGo/
JS/vet/diff andsamefixedEXE/MCP/headlesscompatibility once. Thencontinue independent
P7risk/dependency/native gate work; noP8UI untilcoregate passed/explicitdeferral.

## Previous checkpoint - P7 native ABI/lifetime and bounded workload slice (12 December)

Fresh rootbuild/p7-native-baseline captures3native sources+4records/allrepo hashes.
Preserve completedP6/maintainer plan. Root owns windowsaudio/native_windows.go and
ui/loopback.go plusnew native-memory tests; Explorer agent owns explorer.go/new
Explorer-native test; workload agent owns ONLY newresource/p7_workloads_windows_test.go.
Use typed native out pointers/tag-gated same-size union slots, exactcleanup and
compiler uintptrescapes on variadic COM wrappers (not vet suppression). Preserve
VARIANT24byte ABI/scalars, audio18byte packedprefix, HRESULT/release/lifetime,
formats/thresholds/captureguard/contracts. Tempnative-memory/fakeCOM tests only;
no actualaudio, Explorerwindow, phone, camera, scan orsettings. No newdependency.
Measure real domain cachedpeer/snapshot/copy and32slot admission at required
cardinalities; oversizedinjected projection !=installedresource support,50/100
requests !=active sessions. Report bounds/rejections/p50/p95/p99/allocs andown
Windows process counters via opt-in boundedharness. No newregistry/SDK/UI. Review
rawdiff/primaryGo+Microsoft ABI docs; run focused/security/fullWindowsGo+JS/vet/
checkptr/diff, samefixedEXEpaths only if needed. P7race/minGo/physical/fullgraph
metadata gates stay open; no install/commit/push. Exact rollback onlyowned hunks.

## Previous checkpoint - P6 complete; P7 entry audit IN_PROGRESS (12 December)

P6scopedsource/syntheticexit PASS/18slices, allchangespreserved. P7started read-only;
no production edits/newbuild/deps/hardware/Flutter. Entrybaseline rootbuild/p7-entry-
baseline captures3continuitybeforecopies/all1071startinghashes. Cached deps: main253
includesUI; resource90 has0otherprojectpkg/UI; MCP234 excludesUI.6cachedproduction
modules/licensehashes inventoried; completeallmodulegraph BLOCKEDoffline missing
metadata, usedclosurePASS. License/security NOTREVIEWED/NOTSCANNED, no download.
Report MILESTONE_27_P7_CORE_READINESS.md. P7notpassed/noP8UI orpublicSDK.

Exact next: individuallyreview6nativevetwarnings ABI/bounds/lifetime usingexisting
code/temp-native-memory fixtures (no realaudio), R01-R21 +R10hostcoupling/heldP2/
H:Rename disposition, puremulticardinality load/session/perf plan. Race BLOCKEDCGO0/
noCcompiler; actualGo1.23+pathNOTRUN, installed1.27. Prepareconsolidatedconcrete
compiler/minGo/metadata/hardware proposals before anyinstall ormajorarchitecture
change; continueindependentauthorizedaudit/tests. Source-ready !=hardware/release-
ready. P6finalGo28/JS603 +currentfixedEXEs/live0extrasource/exit0/closed evidence
alreadyrecorded; don'trepeatcompletedP6. HEADa77553c/indexempty, maintainerplanedit
preserved; no commit/push. CompleteP7gate beforeanalysing/building newdynamicUI.

## Previous checkpoint - P6 source/synthetic exit PASS (12 December)

P6's18scoped source/automated slices complete. Last writerfailure/Workspace and
explicitFind callback tails closed through existingHTTP ownership, no new registry.
RED falsecompleted shutdown retained thenGREEN;5newgroups/3repeats/1000callbacks,
fullWindowsGo28/192.625s, JS603/3.975s, review/gofmt/diff PASS. Three latest slices
added32Go groups total. Final fixed desktopAD634DF6...B1107483/MCP857066C7... unchanged;
0newEXEpaths; finalactual headless/2CLI/fourMCP/restart/revoke/exit0/closed/EOF PASS,
12commands+6savedreads0extra source requests. Allownedchildrenclosed. Previous17
build304.440s/31sample window +corrected5extra restart fixture scopedseparately;
initial harnessFAIL optionalemptyarray retained, not relabelled. Final18short30s
smoke usescurrenthash; changedoperationsarenothostedheadless. SingleP6report final
exitmatrix and rootbuild/p6-request-tail-baseline rollback/hashes/evidence.

NOT a full core/release/hardware readiness claim: sixunchanged nativevetwarnings
FAIL; race BLOCKEDCGO0/no compiler; minGo1.23+pathNOTRUN(installed1.27), physical/
normaldesktop/deployed/nativeconsole NOT RUN here. H: Rename concern remains open.
Flutter excluded by maintainer. P2Androidheld. Same-user authority !=appattestation;
legacyID/IP claims !=authentication; timeout !=nativeStop. Headless stilllinks
internal/ui composition/assets (R10), not completed package extraction. No source
reset, dependencies, SDK/newUI, realsettings, commit/push; HEADa77553c/indexempty,
maintainer execution-plan edit preserved.

Exact resume: begin P7 core-readiness read-only baseline/risk/dependency audit from
actual18-slice state; don't redo P6. Review each of6native vet warnings against
ABI/lifetime, gather supported compiler/race/minGo prerequisites without installs,
map R01-R21 +heldP2/R10coupling/H:Rename torequired acceptance, plan measured
10/100/1000device +100/1000/10000resource +10/50/100session scenarios. Continue
independent authorized checks; consolidate genuine compiler/dependency/hardware/
architecture intervention only with concrete reviewable proposals. No P7exit or
P8dynamicUI/publicSDK until required gate passes or explicit maintainer deferral.

## Previous checkpoint - P6 last request-tail ownership implementation (12 December)

Slice17 finalized PASS(10owned/1059preserved), P6IN_PROGRESS with2confirmed tails.
Fresh rootbuild/p6-request-tail-baseline captures workspace handler, extension
Find and4records beforeedits/allrepo hashes. Workspace explicitcheck uses child
requestctx; writererror cancels it then drains bounded update stream so actual
providers stay on existingHTTP owner. Keep NDJSON/snapshots/busy/selection behavior.
Find uses joined AfterFunc-close callback (Stopfalse !=completion), earlycancel
beforeinterface/socketwork, existingwindow/candidate/permissioncontract unchanged.
No new owner/globalregistry/network/protocol/hardwareactivation. RED actualHTTP
writererror withblockedfakephone thenGREEN; purefakeclose callbacks/prestop/repeat/
1000cycles; existingworkspace/discovery regressions/fullGo/JS/diff/fixedEXEproof.
Retain17's304s measured window and corrected5extra restart evidence scopedseparately
from finalbinary shortsmoke. NoFlutter/deps/realsettings/commit/push. FinishP6source
checklist onlyafterthese pass; P7nativevet6/race/minGo/physical/load/security gates
remain. Preserve allpriorP5/P6/maintainer plan; exactselectedhunkrollback only.

## Previous checkpoint - P6 integration PASS; two request tails next (12 December)

Slice17 source/synthetic/currentfixed-build gate PASS; P6 still IN_PROGRESS. Root
rollback now signals all siblings before8individual joins, and launcher notifies
configured root before local/tray cleanup. RED actual failed startup retained then
GREEN.7newgroups/3repeats,1000HTTPcycles/1000snapshots, fullGo28/203.074s, JS603/
3.846s, review/gofmt/diff PASS. Current desktop28F1FF80...83B88CC/MCP857066C7...,
0newEXEpaths.304.440s/31sample soak recorded; first harness tail FAIL on omitted
emptycapabilities; corrected34s+5extra restart/2CLI/4MCP/exit0/closed/EOF PASS,
0extra source requests. Allchildrenclosed. Sixunchanged nativevetFAIL, raceBLOCKED
CGO0/nocompiler; minGo1.23+pathNOTRUN; no install/Flutter/hardware/settings/commit.

Exact next: capture fresh request-tail baseline. Two small gaps found in final
18-boundary inventory: handleResourceCheck returns onEncode error while its two
providers can stillrun; keep draining bounded updates throughactualcompletion so
existingHTTP owner retainswork. Explicit ExtensionDiscovery.Find's AfterFunc Stop
false doesn'tjoinUDPclose callback; use privatejoined callbackhelper and reject
already-cancelledchecks beforeinterfacework; no new transport or scan policy.
Test failing writer+blocked fakephone throughactualHTTP (RED thenGREEN), existing
successNDJSON and busy/lateResult; fakeclosepending/prestop/repeat/cancel and1000
cycles, no physicalLAN. Preserve all17slices/maintainer plan. Finalaffected/fullGo
JS/diff/currentfixedbinary compatibility then P6sourceexitcheck.304s headless soak
on17 stays scoped; P7native/race/minGo/physical/dependency/load gates remain, no new
UI/publicSDK. SingleP6report, rootbuild/p6-final-integration-baseline rollback.

## Previous checkpoint - P6 final integration and root rollback ordering (12 December)

Slice16 finalized PASS with14ownedpaths/1052unrelatedfiles preserved. Fresh final
integration baseline captures main.go, launcher.go/shutdown.go and4records before
edits. Read-only root review found startup/error rollback can join a child before
cancelling root siblings: cancelRoot's original defer runs last. Launcher cleanup
also stopped only its host before returning to root. Small correction: shared
cancel-first root cleanup helper for8existing owners; configured root-stop signal
before launcher joins (no standalone exit fallback). Preserve order/budgets/exact
owners/contracts. Test RED on actual failed launcher startup with a blocked fake
legacy timer, then GREEN; combined HTTP/workflow/media/native root drain and1000
no-activation cycles. No real media, scan, legacy settings, newlistener/dependency.
Run relevant regression/Go/JS/diff, use same2fixedEXEs only for final headless
restart/two-client/300s idle soak and fourMCP contract. Document measured source gate
separately from P7 physical/vet/race/minGo/production limits. No Flutter/commit/push.

## Previous checkpoint - P6 local media/native cleanup PASS; final integration next (12 December)

Slices14(data),15(audio),16(media/native) finalized PASS. Existing localHTTPRun now
owns64bounded timer/notice/native jobs (NFC1), startup/finalizers and true cleanup.
R02 approval checks preserved; root shutdown silently invalidates authority. Timer
factory/Stop/callback and notices joined off state lock; failed legacy bind never
adopts old request and joins its real timer work. Ordinary notices use separate
exact-request/root context. Capacity failure closes before approval token/SDP.
NFC provider unchanged; gateway precedence/GET,8s503/localbusy/per-attempt result
preserved. Native timeout is pending, no forcedstop/UID cache. Rescan coalesced
handoff synchronous; scanner fixed Start+Release operator UI handoff/noWait/Kill.

PASS20newGo groups/3repeats,1000idlecycles, fullWindowsGo28/129.297s, JS603/3.324s,
self-review/gofmt/diff; six unchanged nativevet warnings FAIL, race BLOCKEDCGO0,
minimumGo/physical/normaldesktop/deployed NOT RUN. Independent final diff review
unavailable; root self-review completed. H: Rename remains open. Same2fixedoutputs
only desktopA210FF34...DCB5889/MCP857066C7...7201F7B,0newEXEpaths; actual headless/
2CLI/fourMCP/restart/revoke/exit0/closed/EOF PASS,12commands+6savedreads0extra source
requests; allownedchildrenclosed. No Flutter/dependency/realsettings/commit/push.
HEADa77553c/indexempty; maintainer execution-plan edit preserved. Exact rollback
and hashes rootbuild/p6-local-background-baseline/singleP6report;14ownedpaths.

Exact next: capture fresh final-integration baseline before edits. Inventory all
active root-owned provider/startup/cleanup paths and remaining manual/request/OS
handoffs. Add one combined injected-provider root startup/rollback/drain/no-implicit-
activation fixture, verify closed capture and unchanged fourMCP schemas, bounded
restart/two-client/idle soak using samefixedEXEs/synthetic profile/loopback only.
Do not duplicate completed slices or add features. Decide P6 scoped source gate
from actual execution-plan exit evidence; preserve P7 nativevet/race/minimumGo/
physical/dependency review gates and no newUI/publicSDK. Android remains held.

## Previous checkpoint - P6 local media/native background ownership implementation (12 December)

Slices14(data) and15(audio) finalized PASS. Fresh rootbuild/p6-local-background-baseline captured8beforecopies/all repository hashes before edits. Root owns per-localHTTPRun bounded background lifetime + HTTPcomposition + nativeNFC/scanner/rescan handler wiring/tests/docs. Delegated agent owns incoming_media.go/handlers and new private media lifetime helpers/tests; independent reviewer tests root task/native paths. No sixth listener/globalregistry/transport/auth protocol.

Pure bind before ingress, skip resourceMode. Retain real media expiry timers and notification callbacks; don't equate Timer.Stop(false) with completion. Request contexts derive root and state/owner/generation guards failclosed afterstop. Root cleanup silently cancels/closes approvals/no new notice packets; normal denial/expiry/Stop notice uses live captured owner context, not already-cancelled request context. State operations stay caller/HTTP/TCP-owned; reserved cleanup waits auth mutex off root shutdown caller, and notices/timers count in perHTTP background drain. Timer capacity failure mustfailclosed, not leave an unexpired approval. No waits/native factory/Stop underauth/life mutex; preserve allR02approval/peer/resource/scope/request checks and old fixture signatures.

LocalNFC job reservedbeforegoroutine, limit1 +existing PCSC TryLock/providerunchanged. Keepgateway precedence/localno fallback/8s503/callercancel; discardlateattemptdata while nativeRead/cleanup remainsowned, no forcedSCardCancel/noUIDcache. Fixedwiaacmgr scan is explicit operator OS handoff: Start+Release, noWaitgoroutine/Kill/scan-success claim; injectedtests only. Remove detachedrescan wrapper because actualcallback onlyqueuesinretainedDiscovery. FullGoJS/security/review/diff/fixedbuild checks aftersourcefreeze. No Flutter, realsettings/hardware/model, newdependency/EXEcopies/commit/push. P6 finalcombinedintegration/soak follows; P7/native/race/toolchain/hardware gates remain.

## Previous checkpoint - P6 audio workflow PASS; remaining media/native cleanup (12 December)

Data slice14 and audio slice15 are finalized PASS. localHTTPRun binds an exact audioReadinessWorkflow child after exclusive HTTP reservation/before listen, retains partial rollback, and skips it in resourceMode. Pure binding does no config/probe/enable/capture.64leases retain worker/config/probe/overflow/log callbacks; shutdown is independent of state mutex. Sessionowner/epoch plus expected-owner admission fence old capture/rebind/late stop. Saturated end/disable still cancels captured current probe; rejected preference change503doesnotclaimsuccess. Opt-in/3smetadata/onepending/old strong publication fence and detector/capture behavior preserved.

PASS25newGo+6oldworkflow groups/3repeats2.717s,1000mockidlecycles, fullWindowsGo28/113.081s, JS603/3.290s, independentreviews/gofmt/diff. CapacityRED retainedthenGREEN andABAguard. Fullvet FAILsixverifiedunchangednativewarnings; race BLOCKEDCGO0/nocompiler, minimumGo/physical/normaldesktop/deployed NOT RUN. Current fixed desktopD610AF48...A7FE2B01/MCP857066C7...7201F7B,0newEXEpaths; actual headless/twoCLI/fourMCP/restart/revoke/exit0/closed/EOF PASS,12commands+6savedreads0extraadapterrequests. Allownedchildrenclosed. Flutter excluded, original H: Rename concern remains; no commit/push; HEADa77553c and maintainer-plan typo unchanged.

Exact next: capture NEW media/native baseline before edits. Reuse existing localHTTPRun for bounded background admission/drain (no sixth listener/globalregistry), bind pure owner state before ingress. incomingMedia request contexts must derive root, lease timers/nativeStop callbacks/notifications retained through truecompletion. Root stop silently invalidates/cancels approvals and suppresses new notices; normal deny/expiry/Stop still uses captured owner/notice ctx (not already-cancelled request ctx). Never join timer callback under auth/state mutex; failclosed on stopped/root-scope mismatch and timer-capacity failure; legacy fixture signatures preserved. Next native NFC: reserve single native job before goroutine; keep actualReadLocalNFCTag/TryLock, gateway precedence,8s503/caller cancel/discardlateUID and honestpending/noSCardCancel. MCP/cache makesnonewread. Rescan alreadyqueuesinto retaineddiscovery: remove untrackedgo wrapper. Scanner fixedwiaacmgr.exe is explicit external UI handoff: prefer Start+Process.Release; no Kill/wait-for-operator or scan-success claim; testsmockonly. Same-user authority is not app attestation, old peer claims notcrypto. Read read-only network plan in data baseline/messages. P6 finalcombinedstartup/shutdown/soak remains after these owners; P7 gates/no newUI/publicSDK unchanged.

## Previous checkpoint - P6 audio workflow root ownership implementation (12 December)

Data slice14 finalized PASS with43focusedGo/fullGo28/JS603/currentfixed headless+fourMCP evidence. Fresh rootbuild/p6-audio-workflow-baseline captures7beforecopies (server.go reserved before possible busy-response wiring; left unchanged)/all current hashes before edits. Bind existing audioReadinessWorkflow as exact localHTTPRun child after exclusive HTTP reservation/before listen; resourceMode skips it and five-listener cap remains. Pure binding reads no config, probes no Ollama, enables nothing and starts no capture. Root owns HTTP composition/tests/docs; delegated agent owns workflow.go plus new runtime helper, independent agent new tests after API ready.

Separate root cancellation/admission from w.mu so Shutdown(ctx) stays bounded during blocked config/probe/emit, retaining one worker, one pending event and admitted overflow emitters. Keep existing session epoch, sequence dedup, opt-in/disable/endSession publication rules, thresholds and3s probe budget. Root stop silently cancels/discards future work and waits actualcleanup, no new log decision/state reset/mediaStop. Busy/failed start never adopts another owner; no native/provider call under life mutex, no Add/Wait race. Test pure/invalid/busy starts, blocked work/emits/queued events, panicfault/reentry, rollback/headlesszero work and1000cycles through fakecapture/HTTP only. No Flutter, hardware/model, newdependency, newEXEcopies, commit/push. Next incomingMedia/NFC/rescan/scanner lifecycle; P6/P7 incomplete.

## Previous checkpoint - P6 outgoing data slice PASS; audio workflow next (12 December)

The same transferRun now retains chat/file/folder/archive/ACK/progress/native cleanup, with caller-aware discovery confirmation and UI contexts. Local admission/cancellation and post-write uncertainty use500/no automatic WAN resend. A valid required receiverACK remains delivery evidence even if later cleanup fails; no exactly-once claim. Browser lost-response/AbortError is Delivery uncertain and not queued again. Decimal10GB/metadata/names/optionalACK60s preserved; ACK read bounded to1MiB and writes use existing15s idle cap. No new protocol, permissions, transport or registry.

PASS43newGo groups/three repeats12.715s, fullWindowsGo28/128.810s, JS603/3.368s, affectedvet/gofmt/diff/independentreviews; existingtests unchanged. Current fixed desktop4FA4E783...D54DB91D/MCP857066C7...7201F7B,0newEXEpaths; actual headless/twoCLI/fourMCP/restart/revoke/exit0/closed/EOF PASS,12commands+6savedreads0extraadapterrequests,2explicitSIMULATED readings. Allownedchildrenclosed. Fullvet previous6nativewarnings FAIL, race BLOCKED/no compiler, minimumGo/hardware/normaldesktop/deployed NOT RUN; H: Rename remainsopen. Flutter excluded; no commit/push. Source/report/rollback evidence rootbuild/p6-outgoing-data-baseline:10beforecopies+8new/18owned,1038unrelated files preserved. Original maintainer-plan typo remains byte-preserved and unstaged; HEADa77553c.

Exact next: capture NEW audio-workflow baseline before any edit. Reuse audioReadinessWorkflow as an exact child of existing localHTTPRun after exclusive HTTP reservation and before listening. Skip resourceMode; five-listener cap stays. Bind pure state/no config/probe/enable/capture. Separate cancel/admission lock from state mutex so Shutdown(ctx) remains bounded even when an admitted config/probe/emit holds state/native work. Retain one worker, one pending event, dedup/sessionepoch and actual overflow emitters; rootcancel silently fences/discards later work and joins true completion, no new decision/reset/mediaStop. Existing stronger disable/endSession publication behavior and thresholds preserved. Read ignored ui-next-audio-review.json for exactpaths/tests. Then incomingMedia timer/normalnotification vsroot-silent cleanup, localNFC8s timeout withretainednative worker/busy guard, remove detached rescan wrapper, explicit scanner Start/Release handoff/noKill. Audio capture itself is request/COM owned; no second capture. P6/P7 still incomplete; no dynamicUI/publicSDK.

## Previous checkpoint - P6 outgoing data cancellation implementation (12 December)

Resumed at HEAD a77553c on develop; only pre-existing dirty path was the maintainer execution-plan whitespace typo, preserved. Fresh root build/p6-outgoing-data-baseline captured ten before-copies/all repository hashes before production edits. Extend the same outgoing transport lease to text/file/folder/archive/ACK and caller-aware peer confirmation; no second owner or registry. Preserve decimal10GB, selected recipient, metadata, optional ACK/60s/correlation, folder namespace/finalization, progress, old facades and ordinary error semantics.

Actual cancellation, non-admission and uncertain post-write delivery must not enter Queued/502 automatic WAN fallback. Preserve valid receiver ACK as delivery evidence separately from later cleanup failure. UI stores before send and retains final-save ownership; actual browser POST rejection/500 must block auto retry. Retain native read/write/ZIP/file/socket Close and progress callbacks through actual completion; timeout remains pending. Capture contexts/config consistently and keep native work off locks; no new permissions/protocol/dependencies or physical activation.

Root owns transfer client/common lease/new data engine and tests; delegated network presence context, UI caller/history/browser handling, and new archive context helpers/tests are disjoint. Verify with temp files/fake readers/transports/ACKs and existing regressions, then affected/full Windows Go, JS, vet, diff and current fixed binary proof if justified. No Flutter, real settings, new EXE copies, commit or push. P6 remains IN_PROGRESS; audio workflow/media lease/native NFC and final phase closure follow this slice.

**End-of-day checkpoint - 11 December 2026:** The maintainer requested a GitHub checkpoint on `develop` and continuation the next day. P6 remains IN_PROGRESS after slice13. Resume with outgoing chat/file/folder cancellation and honest delivery uncertainty, then the remaining audio/media/native cleanup described below. Existing completed tests and limitations remain recorded. The unrelated local whitespace edit in the maintainer execution plan is preserved outside this commit.

## Previous checkpoint - P6 outgoing controls PASS; phase IN_PROGRESS

Calling slice12 and outgoing-control slice13 are complete at their scoped source/test gates. Existing transferRun now owns admitted WebRTC/CCTV/reaction/typing operations through actual config, dial, write, cancellation-hook and native Close completion. There are 64 outgoing slots separate from 64 incoming connections; async typing is reserved before goroutine launch and survives normal request completion under root lifetime. No new transport or registry. WebRTC 4s and control dial 3s preserved; reaction/typing writes now use the existing 15s transfer write bound. Pending cleanup remains pending; unknown Close fault blocks restart. Ordinary routes, payloads, approval/dispatch fences and four MCP contracts remain.

PASS 13 new groups/three repeats (13.882s), 1,000 mock-listener cycles, full Windows Go28 (169.945s), JS601 (3.892s harness), affected vet/gofmt/review/diff. Full vet FAIL: six verified unchanged native warnings; race BLOCKED: CGO0/no compiler; minimum Go NOT RUN. Current fixed desktop 51EC5842...A6786F4/MCP unchanged EF560EA0...C12BC5; zero new EXE paths. Actual headless/two CLI clients/four MCP/restart/revoke/graceful exit0/closed/EOF PASS. Twelve commands + six saved reads add zero adapter requests; two explicit simulated observations. All owned children closed; no normal desktop, physical media, Flutter, dependency, real settings, commit or push. Prior H: Rename issue is unresolved.

Root build/p6-outgoing-controls-baseline has eight before-copies + three new files/eleven owned paths, 1,037 unrelated files preserved, source freeze/review/failure logs, final binary hashes/live evidence and isolated rollback. Exact resume: capture a NEW baseline before extending outgoing_controls.go into the same outgoing-send owner for chat/file/folder/archive/ACK. Existing SendTextMessage and code from SendFile onward were deliberately unchanged; preserve 10GB framing, exact recipient/ACK/history rules. Propagate caller context into ConfirmTransferPeer. A cancelled or uncertain delivery must not become Queued/502 and automatic WAN fallback; inspect persistChatSend/sendChatAttachment/forward and app.js deliveryUncertain before editing. Keep ordinary non-cancellation error behavior compatible; no automatic retry or new quota/auth policy. Then retain audioReadinessWorkflow worker, incomingMedia AfterFunc lease/notifications and local NFC native work beyond HTTP timeout; disposition explicit scanner/rescan wrappers without starting hardware. Read preceding calling baseline/next-owner-disposition.json plus WAN-worker next-outgoing-audit.json. P6/P7 remain incomplete; no dynamic UI/public SDK gate waiver.

## Previous checkpoint - P6 outgoing control ownership implementation plan

Calling slice12 finalized PASS; root build/p6-calling-baseline has exact13owned hashes/rollback and25focused/fullGo28/JS601/currentfixedheadless+fourMCP evidence. Fresh rootbuild/p6-outgoing-controls-baseline captures8beforecopies/all current hashes before any next edit.

Next narrow implementation: reuse the actual TransferServer/transferRun as the sole transport lifetime owner for outgoing WebRTC/CCTV/reaction/typing controls. Retain admitted operations in existing run.wg;64nonqueued outgoing slots independently from incoming64, no second root registry/listener. Explicit runtime bind latches managed mode/failclosed; legacy unbound facades preserved but a pending legacy control blocks managed replacement. No root/state lock over config/dial/write/nativeClose/callback/wait; minroot/callerdeadline, stop-or-join actual cancellationClose, partialdialhandle retained, static fault on uncertainClose. Preserve WebRTC4s budget/existing controlwire and publicroutes/UI responses. Context wrappers in realHTTP; retain asynchronous typing BEFORE launching worker so shutdown cannot miss it, preserve immediate200 and silentbest-effort behavior. No auto retry/read/capture/permission/protocol/auth/dependency changes.

Keep chat/file/folder sendJSONHeaderOnly/ACK/archive paths unchanged in this slice to avoid conflating cancellation with Queued/502 automaticWANfallback. Their delivery-uncertainty-aware context work follows, using previous audit. Later retain audio workflow, incomingMedia lease callback and native NFC beyond HTTPtimeout; classify scanner/rescan wrappers. Tests use local TransferServer/fakeidentity/dial/net.Pipe/nativeClose only, no real peers/settings/media. New source+test paths must be added to ownership; fullWindowsGo/JS/review/diff and samefixedbuild only when justified. P6/P7 remain IN_PROGRESS; Flutter excluded, no newUI/publicSDK/commit/push.

## Previous checkpoint - P6 calling slice PASS; phase IN_PROGRESS

CallState root owner binds before incoming TCP. Actual45s timers/control sends/callbacks/native cleanup retained;64ordinary slots/max65transient timer handoff. Stable private epoch across acceptance; same-IP/same-clock old completions fenced. Active UI+transfer propagate caller ctx. Root Stop sends no EndCall/reset/cleanup packet or media action. Native pending remains pending; Close fault terminal. Wire/P4/MCP contracts preserved; local epoch is not authenticated identity or a remote wire session ID.

PASS25focusedgroups/3repeats18.292s (10independent),1000idlecycles, fullWindowsGo28/172.797s, JS601/4.145s, affectedvet/gofmt/review/diff; cancelled dispatch/late callback fixes retain first failure logs. Fixed2builds/0newEXEpaths; desktopFFC79D6C...33582C/MCP unchangedEF560EA0...C12BC5. Actual headless2CLIclients/fourMCP/restart/revoke/exit0/closed/EOF PASS;12commands+6savedreads0extraadapterrequests,2explicitSIMULATED22.5degC.30sidle16.39-16.42MB/172-173handles/9-10threads/unchanged sampledCPU; allownedchildrenclosed. No defaultdesktop/physicalcall/hardware/Flutter/deps/realsettings/commit/push. Fullvet previous6nativewarnings FAIL, race BLOCKED, minGo NOT RUN; H: Rename issue remains open.

Rootbuild/p6-calling-baseline:8beforecopies+5new/13owned,1032unrelated files preserved. Sourcefreeze, review, tests, binaries, live evidence, isolated rollback patch and next-owner-disposition.json. Exact resume: capture NEW baseline before outgoing changes; retain actual outgoing transport/nativeClose/ZIP/progress under root+caller contexts and ConfirmTransferPeer caller ctx. HTTP already retains synchronous stacks; detached typing still needs owner. Cancellation after any bytes/uncertain ACK must not become Queued/502 and automatic WAN retry: preserve existing history/recipient/500deliveryUncertain behavior. Then retain audio workflow worker, incomingMedia lease callback/notifications and native NFC request beyond HTTP timeout; disposition explicit scanner/rescan wrappers. Dormant MainWindow is not active startup. No broad protocol/auth/storage policy changes. P6/P7 incomplete; no dynamic UI/public SDK gate waiver.

## Previous checkpoint - P6 calling timer/control ownership implementation plan

Fresh root build/p6-calling-baseline captures8beforecopies/all current hashes. Collaborating calling agent owns internal/calling/signaling.go and new private runtime/transport files; root owns main/transfer/UI ctx wiring and independent tests/docs. Bind GetCall.StartContext(rootCtx) BEFORE incoming transfer candispatch. Actual45s incoming/outgoing invitation timers and active control sends are retained under exact root/session observation. Context dial/write/ACK/connClose cleanup owned, Stop/cancel/timerStop actual join or honestpending. No state/lifetime mutex over nativefactory/send/callback/close/wait, no WG Add/Wait race; callback reentry and same-IP/same-clock later session mustnotinheritoldtimeout. Preserve P4private send-injection signatures/unboundzero-value facades/wire fields/userAnswerDeclineEnd behavior and existing UI formats. Root shutdown cancels and joins only: no EndCall/reset/OnStateChange or cleanup packet/media activation. Caller cancellation mustnot mutate a replacement session.

Use injected timerfactory/clock/send/netdial without real call/mic/camera/hardware. Test45s semantics, timeout cancellation before/aftercallbackadmission, accepted/ended sessiontimercleanup, lateanswer/ACK, blockedfactory/Stop/Close/send/callback, busy/cancelledstart0overwrite, exactsession/ref, boundedcapacity and1000cycles. Root reviews agentproduction; independent reviewer tests/rootwiring. Calling audit previousbuild/next-calls-audit.json; outgoing next-outgoing-audit.json afterward. Preserve all WAN/P5/P6/maintainer source, noFlutter/deps/UI redesign/SDK/realsettings/commit/push; onlyfixedtestEXEs forfinaljustifiedlivecheck. P6/P7 remainIN_PROGRESS untilremainingproviders/gates disposed.

## Previous checkpoint - P6 explicit WAN operations slice PASS; phase IN_PROGRESS

12UIhandlers forward r.Context to retained synchronous WAN operations.16slots/noqueue, root/optionalchild/caller bridges joinedbefore release; native HTTP/body/save staysowned. OFF operation fencesnewStart. OnlyGenerate/Claim/Direct implicitON; Cancel/Respond/Remove/sessions remainOFFsafe. Capturedclient/deviceID/display/trustRevision, per-phasecaps/45spoll unchanged, cancellable waits/conditionaltrust/late responsefences; no cleanup-on-cancel or remote rollback. ManualAddTrusted/localnativepreference policy independent. Conservativeglobaltrustrevision may reject parallelpair afteranotherlocaltrustedit; no autoretry/durable-revocation claim.

Review fixes: constructorcleanup beforeWithCancel, incompleteInit blocks publicStart/internalinitstillworks, contextcallerstartup0laternetwork/nativecommittedONretained, healthpostwaitctx recheck/busyskip, typed actualcancellation vsordinaryphaseDeadline. Confirmed startup refusal must keepErrPreference ahead ofpendingreservation withoutstateI/O/retry; initial unchangedlegacy regression retained/fixed. Root independently reviewed pairing extraction.

PASS18newgroups/3repeats3.001s, affected4Go33.587s, fullWindowsGo28/197.417s, JS601/2.427s, affectedvet/gofmt/diff/reviews/currentfixedbinary compatibility. Fullvet FAILsame6nativewarnings/race BLOCKED/minimumGo/defaultdesktop/realWAN/hardware/deployed NOT RUN; H: nativeRename concernopen. Flutter excluded. No existingtestsweakened.

Final desktopAB524A76...3E766C/MCP unchanged EF560EA0...C12BC5, same2existingoutputs/0newEXEpaths. Actual headless2CLIclients/fourMCP/restart/revoke/shutdownexit0/closed/EOF PASS;12commands+6savedreads0extraadapterrequests,2explicitSIMULATEDreadings,30sidle16.41-16.43MB/210-211handles/10threads/unchangedsampledCPU. Allownedchildrenclosed. Rootbuild/p6-wan-operations-baseline:7beforecopies+7new/14owned,1026unrelated startingfiles preserved; exacthashes/review/sourcepatch/rollback in sameP6report. No deps/newUI/SDK/Android/realsettings/commit/push.

**Exact resume:** retained calling timers/control sends is next; read build/p6-wan-workers-baseline/next-calls-audit.json and signaling.go/P4tests/active UI+transfercallers; capturefreshbaseline first. Bind actualCallState before transfer.StartOwnedContext (currently GetCall occurslater); preserve unboundzero-value facades/sessionReference/payload/45s deadline. Own timerStop-or-callbackjoin and contextdial/write/ACK/Close, no new EndCall/reset/callback/cleanup packet on rootStop. Reentrantsends/callbacks off state/lifetime locks, actualpendingnative owns slot. Then outgoing clients/typing/discoverycallercontext/ZIP and activeHTTP/nativecallers from next-outgoing-audit.json: prevent ambiguous cancelled delivery becoming Queued/502 and automaticWANresend; preserve recipient/ACK/historyuncertainty/10GB. DormantMainWindow sends not active startup. Manual native prefs/AddTrusted staycaller/HTTP-owned, not detachednewworkers. Do not claim P6/P7 complete until full lifecycle disposition; no newUI/publicSDK or hardwareclaim. Flutter excluded, fixed outputs only for justified live proof.

## Previous checkpoint - P6 explicit WAN operation ownership implementation plan

Fresh root build/p6-wan-operations-baseline captures7beforecopies/all prior hashes. Root owns wan_operations.go admission/helpers, contextual session APIs, source extraction and UI r.Context wiring/tests; collaborating agent owns NEW wan_pairing.go context APIs only. Preserve Generate/Claim/Direct implicitStart and savedOFF Cancel/Respond/Remove/session operations; public manual AddTrustedDevice policy remains independent. Use bounded16 synchronous operations/nonqueued admission, captured client/deviceID/name/avatar and optional child; root+caller+child cancellation bridges are short and joined before releasing ownership. Preserve per-phase8/10/6/5/4s caps and45s nominal polls, cancelable timer not detached phase worker. Root joins admitted calls/native saves, child Stop joins its calls; pendingOFF operations fence a successorStart. New errors before I/O for saturation/rootclosed/current conflict, legacyBackground facades keep ordinary shapes/payloads/log/privacy/truststorage semantics. No new auth/grant schema/automatic network/settings/hardware.

Conditional pair-result trust commit checks root/caller/run +captured trustRevision under ws.mu, incrementsrevision and retains one RAM-firstsave; pending/code mutations also conditional. No remote rollback/delete-on-cancel, durable revocation/native-stop claim. Synchronous Start is still native: contextual startup checks caller before/after existing save/identity without binding long-lived child to a short UI context. Ordinary HTTP bodies/status/storagehealth headers preserved; canceled handlers must not enter health getter/late success JSON. Mock backend/clock/store and ephemeral loopback only; preserve all existing legacytests. FullGo/JS/security/affectedvet/gofmt/diff/currentfixedbinary compatibility aftersourcefreeze; noFlutter/deps/newUI/SDK/commit/push. P6 stillneeds calling timers/control/outgoing/manual owners, separate ignored read-only audits in preceding baseline.

## Previous checkpoint - P6 retained WAN workers slice PASS; phase IN_PROGRESS

Desktop main binds InitContext(rootCtx)/exact Runtime even savedOFF; retained child owns4workers/one coalesced mode slot/startup/helper admission and actual native/ticker/body/cleanup completion. Root Shutdown2s cancels without first waiting for state locks; old/pending/fault child cannot be replaced. Stop durableOFF vs runtime-only shutdown/legacy facades preserved. Captured client/deviceID,6/5/6/5s budgets, copied staging and exact run/context publication; trust fallback HTTP no longer holds ws.mu.5s cleanup budget begins before drain/presence serialization; local drain is not remote-offline confirmation. Native init/save/Close ignoring cancellation stays pending.

Review fixed cleanup panic containment, post-identity cancellation, action fault admission before blocked Stop and invalid bind failclosed latch. Existing tests caught ErrPreference being masked by pending reservation; corrected without retry/testweakening. Valid RED reproduced old staged poll undoing local trust removal in trusted-map/fallback phases; private process-local trustRevision fences beforeGET/localcopy/commit, bothGREEN. No auth/grant/schema/durable-revocation change; genuinely later backend reimport remains documented existing policy.

PASS17newgroups/3repeats3.610s,1000savedOFFcycles (notliveWANsessions), actual managed ephemeral-loopback HTTP, independent review, final fullWindowsGo28/104.673s, JS601/2.913s, affectedvet/gofmt/diff. Retain first affected failures, one counter-fixture failure, RED and interim pre-fix fullGo separately. Fullvet FAILsame6nativewarnings; race BLOCKEDCGO0/no compiler; minimumGo/realWAN/two-machine/defaultdesktop/hardware/deployed NOT RUN, Flutter excluded. Prior H: native Rename concern remains.

Currentsame2fixedbuilds desktop68CCAC30...16BE5E/MCP unchanged EF560EA0...C12BC5;0newEXEpaths. Actual headless/twoCLIclients/4MCP/restart/revoke/shutdownexit0/closed/EOF PASS;12commands+6savedreads add0requests,2explicit simulated observations;30s idle16.04-16.06MB/175-176handles/8-9threads/unchanged sampledCPU. Allownedchildrenclosed. Root build/p6-wan-workers-baseline:6beforecopies+4new/10owned,1021unrelated starting files preserved, exact hashes/review/rollback in same P6 report. No deps/newUI/SDK/Android/realsettings/commit/push.

**Exact resume:** next explicit WAN operations, see build/p6-wan-workers-baseline/next-explicit-wan-audit.json/current wan_service.go and UI callers2277+. Capture fresh baseline before changes. Generate/Claim/Direct alone implicitlyStart (preserve durableON/errorprecedence); Cancel/Respond/Remove and session calls can work savedOFF, so do NOT require a live child or autoenable them. Add bounded synchronous root-operation admission with optional capturedchild/client/deviceID/trustRevision +callerctx; direct operation must remain retained through realHTTP/body/native save. Root and caller cancellation, child Stop when applicable, cancellable polling timers, fences before each outbound/conditional trust publication; block a successor transition while earlier OFF operation is pending. Add contextual facades from UI r.Context, legacy Background wrappers; preserve payloads/ordinary errors/redaction/oneRAM-first trust save and independent public AddTrustedDevice(void). Current worker-only admitWorker does not cover managedOFF calls. No broad auth/endpoint/grant rewrite, new deps, settings migration or realFirebase. Legacy manual preference APIs can still block on native store and explicit pairing/signaling/remove Background jobs are OPEN; do not claim all WAN publishers drained. Then retained call timers/control/outgoing transfers/remaining manual callers. P6/P7 not complete; no UI/SDK gate waiver. Flutter excluded; reuse fixed outputs only for justified live proof.

## Previous checkpoint - P6 retained WAN workers implementation plan

Fresh root build/p6-wan-workers-baseline captures6beforecopies/all prior P5/P6/maintainer hashes. Root owns InitContext/root handle and child enable-run coordinator/StartStop/main; collaborating agent owns new wan_workers.go extraction only. Pure private client/tick/identity seams, no dependencies/new auth/storage schema/UI/SDK. Separate lifecycle admission lock from ws.mu; cancel cannot wait for backend/native save under data locks. Retain partial sync init, startup reservation,4workers/coalesced mode refresh, callback/ticker cleanup and old offline cleanup until actual return. Managed root savedOFF stays network-inert but binds lifetime; Start cannot resurrect after root stop or replace pending prior run. ExplicitStop persistsOFF evenidle; runtime shutdown neverwritesOFF. Old facades retained; raw nil-run worker helpers only unmanaged fixture/model path, nevermanagedbypass. Same endpoint validation/payloads/intervals/leases/trustpolicy.

Worker requests derive6/5/6/5s budgets from captured run and client/deviceID. Exact run+ctx publication guard; stage trust fallback HTTP off ws.mu before copied cache commit/save. Already admitted native save stays pending, no rollback claim. Stop-budget5s starts at cancellation before presence serialization; no offline cleanup may affect successor. Root2s join honestpending. Explicit pairing/signaling/background caller ownership remains a separate next slice; do not claim all WAN operations drained or durable revocation. Fakebackend/ticks/store/localfixture only, no realFirebase/defaultdesktop/LAN scan. Test cancellation/busy/oldhandles/partialinit/blockedclose/save/cleanup/modecoalescing/latecache/trust and existingprefs/log/privacy regressions. Preserve previous fullGo28/JS601; run affected and full when sourcefrozen. Flutter excluded, no commit/push, existing fixedEXEpaths only when live proof warrants.

## Previous checkpoint - P6 retained IoT workers slice PASS; phase IN_PROGRESS

Manager1s/Automation5s now use root-context constructors and retained serial worker/ticker/action/callback cleanup. Root retains partial handles before gates; Shutdown2s/root, Close1s idempotent/static pending. Synchronous initialization stays honestly uninterruptible. Schedule per-row/post-lock/pre-ON admission stops later actions; admitted Background5s command/result save retained. Stop sends no OFF/control, deletes no plans or retriesON. KnownOFF/precommit/endpoint/lateON/OFF10s recovery preserved. Provider panic unlocks, marks uncertainON failed/static error before existing save and retains worker fault; no exactly-once persistence/crash promise. Manual operations/AddSchedule/callback-under-lock remain separate.

PASS16newgroups/threefocusedrepeats incl1000cycles, independent review, fullWindowsGo28/118.215s, finalfocused after test-only cleanup additions4.953s, affectedvet/gofmt/diff. Initial fixture time DeepEqual failure corrected to loaded JSON snapshot; failure retained. Review fixed relay panic lock/root preWAN cancellation/testfake restore only afteractualdrain. PreviousJS601 unchanged/PASS. Fullvet6nativewarnings FAIL/race BLOCKED/minimumGo/defaultdesktop/hardware/deployed NOT RUN; H: Rename concern stays open. Flutter excluded.

Final current same2fixedbuilds desktopDD51CD52...8DE621,MCP EF560EA0...C12BC5; 0newEXEpaths. Actual same-PC headless/twoCLIclients/fourMCP/restart/revoke/shutdownexit0/closed/EOF PASS;12commands+6savedreads add0requests,2explicit SIMULATED22.5degC reads;30s idle16.34-16.36MB/181-182handles/10threads/unchanged sampledCPU. All ownedchildrenclosed; no legacy scheduler/source activation. Evidence root build/p6-iot-workers-baseline:8beforecopies+4new/12owned,1015unrelated starting files preserved, exact hashes/review/rollback in same single P6 report. No deps/newUI/SDK/Android/Flutter/realsettings/commit/push.

**Exact resume:** WAN retained lifetime is next. Read build/p6-iot-workers-baseline/next-wan-audit.json plus wan_service.go/FirebaseClient/tests and current public Stop vs Shutdown/Init consumers. Capture a fresh baseline before edits. Root-bound service lifetime must prevent later Init/Start/explicit operations after root stop while preserving explicit Stop persistence vs runtime-only shutdown. One retained per-enable run/admission/cancellation hook owns4loops, mode heartbeat and explicit backend jobs; exact generation checks before cache/trust/save. Move HTTP fallback outside ws.mu (current syncTrustedDevices holds it across backend calls), retain store/publication honestly. Cancel all ingress before joining; cleanupPresence's lock wait must fit caller budget, old offline cleanup must not affect successor. No new auth/grants/endpoint validation/deps/migration. Use injected backend/ticks/store/localfixtures only; do not contact actual Firebase or default-launch desktop/subnet scan. Follow WAN tests' legacy helpers without weakening them. Remaining call timers/control sends/outgoing transfers/manual Background owners after WAN; P6/P7 not complete, no UI/SDK waiver. Reuse fixed test outputs only when live proof warrants it.

## Previous checkpoint - P6 retained IoT workers implementation plan

Fresh baseline root build/p6-iot-workers-baseline captures8beforecopies/all current hashes. Own the manager1s/automation5s workers and actual ticker/action/callback cleanup under root contexts, idempotent bounded Shutdown; keep Background constructors/Close facades. Managed constructors check cancellation before/after existing synchronous initialization; do not claim interruptible native store initialization. Retain pending initialization/action/save/HTTP/Close honestly. Main installs exact cleanup handles before cancellation/error gates and later startup.

Root owns schedule.go context-aware per-row/post-lock/pre-ON admission and main wiring, plus fake lifecycle/knownOFF tests. Collaborating agent owns manager.go/automation.go plus new private periodic runtime. Existing public RunRelaySchedules remains Background facade; active hardware HTTP keeps its existing Background/5s policy. Cancel stops subsequent worker actions/ticks; current admitted result persists before join. No forcedOFF/CancelRelaySchedule/delete/retryON, endpoints/ON+OFF precommit/knownOFF/lateONskip/OFFretry unchanged. No change to manual UI operation lifecycle or callback lock policy in this slice. Fake probes/loaders/clocks/actions/transport/store only, no hardware. Preserve all prior P5/P6 source/contracts/docs, no Flutter/deps/newUI/SDK/commit/push. Check cancelled/nil start0work, repeatedstop/queuedticks, partialnative startup, slow action/save/ticker cleanup, bothlocks/cancel and stopped/restarted knownOFF. Review independently and run affected regressions; reuse fixed outputs only for justified live verification.

## Previous checkpoint - P6 shared-AI cancellation slice PASS; phase IN_PROGRESS

Shared TCP request's existing caller context now reaches all4provider HTTP paths/Gemini fallbacks. One cfg snapshot for cloudstream, no detached worker. New internal Generate*Context APIs; legacy Background facade/provider defaults/client budgets/demo/Offline behavior preserved. Cancellation suppresses late answer/state/emit/count and survives protected-error redaction; shared leaves MyAI unchanged. Existing SharedAccess/before-token revoke remains. Ignored native/transport cancellation stays pending through real body cleanup.

PASS11newgroups/threefocusedrepeats incl actual TCP/default AI dispatch,7affectedGo37.096s, affectedvet/review/gofmt/diff. Last fullGo28/JS601 passed immediately before this slice; unchanged JS/other-source preserved, no claim of another fullrun. Final same2fixedbuilds (desktop8035BFCC...A780A3,MCP EF560EA0...C12BC5) and actual headless/twoCLIclients/4MCP/restart/revoke/exit0/closed/EOF PASS;12commands+6saved reads add0requests,2explicit simulated22.5degC observations. Allownedchildrenclosed. Review corrected failure-path fake cleanup; no real cloud/model/hardware/Flutter/newdeps/EXEpaths/commit/push. Sixnativevetwarnings/race/minGo/defaultdesktop/H: Rename/hardware/deployed limits remain.

Evidence root build/p6-ai-context-baseline:6beforecopies+2new/8owned,1015unrelated starting files preserved, exact hashes/review/rollback in same P6 phase report. Earlier diagnostics/discovery/transfer/headless/P5/maintainer source preserved.

**Exact resume:** read actual IoT Manager/Automation/New/Close/RunRelaySchedules and current knownOFF tests, capture fresh baseline, implement retained context-owned periodic workers without changing command policy or creating cleanup hardware actions. Then WAN runtime/admitted explicit operations/offline presence, call timers/control sends, outgoing sends and remaining manual Background call sites. P6/P7 not complete; no dynamicUI/publicSDK gate waiver. Use fake clock/relay/store for tests; hold any genuinely new hardware/compatibility/security decision. Builds only existing fixed paths for a justified live check; no Flutter.

## Previous checkpoint - P6 shared AI context propagation implementation plan

Capture six beforecopies/current maintainer hashes in root build/p6-ai-context-baseline before editing. Propagate the existing retained shared-stream caller context through all provider HTTP and Gemini fallback, no detached provider goroutine. Legacy local/shared GenerateResponse/query helper names keep Background compatibility, existing30s client/5min streaming budget/provider payloads/defaults/error text. Add context variants and a consistent cfg helper so non-Ollama stream validates and executes the same snapshot. Check caller cancellation before fallback, answer acceptance/emission/state/count; retain errors.Is through static protected credential redaction without exposing keys/body. Distinguish actual caller ctx.Err from old client-timeout/offline behavior. Preserve SharedAccess/peer authorization/transfer frame/session/credentials/MCP/adapters. Do not adopt real network/model, add quotas/redirect rules/deps or edit call timers here.

Root owns synthetic context_lifecycle_test.go; collaborating agent owns service.go/stream.go implementation, root independently reviews/tests. Focused fake transport covers all providers/pre-cancel/inflight headers/body/late valid response, Gemini fallback/deadline, protected secrets, shared-vs-MyAI state and uncooperative native transport pending. Then affected Go/security/JS and diff; repeat broader checks only for new failures/concerns. Last diagnostics fullGo28/JS601/current fixed binaries passed; rebuild same paths only for new justified live proof. Flutter excluded, no commit/push. P6 still requires WAN/IoT/call/outgoing owners and P7/native gates.

## Previous checkpoint - P6 diagnostic-refresh slice PASS; phase IN_PROGRESS

Router20s/hardware30s now share a consumed internal serial poll cache. Pure lazy startup, synchronous first/cached later reads, captured-run publication, no I/O under state locks, retained native/ticker cleanup and exact handles. Managed stopped getters cannot resurrect; pending native return blocks replacement; static panic fault retains prior observation. Desktop root binds after config/control and before getters; headless skips both. Partial-start/final cancellation retained and reverse group cleanup has one2s budget. Existing shapes/Manager.support/default diagnostic interpretation/explicit PnP path unchanged; R13 defaults remain unverified.

PASS17newgroups/three focused repeats (1000synthetic cycles each), independent review and corrected nil/final-start cancellation findings, fullWindowsGo28/125.918s, JS601/3.190s, affectedvet/gofmt/diff. Fullvet FAILsame6nativewarnings; race BLOCKED; minimumGo/hardware/default desktop/deployed NOT RUN; Flutter excluded. Prior H: Rename AccessDenied concern stays open; normal OS-temp suite pass is not its fix.

Current same2fixedbinaries only (desktop5B141B8B...489037,MCP unchanged) plus actual headless/CLI2clients/fourMCP/restart/revoke/shutdownexit0/closed/EOF PASS;12commands+6savedreads add0source requests,2explicit SIMULATED22.5degC reads,30s idle15.98-15.99MB/184-185handles/9-10threads/unchanged sampledCPU. All ownedchildrenclosed; no default desktop scan. Root build/p6-diagnostics-baseline:7beforecopies+8new/15owned,1006unrelated starting files preserved, rollback/hashes/review/failures in same phase report. No deps/Flutter/newUI/SDK/realsettings/commit/push.

**Exact resume:** inspect contextless non-Ollama generation and existing AI tests before the next narrow provider-cancellation slice; preserve provider/config/SharedAccess/credential-redaction and legacy Background facades, use fake HTTP only. Remaining WAN/IoT/call timers/outgoing sends need separate actual owners; no broad root-drain/P6/P7 completion claim. Reuse fixed binaries only when a new live check warrants it.

## Previous checkpoint - P6 diagnostics lifecycle implementation plan

Retain router20s and hardware30s diagnostic refresh ownership through a small shared internal poll cache used by both actual getters. Construction/managed startup does no I/O. Preserve synchronous first refresh and cached wire shapes, timer intervals, legacy unmanaged getter facade and current diagnostic interpretation. Desktop root binds owners after config/control validation, before any getters; headless bypass remains ahead of them. One serial native refresh; no state mutex over probe/ticker Stop/wait. Exact owner handle and retained completion, cancellation closes admission/new ticks, generation checked before publication, managed getter never resurrects a stopped worker. Native enumeration may be uninterruptible: bounded Shutdown reports pending until real return. No new device activation/route/auth/grant/store/dependency/UI. Existing fabricated/default radar fields remain R13, not newly verified facts.

Fresh root build/p6-diagnostics-baseline captured7exactbeforecopies/all current maintainer and P5/P6 hashes. Test injected probes/ticks and composition, concurrent first getters, cancelled/busy starts, late refresh, panic/slow cleanup, restart and1000cycles without real hardware. Review independently; Windows Go/JS and affected vet, unchanged known full-vet/race/native-filesystem limits. Reuse current fixed EXEs only if a new live check warrants it. Flutter excluded; no commit/push. After this slice inspect retained WAN owners, then IoT schedule/automation, AI context/call timer/outgoing transfer owners. P6/P7 remain incomplete until required gates pass.

## Current checkpoint - P6 incoming TCP/AI-helper slice PASS; phase IN_PROGRESS

Root uses exact StartOwnedContext/Runtime.Shutdown handle; no busy/partial owner adoption, cancelled bind cannot initialize later CCTV/IoT/WAN. Retained bind/Accept/socket/handler/cancel-hook lifetime, close-all-before-join,1s legacyStop/2s root join, pending/fault owner cannot be replaced. Unknown nativeClose is terminal admission failure in transfer and (captured scope extension) discovery. Dynamic callback snapshots remain; AI loading/read-monitor join before capacity release. Chat ACK and later typing/CCTV/call callback phases suppressed after cancellation; terminal failed file progress/committed data retained. Incoming observer captures discovery generation and basic unverified TCP metadata. Header/newline/EOF/64connections/30s file idle/15s writes/decimal10GB storage/wire/Android/MCP/grants unchanged.

PASS15newgroups +three focused repeats transfer2.151s/network0.966s,1000loopback transport cycles, independent review (RED callback-phase tests retained). FullWindowsGo27/116.852s with normal dedicated OS-temp and JS601/2.759s. Transfer/networkvet PASS; fullvet FAILsame6nativewarnings, race BLOCKEDCGO0/no compiler; minimumGo/physical/actual phone+LAN/deployed NOT RUN, Flutter excluded. First full run failed unchanged folder storage Rename AccessDenied under H: workspace temp; repeated workspace probe failed, normal C: OS-temp100repetitions +fullsuite passed. Cause unknown, storage/quota source untouched, no production retry; keep R07/R15 native filesystem concern open instead of universal PASS. Initial extraction unused-import compile and diagnostic-runner wrong-temp errors also retained/corrected.

Same2existingtestoutputs overwritten only: desktop6255DBF2...891B22, unchanged MCP E57AA056...2DAFE/simulator. Actual current headless/CLI/MCP2clients/restart/revoke/shutdown exit0/closed-host/EOF PASS,12commands+6savedreads add0source requests,2explicit22.5degC reads, no restored live state.30s idle16.10-16.11MB/183-184handles/10threads/unchanged sampledCPU; preceding discovery slice preserves5minute measurement. All owned children closed; no default desktop subnet scan or real model/hardware.

Root build/p6-transfer-baseline:10exactbeforecopies+6new/16owned paths,997unrelated files preserved; same phase report, exact rollback/hashes/failures/tests/source reviews. HEAD563212c/index unchanged; no deps/newUI/publicSDK/Android/durable store/grant/adapter/MCP contracts/commit/push changes. Prior P5/P6 and maintainer files preserved.

**Exact resume:** next smallest P6 slice is root-owned router20s and hardware30s diagnostics tickers. Inspect network/radar.go and iot/hardware_check.go plus getter callers; existing sync.Once getters start forever workers. Capture fresh baseline first. Keep cached shapes and legacy unmanaged facade; bind managed owner before desktop getters, absent in headless. One first-refresh/tick owner, injected native refresh/clock, off-lock enumeration and atomic captured-generation publication; root cancellation stops admission/new ticks, joined slow native query retained as pending, no getter starts a replacement after managed shutdown. Tests0probe cancelled start, duplicate/concurrent getters, late refresh/stale generation, bounded Shutdown/cycles; no real hardware/network. Then independent WAN run/explicit-operation/offline-presence cleanup, relay/automation durable knownOFF lifecycle, context variants for non-Ollama/shared AI, retained call timers, outgoing send owners. Read-only exact next-owner audit is saved in build/p6-transfer-baseline/next-owners-audit.json. P6 overall not complete; no P7/UI/SDK waiver or native-cancellation guarantee. Reuse existing binaries; build only for a genuinely new live check.

## Previous checkpoint - P6 incoming transfer lifecycle implementation plan

R06/R08/R11/R14: preserve inbound TCP framing/chat/files/media/AI authorization/storage/decimal10GB quota while retaining actual run/partial bind/Accept/socket/callback/AI helper drain. New owned start returns a handle so root closes only its own run; reserve before off-lock bind, context cancellation fences admission, close all sockets before joins, retain pending/fault run and reject replacement. Keep legacy Start/Stop and dynamic callback snapshots (launcher sets them after startup). Join accept completion, one native Close per socket/listener, handlers and root hooks; actual completion only after all cleanup. AI stream cancels/closes read monitor then joins monitor/ticker; uncooperative callback/provider stays pending. Suppress chat success ACK after cancellation, retain existing terminal failed file progress/postcommit semantics. Capture discovery generation at transfer startup; incoming TCP observation remains basic metadata, not completed outbound hello/authentication. No outgoing transfer/provider/calling/WAN/IoT expansion. Review found the analogous active native-Close-fault admission gap in discovery; extend this slice only to fail closed there too, with both existing discovery runtime/test beforecopies captured before editing. No descriptor/route/grant change.

Before source changes: root build/p6-transfer-baseline has10beforecopies and all current P5/P6/maintainer hashes. Root owns runtime/protocol implementation and main composition; independent agent owns new lifecycle_review_test.go only. Tests inject listener/AI stream/observer, use net.Pipe/ephemeral loopback, not actual model/network scans/files. Cover partial/blocked bind, duplicate startup/owner handle, late accept/slow or fault Close, bounded pending callback/restart, AI children, observer epoch,1000cycles and existing protocol/quota/receive/privacy suites. Only one old blocked-callback restart characterization is deliberately tightened; preserve its bounds/protocol assertions. No deps/Android/durable grant/store/schema/UI/SDK/Flutter/commit/push/newEXEcopies. Source/failure/review/evidence/rollback stay in the single P6 report plus three development records.

## Previous checkpoint - P6 discovery lifecycle slice PASS; phase IN_PROGRESS

Retained discovery StartContext(rootCtx)/Shutdown now owns listener/beacon/presence/scan/manual-pair/confirmation/metadata/cancellation-hook work through actual return. No mutable stop-channel reuse, orphaned1s delayed scan, pending-owner overwrite, late publication or unmanaged callback after managed Stop. Close starts for all sockets before join; pending or completed Close fault blocks restart. UI requests current scans (normal200 shapes unchanged; stopped503), captures profile callback generation and safely handles nil optional discovery before save failure. Manual pair observes caller cancellation. Beacon/hello/Android/claim/permission/route/10GB transfer contracts unchanged. Router telemetry and future transfer-generation handoff remain explicitly OPEN.

PASS25newgroups,1000worker-started cycles/five focused repeats2.644s, actual ephemeral UDP/late-bind/port-reuse and net.Pipe cancellation, fake506-dial/2ARP positive scan,64probe/late-socket cancellation, independent reviews/networkvet/format/diff. FullWindowsGo27/136.724s and JS601/3.247s; initial fixture assertion and real nil-discovery profile regression retained, fixed then fullGo rerun PASS. Same2fixedoutputs only (desktop18EDAD1F...94C691; unchanged MCP/simulator). Actual same-PC headless/MCP/two-client/restart/revoke/shutdown exit0 PASS; saved readers0extra requests. Five-minute nominal idle16.06-16.19MB working set/180-184handles/7-9threads/unchanged sampledCPU; no GUI/UDP/scan/hardware. All owned children closed. Fullvet same6native warnings FAIL; race BLOCKED(CGO0/no compiler); minimumGo1.23/native console interrupt/actual desktop multicast+Android/LAN/physical/deployed/P7 scale/long soak NOT RUN. Flutter excluded.

Root build/p6-discovery-baseline holds8beforecopies+6newfiles/14owned paths and993unrelated starting files preserved. HEAD563212c/index unchanged, no deps/newUI/SDK/durable store/grant/Android changes/commit/push. One P6 report has actual scope, limits, commands, failure evidence, metrics and isolated rollback. Current source/compiled test listener paths are verified with injected loopback endpoints; normal desktop was not launched to scan a real subnet.

**Exact resume - next P6 incoming transfer slice:** read next-transfer-audit.json plus internal/transfer ingress.go/server.go and framing/receive tests. Capture fresh baseline before edits. Implement retained owned startup/bind and bounded truthful Shutdown: reserve before off-lock bind, own partial/late sockets, close-all-before-wait, retain actual accept/handler/callback/AI ticker+read-monitor completion, block restart while pending/faulted. Root must close only its own start handle; preserve legacy Start/Stop wrappers and dynamic callback table (launcher sets it after Start). Add cancellation guard before chat deliveredACK, preserve file postcommit/failed progress semantics and decimal10GB quota. Capture discovery observer/generation at transfer run startup, with basic incoming TCP metadata semantics (do not falsely mark completed outbound hello). Preserve1MiB/10s header,64connections,30s file idle,15s writes, newline/cleanEOF and Android/MCP/adapters. Tests injected bind/Accept/Close, blocked callbacks, AI children, epoch mismatch, lifecycle cycles and current framing/storage regressions; no LAN scan or real AI. Outgoing sends/telemetry, non-Ollama context, calling timers, WAN/IoT/radar owners follow separately. P6/P7 not complete; no dynamic UI/public SDK. Reuse fixed binaries only when another live check genuinely needs them.

## Previous checkpoint - P6 discovery lifecycle implementation plan

Scope R08/R11/R12/R14: replace mutable stopChan reuse with retained per-run context/done, admission/connection ownership, bounded truthful Shutdown and root composition. Keep Start/Stop facades, beacon/hello fields, peer/route/permission rules, 64scan/8presence worker widths and current HTTP success contracts. Runtime listener/beacon/presence/scan/manual-pair/confirmation paths bind the exact owner; cancellation stops delayed scans, jobs, ARP/dials/hello, late publication and future callbacks; already admitted callbacks retain lifetime until actual return. Stop closes ingress before join, keeps pending owner and denies restart until drain. No I/O/waits under state lock. UI rescan only requests current-owner work and cannot restart a Background runtime; captured profile callbacks cannot adopt a later run. Main supplies root context and records pending/fault cleanup. Keep unstarted model/test helpers and incoming transfer RegisterPeer/SetPeerIdentity compatibility; transfer-owned callbacks, router telemetry and other providers remain separately OPEN, not claimed joined. Clone OpenPorts in affected saved snapshots.

Before source edits: root build/p6-discovery-baseline has8exactbeforecopies and all current source/maintainer hashes. Tests use injected workers/ARP/prefix/dial ports, in-memory callbacks, net.Pipe/loopback only; no subnet scan, real settings or hardware. Required: canceled/busy start, concurrent Stop, root cancellation, delayed/duplicate/manual scan admission, late bind/socket/probe/hello/callback, blocked cleanup pending then drain/restart, no old-run publish, fixed-port/legacy identity regression, bounded goroutines/queues. Then Go/JS/diff/self+independent review, same fixed outputs only if live validation needs a build; no Flutter, dependency, Android, new UI/SDK, grant migration or commit/push. One P6 report and three status records only.

## Previous checkpoint - P6 resource-only headless/CLI slice PASS; phase IN_PROGRESS

11 December: --headless now branches before legacy config/chat/discovery/transfer/WAN/IoT startup and reuses the sole extension Manager/Workspace plus retained local HTTP/current-user snapshot host. No tray/browser/model/capture/scans/schedules; unsupported desktop/media routes fail explicitly. Separately versioned4KiB/32KiB command allowlist uses existing SID bootstrap,30s command-only session and caller detach. Fresh numeric read/revoke require exact OperationRef+runtime incarnation+pairing generation under admission/removal lock; no-UI fresh Job read is approval_required. No automatic start/source retry, raw configured endpoint/credentials/media, new grant store or public SDK. Default desktop/four MCP tools remain compatible.

PASS40new focused groups, full WindowsGo27/120.684s plus final ui/audioipc/MCP/root13.472s, JS601/3.328s, independent review/security fixes, source formatting/diff/preservation. Current same2fixedoutputs built (desktop AB0C7DF5...E2ABED, unchanged MCP E57AA056...2DAFE; simulator unchanged),0newEXEpaths. Actual same-PC headless: explicit SIMULATED22.5degC read;12commands from two concurrent clients+6MCP cached reads add0adapterrequests; revoke/old-target denial; same-profile restart has a new selection/no restored live observation/0automatic source requests;2explicit reads total. Command shutdown -> owned process exit0, ports closed, closed-MCP and EOF PASS. Final command/response subset0.221s after safe revoke acknowledgment wording review. Synthetic invalid config/WAN/schedule sentinels untouched.30s idle sample15.92-15.94MB working set/183-184handles/+0.015625s sampled CPU; this is short observation, not long soak. Current desktop embedded UI/P5 source->72.5degF/Workspace/Agent/MCP compatibility PASS;15saved consumers add0requests,4screenshots reviewed. All owned children closed. Fullvet FAIL same6 native warnings; race BLOCKED, minimumGo1.23/native Ctrl+C/long soak/physical/deployed/two-machineLAN/DirectP2P NOT RUN; Flutter excluded.

Evidence/rollback: root build/p6-resource-mode-baseline,12exactbeforecopies+14newfiles/26owned paths;975unrelated starting files preserved including all earlier P5/P6/maintainer plan. HEAD563212c/index unchanged; no dependencies, real settings, new EXE copies, commit or push. Source/commands/bounds/security/remaining work in one MILESTONE_26_P6_HEADLESS.md. Browser skill bootstrap blocked by sandboxPolicy metadata; existing isolated Edge fixture supplied actual desktop evidence. Root-only mode still composes through internal/ui; this is independent execution from presentation, not completion of all package extraction or Windows service support.

**Exact resume:** finish remaining P6 lifecycle ownership, starting with a bounded discovery seam. Before editing, inspect current internal/network/discovery.go Start/Stop, delayed autoLANScan/probe workers, main composition and callers/tests; preserve default LAN/Android wire behavior. Establish new exact beforecopies/protected hashes, record plan here, inject local sockets/probes for tests. Capture one context/run generation with actual done, prevent delayed/old scans or publication after Stop, retain pending cleanup/admission across timeout and deny restart until real drain; no wrapper that pretends old Stop is a join. Verify explicit Rescan semantics, no lock across I/O/waits, bounded probes and unchanged routing/permissions. Do not scan a subnet during automated tests. Transfer/WAN/IoT/AI/call joins and longer core restart/soak follow independently; no P6/P7 completion or new UI/SDK claim. Preserve current builds until a further source change actually needs live validation.

## Previous checkpoint - P6 resource-only headless mode and scoped CLI implementation plan

Implement before desktop initialization: --headless starts only existing extension Manager/Workspace + loopback HTTP/current-user snapshot host, no tray/browser/chat/discovery/transfer/WAN/IoT schedulers/models. Restricted resource-only routes return explicit unavailable for unsupported desktop/media work; no nil-backed full handlers. Same immutable profiles/config/stores and one state owner. Add /api/runtime/v1/command with existing SID bootstrap -> one-use ticket -> short command-only HTTP session, strict bounded allowlist/replay fence, caller detach. CLI status/cached read have no provider calls; fresh/revoke bind full ref + ephemeral manager incarnation/pairing generation atomically. Bound fresh Job read returns approval_required, preserving existing approved UI flow. Shutdown acknowledges only request, real joins/pending remain owned. Preserve all four MCP tools/default desktop, no SDK/UI/dependency/durable-grant change. Root build/p6-resource-mode-baseline holds12beforecopies/current protection hashes. Required gates: wrong target/ABA/restart/denial, strict JSON/auth/scope/detach/capacity, no-startup effects, two real clients/current headless+MCP/revoke/stop/idle evidence and regressions. No real hardware/settings/Flutter/commit/push.

## Previous checkpoint - P6 three lifecycle slices PASS; phase IN_PROGRESS

Accepted snapshot IPC work now has retained lifetime ownership: four admission slots, active connection registry, acceptDone fence before WaitGroup.Wait, one off-lock shutdown worker, callbacks/Marshal/write/connection Close/slot release before real drain. Old Listen APIs/wire/ACL/SID verification unchanged; four Context constructors are wired into actual local services, stopping every pipe independently on root cancellation before reverse joins. Idle Close invokes no snapshot. Caller timeout preserves pending ownership; any listener/connection close fault produces one static completed-cleanup error, no raw provider details.

PASS13new IPC groups including five close-fault cases and an actual unique SID .test pipe/callback/cancel/rebind; fullWindowsGo26/103.261s; JS601/3.283s; audioipcvet/reviews/gofmt/diff; current2fixedbuilds/realUI/P5/Workspace/Agent/fourMCP cached compatibility,15saved reads add0adapterrequests, all owned children closed. No newEXEpaths/dependency/realsettings/media/Flutter/commit/push. Fullvet retains6baseline native warnings; race BLOCKED; hardware/deployed/whole-app packaged menu Exit/minimumGo NOT RUN. Prior native tray test proved two HWND/class cleanup cycles, not all legacy backend cleanup.

Root build/p6-ipc-drain-baseline:7beforecopies+2newfiles/9owned paths;978unrelatedfiles preserved. P6 now has44new test groups across three slices (18host,12tray deterministic+1native,13IPC); this is not P6 completion. Source/evidence/rollback live in one MILESTONE_26_P6_HEADLESS.md. **No headless flag/CLI has been implemented; --minimized remains a tray mode.**

**Exact next implementation:** resource-only per-user headless composition BEFORE desktop initializers, plus a separate versioned authenticated command contract through existing SID bootstrap/ticket/HTTP authority. Do not run full nil-backed legacy route table, discovery/LAN scans, transfer, chat, WAN or IoT schedulers merely to serve resources. Saved relay schedules are executable startup actions. Reuse sole extension Manager/Workspace/immutable catalog/local host; unavailable desktop/media facilities explicit and no UI approval bypass. Support safe status/cached reads first; fresh/revoke require full OperationRef + runtime incarnation/pairing generation checked atomically under ExternalManager.mu with actual admission/removal, not Snapshot-then-Read. Add authenticated client detach/short session handling so64 eight-hour sessions cannot be exhausted by ordinary CLI calls. Bound/version/allowlist JSON+EOF, no arbitrary URLs/paths/actions/retries, no credential/media export. Preserve all four MCP tools and default desktop. No new dependencies/SDK/UI.

**Legacy root audit debt (must not hide):** discovery Stop has no join/captured generation; transfer Stop caps1s and loses its pending run handle; WAN loops not joined; IoT closes not idempotent/joined and saved schedule HTTP can continue; immortal hardware ticker; legacy AI lacks cancellation and call timers lack destructor. A wrapper alone cannot prove provider drain. Minimal headless mode must not initialize these; whole desktop provider readiness/shutdown remains open until real owned seams exist. Exact symbols/acceptance in P6 report. No phase/P7 readiness claim or deferred gate waiver.

## Previous checkpoint - P6 IPC drain plan

Scope R08/R11/R14: retain actual accepted snapshot/callback/JSON/write/connection cleanup behind existing v1 listeners,4slots/2s I/O/same SID ACL and owner verification. Context-bound constructors stop every pipe ingress on root cancellation, then existing host reverse Close joins true drain. One stop worker, no lock over callback/I/O/waits, no Add/Wait race, caller timeout honest; Close does not call snapshots. Preserve old Listen signatures/read wire/MCP and all prior P6/P5. Tests blocked callback/encode/write, stop-Accept race/overload/zero-call idle, actual unique .test pipe/owner/path reuse and host cancellation. Root build/p6-ipc-drain-baseline holds7beforecopies/current protected hashes. No auth/grant/store/dependency/physical media/Flutter/commit/push changes.

## Previous checkpoint - P6 root-requested tray cleanup PASS; phase IN_PROGRESS

Active root desktop tray Exit now calls one configured cancelRoot request instead of WAN/os.Exit; RunContext cancels local services and joins tray plus HTTP/IPC within one2s caller budget. Legacy standalone wrappers/fallback remain. Retained posting owner preserves pre-HWND cancellation, posts once with generation, retains handles through slow post and reports pending/fault. Native locked thread kills timer, terminally closes notification state, destroys HWND, posts/consumes quit, unregisters class and releases only owned icons. Tray publication/Shell state synchronized; no lock across popup loop. Already admitted callbacks may finish; Close prevents new dispatch/Shell work.

PASS12new deterministic groups +1opt-in native group/two actual HWND/class cleanup cycles, unchanged tray/control tests, fullWindowsGo26/99.720s, JS601/3.022s, independent reviews/gofmt/diff and current2fixedbuilds/P5UI/Workspace/Agent/fourMCP compatibility. Two source/derived reads;15saved queries add0adapterrequests. Fullvet FAILsame6native warnings, race BLOCKED, no newEXEpaths/Flutter/dependency/realsettings/physicalmedia/commit/push. Packaged menu click and whole-app graceful provider drain remain NOT RUN; live harness terminates only its owned process. Native callback thunk is retained per process; no unlimited in-process UI restart/1k native-cycle claim.

Root build/p6-tray-baseline:8beforecopies+5newfiles/13owned paths,972unrelatedfiles preserved including firstP6/P5/maintainer inputs. Phase report final tray section supersedes earlier remaining-tray entries. **Next exact slice:** accepted snapshot IPC drain. Replace raw returned winio listener at audioipc.listenJSONAt with a private retained owner (4slots/active conns/acceptDone/stopOnce/drained), preserve v1 ACL/owner checks/limits. Bind each production pipe to host context so all ingress stops before reverse joins; Close joins actual callbacks/encode/connection cleanup, bounded Shutdown(ctx) reports pending. Close must not invoke snapshots; no mutex over callback/I/O/waits, no waitgroup Add/Wait race. Test blocked callback/write, Accept-stop race, overload, zero-call idle close, actual .test pipe/path reuse and host pending-until-real-drain. Keep four MCP tools read-only and old Listen wrappers compatible. Then complete full provider composition, independent headless/CLI, two-client and idle/soak gates; no new UI before P7, SDKs last.

## Previous checkpoint - P6 tray cleanup plan

Next bounded slice (R08/R10/R14): main configures a once-only root shutdown request; active tray Exit requests cancellation rather than WAN/os.Exit. Preserve legacy exitProcess and StartTray wrappers. A context-aware retained tray owner posts to its HWND; native thread kills timer/removes icon/destroys window/posts quit and releases only owned icons/class before completion. Synchronize tray publication and notify state, no lock across nested popup loop. Join real completion within the same local-host budget and report pending/fault. Mocked posting/startup/cleanup tests plus opt-in owned Win32 fixture, affected regression and same fixed outputs only. Preserve first P6 and all P5 work via root build/p6-tray-baseline eight beforecopies; no dependencies, real media, settings, Flutter or commit/push.

## Previous checkpoint - P6 first cancellable local-host slice PASS; phase IN_PROGRESS

11 December: root `runApplication` returns through defers, supplies an interrupt-cancellable context to control/launcher, and preserves maintenance/single-instance/profile behavior. Existing launcher now owns HTTP plus bootstrap/audio/workspace/replay listeners as a cancellation/rollback group. HTTP has one retained start/drain owner, cancellable bind retries, request BaseContext, stopping-ingress rejection and observable Serve termination. Failed/busy starts cannot adopt another owner. Required bootstrap failure rolls back HTTP; optional snapshot failures retain existing behavior. Caller timeout means pending cleanup, not successful media stop. No second authority or new route/protocol/grant.

PASS18new focused groups, full WindowsGo26/124.354s, final6affected/24.510s after two review fixes, JS601/3.550s, independent review/format/diff, same2fixedbuilds and actual current-desktop UI/P5composite/IPC/Agent/fourMCP compatibility. Two explicit simulated source/derived reads;15saved consumers add0requests. All owned children closed. Fullvet FAIL6unchanged native warnings; race remains BLOCKED; Flutter excluded. Original failed JS synthetic-PowerShell environment and both reviewed RED reproductions retained. No dependency/install/newEXEpath/realsettings/hardware/commit/push.

Evidence root `build/p6-local-host-baseline`:6beforecopies,5new paths,11owned files;969unrelated starting files preserved, including all other P5 and maintainer files. Same phase report `MILESTONE_26_P6_HEADLESS.md`. **Not complete:** active tray Exit still calls os.Exit; accepted IPC callback drain, full provider/root ownership, independent headless mode/CLI, two-client attach/revoke/shutdown and idle/soak measurements remain. Current live harness verifies compatibility and owned process termination, not graceful root/tray shutdown. Do not label minimized desktop as headless.

**Exact next action (reviewed):** route active launcher tray Exit through a composition-only request callback to cancelRoot; keep legacy exitProcess/SetBeforeExitHook fallback. Context-aware tray owner must post a private stop message to its HWND, then KillTimer/remove icon/DestroyWindow on the locked owning thread; WM_DESTROY posts quit, and done closes after native cleanup. Join that owner within the existing shutdown budget. Never DestroyWindow/PostQuitMessage from the cancellation goroutine. Synchronize tray publication/Add/Remove/notifications, block additions after terminal removal, avoid locks across TrackPopupMenu, and release only owned icons. Test callback once/no os.Exit, startup/cancel races and retained cleanup with mocks; opt-in current-owned Win32 validation separately. Then finish snapshot/provider drains and independent headless/CLI composition. No new UI before P7; public SDKs last.

## Previous checkpoint - P6 cancellable local service host plan

First bounded slice (R08/R10/R11): root context enters the existing launcher; retain one HTTP server owner with cancellable bind/retry, request BaseContext, one retained shutdown worker and honest deadline reporting. Own existing bootstrap/audio/workspace/replay listeners as a reverse-cleanup group, roll HTTP back when required bootstrap startup fails, and propagate unexpected Serve completion. Preserve same-user ACL/authority, routes/response contracts, optional snapshot behavior and no-UI media denial. No new headless/CLI command, grant or transport in this prerequisite. Existing tray Exit remains a separate legacy path until the next slice; do not claim whole P6 complete.

Acceptance: cancellation before/after bind, no duplicate starts, request cancellation/drain, startup rollback, slow cleanup retained across timeout/retry, no provider activation, production root/launcher path wired, existing Windows Go/JS regressions and four MCP schemas. Root build/p6-local-host-baseline holds six exact beforecopies and all current P5/maintainer hashes. Reuse fixed outputs only if live checks need a build; no Flutter/dependency/install/physical-resource/real-setting/commit/push.

## Previous checkpoint - P5 COMPLETE (source/automated and same-PC gate)

11 December: production cache-only composite is wired through actual desktop registration, pinned adapter approval/read, same-user Workspace IPC, pure bounded graph engine and saved Workspace/Agent/four MCP tools. SIMULATED22.5degC ->72.5degF retains original source time. No fresh source request; Disable/retry/new generation/expiry invalidates results, and late work cannot replace a newer source. One existing grant slot; loopback-only custom scope, no arbitrary code or permission inheritance.

PASS full Windows Go26/116.289s plus final9affected/40.456s after strict future-time alignment; JS601/50files/3.626s; final affected vet/reviews/format/diff; existing configured-host two-profile regression; actual built Extension Center and Workspace screenshots, zero-extra-request saved consumers, four MCP goldens, closed desktop and EOF. Only the same3existing EXEs overwritten; all owned processes closed, no new EXE paths, dependencies, Flutter, hardware, real settings or commit/push.

Root `build/p5-composite-baseline`:22beforecopies/14new files,36owned paths;939unrelated starting files preserved including prior P5 and maintainer plan edit. HEAD remains563212c, index unchanged. Phase report `MILESTONE_25_P5_EXTENSIONS.md` final closure governs older IN_PROGRESS entries. Full native vet FAIL6baselinewarnings, race BLOCKED, minimumGo/physical/deployed/two-machine LAN/Direct P2P/graceful tray exit NOT RUN; P2 Android remains held. These still gate P7; process separation is not a sandbox and pinning is not computation attestation.

**Exact next action:** begin P6 root composition/lifecycle audit, identify one bounded start/attach/rollback/shutdown seam independent of tray/browser, and record its invariants before changing production. Reuse current sole authority and IPC; preserve four MCP tools, approval gates and desktop behavior. No dynamic UI before P7; public SDKs last. Continue without routine approval within existing authority.

## Previous checkpoint - P5 production cached composite and closure IN_PROGRESS

Implement an installed, explicitly approved cache-only processor using the existing bundled simulated temperature as its only eligible source. Pure portable bounded graph engine (8 nodes/16 edges; fixed identity/unit conversion/mean), immutable local profile hashing, same TLS/grant/one-shot path. Two saved snapshot queries verify input before/after processing; original source observation time survives private worker transport. Desktop parent revision/eligibility invalidates pending or saved results on Disable/retry/source change; no fresh source read, arbitrary expression, new permission, or simultaneous grant slot. Existing selector/Workspace/Agent/four MCP consume saved derived state with truthful provenance/age. Existing providers and v1 wire/persistence remain compatible.

Baseline root build/p5-composite-baseline: 22 beforecopies, 961 protected files including prior uncommitted P5 and maintainer plan edit. Required gates: strict schema/version/size/node/edge/cycle/unit/copy validation; zero, stale, missing/disabled/ungranted/changed source; no startup/metadata/provider calls; parent Disable/late results/revoke/Stop; actual current-source desktop+standalone+IPC+MCP flow and regressions; close all owned processes. No Flutter, dependency installation, physical resources or new EXE paths. Core remains independent of UI/IPC; cached source is injected at host composition. Do not commit/push. P5 completion only after this real consumer and closure evidence pass.

## Previous checkpoint - P5 adapter runtime containment PASS; P5 IN_PROGRESS

11 December: HTTP response/body I/O no longer retains adapter state; pairing keeps its reserved attempt ordinal, one-use code and durable publication. Optional stats have one coalescing worker/pending snapshot; no worker when stats are disabled. Stop immediately blocks new admission and bounds caller wait while retaining actual provider/observer cleanup. Read cleanup publishes admission release/done before retiring its owner. Standalone host caps accepted TCP connections at 64 before TLS and uses one two-second shutdown budget, including a bounded retained forced-close worker. Completed cleanup failure and deadline uncertainty remain distinct. Stop does not revoke saved grants.

PASS 31 new focused Go groups (HTTP9, observer/runtime5, host11, composite-contract6); broad full Windows Go26/110.730s plus final nine affected packages/33.805s after the reviewed force-close correction, then final five affected packages/29.432s after the pairing-save guard. JS596/49files/3.417s, affected vet, source reviews and diff checks PASS. Existing simulator EXE overwritten only: 4FCC...2B7D; opt-in actual host tests PASS3.258s. Actual same-PC final host + prior unchanged desktop/MCP: 22.5 degC/60 percent, two upstream reads, repeated saved Workspace/Agent/MCP zero extra, four MCP schemas/closed desktop/EOF PASS. All owned children closed. No new EXE paths, desktop/MCP rebuild, Flutter, hardware or installed-app modification.

**Exact resume:** production composite execution is still missing. Test-only bounded DAG fixtures now cover cycles/references, independent grants, required/optional outcomes, diamond deduplication, cancellation/backpressure and panic isolation using actual pinned adapter paths; they are not a shipped graph engine or atomic batch. Next smallest candidate is an installed cache-only simulated-temperature processor with strict bounded DAG/profile validation, preserved source age/provenance, explicit top-level approval, independent input eligibility and no fresh source calls. Do not implement fresh multi-adapter composition through the current single saved slot: that requires reviewed multiple-slot/delegation semantics. Avoid an unused registry or arbitrary expressions; complete this consumer and its dependency lifecycle tests before P5 closure. P6 follows P5; dynamic UI after P7; public SDKs/docs last.

Root build/p5-runtime-baseline preserves eight beforecopies/952 starting files and exact runtime ownership, hashes, rollback and all test/live evidence. Previous 30-path client increment and maintainer Execution Plan edit remain intact. Current HEAD/pushed checkpoint is 563212c; subsequent P5 work is uncommitted/unpushed. P7 native-vet/race/minimum-toolchain/physical/deployed gates and full-sandbox limitations remain unchanged.

## Previous checkpoint - P5 trusted local desktop profiles PASS; P5 IN_PROGRESS

11 December: explicit --external-http-profile startup files compose immutable local approval metadata before grant loading. Existing fingerprint/one-time-secret approval, v1 DPAPI/single slot, pinned TLS and retained-worker/revoke lifecycle remain authoritative. Numeric presence/provenance and same-key scope separation are enforced. The existing selector opts into GET /api/extensions/external?catalog=1; default GET and every POST retain their exact three-field envelope. Workspace/Agent/MCP consume the same saved observation without fresh reads.

PASS full Windows Go: 26 tested packages, 103.860s; JavaScript 596 tests/49 files, 3.009s; focused security/contracts, affected vet, independent reviews and diff check. Initial full-Go response regression was fixed without weakening strict Go tests; two browser URL assertions now match the explicit query. Same existing desktop EXE overwritten (0CEC...D8FD); unchanged MCP/simulator binaries used in actual same-PC API/IPC/stdio validation. SIMULATED 22.5 degC and 60 percent: exactly two upstream GETs, startup/metadata/cached Workspace/Agent/MCP zero additional reads. Four MCP schemas/closed desktop/EOF PASS; served assets match source; all owned processes closed. UI rendering/graceful tray shutdown/physical/LAN/Direct P2P NOT RUN. Flutter excluded; P7 native vet/race/minimum-toolchain debt unchanged.

**Exact resume:** continue P5 provider isolation/crash/backpressure and composite dependency validation/permission conformance, then the full P5 closure gate. Preserve the single desktop saved grant slot; multiple simultaneous desktop grants need a concrete reviewed compatibility decision. No unused registry/composite framework, dynamic UI before P7, or public SDK work. Root build/p5-client-profile-baseline has 22 beforecopies, eight new files, exact ownership/hashes/rollback, failed-then-passing evidence and live harness. Maintainer Execution Plan edit is preserved verbatim and excluded from this slice. Checkpoint 563212c was pushed at maintainer request before this slice; new work is uncommitted/unpushed. No new dependency, user settings or identity migration, real media activation or new EXE path.

## Previous checkpoint - P5 standalone HTTP profile/provider PASS; phase IN_PROGRESS

Existing simulator host consumes explicit --http-profile through strict4KiB validated local configuration, immutable hashed scope, per-server registered metadata and existing authenticated/read/revoke worker. Finitezero,3stotal read/body, no proxy/DNS/redirect/credentials/rawbody, exact JSON fields/duplicates/UTF8/depth/count bounds. Existing defaulttemp/Job/desktop approval/grant formats/UI/MCP remain unchanged. Generic adapter.SPKI reuses existing unverified discovery, no peer-auth upgrade.

PASS13provider/5session/3factory/1discovery groups, fullWindowsGo26packages/121.857s then final8affected/43.030s after discoveryfix; vet/reviews/diff. ActualfinalexistingSimulatorEXE21CC...B80CA optin2groups PASS3.239s: separate keys/grants, sequential22.5degC/60percent, exactly2upstreamGET; startup/meta/denied/revoked0; disabled/missingidentitydir create0identity. SameexistingEXEpath overwritten only, no addedEXEcopy; P4desktop/MCP binaries unchanged. Testprocessesclosed; secretsinmemory/no real resources. JS unchanged/notrerun (592historical), Flutter excluded; nativevet6/race/minimumtoolchain/physical/LAN/deployed gates remain.

**Exact resume:** next P5 explicit LOCAL approved-profile client/desktop integration, not remote-manifest self-registration. Default desktop intentionally rejects custom profile operations; no Workspace/Agent/MCP profile observation claim yet. Bind approved canonical profile and exact key/op/source, generalize numeric-presence/provenance before exposure, preserve old single saved slot/DPAPI formats and only request review for concrete existing-user durable semantics changes. Then composite DAG/provider isolation/finalP5 lifecycle/UI/API/IPC/MCP gate. Immutable file edits require restart; disabled is not revoked; original still-valid scope can restore its durable grant. Root build/p5-http-profile-baseline has935-file baseline,12beforecopies/9new/21pathownership/review/currentbuildlive/rollback; priorP5/P4/P3 preserved. One report MILESTONE_25_P5_EXTENSIONS.md, operational example notes EXTERNAL_EXTENSIONS.md. No installed app/user settings/identity migration/commit/push/dependency/newUI/SDK/Flutter work.


## Previous checkpoint - P5 configured HTTP provider slice plan

Goal R09/R10/R16: add an immutable explicit local HTTP numeric profile consumed by the existing standalone simulator host's opt-in --http-profile flag. Strict4KiB/versioned configuration/JSON mapping, fixed private-or-loopback literal IPv4 endpoint, no proxy/DNS/redirect/credentials, finite numericzero, bounded3s read and4KiB body. Full canonical profile SHA256 binds new operation/source identity to exact endpoint/unit/path/provenance; changing config requires a new exact grant. Disabled construction makes0connections; immutable loaded profile is not a live watcher or permanent revocation. Preserve old two default approvals and desktop single saved slot.

Own existing extension definition/catalog/server/read-session, shared adapterhost options/label, existing simulator/lab command factories and same4phase/development records; new HTTP profile parser/provider/file helper/tests and command-factory test. Baseline root build/p5-http-profile-baseline:935starting files/11beforecopies, previousP5 ownership verified. Server-only configured registration comes from the explicit local factory; remote manifests cannot self-register and default desktop client stays fail-closed for unapproved custom profiles. No existing-user identity/grant format, UI, MCP, transport, dependency or SDK change. Acceptance: no startup/metadata/unauthorized upstream reads; strict badconfig/body/redirect/TLS/cancel/timeout; actual approved handler reads two configuredprofiles with isolated keys/grants andrejects oldscope/replacement/revoke; all old temp/Job regressions. Then next reviewed desktop profile approval integration; P5 remains IN_PROGRESS. Flutter excluded, no physical resources or new productEXE copies.


## Previous checkpoint - P5 registration contract/catalog PASS

Portable v1 manifest/validator/copy is consumed through existing aliases. Immutable compiled catalog now supplies the actual server/pairing/metadata/identity/source helpers; exact defaulttemp+Job order/JSON/permissions retained. Unknown operations cannot derive a temperature identity, bind an empty identity or reach direct transport. Existing single pairing slot/grant formats/provider lifecycle/UI/MCP contracts unchanged.

PASS17newgroups (8resource/9catalog), existingfixednamespace/protected/snapshot/typed/zero/cached/authenticated fixtures; fullWindowsGo25packages/88.809s plus final6affected/33.675s after transportguard; resource/extensionsvet and Linuxproductionresourcecompile2.576s. Independenttwo-source reviews PASS with empty-binding finding resolved. JS notrerun/unchangedassets (592historical); Flutter excluded. No desktop/MCP build/live for this internal slice; same P4 binaries untouched, no current-P5-exe claim. Physical/deployed/minimumtoolchain/race/nativevet debt notwaived.

**Exact resume:** continue P5 immediately from the passing registry slice. Next consumed slice: configured numeric HTTP provider/adapterhost integration and explicit approved profile metadata; bound endpoint/mapping/payload/timeout, disabled/no-startup/cache connections, numericzero/presence/provenance. Preserve old defaultcatalog and one saved slot; propose/review any new durable profile/grant behavior before changing existing users. Then two independent profile identities/units/grants, provider/composite/lifecycle/isolation gates. Do not mark P5 complete from metadata alone. One phase report MILESTONE_25_P5_EXTENSIONS.md; root build/p5-registration-baseline has930-file baseline/ninebeforecopies/fivenew/14pathownership, tests/reviews and exactrollback. P4/P3/maintainer changes preserved, HEAD6a24814/index unchanged. No pending routine permission; no commit/push/dependency/UI/SDK/Flutter work.


## Previous checkpoint - P5 registration slice plan

Goal R09/R10/R16, ADR006: preserve the v1 manifest contract while moving its DTO/validator/copy into portable resource code; add a private bounded immutable approved-adapter catalog consumed by real server construction, pairing/metadata validation and identity/source recipe helpers. Keep exact temperature/Job catalog order, names, schema, value types, units, provenance, permissions and legacy empty-operation default. No new enabled operation, remote registration, listener, permission, grant slot, durable format, UI, dependency or public SDK. Discovery/cache reads must still make0provider requests.

Own extensions/{contract,adapter,adapter_transport,external_protocol,snapshot_copy,external_server}.go; new resource/extension_manifest.go/test and extensions/adapter_catalog.go/test; same3development records and one P5 phase report. Baseline: root build/p5-registration-baseline,930starting files/ninebeforecopies, P4 ownership hashes verified. Expected checks: old fixed namespace/JSON goldens unchanged; invalid schema/mapping/type/permission/duplicates/oversize/unknown/copy mutation fail safely; constructor rejects before identity/provider I/O; unknown transport operation/empty derived identity rejects before connections or binding acceptance; focused then affected/fullGo and JS, portability/vet/diff/preservation. Windows-only; Flutter excluded. Reuse existing fixed outputs only when a build is needed. Catalog registration is metadata validation, not a new grant or full P5 runtime.

Next after this passing slice: bounded configuration-only numeric HTTP provider/host integration, then explicit profile approval and two independent identities/grants. The existing single desktop pairing slot is retained; multiple simultaneous saved grants need a concrete compatibility decision before implementation. Keep P5 IN_PROGRESS until all required provider/profile/lifecycle/isolation gates pass.


## Previous checkpoint - P4 source and automated exit gate COMPLETE

10 December: bounded immutable signaling now serves actual current browser consumers, with authenticated-local reader/flow scopes, cursor replay/resync, legacy isolation and retained provider/call-control fences. Stable CallState generation prevents late Answer/Invite/End/Decline from changing replacement calls. Test-only group timing/control contracts complete the planned fixtures. All prior P4/P3/maintainer work preserved; no generic grant store, group UI or remote identity claim.

PASS full WindowsGo25tested packages/104.146s; JS592/48files/9.416s; focused tests and independent browser/backend/CallState reviews; resource+calling vet. Same2fixed-output builds PASS1.582s. Actual owned20228 API/served-assets/R02 compatibility, TCPmetadata->journal->two current SignalFeed readers, four exact MCPtools/cached reads/closed-desktop/EOF PASS. Owner2events/other0, two cursor replays/no duplicates, stale release and wrong owner409. Owned app stopped; synthetic settings/history unchanged;0physical activation/outbound provider actions. Full vet FAIL6existing native unsafe warnings; race BLOCKED, minimumGo/physical/deployed NOT RUN and explicitly gated for P7. Flutter excluded by maintainer.

**Exact resume:** P4 is COMPLETE within the execution plan's source/automated scope, with native/physical debts explicitly gated. Next P5: inspect existing extension manifest/catalog/adapterhost/identity/grants and select the smallest consumed registration/configuration-only profile slice; write its short plan before edits. No routine approval pending; do not repeat P4 or rebuild unchanged outputs. Root build/p4-closure-baseline contains23path/14beforecopy/9new ownership, final gates/reviews/live evidence/rollback; combinedP4 ownership57paths. Android/P2 held; P7-before-dynamicUI/fullreferencefolderanalysis/publicSDKs last. HEAD6a24814/index unchanged; no commit/push/dependencies.


## Previous checkpoint - P4 closure increment plan

Goal R11/R18: replace the remaining unbounded destructive signal queue with a bounded immutable journal, isolated authenticated-local UI delivery cursors, explicit loss/resync and scoped delivery ownership before dispatch. Preserve existing wire messages, R02 approval, routes and legacy JSON envelope; delivery ownership is not peer authentication or a media grant. Add test-only clock/timing and independent member-control contracts. Owned source: server.go, new stream_signal_journal.go/test, new signal-feed.js/test, app.js, index.html and group_timing_control_test.go; same four phase documents. Review also requires exact CallState generation guards for end/decline/answer/invite failure so a late action cannot mutate a replacement incoming call; calling/signaling.go plus focused tests are included. Baseline/beforecopies: root build/p4-closure-baseline. Acceptance: bounded count/bytes, independent/lost-response cursors, no duplicate dispatch owner, old-generation isolation, lifecycle/revoke tests; full Go/JS, fixed-output builds and read-only current-source desktop/MCP checks. Flutter excluded; no physical activation, dependencies, commit or push. Then complete the explicit P4 exit matrix, with native/race/hardware gates stated honestly.

Updated: 2026-12-10. Execution authority: maintainer activated `NearMitra_Autonomous_Execution_Plan_v1.md`; read with Master Architecture v3.0, audit, ADRs and milestone reports. Latest maintainer instruction authorizes current-source builds and live app testing, reusing one fixed output per executable rather than accumulating copies. No commit/push, new dependencies, private-data/credential migration or implicit physical capture/control. One concise report per phase; reuse the current phase report instead of adding lettered reports.

## Previous checkpoint - seven P4 production increments plus group fixtures PASS

CCTV HTTP/native readers now use one scalar-only snapshot under the actual StreamState mutex, outside the unrelated HTTP lock. Existing4statusfields, native layout/labels and recording/snapshot/torch actions remain compatible; no frames/callbacks/routes copied. Native cleanup outcome from the previous increment remains observed and guarded.

PASS7new CCTV groups; wholeWindowsGo25tested packages/82.496s, streamingvet and independent/root review. CurrentUIvet FAIL5existingunsafe findings; race/minimumGo/hardware debt remains explicit. **Flutter excluded by maintainer; do not run it for current Windows work.** JS not rerun (unchanged assets;567is historical). Initial cache-setup block executed0tests and was safely rerun with existing-cache permission.

Samefixeddesktop1C9377FEB175B2D015D96713FCB0FADF746C9FF837696497C89232D01A7C5DC6; MCP896F384C2C2EDE18BF8C8BD4F19CD32D2B0A1CF3DC62C8CF72168FD715906BAC unchanged. Actual owned18928 `/api/state`4fields/API/events/assets/fourMCP/cached/closed/EOF PASS; stopped/config-WAN-history unchanged;0capture/control. Root build/p4-cctv-snapshot-baseline holds919starting-file hashes/eightbeforecopies/currentevidence. No commit/push/install or maintainer input change.

**Exact resume:** P4 IN_PROGRESS. Next smallest event consumer is outgoing WirelessAudio.requestMic with existing wa-* IDs: atomic header-negotiated local delivery registration before unchanged wireless_audio_request, bounded scoped cursor poll and stale/Stop/expiry handling. No new body blindly forwarded by old servers, no request retry, no media approval/identity upgrade. Same concise P4 report contains exact contract/tests and PC-send/incoming/legacy gaps. Keep R11 open until remaining delivery is bounded/dispositioned; finish final P4 gate matrix. Supported expiry/revoke already exists; no unused general grant store. Android held/P7-before-dynamicUI/fullreferenceanalysis/SDKs last.

## Previous checkpoint - six P4 production increments and group fixtures PASS

WASAPI cleanup now reports typed native Stop acknowledgment/failure/unknown through existing Activity Logs. Owned COM references are detached/released once, including Stop failure; legacy providers remain unknown. Cleanup stays request-owned/on the COM thread, retains admission until return and preserves newer observer/workflow tokens. No IPC/MCP/HTTP/PCM/permission change or physical-stop claim.

PASS8new groups/25subcases, focused27groups(1existing hardware SKIP), fullWindowsGo24packages/89.162s. Independent/native integration and primary final reviews PASS. UIvet FAIL5 existing unsafe expressions unchanged; race BLOCKED, hardware/deployed/minimumGo NOT RUN. **Flutter is excluded by latest maintainer instruction; do not run it for current Windows work.** No JS change:567 is historical, not a new run.

Same fixed desktop AD13992A2994E80F994FFBE76C1D1A2A9A97F6806DD49F0C2DBB085EBFB60FF6; MCP896F384C2C2EDE18BF8C8BD4F19CD32D2B0A1CF3DC62C8CF72168FD715906BAC unchanged. Owned23840 actual API/fourMCP/closed/assets checks PASS and stopped; synthetic config/WAN/history unchanged;0capture/control. Root build/p4-native-cleanup-baseline retains916starting hashes/sixbeforecopies/evidence/scoped rollback. No commit/push/install.

**Exact resume:** P4 IN_PROGRESS. Supported expiry/revoke is already implemented for R02/adapter/Job/scale paths; do not add an unused general grant store or reinterpret8h authentication TTL as a capture lease. Concrete next gaps: scalar CCTV snapshot under its actual mutex, then Wireless Audio scoped bounded events (wa-* IDs already exist). Other legacy protocols lack authoritative session echoes; preserve continuity/authentication distinction. Same phase report holds exact source/gate review. Android held/P7-before-dynamicUI/full reference analysis/publicSDKs last.

## Previous checkpoint - five production increments and group fixtures PASS

Shared admission now bounds actual on-demand local Ollama metadata probes to two per process. It reuses exact-scope policy and retained lease cleanup; busy reports unknown without a provider request or queue. Config/model/loopback/redirect/timeout rules, generation and peer permissions remain compatible. Metadata reservations are not inference sessions, authenticated remote identity or device-global capacity.

PASS8new Go groups, including20concurrent calls ->2fake metadata requests/18busy; audio remains observable. Whole Go24packages/112.794s and resource+AI vet PASS. Previous567JS/136Flutter remain valid for unchanged frontend/Android source; no redundant rerun. Group fixtures7groups/11subcases and all70prior resource groups already PASS. Final source self-review complete; shared-dispatch source was not independently reviewed.

Same fixed outputs only: desktop14CB68B95F68FEB0DCF476C3FAF75FE87044931436D013C35FF5CB61F9126207; MCP896F384C2C2EDE18BF8C8BD4F19CD32D2B0A1CF3DC62C8CF72168FD715906BAC. Actual owned5368 API/events/legacy/served-assets/fourMCP/cached/closed/EOF PASS; stopped/config-WAN-history unchanged;0realcapture/control. No install, real settings, commit or push. Root build/p4-shared-probe-baseline preserves913starting files and six beforecopies; current ownership/checkpoint is authoritative.

**Exact resume:** P4 IN_PROGRESS. Inspect native WASAPI Stop/cleanup results and existing capture diagnostics; reuse the current owner, mock negative outcomes and reject stale cleanup, without changing MCP or claiming physical stopping. Broader policy/expiry/revoke and other-protocol events remain open. Do not invent active-session expiry from authentication token TTL. Preserve completed increments/P3. Android held/P7-before-dynamicUI/full reference analysis/publicSDKs last.

## Previous checkpoint - group conformance fixtures PASS

Seven new test groups/11subcases specify independent grants/selection, required rollback, optional/best-effort partial outcomes, member revoke/Stop, retained cleanup capacity and stale releases. All70 resource test groups plus resource vet PASS/1.706s. The test driver explicitly orchestrates these cases; no production group service or physical synchronization is claimed.

Only one new test file and four existing documents changed; production binaries/assets remain identical to the live-tested event build. No rebuild, live activation, dependency, commit or push. Root build/p4-group-fixtures-baseline captures912-file baseline, four beforecopies and current evidence. Four previous production increments and P3 remain preserved.

**Exact resume:** P4 remains IN_PROGRESS. Inspect on-demand Ollama metadata as a possible actual consumer for bounded shared admission; preserve all current model/config/loopback/timeouts/readiness/permission behavior and do not mislabel metadata slots as inference sessions. Same P4 report tracks broader policy/expiry/revocation/native/event gaps. No routine approval pending; Android held/P7-before-UI/SDKs last.

## Previous checkpoint - P4 four production increments PASS

10 December: R02 incoming-media events now use the existing Go request owner, opt-in UI-bound negotiation, a32-entry ring and16-entry cursor reads. Exact UI/request/binding and consumed approval are required. Reads do not drain data or renew authorization. Browser application is serialized, replay-safe and independent of heartbeat; late old-session responses are discarded. Legacy default delivery, Android wire, MCP and P3 remain compatible.

PASS:9 new Go groups/31subcases;65 focused browser tests/18new; full Go24 packages/118.353s, JS567/47files/9.596s, Flutter136/15.634s. Final source review and Go independent review PASS. Existing vet/race/hardware debt is not waived. A Go test-oracle mismatch over the legacy empty compute_info field was corrected and retained; no production correction for it.

Same fixed outputs only: desktop51DC12AB6EE948E5DAEF1EDB4C1B915A6FBB2D75E2BCABCCD5D4BFB100D1CC39; MCP B8DD0D914317BFDE571A018CB4C2D3B9EF134374E6EE9F55BB02C3FB1B0001AA. Actual owned9800 API/event negotiation/legacy/errors, both embedded assets, four MCP tools/metadata/cached/closed/EOF PASS. Test app stopped; synthetic config/WAN/history unchanged;0capture/control. No commit/push/install or real settings touched.

**Exact resume:** Continue test-only group conformance fixtures over actual admission leases before any production group consumer. Same phase report holds scope and residual policy/shared-capacity/native/event gates. Root build/p4-media-events-baseline holds current evidence/beforecopies/checkpoint. Preserve the four completed increments and P3; no routine approval. Android held/P7-before-dynamicUI/full reference analysis/public SDKs last.

## Previous checkpoint - P4 IN_PROGRESS; three increments validated PASS

10 December: installed-app blocker resolved by maintainer. FullGo24PASS146.511s, then finalJS-onlyembed change rechecked fullUI+MCPGoPASS16.510s; JS549/47filesPASS, focusedincoming-media47/47(17new)PASS, Flutter136/affectedvet and independent/root reviews PASS. PortableWASAPI admission and adapter one-worker dispatch remain validated (19newGo groups). Newbrowserguard binds consumedwireID once, rejects explicitwrong Stop/ICE, stagesonlybounded tentativeICE/filterafterconsume, preservesempty/local/currentwire IDs and outgoinghandoff. Mixedunknown/confirmed budget defect RED/GREENfixed,32capretained. No journal/API/Android changes.

Samefixed2outputs only: finaldesktop4D93715CEB893BD101E67F29F7AFF433560403ED12EAB74A0E75618371D05AD1, MCP B8DD0D914317BFDE571A018CB4C2D3B9EF134374E6EE9F55BB02C3FB1B0001AA. Owned19788 liveAPI401/403/4cachedreads/0capture/control/WANOFF PASS; servedJS SHA3c240a90967e950ca984e02d985a3e7de57f02c7b83f8fc7e0e2d9f511c33321 matches testedsource. All4MCPmetadata/idle/cached/closed/EOF PASS. Config/WAN/history unchanged; owners22596/6700/21548/19788 stopped, no unowned app touched. InitialignoredQA HTTPwrapper failure and bounded3sauthorization timeout retained; wrapper/budget adjusted only inQA, no productiontimeout/SLAfix claim.

**Exact resume:** No active blocker or routineapproval. P4 overall NOTcomplete: next scopedR02 localrequest eventjournal/cursor/overflow integration, then broader sharedpolicy/expiry/groups/nativeack. Read single MILESTONE_24_P4_LIFECYCLE.md exactproposal and remaininggates. Combined21path ownership/beforecopies/scopedrollback/checkpoint in root build/p4-admission-baseline; browser6beforecopies/finaltests/build/live in build/p4-media-guard-baseline. Do not reimplement completed3increments or rerebuild unchangedbinaries. P3source/report18unsharedpaths and originalmaintainerfiles preserved; HEAD6a24814/indexunchanged, no commit/push/install. Androidheld/P7-before-dynamicUI/fullreferenceanalysis/publicSDKslast. Legacy missingIDs remainunverified andglobaldestructivequeue remainsopen; do not claim authenticatedsession/eventisolation.

## Previous checkpoint - P3 authorized storage gates COMPLETE

9 December: explicit maintainer approval superseded the two-policy deferral. Retained8MiB schedule store binds once at root; invalid active plans fail closed, every scheduledON revalidates native revision before dispatch, failed/uncertain/warning storage blocks Add/ON while knownOFF/retry/cancel remains. Manual controls unchanged. app.log/panic.log now bounded8MiB append-only/no prune; static warnings, lazy privacy-projected panic output. Existing owners, hardware/access/identity/WAN/history, Android and four MCP schemas preserved.

PASS35new test groups; wholeGo24/92.407s plus final5affected/17.047s, JS532/Flutter136, affectedvet/gofmt/diff, independent/root review. Same two fixed EXEs overwritten only. Current-source fake-relay live ON -> save refusal -> knownOFF; restartOFFonly; corruptAdd400/cachedGETs and full-log bytes retained. FourMCP initialize/schemas/cached/closed/EOF PASS,0extra gatewayrequests. Initial ignored-helper path failure fixed and retained, fresh profiles passed. Owned38548(initial)/17464/8220/25780 stopped, real settings/resources untouched.

**Exact resume:** P3 authorized source/automated exit gates COMPLETE; no P4 implementation started in this two-step task. Root build/p3-final-policies-baseline and same P3 report hold ownership/evidence/isolated rollback. HEAD6a24814/index preserved; these changes are uncommitted and unpushed. Next analyze P4 admission/session ownership behind compatible facades; do not repeat P3 or silently migrate real trust/credentials. Android held/P2 incomplete; P7 nativevet/race/minimumtoolchain/physical/scale gates not passed; no new dynamic UI before readiness, full NearMitra_AI_Desktop_UI analysis at that phase, public Go/Python/Android SDKs/docs LAST. No outstanding routine approval question.

## Previous checkpoint - audit/tests-only deferral (superseded)

Maintainer chose audit/tests only on9December. The consolidated relay-schedule/log-retention proposal is DEFERRED_BY_MAINTAINER; neither writer/cap/ON behavior nor log append/rotation/deletion policy was changed. Existing hardware/access/identity/WAN and all other working features preserved. Do not re-request routine approval or resume these policies implicitly.

Final safe work: active HTTP/launcher audit diagnostics omit private operator/path/error values; real settings/grants/media bytes and HTTP responses/capture/save order retained. PASS actual-handler12cases and native injected disk-full12cases; full current-source Go23/137.840s, JS532, Flutter136. Independent/root review and preservation PASS:9changedpaths/13manifestpaths,16protected/125prior source-tests, HEAD/index/exactMCP/gofmt/diff. No build/live activation/commit/push/install. Current fixed binaries remain pre-audit hardware.json build; do not claim current-source live validation. Baseline vet6/UIvet5 FAIL/raceBLOCKED retained.

**Exact resume:** Authorized audit/tests work COMPLETE. P3 overall IN_PROGRESS because required schedule-recovery/log-retention exit items were explicitly deferred. Evidence/beforecopies/scoped rollback root build/p3-closure-baseline and top P3 report. No pending question to repeat. Await future explicit instruction before changing deferred compatibility policies; ordinary continuation permits independent safe work only. No P4 transition or false phase closure. Android held/P2 incomplete, P7 before dynamic UI/full NearMitra_AI_Desktop_UI analysis, public SDKs/docs LAST.

## Previous checkpoint — approved hardware.json writer PASS

9 December: hardware.json ONLY now uses one root-bound retained ordinary-local native8MiB store before Manager first load. Repository/Used protect late/repeated/bypass binding; composition path remains fixed through Manager init. Shared legacy fresh-zero JSON and unbound adapters retained. Invalid/pending/unsupported/oversized reads block writes without repair/fallback. Proven commit publishes config/scale revision; exact guarded cleanup warning HTTP200/static notice+latch; failed/unknown400 retains cache. Oversized candidate preflight touches no store and permits correction. No schedule/control/scale-route/permission/MCP/dependency change.

PASS23focused/77cases/0skip, fullGo23/111.373s, JS532, Flutter136, root+IoTvet/gofmt/diff. Independent source review PASS; initial test-only empty-path oracle FAIL corrected with evidence retained. Current desktop0259EF638C87391F94598F6D7F505984B189A0D4DC013F2B01B3FCCC944FCD3B/MCP E934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE unchanged. Actual corrupt UI refusal, native success/read-only failure/blocked retry/restart and final allowed-profile UI/fourMCP/closed PASS. QA allowlist setup failure corrected without weakening guard. Owners18204/35820/28948/18636 stopped; real data/resources untouched.15ownedpaths/16protected/120prior source-tests/HEAD/index/schema preserved. Existing vet6/UIvet5/race debt remains.

**Exact resume:** P3 IN_PROGRESS. Hardware-only slice complete; do not repeat approved access/identity/health/gateway work. Evidence/scoped rollback root build/p3-gateway-recoverable-baseline and same P3 report. Next safe action: inspect relay-schedule durability/recovery against actual OFF obligations and P3 exit gaps; no schedule cap/native policy, ON/OFF/cancel/retry semantics or real recovery authorized by this hardware-only decision. Audit/retention/structural/aggregate and DB decisions remain independent. Android held/P2 incomplete; P7 before dynamic UI/full NearMitra_AI_Desktop_UI analysis; public SDKs/docs LAST. No commit/push, extra EXE copies or owned app left. Cleanup removed 618 disposable task/browser files/38,867,442bytes without following links.

## Previous checkpoint — passive IoT storage health PASS

9 December: existing gateway/schedule owners observe last file operation/outcome/time/static notice under their locks; coherent cached snapshots and compatible observation-returning action facades feed optional existing-route headers/UI text. Exact JSON/status, old APIs, file policy/writer, Add rollback/Cancel RAM/Run ignored-save/control behavior unchanged. Validation/control-only failures produce no observation/header; observed empty clears UI notice, absent preserves it. No new route, permissions, provider requests, poller or MCP field.

PASS10Go/24subcases/20new JS; fullGo23/102.259s, JS532, Flutter136, IoTvet/gofmt/diff. Independent review caught/fixed prevalidation-lock regression and re-reviewed PASS. Built malformed-profile UI:1explicit empty-settings save,6cachedGETs,0physical reads/0unrequested actions; config clears while schedule warning stays. Same fixed desktopA872EEBA1C6D2C002F8047233E88BCEB9DDF567CA575A216BFCF85A2B35850BF/MCP E934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE unchanged; normal UI/fourMCP/closed PASS. Owned26424/28448 stopped, protected files/normal profile preserved.12ownedpaths/16protected/116prior code-tests/HEAD/index/schema retained. Existing vet6/UIvet5/race debt unchanged.

**Historical resume (superseded above):** P3 IN_PROGRESS. Passive health complete; root build/p3-iot-health-baseline and same P3 report have beforecopies/tests/UI screenshots/scoped rollback. Next concrete decision: hardware.json-only retained recoverable ordinary-local writer,8MiB encoded cap, correct main/Manager once-only injection, existing cache/scale/control behavior preserved. Proposal in P3 report requires separate compatibility approval before implementation; no policy code yet. Exclude relay-schedules.json/control/retry/permission policy, real data repair/migration, retention/deletion, DB/dependencies. Other safe analysis may continue; Android held/P2 incomplete, P7 before dynamic UI/full NearMitra_AI_Desktop_UI analysis, public SDKs/docs LAST. No commit/push or owned app left. Cleanup removed 618 disposable task/browser files/38,822,879bytes without following links.

## Previous checkpoint — approved standalone adapter identity PASS

9 December: identity.dpapi ONLY for shared standalone host uses one retained recoverable64KiB/current-user DPAPI store through adapterhost.Run -> newHostedAdapter -> NewAdapterServerWithIdentityStore. Genuine absence alone generates identity; invalid/pending/partial/special/stale data never replaces it. Exact existing identity checks and Pair/revoke/reset save-before-publication preserved. Known runtime commit warning applies proven state, blocks later saves and emits one static host stderr notice outside request lock; unresolved startup warning refuses before listen. Desktop access/bundled/WAN/IoT policies, legacy constructors, wire/MCP and dependencies unchanged.

PASS14focused/66cases/0skip, full offline Go23packages/88.917s, JS512, Flutter136, affected vet/gofmt/diff. Actual host temperature/job factories and Run negative subprocess paths PASS; generated pinned loopback TLS one read22.5/3metadata/4cached snapshots/no extra reads. Fixed desktopAEB6B561B34E4CD8D2B88271EAF4F6E3E340B9EA1224949EBCF6A14AA41F82F0; MCPE934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE unchanged. Owned37700 built UI/fourMCP/closed PASS; stopped/config-WAN-history unchanged.12ownedpaths/16protected/112prior code-tests/HEAD/index/schema preserved. Root review; existing vet6/UIvet5 FAIL/raceBLOCKED retained.

**Historical resume (superseded above):** P3 IN_PROGRESS. Identity-only slice complete; source/test/build/live evidence, beforecopies and isolated rollback in root build/p3-identity-recoverable-baseline and the P3 report. Do not repeat completed access/identity gates. Next independent action: inspect remaining IoT health/recovery and audit/retention/structural/aggregate exit gaps; do not apply native writer restrictions, change durable control/permission semantics, select deletion/DB/dependencies or migrate real data by implication. Failed adapter revoke/reset still leaves prior access, explicitly preserved/tested. Android held/P2 incomplete; P7 before dynamic UI/full NearMitra_AI_Desktop_UI analysis; public SDKs/docs LAST. No owned app remains; no extra EXE copies, commit or push. Cleanup removed 336 disposable task/browser files/20,293,029bytes without following links.

## Previous checkpoint — approved desktop access storage PASS

9 December: external-extension.dpapi ONLY now uses the retained ordinary-local recoverable store/current-user DPAPI/existing64KiB ciphertext format, through actual UI -> NewWithStores -> one ExternalManager. Bundled8KiB/access64KiB factories stay separate; legacy constructors/adapter identities unchanged. Invalid/pending/unsupported inputs supply no saved grant; no fallback/automatic repair. Pair remotegrant/save/enable and Remove RAMcancel/save/remoteRevoke order preserved. Known commit warning HTTP200/static existing notice; failed/unknown400. Failed removal is not durable or remote revocation.

PASS19focused/64subcases, wholeGo22/100.885s, JS512, Flutter136, extensionsvet. Final wording-only correction rechecked six affected packages/18.687s and same fixed builds. Desktop SHA5C0C8C22A623E747FA800F21118E696C7290056878B056608FD67AFA99958872; MCP E934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE unchanged. Native clear-save/readonly/restart/pending UI plus normal Workspace/Agent/chat/fourMCP/closed checks PASS, synthetic WAN-OFF only. Final owners stopped/config-WAN-history unchanged.13ownedpaths/16protected/105prior code-tests/index/HEAD/schema preserved; root final review. Existing vet6/UIvet5 FAIL and raceBLOCKED remain.

**Historical resume (superseded above):** P3 IN_PROGRESS. Access-only evidence/rollback in MILESTONE_23_P3_STORAGE.md and root build/p3-access-recoverable-baseline. Earlier pending access proposal superseded by explicit approval and implementation. Next exact decision: standalone host identity.dpapi-only ordinary-local recoverable writer proposal is ready in the P3 report; await distinct compatibility approval before implementation. Both commands share adapterhost.Run -> NewAdapterServer -> typed legacy identity repository. Existing failed-revoke RAM grant semantics must remain unchanged; other safe audit analysis may continue. Real grants/migration, retention/deletion, DB/dependencies need their own decision. Android held/P2 incomplete; P7 before dynamic UI/full NearMitra_AI_Desktop_UI analysis; public SDKs/docs LAST. No commit/push, real hardware or unowned process changes.

## Previous checkpoint — protected-record size parity PASS

9 December: protectedSave rejects DPAPI ciphertext outside the existing64KiB reader range before parent/stage/publication; shared private constant, reader errors/absence/JSON/crypto/path/caller behavior unchanged. No new location/credential/grant policy. Native RED3groups then GREEN4tests/2cases/noSKIP; measured fitting65,526 versus refused65,542cipherbytes despite plaintext below64KiB. Existing native/read/typed-repository/absence contracts preserved. Normal current records small; no normal pairing exploit or pre-encryption RAM bound claimed.

WholeGo22/91.229s, JS512, Flutter136, extensionsvet/gofmt/diff/review PASS. Same fixed desktopC3E698B2794A4A2C7F140F7E400C002CEE19F0C789CE2E4DF130B67E9E4A4F84/MCPE934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE builds; current owned WAN-OFF22000 UI/300rows/fourMCP/4cachedreads/0newUIactions/closed unavailableEOF PASS; owned process stopped/config-WAN-history unchanged.6ownedpaths/16protected/107prior code-tests/index/HEAD/schema retained. No real credentials/resources, standalone adapter rebuild, dependency, commit or push; nativevet6/UIvet5 baseline/raceBLOCKED remain.

**Historical resume (superseded by current checkpoint):** P3 IN_PROGRESS; completed parity/trust/IoT/profile gates need no repetition. Next concrete proposal in MILESTONE_23_P3_STORAGE.md → “desktop external-access record only”: recoverable ordinary-local external-extension.dpapi store at existing64KiB, unchanged DPAPI/JSON and remote Pair/Remove order, known commit warning consumed through existing PreferenceError/HTTP200 versus failed/unknown existingHTTP400. Actual composition is UI -> Manager -> ExternalManager; create once with two role-specific factories, never load legacy then replace. Await explicit compatibility approval before implementing supported-location/recovery changes; WAN approvals do not extend to this record. Exclude adapter identities/keys, real migration/grants/protocols/WAN/IoT/DB/retention/dependencies. Independent safe analysis may continue. Android held/P2 incomplete, P7 before dynamic UI/full reference analysis, public SDKs/docs last. Evidence/scoped rollback root build/p3-protected-size-baseline; test app closed and fixed outputs retained.

## Previous checkpoint — approved WAN trusted-file containment PASS

9 December: wan_trusted.json ONLY now uses one main-bound lazy guarded ordinary-local store/8MiB encoded ceiling, shared legacy codec and existing native recovery/CAS algorithm. Nil/invalid/partial/pending/special/oversized reads do not publish new saved trust; failures stick without fallback/retry/repair. Known commit+cleanup warning remains committed. Existing RAM-first Add/Remove/backend/re-import/preference/WAN-startup semantics unchanged. Optional static trust health in existing state/action headers and escaped WAN notice/toasts; healthy bodies/statuses and four MCP schemas exact.

PASS16tests/53subcases/noSKIP; wholeGo22/100.446s, JS512/46files, Flutter136, WANvet/gofmt/diff/preservation. Current fixed desktopCE673A2A471871289C31E170257386393A25AFE212ADF7A56AF983C8C062EC24/MCPE934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE built; same two names, MCP unchanged. Normal owned18076 UI/300rows/all4MCP/4cachedreads/0newUIactions PASS; separate actual warm-readonly removal preserves file while removing RAM peer, header/visible persistent notice PASS; restart restores old saved peer. Fake2DELETE503+3GET re-import limitation explicitly preserved. All owned processes stopped, config/WAN/history/fixturebytes retained; no remote-deletion/authentication/deployed certification.

16ownedpaths/16protected/96prior code-tests/index/HEAD/schema retained; evidence and isolated rollback root build/p3-wan-trusted-baseline. No new dependency/commit/push/real grants/credential migration/Android change. Existing nativevet6/UIvet5 FAIL baseline, raceBLOCKEDCGO0/no compiler, hardware/deployed/Go1.23 NOT RUN.

**Exact resume:** this approved trust-file slice is complete; do not repeat its tests or ask again for its scope. P3 remains IN_PROGRESS. Next inspect protected extension access/adapter-identity save/read boundaries, especially existing64KiB reader versus write behavior, and choose the smallest source-backed follow-up. Before editing, capture new owned beforecopies and distinguish safe format-parity containment from new path/recovery/credential/grant compatibility policy; the latter still requires explicit approval. No real keys/data, automatic repair/migration/deletion, DB/dependency or backend-auth changes. Android held/P2 incomplete; P7 before dynamic UI/full reference-folder analysis; public Go/Python/Android SDKs/docs LAST. Current test app closed; serialize fixedIPC regression/live checks and keep same two build outputs.

## Previous checkpoint — typed IoT persistence repositories PASS

9 December: active hardware/schedule functions use private typed stateless repositories with per-call test seams. Existing owners/locks/Path/scale revision/codecs/full-backing warm decode/staged writer and all relay/Add/Run/Cancel behavior preserved; no new recovery/file policy or namespace. New9tests/29cases/noSKIP and all IoT fixtures PASS. WholeGo22/90.869s, JS485, Flutter136, IoTvet/gofmt/diff/preservation PASS. Initial test-only capacity assumption failure retained and corrected; independent source/test review PASS.

Same fixed desktop305C2F516398E7DFB9212A01EF389C3BF4A5360303F977F839FE91A569B83439/MCPE934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE builds PASS. Actual WAN-OFF22928:2config saves/restored original, scratch hardlink preserved,0fake gateway reads/tare/control, empty schedule GET/no file; built UI/300rows/four exact MCP tools/4cachedreads/0newUIactions/closed unavailableEOF PASS. Owned desktop/browser/MCP stopped; config/WAN/history unchanged.9ownedpaths/16protected/97prior code-tests/index/HEAD retained. No commit/push/install/real settings or hardware. Nativevet6/UIvet5 baseline/raceBLOCKED remain.

**Exact resume:** P3 IN_PROGRESS; do not repeat completed WAN/profile/IoT seams. Next concrete compatibility proposal is MILESTONE_23_P3_STORAGE.md → “Next compatibility proposal — WAN trusted-device file only”: retained ordinary-local recoverable wan_trusted.json writer/8MiB role ceiling plus honest local health in existing WAN UI. Await explicit maintainer decision before implementation; existing preference approval is insufficient. Preserve RAM-first/backend behavior and demonstrate remote re-import limitation with fake backend; no durable-revocation/authentication claim. Exclude keys/grants/identity/IoT policy/retention/DB/Android expansion. Independent authorized analysis may continue. Android held/P2 incomplete, P7 before dynamic UI/reference-folder analysis, public SDKs/docs LAST. Evidence/scoped rollback root build/p3-iot-repository-baseline; current test app closed.

## Previous checkpoint — profile audit privacy

9 December: PASS. Two active profile update/reset success diagnostics are static; complete profile values, canonical JSON/HTTP/save ordering and asynchronous rescan preserved. Private per-call rescan seam, real temporary config files and mocked discovery only. RED5success failures -> GREEN1/13cases/noSKIP. PASS five affected Go packages/21.627s; JS485 PASS; earlier wholeGo22/Flutter136 retained. UIvet5 known baseline FAIL/raceBLOCKED remain. PASS same two fixed names/1.911s; desktop46E5773DF13A1EEDFC44A99F9F55032D1362EE746A002B2FAE293E51CBDC8E90; MCPE934739C0A386A8ACB89080137AE86CB43515733D49F371267CA6A79FE6831DE unchanged from WAN slice. PASS actual WAN-OFF built UI,300rows/four exact MCP schemas/4cachedreads/0newUIactions; closed desktop unavailable/clean EOF; owned process stopped, config/WAN/history unchanged.

6ownedpaths/16protected/97prior code-tests, empty index/HEAD/schema/gofmt/diff PASS. Beforecopies/test logs/scoped rollback root build/p3-profile-audit-baseline. Installed app reopened during affected-test preflight; no unowned process was stopped. No real profile changes/media/hardware, dependency, commit or push.

**Exact resume:** profile gates PASS; do not repeat completed checks. Owned desktop5036/browser/MCP stopped after exact ownership and unchanged config/WAN/history checks; maintainer closed installed app. Continue the private typed IoT repository seam (hardware/schedules), preserving current codecs/owners/staging/error/control behavior. No ordinary-local policy/cap/retention/trust/credential expansion. WAN-only gate already PASS; do not repeat. P3 IN_PROGRESS, Android held/P2 incomplete, P7 before dynamic UI/full reference-folder analysis, public SDKs/docs LAST.

## Previous checkpoint — approved WAN preference recoverable writer

9 December: PASS. Maintainer approved wan_config.json ONLY: ordinary-local recoverable writer, retained owner/revision,8MiB encoded ceiling. Main binds before Init; shared codec/defaults, worker commit ordering and RAM OFF/privacy remain. Optional static local error/warning appears in existing WAN view; healthy/MCP/adapter schemas preserved. Parent lexical validation was corrected after a retained failing fixture; no generic-factory I/O or trust-file policy expansion.

Focused17tests/54subcases, JS485/45files, Flutter136 and config/WANvet PASS. PASS full offline Go22 packages/102.028s. PASS five owned current-source desktop runs: healthy OFF/privacy publication, restart, pending barrier, oversized8MiB+1 and readonly refusal; local API remains available, rejected bytes/marker preserved. PASS actual built UI, exact four MCP schemas, four cached reads/no new resource actions, paged300rows; desktop-closed unavailable/EOF PASS. Same fixed desktop/MCP builds PASS, no extra executable names.16protected/85prior code-tests/index/HEAD/schema/gofmt/diff checks PASS. No commits, installs, real settings/keys or physical activation.

**Exact resume:** WAN-only gate passed; do not repeat its completed tests. All owned desktop/browser/MCP processes stopped; installed app was closed by maintainer. Continue the next independent safe P3 active-profile audit redaction: two raw name/emoji success sinks in registered profile update/reset handlers; preserve real profile values/HTTP/save ordering and LAN rescan, test with synthetic config and injected rescan only. Do not extend preference policy to trust/grants/identity. Current evidence/scoped rollback root build/p3-wan-recoverable-baseline. P3 remains IN_PROGRESS; Android held/P2 incomplete, P7 before dynamic UI/reference-folder analysis, public SDKs/docs last. Preserve original failures/all earlier slices. Full nativevet baseline6/raceBLOCKED remain.

## Previous checkpoint — protected absence classification PASS

8 December: only protectedLoad's Open-notexist branch now checks canonical Lstat. True absence retains original NotExist/first-use; existing or uncertain leaf returns static non-wrapping error, preventing automatic identity replacement. DPAPI/Save/normal reads/valid links/explicit Pair/Remove/grants/protocols unchanged. Supported by existing P3/ADR no-regeneration mandate, no ordinary-local expansion or auth rewrite.

Native RED danglingidentity/access2of4fail → GREENall4tests/2subcases/noSKIP. True missing parent/leaf creates temporary identity normally; valid link preserves generated fingerprint/bytes; brokenlink retained, target absent/no saved identity/stage; disabled cached read0transport calls. Fresh full affected root/extensions/capabilities/UI/MCP packages29.518s, JS471/44files and extensionsvet/gofmt/diff PASS; prior wholeGo22/Flutter136 retained for unchanged files. Native modulevet6/UIvet5 baseline, raceBLOCKEDCGO0/no gcc remain.

Same fixed desktop8F05F531A10D276F1DD81C188AA3C31730DD5ED46A4B9177B10E6DBD33F9A00A/MCP8D61DDEED326238BDC14B6CBA1D7D97E7B7C2855ADB821BFF576C1BF68C34F64 built. Actual owned WAN-OFF9316 under generated bad access link: enabledfalse/visible loadfailure/link preserved/target absent/GETmetadataonly. UI/300rows/one merge+write/four exactMCP/4cachedreads/0unrequestedUIactions and closedunavailableEOF PASS. Ownedstop preserved config/WAN/history; only verified generated testlink removed after exit. Existing adapterEXE/deployed source not rebuilt/certified; no real keys touched.

6ownedpaths/protected16/prior86 code-tests/index/HEAD retained; beforecopies/evidence/scopedrollback root build/p3-protected-absence-baseline. Physical/deployed/realprofiles/UNC/EFS/Go1.23 NOT RUN; no commit/push/install/Android change. This is point-in-time leaf classification, not parent/race/CAS/hostile-directory protection; explicit save and durable-revocation gaps remain.

Historical checkpoint above superseded by the approved WAN preference implementation and current resume pointer at the top. Earlier protected-absence evidence remains preserved.

## Previous slice plan — protected-file absence must be established

P3/R07+ADR-M20-005 already prohibit silent identity regeneration from damaged state. Review found protectedLoad forwards Open-notexist for an existing dangling canonical symlink; NewAdapterServer treats it as first use and can replace it with a fresh identity. Two independent read-only reviews classify this as bounded containment within existing authority, not a new authentication/location policy. Beforecopies root build/p3-protected-absence-baseline.

Reproduce on temporary native files; classify only Open-notexist using Lstat of canonical leaf. Return original error only on confirmed Lstat absence; existing/uncertain leaf returns static non-wrapping error, preserving link and preventing automatic regeneration. Valid symlinks, genuine missing leaf/parent first-use, DPAPI/Save/explicit Pair/Remove, grants/namespaces/protocols and ordinary-local policy unchanged. No parent-link/TOCTOU/CAS/hostile-directory guarantee. Native key generation only temporarytestdata; no adapter listener/network/hardware/real identity.

Focused true/broken/valid-link+access-loader tests, affected full extensions/capabilities/UI/MCP/root packages, crypto/protocol golden preservation, fresh vet/diff/build and serialized read-only currentUI/MCP smoke. Current fixed outputs only; no real settings migration or automatic repair. Keep raw failure bodies/retention/other grants out of scope; P3 remains IN_PROGRESS.

## Previous checkpoint — print audit payload projection PASS

8 December: registered gate-pass handler delegates unchanged receipt/send logic through a private per-call sender; success audit is static “[PRINT] Gate pass sent to configured printer.” Farmer/crop/weight and forged multiline input remain only in receipt, not this audit. Receipt bytes/framing, IP/port9100, one send, validation, success JSON and existing502 provider error body unchanged. No new route/state/permission/provider/SDK/transport.

RED1of3successgroup → GREENall3tests/12subcases; full affected desktoproot/UI/IoT/MCP packages15.598s and JS471/44files PASS. Immediately prior wholeGo22/Flutter136 gate retained for unchanged modules/Android; not rerun for this log-only patch. Fresh UIvetFAIL5 known native unsafe pointers (unchanged source/subsetofmodule6), no suppression/new warnings; raceBLOCKEDCGO0/no gcc. Independent final source/test review PASS.

Same fixed desktop1DF398DB3A8FD01DAB82A13C7A414D7AF5FF1C5D5538002ED62EF22CBF0F1DFE/MCP8D61DDEED326238BDC14B6CBA1D7D97E7B7C2855ADB821BFF576C1BF68C34F64. Owned WAN-OFF26216 read-only UI/300rows/one merge+write/4exactMCP/4cachedreads/0unrequestedUIactions, closed unavailable/EOF PASS. No live print request. Config/WAN/history unchanged, owned process stopped.6ownedpaths/protected16/prior84 code-tests/index/HEAD/gofmt/diff preserved; evidence/beforecopies/rollback root build/p3-printer-audit-baseline. No extra EXE names or commit/push/install.

**Exact resume:** P3 IN_PROGRESS. Do not repeat completed IoT/bundled/print-audit slices. Remaining audit sinks, retention/structural/aggregate budgets, legacy WAN/trust/protected durability and IoT runtime persistence/health require scoped evidence; numerical policies/deletion/ordinary-local expansion/durable permission or identity changes/DB choices need separate concrete approval. This print slice preserves raw HTTP failure body and does not prove physical printing; physical/deployed/IPv6printer/powerloss/Go1.23 NOT RUN. Android held/P2 incomplete; P7 before P8/full reference-folder analysis; public SDKs/docs last. No owned test app remains; full fixed-IPC tests and live desktop must stay serialized.

## Previous slice plan — receipt payload stays out of audit logs

P3/R21 active handleIOTPrintGatepass currently duplicates farmer/crop/weight into Activity Logs; renderLogs only displays escaped strings, no parser/action dependency found. Root beforecopies build/p3-printer-audit-baseline. Extract a directly consumed private print-sender seam without changing behavior, reproduce privacy failure with mocked sender, then replace only successful print audit with a fixed outcome. Preserve complete receipt bytes/target/port/one request, validation, response status/JSON, failures and existing transport/authority; no new endpoint, permission, command, provider activation or storage policy. Failed prints must not log success. Error response redaction and other logs remain outside this increment.

Focused injected-provider tests cover receipt conservation, hostile/newline/large names, validation/method/no-send, failure after success and zero actual TCP/hardware. Source review, final relevant/full regression and same fixed builds/UI/MCP smoke only; do not print on physical or fixture TCP printer. Update same phase documents/risk and scoped rollback, preserve all prior IoT/bundled/security work. P3 stays IN_PROGRESS.

## Previous checkpoint — IoT saved-state safety PASS

8 December: hardware.json and relay-schedules.json saves now reserve exclusive random same-directory stages through one private helper; pre-existing .tmp paths/hardlink targets untouched. Existing path/parent policy, JSON, requested0600, mutexes, RAM/ScaleRevision and ON/OFF ordering preserved. LoadRelaySchedules stages a private full-backing-copy decode and publishes only nil error, preventing cold/warm type-error prefixes from becoming runnable. Valid warm JSON inheritance/null/empty/duplicates/unknown fields and selected path timing remain legacy compatible.

RED staging5of6/loader2of3 reproduced on temporary fixtures; GREEN all9newtests/22subcases with0real network/hardware. Final wholeGo22packages133.927s, JS471/44files, Flutter136/12.695s, IoTvet/gofmt/diff PASS. Independent final source/test reviews PASS. Earlier staging-only Go120.512s retained; prior transfer AccessDenied cause remains open, no new failure this slice.

Same fixed desktopEC3BBD0C0326516CB84E917E8237BC2741B78F9403541CE18BE388C25D22BE50/MCP8D61DDEED326238BDC14B6CBA1D7D97E7B7C2855ADB821BFF576C1BF68C34F64. Owned WAN-OFF5792 actual authenticated config saves2 preserved generated hardlink bytes/identity, exactJSON/RAM and restored original fixtureconfig;0gateway/read/tare/control requests. Actual UI/300rows/one merge+write/four exact MCP tools/4cachedreads/0unrequested UI actions and closed unavailable/EOF PASS. Owned desktop stopped; config/WAN/history unchanged. No extra executable names.

10ownedpaths/protected16/prior79 source-tests retained; index empty/HEAD unchanged. Evidence/beforecopies/scopedrollback root build/p3-gateway-staging-baseline; same P3 report updated. Nativevet6FAIL baseline/raceBLOCKEDCGO0/no gcc remain; Go1.23, physical/deployed/lowdisk/powerloss NOT RUN. No commit/push/install/Android/migration or grant/identity/WAN policy change.

**Exact resume:** P3 IN_PROGRESS. Do not repeat bundled writer/IoT staging/atomic-load work. Remaining: retention/audit/structural/aggregate budgets, legacy WAN/trust/protected grant+identity durability and broader IoT failure health. Same-dir stage is not recoverable/CAS; RunRelaySchedules ignored persistence errors, Cancel RAM-first/provider-under-lock and warm missing-field inheritance remain explicit. Ordinary-local restrictions, durable permission/identity semantics, numerical retention/deletion and DB selection still require concrete separate compatibility authority. Safe next work must use temporary/mocked evidence, not physical operations or automatic repair. Android held/P2 incomplete; P7 before P8/full reference-folder analysis; public SDKs/docs last. No owned test app remains; keep full Go and live fixed-IPC checks serialized.

## Previous slice plan — IoT configuration staging ownership

Next compatible P3/R07 increment: actual /api/iot/config -> SaveGatewayConfig reuses hardware.json.tmp with truncating WriteFile; active persistSchedules repeats the same bug for relay-schedules.json.tmp. Fix this identical staging issue in both IoT JSON writers through one small private helper. Preserve validation, parent/path policy, legacy canonical JSON, mode0600, global locks, RAM/ScaleRevision publication and existing ON/OFF schedule/failure semantics. Use exclusive random same-directory staging, checked write/sync/close and owned cleanup before existing rename. No native restrictions, caps, grant/identity/WAN/DPAPI/store policy or hardware/network behavior change. Do not delete pre-existing fixed tmp artifacts.

Beforecopies root build/p3-gateway-staging-baseline. Reproduce sentinel/hardlink damage RED using temporary files, then focused success/rename-failure/serialized-save GREEN and existing IoT regressions; full offline Go/JS/Flutter, affected vet and source/protected diff review. Reuse same fixed binaries and serialized synthetic WAN-OFF UI/MCP/config-save proof with0gateway reads; no actual hardware/settings. Update same report/status/decisions/risk and isolated rollback. P3 remains open; broader durability/retention decisions not implied.

Review followup before final gate: LoadRelaySchedules currently decodes directly into live Items and NewManager ignores its error before starting the timer loop. A valid JSON array with a field type error can therefore publish incomplete runnable rows. Reproduce with temporary saved arrays and a mocked HTTP transport; decode into a private candidate and publish only on nil error. Preserve selected Path/missing/null/empty/valid schema/errors and old cache on failure; no new validation/cap/stickiness/scheduler policy. Original schedule.go beforecopy already scopes this hunk. Initial staging-only fullGo22PASS120.512s/JS471/Flutter136/vet is retained; rerun final required Go checks after the loader fix before any live launch.

## Previous checkpoint — approved bundled preference recoverable writer PASS

8 December: approved extensions.json-only writer is wired through actual UI composition. New guarded repository retains one native revision/store with shared8192-byte bound; existing v1 bytes/explicit enable/RAM disable unchanged. Only nil-error committed result establishes save; committed cleanup warning applies saved choice, HTTP200/static warning, blocks later saves. Uncertainty/error cannot enable a disabled extension; explicit Disable cancels/discards in RAM even on failed save. No parent creation, fallback or automatic recovery; other grant/identity/WAN/DPAPI stores unchanged.

PASS18 new tests/45subcases incl actual HTTP composition, native8KiB/pending/CAS/locked/hardlink/symlink and late-provider lifecycle. Final fullGo22packages112.677s, JS471/44files, Flutter136/13.267s, affectedvet/gofmt/diff. Initial fullGo FAIL110.903s unmodified transfer folder rename AccessDenied;10 isolated repeats+whole rerun PASS without source changes. Original log retained; root cause unresolved, not claimed transient/AV/fixed. Independent final source/test review PASS.

Same fixed desktop027D5A52FD71944110769ABAE81719DC8870FD4B5D576AFA60EBB5237C8B19D5/MCP8D61DDEED326238BDC14B6CBA1D7D97E7B7C2855ADB821BFF576C1BF68C34F64 built. Owned WAN-OFF1096/24200: SIMULATED22.5degC, offline stale, pending Disable/read403, enabled survives actual restart without restoring readings/session; final disabled/no pending artifacts. Both UI gates/300rows/one merge+write/four exact MCP schemas/4cached reads each/0unrequested UI actions, closed unavailable/EOF PASS. Owned processes stopped; config/WAN/history unchanged. No extra executable names.

13ownedpaths, protected16/prior70 source/tests preserved; index empty/HEAD unchanged. Same phase report and root build/p3-bundled-recoverable-baseline hold logs/failure/beforecopies/ownership/scoped rollback. Nativevet6FAIL baseline/raceBLOCKEDCGO0/no gcc remain. Go1.23, real UNC/EFS, powerloss, physical/deployed/real migration NOT RUN. No commit/push/install or Android change.

**Exact resume:** P3 IN_PROGRESS. This specific bundled preference approval is implemented; do not repeat or expand it to grants/identity/WAN. Next inspect residual audit/retention/structural budgets and trust/identity writer failure semantics, with concrete evidence and scoped compatibility proposal before durable-policy/ordinary-local restrictions, numerical deletion/retention or DB choices. No automatic migration or recovery/marker deletion. Legacy New still available for compatibility; production UI uses guarded factory; external sidecar initialization unchanged. Android held/P2 incomplete; P7 before P8/full reference-folder analysis, public SDKs/docs last. No owned test app remains; keep full regression and live IPC checks serialized.

## Previous slice plan — approved bundled preference recoverable writer

8 December: maintainer approved ordinary-local recoverable storage only for bundled extensions.json. Beforecopies root build/p3-bundled-recoverable-baseline. Inject existing localfile.Store through actual UI composition with explicit8192-byte native bound; preserve legacy New/newManager fixtures and all other stores. No parent creation, fallback, grant/identity/DPAPI/WAN/retention/DB change. V1 and explicit enable/RAM disable/cancellation stay. Only nil-error Committed establishes save; committed cleanup warning applies saved choice with static existing preference_error, then blocks writes; uncertain/error data cannot enable. Native read failures preserve evidence/no retry; successfully read invalid JSON remains repairable only by explicit enable as before.

Implement focused synthetic outcome tests +actual temporary native bound/pending/stale/hardlink/locked/refusal/restart; existing staging/regression tests retained. Review final composition, run focused/full offline Go/JS/Flutter/affected vet/diff; reuse same fixed binaries and serialized synthetic WAN-OFF UI/simulator/restart/MCP gate. No physical resources or user profiles. P3 remains IN_PROGRESS; other phase/approval holds persist.

## Previous checkpoint — P3 remaining saved-state repositories PASS

8 December: four typed ports now consumed by WAN trusted-list, bundled enabled preference, protected external access and adapter identity. Current managers keep sole state/approval/epoch ownership; default adapters retain existing paths/codecs/limits/staging/DPAPI and old failure semantics. Detached rows/key buffers; failed repository load cannot contribute a saved grant. No new permission policy, transport, backend, dependency, schema, Android or migration.

PASS20 new tests +3 existing protected-file tests; full Go22 packages105.274s, JS471/44files, Flutter136/12.349s, affected vet/gofmt/diff. Existing private preferences type name restored after compile check. Restricted Flutter startup blocked before test execution; rerun with existing cache PASS. Independent read-only final source review PASS.

Same fixed desktopA7C0A0BB25F68D87BCB9F3B665A865B1847199520AE452C294B0E7029784FFE5; MCPB3CE8CA3FAE14EFFEE1EB0A40553FA23AB3968D44977FA99BE2819B8739F8773. Owned synthetic WAN-OFF15828/19572: SIMULATED22.5degC, offline stale, pending Disable discarded/read403, enabled preference survived actual restart without restoring readings/session. Both UI checks300rows/one merge+write, four exact MCP tools/4cachedreads each/0unrequested UI actions PASS; closed unavailable/EOF PASS. Config/WAN/history unchanged; owned processes stopped. Installed app was closed by maintainer before full regression/live checks; suites and live app never overlapped.

14ownedpaths/protected16/prior63 source/tests preserved; index empty/HEAD unchanged. Report, evidence, beforecopies, scoped rollback and exact logs: MILESTONE_23_P3_STORAGE.md and root build/p3-remaining-repositories-baseline. Prior full nativevet6FAIL/raceBLOCKEDCGO0/no gcc remain; Go1.23/physical/deployed/powerloss/real migration NOT RUN. No extra executable names or commit/push.

**Exact resume:** P3 IN_PROGRESS; do not repeat these repository/restore/allocation slices. Concrete next proposal in MILESTONE_23_P3_STORAGE.md → “Next compatibility proposal — bundled enabled preference only”: extend existing recoverable ordinary-local writer policy only to extensions.json, retaining8KiB/v1 and explicit enable/RAM disable; reject UNC/linked/EFS/pending/stale setups. This compatibility decision is pending; no new production implementation for it. Other grant/identity/WAN stores, retention/deletion/DB and real migrations excluded. Silent WAN save errors and failed durable revoke behavior remain explicit. No actual user profiles, repair or automatic migration. Android held/P2 incomplete, P7 core gate before P8/full reference-folder analysis, public Go/Python/Android SDKs/docs last. No owned test desktop remains.

## Previous slice plan — P3 remaining saved-state repositories

Beforecopies root build/p3-remaining-repositories-baseline. Extract consumed typed ports behind existing WAN trusted-list and extension preference/access/adapter-identity reads/writes. Preserve one current state owner; legacy JSON/null/absence/default rules, exact identity/pin/token/grant namespace, versioned manifests and existing error/disable/revoke/epoch behavior. Keep underlying random-stage/sync/rename and DPAPI helpers unchanged; no atomicity or durable-revocation upgrade claimed, no new read/write cap, file location/permission policy, backend, migration or fallback. Port boundaries must not leak mutable store-owned/cached arrays or pointers; use detached typed values where needed without inventing authenticated identity.

WAN and extension source edits are disjoint. Focused injected repository and actual legacy temporary-file/DPAPI parity tests, existing simulator/Lab Job lifecycle tests, no real data/backend/hardware. Root reviews exact diffs, protected crypto/protocol/schema hashes and ownership, runs full Go/JS/Flutter plus affected vet, then reuses the same fixed desktop/MCP builds for serialized synthetic UI/IPC smoke tests. Update the same P3 report/status/decisions/risk register. Numerical retention, native-writer policy expansion or dependency/DB choices still need a concrete compatibility decision; P3/P7 and Android hold remain.

## Previous checkpoint — P3 repositories/allocation/restore PASS

8 December: WAN load/save consumes typed preference repository with exact legacy JSON/absence/defaults/sticky errors/RAM OFF and writer fixtures; no atomicity/new policy/grant change. History consumes its private candidate rows, removing a second full row slice while retaining validation/attachments/bytes/revision/commit semantics. Synthetic actual native config+DPAPI+history restore at original path PASS; missing/moved/pending/stale owners fail closed. ReadAIConfig remains metadata-only.

Focused chat2/9, WAN6/18 +affected38 tests, restore4/5 PASS. Full Go22 115.857s, JS471/44files, Flutter136, affectedvet/gofmt/diff PASS. Longer overlay1000-row median allocated1,374,194→815,473B/op; timings overlap/no uniform speed claim. Added actual native guarded benchmarks:10k/2.72MB fixture load18.157ms/update42.416ms median, not peakRAM/capacity. Source-based SQLite/driver/licensing/WAL evaluation recorded, no driver selected/installed or migration.

Fixed current desktop1CE26CEF285956411173F07A93D60749EC5B81C089689F6202C5D7810258E3F3; MCPB3CE8CA3FAE14EFFEE1EB0A40553FA23AB3968D44977FA99BE2819B8739F8773. After Go, real UI300rows/one merge/write, four exact MCP tools/4cachedreads/0unrequestedUIactions PASS. Explicit local mode/OFF saves2: values unchanged, legacy JSON canonicalization130→117B; initial overly strict byte assertion corrected using read-only verification (0extraPOSTs), no production workaround. Owned WAN-OFF24412 stopped, config/history unchanged, closed unavailable/EOF PASS. Full nativevet6FAIL/raceBLOCKEDCGO0/no gcc; minGo1.23, physical/deployed/cross-user restore/powerloss NOT RUN.

11ownedpaths, protected16/prior57 source/tests preserved; same phase report MILESTONE_23_P3_STORAGE.md. Root build/p3-repositories-restore-baseline has beforecopies/ownership/slice diffs/tests/benchmarks/live/checkpoints. No extra executable names, real files/keys, Android/dependency/data migration, commit or push. Keep live app and fixed-IPC regression suites sequential.

**Exact resume:** P3 IN_PROGRESS. Do not repeat accepted storage/allocation/restore work. Remaining compatible repository boundaries are trust/grants and extension preferences/protected adapter persistence; inspect active consumers and extract one typed port without silently changing durable permission, identity, file location/size or error behavior. Preserve the existing single owner, DPAPI, write staging, tokens/epochs and MCP cache semantics. Separately prepare evidence/tests for any retention/deletion/atomic-writer policy or DB trial before asking for its specific authorization. No real restore/marker removal. Android held/P2 incomplete; P7 before reference-folder UI analysis atP8; public SDKs/docs last. No owned test app remains.

## Previous slice plan — P3 repository, owned-history allocation and restore gate

Beforecopies root build/p3-repositories-restore-baseline. Source review: every history mutation constructs a private row slice, then saveCandidateUnsafe allocates another complete slice while detaching attachments. Reuse the owned candidate only after existing JSON/size validation and before writer invocation; queries remain detached. Measure unchanged legacy benchmark plus an injected committed-store benchmark before/after; no hard RAM claim.

Extract a consumed typed WAN-preference repository with legacy file adapter. Preserve exact wan_config JSON/defaults/absence/sticky errors/RAM OFF/writeConfigFile seam and current I/O semantics; no new file policy, ceiling, atomicity/durable-grant claim or transport change. Trusted-device repository/migration remains separate.

Add synthetic-only native config/DPAPI bundle + history backup/restore conformance: same original profile works, missing records/config-only and wrong-path bindings fail closed, pending/conflicting owner barriers remain. No restore command, real files, key migration or automatic recovery. Agents own disjoint chat/WAN/new config-test files; root owns docs/integration/review. No dependency/Android/MCP/public UI change. Full Go and live fixed-IPC checks sequential, same fixed two executable paths only. Update this phase report/status/decisions/risks; P3 remains IN_PROGRESS until exit gaps are dispositioned.

## Previous checkpoint — P3 presence-log privacy PASS

8 December: one raw public-presence provider-error log now emits a fixed failure message. Actual service/client tests retain requests/payloads/private health/mode/cleanup; no network or workers. Expected RED2 hostile cases, GREEN7 cases. Fresh full Go22 packages PASS 112.055s; WAN vet/gofmt/diff PASS. JS471/Flutter136 remain the preceding unchanged-source PASS; no browser/Android edit in this increment.

Final fixed desktopC2E0528EC6F97CCD1A18E5DB68F59210CF47C61B1B948A5FF540F712C5188ED7 and MCPB3CE8CA3FAE14EFFEE1EB0A40553FA23AB3968D44977FA99BE2819B8739F8773. After Go completed, current built UI300rows128/128/44, merge1/chat-write1/unchangedskip; all4 MCP schemas/4cachedreads/0freshactions PASS. Owned WAN-OFF16896 stopped by path/start, config/WAN/history unchanged; closed unavailable/cleanEOF PASS. Production WAN/physical/deployed NOT RUN; nativevet6FAIL/raceBLOCKED retained.

Six owned paths, protected16/prior57 sources preserved; one phase report MILESTONE_23_P3_STORAGE.md. Exact beforecopies/ownership/rollback/evidence root build/p3-presence-audit-baseline; previous pagination rootp3-history-pages-baseline. No extra named binaries, dependency, real profile/key/migration, commit or push. Keep live desktop checks and fixed-IPC regression fixtures sequential. Latest top checkpoint is authoritative; historical checkpoints are preserved below.

**Exact resume:** P3 remains IN_PROGRESS. Do not redo accepted config/history/DPAPI/WAN/10GB/8MiB/32MiB/pagination/privacy slices. Review P3 exit gaps against actual code and collect measurements for whole-cache structural/decode/write/RAM, remaining active audit sinks and retention, repository/backup/restore coverage and DB need. Use synthetic files only; do not invent record/retention/deletion policy, select/install SQLite or migrate real data. Implement only a consumed evidence-backed small seam; separately propose any genuine compatibility/dependency/security decision. P2 Android hold and P7 readiness gate remain; analyze NearMitra_AI_Desktop_UI only at P8, public Go/Python/Android SDKs and full docs last. No owned app left running.

## Previous slice plan — P3 public-presence audit projection

Source evidence: syncPresenceImmediate -> public_presence Put -> FirebaseClient.Put exposes provider body/transport URL in returned error; one raw %v log can copy them into process logs. Replace only that log with a finite static failure, preserve every request, error return, health, mode, cancellation, cleanup and WAN contract. Focused actual-method tests use injected local HTTP transport for hostile status bodies/transport errors, success, private and inactive modes; no real backend. Beforecopies root build/p3-presence-audit-baseline. Preserve all pagination/metadata/credential/security paths. Run affected WAN and full offline Go plus unchanged JS/Flutter evidence, relevant vet/diff/preservation; fixed same outputs and serialized synthetic live only if justified. No new dependency/limit/data migration/Android/auth change or commit/push. P3 remains IN_PROGRESS.

## Previous checkpoint — P3 coherent row-paged history PASS

8December: actual existing authenticated state route/UI now consumes128-row pages with one locked revision+stored-offset snapshot. No partial rows enter merge/browser storage; continuation skips other providers. Atomic full assembly, generation/clear, typed health, transfers, uncertainty, old server and one legacy fallback/backoff tested. No storage format/data cap/deletion/new owner/route/dependency/Android/MCP change. This bounds rows per clone and requests per attempt, not full cache/giant row bytes/native lock wait/RAM.

PASS focused7Go +17JS; final fullGo22packages106.717s, JS471/44files, Flutter136, chat vet/syntax/diff/reviews. Fixed desktop69B0505090490C5EE10A515AA57E36826160CFD6865E09A70CB20229326E3E0B; MCPB3CE8CA3FAE14EFFEE1EB0A40553FA23AB3968D44977FA99BE2819B8739F8773. Actual owned WAN-OFF UI300rows128/128/44, merge1/chatwrite1, unchanged skipsboth; legacy/cursor/restart samebytes PASS. FourMCP schemas/4cachedreads/0freshUIactions/closedunavailableEOF PASS. Owned1148/7456 stopped, config/WAN/history unchanged. First allowlist failure fixed; overlapped live/fullGo pipe failure retained and final serialized rerunPASS. Never overlap fixed-IPC regression fixtures with a live desktop.

16ownedpaths/protected16/prior47 source/tests preserved; one phase report MILESTONE_23_P3_STORAGE.md, evidence/rollback root build/p3-history-pages-baseline. Prior nativevet6FAIL/raceBLOCKEDCGO0 remain, physical/deployed/realmigration NOT RUN. P3 IN_PROGRESS; Androidheld/P2/P7notwaived, dynamicUIaftercoregate/referencefolderanalysis atP8, publicSDKs/docs last. No commit/push/install.

**Exact resume:** do not repeat accepted storage slices. Next small P3/R21 candidate confirmed by source review: wan_service.go syncPresenceImmediate logs raw public-presence Put error including backend body/URL. Record fresh beforecopies/plan, redact only that log projection and test actual presence requests/health/private/inactive behavior with local injected HTTP transport. Do not change WAN auth/network/returns/cleanup, retention, numerical policy or data. Keep fullGo and live app checks sequential. Native/record/decode/RAM/restore/DB decisions remain open.

## Previous slice plan ? P3 coherent row-paged history snapshots

Actual server/full-client contract: /api/state -> SnapshotIfChanged clones full changed history; NearMitraChat.merge treats saved rows as complete and removes absent synced LAN rows. Therefore never merge a partial page. Implement opt-in128-row stored-order pages, revision+offset cursor (not ID/time), same existing authenticated route; continuation bypasses router/peer/provider state work. A mismatch returns restart/no rows. Keep default legacy/full/conditional outputs and MCP unchanged, storage8/32 and transfer10GB intact.

Existing UI consumes pages into one temporary snapshot and merges/persists only once after all pages match revision, offsets and total. Apply first response's other state promptly; preserve transfers, voice, generation/clear, uncertainty and local pending messages. No backend snapshot cache/session/registry. At most256 page requests per attempt; one legacy full fallback on race/invalid/failed/budgeted attempt prevents partial cache or endless restart, with5s RAM-only backoff; old servers/module-load failures retain legacy path. This is row-bounded pagination, NOT a hard response-byte/RAM bound: one valid existing row may approach32MiB; browser still ultimately owns full history. No data cap/deletion/retention/DB/new route/new UI controls/Android/dependency.

Beforecopies root build/p3-history-pages-baseline. Tests duplicate/empty IDs, stored order/time ties, append/reaction/clear/restart mismatch, health, detach/noIO, route validation/continuation, atomicclientassembly/no partial merge, fallback budgets/oldservers, generation races/transfers/uncertainty. Run relevant offline full Go/JS/Flutter, fixed current builds, synthetic multi-page currentUI/IPC/MCP live gate and diff/preservation. Read-only design review supported atomic assembly; delegated implementation/review unavailable after workspace-credit errors, so root owns implementation and finalreview. Update samephase report and continuity docs; P3 stays IN_PROGRESS.

## Previous checkpoint — P3 approved saved-metadata limits PASS

8 December: approved config8MiB/history32MiB encoded read/write bounds now consumed by actual desktop/MCP/native/repository paths; transfer10GB and existing credential8MiB remain separate. Same-handle preallocation+stream checks, pre-I/O engine write refusal, no truncate/delete/default identity. Oversized history candidate stays nonsticky with prior cache/revision; oversized saved store is unavailable/sticky. Ordinary settings preserve RAM-first revocation on failed save; explicit-key exact projected envelope preflight prevents known oversize Stage and preserves transactional refs. Existing UI gets a typed/static32MiB reason; root startup a static8MiB refusal. No new dependency/schema/route/Android/SDK.

PASS16 new Go tests +11browser cases, independent reviews; final wholeGo22packages80.288s, JS454/42files, Flutter136/affectedvet/syntax. Same fixed builds: desktopC1266C51EDAED9F612F68EFD44011346198F19D0BAC661A009B785D50AD7503B, MCPB3CE8CA3FAE14EFFEE1EB0A40553FA23AB3968D44977FA99BE2819B8739F8773. Actual synthetic history save/refusal/restart/32MiB UI and all4MCP/4cached reads each/0fresh actions PASS; hash retained. Oversized settings current app exits1/static8MiB/no runtime/defaults; actual stdio all4tools returns config-readiness unknown/audio metadata, saved tools unavailable/no writes. Owned18820/14812 stopped, refusal23608 exited; config/WAN unchanged. No real profile/resource/migration/deployed test.

25ownedpaths/evidence/selective rollback root build/p3-metadata-limits-baseline; one phase report MILESTONE_23_P3_STORAGE.md. Protected files and prior work retained, no commit/push/deps. Prior nativevet6FAIL/raceBLOCKEDCGO0 remain. Encoded limits do not bound worst-case decoded RAM/record count/nesting, full changed-history work, retention or combined disk usage. P3 is IN_PROGRESS.

**Exact resume:** approval is implemented; do not repeat these storage slices or ask for8/32 again. Next inspect consumed history pagination/order/cursor and structural decode budgeting, preserving all v1 files and legacy default/full state. No arbitrary entry-count cap, automatic retention/deletion, DB or real-data migration is authorized by byte limits. Remaining durable grants/other audit/native/provider risks stay explicit. Android held, P2/P7/core gate not waived; analyze full NearMitra_AI_Desktop_UI only at its UI phase; public SDKs/docs last. All owned test processes are closed; only fixed current binaries retained.

## Previous slice plan ? P3 approved saved-metadata limits

Maintainer explicitly approved settings8MiB (8,388,608bytes) and history32MiB (33,554,432bytes), distinct from transfer10GB. Implement fixed portable constants and role-specific bounded native operations using the existing same-handle inspector; keep legacy unlimited helpers and crypto/native publication algorithms. Extract only the existing bounded ReadAll portion into a directly consumed helper so synthetic growing-reader tests can verify the streamed cap; same-handle size/identity/ACL guards remain unchanged. Desktop startup/load/save and read-only MCP config path share8MiB; production history adapter gets32MiB, never accidental8MiB. Engine write backstop rejects oversized payload before publication artifacts. Root startup currently hides every configuration cause; add only a typed portable size-error -> fixed8MiB refusal projection, retaining generic sanitization for unknown errors and no provider startup. No dependency, file format, deletion, migration, automatic repair, fallback identity/permission, Android or MCP schema changes.

History candidate limit rejection is nonsticky, preserves last RAM/revision/disk and permits smaller explicit operations; actual oversized saved-store failure is sticky/unavailable. Ordinary config setters retain existing RAM-first/security-revoke behavior on failed save; disk unchanged. Explicit key saves remain transactional and preflight the exact projected envelope before Stage, avoiding preventable orphan records. Canonical JSON/escaping can expand a raw file: enforce final serialized bytes too. A file ceiling is not a hard whole-process RAM/time guarantee.

Own only listed config/chat/portable-limit/UI compatibility paths; root beforecopies18existingpaths at build/p3-metadata-limits-baseline. Narrow static UI limit reason uses typed backend flag, never raw error HTML. Extend the existing owned-UI QA flag only to recognize the new legitimate static limit notice; legacy default checks unchanged. Test exact/zero/+1, prefix+tail, before-I/O sparse large metadata, history>8MiB accepted, same-owner smaller retry/clear, sticky external growth, read-only MCP/no write/defaults, key/ref/permission preservation and native CAS/recovery compatibility. Focused then full offline Go/JS/Flutter, fixed current builds and owned synthetic WAN-OFF live rejection/healthy/MCP checks; no real profiles or physical resources. Update same phase report/risk/decisions/status. P3 stays IN_PROGRESS; other caps/retention unresolved, P2/Android/P7 gates not waived.

## Previous checkpoint — P3 outgoing audit privacy PASS

8 December: awaitDelivery logs omit payload MsgID/raw operation; call acknowledgement logs omit claimed target/raw decoder errors. Actual socket routes and finite outcomes remain. Protocol IDs, exact ACK/error/busy/legacy behavior, deadlines and connection ownership unchanged. Transfer2tests/8cases and calling2/12 PASS, RED5+8 retained; independent review PASS. FullGo22 packages78.696s/affectedvet PASS. Current-session JS443/Flutter136 PASS retained unchanged; no redundant rerun for Go-only logs.

Fixed current builds PASS: desktopB32013AC2C35F890B7C860100A63983AB54650C794F5D33EC54D294117701C17; MCP99FB26A24E946D454BC6FD2EC6075B2727E5A4730D5827496F2FB767667705D5. Actual owned WAN-OFF PID10868 UI/all4MCP/4unchanged saved reads/0fresh actions/closed unavailableEOF PASS; config/WAN unchanged, owned process stopped. No real outgoing call/transfer/media/hardware; those branches verified with focused in-memory connections. Prior conditional history polling, 10GB quota, DPAPI, native/history/WAN and protected files retained. Evidence/rollback root build/p3-outbound-audit-baseline, same phase report,8ownedpaths. No dependency/Android/commit/push/migration. P3 remains IN_PROGRESS; baseline nativevet6FAIL/raceBLOCKEDCGO0 not waived.

**Exact resume:** next metadata read/write bounds proposal is ready in MILESTONE_23_P3_STORAGE.md -> “Next compatibility proposal — bounded saved metadata”:8MiB config,32MiB history, no deletion/default fallback, original bytes retained and consistent write/read boundary. NOT IMPLEMENTED. Requires maintainer decision because currently valid larger stores would be refused;10GB transfer approval does not authorize metadata/retention policy. Reconcile reply before production bounds. No real-profile access, truncation or migration. Remaining pagination/retention/aggregate disk and other audit/native/provider sinks stay open. Android held; P2/P7 gates and UI-after-core/SDK-last order preserved.

## Previous slice plan ? P3 outgoing audit privacy

R21 source trace: awaitDelivery logs caller-supplied operation and MsgID on both successful ACK and legacy unconfirmed branches; writeCallPacket logs the caller target string and raw acknowledgement decoder error. Redact audit projection only, retain actual connection local/remote addresses and finite outcomes. Preserve every transmitted header/ID, ACK correlation, error returned to callers, timeouts and legacy no-ACK/busy call behavior. No authentication/transport/capture or stored-data policy change.

Own transfer/client.go and calling/signaling.go plus one focused test file per package and the same four continuity/phase docs. Before copies root build/p3-outbound-audit-baseline. Tests use in-memory net.Conn or net.Pipe, hostile IDs/types/claimed target/raw read/write errors and exact packet/error behavior; no cameras/mics/network peers. Run full offline regression and review, reuse only fixed executable outputs, synthetic built UI/MCP compatibility without physical calls. Broader returned errors, native/IoT/presence logs and retention remain open. Conditional-poll/10GB/DPAPI/history/WAN and maintainer changes preserved. P3 remains IN_PROGRESS; no commit/push/deps/Android/migration.

## Previous checkpoint — P3 conditional saved-history polling PASS

8 December: unchanged UI polls no longer clone/transfer/merge/reserialize saved chat. Cached content hash advances only with valid load/known commit; storage health is always returned. Existing /api/state supports an explicit optional revision query; default callers keep full legacy fields. Browser acknowledgement is RAM-only and generation-bound; first page/clear/error/malformed replies force full refresh. Live transfer rendering, routes, pending/uncertain messages, unread state and WAN refresh remain active. No store limits/deletion/new route/MCP/Android/dependency change.

PASS core6/13, UI3, browser12 new +20 existing cases and independent review. FullGo22 packages92.559s, JS443/41 files, Flutter136/chat vet/syntax. Fixed builds PASS: desktop52556459BB5B03A3626A735AEF4B36448BEED86F52C32760D1D3148D55E320E2, MCP unchanged99FB26A24E946D454BC6FD2EC6075B2727E5A4730D5827496F2FB767667705D5. Actual owned synthetic40-row response173,606B ->2,758B unchanged; rejected locked-file save preserves revision/rows and exposes health; restart restores healthy state. Built healthy/failed/restart UI/all4MCP/4saved reads each/0fresh actions, closed unavailable/EOF PASS. OwnedPIDs10136/22016 stopped; config/WAN bytes unchanged. No physical/deployed claim.

Evidence and selective rollback root build/p3-history-poll-baseline; same phase report MILESTONE_23_P3_STORAGE.md. Prior protected files and quota/DPAPI/WAN/native engine retained. Native vet prior6FAIL/raceBLOCKEDCGO0 remain. P3 is IN_PROGRESS: startup/full metadata reads and real pagination/retention/total disk policy remain open; the10GB transfer approval is not a metadata/deletion policy.

**Exact resume:** do not repeat these completed slices. Next independent safe P3/R21 candidate is payload-bearing outgoing route/call diagnostics at transfer/client.go awaitDelivery and calling/signaling.go writeCallPacket. Inspect complete callers/tests, preserve message-ID correlation and all wire/error/call behavior, redact only audit projections while retaining actual socket routes and finite outcomes. Record fresh before copies/plan before changes. No arbitrary stored-data cap or cleanup. Android held; P2/P7 gates, dynamicUI-after-core and SDK-last requirements stay in force. No commit/push/install/migration.

## Previous slice plan ? P3 conditional saved-history polling

Source trace: production guarded localfile Read and read-only ReadAIConfig use unlimited native inspection; a new read-size limit would need a separate compatibility decision. /api/state calls addChatSnapshot -> HistoryManager.Snapshot every second, cloning all rows/attachments; browser updateUIFromState then merges, persists and renders even unchanged history. Implement the smaller safe consumed optimization first: cached content revision from bytes already read/marshaled, update only after a successful publication. Optional query on existing /api/state negotiates conditional history; legacy callers keep full current response. Health is always independent. No extra disk reads, hard cap, deletion, DB, route, MCP/schema, Android or new UI. Existing pre-clear race test matches the route pathname so its delayed-response coverage remains active with query parameters.

Browser cursor is ephemeral, associated only with an applied snapshot and chatPollGeneration. Failed/stale application, explicit clear or full legacy response invalidates/replaces it correctly. Unchanged replies keep local pending/uncertain rows and skip history merge/persisted-chat serialization; existing transfer/route/unread rendering remains live. Backend tests: load/change/reaction/clear/restart, exact failure/known-warning outcomes, detached copies, no store calls/allocation growth on matching revision. HTTP tests: explicit negotiation/default shape, invalid/duplicate query safe full fallback, error health and no provider calls. VM tests: real fetch/apply/clear races, old server fallback, pending/uncertain preservation, malformed replies. Full offline Go/JS/Flutter, fixed builds and owned WAN-OFF UI/MCP/conditional live checks; no physical resource. Beforecopies/evidence root build/p3-history-poll-baseline. P3 remains IN_PROGRESS; read-size/pagination/retention/aggregate-storage issues remain open.

## Previous checkpoint — P3 approved transfer byte limits PASS

8December: max10GB=10,000,000,000 bytes enforced perfile, aggregate source/expanded folder and ZIP representation, with actual-write budgets and overflow-safe metadata validation. TCP/HTTP receive shares existing stage/publication path; oversized declared input does no read/create, no delivered ACK/history. Senders preflight opened-file size, cap its observed extent and reject truncation. Shared folder archive producer bounds raw+compressed data and retains close/error/cleanup behavior. Three multipart handlers enforce totalbody10GB+1MiB allowance including chunked tail, plus10GB payload;413 on quota. Saved-file download uses bounded opened extent/ranges. Existing files and all unrelated features preserved.

Focused11top+1final range test, fullGo22packages81.419s/JS431/Flutter136/vet PASS. Samefixed desktop/MCP builds PASS1.275s; desktop1E3677B229E03FA6B35C01DD40214E3BE19E80CEFF130E49664197323654EA2E, MCP99FB26A24E946D454BC6FD2EC6075B2727E5A4730D5827496F2FB767667705D5. ActualownedWANOFF PID9072:147BZIP claims10GB+1 ->413/no history/artifact; zero+smallfollowingfile PASS. BuiltUI/all4MCP/schema/4unchangedcachedreads/0freshactions/closedunavailableEOF PASS. Ownedapp stopped; synthetic config values unchanged (canonical JSON formatting changed at startup), WAN bytesunchanged. Harness assumptions corrected with evidence, no production change after full regression. No physical transfer/deployed certification.

13ownedpaths, beforecopies/tests/hashes/checks root build/p3-transfer-quota-baseline. One phase report MILESTONE_23_P3_STORAGE.md. Protected16 and previous guardedhistory/DPAPI/WAN sources retained. No dependency/Android/protocol/tool change, commit or push. Nativevet prior6FAIL/raceBLOCKEDCGO0 retained; real10GB payload/two-machine/physical/lowdisk NOT RUN.

**Exact resume:** do not repeat completed quota/credentials/WAN/history slices. P3 stays IN_PROGRESS: inspect actual saved-history/config read and pagination/retention consumers, distinguish read bounds from data deletion and do not invent compatibility-sensitive caps. Approval10GB applies to transfer bytes only; empty ZIP-entry count, combined concurrent disk reservation, persisted store sizes and retention are undecided. Record evidence and the smallest scoped proposal before dependent changes. Android held; P2/P7/core gates not waived. Existing NearMitra_AI_Desktop_UI full analysis at UI phase; public SDKs/docs last. No real profiles/resources/migration, dependency/commit/push.

## Previous checkpoint — P3 WAN preference errors PASS

8 December: sticky WAN preference read/write errors prevent later automatic repair/retry. NewON persists beforeworkers; failedON staysOFF, OFF/cancel/cleanup and requestedprivacyRAM stillapply afterreturnedwritefailure; Shutdown neverwrites. FailedimplicitStart stops3pairing paths beforebackend effects. ValidWANJSON unchanged; toggle/mode returnstatic500 onpersistencefailure. Existing2JSactions warn/refreshactualstate, neverretryPOST/readrawerror, toastactualreturnedstate and handleunknown/prototype modelabels generically. Truststore/auth/backendrules unchanged.

BehaviorRED4corrupt-file+4targetedbrowser cases retained. Backend7tests/4subcases, HTTP2tests/6subcases+isolatedreal-ownerchild,25browser tests PASS; parentdiffreview/WANvet/syntax PASS. FullGo22tested packages90.474s, JS431/40files2.456s, Flutter13612.368s PASS. After finalJS-only own-property guard, fullUI3.337s/syntax/fullJS rerunPASS; backend unchanged. Optional independentfinalagentreview NOT RUN(unavailable), no falseclaim. Samefixedbuilds PASS1.967s: desktopBFA2DE8BD1FCCEF42AC90488524EDEF4A26979D7439977000E955E1B3EE2B40F, MCP99FB26A24E946D454BC6FD2EC6075B2727E5A4730D5827496F2FB767667705D5. ActualownedWANOFF PID19860 lockedandreleasedpreference checksPASS: modeRAMpinOnly, ON/OFF500, bytesunchanged/no silentretry; UI/all4MCP/4unchanged cachedreads/0freshactions PASS. Config/WAN unchanged; exactownedstop/closedMCPunavailableEOF PASS. No realbackend/physicalresource or installeddata.

Evidence/rollback root build/p3-wan-preference-baseline; onephase report MILESTONE_23_P3_STORAGE.md. Source3files+3newtests+4docs. PreviousDPAPI/native/history/extensions protected; no newfileformat/locationpolicy. WANwriter remains non-atomic, failedsave mayleavesavedON/partialbytes, restartcanfollowvalidoldON; reviewbeforeRestart. Blockednativewrite stillunbounded. Trustedpeer remote-delete/reimport/revocation remains separateP2/P4scope.

**Next approved action at that checkpoint (now implemented):** maintainer answered max10GB forfiles/folders. Implement10,000,000,000-byte limit perfile and totalfolderdata, includingcompressedarchiveinput and actualexpandedbytes; no existingdata deletion. Trace actualSendFile/SendFolder/archive/StoreReceivedFileContext and all HTTP/TCP consumers beforeplan/edits; preserve10GB legitimateboundary through small injectedlimits/sparsemetadata fixtures, bodyoverhead and controlledZipbudget. Do not silentlyinvententrycount/retention/DBpolicy or implementtrustmigration. Before-copies/newownedplan required. P3 IN_PROGRESS; Androidheld/P2/P7notwaived/dynamicUIaftercoregate/publicSDKslast. No commit/push/dependency/realmigration.

## Previous slice plan — P3 approved transfer byte limits

Maintainer approved max10GB, interpreted explicitly as10,000,000,000 bytes perfile and totalfolder data, also compressed ZIP representation and actualexpanded bytes. Trace: TCP receiveFileStreamContext -> StoreReceivedFileContext; HTTP upload/cache/receive -> same store; SendFile/sendFolderArchive, SendFolder/writeFolderArchive, ArchiveFolder -> local WAN picker/forward. Multipart thresholds currently memory-only. No active alternative Windows receive sink found. Keep CCTV uploads/recording, Android/protocol, permissions, MCP and prior changes untouched.

Implement one reusable transfer byte policy, size preflight before create/dial, bounded actual archive output+expanded/source aggregate, stable error, HTTP totalbody cap payload+1MiB framing allowance before multipart parsing, 413 for quota failure. Exact-limit/zero/success-after-failure, oversized declared input withoutread/create, ZIP metadata overflow+actualstream, compressed/output/input sum, changing sources, cleanup, actualHTTP/TCP failedACK/nohistory and existing regression fixtures. Small injected limits exercise streaming boundaries; never allocate10GB. Entrycount, combinedconcurrentdisk/retention/diskfree/CCTVrenderer bounds remain OPEN; no automaticdeletion/new arbitrarycount policy. Beforecopies root build/p3-transfer-quota-baseline; rollback onlyownedhunks/newtests. Existingworkingfeatures/dependencies/wires unchanged. Buildsamefixedpaths only; syntheticWANOFF livegate ifsafe, no physicalresource. P3 stays IN_PROGRESS.

## Previous checkpoint — P3 explicit My AI credential storage PASS

8 December: approved new explicit nonempty My AI key saves now create immutable current-user DPAPI records and private config references. Startup/theme/provider-only/empty-field saves never migrate legacy keys or serialize hydrated keys. Config nativeCAS publishes new RAM/ref only on knowncommit; failed/uncertain saves retain prior runtime credential state and old/orphan records, known cleanupwarning stillactivatescommittedstate. Newkeypath requires validated loaded configowner and preserves current permissions/revokes. Missing/corrupt/badbinding refs affect cloudprovider only; malformedmetadata preserved/noautorepair. Runtimehealth blocks Gemini's legacydemo fallback, shared streams and Agent beforeI/O; defaultunknownprovider follows effectiveGemini. Legacy absent-key behavior stays unchanged. Agent token includes opaque credentialrevision; cloudconsent checks preserved.

Source/core/provider/AI/UI tests and independent review PASS: config8top/37cases, provider8top/24cases, AI5top/11cases, actualHTTP child seed/restart/missing3phases. Final wholeGo22tested packages90.848s, JS406/39files2.571s, Flutter13612.417s, affectedvet PASS. FirstwholeGo87.447s retained before addedloadedownerhardening; finalrerun justified. No behavioralRED claim for newAPIs. Native recordreads1MiBkey/8MiBrecordlimits (oldunlimitedcallers unchanged); actualsparse>4GiBlogical-size fixture andworstescapedkeyPASS, no correspondinglargepayloadallocation/retention. Nativeallocation/time/secureerasure guarantees remain limited.

Same fixed builds PASS1.840s: desktop9BA1B814598CD7F2BB52B41F1103966CF1AA5A10373765AD40333ADCD1BA48E7, MCP99FB26A24E946D454BC6FD2EC6075B2727E5A4730D5827496F2FB767667705D5. Owned WAN-OFF currentbuild freshfakekey(PID13236), healthyrestart(PID19440), missing-record restart(PID21208) PASS. Newkey absent fromconfig plaintext, legacyotherprovider remains, model/empty saves add0records; maskedUI preserved. Missingrecord makes onlyproviderunavailable, identityunchanged/no recreatedsecretfolder. Healthy+missing UI/all4MCP/exactschema/4unchanged cachedWorkspace reads each/0freshactions PASS; records/config unchanged byreadonlychecks, WANunchanged. Ownedlisteners verified beforecustomrequests; all3processes stopped byexactpath/start, closedMCP unavailable/EOF PASS. No cloudgeneration, realuserkeys/settings, Android or physicalresources used.

Evidence/rollback: root build/p3-ai-credential-baseline; samephase report MILESTONE_23_P3_STORAGE.md. Code15paths +4existingdocs. Config/history publicationengine, ReadAIConfig, guardedhistory/extensions/WAN/main preserved; nativeinspector only adds optionalboundedvariant. Runtimecache is a loaded snapshot, not livefilesystemrevocation. Oldbuilds/config-only backups cannot restore refs; user/SID + normalizedprofilepath + DeviceID + schema bindings matter. Do not downgrade a ref-bearing profile or export plaintext automatically. Realmigration/restore and orphancleanup remain unauthorized.

**Exact resume:** completed credential increment, do not repeat. Next safe P3 candidate is WAN preference corruption/write-error containment: existing loadConfig errors can later be overwritten, saveConfigLocked discards errors, toggle/modeHTTP andUI can claim success. Inspect completeStart/Stop/mode and current browser error path beforeplan; preserveRAM OFF/privacy changes and cancellation, failclosed newON ifsavefails, oldJSON/successcontracts and no newbackend/auth/filepolicy. Trustgrant persistence/re-add semantics remain a separateP2/P4decision. Numerical quotas/retention/realcredentialmigration still open; no arbitrarycaps/deletions/DBchosen. P3 IN_PROGRESS; Android held, P2/P7 notwaived, dynamicUI aftercoregate and allpublicSDKs/docs last. No commit/push/install/deploy.

## Previous checkpoint — P3 history and extension staging PASS

8 December: guarded production history passed source/mock/native/full-regression/fixed-build/live fresh/restart/recovery/UI/all4MCP/closed gates. Next independent extension fix also complete: Manager.saveLocked exclusively creates unique same-directory staging, checks full write/Sync/Close, keeps existing rename, removes only its own stage. Preexisting .tmp plain/hardlink aliases no longer truncated/deleted; no extension schema, canonical-location, external adapter, grant or provider-read behavior change. Previous os.WriteFile already handled Close; the fixed defect is predictable staging ownership plus absent explicit Sync.

Extension expected RED4leaf cases, focused3top/2subcases, fullExtensions/vet/independent review PASS. Final wholeGo22tested packages91.416s PASS. Latest JS406/39files and Flutter136 PASS from guarded-history gate, unchanged by this Go-only function fix. Same fixed builds PASS1.305s: desktopC730F2C407B7592F07A2E0109C628658644855F1EAD365519A5E6013F094061C, MCPB29499B95D47183040D0C31D1FB1115BDA86641ADA8FA90DFCDBB9F855E50B8A. Actual owned WAN-OFF PID21068 authenticated Enable/Disable persisted, preexisting hardlink bytes/identity unchanged, no stage/observation or sensor request; latest built guarded chat first/replacement/reaction also PASS. Real UI/all4MCP/4unchanged saved reads/0fresh checks PASS; config/WAN unchanged; exact owned stop/closed-MCP unavailable/EOF PASS. First harness call correctly403 because existing user-action header omitted; fixed only harness, retained denial evidence. No owned test app remains. One report MILESTONE_23_P3_STORAGE.md; before-copies/checks root build/p3-extension-staging-baseline. Guarded history/native/readAI/WAN and16protected files preserved.

**Exact resume:** do not repeat completed native history or extension staging. P3 credential storage is the next compatibility decision: proposed DPAPI/reference representation only for newly submitted My AI keys; legacy keys remain until explicit update, no startup/theme/provider-only migration, current masked My AI/runtime/MCP contracts preserved, real user keys/profiles untouched. Old builds cannot consume references and multi-file commit/rollback needs review. Read the concrete proposal in the phase report and reconcile maintainer approval before dependent production format changes. Numerical quotas/retention/backup policy is also undecided; no arbitrary caps/deletion/DB chosen. Independent source audits may continue without bypassing these decisions.

P3 overall IN_PROGRESS: plaintext legacy keys, bounded reads, retention/archive/request limits, WAN/extension durable grant failures and hostile-dir/power-loss remain open. Nativevet prior6FAIL/race BLOCKEDCGO0; physical/deployed NOT RUN. Android held, P2/P7 gates not waived, dynamic UI after core gate (then analyze NearMitra_AI_Desktop_UI), public SDKs/docs last. No commit/push/install/deploy.

## Previous checkpoint — P3 guarded production history PASS

8 December: maintainer explicitly approved ordinary-local history policy. main's sole production GetHistory now injects the existing native guarded writer through small stdlib-only internal/localfile port and opaque config adapter. No native engine/readAI/WAN change or new dependency/DB. Missing factory/store fails closed; no prevalidation directory creation or production legacy fallback. Loaded revision and pending barriers precede unchanged JSON validation. Known commit publishes detached cache; cleanup warning succeeds for that exact save then blocks future writes. Failed/uncertain/contradictory result retains old cache/static failure. Legacy NewHistory/private writeFile exist only for compatibility fixtures; old GAP tests relabeled accordingly, not presented as production containment tests.

Focused19top/54subcases, fullchat/fullconfig/affectedvet and independent review PASS. WholeGo22tested packages96.821s, JS406/39files3.048s, Flutter13631.861s PASS. Initial missing-API compile RED is not behavioral proof; provider cache denial and5fixture monotonic-time comparison failures retained, fixture timestamps alone corrected. Config/native/CAS/recovery/readAI source hashes preserved; chat project dependencies only localfile/models/chat, no OS/UI/provider coupling.

Same fixed builds PASS1.905s: desktop583DFE91B163932EB6E02441C1169A96B2FDFB9010CBA2BBFC556433BA30CE06; MCPB29499B95D47183040D0C31D1FB1115BDA86641ADA8FA90DFCDBB9F855E50B8A. Actual owned WAN-OFF desktop fresh/replacement/reaction RAM=disk PASS(PID13696), same-profile restart preserved row/reaction PASS(PID17836). Generated recovery marker then restart(PID20568) returned existing static500 before providers, canonical+marker unchanged; UI/all4MCP/exact schemas/4unchanged saved reads/0fresh actions PASS in healthy and unavailable states. Config/WAN unchanged throughout. All3owned processes stopped after exact path/start checks; closed-MCP unavailable/EOF PASS. Earlier installed-port blocker resolved by maintainer Exit; preceding CDA737... build gate also completed with ownedPID1688. Installed data untouched. No graceful tray-exit or physical/deployed certification.

Source/test inventory, acceptance evidence and isolated rollback: MILESTONE_23_P3_STORAGE.md; root build/p3-history-atomic-baseline (before-copies/native hashes/ownership/resume). New production files localfile/store.go, config/local_file_store_windows.go; changed history.go/main.go. New repository/provider/native/UI tests; historical evidence file only labels changed. First-created file current-user/SYSTEM DACL; existing supported DACL retained. Ordinary writable fixed/removable local files only: readonly, UNC/network/mapped remote/reparse/hardlink/EFS/unsupported path forms refuse without rewrite. Actual hardlink/readonly/refusal and native outcome fixtures PASS; real EFS/UNC/removable/power-loss/hostile-directory durability NOT RUN. Legacy benchmark describes old fixture writer, not guarded throughput.

**Exact resume:** guarded history source/test/build/live slice complete; do not repeat it. Review remaining P3 credential-reference migration and measured numerical retention/archive/request policies before incompatible changes. Real credential/data migration remains unauthorized; no DB/dependency selected. Next independent safe defect must be evidenced before editing; keep one existing phase report. P3 overall IN_PROGRESS, P2 Android explicitly held, P7 core gate not waived. Analyze all NearMitra_AI_Desktop_UI only at authorized dynamic-UI phase; public SDKs/docs last. No commit/push/install/deploy.

## Previous checkpoint — P3 history ownership and WAN trust-list source PASS

8 December: completed two bounded P3 fixes. History owns builtin JSON attachment input/query graphs, preserving validation/custom types and writer publication ordering. WAN Init validates all saved device entries before publishing any: null lists no longer panic or partially load; valid normalization/duplicate ordering and existing no-load semantics preserved. Production changes only internal/chat/history.go and internal/wan/wan_service.go;3new regression files. No transport, permission, schema, MCP, Android, dependency or real-data migration change.

Expected RED reproduced7attachment aliases+2state projections and4null startup cases (2partial publications). Focused9top/33subcases, fullchat/fullWAN, chat/WANvet and independent reviews PASS. Final wholeGo22packages86.924s PASS; JS406/39files and Flutter136 PASS earlier in this same continuation, unchanged by WAN-only guard. Latest fixed builds PASS2.142s: desktopCDA73769022842913CD1E55A83A88C85C51AC7D1C709641DD371E2A6B6F464C1, MCP5D2DB42B0260741B989ADB806610A6264F96E3A70A8726DBDE2B4C1AFA0C431C. Same build/current pair only. Full nativevet retains prior6FAIL/raceBLOCKEDCGO0; physical/deployed NOT RUN.

Live BLOCKED: installed NearMitra PID14932 owns43880/43889; identified read-only. Two guarded launch attempts stopped before profile/process/request. Maintainer Exit question pending; no installed app/data touched, no current-build UI/MCP PASS claimed. Before-copies, expected failures, final tests and selective rollback: root build/p3-history-alias-baseline and build/p3-wan-trust-baseline. Single phase report MILESTONE_23_P3_STORAGE.md; all16protected files and exact4MCPschema remain preserved.

**Exact resume:** reconcile pending maintainer replies and actual port owner first. If free, launch final desktop SHA above with fresh synthetic savedWANOFF+127.0.0.1:1 profile; run synthetic nested attachment/local-only reaction compatibility, built UI/all4MCP saved reads and closed-desktop checks, then stop only owned process by exact path/start. Never use installed-app state. History atomic writer is NOT implemented: a separate compatibility question now awaits approval for ordinary-local single-link/unencrypted history only; concrete proposal/acceptance/rollback is in the existing P3 report. Do not treat elapsed time or settings-only approval as consent. After approval, prepare fresh reader/revision/publication-outcome fixtures before wiring, preserve null/empty/IDs/reactions and all recovery evidence. Otherwise keep only dependent writer work held; inspect independent safe P3 work without advancing P7 or claiming phase completion.

P3 IN_PROGRESS: recoverable/durable history, credential boundaries, unbounded reads/retention/quotas and failed durable grants remain open. P2 Android explicitly held; P7 core gate precedes dynamic UI, then inspect all NearMitra_AI_Desktop_UI. Public SDKs/docs last. No commit/push/install/deploy.

## Previous checkpoint — P3 JSON history ownership source PASS; live BLOCKED

8 December: builtin JSON attachment ownership fixed only in internal/chat/history.go; new chat/history_attachment_test.go and ui/chat_attachment_snapshot_test.go. Add/refresh inputs and all four query paths detach builtin maps/slices. Marshal validation precedes cloning; writer success precedes publication. Nil/empty/zero/custom concrete types, reaction/status/context and HTTP JSON contracts preserved. Unknown custom reference types/concurrent caller input mutation remain outside this guarantee; history still non-atomic/unbounded.

Expected RED7alias cases +2HTTP projection cases;6core tests/18cases,2projection cases/fullchat/chatvet/independent review PASS. WholeGo22packages121.298s, JS406/39files, Flutter136 PASS. Same fixed builds PASS1.976s; desktopFC7686042655482BCA668BD60B96BF573A7BAAA3A9C05839CC1BBFF1DF8CE221, MCP5D2DB42B0260741B989ADB806610A6264F96E3A70A8726DBDE2B4C1AFA0C431C. Live launch BLOCKED before profile/process/request: installed EXE owns ports43880/43889,PID14932. Asked maintainer to Exit; no installed state touched. Source rollback/evidence root build/p3-history-alias-baseline; single phase report MILESTONE_23_P3_STORAGE.md. Existing vet6FAIL/raceCGO0BLOCKED/hardware NOT RUN retained.

Next authorized independent P3 slice: actual WAN trust-list startup dereferences null entries. Inspect Init/loadTrustedDevices, preserve valid and top-level null/empty behavior, validate full list before any map publication; reject invalid entry with static diagnostic/no rewrite. Temporary saved-WAN-OFF fixtures, no backend requests/physical action/new trust protocol. Plan and before-copies must precede editing; no history special-file policy adoption. P3 IN_PROGRESS, Android held, P2/P7 gates not waived, SDKs last; no commit/push/dependency.

## Previous slice plan — P3 history-publication evidence

Remote-control source/automated gates PASS:2Go/20cases,22newbrowser cases, wholeGo22packages78.463s, fullJS406PASS, Flutter136PASS. Same fixed builds PASS1.420s. Actual current-build negative test remains BLOCKED by the installed NearMitra owning43880/43889 (PID14964, identified read-only); no process was stopped, no test request sent to it. User has been asked to exit it safely; answer pending. Do not mark this live gate PASS or silently use installed app evidence. Independent authorized P3 test-only work continues without bypassing it.

Plan: new internal/config/history_publication_evidence_windows_test.go only, reusing existing private native writer on generated temporary history payloads. Verify legacy null/arrays/UTF-8/context duplicates survive native first/replacement publication and chat.NewHistory readback; demonstrate actual hardlinked history alias behavior differs from approved config restrictions. Reuse existing native interruption/CAS/ACL gates rather than copying a second writer or whole test suite. No production/config/history policy change, new store/DB/driver, credential/data migration, real profile or hardware. This is evidence for a later reader+writer/recovery/outcome design, not atomic-history implementation. Before-copies root build/p3-history-publication-evidence. Settings-only special-file authorization does not automatically extend to history; production integration must address loaded revisions, pending barriers and committed-warning vs failed/unknown RAM behavior before any policy decision. Root owns phase/status/decision/risk docs; independent reviewer required.

## Previous slice plan — P0/R19 remote-control target containment

The preceding P3 gate passed. Source review found handleCCTVRemoteCtrl still selecting discovery.GetPeers()[0] for absent target, unlike fixed signaling. Official triggerRemoteHardware already sends an explicit selected-session IP. Plan: reject malformed JSON and missing/nonstring/invalid IP before discovery/config/provider, remove fallback, preserve valid action/value mapping and wire/success shape. Keep current ignored provider-error/optimistic UI semantics as separate debt, not a new acknowledgement claim. Use a directly consumed private sender helper and mock calls; no hardware/network. Add generated negative/IPv4/IPv6 exact-route Go tests plus tests for the existing browser selection guard without production UI changes. Own ui/server.go, new ui/remote_control_selection_test.go and web/remote-control-selection.test.cjs; before-copies root build/p0-remote-control-baseline. Append only a scoped addendum to the existing20.4report and update status/decision/risk. IP/session object is not authentication or proof of active/approved capture; broad policy/lifecycle remains P4. P3 remains IN_PROGRESS, Android held, no dependency/protocol/new route/tool/build name/commit/push changes.

## Previous checkpoint — P3 transfer/media audit privacy and history measurements PASS

- Three transfer diagnostic calls and active media/call logs exclude raw type/sender/ID/name/reason/error/host claims while retaining actual socket/selected route and finite operation/type/outcome labels. Original queue/wire/error/callback/ACK/progress/approval/notification data remain. No typed audio/workflow event change, new logger/framework/route/tool or privilege.
- Expected RED then focused transfer6cases/media5tests13subcases PASS, existing no-UI/explicit-target security tests PASS; fullGo22packages92.874s, JS384/2.738s, Flutter136/13.352s PASS. Transfer/chat vet and independent review PASS. Native vet6 FAIL/race BLOCKEDCGO0 remain; hardware/deployed NOT RUN.
- Fixed builds1.458s; current desktop28E74BDFAF017DDAF625790B6CEF26FD8FFDEC8BE366E7B90B3039E3AA12F8D8, MCPunchanged5D2DB42B0260741B989ADB806610A6264F96E3A70A8726DBDE2B4C1AFA0C431C. Actual WAN-off non-activating synthetic packet/audio-reject payload remains in signal queue but absent from standard/Activity logs; actual UI/all4MCP/4cached reads/0Check-devices/actions PASS. Owned PID7112 closed; closed unavailable/EOF PASS. Initial .NET open-log read and premature closed-check failed; corrected test ordering only, evidence retained.
- New generated-history benchmark only (history.go unchanged):100/1k/10krows,64-byte text,3iterations, load/snapshot/single-existing-row save. At10k(2.72MBJSON),14.906ms load/0.898ms snapshot/11.456ms save; allocations18.32/2.97/12.33MB respectively. Warm-cache/unsynced-write micro-observations, not durability/capacity or a DB/quota decision. Nine cases PASS; raw results root build/p3-transfer-media-baseline/history.
- Source/rollback/evidence in root build/p3-transfer-media-baseline; single MILESTONE_23_P3_STORAGE report and existing status/decision/risk files. Preserve all earlier source/maintainer docs and failed evidence; no dependencies, Android, real resources/migration, commit/push or extra executable names.
- **Next exact action:** existing P0/R19 followup: /api/cctv/remote-ctrl still uses first peer on missing target. Browser already sends matching selected-session IP. Reject malformed/missing/invalid targets before discovery/provider and remove fallback; mocked exact-argument/zero-dispatch tests and existing browser guard tests, no real commands. This establishes explicit route only; session approval/authentication/provider-error semantics remain separate. P3 remains IN_PROGRESS; quotas/history atomicity/secrets/retention/broader redaction remain open. Android held; P7 before UI, SDKs last.

## Previous transfer/media slice plan (historical)

Plan R21: trace active transfer ingress/receive-error/route logs and media signaling/call diagnostics. Keep socket-derived route evidence and finite operation/outcome labels; exclude untrusted raw packet types, names, message IDs, reasons and error bodies from audit projections. Preserve original callbacks, queued signal data, response/error/ACK/progress, approvals and opted-in notification content. No blanket redaction of required typed endpoint/session/workflow observations. Owned production: transfer/server.go, ui/server.go, ui/launcher.go; focused generated-temp/mock tests capture actual standard/Activity Logs and prove unchanged data/denial/cancellation paths. Before-copies root build/p3-transfer-media-baseline. Expected RED/focused/full relevant gates, source review, fixed-output builds/live synthetic checks only after source PASS. No real devices, credentials, new dependencies/routes/tools, Android or permission/protocol changes. Single P3 report and status/decision/risk files only; quotas/retention/secrets remain separate.

Independent P3 evidence: add generated-temp current-history benchmarks for load/Snapshot/single existing-row save at100/1000/10000rows, fixed bounded iterations and payload. Reuse current owner, initialize JSON once (no O(n²) fixture setup), exclude setup from measurement. Owned new history_benchmark_test.go only, no production/DB/driver/retention/size-policy change. Raw results root build/p3-transfer-media-baseline/history guide the next storage decision; cached-filesystem numbers are not durable-write or production-capacity guarantees.

## Previous checkpoint — P3 coherent configuration snapshots PASS

- Actual MCP ReadAIConfig now uses a dedicated same-handle READ|DELETE snapshot; in-place writes stay excluded. Strict writer inspection/CAS/publication/recovery and file/marker policy remain unchanged. Coherent old-object reads can overlap a completed save; no latest-state/permission or universal read-success claim.
- Expected RED and4new tests/7subcases PASS; full config1.728s/config vet PASS, independent review PASS. Final wholeGo22packages PASS97.803s; latest unchanged JS384PASS2.372s/Flutter136PASS14.279s. Native vet6 FAIL/race BLOCKEDCGO0 remain, no waiver.
- Only same two fixed outputs rebuilt1.890s: desktop C9864B6A337351D8BCD80B8E6E2C6455AE1EADB1A23E37C1C1DE7CC1ED2A2970; MCP5D2DB42B0260741B989ADB806610A6264F96E3A70A8726DBDE2B4C1AFA0C431C. Final actual WAN-off desktop chat/aborted-upload/UI/all4MCP/4unchanged saved reads/0device checks/actions PASS. Exact owned PID17532 stopped, closed tools unavailable/EOF PASS. No graceful tray Exit claim; no owned app remains.
- This continuation also completed active chat audit privacy, unique outbound folder archives/finalization and receive/ZIP cancellation. Single phase report MILESTONE_23_P3_STORAGE.md; layered before-copies/evidence/ownership in root build/p3-chat-log-baseline, p3-archive-baseline, p3-normalization-baseline, p3-cancel-baseline and p3-snapshot-baseline. Preserve all prior source, failed fixtures and maintainer files. No dependency, Android, public route/tool, real migration, commit or push.
- Preservation16hashes/index/schema/formatting/diff PASS. Only verified owned QA cache/regression data cleaned, with no reparse traversal. Same fixed EXEs and small checkpoints/failed evidence retained; no desktop test listeners remain.
- P3 remains IN_PROGRESS: unbounded reads/retention, history atomicity/secrets, numeric transfer/archive quotas, broader redaction, blocking native calls/hostile-directory races and deployed/hardware checks remain open. Physical/deployed/real-data recovery NOT RUN; Android held, P7 precedes dynamic UI, public SDKs last.
- **Next exact action:** inventory remaining active R21 transfer/media diagnostics, starting transfer/server.go ingress/receive errors and ui/server.go PushStreamSignal. Redact untrusted payload/names/error bodies only after fixture evidence; preserve actual socket route evidence, required endpoint/session/workflow typed events, chat/notifications and wire responses. No broad logging framework, quotas or new transport. Always preflight saved WAN OFF/loopback backend and finish all config reads/hashes BEFORE desktop spawn.

## Previous snapshot slice plan (historical)

Cancellation gate PASS: wholeGo22packages92.149s, current fixed builds1.238s, actual authorized HTTP100-continue/aborted multipart with unchanged saved chat/transfers, built UI/all4MCP/4unchanged cached reads/0device checks/actions and closed-desktop unavailable/EOF. Current desktop SHA A310A21053D0C63D8866C6A1FEB50B11C6196085FEF9573D39011017FF042667. PID24848 was closed via exact path/start guard. No claim that cancellation retracts a committed callback or stops an outgoing provider/blocked syscall.

Next plan R07: actual MCP ReadAIConfig currently opens a strict no-delete-sharing inspection and can force a concurrent settings writer into recovery. Add a dedicated private read-only same-handle snapshot mode with FILE_SHARE_READ|FILE_SHARE_DELETE, still denying in-place writes. Keep strict writer inspect, native publication/CAS/recovery, DACL/location policy and pending-before/after barriers unchanged. Atomic replacement may complete while an observer reads one coherent old object; this does not promise latest settings after a simultaneous save or grant authority. Preserve no-write/no-directory/no-lock creation and exact4MCP schemas. Owned production: config/persistence_native_windows.go and read_ai.go; focused temporary tests establish actual concurrent native commit, old bytes/ID/DACL, in-place-write denial, marker refusal and defaults/policy. Before-copies root build/p3-snapshot-baseline. No credentials/raw responses, dependencies, DB/migration, Android, UI, new route or executable names. Independent review and relevant/full gates required before continuing.

## Previous slice plan — P3 receive/archive cancellation

Plan: use current request/run context inside the actual file staging and ZIP extraction owner, retain background-context compatibility wrappers. Check cancellation before side effects, between bounded reads/entries and before publication/history/dispatch. Remove owned partial staging on observed cancellation; preserve prior files and existing size/traversal/zero/ACK/success contracts. No cancellation guarantee for an already blocked native syscall and no claim that a request racing publication undoes committed bytes. Owned sources: transfer/storage.go, transfer/server.go, ui/server.go plus focused generated-temp tests; source/docs before-copies root build/p3-cancel-baseline. Test pre-cancel, mid-copy/extraction, late/lifecycle guard, legacy success and actual HTTP/TCP consumers. No numeric quota, identity/protocol/schema/dependency/Android/UI expansion, live hardware or new executable name. P3 stays IN_PROGRESS; independent safe continuation is authorized.

## Previous checkpoint — P3 chat audit privacy / isolated folder archive slices PASS

- Active incoming-chat callback persists the full payload, adds only a static successful-save Activity Log and preserves opted-in notification content. Storage failures still reach ACK without success. Unique per-send folder archive prevents same-name temp collisions; finalization errors prevent dispatch. Actual wire/progress/ACK/timeout body unchanged.
- Whole Go22packages PASS79.227s; JS384PASS2.336s; Flutter136PASS14.279s. Final config suite including2new native tests PASS1.826s; affected chat/transfer/config vet PASS. Full native vet retains FAIL6/race BLOCKEDCGO0; no waiver. New8top-level tests cover privacy/failures, concurrent archives/finalization and real native normalization/contention.
- Same fixed desktop/MCP builds PASS1.932s; restored final desktop SHA F6A64B9C55B197343EFF2CF9597C288DD3A86B0D3065FB4B8B528301E20BCDFD. Actual synthetic TCP->callback->history->delivered ACK/static Activity Log PASS. Valid WAN-OFF built UI/all4MCP/4unchanged saved reads/0device checks/actions PASS. Owned PID3000 stopped with path/start guard; closed MCP unavailable/EOF PASS. No new executable names/physical resource/dependency/commit/push.
- Three earlier startup attempts FAILED with pending/stage preserved. A post-spawn Get-FileHash read could contend with publication; final SAME binary passed after hashes moved before launch. Deterministic test reproduces real reader/error32 and fail-closed recovery, but original native errno/cause was not captured. Ownership alone was disproved as sufficient explanation. One intermediate diagnostic omitted WAN OFF and auto-started WAN: INVALID/no zero-network claim, request count unknown, owned process stopped. Final run preflighted persisted WAN OFF/loopback URL. All temporary production diagnostics restored exactbytes; no writer policy/ACL weakening.
- Changed2production files (launcher.go/client.go),3new tests,4existing continuity documents. Before-copies/ownership/logs: root build/p3-chat-log-baseline, p3-archive-baseline, p3-normalization-baseline; single report MILESTONE_23_P3_STORAGE.md. Preserve failed synthetic evidence, prior config/history work and maintainer files. Physical/deployed/real-data recovery NOT RUN.
- Preservation16hashes/index/formatting/diff PASS; owned QA cache/regression cleanup333files/20,088,458bytes, no reparse traversal. Same fixed EXEs and small failed fixtures/evidence retained; no owned desktop remains.
- P3 overall IN_PROGRESS. **Next exact action:** context-aware receive staging/ZIP extraction consumed by current HTTP requests/TCP run context, deterministic cancellation/cleanup/late-publication tests; keep legacy wrappers and honest native blocking semantics. R15 numeric quotas, history atomicity/secrets/retention still open; no phase completion claim. Android held; P7 before dynamic UI, SDKs last. Always preflight WAN OFF and finish settings reads/hashes BEFORE desktop launch.

## Previous slice plans (historical)

Plan: R21 only, reuse AppLauncher’s actual incoming-message callback and existing history owner. Save the complete chat first; add only a static successful-save outcome to Activity Logs. Preserve user-enabled message notifications, wire/ACK behavior and history failures. Tests use synthetic text/file/reply metadata and temporary valid/corrupt/unwritable history, no tray/network/media. Owned source: launcher.go and a focused new callback test. Before-copies: root build/p3-chat-log-baseline. Focused tests, affected Go regressions, preservation/diff checks; no UI/Android/dependency/MCP changes or new executable names. Then inspect R15 request/archive bounds before choosing an evidence-based compatible slice.

Next compatible P3 slice plan: source inspection found SendFolder uses a shared predictable basename.zip in the system temporary folder and ignores ZIP/output finalization errors. Give each send one unique owned temporary directory, retain its existing wire archive name/format and transfer route, and refuse dispatch after archive failure. Focused temporary/injected tests cover same-name concurrency, pre-existing file preservation, finalization failure and cleanup. Owned source: internal/transfer/client.go and focused new tests; root build/p3-archive-baseline records before-copies. No guessed file/archive limit: existing 200MiB/16MiB multipart values are memory spill thresholds, not compatibility ceilings. Numerical quotas remain an explicit R15 gap. No network/hardware or new dependency required for focused checks.

## Previous checkpoint — P3 history load/error containment PASS

- Completed the existing history owner/active consumers slice: sticky read/write failure, coherent last-success Snapshot+status, staged RAM publication, exact reaction/clear errors. Existing legacy null/JSON/context/duplicate behavior retained. Graceful read-only chat leaves unrelated resources available. No settings-policy/atomic-history/DB/migration claim.
- Active HTTP/browser path now saves Sending before new payload transmission, waits for Clear success and rejects stale pre-clear polls. Failure/uncertainty stays visibly labeled; async row replacement, final attachment status and live progress are tested. Storage500 does not silently retry/fallback; old network502/Queued behavior remains open. Actual byte storage and history are not one transaction.
- Final Go PASS exit0/76.146s/22packages; JS384PASS2.427s; Flutter136PASS. Core11new tests/31cases, HTTP5/22cases, browser20cases PASS; chat vet PASS. First wholeGo FAIL79.282s exposed missing upload target400->500; corrected validation priority, original regression test retained, full rerun PASS. Full native vet/race retain prior FAIL6/BLOCKEDCGO0; no fresh clean-vet or race-free claim.
- Fixed builds PASS1.179s: desktop SHA01D9268DD1C3519190A4CBB23AB6E7AFCF1C8F9ECB7E041E23B7009370D8FE0C; MCP unchanged SHA4F1A361C49F7BA33465261BE69D3F5D60AA4D1E271D51D8BEC1152F362731A7E. Actual corrupt/healthy desktop UI/API/IPC/all4MCP PASS,4saved reads unchanged/0device checks/actions; persistent bad-history notice without stopping Workspace/Extensions/Agent/audio. Corrupt bytes/config unchanged; healthy missing history stays absent. Edge first CDP timeout retained, retry PASS. Both owned desktops stopped after identity guards; closed MCP unavailable/EOF PASS, no graceful-exit claim.
- Current changed paths/report/evidence: MILESTONE_23_P3_STORAGE.md and root build/p3-history-baseline before-copies/ownership/logs. Six mixed production/QA files plus four new tests; four continuity documents. Preserve original maintainer and ordinary-local config writer changes. No dependencies, Android edits, hardware activation, commit/push or new executable names.
- Final preservation checks PASS:16 protected hashes,14 owned paths, empty index, formatting/new-file whitespace/diff. Ordinary test files/QA cache cleaned (final368files/20,219,975bytes); source checkpoints/evidence/fixed EXEs retained. One OS-created Content.IE5 reparse point remains untouched after the guard rejected traversal. No owned app remains.
- P3 overall IN_PROGRESS: history os.WriteFile can partially damage disk, unbounded O(n) work/retention, Attachment aliasing, legacy native ignored errors, old network retries, secrets and durable grant persistence remain open. Real history repair/migration, physical transfers/media/scale and deployed builds NOT RUN.
- **Next exact action:** safe R21 active incoming-chat Activity Log payload redaction. Inspect AppLauncher.setupCallbacks and notification behavior, keep actual saved chat and user-enabled notification content, replace raw chat in audit diagnostics with static outcome; tests actual callback path with synthetic messages/no tray/network. Then inspect R15 multipart/archive limits before selecting quotas. No generic storage/SDK/UI expansion. Android remains held; P7 precedes dynamic UI, SDKs last; no routine milestone approval.

## Previous history slice plan (historical)

- Resume baseline verified: develop/c2f026bf9148683ca50de7c4137145319ccef250, empty index,16 protected hashes. Before-copies match the prior ordinary-local writer checkpoint; the active owned app.js/status edits are tracked separately. Preserve every cumulative change; root build/p3-history-baseline records exact before-copies and ownership.
- Current slice R07/R20/R14: sticky error for invalid/unreadable history, cached snapshot+health, staged RAM publication after successful save, exact clear/reaction errors; graceful read-only chat rather than disabling unrelated resources. Existing JSON/context/duplicate behavior retained; no config writer reuse, history file-policy expansion, DB/dependency or atomic-disk claim. Known store failure must stop history-dependent sends before network; persist Sending through existing APIs before new payload transmission. No history lock across network.
- Active consumer work: optional failure-only /api/state chat_history_error, existing toast/read-only behavior retaining cached messages, Clear waits for backend success, per-attempt HTTP errors and incoming ACK compatibility. Final status failures report uncertainty; no automatic resend or deletion of received bytes. Temporary tests/expected RED, full Go/JS/Flutter, fixed build/UI/MCP and diff/preservation gates required. Android remains held; no commit/push or physical activation.

## Previous checkpoint — P3 ordinary-local configuration writer PASS

- Maintainer approved ordinary local files: guarded native writer now consumes actual ConfigManager load/save. Stable exclusive sidecar + file-ID/hash revision guard; synced marker/staging; native replacement/no-replace first creation; explicit committed/noncommit/recovery. Unsupported network/UNC/link/EFS settings fail closed. Existing DACL preserved; first-created settings current-user/SYSTEM only. No automatic repair/identity regeneration from recovery or stale-owner overwrite.
- Runtime disk failure stays separate from startup refusal: RAM permissions/revocation remain effective; exact setter errors reach12HTTP actions and16browser actions.19VM tests verify warnings/no false success or raw body rendering. ReadAIConfig/MCP honors marker without creating/repairing files. No route/MCP/adapter/dependency change.
- Final whole Go **PASS85.311s/22packages**, JS **364PASS**, Flutter **136PASS**. Native8tests + fault/restart/stale owner +3actual interrupted writer child processes +12failed HTTP/4compatible checks PASS. Root/config vet PASS; full/UI vet same6baseline warnings FAIL; race retained BLOCKEDCGO0. Exact report: MILESTONE_23_P3_STORAGE.md; before-copies/logs/rollback root build/p3-transaction-baseline.
- Same fixed desktop/MCP builds **PASS2.540s**. Desktop SHA40B4F8ACF4B70A72EFA09C50901DFE2F71E22FAD7AF29D3FA02B6CB33085CE4A; MCP SHA4F1A361C49F7BA33465261BE69D3F5D60AA4D1E271D51D8BEC1152F362731A7E. Actual4bad profiles refuse startup with unchanged data/no listeners. Valid WAN-OFF UI/IPC/MCP and closed state PASS;4cached reads,0device checks/actions. First Edge CDP timeout retained; one retry PASS. Owned PID1672 stopped after identity guard; no running test desktop or graceful-exit claim.
- **P3 overall IN_PROGRESS/R07 PARTIAL.** Real credentials/plaintext existing-file ACLs, history, quotas/retention, unbounded reads/native cancellation, hostile-directory races and power-loss durability remain open. Failed precommit revocation preserves RAM but old disk grants can return on restart until persistence succeeds; do not claim durable revocation. Actual EFS/reparse/mapped share and physical/deployed validation NOT RUN.
- Final preservation gate PASS:16 protected hashes,16 owned source/test/doc paths, empty Git index, formatting/whitespace/diff checks. No owned app remains. Removed only verified temporary profiles/QA cache (372files/20,029,893bytes); same-user cleanup was required for protected fixture ACLs, which were not weakened. Same fixed executable pair/checkpoints retained; no commit/push.
- **Next exact action:** independent history-load/error containment: inspect NewHistory/load/AddMessage/reactions/Clear and root/UI send consumers before editing. Failed history must not be rewritten as empty; surface actual errors without false success. No history changes made here. Continue safely without routine phase approval; preserve current writer/R01/R02/P1/P2/WAN/Workspace/Agent/MCP and maintainer files. Android remains held; P7 precedes dynamic UI, all public SDKs/docs last. No commit/push.

## Previous R07/R21 checkpoint (historical; local-file decision now approved)

- **ACTIVE P3 transactional settings slice:** maintainer explicitly approved ordinary local files; unsupported network/UNC/reparse/hardlink/EFS setups fail closed. Implement same-directory protected staging, synced intent marker, stable exclusive lock, expected-revision check, native replacement and explicit outcomes. Startup and side-effect-free MCP config reads must honor recovery markers; runtime RAM revocation must continue after persistence failure. Return per-attempt errors through existing settings handlers, no new route/MCP contract. Temporary-only native/fault/restart/identity-conflict tests, full Go/affected JS/Flutter gate, fixed-output builds/runtime checks as appropriate. Before-copies: root build/p3-transaction-baseline. Android remains held; no dependency/DB/credential migration/commit/push.
- Latest independent **R21 pairing-log slice PASS**: exactly five static diagnostic replacements in wan_service.go plus new pairing_log_test.go. Actual Generate/Claim/Direct pairing calls use a loopback backend and temporary trust store. Expected RED5.092s, focused3tests/5subcases PASS5.217s, full WAN10.558s, WAN vet and latest whole Go **PASS77.513s/exit0/22packages**. Payloads, codes, expiry, errors, trust and cleanup remain compatible. No real WAN or auth/UI/MCP change. Broad R21 logging/retention is still OPEN. Latest full Go evidence and hunk rollback: root build/p3-redaction-baseline.
- **R07 startup slice PASS; P3 overall IN_PROGRESS.** Invalid/unreadable saved configuration now latches failure without rewriting bytes or exposing identity/grants. Root checks it before optional control, history/network/AI/hardware/WAN/UI/IPC startup. Valid/sparse/unknown-field/first-use behavior and existing RAM revocation are preserved. Not full schema validation or transactional persistence.
- Current changes: config.go, writer_test.go, new load_failure_test.go, main.go, new desktop_startup.go/test. One phase report: MILESTONE_23_P3_STORAGE.md. Exact before-copies, full Go log and owned-source manifest: root build/p3-load-baseline. Preserve all cumulative work; hunk-only rollback.
- Full Go **PASS exit0/68.69s/22tested packages**; focused root/config/AI/UI and affected vet PASS. JS345/36files and Flutter136 remain the unchanged prior passing baselines, not rerun for this Go-only slice. Full native vet FAIL6baseline findings; race BLOCKEDCGO0.
- Fixed desktop/MCP builds **PASS2.315s**; desktop SHA828AE14A422DEDDDB847BB94877F75A6A25571D7D02E6E47C2E5003FEF006128, MCP SHA24FD449FA695B6C70E0ED0C3A4A37CFB545FB97AF5AF98D4A3FCD17F5D787399. No extra EXE names, installer, real settings or deployed binaries changed.
- Actual current EXE: five invalid/unreadable profiles exit1 with bytes unchanged, redacted error and no runtime listener/identity creation. Valid isolated desktop UI/MCP/cached reads PASS; config unchanged, WAN OFF, optional control absent,0device checks/0unrequested actions. Owned PID16308 stopped after path/start-time verification; closed-desktop MCP unavailable/EOF PASS. No graceful-exit claim or physical resource activation.
- Review-only recoverable writer under root build/p3-write-review: seven tests/eleven subtests final PASS0.901s after parent review. Actual temporary-file ReplaceFile/DACL/creation-time and failure fixtures; no production wiring. Unknown replacement errors retain recovery artifacts, and drive-type validation rejects mapped network drives (policy branch, no actual share). Recovery marker/startup handling must precede replacement because1177 may leave canonical config absent. Local-only/single-link/unencrypted file restrictions would change compatibility; maintainer question is **pending**, no dependent wiring. First-create ACLs, cross-process races, warning consumers and power-loss guarantees remain open.
- **Next exact action:** independent P3 history-load/error containment: inspect NewHistory/load/AddMessage/reactions/Clear and actual UI/root send consumers before edits. Failed history must not be rewritten as empty, and caller success/errors must remain honest. Not implemented yet. Transactional writer waits only on its genuine policy decision; no unsafe fallback, identity repair, RAM grant restoration, DB/dependency or credential change. Android stays deferred.
- Later R21 log-only source is tested through full Go but not rebuilt into the fixed R07 binaries; no new built-UI claim. After test processes ended, only resolved/reparse-checked owned profiles/QA cache were removed (353files/20,173,882bytes); evidence and before-copies retained. No owned desktop/browser/MCP remains running.
- Android remains explicitly deferred. P2 physical/BLE/server/migration gates and P7 are not waived. Dynamic UI only after P7, then analyze NearMitra_AI_Desktop_UI completely; public Go/Python/Android SDKs and full developer docs last. No commit/push.

## Previous checkpoint — private writer boundary (historical)

- Current independent Windows slice: **P3 config-writer preparation PASS; P3 overall IN_PROGRESS**. Execution plan §4 permits this safe work while Android is explicitly deferred. **P2 overall remains incomplete**; Windows RFCOMM client source/build/runtime increment passed, but server counterpart/physical/BLE/authenticated migration gates are not waived. No dynamic UI/SDK or P7 advance.
- Latest maintainer decision: **“Android वाला हिस्सा अभी रोककर Windows का काम जारी रखो”**. Android native-certificate/profile/library/permission work is stopped; no repeated approval question. No new dependency, DB, credential migration, commit/push/install/deploy.
- Completed Windows P2 increment: explicit selected paired MAC/channel → one unambiguous cached radio → bind exact local radio → nonblocking RFCOMM client → shared eight-slot serial/RFCOMM stream owner → unchanged strict-v1 mutual TLS/metadata. No discovery/SDP/pairing/listener/fallback. Bounded buffers/deadlines/cleanup, partial sends and ambiguity/cancellation tests PASS. Current companion/Windows app has no RFCOMM server; Bluetooth hardware/Android interop NOT RUN. Report: MILESTONE_22_P2_SCOPED_CHECKPOINT.md; root build/p2-rfcomm-baseline.
- P3 production change only internal/config/config.go: private writeFile callback consumed in actual saveUnsafe; nil preserves os.WriteFile. JSON/path/mode/locks/load/default identity/setters/RAM-before-save and O permission copies unchanged. New writer_test.go covers fault routing, actual settings/startup consumers, revocation retention, default compatibility and20serialized concurrent calls. Behavioral RED reproduced, then config/AI/UI/independent review/config vet PASS. R07 is still OPEN; no atomicity, ACL, malformed-load or durable-revocation claim.
- Latest full Go **PASS exit0/74.686s,22tested packages** after P3. Rfc gate fullGo68.251s and JS345/36files PASS2.457s; JS unchanged since then. Flutter unchanged; retained136PASS, not rerun for Windows-only changes. Full native vet remains FAIL6baseline findings, race BLOCKEDCGO0; no compiler installed. Final formatting/diff/ownership/protected-contract checks PASS; exact results in root build/p3-config-baseline/final-checks.json.
- Latest fixed builds/config vet **PASS/2.308s**. Desktop SHA B1B54F6DADDE8202ECFE95A906CD643E36AAF8C0F042303150A9C771AA9F2782; MCP SHA050DB0498312372C51FD1C96EA652F133FE3B922EAF8074F3CF97D9826B9C262. Same build/current paths; no extra EXE names/installer. Real settings and installed/release binaries untouched.
- Actual built desktop PID11544: valid temporary config bytes unchanged after startup/read-only UI/MCP; default control listener absent, WAN OFF, Workspace/Extensions/Agent/collision guards render, exact four MCP schemas,4cached Workspace reads unchanged,0device-check requests/0unrequested actions. Only owned fixture was terminated after checks; closed-desktop unavailable/clean MCP EOF PASS. No graceful-tray-exit claim for this run. No owned desktop/browser/MCP remains running.
- Evidence: latest single build/current/p2-ui.png and p2-live-evidence.json; copied P3 live evidence/config-byte check and Go log at root build/p3-config-baseline. P3 report MILESTONE_23_P3_STORAGE.md. Rfc/P3 exact before-copies/ownership manifests enable hunk-only rollback; never reset cumulative worktree or overwrite mixed later edits.
- Storage cleanup: only owned regression profiles/QA Edge cache removed after use,388files/21,153,361bytes. Small evidence/baselines/fixed binaries retained; no additional EXE names or pending owned processes.
- **Next exact action:** P3 recoverable-write contract and failure fixtures before replacing the default writer. Recheck startup load/identity and error consumers. Model not-committed, committed and recovery-required outcomes; protect staged plaintext/DACLs before writing; handle ReplaceFileW partial failure1177 and cleanup-after-commit honestly. Do not assume os.Rename is atomic on Windows, silently change redirected/UNC/reparse/hardlink or identity-repair behavior, roll RAM grants back or delay R02 revocation. No unsafe in-place fallback, real-data migration or automatic repair. Ask only for a concrete incompatible/credential-policy choice if required, not routine step approval.
- Preserve existing R01/R02/P1/history/serial/RFCOMM/Workspace/Agent/MCP and maintainer inputs. At P8 only after P7, analyze all NearMitra_AI_Desktop_UI; public Go/Python/Android SDKs and full public docs remain last.

## Completed M22o and P2 checkpoint

Seven expected pre-fix alias cases failed, including unauthorized mutation persisting through unrelated Save. Narrow typed copies at four existing config boundaries now PASS4tops/10subcases; config/AI/transfer/UI affected suite PASS17.360s, final wholeGo PASS105.016s. Nil/empty JSON, scalar fields, explicit updates and retained snapshots preserved. No caller depended on alias mutation; no identity upgrade, schema/save/secret policy or new permission authority. Parent source review and affected vet PASS. See MILESTONE_22_O_DETACHED_PERMISSION_CONFIG.md / DEV-037.

MILESTONE_22_P2_SCOPED_CHECKPOINT.md maps completed A–O against remaining actual P2 gates and states P2 NOT COMPLETE. Do not generate more near-duplicate TLS fixtures or route real resources through metadata authentication. Existing identity/grant migration, resource/data-plane policy, broader history writes, deployed WAN and unsupported transport/physical checks remain open. No new UI or SDK.

## Historical independent P3 preflight (not the current next action)

Read-only current-source inspection confirms config load ignores decoding errors and may rewrite filled identity/defaults; saveUnsafe directly writes JSON. ReadAIConfig must remain read-only and extension protectedSave retains its own DPAPI envelope/owner. No P3 repository/atomic-save/recovery source change has been made. Next: inspect all config load/save/error consumers and Windows replacement/ACL/file-metadata behavior; record one small actually consumed config repository/writer plan and after-O baseline before editing. Use temporary files and injected write/sync/replace faults, preserve old JSON/path/preferences/O copies and known prior bytes, avoid choosing a DB or migrating secrets/trust/history. Ignored-corruption semantics need their own explicit, compatible design; do not quietly combine them. Independent storage work is allowed while external P2 gates stay open; P7 is not waived.

## Completed M22m

Explicit new-namespace provisioning/load, real mutual TLS1.3 with both approved SPKIs, exact profile/scope, one fresh challenge per bounded connection and constant protocol metadata only. Root ordinary startup performs zero new identity/listener work; no automatic repair, old-grant conversion, provider or resource export. Eight owned connections/five-second deadline/4KiB frame/at-most-ten-minute RAM approval; Close cancels/revokes/joins before tray Exit through a narrow hook. Selected-prefix check restricts observed socket location, not physical LAN/identity. Full source/mock gates PASS; actual packaged executable, Android, LAN/firewall/hardware NOT RUN. No P2/P6/P7 completion claim. Report: MILESTONE_22_M_AUTHENTICATED_CONTROL_CHANNEL.md / DEV-035.

## M22n plan before edits

P2 requires literal address-reuse evidence. Existing M replacement tests use wrong keys but restart on another ephemeral endpoint; add a test-only fixture to close/join A, bind a replacement B to A's exact loopback address, prove the actual client with old A pin fails and B dispatches zero operations. Restart A on that same address: reject A's previous challenge and accept a fresh request. Explicitly approve B separately for its positive path. No production edits, new protocol/grant/transport, UI, dependency, app build or physical resource. Use existing bounded fixture helpers and temporary certificates only. Parent owns final review and gates. Rollback only the new test/report and N-owned status/decision entries; retain M/L and all earlier work. Run focused/repeated conformance, entire nearbycontrol package, affected root and static checks, then diff/preservation. Do not rerun unchanged JS/Flutter unless new concerns justify it.

### Completed N evidence

Exact-address A/B/A restart fixture PASS10repeats1.279s; parent whole nearbycontrol1.896s/root1.317s and vet PASS. Zero replacement dispatch with old pin; explicit new pin and fresh challenge succeed, stale challenge/old-owner cleanup do not transfer. Only one new test file, no production changes. See MILESTONE_22_N_ENDPOINT_REUSE_CONFORMANCE.md / DEV-036.

## M22o plan before edits

R14 and P2 policy boundary: existing ConfigManager snapshots and setters retain mutable AllowedPeers/RevokedPeers/TrustedDevices slices outside its mutex. Detach only these three lists on GetConfig/GetStreamingSecurity and SetAIConfig/SetStreamingSecurity, preserving scalar values, nil versus nonnil empty slices, JSON and current legacy authorization rules. No identity/authentication upgrade, file schema/location/save policy, grants/migration, callback, UI or public API change. First inspect active callers for intentional mutations lacking a setter; report compatibility evidence. Add temporary-file regression tests before production edit and record expected RED for read/input alias mutation. Use private typed clones or stdlib slices.Clone, no JSON cloning/generic registry. Retained snapshots must not change after later owner operations. Focused config plus AI/transfer/UI/whole Go tests; static/diff/preservation. Rollback only four method clone expressions/helper/tests using a verified pre-O config.go checkpoint. No real config read, new resources or app build. Existing save/error/corruption weaknesses remain P3; race environment remains BLOCKED.

## Completed M22k

Actual browser demo banner/HUD/graph/JSON/export now marked SIMULATED; generated standby distinct from real preview, each event carries simulated/provenance, vector_db_ready false. JSON console escapes entire payload/header before fixed highlights, blocking the demonstrated synthetic hostile-name HTML insertion. Seven actual-function VM tests PASS; all334JS, fullGo66.103s, Flutter136 PASS, final GoUI1.439s PASS. One-time23-function/pixelblock/complete box-pilot source preservation PASS; permanent regression checks original video reaches boxPilot BEFORE drawing/filtering, allowing future internal refactors. IDs/handlers/filter identifiers/source attributes unchanged. No actual camera/model/provider calls in VM. R13/R22 remain partial for retained defaults/dormant provider HTML; no global renderer/detector/deployed claim. See MILESTONE_22_K_DEMO_AND_CONSOLE_CONTAINMENT.md / DEV-032.

## Completed M22h/i

H records actual legacy/adapter/SID boundaries and a concrete proposed opt-in mutually authenticated Nearby resource channel, no unreviewed production keys/grants/listener. Existing adapter v1 authenticates its pinned server plus scoped bearer; no mutual Nearby claim. New durable identity/permission semantics need the execution plan §4 decision before production migration. Proposed profile conformance/Android/LAN tests NOT RUN, not substituted by G. See MILESTONE_22_H_NEARBY_AUTH_PROFILE.md / DEV-029.

Maintainer decision received explicitly: **“हाँ, इसी सीमित दिशा में आगे बढ़ो”** for H's separate default-off mutual-TLS channel/new identity-permission namespace, preserving existing Android/chat/files/MCP and no automatic transfer of old ID/IP grants. This resolves the asked direction gate; do not request it again. It does not authorize dependencies/full builds/physical trials, real-user credential migration, automatic pairing/grants or broader privilege. Continue incrementally; no production channel is claimed until actual integration/conformance passes.

I removes unsupported outbound compute claims from actual periodic sendBeacon via its private inert header builder. Known Windows architecture and every unrelated serialized field retained, including old GeminiModel mapping. Legacy field17cases PASS before removal; desired omission10cases expected RED then all network/full Go/JS327/Flutter136 PASS. No network/hardware probe in new tests, no frontend or Android source change. R13 PARTIAL: legacy UI/filter demos and incoming declarations remain open. See MILESTONE_22_I_HONEST_DISCOVERY_METADATA.md / DEV-030. Production source scoped10insertions/34deletions plus one focused test file; no auth/permission/store/dependency/public field change.

## Completed M22j

Only a memory net.Pipe TLS1.3 feasibility test, no production API/channel/keys/grants.16subcases; focused repeat10PASS2.190s after two documented fixture corrections; identity/extensions/network PASS1.075s/3.155s/0.801s, identity vet/diff PASS. Parent source review confirms completed server handshake before marker, bounded close/join, explicit test-only ALPN/P256 and no grant simulation. No Android/control-protocol authentication claim. Both owned temporary profiles safely removed. See MILESTONE_22_J_TLS_FEASIBILITY.md / DEV-031. Proposed production profile and actual scoped/downgrade control remain unimplemented.

## M22l plan before edits

Approved new identity must reuse existing OS secret handling, not copy a second DPAPI implementation. Extract only current-user protect/unprotect byte primitives from extensions/secret_windows.go into internal/usersecret/dpapi_windows.go; actual existing extension save/load consumers delegate. Keep JSON/file bounds/atomic temp+rename/error mapping and persisted DPAPI format in existing owner, old paths/identity/grants unchanged. Return owned Go buffers after native LocalFree; clear transient plaintext buffer in caller, no secret logging. No new credential repository, real migration, listener, SDK, public contract or dependency. This is a small OS primitive prerequisite from the accepted storage direction, not claiming P3 complete or parallel whole-phase implementation.

Owned files: extension secret wrapper, new Windows primitive/tests and focused extension interoperability tests. Before source checkpoint/hash, old wrapper contract tests before edits, post-extraction raw DPAPI cross-read/owned-buffer/invalid data and existing adapter/revoke/persistence regressions. Run focused then full Go, relevant native vet/diff/preservation/schema; unchanged K JS334/Flutter136 gate unless affected source changes. Rollback primitive/delegation/tests together preserving old storage envelope and all prior work. Then design/use new namespace with explicit opt-in and fail-closed provisioning; no autogeneration on corruption or inherited grants.

### Completed L evidence

Old unchanged wrapper baseline PASS1.515s, shared native5tests/9subcases PASS0.596s, extension suite PASS3.516s, affectedvet/diff PASS. First empty-input assumption FAIL0.649s was corrected to direct native rejection, no production weakening. FullGo PASS exit0/60.631s; independent review PASS. Source wrapper afterD9355A7AF2A1F2811AD21387A84F07D2DD33E41126A5244E808AF6CDAD0ACCA0; baseline1956bytes retained at build/m22l-baseline. No real credential/grant migration or new storage envelope; buffer clearing has no erasure guarantee. See MILESTONE_22_L_SHARED_USER_SECRET.md / DEV-034.

## M22m plan before edits

Within explicit H approval: separate default-off control channel with one harmless windows.control.describe operation only; no Workspace values, provider/audio/Ollama probes, devices/media, grant conversion or WAN export. New internal/nearbycontrol package owns its TLS/control sessions; one explicitly approved client SPKI/scope/expiry held only in RAM per run. Both endpoints verify TLS1.3 key possession/pins/dates, new namespace distinct from legacy claims/adapters/SID. One bounded request per connection, fresh server-issued request ID bound to that connection, strict version/scope/size/cancellation/capacity/expiry, no legacy/plaintext fallback. Use standard TLS/CSPRNG, no new crypto or dependencies.

Explicit maintenance init creates a new versioned current-user DPAPI identity file only, never overwrites/regenerates an existing/corrupt identity; strict load/namespace/key match/bounds tests. No persistent permission grants in first slice. Root main opts in only with explicit bind/approved peer/exact scope/bounded lifetime; normal startup performs zero new identity load/init/listen. Maintenance init/check runs before desktop services; diagnostic uses the actual private client, not public SDK. Existing running app must say new startup options were not applied. Root owns optional server; add a narrow bounded shutdown callback before current tray os.Exit plus normal/failure cleanup. Do not claim P6 root lifecycle solved.

Owned new files: nearbycontrol identity/store/protocol/server/client + tests; root control option/composition helpers/tests; selective main.go and launcher.go hook/test. Preserve existing startup, legacy ports, installed Android, all media functions, adapter contracts and four MCP goldens. Source checkpoints/hashes for mixed main/launcher before edit. Test actual loopback TLS with temporary identities, missing/replaced keys/bad cert/profile/version/scope/replay/expiry/cancel/defaultoff/Close/admission and zero resource/provider calls; no physical resources/full app builds. Focused gates, fullGo/JS/Flutter cross-boundary, nativevet/diff/preservation/schema; scoped rollback root/hook/channel as one unit, L reusable primitive retained. New profile experimental/internal, no final public SDK contract claim.

## Historical M22j plan before edits

Test-only Go stdlib feasibility before any proposed production-channel adoption: new internal/identity/nearby_tls_feasibility_test.go, ephemeral memory keys/certificates and bounded test connections only. Verify both approved SPKI keys, required client proof, TLS1.3 and draft test-only ALPN; replacement at same synthetic route/name, missing proof, invalid/expired dates, unsupported profile, cancellation/deadline must produce no fixture operation dispatch. Do not add synthetic grant/policy logic, new production APIs, persistent keys/grants, shipped protocol/profile or Android code. This validates only a Go test configuration/standard TLS mechanism, not existing Nearby security, a final wire contract, platform support or grant/session policy. Run focused identity+affected vet and current Go regressions; unchanged JS/Flutter I gate remains applicable unless affected code changes. Report exact fixture scope/failure evidence. Rollback only new J test and owned documentation additions.

## Historical M22k plan before edits

Independent R13 containment/R22 newly found browser-rendering risk, no new feature/UI redesign. Active browser drawCyberHud/telemetry/graph uses seeded/generated analytics even over decoded live video, exports them without provenance; actual boxPilot observes the original video first. JSON console inserts JSON carrying peer-supplied names into innerHTML without text escaping. Use temporary synthetic strings/mocked canvas/DOM/export, no real user content or resource activation.

Owned files: internal/ui/web/app.js, index.html, new focused JS regression tests; save mixed-edit source checkpoint build/m22k-baseline before edit. Label existing banner/HUD/graph/JSON/export as SIMULATED demo analytics, generated standby distinctly, keep real display transforms/filter IDs/legacy field types. Add explicit simulated provenance to generated events and mark unchecked vector_db_ready false; correct dormant AI context wording only. Escape JSON text before highlight markup, including header text. Keep actual decoded input/boxPilot/approval/recording/snapshot/Stop and provider/consent behavior byte-unchanged; source-body baseline comparison plus existing fixture tests. Run RED/PASS security/provenance tests, full JS, affected Go embedding/HTTP contracts and diff/preservation/schema checks. No native dormant code cleanup/global R13/deployed claim. Rollback only owned label/escape/provenance hunks + test, preserving all prior edits; do not whole-restore mixed sources without hash/ownership validation.

## Historical M22h/i plan before edits

H: document the actual unauthenticated Nearby versus pinned-server adapter versus current-user IPC boundaries, a concrete opt-in authenticated Nearby channel proposal, compatibility matrix, test gates and explicit unresolved decisions. Internal design evidence only: no new listener, public packet, principal/grant persistence, Android code or automatic legacy grant conversion. Proposed new wire and durable semantics require specific review under plan §4; independent safe work continues.

I / R13: contain fabricated outbound compute data in the actual discovery beacon. Preserve exact identity/avatar/type/ack and configured AIHost/Provider/legacy Model fields, manual pairing, TCP hello, receiving peer metadata and routes. Extract only the current header expression into an inert private builder for tests; preserve it first, characterize against frozen old unrelated fields, then remove invented RAM/GPU/load/capabilities/model lists and unused literal helpers. Keep known Windows architecture, existing optional JSON shape; no hardware/model probe, startup work, new resource authority or frontend change. Source checkpoint `build/m22i-baseline/discovery.go` SHA8828CB5BCFB339B06AE7C59BBFDB5F3753C04BB8CD3BCCBD04B9F96010795FA5. Owned source: discovery.go and focused beacon tests only. Run before/RED/after tests, full Go/JS/Flutter cross-boundary gate, affected vet, diff/newfile/preservation/schema/dependency/index checks. R13 remains partially open for unrelated demo UI/CCTV; P2/P7 not complete. Rollback builder/call/removals/tests together using verified owned hunks; no real-data change.

## Completed 20.3a

Central production HTTP constraints PASS: nine focused Go tests (0.706s), full Go `go test -p 1 -count=1 ./...` exit0 (75.169s), JavaScript277 PASS (2.467s), diff/new-file whitespace PASS. First full Go attempt failed setup when concurrent test-profile cleanup raced package enumeration; stable rerun passed. No subsequent cleanup during full package enumeration. See `MILESTONE_20_3_LOCAL_INGRESS.md`. Source paths: new local_ingress.go/test; server.go Start two substitutions only. Bulk quotas remain R15 and no local-user authentication is claimed yet.

## Completed M21r / P1 extraction gate

Sole Workspace owner moved into resource, UI/IPC use it directly with injected existing adapters. Mechanical source comparison and assertion relocation inventory PASS; focused domain26/UI adapters PASS; full Go exit0/55.990s, JS327 PASS2.789s, Flutter136 PASS21.586s. Domain/extension vet and Linux test-only compile PASS. Full vet reconfirmed FAIL6 known native warnings; race BLOCKED CGO0, no waiver. Ten preservation hashes and exact MCP/dependency/index checks unchanged. See MILESTONE_21_R_PORTABLE_WORKSPACE_OWNER.md and MILESTONE_21_P1_EXIT_GATE.md. P1 PASS is only supported minimal composition; no general registry/headless/security/hardware/P7 claim. R13 legacy beacon literals remain active externally, excluded from new authority, not globally UI-only. R10/R14/R16 residuals remain. Next P2 fixture-backed identity/route/grant inventory before compatible extraction/migration decisions.

## Completed M22a/b

Identity/route/auth/grant/Android/WAN inventory recorded, synthetic route6tests/21cases and bypass4cases PASS. Exact legacy AI rule extracted with unchanged56-case consumer baseline and46-case portable guard, real TCP/revoke/status fixtures PASS. Shared full Go exit0/54.734s, JS327 PASS2.458s, Resource/AI vet/import/Linux test-only compile PASS; latest Flutter136/R gate unchanged. R03 claims, missing alias/separate-connection risks and native no-metadata bypass remain OPEN. See MILESTONE_22_A_IDENTITY_ROUTE_BASELINE.md and MILESTONE_22_B_LEGACY_AI_POLICY.md. No durable-policy/protocol/authentication migration. Next ACK correlation is a separate bounded source slice, not authenticated delivery.

## Completed M22d/e

Temporary history6tests/18cases PASS0.701s; desired ambiguityRED6cases reproduced0.308s; unique-read fix focusedPASS chat0.686/UI0.317s. FullGoexit0/55.343s,JS327PASS2.485s,affectedvetPASS, exactschemas/preservation/dependencies/diff unchanged. Actual forwarding/file reads now require one saved matching row; duplicates return existing404beforebytes/dispatch. Write/update/schema/aliases/Attachmentshallowsemanticsunchanged; realhistoryNOT_RUN. See MILESTONE_22_D_HISTORY_IDENTITY_BASELINE.md and MILESTONE_22_E_UNAMBIGUOUS_CHAT_LOOKUP.md. R20globalwrites/issuer/auth remainOPEN.

## Completed M22f

Existing actual SPKI hash/pin utilities now shared through internal/identity; adapter wrappers consume them, TLS/dateclock/network/grant behavior unchanged. Original/frozen characterization PASS1.513s, pure4tests/25cases PASS0.643s, allidentity/extensionsfixtures PASS; fullGoexit0/59.370s,JS327PASS2.394s, identity/extensionvet/Linux test-only compile PASS. Exactschemas/hash/dependencies/index/diff preserved. See MILESTONE_22_F_SPKI_IDENTITY_UTILITY.md. Hash/format remains no proof; no Nearby authentication or newprincipal/grant. Next requires evidence-backed principal/route/legacy boundary design, preserving actual handshake authority and approved trust root, before any negotiated/durable auth change.

## Completed M22g

Actual adapter transport now returns an opaque request-bound result; manager run+revoke require its same-attempt/endpoint/key/scope/action/instance binding before state acceptance. RealTLS negative/renewal/Pair/scope tests PASS; fullGoexit0/68.216s,JS327PASS2.274s,Flutter136PASS12.622s,affectedvetPASS. Exactschemas/preservation/dependencies/index/diff unchanged. Original transient automatic approval review credit failure executed no action; normal approved retryPASS, not bypassed. See MILESTONE_22_G_AUTHENTICATED_ADAPTER_RESULT.md and DEV-028 for complete ownership, tests, security limits and rollback. This is trusted in-process request correlation, not one-use permission or Nearby authentication. Next real P2 design must distinguish authenticated principals from legacy claimed IDs and separate negotiated profile/provisioning/grants, not add another unused trust flag.

### Historical M22g plan before edits

Goal R03/R10/P2: split unchanged wire externalReply from the actual trusted transport result consumed by ExternalManager. Private adapterRequest captures config/action/body and a unique nonzero-size per-attempt identity. Private adapterCallResult carries wire reply plus nonserialized binding to that attempt, validated endpoint/pin/operation/action and matching wire instance. Only real externalCall mints production binding AFTER its own pinned client.Do succeeds, response TLS is complete, and existing bounded/status/version/InstanceID/value checks pass. VerifyConnection/fingerprint alone never mints proof; no exported VerifiedPeer constructor, saved/live trustflag, new listener/protocol/keys/grants. Route remains location, pin remains approved key identity, permission remains current grant checks.

Manager consumes the typed binding against its captured request before existing metadata/observation validation; original context and locked epoch gates remain. Missing/wrong/replayed binding yields closed invalid_transport_result (default failed/stale), NOT remote identity_mismatch; preserve pairing and prior success/receipt. Remove validates bound revoke result or reports existing unconfirmed-remote wording. Saved VerifiedIdentity on reload remains configured pairing identity, never current proof. No format/wire/DPAPI/MCP/permission/generation/timeout/native/Android change.

Owned production: new extensions/adapter_transport.go private request/result types and fixed errors; external_protocol.go typed request input/result and final mint only; external_manager.go typed call port/consume at run+revoke. No generic registry/principal framework. Mechanical fixtures in external_test.go/receipt_test.go/reference_binding_test.go/snapshot_contract_test.go, plus two direct-call signature bindings in lab_job_test.go, using TEST-ONLY simulated trusted transport builders (no production bypass on nil proof). Existing assertions unchanged; actual local TLS fixtures remain evidence gate. Two old incomplete synthetic wire replies receive explicit expected Version/InstanceID only in those fixtures, never generic repair; saved goldens unchanged. New tests missing/tampered/replayedattempt/config/action/identity binding, real TLS issuance/keyreplacement/invalidresponse/redirect/timeout no proof, failure after success and revoke/lateepoch. Baseline existing focused tests before signature change, exact wire/MCP/golden comparisons and source hash/checkpoint; focused then fullGo/JS/Flutter cross-boundary gate, affectedvet/diff/preservation. No fullbuilds/deps/hardware/userdata. Rollback whole port+consumer+fixture unit, preserveA–F/P0/P1. This is trusted in-process port discipline, not protection from malicious same-process Go code or new Nearby authentication.

### Historical M22f plan before edits

Goal R03/R10/P2 crypto boundary: reuse actual adapter SPKI hash and pin-format rules in tiny internal/identity package, no new authentication scheme. FingerprintSPKI(rawSPKI []byte)string is SHA256→lowercasehex exactly old fingerprint; ValidSPKIPin(pin string)bool decodes exactly32bytes and requires lowercases exactlyold validPin. extensions keeps fingerprint(cert) wrapper dereferencing same RawSubjectPublicKeyInfo and validPin wrapper; actual server identity issuance and client TLS VerifyConnection consume these. Keep TLS1.3 callback, exacterrorstrings, cert-date TWOtime.Now reads, explicitpin trustroot, grant/operation/endpoint/proxy/DNS/redirect behavior entirely unchanged. Do not reuse secret-validation semantics merely because itshex format matches.

Files: new identity/spki.go/tests and explicit stdlib-import guard; extension/external_protocol.go only hash/pin wrappers/imports; new extensions/identity_contract_test.go baseline wrapper characterization BEFORE wiring. Preserve nilcert panic behavior at wrapper, emptySPKIhash behavior ashash only/notvalidcert proof, strictpinformat includinguppercase/space/length/hex, distinctSPKIvswholecert. Domainhelper names/docs do notclaim proof withoutTLS or identityforNearby. No new trustlevel DTO, newlistener, keys/store/credentialmigration, dependencies, publicSDK or Android change. Actual external TLS/pair/read/replacement/scope/revoke tests mustpass, plus frozenMCP/Workspace, fullGo/JS, pureLinux testcompile/vet/diff/preservation. Rollback sharedhelpers+wrappersasunit, preserveA–E. Before-source hashes and focusedoldbaseline first; no grant/token material in tests/logs.

### Historical M22d/e plans before edits

D is test-only: new chat/history_identity_baseline_test.go uses temporary histories/handwritten legacy JSON to characterize exact schema/reload, legitimate same-ID status refresh preserving both reactions, cross-peer/direction/AI/WAN ID overwrite limits, aliases/address reuse and transport switches. AddMessage remains unchanged. No realhistory, migration, DB, inferred authenticated issuer or new durable key. Document all ID-only consumers before dedup changes; a local AddMessage-only fix would leave read/reaction/forward paths ambiguous.

E is narrow actual query containment: new chat-owned FindMessageByID returns (message,true) ONLY for one matching saved row under readlock, false+zero for missing OR duplicate ID. Existing ui.storedChatMessage delegates; forwarding and stored-file HTTP routes retain same API/status/unique results. Preserve existing unique empty-ID lookup compatibility if exactlyone row (no new input normalization); duplicates including identical rows fail closed, no ID/path/details in new errors because existing404responses remain. No changes to AddMessage/reaction/update/serialization/path authorization or attachments' legacy shallow value semantics. This is ambiguity rejection at two reads, not issuer dedup/authentication/R20completion.

Files E: chat/history.go one new method, ui/chat_forward.go lookup body only, new chat/history_lookup_test.go and ui/chat_lookup_ambiguity_test.go. First desiredUIduplicate tests mustfail old first-match lookup using preseeded temp JSON/files and no remote transfer (empty synthetic discovery); then implement readlock unique scan and test normal/missing/empty/duplicate, no storage rewrite and actual404beforetransfer/file bytes. FullGo/JS and affectedvet/goldens/diff/preservation gates after all writersstop. Keep imported JSONunchanged bytes; no globalindex/cache/newauthority. Rollback E lookup+UIdelegate+Etests only; Dbaseline retained. P2 remainingauth/history-write migration requires separatedesign; no actualpersistent rewrite authorized.

## Completed M22c

Actual awaitDelivery now correlates sent nonempty MsgID, preserves legacy empty-ID/no-ACK/error precedence. Desired prepatch wrong/missing-ID tests expectedFAIL reproduced1.351s; postpatch mobile/storage/metadata focusedPASS1.684s, full Goexit0/56.587s, JS327PASS2.656s, affectedvetPASS. Fixed new error exposes no IDs/body; old save errors unchanged. Current Windows/Android source compatible, deployedphoneNOT_RUN. See MILESTONE_22_C_DELIVERY_ACK_CORRELATION.md. This is correlation only; R03 peer proof/R20 issuer-history scope remain OPEN.

### Historical M22c plan before edits

Goal R20: require reply.MsgID to equal the sent nonempty header.MsgID in actual transfer.awaitDelivery after its existing ACK type/status check. Current Android source already returns chat/file msg_id (nearby_service.dart1495/1615) and validates outgoing correlation2287. Preserve empty sent-ID legacy behavior (cannot establish correlation), RequireAck false branch, existing60s deadline, type/status/error handling and logging. Reject absent/mismatched ID with one fixed redacted reason; do not echo untrusted ID/body. No sender authentication claim, new wire field/Android edit, signature/generation/grant/history policy change.

Owned paths: transfer/client.go one validation hunk, new transfer/delivery_ack_test.go using net.Pipe/fake conn only. First run desired negative tests on current code and record expectedFAIL for missing/mismatchedID; then patch and verify match/wrong/missing, empty sentID/null compatibility, not-requested path/no read, malformed JSON/disconnect/type/status failures and no untrusted error echo on correlation mismatch. Existing mobile storage-before-ACK/chat/file/reply fixtures plus Go/JS/golden/diff/preservation gate. Rollback hunk and new test only; preserve P0 sender/bounds/context and A/B changes. No builds/deps/realpeer. P2/R20 overall still open (issuer/conversation dedup and authenticated data-plane binding later).

### Historical P2 / M22a plan before edits

Goal R03/R04/R17/R19/R20: evidence inventory of claimed peer identity, route confirmation, authenticated adapter principal, trust/grant stores and actual consumers. Trace LAN WireHeader/discovery/manual/hello, ConfirmTransferPeer/data-plane selection, AI access, incoming-media binding, Android compatibility, WAN Firebase routes, adapter pin/grant/revoke and IPC identity. Read only production; add no new protocol/grant/trust or persistent migration. Establish exact compatibility fixtures and classify unknown/unverified/route-confirmed/pinned-key separately. Use synthetic local-only tests of actual seams (never realpeer/userdata), document fail-open legacy gaps honestly. Then choose ONE actual reusable compatible boundary; no generic unused trust framework. Any cryptographic negotiation/migration/dependency/hardware decision requiring newauthority remains explicit.

Owned artifacts for this inventory: new MILESTONE_22_A_IDENTITY_ROUTE_BASELINE.md plus status/decisions/risk updates, optional narrowly scoped protocol/claim characterization test files only after inventory explains exact existing expectations. Source remains unchanged at R baseline until separate implementation plan. Run focused then affected regressions if tests added; no repeated build/hardware. P2 gate not satisfied by this inventory alone.

M22a test scope after source inspection: new internal/network/identity_route_baseline_test.go invokes actual confirmTransferPeer with injected synthetic probe (no socket), recording route/lease/mismatched-claim rejection and the LIMITATION that matching self-declared IDs or omitted alias are accepted without key proof. New internal/transfer/recipient_route_baseline_test.go characterizes the existing missing/empty PeerID bypass without dialing. These are explicit legacy baseline fixtures, not approval of their trust model; future intentional security tightening must replace the limitation expectations alongside migration/protocol review. No production changes. Existing tests already cover fragmented hello/reconnect and synthetic transfer bounds. Focused package then full regression contracts must pass; no full app builds or actualphone/WAN requests.

### Historical M22b plan before edits

Goal R03/R04 policy separation without auth migration: extract EXACT ai.PeerAllowed/SharedAccess decisions into resource.LegacyNearbyPeerAllowed(allowed,revoked []string,presented ...string) and LegacyNearbyAISharedAccess(enabled,share bool,allowed,revoked []string,presented ...string). Thin ai wrappers retain signatures/config/reasons; three real consumers remain TCP admission, per-delta revoke and UI status. Explicitly document all presented IDs as unverified legacy claims; an allow result is not key proof and creates no grant. Preserve exact alias iteration, matching, disabled/share precedence, conservative address/manual denials, IP/manual allow exclusion, empty/unknown IDs, case/whitespace/raw-string semantics; no new normalization/expiry/store/durable-policy changes.

Files: new resource/legacy_ai_access.go/tests, stdlib net/strings reviewed import guard additions, ai/access.go wrappers, new ai/legacy_access_contract_test.go characterization first run ORIGINAL then unchanged after. No transport/Android/schema/credentials/model/native change. Focused pure and actual TCP/mock-stream/revoke/UI fixtures, shared A/B full Go/JS/exact-MCP/diff/preservation gate after all writers stop; latest Flutter136/R unchanged. Rollback rule/wrappers/import allowlist together, preserve A and P1. R03 spoofing and authenticated migration stay OPEN, requiring separate standard-channel/compatibility work. No unused generic policy authority; only actual current decisions move.

### Historical M21r plan before edits

Goal R10/R14: move the actual sole resourceWorkspace owner into resource.Workspace, constructor WorkspacePorts storing required Peers/Phone/Local/Audio/Scale and optional Extensions/Emit. Private state/mutex/epochs/busy/cancel move ONCE, UI stores *resource.Workspace directly. Public Snapshot/SelectPeer/Check/PeersSnapshot and unchanged ErrWorkspaceBusy; constructor executes no ports. Preserve whole method order, cached peer acquisition before lock, lazy completion, two results/cap4,90s context, cancellation vs deadline distinctions, sticky invalidation/missing-peer asymmetries, view clone and emit-under-lock. Required callbacks remain required; no fallback/new contract. Sole resource owner is data/orchestration, not root headless runtime or generalized registry.

Production files: new resource/workspace_runtime.go, stdlib errors/sync import guard; UI resource_workspace.go reduces to projection/composition, server.go pointer type, resource_workspace_handlers.go API use and busy sentinel, launcher.go IPC callback. UI phone codec/config/scale remain adapters. Add a reusable real completion transition helper used by owner and UI codec tests, retaining original deadline/association/time order and no I/O; this avoids exporting owner mutation hooks. No grants/protocol/schema/native changes.

Tests: relocate private-owner workflow/selection/cached-copy/peer-lock/phone-admission fixtures into package resource, preserving semantic assertions with typed fake ports. UI retains raw codec/transport/peer projection, actual HTTP/scale/extension/Ollama factory tests via constructor/public API and mutable TEST-owned source closures, no runtime mirror/test setters. Maintain explicit old→new test inventory; source assertion tests are not discarded to obtain compile success. Pre-move Q full gate PASS58.899s/JS327; hashes/inventory captured. Acceptance: constructor0ports, real public consumer wire/path, unchanged HTTP/IPC/four MCP schemas, cached0reads, domain only stdlib, mechanical body/order comparison; focused then full Go/JS/Flutter cross-boundary suite, portable testcompile/vet/diff/preservation. Rollback owner+composition+test relocations as one unit, preserve A–Q. No full app builds, dependencies, hardware, commits. P1 exit audited separately after R; full native vet/race debt retained.

## Completed M21q

Actual phone port now returns lazy typed completion; raw reply/error codec resides only in UI adapter. Original/after characterization PASS, explicit nil/current-context/no-eager-decode tests PASS; full Go exit0/58.899s, JS327 PASS/2.584s, domain vet/import/Linux test-only compile PASS. Ten preservation hashes, dependencies/index and exact MCP golden unchanged. See MILESTONE_21_Q_LAZY_PHONE_COMPLETION.md. No provider/permission/lifecycle policy change. Next sole Workspace owner moves once into resource, with private-state tests relocated and public UI integration retained; P1/P7 still pending.

### Historical M21q plan before edits

Goal R10/R14: actual phone port returns resource.PhoneBatteryCompletion, a context→typed-facts function over an already-returned reply. Existing network I/O runs once in the same runCheck goroutine. UI workspacePhoneProvider wraps transfer.RequestPhoneTelemetryContext; new UI workspace_phone.go owns raw batteryReply, unchanged workspaceBatteryReply error/map classification and lazy completion constructor. Owner's channel/apply use only completion; capture time first, check deadline then current association, invoke at most once with CURRENT check ctx, apply existing pure outcome. Nil completion is ordinary empty reply (generic failure on associated route; disconnected for unreachable peer), never a missing channel event or invented cancellation. No I/O during completion decode or saved snapshots. Keep drain/epoch/busy/cancel/emit under-lock semantics unchanged.

Owned paths: new resource/phone_snapshot.go and ui/workspace_phone.go; resource_workspace.go phone field/channel/apply/adapter-composition hunks and removal of moved raw type/helper only. Fixture provider bindings in resource_workspace_test.go/workspace_copy_test.go/workspace_ollama_port_test.go; direct raw-apply binding changes in workspace_battery_test.go. New workspace_phone_port_test.go characterizes old provider-vs-interpretation timing (counted Timeout), deadline/disconnected/stale/cancel, busy and repeated cached reads BEFORE source change; only binding helpers change afterward; add explicit nil-completion fail-closed test after wiring. Preserve all earlier assertions. Before-q resource_workspace.go SHAF7B3C8A40AC7FEBB61286740BAE4655451B30DFED979959FD627F24A9FB0FDB2. Focused before/after, full Go/JS/schema/cache/portability/vet/diff/preservation gates; rollback type/channel/adapter/test-bindings unit only, preserve A–P. No auth/session/API/dependency/permission change. Then sole-owner migration, no duplicate state/public test setters.

## Completed M21p

Actual owner consumes portable cached peer visitors; UI captures discovery copies before lock and projects lazily/repeatably. Old/new characterization and async/HTTP gates PASS unchanged assertions; full Go exit0/54.919s, JS327 PASS/2.390s, domain vet/import/Linux test-only compile PASS. Exact schemas, preservation/dependencies/index unchanged. See MILESTONE_21_P_CACHED_PEER_PORT.md. Remaining phone completion then sole-owner move; P1/P7 incomplete.

### Historical M21p plan before edits

Goal R10/R14: replace Workspace's raw models.Peer callback with portable resource.PeerSnapshot, a synchronous repeatable visitor over ONE already-captured ordered cache batch. Production calls discovery.GetPeers before returning the visitor and before owner.mu, using its existing copied/sorted peer objects; project lazily via unchanged workspacePeer. The visitor starts at index0 for every visit, stops on false and retains no visitor callback. No full second projected slice, new cache/sort/dedup/trust/discovery/network request. Nil snapshot is empty. UI keeps model→claim/scope projection, owner consumes portable values for identical ordered first matching in select/refresh, and existing UI picker stays [] with at most100 values.

Owned paths: new resource/peer_snapshot.go; ui/resource_workspace.go port/visitor/projection producer/composition and loops; resource_workspace_handlers.go bounded peer visitor. Mechanical fixture bindings only in resource_workspace_test.go, workspace_selection_test.go and workspace_ollama_port_test.go (same assertions). New workspace_peer_port_test.go characterizes old cache acquisition outside lock/no-selection capture, frozen copied input, repeated same-selection scan, first-match and UI 100 cap before source change; only its acquisition binding helper changes after. Use poison nil raw entry after stopping boundary to detect unwanted extra projection without test-only production hooks. Add post-wiring producer repeatability/nil/early-stop tests if required. Run focused old/new plus actual async/selection/HTTP/schema/cache gates, full Go/JS, portable compile/import/vet/diff. Before-p resource_workspace.go SHA6AE28D7705D16DF717573A177A5D5457811FB23D83630D5CFF56A176CCC74813. Rollback visitor/port/fixture binding unit only; preserve A–O. No broader identity or lifecycle fix. Remaining lazy typed phone completion then sole-owner move.

## Completed M21n/o

Configured metadata callback now reads AI config only at existing explicit-check invocation, no startup/cache probes; production before/after tests PASS unchanged. Fixed namespace tests only characterize actual bundled+one-external composition and limitations, zero provider calls. Shared full Go exit0/52.994s, JS327 PASS/2.365s, domain/extension vet PASS; exact schemas/preservation/dependencies/index unchanged. See MILESTONE_21_N_CONFIGURED_METADATA_PORT.md and MILESTONE_21_O_FIXED_NAMESPACE_EVIDENCE.md. No generalized registry, live inference or P1 completion claim.

Next read-only design established: cached PeerSnapshot visitor, acquired before Workspace.mu, capturing one copied ordered discovery batch. Synchronous by-value iteration, false stops immediately, repeatable from index0 because same-selection select scans twice. UI gets raw GetPeers copies outside visitor then projects lazily; avoid a full second projected slice or GetPeers under owner mutex. Preserve original first-match/claim semantics and no-selection capture. Test capture lock/order/count, early projection stop, frozen copy, repeat scan, UI 100 cap and empty array/nil discovery. After peer port, prepare lazy typed phone completion and move sole owner; no mirrored state/test setters. No peer source edit yet.

### Historical M21n plan before edits

Goal R10: remove models.AIConfig and a config getter from the Workspace owner's local-readiness callback. The existing local callback accepts context only; UI composition reads current configured AI once inside that callback and calls unchanged ai.DiscoverLocalOllama. Preserve its invocation in the existing local-check goroutine, same timing/config consistency/context/provider, no startup/cached probe or generation. Do not capture config at factory/startup. No change to My AI, shared permissions, remote endpoint handling, readiness statuses, provider/native/session code or schemas.

Owned paths: resource_workspace.go local field/config removal, runCheck invocation and production closure only; signature-only fixture binding changes in resource_workspace_test.go/workspace_copy_test.go. Cached-copy test's old config getter trap is folded into the existing local callback trap since the owner no longer receives that getter; source-consumer timing gets a new actual-production characterization workspace_ollama_port_test.go, run first on old source. Fake loopback metadata servers verify no startup/cache request, changed config used at explicit check and checked model stable even if config changes during response; zero generation, phone mocks only, no grant change. Run before/after focused, full Go/JS/schema, portable/diff/preservation gates. Before-n resource_workspace.go SHA99B5FCCCF657FF45203F9B6403A80F6B63571763CB6F9097E01077B6C0C98F13. Rollback closure/signature unit only and preserve M21a–m. Peer/phone portability and sole-owner migration remain later; no unused registry.

### Historical independent M21o test-only plan before edits

P1 namespace evidence, no production change: add only internal/extensions/fixed_namespace_test.go using existing fake saved-state fixtures and real Manager.Capabilities/catalog validators. Cover fixed bundled plus one mutually exclusive approved external profile, distinct declared IDs/actual observed tuples and order, within-manifest duplicate rejection, profile spoof/extra-operation rejection and zero provider calls during cached composition. Characterize that separate-manifest validation is NOT global reservation. No new merge/dedup/registry policy or SourceID field; generalized registration/multiple external instances remain unsupported. O is independent of N's UI callback and can be prepared in parallel; do not edit tests during the shared full gate. Rollback this test file only. Record a separate scope/limitations report after focused plus shared full Go/JS contracts pass.

## Completed M21m

One UI-composed scale owner now serves explicit action and required cached Workspace callback, no concrete scale dependency in owner logic. Before/after production tests and 32-way shared identity PASS; 0 cached requests, 1 explicit GET, 1 subsequent failed GET preserving stale zero, no controls. Full Go exit0/55.674s, JS327 PASS/2.655s; exact schemas/ten hashes/dependencies/index unchanged. Binding-only fixture edits preserve old assertions. See MILESTONE_21_M_CACHED_SCALE_PORT.md and DEV-017. P1/P7 not complete; next portable peer/My AI composition and sole-owner migration, with lazy typed phone completion and fixed-scope namespace evidence.

### Historical M21m plan before edits

Goal R10/R14: remove the concrete workspaceScale dependency and implicit scale construction from resourceWorkspace. Required private scaleSnapshot callback (like existing audio) supplies saved state only. HTTPServer composition owns one lazily initialized workspaceScale behind resourceScaleOnce/accessor; production Workspace callback and existing explicit read handler use the SAME instance. Constructor makes no request/config read. Scale read method/config/freshness/revision/timeout/tare behavior unchanged. Explicit scale handler no longer reaches through Workspace.mu/initLocked; HTTP/status/JSON and action guards unchanged. No fallback state, second cache, mutable registry or new route.

Owned paths: resource_workspace.go field/init/view/production callback only; resource_scale.go accessor only; server.go two composition fields; resource_workspace_handlers.go explicit scale accessor hunk. Four test binding changes only (workspaceFixture, battery fixture, cached-copy fixture and actual scale-handler fixture), assertions preserved. New resource_scale_port_test.go characterizes production shared owner, cached no-read path, one explicit read and failure retention BEFORE source edits; only its scale-access binding helper changes afterward. Baseline source hashes recorded before edits. Tests focused old/new, parallel accessor identity, exact HTTP/Workspace/MCP contracts, full Go/JS/portable/diff, preservation. Rollback these composition/binding hunks together, preserve all M21a–l. Later move sole Workspace owner once, without mirrored state/public test setters. Required callback is documented; audited constructed snapshot fixtures bind it explicitly (zero-value owner already required peers/audio).

## Completed M21l

Actual battery outcome now uses whitelisted typed facts and a portable owner transition, preserving lazy error inspection and exact result precedence/time/history. Before/after characterization PASS unchanged, full Go exit0/88.368s, JS327 PASS/2.661s, domain vet/import/Linux test-only compile PASS. Ten preservation hashes, all prior characterization files, exact four-tool golden and dependency/index checks unchanged. See MILESTONE_21_L_BATTERY_OUTCOMES.md. P1/P7 remain incomplete; continue actual sole Workspace owner boundary planning/migration, with no mirrored state or public test-only setters.

### Historical M21l plan before edits

Goal R10/R13/R14: move applyBatteryLocked's actual outcome decision into resource using whitelisted typed PhoneBatteryReply facts and explicit time/context-deadline. UI translates existing transfer/net errors and battery map only when deadline/route association permits; use one shared pure association predicate so existing lazy error interpretation remains unchanged. Preserve status/reason precedence: context deadline, disconnected/route-session mismatch, reply timeout, reported telemetry kind (including empty/unknown), generic failure, battery object/float64 finite integral 0..100 validation, charging default false. Only success replaces LastSuccess/clears invalidated; failure retains prior success/time and support/readiness. Raw GPS/provider bodies/error text never enter the domain reply. No new grant or identity check; epoch/ctx-cancel and providers remain in runCheck.

Owned paths: new resource/workspace_battery.go/tests and ui/workspace_battery_test.go (before/after exact characterization), replace only applyBatteryLocked body plus add narrow typed reply conversion in ui/resource_workspace.go. Add standard-library math to the existing explicit domain import guard. Characterize old success/zero/invalid/error/precedence/stale behavior first, then pure fixtures and unchanged UI tests, actual async/cached paths, Go/JS/goldens/portable/diff gates. Before-l resource_workspace.go SHA256 36EC2A229FF267DC5BB27F1814293500BB61DF86D66A9B239C2CDFA7F45400C7. Rollback this decision/adapter unit only; preserve M21a–k. This is an owner transition, not an externally returned snapshot: retain previous LastSuccess identity and live timestamp semantics on failure; do not clone/Round owner state. No ordinary polling/provider activation/permission change.

## Completed M21k

Pure selection effects are wired at the existing real refresh boundary. Original/after characterization PASS unchanged, full Go exit0/74.775s, JS327 PASS/2.637s, portable vet/import/Linux test compile PASS; exact schemas unchanged. Sole UI owner, matching order, sticky invalidation and missing/offline asymmetries retained. See MILESTONE_21_K_WORKSPACE_SELECTION.md. Next typed battery decision is authorized without routine review; P1/P7 not complete.

### Historical M21k plan before edits

Goal R10/R14: extract the actual refreshLocked route/session/claimed-ID decision into pure resource.ReconcileWorkspaceSelection(previous, matchedCurrent), with a detached next selection and invalidate/reset-check/clear-last-success effects. UI retains ordered discovery matching/conversion, mutex, selected/battery/workflow, epoch and cancel authority. No provider or concurrency migration, new registry, permission/trust/status/wire policy. Claimed identity remains unverified. Preserve sticky invalidation, first-match behavior, name/scope-only changes, stable-identity route history retention and the no-match branch's existing lack of epoch/cancel/workflow reset.

Owned paths: new internal/resource/workspace_selection.go/tests, new internal/ui/workspace_selection_test.go (before/after characterization), only refreshLocked's decision/effect hunk in existing ui/resource_workspace.go. Before-k file SHA256 6991FB2574B34B198D31134945FF62F05432CE310E356342EB5188BCA16544C2. Tests old/new exact effects, aliases/input immutability, stable/legacy/offline/missing/replacement, ordered matches; retain real async late-selection/disconnect/cancel and cached zero-read tests, full Go/JS/schema gates, portable checks/diff. Rollback helper/tests and that refresh hunk only; preserve M21j copier and earlier SnapshotQuery changes. Do not repair broader identity/cancellation semantics in this extraction. Acceptance passes permit next authorized P1 seam without routine approval.

## Completed M21j

Actual cached Workspace boundary now uses portable typed detachment, same owner/locks and schemas. Before/after characterization PASS unchanged; full Go exit0/63.094s, JS327 PASS/2.382s, domain vet and Linux test-only compile PASS. Copy benchmark100x: 64,513ns/14,892B/44alloc to 1,620ns/2,480B/18alloc; no capacity claim. Ten preservation hashes, four-tool MCP golden and dependency/index checks unchanged. See MILESTONE_21_J_WORKSPACE_SNAPSHOTS.md for scope, invalid-input serialization caveat and rollback. P1/P7 not complete. Next: pure selection reconciliation effects, existing owner remains authoritative; characterize old behavior first.

### Historical M21j plan before edits

Goal R10/R14: replace the actual unchecked JSON copy in ui.cloneWorkspace with a portable typed resource.CloneWorkspace. Existing Workspace/extension/audio/scale owners, locks, permissions, selection/epochs, freshness, provider reads and response schemas stay unchanged. First run characterization on old copier: complete nested state, nil/empty/omitempty, numeric zero vs job field absence, all mutable pointers/slices, duplicate pointer independence and time.Equal semantics. Reuse prior handwritten Workspace and exact MCP schemas; no auto-updated golden.

Owned paths: new internal/ui/workspace_copy_test.go (old/new characterization, real cached snapshot/no-provider tests and small benchmark), new internal/resource/workspace_copy.go/tests (typed pure clone), ui/resource_workspace.go clone wrapper body only. Copy selected peer, battery success/attempt, scale success/attempt, audio session/transition, Ollama time, workflow and nested battery/check times, extensions/observations/jobs. Preserve old omission canonicalization (empty extension slice becomes nil, non-number value absent), copy times without monotonic state, retain invalid nonfinite values as invalid rather than manufacturing valid zero readings. Source/receipt/attempt semantics do not change.

Acceptance: characterize first on original copier; same valid JSON/typed values afterward; returned mutation cannot alter owner or sibling copies; repeated cached snapshots invoke zero phone/model/gateway/extension providers; previous HTTP/IPC/MCP/Agent fixtures pass. Run focused then full Go/JS (Flutter at cross-boundary/phase gates), portable import/test compile, diff/new-file checks; benchmark before/after same bounded fixture, no capacity claims. Rollback only new clone/test files and wrapper body together, preserving M21a injection and every other earlier hunk. No new UI/registry/framework/route/dependency/build or hardware activation.

## Previous checkpoint before M21j

M21g removed actual MCP→UI dependency with shared Windows metadata helpers; full Go64.342s/JS327 PASS and exact HTTP/MCP schemas preserved. Full vet reconfirmed six baseline unsafe-pointer warnings, with all new alias warnings fixed. M21h actual typed reference binding PASS (full Go81.290s/JS327); M21i shared reported-job rule PASS (full Go74.876s/JS327, domain/extension vet PASS, Linux resource test-only compile). Latest unchanged Flutter136 gate remains valid from M21e. See each implementation report for exact files and rollback. No full app build/commit/push/dependency/physical activation.

Final preservation/diff: all 10 baseline maintainer/R01/report hashes PASS; dependency files unchanged, no staging, HEAD unchanged. Owned new-file/document whitespace and git diff --check PASS. Removed only five verified task artifacts/profiles (13,063,741 bytes), retaining user builds and installed caches. No test process remains running.

Next exact action: inspect `cloneWorkspace` in ui/resource_workspace.go (unchecked JSON roundtrip under the existing owner lock). Characterize full nil/empty/omitempty, zero, source/receipt/check times, nested workflow/battery/scale/audio session/transition and extension job copying before implementing a typed resource.CloneWorkspace. Reuse existing pre-extraction Workspace/MCP goldens; preserve filtering, freshness, one owner and zero provider calls. Do not create a second registry/cache or move selection/workflow policy in that copy slice. No next-slice files have been edited and no tests remain running at checkpoint. Continue without routine approval.

Remaining P1: Workspace selection/workflow ownership still UI-bound; statuses mostly legacy strings; no global namespace/duplicate-registration lifecycle proved by tuple equality. Current cached query fixtures/benchmark are real but not an indexed lookup/capacity claim. P2–P10 not started. P7 is still the required gate before new dynamic UI; at P8 analyze the entire maintainer reference folder first. Public SDKs last.

### Historical M21i plan before edits

Goal R10: move the actual OS-neutral reported-job rule out of lab_job_windows.go into resource.ValidJobStatus(job, now). Three existing consumers reuse a thin validJob wrapper in adapter.go: configured local file reader, server typed-value validator and client observation validator. Preserve exact ASCII 1–64 ID regexp, five status tokens, nonzero source timestamp and rejection only beyond now+5s (exactly +5s accepted); arbitrarily old nonzero source timestamps remain declarations, not execution/recency proof. No normalization/new age/clock validity policy.

Files: resource/job_validation.go/tests, regexp added to explicit stdlib import guard; remove only jobIdentifier/validJob and regexp import from lab_job_windows.go, add wrapper in adapter.go. File size/schema/drive/path/symlink/I/O checks, fields/units/JSON, source-kind/observation-age, grants/epochs/receipt remain unchanged. Deterministic tests nil/zero, all statuses, ID bounds/charset, +5s/+5s+1ns, old declarations and immutable input; existing real provider/approved-read/reference/time/schema regressions. Focused then relevant full Go/JS, portable test compile/diff. Rollback pure rule and wrapper as a unit, preserve M21a–h. No unused registry or public SDK.

## Completed M21h

Actual bundled/external binding uses portable four-field references and typed redacted errors; legacy status/pairing preserved. Pre/post consumer characterization PASS; full Go exit0/81.290s, JS327 PASS/2.473s, domain/extension vet PASS, Linux resource test compile PASS, exact MCP schemas unchanged. Full native vet/race debt retained. See M21h report. Tuple matching is not global namespace ownership or authorization; Workspace orchestration remains UI-owned.

### Historical M21h plan before edits

Goal R10: extract the actual four-field observation binding rule used by bundled Manager.Test and external read acceptance into portable resource. Comparable OperationRef has separate ExtensionID/OperationID/DeviceID/SourceID; exact opaque equality, no concatenation/normalization/route/name/authentication claim. Typed errors contain only closed kind/field enums, no IDs or payload. Reject nil observation and incomplete expected references. Keep pinned-instance/source-suffix derivation in extensions.

Files: resource/reference.go/tests; extensions/adapter.go returns validation error; external_manager.go consumes it but preserves legacy `invalid_observation` status/pairing; manager.go shared binding check; focused consumer tests. Value/unit/provenance/job/time, TLS/grants/approval/epochs/receipt and public JSON unchanged. Never stringify DeviceID payload mismatch as transport `identity_mismatch`. No registry/cache/namespace authority/new command API. Tests each mismatch/missing/nil, opaque tuples, stale success/receipt retention/pairing, numeric zero/job/time and exact MCP schemas. Run focused then full relevant suites/diff. Rollback matcher and consumer/assignment hunks together; preserve M21a–g.

## Completed M21g

Shared provider PASS; actual MCP dependency graph excludes UI. Exact HTTP/four MCP schemas unchanged; one enumeration, PCM/capture/session preserved. Final full Go exit0/64.342s; JS327 PASS/2.718s; unchanged Flutter136 gate retained. Full vet FAIL exactly six baseline unsafe-pointer warnings, one relocated; all eight alias-literal warnings corrected with identical values. No media activation/full app build. See M21g report. P1 overall gate pending.

### Historical M21g plan before edits

Goal R10: remove MCP's UI dependency for WASAPI metadata using one shared Windows provider. Move the existing COM/thread/device/enumeration helpers and metadata projection into `internal/windowsaudio`, importing resource directly. Keep lazy DLL/proc variables private and expose only needed internal primitives, including CreateCOM/Free. UI keeps narrow old-name helper wrappers/type aliases; native `.call` becomes exported `.Call` mechanically. Preserve GUID/vtable ABI, call arguments, eRender/eMultimedia/active flags, thread scope/release order/HRESULT behavior. Keep all PCM parsing/conversion, capture startup/cleanup/guards, resolved endpoint identity, detector, session and workflow ownership unchanged. Discovery never activates IAudioClient.

Production paths: new windowsaudio/native_windows.go and discovery_windows.go; ui/loopback.go shared helper removal/forwarding; ui/audio_capability.go metadata compatibility projection/injected enumeration; cmd/nearmitra-mcp/main.go provider import/callback only. Existing default-switch test gets a narrow CreateCOM/.Call adaptation, with opt-in OFF. Add provider fixture tests and dependency guard (no UI/AI/config import, no MCP transitive UI). Existing HTTP exact response, one enumeration, capture/session/activity and all four MCP schemas must pass unchanged. Run focused then full Go/JS; Flutter gate retained if no cross-platform source change. No full app build, hardware capture, dependency, grant, protocol, UI framework or SDK change.

Before hashes: loopback.go 95D2243DF3A6388E52AB92A77211BFF7E9A8FC51EDBD59D9474FF2F9B773B173; audio_capability.go E7391B24CC90BE3595388A9F90F851589DFFF5B0EB6BF807B936CE541A114449; MCP main.go 711BE6F3A8A7CA6D3C3D58DB69C4CD7FCEE383186F7ED3A8B6749B85CCA16925. Rollback this provider/helper/metadata/MCP hook unit only; preserve all preceding working hunks. Known unsafe-pointer warnings may move files; do not count relocation as a fix. Native cancellation remains pre-entry only. Test-only executable compilation is permitted; no desktop app launch/build.

## Previous accepted checkpoint

M21f full Go exit0/58.451s, JS327 PASS/2.293s; latest Flutter136 PASS/12.861s unchanged after M21e. Exact four-tool MCP schema, resource stdlib import guard and Linux test-only compile PASS. Ten preservation hashes PASS; dependency files and staging unchanged. Known task-owned temp artifacts cleaned (64,149,992 bytes in final batch); user builds/caches retained. See M21f report for paths/rollback and actual endpoint-metadata enumeration caveat.

Next exact work: finish read-only mapping of shared WASAPI COM/thread/device helpers in ui/loopback.go and audio_capability.go plus opt-in default-switch tests; plan a narrowly scoped Windows metadata provider before editing. MCP's sole UI use is DiscoverWindowsAudio; a production native provider should remove that edge while UI retains its injected enumeration seam and one-enumeration HTTP result. Move shared COM primitives once (no copied enumerator), keep capture startup/endpoint/session/PCM/detector/lifecycle unchanged. Verify pure metadata fixtures, HTTP/MCP schema goldens and native cancellation limits. No native extraction has been implemented. Worker agents exhausted session credits; root completed M21e/f gates, with this checkpoint for continuation. No routine approval needed.

Remaining P1 gate: actual native/provider boundary, concrete resource-reference/namespace/error consumer, broader orchestration and typed readiness/attempt semantics; no independent Kernel/headless completion claim. P2–P10 remain not started; new UI blocked until P7 and public SDKs last. Existing race/full-vet debt is unchanged.

### Historical M21f plan before edits

Goal R10: move the existing Windows metadata view types and minimal query orchestration into portable resource, with injected audio/Ollama metadata ports. Actual capabilities.Discover remains the compatibility adapter: it supplies the existing audio callback and reads configured AI once inside the Ollama callback; only this adapter imports AI/models. Preserve execution order (audio then config/probe), cancellation context, audio inclusion on Ollama failure, permission/session-unknown text, observation timestamps and full JSON/MCP schema. No new probe, queue, mutable registry, routes, provider calls, permissions, UI or native capture code. Cached SnapshotQuery remains separate.

Files: resource Windows metadata DTOs/query/tests; capabilities/windows.go aliases and existing-provider adapter. Tests: provider call order/count/context, metadata unavailable/inconclusive independent audio, unchanged full schema and existing consumer tests, pure import/Linux test compile, affected then full Go and JS. Rollback this query/aliases/adapter as a unit; retain prior slices. Actual MCP still imports UI for native WASAPI enumeration; do not claim that dependency or P1/headless gate resolved. Next native provider seam requires moving shared COM helpers once, not copying enumeration.

## Completed M21e

Local receipt-age extension freshness and existing UI timer correction PASS; optional State HTTP metadata only, exact MCP/Workspace/external observation fields unchanged. Full Go exit0/65.680s; JS327 PASS/2.856s; Flutter136 PASS/12.861s; Linux resource test-only compile and diff/whitespace PASS. Source skew limits deliberately retained; R16 only partly contained. See M21e report, including actual MCP endpoint-metadata enumeration caveat. Agent workers reached session credit limits after edits; root verified extended cases and finished gates.

### Historical M21e plan

Goal R16: separate source timestamp from Windows receipt age in the existing extension owners. Record local receipt only after a valid, current-epoch successful read; freshness lasts less than one minute of local elapsed time, never refreshed by metadata, failure, denied/cancelled/busy/disabled or late results. Retain source ObservedAt, job source time and existing source-skew validation unchanged. No measurement stability/verification claim.

Compatibility choice: add optional `last_observation_received_at` only to the existing local extension State HTTP response (not Observation/CapabilityView/Workspace or external wire protocol), so existing Extension Center timers can use Windows receipt rather than remote clock. Existing v1 consumers ignore the additive field; four MCP schemas and saved JSON goldens must remain EXACTLY unchanged. No new routes/polling/provider requests. Narrow existing-UI correctness fix only; no new UI framework. Missing receipt with a saved value fails stale/unknown, not invented fresh. Keep last success and latest attempt separate; restart restores no observation/session.

Files: portable receipt-age helper/tests; extension State optional metadata, manager clocks/acceptance/snapshot age, typed copy helper, focused fake-clock tests and existing golden fixture receipt seeding; extension-center.js timer/display plus focused JS tests/fixtures. Tests: source clock -55s/+4s, zero receipt, 59.999s/60s boundary, failure→metadata, disable/remove/late epoch, no cached network; source skew rejection preserved; numeric zero, pointer isolation, unchanged MCP/Workspace schemas. Run focused then full Go/JS/Flutter and diff/new-file checks. Rollback this helper/metadata/owner/UI timer unit only; preserve prior slices and settings. This contains age calculation, not all remote-source validation limitations.

## Completed M21d

Actual read-only provider port moved with legacy aliases. Focused27 tests+25 subcases PASS; affected full Go exit0/13.813s including actual stdio and unchanged schema goldens. Resource imports context/encoding-json/time only; Linux test-only compile PASS. No handler/grant/validation/lock/transport change. See M21d report.

### Historical M21d plan

Goal R10: extract the existing actually-used `AdapterValue`, `AdapterProvider` and function adapter contract to resource with extensions aliases. Existing consumer is AdapterServer.ServeHTTP's authorized explicit read; implementations are TemperatureAdapter and Windows JobFileProvider. Keep manifest/grant validation, provider dispatch, cancellation, TLS/protocol, state ownership and all JSON unchanged. Do not change lock/worker behavior or claim R09 resolved.

Files: new resource/provider.go (context is an approved stdlib import), narrow extension adapter aliases, import-boundary test and a provider assignability/conformance test using current providers/local tempfiles only. No registry, cached lookup, error catalog, network protocol, new dependency or UI. Focus on actual port, not an unused abstraction. Tests: legacy aliases and both typed implementations, context failure/current metadata-vs-read/authenticated lifecycle tests, saved JSON/MCP schema goldens, portable test compile, affected full packages and diff. Rollback this port and aliases together; preserve M21a/b/c, P0, maintainer files.

## Completed M21c

Complete saved Workspace graph is portable with legacy aliases; runtime state/probes/IPC unchanged. Before/after JSON and all four exact MCP schemas PASS; full Go exit0/51.291s, JS312 PASS/2.305s; latest unchanged Flutter136 PASS/40.022s. Resource imports only encoding/json/time and Linux test-only compile PASS; no Linux execution. Independent review PASS. See M21c report. P1 overall gate remains pending.

### Historical M21c plan

Goal R10: make the complete saved Workspace data graph importable without Windows IPC or AI provider implementations. Move only audio Signal/Session/Snapshot, local Ollama metadata observation, Workspace phone/battery/check/aggregate and scale DTOs/constants into `internal/resource`, preserving exact old aliases in audioipc/ai/capabilities. Runtime State, probe, IPC, handlers, coordinator and permissions stay unchanged. No new fields, routes, provider, UI, dependency or registry. The existing HTTP/IPC/MCP consumers use these same types through aliases.

Owned production files: new resource/audio.go, ollama.go, workspace.go, scale.go; alias substitutions in audioipc/state.go, ai/ollama_capability.go, capabilities/resource_workspace.go and scale.go. Characterization already PASS before extraction: 3 handwritten Workspace tests plus audio subcases; four full MCP input/output schemas in testdata/tools-list-schema.v1.json (27,933 bytes, SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E). Acceptance: those exact goldens unchanged, original package aliases assign directly, portable package only stdlib imports/Linux test-only compile; focused then full Go/JS, preserved Flutter136 PASS, diff/new-file checks. Rollback this alias/DTO graph as a unit; retain M21a/b and every P0 change. This still does not make the runtime/headless composition independent.

## Completed M21b

Typed detached manager snapshots and Agent timestamp copies PASS. Expected pre-fix Agent alias failure reproduced, fixed and all 13 focused tests +10 subcases pass. Full Go stable gate exit0/49.042s, JS312 PASS/2.979s, Flutter136 PASS/40.022s, diff PASS. Initial full Go attempt failed because the parallel M21c test fixture was incomplete, then fixed without production changes and rerun. Benchmark saved two-capability projection 1,543ns/op,1,816B/op,13allocs/op; zero provider requests. See M21b report. Core/P1 gate still pending.

### Historical M21b plan

Goal R10/R14: replace JSON encode/decode copying in the actual bundled/external snapshot path with explicit typed detached copies. Keep all JSON goldens, nil/empty distinctions, status/freshness/grant semantics and single state owners. Add the reusable `resource.CloneObservation` only where actually used; clone mutable manifest slices, nested job and check timestamp pointers at snapshot boundaries. Fix the existing Agent projection timestamp pointer alias with a value copy. No new fields, providers, registry, network access, UI or freshness behavior.

Files: new `internal/resource` copy helper/tests, new extension snapshot-copy helper/tests, narrow `manager.go`/`external_manager.go` copy call replacements and Agent timestamp copy/test. Acceptance: existing goldens unchanged; mutating any returned slice/job/check/observation timestamp cannot mutate owner/input; no provider calls; same benchmark recorded again without a performance guarantee; focused then full Go/JS, diff check. Rollback only M21b copy helpers/call sites together, preserving M21a contracts and all P0 edits. Source/receipt clock semantics remain a separate R16 slice because browser expiry and adapter validation also depend on source time.

Parallel preparation only for M21c: add and run full saved Workspace JSON characterization (`internal/capabilities/saved_contract_test.go`) and complete existing four-tool MCP input/output schema goldens (`cmd/nearmitra-mcp/main_test.go`/testdata) BEFORE moving DTOs. No M21c production extraction until M21b acceptance passes. Proposed seam: move saved audio/Ollama/Workspace/scale DTOs to portable resource, retaining legacy aliases; state/probes/IPC/coordinator stay put. Inspect schema output for reflection-name compatibility. No new provider, UI, route, field or dependency. Rollback only those tests if preparation fails; preserve all P0/M21a/M21b work.

## Completed M21a

Portable saved contract and real Workspace query consumer PASS. Pre/post goldens unchanged; full Go exit0/60.819s, JS312 PASS/2.314s, stdlib imports only, Linux test-only cross-compile exit0. Baseline saved two-resource projection 57,405ns/op,8,581B/op,33allocs/op (100 iterations, Windows amd64/i5-12400F). See `MILESTONE_21_A_PORTABLE_RESOURCE_CONTRACT.md`. Whole P1 gate remains pending; source-clock semantics and broader orchestration/native/MCP coupling remain open.

### Historical M21a plan

Goal M21a (R10): characterize existing extension/Workspace/Agent JSON first, then move only actually-used saved extension DTOs/MarshalJSON into stdlib-only `internal/resource`; keep `extensions` aliases so wire/source compatibility holds. Existing Manager/ExternalManager remain the only state/epoch/grant owners. Workspace consumes a small `resource.SnapshotQuery` interface implemented by the same Manager; no second registry/cache/provider, no unused generic kernel framework. Capability/identity/route/observation/readiness/permission/stale fields stay distinct. Preserve numeric zero vs missing/job and source timestamps; do not invent receipt time. R16 clock semantics follow separately.

Expected owned changes: new `internal/resource/extension.go` and portable tests; golden extension fixtures/tests added and run BEFORE extraction; aliases in `internal/extensions/contract.go` and `adapter.go`; imports/types in `capabilities/resource_workspace.go`, `agentconnections/context.go`; Workspace injection and one test fixture assignment. JSON tags/type names and MCP output fields unchanged. Tests: numeric/zero/job/no-observation/stale/disabled/unpaired snapshots, no provider calls on cached query, mutation isolation, Agent stale-value omission, platform-neutral imports/compile/test and a small saved-query benchmark. No native capture, UI, SDK, grant/storage behavior or dependency change. Rollback aliases and consumers together, preserve P0 patches. P1 whole gate remains pending after this first seam.

## Completed20.4 / P0 source gate

11 focused TCP regressions PASS; explicit-target test PASS. Full Go exit0/55.839s, JS312PASS/2.467s, Flutter136PASS/20.308s, diffPASS. Header1MiB/10s,64 global accepted handlers, slidingfile30s, write15s, Stopjoin1s; generated8MiB hash/ACK and stalled cleanup verified. Source riskR06 contained for socket/framing bounds; uncooperative callback/provider and root lifecycle limitations remain P4/P6. R19 generic CCTV fallback removed; no cryptographic peer claim. KnownR03/R04/R17 remain OPEN; no new grants from unauthenticated routes. Physical/deployed/fullbuild NOT_RUN. See20.4 report.

### Historical20.4 plan

Goal20.4 R06: bounded initial JSON framing/deadlines/admission and accepted-socket cleanup, generation-safe Stop/restart. Preserve newline/CRLF/clean-EOF control and header-followed-by-binary format; independent sliding file idle deadline, no header cap applied to payload. Initial proposed bounds:1MiB headers,10s initial read,30s file idle,15s writes,64 concurrent accepted handlers across generations,1s bounded Stop join. Noncooperative callbacks/providers cannot be forcibly killed: retain their admission slot until actual return and report shutdown limitation. Remove malformed-header raw-payload logging only on this path (R21 remains elsewhere).

Expected files20.4: `internal/transfer/server.go` lifecycle/connection path, new `internal/transfer/ingress.go` and `ingress_test.go`; `internal/ui/server.go` generic signal explicit-target rejection (R19), new focused selection test. No Android/protocol/dependency change. Tests: fragmented/bounded headers and clean EOF vs timeout; admission exhaustion/recovery; Stop/restart/old cleanup; blocked callback; generated8MiB file hash/ACK, stalled file cleanup; no selected target dispatch. Use only ephemeral listeners/mocked callbacks/tempfiles. Run full Go/JS/Flutter and diff at P0 gate. Rollback20.4 files/hunks only, retain R01/R02/20.3.

## Completed20.3b

Go fullPASS exit0/59.238s; Flutter136PASS exit0/13.592s; JS312PASS/2.184s after three page-VM missing-Web-API fixtures were corrected with authenticated-header assertions. Real isolated pipe-owner/DACL tests and15 tool tests PASS. Two task-owned82,914byte test profiles removed with absolute/reparse checks. `git diff --check` PASS. R05 source-contained for the defined current-user boundary; same-user malware/renderer compromise and deployed/fullbuild/hardware NOT_RUN. See20.3 report exactpaths/security/rollback. All24 knownlocalQAclients migrated;noanonymousbypass.

### Historical20.3b plan

Goal20.3b: require an unpredictable per-process in-memory bearer for all local APIs, issued only after same-user launcher/verified-owner SID-pipe bootstrap; deny anonymous reads and mutations. Add a bounded one-use ticket exchange, expiry/replay tests, origin-scoped browser fetch bootstrap and known QA-client migration. Keep response/resource/MCP/adapter contracts and one authoritative backend. Reuse existing go-winio ACL/owner checks, no dependencies or durable permission migration. No host-wide cookies or anonymous-root grants. Browser fragment removed immediately; no tokens logged/exported.

Expected new files: local_authority.go/tests; audioipc UI-bootstrap types/Windows pipe/tests; web/local-session.js/tests; tool local-client helper(s)/tests. Narrow edits: server.go localHTTPServer chain/private session route; main.go single-instance verified bootstrap; launcher.go fresh launch bootstrap/pipe and redacted logging; index.html early script; known in-repo tool HTTP clients. Preserve existing R02 code and all maintainer assets. Acceptance: unauthorized requests dispatch zero handlers; tickets expire and consume once; sessions expire/restart invalidates; wrong origin/host rejected; same-user ACL/owner verified; browser wrapper preserves JSON/FormData/AbortSignal/streaming and never sends bearer elsewhere; legitimate local tools authenticate without new provider requests; existing MCP contracts unchanged. Run focused then full Go/JS/Flutter at this cross-boundary gate. Rollback only20.3b hunks/newfiles; keep20.3a andR01/R02.

### Historical 20.3a plan

Goal: centralize method/Host/Origin/body constraints around the production loopback HTTP server while preserving existing request/response shapes and legitimate browser/diagnostic calls. Risk: R05; related bulk-limit risk R15 remains separately scoped.

Expected files: new `internal/ui/local_ingress.go` and focused tests; a narrow `internal/ui/server.go` production-serving hook. Inventory existing route/caller methods first. Do not change handler business rules, MCP, adapter protocols, grants or resource activation. Keep current static assets and browser fetch/streaming behavior compatible.

Acceptance: foreign/malformed Host, foreign/null Origin, cross-site requests, unsupported methods, oversized control requests and unknown API paths fail before handler side effects; valid loopback UI/tool requests and valid uploads/streams retain behavior. Test with mocked handlers/local fixtures only. Run focused Go then full affected Go/JS suites and diff check. At cross-boundary/phase gate run Flutter too. A constrained anonymous request is still anonymous: this slice alone **does not resolve R05**.

Next authorized slice after 20.3a: 20.3b origin-scoped per-process browser session bearer, bootstrapped only by same-user launcher/verified-owner SID pipe. Migrate known local diagnostic tools; do not rely on port-shared cookies. No token in logs, query strings, snapshots or MCP. Audit external documented consumers before changing authority. Stop only if a genuine incompatible public client/dependency/authorization blocker appears.

Rollback: remove only new ingress files and the explicit production hook for 20.3a; preserve all R02 hunks in `server.go`. Before later slices record hashes/isolated changes. No global restore/reset. Risk returns on rollback.

## Gates and exact resume

H LIMITED DIRECTION EXPLICITLY APPROVED: do not ask again. Builds/live app tests NOW explicitly authorized with fixed reusable outputs; user performed old-app/test-app Exit. No install/new dependencies/real credential migration/commit/push or implicit physical capture/control. A distinct native Android certificate-profile/minimal-permission choice is now concrete and pending; it is not a repeat of H's general direction approval.

P0 source PASS with residuals; P1 minimal extraction PASS; P2 overall IN_PROGRESS with the current phase fixes/build/live checks PASS. Keep actual legacy identity/resource migration and absent Bluetooth/BLE/USB implementation OPEN. P3–P10 implementation did not advance. New UI waits P7; analyze maintainer reference folder at P8; public SDKs last. Current phase report is authoritative over historical next-P3 notes above.

Exact resume: latest explicit decision is **no new dependency now**. Do not add/download BC or substitute another library. Dependent Android certificate integration remains pending; native-profile/BLE permission proposal is also unapproved. Keep Windows v1/TLS and existing feature paths unchanged; do not silently relax certificate checks or invent a provisioning/export workaround. Other independently authorized P2 work may proceed within these constraints. Reuse fixed outputs and one phase report; no repeated audit or same approval request. Current11production/QA sources match prior ownership manifest; identity.go hashF9E3072A0A4CECCCFDA0A58EE6B9FA002F2561C83B51BEE175ADE5FCF854B5C4 unchanged. Review fixtures remain outside Go module; no real virtual test file.

Artifacts: module build/current/NearMitra.exe SHA D8406B4BC84CC96733640FF5625029D20F5F398BD6BB3031A57DF2D443F4BDB1; NearMitra-MCP.exe SHA BFB1EE3D364A1239174FCD2027B1D9015C4EA438DB6ADCAE0D7BA1C580ADD666. One p2-ui.png/p2-live-evidence.json retains TLS+UI+MCP+normal Exit+preservation evidence; root build/p2-live has small temporary identity/setup data, no active grant/process. Source baselines retained; bulky owned profiles/cache removed. Final protected15/current11/dependencies/index/baseline/diff/format/newfile checks PASS. Native vet/race and physical/deployed limits remain explicit. No code change after final build/gates; native-profile/permission decision is the exact dependent resume point.

Latest disposable-task cleanup: 947 files/56,771,441bytes removed without following links; evidence/profiles and fixed EXEs retained. No owned test desktop remains. Historical note: the then-pending identity proposal changed no production source; the separate later approval/implementation is above.
