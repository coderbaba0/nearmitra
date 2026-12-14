# iOS platform bindings

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future iOS implementations of approved platform ports, subject to lifecycle, permission and native capability feasibility.

Planned implementation phase: Future platform-port milestone; phase number and schedule are unassigned. A separate implementation approval and platform validation are required; this is not P8 work.

Dependency boundaries: Keep native frameworks, entitlements and consent outside Core; use approved service/protocol boundaries and the same permission/session model. No Go embedding or background-service support is assumed.

Existing implementation distinction: No iOS application, provider port or supported build is present in this reservation.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 32), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
