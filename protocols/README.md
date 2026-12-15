# Protocol contracts and future responsibilities

Existing contract packages are `runtimeapi/`, `nearbycontrol/` and legacy `models/`. Current MCP goldens remain beside `integrations/mcp/`; protected audio IPC DTOs remain beside `platform/windows/audioipc/`; shared compatibility fixtures stay with their actual owners and `tests/compatibility/`. This documentation does not move or regenerate contracts.

The management tree assigns schemas, control contracts and compatibility fixtures to this boundary, but defines no additional child directory spellings. No speculative `schemas/`, protocol adapter or duplicate fixture tree is created. MQTT/CoAP/Modbus/ONVIF and other research candidates are future integration work, not implementations or selected dependencies.

Future schema/adapter work needs separate protocol/integration approval; public SDK conformance is P9 after contract stabilization. Preserve exact versions/goldens, bounded parsing, identity and permission boundaries. Keep transport mechanics separate from operation semantics and reuse authoritative policy; no second resource or session owner.


See [the complete tree and module status](../docs/architecture/REPOSITORY_STRUCTURE.md) and [the governing target structure](../docs/governance/NearMitra_GitHub_Management.md).
