# P8 MCP and SDK - Original and functional review

17 December 2026. **IMPLEMENTED; AFFECTED GATES PASS; LOCAL PREVIEW READY; OWNER VISUAL REVIEW NEXT.**
The maintainer authorized BUILD Original10, MCP and SDK, using the existing
Windows presentation framework and supported authenticated Agent Connections
flows. This slice adds no MCP tool, server-management backend, dependency,
permission or public SDK. Final affected browser/asset validation passed and the same local preview is updated.
This remains scoped source/synthetic evidence; owner visual approval is next.

Reference: [10 MCP and SDK Original](../design/windows/NearMitra_AI_Desktop_UI/Originals/02_BUILD/10_MCP_and_SDK_Original.png).
The tab strip, integration hero, five feature tiles, quick-start steps, local
target/tool inspector and lower status panels follow the Original. Its two
running servers, eight tools, SDK versions/downloads and traffic counts are
illustrative design data. The implementation substitutes actual source contracts,
explicit local diagnostic results and truthful P9 reservations. See the
[Original/current comparison](../../build/p8-home-preview-20261215/mcp-original-comparison.html).
Comparison fixtures remain isolated from live application state.

## Dynamic presentation and reuse

Entry: `p8.html?page=mcp`. Modules:
[presentation schema](../../apps/windows/internal/ui/web/pages/build/mcp/presentation.js),
[widget views](../../apps/windows/internal/ui/web/pages/build/mcp/view.js),
[styles](../../apps/windows/internal/ui/web/pages/build/mcp/view.css) and
[existing-API controller](../../apps/windows/internal/ui/web/adapters/mcp-controller.js).

| Trusted widget | Connected presentation |
| --- | --- |
| stats | Overview, MCP Servers, SDKs, API Docs, Examples and Integrations tabs; four source tools and public SDK reservation status |
| inventory | Integration hero, reusable feature tiles, source-tool search and five-step manual setup/local-test workflow |
| selection | Private selected-file summary plus the exact four shipped tool descriptions; selection is not running-server status |
| quick-actions | Go/Python/Android P9 reservation cards and fixed navigation to existing P8 Resources, Extensions and Adapters |
| observations | Actual local diagnostic stages, point-in-time outcome, explicit saved-status refresh and trust-reviewed local test |

All five definitions use the sealed trusted widget registry, versioned
presentation/resource schemas, renderer, shared icons/components and lifecycle
scopes. Descriptors cannot supply executable code, HTTP routes/methods, process
commands or arbitrary navigation targets. Selected tool cards show inert source
descriptions; they do not call those tools or register actions returned by a child.

The Original is the customizable default, with the existing closed layout engine
initially allocating64 percent to inventory. Inventory width, optional panel
order/visibility, preview/cancel, undo/redo and revision-aware save reuse the same
presentation mechanism. Required setup, selection and navigation remain reachable.
Stored layouts contain only bounded presentation settings, never local paths,
setup commands, private profiles/tokens, grants, tool results or live sessions.

Typography uses the established Windows family and shared semantic scales:
primary tabs14px, body13px and secondary/controls12px. The hero retains its title
hierarchy. Short-height clients use scrollable steps, detail/status panels and
bounded dialogs rather than reducing working text to tiny captions. Both themes,
keyboard focus, reduced motion, responsive sidebar and assistant clearance reuse
the existing shell. Activity feedback reflects a real pending response only.

Go embedding, explicit asset/MIME whitelisting and ordered script loading remain
the hosting boundary. Existing authenticated local-session access loads before
the controller. Test modules and arbitrary asset aliases are not public assets.
There is no new monolithic app.js/style.css or independent desktop host.

## Seven supported functional flows

| Flow | Existing functionality now exposed directly in P8 |
| --- | --- |
| Default setup | Once the existing parent reports a connected desktop, read saved Agent Connections metadata and seed its sibling MCP executable path; absence remains visible |
| Manual path | Edit the complete absolute local NearMitra-MCP.exe path privately; reject unsupported/control-character/oversized input rather than silently testing a truncated path |
| Native browse | Explicitly invoke the existing Windows executable picker and preserve the prior selection if the owner cancels |
| Manual client setup/copy | Choose Codex, Gemini or generic JSON, review the selected-path template and explicitly copy it; clipboard failure leaves selectable manual text |
| Finite local diagnostic | Review the captured executable, explicitly confirm trust and run initialize, tools/list and one saved Workspace read |
| Status and source contract | Inspect each real diagnostic stage separately from four shipped tool descriptions, freshness and current external-client verification |
| Existing P8 controls | Fixed actions open the already implemented Resource Registry, Extension Center or Protocols and Adapters owners; no new AI page or resource authority |

Tabs and setup steps are presentation changes. Browse, copy, executable testing
and saved-status refresh require explicit actions. Selecting a client, opening a
tool description, restoring a layout or mounting the page starts no executable,
picker, provider, capture or client-configuration mutation.

The page uses the existing parent state subscription, without another polling
feed. The single initial settings GET waits for that verified connection. It is
saved setup metadata, not process discovery. Disconnect/access denial aborts
requests and marks prior results historical; there is no credential rebootstrap,
automatic command retry or late-result publication into a replacement context.

## Existing authenticated API contracts

Sources: [Agent Connections handlers](../../apps/windows/internal/ui/agent_connections.go),
[existing frontend](../../apps/windows/internal/ui/web/agent-connections.js),
[native picker](../../apps/windows/internal/ui/dialogs.go) and
[finite local diagnostic](../../integrations/agentconnections/mcp.go).

| Existing contract | Result and boundary |
| --- | --- |
| GET `/api/agents/settings` | Version1, default sibling `mcp_path`, `path_available`, an unrelated AI profile and client-verification wording. The P8 controller projects only validated setup metadata; profile, token and raw prose are discarded. No executable or provider probe occurs. |
| POST `/api/agents/pick-mcp`, `{}` | Existing native picker; returns `{path}` after filename/path/file checks, or an empty path for cancellation. It does not execute the selection. |
| POST `/api/agents/test-mcp`, `{path}` | Existing bounded diagnostic returns `local_test_passed`, `actual_client_verified:false`, three named checks, optional listed tools, `desktop_available` and `observed_at`. HTTP200 alone does not establish success. |

Both explicit POSTs reuse the existing authenticated boundary and
`X-NearMitra-Workspace: user-action` contract. The local-test JSON input is capped
at4096 bytes. The P8 private editor additionally bounds the path to2048 UTF-8 bytes
and verifies that its serialized request fits the backend limit. Accepted model
responses are bounded at256KiB, parsed as plain data and projected onto fixed
fields. Raw response errors, private AI profile/token fields and unknown tool
names are not copied into public widget bindings, layout storage or logs.

The native picker is serialized by its existing global picker mutex and runs on
the locked OS thread. It has no request-context cancellation: aborting fetch or
disposing a view cannot promise the native dialog closed. The UI retains pending
feedback until its response settles and suppresses stale publication. Its local
request state is not proof of native or child-process completion.

Backend executable checks require an absolute path, reject a UNC prefix, require
the case-insensitive filename NearMitra-MCP.exe and `Stat` a regular file. These
checks do not verify signature, hash or provenance; `Stat` follows reparse/symlink
targets. A renamed executable can meet those checks. The page therefore requires
an explicit trust review before running the selected file, rather than presenting
Browse or a matching name as binary authentication.

The trust dialog captures the full private path and an opaque selection ID. Path
edits invalidate that ID, including A-to-B-to-A edits and rejected oversized/control
input. A review for an older selection cannot approve a newer one. Busy controls
cannot change the selection during the admitted operation; disconnect/disposal
fences its result. Closing the review clears its path and trust checkbox. The
full path/setup text is delivered only through the trusted private editor/review
ports and cleared from those views when disconnected, hidden or disposed.

The existing backend admits one local test per Agent Connections owner. It uses
`exec.CommandContext` with the selected executable directly, no shell or arguments,
a hidden child window and discarded stderr. Its context timeout is8seconds,
WaitDelay1second and transport termination duration200milliseconds. The SDK frame
cap16MiB and retained-input limits16messages/32MiB remain unchanged; they are not
whole-process RAM/CPU or absolute cleanup-time guarantees. Session close remains
owned before the helper returns. No new cancel-child or process-log API is added.

The diagnostic checks are exactly initialize, tools/list and
get_windows_resource_workspace. Initialization checks the reported server name;
tool listing requires Workspace to be present. Neither authenticates the binary
or verifies an exact four-tool identity. A listed unknown tool is counted but not
adopted as an action. The final stage requires a usable version1 saved desktop
Workspace. A closed/unavailable desktop is a failed stage, not a successful
resource connection. Partial/not-run stages remain distinct from a complete pass.

## Manual setup and external-client verification

Generated setup reuses the existing PowerShell single-quoted literal escaping:
embedded single quotes are doubled, and path metacharacters remain literal data.
Generic JSON contains only `mcpServers.nearmitra.command` and empty `args`.
The explicit Copy action writes clipboard text when available; it never applies
configuration, invokes a client CLI, installs software or adds a trust bypass.

The local diagnostic always returns `actual_client_verified:false`. It exercises
the finite local MCP child, not actual Codex or Gemini. Current client verification
is therefore NOT RUN. The separate dated Codex verification in
[Agent Connections evidence](../guides/windows/AGENT_CONNECTIONS.md) remains its
historical result; it does not certify the newly selected file or another client.
Gemini's historical NOT RUN remains unchanged. No automatic external-client test
or model request is hidden behind setup, status refresh or navigation.

The existing Agent `/context`, `/ask` and approved Job APIs belong to their own
AI/Resource owners. They are not MCP server-management endpoints and are not
recreated on this page. This slice does not implement the later AI Agent screen.

## Exact shipped MCP contract and SDK reservations

Source: [MCP entry](../../integrations/mcp/main.go),
[frozen four-tool schema](../../integrations/mcp/tools.v1.json) and
[MCP guide](../guides/windows/MCP.md). The existing server is opt-in stdio JSON-RPC,
with source identity nearmitra-windows. Protocol compatibility includes
2025-06-18,2025-03-26 and2024-11-05. The local test selects2025-06-18. Source version
metadata is not evidence of a selected file's binary version or current process.

| Existing tool | Preserved read-only scope |
| --- | --- |
| `list_windows_capabilities` | Explicit local Windows audio endpoint and configured loopback Ollama metadata observations. This is the documented metadata exception, not a cached-only tool; no capture, inference or resource grant. |
| `get_windows_audio_activity` | Saved desktop-owned WASAPI activity through protected same-user IPC; no PCM, playback or capture startup. |
| `get_windows_resource_workspace` | Saved Resource Workspace through the same protected owner; no fresh phone/gateway/provider read or implicit approval. |
| `get_windows_replay_result` | Saved compact accepted replay result/provenance; no file import, replay run or physical experiment. Declared camera verification is not independent verification. |

All four retain empty-object arguments, read-only annotations and their existing
wire/schema behavior. The local test calls only the saved Workspace tool; it does
not call capabilities or initiate its metadata probes. Tool descriptions/card
selection themselves perform no MCP call. There is no generic arbitrary-tool-call
HTTP endpoint, server CRUD/start/stop registry, daemon inventory or log/traffic
service to populate the reference's sample running-server metrics.

[Public SDK reservations](../../sdk/README.md) are Go, Python and Android only,
README-only NOT IMPLEMENTED/P9. No downloadable package, SDK version/install
command, public Flutter/Dart or JavaScript SDK is invented. The existing patched
upstream [MCP Go SDK dependency](../../third_party/mcp-go-sdk/NEARMITRA_PATCH.md),
internal experiment examples and Flutter companion are distinct from public
NearMitra SDK delivery. They retain their original provenance and scope.

## Validation, evidence and rollback

Final web suite: **1,432 PASS / 114 files**, zero failures/skips, 3.506s,
`mcp-node-accepted-final.json`. Controller 29 and final view 23 focused tests are
included in that suite. Secure embed/MIME/encoded-alias/load-order checks: four
PASS per exact Go1.26.12 (50.402s) and minimum1.25.0 (26.166s), `mcp-assets-final`.
Their unchanged manifest/order gates remain applicable after the final JS repair.
The exact source/UI four-tool name parity check also passes. Full P7/migration,
race, external-client and physical suites were not repeated for this UI slice.

Existing isolated Edge/CDP: **20 groups PASS**, six typography/12 geometry samples
and 14 screenshots, both themes and 1366x768,1280x720,1024x600 CSS viewports at
simulated DPR1/1.25/1.5. Receipt: `browser-mcp-2026-12-17T12-57-53-614Z/result.json`.
Keyboard focus/Tab/Escape, scrollable dialogs, action hit tests/assistant clearance,
layout customization, private setup copy, trust/ABA, partial failures, historical
results and 401 shutdown were exercised with isolated authenticated API fixtures.
No real selected executable/native picker/client commands/config writes/device or
provider ran in that fixture. The owned Edge retired; no new dependency installed.

The first browser run found an undersized17px action icon, corrected to18px.
Independent review reproduced private trust/path surviving disconnection; retained
RED and23-test GREEN prove immediate clearing/closing. A second browser failure was
fixture preparation: compact offscreen actions needed scrolling before visibility
measurement. Corrected preparation retains all bounds and pointer-hit assertions.
Initial view preparations and all failed receipts remain with their actual epochs.
In-app browser remains BLOCKED before JS by missing sandboxPolicy. Neither Node
DOM doubles nor browser API fixtures establish native picker/physical behavior.

Owned idle runtime22616 was path/hash/port verified and gracefully retired through
the existing authenticated command. Current runtime17760/visible Edge4520 serves
all256 embedded public assets byte-for-byte from source (`mcp-preview-assets.json`).
No force, installed-app stop or new portable EXE/ZIP. Use `launch-preview.bat` or
the existing [interactive MCP page](http://127.0.0.1:43880/p8.html?page=mcp) with the
normal authenticated local session. Configured normal startup remains approved;
verification triggered no physical operation. Production and three test bundles
remain preserved. Final owner visual review is next.

Use the existing `build/p8-home-preview-20261215` evidence root, beginning with
`mcp-before.json`:1,817 public inputs and owned beforetexts. Final consolidated
receipt is `mcp-final-result.json`; comparison is `mcp-original-comparison.html`.
Failed preparations remain alongside corrected executions, with their actual
source epoch and outcome. Do not create another permanent milestone/cache tree.

Preserve the independent Core, existing functional default UI, all prior P8 pages,
single state/feed/consent/resource owners, three physical-test packages, production
and current preview artifacts, Original images, all private configurations/keys/
profiles/user data, licenses, SDK patch and Git history. Rollback only hash-matched
owned MCP hunks/new modules and their integration together; never reset cumulative
user/P8 work or remove an entire evidence tree. Update the same owned local preview
only after affected gates pass; no new portable EXE/ZIP for this iteration.

Current hosted CI, actual external-client, physical and deployed acceptance are
NOT RUN. Accepted historical8/8 retains its tested source epoch. Android secure
identity, legacy trust migration, WAN, ZIP aggregate policy, historical H: folder
publication and hardware/two-machine/browser/deployed qualifications retain their
actual deferred/unresolved status. No following screen, new backend/dependency/
permission, cleanup, Git publication, release or P9 is authorized by this slice.
