# P8 Sessions - Original13 implementation and owner review

## Subsequent toolbar spacing correction

18 December 2026. Existing tabs and action buttons now share a single compact
row directly below the shared header. Native thin tab scrolling preserves readable
sizes on smaller windows, with left-to-right keyboard order and visible focus.
The duplicate heading remains absent.49 affected controller/view tests and5 actual
isolated browser groups PASS;6 screenshots cover both themes and three viewport/
DPR pairs. The stale disconnected notice seen on re-entry clears on fresh connected
state without discarding actual Stop/cleanup uncertainty. Same preview updated,
all283 public assets verified. No full regression or hosted CI repeated.

Evidence/rollback in existing build/p8-home-preview-20261215:
sessions-toolbar-before.json, sessions-toolbar-affected.tap,
browser-sessions-toolbar-2026-12-18T08-12-16-892Z/result.json,
sessions-toolbar-preview-assets.json, sessions-toolbar-final.json and
sessions-toolbar-owned.patch. Initial geometry bounds omitted the native horizontal
scrollbar/focus-padding height; corrected one-row bounds retain exact alignment,
visibility and top-gap checks. Earlier failed fixture receipts remain intact.
Only this correction's matched owned hunks may be rolled back, preserving the
complete original Sessions implementation and all earlier user work/history.


18 December 2026. Sessions is implemented through five trusted dynamic widgets,
presentation schemas and the existing customizable layout engine. Reference:
[Original13](../design/windows/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/13_Sessions_Original.png).
The maintainer's subsequent correction keeps only the shared header's Sessions
heading; the repeated content heading and description are removed. Action buttons
and five keyboard-accessible tabs remain. No following screen is implemented here.

## Source and presentation

- [Presentation schema](../../apps/windows/internal/ui/web/pages/orchestrate/sessions/presentation.js): stats, inventory, selection, quick-actions, observations.
- [Reusable view](../../apps/windows/internal/ui/web/pages/orchestrate/sessions/view.js) and adjacent CSS/tests: reference table/grid, search/type/device filters, details, existing-module chooser, guarded Stop review, preview navigation, host observations and bounded activity.
- [Projection/controller](../../apps/windows/internal/ui/web/adapters/sessions-controller.js): one existing parent state subscription, no independent polling or session authority.
- [Shared composition](../../apps/windows/internal/ui/web/pages/connect/home/app.js): explicit whitelist, page navigation and retained media view; secure Go embed/MIME and dependency order updated together.
- [Layout owner](../../apps/windows/internal/ui/web/layouts/presentation-layout.js): independent geometry-only revisioned record, actual inventory width, optional panel order/hide, undo and save. Session refs, targets, grants and runtime facts cannot enter layouts.

The original arrangement is a customizable default. Shared Windows typography,
accent and both themes remain; short effective laptop viewports scroll without
reducing legibility. Timestamps are presented locally rather than wrapped raw ISO.
The preview widget opens the existing operation module: it never creates another
stream, capture, provider request or media controller merely to fill the mockup.

## Actual functionality and boundaries

| Source | New Sessions behavior | Preserved boundary |
| --- | --- | --- |
| Browser-owned call/video/screen share | Actual owner state, connected duration, details, existing Audio controls and reviewed End | Same call/signaling/capture owner; no duplicate screen-share row or inferred secure/delivery state |
| Wireless audio / microphone test | Actual current sharing/request/capture state and reviewed exact Stop | Existing consent/source/output owners; no capture/playback on mount |
| Camera / incoming approved camera / recording | Actual current camera owner, pending work and reviewed Stop through the existing owner | Stop retains recording finalization and save uncertainty; no toggle that could start a recording |
| Desktop voice/CCTV flags without local owner | Clearly labeled reported observations; open existing module | Flags do not grant this window authority or establish peer/start/FPS/media preview |
| Existing transfers and exact control refs | Generic safe transfer summaries, selected peer controls, reviewed cancellation; genuine completed/failed progress | Same authenticated strict cancel route, exact ref/id/peer/direction; private filename/path/ref/IP omitted from public model |
| Genuine local call history and transfer progress | Bounded Completed view | Browser-local/reported records, not a durable complete session archive |
| Existing Home CPU/RAM/app-volume observations | Shared host values and source freshness | Not per-session attribution; GPU/network values are not invented |

`captureOperation` returns a private opaque exact-owner handle from the existing
Audio/Camera owners. `stopOperation` rejects forged, expired and same-device
successor handles; repeated stops join the original cleanup. The reviewed handle
is captured before confirmation and checked by its actual owner at admission.
Inactive-page Stop starts no owner or provider. Permission/recorder/native work
which has not returned remains pending or uncertain, never completed by timeout.

Transfer200 means the exact owner stopped;202 remains Cancellation requested.
409 is stale;500/network/abort may be unconfirmed and never auto-retry. Pending
cancellation survives page re-entry until that exact reference retires, so stale
progress cannot re-enable Cancel. Committed files/delivery are not undone.

Audio/Camera to Sessions navigation parks the ONE existing bound media view and
keeps its controller/element identities. Returning restores those same elements.
While that owner remains busy, unrelated navigation cannot discard it. After
actual stop/retirement it can be released. No second controller/feed/permission
owner or automatic media start was added. App disposal still retires its owners.

Generic session CRUD, scheduling/templates, pause, universal resource/session
inventory, generic synchronization/workflow execution and per-session CPU/RAM/
network attribution have no approved backend here and remain planned. New Session
is a fixed chooser of existing explicit modules, not a new session-engine API.

## Validation and limitations

Final1,855 web tests/129 files PASS (3.134s,0fail/skip), including30 Sessions
controller and18 view tests, the closed-layout test and55 existing-media tests
with13 new exact-owner cases. No full P7/migration/regression/race/hardware suite
was repeated. Four secure embed/whitelist/MIME/order checks per exact Go1.26.12
(3.926s) and minimum1.25.0 (4.061s) PASS using approved existing offline compilers.

14 isolated real Edge groups PASS on frozen final assets, with6 screenshots and
6 typography/geometry samples across1671x941/1.0,1366x650/1.25 and1024x576/1.5
in both themes. Actual pointer/Enter/collapsed-rail navigation, tabs, layout width/
reorder, direct deny-first End/Cancel dialogs,202 semantics, retained call/camera
bindings across navigation, search/list-grid, private retirement and one serial
parent state request per document were verified. Media uses an injected call
engine and generated canvas stream; no real device, model, app profile or user
message is used. Node DOM tests do not replace these actual browser checks.

The in-app browser connection remains BLOCKED before JavaScript (sandboxPolicy);
the established isolated owned Edge/CDP fixture supplied browser evidence. The
initial sandbox GPU/connection failure, fixture call-header/wait/stale-row mistakes,
layout clipping found by screenshot review and cancellation re-entry regression
remain recorded; corrected results do not erase them. No guard was bypassed.

Same existing local preview/launcher/output/cache updated after idle/path/hash
verification and authenticated graceful retirement of owned runtime11896.
All283 live public assets match current source bytes. Production/default UI,
three transferable test bundles,234 SDK files, licenses, private data and Git
HEAD/index/history preserved. Hosted CI, actual external clients, screen reader,
physical two-laptop/Android, provider/hardware/deployed validation NOT RUN here;
historical8/8 CI and all deferred integration requirements retain their scope.
No push, merge, release, new dependency/backend/permission or P9.

## Evidence and rollback

Use existing `build/p8-home-preview-20261215`: sessions-before.json,
sessions-node-final-v2.json, sessions-assets-final.json,
browser-sessions-2026-12-18T07-47-11-738Z/result.json,
sessions-preview-assets.json, sessions-comparison.html,
sessions-preparation-failures.json, sessions-final-result.json and sessions-owned.patch.
The failed initial minimum-compiler cache AccessDenied was preparation before tests;
retry reused the normal cache with no global configuration or dependency changes.

Rollback only hash-matched owned beforetexts/new files in this slice's receipt or
selected sessions-owned.patch hunks after later edits. Restore composition/schema/
assets/layout/media ports together. Preserve all cumulative earlier P8/P7/user work,
private records, previous receipts, default UI/Core, production and physical-test
artifacts. This source/browser acceptance is not physical or deployed certification.
