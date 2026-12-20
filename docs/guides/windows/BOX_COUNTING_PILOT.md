# Windows CCTV box-counting pilot

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

Latest status: [Milestone 9.2 evaluation](BOX_RECOGNITION_EVALUATION.md).
Recognition is still unvalidated. Earlier physical failures below are retained.

Open **CCTV → Remote Monitor**, explicitly select a Nearby phone, and use
**Connect Camera Feed**. The existing companion approval/trust and Android
camera/microphone permissions still apply. Set direction, line position within
the lane, and optionally its Left/Top/Right/Bottom percentage bounds (blue
outline; default is the full frame). Keep hands/shadows outside that region.
Fix the camera, clear the entire lane, and press **Set empty background**.
Then **Start counting**. Yellow marks the line; green outlines candidate
foreground shapes. **Stop counting** leaves preview/audio running. **Reset for
new run** explicitly clears the result and requires a new empty background.
Changing line/direction also requires that explicit reset.

The state label reports waiting, active processing, stopped, or lost feed. A
stopped result retains the peer, video-session UUID and run UUID it came from.
Reconnect does not silently resume a run. Disconnect, ended/muted video,
selection/role change, camera lens change or two seconds without new decoded
frames ends processing. A changed scene stops counting and requires calibration.

## Active source path and ownership

- `internal/ui/web/app.js:populateCctvPeerSelect`,
  `onCctvTargetPeerChanged`, and `toggleRemoteCctvConnection` use the explicit
  selector. The camera path no longer falls back to active/first peer.
- `sendWebRTCSignalToTarget` → `/api/cctv/signal` →
  `internal/ui/server.go:handleCCTVSignal` →
  `internal/transfer/client.go:SendWebRTCSignal` sends the existing TCP
  `stream_offer` with receive-only video and audio transceivers. The backend's
  legacy fallback remains for other callers; this path always supplies a route.
- Unchanged companion source: `lib/services/nearby_service.dart` dispatches
  `stream_offer` at line 1292. `lib/screens/home_screen.dart:onStreamOffer`
  (234) handles approval/trust; `_respondToStreamOffer` (358) obtains camera
  and audio tracks and sends `stream_answer` (470). When Stream Hub owns the
  callbacks, `lib/screens/stream_hub_screen.dart:_handleIncomingStreamOfferAsHost`
  (373) performs OS permissions and approval (415), then answers (519).
  Decline produces `stream_rejected`. No Android files or wire fields changed.
- Incoming TCP signals reach `launcher.go:setupCallbacks` →
  `HTTPServer.PushStreamSignal` → `/api/cctv/poll-signals` →
  `app.js:handleIncomingStreamSignal`. Replies must match the selected session's
  route and current peer connection; queued pre-session signals are ignored.
  Applying a remote SDP must succeed before the session is eligible.
- `RTCPeerConnection.ontrack` binds the actual video track to that local session;
  `remoteCctvVideo.srcObject` receives the original stream, including audio.
  `renderCctvVisionLoop` calls `boxPilot.observe` on that exact video before
  display filters/HUDs. `boxPilot.owns` additionally requires the current PC to
  be connected, accepted, selected, and carrying that same live/unmuted track.
- `disconnectRemoteCctv` clears the pilot before closing the PC/video. Every
  async track/connection callback captures its PC and session, preventing old
  callbacks from attaching to a later connection. Failed old negotiations do
  not disconnect a new one. Existing `captureCctvSnapshot` and
  `toggleCctvRecording` still consume the original video/MediaStream.

An initial track mute retains the session association, while `owns` rejects
muted samples. This avoids orphaning a startup session before its first frame.
Mute during a running count still ends that run and discards calibration;
recovery never automatically resumes counting.

The current camera protocol does **not** echo a session/request ID. Local
session UUIDs are therefore not claimed as remote authentication. The new PC's
negotiated WebRTC transport and its actual decoded track establish the local
session boundary; a signal alone or discovery presence cannot start counting.
Delayed same-peer legacy stop/control messages cannot be fully attributed to an
old remote session; they can conservatively interrupt a run. This is a protocol
limitation, not permission to switch to another feed. App-reported identity and
IP routing are not cryptographic proof of the physical phone.

The existing `/api/cctv/poll-signals` queue is global and destructive. Multiple
desktop browser windows can compete for answers. Use one CCTV controller for
this pilot; enumeration or an answer observed elsewhere is insufficient for
counting. The physical-test helper closes only the dedicated NearMitra app
window before opening its isolated controller, then restores that window and
the installed backend. It does not close unrelated browser windows/tabs.

## Detector and execution decision

Decoded frames exist in the desktop browser. `internal/streaming/cctv.go`
contains filter metadata, placeholder detection values, and a `FrameBytes`
buffer; it does not decode this WebRTC stream. The browser's existing canvas
path reads real pixels, but `cvTrackedPersons`, walk-in counts and several HUD
values are simulated. They are not reused as evidence of box detections.

The pilot reuses browser decoding/canvas and implements a small deterministic
foreground detector in `web/box-counter.js`, with its UI/session adapter in
`web/box-pilot.js`. No second capture, native decoder, model, cloud call, package
download or inference runtime is introduced. There is no measured reason to
add another runtime for this bounded workload.

- The same frozen source-pixel crop is used for calibration, detection, and
  stability checking. Analysis is downsampled to at most **192 × 192** pixels,
  preserving the lane's aspect. Bounds are locked after calibration until Reset.
  Grayscale difference from the explicitly captured empty background must be
  at least **28/255**. The background stays fixed, so a paused box remains visible.
- Four-connected components need at least max(24 pixels, 0.3% of frame), aspect
  0.35–3 and foreground fill ≥60%. More than 35% changed pixels **inside the
  selected lane** stops the run on the first analyzed over-limit frame; there is
  no sustained-duration grace period. Movement outside the crop is excluded.
  This detects contrasting rectangular foreground shapes, not semantic boxes.
- Only one candidate may occupy the lane. Empty or ambiguous observations
  discard tracking immediately. Nearest-centroid continuity is limited to
  18% of normalized frame diagonal distance; frame gaps over 0.5 seconds reset
  tracking. No occlusion recovery or multi-object association is claimed.
- A track must begin on the source side and be observed there twice. A crossing
  needs two fresh destination-side observations outside a **±3.5%** line band.
  One track can increment only once. Jitter/lingering in the band cannot count;
  a track born beyond the line is ineligible. Duplicate/backward media timestamps
  are ignored. Reset/Stop never manufacture a crossing.
- The existing animation loop admits at most one analysis per **100 ms** and
  only advancing video media time. Work is synchronous and bounded; there is no
  frame queue, retained frame history or extra recording. Background/work buffers
  are transient. Outdated frames are skipped. The transparent overlay uses the
  video's exact intrinsic aspect and identical contain/cover CSS, so normalized
  line coordinates remain tied to decoded pixels through resize/fullscreen.
- `POST /api/cctv/box-crossing` accepts a size-limited typed observation and writes
  `[BOX CROSSING]` JSON to existing Activity Logs: video session, run, peer/route,
  direction, line, event time, decoded media time, track and resulting count.
  The browser owns that observation; the server does not certify object identity.
  Logging has a two-second request limit and one writer with eight pending events;
  backlog/failure stops the run visibly instead of creating an unbounded queue.

Supported scene: fixed camera, stable exposure/lighting, contrasting background,
one unobscured, separated box at a time, continuous visibility across the line,
and motion slow enough for two observations on each side. Camera movement,
shadows, hands/people, changing illumination, similar foreground/background,
overlapping boxes, occlusion, tiny/irregular shapes and fast jumps can cause
misses, false foreground or an explicit stop. This is a controlled pilot, not a
general warehouse counter. Previously counted boxes must leave the lane before
another entry; disappearance discards identity rather than claiming re-identification.

## Repeatable checks

From `nearmitra-windows-app/`:

```powershell
$tests = @(Get-ChildItem internal/ui/web -Filter '*.test.cjs' | ForEach-Object { $_.FullName })
node --test @tests
go test ./internal/ui ./internal/streaming ./internal/transfer ./internal/audioipc ./internal/capabilities ./cmd/nearmitra-mcp -count=1
go build -ldflags="-H windowsgui -s -w" -o build/box-pilot/NearMitra.exe .
node tool/check_box_pilot_browser.cjs
git diff --check
```

The installed-Edge fixture uses isolated local WebRTC peers, canvas capture,
browser codec decoding into `<video>`, then the production detector/adapter.
It installs nothing and stores only JSON evidence under ignored
`build/box-pilot/decoded-evidence.json`. It covers initially beyond, forward,
reverse, pause, line lingering/jitter, resize/cover, counting Stop, disconnect
and a new video session. Expected **3**, observed **3**; a fresh session expects
**1**, observed **1**. The fixture cadence is controlled, not a target capture FPS.
The measured run processed 96 decoded frames in 14.68 seconds: **6.54/s**,
**1.01 ms mean work/frame**. Consult the latest JSON for current measurements.
Pixel-only benchmark throughput is reported separately in the Node tests and
must not be described as live decoding FPS.

For an owner-assisted physical test, first build the desktop above, then run:

```powershell
.\tool\check_box_pilot_phone.ps1 -PhoneIP 192.168.1.8
```

The helper refuses to interrupt a call/camera/transfer, temporarily starts the
current-source desktop, drives its actual CCTV controls, and waits for approved
decoded video. Once `build/box-pilot/live-phase.json` says
`waiting_for_empty_lane`, fix the phone and clear the scene. Explicitly signal
that setup is ready from another PowerShell terminal:

```powershell
Set-Content build/box-pilot/operator-ready.txt -Value ready
```

Only then does it calibrate and run a 30-second, three-box crossing window.
It exercises the existing snapshot and short recording controls, checks saved
logs/cleanup, and restores the installed desktop in `finally`. The snapshot and
recording use the app's existing save directory; the analytics itself stores no
frames. Count mismatches are recorded, not converted into passes. Evidence is
`build/box-pilot/phone-evidence.json`.

The initial physical SM-M045F run received 360×640 decoded video plus audio,
processed 190 frames at 2.62 ms mean work/frame, saved an existing-path snapshot
and recording, left preview live after counting Stop and cleaned up on CCTV Stop.
The saved PNG was opened successfully; the 530299-byte WebM was decoded by Edge
at 540×960 (`build/box-pilot/recording-evidence.json`). Camera resolution had
adapted from the initial observation; analysis and overlay use decoded dimensions.
It observed **0 of 3 requested crossings**, so physical counting accuracy is
**NOT VALIDATED**; the three physical crossings were not independently confirmed.
Retries exposed interference from the still-open installed app window consuming
the global signal queue. After isolating the controller, approved 360×640 video
and audio connected again. That final test stopped before calibration because
the empty-lane setup was not confirmed within its 120-second checkpoint.
Successful connection does not prove that the operator provided the controlled
scene or labeled crossings. Review subsequent evidence before claiming success.

After the operator confirmed the fixed camera and empty lane, a further isolated
run received video/audio and processed **106 frames at 1.85 ms mean work/frame**.
It stopped with **0 crossings** at the **35% foreground-change guard**. Preview
remained live, snapshot/recording saved, and CCTV Stop cleaned up correctly. The
physical three-box acceptance check **did not pass**. The camera/scene must be
restaged to keep box/hand/shadow occupancy below one third of the frame and tested
again before claiming physical count accuracy. The threshold was not relaxed to
turn this failed run into a pass. The operator message now explains this limit.
`-EmptyLaneConfirmed` can be passed to the PowerShell helper only after an
explicit operator confirmation; otherwise it uses the separate setup checkpoint.

No MCP tool, Resource Workspace, WASAPI, audio workflow or Android implementation
is changed by this pilot. No public MCP camera/counting tool is added.

## Milestone 9.1: guard diagnosis and consistent lane

The original failed 106-frame run is preserved in
`build/box-pilot/m9-failure-106.json`. The original guard compared all pixels in
the full downsampled frame to the full-frame calibrated background, using a
28/255 luminance difference and a 35% fraction. It stopped on the **first**
over-limit sample, with no sustained time requirement. Original calibration and
detection did use the same full frame; there was no configured lane region.
That old evidence did not contain fractions, spatial measurements or timing,
so it cannot establish the physical cause of that particular stop.

Numeric diagnostics now survive cleanup and appear under **Numeric counting
diagnostics**. They include foreground fraction/pixel count, component minimum,
analysis/input/source dimensions, analysis region, exact source-pixel crop and
normalized bounds, a row-major 3×3 fraction grid, over-limit samples/time, and a
stop code: 0 = no guard, 1 = foreground limit, 2 = changed analysis dimensions.
The first over-limit sample reports 0 ms of observed continuous excess; that is
an immediate stop, not proof that the excess lasted zero time physically.
Only bounded numeric snapshots are saved by the live test helper. No diagnostic
frame recording or new stream is introduced.

The diagnostic-only baseline processed 276 frames, observed 0 of 3 requested
crossings, and did not trip the guard. Its peak was 0.188% (39 changed pixels in
108×192), below the 63-pixel minimum for even one component. Physical crossings
were not confirmed for that run; the operator needed Hindi instructions and a
visible Windows preview. It does not establish three missed labeled boxes.

A visible full-frame reproduction then stopped after 139 frames at **43.277%**:
the right column of the spatial grid measured 100%, 97.873%, and 98.655% change.
The operator confirmed a hand/shadow at that right edge. This supports excluding
that irrelevant edge from a configured counting lane; it does not retroactively
prove the exact cause of the old 106-frame failure.

The smallest processing change is a single shared source-pixel crop in
`boxPilot.read`, reused for calibration and every detection/stability sample.
`cropRect` also maps the blue boundary, yellow line and candidate boxes to exact
native pixels through resize/contain/cover. The region is frozen after
calibration until Reset. The detector/tracker, 28 luminance threshold, 35% lane
limit and immediate guard duration are retained. Crossing Activity Logs now
optionally include the validated region; existing callers without it work as
before. A region is an operator setting, not an automatically inferred box lane.

The decoded fixture deliberately changes 40% of the full frame **outside** its
selected lane: expected 3, observed 3, then 1/1 in a fresh session. Synthetic
lighting change and translated texture **inside** the same crop still stop the
guard. This remains an image-change heuristic, not a proof of camera immobility:
physical movement over a uniform scene may be invisible. A fixed mount and
limited foreground occupancy are still required.

An initial tight crop (5,20,65,80%) stopped after 7 frames at **35.735% inside
the lane**, with 0 crossings. The operator subsequently described right-to-left
movement although the test was configured left-to-right. This did not pass the
left-to-right acceptance test. The preview remained live; the helper's automatic
end-of-test cleanup had made the window appear to close. Visible tests now show
a Hindi five-second calibration countdown, retain preview/results between runs,
and wait for operator **Disconnect Stream** after the final run (bounded review).

Two final independent runs use identical bounds (0,0,65,100%), excluding only
the observed right edge rather than unnecessarily narrowing the full height.
Each requires a newly confirmed empty lane and first box outside it, Reset,
fresh calibration, a fresh Counter and a distinct run UUID on the same approved
video session. Separate evidence files are written for every trial. The first
final run still stopped at **35.513% inside the lane after 41 frames**, count 0;
this is a real remaining limit, not a passing physical result.

Repeat with the operator present:

```powershell
.\tool\check_box_pilot_phone.ps1 -ShowPreview -Lane '0,0,65,100' -Trials 2 -Trial m91-final
```

The helper waits up to five minutes at each setup checkpoint. Once the operator
confirms the empty blue region and first box outside, update
`build/box-pilot/operator-ready.txt` as above. Keep the camera window visible;
browser animation callbacks may pause when occluded. The operator should start
moving only after the onscreen countdown. Three boxes must cross left-to-right,
with the first lingering near the line for two seconds. Hands/shadows entering
the lane must be reported as an observation, not silently attributed to a box.

### Final 9.1 evidence (2026-12-05)

| Trial / evidence file in `build/box-pilot/` | Requested / observed | Frames | Guard and observations |
|---|---:|---:|---|
| Original `m9-failure-106.json` | 3 / 0 | 106 | Original >35% stop; exact fraction/physical trigger unavailable. Preserved. |
| Diagnostic `m91-baseline-evidence.json` | 3 / 0 | 276 | No guard, peak 0.188%; actual physical crossings not confirmed. |
| Visible reproduction `m91-trial1-evidence.json` | 3 / 0 | 139 | 43.277% full-frame, first over-limit sample (0 ms observed). Operator confirmed right-edge hand/shadow. |
| Tight lane `m91-post-a-evidence.json` | 3 / 0 | 7 | 35.735% within lane. Subsequent operator report mentioned right-to-left movement; configured direction was left-to-right. |
| Final independent run 1 `m91-final-1-evidence.json` | 3 / 0 | 41 | 35.513% within lane; guard stopped it. Mean work 3.49 ms/frame. |
| Final independent run 2 `m91-final-2-evidence.json` | 3 / 0 | 285 | No guard, peak 32.857%, full 30.16-second window. Multiple foreground candidates repeatedly discarded tracking. Mean work 3.38 ms/frame. |

Final runs used identical (0,0,65,100%) bounds with separate calibrations and
Counters. Their run UUIDs are `659892cc-35ea-430d-a4a6-1f7582c58ee0` and
`9254b124-304e-4bdc-a491-c07460b8359a`; they share one continuously approved video
session. The operator confirmed the empty lane/first box outside before each.
For the second final run, the operator confirmed all three boxes crossed the
yellow line **and hands/shadows entered the blue lane**. This is a real failed
physical counting result under that condition, not a 3/3 acceptance pass.

The final decoded fixture processed 112 frames in 16.746 seconds (**6.69/s**,
**0.77 ms mean work/frame**), observed 3/3 then 1/1 in a fresh session, and held
the box on the line for **2666.9 ms with zero extra counts**. Outside-lane
disturbance covered 40% of the full frame. This establishes the deterministic
lane fix and duplicate suppression in the decoded fixture. Physical duplicate
suppression is **not established** because the real runs counted no crossings.

Both final live runs kept the original preview live after counting Stop.
After the final run, existing snapshot and short recording controls saved
successfully; the recording stopped, and CCTV Stop cleared the PC/video/pilot.
The installed backend/window were restored. Diagnostic output remains numeric;
the test media checks use the existing recording feature, not a new recorder.

The guard no longer reacts to pixels outside the configured lane. It can still
stop large changes inside it, and the foreground-only detector cannot reliably
separate boxes from hands/shadows inside that region. **Live three-box counting
is still NOT VALIDATED.** Do not relax the guard or claim success from the
fixture alone. A rig keeping hands/shadows out, or a separately evaluated object
detector/tracker, is needed before this scene can be accepted.

Validation: 157 JavaScript tests; relevant Go UI/transfer/audio IPC/capability/MCP
tests; current desktop build; decoded fixture; and `git diff --check` passed.
`internal/streaming` compiles and has no test files. No Ollama/models were
installed and no WASAPI, Resource Workspace, Android or MCP-tool behavior changed.
