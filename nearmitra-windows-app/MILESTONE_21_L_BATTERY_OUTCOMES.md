# M21l — Portable phone battery outcome application

2026-12-06. **PASS for source/functional acceptance**, P1/P7 still pending. Same develop HEAD c2f026bf9148683ca50de7c4137145319ccef250; no staging, commits, dependencies, full application builds or physical resource activation.

The actual `runCheck → applyBatteryLocked` path now translates only allowed transport/battery facts at the UI edge and calls `resource.ApplyWorkspaceBatteryOutcome`. `PhoneBatteryReply` carries failure/timeout, optional reported status, battery-object presence, optional float64 level and bool charging. It carries no raw error, sensor map, location or credentials. A reported status is a legacy peer report, not authenticated identity or a durable permission grant.

The existing owner applies the returned battery state and clears its invalidation flag only after success. Failure retains the previous LastSuccess pointer, observation time, support/readiness and stale field. Attempt start/target remain unchanged; completion is sampled once before interpretation. This is an owner transition, not a snapshot boundary: live monotonic timestamps are retained and no Clone/Round/JSON canonicalization is performed. External consumers still receive detached snapshots through M21j.

Exact precedence is preserved: initial context deadline; missing/unreachable or route/session-mismatched selection; reply/context/network timeout; reported telemetry status; generic failure; then battery shape/value validation. The shared `BatteryReplyMatchesSelection` predicate preserves existing lazy error/map inspection and is only a route/session check. The UI adapter also retains the second context-deadline check inside error interpretation. Expired/disconnected results do not invoke net.Error.Timeout. Existing error-kind behavior, including unknown/empty kinds, remains unchanged. Context cancellation is still governed by runCheck admission/discard/finalization; this helper adds no new cancellation or identity check.

Valid readings remain only finite integral float64 values 0–100. Zero/100 are valid; missing battery objects use the generic reason, malformed levels use the specific reason, and absent/nonbool charging defaults false. Success updates support/readiness and shared_response wording without granting future access. All other sensor fields are ignored. Providers, 90s wait, goroutines, channel capacity, epoch, workflow/logging and permissions are unchanged.

Owned paths: new `internal/resource/workspace_battery.go`, `workspace_battery_test.go`, `internal/ui/workspace_battery_test.go`; only applyBatteryLocked, new workspaceBatteryReply and the now-unused math import in `internal/ui/resource_workspace.go`; standard-library math added to `internal/resource/extension_test.go`'s explicit import allowlist. No module dependency changed. This report and continuity files include DEV-016 and remaining risks.

| Check | Evidence |
| --- | --- |
| Original UI characterization | PASS, 0.191s; 40 classification cases, five immediate success/failure sequences plus existing lifecycle tests |
| Same unchanged tests after wiring, all Workspace regressions | PASS, UI 0.415s; characterization SHA256 BEBF1E34883CC68E229E1AEF60B9E56A361CB25995EE2FB3B5C1C314BDA244BE |
| Portable focused rules and import guard | PASS, 0.748s in combined gate; success/zero/full, 18 failure/precedence cases, 5 association cases plus missing/offline, explicit live time and prior state identity |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0, **88.368s**, offline installed toolchain/isolated profile |
| Full Windows JavaScript | **327 PASS**, 34 files, no failures/skips, **2.661s** |
| `go vet ./internal/resource` | PASS; six known full native vet warnings remain FAIL and race toolchain remains BLOCKED |
| Linux amd64 Resource test-only compile | PASS; not executed on Linux, no full app build |
| Existing HTTP/Workspace/all four MCP schemas | PASS unchanged in full Go suite; schema SHA B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Source review | PASS: pure transition and wired adapter independently checked for precedence, lazy inspection, typed whitelist, live timestamps and sole ownership |
| Preservation | Ten R01/maintainer document hashes, prior characterization files and MCP golden unchanged; Go/Flutter dependency files and Git index unchanged |
| `git diff --check` / owned-new-file whitespace | PASS |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e, not rerun in this Windows-only slice |
| Full application builds / real phone approval / hardware / deployed behavior | NOT RUN |

Focused command: `go test -count=1 ./internal/resource ./internal/ui -run '^TestWorkspace|^TestBatteryReplyAssociation|^TestCloneWorkspace|^TestPortableResourceContract'`. Full Go/JS/vet/portable commands follow M21j with math as a reviewed stdlib-only dependency. Existing MCP smoke compiles a temporary protocol test executable and enumerates Windows endpoint metadata only, with no capture and fake Ollama. Live resource opt-ins off.

Rollback the applyBatteryLocked/typed adapter/math-import hunk, the three new battery files and math allowlist addition together. Restore the old body before removing the portable function. Before-l resource_workspace.go SHA256 36EC2A229FF267DC5BB27F1814293500BB61DF86D66A9B239C2CDFA7F45400C7; after-l BEC72A88A54181B061F11EE6DBE071AF27674E4A7404B8A6EDB08EAE27DD4A12. Preserve M21j clone, M21k reconciliation and all earlier SnapshotQuery/P0 work. No persistent migration or rollback performed.

Next: map and prepare the actual sole Workspace owner portability boundary, then move it once with injected cached peer, metadata, typed phone, audio/scale and extension ports. UI HTTP/IPC/composition/logging remain adapters; do not create mirrored UI/Core state or exported test-only mutation hooks. Preserve known limitations (callback waits after cancellation and emit under owner mutex) for P4/P6 rather than silently fixing them in extraction. Namespace/registration and P1 acceptance still require explicit evidence.
