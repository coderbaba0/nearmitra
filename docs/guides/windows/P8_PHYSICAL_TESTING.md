# P8 private Windows physical test guide

20 December 2026. This guide prepares an owner-operated trial of the current P8
Windows UI on two Windows laptops and the existing Android companion. The package
is an unsigned private test build, not an installer, release or certification.
Automated media fixtures do not establish physical interoperability. Record real
results below; an unperformed test is **NOT RUN**.

Use the newly supplied package after a source/UI update. An EXE already copied to
another laptop does not change when this repository is edited. The current P8
package includes the current20-screen presentation and existing supported native
Chat/files/WAN, Camera/Audio, resource, AI and system controls. The latest footer,
profile, stable WAN ordering and quiet Chat-loading fixes are included, together
with Chat performance/pairing notifications, contextual Back, confirmed WAN Chat
entry, the compact Camera toolbar and readable lower Logs cards. Broad IoT
integration and offline file/folder queuing remain excluded/deferred. Supported
minimum client canvas is
900x560 CSS pixels; Windows scaling, taskbar and window chrome reduce usable space.
Keep the earlier package separate if it is needed to reproduce an older result.

## Package and prerequisites

Extract the complete package into a stable local folder on each Windows 10/11
x64 laptop. Keep the supplied license and third-party notices with it.

| Item | Purpose |
| --- | --- |
| `NearMitra-P8-Test.exe` | Current desktop runtime with embedded P8 UI/assets; a test-only Go build overlay selects P8 by default without changing the production entry source |
| `Start-LAN-Test.cmd` | Starts that EXE with `--p8-home`; clears `NEARMITRA_FIREBASE_RTDB_URL` only for its child process |
| Supplied checksum manifest | Compare the package and EXE on both laptops with the builder's recorded hashes |
| This guide, license and notices | Operator instructions and retained provenance |

The receiving laptop needs no Go, Node, Flutter, source checkout or MCP executable
for these tests. Use an installed, supported Microsoft Edge browser; the existing
launcher also tries Chrome and the default browser. Calls/camera require browser
WebRTC/media support. This package does not install a browser, driver or codec.

Use each laptop's own Windows account/profile. This EXE reads and can update the
normal account's existing NearMitra settings/history; its folder is portable, its
profile is not isolated. `%APPDATA%\NearMitra` holds settings/history and retained
sent attachments; other existing preferences/diagnostics can use
`%LOCALAPPDATA%`. Received files use the configured destination, initially
`%USERPROFILE%\Downloads\NearMitra`. Fresh profiles generate their own device ID.
Do not copy profiles between laptops: that can duplicate identities and carry
private history, credentials and grants. Never bundle those folders, browser
profiles/session tickets, protected keys, provider secrets or private logs.

The launcher does not disable saved schedules/services or clear saved WAN
configuration. Clearing the environment variable removes an override; an existing
profile may retain its own WAN endpoint. Set the existing **WAN/Internet** control
OFF on each device for the LAN baseline, recording any setting you plan to restore.
Local operation needs no Firebase credentials. WebRTC uses its existing STUN
configuration, so this is not a claim of zero Internet traffic or offline media
validation. [WAN startup source](../../../transports/wan/wan_service.go)

No development-owner WAN endpoint, credentials or profile is included. A fresh
receiving laptop is therefore a LAN test target; WAN testing requires its own
valid separately configured backend. Existing saved configuration on that laptop
is retained. The presence of WAN controls is not proof that a WAN backend is
configured or that physical WAN interoperability has passed.

## Prepare and launch

1. Label the laptops **A** and **B**, and the phone **C**. Record their app names,
   versions and current LAN IPv4 addresses. Use distinct device names. Keep the
   phone's installed NearMitra app; no Android rebuild/update, permission expansion
   or secure-identity migration is part of this test.
2. Put the devices on the same trusted reachable LAN. Ethernet on a laptop and
   Wi-Fi on the phone can share a LAN; record the actual interfaces. A guest Wi-Fi
   network, access-point client isolation, VPN or separate subnet can prevent
   reachability despite similar network names. Do not call a LAN result Wi-Fi
   Direct or Direct P2P without separate evidence.
3. On each laptop, use the old application's tray **Exit** to close installed or
   older portable NearMitra copies. Closing only its window may leave it running.
   The single-instance mechanism can otherwise focus the older running owner;
   opening this package does not replace that owner. Do not stop unrelated apps.
4. Double-click `Start-LAN-Test.cmd`. Verify the new P8 Home appears. This build's
   ordinary launch also selects P8; use the supplied launcher for the LAN trial.
   If another owner or occupied port is reported, resolve that explicitly rather
   than launching more copies. Do not install this over the working production app.
5. Keep the phone foreground for initial discovery, consent and incoming calls.
   Start with low speaker volume; headphones or physical separation help avoid
   feedback when testing two nearby laptops.

Only permit microphone/camera access when intentionally testing it. Windows must
allow the relevant microphone/camera and desktop-app access, and the browser must
permit the local application. A denied, missing or busy input should be recorded
as such. Screen capture always requires the sharing user's browser picker; select
only a harmless window/tab/screen. Nothing needs to be captured to inspect Home,
Devices or Chat.

## Network and firewall

| Path | Existing contract |
| --- | --- |
| Nearby discovery | UDP `43888`, multicast `239.255.43.88` and LAN broadcasts |
| App hello, chat, files and media signaling | TCP `43889` |
| WebRTC media | Negotiated media paths; opening only the two fixed ports may not suffice |
| Local Windows UI | HTTP loopback `127.0.0.1:43880`; do not enter this address on the phone or expose it to the LAN |

The existing installer optionally creates inbound TCP and UDP rules scoped to
the exact application path, **Private** profile and **LocalSubnet** remote
addresses. Those are program rules, not fixed-port-only rules. This portable
package does not add firewall rules or request installer elevation.

If Windows prompts, allow the exact test EXE only on your trusted Private network.
If manual setup is needed, the owner can use **Windows Defender Firewall with
Advanced Security → Inbound Rules → New Rule → Custom** and create separate TCP
and UDP allow rules for the full path to `NearMitra-P8-Test.exe`, with remote
addresses **Local subnet** and the **Private** profile only. Keep the existing
installer's scope; a basic Allow app entry alone may have a broader remote scope.
An administrator may need to perform this step. Moving/renaming the EXE changes
the program path the rule applies to. Do not disable the firewall, enable Public
access or remove another installation's rules. No firewall commands are run by
this guide. [Existing rule source](../../../apps/windows/installer/native_windows.go)

## Join and select devices

1. In P8 Home/Devices, choose the **Nearby** app-device view and wait for the actual
   NearMitra peers. The **LAN** inventory can also contain routers/generic hosts;
   a listed host is not necessarily a NearMitra app or usable media target.
2. If a peer is missing, on Windows choose **Devices → Add Device** (or Home's Add
   device control). In **Add a Nearby device**, enter the other device's current
   LAN IPv4 address and choose **Pair device**. The address is just an example
   when shown as `192.168.1.24`; use the actual target address.
3. Manual pairing sends the existing discovery packet and requires a valid
   NearMitra TCP hello on `43889`. An open unrelated port is insufficient. Select
   the returned device and check the displayed name/operation before each action.
4. Repeat for A↔B, A↔C and B↔C. Three visible devices do not create a group session.
   If a device reconnects with a changed address, refresh and reselect it rather
   than assuming the previous IP still names that device.

Discovery, hello, matching names and declared app IDs are observations, not
cryptographic identity or a resource permission grant. These remain the existing
legacy Nearby contracts. [Connection and identity limits](NEARBY_CONNECTIONS.md)

Android also exposes QR/manual IP/MAC pairing. Its existing IP flow can probe
fallback `192.168.49.*` addresses; its success wording does not itself prove Wi-Fi
Direct or authentication. For an exact LAN fallback, use Windows **Add Device**
with the phone's observed address and verify the returned peer.

## Pairwise operations

Run one pair and one media session at a time. End calls, stop camera/recording and
wait for saving/cleanup before starting the next case. The current shared owners
reject overlapping call/camera/wireless operations. Group calls, three-party media,
simultaneous multi-camera, generic broadcast/view links and synchronized speakers
are planned. Layout tiles do not implement those engines.

- **Chat/files:** select the exact peer, open **Chat and Files**, send a unique
  harmless test message and a small text file. Confirm the receiver's actual
  message/file and compare file bytes by SHA-256. A local send/history row or socket
  write alone does not establish delivery. Repeat in the reverse direction.
- **Voice/video:** select the peer and use **Audio and Calls → Voice/Video** (or
  the selected-device action). The recipient answers explicitly. Verify both
  directions of sound/video, microphone mute, speaker controls and End. Use the
  explicit playback action if the browser blocks automatic playback. Missing
  microphone/camera hardware is a limitation, not a passing send test.
- **Camera:** in **Camera and Screen → Live View**, **This PC → Start Camera** is
  local camera plus microphone capture/preview. To view another device, choose
  that exact remote device and **Start Camera**; the remote owner approves capture.
  Verify the live source physically, then test switch/mute/torch only when the
  remote device supports them. HTTP acknowledgment of a request is not proof the
  remote hardware changed. Test a snapshot and a short recording only with owner
  consent; confirm the saved file through **Open Recordings Folder**, then Stop.
- **Screen:** first establish a video call. The sharing device chooses **Share
  Screen** and completes its own browser/OS picker. Verify a harmless changing
  window appears remotely; stop sharing, then End. **Other Device** does not open
  this PC's picker on the other owner's behalf. Windows↔phone screen directions
  depend on the installed companion's actual controls; record unavailable paths
  honestly. Do not infer them from the desktop-only fixture checks.
- **Optional wireless audio:** stop other media first. **Audio and Calls → Send PC
  Audio** or **Use Phone Mic** uses the separate existing owner and remote consent.
  Choose/refresh actual inputs/outputs explicitly. All-PC system audio needs an
  active Windows playback endpoint; the package installs no virtual audio driver.
- **Reconnect:** after all media is stopped, the owner can disconnect/reconnect
  the chosen network interface. Record offline/recovery timing, refresh/reselect
  and repeat a harmless chat. An observed reachable status is not a guarantee the
  next operation will succeed.

On Android, approve only the intended request; prefer **Allow Once** during this
trial. The existing companion can automatically respond when its saved media
permission and trusted declared ID or IP match. **Always Allow** saves both ID and
IP in the legacy store; do not treat it as authenticated pairing. Allow Once also
updates the existing stream-type permission, so it is not a complete settings
rollback. Previously trusted entries may suppress a new dialog. Keep changes
explicit and record them; do not add permanent trust to make a failed test pass.

## Manual results record

Leave the result blank until performed. Use **PASS**, **FAIL**, **BLOCKED** or
**NOT RUN**, with the actual observation and any missing direction/hardware.
For a two-way case, record each direction; partial success is not a two-way PASS.

| Trial context | Actual value |
| --- | --- |
| Date/time and operator | |
| Package/EXE SHA-256 | |
| Laptop A: Windows, browser, app name, interface/IP | |
| Laptop B: Windows, browser, app name, interface/IP | |
| Phone C: model, Android/app version, interface/IP | |
| WAN OFF confirmed / settings to restore | |
| Firewall/OS/browser permissions changed by owner | |

| Case | A↔B | A↔C | B↔C | Observation/evidence |
| --- | --- | --- | --- | --- |
| Discovery; exact device names and selection | | | | |
| Windows Add Device using actual target IP | | | | |
| Chat both initiating directions; receiver confirms | | | | |
| Small file both directions; matching SHA-256 | | | | |
| Voice both initiating directions; mute/End | | | | |
| Video both initiating directions; camera/End | | | | |
| Remote camera each supported direction; explicit consent/Stop | | | | |
| Snapshot/short recording saved and opened | | | | |
| Screen each supported direction; picker/Stop/End | | | | |
| Optional PC audio / phone mic; consent/Stop | | | | |
| Network disconnect/reconnect; correct peer; repeat chat | | | | |
| Final media stopped; capture indicators ended; tray Exit | | | | |

For Windows file comparison, run this in PowerShell on each endpoint, substituting
the sent/received path:

```powershell
Get-FileHash -Algorithm SHA256 -LiteralPath 'C:\actual\test-file.txt'
```

Compare that same file's hash, not a renamed/generated
replacement. For Android, use a hash function already available on the device or
return the received test file and compare it on Windows; document that the latter
checks the round trip. Do not add an Android dependency for this checklist.

| File/direction | Sender SHA-256 | Receiver/round-trip SHA-256 | Size/result |
| --- | --- | --- | --- |
| | | | |
| | | | |

If something fails, record the exact control, direction, app build, selected peer,
permission response and visible error. A blank/unknown metric is not a failure by
itself; a changing animation is not evidence of delivered media. Share only
redacted diagnostics/screenshots needed to reproduce the issue, excluding private
message content, files, credentials and browser bootstrap URLs/tickets.

At completion, stop capture/recording/sharing, End calls and use tray **Exit** on
each test desktop. Restore only settings you intentionally changed. Keep test
results separate from acceptance claims: current physical/deployed P8 gates remain
NOT RUN until recorded by the operator. Android secure identity/certificate work
remains deferred under DEV-041/044; testing the installed legacy app does not lift
that hold. [Deferred integration gates](../../development/P7_INDEPENDENT_CORE_ACCEPTANCE.md)
and [current Camera evidence](../../development/P8_CAMERA_ORIGINAL_REVIEW.md).
