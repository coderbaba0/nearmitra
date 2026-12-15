# Public strict-v1 certificate corpus

Four immutable public X.509 DER certificates from the retained desktop Java/JCA
opaque-key certificate-builder experiment in `build/p2-cert-review` (7 December
2026). They contain no private key. SHA-256 and encoder provenance are recorded
in `manifest.json`; the actual Go validator/pin callback consumes the same bytes.

The original cached BC1.79 fixture recorded four signatures and zero private-key
encoding requests. Its source/hash and raw evidence remain developer evidence,
not an app dependency or an approved current BC release. No Java/BC/Android tool
is needed to run these Go corpus tests.

All four certificates intentionally share one SPKI. Only `valid.der` has the
existing strict-v1 usage profile; an approved pin must not override absent KU/EKU,
server-only EKU or extra key usage. The historical validity interval is
2026-12-07T05:45:02Z through2026-12-07T07:45:02Z. Tests select the exact midpoint
and explicitly reject times outside the interval; production time/expiry is
unchanged. Never replace the assets merely because the wall clock has advanced.

The imported-byte test adds a stable independent encoder corpus to existing
Go-generated profile and real memory/loopback handshake fixtures. Callback
acceptance does not prove a TLS handshake, Android Keystore non-exportability,
OEM support, RFCOMM/BLE communication, authenticated resources, durable grants,
packaging, or deployed interoperability. Those gates remain separate.
