# NearMitra public Android SDK

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future lifecycle-aware Android client/provider API and conformance fixtures for approved NearMitra service operations.

Planned implementation phase: P9, after the supported Core, extension/runtime and P8 UI contracts stabilize. This reservation does not start P9, packaging, publication or SDK implementation.

Dependency boundaries: Reuse authoritative service policy and Android OS permissions. Kotlin/Java API and optional Flutter-bridge choices require P9 review; do not introduce a second public Dart SDK or duplicate native grants/session owners.

Existing implementation distinction: apps/android/ is the existing Flutter companion; platform/android/ reserves future native bindings. Neither constitutes this public SDK.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 38), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
