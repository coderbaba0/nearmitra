# Current Windows monorepo commands and compatibility locations

15 December 2026. Run current commands from the repository root. The Go module
identity remains nearmitra-windows-app; application source is apps/windows and
native bindings are platform/windows. No public SDK or release is implied.

- Desktop build: `scripts/windows/build-windows.bat`; output `build/windows/current/NearMitra.exe`.
- MCP source target: `./integrations/mcp`; approved current output is
  `build/windows/current/NearMitra-MCP.exe`. Use the exact approved process-local
  compiler/environment and isolated fixtures; do not download/select another tool.
- Internal replay CLI: `node integrations/cli/experiment/main.cjs --help`.
- Internal experiment library: `integrations/cli/experiments/experiments.cjs`.
- Historical entry filenames are retained as forwarding compatibility resources
  under `tests/compatibility/legacy-windows/`; they forward to those same owners.
  The former physical nearmitra-windows-app root is retired by the approved cleanup.
- Current manual fixture outputs use `build/windows/<fixture-family>/`. They are
  not automatically present or freshly validated merely because a directory exists.
- Historical artifacts are preserved under
  `build/legacy-local/nearmitra-windows-app/build/<original-family>/`. These are
  dated evidence, potentially sensitive profiles and old binaries, not trusted new
  test input unless an exact fixture checksum/owner contract explicitly selects it.
- Old external MCP client configurations may contain former executable paths.
  Update those owner-controlled configurations deliberately to the current MCP
  executable path; cleanup never reads or silently rewrites private client settings.

The strict controlled live fixture and its guide are in scripts/testing. Preserve
exact binary hashes, profile ownership, port preflight, no-extra-read and cleanup
assertions. Do not relax its path whitelist or run legacy installed-app/real-AppData
PowerShell harnesses unattended. Existing manual installer/signing scripts retain
their separate release approval requirements; none was executed for cleanup.

Android current tooling is `scripts/testing/android/`; the Flutter working directory
is apps/android. Root Android/Gradle/Dart leftovers were preserved as local archives,
not merged into canonical caches. Never delete keys, credentials or user stores as
part of build-output cleanup.
