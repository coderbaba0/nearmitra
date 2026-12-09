# M21i — Portable reported-job validation

2026-12-06. **PASS for source/functional acceptance**. Same develop HEAD `c2f026bf9148683ca50de7c4137145319ccef250`; prior work and maintainer inputs preserved. No dependency, full app build, hardware activation, commit or push.

The existing reported-job regexp/status/time rule now lives once in `resource.ValidJobStatus(job, now)`. A thin `extensions.validJob` wrapper supplies time.Now. Three real consumers remain: JobFileProvider.Read, validateAdapterValue and validateAdapterObservation. Windows file access and permissions stay in their existing owners.

Policy is unchanged: ASCII job ID 1–64 characters, first alphanumeric and subsequent alphanumeric/dot/underscore/hyphen; status exactly queued/running/completed/failed/cancelled; nonzero source timestamp; reject only when source time exceeds now by more than five seconds. Exactly +5s is accepted and +5s+1ns rejected. Old nonzero timestamps remain reported declarations, not evidence of recent/independent execution. No normalization, source-age expiry or new clock-validity rule.

Owned files: new `internal/resource/job_validation.go`, `job_validation_test.go`; stdlib regexp addition in `internal/resource/extension_test.go` import guard; remove only old regexp/function/import from `internal/extensions/lab_job_windows.go`; compatibility wrapper in `internal/extensions/adapter.go`. All existing file size/schema/EOF/drive/path/symlink/SameFile/context checks, payload shape/units/provenance, binding, observed-time/receipt policies, grants and JSON remain unchanged.

| Check | Result |
| --- | --- |
| Portable focused tests + import guard | PASS, 5 tests / 53 subcases, 0.968s; deterministic clock/ID/status/boundary/old-declaration/immutability fixtures |
| Focused existing file/provider/approved-read/binding/MCP regressions | PASS; extensions 1.616s, Agent 0.728s, actual MCP 2.394s |
| Independent source review | PASS: exact rule preserved, all three consumers retained, file I/O/security body unchanged |
| `go test -p 1 -count=1 ./...` | **PASS**, exit 0 / **74.876s** |
| Full Windows JS | **327 PASS**, 34 files, no failures/skips, 2.370s |
| `go vet ./internal/resource ./internal/extensions` | PASS; full vet still has six baseline native warnings, race environment remains BLOCKED |
| Resource import guard / Linux amd64 test-only compile | PASS, context/encoding-json/regexp/time only; no Linux execution |
| All four MCP schemas | PASS unchanged, SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e; no Dart edits in these Windows slices |
| `git diff --check` | PASS |
| Full app/deployed/real hardware/model inference | NOT RUN |

Installed offline Go 1.27.0/windows/amd64 and isolated fixtures only. Existing MCP smoke compiles a temporary protocol test executable and enumerates Windows endpoint metadata; it activates no audio stream. Live activation opt-ins disabled. No model download or external data source.

Rollback only the pure rule/import-guard addition and wrapper relocation together; restore the old validJob/regexp in the Windows file before removing the new function. Preserve prior adapter binding/error/alias/provider hunks. No durable/wire migration or rollback applied.

This is an actual shared payload rule, not a new registry or SDK. P1/P7 remain incomplete. Next evidence-based seam: characterize the existing cached Workspace JSON copy/ownership, then replace only that copy if parity can be established; broader orchestration and namespace ownership still need separate work.
