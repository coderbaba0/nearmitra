# P8 Extension Center - Original and functional review

17 December 2026. **IMPLEMENTED; LOCAL SOURCE/BROWSER VALIDATION PASS; VISUAL REVIEW NEXT.**
The maintainer authorized only BUILD original08, preserving the completed
Resource Registry and CONNECT screens, functional default desktop and independent
Core. This page presents existing extension capabilities; it adds no backend,
plugin execution, permission authority, dependency or desktop host.

Reference: [08 Extension Center Original](../design/windows/NearMitra_AI_Desktop_UI/Originals/02_BUILD/08_Extension_Center_Original.png).
Its Browse/Installed/Updates/Local Install/Developer navigation, featured area,
category strip, catalog cards, installed inspector and quick-action arrangement
are retained. Shared flat navy/light tokens and authentic facts take precedence
over the mockup's glossy banner, sample extension totals, ratings and downloads.
Visual approval remains a separate owner decision.

## Dynamic presentation and reusable parts

Entry: `p8.html?page=extensions`. Source stays modular:
[presentation schema](../../apps/windows/internal/ui/web/pages/build/extensions/presentation.js),
[widget views](../../apps/windows/internal/ui/web/pages/build/extensions/view.js),
[styles](../../apps/windows/internal/ui/web/pages/build/extensions/view.css) and
[existing-API adapter](../../apps/windows/internal/ui/web/adapters/extension-center.js).
Five trusted widget definitions use the existing sealed registry, schema
validator, renderer, shared components/icon registry and lifecycle scope.

| Widget | Presentation and existing behavior |
| --- | --- |
| stats | Five top-level views and real configured/catalog counts; unknown update count stays unknown |
| inventory | Featured bundled extension, eight presentation categories, local search, grid/list, eight cards per page and explicit existing actions |
| selection | Actual installed entries and selected extension Overview/Capabilities/Permissions/Details; simulator mode and current supported controls |
| quick-actions | Reviewed adapter pairing, explicit selected-interface discovery and truthful explanations for unavailable install/developer services |
| observations | Separate saved status, latest outcome and one explicit metadata refresh, with retained pending feedback |

The Original arrangement is the customizable default. The closed layout engine
supports inventory width, optional panel ordering/visibility, preview/cancel,
undo/redo and revision/conflict-aware save under
`nearmitra.ui.extensions.layout.v1`. Required summary/inventory/selection remain
reachable. Layout records cannot carry resource IDs, endpoints, grants, approval
tokens, executable callbacks or live sessions. Filtering, tabs and layout changes
have no provider effects.

Typography uses the same Windows family and semantic tokens as Audio and Calls:
14px primary tabs, 13px body/card text and 12px controls/secondary text, with shared
icon scales. Short clients use scrolling/wrapping rather than smaller type.
The inspector and lower actions scroll independently; dialogs retain visible
heading/actions and a scrollable body. Explicit controls reserve clearance from
the shared floating assistant. Existing responsive sidebar, light/dark themes,
keyboard focus and reduced-motion behavior are reused.

Assets are added to the exact Go embed/MIME whitelist and ordered after
authentication and trusted dependencies. Colocated tests and unregistered aliases
are not public assets. No new monolithic app.js/style.css, font runtime, package
or second UI implementation is introduced.

## Existing functionality connected

The adapter consumes the existing parent desktop state feed. The existing
ResourceRegistry is the sole active-page subscriber; Extension Center receives
the already delivered parent callback through one bounded private listener.
The Home controller's one-consumer limit remains intact. There is no second
state feed, recurring extension poll, resource registry or grant store.

| Existing authenticated contract | Connected behavior and boundary |
| --- | --- |
| Parent `/api/extensions` envelope | Saved bundled simulator configuration, readiness and historical observation; no fresh Test on mount |
| GET `/api/extensions/external?catalog=1` | Existing approved factories/profiles/composites and saved paired slot; at most 32 approved manifests plus the bundled extension |
| GET `/api/extensions/nearby` | Saved discovery/interface metadata only; this does not start discovery or pair anything |
| POST `/api/extensions/enabled`, `/mode`, `/test` | Explicit bundled enable/disable, supported simulator case and deliberate SIMULATED Test |
| POST `/api/extensions/external/pair` | Verified literal local endpoint, approved operation, fingerprint, one-time secret and explicit trust review; pairing performs no resource Read |
| POST `/api/extensions/external/test` | Existing pinned identity/manifest check; it cannot freshen a saved numeric observation |
| POST `/api/extensions/nearby/find` | Explicit existing eight-second discovery window on the selected available interface; candidates remain unverified and expire locally |
| Existing ResourceRegistry and `/api/runtime/v1/command` | Numeric Read and valid paired Remove obtain current status, match the displayed resource and submit the full OperationRef/runtime incarnation/pairing generation through the existing backend fence |
| Existing Agent Job prepare/execute/cancel | Review one exact software-status read, cancel that approval or explicitly approve once; the private token never enters the widget model or layout storage |
| POST `/api/extensions/external/remove` | Existing narrow repair path for invalid saved identity/access or cancellation of this page's pending Pair; qualified below |

The pure `findExternalResource` port on the same ResourceRegistry matches its
private current extension/operation/device references and returns only an opaque
row ID. It performs no HTTP operation and creates no authority. Job resources
cannot use numeric Read to bypass their separate one-shot review.

The existing identity-Test and repair-Remove APIs operate on the backend's global
paired slot. They do not accept the full per-row runtime selection used by
numeric Read/valid paired Remove. Local response/mutation fences suppress stale
publication, but this UI does not claim new server-side atomic target guarantees
for those older contracts. Initial row rendering also does not expose or freeze
the runtime's private generation; each delegated action resolves and checks the
current selection before the existing server fence.

## Security, observations and lifetimes

All requests reuse the existing authenticated local-session wrapper and explicit
action contracts. New descriptors cannot supply arbitrary URLs, HTTP methods,
function names or executable code. Metadata response decoding is bounded to
512KiB; catalogs, cards and candidate lists are bounded. Only the compiled local
approved factories are eligible. No GitHub import, marketplace download or
arbitrary profile installation is hidden behind an icon.

Pairing requires a supported operation, literal private/loopback IPv4, permitted
port, exact fingerprint, one-time secret and explicit verification checkbox.
Configured cached composites retain their existing loopback constraint. An
unverified candidate copies only its address/port; selection grants nothing.
Endpoint/operation changes, submit, cancel and disposal clear transient
fingerprint/secret/approval fields. Credentials and private approval tokens do not
enter public snapshots, storage, diagnostic evidence or schema bindings.

Source time, saved receipt, SIMULATED/derived/operator-report provenance,
historical prior value, latest failure and actual readiness remain distinct.
HTTP200 alone cannot establish a successful check or new observation. A saved
GET cannot turn a failed Read into a fresh result. Private backend error text is
projected into bounded static feedback. Failed persistence never becomes durable
revoke success; RAM denial and restart/remote uncertainty remain explicit.

Disable/Remove remain reachable during supported pending work. Mutation and
epoch fences prevent a late Test/Pair response from restoring older enabled
state. A failed delegated Remove performs one saved-status reconciliation; an
unavailable reconciliation blocks further action and marks retained data
historical. It does not retry the mutation. Consumed one-shot Job reviews close
without replay, including failed execution.

Page activation waits for the first verified parent connection before the single
initial saved-metadata load. Fast GET responses cannot disappear during startup.
Access denial aborts page requests and the existing feed without automatic
rebootstrap/replay. Leaving/disposal aborts view-owned requests, subscriptions,
expiry callbacks and pending visuals; caller cancellation is not a claim of
forced native/provider completion. Discovery/freshness expiry is local scheduling,
not an added provider poll.

## Authentic gaps

Browse shows the actual bundled simulator and existing approved adapter/profile/
composite catalog. Installed means reported bundled or paired configuration,
not proof of another process's installation or readiness. Missing values stay
unknown. There are no fabricated AI Vision packs, ratings, download counts,
available updates, store connectivity or enabled production modules.

Marketplace/download/install/update services, arbitrary executable imports,
extension authoring and generic profile/catalog CRUD are not implemented by the
existing backend. Their views explain that boundary. Existing local approved
profiles/composites remain visible and usable through their supported pairing and
read contracts; absence of an editor is not represented as missing existing
runtime support. No backend capability is added to populate an Original card.

## Validation, evidence and rollback

Final source/browser receipt: `build/p8-home-preview-20261215/extension-center-final-result.json`.
Comparison: [Original and current fixtures](../../build/p8-home-preview-20261215/extension-center-original-comparison.html).

Current recorded source gates: 1,324 Node tests across 109 web test files PASS,
including adapter/Resource delegation, loader/failure/credential/poison boundaries,
trusted layout and existing screen contracts. Four secure asset/MIME/alias/load-
order tests PASS on each exact Go1.26.12 and minimum Go1.25.0 compiler. Later
JavaScript/CSS refinements are covered by their final source/browser epoch;
unchanged Go manifest checks retain their recorded epoch.

The isolated Edge/CDP run
`browser-extensions-2026-12-17T11-47-18-282Z/result.json` recorded 18 PASS groups,
six typography comparisons, 12 geometry samples and 14 screenshots. It exercised
real keyboard/pointer/CSS behavior in both themes at1366x768,1280x720 and1024x600
effective CSS viewports, with device pixel ratios1/1.25/1.5. Those ratios are
rendering simulations, not changes to the owner's Windows display settings.
Final compact category-label containment and real control hit testing pass. Reference data exists only in isolated fixtures, never live application
state. The in-app browser connection remains blocked before JavaScript by missing
`sandboxPolicy`; the existing isolated Edge fallback installs no new tool.

Preserve the first parent-feed consumer failure, first-connected metadata race,
failed-removal regressions, fixture-only syntax/click preparation failures and
compact assistant/category geometry findings with their corrected runs. Persistent
error toasts are dismissed through real named controls before lower-right action
checks; pointer hit tests do not click through overlays. No real peer, provider,
camera, microphone, pairing or user profile is used by these browser fixtures.

The path/hash/port-verified idle owned preview30432 gracefully retired through
its existing authenticated shutdown command. Runtime12360 and visible Edge4520
now serve all247 registered assets byte-for-byte from current source. Its recorded
process exit code was unavailable; actual owner retirement/closed port were
verified, without claiming exit0. The existing launch-preview.bat rebuilds the same
local development output using the approved compiler/shared cache; no portable
EXE/ZIP or installed app was touched. The real preview is open at
http://127.0.0.1:43880/p8.html; select BUILD > Extension Center. Normal configured
startup remains as explicitly approved; source/asset verification invokes no
physical action. The screenshot data is isolated fixture data, not live output.

Evidence stays under `build/p8-home-preview-20261215`, beginning with
`extension-center-before.json` and its 1,799 public input hashes/owned beforetexts.
Preserve all previous P8, production/test packages, rollback and failed receipts,
private configuration, SDK/license provenance, Original images, Git HEAD/index and
all history. Reverse only hash-matched owned extension hunks/new files and their
integration together; never reset cumulative P8/Core/user work or delete a whole
evidence tree. Rebuild only the same local development preview when required.

Current hosted CI and physical/deployed acceptance are NOT RUN. Historical8/8
retains its accepted source epoch. Android secure identity, legacy trust migration,
WAN, ZIP aggregate policy, unresolved historical H: transfer publication and
hardware/two-machine/browser-deployed qualifications remain explicitly deferred
or unresolved as previously recorded. No next screen, portable package, cleanup,
commit/push/merge, release or P9 is authorized by this Extension Center slice.
