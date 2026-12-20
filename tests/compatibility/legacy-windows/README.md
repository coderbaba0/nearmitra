# Relocated Windows compatibility entries

15 December 2026. The approved pre-P8 cleanup retires the physical root
`nearmitra-windows-app/`. These five entry names forward to the same canonical
implementations; no second build, signer, CLI or experiment evaluator exists.

Use [canonical commands](../../../docs/guides/windows/MONOREPO_COMMANDS.md) for
new tooling. The BAT wrappers preserve arguments and exit status. The two CJS
wrappers preserve the canonical exports; the CLI preserves executable invocation.
The experiment helper is an internal developer tool, not a P9 public SDK.

The fixed development output now lives at ignored `build/windows/current/`.
Existing external client settings that name the retired executable path require
an explicit owner-controlled update. Cleanup does not read or rewrite those
settings, automatically launch a client, sign/install an application or stop an
installed process.

Old profiles, logs, unknown executables and build evidence are preserved intact
under ignored `build/legacy-local/nearmitra-windows-app/`; original receipts keep
their historical paths. Private configuration and canonical app source remain
in their existing monorepo locations. See the [cleanup inventory](../../../docs/development/LEGACY_ROOT_CLEANUP_INVENTORY.md).
