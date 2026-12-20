# P8 Protocols and Adapters - Original and functional review

17 December 2026. **IMPLEMENTED; LOCAL SOURCE/BROWSER VALIDATION PASS; VISUAL REVIEW NEXT.**
The maintainer authorized BUILD Original09 only. This Windows presentation connects
existing authenticated configuration, diagnostic, resource and media owners;
it introduces no backend, protocol driver, dependency or permission authority.
Preserve Extension Center, Resource Registry, CONNECT, the functional default UI
and independent Core. Visual approval and physical interoperability are separate.

Reference: [09 Protocols and Adapters Original](../design/windows/NearMitra_AI_Desktop_UI/Originals/02_BUILD/09_Protocols_and_Adapters_Original.png).
The protocol-card grid, adapter table, selected-adapter inspector and quick-test
arrangement follow the reference. Shared flat navy/light themes and authentic
observations replace glossy sample states, invented installed totals and the
mockup's live camera image. [Original/current comparison](../../build/p8-home-preview-20261215/protocols-original-comparison.html)
uses isolated fixtures; its values never become live application data.

## Dynamic presentation and reuse

Entry: `p8.html?page=protocols`. The implementation remains modular:
[presentation schema](../../apps/windows/internal/ui/web/pages/build/protocols/presentation.js),
[widget views](../../apps/windows/internal/ui/web/pages/build/protocols/view.js),
[styles](../../apps/windows/internal/ui/web/pages/build/protocols/view.css),
[existing-API controller](../../apps/windows/internal/ui/web/adapters/protocols-controller.js)
and [gateway dialog](../../apps/windows/internal/ui/web/pages/build/protocols/gateway-dialog.js).

| Trusted widget | Existing behavior and presentation |
| --- | --- |
| stats | Protocols, Adapters, Bridge and Gateway, Mappings, Custom Protocols and Settings views; factual reported catalog count |
| inventory | Source-backed support cards, searchable/filterable table or grid, five rows per page and explicit supported actions |
| selection | Overview, Configure, Test and Logs views; actual owner/capability facts, with no invented per-adapter logging service |
| quick-actions | Explicit current adapter controls or fixed navigation into its existing P8 owner; no automatic camera preview |
| observations | Separate saved status and latest explicit outcome, retained request feedback and deliberate configuration/hardware refresh |

Five versioned definitions reuse the sealed widget registry, bounded presentation
and resource schemas, renderer, shared component/icon registry and lifecycle scope.
Descriptors cannot name arbitrary URLs, methods, functions or executable code.

The Original arrangement is the customizable default. The existing closed layout
engine supports inventory width, optional panel order/visibility, preview/cancel,
undo/redo and revision/conflict-aware save under
`nearmitra.ui.protocols.layout.v1`. Required inventory, selection and navigation
remain reachable. Layout storage carries no endpoints, device identities, grants,
tokens, hardware commands or live sessions. Changing a visual layout grants nothing.

Typography retains the established Windows family and semantic tokens: primary
tabs14px, body13px and secondary/control text12px, with the shared icon scales.
Short clients use wrapping and independently scrolling lists/inspectors rather
than smaller fonts. Dialog titles/actions remain bounded by the viewport while
their bodies scroll. Theme, keyboard focus, reduced motion, responsive sidebar
and floating-assistant clearance reuse the existing Windows shell.

Exact Go asset embedding/MIME whitelisting and ordered script dependencies remain
in force. Authentication loads before application APIs; test sources and unknown
asset aliases are not exposed. No new monolithic app.js/style.css or desktop host.

## Existing backend and controllers connected

The page consumes already delivered state through one bounded private parent
callback. The SAME ResourceRegistry remains the Home feed's sole active-page
subscriber. There is no extra recurring feed, resource catalog, grant store,
media owner or permission authority. Initial page loading waits for a verified
parent connection and fetches saved gateway configuration only.

| Existing contract or owner | Connected behavior and boundary |
| --- | --- |
| Existing desktop state and saved Workspace envelopes | Reported camera/call/transfer and accepted audio observations; missing or expired facts remain unknown/historical |
| GET `/api/iot/config` | Current saved four relay URLs plus sensor, NFC and scale URLs; no device request |
| POST `/api/iot/config` | Explicit review of the complete existing seven-endpoint configuration; existing repository/storage owner performs the save |
| Explicit GET `/api/iot/poll` | One configured sensor request; only the validated finite moisture percentage from0 to100 is projected |
| Existing ResourceRegistry scale Read | Explicit weight observation through the existing captured configuration/revision owner, not a second scale client |
| Explicit GET `/api/iot/hardware-scan?refresh=1` | Current Windows PnP/interface metadata and bounded device counts; no proof of capture, driver functionality or usable transport |
| Existing Home NFC controls | Explicit configured gateway or Windows PC/SC UID read, including native-owner timeout/cleanup limits; opening this page never reads a tag |
| Existing direct P8 Camera, Audio and Chat pages | Fixed navigation to their already supported controls, consent and operation owners; navigation itself does not capture, call, stream or send |
| Existing Extension Center and Resource Registry | Approved adapter/profile/composite and scoped-read controls remain with their existing owners; this page does not recreate pairing or grants |

The plain `/api/iot/hardware-scan` GET can itself trigger a Windows scan when its
cache is uninitialized. It is therefore not treated as passive mount metadata.
The explicit refresh action uses its existing refresh query. Legitimate Go nil
hardware slices mean empty lists; missing/malformed fields do not establish a
complete scan. Listed COM ports, Bluetooth radios or camera devices remain
diagnostic metadata, not initialized channels, consent or physical readiness.

Sensor Test performs real configured I/O only after explicit action. Unvalidated
response fields are discarded. Its displayed timestamp is local receipt time;
measurement time, accuracy and stability are unknown. Scale retains the existing
ResourceRegistry provenance and freshness rules. No automatic retry or alternate
route follows failure, and a previous accepted value remains historical.

NFC stays on the existing Home controls, reachable even without an HTTP NFC URL.
The backend chooses the configured gateway when present or its existing PC/SC
UID operation otherwise. A local8-second caller timeout cannot forcibly finish
native cleanup. PC/SC support does not claim arbitrary NDEF/application decoding,
pairing, payment or generic NFC control. This page opens no reader on navigation.

The reference's Live Preview area contains an honest owner/control entry rather
than an invented stream. Actual media remains in the direct P8 Camera/Audio
controllers, preserving browser/OS picking, consent, current peer, call/session,
late-result and actual cleanup contracts. Existing controls are not marked
unavailable merely because they are owned by those already implemented pages.

## Gateway configuration, privacy and storage

The seven URLs remain private controller/editor data. Public widget snapshots
contain configured flags/counts only; raw endpoints, query parameters and private
backend details never enter schemas, layout storage or diagnostic messages.
The explicit editor clears endpoint fields on close/disposal and retains a failed
draft while the same review remains open. Saving configuration does not issue
sensor/NFC reads, relay commands, scale tare or schedule changes.

Gateway validation preserves the legacy contract: HTTP(S), a hostname, no embedded
userinfo or fragment, with empty fields allowed. Hostnames and URL query values
are supported; queries can be sensitive. Do not silently replace this policy with
the stricter locally approved HTTP Profile rules. Oversized/unrepresentable
records are rejected for editing rather than silently truncated or partially saved.

POST replaces the entire four-relay-plus-three-telemetry record. Untouched values
are preserved; an editor captures its private baseline. Before saving, a fresh GET
is compared with that original baseline. Conflicts retain the draft and require
closing/reopening the review; repeated Save or a saved-state Refresh must not
silently rebase an old editor over a newer record. The backend has no atomic CAS
or revision input: this client precheck does not eliminate the final concurrent
write window or introduce server-side transaction guarantees.

The existing `X-NearMitra-IOT-Storage-Notice` is observed on configuration reads
and writes. Nonempty owner notices become bounded static storage feedback;
empty clears the warning. Failed writes remain failed, without automatic mutation
retry. A saved-status reconciliation may establish current-session configuration,
not power-loss durability. An accepted-with-cleanup-warning result stays a warning;
further native saves may be unavailable. No fallback, repair or local storage
authority is introduced. Failed/uncertain saves never become a success toast.

All requests reuse the existing authenticated local-session wrapper, fixed action
IDs and bounded JSON decoding. Raw HTTP/device errors are discarded rather than
exposed as configuration/credential text. Access denial aborts page requests and
the existing feed without credential rebootstrap or command replay. Disposal
retires view subscriptions, local expiry callbacks and pending visuals; it does
not claim forced provider completion. Loaders follow actual pending work only.

## Protocol semantics, client scope and honest gaps

| Surface | Verified scope |
| --- | --- |
| HTTP / HTTPS | Existing local API, configured JSON gateways and pinned adapter paths. Local API availability does not prove every external HTTPS endpoint or grant ready. |
| WebRTC | Existing browser camera/call/audio paths; source implementation is separate from actual running sessions and consent. |
| P2P / direct | Existing TCP chat/files and connected-media paths; a route is not authenticated identity or permission. |
| NFC | Explicit configured gateway or Windows PC/SC UID operation, conditional on actual hardware/result. |
| USB Serial | Existing selected native metadata CLI client, with explicit COM port, baud and approved server SPKI pin. Windows COM enumeration is not a connected channel. |
| Bluetooth / RFCOMM | Existing OS-paired selected metadata CLI client, requiring address, service channel and server pin. No generic BLE resource-sharing UI is implied. |
| Wi-Fi Direct | Existing diagnostic reporting does not implement dedicated link-management UI. |
| MQTT, gRPC and generic WebSocket | No registered general adapter integration; their reference badges must remain planned rather than active. |
| Mappings and custom protocols | Generic profile/mapping CRUD and arbitrary executable protocol code are not implemented. Existing locally approved profiles/composites stay usable through their owners. |

Selected Serial/RFCOMM implementations live in `transports/nearbytransport/`
and the metadata CLI in `apps/windows/nearby_control.go`. They are not erased by
reserved dedicated Bluetooth/USB directories. No new HTTP channel-opening API,
driver installation, process execution or generic serial control is invented to
make a button appear functional. Source support, configured state, latest
observation, transport connection and operation authorization remain distinct.

The Logs tab shows only the latest explicit page operation outcome. It does not
fabricate a persistent per-adapter log feed or copy private runtime logs. The
Original's installed8, active streams4, sample versions, running cards and live
image are design references rather than application facts. No dependency/backend
is added merely to populate the Original's Add Protocol or custom-driver views.

## Validation, evidence and rollback

Final source: **1,379 Node tests /112 files PASS**, including29 controller,
18 view and7 gateway-dialog tests plus the shared layout regression. Final browser:
**19 groups PASS**, six typography comparisons,12 geometry samples and14 screenshots
at1366x768/1280x720/1024x600, both themes and simulated DPR1/1.25/1.5. Receipt:
`browser-protocols-2026-12-17T12-22-23-693Z/result.json` in the existing evidence root. All252 public assets
were frozen; one state feed per document, no unexpected API/external-page requests,
no capture/picker/peer connection and no fixture/browser errors. Actual screen-
reader, physical and deployed validation remain separate.

Earlier preparation gates recorded1,375 Node tests across112 web test files,
18 widget tests,26 controller tests and6 gateway-dialog tests. Four secure
asset/MIME/alias/load-order checks pass on each exact Go1.26.12 and minimum
Go1.25.0 compiler. Those counts retain their source epoch; follow-up controller
regressions and final browser geometry/interaction results belong in the final
receipt rather than being inferred from preparation. The final source/browser
receipt is `build/p8-home-preview-20261215/protocols-final-result.json`.

Browser validation uses isolated authenticated fixtures for real CSS, pointer,
keyboard, focus, themes, compact Windows viewports and dialogs. Fixture values are
never live runtime truth. Browser rendering ratios are simulations, not changes
to the owner's Windows display settings. Node DOM doubles alone do not establish
browser geometry, accessibility or physical operation. Preserve all failed
preparation, regression and visual receipts with corrected runs.

The path/hash/port-verified idle owned preview12360 gracefully retired through its
existing authenticated shutdown command. Actual owner/port retirement was checked;
its process exit code was unavailable, so exit0 is not inferred. Runtime22616 and
visible Edge4520 now serve all252 registered public assets byte-for-byte from
current source. The existing launch-preview.bat rebuilt the same local development
output with the approved compiler/shared cache; production and all three physical
test bundles are unchanged. No new portable EXE/ZIP or installed-app stop. The
running app is http://127.0.0.1:43880/p8.html; select BUILD > Protocols and Adapters.
Normal configured startup remains as explicitly approved; public asset validation
invokes no resource action.

Evidence uses the existing `build/p8-home-preview-20261215` root, beginning with
`protocols-before.json`:1,807 public input hashes and16 owned existing beforetexts.
No extra permanent milestone/cache tree is required. Preserve all prior P8,
Core/default UI, private configuration/credentials/keys/user data, toolchain pins,
SDK/license provenance, Original images, production/test bundles and Git history.
Rollback only hash-matched owned protocol hunks/new modules and their integration
together; never reset cumulative P8/user work or delete a whole evidence tree.

Current hosted CI and physical/deployed acceptance are NOT RUN. Accepted
historical8/8 retains its source epoch. Android secure identity, legacy trust
migration, WAN, ZIP aggregate policy, unresolved historical H: folder publication
and hardware/two-machine/deployed qualifications retain their actual deferred or
unresolved status. No next screen, new portable package, cleanup, Git publication,
release or P9 is authorized by this Protocols and Adapters slice.
