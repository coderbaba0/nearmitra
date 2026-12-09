# M21n — Configured metadata callback at composition

2026-12-06. **PASS for source/functional acceptance**; P1/P7 remain incomplete. Prior work and maintainer files preserved at develop HEAD c2f026bf9148683ca50de7c4137145319ccef250. No full app build, dependency, staging, commit or physical activation.

The Workspace owner's local metadata port now takes only context and returns the existing typed observation. It no longer receives AIConfig or owns a separate configuration getter. UI composition binds GetConfig and unchanged DiscoverLocalOllama. It reads one current AI configuration only when the existing local-check goroutine invokes the callback, using the same 90s workflow context and the provider's existing bounded local-only metadata client. Configuration is not captured at factory/startup or reread while building the result.

No constructor/cached read probes Ollama. Endpoint/model changed after factory creation are used by the next explicit Check devices. If settings change while metadata is being returned, the saved/workflow result remains labeled with the model actually checked. A nil cfgMgr still supplies zero AIConfig rather than consulting unrelated global settings. My AI behavior, supported providers, SharedAccess, redirects/timeouts, metadata parsing, generation and public contracts are unchanged. A found model proves metadata availability only, not inference/GPU execution or a grant.

Owned paths: `internal/ui/resource_workspace.go` local signature, removal of config field, callback invocation and production closure; signature-only bindings in `resource_workspace_test.go` and `workspace_copy_test.go`; new `workspace_ollama_port_test.go`. The cached-copy test retains its zero local-call counter; its obsolete direct config-getter trap disappears because the owner no longer has that port. The new actual-production tests cover configuration timing. No old behavior assertions were weakened. This report and continuity files include DEV-018.

| Check | Evidence |
| --- | --- |
| Original production composition before extraction | PASS, UI 0.293s, three new tests plus existing My AI/Workspace regressions |
| Same unchanged new tests after wiring, affected Workspace/scale/extension tests | PASS, UI 0.707s; characterization SHA256 161477B0E42B27C2AB22AE81BFEFAAEDE6C9F18B45BEA79538E81CE07512E15B |
| Fake metadata/phone evidence | Factory and repeated cache reads: 0 requests. Explicit check: exactly 1 selected endpoint GET /api/tags and 1 mocked phone request; old endpoint 0. Config changed in response: saved/workflow model remains original; next endpoint 0. Further cache reads add0. Metadata only, no generation; permissions/private data preserved |
| `go test -p 1 -count=1 ./...` shared N/O gate | **PASS**, exit0 / **52.994s**, offline installed toolchain and isolated profile |
| Full Windows JavaScript | **327 PASS**, 34 files, no failures/skips, **2.365s** |
| `go vet ./internal/resource ./internal/extensions` | PASS; full native vet's six known warnings remain FAIL, race environment BLOCKED |
| Existing HTTP/Workspace/four MCP schemas | PASS unchanged in full suite; exact golden preserved |
| Source review | PASS: same invocation timing/context/config consistency/nil fallback; no startup I/O or new permission |
| Preservation / diff | Ten R01/maintainer hashes, dependencies/index and exact MCP golden unchanged; git diff --check / owned-new-file whitespace PASS |
| Flutter | Latest unchanged Dart gate 136 PASS at M21e, not rerun in this Windows-only slice |
| Real Ollama / inference / real phone / full app build / deployed | NOT RUN |

Focused command: `go test -count=1 ./internal/ui -run '^Test(MyAI|Workspace|ResourceScale|ExtensionRoutesAndSharedWorkspaceProjection)'`. Full Go/JS commands follow M21j. All live activation opt-ins remained off. Existing stdio MCP smoke compiles a temporary protocol executable and enumerates Windows audio endpoint metadata only.

Rollback only this local/config signature/composition unit and two fixture bindings, then remove the new port test. Restore `w.local(ctx, w.config())` and the separate getter with its previous nil fallback; preserve all prior typed snapshot, selection, battery and scale-port hunks. Before-n resource_workspace.go SHA256 99B5FCCCF657FF45203F9B6403A80F6B63571763CB6F9097E01077B6C0C98F13; after-n 6AE28D7705D16DF717573A177A5D5457811FB23D83630D5CFF56A176CCC74813. No durable migration or rollback performed.

Remaining owner dependencies are cached peer projection and lazy typed phone completion. Move the sole owner after those real boundaries are prepared; no mirrored cache or exported test-only setters. P1 fixed namespace evidence is separately scoped by M21o.
