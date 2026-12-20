# P8 Logs and Diagnostics - Original18 and functional review

18 December 2026. SYSTEM Original18 is the currently authorized screen, directly
above Settings. Implementation uses the existing Windows web host and shared
schema, trusted widget registry, layout, themes, accent and lifecycle primitives.
The default production UI and independent Core remain unchanged. Affected validation passes; owner visual acceptance remains pending.

Reference: [18_Logs_and_Diagnostics_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/18_Logs_and_Diagnostics_Original.png).
Written flat-surface, shared typography and real-data requirements govern the
Original's decorative glow and sample metrics. Its console, filters, scoped
system observations, diagnostic tools and lower analytics/issues hierarchy are
adapted as five reusable widgets, not a permanent hardcoded dashboard.

| Widget | Implemented presentation | Truth and effects |
| --- | --- | --- |
| stats | Nine reference tabs, compact heading and CPU/RAM/application-volume metrics | Uses existing Home observations and their timestamps/stale states; no overall Healthy verdict or invented network throughput |
| inventory | Search, source/level filters, scrollable bounded console, pause/follow/refresh and confirmed clear | Latest at most 200 entries from the existing state feed; pause freezes display only |
| selection | Existing diagnostic controls and scoped owner observations | Opens existing P8 Protocols, Devices, Resources, Extensions, MCP, Audio, Camera or Settings; opening a tool never runs its test |
| quick-actions | Buffered severity counts | Counts only this bounded display, without 24-hour totals, rates or complete audit claims |
| observations | Recent reported warning/error summaries | No automatic issue detector, verified diagnosis or Resolved label |

## Existing contracts and privacy

`GET /api/state` already contains the latest 200 timestamped log strings and the
transfer-progress display. The new controller subscribes to the single parent
feed. It adds no per-widget poller, endpoint, persistent log database, permission
or backend owner. Existing `local-session.js` remains first in the script order;
requests keep current origin/session/method/authority restrictions and no replay
after authorization failure.

Backend log strings can contain private peer identifiers, addresses, paths,
native errors and structured DEVICE CHECK/WORKFLOW/BOX CROSSING payloads. The
new adapter immediately projects recognized source prefixes and source-backed
static outcomes into fixed safe summaries; unknown strings remain generic
counted events. Raw tails and structured payloads are never retained by this
controller or copied into public schemas, workspace records, exports or evidence.
This is a bounded activity-summary view, not a universally redacted raw-log viewer
or a complete security audit. Source/severity classification is presentation
metadata, not authenticated event identity or operation-completion authority.

The backend supplies time of day, without dates, severity fields or stable event
IDs. Accordingly, the page does not invent a date-range filter, device index,
uptime, full-day histogram, incident history or unique durable event identifiers.

`POST /api/logs/clear` clears **both logs and displayed transfer progress** and
returns empty HTTP200. The deny-first confirmation explicitly names both effects.
It does not delete files/chat or cancel active transfers. Only the acknowledged
request clears the view; a failed/lost response remains uncertain, with no retry.
A captured parent request-start sequence prevents older in-flight state from
resurrecting either cleared display. Strictly newer actual activity may appear.
Cancellation requests abort; pending ownership lasts until actual response return.

Closed actions are `ui.logs.refresh`, `ui.logs.clear` with `{approved:true}`, and
`ui.logs.open` with a fixed destination. Layout descriptors cannot name URLs,
HTTP methods, executable callbacks or diagnostic commands. Refresh reuses the
existing parent owner; genuine device/resource/adapter/model/MCP tests keep their
current selection, review, permission, cancellation and provider owners.

Full diagnostics, generalized network tests, trace collection, crash collection,
report generation, log export and automatic fixes have no current backend and
remain explicitly planned. Existing supported tests are reachable through their
new functional P8 modules; no replacement diagnostic engine is invented.

## Source, validation and rollback

Sources: [controller](../../apps/windows/internal/ui/web/adapters/logs-controller.js),
[presentation](../../apps/windows/internal/ui/web/pages/system/logs/presentation.js),
[widgets](../../apps/windows/internal/ui/web/pages/system/logs/view.js),
[styles](../../apps/windows/internal/ui/web/pages/system/logs/view.css),
[shared layout](../../apps/windows/internal/ui/web/layouts/presentation-layout.js)
and [isolated browser fixture](../../scripts/testing/p8_logs_browser.cjs).

Use the existing evidence directory `build/p8-home-preview-20261215`:
`logs-before.json` retains exact owned beforetexts, known public-input hashes,
Git/index and the starting preview pointer. Record Node, secure-asset, browser,
comparison and preview receipts alongside earlier immutable evidence. No new
permanent milestone/cache tree or portable package is required.

Rollback only hash-matched owned hunks and these owned new modules together;
preserve all cumulative P8/user work, private data, production/test binaries,
designs, SDK/license provenance and Git history. Current hosted CI, physical,
deployed and screen-reader validation are NOT RUN. Historical accepted8/8 and
deferred Android/identity/WAN/ZIP/H:folder/hardware requirements retain their epochs.
No following screen, cleanup, Git publication, release or P9 is authorized.

## Executed result

1,588 web tests/120 files PASS; 15 isolated Edge groups PASS. Four secure asset
checks PASS per exact Go1.26.12 and minimum1.25.0 compiler; final manifest/order
is unchanged after JS/CSS corrections. Browser receipt
`browser-logs-2026-12-18T05-47-37-333Z/result.json` in the existing evidence root
contains six type samples,12 geometry samples and14 screenshots. Both themes,
three effective laptop viewports with DPR1/1.25/1.5, 267 exact public assets,
keyboard/focus, local controls, confirmation/failed-save ambiguity,401 retirement,
shared-feed bounds and diagnostic navigation pass. Follow reaches the actual
newest fixture row on initial mount/remount. Actual fixture metrics12/37/49 appear
after the next existing parent publication; no extra telemetry request is added.
Short clients intentionally scroll the workbench while keeping readable text.

The first browser failure exposed12px console text and a missing main-grid rule;
corrected shared13px text and a full workbench pass. An intermediate15-group PASS
receipt had narrower assertions; manual screenshot review exposed initial-follow
positioning. The strengthened final receipt verifies newest-row position and
actual scoped metric values. Independent review reproduced and repaired auth
retirement being masked by rejected response-body cleanup; focused RED/GREEN and
slow-cleanup evidence are recorded in logs-controller-independent-review.json.
These earlier outcomes are preserved, not relabeled as final acceptance.

The same owned local preview is running PID14652/Edge17768; all267 assets match
source. The owner exited installed NearMitra first; the assistant stopped no
process. No new portable bundle, production overwrite, physical action or live
settings/log-clear mutation was performed by verification. Normal configured
startup remains explicitly approved. Hosted CI/physical/deployed/screen-reader
NOT RUN; historical8/8 and all deferred requirements retain their actual scope.
Comparison: `build/p8-home-preview-20261215/logs-original-comparison.html`.
Owner visual review precedes another screen.
