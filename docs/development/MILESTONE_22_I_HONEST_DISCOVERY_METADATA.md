# M22i — Honest outbound discovery metadata

2026-12-06. **PASS source/regression acceptance.** R13 is partially contained; P2/P7 remain incomplete. No full app build, device activation, dependency, commit or push.

## Active path and smallest change

`internal/network/discovery.go`: broadcastLoop -> sendBeacon -> one config snapshot -> private discoveryBeaconHeader -> existing single json.Marshal -> existing multicast, global broadcast and per-adapter subnet broadcasts. Header construction is inert; no network, settings singleton, hardware or model probe runs inside the builder. Broadcast timing, endpoints/interfaces and send behavior are unchanged.

Before: every periodic beacon claimed literal RAM16GB, GPU `Intel / NVIDIA Direct3D 12`, load18 and text/vision/embeddings/storage capabilities. Enabled AI also advertised the configured model plus an invented extra model (`gemini-3.8-flash`, `gpt-4o-mini` or `qwen2.5:latest`). None was established by runtime or hardware observation.

After: compute_info contains only the already-known Windows/GOARCH host description. Unsupported RAM/GPU/load/capability/model-list fields are omitted through their existing omitempty tags. Omission means unknown, not zero load/no capacity. No discovery-triggered polling or activation replaces those claims. The unused literal getSystemRAM/getSystemGPU helpers are removed.

All non-compute header fields are retained: legacy desktop/mobile ID/name/avatar aliases, InternetDeviceID, delivery ACK declaration, type, AIHost share intent, provider and model. In particular the top-level Model still uses GeminiModel even for other providers; correcting that separate legacy mapping is outside this patch. Those configured fields remain declarations, not evidence of installed models, inference success, GPU execution or authenticated identity. Manual pairing, TCP hello, incoming peer parsing, permission checks and all resource providers are unchanged.

## Changed files

- `internal/network/discovery.go`: extract actual header construction, remove unsupported assignments/two literal helpers. Scoped source diff10insertions/34deletions against the preserved source baseline.
- `internal/network/discovery_advertisement_test.go`: new no-network serialized-header tests.
- Internal reporting only: this report, H proposal, DEVELOPMENT_STATUS.md, DEVELOPMENT_DECISIONS.md and DEVELOPMENT_RISK_REGISTER.md. Prior G source/tests remain preserved, not repeated or rolled back.

## Executed evidence

Installed Go1.27.0/windows-amd64, project go1.23, GOPROXY=off/GOTOOLCHAIN=local/GOTELEMETRY=off. Config/data profiles under repository-root build/m22i-tests, outside the Go module; real cache paths captured before profile overrides. Existing physical/audio/Ollama/multicast opt-ins disabled. Only temporary fixtures/local test endpoints used, except the existing MCP smoke's read-only native audio enumeration; no capture.

| Command/check | Actual result |
| --- | --- |
| `go test -count=1 ./internal/network -run '^TestDiscoveryAdvertisementPreservesLegacyWireFields$'` before claim removal | PASS0.767s;17subcases over provider/enable/share combinations and empty config, comparing serialized unrelated fields with frozen old expectations |
| `go test -count=1 ./internal/network -run '^TestDiscoveryAdvertisementOmitsUnobservedComputeClaims$'` before fix | Expected RED exit1/0.976s;10subcases exposed the unsupported literal/model-list fields |
| `go test -count=1 ./internal/network` after fix | PASS exit0/1.268s; all network regressions, new27subcases included |
| `go test -p 1 -count=1 ./...` | **PASS exit0**, all Windows module packages; actual stdio MCP compatibility/IPC tests included, network1.320s |
| Full JavaScript `node --test --test-reporter=tap` over existing34testfiles | **327 PASS**,0fail/skip/cancel,2.343s |
| `flutter test --no-pub --reporter expanded` | **136 PASS**,exit0; R01 containment included; no dependency fetch |
| `go vet ./internal/network ./internal/extensions ./internal/identity ./internal/resource` | PASS exit0 |
| Git diff/new-file whitespace, preservation, dependencies/index/MCP golden | Final checks recorded in DEVELOPMENT_STATUS.md |
| Proposed new Nearby authenticated profile | NOT RUN/NOT IMPLEMENTED; H is design evidence only |
| Full native vet and race | Existing6native-warning FAIL / CGO0 race BLOCKED remain; unaffected checks not rerun or waived |
| App builds, phone/LAN/Direct P2P, cameras/mics, deployed binaries | NOT RUN |

New tests invoke the exact builder used by sendBeacon and serialize its result, without invoking sendBeacon itself or opening sockets. Source diff review establishes production wiring and unchanged routing; this is not an over-the-air packet capture or Android physical interoperability claim. Current Android source has no compute_info parser dependency; unknown external clients relying on invented optional values are not verified.

## Remaining R13 and compatibility limits

New portable Workspace authority already excludes legacy compute reports. Incoming discovery values remain untrusted peer declarations and are not promoted to readiness/authentication. UI's legacy literal hardware construction in `internal/ui/window.go`, streaming filter scores in `internal/streaming/cctv.go` and existing browser simulated presentations remain outside this narrowly scoped fix. Actual box pilot physical positives remain unverified. Do not close R13 globally or label deployed apps secure from this source patch.

## Isolated rollback

Before-source checkpoint: repository-root `build/m22i-baseline/discovery.go`, SHA8828CB5BCFB339B06AE7C59BBFDB5F3753C04BB8CD3BCCBD04B9F96010795FA5. After source SHA C8064AA6EF59C6B5330B72C8F7F0B5779843A00492EB614FB786979E81252793; newtestSHA0D905B707B931E1A3A1ADDBC5F5B9E6DA5B68AE4BAB5958EF3C2442089324DED.

Only if those current hashes and ownership still match, restore discovery.go from that pre-I checkpoint and remove the new owned test, then remove only I's reporting additions. Otherwise reverse the owned builder/call/assignment/helper hunks selectively. Restoring this slice reintroduces unsupported outbound claims; it does not affect a real store/schema or add trust. Preserve G, P0/P1, all other maintainer files and user build/evidence data. No rollback applied. Never repository-reset the cumulative diff.
