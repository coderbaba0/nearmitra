# P6 - Headless runtime and CLI

Updated 12 December 2026. **P6 SOURCE/SYNTHETIC EXIT PASS. Eighteen scoped slices; P7 core readiness is not passed.**
P5 source/same-PC gate remains complete. Windows-only; Flutter excluded by maintainer.
No dependencies, new UI, Nearby/MCP/durable-grant changes, real settings, commit or push.
The fourth slice adds a separately versioned internal local command contract.
Latest result and remaining work below supersede historical next-step entries.

## Resource-only headless mode and scoped CLI - fourth slice PASS

`main --headless -> NewResourceHost -> existing Manager/Workspace -> startLocalServices`
branches **before config.Get, chat, discovery, transfer, WAN and IoT initialization**.
It starts the existing loopback HTTP/current-user snapshot listeners, without tray,
browser, model, subnet scan, scheduler or native capture. Same immutable local
catalog, protected extension stores, state owners and four MCP tools are reused.
Malformed runtime flags fail before startup instead of falling through to desktop.
An ordinary launch detects an existing headless host without opening a browser.

This is a per-user resource-only composition, not session-0/Windows service support.
Composition still lives in internal/ui to reuse authority/hosts; domain packages
remain independent. It does not host phone/scale/media/model operations. Those
facilities report unavailable/unknown, and unsupported routes never dispatch nil
legacy handlers. Scale configuration is not inspected. No historic active capture
or saved live observation is reconstructed at restart. Pairing/grants may load;
that alone performs no source read.

The CLI attaches through the existing SID-verified bootstrap, one-use ticket and
POST /api/local/session, with strict optional purpose `command`. This purpose has
a nonrenewing30s session and access only to canonical POST /api/runtime/v1/command.
Caller-only detach runs on success/failure with a separate500ms budget; browser
v1/8h sessions remain compatible. SID authority is not application attestation.
The client has an8s total budget, no proxy/redirects/automatic source retries,
and never auto-starts a desktop. Ctrl+C is cancellation-aware; native console
interrupt delivery was NOT RUN. Forced process termination cannot guarantee detach;
the short session still expires.

Command v1 allows only status, read_cached, read_selected, revoke_selected, shutdown
and internal detach. Request4KiB, response32KiB, strict exact fields/types/duplicates/
EOF, random64hex IDs and a64-entry one-minute mutation fence. Capacity denies rather
than queueing. This is bounded duplicate protection, not durable exactly-once execution.
Shutdown acknowledges a request, not cleanup completion. Encoding/oversize responses
produce a static bounded503 before success headers; no raw provider body is returned.

Fresh read/revoke require the complete OperationRef, ephemeral manager incarnation
and pairing generation, checked inside the same ExternalManager mutex that admits
or removes access. Restart/replacement/same-key ABA invalidate old selections.
Existing grant and pinned TLS still revalidate identity. Fresh Lab Job commands
return approval_required without consuming an approval or sending a source request;
use the existing desktop consent flow. Headless legacy unbound external test/read/
remove routes are unavailable even to a browser session. Explicit fingerprint/secret
pairing and compiled simulator setup remain local compatibility paths. No credentials,
configured endpoints, raw media or generic command/path runner enter CLI/MCP output.

| Gate | Current evidence |
| --- | --- |
| Focused security/lifecycle | PASS8 selection,6 authority/session,8 strict-contract,11 command/headless,4 CLI,2 independent CLI-review,1 response-bound groups (40groups total); synthetic/in-memory/temp-file providers only. Includes replacement/ABA/reconstructed owner, pending late read/revoke, no-UI Job denial, no provider work on cache/invalid input,128 sequential authority sessions and130 two-client HTTP exchanges with detach |
| Windows Go | PASS `go test -p 1 -count=1 -timeout 90s ./...`:27tested packages/120.684s. Final reviewed-source ui/audioipc/MCP/root rerun PASS13.472s after parser/cancellation/status/drain corrections. Final command/headless/response rerun PASS0.221s after selected-revoke acknowledgment wording review; final fixed binaries rerun below |
| JavaScript | PASS601 tests/50files/3.328s (runner3.457s); existing suites unchanged. One first runner invocation was blocked by PowerShell execution policy, then the same local script ran successfully with process-only Bypass; no machine policy changed |
| Static/review | Independent target/auth and CLI/lifecycle reviews PASS after fixes. gofmt/diff/preservation PASS. Fullvet FAIL same6 native unsafe-pointer warnings; race remains BLOCKED by existing compiler/CGO environment; minimumGo1.23 NOT RUN (installed1.27) |
| Current binaries | PASS overwrite existing build/current/NearMitra.exe only (AB0C7DF5...E2ABED); MCP rebuild hash unchanged E57AA056...2DAFE; existing simulator D0547A09...1425E unchanged. Zero new EXE paths |
| Actual headless/stdio | PASS same-PC explicit pinned pairing/read: SIMULATED22.5degC;12 commands from two concurrent CLI clients +6 MCP saved reads add0adapterrequests. Revoke succeeds, old selection denied before any new request; four-tool schema golden unchanged. Same-profile restart reloads the grant with a new selection incarnation, restores no live observation and sends0automatic source requests; old selection denied and one explicit read succeeds after restart (2explicit reads total) Invalid synthetic config/WAN/schedule sentinels unmodified; core starts without inspecting/executing them. Graceful command shutdown -> actual owned process exit0; ports close, MCP reports unavailable; MCP EOF exit0 |
| Short idle observation | PASS30s sampled window:15,921,152-15,941,632 working-set bytes;50,659,328-50,692,096 private bytes;183-184 handles;8-9 threads; sampled CPU counter0.03125->0.046875s (+0.015625s). One loopback43880 TCP listener,0 UDP,0 main window. Six paired concurrent CLI measurements29.05-52.63ms (includes process startup; not latency SLA/percentiles). This is not a long soak or leak proof |
| Existing desktop | PASS current embedded UI screenshots and P5 source22.5degC -> saved72.5degF with original source time;2 source/2 derived reads,5 Workspace+5 Agent+5 MCP saved reads add0requests. Disable/re-enable/remove, same4-tool schema, closed desktop and EOF pass. This uses unchanged legacy desktop startup/discovery; it is not the headless no-network composition. Desktop fixture termination is owned process termination, not proof of graceful legacy provider drain |
| Cleanup/preservation | All owned test processes closed.12beforecopies+14newfiles =26owned paths;975unrelated starting files preserved, including P5 and maintainer plan; HEAD563212c/index unchanged. Browser skill bootstrap remains blocked by missing sandboxPolicy metadata; reviewed isolated existing Edge harness supplied UI evidence |
| NOT RUN | Long soak/restart loop, native Ctrl+C, actual packaged tray Exit/full legacy provider join, physical media/phone/scale, real Ollama, deployed builds, two-machineLAN/DirectP2P and minimum toolchain. Flutter deliberately excluded |

Evidence root: repository `build/p6-resource-mode-baseline`. Includes exact test
commands/environment/results, source reviews/fixes, before/after ownership/scoped
patch, live-headless-evidence.json, live-composite-evidence.json and4screenshots.
Original shared-cache/runner denials remain recorded separately from passing reruns.

### Local launch and commands

From nearmitra-windows-app, use the existing console test executable. Pair the
desired adapter through the desktop's existing approval UI first, Exit that app,
then start headless with the same user/profile and explicit custom profiles if used.
The same per-user local host prevents a second desktop/headless process attaching
new startup profiles. No automatic desktop replacement or setting migration occurs.

```powershell
# First console; Ctrl+C requests cancellation, or use shutdown in another console.
& .\build\current\NearMitra.exe --headless

# Second console; these never start a provider read.
$runtimeExe = (Resolve-Path .\build\current\NearMitra.exe).Path
& $runtimeExe --runtime-command status
& $runtimeExe --runtime-command read_cached

# Review the selected operation/identity, then explicitly read or revoke it.
$view = & $runtimeExe --runtime-command status | ConvertFrom-Json
$selectionJSON = $view.selection | ConvertTo-Json -Depth 8 -Compress
$selection = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($selectionJSON)).TrimEnd('=').Replace('+','-').Replace('/','_')
& $runtimeExe --runtime-command read_selected --selection $selection
& $runtimeExe --runtime-command revoke_selected --selection $selection
& $runtimeExe --runtime-command shutdown

# Existing MCP entry point and four tools stay unchanged.
& .\build\current\NearMitra-MCP.exe
```

CLI stdout is JSON; stderr contains bounded diagnostics. Exit0 means the command
was accepted/succeeded as described,1 means unavailable/denied/unknown/failure,
2 means invalid options. A shutdown exit0 acknowledges cancellation only; observe
the host's process completion separately. Selected revoke acknowledges its own local removal, never the latest check of a concurrently paired replacement; remote confirmation is not claimed. Fresh Job reads intentionally fail closed
in this mode. An old/missing selected target requires a new explicit status/review.

### Fourth-slice ownership and rollback

Existing12 paths: main.go; ui/{server,resource_workspace,local_services,local_authority,
local_authority_test,local_ingress}.go; extensions/external_manager.go; this report
and3 DEVELOPMENT records. New14: root runtime_{client,options}.go and tests plus
runtime_review_test.go; runtimeapi/contract.go/test; extensions/external_selection.go/
test; ui/headless_runtime.go/test, runtime_commands.go/test, runtime_response_review_test.go.
Exact hashes/path lists in ownership.json govern over this prose.

After stopping only owned processes, verify all26 current hashes. Restore only the
12fourth-slice beforecopies and remove only its14 unchanged new files. If hashes
changed after this checkpoint, stop and select the hunks; never reset/stash/restore
HEAD over earlier P5/P6/maintainer work. Rebuild only the same fixed paths if needed.
No durable schema or permission migration occurred; rollback removes headless/CLI
and selected command entry points while preserving prior desktop/IPC functionality.

### Still open in P6 (historical checkpoint before fifth slice)

Resource-only source/same-PC gates pass; **P6 overall is not complete**. Next bounded
slice: inspect and retain discovery generation/context/scan ownership behind existing
Start/Stop; tests must show cancellation of delayed scans, no stale publication,
idempotent Stop, honest pending cleanup and restart rejection until real drain, with
injected local listeners/probes (no subnet scan). Then address transfer/WAN/IoT/AI/
call provider joins independently. Complete longer core idle/soak and restart/failure
evidence before phase exit. Existing nativevet/race/toolchain/hardware gates remain
explicit for P7; no dynamic UI or public SDK work is authorized by this result.

## First implementation

Actual path: `main -> runApplication -> AppLauncher.RunContext -> startLocalServices`
-> retained HTTP owner + existing same-user bootstrap/audio/workspace/replay listeners.
Root interrupt cancellation reaches request BaseContext. Startup/interrupt returns now
run main's defers, rather than log.Fatalf/os.Exit bypassing them inside that frame.
Maintenance commands and existing-instance behavior retain their previous exit codes;
composition/storage startup faults now return failure instead of an accidental0.

`Start` delegates compatibly to `StartContext`. One HTTP run owns ten bounded bind
attempts, Serve completion, request cancellation and its actual drain. One retained
shutdown worker survives caller timeout; duplicate/busy/cancelled starts cannot adopt
or stop an existing run. Shutdown prevents new ingress observed after cancellation,
and reuses the existing rejected-body deadline. Requests already admitted still use
their own policy/cancellation paths; this is not global transaction rollback.

The compiled listener group cancels first and closes in reverse startup order,
including partial stages. Required bootstrap failure rolls HTTP back; three snapshot
failures remain optional. Closing snapshots report unavailable rather than inactive.
The existing SID ACL/owner verification, routes, response shapes, media approval,
P5 profiles, saved observations and four read-only MCP tools are unchanged.
No probe, model, new source read or native capture is introduced by this lifecycle.

## Verification

| Check | Result |
| --- | --- |
| New deterministic tests | PASS18groups: bind cancellation/retry bound, HTTP request cancellation/drain/port reuse, duplicate/cancelled owner safety, pending handler retention, Serve failure, cancel-during-bind, actual asset ingress, withheld-body rejection, listener rollback/partial cleanup, optional failures, concurrent repeated Stop, blocked close, cancellation error and production busy start |
| Windows Go | PASS `go test -p 1 -count=1 ./...`:26tested packages/124.354s. Final `go test -p 1 -count=1 ./internal/ui ./internal/audioipc ./internal/extensions ./internal/resource ./cmd/nearmitra-mcp .`:24.510s after review fixes |
| Focused final | PASS4.561s; mocked handlers and temporary loopback listeners only, no physical providers |
| JavaScript | PASS601/50files/3.550s. First runner attempt failed only because synthetic USERPROFILE lacked PowerShell job persistence; rerun with the established Windows test environment passed. Failure retained, no product/test source workaround |
| Independent review | PASS final source hashes in review-http-runtime.json. Root-cancellation misclassification and withheld-body drain both reproduced RED then corrected/tested GREEN |
| Static | gofmt/diff PASS. `go vet ./...` FAIL6existing unsafe-pointer warnings in windowsaudio/native_windows.go and ui/explorer.go/loopback.go; no new lifecycle warnings. Race remains BLOCKED by compiler/CGO environment |
| Current builds | PASS overwrite only build/current/NearMitra.exe (6A20...65BE) and NearMitra-MCP.exe (E4A6...12B9). Simulator unchanged; zero new EXE paths. Exact commands/hashes in build-current.json |
| Built UI and saved consumers | PASS actual isolated Edge + current desktop: SIMULATED22.5degC ->72.5degF retains original source time. Two explicit source/two derived reads; five Workspace/five Agent/five MCP saved reads add0adapterrequests. Disable/re-enable/Remove, four MCP schema goldens, desktop-closed unavailable and EOF pass. Four screenshots retained |
| Cleanup/preservation | All owned test children closed; original synthetic source fixtures unchanged; 969unrelated files preserved. Live cleanup is exact owned process termination, not proof of graceful tray/root shutdown |
| NOT RUN | Physical capture/sensors, deployed builds, two-machine LAN/DirectP2P, graceful native tray/console-interrupt path, headless idle/soak/minimum-Go. Flutter deliberately excluded |

Evidence/commands: repository-root `build/p6-local-host-baseline`; run-tests.ps1
records focused/full/affected/JS outputs and exit codes; both RED files and the
initial JS-environment failure remain. Live harness uses only synthetic profiles
and the existing compiled simulated source; no phone/gateway/model activation.

## Remaining P6 work

1. Historical first-slice gap (resolved in the tray section below): active tray Exit used os.Exit. The next slice makes it request root cancellation and own
   its Win32 thread cleanup; keep legacy entry points/fallback tests compatible.
2. Retain/drain accepted snapshot callbacks and finish provider/root lifecycle,
   readiness/rollback ordering and failure ownership. Listener.Close alone does
   not establish that callback work finished. Older global providers remain.
3. Add a real per-user headless entry and scoped authenticated CLI contract using
   the same authority. Minimized desktop is not headless. Preserve no-UI media
   denial; no second daemon, registry, LAN listener or expanded MCP authority.
4. Verify two clients/attach/detach/read/deny/revoke/restart/shutdown and measured
   idle/soak behavior. Retain P7 native/race/platform gates before new dynamic UI.

Next reviewed native design: composition-only tray shutdown request -> cancelRoot;
post stop to the HWND, execute KillTimer/remove/DestroyWindow on its locked owning
thread, PostQuitMessage from WM_DESTROY, publish done after native cleanup. Do not
call DestroyWindow/PostQuitMessage from the cancellation goroutine. Join that owner
within the shared budget and report pending. Synchronize tray publication/notification
state and terminal removal; never hold its mutex across the nested TrackPopupMenu
loop. Release only owned icons; LoadIcon handles are shared. No maintainer approval is requested
for this routine next slice; complete/test it before claiming graceful shutdown.

## Changed files and isolated rollback

11owned paths: existing main.go, internal/ui/{launcher,server}.go and the three
DEVELOPMENT records; new internal/ui/{local_http_runtime,local_services}.go and
both _test.go files, plus this one P6 phase report. Six exact beforecopies preserve
all overlapping P5 edits; five new files. HEAD563212c/index unchanged, uncommitted.

After draining only owned tests/processes, verify current hashes against
ownership.json, restore only its six beforecopies and remove only its five
unchanged new files. Stop if later edits differ; never reset/stash the repository
or restore to HEAD over mixed P5 work. Rebuild only the existing two output paths
if reverting binaries. No persistence/schema/grant migration needs rollback;
this restores the older local-listener leak/os.Exit limitations. Root evidence
contains scoped patch, before/after hashes and preservation inventory.

## Root-requested tray cleanup - second slice PASS

Actual path: main.SetShutdownRequest(cancelRoot) -> menu requestProcessExit (once)
-> RunContext's root cancellation -> host cancellation and retained tray shutdown.
The actual root menu no longer calls WAN/os.Exit directly. Legacy Run/StartTray,
exitProcess and BeforeExitHook behavior remain available to old standalone callers.

One off-lock post worker remembers cancellation before HWND publication and binds
its private stop message to that run's generation. Slow/failed posting retains
ownership; deadline/fault is explicit. Native locked thread kills timer, terminally
closes notifications, destroys HWND, posts WM_QUIT and unregisters class/releases
only owned HICON. Completion follows native cleanup and OS-thread release. AppLauncher
publication and TrayManager state/Shell calls are synchronized; popup and admitted
callbacks execute outside the mutex. Terminal Close prevents later Add/notifications
and new menu dispatch. NIM_DELETE is an attempted Shell removal, not visual proof.

PASS12new deterministic groups (root request/fallback, cancellation/publication,
post retention/failure, completion, Shell serialization/terminal state/menu reentry),
one opt-in native group with two real HWND/class teardown/re-registration cycles,
fullGo26/99.720s and JS601/3.022s. Native fixture starts no app services/browser/network
or media. Fullvet retains the same6warnings; race environment still BLOCKED.
Independent TrayManager/root reviews, gofmt/diff PASS. Existing2fixedoutputs only:
desktop SHA5E4C...9ADF, MCP unchangedE4A6...12B9. Current built UI/P5composite/saved
Workspace/Agent/fourMCP checks PASS again;15saved queries add0adapterrequests,
all owned processes closed and source fixtures unchanged. Actual packaged menu click
and complete graceful provider drain NOT RUN; harness shutdown is owned termination.

Source limitation: syscall.NewCallback retains its thunk/closure per process as
before. This slice permits one normal root tray lifetime, not unlimited in-process
UI restart or a1,000-native-cycle capacity claim. UI remains optional presentation
in the target architecture; independent headless entry is still pending.

Exact13paths: existing main.go, ui/launcher.go, launcher_shutdown.go, tray.go and
four phase/development documents; new ui/tray_lifecycle.go/test,
tray_native_windows.go/test and tray_concurrency_test.go. Root evidence
build/p6-tray-baseline has8beforecopies/5new hashes, scoped patch/reviews/tests,
972unrelatedfiles preserved. Roll back only these verified13paths after draining
owned work; preserve prior P6/P5 and maintainer edits, never reset to HEAD. Same
fixed binary paths only if rebuilding rollback. No persistent schema/grant change.

Next: retain accepted snapshot callback/encoding/connection cleanup through real
drain, bind all pipe stops to root context before reverse joins, then full provider
root composition and independent headless/CLI/two-client/idle-soak gates. Earlier
remaining-tray statements describe historical checkpoints, not the current root path.

## Accepted snapshot callback drain - third slice PASS

`listenJSONAt` now returns a retained owner with four slots/active connections,
acceptDone-before-Wait and one off-lock cleanup worker. Parent cancellation closes
all ingress independently through four Context constructors used by local_services.
Close joins actual callbacks, Marshal/encoding, writes, conn.Close and slot release;
Shutdown(ctx) can return pending without abandoning that work. Closing never queries
a snapshot. Listener/connection close errors are examined only for nil and aggregate
to a static fault; completed work with failed cleanup is not successful cleanup.
Existing Listen signatures, read side, v1 names/shapes, SID ACL/owner/remote-client
rejection and2sI/O remain. Arbitrary blocking callback/Marshal cannot be killed.

PASS13new groups, including5static close-fault cases,4slot overload, late Accept,
blocked callback/Marshal/write/close, parent stop, zero-call idle stop and actual
unique SID .test pipe pending/client closure/release/path reuse. Focused audioipc
1.061s; fullGo26/103.261s; JS601/3.283s; targetedvet and independent reviews PASS.
Actual current desktop/MCP + unchanged simulator/P5 UI/Workspace/Agent/fourtoolgoldens,
closeddesktop/EOF pass;15cached reads add0requests. Desktop62D5...26BF, MCPE57A...DAFE,
same existing outputs only. Owned termination remains distinct from whole-app
packaged menu/provider drain. Full nativevet6/race/platform/hardware debt unchanged.

Exact9paths: existing audioipc/pipe_windows.go/ui_bootstrap_windows.go,
ui/local_services.go, four phase/development files; new
audioipc/pipe_lifecycle_windows.go and _test.go. Seven beforecopies preserve all
prior P6/P5; 978unrelatedfiles unchanged. Root build/p6-ipc-drain-baseline has
commands/reviews/hashes/scopedpatch/rollback inventory. Restore only its verified
seven beforecopies/remove its two unchanged new files after draining owned work;
never reset mixed files. Rebuild only the same two outputs if needed. No durable
identity/grant/schema migration; rollback restores incomplete raw-listener drain.

## Next headless/CLI scope and remaining provider evidence

No headless flag or new CLI command is shipped yet. Parse the next mode before
main's desktop initializers; expose only a safe resource-only route set and reuse
one extension Manager/Workspace/local host. Full nil-backed handlers are unsafe.
Do not start discovery, transfer, chat, WAN, relay schedulers or hardware tickers for
this minimal mode; AI/call/CCTV getters alone construct state, but saved relay rows
are executable automatic POSTs. Existing desktop behavior must remain intact.

Use a separate bounded versioned command contract with current SID bootstrap,
one-use ticket and local HTTP authority (no new crypto/dependency/permission).
Status/cached queries do not probe. Fresh/revoke must atomically compare complete
OperationRef plus runtime/pairing generation inside ExternalManager admission or
removal; Snapshot-then-Read has an A->B target race, including same-key ABA. Add
caller-only detach/short sessions;64eight-hour sessions otherwise limit ordinary
short CLI invocations. No media/credentials/raw config or generic URL/path/action;
no model-required startup, auto-grant, approval bypass or automatic mutation retry.
These are implementation prerequisites, not a new public SDK or completed API.

Legacy backend audit (read-only, not fixed by the three slices):

| Owner | Remaining evidence |
| --- | --- |
| Discovery | discovery.go:66/84 mutable stop channel, no join; :565 delayed scan can begin after Stop; :656 scan lacks parent cancellation |
| Transfer | ingress.go:107-135 closes/waits up to1s and discards current run pointer; blocked callbacks can remain; nested AI monitor/ticker not joined |
| WAN | wan_service.go:243-308 does not join polling/heartbeat loops; offline cleanup timeout begins after presenceMu; late polling/cache/store updates remain possible |
| IoT | manager.go:106 and automation.go:110 Close not idempotent/joined; schedule.go:131-178 can continue background relay HTTP/store work. hardware_check.go:18-35 global ticker has no stop |
| AI/calls | service.go legacy HTTP lacks request context; shared non-Ollama drops cancellation. signaling.go:96/245 timers have no destructor; EndCall is a user/network action, not cleanup |

A generic wrapper cannot turn these Stop/Close methods into confirmed joins. Keep
whole-provider readiness/cleanup and relevant P7 risks open. Minimal headless mode
must avoid them; broader desktop extraction needs captured context/done handles,
joined children, truthful pending results and saved recovery semantics preserved.
Acceptance still includes GUI-free two clients/attach/detach/read/deny/revoke/
shutdown, explicit unavailable consent paths and measured idle/soak behavior.



## Discovery lifecycle - fifth slice PASS (source/regression and same-PC headless gate)

The desktop now calls DiscoveryService.StartContext(rootCtx) and bounded Shutdown
instead of losing discovery ownership through mutable stop channels. One retained
run owns its five workers, admitted scans/manual pairing/transfer confirmation/
metadata callbacks, context hooks and sockets. Cancellation fences new admission,
marks cached presence disconnected, initiates all tracked closes before joining,
and retains the owner through actual callback/Close completion. Start is rejected
while draining; a completed Close fault also blocks a successor because socket
release is uncertain. Stop remains a2s compatibility facade; root receives pending
or completed cleanup fault explicitly. Optional UDP bind failures retain existing
semantics: startup is not proof of reachability. No identity or permission is granted.

The initial1s scan delay is cancellable. One scan coalesces duplicate requests and
joins64 workers; presence joins8workers. ARP inherits root cancellation with a2s
bound/250ms subprocess pipe wait; dials/deadlines and owned hello sockets stop on
cancellation. Queued targets and late ARP/dial/hello/presence results cannot publish
into a stopped or replaced run. New socket results, including partial bind errors,
remain owned. Per-run dynamic admission is64. OpenPorts input/snapshot slices are
copied. Already admitted callbacks may finish; they keep the run pending until return.

UI LAN scan and discovery rescan request work only on the current run; they cannot
restart a Background owner after root cancellation. Normal200 response bodies stay
unchanged; unavailable/stopping returns503 and no success activity. Profile rescan
callbacks capture the generation before settings writes; missing optional discovery
is safe even when a save fails. Manual pairing also observes HTTP caller cancellation.
Beacon/hello fields, fragmented bounded hello, advertised presence port versus fixed
43889 transfer confirmation, IP/identity/selection checks and permissions are retained.
The decimal10GB transfer quota and all transfer storage/wire code are untouched.

Validation so far:25new test groups (13runtime,8scan,2independent review,2HTTP),
including actual ephemeral loopback UDP listener/late bind/port reuse, net.Pipe hello,
1000worker-started synthetic lifecycles, blocked callback/Close and late publication.
Five repeated focused runs PASS2.644s. Controlled successful scan:1peer/1LAN entry,
2fakeARP reads and506fake dials (253eligible targets, transfer+HTTP), no real scan.
Cancellation during64blocked probes drops queued targets and all64late successful
connections close without hello or state publication. Existing Go regression suite
PASS27packages/136.724s and JS601/3.247s (runner3.400s). Initial fixture-cleanup assertion
failure and a genuine nil-discovery profile regression are retained; neither is
hidden by changed legacy tests. Nil compatibility was fixed, then fullGo passed.
Network vet PASS; fullvet FAIL the same6native warnings. Race BLOCKED (CGO0/no gcc or
clang); minimumGo1.23 NOT RUN (installed go1.27.0). Flutter excluded by maintainer.

Independent review fixed metadata callback admission, joined root/caller context
hooks, partial listener ownership and the cancellation loop tail. Root reviewed
main/UI composition, limits, exact owners, safe errors and unrelated-file preservation.
Only the same two test outputs are overwritten; no new EXE paths. Current-source
full desktop/Wi-Fi/Android rediscovery is NOT RUN: default desktop starts real subnet
scanning, which this automated slice does not authorize. Production listener paths
are tested with injected loopback bindings; no multicast/LAN success is inferred.

Actual current build: desktop18EDAD1F...94C691, MCP E57AA056...2DAFE unchanged,
simulator D0547A09...1425E unchanged; zero new EXE paths. Same-PC headless fixture
PASS again:12commands from2concurrent clients +6saved MCP reads add0source requests;
2explicit simulated reads across a same-profile restart, new selection incarnation,
no live-state restore/startup request, old selection denial, revoke, shutdown exit0,
closed-host unavailable and MCP EOF. All owned children closed. A nominal300s idle
window (6samples, process/sampling overhead additional) recorded working set
16,060,416-16,187,392bytes, private bytes50,597,888-50,667,520,180-184handles,
7-9threads and unchanged sampled CPU0.046875s; one127.0.0.1:43880 TCP listener,
0UDP/0main window. Paired CLI process-start+command measurements31.55-64.99ms.
This is a5minute idle observation, not peak-memory/leak-free/capacity or long-term
soak certification. It exercises resource-only mode; discovery is intentionally
absent there. Native UDP closure evidence comes from the separate actual loopback
production-listener fixtures, not an inferred Android/LAN success.

Remaining network scope: incoming transfer callbacks first arriving after a later
independent discovery restart still need a captured discovery observer at transfer
run admission. Public metadata calls admitted before Stop are joined, and stopped
managed owners reject them, but this is not cryptographic peer identity. Router
telemetry in radar.go owns a separate forever ticker and remains OPEN. Transfer,
WAN, IoT, AI/call and outgoing-send lifetime gaps remain; P6 is not complete.

Ownership/rollback: repository build/p6-discovery-baseline has8exactbeforecopies
(main.go, network/discovery.go and presence.go, ui/server.go, phase report and3status
records) plus6new files (network/discovery_runtime.go, discovery_scan.go, their tests,
discovery_runtime_review_test.go, ui/discovery_lifecycle_test.go). Verify final hashes
in ownership.json, stop only owned work, restore only those8beforecopies/remove only
those6unchanged new files; preserve all prior P5/P6 and maintainer edits.993unrelated
starting files are protected. No durable store/grant/schema change. Rebuild only the
same fixed paths if rolling back binaries. A rollback reintroduces the unjoined
mutable-stop-channel/late-scan limitation. Never reset/stash/restore the whole repo.

Exact next implementation: retained incoming TransferServer start handle and drain,
with off-lock partial bind/close ownership, accept completion before real done,
joined handler/AI monitor+ticker, cancellation-safe delivery ACK and discovery
observer captured at transfer startup. Keep callbacks dynamic (launcher registers
them after Start), fixed framing/64connection bounds/10GB quota/file commit semantics
and existing contracts. Outgoing sends, non-Ollama context, calling timers and other
providers require separate owners. Detailed read-only audit/tests are saved in
build/p6-discovery-baseline/next-transfer-audit.json. No new UI before P7 or publicSDK.


## Incoming TCP and AI helper lifecycle - sixth slice PASS

Root now obtains StartOwnedContext(rootCtx)'s exact Runtime handle and shuts down
that handle only. A busy start owns nothing; cancellation after a partial bind
registers cleanup before aborting later startup. The run is reserved before
context-aware/off-lock bind, retains partial listeners, late Accept results,
accepted handlers, cancellation hook and actual native Close completion. All
closes start before any slow one is joined; done follows accept/handler/Close/hook
drain. Pending or completed native-Close fault cannot be replaced. Active Close
fault cancels admission rather than freeing uncertain resources for another peer.
Stop retains its1s compatibility bound; root has an explicit2s cleanup budget.
Timeout means pending, never killed/confirmed-stop. Dynamic callbacks installed
later by the launcher remain supported; no startup snapshot freezes an empty table.

AI response owns loading ticker plus socket-read monitor. Cleanup cancels, closes
the connection to unblock Read, then joins both before releasing handler capacity.
An uncooperative callback/model stays owned/pending. Chat callback cancellation
suppresses deliveredACK; typing/CCTV/call callback phase boundaries also check
cancellation. Existing terminal failed file progress, committed files/history and
no-rollback semantics remain. Existing1MiB/10s headers,64connections,30s sliding file
idle,15s writes, newline/cleanEOF/binary framing and decimal10GB quota are unchanged.
A single older blocked-callback restart test now requires rejection until actual
drain; the other protocol/storage/permission assertions remain intact.

Captured discovery observer binds incoming metadata to the discovery generation at
transfer startup. Old handlers cannot first publish into a later discovery run.
Incoming socket/header evidence stays basic, unverified discovery; it is not a
completed outbound hello or cryptographic identity. A missing observer fails closed.
The analogous active-Close-fault gap discovered in discovery was fixed in the same
captured increment: record under run.mu, release it, then request terminal stop.
This keeps lock order safe and resolves that adjacent debt rather than deferring it.

PASS15newgroups (7transport,6independent,1captured observer,1active discovery fault),
three focused repeats (transfer2.151s/network0.966s),1000actual ephemeral-loopback
start/stop cycles per transport fixture, synthetic slow/partial bind/Accept/Close,
late callback, still-open-pipe ACK cancellation, AI helper drain and observer epochs.
Independent RED typing/CCTV phase regressions retained, then GREEN. FullWindowsGo
27packages PASS116.852s in normal dedicated OS-temp; JS601 PASS2.759s (runner2.880s).
Transfer/network vet PASS; fullvet FAIL same6 native unsafe-pointer warnings. Race
BLOCKED by CGO0/no compiler; minimumGo1.23/physical/deployed tests NOT RUN. Flutter
excluded. No dependencies, new UI/SDK, Android, adapter/MCP/durable grant/store changes.

One real environment-sensitive storage test remains visible: unchanged
TestMobileFolderWithoutZipSuffix failed directory Rename with AccessDenied under
workspace H: temp; a50-repeat workspace probe reproduced failure. The same test
passed100repeats in normal Windows C: OS-temp, followed by the full passing suite.
The cause is unestablished; this does not prove a scanner/AV cause or certify H:
folder reliability. Storage/quota sources and tests were not changed, no production
retry added, and the failing evidence remains. A first diagnostic runner invocation
had the wrong temp path and executed no tests; it was corrected. Native filesystem
stability remains an R07/R15/P7 validation concern, not a silently waived PASS.

Current fixed outputs only: desktop6255DBF2...891B22, MCP E57AA056...2DAFE unchanged,
existing simulator unchanged;0new EXE paths. Actual current same-PC headless/CLI/MCP
PASS:12commands from2clients +6cached MCP reads add0source requests, same-profile
restart/new selection/no restored live observation,2explicit SIMULATED22.5degC reads,
revoke/old-target denial, actual graceful shutdown exit0, unavailable closed host and
MCP EOF. All owned children close. Short30s idle16.10-16.11MB working set/183-184handles/
10threads/unchanged sampledCPU; the preceding fifth slice also retains its5minute
observation. This compatibility fixture does not host TCP/discovery or prove a real
phone transfer; native TCP/dispatcher paths are separately exercised by loopback/
synthetic Go fixtures. No real model, phone, media, LAN scan or physical control.

Ownership: build/p6-transfer-baseline has10beforecopies: main.go, transfer/{ingress,
server,ingress_test}.go, discovery runtime/test (scope extended BEFORE editing), the
single phase report and3development records.6new: transfer/runtime_lifecycle.go,
ai_lifecycle.go, runtime_lifecycle_test.go, lifecycle_review_test.go and network/
peer_observer.go/test.16owned paths,997unrelated starting files preserved. Verify
ownership.json hashes, stop only owned processes, restore only10beforecopies/remove
only6unchanged new paths; later changes require selected hunks. Never reset/stash/
restore HEAD over prior P5/P6/maintainer work. No durable data migration. Rebuild only
the same fixed outputs if reverting; this rollback restores unjoined incoming/AI
cleanup and permissive pending-run replacement, while retaining the earlier P6
headless/discovery work. HEAD/index unchanged; no commit/push.

Still OPEN: outgoing sends/telemetry; contextless non-Ollama generation; calling
invitation timers/control sends; router/hardware diagnostics tickers; WAN and IoT
schedule/automation lifetime/knownOFF recovery. Next smallest slice is captured
root-owned diagnostics refresh/drain with fake clocks/native enumeration, preserving
snapshot shapes and preventing getters from restarting workers after managed Stop.
Take relay/WAN/AI/call owners in separate bounded slices; no forced cleanup hardware
commands or invented cancellation guarantees. P6 overall remains IN_PROGRESS, P7
native/race/toolchain/filesystem/hardware gates unchanged, no new dynamic UI/SDK.


## Root-owned diagnostic refresh - seventh slice PASS (11 December)

Before: network/radar.go and iot/hardware_check.go lazy sync.Once getters launched
20s/30s tickers forever. Now both consume internal/pollcache: pure construction,
explicit managed Start returning an exact Runtime, one serial retained worker,
synchronous first Get, subsequent cached reads, and interval refresh. Native calls
run outside cache locks; publication checks the captured run and cancellation.
Shutdown cancels admission/ticks and joins actual probe/ticker cleanup. An ignored
native cancellation remains pending, blocks replacement and cannot publish a late
result; a stopped managed getter never silently creates a Background successor.
Legacy unmanaged first-get behavior remains. Nil/cancelled starts fail closed;
busy starts and stale handles cannot adopt/stop a different run. A panic becomes a
static terminal error without exposing its payload or inventing a new observation.

Production: main's headless branch returns before startDesktopDiagnostics; normal
desktop binds router/hardware owners after validated config/control and before any
IoT/UI getter. Partial owners are retained; final-stage cancellation cannot start
later Chat/AI. Group cancels both before reverse joins within one2s caller budget.
Native probes are not claimed interruptible. No new public route/resource/grant.
RouterInfo's15 fields and HardwareSupportMatrix's18 JSON fields/last times remain;
Manager.support remains a separate snapshot changed by existing RefreshDiagnostics.
The explicit PnP scan path remains outside these tickers. Radar defaults/fabricated
fields remain unverified R13; this lifecycle patch does not establish reachability
or hardware readiness. No eager startup query was introduced.

PASS17newgroups, all three focused repeats including1000synthetic lifecycle cycles
per repeat, and independent review. Injected clocks/probes verify concurrent first
getters, serial refresh, cancelled bind, blocked first/periodic probe and ticker
Stop, no late publication/resurrection, panic, exact old/new ownership, root
rollback/cancellation, both actual getters and unchanged snapshot shapes. Review
caught nil contexts and cancellation inside the final starter; both fixed before
freeze. FullWindowsGo28packages PASS125.918s with normal dedicated OS-temp; JS601
PASS3.190s (runner3.377s); affected vet PASS. Fullvet FAIL the same6 unchanged native
unsafe.Pointer warnings; race BLOCKED CGO0/no compiler, minimumGo1.23 NOT RUN.
No Flutter, dependencies, source hardware activation or model/provider requests.
The prior H: folder Rename AccessDenied failure remains visible/unresolved; passing
normal OS-temp does not certify H: storage or remove R07/R15/P7 validation gates.

Only two existing fixed outputs overwritten: desktop5B141B8B...489037; MCP unchanged
E57AA056...2DAFE. No newEXEpaths. Current-built same-PC headless fixture PASS:12CLI
commands/two clients +6saved MCP reads add0adapter requests,2explicit simulated
22.5degC reads, fresh restart selection/no restoredlive, revoke+old-selection deny,
actual graceful shutdown exit0, closed-host unavailable and MCP EOF.30s idle working
set15,978,496-15,994,880bytes,184-185handles/9-10threads, sampledCPU unchanged0.03125s;
not a leak/SLA guarantee. All owned children closed. Default desktop/real diagnostics,
phone/LAN/hardware/deployed tests NOT RUN; no automatic subnet scan was launched.

Files: changed main.go, network/radar.go, iot/hardware_check.go and the phase/three
development records; new internal/pollcache/cache.go, cache_test.go,
cache_review_test.go; diagnostics_runtime.go, diagnostics_runtime_test.go,
diagnostics_runtime_review_test.go; network/radar_lifecycle_test.go and
 iot/hardware_check_lifecycle_test.go. Root build/p6-diagnostics-baseline stores
7beforecopies/8newpaths, exact hashes/source reviews/tests/current-binary evidence.
All1006unrelated starting files preserved. Rollback only after checking ownership
hashes: restore7beforecopies and remove only8unchanged new files; use selected hunks
if later edits exist. Never reset HEAD or overwrite prior P5/P6/maintainer changes.
Rebuild the same fixed outputs if reverting. This restores the unjoined legacy
diagnostic tickers, not a data migration. HEAD/index unchanged; no commit/push.

P6 remains IN_PROGRESS. Still open: retained WAN/provider/explicit-operation and
presence cleanup; IoT schedule/automation with knownOFF recovery; non-Ollama AI
context propagation, calling invitation timers/control sends and outgoing transfer
owners. No new UI/SDK or P7/native/race/toolchain/hardware gate waiver.


## Shared provider context propagation - eighth slice PASS (11 December)

Actual path: retained incoming TCP handler -> existing5min shared-stream context ->
AIService.StreamSharedResponse/streamSharedConfigured -> generateConfiguredContext
and queryGemini/OpenAI/Groq/OllamaContext -> NewRequestWithContext -> existing HTTP
client. The old non-Ollama branch discarded ctx and reread global configuration;
now it validates/executes one cfg snapshot. Gemini fallbacks reuse the same caller
deadline. GenerateResponseContext/GenerateSharedResponseContext are available to
internal callers; legacy Generate*/private query signatures retain Background
facades and MyAI behavior. Existing UI manual callers are not newly root-owned by
this change. No extra goroutine, model request, HTTP policy or permission protocol.

Caller cancellation wins before dispatch/fallback, after headers/body/cleanup and
before answer/state/emission/count acceptance. Protected credential errors retain
static redaction while errors.Is(Canceled/DeadlineExceeded) survives without key,
URL or provider-body text. Original30s service/5min Ollama-stream client budgets,
provider payload/defaults, legacy Gemini demo/missing-key/default-provider and
Ollama Offline handling remain for ordinary non-caller errors. Client timeout with
Background is different from a caller deadline. Shared requests preserve the
owner's MyAI query/answer/busy state. Non-cancellation cloud emit error still counts
provider completion; cancellation does not. Ollama completion count follows actual
body cleanup. An uncooperative transport/body Close remains pending until return;
no detached worker or actual-cloud-computation cancellation guarantee.

PASS11newgroups/three focused repeats (10AI groups plus actual incoming ephemeral
TCP/default-AI integration for3cloud providers). They cover zero-request denial,
pre-cancel/nil, headers/body late-valid output and closure, request/config snapshot,
caller deadline vs client timeout, fallback/deadline/cancel, protected errors,
local busy cleanup, shared counts/emit errors, uncooperative transport and blocked
Ollama body cleanup. Existing7affected package suites PASS37.096s (AI,transfer,
Agent,calling,UI,root,MCP); final cleanup-focused repeats PASS8.036s. Root reviewed
the full production diff independently from its author. Test review found a
failure-path fake-transport cleanup gap; fixtures now independently release/join
owned work before restoring a real global transport, keeping the fake on failure.
No production source changed after the successful source/consumer regressions.

Affected vet PASS, gofmt/diff PASS. Immediately preceding diagnostics fullGo28
PASS125.918s and JS601 PASS3.190s are preserved: JavaScript/other production source
unchanged; affected Go consumers were rerun for this slice rather than claiming a
new full-suite run. Fullvet retains6baseline native warnings; race BLOCKED/no C
compiler; minimumGo/native diagnostics/default desktop/real cloud/Ollama/phone/
hardware/deployed tests NOT RUN. Prior H: folder Rename failure remains unresolved.
Legacy unbounded generation bodies/default redirect behavior are unchanged separate
contracts, not newly certified secure by context propagation. SharedAccess and
before-token revocation remain intact; presented peer ID is not authenticated.

Only existing fixed outputs overwritten: desktop8035BFCC...A780A3 and MCP
EF560EA0...C12BC5, no new EXE path. Actual current headless/fourMCP/CLI two-client
fixture PASS:12commands+6saved reads add0adapterrequests,2explicit simulated22.5degC
reads, restart/new-selection/no restoredlive, revoke/old-target denial, graceful
shutdown exit0, closed-host unavailable and EOF; all owned children closed.30s
idle16,011,264-16,035,840bytes working set/172-173handles/8-9threads, sampledCPU
unchanged0.015625s; not a performance/leak guarantee. This checks compatibility,
not generation: real model/cloud inference NOT RUN, all provider tests intercepted.

Files: service.go and stream.go; new ai/context_lifecycle_test.go and
transfer/ai_cloud_context_test.go; phase report and3development records. Root
build/p6-ai-context-baseline holds6beforecopies/2new,8owned paths and1015unrelated
starting-file hashes. Check ownership.json before isolated rollback: restore only
6beforecopies/remove only2unchanged new tests, selected hunks if later edits exist.
Never reset prior P5/P6/maintainer work or real settings. Rebuild the same fixed
outputs if reverting. Rollback restores the shared-cloud cancellation/config-reread
gap. HEAD/index unchanged; no dependencies, Flutter, newUI/SDK, commit or push.

P6 remains IN_PROGRESS: next actual provider owners are IoT scheduled/automation
loops and WAN runtime/explicit operations/presence cleanup, then calling timers,
outgoing transfer/control sends and remaining manual Background consumers. Keep
knownOFF recovery intact: shutdown must not issue hardware commands, delete plans,
retryON or claim rollback of an already executing relay action. P7 gates unchanged.


## Retained IoT periodic workers - ninth slice PASS (11 December)

- Production: desktop main -> NewManagerContext(rootCtx)/NewAutomationEngineContext
  -> one serialWorker each (existing1s/5s intervals). Headless bypass unchanged.
  Root retains partial handles before error/cancellation gates, joins each with2s
  budget; legacy constructors/Close remain (Close1s/idempotent/static pending log).
  Ticker factory, admitted action, callback and Stop stay owned until actual return.
  Panic becomes a retained static fault, not successful cleanup. Native init stays
  synchronous/uninterruptible; cancellation is checked between existing steps.
- runRelaySchedulesContext checks caller context before/after state/relay locks,
  guarded pre-ON save and each next row. The admitted command retains its original
  Background/5s HTTP behavior and actual result save. Stop sends no hardware
  command, deletes no plans and does not retryON. Existing captured endpoint,
  knownOFF/precommit/lateON skip/OFF10s retry preserved. Provider panic unlocks and
  marks uncertain ON failed/static error before existing save; OFF stays pending.
  No exactly-once guarantee if persistence independently fails/crashes.
- Automation retains current action/error callback/24h reschedule, then skips later
  rows after cancel. Callback-under-lock policy and explicit AddSchedule/manual
  hardware operations remain caller-owned; this slice does not claim their drain.
- PASS16newgroups/three focused repeats (1000cycles each), independent review,
  fullWindowsGo28packages118.215s and affectedvet/gofmt/diff. Later test-only review
  additions/cleanup fixes rechecked by final focused4.953s; production remained
  frozen. Initial focused failure was fixture DeepEqual on JSON-normalized times;
  compare the loaded snapshot, retain failure evidence. Review fixed relay panic
  unlock, pre-WAN Init cancellation and failure-path fake restoration (restore
  real HTTP only after actual worker completion). No assertion weakening.
- Previous JS601 PASS unchanged; no JS production edits or redundant rerun. Fullvet
  still FAILsame6nativewarnings, race BLOCKED/no compiler; minimumGo/default desktop/
  real gateway/relay/hardware/deployed NOT RUN. Prior H: directory Rename failure
  remains unresolved; normal OS-temp PASS does not certify H: reliability.
- Changed main.go and iot/{manager,automation,schedule}.go; new worker_runtime.go,
  worker_lifecycle_test.go,schedule_lifecycle_test.go,worker_review_test.go plus
  this phase/3development records. build/p6-iot-workers-baseline:8beforecopies +
 4new/12owned,1015unrelated starting files preserved. Check ownership hashes before
  isolated rollback: only restore8beforecopies/remove4unchanged new files; selected
  hunks if later edits exist. Never reset prior P5/P6/maintainer work. Rebuild same
  fixed outputs if reverting; rollback restores unjoined/double-close legacy workers.
  No data migration, dependencies, Flutter,newUI/SDK,commit/push.

Final current-built same-PC headless/CLI/fourMCP compatibility PASS:12commands from
2clients+6savedreads add0adapterrequests,2explicit simulated22.5degC reads, restart/
newselection/no restoredlive, revoke/old-target denial, graceful exit0, closed-host
unavailable/EOF; all owned children closed.30s idle16,338,944-16,355,328bytes working
set/181-182handles/10threads/unchanged sampledCPU0.078125s, not a leak/SLA claim.
Only same2fixedoutputs overwritten (desktopDD51CD52...8DE621,MCP EF560EA0...C12BC5);
0newEXEpaths. Default desktop/subnet scan and realIoT hardware NOT RUN. P6 IN_PROGRESS: WAN runtime/admitted explicit operations/
presence cleanup, calling timers/control sends/outgoing transfers and remaining
manual Background callers still need real retained ownership. P7 gates unchanged.


## Retained WAN workers - tenth slice PASS (11 December)

- Path: desktop main -> WanService.InitContext(rootCtx) -> exact Runtime -> retained
  per-enable wanRun/four workers. Headless bypass unchanged. Managed savedOFF binds
  lifetime with zero backend requests. Failed/duplicate Init cannot adopt an owner;
  rejected explicit bind cannot fall back to unmanaged helpers. Parent cancellation
  stops child admission; native initialization/save remains on its actual stack.
- Separate lifecycle lock never spans state lock/I/O/wait. Startup reservation and
  four workers/admitted helper calls stay retained through actual return. Mode
  refresh uses one coalesced slot in the existing presence worker. Busy/pending/
  fault run cannot be replaced; old cancel handle cannot stop its successor.
  Root Shutdown2s is bounded without waiting first for ws.mu. Legacy Init/Start/
  Stop/Shutdown remain; Stop persistsOFF evenidle, runtime shutdown preservesON.
- Captured client/deviceID and child6/5/6/5s request budgets. Stage incoming/public/
  trust data and fallback HTTP outside ws.mu; exact-run/context checks before
  publishing or saving. Presence cleanup uses the old client/identity,5s budget
  starts before worker/presence serialization. Expired cleanup issues no new HTTP;
  ignored native cancellation/body Close stays pending. Local drain does not prove
  remote offline acknowledgement; existing heartbeat lease/SDK behavior unchanged.
- Independent review fixed cleanup panic containment, post-identity cancellation,
  and action-fault cancellation before potentially blocked ticker.Stop. Static
  retained fault excludes private payloads; no detached native/backend worker.
  Existing regressions caught pending-start errBusy masking latched ErrPreference;
  fixed precedence with no store retry; old assertions untouched.
- Moving HTTP off-lock exposed a local-trust edit race. Both delayed trusted-map
  and local-fallback snapshots reproduced reimport after Remove (RED). A private
  process-local trustRevision, incremented by Add/Remove under ws.mu, fences the
  poll before its first GET/local-copy/finalcommit. Both cases GREEN, no re-add/save
  from the old observation. This is no schema/auth/grant change, durable revocation
  or exactly-once store guarantee. A genuinely later backend read can still import
  retained remote trust as documented by existing unchanged tests.
- PASS17newgroups/threefocusedrepeats3.610s;1000savedOFF cycles (not1000live WAN
  sessions), actual managed ephemeral-loopback HTTP start/offline/shutdown, injected
  uncooperative native load/save/Close/ticker cleanup and late publication tests.
  Independent review PASS. Final fullWindowsGo28 PASS104.673s, JS601 PASS2.913s
  (runner3.077s), affectedvet/gofmt/diff PASS. Fullvet FAILsame6nativewarnings;
  race BLOCKED CGO0/no compiler. MinimumGo/defaultdesktop/realFirebase/two-machine/
  hardware/deployed NOT RUN; Flutter excluded. Prior H: Rename concern still open.
  First affected failure, initial trust-counter fixture mistake, valid RED and
  interim fullGo before the trust fix are separately retained in evidence.
- Changed main.go/wan_service.go; new wan_runtime.go,wan_workers.go,
  wan_runtime_test.go,wan_runtime_review_test.go; phase/3development records.
  Root build/p6-wan-workers-baseline:6beforecopies+4new/10owned,1021unrelated files
  preserved. Isolated rollback requires matching ownership hashes: restore only
  6beforecopies/remove4unchanged new files; selected hunks if later edits exist.
  No HEAD reset or overwrite of prior P5/P6/maintainer work. Rebuild same fixed
  outputs if reverting. Rollback restores unjoined worker/mode and stale-trust
  ordering gaps. No data migration/dependency/newUI/SDK/commit/push.

Final current-built same-PC headless/CLI/fourMCP compatibility PASS:12commands from
2clients+6savedreads add0adapterrequests,2explicit SIMULATED22.5degC observations,
restart/newselection/no restoredlive, revoke/old-target denial, actual exit0,
closed-host unavailable/EOF; all owned children closed.30s idle16,035,840-16,060,416
bytes working set/175-176handles/8-9threads/unchanged sampledCPU0.015625s, not a
performance/leak guarantee. Only same2fixedoutputs overwritten: desktop68CCAC30...
16BE5E, unchanged MCP EF560EA0...C12BC5;0newEXEpaths. This compatibility fixture
runs resource-only, no real WAN backend or default desktop/subnet scan. Explicit pairing/signaling/remove network
operations still use legacy Background contexts and are not claimed drained by
this worker slice. Next add their captured-run/context admission and conditional
trust publication while preserving manual local trust APIs/payloads. Then call
timers/control sends/outgoing transfers and remaining manual callers. P6 remains
IN_PROGRESS; no P7/native/filesystem/hardware gate waiver or new UI authorization.


## Context-bound explicit WAN operations - eleventh slice PASS (11 December)

- Actual12UI handlers -> Context APIs -> one captured wanOperation -> existing
  FirebaseClient. Ordinary bodies/status/health headers, selected peer/session
  arguments and Background facades retained. Only Generate/Claim/Direct implyStart;
  Cancel/Respond/Remove/sessions remain savedOFF-safe with no newON preference.
-16synchronous slots/no queue; root/optional child/caller cancellation joined before
  release, including real HTTP/body/native save. OFF operation fences successor
  Start. Native construction cleanup is registered before context construction;
  public Start rejects incomplete Init; internal startup preserves the owned path.
  Caller-cancelled startup cannot launch later workers; an already committedON is
  retained, not rolled back. Capture client/deviceID/name/avatar and trustRevision.
- Keep original per-phase budgets/45s poll window; cancelable timer replaces Sleep.
  Check every network phase/return/state commit; no Background cleanup on cancel.
  Private conditional trust commit retains RAM-first single-save/health policy,
  rejects a concurrent local trust revision. The conservative whole-store revision
  can reject another concurrent pairing; do not retry automatically or infer remote
  rollback. Public manual AddTrustedDevice/local store policy stays independent.
- UI suppresses actual cancellation responses and rechecks after health reads;
  busy avoids optional health locks. Typed cancellation preserves errors.Is while
  ordinary per-phase deadlines still use existing error contracts. Prior failed
  implicit-start reservation must not mask confirmed ErrPreference; atomic refusal
  observation preserves that exact legacy gate without retry/I/O/testweakening.
- PASS18newgroups/three focused repeats3.001s, independent reviews; fullWindowsGo28
  PASS197.417s, JS601 PASS2.427s, affected4Go33.587s, affectedvet/gofmt/diff PASS.
  Fullvet FAILsame6nativewarnings, race BLOCKEDCGO0/no compiler; minimumGo/realWAN/
  defaultdesktop/hardware/deployed NOT RUN. Flutter excluded. Preserve the initial
  implicit-start error regression log, source fixes and fixture-race isolation
  review. Prior H: native directory Rename issue remains open.
- Changed wan_service.go/wan_runtime.go/ui/server.go; new wan_operations.go,
  wan_pairing.go,wan_sessions.go +2WAN tests and ui/wan_operations.go/test. This
  phase/3development records updated. Root build/p6-wan-operations-baseline stores
  7beforecopies+7new/14owned,1026unrelated starting files preserved. Hash-check before
  rollback: restore only7beforecopies/remove7unchanged new paths; selected hunks for
  later edits. No reset of prior P5/P6/maintainer work. Rebuild samefixedoutputs if
  reverting; rollback reintroduces contextless calls. No data migration/deps/newUI/
  SDK/Android/realsettings/commit/push.

Final current-build same-PC headless/CLI/fourMCP compatibility PASS:12commands from
2clients+6savedreads add0adapterrequests,2explicit simulated22.5degC readings,
restart/newselection/no restoredlive, revoke/old-target denial, actual graceful
exit0, closed-host unavailable/EOF; allownedchildrenclosed.30s idle16,412,672-
16,429,056bytes working set/210-211handles/10threads/unchanged sampledCPU0.078125s;
not a leak/SLA guarantee. Same2fixedoutputs overwritten only: desktopAB524A76...
3E766C/MCP unchanged EF560EA0...C12BC5;0newEXEpaths. No realWAN/defaultdesktop scan. Remaining P6: retained
calling timers/control sends, outgoing chat/file/folder/discovery confirmations and
native/detached caller ownership, plus disposition of explicit native preference/
manual operations already retained by HTTP host. Exact read-only audits:
next-calls-audit.json and next-outgoing-audit.json in preceding WAN-worker baseline.
Do not turn ambiguous/cancelled chat delivery into Queued/502 automatic WAN retry;
existing delivery uncertainty/history/recipient-ID safeguards must remain. No new
protocol/auth rewrite or cleanup hardware/EndCall packet. P6 IN_PROGRESS/P7 gates
unchanged; no dynamic UI/SDK gate waiver.


## Retained calling timers and control sends - twelfth slice PASS (11 December)

`main.runApplication` binds `CallState.StartContext(rootCtx)` before incoming TCP
can dispatch, retains the exact handle, and joins it with the existing2s shutdown
budget. Active HTTP controls and transfer dispatch pass their caller context.
Legacy facades, P4 local dispatch fences, public responses and wire fields remain.
This owns signaling work; it neither activates media nor authenticates a peer.

- Keep45s invitation expiry, now with retained timer factory/Stop/callback/send.
  Private session epochs distinguish same-IP/same-clock replacements and remain
  stable on acceptance. Old local references/timeouts/ACK completions cannot
  mutate a successor. Callback reentry to the same address suppresses the old
  End/Decline packet; a different address preserves the captured original route.
-64ordinary synchronous slots, no queue; parent-to-timer handoff permits at most65
  temporarily, so a last-slot admitted call still gets its timer. Context creation,
  callbacks, dial/write/ACK/nativeClose/timerStop and waits run outside lifecycle
  and state locks. Cancellation callbacks are stopped or actually joined.
- Preserve3s dial/4s write/2s ACK/4096byte ACK bound and ordinary legacy
  written-unconfirmed behavior. Actual cancellation is never converted to that
  success. Retain a partial dial handle and nativeClose through completion;
  blocked cleanup remains pending, unknown cleanup failure terminally fences
  restart with a static error. Fault admission before blocking cleanup.
- Root shutdown cancels/joins only: no EndCall, state reset, notification packet,
  media activation or claim of remote/native-media termination. Already committed
  call state remains visible. This local epoch is not a wire session ID; delayed
  same-IP remote legacy signals and claimed peer identities remain P2 limitations.

PASS25newfocused groups/three repeats18.292s, including10independent review groups,
1000idle bind/stop cycles, fake clocks/timers/native transports and net.Pipe.
FullWindowsGo28 PASS172.797s; JavaScript601 PASS4.145s harness time; affected
calling/transfer/WAN vet, gofmt, source review and diff check PASS. New UI tests
caught a cancelled request entering signal dispatch and emitting an empty journal
response; added pre-dispatch cancellation gates, retained failure evidence, no
existing test weakened. Return-boundary callback cancellation was also fenced.
Fullvet NOT RERUN: preceding run still FAIL6 unchanged native unsafe-pointer
warnings; race BLOCKEDCGO0/no compiler. MinimumGo/normal desktop/real calls/media/
hardware/deployed checks NOT RUN; Flutter excluded. Prior H: native folder Rename
failure remains open; normal C: test-temp PASS does not resolve it.

Currentfixed desktop/MCP builds and actual same-PC headless/CLI/four-MCP
compatibility PASS:12commands/two clients+6saved MCP reads add0adapter requests;
2explicit simulated22.5degC observations; restart has a fresh selection/no restored
live value, revoke rejects old selection, graceful exit0/closed-host unavailable/
clean EOF. All owned children closed.30s idle16,388,096-16,416,768bytes working set,
172-173handles/9-10threads/unchanged sampledCPU0.046875s; no SLA/leak guarantee.
DesktopFFC79D6C...33582C, unchanged MCP EF560EA0...C12BC5. Only the same2existing
outputs overwritten,0newEXEpaths. This fixture bypasses legacy calling startup;
actual calling lifecycle wiring is tested through mocks/net.Pipe, not a physical
phone/media run. No default desktop/subnet scan, real settings or hardware.

Changed existing source: `main.go`, `internal/calling/signaling.go`,
`internal/transfer/server.go`, `internal/ui/server.go`. New source:
`internal/calling/runtime.go`, `internal/calling/transport.go`; new tests:
`internal/calling/runtime_test.go`, `internal/calling/runtime_review_test.go`,
`internal/ui/calling_runtime_test.go`. Updated this report and the3development
records. Root `build/p6-calling-baseline` stores8beforecopies/5newfiles/13owned,
1032unrelated starting files preserved, hashes/source freeze/review/failures and
isolated `slice.patch`. Rollback only hash-matched8beforecopies and unchanged5new
paths; use selected hunks after later edits, never reset prior P5/P6/maintainer work.
Rebuild the same fixed outputs when reverting; rollback restores unowned legacy
call timers/contextless control behavior. No persistent data migration.

P6 remains IN_PROGRESS. Next: outgoing LAN clients and honest cancellation/delivery
uncertainty, then root ownership of audio workflow, incoming-media lease callbacks
and local native NFC work; classify explicit scanner/rescan wrappers separately.
Read-only `next-owner-disposition.json` names the actual symbols and boundaries.
No new auth/protocol, dependency, UI, SDK, Android/Flutter edit, commit or push.


## Retained outgoing controls - thirteenth slice PASS (11 December)

The existing `TransferServer` now retains outgoing WebRTC/CCTV, reaction and
async typing controls in its actual `transferRun.wg`. There is no second transport
owner, registry or listener. Active HTTP callers pass request contexts. The
same control payloads, routes, approval/journal fences and four MCP contracts
remain; chat/file/folder/archive/ACK code is unchanged from this slice's baseline.

- Admission has 64 outgoing slots, independent of the existing 64 incoming
  connections, with no queue. Explicit runtime binding fails closed; pending
  legacy control work prevents a new managed owner. No configuration, dial,
  write, Close or wait runs under the transfer mutex.
- Caller/root cancellation and the earlier deadline reach native transport.
  Keep WebRTC's 4-second budget and control dial's 3-second budget. Ordinary
  reaction/typing writes now use the existing transfer write bound of 15 seconds;
  these writes previously had no deadline. A blocked native Close still remains
  owned past any caller deadline. Join the real cancellation Close, retain partial
  dial handles, and terminally fence restart on unknown Close failure.
- Async typing is admitted before its goroutine starts. An accepted handoff uses
  root lifetime after the immediate HTTP acknowledgment, preserving typing when
  net/http ends the request. A previously cancelled request is rejected, and root
  cancellation prevents later config/dial/write work. Saturated typing stays
  best effort with the existing immediate response; there is no retry or backlog.
- Preserve ordinary control responses, including existing best-effort CCTV
  control acknowledgment. Cancelled HTTP requests publish no late success/error
  body or success log. These are delivery/lifetime checks, not peer authentication
  or confirmation that remote media stopped.

Verification: 13 new test groups, three repeats PASS (13.882s); full Windows Go
suite, 28 packages with tests, PASS (169.945s); JavaScript 601 PASS (3.892s harness).
Affected transfer/calling vet, gofmt, source review and diff check PASS. Full vet
FAIL with the same six warnings in unchanged native source; race BLOCKED with
CGO_ENABLED=0 and no gcc/clang; minimum Go toolchain NOT RUN. Tests use fake
listeners/identity/dial/Close, net.Pipe and temporary profiles, including 1,000
mock-listener lifecycle cycles. The initial new fixture used the wrong JSON key
for the existing `delivery_ack` field; corrected only that fixture, retaining its
failure evidence. No existing tests were edited or weakened.

Final fixed build + actual same-PC headless/CLI/four-MCP compatibility PASS:
12 commands from two clients and six saved MCP reads added zero adapter requests;
two explicit SIMULATED 22.5 degC reads, fresh selection after restart, revoke/old
selection denial, graceful exit 0, closed-host unavailable and clean MCP EOF.
All owned children closed. The 30-second idle sample observed 16,334,848 to
16,359,424 bytes working set, 176-177 handles, 9-10 threads and unchanged sampled
CPU time of 0.0625s. Six concurrent-command pairs took 38.56-53.83ms; this is a
fixture observation, not an SLA or long soak. Only the same two fixed EXE outputs
were overwritten: desktop 51EC5842...A6786F4, MCP unchanged EF560EA0...C12BC5;
zero new EXE paths. This headless fixture bypasses legacy control startup; actual
control/native-cancellation paths are covered by mocks and net.Pipe. Physical
phone controls, normal desktop/media, two-machine LAN and Direct P2P NOT RUN.
Flutter and actual hardware were not run; the earlier H: native Rename concern
remains open.

Changed sources: `internal/transfer/client.go`, `server.go`,
`runtime_lifecycle.go` and `internal/ui/server.go`; new
`internal/transfer/outgoing_controls.go`, `outgoing_controls_test.go` and
`internal/ui/outgoing_controls_test.go`. This report and the three development
records are updated. Root `build/p6-outgoing-controls-baseline` contains eight
before-copies, three new paths, eleven owned paths, hashes, tests, review and
`slice.patch`; 1,037 unrelated starting files were preserved. Rollback only
hash-matched before-copies and unchanged new paths; use selected hunks after
later changes. Never reset earlier P5/P6 or maintainer work. Rebuild the same
fixed outputs after rollback. There is no persistent data migration; rollback
restores unowned controls and the detached typing worker.

P6 remains IN_PROGRESS. Next extend this same owner to outgoing chat/files/folders
with caller-aware recipient confirmation, copy/archive/ACK and native cleanup.
Do not convert cancellation or uncertain delivery into Queued/502 and automatic
WAN resend. Then retain audio workflow, incoming-media lease/notification and
local NFC native work; classify rescan/scanner handoffs. No new protocol, auth,
permissions, dependencies, UI, SDK, Android changes, commit or push.


## Outgoing data cancellation and honest delivery - fourteenth slice PASS (12 December)

The same transferRun/outgoing lease now owns text/file/folder sends, source reads,
ZIP preparation/finalization, socket/file cleanup, ACK handling and progress
callbacks. Active UI paths pass request contexts, including forward/export. No
new transport, registry, listener, permission or wire schema was introduced.

- Preserve decimal 10GB preflight/budgets, 64KiB file chunks, selected recipient,
  metadata, file/folder wire names and progress names. Config identity is captured
  once. A long folder archive rechecks the selected route before connecting.
  ConfirmTransferPeerContext uses the existing discovery admission/generation and
  joined root/caller cancellation; hello claims remain unauthenticated metadata.
- Keep optional ACK and its 60s deadline, exact ID correlation and finite redacted
  audit. ACK decoding now uses the existing 1MiB transfer-frame bound. Writes use
  the existing 15s transfer idle-write bound; file size is not a total-time cap.
  An ordinary pre-write dial timeout remains ordinary. Local non-admission and
  actual cancellation cannot trigger automatic route changes.
- After a header Write attempt, failure is delivery-uncertain and blocks automatic
  resend/WAN fallback. A matching required receiver ACK is retained separately
  from later cleanup failure: saved history stays Sent with an operation error.
  This prevents automatic duplicates; it is not an exactly-once protocol.
- Source/socket Close, native reads, ZIP Close-before-output Close, cancellation
  hooks, callbacks and result classification stay leased until actual return.
  Owned temporary deletion failures are returned, not silently treated as Complete.
  Unknown handle-close failures fault admission; mere temp deletion failure returns
  an error without inventing a handle leak. Panic faults before blocking cleanup.
- UI keeps store-before-send and final-save ownership. Typed cancellation/uncertain
  results use the existing500 retry barrier; ordinary pre-write failures preserve
  Queued/502 for text and Failed/502 for attachments. A rejected/lost LAN HTTP
  response now also becomes Delivery uncertain; subsequent outbox flushes and WAN
  fallback make no new request. Manual operator retry remains an explicit action.

PASS43newGo groups/three integrated repeats12.715s, plus2actual-app JavaScript
outbox groups; fullWindowsGo28 PASS128.810s and JavaScript603 PASS3.368s harness.
Affected network/transfer/chat vet, gofmt, independent native/transport/UI review
and diff PASS. Tests use temporary files, sparse oversize preflight, mock native
read/write/Close, net.Pipe and actual app.js VM execution. Review fixed derived
admission-deadline classification, retention during supplied-context result reads,
owned-temp failure reporting and archive panic cleanup ordering. Existing tests
were unchanged. Fullvet not rerun: preceding six unchanged native warnings remain
FAIL; race BLOCKEDCGO0/no compiler, minimumGo NOT RUN. Prior H: native directory
Rename issue remains unresolved; normal C: temporary-file test PASS is separate.

Current fixed desktop/MCP build + same-PC headless/two-CLI/four-MCP compatibility
PASS:12commands+6savedreads add0adapterrequests;2explicitSIMULATED22.5degC reads,
restart/freshselection/no restoredlive, revoke/oldselection denial, gracefulexit0,
closed-host unavailable/EOF. Allownedchildrenclosed.30s idle16,003,072-16,027,648
bytes working set/210-211handles/8-9threads/unchanged sampledCPU0.046875s;
6commandpairs33.26-40.25ms, not a SLA/long-soak claim. Desktop4FA4E783...D54DB91D,
MCP857066C7...7201F7B; same2fixedoutputs/0newEXEpaths. Final executable contains
the tested new outbox barrier. Physical phone/file transfer, normal desktop/media,
two-machineLAN/DirectP2P/deployed checks NOT RUN; Flutter excluded.

Changed sources: transfer/client.go, outgoing_controls.go; network/presence.go;
ui/server.go, chat_forward.go, web/app.js. New transfer/outgoing_data.go,
archive_context.go +3transfer tests; network/transfer_peer_context_test.go;
ui/outgoing_data_test.go and web/outgoing-data.test.cjs. This report and3development
records updated. Root build/p6-outgoing-data-baseline contains10beforecopies +8new
paths/18owned,1038unrelated starting files preserved, sourcefreeze/tests/reviews/
binaries/live evidence and slice.patch. Rollback only hash-matched beforecopies
and unchanged new paths; selected hunks after later work. Never reset maintainer
inputs or prior slices. Rebuild samefixedoutputs after rollback; reverting restores
contextless sends and automatic retries on lost responses. No data migration,
SDK/dependency/Android edit, real settings, commit or push.

P6 remains IN_PROGRESS. Next: pure root binding/retained audioReadinessWorkflow as
an exact child of localHTTPRun (not a sixth listener), without enabling or probing.
Then incoming-media lease/notification and native NFC ownership; classify scanner
and rescan handoffs. Existing WASAPI capture is already synchronous/request-owned;
retain detector thresholds/approval and never start capture for this work. P7
native/race/toolchain/hardware gates remain; no dynamic UI/public SDK gate waiver.


## Root-owned audio workflow - fifteenth slice PASS (12 December)

The existing audioReadinessWorkflow is now an exact child of localHTTPRun, bound
after exclusive HTTP reservation and before listening. Partial startup/rollback
retains that child. Resource-only/headless mode skips it; the five-listener host
is unchanged. Binding reads no configuration, probes no model, enables nothing
and starts no capture. Existing WASAPI/request/COM ownership and thresholds stay.

- Separate lifecycle cancellation/admission from the state mutex.64bounded leases
  retain config/probe, one worker/one pending event and synchronous overflow emits
  through actual completion. Transfer the accepted submit lease to its worker;
  no capacity hole or unbounded queue. Root Shutdown waits only within its caller
  budget even when a callback holds state; no decision/reset/mediaStop on cleanup.
- Keep3s probe budget, opt-in state, typed events, sequence/epoch dedup and the
  existing strong disable/endSession publication fence. Production emit remains
  the bounded in-memory Activity Log append, not native/model work under the
  state mutex. Root/session checks prevent late config from starting a probe.
- A new root cannot adopt old/unmanaged capture sessions. Captured owner and
  epoch fence delayed stop/disable calls across rebind, including same session ID.
  At full64capacity, immutable current-session cancellation still invalidates the
  probe. A rejected desired-state change returns503 instead of claiming success;
  its previous enabled choice stays visible. Ordinary response JSON is unchanged.
- A deterministic capacity RED proved the earlier end/disable hole, followed by
  GREEN for correct/wrong-session cases. Cached cancellation is signal-only and
  outside locks; actual workers/callbacks remain retained. Expected-owner admission
  prevents the subsequent invalidation/rebind race. No new grant/permission model.

PASS25newGo groups +6existingworkflow/slowstream groups, three integrated repeats
2.717s;1,000mock idle cycles; fullWindowsGo28 PASS113.081s and JS603 PASS3.290s
harness. Independent review, gofmt/diff PASS. Fullvet FAILsame6nativewarnings,
verified against unchanged source; race BLOCKEDCGO0/no compiler; minimumGo,
physicalaudio/Ollama/normaldesktop/two-machine/deployed checks NOT RUN. Flutter
excluded. Previous H: native directory Rename concern remains open.

Current fixed desktop/MCP build and same-PC headless/CLI/four-MCP compatibility
PASS:12commands+6savedreads add0adapterrequests;2explicitSIMULATED readings,
restart/freshselection/revoke/oldselection denial, gracefulexit0/closed/EOF. All
owned children closed.30s idle16,412,672-16,457,728bytes working set/215-216handles/
9-11threads/unchanged sampledCPU0.109375s;6commandpairs36.49-82.34ms, no SLA/soak
claim. DesktopD610AF48...A7FE2B01; MCP unchanged857066C7...7201F7B; same2outputs,
0newEXEpaths. Workflow headless-skip is also exercised through actual HTTP startup
in composition tests; active workflow/capture paths use mocks, no hardware.

Changed source audio_workflow.go/local_http_runtime.go; new audio_workflow_runtime.go
and3newtests (lifecycle, independent review, HTTP child). This report and3development
records updated. Root build/p6-audio-workflow-baseline:7before-snapshot paths
(including unchanged server.go reserved before response wiring) +4new/11owned,
1049unrelated files preserved, hashes/sourcefreeze/RED/GREEN/reviews/tests/binary/
live evidence and slice.patch. Rollback only hash-matched beforecopies/unchanged
new paths, selected hunks after later edits; never reset earlier P6/maintainer work.
Rebuild samefixedoutputs if reverting. No data migration; reverting restores the
unowned worker and capacity-sensitive invalidation. No SDK/dependency/Android/
realsettings/commit/push changes.

P6 remains IN_PROGRESS. Next retain incoming-media lease/notification and local
native NFC jobs under the existing localHTTPRun; no sixth listener or new global
registry. Keep root shutdown silent, existing R02 approval/peer/session checks,
normal explicit denial/Stop notifications,8s NFC HTTP timeout/native-busy/gateway
routing and no forced PC/SC stop claim. Disposition rescan wrappers and explicit
scanner launch as an operator-owned OS handoff. Then close final P6 integration
and bounded-soak evidence; P7/native/race/physical gates remain separate.


## Local media timers and native jobs - sixteenth slice PASS (12 December)

Reuse localHTTPRun for one bounded background child, bound before ingress and
skipped in resource-only mode. No sixth listener, registry or transport.64slots,
no queue, and one local NFC native job. Startup sentinel retains partial binding;
root cancellation closes admission immediately and one drain joins real completion.
Shutdown callers never enter the authorization mutex or wait beyond their budget.

- Media request and separate notice contexts derive the captured owner. Preserve
  R02 peer/resource/scope/request/replay/expiry checks and existing response/wire
  formats. Normal denial/expiry/Stop can send a live exact-request notice after
  request cancellation; replacement/root cancellation invalidates that notice.
  Root cleanup silently invalidates approval/UI state, with no new stop packets.
- Timer factory/channel/Stop/callback/notice remain retained outside the state
  mutex. Stop(false) is not completion. Exact task/request/owner checks fence old
  timers. Capacity failure closes authorization before releasing a token or SDP.
  Failed binding cannot adopt legacy state; its real legacy timer workers also
  remain joined. Pure binding starts no capture, probe or configuration read.
- Local NFC keeps the unchanged PC/SC provider/TryLock and8s HTTP timeout. Timeout
  or cancellation discards that attempt's result but retains the native job until
  the provider and cleanup return. A subsequent local request stays busy. No UID
  cache, gateway fallback or forced native-stop claim. Configured gateway retains
  precedence and its existing GET/validation/request context and JSON behavior.
  A missing/stopped HTTP owner refuses local native activation.
- Profile rescan synchronously hands off to the already retained/coalesced
  discovery callback. Fixed wiaacmgr.exe is an explicit operator-owned OS UI
  handoff: Start + process-handle Release, no detached Wait or Kill. opened means
  launch accepted, not successful scanning or independently verified handle close.

PASS20newGo groups/three repeats,1,000idle owner cycles, existing R02/HTTP/audio
regressions, fullWindowsGo28, JavaScript603, gofmt and diff. Exact timings and
current fixed-binary evidence are recorded below. Fullvet FAILsame6verified
unchanged native warnings; race BLOCKEDCGO0/no compiler; minimumGo/real media,
NFC/scanner/phone/normal desktop/deployed checks NOT RUN. Flutter excluded.
Self-review PASS after retaining legacy timer cleanup on failed bind; final diff
independent review NOT RUN because delegated reviewers could not continue.
Earlier independent read-only design findings were applied. H: Rename stays open.

Changed: ui/incoming_media.go, incoming_media_handlers.go, local_http_runtime.go,
server.go; new local_background_runtime.go, local_device_reads.go,
incoming_media_runtime.go and their3testfiles. This report and3development records.
Evidence root build/p6-local-background-baseline includes8beforecopies +6newpaths,
source hashes, test results, self-review, native-vet disposition and slice.patch.
Rollback only hash-matched beforecopies/unchanged new files, using selected hunks
after subsequent edits; preserve prior P5/P6 and maintainer plan. Rebuild the same
fixed outputs if reverting. No data migration. Reverting restores unowned timers,
native reads and scanner Wait. No dependencies/Android/SDK/real settings/commit/push.

P6 remains IN_PROGRESS for the final combined lifecycle/no-activation gate and
bounded headless restart/idle soak. P7 native/race/toolchain/hardware gates stay
separate. No new UI/public SDK or physical/native-stop certification.

Automated evidence: focused harness 6.457s; full Go 129.297s; JavaScript harness 3.324s. Commands: existing offline run-tests.ps1 focused/go/js; go vet ./...; git diff --check.

Current fixed desktopA210FF34...DCB5889/MCP unchanged857066C7...7201F7B PASS;
0newEXEpaths. Actual same-PC headless/CLI/four-MCP/restart/revoke/exit0/closed/EOF
PASS;12commands+6savedreads add0adapterrequests;2explicitSIMULATED reads. Allowned
children closed.30s idle16,134,144-16,162,816working-set bytes/178-179handles/
9-10threads/unchanged CPU0.03125s;6commandpairs42.47-81.83ms.
This is a short compatibility observation, not a long soak or latency SLA.


## Final root integration - seventeenth slice PASS (12 December)

Found and reproduced a root rollback-order defect: cancelRoot's original defer
ran after child joins. Startup failure could leave sibling providers accepting
work while a local child drain waited. The actual failed AppLauncher startup with
a blocked fake timer was RED, then GREEN after root notification moved before the
join. No native/window/physical provider was activated by that regression test.

The private stopRootOwner helper now signals root before each of8existing deferred
owners (control, diagnostics, discovery, calling, transfer, IoT, WAN, automation).
Existing reverse order and per-owner2s caller budgets remain. Optional control
Close errors now produce nonzero exit/static diagnostic instead of being ignored.
RunContext calls only its configured signal-only root hook before local/tray joins;
standalone cleanup never takes the legacy os.Exit fallback. No new owner registry,
transport, settings, grant, media operation or public contract.

PASS7newgroups/three repeats9.653s harness, including combined real loopback HTTP
with fake workflow/media/NFC,1000actual HTTP lifecycle cycles and1000saved snapshot
reads. Cancellation reaches all siblings before waiting for uncooperative native
work; late UID/decision/notice cannot become a success. Shutdown retains honest
pending state until real return. Tests are not a native/hardware-stop guarantee.
Final self-review strengthened the late-UID assertion; production behavior did not
change. FullGo28 PASS203.074s; JavaScript603 PASS3.846s harness. Gofmt/diff PASS.
Fullvet FAILsame6native warnings verified unchanged; race BLOCKED(no CGO/compiler);
minimumGo1.23 NOT RUN(installed1.27, +path refuses download). No dependencies added.
Final diff independent review NOT RUN; root self-review completed.

Current fixed desktop28F1FF80...83B88CC/MCP unchanged857066C7...7201F7B built PASS;
0newEXEpaths.300s current-source headless soak, five extra restarts and final
CLI/MCP exit evidence PASS after the harness correction below. No default desktop, real LAN, camera/mic/NFC/scale,
Ollama or Flutter test. Physical recognition/scale accuracy remain NOT RUN. Prior
H: native Rename concern remains open; C: temporary-file passes do not close it.

Changed main.go, ui/launcher.go/launcher_shutdown.go; new root_cleanup.go,
root_cleanup_test.go, ui/p6_integration_test.go and4continuity records. Evidence
root build/p6-final-integration-baseline:7beforecopies+3new/10ownedpaths; root
inventory16boundaries, RED/GREEN/final freeze/tests/native warnings/builds/live.
Rollback only hash-matched beforecopies and unchanged new paths, selected hunks
after later work; never reset prior slices or maintainer documents. Rebuild same
fixedoutputs after rollback. Reverting restores delayed root cancellation and
ignored optional-control cleanup faults. No data migration, install, commit/push.

### P6 exit checklist (source/synthetic scope)

| Required criterion | Current evidence |
| --- | --- |
| Same authority, no model/GUI; attach/detach/two clients | PASS current-build CLI/IPC/MCP and repeated saved reads |
| Read/deny/revoke/selection identity | PASS pinned local simulator/selection restart and approval-required paths |
| Startup/readiness/rollback and provider cleanup | All16previous slices + seven combined root tests PASS; hardware limits explicit |
| No implicit activation, bounded state/events/scans | Headless constructors/routes/cache tests PASS;1000HTTPcycles start0providers; no extra listeners |
| Idle/soak and graceful shutdown | PASS304.440s measured window plus five extra restarts on corrected short rerun |
| Compatibility | FullGo28/JS603/four-tool schema golden PASS; native/default-desktop/physical evidence NOT RUN here |

P6 source gate remains incomplete until the two request-tail gaps below are closed. P7 remains
a separate core readiness gate: R01-R21 disposition, six native warnings, race,
minimum toolchain, dependency/security/license review, load/native/physical evidence.
Do not infer P7 readiness or authorize dynamic UI/public SDK from P6 passing.

Final inventory addendum: P6 remains IN_PROGRESS after this slice even if the soak
passes. Two request-owned tails need one final small correction: Workspace.Check
must drain its bounded completion stream after an encoder/write failure; explicit
extension Find must join its context.AfterFunc UDP-close callback when stop returns
false. No new root framework is needed. Cover with a failing writer/blocked fake
provider and an injected blocked close callback; no real phone/model/LAN socket.

First live harness FAIL retained:304.440s/31samples completed,30extra saved MCP
reads and final adapter counters showed exactly2explicitreads/1pair/1revoke. Tail
then mishandled an omitted empty extension_capabilities list. Test-only fallback
for the optional empty list fixed; no production contract changed. Corrected34.014s
short run +5extra graceful restarts PASS,12two-clientcommands+6savedreads plus3soak
reads add0source requests; restart/revoke/exit0/closed/EOF PASS. Allownedchildren
closed. First304s working set16,138,240-16,564,224bytes, handles172-176, threads7-9,
CPU0.0625->0.125s; one loopbackTCP/0UDP/0window throughout. Small retained heap
variation is measured, not a leak/SLA claim. Raw failure and passing rerun separate.


## Request-tail completion and P6 exit - eighteenth slice PASS (12 December)

Closed both final inventory gaps through existing request ownership, without
adding a global runtime/registry. Workspace Check now receives a child request
context. A response encoder failure cancels it and drains the bounded completion
stream until its local/phone workers actually return. The admitted HTTP owner
therefore retains real cleanup even after a lost browser response. Busy remains
until completion; saved views make no new request and cancelled late battery data
is not accepted. Existing NDJSON, status, approval and selection contracts remain.

Explicit extension Find rejects nil/already-cancelled contexts before interface
work, rechecks after validation, and joins its AfterFunc native Close callback.
Stop(false) is not completion. Normal cancellation, repeated/concurrent joins and
one1000cycle test pass; no state lock spans native Close/wait. The existing8s
window, candidate identity/dedup/expiry and authenticated pairing stay unchanged.
No multicast/LAN socket was opened by these tests; all native close ports are fake.

Actual HTTP RED retained: Shutdown previously returnednil while a fake phone still
ran after encoder failure. GREEN after the drain change. PASS5newgroups/3repeats
plus4existing Workspace/discovery groups, fullWindowsGo28/192.625s, JS603/3.975s,
self-review/gofmt/diff. Fullvet FAIL6verifiedunchanged native warnings; race BLOCKED
CGO0/no compiler; minimumGo1.23 NOT RUN. Flutter excluded by maintainer. Independent
final diff review NOT RUN because delegated workers were unavailable; self-review
completed. Earlier H: native Rename concern remains open, not hidden by C: tests.

Final current fixed desktopAD634DF6...B1107483/MCP unchanged857066C7...7201F7B PASS,
0newEXEpaths. Actual final-binary headless/twoCLI/fourMCP/restart/revoke/exit0/closed/
EOF PASS;12commands+6savedreads add0source requests,2explicitSIMULATED readings,
allownedchildrenclosed.30s working set16,510,976-16,527,360bytes/178-179handles/
10threads/unchanged sampledCPU0.09375s; commandpairs34.29-110.21ms, no SLA claim.
The preceding17build's304.440s window/31samples and corrected five extra graceful
restarts stay separately scoped. Those paths are unchanged: neither final modified
operation is registered in headless mode. Do not relabel the earlier build hash as
the final build or erase its first harness failure. No physical/deployed proof.

Changed ui/resource_workspace_handlers.go and network/extension_discovery.go;
new ui/workspace_request_tail_test.go and network/extension_discovery_cancellation_test.go;
this phase report and3development records. Root build/p6-request-tail-baseline has
6beforecopies+2new/8ownedpaths, exact hashes/RED/GREEN/freeze/review/full tests/native
warnings/fixed builds/live evidence and slice.patch. Rollback only hash-matched
beforecopies/unchanged new files, selected hunks after later work; preserve all
prior slices/maintainer documents. Rebuild samefixedoutputs if reverting. Reverting
restores early HTTP retirement and unjoined callback cleanup. No data migration,
SDK, dependencies, Android, real settings, commit or push.

### Final P6 gate disposition

P6 scoped Windows source/automated execution gate PASS: same per-user authority,
opt-in GUI-free/model-free runtime, bounded command/state/event paths, attach/
detach/two clients, explicitread/deny/revoke/fresh selection, retained rollback/
provider cleanup and no implicit capture/phone/gateway/model activity. Original
four MCP schemas and full Go/JS compatibility preserved.1000HTTP cycles and the
measured idle/restart observations above meet this phase's synthetic scope.
Default desktop physical media, native Ctrl+C/tray integration in the packaged
app, LAN/DirectP2P and deployed builds remain NOT RUN here; prior scoped evidence
is historical, not renewed hardware verification. Headless still links internal/ui
composition/assets; this is operational independence, not completed package extraction.

P7 is the next separate readiness gate. Six native-vet warnings, race/compiler,
minimumGo, allR01-R21 disposition, dependency/security/license review and measured
load/native/hardware checks remain. P2 Android is held; no security waiver, Windows
service/session0 claim, new dynamic UI or public SDK follows automatically from P6.
