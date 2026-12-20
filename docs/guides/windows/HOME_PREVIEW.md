# Running the new Windows Home preview

From the repository root in PowerShell, or by double-clicking the launcher:

```powershell
.\launch-preview.bat
```

[launch-preview.bat](../../../launch-preview.bat) builds the current desktop/UI
with the approved exact Go1.26.12 compiler and offline, readonly dependency pins.
No compiler install or global change occurs. Its unsigned developer executable
and cache stay under ignored `build/windows/preview/`; production outputs are
preserved. The equivalent command after building is:

```powershell
.\build\windows\preview\NearMitra-Desktop-Preview.exe --p8-home
```

The existing Edge/Chrome app-window mechanism opens:

```text
http://127.0.0.1:43880/p8.html
```

This is the actual normal desktop runtime with the opt-in Home presentation.
The maintainer explicitly approved its configured startup services and schedules,
including normal discovery/WAN/scheduler behavior. Camera/microphone/screen, sends,
fresh resource operations and NFC reads retain their existing explicit actions,
OS permission and application approval gates. No reference sample data is supplied.
The ordinary executable entry continues to open the existing production UI.

Home starts with a1440x900 window. Its usable content minimum is900x640. In an
Edge/Chrome standalone app window, a scoped guard corrects undersized own windows
using the browser's resize API. Ordinary tabs keep scrolling/resize guidance.
Actual headed Edge repeat-resize/dispose checks passed at DPR1; this is not a
Win32 border-tracking or multi-DPI guarantee. Expanded navigation is260px with
original16px text/24px icons. At1100px and below it automatically uses the78px
rail. A manual expansion lasts until further shrink; growing above the threshold
restores the full menu. The footer reads actual build
metadata and CPU/RAM/application-volume disk usage through the existing protected
analytics endpoint's small Home view; no Ollama/model enumeration is needed.
The first CPU sample can be unknown and failed/old samples are marked stale.

The compact header includes a theme switch using the existing authenticated save
controller and a badge for observed unread chat/pending call/media requests.
It is not a general notification inbox; incomplete chat history stays unknown.
Connecting things and the unboxed, centered RGB LED brand are presentation only. Reduced motion
keeps the mark static. Connected · Local reports this page's local desktop
attachment, not an inferred Wi-Fi/LAN/WAN link for a selected device.

Home uses authenticated real device/saved-state APIs, selectable LAN/P2P/WAN/
Bluetooth/USB/NFC views, explicit Rescan/Add Device/NFC/monitoring actions and the
trusted registry/customizable layout. Bluetooth/USB hardware metadata does not
imply a generic peer transport. Supported chat/files/media/audio/resource/AI/
settings flows open their existing working controls; use **Back to dynamic Home**
to return. Stop active calls/media first. Incoming media approval on Home remains
Deny-first and requires explicit Allow; navigation never approves capture.

The trusted launcher supplies a one-use local session fragment. The existing
client consumes and scrubs it; the script never prints or persists it. A plain
browser URL serves the page but protected APIs require an attached session.
Rerun the launcher to attach to a verified running desktop. Occupied/unverified
services are not stopped or adopted based only on their TCP port.
When attaching, the launcher reuses its existing developer executable rather
than overwriting a running Windows binary. To build newer source changes, first
gracefully stop the developer runtime you own, then run the launcher again.

Keep the runtime console open. **Ctrl+C in that console** requests graceful
shutdown. Closing only its app window leaves the runtime running. If it is the
developer executable you started, its existing authenticated CLI can also request
shutdown:

```powershell
.\build\windows\preview\NearMitra-Desktop-Preview.exe --runtime-command=shutdown
```

That command targets the current same-user runtime; use it only when intending to
stop that runtime. Acknowledgment means shutdown requested, not proof that every
native owner has finished. Do not stop an installed/unrelated app for testing.

For presentation/layout editing without desktop resource/config/provider/IPC
initialization, use the preserved separate host:

```powershell
.\launch-preview.bat --layout-only
```

Its URL is `http://127.0.0.1:43881/p8.html`; operational APIs are intentionally
unavailable there. It supplies no fake data. Stop its own console before rebuilding
that executable. Other redesigned screens await Home visual/functional approval;
running Home does not certify physical/deployed readiness or all P8-native pages.
