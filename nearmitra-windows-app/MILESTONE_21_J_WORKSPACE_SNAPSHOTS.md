# M21j — Detached typed Workspace snapshots

2026-12-06. **PASS for source/functional acceptance**. P1 remains in progress. Same develop HEAD `c2f026bf9148683ca50de7c4137145319ccef250`; no staging, commit, dependency, full application build or resource activation.

The real `resourceWorkspace.viewLocked → cloneWorkspace` path now delegates to `resource.CloneWorkspace`. It replaces an unchecked JSON encode/decode under the existing owner mutex. No second cache, mutable owner, registry, permission decision, provider request or background work is introduced. Snapshot, HTTP, desktop IPC, Agent and MCP consumers keep their existing contracts.

Owned files: new `internal/resource/workspace_copy.go`, `workspace_copy_test.go`, and `internal/ui/workspace_copy_test.go`; only the body of `cloneWorkspace` in `internal/ui/resource_workspace.go`. Continuity updates: this report, DEVELOPMENT_STATUS.md, DEVELOPMENT_DECISIONS.md (DEV-014), DEVELOPMENT_RISK_REGISTER.md. The other existing changes in resource_workspace.go belong to M21a and must be preserved.

The typed copy detaches peer, battery/scale success and attempt timestamps, audio session/transition, workflow and its nested battery, capability slice, observations and job payloads. Each occurrence is copied independently even when input pointers are shared. Present numeric zero stays present, structured job observations carry no invented numeric value, empty optional capability slices become nil, and nonnil zero-valued pointers remain present. Timestamp instants are retained and monotonic data is stripped; location pointer identity is not promised. uint64 identities/revisions are not narrowed.

Compatibility is for valid saved data. Invalid internal NaN/Inf or out-of-range timestamps remain invalid and cause later serialization to fail, rather than the old copier silently returning an entirely zero Workspace after ignoring Marshal errors. Existing encoders still own their error response behavior, including existing callers that ignore Encode failures; this slice adds no new error contract. Invalid UTF-8 strings or non-RFC3339 timestamp offsets are not claimed to retain the legacy roundtrip's normalization. Provider/ingress validation is unchanged.

| Check | Evidence |
| --- | --- |
| Before integration: actual `TestWorkspaceCopy*` | PASS against old JSON copier, UI 0.215s; 4 tests including 19 mutation subtests, cached snapshot traps, full graph/optional JSON/time semantics |
| After integration: same unchanged characterization file | PASS, UI 0.145s; SHA256 9C99E03CEF09531782488066A7D9FB0471A334C48130826398E4F6419797C9B9 |
| Portable focused tests | PASS, resource 0.524s; valid legacy JSON, max uint64, independent branches, zero/absent data and invalid internal values |
| `go test -p 1 -count=1 ./...` | **PASS**, exit 0, 63.094s, isolated settings, offline existing toolchain |
| Full Windows JavaScript | **327 PASS**, 34 files, zero failures/skips, 2.382s |
| `go vet ./internal/resource` | PASS; full native vet retains six known unsafe-pointer warnings, race environment BLOCKED |
| Linux amd64 Resource test-only compile | PASS; not executed on Linux, no full application build |
| HTTP/Workspace goldens and all four MCP schemas | PASS in full suite; exact MCP golden SHA B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E unchanged |
| Source review | PASS, all mutable DTO fields detached; authoritative locks, selection, epochs, cancellation, freshness and provider callbacks unchanged |
| Preservation | Ten R01/maintainer input hashes unchanged; dependency files and Git index unchanged |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e; no Dart changes in this slice, not rerun here |
| `git diff --check` | PASS; new files also checked for whitespace |
| Full app builds / physical devices / deployed behavior | NOT RUN |

Commands: `go test -count=1 ./internal/resource ./internal/ui -run 'TestCloneWorkspace|TestWorkspaceCopy' -bench '^BenchmarkWorkspaceCopy$' -benchtime=100x -benchmem`; full Go command above; `node --test --test-reporter=tap` over all 34 existing `*.test.cjs` files; `go vet ./internal/resource`; `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c ./internal/resource` to a temporary test artifact. Hardware opt-ins remained off. The existing MCP smoke compiles a temporary protocol test executable and enumerates Windows endpoint metadata, without activating capture; fake Ollama only.

Actual same-fixture 100-iteration benchmark on i5-12400F/windows/amd64: before **64,513 ns/op, 14,892 B/op, 44 allocs/op**; after **1,620 ns/op, 2,480 B/op, 18 allocs/op**. This is a small cached-copy observation, not throughput, indexed lookup or capacity evidence.

Rollback as one unit: restore only cloneWorkspace's four original JSON-copy statements, then remove the three new copy implementation/test files. Preserve all prior import/SnapshotQuery/composition hunks and M21a–i/P0 work. Before-j resource_workspace.go SHA256 was 0A93C8E07E40D79C7531E0EA1777AF7450EE12E02369B1B470885B11DD51C167. No durable data migration exists and no rollback was applied.

R10/R14 remain partially addressed, not closed. Workspace orchestration/selection and runtime remain UI-owned. Next slice: characterize the existing selection reconciliation decisions, then extract only their pure effects while the existing UI owner applies them under its unchanged mutex/epoch/cancellation lifecycle. No new authentication or global namespace claim.
