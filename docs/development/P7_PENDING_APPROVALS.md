# P7 decisions and deferred integration requirements

## Latest repository decision - migration accepted; integration deferrals unchanged

14 December 2026. The maintainer accepts completed migration/README reservations/
localvalidation and authorizes the final reviewed LOCAL checkpoint, preserving
1832088/history. After checkpoint verification, P8 READ-ONLY planning is allowed;
implementation waits for plan approval. No push, remote settings or new policy/
dependency/device authority. [Checkpoint scope](REPOSITORY_MIGRATION_CHECKPOINT.md).
Android/legacyidentity/Nearby-WAN/ZIP/H:transfer/hardware/browser/deployed requirements
remain explicitly DEFERRED/UNRESOLVED/NOT RUN. Earlier repository/pending-review
statements below are historical and do not reopen scoped P7 or erase those risks.

## Current repository decision ? migration approved; integrations stay deferred

14 December 2026. Scoped P7 closure and the staged repository plan are approved.
The verified local checkpoint and migration implementation/validation are authorized;
nine private config files were separately approved for byte-preserved local-only
relocation and remain outside Git. See [current migration evidence](REPOSITORY_MIGRATION_ACCEPTANCE.md).
Earlier planning-only/closure-pending statements below are historical. Integration
proposals A/C and ZIP/hardware/browser/WAN/deployed requirements remain deferred
with their actual unresolved/NOT RUN status. No new identity, grant, SDK or risk
exception is implied. Remote push/settings, P8/public SDK/release remain held.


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


14 December 2026. The maintainer explicitly revised P7 to **Independent Windows
Headless Resource Core Readiness**. The existing Go1.26.12 is APPROVED for controlled
application builds/validation, retaining minimum1.25.0 and global Go. Earlier
evaluation-only questions are superseded by that explicit permission.

Android, legacy remote identity migration, WAN, physical hardware, browser and
deployed validation are DEFERRED integration requirements, not current P7 PASSes.
The proposals A/C below remain future integration decisions; no dependency/key/
data/backend/device change is authorized merely by this deferral. Proposal B ZIP
aggregate policy may be deferred only after independent Core isolation is proven.

The authorized Core checks and P7_INDEPENDENT_CORE_ACCEPTANCE.md are complete;
final scoped closure approval is now GRANTED. Desktop ZIP isolation is verified
and its aggregate policy remains DEFERRED integration work. Future integration
approvals A/C and physical/backend choices below remain pending for their own
milestones, not outstanding Core closure approvals. The current approval gate is
review of the repository restructuring plan; no source move/P8/SDK/release is authorized.
No historical failure or deferred integration has been marked PASS.

## Historical compiler proposal — now explicitly approved for controlled builds

Go1.26.12 evaluation passed the recorded full35-package normal/race, SDK, framing
stress, fuzz, vet and scoped advisory checks before the later archive fixes.
At that earlier proposal checkpoint, development binaries embedded Go1.27.5. Current controlled-build results are recorded in P7_INDEPENDENT_CORE_ACCEPTANCE.md. Automatic
approval review rejected selecting1.26.12 and overwriting both EXEs because the
earlier permission explicitly covered evaluation only; that build did not run.
No alternate/indirect execution of the rejected action is permitted.

The earlier explicit question asked to select the installed1.26.12 for project build/test
commands, verify current-source compatibility, rebuild only the same two fixed
paths, check notices/build info/scans and repeat live CLI/MCP/old-client parity.
Global/default Go, PATH, minimum1.25, dependencies and original1.27.5 failure
history stay unchanged. Notice renames were restored exactly to1.27.5 while that
question was pending. The new explicit instruction now permits a fresh controlled
build/validation epoch and matching1.26.12 notice origins; it does not turn the
earlier rejected/unexecuted command into executed evidence.

## A. Identity, permissions and Nearby/WAN cutover policy

Proposed implementation uses one authoritative authenticated trust/grant owner
per runtime, with existing guarded repositories behind that owner. It introduces
no new database or competing writable trust registry. Initial tests use generated
profiles/fake backends; production Firebase configuration and real user stores
are never a test target.

- Principal identity is issuer/namespace plus exact authenticated SPKI SHA256.
  ID, IP, name, route and old history are explicitly unverified metadata.
- A versioned record binds that principal to the resource, allowed operations,
  explicit consent scope/expiry, pairing generation and revocation generation.
  Sessions/incarnations and live observations are not restored from persistence.
- Existing ID/IP/name grants do not automatically promote or authorize migrated
  privileged operations. Fresh authenticated pairing and scoped local consent are
  required. This can remove automatic access from old clients until re-pairing;
  it is an intentional compatibility decision, not a silent migration.
- Keep old records/backups for attribution and rollback; never rewrite history
  as authenticated or grant a replacement key inherited privileges. Real-data
  migration is separately reviewed only after generated-copy tests pass.
- Bind each negotiated operation to the proven principal on the same authenticated
  connection, selected resource/action/request, session and generation through
  admission and completion. An authenticated hello followed by an unbound socket
  cannot authorize data/media. Existing metadata-only describe and four MCP
  tools remain compatible; new operation contracts need explicit negotiation.
- WAN local revoke denies immediately in RAM. Persist issuer/key/generation-bound
  tombstones and apply them before import/pair/admission/cache publication. A
  successful durable revoke must survive fresh sync/restart; failed persistence
  or partial remote deletion reports unconfirmed durability rather than success.
  Storage-fault startup fails closed; explicit fresh pairing/generation rules
  govern recovery. Preserve WAN chat/file-only policy.

Approval would permit the policy/schema/compatible adaptation implementation and
synthetic verification above, including the stated removal of legacy automatic
privileged authority. It would not authorize actual user-data migration, backend
rules/auth changes, real pairing, physical activation or new WAN resource export.
Android changes still require decision C. The real backend issuer/account and
selected test tenant must be supplied before actual WAN verification.

Acceptance: spoofed/reused claims, key replacement, corrupt/ambiguous/versioned
records, wrong issuer/scope, downgrade/replay, failed/uncertain writes, concurrent
revoke/late results, fresh-poll/restart re-import, explicit re-pair and zero
provider calls after denial. Existing headless/MCP/adapter/saved-read contracts
remain regression gates. Rollback only owned schema/adaptation hunks and generated
fixtures; never reset stores or silently dual-write old/new authorities.

## B. Desktop ZIP aggregate policy

| Proposed limit | Exact policy |
| --- | --- |
| Per file/compressed/expanded bytes | Preserve existing decimal10GB ceilings |
| Archive entries | 10,000 including directories, duplicates and empty entries |
| Encoded central directory | 4MiB actual metadata, checked before zip.NewReader |
| Concurrent data operations | 8 across HTTP/TCP/outgoing; separate control/chat availability |
| Concurrent archive owners | 2 within the data-operation budget |
| Managed transient reservation | 32GiB aggregate, attributed to actual affected volumes |
| Free-space headroom | 1GiB per affected volume, in addition to required reservation |

These are proposed input/admission policies, not measured capacity or hard process
RAM/CPU limits. Previously accepted large-metadata, overloaded, unknown-length or
low-space transfers may now be denied. No compression-ratio policy is proposed.

Use the existing TransferServer/composition as the single owner. Reserve before
HTTP multipart parsing and before creating outgoing/staging copies. Unknown
lengths require conservative reservation; include simultaneous compressed,
expanded, multipart and cross-volume publication copies. Borrow one operation's
lease through nested helpers. Keep reservations until actual close/delete/
publication; cleanup failure remains owned/faulted. Reconcile/quarantine only
identified managed staging at restart; never auto-delete committed user files.

Bound actual directory headers/ranges/metadata/ZIP64 on the same open file handle
before the standard ZIP reader allocates. Valid supported ZIP64/SFX/descriptors
remain covered. Malformed or ambiguous directory/count/range inconsistencies
are denied; do not silently preserve malformed compatibility or invent a parser
shortcut from advertised counts. Exact compatibility cases must be tested.

Approval would permit these quotas, strict preflight, one ledger and associated
failure/restart/HTTP/TCP/outgoing adaptation/tests. It would not authorize moving
or deleting real user files, changing AV/ACL settings, installing drivers or
claiming hostile-reparse/powerloss/deployed guarantees. Current narrow observed
symlink rejection does not close TOCTOU, ancestor or junction/reparse races.

Acceptance: exact/over limits, long metadata, ZIP64/SFX/count traps, duplicates,
unknown lengths, cross-volume/headroom/overflow accounting, concurrent receive/
send, cancellation/blocked close, disk-full, failed deletion and restart. No
provider I/O/standard reader/output creation on preflight denial; no retry/fallback.

## C. Narrow Android hold/dependency/profile decision

Supersede DEV-041/044 only for app-local strict-v1 identity/TLS implementation and
isolated tests with these exact aligned artifacts:

| Artifact | Published bytes | Published SHA256 |
| --- | ---: | --- |
| org.bouncycastle:bcpkix-jdk18on:1.87 | 1,381,169 | a44be2660d72ed88673372b8cc2d53a25a5aaf27122fb803ed93f07147536aa1 |
| org.bouncycastle:bcutil-jdk18on:1.87 | 804,361 | af46dd381553fdc466cd0c18f8bf2144c7dbcb7337eee3e16cab15e96613ddf0 |
| org.bouncycastle:bcprov-jdk18on:1.87 | 7,337,657 | 12d2d3dd82a9ec15e92ec7c7943ee64f6097c6dc12c07e984f1693b77565b9aa |

Published total9,523,187bytes (9.082MiB). Official checksum CSV and Maven checksum/
HEAD/POM metadata agree; JAR bodies are NOT downloaded/verified yet. After approval
verify exact bytes/SHA256/SHA512, safe ZIP paths/types, graph and licenses before
dependency admission. Proposed combined expanded-inspection ceiling128MiB;
artifacts plus ceiling137.083MiB, shared Gradle/transforms/APK cache growth separate.
Use one isolated evaluation root, record actual footprint and refuse unexpected
tool/dependency fetches. Primary evidence:
[publisher release](https://www.bouncycastle.org/resources/new-release-bouncy-castle-java-1-87/),
[publisher checksums](https://downloads.bouncycastle.org/java/docs/CHECKSUMS-1.87.csv),
[bcpkix](https://repo.maven.apache.org/maven2/org/bouncycastle/bcpkix-jdk18on/1.87/),
[bcutil](https://repo.maven.apache.org/maven2/org/bouncycastle/bcutil-jdk18on/1.87/),
[bcprov](https://repo.maven.apache.org/maven2/org/bouncycastle/bcprov-jdk18on/1.87/).

Use API29+ at the optional secure-profile boundary without raising the app minimum.
New explicitly provisioned namespaced AndroidKeyStore P256 key remains opaque;
certificate encoder uses native JCA SHA256withECDSA, exact digitalSignature KU/
both server+client EKUs/non-CA/self-signature. App-local key/trust managers retain
TLS1.3, ALPN nearmitra-nearby-control/1, exact pin/challenge/framing/cancellation.
Unsupported older APIs return unavailable. No global BC/TLS provider replacement,
bctls, private-key export, BLE permissions, downgrade or silent corrupt-key reset.

Approval would cover those artifacts, exact notices, bounded Android source/bridge
changes, JVM/opaque-key/DER/negative fixtures and isolated debug/release D8 packaging
tests with already installed verified tools. It would not authorize installing
apps, creating/deleting actual device aliases, using real keys, backend changes,
physical transports, public SDKs or release publication. Missing build tools need
a separate precise proposal rather than automatic SDK/AGP/JDK installation.
Existing AGP8.7.3/Gradle8.9/configured JDK17/target11 are retained; actual resolved
SDK/D8/MR-JAR/OEM behavior requires execution. Cached BC1.79 desktop proof and
public Go DER tests are not BC1.87 Android evidence.

## Resources and environment still required

- Named second peer machine/interface for actual LAN and DirectP2P trials.
- Selected Android API29+ device/OEM or runner after decision C; physical opaque
  KeyStore/OEM evidence is distinct from emulator mechanics.
- Selected camera/microphone/speakers, scale/serial/BLE/USB/NFC device or supported
  gateway and exact operation; grouped synchronization needs multiple endpoints
  and measured timing reference. Tool presence is not communication/consent.
- Approved disposable Windows/Android installed test targets and bounded
  first-start/restart/compatibility scope; no release or existing-user migration.
- Named test backend/issuer/tenant/rules for actual WAN trust/revocation tests;
  production Firebase and private settings remain excluded.
- Restore the required browser tool connection. Eight real-browser mock scenarios
  are prepared; execution failed before JavaScript with missing sandboxPolicy.
  No browser PASS or native capture proof is claimed, and no unsupported fallback
  is used. Fixture/script syntax checks alone are not browser validation.
- H: publication AccessDenied remains a recorded environment/storage issue.
  Current C: tests do not erase it; no production retry/AV/ACL workaround applied.

Before actual activation, agree selected resources, duration, payload retention,
allowed operation and stop/cleanup evidence. No physical or deployed case is
marked PASS until executed. These holds remain open in the deferred integration
milestones; they do not reopen the accepted independent Core scope or authorize P8.
