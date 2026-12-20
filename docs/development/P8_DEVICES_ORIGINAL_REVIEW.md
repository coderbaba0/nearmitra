# Original Devices - Windows implementation and review

16 December 2026 progression: the maintainer requested the next CONNECT screen,
Device Groups. Devices remains preserved;29 current browser checks pass after
the shared profile/navigation changes. See [Groups review](P8_GROUPS_ORIGINAL_REVIEW.md).
Earlier Devices-only/pending progression wording below describes that prior epoch.

16 December 2026. **Devices implemented for local visual and functional review.**
The maintainer approved moving from Home to the next CONNECT screen. This slice
uses [02_Devices_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/02_Devices_Original.png),
the [P8 plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md) and existing authenticated desktop
contracts. Other redesigned screens await Devices review. This is not final P8,
hardware, deployed or release acceptance.

## Design and dynamic composition

The reference's Connect navigation, counter strip, inventory/selected-device
split, detail tabs and four-panel overview form the default customizable layout.
Use the existing shared typography, Fluent/custom icon registry, dark/light
tokens, subtle borders, hover/focus states, RGB brand, responsive sidebar and
fixed footer. There is no second stylesheet or application monolith.

All seven panels are versioned trusted widgets bound to `ui.devices/snapshot`:

| Widget | Responsibility |
| --- | --- |
| `stats` | Current-view reachability counts, identity/group qualification and explicit Add Device/Rescan |
| `inventory` | Name/address/platform search, source/type/status filters, list/cards, grouped rows, pins and keyboard selection |
| `selection` | Exact selected observation, source/platform/address and detail tabs |
| `device-info` | Actual device metadata, with absent battery/storage/uptime explicitly not reported |
| `quick-actions` | Existing Screen, Camera, Mic, File Transfer, Call and PC Audio controller handoffs |
| `live-preview` | Passive preview state and an explicit existing camera-controls handoff |
| `resource-access` | Existing resource controls for access review; selection does not grant access |

The shared [desktop shell](../../apps/windows/internal/ui/web/shell/desktop.js)
serves Home and Devices in the same document. The Home chrome module remains a
compatibility facade. One existing controller/feed, authority attachment,
notification/assistant and incoming-media consent owner survive view changes.
New views are prepared in a detached host before replacing the current view;
view Scope disposal releases its renderer/listeners/layout. Navigation never
initializes a second runtime or media controller.

[Devices schema](../../apps/windows/internal/ui/web/pages/connect/devices/presentation.js),
[widgets](../../apps/windows/internal/ui/web/pages/connect/devices/view.js) and
[layout module](../../apps/windows/internal/ui/web/layouts/presentation-layout.js)
remain separate. The default inventory width is38%; Customize supports30-50%,
optional-panel reordering/hide/restore, undo/redo, reset, cancel and save through
numeric, button and keyboard controls. Pointer drag/resize and generalized docking
are not implemented by this slice. Mandatory stats/inventory/selection cannot be
removed. Widget nodes retain identity while the presentation changes.

Layout persistence contains only bounded trusted panel IDs, order, visibility,
width and revision. Browser Web Locks plus complete-record comparison reject
conflicting writes. Malformed records, quota failures and conflicts retain the
draft/previous accepted record with an inline error. Without safe coordinated
storage, the editor clearly uses session-only state. It never persists resource
snapshots, device addresses, tokens, grants or live media.

## Existing functionality and honest limits

| Surface | Connected behavior and boundary |
| --- | --- |
| Inventory | Reuses existing `/api/state?chat_page=1`, saved WAN and hardware observations through the existing controller; current-view counts remain capped/qualified. Opening Devices does not rescan, pair or read NFC. |
| Source selector | Existing LAN/P2P/WAN/Bluetooth/USB/NFC modes; hardware observations are not presented as newly implemented generic transports. |
| Search/filter/pin | Presentation-only operations on current observations; selection uses the private opaque row identity and existing generation fence. |
| Add Device/Rescan | Explicit existing `/api/manual-pair` and `/api/lan/scan` actions. No background pairing or automatic retry. |
| Chat/files | Opens the retained visible Chat controller with the exact current target. No automatic message, upload or delivery replay. |
| Screen/Camera/Mic/Call/PC Audio | Opens the existing visible controller and consent/source flow. Exact current reported-online Nearby identity plus address is retained; offline, replaced, local/null and WAN handoffs clear unsupported media targets. Polling cannot silently choose another peer. |
| Legacy selection | The narrow pending-handoff adapter sets selector values without synthetic change/capture events. A trusted operator change releases its presentation fence. Existing ordinary non-handoff behavior remains. |
| Details/resources | Display addresses are available only through the Devices projection; the saved Home snapshot remains free of raw peer IDs/addresses. Identity is unverified; access remains unchecked until the existing operation checks it. |
| Preview | No camera preview starts on mount, selection, theme or layout import. Explicit Open camera controls reaches the working approval path. |
| Detail tabs | Resources remain explicit reviews. Sessions/logs/settings open supported existing global reviews where no authoritative per-device API exists; labels do not invent per-device state. |
| Missing backend facts | Device groups, trusted totals, battery/storage/uptime and generic resource/session inventories are not fabricated. Existing working actions are connected rather than labeled unimplemented. |

`local-session.js` remains the sole browser authority attachment. No descriptor
may supply a URL, method, function, arbitrary code or target address. The trusted
registry stays sealed. New assets are individually embedded/whitelisted; scripts
retain authority-first dependency order. Tests, fixture sources and unregistered
paths remain HTTP404. No backend owner, permission, dependency or protocol changed.

## Executed validation

| Check | Result and evidence under `build/p8-home-preview-20261215/` |
| --- | --- |
| Focused Node | 91PASS,0FAIL/skip: controller23, Devices projection3, legacy handoff11, chrome2, Devices view11, layout16, call-source25; `devices-focused-final.tap` and command receipt |
| Actual isolated Edge, Devices | 29PASS/0page errors; `browser-devices-2026-12-16T07-18-57-763Z/result.json` |
| Actual isolated Edge, Home preservation | 28PASS; `browser-functional-2026-12-16T07-12-15-671Z/result.json` |
| Exact Go1.26.12 asset/order/security tests | 4PASS; `devices-assets-4f1c552d/result.json` |
| Exact minimum Go1.25.0 same asset tests | 4PASS; `devices-minimum-assets-ed8d4b7d/result.json` |
| Current interactive preview | Approved compiler build exit0; authenticated status `desktop/ok`; eleven served asset hashes equal current source, `devices-launch-result.json` and `devices-live-verification.json` |

Devices browser checks include actual search/filter/list/cards/pin/keyboard behavior,
dark/light hover and responsive widths1671/1366/900, forced colors/reduced motion,
layout save/conflict/quota/poison rejection, stale-identity action denial, exact
Chat/Camera/Mic handoffs, asset404 and401/no replay. Home/Devices rounds retain one
serial state request/timer and the same consent lease. A pending request on
Devices opens deny-first approval; explicit denial clears the observed badge
without consume/capture or a second lease. Fixtures contain labeled synthetic API
observations only; they do not use real profiles, peers or physical resources.

Preserved initial receipts include Edge sandbox child AccessDenied before any
request; the real editor conflict-toast overlap, repaired with inline errors;
fixture response/opaque-row timing and capture-selector preparation failures;
and a Home hover transition sampled during a snapshot rerender. Final checks
retain their assertions. An assertion-removal attempt was automatically rejected
and did not execute; request-admission fixture snapshots fixed the timing instead.
The in-app browser still fails before JavaScript because sandboxPolicy metadata
is unavailable; the existing isolated Edge fallback supplies actual browser proof.

No completed P7/migration/full-app/race suite was repeated. Hosted CI for this
source epoch is **NOT RUN**; historical8/8 acceptance keeps its original epoch.
Remote settings and all Android/identity/WAN/ZIP/H: transfer/hardware/browser-
deployment integration requirements retain their recorded status.

## Running preview and visual approval

Run from the repository root:

```bat
.\launch-preview.bat
```

The current rebuilt preview is already running at
`http://127.0.0.1:43880/p8.html`; choose **CONNECT > Devices**. This launcher opens
through the existing same-user bootstrap/session mechanism. In an already
attached same-origin browser session the Devices URL is
`http://127.0.0.1:43880/p8.html?page=devices`; a fresh plain URL does not replace
the required authority bootstrap. Normal configured startup services/schedules
were explicitly approved earlier; individual send/capture/read actions retain
their existing explicit consent and operation checks.

- [Original/current side-by-side comparison](../../build/p8-home-preview-20261215/Devices-current-comparison.html).
- [Current dark fixture](../../build/p8-home-preview-20261215/browser-devices-2026-12-16T07-18-57-763Z/Devices-review-dark.png).
- [Current light fixture](../../build/p8-home-preview-20261215/browser-devices-2026-12-16T07-18-57-763Z/Devices-review-light.png).

The clean review images use the default38% layout, selected isolated fixture
phone, no error toast and one visible Add Device/Rescan. Actual runtime values
depend on the user's current devices. Devices visual approval is pending before
the next redesigned screen.

## Preservation and rollback

Branch remains `feature/p8-dynamic-ui`, HEAD `c972a1d44354c6d3441bf6614520ce3fb0f35c85`;
index is unstaged and checkpoints1832088/d848020 remain ancestors. Production
desktop/MCP binaries and protected Core/runtime/protocol/provider/platform/SDK/Go
pins are unchanged; all234SDK tracked files remain. Only the owned ignored
development preview was gracefully restarted/rebuilt. No installed app was
stopped, no data moved/deleted, no commit/push/merge/release/P9 occurred.

Beforecopies, layout/browser ownership receipts and failure results reuse the
existing Home evidence root, particularly `before-devices-screen/`. Final source
hashes/ownership are recorded in `devices-final-result.json`. Roll back only
matching Devices-owned hunks/new files, restoring shared shell/assets/handoffs
together. Preserve inherited Home/P8/user work, private profiles and historical
receipts; never reset the cumulative worktree or restore an older source epoch
wholesale.
