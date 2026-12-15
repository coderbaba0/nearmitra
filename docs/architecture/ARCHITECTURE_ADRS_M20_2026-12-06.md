# M20 Architecture Decision Records — drafts

Date: 6 December 2026. Baseline: `c2f026bf9148683ca50de7c4137145319ccef250`.

Every record is **PROPOSED / AWAITING MAINTAINER APPROVAL**. None authorizes code changes. Evidence and full test outcomes: [architecture audit](ARCHITECTURE_AUDIT_M20_2026-12-06.md). Existing public v1 contracts, M19 temperature/Lab Job behavior and the already committed approved-read action remain supported. No research framework/dependency is selected by these records.

## ADR-M20-000 — Contain unapproved resource exposure before extraction

**Context/evidence:** R01: `../lib/main.dart:51` starts StreamingService; `../lib/services/streaming_service.dart:93/:109` serves arbitrary request paths on anyIPv4:43890 without auth. `getFileStreamUrl` has no inspected active caller. R02: `internal/ui/web/app.js:2695` can start PC camera/mic in response to a stream_offer without NearMitra approval; OS permission is not a principal/resource grant.

**Proposal:** First scope only R01: stop unused automatic range-server startup, preserve permission initialization, make unsupported preview explicit. Do not implement a new sharing/auth protocol. Review R02 separately immediately afterward, including server-owned request/approval state and no-UI denial.

**Alternatives:** Leave as-is (least code change, retains privacy risk); bind loopback only (still arbitrary-path local access, may mislead remote clients); add token/authenticated preview now (larger protocol/feature change, no existing authenticated Nearby channel to reuse transparently).

**Trade-off/compatibility:** Existing TCP files/chat and WebRTC remain; unknown external preview clients could break. Maintainer must confirm dependency before implementation. No claim a security exploit was run.

**Migration/rollback:** One isolated no-schema patch, touched files and temporary-file negatives in audit §12. Revert only that patch if necessary, explicitly acknowledge reopened risk and contain endpoint until replacement. No global reset/settings changes.

**Acceptance/open question:** No listener or file return after init; preferences and all legacy tests intact. Does a deployed external client actually use :43890? Approval pending.

## ADR-M20-001 — Incrementally extract a modular user-space Go core

**Context/evidence:** `main.go`, `internal/ui/launcher.go:77` and `ui/resource_workspace.go:177` own runtime/state; MCP imports UI. Go import graph is acyclic but tightly coupled. Existing providers work.

**Proposal:** Keep Go and current platform implementations. Extract one narrow cached observation/provider facade behind existing HTTP/IPC consumers; an OS-neutral domain slice has no UI, MCP, concrete OS API, model or DB dependency. Use explicit composition over singletons as each seam moves. Modular monolith first.

**Alternatives:** Whole rewrite (unbounded compatibility risk); generic distributed microservices (unmeasured overhead); rename existing packages Kernel (does not create independence).

**Trade-off/compatibility:** Temporary adapters/legacy projections are intentional migration cost. One authority must remain; no mirrored mutable registry/policy. No broad resource-specific rewrite or mandatory optional subsystem.

**Migration/rollback:** Golden old HTTP/stdio snapshots first, then one delegation seam. Keep thin compatibility facade; revert delegation/extraction together. No wire/schema conversion in first slice.

**Acceptance/open question:** Cache/describe causes zero provider calls; existing fixtures equal; core compiles/tests without UI/model package. Which bounded operation first after security gates? Prefer saved extension observation, not native capture.

## ADR-M20-002 — Separate authenticated identity, routing and permission

**Context/evidence:** `network/presence.go:41` hello checks self-declared IDs; `ai/access.go:10` denies IP-only grants; Android streaming still stores/trusts IP (`../lib/screens/home_screen.dart:260/:325`). External `extensions/external_protocol.go:88` proves pinned key possession and `external_server.go:196` scopes grant.

**Proposal:** Explicit principal trust levels and namespace keys; route/location/name never grants authority. Permission scoped to principal/resource/action/session or durable grant with generation/expiry. Consent channel is separate; absent approved channel returns approval_required. Authenticate new paths without silently upgrading legacy claims.

**Alternatives:** Trust discovered ID/IP (spoof/reuse); one shared device-wide grant (excess privilege); impose external protocol on Android immediately (breaking untested interoperability).

**Trade-off/compatibility:** Legacy Nearby remains explicitly unverified during negotiated migration. External pinned TLS/DPAPI retained. Existing allow-once/always-allow UX survives only with defined resource scope and revocation behavior.

**Migration/rollback:** Inventory current grants, translate on copies with explicit legacy marker; never infer a new authenticated grant. Add negotiated opt-in adapter, preserve golden packets. Rollback restores old reader/data backup, not silently weaker fresh access.

**Acceptance/open question:** Spoofed/replaced/reused-address principal cannot inherit grant/history; denial/revoke before read/capture; copied external grant rejected after confirmed revoke. Production Firebase identity/rules and key rotation/recovery remain review items.

## ADR-M20-003 — Keep presence, readiness, sessions and observation freshness independent

**Context/evidence:** WASAPI enumeration does not activate capture (`ui/audio_capability.go`); `audioipc/state.go:43` tokens protect active session; external/scale keep last good data separately from failed attempt. Adapter freshness currently depends on remote wall time (`external_manager.go:68`).

**Proposal:** Descriptor identity/capacity, operation readiness, authorization, active session and observed value are distinct typed contracts. Source timestamp/quality separate from local receipt; local monotonic age/lease timers. Unknown is a valid result. Metadata/model found never proves inference, GPU or audible audio.

**Alternatives:** One online/available boolean (misleading); probe/open every resource on lookup (side effects); clear successful value on any error (loses honest history).

**Trade-off/compatibility:** More explicit state is necessary; v1 fields retained via projections. Numeric zero and structured job payload remain distinct. Replay verification stays a file/UI declaration, never independent certification.

**Migration/rollback:** Add receipt/typed state internally, prove old public shapes unchanged, then expose optional fields only through reviewed versions. No activation/persistence changes with a descriptor extraction. Roll back projection without erasing last successful observation.

**Acceptance/open question:** Empty enumeration != failure; busy/failed start cannot overwrite active; failure after zero/success is stale with latest error; source clock skew does not silently refresh a reading. Per-operation freshness budgets need measured/use-case decisions.

## ADR-M20-004 — Central session admission and bounded lifecycle/events

**Context/evidence:** Per-feature mutex/epoch guards work but are scattered; TCP accepts unbounded goroutines (`transfer/server.go:104`), shared signals destructively drain (`ui/server.go:992`), tray os.Exit bypasses deferred teardown. External provider executes under server mutex (`external_server.go:149/:216`).

**Proposal:** Atomic per-resource capacity, unique session/generation, context/lease, idempotent release and terminal reason. Track connection/provider ownership; bounded event slots with cursor/overflow/resync. Never hold global state lock while invoking provider code. Declare cancellation requested vs native stopped.

**Alternatives:** One global lock (head-of-line blocking); arbitrary goroutines (unbounded); durable event platform now (premature dependency).

**Trade-off/compatibility:** Preserve single-session guards initially; centralization only after parity. Slow consumers may lose/coalesce data with explicit resync; do not claim exactly-once delivery. Multi-device groups later have independent member grants, required/optional policy and partial rollback, no silent failover.

**Migration/rollback:** Wrap one operation, retain old cleanup owner until ownership handoff tested. Avoid dual-closing handles. Revert handoff as a unit; active sessions are drained, not migrated live.

**Acceptance/open question:** Twenty concurrent exclusive requests yield <=one holder; Stop/revoke/disconnect return to settled handle/goroutine baseline; no stale token result, no callbacks deadlocking. Native COM/PCSC cancellation and blocked HTTP writers need physical/negative tests.

## ADR-M20-005 — Repositories first; storage engine decision later

**Context/evidence:** Plain JSON config/history/WAN, temp+rename extension config, current-user DPAPI credentials and RAM observations are separate stores. Config load ignores parse errors; history rewrites under lock. Android history is bounded/serialized; browser duplicates some presentation/chat state.

**Proposal:** Narrow domain repositories and CredentialStore around current files. Preserve desired config vs observations vs active sessions. Consider SQLite only after transaction/pagination/crash/packaging evidence; no driver now. Media/datasets/model weights stay outside kernel database.

**Alternatives:** Force SQLite immediately (migration/driver risk); keep all JSON forever without boundaries (contention/corruption); generic CRUD store (hides invariants); shared LAN database (wrong authority/failure domain).

**Trade-off/compatibility:** WAL has single-writer/checkpoint/local-filesystem constraints, not distributed consensus/encryption. DPAPI files are user-bound, not portable backups. Define credential export/recovery threat model separately.

**Migration/rollback:** Versioned migration on copies with untouched legacy backup, one writer/cutover, no divergent trust dual-write. Rollback compatible binary and legacy data together. Never restore active capture/grants from observation cache after restart.

**Acceptance/open question:** Disk-full/corruption/kill-write/restart/backup restore do not silently replace identity or expand grants; errors visible. Retention limits, encryption needs and pure-Go/CGO packaging/driver license remain undecided.

## ADR-M20-006 — Extend through validated providers/profiles, not unrestricted plugins

**Context/evidence:** `extensions/adapter.go:26` provides a small provider contract; SupportedAdapterManifests allowlists only temperature/Job. `adapterhost` already shares TLS/discovery lifecycle. Providers are compiled Go code, not an arbitrary installer/sandbox. One external pairing/grant slot is a deliberate current limit.

**Proposal:** Reuse protocol/identity/grants, later add versioned registration/config profiles for installed protocol semantics. Separate declarative profile, programmable provider and composite DAG. Validate platform/version/schema/resource scope/provenance; desired enabled != ready. No eval, Go plugins, executable UI, remote install or automatic grant on discovery.

**Alternatives:** Core switch per model forever (scales poorly); accept arbitrary manifest/type now (bypasses old scope); new transport/pairing stack (duplicates security); runtime container/framework by default (unmeasured overhead).

**Trade-off/compatibility:** Generic envelope with operation-specific schemas, not universal untyped payload. New semantics still require an isolated provider; no promise arbitrary hardware is config-only. Process separation is not OS sandboxing.

**Migration/rollback:** Preserve v1 approved manifest/typed observations and legacy temperature operation default. Add a second configuration-only profile fixture before widening catalog. Disable new registration and restore old allowlist without reinterpreting old grants.

**Acceptance/open question:** Second compatible device profile without core edit; malformed/oversized/unknown mapping/version/conflict rejected, no grant inheritance/revoke leakage, current simulators and Job pass. Provider quota/isolation mechanism and multiple grant slots need separate review.

## ADR-M20-007 — Authoritative headless service; UI is a client

**Context/evidence:** `launcher.go:77` owns snapshot pipes, tray and HTTP; `Run` never returns and Exit uses os.Exit. Media and some permission state live in browser/widgets. `audioipc/pipe_windows.go:27/:96/:161` offers a strong reusable same-user boundary, not a full command service.

**Proposal:** Root runtime owns lifecycle/policy; UI/MCP/CLI attach via authenticated local adapters. Headless means no dashboard/model prerequisite for allowed cached/metadata/fresh operations, not bypassing OS permissions. Preserve browser media as a UI-dependent provider initially; no consent channel means approval_required. Defer Windows service/session-0 promise until tested.

**Alternatives:** Treat --minimized as headless (tray/Win32 coupling remains); make MCP owner (duplicate state/changes contract); move capture to new runtime now (new dependencies/hardware regression).

**Trade-off/compatibility:** Keep current pipe versions and snapshots; future commands require scoped authorization/rate limits, not extension of read-only tools by implication. Same-user malicious code is outside current pipe's app-auth guarantee.

**Migration/rollback:** Extract composition, not protocol rewrite. Attach old launcher to same authority; retain default desktop startup until headless lifecycle parity. Stop/drain before reverting owner, no two authorities on same pipe/resource.

**Acceptance/open question:** GUI absent/two clients/restart/denied/revoke/shutdown/attach-detach pass; no orphan captures or credentials; headless CPU/RAM measured including children. Per-user console/service mode and independent consent channel require maintainer decision.

## ADR-M20-008 — Separate UI schemas/layout from core; public SDKs last

**Context/evidence:** Current embedded UI uses CSS variables, reusable controls and static global JS; Replay engine is pure JS shared by UI/CJS CLI. Four MCP tools are stable. Current UI has no general schema/layout/window API and contains gradients/fixed panels.

**Proposal:** Keep existing UI technology; later split resource/operation/presentation contracts, trusted widgets and bounded text-only fallback. Versioned manual layout/templates/preview/apply(expected revision)/undo; floating collapsed resizable assistant. Later agent layout permission never changes resource grants. Public **Go, Python and Android only** after core, extensions, headless, UI and stabilization; complete developer docs/conformance/examples at final release. Internal fixtures/ADRs/notes continue now.

**Alternatives:** UI framework rewrite (unsupported); executable extension HTML/JS (unsafe); SDK-first (freezes wrong authority); port replay rules to every language (divergence); add public JS/Dart/Rust SDKs (outside maintainer scope).

**Trade-off/compatibility:** Existing CJS experiment shim/v1 imports/exports stay supported; UI renderer stays outside core. Unknown widget requires safe fallback, not arbitrary execution. Native detachable multi-monitor windows are a separate feasibility item.

**Migration/rollback:** One screen/component at a time behind compatible endpoints, retain legacy renderer/template version. Undo/revert presentation only, never resource consent. Final SDKs consume one versioned protocol/security model and shared golden fixtures, no duplicated evaluator/auth logic.

**Acceptance/open question:** Import/schema limits, unknown widget, narrow/themes/focus, stale/denied state, no auto-activation, revision conflicts, secret-free exports and manual/offline use. Final docs include installation/API/protocol/security/provider/MCP/headless/migration/troubleshooting and real minimal examples. No final SDK package/renderer/framework selected now.

## Maintainer decision gate

- Review R01/R02 release severity, unknown preview clients and production WAN trust evidence.
- Approve/reject only the single R01 containment slice in audit §12, or explicitly choose a different bounded scope.
- Record storage/credential/retention/service-mode choices; obtain a native pointer review and a supported race-test environment without assuming tests passed.
- Keep physical positives, two-machine LAN/Direct P2P, headless measurements, scale accuracy and future transport tests open.

All records remain proposed. **Stop here; no implementation during this audit.**
