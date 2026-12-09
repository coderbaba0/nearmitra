# P2 — Current implementation and verification

Updated 7 December 2026. **P2 overall IN_PROGRESS.** One current phase report; earlier lettered reports remain historical. Builds/live tests now authorized with fixed outputs. No install, dependency, commit, push or real credential migration.

## Current Windows follow-up — selected RFCOMM metadata

Maintainer explicitly deferred Android and authorized continuing Windows. **This bounded Windows source/build/runtime increment PASS; P2 overall is not complete.** No Android/profile/permission/dependency or MCP/adapter contract change.

- Root `--nearby-control-rfcomm-check` +explicit channel +approved server pin → `describeNearbyRFCOMM` → `DialRFCOMM` → `openWindowsRFCOMMWith` → shared stream ownership → unchanged strict-v1 `DescribeConn`. Address/channel and cached OS pairing select a route; TLS approved key proof authorizes the constant metadata exchange.
- Require a canonical nonzero48bit address/channel1–30 and exactly one cached paired local radio. Bind that radio's address with local client port0; never choose another radio after error, ambiguity or removal. Local-radio metadata iteration is capped16 plus at most one queued cleanup handle; all returned radio/find handles remain owned until cleanup. No inquiry, SDP, pairing/authentication API, listener, automatic fallback or startup connection was added. Windows/remote policy can still reject or display OS UI; hardware behavior is unverified.
- Existing serial and RFCOMM use one private stream lifecycle/eight-slot native limit,32KiB private buffers, one IO operation/direction,5s dial cap and1s Close wait. Native failures retain admission until confirmed cleanup. RFCOMM uses nonblocking synchronous Winsock calls, finite20ms select, exact native ABI, OS-thread-affine last-error lookup and serialized IO/Close. Partial sends finish the remaining private buffer without resending its prefix. No second transport protocol, registry or grant store.
- CLI returns safe reasons for no cached bond, ambiguous radio, busy/unfinished cleanup, timeout and cancellation; excludes raw addresses/provider details. Bluetooth UI still reports PnP presence only and makes no connection/readiness claim.

This increment supplies a client only. Neither the current Android companion nor the Windows app supplies its RFCOMM server counterpart; the existing Windows control listener remains TCP. A physical trial needs a separately compatible service. Loopback fixtures do not establish that counterpart or Android Bluetooth interoperability.

| Check | Current result |
| --- | --- |
| Focused root/strict-TLS/serial/RFCOMM and affected vet | **PASS**; independent native/portable/root review found no blocker. |
| Full `go test -p 1 -count=1 ./...`, offline/isolated/hardware flags0 | **PASS** exit0,68.251s,22tested packages. |
| Full JavaScript | **PASS345/36files**,2.457s TAP. Flutter unchanged; last136PASS retained, not redundantly rerun for this Windows-only slice. |
| Full vet/race | **FAIL6existing native warnings**, no new transport finding; race **BLOCKEDCGO0**, no compiler installed. |
| Fixed desktop/MCP builds | **PASS**0.981s; reused the two paths. MCP binary unchanged. |
| Actual rebuilt executable | **PASS6cases**: approved TCP metadata/wrong-pin denial; invalid serial, invalid RFCOMM address, channel257 overflow and missing-identity denial before native Bluetooth open. No implicit identity creation. |
| Actual built UI/IPC/MCP | **PASS** Workspace/Extensions/Agent/collision guard, WAN OFF, exact4tool schemas,4unchanged cached Workspace reads,0device-check requests/0unrequested actions. Owned PID9644 stopped after checks; closed-desktop unavailable and clean MCP EOF PASS. No graceful-tray-exit claim for this run. |
| Native tests | **PASS** mocked Bluetooth metadata/failures/cleanup/cancellation, radio ambiguity/bounds, partial-send/backpressure and actual public RFCOMM→strict-TLS approval/replacement. Real Winsock ABI/IO exercised with AF_INET loopback stand-ins, not Bluetooth. |
| Physical RFCOMM/COM/BLE, Android interoperability, two-machine LAN/Direct P2P | **NOT RUN**; Android implementation explicitly deferred. |

At this gate desktop SHA256 `C8DD3CA0D2B30E5CC7A07EEC983A9293E876B1593BEC1B14346C6F270B53C73F`; MCP `BFB1EE3D364A1239174FCD2027B1D9015C4EA438DB6ADCAE0D7BA1C580ADD666`. Single overwritten UI/evidence outputs remain `build/current/p2-ui.png` / `p2-live-evidence.json`; per-run source/test/CLI evidence and exact before-copies are at root `build/p2-rfcomm-baseline`. Real settings and installed/release binaries untouched. No physical Bluetooth proof is inferred from loopback.

Operator command, **NOT RUN against hardware**; requires the existing explicitly provisioned v1 identity and a peer serving the same approved TLS metadata profile:

```powershell
$approvedServerPin = 'replace-with-approved-64-hex-fingerprint'
Start-Process .\build\current\NearMitra.exe -WindowStyle Hidden -Wait `
  -ArgumentList @('--nearby-control-rfcomm-check=01:23:45:67:89:AB', '--nearby-control-channel=7', "--nearby-control-server-pin=$approvedServerPin") `
  -RedirectStandardOutput rfcomm-metadata.json -RedirectStandardError rfcomm-error.txt
```

Changed: root `nearby_control.go`/tests and new RFCOMM consumer/tests; transport serial/common owner plus new `stream.go`/tests, `rfcomm.go`, Windows/non-Windows providers and tests; Bluetooth tooltip/IoT test and existing QA check. This report and the three continuity files record the result. Exact owned inventory/rollback hashes are in root `build/p2-rfcomm-baseline/ownership.json`: reverse only matching owned hunks/new files, preserve previous serial/history/security work, rerun affected tests and reuse the same output paths. No worktree reset or credential/data rollback.

Remaining P2 gates stay open: deferred Android native identity/resource integration; no approved independent BLE GATT service/fixture; real transport/hardware and deployment checks; durable authenticated legacy migration. The plan permits independent safe work while these gates are blocked. Next independent Windows work is P3 config persistence preparation: a private writer port in the actual `saveUnsafe` path, preserving current JSON/locks/RAM-before-save/revocation and load behavior. Atomic replace/recovery/ACL and corruption policy require their own evidence; Go Rename/Win32 replacement must not be advertised as unconditional crash-safe atomicity. No P2/P7 waiver or UI/SDK advance.

## Previous follow-up — stored chat context and selected serial

**Source/regression/build/same-PC gates PASS; P2 remains incomplete.** No Android source, permission, certificate profile, dependency, MCP schema or adapter contract change.

- History refresh now uses the existing stored peer claim, direction and AI flag. An address is only the fallback for rows without a claim. Route changes can refresh that context; matching IDs in other contexts retain separate rows and reactions. Ambiguous ID-only actions fail before selecting a row. HTTP reactions resolve before TCP send and retain that resolved context for the saved update.
- Unambiguous legacy route-only incoming reactions remain compatible and unauthenticated. This exception and claimed sender IDs are not upgraded into key-based authority; R03/R20 migration is still open.
- Browser cache merge, transfer projection and WAN text/file updates preserve the same separation. Duplicate saved rows remain ambiguous without accumulating copies on each poll. Reaction, attachment, copy and forward actions reject known ID ambiguity. WAN delivery waiters belong to the exact WebRTC channel; a different channel or duplicate pending ID cannot consume/replace one. Existing wire messages are unchanged. This is correlation containment, not peer authentication or exactly-once delivery.
- Read/Clear Chat use the exact requested stored claim. A reused address, equal display name or a message ID equal to a peer ID cannot select another conversation. Address-only legacy rows stay stored and are not silently attributed to a new claim; explicit Clear All remains. Automatic recovery of previously overwritten history is not provided.
- A default-off, explicit Windows serial metadata check consumes `DialSerial` → `DescribeConn` → the existing strict-v1 mutual-TLS/challenge implementation. Only COM1–COM256, an explicit supported baud and fixed8N1 are accepted. COM is a route, never identity. No device enumeration, arbitrary commands, fallback, resource read, Android service or startup port open was added.
- Eight admitted opens/connections maximum; one native operation per direction and private32KiB buffers. Caller dial wait is at most5s, with the earlier context deadline respected. Close waits at most1s per call and reports pending cleanup. An uncooperative driver can outlive timeout; its slot, pinned buffer and OVERLAPPED remain owned until completion. Unconfirmed native Close retains admission. This can require process restart; timeout does not prove hardware stopped. Opening a selected device can have hardware-specific effects despite disabled DTR/RTS in this profile.
- Native review corrected asynchronous byte-count handling: issue with NULL count, obtain count through GetOverlappedResult even on immediate completion. The cached x/sys0.10 race wrappers dereference a NULL count, so the narrow pinned syscall uses kernel32 directly; no dependency upgrade. Actual temporary-file overlapped read/write/readback and mocked immediate/pending/cancel completion tests pass. Serial framing/driver behavior still needs hardware. [ReadFile contract](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-readfile), [cancellation lifetime](https://learn.microsoft.com/en-us/windows/win32/api/ioapiset/nf-ioapiset-cancelioex), [DCB](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-dcb).

| Current check | Result |
| --- | --- |
| `go test -p 1 -count=1 ./...`, offline/isolated app data/hardware flags0 | **PASS** exit0,73.162s; full package output at repository-root `build/p2-current-baseline/go-tests.txt`. |
| All JavaScript / Flutter regressions | **PASS345/36files**,2.254s; **PASS136**,14.308s (`flutter test --no-pub --reporter expanded`). |
| Focused chat/UI/transfer, serial/TLS/root and affected vet | **PASS**. New security tests first reproduced old ID-overwrite/selection failures; failed Clear fixture time comparisons were corrected without changing assertions. |
| Full `go vet -p 1 ./...` | **FAIL**, the same6 baseline unsafe-pointer findings in explorer.go, loopback.go and windowsaudio/native_windows.go. No new serial/TLS finding. |
| `go test -race ./internal/chat ./internal/nearbycontrol ./internal/nearbytransport` | **BLOCKED**, exit2: existing CGO_ENABLED=0/compiler environment; no compiler installed. |
| Desktop/MCP fixed-output builds | **PASS** exit0,1.154s; no versioned EXE/installer. |
| Actual current EXE / real built UI | **PASS**: approved TCP metadata, wrong pin denial, COM0 rejected before open; built-page collision guard causes0 requests/file opens; Workspace/Extensions/Agent render, WAN OFF, no capture. |
| Actual current MCP with desktop open/closed | **PASS** initialize/exact4tool schemas;4cached Workspace reads unchanged;0device-check requests/0unrequested UI actions; clean MCP EOF. Closed desktop returns unavailable. |
| Real COM/USB serial, RFCOMM, BLE, Android new-profile interop, two-machine LAN/Direct P2P | **NOT RUN**. No physical camera/microphone/scale or new device operation. |

The browser plugin still fails before initialization (`sandboxPolicy` metadata absent); the existing repository Edge/CDP QA fallback passed. Current evidence: `build/current/p2-live-evidence.json`, inspected `p2-ui.png`; root `build/p2-current-baseline/actual-exe-checks.json`. Desktop SHA256 `66D7AAD8F5E099B69973E29ADF28F8FEB7A76FB561C0224756B1EDBE1AEA76A2`; MCP unchanged `BFB1EE3D364A1239174FCD2027B1D9015C4EA438DB6ADCAE0D7BA1C580ADD666`. Only our isolated desktop PID14528 was terminated after zero-action checks; this run does not claim graceful tray shutdown. Earlier user-performed tray Exit evidence remains below. Installed/release binaries and real settings were untouched.

Removed only the resolved, reparse-checked task regression profile and QA Edge cache after all processes/tests ended; retained the small test logs, rollback copies and fixed binaries. Cleanup counts are recorded in root `build/p2-current-baseline/cleanup.json`.

New operator-only command, **NOT RUN against hardware** (Windows module directory; replace the approved peer fingerprint):

```powershell
$approvedServerPin = 'replace-with-approved-64-hex-fingerprint'
Start-Process .\build\current\NearMitra.exe -WindowStyle Hidden -Wait `
  -ArgumentList @('--nearby-control-serial-check=COM7', '--nearby-control-baud=115200', "--nearby-control-server-pin=$approvedServerPin") `
  -RedirectStandardOutput serial-metadata.json -RedirectStandardError serial-error.txt
```

It requires the already explicitly initialized v1 user identity and a peer serving the same strict TLS metadata profile at the selected framing. No ordinary serial sensor, generic Android companion or USB device compatibility is claimed. Metadata success establishes that exchange only.

Changed production: `internal/chat/history.go`, `internal/ui/server.go`, `internal/ui/window.go`, web `app.js`, `chat-routing.js`, `chat-transfers.js`; root `nearby_control.go` plus new `nearby_control_serial.go`; `internal/nearbycontrol/client.go`; new `internal/nearbytransport/{serial.go,conn.go,serial_windows.go,serial_other.go}`. Nine test files: history identity/scope, UI mutation scope, web chat-scope, root control/control-serial, control stream-client and transport serial/serial-Windows. QA: `tool/check_p2_current.cjs`. Continuity: this report and the three DEVELOPMENT files.

Rollback: repository-root `build/p2-current-baseline` holds before-copies/hashes for every changed pre-existing file and the final ownership inventory. Compare current hashes first; reverse only these owned hunks, remove only listed newly created files, then run affected suites and rebuild the same fixed output. Do not restore an entire mixed file blindly, reset the worktree or revert earlier R01/R02/P1/P2 changes. No history schema/location migration occurred; rollback reopens the collision/selection defects.

Next P2: bounded Windows RFCOMM provider/root metadata consumer using selected OS-paired address/channel, existing x/sys and serialized nonblocking Winsock calls; no native implementation yet. Read-only API review found Windows support without a new dependency, but no Android RFCOMM listener exists. BLE role/permission and Android strict-v1 certificate integration remain separate blocked decisions. Legacy claimed IDs/IP grants, durable authenticated issuer migration and new resource/data-plane authorization remain open. Do not enable a weaker certificate profile, add BC/Bluetooth permissions, jump to new UI/SDKs or label P2 complete.

RFCOMM resume notes: cached x/sys0.10 includes SockaddrBth and RFCOMM constants. Proposed endpoint is an explicit canonical48bit peer address and known channel1–30, no implicit SDP/inquiry/fallback; use nonblocking connect, finite readiness waits and SO_ERROR, then nonoverlapped WSARecv/WSASend. Do not use net.FileConn's unsupported Bluetooth address conversion or the cached AF_INET ConnectEx pointer. Serialize socket syscalls with Close and retain bounded ownership. Recheck selected local-radio/cache lookup ABI before implementation; OS bond metadata never supplies NearMitra authority and no absence-of-OS-prompts guarantee was established. [Bluetooth connection contract](https://learn.microsoft.com/en-us/windows/win32/bluetooth/bluetooth-and-connect), [socket-close concurrency](https://learn.microsoft.com/en-us/windows/win32/api/winsock2/nf-winsock2-closesocket), [cached device lookup](https://learn.microsoft.com/en-us/windows/win32/api/bluetoothapis/nf-bluetoothapis-bluetoothgetdeviceinfo).

Maintainer decision: **“Android वाला हिस्सा अभी रोककर Windows का काम जारी रखो”**. Android native-profile/library/permission integration is explicitly deferred. Continue the independent Windows RFCOMM slice; no Android certificate/profile change or repeated approval request is implied.

## Implemented

- Retained the default-off mutually authenticated TLS metadata channel, separate DPAPI identity namespace, exact key/scope/expiry, replay/replacement protection and detached permission lists. No old ID/IP grant promotion or resource export.
- Chat/file confirmation probes actual payload port43889 and matches selected ID, Internet ID, IP, advertised port, generation and online state. Observed alias/port A→B→A advances the existing generation; delayed probes cannot overwrite newer selection. General custom-port discovery remains supported. Legacy hello/payload are still separate plaintext sockets, not authenticated identity.
- WAN restart respects saved OFF despite configured backend. Invalid/unreadable preferences fail closed without rewriting; absent settings preserve existing configured-default/env behavior. Explicit disable saves OFF; normal Shutdown preserves ON/OFF. Root/tray use Shutdown. Production Firebase configuration/rules untouched.
- Bluetooth chip explicitly reports Windows PnP presence and unsupported native RFCOMM/GATT communication.

## Verification

| Check | Result |
| --- | --- |
| Final full Go `go test -p 1 -count=1 ./...` | PASS exit0/70.872s, including final Shutdown/root integration. |
| JavaScript35files / Flutter `test --no-pub` | PASS336 / PASS136. |
| Focused route/WAN regressions | Expected RED reproduced, then PASS: exact port, stale/ABA metadata, offline recovery, OFF/ON restart, invalid settings, idempotent/no-write Shutdown. |
| Affected vet, independent source review, diff-check | PASS. Full native vet six existing warnings/race environment remain FAIL/BLOCKED. |
| Actual built GUI EXE | PASS: three temporary DPAPI identities, repeat init refused without mutation, redirected maintenance output works; approved mutual keys succeed, wrong keys/expired grant fail with empty success output. Desktop survives grant expiry. |
| Actual desktop + built MCP | PASS: anonymous API401, WAN OFF, initialize, exact four-tool schemas, all tools/call; four cached Workspace reads unchanged except read timestamps; idle audio/no replay. |
| Real built UI in Edge | PASS: Workspace, Extensions, Agent saved context and Bluetooth wording. Zero Check devices requests/unrequested actions. |
| Actual tray Exit / closed desktop MCP | User performed Exit; recorded PID gone and WAN OFF retained. PASS: saved tools return desktop unavailable; normal MCP EOF and owned-child cleanup. |

In-app Browser tool initialization was blocked by environment metadata; used existing local Edge/CDP approach without installation. Two bounded automatic tray attempts failed (helper pointer conversion, then menu availability); manual Exit plus process/state verification completed the check. No forced desktop termination.

Same-PC evidence only. Physical phone reconnect/chat/file/battery, two-machine LAN, Direct P2P, camera/microphone/scale and native Bluetooth/BLE/USB communication: **NOT RUN**. Earlier physical failures retained in original reports.

## Outputs and repeat

Fixed `build/current/NearMitra.exe` and `NearMitra-MCP.exe`; one overwritten `p2-ui.png` and `p2-live-evidence.json` (includes binary hashes). Test profiles/control evidence: repository-root `build/p2-live`. Real settings and installed/release/installer binaries untouched. Test desktop/children closed. Removed only owned regression profiles/Edge cache:363files/20,418,086bytes; source checkpoints and fixed outputs retained.

Build offline with existing toolchain: `go build -ldflags='-H windowsgui -s -w' -o build/current/NearMitra.exe .` and `go build -ldflags='-s -w' -o build/current/NearMitra-MCP.exe ./cmd/nearmitra-mcp`. Necessary desktop rebuild replaced the same path; no version/timestamp copies or installer.

Launch an isolated desktop explicitly; set `NEARMITRA_P2_PROFILE` to its repository-root `build/p2-live/desktop` and `NEARMITRA_P2_DESKTOP_PID` to its actual PID. Run `node tool/check_p2_current.cjs desktop`, then after tray Exit run `node tool/check_p2_current.cjs closed`. The tool verifies executable/listener ownership and never starts desktop or device reads.

## Remaining

- **Android authenticated resource path:** implementation pending; installed companion remains compatible legacy. Native key/certificate compatibility and explicit resource/session permissions required before new routing.
- **RFCOMM/BLE GATT:** communication absent. Selected Windows serial metadata source/mock path now exists as described above; physical/Android serial compatibility is unverified. Android declares BLUETOOTH/CONNECT but not SCAN/ADVERTISE; no permission added here. Presence is not communication.
- **Legacy migration/history:** stored-context writes/reactions/query/clear and browser collisions contained above; real ID/IP grants and cryptographic issuer migration remain OPEN with P3/P4. No automatic conversion or recovery of previously overwritten rows.
- **WAN/native deployment:** real backend trust/rules, broad worker lifecycle, full native vet/race and physical route validation remain open.

No P2 completion/P7 waiver; P3/UI/SDK implementation did not advance.

## Next security-profile decision

Android API29+ can generate a non-exportable P-256 key and use TLS1.3 without a dependency. Its native generated certificate does not guarantee the KeyUsage/both-EKU extensions required by current Go v1; the inspected AOSP API29 generator omits them. This is a concrete compatibility gap, not unavailable cryptography. [Android key API](https://developer.android.com/reference/android/security/keystore/KeyGenParameterSpec), [AOSP generator](https://android.googlesource.com/platform/prebuilts/fullsdk/sources/android-29/+/refs/heads/main/android/security/keystore/AndroidKeyStoreKeyPairGeneratorSpi.java), [TLS support](https://developer.android.com/reference/javax/net/ssl/SSLSocket).

The earlier native-certificate profile proposal is **not approved**. Maintainer requested certificate-library review first. Current recommendation: an Android-only BC PKIX integration that preserves v1, with native Android Keystore signing. No profile, dependency or permission added.

### Certificate-library review — 7 December

| Option | Finding |
| --- | --- |
| **BC PKIX regular1.87** | Preferred candidate: X.509v3 builder supplies exact required KU/EKU; explicit SHA256withECDSA JCA signer uses a private-key handle without exporting it. Official stable11November2026; exclude snapshots. Published chain is bcpkix→bcutil→bcprov, all same version/flavour; no BC TLS provider needed. [Tagged signer](https://raw.githubusercontent.com/bcgit/bc-java/r1rv87/pkix/src/main/java/org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java), [published dependency metadata](https://central.sonatype.com/artifact/org.bouncycastle/bcpkix-jdk18on), [release/security fixes](https://www.bouncycastle.org/resources/new-release-bouncy-castle-java-1-87/). |
| BC LTS2.73.14 | Valid secondary candidate; vendor general updates through2027/security through2028. Exact LTS Android/API/packaging tests not run; no assumed size advantage. [Vendor](https://www.bouncycastle.org/download/bouncy-castle-java-lts/). |
| OkHttp TLS HeldCertificate / Conscrypt | Reviewed public HeldCertificate builder lacks required KU/EKU controls; Conscrypt supplies TLS/JCA primitives rather than the needed certificate builder. Neither is a drop-in solution. [OkHttp source](https://raw.githubusercontent.com/square/okhttp/master/okhttp-tls/src/main/kotlin/okhttp3/tls/HeldCertificate.kt), [Conscrypt](https://github.com/google/conscrypt). |

Use BC for certificate structure only; leave signing with Android's JCA/Keystore. Do not force `setProvider("BC")`, replace/register a global provider, export keys or add bctls. Regular BC uses a permissive MIT-style licence requiring notice retention, not FIPS certification. [Android guidance](https://developer.android.com/privacy-and-security/cryptography), [licence](https://www.bouncycastle.org/about/license/).

**Review proof PASS:** existing cached BC1.79 only, no download or project dependency change. Disposable desktop JCA opaque-key fixture made4 signatures and0 private-key encoding calls. Four public DER files passed Java signature/validity checks; a virtual Go overlay invoked the actual unchanged v1 validator: valid accepted, missing usages/server-only EKU/extra usage rejected (1top/4subtests PASS1.656s). Sources/evidence: repository-root `build/p2-cert-review`; no real module test/source created. Setup cache-access/argument errors were corrected before the passing run. This proves builder/provider-dispatch mechanics, **not1.87 execution, Android Keystore/hardware, SSL key-manager interoperability or APK packaging**.

Cached1.79's three JARs total10,415,881bytes; this is not1.87 or APK-size evidence. App release minify/shrink is OFF; measure actual APK/DEX delta after approved exact-version integration. `jdk18on` means Java8+, not Java18; review one flavour's D8 compatibility and dependency conflicts before adoption. No new Windows/Go dependency. Vendor advisories reviewed; no vulnerability-free claim.

Next acceptance before use: exact-version dependency integrity/graph/licence notice; Android new-alias provision/sign/cert-chain readback with no key export or silent regeneration; generated DER accepted by unchanged Go v1; mutual TLS and failed/expired/replaced keys/cancellation; debug/release packaging and size. Actual OEM/device checks remain NOT RUN. Library addition requires explicit approval; certificate generation itself requires no new Bluetooth permission.

**Maintainer decision: “अभी dependency मत जोड़ो”.** No BC or other dependency will be added/downloaded now. Android certificate integration stays pending; this does not approve the earlier native-profile alternative or Bluetooth permissions. Existing v1 and completed features remain unchanged.

Review changed only this phase/continuity documentation; Android/Gradle/Go production and fixed EXEs unchanged. Removed11owned compiled/profile files92,043bytes; retained8small fixture-source/public-DER/evidence files9,509bytes. Focused overlay proof and diff/preservation checks PASS; full regression/build suites not redundantly rerun for a review with no production change.

Transport proposal: start RFCOMM with already OS-paired peers (OS pairing still grants no NearMitra trust); Windows BLE central/Android GATT peripheral needs narrowly scoped ADVERTISE on31+ and ADMIN pre31, with existing CONNECT. No SCAN unless actually scanning. Runtime access only after explicit opt-in. USB serial needs a separately specified external-device/payload profile. [Android permission requirements](https://developer.android.com/develop/connectivity/bluetooth/bt-permissions). New certificate profile/permission additions await the consolidated maintainer decision; no change made implicitly.

## Changes and rollback

Production: network `presence.go` / `discovery.go`, WAN `wan_service.go`, main/tray Shutdown call sites and web `app.js` Bluetooth label. Tests: network `identity_route_baseline_test.go` / `presence_test.go`, new WAN `startup_test.go`, web `iot.test.cjs`. QA: new `tool/check_p2_current.cjs`.

Nine pre-edit copies +before/after hashes: repository-root `build/p2-review-baseline/ownership.json`. Reverse only these owned hunks/two new files after comparing current hashes; preserve later mixed edits, earlier milestones and user data. No global restore/reset. Re-run affected tests and rebuild same output. Rollback reopens the route/WAN defects.
