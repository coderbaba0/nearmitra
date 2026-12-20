# Windows Nearby connection reliability — Milestone 14

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

This is a Windows-only change. The installed Android companion and wire protocol
are unchanged. Extension Center, Agent Connections, Resource Workspace and all
four existing MCP tools retain their contracts.

## Active paths and what they establish

| Path | Active code | Evidence and limits |
| --- | --- | --- |
| Discovery | `internal/network/discovery.go`: `sendBeacon`, `handleBeacon`, `listenMulticast`, `listenBroadcast` | UDP 43888 multicast `239.255.43.88`, global and per-adapter broadcasts. A received advertisement establishes discovery, not a successful operation or Wi-Fi Direct. Beacons run every 5 seconds. |
| Manual IP | `DiscoveryService.ManualPair`; `internal/ui/server.go`: `handleManualPair` (`/api/manual-pair`) | Sends the existing discovery packet, connects TCP 43889 and now requires a complete valid NearMitra hello. An open port alone no longer creates a synthetic online `manual_IP` peer. |
| Hello/presence | `internal/network/presence.go`: `exchangePeerHello`, `probeNearbyPeer`, `registerPeerHello`, `refreshPeerPresence` | Reads fragmented JSON with an 8192-byte bound and 1.5-second deadline. Quiet peers are probed after 8 seconds; 5-second cleanup expires presence after 25 seconds without a fresh beacon/valid probe. These are observations, not guarantees of future delivery. |
| Identity | `DiscoveryService.RegisterPeer`, `handleBeacon`, `releaseOtherIdentityAtIP`, `markPeerObserved` | App `sender_id`/`id`, optionally linked to `internet_device_id`; IP remains a route. DiscoverySession changes on observed disconnect/reconnect or address change. IDs are declared by peers, not cryptographic authentication. |
| Chat | `internal/ui/server.go`: `handleChatSend` → `nearbyRecipient` → `transfer.SendTextMessage` → `sendJSONHeaderOnly` | Resolves the chosen identity to its current address; does not fall back to its cached address. Confirmation uses the existing TCP hello before sending message bytes. |
| Files | `handleSendFile`, `handleSendFileUpload`, `handleSendFolder` → `sendChatAttachment` → `transfer.SendFile`/`SendFolder`; receive: `TransferServer.handleConnection` → `receiveFileStream` | New UI requests carry the selected peer ID as well as the route IP, including dropped batches. Selection is rechecked after a native picker/upload. Existing bare-IP clients still explicitly address the currently discovered occupant; they cannot claim an old identity. Incoming files retain the sender identity and are saved before success is acknowledged. |
| Delivery/route | `internal/transfer/client.go`: `ConfirmTransferPeer` caller, `awaitDelivery`; `internal/transfer/server.go`: successful file receive | `[NearbyRoute]` records operation/message ID, actual socket local/remote addresses and `receiver_acknowledged`, `written_unconfirmed` or `saved`. It contains no message text or file bytes. An ACK is stronger than socket write success. No ACK does not establish delivery. |
| UI routing/history | `internal/ui/web/chat-routing.js`: `resolve`, `matches`, `presenceLabel`; `app.js`: peer cards, chat header, file actions | Stable identities do not merge/reroute merely because IPs match. Unattributable old address-only history is not assigned to a new stable identity. Existing stable LAN/WAN identity links remain usable. |
| Battery/MCP | `resource_workspace_handlers.go`: `handleResourceCheck`; `transfer/telemetry.go`: `RequestPhoneTelemetryContext`; `cmd/nearmitra-mcp/main.go`: `get_windows_resource_workspace` | One explicit Check devices uses the existing owner-approved `sensor_request` (90-second bound). Workspace retains battery only. MCP reads the saved desktop snapshot through existing same-user named-pipe IPC; it does not request another reading. |

The existing router diagnostics include default/placeholder SSID, gateway and speed
values in `internal/network/radar.go`; they are **not** used as route evidence here.
Older static speed/encryption panels also do not establish encryption or throughput
for the raw TCP path traced here.
An IP/subnet or a generic WebRTC connection alone does not prove Wi-Fi Direct.
Hello is a separate TCP exchange before transfer, not an atomic authenticated
binding to the later transfer socket; spoofing and a change between those sockets
remain protocol limitations. This patch does not claim to solve authentication.

## Fixes and visible behavior

The source audit reproduced unsafe address reuse in focused tests: both registration
paths reused the old Peer object and changed its ID, potentially retaining its WAN
identity, AI permission flag and compute metadata. They now allocate a fresh object
for a different identity and release the old address binding. Old persisted chat is
left under its original identity.

Late periodic probe results cannot restore a previous address after a route/session
change. Chat rejects missing/disconnected identities instead of sending to a stale
cached IP. Chat/file sends confirm the selected declared identity with hello before
sending payload. Dropped multi-file batches preserve the initially selected ID.

Nearby AI grants require an app identity: old IP/manual-IP grants cannot authorize
a new DHCP occupant. Existing identity grants work; revocations, including legacy
address denials, still override grants. No setting is automatically migrated or
granted. Re-enable access explicitly for the displayed device identity when needed.

In the left connection selector, **App peers** lists NearMitra peers. Cards/header
distinguish **Discovered (reachability unconfirmed)**, **Reachable (TCP hello)** and
offline/disconnected observations. Recent reachability is mutable, not a permanent
connected promise. Generic LAN hosts are described as discovered rather than an
invented live ping. The old unconditional “Direct P2P”/“P2P Ready” claims are removed
from these connection views. Nearby TCP is shown without claiming LAN versus Direct
P2P when the app has no authoritative transport classification. Route evidence for
the physical LAN trial is recorded separately below.

## Physical evidence — 2026-12-05

Artifacts are under `build/nearby-connections/`: `evidence.json`, `route-log.txt`
and `ui-*.json`/`ui-*.png`. Generated evidence is local, not committed fixture input.

Phone: installed **SM-M045F**, discovery ID `1cd5f0a842eea9f55007`, declared stable
identity `2f1aa13e-b91b-4e90-b2cf-740674ece307`, address `192.168.1.8`.
Windows: `192.168.1.2`, physical Realtek Ethernet adapter. Native adapter inspection
reported the Realtek USB Wi-Fi adapter disconnected with software radio off.
Accordingly this is **PC Ethernet ↔ phone Wi-Fi on the local LAN**, not a claim
that both devices used Wi-Fi. The owner confirmed phone Wi-Fi and operated it.
NearMitra WAN was explicitly disabled during each transfer/check phase (startup
can restore its normal enabled state, so the harness asserts it before each phase).

Initial baseline: discovery and matching hello passed; a test chat and 40-byte
`baseline-test.txt` were receiver-acknowledged on TCP from `192.168.1.2` to
`192.168.1.8:43889`. Combined chat/file elapsed time was 634 ms. The owner confirmed
the chat. A 245,524-byte JPEG test attachment subsequently arrived from the phone
and was saved with `Delivered` status. Only byte count/hash were inspected, not its
image content. The first operator response described a text message as a file;
the later attachment is the actual received-file evidence.

Reconnect and saved-battery evidence is recorded in the completed validation table
below. Strict PC Wi-Fi ↔ phone Wi-Fi and Direct P2P are separate cases; neither may
be inferred from these LAN socket addresses.

| Case | Actual observation |
| --- | --- |
| Baseline LAN, WAN off | Matching discovery/hello; chat and 40-byte PC file receiver-acknowledged; 245,524-byte phone JPEG saved and delivered. Owner confirmed chat. |
| Phone Wi-Fi off | Peer became `disconnected`; built UI showed Offline and queued-message wording. No alternate phone identity or invented connected route. |
| Phone Wi-Fi reconnected, same running desktop | Same discovery/stable identity and address returned. One matching peer, no duplicate. Reconnect chat and 41-byte PC file receiver-acknowledged. Owner confirmed chat. A second phone attachment (16,095 bytes) was saved and delivered. |
| Recovery timing | First Windows online observation `12:22:24.437Z`; first successful hello `12:22:24.624Z`: **187 ms**. First online observation → chat ACK: **421 ms**. Chat request → ACK itself: **109 ms**. Watch → hello: 44.019 seconds, including operator delay. Exact phone Wi-Fi association → first operation is **not measurable** with the current interface. |
| Final-source smoke | After the Wi-Fi cycle, restarted the final build containing the final reachability-refresh and legacy-history guards; another real chat was acknowledged in 294 ms. UI showed **Reachable (TCP hello)**, one matching peer and route unverified. Binary hash is in `evidence.json.final_source`. |
| First battery attempt | Built Check devices returned `failed`, permission unknown, in about 62 ms; no reading was accepted. Saved in `battery-first-failure.json`. The safe Workspace reason did not establish the exact cause. The companion source requires foreground focus; this was not assumed to prove the failure cause. Two MCP reads returned that same saved failure without another check. |
| Approved battery retry after reconnect | Owner confirmed NearMitra was foreground and approved sharing. Actual built UI **IoT → Resource Workspace → Live Resources → SM-M045F → Check devices** made exactly **one** POST. Battery **29%**, not charging, observed at `2026-12-05T18:04:04.1547907+05:30`; permission `shared_response`, not a durable grant. Screenshot `ui-battery.png` and DOM/network evidence `ui-battery.json`. |
| Actual MCP after approval | Real stdio initialize, tools/list (the same four tool names), then two `get_windows_resource_workspace` calls. Both matched the UI's saved 29% value, exact observation time and same declared peer identity. Workflow ID stayed 2 and extra device-check log count stayed **0**. IPC is a snapshot reader; the provider has no sensor request call. No second phone approval/request was made by MCP. |
| Strict both-devices-on-Wi-Fi | **NOT RUN**; PC used Ethernet and its Wi-Fi was off. Native `adapter-evidence.json` records the Ethernet `/24` on-link route with next hop `0.0.0.0`. |
| Direct P2P / Wi-Fi Direct | **NOT RUN**; no established Wi-Fi Direct group or authoritative Direct P2P route in this setup. The LAN trial does not verify it. |
| Physical DHCP reassignment to another device | **NOT RUN**; deterministic identity/route/permission/history tests cover the replacement logic. |

Initial bounded offline/reconnect watches expired while waiting for operator action;
they are not counted as failed physical reconnects. Successful watches and timestamps
are retained separately. Screenshots: `ui-disconnected.png`, `ui-reconnected.png`,
`ui-final-source.png`; corresponding JSON contains the exact rendered status text.

All Go packages passed, **233 JavaScript/SDK/CLI tests passed**, desktop and MCP
Windows builds passed, and `git diff --check` returned 0 (existing LF/CRLF warnings
only). This includes the preserved Extension Center, Agent Connections, replay,
chat/file and MCP regression suites. No Android code/protocol changes or IoT/new
agent features were added. Phone battery is a received snapshot, not continuous
monitoring or a guarantee of current charge.

After testing, the prior desktop executable
`build/agent-connections/NearMitra.exe` and its prior WAN-enabled state were restored;
`restored.json` records verification. Phone Wi-Fi was restored by the operator.
The new build to launch is `build/nearby-connections/NearMitra.exe`, with the sibling
`NearMitra-MCP.exe`. Close the other desktop first. Saved Workspace observations
are desktop-process state: restoring/restarting a desktop does not carry this test's
29% snapshot into the replacement process; request a fresh approved reading there.

## Automated checks and reproduction

From `nearmitra-windows-app/`:

```powershell
go test ./internal/... ./cmd/...
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
go build -ldflags='-H windowsgui -s -w' -o build/nearby-connections/NearMitra.exe .
go build -o build/nearby-connections/NearMitra-MCP.exe ./cmd/nearmitra-mcp
git diff --check
```

Use the existing toolchain in `go.mod`; no installation or Android changes needed.
Close the other desktop before launching `build/nearby-connections/NearMitra.exe`.
Select **App peers** or **Nearby** → SM-M045F. **Connect IP** exercises the hello
path. Use the existing chat attachment button or drag/drop for a file. For battery,
open **IoT → Resource Workspace → Live Resources → select SM-M045F → Check devices**,
and approve the existing phone sensor dialog. Do not start camera/audio for this test.

`tool/check_nearby_connections.cjs` is an opt-in real-peer evidence harness, with
the test peer's IDs declared at its top. Explicit stages are `baseline`,
`received-baseline`, `offline`, `reconnect`, `received-reconnect`, `battery`.
The desktop must already be running with WAN off. The script does not operate
phone Wi-Fi, approve a dialog or install anything. `baseline`/`reconnect` send only
the labeled test chat and small generated text file; received-file checks inspect
the owner-sent attachment's size/hash. `final-source` sends one final-build chat
and checks the resulting reachability observation. `battery` is a direct-handler
alternative; the actual completed test used `node tool/check_nearby_ui.cjs battery`
to select the phone and click the real button, followed by
`node tool/check_nearby_connections.cjs battery-saved` to compare two MCP reads.
`mcp-current` verifies the saved unsuccessful attempt without retrying it.
`tool/check_nearby_ui.cjs <label>` captures the
served built UI using the existing installed Edge runtime (browser connector was
unavailable in this session). Use label `disconnected` for its offline assertion.

Tests cover new identity at a reused IP through TCP/UDP registration, stale probes,
matching/mismatched transfer confirmation, disconnected/stale chat routes, preserved
identity grants and revocation, history isolation, and initial peer selection during
multi-file upload. Existing chat/file, extensions, agents, replay and MCP regressions
are included in the full commands above.

## Files changed in this milestone

- `internal/models/models.go`: additive discovery/reachability observations.
- `internal/network/discovery.go`, `presence.go`, new `nearby_identity_test.go`:
  identity-safe registration, real manual hello, stale-probe guard and send confirmation.
- `internal/ai/access.go`, `access_test.go`: address-only grants cannot follow DHCP.
- `internal/transfer/client.go`, `server.go`: identity preflight and operation-level route logs.
- `internal/ui/nearby_connection.go`, `nearby_connection_test.go` (new), `server.go`,
  `chat_forward.go`: identity-first chat/file recipients.
- `internal/ui/web/chat-routing.js`, `app.js`, `index.html`,
  `nearby-connection.test.cjs` (new), `drag-drop.test.cjs`: evidence labels,
  history isolation and identity-preserving attachment requests.
- `tool/check_nearby_connections.cjs`, `tool/check_nearby_ui.cjs` (new): opt-in live evidence.
- This document. All earlier uncommitted work is preserved.
