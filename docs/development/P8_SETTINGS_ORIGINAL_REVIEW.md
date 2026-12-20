# P8 Settings - Original and existing backend review

## Current correction - top tabs only

17 December 2026. The maintainer removes the duplicate internal Settings sidebar.
Only the eight existing top tabs now select categories. The form fills the entire
available workbench width, including short/scaled laptop viewports; the main app
sidebar and its19 entries/collapse behavior remain intact. Dynamic widgets/layout,
all settings actions, accent persistence,64-avatar picker, saved-device metadata,
private drafts and consent/Core/default UI retain their existing owners.

1,531 web tests/118 files and26 isolated Edge groups PASS. Both themes and three
viewport/DPR combinations assert no inner sidebar, exact form/workbench width,
top-tab keyboard/category access and unchanged global navigation. Six typography/
12 geometry samples and14 screenshots are synthetic API/native fixtures. Secure
asset/module/order inputs are unchanged; earlier exact Go asset PASS is retained,
not rerun. No P7/migration/hosted-CI or physical validation was repeated.

Idle path/hash/port-verified owned preview34312 gracefully retired through the
existing authenticated command. Runtime26776/visible Edge4520 now serves263
public assets byte-for-byte from source at the same output/cache/launcher. No
forced/installed stop, portable package or user-setting mutation was performed by
verification. Normal configured startup remains explicitly approved. Production
and three test packages, all prior work/private data/history/licenses are preserved.

Evidence: existing build/p8-home-preview-20261215, settings-tabs-before.json
(1,838 known public inputs/12 beforetexts), settings-tabs-node-final.json,
browser-settings-tabs-2026-12-17T13-55-38-892Z/result.json, settings-tabs-preview-assets.json,
settings-tabs-final-result.json and settings-tabs-owned.patch. The first browser
preparation incorrectly expected20 main-navigation entries; actual source has19,
with Notifications as a separate global screen. That failed receipt is retained;
corrected execution keeps all functional/layout assertions. Hosted CI NOT RUN;
historical8/8 and all deferred integration gates retain their accepted scope.

The large banner and duplicate internal category list are both removed by explicit
maintainer instruction. The remaining original controls and dynamic top tabs keep
all category functionality. [Current comparison](../../build/p8-home-preview-20261215/settings-tabs-comparison.html).
Earlier inner-sidebar descriptions/receipts below describe previous source epochs.

## Current refinement and validation

17 December 2026 maintainer correction: the large Settings banner is removed.
The reclaimed area now belongs to the category editor. A shared presentation-only
accent owner applies eight source-controlled accessible presets immediately across
all eleven implemented P8 pages, dialogs and shared controls in dark/light themes.
The bounded local preference is separate from runtime configuration, permissions
and layout records; invalid storage is preserved, and save failure reports session
mode. Cross-window updates and focus remain stable. Status danger/warning/success
and brand RGB retain their separate meanings. No OS-wide accent is changed.

Saved media preferences now show real names and validated avatars/device icons
from existing reported/WAN/LAN metadata. Exact IDs/known aliases take priority;
legacy IP/name matching requires an unambiguous existing observation and stays
qualified as unverified. Display matching never changes the original saved action
target or authenticates a peer. Metadata remembered only in the current Settings
lifetime helps known offline rows; unresolved identifiers remain Unknown saved
device. No second identity registry or persistent metadata store was introduced.

The reusable profile editor offers64 named Unicode avatar choices, custom emoji,
live name/icon preview, roving keyboard/scrolling and the existing explicit Save.
Changing a preview or cancelling sends no profile request. Captured drafts, secret
clearing, consent, pending cleanup and failed persistence behavior are preserved.

Final1,531 web tests/118 files and26 isolated Edge groups PASS. Four secure
embed/MIME/alias/load-order tests per exact Go1.26.12 (3.403s) and minimum1.25.0
(3.156s) PASS. Accent12, Settings controller44 and view/component41 focused tests
are included in the full suite. Real-browser checks cover global persisted color
across all eleven pages/reloads, avatar choice/preview/keyboard/cancel, actual saved
fixture names, both themes and three effective laptop viewports. Six typography/
12 geometry samples and14 screenshots are synthetic API/configuration evidence;
no real registry/Explorer/provider/device, deployed or screen-reader claim.

Verified-idle owned preview9856 retired through authenticated graceful shutdown.
Current runtime34312/visible Edge4520 serves all263 source assets byte-for-byte.
Same launcher/output/cache only; no forced/installed stop or new portable package.
Configured normal startup remains explicitly approved. Verification issued no
physical command. Production and three physical-test bundles remain preserved.

Evidence in existing build/p8-home-preview-20261215: settings-polish-before.json
(1,833 known public inputs/18 owned beforetexts), settings-polish-node-final.json,
settings-polish-assets-final.json, browser-settings-polish-2026-12-17T13-37-17-600Z/result.json,
settings-polish-preview-assets.json, settings-polish-final-result.json and
settings-polish-owned.patch. Preserve initial requirement-change/test-double and
browser fake-peer allowlist preparation failures. No successful P7/migration test
was repeated. Current hosted CI/physical NOT RUN; historical8/8 and all deferred
Android/trust/WAN/ZIP/H:folder/hardware/deployed requirements keep their scope.

Source additions: [shared accent owner](../../apps/windows/internal/ui/web/themes/accent.js),
[palette tokens](../../apps/windows/internal/ui/web/themes/accent.css) and
[reusable avatar catalog/picker](../../apps/windows/internal/ui/web/components/profile-avatars.js).
Accent storage is strictly `{version:1,accent:<known preset>}` under
`nearmitra.ui.appearance.v1`; it cannot carry CSS, paths, permissions or secrets.
This is local to the browser profile/origin, not cross-device sync or Windows OS
configuration. UI-only accent remains usable offline without enabling API access.
[Current comparison](../../build/p8-home-preview-20261215/settings-polish-comparison.html).
Historical initial Settings implementation evidence follows below unchanged.

17 December 2026. **IMPLEMENTED; AFFECTED GATES PASS; LOCAL PREVIEW READY; OWNER VISUAL REVIEW NEXT.**
The latest maintainer instruction advances directly to SYSTEM Original19, Settings,
using the current dynamic Windows framework and every existing supported settings
flow. It supersedes the previous MCP-only screen hold for this Settings slice.
This review does not authorize a new backend, dependency, permission authority,
updater, profile migration or public SDK. Existing Core/default UI and prior P8
screens, source, private data, test packages and Git history remain preserved.

Reference: [19 Settings Original](../design/windows/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/19_Settings_Original.png).
The reference has eight categories in a top tab strip and an inner category list,
a Settings hero, central category editor, About panel, System Preferences and Data
and Maintenance cards. Its language/accent/update/performance/cache/import/export
controls are design proposals, not proof that production APIs implement them.
The latest maintainer correction removes the reference hero and preserves the
category/editor/About/preferences/maintenance hierarchy through reusable trusted
widgets, schema, customizable layout, shared type/icons/themes and scrolling. Reference version/metrics must never
be copied as runtime facts.

## Existing source and ownership

The existing [Settings HTML](../../apps/windows/internal/ui/web/index.html)
begins at `tab-settings` around2522. Its functional controls are profile/avatar,
received directory Open, Windows startup, desktop notifications, dark/light theme,
three incoming-stream preference flags and saved legacy media-device preferences.
The original UI also exposes supported AI provider and gateway configuration in
their existing dedicated panes. These can be reached from the new Settings page
through the same owners, with direct settings editors where approved.

Source owners:

- [HTTP routes and settings handlers](../../apps/windows/internal/ui/server.go):
  routes275-276,302-303,311-320,338,342-344; state398-420; profile1039-1095;
  streaming1336-1386; AI1623-1730; preferences2194-2260; gateway2727 onward.
- [Windows ConfigManager](../../platform/windows/config/config.go): public
  configuration26 onward; setters247-429; native startup registry436 onward.
- [Protocol DTOs](../../protocols/models/models.go): AIConfig163 and
  StreamingSecurityConfig185. These types do not create a second authority.
- [Existing frontend settings behavior](../../apps/windows/internal/ui/web/app.js):
  streaming3705-3810, AI4651 onward, settings5462 onward, profile5560 onward.
- [Home controller](../../apps/windows/internal/ui/web/adapters/home-controller.js):
  one authenticated state feed and the existing `ui.home.theme` action.
- [Gateway controller](../../apps/windows/internal/ui/web/adapters/protocols-controller.js)
  and [gateway editor](../../apps/windows/internal/ui/web/pages/build/protocols/gateway-dialog.js):
  private complete seven-endpoint draft, explicit review, preservation and conflict
  handling. Reuse these owners rather than a second network settings implementation.
- [Configuration persistence regressions](../../apps/windows/internal/ui/config_persistence_test.go)
  and [settings audit regressions](../../apps/windows/internal/ui/settings_audit_test.go)
  retain failed-save/current-session behavior and static diagnostics.

The existing [ingress method policy](../../runtime/localingress/policy.go) defines
the actual allowed verbs; GET can still be an effect, as with Open Folder.
Use the existing same-user bootstrap, origin-bound local session and backend
authority before API access. Reuse the one Home feed; Settings should receive a
bounded private projection of its existing `settings` and `local_device` fields.
Do not add a second periodic `/api/state` caller, copy session tokens or expose
private fields in schemas/layout storage. Existing backend permission decisions
remain authoritative regardless of the visible switch state.

## Existing API and behavior matrix

| Setting or action | Existing contract | Effect and required presentation |
| --- | --- | --- |
| General saved state | Existing `GET /api/state` includes `settings:{autostart,notifications,theme,save_dir}` and `local_device:{id,name,avatar_emoji,ip}` | Consume the existing parent feed privately. No discovery scan, hardware read or extra state poll just to mount Settings. State itself calls existing router diagnostics, so reuse that owner. |
| Device display name/avatar | `POST /api/profile/update` with `{name,emoji}`; returns `{success,device_name,avatar_emoji}` | Explicit save updates the same ConfigManager. Successful save invokes discovery's captured RescanCallback, broadcasting the new display identity; disclose that effect. Display name/avatar is not authenticated identity. |
| Reset profile | `POST /api/profile/reset` with `{}`; returns `{success,device_name,avatar_emoji}` | Confirm this narrow reset. It sets hardware hostname or Windows-PC and the existing computer emoji, then invokes the same rescan after persistence success. It does not reset all application settings or rotate a credential/device identity. |
| Windows startup | `GET /api/settings/autostart` or `POST` with `{enabled:boolean}`; returns `{autostart:boolean}` | Explicit command writes normal configuration, then the existing native registry Run entry for this executable with `--minimized`. A preview sets the startup target to its own executable if the operator explicitly enables this setting. Do not execute it during tests against the real user profile. |
| Desktop notifications | `GET /api/settings/notifications` or `POST` with `{enabled:boolean}`; returns `{notifications:boolean}` | Reuse the one saved preference. There are no independent chat/file/call sound or category preference APIs. Do not invent them as working switches. |
| Appearance | `POST /api/set-theme` with `{theme:"dark"|"light"}`; successful body empty | Dispatch through the existing `ui.home.theme` owner, which updates shared theme/local preference only after confirmed success. No separate settings theme store or parallel POST. The native config type mentions system, but current P8 automatic system-theme behavior is not implemented by that fact. |
| Received folder | Configured `save_dir` from existing state; explicit `GET /api/open-save-dir` opens that folder in Explorer; success body empty | Keep the real path private to its intended view. Open is an effect. No HTTP directory-picker or folder-change route exists, despite the native `SetSaveDirectory` method; do not offer a fake Change action or arbitrary path command. |
| Incoming media preferences | `GET /api/streaming/security`; `POST` complete `{allow_camera,allow_audio,allow_screen,always_trust,trusted_devices}`; success `{success:true}` | Preserve the existing complete record when changing one visible flag. Any settings update revokes active incoming-media authorization even when persistence subsequently fails. Saving these preferences is not Allow once or browser/OS capture consent. |
| Saved legacy media-device preference | `POST /api/streaming/trust-device` with `{device_id,action:"add"|"remove"}`; returns full streaming record | Capture the exact selected existing device or exact saved entry before review. Remove also revokes active incoming media. Legacy values may be display names or IP-derived identifiers; they do not establish authenticated identity or bypass current camera/mic consent. |
| AI provider/configuration | Ordinary `GET /api/ai/get-config`; explicit `POST /api/ai/set-config` with supported fields below; success `{success:true,provider}` | Direct settings editor reuses the existing AI config/credential owner without model query, inference, metadata probe or software install. Status is configured/not configured, not online/inferencing. |
| AI compute-sharing preference | Existing `POST /api/ai/share-toggle` with `{enabled:boolean}`; returns `{share_ai:boolean}` | If exposed, keep it a separately explicit existing sharing preference with its true scope and legacy trust qualification. This does not authorize every peer/resource or add general autonomous access. |
| AI per-peer permission | Existing `POST /api/ai/peer-permission` with `{peer_id,allow}`; response contains existing permission state | Preserve existing target/alias and legacy identity limits. A general security UI must not interpret this as a new authenticated resource authority. Existing dedicated owner remains the route for more extensive peer management. |
| Gateway/network configuration | `GET/POST /api/iot/config`, complete `{relays:[four strings],sensor_url,nfc_url,scale_url}` and optional `X-NearMitra-IOT-Storage-Notice` | Reuse functional P8 Protocols and its private gateway editor. Reading saved config does not contact endpoints. Save does not prove hardware readiness; configured endpoints are not grants. No new driver or transport implementation. |
| Integration setup | Existing functional P8 MCP/SDK and Extension Center pages | Navigate through trusted fixed destinations to their actual current owners. Do not add arbitrary URL/function/action descriptors or duplicate child processes/catalog/grants. |
| About/version | Existing accepted Home telemetry/build metadata | Show actual source version if available; otherwise unknown. Original v0.19/build date and decorative performance values are not actual current version data. No production update service or release-notes HTTP service is present. |

The old Settings `updateStreamingSecurity` helper must not be reused as-is: it
posts only visible flags, forces `always_trust:true` and omits the trusted list.
The existing backend replaces the entire record. A correct new adapter preserves
the captured complete record and changes only the explicitly reviewed fields.
An explicit pre-save GET can detect conflicts; it cannot provide atomic compare
and swap because the backend has no revision/CAS contract. Do not claim stronger
concurrency protection than the existing server supplies.

## AI configuration and private fields

The ordinary config response has provider, each cloud provider's model, boolean
`gemini_set/openai_set/groq_set`, masked `*_key` strings, Ollama URL/model,
temperature, system prompt and `share_ai`. The masked strings can retain a key
prefix: discard them rather than copying them into public models, placeholders,
logs or screenshots. Only explicit password inputs carry new raw secrets. Keep
Ollama endpoint and private system prompt in controller/editor ports rather than
schema bindings, exports or persistence owned by the presentation layer.

The existing full-config POST accepts:

- `provider`;
- `gemini_api_key`, `gemini_model`;
- `openai_api_key`, `openai_model`;
- `groq_api_key`, `groq_model`;
- `ollama_url`, `ollama_model`;
- `temperature`, `system_prompt`.

Empty strings mean preserve the previous value. Cloud key replacement occurs only
for nonempty submitted keys. Temperature applies only when greater than zero.
There is no existing key-delete, prompt-clear or zero-temperature operation in
this contract. A new editor must explain these limitations and must not show a
successful Clear operation that the backend ignores. Preserve untouched provider
models and hidden sharing/peer policy; saving a model does not grant access.

Ordinary `GET /api/ai/get-config` is passive saved configuration. Adding query
`check_local_ollama=1` invokes explicit local Ollama discovery. Never add that query
on mount, tab change, saved-settings refresh or credential editing. The selected
model can remain configured while runtime/server/model availability is unknown.
No client CLI, model download, inference or browser permission request is needed
to render this editor.

Clear transient passwords when consumed, dialog closed, access denied, page
deactivated or scope disposed. Do not reset a focused private draft merely because
the shared feed refreshes. Review submission against the captured current editor
baseline, not a newer hidden rebase. An access-denied response must stop further
requests without automatic credential rebootstrap, replay or save retry.

## Persistence, native effects and truthful results

ConfigManager's existing setters update RAM before guarded save. A definite disk
failure returns an error and preserves prior disk bytes, while the current session
may already use the new setting. Successful-looking local switch state is never
evidence of durable persistence. Retain the existing static message that some
changes may remain active for this session; do not expose arbitrary response bodies
or promise an automatic rollback. Reconcile saved/read-back state once if useful,
without resubmitting a failed write.

Autostart has a further two-stage outcome: configuration save happens before native
`reg add/delete` under current-user Run. Native failure can produce HTTP500 after
the config has already persisted. `IsAutoStartEnabled` reports configured true OR
an existing registry entry; it is not a separately authenticated proof of a correct
registry target or next-login launch. Failure/reconciliation must not erase that
uncertainty or report a successful OS update merely from the configured boolean.

Profile success can rescan the LAN; native Explorer open and startup-registry edits
are explicit operator effects. Media policy edits/removals can terminate admitted
incoming authorization and require new approval. These operations do not run on
mount and must not be simulated against the maintainer's actual settings in tests.
Aborting the UI's fetch does not prove a native operation has stopped or undone
an already applied setting. Preserve the existing owner until actual completion.

## Genuinely absent settings and excluded work

The current backend has no general Settings reset/import/export/backup service,
updater/auto-update/release-note fetcher, cache-clear/data manager, telemetry opt-in
service, language pack/localization chooser, OS-wide accent integration, high-performance mode,
independent notification-sound switch, minimize-to-tray setter or system-theme
auto-follow controller. The Config struct's `MinimizeTray` field alone does not
make a working HTTP preference. Do not add dummy toggles, persistent local copies
or success toasts to emulate these Original concepts.

Existing workspace layout customization is presentation state and remains separate
from all these backend settings. It must not export tokens, API keys, system prompt,
private endpoints, filesystem paths, device IDs, permissions or live media. Existing
media/input/output/workflow controllers remain in Camera/Audio; gateway configuration
in P8 Protocols, and scoped external grants in Extension Center. Opening those
existing P8 controls is navigation, not a new permission or resource action.

## Validation, evidence and rollback

Final web suite: **1,496 PASS / 116 files**, zero fail/skip, 2.641s,
`settings-node-accepted-final.json`. This includes controller34, view28 and Home29
focused tests, ordered-read/draft/permission/privacy and existing screen regressions.
Secure embed/MIME/alias/load-order gates: four PASS per exact Go1.26.12 (5.049s)
and minimum1.25.0 (5.212s), `settings-assets-final.json`. Manifest/order is unchanged
by the final JS cursor/detail repairs, which have final Node/browser coverage.

Isolated Edge: **23 groups PASS**, six typography/12 geometry samples and14
screenshots; receipt `browser-settings-2026-12-17T13-20-35-512Z/result.json`. Both themes and
1366x768,1280x720,1024x600 CSS viewports at simulated DPR1/1.25/1.5 were exercised.
Native modal focus/Tab/Escape, pointer access, scrollable controls, private-field
clearing, pending/failed persistence, complete record/target preservation, conflicts,
layout revisions and one-feed behavior were checked through isolated API fixtures.
The registry action-ID failure and browser quoting/background-modal preparation
failures remain recorded. No failed execution is called PASS. The read-order
negative control32PASS/2expectedFAIL is explicitly a test of guard sensitivity.

The existing Home feed now carries an internal read cursor only. A response started
before mutation acknowledgement cannot revert the confirmed field/profile; the
next genuinely fresh read accepts later external changes. No extra poll, persisted
permission/revision or backend CAS is added. See `settings-ordering-before.json`.

Current runtime9856/visible Edge4520 serves all260 public assets byte-for-byte
from current source (`settings-preview-assets.json`). The verified-idle owned prior
preview retired through the existing authenticated graceful command. Same output,
cache and launcher; no new portable EXE/ZIP or installed-app stop. Open SYSTEM >
Settings or [the interactive page](http://127.0.0.1:43880/p8.html?page=settings).
See the [Original/current comparison](../../build/p8-home-preview-20261215/settings-original-comparison.html).
Owner visual approval is next; normal configured startup remains previously approved.

Browser tests use isolated API/config/registry/Explorer/profile/rescan fixtures,
not the real maintainer's profile or Windows startup keys. No model, capture,
inference, peer/device action or destructive reset/cache operation should be part
of a visual test. Native registry persistence, physical media, deployed behavior
and real screen-reader acceptance remain NOT RUN unless actually performed.

Use the existing `build/p8-home-preview-20261215` root and `settings-before.json`
for public source beforetexts/ownership. Current hosted CI NOT RUN; accepted
historical8/8 keeps its actual source epoch. Do not repeat completed P7/migration
regression/race checks without a technical reason. Keep all failed preparations,
REDs, corrected runs and actual counts; no golden/test suppression to conceal a
regression. The existing in-app browser bootstrap limitation and established
isolated Edge fallback retain their actual status if still applicable.

After affected gates pass, update the same owned local preview output and launcher
only after path/hash/port/idle verification and graceful shutdown of the recorded
owner. No installed user process stop or forced retirement. No new portable package
is requested. Preserve production/three physical-test packages and all prior P8
checkpoints, rollback evidence, private data/keys/profiles, Core/default UI, SDK
source/license provenance, Originals and Git history.

Rollback only owned hash-matched Settings hunks/new modules and their integration
together; never reset cumulative user/P8 work or remove an evidence tree. Final
owner visual review is the next gate; this Settings instruction does not authorize
another screen, cleanup, Git publication, release or P9.
