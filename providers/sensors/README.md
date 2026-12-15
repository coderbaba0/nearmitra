# Dedicated sensor provider boundary

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future approved typed sensor providers and capability mappings, retaining units, source age, stale/error semantics and explicit read/subscribe behavior.

Planned implementation phase: Separately approved provider/integration milestone using the existing Core and P5 extension seams. Phase number and schedule are unassigned; P8 UI work does not authorize provider implementation.

Dependency boundaries: Use approved transports/protocol adapters and the existing extension manager. Matching an address/model is not identity or permission. Cached views must not trigger reads, subscriptions or a competing observation store.

Existing implementation distinction: Existing IoT, HTTP-profile/composite and Android sensor integrations remain in their current owners; no generic sensor package or new provider registration is implemented here.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 35), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
