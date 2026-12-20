# P8 Notifications - Original20 and existing-owner integration

19 December 2026. **IMPLEMENTED in the local preview; owner visual approval and
remaining native integrations are separate gates.** This completes the twentieth
reference page, not the entire P8 acceptance or a new notification backend.

## Original and presentation

Reference: [20_Notifications_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/05_GLOBAL/20_Notifications_Original.png).
Use the shared header, eight category tabs, compact actual summary strip, recent
list, selected details and right-side filters/preferences. Shared readable type,
Fluent registry icons, flat theme/accent surfaces and laptop scrolling take
precedence over the reference's neon banner and illustrative detection data.
No reference camera image, YOLO confidence, update/version, workflow success,
24-hour/weekly totals or running-agent observations become live facts.

Five registered widgets bind `ui.notifications.snapshot`:
`stats`, `inventory`, `selection`, `quick-actions`, `observations`.
The independent closed layout stores only panel order/visibility and list width
32 percent by default (26-42 bounds). Required summary/list/details remain.
Preview/save/cancel/undo and optional reorder reuse the shared presentation owner;
notification contents, read flags, source identifiers and preferences are never
stored in layout records/imports/exports.

Sources:
[page adapter](../../apps/windows/internal/ui/web/adapters/notifications-page.js),
[presentation schema](../../apps/windows/internal/ui/web/pages/global/notifications/presentation.js),
[registered widgets](../../apps/windows/internal/ui/web/pages/global/notifications/view.js),
[theme/layout styles](../../apps/windows/internal/ui/web/pages/global/notifications/view.css),
[existing global owner](../../apps/windows/internal/ui/web/adapters/notification-controller.js).

## Existing functionality and exact scope

| Control | Existing owner and behavior |
| --- | --- |
| Bell / Notifications | Shared navigator opens the full page; sidebar retains its nineteen module entries |
| Recent observations | SAME bounded in-memory global notifier, SAME serial desktop feed, current call/media request metadata and newest incoming saved-message metadata |
| Message Open | Existing notifier captures its private exact peer and navigates to native P8 Chat; no send, replay or old document |
| Call Answer/Decline | Same Audio incoming invitation and SignalFeed scope; exact current invitation checked by the existing owner |
| Permission Review | Existing consent or wireless-audio review; no automatic capture/approval |
| Read / Mark all read | Bounded local notification-view markers only; no backend call, chat-read acknowledgement, grant or operation completion |
| Dismiss / Restore | Existing notifier local visibility; does not delete messages, withdraw requests or stop a call |
| Desktop notification preference | SAME Settings controller delegates existing GET/POST `/api/settings/notifications`; writes only explicit `{enabled:boolean}` |
| Settings / Security / Rules | Trusted fixed P8 destinations, with existing controllers and consent |

The adapter adds no fetch, poller, backend/store, permission or event service.
Observation times are first received here, not authoritative source-event times.
Read markers survive navigation in this controller lifetime, not reload/restart.
Cached metadata may remain historical during ordinary disconnection; authenticated
access denial immediately wipes the page's facts, markers and private references.
Source notification IDs are mapped privately to opaque view IDs. Message bodies,
private target addresses, raw errors and action URLs stay outside presentation.

The actual notifier retains at most20 records; its existing 64-newest-message
metadata projection is not a complete server inbox. The adapter accepts bounded
collections and retains at most128 local identities/read markers. Category count
unknown is shown as unavailable, not zero proof. Calls/requests are Alerts and
message observations are Activities. A device name does not imply a device-
connected event. Workflow, device-state, AI, system and update event feeds are
absent; their tabs explain the limitation. Email, external push and per-category
sound preferences have no backend and remain disabled/planned.

Settings authorization, private complete-record/configuration and failed-save
semantics remain authoritative. Preference writes retain pending body/cleanup,
block conflicting departure, preserve uncertainty and never auto-retry. Existing
notification action ownership retains its own pending row and target checks;
Open/Answer/Review can navigate without a self-imposed page-busy deadlock.

While the full page is visible, duplicate nonpending toast cards fold into its
list; the underlying notifier is not dismissed or rewritten. Pending global call/
request alerts remain available. Inspecting Notifications parks/restores the
exact bound Audio/Camera view as Sessions does, without capture, rebind or Stop.
Only the existing active view/media owner remains; no hidden legacy UI is loaded.

## Executed checks and retained failures

Evidence reuses `build/p8-home-preview-20261215`:

- `notifications-before.json`:1,914 public input hashes,15 owned beforetexts,
  exact HEAD/index, prior preview and authority. No private configuration scan.
- `notifications-focused-accepted.json`:101 affected controller/view/layout PASS.
- `notifications-node-final.json`:2,159 web tests/142files PASS,3.825s,0fail/skip.
- `notifications-assets-cache-access-corrected.json`: four secure embed/MIME/
  exclusions/load-order checks per exact Go1.26.12 (6.932s) and1.25.0 (6.809s).
- `browser-notifications-2026-12-19T07-41-11-351Z/result.json`:16 actual Edge
  groups PASS,7 screenshots,6 typography and6 geometry samples; both themes at
  1671x941/DPR1,1366x650/DPR1.25,1024x576/DPR1.5. Checks cover native pointer/
  keyboard bell entry, local filters/read/dismiss/restore, actual notifier and
  native Chat, exact incoming-call Decline, shared Settings pending/failure,
  customization, private exclusion/denial and exact call-view parking/restoration.
- Final preview owner/assets, `notifications-final-result.json`,
  `notifications-comparison.html` and `notifications-owned.patch`: continuity,
  visual review and scoped rollback, not physical or hosted execution.

Retain initial action-ID rejection (hyphens were changed to trusted dot IDs,
without weakening the registry) and pending preference denial-result correction.
The initial focused invocation had86/101PASS; its actual tool transcript is the
raw record, not an invented TAP file. Subsequent DOM-double fixture selector
failures and corrections are persisted in focused TAP/JSON receipts. The initial
Go invocation failed before tests because its established C: cache was sandbox-
denied; corrected authorized cache access passed, with no tool/dependency change.
The in-app Browser failed before JavaScript (missing sandboxPolicy); the existing
isolated owned Edge/CDP fixture supplied actual browser validation.

Browser failures remain at07-38-25 (fixture expected Dismiss after Open had already
dismissed the notice),07-38-56 (fixture returned before exact Chat admission
settled),07-39-36 (duplicate observed toast obscured a preference control). The
last was corrected by the scoped full-page presentation fold; pending alerts and
the shared source owner remain. Final16 groups pass without skips or bypass.

Browser API/configuration/media effects are synthetic. No actual user preference,
message, call, trust record, file or physical resource is changed by acceptance.
Hosted CI/real two-laptop/Android/provider/deployed/external-client/screen-reader
validation is NOT RUN; historical accepted8/8 and every deferred requirement
retain their original scope. No full P7/migration/application/race run repeated.

## Preview, following work and rollback

Use the same `launch-preview.bat`, owned Go preview/output/cache and authenticated
window at `http://127.0.0.1:43880/p8.html`; select the bell. Authenticated
`?page=notifications` deep links are also supported. The launcher still opens Home.
Only an exact path/hash/idle verified owned preview is gracefully retired; no
installed application or active user operation is forcibly stopped. Normal
configured desktop startup retains earlier explicit maintainer approval.

Preserve independent Core/default UI, all previous pages, production binaries,
three physical-test bundles,234 vendored SDK files, licenses/private data and
Git history. No package, cleanup or publication. The maintainer's next authorized
work is remaining Chat, WAN, Chat shortcuts and received-files integration; IoT
is explicitly excluded. This page does not claim those following gaps closed.

Rollback only matching `notifications-before.json` owned hunks and the new files
in `notifications-owned.patch`, keeping assets/schema/layout/composition together.
Never reset cumulative P7/P8/migration/user work, private data or Git history.
Rebuild only the same owned preview path when an explicit rollback requires it.
