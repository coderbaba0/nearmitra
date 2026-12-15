# Provider responsibilities and status

Existing packages are `adapterhost/`, `ai/`, `calling/`, `capabilities/`, `iot/` and `streaming/`. They retain their current application/native dependencies and actual supported scope. A folder name does not certify every provider or physical device.

`camera/`, `audio/`, `screen/` and `sensors/` are **RESERVED - NOT IMPLEMENTED dedicated provider packages**, named by the management target tree. Existing related features stay in their current owners, including Windows UI/native bindings and the Flutter companion. No provider code or registrations are moved, duplicated or enabled.

Future provider extraction/implementation is a separately approved integration milestone using existing Core and P5 extension seams; no number/date is assigned. Providers must use the single runtime policy/session/lifecycle owners, explicit OS consent, typed protocol adapters, bounded work and actual completion. Core does not import UI/native capture; a rendered descriptor must not activate a resource.


See [the complete tree and module status](../docs/architecture/REPOSITORY_STRUCTURE.md) and [the governing target structure](../docs/governance/NearMitra_GitHub_Management.md).
