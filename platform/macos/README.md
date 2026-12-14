# macOS platform bindings

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future macOS implementations of approved OS-facing ports and supported native capability bindings.

Planned implementation phase: Future platform-port milestone; phase number and schedule are unassigned. A separate implementation approval and platform validation are required; this is not P8 work.

Dependency boundaries: Keep native APIs, consent/entitlement handling and credential storage behind platform interfaces; portable Core must not import macOS frameworks or graphical UI. Reuse authoritative runtime policy and actual completion ownership.

Existing implementation distinction: The existing Windows application and Android companion do not establish macOS support.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 32), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
