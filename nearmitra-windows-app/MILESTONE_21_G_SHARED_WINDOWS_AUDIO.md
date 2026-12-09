# M21g — Shared Windows audio metadata provider

2026-12-06. **PASS for functional/source compatibility**. Full vet retains six baseline unsafe-pointer warnings (**FAIL**, not waived); race environment remains **BLOCKED**. Same `develop` HEAD `c2f026bf9148683ca50de7c4137145319ccef250`. No dependency, full application build, media activation, commit or push.

## Result and production paths

MCP no longer imports UI, directly or transitively. Existing path: `list_windows_capabilities -> capabilities.Discover -> resource.QueryWindowsMetadata -> windowsaudio.Observe -> Enumerate -> WithCOM -> ListRenderDevices`. Ollama and all four stdio tools remain unchanged.

Existing HTTP path: `handleAudioDevices -> discoverSystemAudio -> windowsaudio.Discover(enumerateSystemAudioEndpoints) -> LegacyDevices`. Injection defaults to the same `windowsaudio.Enumerate`. One request enumerates once and reuses its result. Endpoint IDs/names/default metadata, observation time, presence/unknown capture readiness, distinct empty/failure states, empty arrays, exact HTTP body/status/headers and sanitized MCP errors are preserved.

COM/thread/device helpers moved once. UI retains narrow aliases/forwarders, not a duplicate native enumerator. DLL/procs remain private; CreateCOM/Free are internal platform primitives. No IAudioClient activation occurs in discovery. Native capture, PCM, guards, resolved session identity, cleanup, detector, workflow and IPC state remain in their existing owners.

## Owned files

- New `internal/windowsaudio/native_windows.go`, `discovery_windows.go`, `discovery_windows_test.go`.
- `internal/ui/loopback.go`: shared helper facade, mechanical call/free naming, keyed GUID constants; capture/PCM algorithms unchanged.
- `internal/ui/audio_capability.go`: metadata facade/injection; session lifecycle suffix unchanged.
- `cmd/nearmitra-mcp/main.go`: UI import/callback replaced by windowsaudio.
- `internal/ui/audio_session_test.go`: opt-in policy helper uses CreateCOM/Call and keyed GUIDs; not executed against hardware.
- `internal/extensions/manager.go`, `snapshot_contract_test.go`: four keyed DeviceIdentity/Route literals correcting earlier alias-related vet warnings. Values/goldens unchanged; previous owner/receipt/copy hunks preserved.

Continuity documents also record the maintainer's P8 instruction: analyze the complete NearMitra_AI_Desktop_UI folder for Home/Settings/dynamic components only after P7. That folder remains untouched now.

## Evidence

| Check | Result |
| --- | --- |
| New provider tests | PASS, six tests / five subcases, 1.690s; injected enumeration only |
| Focused existing capture/activity/workflow/HTTP/MCP tests | PASS, UI 0.349s, MCP 2.462s; opt-in live test skipped. capabilities regex matched no tests |
| Actual dependency guard | PASS: MCP includes windowsaudio and excludes internal/ui; provider imports only stdlib/resource |
| Independent review | PASS: ten moved helper/projection bodies equivalent after name/free normalization; CreateCOM arguments manually checked |
| Root source comparison | PASS: PCM/native capture section equivalent after call/free naming; session lifecycle suffix byte-equivalent |
| Full `go test -p 1 -count=1 ./...` | Initial PASS 64.631s; final after all literal corrections **PASS**, exit 0 / **64.342s** |
| Full Windows JS | **327 PASS**, 34 files, zero failures/skips, 2.718s |
| Flutter | Latest unchanged Dart gate **136 PASS**, M21e 12.861s; not rerun for Windows-only extraction |
| `go vet ./...` | **FAIL**, final exit 1 / six baseline unsafe-pointer warnings; all new alias warnings fixed |
| Exact four MCP schemas | PASS unchanged, fixture SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| `git diff --check` | PASS; LF/CRLF notices only |
| Real capture/tone/default change/VB-Audio, deployed/full app build | **NOT RUN** |

Static analysis exposed four new GUID-alias warnings and four preceding resource-alias warnings. All eight now use explicit fields, with unchanged values. Remaining diagnostics: windowsaudio/native_windows.go:55; ui/explorer.go:78,113; ui/loopback.go:191,196,250. One warning moved packages; relocation is not remediation.

Offline installed Go 1.27.0/windows/amd64, isolated settings and disabled live activation flags. Existing MCP smoke compiles a temporary console test executable and enumerates actual endpoint metadata only; no capture/inference or desktop build. `WithCOM` preserves the complete callback thread scope, S_OK/S_FALSE balance, HRESULT/release/free behavior, eRender/eMultimedia/active flags and CLSCTX=1. Cancellation remains pre-entry only, not interruption of native calls.

## Rollback and remaining gates

Reverse this helper/provider/facade/MCP hook unit, returning helpers to UI, with the scoped default-test adaptation. Before hashes are in DEVELOPMENT_STATUS. Keyed literals may safely remain; preserve all prior manager/copy/receipt and P0/M21a–f hunks. Remove new provider files only after callers are restored. No durable schema/data rollback is required or applied; never reset mixed files/worktree.

R10 is reduced by removing the MCP→UI edge. Independent runtime/lifecycle, real resource namespace/error semantics and wider observation correctness remain. P1/P7 are not complete; no new UI or public SDK work starts from this PASS.
