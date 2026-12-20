# P8 System Health - Original16 and existing API integration

## Current maintainer correction - device card removed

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

19 December 2026. **IMPLEMENTED IN LOCAL P8 PREVIEW; OWNER REVIEW NEXT.**
The maintainer approved the next screen after Rules and requested existing backend
integration. The [Master Architecture, Section17](../architecture/NearMitra_Master_Architecture_v3_FINAL.md),
[execution plan](../governance/NearMitra_Autonomous_Execution_Plan_v1.md),
[P8 modular plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md),
[parity inventory](P8_UI_FEATURE_PARITY.md) and
[Original16](../design/windows/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/16_System_Health_Original.png)
govern this Windows-only slice. Older next-screen holds are superseded only here.

## Original hierarchy and dynamic modules

Five registered built-in widgets bind the closed `ui.health` presentation model:

| Widget | Original presentation and current behavior |
| --- | --- |
| stats | Seven keyboard/pointer views, compact connection band and six scoped summary cards. Only the shared header says System Health. |
| inventory | CPU/RAM/GPU/application-volume gauges, actual bounded sample plot and accessible system-metadata disclosure; other tabs render their real service/event/alert/diagnostic projections. |
| selection | Existing owner observations, safe search and fixed existing-module controls. |
| quick-actions | Recent System Logs only. The maintainer removed the device card; its space now extends Resource Usage. |
| observations | Recent warnings/errors, truthful local connection facts, explicit metadata/PnP checks and current result. |

Sources: [controller](../../apps/windows/internal/ui/web/adapters/health-controller.js),
[presentation schema](../../apps/windows/internal/ui/web/pages/system/health/presentation.js),
[view](../../apps/windows/internal/ui/web/pages/system/health/view.js),
[styles](../../apps/windows/internal/ui/web/pages/system/health/view.css),
[shared composition](../../apps/windows/internal/ui/web/pages/connect/home/app.js),
[closed layouts](../../apps/windows/internal/ui/web/layouts/presentation-layout.js).
All runtime modules are explicitly embedded, URL/MIME whitelisted and loaded after
local authority and their trusted dependencies. Colocated tests are not embedded.

The independent `nearmitra.ui.health.layout.v1` record stores geometry only.
Width preview, optional reorder/hide/show, revision save, reset and undo reuse the
existing layout owner. Actual browser geometry changes are verified. No metric,
device, PnP field, log, request target or action can enter layout persistence.
Shared fonts/icons/accent, flat surfaces, hover/focus and responsive scrolling
preserve readable controls at short heights. Metadata is collapsed by default;
opening it changes presentation only. Forced-color icon foreground is corrected
within this page after actual screenshot review. No new icon/dependency/license.

## Backend and ownership map

| Existing contract | Integration and preserved qualification |
| --- | --- |
| GET `/api/ai/analytics?view=home-status` | SAME Home serial sampler supplies real CPU/RAM/app-volume percentages. No second fetch/poller. First CPU sample may be unknown;0 is valid. Disk means executable volume. |
| Shared Home compose callback | Supplies the newly composed telemetry model, avoiding one-feed-old values from the raw-state callback. Denied Home actions also retire Health immediately if the feed stops. |
| Shared authenticated `/api/state` | Existing call/camera flags, bounded transfer display and reported app-peer count. No new session/resource registry or provider owner. |
| SAME Logs controller | Fixed bounded safe summaries and warning/error observations. Health/Logs navigation shares the active consumer; no duplicate raw-log parsing/polling/store. Existing display filters may narrow the current view. |
| `ui.home.monitor` / GET `/api/ai/analytics` | Explicit metadata refresh through the original owner: CPU/GPU model and RAM capacity. Existing PowerShell/Ollama-list metadata behavior stays explicit. GPU name is not utilization, loaded model or inference readiness. |
| GET `/api/iot/hardware-scan?refresh=1` | Explicit Windows metadata only. Body262144bytes, typed counts/source time, static scan-error summary,20s abort request and actual response cleanup. OS queries can remain pending; no forced native completion. |
| Existing P8 modules | Fixed trusted navigation to Devices/Resources/Protocols/MCP/Audio/Camera/Sessions/Tasks/Rules/Logs/Settings/AI/Extensions/Chat. No descriptor URL, method or executable command. |

Health activation only subscribes to existing saved state. It does not scan,
capture, infer, send, pair, change settings, create peers or operate hardware.
Normal desktop startup services/schedules retain the maintainer's earlier explicit
approval; page mounting introduces no extra startup authority. Explicit action
inputs are closed, typed and fixed. Pending operations retain ownership until
actual response/body cleanup; busy navigation is blocked. Denial wipes metrics,
samples, device names and PnP results before slow cleanup. Generation and captured
view-signal checks reject late publication and duplicates; no automatic retry.
Ordinary disconnection marks retained observations historical. Source freshness
is60s; invalid/future measurements are unknown. The60-sample chart deduplicates
source times, leaves missing/long gaps and never invents earlier history.

## Facts that remain absent or planned

Legacy `transports/lan/network/radar.go` initializes sample SSID/link speed/gateway
and related defaults. None is used as measured network performance here. Throughput,
latency/loss/router health, GPU utilization/VRAM, uptime, running-agent/general
workflow totals, daily totals and whole-system healthy status have no corresponding
accepted measurement API. They remain unknown/planned rather than using mockup
numbers or unrelated observations. MCP connection is unknown until its own explicit
finite test; no live-server registry is invented. Generic health suite, network
benchmark and report/export service are disabled with reasons. Existing real
resource/extension/media/MCP checks remain reachable through their P8 controls.

## Executed evidence and retained failures

Evidence stays in existing `build/p8-home-preview-20261215`; no new milestone root.

- `health-before.json`:1,896 known public inputs and15 exact owned beforetexts.
- `health-node-tabs-final.json`:2,034 tests/137 web fixture files PASS,4.340s,
  zero failed/skipped.22 new controller tests,19 view tests and one closed-layout
  regression are included. No completed P7/migration/full application/race rerun.
- `health-assets-tabs-final.json`:four exact embed/manifest/MIME/alias/order/SVG
  tests per approved Go1.26.12 and minimum1.25.0. No tool/dependency/global change.
- `browser-health-2026-12-19T06-39-55-538Z/result.json`:15 isolated Edge groups
  PASS, nine screenshots and six typography/geometry samples; dark/light
 1671x941/DPR1,1366x650/DPR1.25,1024x576/DPR1.5. Actual pointer/Enter/rail,
  seven tab projections, search, resize/reorder, explicit metadata/PnP, failure/
  no-retry, source privacy/denial and one serial state request per document.
- Actual high-contrast screenshot and computed CanvasText foreground, reduced
  motion and real keyboard disclosure are checked. This is not screen-reader or
  physical monitor/DPI certification. All API/native effects are synthetic.
- `health-final-result.json`, final preview asset/owner records, `health-comparison.html`
  and `health-owned.patch`: current verification, comparison and scoped rollback.

Preparation failures remain distinct: in-app Browser failed before JavaScript
because sandboxPolicy metadata was missing; isolated owned Edge/CDP is the existing
fallback. Initial sandbox Edge Page.enable timed out before page execution. Initial
Go sandbox run failed before tests due compiler-cache AccessDenied; the authorized
normal cache run passed without global/source workaround. First real-browser entry
caught missing registration of the new trusted layout profile; corrected without
weakening boundaries. One fixture expected two device rows despite two additional
explicitly unpaired LAN observations; corrected expectation retains those labels.
The standalone new layout check initially exposed registration and its fixture's
incorrect exported-key name; both actual outcomes remain recorded. Subsequent
source/visual refinements retained earlier passing receipts, not relabeled them.
The final source has no new backend, Core, default UI or permission change.

## Running preview and preservation

Use existing `launch-preview.bat`, then choose **System Health** in the main
sidebar. URL: `http://127.0.0.1:43880/p8.html`; deep-link selection is
`?page=health` within an authenticated application window. The launcher itself
continues to open Home. Actual Health navigation is verified in the isolated
browser; live asset verification issues no provider/hardware action or private
setting mutation. Production outputs and the three existing physical-test bundles
are preserved; no new portable EXE/ZIP. Only verified-idle recorded preview owners
are retired through authenticated graceful shutdown, never a forced installed-app
stop. Intermediate preview refreshes retain their separate receipts.

The final canonical owner is recorded in `build/windows/preview/current-preview.json`.
A startup diagnostic says log-file writing stopped and existing logs were retained;
no log deletion, ACL change or invented log-sink recovery is claimed. The preview
continues to serve all public assets and the bounded shared feed. This observation
is retained for owner review rather than hidden by UI health claims.

Hosted CI **NOT RUN** for uncommitted P8; historical accepted8/8 belongs to its
original epoch. Remote settings/history unchanged. Physical two-laptop/Android,
provider/hardware, deployed/browser-consent, actual external Codex/Gemini and
screen-reader gates retain their actual NOT RUN/DEFERRED qualifications. No
integration risk is waived by this UI slice. Owner visual/functional review next;
Security and Trust/further screens have not started.

Rollback only matching owned hunks/new Health files in `health-before.json` and
`health-owned.patch`, as one assets/composition/schema/layout/controller unit.
Do not reset cumulative P8/P7/migration work, user/private data, Git history,
SDK/notices/licenses or physical-test bundles. Rebuild only the same preview path
if explicitly rolling back; there is no automatic source or binary rollback.
