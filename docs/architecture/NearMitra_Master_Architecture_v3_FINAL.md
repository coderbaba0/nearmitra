# NearMitra — Master Architecture & Development Specification
## Milestone 20 onward: Resource Kernel, Headless Runtime, Extensible UI and SDK

**Document version:** 3.0 FINAL PLANNING BASELINE | **Updated / start:** 6 December 2026  
**Status:** Maintainer requirements and proposed engineering plan — not an implementation report. Supersedes v1/v2. Final architectural decisions remain subject to repository evidence and approval.  
**Audience:** NearMitra maintainers, Codex / coding agents, SDK and adapter developers

---

## 0. Binding project decisions (latest)

- Core first. Keep NearMitra local-first, lightweight, modular, independently executable and usable without UI or any AI model. Existing working features are protected.
- A user-space Go Resource Kernel is the current direction; no mandatory OS-kernel changes, cloud, specific database, AI model or transport. Use replaceable adapters at meaningful boundaries, not speculative abstraction everywhere.
- New device models on supported protocols should be configuration-driven where expressible; new protocols or genuinely new semantics may require isolated extensions, not routine core edits.
- Include Bluetooth Classic, BLE, USB and USB Serial in the connectivity design; verify existing support and feasibility before implementation. Keep existing WAN limited to chat/file transfer unless explicitly changed.
- Local persistence through storage interfaces; SQLite is a candidate, not an imposed backend. Keep application state separate from extension datasets and media.
- The headless service is authoritative. Desktop UI, CLI, MCP, local/external agents and future SDKs are clients or adapters, not prerequisites. No GUI-dependent security decisions.
- A separate extensible UI framework serves the whole application, not just Home: design tokens, reusable components, schema-driven views, windows/dialogs, custom dashboards, templates, manual and agent-driven layout configuration. AI chat is floating and collapsed by default, resizable when opened; use flat dark navy surfaces without per-card gradients.
- Advanced data analytics, Big Data, device behaviour research, conditional CCTV/AI capture, IoT studios, robotics, compute and offline Agentic AI are optional future extensions; do not build them now or couple them to the kernel.
- **Public SDKs and complete developer documentation are the final foundational delivery phase, after core, extension runtime, headless runtime, UI and integration/security/performance stabilization. Only Go, Python and Android SDKs.** Internal contracts, fixtures, ADRs and maintenance notes are designed and maintained from day one. Existing SDK-like code remains supported during migration; no new public SDK packaging now.
- Milestone 20 today is read-only audit/design plus documentation, followed by approval. Later phase numbers are proposed, not completed work or guaranteed dates.

## 1. Purpose and scope

NearMitra is evolving from an Android–Windows device-sharing application into a local-first distributed resource runtime for applications and Physical AI. Its long-term purpose is to make trusted hardware and software capabilities discoverable, usable and composable across heterogeneous devices.

Milestone 20 is an **architecture review and design milestone**, not a feature release or a rewrite. Establish what the current system actually does, preserve working behavior, identify scalability/security risks, and define stable contracts before implementing multi-device orchestration.

**Primary decision:** Keep the existing Go core and platform integrations unless repository evidence demonstrates a specific need to change them. The term Resource Kernel means a user-space runtime, not a replacement for the Windows/Linux/Android OS kernel. NearMitra must not require root or kernel drivers for its existing application-level capabilities. OS-level virtual devices are a separate future project.

### Non-goals for this milestone

- No wholesale rewrite, framework migration, or new network protocol without evidence and approval.
- No new camera, audio group, GPU offloading, robot control or autonomous AI feature implementation.
- No broad schema or public API break; no removal of working functionality.
- No arbitrary command execution, unrestricted agent access, or new cloud dependency.
- No claim of production scalability based on simulations alone.

## 2. Starting baseline — reported, not independently audited

The most recent development report says Milestone 19 completed the Lab Job Status adapter using existing authenticated discovery/pairing and read-only protocol. The reported baseline includes:

| Area | Reported capability / checkpoint |
|---|---|
| Legacy communication | Android–Windows camera/mic/speaker and screen sharing, calls, chat, file transfer, NFC, proximity, flashlight; WAN restricted to chat and file transfer |
| Trust and discovery | Device discovery, authenticated pairing, revoke, same-name identity/replacement rejection |
| Resources | Shared capability registry, resource workspace, saved resource results, Windows audio discovery and reported mobile/scale/camera workflows |
| Extensions | Versioned extension contract, enabled/disabled persistence, built-in and external temperature simulators |
| Milestone 19 | Python sample running → completed on explicit Read; failed reads retain stale prior result and surface latest error separately |
| MCP and Agent | Read-only integration and cached result access without extra adapter requests |
| Verification | Go tests, 243 JavaScript tests, desktop/MCP/adapter builds and git diff --check reported passing |

These are checkpoints from prior project updates, not a fresh checkout or code audit. The agent must verify names, paths, counts and actual behavior against the repository. Physical cross-machine LAN/P2P testing and multi-device streaming remain unverified in this document; identify any other incomplete work. Do not treat planned features as existing capabilities.

## 3. Milestone 20 deliverables

1. Repository inventory and current architecture map, with concrete source paths and symbols.
2. Resource and session lifecycle diagrams for current behavior; separate proposed diagrams.
3. Dependency, concurrency, security, performance and failure-mode audit with reproducible evidence.
4. Proposed minimal core contracts, versioning rules, SDK boundary and protocol specification.
5. Baseline benchmark and regression test report (or precise blocked/untested cases).
6. Prioritized architecture decisions and small, reversible implementation milestones, with migration and rollback plan.

The default output is documentation only. Do not modify production source, dependencies, build configuration, generated assets or user settings during the audit. Temporary test artifacts must remain outside tracked source or be clearly isolated. Any code changes require a separately approved implementation task.

## 4. Target architecture (proposal)

```text
 Applications / Flutter UI / Desktop UI / third-party clients
                         |
                SDK and MCP adapters
                         |
              Stable resource service API
                         |
   +---------------- Resource Kernel ----------------+
   | Identity & Trust     | Capability Registry       |
   | Policy / Consent     | Resource Lifecycle        |
   | Session & Leases     | Event and Health Services |
   | Admission / Quotas   | Optional Orchestration    |
   +-------------------------------------------------+
                |                         |
         Control transport         Data plane
       discovery / requests      streams / bulk data
                |                         |
   Native providers / external adapters / remote peers
       Android | Windows | future Linux / IoT / AI
```

The diagram describes logical responsibilities, not mandatory packages or separate processes. Prefer a modular monolith first. Split processes only where isolation, platform constraints or measurable scale justify it. Each peer may provide and consume capabilities. A local coordinator may coordinate a group without being a permanent central server. No global resource catalog or full-mesh connections are required.

### 4.1 Ownership boundaries

| Component | Owns | Must not own |
|---|---|---|
| Identity & Trust | Stable identities, authenticated peers, trust/revocation | Display names as identity, resource business logic |
| Registry | Typed descriptors, availability, observation freshness | Media payloads, implicit resource activation |
| Policy & Consent | Authorization decisions scoped to principal/resource/action/session | UI-specific rendering, silent privilege escalation |
| Session Manager | Acquisition, leases, concurrency, lifecycle, cancellation | Codec implementation or hardware-specific logic |
| Provider Runtime | Native/remote adapter lifecycle, operation dispatch, health | Global trust policy or unrestricted access |
| Transport | Framing, connections, routing, timeouts, negotiated capabilities | Resource-specific decisions |
| Event Service | Bounded state-change notifications, ordering semantics | Unbounded queues or reliable delivery claims without evidence |
| Orchestration (future) | Groups, selection, synchronization, resource admission | Bypassing per-resource policy or overriding user intent |
| SDK/MCP/UI | Consumer interfaces, typed requests, error presentation | Direct bypass of resource service authorization |

Keep dependencies explicit. Core business rules should not depend on Flutter widgets, Windows UI, MCP transport, codecs, or a concrete external adapter. Platform-specific behavior belongs in providers. Use interfaces at genuine boundaries, not one interface per function.

## 5. Universal Resource Contract

One common envelope, typed capability-specific contracts. A camera, microphone, Python job and GPU share identity/lifecycle/security concepts, not necessarily the same operations.

### 5.1 Proposed descriptor (illustrative; reconcile with existing contract)

```json
{
  "schemaVersion": "1.0",
  "resourceId": "camera-front",
  "deviceId": "authenticated-device-id",
  "providerId": "android-native",
  "type": "camera",
  "capabilities": [
    {"operation": "stream", "version": "1.0"},
    {"operation": "capture", "version": "1.0"}
  ],
  "accessMode": "exclusive",
  "availability": "available",
  "constraints": {"maxFps": 30, "maxWidth": 1920, "maxHeight": 1080}
}
```

- Resource identity must be unique within its authenticated provider/device namespace; a mutable display name or IP is not a key. Define identity rotation and replacement semantics.
- Separate descriptor metadata from observations (value, captured time, last successful read, freshness, latest error). Availability, authorization and observation freshness are independent dimensions.
- Capabilities declare operation-specific input/output schema, limits, access model and version. Unknown capabilities must be safely ignored or explicitly rejected.
- Access modes may include exclusive, shared-read, or shared with provider-defined capacity; do not assume every camera can support simultaneous independent sessions.
- Keep resource types extensible and namespaced; avoid hard-coded enumerations that require core changes for each extension.

### 5.2 Operations and semantics

| Operation category | Example | Required semantics |
|---|---|---|
| Discover / Describe | List cameras | Metadata only; no implicit activation |
| Read | Temperature / job status | Explicit fresh read vs cached read, timeout and typed error |
| Subscribe | Battery / health events | Bounded subscription, cancellation and freshness |
| Acquire / Release | Exclusive camera | Permission, atomic admission, lease and cleanup |
| Stream | Mic / video / audio sink | Negotiated data channel, limits and end-of-stream |
| Invoke (future) | Safe typed device action | Explicit action policy, validation, idempotency where appropriate |
| Submit Job (future) | Inference workload | Bounded execution, cancel/status/result and isolation |

The existing MCP and external adapters remain read-only unless a later explicitly approved feature extends their authority. Fresh reads must not be introduced as a side effect of viewing cached results.

## 6. Lifecycle, concurrency and resource sessions

Define separate state machines for device connectivity, resource registration/availability, session lifecycle and observation freshness. Do not collapse disconnected, denied, stale and unavailable into one state.

```text
Session (proposed): requested -> authorizing -> acquiring -> active
                         |            |             |
                         +----------> failed <------+
Active -> closing -> closed
Active -> interrupted -> closing (or explicitly negotiated resume)
```

Define valid transitions, ownership and terminal reasons. All release/close operations must be idempotent. On cancellation, timeout, revocation, provider crash or disconnect, release hardware handles, goroutines, subscriptions, timers and sockets. Any lease expiry uses a local monotonic timer; avoid relying on unsynchronized wall clocks for expiry.

Admission must atomically enforce exclusive resources and provider capacity. Use per-resource locking or an equivalent serialized coordinator, not a global lock held during network I/O. Apply context cancellation and bounded deadlines to operations. Define lock ordering; verify with race tests and contention experiments. Do not hold locks while invoking untrusted adapter code.

### Multi-device group design (later implementation)

A group is a set of explicit resource references, not a transfer of permission to the entire device. Each selected resource maintains an independent authorized session. Define group policy (all-required or best-effort), per-member errors, partial start rollback, and explicit stop. Never silently replace a camera/microphone with another device; failover must obey user-approved policy and physical/task constraints.

## 7. Protocol and networking

Keep transport independent from operation semantics. Preserve existing LAN and WAN security boundaries. Inventory existing HTTP/WebSocket/WebRTC/P2P paths before selecting any new transport.

### Control plane

Discovery, pairing, capability negotiation, policy checks, resource requests, session control, health and lightweight events. Require authenticated identity binding, request correlation, bounded deadlines, payload validation and stable error codes. Define protocol version negotiation and optional feature flags. Retry only operations documented as safe/idempotent; do not automatically replay physical actions.

### Data plane

Audio/video, bulk file transfers and future AI payloads use appropriate data channels with independent bounded buffering, backpressure or documented drop policy. Control traffic must remain responsive during media load. Do not send large media data through MCP or registry events. A data channel must bind to an authorized session and stop on expiry/revocation.

### Synchronization (future)

Design a separate clock/timing service for group media. Distinguish network delay, clock offset, drift, camera capture phase and playback buffering. Use monotonic timing and record timestamp source/quality. Single-device streams must not depend on synchronized group clocks. Do not promise a timing tolerance until tested on target hardware.

## 8. Security and trust model

Security is a mandatory kernel responsibility, not just a UI prompt.

- Model principals (local user, authenticated peer, adapter, app, AI agent), target resource, operation, scope, expiry and authorization decision.
- Default deny new sensitive access; honor existing allow-once/always-allow semantics after auditing their exact implementation. A paired peer does not automatically have permission for all resources.
- Enforce authorization at the serving provider boundary as well as the requesting API. Prevent bypass via direct transport or MCP.
- Audit pairing, identity replacement, revocation, replay resistance, adapter registration, message size limits and input validation. Use existing vetted authentication/cryptography; no custom crypto redesign.
- Ensure revocation invalidates cached authorizations and live sessions; distinguish stale historical data from permitted fresh access. Preserve user-approved local retention behavior.
- Do not expose raw credentials, private video/audio, secret keys or personal payloads in logs. Use secure OS-backed storage where supported.
- Treat adapters and AI tool inputs as untrusted. Prefer least privilege, capability allowlists, schema validation and process isolation when justified. No arbitrary code loading or shell execution through resource actions.
- Future Physical AI actuators require explicit safety limits, human override, emergency stop and fail-closed behavior before real-world control.

## 9. SDK and extension strategy

The protocol/service contract is the source of truth; SDKs are ergonomic clients/providers, not separate implementations of security and networking logic. Preserve existing extension compatibility and document supported version ranges.

| Stage | SDK / surface | Purpose |
|---|---|---|
| Early (internal only) | Existing contracts and reference provider fixtures | Validate the real kernel boundary; not a public SDK release |
| Final foundation phase | Go, Python and Android public SDKs | Typed client/provider access, native hardware support and developer samples |
| Deferred | All other public SDKs | Outside initial scope |

Proposed SDK surface (not currently guaranteed API): `discover`, `describe`, `read_cached`, `read_fresh`, `subscribe`, `acquire`, `release`, `open_stream` and provider registration. Add action/job interfaces only in a later version. Specify cancellation, error taxonomy, limits, authentication and ownership in each SDK. SDKs should not duplicate identity handling or expose raw internal pointers.

Example provider target: register a read-only temperature or job-status capability through the documented contract without changing core resource-specific code. Validate through conformance tests using both existing temperature simulators and Lab Job Status adapter. A future developer quickstart should include manifest/schema, minimal sample, permission behavior and integration tests.

### Compatibility rules

Document current protocol/extension versions first. Prefer additive optional fields; define behavior for unknown fields and versions. Incompatible changes require explicit major version, migration, compatibility test matrix and rollback. Keep golden message fixtures from existing clients. Do not assume JSON, Protobuf or gRPC migration is needed; choose based on evidence and compatibility costs.

## 10. Reliability, scalability and observability

Scale the design through lazy connections, resource indexing, bounded queues, per-provider/session admission, explicit cleanup and incremental discovery updates. Avoid polling every resource continuously or connecting every peer to every peer. A full mesh of N peers has N(N-1)/2 potential links; this is a topology illustration, not a workload prediction.

| Risk | Audit question / mitigation |
|---|---|
| Connection and goroutine leaks | Count before/after repeated connect/disconnect; cancellation and cleanup paths |
| Slow or malicious adapters | Deadlines, bounded concurrency, message limits, health isolation |
| Registry contention | Measure lookup/update latency under concurrent discovery; avoid long critical sections |
| Event overload | Queue bounds, coalescing, resync or documented drop policy |
| Resource contention | Concurrent exclusive acquisition and capacity checks |
| Network churn | Backoff with jitter, stale detection, reconnect and identity verification |
| Media load | Measure control latency while streams run; isolate buffers and CPU pressure |
| Stale state | Timestamp and error semantics; explicit cache vs fresh read |
| Partial failure | Independent resource sessions and bounded recovery |

Record structured logs with request/session IDs, error categories and latency; counters/gauges for resources, active sessions, queue depth, dropped events, goroutines and memory. Avoid payload logging. Collect baseline before claiming improvements.

## 11. Audit and validation plan

### Phase A — Inventory (read-only)

1. Record git branch, HEAD, working-tree status and runtime/toolchain versions. Preserve all user changes; never reset, stash, overwrite or commit without instruction.
2. Locate existing entry points, core packages, transports, adapters, UI bridges, MCP tools, agent integration, tests and build scripts. Use actual paths/symbols in a component matrix.
3. Trace four real flows end-to-end: device discovery/pair/revoke; existing camera/audio session; explicit Lab Job Read and stale cache; MCP/Agent cached result. Identify authorization, network calls and cleanup at each step.
4. Map package dependencies and shared mutable state. Mark cycles, duplicated logic, blocking I/O under locks, unbounded queues, unmanaged goroutines and inconsistent identifiers only if evidence supports them.

### Phase B — Baseline verification

Run the repository's documented existing checks without changing source. Record exact command, exit code, toolchain, duration and failures. Typical Go checks (adapt to actual modules/platform):

```sh
git status --short
git rev-parse HEAD
go test ./...
go test -race ./...
go vet ./...
git diff --check
```

Use existing JavaScript test/build commands and desktop/MCP/adapter build commands from the actual repository, not assumed npm scripts. Race tests may require CGO, supported platform or compiler; if unavailable, record the limitation. Do not install tooling or modify dependencies without approval. Distinguish compile checks, simulated tests and physical-device tests.

### Phase C — Scalability and negative test design

These are **proposed scenarios**, not existing test results or performance promises. Run only already-supported harnesses during the read-only audit; otherwise document a future test case.

| Scenario | Example load | Measure / acceptance invariant |
|---|---|---|
| Registry | 10/100/1,000 synthetic resource descriptors | Correct identities, p50/p95/p99 lookup/update, RAM |
| Discovery churn | 10/50/100 simulated peers | No duplicate authenticated identity; stale state converges |
| Exclusive session race | 20 concurrent acquire attempts | At most one exclusive holder; no leaked lease |
| Lifecycle soak | Repeated create/read/release; 30-minute optional soak | No sustained resource-handle/goroutine growth after settling |
| Slow adapter | Artificial timeout/disconnect | Bounded failure, other resources responsive |
| Invalid adapter result | Malformed/unreadable status file | Last good value marked stale; latest error visible |
| MCP cached read | Repeated reads | No extra adapter fetch when existing semantics specify cached read |
| Revocation | While session active (where supported) | Denied subsequent access; teardown behavior documented and verified |
| Multi-camera/speaker | 2, then 4 real devices (future) | CPU/RAM, bandwidth, latency, jitter, per-device failures and sync error |

Record machine specifications, peer/provider counts, duration, transport, bitrate and whether simulation or real hardware. No fixed performance SLA before measurement; derive budgets from baseline and user experience. Keep stress tests bounded and avoid flooding real networks.

### Phase D — Proposed design and ADRs

Create a decision record for each significant change: context, alternatives, chosen proposal, evidence, trade-offs, compatibility, migration, rollback and open questions. Prioritize by severity and dependency. Clearly distinguish confirmed findings, hypotheses and future ideas.

## 12. Acceptance gates for Milestone 20

- [ ] Current-state architecture documented with repository paths and symbols, no fabricated modules.
- [ ] Existing resource types and protocol/extension contracts inventoried with versions.
- [ ] Four core flows traced, including authorization and cancellation/error behavior.
- [ ] Baseline tests/build results recorded, with any failures and untested platform cases.
- [ ] Resource/session lifecycle, identity, permission and versioning design proposed.
- [ ] Control/data-plane boundary and SDK/provider integration design documented.
- [ ] Performance/security risks ranked with concrete evidence and reproducible examples where possible.
- [ ] Regression matrix includes both temperature simulators, Lab Job Status stale semantics and cached MCP/Agent reads.
- [ ] Future multi-device group design defines partial failure, independent sessions and synchronization boundary.
- [ ] No unauthorized production source changes; working tree remains as found except explicitly approved documentation.
- [ ] Maintainer reviews ADRs and approves the next implementation scope before refactoring.

Do not mark a gate passed without evidence. A failed existing test is a finding, not a reason to conceal the baseline or perform unapproved fixes.

## 13. Ordered development roadmap (subject to audit)

This supersedes the earlier SDK-first schedule. The numbers below are phase labels, not assertions of completed milestones. Security, compatibility, tests and engineering notes are continuous gates, not postponed work.

| Phase | Scope | Exit gate |
|---|---|---|
| 0 / M20 | Read-only architecture audit and ADRs | Source-backed findings, tests, approved first patch |
| 1 | Core identity, registry, typed contracts, minimal refactor | Existing flows pass; stable identities and freshness semantics |
| 2 | Transport/protocol boundaries; Bluetooth/BLE and USB/serial feasibility and staged implementation | Native LAN regressions pass; selected wired/wireless read-only fixtures and real hardware results; unsupported paths accurately reported |
| 3 | Storage abstraction and migration if justified | Crash/restart, migration, backup and disk-full tests |
| 4 | Policy/permissions, session manager, leases and multi-resource groups | Atomic admission, revoke, timeout, independent sessions and cleanup verified |
| 5 | Extension runtime and configuration-driven device profiles | Install/enable/disable, isolation, no-core-change proof, compatibility fixtures |
| 6 | Headless service and CLI; MCP bridge consistency | GUI-free authorized operation; safe service lifecycle and consent paths |
| 7 | Shared UI framework, dynamic schemas, window management | Safe renderer, shared components, offline/stale/permission states |
| 8 | Home/workspace customization, templates, layout agent interface | Persisted editable layouts, preview/apply/undo, no implicit resource access |
| 9 | Integration, security and stress validation; media/group testing where approved | Measured scale, regression matrix, hardware evidence, release blockers resolved |
| 10 | Public Go, Python and Android SDKs | Common conformance tests, versioning, packages and real sample apps |
| 11 | Complete developer documentation and foundation release | Reproducible quickstarts, API/protocol/extension guides, version support, limitations |
| Future | Optional specialized extensions | Separate scope, permissions, compatibility and tests per extension |

Do not implement every phase in one coding-agent run. For each approved implementation slice, record baseline, small diff, regression/negative tests, rollback and explicit stop. Build advanced extensions only after stable extension seams exist; small test fixtures proving those seams are not a feature release.

## 14. Research anchors

These references motivate architectural ideas, not claims that NearMitra already implements them. Read the relevant parts before an ADR that depends on them.

- Rio (ACM MobiSys 2014): https://doi.org/10.1145/2594368.2594370 — common I/O abstraction, remote resource access; its modified-kernel approach is not the proposed implementation.
- Wireless Software Synchronization of Multiple Distributed Cameras (2019): https://arxiv.org/abs/1812.09366 — clock offset and camera phase alignment.
- Grouped Mobile Devices Using Wi-Fi Direct (2015): https://eudl.eu/doi/10.4108/eai.19-8-2015.2261137 — grouping and display integration, not proof of distributed CPU/GPU execution.
- W3C WoT Thing Description: https://www.w3.org/TR/wot-thing-description11/ — typed capability descriptions and security metadata.
- Snapcast: https://github.com/snapcast/snapcast — reference for synchronized audio, buffering and drift handling.

References are carried forward from the prior research discussion; this document does not independently re-audit the publications or their current source code/licensing.

---

## 15. Confirmed maintainer constraints (5 December 2026)

These constraints supersede conflicting earlier proposals. They are requirements for design, not claims about existing code.

- Retain a local-first, user-space Go resource core. Avoid mandatory vendor/cloud, database, AI-model, OS, or transport dependencies. Independence means substitutable boundary implementations, not zero software dependencies.
- Public SDK scope is **Go, Python and Android only**. Existing Flutter UI continues to work through the existing bridge or an Android integration chosen after audit. Do not start a separate Dart, JS, Rust or C++ SDK.
- New device models using an already supported protocol should connect by validated configuration/capability mapping whenever their semantics are expressible. New protocol or proprietary behavior may require an external adapter, but not a core source change. No promise that every arbitrary device is automatically interoperable.
- Bluetooth Classic, BLE, USB and USB Serial must be represented in the transport/provider roadmap. Verify actual present support first. Do not require hardware that is absent, root, or USB debugging for normal production use.
- Evaluate a local persistent store behind narrow domain repository interfaces. SQLite is the preferred candidate, not a final selection; retain existing storage until audit and migration approval.
- Offline agentic AI is future compatibility only; do not expand Milestone 20 into model inference or training implementation.

### 15.1 Architecture boundaries and extension contracts

Keep the following distinct: physical/link transport, authenticated session/channel, device/application protocol, capability mapping, and resource operation policy. USB and BLE are not equivalent to MQTT or ONVIF; WebRTC is a media/session technology, not a universal hardware driver. A provider may use several transports and a device may expose multiple resource types. Keep core domain types free from vendor-specific SDK types. Avoid universal byte-stream interfaces that erase message boundaries, characteristic operations, media timing, or transport-specific limits.

| Boundary | Minimum responsibilities |
|---|---|
| Transport driver | Discover endpoints if supported; establish/close channels; expose reliability, MTU/frame size, bandwidth/latency estimates, directionality, security and limitations |
| Protocol adapter | Negotiation, parsing, request/event translation, discovery when supported, error mapping, authentication to external device |
| Device profile | Match vendor/model/service identifiers, map fields/units, describe supported operations and constraints |
| Provider runtime | Register typed capabilities, health and lifecycle; bounded dispatch; cancellation; isolate failures |
| Core | Identity, resource descriptors, operation authorization, lease/admission, health/events; no device-model switch statements |
| SDK | Stable typed client/provider contracts and conformance fixtures; no bypass of provider authorization |

A candidate extension manifest should declare ID, version, supported core/protocol ranges, platform/architecture requirements, provider type, entry point where applicable, configuration schema, resource operation schemas, permissions, dependencies, requested network/device/file access, package digest and provenance. Separate install, enable, initialize, ready, degraded, disable and uninstall. Validate manifests before activation; no untrusted arbitrary executable or script embedded in a declarative profile. For external processes use authenticated local IPC, restricted OS privileges where practical, resource limits, bounded restart/backoff, cancellation and failure reporting. Process separation alone is not a sandbox. Avoid loading untrusted Go plugins into the kernel. Verify package licenses and distribution requirements before inclusion.

Three proposed extension forms:

1. **Declarative profile:** configuration-only mapping to an installed protocol adapter, with typed data and unit conversion.
2. **Programmable provider:** separately developed Go or Python provider, or Android native provider using approved SDK contracts. No recompilation of the core for a compatible provider.
3. **Composite resource:** explicit dependency graph with authorization on underlying resources, no cycles, declared required/optional dependencies, failure semantics and cleanup. Do not silently switch physical viewpoints or actuators.

Example (illustrative, not existing API; all values fictional):

```yaml
schema_version: 1
profile_id: example.temperature.v1
adapter: mqtt
connection:
  endpoint: mqtts://broker.example.invalid:8883
  credential_ref: local-keystore:example-broker
resources:
  - local_id: temperature
    type: sensor.temperature
    operations: [read_cached, subscribe]
    mapping:
      topic: lab/sensor-01/temperature
      payload_field: value
      unit: celsius
    freshness_ms: 30000
```

MQTT subscription does not by itself support a fresh read. Cached and retained values need source/receipt timestamps and stale/unknown handling. Unknown types/operations are rejected or represented safely, never executed by guessing. Matching an identifier is not identity authentication. Use allowlisted mapping expressions and never arbitrary eval. Keep secrets out of manifests and logs. A profile must not create permissions the user did not grant.

### 15.2 Connectivity and protocol research matrix

| Technology | Candidate use | Important limitations / validation |
|---|---|---|
| LAN/IP and existing P2P | Existing native control and media | Preserve current WAN chat/file-only policy; no automatic WAN fallback for private resources |
| Wi-Fi Direct | Nearby IP networking | OS/group-owner support and permission behavior; confirm current code |
| Bluetooth Classic RFCOMM | Compatible serial-style control/data | Peer must expose matching service; pairing and application auth separate; throughput measure |
| BLE GATT | Low-power sensor discovery and read/write/notify | Service/characteristic mapping, MTU, roles and limited throughput; not a generic video channel |
| USB host/accessory | Wired PC/phone/peripheral communication | Host/device roles, compatible interfaces, Android feature and permission checks, Windows driver compatibility |
| USB CDC/serial | ESP32/Arduino/scales where compatible | Port settings, framing, reconnect, exclusive open, device-specific payload mapping |
| MQTT | IoT topic-based resources | Broker dependency per adapter (local is possible), TLS, ACLs, retained data semantics and QoS |
| HTTP/REST, WebSocket | Existing services and bidirectional events | TLS, endpoint allowlist, bounded payloads, explicit request vs subscribe behavior |
| CoAP | Constrained devices | Security profile, discovery and observe support; verify interoperability |
| Modbus TCP/RTU | Industrial sensor/PLC interfaces | Register map, function codes, byte order; start read-only; legacy transport may lack auth |
| ONVIF/RTSP | IP camera capabilities and media | Distinct discovery/control and streaming; verify device profile/authentication/codec; no automatic PTZ |
| NFC | Existing data access / possible pairing assist | Do not assume sustained general-purpose communication or grant trust from tag alone |

Prioritize experiments after audit: native LAN regression; BLE sensor and USB serial read-only samples; then authenticated MQTT mapping; then camera/industrial adapters if real use cases justify them. Bluetooth Classic/USB PC-phone native connection are separate feasibility spikes. A standard USB cable does not guarantee arbitrary bidirectional app-to-app data; evaluate USB tethering/IP, accessory mode or suitable class/driver with real devices. Never demand insecure permissions or debug mode as the default. Windows and Android adapters may differ internally. Transport changes require authenticated peer identity continuity; do not merge records solely on IP, BLE address, COM port, name or VID/PID. Use capability-based transport selection with explicit policy, measured limits and bounded retries. Re-authenticate when required and never silently downgrade security or replay non-idempotent actions.

### 15.3 Local storage design

Audit existing JSON/files/settings/registry first. Keep persistent desired configuration separate from live observed state. Each node owns its local data; no shared database file over LAN and no automatic distributed consensus. Synchronize selected authorized records through versioned messages only if a concrete requirement exists. The kernel is the authority for its local permissions, not a remote cache.

| Data | Candidate storage / rules |
|---|---|
| Device/trust metadata, resource definitions, grants, groups, extension configuration | SQLite through repository interfaces; schema versions, transactions, integrity and ownership |
| Last-known snapshots | Persist only when required; source and receipt timestamps, latest error and staleness independent |
| Session history and audit | Bounded retention, redact secrets/media, clear scope and deletion policy |
| Active sessions, reachability, stream buffers | RAM; reconstruct after restart, do not restore authorization or active streams blindly |
| Private keys/tokens | OS credential store/keystore, referenced by opaque IDs |
| Media, recordings and AI weights | Separate files only by explicit policy; size quotas, retention and safe paths |

SQLite WAL supports concurrent readers with a single writer; checkpoint behavior and long readers must be tested. WAL is not a multi-host filesystem database. Design a bounded write path, explicit transactions and context/deadline handling; test disk-full, corruption, crash/restart, backup/restore and migration rollback. Evaluate Go drivers against existing Windows packaging/CGO requirements and licensing, and Android native storage compatibility. Avoid committing to a driver or schema until baseline review. Keep SQL inside storage implementations, not SDK or core domain types. Avoid a giant generic CRUD abstraction; use narrow repositories with explicit invariants and a fake/in-memory implementation for tests. Do not expose SQLite files to SDK clients. Do not store all live sensor data or AI transcripts by default. Encryption at rest is an explicit threat-model choice; SQLite alone does not provide it.

### 15.4 SDK v1 and conformance

Go: reference client/provider, typed resource descriptors, context cancellation, registration and local integration. Python: client/provider helpers, typed schemas, async cancellation and AI/lab examples. Android: native mobile client/provider with lifecycle-aware permission and hardware access; choose Kotlin/Java API and Flutter bridge after audit. All SDKs share a single versioned service contract and golden fixtures. Public implementation and packaging wait until the final foundation phase; early work is internal contracts, test fixtures and compatibility only. Existing UI and MCP must continue to use the authoritative core policy. At the final SDK phase, expose discover/describe, cached and permitted fresh read, errors and provider registration; expose subscriptions/sessions/streams only when stable and authorized. SDK release includes installation, sample, security rules, supported versions, errors and conformance suite. Do not force migration to gRPC or Protobuf; compare existing wire contract first.

### 15.5 Research evidence and reading assignments

Official material reviewed or referenced in the current and prior research discussion; each link is a starting point, not a dependency selection. Record source version/commit and license during audit before copying code.

| Reference | Engineering takeaway and limitation |
|---|---|
| [OpenHarmony DSoftBus](https://github.com/openharmony/communication_dsoftbus) | Separate discovery, authentication, connections, networking and channels; its OS services are not portable drop-in Go modules |
| [OpenHarmony overview](https://github.com/openharmony/docs/blob/master/en/OpenHarmony-Overview.md) | Device virtualization and distributed service scheduling; do not recreate an OS |
| [Viam RDK](https://github.com/viamrobotics/rdk), [module protocol](https://docs.viam.com/operate/modules/advanced/module-configuration/), [dependencies](https://docs.viam.com/build-modules/dependencies/) | API/model separation, dependency declaration, out-of-process module handshake and lifecycle; evaluate its concepts rather than copy entire runtime |
| [W3C WoT TD 1.1](https://www.w3.org/TR/wot-thing-description/) | Typed properties/actions/events and protocol forms; use as inspiration or import subset, not claim full compliance |
| [M2 research](https://www.cs.columbia.edu/~alduaij/pubs/m2-mobisys2019.pdf) | Data-centric cross-platform and resource transformation; legacy transparent application support may require platform changes |
| [ROS 2 lifecycle](https://design.ros2.org/articles/node_lifecycle.html), [QoS](https://design.ros2.org/articles/qos.html) | Explicit lifecycle and per-data QoS; avoid imposing full robotics middleware |
| [Zenoh specification](https://spec.zenoh.io/) | Addressing, query/pubsub and liveliness; evaluate before adding dependency |
| [Android Bluetooth permissions](https://developer.android.com/develop/connectivity/bluetooth/bt-permissions), [Windows Bluetooth FAQ](https://learn.microsoft.com/en-us/windows/uwp/devices-sensors/bluetooth-dev-faq) | Platform roles and runtime permissions; BLE for low-bandwidth tasks, Classic or Wi-Fi for larger transfers where supported |
| [Android USB host](https://developer.android.com/develop/connectivity/usb/host), [accessory](https://developer.android.com/develop/connectivity/usb/accessory) | Different roles and user approval; hardware compatibility is not universal |
| [SQLite WAL](https://www.sqlite.org/wal.html) | Local reader/writer concurrency and checkpoint trade-offs; no network filesystem WAL |
| [Modbus specifications](https://www.modbus.org/modbus-specifications), [ONVIF Profile T](https://www.onvif.org/profiles/profile-t/) | Protocol-specific feature and security differences; implement explicit adapters, not arbitrary universal control |
| [MQTT 5 specification](https://docs.oasis-open.org/mqtt/mqtt/v5.0/mqtt-v5.0.html), [CoAP RFC 7252](https://www.rfc-editor.org/rfc/rfc7252) | Standards to inspect before adapter selection; full interoperability/security review still needed |
| [Protobuf compatibility guidance](https://protobuf.dev/best-practices/dos-donts/), [Go race detector](https://go.dev/doc/articles/race_detector) | Stable message evolution and race testing; no forced serialization migration |

### 15.6 Additional acceptance gates and benchmark experiments

- [ ] Produce source-backed matrix for LAN, WAN, Wi-Fi Direct, Bluetooth Classic, BLE, USB, USB serial and NFC (implemented / partial / absent / unverified).
- [ ] Inventory transport versus protocol dependencies and identify minimal replacement seams; document capability constraints and downgrade prevention.
- [ ] Demonstrate the no-core-change extension design through a proposed test fixture: a second device profile for an existing adapter; include unsupported profile and malformed input rejection. Implementation occurs only in an approved subsequent milestone.
- [ ] Document storage inventory, candidate comparison, migration/rollback, key storage, retention, restart semantics and WAL constraints.
- [ ] SDK roadmap contains Go, Python and Android only; cross-SDK conformance tests are defined.
- [ ] Record required/optional dependency and extension failure semantics, bounded queues, revocation, safe shutdown and recovery.
- [ ] Define tests for permission denial, unplug/replug, BLE disconnect, changed address, broker failure, incompatible versions, stale retained data and adapter crash. No test may send commands to an unapproved real actuator.
- [ ] Baseline targets (proposed, not achieved): simulated 10/100/1,000 devices and 100/1,000/10,000 resources; 10/50/100 control sessions; 1,000 lifecycle repetitions. Measure latency percentiles, memory/goroutines, CPU, queue loss and storage growth. Real 2/4-camera and 2/4-speaker tests later; distinguish discovery scale from streaming throughput.
- [ ] Record all unresolved questions and stop for maintainer review. No new packages or production changes during review.


---

## 16. Headless runtime and client independence

The same authoritative core service must serve GUI, CLI, MCP, local applications and external agents. Headless operation means the target hardware and OS allow the service/provider to run without the NearMitra dashboard; it does not mean bypassing Android background restrictions, OS consent or a locked desktop. Native/embedded deployment is an optional future packaging mode, not a second competing policy engine.

```text
Desktop UI   CLI   External Agent/MCP   Future Go/Python/Android SDK
      \       |           |                      /
          Authenticated local/service API
                          |
                Headless Resource Kernel
                          |
      Native providers / transport & protocol adapters
                          |
                   Hardware / software
```

- Audit current service startup, singleton/IPC ownership, shutdown, background behaviour, restart, logging and port binding. Start with loopback or OS IPC with authentication/ACLs; do not expose unauthenticated LAN endpoints. A UI close must not kill explicitly authorized background jobs; shutting down the service must terminate sessions safely.
- UI must not be required for discovery, metadata, cached reads, or operations covered by explicit prior grants. If fresh user consent is required and no approved consent channel is available, return a typed approval-required/denied state. Never auto-approve. OS permissions still apply.
- No arbitrary shell, filesystem, media or network access merely because a caller is an agent. CLI, UI and MCP use the same policy, operation, rate and audit boundaries. Preserve current MCP read-only/cached semantics.
- Tests: GUI absent; two clients; denied request; restart; revoke during session; adapter failure; shutdown; no orphan sessions; no credential leakage; GUI attach/detach. Measure headless idle memory/CPU, not merely assume savings.

## 17. NearMitra UI Framework (separate from Core)

The core is not a UI framework. Place presentation schemas and renderers outside domain packages; expose validated resource and operation descriptors through the service API. Existing UI technology is retained unless the audit justifies change. The desktop UI should not embed a second resource authority.

| UI boundary | Responsibilities |
|---|---|
| Design system | Flat dark navy background and cards; readable typography, subtle borders, consistent spacing/icons, accessible focus/contrast; glow only on active/selected state; no per-card gradients |
| Component library | Tables, tree/list, forms, dialog, permission prompts, toast, progress, gauge, status, charts, JSON viewer, video/audio, logs, terminal display and AI result viewer |
| Schema renderer | Versioned resource/operation/presentation schemas, trusted widget registry, generic fallback, state and data binding |
| Action dispatcher | Typed inputs, validation, service calls, permission/error feedback; never bypass authorization |
| Window manager | In-app floating/dockable panels, tabs, minimize/maximize/resize, modal focus, restore; separate feasibility review for native detachable multi-monitor windows |
| Workspace manager | Layouts, widget position/size/visibility, filters, templates, import/export, persistence, undo/redo and responsive layout |
| Assistant | Floating launcher at bottom right; collapsed by default; opens a resizable overlay, not a permanently docked chat occupying dashboard space; keyboard access and explicit close |

Separate three contracts: **resource schema** (identity, types, units, constraints, freshness), **operation schema** (typed inputs/outputs, access mode and authorization requirements), and **UI schema** (optional presentation hints, widget bindings, configuration). An extension may contribute pages, widgets, dialogs and workspace templates via declarative descriptors. It cannot inject arbitrary HTML, JavaScript, executable UI scripts or raw backend commands. Future programmable UI extensions require separate isolation and review. Unknown types render a safe generic view; do not infer executable actions.

Example presentation hint (illustrative, not existing API):

```json
{
  "schemaVersion": "1.0",
  "widgetType": "numeric-gauge",
  "binding": {"resourceType": "sensor.temperature", "field": "value"},
  "presentation": {"label": "Lab temperature", "unit": "celsius"},
  "operationBindings": ["read_cached"]
}
```

The same temperature widget can display BLE, MQTT or USB data with compatible semantic units. Unknown complex output can appear as a bounded table or structured viewer. Adding a genuinely novel visualization may require a trusted new widget; do not promise that arbitrary new hardware can be represented without any code. Data rendering is lazy and virtualized where necessary; subscriptions stop when no longer needed. Do not auto-start media simply by opening a page, importing a template or enabling an extension. Active, stale, offline, denied, loading, error, unavailable and planned states must be distinguishable. Show source timestamp and last error where appropriate. Validate schemas with size, nesting, field and allowed-action limits. Never render secrets or arbitrary links from untrusted extension data without appropriate handling.

### 17.1 Home and custom dashboards

Use a customizable grid with edit mode, drag/reorder, resize, hide, pin/lock, reset, undo/redo and search/filter/group controls for device lists. Home is a default view, not a required fixed dashboard. Offer template selection, save-as, versioned import/export and capability-based bindings, not hard-coded device IDs or credentials. Example templates: Default, Developer, Research Lab, IoT, Multi-Camera, Physical AI, Industrial and Custom. Widgets should remain present with an explanatory empty/offline state when capabilities are missing. The base dashboard can include trusted devices, available resources, sessions, extension status, core health, network/system metrics and workspace links; mark future capabilities honestly. Persist only layout/configuration in local storage, not automatically captured media.

```json
{
  "schemaVersion": "1.0",
  "layoutId": "home",
  "revision": 1,
  "columns": 12,
  "widgets": [
    {"id": "devices", "type": "device-list", "x": 0, "y": 0, "w": 12, "h": 2},
    {"id": "cameras", "type": "camera-grid", "x": 0, "y": 2, "w": 8, "h": 6,
     "selector": {"resourceType": "camera", "trustedOnly": true}}
  ]
}
```

Manual editor, templates and AI assistant use the same versioned layout mutation API. Candidate operations: list widgets, get layout, preview patch, apply validated patch with expected revision, create workspace, save template, undo. AI proposes a layout and shows a preview before application; user can cancel or undo. Layout editing permission never confers camera, microphone, database or actuator access. Agent may configure appearance, not change underlying grants. Offline manual editing works without a model. Actual agent-driven mutations are a later explicitly authorized feature, not a change to current read-only MCP.

Tests: unknown widget/schema fallback; malformed and oversized manifest; cross-extension namespace conflicts; no secret export; overlapping/out-of-bounds layouts; import from older versions; undo/restore after restart; denied action; stale data; no auto-activation; collapse/resize chat; keyboard focus; no leaked subscriptions; large device lists. Audit existing UI frameworks before choosing a grid or chart dependency.

## 18. Future optional extensions: data, research and Physical AI

These are backlog categories, not Milestone 20 tasks. The extension runtime should expose stable seams for resource providers, events, data connectors, processors, jobs, UI contributions and approved agent tools. Do not add a giant generic data engine to the core to anticipate future needs. Validate each extension contract with a small fixture when its implementation phase is approved.

| Future extension | Scope |
|---|---|
| Data Studio / Dataset Lab | Import, explore, edit derived copies, clean, transform, aggregate, query, visualize, export, replay and document lineage |
| Connector packs | CSV, XLSX, XML, JSON, Parquet/Arrow, SQLite/DuckDB, MySQL/PostgreSQL/SQL Server, MongoDB, time-series/realtime stores, vector databases, object storage and Kafka; separately installed drivers |
| Big Data | Optional Hadoop/HDFS and Spark connectors or jobs; external clusters are not part of local core |
| Device Behaviour Lab | Explicit opt-in telemetry for battery, CPU/GPU, latency, resource use, sensor and failure analysis; minimize personal data |
| CCTV / Vision | Authorized camera streams, local/external AI detections, conditional recording, clips/snapshots and metadata |
| IoT / Industrial | MQTT, BLE, USB/serial, Modbus, ONVIF/RTSP, CoAP; constrained read-only defaults and protocol-specific safety |
| Offline Agent / AI Model Studio | Replaceable inference engine, local models, tool calls, memory, event-based tasks; no mandatory LLM |
| Robotics / Distributed Compute | Future isolated jobs, resource scheduling, composite sensors and safe physical actions |

A data extension may implement `source -> filter/transform/AI -> condition -> sink` through typed bounded streams, batch processing, connector interfaces and explicit user-approved jobs. Example: CCTV frames -> object detection -> configured event condition -> save selected clip and metadata to authorized local storage or database. Nonmatching frames are not permanently recorded unless user selects a different retention policy. No implied ability to identify people. Record model version, timestamps, source, conditions, transformations and retention. Keep originals immutable where reproducibility requires; changes create derived datasets with lineage. Use backpressure, disk quotas, batching, timeouts, cancellation, credential references, retention/deletion, safe paths, audit metadata and clear failure/retry semantics. Never implicitly upload local recordings or behavioural logs. Networked sinks require explicit destination permission and connectivity; offline mode cannot reach unavailable remote stores. SQL execution uses scoped credentials and read-only default; destructive queries/writes require separately authorized operations. Vector stores and big-data platforms are optional, never baseline dependencies.

## 19. Additional research references for later UI/data/agent decisions

These are references carried forward from our prior research discussions, not new audited dependency choices. Pin versions and check licenses, supported platforms, security and integration cost before adopting code.

| Reference | Why read it |
|---|---|
| [VS Code extension capabilities](https://code.visualstudio.com/api/extension-capabilities/overview) | Contribution points, activation and extension ecosystem boundaries |
| [JSON Forms UI schema](https://jsonforms.io/docs/uischema/) | Separate presentation and data schemas |
| [GridStack](https://gridstackjs.com/) / [Grafana dashboards](https://grafana.com/docs/grafana/latest/dashboards/) | Grid placement and persisted dashboard composition |
| [FlowFuse Dashboard](https://dashboard.flowfuse.com/) | Reusable widgets and runtime dashboard configuration |
| [Apache NiFi](https://nifi.apache.org/) / [Node-RED](https://nodered.org/) | Dataflow, bounded routing, visual pipelines and provenance |
| [DuckDB](https://duckdb.org/) / [Apache Arrow](https://arrow.apache.org/) | Local analytical queries and interoperable columnar data |
| [Frigate recording](https://docs.frigate.video/configuration/record/) | Conditional recording and retention; not a mandate to implement NVR now |
| [OpenTelemetry](https://opentelemetry.io/) / [Qdrant](https://qdrant.tech/) | Telemetry conventions and optional vector data |
| [Hadoop](https://hadoop.apache.org/) / [Spark](https://spark.apache.org/) | External big-data integration, not core dependencies |
| [llama.cpp](https://github.com/ggml-org/llama.cpp) / [Ollama](https://github.com/ollama/ollama) / [MCP](https://modelcontextprotocol.io/) | Replaceable local inference and tool contracts; no agent/model development now |

## 20. Final foundation release and developer documentation

Do not release public SDK packages before core, headless, extension and UI boundaries stabilize. At the final phase produce Go, Python and Android SDK client/provider packages, common golden fixtures, conformance suites, supported-version matrix, installation instructions, error model, lifecycle/cancellation examples and real minimal working integrations. Do not create extra public language SDKs. Final docs must include architecture, protocol specification, permissions/security, extension manifest/profile guide, device integration, data/UI schema references as applicable, MCP/headless/CLI guide, API examples, testing, migration and troubleshooting. Label unsupported/future features clearly. Internal design records, operational notes and tests must be updated throughout development; postponing public docs does not mean postponing internal documentation.

## 21. Today: Codex execution task and acceptance gate

> You are working on the existing NearMitra repository. Read this entire v3.0 master specification, which supersedes v1/v2. Start Milestone 20 only: read-only architecture audit and design. Treat the repository as source of truth, and the proposed structure as a design hypothesis, not a mandate. Do not implement features, rewrite code, change dependencies, install tools, commit, reset, stash, alter configs, permissions, protocol or production files. Preserve all user work. You may create the audit report and ADR drafts in the repository's existing docs convention if that does not overwrite user files. Otherwise return them in your report.
>
> Record branch, HEAD, working-tree state, toolchain and actual package paths/symbols. Inventory core, storage, devices, providers, extension runtime, transports (LAN, P2P, Wi-Fi Direct, Bluetooth/BLE, USB/serial, NFC), permissions, sessions, UI, MCP and Agent. Trace four existing flows: discovery/pair/revoke; camera/audio session; Lab Job explicit read, stale last result and latest error; MCP/Agent cached read without extra adapter requests. Preserve WAN chat/file-only policy. Run existing documented tests/builds where supported, record exact command/exit code and distinguish simulated from physical tests. Do not invent missing test or hardware results.
>
> Produce: (1) source-backed current architecture and dependency diagram, (2) capability/transport matrix with implemented/partial/absent/unverified statuses, (3) prioritized evidence-backed risk register, (4) proposed resource/session/identity/policy/extension/transport/storage contracts, (5) headless and UI boundaries including dynamic schema/agent layout design, (6) regression and benchmark plan with measurable acceptance conditions, (7) ADRs with alternatives, trade-offs, compatibility/migration/rollback, and (8) phased roadmap. Show which existing components can be reused. Treat specialized Data Studio, Big Data, CCTV, AI, robotics and compute as optional backlog only. Public Go/Python/Android SDKs and final developer docs must come last; design internal contracts now, no public packaging now.
>
> End with verified facts, assumptions, exact test results, blockers, outstanding physical tests, a single recommended smallest next implementation slice (with touched files, acceptance tests and rollback), and a checklist against sections 12, 15.6 and 22. STOP after this report. Do not advance to implementation until maintainer approves.

## 22. Additional review gates (v3)

- [ ] Identify whether core can run headless today and which OS/UI assumptions block it. Propose a safe service/CLI boundary and consent-without-UI behavior.
- [ ] Identify existing UI component reuse, rendering/data bindings, window/overlay support, layout storage and accessibility risks. Propose schema-driven rendering without coupling core to UI.
- [ ] Document manual/agent dashboard customization, template compatibility, preview/undo, permission separation and floating assistant behavior. No UI implementation during audit.
- [ ] Distinguish kernel persistence from optional research/data pipelines. Record future extension hooks only; do not implement advanced data connectors or AI now.
- [ ] Explicitly schedule the three public SDKs and complete developer docs as final foundational phases. No conflicting SDK-first milestones.
- [ ] Confirm that existing Milestone 19 behavior and user files were not changed; report any baseline failures or missing hardware as blockers, not successes.

**Final principle:** A new resource, protocol, extension or presentation should usually be integrated through a stable contract rather than changes to the Resource Kernel. Build and test the foundation first. Specialized capability development follows only as needed.
