# Original Home — Windows visual reconstruction

16 December 2026 progression: the maintainer reviewed Home and authorized the
next CONNECT Devices screen. Home remains in the shared shell with its existing
layout and working controllers;28 current Home browser checks pass after the
shared-shell extraction. See [Devices review](P8_DEVICES_ORIGINAL_REVIEW.md) for
the new screen and next visual gate. Earlier Home approval-pending/only wording
below is historical for that earlier slice.

16 December 2026 current visual refinement softens container/selected outlines
and adds real hover/pressed feedback to enabled existing controls. Static panels
and disabled controls remain passive; keyboard focus and selected markers stay
clear. Shared semantic tokens support future reusable Windows components without
changing this Home layout, fonts, responsive rail or backend actions.

The assistant is now a340x236 compact themed panel with one expand/restore icon,
close icon, concise My AI and Nearby AI copy and the existing Open AI Agent action.
420x292 expansion, native CSS resize, Escape/focus return and ownership persist.
Current isolated views: [light assistant](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-49-23-049Z/Home-assistant-light.png),
[dark assistant](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-49-23-049Z/Home-assistant-dark.png),
[dark hover](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-49-23-049Z/Home-hover-dark.png).
12 affected Node/28 isolated Edge checks PASS; failure/preparation receipts remain.
Actual-data captures stay private/ignored. Running preview is updated for review;
visual acceptance and other redesigned screens remain pending.

16 December 2026 latest correction: the maintainer rejected the boxed logo and
smaller menu/icon/brand sizes. Original16px text/24px navigation icons and48px
mark/20px brand title/top spacing are restored. Only expanded width280→260px
and icon/text gap32→20px shrink. The78px rail automatically returns below1100px
after manual toggles or further window shrink; growth restores the full menu.
No logo plate/rect remains. Tiny RGB LEDs/white cores are exactly centered inside
hollow original nodes, with stronger light falloff and gentle pulse/decay.
Other Home work and all backend/lifecycle authorities remain unchanged.

7 affected Node and25 isolated Edge checks PASS. Current isolated views:
[restored menu scale](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-29-52-822Z/Home-functional-1366x768.png),
[automatic icon rail](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-29-52-822Z/Home-functional-1024x768.png),
[current comparison](../../build/p8-home-preview-20261215/Home-current-comparison.html).
The running development preview is rebuilt for this correction. Real-data images
stay private/ignored; visual approval remains pending. The compact/boxed versions
described below are preserved historical review epochs, not accepted final design.

16 December 2026 latest refinement: compact224/208/196px expanded navigation,
78px collapsed rail, tighter logo/menu spacing and theme-aware readable search.
Home title/icon and unboxed actual version are smaller. Connecting things and a
reusable6s boxed RGB LED signal replace the previous tagline/24s animation; it
pauses when hidden and respects reduced motion/forced colors. Existing registry
geometry and provenance remain unchanged. Theme saves through the existing API;
the badge counts observed messages/calls/media requests, not a new full inbox.
Footer metric nodes/slots remain fixed; Connected · Local describes the actual
authenticated loopback attachment. Standalone-app minimum-content correction
is verified twice in headed Edge at DPR1; no Win32 tracking-limit claim.

171 focused Node/24 isolated Edge checks PASS. The current browser fixture also
exercises widget move/undo/redo/cancel and focus return; it reproduced and then
verified the scoped document Escape correction. Seven initial editor-fixture
failures are retained and resolved without changing pointer semantics. Current
isolated views: [1366x768 laptop](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-19-19-939Z/Home-functional-1366x768.png),
[light theme](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T06-19-19-939Z/Home-light-theme.png),
[original/current comparison](../../build/p8-home-preview-20261215/Home-current-comparison.html).
Actual-data captures stay private/ignored. The updated connected preview remains
open at `http://127.0.0.1:43880/p8.html`; use the existing root launcher. Visual
approval is still pending before another redesigned screen. No push or new
backend/dependency. Earlier paragraphs below preserve their original epochs.

16 December 2026 screenshot corrections: device rows now use short status text,
platform icons/validated avatars and persistent presentation pins. The original
template grows Devices/Capabilities into spare height; thin scrollbars, aligned
footer, WAN (Internet), category icon accents and theme-safe controls are applied.
CPU/RAM/application-disk measurements and actual dev/build version use the fixed
Home view of the existing authenticated analytics API. The exact ingress policy
remains unchanged; its initial rejection of a proposed new path is retained as a
live failure and covered by the final regression. Content minimum900x640 prevents
crushed controls with resize guidance/scrolling; native browser sizing remains
resizable. The default opt-in window starts1440x900. Other screens remain held.

Current checks:146 focused Node,17 isolated Edge,12 normal Home/ingress,6 selected
Windows race and2 current minimum-compiler ingress checks PASS (prior3 minimum
telemetry contracts retained separately). Current visual fixtures:
[dark Home](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T05-26-17-906Z/Home-functional-connected-1671x941.png),
[light token rendering](../../build/p8-home-preview-20261215/browser-functional-2026-12-16T05-26-17-906Z/Home-light-theme.png).
These are isolated test data; actual desktop captures remain ignored/private.
[Original/current side-by-side comparison](../../build/p8-home-preview-20261215/Home-current-comparison.html)
uses the latest isolated fixture. Actual runtimePID4824 is running the current
embedded Home; direct window review confirms real CPU/RAM/application-volume disk
values and actual build version. The retained private window image is not a
reference fixture or a screenshot to publish.

15 December 2026 latest functional Home: [launch-preview.bat](../../launch-preview.bat)
now opens `http://127.0.0.1:43880/p8.html` over the existing normal desktop runtime.
The maintainer explicitly approved its configured startup services/schedules.
The separate43881 layout-only host remains available with `--layout-only`.
See [commands and shutdown instructions](../guides/windows/HOME_PREVIEW.md).
Normal production UI remains the default; only the opt-in entry selects Home.

Menu/title/search/tab text is smaller. All six modes include NFC immediately after
USB and use actual matching API metadata. Registry widgets connect real saved
entries, devices, scoped sessions and diagnostics; trusted explicit scan, pairing,
NFC read and RAM/CPU/GPU monitoring keep existing contracts. Failed sources and
old measurements become stale, not invented live data. Existing feature controls
open the original working controllers with validated targets and final consent.
Home incoming media reuses the existing owner with Deny-first approval and Stop;
view changes are guarded while its request/session is active. No hidden iframe,
duplicate backend or new resource authority was introduced.

The final running runtimePID13088 passed its existing authenticated CLI status;
served Home assets match current source. Direct owned-window capture confirms
Desktop API Connected with actual devices/saved entries. EdgePID16512 responds
(handle1378122); Windows foreground focus was not confirmed. Its local screenshot
contains actual runtime metadata and stays ignored/private. The preview remains
open for review. No physical capture/send/tag-read test was performed.

Current validation:143 focused Node,13 isolated real Edge checks,2 desktop-entry
and8 UI asset/entry checks on each exact compiler. Final browser evidence:
`build/p8-home-preview-20261215/browser-functional-2026-12-15T14-34-41-382Z`.
Current functional screenshots use isolated test values; older comparison images
below retain their earlier visual epoch. Failure/preparation receipts remain
preserved, including the cross-document count assertion corrected to measure
each Home document's serial requests. See [the functional audit](P8_HOME_FUNCTIONAL_PARITY_AUDIT.md)
for fixed controller contracts and genuine backend gaps. Full P8-native feature
parity, physical/deployed readiness and final visual approval remain pending.
Other redesigned screens stay held. [Build audit](BUILD_DIRECTORY_AUDIT.md) is read-only.

## Current implementation - dynamic default; visual approval requested

15 December 2026. The latest Home instruction supersedes the fixed-fixture
preview described below. The new Home is an opt-in presentation at `p8.html`;
the existing functional application remains the default. All other replacement
screens await Home visual approval.

The Home [presentation schema](../../apps/windows/internal/ui/web/pages/connect/home/presentation.js)
declares ten versioned built-in widgets: four summaries plus Devices/Resources,
Quick Actions, Workspace/Agent, Capabilities, Sessions and Recent Activity.
The sealed trusted registry constructs the widgets; the shared renderer validates
the complete schema and bounded saved snapshots before publishing. Unknown
contributions remain inert. Network/header/sidebar/status-strip are reusable
shell components. No descriptor chooses executable code, URL, arbitrary style,
permission or resource owner.

The [layout engine](../../apps/windows/internal/ui/web/layouts/home-layout.js)
stores positions and bounded region sizes, separately from rendering and runtime
state. Its original template matches the source's main regions within3px at
1671x941. [Customize](../../apps/windows/internal/ui/web/layouts/home-editor.js)
provides pointer drag/drop, keyboard move, swap/reorder, hide/restore, bounded
pointer/keyboard/numeric resize, undo/redo, reset, import/export and preview/cancel.
Widget nodes and their owners are reused when moved. One command is committed
after a pointer gesture; movement does not copy a complete layout for every pixel.

The [presentation workspace](../../apps/windows/internal/ui/web/workspaces/home-workspace.js)
persists only trusted widget IDs, slots, sizes, revisions and bounded history.
Save compares the captured revision and raw prior record while holding the same
Web Lock as the complete-record write. A second context gets a conflict; quota,
corruption and incompatible versions do not become success or overwrite the old
record. Without Web Locks the editor explicitly uses session-only state. No
tokens, selected targets, grants, live observations, paths or private data enter
layout export or history.

The sidebar now has a bottom-fixed version footer and a collapse button. Its
collapsed rail retains named icons and keyboard operation; navigation scrolls
independently of that footer. Narrow Windows windows reflow rather than shrinking
the entire UI. Decorative fake native window buttons were removed; real window
management remains with the existing desktop host. Font matching still uses
installed Bahnschrift/Segoe fallbacks; the PNG does not establish the exact family.

### Runtime and visual-fixture separation

[The saved-data adapter](../../apps/windows/internal/ui/web/adapters/home-runtime.js)
performs zero requests at construction/render/layout restore. An explicit Refresh
uses only the existing passive GETs `/api/resources/workspace` and `/api/extensions`,
through the existing local-session fetch wrapper. Workspace source proof is in
runtime/localapi/resources.go and core/resource/workspace_runtime.go; the existing
saved-projection/lazy-method tests characterize zero fresh provider calls.
Extensions delegates to Manager.Snapshot. No `/api/state`, diagnostics, discovery,
fresh reading, media or model endpoint is substituted. No polling/retry or second
credential store exists. Cancellation and stale-completion fences remain owned.

Displayed runtime rows are bounded saved projections. Cached peers remain
unverified; scoped counts are not global trusted/online totals. Source time,
stale values, zero, simulation and failure remain distinct. Service readiness,
generic sessions/activity, actual version and system metrics are unavailable
when these endpoints do not supply them. Home action controllers are not yet
adapted; their operational controls stay disabled. The old application remains
reachable and retains every existing working feature.

Reference values live exclusively in the data-only
[visual fixture](../../tests/fixtures/home-reference.cjs), outside the production
asset tree. Only the owned browser fixture server substitutes a test entry that
injects it into the same production app factory. Production entry has no query
flag, fixture import or alternate source mode. Go embed and HTTP whitelist deny
fixtures/tests and arbitrary nested paths.

### Current screenshots and validation

Evidence: `build/p8-home-dynamic-20261215/`, final browser directory
`browser-2026-12-15T13-46-36-331Z/`. Review these standalone artifacts:

- [Original versus dynamic Home](../../build/p8-home-dynamic-20261215/Home-comparison.png) — clearly labeled isolated reference fixture, not live readings.
- [Collapsed sidebar](../../build/p8-home-dynamic-20261215/Home-sidebar-collapsed.png).
- [Production unavailable states](../../build/p8-home-dynamic-20261215/Home-actual-unavailable.png).

Executed:51 focused Node checks, adapter14 rechecked after final message changes;
14 actual Edge browser checks;7 Go asset tests on each exact1.26.12/1.25.0.
Browser checks include actual pointer move/resize, keyboard alternatives/focus,
save/reload, two real document contexts, invalid import, label fit, accessible
button names, high contrast/reduced motion and835/900/1200/1920 widths.
These are automated/source/visual checks, not a screen-reader, installed-build,
OS-DPI, native-window, physical or deployed certification.

Failure receipts remain intact: missing support/forms load order, early frame and
incorrect error-selector assertions, element-level gesture tracking and clipped
labels. Owned document-level pointer tracking now survives focus/reparenting;
listeners/captures/ghosts retire with the editor. Renderer tests also exposed
widget updates removing its denied-action message; a separate owned wrapper
preserves it. Final checks retain the original assertions.

869 protected non-UI/pin inputs, including234 SDK files, and the three active
legacy web files are unchanged. Git HEADc972a1d and empty index are preserved;
no commit/push/merge or remote setting changed. Prior8/8 hosted acceptance belongs
to its earlier source epoch; current hosted CI NOT RUN. All deferred integration
requirements remain recorded. Necessary Home framework use is now approved;
unrelated partial gallery/chart/media and other screens remain outside acceptance.

Rollback: hash-matched Home/framework hunks against this slice's beforecopies,
plus its owned new modules. Do not remove earlier foundation work or reset the
worktree. An earlier preservation-preparation assertion included the already
owned server asset extraction; the corrected proof separately verifies active
legacy web defaults and all protected non-UI inputs. No private file was read.

## Historical fixed-fixture reconstruction

15 December 2026. **Home only, reference preview; visual review ready.** The
maintainer directed one screen/mode at a time, starting with the actual
[CONNECT Home original](../design/windows/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/01_Home_Original.png).
Other screen implementation and P8-B remain held. Existing foundation, partial
work and the functional default Windows UI are preserved.

## Implemented composition

The optional `p8.html` now uses the modular
[`pages/connect/home/`](../../apps/windows/internal/ui/web/pages/connect/home/)
composition: chrome/sidebar/network/summary/footer, reusable content panels and
a thin entry module. It reuses the existing lifecycle scope, safe DOM components,
central icon registry and floating assistant. No additional application stack,
font package, backend, resource owner or permission authority was introduced.

At the source image's **1671 × 941** size, actual browser geometry matches the
reviewed reference regions within **3px**: 280px sidebar, 60px header, network
strip, four summaries, split Devices/Resources inspector, Quick Actions,
Workspace/Agent rows, three bottom panels, footer and 72px assistant. The logical
composition scales to 1200px/1920px Windows desktop viewports. It is a Home
reconstruction, not a claim that the other 19 screens or all original features
have been replaced.

The cyan connected-node brand, contextual navigation glyphs, triangle Play,
funnel filter, light bulb, phone microphone, sensor chip, status circles and
footer glyphs were aligned with the image. The Windows-only static icon subset
now has87 pinned Fluent SVGs plus21 original custom vectors. Original upstream
bytes, license/notice and source hashes remain recorded; no icon/font downloads
occur at runtime.

## Font and data boundaries

The PNG and design pack do not identify the original font. The maintainer chose
**match the PNG** rather than supply a font name. The reconstruction uses the
installed Bahnschrift family with tuned width/weight/line-height and Segoe/system
fallbacks. This is a visual approximation, not proof of the original font family
or a pixel-identical typeface. No workstation font was installed or copied.

All displayed devices, addresses, metrics, running/trusted labels and readings
are the clearly marked **REFERENCE** drawing fixtures. They never enter the
runtime catalog or permission state. Device selection, search, grouping and tabs
change only fixtures. Pair/capture/network/read/customize controls are disabled;
no providers, models, media or actual network modes start from this view.
Decorative titlebar marks do not implement native window management. The `N`
reference profile link returns to the existing application.

The existing `index.html`, `app.js` and `style.css` remain byte-identical and
active by default. Core/runtime/protocol/Android/SDK source and existing deferred
integration requirements stay unchanged. No new desktop binary was installed or
made the default.

## Executed evidence and limitations

- Home/icon/local-session/lifecycle focused Node checks: **30 PASS**, zero fail/skip.
- Exact Go1.26.12 and minimum1.25.0 UI embedding/MIME/alias/load-order checks:
  **7 PASS each**; these are affected asset checks, not repeated P7 suites.
- Offline SVG compiler security/geometry checks: **4 PASS**.
- Real isolated Edge Home fixture: **8 PASS**, including native-size geometry,
  fixture-only selection/filtering, disabled operations, assistant focus/close,
  1200/1920 desktop scaling and zero API/provider/external-font requests.
- Ten selected header/summary glyphs have screenshot foreground-pixel coverage;
  final screenshot was visually reviewed. This caught and corrected an inherited
  SVG color/repaint issue. Capability-label clipping was measured and corrected
  without dropping reference wording; failed browser receipts remain preserved.

Evidence: `build/p8-home-original-20261215/`. Final browser receipt and screenshots:
`browser-2026-12-15T13-12-50-439Z/`. Original browser skill connection still fails
before JavaScript (`sandboxPolicy` metadata); the fixture uses existing Edge/CDP
with an owned synthetic profile and retires its own process. It does not certify
screen readers, installed builds, physical resources, OS DPI or native windows.

The previous8/8 hosted CI acceptance remains attached to its accepted source
epoch. Hosted CI for this local Home change is **NOT RUN**. No commit, push,
merge, remote setting, release or P9 operation occurred. General component
gallery/chart/media work and partial B source remain held and are not covered by
this Home verdict.

Rollback is limited to the owned Home entry/module/asset-manifest hunks; the
unchanged default UI remains available immediately. Preserve earlier foundation,
icon/component work, partial source, archived local artifacts and Git history.
Never reset the cumulative worktree or remove private/user data.
