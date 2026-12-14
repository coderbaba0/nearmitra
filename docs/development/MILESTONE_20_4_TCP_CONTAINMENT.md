# Milestone20.4 — Bounded TCP ingress (R06) and explicit signaling target (R19)

2026-12-06. P0 Autonomous Execution Plan. State: **PASS for source/automated acceptance**. Baseline remains `develop` at `c2f026bf9148683ca50de7c4137145319ccef250` with accepted R01/R02 and20.3 working-tree changes. No commit/push/dependency/full application build or physical-resource test.

## Actual path and changes

Before: `TransferServer.acceptLoop` read mutable listener/stop fields across restart, started an unlimited goroutine per accepted socket, and `handleConnection` used unbounded ReadBytes/newline followed by an unbounded ReadAll fallback. No initial read deadline existed. Stop closed the listener only. A timeout with partial input had no safe bounded framing rule. Malformed JSON logging included raw payload bytes.

Now: `Start -> startLocked -> acceptLoop(run) -> admitted handleConnectionContext(run.ctx, conn)`. Each run captures its listener/context. Admission and connection ownership are protected by the existing server mutex before creating a handler goroutine. A single global connection map includes unfinished old-generation handlers, so repeated Stop/restart cannot evade the bound.

| Bound | Production value / meaning |
| --- | --- |
| Initial JSON header |1MiB cumulative wire bytes, including delimiters/leading blanks; no payload-size cap implied |
| Initial read |10 seconds; timeout/error never promotes partial JSON into a request |
| File payload read |30-second sliding idle deadline per underlying socket read, independent of total transfer length |
| Control/ACK write |15 seconds; delivery ACK receives a fresh deadline after file storage |
| Concurrent accepted handlers |64 across current and still-running previous generations; excess sockets closed without a new handler goroutine |
| Stop join |Up to1 second after cancelling the run and closing its listener/accepted sockets; slots remain until callbacks actually return |

`readTransferHeaderLimit` uses bounded ReadSlice fragments, supports normal LF/CRLF and complete JSON terminated by clean EOF, and preserves bounded leading blank lines. It returns only the first nonempty header, leaving the same buffered reader and all following binary bytes intact. All active Android send sites inspected send newline-delimited headers before binary bytes; no Android source or wire fields changed. Malformed-header logs now omit raw bytes. Chat payload logging elsewhere remains R21, not resolved by this change.

File data uses the existing staging/storage/ZIP/path checks and declared-size logic. An8MiB fixture is larger than the header cap and succeeds. Progressing transfers are not cut off by the initial header deadline. Stalled files fail, do not enter chat as delivered, and remove staging artifacts. No new maximum file size or archive expansion quota is claimed; R15 remains open.

Stop cancels the run, snapshots and closes its sockets outside the state mutex, and waits on a bounded completion channel. No unbounded waiter goroutine is spawned for a blocked callback. Old completion removes only its own connection/run ownership. Unexpected listener failure cancels/closes that run and allows restart. Existing long AI generation derives its context from the admitted run; the old explicit OnAIRequest callback signature is unchanged.

R19: `handleCCTVSignal` now rejects a missing, nonstring or invalid `target_ip` before config/discovery/provider dispatch. It no longer falls back to the first discovered peer. Existing selected-target UI and signal payloads are unchanged. This is explicit route selection, not authenticated peer identity. Future kernel resource references still require their own identity/permission contract.

## Exact source files

- `internal/transfer/ingress.go` new: bounds, bounded framing, per-run lifecycle/admission and file idle reader.
- `internal/transfer/server.go`: delegates lifecycle to the new implementation, uses bounded header/read modes and parent context, refreshes ACK deadline; redacts malformed raw header logging. Existing transport type/field names, resource policy, callbacks and binary payload storage remain.
- `internal/transfer/ingress_test.go` new:11 focused tests with ephemeral TCP/net.Pipe/synthetic tempfiles and injected shorter time bounds.
- `internal/ui/server.go`: only this slice's removal of the first-peer signaling fallback; preserve allR02/20.3 mixed hunks.
- `internal/ui/signal_selection_test.go` new: missing/invalid explicit targets fail before any config/provider/network operation.

No other source file belongs to20.4. Existing earlier slice changes remain attributed to their reports.

## Test evidence

| Command / case | Result |
| --- | --- |
| `go test -count=1 ./internal/transfer -run '^TestTransferIngress'` | PASS,11 tests; final focused package13.315s |
| Header framing | PASS: fragmented LF/CRLF, clean EOF, blank-only rejection, cumulative byte cap/delimiter, oversize+blank flood, non-EOF error and valid-JSON-prefix timeout with zero dispatch |
| Admission/lifecycle | PASS: injected four-slot exhaustion and release, Stop closes admitted sockets, restart/old cleanup, blocked callback remains counted, unexpected listener failure/restart |
| Writes | PASS: client not reading ACK cannot keep a handler forever (short injected write deadline) |
|8MiB generated binary | PASS: SHA-256 matches, storage precedes delivered ACK, sender/size retained, no staging debris |
| File idle | PASS: continuous payload outlasts initial header deadline; stalled payload produces failed ACK, zero saved chat entries and no partial-file artifact |
| `go test -count=1 ./internal/ui -run '^TestCCTVSignalRequiresExplicitTarget'` | PASS,0.273s; invalid/missing routes cannot consult nil config/discovery or dispatch |
| `go test -p 1 -count=1 ./...` | PASS, exit0,55.839s; all packages including existing MCP smoke |
| Full Windows JavaScript suite | PASS,33 files,312 tests,0 failures/skips,2.467s |
| `flutter test --no-pub --reporter expanded` | PASS,136 tests,exit0,20.308s |
| `git diff --check` | PASS; existing LF/CRLF notices only |
| Android physical reconnect/file/media, two-machine LAN/Direct P2P, application builds/deployment | NOT_RUN |

All fixtures are local and generated; no private file, physical resource or actual phone was contacted. Existing regression tests cover chat/reactions/quotes/avatar, file/folder framing, AI permissions/streaming, call and wireless signaling. A test process uses isolated settings and existing offline toolchain/cache. No race-free claim; the audit's native race/compiler and full-vet debts remain open for P7.

## Residuals and gate

This bounds socket/header exposure; it does not authenticate legacy Nearby claims (R03), migrate Android trust (R04), certify production WAN trust (R17), solve file/archive quotas (R15) or redesign root shutdown (R08/P6). An arbitrary noncooperative callback/non-context-aware provider may remain alive after Stop's bound; closing a socket does not terminate Go code. Its slot remains retained and repeated generations stay bounded. Native completion and global provider admission remain P4/P6 work. No new grant or sensitive action is authorized from discovery/IP alone.

P0 source gate requires this slice's full regressions before advancing to P1. Deployed/hardware status stays separate; known R03/R04/R17 are explicitly retained in the risk register. Core extraction starts with cached extension observations and golden contracts, not native capture or a new UI.

## Isolated rollback

Reverse only20.4 `transfer/server.go` lifecycle/header/context/ACK changes together with new ingress.go/tests; restore the old lifecycle functions as a unit if necessary. Restore the removed CCTV target fallback only if intentionally accepting the reopened wrong-peer risk. Preserve20.3 authenticated local ingress, allR01/R02 hunks/tests/reports and unrelated maintainer files. No settings/schema migration. Never restore whole `ui/server.go` or reset the working tree. No rollback applied.

## 7 December followup — explicit remote-control target (R19)

The original R19 fix above applied to `/api/cctv/signal` only. A later source check found `/api/cctv/remote-ctrl` still picked `discovery.GetPeers()[0].IP` when `target_ip` was missing, after ignoring JSON decode failure. That separate handler sends the existing camera/torch/microphone controls. This addendum preserves the original evidence and closes that additional selection fallback; it does not claim the historical signaling fix covered every CCTV operation.

`handleCCTVRemoteCtrl` now delegates to the actually consumed private sender helper. Malformed input, a second JSON value/trailing invalid data, and absent/nonstring/invalid IP return400 before discovery/config/provider access. Exactly one object with trailing whitespace remains valid. The first-peer fallback is removed. Explicit IP, action/value and existing SendCctvCommand normalization/wire format are preserved; unknown actions/fields are not silently repurposed. The diagnostic records a static attempted request and validated IP, omitting untrusted action/value/error data.

The current browser's `triggerRemoteHardware` already sends the IP matching its selected remoteCctvSession, so production JavaScript is unchanged. Its session object is not proof of authenticated identity, NearMitra approval or active/decoded capture. New tests execute that shipped function with mocked fetch: missing/stale/disconnected selection sends nothing; valid torch/microphone booleans and camera switch remain exact; changing selection while a request is pending does not retarget or resend it.

Owned files: internal/ui/server.go; new internal/ui/remote_control_selection_test.go and internal/ui/web/remote-control-selection.test.cjs. Existing status/decision/risk files and this report only. Root build/p0-remote-control-baseline contains before-copies, hashes, exact owned diff and regression evidence. Expected RED reproduced malformed-input fallback into nil discovery; after the fix2Go tests/20cases (16negative,4valid), existing incoming-media/privacy/selection gate and independent review PASS. Focused browser22PASS; full JavaScript406PASS/0fail3.373s. WholeGo22tested packages PASS78.463s (offline/isolated profile/all physical flags0); Flutter136PASS21.022s, --no-pub. Native full-vet6warnings/raceBLOCKEDCGO0 remain outstanding, no waiver.

Same fixed desktop/MCP builds PASS1.420s; desktop416392E3D92746B2BF4A690E6E9AABE034392E376675CCE4A172F0F5FFE381EE, MCPunchanged5D2DB42B0260741B989ADB806610A6264F96E3A70A8726DBDE2B4C1AFA0C431C. No release/install/versioned copy. First live launch was BLOCKED by installed PID14964 on43880/43889; no installed-process/data mutation or API request was made. Maintainer then confirmed Exit; port preflight passed. Verified owned current PID11448 on an isolated persisted-WAN-OFF/loopback-backend profile handled eight invalid requests: all400, logs/chat/transfers unchanged. No valid control command was sent. Current UI/all4MCP schemas/4unchanged cached reads/0Check-devices/actions PASS; config/WAN bytes unchanged, no history/pending file. Owned process stopped by path/start/PID guard; closed-MCP unavailable/EOF PASS. Not graceful tray Exit or physical-control proof. Logs/results: build/p0-remote-control-baseline/live-*.json; screenshot build/current/p2-ui.png.

Compatibility/security limits: existing provider-error handling still returns the old optimistic200 `{success:true,action}`; this is not an ACK or proof hardware changed. Browser success wording and session authority are separate P4 debt. This slice introduces no identity/authorization protocol, new command/route/tool, Android change or permission. Valid IPv6 argument tests are mocked; physical phone/camera/mic/torch and real IPv6 connectivity NOT RUN. All negative current-build requests must fail before any control provider is reached; no valid physical command is authorized for this check.

Isolated rollback: compare the followup manifest, reverse only the target validation/fallback/private-helper/static-log hunks and remove unchanged new tests. Preserve the earlier signaling guard, local authentication, R02 approvals, transfer cancellation, privacy and other cumulative edits. Reintroducing fallback intentionally reopens wrong-peer dispatch and is not recommended. No data/settings migration or whole-file/reset operation; no commit/push.
