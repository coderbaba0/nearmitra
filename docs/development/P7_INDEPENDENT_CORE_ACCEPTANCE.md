# P7 — Independent Windows Headless Resource Core acceptance

## Current repository navigation - completed migration accepted

14 December 2026. Scoped P7 closure remains accepted on its original source/test
epoch below. The subsequent repository migration, README-only future reservations
and existing local validation are now accepted; the final LOCAL migration
checkpoint is authorized. See [migration acceptance](REPOSITORY_MIGRATION_ACCEPTANCE.md),
[checkpoint scope](REPOSITORY_MIGRATION_CHECKPOINT.md) and
[current development status](DEVELOPMENT_STATUS.md). Preserve1832088/history; no push.
After that checkpoint, read-only P8 preparation/planning is authorized, with UI
implementation still awaiting plan approval. Original P7 evidence/paths/hashes,
historical failures and integration deferrals below remain unchanged. Earlier
PLAN ONLY/source-moves-not-started next steps describe their historical date.

## Current maintainer decision — scoped P7 closure approved

14 December 2026. The maintainer explicitly states: **"I approve the scoped P7 final closure."**
P7 is **SCOPED COMPLETE — Independent Windows Headless Resource Core Readiness**,
on the accepted source/test epoch in [the final report](P7_INDEPENDENT_CORE_ACCEPTANCE.md).
This supersedes the earlier correction hold and pending-closure status below;
all historical PASS/FAIL/DEFERRED results and integration requirements are preserved.
It does not certify hardware, browser, Android, WAN, deployed or release readiness.

The next authorized step is repository audit and a reviewable migration proposal,
following the complete [GitHub management document](../governance/NearMitra_GitHub_Management.md).
See [the repository audit and migration plan](../REPOSITORY_RESTRUCTURING_PLAN.md).
**PLAN ONLY: no file moves, branch/commit/push, P8, public SDK or release work.**
The maintainer must approve the restructuring plan first; migration and its validation
must finish before a separate P8 decision. No runtime test/build was rerun for this
documentation update. All closure-pending statements below are historical snapshots.

## Historical decision — correction hold superseded by explicit closure approval

14 December 2026. The maintainer selected **Keep P7 open for corrections**.
Status: **OPEN — CORRECTIONS REQUESTED; closure is not approved.** The scope
remains Independent Windows Headless Resource Core Readiness. Specific correction
items have not yet been supplied; a concise clarification request is pending.
Do not invent a correction list or infer approval from the earlier technical
assessment. Preserve all source, checkpoints and executed PASS/FAIL/DEFERRED evidence.
The engineering assessment below remains subject to the requested corrections.
No P8, public SDKs, GitHub restructuring or release preparation may start.
This decision changes documentation status only; no test or build was rerun.


14 December 2026. **ACCEPTED — SCOPED P7 COMPLETE by explicit maintainer approval.**
The engineering evidence below is unchanged. Repository audit/planning is now
authorized; source moves, commits/pushes, P8/public SDKs and release work have not started.

## 1. Accepted scope and authority

The maintainer explicitly revised P7 to Independent Windows Headless Resource
Core Readiness and approved the existing Go1.26.12 for controlled application
builds/validation. Minimum Go remains1.25.0; global/default Go is unchanged.
[Execution-plan revision](../governance/NearMitra_Autonomous_Execution_Plan_v1.md) governs this
scope. Earlier full-scope refusals/evaluation-only restrictions remain historical,
superseded only by the new explicit instruction. No failed/deferred check is PASS.

Supported: per-user Windows amd64 ResourceHost, its existing resource/extension
policy/local authority/HTTP/IPC/storage/lifecycle owners, canonical CLI and four
existing MCP tools. Pinned/scoped adapter operations remain supported. Windows
service/session0, universal hardware, arbitrary plugins and release readiness are
not claimed. Existing desktop/Android features remain preserved integration code.

## 2. Completed requirements

| Requirement | Verified disposition |
| --- | --- |
| Controlled Go1.26.12 provenance/security | PASS retained official archive/current metadata, all 15,067 tool files / 311,785,868 logical bytes, actual version/hash; no install/global change; current scoped scans below |
| Full current regression/race/minimum compatibility | PASS on one final source epoch; exact commands/results below |
| UI-independent Core composition and entry | PASS new `cmd/nearmitra-core` builds only existing ResourceHost owners; canonical CLI/parsers shared with desktop facades |
| Excluded integration isolation | PASS selected dependency graph and 107 excluded desktop paths / 116 method cases, each absent/command/browser credentials; no provider/store mutation |
| Core native storage | PASS H: native/DPAPI/recovery/disk-failure tests; actual first-use preference-parent bug fixed without fallback or quota changes |
| MCP local SDK patch | PASS exact base+patch source review, accounting/worker/write ownership/cancel/EOF/overflow/old protocols, current normal/race/fuzz and actual child |
| Maximum fragmented input | PASS selectedGo1.26.12 exact16MiB/4KiB normal/race with decoder retirement; originalGo1.27.5FAIL preserved |
| Shared authoritative runtime | PASS actual independent Core + canonical/desktop CLI + four MCP schemas / SDK 1.0 client + pinned simulated adapter, saved reads add zero source calls |
| Dependency/security/notices | PASS scoped source/binary scans and exact mapped SDK analysis; attribution/whole-process/legal/deployed limits remain explicit |

New source is limited to a composition boundary and compatible shared extraction,
exhaustive route/entry tests, and the three-line native preference-parent repair.
One Manager/Workspace/Authority/Fence is retained; no duplicate daemon, registry,
grant store, protocol, dependency or unrelated feature was added. Existing desktop
`main.go` and old schema/full-wire goldens are unchanged.

The independent review caught and corrected joined cancellation+cleanup failure
being treated as clean exit. Only pure context.Canceled is clean; joined failure
returns exit1/static diagnostics. RED and original unexecuted preparation epoch
are preserved. Store first-use RED6 and subsequent H: GREEN are also retained.

## 3. Dependency graph and architecture independence

| Target | Selected packages, including stdlib | Project packages | Excluded integration |
| --- | ---: | ---: | --- |
| internal/resourcehost | 216 | 18 | UI/transfer-ZIP/WAN/discovery/AI/native capture/legacy control absent |
| cmd/nearmitra-core | 220 | 21 | Same exclusions, including private Firebase initialization and archive/zip |
| internal/runtimeclient | 206 | 9 | No desktop or integration owner |
| cmd/nearmitra-mcp | 245 | 11 | UI/WAN/transfer/ZIP/discovery owners absent; explicit metadata exception below |

Core closure uses existing go-winio v0.6.2 and x/sys v0.44.0 platform bindings; no graphical
assets/HTTPServer/AppLauncher/TransferServer/WAN initialization are selected.
The existing combined desktop executable still links desktop/WAN/transfer code
and is a compatibility target, not the independently validated Core entry.

```mermaid
flowchart LR
  CLI[Core CLI and existing desktop CLI] --> Auth[Same-user bootstrap and local authority]
  Auth --> API[Existing runtime command and local API]
  Entry[Independent Core entry] --> Host[ResourceHost]
  API --> Host
  Host --> Workspace[One Workspace]
  Host --> Extensions[One Extension Manager and scoped grants]
  Host --> Life[Existing listener and lifecycle owners]
  MCP[MCP saved tools] --> IPC[Protected same-user snapshot IPC]
  IPC --> Workspace
  Extensions --> Adapter[Explicit pinned adapter operation]
```

Three MCP saved tools consume the same runtime's protected IPC. The existing
`list_windows_capabilities` contract explicitly permits read-only local audio/
Ollama metadata probes; it is not another mutable resource authority or capture/
inference grant. That metadata adapter code remains in the MCP graph. No model
or GUI is required for headless saved reads. Legacy resource DTO/policy types may
remain compiled domain code; headless ports provide no legacy peers/providers,
and excluded desktop/remote routes cannot dispatch.

## 4. Current test evidence

Final source epoch: `Independent-Windows-Headless-Core-Go12612-shared-entry-storage-and-exact-cleanup-classification`; HEAD `0342bbd24291164388ba23c98fe4586cc5460bb0`;
971 frozen inputs / all 234 SDK files; SHA256 `316b85a9e5036e5a5be8c18cf9bdf53d02d725d9c320e56736c6c73721e8b45d`.

| Check | Actual result | Wall time |
| --- | --- | --- |
| Full current Go1.26.12 | 37 packages / 1,565 top-level PASS | 149.554s |
| Full current Windows race | 37 packages / 1,565 top-level PASS | 372.585s |
| Exact minimum Go1.25.0 compatibility | 37 packages / 1,565 top-level PASS | 156.399s |
| Actual MCP child with inherited race | 1 package / 2 top-level PASS | 11.244s |
| SDK mcp + jsonrpc2 normal | 2 packages / 451 top-level PASS | 31.702s |
| SDK mcp + jsonrpc2 race | 2 packages / 451 top-level PASS | 47.949s |
| Bounded10s framing fuzz /2workers | 1 package / 1 top-level PASS | 11.430s |
| Strict checkptr=2 Core/native-metadata packages | 5 packages / 119 top-level PASS | 49.519s |
| Full go vet | PASS; zero warnings | 20.870s |
| Offline module archive verification | PASS; cached modules verified | 19.473s |
| Full JavaScript,54files | 632PASS/0FAIL/0skip | 4.333s |

Full application normal/race/minimum runs include excluded integration source
regressions for preservation. 7 no-test package records and
10 opt-in physical/interactive skips are retained separately; they are
not hardware PASS. No Flutter/Android/browser/device tests were newly executed.
Full current race and instrumented actual MCP child are separate executed gates.

Initial fuzz invocation FAILED before test execution because Go requires the
fuzz target in the main module. The failed receipt remains at
`sdk-fuzz-main-module-restriction`. The successful command runs the unchanged
actual SDK directory with an evidence-only alternate manifest, proves exact
app-selected dependency/test-source equality and leaves app/SDK manifests/cache
selection unchanged. It does not relabel the rejected command PASS or loosen the
target's10s/two-worker/16finite-frame bounds.

Commands are recorded verbatim with argv/environment/exit/duration in each
`build/p7-independent-core-readiness/<stage>/result.json` and raw outputs.
Full normal/minimum use `go test -json -p 1 -count=1 -timeout=120s ./...`;
full race uses `go test -race -json -p 1 -parallel=1 -count=1 -timeout=10m ./...`.
Race uses the pinned CC, CGO_ENABLED=1 and GORACE=halt_on_error=1 exitcode=66; app builds use CGO_ENABLED=0.
Process-only GOENV=off, GOTOOLCHAIN=local, GOWORK=off, GOPROXY=off, GOSUMDB=off and GOFLAGS=-mod=readonly,
GOMAXPROCS=4, synthetic profiles/C: temporary roots and explicit hardware opt-outs.
No pointer/race suppression, test skip to mask failure or auto dependency fetch.

### Maximum16MiB input and4KiB fragmentation

| Same finite SDK IO workload | Normal result | Race result | Actual decoder retired normal/race |
| --- | --- | --- | --- |
| exact_natural | 0.383492s / message | 1.917685s / message | Yes / Yes |
| over_natural | 0.082528s / frame_limit | 1.132373s / frame_limit | Yes / Yes |
| exact_4096 | 0.213255s / message | 1.954823s / message | Yes / Yes |
| over_4096 | 0.095093s / frame_limit | 0.787592s / frame_limit | Yes / Yes |

Exact fragmented race returns PING before the original30s limit; oversized input
is rejected at the frame cap. Labelled goroutine/stack and actual Read/Close
evidence establish retirement, not merely caller timeout. Profiling/GC/harness
costs are included. Exact fragmented race allocated 103,558,152
bytes over the measured operation (cumulative allocation, not peak/live RAM).
Allocation deltas are not peak RAM or installed capacity.
OriginalGo1.27.5raceFAIL remains FAIL for that historical configuration; selecting
the explicitly approved, independently verified configuration is not a waiver.
Prior cardinality/QPC measurements, idle soak/restarts and1000served-lifecycle
fixtures are retained with their original scope; current full suites also execute
the1000sequential served-host fixture. No concurrency/throughput SLA is invented.

## 5. MCP patch and dependency security

Pinned official SDK v1.9.1 base: 229 files, 226 unchanged, 3 modified base files and 5 local additions;
234 current files. Full licenses/module pins are retained. Review traces entire
batch reservation, full backing/unknown fields, count/bytes, worker/response-write
retirement, synchronous standalone cancellation, charged batch cancellation,
EOF/overflow cancellation, unread stdout and uncooperative worker ownership.

Verified limits are16 MiB per frame, 16 outstanding messages and 32 MiB retained input.
An overload closes the carrier/static stderr reason, without an unbounded error
queue. A cancelled worker's lease is not released until actual completion.
These bounds are not a 32 MiB process RAM cap: frame-bounded decoder/read-ahead/
legacy-batch scratch, output, caller-owned decoded results and GC are separate.
No forced native completion or hard CPU/latency guarantee is claimed.

Actual current source plus independent Core/desktop/MCP binary scans each have
0 finding IDs/errors in the recorded official database/configuration. The local
SDK appears unversioned/(devel) to actual scanners. Exact BASE1.9.1+current patch
analysis separately proves259 actual/snapshot packages, 101 selected public app files
and 52 SDK files across 10 SDK packages, zero source/import gaps,0 finding IDs/errors and204raw
OSV metadata records. Private Firebase is excluded from these supported targets
and never read/copied/hashed. No production version metadata was forged.

All 23 notice texts are inventoried;10 Go/vendor texts moved to the verified1.26.12
origin with byte-identical contents. Source module/dependency/minimum pins remain
unchanged. Public anchors: [official Go metadata](https://go.dev/dl/?mode=json&include=all),
[Go support policy](https://go.dev/doc/devel/release),
[govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck),
[local patch](../../third_party/mcp-go-sdk/NEARMITRA_PATCH.md),
[notices](../../THIRD_PARTY_NOTICES.md). Scanner coverage is evidence, not global/legal/
native/OEM/deployed or unknown-bug clearance. Release distribution review is held.

## 6. H: filesystem investigation and storage boundary

Actual Core guarded native/DPAPI repository tests on H: PASS132top/294nested
normal executions,44top/98nested race; no skip/warning. New native composition
tests exposed preference storage opening a permanent lock before its parent
existed. Same0700parent preparation now precedes the bounded preference factory;
failure returns the existing guarded fail-closed store with no CWD/legacy fallback.
Corrupt/oversize/pending/read-only/missing-profile and restart/cache tests pass.
H: final new-package normal x3 PASS12top/18nested; racePASS4top/6nested.

Historical TransferServer `.folder-*`→PhoneFolder os.Rename AccessDenied is not
proved fixed:20exact repeats pass now; held-child controls reproduce WinError5,
but the historical owner/cause is unknown. Actual Core stores use guarded
ordinary-file MoveFileEx/ReplaceFileW; TransferServer/archive/zip and directory
publication are excluded from supported Core. Move this unresolved incident to
desktop transfer integration; C: success is not H: clearance. No AV/ACL/retry
workaround, real-user file operation or power-loss/deployed guarantee was applied.

Failed adapter-grant removal returns an error, denies immediately in current RAM
and can retain the old valid disk grant after a known failed save/restart. CLI
reports failed409, not revoked_local. This is explicit failed persistence, never
durable revoke success. Successful persistence, generation fences and stale-result
denial remain tested. No broader identity migration or new grant policy is inferred.

## 7. Actual built/runtime evidence

Go1.26.12 rebuilt only the two existing persistent output paths:

- Desktop `78e5dff94e18ba4191e5a674b295a4afc4cc96f9cfcc9fafe853a4558da627c9`.
- MCP `6069d0ac3e60906157749f022a234f0c6527625d1943d48a997ac6e5a5772ae4`.

An independently compiled `cmd/nearmitra-core` executable was created only in an
owned C: test directory, scanned and exercised, then exact hash/owner checked and
removed without recursive deletion. SHA256 `44a5fafbad2b43757581cf34ecd55b9fc18179795f465b4e11ec22c73520a0f8`.
There is no new persistent application EXE, installer or deployed target.

Actual same-PC fixture: independent Core + alternating canonical/desktop CLI,
four exact MCP schemas and original SDK1.0 client;12two-client cached commands,
6new+1old saved reads add0adapter requests;2explicit SIMULATED22.5degC reads.
Same-profile restart gives fresh selection/no restored live observation/autoread;
revoke denies old selection before source call. Rootexit0/portsfree/closed-runtime
unavailable/clean MCP EOF/all owned children closed. Poison synthetic legacy/WAN/
schedule settings remain untouched. Desktop GUI/physical/model resources absent.

Four idle samples over30s: working set 14,782,464–14,802,944 bytes;
private 50,483,200–50,515,968 bytes; handles 160–161; threads
8–9; CPU samples 0.046875–0.046875 seconds. One loopback TCP
listener, zeroUDP/GUI. These are bounded samples, not peaks/leak/hardware proof.

## 8. Explicitly deferred integration requirements

| Integration milestone | Status and preserved requirement | Why it does not block this Core |
| --- | --- | --- |
| Android secure identity/protocol | DEFERRED/NOT RUN; DEV041/044 hold, dependency/JVM/D8/KeyStore/OEM and Windows↔Android trials remain | No Android or legacy control provider in supported Core; no dependency/download/key change |
| Legacy identity/permissions | DEFERRED; issuer/SPKI migration/fresh consent and actual-data cutover require separate decisions | No legacy peer provider/privileged route/import; supported adapter grants retain existing pinned authority |
| Nearby/WAN integration | DEFERRED; same-connection operation binding, durable issuer/key revoke and fresh-poll/restart re-import/backend validation remain | WAN/discovery/transfer/private initializer absent from independent target; no WAN resource export |
| Desktop ZIP aggregate policy | DEFERRED after isolation proof; proposed quotas/ledger/metadata preflight/restart reconciliation not implemented | archive/zip/TransferServer absent; all excluded desktop endpoints denied; no archive data plane/storage in Core |
| Historical H: folder publication | UNRESOLVED integration incident, not PASS | Failing transfer directory publication is outside Core; actual H: Core store paths tested |
| Hardware/two-machine/synchronization | DEFERRED/NOT RUN; selected devices/interfaces/consent/reference measurements required | Unhosted providers return unavailable/unknown; no substitute/implicit activation |
| Browser and deployed builds | DEFERRED/NOT RUN; missing sandboxPolicy browser connection and disposable installed targets remain | Core build/runtime/consent fail-closed independent of graphical browser; no release certification |

Deferral preserves requirements for separate integration milestones; it does not
erase risks, waive a failed supported-Core check or promise those integrations.
Existing [future proposals](P7_PENDING_APPROVALS.md) remain explicit; none is
implicitly implemented/approved by this scoped acceptance.

## 9. Remaining Core-specific blockers and final verdict

**No remaining demonstrated Core-specific technical blocker in the supported
source/synthetic Windows scope after the executed gates and independent reviews.**
Final administrative gate: **maintainer approval GRANTED on 14 December 2026**
for this consolidated report and scoped P7 closure. P7 is SCOPED COMPLETE.
Deferred integrations and historical failed executions keep their actual status.
The new repository audit/migration-plan review gate precedes restructuring; migration
and validation precede a separate P8 decision. No public SDK or release work is authorized.

## 10. Preservation, evidence and rollback

Evidence root `build/p7-independent-core-readiness`: baseline/authority/beforecopies,
971-input freeze, provenance, normal/race/minimum/SDK/fragment/checkptr/vet/module/
JS/raw outputs, H: controls/RED/GREEN, final graph, mapped source scan, actual
build/scans/live/cleanup, independent reviews and ownership/scoped patch.
HEAD/index are unchanged; no commit/push/reset/stash. All inherited features,
tests, schema goldens, user/maintainer inputs and old failed checkpoints remain.

Rollback only ownership.json hash-matched owned beforecopies/new files or selected
slice.patch hunks after later edits. Restore shared extraction/facades together;
do not roll back cumulative P6/P7/user work. No user store migration occurred.
Existing fixed outputs may be rebuilt at the same paths with the selected compiler;
no rollback binary copies/installers are retained. Final report acceptance alone
does not authorize a release, physical activation or deferred policy cutover.
