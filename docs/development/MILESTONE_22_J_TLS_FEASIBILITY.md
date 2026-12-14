# M22j — Memory-only TLS feasibility evidence

2026-12-06. **PASS test-only feasibility; authenticated Nearby integration NOT IMPLEMENTED.** This supports discussion of H, not a deployable protocol, grant system or P2 exit gate.

Only added `internal/identity/nearby_tls_feasibility_test.go` (319lines), SHA16FDF3B0F8813F166D7FA27AAD08F3F96F6BE668C05801C8136D0EFDA5FB859D. No production code, TCP listener, durable key, settings, grant, dependency, Android source or new public API. Certificates, ECDSA-P256 private keys and net.Pipe connections exist in test memory only; no OS certificate installation.

Two top-level tests/16subcases configure standard Go TLS1.3 with required client certificate, expected SPKI pins at both ends, a fixed certificate-validity clock and a deliberately test-only ALPN string. P256 and ALPN are fixture choices, not approved wire/platform contracts. A single-byte request/response marker is handled only after server HandshakeContext succeeds; it represents no resource, permission or dispatch API. Server sends a post-handshake test marker first so the client consumes rejection alerts before writing on unbuffered net.Pipe. Both ends have absolute2s I/O deadlines; goroutines are joined/pipe ends closed.

Cases: approved mutual keys; no client certificate; replaced server/client keys despite unchanged synthetic names/routes; expired/future certificates at both ends; malformed server DER; server without the certificate's signing key; unsupported/absent draft ALPN; TLS1.2 downgrade; pre-cancelled, active cancel and deadline. Rejected handshakes/profile handle zero fixture markers. The synthetic name/route is deliberately no trust input. Full resource-envelope, scoped grant/expiry/revoke, request replay, Android/Keystore support, real network/OS behavior and production fallback/dispatch remain **NOT RUN**; those requirements are not implemented by a test helper.

Executed on the installed offline Go toolchain with isolated temporary settings:

| Check | Result |
| --- | --- |
| First focused run | FAIL9.052s: fixture wrote client data before server accepted/rejected TLS1.3 client proof, causing net.Pipe write ordering deadlock |
| Subsequent stronger cancellation check | FAIL1.935s: unsupported fixture assertion expected zero transport reads for a pre-cancelled context |
| `go test -count=10 ./internal/identity -run '^TestNearbyTLSFeasibility'` after fixes | PASS2.190s; repeated only to verify new ordering/cancel behavior |
| `go test -count=1 ./internal/identity ./internal/extensions ./internal/network` | PASS1.075s/3.155s/0.801s |
| `go vet ./internal/identity` | PASS |
| Diff/new-file whitespace | PASS |
| Current production regression baseline | I full Go exit0, JS327 PASS, Flutter136 PASS; no J production change. K has its separate gate |

The two failures were in new feasibility assumptions, not application faults. Final cancellation assertions require the proper context error, bounded return/join and zero marker handling. They do not promise that cancellation prevents every transport I/O attempt. Source review checked the completed-handshake boundary, no generic principal constructor, no policy/grant simulation and cleanup ownership.

An initial task profile was mistakenly created under Windows-module build/m22j-tests, then corrected to repository-root build/m22j-tests. Both exact owned directories were resolved, checked within expected roots/reparse-free and removed; no full package enumeration raced that cleanup. No user config/build/cache was deleted. No full app build, hardware activation, commit or push.

Rollback: after verifying ownership/hash, remove this new test file and only J's reporting additions. No production/store/wire rollback exists because none changed. Existing identity utility, adapter proof, R01/R02 and all old tests remain. Next dependent work is a concrete approved deployment/key/permission design, followed by actual consumer integration and control-protocol conformance; do not claim a secure Nearby channel from standard-library fixtures.
