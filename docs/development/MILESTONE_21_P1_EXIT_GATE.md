# P1 — Minimal Resource Kernel extraction gate

2026-12-06. **PASS for the supported minimal fixed composition**, after M21a–r incremental source/functional gates. This is the execution-plan P1 extraction gate, not a complete Kernel, security certification, general registry, headless service or P7 readiness gate.

| P1 exit requirement | Active evidence |
| --- | --- |
| Portable data/ports/errors with real consumers | resource OperationRef/ReferenceError, Capability/View/Observation, SnapshotQuery, ReadOnlyProvider; actual extension validators/providers, metadata query and Workspace consumers; stdlib-only import guard PASS |
| One authority/thin compatibility composition | resource.Workspace owns selection/check state once; HTTP/IPC point at it; injected providers retain their existing native/transport/permission owners; no mirrored registry |
| Last success vs latest attempt/readiness/session/permission | Existing typed graphs and exact goldens preserved; zero readings valid, stale failures retain prior success; metadata/model found is not execution readiness or permission |
| Source vs receipt/provenance | Extension receipt freshness tests, explicit simulated/file-declared/unknown semantics; legacy source-skew limits remain residual R16 |
| Cache/describe has0provider calls/activation | Actual Workspace/Agent/MCP saved-query fixtures, extension traps, scale explicit-read/cache counters, no startup metadata probe |
| Namespace/immutable observations | Four-field binding at acceptance; fixed catalog/composition + manifest-local duplicates tested; full nested snapshot mutation/nil/zero/time tests. General registration/multiple external slots remain unsupported, not silently inferred |
| Initial measurement | Recorded two-capability saved projection and before/after Workspace clone fixtures/allocations. No global indexing, load/capacity or SLA claim |
| Compatibility/cross-boundary regressions | M21r full Go PASS55.990s, JS327 PASS2.789s, Flutter136 PASS21.586s; unchanged HTTP/IPC/four MCP schemas, M19 adapters and CJS replay tests |

R10/R13/R14/R16 are not globally closed. Native/session lifecycle and centralized policy stay with existing owners pending P4/P6. Legacy string outcomes remain for public compatibility. R13 is **not UI-only**: DiscoveryService.sendBeacon still transmits literal RAM/GPU/load/capability/extra model claims in real WireHeader.ComputeInfo (network/discovery.go146–164,577–583); ingestBeacon stores them in Peer.ComputeInfo. The extracted workspacePeer/resource.WorkspacePeer projection omits ComputeInfo/AIHost/provider/model claims, so the new authority does not use them for grants or scheduling. Legacy display/advertisement remains OPEN and requires its own compatibility-scoped work before P7. Source-clock skew acceptance remains a separate R16 residual.

Full native vet still FAILS6 known unsafe-pointer warnings; race testing BLOCKED by CGO/compiler environment. These cannot be waived by this narrower extraction PASS and remain P7 blockers. Full app builds/hardware/deployed behavior NOT RUN. New UI stays behind P7; at P8 analyze the maintainer's entire NearMitra_AI_Desktop_UI reference first. Public SDKs/docs last.

Next authorized phase is **P2 identity/policy/transport boundaries**, starting with a synthetic fixture-backed legacy identity/route/grant inventory and golden protocol characterization. Distinguish claimed IDs, reachable routes and pinned adapter key identity before any migration or new sensitive dispatch. No new authentication protocol, persistent trust/grant migration, Android wire change, dependency or physical trial is implied by this gate. Continue safe compatible slices; seek intervention only for actual architectural/incompatible/dependency/migration/hardware decisions.
