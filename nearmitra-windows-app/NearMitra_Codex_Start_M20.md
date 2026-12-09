# NearMitra — Start Milestone 20 (6 December 2026)

Read `NearMitra_Master_Architecture_v3_FINAL.md` in full. It supersedes previous plans. Work on the existing repository. Run only the read-only audit described in section 21; no production edits, new dependencies, installs, resets, commits or new features. Preserve user changes and Milestone 19 behavior.

Follow sections 11, 12, 15.6, 21 and 22. Record branch/HEAD/status, real paths/symbols, baseline tests/builds, current architecture, transport/extension/security/storage/UI/headless findings, risk register, ADRs and a prioritized phased roadmap. Preserve WAN restrictions and MCP cached-read behavior. Mark unsupported or untested items explicitly.

Core first. Bluetooth/BLE/USB feasibility, independent storage, configuration-driven extensions, headless service, dynamic UI/windows/dashboard templates belong in the design; advanced data/AI extensions remain deferred. Public Go, Python and Android SDKs plus final developer docs come LAST. Define internal contracts early.

Return the audit and one smallest recommended implementation slice with tests and rollback. STOP for maintainer approval; do not implement it yet.
