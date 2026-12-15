# USB transport boundary

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future approved USB host/accessory/class and USB serial integration, with explicit roles, framing, reconnect and exclusive-open behavior.

Planned implementation phase: Separately approved transport/integration milestone, following the P2 transport-boundary work. Deferred hardware and interoperability gates remain open; no new P-number or implementation date is assigned.

Dependency boundaries: Keep native drivers/permissions behind platform bindings and operation policy in the authoritative runtime. Preserve existing native admission/cleanup owners; no required debug mode, root or broad device access is introduced.

Existing implementation distinction: Selected serial clients already live in transports/nearbytransport/. A USB cable alone does not establish an interoperable app-to-app transport or implemented generic USB package.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 33), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
