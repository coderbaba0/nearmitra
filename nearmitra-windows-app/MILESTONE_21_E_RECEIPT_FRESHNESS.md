# M21e — Extension freshness from Windows receipt age

2026-12-06. **PASS for source/automated acceptance.** P1 / R16 slice, unchanged `develop` HEAD `c2f026bf9148683ca50de7c4137145319ccef250`. Preserves P0/M21a–d, maintainer files, providers, grants and media behavior. No dependency, application build, physical media activation, commit or push.

## Before and after

Bundled/external freshness previously used provider `Observation.ObservedAt`. The external UI also expired at that remote timestamp plus one minute. A valid adapter clock 55 seconds behind could make a new read stale after five seconds; a future clock could extend its apparent lifetime.

The existing owner now records local completion time only after an accepted, valid current-epoch read. `resource.ReceiptFresh` checks nonzero local times and elapsed age in `[0, 60 seconds)`. Real Go receipt times retain their monotonic component in owner state. Missing/future/expired receipts do not establish freshness. Failed, cancelled, busy, disabled/revoked and late results never advance the previous success receipt. Metadata checks cannot renew it. Replacement identity clears its predecessor's observation and receipt.

`ObservedAt`, job `SourceTimestamp`, source-skew validation, numeric zero, permission/grant checks and latest-attempt reporting remain unchanged. Recent receipt establishes only when Windows accepted the reported value; it proves no measurement recency, stability or independent job execution. The existing rejection of source timestamps over one minute old or over five seconds future remains a compatibility limitation, so R16 is only partially contained.

## Consumer and compatibility

The existing local extension State response adds optional `last_observation_received_at`. It is **not** added to provider observations, external adapter messages, CapabilityView, Workspace or the four MCP response schemas. Its pointer is detached when snapshotting. No settings or persisted observation schema is changed; restart restores no reading or active session.

The existing Extension Center renders source and Windows receipt separately and runs at most one passive expiry timer for each bundled/external view. Timers use the absolute Windows receipt; metadata/re-render/reload cannot restart a lifetime. Missing/invalid receipt, disabled/unpaired state and server stale flags fail stale. Old timer/revision/generation callbacks cannot replace newer data. Expired formerly-available bundled readiness displays unknown; actual unavailable failures stay visible. Timers perform no fetch, discovery, pairing or provider read. No new screen/control or UI framework was added.

Workspace/Agent/MCP saved reads use the same existing managers' derived stale flag, retaining their exact JSON/schema fields. Old status clients can ignore the optional desktop field; an old response lacking it is conservatively stale in the updated renderer. This additive HTTP metadata decision is recorded in DEV-008.

## Exact owned files

- New `internal/resource/receipt.go`, `receipt_test.go`: portable elapsed-age rule.
- `internal/extensions/contract.go`: optional local State receipt field only; retain M21a aliases.
- `internal/extensions/manager.go`, `external_manager.go`: private injectable clocks, local accepted completion receipt, receipt age and replacement cleanup; retain M21b copies.
- `internal/extensions/snapshot_copy.go`, `snapshot_copy_test.go`: detach/test the new timestamp pointer.
- `internal/extensions/snapshot_contract_test.go`: seed an explicit fixed receipt/clock for existing saved fixtures; every golden JSON string unchanged.
- New `internal/extensions/receipt_test.go`: fake clocks, invalid/missing receipts, cancellation/failure/metadata, busy/disable/remove/late/replacement cases.
- `internal/ui/web/extension-center.js`; new `extension-freshness.test.cjs`: matched local receipt display/expiry and deterministic UI tests.
- `internal/ui/extensions_test.go`: actual existing read handler returns its completion receipt; shared Workspace excludes that local metadata. Preserve M21a manager injection.

## Test evidence

| Check | Result |
| --- | --- |
| `go test -timeout 60s -count=1 ./internal/resource ./internal/extensions ./internal/agentconnections -run '^(TestReceipt|TestExtensionReceipt|TestSnapshot|TestSavedJob)' -v` | PASS, 17 top-level tests / 21 subcases; resource 0.554s, extensions 1.237s, Agent 0.754s |
| Synthetic source clocks | PASS: -55s/+4s keep exact source time and valid zero; local completion, not request start, controls 59.999s/60s boundary |
| Failure/lifecycle | PASS: failure→successful metadata remains stale; cancellation/late disable/remove/replacement cannot advance or inherit receipt; nil/zero receipt fails stale; cached calls add zero requests |
| Focused JS | PASS, 29 tests (15 new), 0 failures/skips, 154.463ms |
| `go test -p 1 -count=1 ./...` | PASS, exit 0 / 65.680s; existing R01/R02-related Go, M19 adapters, actual HTTP Workspace, IPC, replay and MCP regression paths |
| Full Windows JS | PASS, 34 files / 327 tests, 0 failures/skips, 2.856s |
| `flutter test --no-pub --reporter expanded` | PASS, 136 tests, exit 0 / 12.861s; accepted Android containment preserved |
| Exact MCP/Workspace schemas | PASS unchanged; schema fixture SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Portable package import/test compile | PASS, context/encoding-json/time only; Linux amd64 test-only compile exit 0, no Linux execution |
| `git diff --check` and owned new-file whitespace | PASS |
| Full-vet/race, physical media/real adapter hardware/deployed app/full application build | Existing debt / NOT RUN; not certified by these tests |

Go 1.27.0/windows/amd64, installed offline caches, isolated settings and generated test files. Live capture/Ollama opt-in tests explicitly disabled. The existing MCP stdio smoke retains read-only enumeration of actual Windows endpoint metadata and fake Ollama requests; it does not activate IAudioClient or capture audio. Do not describe that smoke as a fully mocked native enumeration or a physical playback/capture test. Agent workers reached a session credit limit after their edits; root inspected and executed the final extended tests independently.

## Review and isolated rollback

Review confirmed single owners, receipt assignment after validation/epoch checks, detached timestamp, no new permission or cached network operation, unchanged source validation and public MCP schemas. UI scope is the existing stale-reading correctness path only. Broader resource orchestration, native provider separation and all P1/P7 exit gates remain pending.

Reverse only receipt field/helper/clock-age/assignment/cleanup hunks, copy-helper receipt hunk, fixed receipt fixture seeding, actual-handler receipt assertion, and matching renderer expiry/display changes as one unit. Remove only this slice's new tests/helper after checking later callers. Retain M21a–d aliases/copies/ports and all P0 security work in mixed files. No durable schema/data rollback is needed. Never reset the repository or restore whole manager/contract/UI files. No rollback applied.
