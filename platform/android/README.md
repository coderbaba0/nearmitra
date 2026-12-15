# Android platform bindings

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future approved native Android bindings for lifecycle, permissions, secure storage, IPC and hardware-facing ports. The exact integration model remains undecided.

Planned implementation phase: Future platform-port milestone; phase number and schedule are unassigned. A separate implementation approval and platform validation are required; this is not P8 work.

Dependency boundaries: Respect Android lifecycle and OS consent through existing Core/protocol boundaries. Do not duplicate trust/session owners or assume that the Flutter app embeds a Go runtime.

Existing implementation distinction: apps/android/ is the existing working Flutter companion. This reserved native boundary is separate from that app and from sdk/android/. Android secure identity/interoperability remain deferred.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 32), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
