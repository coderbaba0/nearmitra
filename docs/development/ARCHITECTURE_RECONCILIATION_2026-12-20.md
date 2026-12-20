# NearMitra architecture reconciliation - current status

**Status date:** 20 December 2026, Asia/Kolkata.

**Repository:** NearMitra, branch feature/p8-dynamic-ui.

**Reviewed HEAD:** 44ec166959ecaf81656062cad9ed64929f4e27b5.

**Document state:** source-backed reconciliation submitted for maintainer review.

**Authority:** the original platform vision remains unchanged. This document records implementation and remaining requirements; it does not approve implementation, migration, public SDK work or release.

## 1. Current assessment

NearMitra contains a working device-connectivity application, an independent but limited Windows Resource Core, and a substantial modular Windows UI. The original extensible, device-independent Physical AI platform is **PARTIALLY IMPLEMENTED**.

The most important missing foundations are a canonical production resource/provider registry, common authenticated device identity across existing integrations, platform-wide resource policy/session services, production Device Groups, general extension installation/isolation, and broader independent provider hosting. Public SDKs have not been implemented.

Existing P1, P4, P5 and P7 acceptances are valid for their expressly documented scopes. They do not establish completion of every requirement in the original Master Architecture. Their unimplemented broader requirements remain part of the platform scope.

The proposed P1 Production Resource Registry addresses a real gap. Before implementation approval, its design must settle namespace ownership, canonical live inventory, compatibility with the current external-adapter slot, and an atomic bridge to an actual operation owner. A new catalog displayed alongside the existing paths would not complete that integration.

### Review and preservation boundary

This report preserves the findings of the preceding read-only reconciliation. The seven requested primary documents and relevant M20-M27, P7 acceptance/approval, repository migration, P8 planning/parity/design and individual P8 review reports were read completely. Relevant current source and functional tests were inspected. The source/test evidence ledger is in section 5.

No tests, builds, application launches, hardware actions, network trials, dependency changes or Git publication were performed for this reconciliation or for saving this report. Existing recorded executions retain their actual source, toolchain and scenario epochs. Test counts, UI screen counts and successful compilation are not used as substitutes for functional evidence.

Only this new Markdown report is authorized by the current documentation request. Existing source, continuity files, package outputs, running application/preview, private data and Git staging/history are preserved. No completion claim below is a new physical or deployed acceptance receipt.

### Latest delivery checkpoint

The current development status records the 20 December feature-branch publication at the reviewed HEAD and the current private P8 Windows x64 test package:

- Package root: build/windows/testing/20261220-101900-edee36/NearMitra-P8-Windows-x64.
- EXE: NearMitra-P8-Test.exe.
- Transfer archive: build/windows/testing/20261220-101900-edee36/NearMitra-P8-Windows-x64.zip.
- Package entry/default/private-init, selected inputs, build metadata, negative loader and archive checks have recorded package-specific acceptance.
- Package/publication acceptance does not establish final P8, physical interoperability, broad platform readiness or release readiness.
- Current feature/package hosted CI is recorded as NOT RUN. Historical successful hosted gates belong to their earlier source epochs.

See [development status](DEVELOPMENT_STATUS.md) and [decisions DEV-241/242](DEVELOPMENT_DECISIONS.md). The earlier owner-reported LAN discovery observation is narrower than a controlled cross-device operation matrix and does not close that matrix.

## 2. Original roadmap versus execution-plan numbering

The [Master Architecture section 13](../architecture/NearMitra_Master_Architecture_v3_FINAL.md#13-ordered-development-roadmap-subject-to-audit) and [Autonomous Execution Plan section 5](../governance/NearMitra_Autonomous_Execution_Plan_v1.md#5-ordered-implementation-phases-and-exit-gates) use different phase numbering.

| Original Master phase | Execution Plan equivalent | Current reconciliation |
| --- | --- | --- |
| 0: M20 audit and ADRs | Preliminary audit; execution P0 adds security containment | Audit delivered; approved source containment implemented |
| 1: identity, registry, typed Resource Core | P1/M21 minimal extraction | Fixed-composition extraction accepted; production registry missing |
| 2: transport/protocol boundaries | P2/M22 | Selected authenticated metadata/transport paths implemented; broad integration incomplete |
| 3: storage | P3/M23 | Substantial Windows foundation implemented and tested |
| 4: policy, permissions, sessions, leases, groups | P4/M24 | Narrow production lifecycle mechanisms implemented; universal policy/session/group services incomplete |
| 5: extension runtime | P5/M25 | Configured providers and constrained composites implemented; general installation/isolation incomplete |
| 6: headless service and CLI | P6/M26 | Independent limited Windows composition implemented |
| 7: UI framework and window management | Mainly execution P8 | Modular framework implemented; complete in-app window acceptance outstanding |
| 8: dashboards, workspaces, templates, agent layout | Mainly execution P8 | Manual presentation workspaces implemented; agent layout interface deferred |
| 9: integration, security, stress, media/group validation | Partly execution P7, plus outstanding integration gates | Narrow Windows Core accepted; original broader validation remains outstanding |
| 10: public Go/Python/Android SDKs | Execution P9 | Not implemented; explicitly sequenced last |
| 11: complete developer documentation and foundation release | Execution P10 | Internal documentation exists; final public delivery incomplete |
| Future specialized applications | Optional future extensions | Outside immediate foundation implementation |

In the remainder of this report, P0-P10 refers to **Execution Plan numbering**. The original Master phase and section remain the requirement source. Original Master phase 11 is included because it maps to execution P10.

### Accepted scope is not a cancellation of the original requirement

- [P1 exit](MILESTONE_21_P1_EXIT_GATE.md) accepts a minimal fixed composition and expressly excludes a complete Kernel, general registry and headless service.
- [P4 exit](MILESTONE_24_P4_LIFECYCLE.md) accepts its source/automated scope; group behavior is explicitly test-only.
- [P5 exit](MILESTONE_25_P5_EXTENSIONS.md) accepts constrained profiles, runtime containment and a cached composite while retaining one desktop external pairing slot.
- [P7 acceptance sections 1 and 8](P7_INDEPENDENT_CORE_ACCEPTANCE.md) accept Independent Windows Headless Resource Core Readiness and retain named integration deferrals.
- [Current P8 status](DEVELOPMENT_STATUS.md) records page/native integration results without declaring final integrated P8 acceptance.

Historical STOP, IN_PROGRESS, no-implementation, old vet/race failure and following-screen hold entries must be read at their original epochs. Later explicitly approved corrections supersede them only within the stated scope. Later narrow acceptance must not erase the original broader platform obligations.

## 3. Actual implementation boundaries

| Boundary | Actual implementation | Limit |
| --- | --- | --- |
| Portable domain | core/resource, core/identity, core/storage/localfile | Contracts, query rules, admission and constrained composition; not a complete platform service |
| Runtime infrastructure | Local authority/ingress, lifecycle hosting, commands, extensions, history and diagnostics | Some packages contain portable logic; the supported executable composition remains Windows-specific |
| Independent Core | runtime/cmd/nearmitra-core -> runtime/resourcehost | Hosts supported extension/resource operations; excludes desktop discovery, transfer, WAN, native capture and several providers |
| Windows desktop | Existing Go composition, browser/native media and feature owners | Many working capabilities retain their specific desktop owners |
| Android | Existing Flutter/native companion under apps/android | Not an Android implementation of the same authoritative Resource Core |
| Linux/macOS | Portable-domain checks and reserved platform directories | No complete native runtime/provider port |
| Public SDKs | README reservations | No public NearMitra client/provider SDK implementation |

[The independent entry](../../runtime/cmd/nearmitra-core/main.go) defaults to the headless composition, uses the canonical CLI client and refuses a second runtime when an existing authority is available. This is real GUI-independent execution for the accepted subset.

[ResourceHost.WorkspacePorts](../../runtime/resourcehost/host.go) deliberately provides no discovered peers/phone provider, returns unhosted audio and does not inspect scale configuration or probe models. The host imports Windows IPC/store composition. Portable libraries and Linux compile checks do not establish a working Linux, macOS or Android production host.

The current domain ReadOnlyProvider returns numeric or Job status data. Camera, microphone, screen, sensors, native audio and AI do not all implement one common registration/admission/session architecture. Existing native implementations remain reusable through thin adapters; a rewrite is not justified.

## 4. Requirement-by-requirement reconciliation

### Reading the matrix

- **M** means the original [Master Architecture](../architecture/NearMitra_Master_Architecture_v3_FINAL.md).
- **A** means the [Autonomous Execution Plan](../governance/NearMitra_Autonomous_Execution_Plan_v1.md).
- **E0-E12** resolve to exact current source, functions, existing functional tests and acceptance reports in section 5.
- Each row includes its original functionality, actual reusable implementation, gap, prerequisites, acceptance condition and recommended phase.
- IMPLEMENTED AND VERIFIED applies to the stated supported source/functional boundary. It does not imply physical, deployed or universal-platform certification.
- EXPLICITLY DEFERRED means an explicit recorded scope/sequencing decision, not completion. Missing work is not relabelled deferred merely because it is difficult.

### P0 - containment and binding architectural constraints

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 0.1 - M sections 8/11; A P0: contain Android arbitrary-path exposure, preserve legitimate communication | IMPLEMENTED AND VERIFIED | StreamingService.init no longer starts the raw-path server; getFileStreamUrl explicitly refuses unsupported preview. E0 | Deployed APK verification separate. Preserve containment through Android integration. Phase: retain P0 gate; verify in Android integration |
| 0.2 - M section 8; A P0: exact Windows incoming media approval; absent UI cannot approve | IMPLEMENTED AND VERIFIED | Go owns request, exact scope, one-use approval, expiry, cancellation and live retirement. E0/E5 | Does not authenticate legacy peers or implement universal policy. Physical interop remains unverified. Phase: preserve P0; related identity/policy in P2/P4 |
| 0.3 - M sections 7/8/10; A P0: authenticated local ingress and bounded network ownership | IMPLEMENTED AND VERIFIED | SID/user bootstrap, sessions, Host/Origin/method/body gates and retained transport cleanup. E0/E7 | Same-user boundary is not executable/app attestation or a hard whole-process CPU/RAM bound. Phase: preserve existing infrastructure |
| 0.4 - M sections 0/4/15: local-first modular Go, no mandatory model/cloud/DB, preserve working behavior | IMPLEMENTED AND VERIFIED | Portable domain, limited independent host, injected ports and compatible facades. E1/E7/E10 | Apply continuously; these constraints do not establish completion of other services. Phase: all phases |

### P1 - Resource Kernel and production registry

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 1.1 - M sections 4/5; A P1: portable typed resource/provider contracts | PARTIALLY IMPLEMENTED | Capability, Observation, OperationRef, SnapshotQuery, ReadOnlyProvider, Workspace ports and typed errors. E1 | Mainly number/Job output; no general versioned capability-specific operation schemas. Depends on descriptor/operation evolution rules. Exit: extensible typed descriptors without per-device Kernel switches. Phase: P1, consumed by P4/P5 |
| 1.2 - M sections 4.1/5.1; A P1: canonical extensible live registry | NOT IMPLEMENTED | Workspace and Manager.Capabilities expose fixed/current observations; immutable catalog approves definitions. E1/E6 | Dynamic register/withdraw, independent instances, same-type resources and canonical lifecycle inventory missing. Depends on namespace/owner decisions. Exit: one live inventory actually consumed by production. Phase: proposed P1 |
| 1.3 - M section 5.1: stable device/provider/resource identities and exact refs | PARTIALLY IMPLEMENTED | Exact observation tuple plus selected-adapter incarnation/generation fences. E1/E3/E6 | No common stable resource identity across native, legacy and external providers. Exit: stable keys separated from runtime/provider/resource generations, tested restart/replacement/ABA. Phase: P1 plus minimum P2 identity semantics |
| 1.4 - M sections 5/6: separate descriptors, availability, observations and active sessions | PARTIALLY IMPLEMENTED | Existing typed saved values, attempts, stale/readiness and owner observations. E1/E2/E5 | Implemented feature by feature; common live descriptor/session model missing. Exit: catalog records cannot fabricate observations, authorization or active sessions. Phase: P1/P4 |
| 1.5 - M sections 5.2/10: inert cached queries, separate source/receipt times, honest errors | IMPLEMENTED AND VERIFIED | Workspace/cached MCP do not fetch providers; receipt-age and stale last-success rules exist. E1/E6/E7 | Preserve legacy source-time semantics; new integrations must uphold the same rules. Phase: mandatory regression gate throughout |
| 1.6 - M sections 5/15.1: common identity/lifecycle concepts across camera, mic, screen, sensor, audio and AI | PARTIALLY IMPLEMENTED | Shared primitives exist; working engines retain their owners. E2/E5/E8/E9 | Common registration/admission/session paths missing. Exit: thin wrappers register actual capabilities and delegate to existing implementations. Phase: P1/P4/P6; GPU/NPU execution outside immediate scope |

### P2 - identity, protocols and transports

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 2.1 - M sections 5/7/8/15.1: authenticated identity separate from route/name | PARTIALLY IMPLEMENTED | Pinned adapters, strict default-off mutual-TLS metadata and qualified legacy continuity. E3/E6 | Common legacy Windows/Android/WAN identity, rotation/recovery and trust migration incomplete. Exit: no route/claim grant or history inheritance; reviewed migration/interoperability. Phase: P2 before sensitive cross-device export |
| 2.2 - M sections 7/15.2: transport-independent operation semantics | PARTIALLY IMPLEMENTED | Strict constant metadata can use TCP, selected serial and RFCOMM streams. E3 | This is not generic camera/sensor/session operation transport. Depends on P1 refs and P4 authorization/session binding. Exit: same supported operation preserves semantics on approved channels. Phase: P2/P4 |
| 2.3 - M sections 0/7/15.2: preserve functional LAN and WAN policy | IMPLEMENTED AND VERIFIED | LAN discovery/chat/files/media and WAN pairing/presence/WebRTC chat/files have production paths and functional fixtures. E3/E9 | Full physical matrix and deployed WAN trust remain unverified; LAN identity is legacy. WAN resource export remains prohibited. Phase: preserve; P2/P7 integration |
| 2.4 - M section 15.2; A P2: selected serial/RFCOMM communication | IMPLEMENTED BUT UNVERIFIED | Actual Windows selected native clients and strict metadata CLI consumers, with retained cleanup. E3 | Real hardware interoperability unverified; applications do not supply the matching RFCOMM server counterpart. Exit: approved compatible service and actual selected-device trials. Phase: P2 integration |
| 2.5 - M section 15.2; A P2: BLE, USB and Wi-Fi Direct | PARTIALLY IMPLEMENTED | Android native Wi-Fi Direct exists; selected serial can serve compatible USB-serial devices. E3/E12 | Generic BLE GATT/USB host/accessory absent; Windows native Wi-Fi Direct incomplete. Exit: explicit role-specific implementation and physical interop without root/debug assumptions. Phase: staged P2 integrations |
| 2.6 - M sections 8/15.4; A P2: secure Android resource integration | EXPLICITLY DEFERRED | Existing companion preserved; native key/certificate compatibility research recorded. E3/E10 | Android identity/certificate integration and dependency decision held. Exit: approved implementation preserving strict identity and OS permissions, then interop. Phase: Android/P2 integration |

MQTT, CoAP, Modbus and ONVIF/RTSP remain named adapter directions, not implemented general drivers. Their roadmap/feasibility must remain visible. Each driver is separately scoped; the Kernel need not depend on all protocols. Bluetooth enumeration/bond metadata is not application authentication. Opening a selected serial port can physically affect hardware despite the metadata-only application payload.

### P3 - storage and credentials

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 3.1 - M sections 9/15.3; A P3: narrow repositories and recoverable publication | IMPLEMENTED AND VERIFIED | Windows retained revision/recovery owners, typed repositories and committed/noncommitted/uncertain outcomes. E4 | Bounded supported-file/native/fault scope; no universal power-loss or hostile-directory guarantee. Phase: reuse; add narrow repositories only for real new domain state |
| 3.2 - M sections 8/15.3: OS-backed secrets | PARTIALLY IMPLEMENTED | Adapter key/grant DPAPI and explicit AI-key immutable records/private refs. E4 | Legacy plaintext keys not automatically migrated; non-Windows stores and general cross-user/machine recovery incomplete. Exit: approved migration/recovery policy and platform implementations. Phase: P3/platform integration |
| 3.3 - M sections 10/15.3: retention/pagination/bounded storage | PARTIALLY IMPLEMENTED | Metadata ceilings, coherent history paging, bounded diagnostic logs and transfer-byte limits. E4 | Aggregate concurrent disk/archive metadata/entry accounting and reservation/reconciliation incomplete. Per-operation limits are not whole-disk quotas. Phase: P3/P7 desktop integration |
| 3.4 - M section 15.3: corruption/migration/restore must not silently regenerate trust | PARTIALLY IMPLEMENTED | Recovery barriers, corruption refusal, interrupted-process and original-path/same-user restore fixtures. E4 | General operator recovery/export, cross-account relocation, real-data migration and physical power-loss evidence incomplete. Exit: supported compatible cutover/restore procedures. Phase: P3/platform integration |
| 3.5 - M section 15.3; ADR-005: repositories first, evaluate storage engine | IMPLEMENTED AND VERIFIED | JSON measurements and SQLite trade-offs documented; replaceable repositories retained. E4 | SQLite is not a mandatory missing prerequisite. New engine needs demonstrated need, approval and migration evidence. Phase: conditional later storage decision |

The latest P3 report supersedes older schedule/log-policy deferrals. Approved recoverable relay schedules, pre-ON publication checks and bounded app/panic logs were subsequently implemented. Broader durable revocation and credential migration remain separate.

### P4 - permissions, sessions, concurrency and groups

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 4.1 - M sections 4.1/8; A P4: authoritative principal/resource/action policy | PARTIALLY IMPLEMENTED | Local sessions, media consent, adapter grants, Job approvals and AI/media preferences enforce specific scopes. E0/E5/E6 | No common platform resource-policy service or general app/agent principals. Depends on P1 refs/P2 identity. Exit: requester/provider enforcement through existing authority, no duplicate policy. Phase: P4 |
| 4.2 - M section 6: atomic exclusive/shared admission and actual cleanup | IMPLEMENTED AND VERIFIED | Portable admission used by WASAPI, adapter reads and bounded Ollama metadata. Cancel retains capacity until completion. E5 | Verified selected consumers, not a universal scheduler. Phase: reuse/integrate existing primitives |
| 4.3 - M sections 6/8: common sessions, leases, revocation and multiple clients | PARTIALLY IMPLEMENTED | Feature-specific sessions and exact-owner Stop/revoke; stale generation rejection. E5/E6/E7 | General SessionManager, persistent resource grants and live revoke coordinator absent. Depends on exact resources/identity. Exit: capacity/expiry/revoke/restart behavior per resource, actual teardown ownership. Phase: P4 |
| 4.4 - M sections 6/7: production Device Groups with independent member sessions | NOT IMPLEMENTED | Executable test-only required/optional, rollback, no-substitution and member-revoke fixtures over real admission. E8 | No production group CRUD/membership/admission service. Depends on independent refs/grants/sessions. Exit: actual group consumer passes those semantics through production owners. Phase: P4 |
| 4.5 - M sections 6/7: group timing and independent member controls | NOT IMPLEMENTED | Synthetic clock/window/offset/drift/jitter/phase and volume-authority fixtures. E8 | No timing service or measured synchronized cameras/speakers. Exit: real timing/control implementation and measured tolerance. Phase: group integration/P7 physical acceptance |

AdmissionDecision is a trusted supplied policy result, not a grant issuer or permission store. A local login token is not a whole-device/resource grant. Failed persistence can leave old disk grants; remote revocation can independently fail. Local Remove cannot certify universal durable revocation.

### P5 - extensions and provider lifecycle

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 5.1 - M sections 9/15.1; A P5: configuration-only new devices for supported semantics | IMPLEMENTED AND VERIFIED | Startup HTTP profiles map bounded numeric JSON through installed code; canonical config changes scope. E6 | Supported installed numeric HTTP semantics only. No arbitrary protocol/code guarantee. Phase: reuse as first registry operational integration |
| 5.2 - M section 15.1: independent programmable providers and multiple instances | PARTIALLY IMPLEMENTED | Standalone hosts, strict manifests, pinned TLS, provider ports and independent server grants. E6 | Novel definitions remain constrained; one desktop saved external slot. Depends on P1 inventory/P2 identity/P3 grants/P4 policy. Exit: independently authorized operational instances without core-specific edits. Phase: P5 |
| 5.3 - M section 15.1: import/install/init/ready/degraded/disable/uninstall plus isolation | PARTIALLY IMPLEMENTED | Current hosts implement bounded lifecycle, cancellation, panic/error containment and enabled-versus-observed state. E6/E7 | No general local package installer/uninstaller, OS sandbox, hard process-resource bounds or managed restart policy. Exit: validated provenance/packages/scoped access and lifecycle/isolation evidence. Phase: P5 |
| 5.4 - M sections 6/15.1: composite resources with independently authorized dependencies | PARTIALLY IMPLEMENTED | Production cached composite uses one saved bundled simulated-temperature source and installed pure processors; broader conformance is test-only. E6/E8 | General fresh multi-provider graph absent. Depends on refs/independent grants/sessions. Exit: production composition with explicit dependency authorization, failure and retained cleanup. Phase: P5 after P1/P4 |

Later P5 desktop-profile integration supersedes earlier server-only limitations. Startup-approved custom profiles can reach desktop/API -> pinned adapter -> upstream -> saved Workspace -> IPC/MCP. Same-PC demonstrations were sequential; two independent server fixtures do not establish multiple simultaneous desktop grant slots.

### P6 - independent runtime and supported platforms

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 6.1 - M section 16; A P6: independent runtime with CLI/MCP and no dashboard/model prerequisite | IMPLEMENTED AND VERIFIED | Independent Windows entry/ResourceHost, shared authority, canonical CLI and saved MCP. E7 | Accepted resource-only composition only. Preserve single-owner, denied-route and inert cached-query invariants. Phase: reuse |
| 6.2 - M sections 4/16: broad provider hosting and UI-independent policy | PARTIALLY IMPLEMENTED | Supported selected adapter operations run headlessly; unavailable browser-dependent work fails closed. E7 | Broad native/remote provider hosting missing. Depends on P1/P4 and OS constraints. Exit: supported permitted operations independent of dashboard ownership, typed denial when consent unavailable. Phase: P6 |
| 6.3 - M sections 0/4/15/16: heterogeneous OS bindings behind portable contracts | NOT IMPLEMENTED | Portable domain/runtime pieces and existing Android companion reusable. E1/E7/E12 | Complete Linux/macOS host ports and Android Resource Core integration absent. Exit: platform IPC/credentials/storage/provider implementations and on-platform conformance. Phase: platform integrations |

Headless independence does not bypass OS media consent, Android background restrictions or interactive desktop limitations. Earlier P6 UI-linkage and native vet/race blockers are historical; later P7 extraction and accepted validation determine current status.

### P7 - validation and original integration requirements

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 7.1 - M sections 10-12; revised A P7: independent Windows Core readiness | IMPLEMENTED AND VERIFIED | Actual host/client/IPC/TLS, native/fault storage, lifecycle, compatibility and exclusion boundaries accepted. E10 | Scope remains Independent Windows Headless Resource Core; not full platform certification. Phase: preserve accepted gates |
| 7.2 - M sections 10/11/15.6 and original phase 9: cross-device/media/transport/deployed acceptance | IMPLEMENTED BUT UNVERIFIED | Existing operation implementations, fixtures and operator packages provide a basis. E3/E9/E10 | Physical Windows/Android matrices, real media Stop, native transport and deployed backend trust unverified. Missing groups cannot yet be physically accepted. Phase: P7 integration as foundations become executable |
| 7.3 - M sections 10/11: meaningful measured scale/reliability | PARTIALLY IMPLEMENTED | Cached/admission/lifecycle workloads and actual supported host/client measurements exist. E10 | Injected projections do not prove dynamic production registry/distributed media capacity. Exit: measure actual new registry/provider/session paths and derive budgets. Phase: P7 per integration |

### P8 - dynamic UI, layouts and window management

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 8.1 - M section 17: separate schemas, safe trusted renderer/dispatcher | IMPLEMENTED AND VERIFIED | Modular schema/widget/renderer/action/lifetime components and current-owner adapters. E9 | Trusted built-ins are not external extension installation. Preserve backend authorization. Phase: reuse |
| 8.2 - M section 17.1: manual dashboards/workspaces/templates/persistence/undo | IMPLEMENTED AND VERIFIED | Actual geometry editing, named presentation workspaces, validated import/export, conflict handling and Apply to Home. E9 | Layout records are not executable projects or resource grants. Phase: preserve |
| 8.3 - M section 17: in-app window/docking lifetimes | PARTIALLY IMPLEMENTED | Dialogs, tabs, resizable layouts, floating assistant and page lifetimes. E9 | General docking/floating/minimize/maximize/restore acceptance incomplete. Native detachment/multi-monitor is separate feasibility work. Exit: integrated focus/geometry/lifetime/window evidence. Phase: P8 |
| 8.4 - M sections 17/17.1: declarative external contributions and approved agent layout mutation | EXPLICITLY DEFERRED | Safe schema/dispatcher/manual layout foundations. E9 | External contribution lifecycle and agent mutation interface absent. Depends on stable P1/P5 and explicit authority. Current read-only MCP cannot silently gain mutation. Phase: P8 integration |
| 8.5 - A P8 exit: existing-feature parity and final integrated acceptance | PARTIALLY IMPLEMENTED | Direct Camera/Audio/Chat/WAN work supersedes handoff-only reports. E9 | Frozen integrated parity, remaining existing-function inventory, in-app window and controlled production-default/legacy-retirement gates outstanding. IoT exclusion from one slice is not full IoT parity. Phase: P8 closure |

Resource Registry, Device Groups, Sessions and Tasks UI pages do not establish the missing general backend services. Node DOM doubles and synthetic browser media do not establish physical interoperability or full screen-reader certification.

### P9/P10 - final public delivery

| ID and original intended functionality | Classification | Actual implementation and reusable evidence | Missing work, dependencies, remaining acceptance and recommended phase |
| --- | --- | --- | --- |
| 9.1 - M sections 9/15.4/20; A P9: public Go/Python/Android client/provider SDKs | EXPLICITLY DEFERRED | Internal client/API/MCP contracts and fixtures reusable; public directories reserved. E7/E12 | Packages, provider-registration surface, cross-language conformance and real samples absent. Depends on stable supported resource/identity/policy/session/extension contracts. Phase: P9 |
| 9.2 - M sections 9/15.4: stable versioned public service contract | PARTIALLY IMPLEMENTED | Bounded v1 command/adapter/MCP contracts and compatibility fixtures. E3/E6/E7 | Internal runtime selection types and restricted operations are not a universal public discover/register/acquire/subscribe/stream API. Exit: reviewed supported contract and compatibility policy. Phase: stabilize before P9 freeze |
| 10.1 - M section 20; A P10: complete reproducible public developer documentation | PARTIALLY IMPLEMENTED | Extensive internal architecture/operational/acceptance documentation. E10/E12 | Final versioned API/provider/SDK guides, tested quickstarts and supported-platform matrix incomplete. Phase: P10; internal notes continue now |
| 10.2 - M sections 13/20; A P10: foundation release readiness | BLOCKED | Source checkpoints and private test artifacts exist | Broad foundations and integration acceptance remain open. Exit: supported functionality/risk disposition, verified examples and packaging/security matrix, then explicit release authorization. Phase: P10 |

## 5. Source, functions and existing functional evidence

These evidence bundles resolve the matrix references. Existing test declarations describe what is exercised; recorded reports establish which scenarios ran at which epoch. No test declaration is itself a new execution receipt.

### E0 - exposure containment and ingress

- Source: [Android StreamingService](../../apps/android/lib/services/streaming_service.dart), init/getFileStreamUrl; [Windows incoming media](../../apps/windows/internal/ui/incoming_media.go), offer/action/revoke; [local ingress](../../runtime/localingress/ingress.go), Wrap.
- Tests: [streaming_range_security_test.dart](../../apps/android/test/streaming_range_security_test.dart); [incoming_media_test.go](../../apps/windows/internal/ui/incoming_media_test.go), TestIncomingMediaAbsentUICannotUseBrowserPermissionOrLegacyTrust and TestIncomingMediaApprovalIsOneUseAndStoredScopeIsAuthoritative; existing ingress negative tests.
- Reports: [M20.1](MILESTONE_20_1_SECURITY_CONTAINMENT.md), [M20.2](MILESTONE_20_2_WINDOWS_MEDIA_AUTHORIZATION.md), [M20.3](MILESTONE_20_3_LOCAL_INGRESS.md), [M20.4](MILESTONE_20_4_TCP_CONTAINMENT.md).

### E1 - portable contracts, exact association and Workspace

- Source: [extension.go](../../core/resource/extension.go), Capability/Observation/SnapshotQuery; [provider.go](../../core/resource/provider.go), ReadOnlyProvider; [reference.go](../../core/resource/reference.go), OperationRef/ValidateObservationReference; [workspace_runtime.go](../../core/resource/workspace_runtime.go), NewWorkspace/Snapshot/Check/SelectPeer; [receipt.go](../../core/resource/receipt.go), ReceiptFresh.
- Tests: [extension_test.go](../../core/resource/extension_test.go), TestPortableResourceContractHasNoPlatformOrApplicationImports and TestSavedObservationRoundTripPreservesZeroAndStructuredAbsence; [reference_test.go](../../core/resource/reference_test.go), independent mismatch and delimiter-collision cases; [workspace_owner_copy_test.go](../../core/resource/workspace_owner_copy_test.go), TestWorkspaceCopyCachedSnapshotsDoNotReadProviders; [receipt_test.go](../../core/resource/receipt_test.go).
- Reports: M21 A-R and [P1 exit](MILESTONE_21_P1_EXIT_GATE.md). The namespace evidence covers the fixed composition, not dynamic global registration.

### E2 - real metadata and existing provider ports

- Source: [WASAPI discovery](../../platform/windows/windowsaudio/discovery_windows.go), Discover/ObserveWithEnumerator; [Ollama metadata](../../providers/ai/ollama_capability.go), DiscoverLocalOllama; [desktop Workspace composition](../../apps/windows/internal/ui/resource_workspace.go), workspacePorts.
- Tests: [discovery_windows_test.go](../../platform/windows/windowsaudio/discovery_windows_test.go), TestDiscoveryMetadataKeepsEndpointIdentityAndMutableDefault, TestDiscoveryEmptyAndFailureRemainDistinct and TestObserveWithEnumeratorHonorsPreCancellationWithoutNativeEntry.
- Limits: metadata/model presence does not establish capture/inference readiness. Native enumeration only checks cancellation before synchronous COM entry. [M21g](MILESTONE_21_G_SHARED_WINDOWS_AUDIO.md) records this actual shared provider boundary.

### E3 - identities and transports

- Source: [SPKI utility](../../core/identity/spki.go), FingerprintSPKI/ValidSPKIPin; [strict control protocol](../../protocols/nearbycontrol/protocol.go), windows.control.describe; [serial](../../transports/nearbytransport/serial_windows.go), DialSerial; [RFCOMM](../../transports/nearbytransport/rfcomm_windows.go), DialRFCOMM; [LAN discovery](../../transports/lan/network/discovery.go), broadcastLoop/ManualPairContext; [presence](../../transports/lan/network/presence.go), exchangePeerHelloContext.
- Tests: [control_test.go](../../protocols/nearbycontrol/control_test.go), TestControlActualDescribeUsesMutualKeysAndConstantMetadata, TestControlRejectsMissingReplacementExpiredAndUnsupportedPeers and TestControlClientCancellationAndNoPlaintextFallback; [nearby_identity_test.go](../../transports/lan/network/nearby_identity_test.go), TestDiscoveryAndHelloAreDifferentEvidence and TestTransferConfirmationRejectsOtherOccupantAndLateRoute; native serial/RFCOMM tests distinguish injected/native/hardware modes.
- Android source: [device_identity.dart](../../apps/android/lib/services/device_identity.dart), getId; [MainActivity.kt](../../apps/android/android/app/src/main/kotlin/com/farmitra/nearby/MainActivity.kt), native Wi-Fi Direct integration. Saved random app IDs and OS bonds do not establish authenticated resource identity.
- Report: M22 A-O and [P2 scoped checkpoint](MILESTONE_22_P2_SCOPED_CHECKPOINT.md). Its opening selected-RFCOMM implementation supersedes later historical absence text.

### E4 - storage, credentials and recovery

- Source: [localfile/store.go](../../core/storage/localfile/store.go), Store/WriteResult; [Windows native persistence](../../platform/windows/config/persistence_native_windows.go); [credentials/store.go](../../runtime/credentials/store.go), Stage/Resolve; [history.go](../../runtime/chat/history.go); [schedule_guarded.go](../../providers/iot/schedule_guarded.go); [diagnostic writer](../../runtime/diagnosticlog/writer.go).
- Tests: [persistence_native_windows_test.go](../../platform/windows/config/persistence_native_windows_test.go), protected creation/replacement/competing-owner cases; [ai_credentials_test.go](../../platform/windows/config/ai_credentials_test.go), TestCredentialConfigLegacyLoadAndOrdinarySavesDoNotMigrate and TestCredentialConfigFailedPublicationsKeepOldCredentialAndOrphans; [history_repository_test.go](../../runtime/chat/history_repository_test.go), TestHistoryRepositoryPublicationOutcomes; [profile_restore_windows_test.go](../../platform/windows/config/profile_restore_windows_test.go); [schedule_guarded_test.go](../../providers/iot/schedule_guarded_test.go), TestScheduleGuardedPreOnCommitFailureNeverActivates; [diagnostic native tests](../../runtime/diagnosticlog/file_windows_test.go).
- Report: [P3 storage](MILESTONE_23_P3_STORAGE.md), retaining actual corruption/interruption/disk-failure/native results and limits. Later P7/CI resolves specific historical native issues; old vet/race blockers in this report are not current blanket blockers.

### E5 - admission and event ownership

- Source: [admission.go](../../core/resource/admission.go), Acquire/Activate/RequestCancel/Release; [shared_admission.go](../../core/resource/shared_admission.go); [audio_admission.go](../../apps/windows/internal/ui/audio_admission.go), acquireSystemAudio; [stream_signal_journal.go](../../apps/windows/internal/ui/stream_signal_journal.go); existing incoming-media approval owner.
- Tests: [admission_test.go](../../core/resource/admission_test.go), TestAdmissionCancellationRetainsCapacityUntilCleanup and TestAdmissionStaleAndDuplicateCleanupCannotReleaseNewOwner; [shared_admission_test.go](../../core/resource/shared_admission_test.go), TestSharedAdmissionCancellationRetainsCapacityAndOldReleaseIsIsolated; [incoming_media_events_test.go](../../apps/windows/internal/ui/incoming_media_events_test.go), independent cursors and overflow/resync; [audio_admission_test.go](../../apps/windows/internal/ui/audio_admission_test.go).
- Report: [P4 lifecycle](MILESTONE_24_P4_LIFECYCLE.md). Native cleanup, events and actual call ownership are reusable; group drivers remain fixtures.

### E6 - approved definitions, profiles and selected operations

- Source: [local_adapter_catalog.go](../../runtime/extensions/local_adapter_catalog.go), NewLocalAdapterCatalog; [adapter_catalog.go](../../runtime/extensions/adapter_catalog.go), immutable approved metadata; [external_manager.go](../../runtime/extensions/external_manager.go), single config/state/epoch; [external_selection.go](../../runtime/extensions/external_selection.go), Selection/ReadSelected/RemoveSelected; [external_read_session.go](../../runtime/extensions/external_read_session.go), retained provider dispatch; [http_profile.go](../../runtime/extensions/http_profile.go), NewHTTPProfileAdapter/Read; [cached_composite.go](../../runtime/extensions/cached_composite.go), NewCachedCompositeAdapter/SelectCachedCompositeInput.
- Tests: [external_selection_test.go](../../runtime/extensions/external_selection_test.go), TestExternalSelectionRejectsEveryChangedFieldBeforeEffects, TestExternalSelectionReplacementAndSameKeyABA, TestExternalSelectionRejectsReconstructedOwner and TestExternalSelectionLabJobRequiresExistingApproval; [external_read_session_test.go](../../runtime/extensions/external_read_session_test.go), retained worker/failed revoke/late result; [local_profile_manager_test.go](../../runtime/extensions/local_profile_manager_test.go), TestLocalHTTPProfileManagerUsesPinnedReadsAndSavedWorkspace; [http_profile_session_test.go](../../runtime/extensions/http_profile_session_test.go), independent grant/provenance/config-change/revoke cases; [host_runtime_test.go](../../providers/adapterhost/host_runtime_test.go), actual TLS/restart/panic/cooperative/uncooperative cleanup.
- Report: [P5 extensions](MILESTONE_25_P5_EXTENSIONS.md). A separate process and panic containment do not establish an OS sandbox.

### E7 - independent runtime, CLI and MCP

- Source: [Core entry](../../runtime/cmd/nearmitra-core/main.go), run/defaults; [ResourceHost](../../runtime/resourcehost/host.go), New/WorkspacePorts/Run; [runtimehost](../../runtime/runtimehost/host.go), Start/Shutdown; [localauthority](../../runtime/localauthority/authority.go), ExchangeForPurpose/Authorized/Detach; [runtime command contract](../../protocols/runtimeapi/contract.go), DecodeRequest/SupportedOperation; [CLI client](../../integrations/cli/runtimeclient/client.go), Execute; [MCP schemas](../../integrations/mcp/tools.v1.json).
- Tests: [resourcehost/host_test.go](../../runtime/resourcehost/host_test.go), TestConstructorAndSavedReadsDoNotActivateProviders, TestHostCommandCompositionSharesCacheFenceAndCallerDetach and TestRunRootCancellationWaitsForItsServices; [isolation_windows_test.go](../../runtime/resourcehost/isolation_windows_test.go), TestHeadlessDeniesEntireDesktopRouteInventory; [runtimehost/host_test.go](../../runtime/runtimehost/host_test.go), partial-start/reverse-cleanup/blocked-work cases; existing command authority and actual MCP-child compatibility tests.
- Reports: [P6 headless](MILESTONE_26_P6_HEADLESS.md), especially final request-tail/closure sections; [P7 acceptance](P7_INDEPENDENT_CORE_ACCEPTANCE.md). The P6 checkpoint's UI linkage was superseded by later independent P7 entry extraction.
- MCP distinction: list_windows_capabilities retains explicit read-only local audio/Ollama metadata probes. The other saved tools do not acquire/fetch resources. This exception is not a universal cached-only tool claim.

### E8 - groups, composition and narrow scheduling

- Source: [group_conformance_test.go](../../core/resource/group_conformance_test.go) explicitly declares no production group service; [group_timing_control_test.go](../../core/resource/group_timing_control_test.go) explicitly uses synthetic timing; [composite.go](../../core/resource/composite.go), CompileComposite/Evaluate; [relay schedule](../../providers/iot/schedule.go), AddRelaySchedule/RunRelaySchedules/CancelRelaySchedule.
- Tests: TestGroupConformanceRequiredFailureRollbackRetainsPendingCleanup, TestGroupConformanceOldRoundCannotReleaseNewMemberSessions and TestGroupTimingConformanceKnownMeasurementsPassOnlySyntheticChecks; [composite_conformance_test.go](../../runtime/extensions/composite_conformance_test.go) is broader test-only multi-source composition; production cached composite lifecycle has separate tests.
- Reports: [P4](MILESTONE_24_P4_LIFECYCLE.md), [P5](MILESTONE_25_P5_EXTENSIONS.md), [Groups review](P8_GROUPS_ORIGINAL_REVIEW.md), [Tasks](P8_TASKS_WORKFLOWS_ORIGINAL_REVIEW.md), [Rules](P8_RULES_TRIGGERS_ORIGINAL_REVIEW.md), [Sessions](P8_SESSIONS_ORIGINAL_REVIEW.md).

### E9 - real UI framework, layouts and media owners

- Source: [widgets.js](../../apps/windows/internal/ui/web/framework/registry/widgets.js), register/seal; [dispatcher.js](../../apps/windows/internal/ui/web/framework/actions/dispatcher.js), dispatch; [schema contracts](../../apps/windows/internal/ui/web/framework/schema/contracts.js); [presentation workspaces](../../apps/windows/internal/ui/web/workspaces/presentation-workspaces.js); [camera-media.js](../../apps/windows/internal/ui/web/adapters/camera-media.js), start/stop/captureOperation/stopOperation; existing audio-media owner; [UI resource presenter](../../apps/windows/internal/ui/web/adapters/resource-registry.js), which explicitly creates no catalog, grant, provider or polling feed.
- Tests: adjacent framework schema/dispatcher/widget tests, layout/workspace tests and adapter camera-media/audio-media/session tests; isolated real-browser functional evidence in the corresponding screen reports.
- Reports: [P8 implementation plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md), [parity register](P8_UI_FEATURE_PARITY.md), [design review](../architecture/P8_UI_DESIGN_REVIEW.md), [native Chat/WAN integration](P8_NATIVE_CHAT_WAN_INTEGRATION.md), [Camera](P8_CAMERA_ORIGINAL_REVIEW.md), [Audio](P8_AUDIO_ORIGINAL_REVIEW.md), [Workspace](P8_WORKSPACE_ORIGINAL_REVIEW.md), and other dated P8 reviews.
- Final P8-H requires an integrated source epoch and existing-function inventory. Artifact-only P8-default overlays are not a controlled production default/legacy-retirement acceptance.

### E10 - accepted validation, migration and risk chronology

- [P7 acceptance](P7_INDEPENDENT_CORE_ACCEPTANCE.md), [P7 readiness milestone](MILESTONE_27_P7_CORE_READINESS.md), [pending approvals](P7_PENDING_APPROVALS.md), [risk register](DEVELOPMENT_RISK_REGISTER.md), [migration acceptance](REPOSITORY_MIGRATION_ACCEPTANCE.md), [checkpoint](REPOSITORY_MIGRATION_CHECKPOINT.md) and [graph](REPOSITORY_MIGRATION_GRAPH.md).
- These record actual native, loopback, source, synthetic, lifecycle, fault and client executions with explicit exclusions. Migration validates preservation and structure; moving files does not implement reserved platform features.
- Later native ACL/IPC/cancellation/ingress and hosted corrections supersede their historical current-failure headings. Current feature/package CI remains distinct from historical hosted acceptance.

### E11 - offline text and deferred attachments

- Source: [queued_text.go](../../runtime/chat/queued_text.go), InsertQueuedText/ClaimQueuedText; actual existing authenticated queue handlers and history/transport owners.
- Tests: [queued_text_test.go](../../runtime/chat/queued_text_test.go), TestClaimQueuedTextAdmitsOnlyOneConcurrentAttemptAndRetainsExactPayload and failed-save/context cases; Windows queue integration tests.
- [Attachment queue proposal](P8_OFFLINE_ATTACHMENT_QUEUE_PROPOSAL.md) remains proposal-only. Atomic saved-text attempt claims are not an attachment spool or an exactly-once remote delivery guarantee.

### E12 - reserved platforms/transports/public SDKs

- [Linux](../../platform/linux/README.md), [macOS](../../platform/macos/README.md), [Android platform port](../../platform/android/README.md), [BLE](../../transports/ble/README.md), [USB](../../transports/usb/README.md), [public Go SDK](../../sdk/go/README.md), [Python SDK](../../sdk/python/README.md), [Android SDK](../../sdk/android/README.md).
- These explicitly record reservations, not runnable implementations. Existing apps/android functionality is separate from the reserved native Resource Core port. Existing selected serial lives outside the generic USB reservation. The vendored MCP SDK is an upstream dependency, not a public NearMitra SDK.

## 6. Direct capability assessment

| Question | Current factual answer |
| --- | --- |
| Can developers dynamically register arbitrary resource types? | No general production API. Approved numeric HTTP/composite definitions can enter through explicit startup configuration |
| Can independent provider processes exist? | Yes, standalone hosts can run independently. The current desktop external manager has one saved pairing slot |
| Multiple resources of one type? | WASAPI enumerates distinct endpoints; this does not establish a universal registry or independent capture sessions |
| Common discover/select/acquire/share/release/revoke for every resource? | No. Relevant pieces exist in separate owners; shared admission has selected consumers |
| Multiple applications concurrently accessing authorized resources? | Multiple local clients can attach/read supported state. Actual operation sharing follows existing capacity/owner rules; no universal multi-app permission/session service |
| Multiple devices discovered simultaneously? | Yes; discovery caches multiple peers. Discovery is not authenticated enrollment |
| General multi-device resource groups? | No production implementation |
| Two cameras from different devices simultaneously through current Camera owner? | Not through its current single local/remote capture composition and busy/current-owner policy |
| Camera, microphone, screen and sensor concurrency? | Specific existing combinations can work; no general capacity-aware contract guarantees arbitrary combinations |
| Another device's AI model? | Existing Nearby AI can request a peer's configured AI service; it is a specific application protocol, not a generic remote compute lease |
| Another device's GPU/NPU? | No generic GPU/NPU execution/resource implementation |
| General scheduler/orchestration engine? | No. Real relay scheduling and narrow workflows exist; general distributed resource orchestration does not |
| Local extension import/install/execute? | No general package engine. Explicit installed-profile/standalone adapter paths exist within approved semantics |
| External dynamic UI code/widgets? | No arbitrary executable UI loader. Trusted built-in registry and safe schemas are real; general external contribution lifecycle incomplete |

### Permission scopes remain distinct

Same-user local API authority, incoming media consent, legacy saved media preferences, per-peer AI access, pinned adapter grants and WAN saved relationships are different scopes. Security UI reuse does not merge them into a universal permission engine. This is not a claim that these paths have no authorization; it means they are not all integrated into the target common architecture.

### Transport scope remains distinct

LAN discovery/manual pairing and application transport, strict authenticated constant metadata, WebRTC media/data, Android Wi-Fi Direct, serial and RFCOMM are actual mechanisms with different contracts. They are not interchangeable resource channels. BLE/generic USB reservations and PnP metadata do not implement communication. WAN remains chat/files only; its protection must not be generalized to every legacy LAN operation.

## 7. Original audit risks and ADR reconciliation

The [original M20 audit](../architecture/ARCHITECTURE_AUDIT_M20_2026-12-06.md) is historical evidence. Current [risk dispositions](DEVELOPMENT_RISK_REGISTER.md) and later accepted source epochs qualify it.

| Risk | Current disposition |
| --- | --- |
| R01 Android raw-path server | Source-contained; deployed APK verification separate |
| R02 implicit Windows capture | Exact Go approval path implemented; legacy remote identity and physical interop remain qualified |
| R03 legacy authentication | Broad authenticated identity migration deferred/incomplete |
| R04 legacy permissions | ID/IP grant migration and held Android strict integration remain outstanding |
| R05 local API authority | Supported same-user boundary/ingress implemented; no app attestation |
| R06 TCP availability/lifetime | Bounded ownership implemented; uncooperative native work remains pending |
| R07 storage/secrets | Guarded Windows foundation implemented; migration/recovery/platform and physical limits remain |
| R08 root lifecycle | Retained lifecycle and independent supported composition implemented; broad hosting separate |
| R09 provider lifecycle/isolation | Off-lock bounded dispatch/retirement implemented; general OS sandbox absent |
| R10 coupling | Accepted independent Core exists; desktop integrations and other OS hosts remain separate work |
| R11 events | Bounded current journals/isolation implemented; no universal resource event service |
| R12 scaling | Relevant measurements exist; no distributed/physical capacity certification |
| R13 observation correctness | Authoritative paths distinguish simulation/metadata/declaration; no physical/model accuracy certification |
| R14 race/aliasing | Later accepted toolchain/source/race corrections supersede old blocked/failed checkpoints |
| R15 archive/storage bounds | Core exclusion verified; desktop aggregate policy and historical H: transfer incident remain deferred/unresolved |
| R16 freshness | Local receipt-age handling implemented; no global clock policy |
| R17 WAN trust | Local remove is not durable remote/key revoke or protection against backend reimport |
| R18 native cancellation | Actual ownership retained; physical stopping/acknowledgment needs evidence |
| R19 target selection | Exact-target containment implemented; dispatch is not hardware acknowledgment |
| R20 history identity | Local attribution/collision fencing implemented; authenticated issuer migration outstanding |
| R21 privacy logs | Identified sinks contained; no global secrecy or historical scrub claim |

Later R22-R24 cover rendering, MCP fragmented-input performance and dependency/source attribution. Their accepted scoped dispositions preserve old failures and limitations. Isolated current P8 browser evidence supersedes older browser-NOT-RUN notes only for those fixtures; full deployed/accessibility certification remains separate.

| Original ADR | Reconciled result |
| --- | --- |
| ADR-M20-000 containment first | Approved source boundaries implemented; deployment separate |
| ADR-M20-001 incremental portable Core | Real portable extraction/independent composition; registry/provider breadth incomplete |
| ADR-M20-002 identity/route/permission separation | Implemented in selected strict paths; legacy migration incomplete |
| ADR-M20-003 separate presence/readiness/freshness/session | Useful actual contracts; consistent broad service model incomplete |
| ADR-M20-004 admission/lifecycle/events | Real reusable primitives/integrations; universal sessions/groups missing |
| ADR-M20-005 repositories before DB | Followed; no mandatory SQLite prerequisite |
| ADR-M20-006 validated providers/profiles | Implemented for constrained forms; general package lifecycle/isolation incomplete |
| ADR-M20-007 authoritative headless service | Achieved for accepted limited Windows host; broad hosting incomplete |
| ADR-M20-008 separate UI and SDKs last | Modular UI and sequencing preserved; final UI/public delivery outstanding |

The ADR file's original proposed status belongs to its drafting epoch. The Execution Plan accepted the architectural direction, without selecting every undecided technology or authorizing every future implementation. No evidence justifies rebuilding working components.

## 8. Proposed P1 Registry - review and prerequisites

**Verdict:** necessary next foundation, but revise the previous proposal before implementation approval. Its objects and new files are proposed, not existing source.

Sound elements include one portable canonical live registry in the existing composition; independent provider/resource identities; multiple instances and same-type resources; versioned typed operations; separate descriptors/observations/sessions; generation fencing; bounded lifecycle events; and inert metadata queries.

| Design issue | Required reconciliation |
| --- | --- |
| New registry-profile.json/NodeID | Do not assume another identity store is necessary. Decide a canonical namespace owner/identity port and distinguish legacy DeviceID, strict-control identity and adapter SPKI |
| Blind reuse of desktop DeviceID | Do not pull global desktop configuration initialization into the isolated headless entry merely to obtain an ID |
| Stable ID versus authentication | A local stable catalog ID may remain explicitly unauthenticated. Profile copies, routes and display claims cannot silently become authenticated physical-device membership |
| Stable record semantics | If a new persistent namespace is justified, define true absence, corruption refusal, copy/reset/replacement/rotation, writer ownership and recovery first |
| DefinitionCatalog versus live Registry | Retain immutable approved factory/schema metadata separately; canonical committed live descriptors/availability have one owner |
| Manager/Workspace compatibility | Existing managers retain credentials, grants, observations, private validation inputs and cleanup. Public live inventory must derive from canonical registration, not independently current mutable mirrors |
| Multiple entries versus multiple external grants | Registry maps do not remove ExternalManager's one-slot policy. Preserve compatibility slot; independent operational instances require concrete owner/store/grant separation |
| Registry ref versus action admission | Atomically compose current registry ref/generation with existing ExternalSelection and provider admission; no lookup-then-unconditional-Read race |
| Metadata-only proof | WASAPI enumeration proves actual metadata/multiple endpoints, not acquire/release/revoke/session integration |
| New API/service/purpose | Not presumed necessary. Use existing host/authority/command boundaries unless a concrete versioning/lifecycle reason requires an additional surface |
| Completion terminology | Catalog completion is not universal permissions/sessions/groups/extensions/headless completion. Map each remaining Master requirement explicitly |

### Prerequisites before a passive catalog

1. Canonical device/provider/resource namespace ownership and replacement semantics.
2. Descriptor identity, cosmetic revision and operation-invalidating generation rules.
3. Single live-inventory owner and compatibility-projection cutover.
4. V1 compatibility rules and separately versioned new descriptor contract where needed.
5. Trusted registration authority, input bounds, snapshot/event commit and resync semantics.

Full P2/P4 completion is not necessary before this local metadata foundation. Authentication must remain honestly classified.

### Prerequisites before operational access

1. Exact registry-ref/generation admission bridge under the actual operation owner's synchronization.
2. Existing pinned authentication, grants and Job approval remain authoritative; unsupported actions deny.
3. Capacity/cancellation/cleanup ownership retained until actual completion.
4. Withdrawal denies new work without claiming remote revocation or successful Stop.
5. Independent grant/storage/lifecycle design before claiming simultaneous paired external instances.

Unobserved v1 capability views intentionally have no observation SourceID. New descriptors may have stable resource IDs before an observation exists; compatibility must not fabricate observations or reinterpret legacy OperationRef fields. Publishing registry metadata must not refresh a saved observation's age.

### Production validation slice

Use complementary existing paths:

- **Primary operational path:** approved numeric HTTP profile -> AdapterServer -> pinned grant -> ExternalManager.ReadSelected -> upstream GET -> typed observation -> existing Workspace/CLI/MCP saved projection. Tests already exercise this production path with controlled HTTP/TLS endpoints. A real operator-approved sensor/endpoint is required for a physical claim.
- **Secondary native metadata path:** existing WASAPI Discover/ObserveWithEnumerator publishes real endpoint descriptors through the Desktop composition. Preserve endpoint identity versus mutable default metadata, unknown capture readiness and synchronous COM completion. Do not broaden the accepted default ResourceHost graph merely to demonstrate enumeration.

A production consumer must use the registry-resolved exact reference through an existing operation owner. Displaying an additional inventory next to an unchanged independent operation selection is insufficient.

### Required Registry acceptance invariants

- Duplicate stable keys reject safely; distinct instances/resources of the same type coexist.
- Register/delete/re-add/restart and late refreshes cannot reuse stale handles across runtime/provider/resource generations.
- Malformed/oversized reconciliation commits no partial descriptor/index/event state.
- No provider callbacks, device probes or external I/O under Registry locks.
- Snapshot revision and event cursor share a commit point; slow independent readers receive explicit resync on overflow.
- Cosmetic edits preserve valid operation bindings; owner/resource/operation replacement invalidates them.
- Registration/discovery/listing grants no access and starts no media/model/provider operation implicitly.
- Actual action admission rechecks current exact refs and existing authority; metadata is not a permission token.
- Withdrawal prevents new admissions while retaining pending cleanup under its existing owner.
- V1 HTTP/CLI/four MCP contracts and cached-only saved-query semantics remain compatible.
- Workspace/Manager/UI projections cannot resurrect withdrawn inventory or become competing owners.
- Portable Core and accepted headless dependency exclusions remain intact.

## 9. Dependency-ordered remaining implementation roadmap

This is a reconciliation of remaining work, not implementation authorization. Existing functioning behavior and accepted owners are preserved at every stage.

| Order | Remaining delivery | Dependencies and acceptance boundary |
| --- | --- | --- |
| 1 | Resolve namespace, descriptor/ref, owner and compatibility decisions | Minimum P1 prerequisites; preserve identity/grant owners |
| 2 | Production Resource Registry | Bounded dynamic registration/reconciliation, independent instances/resources, exact refs, availability/events; no implicit activation |
| 3 | Real production consumers | Numeric HTTP operation plus Desktop WASAPI inventory; canonical projections and atomic action fencing |
| 4 | Operational instance ownership/persistence | Independent grants/generations/stores; explicit old single-slot compatibility |
| 5 | Relevant P2/P4 identity/policy/session foundations | Principal/resource/action scope, provider-side enforcement, durable grant semantics, leases/revoke/cleanup and authorized data-plane binding |
| 6 | Incremental provider adapters | Existing camera/mic/screen/sensor/audio/AI engines delegate through common refs/contracts; no underlying rewrite |
| 7 | Extension package lifecycle/isolation | Stable registration/policy/sessions; validated install/config/lifecycle, scoped process access and failure isolation |
| 8 | Production groups and multi-resource composition | Independent authorized sessions; required/optional policy, rollback, member controls and timing boundaries |
| 9 | Platform/transport integration and broad headless hosting | Android identity decision; staged BLE/USB/native interoperability; Linux/macOS bindings; honest unsupported states |
| 10 | Original integration/security/performance closure | Actual new registry/provider/session workloads, physical matrices, desktop storage/archive residuals and deployed trust; preserve all failed/deferred receipts |
| 11 | Final P8 parity/window/contribution acceptance | Preserve functional UI; existing-feature inventory, in-app window lifetimes and final integrated/default gates |
| 12 | P9 public Go/Python/Android SDKs | Stable supported contract, shared cross-language conformance and working client/provider examples |
| 13 | P10 final docs/release readiness | Reproducible guides, support matrix, recovery/migration, risk disposition and explicit release approval |

Independent platform feasibility and validation can proceed alongside local foundation work when approved. Completing every optional protocol is not a prerequisite for a local catalog. Remote operations cannot bypass their identity/policy dependencies.

## 10. Mandatory foundations and optional future applications

### Mandatory remaining foundation obligations

- Canonical extensible provider/resource inventory and stable namespaced references.
- Honest trust levels and authenticated identity for sensitive remote access.
- Resource-specific operation policy and provider-side enforcement.
- Independent session/capacity/cleanup ownership and required revocation semantics.
- Production groups when delivering the specified multi-resource platform.
- Validated extension lifecycle/isolation and no-core-change provider integration.
- Independent supported provider/runtime/platform boundaries.
- Versioned client/provider contracts, compatibility and meaningful acceptance.
- Final supported public SDKs and reproducible developer documentation.

### Optional advanced applications under Master section 18

- Distributed GPU/NPU execution, robotics and distributed compute jobs.
- Data Studio, datasets, connector packs and Big Data integration.
- General autonomous agents, memory and model studios.
- Conditional CCTV/AI analytics and specialized industrial studios.
- OS virtual devices, kernel drivers and other separately scoped platform extensions.

Existing relay/AI/media/replay functionality remains protected. It need not be converted into a general orchestration engine during P1. GPU/NPU execution is not an immediate P1 or public-SDK prerequisite.

## 11. Source-document snapshot and review state

Primary document hashes were checked at the end of the read-only reconciliation. They identify the reviewed documentary epoch, not a new application-test epoch.

| Document | SHA256 |
| --- | --- |
| NearMitra_Master_Architecture_v3_FINAL.md | c77028e21e0c5390fc194b4b5e91d61548b132a41d5ca61ae175522e0250dde6 |
| ARCHITECTURE_AUDIT_M20_2026-12-06.md | 3a2662ca272f539b13b01641b7034e8fa229c1e3592a1614edbd8d0a9024565c |
| ARCHITECTURE_ADRS_M20_2026-12-06.md | 70ddfb021966fda772b721472be1d8536e34c7e1ef110a7ad910973b08195608 |
| NearMitra_Autonomous_Execution_Plan_v1.md | 924b2e5512d798d06cf7af2c90edba370408e6f461e013a626ed33f4d94b83cf |
| DEVELOPMENT_STATUS.md | a45e3ea7d034e1c5bd28add420ae2f15e4814e6f3e3dbe22bdb5e6bbea699609 |
| DEVELOPMENT_DECISIONS.md | 7293f341667a51a64b56550053bd2756de2e1c2b520cb5143ef9290329a9e054 |
| DEVELOPMENT_RISK_REGISTER.md | 950b14a1dc8494e8200d2aaeb8184eca35939b5c8d7b1d6af78728e911bf37e0 |

Read coverage includes all M20 containment reports, M21 A-R/exit, M22 A-O/scoped checkpoint, M23-M27, P7 acceptance/approvals, migration acceptance/checkpoint/graph, P8 plan/parity/design and individual P8 review/native integration reports. Audit checklists/research references in Master sections 11/12/14/15.5/15.6/19/21/22 are distinguished from implemented runtime features; referenced research does not establish dependency adoption or standards compliance.

The recommended next decision is review of a revised, bounded P1 Registry design with the prerequisites in section 8. Public SDK implementation remains held. Original outstanding platform requirements retain their scope; no implementation, commit, push, merge or release is approved by this report.
