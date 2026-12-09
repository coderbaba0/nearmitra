# M22o — Detached permission configuration

7 December 2026. Narrow P2 policy/R14 containment. Source, focused, affected and final whole-Go gates PASS. No identity or saved-grant migration.

## Existing defect and narrow change

`ConfigManager.GetConfig` and `GetStreamingSecurity` returned structs whose permission slices still shared manager memory after its read lock was released. `SetAIConfig` and `SetStreamingSecurity` retained caller-owned slices. Consequently, changing an element through either boundary could change effective `AllowedPeers`, `RevokedPeers` or `TrustedDevices` without an explicit manager update; a later unrelated Save persisted it.

`internal/config/config.go` now uses two private typed copy helpers with standard-library `slices.Clone`. The existing mutex protects both reading/writing the owner and making its copies. Only these three lists are detached at the four boundaries. Scalar fields, nil versus nonnil empty JSON, settings path/schema, existing save/error behavior, signatures, authorization rules and provider choices are preserved. No JSON round-trip or competing state/permission authority was introduced. Copies cost proportional to list length; no capacity/performance claim is made.

Active consumers remain the existing owners: Nearby AI admission and per-delta revocation (`internal/transfer/server.go`), My AI/Agent/workspace configuration, and R02's `incomingMedia().policy` (`internal/ui/incoming_media_handlers.go`). This prevents an alias mutation from changing their future snapshots; it does not turn a claimed peer ID into authenticated identity or add an approval.

Caller inspection found no production dependency on implicit list mutation. UI `handleAIPeerPermission` constructs new allow/revoke lists and calls `SetAIConfig`; other AI handlers update scalars then explicitly set configuration. Streaming settings explicitly call `SetStreamingSecurity`; add/remove use owner methods. WAN's trusted-device map belongs to a separate owner and is untouched.

## Tests

New `internal/config/permission_snapshot_test.go` creates managers directly with temporary file paths. It never invokes the real singleton/profile loader or Windows autostart functions. All keys, prompts, paths and peer names are synthetic.

| Check | Evidence |
| --- | --- |
| Before-fix security regression | Expected FAIL: `go test -count=1 ./internal/config -run '^TestPermission' -v`, exit 1, package 1.306s. Four getter-alias and three setter-input subcases failed; each also persisted the unauthorized alias change on unrelated Save. Nil/empty and explicit owner-update compatibility cases passed. |
| After-fix focused | PASS: same four top-level tests/ten named subcases, exit 0, package 1.344s. |
| Affected consumers | PASS: `go test -p 1 -count=1 ./internal/config ./internal/ai ./internal/transfer ./internal/ui`, exit 0, combined 17.360s; config 0.558s, AI 4.315s, transfer 3.222s, UI 1.683s. |
| Affected vet | PASS: `go vet ./internal/config ./internal/ai ./internal/transfer`, exit 0. |
| Final whole Go | PASS: parent `go test -p 1 -count=1 ./...`, exit 0, 105.016s elapsed, offline/local toolchain and isolated profile; includes actual stdio MCP/goldens, full new control/identity/reuse and existing provider regression suites. Hardware opt-ins disabled. |
| Existing JS/Flutter | Latest M gate PASS: JS334/35files/3.021s and Flutter136. No frontend or Android change in N/O; not rerun solely for this Go-copy implementation. |
| Full native vet / race | Existing FAIL6 / BLOCKED CGO/compiler environment, not waived. |
| Real settings, build, hardware and deployed behavior | NOT RUN; no real configuration or credentials accessed, no app build/install/launch. |

Fixtures check all list output/input mutations, subsequent actual serialization/readback, nil/empty/populated JSON with required field names, every scalar value, retained snapshots after explicit AI/add/remove operations and existing duplicate suppression. Parent reviewed the actual diff and caller boundaries. Caller-owned arguments must still not be concurrently mutated during a setter call; the patch does not make such concurrent use safe. Read-modify-write sequences across multiple calls remain separate transactions and can still overwrite another concurrent update. Broader CCTV/config/event concurrency remains open, and no race-free claim is made.

The unchanged configuration loader still ignores invalid JSON and the writer still uses `os.WriteFile`; ignored save failures, corruption/recovery, plaintext API credentials, retention and atomic storage are R07/P3 work. This copy fix must not be presented as resolving them.

Final formatting PASS on 17 owned Go files; explicit newline/trailing-whitespace check PASS on 23 owned source/report files, and `git diff --check` PASS. The Go suite's existing temporary subprocess/test compilation and read-only native endpoint enumeration are not full application builds or capture; not every existing native metadata test is mocked. Final preservation/dependency/index and owned-profile cleanup evidence is in DEVELOPMENT_STATUS.md.

## Files and isolated rollback

Production: only `internal/config/config.go` (21 insertions/four deletions). Test: new `internal/config/permission_snapshot_test.go`. Documentation: this report plus O-owned status/decision/risk entries. No external protocol, Android, MCP contract, media, replay, extension, dependency or public API edits.

Pre-O checkpoint: repository-root `build/m22o-baseline/config.go`, SHA256 `095F3C889B9BDFFA0143990B83E90692B39F1DE607AA89BF669A5D89A56EEB5B`.

After-O source SHA256 `455C41702965A7C5437A2398928829A067B15E1AC942EE2E7A4A7D4A8BEFC8CD`; test SHA256 `4D06DA56A4AE1295DA5BD2B4B96D9495B636C12C3468B9ACD9B101D08CB34BDC`.

For rollback, verify those identifiers and reverse only O's slices import, typed helpers and four clone boundaries together; remove its test/report/owned references. If later changes exist, preserve them through selective reversal instead of copying the old file over mixed work. Keep M/N/L and all earlier milestones. No user settings need rollback because no real settings were touched. Re-run affected tests and diff checks; rollback reintroduces the documented alias risk. Do not reset, stage or commit the repository implicitly.
