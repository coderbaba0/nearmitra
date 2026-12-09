# Milestone 20.3 — Local HTTP ingress (R05)

2026-12-06. Autonomous Execution Plan P0. This report tracks incremental slices. Original architecture and M20.1/M20.2 reports are preserved. No full application build, new dependency, private-data access, physical resource activation, commit or push.

## 20.3a — Compatible central constraints

State: **PASS** for this bounded sub-slice. This is defense in depth, **not authenticated local-user authority**. R05 remains OPEN until 20.3b bootstrap and client migration pass.

Baseline: `develop` / `c2f026bf9148683ca50de7c4137145319ccef250`, with existing uncommitted R01/R02 and maintainer documents. A new maintainer `NearMitra_AI_Desktop_UI/` folder was observed and left untouched. Current UI remains unchanged; dynamic UI is behind the P7 gate.

### Implementation and evidence

- New `internal/ui/local_ingress.go`: explicit per-route method inventory, exact selected loopback Host/port and loopback transport checks, same-origin HTTP Origin validation, Fetch Metadata and proxy-header rejection. Unknown or encoded API paths fail closed before ServeMux can redirect them into a handler. Static assets allow GET/HEAD; APIs do not acquire automatic HEAD/OPTIONS access.
- New `internal/ui/local_ingress_test.go`: nine top-level focused tests with table-driven cases, AST coverage of all registered API routes, actual ephemeral HTTP server and mocked handlers. No camera/microphone or live gateway/provider is used.
- `internal/ui/server.go`: only this slice's `Start` hunk changes: use `hs.localHTTPServer()` and `server.Serve(listener)`. Its existing R02 fields, route, offer interception, answer checks and revoke hooks are preserved.

Production path: `HTTPServer.Start -> localHTTPServer -> localIngress -> existing routes/handlers`. Existing localhost API response bodies and handler-specific status behavior remain behind the new guard. This policy does not create a resource owner or bypass any provider permission.

The allowlist preserves active legacy GET actions, including scan, native file picker/sending, opening files/folders, attachment forwarding and scale reads. GET is explicitly **not** treated as read-only. Mixed GET/POST settings and GET/POST/DELETE scheduling retain their methods. Review caught `/api/chat/forward-file` as GET in both `chat_forward.go` and its UI caller; its policy was corrected before acceptance.

Control input has a new 1 MiB total body ceiling. Existing tighter handler limits remain. The guard reads at most limit+1 bytes before dispatch, so a valid small JSON prefix followed by an oversized chunked body cannot trigger side effects. A ten-second control-body deadline bounds slow reads. Rejections close the connection and set an immediate read deadline, avoiding an indefinite keep-alive body drain. Read failures and oversized requests never call the protected handler. Error text does not include payloads.

Bulk exceptions are explicit: `/api/send-file-upload`, `/api/chat/receive-file`, `/api/chat/cache-attachment`, `/api/cctv/upload-recording`, `/api/cctv/upload-snapshot`. This slice does not eagerly consume/buffer or impose a guessed new upload ceiling on those paths. R15 bulk/disk/archive quotas remain OPEN; this is not a claim that multipart memory thresholds provide total request limits. TCP file framing is unchanged.

Server configuration: five-second header timeout, sixty-second idle timeout, explicit standard-library default maximum header size. No global request/write timeout is added: long user approvals, uploads and WASAPI responses must remain usable. Response writers are not wrapped or buffered, preserving streaming/flush capabilities. Static/API responses receive no-referrer, frame-denial and no-sniff headers; existing asset handling remains allowlisted.

### Acceptance evidence

| Check | Result / evidence |
| --- | --- |
| `go test -count=1 ./internal/ui -run '^(TestLocalIngress|TestLocalHTTPServer)'` | PASS, nine top-level tests; final focused UI 0.706 s |
| Boundary negatives | PASS: foreign/missing/wrong-port/alias Host, non-loopback caller, foreign/null/malformed/path/query/fragment/duplicate Origin, cross-site metadata, forwarding headers and absolute request target; zero handler dispatch |
| Methods and inventory | PASS: registered route coverage, unknown/traversal/encoded paths, forbidden methods, legacy GET and mixed-method compatibility |
| Input and streaming | PASS: known/chunked oversized input, valid-JSON-prefix oversize, read error and exact control limit; explicit bulk passthrough; original streaming writer retained |
| Real incomplete chunked fixture | PASS: local ephemeral HTTP request exceeding cap without final chunk returns 413/Connection: close within three-second test bound; zero side effects |
| Full Windows JS suite | PASS, 31 existing test files, 277 tests, no failures/skips; 2.467 s reporter duration |
| Full Go `go test -p 1 -count=1 ./...` | PASS, exit0, 75.169 s after stable-environment rerun. First attempt FAIL at setup because a separate test cleanup removed a temporary folder while `./...` enumerated packages; no asserted product-code failure. No directory cleanup ran during the rerun |
| `git diff --check` and new-file whitespace checks | PASS |
| Flutter | NOT_RUN for this Go-only sub-slice; prior R02 full 136-test PASS preserved; rerun at cross-boundary/phase gate |
| Full builds, physical media, deployed behavior | NOT_RUN / not authorized |

An initial focused sandbox attempt could not access the installed Go cache (BLOCKED setup); authorized access with existing cache passed. Go tests use `GOPROXY=off`, `GOTOOLCHAIN=local`, `GOTELEMETRY=off` and task-owned APPDATA/LOCALAPPDATA/USERPROFILE; no owner settings or dependencies changed. The existing MCP smoke regression may compile a temporary console fixture; no full application build is performed.

### Security boundary and next slice

Origin-less native localhost clients remain allowed in 20.3a. Host/Origin/Fetch Metadata and a fixed client header are not authentication. No claim of same-user HTTP authentication or authenticated Nearby peer identity is made. All API reads, including saved private state and configured endpoints, need the next bearer boundary as well as mutations. My AI masks keys in its config response; it must still not be anonymously exposed.

20.3b will use the current-user DACL/remote-client rejection/server-owner verification already exercised by `audioipc`, in a separate bootstrap-only pipe. Launcher or same-user tools obtain a short one-use ticket, exchange it for an origin-scoped in-memory session bearer, and add it to API fetches. Do not use host-wide cookies alone (cookies ignore TCP ports), issue authority from an anonymous root page, leak tokens in browser command logs/queries/MCP snapshots, or let MCP cached reads activate anything. Preserve known local QA tools through migration; no anonymous test bypass. Browser startup/polling must wait for valid bootstrap. Existing request/media permission checks remain authoritative after ingress authentication.

### Isolated rollback

Only remove `local_ingress.go`, its new test, and reverse the two substitutions in `HTTPServer.Start` (`server := hs.localHTTPServer()` back to `mux := hs.routes()`, `server.Serve(listener)` back to `http.Serve(listener, mux)`). Inspect the hunk before reversal; do not restore all of `server.go`, which also contains accepted R02. Keep original reports, R01/R02 tests/source and unrelated maintainer files. This reopens the ingress weakness. No rollback applied.

Detailed continuity, decisions and all R01–R21 dispositions are in `DEVELOPMENT_STATUS.md`, `DEVELOPMENT_DECISIONS.md`, `DEVELOPMENT_RISK_REGISTER.md`.

## 20.3b — Same-user bootstrap and authenticated API access

State: **PASS for source/automated acceptance**. Not a built/deployed or physical-media certification. Local HTTP authority now requires possession of a per-process session bearer issued only through the local launcher/current-user bootstrap pipe. It does not authenticate Nearby peers or grant access to resources beyond their existing policy checks.

### Flow and limits

`AppLauncher.Run` publishes a separate `NearMitra.UIBootstrap.v1.<current SID>` pipe using the existing protected current-user DACL, network-logon denial, remote-client rejection and pipe-owner verification conventions. Existing audio/Workspace/replay pipes and four MCP tool contracts are unchanged. An explicit pipe attach issues a 30-second, 256-bit one-use ticket; startup/polling/ordinary cached MCP reads do not issue tickets or activate a provider.

The launcher opens the canonical `http://127.0.0.1:<port>/#nm_bootstrap=<ticket>` URL. The early browser script immediately removes the fragment and exchanges the ticket at `POST /api/local/session` (strict JSON, 1 KiB limit). Go consumes it atomically and returns an eight-hour per-process bearer. Only SHA-256 digests of tickets/bearers are retained in bounded RAM maps (64 each); expiration purges old entries and restart invalidates all credentials. Entropy failure, capacity exhaustion, malformed credentials, mismatched origin and ticket replay fail closed. Credentials are never durable resource permissions.

All production `/api/*` reads and mutations, including incoming-media approval and bulk uploads, require `X-NearMitra-Session` at `localHTTPServer`'s actual serving boundary. Static allowlisted assets remain available without API authority. Browser bootstrap cannot be obtained from anonymous HTTP/root access. Header/Host/Origin checks remain defense in depth; the unpredictable bearer traces to current-user bootstrap. A bare browser URL with no saved session shows a text-only recovery notice. The system tray or launcher supplies a fresh ticket. Reload uses origin-bound sessionStorage until expiry; HTTP401 clears it without replaying a resource action. Automatic remote/resource retries are not introduced.

The wrapper queues early application API fetches, preserves Request/options/AbortSignal/FormData/streaming responses and sends credentials only to the canonical same-origin API. Authenticated requests refuse redirects; static/foreign requests receive no reserved header. Bootstrap is bounded to two seconds. A cancelled caller does not dispatch a queued operation. The same-user ticket reader validates a bounded versioned response and actual server owner before accepting bytes.

`main.go` now checks verified-owner bootstrap before opening a second-instance window. An occupied TCP port without valid bootstrap no longer causes an unauthenticated browser launch. Each tray/window reopen obtains a fresh ticket. Browser launch arguments containing the ticket are no longer logged. No bearer/ticket is added to existing MCP, Workspace, Agent or replay snapshots.

### Changed files for 20.3b

- New: `internal/ui/local_authority.go`, `local_authority_test.go`; `internal/audioipc/ui_bootstrap.go`, `ui_bootstrap_windows.go`, `ui_bootstrap_windows_test.go`; `internal/ui/web/local-session.js`, `local-session.test.cjs`; `tool/local-api.cjs`, `local-api.ps1`, `local-api.test.cjs`, `local-api-pipe.test.ps1`.
- Narrow production changes: `main.go`; `internal/ui/launcher.go`; `internal/ui/server.go` (private session route/state/script allowlist); `internal/ui/local_ingress.go` (authority before dispatch and 1 KiB bootstrap bound); `internal/ui/web/index.html` (early security script).
- Test fixture compatibility: `internal/ui/web/call-source.test.cjs` now supplies browser URL/Request/storage primitives and a fake valid session. Its existing page-loaded audio tests exercise the actual wrapper and assert the bearer reaches the local mock; no production bypass was added.
- Existing tool migration: `check_agent_connections.{cjs,ps1}`, `check_agent_job_read.{cjs,ps1}`, `check_audio_activity_live.ps1`, `check_batch_replay.{cjs,ps1}`, `check_box_pilot_browser.cjs`, `check_box_pilot_phone.ps1`, `check_extension_center.{cjs,ps1}`, `check_extension_discovery.{cjs,ps1}`, `check_external_extensions.{cjs,ps1}`, `check_lab_job_adapter.{cjs,ps1}`, `check_nearby_connections.cjs`, `check_nearby_ui.cjs`, `check_resource_workspace_phone_live.ps1`, `check_scale_workspace.{cjs,ps1}`, `check_workspace_research.{cjs,ps1}`. These 24 known scripts use the same owner-verified bootstrap and RAM credential; CDP pages obtain independent fresh fragment tickets. DevTools/fake-provider HTTP and MCP calls remain separate. The WASAPI HTTP client adds authority and disables redirect following. No live harness was run.

### Tests and review

| Check | Result |
| --- | --- |
| `go test -count=1 ./internal/audioipc -run '^TestUIBootstrap' -v` | PASS, four top-level tests / 43 subcases, 1.389s; real isolated SID pipe ACL/owner, malformed/bounded metadata, callback counts and cancellation |
| `go test -count=1 ./internal/ui -run '^TestLocalAuthority' -v` | PASS, nine tests, final0.234s; exact binding/expiry/restart/capacity/entropy failures, 32 concurrent exchanges yield one success, anonymous sensitive paths dispatch zero providers |
| Browser local-session focused tests | PASS,20 tests; bootstrap/queue/cancel/storage/401/FormData/streaming/foreign-origin coverage |
| Tool local-api focused tests | PASS,15 tests; real isolated PowerShell pipe-owner and4KiB-bound fixture, metadata/redaction, expiry and no resource replay, all24 migration/syntax inventory |
| `go test -p 1 -count=1 ./...` | PASS, exit0,59.238s with isolated settings/offline installed cache; existing MCP stdio smoke included |
| Full Windows JavaScript suite | PASS,33 files,312 tests,0 failures/skips,2.184s; first run had3 VM-fixture failures from absent Web APIs, fixed in the fixture with real wrapper assertions and rerun |
| `flutter test --no-pub --reporter expanded` | PASS,136 tests,exit0,13.592s; accepted R01 tests preserved |
| Hardware, full application builds, deployed app, actual other Windows user/remote LAN pipe client | NOT_RUN |

Tool tests use a uniquely named synthetic pipe; they do not attach to the real desktop. Node invokes only the narrow bundled PowerShell bootstrap helper with process-local execution-policy override where required; no persistent policy, package or dependency change. Existing installed binaries lacking the new bootstrap cannot use updated scripts until a separately approved build/update; no silent anonymous fallback. Unknown third-party anonymous HTTP clients must migrate; none was found as a supported public contract in the inspected repository. API response bodies remain compatible after authorization.

Residual trust: any process running as the same Windows user can obtain this local-client authority; it is not application attestation or protection from same-user malware/renderer compromise. Process arguments and browser session storage are visible within that user boundary. Other resource consent and scoped adapter grants remain mandatory. Session expiry rejects subsequent requests; it does not forcibly terminate an existing long-lived response or native/browser capture. Incoming media has its separate short lease/Stop cleanup. General session lifecycle remains P4. Bulk limits remain R15 and full server lifecycle remains R08. Do not call this a complete authentication rewrite or certify old/deployed binaries.

Rollback20.3b: reverse only the listed bootstrap/session/main/launcher/early-script/tool-migration changes together, remove only new20.3b files after checking later ownership, and restore `localHTTPServer` to20.3a's constraints-only wrapper. Keep20.3a route/body guards, allR01/R02 source/tests and maintainer assets. Review mixed `server.go`/`index.html` hunks; never reset them wholesale. This deliberately restores anonymous local API exposure. No rollback applied.
