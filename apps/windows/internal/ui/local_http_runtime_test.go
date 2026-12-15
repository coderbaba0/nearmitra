package ui

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func localHostTestWait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("owned local runtime did not settle")
	}
}

func localHTTPFixture(t *testing.T, handler http.Handler) (*HTTPServer, *localHTTPRun, string) {
	return localHTTPServerFixture(t, &http.Server{Handler: handler})
}

func localHTTPServerFixture(t *testing.T, server *http.Server) (*HTTPServer, *localHTTPRun, string) {
	t.Helper()
	hs := &HTTPServer{}
	var address string
	run, err := hs.startLocalHTTP(context.Background(), server, func() (net.Listener, error) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			address = listener.Addr().String()
		}
		return listener, err
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := run.Shutdown(ctx); err != nil {
			t.Error("test HTTP cleanup", err)
		}
	})
	return hs, run, address
}

func TestLocalHTTPPreCancelledAndRetryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var binds atomic.Int32
	hs := &HTTPServer{}
	server := &http.Server{Handler: http.NotFoundHandler()}
	listen := func() (net.Listener, error) { binds.Add(1); return nil, errors.New("fixture bind failure") }
	if run, err := hs.startLocalHTTP(ctx, server, listen, 0); run != nil || !errors.Is(err, context.Canceled) || binds.Load() != 0 {
		t.Fatal("cancelled startup reserved or bound a listener")
	}
	ctx, cancel = context.WithCancel(context.Background())
	run, err := hs.startLocalHTTP(ctx, server, func() (net.Listener, error) {
		binds.Add(1)
		cancel()
		return nil, errors.New("fixture bind failure")
	}, time.Hour)
	if !errors.Is(err, context.Canceled) || binds.Load() != 1 || run == nil {
		t.Fatal("bind retry did not observe cancellation")
	}
	localHostTestWait(t, run.Done())
}

func TestLocalHTTPBoundedRetriesAndFailedOwnerDrain(t *testing.T) {
	hs := &HTTPServer{}
	var binds int
	run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) {
		binds++
		return nil, errors.New("fixture bind failure")
	}, 0)
	if err == nil || binds != 10 || run == nil {
		t.Fatal("retry bound changed", binds)
	}
	localHostTestWait(t, run.Done())
	if err := hs.Shutdown(context.Background()); err != nil {
		t.Fatal("failed startup could not drain", err)
	}
}

func TestLocalHTTPCancellationReachesRequestAndDrainsBeforePortReuse(t *testing.T) {
	entered, cancelled := make(chan struct{}), make(chan struct{})
	_, run, address := localHTTPFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-r.Context().Done()
		close(cancelled)
		w.WriteHeader(http.StatusNoContent)
	}))
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		response, err := client.Get("http://" + address)
		if err == nil {
			response.Body.Close()
		}
	}()
	localHostTestWait(t, entered)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := run.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	localHostTestWait(t, cancelled)
	localHostTestWait(t, requestDone)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("completed shutdown did not release its port", err)
	}
	listener.Close()
}

func TestLocalHTTPBusyOrCancelledAttemptCannotStopExistingRun(t *testing.T) {
	hs, first, address := localHTTPFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	var binds int
	second, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) {
		binds++
		return nil, errors.New("must not bind")
	}, 0)
	if second != nil || !errors.Is(err, errLocalHTTPStarted) || binds != 0 {
		t.Fatal("busy attempt acquired an owner")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if owned, err := hs.startOwnedHTTP(ctx); owned != nil || err != context.Canceled {
		t.Fatal("cancelled attempt acquired an old owner")
	}
	select {
	case <-first.Context().Done():
		t.Fatal("unsuccessful startup cancelled the current owner")
	default:
	}
	client := &http.Client{Timeout: time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + address)
	if err != nil {
		t.Fatal("original service no longer responds", err)
	}
	response.Body.Close()
	if response.StatusCode != 204 {
		t.Fatal("original route was replaced")
	}
}

func TestLocalHTTPTimeoutRetainsActualHandlerAndRejectsNewIngress(t *testing.T) {
	entered, release, requestDone := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseHandler := func() { releaseOnce.Do(func() { close(release) }) }
	var calls atomic.Int32
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		close(entered)
		<-release // deliberately uncooperative fixture, never a media provider
	})}
	hs, run, address := localHTTPServerFixture(t, server)
	defer releaseHandler()
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	go func() {
		defer close(requestDone)
		response, err := client.Get("http://" + address)
		if err == nil {
			response.Body.Close()
		}
	}()
	localHostTestWait(t, entered)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 20; i++ {
		if err := run.Shutdown(ctx); err != context.Canceled {
			t.Fatal("pending handler reported complete", err)
		}
	}
	select {
	case <-run.Done():
		t.Fatal("timed-out shutdown forgot its actual handler")
	default:
	}
	recorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/", nil))
	if recorder.Code != 503 || calls.Load() != 1 || hs.localHTTPRun() != run {
		t.Fatal("stopping ingress invoked a provider or retired the owner")
	}
	releaseHandler()
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()
	if err := run.Shutdown(stopCtx); err != nil {
		t.Fatal("same retained owner did not finish after real release", err)
	}
	localHostTestWait(t, requestDone)
}

func TestLocalHTTPUnexpectedServeFailureIsObservable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	hs := &HTTPServer{}
	run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) { return listener, nil }, 0)
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	localHostTestWait(t, run.ServeDone())
	if run.ServeError() != errLocalHTTPStopped {
		t.Fatal("Serve failure was silently discarded")
	}
	localHostTestWait(t, run.Done())
}

func TestLocalHTTPShutdownDuringBindDoesNotPublishLateListener(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	hs := &HTTPServer{}
	finished := make(chan struct{})
	var address string
	go func() {
		defer close(finished)
		_, _ = hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) {
			close(entered)
			<-release
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err == nil {
				address = listener.Addr().String()
			}
			return listener, err
		}, 0)
	}()
	localHostTestWait(t, entered)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := hs.Shutdown(ctx); err != context.Canceled {
		t.Fatal("in-flight bind was assumed stopped")
	}
	close(release)
	localHostTestWait(t, finished)
	localHostTestWait(t, hs.localHTTPRun().Done())
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("late listener was leaked", err)
	}
	listener.Close()
}

func TestLocalHTTPProductionStartContextKeepsEmbeddedAssetIngress(t *testing.T) {
	reservation, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := reservation.Addr().(*net.TCPAddr).Port
	address := reservation.Addr().String()
	reservation.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hs := &HTTPServer{port: port}
	if err := hs.StartContext(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer stopCancel()
		if err := hs.Shutdown(stopCtx); err != nil {
			t.Error(err)
		}
	})
	client := &http.Client{Timeout: 3 * time.Second}
	defer client.CloseIdleConnections()
	response, err := client.Get("http://" + address + "/style.css")
	if err != nil {
		t.Fatal(err)
	}
	var prefix [16]byte
	n, _ := response.Body.Read(prefix[:])
	response.Body.Close()
	if response.StatusCode != 200 || n == 0 {
		t.Fatal("existing embedded public asset changed")
	}
	cancel()
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer stopCancel()
	if err := hs.Shutdown(stopCtx); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatal("actual production listener was not released", err)
	}
	listener.Close()
}

func TestLocalHTTPStoppingIngressDoesNotDrainWithheldBodyForever(t *testing.T) {
	active, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseActive := func() { releaseOnce.Do(func() { close(release) }) }
	var invoked atomic.Int32
	server := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { invoked.Add(1) }), ConnState: func(_ net.Conn, state http.ConnState) {
		if state == http.StateActive {
			close(active)
			<-release
		}
	}}
	hs := &HTTPServer{}
	var address string
	run, err := hs.startLocalHTTP(context.Background(), server, func() (net.Listener, error) {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			address = listener.Addr().String()
		}
		return listener, err
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	client, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		releaseActive()
		client.Close()
		stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := run.Shutdown(stopCtx); err != nil {
			t.Error("fixture did not settle", err)
		}
	}()
	// The headers are complete. Hold the body and pause after StateActive so
	// cancellation deterministically wins the new ingress guard.
	_, err = fmt.Fprintf(client, "POST / HTTP/1.1\r\nHost: %s\r\nContent-Length: 4\r\n\r\n", address)
	if err != nil {
		t.Fatal(err)
	}
	localHostTestWait(t, active)
	run.RequestStop()
	releaseActive()
	stopCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := run.Shutdown(stopCtx); err != nil {
		t.Fatal("stopping ingress blocked on an untrusted request body", err)
	}
	if invoked.Load() != 0 {
		t.Fatal("stopping request entered a provider route")
	}
}
