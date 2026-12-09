# M21b — Detached saved snapshots

2026-12-06. P1 incremental copy boundary. **PASS for source/automated acceptance.** Same `develop`/`c2f026bf9148683ca50de7c4137145319ccef250` baseline. No dependency, settings migration, application build, hardware activation, commit or push.

## Problem and implementation

Bundled and external managers previously copied snapshots by marshaling and unmarshaling their complete states under the owner mutex, ignoring copy errors. The Agent projection also returned pointers into its input Workspace timestamps. A new test reproduced that timestamp alias before the fix.

Both existing manager snapshot paths now explicitly copy manifest slices, check timestamp pointers, observations and nested job values. `resource.CloneObservation` is a pure helper, used by those actual paths. It preserves numeric zero and canonical omission of an irrelevant numeric value for structured jobs. Source times keep the same instant; no freshness or receipt semantics change. Invalid nonfinite numbers remain invalid JSON rather than being silently converted to valid measurements. Normal provider validation remains in the existing owners.

Agent projection copies extension, battery and scale timestamps into detached values. No new registry, state owner, cache, grant, provider request, capability or UI is added. Last successful value, latest attempt, stale state, disabled filtering, epochs and authenticated adapter behavior are unchanged.

## Exact owned files

- New `internal/resource/copy.go`, `copy_test.go`.
- New `internal/extensions/snapshot_copy.go`, `snapshot_copy_test.go`.
- New `internal/agentconnections/snapshot_copy_test.go`.
- `internal/extensions/manager.go`, `external_manager.go`: only replace snapshot JSON round trips with typed copying. Manager persistence still uses its existing JSON implementation.
- `internal/agentconnections/context.go`: three timestamp value-copy hunks. Preserve the earlier M21a import/type changes in this mixed file.

## Verification

| Check | Result |
| --- | --- |
| Before `go test -count=1 ./internal/extensions -run '^TestSnapshotCopy' -v` | PASS, 3 characterization tests / 1.325s on old copy path |
| Before Agent timestamp-isolation test | Expected FAIL, 1.019s; reproduced the existing input mutation |
| After focused resource/extension/Agent tests | PASS, 13 top-level tests plus 10 subcases; resource 0.584s, extensions 1.525s, Agent 1.028s |
| Existing handwritten JSON goldens, no-provider-call and copy-isolation tests | PASS unchanged; nil/empty manifest slices, job numeric omission, valid zero, check timestamps and nested jobs preserved |
| Full Go initial attempt | FAIL, exit 1 / 56.404s: new M21c MCP schema assertion ran before its fixture file had been completed; all other packages passed. Rerun required after stable fixture; no production relaxation |
| Full Go stable rerun `go test -p 1 -count=1 ./...` | PASS, exit 0 / 49.042s; all packages including complete four-tool MCP schema comparison and actual stdio smoke |
| Full JavaScript | PASS, 33 files / 312 tests, zero failures; 2.979s wall time |
| `flutter test --no-pub --reporter expanded` | PASS, 136 tests, exit 0 / 40.022s wall time, including accepted R01 security tests |
| `git diff --check` | PASS |
| Race/full-vet, native/deployed behavior, full application builds | Existing audit debt / NOT RUN as recorded in risk register |

Focused command: `go test -count=1 ./internal/resource ./internal/extensions ./internal/agentconnections -run '^(TestCloneObservation|TestPortableResource|TestSnapshotContract|TestSnapshotCopy|TestAgentProjectionObservationTimestampDoesNotAliasInput|TestSavedJobContext)'`. Installed Go 1.27.0 windows/amd64, offline module access, isolated settings. No test uses private content or real hardware.

Same 100-iteration `BenchmarkSnapshotContractCapabilities` after the change: **1,543 ns/op, 1,816 B/op, 13 allocs/op**, compared with M21a's 57,405 ns/op, 8,581 B/op, 33 allocs/op. This measures the detached projection of one bundled and one external saved capability, with zero provider calls. It is not a load/capacity or real network performance claim.

## Review and rollback

Typed copies cover every current reference-bearing field. A future mutable field must extend this boundary and mutation tests. Wall/source-clock age behavior is deliberately unchanged (R16); JSON endpoint output and all permission ownership remain compatible. R14 is only reduced for these snapshot/projection aliases; other audited concurrency problems and race-environment debt remain open. P1 and P7 are not complete.

Reverse only the two manager copy call sites and three Agent timestamp hunks together with these five new helper/test files. Keep M21a portable aliases/goldens/Workspace injection and every P0 change. No durable schema or user data was changed. Never restore mixed context.go or the repository wholesale. No rollback applied.
