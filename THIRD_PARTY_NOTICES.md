# Third-party notices for the NearMitra Windows application

## Windows presentation SVG assets — 15 December 2026

The P8-A Windows Desktop preview uses a curated static subset of Microsoft
[Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons),
pinned at `acc9fdaa5aa29883ff9acf9b5c944c18d2eb7331`: 87 SVG files (including17
added for the original Home reconstruction), with 24px
Regular icons and selected Filled variants. Exact source paths and SHA-256
hashes are preserved in [the asset manifest](third_party/fluentui-system-icons/manifest.json).
The upstream [MIT LICENSE](third_party/fluentui-system-icons/LICENSE) and
[NOTICE](third_party/fluentui-system-icons/NOTICE) are retained byte-for-byte.
The [subset record](third_party/fluentui-system-icons/README.md) describes the
generated theme-color adaptation; original SVG bytes remain unchanged.

This adds static Windows artwork, with no npm/React/Flutter/font package or Go
dependency change. Original custom NearMitra vector presentation assets follow
the repository license. Distribution still requires the applicable notices and
separate release review; this work does not authorize a release.

## Existing Go dependency and toolchain inventory

Inventory date: 2026-12-14. Maintainer-approved controlled builds use Go1.26.12; ten runtime/vendor license and patent texts are byte-identical to the earlier copies. This index covers the production Go package dependency closure of the Windows desktop entry point (`.`) and MCP entry point (`./cmd/nearmitra-mcp`) after the SDK v1.9.1 upgrade. The prior inspected closure has10 external module identities/35 packages; the SDK identity is now replaced by its pinned local source plus the approved admission patch, rather than an unmodified official binary dependency. The module minimum is Go1.25.0. The exact patch and refresh/rollback requirements are in [NEARMITRA_PATCH.md](third_party/mcp-go-sdk/NEARMITRA_PATCH.md).

The files linked below are byte-for-byte copies from the selected local Go module cache and the approved Go source distribution. Their SHA-256 values were compared with the originals after copying. A directory-local `.gitattributes` disables line-ending normalization for these texts so the recorded hashes survive checkout. Descriptions here aid navigation; the preserved upstream texts govern their respective works.

This is a source-tree inventory and notice collection. It does not establish legal clearance, approve a release, or establish that an installer or other distribution contains these notices. The release owner must carry the applicable notices with the shipped artifacts and refresh this inventory when dependencies, build target, build tags, or the Go version change.

## Production modules

The source location for external modules is `%GOPATH%\pkg\mod\<escaped module>@<version>`, with `%GOPATH%` set to `C:\Users\user\go` during inspection; the SDK uses `third_party/mcp-go-sdk`. Go cache escaping represents `Microsoft` as `!microsoft`. Module checksums below identify the original selected archives, not a checksum of the locally patched SDK. Historical versions and test-only dependencies retained in `go.sum` are outside this production inventory.

| Module | Version | Upstream license description | Preserved files |
| --- | --- | --- | --- |
| `github.com/Microsoft/go-winio` | `v0.6.2` | MIT | [LICENSE](third_party/licenses/github.com_Microsoft_go-winio_v0.6.2_LICENSE.txt) |
| `github.com/google/jsonschema-go` | `v0.4.3` | MIT | [LICENSE](third_party/licenses/github.com_google_jsonschema-go_v0.4.3_LICENSE.txt) |
| `github.com/modelcontextprotocol/go-sdk` | `v1.9.1` | Apache-2.0 and retained MIT contributions; CC-BY-4.0 for non-specification documentation (see below) | [LICENSE](third_party/licenses/github.com_modelcontextprotocol_go-sdk_v1.9.1_LICENSE.txt) |
| `github.com/segmentio/asm` | `v1.1.3` | MIT | [LICENSE](third_party/licenses/github.com_segmentio_asm_v1.1.3_LICENSE.txt) |
| `github.com/segmentio/encoding` | `v0.5.4` | MIT; embedded Go Authors BSD-style attribution in json/codec.go (see below) | [LICENSE](third_party/licenses/github.com_segmentio_encoding_v0.5.4_LICENSE.txt) |
| `github.com/yosida95/uritemplate/v3` | `v3.0.2` | BSD-3-Clause | [LICENSE](third_party/licenses/github.com_yosida95_uritemplate_v3_v3.0.2_LICENSE.txt) |
| `golang.org/x/oauth2` | `v0.35.0` | BSD-3-Clause | [LICENSE](third_party/licenses/golang.org_x_oauth2_v0.35.0_LICENSE.txt) |
| `golang.org/x/sync` | `v0.20.0` | BSD-3-Clause; additional patent grant | [LICENSE](third_party/licenses/golang.org_x_sync_v0.20.0_LICENSE.txt), [PATENTS](third_party/licenses/golang.org_x_sync_v0.20.0_PATENTS.txt) |
| `golang.org/x/sys` | `v0.44.0` | BSD-3-Clause; additional patent grant | [LICENSE](third_party/licenses/golang.org_x_sys_v0.44.0_LICENSE.txt), [PATENTS](third_party/licenses/golang.org_x_sys_v0.44.0_PATENTS.txt) |
| `golang.org/x/time` | `v0.15.0` | BSD-3-Clause; additional patent grant | [LICENSE](third_party/licenses/golang.org_x_time_v0.15.0_LICENSE.txt), [PATENTS](third_party/licenses/golang.org_x_time_v0.15.0_PATENTS.txt) |

### Selected module checksums

| Module and version | Module archive checksum from go.sum |
| --- | --- |
| `github.com/Microsoft/go-winio@v0.6.2` | `h1:F2VQgta7ecxGYO8k3ZZz3RS8fVIXVxONVUPlNERoyfY=` |
| `github.com/google/jsonschema-go@v0.4.3` | `h1:/DBOLZTfDow7pe2GmaJNhltueGTtDKICi8V8p+DQPd0=` |
| `github.com/modelcontextprotocol/go-sdk@v1.9.1` | `h1:rNIV7/c0NLIZpknHmxmdQsl8APoJOUpH/L+vf0NChvI=` |
| `github.com/segmentio/asm@v1.1.3` | `h1:WM03sfUOENvvKexOLp+pCqgb/WDjsi7EK8gIsICtzhc=` |
| `github.com/segmentio/encoding@v0.5.4` | `h1:OW1VRern8Nw6ITAtwSZ7Idrl3MXCFwXHPgqESYfvNt0=` |
| `github.com/yosida95/uritemplate/v3@v3.0.2` | `h1:Ed3Oyj9yrmi9087+NczuL5BwkIc4wvTb5zIM+UJPGz4=` |
| `golang.org/x/oauth2@v0.35.0` | `h1:Mv2mzuHuZuY2+bkyWXIHMfhNdJAdwW3FuWeCPYN5GVQ=` |
| `golang.org/x/sync@v0.20.0` | `h1:e0PTpb7pjO8GAtTs2dQ6jYa5BWYlMuX047Dco/pItO4=` |
| `golang.org/x/sys@v0.44.0` | `h1:ildZl3J4uzeKP07r2F++Op7E9B29JRUy+a27EibtBTQ=` |
| `golang.org/x/time@v0.15.0` | `h1:bbrp8t3bGUeFOx08pvsMYRTCVSMk89u4tKbNOZbp88U=` |

### MCP SDK licensing transition

The SDK v1.9.1 upstream `LICENSE` describes a transition from MIT to Apache-2.0. New code and specification contributions and contributions with relicensing consent are under Apache-2.0; contributions originally under MIT without explicit relicensing consent remain under MIT. It also states that non-specification documentation contributions are under CC-BY-4.0 and links to the Creative Commons legal code. The complete upstream file, including its transition explanation, Apache-2.0 text, MIT text and CC-BY-4.0 statement, is preserved unchanged. This inventory does not treat the release as wholly Apache-2.0 or assume the change retroactively relicensed MIT contributions. The later approved local patch copies the complete cached upstream module, including its documentation/attribution,229files/2,759,288bytes before patching; the original LICENSE is also present in that directory. Existing notice texts remain byte-identical. Changes are identified separately, with NearMitra attribution; source/patch hashes and retained original files are inventoried in the P7 evidence. No release/legal clearance is implied.

### Segmentio embedded attribution

`github.com/segmentio/encoding@v0.5.4/json/codec.go` includes this upstream attribution above its duration formatting implementation:

```text
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
```

The module-level MIT license is retained. The Go BSD-3-Clause license is also preserved below. The source additionally credits algorithms at [Bit Twiddling Hacks](https://graphics.stanford.edu/~seander/bithacks.html#HasLessInWord) and [Optimizing date algorithms](https://blog.reverberate.org/2020/05/12/optimizing-date-algorithms.html) in `iso8601/parse.go`. The nested `json/fuzz/LICENSE` belongs to `json/fuzz`, which is absent from the inspected production closure; fuzz and test packages are not part of this inventory.

## Go runtime and standard library

The approved inspection toolchain reports `go1.26.12`, `GOOS=windows`, `GOARCH=amd64`, and `CGO_ENABLED=0`. Go runtime and standard-library code is incorporated when these application binaries are built, so the Go BSD-3-Clause license and additional patent grant are retained for that code. The local source distribution is `build/p7-tools/go1.26.12/go` relative to the repository root. This entry does not represent distribution of the Go compiler, command-line tools, or development-only libraries.

The production standard-library closure also includes Go-distribution-vendored `golang.org/x/crypto`, `golang.org/x/net`, `golang.org/x/sys`, and `golang.org/x/text` packages. Their `LICENSE` and `PATENTS` files are copied from that exact Go source distribution. These are distinct from the independently versioned application module `golang.org/x/sys@v0.44.0`. Go test data and source packages outside the production closure are excluded. If the eventual release is built with another Go version, update these Go-source copies and checksums to match it.

## Preserved source files and SHA-256

Every link in the first column resolves to a plain-text file under `third_party/licenses`. The origin identifies the exact module-relative or Go-distribution-relative source file; the upstream links point to that selected version. No separate upstream `NOTICE` or `COPYING` file was found in the 10 selected module trees. Applicable `PATENTS` files are retained as well.

| Preserved file | Original location and source link | SHA-256 |
| --- | --- | --- |
| [github.com_Microsoft_go-winio_v0.6.2_LICENSE.txt](third_party/licenses/github.com_Microsoft_go-winio_v0.6.2_LICENSE.txt) | [github.com/Microsoft/go-winio@v0.6.2/LICENSE](https://github.com/Microsoft/go-winio/blob/v0.6.2/LICENSE) | `cf248820bf1178370bb4f1670a59f8748d46bc96d0f64080cd631511c6046409` |
| [github.com_google_jsonschema-go_v0.4.3_LICENSE.txt](third_party/licenses/github.com_google_jsonschema-go_v0.4.3_LICENSE.txt) | [github.com/google/jsonschema-go@v0.4.3/LICENSE](https://github.com/google/jsonschema-go/blob/v0.4.3/LICENSE) | `2d56c53449691d85d9aea245eb8dac12713e9075d70d5557b82ae1e94805b357` |
| [github.com_modelcontextprotocol_go-sdk_v1.9.1_LICENSE.txt](third_party/licenses/github.com_modelcontextprotocol_go-sdk_v1.9.1_LICENSE.txt) | [github.com/modelcontextprotocol/go-sdk@v1.9.1/LICENSE](https://github.com/modelcontextprotocol/go-sdk/blob/v1.9.1/LICENSE) | `af679003d933f045393a6a029f43da113f9ae364eac651d9ae268392985580f5` |
| [github.com_segmentio_asm_v1.1.3_LICENSE.txt](third_party/licenses/github.com_segmentio_asm_v1.1.3_LICENSE.txt) | [github.com/segmentio/asm@v1.1.3/LICENSE](https://github.com/segmentio/asm/blob/v1.1.3/LICENSE) | `e2a78de21d6d8ded2dff0f3189cd32e011630d785da127ebfbc8949012c0947b` |
| [github.com_segmentio_encoding_v0.5.4_LICENSE.txt](third_party/licenses/github.com_segmentio_encoding_v0.5.4_LICENSE.txt) | [github.com/segmentio/encoding@v0.5.4/LICENSE](https://github.com/segmentio/encoding/blob/v0.5.4/LICENSE) | `d6d71a1f7dc6539e371120cc7af6e3257e55ca79634d473211f217b8965b0f16` |
| [github.com_yosida95_uritemplate_v3_v3.0.2_LICENSE.txt](third_party/licenses/github.com_yosida95_uritemplate_v3_v3.0.2_LICENSE.txt) | [github.com/yosida95/uritemplate/v3@v3.0.2/LICENSE](https://github.com/yosida95/uritemplate/blob/v3.0.2/LICENSE) | `0761aadfb1921103752869ee942d4a71bdd54494697684d4b13dc17ad9781191` |
| [golang.org_x_oauth2_v0.35.0_LICENSE.txt](third_party/licenses/golang.org_x_oauth2_v0.35.0_LICENSE.txt) | [golang.org/x/oauth2@v0.35.0/LICENSE](https://github.com/golang/oauth2/blob/v0.35.0/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [golang.org_x_sync_v0.20.0_LICENSE.txt](third_party/licenses/golang.org_x_sync_v0.20.0_LICENSE.txt) | [golang.org/x/sync@v0.20.0/LICENSE](https://github.com/golang/sync/blob/v0.20.0/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [golang.org_x_sync_v0.20.0_PATENTS.txt](third_party/licenses/golang.org_x_sync_v0.20.0_PATENTS.txt) | [golang.org/x/sync@v0.20.0/PATENTS](https://github.com/golang/sync/blob/v0.20.0/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [golang.org_x_sys_v0.44.0_LICENSE.txt](third_party/licenses/golang.org_x_sys_v0.44.0_LICENSE.txt) | [golang.org/x/sys@v0.44.0/LICENSE](https://github.com/golang/sys/blob/v0.44.0/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [golang.org_x_sys_v0.44.0_PATENTS.txt](third_party/licenses/golang.org_x_sys_v0.44.0_PATENTS.txt) | [golang.org/x/sys@v0.44.0/PATENTS](https://github.com/golang/sys/blob/v0.44.0/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [golang.org_x_time_v0.15.0_LICENSE.txt](third_party/licenses/golang.org_x_time_v0.15.0_LICENSE.txt) | [golang.org/x/time@v0.15.0/LICENSE](https://github.com/golang/time/blob/v0.15.0/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [golang.org_x_time_v0.15.0_PATENTS.txt](third_party/licenses/golang.org_x_time_v0.15.0_PATENTS.txt) | [golang.org/x/time@v0.15.0/PATENTS](https://github.com/golang/time/blob/v0.15.0/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [go_go1.26.12_LICENSE.txt](third_party/licenses/go_go1.26.12_LICENSE.txt) | [Go go1.26.12/LICENSE](https://go.googlesource.com/go/+/refs/tags/go1.26.12/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [go_go1.26.12_PATENTS.txt](third_party/licenses/go_go1.26.12_PATENTS.txt) | [Go go1.26.12/PATENTS](https://go.googlesource.com/go/+/refs/tags/go1.26.12/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [go_go1.26.12_vendor_golang.org_x_crypto_LICENSE.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_crypto_LICENSE.txt) | [Go go1.26.12/src/vendor/golang.org/x/crypto/LICENSE](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/crypto/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [go_go1.26.12_vendor_golang.org_x_crypto_PATENTS.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_crypto_PATENTS.txt) | [Go go1.26.12/src/vendor/golang.org/x/crypto/PATENTS](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/crypto/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [go_go1.26.12_vendor_golang.org_x_net_LICENSE.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_net_LICENSE.txt) | [Go go1.26.12/src/vendor/golang.org/x/net/LICENSE](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/net/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [go_go1.26.12_vendor_golang.org_x_net_PATENTS.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_net_PATENTS.txt) | [Go go1.26.12/src/vendor/golang.org/x/net/PATENTS](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/net/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [go_go1.26.12_vendor_golang.org_x_sys_LICENSE.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_sys_LICENSE.txt) | [Go go1.26.12/src/vendor/golang.org/x/sys/LICENSE](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/sys/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [go_go1.26.12_vendor_golang.org_x_sys_PATENTS.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_sys_PATENTS.txt) | [Go go1.26.12/src/vendor/golang.org/x/sys/PATENTS](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/sys/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |
| [go_go1.26.12_vendor_golang.org_x_text_LICENSE.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_text_LICENSE.txt) | [Go go1.26.12/src/vendor/golang.org/x/text/LICENSE](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/text/LICENSE) | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| [go_go1.26.12_vendor_golang.org_x_text_PATENTS.txt](third_party/licenses/go_go1.26.12_vendor_golang.org_x_text_PATENTS.txt) | [Go go1.26.12/src/vendor/golang.org/x/text/PATENTS](https://go.googlesource.com/go/+/refs/tags/go1.26.12/src/vendor/golang.org/x/text/PATENTS) | `96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc` |

## Inventory method

Dependency selection used read-only package enumeration against the already populated local caches, with `GOENV=off`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`, and `GOTELEMETRY=off`. `GOROOT` was the isolated source distribution identified above, `GOPATH` was `C:\Users\user\go`, and `GOCACHE` was `C:\Users\user\AppData\Local\go-build`. No dependency download, provider activation, test execution, binary build, or packaging step was performed to prepare these notices.

```powershell
go list -mod=readonly -deps -json . ./cmd/nearmitra-mcp
```

Only packages with a non-main `Module` in that production enumeration were selected for the external-module inventory. Per-entry-point enumeration confirmed the same selected module set. The exact local upstream texts, rather than license labels from a dependency scanner or a later upstream branch, supplied the copies and descriptions. File hashes verify copy integrity; they do not assert release packaging or legal approval.
