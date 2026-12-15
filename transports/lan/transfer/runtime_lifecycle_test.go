package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func lifecycleTransfer(t *testing.T) *TransferServer {
	t.Helper()
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	ts := &TransferServer{limits: transferLimits{stopWait: 30 * time.Millisecond}, runtimePorts: &transferPorts{listen: func(context.Context) (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") }, observe: func() func(models.WireHeader, string) { return func(models.WireHeader, string) {} }}}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := ts.Shutdown(ctx); err != nil {
			t.Error("fixture cleanup", err)
		}
	})
	return ts
}
func waitTransferLife(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("owned fixture did not finish")
	}
}
func startTransferLife(t *testing.T, ts *TransferServer) *Runtime {
	t.Helper()
	h, err := ts.StartOwnedContext(context.Background())
	if err != nil || h == nil {
		t.Fatal("owned startup", err)
	}
	return h
}
func stopTransferPending(t *testing.T, h *Runtime) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if !errors.Is(h.Shutdown(ctx), context.DeadlineExceeded) {
		t.Fatal("pending work was falsely reported drained")
	}
}

func TestTransferRuntimeCancelledStartAndExactOwner(t *testing.T) {
	ts := lifecycleTransfer(t)
	var binds atomic.Int32
	ts.runtimePorts.listen = func(context.Context) (net.Listener, error) { binds.Add(1); return net.Listen("tcp", "127.0.0.1:0") }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if h, err := ts.StartOwnedContext(ctx); h != nil || !errors.Is(err, context.Canceled) || binds.Load() != 0 {
		t.Fatal("cancelled start bound or adopted owner")
	}
	old := startTransferLife(t, ts)
	if h, err := ts.StartOwnedContext(context.Background()); h != nil || err != ErrRuntimeBusy || binds.Load() != 1 {
		t.Fatal("busy startup replaced owner")
	}
	if err := old.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	current := startTransferLife(t, ts)
	if err := old.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-current.run.ctx.Done():
		t.Fatal("old handle stopped new run")
	default:
	}
}

func TestTransferRuntimeBlockedAndPartialBindStayOwned(t *testing.T) {
	ts := lifecycleTransfer(t)
	entered, release := make(chan struct{}), make(chan struct{})
	bound := make(chan net.Listener, 1)
	ts.runtimePorts.listen = func(context.Context) (net.Listener, error) {
		close(entered)
		<-release
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		bound <- l
		return l, errors.New("synthetic partial bind")
	}
	result := make(chan *Runtime, 1)
	go func() { h, _ := ts.StartOwnedContext(context.Background()); result <- h }()
	waitTransferLife(t, entered)
	ts.mu.RLock()
	h := &Runtime{run: ts.run}
	ts.mu.RUnlock()
	stopTransferPending(t, h)
	if _, err := ts.StartOwnedContext(context.Background()); err != ErrRuntimeBusy {
		t.Fatal("blocked bind owner lost")
	}
	close(release)
	got := <-result
	if got == nil || got.run != h.run {
		t.Fatal("partial startup lost handle")
	}
	if err := h.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	l := <-bound
	if _, err := l.Accept(); !errors.Is(err, net.ErrClosed) {
		t.Fatal("partial listener remained open", err)
	}
}

func TestTransferRuntimeDynamicCallbacksAndNoSuccessAfterCancellation(t *testing.T) {
	ts := lifecycleTransfer(t)
	h := startTransferLife(t, ts)
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	ts.SetCallbacks(TransferCallbacks{OnIncomingMessage: func(models.ChatMessage) error { close(entered); <-release; return nil }})
	client, err := net.Dial("tcp", h.run.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(time.Second))
	_ = json.NewEncoder(client).Encode(models.WireHeader{Type: "chat", SenderID: "fixture", Message: "synthetic", RequireAck: true, MsgID: "fixture-message"})
	waitTransferLife(t, entered)
	stopTransferPending(t, h)
	if _, err := ts.StartOwnedContext(context.Background()); err != ErrRuntimeBusy {
		t.Fatal("callback owner replaced")
	}
	once.Do(func() { close(release) })
	if err := h.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(client)
	if len(data) != 0 {
		t.Fatal("cancelled callback sent a success acknowledgment")
	}
}

func TestTransferChatCallbackCancellationSuppressesACKOnStillOpenPipe(t *testing.T) {
	ts := lifecycleTransfer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ts.SetCallbacks(TransferCallbacks{OnIncomingMessage: func(models.ChatMessage) error { cancel(); return nil }})
	client, server := net.Pipe()
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(time.Second))
	done := make(chan struct{})
	go func() {
		ts.handleConnectionObserved(ctx, server, func(models.WireHeader, string) {}, transferPorts{})
		close(done)
	}()
	_ = json.NewEncoder(client).Encode(models.WireHeader{Type: "chat", SenderID: "fixture", Message: "synthetic", RequireAck: true, MsgID: "fixture"})
	data, _ := io.ReadAll(client)
	waitTransferLife(t, done)
	if len(data) != 0 {
		t.Fatal("callback-cancelled still-open socket sent delivered ACK")
	}
}

func TestTransferRuntimeParentCancelAndThousandLifecycles(t *testing.T) {
	ts := lifecycleTransfer(t)
	for i := 0; i < 1000; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		h, err := ts.StartOwnedContext(ctx)
		if err != nil {
			t.Fatal(i, err)
		}
		cancel()
		if err := h.Shutdown(context.Background()); err != nil {
			t.Fatal(i, err)
		}
		waitTransferLife(t, h.run.cancelDone)
		waitTransferLife(t, h.run.acceptDone)
		if len(ts.connections) != 0 {
			t.Fatal("completed run retained handlers")
		}
	}
}

func TestTransferAIChildrenNormalReturnAndCancellation(t *testing.T) {
	for _, cancelProvider := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "cancelled"}[cancelProvider], func(t *testing.T) {
			ts := lifecycleTransfer(t)
			cfg := config.Get().GetConfig().AIConfig
			before := cfg
			defer config.Get().SetAIConfig(before)
			cfg.Enabled = true
			cfg.ShareAI = true
			cfg.AllowedPeers = []string{"fixture"}
			cfg.RevokedPeers = nil
			config.Get().SetAIConfig(cfg)
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			t.Cleanup(func() { once.Do(func() { close(release) }) })
			ts.runtimePorts.loadingInterval = time.Hour
			ts.runtimePorts.stream = func(ctx context.Context, _ string, emit func(string) error) error {
				close(entered)
				if cancelProvider {
					<-release
					return ctx.Err()
				}
				return emit("fixture reply")
			}
			h := startTransferLife(t, ts)
			client, err := net.Dial("tcp", h.run.listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			_ = client.SetDeadline(time.Now().Add(2 * time.Second))
			_ = json.NewEncoder(client).Encode(models.WireHeader{Type: "ai_request", SenderID: "fixture", Prompt: "fixture prompt"})
			waitTransferLife(t, entered)
			if cancelProvider {
				stopTransferPending(t, h)
				once.Do(func() { close(release) })
				if err := h.Shutdown(context.Background()); err != nil {
					t.Fatal(err)
				}
			} else {
				var response map[string]interface{}
				decoder := json.NewDecoder(client)
				for {
					if err := decoder.Decode(&response); err != nil {
						t.Fatal(err)
					}
					if response["done"] == true {
						break
					}
				}
				if _, err := client.Read(make([]byte, 1)); err != io.EOF {
					t.Fatal("AI monitor kept normal connection open", err)
				}
				if err := h.Shutdown(context.Background()); err != nil {
					t.Fatal(err)
				}
			}
			if len(ts.connections) != 0 {
				t.Fatal("AI children retained handler capacity")
			}
		})
	}
}

type transferLifeAccept struct {
	conn net.Conn
	err  error
}
type transferLifeListener struct {
	items  chan transferLifeAccept
	closed chan struct{}
	once   sync.Once
}

func (l *transferLifeListener) Accept() (net.Conn, error) {
	select {
	case item := <-l.items:
		return item.conn, item.err
	case <-l.closed:
		return nil, net.ErrClosed
	}
}
func (l *transferLifeListener) Close() error   { l.once.Do(func() { close(l.closed) }); return nil }
func (l *transferLifeListener) Addr() net.Addr { return &net.TCPAddr{} }

type transferLifePartialConn struct {
	net.Conn
	entered chan struct{}
	release <-chan struct{}
}

func (c *transferLifePartialConn) Close() error { close(c.entered); <-c.release; return nil }

func TestTransferPermanentPartialAcceptStopsOtherIngressBeforeSlowClose(t *testing.T) {
	ts := lifecycleTransfer(t)
	listener := &transferLifeListener{items: make(chan transferLifeAccept, 2), closed: make(chan struct{})}
	ts.runtimePorts.listen = func(context.Context) (net.Listener, error) { return listener, nil }
	release := make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	h := startTransferLife(t, ts)
	client, server := net.Pipe()
	defer client.Close()
	listener.items <- transferLifeAccept{conn: server}
	waitTransferIngress(t, func() bool { return transferIngressConnections(ts) == 1 }, "initial synthetic connection not admitted")
	partial := &transferLifePartialConn{entered: make(chan struct{}), release: release}
	listener.items <- transferLifeAccept{conn: partial, err: io.ErrUnexpectedEOF}
	waitTransferLife(t, partial.entered)
	waitTransferLife(t, h.run.ctx.Done())
	_ = client.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if _, err := client.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal("partial Accept close blocked other ingress shutdown", err)
	}
	stopTransferPending(t, h)
	once.Do(func() { close(release) })
	if err := h.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
