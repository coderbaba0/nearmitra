# Offline file and folder queue - approval proposal

19 December 2026. **PROPOSED ONLY; NOT IMPLEMENTED OR APPROVED.** The maintainer
approved completing the current text/UI fixes and preparing this separate policy.
No files, folders, preferences or disk artifacts were queued by this proposal.

The old desktop keeps offline text in its private browser history and retries
confirmed Queued text when its route returns. Its existing native file/folder
handlers require an available Nearby recipient. The current WAN channel also
needs an explicitly connected data channel. Neither supplies a durable offline
attachment payload queue. A successful saved history row is not a saved payload,
and selecting a file is not proof that its bytes reached another device.

## Proposed initial policy

| Decision | Proposed behavior requiring approval |
| --- | --- |
| Ownership | One outbox inside the existing desktop Chat/history and transfer owners. No second browser queue, transport, daemon or permission authority. |
| Payload | Copy only explicitly selected files/folders into an application-owned private spool. This preserves the queued bytes if originals change. Never move, delete or modify original user files. |
| Disk budget | Initial ceiling512 MiB across the spool,256 MiB per job and32 queued jobs. These are proposed local offline limits, not changes to the existing online wire/storage limits. Reject before copying when capacity is insufficient; never evict another queued job silently. |
| Folders and batches | Reuse existing safe folder traversal/archive rules. Account for the resulting payload and temporary work before admission; stop at the queue budget without an unbounded archive or RAM buffer. A batch is not Queued until its admitted items are individually durable; report partial admission explicitly. |
| Storage location | Use an owner-only application-data directory and the existing guarded native storage conventions. Keep spool paths and target identifiers out of layout exports and public logs. Do not claim content encryption until an actual implementation is separately reviewed. |
| Retention | Expire waiting jobs after24 hours. Clearly show expiry before accepting the queue. Retire active transfer/reader handles before deleting only the exact owned spool copy. Retain a bounded outcome record; original files remain untouched. |
| Target | Bind the explicit gesture to one stable saved recipient and the chosen Nearby/WAN context. Names, avatars and IP reuse cannot transfer the intent to another device. No automatic WAN fallback or pairing. |
| Resume | Only a confirmed durable Queued payload may start when its exact permitted route becomes available. Existing WAN channel acceptance and grants still apply. No unattended new channel acceptance, capture or expanded access. |
| Uncertain result | Lost response, incomplete acknowledgement, failed final save, ambiguous target or interrupted Sending becomes Needs review. Never automatically replay it as a fresh upload. |
| Restart | Recover only validated manifests whose payload metadata and ownership match. Partial copies never become ready jobs. Interrupted Sending remains uncertain; do not infer cancellation or delivery. |
| Cancel | An explicit queue cancellation stops admission and requests the existing exact transfer owner to cancel if already started. Show pending cleanup until actual completion. Remove only the owned staged copy after handles retire. |
| UI | Display Waiting for device, Preparing, Queued, Sending, Needs review, Cancelled and Expired distinctly. Show actual copied/sent bytes where measured. Never show Sent merely because the local copy or metadata save succeeded. |

These values can be changed during approval. The default queue remains absent
until a policy is accepted; current offline file/folder attempts must explain the
limitation without fake progress or a false Queued/Sent result.

## Required implementation and validation after approval

1. Add bounded admission and crash-safe metadata/payload publication to the same
   history/native storage owners. Verify Windows permissions, path confinement,
   ordinary-file ownership and disk-full/copy/save failure behavior.
2. Integrate native file/folder pickers and browser drop/upload through the same
   private queue path. Preserve cancellation, actual body/reader cleanup, target
   binding and current file/folder validation.
3. Connect only confirmed jobs to existing transfer and shared state owners.
   Prove exact-once admission, retained active ownership and uncertainty handling;
   do not promise exactly-once remote delivery.
4. Test budget boundaries, simultaneous jobs, stale recipients, renamed/changed
   originals, restart recovery, expiry during cleanup, offline-to-online resume,
   auth retirement and partial batches. Include short laptop/theme/browser flows.
5. Perform separately authorized two-laptop/Android tests before claiming physical
   interoperability. Hosted CI and existing deferred integration gates keep
   their actual source epochs and status.

Approval must cover the payload copy, capacity and retention rules together.
This proposal authorizes no cleanup of existing build evidence, user data,
private configurations, keys, production/test outputs or repository history.
