# Original Chat and Files - Windows implementation and review

## Current selected-peer refinement and backend acceptance

16 December 2026. This continuation completes the requested Chat/Files refinement;
the earlier polish checkpoints below retain their original source epochs. The six
trusted widgets, registry/schema, closed layout profile, single authenticated feed
and existing consent owner remain. The centre/aside ratio is now2.2:.85; saved
conversation widths22-35% remain valid. Right-panel Transfers/Conversation Files/
Shared tabs use private `transferTab` state. They never set the main tab or hide its
composer. A source-owned toggle hides/restores that pane without disposing the
thread. Shared is still planned; selected saved files and exact progress are real.

A shared passive device-presentation helper supplies the same validated emoji and
platform icons to Home and Chat. All includes saved or deliberately opened rows;
Devices retains discovery selection. The three-dot row menu pins/unpins or confirms
Remove from list. Removal is bounded presentation-only hiding, independent of
history, pairing and grants; new incoming content restores the row. No device is
unpaired or user history deleted by that action. Private message IDs/paths/owner
references remain outside Home and presentation exports.

The reusable [composer](../../apps/windows/internal/ui/web/components/chat-composer.js)
starts at one line and grows to three; emoji stays inside its field. One attachment
menu offers files, folder, photos/videos and audio files. Selection/drop captures
the exact target before asynchronous enumeration, holds the operation through
actual upload/body return, and stops remaining batch items on target replacement
or uncertainty. Native folder picker and generated browser-directory traversal
preserve nested/empty directories; byte/path/manifest checks reuse existing policy.
No microphone recording or new peer wire format was added. Source staging lives
with existing attachments for history/outbox/forwarding; only incomplete owned
staging is cleaned. It has no new retention/deletion policy.

Messages retain sender/text inside the bubble and metadata below; small single/
double ticks mean reported sent/delivered only, never read. The source-owned quiet
SVG pattern, gradient progress and compact controls honor light/dark, forced colors
and reduced motion. No horizontal message scroller; initial attach follows latest
using a disposed/generation-checked frame callback, while explicit older browsing
is preserved. Full accepted-text Copy remains unchanged. A stale busy notice now
clears when its operation settles; real controller errors remain visible.

### Exact desktop contracts and retained ownership

- New POST `/api/send-folder-upload`: multipart manifest first, then declared file
  parts, exact selected peer/address, existing10GB transfer and1MiB manifest bounds.
  Reject unsafe Windows names, traversal, case/kind conflicts, extra/missing bytes
  and cancelled staging. Iterative component validation avoids quadratic ancestor
  strings. One32759-byte path allocated287,403,208 bytes in retained RED versus
  5,547,328 in normal GREEN (cumulative allocation, not peak/live RAM or process cap).
- New POST `/api/chat/transfer/cancel`: full ephemeral `{ref,id,peer_id,peer_ip,direction}`,
  validated against the actual existing incoming socket/outgoing owner.750ms caller
  wait returns200 only after actual clean retirement;202 means cleanup is pending;
 409 means stale/uncontrolled;500 reports uncertain cleanup. Per-owner source/archive
  cleanup faults are propagated without replacing original causes or retrying work.
  Outgoing Complete waits for actual cleanup and final history persistence.
- Existing POST `/api/chat/clear` adds exclusive `{peer_ids,expected_revision}`.
  The owner compares the accepted64hex revision and publishes the exact ID clear
  atomically. Invalid form400, stale409, failed store retains accepted history.
  Legacy singular/address/all forms remain compatible. Frontend confirmation is
  single-use and rechecks selected canonical claim, explicit IDs and revision;
  old in-flight reads cannot resurrect a successful clear.

The old116-route inventory is byte-preserved. Two explicitly reviewed additions
extend ingress/Core isolation checks;109 excluded paths/118 method cases are denied
under absent, command-only and valid-browser credentials, without provider/store
mutation. Core gains no UI/transfer/ZIP imports or authority. The attachment sender
retains identity from its exact resolved discovery snapshot; a later address claim
cannot relabel its first saved candidate. Pause/resume is NOT implemented: old
15s write/30s idle policies and lack of negotiated resumability require a separate
compatibility decision. Disabled Pause explains this; Cancel is functional.

### Executed final gates and review evidence

All receipts reuse `build/p8-home-preview-20261215`; no new top-level milestone.

| Gate | Executed result | Receipt |
| --- | --- | --- |
| Affected Node / actual versionv22.13.1 |410PASS/0skip across49files |`chat-refinement-node-accepted.json` |
| Actual Edge Chat interactions |32PASS |`browser-chat-2026-12-16T10-46-40-681Z/result.json` |
| Home preservation after shared changes |28PASS |`browser-functional-2026-12-16T10-48-55-124Z/result.json` |
| Clean dark/light approval images |2PASS |`browser-chat-approval-2026-12-16T10-48-08-727Z/result.json` |
| Final UI+transfer normal / vet |504PASS /0warnings |`chat-refinement-final-normal-ce948d82/result.json` |
| Final UI+transfer Windows race |504PASS/0race warnings |`chat-refinement-final-race-d0df617e/result.json` |
| Final exactminimumGo1.25.0 focused |33PASS |`chat-refinement-final-minimum-002ba653/result.json` |
| Earlier four-package normal/race + Core route isolation |573each;109paths/118methods |`chat-refinement-normal-a60e7be7`, `chat-refinement-race-2d0aeb37` |
| Earlier minimum + Core isolation |27focused +1isolation group |`chat-refinement-minimum-615553c2/result.json` |

Normal/race use approved exactGo1.26.12, offline readonly dependencies, synthetic
profiles/owned native temp and existing hardware opt-outs. These are layered scoped
runs, not a new full P7/migration or physical/deployed acceptance. Browser uses the
established isolated Edge/CDP fallback after the Browser connection failed before
JavaScript (missing sandboxPolicy). Directory-entry callbacks are generated fixture
handles; real Explorer drag/device transfer still requires user interaction.

Retain initial Node expectations/DOM assertion OOM, malformed-clear RED, cleanup
RED, path-allocation RED, stale-alias regression and attachment-address RED. Browser
failures include old menu selectors, active-transfer unread expectations, toolbar
movement between hover/hit-test, directory-handle fixture capture and checking new
text while the Files filter was selected. Corrections preserve assertions and do
not turn those failed receipts into PASS. Working Copy still passes actual browser
and full-text/private-controller checks.

Current connected development preview PID26520 is desktop/ok with37 public served
asset hashes matching current source. Preview hash is
`85e995342d71b41fb5fd419934b61c4cd91102b89dafd31328ed17e743e99c7a`.
Old owned PID25456 gracefully exited0; production outputs remain exact. Open
`http://127.0.0.1:43880/p8.html` > CONNECT > Chat and Files. `launch-preview.bat` remains
the reusable launcher. Side-by-side local artifact: `Chat-refinement-comparison.html`.
All visual sample data stays in isolated fixtures, never live runtime projections.

Rollback only hash-matched `before-chat-refinement` copies/new files or selected
owned hunks, keeping contracts/controller/embedding together. Never reset cumulative
work or remove private configs, user attachments/history or older evidence. Current
source/ownership/protection hashes and limits are in `chat-refinement-final-result.json`.
No staging/commit/push/merge/release/P9/next screen. Historical hosted8/8 CI remains
historical; current hosted CI NOT RUN, remote settings and deferred integrations
unchanged. Running visual review is the next step.

## Current refinement - stable Chat and shared visual polish

16 December 2026. The maintainer requested corrections against the original,
not a new screen. The same six registered widgets and retained composer remain.
New unsaved layouts default to22% conversation width; the centre/aside ratio is
1.8:1. Existing saved v1 widths22-35% remain valid. Accepted canonical conversation
IDs determine stable order, so discovery permutations do not move rows or focus.
Rows reuse safe avatar text/platform glyphs, source times, compact previews and
bare pin icons. Cached search and selection remain independent of ordering.

The reusable [message tools](../../apps/windows/internal/ui/web/components/message-tools.js)
show compact controls on hover or keyboard focus. Right-click and500ms touch/pen
hold open the same menu; movement/cancel/disposal cancels the hold. Arrow/Home/End,
Escape, outside dismissal and focus return are owned by the view scope. Reply and
six existing reactions retain captured opaque message IDs; Copy resolves the full
accepted private text, including when the bounded projection is shortened. It
uses only the explicit clipboard port, never a request. Forward/attachment review
still hand off visibly to existing controls. Per-message delete is disabled with
an explanation: `/api/chat/clear` is not a per-message delete contract.

Unread counts reuse `nearmitra_incoming_read_v1` and the original peer+message key.
First accepted history establishes a non-new baseline when no valid marker exists.
Only selected, visible/focused Chat marks completed incoming items read; another
conversation, hidden document, other tab or active transfer remains unread. Marker
storage is bounded to10,000 IDs/1MiB; storage failure is session-only read state,
not chat persistence success. Runtime `typing_peers` is matched through the existing
canonical context. Explicit user input uses existing POST `/api/chat/typing`,
1500ms throttle/2800ms inactivity, one retained request plus a coalesced intent,
exact target fences and cleanup on selection/hidden/deactivation. No extra poller.
WAN typing/delivery remains with the original RTC controller.

Composer attachment/emoji/audio icons align with the new trusted tilted send SVG.
The microphone-shaped option is named **Send voice or audio file** and opens an
`audio/*` picker for the existing upload path. It does not record or request mic
access. Voice recording, message deletion and transfer pause remain unimplemented;
no missing backend or permission flow was fabricated. Existing advanced functions
remain reachable through their original visible controller.

Shared sidebar uses a passive curved cyan/blue line with one slow moving highlight.
The smaller48px assistant colors its existing trusted robot SVG, with a subtle
idle motion and green hover/focus outline. Both honor theme, hidden-page and
reduced-motion state; forced colors retain readable functional controls. Main
card surfaces remain flat. Seven custom Chat glyphs are compiled offline through
the centralized registry; all87 pinned Microsoft assets/licenses stay exact.

### Current validation and review artifacts

- 281 affected Node PASS: `chat-polish-accepted.tap` and exact argv receipt.
- 24 actual isolated Edge Chat PASS: `browser-chat-2026-12-16T09-35-11-237Z/result.json`.
- 28 actual Home preservation PASS: `browser-functional-2026-12-16T09-32-45-720Z/result.json`.
- 2 clean capture checks PASS: `browser-chat-approval-2026-12-16T09-36-11-446Z`.
- 4 icon-compiler checks PASS;4 Go asset checks each in `chat-assets-normal-8f158baa`
  and `chat-assets-minimum-b65e3e7e`; exact compilers/pins unchanged.
- Current owned preview desktop/ok;31 public assets match source. Production binary,
  Core/SDK/index/history guards are indexed in `chat-polish-final-result.json`.

All artifact paths above are under `build/p8-home-preview-20261215`. The browser
tests cover actual hover/right-click/touch/focus, stable row identities/scroll under
peer reorder, per-peer unread/typing, explicit copy and audio picker, both themes/
3widths, reduced motion/forced colors, source/authority/pending/uncertain-delivery
guards and prior-page roundtrips. They use isolated synthetic APIs and do not
establish physical/deployed transport, actual microphone or clipboard-OS readiness.
Browser skill connection still fails before JS; the recorded Edge/CDP fallback
requires no new dependency. Initial layout/reaction expectation failures remain.
A real duplicate-toast regression covered the send button during failure handling;
retain its failed browser receipt and the final fix/test, rather than calling the
failed run PASS. Hosted CI current epoch NOT RUN; historical8/8 and all deferred
integration/release gates remain unchanged. No P7/migration/full-app rerun.

[Side-by-side original/current comparison](../../build/p8-home-preview-20261215/Chat-polish-comparison.html).
Sample chats/progress in those screenshots are isolated fixtures, never actual
runtime truth. The running preview uses real facts at `http://127.0.0.1:43880/p8.html`.
Select CONNECT > Chat and Files. Other redesigned screens await visual review.

## Earlier implementation checkpoint - retained source and validation epoch

16 December 2026. **Chat and Files is implemented for local visual review.** The
maintainer requested the next CONNECT screen after Device Groups. The source
reference is [04_Chat_and_Files_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/04_Chat_and_Files_Original.png).
The new presentation uses existing chat/history/transfer contracts. Home, Devices,
Groups, the original functional UI and independent Core remain preserved. This
is a screen migration slice, not final P8 or physical/deployed/release acceptance.

## Dynamic composition

Six trusted widgets bind to a separate `ui.chat/snapshot`:

| Widget | Responsibility |
| --- | --- |
| `stats` | Chat, Files, Transfers, Shared and History presentation tabs |
| `inventory` | Conversations, cached name/message/filename search, filters and session-only pins |
| `selection` | Current exact conversation and explicit existing Camera/Call/full-controls handoffs |
| `thread` | Saved messages, coherent paging, attachments, reply/reaction controls and one retained composer |
| `transfers` | Actual runtime transfer facts, with missing progress and errors distinguished |
| `quick-actions` | Explicit file/folder/upload, configured-folder and retained existing controls |

The [presentation schema](../../apps/windows/internal/ui/web/pages/connect/chat/presentation.js),
[widgets](../../apps/windows/internal/ui/web/pages/connect/chat/view.js) and CSS
reuse the shared typography, icon registry, dark/light tokens, responsive sidebar,
assistant, header and stable telemetry footer. Text is inert; messages use full
projected `textContent`, not executable markup or the component-label512-character
helper. Valid source timestamps display short local time, retaining the original
ISO value in `<time datetime>` and tooltip. Missing/invalid times are not invented.

The compiled `chat` [layout profile](../../apps/windows/internal/ui/web/layouts/presentation-layout.js)
defaults to a27% conversation list, centre conversation/composer and right
transfer/quick-action panels. List width is bounded22-35%. Stats, inventory,
selection and thread are mandatory; optional right panels can be reordered or
hidden. Undo/redo/reset/cancel/save/conflict handling reuse the existing engine.
Devices/Groups v1 records remain compatible. Composer, draft input and widget
nodes retain identity during customization; no send, chooser, capture or resource
Stop occurs from layout operations. Pointer drag/resize/docking remain pending.
Only presentation fields persist under `nearmitra.ui.chat.layout.v1`; messages,
drafts, targets, paths and credentials are excluded.

## Existing functionality and precise migration boundary

| Capability | Current implementation |
| --- | --- |
| Saved history | Reuses unchanged `NearMitraHistoryPages`, `NearMitraChat` and `NearMitraTransfers`. One active private subscriber consumes the existing desktop state response after the parallel metadata batch settles; extra coherent history pages complete before the next feed tick. No second periodic feed. |
| Context isolation | Private opaque conversation/message references map to exact stored claims. ID collisions stay ambiguous; address-only old history is not assigned to a new occupant. Home snapshots remain free of message bodies/raw targets. |
| Native Nearby text | Explicit POST `/api/chat/send` captures the current identity/address and message context. Pending operations reject duplicate intent and fence navigation. No render/import/select-triggered send. |
| Drafts and failures | Drafts remain in RAM per conversation. Failed/uncertain sends retain the draft and truthful status; identical uncertain text is blocked until edited/reviewed. No automatic application retry, queue flush or WAN fallback is introduced. |
| Reply/reaction | Existing saved-message reply fields and POST `/api/chat/react`; unambiguous context required. Local saving is not labeled remote acknowledgement. |
| Files/folders | Explicit existing native picker GET routes and multipart `/api/send-file-upload` for user-chosen/dropped files. A batch retains its captured target; later identity replacement prevents later sends/fresh attachment publication. Empty picker success means cancellation, not a delivered file. |
| Downloads/Explorer | Explicit existing `/api/open-save-dir` opens the configured folder; no descriptor-supplied path. |
| Existing advanced controls | WAN WebRTC delivery/handshake, advanced outbox, forwarding, attachment opening/review, receive controls, full selection/copy/clear/typing/read-marker behavior and related legacy functions remain reachable through a visible exact-target full-controls handoff. No hidden second legacy document/controller is mounted. |
| WAN | Native projection shows saved actual WAN observations. `/api/chat/send` alone is not used to pretend WAN delivery; the working existing RTCDataChannel controller remains the delivery path. |
| Search/filter/pins | Search reads cached conversation names, message text and filenames using existing context matching. It sends no request and retains the current selected conversation/draft. Pins in this new view are session-only; no new persistent conversation authority is created. |
| Transfer status | Existing capitalized DTO bytes/direction/complete/error fields and download projection remain authoritative. No invented pause/resume, speed guarantee or encrypted/E2E certification. |
| Missing backend | Group conversations and shared group/file catalogs remain planned. Existing individual file controls are reachable; unsupported capabilities are not manufactured to populate the reference. |

The [Chat adapter](../../apps/windows/internal/ui/web/adapters/chat-controller.js)
has fixed action IDs/routes. Widget descriptors cannot supply URLs, methods,
functions, arbitrary file paths or target claims. Captured IDs/addresses stay
private. Rendering uses at most60 projected conversations,64 messages and24
transfers, with UTF-8/node budgets and explicit long-text/full-controls fallbacks.
These are presentation limits, not new backend quotas or data deletion. Complete
history reading retains the existing128-row/page,256-page/3s coherence contract.
An unavailable/corrupt/partial history retains prior accepted rows and disables
native mutations. Drafts and oversized original text remain private RAM; layout
storage never becomes a chat store.

The existing local-session authority and typed denial path remain. Scope disposal
unsubscribes/aborts view reads and suppresses stale results; pending native/body
operations retain ownership until their real promise settles. Root incoming
media consent remains one owner across all four pages, deny-first with no capture
on navigation or rendering. Four new runtime assets are exactly embedded and
whitelisted; reused pure modules load before the Chat adapter. Unit fixtures are404.

## Delivery uncertainty investigation

HTTP500, lost response bodies and invalid acknowledgements leave delivery
uncertain. Tests retain the draft and assert no application resend or automatic
WAN fallback. Browser headerless failure required a separate control: the mock
accepted a POST then closed TCP before response headers. One legacy-shaped
application fetch produced7 same-UUID HTTP observations; one new-UI fetch
produced6. The control uses the existing request shape/local-session wrapper,
not real peers or a physical deployment. It demonstrates native browser transport
retransmission in both cases; it is not an application dispatch loop or proof of
end-to-end at-most-once delivery. No such guarantee is claimed or silently added.

Preserve the failed headerless fixture receipt and
`browser-chat-transport-2026-12-16T08-59-33-888Z/transport-comparison.json`. The
separate partial-response-body loss test keeps its single-request/no-replay
assertion. No transport flags, dependency, handler, protocol or retry policy was
changed to hide this limit. Physical/transport/deployed validation retains its
existing scope and deferred requirements.

## Validation and preserved failures

Evidence reuses `build/p8-home-preview-20261215/`. Current exact receipts and
source hashes are indexed by `chat-final-result.json`.

- Final affected Node suite has261PASS/0FAIL/skip and covers controller, widget, layout, original routing,
  storage, history, call-source, local authority and prior-screen tests. No skips
  or race/pointer suppressions were introduced.
- Actual isolated Edge has17PASS/0page errors and covers coherent paging, cached search, exact sends,
  reply/reactions, retained drafts, uncertain delivery, generated uploads/native
  pickers, identity replacement, explicit WAN handoff, four-page feed/consent
  ownership, both themes/three widths, layout conflict/draft identity,401/no replay
  and test/fixture404. Receipt: `browser-chat-2026-12-16T09-07-27-650Z/result.json`.
  No real user message, file, peer or profile is used.
- Home28, Devices29 and Groups19 preservation checks passed after the shared
  router/feed integration. Their original receipts remain; final Chat search and
  compact timestamp changes have their own affected tests/current Chat captures.
- Four exact Go asset/order/security checks passed on each compiler1.26.12/1.25.0:
  `chat-assets-normal-5a186e4e/result.json` and
  `chat-assets-minimum-8e81e65a/result.json`.
- The owned preview rebuild uses the existing approved Go1.26.12; authenticated
  status is desktop/ok and24 served asset hashes match current source.

Retained initial failures distinguish preparation/fixture expectations from
source fixes: wrong same-time fixture-row lookup, reaction click before the
pending reply settled, missing mutated-row control, native headerless transport
behavior, Windows emoji fixture encoding and mixed Home/Chat CDP completion
classification. Strict per-P8-document state concurrency is1. Raw server counters
also retain a cross-document2 overlap from a cancelled legacy fixture response;
it is not hidden or treated as a second live UI feed. The demonstrated cached-message/filename
search gap has a separate failing regression and corrected passing test.
No older failed receipt is overwritten or relabeled.

The in-app Browser is blocked before JavaScript by missing sandboxPolicy metadata;
the existing isolated Edge fallback supplies actual browser evidence. No completed
P7/migration/full-app/race suite was repeated. Hosted CI current epoch **NOT RUN**;
historical8/8, remote settings and all Android/identity/WAN/ZIP/H: transfer/hardware/
browser-deployed requirements keep their actual recorded status. This slice does
not certify native replacement of every advanced legacy control or final P8 exit.

## Preview, visual review and rollback

The current developer preview is running at `http://127.0.0.1:43880/p8.html`.
Choose **CONNECT > Chat and Files**. Reopen through the existing authority-aware
launcher:

```bat
.\launch-preview.bat
```

An already attached same-origin session may use
`http://127.0.0.1:43880/p8.html?page=chat`; a fresh plain URL does not replace the
existing bootstrap/session requirement. Normal configured startup services and
schedules were explicitly approved earlier. Resource/capture/send/file actions
retain their explicit controls and consent. No reference data is compiled into
the real runtime. See [the original/current comparison](../../build/p8-home-preview-20261215/Chat-current-comparison.html).

Clean [dark approval capture](../../build/p8-home-preview-20261215/browser-chat-approval-2026-12-16T09-08-11-666Z/Chat-approval-dark.png)
and [light approval capture](../../build/p8-home-preview-20261215/browser-chat-approval-2026-12-16T09-08-11-666Z/Chat-approval-light.png)
have2capture-only checks PASS and identical current public assets. Security poison
fixtures/screenshots remain separate in the17-check receipt; neither is compiled
into production. Final local receipts are `chat-focused-search-final.tap`,
`chat-search-launch-result.json` and `chat-search-live-verification.json`.

Only the verified owned development preview is gracefully replaced. Production
desktop/MCP binaries, Core/runtime/protocol/provider/platform/SDK/Go pins/licenses,
private data, HEAD/index and all history remain. Branch is `feature/p8-dynamic-ui`;
HEAD `c972a1d44354c6d3441bf6614520ce3fb0f35c85`, ancestors1832088/d848020 preserved.
No cleanup, dependency install, commit/push/merge/release/P9 occurred.

Beforecopies and owned module/test receipts remain in `before-chat-screen/` and
the existing Home evidence root. Roll back only matching owned new files/scoped
hunks; restore shared router/feed/assets/profile and Chat modules together.
Preserve inherited Home/Devices/Groups/user source and private stores; never
reset the cumulative worktree. Visual approval precedes the next screen.
