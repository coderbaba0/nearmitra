# P8 Tasks and Workflows - Original14 and existing capability integration

19 December 2026 subsequent correction: removed only the hero's Workflow Studio
chip; kept the central panel heading and all controls.23 affected view tests PASS;
same owned preview updated and all290 live assets match. Full browser/regression
checks were not repeated for this small removal. Existing tasks-chip-before.json,
tasks-chip-final.json and tasks-chip-owned.patch capture exact scoped rollback.


19 December 2026. The maintainer approved the next screen after Sessions,
ORCHESTRATE Original14. Implemented through five trusted dynamic widgets,
presentation schema and the existing independent layout owner. Reference:
[Original14](../design/windows/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/14_Tasks_and_Workflows_Original.png).
The shared application header is the sole page heading; seven compact tabs sit
directly beneath it. No following screen or new backend engine was implemented.

## Presentation and reusable source

[Schema](../../apps/windows/internal/ui/web/pages/orchestrate/tasks/presentation.js),
[view](../../apps/windows/internal/ui/web/pages/orchestrate/tasks/view.js) and
adjacent CSS/tests define stats, inventory, selection, quick-actions and observations.
The original's hero, workflow library, central studio and right template/schedule/
activity panels use shared Windows type/themes/accent. Hero artwork is source-native
SVG/CSS with explicit readable ink in both themes, not a new bitmap or dependency.
The central diagram explains the selected existing capability; it is not a generic
editable/executable graph. Unsupported YAML, trigger, clone and template execution
remain clearly disabled/planned. No fabricated workflow/task/run counts are shown.

Seven tabs filter their actual supported content: existing workflows; explicit
Audio/Replay tasks; relay schedules; the existing audio activity trigger; narrow
Audio/relay automation; planned generic templates; actual terminal relay records
and the current completed declared replay. Effective selection/details always
match visible rows. History is not a durable universal execution archive.

[Tasks controller](../../apps/windows/internal/ui/web/adapters/tasks-controller.js)
uses the single authenticated parent state feed. Cached relay/configuration reads
on valid activation do not operate hardware. Explicit Refresh reads the existing
Audio workflow owner; it does not capture or run inference. Dynamic layout changes
actual list width and optional panel order/hiding through a distinct geometry-only
revisioned record, retaining shared undo/save/conflict rules. Private IDs, endpoints,
input contents, schedule bodies and permissions cannot enter saved layouts.

## Supported backend/API coverage

| Capability | Direct P8 behavior | Existing owner and limits |
| --- | --- | --- |
| Relay schedule list | Cached GET, real ON and OFF recovery records, local start time, duration/status and safe storage notices | Existing `/api/iot/schedule` owner; endpoint/IDs/errors kept private |
| Create relay timer | Configured channel/future local time/whole seconds form, separate exact-effect review, preflight config/rows, strict POST `{channel,at,duration_seconds}` | Existing paired ON/OFF persistence and execution policy; no command on form mount |
| Cancel / stop relay | Exact ON record plus recovery pair reviewed before DELETE; stored endpoint/time/duration shown privately | Cancellation may immediately send OFF for completed/failed ON; OFF recovery rows cannot be deleted separately |
| Audio activity readiness | Explicit current-state refresh and reviewed Enable/Disable | SAME `audioMedia` / `audio-wireless` owner and `/api/audio/activity-workflow`, original local-Ollama header; runtime-only opt-in, no capture or inference |
| Replay Lab | Direct themed dialog: seven labeled replay fixtures, explicit local JSON import, deterministic Run, normalized inputs/results export, session-only baseline A/variant B and comparison export | Existing pure evaluator/experiment/comparison modules; synthetic declarations, not live physical facts |
| Replay publication | Explicit completed Run publishes bounded compact declaration through existing `/api/resources/replay-result` | Same desktop cached replay/MCP owner;204 accepted, no new registry/store/endpoint |
| Existing resource/media/log controls | Fixed trusted navigation only | Existing P8 pages/controllers retain authority and explicit consent |

Relay POST accepts channels1-4, a future start within365days and duration1-86400s.
The existing backend chooses its current configured endpoint and persists ON plus
OFF recovery before admission. The UI compares reviewed configuration/record/pair
again immediately before the command. The legacy APIs have no supplied expected-
configuration/record CAS token: UI preflight is not an atomic backend target fence.
This inherited limitation is disclosed in physical-effect reviews and not upgraded
by the new UI. No new expected-token API or backend permission was invented.

Known failure/storage headers are projected to static notices; raw `err.Error`,
URLs, query credentials and private paths never enter public page models.400,
network/abort and failed/mismatched save responses retain uncertainty; no automatic
retry, success-by-toggle or RAM-refresh-as-durable-proof. Failed create prevents
another create while persistence is unconfirmed. Cancellation can remain available
for existing safety obligations under the original owner. Failed physical OFF is
not reported as completed merely because the dialog closes. No live relay was used
by development verification.

## Replay privacy and lifetime

[Replay adapter](../../apps/windows/internal/ui/web/adapters/tasks-replay.js) wraps
the existing pure engines; no evaluator semantics were reimplemented. The
[private dialog](../../apps/windows/internal/ui/web/pages/orchestrate/tasks/replay-dialog.js)
uses safe text DOM and explicit file/download gestures. Import is bounded to64KiB,
256events and additional structure/depth budgets; prototype/accessor poison is
rejected. Imported labels/HTML remain inert text, never scripts/images/URLs/actions.
Selection/import changes invalidate prior run/export. Comparison A/B remain local
session declarations. Real export downloads fixed generic JSON filenames.

Run performs deterministic local evaluation, then, only while connected, a single
bounded publication with the existing user-action header/publisher sequence.
The compact result is at most4096bytes and explicitly marks no independent physical
verification. Failed/timeout publication leaves the actual local result and truthful
unconfirmed state without retry. Pending body cleanup remains owned until it
returns; a stale selection cannot adopt a late result. Local offline replay performs
no HTTP. Parent/response401 or403 wipes private input/results/comparisons immediately
and aborts publication while retaining its actual cleanup. No persistent input store
or second provider/resource owner was introduced.

## Missing backends remain planned

Generic workflow CRUD/execution, arbitrary visual/YAML actions, custom triggers,
multi-device automation, reusable executable templates, autonomous workflows and a
universal task queue/history are not authenticated supported APIs. An internal
in-memory automation helper is not a general UI backend. These reference mockup
capabilities remain planned; existing relay schedules and audio/replay functions
are wired directly rather than mislabeled unavailable. Public SDKs remain P9
README-only reservations; Core/default UI and the independent authority stay intact.

## Executed validation and live preview

Final1,945 web tests/133files PASS (3.424s,0fail/skip):34 Tasks controller,23 Replay
adapter,23 view and8 private Replay dialog checks, plus the closed layout and
existing source contracts. Four secure embed/whitelist/MIME/dependency-order tests
per approved exact Go1.26.12 (4.819s) and minimum1.25.0 (4.982s) PASS using the
existing offline compilers/cache. No full P7/migration/application/race/hardware
suite was repeated or relabeled.

15 isolated actual Edge groups PASS on final frozen public assets. Seven screenshots
include both themes at1671x941/DPR1,1366x650/1.25 and1024x576/1.5 plus the Replay
comparison dialog; six type and geometry samples preserve readable scrolling.
Actual sidebar pointer/native Enter/collapsed-rail navigation, semantic tabs,
real layout width/reordered geometry, Audio review/Cancel, two-stage relay create,
exact cancel/OFF disclosure, real private-file import/JSON export, A/B comparison,
204 publication, failed save/no retry, denial wipe and a single serial parent state
request per document were verified. All hardware/provider/configuration APIs are
isolated synthetic fixtures; browser evidence is not live physical certification.

The in-app browser connection remains BLOCKED before JS (missing sandboxPolicy);
the established isolated owned Edge/CDP fixture supplied browser evidence. The
initial fixture hook syntax error and minimum build cache AccessDenied are retained
as preparation failures. Light hero icon contrast, tab filtering and semantic status
badges were refined after inspection without weakening authority or suppressing
checks. Newly authored fixture assertions corrected only their stated assumptions.

The prior recorded preview11112 had already exited; its hash and free port were
verified. No process or installed app was stopped. Same launcher/output/cache now
runs preview15408 with visible Edge17984; all290 live public assets match final
source bytes. Command: `./launch-preview.bat`; URL `http://127.0.0.1:43880/p8.html`.
Choose Tasks and Workflows in the sidebar. No new transferable EXE/ZIP was produced.
Normal configured startup retains prior explicit approval; live verification issued
no relay/audio workflow/provider/media/settings command. Production outputs, three
physical-test bundles,234 SDK files, licenses/modules, private data and Git
HEAD/index/history preserved. Hosted CI, real hardware/two-laptop/Android/external
clients/deployed and screen-reader validation NOT RUN here; historical8/8 and all
deferred integration requirements keep their actual scope.

## Evidence and rollback

Existing `build/p8-home-preview-20261215` contains tasks-before.json,
tasks-node-final-v2.json, tasks-assets-final.json,
browser-tasks-2026-12-19T05-52-49-159Z/result.json,
tasks-preview-assets.json, tasks-preview-owner.json, tasks-comparison.html,
tasks-preparation-failures.json, tasks-final-result.json and tasks-owned.patch.
Earlier PASS/FAIL/BLOCKED receipts remain immutable. No new permanent milestone root.

Rollback only matching owned beforetexts/new files or selected tasks-owned.patch
hunks after subsequent edits. Restore schemas/views/controllers/layout/composition/
assets as one unit. Preserve all earlier P8/user data/work/history and prior
receipts, default UI/Core, private configurations/keys and physical-test artifacts.
No push, merge, publication, release, dependency/backend/permission change or P9.
Owner visual/functional review is next; the following screen has not started.
