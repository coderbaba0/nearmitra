# P8 Security and Trust - Original17 and existing API integration

19 December 2026. **IMPLEMENTED IN LOCAL P8 PREVIEW; OWNER REVIEW NEXT.**
The maintainer approved the next remaining screen after System Health. The
[Original17](../design/windows/NearMitra_AI_Desktop_UI/Originals/04_SYSTEM/17_Security_and_Trust_Original.png),
[Master Architecture Section17](../architecture/NearMitra_Master_Architecture_v3_FINAL.md),
[execution plan](../governance/NearMitra_Autonomous_Execution_Plan_v1.md),
[P8 modular plan](../P8_DYNAMIC_WINDOWS_UI_PLAN.md) and
[feature parity map](P8_UI_FEATURE_PARITY.md) govern this Windows-only slice.
Earlier Health-only holds are superseded only for this approved screen.

## Dynamic presentation and Original hierarchy

| Trusted widget | Current implementation |
| --- | --- |
| stats | Four manual keyboard/pointer tabs and six truthful summaries: local connection, saved media preferences, observed pending media reviews, allowed request types, unknown policy alerts and legacy identity scope. |
| inventory | Search/filter/select saved media-device preferences, display names/avatars and explicit manual pairing/refresh. Other tabs display actual request metadata, global media flags or bounded safe security activity. |
| selection | Selected saved preference details with honest missing fingerprint/last-seen states; reviewed add/remove and three global incoming-request preferences. |
| quick-actions | Recent fixed security summaries from the SAME bounded Logs owner; not a durable complete access audit. |
| observations | Honestly planned role/time/quota/automatic policy capabilities and separate existing pinned-adapter, AI and WAN controls. |

Sources: [page schema](../../apps/windows/internal/ui/web/pages/system/security/presentation.js),
[view and scoped dialogs](../../apps/windows/internal/ui/web/pages/system/security/view.js),
[theme/responsive styles](../../apps/windows/internal/ui/web/pages/system/security/view.css),
[Security adapter](../../apps/windows/internal/ui/web/adapters/security-controller.js),
[explicit WAN adapter](../../apps/windows/internal/ui/web/adapters/security-wan.js),
[shared composition](../../apps/windows/internal/ui/web/pages/connect/home/app.js).
All modules are registered built-ins, explicitly embedded and URL/MIME whitelisted,
loaded after local-session and trusted dependencies. Tests are excluded. No arbitrary
script, HTML, descriptor URL, permission or executable extension code is accepted.

The independent `nearmitra.ui.security.layout.v1` record stores only geometry.
Actual browser resize/reorder/save/reset changes visible panels, without storing
raw identities, fingerprints, tokens, reviews or permission values. Shared fonts,
icons, accent, flat surfaces and light/dark/reduced-motion/forced-color rules match
the existing Windows design system. Short-height lists/permissions/dialogs scroll;
text remains readable. One shared page heading; no duplicate banner/title.

## Existing backend and owner integration

| Existing contract/owner | Direct integration and boundaries |
| --- | --- |
| SAME Settings controller / GET `/api/streaming/security` | Passive existing media preference metadata. No second configuration/permission store. Settings stays active across Settings and Security navigation. |
| `getDraft('security')` then `ui.settings.security.save` | Private full five-field record and current preflight. UI changes only allow_camera/allow_audio/allow_screen; always_trust and trusted_devices are preserved. Legacy preflight is not atomic backend CAS. |
| POST `/api/streaming/trust-device` | Reviewed add/remove through existing opaque Settings candidate/saved-row mappings. Add chooser and exact review are separate; cancellation is inert. Save/remove never authenticate a claimed identity or bypass fresh consent. |
| Existing global manual-pair dialog | Explicit Add device opens the SAME dialog; no pairing/probe until the operator supplies an address and confirms. |
| SAME notification/consent owners | Actual pending media-request metadata and exact opaque Review mapping. Review opens existing consent controls; it does not approve capture. No new listener, media binding or notification authority. |
| SAME Logs controller and parent desktop feed | Safe fixed bounded security summaries, shared lifecycle across Logs/Health/Security. No private raw logs, new poller or durable audit store. |
| Explicit WAN manager / GET `/api/wan/state` | Cached singleton WAN state only when the operator opens its scoped dialog. No WAN enable/start/pairing/network probe or automatic polling. |
| POST `/api/wan/trusted/remove` | Private exact-ID/record fingerprint review, cached-list preflight, one POST and cached readback. Storage Error/Warning headers, local reimport and uncertain outcomes are preserved. |
| Existing Agent and Extension Center | Explicit P8 navigation to the SAME AI access and pinned-grant owners. No silent Agent mode/target change, model query, duplicate provider grant or forged global trust state. |

Media flags are **desktop-wide request preferences**, not per-selected-device
Always Allow. Each real incoming capture still needs existing explicit consent and
OS/browser approval. Saving preferences/removing a legacy device can revoke active
incoming approval even if the subsequent disk save fails. Failed outcomes therefore
remain unconfirmed/current-session-versus-restart uncertainty, without automatic
retry or optimistic durable success. The old always_trust field remains preserved,
not newly exposed as an approval bypass.

WAN metadata/removal is a small UI adapter over the existing retained backend, not
another WAN service/store. It reads at most262144bytes/1000 typed saved records;
the dialog shows at most256 with an explicit bound. IDs, peer addresses, pairing
codes and raw state/errors never enter public projections or layouts. The review
binds private ID and name/platform/avatar continuity, not cosmetic online heartbeat.
A changed/disappeared/reappeared record invalidates old review. No expected-record
parameter exists in the backend: UI preflight cannot close the final server race.

A successful WAN response means only local removal acknowledgement and current
cached absence. Two remote deletes are best-effort; restart persistence, remote/key
revocation and later poll reimport are not certified. Storage warning or immediate
reimport returns uncertain, not durable success. Any failure/abort after dispatch
of POST also remains uncertain. Before-dispatch abort sends no removal. No automatic
retry, policy change, key migration or consent/provider Stop is inferred.

## Lifecycle and demonstrated Settings correction

Security itself creates no fetch, poller, store or owner activation. Composition
shares the existing Settings/Logs/feed and global consent lifetimes. Private
one-use reviews bind exact current records, source revision/epoch and selection.
Changed settings/candidates, ABA, filters, navigation and denial retire reviews.
Requests/open/pair navigation do not self-deadlock behind a new pending flag.
Actual mutation/response/body cleanup remains pending; late publication is fenced.
Parent authority retirement also deactivates/wipes an open WAN adapter immediately.

Review exposed a pre-existing Settings401/403 ordering issue: cancellation of the
response body was awaited before retiring authority. Slow/rejected cleanup could
therefore leave the UI marked active. Two focused cases failed RED on that source;
the narrow [request-order correction](../../apps/windows/internal/ui/web/adapters/settings-controller.js)
now retires authority before cleanup and still retains actual pending ownership.
Both cases pass GREEN, including rejected cancellation. No backend permission or
request/persistence semantics changed. Retain this security correction by default
if a later rollback changes presentation alone.

## Missing backends and preserved integration limits

Generic RBAC/roles, firewall editing, policy CRUD, universal permission matrix,
security scanner/score, automatic approval, certificate/key rotation, durable
security incident/audit history, global bulk revoke and authenticated legacy peer
identity are not implemented by this screen. The old CCTV full-security prompt
fixture is explicitly simulated and is not repurposed as a security scanner.
Original example counts/fingerprints/timestamps/secure verdicts are never live data.
Existing per-peer AI permission and pinned adapter authority retain their distinct
current controllers/fences; an AI permission means this PC serves that peer.
Actual external Codex/Gemini verification is not inferred from these controls.

## Executed acceptance, failures and evidence

Evidence stays in existing `build/p8-home-preview-20261215`, without a new milestone root.

- `security-before.json`:1,904 known public inputs and17 exact owned beforetexts,
  including shared Settings source/test captured before the narrow correction.
- `security-settings-denial-red.json/.tap`:two actual failed new authorization
  cases. `...-green.json/.tap`:both PASS; full46 Settings cases also PASS.
- `security-node-final.json`:2,119 web tests/140 files PASS,4.008s,0fail/skip.
  Includes31 Security controller,28 WAN adapter,23 view and the closed-layout test,
  plus the two auth-order cases. No P7/migration/full application/race/hardware rerun.
- `security-assets-initial.json`:four embed/whitelist/MIME/alias/load-order/SVG
  checks per approved exact Go1.26.12 (6.332s) and minimum1.25.0 (5.861s), all PASS.
  Manifest/order remained unchanged through later scoped styling corrections.
- `browser-security-2026-12-19T07-08-00-226Z/result.json`:17 isolated real Edge
  interaction groups PASS. Actual sidebar/Enter/rail, tabs/filter, deny-first media
  save and candidate/add/remove, failed persistence/no retry, same Settings owner,
  real geometry, exact WAN removal/storage uncertainty/cleanup and parent denial.
- `browser-security-visual-2026-12-19T07-10-48-604Z/result.json`:five final visual/
  dialog groups PASS,10 screenshots/six typography/geometry samples. Dark/light
 1671x941/DPR1,1366x650/DPR1.25,1024x576/DPR1.5, short-height media review, separate
  WAN manager/removal review, explicit system forced-color foreground/background,
  reduced motion, readable labels and no permission/provider/control mutation.
- Independent read-only reviews found no blocking controller/WAN/composition
  defect; legacy no-CAS/reimport limitations stay explicit. `security-wan-checks.json`
  retains actual staged adapter25/27/28-test results, not invented physical proof.
- `security-final-result.json`, final preview owner/assets, `security-comparison.html`
  and `security-owned.patch`: current continuity, visual comparison and scoped rollback.

The in-app Browser failed before JavaScript because sandboxPolicy metadata was
missing; the established isolated owned Edge/CDP mechanism supplied actual browser
validation. A controller test initially used a broad regex matching honest
'no fingerprint API' prose; its assertion was corrected to inspect actual private
fields. Initial screenshots revealed a broad action-button CSS selector hiding
saved-device labels and narrow badges overlapping actions; scoped corrections and
real geometry assertions now cover them. A later visual fixture selected a class
not present on Add device and failed before its color assertion; source-confirmed
selector and scoped ButtonFace/ButtonText styling now pass. Earlier receipts keep
their actual results. No failed check was skipped, relabeled or bypassed.

All API/config/native effects in browser checks are synthetic. Real OS consent,
physical two-laptop/Android/provider/deployed behavior and screen-reader testing
remain NOT RUN/DEFERRED. Current hosted CI NOT RUN; historical accepted8/8 belongs
to its earlier epoch. Remote settings/history and all deferred identity/Android/
WAN/hardware/release requirements remain unchanged. No global security clearance.

## Preview, preservation and rollback

The same `launch-preview.bat` and owned Go preview output/cache are reused. Open
**Security and Trust** in the main sidebar. URL: `http://127.0.0.1:43880/p8.html`;
`?page=security` selects it within an authenticated application window. The launcher
still opens Home. Actual Security interaction is proven in isolated browser tests;
live verification reads only public assets and passive existing state as needed.
Normal configured desktop startup retains the maintainer's earlier explicit approval.
No real permission setting, trust record, model or hardware operation is performed
by acceptance verification. No new portable EXE/ZIP; production and existing three
physical-test bundles,234 SDK files, notices/licenses, Core/default UI and private
user data are preserved. Only exact path/hash/idle verified owned preview is retired
through authenticated graceful shutdown; no forced installed-app stop.

Current owner: `build/windows/preview/current-preview.json`. Owner visual/functional
review is next; no following screen, cleanup, Git publication, release or P9.
Rollback only matching `security-before.json` owned hunks and new Security files
in `security-owned.patch` as one assets/schema/layout/composition unit. Preserve
shared Settings auth retirement by default during UI-only rollback. Never reset
cumulative P7/P8/migration work, private data, Git history or test artifacts. No
user-data rollback or binary copies are created; rebuild only the same preview path
if an explicit rollback requires it.
