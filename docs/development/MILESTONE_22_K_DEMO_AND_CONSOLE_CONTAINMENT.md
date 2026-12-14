# M22k — Demo provenance and JSON console containment

2026-12-06. **PASS source/regression acceptance**; final module evidence is also recorded in DEVELOPMENT_STATUS.md. Independent R13/R22 security containment, no new dashboard or analytics feature. Live recognition accuracy remains unverified.

## Active findings

The shipped desktop uses main.go -> AppLauncher -> embedded browser. On DOM load it starts renderCctvVisionLoop. The loop passes the original decoded video to boxPilot.observe before display processing; it also animates seeded persons and overlays drawCyberHud on both live video and a generated standby scene. The graph uses generated sine/cosine values. emitVisionJsonTelemetry packages seeded examples as person/gender/count/thermal/crop data; old labels/export called these live detection/Vector DB input without provenance.

Existing RGB transforms, Sobel edges and frame differencing do operate on pixels. They do not establish person/gender classification, a temperature measurement, crop disease/NDVI or a verified box crossing. The separate box pilot remains its existing explicitly unverified path. Backend StreamState's dummy scores/diagnosis are retained legacy code and are not returned by the current /api/state map; NewMainWindow has no callers. This patch does not claim they currently leak through that HTTP response.

New R22 source finding: emitVisionJsonTelemetry includes an unverified peer name in source_device; renderVisionJsonConsole previously inserted JSON.stringify output directly into innerHTML. JSON serialization is not HTML escaping. A synthetic prepatch VM test confirmed hostile name markup reached that HTML string. No real peer exploit, browser code execution, private content or hardware was used.

## Exact change

- `internal/ui/web/app.js`: existing analytics banner, HUD, graph, console and download messages identify **SIMULATED demo annotations, not measurements**. HUD distinguishes a real preview from generated standby. Every newly generated event includes simulated:true/provenance text, retains old data field types and marks vector_db_ready:false because no readiness check exists. Source description and download filename identify simulation. Real video is not relabeled as simulated capture.
- The console escapes the complete serialized payload with existing escapeHTML before inserting fixed highlighting markup. Highlight captures are closed literal key/value names; timestamp-header text is escaped too. Peer names/payload strings cannot introduce tags through this insertion. Existing 100-event/25-DOM retention bounds remain.
- Dormant CCTV AI helper prompts describe seeded examples as simulated; they do not acquire provider permission or treat them as current observed people/threats/health/temperature. Provider calls, consent behavior and answer/markdown rendering are deliberately unchanged.
- `internal/ui/web/index.html`: labels/help in existing sections match that provenance; no layout, controls, routes or filter identifiers added.
- `internal/ui/web/cctv-demo-provenance.test.cjs`: new actual-function VM/mocked canvas/export regressions.

No changes to Android, authentication protocol, grants, Resource Workspace, replay evaluator/v1 experiment files, adapter behavior, MCP or media transport.

## Executed evidence

| Check | Actual result |
| --- | --- |
| Initial focused test before fix | Expected RED: 4 desired failures, existing retention check passed (5 tests) |
| `node --test --test-reporter=tap internal/ui/web/cctv-demo-provenance.test.cjs` after fix | 7 PASS,93.410ms initially; final behavioral-test refinement7PASS101.776ms |
| Full existing JS test command over35files | **334 PASS**,0fail/skip/cancel,exit0,2498.064ms after final refinement |
| Hostile payload/header and export checks | Actual console escapes text before highlighting; live/standby HUD labels; events/JSON exports simulated and not verified Vector DB input; 100/25 bounds |
| One-time protected source comparison with pre-K baseline | 23 actual media/session/control function bodies, exact decoded-pixel transform segment, complete box-pilot.js and boxPilot.observe invocation byte-identical. Whole-body SHA locks were then removed from the permanent test in favor of a behavioral original-video-before-drawing guard |
| HTML compatibility inventory | Existing547 IDs,275 click handlers,20 filter identifiers and24 source attributes unchanged |
| Independent source review | PASS scoped escaping/provenance; no provider/permission/transport change |
| `go test -p 1 -count=1 ./...` | PASS exit0,66.103s, current K production sources/J TLS tests included; existing actual MCP/IPC compatibility tests PASS |
| `flutter test --no-pub --reporter expanded` | 136 PASS,exit0, current cross-boundary containment preserved |
| `go test -count=1 ./internal/ui` after test-only refinement | PASS exit0,1.439s; production source hashes unchanged from full Go/Flutter gate |
| Final diff/preservation/profile cleanup | Recorded in DEVELOPMENT_STATUS.md |
| Built UI, live camera/counts/snapshot/recording, hardware/deployed checks | NOT RUN; no full application build or physical activation authorized |

The VM mocks invoke the actual changed functions. They do not constitute a built-browser layout test or live media verification. Existing box-pilot/counting fixture regressions pass in the JS suite; earlier failed physical trials and recognition limitations remain in their original reports. Actual recording/snapshot/Stop code is preserved by source comparison and existing regression tests, not claimed physically exercised here.

## Remaining boundaries

R13 remains partial: retained native/demo defaults and other UI placeholders were not removed. Existing condition-recording/CSV references were not implemented or validated. Unreachable multi-class drawing was not repaired. No detector, model dependency, background capture, additional storage or performance promise was added.

R22 is contained only for this JSON console path. Dormant AI helper answer rendering still uses marked.parse/raw result/model/error interpolation around runCctvAiAudit/runCctvAiCustomQuery; no current HTML controls invoke those helpers. Broader provider/renderer sanitization is OPEN and must be reviewed before exposing them or passing P7. This is not a global XSS-free/renderer-secure claim. Current-user ingress protection is separate from safe rendering and remote identity.

Generated JSON gains two provenance fields and a corrected false readiness assertion. The demo download filename changes intentionally to nearmitra_simulated_demo_annotations_*.json. Unknown external scripts relying on the previous demo filename or treating it as measured data are not verified. This is separate from preserved v1 experiment/import/export and four MCP schemas.

## Isolated rollback

Two mixed-edit source baselines under repository-root build/m22k-baseline (568,130bytes):

| File | Before SHA256 | After SHA256 |
| --- | --- | --- |
| app.js | 69EC84E42A0B146AFA7DFFA8D75A8263A6834450E96AD6455224A40D2C5ED4EB | 90DFDE2F1A351EA11916F4EE8DE46C1769F51C9D9DAEF554CEB0C57624E263B8 |
| index.html | 26E9F45B5433B269D4F9F4D9D8788E04E742100DEA370098A8C238D80F58A0BE | 66D35320CE2532F02BFD2D4E505684E8945B847196BB5B2DC49278EFD30864F2 |

New test SHA764CF2E710E390FAA266AC7A6D4D6CDBE63555888F00F26E85BA0BDFD432B5AB. Box-pilot source SHA6622AF2973DD65A27795D3DCCA6DDB1F7441143230642841BB5F09DD26AFBE79 unchanged.

Verify current hashes/ownership before restoring the two pre-K source copies. If newer edits exist, reverse only K's label/provenance/escape/prompt hunks, remove its owned new test and reporting additions. Preserve prior incoming-media/local-authority/workspace/adapter changes in these mixed files. Rollback reintroduces misleading demo output and the unsafe console insertion; no store or schema migration is involved. No rollback, repository reset, commit or push performed. Source-only checkpoints retained; no extra application executables built.
