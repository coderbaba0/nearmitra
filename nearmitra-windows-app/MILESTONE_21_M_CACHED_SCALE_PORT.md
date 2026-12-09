# M21m — Cached scale port with one composition owner

2026-12-06. **PASS for source/functional acceptance**. P1/P7 remain incomplete. Same develop HEAD c2f026bf9148683ca50de7c4137145319ccef250; prior work/maintainer files preserved. No dependencies, staging, commit, app builds or real resources.

Workspace now receives a required private `scaleSnapshot` callback, like its existing audio callback. It does not construct or retain a concrete workspaceScale. `HTTPServer.resourceScale()` owns the existing scale behind one sync.Once. Both the lazy Workspace callback and the existing `/api/resources/scale/read` handler use that same instance. Factory construction stores existing callbacks only and performs no config lookup or gateway request. The explicit action no longer acquires Workspace.mu or initializes unrelated phone/Ollama/extension composition.

There is no new fallback resource, cache, route or read operation. `workspaceScale.read`, snapshot, configuration/revision, receipt/freshness, busy/timeout and gateway validation code are unchanged. A cached snapshot never calls the read provider. Existing action guards, HTTP status and response JSON are unchanged. No tare/control request was introduced. Lock order stays Workspace→scale for snapshots; explicit read uses scale only, with no reverse dependency. This is composition separation, not a cancellation or security-policy redesign.

Owned production hunks: `internal/ui/resource_workspace.go` field/init/view/production callback; `resource_scale.go` accessor; `server.go` two composition fields; `resource_workspace_handlers.go` scale accessor hunk only. Test changes: new `resource_scale_port_test.go`; binding-only edits in `resource_workspace_test.go`, `resource_scale_test.go`, `workspace_copy_test.go`, `workspace_battery_test.go`. All existing behavior assertions are retained; new test changes only its ownership-lookup helper between baseline and integration. Selection-only fixtures never publish snapshots and need no scale callback. This report/continuity files include DEV-017.

| Check | Evidence |
| --- | --- |
| Before-extraction production scale characterization and existing scale suite | PASS, UI 0.266s; original factory/handler; baseline new-test SHA256 86EF383932E8B094F27FD437344F0AD583D7F883A3E52D5561848E0DC3C28CE2 |
| After wiring: same assertions, all Workspace/scale/extension integration | PASS, UI 0.515s; ownership helper updated, final new-test SHA256 431ABDCF8EC8DB2F2C03586E0E9C790549CB669A021FC432334DF6B85F6F6C16 |
| Actual production factory | 32 concurrent lookups return one scale owner; subsequent lookup retains it |
| Local HTTP fixture | Factory, snapshots and denied actions: **0 requests**. Explicit read: **1 GET**, zero kg saved. Repeated snapshots: **0 additional requests**. Failure after success: **1 additional GET**, prior zero/receipt retained stale, latest gateway_failure. **0 tare/control requests** |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0 / **55.674s**, isolated settings/offline installed toolchain |
| All Windows JavaScript | **327 PASS**, 34 files, no failures/skips, **2.655s** |
| Exact HTTP/Workspace/four MCP contracts | PASS in full suite; MCP schema SHA B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E unchanged |
| Source review | PASS, one owner, lazy construction, required callback audit, lock direction, unchanged provider/response/guard behavior |
| Resource portability/vet | Unchanged portable package tests/import guard pass in full suite; prior M21l vet/Linux test-only compile PASS, not redundantly recompiled here |
| Preservation/diff | Ten R01/maintainer hashes unchanged; dependencies/index unchanged; git diff --check and owned-new-file whitespace PASS |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e; not rerun in this Windows-only slice |
| Full vet / race | Known six native warnings FAIL / recorded compiler environment BLOCKED; no waiver or race-free claim |
| Full app build / physical scale accuracy / deployed behavior | NOT RUN |

Focused command: `go test -count=1 ./internal/ui -run '^Test(ResourceScale|Workspace|ExtensionRoutesAndSharedWorkspaceProjection)'`. Full Go/JS commands follow M21j; live activation opt-ins remain off. Existing MCP protocol smoke test compiles a temporary console executable and enumerates endpoint metadata, without capture or a real Ollama model.

Rollback only these composition/fixture bindings together: restore Workspace's scale pointer and init, old snapshot call and explicit handler lookup; remove the accessor/server fields; reverse the four fixture bindings and remove the new composition test. Preserve all M21a–l and P0 hunks in mixed files. No data migration or rollback performed. Before-m SHA256: resource_workspace.go BEC72A88A54181B061F11EE6DBE071AF27674E4A7404B8A6EDB08EAE27DD4A12; resource_scale.go E294683E9F2C18631886EE32154735736A2A57BA3450C52D8AF425648E75CB20; handlers 7403329D087417855A932F4EDF2312677EE4D3030178B49B9C879029A22B9E65; server AF312252882F104848DA17C75502B5AE40ACE2583E9DFBD31A99807CF46E4D54. After-m resource_workspace.go 99B5FCCCF657FF45203F9B6403A80F6B63571763CB6F9097E01077B6C0C98F13.

Next boundary: project cached peer models and bind configured Ollama metadata at UI composition while preserving ordered matching and config-read timing, then move the sole actual Workspace owner. Typed phone completion must stay lazy after deadline/association checks. Fixed composition namespace characterization can use existing fixtures without inventing a mutable registry; generalized registration/multi-instance support is unimplemented and must not be claimed.
