# M21p — Portable cached peer snapshot port

2026-12-06. **PASS for source/functional acceptance**, P1/P7 still pending. Same develop HEAD c2f026bf9148683ca50de7c4137145319ccef250; prior changes preserved. No dependency, staging, commit, full app build or real resource activation.

Workspace now receives `resource.PeerSnapshot`, a synchronous visitor over one already-captured cached batch, instead of raw models.Peer objects. Production composition still calls discovery.GetPeers immediately before owner.mu acquisition; that existing method copies and sorts the discovery cache. The UI producer captures those copies and projects only visited entries through unchanged workspacePeer. Each visit starts at index0, stops on false and retains no callback. There is no second full projected slice, new cache, discovery request, sorting/deduplication or identity policy.

Ordered selection and refresh consume portable values with their exact old predicates. Reselecting the current discovery key visits the SAME captured snapshot twice; it does not consume an advancing iterator. No-selection snapshots still acquire the cache but project no peers. Nil snapshot/discovery is empty. The existing HTTP picker still returns a nonnil [] with at most100 peers; it stops immediately after the100th append, before projecting a101st entry. Discovery/claimed IDs, names, route and reachability remain unverified observations rather than authentication or permission.

Owned paths: new `internal/resource/peer_snapshot.go`; `internal/ui/resource_workspace.go` peer field, producer, loops and composition; `resource_workspace_handlers.go` bounded peer visitor; binding-only edits in `resource_workspace_test.go`, `workspace_selection_test.go`, `workspace_ollama_port_test.go`; new `workspace_peer_port_test.go`, whose binding helper adapts the old source while behavior assertions remain unchanged. This report/continuity files include DEV-020. No native/audio/phone/provider/permission/session behavior or public DTO changed.

| Check | Evidence |
| --- | --- |
| Original raw-peer path characterization | PASS, UI0.275s, six tests plus existing Workspace regressions; baseline test SHA256 1B8F8E134CF7C757FE32FF062C3EF56362E2DA7944D040186994D5031733FC92 |
| After visitor wiring: same assertions + affected My AI/Workspace/scale/extension tests | PASS, resource0.605s/UI0.553s; new test binding-only final SHA753590517D83085673B4070AF0A3E0DDF228FE074E8F73328E0CAE60A2F6AD2D |
| Actual flow checks | Acquire-before-lock via TryLock; no-selection capture; first/middle match early stop; two scans/one capture; copied cache remains frozen; HTTP[]/100 cap/two original capture calls; nil discovery. Poison entries prove no projection beyond the stopping point without production test hooks |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0 / **54.919s**, offline installed toolchain/isolated profile |
| Full Windows JavaScript | **327 PASS**, 34 files, no failures/skips, **2.390s** |
| Resource import guard/vet and Linux amd64 test-only compile | PASS; no new import or Linux execution/full app build |
| Exact HTTP/Workspace/four MCP contracts | PASS unchanged in full suite |
| Source review | PASS: immediate capture, repeatable lazy iteration, cap, nil semantics, same ordering/policy and zero new I/O. Internal trusted port, not an authorization boundary |
| Preservation / diff | Ten R01/maintainer hashes and exact MCP golden/dependency/index unchanged; git diff --check / owned-new-file whitespace PASS |
| Flutter | Latest unchanged Dart gate136 PASS at M21e, not rerun here |
| Full vet / race | Six known native warnings FAIL / recorded environment BLOCKED; no waiver |
| Full app / real phone / deployed | NOT RUN |

Focused command: `go test -count=1 ./internal/resource ./internal/ui -run '^TestWorkspace|^TestPortableResourceContract|^TestResourceScale|^TestMyAI|^TestExtensionRoutesAndSharedWorkspaceProjection'`. Full Go/JS commands follow M21j. Hardware/model opt-ins off; existing MCP smoke compiles a temporary protocol executable and enumerates Windows audio metadata only.

Rollback this peer-port unit: restore raw callback/loops/HTTP projection, reverse the three fixture bindings and remove the two new files. Preserve M21a–o hunks. Before-p resource_workspace.go SHA6AE28D7705D16DF717573A177A5D5457811FB23D83630D5CFF56A176CCC74813; after-p F7B3C8A40AC7FEBB61286740BAE4655451B30DFED979959FD627F24A9FB0FDB2. No durable migration/rollback performed.

Next: replace the owner's raw phone reply with a lazy typed completion. Keep actual telemetry transport and raw-map/error classification at UI composition, and decode only after existing deadline/association checks. Then move the single authoritative Workspace owner with its mutex/epoch/busy/cancel fields; do not introduce mirrored state or public test-only setters.
