# Windows Extension Center v1 — Milestone 15

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

Bundled, read-only extensions inside the existing Windows shell. The only
shipped extension is **Sample Device Simulator**. No arbitrary code loading,
manifest upload, remote installation, extension download or marketplace exists.

## Operator steps

1. Launch the current build at `build/extensions/NearMitra.exe` (exit another
   NearMitra desktop instance first). Select **Extensions** in the top menu
   or **Extension Center** in the left activity bar. Resource Workspace also
   links to this view.
2. The bundled extension is **installed** but disabled by default. Review its
   capability and requested `sensor.read` access, then click **Enable**.
   Connection and readiness remain unknown; enabling does not read a sensor.
3. In Extension details, choose **Online**, then **Test Connection**. This
   explicitly reads the generated sensor once. The result is typed number
   **SIMULATED 22.5 degC**, with source ID and observation time.
4. Choose **Offline** or **Read error** and test again. Offline reports an
   offline simulated device. Read error reports connected but sensor
   unavailable. Any previous value remains visibly **SIMULATED / STALE**,
   with its original observation time; failures do not fabricate a new zero.
5. Click **Disable**. Future reads are blocked, the capability disappears
   from enabled discovery, and a pending result is discarded. Disable remains
   operable while Test Connection is pending. A historical value can remain
   visible only as stale simulated data.
6. Restart the app. Enabled/disabled preference survives; connection, last
   value and last-check state do not. Simulator case resets to Online and
   readiness must be checked explicitly again.

All buttons/selects use the existing theme variables and focus styles. The
native activity button supports keyboard Enter, the details summary is
keyboard accessible, and the layout wraps in narrow desktop windows.
Manifest/reading strings are assigned as text, not injected HTML.

## Versioned extension contract

Go contract: `internal/extensions/contract.go`. A compiled manifest declares:

```json
{
  "schema_version": 1,
  "id": "nearmitra.sample-device-simulator",
  "name": "Sample Device Simulator",
  "version": "1.0.0",
  "category": "simulator",
  "supported_hosts": ["windows"],
  "capabilities": [{
    "operation_id": "simulator.sensor.temperature.read",
    "name": "Read simulated temperature",
    "access": "read",
    "value_type": "number",
    "unit": "degC",
    "simulated": true
  }],
  "requested_permissions": ["sensor.read"]
}
```

Validation rejects unsupported schema/host/category, malformed IDs, missing
name/release version, duplicate operation IDs, non-read access, unsupported
value type, absent units and unsupported permissions. IDs are bounded lowercase
identifiers (maximum 128 characters); release versions are three numeric
components. v1 declares 1–8 numeric read-only operations, only the Windows
host and only `sensor.read`. The category `device_adapter` is reserved in the
data contract; no such adapter is bundled or registered in this milestone.

Installed state comes from the compiled catalog, not the preferences file.
Enabled state is the user's separately persisted preference. The enabled
state authorizes only the scoped simulator read through the manager; it
grants no camera, microphone, real device, peer, network or Nearby AI access.
This is a host policy for trusted bundled Go code, **not an OS plugin sandbox**.

Separate identity fields:

| Identity | Current value | Meaning |
| --- | --- | --- |
| Extension ID | `nearmitra.sample-device-simulator` | Stable software identity/version namespace |
| Operation ID | `simulator.sensor.temperature.read` | One read-only operation |
| Device ID | `simulator.device-001` | Simulated device identity, not a Nearby peer ID |
| Source ID | `simulator.temperature.sensor-001` | Typed sensor source |
| Route | `kind: in_process`, `id: builtin:sample-device` | How this provider executes; not the device identity |

An observation contains extension/operation/device/source IDs, numeric
`value`, `value_type: number`, `unit: degC`, RFC3339 `observed_at` and
`simulated:true`. Both the capability descriptor and device declaration also
mark simulation. No value is evidence of temperature measured by hardware.

## Lifecycle, availability and persistence

`internal/extensions/manager.go` hosts the one compiled simulator. The provider
uses a cancellable 250 ms simulated response delay and a two-second host
deadline. There is one in-flight read slot; a duplicate Test returns HTTP 409
without changing its owner's check. Context timeout/cancellation accepts no
new value. The local provider opens no socket, camera, file or sensor.

- `installed` and `enabled` are independent of `connected` and `availability`.
- Before any check or after restart/enable/mode change: connection and enabled
  readiness are unknown. Choosing a case does not run it.
- Successful explicit test: connection connected, readiness available at that
  observation. A later read can still fail.
- Offline: connection offline, readiness unavailable. Read error: connection
  connected, readiness unavailable. These remain simulated check results.
- Older retained values are stale after a failed/pending check, configuration
  change, disable, or 60 seconds when the next snapshot is read. The UI labels
  connection as the last checked state, not continuous reachability monitoring.
- Disable changes the manager generation and cancels the current context.
  Generation checks reject late results even if an injected provider ignores
  cancellation or the extension is re-enabled before that old read returns.
- Enabled-only capability enumeration is cached state projection and never
  invokes the provider. There is no sensor/connection background polling.

Preferences: `%APPDATA%\NearMitra\extensions.json`, version 1:

```json
{"version":1,"enabled":{"nearmitra.sample-device-simulator":true}}
```

The manager performs bounded reads (8 KiB) and atomic temp-file replacement.
Unknown IDs cannot install code and do not register extensions. Invalid saved
preferences fail closed with a visible reason. A failed enable save grants
nothing. If saving disable fails, reads are nevertheless revoked for the
current desktop session and the UI reports that restart persistence failed.
Only preference state is persisted, not sensor values or check histories.

## Active UI/API/shared-capability paths

- Navigation: existing `switchTab('extensions')` → `loadExtensionCenter`.
- `GET /api/extensions`: manifest and current state, no read.
- `POST /api/extensions/enabled`: `{id, enabled}`.
- `POST /api/extensions/mode`: `{id, mode}`; cases `online`, `offline`,
  `read_error`, without starting a test.
- `POST /api/extensions/test`: `{id}` → the same manager/provider one-shot read.

POST actions reuse the existing same-origin local user-action guard
(`X-NearMitra-Workspace: user-action`) and 1 KiB JSON limit. Responses have
`version:1`, `extension` state and an error reason. Disabled reads are 403,
busy checks 409, unknown extension IDs 404 and preference-save failure 500.
An executed simulated offline/read-error check returns 200 with its structured
failed check state. The existing desktop listener remains unchanged.

Shared discovery uses **`capabilities.ResourceWorkspace.extension_capabilities`**
through `resourceWorkspace.snapshot`, then the existing user-scoped Workspace
IPC and **`get_windows_resource_workspace`** MCP tool. The optional additive
field is omitted while disabled. It contains the declared operation, software
ID, separate device/route, observed connection/readiness, scoped granted
permission and simulated provenance/value when present. The existing Live
Resources view renders this projection in Enabled extension resources.

The original four MCP tools and all their existing fields/routes remain.
There is no new MCP action tool; reading shared discovery cannot enable or
test the extension. `list_windows_capabilities` retains its existing local
Windows audio/Ollama behavior; desktop extension state is supplied by the
authoritative Workspace IPC rather than reconstructed in the MCP process.

## Future adapters: contract reuse, not current platform support

A future **external simulator** could expose a separately authenticated local
endpoint returning this same typed observation. That requires a compiled host
adapter, bounded requests, cancellation and observation validation; v1 does
not start an external process or accept an endpoint URL through the manifest.
Its values must continue to declare `simulated:true`.

A future **ESP HTTP gateway** adapter could reuse the existing IoT gateway
client conventions: explicitly configured endpoint, bounded telemetry GET,
typed validation, no redirect/control fallback, and separate reachability,
read readiness and permissions. It needs its own extension ID and actual
device/source IDs; changing an IP/route must not silently change identity.
Physical provenance must be established by that implementation and tested
with real hardware before claiming a measured reading.

A future **watch companion** needs an actual companion/transport protocol,
owner approval and Windows-side adapter. `supported_hosts: [windows]` describes
where the adapter runs; it does not claim Android, iOS, watchOS, Wear OS,
Bluetooth/GATT, background execution or a particular wearable is supported.
No such implementation is included here.

These adapters would reuse Manifest/Capability/DeviceIdentity/Route/Observation
and manager lifecycle concepts, but still need explicit compiled registration,
provider-specific identity/authorization/validation and live tests. Unknown
manifests are not executable and cannot extend the v1 allowlist. Adding new
permissions or operations requires an intentional host implementation, not
just a declaration in a file.

## Test evidence

**227 JavaScript/SDK/CLI tests pass.** Go `go test ./internal/... ./cmd/...`
passes, including extensions, UI, capabilities, IoT, config, LAN/network,
chat, calls, files/transfer, WAN, audio IPC and existing MCP tests. Desktop/MCP
builds and `git diff --check` pass.

Focused tests cover manifest rejection, default-disabled state, unknown IDs,
explicit-only discovery/read, typed provenance, enabled/disabled persistence,
invalid saved preferences, save errors, timeout, busy guard, failed read after
success, and disable/re-enable with a deliberately uncooperative old provider.
UI tests cover disabled actions, explicit read, stale values and late HTTP
responses after disabling. Production-route tests check the local guard and
enabled shared-capability projection.

Built Windows UI + current MCP, without physical hardware:

- Keyboard Enter opened the actual activity-bar entry.
- Enable exposed one capability with unknown readiness and no reading.
  Repeated discovery/MCP reads did not initiate a test.
- Explicit test returned simulated number 22.5 degC, a distinct source ID and
  observation time. Offline and read-error cases kept that previous timestamp
  and value stale; connected/readiness stayed distinct.
- Disable during a confirmed pending check discarded the new result; a direct
  future test was denied (403) and shared capability discovery became empty.
- Six repeated MCP Workspace reads kept the observation unchanged. All four
  original MCP tool names remained listed; audio and replay reads still worked.
- Three actual desktop launches verified enabled then disabled preferences
  surviving restart. Restarts invented no connected state or saved reading.
- Seven screenshots include the catalog, online/failed simulated observations,
  Workspace discovery, disable race and light/narrow layout. Representative
  screenshots were visually inspected. Original extension preference/config
  bytes and the previously running installed desktop were restored afterward.

Artifacts:

- [Built UI + MCP evidence](../../../build/legacy-local/nearmitra-windows-app/build/extensions/ui-evidence.json)
- [Enabled restart evidence](../../../build/legacy-local/nearmitra-windows-app/build/extensions/restart-evidence.json)
- [Disabled restart evidence](../../../build/legacy-local/nearmitra-windows-app/build/extensions/disabled-restart-evidence.json)
- [Online simulated reading](../../../build/legacy-local/nearmitra-windows-app/build/extensions/online-simulated-reading.png)
- [Read error / historical simulated value](../../../build/legacy-local/nearmitra-windows-app/build/extensions/read_error-historical-value.png)
- [Narrow layout](../../../build/legacy-local/nearmitra-windows-app/build/extensions/light-narrow-disabled.png)

Preservation checks on the current-source build also passed: all existing
Replay scenarios, v1 import/export, 10 full CLI/UI report parity cases, A/B
comparison/download, Resource Workspace, and read-only replay MCP idle /
completed / closed states. Existing evidence paths remain
`build/experiment-sdk/ui-cli-parity.json` and
`build/research-lab/ui-mcp-evidence.json`.

## Build, launch and verification

From `nearmitra-windows-app/`:

```powershell
go test ./internal/... ./cmd/...
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs sdk/*.test.cjs cmd/nearmitra-experiment/*.test.cjs
go build -ldflags="-H windowsgui -s -w" -o build/extensions/NearMitra.exe .
go build -o build/extensions/NearMitra-MCP.exe ./cmd/nearmitra-mcp
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_extension_center.ps1
git diff --check
```

Current desktop executable:
`H:\flutter_work\farmitra_nearby_flutter\nearmitra-windows-app\build\extensions\NearMitra.exe`.
The test helper temporarily replaces only an idle desktop, exercises three
launches, then restores the prior app and preference/config bytes. It does
not install a replacement desktop or modify live device connections.

## Changed files and remaining validation

- New core: `internal/extensions/contract.go`, `manager.go`, `manager_test.go`.
- New UI handlers/tests: `internal/ui/extensions.go`, `extensions_test.go`.
- Shared projection/wiring: `internal/capabilities/resource_workspace.go`,
  `internal/ui/resource_workspace.go`, `internal/ui/server.go`.
- UI: `internal/ui/web/index.html`, `app.js`, `resource-workspace.js`;
  new `extension-center.js`, `extension-center.test.cjs`.
- New verification helpers: `tool/check_extension_center.cjs`,
  `tool/check_extension_center.ps1`.
- Documentation: `EXTENSION_CENTER.md`.

**Physical extension devices: NOT RUN. Live camera recognition and physical
scale accuracy: NOT RUN.** The bundled simulator is not physical evidence.
Existing LAN/P2P/chat/files/calls/CCTV/WASAPI implementations remain unchanged;
their relevant regressions passed, but no new real-peer call, camera or audio
hardware exercise was performed for this milestone.
