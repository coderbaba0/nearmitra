# M22h — Authenticated Nearby profile and compatibility boundary

2026-12-06. **Source inventory/design complete; maintainer approved the limited direction explicitly.** Approval response: “हाँ, इसी सीमित दिशा में आगे बढ़ो” for the separate default-off TLS channel, both verified device keys, a separate identity/permission namespace and no automatic legacy ID/IP grant transfer. This is an internal maintenance proposal, not an implemented/final public protocol. P2 and P7 remain incomplete. No production source, listener, permission store, Android code or MCP schema changes belong to H itself; subsequent implementation is tracked separately. Existing adapter v1 and legacy Nearby stay operational under their actual guarantees.

## Evidence from this checkout

| Path | What the active implementation establishes | What it does not establish |
| --- | --- | --- |
| `internal/network/presence.go`, exchangePeerHello, probeNearbyPeer, confirmTransferPeer | A bounded plain TCP hello matches selected claimed IDs, route and discovery generation. This can detect some accidental address replacement and stale routes | Cryptographic peer identity, an authorized resource principal, or binding of a subsequent payload connection |
| `internal/transfer/client.go`, SendTextMessage, confirmMessageRecipient, sendJSONHeaderOnly | Explicit metadata callers preflight the recipient before creating the payload connection; M22c correlates nonempty message IDs in ACKs | Authentication of either socket; metadata-less callers still bypass preflight. Empty-ID legacy ACKs remain uncorrelated |
| `internal/transfer/server.go`, handleConnection | Bounded ingress registers header claims and dispatches legacy messages. Caller-provided IDs and remote IP remain claims/locations | Key possession or a trusted persistent device identity |
| `lib/services/nearby_service.dart`, plain Socket.connect/ServerSocket.bind paths | Existing Android TCP protocol, discovery, files and signaling | A negotiated TLS resource channel. Do not replace these sockets as part of Windows-only extraction |
| `internal/ui/incoming_media.go`, offer/action/remote/revoke | Go-owned one-use consent for the exact live claim, scope, offer and session; no UI fails closed | Cryptographic authentication of the remote claims, or a persistent authenticated grant |
| `internal/extensions/external_protocol.go`, externalCall | Its own completed TLS1.3 request verifies the approved server SPKI and certificate dates, refuses redirects, bounds replies and checks the derived expected adapter instance. ExternalManager separately validates reply operation, manifest and observation scope | An independently authenticated requesting Windows client. A saved pin or successful hash calculation alone proves no current connection |
| `internal/extensions/external_server.go`, TLSConfig/ServeHTTP | A server certificate plus a bearer grant scoped to its selected read-only operation; one grant slot | Mutual certificate authentication, grant expiry or independent client identity. TLSConfig requests no client certificate |
| `internal/extensions/adapter_transport.go`, accept | M22g binds the trusted port result to the same attempt, endpoint, pin, operation, action and instance | A signed payload, a consumed one-use permission, malicious in-process code attestation or a Nearby principal |
| `internal/audioipc/pipe_windows.go`, pipeSecurity/readJSONAt/verifyOwner | Windows user/SID access control and verified pipe ownership for local snapshots | Application attestation or authority to grant a remote device access |

M22a/b/c/e/f/g tests are executed evidence for those existing boundaries. They do not certify a new channel. Original audit/ADRs are preserved. No deployed build or physical connection was used to establish the proposal.

## Proposed first profile

Use an **opt-in, initially read-only authenticated Nearby resource channel**. Keep it separate from legacy chat/file/signaling semantics. Start with a bounded Go fixture using ephemeral identities and one harmless metadata operation; shipping listeners, persistent identities and Android adoption are later gated steps.

Proposed channel authentication is standard TLS1.3 with both endpoints proving possession of explicitly approved keys. A server-only pinned TLS connection with a bearer token continues to mean adapter-v1 authorization, not mutual Nearby authentication. Neither endpoint derives trust from display names, IPs, advertised fingerprints or matching legacy IDs. Key algorithm/platform support needs a conformance decision; do not assume the adapter's Ed25519 certificate/private-key storage is portable to the installed Android environment.

The TLS standard provides CertificateVerify/Finished handshake mechanisms and distinguishes client authentication from server authentication. Application pairing and permission are additional decisions, not consequences of encryption. Do not permit resource requests as replayable early data. See [RFC8446, sections4.4 and8](https://www.rfc-editor.org/rfc/rfc8446.html).

Keep these namespaces distinct in the eventual implementation:

- Legacy Nearby claim plus discovery generation and observed route: unverified compatibility identity only.
- Authenticated Nearby key: identity derived from completed approved-channel evidence within the new profile, never a string constructor from discovery data.
- Adapter-v1 instance/key and operation-scoped bearer grant: existing owner/protocol only; no automatic import as a Nearby device grant.
- Current Windows user: local IPC authority with the existing same-user limitations.

The exact serialized namespace/profile identifiers remain undecided. Do not publish an illustrative identifier as a supported wire contract.

## Session, request and permission requirements

After the completed approved handshake, negotiate a supported profile/version on that same authenticated connection. Unsupported versions, missing peer proof, stale/revoked trust, malformed control frames, cancellation and deadline expiry yield zero resource dispatch. Negotiation failure never retries the requested sensitive operation on plain TCP or WAN.

One owner must bind the channel identity, selected resource, operation, request ID, permission scope and current revoke generation. A route locates a peer; it is not a grant key. A new route needs a newly verified channel. A replaced key at the same address/name is a different identity and must not inherit history or access. Do not move legacy history or permissions automatically.

Authentication alone grants no operation. Preserve explicit approval-required/deny behavior, exact one-shot consumption and session cleanup at their current owners until ownership is deliberately migrated. Local revoke/disable invalidates pending work immediately; late replies from prior generation cannot restore permission, freshness or session state. Separate last successful observation from the latest failed attempt.

The first bounded prototype should avoid a separate bulk plane. Any later media/data channel must be tied to its admitted session; the existing hello-before-a-second-socket pattern is insufficient. No camera/audio activation, raw media, model inference or hardware control is needed to validate the profile.

## Compatibility matrix

| Existing path | During proposal/prototype | When authenticated resource mode is selected later |
| --- | --- | --- |
| Android/Windows legacy discovery, manual IP, TCP chat and files | Unchanged and explicitly unverified | Continue as legacy; never used as auth fallback for new sensitive operations |
| Existing explicitly approved WebRTC workflows | R02 safeguards unchanged | Migration needs matching Android support and separate consent/channel evidence |
| External temperature/Job adapters | Existing v1 TLS/pair/read/revoke unchanged | Stay in adapter namespace; no grant promotion |
| Existing My AI / Nearby AI permissions | Exact legacy policy preserved | Existing ID/IP rules confer no new authenticated grant |
| Four MCP tools, saved Workspace and Agent reads | Exact contracts; no additional network calls | Remain read-only clients of the authoritative local owner |
| WAN | Existing chat/file scope | No resource export or auth fallback |
| Old/unsupported clients | Keep supported legacy features | New authenticated resource operation unavailable; no silent downgrade |

Android's documented Keystore supports non-exportable keys with device-dependent backing; this is a future provisioning option, not proof that this Flutter app already integrates it. Certificate validation and rotation must be explicit. See [Android Keystore](https://developer.android.com/privacy-and-security/keystore) and [network security guidance](https://developer.android.com/privacy-and-security/security-ssl). No Android source change, platform permission, dependency or hardware claim follows from this research.

## Concrete decisions before production implementation

Recommended migration shape: a separate **default-off authenticated resource endpoint**, leaving legacy transfer port43889 untouched. It adds an explicit listener/exposure and needs approval before shipping. Binding/interface, port allocation, opt-in lifetime, application framing/version, admission limits and shutdown must be selected together and tested. Do not opportunistically sniff TLS on the current transfer socket or add a downgrade-prone STARTTLS exchange without a reviewed alternative design.

| Decision | Recommendation | Why not implement it implicitly |
| --- | --- | --- |
| Channel deployment | Separate opt-in resource endpoint; initially fixture only | Changes wire/listener and exposure; must preserve installed Android and old clients |
| Pairing/provisioning | Explicit out-of-band key comparison/approval; never automatic discovery trust | UI, key storage, recovery and platform roles require a concrete approved design; no custom cryptography |
| Persistent identity/grants | New versioned namespace and OS-backed secrets, no legacy grant promotion | Durable permission semantics and real migration require specific approval; P3 storage still pending |
| Rotation/recovery | Old key must not silently authorize replacement; define revoke/re-pair and unavailable state | Backup loss, corruption, expiry and owner changes must not regenerate trusted identity automatically |
| Android compatibility | Capability/OS support checked before opt-in; old behavior preserved | Keystore/TLS role support is not established by Windows tests; no unsupported-platform promise |

The maintainer has accepted this limited direction; do not ask for the same approval again. Remaining choices must fit it and the §4 execution boundaries; dependencies, real-user migration, physical trials or incompatible changes are not authorized automatically. H does not amend original accepted ADR documents or select final public SDK contracts. Implementation proceeds in separate bounded slices, preserving current traffic and old grants.

## Next executable acceptance and rollback

At the H/J checkpoint, the safe first step was test-only feasibility using the installed Go standard library and temporary test identities. M22j provides that narrow memory-only TLS evidence; it does not establish a production protocol. Subsequent M22m implements and tests only the approved default-off constant-metadata channel, and M22n proves literal same-address replacement/restart. See their separate reports for actual source integration, exact proof/limits and rollback. Standard-library feasibility and existing adapter tests alone were not substituted for those checks. Eventual resource-channel cases still require scoped permission generation, provider/session binding and Windows/Android compatibility before routing existing resource workflows; physical/deployed interoperability remains NOT RUN. Preserve existing packet/MCP golden fixtures; M/N do not close legacy identity or resource authorization risks.

Only after that evidence should a narrowly scoped production owner/provider consume the proven result, with an explicit opt-in endpoint and no automatic permission transfer. Require Windows/Android compatibility fixtures before routing existing resource workflows through it. Physical LAN, Direct P2P and Android positives remain separate tests requiring hardware approval.

Rollback H alone: remove this internal proposal and its DEV/status/risk references after verifying ownership. No runtime data or source rollback is required. A later prototype/runtime must have its own isolated rollback; never restore an insecure transport automatically after an authenticated request fails. P2 completion is not claimed.
