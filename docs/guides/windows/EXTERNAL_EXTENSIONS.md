# External extensions — Milestones 17–19

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

Standalone Windows processes expose either a generated **SIMULATED temperature**
or a typed **Lab Job Status** from one operator-configured local file. Android, Nearby discovery/chat/files,
the bundled simulator, Agent provider selection and all four MCP tools are preserved.
No remote installation, arbitrary code loading, desktop HTTP LAN service or peer
permission grant is added. Milestone 18 adds only an opt-in multicast receive
window on the existing Nearby discovery port; the desktop HTTP UI remains loopback-only.

## Milestone 19: software adapter starter kit

Lab Job Status reuses the same TLS pin, one-time pairing, bearer grant/revocation,
Nearby announcement, desktop action handlers and saved Workspace/IPC/MCP path.
There is no second transport, pairing protocol, background file watcher or command
execution endpoint. The existing single external pairing slot is preserved: remove
access before switching between external temperature and Lab Job Status. The
bundled simulator remains independent and can stay enabled alongside either.

### Exact launch and operator steps

Use the existing output directory. Build only when requested; this milestone's
validation used one explicit pass, overwriting the existing three executables and
adding only the genuinely new Lab adapter executable:

```powershell
go build -ldflags='-H windowsgui -s -w' -o build/external-extensions/NearMitra.exe .
go build -o build/external-extensions/NearMitra-MCP.exe ./cmd/nearmitra-mcp
go build -o build/external-extensions/NearMitra-Simulator.exe ./cmd/nearmitra-simulator
go build -o build/external-extensions/NearMitra-Lab-Adapter.exe ./cmd/nearmitra-lab-adapter
```

From `nearmitra-windows-app/`, create sample data with the standalone producer:

```powershell
python .\examples\lab_job_status.py --output .\build\external-extensions\college-status.json --job-id college-job-001 --status running
```

Expected output is a JSON document with `schema_version:1`, that job ID,
`status:"running"` and the current UTC `source_timestamp`. Python uses its standard
library only (Python 3.9+ recommended). Python is **not** required by the Go adapter
or normal Windows app; another local application may produce the same schema.

In a separate console, choose one of these launch modes:

```powershell
# Same-PC manual setup; no announcement:
.\build\external-extensions\NearMitra-Lab-Adapter.exe --listen 127.0.0.1:43919 --profile "$env:APPDATA\NearMitraLabJob\college-a" --status-file "$PWD\build\external-extensions\college-status.json"

# Alternatively, opt-in discovery on this machine's chosen LAN IPv4:
.\build\external-extensions\NearMitra-Lab-Adapter.exe --listen 192.168.1.2:43919 --announce-interface 192.168.1.2 --name "College lab adapter" --profile "$env:APPDATA\NearMitraLabJob\college-a" --status-file "$PWD\build\external-extensions\college-status.json"
```

Run only one process per profile. Replace the LAN IPv4 with that machine's actual
selected interface. For a second instance, use another port, another profile and
its own configured file; identical display names are allowed and do not merge IDs.
The console prints the extension/operation/requested access and trusted bootstrap
fingerprint/secret, but does not print or advertise the configured file path.

Close any other NearMitra desktop, then launch
`build/external-extensions/NearMitra.exe`. UI path:

1. **Extensions → Connect external extension**. Find/select a candidate on the
   chosen interface, or manually enter its host/port.
2. Select **Lab Job Status (software.status.read)** in **Approve one read-only
   capability**. An announcement does not select or approve an operation.
3. Copy fingerprint/one-time secret from that adapter's trusted console, check the
   explicit approval box and Pair. A wrong operation cannot consume/expand a grant.
4. Test Connection checks identity/manifest only. **Read job status** explicitly
   reads the configured file. The UI shows job ID/status, producer source timestamp,
   adapter observation time and key-bound source ID. It is software file evidence,
   not independent proof that a workload executed.

Now update the same file without restarting or contacting the adapter:

```powershell
python .\examples\lab_job_status.py --output .\build\external-extensions\college-status.json --job-id college-job-001 --status completed
```

The saved Windows result stays `running` until the operator clicks Read again.
The next explicit read shows `completed` and the new source timestamp. The sample
writer performs atomic local replacement; it does not launch a job, adapter, camera,
command or network request. **IoT → Resource Workspace → Live Resources → Enabled
extension resources** shows that same saved typed result. Agent context and
`get_windows_resource_workspace` consume it without opening the file or contacting
the adapter.

### File and observation contract

Exactly one file is configured by the local operator's `--status-file` argument.
There is no remote path argument, file picker endpoint or directory enumeration.
Regular local-drive files only; UNC/network drives, device files and symlink/
resolved-path redirects are refused. Local filesystem/producer ownership remains
the operator's trust boundary. No file contents are read during discovery, pairing,
metadata checks, startup or saved-view reads.

The input limit is **4096 bytes**, schema version 1, with only these fields:

```json
{
  "schema_version": 1,
  "job_id": "college-job-001",
  "status": "running",
  "source_timestamp": "2026-12-05T13:31:43.346934Z"
}
```

Job IDs are 1–64 ASCII letters/digits/dot/underscore/hyphen, beginning with a letter
or digit. Status is one of `queued`, `running`, `completed`, `failed`, `cancelled`.
Source time must be a valid nonzero RFC3339 timestamp, no more than 5 seconds into
the future. Old source times are allowed: a completed job file need not be rewritten
each minute. Extra fields, malformed/incomplete documents, oversized files and
trailing JSON are rejected. Remote GET queries/bodies are refused rather than
interpreted as filenames or commands.

On failure, the adapter returns a generic `provider_read_error`; Windows records
the latest read error separately, keeps the previous typed observation **STALE**,
and omits it as a current value from Agent context. Diagnostics contain neither the
configured path nor raw file content/parser errors. `observed_at` is the adapter's
read time; `source_timestamp` is when the producer declared that status. The
existing one-minute freshness policy applies to saved observations, not a claim
that the producer/job is still alive. Metadata success does not refresh the file.

Stable manifest (extension contract v1, no arbitrary JSON value types):

```json
{
  "schema_version": 1,
  "id": "nearmitra.lab-job-status",
  "name": "Lab Job Status",
  "version": "1.0.0",
  "category": "software_adapter",
  "supported_hosts": ["windows"],
  "capabilities": [{
    "operation_id": "software.lab-job.status.read",
    "name": "Read saved lab job status",
    "access": "read",
    "value_type": "job_status",
    "unit": "status",
    "simulated": false
  }],
  "requested_permissions": ["software.status.read"]
}
```

The read uses the existing `/extension/v1/read` envelope/identity checks. Its
observation has `value_type:"job_status"`, `source_kind:"operator_status_file"`,
`simulated:false`, and `job:{job_id,status,source_timestamp}`. The source ID is
`adapter.<public-key fingerprint>.lab-job-status`. There is **no numeric `value`**
for this variant. Existing `number` observations still include `value`, including
zero, with their original temperature fields/source IDs. MCP's additive output
schema now makes the numeric field conditional/optional for structured values;
the backend strictly validates the selected variant. Tool names, IPC version and
existing top-level response fields remain unchanged.

Job grants are bound to the approved operation, not just a key or IP. Persistent
server grants now record the operation; legacy grants without this field are
temperature-only. Reusing an identity profile for another operation does not make
an old token authorize software data. Existing encrypted desktop configurations
without an operation also retain temperature-only semantics. A replacement key
at the same address/name receives no inherited access.

### Minimal developer starter

`cmd/nearmitra-lab-adapter/main.go` is the small editable example. It calls the
shared `internal/adapterhost.Run` with a provider factory. The same host runs the
existing temperature executable and owns flags, TLS, DPAPI identity/grants,
discovery, deadlines, counters, shutdown and revocation.

Reusable Go contract in `internal/extensions/adapter.go`:

```go
type AdapterProvider interface {
    Read(context.Context) (AdapterValue, error)
}
type AdapterValue struct {
    Number *float64
    Job    *JobStatus
}
type AdapterDefinition struct {
    Manifest Manifest
    Provider AdapterProvider
}
```

Return exactly one supported typed payload matching the approved manifest. Respect
cancellation, bound I/O and buffer sizes, and return errors without private data.
The host constructs identity/source/observation metadata and validates the payload.
Providers receive no remote filename, command or opaque arguments. HTTP timeout
does not promise cancellation of an OS-level file read already in progress; this
example limits reads to a small regular local file and checks context around I/O.

Currently supported types are **number** and **job_status**; this is not a general
JSON blob/plugin loader. Both supported manifests are in
`SupportedAdapterManifests()`. A developer working in this checkout can modify the
small command/provider and add a reviewed descriptor to that allowlist if needed.
New types require explicit validation/UI/context/schema support and operator
approval; they cannot be introduced solely by an untrusted remote manifest. These
are repository-local Go starter packages, not a separately published SDK module.

### Milestone 19 evidence and checks

`build/external-extensions/lab-job-evidence.json`, `lab-*.png` and numeric
`lab-stats-*.json` contain the completed current-build evidence:

| Case | Actual result |
| --- | --- |
| Two Lab processes with the same name, WAN off | PASS on one Windows PC using selected Ethernet IPv4 `192.168.1.2`; distinct unverified candidates and identities, explicit capability approval. |
| Python running → completed | PASS: source timestamp changed from `13:31:43.346934Z` to `13:31:53.826081Z` on 2026-12-05. File update alone made no request and did not change Windows' saved `running` result. Next explicit read accepted `completed`. |
| Shared Workspace/MCP/Agent | PASS: built Workspace showed typed completed status/source time. Four actual stdio MCP Workspace calls and four Agent-context reads kept adapter counters at **4 requests / 4 connections / 2 data reads**. No numeric zero, path, raw contents or credentials were exposed. |
| Invalid and unreadable file | PASS: latest read error visible; saved completed observation retained stale; unknown private fields excluded and stale job omitted from current Agent context. |
| Revocation/replacement | PASS: different key at the same endpoint rejected before any HTTP request; explicit new pairing required; connected Remove confirmed revocation and future reads were blocked. Tests also verify a copied old token is rejected and a temperature grant cannot expand to job access. |
| Temperature compatibility | PASS: actual external executable and bundled simulator both returned SIMULATED 22.5 degC. Numeric zero wire/schema compatibility also passed automated tests. |
| Two-machine LAN / Direct P2P | **NOT RUN**, separately; same-PC selected-interface traffic does not prove either. |
| Live cloud/Ollama generation, real workload execution | **NOT RUN**. Saved Agent context and producer-declared file states were tested; no job runner/model installation was introduced. |

All Go regressions, **243 JavaScript/SDK/CLI tests**, desktop/MCP/temperature/Lab
builds and `git diff --check` passed. Original desktop, WAN setting and exact
configuration/preference bytes were restored. There was one explicit build pass in
the existing output directory. No Android source, peer/chat/file transport, MCP
tool registration or Agent generation provider was changed.

```powershell
# Only when builds are requested:
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_lab_job_adapter.ps1 -InterfaceIP 192.168.1.2 -Build
# Re-test current binaries without building:
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_lab_job_adapter.ps1 -InterfaceIP 192.168.1.2
# Unit tests use SID-scoped IPC fixtures: close the desktop first.
go test -p 1 ./internal/... ./cmd/...
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
git diff --check
```

Changed in Milestone 19: shared host `internal/adapterhost/host.go`; minimal
commands `cmd/nearmitra-lab-adapter/main.go`, `cmd/nearmitra-simulator/main.go`;
typed provider/catalog `internal/extensions/adapter.go`, `lab_job_windows.go`,
`lab_job_test.go`, `contract.go`; reuse/generalization in `external_server.go`,
`external_protocol.go`, `external_manager.go`; additive `adapter.` discovery claim
support in `internal/network/extension_discovery.go`; scoped local pairing input
in `internal/ui/external_extensions.go`; typed saved context and test in
`internal/agentconnections/context.go`, `job_context_test.go`; UI selector/rendering
in `web/index.html`, `extension-center.js`, `resource-workspace.js`,
`external-extensions.test.cjs`; producer `examples/lab_job_status.py`; opt-in evidence
harness `tool/check_lab_job_adapter.cjs`, `check_lab_job_adapter.ps1`; this document.

## Milestone 18: opt-in nearby discovery

Discovery supplies **unverified candidates**, not paired resources. It is off by
default in both the standalone simulator and the desktop. Manual host/port pairing
from Milestone 17 remains available, including when multicast is blocked.

The existing Nearby transport is reused: IPv4 multicast `239.255.43.88:43888`.
External messages are separately versioned and have no peer `id`/`sender_id` keys:

```json
{
  "type": "nearmitra.extension.announce",
  "version": 1,
  "instance_id": "simulator.<64 lowercase hex public-key fingerprint>",
  "name": "Twin lab simulator",
  "port": 43917
}
```

The endpoint host comes from the observed UDP source, not a sender-supplied URL.
Only the public instance claim, bounded display name and HTTPS port are advertised.
No secret, grant, reading, readiness or permission is advertised. The public key
claim is **not verified by UDP** and is never copied into the trusted fingerprint
input automatically. Strict decoding rejects extra fields, unsupported versions,
oversized packets, invalid IDs/ports and off-subnet sources.

The publisher binds the selected private LAN IPv4, explicitly sets
`IP_MULTICAST_IF`, and uses TTL 1; it does not broadcast on every adapter. Its
`--listen` address must equal `--announce-interface`. The receiver joins the group
on the selected interface and admits only sources in that interface's subnet.
See [Windows multicast options](https://learn.microsoft.com/en-us/windows/win32/winsock/ipproto-ip-socket-options)
and [Go ListenMulticastUDP](https://pkg.go.dev/net#ListenMulticastUDP). Windows
multicast loopback is enabled on this receiver to permit same-PC testing; it does
not establish second-machine reachability or Wi-Fi Direct.

Compatibility trace: Windows `DiscoveryService.handleBeacon` drops this external
message type before registering peers. The existing Flutter
`NearbyService.handleDiscoveryAnnouncement` (`../lib/services/nearby_service.dart`)
already returns when the ordinary `id` is absent. Neither Android source nor its
protocol is changed. Phone/PC announcements are not accepted as extension candidates.

### Launch two same-name instances

Use the existing three executables under `build/external-extensions/`; do not
build another copy merely to run a second instance. In two consoles, replace
`192.168.1.2` with the **chosen active LAN adapter IPv4 on this machine**:

```powershell
# Console A
.\build\external-extensions\NearMitra-Simulator.exe --listen 192.168.1.2:43917 --announce-interface 192.168.1.2 --name "Twin lab simulator" --profile "$env:APPDATA\NearMitraSimulator\lab-a"
# Console B: separate profile/key and a different port
.\build\external-extensions\NearMitra-Simulator.exe --listen 192.168.1.2:43918 --announce-interface 192.168.1.2 --name "Twin lab simulator" --profile "$env:APPDATA\NearMitraSimulator\lab-b"
```

Omit `--announce-interface` for the unchanged manual-only simulator. Loopback HTTPS
is still supported for manual setup, but is not a LAN announcement interface.
The name is display metadata, separate from the stable key-derived instance ID.
Do not run two processes against the same identity profile.

### Operator flow

1. **Extensions → Connect external extension → Find nearby extensions**.
2. Choose a LAN interface explicitly, then click **Find nearby extensions**.
   This opens one receive-only, cancellable **8-second** window. Opening Extensions,
   changing a selector, reading status, MCP or Agent context does not start it.
3. Inspect the candidate's name, source endpoint, unverified instance claim and
   expiry. Same-name instances have distinct candidate entries. Click
   **Use candidate host/port**. This fills only the locator and clears any old
   fingerprint/secret/approval; no pairing, connection test or read is performed.
4. Independently obtain the fingerprint and one-time secret from that simulator's
   trusted console. Approve and pair through the existing Milestone 17 flow.
   Test Connection and Read remain separate explicit actions.

Candidates are deduplicated by the unverified claim **and observed locator**, with
a maximum of 64 entries and expiry **15 seconds after the last received packet**.
Reception ends after the bounded window even if simulators keep advertising. Local
expiry rendering and passive status reads do not restart listening. A same-ID claim
at another address is a separate candidate until old locators expire, not a route
migration or an authenticated identity merge. Text is rendered with DOM text nodes.

Candidate expiry does not declare a paired simulator offline and does not erase a
saved reading. Conversely an announcement cannot refresh a reading or restore
permission. When the configured old endpoint fails an explicit read, its last value
stays stale. To use a changed endpoint, Remove the old access, choose/manual-enter
the new locator and explicitly authenticate/pair again. Choosing a candidate is
blocked while existing paired access is enabled. A replacement key at the old
address is rejected by TLS even if the name or UDP claim is copied.

Production path: local UI `/api/extensions/nearby/find` → bounded
`network.ExtensionDiscovery.Find`; this has no reference to the external provider
or permission manager. Passive GET `/api/extensions/nearby` lists native interfaces
and saved candidate observations only. Candidates never enter Resource Workspace,
MCP, Agent context, normal peer history or permission tables. The existing
authenticated provider remains the sole path to a fresh sensor value.

### Milestone 18 verification

Evidence is separate from Milestone 17: `build/external-extensions/discovery-evidence.json`
and `discovery-*.png`. Reuse of the existing executable directory/browser test
profile avoids repeated large build copies. The explicit `-Build` test switch runs
one final build pass; rerunning without it performs no standalone rebuild.

```powershell
# Source/unit checks. Native selected-interface test is opt-in:
$env:NEARMITRA_TEST_EXTENSION_MULTICAST_IP='192.168.1.2'
go test ./internal/network -run TestExtension -count=1 -v
Remove-Item Env:NEARMITRA_TEST_EXTENSION_MULTICAST_IP
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
# Explicit build + real built-UI flow, only when a build is requested:
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_extension_discovery.ps1 -InterfaceIP 192.168.1.2 -Build
# Repeat the existing binaries' test without another build:
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_extension_discovery.ps1 -InterfaceIP 192.168.1.2
```

The live harness uses two standalone processes on the **same Windows PC** and its
selected Ethernet IPv4 `192.168.1.2`, with WAN off. This is actual selected-interface
UDP multicast/HTTPS coexistence, **not two-machine LAN evidence**. Two-machine LAN
and Direct P2P remain **NOT RUN**. A second machine was not available in the prior
operator check; no new second-machine claim is made here. For a later LAN trial,
run an announcing instance on the other machine's LAN IPv4 and select the client's
matching LAN interface; retain the same out-of-band authentication steps.

Tests cover duplicate suppression, same names, expiry, bounded storage, invalid and
off-interface messages, normal peer isolation, explicit opt-in, safe text rendering,
selection without trust, and unchanged paired observations when candidates expire.
The built flow additionally checks explicit pairing/read, endpoint change without
grant migration, replacement rejection, and repeated saved MCP/Agent context reads
without simulator traffic or new discovery windows. Go regressions, **242 JavaScript
tests**, Windows/MCP/simulator builds and `git diff --check` all **passed**.
On this Windows setup a closed old LAN port can produce a bounded timeout rather
than immediate offline; both mean no new reading and retain the old observation stale.
An initial harness expectation/child-cleanup issue was corrected without rebuilding
the application; the existing stale-data/timeout behavior was preserved.

| Milestone 18 case | Actual same-PC result |
| --- | --- |
| Two standalone processes on selected Ethernet interface, WAN off | PASS: two distinct candidates with the same display name; periodic duplicates suppressed. Normal phone/PC peers remained separate (SM-M045F and AVI visible in the captured UI). |
| Selection and authentication | PASS: selection filled only host/port; no simulator HTTP request before explicit pairing. Trusted console fingerprint/secret + approval were still required; one explicit initial read returned SIMULATED 22.5 degC. The second simulator received zero requests. |
| Passive consumers | PASS: four MCP Workspace calls and four Agent-context reads left instance A at **3 requests / 3 connections / 1 sensor read**, instance B at **0**, and discovery windows at **1 → 1**. All four existing MCP tool names remained unchanged. No model generation was invoked in this milestone. |
| Candidate expiry | PASS: list became empty after the receive window/expiry while the authenticated saved reading remained present and fresh under its independent one-minute policy. |
| Endpoint change | PASS: same identity moved from port 51380 to 61832 in this run. New candidate did not alter the saved endpoint or grant. Explicit old-route read timed out and made the previous reading stale. Remove + explicit authentication at the new locator was required before a fresh read succeeded. |
| Same-name replacement at the configured address | PASS: different key rejected as identity mismatch; old observation stale, capability absent from MCP, replacement received **zero HTTP requests**. |
| Two-machine LAN / Direct P2P | **NOT RUN**, separately. No second machine or Wi-Fi Direct route was exercised. Android live chat/files were not re-run in Milestone 18; existing regressions passed and Android source was unchanged. |

The original desktop, exact configuration/preference files and WAN setting were
restored after the test. Builds were performed in one explicit pass, overwriting
the existing three executables; the corrected-harness rerun omitted `-Build`.

Milestone 18 changed files: `internal/network/extension_discovery.go`,
`extension_discovery_windows.go`, `extension_discovery_test.go`, the external-type
guard in `discovery.go`; `cmd/nearmitra-simulator/main.go`; local UI handlers in
`internal/ui/extension_discovery.go` and route/state wiring in `server.go`;
`web/index.html`, `extension-center.js`, `style.css`, `extension-discovery.test.cjs`,
the additive passive-load expectation in `extension-center.test.cjs`;
`tool/check_extension_discovery.cjs`, `check_extension_discovery.ps1`; this document.
Existing manual provider, authentication, shared capability, IPC and MCP tool
implementations are unchanged.

## Trust decision

Milestone 14's Nearby UDP advertisements and TCP hello carry declared app IDs.
They do **not** authenticate possession of a secret/private key. The external
adapter therefore does not turn a chat peer's IP/name/ID into a grant and does not
reuse chat wire message types for sensor RPC.

This fixed adapter reuses Go's existing `net/http` transport conventions with a
narrow HTTPS protocol. The standalone simulator hosts HTTPS; the desktop HTTP
server remains loopback-only. The opt-in UDP window above reuses Nearby's existing
discovery group/port. Pairing works as follows:

1. The simulator creates an Ed25519 key and self-signed TLS certificate once in
   its profile. Its instance identity is `simulator.<SHA-256 SPKI fingerprint>`.
2. The owner reads the full fingerprint and 256-bit one-time pairing secret from
   the **trusted local simulator console**, then enters both in Extension Center.
   Do not fetch a fingerprint from an unauthenticated network page or trust a name.
3. The operator explicitly approves the identity and the one read-only temperature
   operation. The client first checks the exact pinned public key and certificate
   validity in TLS 1.3. Only then can the pairing secret be sent. No TOFU acceptance,
   proxy, DNS lookup or redirect following is used.
4. The server consumes the secret and returns a random 256-bit bearer grant over
   that TLS connection. It stores only its hash with that instance's identity.
   The grant permits metadata, the single simulated read and access revocation.
   There are no hardware/control/generation endpoints.
5. Every subsequent connection checks the same key pin before sending the token.
   A different process identity at the same host/port fails before an authenticated
   HTTP request is sent. Changing the display name cannot change the grant.

The certificate validation callback intentionally uses the explicit public-key pin
as its trust root rather than a public CA/hostname. `InsecureSkipVerify` in this
transport is paired with the mandatory `VerifyConnection` pin/time checks; there
is no unpinned fallback. A compromised owner console/profile/user account is outside
this trust boundary. Tokens are bearer credentials, not Windows client certificates.

Simulator private key/certificate/grant hash and desktop endpoint/pin/token files
are protected with **current-user Windows DPAPI**, without the local-machine flag.
See [Microsoft's CryptProtectData contract](https://learn.microsoft.com/en-us/windows/win32/api/dpapi/nf-dpapi-cryptprotectdata).
Keep the simulator profile across process restarts. Do not copy its protected file
to another machine/user or delete it expecting the same identity to return. A
corrupt/unreadable identity fails closed instead of silently generating a replacement.

## Build and launch on one PC

From `nearmitra-windows-app/`, using the existing Go toolchain (`go.mod`: Go 1.23):

```powershell
go build -ldflags='-H windowsgui -s -w' -o build/external-extensions/NearMitra.exe .
go build -o build/external-extensions/NearMitra-MCP.exe ./cmd/nearmitra-mcp
go build -o build/external-extensions/NearMitra-Simulator.exe ./cmd/nearmitra-simulator
```

Close the other NearMitra desktop before launching the new one:

```powershell
.\build\external-extensions\NearMitra.exe
```

In a separate ordinary PowerShell console, start the standalone process:

```powershell
.\build\external-extensions\NearMitra-Simulator.exe `
  --listen 127.0.0.1:43917 `
  --profile "$env:APPDATA\NearMitraSimulator\lab-a" `
  --mode online `
  --stats-file "$PWD\build\external-extensions\sim-counts.json"
```

The console prints the instance, public fingerprint and one-time pairing secret.
The secret is displayed only there, not over HTTP or in MCP. Do not paste it into
chat, a model prompt or a report. The normal reading is numeric `22.5`, `degC`.

Exact UI path: **Extensions → Connect external extension: SIMULATED temperature**.
Enter `127.0.0.1`, `43917`, and the console's full lowercase 64-character fingerprint
and secret. Check the scoped approval box, then **Pair external extension**.
The secret field is cleared after the attempt. Saved pairing reloads the actual host/port; route and bootstrap inputs are locked until access is removed.

- **Test Connection** authenticates the saved identity/token and validates the
  manifest. It does not obtain or refresh a temperature.
- **Read simulated temperature** makes one bounded authenticated read. Connection,
  readiness, latest attempt and the reading/time/source are displayed separately.
- **Remove access** immediately blocks future local reads, clears the protected
  credential and invalidates pending results. It also attempts bounded remote
  revocation. A reachable simulator invalidates the old token server-side.

The grant survives simulator process restart using the same profile. A fresh
desktop process reloads the protected grant with connection/readiness **unknown**
and no invented reading; startup does not contact the simulator. Observations are
saved in the current desktop process, not a durable experiment database.

## Offline, errors, replacement and revocation

Stop with Ctrl+C, leave the desktop running and click Read/Test: the prior reading
stays visible as **STALE**, with the latest failure separately. Connection status
means the **last explicit check**, not a background heartbeat. Reading freshness
expires after one minute even without a failed check. Refreshing Workspace/MCP/Agent
does not probe the simulator.

Restart the same command/profile: Test Connection verifies identity before Read
can establish fresh sensor readiness. Metadata success alone does not make the old
reading fresh. For predictable negative responses restart with:

```powershell
# Authenticated service reports a simulated sensor read error:
.\build\external-extensions\NearMitra-Simulator.exe --listen 127.0.0.1:43917 --profile "$env:APPDATA\NearMitraSimulator\lab-a" --mode read_error
# Service is reachable but deliberately reports the simulated device offline:
.\build\external-extensions\NearMitra-Simulator.exe --listen 127.0.0.1:43917 --profile "$env:APPDATA\NearMitraSimulator\lab-a" --mode offline
```

Using a different profile (`lab-b`) on that same address creates a different key.
The previous grant is blocked, old data remains historical and the new process
receives no authenticated request. **Remove access**, obtain the new console
fingerprint/secret and explicitly pair again. The replacement does not inherit
the old observation. An address change also requires explicit setup/re-pairing;
this v1 does not migrate grants through discovery or IP similarity.

If Remove occurs while the simulator is unreachable or its identity differs, local
access is still removed, but remote revocation cannot be confirmed. The UI says so.
The simulator owner can invalidate its saved grant before serving again:

```powershell
.\build\external-extensions\NearMitra-Simulator.exe --listen 127.0.0.1:43917 --profile "$env:APPDATA\NearMitraSimulator\lab-a" --reset-access
```

A new one-time pairing secret is generated on each simulator start. A code is
consumed after successful pairing; at most eight pairing attempts are accepted per
start. A later explicit pairing replaces that instance's previous grant (one client
grant in this sample). Keep profiles private; copying bootstrap secrets or tokens
to other clients is not part of the supported flow.

## Versioned extension and wire contract

The existing extension manifest validator and typed observation are reused:

```json
{
  "schema_version": 1,
  "id": "nearmitra.external-temperature-simulator",
  "name": "External Temperature Simulator",
  "version": "1.0.0",
  "category": "simulator",
  "supported_hosts": ["windows"],
  "capabilities": [{
    "operation_id": "simulator.external.temperature.read",
    "name": "Read simulated temperature",
    "access": "read",
    "value_type": "number",
    "unit": "degC",
    "simulated": true
  }],
  "requested_permissions": ["sensor.read"]
}
```

HTTPS paths, all under `/extension/v1/`:

| Method/path | Purpose |
| --- | --- |
| POST `pair` | `{version:1, operation_id, pairing_code}`; pin verified first. Reply contains v1 manifest, instance ID, scoped operation ID and bearer token. |
| GET `manifest` | Authenticated identity/manifest check; no sensor read. |
| GET `read` | Authenticated single typed observation. `offline` → 503; `read_error` → 422. |
| POST `revoke` | Authenticated token invalidation. |

Successful replies carry `version:1` and the certificate-derived `instance_id`.
Read replies carry an `observation` using existing fields: `extension_id`,
`operation_id`, `device_id`, `source_id`, `value_type`, numeric `value`, `unit`,
RFC3339 `observed_at`, `simulated:true`. Source ID is `<instance_id>.temperature`.
Missing/null numbers are rejected rather than turned into zero; numeric zero is
valid. Identity, operation, unit, simulated provenance and timestamp are validated.
The clock must be reasonably aligned (at most 5 seconds into the future and one
minute old). The TLS certificate generated by this sample lasts five years.

Requests use literal private/loopback IPv4 and ports 1024–65535; DNS, public and
wildcard addresses are refused. Desktop requests have a 3-second context/client
bound, 2-second connect/TLS bounds and a 16 KiB response limit. Redirects are refused,
so credentials are never forwarded to another endpoint. Server requests have small
header/body limits and read/write deadlines. The sample uses standard Go HTTP/TLS,
not a new discovery, routing or task scheduling framework.

Only this compiled-in external manifest/operation is accepted in v1. A future
ESP gateway/watch/device adapter would need its own reviewed supported manifest,
capability allowlist, persistent identity/credential storage and implementation of
the authenticated read contract. This sample makes no claim of implemented ESP,
watch, Android-hosted server or physical sensor support. The sample executable and
DPAPI profiles are Windows-specific.

## Shared observations and privacy

Production path: Extension Center's explicit Pair/Test/Read action →
`ExternalManager` → pinned HTTPS → standalone process. Its saved `CapabilityView`
joins the bundled provider through `Manager.Capabilities` → Resource Workspace
snapshot → existing same-user desktop IPC → `get_windows_resource_workspace` and
Agent context. The other three MCP tools are unchanged; no fifth tool is added.

**IoT → Resource Workspace → Live Resources → Enabled extension resources** shows
the same saved SIMULATED value/source/time. **Agents → NearMitra Agent** can include
enabled-extension context. Context reads and MCP snapshots do not open simulator
connections. An explicit Ask still uses the already selected My AI model provider;
that existing model request is separate from fetching sensor data. Cloud consent
and context selection remain in place. A stale external value is excluded as a
current value from Agent context; removed/mismatched access is absent entirely.

MCP/capability projection includes public verified instance/source IDs, scoped
permission, connection/readiness, last observation and stale flag. It excludes
host/port, raw URL, pinning configuration, pairing secret and grant token. Local
Extension Center settings are the only UI that accepts the endpoint/bootstrap data.
The public instance ID is derived from the key fingerprint; it is not a credential.

## Milestone 17 validation (retained)

Artifacts: `build/external-extensions/evidence.json`, numeric `stats-*.json`, and
screenshots `paired-reading.png`, `agent-saved-reading.png`, `offline-stale.png`,
`read-error.png`, `replacement-rejected.png`, `access-removed.png`.

| Case | Actual result |
| --- | --- |
| Same-PC standalone process, WAN off | PASS: built UI paired, Test performed metadata only, Read returned SIMULATED 22.5 degC with key-bound source ID/time. |
| Passive MCP/Agent | PASS: after Pair + Test + Read, counters were **3 total requests / 3 accepted connections / 1 sensor read**. Four actual MCP Workspace calls plus an in-app Agent question left every counter unchanged. Model answer used the same source/value. |
| Process stop/restart | PASS: stop produced stale saved 22.5 and offline status; restarting the same profile kept identity/grant. Test + Read succeeded with **zero pairing attempts**, one metadata and one read request in that new process. |
| Read error | PASS: restarted same instance in `read_error` mode; authenticated connection remained connected, new value rejected, prior value stale. |
| Different identity at same host/port | PASS: TLS pin mismatch; access/capability blocked, old observation stale. Replacement received **zero HTTP requests** before explicit re-pairing. New pairing did not inherit the previous observation. |
| Remove/revoke | PASS: connected replacement acknowledged one revoke; future local Read was blocked and repeated MCP/Agent reads left request/connection counters unchanged. Unit test also verifies that a copied old token is rejected remotely. |
| Bundled simulator | PASS: independently enabled/tested and still returned SIMULATED 22.5 degC; did not contact external process. Original preference restored afterward. |
| Two-machine LAN | **NOT RUN**: owner confirmed no second Windows PC available. Loopback does not verify the Milestone 14 Ethernet/Wi-Fi route for this new protocol. |
| Direct P2P | **NOT RUN**: no Wi-Fi Direct route/group was established. |
| Model provider | Actual in-app panel used a local fake Ollama-compatible provider. No Ollama/model installation, model download or live cloud call. |

Counters reset per simulator process and include rejected HTTP requests and
accepted TCP connections (including TLS attempts). They are emitted only to an
optional local numeric evidence file; there is no remote stats/control endpoint.
Bootstrap secrets are captured in memory by the test harness and never written to
the report/screenshots. DPAPI identity test profiles remain encrypted local artifacts.

All affected Go tests passed, **238 JavaScript/SDK/CLI tests passed**, all three
Windows executables built, and `git diff --check` passed. Go's MCP test uses the
authoritative SID pipe name, so running it against an already open desktop initially
caused a pipe access conflict. The completed run stops the idle desktop, runs the
tests with `-p 1`, launches the build and restores the original executable, exact
My AI/bundled/external preference bytes and WAN state in `finally`.

```powershell
# Close the desktop first for SID-scoped IPC test fixtures:
go test -p 1 ./internal/... ./cmd/...
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_external_extensions.ps1
git diff --check
```

For a later second-machine test, run the same simulator on that PC with an explicit
LAN adapter address, e.g. `--listen 192.168.1.6:43917`, using that PC's own persistent
profile. Keep NearMitra WAN off, enter that address in the client, and transfer the
fingerprint/secret through the trusted owner console. If Windows Firewall requires
an exception, restrict it to the chosen private-profile port and client address;
this patch does not modify firewall rules automatically. Repeat every lifecycle
case and save separate LAN evidence. Do not label that test Direct P2P without
independent route evidence.

## Changed files

- `cmd/nearmitra-simulator/main.go`: standalone console executable, explicit bind,
  modes, stable profile, reset-access flag and optional numeric counters.
- `internal/extensions/external_protocol.go`, `external_server.go`,
  `external_manager.go`, `secret_windows.go`, `external_test.go`: scoped protocol,
  TLS pinning, pair/grant/revoke, DPAPI persistence, state/epoch handling and tests.
- `internal/extensions/contract.go`, `manager.go`: fixed adapter description and
  additive saved capability projection; bundled provider behavior unchanged.
- `internal/ui/external_extensions.go`, `server.go`: loopback-only local settings/
  action handlers behind the existing explicit user-action/origin checks.
- `internal/ui/web/index.html`, `extension-center.js`, `style.css`,
  `extension-center.test.cjs`, `external-extensions.test.cjs`: explicit setup,
  pairing approval, separate metadata/read/remove actions and status/provenance.
- `tool/check_external_extensions.cjs`, `check_external_extensions.ps1`: built UI,
  standalone process, same-user IPC/MCP and local test-model evidence; exact restore.
- This document. All prior uncommitted milestones are preserved.


## P5 configured numeric HTTP profiles - standalone host slice

The existing simulator executable now accepts `--http-profile` for an installed
read-only HTTP/JSON provider. Default temperature and Lab Job modes retain their
v1 declarations and grants. **Custom profiles are not yet accepted by the desktop
Extension Center/Workspace/MCP client**; its default approval catalog still has
only the original two operations. Do not infer approval from a discovered manifest.

Editable examples: `examples/http-profiles/temperature.json` and `humidity.json`.
Both are disabled initially. Configure an actual compatible upstream endpoint and
set `enabled:true` explicitly before launch. The examples declare simulated lab
reports; no real hardware or upstream producer is bundled or automatically started.
Each upstream must return an object such as `{"sensor":{"value":22.5}}`.

When a source build is needed, overwrite the existing output; avoid new EXE copies:

```powershell
go build -o build/external-extensions/NearMitra-Simulator.exe ./cmd/nearmitra-simulator

# Use dedicated identity directories for independent instances.
.\build\external-extensions\NearMitra-Simulator.exe --listen 127.0.0.1:43917 --profile "$env:LOCALAPPDATA\NearMitraHTTP\temperature" --http-profile .\examples\http-profiles\temperature.json
.\build\external-extensions\NearMitra-Simulator.exe --listen 127.0.0.1:43918 --profile "$env:LOCALAPPDATA\NearMitraHTTP\humidity" --http-profile .\examples\http-profiles\humidity.json
```

An explicit `--profile` is required before file/identity/listener work. This prevents
implicit reuse of the simulator default; it cannot prevent an operator explicitly
choosing an existing directory. Use a different directory for each independent key.
Existing opt-in discovery and its `adapter.<SPKI>` announcement shape are reused;
announcements remain unverified candidates. Discovery names have the existing80-byte
limit; use a shorter `--name` override for a longer profile display name. Real LAN
and DirectP2P profile tests are NOT RUN.

Profile schema1 requires exactly `schema_version`, `id`, `name`, `unit`, `endpoint`,
`value_path`, `simulated`, `enabled`. File4KiB, ID32bytes/name128bytes/unit32ASCII,
path1-8literal object keys of at most64bytes; no expressions, arrays or evaluation.
Endpoints use literal private/loopback IPv4 HTTP(S), fixed GET, no credentials,
query, fragment, DNS, environment proxy or redirect. HTTPS uses normal certificate
verification and TLS1.3 minimum. Responses4KiB/headers8KiB; total request/body3s,
JSON depth16/members128/nodes512, decoded duplicate keys and malformed UTF8 rejected.
Missing/null/string/nonfinite values are errors; numeric zero is valid. Only the
selected finite float64 is returned; no raw body, URL or configuration path.

The operation/source include a full SHA256 of canonical normalized configuration,
including endpoint, mapping, unit and provenance. A changed profile cannot use an
old grant. Configuration is read once: edits require restart and are not live
cancellation. Disabled launch creates no identity/listener/upstream connection;
it does not erase a durable grant. Restoring the same original configuration can
restore its still-valid original grant until it is explicitly revoked/replaced.
The existing authenticated `/extension/v1/revoke` remains the revocation operation.

`source_kind:configured_http_report` is fixed by the installed factory. Units and
simulated flag are declarations. `observed_at` is adapter read time, not sensor
measurement time/stability or independent verification. Plain HTTP does not prove
upstream identity. Choose a genuinely read-only upstream GET endpoint; the adapter
cannot prove that an arbitrary service has no side effects. Process separation is
not a complete OS sandbox.

Actual same-PC current-build evidence: two sequential configurations returned
SIMULATED22.5degC and60percent with separate keys/grants; exactly2upstream requests.
Startup/pairing/metadata/denied/revoked requests added0reads. Missing identity-dir
and disabled launches failed before identity creation. Source fixtures also cover
simultaneous independent server owners, zero, stale results on revoke, changed
configuration and explicit restoration. This is not desktop custom-profile support.
Opt-in reproduction (uses temporary files/owned loopback fixtures, no hardware):

```powershell
$env:NEARMITRA_HTTP_PROFILE_HOST_EXE = (Resolve-Path .\build\external-extensions\NearMitra-Simulator.exe).Path
go test -count=1 ./cmd/nearmitra-simulator -run '^TestHTTPProfileBuiltHost' -v
Remove-Item Env:NEARMITRA_HTTP_PROFILE_HOST_EXE
```

Test bootstrap/grant values stay in memory. The current phase report and repository-root
`build/p5-http-profile-baseline` contain exact hashes, commands and isolated rollback.


## P5 explicit desktop profile approval

The preceding standalone-only checkpoint is now extended by an opt-in desktop
client. Load the **same enabled canonical profile** used by the adapter before
starting NearMitra. Ordinary startup still approves only temperature and Lab Job.
These options load metadata, never make a sensor request or create a read grant:

```powershell
.\build\current\NearMitra.exe --external-http-profile .\temperature.enabled.json --external-http-profile .\humidity.enabled.json
```

Use local edited copies of the disabled bundled examples; the endpoint, mapping,
unit and simulated declaration must match the adapter copy exactly. At most 30
profiles/4 KiB each are accepted alongside the two original operations. Duplicate
IDs/operations/paths, invalid/disabled profiles and invalid flags fail closed.
Files are read once; changes require an explicit restart. An already running app
rejects new startup options rather than silently applying or ignoring them.

Open **Extensions -> Connect external extension**, choose the locally approved
profile in the existing capability selector, verify the adapter fingerprint from
its trusted console, enter its one-time secret and explicitly approve. Test
Connection reads metadata only; **Read configured sensor** performs one read.
One desktop pairing slot remains: Remove access before pairing another instance.
Discovery only suggests an endpoint; it cannot add an operation to this selector.

The UI shows CONFIGURED HTTP REPORT and the simulated declaration. Workspace,
Agent and existing MCP tools see only the saved typed value, unit, source and
observation time; reading them creates no provider requests. Endpoint, local file
path, mapping, pairing secrets and grants are excluded from those projections.
Fresh Agent actions remain restricted to the existing approved Lab Job operation.

The protected access record remains v1/single-slot DPAPI. Restart accepts a custom
saved operation only with its exact locally approved scope. Missing/changed local
configuration blocks that record without rewriting it; restore the correct
profile and restart to review/remove access. Old builds cannot read custom
operations. Removing a flag or disabling a file is not remote revocation: use
Remove access while the matching profile is loaded, or the adapter's existing
--reset-access recovery. Never restore an old access backup as proof of revocation.
Upstream HTTP identity/measurement time and physical sensor accuracy remain
unverified; process separation is not a complete sandbox.


11 December current-build evidence: desktop API approval/read -> Workspace ->
same-user IPC/stdio MCP and Agent saved context passed for 22.5 degC/60 percent.
Exactly two upstream GETs; repeated saved reads added zero. All four MCP schemas,
Remove, closed-desktop unavailable and EOF passed. The selector explicitly uses
`GET /api/extensions/external?catalog=1`; legacy GET and all mutations keep their
three-field response. Source/VM rendering tests passed; actual GUI rendering,
graceful tray shutdown, physical sensors, two-machine LAN and Direct P2P NOT RUN.


P5 runtime limits (11 December): standalone hosts admit64TCP connections before
TLS and bound header/read/write/idle times as before. Overload closes excess
connections without pairing, provider work or an unbounded queue. Numeric stats
files are now optional best-effort coalesced snapshots; `Counts()` remains exact.
Slow/failed stats do not block checks or revoke, and omitted --stats-file creates
no observer worker. Stop requests provider cancellation and shares a two-second
shutdown wait. A pending/failure message is not proof of native cleanup or durable
revocation; no saved grant is erased. Test-only composite DAG conformance passes;
production composite configuration/execution was not yet supported at that checkpoint. The supported installed cache-only composite below completes that P5 slice.

## Installed saved-temperature composite (P5, same-PC only)

This optional processor reads the saved bundled simulator observation. It does not
read a physical sensor, start the simulator source, query a gateway or call a model.
The source and output are always **SIMULATED**. The graph is installed configuration,
not remote code. The original temperature timestamp remains the output timestamp;
a new receipt does not renew its age. Source Disable, retry/change or age >=60s makes
the result stale. Stale history can remain visible but is not a current Agent value.

From `nearmitra-windows-app/`, copy the disabled example to a chosen ordinary local
file, change only `enabled` to `true`, review its contents, and use the **same file**
at both entry points. No source tree edit or new build is needed for another valid
fixed-processor graph. Example PowerShell (operator chooses these local paths):

```powershell
$profilePath = Join-Path $env:TEMP 'nearmitra-saved-temperature.json'
Copy-Item -LiteralPath .\examples\composites\saved-temperature.json -Destination $profilePath
# Edit this local copy: set enabled to true; review before starting.
notepad $profilePath
& .\build\external-extensions\NearMitra-Simulator.exe --listen 127.0.0.1:43970 --profile .\build\external-extensions\saved-composite-identity --composite-profile $profilePath
# In another terminal, after exiting any old desktop normally:
& .\build\current\NearMitra.exe --external-composite-profile $profilePath
```

The adapter needs its dedicated identity directory; restart keeps its identity.
Do not share it with another profile. No announcement or LAN bind is allowed in
this cached mode. A disabled file fails before identity creation/listening/IPC.
`--composite-profile` cannot be combined with HTTP/status-file modes. Desktop
`--external-composite-profile` and `--external-http-profile` share a30profile bound.
Missing/changed local metadata never silently downgrades or rewrites saved access.

In **Extensions**, Enable **Sample Device Simulator**, then explicitly press its
**Test Connection** to obtain22.5degC. In **Connect external extension**, choose
**Saved simulated temperature in Fahrenheit**, enter127.0.0.1/43970, verify the key
fingerprint and one-time secret from the adapter's trusted console, check the
approval box, and Pair. Existing single-slot rule applies: Remove another external
access first. Test Connection checks metadata; **Read saved composite** produces
72.5degF with SIMULATED / DERIVED SAVED READING and the original source time.
Refresh the source explicitly when needed; a derived read cannot do that for you.

**IoT -> Resource Workspace -> Live Resources -> Enabled extension resources**,
Agent saved context and `get_windows_resource_workspace` show the same saved result.
They do not contact the adapter or source. Disable the bundled source to see stale
history; re-enable and Test it, then explicitly Read the derived result again.
Remove derived access leaves the bundled source untouched. Remove with the matching
profile loaded before downgrade; deleting its file/flag is not remote revocation.

Schema1 has exactly `schema_version`, `id`, `name`, `enabled`, `output`, `nodes`.
Each node has exactly `id`, `kind`, `inputs` (including [] for the source). Limits:
4KiB UTF8 JSON,8nodes/16edges, one `saved_temperature` source, every node reaches
the processor output. Fixed processors: `identity`, `celsius_to_fahrenheit`,
`fahrenheit_to_celsius`, `mean` (two distinct same-unit inputs). Cycles, missing
references, unknown operators, wrong units, future/expired source or nonfinite
values fail closed. Zero is valid. Profile hashing binds the complete normalized
graph to its approved operation. This is a saved-source adapter report, not an
independent calculation attestation or authorization for fresh leaf reads.

11 December verification: current desktop/host/MCP and isolated real Edge UI PASS,
22.5degC ->72.5degF, source time preserved, two generations/two explicit reads,
five repeated reads each from Workspace/Agent/MCP add0adapterrequests. Disable,
re-enable, Remove, four MCP schema goldens, closed desktop and EOF PASS. Current
host's two configured HTTP profiles still PASS. Screenshots/evidence and exact
hashes in repository-root `build/p5-composite-baseline`; P5 report final closure is
authoritative over earlier checkpoints above. Graceful tray shutdown, real sensors,
two-machine LAN and Direct P2P NOT RUN; no full sandbox or deployed-security claim.
