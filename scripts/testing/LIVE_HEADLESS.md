# Controlled same-PC Headless Core compatibility fixture

`live_headless.cjs` adapts the immutable accepted P7 fixture at
`build/p7-independent-core-readiness/runtime/live-headless.cjs`. It exercises the
new-layout independent Core, existing desktop CLI, four-tool MCP, original SDK
v1.0 client and a pinned synthetic adapter. It does not activate physical media,
WAN, models, Android or an installed application.

Run only after the current migration epoch passes its required regression,
architecture and advisory checks:

```powershell
node scripts/testing/live_headless.cjs ABSOLUTE_RUN_CONFIG_JSON
```

The caller must use a fresh owned evidence directory under repository `build/`,
with `owner.json` containing `purpose: "repository-migration-validation"` and a
random 64-character lowercase-hex `ownerToken`. The same token is in the run
configuration. The script refuses an existing `live-headless-evidence.json` and
never overwrites old receipts. No output is written if evidence ownership fails.

The schema-version-1 run configuration contains:

- `repositoryRoot`, matching this script's actual checkout root; `evidenceRoot`
  and matching `ownerToken`. The configuration itself is inside that evidence root.
- `sourceFreeze: {path, sha256}` referencing a root-relative manifest with
  `rootApproved: true`, a nonempty `epoch`, `hashes` and all 234 `SDKPaths`.
  Every source digest and the exact SDK file set are verified. Private local
  Firebase source must not appear in that manifest.
- `compiler: {path, sha256, version, cache: {goCache, goPath, moduleCache}}`.
  The existing approved Go 1.26.12 executable/hash is enforced. Cache paths are
  explicit; environment changes apply only to owned child processes.
- `binaries`, with `core`, `desktop`, `mcp` and `simulator`, each `{path, sha256}`.
  Desktop/MCP remain the existing paths under
  `nearmitra-windows-app/build/current/`. Core and simulator must be under the
  owned temporary directory, not new persistent executable paths.
- `temporaryRoot: {path, ownerToken}` naming a C: temporary directory matching
  `.../Temp/NearMitra-Repository-Migration-*`, with a matching `owner.json` and
  the same purpose value. This is a separate owner from the evidence directory.
- `legacyClientRoot`, exactly
  `tests/compatibility/mcp-sdk-v1` within this checkout. The original
  `go.mod`, `go.sum` and `main.go` hashes are enforced; no download/SDK replacement.
- `receipts: {build, graph, scans: {source, core, desktop, mcp}}`, each reference
  `{path, sha256}`. Receipt files must be under repository `build/` and refer to
  the same source freeze. They must record executed PASS outcomes.

The build receipt has `goSHA256` and the same four `binaries` path/hash entries.
The graph receipt has `noPrivateFirebaseSourceSelectedOrRead: true`. Each scan has
empty `findingIDs` and `scannerErrors`, `command.exitCode: 0`, and binary scans
match the current `binarySHA256`. Freeze attribution accepts
`sourceFreezeSHA256`, `freezeSHA256` or `sourceFreeze.freezeSHA256`.

Before execution, the parent reviewer writes `root-review.json` beside the run
configuration, containing `rootReviewed: true`, `liveFixtureApproved: true`,
`sourceFreezeSHA256`, `runConfigSHA256` and `scriptSHA256`. Receipts and this
review are evidence of the caller's completed checks, not a replacement for them.

The fixture requires ports 43880/43889 to be free and verifies the exact owned
listener/process executable before API mutations. It only stops children that it
spawned; it never closes an installed user app. Synthetic settings include poison
legacy/WAN/schedule sentinels, which must remain unchanged.

Acceptance retains exact MCP schema comparison, original-client saved reads,
12 cached CLI commands and six new plus one old MCP saved reads causing zero
additional adapter requests, two explicit simulated 22.5-degree reads, fresh
restart selection/no restored live observations, stale-selection/revoke denial,
30-second idle samples, graceful stop, closed-runtime unavailability and MCP EOF.
All owned children must close. Idle samples are not peaks or leak/hardware proof.

The runtime profile remains under the owned evidence directory for inspection.
Any later cleanup must verify ownership and exact targets. Deferred P7 integration
requirements keep their actual status; this fixture does not authorize P8,
publication, new persistent binaries or release certification.

The historical client is versioned as a test-only fixture, with its original
source/dependency pins and retained MIT notice. It is not a production dependency
or a P9 SDK; historic advisory matches are not represented as cleared. CI tests
the actual old client against a current closed-runtime MCP child, while this full
fixture verifies saved values against the owned simulated runtime.
