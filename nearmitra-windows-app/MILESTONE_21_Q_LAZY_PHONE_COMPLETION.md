# M21q — Lazy typed phone reply completion

2026-12-06. **PASS for source/functional acceptance**. P1/P7 remain incomplete. develop HEAD c2f026bf9148683ca50de7c4137145319ccef250 unchanged; prior work preserved. No dependencies, staging, commit, full app build or physical resources.

The real phone provider now returns internal `resource.PhoneBatteryCompletion`. The existing goroutine performs one telemetry read, and the UI adapter captures its raw reply/error in a completion closure. The owner receives only a context-to-typed-facts function; it samples completion time, checks deadline/current route-session association, then invokes it at most once with the current check context. Raw batteryReply and unchanged error/map interpretation live in `ui/workspace_phone.go`, outside the future portable owner. Decoding performs no network I/O and never enters DTOs, saved observations or permissions.

The channel distinguishes a received nil completion from a local result by pointer-to-completion, preserving two-event draining and finalization. Nil on an associated route gives the existing generic failed outcome; unreachable peers send a nil event without reading a provider and classify disconnected. Deadline, epoch changes and cancellation skip interpretation. A result from an old selection is discarded even after reselecting the same route/session. Existing cap4 updates, callback waits, busy/epoch/cancel rules, second deadline check in the codec, timestamps, history retention and emit-under-lock are unchanged. Uncooperative providers remain a P4/P6 limitation.

Owned paths: new `internal/resource/phone_snapshot.go`, `internal/ui/workspace_phone.go`, `workspace_phone_port_test.go`, `workspace_phone_completion_test.go`; `resource_workspace.go` phone field/channel/apply/composition and relocation of raw type/codec; binding-only fixture changes in `resource_workspace_test.go`, `workspace_copy_test.go`, `workspace_ollama_port_test.go`, `workspace_battery_test.go`. Previous assertions retained. New baseline file changes only its two binding helpers after integration. Continuity files include DEV-021.

| Check | Evidence |
| --- | --- |
| Original raw phone path before wiring | PASS, UI0.282s, all Workspace tests; 5 new tests/7 table cases. No transient baseline compilation failure occurred. Original test SHA1735F4275D910F09EFB59D2E5E0A158AAEE0C00A53F3D89C9C3B5CA4F25512A9 |
| After wiring, affected Resource/Workspace/My AI/scale/extension tests | PASS, resource2.324s/UI1.062s; assertion-preserving binding edits |
| Explicit completion tests | PASS, UI0.177s; provider return before decode; same current context; no decode on deadline/disconnect; cache does not reinterpret; nil reply drains and retains stale success |
| Lazy/async evidence | Deadline/disconnect Timeout callback0; associated error1; cancelled/reselected late error and valid reading discarded, busy/cache add0 reads, old history/final lifecycle preserved |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0 / **58.899s**, isolated profile/offline installed toolchain |
| Full Windows JavaScript | **327 PASS**, 34 files, zero failures/skips, **2.584s** |
| Resource vet/import guard/Linux amd64 test-only compile | PASS; no Linux execution or full app build |
| HTTP/Workspace/four MCP schemas | PASS unchanged; golden SHAB598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Independent source review | PASS: lazy order/context, nil event handling, codec equivalence, unchanged owner/permission/state contracts |
| Preservation/diff | Ten R01/maintainer hashes, dependency files/index unchanged; git diff --check/new-file whitespace PASS |
| Flutter | Latest unchanged Dart gate136 PASS at M21e, not rerun in this Windows-only slice |
| Full vet/race | Six known native warnings FAIL / recorded compiler environment BLOCKED; not waived |
| Full app builds / real phone / deployed behavior | NOT RUN |

Focused commands: `go test -count=1 ./internal/resource ./internal/ui -run '^TestWorkspace|^TestPortableResourceContract|^TestResourceScale|^TestMyAI|^TestExtensionRoutesAndSharedWorkspaceProjection'`; `go test -count=1 ./internal/ui -run '^TestWorkspacePhone'`. Full suite commands follow M21j; live opt-ins off. Existing MCP smoke compiles a temporary console protocol executable and enumerates audio endpoint metadata only, without capture or a real Ollama model.

Rollback the typed phone/channel/apply/composition unit, moved raw codec/type, four fixture bindings and four new files together; restore old raw reply channel before removing the completion type. Preserve all M21a–p and P0 hunks. Before-q resource_workspace.go SHAF7B3C8A40AC7FEBB61286740BAE4655451B30DFED979959FD627F24A9FB0FDB2; after-q C090EC80D23F337BBB3EA74A70D766A1C0DE4D39D9CC1936BF36B9E9E8716A9A. No durable migration/rollback performed.

Next: move the existing sole Workspace owner into resource with explicit portable ports. Keep UI projection/phone codec/config/scale/HTTP/IPC/logging as adapters, remove mirrored UI state, and relocate private-state tests with their owner. Preserve original assertions across a documented test split rather than exposing test-only mutation setters. Source compatibility/full schema gates precede any P1 completion claim.
