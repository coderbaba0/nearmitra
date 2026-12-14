# P8 desktop design references and source review

14 December 2026. **READ-ONLY REVIEW COMPLETE; PROPOSED IMPLEMENTATION PLAN, NOT UI IMPLEMENTATION.** Baseline: local migration checkpoint `d848020b70d32286295a3ef1fdc5bad5186fcaef`. The complete Master Architecture590lines, Section17/17.1 and the P8 execution requirements were reconciled with existing desktop sources and local art. No live application/browser, test suite, hardware/model or dependency setup was activated.

## Available references and precedence

The complete [design pack README](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/README.txt) and [20-screen index](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Screen_Index.jpg) are present. The pack contains20original mockups and20enhanced counterparts, grouped CONNECT6 / BUILD4 / ORCHESTRATE5 / SYSTEM4 / GLOBAL1. All20unique originals, the index and11historical Windows screenshots were visually reviewed. Enhanced counterparts were inventoried; duplicate raster upscales were not treated as independent design evidence.

Per the pack's own README, originals are approximately1670x941pixels. Enhanced3840x2160images are Lanczos-resampled and sharpened raster upscales, not native4Krenders or vectors. Security & Trust was generated to fill a missing design page. Source variants differ in navigation/glow/assistant composition; there is no single exact-pixel design system to copy uncritically.

Use this precedence:

1. Latest maintainer authority and approved scope.
2. [Master v3](NearMitra_Master_Architecture_v3_FINAL.md) and [P8 execution requirements](../governance/NearMitra_Autonomous_Execution_Plan_v1.md), including flat navy, safe schema boundaries and collapsed assistant.
3. Actual current source/contracts and accepted Core/integration boundaries for capability and status truth.
4. Local mockups for information architecture/composition; older screenshots for historical feature/parity context.

No fidelity-critical screen reference is missing. No tracked FIG/Sketch/XD or separate vector screen-design source was found in the public source inventory. Working HTML/installer/test assets are implementation references; the management DOCX is governance, not another UI spec. The existing pack stays at its tracked legacy path; this preparation performs no further restructuring or image generation.

## Complete 20-screen visual inventory

| # | Screen | Original | Enhanced reference |
| --- | --- | --- | --- |
| 1 | Home | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/01_Home_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/01_CONNECT/01_Home_4K.png) |
| 2 | Devices | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/02_Devices_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/01_CONNECT/02_Devices_4K.png) |
| 3 | Device Groups | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/03_Device_Groups_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/01_CONNECT/03_Device_Groups_4K.png) |
| 4 | Chat and Files | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/04_Chat_and_Files_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/01_CONNECT/04_Chat_and_Files_4K.png) |
| 5 | Camera and Screen | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/05_Camera_and_Screen_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/01_CONNECT/05_Camera_and_Screen_4K.png) |
| 6 | Audio and Calls | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/06_Audio_and_Calls_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/01_CONNECT/06_Audio_and_Calls_4K.png) |
| 7 | Resource Registry | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/02_BUILD/07_Resource_Registry_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/02_BUILD/07_Resource_Registry_4K.png) |
| 8 | Extension Center | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/02_BUILD/08_Extension_Center_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/02_BUILD/08_Extension_Center_4K.png) |
| 9 | Protocols and Adapters | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/02_BUILD/09_Protocols_and_Adapters_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/02_BUILD/09_Protocols_and_Adapters_4K.png) |
| 10 | MCP and SDK | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/02_BUILD/10_MCP_and_SDK_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/02_BUILD/10_MCP_and_SDK_4K.png) |
| 11 | Workspace | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/11_Workspace_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/03_ORCHESTRATE/11_Workspace_4K.png) |
| 12 | AI Agent | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/12_AI_Agent_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/03_ORCHESTRATE/12_AI_Agent_4K.png) |
| 13 | Sessions | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/13_Sessions_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/03_ORCHESTRATE/13_Sessions_4K.png) |
| 14 | Tasks and Workflows | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/14_Tasks_and_Workflows_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/03_ORCHESTRATE/14_Tasks_and_Workflows_4K.png) |
| 15 | Rules and Triggers | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/15_Rules_and_Triggers_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/03_ORCHESTRATE/15_Rules_and_Triggers_4K.png) |
| 16 | System Health | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/16_System_Health_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/04_SYSTEM/16_System_Health_4K.png) |
| 17 | Security and Trust | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/17_Security_and_Trust_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/04_SYSTEM/17_Security_and_Trust_4K.png) |
| 18 | Logs and Diagnostics | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/18_Logs_and_Diagnostics_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/04_SYSTEM/18_Logs_and_Diagnostics_4K.png) |
| 19 | Settings | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/19_Settings_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/04_SYSTEM/19_Settings_4K.png) |
| 20 | Notifications | [Original](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/Originals/05_GLOBAL/20_Notifications_Original.png) | [Raster upscale](../../nearmitra-windows-app/NearMitra_AI_Desktop_UI/05_GLOBAL/20_Notifications_4K.png) |

## Historical application screenshots

These11files in screenshot/windowsapp are dated implementation imagery, not fresh runtime validation. They do not override current source, privacy fixes, availability limits or the flat-navy written requirement:

- [0.png](../../screenshot/windowsapp/0.png) - 1918x1032.
- [04.png](../../screenshot/windowsapp/04.png) - 1919x1042.
- [05.png](../../screenshot/windowsapp/05.png) - 1905x1045.
- [06.png](../../screenshot/windowsapp/06.png) - 1919x1022.
- [07.png](../../screenshot/windowsapp/07.png) - 1919x1029.
- [08.png](../../screenshot/windowsapp/08.png) - 1919x1014.
- [09.png](../../screenshot/windowsapp/09.png) - 1891x1019.
- [1.png](../../screenshot/windowsapp/1.png) - 1916x1019.
- [10.png](../../screenshot/windowsapp/10.png) - 1919x997.
- [11.png](../../screenshot/windowsapp/11.png) - 1908x1018.
- [3.png](../../screenshot/windowsapp/3.png) - 1919x1044.

## Design requirements to preserve

- Shared CONNECT/BUILD/ORCHESTRATE/SYSTEM navigation order and global Notifications; one common shell rather than separate sidebar implementations per page.
- Flat dark navy app/cards, subtle borders, readable typography and consistent spacing/icons. Glow only for active/selected state; no per-card gradients. Existing light-theme preference remains functional.
- Common page/header/search/filter/tabs/status/detail, forms/dialogs, data tables and bounded logs/charts/media. States include loading/empty/stale/denied/offline/failed/unavailable/planned with actual source age/provenance.
- Bottom-right assistant launcher collapsed by default, resizable overlay when opened, keyboard close and focus restore. No permanent chat panel or mandatory model.
- Resource, operation and presentation contracts stay separate; trusted registry and safe structured fallback. Layout/render/import cannot grant permissions or activate providers.
- In-app docking/floating/tabs/resize first. Native detachable/multi-monitor behavior is separate feasibility, not established by drawn window chrome.

## Resolve illustration conflicts before implementation

| Illustration | Written/source-grounded treatment |
| --- | --- |
| Broad gradients/neon/hero images | Use flat navy/subtle borders and restrained selected glow; do not add art dependencies to recreate decoration |
| Device totals, version labels, rates, confidence and green-ready/encrypted/store-online badges | Bind actual facts with age/error/scope or show unknown/planned; do not ship screenshot sample values as telemetry/security claims |
| MCP/SDK mockup's Flutter/JavaScript downloads and eight tools | Existing four tools stay unchanged; only future public Go/Python/Android SDKs in P9, all pending/reserved |
| Marketplace/local install/GitHub import | Existing approved profiles/pairing only; no arbitrary plugin installation or new distribution authority |
| Agent builder/memory/YOLO/tasks/rules/group media | New backend capabilities are not authorized by P8; preserve current narrow functions and label unsupported controls |
| Camera previews/recording/screen/audio toggles | Preserve actual peer/session/OS consent and explicit action/Stop; no capture from a layout or mock state |
| Auto-update/telemetry/cache controls | Map only supported existing operations; no remote install, broad data deletion or telemetry enablement from artwork |

## Existing source tokens and reuse

[style.css](../../apps/windows/internal/ui/web/style.css) already has CSS variables and light/dark overrides. Current dark values include app`#0F141C`, titlebar`#161D29`, ribbon`#1A2230`, card`#1C2638`, border`#243044`, bodytext`#E2E8F0`, muted`#94A3B8` and accent`#10B981`. The master specifies visual roles, not mandatory numeric hex values. Native theme.go has a different palette; a unified contrast-validated token system is future work, not a claim that both renderers already match.

Reuse native buttons/forms, escaped text, cards/statuses, dialogs/toasts/progress and existing controller seams before adding a library. Current style includes gradients/glass effects and globaluser-select:none, so consolidate incrementally and test text selection, keyboard focus, high contrast, reduced motion, scaling and narrow windows. Current index uses optional external Google Fonts; offline manual UI must remain usable on system fallbacks without adding a mandatory CDN or bundled font dependency silently.

The active launcher is Edge/Chrome app mode at initial1200x780, with authenticated loopback bootstrap. The dormant native GDI MainWindow is not the active desktop host. Existing asset embedding/whitelisting is explicit and must be updated/tested with new files, not replaced with arbitrary directory serving.

## Evidence and limits

Read-only inventories/hashes and source/security/design findings are local under `build/p8-preparation-20261214/`. The public [feature parity matrix](../development/P8_UI_FEATURE_PARITY.md) and [implementation plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md) synthesize these findings. Saved review records and documentation/source-preservation checks were verified during preparation; they are source/design review evidence, not independent executable acceptance or approval to implement.

No P8 runtime/browser/accessibility/visual tests have run, no implementation exists, and no new framework/tool dependency is selected. Existing migration validation remains accepted on its source epoch. Real changed-UI browser/accessibility evidence is a proposed P8 implementation exit gate; hardware/deployed/legacy identity/Android/WAN/ZIP/H:transfer and hosted-CI statuses remain explicitly unchanged. Maintainer plan approval is the next action.
