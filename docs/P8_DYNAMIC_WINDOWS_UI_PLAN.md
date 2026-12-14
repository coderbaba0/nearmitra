# P8 Dynamic Windows UI Framework - implementation plan

14 December 2026. **PROPOSED - AWAITING MAINTAINER APPROVAL. P8 IMPLEMENTATION NOT STARTED.** Read-only preparation follows accepted migration checkpoint `d848020b70d32286295a3ef1fdc5bad5186fcaef`, parent `1832088c8a0d3b7b8123e4ddea0442dffdaa2c3d`. The checkpoint was verified locally with a clean worktree before this planning documentation; no remote push, settings change or successful regression rerun occurred.

## 1. Decision requested and governing requirements

Review this phased plan before authorizing implementation. The recommended first slice is P8-A: presentation tokens, shared shell primitives and a reviewed parity/action catalog, retaining the existing UI as the active default. Later slices add a passive Resource Workspace vertical slice, declarative rendering, presentation workspaces/windows and screen migrations. A new framework, package dependency, native multi-window mechanism, public SDK or automation backend is not proposed for this approval.

Sources reviewed: the complete [Master Architecture v3](architecture/NearMitra_Master_Architecture_v3_FINAL.md), especially sections 16, 17/17.1, 18 and 20; the [current P8 execution requirements](governance/NearMitra_Autonomous_Execution_Plan_v1.md#p8--dynamic-windows-ui-framework-after-p7-and-approved-repository-migration); [GitHub management policy](governance/NearMitra_GitHub_Management.md); [architecture ADRs](architecture/ARCHITECTURE_ADRS_M20_2026-12-06.md); [scoped P7 acceptance](development/P7_INDEPENDENT_CORE_ACCEPTANCE.md); [accepted migration](development/REPOSITORY_MIGRATION_ACCEPTANCE.md); existing UI source/tests and the complete local desktop design pack. The master specification is a planning baseline, not evidence that every proposed service exists.

Companion reviews:

- [Existing features and 20-screen parity matrix](development/P8_UI_FEATURE_PARITY.md).
- [Design references, source inventory and visual precedence](architecture/P8_UI_DESIGN_REVIEW.md).
- [Migration checkpoint scope](development/REPOSITORY_MIGRATION_CHECKPOINT.md) and [module/reservation status](architecture/REPOSITORY_STRUCTURE.md).

Written architecture and actual contracts take precedence over illustrative mockup metrics or controls. Preserve existing working behavior, the single authoritative Core and all deferred integration requirements. P8 is presentation work; it must not turn future automation, device groups, plugins or SDKs into implied supported capabilities.

## 2. Current implementation and gaps

The active Windows desktop is the embedded HTML/CSS/plain JavaScript app served by [`server.go`](../apps/windows/internal/ui/server.go) and opened using Edge/Chrome `--app` by [`launcher.go`](../apps/windows/internal/ui/launcher.go). The native GDI `NewMainWindow` definition is not the production desktop entry. Its existence does not provide a reusable native detachable-window framework.

The UI has **11 static panes**, not the planned 20 screens: radar, chat, CCTV, voice, AI, agents, extensions, IoT, recents, logs and settings. [`app.js`](../apps/windows/internal/ui/web/app.js) is 8,116 lines; [`index.html`](../apps/windows/internal/ui/web/index.html) is 2,986 and [`style.css`](../apps/windows/internal/ui/web/style.css) is 5,439 at the checkpoint. Existing modules already separate local authority, chat/history, signal delivery, consent/media, native/wireless audio, saved Resource Workspace, extension control and Agent Connections. Reuse these seams before splitting global controllers.

There is no generic presentation-schema renderer, trusted widget registry, visual workspace manager or in-app docking/window system. Existing **Resource Workspace** is authoritative resource observation/selection state; the proposed **UI workspace** owns only presentation layout. They must not share an owner or persistence format accidentally.

Important source findings to address in bounded slices:

- `switchTab` calls feature loaders; the IoT tab can poll remote sensors/schedules, while state and media signal feeds have separate lifetimes. Do not call arbitrary legacy loaders from widget descriptors or assert that every old GET/tab is passive.
- `app.js` starts with sample router, call-history, voice and IoT values; static HTML also contains illustrative labels. New overview/health views must initialize unknown/loading and use actual source facts or explicit SIMULATED fixtures. Do not copy sample success into production metrics.
- Existing text escapes, captured-target event handlers, request contexts, saved source age and delivery-uncertainty protections are regression requirements. A new renderer is not permission to remove them.
- `//go:embed web/*` and the explicit static-asset whitelist must be handled together for any new asset. Arbitrary folder serving, script URLs or descriptor-selected modules are not acceptable shortcuts.
- Existing light/dark preference, native pickers/Explorer/tray, incoming approval/Stop and limited workflows remain functional parity requirements. Browser media, OS consent and excluded legacy services stay in their current owners.

## 3. UI architecture and placement

Retain the current desktop stack. Start with small plain JavaScript modules and CSS under the existing private `apps/windows/internal/ui/web/` boundary, following existing CommonJS/browser-test patterns. No React/Electron/WebView rewrite, new bundler, chart/grid library, service process or public module is selected. The following names are proposals only; no files have been implemented:

| Proposed file / boundary | Responsibility | Must not own |
| --- | --- | --- |
| `ui-tokens.css`, shared component styles | Semantic colors, typography, spacing, density, surfaces, focus/motion roles | Runtime/device state or permissions |
| `ui-components.js` | Safe DOM controls, statuses, cards, forms, dialogs, tables and structured fallback | Fetching providers on render, raw extension HTML |
| `ui-shell.js` | CONNECT/BUILD/ORCHESTRATE/SYSTEM navigation, search, page chrome, global notifications/assistant launcher | A second application/backend startup owner |
| `ui-schema.js` | Versioned presentation/layout validation and adapters over existing resource/operation DTOs | A competing public resource protocol |
| `ui-registry.js` | Namespaced trusted built-in widget factories, metadata and validators | Dynamic code loading or arbitrary third-party registration |
| `ui-renderer.js` | Bind/update/dispose lifecycle, safe fallback, lazy view updates | Grants, sessions or automatic fresh reads |
| `ui-actions.js` | Trusted action-ID mapping to existing authenticated typed controllers | Backend authorization, arbitrary endpoints/methods |
| `ui-workspaces.js` | UI layout revisions, preview/apply, local persistence, templates, undo/redo | Domain Resource Workspace, tokens, live grants/streams |
| `ui-panels.js` | In-app tab/dock/floating geometry, focus, minimize/maximize/restore | Native session ownership or OS-level window promises |
| Existing feature adapters | Bridge current controllers and real saved snapshots to new components | Copied provider/business logic or parallel polling owners |

Initial modules should remain at the existing served asset level unless an explicit tested asset manifest/subdirectory change is approved in that slice. Update asset MIME/load-order/unknown-path tests with `server.go` changes; retain `local-session.js` before other scripts and before any request-bearing external resource.

```mermaid
flowchart TD
  Layout[Validated UI layout and presentation hints] --> Registry[Trusted widget registry]
  Registry --> Renderer[Components and renderer]
  Snapshot[Existing saved snapshots and metadata adapters] --> Renderer
  User[Explicit user action] --> Dispatch[Trusted typed action dispatcher]
  Renderer --> User
  Dispatch --> Session[Existing origin-bound local session client]
  Session --> API[Existing authenticated HTTP / runtime command handlers]
  API --> Owners[Same Core, extension, policy and lifecycle owners]
  Owners --> Snapshot
```

The diagram is the permitted dependency direction, not a proposal to move UI into Core. Independent Core must continue to compile/run without UI/assets; CLI/MCP consume the same existing runtime. Desktop-specific legacy features retain their existing handlers until each presentation is validated. Do not expose additional headless routes to make a dashboard appear complete.

## 4. Feature parity and navigation

Use the reference order: CONNECT (Home, Devices, Device Groups, Chat and Files, Camera and Screen, Audio and Calls), BUILD (Resource Registry, Extension Center, Protocols and Adapters, MCP and SDK), ORCHESTRATE (Workspace, AI Agent, Sessions, Tasks and Workflows, Rules and Triggers), SYSTEM (System Health, Security and Trust, Logs and Diagnostics, Settings), plus global Notifications.

All 20 destinations can have accurate shells, but only implemented operations are enabled. Device Groups and generalized registry/session/workflow/rules/notification services do not exist merely because their screen is present. Existing narrow replay, relay schedules, audio activity, approved Job read and media controls must stay reachable rather than being replaced with a generic unavailable page. Public Go/Python/Android SDKs remain reserved/P9; MCP remains the exact existing four-tool contract. No image-derived extra tools or SDK downloads.

Preserve existing keyboard shortcuts, explicit peer selection, pending/error/denied/stale states, saved history and transfer delivery uncertainty. Use a page-by-page checklist in the parity matrix, including the legacy action path and exact replacement. A route, button or old pane cannot be removed until its replacement passes its relevant parity, permission and lifecycle gates.

## 5. Design system and reusable controls

Follow the written flat dark navy requirement: solid app/card surfaces, subtle borders, clear type hierarchy, consistent icons/spacing and restrained active/selected glow. Avoid the mockups' decorative hero gradients, large glows and invented telemetry. Reuse existing CSS colors as a baseline, not a newly certified palette; contrast and visual testing select final semantic tokens. Preserve the current light-theme option and stored preference.

Reusable components must cover:

| Family | Required behavior |
| --- | --- |
| Shell/navigation | Grouped sidebar, page header, search/filter, breadcrumbs where useful, responsive master/detail, status area |
| Inputs/actions | Buttons and icon buttons, text/number/select/toggle, field error/help, explicit disabled reason, pending and cancellation states |
| Data | Table/list/tree, search/sort/filter, pagination or virtualization only where measured, selection with stable keys, bounded JSON/detail view |
| Status/feedback | Active, stale, offline, denied, loading, empty, failed, unavailable and planned; zero distinct from missing; source time and SIMULATED labels |
| Overlay | Modal/dialog/drawer/popover/menu, toasts and global notification presentation, focus ownership and return |
| Observability | Progress, gauge, bounded log/chart and media/terminal/AI-result wrappers using actual supported data |
| Composition | Card/panel/grid/tabs, resize handles, docking affordances and consistent empty/unavailable fallback |

Use safe text/DOM construction for untrusted content. Trusted static icons may be reused; no SVG/HTML source accepted from descriptors. Keep selectable text for chat, logs, diagnostics and copyable values rather than inheriting global `user-select:none`. Label controls and statuses beyond color. Honor reduced motion and high contrast; avoid repeated live-region announcements on each polling tick.

Accessibility is an engineering acceptance target, not a current conformance claim: apply [WCAG 2.2](https://www.w3.org/TR/WCAG22/) criteria and the W3C [modal dialog](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/) and [tabs](https://www.w3.org/WAI/ARIA/apg/patterns/tabs/) patterns. Validate keyboard access, visible/unobscured focus, text scaling, pointer alternatives and meaningful labels in an actual browser. Do not auto-trigger an operation merely by focusing a tab.

## 6. Three contracts, schema validator and trusted registry

Keep separate:

1. **Resource view:** existing identity/ref, capability, type/unit, availability, source age, latest error and provenance. This is an adapter over authoritative DTOs, not a new registry or inferred freshness policy.
2. **Operation description:** existing supported action ID, typed input/output/error and known access requirement. A UI description is advisory; the serving handler validates authority, exact target/generation and admission again.
3. **Presentation/layout:** schema version, namespaced widget ID/type/version, allowed props, capability-based bindings, operation bindings and bounded geometry. It contains no credential, executable code or new grant.

Reject unsupported major versions, malformed/oversized/deep input, duplicate IDs, cross-extension namespace collisions, unsafe property names/prototype merges, cycles, invalid numbers, out-of-grid rectangles and unknown action references before mutation. Unknown display/resource types render inert bounded text/structured output; they must not infer an operation from a URL or label. Unknown layout versions retain the last-good layout and show an explicit compatibility error.

The registry is compiled and trusted: each entry declares namespaced type/version, input/prop validator, allowed action bindings, render/update/dispose functions and supported states. Untrusted descriptors choose only registered entries. No `eval`, function constructor, inline handler string, arbitrary selector/CSS, remote script/module, network endpoint, file path or injected markup. Extension page/widget/template contributions are declarative data only. P8 does not implement arbitrary plugin installation or a new extension manifest protocol; use reviewed local descriptors over installed approved capabilities first. Any external contribution channel needs its own exact schema/security/compatibility slice.

Proposed **UI-only safety budgets for plan review**, to be validated in P8-B before activation:

| Input/state | Proposed initial bound |
| --- | --- |
| Imported presentation/layout envelope | 1 MiB UTF-8 before JSON decoding |
| Nested descriptor/container depth | 16 |
| Widgets / layout containers per workspace | 128 / 32 |
| Stored workspace count | 16 |
| Widget title / configured free-text prop | 128 / 512 characters |
| Local layout command undo history | 50 bounded commands per active workspace; within total byte budget |
| Retained serialized layout/configuration plus undo across the UI | 8 MiB application ceiling; browser quota may be lower |

These are proposed caps on user-authored presentation data, not capacity measurements, public API promises, runtime quotas or whole-browser RAM limits. Retain only current bounded in-memory preview; avoid full-layout copies per drag event. Reject before applying when a cap/storage quota is reached. Changing these numbers after approval requires a documented reason and boundary tests, not hidden limit expansion. Existing runtime/MCP/provider limits remain untouched.

## 7. Permission-aware action dispatch and view lifetime

Build a trusted semantic action catalog before adapting legacy pages. Classify each existing call as saved metadata, discovery/probe, local chooser, explicit fresh read, consent, grant change, media/session start/stop, configuration save or potentially irreversible transfer/physical action. HTTP GET does not prove absence of effects. Descriptors cannot supply arbitrary path/method/body/function names or call `switchTab` loaders.

All dispatch goes through the existing origin-bound local session client and trusted controller. Preserve exact captured resource/peer/session ref, runtime incarnation and generation across awaits; re-check current selection on publication. UI disabled state is not authorization. Backend purpose, local ingress, grant, revocation, bounds and lifecycle fences remain mandatory. No automatic 401 rebootstrap/replay, duplicate fresh action, implicit provider fallback or resend after uncertain delivery. An error/save failure remains an error; timeout does not mean native work stopped.

Render, mount, layout import, preview, restore, undo and resize must not initiate fresh provider/media/AI/automation work. Metadata needed by a view uses a reviewed allowed saved-read adapter; new effects require explicit user actions. Existing pages with effectful navigation must be adapted deliberately, retaining their old path until equivalent explicit behavior is tested.

Each mounted view owns an AbortController/disposable group for its UI readers, listeners, timers, observers and view-only subscriptions. Unmount fences old-generation updates and releases these resources. Share existing state/signal feeds rather than creating one poller per widget. Do not kill an independently authorized headless job when a widget closes. Conversely, preserve existing incoming-media consent rules: deny-first focus, Tab/Escape/focus return, expiry and visibility/pagehide detach cannot be bypassed by hiding/reparenting a consent panel. Keep one active media/controller owner and actual late-track/native cleanup.

## 8. Presentation workspaces and persistence

Implement manual create/rename/switch/reset, widget drag/reorder/resize/hide/pin/lock, search/filter/group and capability-based placement. Provide keyboard/menu alternatives for every pointer-only change. Ship a Default template and reviewed Developer/Research Lab/IoT/Multi-Camera/Physical AI/Industrial/Custom template descriptions; unsupported capabilities remain visible as unavailable, not auto-substituted with another physical resource. Templates are UI layouts, not jobs.

Commands follow **preview -> validate -> apply with expected revision -> persist -> publish**, with cancel and bounded undo/redo. Undo reverses presentation only; it never replays a read, sends a file or changes consent. Resource values and exact live selection/session tokens are not persisted into layout data. Layout export/import excludes credentials, private endpoints/files, device identity/grants, chat/media/AI payloads and native handles. Saved bindings describe capability roles and require explicit fresh selection/approval when needed after restart.

Recommended initial store: a new versioned UI-only key/envelope in existing origin-local browser storage, isolated from current theme/chat/authority keys. Use last-good complete configuration and a disposable edit copy; validate old/new versions and migration on test copies. Storage failure is visible and does not claim durable save or destroy the prior layout. No automatic cloud sync, new Core storage schema or database dependency.

Revision compare-and-set must not be faked by a read/check/write sequence in `localStorage`, which has no cross-tab transaction. Prefer a feature-detected browser-wide coordination mechanism, such as the [Web Locks draft API](https://www.w3.org/TR/web-locks/), over one bounded complete-record write, with expected-revision validation and storage-event invalidation. This is a design candidate, not verified browser support or a security boundary. Validate two actual contexts; if coordination is unavailable, fail closed for competing durable edits and offer explicit export/session-only layout instead of silent last-writer success. Different browser profiles/origins do not share a claimed lock or layout. No UI storage lock replaces runtime resource admission.

## 9. Desktop windows, panels and floating assistant

First implement **in-app** tabs, docking, floating panels, minimize/maximize/restore, bounded z-order and persistent safe geometry. Constrain geometry to the viewport, clamp after resize/zoom, restore focus to the invoking control, keep modal content separate from background panels, and avoid offscreen/lost controls. Test overlapping panels, keyboard cycling, narrow viewport and recovery/reset. A panel is a presentation instance, not a second controller/session or OS window.

Retain active Edge/Chrome app-window launch, tray/startup and bootstrap behavior. Native detachable OS windows, multi-monitor placement, independent browser contexts, DPI and application-close coordination require a separate feasibility/design review before commitment. Do not activate dormant GDI code or assume `window.open` safely transfers credentials, consent or provider ownership. Native multi-window availability is not a P8 promise; in-app functionality has its own explicit acceptance.

The assistant launcher is bottom-right, collapsed by default, accessible by keyboard, resizable and explicitly closeable. Reuse existing saved-context Agent Connections and My AI/Nearby AI capabilities with their current disclosures, request cancellation and remote-context consent. Model output remains inert and distinct from authoritative observations. Layout suggestion preview can use the same validator/revision commands; applying a suggestion requires a deliberate user review. New autonomous agents, memory engines, background tasks, provider permissions or writable MCP tools are outside P8. Actual agent-initiated layout mutation remains separately gated by the execution plan.

## 10. Phased implementation and gates

No slice below is implemented or authorized by writing this plan. After approval, preserve a source baseline per slice, run only meaningful affected checks, stop on regressions, and record exact rollback ownership. Do not make the entire UI switch in one patch.

| Slice | Work and likely touch points | Exit before proceeding |
| --- | --- | --- |
| P8-A - parity and design foundation | Existing CSS/HTML, proposed token/component/shell modules; finalize action/effect catalog; no feature route replacement | Existing feature/element mapping reviewed; tokens/dark-light/focus and offline font fallback demonstrated; no API/authority changes; old UI stays active |
| P8-B - safe declarative core | Proposed schema/registry/renderer/action modules and colocated JS tests; explicit static asset allowlist tests if assets added | Known/unknown/poison/limit/revision fixtures; no code/URL injection; render/import/provider-call count zero; proposed UI budgets reviewed |
| P8-C - passive vertical slice | Resource Registry/Saved Resource Workspace adapter over existing snapshots, beside existing pane; explicit read remains old controller | Real saved DTO/stale/SIMULATED/denied/error parity; exact target/generation; no provider read on layout/render; replacement shown in actual browser |
| P8-D - workspace and in-app panels | UI workspace/panel modules, local presentation store, layout editor/template/import/export/undo | Corrupt/quota/old-version/conflict/multi-context/resize/focus/dispose tests; no credentials or live-session restore; old layout recoverable |
| P8-E - CONNECT parity | Home/Devices/Chat/Files/Camera/Screen/Audio/Calls adapters; Device Groups honestly unavailable | Per-feature selection, delivery uncertainty, privacy/consent/Stop/late cleanup and light/dark keyboard parity; no group backend invention |
| P8-F - BUILD and ORCHESTRATE | Extension Center/Protocols/MCP/Workspace/AI/Sessions and narrow task/rule views | Existing limited controls preserved; exact four MCP contracts; P9/marketplace/workflow gaps labeled; assistant collapsed; no new agent automation |
| P8-G - SYSTEM/global parity | Health/security/log/settings/notifications adapters; existing diagnostic facts, bounded logs and notifications | Unknown/stale/storage/legacy trust warnings retained; no fake health/encryption/session totals; profile/persistence and incoming actions preserved |
| P8-H - integrated validation and controlled default | One selected shell/controller per page; source/asset/security review; final visual/accessibility/parity report | Affected and consolidated gates pass on frozen UI epoch; Core graph/CLI/MCP unchanged; no remaining changed-screen blocker; only then retire superseded presentation |

P8-C establishes one safe vertical slice before complex media/UI migration. Page groups may be split into smaller reviewed patches; do not reorder to migrate high-risk controls before their shared security/lifetime primitives exist. Keep the old usable view until its specific replacement is verified, and never mount both versions' pollers/consent/media controllers concurrently. A fallback selects presentation only, using the same backend; it cannot create another authority or widen access.

## 11. Automated and executable validation plan

Planning/checkpoint does **not** rerun accepted migration tests. After actual implementation changes, use this matrix to select affected checks and meaningful integration boundaries:

| Layer | Required cases / evidence |
| --- | --- |
| Pure schema/registry | Exact/over caps, deep/cyclic/duplicate/prototype/unsafe-value input; unknown types/versions/actions; stable fallback and prior layout unchanged; no provider effects |
| Actual controller VM/DOM doubles | Real existing JS controller loading, deterministic fetch/media/timer fakes; stale/revoke/abort/duplicate/selection-change and save-failure paths; no extra handlers or old updates |
| Workspace/panel state | Preview/cancel/expected-revision apply/undo/redo/restart, failed storage, safe import/export, conflicting tabs, offscreen/overlap/reset, repeated mount/unmount and shared subscription counts |
| Auth/action/Go boundary | Existing local session, 116-route ingress golden, strict command envelopes/replay fence, origin/purpose/expiry, same-owner and write-before-shutdown; explicit read once, ambiguous transfer never replayed |
| Real browser behavior | Deterministic synthetic routes/profile; keyboard-only flow, Tab/Escape/focus return, drag/resize keyboard alternatives, scroll/text selection, DOM event execution, dark/light, reduced-motion/high-contrast, network denied fonts, actual layout screenshots |
| Visual/accessibility matrix | Initial existing 1200x780 launch size, 1024x768/narrow reflow, 1920x1080, and representative 4K display at appropriate DPI; 100/125/150/200% scale/zoom as applicable; measure actual text/control visibility, not pixel identity to upscaled art |
| Media/lifecycle fixtures | No capture on render/import/pending/hidden state; approval deny-first, expired/revoked exact session; late track cleanup, Stop, pending native completion and view detach; injected providers first, hardware separate |
| Performance | Baseline changed DOM/renderer with bounded 100/1,000/10,000 descriptor fixtures and repeated view switches where useful; measure render work/latency/fanout/timers/heap with environment; virtualization only if justified; no hardware/SLA claim |
| Application integration | Full JS including existing installer/CLI fixtures; affected Go handlers/assets; full Windows normal/race/minimum/strict checks at final integrated source boundary as warranted by Go/native changes; module/scoped security review when reachable code/assets change |
| Core/consumer preservation | Selected dependency sets keep UI/WAN/ZIP out of independent Core; denied routes and one-owner tests remain; actual fixed-output CLI/MCP saved-read/restart/revoke/EOF compatibility when host/source changes justify build/live validation |

Existing Node `node:test`/VM suites do not execute real HTML/CSS or prove keyboard, screen reader, pointer or window behavior. Real-browser visual/accessibility evidence for changed UI is a **required future P8 gate, NOT RUN now**, not waived by P7's original browser deferral. Choose available approved browser tooling first; if connection/tool prerequisites are unavailable, retain that blocker and present the smallest concrete remedy rather than claiming PASS. New tooling/install/dependency requests require specific authorization before setup. Do not activate the user's installed app, physical media or private profile to create screenshots.

Use synthetic/redacted deterministic fixtures for screenshot/trace capture. Never store bootstrap URLs/tokens, keys, user chat/media, private endpoints or live device identifiers in test artifacts. Keep current permission denial and fallback negative cases meaningful; do not weaken goldens or suppress warnings to match a redesign. Hosted Actions remain NOT RUN until actually executed, regardless of local script success.

## 12. Risks, exclusions and decisions

| Item | Plan disposition |
| --- | --- |
| Independent Core and functional old UI | Mandatory invariants in every slice; no domain/UI coupling or duplicate authorities |
| Existing effectful legacy navigation | Catalog and adapt explicitly; generic descriptors cannot trigger its loaders |
| UI storage/concurrent contexts | New presentation-only format; bounded migration on copies, explicit conflict/error and last-good behavior; no Core/user-data migration |
| Unsafe extension/model data | Trusted compiled registry, bounded declarative validator, inert text fallback, no executable contributions |
| Visual mockup inconsistencies | Written flat navy, real data and current authority win; retain actual light-theme behavior |
| Native detachable/multi-monitor | Separate feasibility scope, currently NOT IMPLEMENTED/NOT RUN; not inferred from in-app panels |
| Optional grid/chart/UI dependencies | None selected; reuse simple native web/CSS patterns first, separately review any demonstrated need |
| Android/legacy identity/Nearby-WAN/ZIP/H:transfer/hardware/deployed | Remain their recorded DEFERRED/UNRESOLVED/NOT RUN integration milestones; P8 visual work grants no policy cutover |
| Public SDKs and future platform reservations | README-only NOT IMPLEMENTED; P9 or separately approved future work |
| Hosting/release | No remote settings, push, signing, publication, automatic update or release preparation |

Approval of this plan should settle the incremental sequence, same-stack strategy, UI-only budget proposals, presentation persistence/conflict behavior, browser validation requirement and old-UI fallback rule. Any unresolved numeric/storage/tooling choice must be made concrete before its dependent implementation slice. No need to reapprove unrelated P7 tests or repeat them during planning.

## 13. Rollback, completion and next action

Per slice, capture exact before/after hashes and own only changed assets/controllers/tests and local presentation-format migrations on disposable copies. Reverse only matching owned hunks; preserve chat/settings/grants, Core stores, private configs, profiles, backend owners and accepted checkpoints. Existing UI can remain selectable until the new view passes its gates, but never duplicate active providers/pollers to implement fallback. Undoing a layout is not an operation rollback. A committed implementation would use a separately approved revert, not reset/stash/history rewriting.

P8 exit requires the 20-screen capability/status inventory, complete parity for existing functions, validated schemas/registry/dispatch/layout/window lifetimes, manual/offline operation, actual changed-screen browser/accessibility evidence, affected/integration/security gates and preserved Core/CLI/MCP contracts. Future backend pages may remain clearly planned only where their underlying capability is outside P8; missing migration of an existing feature is a blocker. Native hardware/deployed success cannot be fabricated from source/VM tests. Report every remaining failure or unexecuted requirement and obtain a concrete scope decision if needed.

**Next action: maintainer review of this plan. No P8 implementation, dependency setup, source restructuring, regression rerun, push or release action is performed by this preparation.**
