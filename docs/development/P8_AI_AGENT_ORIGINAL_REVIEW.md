# P8 AI Agent - Original12 and existing API review

## Current correction - ordinary direct chat and safe Markdown

18 December 2026 correction. Ordinary AI messages now use direct Send/Enter
without a repeated request-review modal; Shift+Enter inserts a new line. The same
explicit gesture captures the existing opaque provider/context/target admission.
Remote saved-context consent remains inline and single-use. Job Status reads and
local AI Allow/Revoke retain deny-first identity/operation review dialogs. No
backend or authorization check was relaxed and model output remains non-executable.

A reusable dependency-free safe DOM Markdown component supports headings,
paragraphs, emphasis, lists, blockquotes, tables, fenced/inline code and explicit
protected http(s) links. HTML stays text and images do not auto-load. Admitted
answers up to the existing256KiB conversation limit retain complete text; complex
formatting falls back visibly to complete plain text. Separate depth/node/work/
line budgets bound formatting; out-of-contract input is visibly limited. This is
a supported Markdown subset, not full CommonMark or programmable content.

The chat now has a wider reading region, restrained assistant presentation,
source/time/explicit Copy using the existing icon/clipboard port, readable shared
typography, a compact one-to-three-line composer and concise pending/error states.
Routine warning paragraphs and the repeated request badge were removed. Successful
current responses clear only their accepted draft; failed/stopped drafts remain.
Typing and unchanged state updates retain the answer DOM and text selection.
Copy/scroll uses actual reachable controls without smooth-scroll focus traps.

Final1,793 web tests/127 files PASS (4.228s,0fail/skip), including65 controller
and55 Markdown/view checks.18 isolated real Edge groups PASS on a frozen source
epoch: direct click/Enter without dialogs in all three modes, Shift Enter,
Markdown/code/table/XSS/no-image-load, explicit Copy, draft success/Stop behavior,
inline remote consent, unchanged Job/permission reviews, actual dynamic geometry,
both themes, three laptop viewport/DPR combinations and denial/private retirement.
Six typography/geometry samples,9 screenshots,279 current public assets and one
serial parent state request per document. Four secure asset/embed/MIME/order
checks per exact Go1.26.12 (8.097s) and minimum1.25.0 (6.693s) PASS. No full
P7/migration/application/race/hardware run was repeated or relabeled.

The verified-idle owned preview24504 retired through authenticated graceful
shutdown. Current runtime11896/visible Edge21900 serves all279 source assets
byte-for-byte at the same launcher/output/cache. No installed app was stopped,
new portable package produced, real model/device request or settings mutation
issued by live verification. Configured startup retains prior explicit approval.
Production/three test bundles,234 SDK files, licenses, private data and Git
HEAD/index/history remain preserved. Hosted CI/provider/device/deployed and
screen-reader validation NOT RUN; historical8/8 and deferred scopes unchanged.

Evidence in existing build/p8-home-preview-20261215: ai-chat-polish-before.json
(1,866 public baseline inputs/26 beforetexts), ai-chat-polish-node-final.json,
ai-chat-polish-assets-initial.json, browser-ai-chat-polish-2026-12-18T07-23-49-839Z/result.json,
ai-chat-polish-preview-assets.json, ai-chat-polish-comparison.html,
ai-chat-polish-final-result.json and ai-chat-polish-owned.patch. Initial obsolete
modal assertions/test-encoding preparation and the actual Copy scroll failure
remain recorded with their FAIL scope; corrected runs pass without skipped
security checks or relaxed backend policies. Owner visual review is next.
No next screen, dependency/backend, cleanup, publication, release or P9.

The earlier Original12 implementation record below retains its original source
epoch; mandatory ordinary-message modal wording is superseded by this correction.


18 December 2026. **IMPLEMENTED; owner visual approval pending.**
Latest maintainer instruction authorizes only AI Agent, immediately below Workspace.
Preserve all preceding P8 work, default desktop/Core, private records and Git history.

## Reference and composition

Original: [12_AI_Agent_Original.png](../design/windows/NearMitra_AI_Desktop_UI/Originals/03_ORCHESTRATE/12_AI_Agent_Original.png).
Keep the seven-view navigation, Agent Hub, central Playground, template/scope
choices and status/activity hierarchy. Match useful proportions, consistent shared
font/control/icon scales, subtle borders, readable dark/light themes and effective
laptop height. The written flat Windows design system remains authoritative over
decorative mockup gradients. Reference agents, running counts, detections, loaded
models, workflows and datasets are not runtime evidence.

The page uses a trusted presentation schema and five reusable registered widgets,
with an independent presentation-layout profile. Stored geometry cannot contain
prompts, answers, context, routes, tokens, model commands or resource grants.
The shared authenticated desktop state feed remains the single polling owner.

## Existing functionality and boundaries

| Function | Existing owner/API | Integration requirement |
| --- | --- | --- |
| Saved-context preview | POST /api/agents/context | Explicit scope booleans; existing same-user saved snapshot only, no model/device read |
| Saved-context question | POST /api/agents/ask | Captured profile token, selected context, question and explicit remote consent; backend rereads profile/context before accepting |
| My AI question | POST /api/ai/query | Existing configured provider, explicit reviewed prompt; no duplicate configuration or inference owner |
| Nearby AI question | POST /api/ai/nearby-query | Exact current Nearby target and NDJSON completion; no automatic WAN fallback or replay |
| Local AI device access | POST /api/ai/peer-permission | Reviewed exact target and Allow/Revoke, no automatic global sharing, failed-save uncertainty retained |
| Sharing metadata | GET /api/ai/selected-sharing | Describes local outgoing permission to serve the peer; does not establish the remote owner's grant |
| Model/profile metadata | GET /api/agents/settings | Project provider/model/remote flags only; ignore private MCP path and keep profile token private |
| One-shot Job review | POST /api/agents/job-read/prepare | Exact enabled/paired existing Lab Job Status extension; preparing does not read the adapter |
| One-shot Job approval | POST /api/agents/job-read/execute | Unexpired captured approval, explicit confirmation; one status read, no job execution/model call |
| Cancel prepared Job read | POST /api/agents/job-read/cancel | Discard the exact existing one-read approval |
| Configuration/permissions | Existing P8 Settings AI tab | Reuse private drafts and current save/consent owners; no second configuration store |
| Extensions/resources/MCP | Existing P8 page navigation | Approved existing module controls, no old-UI handoff required |

The saved-context path has stronger backend profile/context fencing than the
legacy My AI query API. My AI metadata can be checked before/after a request in
presentation, but its legacy endpoint has no atomic supplied-profile-token
contract. Do not claim this UI adaptation fixes that backend limitation.
Likewise client Abort requests cancellation; it does not prove an uncooperative
provider/native worker completed. Admission remains pending through real cleanup.

Model output is inert selectable text. An answer never executes a tool, updates
layout, changes trust or starts a resource action. Remote/local context disclosure
and explicit user review must precede sending. No prompts, answers, private
context, API keys, device routes or approval tokens enter public schemas/layouts,
logs, test receipts or persistent browser storage.

## Honest planned areas

Autonomous agent CRUD/runner, Agent Builder, generalized tools, schedules, durable
memory and marketplace have no implemented backend. Their reference views must
explain that boundary and offer supported existing controls. The narrow approved
Job Status read is not a generic agent tool engine or permission to run a job.
Reference templates may select a question/context scope without querying a model
or device. No live sample agents, fabricated activity or invented throughput.

## Validation and rollback

Evidence stays in the existing ignored build/p8-home-preview-20261215 directory.
The owned ai-agent-before.json freezes public input hashes, precise beforetexts,
HEAD/index and current preview pointer. Only affected UI/controller, embedded
asset security and isolated real-browser checks will run. P7/migration regressions
and physical/deployed checks are not repeated or relabeled.

Final acceptance:1,769 web tests across126 files PASS,0failure/skip (3.456s).
Seventeen isolated real Edge groups PASS on one frozen source epoch,277 public
assets,6 typography/6 geometry samples and15 screenshots: actual sidebar pointer/
Enter/collapsed rail, templates/drafts, explicit exact-context/remote review,
My AI/NDJSON Nearby responses, reachable Stop and denial wipe, one-read Job
prepare/cancel/execute, local AI Allow/Revoke, actual layout width/reorder,
Settings reuse, both themes and three viewport/DPR combinations, including
Nearby controls on a short scaled laptop. One parent state request per document;
no real provider, physical device or user profile participates in these fixtures.
Four asset/embed/MIME/alias/load-order checks PASS on each exact approved compiler:
Go1.26.12 3.902s, minimum1.25.0 3.372s. Subsequent JS/CSS changes leave the exact
manifest/order and Go behavior unchanged; final bytes are verified in browser
and compiled live preview, not claimed as a second full Go/application test run.

Receipts: ai-agent-node-acceptance.json, ai-agent-assets-initial.json and
browser-ai-agent-2026-12-18T06-54-32-125Z/result.json. Earlier browser preparation
failures for quoted selector/painted SVG selection and the source-freeze guard
stop remain immutable. Final run checks the actual stroke of the outlined Send
icon, semantic primary foreground, hover and actual customizable geometry.
The confirmed short-height overflow/focus trap is corrected with thin explicit
Playground scrolling, without reducing readable type. No registry guard was
weakened: public Job action IDs use the existing dotted action vocabulary.

The verified-idle owned preview18660 was gracefully retired; current runtime24504
serves all277 source assets byte-for-byte from the same approved output/cache.
Production and physical-test packages are preserved. The visible Edge window21900
is available; native accessibility inspection did not expose its sidebar button,
so automated live page selection is NOT claimed. Select AI Agent in the running
preview. Actual sidebar routing is independently verified by the isolated browser.
No model/physical/settings action was issued by live asset verification; normal
configured desktop startup retains its earlier explicit approval.
Current hosted CI NOT RUN; accepted historical8/8 and all Android/identity/WAN/
ZIP/H:folder/hardware/deployed qualifications remain unchanged.

Rollback only the hash-matched owned beforetexts or selected later hunks and
owned new AI files, as one composition/asset/registry unit. Preserve all user
layouts/preferences, prior P8 changes, private data and immutable evidence.
No cleanup, commit/push/merge/release/P9 or following screen is part of this slice.
