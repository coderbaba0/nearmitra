# M22b — Portable legacy Nearby AI access policy

2026-12-06. **PASS source/functional compatibility**, not authenticated identity. P2 remains in progress, R03/R04 unresolved. No new auth protocol, grant, migration, dependency, full app build, staging or commit.

The existing ai.PeerAllowed and SharedAccess now delegate to resource.LegacyNearbyPeerAllowed/LegacyNearbyAISharedAccess using only existing flags and allow/revoke lists plus presented alias strings. The pure Core rule owns no configuration store, expiry, provider or transport. Its name/docs explicitly identify legacy unverified claims; a true decision does not prove aliases belong to one authenticated principal or create new access. Existing signatures/reasons and real TCP initial admission, per-delta revoke and UI status call sites are unchanged.

Predicates are equivalent to the old implementation after parameter substitution: exact raw matching, no trim/case/prefix/IP normalization; empty/unknown sentinel ignored; parsed IP and manual_ placeholders cannot grant but can deny; any matching revoked alias overrides older allow entries; flags/reason precedence remains disabled → sharing off → no grant. PeerAllowed alone still does not check enabled/sharing flags. Odd bracketed/zoned/whitespace/case forms remain legacy string facts, not promises of authenticated or canonical identity. No durable data or wire changed.

Owned files: new `internal/resource/legacy_ai_access.go`, `legacy_ai_access_test.go`; net/strings standard-library additions to the explicit `resource/extension_test.go` import guard; thin wrappers in `internal/ai/access.go`; new `internal/ai/legacy_access_contract_test.go`; this report/continuity DEV-024. No credentials/AIConfig enter the domain. net is used only for existing ParseIP classification; strings only for existing HasPrefix, no network I/O.

| Check | Result |
| --- | --- |
| Untouched AI predicate before extraction | PASS1.462s; 4 tests/56 cases:8 flags/reasons,28 identity/address,18 alias/revoke,2 immutable decisions. Final strengthened draft passed; no baseline failure |
| Same frozen contract after wiring | PASS in focused AI1.730s; SHA2DEC7585D02E0F9BC4044B5D5221368F7F1C127329B5FF9DBEEBD2D08518CA55 unchanged |
| Portable rules/import guard | PASS0.935s,5 tests/46 subcases; exact policy, list immutability and no retained state |
| Actual consumer focused gate | PASS resource0.816s/AI1.730s/network0.508s/transfer1.586s/UI0.180s; real mocked TCP allow/revoke/stream/Stop/status fixtures, no Ollama install |
| Shared A/B `go test -p 1 -count=1 ./...` | **PASS**, exit0 / **54.734s**, offline installed toolchain/isolated settings |
| Full Windows JS | **327 PASS**,34 files,no failures/skips,**2.458s** |
| Resource/AI vet + resource import guard/Linux test-only compile | PASS, no Linux execution/full app build |
| Exact HTTP/Workspace/IPC/four MCP schemas | PASS unchanged in full suite |
| Source review | PASS exact normalized function bodies, thin forwarding, unchanged admission/per-token consumers, explicit unverified scope |
| Preservation/diff | Ten R01/maintainer hashes, dependency/index and MCP golden unchanged; git diff --check/new-file whitespace PASS |
| Flutter | Latest unchanged136 PASS21.586s at M21r; no Dart edits |
| Full native vet/race | Known6 warnings FAIL / CGO0 BLOCKED, not waived |
| Real peers/providers/authenticated migration/deployed/builds | NOT RUN |

Rollback the wrappers, two new Core files and net/strings allowlist addition together; restore old functions before removing their implementations. New characterization file can remain to prove compatibility. Before-b AI access SHA17E002AE4269D7E4ABB5C02BAE4EC073D6CD9367A822F88C668668086F72E1A9; helper SHA6C777225521482853A8AB4CCA5199B78E0BB88472BE5E1C419BB9C8EE6087EFC. Preserve previous P0/P1 and M22a tests. No data migration/rollback applied.

Next bounded P2/R20 candidate: correlate delivery ACK to the sent nonempty message/transfer ID. Current Windows awaitDelivery accepts any delivered ACK; the current Android source already returns msg_id and validates it when sending. Preserve the metadata-free/empty-ID legacy branch explicitly and preserve type/status/error behavior, while rejecting a mismatched/missing ID when the sender supplied one. This is correlation, never sender authentication. Inspect exact fixtures before changing it; no Android/protocol fields/new transport required.
