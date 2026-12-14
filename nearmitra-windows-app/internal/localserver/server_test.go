package localserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func wait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("owned fixture did not finish")
	}
}

func reject(w http.ResponseWriter, message string, code int) {
	_ = http.NewResponseController(w).SetReadDeadline(time.Now())
	w.Header().Set("Connection", "close")
	http.Error(w, message, code)
}

func config() Config {
	return Config{Server: &http.Server{Handler: http.NotFoundHandler()}, Reject: reject,
		Listen: func() (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") }}
}

func newRun(t *testing.T, cfg Config) *Run {
	t.Helper()
	run, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func stop(t *testing.T, run *Run) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := run.Shutdown(ctx); err != nil {
		t.Error("fixture cleanup", err)
	}
}

func TestNewValidatesWithoutSideEffects(t *testing.T) {
	var calls atomic.Int32
	base := config()
	base.Listen = func() (net.Listener, error) { calls.Add(1); return nil, errors.New("must not bind") }
	base.Prepare = func(context.Context) error { calls.Add(1); return nil }
	base.Drain = func(context.Context) error { calls.Add(1); return nil }
	for _, field := range []string{"parent", "server", "handler", "listen", "reject", "cancelled"} {
		t.Run(field, func(t *testing.T) {
			cfg := base
			parent := context.Background()
			switch field {
			case "parent":
				parent = nil
			case "server":
				cfg.Server = nil
			case "handler":
				cfg.Server = &http.Server{}
			case "listen":
				cfg.Listen = nil
			case "reject":
				cfg.Reject = nil
			case "cancelled":
				ctx, cancel := context.WithCancel(parent)
				cancel()
				parent = ctx
			}
			if run, err := New(parent, cfg); run != nil || err == nil {
				t.Fatal("invalid composition allocated an owner")
			}
		})
	}
	if calls.Load() != 0 {
		t.Fatal("constructor called a provider")
	}
}

func TestUnusedCandidateCancellationIsInert(t *testing.T) {
	cfg := config()
	cfg.Server.Handler = http.NewServeMux() // comparable marker; no request is served
	before := cfg.Server.Handler
	var calls atomic.Int32
	cfg.Prepare = func(context.Context) error { calls.Add(1); return nil }
	cfg.Listen = func() (net.Listener, error) { calls.Add(1); return nil, errors.New("unused") }
	cfg.Drain = func(context.Context) error { calls.Add(1); return nil }
	run := newRun(t, cfg)
	run.RequestStop()
	if run.Context().Err() != context.Canceled || cfg.Server.Handler != before || cfg.Server.BaseContext != nil || calls.Load() != 0 {
		t.Fatal("unused candidate changed server or invoked composition")
	}
	select {
	case <-run.Done():
		t.Fatal("unused candidate pretended to drain")
	default:
	}
}

func TestShutdownBeforeStartRetainsBarrier(t *testing.T) {
	cfg := config()
	var starts, drains atomic.Int32
	cfg.Prepare = func(context.Context) error { starts.Add(1); return nil }
	cfg.Listen = func() (net.Listener, error) { starts.Add(1); return nil, errors.New("must not bind") }
	cfg.Drain = func(context.Context) error { drains.Add(1); return nil }
	run := newRun(t, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run.Shutdown(ctx); err != context.Canceled {
		t.Fatal("pre-start shutdown claimed drain", err)
	}
	select {
	case <-run.Done():
		t.Fatal("barrier did not retain unpublished startup")
	default:
	}
	if err := run.Start(); err != context.Canceled {
		t.Fatal("late Start did not observe cancellation", err)
	}
	stop(t, run)
	if starts.Load() != 0 || drains.Load() != 1 {
		t.Fatal("late startup activated provider or duplicate drain")
	}
	if run.Start() != ErrStarted {
		t.Fatal("second Start consumed startup again")
	}
}

func TestConcurrentStartRunsCompositionOnce(t *testing.T) {
	cfg := config()
	entered, release := make(chan struct{}), make(chan struct{})
	var prepares, binds, drains atomic.Int32
	cfg.Prepare = func(context.Context) error { prepares.Add(1); close(entered); <-release; return nil }
	cfg.Listen = func() (net.Listener, error) { binds.Add(1); return net.Listen("tcp", "127.0.0.1:0") }
	cfg.Drain = func(context.Context) error { drains.Add(1); return nil }
	run := newRun(t, cfg)
	results := make(chan error, 20)
	for i := 0; i < 20; i++ {
		go func() { results <- run.Start() }()
	}
	wait(t, entered)
	close(release)
	var good, busy int
	for i := 0; i < 20; i++ {
		select {
		case err := <-results:
			if err == nil {
				good++
			} else if errors.Is(err, ErrStarted) {
				busy++
			} else {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("concurrent Start blocked")
		}
	}
	stop(t, run)
	if good != 1 || busy != 19 || prepares.Load() != 1 || binds.Load() != 1 || drains.Load() != 1 {
		t.Fatalf("starts=%d busy=%d prepares=%d binds=%d drains=%d", good, busy, prepares.Load(), binds.Load(), drains.Load())
	}
}

func TestBlockedPrepareRetainsShutdownAndPartialChild(t *testing.T) {
	cfg := config()
	entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var binds, drains atomic.Int32
	var partial bool // synchronized through startup barrier before Drain
	cfg.Prepare = func(context.Context) error { partial = true; close(entered); <-release; return nil }
	cfg.Listen = func() (net.Listener, error) { binds.Add(1); return nil, errors.New("must not bind") }
	cfg.Drain = func(ctx context.Context) error {
		if !partial || ctx.Err() != nil {
			t.Error("lost partial child or bounded caller context leaked into true drain")
		}
		drains.Add(1)
		return nil
	}
	run := newRun(t, cfg)
	go func() {
		defer close(finished)
		if err := run.Start(); err != context.Canceled {
			t.Error("startup cancellation", err)
		}
	}()
	wait(t, entered)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 20; i++ {
		if run.Shutdown(ctx) != context.Canceled {
			t.Fatal("blocked prepare retired owner")
		}
	}
	select {
	case <-run.Done():
		t.Fatal("partial child forgotten")
	default:
	}
	close(release)
	wait(t, finished)
	stop(t, run)
	if binds.Load() != 0 || drains.Load() != 1 {
		t.Fatal("late bind or repeated drain")
	}
}

func TestFailedOrPanickingPrepareStillDrains(t *testing.T) {
	for _, panics := range []bool{false, true} {
		t.Run(fmt.Sprint(panics), func(t *testing.T) {
			cfg := config()
			want := errors.New("fixture partial child failure")
			var partial bool
			var binds, drains atomic.Int32
			cfg.Prepare = func(context.Context) error {
				partial = true
				if panics {
					panic("fixture")
				}
				return want
			}
			cfg.Listen = func() (net.Listener, error) { binds.Add(1); return nil, want }
			cfg.Drain = func(context.Context) error {
				if !partial {
					t.Error("partial child lost")
				}
				drains.Add(1)
				return nil
			}
			run := newRun(t, cfg)
			var recovered any
			func() {
				defer func() { recovered = recover() }()
				if err := run.Start(); err != want {
					t.Error("failed startup error changed", err)
				}
			}()
			if panics != (recovered != nil) {
				t.Fatal("panic semantics changed")
			}
			stop(t, run)
			if binds.Load() != 0 || drains.Load() != 1 || run.Start() != ErrStarted {
				t.Fatal("partial failure retried or escaped owner")
			}
		})
	}
}

func TestBindRetriesCancellationAndLateListener(t *testing.T) {
	t.Run("ten attempts", func(t *testing.T) {
		cfg := config()
		cfg.Port = 1234
		want := errors.New("fixture bind failure")
		var binds atomic.Int32
		cfg.Listen = func() (net.Listener, error) { binds.Add(1); return nil, want }
		run := newRun(t, cfg)
		err := run.Start()
		stop(t, run)
		if binds.Load() != 10 || !errors.Is(err, want) || !strings.Contains(err.Error(), "failed to bind local port 1234:") {
			t.Fatal("retry/error contract changed", binds.Load(), err)
		}
	})
	t.Run("cancel retry", func(t *testing.T) {
		cfg := config()
		cfg.Retry = time.Hour
		var binds atomic.Int32
		var run *Run
		cfg.Listen = func() (net.Listener, error) { binds.Add(1); run.RequestStop(); return nil, errors.New("fixture") }
		run = newRun(t, cfg)
		if run.Start() != context.Canceled {
			t.Fatal("retry ignored cancellation")
		}
		stop(t, run)
		if binds.Load() != 1 {
			t.Fatal("cancellation started extra bind")
		}
	})
	t.Run("late listener", func(t *testing.T) {
		cfg := config()
		entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
		var address string
		cfg.Listen = func() (net.Listener, error) {
			close(entered)
			<-release
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err == nil {
				address = l.Addr().String()
			}
			return l, err
		}
		run := newRun(t, cfg)
		go func() {
			defer close(finished)
			if err := run.Start(); err != context.Canceled {
				t.Error("late bind result", err)
			}
		}()
		wait(t, entered)
		run.RequestStop()
		close(release)
		wait(t, finished)
		stop(t, run)
		l, err := net.Listen("tcp", address)
		if err != nil {
			t.Fatal("late listener leaked", err)
		}
		l.Close()
	})
}

func TestServeFailureIsStaticAndPublished(t *testing.T) {
	cfg := config()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Listen = func() (net.Listener, error) { return listener, nil }
	run := newRun(t, cfg)
	if run.ServeError() != nil {
		t.Fatal("unstarted error fabricated")
	}
	if err := run.Start(); err != nil {
		t.Fatal(err)
	}
	listener.Close()
	wait(t, run.ServeDone())
	if run.ServeError() != ErrStopped {
		t.Fatal("Serve failure lost or raw error leaked", run.ServeError())
	}
	stop(t, run)
}

func TestHTTPDrainPrecedesChildDrainAndRetainsTimeout(t *testing.T) {
	cfg := config()
	entered, release, returned, requestDone := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseHandler := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseHandler()
	var calls, drains atomic.Int32
	want := errors.New("fixture cleanup failure")
	var address string
	cfg.Server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); close(entered); <-release; close(returned) })
	cfg.Listen = func() (net.Listener, error) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			address = l.Addr().String()
		}
		return l, err
	}
	cfg.Drain = func(ctx context.Context) error {
		select {
		case <-returned:
		default:
			t.Error("child drain preceded handler return")
		}
		if ctx.Err() != nil {
			t.Error("caller timeout reached true drain")
		}
		drains.Add(1)
		return want
	}
	run := newRun(t, cfg)
	if err := run.Start(); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	go func() {
		defer close(requestDone)
		response, err := client.Get("http://" + address)
		if err == nil {
			response.Body.Close()
		}
	}()
	wait(t, entered)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 20; i++ {
		if run.Shutdown(ctx) != context.Canceled {
			t.Fatal("handler reported drained")
		}
	}
	select {
	case <-run.Done():
		t.Fatal("actual handler forgotten")
	default:
	}
	recorder := httptest.NewRecorder()
	cfg.Server.Handler.ServeHTTP(recorder, httptest.NewRequest("POST", "/", nil))
	if recorder.Code != 503 || recorder.Header().Get("Connection") != "close" || calls.Load() != 1 {
		t.Fatal("cancelled ingress invoked provider or lost close")
	}
	releaseHandler()
	wait(t, requestDone)
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()
	if !errors.Is(run.Shutdown(stopCtx), want) || drains.Load() != 1 {
		t.Fatal("cleanup failure or once ownership lost")
	}
	if !errors.Is(run.Shutdown(context.Background()), want) || drains.Load() != 1 {
		t.Fatal("repeated shutdown ran cleanup again")
	}
}

func TestStoppingIngressDoesNotWaitForWithheldBody(t *testing.T) {
	cfg := config()
	active, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	releaseActive := func() { once.Do(func() { close(release) }) }
	defer releaseActive()
	var calls atomic.Int32
	var address string
	cfg.Server.Handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) })
	cfg.Server.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateActive {
			close(active)
			<-release
		}
	}
	cfg.Listen = func() (net.Listener, error) {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			address = l.Addr().String()
		}
		return l, err
	}
	run := newRun(t, cfg)
	if err := run.Start(); err != nil {
		t.Fatal(err)
	}
	client, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		stop(t, run)
		t.Fatal(err)
	}
	defer client.Close()
	if _, err = fmt.Fprintf(client, "POST / HTTP/1.1\r\nHost: %s\r\nContent-Length: 4\r\n\r\n", address); err != nil {
		releaseActive()
		stop(t, run)
		t.Fatal(err)
	}
	wait(t, active)
	run.RequestStop()
	releaseActive()
	stop(t, run)
	if calls.Load() != 0 {
		t.Fatal("stopping withheld request invoked provider")
	}
}
