# M22c — Delivery ACK correlation

2026-12-06. **PASS source/functional acceptance**. P2/R20 still partially open. No Android edit, new wire field, dependencies, app build, physical peer, staging or commit.

`transfer.awaitDelivery` now accepts a delivered ACK for a sent nonempty MsgID only if reply.MsgID matches exactly. The guard follows existing type/status validation and precedes success logging. Missing/mismatched IDs return one fixed reason: `receiver returned a delivery acknowledgement for a different transfer`. The error includes neither sent/received IDs nor raw provider body. Existing type/status/save-error reporting stays unchanged and is not newly claimed redacted.

RequireAck=false retains its no-read branch. Empty sent-ID legacy requests retain old acceptance, explicitly uncorrelated. The60s deadline and every sender/receiver/header/advertisement stay unchanged. This is message/transfer correlation, not authenticated receiver identity, exactly-once delivery, retry safety or issuer-scoped history deduplication.

Compatibility inspection: awaitDelivery's three callers are SendFile, SendFolder (type=file+folder flag) and sendJSONHeaderOnly. configureDelivery opts chat/file into ACK only when the cached target advertises support. Browser chat/forward/file paths generate and send MsgID metadata; legacy native file/folder calls may omit it, hence the conditional. Current Windows writeDeliveryAck echoes header.MsgID (server.go338); current Android source echoes chat msgId (nearby_service.dart1495–1497) and file/folder h['msg_id'] (1615–1617), and its outgoing _deliveryAcknowledged already correlates nonnull IDs (2287–2289). No unknown deployed companion behavior is certified by source/fixture checks.

Owned paths: only the five-line validation/comment hunk in `internal/transfer/client.go` and new `delivery_ack_test.go`; this report/continuity DEV-025. Other cumulative client.go modifications belong to preserved P0 context/ingress work and must not be reverted.

| Check | Evidence |
| --- | --- |
| Desired regression before source patch | **Expected FAIL**, exit1/package1.351s: wrong_id and missing_id delivered ACKs were accepted. Other12subcases passed |
| Focused after patch + mobile/storage/metadata/bypass fixtures | **PASS1.684s**, actual awaitDelivery over bounded in-memory net.Pipe; no real socket/peer |
| New cases | 4 test functions/14subcases: match/wrong/missing; empty sent-ID missing/null/arbitrary compatibility; no-ACK0reads; legacy type/status/decode/disconnect precedence; fixed-error redaction |
| `go test -p 1 -count=1 ./...` | **PASS**, exit0 / **56.587s**, offline installed toolchain/isolated profile |
| Full Windows JavaScript | **327 PASS**,34 files,no failures/skips,**2.656s** |
| `go vet ./internal/transfer ./internal/resource ./internal/ai` | PASS; full native vet still6known warnings FAIL/race BLOCKEDCGO0, not waived |
| Existing HTTP/Workspace/IPC/four MCP schemas | PASS unchanged in full suite |
| Independent source/test review | PASS exact conditional/order, current packet compatibility, bounded/joined fixture cleanup and error privacy |
| Preservation/diff | Ten R01/maintainer hashes, dependencies/index and MCP golden unchanged; git diff --check/new-file whitespace PASS |
| Flutter | Latest unchanged136 PASS21.586s at M21r, no Dart modifications |
| Full application/deployed companion/two-machine LAN/Direct P2P/physical | NOT RUN |

Focused command: `go test -count=1 ./internal/transfer -run '^TestDeliveryAcknowledgement|^TestMobile|^TestFailedStorageAck|^TestLegacyRecipient|^TestMessageMetadata'`. Full Go/JS commands follow earlier gates. Existing MCP smoke compiles only a temporary protocol test executable and enumerates Windows audio metadata, without capture. No model install/download.

Rollback only this ACK guard/comment and new test file. Preserve previous context/framing/recipient changes in client.go and all M22a/b/P1/P0 work. Before-c client SHA5D8D023D7A7D288DA050DFD4B1B7234D14336CA9B82637F96F8B3CE941CBDA55; after-c1883A59C54E45477042961FBA1197266A8C3B3A037D7D335CB593259B317E80C; test SHAA68F4CFB587557FD88FF9CD526D843C358B73621E60FB7C6E707E48CE0A7AF67. No durable data migration/rollback applied.

Next checkpoint is the remaining R20 issuer/conversation scope inventory across history writes, delivery/reaction updates and alias lookup, plus the separately pending P2 authenticated Nearby negotiation/migration design. Inspect all actual consumers before touching saved history or introducing identity semantics. Continue only fixture-backed compatible work; no new trust from claims/routes and no real-user migration implied.
