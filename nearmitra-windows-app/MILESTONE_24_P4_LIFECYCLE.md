# P4 - Resource policy, lifecycle, sessions and groups

Updated: 10 December 2026. **COMPLETE for the execution plan's source and automated exit gate.** Native vet/race/toolchain and physical verification remain explicitly gated for P7; this is not deployed-build certification. P2 Android work remains held. Flutter is excluded by the maintainer for current Windows work.

## Implemented production paths

| Path | Result |
| --- | --- |
| Portable admission -> actual WASAPI handler | Exact principal/request/operation/action/selection policy; allow/deny/approval_required; one host-wide exclusive holder. Bind actual endpoint after startup and retain capacity through native cleanup/COM return |
| Adapter read dispatch | One retained worker outside the state lock; existing timeout and saved-grant generation reject stale results. Uncooperative work retains capacity until return |
| Local Ollama metadata | Two shared slots per process, no queue; existing config/locality/model checks and bounded metadata request preserved. No inference or permission grant |
| Incoming Windows media | Existing Go approval owner plus browser contradiction guards and request-owned32-entry ICE journal/16-event cursor batches. Queries do not renew permission |
| Native audio cleanup | Classify Stop API acknowledgment/failure/unknown separately from cancellation intent and owned Release completion. Existing Activity Logs consume the result; physical stopping is not inferred |
| CCTV state readers | One mutex-protected six-scalar snapshot; HTTP retains its four existing fields, native readers reuse the snapshot. No frames/callbacks copied |
| Remaining stream signaling | Actual PushStreamSignal -> immutable journal -> existing poll route -> SignalFeed -> existing media controllers. Independent authenticated-local UI cursors and delivery ownership replace the unbounded destructive queue |
| Call lifecycle | Stable private call generation survives the public duration-clock reset. Conditional Answer/End/Decline and late Invite results cannot mutate a replacement call. CallState remains the owner |

Policy reuses supported R02 approval/expiry, adapter grant retirement, one-use Job approvals and scale configuration revisions. No unused general grant database or capture expiry derived from the local login token was introduced.

## Final signaling contract

Existing `/api/cctv/poll-signals`, `/api/cctv/signal` and call routes remain. Legacy successful JSON/status contracts are preserved; version1 uses local HTTP headers and adds event sequences only to negotiated responses. Nothing is added to Android wire messages or MCP schemas.

Bounds:128records/2MiB total/1MiB per event;16sequence positions per read;64readers;256flow claims and256used local flow IDs per reader;8h idle delivery retention and retired tombstones. These are delivery limits, not media grants. Encoding occurs before locking. Overflow, invalid scope/cursor and exhausted capacity fail explicitly. Fresh attach preserves safe unread pending events after the known loss barrier.

Before dispatch, Go binds the verified local principal, per-window ID, opaque token, epoch and selected flow. Wireless audio retains its existing wa-ID. Calls/CCTV use a separate local generation; begin precedes first signaling, including early ICE. Providers run outside locks, with64retained dispatch slots and one call-control slot across routes. Stop, detach or timeout cannot free still-running work. Cleanup is pointer/generation-bound. Browser reads serialize application and commit cursors afterwards; lost HTTP replies can retry reads, never the originating command. Resync stops dependent sessions; R02's separate journal and local preview remain independent.

Legacy clients share one compatibility cursor. Legacy polling cannot drain modern-owned events; legacy signaling/call lifecycle mutations cannot bypass their delivery owner. Unowned Wireless ICE can reach multiple readers only for bounded passive staging; one reader claims its invitation. Routes, claimed IDs, wire correlation and local bearer possession are not authenticated remote identity. Missing Android call/CCTV session echoes remain a P2 interoperability/security boundary.

Group contracts are **test-only**, over real admission leases: independent grants/members, required rollback versus best effort, no substitution, cleanup retention, member Stop/revoke and independent volume authority. Explicit reference clock/window, offset, drift, jitter, phase and unknown measurements prevent synthetic timing from being reported as physical synchronization. No production GroupManager or group UI is claimed.

## Exit evidence

| Required gate | Result |
| --- | --- |
|20concurrent exclusive attempts | PASS: at most one holder; full suite includes admission tests |
| Groups/partial failure/Stop/revoke | PASS: existing7groups plus6timing/control groups; no hardware |
| Event isolation/lifecycle | PASS:15journal groups,3actual call-handler groups,8CallState groups and25new browser tests; exact scope/replay/overflow, same/different-peer stale cleanup, delayed providers, legacy denial and fast acceptance covered |
| Full regressions | PASS `go test -p 1 -count=1 ./...`:25tested packages/104.146s; JS592tests/48files/9.416s |
| Vet/race | Resource+calling vet PASS. Full vet FAIL:6unchanged native unsafe-pointer warnings. Race BLOCKED:CGO0/no C compiler. Both explicitly gated for P7, not suppressed |
| Builds | PASS1.582s; only the existing `build/current/NearMitra.exe` and `NearMitra-MCP.exe` overwritten. MCP binary hash unchanged |
| Actual current desktop | PASS ownedPID20228: local401/403, cached state, four CCTV fields, R02 legacy/negotiated controls, all tested served assets match source |
| Actual signal path | PASS TCP43889 -> Go journal -> current SignalFeed: two synthetic ICE metadata events delivered twice to owner, zero to other reader; two same-cursor replays, zero duplicate applications; wrong owner/stale release409; legacy cannot drain modern |
| MCP | PASS initialize/exact four schemas/tools/read-only metadata/four cached Workspace reads/EOF; closed desktop reports unavailable |
| Conservation | Owned app stopped; synthetic config/WAN/history hashes unchanged; no installed app or real resources touched; HEAD/index unchanged |

Real camera/microphone/native stopping, Android phone interoperability, physical synchronization, scale accuracy, model inference, two-machine LAN/DirectP2P, minimum Go1.23 and deployed binaries: **NOT RUN**. No Win32 visual-rendering or race-detector claim. Flutter: **NOT RUN by maintainer instruction**.

Root evidence directory: `build/p4-closure-baseline` (outside the module). It retains commands/results,23-path ownership manifest,14beforecopies, reviews, source/build hashes and live checks. Earlier patch roots remain intact. Credit/approval-service and cache setup blocks executed no tests. Earlier new-test oracle/fixture failures were corrected and retained; the final full suites pass.

## Changed files and rollback

Final increment: `internal/calling/signaling.go`, new `session_control_test.go`; new `internal/resource/group_timing_control_test.go`; `internal/ui/server.go`, new `stream_signal_journal.go`, `stream_signal_journal_test.go`, `stream_signal_handlers.go`, `stream_signal_handlers_test.go`, `stream_signal_test_helpers_test.go`; existing `media_audit_test.go`, `incoming_media_test.go`, `incoming_media_events_test.go` retain their assertions via the new non-consuming test helper. Browser: `app.js`, `index.html`, `nearby-call.js`, `wireless-audio.js`, `call-source.test.cjs`, new `signal-feed.js`/`signal-feed.test.cjs`. Same four phase/development documents.23paths:14modified/9new. Combined P4 ownership:57paths; prior P3 and maintainer changes preserved.

Rollback only after draining owned media/dispatches. Verify current after-hashes against the manifest, restore this increment's14matching beforecopies and remove only its9unchanged new files. Reverse older overlapping slices in reverse order. Never reset mixed files to HEAD. No persisted grant/schema changed; rollback restores the older queue and removes its containment. Rebuild only the same two outputs when required.

Next authorized phase: P5 extension runtime. Preserve pinned identity, grants, temp/Job contracts, saved-only MCP/Agent behavior and no new dependency without approval. P7 readiness must pass before dynamic UI; analyze the complete NearMitra_AI_Desktop_UI reference then. Public Go/Python/Android SDKs and developer documentation remain last. No commit/push/deploy occurred.
