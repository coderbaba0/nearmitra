# Gateway scale in Resource Workspace — Milestone 10A

> Current monorepo commands (15 December 2026): run from the repository root.
> See [the command/compatibility migration guide](MONOREPO_COMMANDS.md). Old command
> blocks below are dated implementation evidence. Do not run old real-profile
> PowerShell fixtures or signing/install operations as unattended validation.
> Historical artifact links now resolve to the preserved local archive; their
> original execution paths and receipts were not rewritten.

## Production path and contract

IoT → Resource Workspace → **Read scale** invokes `readResourceScale` in
`internal/ui/web/resource-workspace.js`, then the user-action-guarded
`POST /api/resources/scale/read` registered in `internal/ui/server.go`.
`handleResourceScaleRead` → `workspaceScale.read` → `iot.ReadScale` sends
one GET to the captured, configured `scale_url`. The existing gateway client
has a five-second HTTP timeout, accepts only successful HTTP status, bounds
JSON input to 64 KiB and does not follow redirects. Workspace also applies
a five-second cancellable context.

The existing `/api/iot/scale` handler still uses `ReadGateway("scale")`, now
delegating to the same `ReadScale` implementation. The accepted response is
an object with finite, non-negative numeric `weight_kg`; zero is valid.
Other gateway fields never enter the workspace observation. Existing scale
capture/gate-pass UI remains in `app.js`. Existing tare still uses its separate
`TareScale` POST `{ "action": "tare" }`; Workspace has no route to that function.

`GatewayConfig.ScaleURL` is saved/validated by `SaveGatewayConfig` and loaded
by `iot.NewManager` from the user's `NearMitra/hardware.json`. URL validation
accepts HTTP(S) without embedded user credentials or URL fragments. Workspace
does not publish the endpoint, query string, credentials or gateway body.

## Saved observation

`capabilities.ResourceWorkspace.scale` is additive to the existing version-1
view: operation `gateway.scale.read_weight`, owner `gateway`, consumer
`windows`, provider `http_gateway`. Configuration alone establishes neither
hardware presence nor read readiness. A successful GET establishes only that
Windows received a validated weight at `received_at`; measurement time and
stability remain unknown. No stable-weight or physical-hardware claim is made.

The last success and latest attempt are separate. An unsuccessful attempt
preserves the previous weight and receipt time, marks it stale, and reports
`timeout`, `gateway_failure`, `invalid_data` or `cancelled`. Configuration
absence is `not_configured`. A successful observation becomes stale after
60 seconds; the browser schedules only local display expiry, without polling.
This is receipt freshness, not evidence about a scale's measurement age.

Reads have their own mutex/busy guard (HTTP 409 for overlapping attempts),
independent of peer selection and the phone/Ollama check. Each read captures
the configured endpoint and a scale-only configuration revision. URL changes,
including A → B → A, invalidate the old resource and discard an outstanding
result. Unrelated IoT setting changes do not invalidate scale observations.
The UI uses observation revisions to reject late older workspace snapshots.

`resourceWorkspace.snapshot` includes saved scale state without making a
gateway request. `launcher.go` publishes it through the existing current-user
ResourceWorkspace named pipe. The unchanged tool name
`get_windows_resource_workspace` reads that pipe, with the additive `scale`
field. Existing SID ACL, remote-client rejection, pipe-owner checks, IPC
deadline, and size limit remain in place. `list_windows_capabilities` and
`get_windows_audio_activity` retain their existing behavior. MCP never reads
weight from the gateway.

## Verification on this Windows machine

Focused Go tests cover positive/zero, missing/string/negative weight,
malformed JSON, HTTP failure, unreachable gateway, timeout/cancellation,
unconfigured state, freshness expiry, failure immediately after success,
overlap rejection, late results and A → B → A configuration revisions.
Handler tests exercise the user-action guard and additive cached snapshots.
JavaScript tests cover zero/stale display, duplicate clicks, older snapshots
and independent phone results. A continuation regression test reproduced a
first-read transport failure being overwritten by button cleanup. The UI now
keeps that failure visible even without any prior successful weight; all 168
JavaScript regression tests pass.

The opt-in fixture starts the current-source desktop build, an installed Edge
instance and the current-source stdio MCP executable. It clicks the actual
Workspace button twice rapidly per attempt, reads the named-pipe snapshot
four times through MCP, and checks that only one gateway GET occurred.

| Fixture case | Observed result | Saved weight | Freshness |
| --- | --- | --- | --- |
| Positive weight | success | 12.75 kg | fresh |
| HTTP 503 immediately afterward | gateway_failure | prior 12.75 kg | stale |
| Valid zero | success | 0 kg | fresh |
| Missing weight | invalid_data | prior 0 kg | stale |
| Malformed JSON | invalid_data | prior 0 kg | stale |
| Timeout | timeout | prior 0 kg | stale |
| Configuration changed during read | old result discarded | none for new configuration | unknown |

Observed: **7 explicit actions, 7 gateway GETs, zero additional gateway
requests from repeated MCP calls, zero tare/control requests**. All three
existing MCP tools remain listed. Configuration and the previously running
installed desktop are restored afterward. Numeric/structured evidence is at
`build/scale-workspace/fixture-evidence.json` (ignored build artifact).

Commands from `nearmitra-windows-app/`:

```powershell
go test ./internal/iot ./internal/ui ./internal/capabilities ./internal/audioipc ./cmd/nearmitra-mcp
node --test --test-reporter=dot internal/ui/web/*.test.cjs installer/web/app.test.cjs
go build -ldflags="-H windowsgui -s -w" -o build/scale-workspace/NearMitra.exe .
go build -o build/scale-workspace/NearMitra-MCP.exe ./cmd/nearmitra-mcp
powershell -NoProfile -ExecutionPolicy Bypass -File tool/check_scale_workspace.ps1
git diff --check
```

**Physical-scale verification: NOT RUN.** No compatible physical scale was
used. Stability, measurement timestamp, calibration and real hardware
accuracy remain unverified. Camera recognition is independent of this
milestone; earlier physical failures and unverified live positive examples
remain recorded in the existing camera validation reports.

## Files changed in this milestone

- Gateway: `internal/iot/gateway.go`, `internal/iot/scale_configuration_test.go`.
- Shared view: `internal/capabilities/scale.go`, `internal/capabilities/resource_workspace.go`.
- Desktop: `internal/ui/resource_scale.go`, `internal/ui/resource_scale_test.go`,
  `internal/ui/resource_workspace.go`, `internal/ui/resource_workspace_handlers.go`,
  `internal/ui/server.go`.
- UI: `internal/ui/web/resource-workspace.js`, `internal/ui/web/resource-workspace.test.cjs`,
  `internal/ui/web/index.html`, `internal/ui/web/app.js`.
- MCP description (same tool/schema extended additively): `cmd/nearmitra-mcp/main.go`.
- Fixture harness: `tool/check_scale_workspace.cjs`, `tool/check_scale_workspace.ps1`.
- Report: `SCALE_RESOURCE_WORKSPACE.md`.

These edits are additions to the current checkout, not a reset of its earlier
uncommitted milestones. No camera, replay fixture, WASAPI provider or IPC
security implementation was changed by this milestone.
