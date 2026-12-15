package transfer

import (
	"bytes"
	"encoding/json"
	"log"
	"strings"
	"testing"

	"nearmitra-windows-app/protocols/models"
)

func TestOutboundDeliveryAuditExcludesPayloadAndKeepsSocketEvidence(t *testing.T) {
	var captured bytes.Buffer
	output, flags, prefix := log.Writer(), log.Flags(), log.Prefix()
	log.SetOutput(&captured)
	log.SetFlags(0)
	log.SetPrefix("")
	t.Cleanup(func() { log.SetOutput(output); log.SetFlags(flags); log.SetPrefix(prefix) })
	privateID := "PRIVATE-message-id\nforged-route" + strings.Repeat("x", 64*1024)
	for _, tc := range []struct {
		name, kind string
		ack        bool
		want       string
	}{
		{"legacy_chat", "chat", false, "written_unconfirmed"},
		{"legacy_file", "file", false, "written_unconfirmed"},
		{"confirmed_chat", "chat", true, "receiver_acknowledged"},
		{"confirmed_file", "file", true, "receiver_acknowledged"},
		{"unknown_operation", "PRIVATE-operation\nforged-route", true, "receiver_acknowledged"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			captured.Reset()
			data, _ := json.Marshal(models.WireHeader{Type: "delivery_ack", Status: "delivered", MsgID: privateID})
			conn := &receiveContextConn{input: bytes.NewReader(data)}
			header := models.WireHeader{Type: tc.kind, MsgID: privateID, RequireAck: tc.ack, ReplyToText: "PRIVATE-reply"}
			if err := awaitDelivery(conn, header); err != nil {
				t.Fatal("redaction changed successful delivery", err)
			}
			text := captured.String()
			if strings.Contains(text, "PRIVATE") || strings.Contains(text, "forged-route") || len(text) > 256 {
				t.Fatal("payload entered outgoing route audit")
			}
			operation := tc.kind
			if tc.name == "unknown_operation" {
				operation = "control"
			}
			want := "[NearbyRoute] transport=tcp operation=" + operation + " local=192.0.2.1:43889 remote=192.0.2.17:50000 result=" + tc.want + "\n"
			if text != want {
				t.Fatalf("lost finite outcome or actual socket evidence: %q", text)
			}
			if header.MsgID != privateID || header.ReplyToText != "PRIVATE-reply" || conn.output.Len() != 0 || (!tc.ack && conn.reads != 0) {
				t.Fatal("audit changed header/payload or legacy no-read behavior")
			}
		})
	}
}

func TestOutboundDeliveryAuditPreservesCorrelationAndErrorResults(t *testing.T) {
	var captured bytes.Buffer
	output := log.Writer()
	log.SetOutput(&captured)
	t.Cleanup(func() { log.SetOutput(output) })
	for _, tc := range []struct{ name, reply, want string }{
		{"wrong_id", `{"type":"delivery_ack","status":"delivered","msg_id":"other"}`, deliveryAckMismatchReason},
		{"receiver_error", `{"type":"delivery_ack","status":"failed","msg_id":"expected","error":"PRIVATE-provider-error"}`, "receiver could not save transfer: PRIVATE-provider-error"},
		{"invalid_json", `PRIVATE-invalid-json`, "receiver did not confirm delivery:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			captured.Reset()
			conn := &receiveContextConn{input: bytes.NewReader([]byte(tc.reply))}
			err := awaitDelivery(conn, models.WireHeader{Type: "file", MsgID: "expected", RequireAck: true})
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) || captured.Len() != 0 {
				t.Fatal("error/correlation behavior changed or failure logged as success")
			}
		})
	}
}
