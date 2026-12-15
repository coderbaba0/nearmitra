package ui

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// Pure lifecycle tests live beside the same owner in internal/runtimehost.
// These fixtures retain the actual UI composition/HTTP compatibility boundary.
func TestLocalServicesCancelledProductionStartsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	al := &AppLauncher{httpServer: &HTTPServer{}}
	if err := al.RunContext(ctx); err != context.Canceled || al.httpServer.localHTTPRun() != nil {
		t.Fatal("cancelled production launcher reached HTTP, pipes or Win32 presentation")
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
	if first.Context().Err() != nil || hs.localHTTPRun() != first {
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
