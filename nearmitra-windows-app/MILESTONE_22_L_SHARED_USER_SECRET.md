# M22l — Shared current-user DPAPI byte primitive

2026-12-06. **PASS source/full Go acceptance**. Prerequisite for the explicitly approved separate default-off authenticated channel. No new listener, keys, grants, automatic pairing or real-user migration is implemented by this slice.

## Actual consumer and preservation

`extensions.protectedSave/protectedLoad` remain the real existing adapter credential store. They now delegate only native byte encryption/decryption to `usersecret.Protect/Unprotect`. JSON encoding, decoded destination semantics,65536byte protected-file limit, directory/temp naming, write/Sync/Close/Rename, cleanup and old error mapping remain in the original wrapper. No storage layer/framework, chosen path or identity namespace is added to the primitive.

The new Windows-only primitive calls the same current-user CryptProtectData/CryptUnprotectData with CRYPTPROTECT_UI_FORBIDDEN and without machine scope. It checks the DWORD input-length boundary, keeps Go input alive through the native call, returns detached Go copies and frees the native output. Decryption clears the native plaintext before LocalFree; the wrapper clears transient marshaled/decrypted Go bytes after use. These clears are not secure-erasure or protection-from-same-user-compromise guarantees; decoded secrets and OS/runtime copies still exist.

Native DPAPI format, flags and Windows-user binding stay unchanged. Files are not portable backup credentials. No existing configuration/identity/grant is opened, rewritten or migrated for this task; only synthetic temporary fixtures and old callers' ordinary tests run. New persistent identity ownership/provisioning belongs to the next slice and must fail closed on corruption instead of regenerating trust.

## Exact changed files

- `internal/extensions/secret_windows.go`: native byte delegation, transient buffer clearing; old file/JSON/error owner retained.
- `internal/extensions/secret_contract_windows_test.go`: frozen legacy-native compatibility/file/error tests, first executed before extraction.
- `internal/usersecret/dpapi_windows.go`: single OS byte primitive, no file/JSON/settings/trust/provider dependencies.
- `internal/usersecret/dpapi_windows_test.go`: native cross-read, ownership/integrity and source flag-guard tests.
- Internal status/decision/risk documentation and this report only. Existing master/audit/ADRs, R01/R02, frontend, Android and MCP contracts preserved.

## Evidence

| Check | Actual result |
| --- | --- |
| New wrapper contract tests on unchanged pre-extraction source | PASS1.515s;3top-level/13named subcases plus2unsupported-save inputs |
| First primitive test | FAIL0.649s: fixture incorrectly assumed an empty DATA_BLOB is accepted; Windows returns ERROR_INVALID_PARAMETER. Source returned native error/nil correctly |
| Corrected native behavior | Empty input tests compare native rejection; no production behavior weakened to satisfy the test |
| `go test -count=1 ./internal/usersecret` | PASS0.596s;5top-level/9subcases |
| `go test -count=1 ./internal/extensions` | PASS3.516s, frozen wrapper assertions and adapter persistence/pair/read/revoke/replacement regressions included |
| Affected native vet/diff/new-file whitespace | PASS |
| `go test -p 1 -count=1 ./...` | PASS exit0,60.631s, all module packages including actual MCP/IPC contracts |
| Independent native/source review | PASS format/flags/ownership/error preservation; no crash-durability or secure-erasure overclaim |
| Final preservation/profile cleanup | Recorded in DEVELOPMENT_STATUS.md |
| JavaScript/Flutter | Latest unchanged-source K gate334/136 PASS; no L browser/Android change |
| Full native vet/race | Existing6unsafe-pointer FAIL / CGO0 BLOCKED remain, no waiver |
| Real credentials, deployed app, application builds/hardware | NOT RUN |

Tests cross-read both directions with direct pre-extraction Windows DPAPI calls, JSON null/zero/Unicode/arrays, malformed/truncated/modified ciphertext, detached returned buffers, missing files,65535/65536/65537 bounds, JSON syntax/type errors, unsupported marshaling and rename/parent failure cleanup. Corrupt input returns no plaintext and does not change caller bytes. Machine/user flags are source-guarded because same-user round-trip alone would not distinguish machine scope; another Windows account was not used. The >4GiB length guard is source-reviewed, not tested by allocating huge memory.

No additional dependency or OS permission. Existing Go toolchain/offline caches and isolated task profile, temporary files only. The worker's focused profile was safely removed; parent owns the separate final full-suite profile cleanup.

## Rollback

Pre-L source checkpoint: repository-root `build/m22l-baseline/secret_windows.go`,1956bytes, SHA4D4AFEA6582E9FE5D3EC55656A1F136BCA9520B09964665B760D053D5B21A0EC. After-wrapper SHA D9355A7AF2A1F2811AD21387A84F07D2DD33E41126A5244E808AF6CDAD0ACCA0; wrapper test7A9167EA895B659B46BAC7250B99AF412CCD14351390D844634030C55442676A; primitive73FEBCD270428C2B4CBC7010118CC358CBC2BAA76CBA4B58B75FDB8AABA907C6; primitive testE0E961BFB22A88C1D86C647354A9D5AB640F3D82334F9DDCAEAE04A77F320E47.

Verify ownership/hashes before restoring just the wrapper's original native-call/import/clear hunks and removing the two new usersecret files plus the owned wrapper test/report additions. No ciphertext conversion is needed; format stayed native-compatible. Future new consumers must be removed/delegated together before deleting the primitive. Preserve all prior R01/R02/P1/P2 work and maintainer files; never reset the whole worktree. No rollback/commit/push performed.
