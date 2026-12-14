# Repository migration acceptance

14 December 2026. **PASS: approved repository migration and local technical validation.** The maintainer accepts the migration and existing local validation; the final reviewed LOCAL checkpoint is authorized. Scoped P7 remains complete. P8, public SDK development, remote pushes/settings and releases have not started and require separate approval. Hosted GitHub Actions have **NOT RUN**.

## Latest maintainer acceptance

14 December 2026. The maintainer accepts this completed restructuring, README-only future reservations and the existing local validation results. The final LOCAL migration checkpoint is explicitly approved after full staged/unstaged review. See [checkpoint scope](REPOSITORY_MIGRATION_CHECKPOINT.md). Preserve ancestor1832088 and all prior evidence; no push or repeated successful regressions. After checkpoint verification, P8 read-only preparation and a reviewable implementation plan are authorized; P8 implementation remains held. The original executed evidence and dated pre-acceptance wording below are retained.

## Authority, checkpoint and evidence

Implementation follows the approved [migration plan](../REPOSITORY_RESTRUCTURING_PLAN.md) and complete original [GitHub management document](../governance/NearMitra_GitHub_Management.md). The original remains byte-identical: 11,823 bytes, SHA-256 `65a71b477cec26399ebec05e58ea5560830092ee85508fc76248259adec0a2c1`.

- Verified local P7 checkpoint: `1832088c8a0d3b7b8123e4ddea0442dffdaa2c3d`, parent `0342bbd24291164388ba23c98fe4586cc5460bb0`.
- Local branch: `chore/monorepo-migration-20261214`. Migration changes remain uncommitted for review; no push or history rewrite.
- The checkpoint's 57 candidate paths produced 47 Git changes after rename coalescing. Exact staged blobs were reviewed for private/config/generated/unrelated material: zero listed-pattern findings, not a whole-history secret clearance.
- Unset Git identity required a process-only `NearMitra Local Checkpoint <checkpoint@localhost>` author; user/global Git configuration was unchanged.
- Original P7 freezes and PASS/FAIL/DEFERRED receipts are immutable. Migration commands, beforecopies, manifests and results reside under `build/repository-migration-20261214/`.

## Final implemented tree

```text
.github/                       six nonrelease workflows and repository templates
apps/
  android/                     complete Flutter app, Android native, assets/tests
    packages/                  existing notification_reply_bridge local plugin
  windows/                     existing desktop main/resources and installer
    internal/ui/               graphical implementation private to this app
core/                          resource, identity, portable storage ports
runtime/                       existing composition, authority and lifecycle owners
  cmd/nearmitra-core/           independent Windows headless entry
platform/windows/              existing config, DPAPI, IPC and audio bindings
protocols/                     runtime commands, Nearby and legacy DTO contracts
transports/                    existing Nearby, LAN/transfer and WAN integrations
providers/                     existing adapters, media, capabilities, AI and IoT
integrations/                  CLI, four-tool MCP and Agent Connections
extensions/                    real HTTP/composite profiles
examples/                      real simulator and lab adapter
benchmarks/mcp/                explicit maximum-fragment diagnostic
tests/compatibility/mcp-sdk-v1/ exact historical SDK 1.0 client test fixture
scripts/                       CI, Windows entries and development fixtures
docs/                          architecture, governance, development and guides
third_party/                   unchanged approved local MCP SDK patch/notices
nearmitra-windows-app/          thin legacy forwards; ignored prior local artifacts
go.mod, go.sum                 one application module, same identity/minimum/deps
```

The [path inventory](REPOSITORY_MIGRATION_PATHS.tsv) records **1,288 tracked moves**: 164 Flutter, 1,048 Go/assets/tools and 76 documents. It separately records 16 inherited generated Kotlin logs removed from tracking; those files remain local and in history. The [additional-path inventory](REPOSITORY_MIGRATION_ADDITIONAL_PATHS.tsv) covers new governance/tooling/fixtures and retained-path changes/compatibility forwards outside the move map. The [package and dependency report](REPOSITORY_MIGRATION_GRAPH.md) distinguishes real implementations from future work. No future platform, extension or public NearMitra SDK placeholders were created. The nested historical upstream-client module is test-only, not P9 development.

## Architecture preservation

The application retains `module nearmitra-windows-app`, minimum **Go 1.25.0**, existing dependency versions/go.sum and the official-v1.9.1 SDK local patch. Root-relative `ignore ./build` and `ignore ./nearmitra-windows-app` exclude immutable evidence and legacy artifacts from recursive discovery. Both exact compilers passed invalid-ignored-package and included-nested-package controls; supported packages remain in full `./...` validation. No application module split or `go.work` was introduced.

Independent comparison of **780 moved Go files** against the checkpoint, reversing approved imports and applying the same formatter, found **zero production body/API/authority/lifecycle/native ABI changes**. Only three test paths changed: workload evidence parent, MCP package and installer payload. All **234 SDK files**, **25 moved license/patent texts**, root license and **16 JSON working-tree fixtures** retain their original bytes. Five inherited working-tree/Git newline differences are recorded rather than regenerated.

All 37 existing internal packages moved by responsibility without import cycles. Only `apps/windows/main.go` imports `apps/windows/internal/ui`; Go internal visibility keeps graphical UI private to the Windows app. Compiled graphs equal the prior graph after path mapping:

| Consumer | Total packages | Project packages |
| --- | ---: | ---: |
| ResourceHost | 216 | 18 |
| Independent Core entry | 220 | 21 |
| CLI runtime client | 206 | 9 |
| MCP | 245 | 11 |

Core excludes UI, WAN/private initialization, discovery, transfer/ZIP, AI execution and native capture. MCP retains its documented read-only capability metadata exception. One Manager, Workspace, Authority, Fence and lifecycle owner remain authoritative. No competing registry, grant store, session owner or activation path was added. Mixed legacy integrations retain their actual responsibilities and limitations.

Flutter, native Android, assets, tests and the nested local plugin moved together. App identifiers, pubspec, lockfile and plugin contracts are unchanged. The sole Flutter configuration edit removes a machine-specific Gradle JDK-home property; verified JDK 17 is process-local. Embeds, native resource objects, installer inputs, scripts, CJS/CLI forwards and active documentation links were updated. Legacy wrappers resolve to canonical implementations; direct Go/Flutter invocation uses the documented new directories.

## Executed validation

Exact commands, environments, versions, raw output, durations and exits are under `validation/`, `flutter-*`, `gradle-*`, `runtime/` and `sdk-security/` in the evidence root. Public entry points are [`validate.py`](../../scripts/ci/validate.py), [`sdk_security.py`](../../scripts/ci/sdk_security.py) and [`live_headless.cjs`](../../scripts/testing/live_headless.cjs). Go app dependencies were readonly/offline; advisory metadata and bounded Android cache preparation are qualified below.

| Check | Actual result |
| --- | --- |
| Windows Go 1.26.12 full normal / full vet | PASS 37 test packages / 1,565 top-level tests, 147.994s / zero warnings, 4.722s |
| Full Windows race | PASS 37 / 1,565, 400.309s; zero race warnings |
| Actual MCP child inheriting race instrumentation | PASS two cases, 13.405s |
| Exact minimum Go 1.25.0 full normal / vet | PASS 37 / 1,565, 178.550s / zero warnings, 6.002s |
| Local SDK normal / race | PASS 451 tests, 44.656s / 451, 53.405s |
| Bounded SDK fuzz | PASS 10-second, two-worker campaign; 25.195s including setup/compile; selected pin/source parity |
| Strict checkptr=2 / focused owners | PASS five packages / 119 cases, 31.693s / 398 cases, 34.908s |
| Maximum 16 MiB input with 4 KiB fragments | PASS 0.2111853s normal / 2.198988s race; Ping, decoder retirement, goroutines 3 before/after |
| JavaScript | PASS 54 files / 632 tests / zero skips, 3.127s; final portable protocol lane also passed 632 |
| Flutter before/after | PASS locked offline pub, analyzer zero issues, 136 tests; separate supplemental JVM 11 tests |
| Actual native Gradle/JDK 17 | PASS 11 tests, zero failures/errors/skips; 286 tasks, 281 executed, 270.700s |
| Fresh source export: full Go / vet | PASS 37 / 1,565, 162.782s / zero warnings, 3.071s; fresh real unsigned installer payload |
| Fresh source: JS / Flutter | PASS 54 / 632, zero skips / locked pub, analyzer zero, 136 tests |
| Fresh source: OFFLINE native Gradle/JDK 17 | PASS 11 tests, zero failures/errors/skips, 121.318s; 281 tasks executed; zero new artifacts |
| Clean portable historical SDK 1.0 client | PASS actual four tools on both 1.26.12 and exact 1.25.0; saved unavailable Workspace; owned child completion |
| Source / Core / desktop / MCP scans | PASS zero finding IDs/errors in recorded database/configuration |
| Module cache / qualified SDK mapping | PASS verification; 259 actual/mapped packages, 2,721 source fields, zero mapping gaps and zero finding IDs |
| Actual Core + canonical/desktop CLI + MCP | PASS unchanged four schemas, old client, saved/explicit reads, restart/revoke/shutdown/closed/EOF; all owned children closed |
| Workflow/parser/pin/path/source safeguards | PASS stated local review scope; hosted CI NOT RUN |

Full Go lanes contain **17 skip events: 10 named opt-in/hardware/metrics cases plus seven packages without tests**. These are not 17 passing tests. SDK lanes have seven upstream opt-in/tool-dependent skips. Strict checkptr, actual child, JS, bounded fuzz and native Gradle have no skipped tests. Physical capture, Explorer/tray interaction, live Ollama, multicast and workload opt-ins were not activated. Source, graph, golden and live checks supplement test counts.

The maximum-fragment scenario was neither reduced nor dropped from race. Historical Go 1.27.5 timeouts remain FAIL on their original epoch. SDK count/retained-input bounds are **not whole-process RAM/CPU guarantees**. Existing admission, shared batch backing, notification/control, blocked writes, cancellation, EOF/overflow, actual retirement and shutdown tests remain included in normal/race coverage.

## Clean source and tool provenance

A fresh owned C: directory outside the repository was populated from reviewed Git-index tree `c346aaec3d35421ae257b0b5369d37a746e0a277`: **1,415 public files**, no inherited Git/ancestor repository, private/ignored configuration or generated binary. Full clean Go/JS/Flutter/native tests passed. A guarded refresh then changed six tooling/CI files and added five historical-client fixture files; focused clean SDK 1.0 checks passed with both compilers. All **1,214 frozen application/moved inputs and 234 SDK files remained unchanged**. Final documentation/inventory changes do not claim a repeated full-suite run.

Application freeze: `build/repository-migration-20261214/source-freeze.json`, SHA-256 `4724a227c2f5419a0a8fef422c90bb1b4cd3864ce3476a5e31c74cb13da75554`. Final tooling/public path hashes and ownership are recorded separately; older freezes are not rewritten. Clean receipts: `clean-source-go-validation.json` and `clean-portable-legacy-client-validation.json`. Both owned C: fixture/source roots were retired after completion, removing 658,057,566 logical bytes; raw results and three native JUnit XML reports remain in migration evidence. User files, shared caches and prior evidence were preserved.

Go 1.26.12 provenance was rechecked against the official pinned ZIP: all **15,066 extracted tool files / 236,582,207 bytes** match. ZIP SHA-256: `9c7ccefaccc9865cc5493fb02f6eddc053d45acbc6e86f30ab6c400613d7fcf4`. Exact Go 1.25.0, pinned race compiler/synchronization library and govulncheck 1.11.0 were verified by absolute path/hash. No global Go, PATH, Java, Git or dependency version change occurred.

Native Android preparation initially could not run offline because existing artifacts were uncached; a repository guard also stopped an undeclared-host fetch. Those preparation BLOCKED records remain. Resolving unchanged declared pins retained 175 artifact/metadata files / **237,852,530 bytes**, within the authorized bound. Existing full-commit AudioSwitch and exact WebRTC artifact provenance/checksums were verified, without library/SDK upgrade. The clean native lane then ran offline with zero additions. AGP 8.7.3's compileSdk 36 warning remains visible. Binary reproducibility is **NOT ESTABLISHED**; no APK, signing, backend or device operation occurred.

## Security and actual runtime parity

Qualified local-patch analysis uses a checksum-verified official SDK base and exact three changed/five added files, without falsifying production version metadata or upstream cache. Current mapping covers 259 packages, 101 public app files and 52 selected SDK files/10 SDK packages, with zero import/source/module-version gaps. Binary analysis and local `devel` attribution retain their documented limits. Zero finding IDs is not global, legal or deployed security clearance. Historical SDK 1.0 intentionally remains an old-dependency test fixture for bounded trusted traffic and is absent from production module selection. Its original go.mod ends with a checksum-reviewed blank line; the initial Git whitespace warning is retained, and a documented exact-file `blank-at-eof` attribute preserves those original bytes while leaving other whitespace checks active.

Only the two existing persistent validation outputs were overwritten:

| Output | SHA-256 |
| --- | --- |
| `nearmitra-windows-app/build/current/NearMitra.exe` | `27f5cd80741c93e9453884086beb08f5c4125e6606d325f4dfeb8115245617d2` |
| `nearmitra-windows-app/build/current/NearMitra-MCP.exe` | `7045501cf5c06b9209dd50628540b40b2ba94021cf722a39bfa2f7c0cceb7354` |

Independent Core/simulator executables were owned temporary fixture outputs. Unsigned desktop payload copies are required installer compile inputs, not release products. No persistent Core/simulator distribution path was created.

Final `runtime/live-portable/live-headless-evidence.json` verifies 12 two-client cached commands, six current plus one historical MCP saved read with **zero additional adapter requests**; two explicit **SIMULATED 22.5 degC** reads; fresh selection/no restored observation or automatic read after restart; revoke/stale denial; exit zero, closed-runtime unavailable and clean MCP EOF. Legacy/WAN/schedule poison files were unchanged. All owned children closed; no GUI/UDP, one loopback listener. Thirty-second idle samples are bounded observations, not peak/leak/hardware proof.

## CI, local files and deferred scope

Six full-SHA-pinned, least-privilege workflows cover Core, Windows normal/race/minimum, Flutter/native Android units, protocol, source/SDK security and manual performance. See [workflow guidance](../../.github/README.md). Historical-client smoke is versioned and has no ignored P7 source dependency. There is no runnable release workflow, signing/publication job, privileged PR trigger or production credential. Hosted Actions, branch protections, private vulnerability reporting and account settings are **NOT RUN/UNVERIFIED/UNCHANGED**. Node 22.13.1 is the preserved compatibility baseline, not a new security certification.

Contributor/security/architecture/roadmap/changelog/CODEOWNERS/review templates reflect actual capabilities and authority. Source safeguards cover public current files and known binary inputs, not all history or binary contents. Nine expressly approved private local files moved byte-for-byte, remained ignored/untracked and had no contents logged. One absent file stayed absent; one generated target was retained for rollback. Clean source did not copy private values. Desktop may compile existing developer-local WAN config; independent Core/MCP exclude it. No user stores, credentials, grants or wire formats migrated.

[P7 acceptance](P7_INDEPENDENT_CORE_ACCEPTANCE.md) and [deferred requirements](P7_PENDING_APPROVALS.md) retain their meanings. Android secure identity, legacy remote identity/permission migration, Nearby/WAN integration/trust, Desktop ZIP aggregate policy, historical H: transfer Rename AccessDenied, hardware/browser/two-machine/DirectP2P/deployed checks remain **DEFERRED, UNRESOLVED or NOT RUN as recorded**. Core graph/route isolation remains verified; moving excluded code does not fix those risks. No unexecuted integration is marked PASS.

## Rollback and final verdict

Use `move-plan.json`, stage beforecopies/patches and final ownership hashes. Verify every current after hash before reversing only the recorded paths/hunks. Restore Go imports/module/replace/embeds/scripts together and Flutter/plugin paths/manifests together. Stop on later/user edits and review selected changes. Keep private files local and separate. Re-tracking generated logs is unnecessary for application behavior. No runtime data migration needs reversal.

The P7 checkpoint is a recovery reference, not permission to reset. No reset/stash, force push, shared-history rewrite or wholesale restoration. Rerun affected checks after rollback. Original evidence/policy remain immutable. A migration commit or remote push requires relevant explicit permission; this technical verdict does not grant it.

**Final verdict: PASS for approved restructuring and local validation; accepted by the maintainer. Final LOCAL checkpoint is authorized; after its verification, read-only P8 preparation/planning only. P8 implementation, public SDK and release work remain held; no remote push.**
