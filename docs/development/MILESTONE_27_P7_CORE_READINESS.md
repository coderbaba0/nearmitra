# P7 - Core readiness gate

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


## Accepted scoped technical report — final closure approved

14 December2026. The explicitly revised Independent Windows Headless Resource
Core scope has completed its current source/regression/race/minimum/storage/SDK/
performance/security/graph/build/live gates. See the consolidated final report:
[P7_INDEPENDENT_CORE_ACCEPTANCE.md](P7_INDEPENDENT_CORE_ACCEPTANCE.md).
No demonstrated remaining Core-specific technical blocker. The maintainer
has approved this scoped final closure; P7 is SCOPED COMPLETE as recorded above.

Go1.26.12 controlled builds explicitly approved; minimum1.25/global Go preserved.
Independent cmd/nearmitra-core compiles UI/WAN/privateFirebase/transfer-ZIP out;
combined desktop remains a compatibility target. Same canonical CLI/parsers and
ResourceHost owners, no competing authority. Actual native first-use parent bug
and exact joined-cleanup classification fixed with retained RED/GREEN evidence.

Android/legacy identity migration/WAN/physical/browser/deployed are DEFERRED,
not PASS. Desktop ZIP aggregate policy and historical H: transfer publication are
integration work after verified Core isolation; actual Core H: stores passed.
OriginalGo1.27.5fragmentFAIL stays historical, selectedGo1.26.12 current stress PASS.
Exact SDK mapping/actual source/binary scans and stated attribution/memory limits
remain in the report. No P8/public SDK/GitHub restructure/release preparation.
All prior checkpoints/failures below remain preserved historical evidence.

## Current execution - 14 December: two archive fixes and public corpus PASS

P7 original full scope remains OPEN; all prior risk/failed-test/validation exception
proposals remain REJECTED. No P8/publicSDK/release preparation or new commit/push.
The seven remaining workstreams now have a concrete approval/resource board:
[P7_PENDING_APPROVALS.md](P7_PENDING_APPROVALS.md). No unexecuted work is PASS.

Safe implementation completed under existing policies:

1. outgoingControl.finishData faults on archiveCleanupError inside its existing
   before-release callback, after original caller/root/ACK classification and
   before capacity decrement. Live callers remain non-cancelled, confirmed ACKs
   retain their evidence, completion is suppressed and actual retained tiny ZIP
   prevents further admission/same-owner restart. Repeated shutdown closes once. RED4 leaves
   are preserved. No new quota/wire/grant/store or retry policy.
2. writeFolderArchiveOwnedContext rejects observed symlink/nonregular FileInfo
   before relative-header construction/source open. Actual temporary Windows file
   symlink RED copied PUBLIC fixture bytes outside the selected folder into a local
   ZIP; directory symlink RED published a header. Both REDs retained; GREEN rejects
   both with no entries/target bytes and closes output once. Regular folder/name/
   ordering/content compatibility remains. No private files/network in fixtures.
   TOCTOU replacement, ancestors/junction/reparse, metadata preflight/global ledger
   remain OPEN; this narrow guard is not a filesystem sandbox claim.
3. Added shared strict-v1 public JCA DER corpus: four same-SPKI certificates,
   eight actual validator/pin callback cases, positive replacement pin and wrong/
   expired/future/profile negatives at recorded historical test time. SHA-pinned
   public bytes/provenance persist without Java/BC/Android/private-key execution.
   Seven test/assets,1,560DERbytes; no production clock/identity policy change.

Existing source changes: internal/transfer/outgoing_data.go/test and
archive_context.go/test. New internal/nearbycontrol/jca_certificate_corpus_test.go
plus testdata/jca-strict-v1 fourDER/README/manifest. No Android source, production
dependency/minimum, SDK/schema, JS/native media or user-data migration changed.

| Current Go1.27.5 acceptance | Actual result |
| --- | --- |
| Focused five groups,3repeats normal/race | PASS15top+48leaf each,0skips/0racewarnings;6.225s/14.446s |
| Whole transfer+nearbycontrol | PASS2packages/146top onC:,11.446s |
| Exact minimum Go1.25.0, same2packages | PASS146top15.443s; compatibility only, not production selection |
| Whole affected transfer/Nearby/UI/main race | PASS4packages/522top137.958s,0racewarnings |
| Whole current Go module | PASS35test packages/1554top152.587s |
| Full vet | PASS0warnings22.257s |
| Independent source/evidence review | PASS964frozeninputs/all234SDK; actual RED/GREEN/ownership checked |
| Current source+desktop advisory scans | PASS0IDs/errors in configured scope; local SDK version gap retained |
| Current fixed-output CLI/fourMCP/originalSDK1.0/restart/revoke/EOF | PASS;7saved reads add0source requests,2explicit SIMULATED reads, exit0/allowned children closed |

Initial whole-package H: run FAIL is retained: existing
TestReceiveContextHealthyPreservesLegacyValues/PhoneFolder publication rename
returned AccessDenied. Initial new harness used evidence-local H: TEMP instead
of the previously established C: topology. Fresh packages-c/subsequent checks use
exact owned C: temp roots with marker-only nonrecursive cleanup. No source/test
assertion, AV/ACL or production retry changed. C: PASS does not erase H: cause/
deployed-storage uncertainty or accept a risk exception.

Only existing build/current/NearMitra.exe was rebuilt with APPROVED Go1.27.5,
SHA256 `d74170e66c7b69c41934ca0250dde78d66be6bb11dc485ba2127883167bf46a3`. MCP remains `aedc2197abb2691a72be86b2be441d66744861cb0e6c492728e7dc75153bed38`.
MCP compiled graph/source+embed/module-pin parity proves its accepted B1 inputs
unchanged and excludes transfer; no redundant rebuild/new EXE path. Current live
evidence/idle measurements remain bounded same-PC observations, not peak/leak/
native/LAN/deployed certification. Existing installed app was not stopped.

Fresh R24 review: exact BASE1.9.1+current NearMitra patch snapshot12,194,140bytes,
under128MiB,730public app inputs/all234SDKfiles,229base/3changedbase/5additions.
Loader verifies52unique compiledSDKfiles/10SDKpackages/272package closure.
Go1.26.12 EVALUATION-only govulncheck1.11.0:0finding IDs/records/errors;
204raw OSV metadata, DB2026-12-11T21:51:05Z, exact1.9.1base SDK SBOM. No SDK/
cache/production version metadata fabricated. Actual317public selected app files
and52SDKfiles match, no package-import differences. Ignored owner-only Firebase
Go source is excluded and its values never read/copied/hashed; source/callergraph
gap remains. Source fixture is not unmodified official/binary/global/native/legal/
deployed clearance. Current actual source/binary scans retain localSDK version
absence/(devel) gap; the mapped exact-patch review is separate qualified evidence.

Compiler blocker: automatic approval review rejected selecting Go1.26.12 and
overwriting both EXEs because earlier permission was evaluation only. Action NOT
EXECUTED, no alternate/indirect retry; the broad completion request was not accepted
as that specific approval. Ten same-byte proposed runtime notice filenames/index
were restored exactly to current1.27.5. The new graph/notice proposal remains
evaluation/history, not production evidence. Explicit compiler question pending;
original1.27.5maximum-fragment race FAIL stays OPEN. Safe1.27.5 integration above
is a different already-approved action, not a candidate-selection workaround.

Browser gate: actual assets/adapter/mock8-case fixture prepared52,820bytes,
syntax checks only. Required browser connection fails before any JavaScript with
missing sandboxPolicy. No browser/server/native media executed and no alternate
automation fallback; tests remain NOT RUN. Chrome/Edge/ADB/emulator path presence
is not selected hardware, a working runner or validation.

Remaining permission/resource decisions are explicit in the board: identity/
permission/WAN schema+legacy auto-grant cutover, exact ZIP metadata/concurrency/
transient-volume policy, narrow Android DEV-041/044 lift with pinnedBC1.87
9.082MiB artifacts/137.083MiBinspection ceiling and isolated strict-v1/D8 tests,
then selected Android/second-peer/media/scale/transports/sync/deployed/backend
validation. Only public metadata/HEAD/checksums inspected for BC;0JARbody downloads.
No actual migration, backend changes, physical activation or P7 deferral inferred.

Evidence/rollback: build/p7-seven-workstreams baseline+safe-before, sixRED leaves,
964-input source freeze, normal/race/minimum/full/vet results, H:failure/C:corrected
topology, current-runtime graph/build/scans/live, SDK analysis/independent review,
browser blocker/fixture, Android metadata and exact proposals. Hash-check owned
files before restoring only matching beforecopies/new paths or selected later
slice.patch hunks. Preserve prior B1/context/native/P6/user/maintainer changes.
No reset/stash/global compiler/dependency/user-data/commit/push/deploy action.

## Historical B1 checkpoint - 14 December 2026: R23-B1 PASS; P7 original scope OPEN

The limited-source exit and every risk/failed-test exception remain REJECTED.
P8, public SDK development and release preparation remain prohibited. The GitHub
checkpoint0342bbd is preserved; current work is uncommitted with index empty.
My AI request-context source, affected normal/race and fixed-output acceptance
PASS after the maintainer freed fixture ports; no installed app was stopped.

### R23-B1 singleton legacy cancellation batch - scoped acceptance PASS

Manual review found a P2 mismatch with the approved/documented whole-batch quota:
len(msgs)==1 incorrectly exempted a one-element cancellation array. No unbounded
queue/memory escape or practical DoS was established. Forward the EXISTING parsed
batch bool into private admitFrame; only !batch standalone cancellation uses the
synchronous zero-charge control path. Two production SDK files changed plus one
regression test. Same16ordinary messages/32MiB retained/16MiB frame, parser,
shared backing retirement, public API, three protocols, schemas and permissions.

Both batching versions2024-11-05/2025-03-26 have six new cases: standalone at
capacity, singleton under budget, singleton count/byte overflow, multi/mixed
batches. RED4expected failures/8positive leaves retained; normal and race each
three repeats PASS36leaves with0race warnings. Uncooperative work retains budget
and prevents Wait until actual release; rejected batches never preempt/dispatch.
Independent final review and frozen957inputs/all234SDKfiles PASS.

| Current-source executed gate | Result |
| --- | --- |
| Go1.27.5 full application normal | PASS35test packages/1550top-level executions,136.563s |
| Go1.27.5 relevant race / actual MCP child race | PASS3packages36.093s / two mandatory child cases12.236s; inherited-race child build |
| Go1.26.12 full application normal / full race | PASS35/1550each,149.988s /364.516s;0race warnings |
| Go1.26.12 actual MCP child race | PASS2mandatory cases11.434s; inherited-race child build |
| Full SDK mcp+jsonrpc2 on1.27.5 normal/race | PASS451top-level executions each,41.719s/48.340s |
| Full SDK mcp+jsonrpc2 on1.26.12 normal/race | PASS451each,45.115s/61.766s |
| Full vet on1.27.5 /1.26.12 | PASS0warnings20.452s /23.868s |
| Actual desktop+MCP source scans, both compilers | PASS0IDs/errors in configured scope;200raw advisory metadata records each |
| Bounded existing SDK framing fuzz | PASS10s/two workers; exact app-selected compiled test-closure versions; actual source/manifests unchanged |
| Current fixed Go1.27.5 desktop+MCP scans / live compatibility | PASS0IDs in limited scan scope / CLI,fourMCP,oldSDK1.0,restart,revoke,shutdown,closed,EOF,owned cleanup |

The full application receipts list6no-test packages and10opt-in tests, not16
hardware passes. SDK lists7platform skips (Windows file-resource TODOs/POSIX
interrupt fixtures); NearMitra's actual Windows child/EOF tests are separate.
Primary's relevant3race+SDK2race+earlier affectedUI/AI race are not one new full35
primary race execution. Prior full minimum-Go/JS632/native/soak results remain
dated evidence; no later JS/native source changes and no redundant rerun claimed.

Fuzz first invocation exit1 before any tests: Go disallows -fuzz outside the main
module. First alternate-module retry also stopped before fuzz: promoting unused
app graph leaves required offline-unavailable cloud metadata. Both raw failures
and owned temporary artifacts are retained. Fresh retry derives the actual SDK
mcp compiled TEST closure from the app, pins only those already-selected versions
in an evidence-only alternate mod/sum, verifies version/compiled-file parity,
then runs the unchanged bounded FuzzIOConnFrameCap. No download/production
manifest/cache metadata change, corpus deletion or source-freeze rebase.

Both EXISTING current outputs rebuilt with APPROVED Go1.27.5 only:
desktop `f1a9a2e33e98b72c61b5d0358b11563f1ed47e0518e603bac107d4f14f441da6`; MCP `aedc2197abb2691a72be86b2be441d66744861cb0e6c492728e7dc75153bed38`.
Zero new persistent application EXE paths. Exact build info embeds1.27.5/localSDK.
Actual current CLI/four tools/oldSDK1.0 fixture:12two-client commands,6new+1old
saved MCP reads add0adapter requests;2explicit SIMULATED22.5degC reads. Restart
creates fresh selection/no restored observation/autoread; revoke denies old
selection, root exits0, closed runtime unavailable, MCP EOF/all owned children
closed. Four30s idle samples: working set16,728,064-16,748,544bytes, private
51,150,848-51,183,616, handles197-198, threads8-9, unchanged sampledCPU0.09375s;
one loopback TCP/noUDP/noGUI. Bounded observations, not peaks/leak/capacity proof.

### Go1.26.12 isolated evaluation - PASS, production selection NOT APPROVED

Maintainer explicitly approved setup/tests. Official ZIP75,203,661bytes, SHA256
9c7ccefaccc9865cc5493fb02f6eddc053d45acbc6e86f30ab6c400613d7fcf4;
15,066canonical safe file entries expand to236,582,207bytes. Archive+tools total
311,785,868logical bytes (297.342MiB), below approved583.72MiB ceiling; cache
growth separate. Exact official BSD license retained/verified, not legal release
clearance. Absolute go.exe in build/p7-tools/go1.26.12/go/bin has SHA256
a8fad7a4f4d426b19d6b2e6def4f2b244f1829aabfc68c80ea315e59f6210665.

Original setup harness false failure is retained. Its GOENV assertion expected
literal off, while official Go cfg.EnvFile returns empty path for input off.
Separate postflight checks local official source/original process receipts and
rehashes all15,067retained archive/tool files before truthful setup PASS. No
download/extraction repeated and no failed record overwritten. Global installed
Go1.27.0/PATH, production1.27.5, language minimum1.25 and dependencies unchanged.

Initial pre-B1 comparison5stdlib/4SDKcases normal/race PASS. Fresh POST-B1 SDK:

| Same configured SDK input | Normal seconds | Race seconds | Actual result |
| --- | --- | --- | --- |
| Exact16MiB natural Reader |0.223389|2.361940| message/PING |
| Over16MiB natural Reader |0.087835|1.256502| frame_limit |
| Exact16MiB/4096-byte fragments |0.297356|1.974596| message/PING |
| Over16MiB/4096-byte fragments |0.066456|1.181852| frame_limit |

All read16,777,216bytes; oversize payload is16,777,217bytes. Existing30s caller
bound,100s Go test/120s child/180s outer watchdogs unchanged, no experiment/debug
override. Initial gate0bytes, decoder present then actually retired, reader/writer
Close1/activeReads0. Harness/GC/profiling costs included; no sole-cause, throughput,
hard RAM/CPU or native-stop claim. Go1.27.5 historical30sFAIL remains OPEN; faster
candidate evidence is not a waiver or silently selected production toolchain.

Both actual source scans/current1.27.5 binary scans have0IDs in their recorded
database/configuration, but SDK local replacement has no source version and
binary version(devel). Prior BASE1.9.1+patch analysis predates B1 and is historical;
its hash set is not relabelled current. Manual B1 review/package/fuzz evidence
does not replace full SDK advisory identity/caller graph/native/legal/deployed
review. Sanitized fixture excludes ignored owner-only Firebase source; no private
values were inspected/copied. Original full-scope P7 remains open.

Evidence: build/p7-go126-evaluation setup/correction/probes/acceptance and
build/p7-sdk-cancel-batch-closure baseline/RED/GREEN/probes/fuzz/currentoutputs/live/
reviews/ownership. Scripts retain exact arguments, process-only offline readonly
app graph, isolated profiles, pinned compiler/GCC/scanner, telemetryoff, times,
exit codes, skips/findings and actual retirement. Hardware/model/cloud/Android/
Flutter/real settings not activated. HEAD/index/other starting paths preserved.

Selective rollback: verify ownership.json after hashes before restoring only
3SDKsource+4doc owned beforecopies; after later edits reverse only slice.patch
hunks. Context server is inherited/protected. No reset/stash/user-data migration,
automatic cleanup/commit/push. Stop using only isolated candidate commands; any
tool cleanup needs exact owner-root checks. Rebuild only the same fixed paths
from selected source/compiler; no extra rollback binary. Reverting B1 restores
the documented batch policy defect. Other P6/P7/maintainer work remains intact.

### Production compiler selection proposal - awaiting explicit decision

Choose the verified installed Go1.26.12 for NearMitra app development-build and
test commands, using its absolute path and process-only environment. Existing
installation/evaluation approval explicitly did not select it for production
builds. The complete current regression/race/fragment/SDK/vet/advisory evidence
above now makes this a concrete choice. Official [download metadata](https://go.dev/dl/?mode=json)
and [release policy](https://go.dev/doc/devel/release#policy), checked14December,
list this patched supported release; this is not an upstream sole-cause fix claim.

After approval rebuild only SAME current desktop/MCP paths with1.26.12, verify
embedded compiler/source hashes, scan actual binaries and repeat existing live
CLI/fourMCP/old-client/restart/revoke/EOF parity. Keep all1.27.5failures/history.
Read-only comparison confirms all10current runtime/vendor license and patent
texts are byte-identical in the candidate distribution. After selection refresh
the actual stdlib closure/compiler-origin notice index before recording a current
candidate build inventory; this adds no legal or release clearance.
No new download/globalPATH/defaultGo/minimum/dependency/parser/quota/SDK schema
or Android change. If parity fails, retain evidence and keep gate open; rollback
only process-local compiler commands/rebuild same paths with approved1.27.5.
Do not weaken the stress budget or call the old failure PASS. This decision
closes neither original-full-scope P7 nor identity/Android/Nearby/WAN/ZIP policy/
physical/browser/two-machine/deployed/remaining SDK review gates, and grants no
P8/public SDK/release authority.

## Consolidated original-full-scope pending-work plan - 14 December 2026

**P7 IN_PROGRESS under its original full scope. No remaining risk, failed test or
unexecuted validation is accepted as a deferred exception.** The maintainer
rejected the limited-source exit proposal; its historical text below remains
preserved. P8, public SDK development and release preparation stay prohibited.
This plan is an implementation/validation queue, not authorization for held
Android work, new dependencies/tools, permission migration, cloud changes or real
resource activation. Decisions required below are specific prerequisites; safe
independent work continues while they remain pending.

The completed host extraction, native ownership/ABI fixes, local ingress and
same-user authority, approved dependency/SDK admission changes, exact minimum-Go
compatibility and their passing checkpoints remain intact. The earlier complete
35-package normal/race/minimum, vet0 and JS632 results are dated evidence, not a
new passing claim for later source/test changes. My AI request-context propagation
is the current bounded implementation slice: its original RED evidence remains
preserved; the production call is implemented and focused normal/race/minimum
checks PASS. Full affected/build/live acceptance now PASS after maintainer port release; exact
evidence is in build/p7-http-context-completion and the current checkpoint above. That slice closes none of
the seven broader workstreams below.

| Workstream | Current unresolved gate | Safe independent work | Separate prerequisite |
| --- | --- | --- | --- |
| R23 maximum fragmented MCP input | Approved1.27.5 still has30sFAIL; evaluated1.26.12 passes same SDK workload/bounds/currentfull35race | Diagnostic/evaluation and B1 correction completed above; retain old failure and concrete selection proposal | Explicit production compiler selection, then same-output candidate scan/live parity; no waiver |
| R03/R04/R20 identity and permission migration | Legacy ID/IP/name claims and issuer/history attribution do not become authenticated grants | Generated-copy migration design and negative fixtures; one principal/grant owner and explicit cutover map | Approve durable schema/compatibility/cutover; approve actual user-data migration separately |
| Android secure identity and interoperability | Android secure profile/dependency integration remains HELD under DEV-041/044 | Shared public DER/protocol golden cases and JVM/OEM acceptance design; read-only source review | Explicitly lift the Android hold and approve exact dependency/profile/permissions; selected Android device/runner |
| Nearby and WAN trust boundaries | Authenticated metadata is not operation authorization; durable WAN revoke/re-import/auth rules are unverified | Bound-operation design, memory TLS/fake-backend failure/restart/stale-sync fixtures | Approve wire/grant/authority semantics; separate test-project/rules/backend access and real network trials |
| R15 desktop ZIP aggregate policy | zip.OpenReader precedes bounded metadata preflight; aggregate entry/concurrency/transient-disk policy is undecided | Measure generated worst-metadata/copy peaks and review one shared ledger design | Approve concrete input/concurrency/disk quotas before changing accepted transfers |
| Browser/hardware/two-machine/deployed validation | Positive physical and deployed evidence is NOT RUN for the remaining full-scope matrix | Generated-profile browser/mock-media checks and synthetic failure/crash fixtures | Selected devices/machines/OS roles, consent and bounded activation/data-retention/test-project scope |
| R24 complete dependency/local SDK security review | Local SDK replacement is version-unidentified to the scanner; zero recorded IDs is limited coverage | Exact base/patch/manual advisory review, controlled analysis snapshot, offline upstream/conformance/fuzz fixtures | Any additional tool/dependency installation requires approval; physical/OEM/backend findings follow their own gates |

### 1. R23: establish a compatible performance fix

Keep the approved production policies:16MiB per frame,16 outstanding ordinary
messages and32MiB conservatively charged retained input, close-on-overflow,
legacy batch/session hooks, cancellation/EOF and actual worker/write ownership.
The admission implementation and its passing tests do not resolve the separate
maximum-fragment race failure. Preserve the original30s stress deadline and raw
failure; do not reduce the cap, raise the deadline, patch verified tools, select
JSON experiments or replace parsing merely to obtain PASS.

The following diagnostic plan is now EXECUTED (dated results and candidate
selection proposal above); its invariants remain binding. It uses the already
installed absolute Go1.25.0 executable
and approved GCC in a fresh ignored evidence root. Preserve the five original
workloads,16MiB maximum input, first-read gate,30s caller wait, retirement checks
and100s/120s test/process watchdogs. The existing probe explicitly asserts1.27.5;
change only that guard in the diagnostic copy, record the one-line patch/both
hashes and label the workload guard-adapted. Inventory actual default experiments,
selected encoding/json files, compiler/runtime/buildcfg hashes and process-only
environment; select no new experiment/debug override. Faster1.25 execution would
be a configuration comparison, not proof of a sole cause or a secure production
recommendation. Production remains on approved1.27.5.

After diagnosis, prepare an exact supported patched-toolchain proposal or a
compatible framed-input design if evidence warrants it. A new tool installation
or changed SDK parsing/framing responsibility needs specific approval. Plain
bufio buffering does not prove coalescing; ReadFull/large Peek can wait after a
complete short request while its client waits for a response. Any framing design
must preserve complete requests without a trailing newline, multiline/whitespace,
partial input/EOF, malformed/noncanonical input, all three legacy protocols,
batches, cancellation and retained-backing accounting. Acceptance requires the
original maximum-fragment race case, exact/over bounds, unread stdout, cancellation
and all existing four-tool/full-wire/old-client fixtures plus affected/full checks.
Rollback only recorded owned source/options/tool selection; never alter original
failure evidence or treat a caller timeout as worker completion.

### 2. Legacy identity, permissions and issuer/history migration

Source anchors are internal/nearbycontrol/identity*.go and protocol.go, existing
pinned-adapter grants, and legacy ID/IP trust consumers. The strict opt-in channel
currently exposes windows.control.describe; it is not proof that old grants or
media/data channels are authenticated. A cryptographic key fingerprint must own
future authenticated principal/resource/action/session/generation bindings.

Prepare a generated-copy migration specification with one authoritative writer:
legacy records stay explicitly unverified, require fresh authenticated pairing
and scoped consent, and cannot auto-promote from ID/IP/name/address reuse. A
changed key receives no inherited access/history attribution. Define versioned
on-disk validation, ambiguous/corrupt-record refusal, cancellation, revoke/late
reply rejection, backups and reversible cutover. Restart restores no live lease,
session or observation. Identity corruption must not silently regenerate trust.

Approve durable schema/cutover/compatibility before implementing production
permission semantics; actual user-data migration needs its own reviewed copy and
rollback authorization. Acceptance covers spoof/replacement/IP reuse/downgrade,
old-grant denial, stale generation, concurrent revoke and restart, issuer-scoped
history/dedup and zero provider calls after denial. Synthetic success does not
certify a real migration. Rollback retains original copies and reverses only
owned schema/adapter hunks; never dual-write competing trust stores.

### 3. Android secure identity and protocol interoperability

DEV-041/044's Android/dependency hold remains in force. No Android source,
permission, profile or Gradle dependency change is authorized by this plan.
The cached BC1.79 opaque-key builder fixture proves limited mechanics only; the
historical1.87 candidate needs fresh exact-version/module/hash/license/transitive/
size/D8 evidence before any new dependency decision.

Prepare shared Go/public DER and protocol negative goldens without private keys:
strict-v1 P256 signing, exact KeyUsage/both EKUs, pin/profile/version/expiry/key
replacement failures and no plaintext/downgrade fallback. The proposed Android
integration keeps native Keystore keys nonexportable/opaque, signs through its
native provider, and does not replace the global TLS/provider stack or add bctls
or unrelated BLE permissions. Android-specific builder/profile choice remains a
proposal until explicitly approved.

After hold/dependency/profile approval, implement and test Keystore certificate
construction, X509ExtendedKeyManager/SSLContext selection and cross-platform
handshake/negotiation. Selected Android/OEM/API-level devices or approved runners
must establish actual opaque-key TLS use, APK/DEX packaging and Windows interop,
re-pair/revoke/restart and wrong-pin/profile rejection. Record exact versions and
binary hashes. No real key export or silent fallback. Rollback owned platform/
dependency/profile changes together while preserving original user identities.

### 4. Nearby operation binding and WAN durable trust

Nearby: specify one selected authenticated operation before extending the current
metadata-only channel. Bind the same proven principal, request, resource, action,
selection incarnation and revoke generation through admission to the actual
control/data/media session. A prior authenticated hello followed by an unbound
socket is insufficient. Preserve explicit target selection, one owner and WAN
chat/file-only policy. Legacy Android home_screen still checks trusted ID OR IP;
adding an optional secure endpoint alone cannot close that migration. New wire
operations and permission cutover require their concrete compatibility decision.
Use memory TLS/forged request/address reuse/disconnect/revoke/late-result fixtures
before separately authorized two-machine trials.

WAN: internal/wan/wan_sessions.go retains RAM-first removal and best-effort
backend deletes. Existing in-flight revision protections and guarded local-store
tests remain evidence; they do not certify durable backend revoke or restart
re-import. Specify authenticated backend issuer/authority, a durable local deny/
tombstone generation and reconciliation outcome before changing persistent trust.
Fake-backend503, partial delete, failed local persistence, stale sync, cross-issuer
and restart fixtures can be designed safely now. Required behavior is immediate
local denial, explicit unconfirmed backend outcome on failure, and no stale
re-import of a revoked generation; failed persistence must not imply durable
confirmation. Production schema/backend/rules changes and access to a real test
project need explicit approval. No live Firebase configuration or credentials are
used by this plan. Rollback is selective source/synthetic state restoration;
real backend/data reversal requires separately approved ownership and recovery.

### 5. Desktop ZIP aggregate security policy - proposal, NOT APPROVED

Keep existing decimal10GB file/compressed/expanded ceilings and traversal/symlink/
actual-write checks. Proposed conservative aggregate policy for review:10,000
entries counting directories/duplicates/empty entries;4MiB encoded central
directory;8 data operations across HTTP/TCP/outgoing with at most2 archive owners;
32GiB managed transient ledger attributed to actual volumes;1GiB free-space
headroom per affected volume. These numbers are NOT approved, measured capacity
or current production limits. A100,000-entry/32MiB metadata alternative requires
worst-name/extra/comment measurements. The existing short-name/zero-payload10k
probe's median2,808,720 allocated bytes is not worst-case heap or throughput.

After policy approval, implement one runtime-owned injected admission/reservation
ledger across all receive/send paths. Reserve HTTP before ParseMultipartForm;
unknown Content-Length requires conservative accounting. Preserve separate
control/chat availability. Regular TCP staging/publication may need two copies;
HTTP multipart can add a third, potentially on different volumes. Account archive
compressed/expanded copies explicitly; do not promise every10GB archive fits the
proposed32GiB aggregate budget. No automatic deletion of committed user files.

Before zip.NewReader/OpenReader, perform cancellable bounded preflight of actual
central-directory headers, variable metadata/ZIP64/ranges using the SAME open file
handle. EOCD advertised counts alone and len(reader.File) after opening are too
late to bound allocation. Preserve supported ZIP64/data-descriptor/SFX behavior;
no unapproved compression-ratio incompatibility. Retain reservations through
actual close/delete/publication; failed cleanup remains owned/faulted. Restart
recounts or quarantines owned staging, restores no live leases and does not
silently remove user data.

Acceptance includes advertised/actual count mismatch, ZIP64 and long metadata,
exact/over bounds, duplicates/empty entries, cancellation before decoder/extraction,
simultaneous HTTP/TCP/outgoing, unknown lengths, cross-volume accounting, disk-full,
failed cleanup and restart. Bounded denial does not trigger retries or fallback.
Rollback only policy/ledger/preflight owned hunks after reconciling actual owned
staging; never reset stores or release reservations while work/files still exist.

### 6. Browser, hardware, two-machine and deployed evidence

Safe independent tests may use generated profiles, a real local browser with
mock media/providers, and synthetic crash/failure fixtures. Apply the available
browser workflow before browser execution. Such tests establish browser behavior,
not camera/microphone/native-driver or physical communication. Existing source/
VM DOM tests, saved-state consumers and idle/lifecycle measurements remain scoped.

Create a finite fixture matrix before requesting activation: selected machines/
OS/OEM/device models, exact source/binary/toolchain hashes, route/transport role,
positive and denial cases, bounded duration/payload retention and observable stop/
revoke/reconnect/restart criteria. LAN and Android DirectP2P require separate
actual interface/group/route evidence. RFCOMM, BLE GATT, USB/serial, NFC/gateway,
scale, native audio/camera/media and grouped synchronization each need their
selected role/protocol and device; enumeration/OS pairing is not communication or
NearMitra consent. BLE permissions follow only the approved selected role.

Physical activation, Android build/install/profile trials, actual deployed builds,
backend test-project/rules access and destructive/power-loss trials require exact
maintainer approval/resources. Ordinary synthetic process-crash tests can proceed
without real user data; real power loss requires an approved disposable device/VM.
Record successful and failed stop acknowledgments without converting a timeout
into native completion. Hardware/browser/two-machine/deployed checks stay NOT RUN
until executed; older binaries or synthetic counts do not become current evidence.
Cleanup touches only verified test-owned profiles/processes/artifacts, with no
installed-app stop, user-data pruning, publication or release preparation.

### 7. Complete dependency and local SDK security review

Preserve the recorded17-module selected graph,10 external production module
identities/35 packages,23 notice texts and the approved SDK1.9.1 base plus narrow
local admission patch. Compare the exact229-file base and all local changes,
including new files; retain the three changed base production files, attribution,
licenses and refresh obligations. A zero-ID scan with the local SDK reported as
(devel)/version-unidentified does not clear that patch or all its dependencies.

An analysis-only fixture may snapshot current source/embedded assets into a fresh
bounded ignored root, resolve ONLY cached official1.9.1 and selected versions,
vendor them offline, then overlay the exact actual patched SDK. Remove the local
replace only in the snapshot; verify every compiled SDK file/path/hash against
the real local patch and verify the loader's declared base identity. Clearly label
BASE+PATCH analysis, never unmodified official source/binary provenance. Do not
forge production module metadata, ldflags, checksums or cache contents. If the
loader/identity cannot be established, retain the coverage gap. Even a successful
source fixture leaves current production binary version identification as a
separate limit.

Manually reconcile current authoritative advisory ranges/symbols with the exact
base and patch, review cancellation/batch/accounting/parser changes, and run
bounded upstream normal/race, existing conformance and focused fuzz fixtures using
approved cached tools. Keep four-tool schemas/full-wire/three legacy protocols/
old SDK client, blocked stdout/overflow/cancel/EOF/revoke/cleanup compatibility.
Do not download an npm conformance suite or new scanner/tool dependency implicitly.
Any required new install needs exact version/hash/footprint/approval. Record all
findings/errors and scope; scans/patch review do not establish unknown-bug,
native/OEM, legal or distribution clearance. This is security review only, not
release preparation. Remove only verified analysis-owned snapshots on rollback;
production dependencies/notices/source remain unchanged by the analysis.

### Dependency-ordered execution and completion evidence

1. Complete the current My AI context fix with focused/affected normal+race,
   exactminimum and unchanged-consumer acceptance; record the actual result.
2. In parallel, finish bounded R23 diagnosis and the exact dependency/SDK review
   fixture/manual review. Produce a concrete mitigation decision when evidence
   supports one; retain FAIL and scan gaps otherwise.
3. Prepare copy-only identity/grant/issuer and WAN revoke/cutover specifications,
   shared Android golden cases and ZIP worst-metadata/copy-accounting evidence.
   Present separately reviewable durable/wire/Android/dependency/ZIP policy
   decisions with rollback; no approval inferred from generic continuation.
4. After each required decision, implement that bounded slice behind existing
   owners/consumers and run its positive/negative/restart/compatibility gates.
   Use independent synthetic work while a device or approval prerequisite is held.
5. Execute the approved finite browser/physical/two-machine/deployed matrix with
   selected resources, then review one current-graph full regression/race/
   instrumented-client/security/soak evidence set after source stabilization.

Every workstream must report implementation, automated evidence, approval state,
physical/deployed evidence, remaining findings and selective rollback separately.
No unconditional completion date or percentage is established while decisions and
devices are missing. Passing a synthetic slice does not waive another gate. P7
closes only after its original required gates are resolved with actual evidence
and an explicit final review; no failed/unrun gate is silently accepted or removed.

## My AI HTTP request context - scoped acceptance PASS after port release

14 December / DEV-154. The only production change is
`handleAIQuery` calling `GenerateResponseContext(r.Context(), body.Prompt)`.
Existing provider cancellation, late-result rejection and synchronous cleanup
are reused. No new worker, policy, permission, dependency or response contract.
Successful intentional text, static error/credential JSON and manual Ollama
Offline with a live parent remain compatible. Uncooperative work and blocked
Body.Close stay owned until actual completion; a deadline is not native Stop.

The committed regression is unchanged. Its earlier RED source bytes match this
slice's beforecopy: six failing leaves/two positives. Current focused normal and
race runs each repeat3 PASS24context leaf executions/48top-level executions
across the two affected packages; race warnings0. Exactminimum1.25 filtered run
PASS8context leaves/16top-level executions. Full vet0, gofmt, exact one-line diff
and independent review PASS. MCP dependency graph256including itself excludesUI;
the MCP binary does not require a rebuild for this UI-only source change.

Full UI+AI normal/race and existing desktop/current-binary parity remain BLOCKED
BEFORE test execution: installed NearMitra PID5540 occupies43880/43889. The
maintainer was asked to close it; no installed process was stopped. No current
full-suite/build/live PASS is inferred. Prior full35/JS632 and fixed-binary/soak
evidence remain historical. Real browser disconnect/model/native cancellation
are not established by the injected handler fixtures.

Evidence root `build/p7-http-context-completion`:5existing beforecopies,
all1380starting hashes at HEAD0342bbd/develop, reused RED, source freeze, exact
commands/results and port blocker. The context test, AI service, dependencies,
maintainer inputs and both fixed binaries remain unchanged. Rollback only the
one context-call hunk and owned documentation, or matching beforecopies; preserve
the GitHub checkpoint and all prior work. No commit/push, settings/data migration,
Android/Flutter, physical resource, new EXE or release in this slice.

### Completed acceptance after maintainer closed the installed app

The earlier port blocker above is historical. Ports were verified free and the
remaining whole affected UI+AI normal and race suites PASS15.481s/101.684s,
respectively, using approved Go1.27.5; zero race warnings. Only the existing
current desktop output was rebuilt, SHA256
3d93fee036c0f52845859c341cc5525f1a45d54d9640e337cce86f06efd9d16a.
MCP stays9c11e36c...94d5244b; no extra application EXE path. Actual isolated same-PC
CLI/four-MCP/originalSDK1.0 fixture PASS:12two-client commands and6new+1old saved
reads add0adapter requests;2explicit SIMULATED22.5C reads, fresh restart selection/
no restored live state or autoreads, revoke/stale-selection denial, exit0/closed/
EOF and all owned children closed. Four30s idle samples, desktopCPU0.015625s
unchanged, one loopback TCP/noUDP/noGUI; bounded samples, not peak/leak/capacity.
Raw acceptance-complete.json, build and live evidence are in the context root.
This closes only the bounded context source slice; P7/full physical gates stay open.

## R23 minimum-toolchain comparison - diagnostic PASS; production failure OPEN

14 December. The original1.27.5 16MiB/4KiB fragmented race failure remains FAIL.
The installed1.25.0 compiler ran the same five finite stdlib workloads with only
the probe's explicit runtime-version guard adapted. Original SHA9ab60538...;
adapted82370f3e...; exact one-line patch retained. No JSON experiment/debug flag,
tool source, production parser, SDK input cap or timeout was changed.

| Workload | Go1.25.0 normal seconds | Go1.25.0 race seconds |
| --- | --- | --- |
|16MiB natural reads |0.134500 |1.244740 |
|1MiB,4KiB fragments |0.015851 |0.169967 |
|2MiB,4KiB fragments |0.046459 |0.301933 |
|4MiB,4KiB fragments |0.045831 |0.548518 |
|16MiB,4KiB fragments |0.120185 |1.735355 |

Each completed within the unchanged30s caller wait with exact decoded/input
bytes, zero input before the gate, actual Decode retirement, label1->0,
activeReads0 and Close1. Normal/race test processes exited0; no skips, source
changes or watchdog termination. Profiling/gating/atomic/GC costs are included;
these are one-run diagnostics, not throughput/capacity or peak-memory guarantees.
The largest race case allocated about86.5MB in the instrumented interval; the
32MiB MCP retained-input quota is not a hard process-memory budget.

This compares whole compiler/runtime/stdlib configurations and does not prove
JSONv2 alone causes the difference. Captured1.25 source selection uses stream.go;
the earlier1.27.5 baseline enables JSONv2.1.25.0 stays compatibility/diagnostic
only; it is not selected for secure production. Current application tools,
dependencies and binaries remain unchanged. Actual MCP parsing/batching/admission
and old-client compatibility need their own checks on any candidate toolchain.

First harness preflight was stopped before tests: Get-Content build-tag strings
carried provider metadata into deep PowerShell JSON serialization. Preserve
`build/p7-fragment-minimum-comparison/normal/preflight-blocked.json`; it is not a
new parser performance verdict. Retry uses plain IO strings and a45s preflight/
180s outer watchdog, retaining120s Go/100s test/30s await limits. Both retry stages
PASS without watchdogs. Evidence/patches/hashes/selected-source inventory and
comparison are in `build/p7-fragment-minimum-comparison-retry1`; original probe,
failure and first-attempt artifacts remain intact. No recursive cleanup.

### R23 supported-toolchain evaluation proposal - APPROVED for isolated evaluation

Official metadata checked14December lists stable Go1.26.12, released8December,
and the release policy retains support until two newer major versions exist.
This is a candidate evaluation, not a verified performance fix or advisory
clearance. Sources: [download metadata](https://go.dev/dl/?mode=json),
[release policy/history](https://go.dev/doc/devel/release). Its
[source experiment baseline](https://raw.githubusercontent.com/golang/go/go1.26.12/src/internal/buildcfg/exp.go)
omits JSONv2; actual binary defaults/selected sources must still be verified.

The maintainer explicitly approved this isolated setup and tests in the next
reply. Production compiler selection remains separately gated. Setup/evaluation
results are recorded below; the following pin/budget remains binding.

Approved developer-only official Windows amd64 ZIP:
`go1.26.12.windows-amd64.zip`,75,203,661bytes (71.72MiB), SHA256
`9c7ccefaccc9865cc5493fb02f6eddc053d45acbc6e86f30ab6c400613d7fcf4`.
Use one isolated `build/p7-tools/go1.26.12` root. Archive plus extracted-tool
logical ceiling583.72MiB:71.72MiB archive plus512MiB extraction ceiling; shared
build-cache/temporary test growth is separate. Reject extraction if actual ZIP
paths/types/expanded sizes exceed policy; verify pinned hash, exact compiler
version and retained Go license before running. No installer, global PATH/default
Go change, production module/minimum change or production compiler selection.

After explicit installation approval, run the same guard-adapted finite normal/
race probes with no experiment override and unchanged deadline, then actual SDK
fragment/boundary/EOF/cancel/unread-output and old-client compatibility checks.
If performance passes, complete current-graph regression/race/vet/advisory checks
before presenting a separate concrete production-toolchain decision. Keep every
failure; do not rebuild production-like current outputs with this candidate
without that selection. A verified existing exact runner is an alternative to
installation. Historical proposal state: no download had occurred at drafting; approved setup/
evaluation is now completed above. Execution Plan section4 and
the maintainer's no-install-without-approval instruction require this decision.
Rollback stops using only these process-local test commands; cleanup, if later
requested, verifies exact owned roots and preserves shared cache/user files.

## Local SDK security analysis fixture - scoped PASS; full review remains OPEN

14 December. `build/p7-sdk-security-review` contains an isolated BASE1.9.1 plus
the exact actual NearMitra admission patch source analysis. Production manifests,
SDK/cache metadata, binaries and private settings were not rewritten. The only
replace removal was in the new snapshot. Offline vendor used cached exact pins;
no tools or application dependencies were installed or downloaded.

All234 actual SDK files match the overlay byte-for-byte:229official base files,
three changed base files and five additions. The loader verified52unique compiled
SDK files across10SDK packages, including all four production patch files. Every
selected SDK file/path/hash matches the real patch; its declared analysis base
identity is v1.9.1. The source/vendor snapshot is12,171,403bytes under128MiB.
No binary was copied to a new EXE path; installer source was excluded because it
embeds an existing application executable. No tests or providers were executed.

govulncheck1.11.0/Go1.27.5 source-symbol scan of desktop and MCP entry patterns
completed with0finding records/IDs and0scanner errors. Its SBOM identifies base
SDKv1.9.1;204raw advisory metadata records are not204findings. Database timestamp
2026-12-11T21:51:05Z. Commands exited0 and owned processes retired. Independent
review rehashed723snapshot app inputs,234SDK files and1172snapshot files.

An additional actual-application loader comparison matched317unique tracked
source/embed files (552selections), but found the ignored owner-only
`internal/wan/firebase_config.local.go` absent from the sanitized snapshot.
Its contents were not copied or inspected. Thus the analysis snapshot is not an
exact current-production caller graph. A separate local scan of the ACTUAL same
desktop/MCP source patterns also returned0finding IDs/errors, but its SBOM lists
the SDK as a local replacement path without an official version. These are two
qualified evidence sets; do not combine them into blanket current-app clearance.

Remaining: production-binary SDK version identification, caller-graph parity of
the sanitized fixture, complete manual custom-patch/advisory review and any still
unexecuted bounded fuzz/conformance gates. Native/OEM/backend/legal/deployed and
unknown custom-code bugs are not cleared by either scan. No risk exception or
P7/P8/release decision follows. Exact scripts, tool/config/SBOM/findings, loader
maps, before/after hashes, private-config exclusion and independent review are
retained in the evidence root. Rollback merely stops using the analysis fixture;
any cleanup must verify its exact owned root and preserve production/user files.

## Historical 13 December regular closeout and rejected scope proposal


13 December 2026. **FINAL REVIEW COMPLETE. Regular current automated gates PASS.
Original full-scope P7 EXIT BLOCKED on explicit scope/security/validation decisions.
The limited Windows-source proposal below is not yet accepted; P8/release gated.**
P6 scoped Windows source/synthetic gate completed across18slices. Preserve its
working implementation and all earlier maintainer documents. The entry audit was read-only; native source changes and evidence follow below.
Only explicitly approved dependency/tool changes are recorded below. No new dependency in this listener slice, hardware activation or Flutter run.
Maintainer-approved isolated developer test tools are recorded below.

## Verified entry baseline

- HEAD a77553c on develop, index empty, P6 changes uncommitted. Maintainer execution
  plan whitespace edit preserved. No commit/push. Evidence root build/p7-entry-baseline.
- Final P6 current-source Go28/192.625s, JS603/3.975s, reviewed source, fixed desktop
  AD634DF6...B1107483 and unchanged MCP857066C7...7201F7B; actual headless/CLI/fourMCP
  compatibility/exit0/closed PASS. Latest prior tests are not rerun for docs-only audit.
- Cached read-only Go dependency graph: main253packages includes internal/ui;
  internal/resource90packages has no other project package/UI dependency; MCP234
  packages excludes internal/ui. Counts include standard library and are not runtime
  memory/latency measurements. Resource domain isolation is established; complete
  host-package extraction is not. Resource-only mode still links UI assets/native
  packages through the combined desktop entry point (R10).
- Six modules in the cached production closure have version/Go-version/license-file
  hashes inventoried. License compatibility/security status NOT REVIEWED/NOT SCANNED.
  go list -mod=readonly -m -json all BLOCKED with GOPROXY=off because some full graph
  metadata is absent. Used production closure succeeds offline. Nothing downloaded,
  installed, added to go.mod or treated as a vulnerability scan.

## Final P7 closeout and scope decision

All authorized regular automated checks are complete on one frozen current source.
This is the final gate review, not another new implementation slice. R23's separate
stress failure and unverified/excluded surfaces remain visible; no global PASS.

| Final check on frozen current source | Actual result |
| --- | --- |
| Full Go1.27.5 normal | PASS35test packages+6no-test, 158.881s |
| Full Go1.27.5 Windows race | PASS35test packages+6no-test, 360.780s;0race warnings |
| Actual MCP child with inherited race | PASSinitialize/list/call/admission/unread-stdout/EOF, 13.103s |
| ExactminimumGo1.25.0 full suite | PASS35test packages+6no-test, 173.202s; compatibility only |
| Full vet / JavaScript54files | PASS0warnings 23.735s /632PASS0skip 4.085s |
| Selected module graph / cached module verification | PASS17modules / PASSoffline; no downloads or dependency edits |
| Source/currentdesktop/currentMCP advisory scans | 0finding IDs in recorded scope; local SDK version unidentified |
| Approved SDK/notices | Exact3changed base files of229;23license texts retained; no legal/release clearance |
| Domain/resourcehost/MCP dependency graph | Domain89stdlib deps; resourcehost226deps excludes UI/AI/network/transfer/native media/WAN; MCPexcludesUI |
| Current binary consumer/soak evidence, unchanged hashes | Prior PASS4MCP/oldSDK/cached0source/2explicitSIMULATEDreads;357.799s idle31samples/6restarts/exit0/EOF |
| Lifecycle evidence included in current full suites | 1000served independentHost cycles with4fakeIPC stages; not realIPC/device capacity |
| Maximum16MiB/4KiB fragmented race stress | Retained FAILat30s, also stdlib-only; no fix/waiver or new PASS |
| Real hardware/two-machine/browser/deployed/Android | NOT RUN here; prior source/Flutter evidence preserved, no activation |

### One explicit maintainer decision remains for exit

The original full-scope P7 exit is BLOCKED. Regular current regressions are complete;
the retained stress failure and excluded/unverified surfaces cannot become PASS
from another ordinary test run. There is no new mandatory micro-implementation
queue from each historical PARTIAL label.

Reviewable option A: amend P7 to the **tested/reviewed Windows headless resource-
runtime source scope, accepted with named exceptions**. Keep local authority,
pinned external-adapter grants/policy, resource domain/Workspace, supported HTTP/
IPC lifecycle, CLI and four MCP contracts inside scope. Explicitly accept:

1. R23 maximum16MiB/4KiB race timeout remains **FAIL / accepted performance-risk
   exception**, not a passing test, byte-cap bypass proof or production DoS verdict.
2. Legacy presented-ID/IP Nearby/Android/WAN trust and issuer semantics, and desktop
   ZIP metadata/entry/aggregate policy, are **excluded and unresolved**. This does
   not exclude or weaken supported pinned-adapter grants/local authority, revoke
   Android/dependency/migration holds, or authorize backend changes.
3. Real browser/two-machine/native media/transports/scale/sync/deployed validation
   stays **NOT RUN / deferred for this gate**. Later UI/provider/release testing is
   still required; no hardware, deployment, publication or release approval.
4. Local SDK scan identity remains incomplete; official-base scan and exact reviewed
   patch/notices are separate evidence, not global security/legal clearance.

After explicit acceptance only: record the limited P7 gate accepted with these
exceptions. P8 eligibility would cover Windows UI source work over this supported
core, without enabling excluded trust paths/hardware/new privileges. No P8 starts
before the answer. This is a scope/gate amendment, not original full-scope PASS.

Option B: keep the original full scope. P7 stays blocked; separately approve the
R23 compatible-framing/upstream-fix design, legacy security/Android/WAN work,
desktop archive policy and physical validation plan before those dependent actions.
No defensible completion date exists for full scope until those choices/resources
are available. Generic "finish P7" does not revoke explicit holds or accept risks.

Authority: Execution Plan section1 permits a latest explicit maintainer decision;
section4 requires approval for incompatible wire/policy/dependency/identity/real-
resource actions. Its P7 exit (line112) states: "maintainer must explicitly accept
any deferred validation before it can cease to block the next phase." A waiver is
not labelled PASS. The original maintainer plan/master/ADRs are not edited here.

## Final R01-R24 disposition

| Risk | Final source disposition | Evidence / supported scope | Remaining limit or decision |
| --- | --- | --- | --- |
| R01 | SOURCE CONTAINED | Android original listener/file-handler removal preserved; no new Android changes | APK/unknown external clients/deployed NOT RUN; explicit scope/validation decision |
| R02 | SOURCE CONTAINED | One-request Windows media consent, absent UI denies, one-use exact request/token; mocked negatives | Unverified peer claims are R03; actual browser/native capture NOT RUN |
| R03/R04 | SECURITY SCOPE DECISION | Default-off authenticated metadata channel exists; it does not authenticate old ID/IP grants | Android integration/dependency and real grant migration held; exclude legacy surface explicitly or authorize separate security work |
| R05 | SOURCE CONTAINED | One local authority/116-route ingress policy/current CLI/IPC bindings, invalid composition fails closed | Same-user boundary is not application attestation or remote identity |
| R06 | SOURCE CONTAINED | Bounded TCP framing/admission and retained callback/connection cleanup; current tests | Uncooperative native/provider work remains pending, not forcibly completed |
| R07 | SCOPED STORAGE PASS | Bounded guarded/recoverable repositories and synthetic credential tests | Real-data migration/powerloss/hostile-directory/deployed NOT RUN |
| R08/R09 | SUPPORTED OWNER PASS | Independent headless Run/HTTP retirement,1000 served cycles,357.799s idle/6 restarts; off-lock retained provider workers | Fake IPC is not real SID/native/device/service or OS-sandbox proof |
| R10 | SUPPORTED WINDOWS RESOURCEHOST PASS | Domain isolated; resourcehost excludes UI/AI/network/transfer/native media/WAN; one authoritative owner; actual consumers pass | Combined desktop binary/legacy provider composition still UI-linked, not full portable/service certification |
| R11 | SOURCE CONTAINED | Bounded immutable event journal/cursors/resync and exact local request ownership | Remote identity/session echoes remain legacy trust group |
| R12 | MEASURED SCOPE PASS | 10/100/1000 cached-peer and resource/admission workloads; allocation correction; qualified percentiles/counters | O(N) discovery/cached traversal and physical/render/LAN capacity unverified; no new mandatory code identified |
| R13 | SUPPORTED PROVENANCE CONTAINED | Core excludes legacy reports; simulation/metadata/inference-unverified labels, no invented outward static compute readiness | Legacy declarations/physical accuracy are not certified |
| R14 | CURRENT FULL RACE PASS | Whole current module35packages race 360.780s; actual MCP child with inherited race 13.103s; no race warnings | R23 retained special stress FAIL and physical schedules remain separate |
| R15 | FULL DESKTOP POLICY DECISION | Encoded-file/payload quotas contained; resourcehost excludes transfer/ZIP and denies file operations | ZIP metadata before preflight/entry count/aggregate concurrent disk policies unresolved in legacy desktop; no quota approval inferred |
| R16 | SUPPORTED FRESHNESS CONTAINED | External freshness uses local receipt age; original provider timestamp retained separately | Broader remote clock semantics are compatibility/future-source policy, not another automatic code task |
| R17 | WAN TRUST SCOPE DECISION | Local durable-storage health does not establish backend revocation or authentication; WAN is absent from resourcehost | Production trust/re-import/auth rules unverified, backend/real-cloud changes unapproved |
| R18 | SOURCE OWNERSHIP CONTAINED | Native Stop/Release outcomes/retained pending ownership/late-result guards; headless media unavailable | Real media/native stop acknowledgment NOT RUN; timeout is not completion |
| R19 | SOURCE CONTAINED | Explicit target; malformed/extra-JSON rejected; no first-peer fallback | IP is not authentication; optimistic response is attempted dispatch, not hardware ACK |
| R20 | LOCAL ATTRIBUTION CONTAINED | Exact context/correlation/ambiguous ID refusal/history boundaries retained | Authenticated issuer/history/grant migration is R03/R04 security decision |
| R21 | IDENTIFIED BOUNDARIES CONTAINED | Payload-omitting audit/log/panic projection plus peer/cloud-status/local HTTP error containment | Manual Offline/nil-error/model/custom output and Background query context remain explicit compatibility limits; no global secrecy claim |
| R22 | IDENTIFIED RENDER BOUNDARIES CONTAINED | Known model/device/peer/avatar escaping/VM fixtures and current JS suite | Actual browser/deployed/accessibility/global XSS clearance NOT RUN; vague broader-inventory label creates no endless tasks |
| R23 | PERFORMANCE FAIL SCOPE DECISION | Approved16pending/32MiB retained plus16MiB frame and actual overflow/EOF/blocked output/batches pass | 16MiB/4KiB fragmented race exceeds30s, also stdlib-only; normal~0.041s; no verified compatible fix; FAIL remains; explicit acceptance changes only gate-blocking status |
| R24 | INVENTORY SUPPORTED COVERAGE LIMITED | Approved versions/toolchains/minimum tests/notices, exact3-file local SDK patch against229-file official base | Scanner cannot identify local SDK version; base scan+patch review separate; legal distribution/release clearance not claimed |

Final evidence:root build/p7-final-closeout contains4beforecopies/all1379starting
hashes, exact commands/env/times/rawJSON, final analysis, graph/module verification,
SDKbase229-file comparison (only3approvedbasechanges),23notices hashes, scans,
independent authority/residual/R23reviews, final proposal/ownership/slice.patch.
All1375other paths/fixeddesktop/MCP/HEAD/emptyindex preserved. Source/test/binary
changes0 in this review. No appbuild/extraEXE/install/realsettings/provider/device/
Android/Flutter/migration/commit/push/stage/reset/stash/deploy/release. No need to
repeat unchanged357.799s idle/6restart/currentclient or1000servedlifecycle work.
Rollback only matching4document hunks. Historical implementation evidence below
retains original scope/results; it is not silently promoted to physical/deployed
certification. Maintainer answer is required before changing the exit gate state.

## Historical entry warning locations

Original warning locations at entry (resolved by the slice below):

- windowsaudio/native_windows.go:55: audioString native UTF-16 pointer.
- ui/explorer.go:78: VARIANT BSTR text pointer/length.
- ui/explorer.go:113: VARIANT IDispatch pointer.
- ui/loopback.go:192: GetMixFormat prefix pointer.
- ui/loopback.go:197: GetMixFormat bounded format pointer.
- ui/loopback.go:245: captured packet pointer before ReleaseBuffer.

All six were unchanged at P7 entry. A plausible foreign-allocation explanation is
not a PASS. Review each with existing lifetime/cleanup paths and temporary native
memory fixtures where appropriate; no real capture. Do not hide warnings with
integer arithmetic, nocheckptr or blanket suppression. Any incompatible ABI or
major architecture change requires a concrete maintainer decision.

## Exact next steps

1. Complete individual ABI/lifetime and R01-R21/dependency review. Continue safe
   independent checks while environment-dependent gates remain blocked.
2. Preserve the measured multi-cardinality workloads and their stated scope below.
   Review remaining provider/queue/storage failure coverage against actual owners;
   synthetic DTO counts and admission requests do not establish physical capacity.
3. Prepare one consolidated reviewable prerequisite proposal for a supported
   Windows race compiler/minimum toolchain/full metadata or hardware verification.
   Install nothing without authorization. Android hold remains in force.
4. Close required security/authority/lifecycle/dependency gates or obtain explicit
   maintainer deferral before P7 exit. No new UI, SDK, service-mode or release claim.

Rollback this entry only: hash-check and restore the three continuity-file
beforecopies in build/p7-entry-baseline, remove this unchanged new report. Use
selected hunks after later edits. Never reset P6 production source or maintainer
files. No settings/data migration, commit, push, deploy or publish.


## Native ABI/lifetime and measured workload slice - PASS

Replaced stored-integer pointer reconstruction with typed native outputs and exact
VARTYPE-gated, same-size union-slot views. VARIANT/PROPVARIANT remain24bytes with
payload offset8/extra16 on Windows amd64; scalar words never become permanent GC
pointer fields. LPWSTR length is bounded before slicing. BSTR is copied at its
explicit length; embedded NUL survives decoding and existing URL validation rejects
it instead of accepting a truncated folder prefix. Ownership stays with the
original VariantClear/CoTaskMemFree and borrowed dispatch receives no extra Release.

Both variadic COM wrappers now use the documented uintptrescapes compiler directive
and receiver KeepAlive. This retains/escapes Go out-arguments through wrapper stack
growth and append; it is not a vet/checkptr suppression. Explorer's child-item
address also remains typed until the actual syscall expression. Packed WAVEFORMATEX
continues to use its18byte prefix, cbSize bound and the same native allocation
through Initialize. No struct-padding guess or output-format change.

The fake native packet fixture additionally reproduced two RED cases: a legal
zero-frame GetBuffer became MissingBuffer error, and failed ReleaseBuffer returned
successful PCM. GREEN: empty is no signal/no silence and needs no optional release;
nonzero packets release once, rejected unread packets release0, release failure
joins the error and discards PCM through existing session failure/cleanup. No
capture guard, permission, threshold, route or response schema changed.

Primary ABI/lifetime references: [Go unsafe](https://pkg.go.dev/unsafe),
[compiler directives](https://go.dev/src/cmd/compile/doc.go),
[Go1.23 syscall wrappers](https://raw.githubusercontent.com/golang/go/go1.23.0/src/syscall/dll_windows.go),
[endpoint ID](https://learn.microsoft.com/en-us/windows/win32/api/mmdeviceapi/nf-mmdeviceapi-immdevice-getid),
[mix format](https://learn.microsoft.com/en-us/windows/win32/api/audioclient/nf-audioclient-iaudioclient-getmixformat),
[GetBuffer](https://learn.microsoft.com/en-us/windows/win32/api/audioclient/nf-audioclient-iaudiocaptureclient-getbuffer),
[ReleaseBuffer](https://learn.microsoft.com/en-us/windows/win32/api/audioclient/nf-audioclient-iaudiocaptureclient-releasebuffer),
[VARIANT](https://learn.microsoft.com/en-us/windows/win32/api/oaidl/ns-oaidl-variant),
[VariantClear](https://learn.microsoft.com/en-us/windows/win32/api/oleauto/nf-oleauto-variantclear),
[SysStringLen](https://learn.microsoft.com/en-us/windows/win32/api/oleauto/nf-oleauto-sysstringlen).

PASS16default focused groups/3repeats7.411s, strict checkptr=2 on native/UI fixtures
57.548s, fullWindowsGo28/177.705s, JS603/3.856s, fullvet0warnings35.826s, independent
native review/self-review/gofmt/diff. The last test-only clock correction was
followed by combined focused/default and explicit metrics runs; production remained
frozen throughout. Tests use temporary native BSTR/task memory and pinned fake COM
objects/vtables, GC stress, scalar/BYREF poison guards and copy-before-release.
No real capture, new Explorer window, camera/mic/phone/scale/model/network read.
Real driver allocation/thread/physical-stop guarantees remain NOT RUN.

### Bounded workload measurements

Go1.27.0/windows-amd64,12logical CPUs/GOMAXPROCS12;8warmups+64measured rounds each.
Device rows use actual domain SelectPeer(last)+Snapshot over immutable injected
cached peers, excluding discovery copy/sort/network/authenticated-device scale.
Projection rows exercise actual Snapshot/CloneWorkspace with detached SIMULATED,
stale capability DTOs;10000 is stress input, not installed catalog support. No
resource pagination exists here. Admission rows are simultaneous requests against
the real32-slot owner;50/100 are not50/100 active or physical sessions.

The initial time.Now report remains workloads-current.json:9/12zero medians make
short latency inconclusive. Corrected workloads-qpc.json uses Windows QPC10MHz,
nominal100ns tick;256QPC pairs had0zero samples and median300ns, versus256/256zero
Go-clock pairs. Pair intervals include FFI/loop overhead, are not exactsingle-read
cost and are not subtracted. No affinity or global timer settings changed. Native
[QPC](https://learn.microsoft.com/en-us/windows/win32/api/profileapi/nf-profileapi-queryperformancecounter)
is a read-only measurement source. Both original and corrected artifacts retained.

| Scenario / cardinality | p50 / p95 / p99 (microseconds) | allocs / round |
| --- | --- | --- |
| cached peer select+snapshot 10 | 10.2 / 32.0 / 70.7 | 47.1 |
| cached peer select+snapshot 100 | 62.6 / 138.1 / 300.9 | 317.1 |
| cached peer select+snapshot 1000 | 171.6 / 702.8 / 1026.4 | 3017.4 |
| injected snapshot 100 | 16.9 / 47.3 / 280.9 | 207.1 |
| injected clone 100 | 6.3 / 16.5 / 146.2 | 105.1 |
| injected snapshot 1000 | 793.8 / 1898.9 / 2436.6 | 2007.3 |
| injected clone 1000 | 233.4 / 1659.5 / 5182.6 | 1005.1 |
| injected snapshot 10000 | 6189.3 / 13790.1 / 19221.8 | 20007.2 |
| injected clone 10000 | 1754.7 / 6365.7 / 15578.2 | 10005.1 |
| admission requests 10 | 71.9 / 95.6 / 146.3 | 121.5 |
| admission requests 50 | 274.7 / 508.3 / 885.5 | 516.2 |
| admission requests 100 | 504.6 / 1037.0 / 1874.9 | 965.8 |

Admission accepted/rejected per round:10/0,32/18,32/68; aggregate64rounds640/0,
2048/1152,2048/4352. Separate accepted/rejected Acquire percentiles, allocated bytes,
heap/goroutine/handle/CPU/working-set/private counters are in JSON. Before/after
whole-test-process samples are not case peaks, hard budgets, SLA, sustained-session
capacity or leak/race proof. Timing/counter coordination allocations are included.
All provider calls/physical activations0. Source HEADa77553c plus captured dirty
source hashes; this is synthetic runtime evidence, not deployed certification.

Measured1000peer pipeline allocates~3017objects/~289KB per round (QPC harness
included). Compile escape analysis confirms both retained `&candidate` callback
parameters heap-escape for every visited peer. Next separate safe slice copies
only a matched value before retaining its address; preserve ordering/selection/
route/epoch/cancellation and compare the same fixture before/after. Do not add a
registry/index/pagination or expand limits to mask this hotspot.

Changed3native files: windowsaudio/native_windows.go, ui/explorer.go, ui/loopback.go.
New4testfiles: windowsaudio/native_pointer_windows_test.go,
ui/explorer_native_pointer_windows_test.go, ui/loopback_native_pointer_windows_test.go,
resource/p7_workloads_windows_test.go. This report and3continuity records updated.
Root build/p7-native-baseline has7beforecopies+4new/11ownedpaths, source freeze,
RED/GREEN/checkptr/vet/full regressions/reviews/clock-disposition and metrics.
Rollback only hash-matched beforecopies/unchanged new paths, selected hunks after
later work; preserve P6 and maintainer plan. No data migration. Reverting restores
integer pointer lifetimes, silent BSTR truncation and hidden packet cleanup failures.
No dependencies, SDK/UI, Android, realsettings, commit/push. Fixed EXE rebuild/live
compatibility is consolidated after the following small allocation slice; no new
EXE path/installer. P7race/minGo/fullgraph/security/license/physical/host-coupling
and remaining readiness gates stay open; P8 not started.

## Cached-peer allocation correction - source/test PASS

The retained callback parameter in `Workspace.SelectPeer` and `refreshLocked`
escaped once for every visited cached peer. Compiler escape diagnostics confirmed
both sites. Copying only the matched value inside the existing branch removes
that allocation growth. Predicates, iteration order, detached selection, locks,
epoch/reset/cancellation and routing behavior are unchanged; traversal is still
O(N). No index, registry, new permission or public contract was introduced.

The new real-path AllocsPerRun test first failed at 100 and 1000 peers: 43/313/3013
allocations at 10/100/1000. After correction: 16/16/16, under a generous test-only
budget of 64. Provider calls stayed zero. The RED artifact is retained.

Same-machine QPC comparison, eight warmups and 64 measured rounds per case:

| Cached peers | Allocations/round before -> after | Bytes/round before -> after | p50 before -> after (microseconds) | After p95 / p99 (microseconds) |
| --- | --- | --- | --- | --- |
| 10 | 47.109 -> 20.109 | 3564.125 -> 972.125 | 10.2 -> 1.4 | 6.0 / 15.8 |
| 100 | 317.109 -> 20.109 | 29484.125 -> 972.125 | 62.6 -> 5.9 | 9.6 / 10.1 |
| 1000 | 3017.359 -> 20.109 | 288847.375 -> 972.125 | 171.6 -> 42.5 | 49.6 / 56.2 |

QPC counter/timing coordination is included; these allocation figures differ from
AllocsPerRun. A short synthetic run is not a throughput SLA or race/leak proof.
Discovery's cache copy/sort and physical providers are outside this measurement.

PASS: 17 focused default groups with three repeats (6.397s); all six affected Go
packages (30.757s); full go vet with zero warnings (30.450s); 603 JavaScript tests
(2.685s). The preceding native slice's full 28-package and strict checkptr gates
remain applicable; no later native code changes. Independent review found no
selection/identity/route/epoch/cancellation semantic regression.

Changed source: `internal/resource/workspace_runtime.go`. New regression test:
`internal/resource/workspace_allocations_windows_test.go`. This report and the
three continuity records updated. Root `build/p7-peer-allocation-baseline` stores
five beforecopies, source hashes, RED/GREEN logs, both QPC reports/comparison and
ownership. Rollback only this slice's hash-matched owned copies/new test; if later
edits exist, reverse only the two matching-copy hunks and its test. Never reset
the repository or overwrite P6/native/maintainer changes. No persisted format or
data migration. Reverting restores the measured allocation growth.

One consolidated rebuild overwrote only existing `build/current/NearMitra.exe`
(SHA256 42175CDABC8EE51593DD06937751C72F383C0A95D18317ADF1AFFE1E8685FE6C)
and `build/current/NearMitra-MCP.exe`
(19627479608CC3A8E0B9DC95E955E5FEB0D7592178BD923758FB1D45C8225186).
Zero new EXE paths. PASS actual same-PC resource-only desktop and stdio MCP:
initialize/list/four exact schema goldens, 12 two-client commands and six cached
MCP reads added zero adapter requests. Two explicit reads returned SIMULATED
22.5 degC. Same-profile restart received a fresh selection incarnation, restored
no live observation and rejected the previous selection before any source call.
Revocation rejected the old selection; shutdown exited 0, released ports, and MCP
reported unavailable then exited cleanly on EOF. All owned children closed.

Four idle samples over 30 seconds: working set 16,273,408-16,318,464 bytes,
private bytes 51,331,072-51,396,608, handles 195-196, threads 9-10; sampled CPU
stayed 0.046875 seconds. No GUI window or UDP listener, one loopback TCP listener.
These are bounded samples, not peaks or a leak-free claim. Desktop rendering and
real capture were not exercised by the headless fixture. Source preservation,
format and diff checks PASS. No dependencies, hardware, Flutter, settings migration,
commit or push. Overall P7 stays IN_PROGRESS.

## Existing model-text rendering containment - PASS

`sendReasoningQuery` now escapes configured provider/model header text.
`executeAIQuery` escapes its dormant console progress label. `runCctvAiAudit`
and `runCctvAiCustomQuery` use the existing escape-first `formatMarkdown` rather
than raw `marked.parse`/HTML fallback, and escape provider/model/latency/notices/
exceptions in their fixed templates. No arbitrary HTML or new renderer was added.
The same local bold/code/list/line-break formatting remains. Raw HTML and richer
marked-only syntax in those dormant helpers now render as text/basic formatting.

The CCTV helper controls and old diagnostic console are absent from index.html;
the reasoning header reads local configuration/manual model labels. These are
source boundaries and defense in depth, not a demonstrated remote browser exploit.
Prompts, SIMULATED disclosures, one explicit POST, approvals, saved readings,
camera/recording/audio/Stop and MCP contracts are unchanged. Broader rendering
inventory stays open; this is not a global XSS-free claim or P8 UI development.

Six new actual-controller VM cases reproduced REDs, then passed with seven existing
cases: 13 focused PASS, full JS609 PASS (4.340s). Inert DOM/fetch/media providers
and a poison marked stub prove the exact text-to-HTML boundaries and request
compatibility without model/network/media activation. Six affected Go packages
PASS (28.562s); after the last one-line escape, the current embedded-asset handler
test also PASS. The prior full28 Go, checkptr and full-vet0 results remain scoped
above; Go production source did not change in this slice. Independent review plus
root review of the final dormant label PASS. Actual browser exploit testing NOT RUN.

Only existing build/current/NearMitra.exe was overwritten after the final source
change: SHA256 9833AC692688EB8534CADED7158851E74F138850999E55076FC2DDECE0DB46AC.
Its embedded app.js exactly matches all 360655 source bytes. MCP stayed at
19627479608CC3A8E0B9DC95E955E5FEB0D7592178BD923758FB1D45C8225186; no new EXE path.
Final current-binary headless/four-MCP/restart/revoke/closed/EOF fixture PASS again:
12 two-client commands +6 saved MCP reads added0 source requests; two explicit
SIMULATED22.5degC reads, exit0 and all owned children closed. No physical resources.
Four30s idle samples: working set16044032-16072704bytes, private50749440-50782208,
handles199-200, threads9-10, unchanged sampled CPU0.046875s. These are not peaks.

Changed only app.js, existing cctv-demo-provenance.test.cjs, this report and the
three continuity records. Root build/p7-render-boundary-baseline captures six
beforecopies, RED/GREEN/review/results and scoped ownership. Reverse only these
hash-matched hunks; preserve the earlier P6 app.js edits and all maintainer files.
No real settings, provider requests, dependency changes, Flutter, commit or push.

## Dependency and authority gate review - PARTIAL; findings remain OPEN

Offline `go mod verify` PASS (21.772s), detecting no modification of cached module
archives/directories. It is not an advisory scan or license clearance; see the
[Go module verification contract](https://go.dev/ref/mod#go-mod-verify).
go.mod/go.sum and the previous native/allocation source hashes are unchanged.

| Cached module | Active integration inspected | Boundary / limitation |
| --- | --- | --- |
| go-winio v0.6.2, MIT | audioipc.Listen/readJSONAt, SID DACL, owner check and remote-client rejection | Actual isolated pipe tests exist; same-user authority is not application attestation |
| go-sdk v1.0.0, MIT | four stdio tools and Agent Connections CommandTransport | Saved-read contracts PASS; input framing/queue budgets and parser advisory remain open |
| x/sys v0.10.0, BSD-3-Clause | DPAPI, ACL/file/pipe checks, native transport/socket adapters | Injected/native fixtures are scoped; real transports and affected-symbol reachability need separate review |
| jsonschema-go v0.3.0, MIT | SDK schema derivation/tool validation | No remote schema loader configured; validation follows full transport JSON decoding |
| uritemplate/v3 v3.0.2, BSD-3-Clause | SDK dependency, no NearMitra resource templates registered | Inclusion is not evidence of every symbol being reachable |

Public OSV version queries covered those five modules and installed Go1.27.0 on
12December. Thirty records reduce to26 distinct GO issues: four SDK issues have
GHSA aliases; x/sys has one; stdlib has21. Zero matches for the other modules
does not establish absence of vulnerabilities. Raw metadata and manual triage are
saved; this is not govulncheck/callgraph scanning. An initial harness refusal of
legitimate GHSA IDs was corrected; its BLOCKED record is retained separately.

- The21 stdlib records are Go-reviewed. Installed1.27.0 is in their affected
  ranges; the highest fixed version in this snapshot is1.27.5. Active JSON/HTTP/
  multipart/TLS code warrants patched-toolchain validation. For example,
  [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) names Decoder.Decode/Unmarshal.
  No malicious advisory payload was run; a version match is not exploit proof.
  Manual API anchors: discovery.handleBeaconForRun and transfer.handleConnection
  decode JSON; parseTransferMultipartLimit/FormFile handle uploads; serveTransferFile
  uses ServeContent. Default AI/WAN/gateway HTTP clients make some HTTP/2/proxy/X509
  preconditions relevant. No production html/template, os.Root, reverse proxy or
  configured ECH keys were found; specific CONNECT/concurrent MaxBytesReader
  conditions were not established. These are scoped source observations.
- SDK [GO-2026-4569](https://pkg.go.dev/vuln/GO-2026-4569) case-folding behavior
  reaches the current standard-JSON protocol decoder. No authorization bypass is
  claimed for the four read-only tools. Four SDK GO records are UNREVIEWED by Go;
  their GitHub aliases are reviewed. HTTP/SSE advisory mechanisms have no active
  NearMitra SDK HTTP listener. The broad NUL-key range also matches1.0.0, but its
  described segmentio parser was introduced later and is absent here.
- [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024) names NewNTUnicodeString;
  its definition exists in x/sys, but no production caller was found in inspected
  project/cached module sources. This is manual evidence, not callgraph clearance.
- No automatic SDK upgrade: v1.4.1 raises its declared minimum to Go1.25 and adds
  dependencies ([upstream go.mod](https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/v1.4.1/go.mod)).
  It would change the current Go1.23 contract and requires a separate reviewed
  decision. Cached license identification is not distribution-notice/legal approval.

### Newly observed local stdio budget gap (R23)

Current main.go -> SDK StdioTransport -> private newIOConn uses unbounded
json.Decoder.Decode(RawMessage), before schema validation. SDK handlerQueue is also
unbounded. The test client's2MiB Scanner does not protect server stdin. One bounded
synthetic2098359-byte initialization message was accepted by the actual MCP binary;
zero tool calls, no credentials/media, exit0. This proves that size was accepted,
not unlimited practical memory or an advisory exploit. SDK documents a potentially
retained read goroutine when Close cannot unblock its underlying read.

Do not install a new transport or cap silently. Proposed scope: independently
bounded per-message input and aggregate pending requests, exact four schemas and
saved-read semantics preserved. A decoded-message wrapper is too late; a lifetime
LimitReader would incorrectly cap total session traffic. Exported transport/codecs
exist, but SDK private session-update/batch behavior makes a replacement a genuine
compatibility design. Acceptance must cover older negotiated batch versions,
normal clients, boundaries, partial input/EOF/cancel, overflow and bounded shutdown.

### R01-R21 reconciliation and next prerequisite

Current risk-register rows retain each risk, owner, source evidence and residual.
This P7 review reconfirmed these active boundaries; historical evidence is not
relabelled as deployed verification:

| Risks | Current source and evidence anchor | Remaining gate |
| --- | --- | --- |
| R01 | Android StreamingService.init has no listener; getFileStreamUrl throws | Android preserved/read-only; no Flutter rerun or deployed APK claim |
| R02/R05/R19 | incomingMediaManager.action, localIngressWithAuthority/localAuthority, explicit signal target; focused regression suites | Real media and cryptographic remote identity separate |
| R03/R04/R17/R20 | nearbycontrol strict opt-in channel; legacy ID/IP trust, WAN re-import and issuer assumptions retained | Android held, durable permission/identity migration and WAN deployment open |
| R06/R08/R09/R11 | retained transfer/root/provider ownership and streamSignalJournal; P4-P6 tests plus current headless/MCP fixture | Uncooperative native work may remain pending; not service/session-0 certification |
| R07/R15/R21 | recoverable bounded repositories/DPAPI references, transfer quota, audit projection/log caps; P3 tests preserved | Aggregate memory/archive counts, R23, hardware/powerloss/deployment still open |
| R10 | measured import graph: domain independent, combined host links internal/ui | Host-package extraction decision required before a fully independent-host claim |
| R12 | actual cached selection allocation correction and QPC workloads above | Discovery copy/sort, UI rendering and physical capacity not measured here |
| R13/R16 | SIMULATED/declaration provenance and cached original source-age checks | Remote-clock policy and unverified native/default reports remain partial |
| R14/R18 | admission/lifetime tests, full vet0, strict checkptr and typed native release outcomes | Race environment and physical stop acknowledgment still unverified |

The next required prerequisite is a separately approved test environment, not P8:
Go1.27.5-or-newer supported patched toolchain; compatible Windows C compiler for
race; and pinned govulncheck for source/binary advisory reachability. Keep these
test tools isolated from the normal app, production dependencies and user settings.
The official [Go download metadata](https://go.dev/dl/?mode=json) lists1.27.5 as
stable; [release history](https://go.dev/doc/devel/release) confirms it is supported.
Proposal: isolated Go1.27.5 archive, a hash-pinned compatible MinGW-w64 compiler,
and [govulncheck v1.11.0](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck@v1.11.0)
as a developer-only tool. Verify each source/version/hash/license and record its
disk footprint before setup; keep one tool/output location, no installer copies.
No global PATH/default Go change or library update is proposed. A separate existing
Windows test runner is an alternative. Later Go1.23 compatibility testing stays
synthetic/offline and must not be represented as a secure production toolchain.

Concrete acceptance after authorization: verify artifact hashes/versions; check
compiler `--print-file-name libsynchronization.a`; temporarily set CGO_ENABLED=1
and CC only for race commands; run targeted race then full Windows regression and
vet; collect govulncheck source and current fixed-binary results, retaining actual
finding/error status; repeat same fixed-output compatibility smoke after a patched
build. Go documents the
[Windows race compiler prerequisite](https://go.dev/doc/articles/race_detector).
No install/downloaded tool, source cap, dependency upgrade, release, commit or push
is authorized by this report. Until required checks pass or deferral is explicitly
accepted, P7 remains IN_PROGRESS and P8/public SDKs do not start.

## Approved isolated test environment - setup PASS; full checks in progress

The maintainer subsequently approved the exact developer-tool prerequisite.
This authorizes the isolated setup/tests, not an application dependency upgrade,
global environment change, Android work, physical resource activation or P7 waiver.
Evidence root: `build/p7-tool-validation-baseline`. Four report/continuity
beforecopies and all starting repository hashes captured before edits.

| Tool | Verification / retained footprint |
| --- | --- |
| Go1.27.5 Windows amd64 | Official archive79174232bytes, SHA256 d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847; extracted247623631bytes |
| w64devkit2.12.0 | Upstream release digest1d4842404cc394b15e49978707e8995c8ba29da366bcd2c34561381ddd556d5e, archive69533216bytes; extracted762570034bytes; GCC16.2.0/MinGW-w6414.0.0 |
| govulncheck1.11.0 | Pinned official Go module/checksum database, built with isolated Go1.27.5; EXE16433152bytes, SHA256050DCB680818E73783B77E119CBD88C30557EC03BE10E3169DF31BE0B366E3E1 |

Tools live only under root `build/p7-tools`; total1206626023 logical bytes
(1.124GiB) including retained archives and isolated scanner module cache.
Compiler archive entries/types/expanded bytes checked before Windows tar extraction;
SFX never executed. Included Go/tool-module BSD-style licenses and compiler runtime
notices retained and independently inventoried, not legally cleared for release.
The compiler's synchronization library resolves to an existing file. Process-only
PATH/GOROOT/CC/CGO changes leave installed Go and user/machine environment intact.
Scanner install used its own module cache, not application go.mod/go.sum.

PASS: race preflight31.579s, domain/pollcache/runtimeapi25.126s and native
temporary-memory/mock-COM17.356s. Full patched vet PASS0warnings22.807s. Tests use
isolated profiles, one C: temporary root, existing cache, serialized packages,
GOMAXPROCS4, explicit hardware/interactive/multicast opt-outs and no checkptr
suppression. Full race PASS28test packages (+5without tests),332.407s, zero race
warnings/failures. UI package took86.504s and completed normally; no process was
interrupted. Ordinary full race tests build an uninstrumented MCP child, so a
separate successful handshake/tool/IPC/EOF run inherited GOFLAGS=-race:9.786s,
including the actual child executable. Normal production-like CGO0 full suite
PASS28test packages137.747s. A test result is not native-driver or
physical cancellation proof. Normal suite native Explorer metadata/tray fixtures
are distinct from camera/microphone/capture activation.

### Actual govulncheck results, before patched binary rebuild

| Analysis | Inspected Go | Finding records / distinct IDs | Verdict |
| --- | --- | --- | --- |
| Source ./... | 1.27.5 | 202 /5 | FINDINGS: four SDK issues, one x/sys; no stdlib findings in this configuration |
| Existing desktop binary | Embedded1.27.0 | 1578 /26 | FINDINGS: same five plus21stdlib IDs |
| Existing MCP binary | Embedded1.27.0 | 1344 /26 | FINDINGS: same advisory-ID set, different included symbols |

Source completed19.557s; scanner JSON exits0 even when issues exist. Its193raw
OSV metadata records are not193additional findings. Each SDK issue contributes
1module+6package+43function records; x/sys contributes1module+1package and no
affected-function trace. All four SDK GO records omit package/symbol lists, so
the scanner marks all packages/symbols conservatively. Their identical broad
function sets, including generic Read/Close/AddTool, do not establish that an
absent HTTP/SSE mechanism executes. Manual qualifications above remain applicable;
case-folding standard JSON remains actionable. No global suppression or ineffective
HTTP filter was added. Binary symbol analysis is broader than source reachability
and must not be described as an exploit/call-stack proof.

Tool setup and scan completion PASS; security-readiness verdict is not PASS.
Preserve old-binary results when the same fixed outputs are rebuilt with patched
Go. Public metadata changed no app configuration, credentials, grants or hardware.

### Patched fixed binaries and acceptance results

Both existing outputs rebuilt using isolated Go1.27.5/CGO0, no new EXE paths:

- Desktop SHA2564377133D74B0FDEA2D36B3485170C726472E419999E30D54B440A9E7BE5F53D5.
- MCP SHA2564FA253062DC4DFA11574CC45C2523A35DB72EE54D9F04248D4D167220E6DB8A9.

The scanner confirms each binary embeds Go1.27.5. Desktop has886finding records
and MCP902, each representing the same five dependency advisory IDs above, with
zero standard-library findings. Those broad records are not886/902distinct bugs.
The old1.27.0 scans remain separately under before-binary-scans. Source scan and
binary scan limitations remain explicit; no suppression/dependency upgrade.

Exact commands run from the Windows module, with scripts recording versions,
temporary settings, durations, exit status and raw output in the evidence root:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 preflight
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 race-domain
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 race-native
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 race-full
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 race-mcp-child
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 go
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 vet
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 scan-source
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/build-current.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 scan-desktop
powershell -NoProfile -ExecutionPolicy Bypass -File ../build/p7-tool-validation-baseline/run-checks.ps1 scan-mcp
node ../build/p7-tool-validation-baseline/live-headless.cjs
```

Race uses `go test -race -p1 -parallel1 -count=1 -timeout10m ./...`, CGO1 and
the pinned CC; GORACE halt_on_error1/exitcode66, without checkptr suppression.
The separate child run inherits GOFLAGS=-race. Normal tests use CGO0,120s per
package. Scanner is symbol-level source/binary mode, not a clean gate just because
JSON exit0. C: build cache is shared; app dependency resolution is offline and
readonly, while vulnerability metadata uses the public database. This is not a
fully hermetic environment. No Flutter rerun; unchanged JS609 evidence retained.

PASS final patched-binary same-PC fixture: four unchanged tool schema goldens,
12 two-client commands/six saved MCP reads add zero requests, two explicit
SIMULATED22.5degC reads, restart/fresh selection/no restored live state, revoke,
old-selection denial, exit0, closed-runtime unavailable and clean MCP EOF. All
owned children closed. Four30s idle samples: working set16433152-16474112bytes,
private50913280-50978816, handles174-175, threads8-9 and unchanged sampled CPU
0.046875s; no GUI/UDP and one loopback TCP listener. Not peak/leak/hardware proof.

| Current gate | Result |
| --- | --- |
| Approved tool setup, full race/normal Go, vet, fixed builds/live compatibility | PASS |
| Dependency security readiness | FAIL/open: five reported IDs retained with scoped triage; no clean security claim |
| Full selected module graph with offline cache | BLOCKED missing metadata; source scanner successfully covered the used production closure |
| Actual minimum-Go compiler, physical/two-machine/DirectP2P/deployed checks | NOT RUN |
| Flutter | NOT RUN per maintainer's Windows-only instruction |

Only this report and the three continuity records changed in this tool slice;
production source/go.mod/go.sum and all maintainer inputs remain unchanged.
Rollback: stop using the process-local tool commands; restore only hash-matched
owned document hunks if requested. The one isolated build/p7-tools directory and
test-owned evidence/temp roots are identified by manifests; any later cleanup
must verify those exact roots and preserve unrelated build/user files. No automatic
delete, installed-tool replacement, credential/user-data migration, commit or push.
Fixed outputs can be rebuilt from preserved source with the selected approved
toolchain; reverting to the earlier runtime would reintroduce its advisory matches.
Independent script/source/scan interpretation review and root final review PASS.
All1073 other starting paths hash-preserved, including native/allocation/renderer
source and the maintainer plan edit; HEAD/index unchanged. P7 remains IN_PROGRESS.

### Dependency compatibility proposal - subsequently approved; implementation below

The tools approval does not authorize application dependency changes. Independent
upstream review recommends evaluating official SDK v1.9.1 plus x/sys v0.44.0,
raising the module's minimum Go from1.23 to1.25. Use approved Go1.27.5 for tests;
do not change global Go/PATH. Upstream candidate1.4.1 has the same minimum/license
decision and still lacks frame limits; a local fork would create new maintenance
responsibility, so neither is the preferred first evaluation.

SDK1.9.1 introduces/updates segmentio encoding/asm, OAuth2, x/time and other module
requirements; the exact production closure must be resolved and scanned after
approval. Its x/sys0.41 requirement alone does not satisfy the published0.44 fix.
The SDK's license transitions to Apache2 with retained MIT contributions and
CC-BY documentation; preserve/audit applicable notices and all added licenses.
See [candidate go.mod](https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/v1.9.1/go.mod),
[license](https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/v1.9.1/LICENSE)
and [x/sys0.44 metadata](https://raw.githubusercontent.com/golang/sys/v0.44.0/go.mod).
This is not legal clearance or approval to publish.

Limit evaluation to the existing four read-only tools and CommandTransport.
No new HTTP listener, feature, custom transport, identity/grant change or hardware.
SDK1.9.1's built-in per-frame limit defaults16MiB; explicitly retain that documented
default on both server/client. It does not reject the earlier2MiB fixture or bound
aggregate queued requests. Queue admission remains a separate R23 design; no
tighter cap or silent compatibility break is included in this proposal.

Acceptance: preserve four existing input/output schema goldens without regeneration;
compare complete tools/list annotations, typed/numeric outputs and old clients;
negotiate the currently supported legacy protocol set, not a new protocol feature.
Exercise initialize/list/call/cached reads/no extra provider calls, partial input,
16MiB boundary/read fragmentation, malformed/case/NUL keys, cancellation/EOF and
desktop-closed; repeat race/Go/JS/vet/source+binary scans and fixed-path live smoke.
Stop for review if compatibility cannot be preserved. Keep every remaining finding
explicit. Rollback only owned go.mod/go.sum, adapters/tests and notices to captured
beforecopies; no user data migration, second daemon, commit or push.

## Approved MCP dependency compatibility slice - scoped acceptance PASS

Maintainer explicitly approved SDK1.9.1, x/sys0.44.0, their necessary dependencies,
minimum Go1.25 and notices. Changes use approved Go1.27.5 and no global settings.
Full selected module graph now resolves17modules; only10external modules/35packages
are in the inspected desktop/MCP production closure. Exact versions and retained
upstream license/patent texts are in THIRD_PARTY_NOTICES.md; no release packaging
or legal clearance is implied. No Android, provider grant, transport listener,
camera/audio/recording or saved-reading behavior changed.

The unchanged schema test first failed after the dependency update: nine inferred
nullable-type changes and four unsigned minima differed from the existing golden.
The golden was preserved. A separate30,142-byte embedded v1 schema contract captured
from the original executable now feeds normal generic SDK registration; SDK strict
parsing and input/output validation remain. A server-local public receiving
middleware projects only successful tools/list results to the previous annotations,
schemas, metadata, cursor, names, titles and descriptions, with detached values.
No custom transport/parser, global compatibility flag or second resource registry.

The server explicitly keeps2025-06-18/2025-03-26/2024-11-05. Agent Connections
explicitly initializes2025-06-18, preserving its8s/200ms child lifecycle and one
saved Workspace read. Both stdio/CommandTransport select the official16MiB input
limit. It is per frame, not a total-session or aggregate queued-request budget;
R23 remains partially open. Unknown legacy initialization keeps the old fallback.

Focused integration PASS: existing four-tool smoke plus six compatibility groups,
seven public transport/parser groups, real stdio versions/fallback/full-list/ping/
fragmentation/EOF, and the Agent's finite subprocess fixture. New independent full
tools-list capture comes from the old binary; the original schema golden remains
byte-identical. Tests prove16MiB exact/oversize/per-frame reset, malformed/noncanonical
fields not dispatching the mock tool, cancel/Close/EOF and unchanged validation.
No real provider or physical-resource activation in these new fixtures.

The first full Go run exposed an unrelated test-only TLS evidence flaw: a2s
unbuffered net.Pipe alert/handshake deadline could mask the actual certificate
verifier rejection. Initial FAIL retained. Beforecopies expanded to that test
before editing. Each cloned fixture now records its unchanged VerifyConnection
return on the owning goroutine; negative tests require the expected-side callback
reason, both terminal failures and zero data markers. Positive tests require both
verifiers and successful exchange. Three repeats PASS; timeout/alert-delivery
uncertainty remains visible. No production TLS rule, deadline or auth was changed.

Final executed evidence (isolated Go1.27.5, readonly/offline app dependencies,
same pinned compiler/process-only environment as the tool slice):

| Check | Result |
| --- | --- |
| Normal full Go | PASS28test packages, 182.449s; initial TLS fixture FAIL retained |
| Full Windows race | PASS28test packages, 271.544s, zero race warnings |
| Actual MCP subprocess with inherited race instrumentation | PASS7.853s |
| Final normal MCP + Agent packages | PASS4.637s; final focused MCP race also covers test-only additions |
| JavaScript / full vet / module cache verify | PASS609 / PASS0warnings40.053s / PASS |
| Source / current desktop / current MCP govulncheck | PASS0finding IDs at this database/configuration;194raw metadata records are not findings |
| Selected module graph / production notice inventory | PASS17modules /10external modules,35packages,23byte-exact texts |
| Full old initialize+tools/list wire contract | PASS3legacyversions, no ignored fields,0provider calls |
| Actual original SDK1.0 client | PASS2025-06-18/four tools/one saved SIMULATED22.5degC read; closed desktop unavailable |
| Current same-PC runtime/CLI/four-MCP | PASS12two-client commands,6new+1old SDK saved reads add0source requests;2explicit reads |
| Restart / revoke / shutdown / EOF | PASSfresh selection/no restored observations or autoreads, stale-selection denial, exit0, all owned children closed |
| Minimum Go1.25 compiler / physical resources / two-machine LAN / DirectP2P / deployed builds | NOT RUN; actual tested compiler1.27.5 |
| Flutter / actual Codex-Gemini clients / model inference | NOT RUN; Windows-only scope, no model/hardware activation |

Initial full race FAIL473.427s is retained:27packages passed, the two new16MiB
cases timed out at5s without data-race warnings. Forced4KiB reads still timed out
at30s. Do not relabel that stress as PASS. The final cap fixture separates natural
Reader fill from small fragmented cases; exact16MiB decoded in885ms and oversize
rejected in141ms after16,777,216bytes in focused race. Its30s budget is test-only;
small cases keep original deadlines and add fragmented1025-byte rejection at a
1024-byte cap. Maximum-size fragmented input CPU/latency remains unestablished,
not a demonstrated byte-cap bypass or a production parser fix. No skipped race
test, custom transport, parser change or smaller production cap was introduced.

Fixed outputs only: desktop SHA256
3F39B5CDF48E09EB0B1130622444F381764EAEF9B4648B802B4C4589A9BE6699;
MCP76FF2549C84F8B053B4C1E57D4A9698EDCE3DB4A3802484DA25DF47EE71730EB.
No additional persistent application EXE path. Four30s idle samples:
working set16,822,272-16,879,616bytes; private51,277,824-51,376,128;
handles181-182,threads8-10, unchanged sampled CPU0.140625s, noGUI/UDP and one
loopback listener. This is bounded same-PC evidence, not peak/leak/physical proof.

Commands use root build/p7-mcp-upgrade-baseline/run-checks.ps1 with stages
focused, go, vet, identity, race-full, race-mcp-child, scan-source, scan-desktop,
scan-mcp. Exact arguments/environment/durations/status/raw logs accompany each
stage. build-current.ps1 overwrites the two existing outputs; stdio-contract.cjs,
legacy-client and live-headless.cjs retain old/new wire and actual IPC evidence.
Both source and binary scanner SBOMs confirm the pinned versions. No blanket
security, legal, native-driver or deployed-binary clearance is implied.

Changed existing paths: go.mod,go.sum,cmd/nearmitra-mcp/main.go,
internal/agentconnections/mcp.go,internal/identity/nearby_tls_feasibility_test.go,
README.md,MCP.md and four continuity/report files. Original main_test.go and
tools-list-schema.v1.json untouched. New paths: compatibility.go, its tests,
sdk_compatibility_test.go,stdio_compatibility_test.go,tools.v1.json and independent
testdata/tools-list-full.v1.json under cmd/nearmitra-mcp; Agent compatibility test;
THIRD_PARTY_NOTICES.md and third_party/licenses (23texts plus .gitattributes).

Selective rollback: consult root build/p7-mcp-upgrade-baseline/ownership.json,
verify every current after hash before restoring an owned existing file from
before/ or removing an exclusively owned new path. If later edits differ, reverse
only the recorded slice.patch hunks after review. Never reset the whole worktree.
Restoring go.mod/sum together reinstates old dependency vulnerabilities; preserve
earlier P6/native/renderer/maintainer work. No durable/user-data migration occurred.
Rebuild only existing fixed paths if rollback is explicitly requested; do not
publish/revert user settings. HEAD/index remain unchanged; preservation.json
records all other starting hashes and the unchanged original schema golden.

P7 remains IN_PROGRESS. R24's inspected version matches are contained in this
configuration, not erased from history. R23 is PARTIAL: SDK individual frame cap
is verified; its private handlerQueue is still unbounded. SDK ServerOptions has no
aggregate limit; Async precedes receiving middleware, so adding a semaphore there
does not bound admission or blocked response writers. An exported Connection
wrapper would lose private negotiated-version hooks and can change old batching.
Do not ship that shortcut. New queue/byte quotas or a supported hook/fork require
a concrete compatibility decision. R10 host composition, held identity/Android,
minimum-toolchain and physical/deployed gates remain; no P8 or public SDK begins.

## Portable local-service lifecycle owner - scoped PASS (R10)

Moved only the existing startup/rollback/shutdown state from internal/ui into
internal/runtimehost. Production path remains desktop/ResourceHost -> launcher.
startLocalServices -> compatibility facade -> runtimehost.Start. Same five stages,
order and optional/required roles; concrete HTTP/IPC callbacks are unchanged.
Launcher uses Context()/RequestStop() instead of private fields. No second owner,
registry, listener, new command/route, permission, dependency or UI was introduced.

The owner validates all stages before starting, retains a failing stage's partial
closer, cancels before cleanup, waits for startup publication, closes in reverse
order exactly once and reports a timed-out wait as pending. Static errors and
fixed-label optional logging remain compatible; provider errors/paths are not
given to the new optional notification callback. Nil Shutdown context retains the
previous behavior (error and no implicit Stop). No panic/sandbox/native-stop claim.

| Executed check | Result |
| --- | --- |
| Nine pure owner groups, normal and race, each three repeats | PASS; blocked startup/cleanup, optional failure,20concurrent Stops, root cancellation, partial rollback/static failures |
| Existing launcher/headless/busy/bootstrap tests, three repeats | PASS3.417s |
| Full current Windows Go suite | PASS29test packages, 104.233s |
| Entire root/UI/new-owner race after extraction | PASS3packages, 105.120s, zero race warnings |
| JavaScript / full vet | PASS609 / PASS0warnings12.310s |
| Owner dependency graph | PASScontext/errors/io/sync only;48standard-library dependencies, no other project/external package |
| Actual fixed-output headless/CLI/IPC/four-MCP and SDK1.0 client | PASS12two-client commands/7saved MCP reads add0source requests;2explicit simulated reads |
| Restart/revoke/shutdown/desktop closed/EOF | PASSfresh selection/no restored live state or autoread, old-selection denial, exit0/all owned children closed |
| Final source/current desktop scans | PASS0finding IDs in recorded database/configuration; unchanged MCP scan from previous slice remains scoped evidence |
| Hardware/Android/Flutter/minimumGo1.25 compiler/two-machineLAN/DirectP2P/deployed builds | NOT RUN; Windows-only synthetic and same-PC scope |

Only existing build/current/NearMitra.exe overwritten, SHA25623031216A347291B73B3512560AB6608732B1D2D11EDF606C598EAB3D4354E92.
MCP unchanged76FF2549C84F8B053B4C1E57D4A9698EDCE3DB4A3802484DA25DF47EE71730EB;
no extra EXE path. Raw results/commands/idle observations and independent reviews
are retained in root build/p7-runtime-host-baseline. Owner-only tests use memory
closers/channels; real-loopback fixtures use isolated synthetic profiles. No
camera/microphone/capture/phone/physical scale/model/real settings were used.

Changed source: internal/ui/local_services.go,local_services_test.go,launcher.go;
new internal/runtimehost/host.go and host_test.go. Lifecycle assertions moved
beside the same owner; concrete HTTP/launcher assertions remain in UI. Four
continuity/report records updated. All other starting-file hashes are preserved.
Rollback: verify after hashes in ownership.json; restore only the seven owned
beforecopies/remove the two exclusively owned new files when unchanged, or
reverse only slice.patch hunks if later work exists. No repository reset. Earlier
P6/P7/SDK source, original tests, maintainer files and user data remain intact.

This is one R10 seam, not full host independence: the combined entry point and
resource-only composition still import internal/ui. Future extraction must use
existing authoritative providers/HTTP/IPC owners through ports, never clone them.
P7 remains IN_PROGRESS; P8 and public SDKs stay gated.

Read-only next-seam inventory: internal/ui/runtime_commands.go contains the active
command handler and its bounded consume fence. A later internal/runtimecontrol
extraction can inject the SAME local authority, snapshot owner, lazy external
manager, mode and shutdown callback. Preserve trusted ingress context, exact
4KiB/32KiB envelopes,64-entry/1-minute dedup, selection/revoke/cancel ownership and
flush-before-shutdown order. No implementation or second state owner added here;
use a fresh baseline plus existing command/response/MCP and race fixtures first.

### Next R23 decision - bounded SDK admission (proposal, NOT IMPLEMENTED)

Evidence: official SDK1.9.1 mcp.ServerOptions has no aggregate admission option.
internal/jsonrpc2/conn.go queues requests/notifications without a fixed bound;
mcp.server.handle calls Async before receiving middleware. A semaphore there
cannot bound already admitted work or responses blocked on stdout. Wrapping the
exported Connection loses its private serverSessionUpdated hook and can change
old negotiated batching. No such workaround was added.

Proposed separately approved next slice: evaluate a narrowly maintained patch to
the PINNED official1.9.1 SDK that exposes admission at its existing connection
owner, keeping parsing/session hooks and all three legacy versions. Prefer an
upstream-supported option if available; no second transport or hand-built parser.
Do not silently select a fork or change the currently approved dependency.

Proposed policy for review: at most16outstanding ordinary messages (calls AND
notifications) and32MiB conservatively charged retained encoded-frame/payload
backing per MCP connection, including shared legacy-batch storage/unknown fields,
with the existing16MiB frame cap retained. Counting only len(params) is insufficient;
do not release shared backing until its last worker/write owner actually retires.
These are proposed input/operation budgets, not measured capacity or hard process
RAM/CPU limits. Cancellation control must make progress without an unbounded bypass
queue. EOF is transport termination, not a queued notification: cancelling every
queued/active call AND notification at EOF/overflow is a required future test,
not established SDK behavior. On admission overflow close the connection and log
one static reason to stderr; do not queue unbounded error responses. Retain work
ownership until actual worker/response-write completion; a caller deadline is not
native completion. Exact cancellation/batch accounting is a prerequisite design/
test, not permission to weaken either bound.

Compatibility impact: a formerly accepted overloaded stdio session can now close.
Dependency impact: if no upstream hook suffices, a vendored/local SDK patch must
be versioned/inventoried, license texts retained and rebased/retested on upgrades.
This maintenance decision and new quotas require Execution Plan section4 approval;
policy approval alone must not imply approval for a fork/replace. The next question
must explicitly cover both quotas/overflow and maintenance of a pinned local SDK
patch if an upstream hook is insufficient. The previous official-version upgrade
alone authorizes neither. No new network listener, tool, provider operation,
identity/grant or hardware access.

Acceptance before shipping: exact and over-limit admission for calls/notifications/
legacy batches; concurrent and fragmented input; a client not reading stdout;
cancel/EOF/revoke/timeout/blocked-worker/response completion; bounded queue/counters
and no duplicate or escaped provider call; same four old schema/full-wire/client
fixtures, full regression/race/scans and cleanup. Preserve the maximum16MiB/4KiB
race timeout as an open performance check until measured, not hidden by small
tests. Rollback only the future recorded SDK patch/replace/options/tests to the
current approved1.9.1 source/dependencies; no user-data migration. R23 remainsOPEN
for aggregate admission. No deferral or P7 PASS is assumed from this proposal.

## Runtime-command backend extraction - scoped PASS (R10)

Actual path: existing local ingress/route -> UI.handleRuntimeCommand -> stateless
runtimecontrol.Handle with lazy callbacks to the SAME local authority, saved
Workspace, external manager and shutdown request. runtimeCommandService is an
alias of the moved Fence; existing HTTPServer.sync.Once still creates it only
on a validated mutation. No second state/permission/resource owner, listener,
provider, persistent format, dependency, SDK tool or product UI.

Preserved auth -> strict4KiB decode -> context -> caller detach or64-entry/1-minute
fence -> existing manager -> dispatch;32KiB response fallback/static errors,
selected identity/generation and request context, no automatic retry, and write/
flush before root cancellation. Existing browser sessions retain command access;
command tokens remain route-scoped, nonrenewing and caller-only detach. This is
current-user local authority, not authenticated remote-peer identity. No trust
migration or permission widening. Invalid internal mode/missing callbacks fail
closed with bounded static503/401 and no raw configuration; real UI bindings
and existing clients remain unchanged.

| Executed checks | Result |
| --- | --- |
|16backend groups normal+race, each repeated3; relocated original fence test | PASS; cached/no effects, strict input, selected errors, cancellation, bounds and flush order |
| Existing UI command/response/headless plus4new composition groups, repeated3 | PASS18.381s; expired/wrong-purpose credentials0body/provider calls;16concurrent replays ->1action/15duplicates |
| Full Windows Go / JavaScript / full vet | PASS30packages/151.139s / PASS609 / PASS0warnings27.185s |
| Entire backend/UI/root race | PASS3packages/124.857s; zero race warnings |
| Import graph / independent source review | PASSno UI/AI/native-audio/discovery dependency; existing extension contracts retain DPAPI/x/sys platform coupling |
| Current fixed-output headless/CLI/IPC/four-MCP + original SDK1.0 | PASS12two-client commands/7saved MCP reads add0source requests;2explicit SIMULATED reads |
| Restart/revoke/shutdown/closed/EOF | PASSfresh selection/no restored live state or autoreads, old-selection denial, exit0/all owned children closed |
| Current source/desktop scans / unchanged MCP | PASS0finding IDs in executed scope / prior pinned-binary scan retained |
| Physical media/scale, two-machineLAN/DirectP2P, Android/Flutter, minimumGo1.25 compiler/deployed builds | NOT RUN; Windows-only/source/synthetic/same-PC evidence |

Changed existing source: internal/ui/runtime_commands.go and runtime_commands_test.go
(only the pure fence test moved out). New source: internal/runtimecontrol/handler.go,
fence.go,handler_test.go,fence_test.go; internal/ui/runtime_control_composition_test.go.
Four continuity/report records updated. Existing server state fields, request/
response types, all other UI tests and the four MCP schema goldens unchanged.
Only existing build/current/NearMitra.exe overwritten, SHA256742823329AAC652DC64B7925FF8B6F11F2586D28552C62D8E43F376F898C0DF9;
MCP remains76FF2549C84F8B053B4C1E57D4A9698EDCE3DB4A3802484DA25DF47EE71730EB.
No extra persistent application EXE path, installed app stop, real settings,
hardware activation, dependency install, commit or push.

Evidence/commands: root build/p7-runtime-control-baseline/run-checks.ps1 stages
control-focused,control-race,control-graph,go,vet,scan-source,scan-desktop;
owner-normal/race records,51-file node suite, fixed-output build-current.ps1 and
live-headless.cjs. Captured beforecopies/source freeze/ownership.json/slice.patch
support selective rollback: verify after hashes, restore only six owned beforecopies
and remove only five exclusively owned new files when unchanged; otherwise review
individual hunks. Preserve previous SDK/runtimehost/P6 and maintainer work. No
store/protocol migration or restored session. Source/binary scans are not deployed
or global security clearance; deadlines do not establish native completion.

R10 remainsPARTIAL: ResourceHost/main still links UI composition/assets and concrete
providers. The next inventoried seam is localAuthority's per-process state owner,
with neutral ticket/session values and existing HTTP/IPC adaptation retained;
keep shared opaque-token helpers independent from resource/peer authorization.
That next slice is NOT IMPLEMENTED. R23 proposal/maximum fragmented stress and
held identity/Android/minimum-toolchain/physical/deployed gates remain explicit.
No new MCP quota/fork approval inferred from generic continue; P7 IN_PROGRESS,
P8/public SDKs remain gated.

## Local authority state owner - scoped PASS (R10/R05)

Actual path: existing UI/CLI bootstrap through same-user IPC -> unchanged UI/HTTP
adapters -> one internal/localauthority.Authority owned by HTTPServer.sync.Once.
Only the maps/mutex/hashed keys/entropy/expiry/purpose/request checks moved. Neutral
Ticket/Session values carry no wire version/JSON contract; UI maps to existing
audioipc.UIBootstrap and localSession v1. Eight helper/core routines match after
name substitution; the remaining HTTP parser/launcher suffix is byte-identical
modulo line endings. No client-side replacement authority, new owner/grant/store/
protocol/listener/permission/dependency or product UI. Token helpers used by audio
admission/signaling are forwards to the same existing32-byte hex/SHA256 behavior;
format validity never establishes an issued session, resource grant or peer identity.

Policy unchanged:64tickets and64sessions, ticket30s/browser8h/command30s,3entropy
attempts, one eligible exchange, nonrenewal, exact configured Host/single header,
canonical command method/target and caller-only detach. Wrong origin/unsupported
purpose preserve the ticket; eligible capacity/entropy failure consumes it. Browser
sessions retain existing command access. No shutdown invalidation or durable trust
migration added. Authorized is not a standalone firewall: loopback/Origin/proxy
checks remain localIngress, IPC checks its same-user owner; same-user authority
is not application attestation or authenticated remote-peer identity.

| Executed gate | Result |
| --- | --- |
|12pure authority groups, repeated3 normal+race | PASS; all relocated digest/map/concurrency/TTL/capacity/detach/unsupported-purpose negatives retained |
|7retained UI groups+3adapter groups, existing ingress/command/headless fixtures, repeated3 | PASS10.154s; wire/failure envelopes, no credential disclosure, same owner and valid-token transport rejection |
| Full Windows Go / JavaScript / full vet | PASS31packages/136.006s / PASS609 / PASS0warnings17.899s |
| Entire authority/UI/audioIPC/root race | PASS4packages/129.878s; zero race warnings |
| Dependency graph / independent review | PASS8direct stdlib imports/191stdlib dependencies; zero project/external/UI/IPC/resource imports |
| Current fixed-output headless/CLI/IPC/four-MCP + original SDK1.0 client | PASS12two-client commands/7saved MCP reads add0requests;2explicit SIMULATED reads |
| Restart/revoke/shutdown/closed/EOF | PASSfresh selection/no restored live observations/autoreads, old-selection denial, exit0/all owned children closed |
| Current source/desktop scans | PASS0finding IDs in recorded database/configuration; not global/deployed clearance |
| Initial test-cache access | BLOCKED before compilation; resolved using approved shared-cache escalation; aborted duplicate-cache attempt recorded/owned disposable files cleaned |
| Flutter/Android/media/physical scale/two-machineLAN/DirectP2P/minimumGo1.25 compiler/deployed builds | NOT RUN; tested Windows Go1.27.5/source/synthetic/same-PC only |

Changed existing source: internal/ui/local_authority.go,local_authority_test.go,
runtime_control_composition_test.go (private unsupported-purpose injection moved
to owner). New: internal/localauthority/authority.go,token.go,authority_test.go;
internal/ui/local_authority_adapter_test.go. Eight pure UI groups relocated;
seven mixed groups retain HTTP/JSON/assets/launcher integration; map assertions
remain private, adaptation tests use credential behavior/entropy-call observations.
Four continuity/report records updated. Same server pointer fields, ingress,
IPC ACL/DTOs, audio/signaling consumers, runtime commands and four MCP contracts
unchanged. Constructor-only clock/token dependencies; production secure defaults
and fixed policy, no exported maps/mutable setters.

Only existing build/current/NearMitra.exe overwritten, SHA256FB680B87ABB5C9A33061DC4C3B1C3CABB6E67AD1A6D3E1E525F513628871533D; MCP
unchanged76FF2549C84F8B053B4C1E57D4A9698EDCE3DB4A3802484DA25DF47EE71730EB.
No new persistent application EXE or dependency install. Scripts/commands/raw logs,
source freeze, setup BLOCKED/retry disposition,104583027bytes owned disposable
cleanup and current idle samples retained in root build/p7-local-authority-baseline.
Run-checks stages: authority-focused,authority-graph,go,vet,authority-race,
scan-source,scan-desktop; owner-normal/race,51-file Node suite, fixed build-current
and live-headless fixture. No private user settings, physical resource or installed
app was activated/modified/stopped; test processes were isolated and owned.

Rollback: verify ownership.json after hashes; restore only seven owned beforecopies
and remove only four exclusively owned new paths when unchanged; otherwise review
slice.patch hunks. Preserve all previous runtimecontrol/runtimehost/SDK/native/P6
and maintainer edits. No whole-worktree reset, data migration, commit or push.
R10 remainsPARTIAL: concrete ResourceHost/HTTP/IPC composition still imports UI.
Next inventoried seam is the real local_ingress.go guard/method inventory with
existing auth/principal callbacks; binding currently precedes body validation.
That extraction is NOT IMPLEMENTED. R23 quota/SDK patch remains pending; earlier
maximum-fragment stress FAIL and held identity/Android/minGo/physical/deployed
gates remain explicit. P7 IN_PROGRESS; P8/public SDKs stay gated.

## Local HTTP ingress guard - scoped PASS (R10/R05)

Actual path: unchanged HTTPServer.localHTTPServer -> thin UI adapter -> stdlib-only
localingress.Wrap(existing authority,withLocalOperationAuthority) -> existing
routes. The real guard and116method entries moved; no UI/provider dependency,
authority owner, listener, grant, persistent setting or public route added. Old
anonymous helper had only test callers and is removed from UI production code;
explicit TransportOnly retains that test contract. New Wrap fails401 if required
authority is absent. All production callers already provide real authority; this
is invalid-composition containment, not a public wire/permission change.

Preserved transport/method -> auth -> binding -> body -> dispatch, including
binding BEFORE body rejection. Binder is trusted existing principal attachment,
not provider I/O. Bootstrap/static bypass both callbacks; downstream bootstrap
still validates its one-use ticket. Same loopback/Host/Origin/proxy/Fetch-Site
checks, method/unknown-route codes, headers/reasons,1MiBcontrol/1024bootstrap/
4096command limits, bulk exemptions, body-close deadlines/reset and unwrapped
streaming writer. Transport guards/body sections match after rename/constant
substitution; UI server constructor suffix is unchanged. Private method map
matches independently captured before-source golden byte-for-byte/116entries
(GET29,mixed7,three-method1,POST79); GET does not imply no side effect.

| Executed gate | Result |
| --- | --- |
|12guard groups, three repeats normal+race;6relocated pure groups | PASS: all legacy negatives plus exact golden/callback order/missing auth/special limits/read error+timeout/deadline reset |
|3retained UI groups+3newadapter groups; existing authority/audio admission/runtime/headless fixturesx3 | PASS7.139s; real incomplete chunk receives413/close/provider0; same issued principal and writer; rejected credentials0body/dispatch |
| Full Windows Go / JS / full vet | PASS32packages/137.916s / PASS609 / PASS0warnings14.426s |
| Entire ingress/UI/audioIPC/root race | PASS4packages/114.489s, zero race warnings |
| Dependency graph / final root equivalence+self-review | PASS8direct stdlib imports/191stdlib dependencies; no project/external/UI dependency |
| Delegated final independent review | NOT RUN: agent capacity failure after preliminary source/116route review; not relabelled PASS |
| Current headless/CLI/IPC/four-MCP+SDK1.0 client | PASS12two-client commands/7saved MCP reads add0requests;2explicit SIMULATED reads |
| Restart/revoke/shutdown/closed/EOF | PASSfresh selection/no restored observations/autoreads, old-selection denial, exit0/all owned children closed |
| Current source/desktop scans | PASS0finding IDs in recorded scope; no global/deployed clearance |
| Physical media/scale, two-machineLAN/DirectP2P, Flutter/Android/minimumGo1.25 compiler/deployed builds | NOT RUN; tested Windows Go1.27.5/synthetic/same-PC only |

Existing changed source: internal/ui/local_ingress.go/local_ingress_test.go. New:
internal/localingress/ingress.go,policy.go,ingress_test.go,testdata/routes.v1.json;
internal/ui/local_ingress_adapter_test.go. Three concrete UI tests stay at the UI
boundary; six pure tests move beside the guard. Four continuity/report records
updated. Only current desktop output overwritten, SHA25611A8C148C908661CB1E6C51BAB331822F2051EADF2CBBF870FE459623963CA4A; MCP unchanged
76FF2549C84F8B053B4C1E57D4A9698EDCE3DB4A3802484DA25DF47EE71730EB. No extra persistent
application EXE, dependencies, actual user settings/resources, commit or push.

Evidence root build/p7-local-ingress-baseline retains frozen handoff, beforecopies,
route golden, raw commands/results and self-review/equivalence. Run-checks stages:
guard-normal,guard-race,ingress-focused,ingress-graph,go,vet,ingress-race,scan-source,
scan-desktop;51-file node suite, fixed-output build-current and live-headless.
Rollback: verify ownership.json after hashes; restore only six beforecopies/
remove five exclusively owned new paths when unchanged, otherwise review
slice.patch hunks. Preserve all earlier kernel/SDK/native/P6/maintainer work;
no reset, migration or implicit app stop. R10 stillPARTIAL: main/ResourceHost and
localHTTPRun concrete workflow/background/provider composition remain UI-linked.
Next work requires a narrow listener/request/drain owner inventory, not another
registry or duplicated lifecycle. R23 decision/maximum fragmented stress, held
identity/Android/minGo/physical/deployed gates remain. P7 IN_PROGRESS/no P8/SDK.


## Local HTTP listener lifecycle - scoped PASS (R10/R08)

Actual path: desktop/headless startLocalServices -> same HTTPServer.startOwnedHTTP
-> startLocalHTTP publishes sole facade under serveMu -> localserver.Run.Start.
Core owns listener/ctx/startDone/serveDone/stopped/once/errors, wraps the SAME handler
with cancel-first rejection and BaseContext, retains10attempts/300ms production
retry, then actual Serve. Shutdown cancels, waits startup, drains actual HTTP,
then calls the UI's existing workflow-before-background cleanup callback. Parent
cancel, Serve failure, failed bind and partial/panicking child preparation use
this SAME path. Caller timeout retains owner and pending cleanup. No second
listener, session, authority, registry or worker. Config is constructor-only;
New allocates no I/O; rejected busy candidate only cancels its unused context.

Intentional narrow difference: cancellation after admission but before Start
skips concrete child construction. It still retains the admitted owner/barrier.
Static Serve failure/error text and errors.Is remain compatible. Existing paths,
body rejection deadlines, streaming writer, grants/permissions and native children
are unchanged. Listener is infrastructure, not domain policy or peer identity.

Changed source: internal/localserver/server.go (new), server_test.go (new);
internal/ui/local_http_runtime.go; launcher.go/headless_runtime.go (ServeDone
accessor only); local_http_runtime_test.go; audio_workflow_http_test.go,
headless_runtime_test.go,local_services_test.go,p6_integration_test.go (accessors).
Four continuity/phase documents updated; other starting source byte-preserved.

| Executed check | Result |
| --- | --- |
| go test -p 1 -count=3 -timeout 120s -v ./internal/localserver | PASS10groups each repeat; 2.478s wall |
| go test -race -p 1 -parallel 1 -count=3 -timeout 120s -v ./internal/localserver | PASS10groups x3; 6.967s wall |
| Existing UI/local/command/audio/headless focused tests x3 | PASS; 8.335s |
| go test -p 1 -count=1 -timeout 120s ./... | PASS33test packages; 165.697s |
| go test -race -p 1 -parallel 1 -count=1 -timeout 10m ./internal/localserver ./internal/ui ./internal/runtimehost ./internal/audioipc . | PASS5; 138.386s; zero race warnings |
| Windows JS51files / full go vet ./... | PASS609 / PASS0warnings |
| Independent read-only review + dependency graph | PASS;7direct stdlib imports/191stdlib dependencies; no project/UI/external import |
| Current source and overwritten desktop scans | PASS0finding IDs in recorded scope;194raw advisory metadata records are not findings |
| Same-PC fixed desktop + unchanged MCP + old SDK1client | PASS12two-client commands/7saved reads add0adapter requests;2explicit SIMULATED22.5C reads; restart/revoke/stop/exit0/closed/EOF; all owned children closed |
| git diff --check / HEAD/index/starting hashes | PASS; no commit/push; exact preservation summary in evidence root |

Core fixtures cover invalid/pre-cancelled composition, inert discarded candidate,
pre-Start shutdown,20concurrentStarts(1success/19busy),blocked/partial/panic startup,
10retry/cancel/late listener closure, static Serve error, HTTP-before-child drain,
20pendingShutdown calls and once/error propagation, withheld-body close.9existing
HTTP and6workflow composition groups retained. No real device/cloud/model/Flutter.
Initial sandbox JS-script/CIM reads BLOCKED, resolved with approved test escalation;
documentation harness initially failed on default cp1252 decoding, then passed
with explicit UTF-8 (no partial document write). These are not source-test failures.
Existing maximum-fragment stress FAIL remains R23 evidence.

Only existing build/current/NearMitra.exe overwritten:97B68BE5...2E0C6970. MCP remains
76FF2549...E71730EB; no extra application EXE. Snapshot/CLI/MCP remain saved-state
consumers; no new provider read on cached commands. Same-PC is not LAN/DirectP2P/
physical proof. Source-ready/hardware/release-ready remain separate.

Rollback only this slice: verify after hashes in root build/p7-local-server-
baseline/ownership.json, then restore the12matching beforecopies and remove only
the2matching new localserver files. After later edits reverse selected slice.patch
hunks; do not reset/stash or restore whole cumulative files. Existing EXE may be
rebuilt at the SAME path from the chosen source; no extra rollback binary stored.
Other user/P6/P7 changes, maintainer plan, stores and real credentials preserved.

Next R10 work and all five remaining gate groups are listed at the top. This
slice PASS does not close R10/P7, authorize R23 fork/quotas, waive held Android/
identity/minGo/H:filesystem/physical/deployed checks or permit P8/public SDK.


## Resource-only host composition - scoped acceptance PASS (R10/R08/R05)

Actual path: main --headless -> resourcehost.New -> existing Manager/Workspace/
Authority/Fence -> runtimehost.Start -> localserver.Run +5existing audioipc
listeners. It no longer constructs HTTPServer/AppLauncher or mutates globalUI.
ui.NewResourceHost is a forwarding alias. Desktop uses shared localapi handlers
and extensionhost factories with its own existing single runtime owners. No new
daemon/registry/grant/store format/route/dependency/publicAPI. The combined desktop
entry still importsUI; package independence does not imply smaller EXE, service/
session0, portable OS composition, full legacy extraction or P7 completion.

Preserved9routes/global methodtable/503fallback, strict session purpose/case/
duplicate/null/oneJSONvalue/1024byte behavior, existing responses and pairing/
selected generation/grants. No permitted headless handler consumes the UI-private
media principal; existing Authority/ExternalManager remain authoritative, with no
unused replacement grant. Bound callbacks preserve HTTP-before-child drain,
5listener role/order/optional failures/partial rollback/2s caller wait. Audio
unhosted and replay no_completed_replay semantics unchanged. Store factories keep
8KiB preferences/64KiB DPAPI, ordinary-local checks and0700parent. Construction
may load settings/prepare parent as before; never probes remote providers.

Changed7existing source: main.go; internal/ui/headless_runtime.go,
headless_runtime_test.go,local_authority.go,extensions.go,external_extensions.go,
resource_workspace_handlers.go. New7: internal/resourcehost/host.go,host_test.go;
internal/localapi/session.go,resources.go,extensions.go,api_test.go;
internal/extensionhost/manager.go. Fourcontinuity/report records updated.

| Executed acceptance | Result |
| --- | --- |
|9host +6APIgroups,3normal/3race repetitions | PASS 4.546s / 9.405s |
| Existing UI local/auth/commands/headless/extensions,3repeats | PASS 5.186s |
| go test -p 1 -count=1 -timeout 120s ./... | PASS35test packages/124.135s |
| go test -race -p 1 -parallel 1 -count=1 -timeout 10m ./internal/resourcehost ./internal/localapi ./internal/extensionhost ./internal/ui ./internal/audioipc . | PASS5test packages,1without tests/116.263s; no race warnings |
| JS51files / full go vet ./... | PASS609 / PASS0warnings |
| Compiled production graph / independent review | PASS227packages,18project,6external; excludesUI/AI/discovery/transfer/nativecapture/IoT/WAN. Review read-only, tests inspected not rerun |
| Actual before/current fixed-binary HTTP parity | PASS21responses/status/headers and exact3field session shape, wallclock values normalized; golden captured from prior97B68BE5...2E0C6970, not regenerated |
| Current headless/CLI/IPC/fourMCP +originalSDK1.0client | PASS12two-client commands/7savedreads add0adapter requests;2explicitSIMULATED22.5C reads |
| Restart/revoke/stop/closed/EOF | PASSfresh selection/no restored observations/autoreads,old-selection denial,exit0/all owned children closed |
| Source/current desktop vulnerability scan | PASS0finding IDs in recorded DB/configuration;194raw advisory metadata records are not findings |
| Current build/diff/preservation | PASSexisting desktop4182D129...87F4C910 only overwritten; MCPunchanged76FF2549...E71730EB; no newEXE,HEAD/index unchanged |
| Physical/two-machineLAN/DirectP2P/Android/Flutter/model/minGo1.25/deployed | NOT RUN; actual toolGo1.27.5,Windows/source/synthetic/same-PC only |

Tests cover constructor/cache/no probes,invalid catalog before stores,nil/cancel/
busy starts,required partial rollback/optional IPC failures/reverse once cleanup,
rootcancel/staticServefailure,true drain,actual route scopes/desktop denial,
savedcommands/16duplicate attempts->1dispatch and caller detach. API fixtures cover
wire/parser/lazy failures,ResourceAction (not auth),100peer projection,extension
status/errors/catalog optin and malformedpair0connections. Existing crypto/grants/
replacement/revoke/approval suites and4MCP schemas remain unchanged.

Historical blockers retained: automatic review initially could not execute tests/
graph for exhausted workspace credits. Restored capacity used the SAME normal
review/toolchain/cache, no bypass. Agent initial tests failed on absolute URL and
plain401JSON assumptions; fixtures corrected, final normal/race PASS, production
guard unchanged. blocked-validation.json retains the original and resolution.
No hardware/realsettings/credential/dependency/Flutter/commit/push/newUI/publicSDK.

Evidence root build/p7-resource-host-baseline retains11beforecopies/all1127starting
hashes,14sourcefreeze,independent21casegolden,raw test/graph/scans/live/idle reports,
scoped review and patch/ownership. Run-checks stages host-normal,host-race,
host-focused,host-graph,go,vet,host-affected,scan-source,scan-desktop; js.ps1,
build-current.ps1,http-contract.cjs before/after and live-headless.cjs. Do not
rerun before capture or overwrite the golden. Fixed-binary same-PC evidence is
not an installed desktop/physical/larger-LAN capacity or hard memory/CPU claim.

Rollback only hash-matched7source+4doc beforecopies and7new files per ownership;
after later edits reverse selected slice.patch hunks. Preserve earlier SDK/native/
listener/P6/maintainer edits and real stores. No repository reset or extra rollback
EXE; rebuild only existing current output if rollback explicitly requested.

Next independent R22 slice: actual peer table inserts claimedID into executable
onclick text; contain with fixed markup and closures, same explicit target/action
and provider/permission behavior. R13 analytics metadata claims need separate
evidence. R23quota/fork remains unapproved; held identity/Android/WAN/minGo/H:FS/
aggregatebudget/physical/deployed and final risk disposition gates remain. P7
IN_PROGRESS; no P8/publicSDK or global/deployed security clearance.


## Peer-permission renderer containment - scoped PASS (R22/R05)

Path: discovery claimedID -> existing analytics peer table. Raw ID previously
entered an inline JavaScript attribute despite escaped display text. Renderer now
uses a fixed marker and button.onclick property closures with the exact rendered
String(p.id||p.ip)/!allowed. Existing markup, native buttons, labels/classes,
togglePeerAIPermission/settings POST and all source outside that function unchanged.
No new authority/grant or cryptographic identity; no rendering-triggered action.

Only production app.js changed; new ai-peer-rendering.test.cjs. Actual controller
VM RED1PASS/4FAIL ->GREEN5; tests cover poisonID absent from executable markup,
exacttarget after inputmutation,allow/revoke/IPfallback,escapeddisplay,repeatone
action/zeroreads,empty/missingtable and unchanged explicit save/failure behavior.
FullJS614/52files PASS; relevant UI/resourcehost/Agent/MCP/root Go5 PASS18.379s,
fullvet0/12.366s,independent read-only review PASS. Previous fullGo35/affectedrace5
remain applicable to unchanged Go source; no new full/race command in this slice.
One runner path failed after cwd changed; corrected fullsuite run PASS separately.

Only existing current desktop overwritten C7D9B86F...57F2EC21, exact361039changed
app.js bytes present. MCPunchanged76FF2549...E71730EB; no newEXE/dependency.
Current headless/CLI/IPC/fourMCP+oldSDKclient PASS12two-client commands/7savedreads
add0source requests;2explicit simulated reads,restart/revoke/stop/closed/EOF/all
owned children closed. Binary scan0finding IDs in recorded scope. No real media/
hardware/model/Flutter/settings/credentials/commit/push. FakeDOM deliberately
doesn't execute HTML; not a livebrowser exploit/keyboard or globalXSS-free claim.

Evidence root build/p7-peer-render-baseline owns5beforecopies/one newtest,source
freeze,RED/GREEN,tests/review/exactasset/build/live/scans and selected patch.
Rollback only matching afterhashes/beforecopies/newtest or selected later hunks;
preserve ResourceHost/P6/P7/maintainer edits, never reset cumulative source. Same
phase report/3continuity files updated. Next R13legacy metadata wording needs
mocked validation; R23quota/fork/heldidentity/Android/minGo/filesystem/physical/
deployed gates remain, P7 notcomplete/P8/publicSDK notstarted.


## Legacy analytics metadata honesty / current full regression - scoped PASS

R13/R21: getGPUName/getCPUName retain SAME WMI command calls; only successful
trimmed output is reported, failure/empty uses staticunknown. CPUfallback says
logical processors (runtime.NumCPU), GPU has no Direct3D12 suffix/claim. Unknown
nativeRAM is not displayed as measured0GB/green, while valid0%used/free remain.
Legacy Ollama path/CLI list logic unchanged: lookup is candidate presence, list
is metadata and does not establish loadedmodel/inference/GPU state. Failed/empty
list remain indistinguishable and labelledunknown. The bool field retains its
oldname/meaning; no new DTO, endpoint, model generation/readiness probe or install.
MyAI/shared readiness/config/peer permission loop/full JSONtail identical.

Actual loadAIAnalytics now uses text-only server.speed/neutralcolor; missing GPU/
CPU/RAM defaults are unknown, no hardwareConcurrency physicalcore claim, no green
Ollama readiness based on exe/list. Names still innerText. StaticGPU label says
metadata. Existing sharing/counts/peers/refresh/save and R22closures preserved.
No UI redesign/GPU integration, new discovery, scheduling or background probes.

Changed3existing production source: internal/ui/server.go,web/app.js,web/index.html.
Additional test-only fix: internal/adapterhost/host_runtime_test.go. New3:
ai_analytics_labels.go,ai_analytics_labels_test.go under internal/ui and
web/ai-analytics-metadata.test.cjs. Same4continuity/report documents updated.

| Executed check | Result |
| --- | --- |
|3pureGo projection groups,3repeats | PASS/28.893s; injected output/error/empty,valid0/missingRAM,exelookup/modelinventory |
|4actual-controller VM metadata groups | RED0PASS/4FAIL ->GREEN4; no realprobe/requests,one mockedGET/refresh |
| FullWindowsJS53files | PASS618 |
| Fullnormal Go ./... (same production source; ordering-test fix followed by30targeted normal repeats) | PASS35/123.885s |
| FULLcurrent Windows race ./... | PASS35/298.063s;zero data-race warnings |
| Actual MCP child inherited GOFLAGS=-race | PASS/8.071s; previous uninstrumented-child limitation not silently waived |
| Fullvet/source+currentdesktop scans | PASS0warnings/17.116s;0finding IDs in scope |
| Production cross-review/equivalence | PASS; same probes/JSON/permissions, outside analytics and earlierR22 code identical |
| Same fixed current desktop +unchanged4MCP/oldSDKclient | PASS12two-client commands/7savedreads add0requests;2explicitSIMULATED reads,restart/revoke/stop/closed/EOF/all owned children closed |
| Hardware/model/physicalscale/LAN/DirectP2P/Flutter/minGo1.25/deployed | NOT RUN; tests mocked metadata, actualtoolGo1.27.5 |

Current desktop54DC9A95...1CE540FC only overwritten; MCP remains76FF2549...E71730EB,
no newEXE. Exact app.js/index.html bytes found in current binary; VM is not live
browser/hardware execution. Scanner0 is not global/deployed/legal clearance.
Cross-reviewer authored4JSfixtures, so claims independent production review and
review of the other agent's3Go fixtures, not independent JS test authorship.
Initial fullrace FAIL317.607s retained in race-full-first.txt/result:34packages
passed, one announcement fixture cancelled its root before the callback error
was classified (no data-race warning). Failure branch now waits for actual runtime
completion BEFORE stop helper cancellation; production runtime/TLS/deadlines are
unchanged.30normal+30race repeats PASS before the final whole-suite rerun. This
is test causality correction, not a weakened runtime rule or hidden failure.
Existing contextless/unbounded-output diagnostic subprocesses and brittle CLI
parsing remain residual; this label patch does not establish runtime readiness,
successfulinference, GPUuse or wholeR13containment. Earlier maximum-fragment
SDKstress FAIL retainedR23 even though ordinary fullsuite race now PASS35.

Evidence root build/p7-analytics-label-baseline:8before/3new/7sourcefreeze,RED/
GREEN/fulllogs/reviews/scans/currentassets/idle/live and ownership/patch. Scoped
rollback only verified8source+doc beforecopies/3newfiles or selected later hunks;
preserve priorResourceHost/renderer/native/SDK/P6/maintainer changes and realdata.
No dependency/Flutter/hardware/credentials/commit/push/P8/publicSDK. NextR22 remaining Nearby/LAN/trusted/WAN inline contexts require the same
small closure containment before new UI exposure. R23 requires its explicit
quota/SDKmaintenance decision; remaining budget/clock/
minGo/heldidentity/WAN/filesystem/physical/deployed and final readiness gates
remain, P7IN_PROGRESS. No test failure, unsupportedmode or deferment called PASS.

+
+### R15 archive metadata review - measurement PASS, risk remains OPEN
+
+Read-only source: transfer/storage.go154 calls zip.OpenReader BEFORE uncompressed
+preflight161-169/context checks and actual-write budget. quota.go9-12 explicitly
+bounds decimal10GB, not entrycount/aggregate memory. No production policy changed.
+Stdlib-only synthetic metadata decoder, Go1.27.5/windows-amd64/GOMAXPROCS4,5opens
+per scenario (no extraction/network/real transfer):
+
+| Empty entries | ZIP bytes | Median allocated bytes / objects |
+| --- | --- | --- |
+|100|12822|34880 /416|
+|1000|128022|286992 /4016|
+|10000|1280022|2808720 /40016|
+
+All declared/actual payloadbytes0. This demonstrates metadata allocations before
+expanded-byte accounting, not an exploit or real transfer capacity/RAM guarantee.
+time.Now durations had2zero samples for100/1000entries; timing inconclusive at
+that resolution, no p95/p99/SLA. Heap samples include runtime/GC costs. Fixture
+bound4MiB each; exact3ZIPs and emptyownedtempdir removed, no recursivecleanup.
+Evidence root build/p7-archive-metadata-review:source findings,standalone stdlib
+harness/rawmeasurements/summary/runresult9.283s. No appsource/dependency/newEXE/
+quota or retention changes. Entry/metadata/concurrent budget selection requires
+separate evidence/compatibility decision;10GB approval alone supplies none.
+R15 OPEN; no arbitrary smaller file/count limit silently introduced.
+

## Device-control renderer containment - scoped PASS (R22/R05)

Nearby/LAN selection+pin, trusted revoke and WAN connect/select/unpair no longer
interpolate claimed/saved peer metadata into executable inline handlers. Seven
fixed markers bind property callbacks capturing existing primitive values at
render. Exact targets/defaults, sorting/filtering, disabled state, native buttons,
confirm/cancel and pin/unpair stopPropagation/preventDefault retained. No change
outside renderMasterList/renderTrustedDevices/renderWANView, including existing
transport/settings/action functions/backend grants. No new UI or permission.

Only app.js production changed; three existing markup-only DOM stubs gain
querySelectorAll. New device-control-rendering.test.cjs has8actual-controller VM
groups RED0PASS/8FAIL ->GREEN8. Poisonquotes/backslashes, detached primitive
captures, exact/default arguments, repeat/empty/missing, zero render requests,
real pin storage/propagation and trusted-revoke/WAN-unpair request/cancel behavior
covered. FullJS626/54files PASS3.101s; affected Go5 PASS18.869s; fullvet0 PASS13.533s.
Root scoped source/test review PASS; delegated final review NOT RUN due reviewer
workspace credits. Author source-equivalence proof is not independent review.
Initial read-only console diff hit cp1252, corrected with explicit UTF-8.
Prior fullGo35/fullrace35/instrumentedMCPchild remain applicable to unchanged Go;
no new full/race run claimed. VM is not live-browser/keyboard/exploit proof.

Only same desktop output rebuilt25DB2FCC...1E62476D, exact current app.js embedded;
MCP unchanged76FF2549...E71730EB. Current same-PC CLI/IPC/fourMCP/oldSDK1 PASS12
two-client commands/7savedreads add0requests,2explicit SIMULATED reads,restart/
freshselection/revoke/stop/closed/EOF/all owned children closed. Current desktop
scan0finding IDs in recorded scope;194metadata records are not findings. No extra
EXE/dependencies/Flutter/physical resources/realsettings/commit/push. Broader
renderer, claimedID/IP, WAN trust and deployed validation remain open.

Root build/p7-device-controls-baseline owns8beforecopies/one newtest/5sourcefreeze,
RED/GREEN/reviews/tests/build/assets/live/scans/ownership/slice.patch. Verify after
hashes before restoring only owned beforecopies/newtest; use selected hunks after
later edits, preserving earlier P6/P7/maintainer files.1130other starting paths
preserved. No migration/reset/stash. Same phase report/three continuity files used.

Maintainer subsequently explicitly approved R23 quotas/close-overflow AND narrow
pinned official1.9.1 local patch if upstream hook insufficient. This is authority
to implement/test the proposal above, not an implemented limit or P7 PASS. Capture
fresh baseline before SDK edits; retain actual queue/batch/response-write owners,
cancel/EOF behavior and all old four-tool/client contracts. Maximum fragmented
race stress FAIL and held identity/Android/WAN/minGo/H:FS/archive/clock/physical/
deployed/final-soak gates remain. P7 IN_PROGRESS; P8/publicSDK not started.


## Approved bounded MCP admission - scoped PASS (R23)

Maintainer explicitly approved both quota/overflow compatibility and maintaining
a narrow pinned SDK1.9.1 patch. The official pinned IO/JSONRPC owners are retained;
no custom parser/transport, exported Connection wrapper, second queue owner,
listener, tool, grant, identity migration or product UI. Both existing stdio server
and Agent child now configure16pending messages/32MiB retained input, keeping
16MiB frames, three old protocol versions, all four schemas and8s/200ms Agent
lifecycle. Overloaded formerly accepted sessions intentionally close.

Base source: complete229-file/2,759,288-byte cached official1.9.1, original module
checksum/LICENSE/docs/attribution. Only mcp/transport.go,mcp/cmd.go and
internal/jsonrpc2/conn.go changed;226original paths including Request/Response
types and every upstream test match byte-for-byte. New owner/test files:
mcp/incoming_limits.go,incoming_limits_test.go,incoming_transport_test.go,
internal/jsonrpc2/incoming_retirement_test.go; NEARMITRA_PATCH.md identifies
nearmitra-admission-1 and rebase/rollback duties. Parent third_party/.gitattributes
protects copied bytes. No dependency version change; already-pinned x/tools0.42
test metadata/checksum was verified through Go's proxy/sumdb after offline setup
failed. This is test metadata, no installed executable/global environment change.

The IO owner checks an entire legacy batch before individual-message decoding or
queue publication. It retains/charges full encoded capacity (unknown fields too),
detached params/results/method/ID/error backing. Pending response consumers occupy
slots too. Same-owner private leases persist until actual worker completion and,
for a shared batch, actual last response write; partial worker results do not free
its frame. Sole MCP Await consumes/releases response backing, including late/error
responses after caller cancellation. Queue/parse/close failures retire unpublished
work; EOF/overflow cancels every accepted call AND notification and closes carrier.
Wait remains pending for uncooperative work. Overflow emits one static stderr log,
no queued overload replies. Unconfigured upstream transports keep prior behavior.

Standalone cancellation uses the existing frame-bounded synchronous canceller,
not an asynchronous bypass queue. In this opted-in profile only, context/log reason
is static; untrusted reason is transient and target ID is the existing charged ID.
Batch cancellation stays charged to its batch. This scoped diagnostic-metadata
change prevents uncharged backing retention; default SDK reason semantics remain.

Independent review caught/fixed cancellation previously falling through to queue,
raw reason retention, copied target-ID backing and consumed error response backing.
The full upstream suite then caught go-cmp incompatibility from new private wire
struct fields. Those fields were removed; Request/Response restored unchanged and
lifetime callbacks moved to connection hooks/the IO owner's private ledger. No
upstream test ignored fields or golden was relaxed. Root reviewed final diff and
verified all original tests/wire types unchanged; independent final review PASS.

| Executed gate | Actual result |
| --- | --- |
| New SDK lifetime/admission fixtures | PASS19groups x3race/20.542s;16/17calls+notifications, exact/over byte owner bounds, unknown fields, blocked legacy batch write, EOF/uncooperative notifications,100cancel flood/static poison reason, late/error response ownership,100sequential legacy MCP calls |
| Retained full upstream MCP/JSONRPC suites | PASS2packages/41.556s, same production source; last rolling-traffic test added later and included in final19-group race |
| Actual stdio overflow/unread stdout | PASS both exit1 with one static reason; no provider operation; also tested in separately instrumented child |
| Final full Windows Go / full race | PASS35/138.450s / PASS35/387.592s, zero race warnings |
| Actual inherited-race MCP child | PASS handshake/four-tool calls/IPC/EOF AND new overload cases/13.232s |
| JavaScript / full vet | PASS626/54files / PASS0warnings/14.300s |
| Same fixed desktop/MCP + original SDK1 client | PASS12two-client commands/7saved reads add0requests;2explicitSIMULATED reads; restart/fresh selection/revoke/stop/closed/EOF/all owned children closed |
| Current source/current two binary scans | 0finding IDs/190raw metadata records each; local replacement has no identified SDK version, so this does NOT clear patched SDK reachability |
| Separate official SDK1.9.1 base module-version scan | 0finding IDs/194metadata; version-only evidence, not current patch callgraph |
| Maximum16MiB/4KiB fragmented race stress | Earlier FAIL retained; parser unchanged, CPU/latency OPEN |
| MinimumGo1.25 compiler/physical/two-machine/DirectP2P/Android/Flutter/deployed | NOT RUN or held; actual tested Go1.27.5 |

Only existing outputs overwritten: desktop D7BB57E1...71FA890C, MCP
892E8218...5958F2D6. Current app.js bytes embedded; no extra persistent app EXE.
Actual same-PC idle samples are retained in live-headless-evidence.json; bounded
samples are not peaks/leak proof.32MiB is admitted retained input/work backing,
not hard RAM/CPU. Frame-limited decoder/control scratch, output and caller-owned
decoded results are separate. No native/hardware/Windows service/deployed claim.

Root evidence build/p7-mcp-admission-baseline:10beforecopies/all1139starting hashes,
13sourcefreeze/base+patched manifests/pinned-sdk.patch/source review/failure logs/
commands/results/build/live/scans. Initial checksum/offline metadata setup, strict
case fixture, internal test-code constant, public-message-shape comparison and
module-scan argument failures retained, followed by actual passing gates. Separate
old max-fragment race failure was not rerun or relabelled. Approval/review capacity
worked for these final checks; earlier credit failures remain historical.

Changed existing: go.mod,go.sum,cmd/nearmitra-mcp/main.go,Agent mcp.go,MCP.md,
THIRD_PARTY_NOTICES.md and four continuity/report records. New:234localSDKpaths,
parent .gitattributes and cmd/nearmitra-mcp/admission_test.go (236total). Preserve
1129other starting paths, including earlier renderer/host/native/P6 and maintainer
documents. Rollback only after all after-hashes match: restore10owned beforecopies,
remove only matching owned new files; after later edits use selected patch hunks.
Never remove parent third_party/existing licenses or reset/stash the worktree.
Replace/options/tests must roll back together; no user data migration. Binaries
may be rebuilt only at the same approved paths. No commit/push/publish/deploy.

R23 aggregate admission gate scoped PASS; performance residual and other P7 gates
remain. Concurrent H:/C: raw-directory rename probe PASS50/50each,100verified
contents/0retries/exact nonrecursive cleanup. It excluded ZIP/StoreReceivedFile;
historical failure cause remains OPEN.19H/2Czero timing samples establish no SLA.
Evidence root build/p7-rename-disposition, no app source/AV/ACL/global changes.
Later R22 review confirmed remote avatar as raw HTML/forged marker sink. Initials
are ASCII-sanitized; normal address/port sources are sockets/scans and Go integers,
so their escaping is hardening, not a demonstrated remote IP/initials exploit.
Next containment preserves real targets/labels, without claiming the earlier
inert-VM suite proved global HTML safety.
P7 IN_PROGRESS; P8/public SDKs remain gated.


## Device avatar/text containment - scoped PASS (R22/R05)

Provenance: Nearby beacon/TCPhello and WAN presence/pairing retain reported avatar
strings; renderAvatarCircle inserted the full trimmed string as HTML. It could
create forged device-control markers in the same DOM that binds callback arrays.
Five substitutions escape avatar/initials div text and Nearby/LAN address/port
display. Initials already use an ASCII sanitizer; normal addresses originate from
socket/scans and ports are Go integers. Those extra escapes are hardening, not
proven remote initials/IP/port exploits. Exact original metadata remains captured
for action arguments. Same valid emoji, router SVG, styles, targets, defaults,
sorting/filtering, disabled buttons, confirmation/propagation/transport/grants.
All bytes outside renderAvatarCircle/renderMasterList unchanged.

Six additional actual-controller VM cases RED1PASS/5FAIL ->GREEN6; full14device
cases PASS. Forged markers in Nearby/LAN/publicWAN/trustedWAN are escaped with
exact retained click arguments; synthetic address/port display,8080/zero-or-empty
80fallback, rerender, normal emoji/initials/router art and zero render I/O covered.
VM regex/static marker DOM does not execute browser HTML or establish a remote
exploit, keyboard behavior, global HTML safety or cryptographic peer identity.
Independent production review PASS; reviewer authored tests, root test review
separate. The reviewer initially labeled normalized-text SHA as file SHA; retained
normalized hash was relabeled and actual byte hash verified, no source changed.

FullJS632/54files PASS/3.803s; relevant Go5 PASS/25.373s; fullvet0/
20.304s. Prior R23 full35Go/full35race/instrumented actual child and19SDKgroups
x3race remain scoped evidence for unchanged Go/SDK; no new full/race run here.
Existing desktop only rebuilt35395773...B94C1423; exact362390app.js bytes embedded,
MCP unchanged892E8218...5958F2D6. Current same-PC CLI/IPC/fourMCP/oldSDK1 PASS12
two-client commands/7savedreads add0requests;2explicitSIMULATED reads,restart/
fresh selection/revoke/stop/closed/EOF/all owned children closed. Desktop scan0
finding IDs/190metadata; local patched SDK version identification remains absent,
with separate official1.9.1 base-version scan/reviewed patch as recorded above.
No global/deployed/legal clearance. No newEXE/dependencies/hardware/Flutter/
Android/realsettings/credentials/commit/push.

Changed existing only app.js,device-control-rendering.test.cjs and four continuity/
report files. Root build/p7-device-text-baseline owns6beforecopies/no new app paths,
2sourcefreeze/RED/GREEN/provenance/reviews/tests/build/assets/live/scans/patch and
ownership.1369other starting paths preserved, including R23SDK patch/notices and
old schema/full-list goldens. Rollback matching6beforecopies or selected later
hunks; never reset cumulative source/remove unrelated work/stores. Rebuild only
existing output path if explicitly rolled back. P7 IN_PROGRESS; no P8/publicSDK.

### Minimum-Go compiler prerequisite proposal - archive option NOT SELECTED

The declared exact minimum is Go1.25.0; actual validation uses1.27.5. The prior
specific tool approval covers1.27.5/GCC/scanner, not another compiler installation.
Execution Plan section4 says "Ask before ... installing a compiler/tool".

Proposed compatibility-only tool: official go1.25.0.windows-amd64.zip,
67,418,204bytes, SHA256
89efb4f9b30812eee083cc1770fdd2913c14d301064f6454851428f9707d190b.
Verified from [official Go download metadata](https://go.dev/dl/?mode=json&include=all)
on12December; archive not downloaded. Keep one root build/p7-tools/go1.25.0, no MSI
or global PATH/default compiler change. Verify archive hash, path containment,
entry types/count/total logical size and included official LICENSE before using;
512MiB expanded-size ceiling plus archive, exact footprint measured before setup.
Existing [Go1.25.0 license](https://github.com/golang/go/blob/go1.25.0/LICENSE)
is part of source verification, not legal/release clearance.

This older exact compiler is for isolated OFFLINE/SYNTHETIC compatibility only.
Production fixed outputs keep the approved patched1.27.5 toolchain. Process-local
GOROOT/GOTOOLCHAIN=local/CGO0/GOPROXY=off/readonly dependencies, isolated profile/
temp and existing shared Go cache. First compile/focused domain/native memory/
MCP/Agent/old-client compatibility, then normal full Windows module if focused
passes; no physical activation or public network tests. Record real failures;
no skipping/contract raising/toolchain auto-download to obtain PASS. No second
race compiler proposed. Current source hash/goldens/dependencies retained.

Alternative: maintainer supplies an existing authorized Windows Go1.25.0 runner.
Rollback is stopping the process-local tool selection; any cleanup must verify
the exact owned tool root, never remove shared cache/user tools. No app/user-data
migration, fixed-output rebuild with old compiler, commit or release. Permission
is needed solely for this additional tool download/setup; routine source slices
already completed. Acceptance does not waive archive/clock, identity/heldAndroid/
WAN, historical H: publication cause, maxfragment, physical/deployed or P7 exit.


### Minimum-Go runner decision - existing runner selected; path PENDING

Maintainer replied: "मौजूदा Go 1.25.0 runner इस्तेमाल करें; path दूँगा".
Use that existing runner; no compiler download/setup is authorized by this reply.
Its absolute Windows go.exe path or accessible runner identifier is not yet supplied.
Minimum-Go compatibility remains NOT RUN, not PASS/waived. Once provided, verify
the actual1.25.0 version/runner and run the process-local offline synthetic test
plan above; no automatic toolchain download or rebuilt fixed app with the old
compiler. If inaccessible/wrong version, report actual evidence before another
choice. Existing1.27.5 application builds and all current source/test checkpoints
remain. DEV-141 records the choice. Other P7 gates remain open.


## Exact-minimum Go search - read-only discovery PASS; compiler NOT FOUND

12December maintainer clarified they have no verified Go1.25.0 path/runner and
authorized read-only search before proposing installation. Existing-runner choice
was not proof one existed. Actual absolute `go.exe version` results:

| Executable | Observed compiler |
| --- | --- |
| C:/Program Files/Go/bin/go.exe | go version go1.27.0 windows/amd64, exit0 |
| root build/p7-tools/go1.27.5/go/bin/go.exe | go version go1.27.5 windows/amd64, exit0 |

39unique PATH directories across process/user/machine,unset GOROOT and alternate
GOPATH/GOMODCACHE/GOENV metadata,Go configuration tool-location keys,standard
install/drive-level/Scoop/Chocolatey/WinGet roots and Go-specific/uninstall registry
checked. Installed registry advertises only1.27.0. Default and isolated Go module/
download caches contain no toolchain package/version-wrapper1.25;userSDK absent.
Project build roots contain only the existing1.27.5 executable/archive. Directory
VERSION strings/historical plan labels were not mistaken for executed compilers.

Project CI/task/devcontainer definitions and known local GitHub/Azure runner
directories/listener processes/identifying environment variables/services were
not found in inspected scope. No runner-management tool exposed in this session.
WSL registration absent; a visible wslservice process alone is not a usable runner.
No remote/credential/daemon/container/VM/job access/start. This does not establish
absence of all possible copies on disk or unknown external runners. Access errors0.

`go version` probes force GOTOOLCHAIN=local,GOENV=off,GOTELEMETRY=off,GOPROXY=off,
GOSUMDB=off in the child process. No Go config/default/PATH registry write, auto
toolchain fetch, compiler download/install, test, app build or production change.
Exact-minimum compatibility remains NOT RUN/BLOCKED. Existing regression evidence
and source/fixed binary hashes preserved, not rerun as a substitute for1.25.0.

### Installation proposal after completed search - approval REQUIRED

Official [Go download metadata](https://go.dev/dl/?mode=json&include=all), checked
12December, lists `go1.25.0.windows-amd64.zip`:67,418,204bytes=64.3MiB. Expected
SHA256 (metadata pin, not a verified downloaded artifact):

```text
89efb4f9b30812eee083cc1770fdd2913c14d301064f6454851428f9707d190b
```

One isolated root build/p7-tools/go1.25.0; no MSI/global default/PATH change.
Proposed extracted logical file-size ceiling512MiB; retained archive+tool files
<=576.3MiB logical. Exact unpacked footprint cannot be measured without the archive
and is NOT claimed: after approval inspect ZIP totals/types/paths before extraction,
record actual footprint and reject over ceiling. Filesystem allocation overhead
and growth in the existing shared build cache are separate; no duplicate cache.
Sandbox Get-PSDrive returned no Free measurement, so verify capacity before setup.

Before extraction/execution: verify downloaded file byte count/SHA256 against pin,
archive entry containment/no links or special paths,logical size and included
[official Go1.25.0 LICENSE](https://raw.githubusercontent.com/golang/go/go1.25.0/LICENSE).
BSD-style source license inspected; no archive present/verified and no legal or
release clearance claimed. Use exact old compiler only for isolated offline
synthetic minimum-version compatibility. Process-local GOROOT/GOTOOLCHAIN=local/
GOENV=off/CGO0/readonly cached dependencies, isolated test profile/temp, existing
shared cache. Validate version,focused domain/native-memory/MCP/Agent/old clients,
then full normal Windows module if focused passes; preserve failures. Production
fixed binaries keep approved patched1.27.5. No new race compiler or app dependency/
minimum-Go change, hardware/Flutter/Android/private settings/remote network tests.

Rollback: stop process-local selection; cleanup only exact owned tool files/root
after ownership/path verification, never global installation/shared caches. P7
hardware/trust/identity/archive/clock/performance/deployment gates remain. No
download/setup authorized by the discovery request; Execution Plan section4 and
maintainer's latest instruction require explicit approval first. Alternative is a
newly supplied existing verified runner. Do not ask for another guessed path.

Evidence root build/p7-minimum-go-search includes local-search.json,cache-inventory,
runner-inventory,other-backends,uninstall-inventory,summary,installation-proposal
and4document beforecopies/all1375starting hashes.1371other paths and both fixed
EXEs unchanged,HEAD/index unchanged. Only four continuity/report files updated;
source/tests/stores/production dependency versions preserved. P7 IN_PROGRESS.


### Latest minimum-Go decision - installation HELD; validation NOT RUN / OPEN

12December maintainer declined the proposed setup for now: "अभी installation
रोकें; minimum-Go gate खुला रखें" (DEV-143). No archive downloaded, no installation
started and no background setup running. Preserve proposal/search evidence as
history; do not execute it or re-interpret generic continuation as approval.
Existing1.27.5 application/toolchain and global default/PATH/dependencies/minimum
remain unchanged. Compatibility needs exact compiler evidence and stays NOT RUN;
the gate remains OPEN, not waived/PASS/accepted deferral. P7 stays IN_PROGRESS and
P8/publicSDK/release remain gated. The hold concerns compiler installation only;
other independently authorized P7 slices may continue. A later explicit changed
decision or a newly supplied verified existing runner is the resume condition.
Only four continuity/report documents updated; no tests/builds rerun or app source
changed for this decision. Matching beforecopies/after hashes in the evidence root.


## Approved exact-minimum compiler - setup and compatibility scoped PASS

13December explicit maintainer approval supersedes DEV-143's installation hold
(DEV-144). Official metadata rechecked; downloaded Go1.25.0 ZIP exactly
67,418,204bytes/SHA25689efb4f9b30812eee083cc1770fdd2913c14d301064f6454851428f9707d190b.
Before any extraction:14,496 entries checked for containment, aliases/conflicts,
special/link/reparse/encrypted paths and expanded size; included1453byteLICENSE
matches official tagged source byte-for-byte. Expanded208,848,167bytes; retained
archive+tools276,266,371bytes/263.47MiB logical, under approved576.3MiB. Actual
pre-setup free space3,835,248,640bytes; allocation overhead/cache costs separate.
One tool root build/p7-tools/go1.25.0, complete size/hash manifest, no installer.
Absolute go/bin/go.exe reports go1.25.0 windows/amd64. No global PATH/defaultGo,
production dependency/minimum version or fixed binary change. No legal clearance.

| Exact Go1.25.0 check | Executed result |
| --- | --- |
| Domain/resourcehost/localAPI | PASS3packages, 8.922s |
| Native temporary-memory/mockCOM, strictcheckptr=2 | PASS12groups/2packages, 6.811s |
| Retained patchedSDK MCP+JSONRPC2 suites | PASS2packages, 81.352s; skips explicitly inventoried |
| Mock/schema/legacy stdio/admission/finiteAgent contract subset | PASS2packages, 6.514s |
| Full focused domain/host/API/MCP/Agent, actualMCP IPC child | PASS5packages, 14.815s |
| Full normal Windows module | PASS35test packages, 161.110s; unchanged opt-in/OS skips recorded |
| Full go vet ./... | PASS0warnings, 26.224s |
| Same native groups on patched1.27.5, race,3repeats | PASS12groupsx3, 32.440s |
| Full race/JS/scans/fixed application builds with old compiler | NOT RUN; existing patched1.27.5/632JS/source evidence retained |

Commands: root build/p7-minimum-go-validation/run-checks.ps1 stages preflight-off,
domain,sdk,contracts,focused,ui-native,native-after,go-after,vet-after. These invoke
absolute1.25.0 and pass
its process PATH/GOROOT to test-built MCP children, CGO0/local/offline/readonly,
existing shared cache and synthetic APPDATA/profile/C:temp. Main ./... excludes
the replacement SDK, so its two suites were executed separately. Native fixtures
use temporary memory/mockCOM, no real capture. This is minimum compatibility,
not old-runtime security/race/native-driver/deployed certification. App outputs
remain approved patched1.27.5 at their existing paths, byte-identical throughout.

Initial full normal run FAIL178.652s:34test packages passed, UI failed compilation
with internal SSA lower/disjointTypes panic in TestP7NativeMixFormatUsesPackedPrefixAndCopiesMetadata.
Strictcheckptr had passed via a different compile path and did not establish a
normal-build PASS. Captured beforecopy before changing exactly one existing test:
internal/ui/loopback_native_pointer_windows_test.go. New p7NativeMixMemory owns
CoTaskMemAlloc/original address/idempotentfree+t.Cleanup and returns a typed pointer.
Caller keeps original copy/parse/explicitfree BEFORE metadata assertions, both
16/32bit cases and nil/oversized negatives. No production change, skip/noinline/
nocheckptr/optimizer suppression or weakened assertion. Normal12groupsx3 PASS
6.578s, strict12 PASS6.811s;
approved1.27.5race12groupsx3 PASS32.440s. Final full normal
go-after PASS above. Originalgo.txt/go-result.json compiler failure preserved.

Initial focused guard BLOCKED before tests because installed user app owned43880/
43889. Maintainer closed it; free ports verified before resumed focused/full PASS.
No installed app stopped/contacted by automation. First telemetry probe reported
local despite environmentoff; official go telemetry off then changed ONLY the
synthetic profile, actualoff+isolated directory verified before tests. Historical
probe/blocked record retained, no global setting change or passing-test invention.

Four continuity/report documents and one existing test fixture changed; production
source preserved. Root evidence has all1375starting hashes,5beforecopies/tool
manifest/license/size/checksum/preflight/testJSON/raw commands/review/cache
snapshots and selective patch. All1370other paths and both
fixedEXEs preserved, HEAD/index unchanged. Shared cache growth is separate,
non-atomic metadata evidence, not attributable exclusively to these tests.
Rollback tool use by stopping process-local selection; any cleanup must verify
exact owned root/manifest and preserve shared caches/global tools. Restore only
matching owned document+fixture hunks; no data/store migration, commit/push/P8.

## Actual ZIP publication recheck - current fixtures PASS; old cause OPEN

13December/DEV-145. Unchanged TestMobileFolderWithoutZipSuffix invokes real ZIP
extraction -> StoreReceivedFile -> os.Rename publication, then reads exact
notes/readme.txt contents. Approved patchedGo1.27.5, CGO0/offline/readonly,
fresh synthetic H:/C:temps; no IPC/network/installed-app dependency.

| Existing fixture | Actual result |
| --- | --- |
| H: actual ZIP publication | PASS100/100, 21.126s wall |
| C: matched actual ZIP publication | PASS100/100, 2.690s wall |
| H: cancellation/quota/archive guard groups | PASS3repeats, 2.409s wall |

Compile/cache overhead is included; durations are not comparative filesystem
performance or capacity. All source hashes unchanged. Existing Go tests clean
their data; wrapper removes only matching markers/exact empty owned temp roots
nonrecursively, all3PASS. Source snapshots/logs/counts/cleanup/review retained in
root build/p7-zip-publication-disposition; commands run.ps1 h,c,h-focused.
This extends the earlier rawrename probe to the actual path that once failed.
Historical H:AccessDenied is still OPEN/UNKNOWN: no reproduced error/rootcause,
retry/AV/ACL/permission/quota fix, powerloss/lowdisk or deployed reliability claim.
Current PASS does not erase old failures. No production/test source modified.

P7 stays IN_PROGRESS. Next bounded action: inspect/measure maximum16MiB/4KiB
fragmented-parser stress with existing read/parse owners; retain earlier30s race
FAIL until independently resolved. Legacy identity/heldAndroid/WAN trust,
archive aggregate budgets/remoteclock/broader residual+soak/physical/deployed
and explicit exit decisions remain. No new quota/identity migration/waiver/P8/
publicSDK/release authorization is inferred from successful compatibility tests.


## Maximum fragmented frame diagnosis - normal PASS; race performance FAIL/open

13December/DEV-146. No production/SDK/testsource changes. Explicit ignored Go
diagnostic uses current publicIOTransport/default16MiBframe plus approved16pending/
32MiB options and exact historical paddedping shape. Natural and4096byte reader
fills, exact16MiB/onebyteover, same30s context. Initialinputgate holds0bytes until
Connect/profiler/runningstacks ready; release immediately after context/timer.
Offline approved1.27.5; race uses existingpinnedCC/CGO1, normalCGO0/GOMAXPROCS4.

| Case | Normal seconds / result | Race seconds / result |
| --- | --- | --- |
| exact_natural | 0.060 / message | 0.842 / message |
| over_natural | 0.025 / frame_limit | 0.138 / frame_limit |
| exact_4096 | 0.069 / message | 30.000 / context_deadline |
| over_4096 | 0.022 / frame_limit | 30.000 / context_deadline |

Normalstage exit0/25.547s wall; racestage exit1/73.427s.
NoDATA RACEwarning recorded. Bothfragmented30s failures remainFAIL, not waived.
Normalexactframes and racenaturalexact produceping; completedoversizecases reject
with staticframe_limit after exactly16,777,216bytes. Failedracefragmented cases
have post-close totals16,125,952 and14,647,296bytes; these are not byte counts at
the exactdeadline, and the latter did not exercise full-size rejection. No
aggregate rejection happened here. Optionalunbudgetedhistoriccontrol NOTRUN;
no extra historicalacceptance or quota-effect comparison is claimed.

Actualdeadline stacks: SDK newIOConnLimited -> encoding/json.Decoder.Decode in
v2_stream.go -> jsontext.ReadValue/consumeString/fetch -> frameLimitReader.Read.
The earlier read-only stream.go/v1 inventory was not selected by this toolchain.
Currentgoenv has emptyGOEXPERIMENT/GODEBUG, GOAMD64v1; go list selectsv2files and
the official [build baseline](https://raw.githubusercontent.com/golang/go/go1.27.5/src/internal/buildcfg/exp.go)
enablesJSONv2. No experiment or parser was switched to pass a test.

Exactfragmented CPUprofile29.28s samples:92.01%runtime._ExternalCode,
7.62%runtime.memmove; oversize29.25s:92.41%external,6.97%memmove. Visible Go
cumulativepath includes jsontext.fetch -> runtime.slicecopy. The verified
[decoder fetch source](https://raw.githubusercontent.com/golang/go/go1.27.5/src/encoding/json/jsontext/decode.go)
contains buffer copying during refill; [runtime slice copying](https://raw.githubusercontent.com/golang/go/go1.27.5/src/runtime/slice.go)
includes range instrumentation in race builds. These anchors identify a candidate
mechanism; external samples lackcomplete attribution. No definitiveO(N^2), allCPU
israceoverhead, harmlessproduction or upstreamfix claim. Normalone-run timings
are not throughput/SLA/devicecapacity; copywall is notCPUtime and profiles include
gate/atomics/stack/profiler/GC costs. No hard processRAM/CPU guarantee follows.

All8complete runtime and inheritedcase-labelled profiles showdecoderpresent1
beforeRead/absent0 afterClose,0activeunderlyingReads, oneReader/WriterClose;
failedcases' nextRead seesclosederror. Bothowned testprocesses exit, no120s
watchdog; marker+emptytemp roots removed nonrecursively. This verifies these
memory decoders, not native/provider/allSDK-worker stop. CPU/read/memory snapshots
includepostReadreturn stop/cleanup and sourceframeconstruction is outside memory
delta; do not infer peak or exacttimeoutstate. Rawprofiles/stacks preserved.

Evidence root build/p7-mcp-fragment-diagnostic:4beforecopies/all1375startingpaths,
frozenprobe/runner, run.ps1 normal/race, rawJSON/results,8CPUprofiles and offline
pproftop/cumulative reports, selectedenv/files, independentreview/summary/patch.
Only4continuity/report files changed; all1371other paths and fixeddesktop/MCP
hashes preserved, HEAD/index unchanged. No new networklistener/tool/provider/
grant/codec/persistentformat, dependency or application build; no Flutter/Android/
realhardware/settings. Prior minimumGo1.25full35normal/native/MCP/Agent/vetPASS
and H:/C:100each evidence retained, not rerun for this source-frozen diagnosis.

Next exact action: a bounded stdlib-only fragmented-decoder reproducer, then
upstream fix/compatible mitigation review with the current compiler contracts.
Do not patch verifiedtools, disable instrumentation/changeexperiments, replace
parsers or loosenbounds to clear thisFAIL. Required new tool/dependency/wire
maintenance choices still need their existing approval. No upstream issue/message
sent. Rollback matching4document hunks only; preserve source and prior evidence.
R23 performance OPEN, P7 IN_PROGRESS; heldtrust/identity/Android/WAN/archive/clock/
broaderresidual/soak/physical/deployed/exit gates remain. No P8/publicSDK/release.


## Stdlib-only fragmented decoder - normal PASS; large race FAIL reproduced

13December/DEV-147. Ignored finite-memory fixture imports only standardlibrary,
with selected135package graph(132stdlib+3generatedtestpackages),0SDK/application
imports. It calls encoding/json.Decoder.Decode into RawMessage on samepaddedJSON
shape; noJSONRPCsemantic/schema/framing/admission logic or provider/listener/IPC.
GatedinitialRead/workerentered acknowledgement prevents setupheadstart,30s caller
await, approvedGo1.27.5/defaultJSONv2; racepinnedCC/CGO1, normalCGO0/GOMAXPROCS4.

| Input / fill | Normal seconds | Race seconds / result |
| --- | --- | --- |
| exact16MiB_natural | 0.072 | 1.094 / decoded |
| size1MiB_4096 | 0.006 | 0.200 / decoded |
| size2MiB_4096 | 0.008 | 1.148 / decoded |
| size4MiB_4096 | 0.010 | 3.641 / decoded |
| exact16MiB_4096 | 0.041 | 30.000 / context_deadline |

Normalexit0/14.253s wall; raceexit1/39.417s. Allsuccessful
cases require exactRawMessage/input-byte equality. Largestfragmentedcase remains
30sFAIL; noDATA RACEwarning recorded. Natural/1/2/4MiBpasses do not waive it.
This proves SDK/queues are not necessary to reproduce this fixturefailure, not
that every productionrisk is explained or that all externalCPU is instrumentation.
Smallcases are one unprofiled sample each;16MiBcases are profiled. No statistically
validated scalinglaw/percentile/SLA/devicecapacity/peakRAM/hardCPU claim.

Decode has no contextparameter: deadline ends only callerawait. Atfailedawait,
countergroup sampled12,771,328bytes/3124calls beforeClose; final12,775,424/3126,
closedpipeerror and actualDecode return. Counterfields individuallyatomic/group
notatomic; no exact-deadline-byte claim. Separate bufferedresult/deferretired
and case-labelledgoroutine disappearance establish actualworkercompletion after
ownedReaderClose. All10workers label1->0/Close1/activeReads0; bothownedprocesses
exit and exactemptytemp roots cleaned nonrecursively. No watchdog used. No native
or physical stop inference. Memorydeltas exclude sourceframe construction and
include harness/verification costs;4CPUprofiles+offlinepproftops retained.

Actualstdlibtimeout stacks match selectedJSONv2/jsontext fetch path seen inMCP
diagnosis; rangeinstrumentedcopy remains a candidate mechanism, with unsymbolized
externalCPU attribution incomplete. The official [Go source](https://raw.githubusercontent.com/golang/go/go1.27.5/src/encoding/json/jsontext/decode.go)
and observed [release branch](https://raw.githubusercontent.com/golang/go/release-branch.go1.27/src/encoding/json/jsontext/decode.go)
retain relevantrefillcopy branch. Boundedprimaryreview still found no verified
matchingissue/fix/releasedreplacement; inaccessibleGitHubissue/APIsearch limits
the conclusion. [Official release history](https://go.dev/doc/devel/release)
and metadata listed1.27.5atchecktime. No upgrade/fix or absenceofissues presumed.

Evidence root build/p7-stdlib-fragment-repro:4docbeforecopies/all1375startingpaths,
stdlib-only frozenprobe/runner, run.ps1 normal/race, rawresults/independentreview,
dependencygraph, sourcehashes/toolenv, profiles and upstream-research.json. No
app/SDK/testsource or verifiedcompiler edit; all1371otherpaths/fixeddesktop/MCP/
4stdlibsourcehashes/HEAD/index preserved. Fullapp/race/JS/scan/build checks not
rerun for this source-frozen diagnostic; earlier scopedgates remain historical.
No newdependency/tool/flags/cap, Flutter/Android/hardware/realsettings, external
issue/message posting or release. Rollback matching4documenthunks only.

R23performanceFAIL/OPEN needs supportedupstreamfix or reviewedcompatiblemitigation;
verifiedtools/JSONexperiments/race/limits cannot be changed merely to getPASS.
Next independent authorizedR21slice is finalremoteAI error-envelope redaction,
with syntheticsecretRED->GREEN and unchanged grants/stream/cancel/Stop fields.
Keep unpostedstdlibreproducer forreview; no P7waiver/P8/publicSDK orrelease.


## Final remote AI error envelope - source/tests PASS; current-binary smoke PASS

13 December / DEV-148 / R21. Existing default Nearby AI stream errors included raw
provider/transport/configured URL text. The final ai_response now emits the fixed
"Host AI request did not complete." reason (33 ASCII bytes). Exact production
change is one statement in internal/transfer/server.go; internal errors, response
fields/status/done/reply, successful/partial content and custom OnAIRequest
ownership retain existing paths. Same grants/revocation/cancellation/Stop/send
checks, loading/disconnect children and file ACK behavior. Raw reason consumers
can observe intended loss of diagnostic detail; no new schema/route/permission.

New internal/transfer/ai_error_privacy_test.go runs actual net.Pipe handler work
in a child of the test executable, preserving race instrumentation and isolating
the process-owned config singleton. Nine cases: URL userinfo/query, provider body/
newline, wrapped/large error, default malformed configured URL before HTTP, success,
partial answer then error, denied-peer no dispatch and custom callback contract.
Six disclosure cases failed RED; all nine passed after the fix (three focused
repeats). Poisoned default transport requires0 HTTP calls; generated profiles only,
no model/provider/physical activation. Actual handler return and EOF/cleanup are
checked. Internal error identity/text remains unchanged. <=512 bytes is a generated
envelope assertion with short sender fields, not a universal envelope/process cap.

| Executed check | Actual result |
| --- | --- |
| RED / focused GREEN x3 | Expected FAIL6disclosures+3passes / PASS27child cases,5.242s |
| Full Windows Go | PASS35test packages+6no-test,135.722s |
| Full affected transfer+AI race | PASS2packages,24.284s; no data-race warnings |
| Exact minimum Go1.25.0 affected transfer+AI | PASS2packages,29.823s; compatibility only |
| Full vet / gofmt / exact production diff / independent review | PASS0warnings17.771s / PASS / one statement / PASS |
| JavaScript54files | Initial631PASS/1FAIL and failed profile retries retained; final632PASS0skip,3.286s |
| Current source / desktop govulncheck | PASS0finding IDs,24.074s/1.544s; 200/200raw metadata records are not findings |
| Existing fixed desktop build | PASS1.476s; patchedGo1.27.5/CGO0/offline readonly; zero newEXE paths |
| Current desktop CLI/fourMCP/old-client/restart/revoke/closed/EOF | PASS; earlier parity is historical |
| Real media/scale/model, Android/Flutter/two-machine/deployed | NOT RUN; Windows/source/synthetic scope |

Initial JS failure was Receive-Job workflow adapter persistence under an incomplete
synthetic Windows profile. Exception stack identified PSWorkflowConfigurationProvider,
not the pipe owner check itself. Creating only ScheduledJobs did not resolve it.
The complete owned USERPROFILE/AppData/Local and Roaming structure restores the
.NET known-folder path; fresh-shell verification and the unchanged full suite pass.
The Microsoft [workflow option reference](https://learn.microsoft.com/en-us/powershell/module/psworkflow/new-psworkflowexecutionoption?view=powershell-5.1)
documents the WF/PS persistence location. No test skips/product changes/real user
profile/job-store fallback/global setting changes. Failed environment attempts and
diagnostics remain separate from the successful result; source/test hashes prove
no workaround in application/test logic. Full test result is not native stop proof.

Only existing build/current/NearMitra.exe overwritten, SHA256
10f78d2cf3b630eadd95380749770c7763fdd6b020bd6cb2e645265df30c82aa.
MCP remains892e8218e0565d57aae87dcb5b6b5668d26a44abe427fc6e6af6ac8f5958f2d6;
compiled dependency graph excludes transfer. Scanner reports local SDK as (devel),
so0 IDs does not establish complete patched-SDK callgraph/advisory/legal clearance.
Initial smoke preflight found installed NearMitra PID7556 owning43880/43889,
before starting test children. User was asked to close it; no installed app stopped.
Preserve initial smoke failure before resuming against the same current build.

Evidence root build/p7-ai-error-privacy: beforecopies/all1375starting hashes,
run-checks.ps1 red/focused/race/go/vet/minimum/graph, js-final.ps1 (unchanged54files),
scan.ps1 source/desktop, build-current.ps1, analysis.json/review/ownership/patch.
Five owned existing files: server.go and four continuity/report docs. One new test.
All1370 other starting paths/HEAD/empty index preserved; prior native/SDK/P6/plan
and schema goldens untouched. Rollback only hash-matched5beforecopies+1newtest,
or selected slice.patch hunks after later edits; never whole-worktree reset. The
existing desktop can be rebuilt at its same path from chosen source. No new EXE,
data/credential migration, dependency install, commit/push/stage/stash or release.

Remaining R21: cloud Gemini/OpenAI/Groq terminal errors currently return body text
as successful answers, so they bypass this err branch; manual Ollama Offline,
intentional model text/custom hooks and broader logging also remain separate.
Next bounded source slice can return empty answer+static error for those three
terminal cloud cases using memory responses, preserving valid 'Error:' text,
fallbacks, counters on success and manual Offline compatibility. Current-build smoke is now PASS after maintainer Exit;
all test-owned processes closed before the next source slice. R23fragmented race FAIL/held trust/
Android/WAN/archive/clock/soak/physical/deployed/exit gates persist. P7 IN_PROGRESS;
no P8/public SDK or production security/hardware/deployed certification.


Current fixed-build smoke resumed after maintainer Exit: PASS12two-client CLI
commands plus6new+1originalSDK saved MCP reads with0additional adapter requests,
2explicit SIMULATED22.5degC reads. Same-profile restart gets fresh selection and
restores0live observations/autoreads; revocation rejects old selection before
source call. Exit0/ports released/closed runtime unavailable/MCP EOF/owned child
cleanup PASS. Four30s idle samples: working set16609280-16662528bytes, private
51261440-51326976, handles190-191, threads8-9 and unchanged CPU0.046875s; one
loopback listener,0UDP/GUI. These are bounded samples, not peaks/leak/physical
capacity or native stop proof. Initial blocked result retained separately; same
desktop/MCP/simulator hashes match current tested outputs, no redundant rebuild.


## Terminal cloud-provider HTTP errors - scoped PASS (R21)

13 December / DEV-149. Three terminal non-200 returns in internal/ai/service.go
used to return provider error bodies as successful text. They now return empty
answer + static provider error, reaching the existing error path and DEV-148 peer
projection. Same signatures/imports/request construction/context/retry/fallback/
grants/credentials/routes/schemas. No answer string classification. Successful
intentional 'Error:' / 'PRIVATE' text still emits exactly once and counts once.
Failed shared answers emit0 and do not increment accepted-answer count; saved
local state remains untouched by configured/shared tests. Local public generation
still sets lastQuery to attempted question/clears busy; source review shows errors
preserve prior lastResponse/count. Public local HTTP behavior was not directly
new-tested; full existing UI/lifecycle tests pass. Existing response JSON shape
stays, but terminal cloud failures now use its existing 'Error:' projection and
lose raw diagnostic detail. This is an intentional bounded privacy correction.

New internal/ai/cloud_error_privacy_test.go has3groups/22leafcases. Terminal503
matrix:3providers x legacy/protected CredentialRevision x configured/shared modes
(12). Intentional valid answer matrix6. Gemini fallback terminal failure x2revision
x2modes4 verifies exact chosen/2.5/2.0 model order, same caller deadline and each
body Close1. Seeded accepted count7 stays7 on failures, becomes8 on valid shared
answer; saved question/answer/busy unchanged by configured/shared operations.
Injected memory HTTP transports/config snapshots require no singleton/user data,
provider network/model/hardware. Tests do not require exact new error words.

| Executed check | Result |
| --- | --- |
| RED / focused x3 | Expected16FAIL+6PASS /66new leaves PASS; 6.481s |
| Full Windows Go | PASS35test packages+6no-test, 119.893s |
| Full affected transfer+AI race | PASS2packages, 31.101s; no race warnings |
| Exact minimumGo1.25.0 affected transfer+AI | PASS2packages, 27.671s; compatibility only |
| Full vet / JS54files | PASS0warnings 14.733s /632PASS0skip, 3.645s |
| Exact production diff / gofmt / independent review | PASS3return statements / PASS / PASS |
| MCP compiled dependency graph | Includes changed internal/ai; both existing outputs rebuilt |
| Source / current desktop / current MCP scans | 0finding IDs each; local SDK remains version-unidentified |
| Current CLI/fourMCP/SDK1client/restart/revoke/closed/EOF | PASS;12commands/7saved reads add0requests,2explicit SIMULATED22.5degC reads |
| All owned children / shutdown | PASSclosed; exit0/ports released/closed-runtime unavailable/clean MCP EOF |
| Flutter/Android/real media/model/scale/two-machine/deployed | NOT RUN; scope unchanged |

ApprovedGo1.27.5/CGO0/offline readonly overwrote only existing fixed outputs:
desktop SHA256 7aaa0246bf0c20f460589a58bcd97e8dddf4ce04bb4a469fcca80e86bb4881b4;
MCP 9c11e36c3105ce77de4572f1c3d2eb1c62c088045ae0c580a416f57394d5244b. No newEXE paths,
installed app stop, provider/grant/protocol/dependency/durable-format change.
Scans retain raw metadata vs finding counts in analysis.json; local replacement
SDK (devel) identity prevents full patched-SDK callgraph/advisory clearance.
Earlier official-base scan/reviewed patch and historic findings remain separate.
No new full35race execution; prior full35race and current affected2 are distinct.

Current same-PC fixture preserves synthetic invalid legacy-settings sentinels;
cached commands/MCP reads trigger0source requests. Two explicit simulator reads,
fresh restart selection/no restored live observations or autoreads, stale-selection
denial after revoke, actual clean shutdown and MCP EOF all PASS. Four30s idle
samples are recorded in JSON; bounded samples do not prove peaks/leak/native stop,
physical capacity/LAN/DirectP2P or deployed behavior. All test-owned children closed.

Evidence root build/p7-cloud-error-privacy:5existing beforecopies/all1376starting
hashes, newtest+RED/GREEN/Go/race/minimum/vet/JS/graph/scans/build/live/independent
review/analysis/ownership and scoped patch. Changed source: service.go and new
cloud_error_privacy_test.go; four continuity/report records updated. All1371other
starting paths/HEAD/empty index and prior P6/P7/maintainer/schema inputs preserved.
Rollback only5hash-matched beforecopies+1newtest; reverse selected hunks after
later edits. Rebuild only existing fixed paths if explicitly rolling back. No
user-data/credential migration, Android/Flutter/physical activation, commit/push/
stage/reset/stash/deploy/release. Previous completed peer envelope source remains.

Remaining R21: unprotected legacy transport error text in local diagnostics,
manual Ollama Offline, body-size/read-error/malformed200/missing-key demo and
custom/intentional output paths remain separately reviewed. Do not infer general
privacy clearance or silently alter those contracts/quotas. Next exact action: inspect remaining legacy unprotected provider transport errors
at the client.Do error branches and generateConfiguredContext; compare local UI,
shared peer and Agent projections before selecting a narrow redaction slice.
Preserve errors.Is/As, caller cancellation, actual cleanup and manual Ollama Offline;
do not add response/archive quotas or change fallback/200 semantics implicitly.
R15 aggregate archive policy, remote-clock/soak/held identity/Android/WAN and
physical/deployed exit dispositions remain open. R23 large fragmented race FAIL
still needs a verified supported fix or reviewed compatible mitigation. No P7
waiver; P8/public SDKs/release remain gated.



## Local My AI error JSON - scoped PASS (R21)

13 December / DEV-150. handleAIQuery used fmt error text in its public JSON,
exposing legacy requestURL/key/transport details. Its final error branch now uses
the previous protected-provider generic text; errors.Is ErrUnavailable retains
the trusted constant credential advice. Never project the original error text,
even for the sentinel path. No AI error wrappers, service/type/cancel/credential/
request/state owners or new routes/schemas. Same HTTP200/applicationJSON/single
response field. Successful intentional Error:/PRIVATE and manual Ollama Offline
nil-error outputs remain exact. Underlying legacy errors retain identity/Is/As/
url.Error/net.Error behavior. Saved answer/count protected on actual failed local
calls; attempted lastQuery and busy-clear lifecycle remain. GenerateResponse still
uses Background: this is no request-disconnect/context propagation correction.

New ai_query_error_privacy_test.go exercises actual handler/config/AI singleton in
3owned hidden child modes.11leaf cases:3legacycloudtransport, largeerror, malformed
Gemini pretransport,3success, manualOffline, protectedgeneric and unavailableadvice.
Fresh generated profiles/memoryHTTP, one temporary protected-key fixture and one
invalid authoritative envelope; no user credentials/model/provider/hardware.
RED5disclosures failed/6compatibility passed; focused x3 all33leafexecutions pass. Body
Close/count/state/internalIs/As and no transport for malformed/unavailable checks
are real production paths. Error envelopes currently90/121ASCII bytes incl JSON
newline; <=256assertion applies only errbranch, not success/input/memory budgets.

| Executed check | Actual result |
| --- | --- |
| Focused UI+AI x3 | PASS33new leaf executions plus retained credential/provider groups, 6.886s |
| Full Windows Go | PASS35test packages+6no-test, 123.105s |
| Full affected UI+AI race | PASS2packages, 119.720s;0race warnings |
| ExactminimumGo1.25 filtered UI+AI | PASSnewhandler+credential+provider groups, 23.895s; not fullaffected minimum suites |
| Fullvet / JS54files | PASS0warnings 20.378s /632PASS0skip 4.432s |
| Gofmt/exactdiff/independentreview | PASS; credentials import+final projection only |
| Current source/desktop scans | 0finding IDs; local SDK version unidentified; prior unchangedMCP scan retained |
| Fixeddesktop/CLI/fourMCP/originalSDKclient | PASS12commands/7savedreads add0source requests;2explicitSIMULATED22.5degC reads |
| Restart/revoke/exit0/closed/EOF/owned children | PASS; no restored live observations/autoreads; allchildren closed |
| Physical/two-machine/Android/Flutter/deployed | NOT RUN; scope unchanged |

Only existing fixed desktop overwritten (Go1.27.5/CGO0/offline readonly), SHA256
456553e111a81521e1613224e5aaad278966f2697824007df32bec5f1eb265da. MCP remains
9c11e36c3105ce77de4572f1c3d2eb1c62c088045ae0c580a416f57394d5244b; graphexcludesUI.
No newEXE path or installed-app stop. Post-revocation idle soak:31samples,
300nominal sleep seconds/357.799actualspan,0extra source
requests. Fiveextra+oneoriginal restart=6restarts/7runtime instances; each fresh
selection/no restored observation/autoread/oldselection denial/exit0/portsfree.
Initial12cached CLI commands exclude additional restart CLI calls. These are
bounded idle observations, not peaks/leak/active-session/native/physical proof.
No actual GUI/browser/third-party desktop application/MyAI
cloud request was activated; actual source handler runs in compiled test children.
Scanner local replacement(devel) remains unidentifiable; no globaladvisory/legal/
deployed clearance. Prior full35race and currentUI+AI2race are distinct runs.

Evidence root build/p7-local-ai-error-privacy:5beforecopies/all1377startinghashes,
RED/GREEN/full/race/filteredminimum/vet/JS/graph/scans/build/live/review/analysis/
ownership and scopedpatch. All1372other startingpaths/HEAD/emptyindex/previous
P6/P7/maintainer/schema inputs preserved. Changed server.go + new UI test and
four continuity/report docs. Rollback only5hashmatched beforecopies+1newtest,
or selected later hunks; existingdesktop rebuild at samepath if explicitly rolling
back. No data/dependency/identity migration, realuser/hardware, Flutter/Android,
commit/push/stage/reset/stash/deploy/release. RemaininglegacyOffline/nil-error/
body/context/custom-output privacy findings remain separate. Next exact action: baseline a separate composition evidence slice. Preserve
the current1000 UI HTTP bind/stop and1000cached snapshots PASS; they do not serve
requests or cycle independent resourcehost.Run. Review the prepared ignored
candidate before adoption: Windows TCP TIME_WAIT after served Connection:close
is separate from listener/Run retirement; do not equate a failed same-port rebind
with an owner leak. Fresh baseline before adding any module test. Then1000fresh
hosts/one loopback503 each/actual Run+HTTP retirement and reverse once-only fakeIPC
cleanup; port reuse outcome recorded separately, no retries/reuse flags. Current
fixed-binary300nominalsecond/31sample soak and5extra restart cycles now PASS;
no need repeat them absent new source changes or unresolved concerns.
No new production listener/permission/provider/EXE path. R23 fragmented race FAIL,
held identity/Android/WAN, aggregate archive/clock/broader residual/physical/
deployed/exit decisions remain. P7 IN_PROGRESS; no P8/public SDK/release waiver.



## Independent host1000servedlifecycles - scoped PASS (R10/R08/R14)

13December/DEV-151. Added only internal/resourcehost/served_lifecycle_windows_test.go
plus4continuity/report updates. Existing1000UIcycles only bound/stopped listeners;
this new fixture runs1000fresh actual Host.Run owners sequentially, real ephemeral
HTTP GET/ fallback503/static body/no-store, accepted socket successful Close,
rootcancel/context.Canceled return, HTTP ServeDone/Done and successful listener
Close already complete at Run return.4injectedIPC stages retire exactly once in
reverse order; stopped snapshots deny availability/tickets. Reused memory manager
preferences/access reads1each,writes0. Generated TempDir/filesystem construction
exists:0writes refers to injected Store.Write calls, not all filesystem activity.
No source/provider/grant/session operation beyond synthetic local HTTP.

| Final whole resourcehost package check | Result / wall seconds |
| --- | --- |
| Go1.27.5 normal | PASS10groups/2.825s |
| Go1.27.5 race/pinnedCC | PASS10groups/5.844s,0racewarnings |
| ExactminimumGo1.25.0 | PASS10groups/3.215s,compatibilityonly |
| Every execution |1000servedcycles/4000fakeIPCclosers/0injectedstorewrites |
| Port reuse diagnostic | normal-verified:rebind1000/0,listenerCloseCalls1000; race-verified:rebind1000/0,listenerCloseCalls1000; minimum-verified:rebind1000/0,listenerCloseCalls1000 |
| Source/test/gofmt/independentreview/diff/preservation | PASS; production/fixedEXEs unchanged |

Initial normal/race/minimum PASS logs retained. Review then required successful
accepted-connection Close and immediate listenerClose at Run return, not merely
method completion/eventual observation. Final verified stages reran allthree
suites on strengthened fixture; no skipped tests, retries or socket-reuse flags.
Port reuse diagnostic was separated BEFORE initial execution: TIME_WAIT/address
reservation does not imply retained owner. No OS root-cause/capacity/leak claim.
Actual Run/HTTP/underlyingClose are required gates; fakeIPC is not realSIDpipes,
native capture/physical cancellation, service/session0 or1000concurrenthosts.

Evidence root build/p7-host-lifecycle-soak has4beforecopies/all1378starting paths,
original candidate/pre-executionpolicy, adoptedtest, initial/final run.ps1 JSON/
results/metrics/independentreview/ownership/slice.patch. All1374other paths/HEAD/
emptyindex and BOTH fixed output hashes preserved. No build/extraEXE/dependency/
settings/data migration, physical provider/Android/Flutter, commit/push/stage/reset/
stash/deploy/release. Prior DEV150fullGo35/JS632/vet0/UI+AIrace/filteredminimum and
current357.799s idle31samples+6restart parity remain scoped; no redundant fullrepo/
race/JS/scan/build/soak rerun for a test-only addition. Rollback4matching docs+
this one newtest only, or selected later hunks. Next exact action: consolidate remaining automated risk dispositions from the
current source/evidence (R12/R13/R15/R16/R20/R21/R22 and R24 scan identity), then
prepare the final current-graph regression/race/actual MCP-child exit review after
source stabilization. Keep active-load/failure soak distinct from completed idle
soak. R23maximum fragmented race FAIL still needs verified supported mitigation;
do not alter verified tools/parser/experiments/quotas merely to pass. Held
identity/Android/WAN and physical/deployed validation require their existing
explicit decisions; no deferral or P7exit/P8/publicSDK/release approval inferred.
