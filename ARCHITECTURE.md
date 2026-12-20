# NearMitra architecture

NearMitra remains one repository with one application Go module (`nearmitra-windows-app`, minimum Go 1.25.0), an existing Flutter Android companion and the retained patched upstream MCP SDK module. The approved repository migration aligns actual implementations with the existing [master architecture](docs/architecture/NearMitra_Master_Architecture_v3_FINAL.md) and [GitHub management policy](docs/governance/NearMitra_GitHub_Management.md); it does not introduce a new architecture or additional public SDKs.

## Repository tree and reserved modules

The [complete tree and module status](docs/architecture/REPOSITORY_STRUCTURE.md) separates existing code from README-only future paths. The maintainer approved reserving `platform/{linux,macos,android,ios}`, `sdk/{go,python,android}`, `transports/{p2p,bluetooth,ble,usb}` and `providers/{camera,audio,screen,sensors}`. Every reserved module is **NOT IMPLEMENTED**, with purpose, planned phase and dependency boundaries in its README. `sdk/` is P9; other future port/integration milestones have no assigned number/date.

`apps/android/`, future `platform/android/` and future `sdk/android/` are different responsibilities. Existing P2P/media/sensor functionality stays in its current owners. Reservations add no source, module, dependency, registration, build or CI target and do not start P8/P9 or claim platform support. Protocol/extension/example/benchmark parent READMEs document planned responsibilities without inventing unnamed child paths.

## P8 preparation

15 December 2026: implementation is authorized incrementally, with current work
narrowed to the [original Home visual reconstruction](docs/development/P8_HOME_ORIGINAL_REVIEW.md).
The optional Windows preview reuses modular components/icons/lifecycle; the
existing functional UI stays the default. Other screens and partial P8-B work
remain held. Earlier plan-only statements in this section describe preparation.

Migration checkpoint `d848020` preserves parent `1832088`. The [P8 UI implementation plan](docs/P8_DYNAMIC_WINDOWS_UI_PLAN.md), [feature parity matrix](docs/development/P8_UI_FEATURE_PARITY.md) and [design-reference review](docs/architecture/P8_UI_DESIGN_REVIEW.md) are **proposals awaiting approval**. They retain the current desktop stack, private UI boundary, one authoritative Core and existing functional UI until replacement validation. New renderer/registry/workspace/in-app panels are not implemented; public SDKs, optional automation and native detachable windows remain separately gated. No successful regression rerun or source/build/CI change was made for planning.

## Boundaries

- `core/` owns portable domain values, rules and ports. It does not depend on graphical UI, concrete storage, native OS APIs, AI or a client integration.
- `runtime/` composes the existing authoritative resource, extension, local-authority and lifecycle owners. Startup, dispatch, cancellation and shutdown retain the same owners.
- `platform/` contains actual Windows bindings behind existing interfaces. `transports/`, `protocols/` and `providers/` hold implemented connection, contract and provider responsibilities; folder names do not imply support for unimplemented devices or operating systems.
- `apps/windows/` and `apps/android/` preserve existing applications. The Android application is a companion; it does not embed the Go runtime. Existing Windows graphical behavior is preserved, while the P8 dynamic UI framework remains unimplemented.
- `integrations/` contains current CLI/MCP/client tooling. Clients use the authoritative runtime and protocol interfaces rather than maintaining another grant/session/resource owner.
- `extensions/` and `examples/` contain real approved profiles and reproducible examples. The patched `third_party/mcp-go-sdk` is an upstream dependency; existing experiment tooling is not a NearMitra public SDK.

The independent Headless Core entry must exclude graphical UI, WAN/private initialization, discovery, transfer/ZIP, AI and native capture owners. Its compiled dependency graph and denied-route tests are acceptance gates. The existing combined desktop executable remains a separate compatibility target. MCP saved tools read that same runtime through protected same-user IPC; the existing capability tool retains its documented read-only metadata exception.

Authoritative requirements and current evidence are [the execution plan](docs/governance/NearMitra_Autonomous_Execution_Plan_v1.md), [P7 acceptance](docs/development/P7_INDEPENDENT_CORE_ACCEPTANCE.md), [risk register](docs/development/DEVELOPMENT_RISK_REGISTER.md) and [migration plan](docs/REPOSITORY_RESTRUCTURING_PLAN.md). The validated [package graph](docs/development/REPOSITORY_MIGRATION_GRAPH.md) and [path inventory](docs/development/REPOSITORY_MIGRATION_PATHS.tsv) record final implemented locations. Mixed legacy packages retain their real responsibilities; folder names do not imply new portability. The historical SDK 1.0 module under tests/compatibility is an isolated test fixture, absent from application dependency selection.

Do not interpret P7 closure or repository organization as completed Android identity migration, WAN deployment, universal hardware support, service/session-0 operation, public SDKs, P8 or release readiness. Preserve their explicit deferred/NOT RUN status.
