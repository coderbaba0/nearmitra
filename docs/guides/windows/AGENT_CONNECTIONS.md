# Agent Connections — Milestones 16A and 20

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

## Milestone 20: one user-approved fresh Job Status read

The in-app action is separate from an ordinary question about saved observations.
It uses the existing paired external adapter, capability-level grant, TLS identity
pin, bounded `Read` implementation and saved Workspace projection. No new MCP
tool, transport, background read, command runner or job control is added.

### Exact operator flow

Use the Milestone 19 producer and adapter described in [EXTERNAL_EXTENSIONS.md](EXTERNAL_EXTENSIONS.md).
The adapter executable remains `build/external-extensions/NearMitra-Lab-Adapter.exe`.
For the current desktop launch `build/external-extensions/NearMitra.exe`; its
companion MCP executable is `build/external-extensions/NearMitra-MCP.exe`.

1. In **Extensions**, explicitly pair **Lab Job Status** with the trusted console
   fingerprint and one-time secret. The existing external pairing slot is unchanged.
   Manual **Read job status** remains available.
2. Open **Agents → Fresh reported Job Status (optional)**. The selector identifies
   the currently paired, enabled Lab adapter by its verified instance identity.
   No eligible adapter means no fresh-read selection; pair it in Extensions first.
3. Click **Request fresh Job Status**. Review the exact extension, full identity,
   `software.lab-job.status.read` capability, returned fields and expiry.
   This only prepares a desktop-local approval: no adapter connection occurs.
4. **Cancel** discards the approval without a read. **Approve one read** consumes
   it and attempts one authenticated read. The approval expires after 60 seconds;
   it is bound to the current pairing epoch, identity and Job Status capability.
   A retry requires a new review/approval. Double-clicks cannot reuse it.
5. Success saves the existing Workspace observation and shows **Reported job
   status**, source ID, adapter observation time and producer source timestamp.
   A file declaration does not establish that a real job actually executed.
6. Failure shows its reason and retains the previous Workspace result as stale.
   Returning to Agents labels a previous failed reading **STALE** and clears the
   current-result presentation if access is disabled, removed or unverified.

An ordinary question, including “What is the latest job status?”, continues through
the saved-snapshot model path. It never prepares or executes a fresh read. Use the
explicit action when a fresh observation is wanted. The action returns a small
deterministic answer without invoking a model, so it also works with Ollama absent.

Fresh execution clears the reviewed model context and cloud-consent checkbox,
then reloads saved context. Sending that context in a subsequent remote model
question still requires the existing explicit cloud consent and provider-token
checks. Credentials, local file paths and raw file contents are not selected
context. The four existing MCP tools remain read-only saved-observation consumers.

### Implementation and approval boundary

- Desktop-local POST routes: `/api/agents/job-read/prepare`, `/cancel`, `/execute`.
  They use the existing `resourceAction` method, user-action header and Origin
  checks. Only execute with `approved:true` can consume a valid approval.
- `internal/extensions/job_read_approval.go`: ephemeral, random, single-use
  approval; preparing/cancelling never contacts the adapter. Nothing is persisted
  or included in Workspace/MCP snapshots.
- `ExternalManager.run` checks expiry, context cancellation, current grant,
  enabled/paired state, identity, operation and pairing epoch under the same lock
  as the existing busy guard. Consumption precedes dispatch, including a busy or
  invalid attempt. Remove access clears approval and cancels/discards pending work.
- Execution then uses the existing pinned-TLS `externalCall` and adapter-side
  permission check. A replacement certificate is rejected before an HTTP read
  reaches it. Remote grant rejection never invokes the provider; local revocation
  blocks dispatch entirely.
- `internal/ui/agent_job_read.go` reads through that manager; it does not maintain
  a second observation. `ResourceWorkspace → same-user IPC → MCP/Agent context`
  sees the same accepted result. A failed read never overwrites it with a new value.

### Actual verification (2026-12-05)

Same-PC tests used the current-source Windows desktop, existing standalone Lab
adapter, Python producer and built stdio MCP. The adapter bound the selected local
interface `192.168.1.2`; WAN was off. Both endpoints were on this PC: this is not a
two-machine LAN claim. Original settings and the prior desktop were restored.

| Case | Observed result |
| --- | --- |
| Save Running; Python changes file to Completed | Saved result remained Running until an explicit approved read |
| Review and Cancel | Total requests 2 → 2; data reads 1 → 1 |
| Review and Approve, with double-click | Total requests 2 → 3; data reads 1 → 2; Completed accepted once |
| Agent answer and Workspace | Same source, Completed value and adapter observation time |
| Four stdio MCP + four saved Agent-context reads | Total requests remained 3; data reads remained 2 |
| Remove access after preparing approval | Remote revoke confirmed; attempted old approval added zero adapter requests |
| Adapter process stopped | Bounded failure (timeout observed); prior Completed retained stale |
| Different identity at same address/port | `identity_mismatch`; replacement received zero HTTP requests and zero reads |
| Cancelled/expired approval, disabled/revoked access, changed identity | Focused Go tests blocked reads; consumed approvals could not be retried |
| Returning to Agents after failure/revocation | JavaScript regression test preserves stale label / clears current-result presentation |
| Ordinary model question and cloud consent | Existing Go checks and UI tests pass; no fresh-read action inferred from text |
| Two-machine LAN / Direct P2P | **NOT RUN**; second PC unavailable / no separate P2P test |
| Actual model/provider generation in this milestone | **NOT RUN**; deterministic action and saved-context parity tested |

Evidence is saved locally in `build/external-extensions/agent-job-evidence.json`.
Built-UI screenshots: `agent-job-approval.png`, `agent-job-completed.png`,
`agent-job-workspace.png`, `agent-job-offline.png`, `agent-job-replacement.png`
in that directory. No pairing code, grant token or raw source-file path is written
to the evidence report.

Validation commands, from `nearmitra-windows-app/`:

```powershell
go test -p 1 ./internal/... ./cmd/...
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
git diff --check
```

Go regression suites passed; **247 JavaScript tests passed**. Requested desktop
and MCP builds passed. Outputs overwrite the existing executable paths, with no
new build directory or simulator rebuild. The desktop alone was refreshed after
the stale/revoked display correction; MCP was unchanged.

For a deliberate reproduction (temporarily stops an idle desktop, backs up and
restores settings; do not run during calls/capture/transfers):

```powershell
# Reuse existing binaries, no build:
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_agent_job_read.ps1 -InterfaceIP 192.168.1.2
# Only when a build is explicitly wanted, append -Build.
```

Changed source: `internal/extensions/external_manager.go`,
`internal/extensions/job_read_approval.go`, `internal/ui/agent_job_read.go`,
`internal/ui/server.go`, `internal/ui/web/index.html`,
`internal/ui/web/agent-connections.js`. Focused tests:
`internal/extensions/job_read_approval_test.go`, `internal/ui/agent_job_read_test.go`,
`internal/ui/web/agent-connections.test.cjs`. Added live harness:
`tool/check_agent_job_read.cjs`, `tool/check_agent_job_read.ps1`; documentation:
this file. The temperature provider, Android, Nearby wire messages, My AI
generation, cloud-consent handler and MCP registrations were not changed.

## Existing agent setup and saved-question behavior

Open **Agents** in the top navigation or **Agent Connections** in the activity
bar. This is separate from Extension Center, My AI and Resource Workspace.
The existing four MCP tools, Nearby paths and extension lifecycle remain.

## Build and open

From `nearmitra-windows-app/`:

```powershell
go build -ldflags="-H windowsgui -s -w" -o build/agent-connections/NearMitra.exe .
go build -o build/agent-connections/NearMitra-MCP.exe ./cmd/nearmitra-mcp
```

Exit another NearMitra desktop instance, then launch:

`H:\flutter_work\farmitra_nearby_flutter\nearmitra-windows-app\build\agent-connections\NearMitra.exe`

The screen proposes the MCP executable beside the running desktop binary.
It does not assume that file exists. Paste the actual path or use **Browse
executable**, which reuses the native Windows file picker. Copyable setup
always uses the current selected path. Nothing edits client settings.

## External client setup

Select Codex CLI, Gemini CLI, or Generic local MCP client / custom agent.
Click **Copy setup**, review it, then apply it yourself. The examples below
use this checkout's built executable; select your own actual build path when
using a different checkout/installation.

### Codex CLI

```powershell
codex mcp add nearmitra -- 'H:\flutter_work\farmitra_nearby_flutter\nearmitra-windows-app\build\agent-connections\NearMitra-MCP.exe'
codex mcp list
```

Codex also supports a user/project `config.toml` entry:

```toml
[mcp_servers.nearmitra]
command = 'H:\flutter_work\farmitra_nearby_flutter\nearmitra-windows-app\build\agent-connections\NearMitra-MCP.exe'
args = []
```

These are user-applied configuration instructions, not actions taken by the
app. Command/config syntax follows [official OpenAI MCP documentation](https://learn.chatgpt.com/docs/extend/mcp?surface=cli)
and was checked against the installed CLI help.

### Gemini CLI

```powershell
gemini mcp add --scope user --transport stdio nearmitra 'H:\flutter_work\farmitra_nearby_flutter\nearmitra-windows-app\build\agent-connections\NearMitra-MCP.exe'
gemini mcp list
```

The command is based on [official Gemini CLI MCP documentation](https://geminicli.com/docs/tools/mcp-server/).
Gemini's directory-trust/client confirmation rules remain its responsibility;
setup does not add `--trust` or bypass prompts. **Actual Gemini CLI: NOT RUN**
because the executable was not found on PATH in this environment.

### Generic local MCP client/custom agent

```json
{
  "mcpServers": {
    "nearmitra": {
      "command": "H:/flutter_work/farmitra_nearby_flutter/nearmitra-windows-app/build/agent-connections/NearMitra-MCP.exe",
      "args": []
    }
  }
}
```

Use stdio, not an HTTP/LAN URL. A custom client should initialize the process,
send initialized, list tools and call `get_windows_resource_workspace` with
`{}` arguments. Keep the console process's stdout exclusively for MCP JSON
traffic; diagnostics go to stderr. Desktop observations use the existing
same-user Windows named pipe with its SID ACL/owner check and bounded read.
The desktop must already be running; MCP does not start it.

### Test local MCP

**Test local MCP** starts the selected trusted local `NearMitra-MCP.exe`, using
the official Go MCP SDK client and an eight-second cancellation deadline.
Paths must be absolute local regular files with that exact executable name;
relative paths, other command names and UNC paths are rejected. The path is
passed directly to process creation, not through a shell. The user is choosing
which trusted build to execute; this does not authenticate arbitrary binaries.

The UI reports each stage independently:

1. Initialize and verify the NearMitra server identity.
2. List tools and find the existing Resource Workspace tool.
3. Call that read-only tool and verify a usable desktop Workspace snapshot.

A valid MCP response with desktop unavailable is shown as a failed Workspace
check, not a passed local connection. No `list_windows_capabilities` probe,
sensor test, model generation or client configuration write is part of this
button. The child process is closed afterward, and concurrent tests are
guarded. Its stderr is not exposed as potentially sensitive diagnostic text.

**Local test passed does not verify Codex/Gemini.** The screen's local test
never marks `actual_client_verified:true`; actual-client evidence is recorded
separately below. Selecting another executable regenerates setup and requires
testing that selected build again.

## In-app NearMitra Agent

1. Configure the provider/model in **My AI**. Use **Open My AI** from this
   panel if it is missing/disabled.
2. Choose context: enabled extension observations (default), saved phone/scale
   readings (opt-in), or PC audio session status without audio (opt-in).
3. **Refresh saved context** and review its sources. This reads only the same
   desktop Resource Workspace snapshot used by MCP; no provider probe occurs.
4. For a remote provider, review the disclosure and explicitly check **Send
   my question and the selected context to this remote provider**. A remote
   Ollama URL also requires this consent. Refresh/selection changes clear it.
5. Ask a question. The answer is labeled as model text about a saved snapshot,
   with provider, model and answer time. Refresh before asking about changes.

### Providers

| Selected My AI provider | Request format / endpoint convention | Verification |
| --- | --- | --- |
| Ollama | Configured URL, `/api/generate`, selected model, non-streaming | Built UI tested with a local fake provider. Real Ollama/model inference **NOT RUN**. |
| Gemini | Existing native `generateContent` provider/model convention | Fake HTTP transport contract test passed. Live cloud provider **NOT RUN**. |
| OpenAI | Existing `/v1/chat/completions` provider/model convention | Fake HTTP transport contract test passed. Live in-app OpenAI API provider **NOT RUN**. |
| Groq | Existing OpenAI-compatible chat-completions convention | Fake HTTP transport contract test passed. Live cloud provider **NOT RUN**. |

The new strict `AIService.GenerateAgentResponse(ctx, cfg, prompt)` takes one
consistent existing `AIConfig` snapshot and reuses the service HTTP client
transport. It does not introduce separate provider settings or replace My AI
or Nearby AI behavior. Selected model, temperature and provider credentials
are used; the general My AI system prompt/history is intentionally not copied
into this constrained agent. Gemini's [native API contract](https://ai.google.dev/api/generate-content)
is distinct from OpenAI-compatible chat completions.

The strict path requires configured credentials/models, respects cancellation,
uses a 30-second request deadline, blocks redirects, bounds responses to
64 KiB and accepted text to 16 KiB. It accepts no fallback/simulated model
answer or raw provider error body. A missing Gemini key does not produce the
legacy demo answer. This stricter agent path leaves the old My AI and shared
generation methods unchanged. Compatibility is with these request formats,
not a claim that every selectable provider model supports every parameter.

### Context and permission boundaries

`agentconnections.ReadWorkspace` reads the existing desktop Workspace IPC.
`Project` allows only the selected saved fields:

- Enabled extension ID/device/source, readiness, simulation/stale markers,
  unit and observation time. A value is included only when the enabled
  capability is available and its saved observation is not stale.
- Optional selected-phone saved battery percentage/time/staleness and latest
  attempt status; optional configured-scale saved kg/Windows receipt time and
  latest attempt. No phone names, IP addresses or location.
- Optional PC capture active/activity state only; no PCM, camera or media.

Credentials, gateway/provider URLs, peer routes/names, manifest notes, raw
media, replay event payloads, private My AI prompts, unrelated chat and
previous questions are excluded. Credential headers still authenticate the
provider request; they are not part of the model prompt or returned context.
Only the question and reviewed selected fields are sent to the model.

Each question is independent and is not written to chat history or Activity
Logs. There are no tools/function bindings, command runner or hardware-control
routes in generation. Prompt instructions cannot add those capabilities.
Extension enablement is never changed by asking a question. Existing Nearby
AI SharedAccess/peer permission checks and sharing settings are untouched.

Disabling the simulator removes it from the shared enabled-capability list,
so a new agent question has no current simulator value. The backend also
rechecks selected state after generation and discards an answer if an
extension is disabled or the selected resource state/provider/model changes
while the model is responding. UI generation guards reject late previews and
answers after a new selection/refresh. No old agent conversation is resent.
The model response remains text about the shown snapshot, not an independently
verified physical reading; SIMULATED data is never physical evidence.

External agents may send MCP results to their own chosen model provider.
Their own shell/tools, cloud policy and permission controls are separate from
NearMitra. NearMitra's four MCP tools remain read-only; the in-app consent
checkbox does not configure or govern third-party clients.

## Actual results on this Windows checkout

- **Built local MCP diagnostic: PASSED** — initialize, tools/list and actual
  Resource Workspace call all passed on the selected sibling executable.
- **In-app test-provider parity: PASSED** — MCP and agent context both saw
  simulated number 22.5 degC with matching source ID and simulated provenance.
  A test-model response labeled it SIMULATED, not physical.
- **Disable: PASSED** — MCP then omitted the capability; refreshed agent
  context contained no 22.5 value and the provider answered that no enabled
  simulated reading existed. An in-flight model response after disable was
  discarded instead of presenting its old value as current.
- **Model unavailable: PASSED with fixture** — HTTP 503 produced a safe error
  and no accepted answer; the raw private error body was excluded.
- **Desktop closed: PASSED** — the stdio MCP process still answered but
  reported unavailable Workspace data after the desktop was stopped.
- **Actual Codex CLI: PASSED** — installed `codex-cli 0.164.0-alpha.11.1`,
  authenticated through ChatGPT, ran an ephemeral read-only session with
  command-line-only MCP overrides. It called `get_windows_resource_workspace`
  once, reported **SIMULATED 22.5 °C** from
  `simulator.temperature.sensor-001`, and executed **zero shell commands**.
  User client configuration was not modified. This is distinct from local
  MCP diagnostic success and from in-app OpenAI API provider testing.
- **Gemini CLI: NOT RUN** — not found on PATH. Its setup is documentation-based.
- **Real Ollama inference and live in-app Gemini/OpenAI/Groq providers: NOT RUN**.
  Four provider wire formats were tested with injected/local test responses.

Codex verification used `exec --ignore-user-config --ephemeral --sandbox
read-only` with structured `-c` overrides for the selected MCP executable,
`args=[]`, `required=true` and only the Workspace tool enabled. No `mcp add`
or real client config file edit was performed by the test. The prompt allowed
only one saved Workspace call and prohibited commands/files.

Evidence:

- [Structured UI/model/MCP/Codex results](../../../build/legacy-local/nearmitra-windows-app/build/agent-connections/evidence.json)
- [Local handshake screen](../../../build/legacy-local/nearmitra-windows-app/build/agent-connections/local-mcp-passed.png)
- [Agent simulated source and answer](../../../build/legacy-local/nearmitra-windows-app/build/agent-connections/agent-simulated-answer.png)
- [Disabled simulator / no current reading](../../../build/legacy-local/nearmitra-windows-app/build/agent-connections/agent-disabled-no-reading.png)
- [Model unavailable](../../../build/legacy-local/nearmitra-windows-app/build/agent-connections/model-unavailable.png)

**231 JavaScript/SDK/CLI tests** and Go `go test ./internal/... ./cmd/...` pass.
Windows desktop/MCP builds and `git diff --check` pass. Unit coverage includes
cloud consent, private-field projection, configured-provider request formats,
safe failures, disabled-in-flight results, invalid executable shapes and late
UI context previews. Original four-tool stdio smoke tests still pass.
Screenshots were visually inspected. My AI/config/extension preference bytes
and the original installed desktop were restored after the live fixture test.

## Reproduce and troubleshoot

```powershell
go test ./internal/... ./cmd/...
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
go build -ldflags="-H windowsgui -s -w" -o build/agent-connections/NearMitra.exe .
go build -o build/agent-connections/NearMitra-MCP.exe ./cmd/nearmitra-mcp
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_agent_connections.ps1
git diff --check
```

The opt-in test temporarily selects a local test provider, exercises the
simulator and, when available/authenticated, launches the actual Codex CLI
(which can contact its provider). It restores desktop settings afterward.
It installs no CLI/model, changes no permanent external-client configuration
and is not run automatically by the app.

- **Executable missing/initialize failed:** select the actual console MCP
  build, not NearMitra.exe, a shell command or network share. Rebuild both.
- **Tools passed, Workspace unavailable:** start the desktop under the same
  Windows user. Different users/elevation identities and closed apps cannot
  supply this cached state. MCP does not launch the desktop.
- **No simulator reading:** enable it and explicitly Test Connection in
  Extension Center first. Asking the agent intentionally cannot do that.
- **No model/configuration:** enable/configure My AI and select a model/key.
  Metadata/configuration presence alone does not establish inference success.
- **Remote consent required:** inspect the selected fields and provider before
  checking consent. A new selection clears the previous consent.
- **Answer discarded:** state changed during generation; refresh and retry.
- **Codex auth/home errors:** use your normal authenticated CLI environment;
  local stdio success does not fix third-party client auth/configuration.
- **Gemini disconnected:** follow its current directory-trust and confirmation
  workflow. Actual Gemini integration remains unverified here.

## Changed files and remaining hardware checks

- New: `internal/agentconnections/context.go`, `mcp.go`, `mcp_test.go`.
- New: `internal/ai/agent.go`, `agent_test.go`.
- New UI handlers/tests: `internal/ui/agent_connections.go`, `agent_connections_test.go`.
- New frontend/tests: `internal/ui/web/agent-connections.js`, `agent-connections.test.cjs`.
- Navigation/asset wiring: `internal/ui/server.go`, `internal/ui/web/index.html`,
  `app.js`, `style.css`.
- New verification: `tool/check_agent_connections.cjs`, `check_agent_connections.ps1`.
- New documentation: `AGENT_CONNECTIONS.md`.

**Physical devices, live camera recognition and physical scale accuracy:
NOT RUN.** All sensor evidence above is the bundled simulator. Existing live
communication/media paths are preserved and regression tested, not newly
certified by this agent milestone.
