package calling

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

var callAuditLogMu sync.Mutex

func captureOutboundCallAudit(t *testing.T) *bytes.Buffer {
	t.Helper()
	callAuditLogMu.Lock()
	writer, flags, prefix := log.Writer(), log.Flags(), log.Prefix()
	var captured bytes.Buffer
	log.SetOutput(&captured)
	log.SetFlags(0)
	log.SetPrefix("")
	t.Cleanup(func() {
		log.SetOutput(writer)
		log.SetFlags(flags)
		log.SetPrefix(prefix)
		callAuditLogMu.Unlock()
	})
	return &captured
}

type callAuditConn struct {
	input                          io.Reader
	output                         bytes.Buffer
	readErr, writeErr, deadlineErr error
	reads, readBytes, writes       int
	writeDeadlines, readDeadlines  []time.Time
	closed                         bool
}

func (c *callAuditConn) Read(body []byte) (int, error) {
	c.reads++
	if c.readErr != nil {
		return 0, c.readErr
	}
	if c.input == nil {
		return 0, io.EOF
	}
	n, err := c.input.Read(body)
	c.readBytes += n
	return n, err
}

func (c *callAuditConn) Write(body []byte) (int, error) {
	c.writes++
	if c.writeErr != nil {
		_, _ = c.output.Write(body[:3])
		return 3, c.writeErr
	}
	return c.output.Write(body)
}

func (c *callAuditConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 50000}
}
func (c *callAuditConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("192.0.2.17"), Port: 43889}
}
func (c *callAuditConn) SetDeadline(time.Time) error { return c.deadlineErr }
func (c *callAuditConn) SetWriteDeadline(at time.Time) error {
	c.writeDeadlines = append(c.writeDeadlines, at)
	return c.deadlineErr
}
func (c *callAuditConn) SetReadDeadline(at time.Time) error {
	c.readDeadlines = append(c.readDeadlines, at)
	return c.deadlineErr
}
func (c *callAuditConn) Close() error { c.closed = true; return nil }

func callAuditHeader() models.WireHeader {
	return models.WireHeader{
		Type: "call_invite", RequireAck: true, Sender: "PRIVATE-caller\nforged-call-audit",
		SenderID: "PRIVATE-caller-id", MsgID: "PRIVATE-call-id", CallType: "video", CallAction: "invite", IsVideo: true,
	}
}

func callAuditWire(t *testing.T, header models.WireHeader) []byte {
	t.Helper()
	body, err := json.Marshal(header)
	if err != nil {
		t.Fatal("cannot encode generated call fixture")
	}
	return append(body, '\n')
}

func TestCallOutboundAuditOmitsPayloadAndKeepsSocketEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, body, result string
		readErr            error
	}{
		{"ringing", `{"type":"call_ringing","status":"ringing","sender":"PRIVATE-ack-value"}`, "ringing_acknowledged", nil},
		{"unknown ringing status", `{"type":"call_ringing","status":"PRIVATE-status\nforged-call-audit"}`, "ringing_acknowledged", nil},
		{"missing ringing status", `{"type":"call_ringing"}`, "ringing_acknowledged", nil},
		{"different acknowledgement", `{"type":"PRIVATE-ack-type","status":"PRIVATE-status"}`, "written_unconfirmed", nil},
		{"invalid acknowledgement", `{"type":"call_ringing","status":PRIVATE-invalid}`, "written_unconfirmed", nil},
		{"legacy EOF", "", "written_unconfirmed", nil},
		{"private read error", "", "written_unconfirmed", errors.New("PRIVATE-read-error\nforged-call-audit")},
		{"bounded acknowledgement", strings.Repeat(" ", 4096) + `{"type":"call_ringing","status":"PRIVATE-unread"}`, "written_unconfirmed", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			captured := captureOutboundCallAudit(t)
			conn := &callAuditConn{input: strings.NewReader(tc.body), readErr: tc.readErr, deadlineErr: errors.New("PRIVATE-deadline-error")}
			header := callAuditHeader()
			before := time.Now()
			err := writeCallPacket(conn, "PRIVATE-target\nforged-call-audit"+strings.Repeat("x", 8192), header)
			after := time.Now()
			if err != nil || conn.writes != 1 || !bytes.Equal(conn.output.Bytes(), callAuditWire(t, header)) || conn.closed {
				t.Fatal("audit projection changed the packet, legacy result or caller-owned connection")
			}
			if len(conn.writeDeadlines) != 1 || len(conn.readDeadlines) != 1 || conn.writeDeadlines[0].Before(before.Add(4*time.Second)) || conn.writeDeadlines[0].After(after.Add(4*time.Second)) || conn.readDeadlines[0].Before(before.Add(2*time.Second)) || conn.readDeadlines[0].After(after.Add(2*time.Second)) || conn.readBytes > 4096 {
				t.Fatal("audit change altered deadlines or acknowledgement bounds")
			}
			want := "[CALL] operation=call_invite local=192.0.2.1:50000 remote=192.0.2.17:43889 result=" + tc.result + "\n"
			if captured.String() != want || strings.Contains(captured.String(), "PRIVATE") || strings.Contains(captured.String(), "forged-call-audit") {
				t.Fatal("call audit disclosed payload/error/claimed target or lost finite socket evidence")
			}
		})
	}
}

func TestCallOutboundAuditBusyWriteFailureAndNoAckContracts(t *testing.T) {
	t.Run("busy acknowledgement", func(t *testing.T) {
		captured := captureOutboundCallAudit(t)
		conn := &callAuditConn{input: strings.NewReader(`{"type":"call_ringing","status":"busy","name":"PRIVATE-ack"}`)}
		header := callAuditHeader()
		err := writeCallPacket(conn, "PRIVATE-target", header)
		if err == nil || err.Error() != "the Nearby phone is already in a call" || captured.Len() != 0 || conn.closed || !bytes.Equal(conn.output.Bytes(), callAuditWire(t, header)) || len(conn.readDeadlines) != 1 {
			t.Fatal("busy acknowledgement changed its existing error/no-success behavior")
		}
	})
	t.Run("partial write failure", func(t *testing.T) {
		captured := captureOutboundCallAudit(t)
		failure := errors.New("PRIVATE-write-error\nforged-call-audit")
		conn := &callAuditConn{writeErr: failure}
		header := callAuditHeader()
		if err := writeCallPacket(conn, "PRIVATE-target", header); err != failure || conn.writes != 1 || conn.reads != 0 || len(conn.readDeadlines) != 0 || len(conn.writeDeadlines) != 1 || captured.Len() != 0 || conn.closed || !bytes.Equal(conn.output.Bytes(), callAuditWire(t, header)[:3]) {
			t.Fatal("failed write was retried, read for acknowledgement, logged or replaced")
		}
	})
	for _, header := range []models.WireHeader{
		{Type: "call_invite", RequireAck: false, Sender: "PRIVATE-caller"},
		{Type: "call_ended", RequireAck: true, Sender: "PRIVATE-caller"},
	} {
		t.Run(header.Type+" no acknowledgement", func(t *testing.T) {
			captured := captureOutboundCallAudit(t)
			conn := &callAuditConn{readErr: errors.New("PRIVATE-unexpected-read")}
			if err := writeCallPacket(conn, "PRIVATE-target", header); err != nil || conn.reads != 0 || len(conn.readDeadlines) != 0 || captured.Len() != 0 || !bytes.Equal(conn.output.Bytes(), callAuditWire(t, header)) || conn.closed {
				t.Fatal("non-ACK packet gained a read, diagnostic or payload change")
			}
		})
	}
}
