package transfer

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

const deliveryAckMismatchReason = "receiver returned a delivery acknowledgement for a different transfer"

// Bound the production reader's requested deadline without opening a socket.
type deliveryAckBoundConn struct{ net.Conn }

func (c deliveryAckBoundConn) SetReadDeadline(deadline time.Time) error {
	limit := time.Now().Add(time.Second)
	if deadline.IsZero() || deadline.After(limit) {
		deadline = limit
	}
	return c.Conn.SetReadDeadline(deadline)
}

func deliveryAckReply(t *testing.T, header models.WireHeader, reply string) error {
	t.Helper()
	client, server := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		_, _ = io.WriteString(server, reply)
	}()
	t.Cleanup(func() {
		_ = client.Close()
		_ = server.Close()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Error("in-memory delivery acknowledgement writer did not stop")
		}
	})
	return awaitDelivery(deliveryAckBoundConn{client}, header)
}

func TestDeliveryAcknowledgementCorrelatesNonemptyTransferID(t *testing.T) {
	for _, test := range []struct {
		name, reply string
		mismatch    bool
	}{
		{"matching_id", `{"type":"delivery_ack","status":"delivered","msg_id":"fixture-transfer"}` + "\n", false},
		{"wrong_id", `{"type":"delivery_ack","status":"delivered","msg_id":"PRIVATE_OTHER_TRANSFER","error":"PRIVATE_ACK_BODY"}` + "\n", true},
		{"missing_id", `{"type":"delivery_ack","status":"delivered","error":"PRIVATE_ACK_BODY"}` + "\n", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := deliveryAckReply(t, models.WireHeader{Type: "chat", RequireAck: true, MsgID: "fixture-transfer"}, test.reply)
			if !test.mismatch {
				if err != nil {
					t.Fatal("matching receiver acknowledgement was rejected", err)
				}
				return
			}
			if err == nil {
				t.Fatal("delivered acknowledgement without the expected transfer ID was accepted")
			}
			if err.Error() != deliveryAckMismatchReason || strings.Contains(err.Error(), "PRIVATE_") || strings.Contains(err.Error(), "fixture-transfer") {
				t.Fatal("correlation error changed its fixed category or disclosed untrusted identifiers/body")
			}
		})
	}
}

func TestDeliveryAcknowledgementEmptySentIDPreservesLegacyReplies(t *testing.T) {
	for _, test := range []struct{ name, reply string }{
		{"missing_reply_id", `{"type":"delivery_ack","status":"delivered"}`},
		{"null_reply_id", `{"type":"delivery_ack","status":"delivered","msg_id":null}`},
		{"arbitrary_reply_id", `{"type":"delivery_ack","status":"delivered","msg_id":"legacy-receiver-id"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := deliveryAckReply(t, models.WireHeader{Type: "file", RequireAck: true}, test.reply+"\n"); err != nil {
				t.Fatal("empty outgoing ID acquired an incompatible legacy correlation rule", err)
			}
		})
	}
}

type deliveryAckReadTrap struct {
	net.Conn
	reads, deadlines int
}

func (c *deliveryAckReadTrap) Read([]byte) (int, error) {
	c.reads++
	return 0, errors.New("unexpected acknowledgement read")
}

func (c *deliveryAckReadTrap) SetReadDeadline(time.Time) error {
	c.deadlines++
	return nil
}

func TestDeliveryAcknowledgementDisabledDoesNotRead(t *testing.T) {
	for _, kind := range []string{"chat", "file", "reaction"} {
		t.Run(kind, func(t *testing.T) {
			client, server := net.Pipe()
			defer client.Close()
			defer server.Close()
			connection := &deliveryAckReadTrap{Conn: client}
			if err := awaitDelivery(connection, models.WireHeader{Type: kind, MsgID: "fixture-transfer"}); err != nil || connection.reads != 0 || connection.deadlines != 0 {
				t.Fatal("legacy non-ACK operation tried to read or set an ACK deadline", err, connection.reads, connection.deadlines)
			}
		})
	}
}

func TestDeliveryAcknowledgementRejectsInvalidRepliesBeforeCorrelation(t *testing.T) {
	for _, test := range []struct {
		name, reply, exact, prefix string
	}{
		{"wrong_type", `{"type":"other","status":"delivered","msg_id":"wrong-id","error":"fixture-type-error"}` + "\n", "receiver could not save transfer: fixture-type-error", ""},
		{"failed_status", `{"type":"delivery_ack","status":"failed","msg_id":"wrong-id","error":"fixture-save-error"}` + "\n", "receiver could not save transfer: fixture-save-error", ""},
		{"missing_status", `{"type":"delivery_ack","msg_id":"fixture-transfer"}` + "\n", "receiver could not save transfer: ", ""},
		{"malformed_JSON", "{not-json}\n", "", "receiver did not confirm delivery: "},
		{"disconnected", "", "", "receiver did not confirm delivery: "},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := deliveryAckReply(t, models.WireHeader{Type: "chat", RequireAck: true, MsgID: "fixture-transfer"}, test.reply)
			if err == nil {
				t.Fatal("invalid or absent delivery acknowledgement was accepted")
			}
			if test.exact != "" && err.Error() != test.exact || test.prefix != "" && !strings.HasPrefix(err.Error(), test.prefix) || err.Error() == deliveryAckMismatchReason {
				t.Fatal("legacy decode/type/status error lost precedence over ID correlation", err)
			}
		})
	}
}
