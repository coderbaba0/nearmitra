# Historical MCP SDK 1.0 client fixture

This is the existing NearMitra compatibility-test client, preserved byte-for-byte from the scoped P7 evidence. It negotiates protocol `2025-06-18`, checks the same four read-only tools, performs one saved Workspace read and closes its subprocess session. Its context is bounded to eight seconds with the original 200 ms termination interval. The executable's own build-info check requires the original SDK `v1.0.0`.

Run it only through the controlled Windows protocol/live-compatibility harness against the owned current NearMitra MCP executable. Do not point this historical client at arbitrary or untrusted servers. It is a **test-only nested module**, not another application runtime, public SDK, production dependency or P9 implementation. The application's module identity, minimum Go 1.25.0 and approved current SDK patch remain unchanged. The fixture's original `go 1.23.0` declaration is historical metadata; tests use the approved current compiler and do not install an old compiler.

The historical dependency pins, including SDK 1.0.0 and x/sys 0.10.0, are deliberately retained for backward-compatibility testing. Their presence is not a current dependency-security clearance or permission to deploy them. Current Core source/binary security checks and the qualified current-SDK review are separate; do not report this fixture as part of a clean production dependency graph.

Original public test inputs:

| File | SHA-256 |
| --- | --- |
| `go.mod` | `75ea6fa94d61ced2620968db8be61a4bdfd05fd3344863da86183c0def73ba60` |
| `go.sum` | `81c511352bc1dd954cf432005502383ac68ba480c49ebfabe2ae2e02d8c0c755` |
| `main.go` | `c3b56cc6ab9d3fff229c9a6e0de6f72d0f2bbdd212fbfce86771ab3e2e71baf8` |

The narrow repository `.gitattributes` rule preserves these original bytes on Windows and clean exports. Do not regenerate, reformat or update these pins to make an old-client check pass. Dependencies resolve into the ordinary test module cache; no binaries, cache contents or private configuration are committed here.

[LICENSE.go-sdk-v1.0.0.txt](LICENSE.go-sdk-v1.0.0.txt) retains the existing cached official SDK 1.0.0 MIT license, SHA-256 `46e22f28e5e8a03a09b0a7f144640797fdab852e494be12ae8d19bd55cebff0d`. It covers the referenced upstream SDK code, not a blanket legal/security clearance for every historical dependency. The fixture's NearMitra source remains under the repository's [existing license](../../../LICENSE).
