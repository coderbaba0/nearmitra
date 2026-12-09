# M21k — Portable Workspace selection effects

2026-12-06. **PASS for source/functional acceptance**; P1/P7 remain incomplete. Same develop HEAD c2f026bf9148683ca50de7c4137145319ccef250, existing work preserved. No dependencies, staging, commits, full app builds or hardware activation.

`resourceWorkspace.refreshLocked` now calls `resource.ReconcileWorkspaceSelection` with its previous selection and the already-matched discovery observation. The existing ordered model conversion/search remains in UI. The pure helper returns a detached next selection plus invalidate/reset-check/clear-last-success instructions. UI applies those effects under its original mutex and retains sole ownership of battery, workflow, epoch and cancellation. Actual consumers are cached snapshot, check admission, async result handling and reselecting the same peer.

Preserved behavior: no implicit selection; invalidation stays sticky; stable claimed-identity route/session changes invalidate but retain history; discovery-session changes/offline or a changed claimed identity reset battery/workflow, increment epoch and cancel; missing peers mark unreachable and invalidate, clearing last success only for discovery-session scope. Missing peers still do not reset epoch/workflow or cancel. Name/scope-only and stable-identity discovery-ID-only metadata changes do not invalidate. Repeated matching legacy-offline observations retain the existing repeated reset/cancel behavior. These are compatibility rules, not authentication or a new resource lifecycle policy; weaker legacy semantics remain P2/P4 risks.

Owned files: new `internal/resource/workspace_selection.go`, `workspace_selection_test.go`, `internal/ui/workspace_selection_test.go`; only the selection-effects portion of `refreshLocked` in `internal/ui/resource_workspace.go`; this report and continuity files (DEV-015). No provider, networking, permission, read admission, freshness, status or wire-schema change.

| Check | Result |
| --- | --- |
| Original UI characterization before extraction | PASS, 0.320s; 3 new tests / 26 table cases plus sequential missing/offline/reappearance, existing async/route/cancel regressions |
| Same unchanged tests after wiring + cached-copy regression | PASS, UI 0.232s; test SHA256 6F5D6861C6D4EB2A636D023D8D2E05C7D58AFFD0ADDCD8D1A3215F076E7DA589 |
| Pure decision tests | PASS, 16 selection cases plus nil-selection, input/output isolation and deterministic repeated calls; resource focused 0.918s |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0 / 74.775s, offline installed toolchain and isolated profile |
| All Windows JavaScript | **327 PASS**, 34 files, no failures/skips, 2.637s |
| Resource vet, import guard and Linux amd64 test-only compile | PASS; no Linux execution or full app build |
| Existing HTTP/Workspace/four MCP goldens | PASS unchanged in full Go suite |
| Independent source review | PASS, exact predicates/order/sole owner preserved; missing-peer detached assignment stays under lock with no escaped selected pointer |
| `git diff --check` and owned-file whitespace | PASS |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e; not rerun in this Windows-only slice |
| Full vet / race | Six known native warnings remain FAIL / recorded CGO/compiler environment BLOCKED; not waived |
| Physical/deployed/app build | NOT RUN |

Focused command: `go test -count=1 ./internal/resource ./internal/ui -run '^TestReconcileWorkspaceSelection|^TestWorkspace(Selection|RouteAndLegacyLease|DisconnectWhileAwaitingApproval|ContextEndsPendingCheck|Copy)'`. Full Go, JS and vet commands follow M21j. Existing MCP smoke performs endpoint metadata enumeration only, no capture; hardware/model opt-ins off.

Rollback only this refresh-effects hunk and the three new selection files together. Before-k resource_workspace.go SHA256 6991FB2574B34B198D31134945FF62F05432CE310E356342EB5188BCA16544C2. Preserve M21j's typed clone and previous SnapshotQuery/composition changes in the same file. No durable migration or rollback performed.

Next smallest actual orchestration seam: typed battery outcome application. Translate existing transport errors and whitelisted battery fields at the UI edge, retaining error/route/deadline precedence; move the pure result decision without moving providers, epoch/cancellation ownership or changing permission reports. A later sole-owner move can then inject portable callbacks; do not create a mirrored UI/Core state store.
