# Repository migration: verified package graph

14 December 2026. This records the existing implementation after the approved
mechanical migration. It introduces no new architecture, capability or public SDK.
The governing [GitHub management document](../governance/NearMitra_GitHub_Management.md)
is preserved byte-for-byte. [ARCHITECTURE.md](../../ARCHITECTURE.md) gives the current
overview.

## Public path inventory

[REPOSITORY_MIGRATION_PATHS.tsv](REPOSITORY_MIGRATION_PATHS.tsv) has one header and
two explicitly typed, contiguous groups: **1,288 `source_move` rows**, then
**16 `generated_log_untrack` rows**. A blank destination in the second group means
de-tracking a generated log while retaining its local file and Git history; it is
not a source move or authorization to delete it.

`before_sha256` is the approved pre-move working-tree hash from the move plan,
not a final after hash and not necessarily the Git blob hash under automatic
checkout newline conversion. Import rewrites, formatting and reviewed document
link changes have separate ownership/final-hash receipts. Do not use this TSV
alone to overwrite a later edit or reset the worktree.

Separately approved ignored local configuration relocation is deliberately absent
from this public inventory. Its metadata-only owner receipt remains local evidence;
no private paths, values or configuration hashes are published here.

## Actual package map

Each row moves the complete existing package and its colocated tests. The old
source prefix is `nearmitra-windows-app/internal/`; import identities were updated
inside the same application module. Mixed legacy packages retain their existing
boundaries and limitations rather than being presented as new pure Core modules.

| Original package | Current repository path | Existing responsibility |
| --- | --- | --- |
| `resource` | `core/resource/` | Portable resource/Workspace, admission, provenance and operation values |
| `identity` | `core/identity/` | Portable SPKI identity utility; no legacy trust promotion |
| `localfile` | `core/storage/localfile/` | Portable byte-storage port and result/limit values |
| `credentials` | `runtime/credentials/` | Credential repository boundary and references |
| `diagnosticlog` | `runtime/diagnosticlog/` | Existing bounded diagnostic writer and platform file variants |
| `pollcache` | `runtime/pollcache/` | Existing cached-poll ownership helper |
| `resourcehost` | `runtime/resourcehost/` | Independent Windows per-user composition; one runtime owner set |
| `runtimehost` | `runtime/runtimehost/` | Startup/rollback/shutdown owner |
| `runtimecontrol` | `runtime/runtimecontrol/` | Runtime commands and bounded replay fence |
| `extensionhost` | `runtime/extensionhost/` | Existing catalog/store/manager composition |
| `extensions` | `runtime/extensions/` | Authoritative extension manager, scoped grants and adapters |
| `localapi` | `runtime/localapi/` | Shared local session/resource/extension handlers |
| `localauthority` | `runtime/localauthority/` | One issued-ticket/session authority |
| `localingress` | `runtime/localingress/` | Local HTTP transport/auth/body guard and route inventory |
| `localserver` | `runtime/localserver/` | Listener/request/drain lifecycle owner |
| `runtimeoptions` | `runtime/runtimeoptions/` | Shared existing command/catalog option parsing |
| `runtimeapi` | `protocols/runtimeapi/` | Current internal runtime command contract |
| `runtimeclient` | `integrations/cli/runtimeclient/` | Canonical local CLI client |
| `agentconnections` | `integrations/agentconnections/` | Existing saved-context/MCP client integration |
| `audioipc` | `platform/windows/audioipc/` | Same-user Windows IPC and existing saved snapshot DTOs |
| `usersecret` | `platform/windows/usersecret/` | Windows DPAPI adapter |
| `windowsaudio` | `platform/windows/windowsaudio/` | Read-only Windows audio metadata adapter |
| `config` | `platform/windows/config/` | Existing Windows guarded configuration/persistence implementation |
| `models` | `protocols/models/` | Preserved legacy application/wire DTOs |
| `nearbycontrol` | `protocols/nearbycontrol/` | Existing authenticated control protocol; integration limits retained |
| `nearbytransport` | `transports/nearbytransport/` | Selected serial/RFCOMM clients with their shared native admission owner |
| `network` | `transports/lan/network/` | Existing LAN discovery/routing integration |
| `transfer` | `transports/lan/transfer/` | Existing legacy transfer owner; outside independent Core |
| `wan` | `transports/wan/` | Existing WAN integration; outside independent Core |
| `adapterhost` | `providers/adapterhost/` | Existing explicit adapter host implementation |
| `ai` | `providers/ai/` | Existing optional AI provider integration |
| `calling` | `providers/calling/` | Existing media/call provider implementation |
| `capabilities` | `providers/capabilities/` | Existing Windows capability/metadata projection |
| `iot` | `providers/iot/` | Existing IoT provider integration |
| `streaming` | `providers/streaming/` | Existing streaming provider integration |
| `chat` | `runtime/chat/` | Existing chat/conversation owner |
| `ui` | `apps/windows/internal/ui/` | Existing graphical Windows application/native/browser bindings |

The application module remains `nearmitra-windows-app`, minimum Go **1.25.0**;
controlled builds use the approved **1.26.12**. The current local MCP SDK patch
remains the same nested upstream module under `third_party/mcp-go-sdk/`.
Root manifests/dependencies are unchanged apart from reviewed package-discovery
ignore directives. There is no new application module, `go.work` or public SDK.

Existing command/main owners moved with their resources:

| Existing entry | Current path |
| --- | --- |
| Windows desktop main and native resource object | `apps/windows/` |
| Existing installer and its embedded inputs | `apps/windows/installer/` |
| Independent Headless Core command | `runtime/cmd/nearmitra-core/` |
| Existing four-tool stdio MCP command | `integrations/mcp/` |
| HTTP adapter simulator | `examples/http-adapter-simulator/` |
| Lab adapter | `examples/lab-adapter/` |
| Existing internal CJS experiment CLI/evaluator binding | `integrations/cli/experiment/`, `integrations/cli/experiments/` |

## Verified selected dependency closures

These are Go 1.26.12 Windows amd64 package counts, including standard-library and
external packages. They are not memory, latency, device-capacity or OS-portability
measurements. Reversing the approved package identities yields the exact accepted
P7 sets, with **zero added or removed packages** in all four selected closures.

| Selected target | Total packages | Project packages |
| --- | ---: | ---: |
| `runtime/resourcehost` | 216 | 18 |
| `runtime/cmd/nearmitra-core` | 220 | 21 |
| `integrations/cli/runtimeclient` | 206 | 9 |
| `integrations/mcp` | 245 | 11 |

```mermaid
flowchart LR
  Entry[Independent Core entry] --> Host[Existing ResourceHost]
  CLI[Canonical and desktop CLI clients] --> API[Existing local command API]
  API --> Host
  Host --> Workspace[One Workspace]
  Host --> Manager[One extension manager and scoped grants]
  Host --> Authority[One local ticket and session authority]
  Host --> Life[Existing startup listener and drain owners]
  MCP[Three saved MCP tools] --> IPC[Same-user protected snapshot IPC]
  IPC --> Workspace
  IPC --> Saved[Existing audio and completed replay snapshots]
  Manager --> Windows[Existing guarded Windows storage and DPAPI]
  Manager --> Adapter[Explicit pinned adapter operation]
  Capabilities[Existing MCP capability tool] --> Metadata[Read-only audio and Ollama metadata]
```

The diagram describes the independently selected runtime and existing consumers;
it does not imply that every legacy desktop operation has become a Core feature.
The selected runtime retains one Manager/Workspace/Authority/Fence and the same
lifecycle owners. No second daemon, permission store or registry was introduced.

## Enforced boundaries and review limits

- The three portable Core packages import no other project layer, native API,
  concrete store or AI implementation. Their production source remains the same
  after reversing package identities and normalizing formatting.
- Independent Core, ResourceHost and CLI closures exclude graphical UI, WAN,
  transfer/ZIP, discovery and capture/provider owners. Required Windows IPC,
  bounded persistence and DPAPI bindings remain selected through existing ports.
- `apps/windows/internal/ui` has the Go language's application-private visibility.
  The only production importer is `apps/windows/main.go`; Core/MCP do not import it.
- The MCP closure excludes UI/WAN/transfer/ZIP. Its existing
  `list_windows_capabilities` tool retains its documented read-only local
  audio/Ollama metadata exception. The other three tools read saved audio,
  Workspace and replay projections through existing protected IPC; they do not
  create another authority or implicitly activate a provider.
- The complete moved production graph is acyclic across the inspected OS variants.
  Independent review of 780 moved Go files found zero production-body/API/state/
  authority/native-ABI changes. Only three expected test source paths differed
  beyond imports/formatting. All 234 local SDK files and license texts retain
  their reviewed bytes; contract JSON retains its pre-move working-tree bytes.

Evidence is retained under ignored `build/repository-migration-20261214/`:
`move-plan.json`, `independent-go-review.json`, executed dependency-graph receipts
and `clean-source-go-validation.json`. The clean source validation independently
reproduced the same four selected package counts. New final after-hash/acceptance
receipts are maintained separately; historical P7 evidence remains immutable.

Android secure identity, legacy remote-grant migration, WAN trust, Desktop ZIP
aggregate policy, physical/browser/two-machine/deployed checks retain their actual
deferred integration status. A directory move or passing import graph does not
resolve those requirements. P8, public SDK implementation and release work remain
separately gated by the maintainer.
