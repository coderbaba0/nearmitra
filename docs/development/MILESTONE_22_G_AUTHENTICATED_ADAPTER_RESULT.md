# M22g — Request-bound authenticated adapter result

2026-12-06. **PASS source/functional acceptance**. P2 overall remains in progress. No new protocol/listener/keys/store/grant, dependency, Android change, real-data migration, app build, staging or commit.

The actual adapter port now separates unchanged wire `externalReply` from private `adapterCallResult`. A private `adapterRequest` captures configuration/action/body and a freshly allocated nonzero-size attempt identity. The result binds that attempt to endpoint, approved SPKI pin, selected operation/action and validated response instance. ExternalManager consumes it before accepting metadata or observations; missing, mismatched or prior-attempt results fail with fixed `invalid_transport_result`. That is an internal port failure and preserves pairing/old reading/receipt, rather than falsely treating a remote key as replaced.

Production evidence is constructed only inside externalCall after its own pinned client.Do succeeds, all existing bounded/status/version/instance/value checks pass, and that actual response has completed TLS1.3 with the observed certificate pin. VerifyConnection accepts pin/date policy, but does not issue a principal or evidence by itself. No constructor accepts an arbitrary fingerprint/certificate/ConnectionState as proof. Private request/result fields serialize as{}; no grant token/certificate/body is included in the binding. Route, key identity, operation permission and freshness stay distinct.

Manager retains original context-error precedence, manifest/token/observation checks, locked epoch rejection and receipt assignment. Remove still disables/cancels locally first, then uses a fresh revoke attempt and validates its returned binding before calling remote revoke confirmed; otherwise the existing unconfirmed-revoke explanation remains. Saved VerifiedIdentity on restart remains configured pairing identity, not current connectivity/evidence.

This is correlation at a trusted in-process adapter port. It is not attestation against arbitrary Go code running in the same process, immutable payload signing or a consumed one-use permission: accept may be re-read for the SAME request. A later request receives a different attempt identity and cannot replay the old result. Existing grants/approval/revoke/epoch owners remain authoritative. Legacy Nearby claims cannot inherit this transport evidence and are still unverified.

Owned production: new `extensions/adapter_transport.go`; typed request/result and final inline evidence construction in `external_protocol.go`; call port and run/revoke consumption in `external_manager.go`. TLS config, its two existing time.Now date checks, network/redirect rules, error precedence, body encoding, wire DTO, protected settings and grant semantics remain unchanged.

Tests: new `adapter_transport_fixture_test.go` (explicitly SIMULATED trusted transport only), `adapter_transport_test.go`, `adapter_transport_tls_test.go`. Mechanical bindings in `external_test.go`, `receipt_test.go`, `reference_binding_test.go`, `snapshot_contract_test.go`, plus two direct call signature changes in `lab_job_test.go`. All22 existing test names and94 failure assertions in the four adapted fixture files remain unchanged. Two incomplete old simulated wire replies now explicitly supply expected Version/InstanceID only in those fixture callbacks; generic helper never repairs an ID, operation or observation. The saved adapter.fixture golden is unchanged. Fake results are not TLS proof; real TLS cases remain separate.

| Check | Evidence |
| --- | --- |
| Untouched old adapter suite | PASS2.671s before port change |
| First attempted postpatch command | NOT EXECUTED: automatic approval review could not run because workspace credits were exhausted; not a safety judgment. No test or formatting from that command ran |
| Approved retry after user continuation | PASS extensions2.556s, same escalated test path; no approval bypass |
| Added actual TLS/security fixtures | PASS1.816s; valid same-SPKI renewed cert succeeds; expired/future certs reject before HTTP with zero evidence; unbound Pair cannot enable/save grant; wrong-scope metadata preserves paired stale history/receipt |
| New request result tests | Real TLS issuance; nil/claim-only/new-attempt replay; route/port/pin/operation/action/instance mismatch; invalid response/version/HTTP/grant/redirect/timeout no evidence; old success retained; unbound revoke unconfirmed. Private envelopes expose no fields in JSON |
| `go test -p 1 -count=1 ./...` | **PASS exit0/68.216s**, offline installed toolchain/isolated settings |
| Full Windows JavaScript | **327 PASS**,34files,no failures/skips,**2.274s** |
| `flutter test --no-pub --reporter expanded` | **136 PASS**,exit0/**12.622s**, Android containment preserved |
| `go vet ./internal/extensions ./internal/identity ./internal/resource` | PASS |
| Existing HTTP/Workspace/IPC/four MCP contracts | PASS unchanged in full suite; MCP golden SHA B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Independent source review | PASS issuer location, context/epoch/namespace checks, nonce identity, revoke ordering, fixture preservation and stated limits |
| Preservation/diff | Ten R01/maintainer hashes, dependency files/index/HEAD unchanged; git diff --check and owned-new-file whitespace PASS |
| Full native vet/race | Prior6 native warnings FAIL / CGO0 race BLOCKED remain; no waiver |
| Real adapters/phone/scale/audio/deployed/full application build | NOT RUN |

All certificates/identities/history are temporary test fixtures; no OS certificate installation or user grant migration. Existing MCP smoke compiles a temporary protocol executable and enumerates Windows audio metadata, without capture; fake Ollama only.

Rollback request/result/issuer/manager/fixtures as one unit, preserving P0/P1/A–F. Seven pre-G source/test files are in root `build/m22g-baseline/` (69,409bytes), source-only checkpoint. Verify current ownership before whole-file restoration; otherwise reverse only this slice's hunks. Remove the four new transport/test files only after restoring original call port. Before protocol SHA ABED714E8651DEA67B507A1A034F1648E61D31D48B9A1A608731395A1C5C0810; after91889BACD962ABCDE43143ED84DB4CEB90CB6D59DB75F7034ED2DA8E116CC3B7. Before manager63D48AA31FD0FB5F86097E0813799816AF53B22908210780B0EF580B11ECEDE9; afterC36F437C13BFF8C8EE28573A4CF8B1096C50B62A023223A13F9E3CE898938B09. New boundary SHA81D0C0B6ACC454D6ECD54F32494128073D8BF63F291EE466FFEE8654DEA982B7. No rollback applied.

Next P2 work: define a bounded authenticated Nearby profile and compatibility/migration decision before introducing new principal persistence or reinterpreting old grants. Existing adapter v1 authenticates its pinned server and scopes a bearer grant; it is not a mutual Nearby device-identity protocol. Preserve all working legacy traffic and label it unverified, deny new sensitive dispatch without required proof, and never promote historical ID/IP trust into authenticated access automatically.
