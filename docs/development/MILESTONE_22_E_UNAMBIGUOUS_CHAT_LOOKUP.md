# M22e — Unambiguous saved-message forwarding lookup

2026-12-06. **PASS source/functional acceptance**, narrow R20 read containment only. No real-data migration, auth/grant change, dependencies, app build, staging or commit.

HistoryManager.FindMessageByID scans saved rows under its existing readlock. Exactly one exact ID match returns the old by-value result; missing or a second match returns zero,false, including identical duplicates. Unique empty-ID legacy lookup remains compatible. The method performs no disk/network request or write, adds no index/cache, and preserves existing shallow Attachment semantics.

ui.storedChatMessage delegates to that query. Its two existing consumers—forward message and serve stored attachment—now use their existing404 when ID is ambiguous, before selecting recipient or reading attachment bytes. Unique results, API/JSON/status/file policy remain unchanged. AddMessage, reactions, conversation filtering, serialization and durable data are untouched. This does not recover overwritten messages, authenticate issuers or complete R20.

Owned paths: new method only in `internal/chat/history.go`, lookup body only in `internal/ui/chat_forward.go`; new `chat/history_lookup_test.go`, `ui/chat_lookup_ambiguity_test.go`; report/continuity DEV-026.

| Check | Evidence |
| --- | --- |
| Original first-match lookup | Expected FAIL0.308s:3 duplicate tests/6subcases selected first row, returned200+candidate bytes or reached recipient lookup503; unique/missing checks passed |
| After fix and existing forward/reaction fixtures | PASS chat0.686s/UI0.317s |
| New unit fixtures | 9subcases: exact case, unique/missing/empty-ID, distinct/identical/intervening/empty duplicates; no saved-row or original-byte rewrite |
| Real UI paths with synthetic data | Seeded temp JSON+two temp attachments; duplicates404beforebytes/dispatch; unique attachment/missing/offline contracts retained; empty synthetic discovery, no transfer/socket |
| Full `go test -p 1 -count=1 ./...` | PASS exit0/**55.343s**, offline/isolated |
| Full Windows JS | **327 PASS**,34files,no failures/skips,**2.485s** |
| Affected vet | PASS chat/resource/AI/transfer; full native6warnings FAIL/race BLOCKEDCGO0 retained |
| Frozen UI test | SHA9137433A47B6D86074C429E22C643D30D260A729EE30A226BB0AAF14C3D2F02E unchanged after implementation |
| Contracts/preservation/diff | Exact HTTP/IPC/four MCP schemas PASS; ten R01/maintainer hashes/dependencies/index unchanged; diff/new-file whitespace PASS |
| Flutter | Latest unchanged136 PASS21.586s at M21r; no Dart edit |
| Real history/builds/hardware/deployed | NOT RUN |

Independent review confirms only those two reads changed. Existing write/update/reaction scope and raw save errors remain separate risks. No indexed lookup/capacity claim follows from avoiding the old full-slice copy.

Rollback E's query+UI delegate+two new tests together; preserve D and earlier work. Before history SHA BF5993DECEEA65400A7F79EAA517C744F545F62AF98A31D6A88E44547DDD049E, after20618A5FC1149C3EF61BF70A19855A0391FEBB0614B821F9E9D58D46577FD397; before forward638B3FA8CD35C07E07A22912B4EF73F233507BD6267962A883F17A6CD0104420, after6949637BF575FCD5A71A928FB8121A3D9D9B0707ACC7520CF0F170D452855C92. No rollback/migration performed.

Next: inspect existing pinned adapter key mechanisms for a small actual identity utility seam before any new Nearby authentication design. Keep key provisioning, durable grants, negotiation/Android compatibility and real-history migration separately reviewed; do not infer identity from routes.
