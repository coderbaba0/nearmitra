# P8 Resource Registry - Original and functional review

17 December 2026. **IMPLEMENTED; LOCAL SOURCE/BROWSER VALIDATION PASS; VISUAL REVIEW NEXT.**
The maintainer authorized the first BUILD original after CONNECT, together with
short-height laptop and dialog corrections. This implements a dynamic Windows
presentation over existing resource contracts. Physical tests on the owner's
second laptop/phone are separate; their presence does not establish a PASS here.

Reference: [07 Resource Registry Original](../design/windows/NearMitra_AI_Desktop_UI/Originals/02_BUILD/07_Resource_Registry_Original.png).
Written flat navy/tokens, current light theme and authentic observations take
precedence over mockup sample values, glossy effects and decorative grant toggles.
Preserve the original production entry, independent Core and current test bundle.

## Presentation and reuse

17 December typography correction: Resource no longer uses smaller height-based
11px navigation/9px detail text. The family remains the same inherited Windows
family used by Audio and Calls. Shared semantic tokens provide14px main tabs,
13px table text and12px control/secondary/detail text, with18-20px action/tab icons.
Accepted earlier screens retain their computed sizes. Short clients use wrapping,
scrolling inspectors/tabs and single-line status badges.21 isolated Edge groups
and six measured type comparisons in both themes/three laptop sizes pass. The
existing local preview is refreshed; no additional portable package is generated.
Earlier counts/screens below remain the prior source epoch where qualified.

The page is `p8.html?page=resources` under
`apps/windows/internal/ui/web/pages/build/resources/`. Five trusted widgets use
the existing resource/presentation schema validator, sealed registry, renderer,
components/icons, scope and closed layout engine:

| Widget | Role |
| --- | --- |
| stats | Original category navigation, bounded saved-fact counts and supported registration entry |
| inventory | Search, source/type/status filters, table/grid, paging, exact source selection and named actions |
| selection | Overview, capabilities, permission context and source/attempt details |
| quick-actions | Existing Camera/Mic/Screen/Files control entry for a compatible exact current peer |
| observations | Current saved state, workspace peer selection and explicit compound check |

The Original arrangement is the customizable default. Presentation width,
optional panel order/visibility, preview, cancel, undo/redo and revision/lock save
reuse `nearmitra.ui.resources.layout.v1`. Layout storage contains no resource IDs,
grants, endpoints, approval tokens, live work or captured media. Required inventory,
selection and summary cannot be hidden. Styling remains modular, without a new
app.js/style.css, package, font runtime or desktop host.

Navigation, page host and deep-link entry now consume the same immutable
implemented-page catalog. This prevents a valid new page from being omitted from
the shell whitelist. Assets remain explicitly embedded/HTTP-allowlisted and load
after the existing authentication/bootstrap and trusted dependencies. Colocated
test sources and path aliases are rejected. The root generated-build ignore rule
now has a narrow exception for Windows pages/build source; binary/private-file
negative controls remain ignored. Unrelated concurrent website additions are
left untouched and excluded from this module acceptance.

## Existing functionality connected

`adapters/resource-registry.js` subscribes only while this page is active. It
receives the saved Workspace and extension envelopes already fetched by the
single Home/controller feed. It adds no recurring poll, resource registry,
provider, durable selection, permission authority or backend endpoint.

| Existing source/control | New behavior and retained boundary |
| --- | --- |
| Saved `/api/resources/workspace` | Local audio/Ollama, selected-phone battery, configured scale and enabled adapter observations; original timestamps and provenance stay visible |
| `/api/resources/select` | Explicit existing Workspace peer selection; UI IDs map privately to current discovered peers |
| `/api/resources/check` | Explicit bounded NDJSON compound check; owner consent and backend generation fences stay authoritative |
| `/api/resources/scale/read` | Explicit configured scale request; prior reading, receipt time, unknown measurement time/stability and latest failure remain distinct |
| `/api/extensions/enabled`, `/api/extensions/test` | Existing bundled simulator enable/disable/Test, always SIMULATED |
| `/api/ai/get-config?check_local_ollama=1` | Explicit local runtime metadata check only; no inference; unrelated configuration/keys/prompts/URLs are discarded |
| `/api/runtime/v1/command` | Status supplies the exact current ephemeral selection; numeric read/revoke uses the full OperationRef/incarnation/pairing generation and backend atomic fence |
| Existing Agent Job prepare/execute/cancel | Explicit one-shot review before reading software status; private approval token never enters public widget snapshots/storage |
| Existing Camera/Audio/Chat | Fixed exact-source navigation into the direct P8 controllers, without capture/send/picker on navigation |

Camera/Mic/Screen quick entry uses the current resource owner's Workspace
identity/session and serialized desktop peer ID/IP/claim/online state. The raw
desktop peer does not expose its private Go discovery-session field; continuity
is checked through the existing public Workspace DTO. No Go wire/model change.
Local Files entry is disabled because a null Chat target would otherwise retain
an unrelated old conversation. Real per-peer Files entry remains supported.

The legacy Workspace selection and compound check are separate API operations;
this UI does not claim a new atomic select-and-check contract. Backend response
and publication fences remain essential. A completed request/check is not proof
that every device/provider succeeded. No automatic retry follows uncertain writes.
Workspace rows do not expose incarnation/pairing generation. Each adapter action
obtains the current paired selection, matches its displayed resource identity,
then relies on the server atomic complete-selection fence. Generation continuity
from initial row rendering is not claimed.

## Authentic data and deliberate gaps

The bounded projection is not a universal inventory. Counts describe reported
saved resources; fresh observations do not certify physical readiness. Missing
aggregate storage, arbitrary GPU/CPU execution resources, generic network/storage
catalogs and generic resource registration/CRUD/sharing grants are not invented.
The Original's sample18 resources,12 shareable and1.2TB never become live facts.

Register Resource offers the actual Nearby pairing and existing Extension Center
flows. It does not create synthetic catalog rows or permission toggles. Extension
Center/Protocols/AI source settings retain visible existing owners while their
own redesigned screens await separate approval. Resource checks/read/revoke/Job
approval themselves stay in this new module.

SIMULATED/derived/operator-report semantics, source time, stale prior value,
unknown/not-checked facts and latest action failure are separate. Thrown Job
execute or follow-up saved-fetch failures latch that exact row as historical.
Stopped/revoked requests cannot clear this uncertainty or resurrect older results.
Consumed one-shot reviews close after failure, restore current row focus and need
a new explicit review before another read; busy/denied unconsumed reviews remain.
An ordinary
saved-state GET cannot establish a new provider read or clear failed-attempt
uncertainty. Layout, filtering, tabs and passive metadata rendering are inert.

## Short-height Windows laptop policy

Usable CSS viewport/work area and scaling determine fit; a physical14-inch
diagonal alone does not. Validate1366x768,1280x720 and1024x600, both themes.
Existing navigation retains its accepted16px/24px text/icons and responsive rail.

Audio lists no longer share a large fractional row with Quick Actions; lower
actions/group presentation fit their content and source rows do not flex-shrink.
Camera/Devices/Groups/Chat/Home retain useful list/stage height and explicit
scrolling. Long shared/media/layout dialogs constrain the frame to the viewport,
keep headings/actions reachable and scroll the body. Minimum client canvas is
900x560; standalone resize correction respects the Windows work area and never
shrinks a larger window. Below the supported canvas, fallback guidance/scrolling
remains; this is not a new native sizing hook or multi-monitor certification.

## Validation, preservation and rollback

PASS1,275 Node tests/107 web test files, including37 adapter and14 resource-widget
tests plus closed layout, authentication/media/old UI preservation contracts.
PASS20 actual isolated Edge acceptance groups, with42 geometry observations and
20 screenshots across dark/light1366x768,1280x720 and1024x600 plus the original
comparison size. Audio list height is232-247px in that matrix; End Call stays in
the initial visible stage, all six compact actions fit their card and the floating
assistant cannot cover Resource actions. Shared long-dialog bodies scroll while
headings/actions remain visible; keyboard/focus return is checked separately.
Four Go secure embed/MIME/alias/load-order checks pass per exact1.26.12/minimum1.25.0
compiler. No Go/backend/permission/dependency logic changed; later CSS/focus
refinements are covered by the final browser/Node source epoch.

Browser receipt: `browser-resources-2026-12-17T10-32-08-518Z/result.json` under the
existing P8 evidence root. It covers inert rendering/filtering/customization,
exact peer/check/scale/simulator/adapter/Job/revoke flows, no raw-error disclosure,
failure preservation through saved refresh, exact-owner Camera/Mic navigation,
one shared feed, no capture/external network and401 stopping without replay.
See [original/current comparison](../../build/p8-home-preview-20261215/resource-registry-original-comparison.html).
Reference data is isolated fixture data only, never application runtime truth.

The in-app browser tool
failed before JavaScript because required connection metadata was absent; the
existing isolated Edge/CDP fixture is used, without installing another tool.

Preserve preparation failures and browser-discovered shell/serialization/failure
state defects with their corrected regressions. No user app is stopped or real
provider/camera/microphone/pairing/firewall/settings invoked for these tests.
The first layout attempt left a152px Audio list and cropped lower actions;
the corrected minimum/scroll/stage geometry passed stronger visibility checks.
The first Job fixture used an invalid empty unit and was corrected against the
existing status contract; the application correctly rejected it. Failure-latch
RED4/GREEN33, additional Job RED4/GREEN37 and consumed-dialog RED1/GREEN14
remain recorded. The browser also caught the obsolete review staying open after
failure; its fixture-only refresh-button selector was corrected separately.
The final20 groups include failure through passive/explicit saved refresh and a
separately reviewed successful retry. Initial preparation/routing failures remain.
Current hosted CI is NOT RUN; historical8/8 and all Android/identity/WAN/ZIP/
hardware/browser-deployed integration qualifications keep their actual scope.

Updated private owner-operated testing package: [Windows x64 ZIP](../../build/windows/testing/20261217-160345-8cf2d6/NearMitra-P8-Windows-x64.zip).
EXE SHA256 `e01fd551b0232463bd6ecc10187d15cca1621eefe00025e97dc4ff1c566fae24`;
ZIP SHA256 `9842ae84423e9470a1abc1cadb9e4659825fc1f312c890bf28d7b772b9f57d5b`.
The explicit36-file bundle preserves public licenses and omits private WAN init
through the existing test-only overlay.546 selected public build inputs and1,461
accepted app inputs match. Three entry tests, negative-mode loader/no profile
startup, PE64 GUI/DPI/icon/unsigned inspection and ZIP byte integrity pass. No
normal startup, device pairing or physical acceptance is implied. The initial
Resource package is superseded; both earlier bundles remain intact. Exit the
older tray owner before starting the new package on each laptop.

Beforecopies and all-public1791-input baseline:
`build/p8-home-preview-20261215/before-resource-registry/`. Reverse only matched
owned UI/document/asset changes/new module files; preserve all earlier cumulative
work, current test package, production binaries, private data and Git history.
No cleanup, commit/push/merge/release/P9 or following BUILD screen.
