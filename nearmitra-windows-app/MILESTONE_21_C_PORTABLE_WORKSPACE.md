# M21c — Portable saved Workspace data graph

2026-12-06. P1 incremental extraction. **PASS for source/automated compatibility.** Same `develop` HEAD `c2f026bf9148683ca50de7c4137145319ccef250` and cumulative preserved P0/M21a/b work. No new production dependency, UI, application build, hardware activation, commit or push.

## Why and actual consumer

Workspace's saved DTOs previously referred directly to concrete AI and Windows IPC packages. Importing the saved aggregate consequently pulled those implementations into otherwise portable consumers. Moving just extension values did not remove that dependency.

`internal/resource` now defines the complete existing saved graph: audio signal/session/snapshot, local Ollama metadata observation, selected peer/battery/check/Workspace and scale data. The old `ai`, `audioipc` and `capabilities` names/constants are aliases. Existing HTTP handlers, same-user IPC, four MCP tools and Agent consume exactly the same types, without conversion or a second cache.

Execution and authority are unchanged: `audioipc.State` still owns session tokens and cleanup, `ai.DiscoverLocalOllama` still owns the bounded metadata probe, the existing Workspace and scale managers own reads/selection/epochs, and `capabilities.Discover` remains the compatibility coordinator. This is portable data, not a completed independent headless runtime. Presence, readiness, active capture, last success/latest attempt and permissions keep their existing distinct fields. Metadata availability proves neither inference nor GPU execution; route/claimed identity is not authentication.

## Exact changed files

- New `internal/resource/audio.go`, `ollama.go`, `scale.go`, `workspace.go`: data and stable constants only.
- `internal/ai/ollama_capability.go`: import, operation constant alias and observation type alias only; no probe behavior change.
- `internal/audioipc/state.go`: type/constant aliases only; all state methods unchanged.
- `internal/capabilities/resource_workspace.go`, `scale.go`: old public source names alias the portable graph. Preserve the preceding M21a extraction when reversing this mixed file.
- New `internal/resource/workspace_test.go`, `internal/capabilities/saved_alias_test.go`: portable consumer and direct legacy/nested assignment.
- New `internal/capabilities/saved_contract_test.go`: handwritten full legacy JSON, missing/pending states, numeric zero/stale prior success/latest failure and active/quiet/unknown/inactive audio.
- `cmd/nearmitra-mcp/main_test.go` and new `testdata/tools-list-schema.v1.json`: compare every actual stdio tool input/output schema against a pre-extraction golden. No test update flag or automatic golden rewrite.

No production UI, MCP entry point, stream, pipe, capture, detector or provider implementation was changed by M21c.

## Acceptance evidence

Before production extraction, `go test -count=1 ./internal/capabilities ./cmd/nearmitra-mcp -run '^(TestSavedWorkspace|TestMCPStdioInitializeListAndCall)' -v` passed (capabilities 3.204s; MCP 8.421s). The 27,933-byte four-tool schema golden SHA256 is **B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E**, unchanged after extraction. It includes required/nullable/optional fields, zero annotation, job shape and file-declaration provenance.

| Check | Result |
| --- | --- |
| Post-extraction focused portable/Workspace/alias/Ollama/Agent/audio/MCP tests | PASS; resource 0.537s, capabilities 1.527s, AI 4.580s, Agent 0.812s, mocked audio/UI 0.246s, MCP 2.047s |
| Focused audioipc regex | No matching tests; not claimed as executed coverage. Full suite required below |
| Unchanged handwritten Workspace JSON and full four-tool schemas | PASS, including actual initialize/tools-list/tools-call over stdio |
| `go list -f '{{.ImportPath}}: {{.Imports}}' ./internal/resource` | PASS; only encoding/json and time |
| `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test -c -o ../build/m21c-resource-linux.test ./internal/resource` | PASS, exit 0; test compile only, no Linux execution |
| Full `go test -p 1 -count=1 ./...` | PASS, exit 0 / 51.291s; includes IPC lifecycle, M19 adapters, P0 containment, UI, replay and actual MCP stdio/schema regression |
| Full Windows JavaScript | PASS, 33 files / 312 tests, zero failures/skips, 2.305s |
| Flutter | Preserved unchanged Dart source/test hashes; latest 136 PASS / 40.022s from M21b gate |
| `git diff --check` | PASS |
| Live Ollama, actual capture/device interoperability, deployed builds, full application builds | NOT RUN |

Initial schema capture used a PowerShell harness with an EOF/encoding/API problem; a bounded UTF-8 Node stdio capture succeeded. That temporary harness is not a new shipped client or dependency. The first M21b whole-suite attempt encountered the fixture before capture completed; its stable rerun passed. Fixtures use test-only settings and fake metadata, no private content.

Independent source review confirmed matching field order/types/tags/constants and unchanged runtime methods. Existing native full-vet/race debt remains recorded, not waived.

## Rollback and remaining work

Restore only these DTO definitions into their former packages and remove the corresponding aliases/new portable graph as a unit. Keep M21a extension contracts, M21b copies, all security hunks and maintainer documents. M21c changes no durable settings/schema and requires no user-data rollback. Never reset the worktree or restore whole mixed files blindly.

Before-M21c SHA256: ai/ollama_capability.go `EAD9A4D74D7A47197142E8D5BCD6F6467BA10A1B567CB9B7EAEFC87AC3A5DBB4`; audioipc/state.go `60725DAA9162052D17516090BCFD8865E18F5948DBB082D91C23CC32BB0C481B`; capabilities/resource_workspace.go `A3A331BFBC9D3475EB7CAA85C456D33CBCC7D3F8CFAAD2CD2D631FC9AB847E4F`; capabilities/scale.go `D9D69C183E6E8B867A7D5DBCF38AD74E84D41866503095F4091EA8DA18AA3142`. These identify the preceding dirty checkpoint, not HEAD file contents. No rollback applied.

R10 is partially reduced. The actual existing read-only adapter provider port is a suitable next extraction. Do not invent a cached lookup service without a caller, substitute readiness for grants, claim P1/P7 complete, or start new UI/SDK work. R16 receipt/source-clock behavior remains a coordinated follow-up; public source timestamps and browser expiry are unchanged here.
