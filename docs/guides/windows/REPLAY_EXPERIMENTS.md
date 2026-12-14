# Import/export replay experiments — Milestone 11A

For the offline Node SDK/CLI and Python CSV integration using this same v1
contract and evaluator, see [Local Experiment SDK](EXPERIMENT_SDK.md).

UI: **IoT → Resource Workspace → Replay mode — Camera + Scale Lab**.
Choose a bundled scenario, or use **Import local replay experiment** to
select a local JSON file. Review its input summary, then click **Run replay**.
**Export inputs** downloads normalized experiment JSON; **Export decision
report** becomes available after running the current input. Changing the
selection or starting another import clears the previous exportable decision.
Canceling the picker leaves the current selection alone. Nothing is exported
automatically and imported files are held only in this browser session.

## Editable college-lab example and export pair

- Input: [college-batch.experiment.json](../../../scripts/testing/legacy/replay-experiments/college-batch.experiment.json)
- Expected/exported decision: [college-batch.decision.json](../../../scripts/testing/legacy/replay-experiments/college-batch.decision.json)

Import the example, review and run it, then export inputs and the report.
Its batch `college-lab-001` has three eligible rightward crossings, item
weight 4.25 kg, absolute batch tolerance 0.10 kg, baseline 0 kg and final
12.75 kg. Expected result: **MATCH**, camera count 3, expected weight
12.75 kg, measured change 12.75 kg and signed difference 0 kg.

For an editable mismatch, change `batch.final.weight_kg` to `11.75`:
the result becomes MISMATCH with difference −1 kg. Set `batch.final` to
`null` for an intentional missing reading: INCONCLUSIVE. Set
`batch.camera.verified` to `false` for an unverified-camera case. Use the
same batch ID on every observation/event intended to belong to the batch;
do not change only the top-level ID. Existing evaluator freshness and
same-batch rules still apply.

## Experiment file version 1

The file is JSON with this envelope; the linked example contains all fields:

```json
{
  "kind": "nearmitra.replay.experiment",
  "schema_version": 1,
  "mode": "replay",
  "units": { "weight": "kg", "time": "ms" },
  "source": {
    "label": "College lab editable synthetic batch",
    "verification_note": "Verification is declared by this input's author."
  },
  "batch": {
    "batch_id": "college-lab-001",
    "item_weight_kg": 4.25,
    "tolerance_kg": 0.1,
    "direction": "right",
    "max_age_ms": 60000,
    "clock_ms": 6000,
    "baseline": { "batch_id": "college-lab-001", "at_ms": 0, "weight_kg": 0 },
    "camera": {
      "batch_id": "college-lab-001",
      "at_ms": 4500,
      "complete": true,
      "verified": true,
      "crossings": [
        { "id": "forward-1", "batch_id": "college-lab-001", "at_ms": 1000, "direction": "right", "eligible": true },
        { "id": "reverse", "batch_id": "college-lab-001", "at_ms": 2000, "direction": "left", "eligible": false },
        { "id": "pause-2", "batch_id": "college-lab-001", "at_ms": 3000, "direction": "right", "eligible": true },
        { "id": "linger-3", "batch_id": "college-lab-001", "at_ms": 4000, "direction": "right", "eligible": true }
      ]
    },
    "final": { "batch_id": "college-lab-001", "at_ms": 5000, "weight_kg": 12.75 }
  }
}
```

The envelope above produces the same matching three-item decision as the
linked editable example.

| Field | Contract |
| --- | --- |
| `kind`, `schema_version`, `mode` | Exact envelope values shown above. Unsupported versions are rejected, not guessed. |
| `units` | Weight must be `kg`, time must be `ms`. No implicit unit conversion. |
| `source.label` | Required non-empty descriptive declaration, maximum 256 characters. |
| `source.verification_note` | Required non-empty description of the declared source/verification, maximum 2048 characters. Treated as untrusted text. |
| `batch.batch_id` | Required non-empty stable ID, maximum 128 characters. |
| `item_weight_kg` | Finite, positive numeric weight; strings are rejected. |
| `tolerance_kg` | Finite, non-negative **absolute whole-batch** tolerance, including its boundary. |
| `direction` | `right` in this version. |
| `max_age_ms`, `clock_ms` | Non-negative safe integers. Time is relative to replay start, never wall time. |
| `baseline`, `final` | Required keys; each contains `batch_id`, non-negative integer `at_ms` and non-negative numeric `weight_kg`, or explicit `null` for a missing observation. Zero weight is valid. |
| `camera` | Required key; object with `batch_id`, `at_ms`, boolean `complete`, boolean `verified`, and a `crossings` array, or explicit `null`. |
| Camera crossing | Required stable `id`, `batch_id`, integer `at_ms`, direction `right`/`left`, boolean `eligible`. IDs maximum 128 characters. |

Weight values support at most six decimal places and the existing evaluator's
safe integer micro-kilogram range. Event count is limited to **256 deliveries,
including duplicates**. File size is limited to **65,536 UTF-8 bytes** before
parsing; the picker also checks file size before reading it. Events normalize
into ascending timestamp order; equal-time deliveries keep their input order.
Identical crossing IDs still deduplicate in the unchanged evaluator;
conflicting duplicates remain INCONCLUSIVE.

Missing keys, malformed JSON, invalid units/types/values and unsupported
versions are import errors with field-specific guidance. Explicit null
observations, stale/future observations, wrong-batch data, incomplete camera
results and conflicting events are valid test cases evaluated as
INCONCLUSIVE. Imported data is not repaired into a successful batch.
Unknown fields are omitted from normalized exports. No supplied extra
`trusted` or `independently_verified` property grants trust.

## Verification meaning and decision report

`camera.verified: true` is a declaration by the file author. NearMitra has
not independently verified the camera, recognition, labels or physical
weight. This distinction appears in the review, visible result and export:

```json
{
  "verification": {
    "camera_declared_verified": true,
    "independently_verified_by_nearmitra": false,
    "basis": "Input declaration only. Replay does not independently verify camera recognition or physical weight."
  }
}
```

Reports use `kind: "nearmitra.replay.decision"`, `schema_version: 1`,
`experiment_schema_version: 1`, `mode: "replay"`, explicit units and
`input_origin` (`bundled_fixture` or `imported_file`, assigned by the UI).
They include batch ID, replay evaluation time, `status` (the outcome), reason,
camera count, expected weight, measured change, signed difference and
tolerance, plus declared source metadata and the verification distinction.
Unknown numeric results remain null. A decision report is not an experiment
file; reimport the **inputs** export to reproduce a run.

Input exports are normalized, readable JSON when that fits the size limit.
Near the limit they use compact JSON, so pretty-printing cannot make an
otherwise valid exported experiment impossible to reimport. Downloads use
the app's existing local Blob/anchor pattern and safe filenames. No new
backend file writer, route, provider or dependency is involved.

## Production wiring and isolation

`replay-experiment.js` is the pure versioned adapter: `parse` → `normalize`,
`serialize` for input export, and `report` → existing
`NearMitraBatchReplay.evaluate(batch, clockMS)`. **The evaluator itself is
unchanged.** Bundled fixtures pass through the same adapter/evaluator as
imports. `batch-replay-ui.js` handles the local file input and explicit
downloads; generation guards discard a late file read after the operator
changes selections. Invalid imports disable run/export so a previous
decision cannot silently be exported as the new experiment's result.

Source labels/notes are rendered with text content. Imports, runs and
exports perform no gateway request, camera open, tare, Ollama request,
settings write or update to saved live resource observations. Backend work
is only allowlisting the new embedded JS asset. All MCP tools retain their
existing names, contracts and live state paths; experiments are not published
through MCP.

## Verification evidence

- **197 JavaScript tests** pass, including 16 import/export tests. Coverage:
  all seven scenarios through parsing, deterministic export/reimport,
  duplicate events, invalid inputs, trust metadata, null observations, valid
  zero, UTF-8 byte bounds, near-limit export/reimport, selection races and
  explicit-only local exports.
- Relevant Go tests pass: IoT, UI (including embedded import/export assets),
  capabilities, audio IPC and existing stdio MCP tests.
- Current Windows desktop build and `git diff --check` pass.
- Actual built UI test uses installed Edge's local file input and real Blob
  downloads. The bundled matching scenario's exported input was selected
  from disk and reimported: status, reason and every numeric result were
  identical. Origin correctly changed from bundled to imported.
- All seven file-import scenarios produced the expected outcomes:
  MATCH, MISMATCH, missing/stale/wrong-batch INCONCLUSIVE, duplicate MATCH
  (count remains 3), and unverified-camera INCONCLUSIVE.
- The built UI rejected malformed JSON, unsupported version, invalid units
  and a missing required field, with disabled stale run/report export.
- The college example's actual downloaded report equals the documented
  example report. No replay-initiated network/live action requests occurred;
  saved scale, battery and Ollama observations were unchanged. The previously
  running installed desktop was restored after the test.

Structured evidence: `build/replay-lab/experiment-ui-evidence.json`.
It records the actual local download directory and per-case outcomes.

```powershell
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs
go test ./internal/iot ./internal/ui ./internal/capabilities ./internal/audioipc ./cmd/nearmitra-mcp
go build -ldflags="-H windowsgui -s -w" -o build/replay-lab/NearMitra.exe .
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_batch_replay.ps1 -Experiments
git diff --check
```

## Changed files and open physical checks

- New: `internal/ui/web/replay-experiment.js`, `replay-experiment.test.cjs`.
- Updated UI: `internal/ui/web/batch-replay-ui.js`, `index.html`.
- Embedded-asset wiring/test: `internal/ui/server.go`, `internal/ui/batch_replay_test.go`.
- Existing UI test loads the adapter: `internal/ui/web/batch-replay.test.cjs`.
- Extended opt-in verification: `tool/check_batch_replay.cjs`, `tool/check_batch_replay.ps1`.
- New example pair: `tool/replay-experiments/college-batch.experiment.json`,
  `tool/replay-experiments/college-batch.decision.json`.
- Documentation: `REPLAY_EXPERIMENTS.md`, cross-link in `BATCH_REPLAY_LAB.md`.

**Physical camera + scale checks: NOT RUN.** No scale is available. Live
positive box recognition, physical weighing accuracy/stability and real
camera/scale synchronization remain unverified. Existing physical failures
remain visible in the camera validation reports. File-declared verification
changes none of those facts.
