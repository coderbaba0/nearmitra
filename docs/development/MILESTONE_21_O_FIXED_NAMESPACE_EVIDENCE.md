# M21o — Fixed capability namespace evidence

2026-12-06. **PASS for the supported fixed-composition test scope**. This is test-only; it does not implement a generalized registry or complete P1/P7.

Owned code file: new `internal/extensions/fixed_namespace_test.go` only. It reuses existing synthetic saved-state fixtures/provider traps and calls the actual catalog validators and Manager.Capabilities. No production code, public contract, data migration, permission or runtime support changed. This report/continuity files include DEV-019.

Six tests / 33 subtests characterize:

- The bundled simulator and two approved external profiles' literal extension/operation IDs, host/schema/value/unit/permission/provenance and instance/source recipes.
- Duplicate OperationID rejection within a declaration, independently of display metadata. Validation of a separate declaration is stateless and does not register or globally reserve names.
- Well-formed namespace/profile spoofing, extra operations and unsupported executable profiles are rejected by existing external profile validation.
- Actual saved composition keeps bundled→external order and exact distinct four-field observed reference tuples for temperature/job alternatives, with detached returned data and **zero provider/adapter calls**.
- Enabled but unobserved descriptors retain unknown readiness and acquire no invented source ID, observation or numeric value.
- Existing enabled/paired filters keep disabled, unpaired, identity-mismatch and rejected-access slots out of the saved view.

Scope limits are explicit: production currently has one bundled provider and one external slot; temperature/job are mutually exclusive alternatives. There is no global reservation/duplicate-registration mechanism, arbitrary manifest loading, dynamic unregister/replacement registry or multi-instance external support. Manager.Capabilities appends its fixed owners; it does not deduplicate arbitrary inputs. ValidateManifest allows 1–8 unique declared operations, but fixed executable external validation requires exactly one and cached projection uses that profile. A valid declaration alone is not executable support. Unobserved CapabilityView has no standalone SourceID, so no complete observed OperationRef is claimed before a reading. Tests of seeded saved state do not prove cryptographic pairing or a newly accepted live reading; existing authentication/replacement tests remain separate gates.

| Check | Evidence |
| --- | --- |
| `go test -json -count=1 -run '^TestFixedNamespace' ./internal/extensions` | **PASS**, six tests/33 subtests, 1.115s, offline; zero disk/network/hardware actions from these fixtures |
| Shared N/O `go test -p 1 -count=1 ./...` | **PASS**, exit0 / 52.994s, existing pairing/replacement/read/MCP contracts included |
| Full Windows JavaScript | **327 PASS**, 34 files, no failures/skips, 2.365s |
| `go vet ./internal/resource ./internal/extensions` | PASS; native full-vet debt/race environment not waived |
| New-file formatting/whitespace and git diff --check | PASS |
| Full app builds / physical/deployed validation | NOT RUN |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e; not rerun for this Go test-only slice |

No dependency/install/staging/commit or full application build. Rollback this new test file only; preserve previous production and regression changes. This narrow namespace evidence supports P1's actual fixed composition and leaves broader registration to an actual P5 consumer rather than shipping an unused registry.
