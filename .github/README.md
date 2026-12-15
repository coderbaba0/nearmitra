# Repository automation and review

These local configuration files implement the approved monorepo migration's CI design. Their presence does not prove a GitHub Actions run or an enabled remote protection rule. Record local static checks separately from actual hosted execution.

| Workflow | Verification |
| --- | --- |
| `core-ci.yml` | Portable domain and architecture checks at Go 1.25.0 and 1.26.12; no whole-app Linux support claim |
| `windows-ci.yml` | Current full normal/race, exact-minimum compatibility and the complete JavaScript suite |
| `protocol-ci.yml` | Runtime/HTTP/IPC/MCP contracts, immutable SDK 1.0 test client against the current trusted stdio server, and current local SDK compatibility |
| `android-ci.yml` | Exact Flutter/Dart/JDK 17 tooling, installed Android SDK 36, existing exact NDK pins prepared only in disposable runners, lock-preserving analysis/Flutter tests and native `:app:testDebugUnitTest`; no device/backend/APK/signing work |
| `security-ci.yml` | Source/dependency checks and the pinned advisory scanner; local SDK attribution limits remain explicit |
| `benchmark.yml` | Manual bounded synthetic measurements including maximum fragmented MCP input; no installed-capacity or physical guarantee |

There is deliberately no runnable `release.yml`: release preparation, signing, distribution and publication remain outside this migration's authority. That workflow requires a later concrete release decision.

All workflows use read-only default token permissions, public hosted runners, immutable action commit pins and no signing or production secrets. No `pull_request_target` or privileged workflow-run checkout is used. Checkout does not persist credentials, clean/reset an existing workspace or modify global Git safe-directory configuration. Go/action caches are disabled until an approved cache trust policy exists. Stable job names and no top-level path filters keep checks visible; remote required-check configuration has not been changed.

The pins were checked against official release/commit/action metadata on 14 December 2026:

- [actions/checkout v7.0.1](https://github.com/actions/checkout/commit/3d3c42e5aac5ba805825da76410c181273ba90b1).
- [actions/setup-go v7.1.0](https://github.com/actions/setup-go/commit/d8cbb8045d7f43706b9177cceb36c1f91a6644d5).
- [actions/setup-node v7.2.0](https://github.com/actions/setup-node/commit/8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce).

Node 22.13.1 is the existing JavaScript test-tool compatibility baseline, not a claim of current Node security clearance. Flutter 3.41.4 is pinned to its official source revision; no Flutter dependency/toolchain upgrade is performed here. Exact Go 1.25.0 is a compatibility lane, not the production compiler selection. Revisit tool security and action pins in an explicitly reviewed update.

Android native CI uses the existing hash-verified Gradle wrapper/distribution pin and the already verified JDK 17. SDK platform 36 must already exist. A guarded disposable GitHub runner step may resolve only the existing exact NDK 27.0.12077973 and 28.2.13676358 pins through the runner-provided official `sdkmanager`, verifies each installed revision and requires pre-existing SDK license acceptance; unexpected license prompts are declined. Gradle Android SDK and Java toolchain auto-download remain disabled, with normal resolution of existing declared Gradle dependencies permitted. This prepares no workstation tools and upgrades no application pins. Private Firebase files must be absent. Generated `local.properties` contains only owned runner SDK/Flutter paths; test XML must retain at least the current 11 native tests with zero failures/errors/skips. Dependency manifests/lock remain unchanged. A hosted native CI result is not inferred from local validation or YAML syntax checks and does not establish device/backend or deployed readiness.

The versioned runner is `python scripts/ci/validate.py <core|windows|protocol|security|benchmark|js>`. CI supplies `NEARMITRA_GO`, `NEARMITRA_EXPECTED_GO`, optional `NEARMITRA_CI_MODE`, `NEARMITRA_CC`/`CC` and `NEARMITRA_GOVULNCHECK`; it must create isolated profiles/temp/output roots, retain failures and refuse occupied user-app ports. A clean checkout must prepare a real unsigned desktop compile payload for installer tests without running signing/install scripts. Original P7 evidence stays immutable and is not a hidden CI prerequisite.

`python scripts/ci/sdk_security.py` separately repeats the qualified SDK source mapping. Security CI explicitly fetches the already-pinned official v1.9.1 base into its cache, then the script keeps dependency resolution offline. It verifies the checksum/base inventory, copies only the selected public Core/MCP source and embeds, overlays the exact local patch in an owned analysis vendor tree, and requires compiled source/import/module parity before scanning. The analysis SBOM's v1.9.1 identity means **BASE + actual local patch**, not an unmodified upstream release or repaired production binary attribution. Actual local replacement/binary scans remain separate and qualified. This script installs no tool or application dependency; public advisory metadata is the only network analysis input.

The [historical SDK 1.0 client](../tests/compatibility/mcp-sdk-v1/README.md) is an existing bounded compatibility fixture, now versioned so clean CI no longer depends on ignored P7 evidence directories. Its separate test-only module/pins remain byte-identical, its upstream MIT license is retained, and protocol CI verifies its actual SDK selection and unchanged manifests after resolving those declared test dependencies. It is used only against the owned current stdio server. Historical dependency advisories are not erased or described as production security clearance; this fixture is not a second application module or a public SDK. Actual current-server source/binary and patched-SDK analysis remain separate gates.

For vulnerability reports follow [SECURITY.md](../SECURITY.md). CODEOWNERS records the existing owner; it does not grant access or make a second approval mandatory. Follow the [management policy](../docs/governance/NearMitra_GitHub_Management.md) and [approved restructuring plan](../docs/REPOSITORY_RESTRUCTURING_PLAN.md) for phase and Git permissions.
