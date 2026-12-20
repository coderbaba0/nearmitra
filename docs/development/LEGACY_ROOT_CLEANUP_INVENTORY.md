# Local legacy-root inventory and proposed cleanup

## Approved execution, 15 December 2026

The maintainer approved this inventory and safe legacy retirement. Cleanup now
passes its affected local gates. The eight audited roots are absent. Design42
files are byte-identical under docs/design/windows/NearMitra_AI_Desktop_UI;
forwarders are under tests/compatibility/legacy-windows; fixed outputs are under
ignored build/windows/current. Protected remaining Windows52,900 files and
Android/Flutter caches/diagnostics were archived intact under ignored
build/legacy-local. Only verified empty scaffolds were removed. No private
content, source, key or user data was deleted. The dormant native icon fallback
uses its canonical installer asset. Compatibility exports/arguments/exits,
Node35/Go3, both compiler44-package/five-graph equality and public safeguards pass.
Original audit findings below remain dated before-cleanup evidence; the proposed
destinations are implemented only as recorded here, not a new deletion authority.
The modular P8 layout approved later supersedes Section8's old flat-file proposal.
Evidence/beforecopies/inverse moves: build/pre-p8-cleanup-20261215.

15 December 2026. **AUDIT/PLAN ONLY — AWAITING MAINTAINER APPROVAL. No directory,
source, artifact or private data was deleted or relocated. P8 implementation has
not started.** Baseline: feature/p8-dynamic-ui at
`c972a1d44354c6d3441bf6614520ce3fb0f35c85`; index/worktree initially clean.
This report is a new local document, not a cleanup implementation or published
checkpoint. No build, application, test, dependency resolution, signing or release
command was run. No Git history/ref/index mutation or remote setting change.

The existing eight required checks remain accepted on their executed source/PR/
merge epochs: correction `f055d4b`, develop `38bb319`, main `2972970` and PR15/16.
Their validated code tree is `56bec526c987ea6091e4ae9d86d3255010b75e6c`.
No successful regression was repeated for this inventory. This audit/report has
hosted CI **NOT RUN**; it does not claim a new executable acceptance.

## 1. What was actually inspected

Filesystem metadata was enumerated for the whole workspace, including hidden,
tracked, ignored and nonignored untracked entries. Root `.git` internals and this
audit's own ignored evidence directory were excluded from recursive enumeration.
No reparse point was traversed. Ignored/private configurations, signing material,
browser databases, user stores, diagnostic logs and binary payloads were not read
or hashed. SHA-256 comparisons are restricted to already tracked public inputs.

- 1,464 tracked public files; zero nonignored untracked files before this report.
- 176,276 regular filesystem files observed, with 14,274,997,400 logical bytes.
  These are metadata totals, not allocated disk usage or reclaimable-space estimates.
- All eight requested legacy roots were fully enumerated: no access errors or
  reparse points within those eight roots.
- Elsewhere, 75 directories under the preserved
  `build/github-ci-resume-20261215/native-config/` ACL fixtures denied enumeration.
  Their contents remain unknown/protected; no ACL or permission was changed.
- Five INetCache/Content.IE5 reparse entries under root `build/` were recorded and
  skipped. Their targets/contents were not followed. Whole-workspace totals are
  therefore an observed lower bound, not complete private-data clearance.
- 109 nested build files omitted by `git ls-files --others` were subsequently
  confirmed ignored with `git check-ignore`; none remains unclassified.

Full file-level metadata and hashes of public inputs are local/ignored under
`build/legacy-root-audit-20261215/`: `inventory.json`, `target-file-metadata.tsv`,
`classification-and-duplicates.json`, `public-source-baseline.json` and
`windows-summary.json`. Do not publish the raw local inventory: filenames and
profile layout can themselves be private. No private values appear in this report.

## 2. Requested directory inventory

“Ignored” below means untracked and excluded by Git rules; it does not mean safe
to delete. Directory counts include the named root itself. Git does not version
empty directories.

| Root | Tracked files | Ignored files | Other untracked files | Logical bytes | Directories |
| --- | ---: | ---: | ---: | ---: | ---: |
| `nearmitra-windows-app/` | 53 | 52,908 | 0 | 4,263,489,692 | 25,813 |
| `android/` | 0 | 235 | 0 | 136,098,394 | 60 |
| `lib/` | 0 | 0 | 0 | 0 | 6 |
| `assets/` | 0 | 0 | 0 | 0 | 3 |
| `packages/` | 0 | 14 | 0 | 23,070 | 23 |
| `test/` | 0 | 0 | 0 | 0 | 1 |
| `tool/` | 0 | 0 | 0 | 0 | 1 |
| `Microsoft/` | 0 | 0 | 0 | 0 | 4 |

### nearmitra-windows-app/

This is an intentionally retained **compatibility, design-reference and local
artifact namespace**, not the current application source root. Its tracked
[compatibility README](../../tests/compatibility/legacy-windows/README.md) explicitly records
this. Source was moved by file manifests; ignored local artifacts and empty
directory scaffolds were preserved rather than automatically carried or deleted.

Its 53 tracked files are exactly:

| Set | Files | Contents/role |
| --- | ---: | --- |
| `NearMitra_AI_Desktop_UI/` | 42 | 20 original mockups, 20 enhanced raster counterparts, `README.txt`, `Screen_Index.jpg`; required P8 design references |
| `assets/` | 5 | app_logo.png, nearmitra.ico, nearmitra.png, newlogo.png, share.png; exact public asset duplicates described below |
| Root README | 1 | Explains retained compatibility/artifact boundary |
| Root BAT forwards | 3 | build-windows.bat, build-installer.bat, sign-release.bat forward to canonical `scripts/windows/` |
| CJS forwards | 2 | cmd/nearmitra-experiment/main.cjs and sdk/experiments.cjs forward to canonical `integrations/cli/` |

Its 52,908 ignored files include:

- `build/`: 52,896 files / 3,925,963,198 bytes, containing old builds, manual
  fixture output, evidence, browser profiles and caches. Subtrees include
  box-pilot (34,826 files), external-extensions, research-lab, scale-workspace,
  nearby-connections, replay-lab, agent-connections, windows-release and current.
- `build/current/`: eight files—NearMitra.exe, NearMitra-MCP.exe, five PNG files
  and p2-live-evidence.json. These are still the exact fixed output locations
  expected by existing local build/live-validation contracts. Metadata alone
  does not establish binary version, freshness, ownership or disuse.
- Eight loose root executable/backup files and two installer executables, plus
  two empty root logs. Do not classify an EXE obsolete merely from its name.
- Browser-state basenames include 94 each of Cookies, Login Data, History,
  Web Data and Local State, plus Preferences and NetworkPersistentState files.
  Contents were not inspected. These potentially sensitive stores are **protected**,
  even if they originated in synthetic fixtures; they are not blanket cache trash.
- Former `internal/`, `third_party/`, `examples/` and `tool/` subtrees now contain
  only empty directory shells. No `.go`, `.dart`, `.kt` or `.java` file remains
  anywhere under the old Windows root, including its ignored build subtree.
  There are JavaScript artifacts inside ignored build output; their contents were
  not read and they are not treated as additional selected application source.

### android/

All 235 files are ignored local artifacts, with no root Gradle project/source or
private/signing configuration file observed in this legacy tree:

| Category | Files | Logical bytes |
| --- | ---: | ---: |
| JVM crash reports `hs_err_pid*.log` | 28 | 6,348,775 |
| JVM replay logs `replay_pid*.log` | 14 | 25,377,214 |
| `.kotlin/errors/` diagnostics | 83 | 1,639,084 |
| `.gradle/kotlin/errors/` diagnostics | 83 | 1,639,084 |
| Remaining Gradle metadata/cache files | 27 | 101,094,237 |

The two diagnostic sets have matching filenames/sizes; contents were not hashed,
so this is **not** a proven duplicate-content finding. Logs may contain private
diagnostic details. Source and native Android builds use `apps/android/android/`.
There is no remaining root pubspec.yaml to select a Flutter app here.

### lib/, assets/, test/, tool/

These roots contain zero files. `lib/` retains five empty children
(models/providers/screens/services/widgets); `assets/` retains empty docs/images;
`test/` and `tool/` are empty. Canonical source/assets/tests are within apps/android.
The two original Android tooling scripts moved to `scripts/testing/android/`.
The empty directories remain locally because Git moves files, not directory trees.

### packages/

Only 14 ignored files remain under notification_reply_bridge: pubspec.lock,
four `.dart_tool` metadata/version/discovery files and nine Android `.gradle`
metadata/cache files. No Dart/Kotlin plugin implementation remains in this root.
The active seven-file tracked plugin is
`apps/android/packages/notification_reply_bridge/`, selected by its app pubspec.
Do not merge these stale caches/lock artifacts into the canonical plugin.

### Microsoft/

Zero files remain in `Microsoft/Windows/PowerShell/ScheduledJobs/`.
No active workspace-root consumer was found. Current CI prepares the corresponding
hierarchy inside owned synthetic AppData profiles (`scripts/ci/validate.py:154`).
The name and timestamps are consistent with earlier PowerShell-profile fixtures,
but the exact creator is **not proved**. Microsoft module names, HKCU registry
paths and real LocalAppData/Microsoft paths are unrelated to this physical root.

## 3. Active dependencies: what removal would break today

| Consumer | Actual dependency | Required handling before retirement |
| --- | --- | --- |
| [Canonical Windows build](../../scripts/windows/build-windows.bat), line 12 | Compiles `./apps/windows`, but OUTPUT is oldroot/build/current | Change the exact output contract and all its owners together after approval |
| [Controlled live-headless fixture](../../scripts/testing/live_headless.cjs), line 92 | Strictly requires desktop/MCP at oldroot/build/current; Core/simulator use separate owned C: temp paths | Replace with an exact approved new whitelist, hashes and new receipts; do not loosen ownership/path guards |
| [Live test guide](../../scripts/testing/LIVE_HEADLESS.md), line 34 | Documents the same fixed persistent outputs | Update current instructions with the approved new paths |
| [Main README](../../README.md), line 103 | Invokes oldroot/build-installer.bat | Transition the documented entry before wrapper removal; canonical installer output is already root build/windows-release |
| [Experiment guide](../guides/windows/EXPERIMENT_SDK.md), line 16 | Documents old CJS SDK/CLI entries as stable local entry points | Preserve until callers are migrated and retirement is explicitly approved |
| [P8 design review](../architecture/P8_UI_DESIGN_REVIEW.md), line 7 | Links index/README and all 40 mockups at old locations | Move the full pack with unchanged hashes and update current links |
| `scripts/testing/legacy/` | Manual fixtures refer to many old build/evidence paths | Classify active/manual vs historical consumers individually, never mass-replace |
| Root Go manifest | `ignore ./nearmitra-windows-app` keeps old artifacts/private material outside package discovery | Keep the exclusion until entire retirement is verified; preserve module identity |

There is **no temporary-desktop override** in the currently inspected live fixture.
Some legacy PowerShell harnesses address installed app paths and real AppData
configuration (for example check_agent_connections, check_extension_center,
check_scale_workspace). They were inspected as source only. Do not execute them
as cleanup checks or contact/stop an installed user app.

Current hosted workflows build the canonical tree. The Windows validator builds
`./apps/windows`, prepares the real unsigned embed at
`apps/windows/installer/NearMitra.exe`, and discovers JS fixtures in apps/windows,
integrations and scripts/testing/legacy. It does not select oldroot as application
source. Android workflow defaults to apps/android and invokes native Gradle from
apps/android/android. Relative `android/`, `lib/`, `assets/`, `packages/` strings
within that application resolve inside apps/android, not the repository root.
Its local plugin and Flutter Gradle `source = "../.."` also resolve there.

Preserve `module nearmitra-windows-app` in root go.mod. It is the Go import
namespace, not an instruction to compile the old physical directory. Preserve
`github.com/Microsoft/go-winio` as a dependency identity. Neither should be
mass-renamed while cleaning directory names.

## 4. Duplicate source and implementation assessment

No second active Go, Dart or Android implementation was found in the requested
legacy roots. The five tracked old code entries are forwarders, not copied
business logic, Core owners or a second widget/resource registry. Production's
root Go module, vendored SDK module and old SDK1 compatibility-fixture module have
different intentional roles; three go.mod files do not mean three running Cores.
Ignored build snapshots/JavaScript artifacts are not selected implementation;
their private contents were not audited for semantic duplication.

All five old branding files have exact SHA-256 matches in the canonical installer
asset tree; additional active Android/web/icon copies exist:

| Old asset | Matching canonical installer asset | Other examples with the same tracked bytes |
| --- | --- | --- |
| `app_logo.png` | `apps/windows/installer/assets/app_logo.png` | `apps/android/assets/images/app_logo.png` |
| `nearmitra.ico` | `apps/windows/installer/assets/nearmitra.ico` | `apps/windows/farmitra.ico`; `apps/windows/installer/nearmitra.ico`; `apps/windows/installer/web/favicon.ico`; `apps/windows/internal/ui/web/favicon.ico`; `apps/windows/nearmitra.ico` |
| `nearmitra.png` | `apps/windows/installer/assets/nearmitra.png` | `apps/android/assets/images/nearmitra.png`; `apps/windows/installer/web/logo.png`; `apps/windows/internal/ui/web/logo.png` |
| `newlogo.png` | `apps/windows/installer/assets/newlogo.png` | `apps/android/assets/images/newlogo.png` |
| `share.png` | `apps/windows/installer/assets/share.png` | `apps/android/assets/images/share.png` |

Identical bytes do not make canonical embedding/Flutter paths redundant. Keep
their packaging-specific copies unless a separate tested asset redesign is
approved. No direct current old-asset path reference was found. Dormant native
`apps/windows/internal/ui/window.go:160` has CWD-relative icon fallbacks; the
reviewed default desktop entry uses the web launcher, not NewMainWindow. Resolve
that compatibility distinction before dropping the old asset paths.

## 5. Additional local root entries, including ignored content

The actual local root is larger than the public tracked architecture tree. The
public tree intentionally excludes ignored artifacts and cannot prove that a
physical local directory disappeared. The metadata inventory covers:

| Top-level category | Contents and disposition |
| --- | --- |
| apps/core/runtime/platform/protocols/transports/providers/integrations | Canonical working source; preserve. apps and transports also contain ignored current local material; it was not opened |
| scripts, .github, docs | Working tooling/workflows/records; preserve; selected stale instructions need the approved follow-up below |
| third_party | 259 tracked files including the 234-file patched SDK and third-party notices; preserve provenance/licenses |
| examples/extensions/benchmarks/tests/screenshot/config | Existing tracked examples, profiles, explicit benchmarks, compatibility tests, documentation media and public config examples; preserve |
| sdk | Four tracked reserved README files; public SDK implementation remains P9/NOT IMPLEMENTED |
| root `.dart_tool/` | 165 ignored files / 427,730,279 bytes; generated old root metadata/build cache, not app source |
| root `.flutter-plugins-dependencies` | Ignored generated metadata (16,960 bytes); still contains old root plugin paths |
| root `build/` | 120,057 observed files / 8,672,859,437 bytes; current toolchains/caches, immutable P7/migration/CI evidence and local artifacts; partially inaccessible as noted above—do not blanket-clean |
| Release_APKs | Five ignored files / 319,675,094 bytes; owner-built release artifacts, **preserve** pending individual disposition; no release publication authorized |
| .agents/.codex | Empty local tool directories at this snapshot; outside requested cleanup scope |
| .git | Existing complete history/index/config metadata; protected and not recursively inspected or changed |

The root stale Dart/plugin metadata still points to former lib/packages paths;
canonical equivalents under apps/android point correctly. Cleaning only the eight
visible roots would leave these stale metadata references. Do not regenerate
root metadata or merge old caches into active apps/android caches.

Current instructions also need a reviewed repair: the moved Android scripts
background_delivery_check.mjs and profile_capture.mjs still advertise `node tool/`
usage in comments; docs/background-verification.md:64 names the old script path.
Several Windows guides still say “from nearmitra-windows-app” and `node tool/...`.
Some references are dated executed evidence, while others are current how-to
commands. Update only current instructions; never rewrite immutable old receipts
or migration move maps to pretend that the old execution used new paths.

## 6. Proposed cleanup inventory — approval required for every operation

No operation in this table is executed or authorized by this report. Destination
names are proposals, not newly created folders/modules.

| ID | Source/category | Proposed destination/disposition | Precondition/protection |
| --- | --- | --- | --- |
| C1 | 42-file design pack | `docs/design/windows/NearMitra_AI_Desktop_UI/`, preserving internal Originals/groups/index/README | Exact public hashes, no image recompression; update P8/design/current structure links together |
| C2 | Five old asset copies | Retire only the old duplicates, retaining canonical installer/app/Android copies | Resolve all consumers, including dormant fallback contract; approved explicit five-path list |
| C3 | Existing oldroot/build/current fixed artifacts | Proposed ignored `build/windows/current/` | Owner/use check; update canonical build, exact live-test whitelist and guides together; verify binary hashes/new receipts; no arbitrary-path override |
| C4 | Three BAT/two CJS old aliases + old README | Keep during transition; retire after canonical callers/guides/export/argument/exit parity and explicit stable-entry retirement approval | The CJS entries are the internal experiment SDK/CLI aliases, not public P9 SDKs. Unknown callers may still use them; MCP binary-path transition belongs to C3. Do not automatically edit third-party client settings |
| C5 | Old build evidence, loose EXEs, installer outputs | Preserve first; individually owned artifacts may later be archived under proposed `build/legacy-local/nearmitra-windows-app/` | Sensitive browser/user state and unknown executables remain protected; no whole-tree trash decision; historical paths/receipts kept truthful |
| C6 | Root Android diagnostics | Preserve/archive selected logs under proposed `build/legacy-local/android/diagnostics/`, with original relative paths and metadata manifest | Logs may contain private data; no contents/publication; retention decision before any deletion |
| C7 | Root Gradle/Kotlin cache metadata, old plugin `.dart_tool`/lock/cache, root `.dart_tool` and plugin manifest | Regeneration candidates after approved retirement, without merging into canonical caches | Confirm inactive tools/owners and separate diagnostics; keep canonical app locks/source/settings/signing material untouched |
| C8 | Zero-file lib/assets/test/tool trees; zero-file shells within retired roots | Remove only verified empty leaves upward, after approval | Fresh emptiness/scope/reparse checks; if any new file appears, stop and refresh inventory |
| C9 | Empty root Microsoft hierarchy | Same empty-leaf-only proposal | Exact creator unproved; no action on real user Microsoft/PowerShell/Edge locations |
| C10 | Current stale usage comments/guides/tree register | Correct to canonical apps/scripts/design/output paths in the matching approved slice | Preserve historical acceptance, move maps, source epochs and failed/pass receipts |

Recommended sequence is C1/current-link repair, C3/output-contract transition,
C4/deprecation decision and C2/assets review, then individually approved local
artifact/cache/empty-directory handling. These are separate ownership classes,
not permission to run a single recursive cleanup.

Completely removing oldroot while preserving its exact physical entry paths
forever is impossible. Choose either a temporary minimal compatibility directory
until deprecation is approved, or explicitly approve retiring its stable aliases
after consumers migrate. Directory aesthetics must not silently break clients.

Private configs, signing keys, credentials, user stores, active binaries, source,
licenses, protected evidence, approved compilers under root build/p7-tools and all
unknown/inaccessible content are **not deletion candidates**. Missing key-suffix
files in these old roots is not a secret or user-data clearance.

## 7. Execution/validation gates for a later approved cleanup

1. Approve exact inventory IDs/files/destinations and any compatibility retirement.
   Re-enumerate at execution time; changes, unknown ownership, active tool use,
   occupied resources, reparse points or boundary mismatches stop that item.
2. Capture exact before paths/public hashes and protected owner metadata. Establish
   ignore rules before any private/local artifact relocation. Check resolved
   absolute paths remain within the expressly approved workspace/target; do not
   follow junctions or change ACLs to access protected fixture contents.
3. Move tracked design references by an explicit manifest; verify same bytes,
   image/index provenance and current Markdown links. Keep canonical packaging
   inputs and original historical receipts unchanged.
4. For output/forwarder changes, verify argument/exit/export compatibility with
   inert controlled fixtures, exact new path/owner/hash guards, app/MCP/CLI parity
   where genuinely affected and unchanged package/dependency boundaries. Do not
   execute old real-profile PowerShell harnesses, signing/install/release paths
   or stop an installed user application just to validate cleanup.
5. Archive only separately approved owned artifacts. Remove empty directories
   bottom-up with exact literal paths and nonrecursive empty-directory operations;
   new content makes removal fail/stop rather than being deleted recursively.
   Do not run `git clean -fdx`, broad recursive Remove-Item, reset/stash or any
   command that conflates ignored files with disposable files.
6. Keep the current 8/8 accepted epoch intact. Documentation/design-only changes
   need hash/link/source-preservation checks; changed build/compatibility paths
   need their specific regression/ownership gates and required hosted validation
   for the new reviewed epoch. Do not relabel previous CI as testing a future
   cleanup, waive failures, alter pins, or repeat unrelated successful suites
   merely because this inventory was produced.

Rollback is an inverse manifest of approved moved paths and matching owned hunks,
not a repository reset. Do not copy private data into Git/public reports or retain
uncontrolled duplicate active executables. Full oldroot removal is allowed only
after it is empty of protected/required content and every accepted caller has
transitioned or been expressly retired.

## 8. P8 placement after this audit

The existing [P8 plan, Section 3](../P8_DYNAMIC_WINDOWS_UI_PLAN.md#3-ui-architecture-and-placement)
proposes the new dynamic UI at `apps/windows/internal/ui/web/`, with its existing
Go asset/HTTP wiring under apps/windows/internal/ui. Proposed ui-schema,
ui-registry, ui-renderer, ui-actions, ui-components, ui-shell, ui-workspaces,
ui-panels and ui-tokens files are **not implemented**. Initial served files stay
at the existing web asset level unless a separately tested subdirectory manifest
change is approved. Tests stay with their owners. Native Windows primitives stay
in platform/windows; Core remains independent in core/ and runtime/. Design images are
references, not executable UI code. No P8 work or cleanup starts from this plan
without the corresponding maintainer approval.
