# Platform boundaries

`windows/` contains existing Windows config, DPAPI, same-user IPC and audio metadata bindings. Existing native implementations in other application/provider packages retain their current owners; no code is relocated by these README additions.

`linux/`, `macos/`, `android/` and `ios/` are **RESERVED - NOT IMPLEMENTED** platform-port boundaries. Their README files describe purpose and dependencies. They have no supported builds, native bindings or CI targets. Port milestones are separately approved and have no assigned phase number/date.

Keep OS APIs behind Core ports and compose through the same runtime/authority/lifecycle owners. `apps/android/` is the existing Flutter companion; it is distinct from both a future platform binding and the P9 Android public SDK. Passing portable-domain CI on Linux does not establish a full Linux port.


See [the complete tree and module status](../docs/architecture/REPOSITORY_STRUCTURE.md) and [the governing target structure](../docs/governance/NearMitra_GitHub_Management.md).
