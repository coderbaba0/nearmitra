# NearMitra repository audit and restructuring plan

14 December 2026. **ACCEPTED BY MAINTAINER. Migration/local validation and README-only reservations accepted; final local checkpoint authorized.**

The maintainer has approved final P7 closure for **Independent Windows Headless Resource Core Readiness**. The maintainer subsequently approved this plan with explicit checkpoint, privacy, validation and no-push safeguards. P8, public SDK development and release preparation remain held. Restructuring must be approved, implemented and validated before the separate P8 decision.

## 1. Governing documents and scope

Latest acceptance, 14 December 2026: the maintainer accepts completed migration, future README reservations and existing local validation, and authorizes the final reviewed LOCAL checkpoint. See [checkpoint scope](development/REPOSITORY_MIGRATION_CHECKPOINT.md). Preserve1832088/history and do not push or repeat passing regressions without a technical cause. After the checkpoint, only a read-only P8 design/source review and implementation plan are authorized; implementation awaits separate approval. Earlier proposal/preparation wording below remains a dated baseline.

Latest scope clarification, 14 December 2026: the maintainer explicitly approves README-only reservations for missing named future paths. See [the complete tree/module register](architecture/REPOSITORY_STRUCTURE.md). This supersedes earlier no-placeholder-folder wording only for these honest NOT IMPLEMENTED documentation reservations; it does not approve source stubs, new modules/dependencies, build/CI targets, public SDK/platform implementation, P8 or push. Completed migration evidence remains immutable.

The complete [NearMitra GitHub management document](governance/NearMitra_GitHub_Management.md), version 1.0, 10 December 2026, was read through sections 1–6. Its policy is **monorepo first, modular ecosystem later**, with an approved, history-preserving migration after Core readiness. Its target tree is a proposal, not evidence that every listed platform or module exists.

This plan applies that document; it does not replace its architecture. Reviewed alongside it:

- [Master architecture v3](architecture/NearMitra_Master_Architecture_v3_FINAL.md), [architecture audit](architecture/ARCHITECTURE_AUDIT_M20_2026-12-06.md) and [ADRs](architecture/ARCHITECTURE_ADRS_M20_2026-12-06.md).
- [Updated execution plan](governance/NearMitra_Autonomous_Execution_Plan_v1.md), [status](development/DEVELOPMENT_STATUS.md), [decisions](development/DEVELOPMENT_DECISIONS.md) and [risk register](development/DEVELOPMENT_RISK_REGISTER.md).
- [Final P7 acceptance](development/P7_INDEPENDENT_CORE_ACCEPTANCE.md), [deferred integration decisions](development/P7_PENDING_APPROVALS.md), current Go/Flutter manifests, public source imports, embeds, tests, build scripts, ignore rules and contributor instructions.

Architecture requirements describe intended boundaries; only existing source and executed evidence establish implementation. This audit did not perform a new vulnerability scan, secret-history audit, application build or application test run.

## 2. Verified baseline

| Item | Observed state |
| --- | --- |
| Repository | Existing `coderbaba0/nearmitra`; retain repository, URL and history |
| Local branch / HEAD | `develop` / `0342bbd24291164388ba23c98fe4586cc5460bb0` |
| Index / worktree | Index empty; inherited modified/deleted/untracked P7 paths present. These are working features and evidence, not disposable migration debris |
| Tracked / visible untracked files before this report | 1,380 tracked entries, including inherited deletions; 26 nonignored untracked files |
| Flutter application | Repository root, package `farmitra_nearby`, version `1.0.4+5`; local notification plugin under `packages/notification_reply_bridge/` |
| Application Go module | `nearmitra-windows-app/`, module ID `nearmitra-windows-app`, minimum `go 1.25.0` |
| Controlled compiler | P7 approved Go 1.26.12; exact Go 1.25.0 retained for compatibility. Global Go unchanged |
| MCP SDK | Pinned official v1.9.1 with approved local patch; `replace ... => ./third_party/mcp-go-sdk`; that upstream subtree has its own module |
| Local GitHub configuration | No `.github/` directory or tracked workflow files found |
| Remote repository settings | Not queried: branch protection, Actions permissions/runners, secrets, private vulnerability reporting and organization settings remain UNVERIFIED |
| Governing document | 11,823 bytes; SHA256 `65a71b477cec26399ebec05e58ea5560830092ee85508fc76248259adec0a2c1` |
| P7 preservation check in this audit | All 971 frozen runtime inputs, including all 234 SDK files, match the accepted freeze; both fixed executable hashes unchanged |

Audit checkpoint: `build/p7-repository-audit-20261214/`. Its baseline records redacted remotes, visible file hashes, pre-edit copies of seven continuity documents and the accepted runtime/binary hashes. Old P7 receipts remain unchanged. Existing ignored evidence/tool directories and user stores are not migration source.

## 3. Existing structure versus the management proposal

| Management-document area | Existing implementation | Assessment / proposed treatment |
| --- | --- | --- |
| `core/` | `internal/resource`, portable SPKI identity utilities and domain portions of existing contracts | Real minimal domain/Workspace exists. Move verified portable units; universal registry/groups/events are not all implemented products |
| `runtime/` | `resourcehost`, `runtimehost`, `runtimecontrol`, `extensionhost`, `localapi`, `localauthority`, `localingress`, `localserver`, runtime options and authoritative extension manager | Independent headless composition exists. Preserve one Workspace/Manager/Authority/Fence and current lifecycle owners |
| `platform/` | Windows DPAPI, SID/ACL pipes, file checks, native transport and audio metadata bindings, UI-owned COM/capture code | Windows implementations exist across packages. Separate by actual ownership, build tags and interfaces, not filename labels alone |
| `transports/` | LAN discovery/routing, `nearbytransport`, selected RFCOMM/serial clients, WAN integration | Mixed implemented integrations. No automatic BLE GATT, generic USB, compatible RFCOMM server or new OS support claim |
| `protocols/` | `runtimeapi`, audio IPC DTOs, Nearby control, adapter schemas and exact MCP compatibility fixtures | Contracts exist but have dependencies that require care; keep ownership/byte compatibility while separating reusable contracts |
| `providers/` | `adapterhost`, existing native/media/IoT implementations and legacy UI bindings | Some providers exist; many are coupled to application handlers. Preserve whole owning packages until a reviewed seam exists |
| `apps/windows/` | Module-root desktop entry, `internal/ui/web`, launcher/native facades and installer | Existing desktop remains functional. P8 Dynamic Windows UI Framework is future work |
| `apps/android/` | Root `lib`, `android`, app manifests/assets/tests and local Flutter plugin | Existing companion app, not an embedded Go Core. Move as one Flutter project |
| `integrations/` | `cmd/nearmitra-core` CLI/shared `runtimeclient`, four-tool MCP command, Agent Connections and CJS experiment tooling | Existing consumers of the same authority; no additional daemon or client-side policy owner |
| `sdk/` | `sdk/experiments.cjs` is existing internal experiment tooling; local `third_party/mcp-go-sdk` is an upstream dependency | Neither is the future NearMitra public SDK. Go/Python/Android SDKs remain P9 and must not be fabricated by directory renames |
| `extensions/`, `examples/` | HTTP temperature/humidity profiles, saved-temperature composite, lab/simulator examples and experiment fixtures | Real profiles/examples can be organized with their fixtures; no marketplace or arbitrary plugin installation |
| `tests/`, `benchmarks/` | Colocated Go/Dart/JS tests; P7 synthetic harnesses/results mostly under ignored build evidence | Keep unit tests beside packages. Root areas hold cross-component runners and reproducible synthetic scenarios, not every test or private log |
| `docs/`, `scripts/` | Root docs/tool plus many Windows-module architecture, milestone, signing and feature documents/scripts | Consolidate gradually with links/path maps. Preserve immutable historical evidence and original policy documents |
| `.github/` and root governance | README, CONTRIBUTING, LICENSE exist; proposed project security/roadmap/agent/workflow files are incomplete/absent | Add only after plan approval and verified maintainer settings/contact choices. A vendored SDK's governance files are not project governance |

The existing 37 `internal/` directories are not 37 clean layers. In particular `ui`, `config`, `capabilities`, `network`, `extensions`, `identity`, `streaming`, `calling`, `iot`, `transfer`, `ai` and `wan` contain differing mixtures of domain, platform, protocol or application concerns. Moving an entire mixed package into `core/` would misrepresent and potentially weaken the architecture.

## 4. Recommended module and history strategy

**Recommend one application Go module at the repository root, retaining the existing module ID, minimum version, dependency versions and approved SDK patch. Adopt this only in a dedicated, validated migration stage.** This follows the management document's optional root `go.mod`; it does not create new public modules or require `go.work`. The vendored upstream SDK retains its own module/provenance.

Until that stage passes, keep the current Go module intact. Do not first scatter commands and internal consumers outside it. Go restricts imports of an `internal` package to the tree rooted at its enclosing parent; a moved root-level integration cannot simply continue importing the old nested internal tree. See the [Go internal-directory rules](https://pkg.go.dev/cmd/go#hdr-Internal_Directories).

The atomic module stage should initially relocate `go.mod`, `go.sum`, the existing internal tree and required module-relative inputs together. With the module ID unchanged, the old `nearmitra-windows-app/internal/...` import identity can remain unchanged while its filesystem location becomes root `internal/...`. Layer moves then happen separately, package by package, with explicit import/test updates. Root `internal/` is a temporary containment area for remaining mixed implementation, not an invented new public architecture.

**Root-module prerequisite:** this workspace's ignored `build/` evidence includes Go source backups/tools. `.gitignore` does not make those invisible to Go package discovery. Before moving the manifest, enumerate packages in an approved clean source checkout and in the actual developer workspace. Define complete source-package selectors for local validation and prove no backup/tool/SDK copy is selected. Do not delete, move or rewrite old evidence to make `go test ./...` succeed. If ordinary recursive testing cannot be made safe without a further layout decision, stop this stage for review; do not silently replace the full suite with a smaller package set.

An intact relocation of the whole Go module is a lower-change interim alternative if root promotion cannot pass those gates. It preserves builds but leaves the management document's root layer layout incomplete; it is not the recommended final architecture. Multiple new application modules are not justified by current release/maintenance needs.

Preserve the Git object history, repository identity, issue/release links and existing version tags. Use an approved branch/checkpoint policy and tracked moves where appropriate. Separate mechanical moves from behavior changes so history detection and review remain useful. No history rewrite, force push, repository transfer/split, delete/re-upload, reset or stash is part of this proposal.

## 5. Proposed move map and dependency impacts

All destinations below are proposed. No target is currently created merely because it appears here.

| Current source / asset group | Proposed destination / disposition | Required dependency check |
| --- | --- | --- |
| Root Flutter project: `pubspec.yaml/lock`, `lib/`, `android/`, `test/`, `assets/`, analysis/icon YAML, `packages/notification_reply_bridge/` | `apps/android/`, preserving the project's internal layout | Local plugin path, imports/assets, Android manifest/channels, Gradle source/build paths, public config examples and tests |
| `internal/resource/` | `core/resource/` after module stage | No UI/OS/concrete store/AI dependency; same admission, provenance and Workspace semantics |
| Portable identity helpers | Candidate `core/identity/`; retain mixed/native code separately | Review actual selected files/build tags; no legacy trust migration or permission promotion |
| `resourcehost`, `runtimehost`, `runtimecontrol`, `extensionhost` | Corresponding packages under `runtime/` | Same construction order, single owners, cancel/drain/partial cleanup, command fence and lazy creation |
| `localapi`, `localauthority`, `localingress`, `localserver`, runtime options | Corresponding runtime packages; native plumbing under `platform/windows/` only where separated | Auth-before-body rules, exact route/size bounds, shared authority, streaming writer and flush-before-stop |
| `runtimeapi`, shared IPC/adapter DTOs | Contract candidates under `protocols/`; initially retain mixed owners intact | `runtimeapi` currently uses `extensions.ExternalSelection`. Review a neutral value/alias seam before creating a protocol-to-runtime cycle; never regenerate golden contracts to mask change |
| `audioipc`, `localfile`, `usersecret`, native adapters | Windows platform bindings and runtime/protocol packages as their existing seams permit | SID/DACL/remote rejection, DPAPI, native ABI/lifetimes, file ownership and bounded persistence |
| `cmd/nearmitra-core`, shared CLI parser/client and desktop CLI facades | Headless entry under `runtime/` and CLI consumers under `integrations/cli/` | Preserve commands/flags/exit codes and one authoritative runtime; entry stays console-capable |
| `cmd/nearmitra-mcp` with JSON/testdata | `integrations/mcp/` | Same four schemas/full wire, three legacy versions, old SDK client and protected snapshot IPC; explicit metadata-probe exception retained |
| `internal/agentconnections` | Runtime-client integration, classified with MCP/CLI consumers | Same saved read and subprocess cancellation/EOF; no new model inference or authority |
| Module-root desktop entry, launcher/profile facades and `internal/ui/` | `apps/windows/` with its current owning packages; residual mixed internals stay contained until reviewed | Embedded web assets, actual main package and linked resource objects, native ownership, existing GUI/CLI behavior |
| `installer/`, installer resources and build scripts | `apps/windows/installer/` plus repeatable wrappers under `scripts/` | Embedded desktop payload prerequisite, relative installer tests, icons/manifests, no signing/installation as a test side effect |
| `network`, `nearbytransport`, `nearbycontrol`, legacy `wan` | LAN/P2P/selected client transports and protocol/platform seams under management-document areas | Mixed integration packages may remain temporarily contained; keep excluded integration owners out of the independent Core graph |
| `adapterhost`, native/media/IoT provider implementations | `providers/` and Windows platform packages after ownership review | Preserve supported operations, permissions and physical-unavailable behavior; no new provider registration |
| Authoritative `extensions` manager | `runtime/` implementation; reusable domain values/ports only in `core/` when proven | Catalog validation, store factories, scope/pin/generation checks and one manager remain unchanged |
| Existing HTTP/composite profile JSON | `extensions/` with profile fixtures | Stable IDs/schema/relative references; no automatic activation or grants |
| Simulator, lab adapter, Python/CSV demonstrations | `examples/` with owning fixtures; provider runtime code remains under `providers/` | Document exact invocation and synthetic provenance; no duplicate production runtime |
| `sdk/experiments.cjs`, CJS CLI/tests | Internal tooling under `integrations/cli/` or its example support | Update relative `require` paths and preserve documented entry paths with thin forwarding wrappers if needed; this is not P9 |
| `third_party/mcp-go-sdk`, license texts/notices | Root `third_party/`, carried intact with module promotion | Relative replace, all 234 files, exact official-base/patch inventory, nested-module tests, attribution and scanner mapping |
| Root/module feature docs, architecture/ADRs and continuity | `docs/architecture/`, `docs/decisions/`, `docs/development/`, feature guides; retain root indexes/compatibility pointers | Relative links, historical references, clear current versus historical status; do not mutate old evidence receipts |
| Root/module `tool/`, batch/PowerShell helpers | `scripts/` by build/test/task, retaining compatible forwarding launchers | Script-root rather than caller-CWD resolution, argument quoting, exit codes, tool/profile/output roots |
| Cross-component test harnesses and synthetic workloads | `tests/` and `benchmarks/` respectively | Package unit tests remain colocated; port versioned public harnesses from ignored evidence only after removing machine paths/private assumptions |

Current Go packages such as `chat`, `models`, `diagnosticlog`, `pollcache`, `credentials` and `config` require a file/import ownership pass within their move slice. A package name alone is not sufficient to assign it to the pure domain. Their temporary containment is explicit pending migration work, not a claim of a completed boundary.

Linux/macOS/iOS ports, additional hardware transports, automation/marketplace systems, the Dynamic Windows UI Framework and public Go/Python/Android SDK implementations remain future work. Do not create empty folders or new public APIs implying those capabilities.

## 6. Build, path and privacy hazards to resolve

1. **Go module/internal scope.** Move manifest, internal implementation, module-relative replace and consumers coherently. Moving only a CLI/main package first breaks visibility. Root `internal` broadens language-level visibility to the repository, so import-boundary checks must enforce the narrower architectural rules.
2. **Embeds and resources.** `internal/ui/server.go` embeds `web/*`; MCP embeds `tools.v1.json`; installer embeds `web/*`, `NearMitra.exe`, icon and assets. Keep each input with its owning package; parent-directory embed shortcuts do not solve relocation. Both tracked `rsrc_windows_amd64.syso` files are source build inputs and must remain with the correct Windows main packages. Preserve JSON golden bytes.
3. **Fresh checkout installer prerequisite.** The installer needs a generated desktop EXE at compile time. Current local full-Go PASS does not prove a clean CI checkout can compile it. Add an approved, unsigned test-payload preparation step using owned test outputs; never run `build-installer.bat` signing/release logic on an untrusted PR. Full validation must include the installer rather than hiding it with an exclusion.
4. **Entry compatibility.** GUI desktop uses the Windows GUI linker flag; MCP/headless need console/stdio. Preserve those distinctions. Keep old documented batch/PowerShell/CJS entry paths as thin forwarders when required. A raw old `go build .` working directory is not automatically compatible after a main package moves: inventory supported invocations and either supply a shared-run facade or explicitly approve/update that path. Never copy the runtime implementation.
5. **Flutter as one project.** Keeping the local plugin inside `apps/android/packages/` preserves `path: packages/notification_reply_bridge`. Dart resolves relative path dependencies from the pubspec's directory; see [Dart path dependencies](https://dart.dev/tools/pub/dependencies#path-packages). Check Gradle `flutter.source = ../..` and the resolved `../../build` output relationship. Regenerate machine-local registrants/caches using approved tooling; never commit stale absolute paths.
6. **Private configuration.** Add old and new ignore coverage BEFORE approved moves. Current anchored rules include root Dart/Firebase config/launchers and module Windows local config. Inventory only private path metadata; do not automatically carry ignored secrets, user profiles, databases, signing keys or live configs inside moved directories. Obtain an exact maintainer-handled/local relocation decision where needed. Positive public-example and negative `git check-ignore`/tracked-file checks are required; never enable a live backend fallback.
7. **Generated versus tracked inputs.** Root/module `build/`, `Release_APKs/`, caches, installed tools and untracked `Microsoft/` are not a blanket move/delete list. Preserve local evidence in place. Runtime Flutter assets move with the app; `screenshot/` is documentation media and needs link-based classification.
8. **Mixed legacy integrations.** WAN/ZIP/media/UI packages stay separated from the independently supported entry after every move. A flattened folder tree must not introduce import-time initialization or registrations into Core. Keep the MCP capability tool's existing read-only audio/Ollama metadata exception explicit.
9. **Versions and licenses.** Keep app IDs `com.farmitra.nearby`, plugin channels/names, app versions, wire versions, existing tags and GPL-3.0-only project licensing/third-party notices. The policy's illustrative `v0.x` does not authorize resetting existing Windows/Android versions or retagging history.

## 7. GitHub configuration and proposed CI

These are required improvements, not created workflows or verified GitHub settings. Use the seven workflow names from the management document.

| Proposed workflow | Practical gate and limits |
| --- | --- |
| `core-ci.yml` | Formatting/vet, pure-domain and import/initialization boundaries, selected source-package manifest, normal regression; exact minimum-Go compatibility lane and controlled-compiler lane. Do not infer whole-app Linux support |
| `windows-ci.yml` | Windows runtime/IPC/native storage, full normal/race, actual race-instrumented MCP child, strict checkptr and synthetic lifecycle tests. Verify pinned compiler/CC and synchronization library, isolated profiles/temp/cache/ports and explicit no-hardware opt-outs |
| `android-ci.yml` | Current compatible Flutter/JDK 17/Android tooling, lockfile/local plugin, analyze/unit/widget/protocol tests and separately approved build checks. Verify/pin actual Flutter version first; no dependency/tool upgrades or production Firebase/signing credentials |
| `protocol-ci.yml` | Existing MCP four-schema/full-tools goldens, three legacy protocol versions, original SDK client, runtime command/HTTP/IPC and Dart/CJS compatibility. Byte-preserve fixtures and check actual tools/clients, not merely schema syntax |
| `security-ci.yml` | Module verification, source/binary advisory scope as approved, exact local SDK base+patch/mapped review, notices and secret/path safeguards. Report local-SDK attribution limits and actual findings; an exit-zero JSON scan is not a clean verdict by itself |
| `benchmark.yml` | Initially manual synthetic measured scenarios, later schedule only if approved. Include maximum 16 MiB/4 KiB MCP fragmentation under controlled normal/race, admission/blocked-output/cancel/retirement and bounded soak. Record environment, allocations and scope; no SLA or whole-process RAM claim |
| `release.yml` | DESIGN ONLY / deferred until separate release authorization. No active release/signing/package publishing pipeline during repository restructuring or P8 |

Workflow implementation must parameterize currently machine-bound P7 harness paths and use approved tools/fixtures. Preserve original ignored evidence; port only reproducible public scripts into version control. Run the upstream SDK module separately with the app-pinned dependency analysis where required, then run app integration. Cache keys must include OS/architecture/toolchain, CGO/CC where relevant, module checksums and local SDK patch inputs.

Default workflow token permissions should be read-only, with narrowly scoped exceptions; pin third-party actions to reviewed full commit SHAs. Keep untrusted PRs away from production credentials, signing, private/hardware runners and privileged checkout paths. These follow [GitHub's secure-use guidance](https://docs.github.com/en/actions/reference/security/secure-use). Exact action SHAs and hosted-runner/tool availability must be verified when implementing; none is selected here.

Use stable required-check names and an aggregate gate so path filtering or renamed jobs cannot silently remove required coverage. Verify existing GitHub protections before changing them. Follow the management document's solo-maintainer rule: required checks plus documented self-review, without an impossible independent-review requirement. Create CODEOWNERS only with real approved maintainer handles; PR/issue templates should request scope, risk, evidence and rollback.

Add project `ARCHITECTURE.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, `ROADMAP.md`, `CHANGELOG.md` and `AGENTS.md` as needed, referring to existing authoritative documents instead of duplicating contradictory rules. Verify the private reporting channel before publishing it. Correct contributor setup drift: Go 1.23 is obsolete for this module, the Node command lists only part of the suite, and hardware/background claims need reconciliation against their dated evidence.

No organization creation/transfer, repository split, branch deletion, Dependabot auto-merge, license change or public release is needed to achieve this restructuring.

## 8. Ordered migration slices

Each slice requires a concrete path manifest, before/after hashes, focused diff, relevant tests and a stop/rollback condition. Approval of this proposal must explicitly cover the selected structure/module strategy and the dedicated migration/checkpoint policy. It does not imply permission to publish or start P8.

| Stage | Work after approval | Required exit / stop condition |
| --- | --- | --- |
| M0 — Protect the accepted baseline | Review inherited dirty/untracked P7 files and proposed checkpoint; verify HEAD/index/remotes, fixtures, source freeze and binaries. Approve a dedicated branch/checkpoint before any tracked moves | Every existing path attributed; no broad `git add .`, reset/stash or overwrite. Do not start migration without a recoverable approved checkpoint |
| M1 — Make validation relocatable | Version public test/build entry scripts and source-package/boundary manifests; define clean-checkout installer payload preparation, tool/profile/temp/output parameters and old/new ignore rules | Clean-checkout and existing-workspace package inventories agree on intended packages; public config works without private values; install/signing/hardware absent |
| M2 — Move the Flutter project as one unit | Move only approved tracked Flutter/plugin/assets/tests/manifests to `apps/android/`; update docs/tools/ignore coverage and approved local path handling | Lockfile/dependencies/app IDs unchanged; plugin/asset/Gradle paths resolve; analyze/tests and approved build checks pass. Retain pre-existing findings explicitly |
| M3 — Promote the Go module atomically | Retain module ID/minimum/deps; move manifest/internal tree/SDK/notices and required relative inputs coherently. Update every affected import, test/fixture/JS path, controlled entry script and source selector in this same checkpoint | No new/missing unintended package, replace or import cycle; embeds/resources compile. Stop if ignored evidence enters the package set or an old supported entry has no compatible path |
| M4 — Align independent Core/runtime/platform/contracts | Move proven portable packages first, runtime owners next, then platform/contract seams in small groups; update import paths/tests together | Same authoritative owners, no interface/policy change, no excluded integration in Core graph; exact schemas and shutdown/storage/admission behavior pass |
| M5 — Align applications and integrations | Relocate desktop/installer and MCP/CLI consumers with embeds/testdata/syso; retain wrappers as approved. Keep mixed legacy packages contained until a verified seam exists | Desktop/console flags and entry behavior preserved, fresh installer compile works, old-client/same-runtime parity passes; no provider/capture/model activation |
| M6 — Organize profiles, examples, documentation and CI | Move real profiles/examples/tools/docs with a full path/link map. Add reviewed workflows/governance and update required checks together | No future capability implied, no obsolete active path, secrets/generated outputs excluded, scripts usable from documented working directories |
| M7 — Full migration acceptance | Run the complete required matrix on the final epoch; review tracked moves/imports/graph, licenses, build parity, rollback map and current limitations | Maintainer accepts migration report. P8 may then be separately approved; no automatic phase transition |

M2 and Go preparation can be reviewed independently, but avoid overlapping edits to root ignore/docs/manifests. M3–M5 must preserve a working build at each approved checkpoint; do not leave a half-moved module awaiting a later slice. An unexpected behavior change becomes a separate reviewed fix, not a hidden part of a path-only commit.

## 9. Validation matrix and accepted reference evidence

P7's executed evidence is the baseline, **not a claim that the proposed tree has passed**. No application tests were rerun for this documentation-only audit. After moves, compare discovered tests/package counts and fixture hashes to detect missing coverage; counts alone do not prove equivalence.

| Area | Reference / migration acceptance requirement |
| --- | --- |
| Full Go | Current P7: 37 test packages / 1,565 top-level tests normal and race on Go 1.26.12; repeat full selected matrix after Go cross-boundary moves |
| Minimum / native / child | Exact Go 1.25.0 full compatibility; strict checkptr=2 native/Core fixtures; actual MCP subprocess inherits race instrumentation; no suppression |
| Local SDK | Current 234-file patched subtree; 451 top-level SDK tests normal/race, bounded fuzz, exact count/retained-byte admission including legacy batch backing, notifications/control, blocked writes, worker retirement, EOF/cancel/overflow |
| Performance | Current selected-compiler maximum fragmented race evidence about 1.955s plus decoder retirement/Ping. Preserve original Go 1.27.5 FAIL; rerun same scenario rather than shrinking input or dropping race |
| JavaScript | Current 54 test files / 632 PASS; include web, installer, internal experiment tooling and CLI tests after path updates |
| Flutter / Android | Run actual supported analyze/tests and local plugin JVM checks appropriate to the move; obtain exact current test/analyzer baseline rather than importing old counts. Approved builds remain synthetic/build evidence, not device validation |
| Dependency/security | `go mod verify`, full vet, selected graphs, notices and actual source/binary scans including qualified local SDK mapping; compare module list/replace and all SDK bytes |
| Core isolation | ResourceHost/Core entry must still exclude UI/WAN/private initialization/transfer/ZIP/discovery/AI/native capture; retain exhaustive denied-route tests and no duplicate authority |
| Graph baseline | P7 selected closure: ResourceHost 216 total / 18 project packages; Core entry 220 / 21; runtimeclient 206 / 9; MCP 245 / 11. New paths may alter counts; inspect differences and allowed metadata adapters |
| Actual local compatibility | Independent Core + canonical/desktop CLI + four MCP tools + original SDK1 client; cached reads cause zero source calls, explicit simulated read, fresh restart/incarnation, revoke/stale denial, shutdown/closed/EOF and all owned children closed |
| Core storage / lifecycle | Native H: DPAPI/bounded-store/failure/recovery and first-use tests; cancellation/partial cleanup/drain and joined-error exit semantics; isolated profiles only |
| Clean checkout / packaging inputs | Source-package and embed manifest, generated unsigned installer test payload, correct resource objects/flags, no dependency on ignored developer binaries/private config |
| Documentation / Git | Link/path validation, `git diff --check`, reviewed rename/import manifest, unchanged user files/history and no unexplained deleted/untracked source |

Use approved toolchain executables by absolute path, process-local environment and the established test hardware opt-outs. If ports are occupied by an installed user app, report the conflict and obtain its closure; never terminate that app as a test cleanup action. Future CI runs have no production credentials or live WAN backend. Keep current fixed-output policy; do not add persistent executables or installers merely for restructuring.

Android secure identity, legacy identity migration, WAN integration, browser/physical/two-machine/deployed checks and Desktop ZIP aggregate policy remain deferred integration requirements. A source move does not resolve them or change their status to PASS.

## 10. Checkpoints and rollback

Before each approved move, record old/new paths, file hashes, tracked versus user-local ownership, dependency/fixture hashes, supported invocation changes and test evidence. If the checkpoint is committed, request commit permission first and use explicit reviewed paths. Preserve all existing commits and attribution; a move does not by itself authorize any commit or push.

Rollback an uncommitted slice only after verifying its current after hashes: reverse that slice's recorded moves/hunks and restore its matching beforecopies. If a file changed later or belongs to the user, stop and review selected changes. No recursive deletion/move of generated paths unless the absolute target and ownership are verified. Never reset/stash the cumulative worktree or touch user stores/credentials.

For a committed migration, prefer an explicitly approved revert of the migration checkpoint; do not rewrite shared history. Restore manifests/imports/embeds/scripts/CI paths together, and rerun the affected checks. Restore Flutter manifests/plugin paths together and refresh only owned generated state. Retain both old and new private ignore rules until local handling is confirmed. Runtime storage/wire formats do not change in a mechanical migration, so there is no user-data rollback/migration.

Keep old ignored P7 source freezes and raw results immutable. New migration receipts refer to them as prior epochs, with their own path mapping and hashes. Do not overwrite them to make relocated paths look historically tested.

## 11. Approved decision and execution limits

Approved package (execution remains subject to the stated stage gates):

1. Adopt the management document's monorepo target through M0–M7, with the single application Go module/root strategy and the explicit package-discovery prerequisite; preserve the upstream SDK module.
2. Move Flutter as one project to `apps/android/`; align existing Go layers/consumers with the proposed map, retaining mixed packages until their verified slice is ready.
3. Approve a dedicated migration branch/checkpoint process before execution. Actual branch creation, commits and pushes need the specific permissions required by the management document; none has happened here.
4. Implement nonrelease CI/governance only with approved tools and verified repository settings; retain the separate gates for device/backend/signing/release actions.

External consumers of old raw filesystem entry paths, GitHub account settings/CI capacity, exact current Flutter SDK pin and private configuration relocation are not yet fully established. They are concrete M0/M1 inputs, not justification to guess support or move private data. Remote permission/configuration changes need their own approval.

This report is a root source/path/self-review audit. Delegated review attempts did not complete because of workspace-credit errors and are **NOT counted as independent review PASS**. A new independent review can be added when available before migration acceptance; no implementation or test result is claimed from those attempts.

**Current outcome:** The maintainer accepts the completed M0-M7 restructuring, README-only future reservations and existing local validation and approves the final reviewed LOCAL checkpoint. See [checkpoint scope](development/REPOSITORY_MIGRATION_CHECKPOINT.md), [migration report](development/REPOSITORY_MIGRATION_ACCEPTANCE.md), [path inventory](development/REPOSITORY_MIGRATION_PATHS.tsv) and [package graph](development/REPOSITORY_MIGRATION_GRAPH.md). Preserve ancestor1832088/history. No remote push/settings change or new successful-regression rerun. After checkpoint verification, only read-only P8 review/planning is authorized; P8 implementation requires plan approval. HostedCI NOT RUN and all integration deferrals retain actual status. Earlier audit/proposal text is the pre-migration baseline.
