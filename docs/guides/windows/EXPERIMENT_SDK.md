# Local Experiment SDK and CLI — Milestone 13

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

Offline developer tooling for the existing Windows Camera + Scale Replay
Lab. No camera, phone, scale, Ollama, service, account, model download or GPU
is required. Existing Windows UI, A/B comparison, v1 files and all four MCP
tools keep their contracts.

## Shared engine and runtime boundary

The canonical engine already supports both a browser global and CommonJS:

- `internal/ui/web/batch-replay.js`: pure `evaluate(batch, clockMS)`.
- `internal/ui/web/replay-experiment.js`: v1 parsing/validation,
  normalization, bounded serialization and decision export. It calls the
  evaluator above; the Windows UI imports this same adapter directly.
- **`sdk/experiments.cjs`**: stable local Node entry point delegating to that
  exact adapter. No alternate validator/evaluator or Python decision rules.
- `cmd/nearmitra-experiment/main.cjs`: small local-file CLI using the SDK.

Node.js **18+** is a developer CLI/Node SDK prerequisite; tested locally with
22.13.1. Python **3.9+** is needed only for the optional research example;
tested with 3.13.1. There are no npm/pip dependencies or install/download
steps. These runtimes are **not added to the normal Windows app installation**.
The desktop continues to use its embedded JavaScript in Edge.

## Exact CLI commands

Run from `nearmitra-windows-app/`:

```powershell
node cmd/nearmitra-experiment/main.cjs --help
node cmd/nearmitra-experiment/main.cjs validate tool/replay-experiments/college-batch.experiment.json
node cmd/nearmitra-experiment/main.cjs evaluate tool/replay-experiments/college-batch.experiment.json
```

Successful validation returns JSON with `kind: nearmitra.replay.validation`,
schema version 1, `mode: replay`, `valid: true`, batch ID `college-lab-001`,
four event deliveries, explicit units, camera-presence flag and the shared
limits. Validation means structurally valid replay input; it does not mean
the observations are complete, fresh, same-batch or independently verified.

Evaluation emits the existing v1 `nearmitra.replay.decision` report. For this
example: MATCH, count 3, expected 12.75 kg, measured change 12.75 kg,
difference 0 kg and tolerance 0.1 kg. Full expected output is already in
`tool/replay-experiments/college-batch.decision.json`; CLI output matches it.
The status field is the outcome, not the process exit code.

To save an explicit UTF-8 report (create its parent directory first):

```powershell
New-Item -ItemType Directory -Force build/experiment-sdk | Out-Null
node cmd/nearmitra-experiment/main.cjs evaluate tool/replay-experiments/college-batch.experiment.json --output build/experiment-sdk/college-decision.json
```

`--output` writes only the named data file and still emits identical JSON to
stdout. It does not modify the input, create parent directories or change
Windows settings. An output path equal to the input is rejected. Without
`--output`, the CLI writes no output file. Prefer this option over Windows
PowerShell redirection when a UTF-8 JSON file is required.

| Exit code | Meaning |
| --- | --- |
| 0 | Successful help/validation/evaluation. MATCH, MISMATCH **and INCONCLUSIVE** are all valid evaluation outcomes. |
| 2 | Invalid experiment: malformed JSON, unsupported version, units/types/values, required fields, byte/event limits. |
| 3 | File I/O or execution/runtime failure (missing file, directory/device input, failed output write, unsupported Node runtime). |
| 64 | Command usage error (unknown command/options, missing arguments, same input/output path). |

On failure stdout is empty; stderr contains a JSON diagnostic with kind
`nearmitra.replay.error`, replay mode, code and actionable message. Input
schema failures use `code: invalid_input`; OS I/O diagnostic codes may be
platform-specific, such as ENOENT. `--help` itself emits machine-readable
JSON to stdout. A schema-valid experiment with `final: null` is not an error:
evaluate returns INCONCLUSIVE, explains the missing final, and exits zero.

The CLI accepts local regular files only, not stdin, URLs or device/pipe
inputs. It bounds reads on the opened descriptor to the shared limit plus
one detection byte, including if the file grows after its initial stat.

## Node SDK use

```javascript
const fs = require('node:fs');
const sdk = require('./sdk/experiments.cjs');
const text = fs.readFileSync('tool/replay-experiments/college-batch.experiment.json', 'utf8');
const normalized = sdk.validate(text); // throws actionable v1 validation error
const decision = sdk.evaluate(text);   // same report as Windows imported replay
const exportableInputs = sdk.serialize(normalized); // round-trip-safe JSON
console.log(decision.status); // MATCH
```

`validate` and `evaluate` consume JSON **text**, so both apply the file-byte
limit and the existing event limit. `serialize` delegates to the existing
bounded normalizer/exporter. `VERSION`, `MAX_BYTES`, `MAX_EVENTS` are read
directly from the shared adapter. SDK calls have no file/provider side
effects; file I/O belongs to the caller/CLI. The public entry object is frozen.

## Experiment contract retained from v1

See [the complete v1 format](REPLAY_EXPERIMENTS.md) and its editable JSON pair.
Key rules shared across the UI, SDK and CLI:

- Exact kind `nearmitra.replay.experiment`, schema version 1, mode `replay`.
- Explicit units **kg** and **ms**; no implicit unit conversion. Numeric
  weights support six decimal places and the existing safe integer
  micro-kilogram range. Item weight is positive; baseline/final/tolerance
  may be valid zero. Tolerance applies to the **whole batch**, inclusively.
- All timestamps are non-negative replay-relative integer milliseconds.
  Freshness uses `batch.clock_ms` and `max_age_ms`, never wall time. At the
  freshness boundary a reading is usable; strictly older is stale. Future
  and out-of-order required observations are inconclusive.
- Every required observation/crossing must belong to the declared batch.
  Wrong-batch data is not silently relabeled or merged into a count.
- Events normalize into timestamp order. Identical crossing IDs deduplicate;
  conflicting duplicates are inconclusive. Only eligible rightward crossings
  count in this version. Delivery count can differ from eligible item count.
- Explicit null baseline/final/camera represents a deliberately missing
  observation and yields INCONCLUSIVE. Omitted required keys are invalid
  input. Stale, wrong-batch, incomplete and unverified observations are valid
  scenarios yielding INCONCLUSIVE, not CLI failures.
- Expected weight = eligible count × configured item weight. Measured change
  = final − baseline. Difference = measured − expected. Unknown results stay
  null; failed/missing data does not become a new zero measurement.
- File-declared `camera.verified:true` remains a declaration. Reports retain
  `camera_declared_verified` and always
  `independently_verified_by_nearmitra:false`. CLI file inputs have
  `input_origin: imported_file`, matching the UI's import path; source
  descriptions are not authentication or independent recognition evidence.
- **65,536 UTF-8 bytes / 256 event deliveries including duplicates** are the
  same shared limits everywhere. Nothing installs a second registry or
  starts a live provider. Existing normalized input/decision exports retain
  their v1 shape and meanings.

## Python research integration: tables → v1 → NearMitra report

`examples/experiment-sdk/from_csv.py` uses only Python's standard library.
It maps CSV rows into a v1 experiment, gets limits from CLI JSON help, invokes
CLI validation/evaluation, then reads the decision JSON. Python does **not**
compute the camera count, expected weight, measured difference or outcome.

The tables reuse the existing college fixture's observations:

`examples/experiment-sdk/camera-events.csv`:

```csv
id,batch_id,at_ms,direction,eligible
forward-1,college-lab-001,1000,right,true
reverse,college-lab-001,2000,left,false
pause-2,college-lab-001,3000,right,true
linger-3,college-lab-001,4000,right,true
```

`examples/experiment-sdk/scale-readings.csv`:

```csv
observation,batch_id,at_ms,weight_kg
baseline,college-lab-001,0,0
final,college-lab-001,5000,12.75
```

Run from `nearmitra-windows-app/`:

```powershell
python examples/experiment-sdk/from_csv.py
```

Generated files (UTF-8, under the ignored build directory):

- `build/experiment-sdk/python/experiment.json`
- `build/experiment-sdk/python/validation.json`
- `build/experiment-sdk/python/decision.json`

The printed summary contains mode replay, batch `college-lab-001`, status
MATCH, count 3, expected/measured 12.75 kg, tolerance 0.1 kg,
`independently_verified_by_nearmitra:false` and these output paths.

For your own tables and local Node executable:

```powershell
python examples/experiment-sdk/from_csv.py --node node --camera-events examples/experiment-sdk/camera-events.csv --scale-readings examples/experiment-sdk/scale-readings.csv --output-dir build/experiment-sdk/custom
python examples/experiment-sdk/from_csv.py --item-weight-kg 4 --tolerance-kg 0 --output-dir build/experiment-sdk/mismatch
python examples/experiment-sdk/from_csv.py --no-camera-verified --output-dir build/experiment-sdk/unverified
```

Expected outcomes, all successful example runs: default **MATCH**; item weight
4/tolerance 0 **MISMATCH**; `--no-camera-verified` **INCONCLUSIVE**. The Python
summary reads these outcomes from NearMitra's report. `--camera-verified` is
explicitly an author declaration. Table IDs/times/units are not silently
changed to make data pass. CSV row/type mapping errors or a failed CLI step
exit 1 with a diagnostic; no pip/model/provider operation occurs.

## Parity and regression evidence

**223 JavaScript/SDK/CLI tests** pass, including 20 SDK/CLI tests. Actual local
Python integration ran (no skips), including MATCH, MISMATCH and INCONCLUSIVE.
Relevant Go tests, Windows desktop/MCP builds and `git diff --check` pass.

The built Windows UI at **IoT → Resource Workspace → Replay Lab** imported
the same files passed to the external CLI. Ten **entire decision reports**
matched, not only selected numbers; no report fields needed to be ignored.
The test also verifies that the built UI's validator/evaluator source assets
exactly match the files required by the CLI's SDK.

| Cases | UI and CLI result |
| --- | --- |
| Matching input, exported/reimported match, college JSON, Python-generated JSON | MATCH; count 3, expected/measured 12.75 kg, tolerance 0.1 kg |
| Weight mismatch | MISMATCH; same outcome/reason/numbers in both tools |
| Missing final, stale baseline, wrong-batch final | INCONCLUSIVE with identical reason and null/known numeric fields |
| Duplicate crossing | MATCH, eligible count remains 3 |
| Unverified camera | INCONCLUSIVE; declaration remains distinct from independent verification |
| Malformed JSON, unsupported version, invalid units, omitted final key | UI rejected; both CLI commands exit 2 with the same actionable diagnostic |

Parity artifact: `build/experiment-sdk/ui-cli-parity.json`, containing all ten
reports, four invalid-input comparisons, `ignored_report_fields: []`, current
engine-source equality and zero live-provider requests. Replay runs in the
UI still publish their existing small **local** completion snapshot for MCP;
the CLI itself never publishes or contacts the desktop.

The current-source Research Lab regression test also passed: A/B comparison
and actual downloaded export, all four read-only MCP tool names, idle /
completed / closed replay states, and nine identical cached MCP reads with
no new replay, phone request or gateway read. Explicit scale fixture reads
in that separate regression test remain two GETs and zero tare/control
requests. App/settings were restored after both built-UI test runs.

CLI tests run with network/process-provider imports blocked and an empty
APPDATA location: evaluation succeeds without initializing Windows config.
Invalid input, explicit-only UTF-8 output, file-size/event bounds and output
write errors are covered. No normal UI/SDK evaluator rules were rewritten.

## Reproduce verification and builds

```powershell
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
go test ./internal/iot ./internal/ui ./internal/capabilities ./internal/audioipc ./cmd/nearmitra-mcp
go build -ldflags="-H windowsgui -s -w" -o build/replay-lab/NearMitra.exe .
go build -ldflags="-H windowsgui -s -w" -o build/research-lab/NearMitra.exe .
go build -o build/research-lab/NearMitra-MCP.exe ./cmd/nearmitra-mcp
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_batch_replay.ps1 -CLIParity
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_workspace_research.ps1
git diff --check
```

## Changed files and open hardware checks

- New: `sdk/experiments.cjs`, `sdk/experiments.test.cjs`.
- New: `cmd/nearmitra-experiment/main.cjs`, `main.test.cjs`.
- New Python example/data: `examples/experiment-sdk/from_csv.py`,
  `camera-events.csv`, `scale-readings.csv`.
- Extended built-UI parity test: `tool/check_batch_replay.cjs`,
  `tool/check_batch_replay.ps1` (`-CLIParity`; original modes preserved).
- Documentation: `EXPERIMENT_SDK.md`, link from `REPLAY_EXPERIMENTS.md`.

Existing UI code, evaluator/validator, bundled fixtures, saved v1 JSON pair,
A/B comparison, Go/MCP production code, live hardware and installation paths
are unchanged by this milestone.

**Live camera recognition: NOT RUN. Physical scale accuracy: NOT RUN.**
The example and parity results use declared synthetic/tabular observations.
They do not resolve the earlier physical recognition failures or establish
scale stability/accuracy. GPU integration remains outside scope.
