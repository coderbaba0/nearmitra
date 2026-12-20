# Milestone 9.2 — partial evaluation, recognition NOT FIXED

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

The operator requested both round translucent containers and rectangular cartons.
They explicitly reported that new recording is unavailable. No new camera
session or recording was started. The existing six recordings are 2.126–2.292
seconds long and were made after previous counting attempts. None contains the
complete requested labeled protocol. This patch is stage separation, honest
confidence labeling and reproducible evaluation; it is **not a validated box
recognizer or a successful live-counting fix**. Scale data remains outside it.

The failed physical tests remain in `BOX_COUNTING_PILOT.md`, including the two
final 9.1 runs that each requested 3 crossings and observed 0.

## Labels fixed before evaluation

`tool/box-clip-labels.json` records the manually inspected scenes, configured
regions, expected crossings, missing calibration/coverage, and SHA-256 of every
clip. Labels were created from decoded contact sheets before changing detector
code; no expected count was derived from detector output. The original provider
was frozen locally as `build/box-pilot/m92-baseline-box-counter.js`, SHA-256
`b19ea74d5064f5549589f21d579c0d40c580d666191db71a371434ee507a8500`.

Existing clips remain in the app's existing `CCTV_Recordings` save directory.
They are not copied into source or uploaded. Contact sheets and evaluation
evidence stay under ignored `build/box-pilot/`. No repository video dataset was
found. Nine sampled frames per clip establish only the documented coarse scene
labels, not dense positive crossing annotations or object-detection AP.

| Existing clip | Manual label / expected | Current observed | False counts | Missed crossings | Guard stops |
|---|---|---:|---:|---:|---:|
| `140210.webm` | Static desk/laptop/keys, 0 target crossings | 0 | 0 | 0 | 0 |
| `135412.webm` | Camera pan over stationary objects, 0 | 0 | 0 | 0 | 1 (expected) |
| `134026.webm` | Large camera pan, 0 | 0 | 0 | 0 | 1 (expected) |
| `142141.webm` | Round container continuously held/overlapped; already visible | NOT SCORABLE | Unknown | Unknown | Unknown |
| `141411.webm` | Side-view round container, clipped/hand-overlapped | NOT SCORABLE | Unknown | Unknown | Unknown |
| `140810.webm` | Hand and unidentified dark object; varying pose | NOT SCORABLE | Unknown | Unknown | Unknown |

Names above abbreviate `CCTV_Rec_20261205_`. The latter three lack a valid empty
lane reference or unambiguous target/entry labels. Replaying them with an object
already embedded in the calibration background would manufacture misleading
metrics, so the tool skips scoring them. Their manifest expected count 0 does
not make them a passed negative test. Misses are 0 only in scored clips that
contain no positive target crossings; positive recall was **not measured**.

Frozen baseline and current source return the same counts/guard decisions on
the three scored negatives. Current static-negative mean processing work was
3.285 ms/frame (20 samples). The two guard clips stopped after 2 samples, with
2.05 and 3.60 ms/frame mean work. Work includes crop/read/detection/association/
crossing, excludes decoder/seek waits, and is not a live FPS claim. Traces and
provider hashes are in `build/box-pilot/m92/*.baseline.json` and `*.current.json`.

## Failure stage and independent interfaces

The source explains the known weakness: grayscale background difference produces
connected foreground components, not semantic box identity. Transparent material,
hand overlap, shadows and printed/disconnected surfaces can produce zero or
multiple proposals. The old association immediately retires a track when proposal
count is not one. The 9.1 final run recorded these ambiguities. That identifies
candidate recognition and the detection/association boundary as weak stages.
The short post-run recordings do **not** let us assign each historical missed
crossing to a precisely labeled frame. No evidence establishes a crossing-math
bug; synthetic observed-track tests pass, which is narrower than live accuracy.

`internal/ui/web/box-counter.js` now separates:

- `SceneGuard.calibrate/observe`: the existing lane image-change safeguard.
- `Detector.calibrate/detect`: legacy foreground candidate extraction.
- `Tracker.update`: association, monotonic timestamps and identity retirement.
- `LineCrossingCounter.update`: source/destination hysteresis and once-per-track
  crossing, consuming observed track IDs rather than images.
- `Counter`: compatibility adapter preserving existing UI/fixture behavior.

`boxPilot.read` remains the authoritative decoded-video crop, and
`boxPilot.createDetector` is a replacement seam. A provider exposes
`calibrate(image)`, `detect(image, mediaTime)` and numeric `diagnostics`; it can
reuse `SceneGuard` without changing CCTV signaling, preview or counting controls.
No new inference runtime, model, stream, listener or scheduling framework exists.

Stage diagnostics expose candidate count, association code, crossing code and
track ID. Association codes: 0 continued match, 1 invalid/repeated timestamp,
2 no candidate, 3 ambiguous candidates, 4 new identity. Crossing codes: 0 waiting,
1 no observed track, 2 born beyond source side, 3 already counted, 4 crossing.
Guard code retains 0/no guard, 1/large change and 2/dimension change. A large
pixel change is not automatically proof of camera motion; known camera-pan
negative labels provide that interpretation in the table.

**Short-gap recovery is not enabled.** Raw geometry alone is insufficient to
prove the same box after disappearance, a hand or an ambiguous merge. Missing or
ambiguous evidence still retires identity and never creates a predicted crossing.
New tests verify this conservative behavior. A positive labeled overlap/recovery
clip and a validated appearance/identity matcher are needed before enabling gaps.

The current provider declares `recognitionValidated = false`. UI counts explicitly
say **unverified foreground crossings**, and Activity Logs include
`recognition_validated: false`. This is an honesty/consumer-safety change, not a
classifier. The backend records browser observations; it does not independently
certify a future provider's claim. No current provider is marked validated.

## Rejected local candidate

An optional development-only experiment used the already-installed
`opencv-python-headless 5.0.0.93` / OpenCV 5.0.0 and NumPy. No package or model was
installed or downloaded. OpenCV core's Apache-2.0 license was checked against its
[official license page](https://opencv.org/license/). The candidate uses the
[documented Hough gradient circle method](https://docs.opencv.org/4.x/d4/d70/tutorial_hough_circle.html)
plus convex quadrilateral contours; these are geometric proposals, not a trained
box/hand classifier. No production dependency was chosen or redistributed.

`tool/box-geometry-labels.json` fixes six approximate manual sample labels before
the experiment: two frontal translucent-container views, one partially clipped
side view, and three target-free counting-lane views. Frames are decoded
sequentially using actual timestamps: MediaRecorder WebM seeking via OpenCV was
not reliable, so seek-based frame guesses are not used.

At coarse IoU >=0.3, the front views matched (IoU 0.83 and 0.96), the side view
missed (best IoU 0.14), and the target-free samples produced 8, 11 and 10 false
target proposals. These **29 proposals are not counted crossings**. This tiny
probe is not AP, general recall, or a validated hand-only test. No rectangular
carton positive was available. Performance at longest edge 320, one CPU thread
and OpenCL disabled was mean 5.95 ms, p95 11.29 ms per sample, excluding decode.
The script uses only local files and has no network/model-download path.

Decision: **NOT INTEGRATED**. Geometry alone did not satisfy recognition; a general
pretrained detector is not assumed to recognize these targets either. Selecting
or adding a model/runtime before obtaining the missing actual-box examples would
not establish correctness. Evidence: `build/box-pilot/m92/geometry-evidence.json`.

## Required acceptance cases still missing

| Case | Expected | Observed / false / missed / guard |
|---|---:|---|
| Labeled real clip: three separated boxes | 3 | NOT RUN — suitable clip unavailable |
| Labeled real clip: hand/shadow only | 0 | NOT RUN — unambiguous clip unavailable |
| Labeled real clip: brief overlap and recovery | 1 | NOT RUN — complete labeled crossing unavailable |
| Labeled real clip: pause on line | 1 | NOT RUN — complete labeled crossing unavailable |
| Independent live phone trial 1 | 3 | NOT RUN — offline positive prerequisite unavailable |
| Independent live phone trial 2 | 3 | NOT RUN — offline positive prerequisite unavailable |
| Live hand/shadow-only pass | 0 | NOT RUN |
| Live pause-on-line pass | 1 | NOT RUN |

Unknown metrics are not replaced by zeros. Current-source live preview/audio,
snapshot, recording and Stop checks are NOT RUN; browser adapter regression tests
verify the original stream remains the snapshot/recording source and counting
Stop does not terminate it. Existing recordings decode, and historical 9.1 live
media/cleanup evidence remains intact. No Android approval, decoded source,
WASAPI, Resource Workspace or MCP-tool behavior was changed.

## Repeatable checks

From `nearmitra-windows-app/`:

```powershell
$tests = @(Get-ChildItem internal/ui/web -Filter '*.test.cjs' | ForEach-Object { $_.FullName })
node --test @tests
go test ./internal/ui ./internal/streaming ./internal/transfer ./internal/audioipc ./internal/capabilities ./cmd/nearmitra-mcp -count=1
go build -ldflags="-H windowsgui -s -w" -o build/box-pilot/NearMitra.exe .
node tool/check_box_pilot_browser.cjs --baseline-fixture
node tool/check_box_pilot_browser.cjs
node tool/check_box_pilot_browser.cjs --clip='C:\path\CCTV_Rec_20261205_140210.webm' --replay --baseline
node tool/check_box_pilot_browser.cjs --clip='C:\path\CCTV_Rec_20261205_140210.webm' --replay
python tool/evaluate_box_geometry.py
git diff --check
```

The optional Python experiment requires the pre-existing local OpenCV/NumPy
installation; it is not part of the app or default Go/Node tests and installs
nothing. Clip checksums must match the fixed manifests. The frozen baseline is a
local ignored artifact retained before edits; private recordings and this artifact
must be retained to reproduce that exact baseline. The source labels, replay tool
and current provider are versionable; videos are not silently substituted.

The decoded fixture initially encountered intermittent zero-rate canvas encoder
stalls. A test-only changing heartbeat outside the analysis lane now ensures fresh
encoded frames while the box remains still. Target trajectories are unchanged,
and at least 39% of full-frame disturbance stays outside the lane. The frozen
baseline and current pipeline both passed 3/3 then 1/1 with no duplicate count.
Current: 112 frames in 17.18 s, **6.52 decoded frames/s**, **1.13 ms mean work/frame**;
2733.5 ms linger added zero counts. These synthetic fixture results do not establish
box/hand recognition. 161 JavaScript tests, relevant Go tests, desktop build and
`git diff --check` passed. `internal/streaming` has no test files.
