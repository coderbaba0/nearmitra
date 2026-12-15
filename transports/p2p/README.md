# Dedicated P2P transport boundary

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future isolated peer-to-peer connection, endpoint and channel implementation where an approved seam is needed.

Planned implementation phase: Separately approved transport/integration milestone, following the P2 transport-boundary work. Deferred hardware and interoperability gates remain open; no new P-number or implementation date is assigned.

Dependency boundaries: Own connection/framing, route constraints, backpressure and shutdown only. Pairing identity, resource grants, retries of physical actions and session authorization remain in their existing owners; no silent WAN fallback.

Existing implementation distinction: Existing Nearby/P2P-related behavior remains in transports/lan/network/ and application integrations. This dedicated package is not implemented and no existing code is moved here.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 33), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
