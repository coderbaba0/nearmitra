# NearMitra pinned MCP admission patch

Patch ID: `nearmitra-admission-1` (local source patch; not an upstream release).

Base: official `github.com/modelcontextprotocol/go-sdk v1.9.1`, unchanged module
identity and minimum Go1.25. Exact 229-file / 2,759,288-byte cached upstream copy
and hashes: root `build/p7-mcp-admission-baseline/upstream-manifest.json`.
Upstream module checksum: `h1:rNIV7/c0NLIZpknHmxmdQsl8APoJOUpH/L+vf0NChvI=`.
The upstream LICENSE, documentation and attribution are retained unchanged.
NearMitra modifications remain under the included code license; this is no legal
or publication approval. Do not regenerate the upstream README/docs for this patch.

The maintainer approved the quotas and local patch on12December2026. Only opted-in
Stdio/IO/Command transports use `IncomingLimits`. NearMitra configures16 pending
messages and32MiB retained input on both its stdio server and Agent child client,
keeping the16MiB frame cap and all three previous protocol versions/four tools.
No new network transport, listener, tool, grant or provider operation.

The existing IO owner admits an entire legacy frame before dispatch; an oversized
batch is rejected before individual message decoding/queue publication. The byte
charge includes the full encoded frame capacity (including unknown fields) plus
detached params/results, method/ID/error backing. Shared batch count and bytes stay
charged through all workers AND final actual response-write completion. Responses
stay charged until their sole MCP Await consumer decodes/abandons them. Pending
responses also occupy a message slot. Overflow returns one static error, cancels
all calls/notifications and closes the carrier without queuing overload replies.
Cancellation/deadline alone never releases an active worker's input lease.

A standalone cancellation notification uses only the existing frame-bounded
transient parser/control path. The existing canceller consumes it synchronously
before another message is read, including behind a blocked ordinary handler;
it cannot enter an asynchronous bypass queue. To prevent uncharged retained peer
text, opted-in cancellation uses a static context cause and static log, preserving
the target's already charged ID. Default transports retain upstream behavior.
Cancel notifications inside a legacy batch are charged with that whole batch.

These are admission/retained-input limits, **not a hard process RAM/CPU limit**.
The decoder's frame-bounded read-ahead/scratch, decoded results retained by callers,
response output, GC/runtime overhead and a currently decoded control frame are
separate. The original Go1.27.5 maximum-size fragmented race failure remains
historical; the maintainer-approved Go1.26.12 controlled configuration is validated
separately in the independent Core acceptance report. This patch does not replace
its parser or establish a latency SLA. Real kernel
I/O or a handler ignoring cancellation can remain pending; only actual completion
retires work. No native/hardware/Windows-service or deployed guarantee.

Maintenance: preserve base/license hashes; retain a small reviewed patch against
that exact base; repeat new lifecycle tests, retained upstream transport tests,
NearMitra old schema/full-wire/SDK1 client/Agent fixtures, full regression/race and
source/current-binary scans on rebases. Do not treat local replacement metadata as
an official upstream release or assume a scanner identifies its version correctly.
Rollback the selected patch/replace/options together after checking owned hashes;
never restore the whole cumulative worktree or migrate user data.
