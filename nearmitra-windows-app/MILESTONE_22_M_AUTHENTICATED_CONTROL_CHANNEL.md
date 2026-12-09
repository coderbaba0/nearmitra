# M22m — Default-off authenticated control channel

Completed source/test gate: 7 December 2026. P2 remains IN_PROGRESS. This implements only the limited H direction explicitly approved by the maintainer (DEV-033), after L's shared current-user DPAPI primitive. It is an experimental internal Windows control profile, not a public SDK, authenticated Android migration or general resource transport.

## Behavior and actual consumers

Ordinary desktop invocation performs no new identity lookup, provisioning or listener work. The root `main` selects the new path only through explicit `--nearby-control-*` options. Init/check maintenance returns before desktop/discovery/AI/IoT initialization. Explicit listen starts one optional owner after existing-instance checks; a running instance rejects the unapplied options instead of silently focusing its window. Startup failure has no plaintext or legacy fallback.

Production wiring:

1. `main.go` -> `parseNearbyControlOptions` / `runControlMaintenance` / `startControlRuntime` in `nearby_control.go`.
2. Explicit init -> `nearbycontrol.ProvisionIdentity`; startup/check -> `LoadIdentity`. Neither load nor startup repairs or creates an identity.
3. Explicit listen -> `nearbycontrol.Start`; explicit check -> actual `nearbycontrol.Describe` client.
4. Completed mutual TLS -> fresh challenge -> exact one-request envelope -> constant `windows.control.describe` response.
5. Root defer, explicit launcher failure cleanup and the tray's `SetBeforeExitHook` close the optional owner. `Server.Close` revokes its RAM approval, cancels, closes tracked sockets and joins with a one-second bound. This does not fix every existing desktop shutdown path or claim P6 completion.

The only returned description is:

```json
{"version":1,"profile":"nearmitra-nearby-control/1","operation":"windows.control.describe","owner":"windows","access":"read_only_metadata"}
```

These are constant protocol fields. Success establishes neither resource presence/readiness nor permissions to camera, audio, inference, saved observations, files or any other operation. No resource provider is registered or called. No existing HTTP, MCP or external-adapter route was added or changed by M.

## Identity, approval and transport boundaries

- New identity namespace: `nearmitra.nearby.control.identity.v1`; fixed root path `%LOCALAPPDATA%\NearMitra\Identity\nearby-control-v1.dpapi`. Current-user DPAPI uses L's existing shared primitive. The new file contains only the versioned certificate/private-key envelope; no legacy identity, adapter key or old ID/IP grant is consulted or converted.
- Only explicit provisioning can create it, with exclusive create and no overwrite. Missing, inaccessible, corrupt, wrong-namespace, oversized or inconsistent material fails closed. Partial new files are retained and not automatically repaired. A Sync failure may leave complete bytes while still returning failure; crash recovery/directory durability is not established.
- Strict P-256 self-signed certificate profile, signing usage, both client/server roles, validity dates, matching canonical PKCS#8 key and SPKI fingerprint. Certificates initially last one year. Renewal, rotation, backup/recovery and persistent grant UX are not implemented. Expiry does not trigger regeneration or fallback.
- Both TLS1.3 endpoints verify the exact approved SPKI and profile. Actual completed handshake and revalidation precede request handling. The client also waits for the server's post-handshake challenge before sending the operation. A fingerprint string alone is not proof of possession; manual approval requires a trusted out-of-band comparison.
- Permission is one explicit client key, exact `windows.control.describe` scope and a positive lifetime of at most ten minutes, held only in RAM for this owner. It permits repeated metadata connections until expiration/Close; it is not a one-use whole-grant claim. Every connection gets a fresh 256-bit standard-library random challenge, usable for one operation on that connection only. A previous connection/restart challenge cannot authorize a new request.
- ALPN `nearmitra-nearby-control/1`, protocol version 1, exact case-sensitive field names, unknown/duplicate/trailing fields rejected, at most 4096 bytes including LF per frame. No proxy, redirects, DNS lookup, discovery, automatic pairing, session resumption or weaker-protocol retry.
- At most eight admitted connections, five-second absolute connection deadline capped by grant expiry; caller cancellation closes the owned client socket. Shutdown is bounded and reports unfinished work rather than claiming termination without joining it.
- Explicit private IPv4 or loopback bind only, no wildcard/public/IPv6 endpoint. Root excludes existing ports 43880/43888/43889. Private bind must match local interface metadata with an unambiguous subnet; observed remote address must be private and within that selected prefix. Loopback bind accepts only observed loopback sources. Port zero is allowed only for internal loopback fixtures, not operator startup.
- This route check is a location restriction, not identity or physical-LAN proof: NAT, tunnels/SNAT, mapped interfaces and host routing can obscure origin. The prefix is observed at startup, not continuously monitored. No new firewall rule, WAN listener/relay or resource export was created.
- Ordinary-drive path validation runs before file access and rejects UNC/device/relative spellings, including forward-slash UNC. It does not attest physical storage behind mapped drives/junctions. DPAPI is a current-user boundary, not application attestation or a defence against a compromised same-user process. No secure-erasure guarantee is claimed.

## Internal maintenance invocation

These are source-level option examples for a future explicitly authorized current-source executable check. **Packaged executable launch was NOT RUN**, and existing installed binaries predate this source. No app build was produced. Use two separately provisioned user/test profiles, compare both public fingerprints through a trusted channel, and substitute actual approved values:

```powershell
$nearMitraExe = '<current-source NearMitra.exe path>'
& $nearMitraExe --nearby-control-init
& $nearMitraExe --nearby-control-listen=127.0.0.1:43921 --nearby-control-peer-pin=<client-pin> --nearby-control-scope=windows.control.describe --nearby-control-lifetime=1m
# From the other provisioned profile while the explicit listener is alive:
& $nearMitraExe --nearby-control-check=127.0.0.1:43921 --nearby-control-server-pin=<server-pin>
```

Init prints only the public fingerprint; check prints only the constant JSON description. Diagnostics are fixed/redacted on stderr; invalid options exit 2, operation failure exits 1, successful maintenance exits 0. No remote path option is supported. Process restart needs another explicit listen approval; omitting the options keeps the new channel off. Existing GUI packaging uses `-H windowsgui`; stdout/stderr attachment/redirection in a packaged executable is unverified and must be checked before presenting these examples as a tested console product. Tests call the actual root helper and real TLS client with injected output buffers, not a built GUI process.

## Changed files and review ownership

New production: `internal/nearbycontrol/{identity.go,identity_windows.go,protocol.go,route.go,server.go,client.go}`, `nearby_control.go`, `internal/ui/launcher_shutdown.go`.

New tests: `internal/nearbycontrol/{identity_windows_test.go,control_test.go,client_protocol_test.go,route_test.go}`, `nearby_control_test.go`, `internal/ui/launcher_shutdown_test.go`.

Mixed production files: only M's optional startup/cleanup hunks in `main.go` and `internal/ui/launcher.go`. Preserve earlier authenticated UI bootstrap and Workspace changes in these files. Documentation: this report and current status/decisions/risk-register entries.

No dependency, Android, media/detector, existing adapter transport/contract, MCP tool/schema, replay or dynamic-UI source changed in M. No commit, push, staging, real credential migration or physical activation.

## Verification

Existing Go 1.27.0 Windows/amd64, project Go 1.23.0, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOTELEMETRY=off`; existing caches retained. APPDATA/LOCALAPPDATA/USERPROFILE isolated under the task-owned root `build/m22m-tests/`; identity fixtures also use `t.TempDir`. Hardware/live opt-ins disabled and multicast opt-in empty. No real user identity was provisioned or read.

| Check | Result and evidence |
| --- | --- |
| Focused actual channel/root/UI tests | PASS: `go test -count=1 ./internal/nearbycontrol . ./internal/ui -run 'Test(NearbyControl\|OptionalControl\|Identity\|Provision\|Load\|Control\|Client\|Route\|TLS\|Describe)' -v`; channel 1.594s, root 1.207s, UI 0.119s. The narrower name filter excludes `TestNearbyIdentity*`; all eight identity tops run in the full suite below. |
| Full Go | PASS: `go test -p 1 -count=1 ./...`, exit 0, 75.378s elapsed; includes entire new package (2.667s), temporary DPAPI/store, actual root TLS helper, adapter lifecycle and actual stdio MCP/golden tests. |
| JavaScript | PASS: `node --test --test-reporter=tap` over existing 35 `*.test.cjs` files in UI/installer/sdk/CLI/tool; 334 pass, zero fail/skip, 3.021s. |
| Flutter | PASS: `flutter test --no-pub --reporter expanded`, exit 0, 136 tests; R01 negatives retained. |
| Affected vet | PASS: `go vet . ./internal/nearbycontrol ./internal/usersecret ./internal/extensions ./internal/resource`. |
| Independent source review | PASS for this narrow slice; no blocking defect found. Parent reviewed actual source/composition and final test output. |
| Preservation | PASS: ten original R01/maintainer hashes, unchanged four-tool schema SHA256 `B598EB1E3CDC0242CDACE0F756B1294781299CDD53B63DD26F3DCC4CA2C5068E`, three G adapter sources and box-pilot source (15 files). go.mod/go.sum/pubspec/lock and index unchanged; branch/HEAD unchanged. |
| Whitespace | PASS: `git -c core.safecrlf=false diff --check` and explicit newline/trailing-whitespace check of 18 new/current owned files before N; later added files checked separately. |
| Full native vet | FAIL, previously established six unsafe-pointer warnings; not a new M result or waived gate. Affected vet above is narrower. |
| Race detector | BLOCKED by existing CGO/compiler environment; no race-free claim. |
| Full app/release build, packaged desktop/console process, physical LAN/firewall/Android interoperability, hardware, deployed behavior | NOT RUN. No new dependencies or build permission requested. |

Security fixtures cover both successful keys, missing/replacement/expired/future/wrong-role/wrong-curve peers, bad ALPN/TLS1.2 downgrade, exact version/scope/nonce, duplicate fields and replay, malformed/oversized/incomplete frames, short writes, cancellation/timeout, expiry/late challenge, admission/Close, fresh owner and no plaintext retry. Route policy is tested with synthetic interface metadata and loopback sockets. Store fixtures cover restart persistence, four concurrent creators with one winner, malformed/corrupt/inaccessible files, key/pin/scalar mismatch, forbidden paths and no repair; no real secrets are used. Root tests prove default-off through poison dependencies and exercise actual temporary DPAPI plus TLS. Exit tests prove optional Close precedes existing WAN Stop/Exit and runs once.

Development failures kept visible: an early P-384 negative fixture accidentally retained its previous parent's public key and could not self-sign; corrected fixture, no production weakening. The first final parent test attempt was BLOCKED at Go cache access by the sandbox (UI subset passed but overall exit 1); normal approved cache access rerun and full suite above passed. A worker's final run was interrupted by an execution-credit limit; the parent executed and inspected the final tests. Neither incomplete attempt was counted as PASS.

The full existing Go suite includes its documented temporary MCP subprocess/test compilation and read-only native endpoint enumeration. It does not start capture, and is not entirely a mocked-native-provider suite. Fixture TLS proves this Go channel implementation, not Android, physical LAN or end-to-end legacy Nearby security.

## Isolated rollback

Before-M source checkpoints are outside the Go module at repository-root `build/m22m-baseline/`:

| File | Before M SHA256 | After M SHA256 |
| --- | --- | --- |
| main.go | `83595BA104EA5D68E1B3EBF58F1E8DFDD1E409508B8BB0448445D7890B6189DE` | `60BE41338980E5A8DEC73C35A38F3DAFB82D2A339E77E232139542ADD89C54D7` |
| launcher.go | `2DB78657806B3ADADE13A7801BBF3195662986D258C613FC42F757768EF48D87` | `FEF295C76CE635523F94C36F95ABC115D224BEDF6ACD5E155C32AAFA78CB1F9C` |

Review differences against those verified checkpoints and reverse only M's root option/startup/cleanup and launcher hook field/exit call together. Remove M-only new package/root/helper/tests and M-owned documentation entries as one unit. If later edits exist, preserve them through selective reversal; do not copy a checkpoint over mixed newer work or use repository-wide restore/reset. Keep L's shared DPAPI and every prior milestone. No real persisted new identity exists from this task; do not delete user profile files as a rollback. Re-run focused/full affected Go and `git diff --check`.

R03 remains open on legacy unauthenticated Nearby and R04 on existing ID/IP permission semantics. New-channel source containment does not upgrade old peers/grants. R17 production WAN, R20 broader issuer-scoped writes, remaining transport/Android conformance, native vet/race and P7 readiness are still open. Next smallest P2 proof is literal same-address replacement/restart conformance using only local fixtures; current wrong-key tests are not labelled as that exact-address test.
