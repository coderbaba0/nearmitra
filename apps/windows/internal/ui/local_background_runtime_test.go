package ui

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func backgroundTestOwner(t *testing.T) *localBackgroundRuntime {
	t.Helper()
	r := newLocalBackgroundRuntime(context.Background())
	r.finishStartup()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := r.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	return r
}

func backgroundExpectPending(t *testing.T, shutdown func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected retained pending cleanup, got %v", err)
	}
}

func TestLocalBackgroundStartupCapacityAndNativeReservation(t *testing.T) {
	r := newLocalBackgroundRuntime(context.Background())
	if _, err := r.acquire(localNFCReadTask); !errors.Is(err, errLocalBackgroundStopped) {
		t.Fatal(err)
	}
	r.finishStartup()
	l, err := r.acquire(localNFCReadTask)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = r.acquire(localNFCReadTask); !errors.Is(err, errLocalNFCBusy) {
		t.Fatal(err)
	}
	leaves := []*localBackgroundLease{l}
	for len(leaves) < localBackgroundLimit {
		q, err := r.acquire(localMediaTimerTask)
		if err != nil {
			t.Fatal(err)
		}
		leaves = append(leaves, q)
	}
	if _, err = r.acquire(localMediaNoticeTask); !errors.Is(err, errLocalBackgroundBusy) {
		t.Fatal(err)
	}
	backgroundExpectPending(t, r.Shutdown)
	if _, err := r.acquire(localMediaTimerTask); !errors.Is(err, errLocalBackgroundStopped) {
		t.Fatal(err)
	}
	for _, leaf := range leaves {
		leaf.release()
		leaf.release()
	}
	if err = r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestLocalBackgroundPartialStartupAndBlockedFinalizer(t *testing.T) {
	r := newLocalBackgroundRuntime(context.Background())
	backgroundExpectPending(t, r.Shutdown)
	entered, release := make(chan struct{}), make(chan struct{})
	r.finishStartup(func() { close(entered); <-release })
	localHostTestWait(t, entered)
	backgroundExpectPending(t, r.Shutdown)
	close(release)
	if err := r.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	r.finishStartup(func() { t.Error("startup finalized twice") })
}

func TestLocalBackgroundFaultRetainsActualCompletion(t *testing.T) {
	r := newLocalBackgroundRuntime(context.Background())
	r.finishStartup()
	l, err := r.acquire(localNFCReadTask)
	if err != nil {
		t.Fatal(err)
	}
	l.fault()
	backgroundExpectPending(t, r.Shutdown)
	l.release()
	if err := r.Shutdown(context.Background()); !errors.Is(err, errLocalBackgroundFault) {
		t.Fatal(err)
	}
}

func TestLocalBackgroundHTTPCompositionAndHeadlessSkip(t *testing.T) {
	for _, headless := range []bool{false, true} {
		hs := &HTTPServer{resourceMode: headless}
		var binds atomic.Int32
		run, err := hs.startLocalHTTP(context.Background(), &http.Server{Handler: http.NotFoundHandler()}, func() (net.Listener, error) {
			binds.Add(1)
			if headless {
				if hs.backgroundRuntime() != nil || hs.mediaAuthorization != nil {
					t.Error("headless bound media/native provider")
				}
			} else if hs.backgroundRuntime() == nil || hs.mediaAuthorization == nil {
				t.Error("provider not bound before ingress")
			}
			return net.Listen("tcp", "127.0.0.1:0")
		}, 0)
		if err != nil || binds.Load() != 1 {
			t.Fatal(err)
		}
		var lease *localBackgroundLease
		if !headless {
			lease, err = run.background.acquire(localNFCReadTask)
			if err != nil {
				t.Fatal(err)
			}
			backgroundExpectPending(t, run.Shutdown)
			lease.release()
		}
		if err = run.Shutdown(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLocalBackgroundThousandIdleOwners(t *testing.T) {
	for i := 0; i < 1000; i++ {
		r := newLocalBackgroundRuntime(context.Background())
		r.finishStartup()
		if err := r.Shutdown(context.Background()); err != nil {
			t.Fatal(i, err)
		}
	}
}
