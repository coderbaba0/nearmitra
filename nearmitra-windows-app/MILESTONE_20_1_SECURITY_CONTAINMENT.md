# Milestone 20.1 — Android Security Containment (R01)

Date: 6 December 2026. Status: **implemented in the working tree, regression-tested, awaiting maintainer review; not committed, built for deployment, installed or released**.

The maintainer accepted ADR-M20-000 through ADR-M20-008 as the planning baseline and authorized only the R01 slice in architecture audit §12. This does not implement R02, Resource Kernel extraction, new UI, public SDKs or any other ADR.

## 1. Baseline and preservation

- Branch `develop`, tracking `origin/develop`; HEAD `c2f026bf9148683ca50de7c4137145319ccef250`.
- Tracked source was clean at entry. Five untracked maintainer documents already existed: the v3 master specification, both Codex Start files, architecture audit and ADR drafts. All five remain byte-for-byte unchanged, verified by SHA-256 before/after this task.
- Read the complete master specification, architecture audit and ADR drafts before modifying production source. Rechecked the live implementation rather than applying the audit's line numbers blindly.
- No reset/stash/commit/push, dependency installation/update, Android permission change, user-setting change, full application build or physical media activation.
- Windows production code, MCP contracts and temperature/Lab Job adapter implementations are unchanged. No existing tests were edited.

## 2. Compatibility search before editing

Repository-wide `rg` searches covered Dart, Kotlin/Java, Windows Go/web, documentation, packages, integration/test and tool code, including hidden project files while excluding `.git`, generated build/package caches and node_modules. Search terms included:

```text
43890 | getFileStreamUrl | rangeServerPort | _rangeHttpServer
_startRangeServer | _handleRangeRequest | disposeServer | stream?path
range-preview / range stream / HTTP range / file preview / preview file
```

Only service-internal listener/helper definitions, its automatic initialization and the architecture documents referenced the legacy endpoint. No active dependent client, URL-helper caller, rangeServerPort consumer or disposeServer caller was found. `lib/main.dart:51` calls `StreamingService().init()`; this remains unchanged and still loads streaming settings.

Therefore the requested compatibility stop condition was not triggered. This establishes the current repository result, **not** the absence of unknown third-party clients or older installed apps.

## 3. Exact files in this slice

Paths below are relative to the repository root.

| File | Change |
| --- | --- |
| `lib/services/streaming_service.dart` | Only production source changed. Remove automatic range listener, its private server/request handler and unused dart:io/dart:async imports. Explicitly refuse legacy URL generation. Preserve sharing settings/trust APIs |
| `test/streaming_range_security_test.dart` | New eight-test regression suite: no network startup, default/load/persist behavior, explicit unsupported helper, four bounded loopback negatives using temporary files |
| `nearmitra-windows-app/MILESTONE_20_1_SECURITY_CONTAINMENT.md` | This implementation report and updated R01 status addendum |

No Android native/manifest, NearbyService, NetworkRuntime, chat/file transfer, WebRTC, camera/microphone/screen-sharing, Windows production, MCP, extension or adapter source was changed.

## 4. Security behavior before and after

| Boundary | Before (`c2f026b`) | After this patch |
| --- | --- | --- |
| `StreamingService.init()` | Load preference flags/trusted devices, then bind HTTP on anyIPv4:43890 | Load the same preference flags/trusted devices; no listener or outgoing connection |
| Legacy request handler | Read request query `path` as an app-readable local file, return full/Range contents without authorization | Handler and file I/O removed; no legacy endpoint to serve files |
| `getFileStreamUrl(localIp, absoluteFilePath)` | Generate a usable-looking raw-path HTTP URL | Throw `UnsupportedError`: `Legacy HTTP range preview is disabled. Use Nearby file transfer.` Error contains no supplied path or host |
| `rangeServerPort` | Port getter associated with server startup | Getter retains historical value 43890 for source compatibility, explicitly documented as metadata only, not endpoint availability |
| `disposeServer()` | Close legacy HTTP server | Idempotent compatibility no-op: there is no server |
| Sharing preferences | Camera/audio/screen flags, trusted-device persistence and notifications | Same keys, defaults, initialization and setters; no migration or new grant |

This removes the exposure rather than replacing it with a new unauthenticated denial server, loopback file server, token scheme or authentication protocol. The observable wire outcome is connection refusal/no NearMitra listener, **not** an HTTP 401/403 response.

Existing TCP file transfer/chat and approved WebRTC flows use other paths. Their source is unchanged and their existing regressions pass. Real-device compatibility is not claimed from desktop tests.

## 5. Focused security verification

The tests use only disposable directories/files with fixed non-private sentinel content and mocked SharedPreferences. They do not start the app or access cameras/microphones/screen capture.

- `IOOverrides` blocks and counts attempted socket binds/connections around service initialization, including when testing the old implementation. This prevents the regression test itself from exposing the old server on the LAN. Repeated initialization must produce **zero** attempts.
- The unsupported helper test uses a temporary file and checks both explicit failure and absence of its supplied path in the error. Calling cleanup twice is safe.
- Four real loopback socket tests cover absolute path, encoded path, traversal-like path and a Range request. Each checks the legacy port is free before testing, initializes under the no-network guard, requires `SocketException` instead of a successful HTTP response, rechecks that the port can be bound, and verifies the temporary sentinel file is unchanged. These are real raw sockets, not Flutter's mocked HttpClient/empty responses.
- If an unrelated process owns 43890, that network test reports **BLOCKED/skipped** and sends no request to it. In the actual runs here **all four executed, none skipped**.
- Preferences tests verify deny-by-default values, mixed saved settings/trust initialization, updates, persistence, reload and listener notifications. No real owner preferences are used.

### Test results

| Check / command | Status | Evidence |
| --- | --- | --- |
| Pre-patch no-network regression: `flutter test --no-pub --reporter expanded test/streaming_range_security_test.dart --plain-name 'Initialization never attempts a network listener or connection'` | **FAIL — expected reproduction** | Exit 1: expected zero binds, observed one. Override blocked the bind; unsafe listener was never opened |
| `flutter test --no-pub --reporter expanded test/streaming_range_security_test.dart` after patch | **PASS** | Exit 0, 8 tests, no skips; reporter ~4 seconds |
| `flutter test --no-pub --reporter expanded` | **PASS** | Exit 0, **136 tests = existing 128 + new 8**, no skips/failures; 13.065 seconds wall time |
| `flutter analyze --no-pub lib/services/streaming_service.dart test/streaming_range_security_test.dart` | **PASS** | Exit 0, no issues in the two changed Dart files; analyzer 26.1 seconds |
| `go test -p 1 -count=1 ./...` from Windows module | **PASS** | Exit 0, 62.561 seconds; includes existing extension/adapter, transfer, UI, IPC and MCP tests |
| `node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs` from Windows module | **PASS** | Exit 0, **247 tests**, 2.255 seconds |
| `git diff --check` | **PASS** | Exit 0; source-only scope and new-file whitespace also checked |
| Windows production / manifest / dependency preservation | **PASS** | `git diff --exit-code HEAD -- nearmitra-windows-app/internal nearmitra-windows-app/cmd nearmitra-windows-app/go.mod nearmitra-windows-app/go.sum android/app/src/main/AndroidManifest.xml pubspec.yaml pubspec.lock` exit 0 |
| Five existing maintainer documents | **PASS** | Original SHA-256 hashes match after implementation |
| Requested regression checks blocked | **NONE** | No occupied-port skips or unresolved required check failures |
| Full Android/desktop/MCP/adapter application builds, installation/release, real camera/mic/screen/phone/file transfer over LAN | **NOT RUN** | Explicitly outside this task; no deployed-build security certification |
| Full go vet / race rerun | **NOT RUN in this slice** | Audit baseline remains: vet **FAIL** (six unsafe-pointer warnings), race **BLOCKED** (CGO disabled). Those are unrelated/unfixed, not passing results |

During initial test authoring, the new harness first had a Dart declaration/parenthesis compile error. It was corrected before the successful expected pre-patch reproduction above; it was not evidence of the vulnerability. Final focused, analysis and full-suite runs all pass.

Go used existing cache/module files with `GOPROXY=off` and `GOTOOLCHAIN=local`. APPDATA/LOCALAPPDATA/USERPROFILE were redirected into the new ignored `nearmitra-windows-app/build/m20-1-isolated-tests` directory to protect owner settings. GOCACHE/GOPATH were captured before redirection, avoiding another large isolated cache. The 81,922-byte temporary profiles were removed afterward after absolute-path/reparse-point checks. Flutter used `--no-pub`; no packages were installed.

The existing Go MCP smoke test internally compiles/runs its isolated temporary console executable for initialize/tools/list/tools/call; no desktop, release, APK or standalone adapter build was performed. Passing fake/local tests is not a live-phone, physical-scale or two-machine claim.

## 6. Updated risk-register status addendum

The original audit/ADR documents remain unchanged historical review inputs. This table records the current R01 disposition without rewriting those maintainer files.

| Risk | Source/test status | Deployment status / remaining boundary |
| --- | --- | --- |
| R01 — automatic unauthenticated arbitrary-path range preview | **CONTAINED IN CURRENT WORKING SOURCE; regression-tested; awaiting review**. No listener/handler; explicit unsupported operation | **OPEN / NOT VERIFIED FOR DEPLOYED BUILDS.** No APK was built, installed or audited on a real phone. Old installed/running apps may still expose the old server; editing source or hot-reloading does not establish that an old listener stopped |
| R02–R21 | **UNCHANGED / OUTSIDE THIS SLICE** | Existing risks and audit gaps remain; accepting the architectural direction did not authorize their implementation |

Scope of proof: the patched service initializes preferences without attempting network startup, the tested legacy loopback endpoint is absent, and supplied temporary-file preview operations cannot succeed in these tests. This is not a claim the whole Android app or every NearMitra network endpoint is secure.

## 7. Compatibility limitations

- No active dependent client was found in this checkout. Unknown out-of-repository clients using raw URLs on 43890 will no longer work after a patched build is deployed. They need a separately approved authorized integration, not an insecure fallback.
- The public helper name/signature remains but intentionally throws; do not interpret that as preserving legacy preview functionality. Port getter is historical metadata only. Cleanup remains callable.
- No settings/trust migration. No change to existing Always Allow/Allow Once policy, R02 behavior or other permission risks.
- No live phone chat/file/WebRTC/Stop check or Android APK verification. Existing mocked/platform-independent tests cover regression behavior only. Deployment requires a separately requested build/install and later authorized physical checks; no such action occurred here.

## 8. Git diff and isolated rollback

The tracked production diff is **one file, 9 insertions / 81 deletions**. New test file has **178 lines**. The only other new file in this slice is this report. The five pre-existing untracked planning/audit files are not part of this patch and must not be swept into a rollback or commit accidentally.

Review without staging unrelated work:

```powershell
git diff -- lib/services/streaming_service.dart
Get-Content test/streaming_range_security_test.dart
Get-Content nearmitra-windows-app/MILESTONE_20_1_SECURITY_CONTAINMENT.md
git diff --check
git status --short
```

No commit/push was performed. For a future approved commit, include only the three files in §3 and review the exact diff first.

Rollback instructions (not executed):

1. If later committed separately after approval, use `git revert <the-isolated-R01-commit>` and review it; do not reset the repository.
2. Before committing, if no subsequent edits touched the production file, save this exact patch with `git diff --output=build/m20-1-r01.patch -- lib/services/streaming_service.dart` (create the ignored output directory first only if absent). Review it; run `git apply --reverse --check build/m20-1-r01.patch` before `git apply --reverse build/m20-1-r01.patch`. Stop on mismatch and remove only R01 hunks manually if mixed work exists.
3. Remove only the new test/report if they still contain solely this slice. Preserve all five original maintainer documents and every unrelated file. No settings/data rollback is needed because no schema or preference keys changed.
4. Rollback reintroduces a known source-backed privacy exposure. Do not silently redeploy it as secure; contain the affected legacy endpoint and obtain maintainer review. Any build/deployment requires separate authorization.

**R01 implementation complete for review. Stop here; no R02, extraction, additional feature, commit or push is authorized by this report.**
