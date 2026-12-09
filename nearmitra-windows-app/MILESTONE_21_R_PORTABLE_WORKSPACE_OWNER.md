# M21r — Sole portable Workspace owner

2026-12-06. **PASS for source/functional acceptance**. develop HEAD c2f026bf9148683ca50de7c4137145319ccef250 unchanged. No staging, commit, dependency, full app build or physical-resource activation.

`internal/resource.Workspace` now owns the actual selection, battery/Ollama/workflow state, mutex, epochs, check identity, busy flag and cancellation exactly once. HTTPServer stores `*resource.Workspace` directly. Constructor-injected WorkspacePorts provide cached peers, lazy typed phone completion, configured local metadata, saved audio/scale, optional extension query and result emission. Constructor calls none of them. Public Snapshot/SelectPeer/Check/PeersSnapshot replace the old UI-owned methods; ErrWorkspaceBusy keeps the exact text and HTTP409 mapping.

The real path is HTTP/desktop IPC → the same Core Workspace → injected existing adapters. UI retains raw peer projection, phone transport/error codec, My AI config/provider binding, scale owner, HTTP, same-user IPC and Activity Logs composition. Its actually-used workspacePorts builder holds those bindings. No state mirror, registry, service, owner mutation API or exported test setter was added. CompleteWorkspaceBattery factors the real old admission/decoding transition for reuse by both owner and raw adapter tests; it executes no read.

Source equivalence review compared the frozen Q baseline: all private fields, two factories, init/refresh/select/clone/view/snapshot/check/runCheck blocks match after package/type/public-name normalization; both raw peer projection functions are byte-equivalent; completion factoring preserves old deadline/association/decoding/outcome order. Cached batch acquisition remains before locking, same-selection scans replay one batch, cap4 updates drain two results, nil completion remains an event, wait remains90s, cancellation and deadline differ as before, invalidation stays sticky and missing-peer asymmetries remain. Emission still occurs under lock with the old shallow value semantics. Noncooperative callback cancellation, centralized policy/session ownership and root/headless lifecycle remain P4/P6 work.

Production changes: new `internal/resource/workspace_runtime.go`; reviewed stdlib errors/sync additions in `resource/extension_test.go` import guard; UI `resource_workspace.go` projection/composition only, `server.go` owner pointer/import, `resource_workspace_handlers.go` API/sentinel substitutions, `launcher.go` IPC Snapshot call. Resource imports only approved standard library. No wire, permission, settings, native capture, MCP or external adapter contract changed.

Test relocation is explicit rather than removal of assertions:

| Frozen UI source tests | Current assertion owner |
| --- | --- |
| resource_workspace_test first6 workflow tests | resource/workspace_owner_workflow_test.go; independence/history/stale/route/legacy/late selection/duplicate/disconnect/cancel/deadline |
| workspace_selection_test all3 | resource/workspace_owner_selection_test.go; all26 cases and sequential epoch/cancel/missing/offline effects; UI retains raw claim/scope projection tests |
| workspace_copy_test four tests+benchmark | resource/workspace_owner_copy_test.go; 17 pointer positions,19 mutation cases, JSON/time/zero/nil/structured absence, cached0providers; UI adds actual public snapshot publication isolation |
| workspace_peer_port_test first4 | resource/workspace_owner_peer_test.go; lock/order/first match/replay/frozen copies; UI retains lazy raw projection, HTTP[]/100 cap/capture count/nil discovery |
| workspace_phone_port_test five owner scenarios | resource/workspace_owner_phone_test.go; typed completion counters retain admission/history/epoch/cancel/reselection/busy/cache/drain assertions; raw error Timeout coverage remains UI |
| workspace_phone_completion currentctx+nil lifecycle | resource/workspace_owner_completion_test.go; UI keeps real provider-return-before-decode/currentctx codec tests |
| workspace_battery raw40 classification+5 failure sequences | Remain UI through the actual raw codec and shared Core transition; owner-only stored stale/invalidation/support/readiness/selected/workflow/epoch/checkID/busy/Ollama/view invariants additionally retained in resource/workspace_owner_battery_test.go's12 cases |
| Constructor/typed fixtures | resource/workspace_owner_fixture_test.go; all7 ports0calls, no restored/current session; pure portable test-owned sources |
| HTTP, scale, extension, My AI production ports | Remain UI, constructor/public API and test-owned input closures; no mirrored runtime state/setters |

Eight new workspace_owner_*_test.go files contain26 tests (24 relocated and constructor/owner invariant coverage). Existing pure resource tests are retained. UI files modified for this split: resource_workspace_test, workspace_selection_test, workspace_copy_test, workspace_peer_port_test, workspace_battery_test, workspace_phone_port_test, workspace_phone_completion_test, workspace_ollama_port_test, resource_scale_test, resource_scale_port_test, extensions_test. Changes to seeded state fixtures are necessary because private authority moved packages; no exported mutation hooks were introduced.

The three Ollama checks now exercise the production workspacePorts builder + Core constructor with only phone/peers overridden before construction and Once preseeded. They do not exercise the Once initializer itself; actual scale/nil-discovery tests still cover that initializer. Their original model/time/settings/permissions/request-count assertions are retained. This distinction supersedes the historical factory description in earlier reports for this new test wiring.

| Check | Result |
| --- | --- |
| Frozen Q pre-move full gate | Go PASS58.899s, JS327 PASS; exact source/test hashes recorded below/in Q report |
| Relocated Resource focused tests+benchmark100x | PASS1.063s; 1,368ns/op,2480B/op,18allocs/op, small fixture only |
| UI adapter/HTTP/My AI/scale/extension focused tests | PASS0.595s |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0 / **55.990s**, offline installed Go1.27/windows-amd64 and isolated profile |
| Full Windows JavaScript | **327 PASS**, 34 files, no failures/skips, **2.789s** |
| `flutter test --no-pub --reporter expanded` | **136 PASS**, exit0 / **21.586s**, accepted R01 negatives retained |
| `go vet ./internal/resource ./internal/extensions` | PASS |
| Full `go vet ./...` | **FAIL**, exactly6 pre-existing native unsafe.Pointer warnings: windowsaudio/native_windows.go55; ui/explorer.go78/113; ui/loopback.go191/196/250 |
| `go test -race ./internal/resource` | **BLOCKED**, installed environment CGO_ENABLED=0; command exits2 requiring CGO. No compiler installed or gate waived |
| Resource import guard/Linux amd64 test-only compile | PASS; all portable tests compile, no Linux execution/full app build |
| HTTP/Workspace/IPC/four MCP contracts | PASS in full suite; exact golden SHA B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E unchanged |
| Review/preservation/diff | PASS mechanical production comparison and independent UI/test split review; ten R01/maintainer hashes, dependencies/index unchanged; git diff --check and22 owned-new-file whitespace checks PASS |
| Full application/release builds / deployed / real hardware/inference | NOT RUN |

MCP smoke compiles a temporary protocol executable and enumerates real Windows endpoint metadata, without capture; fake Ollama only. No live phone, camera/mic, scale or other physical activation. Existing camera-positive failures and other historical unverified hardware claims remain visible.

Rollback the owner move, UI composition/API substitutions and test split together. Fourteen frozen pre-R UI files are retained as a bounded local rollback checkpoint in repository-root `build/m21r-baseline/` (194,257bytes, outside the Windows module, no user data). Verify current files still contain only this slice's subsequent edits before using any whole-file baseline; otherwise reverse only owned hunks. Remove the new runtime/eight owner test files and errors/sync allowlist additions only after restoring the UI owner. Preserve A–Q/P0 in all mixed files. Before-R UI owner SHA C090EC80D23F337BBB3EA74A70D766A1C0DE4D39D9CC1936BF36B9E9E8716A9A; after-R UI composition SHA210D71596F60763C11A5F30B904FE558A472826010AE942D2298F3CBCF6B58F1; runtime SHA3ED2AFCA50E05A0005346F43EFD0D4CF5668BD0420731DE1C7629316DEAFA7A3. No durable data migration or rollback performed; no repository-wide restore/reset authorized.
