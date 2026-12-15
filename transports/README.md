# Transport responsibilities and status

Existing code remains in `lan/network/`, `lan/transfer/`, `nearbytransport/` and `wan/`. These preserve current LAN/discovery/transfer, selected RFCOMM/serial clients and WAN integration, with their existing security and physical-validation limits. WAN/legacy transfer stay outside independent Core.

`p2p/`, `bluetooth/`, `ble/` and `usb/` are **RESERVED - NOT IMPLEMENTED dedicated packages**. Their absence of implementation does not remove or deny selected existing P2P/RFCOMM/serial behavior elsewhere. Future work requires separate integration/hardware approval following P2 boundary work; no phase/date or new device support is promised.

Transports own endpoints, framing, channels, bounded buffering, routing constraints and cleanup. Protocol translation, authenticated identity, resource grants and native operation completion remain distinct existing owners. Do not duplicate native admission state, bypass consent or silently downgrade/fallback.


See [the complete tree and module status](../docs/architecture/REPOSITORY_STRUCTURE.md) and [the governing target structure](../docs/governance/NearMitra_GitHub_Management.md).
