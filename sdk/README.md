# Future NearMitra public SDKs

**Status: RESERVED - NOT IMPLEMENTED.** The only planned public SDKs are `go/`, `python/` and `android/`, in **P9** after supported Core/UI contract stabilization. These are README-only reserved directories, not SDK implementations, language modules, packaging projects or CI targets.

SDKs will consume the same versioned service/protocol contracts and authoritative runtime policy, with compatible errors, cancellation and conformance fixtures. They must not duplicate identity, grants, sessions, networking policy or Core source. API surface, Android language/bridge and packaging remain unselected until P9 approval.

`third_party/mcp-go-sdk/` is an existing patched upstream dependency. `tests/compatibility/mcp-sdk-v1/` is an isolated historical-client test fixture. `integrations/cli/` and `examples/experiment-sdk/` are existing internal tooling/examples. None is the future public NearMitra SDK. No additional public Dart/JavaScript/Rust SDK is reserved.


See [the complete tree and module status](../docs/architecture/REPOSITORY_STRUCTURE.md) and [the governing target structure](../docs/governance/NearMitra_GitHub_Management.md).
