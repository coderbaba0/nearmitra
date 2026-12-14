# Accepted repository migration - local checkpoint

14 December 2026. **MAINTAINER ACCEPTED; FINAL LOCAL CHECKPOINT APPROVED.** This file records the scope of the migration commit that introduces it. Exact commit/tree/hash verification is retained in local `build/repository-migration-20261214/final-checkpoint/checkpoint.json`; the commit can also be identified through this file's Git history. No self-referential commit hash is embedded.

## Accepted result and authority

The maintainer reviewed and accepted the [migration report](REPOSITORY_MIGRATION_ACCEPTANCE.md), [package graph](REPOSITORY_MIGRATION_GRAPH.md), [1288-move inventory](REPOSITORY_MIGRATION_PATHS.tsv), [additional-path inventory](REPOSITORY_MIGRATION_ADDITIONAL_PATHS.tsv), [complete structure/reservation register](../architecture/REPOSITORY_STRUCTURE.md), scoped [P7 acceptance](P7_INDEPENDENT_CORE_ACCEPTANCE.md) and existing local validation. Final staged and unstaged content review and a LOCAL checkpoint are explicitly approved. Do not push, modify remote settings or repeat successful regressions without a specific technical reason.

Parent/recovery reference: `1832088c8a0d3b7b8123e4ddea0442dffdaa2c3d` on `chore/monorepo-migration-20261214`. Preserve that checkpoint and all existing history. The migration is one descendant commit, not a repository reinitialization, squash of prior history or organization transfer. It carries all approved source moves and README-only reservations together.

## Checkpoint content and review requirements

- 1,288 explicit tracked moves preserve the complete Flutter app/local plugin and single application Go module, identity/minimum Go1.25.0/dependencies, private Windows UI boundary, native resources, CLI/MCP, profiles, tests, scripts and docs.
- Fifteen future leaf directories plus the sdk parent are README-only NOT IMPLEMENTED reservations. They add no code, language module, manifest, registration, build or CI target. All public SDKs remain P9.
- Six nonrelease workflows/governance files and the versioned historical-client fixture retain their actual local-review/hosted-execution limits. Existing binary resource/wrapper/public test-certificate inputs retain recorded owners and hashes.
- Private Firebase/Dart/Windows configs, credentials, signing files, user stores, raw logs, compiled binaries, caches and local evidence remain excluded. The nine approved private local moves stay ignored/untracked; values are not printed or committed. Sixteen inherited generated Kotlin logs stay local and in earlier history, removed from current tracking.
- GPL project LICENSE, all upstream license/patent texts, exact234-file SDK patch and immutable historical fixture bytes are preserved. License identification is not legal distribution clearance.
- Current authority/navigation documentation now reflects this acceptance. Original dated P7/migration test rows, source epochs, failure records and deferrals remain historical evidence. Old source paths in those epochs are mapped by the migration inventory; they are not retested/current-path claims.

The final review uses current-public/index inventory, exact source/license/golden hashes, private/generated path guards, all staged and unstaged diffs and local document link/whitespace checks. It does not claim whole-history secret/binary analysis or new security clearance. Staged blob equality must be verified before committing, then parent/tree/clean-worktree verified after commit. If no Git identity is configured, reuse the clearly labeled process-only local checkpoint author; do not change Git configuration or impersonate the maintainer.

## Validation retained, not repeated

Accepted local migration evidence includes full Windows normal/race/minimum Go, SDK normal/race/fuzz/admission, maximum fragmentation/retirement, actual instrumented child/checkptr, JavaScript, Flutter/native Gradle, clean-source builds, scoped source/binary/mapped-SDK scans, actual Core/CLI/MCP compatibility and dependency isolation. See the exact counts, skips, durations and source epochs in the migration report. README reservation validation confirms44unchanged application packages and identical per-compiler graphs on1.26.12 and1.25.0. Do not repeat those passing regression suites for the checkpoint or relabel hardware/hosted/deferred checks PASS.

Hosted GitHub Actions remain NOT RUN; remote branch/security/account settings UNVERIFIED/UNCHANGED. Android secure identity, legacy permission/identity migration, Nearby/WAN trust, Desktop ZIP aggregate policy, historical H:transfer publication, hardware/browser/two-machine/DirectP2P/deployed validation retain DEFERRED/UNRESOLVED/NOT RUN as recorded. There is no release/signing/package publication.

## Next boundary and rollback

AFTER successful checkpoint verification, the maintainer authorizes read-only P8 source/design preparation and a comprehensive implementation plan. Read the complete master/Section17, P8 execution requirements, existing Windows UI and available design references. Plan feature parity, reusable controls, schemas, registry, workspaces/windows, permission-aware dispatch, testing, rollout and rollback while keeping Core independent and existing functional UI intact. **No P8 implementation until the plan is approved.**

Before commit, rollback only exact hash-matched owned paths/hunks from migration/reservation/checkpoint receipts. After commit, a separately approved revert can reverse the migration coherently; never reset/stash/rewrite prior history or overwrite user/later files. Restore imports/module/embeds/scripts/plugin paths together and validate affected changes only when required. No user-store migration occurred. Preserve all ignored evidence and private local files.
