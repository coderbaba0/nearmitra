# M21f — Portable metadata query orchestration

2026-12-06. **PASS for source/automated acceptance.** P1 slice, same `develop` HEAD `c2f026bf9148683ca50de7c4137145319ccef250`, preserving P0/M21a–e. No dependency, full application build, media activation, commit or push.

## Actual production path

`list_windows_capabilities -> capabilities.Discover -> resource.QueryWindowsMetadata -> injected audio metadata + configured Ollama metadata providers`.

The existing `capabilities.Discover` API now supplies configuration/provider adapters around portable query rules. It reads AI configuration exactly once, after audio, and invokes the existing bounded local-only Ollama probe. Provider and native implementations remain unchanged. The combined Windows metadata view's production consumer is the MCP tool; the UI test also uses it, while the actual `/api/audio/devices` handler keeps its existing separate discovery projection. No new HTTP route was added.

The query retains audio when runtime metadata is unavailable/unknown, preserves sequential calls and caller context, and records its completion observation time as before. Endpoint presence, capture readiness, active desktop session and permission remain distinct. Enumerated endpoints establish neither a running capture nor permission. This query is an explicit metadata operation, separate from cached SnapshotQuery. It stores no observations, sessions, grants or registry.

## Exact owned files

- New `internal/resource/windows_metadata.go`: existing AudioEndpoint/AudioObservation/UnknownObservation/WindowsView DTOs and two metadata function ports; existing query rules moved without provider/config imports.
- New `internal/resource/windows_metadata_test.go`: call order/count/context, all runtime statuses, cancellation and empty/failure audio distinction.
- `internal/capabilities/windows.go`: legacy aliases and concrete provider/config compatibility adapter.
- `internal/capabilities/windows_test.go`: verify actual adapter reads configuration once after audio and redacts a config failure.
- `internal/resource/extension.go`: package comment updated to include query rules; no extension fields changed.

No native capture/COM/session, IPC, MCP entry point, UI, Android, transport or permission implementation changed in this slice. The domain imports only context, encoding/json and time.

## Evidence

| Check | Result |
| --- | --- |
| Focused metadata/resource/capabilities/UI/MCP tests | PASS, 6 top-level tests / 11 subcases; resource 0.510s, capabilities 1.522s, UI 0.193s, MCP 2.459s |
| `go test -p 1 -count=1 ./...` | PASS, exit 0 / 58.451s; complete current Go regression and actual stdio initialize/list/call |
| All four exact MCP input/output schemas | PASS unchanged against pre-extraction fixture SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Full Windows JS | PASS, 34 files / 327 tests, no failures/skips, 2.293s |
| Flutter | Latest unchanged Dart regression 136 PASS / 12.861s at M21e; no Dart edit afterward |
| Resource import guard / Linux amd64 test-only compile | PASS, existing offline Go toolchain; no Linux execution |
| `git diff --check` | PASS, exit 0; LF/CRLF notices only |
| Preservation | PASS, 10 hashes: accepted R01 source/test, original master/audit/ADRs/start/plan and R01/R02 reports unchanged; module/pub dependency files unchanged; nothing staged |
| Hardware media, real inference, deployed app/full application build | NOT RUN |

Exact focused command: `go test -count=1 ./internal/resource ./internal/capabilities ./internal/ui ./cmd/nearmitra-mcp -run '^(TestMetadataQuery|TestWindowsMetadata|TestWindowsView|TestSharedView|TestMCPStdioInitializeListAndCall)' -v`. Live activation opt-ins were disabled. Existing MCP smoke still enumerates actual endpoint metadata only and uses fake Ollama; it does not capture audio. Native enumeration is synchronous and only checks cancellation before entering COM; forwarding context does not prove interruptible native completion. Provider I/O bounds remain the existing implementations' responsibility.

Review checked the actual adapter diff, exact fields/schema, one call/config snapshot, unchanged order and redacted reasons. No new retry, implicit provider lookup, generation, permission or queue. Temporary artifacts were removed with verified parent/reparse checks after all processes finished: 10 workspace artifacts (25,568,433 bytes) and 8 named worker test profiles (38,581,559 bytes). Existing user builds and installed caches were retained.

## Rollback and precise next boundary

Reverse only the new query/metadata DTO aliases/compatibility adapter and focused tests as a unit; keep M21a–e portable saved graph, provider port, copies, receipt semantics and all P0 work. No durable or public wire migration. No rollback applied.

P1/P7 are **not complete**. MCP still imports UI for DiscoverWindowsAudio; runtime/Workspace lifecycle remains outside the portable package. Next inspect/extract a Windows WASAPI metadata provider without duplicating shared COM code: enumeration uses the same COM/thread/device primitives as native capture and opt-in default-output tests. Move shared primitives once with narrow UI compatibility wrappers, preserve one enumeration per request and exact responses, then wire MCP to that provider. Do not move capture guards/PCM/detector/session ownership in the same slice or start new UI/SDK work. Exact namespace lookup/typed error work still needs a real selecting consumer, not an unused registry.
