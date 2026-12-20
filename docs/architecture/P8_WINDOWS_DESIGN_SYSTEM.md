# P8-A Windows Desktop design system and visual completion

16 December 2026 current Home grammar: use shared semantic container/control
borders, hover/pressed surfaces and selected variants for dark/light themes.
Separate cards through surfaces and subtle1px boundaries; keep selected markers,
keyboard focus and forced-color outlines explicit. Hover applies only to controls
with existing actions; static/disabled panels never imply click authority. Color
transitions do not move layout and respect reduced motion. Keep Home's restored
16px menu/24px icons and responsive rail; no density change in this styling slice.

The reusable assistant inherits surface/text tokens, uses a compact header with
named resize/close icons and concise content, and retains its explicit existing
AI-page action. It is not a new prompt, model or resource dispatcher. Scope-owned
Escape/focus cleanup and bounded native CSS resizing remain.12 affected Node/28
isolated Edge checks pass; full visual approval and other screens remain pending.

Current Home update,15 December2026: ten trusted widgets, presentation schema,
customizable original template and bounded layout editor are locally validated.
Sidebar version/footer and accessible icon rail follow the latest instruction.
Only this necessary Home framework subset is approved; broader library work and
other screens remain held. Samples are exclusively visual-test fixtures; see
[current Home comparison/evidence](../development/P8_HOME_ORIGINAL_REVIEW.md).

15 December 2026 latest steering: **Home original first; other screens/B held.**
See [the Home visual review](../development/P8_HOME_ORIGINAL_REVIEW.md). The current
icon inventory is87 pinned Fluent SVGs plus21 custom vectors. Earlier broad
component completion scope below remains historical and partly unvalidated.

15 December 2026. **Visual acceptance reopened by the maintainer; validation in
progress. P8-B is held.** Reuse the existing foundation; earlier technical PASS
records do not certify the additional design requirements. This work is solely
for the Windows Desktop client under `apps/windows/internal/ui/web/`.

## Visual sources and precedence

All 20 [original references](../design/windows/NearMitra_AI_Desktop_UI/Originals/)
were individually reviewed again. The [design review](P8_UI_DESIGN_REVIEW.md)
records the original/upscaled distinction. Written flat navy, light/dark,
truthful states, permission/lifetime boundaries and existing functionality take
precedence over illustrative numbers, heavy glows and future controls in images.

The common visual grammar is a grouped sidebar, page icon/title/subtitle,
contextual toolbar/tabs, compact summary strip, selectable list/table with an
inspector, state/source rows and a bottom status area. The floating assistant
starts collapsed and remains a non-modal, resizable overlay. Native titlebar
controls, detached windows and multi-monitor behavior are outside this work.

## Icon and vector asset contract

Microsoft [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons)
are the standard navigation/action glyphs. The curated 70-file 24px Regular and
selected Filled subset is pinned at `acc9fdaa5aa29883ff9acf9b5c944c18d2eb7331`.
[Upstream paths and hashes](../../third_party/fluentui-system-icons/manifest.json),
[MIT license](../../third_party/fluentui-system-icons/LICENSE) and
[notice](../../third_party/fluentui-system-icons/NOTICE) are retained. No npm,
React, Flutter, icon-font or runtime library is installed.

Five original NearMitra vectors provide the connected-device mark, assistant,
empty devices/resources and permission-review illustration. They are flat
presentation assets inspired by existing NearMitra artwork, not new installers,
capability guarantees or a replacement for the existing application logo.

`assets/icons/registry.js` is the sole icon construction API. Consumers select
trusted IDs, supported sizes and Regular/selected Filled variants. Geometry is
compiled offline from checked SVGs using `scripts/windows/compile-ui-icons.py`.
Only fixed passive SVG nodes/attributes are permitted. No descriptor supplies
SVG markup, paths, URLs, event handlers, scripts or executable contributions.
Unknown IDs resolve to the safe help glyph. Icons inherit semantic theme color;
decorative icons are hidden from assistive technology and icon buttons retain
explicit accessible names. SVGs and runtime modules require exact Go embeds,
explicit URL/MIME entries and secure load order after `local-session.js`.

## Twenty-screen component map

This maps reusable presentation patterns, not completed replacement pages or
authorization to create missing backends.

| Screen / icon ID | Reusable reference patterns | Preserved limitation |
| --- | --- | --- |
| Home / home | Summary strip, device hierarchy/detail, action tiles, source/activity rows | No invented totals or health |
| Devices / devices | Filter toolbar, selectable rows, inspector tabs, capability chips | Exact selected peer/generation; explicit operations |
| Device Groups / groups | Group list, topology placeholder, inspector/templates | Planned; no group backend |
| Chat and Files / chat | Conversation list/composer, message/file cards, progress | Delivery uncertainty/cancellation; no replay |
| Camera and Screen / camera | Media frame, source picker, session/Stop controls | No capture on mount; group camera future |
| Audio and Calls / audio | Call list, source/output fields, level display, controls | Actual consent/session ownership; no fake meters |
| Resource Registry / resources | Semantic table, filters, inspector, freshness/source | Saved projection; generic catalog absent |
| Extension Center / extensions | Profile cards, enable/pairing fields, status/errors | Existing profiles; no marketplace |
| Protocols and Adapters / protocols | Adapter/capability table, configuration inspector | Configured/available/implemented distinct |
| MCP and SDK / mcp | Setup steps, code/configuration display, tool list | Four tools; public SDKs remain P9 |
| Workspace / workspace | Template picker, canvas/panel toolbar, revision/undo | Presentation layout; no workflow backend |
| AI Agent / ai | Conversation/provider fields, reviewed context, assistant | Existing AI limits; no new autonomy |
| Sessions / sessions | Actual operation table/detail, duration/state/Stop | No universal session inventory |
| Tasks and Workflows / tasks | Supported workflow list, schedules/history | Existing replay/audio/relay only |
| Rules and Triggers / rules | Typed conditions/schedules, status rows | No generic rule engine |
| System Health / health | Metric tiles, labeled gauges, service/chart frames | Unknown/stale; no fabricated uptime |
| Security and Trust / security | Trust list, identity/permission detail, confirmation | No identity migration or security clearance |
| Logs and Diagnostics / logs | Selectable logs, severity filter, results table | Bounded/redacted facts only |
| Settings / settings | Categories, labeled fields/switches, theme/save/error | Existing settings; no new telemetry/update backend |
| Notifications / notifications | Filters, list/detail, unread/preference rows | Existing consent/Stop; durable service absent |

## Component and theme acceptance

Reusable modules cover icon/text buttons, cards/status, labeled fields/selects/
switches, manual keyboard tabs, modal dialogs, action menus, selectable collections
and inspectors, disclosure hierarchies, bounded sortable/paged tables, banners,
progress, gauges and structured/log displays. The component showcase must label
its synthetic fixtures and must never be reported as runtime device data.

Use scoped semantic tokens, Segoe UI/system font fallbacks, consistent spacing,
flat navy/white surfaces and restrained active/focus accents. Distinguish unknown,
missing, loading, empty, stale, offline, denied, failed, unavailable, planned and
SIMULATED data. Zero is not missing. Text remains selectable. Disabled reasons,
pending/cancel states, focus return and failure feedback are visible beyond color.

The reopened gate requires source/hash/license/SVG safety checks; exact embedding,
MIME/alias/load-order tests; affected component/security tests; and actual browser
keyboard, focus, tabs/menu/dialog, list/table, assistant, icon contrast, forced
colors, reduced-motion, font fallback, desktop-size/narrow-window and visual
checks. Preserve failed receipts. Screenshots need visual review; DOM doubles
alone cannot establish CSS or accessibility. Screen-reader, OS DPI, physical
media, installed builds and deferred integrations retain their separate limits.

No Core/runtime/Android source, backend owner, operation permission, technology
stack, dependency pin, hosted/remote setting or release scope changes. Existing
default UI and paused partial B source stay preserved. Evidence and rollback:
`build/p8-a-visual-completion-20261215/`; final acceptance is pending the executed
checks, not implied by this document.
