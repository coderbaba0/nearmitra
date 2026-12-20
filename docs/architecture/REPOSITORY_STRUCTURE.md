# Repository structure and module status

## Current direct Audio scope, 17 December 2026

Audio page widgets now operate existing call/native/wireless/audio/signaling engines
through private frontend adapters, directly inside P8. No new backend implementation
is added to reserved providers/audio; it stays README-only/NOT IMPLEMENTED. Default
UI/Core and existing engines stay. See [direct Audio review](../development/P8_AUDIO_ORIGINAL_REVIEW.md).
Earlier inventories and handoff checkpoints below retain their historical scope.

## Current P8 source scope, 17 December 2026

The final CONNECT original, Audio and Calls, has actual modular page files under
apps/windows/internal/ui/web/pages/connect/audio and a private frontend adapter.
Its seven trusted widgets reuse the existing runtime/feed/consent and explicit
original call/audio owners. This UI page does not implement reserved providers/audio,
which stays README-only/NOT IMPLEMENTED. Home/Devices/Groups/Chat/Camera/default UI
and Core remain. No additional backend, platform binding, SDK, dependency or CI
target is introduced. See [Audio review](../development/P8_AUDIO_ORIGINAL_REVIEW.md).
Current visual review is pending; earlier source inventories below are historical.

## Current P8 source scope, 16 December 2026

Dynamic Windows Home, Devices, Device Groups and Chat/Files are preserved under
apps/windows/internal/ui/web. The current authorized original is Camera and Screen:
its camera page modules reuse the trusted registry/schema/layout, shared runtime
feed and explicit original media controllers. This UI directory is distinct from
reserved providers/camera, which remains README-only/NOT IMPLEMENTED. No additional
backend, platform binding, public SDK, dependency or CI target is introduced.
See [Camera review](../development/P8_CAMERA_ORIGINAL_REVIEW.md). The directory tree
records actual module directories; partial P8 tags do not imply release acceptance.
Earlier migration inventories below retain their original dated scope.

## Latest approved cleanup and P8 authority, 15 December 2026

Legacy root cleanup passed its affected gates: design references now live in
docs/design/windows, compatibility entries in tests/compatibility/legacy-windows,
fixed local outputs in ignored build/windows/current, protected artifacts in
ignored build/legacy-local. No source/private data was deleted. P8-A through H
are approved incrementally under apps/windows/internal/ui/web using the modular
boundaries in the P8 plan. The older UI remains active until replacement gates
pass. Future platform/SDK/transport/provider reservations remain README-only;
P8 authorization does not implement them. No push/merge/release/P9 is authorized.

14 December 2026. **README-only future paths approved; implementation NOT AUTHORIZED.** The validated migration remains the implemented baseline. The latest maintainer explicitly permits missing architecture directories to be reserved with honest status documentation, superseding the earlier prohibition on placeholder folders only for these README-only reservations.

Sources of truth: [original GitHub management document](../governance/NearMitra_GitHub_Management.md#2-target-monorepo-and-dependency-boundaries), [master architecture](NearMitra_Master_Architecture_v3_FINAL.md), [execution plan](../governance/NearMitra_Autonomous_Execution_Plan_v1.md), [migration acceptance](../development/REPOSITORY_MIGRATION_ACCEPTANCE.md). Original policy/master and all completed validation receipts remain unchanged. Directory presence does not imply runtime support, protocol compatibility, device access or test PASS.

## Latest acceptance and checkpoint authority

14 December 2026. The maintainer accepts the completed migration, these README-only reservations and existing local validation, and authorizes the reviewed final LOCAL migration checkpoint preserving1832088/history. See [checkpoint scope](../development/REPOSITORY_MIGRATION_CHECKPOINT.md). After checkpoint verification, only read-only P8 preparation/planning is approved; UI/platform/SDK implementation, push and release remain held. The earlier no-commit preparation wording below is historical, superseded only for this explicitly approved checkpoint. Reserved paths still contain no code or build/CI targets.

## Complete architectural tree

`[R]` means **RESERVED - NOT IMPLEMENTED**, README only and absent from build/test package selection. Other entries identify existing code/data/docs with their recorded limitations, not universal support. The [complete public directory inventory](REPOSITORY_DIRECTORY_TREE.txt) expands every source/test/asset directory. Ignored private files, build outputs, caches and retained old local artifacts are excluded from that inventory.

```text
nearmitra/
|-- .github/                  existing six nonrelease workflows and templates
|-- apps/
|   |-- android/             existing Flutter app, native Android, assets/tests
|   |   `-- packages/notification_reply_bridge/
|   `-- windows/             existing desktop main/resources and installer
|       `-- internal/ui/     existing private UI; P8 framework not started
|-- core/
|   |-- identity/
|   |-- resource/
|   `-- storage/localfile/   portable byte-storage ports
|-- runtime/
|   |-- cmd/nearmitra-core/  existing independent headless entry
|   |-- resourcehost/        authoritative composition
|   |-- runtimehost/         startup/rollback/shutdown owner
|   |-- runtimecontrol/      command dispatch and replay fence
|   |-- extensionhost/
|   |-- extensions/
|   |-- localapi/
|   |-- localauthority/
|   |-- localingress/
|   |-- localserver/
|   |-- runtimeoptions/
|   |-- credentials/
|   |-- diagnosticlog/
|   |-- pollcache/
|   `-- chat/                existing legacy conversation integration
|-- platform/
|   |-- windows/
|   |   |-- audioipc/
|   |   |-- config/
|   |   |-- usersecret/
|   |   `-- windowsaudio/
|   |-- linux/               [R]
|   |-- macos/               [R]
|   |-- android/             [R] native binding boundary, not Flutter app
|   `-- ios/                 [R]
|-- transports/
|   |-- lan/network/         existing discovery/routing integration
|   |-- lan/transfer/        existing legacy transfer, outside Core
|   |-- nearbytransport/    existing selected RFCOMM/serial clients
|   |-- wan/                existing integration, outside Core
|   |-- p2p/                [R] dedicated package; existing behavior retained
|   |-- bluetooth/          [R] dedicated Classic boundary
|   |-- ble/                [R]
|   `-- usb/                [R] generic USB boundary, not existing serial owner
|-- protocols/
|   |-- runtimeapi/
|   |-- nearbycontrol/
|   `-- models/             existing legacy contracts
|-- providers/
|   |-- adapterhost/
|   |-- ai/
|   |-- calling/
|   |-- capabilities/
|   |-- iot/
|   |-- streaming/
|   |-- camera/             [R] related existing features stay in old owners
|   |-- audio/              [R]
|   |-- screen/             [R]
|   `-- sensors/            [R]
|-- integrations/
|   |-- cli/                existing runtime client and internal experiment tooling
|   |-- mcp/                existing four-tool server
|   `-- agentconnections/
|-- sdk/                    [R] public SDK parent, P9 only
|   |-- go/                 [R]
|   |-- python/             [R]
|   `-- android/            [R] API language/Flutter bridge undecided
|-- extensions/
|   |-- http-profiles/      existing profiles
|   `-- composites/         existing profiles
|-- examples/
|   |-- http-adapter-simulator/
|   |-- lab-adapter/
|   `-- experiment-sdk/     existing internal Python/CSV examples, not public SDK
|-- tests/compatibility/     mcp-sdk-v1 client fixture and legacy-windows forwards
|-- benchmarks/mcp/         existing explicit synthetic diagnostic
|-- scripts/                existing CI/Windows/test helpers
|-- docs/                   architecture, governance, development and guides
|-- third_party/            existing local MCP dependency and notices
|-- config/                 existing public example/emulator configuration
|-- screenshot/             existing documentation media
`-- go.mod, go.sum, README.md, LICENSE, ARCHITECTURE.md, CONTRIBUTING.md,
    SECURITY.md, CODE_OF_CONDUCT.md, ROADMAP.md, CHANGELOG.md, AGENTS.md
```

## Reserved module register

Every path below has its own README covering purpose, responsibility, planned phase, dependencies and NOT IMPLEMENTED status. There are **15 reserved leaf directories**, plus the reserved `sdk/` parent overview. No source stubs, modules, schemas, dependency manifests, registrations or build/CI configuration were added.

| Reserved path | Responsibility | Planned phase / approval |
| --- | --- | --- |
| `platform/linux/` | Linux OS-facing ports behind Core interfaces | Separate future platform milestone, number/date unassigned |
| `platform/macos/` | macOS native ports/consent/credentials | Separate future platform milestone, number/date unassigned |
| `platform/android/` | Native Android lifecycle/permissions/storage bindings | Separate future integration milestone; model undecided |
| `platform/ios/` | iOS native ports and lifecycle feasibility | Separate future platform milestone, number/date unassigned |
| `sdk/go/` | Public Go typed clients/providers | P9, separately approved implementation |
| `sdk/python/` | Public Python typed/async clients/providers | P9, separately approved implementation |
| `sdk/android/` | Public lifecycle-aware Android API | P9; Kotlin/Java/Flutter bridge undecided |
| `transports/p2p/` | Dedicated P2P connection/framing boundary | Separate integration milestone after P2 boundary work |
| `transports/bluetooth/` | Dedicated Bluetooth Classic channel boundary | Separate integration/hardware milestone |
| `transports/ble/` | BLE GATT roles/characteristic channels | Separate integration/hardware milestone |
| `transports/usb/` | Approved host/accessory/class/serial boundaries | Separate integration/hardware milestone |
| `providers/camera/` | Dedicated camera capability/lifecycle owner binding | Separate integration using existing P5 extension seams |
| `providers/audio/` | Dedicated audio capability/lifecycle owner binding | Separate integration using existing P5 extension seams |
| `providers/screen/` | Dedicated screen capability/consent binding | Separate integration using existing P5 extension seams |
| `providers/sensors/` | Dedicated typed sensor adapters | Separate integration using existing P5 extension seams |

P2/P5 references identify the established boundary/extension direction; they do not reopen those phases or approve device work. No future platform milestone is relabeled P8. Existing camera/audio/sensor/P2P/RFCOMM functionality elsewhere is preserved; NOT IMPLEMENTED describes these dedicated packages.

## Existing modules and unassigned future paths

| Area | Existing implementation / responsibility | Future status |
| --- | --- | --- |
| Core/runtime | Actual packages above; one resource/extension/authority/session/lifecycle owner | Remains the authoritative supported Core; no duplication |
| Applications | `apps/windows`, complete `apps/android` companion | P8 dynamic UI NOT STARTED; no other app path assigned |
| Protocols | `runtimeapi`, `nearbycontrol`, legacy `models`; goldens beside owners | Schema/control/compatibility responsibilities are planned, but no additional literal child directory names were prescribed |
| Extensions | Existing HTTP/composite profiles; engine in `runtime/extensions` | Advanced Data Studio/connector/vision/AI/robotics categories are optional backlog, not approved new folder names or implementations |
| Examples | Existing simulator/lab/internal experiment samples | P9 SDK examples and future integration samples await actual contracts and approved path choices |
| Benchmarks | Existing `mcp` maximum-fragment diagnostic; original P7 evidence retained | Scale/soak/multimedia scenarios are descriptions, not missing prescribed child directories or achieved capacity |
| MCP dependency | `third_party/mcp-go-sdk` exact local upstream patch | Distinct from `sdk/`; no new public SDK implementation |
| Compatibility fixture | `tests/compatibility/mcp-sdk-v1` isolated old client | Existing test-only dependency exposure remains qualified |
| CI | Six existing nonrelease workflows | Hosted CI NOT RUN; no jobs, path selectors or build inputs added for reservations |

The management document's provider category names are used directly as reserved leaf names. Its schema/control/extension/scenario prose and the master architecture's logical diagrams do not prescribe a new folder for every noun. Parent READMEs explain those areas without inventing unapproved taxonomy.

## Dependency and validation boundaries

Core remains free from UI/native/provider implementations. Future platform implementations sit behind existing ports; runtime composes them. Transports own channels, protocols own semantics and providers use authoritative policy/admission/lifecycle. Future SDKs consume the same versioned service contract and never replace grants, identity or session authorities. Android app, native platform binding and public Android SDK are separate roles.

This change is Markdown/tree documentation only. Reserved directories contain only README.md and add no Go/Dart/JavaScript package, module manifest, build config, registration or CI target. Metadata-only discovery **PASS** on approved Go 1.26.12 and exact 1.25.0: both retain the same 44 application packages and identical before/after dependency graphs for each compiler. Different standard-library closures across compiler versions are not compared as if they were one build. No full application regression, race, hardware, browser or hosted CI result is newly claimed for README creation. Completed migration tests remain historical PASS on their frozen source epoch.

The initial minimum-compiler discovery stopped on sandbox AccessDenied to the existing shared Go cache, before source edits. That receipt is retained; the authorized normal-cache run then passed without ACL, dependency or global-environment changes. A generated Python bytecode file from the local discovery helper was caught by the source guard, removed as an exact owned file, and bytecode generation disabled in that ignored helper. The final public-source guard passes. Neither preparation failure is relabeled as an application test PASS.

Evidence and selective rollback: `build/repository-migration-20261214/reserved-structure/`. Verify this slice's after hashes; restore only matching owned document beforecopies or remove only its unchanged new README/tree files. Preserve the staged migration index, original policies, P7 reports, raw failures/deferrals, user files and later edits. No commit, push, history rewrite, platform/SDK implementation, P8 or release action is authorized.
