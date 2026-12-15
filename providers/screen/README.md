# Dedicated screen provider boundary

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future isolated screen capability and explicitly consented capture/stream provider integration.

Planned implementation phase: Separately approved provider/integration milestone using the existing Core and P5 extension seams. Phase number and schedule are unassigned; P8 UI work does not authorize provider implementation.

Dependency boundaries: Use authoritative runtime policy and OS consent. Do not require UI inside Core, bypass desktop/session restrictions or silently turn a headless request into capture. Preserve bounded stream and shutdown ownership.

Existing implementation distinction: Existing screen-sharing/media behavior stays in current application/provider code. This dedicated package does not exist as an executable implementation.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 35), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
