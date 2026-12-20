# Camera + Scale Replay Lab — Milestone 10B

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

Milestone 11A adds local experiment import/export without changing the
evaluator or bundled outcomes. See [Replay experiment format and examples](REPLAY_EXPERIMENTS.md).

UI path: **IoT → Resource Workspace → Replay mode — Camera + Scale Lab →
choose Bundled scenario → Run replay**. Results show a readable summary,
an expandable structured decision and the complete replay inputs/timeline.
Every result is explicitly labeled Replay. Runs require no phone, scale,
Ollama, model download or additional runtime.

## Reused inputs and batch definition

`internal/ui/web/pilot-replay-inputs.js` holds shared synthetic labels and
gateway values. The existing `tool/box-pilot-fixture.html` uses its expected
three-crossing label; the existing scale gateway fixture
`tool/check_scale_workspace.cjs` uses its valid zero and 12.75 kg readings.
Their capture/detection and HTTP fixture behavior are unchanged.

The Replay Lab consumes **typed, manually labeled fixture events** mapped
to a deterministic timeline. Clicking Run does not decode video or rerun
the detector. Label verification applies only to known synthetic replay
ground truth. It does not promote the pilot's live
`recognition_validated:false` observations to verified detections. The
unverified-camera scenario must return INCONCLUSIVE. Earlier failed phone
tests remain in the existing camera reports without alteration.

Each bundled scenario has its own stable batch ID, such as
`replay-match-001`. Each run obtains a fresh input copy; rerunning the same
scenario preserves its ID, inputs, timeline and result. No prior run's
observations or saved live state are merged into the batch.

Common batch configuration:

- Per eligible item: **4.25 kg**.
- Allowed absolute **whole-batch** tolerance: **0.10 kg**, inclusive.
- Eligible direction: rightward. Reverse events are not eligible.
- Freshness limit: **60,000 ms**, measured solely on the supplied replay clock.
- Weights use integer micro-kilograms internally; differences report kg.
- Signed difference = `(final − baseline) − eligible_count × item_weight`.

| Replay time (ms from batch start) | Observation |
| --- | --- |
| 0 | Scale baseline: 0 kg |
| 1000 | `forward-1`, eligible rightward crossing |
| 2000 | `reverse`, excluded leftward pass |
| 3000 | `pause-2`, eligible rightward crossing after pause |
| 4000 | `linger-3`, eligible rightward crossing after lingering |
| 4500 | Complete, fixture-label-verified camera result |
| 5000 | Scale final: 12.75 kg |
| 6000 | Evaluate batch |

Thus the matching batch expects `3 × 4.25 = 12.75 kg` and observes
`12.75 − 0 = 12.75 kg`, a difference of 0 kg.

## Decision and isolation

`NearMitraBatchReplay.evaluate(batch, clockMS)` in `batch-replay.js` is a
pure reusable function, independent of DOM, HTTP, live providers and wall
clock. It returns mode, batch ID, replay evaluation time, status, reason,
camera count, expected weight, measured change, signed difference and
tolerance. Unknown numeric observations remain null, never fabricated zero.
Known camera counts/expected weight remain visible if scale data is missing.

All required camera/scale observations and crossings must belong to the
batch. Required observations must be fresh, not future-dated, and ordered
baseline → crossings → camera completion → final. Missing, stale,
wrong-batch, invalid, incomplete or unverified inputs produce INCONCLUSIVE.
Crossing IDs deduplicate identical deliveries; conflicting duplicates are
inconclusive. Processing is bounded to 256 crossing deliveries and rejects
unsafe numeric ranges. Results never imply stable physical weight.

`batch-replay-ui.js` reads only bundled fixtures and updates only the Replay
Lab DOM. It performs no fetch, capture, generation, gateway read, tare,
recording, persistent write or Activity Log write. Live resource snapshots,
CCTV controls and all three MCP tools remain separate and unchanged. The
only backend wiring adds the four static JS assets to the embedded UI's
existing allowlist; there is no new API or MCP route.

## Expected versus observed on the built Windows UI

All scenarios were selected and run **twice** through the actual current-source
desktop's embedded UI using installed Edge. Every repeated structured result
and timeline was identical.

| Scenario | Fixture variation | Expected | Observed |
| --- | --- | --- | --- |
| match | Common inputs | MATCH | MATCH; 3 items, 12.75 kg change, difference 0 kg |
| mismatch | Final 11.75 kg | MISMATCH | MISMATCH; difference −1 kg |
| missing | No final reading | INCONCLUSIVE | INCONCLUSIVE; final missing |
| stale | Evaluate at 61,000 ms | INCONCLUSIVE | INCONCLUSIVE; baseline stale |
| wrong-batch | Final belongs to `another-batch` | INCONCLUSIVE | INCONCLUSIVE; foreign final |
| duplicate | Deliver `forward-1` twice | MATCH | MATCH; count stays 3 |
| unverified | Camera verification false | INCONCLUSIVE | INCONCLUSIVE; camera unverified |

Network evidence: **zero replay-initiated requests and zero live action
requests**. Saved scale, phone battery and Ollama observations were equal
before and after all runs. The previously running installed desktop was
restored after testing. Evidence:
`build/replay-lab/ui-evidence.json` (ignored build artifact).

The original decoded WebRTC fixture was also rerun with the shared labels:
first session **3/3**, second independent session **1/1**, no extra linger
counts and no scene guard stop. It processed 112 frames in 17.2645 seconds
(6.49 processed frames/s; mean frame work 1.46 ms). This remains a synthetic
decoded fixture, not a physical phone success. Evidence:
`build/box-pilot/decoded-evidence.json`.

Validation: **181 JavaScript tests**, relevant Go packages including the
embedded-asset test and existing stdio MCP tests, Windows desktop build and
`git diff --check` pass. Tests additionally cover tolerance boundaries,
non-zero scale baselines, valid zero, out-of-order/future observations,
conflicting IDs, wrong-batch crossings, malformed data, deterministic
repetition, input immutability, and absence of live requests/state mutation.

Commands from `nearmitra-windows-app/`:

```powershell
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs
go test ./internal/iot ./internal/ui ./internal/capabilities ./internal/audioipc ./cmd/nearmitra-mcp
go build -ldflags="-H windowsgui -s -w" -o build/replay-lab/NearMitra.exe .
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_batch_replay.ps1
node tool/check_box_pilot_browser.cjs
git diff --check
```

## Changed files and remaining checks

- New: `internal/ui/web/pilot-replay-inputs.js`, `batch-replay.js`,
  `batch-replay-fixtures.js`, `batch-replay-ui.js`, `batch-replay.test.cjs`.
- New: `internal/ui/batch_replay_test.go`.
- Modified UI embedding/markup: `internal/ui/server.go`,
  `internal/ui/web/index.html`.
- Modified fixture reuse only: `tool/box-pilot-fixture.html`,
  `tool/check_scale_workspace.cjs`.
- New verification tools: `tool/check_batch_replay.cjs`,
  `tool/check_batch_replay.ps1`.
- New report: `BATCH_REPLAY_LAB.md`.

**Physical camera + scale checks: NOT RUN.** The operator has no scale
available. Physical scale accuracy/stability, live positive box recognition,
and synchronized camera/scale measurements remain unverified. Replay is
independent of those checks and grants no live recognition claim.
