package transfer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

type receiveContextAddr string

func (a receiveContextAddr) Network() string { return "tcp" }
func (a receiveContextAddr) String() string  { return string(a) }

// In-memory connection exercises the actual dispatcher without a listener,
// remote peer, physical device or asynchronous timing assumption.
type receiveContextConn struct {
	input  *bytes.Reader
	output bytes.Buffer
	reads  int
	closed bool
}

func (c *receiveContextConn) Read(data []byte) (int, error) {
	c.reads++
	return c.input.Read(data)
}
func (c *receiveContextConn) Write(data []byte) (int, error) { return c.output.Write(data) }
func (c *receiveContextConn) Close() error                   { c.closed = true; return nil }
func (*receiveContextConn) LocalAddr() net.Addr              { return receiveContextAddr("192.0.2.1:43889") }
func (*receiveContextConn) RemoteAddr() net.Addr             { return receiveContextAddr("192.0.2.17:50000") }
func (*receiveContextConn) SetDeadline(time.Time) error      { return nil }
func (*receiveContextConn) SetReadDeadline(time.Time) error  { return nil }
func (*receiveContextConn) SetWriteDeadline(time.Time) error { return nil }

func TestReceiveRunContextPreCancelledDoesNotDispatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	conn := &receiveContextConn{input: bytes.NewReader([]byte("must not be read"))}
	ts := &TransferServer{callbacks: TransferCallbacks{
		OnIncomingMessage: func(models.ChatMessage) error { t.Fatal("cancelled run dispatched history"); return nil },
		OnTransferProgress: func(models.TransferProgress) {
			t.Fatal("cancelled run started a transfer")
		},
	}}
	ts.handleConnectionContext(ctx, conn)
	if conn.reads != 0 || conn.output.Len() != 0 || !conn.closed {
		t.Fatal("pre-cancelled connection was read, acknowledged or retained")
	}
}

func TestReceiveRunContextCancellationPreventsFalseDelivery(t *testing.T) {
	if os.Getenv("NEARMITRA_RECEIVE_CONTEXT_CHILD") != "transfer" {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestReceiveRunContextCancellationPreventsFalseDelivery$", "-test.v")
		cmd.Env = append(os.Environ(), "NEARMITRA_RECEIVE_CONTEXT_CHILD=transfer")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated receive fixture failed: %v\n%s", err, output)
		}
		return
	}
	// The process-local config singleton must outlive every subcase. Older
	// package tests may already own a now-removed temporary profile; isolate
	// this fixture rather than mutating or silently ignoring that owner's error.
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	for _, folder := range []bool{false, true} {
		for _, phase := range []string{"initial progress", "payload", "history callback"} {
			name := "file/" + phase
			if folder {
				name = "folder/" + phase
			}
			t.Run(name, func(t *testing.T) {
				dir := t.TempDir()
				if err := config.Get().SetSaveDirectory(dir); err != nil {
					t.Fatal("cannot select temporary receive directory")
				}
				payload := []byte("synthetic file payload")
				if folder {
					payload = archive(t, "inside.txt", "synthetic folder payload")
				}
				header := models.WireHeader{Type: "file", Name: "fixture", MsgID: "cancel-fixture", SenderID: "cancel-phone", Sender: "Fixture", RequireAck: true, Size: int64(len(payload)), Folder: folder}
				encoded, err := json.Marshal(header)
				if err != nil {
					t.Fatal(err)
				}
				wire := append(append(encoded, '\n'), payload...)
				conn := &receiveContextConn{input: bytes.NewReader(wire)}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var progress []models.TransferProgress
				saved := 0
				var savedPath string
				ts := &TransferServer{callbacks: TransferCallbacks{
					OnTransferProgress: func(p models.TransferProgress) {
						progress = append(progress, p)
						if phase == "initial progress" || phase == "payload" && p.BytesSent == header.Size {
							cancel()
						}
					},
					OnIncomingMessage: func(msg models.ChatMessage) error {
						saved++
						savedPath = msg.FilePath
						if phase != "history callback" {
							t.Error("detected cancellation reached history")
						}
						cancel()
						return nil
					},
				}}
				ts.handleConnectionContext(ctx, conn)
				if !errors.Is(ctx.Err(), context.Canceled) || conn.output.Len() != 0 || !conn.closed {
					t.Fatal("cancelled run sent an ACK or retained its connection")
				}
				if len(progress) < 2 {
					t.Fatal("cancelled transfer did not finish its progress lifecycle")
				}
				for _, p := range progress {
					if p.Complete || p.ID != header.MsgID || p.PeerID != header.SenderID {
						t.Fatal("cancelled transfer fabricated completion or lost its identity")
					}
				}
				last := progress[len(progress)-1]
				if last.Active || last.Error == "" {
					t.Fatal("cancellation was not represented as an inactive failed lifecycle")
				}
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				if phase == "history callback" {
					// Cancellation cannot undo already-published bytes or a callback
					// that has started. It must still suppress completion and ACK.
					if saved != 1 || len(entries) != 1 || savedPath == "" {
						t.Fatal("post-publication cancellation removed a committed observation")
					}
					if folder {
						savedPath = filepath.Join(savedPath, "inside.txt")
					}
					if _, err := os.Stat(savedPath); err != nil {
						t.Fatal("already-committed bytes disappeared")
					}
				} else if saved != 0 || len(entries) != 0 {
					t.Fatal("cancelled receive published files or called history")
				}
			})
		}
	}
}
