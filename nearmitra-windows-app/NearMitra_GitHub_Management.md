# NearMitra — GitHub Repository & Release Management

**Version:** 1.0 | **Date:** 10 December 2026 | **Status:** Proposed maintainer policy

## 1. Strategy and governance

**Decision proposed: Monorepo first, modular ecosystem later.** Keep the existing repository as the primary source of truth while the Windows-first Resource Kernel is being stabilized. Do not create separate application repositories merely because the architecture is modular. A single maintainer can review coordinated changes, run shared tests and release compatible components more easily in one repository.

| Stage | Repository strategy |
|---|---|
| Foundation (P0–P7) | Keep the existing Flutter root and `nearmitra-windows-app/` intact; extract interfaces incrementally. |
| After core readiness | Review and approve a history-preserving move to the target monorepo structure. |
| UI and SDK (P8–P10) | Add actual applications and SDKs when implemented; public SDKs remain last, followed by documentation. |
| Mature ecosystem | Split only components with independent release needs, stable interfaces or distinct maintainers. |

### GitHub organization

An optional organization named `NearMitra` (subject to availability) can host `nearmitra` as its main repository. Later, `extensions`, `examples`, `docs` and `.github` may become separate repositories if their scale warrants it. Keep existing repository URLs, issue history, stars and releases in mind before any transfer. An organization is not required for initial development.

### Authority and scope

This is a companion to the Autonomous Phase-by-Phase Execution Plan v1.0 dated 6 December 2026. It does not authorize moving files, committing, pushing, changing branches, creating a GitHub organization, publishing packages or releasing software. The maintainer must explicitly approve those actions. No UI implementation before P7; public SDK implementation remains P9. Preserve R01/R02 security fixes and all existing user changes.

## 2. Target monorepo and dependency boundaries

The following is a proposed structure, not the current checkout. Create folders only for implemented or actively planned components; do not imply that empty platform folders represent support.

```text
nearmitra/
|-- core/              # identity, registry, policy, sessions, groups, events
|-- runtime/           # composition, dispatch, extensions, IPC, headless
|-- platform/          # windows/; future linux/, macos/, android/, ios/
|-- transports/        # lan/, p2p/, bluetooth/, ble/, usb/, wan/
|-- protocols/         # schemas, control contracts, compatibility fixtures
|-- providers/         # camera, audio, screen, sensors, platform adapters
|-- apps/              # windows/, android/; future desktop/mobile apps
|-- integrations/      # mcp/, cli/
|-- sdk/               # go/, python/, android/ (P9 only)
|-- extensions/        # approved official profiles and providers
|-- examples/          # reproducible developer examples
|-- tests/             # integration and cross-component tests
|-- benchmarks/        # scenarios and measured results
|-- docs/              # architecture, ADRs, API and developer guides
|-- scripts/           # repeatable build/test tools
|-- .github/           # workflows, issue/PR templates, ownership
|-- go.mod             # if a single Go module is selected
|-- README.md, LICENSE, SECURITY.md, CONTRIBUTING.md
`-- CHANGELOG.md, ROADMAP.md, AGENTS.md
```

### Dependency rules

- `core` owns portable domain rules and ports; it must not import UI, native OS APIs, concrete database drivers or AI implementations.
- `runtime` composes the core with providers, storage and transports. All sensitive operations pass through the same policy and session authority.
- Applications, CLI, MCP and SDKs use approved runtime or protocol interfaces. Android may remain a companion using protocol contracts; do not assume it embeds the Go runtime.
- Platform-specific implementations remain behind interfaces. Future operating systems are separate ports, not automatic compatibility claims.
- Use the existing Go module layout until reviewed. If multiple modules are justified, use explicit module dependencies and optionally `go.work` for local development. Test each module independently in CI as well as together.

## 3. Branches, contributions and CI

| Branch | Purpose and rule |
|---|---|
| `main` | Stable reviewed code; release tags originate from verified commits. |
| `develop` | Integration branch during foundation work; retain only while useful. |
| `feature/resource-kernel` | Short-lived feature branch created with maintainer approval. |
| `fix/media-security` | Isolated bug or security fix; avoid unrelated refactoring. |
| `release/v1.0` | Optional stabilization branch; delete only with approval after merge. |

### Change workflow

1. Open an issue or record a bounded slice with scope, risk IDs, acceptance gates and rollback plan.
2. Inspect the worktree and existing changes. Work on an approved branch; never reset, stash or overwrite another contributor's edits.
3. Implement focused changes, update status/decision/risk files, run focused and regression tests, then inspect the diff.
4. With permission, create a commit and pull request. Include test evidence, compatibility impact, security considerations and known blockers.
5. Merge only after required checks pass and maintainer approval. For a solo maintainer, avoid configuring mandatory independent approvals that cannot be satisfied; use required checks and documented self-review until reviewers join.

### Proposed GitHub Actions workflows

| Workflow | Required verification |
|---|---|
| `core-ci.yml` | Go tests, dependency boundary checks, formatting and vet. |
| `windows-ci.yml` | Windows runtime and IPC tests on a Windows runner. |
| `android-ci.yml` | Flutter analyze, tests and approved build checks. |
| `protocol-ci.yml` | Golden fixtures and backward compatibility across clients. |
| `security-ci.yml` | Secret scanning where available, dependency and vulnerability checks. |
| `benchmark.yml` | Manual/scheduled synthetic tests; record environment and measured results. |
| `release.yml` | Manually approved, tagged release; artifact and checksum verification. |

Run affected checks on pull requests and the full required matrix at phase gates. Use least-privilege workflow permissions, pinned third-party actions, isolated fixtures and no production credentials on untrusted pull requests. Do not treat unavailable race tests, native warnings or hardware tests as passes. The current no-extra-build restriction remains in force until changed by the maintainer.

## 4. Versioning, releases and repository separation

### Versioning policy

Use a project-level version such as `v0.x.y` during foundation development. Consider `v1.0.0` only when public contracts and release readiness are reviewed. Track protocol/schema versions separately from app versions. Record supported app/runtime/SDK combinations in a compatibility matrix. Never silently break a wire protocol or expand permissions in a release.

### Example GitHub release assets

| Asset (illustrative) | Purpose |
|---|---|
| `nearmitra-windows-x64.exe` | Windows user application or installer, as implemented. |
| `nearmitra-android.apk` | Android package, if approved for distribution. |
| `nearmitra-runtime-windows-x64.zip` | Headless runtime, if packaged independently. |
| `nearmitra-cli-windows-x64.zip` | CLI distribution, if independently packaged. |
| `checksums.sha256` | Integrity checks for approved release files. |

Release notes should include features, fixes, known limitations, security changes, supported platforms and migration/rollback guidance. Build from a verified tag, use approved signing where available, keep signing secrets out of the repo, and verify artifacts before publication. GitHub-generated source archives do not need manual upload. No automatic publication to GitHub, Google Play or package registries without explicit permission.

### When to split the monorepo

Potential future repositories: `nearmitra-core`, `nearmitra-windows`, `nearmitra-android`, `nearmitra-linux`, `nearmitra-macos`, `nearmitra-sdk-go`, `nearmitra-sdk-python`, `nearmitra-sdk-android`, `nearmitra-extensions`, `nearmitra-labs` and `nearmitra-docs`.

Split only when there is a clear reason: independent release cadence, stable public contracts, separate contributors, or tooling/build isolation. Before splitting, plan versioned dependencies, shared protocol fixtures, CI, license attribution, history preservation, and a migration path for users. Keep one authoritative core; do not copy core source into each app repository.

## 5. Safe migration and maintainer checklist

### Before moving any source

1. Verify the actual repository root, remote, branch, HEAD, dirty paths, module names and existing CI; record them in `DEVELOPMENT_STATUS.md`.
2. Complete P7 or obtain an explicit decision on any deferred validation; do not describe a waiver as a pass. Approve a dedicated restructuring slice and checkpoint policy.
3. Inventory imports, Flutter/Go build paths, packaging scripts, assets, fixtures, protocol references and documentation. Identify external users of public paths and APIs.
4. Preserve history and attribution. Prefer tracked moves (`git mv` where appropriate) in an approved branch, not deleting and re-uploading the entire project. Do not rewrite shared history or force push.
5. Update build/test paths and CI, validate all affected modules, inspect diffs, record regressions and rollback instructions. Merge only after explicit approval.

### Repository documentation and security

| File | Responsibility |
|---|---|
| `README.md` / `ARCHITECTURE.md` | Project overview, actual support, architecture and setup. |
| `LICENSE` / `CONTRIBUTING.md` | Preserve current license and attribution; contribution process. |
| `SECURITY.md` / `CODE_OF_CONDUCT.md` | Private vulnerability reporting and community expectations. |
| `ROADMAP.md` / `CHANGELOG.md` | Planned work versus shipped changes. |
| `AGENTS.md` | Agent boundaries, tests, approval and local workflow. |
| `DEVELOPMENT_STATUS.md` / `DEVELOPMENT_DECISIONS.md` | Resume pointer, evidence and architectural decisions. |
| `DEVELOPMENT_RISK_REGISTER.md` / milestone reports | Risk disposition, limitations, exact tests and rollback. |

Exclude private credentials, user data, local databases, signing keys, device logs, generated binaries and environment-specific files from public commits. Review tracked files and history for secrets before making any new repository public; rotate exposed credentials if found. Do not change the existing license without a separate review.

### Read-only inspection commands

```bash
git rev-parse --show-toplevel
git status --short --branch
git rev-parse HEAD
git remote -v
git diff --stat
git diff --check
```

Run locally; redact remote credentials or sensitive paths before sharing output. These commands do not authorize Git mutations. The next action is still the current core milestone, not repository restructuring.

## 6. References and acceptance

- NearMitra — Autonomous Phase-by-Phase Execution Plan v1.0 (6 December 2026), sections 1–7: authority, ordered phases, security restrictions and continuity records.
- NearMitra — prior GitHub management discussion: monorepo-first proposal, target folders, branches, workflows, release assets and future repository split.

The maintainer should review this proposal after core readiness. Confirm repository layout, module strategy, branching/checkpoint policy, organization ownership, existing license, CI availability and distribution approvals before adopting it. The present repository and account settings must be verified locally; proposed names and paths are not implementation evidence.
