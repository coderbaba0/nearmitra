package ui

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLocalServicesCancelledOrInvalidStartsNothing(t *testing.T) {
	var starts atomic.Int32
	stage := localServiceStage{start: func(context.Context) (io.Closer, error) { starts.Add(1); return nil, nil }}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if host, err := startLocalServiceHost(ctx, []localServiceStage{stage}); host != nil || err != context.Canceled {
		t.Fatal("cancelled host initialized services")
	}
	for _, stages := range [][]localServiceStage{nil, {{name: "invalid"}}, {stage, stage, stage, stage, stage, stage}} {
		if host, err := startLocalServiceHost(context.Background(), stages); host != nil || err == nil {
			t.Fatal("invalid composition was accepted")
		}
	}
	if starts.Load() != 0 {
		t.Fatal("validation or cancellation started a service")
	}
	al := &AppLauncher{httpServer: &HTTPServer{}}
	if err := al.RunContext(ctx); err != context.Canceled || al.httpServer.localHTTPRun() != nil {
		t.Fatal("cancelled production launcher reached HTTP, pipes or Win32 presentation")
	}
}

func TestLocalServicesReverseRollbackIncludesPartialStage(t *testing.T) {
	var order []string
	stages := []localServiceStage{
		{name: "first", start: func(context.Context) (io.Closer, error) {
			order = append(order, "start:first")
			return localServiceCloser(func() error { order = append(order, "close:first"); return nil }), nil
		}},
		{name: "required", start: func(context.Context) (io.Closer, error) {
			order = append(order, "start:required")
			return localServiceCloser(func() error { order = append(order, "close:partial"); return nil }), errors.New("PRIVATE_PROVIDER_RESPONSE")
		}},
		{name: "must-not-start", start: func(context.Context) (io.Closer, error) { t.Error("started after required failure"); return nil, nil }},
	}
	host, err := startLocalServiceHost(context.Background(), stages)
	if host == nil || err != errLocalServiceStart {
		t.Fatal("required failure lost its cleanup owner or returned raw failure")
	}
	if err := host.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"start:first", "start:required", "close:partial", "close:first"}) {
		t.Fatal("startup rollback order", order)
	}
}

func TestLocalServicesOptionalFailureContinuesAndStopIsOnce(t *testing.T) {
	var starts, closes atomic.Int32
	var stageContext context.Context
	stages := []localServiceStage{
		{name: "first", start: func(ctx context.Context) (io.Closer, error) {
			stageContext = ctx
			starts.Add(1)
			return localServiceCloser(func() error { closes.Add(1); return nil }), nil
		}},
		{name: "optional", optional: true, start: func(context.Context) (io.Closer, error) {
			starts.Add(1)
			return nil, errors.New("PRIVATE_PROVIDER_RESPONSE")
		}},
		{name: "last", start: func(context.Context) (io.Closer, error) {
			starts.Add(1)
			return localServiceCloser(func() error { closes.Add(1); return nil }), nil
		}},
	}
	host, err := startLocalServiceHost(context.Background(), stages)
	if err != nil || starts.Load() != 3 {
		t.Fatal("optional failure changed readiness policy", err)
	}
	var callers sync.WaitGroup
	for i := 0; i < 20; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			if err := host.Shutdown(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	callers.Wait()
	if closes.Load() != 2 || stageContext.Err() != context.Canceled {
		t.Fatal("shutdown duplicated cleanup or did not cancel requests")
	}
}

func TestLocalServicesBlockedCleanupRetainsOneOwnerAndCancelsFirst(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseCleanup := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseCleanup()
	var closes atomic.Int32
	host, err := startLocalServiceHost(context.Background(), []localServiceStage{{name: "blocked", start: func(context.Context) (io.Closer, error) {
		return localServiceCloser(func() error { closes.Add(1); close(entered); <-release; return nil }), nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := host.Shutdown(ctx); err != context.Canceled {
		t.Fatal("blocked cleanup reported completion")
	}
	localHostTestWait(t, entered)
	if host.ctx.Err() != context.Canceled {
		t.Fatal("slow pipe blocked request cancellation")
	}
	for i := 0; i < 20; i++ {
		if host.Shutdown(ctx) != context.Canceled {
			t.Fatal("repeat stop fabricated completion")
		}
	}
	if closes.Load() != 1 {
		t.Fatal("repeat stop created duplicate close workers")
	}
	releaseCleanup()
	if host.Shutdown(context.Background()) != nil {
		t.Fatal("real completion was not observable")
	}
}

func TestLocalServicesParentCancellationDuringStartup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var closed, next atomic.Int32
	host, err := startLocalServiceHost(ctx, []localServiceStage{
		{name: "first", start: func(context.Context) (io.Closer, error) {
			cancel()
			return localServiceCloser(func() error { closed.Add(1); return nil }), nil
		}},
		{name: "next", start: func(context.Context) (io.Closer, error) { next.Add(1); return nil, nil }},
	})
	if err != context.Canceled || host == nil {
		t.Fatal("startup ignored root cancellation")
	}
	localHostTestWait(t, host.stopped)
	if closed.Load() != 1 || next.Load() != 0 {
		t.Fatal("cancelled startup leaked a stage or started another")
	}
}

func TestLocalServicesCancellationErrorRetainsRootReason(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var closed atomic.Int32
	host, err := startLocalServiceHost(ctx, []localServiceStage{{name: "HTTP", start: func(ctx context.Context) (io.Closer, error) {
		cancel()
		return localServiceCloser(func() error { closed.Add(1); return nil }), ctx.Err()
	}}})
	if host == nil {
		t.Fatal("cancelled stage lost its partial cleanup owner")
	}
	localHostTestWait(t, host.stopped)
	if err != context.Canceled || closed.Load() != 1 {
		t.Fatal("root cancellation was converted to a startup failure", err)
	}
}

func TestLocalServicesBusyProductionAttemptLeavesExistingHTTPAlone(t *testing.T) {
	hs, first, address := localHTTPFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	al := &AppLauncher{httpServer: hs}
	host, err := al.startLocalServices(context.Background())
	if host == nil || err != errLocalServiceStart {
		t.Fatal("busy production startup did not refuse a second owner", err)
	}
	if err := host.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if first.ctx.Err() != nil || hs.localHTTPRun() != first {
		t.Fatal("failed startup adopted or cancelled an existing HTTP run")
	}
	client := &http.Client{Timeout: time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + address)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 204 {
		t.Fatal("failed startup replaced existing routes")
	}
}

func TestLocalServicesCloseFailureDoesNotSkipOtherOwners(t *testing.T) {
	var closed atomic.Int32
	stage := localServiceStage{start: func(context.Context) (io.Closer, error) {
		return localServiceCloser(func() error { closed.Add(1); return errors.New("PRIVATE_CLEANUP_DETAIL") }), nil
	}}
	host, err := startLocalServiceHost(context.Background(), []localServiceStage{stage, stage})
	if err != nil {
		t.Fatal(err)
	}
	if err := host.Shutdown(context.Background()); err != errLocalServiceClose || closed.Load() != 2 {
		t.Fatal("cleanup failed to retain static error or drain remaining owners")
	}
}

func TestLocalServicesBootstrapFailureRollsBackConcreteHTTP(t *testing.T) {
	hs := &HTTPServer{}
	var address string
	host, err := startLocalServiceHost(context.Background(), []localServiceStage{
		{name: "HTTP", start: func(ctx context.Context) (io.Closer, error) {
			run, err := hs.startLocalHTTP(ctx, &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) {
				listener, err := net.Listen("tcp", "127.0.0.1:0")
				if err == nil {
					address = listener.Addr().String()
				}
				return listener, err
			}, 0)
			if run == nil {
				return nil, err
			}
			return localServiceCloser(func() error { return run.Shutdown(context.Background()) }), err
		}},
		{name: "bootstrap", start: func(context.Context) (io.Closer, error) { return nil, errors.New("fixture bootstrap failure") }},
	})
	if err != errLocalServiceStart {
		t.Fatal("required bootstrap failure did not fail startup")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := host.Shutdown(ctx); err != nil {
		t.Fatal("rollback failed", err)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("bootstrap failure leaked HTTP listener", err)
	}
	listener.Close()
}
