# Dedicated camera provider boundary

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future isolated camera capability/provider lifecycle and approved capture/stream operations.

Planned implementation phase: Separately approved provider/integration milestone using the existing Core and P5 extension seams. Phase number and schedule are unassigned; P8 UI work does not authorize provider implementation.

Dependency boundaries: Use runtime resource authorization, explicit OS consent, single session admission, bounded buffers and actual native completion. Opening a view or importing a descriptor must not activate a camera.

Existing implementation distinction: Existing camera/media behavior remains in providers/calling/, providers/streaming/, apps/windows/internal/ui/ and apps/android/. This dedicated package is NOT IMPLEMENTED; those working features are preserved.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 35), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
