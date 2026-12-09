# M21h — Portable observation reference binding

2026-12-06. **PASS for functional/source acceptance**. Same develop HEAD `c2f026bf9148683ca50de7c4137145319ccef250`; P0/M21a–g and maintainer inputs preserved. No dependency, full app build, hardware activation, commit or push.

The two existing extension owners now reuse a portable four-field OperationRef acceptance rule: ExtensionID, OperationID, DeviceID and SourceID stay separate, opaque and case-sensitive. No concatenated key, route/display-name identity, normalization, registry or authentication is introduced. Nil observations and incomplete expected references fail closed. A typed ReferenceError carries only closed kind/field enums, never received/expected identifiers or payload.

Actual paths: bundled `Manager.Test -> ValidateObservationReference`, and external `ExternalManager.run(read) -> validateAdapterObservation -> ValidateObservationReference`. The latter retains its typed cause through an internal error wrapper whose public category stays **invalid_observation**. A bad DeviceID in a reported reading must not become the transport-only identity_mismatch token or change pairing. Existing TLS pinning, grants, approval, epochs and receipt acceptance remain authoritative and unchanged.

Payload, unit, simulated provenance, job source kind and timestamp checks remain separate. Bundled/external time policies are not unified. Rejected readings retain previous success/receipt as stale; valid subsequent reads recover without re-pairing. Matching references prove neither readiness nor permission or independent job execution.

Owned files: new `internal/resource/reference.go`, `reference_test.go`; `internal/extensions/adapter.go` error-returning validator/wrapper; `external_manager.go` error consumption; `manager.go` shared matcher; new `internal/extensions/reference_binding_test.go`. Preserve all earlier alias/copy/receipt/port/literal hunks in these mixed files.

| Check | Result |
| --- | --- |
| Before consumer changes: `go test -count=1 ./internal/extensions -run '^TestReferenceBinding' -v` | PASS, 2 tests / 8 subcases, 1.875s |
| Portable focused reference tests | PASS, 6 tests / 18 subcases, 1.026s; exact tuples, nil/missing/mismatched fields, delimiter collision, case, immutability/redaction |
| After consumer changes: same focused command | PASS, 5 tests / 25 subcases, 2.054s; failed/paired/stale retained zero+receipt, recovery, typed wrapping and separate payload/time/provenance rules |
| `go test -p 1 -count=1 ./...` | **PASS**, exit 0 / **81.290s**, including current HTTP, IPC, adapter, permission and actual MCP protocol regressions |
| Full JS | **327 PASS**, 34 files, zero failures/skips, 2.473s |
| `go vet ./internal/resource ./internal/extensions` | PASS, exit 0; full vet still has six known native warnings from M21g |
| Resource imports / Linux amd64 test-only compile | PASS: context, encoding/json, time only; no Linux execution |
| Four exact MCP schemas | PASS unchanged; fixture SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e, not rerun for Go-only binding |
| Diff check | PASS |
| Native/full builds, real model/hardware/deployed verification | NOT RUN; native vet/race debt remains |

Offline installed Go 1.27.0/windows/amd64 and isolated temporary settings. Existing MCP smoke enumerates actual endpoint metadata only; capture/real Ollama flags disabled. No saved Workspace/Agent read opens a provider connection.

Review checked exact old comparisons, incomplete-manifest fail-closed guard, unchanged value/time conditions and error projection. The matcher is consumed by real acceptance paths; it is not an unused descriptor. Tuple equality does not establish global registry uniqueness, admission or resource lifecycle. P1/P7 remain incomplete.

Rollback only the portable matcher/error/tests, both binding consumers and external validator/error-assignment hunks together. Return the old boolean validator before removing the new types; preserve source-time, receipt, aliases, provider ports and P0 changes. No durable/wire migration or rollback applied. Never restore whole mixed files.
