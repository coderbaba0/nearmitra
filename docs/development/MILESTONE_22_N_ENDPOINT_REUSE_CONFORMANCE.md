# M22n — Literal endpoint reuse and restart conformance

7 December 2026. P2 test-only slice PASS; no production change. M22m and its default-off constant-metadata scope remain unchanged.

## Evidence

One new file, `internal/nearbycontrol/endpoint_reuse_test.go`, exercises the actual `Start`, `Describe`, TLS and challenge path on the literal address allocated to an initial loopback owner A. It closes and joins every owner before rebinding, without fixed ports, polling or sleeps.

| Case | Required and observed result |
| --- | --- |
| A closes with a pending challenge | Zero operations, zero retained connections, closed owner and client EOF. |
| Different key B occupies A's exact address | Actual client pinned to A returns unauthorized and empty result; B dispatches zero operations. No weaker endpoint retry exists. |
| Explicit approval of B's pin | A separate B owner handles exactly one fresh constant-metadata request. Repeated cleanup of old A cannot close B. |
| A restarts with its same key and exact address | Previous owner's challenge is rejected with zero dispatch. Fresh actual client request succeeds once; Close joins with zero retained connections. |

This demonstrates key-bound trust and challenge ownership independently of address continuity. It does not establish physical LAN, Android or legacy Nearby authentication, infer device readiness or migrate a grant.

## Tests and boundaries

- PASS: `go test -count=10 -run '^TestControlLiteralEndpointReuseDoesNotTransferTrustOrChallenges$' -v ./internal/nearbycontrol`, exit 0, package 1.279s, one top-level test and three named subtests per repetition.
- PASS: parent `go test -count=1 ./internal/nearbycontrol .`, exit 0, package 1.896s/root 1.317s; includes M's entire identity/store/protocol tests and root consumers.
- PASS: `go vet ./internal/nearbycontrol`, formatting, untracked-file newline/whitespace and `git diff --check`.
- Existing offline Go toolchain/cache; isolated APPDATA/LOCALAPPDATA/USERPROFILE under root `build/m22n-tests`, temporary generated keys only. No physical activation, dependency, app build, source protocol change or real identity.
- Full Go M gate remains PASS75.378s, JS334PASS3.021s and Flutter136PASS; these unchanged paths were not redundantly rerun for a single test-only fixture. Full native vet FAIL6/race environment BLOCKED remain open.

Test file SHA256: `76660900F3D907CD04BD6029165970385C018B4C704E98E0F908D6D3261E6D68`.

Rollback: remove only this new test/report and N-owned status/decision references after verifying no newer edits. No production or persisted-state rollback is needed. Preserve M/L and all prior tests/features. P2 remains incomplete, including legacy grants/identity, WAN deployment, broader history writes and transport/Android/hardware checks.
