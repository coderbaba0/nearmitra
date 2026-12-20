# P8 native Chat, WAN and received-file integration

## Subsequent Chat/WAN refinement accepted

19 December 2026. Chat now shows actual pending list/thread loaders on entry,
re-entry and notification-target resolution; cached rows/drafts stay retained.
Conversation menus sit inside their cards. Online labels/checks are concise
reachability observations, not verified identity. Explicit saved raster-photo/
video clicks request Windows default-app Open through exact private message/path
fences; ordinary attachments retain review and no old UI or embedded fetch opens.

The shared WAN settings control sits left of search. Home shows On/Off plus
separate saved peers/Public Radar, reviewed requests and same-owner saved removal.
Configured first-use WAN defaults remain ON; existing saved OFF and unconfigured
service remain respected. Opening a page/settings dialog never enables or pairs.
Footer rates use actual LAN payload measurements/WAN byte-time deltas, with stable
laptop slots. Passive Windows default-route metadata provides standardized system
uplink type; it does not prove a selected peer's route. Protection is scoped:
LAN chat/files plain TCP, WAN DTLS and actual observed cipher when available;
separate media/IPC/TLS-adapter protection is never generalized into universal E2E.

Final2,385 web tests/150files PASS (4.888s,0fail/skip);13 isolated browser groups
PASS with317 frozen assets,10screenshots, both themes/two short laptop-DPR sizes,
prior-page header smoke, exact media/request/removal effects and one shared feed.
29 focused Home status checks plus four asset checks per approved exact1.26.12/
minimum1.25.0 PASS. Real header/footer clipping and green-tick cascade findings
were corrected and reverified. Earlier fixture/preparation failures are retained.
Same owned preview is running with all317 served source assets verified.

Core/default UI, production/test bundles, private settings/data, module/SDK/license
provenance and Git history are preserved. Hosted CI NOT RUN; historical8/8 and all
physical Android/two-laptop/WAN/deployed/external-client/screen-reader/deferred
integration requirements retain their actual scope. Forced-color text/labels and
focus were checked, not universal icon/assistive-technology certification. No IoT,
cleanup, portable package, dependency/permission, publication, release or P9.

Details, limits and rollback: [Chat/WAN refinement](P8_CHAT_WAN_POLISH.md).
Earlier entries below retain their historical source/checkpoint epochs.

19 December 2026. IMPLEMENTED; SCOPED LOCAL VALIDATION PASS after accepted
Original20 Notifications. The
maintainer authorizes existing advanced Chat, WAN, media shortcuts and received
files. IoT is explicitly excluded. This is Windows presentation/controller
integration over existing authenticated contracts, without a new backend,
permission, dependency, resource authority or hidden legacy document.

## Completed native Chat controls

Forward uses exact saved-message and recipient references; Nearby delegates
`/api/chat/forward`. Saved attachments and the global received-directory catalog
use the existing recents/Open/Show in Folder APIs. An explicit review binds each
native Open/Reveal request. HTTP200 for Open means launch requested: the backend
does not prove successful external application startup. A catalog is global to
the receive directory and never presented as selected-peer provenance.

Outbox exposes the actual currently loaded Queued/Sending/Failed/uncertain records.
Only Queued text can be explicitly sent again. Sending, failed and uncertain work
is never silently replayed. Share Link uses the SAME Chat send owner and preserves
a separate main-composer draft and reply. Camera/Call shortcuts capture the exact
Nearby target and open existing P8 Camera/Audio modules without starting capture.
Copy remains unchanged. No file is opened, message sent, picker shown or provider
started by rendering a page, widget, schema, layout or dialog.

The native controls use opaque IDs in public projections. Private paths, message
bindings and drafts stay inside current owners; they are excluded from layouts,
exports and logs. Auth denial removes UI authority before slow body cleanup;
actual pending work remains retained until return. UI checks cannot repair the
existing backend's lack of atomic file-identity/path CAS.

## Native WAN implementation

A single explicit data-only WebRTC owner reuses the existing WAN session APIs,
ordered `nearmitra_wan_dc`, handshake/delivery acknowledgements, text/reply/control
messages and64KiB file chunks. It does not instantiate the old `app.js`, media
capture, another SignalFeed, a second history store or automatic reconnect/send.
The WAN dialog controls existing enable/visibility, private pairing codes, exact
public-peer requests and pending-request acceptance. Native incoming session
checks/listening and acceptance are explicit. Cache metadata shares the existing
Home feed; no per-widget timer is introduced.

Outgoing history/cache saving precedes peer bytes. Negotiated receiver ACK follows
actual received text/file saving. Channel send without negotiated ACK is not
receiver persistence proof; final-save or lost-response failures remain uncertain.
Per-channel session/peer/generation, serial signaling, candidate deduplication and
actual request/body/File read ownership prevent successor adoption after Stop.

Folder uploads reuse the existing ZIP wire container. A dependency-free stored
ZIP64 builder validates the same local folder manifest, preserves UTF8 names and
uses original File parts. Its independent Python standard-library ZIP decoder
fixture verifies entries and CRC; this is functional interoperability evidence,
not physical Android certification or a browser memory bound.

WAN receive buffering remains RAM-backed under the existing decimal10GB transfer
policy. That policy is not a process RAM cap. No new streaming backend, smaller
silent transfer quota, negotiated Pause, authenticated legacy peer identity,
remote/durable revocation guarantee or universal multi-peer lease is invented.

## Executed evidence and pending gates

Evidence root: `build/p8-home-preview-20261215` (existing owned root).

- Notifications: `notifications-final-result.json`, accepted307-asset epoch.
- Native baseline/rollback input: `native-chat-before.json`.
- WAN integration beforetexts: `wan-integration-before.json`.
- Reproduced native shortcut self-busy and Chat denial-order failures retain RED
  receipts; corrected controller/interaction checks pass.
- Native Chat: `native-chat-node-accepted.json`2,199 tests and
  `browser-native-chat-2026-12-19T08-18-12-879Z/result.json`15 real-browser groups
  pass. Both themes, three laptop/DPR viewports, reviews, exact actions, privacy,
  pending cleanup, unchanged Copy and single shared state feed were exercised.
- `native-chat-assets-accepted.json`: four affected secure-asset tests per exact
  approved Go1.26.12 and minimum1.25.0 passed for the310-asset native-Chat epoch.
- `wan-folder-zip64-interop.json`: independent synthetic ZIP64 decoding PASS.

Final combined acceptance:

- `native-chat-node-final.json`:2,348 tests/149files PASS,4.954s,0fail/skip.
- `native-chat-assets-final.json`: four secure-asset tests per approved exact
  Go1.26.12/minimum1.25.0 PASS,316 exact runtime assets.
- `browser-native-chat-2026-12-19T08-25-52-590Z/result.json`:15 groups PASS.
- `browser-native-wan-2026-12-19T08-22-30-625Z/result.json`:10 groups PASS.
  Both final browser epochs freeze the identical316 runtime asset hashes; actual
  pointer/keyboard, both themes/three laptop-DPRs, privacy, denial and cleanup
  were exercised with synthetic APIs/RTC/native effects. All owned browsers closed.
- `wan-cache-order-red.json` retains one reproduced order failure;
  `wan-cache-order-green.json` verifies the newer explicit readback wins.
- `native-chat-wan-preview-relaunch.json`: exact hash-verified idle prior preview
  gracefully retired; same output rebuilt/launched, no installed app stopped.
- `native-chat-wan-preview-assets.json`: all316 served source bytes/MIMEs match.
- `native-chat-wan-final-result.json` and `native-chat-wan-owned.patch`: final public
  preservation/source/rollback record. Prior receipts keep their actual epochs.

The running preview uses `build/windows/preview/NearMitra-Desktop-Preview.exe`,
SHA256 `22937d42d7a077db34d835b16f603cbdcdb1484fdc7f11cde412b41b0a557d6d`.
Run `./launch-preview.bat`; URL `http://127.0.0.1:43880/p8.html`. Chat's **Internet
controls** opens the native WAN dialog; Home/Devices in WAN mode uses the same
control owner. **Received Files** opens the global saved-file catalog; conversation
attachments stay scoped to their actual message. No synthetic values enter the
live application. The launch stderr diagnostic-log-writing message is retained;
no user log/configuration or storage workaround was applied.
Hosted CI NOT RUN for uncommitted P8; historical8/8 retains its accepted epoch.
Physical two-laptop/Android/WAN/provider/deployed/external-client/screen-reader and
all deferred identity/integration requirements retain NOT RUN/DEFERRED status.

Rollback only the matching owned beforetexts/new files or scoped patch hunks;
never reset cumulative P8/Core/default UI/private data or Git history. Production
and physical-test bundles, SDK/licenses/module pins and original failed evidence
must remain preserved. No cleanup, publication, release, P9 or new package.
