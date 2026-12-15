# Roadmap

This file separates accepted source work from planned implementation. It does not grant approval to implement or publish a phase.

| Area | Actual status / next gate |
| --- | --- |
| P0–P6 foundation | Existing security containment, domain/runtime/storage/extension/headless work preserved; consult dated milestone evidence for exact scope |
| Scoped P7 | Maintainer accepted Independent Windows Headless Resource Core Readiness; historical failures and deferred integrations remain recorded |
| Repository migration | Accepted and checkpointed locally at d848020, preserving1832088; no remote push |
| P8 Dynamic Windows UI Framework | Read-only preparation complete; [implementation plan](docs/P8_DYNAMIC_WINDOWS_UI_PLAN.md) awaits approval; code NOT STARTED |
| P9 public SDKs | FUTURE: reviewed Go, Python and Android SDKs only, after Core/UI stabilization. Existing MCP dependency/experiment tooling is not this deliverable |
| P10 developer documentation and release readiness | FUTURE; distribution/signing/publication require separate review and permission |
| Android secure identity, legacy trust migration, Nearby/WAN integration | Deferred integration milestones with explicit policy/dependency/backend/device prerequisites |
| Desktop ZIP aggregate policy and historical transfer publication incident | Deferred integration requirements after proven Core isolation; not fixed by migration |
| Hardware/browser/two-machine/deployed validation | DEFERRED/NOT RUN within accepted Core scope; select resources/consent and execute before making integration claims |
| Other OS ports, new transports and optional advanced extensions | Future implementation requires separate approval; prescribed paths may have README-only NOT IMPLEMENTED reservations, without implied support |

The [execution plan](docs/governance/NearMitra_Autonomous_Execution_Plan_v1.md), [current status](docs/development/DEVELOPMENT_STATUS.md) and [pending integration decisions](docs/development/P7_PENDING_APPROVALS.md) govern dependencies and authority. Keep application and protocol versions separate and preserve existing release history.

The maintainer approved [README-only future path reservations](docs/architecture/REPOSITORY_STRUCTURE.md) on 14 December 2026. Public Go/Python/Android SDKs remain P9; future OS/integration milestone numbers are unassigned. No P8/P9/platform implementation starts by creating these directories.
