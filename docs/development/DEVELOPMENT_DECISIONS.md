# Development decisions

Append-only engineering decisions; original Master Architecture, audit, ADRs and milestone reports remain historical evidence.

## DEV-000 — Autonomous authority and actual resume (2026-12-06)

The maintainer explicitly activated Autonomous Execution Plan v1. Follow its ordered gates and continue routine accepted slices without milestone approval. This supersedes historical stop-for-review wording, not compatibility/security or external-action restrictions. ADR-M20-000–008 are accepted direction, not implemented facts. Verify R01/R02 rather than repeat; current HEAD and preserved uncommitted source/tests match their reports. R05 follows. No new UI before P7, public SDKs/docs last, no full application builds/commit/push/dependency install.

Reversal: maintainer can pause/revise authority; preserve exact checkpoints. No durable data change results from this decision.

## DEV-001 — Stage local ingress constraints and authority separately (2026-12-06)

Related ADRs: M20-000, M20-002, M20-007. Audit R05: local APIs lack common Host/method/auth/body policy. R02's fixed header and loopback guard are containment checks, not local-user authentication.

Choice: first centralize compatible constraints at the real HTTP serving boundary (20.3a), then origin-scoped bearer bootstrap via launcher/current-user verified-owner IPC (20.3b). Keep provider handlers, protocol bodies, MCP snapshots and existing same-user pipe contracts. Inventory/migrate known local diagnostic callers. All browser API media paths currently use fetch; native WebRTC uses srcObject, and static AudioWorklet assets need no authority. Gate browser polling/approval until authenticated bootstrap succeeds.

Alternatives: anonymous GET/root-issued session (no user authority); fixed header (client can choose it); Host-wide HttpOnly cookie alone (cookies cross TCP ports and can reach another local service); wholesale local API rewrite (unnecessary compatibility risk). None is selected. No claim of protection from hostile same-user code/compromised renderer or authenticated Nearby identity.

Impact: 20.3a alone remains partial R05. Before denying old anonymous tools, supply an equivalent same-user bootstrap and preserve their operation semantics. Public-client incompatibility requires maintainer intervention. Roll back each narrow hook/files independently; never reset cumulative R01/R02 edits.

## DEV-002 — Current-user local API authority (2026-12-06)

20.3b uses the existing go-winio/SID/owner verification conventions in a separate bootstrap-only pipe. Launcher/current-user tools obtain one-use30s tickets, exchanged for eight-hour per-process random session bearers. Digests only in bounded RAM; browser origin-bound sessionStorage supports reload. No cookies, anonymous-root credential issuance, new dependency, remote peer authentication or durable grant migration. All API reads/mutations protected; static assets remain public. Existing24 local QA clients migrate; unsupported anonymous/old-binary clients fail explicitly. Main no longer trusts a listening TCP port as proof of app ownership; launch arguments are redacted. Standard-library opaque CSPRNG tokens, not a new Nearby cryptographic protocol.

Acceptance: Go fullPASS59.238s; JS312PASS after test-browser fixture correction (no auth bypass); Flutter136PASS; real isolated owner-verified pipe tests. Same-user hostile code/compromised renderer, deployed apps and physical interoperability are not certified. Session authorization applies per request; general active-session revocation is P4. Reversal must roll back browser/launcher/tools/authority together while preserving20.3a constraints andR01/R02.

## DEV-003 — Bound socket ingress without truncating bulk files (2026-12-06)

Related ADR-M20-000/004/007; R06/R19. Use1MiB initial header/10s read,64 total admitted handlers across generations,30s sliding file idle,15s control/ACK writes and1s Stop join. Retain LF/CRLF/clean-EOF/leading-blank compatibility and the original buffered file payload. Do not apply a header cap to the file stream or invent a whole-file duration ceiling. Existing staging/ACK semantics preserved. Stop cancels/closes owned sockets and retains blocked callback slots until return; no false claim of forcibly stopping Go/native code. Strict old-run ownership prevents cleanup cancelling new runs. Remove implicit first-peer signaling target; actual selected UI routes still work.

Alternatives: read whole connection with a cap (breaks bulk framing), global short file deadline (breaks valid slow transfers), unbounded goroutine per accept (retains exposure), unlimited WaitGroup join (Stop can hang), releasing slots on requested cancel (restarts evade bound). Rejected. No new peer authentication protocol. Bounds are conservative explicit limits to measure at P7, not proven capacity/SLA. Rollback server lifecycle/header helper as one owned unit, retain earlier security work.

## DEV-004 — Portable contracts before new orchestration (2026-12-06)

ADR-M20-001/003/008, R10/R13/R16: move existing saved extension DTOs into stdlib-only internal/resource with extensions aliases, characterized by goldens run before extraction. Inject the existing Manager through SnapshotQuery in Workspace. No second mutable registry or general unused provider framework. Full Go/JS and test-only Linux cross-compile pass; wire fields and four MCP tools remain compatible. Broader native/UI coupling and whole P1 gate remain open. Reversal is aliases and consumers together; no durable migration.

## DEV-005 — Typed detached snapshots before freshness changes (2026-12-06)

Current snapshots encode/decode JSON under manager locks and ignore copy errors. Prefer explicit copies of actual mutable members, preserving nil/empty/zero and ownership. Baseline for two saved capabilities is 57,405ns/op,8,581B/op,33allocs/op; measure after the change without claiming scale. Fix the existing Agent timestamp input alias within the same copy boundary. Source-clock freshness is deliberately separate: backend, browser expiry and adapter validation must be examined together to avoid contradictory state. No new grant/cache/provider call or schema change.

## DEV-006 — Extract the whole saved data graph, preserve providers (2026-12-06)

M21c, ADR-M20-001/003: a portable extension DTO alone leaves Workspace data tied to AI and Windows IPC packages. Move its complete data-only graph into resource and retain old package aliases/constants; leave native state, probes, IPC, handler and coordinator execution unchanged. First characterize full Workspace JSON and every MCP input/output schema. The before-extraction four-schema golden is 27,933 bytes/SHA256 B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E. Alias compatibility is tested; no second authority or public contract redesign. Reversal is this DTO graph and aliases together. A general indexed registry/cached lookup is deferred until a real caller needs it: current Workspace/Agent list all saved capabilities, and fresh-job approval already validates exact identity/scope under its own owner lock.

## DEV-007 — Reuse the real read-only provider port (2026-12-06)

M21d, ADR-M20-001/006: the existing authenticated AdapterServer already consumes one bound typed provider, implemented by temperature and local JobFileProvider. Move that interface/value/function adapter into the portable package, with legacy aliases. No generalized command API, dispatcher or duplicate policy. Provider execution remains under current server ownership and grants; the existing under-mutex provider risk R09 remains for P4/P5. Add context as an explicit stdlib domain dependency and test both real implementations through the port. No public SDK packaging.

## DEV-008 — Local receipt freshness with HTTP-only optional metadata (2026-12-06)

M21e, ADR-M20-003, R16: source ObservedAt is not Windows receipt. The external renderer also expires against that remote clock, so changing only Go would disagree with UI. Keep source validation/time unchanged; accepted read sets local receipt in its existing owner, and a pure elapsed-age rule drives stale. Add optional last_observation_received_at to extension State only, copying it at snapshot boundaries. This additive desktop status metadata enables the existing timer without extra polling; it is absent from the external adapter protocol and four MCP/Workspace schemas. Do not repurpose ObservedAt, reset TTL on metadata/reload, or add a second cache. Existing file timestamps remain declarations; recent receipt proves no measurement recency or independent job execution. Roll back owner/helper/status-metadata and timer together; no durable migration.

## DEV-009 — Portable metadata orchestration before shared COM extraction (2026-12-06)

M21f, ADR-M20-001/003: existing capabilities.Discover has a real production consumer in the stdio list_windows_capabilities tool and sequential metadata semantics. The UI's WindowsView call is a test consumer; the actual audio HTTP handler uses its separate existing discovery projection. Move view types and the actual MCP query into resource behind audio/Ollama function ports; keep config/provider wiring in the compatibility adapter. Do not create a registry, new HTTP route or move native capture. Inspecting native code confirms enumeration shares COM primitives with capture and opt-in default-switch tests. A later Windows provider extraction must move those shared helpers once, preserving cleanup/thread ownership; duplicating enumeration or claiming MCP independent while it imports UI is rejected. This slice addresses portable query rules first, with exact schema parity.

## DEV-010 — Maintainer UI reference at the correct gate (2026-12-06)

The maintainer explicitly designated `NearMitra_AI_Desktop_UI/` as the reference for future dynamic Windows UI, including Home, Settings and components. Analyze the entire folder at P8 only after P7 passes; derive the actual design/component inventory then and preserve existing feature parity. The folder is maintainer input and remains untouched during Core work. This is not authorization to install its dependencies or change the desktop stack without the existing compatibility/dependency review. Maintain small coherent modules and explicit boundaries now so later presentation changes do not rewrite resource policy/providers.

## DEV-011 — One shared WASAPI primitive owner (2026-12-06)

M21g, ADR-M20-001/003: metadata and capture use the same COM/thread/device helpers. Move them once into internal/windowsaudio, retain narrow UI aliases/forwarders and make the existing vtable method exported internally. Keep DLL/procs private; a small CreateCOM helper supports the existing opt-in policy test without mutable exported proc state. Move metadata observation/projection into that provider, retain UI's enumeration injection and one-result legacy projection; MCP calls the provider directly. No capture/PCM/session state extraction in this slice. Preserve apartment/release/error behavior and honest cancellation, exact HTTP/MCP contracts; test dependency boundaries and fixtures before claiming the UI edge removed. Unsafe-pointer warning relocation is validation debt, not remediation. Rollback the whole owned helper/provider hook as a unit.

## DEV-012 — Observation binding is separate from authentication (2026-12-06)

M21h, ADR-M20-001/002/003: both extension owners repeat four reported-scope comparisons. Extract comparable OperationRef and a typed binding error with closed kind/field enums at those real acceptance boundaries. Keep instance/suffix derivation, TLS/trust/grants and payload/time policies with existing owners. Translate typed binding errors to legacy `invalid_observation` before status projection: transport `identity_mismatch` would wrongly change pairing for a malformed reading. No new registry, global namespace authority, permission or wire/schema/settings change. Reversal is matcher and both consumers together.

## DEV-013 — Portable reported-job rules, Windows I/O stays in provider (2026-12-06)

M21i, ADR-M20-001/003: validJob is pure regexp/status/time logic inside a Windows file and already has three real consumers. Move it once to resource with explicit now; keep a time.Now compatibility wrapper and all file/path/drive checks in extensions. Preserve +5s acceptance and unlimited past declaration age; do not imply job execution/recency or add a freshness policy. Only stdlib regexp is added to the domain allowlist; no dependencies or wire fields. Reversal is rule plus wrapper, no data migration.

## DEV-014 — Typed cached Workspace boundary, existing owner stays (2026-12-06)

M21j, ADR-M20-001/003: cloneWorkspace currently JSON-encodes/decodes under the UI owner mutex and ignores failures. Characterize valid wire/copy semantics first, then use a pure typed deep copy at the same real boundary. Preserve empty-slice omission, zero/job semantics and detached pointer/time behavior; reuse CloneObservation. Invalid internal numeric data remains invalid instead of silently erasing the entire snapshot. No provider, permission, freshness or lifecycle change and no second cache. Benchmark the same small saved fixture before/after without throughput/capacity promises. Roll back clone and wrapper together.

## DEV-015 — Selection effects without a second state owner (2026-12-06)

M21k, ADR-M20-001/002/003: refreshLocked combines matching platform peer models, pure selection effects and authoritative mutation/cancellation. Keep the existing ordered search/conversion and all ownership in UI; extract only the decision over previous/already-matched portable values. Return a detached next selection and explicit effects, applied under the same mutex and in the same order. Preserve even the weaker legacy no-match behavior and claimed-ID matching; extraction must not silently claim authenticated identity or change durable trust/cancellation. Existing P2/P4 risks remain. No second cache, provider query or generic dispatcher.

## DEV-016 — Transport facts before portable battery outcomes (2026-12-06)

M21l, ADR-M20-001/003: the existing owner interprets a transfer error/raw sensor map inside applyBatteryLocked. Introduce only typed whitelisted reply facts, translate at the UI edge and extract the same result decision. Preserve lazy error interpretation after deadline/association checks through a shared route/session predicate. Keep source identity policy, epochs, cancellation, 90s request, providers and owner state unchanged. Failure retains old LastSuccess and live timestamp identity; success alone replaces it. This transition is not an immutable snapshot boundary and must not apply Round/JSON canonicalization to owner state. No GPS, raw response/error text, credentials or new permission enter the portable result.

## DEV-017 — Compose one scale owner, inject saved view only (2026-12-06)

M21m, ADR-M20-001/003: Workspace owns no scale read policy; its concrete pointer and initLocked constructor prevent portable owner extraction and force HTTP scale reads through an unrelated mutex. Keep the existing scale owner in UI composition behind one sync.Once accessor. Inject its cached snapshot as a required private port, and send the existing explicit scale action to the same accessor. Do not add a fallback DTO or duplicate scale. Bind all audited snapshot fixtures explicitly; change only test wiring, preserving prior assertions. Lazy construction makes no provider request. This is composition extraction, not lifecycle/freshness/permission or gateway control redesign.

## DEV-018 — Bind config at the existing metadata invocation (2026-12-06)

M21n, ADR-M20-001/003: a readiness port needs only context and a typed observation; passing My AI config through the owner is platform/config coupling. Bind GetConfig and DiscoverLocalOllama at UI composition, read config only when the existing explicit-check goroutine invokes the callback, and let the unchanged provider hold one consistent selected-model snapshot. Do not cache config at construction or add probes. Use actual production composition and fake metadata to characterize timing before/after, with the saved-cache no-request tests retained.

## DEV-019 — Fixed namespace evidence without invented registration (2026-12-06)

M21o, ADR-M20-001/006: existing capability composition is one bundled simulator plus one paired external slot, with two mutually exclusive approved profiles. ValidateManifest rejects duplicates inside one declaration; it neither reserves identifiers globally nor proves runtime support for every declared list. Characterize that actual supported composition, exact reference tuples and cached no-read behavior in tests only. Do not add unused global registry/dedup APIs, claim arbitrary registration lifecycle, or invent SourceID on unobserved descriptors. Broader extension runtime belongs to P5 and identity/trust remain separate.

## DEV-020 — Capture once, project only visited cached peers (2026-12-06)

M21p, ADR-M20-001/002/003: a full []WorkspacePeer projection would add a second O(n) materialization even when selection stops at the first peer. Use a small named visitor port over the copied discovery batch instead. Acquire immediately before owner.mu as before; visit synchronously/by value, restart index0 each time and stop on false. Same-selection select scans the same captured batch twice, so a consuming iterator is incompatible. Keep model projection and existing sorted/cache semantics at UI composition; the domain imports no models/network. The UI list stops after its100th append to avoid projecting a101st entry. This is metadata plumbing, never identity proof or discovery/provider execution.

## DEV-021 — Decode completed phone replies only after admission (2026-12-06)

M21q, ADR-M20-001/003: eagerly converting network returns into typed facts would interpret stale/disconnected errors before the existing admission checks. Return a narrow internal nonserializable completion from the phone port instead. UI captures raw data/error; the existing owner calls it once only after deadline/route association and with current context, then uses the existing pure outcome. Preserve completion-time sampling and the second deadline read in the codec. Nil is an empty completion event, not cancellation or a skipped channel send. No extra request, capability, grant or generic command runner. Completion callbacks are trusted bounded decoding, not I/O or arbitrary external code loading.

## DEV-022 — Move the sole owner, preserve adapters and assertion coverage (2026-12-06)

M21r, ADR-M20-001/003: portable ports now exist for every Workspace dependency, so move the actual state/mutex/orchestration once into resource. UI holds the Core owner directly; no alias exposing private state, mirrored state or exported test-only setters. Move private-owner tests with it; keep raw decoder/HTTP/platform integrations at their adapters. A shared actual completion transition makes raw codec tests reusable without a fake UI owner. Required ports are injected, optional query/emission remain optional, constructor is inert. Preserve existing weaknesses for separately scoped lifecycle/policy phases; a package move must not silently change grants, cancellation, callback locking, schemas or root runtime ownership.

## DEV-023 — Establish legacy identity facts before trust migration (2026-12-06)

M22a, ADR-M20-002: a TCP hello or reachable route is not key possession, and a pinned adapter key is not an Android Nearby identity. Map actual current consumers and goldens before extracting or negotiating identity/policy. Preserve working legacy transfers/approvals and authenticated adapters; do not turn claims into grants by renaming a type. Only synthetic fixtures, no real-data migration/authentication rewrite, and no new sensitive dispatch. P2 acceptance remains spoof/replacement/reuse/downgrade and scoped migration evidence, not an inventory completion label.

## DEV-024 — Portable legacy AI policy is not authentication (2026-12-06)

M22b, ADR-M20-002: PeerAllowed/SharedAccess already decide TCP generation admission, per-delta revocation and local status. Move their pure boolean/string rule once into resource behind exact old signatures/config projections. Keep legacy in the function names and docs; presented aliases are unverified claims. Preserve address-can-deny-but-never-grant behavior, all-alias revoke precedence and exact reasons. This is policy dependency separation, not permission expansion, a new authenticated principal or durable grant migration. New standard-channel design/negotiation and trust-store cutover remain separate authorization-sensitive work.

## DEV-025 — Correlate existing ACKs without identity claims (2026-12-06)

M22c, ADR-M20-002/005: Windows currently accepts a delivered ACK regardless of msg_id, while the inspected Android source already returns/checks this existing field. For a sent nonempty ID, require exact ACK equality; retain old empty-ID behavior explicitly as uncorrelated legacy compatibility. Preserve type/status precedence and no-ACK branch; add only a fixed redacted mismatch error. This fixes attribution to a particular message/transfer, not cryptographic sender identity or issuer-scoped history dedup. No wire extension, Android change or new protocol.

## DEV-026 — Characterize history collisions before scoped writes (2026-12-06)

M22d/e, ADR-M20-002/005: unversioned ChatMessage arrays and many ID-only update/read consumers prevent safely changing AddMessage dedup alone. Characterize collisions/status/reactions/aliases on temporary data first. For two existing forwarding/file reads, move ID lookup to chat and reject multiple saved matches under one readlock. Keep unique results/API/storage unchanged, including legacy empty-ID unique lookup and shallow Attachment semantics. This narrow fail-closed query needs no schema migration; it does not recover overwritten history, infer issuer identity or fix all R20. Broader scoped write/update migration must cover every caller and use copies before real-data authorization.

## DEV-027 — Reuse existing SPKI utility without inventing trust (2026-12-06)

M22f, ADR-M20-002: adapter server/client already use the same SPKI SHA256/lowercase pin rules. Extract only those pure byte/format functions into internal identity, consumed through current wrappers. Fingerprint/format alone is no authentication proof; TLS still proves key possession and the current user-approved pin remains the trust root. Keep cert/date/clock/network/grant owners unchanged, and do not silently apply the adapter protocol or old grants to Nearby peers. No new crypto primitive, identity store or protocol.

## DEV-028 — Bind actual adapter transport evidence to one request (2026-12-06)

M22g, ADR-M20-002/006: the next reusable seam is an actually consumed private result envelope, rather than another unused principal type or treating pin-policy acceptance as completed authentication. Keep wire DTO unchanged; mint evidence only inside the real pinned HTTP transport after complete success, and consume it against one freshly identified request before owner acceptance. Bind route/key/profile/action separately, plus an ephemeral per-attempt identity to reject replay. Internal missing/mismatched evidence is a provider-port failure, not remote identity mismatch; no accidental pairing-state policy change. Explicit simulated transport fixtures may mint test evidence; production exposes no constructor from untrusted strings/certs/ConnectionState. Existing grants, approval/epochs and current-user boundaries stay authoritative.

## DEV-029 — Separate the proposed authenticated Nearby profile from legacy compatibility (2026-12-06)

M22h, ADR-M20-002/004: actual Nearby hello and subsequent payload sockets prove no cryptographic identity; adapter-v1 pinned server plus bearer grant is not mutual Nearby authentication. Document a concrete default-off resource-channel proposal, with both endpoint key proofs, explicit namespaces, negotiated supported profile, scope/revoke generation and no plaintext/WAN fallback. Preserve current legacy chat/files/media and adapter/MCP behavior. Do not add an unused VerifiedPeer DTO or mint a principal from discovery/pin text. The document is a proposal, not a final wire/SDK contract. New deployment, durable key/grant semantics and Android provisioning/recovery remain specific decisions; no real grant migration or existing permission upgrade. Test-only feasibility is the next safe dependent step; it is not already established by adapter tests. See MILESTONE_22_H_NEARBY_AUTH_PROFILE.md for acceptance and rollback.

## DEV-030 — Omit compute claims that discovery has not observed (2026-12-06)

M22i, R13: active sendBeacon emits invented RAM/GPU/load/capabilities/model lists, not just UI text. Existing optional fields support omission, and current clients have no requirement for those invented values. Keep known Windows architecture and every unrelated header/config field exactly, including the legacy Gemini-only top-level Model mapping. Extract the actual header expression into a private inert testable builder; do not add hardware/model probes, telemetry, availability flags, an alternative registry or settings. Remove only unsupported outbound claims and now-unused literal helpers. Configuration/share intent remains distinct from model/runtime readiness. Incoming peer reports remain unverified; unrelated UI/CCTV demos are not fixed or certified here. See MILESTONE_22_I_HONEST_DISCOVERY_METADATA.md for RED/PASS evidence and scoped rollback.

## DEV-031 — Test TLS feasibility without claiming a Nearby implementation (2026-12-06)

M22j, ADR-M20-002: memory-only standard Go TLS1.3 mutual-pin/ALPN/certificate/cancellation fixtures are safe evidence before a production profile decision. Keep them explicitly test-only, with no persisted identity, grant model, public protocol, listener or unused runtime principal API. A client returning from TLS1.3 Handshake is not by itself evidence that the server has accepted client proof; the fixture reads a server post-handshake marker before writing. Cancellation may attempt transport I/O; assert bounded completion/no marker handling, not zero I/O. These observations guide the proposed consumer boundary, not Android support or resource authorization. Actual scoped control and production integration remain unimplemented. See MILESTONE_22_J_TLS_FEASIBILITY.md; rollback only J test/report additions.

## DEV-032 — Correct simulated provenance and contain one actual HTML insertion (2026-12-06)

M22k, R13/newR22, ADR-M20-000/003/008: active browser overlay/graph/export examples are generated, even when the decoded preview is real. Keep the existing view/controls and real pixel/media paths, label generated analytics consistently in UI/data/export, and deny an untested Vector DB readiness assertion. Unverified peer names enter this console through JSON; escape text before fixed highlighting, not just JSON serialization. Scope the security claim to this insertion. Retained native defaults and dormant provider/model markdown/raw result rendering remain open; no new analytics or global renderer certificate.

Use actual mocked-function behavior/security tests for future maintenance. A one-time comparison proves23 media/control bodies/pixel processing/box-pilot unchanged for this patch; do not permanently hash-lock whole function bodies or the detector merely to preserve this source snapshot. Keep a behavioral guard that the original decoded-video object reaches boxPilot before drawing/filtering instead. This allows future intentional internal refactors while protecting the boundary. No provider consent/model/media behavior changes; rollback only K's owned mixed-file hunks and new test/report additions.

## DEV-033 — Maintainer approves limited authenticated-channel direction (2026-12-06)

Explicit answer to the consolidated H architecture question: **“हाँ, इसी सीमित दिशा में आगे बढ़ो”**. Accepted: a separate default-off TLS channel, both devices' verified keys, a new identity/permission namespace and no automatic transfer of historical ID/IP grants. Preserve installed Android/legacy chat/files/MCP; source/test-first incremental implementation. The asked §4 direction gate is resolved and must not be requested again. No automatic pairing, broad resource grant, existing credential migration, dependencies, full application build, commit/push or physical activation follows. Final public protocol/SDK is not declared from the proposal or J fixtures.

## DEV-034 — Reuse the actual OS secret primitive before new identity storage (2026-12-06)

M22l, ADR-M20-002/005: the approved channel needs current-user protected keys; avoid a second DPAPI implementation. First extract only native byte protect/unprotect from the real existing extension credential path, with old JSON/file/error/atomic-save semantics retained by its wrapper. Return copied bytes after native release, test frozen legacy interoperability and temporary fixture failures. This is a small concrete prerequisite, not a full P3 storage redesign, new global repository, wire/grant change or real migration. New domain/kernel rules do not import Windows crypto. Subsequent new namespace/provisioning must fail closed on corrupt/absent configuration and never silently regenerate trusted identity.

## DEV-035 — Prove the approved channel before exporting resources (2026-12-07)

M22m, ADR-M20-002/004: integrate only a default-off constant-metadata operation with explicit new-namespace provisioning and one RAM client-key/scope/expiry owner. Standard mutual TLS proves both approved keys; the actual completed server handshake and fresh post-handshake challenge precede request acceptance. Bound frames, admission, deadlines and shutdown; no implicit legacy trust, resource provider, fallback or SDK. Existing key protection is reused, not copied. Provisioning never repairs/replaces prior bytes and runtime load is inert on failure. The root opts in explicitly, rejects unapplied options on an existing instance and closes its owner before the existing tray's os.Exit. Scope is process-lifetime metadata, not a reusable broad resource grant. Observed subnet restrictions do not prove physical proximity or authentication. New-namespace source containment does not fix legacy Nearby or Android grants, secret recovery, physical interoperability or P6 lifecycle. GUI-packaged console attachment remains NOT RUN. See M report and its exact regression evidence/rollback.

## DEV-036 — Test literal endpoint continuity separately from key mismatch (2026-12-07)

M22n, ADR-M20-002: a wrong-key fixture at another ephemeral port is not evidence for exact address reuse. Rebind the joined original address to a replacement key, require zero dispatch under the old pin, then prove a separately approved key works. Restart the original key/address and reject its old pending challenge before accepting a fresh request; old-owner cleanup must not affect a new owner. Keep this one test-only fixture, no production or grant migration. Loopback conformance is neither physical LAN nor Android support. See N report; remove only its new test and owned documentation on rollback.

## DEV-037 — Keep permission lists within their existing owner (2026-12-07)

M22o, ADR-M20-002/003: a shallow struct copy leaks mutable permission-list backing arrays after the manager releases its lock. Caller inspection confirms supported updates already use setters. Copy only AllowedPeers/RevokedPeers/TrustedDevices on four existing input/output boundaries, retaining nil/empty JSON and every scalar rather than serializing configuration or adding a permission store. Temporary tests demonstrate seven pre-fix alias/persistence failures, then fixed owner state and serialized values. This is containment of mutation authority, not authenticated peer identity, transactional read-modify-write, a race-free certificate or durable storage repair. Existing save/corruption/secret weaknesses remain P3. See O report for verified checkpoint and selective rollback.

## DEV-038 — Do not turn a scoped P2 proof into a whole-phase certificate (2026-12-07)

M22 scoped checkpoint: M/N/O now meet their bounded source/tests gates, but legacy identity/grants, actual resource/data-plane migration, broad history writes, deployed WAN and unsupported transport/physical conformance remain separate work. Preserve them as open gates; no automatic grant promotion or P7 waiver. The plan permits independent safe storage work, so the next resume is P3 config persistence/repository/error and Windows replacement preflight with temporary fault tests, not more redundant TLS fixtures or premature UI/SDK development. No DB, real migration, atomic-writer mechanism or identity-recovery policy has been selected or implemented by writing this checkpoint. See MILESTONE_22_P2_SCOPED_CHECKPOINT.md.

## DEV-039 — Consolidate P2 implementation and test the fixed current build (2026-12-07)

Latest maintainer preference: finish phase work/tests and keep one concise phase report. Builds/live tests are authorized, reusing fixed desktop/MCP outputs; no versioned copies/installers. Complete actual route snapshot/epoch/port defects and WAN restart-consent bug, including ON-preserving Shutdown versus explicit OFF, before live verification. Preserve installed data/legacy protocols; show PnP presence honestly. Final Go/JS/Flutter, affected vet, actual GUI EXE TLS/expiry, built MCP/UI and user-performed tray Exit/closed-state checks PASS. All evidence/rollback belongs to the existing P2 phase report. No automatic step to P3. Android native certificate/transport permissions now require the concrete decision documented there; no unreviewed v1 relaxation, library or Android permission added. This supersedes DEV-038's next-P3 pointer while retaining its historical evidence.

## DEV-040 — Review a certificate builder before changing v1 (2026-12-07)

Maintainer selected library review, not approval of the native-certificate profile or dependency installation. Official tagged BC ECDSA/JCA path supports opaque-key signing; an existing-cache1.79 synthetic fixture confirms0encodingcalls and generated public DER accepted/rejected by actual unchanged v1 validation. Recommend Android-only BC PKIX candidate1.87 with matching util/provider modules, native Keystore signing and no global provider/TLS replacement; LTS is a valid alternative requiring its own exact-version evidence. Actual Android/OEM/selected-release/packaging/size remain untested. New dependency requires specific approval before implementation; no production, permission, profile or build change during review. Findings/acceptance/limits in the single P2 phase report.

## DEV-041 — No dependency addition now (2026-12-07)

Maintainer explicitly answered “अभी dependency मत जोड़ो” to the concrete BC integration request. Preserve review evidence, add/download no library and keep Android certificate integration pending. This is not authorization for native-profile relaxation, new Bluetooth permissions or a key-export/provisioning workaround. Existing P2 behavior remains unchanged; other authorized work retains its original boundaries. No code/build/test-suite change for recording this decision; dependency/Android diff and documentation whitespace checks only.

## DEV-042 — Separate stored message context before mutable route aliases (2026-12-07)

P2/R20: existing message IDs are not globally unique. Use existing stored PeerID/direction/AI context (address only when claim absent), preserve JSON and route refresh, and reject ambiguous ID-only actions. Apply the boundary to actual Go reactions/status callbacks and browser merge, transfer projection and WAN updates. Bind WAN confirmation to its channel; reject duplicate pending waiters without wire changes. Query/Clear require the selected stored claim; equal IP/name/message ID cannot transfer another conversation. Legacy claims remain unauthenticated, old address-only rows are not promoted, and no historical recovery/schema migration is implied. Test-only files/VMs reproduced failures before containment; full regressions and built-UI zero-action checks pass. Reverse only current-baseline owned hunks; preserve prior milestones.

## DEV-043 — Reuse strict TLS over one explicitly selected serial stream (2026-12-07)

P2/ADR-M20-002/003: extract only the actual client exchange into describeStream and consume it through DescribeConn/root serial maintenance. Normal TCP/default-off behavior, v1 certificates, ALPN/challenge/pins/metadata and four MCP contracts remain unchanged. Windows COM selection is explicit fixed8N1 with bounded admission/buffers/deadlines; no enumeration/commands/fallback. Cancellation requests native stop; buffers/OVERLAPPED/admission remain until real completion, and Close failure is not released as success. ReadFile/WriteFile use NULL count plus GetOverlappedResult, avoiding the existing x/sys race-wrapper nil dereference without a dependency upgrade. Mocked serial→realTLS, actual temporary-file native IO, full regressions, fixed builds and same-PC runtime checks pass; hardware remains NOT RUN. Android/profile/BLE permission decisions remain pending. Next independently authorized source slice is Windows RFCOMM, not a hidden native-certificate workaround or P3/UI/SDK jump.

## DEV-044 — Defer Android; implement independent Windows RFCOMM (2026-12-07)

Maintainer explicitly chose “Android वाला हिस्सा अभी रोककर Windows का काम जारी रखो”. No native-certificate profile, Android source/permission or dependency addition is authorized. Implement the bounded Windows RFCOMM metadata client through the existing strict TLS path, with explicit paired peer/channel, one unambiguous local-radio binding and no discovery/pairing/fallback. Extract only the stream lifecycle now actually consumed by serial and RFCOMM, keeping a shared eight-slot native limit. Mock native roles/cancellation/failures before any hardware trial. Preserve the four MCP tools, saved observations and legacy Nearby behavior. Physical RFCOMM/Android interoperability and old identity/grant migration stay separate open gates; no whole-P2 completion claim.

## DEV-045 — Prepare actual config persistence without inventing atomicity (2026-12-07)

Execution plan §4 permits independent safe Windows work while P2 Android is deferred. The RFCOMM scoped source/build/runtime gate passed; P2 overall remains open. P3 begins with one private writer callback in actual `saveUnsafe`, preserving JSON/path/mode/locks/load and RAM-before-save revocation. Save alone has no production callers. Behavioral RED then full Go/affected source, unchanged JS/Flutter baselines and actual built UI/MCP/startup byte checks PASS. No new dependency, DB, public API, atomicity/recovery/credential policy or migration. R07 remains OPEN. Next define/test recoverable Windows replacement and error/load outcomes on temporary fixtures; ReplaceFileW partial failures and ACL exposure prevent claiming unconditional all-error rollback or crash safety. Report: MILESTONE_23_P3_STORAGE.md; scoped rollback via build/p3-config-baseline.

## DEV-046 — Refuse invalid saved configuration before runtime startup (2026-12-07)

P3/R07: decode into detached state and latch a static failure for invalid/non-object/non-UTF8 or unreadable existing settings. Preserve original bytes, expose no identity/grants, block failed-owner mutators/registry work, and consume the status at the root before optional control or other runtime owners. Existing-instance focus and explicit metadata maintenance remain separate; log/directory setup still occurs. Preserve valid sparse/unknown-field/first-use behavior and RAM-before-save revocation. Full Go, five actual negative EXE profiles, valid built UI/IPC/MCP and closed-desktop checks PASS. This contains startup corruption, not write durability or credentials. A test-only Windows replacement prototype confirms partial namespace outcomes and ACL staging requirements; no wiring until startup recovery, outcome consumers and any incompatible special-file policy are resolved. Same phase report; root build/p3-load-baseline enables selective rollback. Android and all P7 gates remain unchanged.

## DEV-047 — Remove secrets from pairing diagnostics without changing pairing (2026-12-07)

P3/R21: five WAN pairing logs included the live PIN, claimed target names/IDs or raw provider error bodies. Replace only those calls with static lifecycle/result text. Test actual methods against a local backend: codes/payloads/expiry/acceptance/rejection/trust/poll cleanup remain compatible while hostile names and backend bodies cannot enter these diagnostics. RED reproduced before fix; focused/full WAN/vet and whole Go77.513s PASS. Preserve returned error/UI, existing WAN OFF/Shutdown and MCP/adapter contracts; other logs/retention remain open. No real WAN, credential migration, dependencies or new build output. Review-only writer also received conservative unknown-error and drive-type checks; it is not production wiring or approval of special-file restrictions. Transactional compatibility question remains pending under execution plan §4. Next independent analysis is existing history corruption/error handling. Same P3 report, root build/p3-redaction-baseline for selective rollback.

## DEV-048 — Guard ordinary-local settings publication and consume errors (2026-12-07)

Maintainer answered “हाँ, पहले सामान्य local settings files को सुरक्षित करो”. Reject unsupported network/UNC/linked/EFS profiles rather than falling back to truncation. Actual config owner now uses stable cooperating-writer lock + prior file-ID/hash, protected pre-payload staging and synced intent marker; native publication outcomes never collapse committed cleanup warnings into failed saves. Startup and side-effect-free MCP config reads refuse pending recovery; no auto-restore/identity repair. Keep RAM revocation live after disk failure and return per-attempt errors through existing HTTP/browser controls; failure warnings preserve inputs and do not render provider bodies. Independent review's unknown first-publish outcome and browser false-success gaps were fixed before full Go22/JS364/Flutter136, fixed builds and actual desktop/IPC/MCP gates PASS. Retain explicit limits: old disk grants after definite failed precommit, plaintext existing credentials, power loss, hostile-directory races and unbounded reads are not solved. No new dependency/DB/protocol/SDK/migration/commit/push. Same P3 report and root p3-transaction-baseline enable selective rollback; never remove real recovery artifacts blindly. Next safe slice is history corruption/error handling; Android hold and P7 gates remain.

## DEV-049 — Keep failed history read-only and distinguish persistence from delivery (2026-12-07)

P3/R07/R20/R14: keep the existing owner and JSON/context semantics. Bad read/write latches static status; mutate a candidate and publish RAM only after write success. Graceful cached Snapshot+optional existing-state error keeps independent resources available, unlike failing the whole desktop. Clear/react callers consume exact errors; LAN/WAN payloads save Sending before transmission through existing APIs. Final save failure cannot undo delivery: retain uncertainty, avoid false ticks/progress and storage500 fallback; preserve old network502 behavior as open debt. Epoch/current-context guards prevent stale poll/clear resurrection and detached async updates. Full Go22/JS384/Flutter136 and actual bad/healthy desktop/MCP gates PASS after fixing reported UI races and original400 upload contract. No history atomicity/file-policy expansion, real repair/migration or deep Attachment-immutability claim. Same P3 report, root p3-history-baseline supports scoped rollback. Next independent R21 chat diagnostic redaction, then R15 evidence; Android/P7/SDK gates remain.

## DEV-050 — Separate active incoming-chat audit from its payload (2026-12-07)

R21: register the extracted receiveIncomingChat method as the actual transfer callback; persist the full chat before static successful-save diagnostics and unchanged opted-in notifications. History errors still reach delivery ACK without success. Expected RED reproduced raw text/newline leakage; temporary text/file/folder, corrupt/post-success denied writes and candidate recovery tests PASS. This narrows one Activity Log projection only: legacy MainWindow, raw TCP metadata, historical logs and retention remain open. No new logging framework, UI policy or transport. Same P3 report; root p3-chat-log-baseline holds selective rollback.

## DEV-051 — Own each outbound folder archive and require finalization (2026-12-07)

R15/storage concurrency: existing SendFolder shared a predictable temp filename. Use an owned MkdirTemp namespace until its actual consumer returns and join ZIP/output/source close errors before dispatch. The wire/metadata/progress/ACK/timeouts body is mechanically unchanged; no new transport or numeric quota. Temporary same-name concurrent/sentinel/cleanup/fault tests and existing transfer/vet PASS; cleanup remains best effort. Source inspection rejects treating multipart RAM thresholds as established file limits. Total bytes, expanded ZIP/entry limits, cancellation and UI buffering remain separate R15 work. Same phase report; root p3-archive-baseline records isolated rollback.

## DEV-052 — Separate a live-test observer from settings publication (2026-12-07)

Three live launch attempts refused settings startup; the harness opened config for hashing after spawn. A temporary diagnostic was restored byte-for-byte; no native writer weakening or automatic recovery was justified. Add generated-temp tests for inherited-ACL normalization and actual reader-without-delete-share/error32: preserve original/stage/marker and reject retries. The final SAME desktop binary runs after all hashes move before launch; this supports the observer-contention explanation, not proof of the earlier errno. One intermediate diagnostic forgot saved WAN OFF and is invalid for no-network evidence; stopped its exact owned process, unknown request count. Require explicit WAN-OFF/loopback-endpoint preflight for every future profile before spawn. Final valid built UI/chat/all4MCP and closed checks PASS; original failures and limits remain visible. Same P3 report/checkpoints; no config production change or real-data repair.

## DEV-053 — Consume existing cancellation in receive storage (2026-12-07)

R15/lifecycle: preserve the existing owner and background API, add cooperative request/run contexts through active HTTP/TCP receive paths. Bound individual reads32KiB; check before effects, during staging/extraction/collision search, before publication and around history/dispatch. Clean only owned partials. A published folder may return path+error, and committed history/log/notification or outgoing send cannot be undone. TCP run Stop is not a post-payload peer-disconnect monitor; blocked calls/ZIP metadata remain noninterruptible. Focused generated-temp storage/consumer tests and independent review PASS; final gate tracked in the single P3 report. Numerical quotas/policy remain open. Root build/p3-cancel-baseline enables selective rollback. Separate confirmed MCP config-reader contention needs a coherent-snapshot investigation after this gate, without silently changing strict writer or durable grants.

## DEV-054 — Let a coherent metadata snapshot coexist with atomic settings replacement (2026-12-07)

R07: the actual MCP ReadAIConfig previously used the writer's strict no-delete-sharing read, allowing its observer to force recovery during a concurrent save. Introduce a private READ|DELETE/noWRITE snapshot mode consumed only by the read-only AI config path; strict writer inspection, same-object metadata/location policy, CAS/publication/recovery and pending barriers remain. A result may be the previous coherent object and model, never grant authority/latest-state proof; links0 remains conservatively refused. Expected RED then actual-consumer/native-overlap/write-denial/policy tests PASS, fullGo22/97.803s, fixed builds and final WAN-off UI/chat/cancel/all4MCP/closed checks PASS. External observers, unbounded reads and old launch errno remain unresolved. No new public API/tool/dependency/migration or permission grant. Same phase report; root p3-snapshot-baseline records isolated rollback. Next R21 active transfer/media payload diagnostics, preserving actual route/typed-event evidence; Android/P7/SDK gates remain.

## DEV-055 — Redact transfer/media audit projections, retain protocol data (2026-12-07)

R21: remove untrusted raw types/identities/receive IDs/names/reasons/error bodies from selected standard/Activity logs, retain finite labels and actual route/outcome evidence. An audit classifier never normalizes dispatch/payload or confers permission. Actual handler helpers keep provider arguments/response/error/approval and notification content intact; mocked negative/compatibility tests and independent review PASS. WholeGo22/92.874s, JS384, Flutter136 and fixed current desktop/stdioMCP/closed gates PASS. Incoming messageID logging intentionally differs from historical M14 description; no wire or client-route schema change. Broader sinks/returned-error privacy/retention remain open. Root build/p3-transfer-media-baseline enables isolated rollback; no new framework/dependency/physical action.

## DEV-056 — Measure current history before choosing a replacement (2026-12-07)

Add only bounded generated-temp benchmarks for load, detached Snapshot and an existing-row save,100/1k/10krows with64-byte text and3iterations. Initialize JSON once, exclude setup, verify persisted row count/value. Final raw metrics show increasing full-JSON load/save allocation/work; no database/driver, quota or retention choice is implied. Warm filesystem/unsynced os.WriteFile and tiny sample count prevent durability/capacity comparisons. Production history unchanged; tests/vet/fullGo PASS. Same P3 report/history evidence directory; remove only the new benchmark on rollback. Source review also exposes remaining remote-control first-peer fallback; qualify R19 and take explicit-target containment separately, preserving historical20.4 findings.

## DEV-057 — Require an explicit route for legacy CCTV remote controls (2026-12-07)

Independent P0/R19 followup while P3 remains active: historical20.4 fixed signaling, but remote-ctrl still selected the first peer after missing target/decode errors. Reject malformed/ambiguous JSON and invalid/missing IP before any dependency/provider. Keep one valid explicit-target action/value dispatch, existing Android wire/normalization and optimistic200 contract; static attempted-request audit avoids raw payload and false hardware-ACK claims. Production browser already supplies matching selected-session IP;22new mock tests freeze its guard without UI edits. ExpectedRED then2Go/20cases and existing media/privacy/selection tests plus independent review PASS; final gates tracked in existing20.4addendum. No authentication/approval claim or physical command, new protocol/permission/dependency/tool. Root build/p0-remote-control-baseline holds selective rollback. Backend session authority and provider-error/UI reconciliation remain separate P4 work.

## DEV-058 — Establish native history compatibility gaps before production adoption (2026-12-07)

Use one test-only config-package file and existing private native mechanics with generated history bytes; verify actual HistoryManager readback instead of adding another writer/framework. Ordinary first/replacement legacyJSON/UTF8/context parity passes, but hardlink semantics and absent recovery-barrier characterization establish concrete gaps. Settings-only special-file approval cannot silently become history policy; known committed cleanup warnings must publish candidate RAM, while failed/unknown outcomes need different handling. Focused/fullconfig/vet/review PASS, production sources unchanged. No atomic-history or migration feature claimed. Same P3 report/root p3-history-publication-evidence. Next independent compatible JSON map/slice ownership fix avoids changing custom concrete types or selecting a DB.

## DEV-059 — Own JSON history attachment graphs without normalizing custom values (2026-12-08)

R14/P3: copy only exact builtin JSON maps/slices after successful existing validation and before the writer, then publish only on success. Public cached queries detach those graphs. Shallow internal candidates preserve cyclic/unsupported validation and custom MarshalJSON counts; unknown concrete reference types remain a documented residual. No reflection, JSON roundtrip, schema, disk-policy or identity change. Expected RED7+2, focused/fullchat/vet/independent review and wholeGo22/JS406/Flutter136 PASS; same fixed builds PASS. Current live gate blocked by a newly running installed app, untouched. Evidence and selective rollback root build/p3-history-alias-baseline; same P3 report. History atomicity requires a separate explicit compatibility decision; next independent defect is null-entry WAN trust startup.

## DEV-060 — Validate complete saved WAN trust lists before publication (2026-12-08)

R07/P3: reject nil decoded device entries before mutating any cached map. Preserve existing valid normalization/order, top-level null/empty/no-load behavior and configured WAN mode; static diagnostic, no file repair or new grants from a partial prefix. ExpectedRED4/2partial,2tests13cases/fullWAN/vet/review and final wholeGo22/86.924s PASS. JS406/Flutter136 unchanged-source PASS retained; fixed current builds PASS. Installed app blocks live gate and remains untouched. Same P3 report; before-copy/rollback root p3-wan-trust-baseline. No production Firebase/authentication assurance, new schema/dependency/protocol or trust migration. Next history native writer awaits explicit ordinary-local compatibility decision; settings-only approval cannot extend automatically.

## DEV-061 — Inject guarded native storage into production history (2026-12-08)

After explicit ordinary-local history approval, add only a typed stdlib storage port and an opaque adapter over the existing config-owned native engine. Root composition supplies the sole production singleton; no missing-provider legacy fallback or prevalidation mkdir. Keep chat free of config/Windows/UI imports and avoid native-engine duplication/test cycles. Valid committed+warning publishes RAM then blocks future writes; failed/unknown/contradictory result preserves last cache. UI/provider tests pin initial/final-warning dispatch and existing status contracts. Legacy constructors remain named compatibility fixtures, not production safety evidence. Focused19/54, fullGo22/96.821s, JS406, Flutter136, relevantvet and final actual owned WAN-off fresh/restart/recovery/UI/all4MCP/closed gates PASS. Engine/readAI/WAN preserved; same fixed builds. Policy includes readonly refusal and unchanged existing access. No migration/DB/dependency or deployed/power-loss claim. Same P3 report, root p3-history-atomic-baseline selective rollback; credentials/numerical quotas/retention remain open before P3 exit.

## DEV-062 — Own each bundled preference staging file (2026-12-08)

R07/P3: replace predictable path+.tmp with exclusive unique same-directory stage and checked full write/Sync/Close before existing rename. Preserve preferences schema/canonical policy/ErrPreference, immediate RAM disable and late-result rejection; no extension authenticated identity/grant or provider-read change. No generic writer extraction or history-policy adoption. ExpectedRED4leaf, focused/fullExtensions/vet/review, final wholeGo22/91.416s and actual current-build hardlinked-scratch Enable/Disable/UI/all4MCP/guardedchat/closed PASS. First missing-user-action header correctly403; harness-only correction retained. Existing os.WriteFile already handled Close. No CAS/durable revocation/power-loss claim; latest-writer/old enabled disk on failedsave remain open. Same report/root p3-extension-staging-baseline selective rollback. Next credential reference format needs explicit compatibility decision; real profiles/migration remain off limits.

## DEV-063 — Protect only explicitly updated My AI keys (2026-12-08)

After explicit compatibility approval, private config refs point to new immutable DPAPI records bound to provider/profile/schema/ref. Stage/verify before configCAS; knowncommit onlyactivatesnewkey, uncertain/noncommit retainsoldruntime andorphans. Never migrate legacy keys on ordinary save or serialize hydrated keys; unknown metadata stayspreserved/failclosed. Runtime-onlyhealth/revision blocks Gemini demo/default bypass, streams/Agent beforeI/O and invalidatesoldprofiletokens without revealingrefs. Currentrevokes remainauthoritative, cloudconsent/MCP metadata and masks staycompatible. Reviewfound effectivefallback+unloadedowner edges fixed/tested; final Go22/90.848s/JS406/Flutter136/relevantvet and actualownedfakekey/restart/missing/UI/all4MCP/closed PASS. No newdependency/crypto protocol or realkeys/networkgeneration. Existing nativeengine/unlimitedcallers unchanged except opt-inboundedinspection; perrecordlimits aren't totalquotas. Source-only rollback must not run oldwriter onref-bearingprofiles; oldrecords/recovery retained, realrestore/migration/GC notauthorized. Same P3 report/rootp3-ai-credential-baseline. Next inspect WANpreferences silentwrite/corruptrewrites separately from durabletrust/auth decisions.

## DEV-064 — Report WAN preference failure without undoing runtime OFF (2026-12-08)

R07/R17: latch invalid/unreadable/failedwrite preferenceowner, preventautomaticretry/repair; persistnewON beforeworkers, keepOFF/cancel/cleanup/privacyRAM despite returnedfailure. Shutdownpreservespreference. FailedimplicitStart stops pairing beforebackend; healthyJSON/transport/trust unchanged. ExistingUIactions warnandreadonlyrefresh on500/network/invalidresponse, no rawbody/retry/falseactivatedtoast. RED4+4, backend/actualHTTP/25VM/fullGo22/90.474s/JS431/Flutter136/vet and actualownedfilelock/released/UI/all4MCP/closed PASS. Nativeblocking/non-atomicdisk/oldONrestart/trustreimport risksremain, no durablegrantfixclaimed. Parentreview; separateagentfinalreview unavailable. Samephase report/rootp3-wan-preference-baseline rollback. Maintainer subsequently chose max10GB file/folder; nexttrace+bounded byte quota must preserve boundaries, no existingdatadeletion or inventedretentionpolicy.

## DEV-065 — Bound approved transfer bytes without inventing retention (2026-12-08)

Maintainer max10GB means10,000,000,000 bytes perfile, raw/expanded folder total and ZIP representation. Reuse one small transfer policy and actual shared budgets, not a registry or wire change. Size preflight precedes receive storage and outgoing dial; actual archive writes independent of untrusted metadata/Stat. HTTP cap includes1MiB framing allowance and chunked tail before effects, quota413; legacy successful/ordinary-error responses retained. Outgoing observed extents stayfixed and truncated files cannotcomplete. Existingdata neverpurged, ownedfailureartifacts cleaned. Focused/fullGo22/81.419s/JS431/Flutter136/vet, fixedbuild/current synthetic147BZIP64reject/zero+small/UI/all4MCP/closed PASS. Rootreview only; independentagents unavailable. Testharness corrections/JSONcanonicalization explicitly recorded. Peroperation bytes are not combineddisk/entrycount/time/retention guarantees; exactraw10GBfolder may exceed compressedcap due ZIPoverhead. SameP3report/rootp3-transfer-quota-baseline ownership selective rollback. Next inspect metadata read/pagination/retention compatibility before numericpolicy; P3notcomplete/Androidheld/coregatenotwaived.

## DEV-066 — Reuse a saved-content revision on unchanged history polls (2026-12-08)

Choose consumed conditional polling before introducing compatibility-sensitive stored-data caps or pagination. Hash only bytes already loaded/marshaled; update alongside successful RAM publication, preserve on failure, report health separately. Existing authenticated state route negotiates via optional query; old caller field set stays unchanged. Cursor is an opaque content snapshot, not an identity/event token; identical saved bytes may match across restart. Browser acknowledges only applied healthy data under the current clear generation. Keep transfers/unread/routes/rendering/WAN active; avoid only full history work and persisted-chat serialization. Focused/review/fullGo22/JS443/Flutter136/current-build failure/restart/UI/all4MCP/closed PASS; no new storage format/dependency/hard cap/deletion. P3 remains open; next independent audit-projection redaction does not decide retention policy.

## DEV-067 — Redact outgoing diagnostic projections while preserving delivery (2026-12-08)

Remove payload IDs/types, claimed targets and raw acknowledgement errors only from four audit statements. Keep actual socket route evidence and finite results; do not alter protocol identifiers, ACK correlation, error returns, deadlines or legacy call success. RED13 privacy cases, focused4tests20cases, fullGo22/78.696s/vet/review/current-build UI/all4MCP/closed PASS. Current-session JS443/Flutter136 source unchanged and retained. Existing returned errors, unbounded transfer ACK decoder and other log sinks/retention remain open. Same P3 report/rootp3-outbound-audit-baseline selective rollback. Next8MiBconfig/32MiBhistory boundary is a concrete compatibility proposal only; preserve files/no defaults/deletion/migration and await a separate policy decision before applying it. No P3/P7/Android gate waiver.

## DEV-068 — Apply approved role-specific saved-metadata byte ceilings (2026-12-08)

After explicit approval, fix config8MiB/history32MiB independently from transfer10GB/credential8MiB. Reuse same native guard/CAS algorithms; select bounded read/reinspection and engine pre-publication cap at each actual owner. Keep limit0 compatibility helpers. History candidate rejection is nonsticky, saved-size failure sticky; unknown publication stays generic. Preserve ordinary RAM revocations and explicit-key transactions; share pure encoder and fixed-width projected refs before Stage. Root and existing UI consume typed static reasons without raw errors/defaults. Exact/+1/sparse/tail/escape/retry/key-boundary tests, fullGo22/80.288s/JS454/Flutter136/review/fixedbuild/actual failure-restart/UI/all4MCP/closed PASS. No original user data or keys touched/migrated, no deletion/new format/dependency. Byte ceilings are not structural/RAM/retention quotas. Same phase report/rootp3-metadata-limits-baseline scoped rollback; P3/P7/Android gates remain.

## DEV-069 — Page changed saved history without partial merges (2026-12-08)

Use stored-offset +existing content revision,128-row detached pages under the sole history owner; no ID/time cursor, server snapshot lease/cache or new route. Continuation bypasses unrelated state providers. Existing UI consumes complete consistent pages once; health/generation/clear and local transfer/uncertainty preserved. One bounded attempt then one legacy full fallback/5s backoff protects compatibility and active-write progress. Row limit is not a byte/RAM/native-time guarantee; no stored-data cap/retention/deletion chosen. Focused7Go/17JS, finalGo22/JS471/Flutter136/vet/review and actual300-row UI/restart/all4MCP/closed PASS. Initial missing asset route corrected; fixed-IPC live/fullGo overlap resolved by serialized tests, no code workaround. Same fixed binaries and P3 report;16ownedpaths beforecopies/selective rollback rootp3-history-pages-baseline. P3/P7/Android gates remain; next safe independent presence-log projection does not authorize WAN/security changes.

## DEV-070 — Redact only the public-presence failure projection (2026-12-08)

Actual syncPresenceImmediate/FirebaseClient could log raw body/URL/query/identity and forged newlines. Replace that one sink with a fixed failure; preserve transport, returns, private connectivity, last receipt, DELETE/mode and cleanup. Two hostile cases RED, seven cases GREEN via in-memory transport; fresh fullGo22/WANvet and final fixed-build300-row UI/all4MCP/closed PASS. JS471/Flutter136 retained unchanged. No broader Firebase/permission/log-retention promise, dependency, data migration or protocol change. Root review +six-path scoped beforecopies/rollback at p3-presence-audit-baseline. P3 remains open; next exit-gap measurements and concrete policy proposals, not automatic storage deletion or DB selection. Keep native vet/race/Android/P7 limitations explicit.

## DEV-071 — Reuse owned history rows and typed WAN preferences; test restore (2026-12-08)

ADR-M20-005 implementation: consume private mutation rows after validation; detach attachments before writer and publish only on known commit. Queries remain cloned. Extract typed WAN preferences with per-call legacy adapter, preserving path/callback/JSON/error/RAM policy and admitting non-atomic uncertainty. Add actual same-user/original-path config+DPAPI+history restore conformance, missing/moved/pending/stale negatives and metadata no-write checks, without recovery feature. FullGo22/JS471/Flutter136/vet and fixed-build UI/fourMCP/closed PASS; controlled allocation/native-store benchmarks qualify measured costs rather than promising capacity. Eleven-path beforecopies/scoped rollback rootp3-repositories-restore-baseline; P3 remains open.

## DEV-072 — Keep storage engine undecided after measured review (2026-12-08)

ADR-M20-005 addendum in the P3 report compares current guarded JSON with documented SQLite/CGO-free/CGO options, separate licensing and WAL one-writer/sidecar/recovery implications. Current module has no driver, CGO0/no gcc; no dependency/compiler or migration authorized. The measured full-file costs justify keeping repository seams and collecting workload evidence, not claiming a SQLite win or selecting a package version. Any trial needs Windows/Go-floor/footprint/CPU/contention/restore/conformance evidence and explicit dependency permission; retain DPAPI, scoped duplicate IDs, one writer and no trust dual-write. Retention/deletion/structural/aggregate budgets and remaining ports stay OPEN. Sources and actual measurements linked in the same report; no SDK/UI or core-gate waiver.

## DEV-073 — Consume remaining saved-state ports without changing grant policy (2026-12-08)

ADR-M20-005: separate typed WAN trusted-list, bundled enabled preference, protected external access and adapter identity repositories from existing runtime owners. Preserve paths/legacy JSON/limits/error facade and same DPAPI/staging operations; default adapter selected per operation, no new cached owner or fallback. Detach mutable rows/key buffers, accept saved access only on nil load error. Keep existing enable/disable/epoch and save-before-grant publication ordering, including documented durable-failure gaps. No identity authentication inferred from WAN rows.

20 new tests, fullGo22/JS471/Flutter136/vet and actual fixed-build simulator lifecycle/restart/UI/fourMCP/closed gates PASS. Protected16/prior63 source/tests and exact schemas unchanged. Four production hunks/six new files/four docs have beforecopies and scoped rollback in root build/p3-remaining-repositories-baseline. Next changes to durable grants, ordinary-local restrictions, retention/deletion or DB choice need their own evidence and compatibility authority. P3 stays open; Android hold and later core/UI/SDK gates remain.

## DEV-074 — Guard only the approved bundled enabled preference (2026-12-08)

Maintainer approved ordinary-local recoverable extensions.json only. Actual UI injects bounded existing native store at shared8KiB, retaining one revision and v1 bytes; no new algorithm, dependency, permission, SDK or alternate runtime owner. Legacy construction remains compatible; protected external sidecar still initializes independently. No parent creation/fallback/automatic repair. Unknown/contradictory outcomes cannot authorize enable; committed warning applies the saved choice, projects static warning/HTTP200 and blocks later saves. Failed enable retains prior approved RAM state; explicit Disable always revokes/cancels/discards.

18 new tests, final fullGo22/JS471/Flutter136/vet and actual fixed-build simulator persistence/restart/UI/fourMCP/closed PASS. One original transfer AccessDenied failure retained; ten repeats and full rerun passed without source edits, cause open. Root build/p3-bundled-recoverable-baseline scopes13paths for rollback; protected16/prior70 retained. No extension grant/identity/WAN writer or retention/DB policy expansion. P3/core/Android/hardware gates remain open.

## DEV-075 — Own IoT scratch files and stage timer decoding (2026-12-08)

P3/R07 evidence: both IoT JSON writers truncated predictable scratch files; failed schedule type decoding mutated runnable live rows. Reuse a small private random-stage helper for gateway/schedule saves, preserving existing paths/codecs/mode/locks and publication order. Decode schedules privately and publish only on success; copy full backing capacity to preserve successful legacy warm inheritance. No new parser schema/cap, store policy, auth/grant migration, runtime owner or dependency.

Temporary RED/GREEN9tests/22cases, finalGo22/JS471/Flutter136/vet and actual fixed-source config saves/hardlink0gateway/UI/fourMCP/closed PASS. Ten-path scoped rollback at root p3-gateway-staging-baseline;16protected/79prior code-tests retained. No recoverable/CAS/powerloss/DACL or global IoT security claim: ignored runtime persistence, RAM-firstCancel, provider locks, file budgets and health remain open. Next storage-policy changes need explicit compatibility evidence; P3 and later gates remain open.

## DEV-076 — Keep receipt payload separate from print audit (2026-12-08)

Active print success diagnostics duplicated private receipt fields. Use one fixed send outcome, preserving all receipt/provider/HTTP behavior through a directly consumed per-call sender seam; no mutable global stub or generic command path. Say sent, not independently printed: existing transport returns the TCP-write error only. Mocked RED/GREEN3tests/12cases and fresh whole affected4Go packages/JS471/currentUI/fourMCP/closed gates PASS; prior wholeGo22/Flutter136 retained for unchanged files. UIvet5 baseline findings/race/hardware remain open. Six-path scoped rollback/evidence root p3-printer-audit-baseline. No raw-error-response cleanup, historical scrub, retention policy or authority expansion implied.

## DEV-077 — Confirm absence before protected first-use identity creation (2026-12-08)

Existing P3/ADR-M20-005 no-silent-regeneration mandate covers a damaged canonical link, not new identity policy. On missing Open, preserve NotExist only if canonical Lstat also reports absence; existing/uncertain entry gets static non-wrapping failure. Leave valid links, true first-use, DPAPI, explicit saves, grants and protocols unchanged. Native RED/GREEN4tests/2cases and affected5Go/JS471/vet/currentUI/fourMCP/closed PASS;16protected/86prior source-tests retained. Root p3-protected-absence-baseline scopes six-path rollback. No real key migration, adapterEXE deployment, general ancestor/TOCTOU/CAS or hostile-directory guarantee. Next ordinary-local writer expansion/retention/DB remains a separate compatibility decision.

## DEV-078 — Approved WAN-only recoverable preference owner (2026-12-09)

Maintainer explicitly approved ordinary-local wan_config.json only and8MiB encoded ceiling. Bind one lazy guarded store at main composition before Init; retain shared legacy codec/defaults and existing sole service owner. Prepare supported first-use parents only through lexical/location checks; generic factories stay no-I/O. Known commit+cleanup warning remains successful HTTP200 with optional static notice, further saves blocked; unknown/failure cannot enable workers. OFF/privacy RAM choices remain effective, without a durable-revocation claim. Existing WAN notice/action consumers added; no new route/dashboard/MCP schema or backend/trust/key change.

Focused17/54, JS485/Flutter136/vet/preservation/fixed builds PASS; PASS full offline Go22 packages/102.028s. PASS five owned current-source desktop runs: healthy OFF/privacy publication, restart, pending barrier, oversized8MiB+1 and readonly refusal; local API remains available, rejected bytes/marker preserved. PASS actual built UI, exact four MCP schemas, four cached reads/no new resource actions, paged300rows; desktop-closed unavailable/EOF PASS. Initial parent normalization failure and setup/port blockers retained; all tested data synthetic. Same P3 phase report and root build/p3-wan-recoverable-baseline provide evidence/scoped rollback. Trust/protected/IoT health/retention/DB remain independent open decisions; Android hold and P7/SDK gates unchanged.

## DEV-079 — Keep profile values outside audit diagnostics (2026-12-09)

P3/R21: redact both registered profile success diagnostics together; preserve real profile values and complete HTTP/config behavior, including existing partial Decode-error acceptance and failed-save RAM ordering. Reuse concrete ConfigManager with private per-call rescan delegates, so meaningful tests need no real LAN scan or new abstraction/route. Native RED5privacy failures/GREEN13cases, JS485, preservation and same fixed builds PASS; PASS five affected Go packages/21.627s. PASS actual WAN-OFF built UI,300rows/four exact MCP schemas/4cachedreads/0newUIactions; closed desktop unavailable/clean EOF; owned process stopped, config/WAN/history unchanged. Existing UIvet5/race debt remains. Same P3 report/root p3-profile-audit-baseline support selective rollback. This does not scrub old logs, change remote identity/permissions or close all R21 sinks. Next typed IoT repositories are authorized structural preparation; durability/location/retention policy expansion remains separate.

## DEV-080 — Typed IoT persistence without a second owner (2026-12-09)

P3/ADR-M20-005: typed private gateway/schedule repositories expose Load/Save with explicit paths and stateless file adapters. Existing cache/lock/revision authorities and public facades stay; helpers inject per call without global hooks. Preserve exact codecs/read-before-clone/full-cap warm inheritance, parent/encode ordering, staged writer and all control/error behavior. Trusted borrowed slices are read-only, not sandboxed. New9tests/29cases, wholeGo22/90.869s, JS485/Flutter136/vet and actual config-only/UI/fourMCP/closed checks PASS; no new dependency or file policy. Initial test-capacity oracle error corrected with retained evidence. Same phase report/root p3-iot-repository-baseline scope rollback. R07/P3 remain open; next trust-file ordinary-local8MiB expansion and honest local health need explicit approval, without changing RAM/backend grants or claiming durable revocation.

## DEV-081 — Approved WAN trust-file persistence health, separate from peer policy (2026-12-09)

Maintainer explicitly approved only wan_trusted.json ordinary-local recoverable writer/8MiB role ceiling. Reuse retained lazy native store at root composition; share legacy codec/normalization while rejecting unsupported/partial/nil-row loads and blocking failed owner I/O. Leave RAM/backend trust order and WAN preferences/startup unchanged, including old disk/backend trust returning. Expose static file health separately through optional state fields and action headers, consumed by existing UI; preserve JSON/status/MCP contracts. Known committed cleanup warning is not a failed save; neither proves remote revocation.16/53focused, fullGo22/100.446s/JS512/Flutter136/vet/current normal+failed-removal/restart/UI/MCP/closed gates PASS. Fake backend preserves2DELETE503+3GET re-import as an explicit limitation. Same report/root p3-wan-trusted-baseline scopes rollback; no real grants/credentials/backend or dependencies. P3/R17 remain partial/open; next protected-file review must not assume this role policy applies to credentials/identities.

## DEV-082 — Bound protected writes by the existing ciphertext format (2026-12-09)

P3/R07/R15: protectedSave could publish encrypted output its existing64KiB reader refused. Check actual ciphertext after Protect before any file work and share the existing reader ceiling. This preserves accepted format/crypto/path/policy and needs no new compatibility approval; it is not a plaintext or memory bound. Native RED3groups/GREEN4tests2cases, measured65,526accepted/65,542refusedcipherbytes, fullGo22/91.229s/JS512/Flutter136/vet/fixed-build/UI/fourMCP/closed PASS. Synthetic oversizedstoragefields only; normal records fixed/small, no normalpairing exploit. Root p3-protected-size-baseline scopes six-path rollback. Next access-only recoverable writer needs distinct path/recovery approval, correct Manager composition and exact currentHTTP400/known-warning200 consumers; do not apply WAN policy to credentials by implication.

## DEV-083 — Approved desktop access record, separate from adapter identity (2026-12-09)

Maintainer approved external-extension.dpapi only. Compose one access owner through actual Manager/UI with its own64KiB factory, retain bundled8KiB/legacy constructors and share exact pure current-user DPAPI codecs. One native revision/store; invalid/pending/unsupported data cannot supply a saved grant. Preserve Pair/Remove remote/local ordering/cancellation. Known commit cleanup warning is success with existing static notice; unknown/failed preservesHTTP400. EFS restriction does not remove DPAPI protection. No identity/key writer policy, grant scope, protocol or real-data migration.

PASS19/64focused, wholeGo22/JS512/Flutter136, final six affected packages after wording clarification, fixed builds, native clear-save/readonly/restart/pending and actual normal/failed UI/fourMCP/closed checks. Root final review/preservation13paths,16protected/105prior code-tests. Failed Remove can restore old saved access at restart; explicit residual, not durable revocation. Same P3 report/root p3-access-recoverable-baseline scope rollback; preserve recovery evidence and reverse composition/repository/outcome consumers together. P3 IN_PROGRESS; no approval expansion to identities, IoT, retention, DB/dependencies or Android.

## DEV-084 — Approved standalone identity storage without changing revocation policy (2026-12-09)

Maintainer approved only shared simulator/Lab Adapter identity.dpapi ordinary-local recoverable writer/current-user DPAPI/existing64KiB. Bind once at adapterhost composition; retain legacy constructors/typed ports and exact v1/key/cert checks. Proven absence alone may generate identity; refused/partial/pending/stale storage never regenerates. Pair/revoke/reset keep save-before-publication. Exact committed cleanup warning applies proven state, latches saves and reports one static host stderr notice outside request lock; unresolved startup warning refuses before listen. No new identity/TLS/grant/MCP schema, real migration, dependency or other store policy.

PASS14/66focused, fullGo23/JS512/Flutter136, affected vet, source Run negatives/both host factories/pinned TLS and same fixed desktop/UI/fourMCP/closed gates. Root scoped review/preservation12paths/16protected/112prior source-tests. Failed adapter revoke/reset still leaves old grant in RAM/disk/restart; intentionally preserved, not durable revocation. Stats writer/provider mutex and P3 remaining gaps unchanged. Rollback owned root/repository/warning/check-extraction hunks together; preserve genuine recovery evidence. Evidence root p3-identity-recoverable-baseline, same P3 report. Android/P7/UI/SDK gates remain.

## DEV-085 — Observe IoT persistence without changing control policy (2026-12-09)

P3/R07: one last-attempt observation per existing gateway/schedule owner, captured with cached data or action under existing locks. Keep file/control/RAM/error semantics, expose only static optional header + existing UI text, preserve exact JSON/status/MCP. Unattempted validation/control errors carry no observation; observed empty means successful file operation, not durable/remote receipt. Independent review found early HTTP getter could wait behind provider/file work; observation-returning compatible facades removed new prevalidation/error lock acquisition. Root/independent final review PASS.

Focused10/24Go+20JS, wholeGo23/JS532/Flutter136/vet, built malformed-input/explicit-empty-save and normal UI/fourMCP/closed PASS. Same fixed EXEs/no real hardware. Source agent's first cache setup BLOCKED; root offline gate PASS. Evidence root p3-iot-health-baseline/same P3 report support12path rollback. Recoverable IoT file policy,8MiB role limit, schedule durability/controls, deletion/retention/DB remain separate; hardware-only proposal now concrete but unimplemented. Android/P7/SDK gates preserved.

## DEV-086 — Approved hardware.json role, separate from schedule control state (2026-12-09)

Maintainer approved only hardware.json ordinary-local recoverable writer8MiB. Bind production ConfigureGatewayStore before NewManager through main's native factory. Retain one existing gateway cache/lock/revision authority, prior-use gate and fixed composition path; bound selection cannot be bypassed by old wrappers. Shared legacy decoder/unbound behavior preserved. Guard refuses unsupported/corrupt/pending/partial input, no fallback/repair; exact known commit warning publishes and HTTP200/static notice+latch, failed/unknown400 retains old state. Oversize candidate preflight preserves a valid owner for correction because no store write occurred. No file/control/permission policy expansion to relay schedules or other roles.

PASS23/77focus, wholeGo23/JS532/Flutter136/root+IoTvet and actual corrupt UI/refusedSave/native good+readonly failure+restart/normal UI/fourMCP/closed gates. Initial test oracle and QA allowlist setup failures fixed/retained; no production regression. Independent/root review PASS. Fifteen-path beforecopy/hash/hunk rollback in p3-gateway-recoverable-baseline/same P3 report. Preserve genuine recovery artifacts; no real migration, dependency, commit or push. P3 remains open; schedule OFF recovery, aggregate/retention/structural and later core gates unchanged.

## DEV-087 ? Finite P3 closing gates and compatible audit redaction (2026-12-09)

User requests P3 completion today; preserve required exit tests and do not convert calendar pressure into a waiver. Consolidate remaining schedule/retention compatibility into one concrete choice; retained measured JSON is an acceptable evaluated P3 storage decision, no mandatory SQLite/dependency install. Do compatible audit/privacy corrections and missing disk-full evidence while awaiting the decision. Actual operator values remain in settings/grants/media responses, not Activity Logs; static launcher/native diagnostics preserve control flow. PASS12actual-handler cases/five affected packages20.162s; injected native Windows disk-full12cases PASS, no physical disk fill. Beforecopies/scoped ownership root p3-closure-baseline.

Schedule recoverable policy, ON inhibition/OFF obligations and non-destructive8MiB log retention proposal is PENDING explicit approval. History retains approved32MiB refusal/pagination with no auto-prune; structural/aggregate performance still a measured risk, not claimed solved by file caps. Final combined regression/build/live is pending implementation, existing prior results are historical. No phase completion, deployed/security/power-loss or independent-final-review claim; Android/P7/SDK gates unchanged.

## DEV-088 - Maintainer chooses audit/tests only (2026-12-09)

Explicit reply to the consolidated P3 proposal defers both relay-schedule storage/control changes and app/panic log retention. Preserve the proposal as historical scope; it is neither pending an answer nor approved. Finish compatible diagnostic redaction/native disk-full tests only, with no new builds/live activation. Full current-source Go23/137.840s, JS532/Flutter136 PASS; actual audit12cases/disk-full12cases and independent/root review PASS. No schedule/retention source policy changed; existing bytes/features/HEAD/index/MCP preserved.

P3 required schedule-recovery/log-retention exit items remain open; no calendar-based completion or P4 waiver. Prior DEV-087 pending wording is superseded by this explicit decision. Use the same P3 report/root p3-closure-baseline for ownership/rollback; no file-by-file permission prompts. Future explicit instruction needed to revisit deferred compatibility changes. No deps/migration/real hardware/commit/push; Android/P7/UI/SDK boundaries remain.

## DEV-089 - Explicit approval completes the scoped P3 storage gate (2026-12-09)

After GitHub checkpoint6a24814, maintainer explicitly requested both remaining P3 steps. This supersedes DEV-088's deferral for schedule recovery and log caps only. Retain one schedule revision owner at composition, validate executable ON/OFF plans, commit/recheck before each scheduledON; knownOFF/retries and explicitcancel remain even when file health is uncertain. Exact committed warning retains saved rows but inhibits futureON/Add. Manual relay control and legacy unbound adapters are unchanged. Native log owner appends at most8MiB perfile with no prune/rotate/truncate/delete; panic output is static/private and lazy. Supported ordinary-local restrictions and existing bytes are explicit.

Review required three improvements: pre-ON current revision rather than cached readiness, active-plan semantics rather than JSON alone, and exact pendingOFF duration rather than a lower bound. All included before final build. PASS35new groups, fullGo24 plus final5affected, JS532/Flutter136/affectedvet, currentEXE fakecontrol savefailure/OFF/restart/corruption/full-log and exactfourMCP/cached/closed/EOF. Initial ignoredQArequire-path failure corrected without source change/rebuild; evidence retained. Independent/root review PASS; baseline6a24814 and emptyindex preserved. P3 source gates complete, broaderP2/P4-P7 and deployed/physical/race/vet debt not waived. No fresh commit/push, dependency/migration or real resource activation. Same P3 report/checkpoint owns rollback; nextP4 design remains a separate incremental task.

## DEV-090 - Start P4 through existing authoritative capture admission (2026-12-10)

Preserve hostwide WASAPI capacity1 rather than introducing per-endpoint parallel captures. Replace mutex with a portable owner and exact request/principal/action/selection scope; trusted principal context attaches only after existing local-session validation. Local bearer authority is not remote device authentication. Resolve actual endpoint only during native startup, retain it once, keep existing audioIPC as projection and nativeprovider as cleanupowner. A canceled request cannot release capacity until synchronous cleanup+COMreturn. No replay/grant store, automatic native shutdown timer, public contract or Android migration. Focused20-request/nativefake/real-ingress/cancel/mismatch tests and independent source review PASS. BroaderP4 lifecycle, boundeddispatch/events/sharedgroups remain separate increments; do not call entireP4 complete.

## DEV-091 - Bound adapter provider work without changing saved-grant policy (2026-12-10)

Reuse the same portable exclusive admission owner per adapter. Preserve capability-bearer validation, one-operation/source scope, same v1/status/errors and saved-before-publication Pair/Revoke/Reset. Run provider Read, arbitrary Error formatting and typed detachment outside s.mu inoneworker with existing3scontext. Timeout does not prove completion or free capacity; successful saved publication creates a fresh RAM epoch/cancels oldread, failedsavepreserves oldaccess. Recheck currentepoch/hash/op/source andctx beforeobs. Normalize panic/Goexit/private errors to existingstaticfailure. Keep capacity through worker statecleanup, then release before bufferedresult; independent review found originalpremature-release gap, actualworker RED/GREEN regression provesfix. Counts callbacks/storage/response lock coupling remains explicit; no hard HTTP/native-stop/sandbox claim.

Focused7worker groups +whole resource/extensions/JS532/Flutter136/affectedvet PASS; newfixedbuilds and MCPschemaonly PASS. WholeGo/live gated byinstalledapp (no stop/privatequeries); exactresumehelpers ready. P4 incomplete. Legacy CCTV missing sessionIDs prevents truthful route/time-only event ownership; prefer scopedR02 requestjournal proposal ratherthan changingAndroid or inventingidentity. Groupfixture-first is authorized, no current productiongroup consumer. No dep/grantmigration/commit/push.

## DEV-092 - Reject explicit browser media-session contradictions before adding events (2026-12-10)

Source audit found Go.remote rejects mismatched explicitSessionID withowned=false, leaving legitimateoutgoinghandoff throughglobalqueue; oldIncomingMedia.handleSignal ignoredthatfield andcouldapplyICE/cancelcurrentrequest. BindwireIDonlyfromstoredconsumedoffer, acceptlocalrequest/currentwire/emptylegacy, returnfalseoncontradiction. Beforeconsume stageonlyprojectedboundedunknownICE, noStoponunknowntraffic, filterafterconsumedoffer; confirmedinputdisplacesunconfirmedwhen32full, oldallconfirmedoverflowStopretained. No Go/API/Android/protocol/journal or authgrantchange. MissingIDs remain continuity-only, not cryptographic correlation. IndependentreviewPASS; RED11failures +mixedbudgetRED reproduced, final47focused/549fullJS andaffectedUI+MCPGoPASS. Same2outputs embedded/livehash/API/MCP/closedPASS; allownedapps stopped, originalsettings/history unchanged. CurrentP4 incomplete; proposednextlocalrequestjournal must negotiateversion, requireexactrequest/UIbinding, boundring/cursors/overflow, dedupanddenybeforeconsent, andpreservelegacydelivery withoutfalsecapture-sessionclaims. No newpermissionquestion orcommit/push.


## DEV-093 - Bind replayable ICE delivery to the existing local media request (2026-12-10)

ADR-M20-004/R02/R11: retain one existing Go request/approval owner; negotiate local event version1 at attach, then use exact UI/request/binding and stateless cursor reads. Reuse existing JSON ICE fields with additive headers;32 retained compact candidates,16 per batch, safe-integer sequence, explicit overflow/future resync. Consume exposes no duplicate ICE; queries never renew approval or drain another consumer. Browser cursor commits after application, old generations are ignored, and heartbeat stays independent. Preserve unnegotiated clients and Android wire; do not label missing remote IDs authenticated or replace the entire global queue.

PASS new9Go/31subcases and18browser tests; fullGo24/567JS/136Flutter, same fixed builds and actual API/MCP/closed checks. Go independently reviewed; primary reviewed final browser implementation. Real media NOT RUN; native vet/race/minimum-toolchain debt retained. Roll back only the11-path event slice with its verified beforecopies/new-file hashes after draining owned media, preserving prior P4/P3 work. No new dependency, persistent grant, listener or MCP contract.


## DEV-094 - Specify group conformance before adding a production group owner (2026-12-10)

Use test-only multi-member fixtures over real admission leases, not a new global GroupManager without a consumer. Independent scopes/grants, required rollback, optional/best-effort failures, explicit selection, cleanup uncertainty, Stop/revoke and old-round release are observable through real capacity checks and synthetic provider counts. The fixture driver performs orchestration explicitly; tests do not certify a production group feature or synchronization. PASS7new groups/11subcases, all70resource groups and resource vet. Production source/binaries unchanged; no rebuild. Rollback only the new matching fixture file and four document beforecopies in root build/p4-group-fixtures-baseline.


## DEV-095 - Share metadata dispatch capacity without inventing inference capacity (2026-12-10)

ADR-M20-004/R09/R14: reuse private admission policy/lease transitions for a bounded SharedAdmission owner, while preserving exclusive owner fields/behavior. Wire two per-process slots into the existing on-demand local Ollama metadata function after its configuration/locality checks. Endpoint/model target hash and fresh request sequence bind the check; trusted adapter-role principal is not remote identity or a grant. Busy returns existing unknown status with static reason,0providercalls; no queue, inference, model load, permission widening or new startup/polling. Cleanup precedes release; server-side cancellation remains unknown. Separate MCP processes have separate capacity.

PASS8new groups/fullGo24/112.794s/resource+AIvet; exact current API/fourMCP/closed/asset gates after overwriting the same2outputs only. JS567/Flutter136 source unchanged from earlierPASS. Primary source review only; independent final review not claimed. Nine-path rollback/beforecopies in root build/p4-shared-probe-baseline; drain live leases first. P4 remains IN_PROGRESS, no dependency/persistence/wire migration.


## DEV-096 - Observe native cleanup without inventing physical stopping (2026-12-10)

Keep the existing request/COM owner and legacy private close() interface. Optional typed native outcome records low32-bit Stop HRESULT, unknown/not_attempted/acknowledged/failed, and completion of owned Release calls. Detach pointers/cache one-use cleanup, release after HRESULT failure and retain admission through cleanup/COM return. Existing Activity Logs consume one correlated outcome; unknown HRESULT is not_observed. No new IPC/schema/registry, capture readiness or physical-device-off inference. Old tokens/workflow IDs remain guarded.

PASS8new groups/25subcases/fullWindowsGo24/89.162s; actual samefixedbuild/API/fourMCP/closed/assets and preservation. Native/helper/integration independent review plus primary final review. UIvet remains baselineFAIL5; race/hardware/toolchain gates not waived. Nine-path scoped rollback/sixbeforecopies in root build/p4-native-cleanup-baseline; drain owned capture first. Latest maintainer explicitly excludes Flutter for current Windows work; historical Flutter/JS results must not be presented as new runs.

P4 scope review: supported expiry/revoke already exists for current R02/adapter/Job/scale consumers. Remaining concrete gaps are CCTV scalar-read locking and destructive/unbounded non-R02 event delivery, then final gate review; do not build a hypothetical general grant store or production groups to fill an undefined checklist.


## DEV-097 - Snapshot CCTV display scalars using their actual owner lock (2026-12-10)

R14: existing writes use StreamState.mu while HTTP/native readers directly inspected fields. Add a six-scalar Snapshot; HTTP takes it before hs.mu, native render takes it once, native record decision reads its IsRecording before unchanged actions. Exclude frames/callbacks/peer routes/paths, retain4HTTPkeys and all legacy labels. No active recording callback registration/lock inversion found; existing callback/file/network locking and read-then-action semantics remain unchanged.

PASS7new groups/fullWindowsGo25/82.496s/streamingvet/independent+rootreview/currentHTTPshape/fourMCP/closed/assets. CurrentUIvet remains FAIL5knownunsafe; race not available, no physical or visual nativeUI proof. Initial sandbox cache block0tests then authorized cache rerunPASS. NoFlutter by maintainer instruction, no JS rerun, no extra EXE paths. Ten-path rollback/eightbeforecopies/current41-path P4 ownership in root build/p4-cctv-snapshot-baseline. Main remaining gate is bounded isolated signaling, starting with requestMic; no routine approval.


## DEV-098 - Close active local event delivery before P5 (2026-12-10)

R11/R14: consume a bounded immutable journal through existing routes, with negotiated local headers and unchanged Android wire/MCP contracts. Exact principal/UI/token/epoch/flow owns delivery only. Calls/CCTV begin a fresh local flow before signaling; Wireless retains wa-ID and passive early ICE staging. One invitation owner, independent cursors, explicit resync and legacy ownership isolation prevent competing consumers. Bound records/bytes/readers/claims/dispatch; never call providers under journal locks. Retain dispatch fences across Stop/detach/timeout; one CallState control slot spans routes. Stable private CallState generation, distinct from its UI duration clock, guards late local mutations and fast acceptance. No remote authentication or physical cancellation claim.

Complete the planned group timing/volume contract as test-only fixtures over actual leases, not an unused production group subsystem. FullGo25/104.146s, JS592, fixed builds/current API/assets/fourMCP/closed and actual two-reader metadata path PASS; independent reviews/root final review. Six unchanged native vet findings and unavailable race/minimum-toolchain/physical evidence explicitly gate P7. Flutter excluded.23path/14beforecopy/9new rollback and final evidence: root build/p4-closure-baseline; same concise phase report is authoritative. P4 source/automated exit COMPLETE; P5 next. No dependency, persisted grant/schema, commit or push.


## DEV-099 - Consume validated immutable extension registration before profiles (2026-12-10)

ADR006/R09/R10: move exact existing v1 manifest DTO/validator/copy into portable resource code and retain aliases; general syntax validation remains stateless. Catalog construction alone enforces its own namespace uniqueness, one-capability scope, bounded32/16KiB entries and explicit identity/source recipes. Default compiled approval remains the same two entries. Actual existing consumers delegate through one immutable catalog; no second mutable owner, dynamic code/config installation or grant. Unknown operations fail before storage/provider/network; transport acceptance rejects empty expected identity. Preserve cosmetic wire metadata compatibility and stable scoped semantics. No persisted or UI/MCP format changed.

PASS17newgroups, fullGo25/88.809s and final6affected/33.675s, portableimport/Linuxproductioncompile/vet; independentreviews/findingfix. JSassets unchanged/Flutter excluded; old P4 binaries remain untouched, no currentP5live claim.14path rollback/ninebeforecopies/fivenew in root build/p5-registration-baseline. P5 stays IN_PROGRESS: configured HTTP profiles, explicit profile approval, isolated multiple-instance grants, provider/composite lifecycle gates remain. No permission question is manufactured for this compatible slice; any future existing-user durable grant/migration change requires concrete review.


## DEV-100 - Scope configured HTTP reports through the existing standalone host (2026-12-10)

Use an explicit installed local factory and immutable per-server catalog; no remote manifest registration. Canonical full-profileSHA256 binds operation/source to fixed endpoint/unit/mapping/provenance. Normal upstreamTLS13, private literalIPv4/no proxy/DNS/redirect, bounded JSON/read, finitefloat64zero, static errors/no oldvalue. Existing grantOperation+retainedworker/revoke epoch remain sole authority; default desktop approval stays temp/Job. Use existing adapter.SPKI namespace to preserve discovery syntax; announcement is still unverified. Explicit --profile prevents implicit default identity reuse, not deliberate operator reuse. Disabled/restart is distinct from durable revoke, and exact original scope may restore still-valid grant.

PASS22automaticfixture groups plus2optinbuilt-host groups, broadGo26 and final8affected/vet/review. Current same-path standalonebuild21CC...B80CA:22.5degC/60percent2GETtotal,0startup/meta/denied/revoked, owned processesclosed; no hardware/desktopcustomprofile claim. Initial namespace mismatch discovered in source review and corrected/rebuilt in samepath; no EXEbackup/newpath.21path rollback/12beforecopies/9new, root build/p5-http-profile-baseline. P5IN_PROGRESS: next trusted local profile client/approval integration and source-presence semantics, then composite/isolation/finalgates. Existing-user durable format/grant changes need concrete compatibility review; no routine approval was required for this isolated provider slice.


## DEV-101 - Keep configured-profile approval local to the desktop owner (2026-12-10)

ADR-M20-006/R04/R09/R10: reuse the installed HTTP factory to derive immutable approved metadata from explicit local startup files. No remote manifest/discovery registration, dynamic code or new grant slot. Nil catalog preserves the original two adapters; invalid opaque catalogs fail before storage/owner initialization. Pass the same catalog through protected access validation, pinned TLS attempt binding and exact typed observation checks. Preserve the existing v1 DPAPI fields and single paired instance. Exact operation digest remains required on restart; missing/changed/disabled configuration cannot authorize a request and never rewrites a saved record at startup. Restoring the exact still-valid scope is not revocation.

The existing Extension Center dropdown consumes safe locally approved manifests and retains fingerprint, one-time secret and explicit approval. Shared Workspace/Agent/MCP remain saved-only; fresh Agent approval remains Job-only. Numeric presence applies to all registered numeric operations, configured provenance is exact, and same-key scope changes clear old observations/receipt time. Static errors exclude paths/endpoints; configured reports do not prove measurement time or upstream identity. New default-off startup options reject silent application to an existing desktop. P5 remains IN_PROGRESS pending provider/composite/isolation and final gates; test/build/live evidence belongs to the same phase report and root build/p5-client-profile-baseline.


DEV-101 validation closed 11 December: full Go 26 packages/103.860s, JS596/49files,
resource/extensions vet and independent reviews PASS. Preserve exact old response
shape through an opt-in catalog GET; the initial unconditional-field regression is
fixed and its failure evidence retained. Actual current desktop + existing
simulator/MCP: 22.5 degC/60 percent, two explicit upstream reads, cached
Workspace/Agent/MCP zero extra, four exact MCP schemas/closed/EOF PASS. Same desktop
output overwritten only; all owned test processes closed. GUI rendering, graceful
tray shutdown, hardware/LAN/Direct P2P and P7 native validation remain open. Exact
30-path rollback and beforecopies are in the same phase evidence root. P5 is not
complete and new work is not committed/pushed.


## DEV-102 - Bound adapter I/O, observation and shutdown outside authority (2026-12-11)

R09/R10/ADR004/006: response composition is the authorization linearization point;
network writes cannot retain the state mutex or promise retraction after revoke.
Reserve pairing attempts before off-lock bounded decode, then recheck code/Stop/
cancellation before starting durable publication; recheck after Save before token acknowledgement.
A committed in-flight write cannot safely be undone: preserve disk/RAM and consume
the one-time code, but withhold the positive grant response on known Stop/cancel. Keep exact Counts authoritative; optional
stats are best-effort, one worker plus one latest pending snapshot, panic/Goexit
contained. Preserve existing persistence serialization and grant formats.

One runtime stop owner blocks new admission, cancels reads and waits for actual
cleanup or reports pending. Retire read ownership only after admission release and
done publication. Host admission64 precedes TLS; all shutdown waits share two
seconds. Review found synchronous net/http forced close could exceed that budget;
contain it in one retained worker and prove the blocked-ConnState case. Confirmed
observer failure is separate from unfinished cleanup. No automatic retry/restart,
grant revocation or full-sandbox claim. Full Go26, final9affected, JS596, affected
vet and actual current-host/cached-MCP tests PASS; one existing simulator output
only. See the same P5 report/evidence root for exact results and isolated rollback.

Composite DAG conformance is test-only. A future installed cache-only processor
can reuse these contracts without fresh leaf reads; a top-level approval must
never create independent leaf grants. Production execution remains a P5 gap.

## DEV-103 - Installed cache-only composite and P5 exit (2026-12-11)

R09/R10/R16, ADR004/006: use a pure immutable v1 graph over exactly one existing saved bundled simulated temperature;8nodes/16edges, fixed identity/conversion/mean processors, finite typed values and original source time. Install explicit4KiB local metadata at desktop and host, hash the normalized entire profile into operation/source, and reuse existing TLS approval/single grant slot/worker instead of new transport or registry. Metadata never reads saved state; explicit derived Read uses two bounded same-user IPC snapshots. Bind accepted results to desktop parent revision and original observation time; Disable/retry/change/expiry invalidates pending and saved derived eligibility without enabling, refreshing or revoking the source.

Only same-PC cached composition is supported: loopback restriction is checked before contact at host/client/store/transport, but does not replace key/secret/approval. Age must be >=0 and <60s; cached data cannot become young again on a new receipt. Existing remote source skew semantics remain unchanged. Derived values carry SIMULATED/derived_cached_report in UI, Workspace, Agent and unchanged MCP. No new IPC/MCP fields or fresh-agent privileges. A successful adapter report is not computation attestation; one saved slot is not multiple fresh-leaf delegation. Separate processes do not sandbox arbitrary code.

P5 gate PASS: fullGo26 plus final9affected, JS601, affectedvet/reviews, actual current-build composite and two HTTP profiles, four MCP schema goldens/closed/EOF, owned-process cleanup. Detailed commands/hashes/rollback in P5 report and root build/p5-composite-baseline. Final root review covers strict future-time guards after independent reviews. Preserve P7 native/race/minimum-toolchain/hardware/deployment gates and held P2 Android; start P6 root lifecycle next, not new UI/SDK.

## DEV-104 - Cancellable local HTTP/IPC owner before headless mode (2026-12-11)

R08/R10/R11, ADR001/004/007: retain the existing HTTP handlers and same-user pipes, and make their lifecycle injectable from root context before adding headless commands. `main -> runApplication -> RunContext -> startLocalServiceHost` owns the five compiled listeners; required bootstrap failure rolls back, optional snapshot failures stay optional. HTTP Start remains compatible, while StartContext/Shutdown retain a unique run through bind, Serve, request cancellation and actual drain. Duplicate/failed attempts receive no old owner handle. One background drain survives caller timeout; timeout never establishes native stop. Return through the root frame so defers run on startup failure/interrupt; no log.Fatalf bypass on this path.

Review findings reproduced RED then fixed: a cancelled stage's error must retain root cancellation rather than become generic startup failure; stopping ingress must reuse rejectLocalIngress's read deadline/Connection-close protection so net/http cannot wait forever on a withheld body.18new focused groups/final6affected/fullGo26/JS601/current desktop+P5+fourMCP PASS. Same2fixedoutputs only, unchanged simulator and no new dependency. Existing fullvet6warnings/race/platform/hardware gates remain. First source slice is complete, P6 is not: tray os.Exit, accepted snapshot callback drain and full provider composition still need ownership work before independent headless CLI/measurements. Exact tests/rollback and next tray-thread design are in MILESTONE_26_P6_HEADLESS.md/status/evidence; preserve all P5 changes.

## DEV-105 - Tray requests root stop; native thread retains cleanup (2026-12-11)

R08/R14/ADR007: root supplies a one-time shutdown request; actual menu never waits for providers or directly exits the process. Keep old standalone fallback compatible. Context cancellation starts one retained off-lock PostMessage worker, remembers cancellation before HWND publication and uses an internal generation cookie only for stale-window fencing (not authentication). Native thread owns timer/window/class/icon teardown; joining has the same2s deadline as local host. Caller timeout or post failure retains real ownership and cannot certify native stop. Lock publication/notification state, terminally fence Shell/menus, keep popup/callback calls unlocked. Native Shell deletion is an attempt; owned HWND/class/HICON cleanup is separately checked. Borrowed LoadIcon handles must not be destroyed.

12new deterministic groups plus actual opt-in native test/two cleanup+class reuse cycles PASS, fullGo26/JS601/currentdesktop/P5/fourMCP PASS. Exact evidence/reviews/rollback root build/p6-tray-baseline. Whole-app packaged menu click is NOT RUN, and syscall.NewCallback's per-process thunk retention limits any UI restart/scale claim. P6 remains open for accepted IPC callback drain, full root/provider composition and independent headless CLI/measurements. No protocol/permission/storage changes or second authority.

## DEV-106 - Join real snapshot work; isolate the next headless composition (2026-12-11)

R08/R11/R14/ADR007: existing v1 pipe producers use one retained listener owner,4slots/active connections and acceptDone-before-Wait. Close requests stop and joins true callback/Marshal/write/connection-close completion; Shutdown(ctx) only bounds a caller. Parent context stops all ingress independently before host reverse Close. No lock spans callback/I/O/wait. Static aggregate distinguishes completed close faults from successful drain; deadlines retain uncertainty. Reuse exact SID ACL/remote rejection/read owner checks, pipe names, schemas and2sI/O. No source read occurs on shutdown.13new groups/currentGo26/JS601/realUI/P5/fourMCP and targetedvet PASS. Evidence root build/p6-ipc-drain-baseline.

Next scoped architecture within ADR007: a resource-only per-user mode must branch before full desktop initialization, reuse one Manager/Workspace/local authority, and publish only safe supported compatibility/command routes. Default desktop stays intact. Existing root services have unjoined workers and executable saved relay schedules; minimized or nil-backed full routes are not a safe independent core. HTTP can reuse SID bootstrap/one-use ticket/session for a separate bounded versioned command contract; it need not invent crypto or repurpose snapshot bytes. CLI fresh/revoke need owner-atomic expected identity/scope/runtime/pairing-generation binding; old epoch protects late results only. Detach/short client sessions must prevent normal CLI calls exhausting64eight-hour sessions. No arbitrary dispatch or automatic fresh reads; read-only MCP stays unchanged. This is the next implementation plan, not shipped headless/CLI behavior or a waiver of broader provider/P7 gates.


## DEV-107 - Resource-only execution and selected local commands (2026-12-11)

ADR-M20-000/002/007; R05/R08/R10/R11/R12/R14. Start an opt-in per-user resource composition before legacy settings/providers instead of treating minimized desktop or a full nil-backed route table as headless. Reuse the existing sole Manager/Workspace, immutable catalog, protected stores and retained HTTP/IPC owners; no competing registry. Phone/scale/model/media services remain explicitly unavailable/unknown here. Composition still lives in internal/ui to preserve current authority and wire facades; package extraction/service-mode promises remain open.

Reuse SID-verified bootstrap/ticket with strict command-purpose30s session and caller-only detach. Keep browser v1/8h behavior. The new internal v1 command envelope has an exact allowlist,4KiB request/32KiB response and bounded64-entry/one-minute mutation fence; no generic target URL/path/action, activation by saved reads, automatic resource retry or changed MCP tools. A mutation must compare complete OperationRef + ephemeral owner incarnation + pairing generation atomically with existing admission/removal. Metadata is correlation, not permission. Existing pinned TLS/grant still verifies the connection. Lab Job fresh read is approval_required without a UI; headless excludes unbound legacy external read/test/remove. Root shutdown acknowledges cancellation only, while actual retained cleanup determines process exit.

PASS40focused groups, Go27/final4affected, JS601, current source same-PC headless read/two clients/revoke/shutdown exit0 and desktop/P5/MCP compatibility.30s idle sampling is not a soak/capacity proof. No new dependencies, SDK/UI, durable schema/grant migration or real settings. Full nativevet6/race/minimum-toolchain/physical/deployed gates and complete legacy provider joins remain open. Rollback only the26 verified paths in build/p6-resource-mode-baseline/ownership.json (12beforecopies/14new); preserve all prior P5/P6 and maintainer edits. Phase remains IN_PROGRESS; details and exact commands in MILESTONE_26_P6_HEADLESS.md.


## DEV-108 - Retained discovery generations and cancellation-aware scans (2026-12-11)

ADR-M20-000/004/007; R06/R08/R11/R12/R14. Reuse DiscoveryService as the sole peer/cache owner, with one immutable per-run context and joined workers/operations/sockets/cancellation hooks. Gate admission/publication under existing state mutex, close outside it, retain pending cleanup and reject successor runs until real completion. A completed Close fault also blocks restart because release is uncertain. Start/Stop compatibility facades remain; root uses StartContext and bounded Shutdown. Normal startup is lifecycle admission, not proof of UDP bind/reachability. Stop invalidates current presence; a new observation advances existing DiscoverySession, never trust or durable grants.

One coalesced scan retains64workers; presence retains8; dynamic operations capped64. ARP/dial/hello/UDP writes inherit cancellation, and late bind/dial/probe/callback work remains owned through actual return. Run-bound helpers preserve the existing model-only unstarted facades; managed stopped owners reject public metadata writes. TCP ingress first arriving after a later restart still needs a captured observer at transfer admission. Clone OpenPorts so snapshots cannot mutate saved ownership.

UI rescan requests current work rather than starting Background discovery. Captured profile callbacks cannot adopt a new run; nil optional discovery is safe before persistence failure reporting. Normal HTTP success shapes preserved, stopped503/cancelled-no-action explicit. No beacon/hello/Android/MCP/adapter/grant/store/10GB quota changes or new dependency.25focused groups and five repeats PASS, fullWindowsGo27/JS601 PASS after fixing a real nil-discovery persistence regression; failing evidence retained. Existing nativevet6/race/minimumGo/physical/deployed gates remain open. Actual current headless/CLI/MCP/restart/revoke/shutdown plus a nominal5minute idle window PASS; exact measurements/scope in P6 report, no discovery/LAN/long-term inference. Rollback only8beforecopies/6newfiles in build/p6-discovery-baseline, preserving993unrelated starting files and prior P5/P6. Next: retained incoming transfer/AI helper drain and captured discovery observer, then remaining provider/telemetry lifetimes. Public SDK/UI gates remain unchanged.


## DEV-109 - Exact incoming transport owner and terminal Close faults (2026-12-11)

R06/R08/R11/R14; ADR-M20-000/004/007. Retain a reserved context-bound inbound transfer run through actual partial-bind/Accept/handler/socket/cancellation-hook drain. Root receives exact Runtime handle, never adopts a failed/busy start or closes a later run. Keep legacy facades/dynamic callbacks and wire/storage/quota semantics. One native Close per wrapper, all closes initiated before joins; pending/fault retains owner. Unknown native Close is terminal admission failure, including the analogous discovery case captured before edits. Scope extension recorded in baseline10beforecopies, not an unattributed modification to prior P6.

AI handler joins loading/read-monitor children after cancellation/connection close; uncooperative provider stays pending. Cancellation suppresses later callback phases/successACK, while terminal failed file progress and committed data remain honest. Captured basic incoming discovery observer cannot attach to a later generation and grants no trust.15newgroups/fullGo27(defaultOS-temp)/JS601/vet affected/currentfixedheadless+MCP PASS; nativevet6/race/minimumGo/physical/deployed remain open. Workspace-temp native folder Rename failed in unchanged storage, reproduced under H: and not in100 C: runs; preserve both evidence/environment and R07/R15 concern, no production retry or guessed cause. Roll back only16verified paths (10before/6new) in build/p6-transfer-baseline. Other provider/timer/outgoing lifetimes remain open; next diagnostics owners. No deps, SDK/UI, grant/store/Android/MCP changes, commit or push.


## DEV-110 - Retained lazy diagnostics, shared by two actual consumers (2026-12-11)

Reuse internal/pollcache for router20s/hardware30s rather than another registry or
unowned timer. Root binds exact owners before getters; no eager probe/headless
activation. Preserve first-read blocking and cached shapes/Manager snapshot while
cancelled getters return saved state. Native work/ticker cleanup stays retained,
busy/old owners cannot replace each other, late results fail captured-run/cancel
checks and managed getters cannot restart after stop. Off-lock serial probes,
bounded single request/ticker; static panic fault. Independent nil-context and
final-starter cancellation findings fixed. PASS17groups/3repeats/1000cycles,
fullGo28/JS601/affectedvet/currentfixedbinary headless compatibility. Default
native diagnostic data/R13, H: filesystem concern and P7/race/fullvet remain open.
Evidence/rollback: root build/p6-diagnostics-baseline, single P6 phase report.


## DEV-111 - Shared generation retains caller context and one config snapshot (2026-12-11)

Thread the existing request lifetime through all provider HTTP/fallback paths;
never fake cancellation with a detached goroutine. Context APIs sit behind legacy
Background facades; shared stream consumes its already validated configuration.
Caller ctx.Err precedes protected-error redaction/success publication. Preserve
non-caller client-timeout and legacy provider semantics/SharedAccess. Native/body
cleanup stays pending, Ollama success follows cleanup, cancellation does not count.
Root independently reviewed the authored diff;11newgroups/3repeats,7affectedGo,
affectedvet/current fixed-binary headless/fourMCP compatibility PASS. Failure-path
fixture cleanup corrected before final tests. Real model/cloud NOT RUN. Do not
confuse this with owning all manual UI requests, body quotas or remote compute
attestation. Evidence/isolated rollback in p6-ai-context-baseline/single P6 report.


## DEV-112 - Retain IoT workers without cleanup hardware commands (2026-12-11)

Root owns manager1s/automation5s workers, ticker/native action/callback cleanup and
partial init handles; bounded caller join is not forced native stop. Per-row and
post-lock context checks prevent new scheduled commands after stop. Admitted relay
keeps existing Background5s semantics and persists its real result; pending OFF
plans/retry remain. A provider panic releases relay lock and conservatively marks
uncertain ON failed before existing save, no exactly-once claim. Stop never invents
OFF/delete/retryON. Preserve callback-under-lock/explicit API ownership separately.
PASS16groups/3repeats/1000cycles, fullGo28/118.215s/affectedvet/review/currentfixed
headless/fourMCP; previous JS601 unchanged. Source/fixture review fixes retained,
including restoration of real HTTP only after actual fixture drain. No deps or
newbinarypaths/realhardware/Flutter. Evidence/rollback: p6-iot-workers-baseline and
single P6 report; remaining WAN/call/outgoing owners and P7 gates are still open.


## DEV-113 - WAN run ownership and staged trust conflict fence (2026-12-11)

Managed root lifetime remains bound while savedOFF; captured enable-run owns4
workers/coalesced mode refresh/startup/native completion/offline cleanup. Distinct
lifecycle admission avoids cancellation behind HTTP/store state locks. Preserve
explicitOFF vs runtime shutdown, payloads/leases/URL policy and unmanaged fixtures.
Stage fallback HTTP off-lock, fence exactrun/cancellation before cache/save. Moving
that I/O exposed an older-poll/local-removal race; both RED cases justified a
process-local Add/Remove revision fence beforeGET/localcopy/commit. It does not
change persisted grants/authentication or later backend re-import policy.
PASS17groups/3repeats/fullGo28/JS601/affectedvet/currentfixed headless/MCP/review;
original failures retained. Explicit pairing/signaling and manual storage callers
still need separate captured-context ownership, including savedOFF compatibility.
No P6/P7 completion or remote/native-stop guarantee. Evidence/isolated rollback:
p6-wan-workers-baseline/single phase report. No dependencies/Flutter/commit/push.


## DEV-114 - Contextual WAN calls preserve OFF-safe operations (2026-12-11)

Bound16 synchronous explicit calls to root/caller/optional enable-run, capturing
client/identity/revision and joining cancellation bridges/native completion.
OFF-safe calls never implyStart; only three existing pairing entry points may
publishON. Fence startup against caller cancellation without attaching a durable
child to a short HTTP lifetime. Preserve phase/poll/error/payload/health contracts,
conditional oneRAM-first trust save and public manualAddTrusted policy. Global
revision is conservative: parallel localtrust edits can require an explicit retry,
not a claimed remote rollback. UI has one typed sole-service port, no new route or
registry. Preserve ordinary phase timeouts vsactual cancellation, no late JSON.
PASS18groups/3repeats/fullGo28/JS601/review/currentfixedheadless/MCP; originalfailed
implicitStart gate/fixes retained. Evidence/isolatedrollback p6-wan-operations-
baseline/singleP6report. Calls/outgoing/manualnative disposition and P7 remainopen.


## DEV-115 - Retain call signaling without inventing media teardown (2026-12-11)

R08/R11/R14; ADR-M20-000/004/007. Bind the existing CallState before TCP dispatch,
keep the same browser/native facades and capture a process-local session epoch
instead of relying on IP/time alone. Epoch is stable across acceptance and is not
remote authentication or a wire ID. Retain timers, callbacks, context bridges and
actual transport cleanup outside locks, with64ordinary admissions and one bounded
parent-to-timer overlap. Native timeout is pending; cleanup fault blocks restart.
Preserve ACK ambiguity and ordinary payloads, but never report cancellation as
unconfirmed success. Reentrant same-address completion cannot send into a later
session; captured different-peer routes remain compatible with P4. Root Stop only
cancels/joins; no EndCall/reset/cleanup media packet is invented. Current UI/TCP
pass caller contexts; legacy wrappers remain managed by the same owner.

25newgroups/three repeats, fullGo28/JS601, affectedvet and currentfixed-build
headless/CLI/four-MCP checks PASS. A cancelled journal-dispatch response regression
was reproduced/fixed without weakening existing tests; independent review covers
native Close, deadline, constructor panic, capacity and callback join. Physical
calls, remote authentication and hardware completion remain unverified. Evidence
and isolated rollback: build/p6-calling-baseline and the single P6 phase report.


## DEV-116 - Existing transfer owner retains outgoing controls (2026-12-11)

R06/R08/R11; ADR-M20-000/004/007. Reuse transferRun's cancellation and WaitGroup
for WebRTC/CCTV, reaction and typing; add no parallel root owner or listener.
Reserve 64 independent outgoing slots before native work or async launch. Keep
caller/root cancellation, actual cancellation-Close join and partial dial cleanup
outside locks. A cleanup timeout is pending; an unknown Close failure blocks
restart. Preserve the 4s WebRTC/3s control-dial budgets and use the existing 15s
transfer write bound where controls previously had no write deadline.

Async typing is an explicit fire-and-forget handoff: reject an already cancelled
request, reserve before spawning, then use root lifetime after the immediate HTTP
acknowledgment so normal request completion does not discard accepted typing.
No queue or retry; no authenticated-identity or remote-stop claim. Chat/files/ZIP
and ACK/history remain unchanged until their cancellation/delivery uncertainty
boundary can be implemented together. This prevents a partial change from
turning cancellation into Queued/502 and automatic WAN duplication.

13 new groups/full Go28/JS601/affected vet and current fixed headless/four-MCP
compatibility PASS. Full vet retains six unchanged native warnings; race and
hardware gates remain open. Root review and exact evidence/rollback are in
build/p6-outgoing-controls-baseline and the single P6 phase report.


## DEV-117 - Lease outgoing data and separate delivery from cleanup (2026-12-12)

R06/R08/R11/R15; ADR-M20-000/004/007. Extend the existing admitted outgoing scope,
not another transport owner, through selected-peer confirmation, file/ZIP/native
cleanup, ACK and progress. Context cancellation is distinct from ordinary provider
phase timeout. Local backpressure cannot silently select another route. Once Write
has begun, lack of reliable delivery becomes typed uncertainty; valid required ACK
is preserved separately from later cleanup failure. UI500 and browser no-response
barriers prevent automatic outbox/WAN retries, while ordinary pre-write failures
retain prior behavior. This is duplicate prevention, not an exactly-once protocol.

Native work and result classification remain retained through true return, including
ZIP/source/output Close, callbacks and owned-temp removal. Fault before blocking
panic cleanup; handle-close uncertainty fences admission. Pure legacy helpers keep
their signatures and error causes. Keep decimal10GB/64KiB/60sACK conventions; reuse
15s idle writes and the1MiB response-frame bound. Caller/root deadline or Shutdown
return does not establish native stop. No new auth/grants/schema/SDK/dependency.

43newGo groups/fullGo28/JS603/affectedvet, independentreview and currentfixed
headless/CLI/four-MCP checks PASS. Hardware and P7native/race/toolchain gates remain
open. Exact evidence/isolated rollback: build/p6-outgoing-data-baseline and the
single P6 phase report. Next bind the existing audio workflow without activation.


## DEV-118 - Bind workflow lifetime without activating resources (2026-12-12)

R08/R09/R11/R14; ADR-M20-000/004/007. Keep the existing typed audio metadata
workflow and session fence, but make it an exact localHTTPRun child. This covers
actual desktop/direct HTTP startup and rollback without a sixth listener. Skip
resource-only mode. Bind/stop is pure with respect to config, model and capture.
Separate lifecycle admission/cancellation from state so bounded root shutdown can
report pending while config/probe/emit is still running. Retain the accepted lease
through one worker and one pending event; memory-only log publication retains
its stronger existing state fence, not a new async publication framework.

64capacity must not prevent stop/disable invalidation. Signal immutable captured
session cancellation outside locks, then admit desired-state mutation against its
captured owner; reject mismatches across rebind. Rejected preference changes503
instead of a false enabled success. Keep old-session owner/epoch checks and no
root-cleanup decisions/reset/media action. The reproduced capacity RED and later
GREEN,25newGo/fullGo28/JS603/currentfixedheadless+fourMCP checks support this slice;
hardware/native/race/toolchain gates remain open. Evidence/isolated rollback:
build/p6-audio-workflow-baseline and the single P6 phase report.


## DEV-119 - Retain media authorization timers and native reads (2026-12-12)

R02/R08/R11/R14/R18; ADR-M20-000/004/007. Add a private bounded child to the
existing localHTTPRun, not a new service. Root cancellation fences ingress;
startup/finalizers/timer factories/Stop/notifications/native NFC retain actual
completion. Never join while holding authorization state. Old owner/request tasks
cannot gain a new approval. A missing expiry worker fails closed before token/SDP.
Ordinary close uses a separate live notice context; root cleanup silently cancels.
Existing R02 trust boundaries remain; no cryptographic identity claim or wire change.

Keep native PC/SC implementation and gateway routing; HTTP8s does not stop a
native read. One retained job prevents overlap and per-attempt channels prevent
old UID reuse. Gateway remains synchronous/request-owned. Explicit Windows scanner
is an OS UI handoff with Start/Release rather than an owned Wait worker; no Kill or
scan-success claim. Rescan handoff uses existing discovery admission synchronously.
PASS20newgroups/three repeats/fullGo28/JS603/current fixed-output checks. Six old
nativevet warnings FAIL, race BLOCKED; physical/native/minimumGo checks NOT RUN.
Final diff self-reviewed; independent review unavailable. Evidence/rollback in the
single P6 report and build/p6-local-background-baseline. Final P6 integration follows.


## DEV-120 - Root cancellation precedes individual rollback joins (2026-12-12)

R08/R11/R14; ADR000/004/007. Actual launcher failure +blocked fake timer reproduced
RED: root siblings were not signalled while local rollback waited. GREEN after the
configured root hook runs before local joins; all8actual main defers reuse a small
cancel-first helper. Keep order/per-owner2s budgets and native pending semantics.
Control Close failure now returns nonzero/static diagnostic. No registry/protocol/
settings change or standalone os.Exit fallback. Seven combined groups/3repeats,
1000HTTPcycles/fullGo28/JS603 PASS. Final reviewed assertion tightened without
production behavior change. Nativevet6FAIL/raceBLOCKED/minGo/physicalNOT RUN.
304s measured soak retained; first harness restart-tail FAIL on omitted emptylist,
corrected34s+5restart/two-client/fourMCP/exit0/closed/EOF PASS. No extra source read.
P6 stillneeds Workspace encode-failure drain +Find cancellation callback join;
recorded by final18-boundary inventory. No P7/UI waiver. Rollback/evidence in single
P6 report and build/p6-final-integration-baseline; no commit/push.


## DEV-121 - Retain request tails instead of adding another runtime (2026-12-12)

R08/R11/R12/R14; ADR000/004/007. Workspace's async check already has bounded
completion and busy ownership; preserve it by cancel+drain on response failure,
keeping the actual admitted HTTP handler alive. RED actualHTTPfalseclean thenGREEN.
Explicit extension Find retains its cancellation Close callback with idempotent
join; pre-cancelled request0interface/window. No new framework/transport/policy.
Five new groups/3repeats/1000callbackcycles/fullGo28/JS603/currentfixed desktop+
fourMCP/CLI/restart/revoke/exit0 PASS. Prior304ssoak/five extra restarts scoped to
17build; final18build30s smoke PASS. Alltestchildrenclosed,0extra savedreadrequests.
P6source/synthetic exit PASS; sixnativevetFAIL/raceBLOCKED/minGo/physicalNOTRUN and
R10composition-package coupling remain explicit P7gate concerns. No UI/SDK waiver.
Exact evidence/isolatedrollback in request-tail baseline/singleP6report; prior slices
and maintainer plan preserved. No dependencies/Android/settings/commit/push.


## DEV-122 - Start readiness from measured dependencies, not a blanket PASS (2026-12-12)

P6 scopedsource gate passed; P7 begins with read-only evidence. Resource domain has
no UI/project dependency, but combined main stilllinksUI; report operational
headless independence separately from host package extraction. Cached production
closure6modules inventoried; fullmodulegraph offline lookup blocked, no installs
or vulnerability/licenseclearance claim. Keep6nativevetwarnings/race/minGo/R01-R21/
heldAndroid/H:Rename/load/physical gates explicit. Do not beginP8/UI/SDK from this
entry. Continue independent audit/tests and consolidate concrete prerequisite or
architecture proposals rather than silently bypassing gates. Docs-only rollback
in p7-entry-baseline; preserve allP6 working source/contracts/maintainer inputs.


## DEV-123 - Fix native lifetime contracts and measure real bounds (2026-12-12)

P7/R14/R18: typed native outparams +tag-gated same-size union views preserve24byte
ABI/scalars; uintptrescapes is a compiler lifetime correction, not suppression.
Native BSTR full-length copy rejects NUL URLs; direct Explorer child pointer avoids
stored Go address. Native packet0frame/no signal and checked Release HRESULT fix
2reproducedREDs; unreaderror releases0, copiedPCM neveroutlives native release.
PASS16groupsx3/checkptr/fullGo28/JS603/fullvet0/independentreview. Nohardwareproof.
QPC corrects measured Go-clock granularity, not production clocks.12bounded cases
measure realcacheddomain/copy/32-slot admission, not10k installedresources or100
active sessions. Initial inconclusive timings retained. Allocation hotspot proven
by counters+escapeanalysis; separate matched-copy fix next, no newindex/registry.
Evidence/rollback p7-native-baseline/singleP7report. P7 overall IN_PROGRESS; race/
minGo/metadata/security/license/native hardware/hostcoupling gates retained.

## DEV-124 - Retain only the matched cached peer (2026-12-12)

P7/R12: compiler escape analysis and the real selection/snapshot workload showed
one heap object per visited peer at two callback sites. Copy only the matching
candidate inside the unchanged branch. This preserves predicates, first-match
order, identity/route/epoch/cancellation and detached selection; traversal remains
O(N). No index, registry, limit or permission change.

RED allocation test 43/313/3013 at 10/100/1000 peers; GREEN 16/16/16, zero provider
calls. Same QPC harness at 1000 peers: roughly 3017 to 20 allocations and p50
171.6 to 42.5 microseconds, including measurement overhead. This is not a device
capacity or latency SLA. PASS focused three repeats, six affected Go packages,
603 JS tests, full vet zero warnings, independent review and same fixed desktop/
MCP headless restart/revoke/cached-read/closed/EOF fixture. Zero extra EXE paths;
six saved MCP reads and 12 commands generated zero additional source requests.
Selective rollback/evidence: root build/p7-peer-allocation-baseline. No persisted
format, dependencies, real settings, hardware, Flutter, commit or push. P7's race,
minimum Go, dependency/security/license, physical and host-coupling gates remain.

## DEV-125 - Escape model text through the existing formatter (2026-12-12)

P7/R22: reuse escape-first formatMarkdown for dormant CCTV AI responses/errors,
escape progress/model/latency/notice/exception labels and the active reasoning
header. Include the old dormant diagnostic progress label found during review.
No controls, provider request shape, prompt, permission or media behavior changed;
raw HTML/marked-only syntax in dormant helpers becomes inert/basic formatting.
Six RED cases retained, 13 focused and full JS609 PASS; affected Go and current
embedded-asset tests PASS. Same fixed desktop rebuilt with exact source bytes;
MCP unchanged. Actual headless/four-MCP/restart/revoke/closed/EOF PASS with zero
extra cached-read source requests. Independent plus final root review; no browser
exploit/global renderer-safety claim. Six-path rollback/root evidence in
p7-render-boundary-baseline; preserve prior app.js/P6/maintainer edits.

## DEV-126 - Treat advisory matches and missing budgets as open gates (2026-12-12)

P7/R15/R23/R24: cached go mod verify PASS, but public metadata identifies known
version matches. Manual source review distinguishes active standard JSON/parser,
multipart/Range APIs from absent SDK HTTP/SSE, later segmentio, template/os.Root
mechanisms. Go1.27.0 requires a patched1.27.5-or-newer test/build toolchain for this
snapshot. No exploit, complete callgraph scan, legal clearance or deployed safety
claim. SDK upgrade would raise the declared minimum/add dependencies and remains
an explicit compatibility decision; no silent go.mod/go.sum change.

An actual bounded2098359-byte MCP initialization is accepted, with no tool calls.
SDK full-message decoding/handler queue have no application budget. Schema checks
and a decoded-message wrapper act too late; a total-session LimitReader is wrong.
Prepare message/aggregate admission design preserving legacy batch/cancel/EOF and
four schemas before any transport/cap change. Separately propose isolated patched
Go, supported race compiler and pinned govulncheck; install nothing without the
execution plan's explicit prerequisite approval. P7 stays IN_PROGRESS, not waived;
P8/UI/public SDK remain gated. Full scope/results/rollback are in the single P7
report. No credentials, real hardware, Flutter, commit or push.

## DEV-127 - Use approved isolated tools and retain actual scanner findings (2026-12-12)

Maintainer approved Go1.27.5, compatible MinGW and govulncheck1.11.0. Verify official
archive/release hashes, sizes, paths/types and notices before extraction/execution;
Windows tar parses the compiler SFX as data. One root build/p7-tools tree totals
1,206,626,023 logical bytes including retained archives; scanner cache is separate.
Only child-process PATH/GOROOT/CC/CGO changes; shared C: build cache is intentional.
No production dependency, Go minimum, global settings, real credentials or hardware
change. App dependencies resolve offline/readonly; advisory metadata is networked.

PASS race28packages332.407s/zero race warnings; separately instrumented actual MCP
child9.786s, normal CGO0 Go28/137.747s, patchedvet0/22.807s, independent setup/
scanner interpretation and final root review. No test process interrupted. Rebuild
only two existing fixed outputs with1.27.5, then source/binary scans and actual
headless/CLI/four-MCP/restart/revoke/closed/EOF gates. Twelve commands/six saved
reads add0source requests; all owned children closed. Unchanged JS609 evidence
retained; Flutter excluded. These are executed Go/synthetic/native-metadata scopes,
not driver, physical, deployed or globally race-free guarantees.

Patched source/binaries have zero stdlib findings in this scan, but five dependency
IDs remain; JSON scanner exit0 is completion only. SDK's four unreviewed records
omit symbols, causing identical conservative marking of all SDK packages/functions;
HTTP/SSE/later-parser qualifications remain, not suppressed. Old1.27.0 binary26-ID
results retained. SDK1.9.1+x/sys0.44/minGo1.25 proposal is separate and pending;
tools approval is not dependency approval. No fork/custom transport/new MCP feature.
R23 aggregate queue, R10 host boundary, held identity/Android and hardware gates
remain. Evidence and four-document selective rollback: root build/p7-tool-validation-
baseline/same P7 report. All1073 unrelated starting files preserved; no commit/push.

## DEV-128 - Approved MCP upgrade with explicit legacy contract (2026-12-12)

Maintainer approved official SDK1.9.1+x/sys0.44.0, required indirect modules/
notices and minimumGo1.25. Preserve the original four-tool goldens and three
versions rather than accepting changed SDK inference. Captured explicit v1
schemas feed generic SDKAddTool; server-local successful tools/list projection
preserves old omission semantics with detached copies. Agent explicitly selects
2025-06-18; both standard transports keep16MiB input cap. No custom parser,
listener, new tool, remote grant or generated-media request.

PASS Go28/182.449s, race28/271.544s, instrumented MCP child/7.853s,
JS609, fullvet0, source+two fixed-binary scans0findings, cacheverify/graph/notices
and actual SDK1.0/four-tool/current same-PC saved-read/restart/revoke/closed/EOF.
Seven saved MCP reads add0source requests; only two existing appEXEs overwritten.
Initial schema RED, TLS fixture failure and maximum16MiB/4KiB race deadline FAILs
remain recorded. Test-only verifier evidence now distinguishes rejected keys from
unbuffered alert timeout without changing production crypto/deadlines. Final cap
tests separate natural fill from small fragmented cap cases; maximum fragmented
CPU/latency remains a residual, not a passing claim or byte-cap bypass finding.

R23 aggregate queue remainsOPEN: middleware runs after SDKAsync; a semaphore or
Connection wrapper is not a compatible admission fix. R10/held identity/Android/
minimumGo compiler/physical/deployment gates remain. Notices preserve23upstream
texts, not release/legal clearance. Exact12-path baseline/owned new paths/hashes/
selective rollback are in root build/p7-mcp-upgrade-baseline; reverting only this
slice must preserve all earlier dirty source and reinstates old advisory matches.
No commit/push/user-data/settings migration/Flutter/P8/public SDK.

## DEV-129 - Extract the existing local-service owner without cloning state (2026-12-12)

R10/ADR001/007: move only the five-stage lifecycle into internal/runtimehost with
stdlib-only imports. UI keeps concrete HTTP/IPC bindings/static diagnostic labels;
Host is a type alias at the compatibility facade, not a second runtime. Preserve
partial-start closers, cancellation precedence, startup barrier, reverse once-only
cleanup and honest pending result. No provider/policy/route/store/dependency/UI
change. FullGo29/104.233s, affected root/UI/host race/105.120s, nine pure groups
three repeats, JS609/fullvet0/importgraph/reviews/current same-PC MCP/CLI PASS.
Seven saved MCP reads add0source requests. Only current desktop EXE overwritten;
MCP unchanged. Source/current desktop scans0findings in recorded scope.

R10 remainsPARTIAL because ResourceHost/combined main still import internal/ui;
no full independent-host, physical, deployed, session0 or SDK claim. R23 admission
policy/SDK-hook proposal requires a separate compatibility/dependency decision;
no semaphore/wrapper shortcut, fork or quota implemented. Seven beforecopies/two
new paths/source freeze/selective rollback in root build/p7-runtime-host-baseline;
preserve previousSDK/P6/maintainer work. No Flutter/hardware/userdata/commit/push.

## DEV-130 - Keep runtime commands backend-owned and authority injected (2026-12-12)

R10/ADR001/007: move existing command parsing/dispatch and bounded duplicate fence
to internal/runtimecontrol; UI binds the existing authority/Workspace/lazy manager/
shutdown. Preserve mutation-only fence initialization, exact operations/envelopes/
4KiB/32KiB bounds/reasons, selection/approval/revoke/cancellation and ack/flush
order. Existing browser and command-purpose semantics unchanged. Mode validation
and missing-port guards contain invalid internal composition, not new permissions.
No new state owner, listener, provider, store, quota, dependency, SDK or product UI.

PASS16groupsx3normal/race, UIcontracts+4compositiongroupsx3, fullGo30/151.139s,
backend/UI/root race/124.857s,JS609/fullvet0/importgraph/review/current-source
headless/CLI/fourMCP/oldSDKclient/restart/revoke/closed/EOF;7saved MCP reads add0
source requests. Only current desktop overwritten, MCP unchanged; scans0findings
in scope. Runtimecontrol still uses existing extension/DPAPI contracts; domain and
UI separation are not fully complete. R10 remainsPARTIAL; R23 unchanged/pending,
no fork/limits inferred from continue. Next localAuthority seam inventoried only.
Six beforecopies/five new paths/seven-source freeze/selective rollback under root
build/p7-runtime-control-baseline; preserve all earlier work. No Flutter/hardware/
real credentials/settings/commit/push/P8/public SDK.

## DEV-131 - Move local session state, keep transport and resource policy separate (2026-12-12)

R10/R05/ADR001/007: stdlib-only localauthority owns the same private maps/mutex/
entropy/digests/expiry/purpose/HTTP request checks; UI maps neutral values to old
v1 DTOs through the same sync.Once pointer. Exact policy/consumption/error/Host/
header/canonical route/browser access/caller detach unchanged. Shared audio/
signaling token helpers preserve format/hash, not grant authority. No second
authority, persistence, dependency, listener, peer authentication or UI. Constructor
clock/token seam only, secure defaults, no exported maps/mutable policy setters.

PASS12pure groupsx3normal/race,7mixedUI+3adapter groups and regression fixturesx3,
fullGo31/136.006s,authority/UI/IPC/root race/129.878s,JS609/fullvet0/importgraph/
review/current headless/four-MCP/oldSDKclient/restart/revoke/closed/EOF.7saved MCP
reads add0requests; source/current desktop scans0findings in scope. Existing EXE
overwritten only; MCP unchanged. Initial cache setup BLOCKED, approved sharedcache
retry PASS; verified owned duplicate-cache/compiler artifacts cleaned, raw evidence
retained. No source test failure hidden. Pure negatives relocated into owner.

Ingress/IPC remain separate security boundaries; local session authority is not
resource permission, HTTP firewall, app attestation or remote peer identity. R10
stillPARTIAL; concrete composition/next localingress seam remain. R23 unchanged/
pending/no SDK fork or quotas inferred. Seven beforecopies/four new paths/source
freeze/scoped rollback root build/p7-local-authority-baseline. Preserve earlier
work; no Flutter/hardware/real data/commit/push/P8/public SDK.

## DEV-132 - Extract the real local guard with explicit authentication mode (2026-12-12)

R10/R05/ADR001/007: localingress owns same116route/method inventory and transport/
auth/body guard; UI injects same authority and principal binder. Production always
has real auth; new Wrap missing-authority fails401, explicit TransportOnly retains
test-only legacy semantics. No anonymous config mode or unused unguarded UI
production helper. Preserve auth-before-binding-before-body ordering, limits/
exemptions/status/headers/deadlines and writer identity; no resource/identity/
permission/store/route/dependency change. Source segments/constructor and
independent before-route golden prove compatibility; graph stdlib only.

PASS12groupsx3normal/race,3retained+3newUIgroups/old compatibilityx3,fullGo32/
137.916s,ingress/UI/IPC/root race4/114.489s,JS609/fullvet0/source+desktop scans0/
current headless/CLI/fourMCP/oldSDKclient/restart/revoke/closed/EOF.7saved reads add0
source requests; existing desktop overwritten only, MCP unchanged. Root completed
final self-review; delegated final review NOT RUN due capacity failure, not PASS.
R10 remainsPARTIAL/concrete HTTP lifetimes next inventoried only; R23 pending/no
SDK fork/quota inferred. Six beforecopies/five new paths/scoped rollback root
build/p7-local-ingress-baseline. No Flutter/hardware/userdata/commit/push/P8/SDK.


## DEV-133 - Move actual listener lifetime behind concrete child ports (2026-12-12)

R10/R08/ADR001/007: stdlib localserver.Run owns real listener/ctx/retry/start/Serve/
drain barriers and once worker. Existing serveMu/serveRun retains sole admission;
UI only binds actual workflow/background partial startup and ordered shutdown.
Constructor is inert: publish then Start; unused busy candidates cancel without
spawning a barrier worker. Start failure/panic and pre-Start shutdown retain true
cleanup. Cancellation before Start skips child creation. Same routes/authority/
body deadlines/provider grants/10retry policy; no parallel owner or transport.

PASS10newgroups x3normal/race, retained9HTTP+6workflow,fullGo33/affectedrace5/JS609/
vet0,independent review,7stdlib-import graph,source+desktop scan0,current fixed
headless/CLI/4MCP/oldclient/restart/revoke/closed.7saved reads add0requests. Only
existing desktop overwritten; MCP unchanged. R10stillPARTIAL: resource-only root
composition remains UI-linked. R23decision/heldidentity/minGo/physical/deployed
gates remain. No P8/SDK. Exact ownership/rollback root build/p7-local-server-baseline;
no Flutter/hardware/realdata/dependency/commit/push. Preserve all earlier changes.


## DEV-134 - Compose the resource-only host without a desktop owner (2026-12-12)

R10/R08/R05/ADR001/007: actual --headless calls resourcehost.New with existing
Manager/Workspace/Authority/Fence/localserver/runtimehost/audioipc owners; desktop
shares moved HTTP adapters through localapi and protected factories extensionhost.
ui.NewResourceHost forwards without mutating globalHTTPServer. Headless private
media-principal binding is omitted because none of its permitted handlers uses
it; existing Authority/scoped adapter grants remain authoritative. No new daemon,
registry, durable grant, transport, dependency or feature.9routes/5pipes and cached
versus explicit selected read contract retained. Combined desktop still linksUI.

Source-only equivalence/import review PASS; UI focused3repeats and independent
before-binary21case golden PASS. New9host+6APItests awaiting final run: agent
reported two fixtureFAILs corrected in source, not relabelled PASS. Required
normal/race/compiled graph/fullscans/currentbuild parity BLOCKED by workspace
credit failure in automatic approval review; independent final review NOT RUN.
Do not bypass or promote P7. Existing EXEs unchanged. Exact checkpoint/results/
owned rollback root build/p7-resource-host-baseline; all pre-existing source/
maintainer data preserved. No Flutter/hardware/userdata/commit/push/P8/SDK.


DEV-134 acceptance update (12 December): review capacity restored without bypass.
9host+6APIgroups x3normal/race PASS; fullGo35/124.135s,affectedrace5/
116.263s,JS609/vet0,compiled227packagegraph and independent review
PASS. Actual before/current21HTTPcases match;4MCP/oldSDKclient/saved0extra/restart/
revoke/closed PASS. Prior fixtureFAILs corrected in tests only; historical credit
BLOCKED retained. Existing desktop4182D129...87F4C910 overwritten only/MCPunchanged.
Supported resource-only package independent; combined desktop stilllinksUI.
R10legacy/R23/heldidentity/minGo/physical/deployed/P7 gates notwaived. NextR22
inline peer-ID handler issue identified, not fixed in this slice. Same ownership/
rollback evidence root; no deps/hardware/Flutter/realdata/commit/push/P8/SDK.


## DEV-135 - Keep peer identity as captured data in the existing UI (2026-12-12)

R22/R05: remove raw claimed peer ID from inline JS; static marker/propertyclosure
captures existing String(IDorIP)/action. Everything outside renderer, old save/
permissions/backend remains identical. No new UI/authority/identity semantics.
ActualVM RED4fail->GREEN5/fullJS614/Goaffected5/vet0/independentreview/exactcurrent
asset/current4MCP+oldSDK/saved0extra/restart/revoke/closed PASS. FullGo35/race5
from unchanged Go source preserved; VM not realbrowser/keyboard/deployed proof.
Only same desktop output overwritten/MCPunchanged. Scope/ownership/rollback root
build/p7-peer-render-baseline; no hardware/deps/Flutter/userdata/commit/push/P8/SDK.
R13legacy diagnostic labels identifiednext; no P7/R23/heldgate waiver.


## DEV-136 - Describe legacy analytics as metadata, not readiness (2026-12-12)

R13/R21: preserve sameWMI/CLI/memorycalls,JSONfieldtypes,config/permissions; pure
labels unknown onerror/empty,explicitlogicalCPU/GPUnameonly/modelinventoryonly.
Browsertext/neutralcolor follows observation; no loaded/install/inference/GPU
claim or newprobe/provider/API. Legacybool candidate presence retained; failed/
emptyCLIlist remainunknown. No UIredesign.3Go+4JSgroups/fullGo35/fullrace35/
instrumentedMCPchild/JS618/vet0/scans0/currentexistingEXE+4MCP/restart/revoke/
closed/saved0extra PASS. Actualrace298.063s, notforcedmaxfragmentstress
clearance. Crossreview production PASS; JSauthornotindependenttestapproval.
Limits: contextless/unboundeddiagnosticcommands/parse unchanged,physical/deployed/
minGo1.25NOTRUN. Scope/isolatedrollback root build/p7-analytics-label-baseline.
R23quotas/fork/heldidentity/Android/WAN/budget/clock/filesystem/P7gates unchanged;
no newEXE/deps/realdata/Flutter/hardware/commit/push/P8/SDK.


## DEV-137 - Capture device-control arguments as data (2026-12-12)

R22/R05: seven fixed markers/property callbacks replace claimed/saved metadata
inside inlineJS in three existing renderers. Same targets/defaults/native controls,
sort/disabled/confirm/event propagation and all action/backend permissions. No new
UI/dispatcher/identity.8VM RED->GREEN/fullJS626/affectedGo5/vet0/root review/current
fixeddesktop exactasset+fourMCP/oldSDK/saved0extra/restart/revoke/closed/scans0 PASS.
Delegated final review NOT RUN: reviewer-credit error. Unchanged Go retains full35
race/normal/child evidence; VM not live-browser/global-XSS/cryptoidentity claim.
Rollback owned8before/one newtest or selected hunks per evidence root
build/p7-device-controls-baseline. No data/deps/Flutter/hardware/commit/push/P8/SDK.

## DEV-138 - Approve bounded MCP admission and a narrow SDK patch (2026-12-12)

Explicit maintainer reply approves16ordinary pending messages and32MiB retained
input per MCP connection, close on overload, and maintaining a narrow pinned
SDK1.9.1 local patch if official hooks are insufficient. Existing16MiB frame cap,
three old protocol versions/four tools/schema/client contracts and no new listener
remain. Proposal/acceptance/rollback in P7 report. Implementation pending; no
waiver of cancellation/batch/write ownership, tests, notices or other P7 gates.
Next record exact source/version/hash/patch and bounded control behavior before
activating. Rollback current official1.9.1 dependencies/options, no user migration.


## DEV-139 - Bound MCP input at its existing owners (2026-12-12)

Implements explicit DEV-138 approval with pinned1.9.1 local source patch
nearmitra-admission-1.16pending messages/32MiB retained backing; whole-frame/batch
admission, unknown/copy capacity charged, EOF/overflow cancels calls+notifications,
actual worker/write/response-consumer completion controls release. Standalone
cancel synchronous/static cause+log; default transports unchanged. This deliberately
closes overloaded sessions and removes retained peer cancellation diagnostics only
in opted-in profile. No new parser/transport/listener/tool/grant/identity migration.
Private IO ledger/hooks preserve original message structs/private version hooks;
no upstream tests/goldens relaxed.226base files unchanged,3production changes.

Full upstream2packages/new19groups x3race/appfull35normal+race/instrumentedMCPchild/
JS626/vet0/currenttwoEXE+fourMCP+oldSDK/saved0extra/restart/revoke/closed PASS.
Current scans0findings cannot identify local SDK version; separate officialbase
version0 + exact reviewed patch, not full patched SDK callgraph clearance. Previous
fixture/setup/private-struct failures retained.32MiB not processRAMCPU, maxfragment
race FAIL remains open. Rebase/test/notice duties and rollback selected replace/
options/patch together in NEARMITRA_PATCH.md/root evidence. No realdata/hardware/
Flutter/Android/newEXE/commit/push/P8/publicSDK. Other P7 gates not waived.


## DEV-140 - Keep remote avatars as display text (2026-12-12)

R22/R05: unvalidated avatar string from Nearby/WAN no longer becomes HTML or forged
device markers. Five exact substitutions at existing avatar/initials/address/port
text sinks; same metadata captured for operations, no route/grant/identity change.
Initials already ASCII-sanitized and normal IP/ports typed/sourced; those changes
are defense in depth. Six VM cases1pass5fail ->6pass, full14device/JS632/Goaffected5/
vet0/source review/exact currentdesktop+fourMCP/oldSDK/saved0extra/restart/revoke/
closed PASS. Unchanged Go/SDK retains full35race/normal/actualchild evidence.
VM not browser/globalXSS/cryptoidentity proof; local SDK scanner-version caveat
retained. Only same desktop output rebuilt, no newEXE/deps/hardware/userdata/
Flutter/Android/commit/push/P8/publicSDK. Rollback6beforecopies/selected laterhunks
per root build/p7-device-text-baseline; preserve all R23/earlier/master work.

MinimumGo1.25.0 compatibility tool remains a concrete unapproved proposal in P7
report, no install/download authorized by this decision. No P7 gate waiver.


## DEV-141 - Use an existing exact-minimum Go runner (2026-12-12)

Options: isolated official1.25.0 archive, existing authorized runner, or hold.
Maintainer explicitly selected existing Go1.25.0 runner and will provide path.
No archive/compiler download or setup authorized. Actual runner path/access and
version remain pending; compatibility NOT RUN. On receipt verify version and use
the recorded process-local offline synthetic test plan; fixed app builds remain
approved1.27.5. No dependency/default environment/realdata/production-runtime change.
Do not silently choose another compiler. Reversal is stopping local test-tool
selection; another install requires separate decision. No P7 gate waiver.


## DEV-142 - Verify existing tool availability before proposing an install (2026-12-12)

Maintainer clarified no verified1.25.0 runner/path exists and authorized bounded
read-only discovery, actual go version checks, then proposal if unavailable;
downloads/installs/global PATH/defaultGo/dependencies/minimum changes prohibited
without approval. Search found only installed1.27.0 and isolated1.27.5, both exit0
absolute version probes with auto-fetch/telemetry/config disabled. No exact1.25
cache/toolchain/wrapper or accessible configured local runner found. No whole-disk
or unknown remote-runner absence assertion. Minimum compatibility NOT RUN.

Revised concrete isolated official1.25.0 ZIP proposal:64.3MiB download,512MiB
extracted logical ceiling/576.3MiB archive+tools,actual footprint measured after
approval before extraction, official SHA256 pin/LICENSE/path verification,
offline synthetic tests only. NOT APPROVED/DOWNLOADED; no new dependency/default
or app build. Keep patched1.27.5 fixed outputs. Stop tool selection for rollback;
no installation/cache changes to reverse from search. Proposal/evidence root
build/p7-minimum-go-search and P7 report, no gate waiver/commit/push/P8/SDK.


## DEV-143 - Hold minimum-Go installation; keep validation open (2026-12-12)

Maintainer explicitly selected: "अभी installation रोकें; minimum-Go gate खुला रखें".
Isolated1.25.0 archive proposal remains HELD/NOT AUTHORIZED. No download/install
was started; no tool/cache/global/default/dependency/minimum/source/binary change.
Exact compiler unavailable in prior searched scope, compatibility NOT RUN/OPEN.
This is neither a validation waiver nor permission for P7 exit/P8/publicSDK.

Keep the hold until explicit changed authorization; generic continue does not
authorize installation. A newly supplied verified existing runner can use the
recorded offline compatibility plan. Other independently authorized P7 work is
not paused by this installation-only decision. No tests rerun for document change.
Rollback only owned document hunks; no installation exists to undo. Evidence root
build/p7-minimum-go-search, source/binaries/master inputs preserved.


## DEV-144 - Approve isolated exact-minimum compiler setup/tests (2026-12-13)

Maintainer explicitly changed DEV-143: if exact1.25.0 was not found, install the
proposed official64.3MiB ZIP and proceed. Scope is one isolated tool root, archive
plus extracted files <=576.3MiB logical (512MiB expanded ceiling), pinned SHA256,
ZIP path/type/actual size and license verification before extraction/use. Build
cache growth/filesystem allocation overhead separate. No global PATH/defaultGo,
production dependency/minimum version or installed application change. The old
compiler is for offline synthetic compatibility only; app outputs keep1.27.5.
No P7 waiver, hardware/Android/Flutter/P8/publicSDK or release approval. Fresh
evidence and selective document rollback at build/p7-minimum-go-validation;
stop process-local tool selection to reverse use, preserve shared/global tools.


DEV-144 acceptance13December: isolated setup and exact1.25.0 full35normal Go,
12strictnative groups, retainedSDK suites, oldMCP/Agent/actualchild compatibility
and fullvet0 PASS. Archive+tools263.47MiB logical; no default/dependency/minimum/
fixed-output change. Initial installed-app preflight block resolved by maintainer
closure; no automatic stop. Initial telemetrylocal evidence retained, synthetic
profile officialoff verified before tests. Compatibility is not security or P7
exit approval. Evidence build/p7-minimum-go-validation.

Initial full1.25 FAIL (UI compiler SSA panic,34other test packagesPASS) retained.
One existing native test fixture now returns typed allocated memory+oncefree from
a cleanup-owned helper; same copy/parse/free-before-assertions/negative cases.
Normal optimizations unchanged;12groupsx3normal/12strict on1.25 and12groupsx3race
on1.27.5PASS before final full1.25PASS. No compiler/test suppression or production
code change. Rollback includes this one test hunk with its captured beforecopy.

## DEV-145 - Recheck actual H: ZIP publication; retain unknown cause (2026-12-13)

Use the unchanged TestMobileFolderWithoutZipSuffix path through ZIP extraction,
StoreReceivedFile and actual directory publication, matched on H:/C: with100
repeats each, plus existing H:cancellation/quota/archive groups x3. Both100/100
and focused groups PASS; exact file contents checked by original test, all owned
temp roots cleaned nonrecursively after tests. Go1.27.5/offline/isolated only.
This extends the earlier rawrename probe with actual application-path evidence;
prior AccessDenied remains OPEN/UNKNOWN and its logs retained. No AV/ACL claim,
retry/permission/quota change or deployed reliability inference. No app source
modified. Rollback matching document hunks only; evidence roots are owned and
must be checked before any later cleanup. P7 remains IN_PROGRESS, no waiver/P8.


## DEV-146 - Measure fragmented input; retain failure and selected decoder evidence (2026-12-13)

Memory-only publicIOTransport diagnostic keeps production16MiBframe/16pending/
32MiBsettings and30s context. Initialreadgate prevents decoder headstart during
stack/profiler setup. NormalfourcasesPASS; race naturalcasesPASS, both4096byte
fragmentedcases timeout30sFAIL. No source/parser/cap/experiment change. CPUtops
and actualstacks select1.27.5 JSONv2/jsontext; earlier v1stream.go inventory does
not describe selectedpath. External92% samples lackcomplete attribution; no
definitive asymptotic/rootcause/harmlessness claim. All8decoder retirements and
both ownedprocess/temp cleanups verified, historicalFAIL staysOPEN. Optional
unbudgetedcontrol notrun; no causalquota-effect comparison claimed. Next minimal
stdlibreproducer/upstreamreview before proposing a compatibility/toolchain fix.
Evidence root build/p7-mcp-fragment-diagnostic; rollback matching4document hunks
only, no app/userdata migration. P7 IN_PROGRESS; no P8/publicSDK/exit waiver.


## DEV-147 - Isolate fragmented decoder failure without SDK (2026-12-13)

Use stdlib-only finite RawMessage decoding with samepaddedJSON/gatedinput/30s
callerawait, plus separateactualDecode retirement afterReaderClose. Normal5PASS;
race4PASS/16MiB4096case30sFAIL. SDK/applicationgraphabsent, verified135package
closure. This isolates a reproducing configuration independent ofMCPadmission;
no completeCPU/asymptotic/production-safety attribution. All10workers retire.
Boundedofficialupstreamsearch found no verifiedmatchingfix/version; do not patch
verifiedtools/switchexperiments/replaceparser/loosenlimits. Keep localunposted
reproducer and evaluate supportedfix or reviewedcompatiblemitigation. Continue
independentR21finalpeer-error privacy containment with freshbaseline. Evidence
build/p7-stdlib-fragment-repro; matching4documenthunks rollback only, no data/source
migration/commit/P7waiver/P8/publicSDK. No externalissue/message was posted.


## DEV-148 - Bound the final remote AI error projection (2026-12-13)

Existing granted default Nearby AI streaming returned raw request/provider errors,
including configured URL/userinfo/query/body text. Choose one fixed 33-byte reason
at the final peer error envelope. Keep internal errors and all grant, cancellation,
stream/partial response, send guards, custom callback and file ACK paths unchanged.
No new error parser, identity/grant owner, provider permission or wire schema.
Unknown clients parsing raw reason text can observe this intended privacy change.
Six disclosure REDs then nine GREEN cases, focused x3/full Go35/affected race2/
minimum1.25.0 affected2/vet0/JS632/exact one-statement diff and independent review.
Initial JS failure was isolated profile setup; full unchanged tests then passed.
Current desktop rebuilt at existing path; current same-PC smoke PASS.
Source/binary scan0 IDs is scoped; local SDK version is still unidentified. Do not
claim universal envelope size or global secret-free behavior: variable sender
metadata, intentional model output, custom callback content and cloud legacy
error-as-success bodies remain separate. Next scoped cloud correction must use
actual error returns, preserve success strings and manual Ollama Offline behavior.
Evidence build/p7-ai-error-privacy; rollback only5owned beforecopies+1new test or
matching later hunks. No user-data/dependency migration, hardware, release or P7
waiver. R23 performance FAIL stays open; P8/public SDKs remain gated.


## DEV-149 - Treat terminal cloud HTTP failures as errors (2026-12-13)

Gemini/OpenAI/Groq terminal non-200 responses returned raw provider bodies with
nil errors, bypassing DEV-148 and accepting them as answers. Choose empty answer
plus bounded static error at exactly those3return statements. Do not classify
answer text or alter retry/fallback/transport/credential/grant/parser policies.
Local cloud failures now use existing error projection and preserve last answer/
accepted count; attempted lastQuery/busy lifecycle remains. Successful intentional
Error:/PRIVATE text remains unchanged.22newleafcases:16RED/6positive then66GREEN
executions x3; fullGo35/raceaffected2/minimumaffected2/vet0/JS632/currentfixedCLI/
fourMCP/oldclient/restart/revoke/closed/EOF PASS. Independent review agrees.
Both fixed outputs rebuilt: changedAIpackage appears in both compiled closures,
no new EXE path. Scans0IDs remain scoped with localSDKversion unidentified.
Unprotected legacy transport errors/manualOllamaOffline/bodyread/malformed200/
missing-key demo remain separate. No generalprivacy claim, newquota/dependency/
identity choice or P7exit waiver. Evidence build/p7-cloud-error-privacy; rollback
only5owned beforecopies+1newtest or matching later hunks, no user-data migration.


## DEV-150 - Bound local My AI error JSON at its final projection (2026-12-13)

Legacy generation errors may include requestURL/key/transport detail. Choose
only handleAIQuery final response projection; no AI error wrapper/type change.
Use existing protected-provider generic Error: text; map errors.Is ErrUnavailable
to its trusted sentinel constant advice, not the original error's text. HTTP200/
single response schema and successful/model/Offline text stay unchanged. Internal
errors.Is/As and saved-state/count lifecycle remain tested. Error JSON is currently
90/121bytes; no success/body/process quota implied. Background generation call
unchanged: request disconnect context propagation is not implemented here.
RED5FAIL/6PASS→11GREEN x3=33executions, fullGo35/affectedUI+AIrace2/filteredminimum2/vet0/JS632/
currentfixedCLI/fourMCP/oldclient/restart/revoke/EOF/cleanup PASS. Temporary fixture
credentials only, no real model/settings. MCP graph excludesUI, so only existing
desktop rebuilt. Source/binary scan0 is scoped with localSDKversion unidentified.
Evidence build/p7-local-ai-error-privacy; rollback5owned beforecopies+1new test or
matching later hunks. Broader legacy output/context/body-read/clock/trust/physical
gates and R23 performance FAIL remain; no P7exit/P8/publicSDK/release waiver.


## DEV-151 - Verify1000served independent-host lifecycles (2026-12-13)

Existing1000UIbind/stop cycles did not serve requests or cycle resourcehost.Run.
Add real ephemeral HTTP GET503 per fresh sequential host with4fakeIPC stages,
actual successful connection/listenerClose and HTTP/Run retirement, reverse
once-only cleanup/stopping snapshots/read-only injected stores. Port reuse is
separate diagnostic because OS TIME_WAIT is not a live owner; policy recorded
before execution, no retries/reuseflags or attribution shortcut. Independent
review strengthened successfulClose and listener-closed-before-Run-return gates;
all final fullpackage normal/race/exactminimum suites PASS1000cycles each.
No production change or competing owner; fakeIPC/store counts are not realIPC,
zero filesystem activity, concurrency/native-stop/peak/leak/capacity proof.
Retain prior current idle31sample357.799s+6restart evidence, no redundant rebuild.
Evidence build/p7-host-lifecycle-soak; rollback4owned docs+1newtest/matching hunks.
Other security/identity/Android/WAN/aggregate/clock/active-load/deployed gates and
R23performanceFAIL remain; P7 IN_PROGRESS, no P8/publicSDK/release waiver.


## DEV-152 - Final P7 evidence and finite exit decision (2026-12-13)

Maintainer requested finishing P7 rather than repeated small slices. Freeze source
and close the consolidated regular normal/race/instrumentedchild/minimum/vet/JS/
graph/module/scan gates once. All regular checks PASS; retainedR23stressFAIL,
legacy security/desktoparchive policy and physical/deployed scope remain genuine
decisions. Do not invent more tasks from every PARTIAL label or call a waiverPASS.
Original full-scope P7 EXIT BLOCKED. The limited Windows headless source gate with
named exceptions is a reviewable PROPOSAL ONLY, not accepted. It keeps local
authority/pinned-adapter grants inside scope, excludes unresolved legacyID/IP/
Android/WAN/desktopZIP, retains R23FAIL/SDKcoverage limits/physicalNOTRUN, and
permits only bounded P8WindowsUI source eligibility AFTER explicit acceptance.
Plan§1/§4/P7exit line112 require that decision; Android/dependency/migration/cloud/
hardware/release holds persist. Evidence build/p7-final-closeout, rollback matching
4document hunks only. No source/dependency/binary/user-data changes or release.


## DEV-153 - Preserve original P7 scope and checkpoint accumulated work (2026-12-14)

Maintainer rejected DEV-152's limited Windows-source exit and all risk/failed-test
deferrals. Choose original full-scope P7 IN_PROGRESS; no exceptions accepted.
Consolidate implementation, approval and physical prerequisites for R23, legacy
identity/grant migration, Android interop, Nearby/WAN trust, ZIP aggregate policy,
hardware/browser/two-machine/deployed validation and complete dependency/SDK review.
P8/public SDK/release preparation remain held; no migration or hardware authority
is inferred. Safe request-context work is WIP: new actual-handler RED test has
six failing leaves/two positives, production fix and GREEN acceptance pending.

Maintainer separately explicitly requested today's work be committed/pushed to
GitHub. This authorizes a WIP checkpoint of the 384 existing changed/new module
paths on develop/origin/develop, preserving the maintainer plan edit and original
notices/SDK bytes. Generated tools/binaries/raw evidence/profiles/private configs
remain excluded. Use the established author identity from preceding commits only
for this command, without global Git configuration. Review inventory/apparent
secrets/artifacts/diff before staging the exact path list; regular fast-forward
push only. The backup accepts no risk and changes no source/dependency/user data.
Existing test results remain scoped historical evidence; do not label current
tests PASS while the new context regression is RED. Evidence and exact commit/
remote verification live in ignored build/github-checkpoint-2026-12-14 receipts.
Reversal would be a separately reviewed forward commit, never reset cumulative
history, overwrite user files or force-push. No release/deploy approval follows.


## DEV-154 - Propagate the local My AI HTTP request context (2026-12-14)

The actual HTTP handler called the existing Background generation facade, so
request cancellation/deadline could not reach the provider or prevent late saved
answers/counts. Choose the existing GenerateResponseContext(r.Context(),prompt)
API at that single call; do not add workers, a cancellation owner, parser, quota,
provider behavior, privilege, schema or dependency. Existing actual provider/
Body.Close ownership remains synchronous; timeout never means native completion.

Committed regression and RED source bytes match the earlier six-failure/two-
positive evidence. After the exact one-line change, focused normal/race each
repeat3 PASS24context leaf executions; filtered minimum1.25 PASS8; full vet0 and
MCP no-UI graph PASS. Independent review found no blocker; success text, static
error/sentinel JSON and live-parent manual Offline behavior remain compatible.
These are injected handler/provider fixtures, not real browser/model cancellation.

Full affected UI+AI normal/race and existing desktop/live acceptance are BLOCKED
before execution by installed NearMitra PID5540 occupying43880/43889. Ask the
maintainer to close it; never stop it or relax fixtures. Prior full35/JS632 remains
historical. The source fix is implemented, not yet full-acceptance PASS. Record
final current results before clearing that gate. Evidence root
build/p7-http-context-completion owns5existing beforecopies, all1380starting
hashes and reused RED/source freeze; committed regression remains unchanged.
Rollback only owned context-call/document hunks or matching beforecopies; preserve
all committed P6/P7/user work. No migration/global config/commit/push/release.

The consolidated original-full-scope plan in the P7 report separates seven
remaining workstreams into implementation, approval and physical prerequisites.
DEV-153's rejection of all exceptions remains binding. R23 performance FAIL,
legacy identity/Android/WAN/ZIP policy/physical/deployed/SDK-review gates stay open;
P8/public SDK and release preparation remain held.


## DEV-155 - Compare bounded fragmented input without changing production (2026-12-14)

Use installed exact1.25.0 only as a diagnostic comparator, adapting the original
probe's runtime-version guard and preserving all five finite workloads/30s await/
100s test/120s Go-watchdog/retirement assertions. Record actual selected default
stdlib files and hashes; select no experiment/debug override. Five normal/race
cases PASS; largest fragment0.1201852s/1.7353554s with exact bytes/Close1/actual
worker retirement. This compares compiler/runtime/stdlib together, not sole cause
or secure production selection. Original1.27.5 race30s FAIL remains open.

First preflight was stopped before any Go test: deep PowerShell JSON traversed
Get-Content provider metadata. Preserve the first attempt. Fresh retry uses plain
IO strings and45s preflight/180s whole-script guards, preserving original Go/test/
caller limits; both stages PASS. Independent review rehashed189/190selected stdlib
files, unchanged. No production source/tool/default/parser/quota change.

Official metadata/release/source review supports evaluating1.26.12, not claiming
it fixes the failure. M27 records exact ZIP75,203,661bytes/hash,583.72MiB logical
archive+tool ceiling, isolated root, unchanged production/default/module and
acceptance/rollback. New-tool installation approval is PENDING; nothing downloaded.
Production-toolchain selection requires a later reviewed decision after actual
performance/compatibility/security evidence. No P7 waiver or P8/release follows.


## DEV-156 - Analyze exact SDK patch with explicit base identity and gaps (2026-12-14)

Production local replace hides official SDK version from advisory matching. Choose
an analysis-only tracked-source snapshot: remove replace there only, offline vendor
exact cached pins, overlay all234actualSDKfiles and verify52compiledfiles/10SDK
packages against base1.9.1+exact local patch. Never forge production/cache/ldflags
metadata or describe it as an unmodified official release. Source/vendor12,171,403
bytes under128MiB; all source/tool/cache metadata hashes preserved, no installs.

Pinned scanner1.11.0/Go1.27.5 desktop+MCP source patterns return0IDs/errors with
verified baseSDK SBOM and204raw advisory records. Separate actual app loader maps
317tracked source/embed files, but ignored owner-only Firebase Go source is absent
from the sanitized snapshot; its contents are not copied/inspected. Actual app
source scan also returns0IDs/errors, with local SDK path/version unidentified.
These qualified sets do not establish one full production graph/binary clearance.
Retain caller-graph parity, production SDK binary identity, manual custom-patch/
conformance/fuzz and native/legal/deployed review gaps; no security-risk deferral.
Independent hash/loader/scan interpretation review agrees. Rollback stops using
only the owned ignored analysis root; no production/user-data action or cleanup
outside verified ownership. P7 original full scope remains IN_PROGRESS.


## DEV-157 - Evaluate approved isolated Go1.26.12 without production selection (2026-12-14)

Maintainer explicitly approved official pinned setup/tests only. Verify ZIP hash,
all canonical paths/types/expanded bytes, retained BSD license, exact executable
and tool manifest before evaluation;297.342MiB actual archive+tools below583.72MiB
approved budget, sharedcache separate. Original setup assertion incorrectly
expected go env GOENV=off. Preserve false failure; official local cfg/env source
and original process receipts prove inputoff reports empty path. Separate full
rehash/postflight PASS; no repeat download/extraction or invented result.

Guard-adapted identical5stdlib/4SDK normal/race workloads PASS before B1. Fresh
B1 SDK exact16MiB/4KiB PING0.297s normal/1.975s race; oversize.066s/1.182s limit
rejection, actual decoder retirement/Close1, same30s bound/no experiment override.
Currentfull35normal/race, SDK2normal/race, actualMCPchildrace, vet0/source scan
0IDs PASS oncandidate; platform/SDK-version scan limitations retained. Compiler/
runtime/stdlib comparison, not sole cause, capacity/security/deployed clearance.
Go1.27.5originalFAIL staysOPEN. Concrete production command selection proposal in
M27 awaits explicit approval; no current candidate app output/globalPATH/default/
minimum/dependency change. Reversal stops process-local tool commands/rebuilds
samepaths with1.27.5, without data/source rollback or lost failure history.
Evidence build/p7-go126-evaluation; P7 full scope/P8/publicSDK/release holds.

## DEV-158 - Restore approved singleton legacy-batch charging (2026-12-14)

Manual review found one-cancel JSON arrays received standalone control exemption,
contrary to documented approved whole-batch budget. Forward already-parsed bool
through two private SDK production sites; require !batch for exemption. Existing
quotas/parser/publicAPI/protocols/permissions/dependencies unchanged; practical
unbounded memory/queue exploit not established. Two legacyversions x6regressions:
RED4expectedfail/8positive, GREEN36normal/36race, retained worker budget/Wait/zero
cleanup and independent review PASS. Actual SDK suites PASS451top-levels each
normal/race onprimary/candidate, with7platform skips explicitly retained.

Currentfullnormal35 onboth, candidatefullrace35, primaryrelevant3race and separate
actual childrace, vet0/scoped source scans PASS. Existing bounded SDK fuzz10s/two
workers PASS after two retained pre-test harness restrictions (outside main module;
offline metadata from promoting unused graph leaves). Fresh evidence-only SDK
main mod/sum derives actual compiled-test closure/exact app pins and verifies
source/dependency parity; actual manifests/failure evidence/corpus untouched.

Both SAME existingoutputs rebuilt with1.27.5; scoped actualbinary scans0IDs and
CLI/fourMCP/originalSDK1.0/saved/restart/revoke/stop/closed/EOF/ownedcleanup PASS.
LocalSDKsourceversion/binary(devel) gap staysopen; pre-B1BASE+PATCHscan is dated.
Sevenowned beforecopies/all1380starting hashes/selective ownership protect all
other1373paths, including inherited contextserver. Rollback matching3SDK+4doc
hunks only, never reset/cumulative source/userdata. Fixedpaths can rebuild from
chosen source; no extraEXE/commit/push/data/global/Android/hardware action.
P7original fullscope remainsopen; no risk exception or P8/SDK/release authority.

## DEV-159 - Retain rejected compiler selection; require explicit action approval (2026-12-14)

General instruction to finish allseven was initially interpreted as approval for
the already-reviewed1.26.12compiler proposal. Automatic review rejected actual
selection/overwrite because previous approval explicitly covered evaluation only.
Command did NOTexecute. Preserve rejection, no alternate/indirect retry; ask exact
selection/two-fixed-output action. Restore10same-byte notice filenames/index to
actual1.27.5; preserve proposal/a7graph as evaluation/history. Independent safe
work uses already-approved1.27.5; future1.26source analysis is evaluation only.
No global/default/minimum/dependency change or P7risk waiver. The subsequent
1.27.5desktop source-fix integration is independently authorized, not that rejected
candidate action. Explicit compiler question remains pending.

## DEV-160 - Contain archive cleanup and observed source-link failures (2026-12-14)

R15source evidence reproduced cleanup4RED and actualWindows source-link2RED:
retained temp did notfault new admission; observedlink target bytes/header could
enter ZIP before receiver rejection. Fix existing finishData callback after
original ACK/caller classification/before counterrelease; reject observedlinks/
nonregular walk entries before header/open. No quota/parser/permission/data/wire
change. Preserve normal files/order, cancellation/uncertain/confirmed markers and
actual owner/oncecleanup. Restart assertions reuse the same server owner; fresh
process staging reconciliation remains unimplemented with the aggregate policy.
TOCTOU/ancestor/junction scope remains open.

Add seven public JCA corpus/test assets, fixed historical TEST time and actual
validator/pin/lifetime/replacement checks. No private/Android/BC/runtimeclock/key
change. Focused15top+48leaves normal/race each0skips; currentfullGo35/1554top,
affected4race/522top, exactminimum2/146top, vet0/independent/currentfixeddesktop
scans+CLI/fourMCP/oldclient/restart/revoke/EOF PASS. MCPgraph/compiledinputs match
acceptedB1, so its binary unchanged; only same desktop built with1.27.5.

InitialH:packagesFAIL renameAccessDenied retained; initialharnessTEMP topology
differed from establishedC:. FreshC:fullaffected/minimum/race/full modulePASS,
not a H:rootcause fix/waiver. Never add retries/changeACL/disableAV to mask it.
Rollback exact4owned transfer source/tests+7newpublicassets/matchingdoc hunks
only; preserve B1/context/native/P6/userfiles; no user-data migration/reset/push.

## DEV-161 - Map current SDK review and remaining explicit prerequisites (2026-12-14)

Fresh evaluation-only1.26.12 BASE1.9.1+exact234SDK snapshot12,194,140bytes under
128MiB verifies52compiledSDKfiles/10packages and current317public app files with
no importdifferences. Scan0findingIDs/errors/204rawOSV, exactbaseSDKidentity in
analysisSBOM; no production/cache/ldflagsidentity forgery. PrivateFirebaseGo source
excluded/unread; callergraph and actual localSDKversion/(devel) attribution limits
remain explicit. Currentactual1.27.5source/desktop scans0IDs are separate limited
evidence, not complete global/native/legal/deployed security certification.

Browserrequiredtool fails beforeJavaScript with missing sandboxPolicy. Preserve
twoconnectionerrors/troubleshooting; prepare actualcontroller/mock8-case fixture
and syntaxchecks, no browserPASS or externalfallback. Browser/device/tool path
presence is not physical readiness. No server/capture/model/phone activation.

P7_PENDING_APPROVALS.md records exactAidentity/Nearby/WAN authority+legacy
auto-grant cutover, BZIPquotas/oneledger/preflight, CAndroidhold-lift/pinnedBC1.87
threeJAR9.082MiB/strict-v1/API29+isolatedtests with137.083MiBinspectceiling.
Onlyofficialmetadata/HEAD/checksums/license/source reviewed; no JAR downloaded.
Ask concretepolicy and selectedresource questions; no approval inferred from
generalcontinue. Real migration/backend/deviceinstall/activation/release excluded.
Originalfullscope staysOPEN until required work/evidence completes; no P8/SDK.

## DEV-162 — Explicit independent Windows Core scope and controlled compiler

14 December2026. Maintainer explicitly revises P7 to Independent Windows Headless
Resource Core Readiness, approves existingGo1.26.12 controlled app builds/validation,
retainsminimum1.25/globalGo and requires final closure approval. Android/legacy
remoteidentity/WAN/physical/browser/deployed move to integration milestones; ZIP
only after Core isolation. This supersedes earlierfullscope/evaluation-only holds
only as stated; no failed/deferred check PASS and no P8/SDK/restructure/release.
Execution-plan datedaddendum and baseline.json preserve the exact bounded authority.

## DEV-163 — Canonical independent entry and native first-use storage repair

New cmd/nearmitra-core selects SAME ResourceHost/catalog/authority/workspace/fence,
shared runtimeclient/runtimeoptions; desktop private facades/oldtests/main kept.
Graph rejects UI/WAN/transfer/ZIP/private initialization; exhaustive107desktoppaths/
116methods denied under three credential classes. No second daemon/registry/grant
store or dependency. First-use preference factory prepared parent too late; native
RED6 demonstrated block. Same0700preparation now precedes boundedstore; corruption/
pending/readonly/missingprofile retain failclosed/noCWD fallback. Joined cancel+
cleanup is not clean exit; exact cancellation-only rule +RED/GREEN retained.
Sources/commands independently reviewed before final971input/all234SDK freeze.

## DEV-164 — Scoped technical acceptance ready, final P7 closure still pending

Current Go126full37normal/race, Go125full37compatibility, actualMCPchildrace, SDK
normal/race/fuzz, checkptr2, vet/modules/JS632, max16MiB/4KiB performance/decoder
retirement, H: Core native storage and exact SDK/scanner review passed. Actual
source/Core/desktop/MCP scans0IDs; mapped259package/101public+52SDK parityzero gaps.
LocalSDKdevel attribution/wholeRAM/legal/deployed limits explicit, no metadataforge.
Two same fixed outputs rebuilt; one owned temporary Core binary scanned/live-tested
and removed exactly. MixedCLI/fourMCP/oldSDK/saved0extra/restart/revoke/closed/EOF
PASS; all owned children closed. No persistent extraEXE/userdata/backend/hardware.

Historical H: transfer directory failure unproved, not fixed/PASS; Core native
file stores passed and transfer/ZIP are absent, so integrate separately. Failed
grant removal stays failed409/RAMdeny, not durable success; no policy expansion.
Consolidated P7_INDEPENDENT_CORE_ACCEPTANCE.md is READY_FOR_CLOSURE_REVIEW; P7
remains OPEN pending maintainer approval. No autoP8/SDK/release/commit/push.

## DEV-165 — Maintainer keeps P7 open for corrections

14 December 2026. In response to the concrete scoped closure request, the maintainer
selected "Keep P7 open for corrections". No closure is approved. The Independent
Windows Headless Resource Core scope, approved controlled compiler and integration
deferrals are unchanged. Correction details were not supplied; clarification is
requested before dependent edits. Preserve passing tests, retained failures and
source/checkpoints; do not invent defects or mark a new correction complete.
P8/public SDK/GitHub restructuring/release preparation remain held. This is a
documentation-only status update, with no new test/build or implementation claim.

## DEV-166 — Scoped P7 closure approved; repository audit and plan only (2026-12-14)

The maintainer explicitly states "I approve the scoped P7 final closure." This
supersedes DEV-165's correction hold, accepting Independent Windows Headless
Resource Core Readiness on the consolidated report's executed epoch. No source,
test evidence, historical FAIL or integration DEFERRED status is changed. P7 is
SCOPED COMPLETE; this is not release/hardware/integration certification.

Read the complete NearMitra_GitHub_Management.md (v1.0, 10 December, 11,823 bytes)
and review actual structure/manifests/architecture/execution plan/P7 report.
docs/REPOSITORY_RESTRUCTURING_PLAN.md proposes the document's monorepo target,
single existing-ID Go module strategy with package-discovery gates, whole Flutter
project move, staged boundary/CI/doc alignment, validation and selective rollback.
No module/layout decision is implemented merely by writing the plan. Local
GitHub workflows are absent; remote protections/account settings are unverified.

Only audit/planning and continuity edits now authorized; no source moves, branch
changes, commit/push or P8. Maintainer must review/approve the concrete plan and
relevant Git/checkpoint actions, then migration/validation precede a separate P8
decision. No organization transfer, public SDK, release or new dependency/tool.
971 frozen inputs/all234 SDK files and both fixed binaries match P7; prior evidence
receipts remain immutable. Delegated audit attempts failed workspace credits and
are not independent review PASS; root source/path/self-review is the report basis.
Documentation/link/hash/diff verification only; no repeated app build/test.
Evidence/owned beforecopies: build/p7-repository-audit-20261214.

## DEV-167 ? Approved staged monorepo migration and protected P7 checkpoint

14 December2026. Maintainer approves the concrete repository restructuring plan,
local verified P7 checkpoint, incremental implementation and required validation.
Checkpoint1832088/parent0342bbd created from57 reviewed paths; exact staged blobs
verified, no private/generated/unrelated additions. Process-only automation author
used because Git identity unset; no user/global Git config change or push. Branch
chore/monorepo-migration-20261214 preserves the accepted P7 source and receipts.

Move1288 public tracked paths by explicit manifest:164Flutter,1048Go/assets/tools,
76docs; remove16generated Kotlin logs from tracking but retain local files/history.
The Go package DAG is relocated whole, same module ID/minGo1.25/deps/checksums,
all234SDK/25license texts/golden JSON bytes preserved. Native ABI/authority/lifecycle
production bodies unchanged; only3expected test-source paths change after import
reversal/gofmt normalization. Private UI remains apps/windows/internal/ui, imported
only by desktop main. All4Core/client/MCP graphs match prior mapped closures.

Root-relative ignore directives exclude immutable build evidence and legacy local
compatibility/artifact directory, proven with both1.25/1.26 positive/negative controls;
full recursive Go testing remains. Local private9file relocation explicitly approved,
byte-preserved/ignored/untracked; original generated target retained for rollback.
No store migration or permission expansion. Exact currently declared Android build
artifacts resolved for requested validation, with bounded cache/checksum/provenance
records, no version/newSDK/device change. Offline/repositoryguard prep failures kept.

Six secure nonrelease workflows/templates/governance and reproducible runners added;
remote settings/hostedCI NOT RUN. SDK exact-base+patch mapped scan current259packages/
101public+52SDK/2721source fields/zero gaps/zeroIDs; devel/binary/legal limits explicit.
Final full normal/race/minimum/clean-source/live gates and evidence are recorded in
REPOSITORY_MIGRATION_ACCEPTANCE.md; do not infer completion from this progress note.
No P8/public SDK/release/push/destructive Git is authorized by migration approval.

## DEV-168 - Validated repository migration, no automatic P8 transition

14 December 2026. All approved local migration gates pass on the relocated source.
The report, 1288-path inventory, package DAG, clean-source receipts and final hashes
are the reviewable result. Full37/1565 normal/race/minimum, SDK451/race/fuzz, maximum
fragmentation, actual child/checkptr, JS632, Flutter136/nativeGradle11, four scoped
scans and actual authoritative Core/CLI/MCP/oldclient parity passed. Hosted CI is
configured and locally reviewed, NOT RUN remotely. Original failure and deferred
integration records remain; no physical/deployed/legal/global security claim.

The one application module retains its identity/minGo1.25.0/dependencies; the exact
SDK1.0 legacy client is versioned only as a bounded compatibility fixture, not
production or P9 work. Core graph remains independent of UI/excluded integrations.
Private approved local files stay ignored/untracked. Migration remains uncommitted
after protected P7 checkpoint1832088; no remote push/settings or history rewrite.
Reversal requires exact current hash/selected-hunk checks from migration ownership,
coherent manifest/import/asset/script/plugin restoration and affected validation.
Maintainer review and separate P8 approval remain required. See
[REPOSITORY_MIGRATION_ACCEPTANCE.md](REPOSITORY_MIGRATION_ACCEPTANCE.md).

## DEV-169 - README-only future module reservations

14 December 2026. The maintainer explicitly approves reserving missing named
platform/SDK/transport/provider paths with README purpose, responsibility, phase,
dependency boundaries and NOT IMPLEMENTED status. This supersedes the previous
folder-placeholder restriction for documentation only. Four platform ports, three
P9SDKs, four dedicated transports and four providers are reserved; existing code
is not moved/duplicated. No source stub, new module/dependency/build/CI target.

Protocol/extension/example/benchmark target prose specifies no additional literal
child paths; parent maps document those future responsibilities. Do not invent
folder names from every research/backlog category. Android app/native binding/SDK
remain distinct; existing P2P/RFCOMM/media/sensor behavior retains its actual owner.
Future OS/integration phases have no assigned number/date; SDKs remain P9.

Architecture/tree/status documentation updated; original governance/master,
P7/migration evidence/source freezes and staged Git history/index preserved.
Validate only docs/source/package-discovery invariants appropriate to this slice.
Rollback matching owned new documentation and exact document beforecopies from
build/repository-migration-20261214/reserved-structure; stop on later edits.
No commit/push, P8, platform/publicSDK implementation or release authority added.

## DEV-170 - Accepted migration and final local checkpoint; P8 planning only

14 December 2026. Maintainer accepts the reviewed repository migration, README-only
reservations and existing local validation. Authorizes final staged/unstaged audit
and a LOCAL migration checkpoint preserving1832088/allhistory. No push, remote
settings changes, unnecessary regression repeats or additional restructuring.
Review private-config/generated-artifact exclusions and exact project/upstream
licenses, source/SDK/goldens and new NOT IMPLEMENTED README contents before commit.

Only after checkpoint verification, read full architecture/Section17/P8plan,
actual Windows UI and available desktop design references; prepare a comprehensive
parity/component/schema/registry/workspace/window/action/testing plan for approval.
No UI source, Core, dependencies, remote trust, device access or future SDK/platform
implementation is authorized. Existing functional UI remains until replacement
validation. HostedCI and deferred integration limitations remain explicit.
Current checkpoint scope: [REPOSITORY_MIGRATION_CHECKPOINT.md](REPOSITORY_MIGRATION_CHECKPOINT.md).
Exact Git result and audit receipts remain local under final-checkpoint evidence.
Rollback requires exact owned hashes or a separately approved revert; no reset,
stash, prior checkpoint rewrite or user-data migration. No release authority.

## DEV-171 - Verified local migration checkpoint and read-only P8 plan

14 December 2026. Created explicitly approved LOCAL checkpoint d848020, direct
child of1832088, on chore/monorepo-migration-20261214. All1,449 staged blobs match
the reviewed public candidate under declared attributes; limited credential/path
guards and exact license/SDK/native-resource checks pass. Parent/tree/ancestry and
clean postcommit index/worktree verified; remote refs unchanged, no push. Reused
process-only local checkpoint author because identity remained unset; no Git config
change. Prior P7 and migration evidence, failures and integration deferrals preserved.
The initial precommit in-memory aggregate guard stopped before commit; bounded
batch review then retained every file check and passed. No regression rerun.

After checkpoint verification, read complete architecture/Section17/P8 plan,
existing Windows UI and all available desktop references. Recommend the phased
[P8 implementation plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md), with separate
[parity](P8_UI_FEATURE_PARITY.md) and
[design review](../architecture/P8_UI_DESIGN_REVIEW.md). Existing stack/functional
UI and independent Core remain; new presentation schemas, registry, action map,
workspace/panel lifetimes and tests are proposals, not implementation. Layout
budgets/persistence/concurrency are explicit review choices. No new framework,
SDK, model/automation backend, platform support or native-window guarantee.

Only planning Markdown is uncommitted after d848020. No source/reference/build/CI
change, app/browser/device execution or repeated passing tests. Real changed-UI
browser/accessibility validation is a required future P8 gate, not established
by existing VM fixtures or P7 deferral. Hosted CI and remote settings retain
NOT RUN/UNVERIFIED status. Maintainer plan approval is required before P8 code.
Rollback only these owned planning/continuity hunks; preserve committed migration,
source, user data and accepted evidence. No automatic second commit or push.

## DEV-172 - User-authorized GitHub branch publication

14 December 2026. The maintainer requests a GitHub push of the completed Core.
Authorize a reviewed documentation checkpoint and normal push of current branch
chore/monorepo-migration-20261214 to existing origin, preserving d848020/1832088
and all history. Include the prepared P8 review/plan as documentation only; its
implementation remains unapproved. No merge, force push, remote settings, release
or additional restructuring. Earlier no-push limits are superseded for this action.

Verify exact candidate/staged blobs, private/generated exclusions, licenses/source
hashes and clean state; preserve existing accepted validation without rerunning
regressions. Verify pushed branch by independent ls-remote hash readback. Receipts:
build/github-push-20261214. Use configured Git identity or the clearly labeled
existing process-only local checkpoint identity; do not change Git configuration.
HostedCI execution is distinct from source publication, not assumed PASS. All
integration deferrals retain actual status; P8 plan approval remains next.

## DEV-173 - Conditional PR integration and diagnosis of hosted CI failures

14 December 2026. The maintainer conditionally authorizes migration -> develop
and develop -> main PR merge commits, preserving all history, then a pushed
feature/p8-dynamic-ui branch from verified updated develop. Required hosted checks
must pass on the applicable candidates; failed checks, conflicts or unavailable
permissions stop dependent operations. No force push, branch deletion, bypass,
remote configuration, release or P8 implementation is authorized.

The authenticated remote audit found both portable Core lanes PASS and six failed
jobs at137d270. No merge was attempted. The subsequent continuation requests
authorize targeted CI preparation and failure-reporting corrections, preserving
the original failed runs. Exact required NDK/compiler/module pins remain; missing
runner tools/cache are provisioned explicitly in disposable CI only. Never change
application dependencies, skip tests, hide findings or enable downloads inside
the controlled offline analysis to make these gates green.

The initial archive directory case-alias, missing Android NDK and hidden full-Go/
SDK subprocess logs are investigated in build/github-merge-audit-20261214.
Existing successful local regression suites are retained; verify changed tooling
with focused controls and actual hosted results. Remote security features are
recorded as disabled, not silently enabled or treated as proof of clearance.
Preserve1832088/d848020, private/generated exclusions/licenses, independent Core,
functional UI and every integration deferral. Rollback uses reviewed owned hunks
or a normal revert, never history rewrite. P8 remains plan-only.

## DEV-174 - Resume CI diagnosis from the preserved pause checkpoint

15 December 2026. The maintainer explicitly resumes the14December pause.
Retain1739ba7 and all ancestor history, inherited uncommitted ACL tests/harness
and saved status. Diagnose and complete the remaining CI corrections; do not
publish incomplete fixes, bypass checks, merge with failing validation or begin
P8. The earlier conditional PR integration sequence remains subject to its gates.

Fresh remote hashes are unchanged; final1739ba7 hosted results are3PASS/5FAIL.
Android's native Gradle task succeeded but the post-test PowerShell XML name
property selected the JUnit attribute instead of the document tag. Correct the
checker without changing native tests, count/error/skip requirements or pins.
IPC ACL semantics already passed focused normal/race/minimum; retain those runs.
Verify the generated temp-path hypothesis and native inherited-access differences
with isolated fixtures before selecting further changes. Preserve every previous
failed attempt and all successful local acceptance. No global tool/configuration,
private settings, deferred integration, public SDK, release or UI authority change.
Evidence: build/github-ci-resume-20261215. The missing prior pause-state.json is
explicitly qualified in status; the resumed baseline records actual current bytes.

The extended native probe reproduced two comparison errors without permission
drift: nonrequested owner/group fields in a DACL-only returned descriptor, and
INHERITED_ACE clearing after the same held old file loses its final backup name.
Correct test comparisons to the requested DACL policy while adding explicit
identity-checked owner/group/defaulted comparisons. Preserve every ordered ACE
byte and documented DACL control/revision for named/linked files; only permit
the observed asymmetric ID-clearing transition on the verified zero-link handle.
Negative controls reject newly added ID, other flags/rights/SIDs/entries/order/
protection/principal changes. Existing bytes, native identity, sharing, recovery
and production permissions remain unchanged. Whole config package PASS93top on
normal/race Go1.26.12 and exact minimum1.25.0; hosted confirmation remains gated.
Original diagnostic-only receipts are historical steps, not the final patch.

## DEV-175 - New hosted ACL duplication is a blocking preservation defect

15 December 2026. Published16ae8cc preserves all history and contains only reviewed
test/tooling/docs corrections. Hosted4PASS/4FAIL: Core2/security/Android pass;
protocol reaches SDK tests and needs existing pinned test sources prefetched,
while Windows3 reveal a named-file DACL changing3 inherited ACEs into6 entries.
Retain this failure and the strict added-entry/inheritance assertions. It is not
the earlier incidental descriptor or unlinked-handle bookkeeping difference,
nor the deferred H: transfer publication incident. Do not weaken policy/tests,
accept persistent explicit-grant copies or promote branches to pass the gate.

Prepare the exact SDK-test cache before the offline phase without manifest/pin
changes; isolated loader RED/GREEN on both compilers establishes that correction.
Investigate legacy native descriptor/stage/replacement behavior with owned local
fixtures before choosing any production correction. Required behavior remains
preserving the existing DACL/owner/identity/byte/recovery boundary before payload
and publication, without broader transient grants or new privileges. Current
production source is unchanged; no new permission policy is approved by this
finding. All conditional merges/P8/release gates stay held until validated.

The local matrix could not reproduce the privileged hosted owner:24 completed
cases kept exact ACLs;12 Administrators-owner preparations were rejected before
staging, without privilege enablement. No production flag/descriptor change is
justified by that local result. Add a complete test-only stage-boundary regression
covering natural/forced-legacy fixtures and independent descriptor variants,
strictly checking empty-stage policy before payload and after replacement. Publish
only the reviewed diagnostic/reporting and completed cache preparation; keep the
demonstrated native defect OPEN until actual hosted evidence supports a validated
preservation correction. Never infer clearance from a different-token local PASS.

## DEV-176 - Stop conditional integration at the confirmed native replacement failure

15 December 2026.8242c24 normally published the complete pinned-SDK test-cache
preparation and reviewed strict stage-boundary diagnostics, preserving all history.
Final hosted result is5PASS/3FAIL, all8 completed with none missing: portable
Core2/security/protocol-MCP/Android-Flutter PASS; three Windows lanes still FAIL. On the natural
parent fixture every variant passes exact empty-stage policy before payload, then
ReplaceFileW yields6 entries from3. All forced-legacy variants pass. Descriptor
cloning is therefore not a proven correction; the privileged natural-parent
condition and replacement inheritance need a reviewed preservation proposal.

Apply the maintainer's explicit failed-check stop: no PR/merge or P8 branch/code,
no further speculative native implementation or incomplete-fix push. Keep the
failure/assertions/evidence, unchanged production code and completed preparation
fixes. Status/risk record exact next steps; closeout notes remain local/uncommitted.
Resume implementation only from a complete reviewed proposal and faithful failing
context, retaining policy/owner/identity/byte/creation-metadata/recovery constraints.
No blanket deduplication, merge-error suppression, privileges or release authority.

## DEV-177 - Correct native replacement through the completed owned stage

15 December 2026. The maintainer explicitly requests a proper fix for the supported
Core native permission failure. This supersedes DEV-176's implementation stop for
diagnosis/correction and reviewed normal candidate publication only; all failed
integration gates, history and P8 restrictions remain.

Choose temporary protection of the completed unpublished stage immediately before
ordinary ReplaceFileW(flags0). A private same-object guard verifies metadata,
principals and ordered ACEs, accepting only temporary protection/inherited-marker
bookkeeping. The original target/parent and prepayload stage/marker/create paths
are untouched. Original target DACL/protection/inherited markers, creation metadata
and backup rules remain exact final requirements. Unknown failure retains the
existing pending barrier, with no automatic stage restore/retry or ACL repair.

The first new sharing tests caught security-only handles bypassing payload share
checks; GENERIC_READ|WRITE_DAC now matches ReplaceFile's existing access needs.
Complete config98 normal/race/minimum plus strict config+DPAPI103/vet0 pass after
the correction. All failure receipts retained; no credential/privilege/dependency
policy change. Independent review found no demonstrated blocker. A48-case local
matrix proves compatibility, not the unreproduced hosted failure's repair.

Publish the complete candidate for actual hosted confirmation; do not declare the
finding fixed or integrate before all required checks pass. Evidence/proposal and
scoped rollback ownership: build/native-acl-fix-20261215. Roll back only the added
native call/helper/tests and owned continuity hunks as a unit, preserving all prior
changes and immutable receipts. No source restructuring, P8 or release authority.

## DEV-178 - Reject protection; validate exact stored stage inheritance instead

15 December 2026. Hosted689ee46 normal/minimum/race fail the original natural-parent
ACL assertions; temporary protection does not repair replacement. A new9-case
owned probe reproduces its ordinary-save regression: Windows canonicalizes6
mixed explicit/inherited entries into3 under protection. The guard correctly
refuses that change. Retain the failed commit/evidence; withdraw that approach.

Use only DACL_SECURITY_INFORMATION to establish current inheritance bookkeeping
on the completed owned stage. Require actual stored AI plus literally unchanged
ACE bytes/order/count/markers, protection/defaults, principals and metadata. Skip
already protected/current-model stages. No inherited-marker-clearing exception
or duplicate normalization remains in the stage guard. New native6-entry and
null/empty controls cover the reproduced regression. Original target/parent and
flags0 ReplaceFileW/metadata/backup/recovery behavior remain untouched.

Independent safety review is qualified PASS; complete local config98 normal/race/
exact-minimum pass on this revised source, with strict native validation recorded
separately. These establish safe local behavior, not hosted repair. Publish only
the complete reviewed candidate for actual hosted proof. Preserve all failed
checks and stop dependent integrations until all required validation passes.
Evidence and scoped ownership: build/native-acl-fix-20261215/v2, duplicate-probe,
local/strict source-hash receipts. No permission policy waiver or P8 authority.

## DEV-179 - Isolate original-target inheritance before another native correction

15 December 2026. Hosted cfa823a disproves stage-only stored AI as a repair:
before/after stage controls are0x8004/0x8404 but publication still changes3 entries
into6. The protection and stored-stage candidates remain failed evidence; the
additional protection regression is removed. Do not claim either as fixed.

Run a diagnosis-only matrix of six fresh ordinary files in one unchanged parent,
using raw flags0 replacement: untouched, stage DACL, stage explicitly unprotected,
target DACL, both, target copied AI descriptor. All target mutations are TEST-ONLY;
require unchanged policy/principals/metadata before replacement. Record final
literal ACL drift while retaining mandatory bytes/identity/creation/backup guards
and every existing strict application publication assertion. Bounded exact-test
reporting must retain matrix outcomes without converting any command failure.

The local matrix runs normal/minimum/strict successfully but does not reproduce
hosted failure. Publish this complete diagnostic for actual mechanism evidence,
not an unproved production target rewrite. Target normalization would require
separate review of target WRITE_DAC, held readers, future inheritance and known
uncommitted1175/1176 recovery semantics. No dedup/permission waiver, additional
privilege, replacement-API switch, P8 or integration authority follows from this
diagnostic. Evidence/ownership: build/native-acl-fix-20261215/mechanism.

## DEV-180 - Preserve the captured legacy target descriptor before ordinary replacement

15 December 2026. Hosted same-parent normal/minimum/race mechanisms demonstrate
that original-target legacy refresh retains stored control0x8004 and every3 ACEs,
with exact final target/backup policy, principals, bytes, identity and creation
metadata. Stage-only changes fail. Choose only that demonstrated compatibility
route for legacy AI-clear targets containing inherited ACEs; protected/modern/
wholly explicit targets receive no write-DAC request. The copied AI request is
part of the proven input; actual stored AI must remain exactly unchanged.

Retain an opened data-read owner, verify a second DAC handle describes the same
object/policy, verify path identity around the DACL-only legacy setter, then demand
all captured controls/principals/ordered ACE bytes and stable metadata unchanged.
Close every handle before unchanged ReplaceFileW(flags0). Never restore over
unexpected policy drift. Map any preparation/verification/close error to static
recovery uncertainty so it cannot masquerade as native1175/1176. Existing native
success/known-uncommitted/unknown classification and journal ownership remain.

[SetFileSecurityW](https://learn.microsoft.com/en-us/windows/win32/api/securitybaseapi/nf-securitybaseapi-setfilesecurityw)
is documented but obsolete; its narrow legacy use has an explicit compatibility
rationale because the modern API changes visible inheritance state. Legacy-target
WRITE_DAC is required; deny without privilege/owner changes when unavailable.
This is not security CAS against uncooperating directory/ACL changes or a promise
of unchanged audit/security-change timestamps. Owner/group/DACL and controls are
captured; SACL contents/security labels are not queried or directly modified.

Complete local config107 normal/race/minimum and strict112/vet0, owned H: subset9
and final independent review PASS. New8 native groups cover literal AI preservation,
denial/skip, held readers, backup/metadata and recovery. Codes1175/1176 are injected
after actual verified refresh, accurately labeled. Future parent-entry removal
matches an untouched reference; actual AccessCheck/backup future propagation not
run. Old stage-only functions move verbatim into test-only experiments. All earlier
failures/history/source/private exclusions/licenses and integration deferrals stay.
Actual correction still requires all8 hosted PASS before integration. No P8,
release, dependency/minimum/tool-pin change or permission-policy waiver.

## DEV-181 - Accept exact source/PR validation; stop on the new merged-develop failure

15 December 2026. Actual native correction2681488 passes all eight required hosted
checks, and PR14 independently passes its eight PR checks. The authorized merge
creates develop75fe397 with parents0342bbd/2681488 and exactly the validated tree;
1832088/d848020 and all history are retained. No main-specific history is removed.

The required postmerge validation then fails its full Windows race command in
core/resource, package0.215s/exit1. All eight original strict ACL variants pass
in the same execution. The unchanged tree and prior PASS do not override this
new FAIL. Exact failing test, assertion/panic/race warning and cause remain
unknown: the reporter's exact (Package, Test) filter can hide named output on a
package-only failure, and this completed run has no uploaded evidence artifact.
No flake classification or automatic rerun is justified by the available record.

Apply the maintainer's explicit stop/report rule: no main PR/merge, feature
creation, additional push or P8 implementation. Preserve the completed merge and
failed receipts; no reset/revert/history rewrite is inferred. Save local notes
and narrow Android runner-document clarification without staging/committing them.
On continuation, first review bounded package-failure reporting with structured
events/synthetic controls, then capture the actual failed diagnostic before
choosing an underlying fix. Only genuinely corrected, fully validated subsequent
PR/postmerge results can resume integration. Remote settings remain unchanged.
Evidence: target-refresh merge-pr-14/stop-state/hosted49499631370 and the empty
develop-failed-artifacts listing. All earlier failed and deferred states remain.

## DEV-182 - Synchronize the demonstrated fixture read and preserve package failure context

15 December 2026. The maintainer explicitly requests diagnosing/fixing the sole
merged-develop race failure. Bounded20-repeat local reproduction on unchanged
resource source captures a real race: refreshLocked writes selected under mu,
while the late-phone/reselection test reads selected/epoch without mu despite
the independent local provider still being able to complete. The original hosted
stack was not retained; do not invent it or claim a different production fault.

Keep the existing production owner and all assertions. Capture the same nil-safe
route/session/originalEpoch+2 condition under mu, unlock before t.Fatal, and leave
the pending provider/drain/history/late-result behavior intact. No production Go
change, sleep, suppression, retry, skipped assertion or changed timeout is needed.

Repair CI projection separately: retain structured bounded failure metadata and
all failed-package output, reassemble fragmented named-test text, retain recent
panic/race context outside the log tail and bound escaped JSON bytes/field counts.
Recent run events are diagnostics, not active-owner authority. Original command
exit and failure/race require gates remain unchanged. Actual race replay remains
exit1 while now exposing the warning, test name and both source locations.

Whole-package race20 PASS2,060/35.864s/zero warnings, normal/minimum103 each,
vet0/gofmt and12 runner controls PASS; independent reviews find no demonstrated
blocker. Opt-in workload measurements remain skipped. Preserve original race,
reporter RED/flood RED and external-cache setup failure; use only owned process-
local cache for corrected preparation, never alter global configuration or ACLs.
Publish this complete narrow candidate normally for actual hosted validation,
then require corrective PR and merged-develop checks before main/feature work.
No P8 implementation, tool/dependency upgrade, remote settings or release.
Evidence/scoped rollback: build/core-race-fix-20261215; restore only owned test,
runner and continuity hunks together, preserving all accepted native/Core history.

## DEV-183 - Preserve the demonstrated fixture correction; stop on newly exposed gates

15 December 2026. Publish reviewed test/reporter correction8523cff normally after
actual local race RED, fixed20-repeat GREEN, affected normal/minimum/vet/gofmt and
12 reporting controls/independent reviews. Retain its six-path checkpoint and
exact remote readback. The current full hosted result then fails minimum native
bootstrap Close (120s) and race Nearby active-cancellation error identity. Neither
is the previously captured resource read/write race; neither is established as
a new data race, metadata leak, OS permission cause or harmless flake.

The corrected reporter preserves exact test names, panic stack and assertion,
without changing exit codes, so report these gates honestly. Stop integration:
no corrective PR, merge, new push, feature branch or P8 implementation. Save local
continuity notes; preserve mainf3bacc5/develop75fe397 and all history. Do not revert
the justified fixture mutex or suppress either newly observed failure merely to
obtain green. No timeout, tool pin, dependency, trust/wire/permission policy change.

On continuation, first capture actual native Accept/Close transitions/error/errno
through the existing test-only listener injection and reproduce cancellation error
mapping with controlled transport gates. Bounded shutdown uncertainty must remain
pending/failure until actual native completion. Choose only the correction proved
necessary, then require complete relevant validation and all eight hosted source,
PR and merged-develop gates. Evidence: build/core-race-fix-20261215/hosted and the
independent native stack review. Existing source/SDK/security/deferred limits stay.

## DEV-184 - Retire native acceptance before Close; preserve actual cancellation during setup

15 December 2026. Maintainer explicitly continues both corrections. Native proxy
RED captures errno995 after Close entry, acceptDone true, rawClose pending and
listenerRoutine back at outer select. Pinned go-winio0.6.2 consumes a one-shot
close signal inside connect but does not classify every cancellation result as
listener termination. [Upstream source](https://github.com/microsoft/go-winio/blob/v0.6.2/pipe.go)
and [Windows cancellation semantics](https://learn.microsoft.com/en-us/windows/win32/fileio/cancelioex-func)
support the observed boundary; no library/tool upgrade or cache patch is selected.

Use one private native-ingress coordinator at the existing snapshot listener.
Serialize Accept, latch stopping before later native admission, and wake a pending
Accept with one retained same-path/current-user verified connection. Hold it until
actual Accept and rejected-server cleanup return, join its own cleanup, then call
raw Close once without a concurrent Connect. Stop cannot dispatch a snapshot.
Failed wake must stay honestly pending until independent actual return, never
trigger unsafe fallback Close, a retry or successful timeout. Error/owner checks
retain static completed faults. Existing root/IPC lifetimes, two-second budgets,
ACL/remote rejection, buffers, public contracts and pinned dependencies stay.

A test first caught overbroad suppression of a real wake failure after an Accept
completed; only cancellation of an unneeded dial may be ignored. Owner errors on
returned connections and other real failures always fault. Retain that RED.
Deterministic lifecycle tests plus final384-owner native cycles per compiler/mode
prove actual retirement and unchanged response/callback counts in executed scope.

For Nearby metadata, cancellation can Close the carrier before SetDeadline. Check
ctx.Err only on that setup failure, preserving caller cancellation/deadline and all
live setup-error classifications. Deterministic RED/positive controls prove zero
IO and one actual Close; original actual-client/fallback tests remain intact.

Final affected normal29+28 separately, minimum57/race57/zero warnings, vet0/gofmt
and independent review PASS. Native1920-loop compatibility evidence is separate
from final suites; no capacity claim. Sandboxed DPAPI preparation failed, then
same-source actual-user/synthetic-profile checks passed, with no global/ACL/data
change. Preserve all source/history/licenses/SDK pins and raw failures. Publish
the complete narrow candidate; actual hosted source/PR/postmerge gates remain
required before main/feature. No P8 implementation, release or remote settings.
Evidence/scoped rollback: build/ci-two-gates-fix-20261215; reverse only the ingress
helper/factory/new tests, three-line client check and owned continuity hunks.

## DEV-185 - Explicit private nil rejection avoids a Windows hardware exception

15 December 2026. Hosted candidate07618c8 fails normal AND race at the same
intentional nil-certificate test; the exception handler runs below its goroutine
stack and traceback printing subsequently faults. The installed approved runtime
contains the exact guard; [official Go issue81238](https://github.com/golang/go/issues/81238)
documents this failure class. This runner's CPU and lack of prior corruption are
not proved. Local unchanged count2000 PASS does not reproduce or erase hosted FAIL.

Choose a nil check and ordinary static panic in the existing private fingerprint
wrapper before dereference. Preserve nil->panic/no fingerprint and valid/empty
SPKI hashing, TLS/pin/key/identity/grant behavior. Its invalid-call panic type/value
had no caller contract; it now becomes a fixed string. Keep the original test's
panic assertion and additionally require the explicit path. Old runtime.errorString
fails deterministic RED; all five identity contracts count200 then pass1,000top.
Do not pad test stacks, skip/retry, suppress fatal guards, patch runtime/compiler
or change dependencies to make the check green. This is a narrow avoidance of the
demonstrated deliberate fault, not a general upstream-runtime repair or clearance.

Full affected extension/identity normal215/23.461s, minimum215/28.985s and
race215/48.550s/zero warnings, vet0/gofmt and independent/cumulative reviews PASS.
Publish the complete five-path correction normally, retain failed076 and all prior
receipts, then require all eight actual source, PR and postmerge checks before
main/feature. Keep current develop/main/history, private configs/licenses/SDK pins
and all P7 integration deferrals. No P8 implementation or remote setting change.
Evidence/scoped rollback: build/ci-nil-certificate-fix-20261215; reverse only the
two owned source/test hunks and matching continuity additions after hash checks.

## DEV-186 - Signal HTTP overflow through the existing net/http response owner

15 December 2026. Hosted6004d04 is seven PASS/one minimum-Go FAIL: unchanged
oversized chunked UI fixture gets connection reset before reading413. Actual
local unchanged count200 reproduces it. Pinned net/http body.Close can time out
without earlyClose, allowing immediate close/unread framing to reset the response;
the previous LimitReader did not signal requestBodyLimitHit.

Use eager ReadAll(http.MaxBytesReader(w,r.Body,limit)) before dispatch. Its typed
MaxBytesError retains static413/Connection:close and tells the same response owner
to use its existing graceful-close path. Keep authorization/binding, whole-body
preflight/valid-prefix rejection, exact1MiB/1KiB/4KiB limits and maximum limit+1
underlying read, bulk exemptions, deadline/error projection and original Close.
No replacement listener/owner, custom sleep/retry, cap/deadline/tool change or
universal TCP-delivery claim. [Standard API](https://pkg.go.dev/net/http#MaxBytesReader)
and the actual pinned server.go/request.go define this integration.

Do not weaken the failing fixture: keep original payload AND CRLF, open socket,
missing final chunk, three-second bound and413/close/no-dispatch assertions.
Minimum count100 PASS54.405s; normal/minimum/race ingress+Core host+UI363 each,
zero race warnings, vet0/gofmt and independent composition/lifecycle review PASS.
Original ResponseWriter reaches net/http in both current compositions. Preserve all prior
failures and require all eight actual source/PR/postmerge checks before promotion.
No P8 implementation, private/generated publication, remote settings or release.
Evidence/beforecopies/scoped rollback: build/ci-ingress-close-fix-20261215.

## DEV-187 - Complete authorized history-preserving integration; hold P8 implementation

15 December 2026. After eight exact-source and eight PR15 checks PASS, merge the
migration correction into develop 38bb319 with parents 75fe397/f055d4b. After its
eight actual postmerge checks PASS, create PR16; after all eight PR16 checks PASS,
merge into main 2972970 with parents f3bacc5/38bb319. Actual main's eight checks also
PASS. Both actual trees equal validated 56bec526c987ea6091e4ae9d86d3255010b75e6c;
1832088/d848020, all previous history and branches remain. No squash/rebase/force,
admin bypass, branch deletion, remote setting or release operation.

Create/push feature/p8-dynamic-ui from exact verified develop 38bb319, then record
this final documentation-only continuity checkpoint with unchanged production/
test/dependency/SDK/license/workflow hashes. Feature's docs tip differs from its
recorded branchpoint; final SHA/readback is in final-remote-verification.json.
Its push has hostedCI NOT RUN under unchanged filters. Check documents and source
preservation rather than repeat successful regressions for documentation only.

P8 implementation remains NOT STARTED pending plan approval. Core and existing
functional UI stay preserved; all deferred integrations and historical failures
retain their status. Remote protections/security services retain their actual
unchanged settings; manually require every project gate, never count disabled
services as PASS. Evidence/scoped rollback: build/ci-ingress-close-fix-20261215,
final-docs owned beforecopies/hashes; reverse only these continuity additions.
