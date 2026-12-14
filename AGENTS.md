# Repository instructions

Read the latest maintainer instruction, [execution plan](docs/governance/NearMitra_Autonomous_Execution_Plan_v1.md), [status](docs/development/DEVELOPMENT_STATUS.md), [decisions](docs/development/DEVELOPMENT_DECISIONS.md) and relevant scoped `AGENTS.md` before changing code. User authorization takes precedence over older checkpoint wording. The vendored MCP SDK has its own contributor/generated-document rules; retain its source/license provenance.

## Current authority

Latest maintainer instruction, 14 December 2026: audit the remote main, develop
and migration branches, then use history-preserving PR merge commits only after
all required hosted validation passes. Verify merged develop before proposing
develop into main; create/push feature/p8-dynamic-ui from verified updated develop
only after those gates. Stop/report failed checks, missing permissions or conflicts.
The subsequent request to continue authorizes diagnosing and correcting the failed
CI preparation/reporting, retaining failed receipts and unchanged application pins.
Runner-only resolution of existing tool pins is preparation, not a workstation
installation or dependency upgrade. No bypass, force push, branch deletion,
remote settings, release or P8 implementation. Earlier no-merge wording below is
historical for this explicitly conditional operation.

Latest maintainer instruction, 14 December 2026: publish the completed accepted Core work to the existing GitHub origin. This explicitly authorizes a reviewed documentation checkpoint and normal push of the current `chore/monorepo-migration-20261214` branch, including accepted P7/migration/reservations and the P8 planning documents. Earlier no-push wording is historical for this operation only. No merge/rebase/force push, remote settings, release, new restructuring or P8 implementation is authorized. Keep private/generated files excluded, preserve all history and verify the exact remote branch hash after pushing. Do not repeat successful regressions for this publication.

Latest maintainer decision, 14 December 2026: completed restructuring, README-only future reservations and existing local validation are accepted. Review all staged/unstaged migration content and create the explicitly approved final LOCAL migration checkpoint, preserving ancestor1832088 and Git history. Do not push, change remote settings, repeat successful regression tests or restructure further without a specific technical reason. AFTER that checkpoint, only read-only P8 source/design review and a reviewable implementation plan are authorized. P8 implementation, public SDK/platform implementation and releases still require separate approval. Earlier no-commit/P8 wording below is historical except for these exact authorizations.

Scoped P7 is accepted. The maintainer approved the staged [repository migration](docs/REPOSITORY_RESTRUCTURING_PLAN.md), including a verified local P7 checkpoint, incremental source/path moves and necessary validation. Preserve existing history, user work and immutable evidence. Remote pushes/settings, destructive Git operations, P8, public SDK development and releases remain prohibited unless separately approved. Do not ask again for a routine reversible step already covered by the maintainer's scope.

## Implementation rules

- Keep one authoritative resource/extension/permission/session/lifecycle owner. Core must remain independent of graphical UI and excluded WAN/transfer/ZIP/private initialization.
- Preserve module identity, minimum Go 1.25.0, approved dependencies/SDK patch, Go internal visibility, app identifiers, wire/schema goldens, local plugins, assets and native ABI/lifetimes. No circular imports, competing registries or implicit provider activation.
- Move tracked source by explicit path manifests. Establish ignore coverage before moves. Do not automatically carry ignored credentials, live configuration, user stores or signing keys with a directory.
- Keep package tests beside their owners; root tests/benchmarks are for actual cross-component and synthetic scenarios. The maintainer approved only the README-only future path reservations in [the structure register](docs/architecture/REPOSITORY_STRUCTURE.md). Keep them NOT IMPLEMENTED; no source stubs, modules, dependencies, registrations, build files or CI targets without separate implementation approval.
- Stop and investigate regressions before the next migration stage. Do not hide a failing check by excluding a package, regenerating a golden, shrinking a stress input or adding blanket suppression/retries.

## Validation and evidence

Use the approved exact toolchain through process-local configuration; do not change global Go/PATH. Full stage gates include Windows normal/race, actual race-instrumented MCP child, exact minimum compatibility, SDK tests/fuzz/admission, maximum fragmented input, JS, applicable Flutter checks, scans, real local CLI/MCP parity and dependency isolation. Check the versioned `scripts/ci/validate.py` interface and current stage instructions for exact commands.

Fresh full-Go validation must generate a real unsigned desktop payload for the installer's embed. Do not run signing/install/release scripts just to compile tests. Use isolated profiles, temporary roots and explicit hardware/model/multicast opt-outs. Do not stop an installed user app; report occupied test ports. Inspect output ownership and absolute paths before any cleanup.

Record exact commands, versions, counts, exits, finding IDs, source epochs and rollback ownership. PASS, FAIL, BLOCKED, NOT RUN and DEFERRED are distinct. Local static workflow checks are not hosted CI execution; synthetic/source acceptance is not physical/deployed validation. Never rewrite old evidence receipts to match new paths.

Review staged files for private configurations, credentials, generated binaries and unrelated changes; use explicit path selection. Preserve project and third-party licenses. No reset/stash, history rewrite, force push or automatic release. Final migration acceptance precedes a separate P8 decision.
