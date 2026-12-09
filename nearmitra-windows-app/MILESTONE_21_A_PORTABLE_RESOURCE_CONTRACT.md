# M21a — Portable saved-extension contract

2026-12-06. P1 first slice, **PASS for source and automated compatibility**. Baseline remains `develop` at `c2f026bf9148683ca50de7c4137145319ccef250`, with preserved R01/R02/20.3/20.4 working changes. No full application build, dependency, commit, push or physical-resource use.

## Scope and actual path

Before extraction, saved extension DTOs lived in the concrete extension runtime. Workspace and Agent consequently imported that runtime to describe saved data. Handwritten golden JSON was added and executed against that implementation first.

`internal/resource` now owns only the existing portable `Capability`, `DeviceIdentity`, `Route`, `JobStatus`, `Observation`, `CapabilityView` and cached-only `SnapshotQuery` contract. Existing `extensions` names are aliases. JSON fields, numeric-zero serialization, structured-job omission of a numeric value, source timestamps, provenance and permission text remain unchanged.

Production path: `HTTPServer.resourceWorkspace -> resourceWorkspace.extensions (resource.SnapshotQuery) -> existing extensions.Manager.Capabilities -> existing ExternalManager.Capabilities`. The same managers still own mutable observations, grant checks, epochs, provider calls and persistence. Workspace/IPC/MCP and Agent consume the detached saved projection. No second registry, cache, session owner, permission decision or provider activation was introduced. Discovery, readiness and permission remain separate fields, with their existing limitations.

## Owned source files

- New `internal/resource/extension.go`, `extension_test.go`: standard-library-only actual shared contract, zero/job serialization and runtime-import guard.
- New `internal/extensions/snapshot_contract_test.go`: pre-extraction inline golden fixtures, copy isolation, disabled/unpaired/replaced omission, failed-read history and cached-query side effects; small baseline benchmark.
- New `internal/agentconnections/snapshot_contract_test.go`: selected saved-context JSON, numeric zero, job, stale omission and copy isolation.
- `internal/extensions/contract.go`, `adapter.go`: aliases instead of duplicate DTO/marshal definitions.
- `internal/capabilities/resource_workspace.go`, `internal/agentconnections/context.go`: portable data imports.
- `internal/ui/resource_workspace.go`: inject the existing manager through the cached-only query interface.
- `internal/ui/extensions_test.go`: inject that manager in the existing fixture.

No other production file belongs to M21a. Continuity files record the cumulative work; earlier security files and maintainer documents are preserved.

## Acceptance evidence

| Check | Result |
| --- | --- |
| Pre-extraction `go test -count=1 ./internal/extensions ./internal/agentconnections -run '^TestSnapshotContract' -v` | PASS; extension 1.382s, Agent 0.716s |
| Same goldens after extraction, existing typed Agent and actual stdio MCP smoke | PASS; extension 1.304s, Agent 0.809s, MCP 2.081s |
| `go test ./internal/resource` | PASS, 0.542s |
| `go list -f '{{.ImportPath}}: {{.Imports}}' ./internal/resource` | PASS: only `encoding/json` and `time` production imports |
| `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c ... ./internal/resource` | PASS, exit 0; portable test-only cross-compile, no Linux execution or application build |
| `go test -p 1 -count=1 ./...` | PASS, exit 0, 60.819s; includes existing four-tool stdio MCP smoke |
| Full Windows JavaScript regression | PASS, 33 files / 312 tests, zero failures/skips, 2.314s |
| Flutter | Previous P0 gate 136 PASS / 20.308s; not rerun for this Go-only sub-slice |
| `git diff --check` | PASS |
| Full-vet / race | Existing audit debts remain: six native warnings FAIL; compiler/race environment BLOCKED |
| Linux runtime, physical/deployed app and full application build | NOT RUN |

All Go tests use isolated settings and existing offline tooling. The test-only Linux artifact is disposable. Golden fixtures use a fixed future timestamp to characterize cached projection, not to claim providers accept future data. Repeated snapshots cause zero provider calls; no endpoint, pin, token or pairing secret reaches saved capability/Agent data.

Baseline on Windows amd64, Intel i5-12400F: `go test ./internal/extensions -run '^$' -bench '^BenchmarkSnapshotContractCapabilities$' -benchtime=100x -benchmem` measured **57,405 ns/op, 8,581 B/op, 33 allocs/op** for a detached two-capability saved projection. This is neither provider latency nor a capacity claim.

## Review, residuals and rollback

Independent source review found matching fields/marshaling and one authoritative state owner. Existing JSON-based snapshot copying and source-clock freshness remain unchanged. R10 is partially reduced; R13/R16 and broader UI/native/MCP coupling remain open. This is not a complete independent Resource Kernel or the whole P1 exit gate. Native capture/provider interfaces, resource namespace and receipt-time semantics require subsequent slices. New UI remains behind P7; public SDKs remain last.

Rollback only M21a aliases/imports/Workspace injection and its new contract/golden files together, after checking subsequent consumers. Preserve all P0 edits in mixed files and all maintainer documents. There is no durable schema, settings, permission or wire migration. Never reset the repository or restore a mixed file wholesale. No rollback was applied.
