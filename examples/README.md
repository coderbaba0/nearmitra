# Existing examples and future samples

`http-adapter-simulator/` and `lab-adapter/` are existing adapter examples; `experiment-sdk/` contains existing limited Python/CSV experiment demonstrations. The last name is historical internal tooling and is not a public SDK. Run only documented explicit synthetic flows; preserve SIMULATED provenance and actual device/credential requirements.

The management document requires reproducible developer examples but assigns no extra future example path names. Public Go/Python/Android SDK samples belong to P9 once contracts are reviewed; further transport/hardware samples need separate integration approval. No fake example implementation, new language module or build target is created.

Examples consume the same approved runtime/protocol/extension boundary. Do not copy Core, create grant/session authorities, embed credentials, activate hardware implicitly or depend on an ignored private developer file. Unsupported future samples are NOT IMPLEMENTED and are not active CI targets.


See [the complete tree and module status](../docs/architecture/REPOSITORY_STRUCTURE.md) and [the governing target structure](../docs/governance/NearMitra_GitHub_Management.md).
