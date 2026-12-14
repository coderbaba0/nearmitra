# Linux platform bindings

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future Linux implementations of the approved OS-facing ports: credentials/storage, local IPC and supported native capability bindings.

Planned implementation phase: Future platform-port milestone; phase number and schedule are unassigned. A separate implementation approval and platform validation are required; this is not P8 work.

Dependency boundaries: Keep Linux system calls and native dependencies outside portable core/. Compose approved implementations through runtime/ with the same authority and lifecycle owners. Do not copy the Windows runtime or require a new daemon.

Existing implementation distinction: Portable-domain checks on Linux do not establish a complete Linux application or provider port.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 32), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
