package ui

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

type failedWorkspaceWriter struct {
	http.ResponseWriter
	once   sync.Once
	failed chan struct{}
}

func (w *failedWorkspaceWriter) Write([]byte) (int, error) {
	w.once.Do(func() { close(w.failed) })
	return 0, errors.New("synthetic disconnected writer")
}

func TestP6RequestTailWriterFailureRetainsProvidersAndBusyUntilReturn(t *testing.T) {
	workspace, source := workspaceFixture()
	if err := workspace.SelectPeer("phone-a"); err != nil {
		t.Fatal(err)
	}
	entered, cancelled, release, returned := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	free := func() { releaseOnce.Do(func() { close(release) }) }
	var reads atomic.Int32
	source.phoneSource = func(ctx context.Context, _ string) (map[string]interface{}, error) {
		reads.Add(1)
		close(entered)
		<-ctx.Done()
		close(cancelled)
		<-release
		defer close(returned)
		return batteryFixture(), ctx.Err()
	}
	var hs *HTTPServer
	failed := make(chan struct{})
	hs, run, address := localHTTPFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hs.handleResourceCheck(&failedWorkspaceWriter{ResponseWriter: w, failed: failed}, r)
	}))
	hs.resourceWorkspaceOnce.Do(func() { hs.workspace = workspace })
	t.Cleanup(func() {
		free()
		localHostTestWait(t, returned)
		until := time.Now().Add(time.Second)
		for workspace.Snapshot().Pending && time.Now().Before(until) {
			time.Sleep(time.Millisecond)
		}
		if workspace.Snapshot().Pending {
			t.Error("test provider worker remained active")
		}
	})
	request, err := http.NewRequest(http.MethodPost, "http://"+address+"/api/resources/check", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-NearMitra-Workspace", "user-action")
	clientDone := make(chan struct{})
	go func() {
		defer close(clientDone)
		client := http.Client{Timeout: 3 * time.Second}
		reply, err := client.Do(request)
		if err == nil {
			io.Copy(io.Discard, reply.Body)
			reply.Body.Close()
		}
	}()
	localHostTestWait(t, failed)
	localHostTestWait(t, entered)
	localHostTestWait(t, cancelled)
	if _, err = workspace.Check(context.Background()); !errors.Is(err, resource.ErrWorkspaceBusy) {
		t.Fatal("cancelled provider released busy before returning", err)
	}
	for i := 0; i < 5; i++ {
		hs.resourceWorkspace().Snapshot()
	}
	if reads.Load() != 1 {
		t.Fatal("saved views triggered read", reads.Load())
	}
	backgroundExpectPending(t, run.Shutdown)
	free()
	localHostTestWait(t, returned)
	if err = run.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	localHostTestWait(t, clientDone)
	view := workspace.Snapshot()
	if view.Pending || view.Battery.LastSuccess != nil {
		t.Fatal("cancelled late phone result became current")
	}
}
