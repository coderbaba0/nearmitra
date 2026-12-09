# M22f — Existing SPKI identity utility boundary

2026-12-06. **PASS source/functional compatibility**. P2 still in progress. No new authentication scheme, listener, keys/store, grant, dependency, Android wire change, real credential migration, app build, staging or commit.

The existing adapter fingerprint and pin-format primitives now live in `internal/identity`: FingerprintSPKI(rawSPKI) computes exactly SHA256→lowercase hex; ValidSPKIPin(pin) preserves exact lowercase32-byte decoded-hex validation. Existing extensions fingerprint(cert)/validPin wrappers delegate. Both actual adapter server identity issuance (external_server.go112) and client TLS VerifyConnection (external_protocol.go96–108) continue to consume those wrappers.

Fingerprint/format is not key possession or authenticated principal proof. Actual TLS1.3, explicitly approved pin, certificate validity and grant/operation checks remain in their original owners. TLS callback is unchanged, including both time.Now date checks, error classification, endpoint/proxy/DNS/redirect policy and returned instance validation. validSecret stays independent. Wrapper nil-cert panic and empty/nil-SPKI hash semantics remain unchanged; arbitrary bytes hashing is not certificate validation. No Nearby claim becomes authenticated and no permission is inferred from a syntactically valid fingerprint.

Owned files: new `internal/identity/spki.go`, `spki_test.go` (stdlib import guard included); only import and fingerprint/validPin forwarding hunks in `internal/extensions/external_protocol.go`; new `extensions/identity_contract_test.go`; report/continuity DEV-027. Production imports in the new package are only crypto/sha256, encoding/hex and strings. No config/provider/UI/MCP dependency.

| Check | Evidence |
| --- | --- |
| Original wrappers before extraction | PASS extensions1.513s,5tests with19pin-format/5independent-secret cases, knownabc/empty SHA256, cert-metadata independence, nil behavior/input immutability |
| Same frozen characterization after wiring | PASS, SHA194EA24023D28D7714AE2826F4E3566191F81E4C263181FE10ACD08B4CE1D56A unchanged |
| Pure new utility/import guard | PASS0.643s,4tests/25subcases; known byte hashes, strict formatting, statelessness and no input mutation |
| Full identity/extensions focused suites | PASS0.635s/2.860s, existing TLS/pairing/read/replacement/scope/revoke fixtures included |
| `go test -p 1 -count=1 ./...` | **PASS exit0/59.370s**, offline installed toolchain and isolated settings |
| Full Windows JavaScript | **327 PASS**,34files,no failures/skips,**2.394s** |
| `go vet ./internal/identity ./internal/extensions` / identity Linux test-only compile | PASS, no Linux execution/full app build |
| Exact HTTP/Workspace/IPC/four MCP schemas | PASS unchanged in full suite |
| Review/preservation/diff | PASS pure primitive equivalence and unchanged TLS/grant/date behavior; ten R01/maintainer hashes/dependencies/index preserved; diff/new-file whitespace PASS |
| Flutter | Latest unchanged136 PASS21.586s at M21r; no Dart edits |
| Full native vet/race | Known6 warnings FAIL / CGO0 BLOCKED, not waived |
| Real pairing/phone/hardware/deployed/full builds | NOT RUN |

Existing tests use temporary local TLS peers and synthetic state, not installed physical adapters. MCP smoke test compiles a temporary protocol executable and enumerates Windows audio metadata, without capture; no Ollama install/model inference.

Rollback wrappers/imports plus new identity package as a unit after restoring original SHA256/hex functions; new characterization can remain. Preserve existing manifest/reference validation, TLS/network code and A–E/P1/P0 work. Before external_protocol SHA5BC5DF5F88052EC9DA64404544A5E5DCA3F20B4FCF668A1E65F531A0133F27E8; afterABED714E8651DEA67B507A1A034F1648E61D31D48B9A1A608731395A1C5C0810; new utility SHAD6961051A7307C6157E8CBEC96C6CF4BFD7F3C1EB0CB8B669D02B0D866976F38. No migration/rollback performed.

Next: design the actual verified-identity/route/legacy principal boundary with evidence from current consumers before new authentication negotiation or durable grants. Keep TLS policy approval separate from possession proven by a completed handshake; do not manufacture a VerifiedPeer from a fingerprint-format helper or caller-supplied ConnectionState. Legacy Nearby remains unverified. Any new negotiated channel, provisioning/recovery and real-data trust migration needs its own bounded design/compatibility decision, not automatic promotion of existing ID/IP grants.
