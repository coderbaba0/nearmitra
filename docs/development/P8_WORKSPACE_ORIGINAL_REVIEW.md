# P8 Workspace - Original11 and functional review

18 December 2026. The maintainer authorizes ORCHESTRATE Original11, Workspace.
This page manages presentation workspaces. The existing domain Resource Workspace
continues to own resource selection and observations, with its current consent,
generation, permission and lifecycle rules.

Reference: [11_Workspace_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/11_Workspace_Original.png).
The Original's tabs, workspace hub, central canvas, templates and reported-device
hierarchy are retained using shared flat surfaces, typography, themes and accent.
Its sample executable projects, YOLO workflow, agent/deployment totals and running
states are not runtime facts. No generic project/workflow/dataset/deployment
backend exists to connect to those examples.

## Functional UI and existing owners

Five trusted widgets bind the versioned `ui.workspace` presentation snapshot:

| Widget | Function |
| --- | --- |
| stats | Eight reference tabs, compact introduction and actual UI collection/template/widget counts |
| inventory | Named workspace search, select, create, rename, duplicate, confirmed remove, pin/lock, persistence/conflict recovery |
| selection | Editable presentation canvas, template preview, pointer/keyboard move and resize, hide/show, undo/redo, Save/Discard, reviewed import/export and Apply to Home |
| quick-actions | Eight trusted presentation templates; no template starts a provider or automation |
| observations | Existing reported devices, saved resource projections and explicit links to their functional P8 modules |

The canvas reuses `HomeLayout.mount`, validation and commands. Imported column
weights, all row heights and the secondary split match what Home will receive;
there is no separate approximate geometry implementation. Ten existing trusted
Home widget roles are supported. These are presentation-role previews, not live
camera controls or an executable workflow graph. Resource/device values are
read-only saved projections; zero values, stale/unknown states and SIMULATED
provenance remain distinguishable. Preview geometry can scroll without shrinking
the accepted readable text and icons.

The named collection lives at `nearmitra.ui.workspaces.v1`, with at most16
records and a1MiB complete-record limit. Layouts are validated closed Home
geometry serialized as strings, keeping the shared schema complexity bounds.
Names/templates/pin/lock are UI metadata. Browser Web Locks protect the actual
expected-revision/baseline comparison and complete write. External changes,
corrupt data and quota failures retain the prior accepted state and drafts;
reload or explicit session-only recovery is available. No write happens on mount.
An unwritten built-in default is not labeled as a persisted user collection.

The active draft has at most50 undo/redo entries. Template/import/move/resize,
hide/show, undo and discard affect presentation only, without runtime requests.
Save updates the selected named layout. Export contains only validated geometry,
visibility and widget roles, without names/observations/targets, private paths,
tokens, grants, credentials or media. Import validates a draft; it never applies
to Home or persists automatically. Both paths use explicit local review controls.

Apply to Home captures the selected collection revision, layout and current Home
revision at review opening. A changed selection/draft/collection/Home rejects the
review. A valid confirmation calls the existing Home workspace owner's
`importLayout(layout, expectedRevision)`, retaining its own lock, history and
conflict handling. The new collection never writes the Home key directly.
Removing a named layout does not remove files/resources or alter active Home.
Workspace locks are UI editing preferences, not resource authorization.

The page uses the existing shared Home projection, not another `/api/state` feed
or resource manager. Existing resource/media/extension/settings operations open
their actual P8 controllers, with no repeated backend logic. Expired runtime
authority wipes reported runtime facts while explicitly local layout editing
remains available. No provider, picker, inference, capture, send or deployment is
initiated by page mount, rendering, layout import or template preview.

Generic workflow Run, autonomous agent orchestration, dataset/model CRUD and
Deploy remain planned. Existing narrow Audio workflows, cached composites,
resource reads and local-model settings remain reachable in their implemented
modules. No absent backend was created to populate the Original.

## Source and preservation

- [Named UI collection](../../apps/windows/internal/ui/web/workspaces/presentation-workspaces.js)
- [Controller and safe projections](../../apps/windows/internal/ui/web/adapters/workspace-controller.js)
- [Presentation schema](../../apps/windows/internal/ui/web/pages/orchestrate/workspace/presentation.js)
- [Widgets and canvas](../../apps/windows/internal/ui/web/pages/orchestrate/workspace/view.js)
- [Shared-theme styles](../../apps/windows/internal/ui/web/pages/orchestrate/workspace/view.css)
- [Isolated browser acceptance](../../scripts/testing/p8_workspace_browser.cjs)

Use the existing `build/p8-home-preview-20261215` evidence directory, with
`workspace-before.json` retaining1,485 known public-input hashes,16 owned
beforetexts, HEAD/index and the starting preview pointer. No new permanent
milestone/cache tree or portable package is introduced. Rollback only owned
hash-matched hunks/new files and registrations together; preserve all prior work,
private data, production/test artifacts, SDK/licenses/designs and Git history.

Current hosted CI/physical/deployed/screen-reader validation is NOT RUN.
Historical accepted8/8 and all deferred Android/identity/WAN/ZIP/H:folder/hardware
requirements retain their actual epochs. No new dependency, backend, permission,
following screen, cleanup, Git publication, release or P9 is authorized.

## Executed result and remaining gate

Final1,671 web tests/123 files PASS. Eighteen isolated Edge groups PASS in
`browser-workspace-2026-12-18T06-13-48-790Z/result.json`, with272 exact public
assets, six typography samples,12 geometry samples and14 screenshots. Actual
pointer/keyboard move/resize, read-only runtime projections, zero resource
mutations, template/draft persistence,16-layout bound, two actual browser-context
Web Locks conflicts, quota/corrupt/session recovery, safe import/export and stale
Home review checks passed. Denial-label retention was reproduced RED and repaired
GREEN; final browser confirms facts are wiped without disabling local UI editing.
Four secure asset checks pass per exact1.26.12/minimum1.25.0, with unchanged final
manifest/order. Final runtime source bytes are verified separately after build.

The first browser preparation selected a native details summary as a button;
correction targets the existing summary. The next passed a parent-realm object
to a child-realm validator; correction constructs the same input in the actual
child context, retaining prototype rejection and the conflict assertion. Later
font and permission-retirement failures remain preserved. Manual visual review
also corrected short-client title/search overlap and asserted actual SVG path
paint after theme changes. No failed receipt is relabeled PASS.

The same owned preview runs PID20780/Edge17768 at the existing output, with272
assets matching source. Only verified-idle owned preview processes were retired
through authenticated graceful shutdown; no installed/forced stop. No portable
EXE/ZIP or production overwrite. Normal configured startup remains approved.
Comparison: `build/p8-home-preview-20261215/workspace-original-comparison.html`.
Owner visual approval remains pending. General workflow execution, in-app docking
beyond the preserved existing panels, native multi-window and full P8 acceptance
are not claimed by this screen. No next screen or publication is started.


## Sidebar entry correction

18 December 2026 correction: the main-sidebar Workspace entry retained the
Home-only `onCustomize` special case. It now uses the shared page navigator like
other implemented screens. Home's footer Customize remains separate. No workspace
collection, layout, draft, runtime/resource owner, backend or permission changed.
The earlier18-group Workspace receipt started from a deep link and did not prove
sidebar entry; it retains that original scope, superseded here for navigation.

The actual reported sidebar failure was reproduced in the isolated real browser
before the fix. Final1,671 web tests/123 files and19 Edge groups PASS, including
Home/Settings entry, pointer/keyboard activation, collapsed rail, active-page
reclick, correct selected navigation and no customization dialog. Home Customize
still opens/closes normally. A preparation failure with incomplete native Enter
simulation is retained; the corrected fixture supplies the actual Enter character
without changing product keyboard behavior. All previous Workspace interactions,
privacy/revision/geometry/two-context and zero-resource-action guards remain.

Verified-idle owned preview20780 retired through authenticated graceful shutdown;
current runtime18660/visible Edge21900 serves all272 source assets byte-for-byte.
Same launcher/output/cache; no forced/installed stop, portable package or production
overwrite. No user setting, workspace layout or physical action was mutated by
live verification. Configured normal startup retains its earlier explicit approval.

Evidence: existing build/p8-home-preview-20261215/workspace-navigation-before.json
(1,495 known public inputs/10 beforetexts), workspace-navigation-node-final.json,
browser-workspace-2026-12-18T06-22-57-776Z/result.json, retained RED
browser-workspace-2026-12-18T06-21-06-594Z/result.json, workspace-navigation-preview-assets.json,
workspace-navigation-final-result.json and workspace-navigation-owned.patch.
Manifest/embed/MIME/order are unchanged, so prior exact-compiler asset checks are
retained, not rerun. Current hosted CI/physical NOT RUN; historical8/8, all deferred
integrations, private data, production/test bundles and Git history remain intact.
Owner visual review next; no following screen, cleanup, publication, release or P9.
