# Root build directory audit and retention proposal

19 December 2026 follow-up: the maintainer explicitly requested another current
P8 test package and safe build cleanup. Fresh metadata-only inventory observed
17,160,916,528bytes (15.982GiB),258,341files;75 ACL-denied directories and5 reparse
entries were preserved/skipped. This is a pre-package lower-bound observation,
not a complete or post-cleanup size claim. Git tracks no build files.

Only these four verified ignored/untracked regenerable caches were removed:

| Removed cache beneath build/ | Files | Logical bytes |
| --- | ---: | ---: |
| p7-mcp-fragment-diagnostic/normal/profile/go-build | 1,822 | 153,046,344 |
| p7-mcp-fragment-diagnostic/race/profile/go-build | 1,834 | 153,066,035 |
| p7-stdlib-fragment-repro/normal/profile/go-build | 1,822 | 153,046,344 |
| p7-stdlib-fragment-repro/race/profile/go-build | 1,822 | 153,046,344 |
| Total | **7,300** | **612,205,067 (583.84MiB)** |

Their standard Go cache README/layout and historical consumers establish that
these hashed artifacts, including generated cached pprof tools, are regenerable.
The current build uses the existing C: user cache. Exact resolved workspace/build
containment, no-reparse ancestors/descendants, unchanged metadata/attributes,
tracked/ignored checks, idle compilers and exclusive file opens passed before
native PowerShell LiteralPath removal. No process/ACL/global setting changed.
Unique checkpoints/rollback/screenshots/logs, private profiles/config/keys/data,
compatibility archives, tools, APKs/releases and all prior/current test, production
and running preview outputs remain preserved.

Observed H: free bytes increased from12,791,709,696 to13,411,368,960. Filesystem
allocation/concurrent activity means the619,659,264 observed delta differs from
logical cache bytes removed. No other deletion is implied. The current private
package is build/windows/testing/20261219-173116-68c2a6/; all earlier bundles remain.

Read-only inventory/proof, exact manifest/script/execution receipt and free-space
observations are under the SAME build/p8-home-preview-20261215/audit-output/:
inventory-current-20261219.json, cache-candidates-20261219.json and
cleanup-regenerable-20261219-*. The restricted preparation/script/free-space
observations remain recorded; normal authorized execution passed without changing
execution policy or filesystem permissions. Regenerate caches using the pinned
tools if a historical diagnostic is repeated. No full regression suite was rerun
for cache-only cleanup; current hosted CI/physical/deferred status is unchanged.

17 December 2026 follow-up: the maintainer again requested removal of unnecessary
old build/test artifacts. Fresh metadata and dependency review authorized only
these24 exact ignored/untracked regenerable trees; deletion completed PASS:

| Removed generated/cache roots | Files | Logical bytes |
| --- | ---: | ---: |
| `windows/preview/go-cache/` | 9,425 | 2,009,513,276 |
| `pre-p8-cleanup-20261215/cache-1.25.0/` | 2,466 | 347,519,337 |
| `pre-p8-cleanup-20261215/cache-1.26.12/` | 2,752 | 326,565,074 |
| 21 legacy root Flutter/plugin/CMake/test-asset trees, exact manifest below | 17,102 | 187,569,951 |
| Total | **31,745** | **2,871,167,638 (2.871GB / 2.674GiB)** |

The21 roots are `.cxx`, `device_info_plus`, `file_picker`, `firebase_core`,
`firebase_database`, `flutter_callkit_incoming`, `flutter_local_notifications`,
`flutter_plugin_android_lifecycle`, `flutter_webrtc`, `jni`, `jni_flutter`,
`mobile_scanner`, `notification_reply_bridge`, `open_filex`,
`permission_handler_android`, `shared_preferences_android`, `share_plus`,
`test_cache`, `native_assets`, `native_hooks` and `unit_test_assets`, all beneath
root `build/`. Current Android build/CI uses `apps/android/build/`. Compiler
caches contain only standard hashed Go outputs/README/trim metadata; preview and
old validation scripts may recreate them. The earlier cache-retention proposals
below are superseded for these exact caches only; unique checkpoint files stay.

Resolved workspace containment, no reparse points, fresh metadata parity, no
tracked files, idle compiler/build tools and exclusive-open checks all passed
before removal. Dart/Java processes were left running. No process, ACL, global
configuration, source, APK/release output, private profile/key/data, compiler/tool,
current/preview/test EXE/ZIP, compatibility baseline, unique screenshot/log/result,
beforecopy or acceptance/rollback record was removed.588 accepted application
input hashes,8 protected artifact/index hashes and checkpoint ancestry remain
unchanged; no regression/build was rerun for cache-only cleanup. Current hostedCI
NOTRUN; historical8/8/deferred integration status unchanged.

Filesystem free space was observed at7,154,241,536 bytes before and10,038,480,896
after (9.349GiB free). Concurrent filesystem activity/cluster allocation mean this
observed delta is distinct from the logical bytes removed. The refreshed pre-clean
build inventory was15.721GiB observed, with75 protected ACL-denied directories and
5 untraversed reparse entries; it is not a post-cleanup size claim.

Exact manifest/script/result/preservation and matched document beforecopies are
under `build/p8-home-preview-20261215/audit-output/cleanup-regenerable-20261217-*`
and `before-cleanup-20261217/`; older receipts remain unchanged. Removed generated
bytes are not rollback backups; regenerate caches with the existing pinned tools
when needed. The transferable test artifact remains at
`build/windows/testing/20261217-142422-10e81f/NearMitra-P8-Windows-x64/`.

16 December 2026 follow-up: the maintainer subsequently explicitly requested
deleting unnecessary build artifacts. After exact path/metadata/no-reparse/
untracked/exclusive-open checks, only these verified regenerable trees were removed:

| Removed generated tree | Files | Logical bytes |
| --- | ---: | ---: |
| `build/app/intermediates/` | 2,305 | 2,649,542,717 |
| `build/core-race-fix-20261215/go-build-cache/` | 7,114 | 608,925,285 |
| Total | 9,419 | **3,258,468,002 (3.258GB / 3.035GiB)** |

Execution receipt: `build/p8-home-preview-20261215/audit-output/cleanup-regenerable-result.json`;
the complete prior entry/size/mtime inventory and exact allowlist script remain
beside it. Both absolute paths were resolved beneath this workspace's build root;
changed/locked/reparse entries would stop deletion. No app outputs/APKs, current
P8/pre-P8 checkpoints, rollback/CI/P7/migration receipts, private profiles/configs/
keys/user data, compilers/scanners, current/preview binaries, release artifacts
or required legacy comparison resource was removed. No ACL/process/Git changes.
Logical bytes removed are not a measured change in filesystem free space.
The earlier full inventory below retains its original non-atomic snapshot;
ongoing builds/evidence mean it is not a post-cleanup current-size claim.

15 December 2026. **Read-only inventory and proposal; no cleanup approved or executed.**
The maintainer requested this audit alongside continued functional P8 Windows
Home work. Nothing in this report authorizes deletion, relocation, permission
changes, history changes or interruption of the running preview.

## Snapshot, size and coverage

The traversal ran **15 December 2026, 19:33:23 to 19:34:10 IST**
(UTC timestamps are retained in the local receipt). Ongoing P8 development was
not paused; this is a non-atomic metadata snapshot, not a filesystem freeze.

| Measurement | Observed result |
| --- | ---: |
| Logical file bytes | **14,754,502,743 bytes** |
| Decimal size | **14.755 GB** |
| Binary size | **13.741 GiB** |
| Regular files | **191,098** |
| Ordinary directories, including build root | **58,220** |
| Major root directories | **240** |
| Root loose files | **2** |
| ACL-denied directory enumerations | **75** |
| Reparse entries recorded without traversal | **5** |
| Git tracked build files | **0** |
| Nonignored untracked build files | **0** |

The total is an **observed lower bound**. All75 blocked directories are under
`build/github-ci-resume-20261215/native-config/` ACL failure fixtures. Their
contents remain unknown/protected; no ACL was changed. Five INetCache reparse
entries were recorded and not followed. No key, credential, user store, browser
database, private configuration, diagnostic log or payload content was inspected.

`GetCompressedFileSizeW` metadata was also collected for every observed regular
file without error. It returned the same total as logical file sizes here. This
API result is **not** a cluster-allocation, directory-overhead, hard-link-deduplication
or reclaimable-space measurement. Do not interpret14.754GB as space that can be
freed. New audit reports were written after the snapshot into the existing
`build/p8-home-preview-20261215/audit-output/`; they are excluded from these totals.

The ignored local evidence contains a complete classification row for every
observed file/directory/reparse entry, aggregate sizes for every directory,
permission errors, timestamps and classification rules:

- `build-file-classification.tsv` (249,323 metadata rows plus header).
- `build-directory-classification.json`.
- `build-audit-summary.json`.

Those raw inventories include local filenames and profile layout; keep them
ignored and do not publish them. This report intentionally exposes only safe
aggregate names and already-public build contracts. Files behind denied ACLs
cannot be individually classified; their entire containing subtree is preserved.

## What the files are

Primary categories below partition the191,098 observed regular files. Secondary
labels overlap: a private synthetic profile can also belong to an archive or P8
checkpoint, and a cache can be inside an essential checkpoint. Classification
uses metadata/path and verified public consumer references; it does not claim
that every profile contains secrets or every archived script is disposable.

| Primary category | Files | Logical bytes | GiB |
| --- | ---: | ---: | ---: |
| active build output | 4 | 56,525,312 | 0.053 |
| archive | 18,621 | 2,632,930,056 | 2.452 |
| current P8/build/compatibility dependency | 38,982 | 1,367,794,853 | 1.274 |
| historical / current test evidence | 16,499 | 708,222,735 | 0.660 |
| private data / synthetic profile | 70,929 | 4,937,925,812 | 4.599 |
| regenerable cache / intermediate | 42,575 | 4,947,269,303 | 4.608 |
| rollback checkpoint | 2,249 | 88,717,425 | 0.083 |
| temporary / reproduction script | 1,239 | 15,117,247 | 0.014 |

The **4.947GB cache/intermediate bucket is a gross candidate class, not an approved
cleanup list**. Current P8 checkpoint folders remain preserved in full, including
their cache/profile children. The private/synthetic-profile class is conservative;
no secret-content finding or secret clearance is asserted.

## Active build, runtime and compatibility dependencies

| Existing path/contract | Verified consumer and role | Retention |
| --- | --- | --- |
| `build/p7-tools/go1.26.12/go/` | [launch-preview.bat](../../launch-preview.bat), [Windows build](../../scripts/windows/build-windows.bat), [validation runner](../../scripts/ci/validate.py) and [SDK scan runner](../../scripts/ci/sdk_security.py) select this approved compiler | Preserve compiler, tools, license/provenance and exact pin |
| `build/p7-tools/go1.25.0/` | Exact minimum lane of the validation runner | Preserve exact compatibility compiler/archive provenance |
| `build/p7-tools/compiler2.12.0/` | Windows race lane defaults to its pinned GCC | Preserve; not a removable application cache |
| `build/p7-tools/bin/govulncheck.exe` | Validation/SDK advisory runners default to this scanner | Preserve approved scanner/provenance |
| `build/p7-tools/module-cache/` | Local tool/module material retained for offline reproduction | Preserve until exact offline rebuild requirements are reconciled; cache naming alone is insufficient |
| `build/windows/current/` | [Canonical build](../../scripts/windows/build-windows.bat), [live fixture](../../scripts/testing/live_headless.cjs) exact binary-path checks and compatibility guide | Preserve current desktop/MCP binaries and associated receipts; no path change without updating all owners |
| `build/windows/preview/` | Root preview launcher uses this developer executable and dedicated Go cache | Active P8 dependency; preserve while any preview/build uses it |
| `build/windows/preview/NearMitra-Home-Preview.exe` | Existing presentation-only preview on loopback43881 | Preserve; not redundant merely because a connected preview is being added |
| `build/windows/preview/NearMitra-Desktop-Preview.exe` | Latest functional Home work is adding the connected normal-runtime development target on43880; it may be created after this snapshot | Preserve this new output and its cache when produced; normal runtime startup is now explicitly authorized by the maintainer |
| `build/windows-release/` | [Installer build](../../scripts/windows/build-installer.bat), [validation runner](../../scripts/ci/validate.py) unsigned payload comparison and README distribution contract | Preserve current outputs/acceptance; do not sign or publish as part of cleanup |
| `build/releases/1.0.4/` | README distribution/checksum references | Historical release artifacts, not runtime inputs; preserve until each exact release checksum and external copy is verified |
| `build/legacy-local/nearmitra-windows-app/build/box-pilot/m92-baseline-box-counter.js` | [Legacy browser comparison](../../scripts/testing/legacy/check_box_pilot_browser.cjs) and its fixture validate/use this exact detector baseline | Required compatibility resource; preserve exact path/bytes |
| `build/p8-*/`, `build/pre-p8-cleanup-20261215/` | Current Home/source/visual/launch checkpoints, beforecopies, ownership, failed and passing receipts/screenshots and cleanup inverse manifests | Preserve all current P8 checkpoints and rollback; audit does not prune them |
| `build/repository-migration-20261214/` | Migration acceptance/graph/path/checkpoint evidence; default validation/security output convention | Preserve essential accepted/failing receipts and ownership; do not rewrite old paths |

The current Home layout preview PID23040/port43881 was already running when this
audit began. Functional Home implementation continues independently. No process
was stopped, port contacted, preview rebuilt, runtime started or hardware action
performed by this audit.

The default production Windows build writes to `build/windows/current/` and
installer builds to `build/windows-release/`. Manual legacy test scripts also
name `build/windows/agent-connections`, `audio-activity`, `box-pilot`,
`external-extensions`, `extensions`, `mcp`, `nearby-connections`, `replay-lab`,
`research-lab`, `scale-workspace`, `workspace` and `experiment-sdk`. Most of those
output directories are **not currently present** under root `build/windows/`;
the current snapshot contains only `current/` and `preview/`. Their public
consumer contracts must be preserved if they are regenerated.

Current Android CI runs from `apps/android` and `apps/android/android`.
Its `../build/app/test-results/...` resolves to **apps/android/build/app**, not
root `build/app`. The Flutter Gradle relocation also resolves within the Android
app. Thus the large root Flutter/plugin build trees are legacy generated outputs,
not current P8 source or inputs to the current Android CI path. README historical
artifact references are not proof that these old root intermediates are active.
No Android build/test was repeated for this conclusion.

## Redundant/obsolete candidates and regeneration limits

| Candidate | Observed size | Interpretation and conditions before any approved removal |
| --- | ---: | --- |
| Root `app/intermediates/` | 2,649,542,717 bytes (2.468GiB) | Legacy Android/Flutter generated intermediates. Current app builds can regenerate equivalent intermediates in apps/android/build; preserve any receipt-linked failure fixture and confirm no open handle first |
| Root `app/outputs/` | 1,088,885,317 bytes (1.014GiB) | Generated APK/build outputs. Some may be historical distribution/signature evidence; reconcile exact artifact/checksum references before pruning |
| Other old root Flutter/plugin/.cxx/test assets and loose Dill | Root Flutter-family directories total3,926,783,581 bytes; loose root files total72,904,512 bytes | Generated compatibility-era artifacts; regenerate through the current Android app/tool pins where needed. This is not byte-identical reproduction or permission to remove release evidence |
| `core-race-fix-20261215/go-build-cache/` | 608,925,285 bytes | Regenerable compiler cache inside a historical failure/fix evidence folder; protect its review/hosted/before files separately. Deletion needs explicit ownership/dependency review |
| `pre-p8-cleanup-20261215/cache-1.26.12/` and `cache-1.25.0/` | 591,207,328 bytes together | Current local validation reused these caches. They are technically regenerable but **remain protected with current P8 checkpoints** under this instruction |
| `windows/preview/go-cache/` | Included in preview164,169,578-byte snapshot | Currently used by preview launcher/build; retain while active. Cache can be regenerated after approval, but the running executable and presentation workspace state are separate |
| Browser/test profiles repeated under old workstreams | Included in4,937,925,812-byte conservative private/profile bucket | Do not infer safe deletion from profile/temporary names. Separate synthetic-owned data, unique diagnostics and any actual private data by a later approved inventory; never inspect/publish credentials casually |
| Old Go1.27.5 installation/archive and older installer/site outputs | Individually listed below | No current project compiler selection. Preserve historical compiler failure/provenance and releases/archives until a maintainer decides their retention |
| Build-local `.ps1/.py/.cjs/.js/.bat/.cmd` scripts | 1,239 files /15,117,247 bytes primary class | Some are unique reproduction scripts or captured source. Promote reusable public scripts only after review; never remove the only reproduction/rollback copy |

No content deduplication was performed across private/binary artifacts. Identical
filenames, lengths or timestamps do not prove duplicate bytes or dispensability.
Historical executables may depend on an exact old source/compiler epoch; they
cannot be replaced by a new build and still claim the same evidence.

## Proposed future organization - approval required before migration

Keep established active contracts unchanged first: `windows/current/`,
`windows/preview/`, `windows-release/`, `releases/` and all original receipt paths.
A maintainable destination for **future** work is:

```text
build/
  windows/current/             canonical development desktop/MCP outputs
  windows/preview/             Home development outputs and active preview state
  windows-release/             existing installer/unsigned-compile contract
  releases/                   protected distribution artifacts/checksums
  tools/<tool>/<exact-pin>/    approved compiler/scanner provenance (future migration)
  cache/go/<version>/<mode>/   shared owned compiler caches, not per-test copies
  cache/flutter/              regenerable current Android/Flutter artifacts
  cache/gradle/               regenerable Gradle cache, signing data excluded
  runs/p8-home/<run-id>/       immutable receipt/raw logs/screenshots per actual run
  checkpoints/<source-epoch>/  beforecopies, patch and ownership/rollback manifest
  evidence/acceptance/<epoch>/ essential approved PASS/FAIL/DEFERRED evidence
  private/<owner-purpose>/    protected local state; never public artifacts
  archives/                   explicitly retained legacy artifacts
  tmp/<owner>/<run-id>/        bounded scratch with an explicit disposition
```

This tree is a proposal, not directories created by this audit. Moving existing
compiler/output paths requires a reviewed path manifest and updating launch,
validation, exact binary guards and documentation together. Original receipts
stay immutable; use an index/redirect manifest rather than rewriting historical
paths. Do not move private configuration or archived user state with a wildcard.
The required box-pilot baseline cannot move until its explicit consumers change.

Use one stable workstream root such as `runs/p8-home/`; do not invent another
permanent milestone root for each minor test. Unique run children are still
necessary for immutable receipts and concurrent ownership. A small mutable
`latest.json` can point to a run, but is not an acceptance receipt. Existing
validation runners already refuse overwriting a prior output; use their output
configuration rather than weakening that guard.

## Proposed retention policy - not retroactive cleanup authority

| Class | Proposed policy for future work |
| --- | --- |
| Current P8 checkpoint, essential acceptance and rollback | Keep through functional/visual approval and subsequent accepted checkpoint; preserve failed/corrected evidence, exact source hashes and inverse rollback. No automatic expiry |
| Private configs, credentials, signing keys, user data and unknown ACL/reparse trees | Keep owner-controlled and ignored. Never delete or migrate through routine cache cleanup; require exact maintainer/owner handling |
| Approved tools and offline dependency material | Keep every currently selected pin plus exact minimum/race/scanner tools. Keep license/checksum/provenance; changing location or retiring a pin is a reviewed decision |
| Active current/preview outputs | Keep while used by a process or public compatibility contract. For future replaced builds, record old hash/owner and retain essential acceptance before considering removal |
| Regenerable caches | Prefer one owned cache per compiler/mode. Future optional age/size budget can prune only after all consumers are idle and required offline dependencies are available; proposed review threshold30days/size budget, no automatic action now |
| Ordinary run scratch/browser cache | At creation, label synthetic ownership and whether it contains private state. After accepted disposition, future scratch may expire after7days; preserve failure/reproduction evidence separately. Current P8 folders do not inherit this expiry |
| Temporary/reproduction scripts | Track reusable reviewed public scripts in scripts/testing; retain exact historical reproducer/argv with its receipt. Do not delete unique ignored implementation or rollback material |
| Historical profiles/screenshots/raw logs | Keep essential acceptance, first failure, fix proof and representative final visual output. Any compression/pruning of redundant runs is a separate approved manifest, never a blanket date-based sweep |
| Release/archive artifacts | Retain until exact checksums, required external copies, signatures/legal provenance and compatibility uses are confirmed; no release publication implied |

A future cleanup approval should name exact resolved paths, expected metadata or
hashes, active-consumer/handle checks, protected exclusions and a rollback/archive
step. Inspect every final target inside this workspace; do not follow reparse
links or bypass deliberate ACL fixtures. Avoid broad `clean`, recursive deletion,
Git reset/stash or user-profile changes. This audit executed none of them.

## Detailed major-directory sizes

All240 root directories and the root loose-file group are listed here. The final
column identifies the largest primary file class in each mixed directory; the
per-file manifest retains each file's own class/tags. Sizes exclude inaccessible
contents and audit output written afterward.

| Root build child | Regular files | Logical bytes | MiB | Largest class / protected use |
| --- | ---: | ---: | ---: | --- |
| `legacy-local` | 53,320 | 4,636,071,303 | 4,421.30 | private data / synthetic profile |
| `app` | 2,450 | 3,739,211,045 | 3,565.99 | regenerable cache / intermediate |
| `p7-tools` | 57,613 | 1,794,678,262 | 1,711.54 | current P8/build/compatibility dependency |
| `core-race-fix-20261215` | 7,409 | 632,460,535 | 603.16 | regenerable cache / intermediate |
| `pre-p8-cleanup-20261215` | 6,470 | 615,299,272 | 586.80 | regenerable cache / intermediate; preserve current P8 |
| `releases` | 12 | 520,333,915 | 496.23 | archive |
| `p8-home-dynamic-20261215` | 5,146 | 350,466,578 | 334.23 | private data / synthetic profile; preserve current P8 |
| `p7-mcp-fragment-diagnostic` | 3,765 | 307,323,142 | 293.09 | private data / synthetic profile |
| `p7-stdlib-fragment-repro` | 3,733 | 307,307,127 | 293.07 | private data / synthetic profile |
| `performance-review` | 17 | 199,412,789 | 190.17 | private data / synthetic profile |
| `windows` | 1,838 | 190,221,808 | 181.41 | regenerable cache / intermediate |
| `github-ci-resume-20261215` | 7,702 | 142,375,840 | 135.78 | regenerable cache / intermediate; 75 blocked directories |
| `p8-home-original-20261215` | 1,701 | 99,873,411 | 95.25 | private data / synthetic profile; preserve current P8 |
| `repository-migration-20261214` | 3,485 | 98,396,470 | 93.84 | historical / current test evidence |
| `p8-dynamic-ui-20261215` | 1,320 | 82,443,011 | 78.62 | private data / synthetic profile; preserve current P8 |
| `[root files]` | 2 | 72,904,512 | 69.53 | regenerable cache / intermediate |
| `test_cache` | 1 | 65,912,512 | 62.86 | regenerable cache / intermediate |
| `p8-a-visual-completion-20261215` | 1,081 | 54,064,037 | 51.56 | private data / synthetic profile; preserve current P8 |
| `legacy-root-audit-20261215` | 12 | 52,912,758 | 50.46 | historical / current test evidence |
| `p2-live` | 179 | 42,391,473 | 40.43 | historical / current test evidence |
| `p7-independent-core-readiness` | 1,396 | 39,265,580 | 37.45 | historical / current test evidence |
| `p7-final-closeout` | 86 | 36,268,346 | 34.59 | historical / current test evidence |
| `repo-rename` | 335 | 36,134,770 | 34.46 | archive |
| `drag-drop-push` | 327 | 35,926,708 | 34.26 | archive |
| `firebase-cleanup` | 325 | 35,923,492 | 34.26 | archive |
| `p7-go126-evaluation` | 532 | 29,429,269 | 28.07 | historical / current test evidence |
| `p7-seven-workstreams` | 1,673 | 29,038,110 | 27.69 | historical / current test evidence |
| `p7-minimum-go-validation` | 88 | 28,566,691 | 27.24 | historical / current test evidence |
| `jni` | 891 | 28,269,834 | 26.96 | regenerable cache / intermediate |
| `flutter_webrtc` | 1,565 | 24,902,136 | 23.75 | regenerable cache / intermediate |
| `p5-composite-baseline` | 1,348 | 20,469,311 | 19.52 | private data / synthetic profile |
| `p7-cloud-error-privacy` | 94 | 17,558,340 | 16.74 | historical / current test evidence |
| `p7-local-ai-error-privacy` | 105 | 16,895,419 | 16.11 | historical / current test evidence |
| `p7-ai-error-privacy` | 101 | 16,198,779 | 15.45 | historical / current test evidence |
| `p7-tool-validation-baseline` | 92 | 15,943,979 | 15.21 | historical / current test evidence |
| `windows-release` | 1 | 15,898,624 | 15.16 | active build output; active contract |
| `p7-sdk-security-review` | 1,227 | 15,778,982 | 15.05 | historical / current test evidence |
| `flutter_callkit_incoming` | 2,142 | 12,898,152 | 12.30 | regenerable cache / intermediate |
| `native-acl-fix-20261215` | 400 | 10,745,277 | 10.25 | historical / current test evidence |
| `shared_preferences_android` | 2,055 | 10,524,741 | 10.04 | regenerable cache / intermediate |
| `p7-mcp-admission-baseline` | 130 | 10,069,774 | 9.60 | historical / current test evidence |
| `p3-wan-recoverable-baseline` | 112 | 9,760,703 | 9.31 | private data / synthetic profile |
| `nearmitra-website` | 75 | 9,484,575 | 9.05 | archive |
| `p7-mcp-upgrade-baseline` | 162 | 9,480,153 | 9.04 | historical / current test evidence |
| `p6-resource-mode-baseline` | 685 | 8,535,659 | 8.14 | historical / current test evidence |
| `unit_test_assets` | 12 | 8,464,150 | 8.07 | regenerable cache / intermediate |
| `p7-analytics-label-baseline` | 87 | 8,133,997 | 7.76 | historical / current test evidence |
| `p7-http-context-completion` | 88 | 6,891,659 | 6.57 | historical / current test evidence |
| `ci-ingress-close-fix-20261215` | 137 | 6,264,746 | 5.97 | historical / current test evidence |
| `p7-sdk-cancel-batch-closure` | 287 | 5,932,160 | 5.66 | historical / current test evidence |
| `p7-native-baseline` | 48 | 5,923,545 | 5.65 | historical / current test evidence |
| `p7-resource-host-baseline` | 96 | 5,432,000 | 5.18 | historical / current test evidence |
| `p6-local-host-baseline` | 332 | 5,389,775 | 5.14 | historical / current test evidence |
| `mobile_scanner` | 1,018 | 5,338,112 | 5.09 | regenerable cache / intermediate |
| `p7-local-ingress-baseline` | 85 | 5,251,237 | 5.01 | historical / current test evidence |
| `p7-runtime-control-baseline` | 86 | 5,179,278 | 4.94 | historical / current test evidence |
| `p7-local-authority-baseline` | 93 | 5,178,191 | 4.94 | historical / current test evidence |
| `p6-tray-baseline` | 335 | 5,105,901 | 4.87 | historical / current test evidence |
| `p6-ipc-drain-baseline` | 328 | 5,030,433 | 4.80 | historical / current test evidence |
| `p7-local-server-baseline` | 84 | 5,021,100 | 4.79 | historical / current test evidence |
| `flutter_local_notifications` | 1,100 | 4,971,575 | 4.74 | regenerable cache / intermediate |
| `open_filex` | 1,399 | 4,802,544 | 4.58 | regenerable cache / intermediate |
| `github-pages-nearmitra-v104` | 106 | 4,745,821 | 4.53 | temporary / reproduction script |
| `p7-runtime-host-baseline` | 87 | 4,268,067 | 4.07 | historical / current test evidence |
| `firebase_database` | 856 | 3,768,045 | 3.59 | regenerable cache / intermediate |
| `github-merge-audit-20261214` | 145 | 3,205,429 | 3.06 | historical / current test evidence |
| `p7-device-controls-baseline` | 70 | 3,151,641 | 3.01 | historical / current test evidence |
| `p7-device-text-baseline` | 71 | 3,120,828 | 2.98 | historical / current test evidence |
| `firebase_core` | 853 | 3,047,003 | 2.91 | regenerable cache / intermediate |
| `p7-peer-render-baseline` | 67 | 2,999,759 | 2.86 | historical / current test evidence |
| `file_picker` | 751 | 2,474,388 | 2.36 | regenerable cache / intermediate |
| `permission_handler_android` | 788 | 2,375,514 | 2.27 | regenerable cache / intermediate |
| `p4-closure-baseline` | 68 | 2,365,633 | 2.26 | historical / current test evidence |
| `.cxx` | 291 | 2,232,129 | 2.13 | regenerable cache / intermediate |
| `p6-outgoing-data-baseline` | 69 | 2,006,537 | 1.91 | rollback checkpoint |
| `background-verification` | 24 | 2,004,674 | 1.91 | historical / current test evidence |
| `ci-two-gates-fix-20261215` | 79 | 1,928,891 | 1.84 | historical / current test evidence |
| `share_plus` | 741 | 1,924,143 | 1.84 | regenerable cache / intermediate |
| `p7-minimum-go-search` | 27 | 1,653,728 | 1.58 | historical / current test evidence |
| `p7-render-boundary-baseline` | 84 | 1,619,615 | 1.54 | rollback checkpoint |
| `notification_reply_bridge` | 678 | 1,586,628 | 1.51 | regenerable cache / intermediate |
| `ci-nil-certificate-fix-20261215` | 42 | 1,575,919 | 1.50 | rollback checkpoint |
| `github-checkpoint-2026-12-14` | 16 | 1,515,529 | 1.45 | rollback checkpoint |
| `device_info_plus` | 667 | 1,486,333 | 1.42 | regenerable cache / intermediate |
| `flutter_plugin_android_lifecycle` | 653 | 1,417,904 | 1.35 | regenerable cache / intermediate |
| `p5-client-profile-baseline` | 73 | 1,415,953 | 1.35 | historical / current test evidence |
| `p6-audio-workflow-baseline` | 62 | 1,406,371 | 1.34 | rollback checkpoint |
| `p3-history-pages-baseline` | 65 | 1,367,786 | 1.30 | rollback checkpoint |
| `p4-media-events-baseline` | 45 | 1,366,449 | 1.30 | rollback checkpoint |
| `p3-metadata-limits-baseline` | 123 | 1,357,586 | 1.29 | rollback checkpoint |
| `p6-local-background-baseline` | 43 | 1,327,303 | 1.27 | rollback checkpoint |
| `p3-wan-trusted-baseline` | 75 | 1,321,740 | 1.26 | rollback checkpoint |
| `p3-iot-health-baseline` | 62 | 1,306,535 | 1.25 | rollback checkpoint |
| `p6-calling-baseline` | 48 | 1,305,695 | 1.25 | rollback checkpoint |
| `p6-wan-operations-baseline` | 48 | 1,283,110 | 1.22 | rollback checkpoint |
| `p3-final-policies-baseline` | 59 | 1,234,611 | 1.18 | historical / current test evidence |
| `p7-repository-audit-20261214` | 14 | 1,225,196 | 1.17 | rollback checkpoint |
| `p6-wan-workers-baseline` | 57 | 1,187,120 | 1.13 | rollback checkpoint |
| `p6-outgoing-controls-baseline` | 46 | 1,178,811 | 1.12 | rollback checkpoint |
| `p7-host-lifecycle-soak` | 47 | 1,177,403 | 1.12 | rollback checkpoint |
| `jni_flutter` | 639 | 1,174,031 | 1.12 | regenerable cache / intermediate |
| `p6-discovery-baseline` | 51 | 1,135,323 | 1.08 | rollback checkpoint |
| `p6-final-integration-baseline` | 63 | 1,118,559 | 1.07 | rollback checkpoint |
| `p3-history-poll-baseline` | 71 | 1,113,049 | 1.06 | rollback checkpoint |
| `p7-full-scope-resume` | 16 | 1,110,893 | 1.06 | rollback checkpoint |
| `p8-preparation-20261214` | 18 | 1,067,795 | 1.02 | rollback checkpoint; preserve current P8 |
| `p6-request-tail-baseline` | 44 | 1,058,146 | 1.01 | rollback checkpoint |
| `p7-peer-allocation-baseline` | 44 | 1,052,177 | 1.00 | rollback checkpoint |
| `p6-transfer-baseline` | 60 | 1,047,510 | 1.00 | rollback checkpoint |
| `p3-gateway-recoverable-baseline` | 88 | 1,027,415 | 0.98 | rollback checkpoint |
| `p3-wan-preference-baseline` | 52 | 1,020,994 | 0.97 | historical / current test evidence |
| `p4-admission-baseline` | 72 | 1,011,119 | 0.96 | historical / current test evidence |
| `p5-runtime-baseline` | 83 | 981,031 | 0.94 | rollback checkpoint |
| `p6-diagnostics-baseline` | 42 | 971,858 | 0.93 | rollback checkpoint |
| `p3-closure-baseline` | 45 | 962,136 | 0.92 | rollback checkpoint |
| `p3-history-baseline` | 42 | 919,854 | 0.88 | historical / current test evidence |
| `p7-core-corrections-request` | 9 | 918,616 | 0.88 | rollback checkpoint |
| `p3-access-recoverable-baseline` | 99 | 902,974 | 0.86 | rollback checkpoint |
| `p5-http-profile-baseline` | 49 | 880,741 | 0.84 | rollback checkpoint |
| `p3-transaction-baseline` | 42 | 859,927 | 0.82 | historical / current test evidence |
| `p3-ai-credential-baseline` | 102 | 848,478 | 0.81 | historical / current test evidence |
| `p3-identity-recoverable-baseline` | 43 | 839,375 | 0.80 | rollback checkpoint |
| `p3-repositories-restore-baseline` | 81 | 839,028 | 0.80 | rollback checkpoint |
| `p6-iot-workers-baseline` | 48 | 818,166 | 0.78 | rollback checkpoint |
| `p6-ai-context-baseline` | 38 | 786,330 | 0.75 | rollback checkpoint |
| `p3-iot-repository-baseline` | 46 | 780,473 | 0.74 | rollback checkpoint |
| `p2-rfcomm-baseline` | 30 | 769,784 | 0.73 | historical / current test evidence |
| `p3-profile-audit-baseline` | 38 | 762,264 | 0.73 | rollback checkpoint |
| `p3-protected-size-baseline` | 38 | 760,953 | 0.73 | rollback checkpoint |
| `p5-registration-baseline` | 34 | 760,807 | 0.73 | rollback checkpoint |
| `p3-remaining-repositories-baseline` | 49 | 756,552 | 0.72 | rollback checkpoint |
| `p2-current-baseline` | 40 | 752,508 | 0.72 | temporary / reproduction script |
| `ui_review` | 4 | 750,947 | 0.72 | archive |
| `p3-bundled-recoverable-baseline` | 55 | 736,899 | 0.70 | rollback checkpoint |
| `p4-cctv-snapshot-baseline` | 41 | 736,182 | 0.70 | rollback checkpoint |
| `github-push-20261214` | 27 | 714,090 | 0.68 | rollback checkpoint |
| `p3-printer-audit-baseline` | 35 | 709,576 | 0.68 | rollback checkpoint |
| `p3-gateway-staging-baseline` | 50 | 703,670 | 0.67 | rollback checkpoint |
| `p3-transfer-media-baseline` | 63 | 697,775 | 0.67 | historical / current test evidence |
| `p3-transfer-quota-baseline` | 52 | 688,213 | 0.66 | rollback checkpoint |
| `p4-media-guard-baseline` | 37 | 664,648 | 0.63 | rollback checkpoint |
| `p7-entry-baseline` | 14 | 658,636 | 0.63 | rollback checkpoint |
| `p3-protected-absence-baseline` | 39 | 633,744 | 0.60 | rollback checkpoint |
| `p4-group-fixtures-baseline` | 12 | 627,902 | 0.60 | rollback checkpoint |
| `p4-native-cleanup-baseline` | 35 | 608,035 | 0.58 | rollback checkpoint |
| `p3-cancel-baseline` | 44 | 602,199 | 0.57 | historical / current test evidence |
| `p3-history-atomic-baseline` | 80 | 599,718 | 0.57 | historical / current test evidence |
| `p4-shared-probe-baseline` | 32 | 569,365 | 0.54 | rollback checkpoint |
| `m22k-baseline` | 2 | 568,130 | 0.54 | temporary / reproduction script |
| `p0-remote-control-baseline` | 42 | 542,422 | 0.52 | historical / current test evidence |
| `p7-fragment-minimum-comparison-retry1` | 76 | 525,691 | 0.50 | historical / current test evidence |
| `p3-history-alias-baseline` | 48 | 520,809 | 0.50 | historical / current test evidence |
| `p7-zip-publication-disposition` | 38 | 467,960 | 0.45 | historical / current test evidence |
| `p2-review-baseline` | 10 | 439,025 | 0.42 | temporary / reproduction script |
| `p3-chat-log-baseline` | 52 | 438,971 | 0.42 | historical / current test evidence |
| `p3-presence-audit-baseline` | 39 | 424,512 | 0.40 | rollback checkpoint |
| `p3-outbound-audit-baseline` | 47 | 392,865 | 0.37 | rollback checkpoint |
| `p3-extension-staging-baseline` | 46 | 315,806 | 0.30 | historical / current test evidence |
| `p3-wan-trust-baseline` | 34 | 311,309 | 0.30 | historical / current test evidence |
| `p3-snapshot-baseline` | 40 | 281,472 | 0.27 | historical / current test evidence |
| `p3-history-publication-evidence` | 18 | 237,068 | 0.23 | historical / current test evidence |
| `p7-rename-disposition` | 12 | 198,726 | 0.19 | historical / current test evidence |
| `github-checkpoint-2026-12-09` | 7 | 198,592 | 0.19 | historical / current test evidence |
| `m21r-baseline` | 14 | 194,257 | 0.19 | historical / current test evidence |
| `p3-redaction-baseline` | 12 | 191,086 | 0.18 | historical / current test evidence |
| `p3-load-baseline` | 17 | 177,992 | 0.17 | historical / current test evidence |
| `p5-client-profile-regression` | 16 | 164,879 | 0.16 | historical / current test evidence |
| `p3-config-baseline` | 13 | 154,168 | 0.15 | historical / current test evidence |
| `p8-home-preview-launch-20261215` | 84 | 148,656 | 0.14 | historical / current test evidence; preserve current P8 |
| `p8-home-preview-20261215` | 69 | 142,472 | 0.14 | historical / current test evidence; preserve current P8 |
| `p7-archive-metadata-review` | 13 | 102,688 | 0.10 | historical / current test evidence |
| `p3-final-policies-affected-regression` | 11 | 82,969 | 0.08 | historical / current test evidence |
| `p5-registration-affected-regression` | 11 | 82,967 | 0.08 | historical / current test evidence |
| `p5-http-profile-affected-regression` | 11 | 82,966 | 0.08 | historical / current test evidence |
| `p4-media-guard-affected-regression` | 11 | 82,966 | 0.08 | historical / current test evidence |
| `p7-peer-allocation-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p7-native-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-wan-workers-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-wan-operations-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-transfer-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-request-tail-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-outgoing-data-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-outgoing-controls-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-local-background-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-iot-workers-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-final-integration-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-diagnostics-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-calling-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-audio-workflow-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p6-ai-context-regression` | 11 | 82,965 | 0.08 | historical / current test evidence |
| `p7-render-boundary-regression` | 11 | 82,964 | 0.08 | historical / current test evidence |
| `p5-composite-affected-regression` | 11 | 82,964 | 0.08 | historical / current test evidence |
| `p5-runtime-affected-regression` | 11 | 82,962 | 0.08 | historical / current test evidence |
| `p3-final-policies-regression` | 11 | 82,960 | 0.08 | historical / current test evidence |
| `p6-resource-mode-regression` | 11 | 82,959 | 0.08 | historical / current test evidence |
| `p4-native-cleanup-regression` | 11 | 82,959 | 0.08 | historical / current test evidence |
| `p5-registration-regression` | 11 | 82,958 | 0.08 | historical / current test evidence |
| `p5-http-profile-regression` | 11 | 82,958 | 0.08 | historical / current test evidence |
| `p4-shared-probe-regression` | 11 | 82,958 | 0.08 | historical / current test evidence |
| `p4-cctv-snapshot-regression` | 11 | 82,958 | 0.08 | historical / current test evidence |
| `p4-media-events-regression` | 11 | 82,957 | 0.08 | historical / current test evidence |
| `p6-local-host-regression` | 11 | 82,956 | 0.08 | historical / current test evidence |
| `p6-ipc-drain-regression` | 11 | 82,954 | 0.08 | historical / current test evidence |
| `p6-discovery-regression` | 11 | 82,954 | 0.08 | historical / current test evidence |
| `p5-composite-regression` | 11 | 82,954 | 0.08 | historical / current test evidence |
| `p4-admission-regression` | 11 | 82,954 | 0.08 | historical / current test evidence |
| `p5-runtime-regression` | 11 | 82,953 | 0.08 | historical / current test evidence |
| `p4-closure-regression` | 11 | 82,953 | 0.08 | historical / current test evidence |
| `p6-tray-regression` | 11 | 82,950 | 0.08 | historical / current test evidence |
| `p2-history-tests` | 8 | 82,949 | 0.08 | private data / synthetic profile |
| `p6-wan-workers-review-profile` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p6-wan-operations-review-profile` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p6-tray-manager-regression` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p6-resource-mode-test` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p6-iot-workers-review-profile` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p5-runtime-live` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p5-http-profile-live` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p5-client-security-regression` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p5-catalog-focused-profile` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p3-transaction-tests` | 7 | 81,922 | 0.08 | historical / current test evidence |
| `p3-redaction-tests` | 7 | 81,922 | 0.08 | private data / synthetic profile |
| `p7-fragment-minimum-comparison` | 14 | 77,588 | 0.07 | historical / current test evidence |
| `m22g-baseline` | 7 | 69,409 | 0.07 | historical / current test evidence |
| `p3-archive-baseline` | 9 | 64,952 | 0.06 | historical / current test evidence |
| `push-2026-12-11` | 9 | 62,877 | 0.06 | archive |
| `github-push-checks` | 2 | 43,593 | 0.04 | historical / current test evidence |
| `p3-write-review` | 6 | 38,287 | 0.04 | historical / current test evidence |
| `m22i-baseline` | 1 | 24,047 | 0.02 | historical / current test evidence |
| `p3-normalization-baseline` | 12 | 18,055 | 0.02 | historical / current test evidence |
| `m22m-baseline` | 2 | 15,924 | 0.02 | historical / current test evidence |
| `p2-cert-review` | 8 | 9,509 | 0.01 | historical / current test evidence |
| `m22o-baseline` | 1 | 8,622 | 0.01 | historical / current test evidence |
| `cdf7e3f184d0edafdb0792ed8810113e` | 8 | 2,585 | 0.00 | regenerable cache / intermediate |
| `m22l-baseline` | 1 | 1,956 | 0.00 | historical / current test evidence |
| `p3-metadata-limits-regression` | 2 | 1,039 | 0.00 | private data / synthetic profile |
| `p3-transfer-quota-regression` | 2 | 1,038 | 0.00 | private data / synthetic profile |
| `p3-outbound-audit-regression` | 2 | 1,038 | 0.00 | private data / synthetic profile |
| `p3-wan-preference-regression` | 2 | 1,037 | 0.00 | private data / synthetic profile |
| `p3-history-poll-regression` | 2 | 1,036 | 0.00 | private data / synthetic profile |
| `native_assets` | 1 | 45 | 0.00 | regenerable cache / intermediate |
| `native_hooks` | 1 | 32 | 0.00 | regenerable cache / intermediate |

## Important nested sizes

These are subsets of the major totals, not additional space. They explain the
largest active tools, cache concentrations, archives and generated outputs.

| Nested path | Regular files | Logical bytes | MiB |
| --- | ---: | ---: | ---: |
| `p7-tools/compiler2.12.0` | 9,446 | 762,570,034 | 727.24 |
| `p7-tools/go1.26.12` | 15,067 | 311,785,868 | 297.34 |
| `p7-tools/go1.25.0` | 14,497 | 276,266,371 | 263.47 |
| `p7-tools/go1.27.5` | 15,674 | 247,623,631 | 236.15 |
| `p7-tools/module-cache` | 2,925 | 31,288,306 | 29.84 |
| `p7-tools/bin` | 1 | 16,433,152 | 15.67 |
| `p7-tools/tool-gopath` | 1 | 3,452 | 0.00 |
| `windows/preview` | 1,830 | 164,169,578 | 156.56 |
| `windows/current` | 8 | 26,052,230 | 24.85 |
| `legacy-local/nearmitra-windows-app` | 52,900 | 4,065,662,264 | 3,877.32 |
| `legacy-local/flutter-root` | 180 | 427,770,309 | 407.95 |
| `legacy-local/android` | 235 | 136,098,394 | 129.79 |
| `legacy-local/legacy-public-assets` | 5 | 6,540,336 | 6.24 |
| `app/intermediates` | 2,305 | 2,649,542,717 | 2,526.80 |
| `app/outputs` | 31 | 1,088,885,317 | 1,038.44 |
| `app/tmp` | 92 | 753,632 | 0.72 |
| `app/reports` | 8 | 22,220 | 0.02 |
| `app/test-results` | 6 | 3,895 | 0.00 |
| `app/generated` | 3 | 2,421 | 0.00 |
| `app/kotlinToolingMetadata` | 1 | 623 | 0.00 |
| `app/gmpAppId` | 3 | 135 | 0.00 |
| `pre-p8-cleanup-20261215/cache-1.26.12` | 2,752 | 326,565,074 | 311.44 |
| `pre-p8-cleanup-20261215/cache-1.25.0` | 2,366 | 264,642,254 | 252.38 |
| `pre-p8-cleanup-20261215/before` | 1,137 | 10,471,516 | 9.99 |
| `pre-p8-cleanup-20261215/graphs-1.26.12-owned-cache` | 44 | 81,547 | 0.08 |
| `pre-p8-cleanup-20261215/graphs-1.25.0-owned-cache` | 44 | 79,508 | 0.08 |
| `pre-p8-cleanup-20261215/ui-icon-fallback-compile` | 21 | 49,078 | 0.05 |
| `pre-p8-cleanup-20261215/graphs-1.26.12` | 21 | 22,087 | 0.02 |
| `pre-p8-cleanup-20261215/forwarder-fixture` | 6 | 632 | 0.00 |
| `core-race-fix-20261215/go-build-cache` | 7,114 | 608,925,285 | 580.72 |
| `core-race-fix-20261215/review` | 254 | 22,061,915 | 21.04 |
| `core-race-fix-20261215/before` | 6 | 816,839 | 0.78 |
| `core-race-fix-20261215/hosted` | 6 | 391,897 | 0.37 |

## Audit disposition

**No pre-existing build file or directory was deleted, moved, renamed, regenerated
or opened for content inspection by this audit.** Only this Markdown report and ignored
metadata manifests in the existing preview evidence folder were written. Git
history/index and remote settings are unchanged. Current P8 implementation and
its running preview were not interrupted. Hosted CI was not rerun; prior8/8
acceptance remains attached to its accepted source epoch, and all deferred
integration requirements remain unchanged. Await explicit cleanup-inventory
approval before any future deletion or relocation.
