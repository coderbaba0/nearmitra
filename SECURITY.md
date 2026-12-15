# Security policy

The accepted P7 scope is Independent Windows Headless Resource Core Readiness: per-user Windows amd64 Core, the existing local authority/storage/lifecycle owners, pinned/scoped adapter operations, CLI and four MCP tools. Acceptance is source/synthetic evidence on a recorded epoch; it is not a release, hardware, browser, deployed, legacy remote-trust or Android security certification.

Consult [the accepted P7 report](docs/development/P7_INDEPENDENT_CORE_ACCEPTANCE.md) and [deferred integration requirements](docs/development/P7_PENDING_APPROVALS.md). Android secure identity, legacy identity migration, Nearby/WAN deployment trust, Desktop ZIP aggregate policy and physical/deployed verification retain their explicit limits. Restructuring does not resolve those risks.

## Reporting a vulnerability

Do not disclose a suspected vulnerability, exploit payload, token, private key, user message, device identifier or live configuration in a public issue or pull request. If this repository offers GitHub private vulnerability reporting, use its **Security → Report a vulnerability** option. Availability has not been verified or enabled by the migration. If no private channel is available, contact the maintainer to arrange one without publishing sensitive details; no unverified email address or response-time promise is provided here.

In the agreed private channel include the affected commit/version and component, threat/permissions required, reproducible steps using disposable data, expected versus actual behavior and the minimum redacted evidence needed. State whether the problem reaches the supported independent Core or an excluded integration. Do not test other people's devices, accounts, keys or live backend data.

## Security changes

Sensitive operations must retain one authoritative runtime and the existing local/pinned-adapter policy. Resource selection, consent, identity, routing, freshness and active sessions are distinct. A saved read or layout import does not authorize provider activation. Keep frame/count/retained-input bounds, cancellation and actual completion ownership; input budgets are not hard whole-process RAM guarantees.

Dependency changes require exact versions, provenance, affected source/binary analysis, local SDK patch review, notices and compatibility tests. Never suppress a finding because a JSON scanner exits zero or because an affected mechanism was not exercised. A scoped scan is not a global, legal or deployed clearance. Preserve the existing project license and upstream patch attribution.

Keep private configurations, user databases, signing material, logs and generated executables out of commits. Public test certificates and linked resource-object build inputs have explicit owning fixtures; do not confuse them with production keys or disposable generated binaries. Never change ACLs, disable antivirus, silently migrate trust or stop an installed user app to make tests pass.

The versioned `tests/compatibility/mcp-sdk-v1` fixture intentionally uses historical upstream SDK 1.0.0 to check old clients with bounded trusted synthetic stdio traffic. Its old dependency advisories are not cleared by current production scans. It is not selected by the production module, shipped as an application SDK or authorized for untrusted/live use. See its fixture README and the migration report.
