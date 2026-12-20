# Original Device Groups - Windows presentation and review

16 December 2026 progression: the maintainer requested Chat and Files, the next
CONNECT screen. Groups remains preserved;19 browser checks pass after the shared
Chat integration. See [Chat review](P8_CHAT_ORIGINAL_REVIEW.md). Earlier Groups-only
or next-screen-pending wording below describes that previous epoch.

16 December 2026. **Device Groups is ready for local visual review.** The
maintainer requested the next CONNECT screen after Devices. The reference is
[03_Device_Groups_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/01_CONNECT/03_Device_Groups_Original.png).
Home, Devices and the existing functional default remain available. This slice
implements the Groups presentation; it does not implement a group service or
certify physical, deployed or release readiness.

## Actual backend boundary

Read-only review found no production group CRUD, membership, sharing, invitations,
joining, templates, bulk execution or group workflow service in Windows/Android
controllers, models, registered HTTP routes or the exact ingress allowlist.
[Core group conformance fixtures](../../core/resource/group_conformance_test.go)
and [timing/control fixtures](../../core/resource/group_timing_control_test.go)
explicitly remain synthetic. Android Wi-Fi Direct Group Owner describes transport
topology. Resource Workspace, source categories and UI layout workspaces are
different concepts; none supplies group membership or transfers permissions.

Consequently, Create, Run, Share, Edit, group resource/access/settings and Add
automation controls are named, disabled and explained. Group totals, shared
resource totals, members, owner/creation/access facts and group activity are
unavailable. Existing device observations are explicitly labeled current-view
observations rather than members. No sample groups, fictitious topology, active
automation toggles, group API or localStorage membership registry was introduced.
This follows the [P8 parity boundary](P8_UI_FEATURE_PARITY.md) and
[Master Architecture group requirements](../architecture/NearMitra_Master_Architecture_v3_FINAL.md).

## Dynamic layout and existing functionality

Eight reusable trusted widgets bind to `ui.groups/snapshot`:

| Widget | Behavior |
| --- | --- |
| `stats` | Actual bounded current-view device/online/offline/unknown counts; unavailable group/resource totals; full-width group-view tabs and disabled Create |
| `inventory` | Search, My Groups/Group Templates/Shared with Me/Join Requests empty states and six explicitly planned template descriptions |
| `selection` | No selected group, planned backend label, qualified detail navigation and disabled Run/Share/Edit |
| `topology` | Honest unavailable topology and an explicit Browse devices handoff |
| `group-info` | No inferred member, owner, creation, permission or shared-resource facts |
| `capabilities` | Existing individual Camera/Mic/Screen/Files/Audio/Sensor controls remain reachable by first choosing a device in Devices |
| `automations` | Planned group automation; no action, schedule or trigger on mount |
| `activity` | No fabricated group feed; explicit authenticated global diagnostics link |

My Groups, Group Templates, Shared with Me and Join Requests are accessible
presentation tabs with arrows/Home/End keyboard support. Local/global search is
bounded. Planned template cards describe possible future collections; they have
no Apply/Create action or persistence. Feed updates retain view state and scroll;
Scope disposal removes subscriptions and resets view-only state after unmount.

The [Groups schema](../../apps/windows/internal/ui/web/pages/connect/groups/presentation.js),
[widget module](../../apps/windows/internal/ui/web/pages/connect/groups/view.js)
and theme CSS reuse the same icon registry, typography, subtle surfaces, sidebar,
header, assistant and footer as Home/Devices. One document, authenticated
controller/feed and incoming-media owner survive all three-page navigation.
Groups uses the saved Home projection and receives no Devices-only addresses or
raw peer IDs. Existing selected-target identity survives a Devices roundtrip;
Camera handoff still uses the existing exact identity/address and consent fences.

The [shared presentation layout](../../apps/windows/internal/ui/web/layouts/presentation-layout.js)
now has two compiled trusted profiles. Devices keeps its exact v1 fields/defaults,
38% width, key and lock. Groups has eight fixed nodes, five optional panels,
28% default list width with22-40% bounds, upper two/lower three panel arrangement
and a separate key/lock. Users can reorder/hide/restore optional panels, change
width, undo/redo/reset/cancel/save. Mandatory stats/list/selection stay visible.
Pointer dragging, pointer resizing and general docking are not claimed here.

Only trusted presentation IDs/order/hidden/width/revision persist. Unknown profiles,
cross-page records, malformed membership, executable/private fields and bounds
are rejected before DOM mutation. Web Locks and complete-record comparison keep
conflicts from overwriting accepted storage. Quota failures retain the draft.
No group/member/grant/resource authority is stored. Existing explicit Go embedding,
asset whitelisting and authority-first script order include only the three new
runtime assets; test/fixture files remain404.

## Investigated denial regression

Actual Edge validation exposed a shared-reader lifecycle gap: when incoming
consent saw401 first, `local-session.js` correctly cleared authority and blocked
later network requests, but a later controller request received a generic local
error and retained an offline retry timer. No unauthorized API replay or capture
was observed. The new regression first failed `offline != denied` on that source.

The existing local authority wrapper now returns a bounded `LocalAccessError`
for its own unavailable state. The controller recognizes that exact type and
retires its feed through the existing denied path. Ordinary transport failures
retain their original type/behavior; no message parsing, new authority, grant,
retry, endpoint or backend change. All existing local-session tests plus typed-
failure/cross-consumer denial regressions pass. Browser401 validation now proves
zero feed timers, no automatic bootstrap/replay and unchanged capture count.

## Executed checks and evidence

Evidence reuses `build/p8-home-preview-20261215/`:

| Check | Result / receipt |
| --- | --- |
| Focused Node including local-session, controller, legacy targets, Home/Devices/Groups widgets, layout and call source | 137PASS/0FAIL/skip; `groups-focused-after-denial.tap` and command receipt |
| Actual isolated Edge Groups | 19PASS/0page errors; `browser-groups-2026-12-16T08-36-47-438Z/result.json` |
| Actual isolated Edge Home preservation | 28PASS; `browser-functional-2026-12-16T08-37-21-804Z/result.json` |
| Actual isolated Edge Devices preservation | 29PASS; `browser-devices-2026-12-16T08-37-24-267Z/result.json` |
| Exact Go1.26.12 asset/order/security checks | 4PASS; `groups-assets-normal-dc740f85/result.json` |
| Exact minimum Go1.25.0 same asset checks | 4PASS; `groups-assets-minimum-e73220d2/result.json` |
| Current preview | Approved compiler build exit0; authenticated desktop/ok and fifteen served assets match source; `groups-launch-result.json`, `groups-live-verification.json` |

Browser checks exercise tabs/search/planned templates, actual observation counts,
disabled group operations, individual device handoffs, same-document/feed/consent
ownership, dark/light hover/press and three widths, forced colors/reduced motion,
real layout save/conflict/page isolation and the single remaining panel's computed
six-column geometry. Pending native consent blocks background navigation, keeps
focus inside the dialog and requires explicit Deny before normal navigation;
no permission is silently consumed or granted. No physical provider, real peer,
installed application or user profile was used for these fixtures.

Preserve all early receipts. The initial browser assertion counted the retained
hidden incoming-consent video as new Groups media; corrected checks prove no
media inside Groups and exactly one empty hidden owner video. Modal-navigation
and focus expectations were aligned with the actual deny-first native dialog,
retaining all no-capture/lease assertions. An added search test initially expected
uppercase callback text despite the existing case-insensitive normalized search;
source search was already correct. Those failed validation attempts are not
production fixes or PASS. The actual cross-consumer denial failure and its source
fix remain separately recorded. The layout single-panel cascade correction is
covered by computed browser geometry, not a weakened assertion.

The in-app Browser still fails before JavaScript because sandboxPolicy metadata
is missing; the existing isolated Edge fallback provides browser evidence.
No completed P7/migration/full-app/race suite was repeated. Hosted CI current epoch
is **NOT RUN**; historical8/8 retains its original epoch. Remote settings and all
Android/identity/WAN/ZIP/H: transfer/hardware/deployed requirements are unchanged.

## Preview and review

The rebuilt interactive developer preview is running at
`http://127.0.0.1:43880/p8.html`. Choose **CONNECT > Device Groups**. Reopen with
the existing root launcher:

```bat
.\launch-preview.bat
```

An already attached same-origin session can use
`http://127.0.0.1:43880/p8.html?page=groups`. A plain fresh URL does not replace the
existing bootstrap/session requirement. Normal configured startup services and
schedules were explicitly approved earlier; individual resource actions retain
their existing explicit controls and consent.

- [Original/current side-by-side comparison](../../build/p8-home-preview-20261215/Groups-current-comparison.html).
- [Current dark fixture](../../build/p8-home-preview-20261215/browser-groups-2026-12-16T08-36-47-438Z/Groups-review-dark.png).
- [Current light fixture](../../build/p8-home-preview-20261215/browser-groups-2026-12-16T08-36-47-438Z/Groups-review-light.png).

The screenshots use isolated metadata and the customizable default28% layout.
They show no real/synthetic group members. Visual review precedes the next screen.

## Preservation and rollback

Keep `feature/p8-dynamic-ui`, HEAD `c972a1d44354c6d3441bf6614520ce3fb0f35c85`, the
unstaged index and ancestor checkpoints1832088/d848020. Production desktop/MCP
binaries, protected Core/runtime/protocol/provider/platform/SDK/Go pins, licenses,
private data and all previous evidence remain. No cleanup, commit/push/merge,
release, P9 or new dependency. Only the verified owned development preview was
gracefully retired/rebuilt; no installed application was stopped.

Rollback uses matching beforecopies/scoped hunks in `before-groups-screen/`,
including the separate cross-consumer-denial beforecopies. Restore assets, shared
router/shell/profile and new Groups modules together; restore typed authority
failure handling with its controller classification. Never reset inherited Home/
Devices/user work or overwrite old receipts. Final current hashes/guards and
rollback ownership are in `groups-final-result.json`.
