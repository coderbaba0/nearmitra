# Milestone 20.2 — Windows incoming camera/microphone authorization (R02)

Date: 2026-12-06. Status: implementation and automated regression checks complete; awaiting maintainer review. No commit or push.

## Scope and preserved baseline

Only the accepted R02 containment slice is implemented. Master Architecture v3.0, the architecture audit, ADR-M20-000 through ADR-M20-008, and the M20.1 implementation report informed this patch. No Resource Kernel extraction, broad authentication rewrite, new dashboard, public SDK, dependency, permission, settings migration, MCP contract or external-adapter change is included.

Git baseline: branch `develop`, HEAD `c2f026bf9148683ca50de7c4137145319ccef250`. The checkout was already dirty with accepted M20.1 work and untracked maintainer documents. Nothing was reset, stashed, staged or committed. The existing Android `lib/services/streaming_service.dart` edit and `test/streaming_range_security_test.dart` are preserved byte-for-byte. SHA-256 checks also confirmed preservation of the Master Architecture, audit, ADRs, both existing Codex-start documents and M20.1 report. The separately appearing `NearMitra_Autonomous_Execution_Plan_v1.md` is unrelated maintainer work and was not edited or incorporated into this implementation.

No desktop/release/Android application build, dependency installation, real camera/microphone activation, live-device harness or owner-settings change was performed. Existing Go MCP regression tests compile a temporary console test executable; this is not a desktop/release build.

## Active path inspected and security behavior

Before this patch, incoming TCP `stream_offer` messages reached `HTTPServer.PushStreamSignal`, entered the legacy polling queue, and were processed by `handleIncomingStreamOffer`. That JavaScript directly acquired camera **and** microphone, or reused an operator-started camera stream, attached tracks and sent an answer. It did not require a NearMitra per-request owner decision or enforce the configured incoming media scope. An existing browser media permission could therefore permit capture without fresh NearMitra consent. Saved discovery/trust information did not authenticate the requester.

The current production path is:

1. `internal/transfer/server.go:150–184` parses the wire header and registers claimed sender metadata from the observed TCP source. Its `stream_offer` branch at line 372 invokes `OnStreamSignal`. This registration is **not cryptographic authentication** and was not changed.
2. `internal/ui/launcher.go:344` forwards the signal to `HTTPServer.PushStreamSignal` (`internal/ui/server.go:150`). The new `interceptIncomingMedia` (`internal/ui/incoming_media_handlers.go:74`) consumes every `stream_offer` before the legacy queue. Without a usable local approval interface, policy or peer continuity it sends `stream_rejected`; it never releases raw offers to the old capture path.
3. `incomingMediaManager.offer` (`internal/ui/incoming_media.go:268`) validates the offer, computes the exact local camera/microphone scope, and creates one pending request. A poll returns request metadata without SDP or approval token. Merely receiving or viewing it cannot start capture.
4. `initIncomingMediaAuthorization` (`internal/ui/web/app.js`) reuses the existing modal/button styling. The dialog shows the claimed name/ID, observed address, exact requested sources, request ID, expiry and **UNVERIFIED** identity warning. Untrusted text is assigned with `textContent`. Deny, cancel/Escape and Allow once are explicit controls; an active-session Stop button stays outside the CCTV tab.
5. The local interface uses `POST /api/cctv/incoming-media`, registered in `server.go:283` and handled by `handleIncomingMedia` (`incoming_media_handlers.go:90`). The Go manager owns every decision and transition; JavaScript cannot manufacture a valid request or expand its scope by editing dialog state.
6. `IncomingMedia.decide` (`internal/ui/web/incoming-media.js`) must receive a successful Go decision and consume its single-use token before calling the injected browser capture provider. The provider receives only the approved scope. Startup is revalidated through Go before tracks are attached to a new session-owned WebRTC connection or an answer is sent.
7. Answer/ICE use the same authorized endpoint and stored peer binding, then `transfer.SendWebRTCSignalContext` (`internal/transfer/client.go`). This reuses the existing TCP wire format and port. The generic `/api/cctv/signal` route rejects incoming-host `stream_answer` and owned incoming ICE bypasses.

Android compatibility was checked in the active source: `lib/screens/stream_hub_screen.dart:978/:985` creates receive transceivers, `:1102` sends `stream_offer`, and `lib/services/nearby_service.dart:602` supplies sender claims. Camera viewing offers receive-video/receive-audio; audio listening requests microphone, while audio broadcast uses send/receive audio. Android receiver approval remains in `home_screen.dart:234/:358` and `stream_hub_screen.dart:373`. No Android source or protocol was changed. Windows-originated CCTV offers, remote answers, decoded preview, camera pilot, snapshots, recording, calls and wireless audio keep their existing implementation paths.

## Backend authority and lifecycle

`incomingMediaManager` is a small per-HTTPServer state machine protected by one mutex. It is not a new registry or persistent grant framework. Network notifications run after unlocking. A cancelled request owns a cancellable signaling context, so a delayed signaling failure cannot close a subsequent request.

Each request has a random 256-bit backend ID and an immutable binding containing:

- Observed TCP peer address, claimed peer ID, optional Internet device ID and existing discovery-session generation.
- Resource `windows.media.capture`, separate camera/microphone booleans, and a hash of the offer, scope, peer continuity data and optional remote session ID.
- Identity label `unverified_peer_claim`. None of these fields establishes an authenticated principal or a cryptographically authenticated media endpoint.

Every request-scoped action requires the exact request ID, immutable binding and current UI owner token. A decision additionally requires `pending` state and an explicit boolean. Allow creates a separate random single-use approval token; consume invalidates it atomically. Altering peer, address, Internet-ID claim, discovery generation, resource, scope or offer hash fails. Concurrent consume attempts admit only one startup. A busy or invalid offer never overwrites the accepted current request.

| State / condition | Deadline or behavior |
| --- | --- |
| No attached visible approval UI | Reject offer; no capture or SDP delivery |
| UI attachment | One opaque owner token; another live attachment is rejected |
| `pending` | Up to 60 seconds, also bounded by the UI lease |
| `approved` | One exact decision; consume within 10 seconds and UI lease |
| `starting` | Single-use approval consumed; browser startup bounded to 30 seconds and UI lease |
| `active` | Authorized browser session; renewable 6-second local-UI lease |
| Deny / local cancel / Stop / reset | Terminal `closed`; invalidate token/context, notify peer, stop owned tracks and connection |
| Remote Stop/rejection | Matching peer/session continuity closes the request and its local session |
| Observed disconnect or changed discovery generation / revoked policy | Close authorization; UI releases owned capture after receiving closure or lease failure |
| UI hidden/closed, failed heartbeat, missing controls or expired lease | Detach/close; fail closed, including a backend deadline timer without further polls |
| Browser capture/SDP/ICE failure or missing/excess media tracks | Cancel; release only this session's tracks and connection |

The interface polls status every second; each HTTP request is bounded to two seconds. Go replies report the actual remaining UI/request lease, capped at six seconds and rounded down; decide/consume/signal do not renew it. Its local watchdog starts that remaining duration at request dispatch, conservatively subtracting the entire round trip. A delayed or non-renewing response cannot extend an old lease. Monotonic Go reply revisions and browser generation checks prevent out-of-order status/action replies from restoring older authorization or stopping a newer request.

Go also enforces current `AllowCamera`/`AllowAudio` and discovery continuity at each action/check. Saved `AlwaysTrust`/`TrustedDevices` never auto-approve incoming camera/microphone. Changing streaming policy or removing a legacy trust entry invalidates the current incoming request; new approval is required. No persistent request approval is saved.

Scope derives from enabled SDP media sections and direction. Only audio/video are accepted; unknown, contradictory or missing local-source scope fails closed. Disabled, inactive and remote-send-only sections do not authorize a local source. Audio-only cannot acquire video. Answers cannot include sources outside the approved scope. SDP is bounded to 64 KiB; the new HTTP body is bounded to 96 KiB and rejects unknown/trailing JSON. Peer metadata and ICE have fixed bounds; at most 32 early ICE candidates and 64 outgoing ICE messages are retained/accepted. Only answer/ICE fields are forwarded, never arbitrary command payloads.

Replay tombstones retain at most 128 accepted offer hashes for ten minutes. Duplicate offers, reused approval tokens, repeated decisions/activation/answer and old request actions are rejected. These tombstones are process-local containment, not durable network replay authentication. After expiry/restart, even a replay must obtain a new explicit owner decision.

Browser ownership is separate from manually started capture: the new client neither reuses nor stops `localHostCameraStream`. Occupied call/camera/wireless states block competing starts. The existing preview and snapshot/recording source helper can use the incoming-owned stream only while its exact current camera authorization is active. Cleanup updates only its own preview. An additional bounded request-owned ICE buffer covers candidates arriving while the consume reply is in flight; it is cleared on binding/request change and cancellation. Cleanup is checked after every asynchronous startup step; a late `getUserMedia` result after cancellation is stopped before attaching tracks or sending an answer.

## Security boundaries and compatibility limitations

- **Requester identity remains unauthenticated.** A name, IP, claimed ID, discovery entry, Internet-ID claim or browser permission is not proof of who requested media. Continuity checks catch observed changes, not a malicious participant cloning all claims. The local owner approves an explicitly described request from an unverified route. No new authentication protocol was introduced.
- The new HTTP action uses existing POST/action-header/Origin checks plus loopback Host and remote-address enforcement. The opaque UI token identifies a local approval-interface instance. It does not attest a human click or defend against hostile same-user code or a compromised renderer. Existing broader local-ingress risk R05 is not resolved here.
- Native media remains browser-owned. Go invalidates authority and cancels signaling; the cooperating renderer stops tracks on closure, failed RPC, hidden UI or its watchdog. Go cannot forcibly stop camera handles inside a frozen/malicious browser. A pending OS media prompt cannot be cancelled programmatically; a late returned stream is immediately released once the client can execute. No hard native-revocation guarantee is claimed.
- Disconnect is based on existing WebRTC connection events and discovery's observed online/generation state. Neither constitutes instantaneous detection of a physically disconnected or silent peer. No new liveness/authentication transport was added.
- The installed Android protocol does not reliably echo a unique request/session ID in answer/ICE/Stop. The backend generates its own unique request ID, and binds owner decisions locally without requiring an Android upgrade. A legacy Stop lacking a session ID conservatively closes the current matching-route incoming request; a delayed old Stop can therefore interrupt a later same-peer session. It cannot approve one. End-to-end authenticated session correlation remains open.
- Only incoming camera/microphone `stream_offer` sources are accepted here. An incoming `screen`/unknown stream type is rejected rather than silently substituting camera/mic. Existing separately approved screen/call workflows and Windows-to-phone viewing paths are unchanged. A request whose complete scope is disabled is rejected rather than silently reduced to another scope.
- One local approval interface and one incoming session are admitted. Hidden/minimized UI can revoke a stream; the requester must retry after the visible interface returns. Saved legacy trust preferences remain stored, but no longer imply camera/mic auto-authorization. An old cached frontend cannot auto-answer because raw offers are withheld and its generic answer route is denied.
- Signaling still uses the existing TCP helper and wire fields; the context-aware helper now bounds both connection and write to a total four seconds. Existing callers delegate to it. There is no new transport, Android permission, peer grant or adapter/MCP schema.

Approved cross-device streaming, physical Stop behavior, browser permission prompts and visual accessibility still need later live/manual validation. Automated mocks establish control-flow behavior, not hardware compatibility or secure deployed binaries.

## Exact files changed for R02

All paths below are relative to `nearmitra-windows-app/`.

| File | Change |
| --- | --- |
| `internal/ui/incoming_media.go` (new) | Mutex-owned request/approval state, scope validation, replay/expiry/continuity checks, bounded signaling and cancellation |
| `internal/ui/incoming_media_handlers.go` (new) | Production signaling interception, config/discovery adapters and guarded local HTTP actions |
| `internal/ui/server.go` | Manager fields, offer interception, embedded script/route, generic-answer/owned-ICE guard and revoke hooks |
| `internal/transfer/client.go` | Existing TCP signaling made cancellable with bounded connection/write time |
| `internal/ui/web/incoming-media.js` (new) | Session-owned browser capture, approval client, leases/revision checks and cleanup |
| `internal/ui/web/app.js` | Existing-style dialog integration, incoming signal routing, Stop/visibility and occupied-session guards; accurate trust copy |
| `internal/ui/web/index.html` | Reused modal controls, active Stop notice, script inclusion and existing security-setting descriptions |
| `internal/ui/incoming_media_test.go` (new) | Go authorization/lifecycle/scope/HTTP regressions with fake time/peers and mocked signaling |
| `internal/transfer/signal_context_test.go` (new) | Cancelled/expired signaling never reaches sender preparation or transport |
| `internal/ui/web/incoming-media.test.cjs` (new) | Mock-media lifecycle, replay, race, scope, absent-UI and integration regressions |
| `MILESTONE_20_2_WINDOWS_MEDIA_AUTHORIZATION.md` (new) | This report |

The four existing-file R02 diffs total **155 insertions / 82 deletions**, before the new files. The separately visible Android M20.1 diff is **not** part of R02. No generated executable or large test artifacts are included.

## Test results

All automated media uses fake SDP, mocked capture tracks/peer connections and injected signaling; no real camera or microphone was activated.

| Check | Result | Evidence |
| --- | --- | --- |
| Focused Go: `go test -count=1 ./internal/ui ./internal/transfer -run '^(TestIncomingMedia|TestCanceledWebRTCSignal)'` | **PASS** | 18 top-level authorization tests plus cancellation test/subcases; final UI 0.136 s, transfer 1.549 s |
| Focused JS: `node --test internal/ui/web/incoming-media.test.cjs` | **PASS** | 30 tests; only mocked media |
| Full Go: `go test -p 1 -count=1 ./...` from Windows module | **PASS** | All packages after final lease changes; exit 0; 69.935 s wall time |
| Full JS: all repository `*.test.cjs` under Windows app via `node --test --test-reporter=tap` | **PASS** | 31 files, **277 tests**, 0 failures/cancelled/skipped; 2.486 s reporter duration |
| `node --check internal/ui/web/app.js` and `incoming-media.js` | **PASS** | Exit 0 |
| Root `flutter test --no-pub --reporter expanded` | **PASS** | **136 tests = original 128 + preserved M20.1 8**, exit 0; 12.318 s wall time |
| `git diff --check` | **PASS** | No whitespace errors; Git's existing LF/CRLF notices are not errors |
| Isolated tracked-file rollback `git apply --reverse --check` | **PASS** | Review patch covers only four R02-modified files; no rollback applied; temporary patch removed |
| M20.1 and existing architecture-document SHA-256 comparison | **PASS** | All eight entry-baseline files match |
| Full desktop/Android/release build and real media activation | **NOT RUN** | Explicitly excluded by maintainer |
| Physical Android-to-Windows / Windows-to-Android approved streaming and Stop | **NOT RUN** | Requires later authorized hardware/manual check |
| Built UI visual/theme/keyboard test | **NOT RUN** | Dialog wiring/focus behavior covered by source/mock tests; no built-window test |
| Race-enabled Go testing | **NOT RUN** | Existing audit records race tooling/CGO limitation; no new dependency/toolchain installation |
| Full `go vet ./...` | **NOT RUN** | Existing audit's six native unsafe-pointer warnings remain open; passing normal Go tests does not clear them |

No final regression failed or remains blocked. The first sandboxed Go attempt could not access the existing cache; the authorized rerun using the installed toolchain/cache passed. No package download was needed (`GOPROXY=off`, `GOTOOLCHAIN=local`). Existing GOCACHE/GOPATH were captured before redirecting APPDATA/LOCALAPPDATA/USERPROFILE to ignored `build/m20-2-isolated-tests`, protecting the owner's settings. The two task-owned profile runs (82,913 and 82,914 bytes) were removed after checking the absolute targets stayed under the Windows build directory and contained no reparse point. Existing build outputs were not removed.

Focused coverage includes exact camera/audio direction, disabled policy despite legacy trust, missing UI, allow/deny, all binding-field mismatches, pending/approval/startup/UI expiry, actual remaining phase/UI leases, replay, duplicate/concurrent consume, busy preservation, peer-generation/disconnect/policy changes, mismatched remote session, answer scope/ICE limits, raw-offer withholding, local HTTP guards and legacy answer denial. Browser tests cover cancellation during the OS-prompt mock and each awaited SDP stage, late activation, unexpected extra tracks, closed snapshots, failed heartbeat, old status replies, delayed/remaining lease responses, stale old-request errors and cleanup without stopping unrelated operator media. Mocked actual app helpers cover preview and snapshot/recording-source eligibility without starting recording, plus the consume-reply ICE gap and bounded buffer reset.

For the full JS command in PowerShell:

```powershell
Set-Location nearmitra-windows-app
$tests = @(rg --files -g '*.test.cjs')
node --test --test-reporter=tap @tests
```

## Risk-register addendum

The original architecture audit and accepted M20.1 report remain unchanged as historical evidence.

| Risk / evidence | Current status |
| --- | --- |
| R02 automatic incoming Windows camera/mic activation in current source | **CONTAINMENT IMPLEMENTED; automated checks PASS; maintainer review pending** |
| R02 deployed executable and real cross-device consent/revoke/Stop | **OPEN / NOT RUN**; unbuilt, untested deployed versions are not certified secure |
| Cryptographically authenticated peer/session identity | **OPEN**; explicitly not claimed by this containment |
| R01 accepted M20.1 source/tests | **PRESERVED**; 136-test Flutter regression PASS; deployed-build limitations remain |
| R03 and all other architecture risks, including local-ingress R05 | **UNCHANGED / OUTSIDE THIS SLICE** |

## Isolated rollback

Rollback removes this containment and restores the previous incoming automatic-media risk. Use only after maintainer review and retain that warning in release notes.

1. Stop the desktop process normally so no authorized browser session remains. Do not run real capture as part of automated rollback verification.
2. If R02 is later committed as an isolated commit, revert only that commit after reviewing its file list. Do not revert M20.1, milestone history or unrelated maintainer documents.
3. In the current uncommitted checkout, first save and review the R02-only patch for the four modified files. For example, from `nearmitra-windows-app/`:

   ```powershell
   git diff --output=build/m20-2-r02-tracked.patch -- internal/transfer/client.go internal/ui/server.go internal/ui/web/app.js internal/ui/web/index.html
   ```

   Git's generated diff contains repository-root paths. Change to the repository root for the check and application:

   ```powershell
   Set-Location ..
   git apply --reverse --check nearmitra-windows-app/build/m20-2-r02-tracked.patch
   git apply --reverse nearmitra-windows-app/build/m20-2-r02-tracked.patch
   ```

   Apply only after inspecting that no later mixed maintainer edits are included. If subsequent edits exist, remove the R02 hunks manually; a failed check is a stop condition, not a reason to reset files.
4. Remove only the seven R02-new files listed above (the two incoming-media Go implementation files, the two Go test files, the browser module/test and this report), after verifying they have no later maintainer additions. Do not delete any other untracked files.
5. Preserve `lib/services/streaming_service.dart`, `test/streaming_range_security_test.dart`, all architecture/accepted reports and every unrelated user change. No config/trust migration or persistent approval data needs rollback. Restart with an approved binary if appropriate, then rerun the affected regression suites and `git diff --check`.

Only the read-only reverse check was executed; no rollback was applied. Implementation stops at R02 for maintainer review.
