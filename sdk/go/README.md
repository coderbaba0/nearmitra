# NearMitra public Go SDK

**Status: RESERVED - NOT IMPLEMENTED.** README-only repository preparation, approved 14 December 2026. This directory contains no runnable package, SDK, provider or supported platform implementation.

Purpose and responsibility: Future typed Go client/provider ergonomics for the stable, versioned NearMitra service contract, including supported cancellation and error semantics.

Planned implementation phase: P9, after the supported Core, extension/runtime and P8 UI contracts stabilize. This reservation does not start P9, packaging, publication or SDK implementation.

Dependency boundaries: Consume reviewed public protocol/service contracts. Do not import private application UI or expose internal pointers; authorization, identity, grants and runtime lifecycle remain authoritative on the service/provider side.

Existing implementation distinction: third_party/mcp-go-sdk/ is an upstream MCP dependency; integrations/cli/ is existing internal client/tooling. Neither is this future public NearMitra SDK.

Build/CI participation: none. There is no source stub, module manifest, build configuration, provider registration or active CI/test target for this reservation. Adding implementation or dependencies requires separate approval and validation.

Basis: [GitHub management document](../../docs/governance/NearMitra_GitHub_Management.md) section 2 (target-tree line 38), [master architecture](../../docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md), and the [repository tree and module status](../../docs/architecture/REPOSITORY_STRUCTURE.md). The architecture specifies these responsibilities; this reservation does not change existing ownership.
