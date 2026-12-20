# Resource Workspace UX + Research Lab — Milestone 12

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

Implemented in phase order; existing live providers, v1 experiment format,
bundled fixtures and evaluator are preserved. No GPU/NVIDIA integration.

## Phase 1 — Practical workspace

**IoT → Resource Workspace → Live Resources / Replay Lab** uses two native,
keyboard-accessible view buttons. The Live view groups Windows resources,
the selected owner-approved phone battery and the configured gateway scale.
Device selection and Check devices share one toolbar. Source, observed time,
value and latest attempt are adjacent to the affected reading. Phone and
scale failures preserve previous readings as stale. A local expiry timer
updates freshness without provider polling. During an actual request the
button says Checking/Reading and rejects duplicate clicks. Previous PC model
metadata remains visible during a new check.

Select a phone focuses the existing selector; Retry uses the existing check
and approval path. Open scale settings expands/focuses the existing scale
URL field. Read scale still performs only the existing explicit bounded
GET; no tare is wired to this view. No phone location is displayed.

Replay Lab keeps the v1 picker/import flow and presents review inputs before
Run. The main result is the large MATCH/MISMATCH/INCONCLUSIVE heading, one
reason and its numbers. The compact timeline shows replay times and human
observation labels; event IDs, schema/provenance and raw result are secondary
details. Export experiment inputs and Export decision report have concise
tooltips. Imported strings use text content, not HTML.

Spacing, controls and cards use the existing theme variables. The workspace
stacks at narrow widths, wraps labels, uses visible keyboard outlines and
pairs outcome borders with text. No fake replay progress animation is added.

Built-UI evidence:

- [Live Resources, dark 1440px](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase1-live-dark-1440.png)
- [Live Resources, light 760px](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase1-live-light-760.png)
- [Import review](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase1-import-review.png)
- [Invalid import](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase1-invalid-import.png)
- [Scale failure after success](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase1-scale-failure-after-success.png)
- [Stale phone renderer fixture](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase1-stale-phone-ui-fixture.png)

The phone screenshot is explicitly staged renderer data, not a real phone
read. Late replies after changing phone selection, timeout/denial, route
changes and stale observations are covered by existing Go and JS tests,
including `TestWorkspaceSelectionChangeDiscardsLatePhoneAndDuplicateChecks`
and the late-old-phone-stream JS test. No new phone approval was requested.

## Phase 2 — Compare completed runs

Run a baseline, **Save completed run as A**, select/import a variant, run it,
then **Save completed run as B**. Both completed inputs/results are detached
copies kept in the current UI session. Changing or invalidating the selected
input clears its exportable decision but does not overwrite A or B.

The comparison shows count, expected weight, measured change, tolerance,
outcome, reason and provenance side by side (stacked in a narrow window).
Different item weights, tolerances, time/freshness parameters, scale data
or camera declarations are identified explicitly. Different batch IDs alone
do not pretend the measurement parameters changed. Technical differences
remain expandable.

`replay-comparison.js` validates completed snapshots using the existing
experiment adapter/evaluator. Its report is deterministic, with no clock or
mutable UI state in derived values. Export comparison report downloads
`nearmitra-replay-comparison.v1.json`: replay mode, schema version 1, both
input IDs, outcomes/numbers, declared provenance and parameter differences.
It does not claim independent recognition or weight verification.

Actual built-UI comparison:

| Field | A: bundled baseline | B: imported variant |
| --- | --- | --- |
| Count | 3 | 3 |
| Item weight | 4.25 kg | 4 kg |
| Expected batch weight | 12.75 kg | 12 kg |
| Measured change | 12.75 kg | 11.75 kg |
| Tolerance | 0.1 kg | 0.2 kg |
| Signed difference | 0 kg | −0.25 kg |
| Outcome | MATCH | MISMATCH |

Repeating comparison returned identical derived data; the actual downloaded
JSON equals the in-memory comparison. Both file declarations remain distinct
from independent verification in the UI and exports.

- [Completed result](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase2-completed-result.png)
- [Side-by-side comparison](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase2-comparison.png)
- [Narrow dark comparison](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase2-comparison-dark-narrow.png)
- [Narrow light comparison](../../../build/legacy-local/nearmitra-windows-app/build/research-lab/phase2-comparison-light-narrow.png)

## Phase 3 — Read-only MCP replay result

New tool: **`get_windows_replay_result`**, no arguments. Existing tools retain
their names, arguments and responses. The desktop browser publishes only
after an explicit successful evaluation (including a completed INCONCLUSIVE
decision). Invalid imports and review/export actions do not publish a run.

Data path:

`runBatchReplay` → bounded/coalesced `replay-publication.js` handoff →
same-origin, user-action-guarded `POST /api/resources/replay-result` →
desktop `audioipc.ReplayState` → current-user named pipe → MCP read.

The handoff has a 2.5-second client bound, at most one request in flight and
one replaceable pending latest result. Publisher sequence and run time reject
late older publications. Publication failure leaves the local replay result
intact and displays that MCP could not be updated; there is no background
retry. The desktop state is memory-only and clears when the desktop exits.

IPC uses the existing implementation and ACL:
`\\.\pipe\NearMitra.ReplayResult.v1.<current SID>`. It reuses the current-user
protected DACL, deny-network-logon rule, go-winio's remote-client rejection,
pipe-owner verification, two-second connect/read deadline, four concurrent
connections and 4096-byte client limit. The replay pipe adds no LAN listener.

Tool states:

- `available:true, status:no_completed_replay`: desktop present, no completed
  replay published in this desktop session.
- `available:true, status:completed`: compact result, mode `replay`, batch ID,
  outcome/reason, count, expected/measured/difference/tolerance in kg, schema
  version, source enum and actual UI completion `run_time`.
- `available:false, status:desktop_unavailable`: desktop closed/unreachable,
  access denied, invalid response or size/time failure, with a clear reason.

`source` is `bundled_fixture` or `imported_file`, never a raw imported label
or filename. `camera_declared_verified` records the input flag;
`independently_verified_by_nearmitra` is always false. `verification_basis`
is `file_declaration`, `fixture_declaration` or `unverified_declaration`.
Free-form file metadata/events are omitted. Path-like batch IDs are redacted;
MCP reasons use bounded safe wording rather than arbitrary imported text.
The full original reason/provenance remains in the UI/exported replay report.

MCP does not open a file, run an evaluator, start the desktop, request phone
approval, read a gateway or start capture. The new result handoff is local
HTTP between the existing browser and desktop; replay evaluation itself
still does not contact live providers. Earlier zero-network assertions are
now specifically zero **live-provider** requests; explicit completion can
publish this small local result.

## Phase 4 — Verification

**203 JavaScript tests**, relevant Go packages, desktop and MCP builds, and
`git diff --check` pass. The existing MCP stdio smoke test now checks four
read-only tools and all prior calls, plus no-completed/completed/closed replay
states through an actual same-user pipe. Existing clients need no argument
or response changes to their three original tools.

Built desktop + installed Edge + built stdio MCP evidence:

- Normal 1440×1100 and narrow 760×1100 windows in dark and light themes.
  No horizontal workspace overflow. Thirteen screenshots were captured and
  representative normal/narrow, import/error and comparison images visually
  inspected. Theme preference, raw config/hardware file bytes and the
  previously running installed desktop were restored afterward.
- Real Enter switched views; real Tab moved focus with a visible outline.
- Unconfigured scale displayed its setup action. Explicit fixture read
  returned 12.75 kg; next HTTP 503 kept 12.75 kg stale with the failure beside
  it. **Two gateway GETs, zero tare/control requests**.
- Stale phone display exercised using clearly staged UI data; selection
  change/late-response races covered by Go/JS fixtures, not physical phone.
- Actual local file import/review, malformed-file rejection, run, downloaded
  comparison export, and deterministic comparison passed.
- Existing seven bundled scenarios were run twice each through the redesigned
  UI; v1 export/reimport, MATCH/MISMATCH/INCONCLUSIVE, duplicates, invalid
  imports and the documented college example pair still passed.
- New MCP tool observed idle, then the imported variant's completed MISMATCH
  with `file_declaration`, then unavailable after desktop close. **Nine reads
  returned the same cached completion; zero extra gateway/phone requests and
  no increment of the UI replay run sequence.** Existing workspace and audio
  tools remained callable. Provider-read state stayed unchanged across reads.

Evidence artifacts:
`build/research-lab/ui-mcp-evidence.json` and the thirteen PNGs beside it;
legacy v1 interoperability is in
`build/replay-lab/experiment-ui-evidence.json`. Build artifacts are ignored.

## Exact build and launch paths

From `nearmitra-windows-app/`:

```powershell
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs
go test ./internal/iot ./internal/ui ./internal/capabilities ./internal/audioipc ./cmd/nearmitra-mcp
go build -ldflags="-H windowsgui -s -w" -o build/research-lab/NearMitra.exe .
go build -o build/research-lab/NearMitra-MCP.exe ./cmd/nearmitra-mcp
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_workspace_research.ps1
git diff --check
```

Desktop: `H:\flutter_work\farmitra_nearby_flutter\nearmitra-windows-app\build\research-lab\NearMitra.exe`.
Launch only one NearMitra desktop instance; open IoT → Resource Workspace.
MCP is the separate console executable:

```json
{
  "mcpServers": {
    "nearmitra-windows": {
      "command": "H:/flutter_work/farmitra_nearby_flutter/nearmitra-windows-app/build/research-lab/NearMitra-MCP.exe",
      "args": []
    }
  }
}
```

The desktop must be running for live replay IPC. MCP stdout is protocol only;
logs remain on stderr. The read tool does not start the desktop.

## Changed files and remaining hardware checks

- UI: `internal/ui/web/index.html`, `style.css`, `resource-workspace.js`,
  `resource-workspace.test.cjs`, `batch-replay-ui.js`.
- New comparison modules/tests: `internal/ui/web/replay-comparison.js`,
  `replay-comparison-ui.js`, `replay-comparison.test.cjs`.
- New bounded publication module/test: `internal/ui/web/replay-publication.js`,
  `replay-publication.test.cjs`.
- Desktop wiring: `internal/ui/server.go`, `launcher.go`, `batch_replay_test.go`;
  new `internal/ui/replay_result.go`, `replay_result_test.go`.
- IPC: `internal/audioipc/pipe_windows.go`; new `replay.go`, `replay_test.go`.
- MCP: `cmd/nearmitra-mcp/main.go`, `main_test.go`.
- Verification: new `tool/check_workspace_research.cjs`,
  `check_workspace_research.ps1`; compatible updates to
  `tool/check_batch_replay.cjs`, `tool/check_scale_workspace.cjs`.
- Documentation: this report and the MCP cross-reference.

**Live camera recognition: NOT RUN. Physical scale accuracy: NOT RUN.**
No compatible scale is available. Earlier failed physical recognition
evidence remains untouched. WASAPI capture/playback, live CCTV approval,
snapshot/recording and real phone approval were preserved and regression
tested at their existing seams, but were not re-exercised on real hardware
in this milestone. No inference/GPU execution claim is made.
