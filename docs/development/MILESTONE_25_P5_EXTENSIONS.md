# P5 - Validated extensions and configured providers

Updated 11 December 2026. **P5 source/automated and same-PC gate PASS.** Registration, configured providers, runtime containment and production cached composite are complete within the documented scope. Earlier checkpoint sections below are historical; the final closure section is authoritative. P4 remains complete within its documented source/automated gate; its native/race/physical debts still gate P7. Windows-only; Flutter excluded by maintainer. No dependency, UI redesign or public SDK. Maintainer-requested checkpoint 563212c was pushed to origin/develop before this increment; subsequent changes remain uncommitted.

## Implemented

The existing v1 manifest DTO, validation and detached copying now live in portable `resource.ExtensionManifest`, `ValidateExtensionManifest` and `CloneExtensionManifest`. `extensions.Manifest` remains an alias and `ValidateManifest` remains its compatible entry point. Exact fields/order/error messages/limits and nil versus empty slices are preserved. Validation does not reserve a global namespace or grant access.

A private immutable `adapterCatalog` replaces the repeated fixed-list lookup and identity/source switches. It validates compiled registrations, bounds them to32entries and16KiB of metadata each, rejects duplicate extension/operation namespaces and invalid recipes, preserves order, and returns detached data. Scalar identity/source lookups avoid unnecessary manifest copies. Actual server construction, saved-config/pairing validation, typed observation scope and transport consumers use this catalog through their existing facades. Default approval still contains exactly temperature then Lab Job; the bundled simulator is unchanged.

Unknown operations no longer fall through to a temperature identity/source. They fail before direct transport connections, and an empty expected identity cannot satisfy the private transport binding. Existing endpoint/pin checks, TLS, one-time secret, grant scope, three-second timeout, retained provider worker, revoke generation and stale-result behavior remain authoritative. Registration metadata never runs a provider or creates a grant. One existing desktop pairing slot remains.

## Verification

| Check | Result |
| --- | --- |
| New focused contracts | PASS8portable manifest groups and9catalog groups, including malformed/bounded metadata, exact v1 JSON/errors, namespace-local semantics, copy isolation, cosmetic compatibility and unknown-before-I/O |
| Existing compatibility | Fixed namespace, snapshots, zero/Job absence, protected storage, temp/Job pairing/read/revoke and cached Workspace regressions PASS; existing tests/goldens unchanged |
| Full Windows Go | PASS25tested packages/88.809s. Final transport guards were then verified on current source in6affected packages/33.675s: resource/extensions/adapterhost/UI/MCP/root |
| Portability/vet | PASS Linuxamd64 production resource compile/2.576s (library cache only, no executable or Linux runtime test); portable import guard; resource+extensions vet |
| Review | Independent manifest/copy and catalog/transport reviews PASS; empty-binding review finding fixed and covered |
| JavaScript/Flutter | NOT RERUN: browser assets unchanged; prior592JS remains historical. Flutter explicitly NOT RUN |
| Desktop/MCP binaries/live | NOT RUN for this internal Go slice; existing two P4 outputs untouched. Full Go compiled Windows composition and current MCP schema regressions passed. No claim that old EXEs contain P5 |
| Physical/deployed | NOT RUN; only temporary files, injected repositories and local HTTP/TLS fixtures |

No new raw payload/endpoint/credential fields are exported. No real sensor request, model operation or device activation. Existing six native vet warnings/race/minimum-toolchain debt is unchanged and not waived.

## Registration slice files and rollback

Changed: extensions `contract.go`, `adapter.go`, `adapter_catalog.go` (new), `adapter_catalog_test.go` (new), `adapter_transport.go`, `external_protocol.go`, `external_server.go`, `snapshot_copy.go`; resource `extension_manifest.go`/`extension_manifest_test.go` (new); same three development records and this phase report.14paths:9beforecopies/5new files. Evidence at repository-root `build/p5-registration-baseline`:930starting-file baseline, exact commands, tests/reviews, ownership hashes and scoped rollback.

Rollback only this slice after draining adapter reads. Verify after-hashes, restore its9beforecopies and remove only its5unchanged new files. Do not reset mixed `external_server.go` or development files to HEAD: they include P4/P3 work. No persisted identity/grant format changed; do not restore settings or credentials.

## Configured HTTP provider - second slice PASS

Actual path: existing `cmd/nearmitra-simulator` factory -> shared `adapterhost.Run`
`--http-profile` -> strict local file/profile parser -> private server catalog ->
existing TLS pair/read/revoke -> retained provider worker -> fixed upstream GET ->
typed number. No second transport, listener protocol, dependency or public SDK.

The8required profile fields are version/ID/name/unit/endpoint/value_path/simulated/
enabled.4KiB configuration and body,8KiB response headers,3s total read/body bound;
strict UTF8/duplicate keys/exact case-sensitive fields/depth16/members128/nodes512.
Literal private/loopback IPv4 HTTP(S), no DNS/proxy/redirect/credentials/query;
HTTPS has normal certificate verification/TLS1.3 minimum. Only a selected finite
float64 returns; zero is valid, missing/null/error returns no prior value. No
startup/pairing/metadata read or extra audio/data storage.

The full canonical configuration digest binds operation/source to endpoint, unit,
mapping and provenance. A different configuration rejects the old grant before
upstream access. Profiles are immutable per process: file edits require restart;
disable is not revoke, and restoring an original non-revoked scope can restore its
original grant. Existing authenticated revoke/generation/cleanup remains unchanged.
An explicit identity directory prevents implicit default-profile reuse; operators
must choose dedicated directories. Existing `adapter.<SPKI>` unverified discovery
format is reused, with no new peer identity claim. Announcement names retain80byte
limit; shorter existing --name override/manual pairing for longer profile names.

**Desktop approval remains deliberately unchanged:** custom profiles cannot yet be
paired/read in Extension Center, Workspace, Agent or MCP. A server-only local
factory is not a remote registration/grant. Default desktop still accepts exactly
temp/Job. No observation or credential format/migration changed. HTTP reports do
not establish upstream authentication, measurement time/stability or verification;
`configured_http_report`/adapter read time and declared simulated/unit are explicit.

| Second-slice check | Result |
| --- | --- |
| Provider/factory/session fixtures | PASS13provider groups/68subcases,5actual server-session groups,3actual factory groups,1existing discovery-format integration group |
| Security/lifecycle | PASS duplicate/case-alias/invalidUTF8, size/depth/nodes, finitezero, failuresafter-success, redirects/TLS, header/body cancellation/3s bound, changed scope, separate keys/grants, revoke/late result/retained capacity; semantic mutation rejected before identity I/O |
| Broad/final regressions | PASS fullWindowsGo26tested packages/121.857s, then final8affected packages/43.030s after discovery-prefix fix. Optional built-host tests separately executed; no claimed new fullJS/Flutter run |
| Vet | Resource/extensions vet PASS; earlier6native full-vet findings/race/minimumtoolchain gates unchanged |
| Built standalone host | PASS existing `build/external-extensions/NearMitra-Simulator.exe` overwritten, zero newEXE paths. Final SHA21CCBFD3D8610F9CD2C0838C6FEBE7C6F89224A48F867362619F12B34AFB80CA; desktop/MCP binaries untouched |
| Actual current-source same-PC | PASS2opt-in built-host groups/3.239s: sequential temperature22.5degC/humidity60percent, separate keys/grants, exactly2upstreamGETs; startup/pair/metadata/denied/revoked0. Missing identity-dir and disabled launches fail before identity creation |
| Real/LAN/UI | NOT RUN physical sensors/two-machineLAN/DirectP2P/desktop custom-profile UI/MCP; no media activation. Direct simultaneous server-owner fixtures are not concurrent desktop support |

Independent source review and root final review PASS. Raw malformed UTF8 and
case-alias findings fixed. Initial adapter.http namespace conflicted with existing
discovery validation; resolved to the existing generic adapter namespace and
verified through actual factory -> existing candidate parser without authority.
EarlierC5build evidence is historical; final21CCsame-path build/live PASS. Test
processes were owned/hidden/closed; bootstrap/grant values stayed in memory.

Second-slice files: extensions `adapter.go`, `adapter_catalog.go`,
`external_server.go`, `external_read_session.go`; shared `adapterhost/host.go`;
existing simulator/Lab command factories; new `http_profile.go`,
`http_profile_windows.go`, `http_profile_test.go`, `http_profile_session_test.go`,
simulator `profile_test.go`/`profile_live_test.go`, network
`http_profile_announcement_test.go`;2disabled example JSON profiles;
`EXTERNAL_EXTENSIONS.md` append plus this report/three development records.
21paths/12beforecopies/9new. Root `build/p5-http-profile-baseline` holds935starting
file hashes, exact commands/reviews/current-build evidence and ownership. Rollback
only verified current-slice paths after draining providers; restore12beforecopies,
remove9matching new files, rebuild the same existing simulator output. No binary
backup copies/user settings/grant migration. Preserve earlier registration/P4/P3.

## Previous next-work checkpoint (superseded by the desktop increment below)

1. Explicit **local desktop profile approval** and matching registered client
policy, rather than accepting a remote manifest or discovery automatically. Keep
old default/single saved slot/grant behavior and cached-only MCP/Agent. Address
client numeric presence currently keyed to temperature and generic provenance
before exposing custom values; bind local approved profile digest and exact grant.
2. Review any existing-user durable profile/grant change concretely before edits.
Two independent test managers do not prove multiple simultaneous desktop slots.
3. Provider/composite dependency DAG, independent member permissions, required/
optional failure, crash/disable/revoke/backpressure/isolation conformance gates.
4. WholeP5 current desktop/UI/API/IPC/MCP/profile lifecycle gate before completion.
P6 headless follows; new dynamic UI only after P7, public SDKs/docs last.


## Trusted desktop HTTP profiles - 11 December: PASS

Explicit repeated `--external-http-profile <local-file>` flags build one immutable
catalog before desktop providers start and before saved access is loaded. The
same installed factory derives the exact canonical operation hash used by the
adapter. Thirty profiles plus the two default operations are bounded and checked
for namespace collisions. Disabled/invalid/changed profiles fail closed. Existing
instances reject new flags instead of silently ignoring them. No file watcher,
remote manifest registration, new transport, permission or persistent format.

The existing Extension Center selector obtains safe display metadata only via
`GET /api/extensions/external?catalog=1`. Fingerprint verification, one-time secret
and explicit approval still gate pairing; Test Connection only reads metadata;
Read configured sensor performs one authenticated read. The normal GET and every
POST retain exactly `version`, `extension`, `error`. A full-suite regression found
the initially unconditional fourth field; this was corrected, keeping the strict
Go contract tests unchanged. Two existing browser tests update only their passive
GET URL expectations. New tests ensure a POST with the query still has three keys.

The same immutable catalog supplies request/transport binding, protected v1 scope
validation and exact observation source/type/unit/simulated declaration. Missing
or null numeric values cannot become zero; zero is valid. A different profile
under the same key clears the old observation and receipt time. Failure keeps
only stale history. Cancel/remove/busy and late completion reuse existing owners.
Workspace, Agent context and all four MCP tools keep their saved-only contracts;
Agent fresh-read approval remains Job-only. No upstream URL, local path, mapping,
credential, grant or raw provider body enters these shared observations.

| Gate | Evidence |
| --- | --- |
| New automated cases | PASS 17 Go groups across catalog, manager/security, root options and UI; four new browser groups. Actual pinned TLS, temporary DPAPI/local files and fake upstreams |
| Security/compatibility | PASS zero/missing/null, exact source/provenance/unit/operation, wrong key before HTTP, revoke/cancel/late result, stale failure, same-key scope replacement, exact-scope restart, absent/changed/disabled profile and unchanged old v1 contracts |
| Full Windows Go | PASS `go test -p 1 -count=1 ./...`: 26 tested packages, 103.860s; previous response-contract failure retained in evidence |
| JavaScript | PASS 596 tests across 49 CJS files, 3.009s; all no-activation and old temperature/Job assertions retained |
| Static checks | PASS resource/extensions vet, gofmt, independent client/manager/UI/compatibility reviews and `git diff --check`; existing full native-vet/race debt is not waived |
| Desktop build | PASS 1.600s, overwrite existing `build/current/NearMitra.exe`; SHA256 `0CEC10625DE387E253B522E3140913A7F0FA71DD7D83E4412CEAC985D3D4D8FD`; zero new EXE paths |
| Actual same-PC path | PASS two independent adapter processes using the existing simulator EXE; current desktop flags/API -> saved Workspace -> same-user IPC -> existing stdio MCP and Agent context |
| Actual readings | SIMULATED 22.5 degC and 60 percent, sequential single-slot approvals; exactly one upstream GET each. Five repeated Workspace, MCP and Agent-context reads per profile add zero GETs; startup/pair/metadata also add zero |
| MCP compatibility | Four exact tool schema goldens, saved-value/time parity, Remove hides the reading, desktop closed reports unavailable, clean MCP EOF; unchanged MCP EXE |
| Served UI assets | Both changed JS assets match current source hashes. Browser DOM behavior tested in VM; actual built GUI rendering NOT RUN |
| Cleanup | All owned children closed and upstream servers stopped. Original synthetic source fixtures unchanged. Owned desktop termination tested; graceful tray shutdown NOT RUN |
| Excluded/unverified | Flutter NOT RUN by maintainer; physical sensors, real media, two-machine LAN/Direct P2P, deployed builds and minimum-Go/race/native validation NOT RUN or previously BLOCKED as documented |

Exact changed files for this increment (30 paths):

- `internal/extensions/{adapter_catalog,adapter,adapter_transport,external_protocol,http_profile_windows,external_manager,manager,access_guarded_windows}.go`;
- new `internal/extensions/{local_adapter_catalog,local_adapter_catalog_test,local_profile_manager_test,local_profile_security_test}.go`;
- `main.go`, new `external_profiles.go` and `external_profiles_test.go`;
- `internal/ui/{extensions,external_extensions,server,launcher}.go`, new `local_profile_ui_test.go`;
- `internal/ui/web/{extension-center,resource-workspace}.js`, new `local-http-profiles.test.cjs`, and only URL assertions in `extension-center.test.cjs`/`external-extensions.test.cjs`;
- `EXTERNAL_EXTENSIONS.md`, this phase report and the three development records.

The maintainer's separate Execution Plan edit is preserved byte-for-byte and is
not part of this implementation. Git checkpoint `563212c` was pushed on explicit
request before this increment; none of the new increment has been committed/pushed.

Rollback: stop only owned test/provider processes, verify current hashes against
root `build/p5-client-profile-baseline`, restore its 22 exact beforecopies and
remove only its eight matching new files. Preserve the maintainer plan edit and
later changes; never reset the whole repository. Rebuild the same desktop output
from restored source. The v1 record layout is unchanged, but old builds cannot
use custom operations. Remove access with the matching profile loaded before a
real downgrade; missing/changed configuration intentionally leaves unsupported
saved access untouched. Removing a flag is not remote or durable revocation.

P5 remains IN_PROGRESS. Next: bounded provider crash/backpressure/isolation and
composite dependency/permission conformance, then the phase closure gate. No
simultaneous desktop multi-grant, full sandbox, hardware or GUI-render claim.


## Provider I/O, backpressure and shutdown - 11 December: PASS

Actual adapter requests now decode pairing bodies and write detached HTTP replies
outside the state mutex. Attempt ordinals preserve the eight-try/code-consumption
rules under concurrency. Known cancellation/Stop suppresses the accepted token reply.
An already-started Save can still commit: RAM and the consumed code then match
disk, without rollback or another write; no token/manifest/operation is returned.
This is not proof that the durable grant was erased; explicit recovery may be needed.
Response composition is the authorization boundary: revoke cannot retract bytes
already composed/delivered. Desktop cancellation still discards its late results.

Optional statistics use one worker/one coalesced pending snapshot, outside state
ownership; panic/Goexit disables that sink. `Counts()` remains authoritative and
exact. Without --stats-file no observer worker is created. Runtime Close blocks
new admission immediately, cancels reads and waits for actual read/observer
completion within the caller context. Timeout reports uncertainty and retains
ownership; stopping does not modify durable grants or identities.

The actual standalone host bounds accepted TCP connections to64 before TLS,
retains slots through underlying close and uses a shared two-second drain budget
for HTTP/provider/discovery. Forced HTTP close also runs in one retained worker:
review found net/http.Close can block on ConnState/TLS cleanup. Its barrier test
proves the caller returns pending and later release permits real port reuse.
Confirmed cleanup faults have a separate static error from deadline uncertainty.

| Validation | Result |
| --- | --- |
| New focused tests | PASS31 groups: HTTP9, observer/runtime5, host11, composite conformance6. Bounded blocked bodies/writers/callbacks, one-use pairing, revocation, provider panic, exact counters, cancellation and honest shutdown |
| Regression | Full Windows Go26 packages PASS110.730s, then final9affected packages PASS33.805s after force-close correction and final5affected PASS29.432s after pairing-save guard; JS596/49files PASS3.417s; affected vet/format/diff/reviews PASS |
| Current standalone | Same existing simulator EXE overwritten, SHA 4FCC7CFFDA47BB476D63B372CC21995574768DB08AE5402EBBCBC3D629052B7D; final build1.433s, opt-in built-host cases PASS3.258s; zero new EXE paths |
| Actual saved consumers | Current host plus unchanged prior desktop/MCP: SIMULATED22.5degC/60percent, exactly2upstream reads; startup/metadata and repeated Workspace/Agent/MCP add0; four tool schemas/Remove/closed desktop/EOF PASS. All owned children closed |
| Composite contract | Test-only max8nodes/16edges; invalid/cyclic/missing dependencies before I/O, independent pinned grants, diamond dedup, required/optional failures, replacement/revoke/disable/cancel/backpressure/panic cases. Not production graph execution or an atomic multi-read transaction |
| Not established | Full sandbox, fresh multi-grant composition, physical sensors/LAN/Direct P2P, deployed builds, GUI rendering, graceful desktop tray exit, P7 native/race/minimum-toolchain readiness |

Exact17runtime paths: existing `extensions/external_server.go`,
`external_read_session.go`, `adapterhost/host.go`; new
`extensions/adapter_observer.go`, `adapter_runtime.go`, `adapter_runtime_test.go`,
`adapter_http_test.go`, `composite_conformance_test.go`;
`adapterhost/bounded_listener.go`/test and `host_runtime.go`/test; plus the same
five phase/development/operator documents. Root `build/p5-runtime-baseline`
contains8beforecopies,9new-file hashes, preserved952-file baseline and evidence.
Rollback only these verified hunks/files after draining owned work; restore the
8beforecopies/remove9matching new files and rebuild the same simulator output.
Preserve the prior client increment and maintainer plan edit; never reset Git.

P5 remains IN_PROGRESS: implement the first useful bounded production composite
consumer and dependency lifecycle before the closure gate. Fresh multi-adapter
composition cannot inherit permissions or replace the existing single saved slot.

## Production cached composite and P5 closure - 11 December: PASS

**P5 source/automated and same-PC acceptance gates are complete.** Registration,
configured HTTP providers, retained programmable-provider runtime and a production
bounded composite now have actual consumers. This closes P5 within the supported
scope below; it does not close the separate P2 Android hold or P7 platform gates.

The production path is `main.parseExternalProfileOptions` ->
`extensions.LoadLocalAdapterCatalog` -> existing Extension Center catalog/pinned
pairing -> `ExternalManager.Read` -> existing `AdapterServer` retained worker ->
`cachedCompositeProvider.ReadCached` -> injected same-user Workspace IPC reader ->
portable `resource.CompositePlan.Evaluate` -> original-source-time response ->
authoritative saved extension observation -> Workspace/Agent/existing MCP tool.
The resource domain has no platform, IPC, UI or MCP dependency.

The disabled example `examples/composites/saved-temperature.json` declares an
installed, immutable v1 graph. Strict JSON/local-file limits are 4 KiB, eight nodes,
16 edges, one saved bundled simulated-temperature source, and 30 combined custom
profiles plus two defaults. Only identity, Celsius/Fahrenheit conversion and mean
processors are installed; every node must reach the output, units must agree, and
cycles, missing/duplicate references, unknown operators and nonfinite values fail.
Evaluation memoizes each dependency once. No expressions, plugin code loading,
network mapping, fresh leaf reads, new permission or additional desktop grant slot.

The profile digest binds the operation and source. Host and desktop must load the
same enabled copy explicitly, in dedicated adapter identity storage. The cached
profile is loopback-only at host, pairing, protected-store and direct-transport
boundaries; loopback alone supplies no authorization. Existing verified TLS pin,
one-time secret and explicit scoped approval still apply. Missing/changed profiles
fail closed without overwriting saved access. Existing temperature/Job contracts,
HTTP-profile flags, MCP tools and v1 DPAPI record layout are unchanged.

The provider reads the saved Workspace twice, with bounded cancellable one-second
queries, and validates the exact source/provenance/value/time. Desktop-owned source
revision is checked before and after the authorized derived read. Disable, source
retry/replacement, expiry, Remove and late completion invalidate derived eligibility.
The independent source is not enabled, refreshed or revoked by the composite.
Original source time survives the private worker; a new receipt does not renew it.
Source age must be nonnegative and less than 60 seconds (exactly 60s and any future
time reject). This stricter same-PC rule does not change existing remote-clock rules
for temperature/Job/HTTP profiles. Failure retains visibly stale history, never a
new zero. Zero is a valid successful numeric value.

| Closure check | Result and evidence |
| --- | --- |
| Focused contracts | PASS pure graph, strict parser/copy/hash, source scope, actual factory/IPC, generation, age, cancellation, revoke and TLS binding tests. Actual named-pipe factory case ran without skip. Test-only multi-grant DAG conformance remains explicitly test-only |
| Full regression | PASS Windows `go test -p 1 -count=1 ./...`: 26 tested packages, 116.289s. Final nine affected packages passed again in 40.456s after aligning all cached future-time guards; only final gofmt normalization followed, then the same outputs were rebuilt and the built UI/MCP flow passed again |
| JavaScript | PASS 601 tests, 50 files, 3.626s; old HTTP/Job controls and no-activation assertions retained |
| Static/review | PASS final resource/extensions/adapterhost vet, formatting and diff checks. Independent domain, factory, integration and consumer-security reviews; final root review covers subsequent strict future-time alignment |
| Existing configured host | PASS current simulator EXE: two distinct HTTP profiles, separate keys/units/grants, exactly two upstream requests, zero metadata/disabled/denied/revoked requests; opt-in test package 1.365s (whole command 20.422s) |
| Actual built UI | PASS isolated local Edge rendered real current desktop assets; four screenshots: unavailable source, fresh derived result, Workspace and stale result after source Disable. In-app browser bootstrap was blocked by tooling; first Edge QA attempt timed out with synthetic browser environment, preserved as failed evidence. Browser OS environment correction with its own temporary user-data directory passed; production source was not changed for QA |
| Actual values/consumers | PASS SIMULATED 22.5 degC -> 72.5 degF; two explicit source tests/two derived reads across two generations. Five Workspace + five Agent-context + five stdio MCP reads add zero adapter requests; original source time identical in saved API/IPC/MCP/Agent |
| Permission/lifecycle | PASS absent/disabled source sends zero derived requests; Disable immediately makes history stale and removes current Agent value; re-enable/new source requires another explicit derived Read; Remove hides derived data and preserves source |
| MCP compatibility | PASS all four exact tools-list schema goldens, saved observation parity, desktop-closed unavailable and clean EOF; no new tool/route/field required |
| Builds/storage | PASS overwrite only the same existing desktop, MCP and simulator output paths; zero new EXE paths. SHA256 hashes in `build-current.json`; no dependencies, Flutter, physical activation, real settings, commits or push |
| Cleanup/preservation | PASS all owned children closed; synthetic source fixtures unchanged. Ownership manifest preserves all 939 unrelated files from the 961-file starting baseline, including prior P5 edits and maintainer Execution Plan edit |
| Separate validation debt | Full native vet still FAIL at six existing unsafe-pointer warnings; race BLOCKED by compiler/CGO environment. Minimum-Go, physical resources, deployed builds, two-machine LAN/Direct P2P and graceful desktop tray exit NOT RUN. None waived by P5 |

Cached derivation is an adapter-reported simulated result, not independent proof of
computation. Pinning proves possession of the approved key, not program attestation.
Same-user IPC is not an application sandbox; an uncooperative provider may remain
in its retained slot after timeout. Serialized durable storage may still delay its
owner. Fresh multi-adapter composition needs separately reviewed multiple-grant and
delegation semantics; this supported cache-only graph does not introduce them.
No advanced extension, public SDK or dynamic UI framework was added.

**Final increment ownership: 36 paths (22 exact beforecopies and 14 new files).**
Existing code: `main.go`, `external_profiles.go`, `cmd/nearmitra-{simulator,lab-adapter}/main.go`,
`internal/adapterhost/host.go`, extensions `adapter_catalog.go`, `local_adapter_catalog.go`,
`http_profile_windows.go`, `adapter.go`, `external_read_session.go`, `external_server.go`,
`external_manager.go`, `external_protocol.go`, `access_guarded_windows.go`, `manager.go`,
and web `extension-center.js`/`resource-workspace.js`. The five existing documents are
this report, `EXTERNAL_EXTENSIONS.md` and the three development records.
New: resource `composite.go`/test; extensions `cached_composite.go`, `_windows.go`,
`_test.go`, `_lifecycle_test.go`, `_security_test.go`, `cached_dependency.go`;
adapterhost `cached_workspace_windows.go`/test; root `external_composite_profiles_test.go`;
simulator `composite_profile_test.go`; web `local-composites.test.cjs`; disabled example JSON.
Exact paths, before/after hashes, focused patch, preservation and evidence are in
repository-root `build/p5-composite-baseline/{ownership,preservation,completion}.json`.
No earlier uncommitted P5 work or maintainer edit is attributed to this increment.

**Isolated rollback:** stop/drain only owned test/provider processes. Check every
owned current hash against `ownership.json`; stop if any later edit differs. Restore
only its 22 verified `before/<module-relative-path>` files and remove only its 14
unchanged new paths; preserve all other files and the index. Do not reset to HEAD.
Rebuild only the same outputs if rollback binaries are needed. Before a real downgrade,
Remove access with the exact profile loaded (or explicitly reset adapter access);
removing a flag/file is not durable revocation. The six-field v1 record remains
compatible, but old builds do not support this custom operation. No real grant was
created or migrated by these isolated tests.

**Next authorized phase:** P6 headless lifecycle/CLI. First trace current root and
tray ownership, then implement one root-context startup/rollback/shutdown seam with
existing clients and snapshot IPC preserved. No second registry or daemon; no
browser/media consent bypass. P7 must pass before the new dynamic UI starts.
