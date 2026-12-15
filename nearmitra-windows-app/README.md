# Compatibility paths

Application source moved to [`apps/windows`](../apps/windows/) and the root Go
module. The build/signing batch names here forward to `scripts/windows/`.
Run direct Go package commands from the repository root using the new paths.

This directory also retains ignored developer-owned artifacts and private local
configuration; the migration does not delete or automatically read them. Existing
fixed validation binaries remain in its ignored `build/current/` location to
avoid adding duplicate persistent executables.

See the [repository layout](../ARCHITECTURE.md),
[contribution commands](../CONTRIBUTING.md) and
[migration report](../docs/development/REPOSITORY_MIGRATION_ACCEPTANCE.md).
