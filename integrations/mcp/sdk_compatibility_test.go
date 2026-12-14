package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Exercise the public transport used by StdioTransport, without a subprocess,
// network listener, desktop IPC namespace or production capability provider.
type sdkFragmentReader struct {
	reader *strings.Reader
	chunk  int
	read   atomic.Int64
	closed atomic.Int32
}

func (r *sdkFragmentReader) Read(p []byte) (int, error) {
	if r.closed.Load() != 0 {
		return 0, io.ErrClosedPipe
	}
	if r.chunk > 0 && len(p) > r.chunk {
		p = p[:r.chunk]
	}
	n, err := r.reader.Read(p)
	r.read.Add(int64(n))
	return n, err
}
func (r *sdkFragmentReader) Close() error { r.closed.Add(1); return nil }

type sdkDiscardWriter struct{ closed atomic.Int32 }

func (*sdkDiscardWriter) Write(p []byte) (int, error) { return len(p), nil }
func (w *sdkDiscardWriter) Close() error              { w.closed.Add(1); return nil }

func sdkInputConnection(t *testing.T, input string, chunk, limit int) (mcp.Connection, *sdkFragmentReader) {
	t.Helper()
	r := &sdkFragmentReader{reader: strings.NewReader(input), chunk: chunk}
	w := &sdkDiscardWriter{}
	c, err := (&mcp.IOTransport{Reader: r, Writer: w, MaxLineLength: limit}).Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
		if err := c.Close(); err != nil {
			t.Error(err)
		}
		if r.closed.Load() != 1 || w.closed.Load() != 1 {
			t.Errorf("underlying streams must close once: reader=%d writer=%d", r.closed.Load(), w.closed.Load())
		}
	})
	return c, r
}

func sdkPaddedFrame(size int) string {
	const prefix = `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"padding":"`
	const suffix = `"}}`
	return prefix + strings.Repeat("x", size-len(prefix)-len(suffix)) + suffix
}

func sdkReadPing(t *testing.T, c mcp.Connection) {
	t.Helper()
	sdkReadPingWithin(t, c, 5*time.Second)
}

func sdkReadPingWithin(t *testing.T, c mcp.Connection, budget time.Duration) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	msg, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	request, ok := msg.(*jsonrpc.Request)
	if !ok || request.Method != "ping" || !request.IsCall() {
		t.Fatalf("wrong decoded frame: %T", msg)
	}
}

func TestSDKCompatibilityDefaultFrameBoundary(t *testing.T) {
	if mcp.DefaultMaxLineLength != 16<<20 {
		t.Fatal("review the accepted 16MiB inbound framing contract before changing it")
	}
	// Large cases run sequentially and explicitly release decoder copies. The
	// other framing cases use a small public limit, avoiding repeated 16MiB data.
	// Race instrumentation exceeded the original 5s bound on these large cases.
	// This is only their test execution budget; the framing byte cap is unchanged.
	// These cap cases use natural Reader fills; the independent small cases below
	// retain forced 1/7/4096-byte fragmentation and both newline styles.
	const instrumentedFrameBudget = 30 * time.Second
	t.Run("exact default", func(t *testing.T) {
		c, reader := sdkInputConnection(t, sdkPaddedFrame(mcp.DefaultMaxLineLength), 0, 0)
		started := time.Now()
		defer func() {
			t.Logf("exact 16MiB frame: read %d bytes in %s; test budget %s", reader.read.Load(), time.Since(started), instrumentedFrameBudget)
		}()
		sdkReadPingWithin(t, c, instrumentedFrameBudget)
	})
	runtime.GC()
	t.Run("one byte over default", func(t *testing.T) {
		c, reader := sdkInputConnection(t, sdkPaddedFrame(mcp.DefaultMaxLineLength+1), 0, 0)
		ctx, cancel := context.WithTimeout(context.Background(), instrumentedFrameBudget)
		defer cancel()
		started := time.Now()
		defer func() {
			t.Logf("oversize frame: read %d bytes in %s; test budget %s", reader.read.Load(), time.Since(started), instrumentedFrameBudget)
		}()
		msg, err := c.Read(ctx)
		if err == nil || msg != nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			t.Fatalf("oversize frame must be rejected, got %T, %v", msg, err)
		}
		if reader.read.Load() > int64(mcp.DefaultMaxLineLength) {
			t.Fatalf("oversize frame read beyond budget: %d", reader.read.Load())
		}
	})
	runtime.GC()
}

func TestSDKCompatibilityFragmentationAndPerFrameBudget(t *testing.T) {
	for _, ending := range []string{"\n", "\r\n"} {
		for _, chunk := range []int{1, 7, 4096} {
			name := "LF"
			if ending == "\r\n" {
				name = "CRLF"
			}
			t.Run(name+"/chunk-"+strconv.Itoa(chunk), func(t *testing.T) {
				// Cumulative input exceeds the limit. Each complete frame plus
				// its separator fits, including decoder read-ahead on the next.
				const limit = 1024
				frame := sdkPaddedFrame(900)
				c, _ := sdkInputConnection(t, frame+ending+frame+ending, chunk, limit)
				sdkReadPing(t, c)
				sdkReadPing(t, c)
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				if _, err := c.Read(ctx); !errors.Is(err, io.EOF) {
					t.Fatalf("complete stream must end with EOF: %v", err)
				}
			})
		}
	}
}

func TestSDKCompatibilityFragmentedOversizeFrames(t *testing.T) {
	for _, ending := range []string{"\n", "\r\n"} {
		for _, chunk := range []int{1, 7, 4096} {
			name := "LF"
			if ending == "\r\n" {
				name = "CRLF"
			}
			t.Run(name+"/chunk-"+strconv.Itoa(chunk), func(t *testing.T) {
				const limit = 1024
				// The complete valid JSON value is one byte too long. Its
				// closing delimiter and newline must never bypass the cap.
				c, reader := sdkInputConnection(t, sdkPaddedFrame(limit+1)+ending, chunk, limit)
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				msg, err := c.Read(ctx)
				if msg != nil || err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("fragmented oversize frame must fail at the cap: %T, %v", msg, err)
				}
				if consumed := reader.read.Load(); consumed > limit {
					t.Fatalf("fragmented oversize frame read %d bytes beyond %d-byte budget", consumed, limit)
				}
			})
		}
	}
}

func TestSDKCompatibilityStrictPublicJSONRPCParser(t *testing.T) {
	for _, input := range []string{
		`{"JSONRPC":"2.0","id":2,"method":"tools/call","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"METHOD":"tools/call","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method\u0000":"tools/call","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call\u0000","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":`,
		"{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"tools/call\x00\"}",
	} {
		msg, err := jsonrpc.DecodeMessage([]byte(input))
		if request, ok := msg.(*jsonrpc.Request); err == nil && ok && request.Method == "tools/call" {
			t.Fatalf("noncanonical or malformed method became an executable call: %q", input)
		}
	}
}

type sdkBlockedReader struct {
	entered  chan struct{}
	closed   chan struct{}
	returned chan struct{}
	once     sync.Once
	closes   atomic.Int32
}

func (r *sdkBlockedReader) Read([]byte) (int, error) {
	r.once.Do(func() { close(r.entered) })
	<-r.closed
	close(r.returned)
	return 0, io.EOF
}
func (r *sdkBlockedReader) Close() error {
	if r.closes.Add(1) == 1 {
		close(r.closed)
	}
	return nil
}

func TestSDKCompatibilityReadCancellationCloseAndEOF(t *testing.T) {
	r := &sdkBlockedReader{entered: make(chan struct{}), closed: make(chan struct{}), returned: make(chan struct{})}
	w := &sdkDiscardWriter{}
	c, err := (&mcp.IOTransport{Reader: r, Writer: w}).Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := c.Read(ctx); done <- err }()
	select {
	case <-r.entered:
	case <-time.After(3 * time.Second):
		t.Fatal("underlying read did not start")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("pending read cancellation: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancelled read remained blocked")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-r.returned:
	case <-time.After(3 * time.Second):
		t.Fatal("Close did not release the underlying read")
	}
	if r.closes.Load() != 1 || w.closed.Load() != 1 {
		t.Fatal("Close was not idempotent")
	}
	for _, input := range []string{"", `{"jsonrpc":"2.0","id":1,"method":"ping"`} {
		connection, _ := sdkInputConnection(t, input, 1, 0)
		readCtx, stop := context.WithTimeout(context.Background(), time.Second)
		_, err := connection.Read(readCtx)
		stop()
		if input == "" && !errors.Is(err, io.EOF) {
			t.Fatalf("empty stream EOF: %v", err)
		}
		if input != "" && (err == nil || errors.Is(err, io.EOF) || errors.Is(err, context.DeadlineExceeded)) {
			t.Fatalf("truncated JSON must report a read/parse failure: %v", err)
		}
	}
}

type sdkMockPeer struct {
	ctx  context.Context
	conn mcp.Connection
}

func newSDKMockPeer(t *testing.T, handler func(context.Context) error) *sdkMockPeer {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	clientWire, serverWire := net.Pipe() // in-process byte stream; never a listener
	server := mcp.NewServer(&mcp.Implementation{Name: "mock-only", Version: "1"}, &mcp.ServerOptions{
		SupportedProtocolVersions: []string{"2025-06-18"},
		Logger:                    slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	mcp.AddTool(server, &mcp.Tool{Name: "sentinel", Description: "inert test handler"}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, struct{}, error) {
		return nil, struct{}{}, handler(ctx)
	})
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.Run(ctx, &mcp.IOTransport{Reader: serverWire, Writer: serverWire}) }()
	conn, err := (&mcp.IOTransport{Reader: clientWire, Writer: clientWire}).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
		cancel()
		_ = clientWire.Close()
		_ = serverWire.Close()
		select {
		case <-serverDone:
		case <-time.After(3 * time.Second):
			t.Error("mock server did not stop")
		}
	})
	p := &sdkMockPeer{ctx: ctx, conn: conn}
	p.write(t, 1, "initialize", json.RawMessage(`{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"inert-test","version":"1"}}`))
	if response := p.response(t, 1); response.Error != nil {
		t.Fatal(response.Error)
	}
	p.write(t, 0, "notifications/initialized", nil)
	return p
}

func (p *sdkMockPeer) write(t *testing.T, id int64, method string, params json.RawMessage) {
	t.Helper()
	request := &jsonrpc.Request{Method: method, Params: params}
	if id != 0 {
		var err error
		request.ID, err = jsonrpc.MakeID(json.Number(strconv.FormatInt(id, 10)))
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := p.conn.Write(p.ctx, request); err != nil {
		t.Fatal(err)
	}
}

func (p *sdkMockPeer) response(t *testing.T, id int64) *jsonrpc.Response {
	t.Helper()
	for {
		msg, err := p.conn.Read(p.ctx)
		if err != nil {
			t.Fatal(err)
		}
		if response, ok := msg.(*jsonrpc.Response); ok && response.ID.Raw() == id {
			return response
		}
	}
}

func TestSDKCompatibilityMalformedToolFieldsNeverDispatch(t *testing.T) {
	for _, params := range []string{
		`{"Name":"sentinel","arguments":{}}`,
		`{"name\u0000":"sentinel","arguments":{}}`,
		`{"name":"sentinel\u0000","arguments":{}}`,
	} {
		t.Run(params, func(t *testing.T) {
			var calls atomic.Int32
			p := newSDKMockPeer(t, func(context.Context) error { calls.Add(1); return nil })
			p.write(t, 2, "tools/call", json.RawMessage(params))
			if response := p.response(t, 2); response.Error == nil {
				t.Fatal("invalid tool name must fail")
			}
			if calls.Load() != 0 {
				t.Fatal("invalid fields invoked the mock tool")
			}
			p.write(t, 3, "tools/call", json.RawMessage(`{"name":"sentinel","arguments":{}}`))
			if response := p.response(t, 3); response.Error != nil || calls.Load() != 1 {
				t.Fatalf("canonical control did not dispatch exactly once: %v, %d", response.Error, calls.Load())
			}
		})
	}
}

func TestSDKCompatibilityMockHandlerCancellation(t *testing.T) {
	started, cancelled := make(chan struct{}), make(chan struct{})
	permit := make(chan struct{})
	var calls, completed atomic.Int32
	p := newSDKMockPeer(t, func(ctx context.Context) error {
		calls.Add(1)
		close(started)
		select {
		case <-ctx.Done():
			close(cancelled)
			return ctx.Err()
		case <-permit:
			completed.Add(1)
			return nil
		}
	})
	p.write(t, 2, "tools/call", json.RawMessage(`{"name":"sentinel","arguments":{}}`))
	select {
	case <-started:
	case <-p.ctx.Done():
		t.Fatal("mock request never started")
	}
	p.write(t, 0, "notifications/cancelled", json.RawMessage(`{"requestId":2,"reason":"inert test cancellation"}`))
	select {
	case <-cancelled:
	case <-p.ctx.Done():
		t.Fatal("cancellation did not reach the mock handler")
	}
	if p.ctx.Err() != nil {
		t.Fatal("test lifetime expired instead of observing peer cancellation")
	}
	if calls.Load() != 1 || completed.Load() != 0 {
		t.Fatal("cancelled mock produced a successful effect or duplicate dispatch")
	}
	p.write(t, 3, "ping", json.RawMessage(`{}`))
	if response := p.response(t, 3); response.Error != nil {
		t.Fatalf("cancellation corrupted the still-live session: %v", response.Error)
	}
}
