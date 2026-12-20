# Windows local capability MCP v1

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

This opt-in console process exposes four read-only tools, all with arguments `{}`:
`list_windows_capabilities`, `get_windows_audio_activity`,
`get_windows_resource_workspace`, and `get_windows_replay_result`.
It uses the pinned Go MCP SDK v1.9.1 with the approved local admission patch
and x/sys v0.44.0; the module minimum
is Go 1.25.0. Controlled builds and validation use the maintainer-approved
Go 1.26.12 toolchain; the global Go installation is unchanged.
Dependency license texts and versions are in [Third-party notices](../../../THIRD_PARTY_NOTICES.md).
No Ollama installation or
model download is required to build or run it.

From `nearmitra-windows-app/` in PowerShell:

```powershell
go build -o build/current/NearMitra-MCP.exe ./integrations/mcp
.\build\current\NearMitra-MCP.exe
```

The second command waits for an MCP client on stdin; it is not an interactive
shell. Do not build it with `-H windowsgui`: clients need console stdio.
Stdout carries only MCP JSON-RPC; application logs go to stderr.

The server retains protocol versions `2025-06-18`, `2025-03-26`, and `2024-11-05`.
The four v1 schemas and complete tool descriptions remain the pre-upgrade contract;
the dependency's newer schema inference does not redefine them. Agent Connections
keeps its `2025-06-18` initialization handshake. SDK parsing, validation and
cancellation remain authoritative; there is no custom transport or HTTP MCP listener.
Both stdio and the Agent Connections child transport retain the SDK's 16 MiB
per-frame limit and admit at most16 pending messages/32MiB retained input per
connection. Overload closes the connection and logs one static reason to stderr.
Shared legacy batches stay charged until their last worker and actual response
write finish; EOF/overflow cancels calls and notifications. Cancellation alone
does not release an uncooperative worker's ownership. A standalone cancel is
processed synchronously, with a static cause/log instead of retained peer text.
The frame-bounded decoder/control scratch, output and caller-retained decoded
results are separate;32MiB is not a process RAM/CPU cap or a latency guarantee.
The original Go1.27.5 maximum-size fragmented race failure remains historical;
the selected Go1.26.12 configuration has its own current-source acceptance evidence
in [the independent Core report](../../development/P7_INDEPENDENT_CORE_ACCEPTANCE.md). An advertised
name does not authenticate the client. No additional tool is enabled. Patch scope,
license, maintenance and rollback: [pinned SDK patch](../../../third_party/mcp-go-sdk/NEARMITRA_PATCH.md).

For clients using the `mcpServers` configuration format:

```json
{
  "mcpServers": {
    "nearmitra-windows": {
      "command": "H:\\flutter_work\\farmitra_nearby_flutter\\nearmitra-windows-app\\build\\current\\NearMitra-MCP.exe",
      "args": []
    }
  }
}
```

Use the Windows account that owns the desktop configuration. Each discovery tool call
reads `%APPDATA%\NearMitra\config.json` without writing it or initializing the
desktop. Missing configuration uses existing desktop AI defaults; malformed or
unreadable configuration produces an unknown AI observation. Credentials,
system prompts and peer allow/revoke lists are not returned.

The shared Go view is `capabilities.Discover`, with existing providers
`windowsaudio.Observe` and `ai.DiscoverLocalOllama`. Each call returns:

- `audio`: active WASAPI endpoint observations, including stable Windows IDs,
  names, mutable default flags, timestamps, presence and unknown capture readiness.
- `ollama`: configured model, observation time, status and reason. A three-second
  cancellable GET `/api/tags` checks only a configured loopback runtime. Redirects
  and environment proxies are disabled; remote My AI endpoints are not contacted.
- `desktop_capture_session`: unknown. This process neither owns nor authoritatively
  observes the desktop's native capture sessions. Desktop logs are not treated as
  live session state.
- `permissions`: not evaluated. Discovery grants no access. Existing owner consent
  and Nearby AI `SharedAccess` checks remain independent.

Ollama statuses distinguish available model metadata, missing model/incomplete
configuration/unreachable runtime, and unknown timeout/cancellation/invalid
metadata/out-of-scope endpoint. Unreachable does not distinguish stopped from
uninstalled. Available metadata does not prove inference success, loaded state,
GPU execution, memory capacity or performance.

The process opens no LAN/WAN or HTTP listener and starts no desktop workers,
capture, generation, model pulls or schedules. Initialization and tools/list
do not probe providers. Existing desktop audio and My AI routes are unchanged.

`get_windows_audio_activity` queries the running desktop over
`\\.\pipe\NearMitra.AudioActivity.v1.<current-user-SID>`. The desktop creates
this pipe with a protected current-user-only DACL, an explicit network-logon
deny, and go-winio's `FILE_PIPE_REJECT_REMOTE_CLIENTS` flag. The client verifies
the pipe owner's SID before reading. Connection and read share a two-second
deadline; the version-1 response is capped at 4096 bytes. No HTTP route was added.

The response includes `available`, `active`, `observed_at`, and, only during an
active capture, `session` with `endpoint_id`, `started_at`, `activity` and an
optional `latest_transition_at`. Activity is `unknown` before sufficient valid
samples, then `quiet` or `active` based on the existing RMS thresholds. Initial
quiet is classified after 500 ms of valid quiet samples without inventing a
"returned to quiet" Activity Log event. Cleanup removes all current session
data. An available idle desktop is distinct from an unavailable/closed desktop.
This tool never launches the app, reads Activity Logs, starts capture, or returns
PCM. `list_windows_capabilities` retains its prior discovery-only session contract.

Validation commands:

```powershell
go test ./internal/audioipc ./internal/capabilities ./internal/config ./internal/ai ./internal/ui ./internal/transfer ./integrations/mcp -count=1
go test ./integrations/mcp -run TestMCPStdioInitializeListAndCall -count=1 -v
git diff --check
```

The stdio smoke test builds a console binary and exercises initialize,
notifications/initialized, tools/list and tools/call using a fake local metadata
server, then calls again with that server stopped. It checks protocol stdout,
credential omission, no startup probe, audio retention and unchanged configuration.
Real Ollama/model-inference checks are NOT RUN and are not prerequisites for
these tests.

For the opt-in real desktop/stdio VB-Audio lifecycle check, build the desktop
separately and then run the harness (it requires an idle installed NearMitra and
an existing VB-Audio default, changes no sound settings, and restores the installed
process in a finally block):

```powershell
go build -ldflags="-H windowsgui -s -w" -o build/audio-activity/NearMitra.exe .
go build -o build/current/NearMitra-MCP.exe ./integrations/mcp
.\tool\check_audio_activity_live.ps1
```

The harness sends UTF-8, LF-delimited JSON-RPC and writes snapshots to the ignored
`build/audio-activity/live-evidence.json`. It tests closed/idle desktop, unknown
initial signal, measured quiet, active tone, return to quiet, cancellation, a fresh
same-endpoint session, and desktop shutdown. Cancellation exercises the native
Stop cleanup path; it does not substitute for testing a phone's Stop button.

## Optional Windows audio-activity workflow

Beside the Windows playback-output selector, **On audio activity, check local
Ollama metadata** enables a desktop-only, runtime-only workflow. It is OFF by
default and resets to OFF on desktop restart. Reading or changing this control
does not itself probe Ollama. No MCP tool can change the setting.

Only a typed active transition from the existing WASAPI detector submits an
event. A separate worker calls the shared `ai.DiscoverLocalOllama` provider using
a saved My AI configuration snapshot. The three-second metadata check never
receives PCM, generates text, downloads models or grants peer access.

Activity Logs contain `[WORKFLOW]` JSON decisions with `workflow_id`, resolved
`endpoint_id`, `session_id` (capture token plus start timestamp), event sequence,
`event_at`, `evaluated_at`, model, outcome and reason. Outcomes are
`metadata_checks_passed`, `local_runtime_or_model_unavailable`, and
`readiness_unknown`. Passed metadata does not establish inference success or GPU
execution; unreachable does not distinguish stopped from uninstalled.

The worker allows one in-flight check and one pending event. Further events get
an explicit unknown/not-evaluated capacity decision instead of an unbounded
queue. Duplicate event sequences are ignored. Disable or capture cleanup cancels
the session context, drops pending events and prevents stale decisions from being
published, including after a fresh capture on the same endpoint.

The local UI uses GET/POST `/api/audio/activity-workflow`; POST requires
`X-NearMitra-Workflow: local-ollama`, explicit `enabled`, and a matching Origin
when supplied. This uses the existing loopback-only desktop web server and saves
no settings. Workflow decisions are exposed through existing Activity Logs.

To repeat the VB-Audio live check with an absent local runtime and saved local
Ollama configuration, build both binaries as above and run:

```powershell
.\tool\check_audio_activity_live.ps1 -CheckWorkflow
```

This verifies default OFF, explicitly enables the workflow, checks one unavailable
decision for the controlled tone while capture stays active, then disables it
before cleanup and restores the installed desktop.

## Resource Workspace: explicit cross-device check

In the desktop's IoT / Hardware pane, select a Nearby phone in **Resource
Workspace**, then press **Check devices**. Selection and opening the view only
read cached observations. One explicit check runs the saved local Ollama metadata
provider and the existing phone sensor request independently. An unavailable local
runtime does not hide a successful battery result. Completion writes structured
`[DEVICE CHECK]` JSON to Activity Logs, including checked identity and route,
attempt/observation times, resource outcomes, and reasons.

Production path: `HTTPServer.handleResourceCheck` -> `resourceWorkspace.check`
-> `ai.DiscoverLocalOllama` and `transfer.RequestPhoneTelemetryContext` -> the
unchanged TCP `sensor_request` / `sensor_response` protocol on port 43889.
The existing companion's owner approval may offer battery and location together;
only battery percentage and charging are projected into this workspace. The
existing sensor screen and `RemotePhoneSensors` remain separate and unchanged.

`GET /api/resources/workspace` reads the desktop cache. Selection uses
`POST /api/resources/select`; the explicit `POST /api/resources/check` streams
bounded NDJSON progress, rather than scheduling recurring polls. Both mutations
require `X-NearMitra-Workspace: user-action` and matching Origin when supplied.
These routes use the existing loopback desktop server. The request has a
90-second budget, a four-second phone dial timeout, and the existing three-second
local metadata budget. Repeated checks are rejected while one is pending; the
transport also guards in-flight sensor requests per route, including legacy
sensor-screen callers. Cancelling closes the Windows socket; the wire protocol
has no command to dismiss a phone's already-open approval dialog.

The shared `capabilities.ResourceWorkspace` separates reachability, unknown or
observed support/readiness, last successful reading, latest attempt, and
permission outcome. A response proves sharing for that snapshot, not a durable
access grant. Only recognized companion decline/cancellation messages are
classified; generic failures carry no inferred permission result. Previous
readings become stale after 60 seconds, during a new attempt, after failure, or
when discovery continuity changes. There is no stale-reading refresh timer.

Identity uses existing app-reported IDs without treating them as authentication.
The IP is the actual request route, not a durable identity. Legacy IP/manual IDs
are scoped to a process-local discovery session. Observed offline/reconnect,
route changes, and identity replacement invalidate that scope. A peer selection
epoch prevents a late result from A updating B. Discovery cannot establish
cryptographic identity or detect an unobserved address takeover between beacons.

`get_windows_resource_workspace` reads only the stored desktop snapshot through
`\\.\pipe\NearMitra.ResourceWorkspace.v1.<current-user-SID>`. It reuses the
protected same-user ACL, network-logon deny, remote-client rejection and owner
verification of the audio pipe. The version-1 response is capped at 16384 bytes
and connection/read share a two-second timeout. Closed desktop returns
`available: false`; a selected phone without a reading remains unknown. No phone
request, approval, metadata probe, capture, inference, settings write, coordinates,
credentials or raw sensor payload is involved in an MCP workspace read. The two
prior MCP tools retain their names and response contracts.

Validation without a connected phone uses the opt-in loopback protocol fixture:

```powershell
go build -ldflags="-H windowsgui -s -w" -o build/audio-activity/NearMitra.exe .
go build -o build/current/NearMitra-MCP.exe ./integrations/mcp
go build -o build/workspace/test-peer.exe ./tool/resource_workspace_peer.go
node --test internal/ui/web/resource-workspace.test.cjs
.\tool\check_audio_activity_live.ps1 -CheckWorkspace
```

The harness requires the same idle-installed-desktop and VB-Audio conditions as
above, restores the installed app in `finally`, and stops its fixture. It exercises
the real desktop handlers and stdio MCP executable. If loopback UDP discovery is
not delivered, it uses the existing manual-pair handler; that peer is explicitly
scoped to a discovery session. The fixture returns battery 73%, charging, plus
location/private fields to verify projection. Repeated MCP reads must leave its
sensor-request count at one. Evidence is written to
`build/audio-activity/live-evidence.json`. A fixture response is not a test of
Android owner approval: real-phone approval is NOT RUN without a connected phone.
Real Ollama and model-inference tests are NOT RUN.

With a real companion online and its owner ready to approve, the optional
production-handler/stdio check is:

```powershell
.\tool\check_resource_workspace_phone_live.ps1 -PhoneIP 192.168.1.8
```

It refuses to replace a desktop with an active call, camera, or transfer, sends
one explicit request, verifies the served UI script, the structured Activity Log
and repeated stored-result MCP reads, then restores the installed desktop. It
writes battery-only evidence to `build/workspace/phone-live-evidence.json`.
On 2026-12-05 the real SM-M045F companion returned 72%, not charging; local
Ollama independently reported unreachable and the device-check completed.
The actual desktop handlers and console executable were exercised. The browser
button/rendering path has JavaScript tests; manual visual desktop UI review
remains open. The earlier fixture separately established a request count of one
after two MCP reads and location/private-field omission. No settings were changed.
# Milestone 12 addition

The read-only `get_windows_replay_result` tool joins the three original tools.
See [Resource Workspace UX + Research Lab](RESOURCE_WORKSPACE_RESEARCH_LAB.md)
for its compact schema, same-user IPC, idle/unavailable states, build/launch
paths and current validation evidence. Original tool contracts remain unchanged.
