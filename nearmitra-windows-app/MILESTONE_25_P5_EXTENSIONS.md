# P5 - Validated extensions and configured providers

Updated10December2026. **IN_PROGRESS. Registration and standalone configured HTTP-provider slices PASS.** P4 remains complete within its documented source/automated gate; its native/race/physical debts still gate P7. Windows-only; Flutter excluded by maintainer. No dependency, commit/push, UI redesign or public SDK.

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

## Next authorized work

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
