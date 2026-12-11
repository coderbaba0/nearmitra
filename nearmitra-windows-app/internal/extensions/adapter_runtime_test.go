//go:build windows

package extensions

import (
	"context"
	"errors"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func adapterRuntimeWait(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("bounded adapter fixture did not settle")
	}
}

func TestAdapterObserverCoalescesAndAllowsReentrantCounts(t *testing.T) {
	server, _, _ := readDispatchFixture(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) { return AdapterValue{}, nil }))
	entered, release, latest := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	server.countObserver = newAdapterCountObserver(func(snapshot SimulatorCounts) {
		// The callback can safely query the authoritative owner.
		current := server.Counts()
		if current.Connections < snapshot.Connections {
			t.Error("observer exceeded authoritative counts")
		}
		switch calls.Add(1) {
		case 1:
			close(entered)
			<-release
		case 2:
			if snapshot.Connections != 501 {
				t.Error("slow observer did not receive the latest replacement")
			}
			close(latest)
		default:
			t.Error("coalesced snapshots became a per-request callback queue")
		}
	})
	server.ConnectionObserved()
	adapterRuntimeWait(t, entered)
	for n := 0; n < 500; n++ {
		server.ConnectionObserved()
	}
	if got := server.Counts(); got.Connections != 501 || calls.Load() != 1 {
		t.Fatal("callback blocked exact counters or spawned extra workers")
	}
	unblock()
	adapterRuntimeWait(t, latest)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := server.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatal("observer replayed dropped intermediate snapshots")
	}
}

func TestAdapterObserverBlockedSinkCannotHoldMetadataOrRevoke(t *testing.T) {
	server, _, token := readDispatchFixture(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) { value := 0.0; return AdapterValue{Number: &value}, nil }))
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	server.countObserver = newAdapterCountObserver(func(SimulatorCounts) { calls.Add(1); close(entered); <-release })
	server.ConnectionObserved()
	adapterRuntimeWait(t, entered)
	for n := 0; n < 20; n++ {
		if response := readDispatchQuickRequest(t, server, http.MethodGet, "manifest", token); response.Code != http.StatusOK {
			t.Fatal("blocked observer prevented metadata")
		}
	}
	if response := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); response.Code != http.StatusOK {
		t.Fatal("blocked observer prevented provider completion")
	}
	if response := readDispatchQuickRequest(t, server, http.MethodPost, "revoke", token); response.Code != http.StatusOK {
		t.Fatal("blocked observer prevented saved revocation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	err := server.Close(ctx)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) || calls.Load() != 1 {
		t.Fatal("blocked observer was reported stopped or spawned replacements")
	}
	if response := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); response.Code != http.StatusServiceUnavailable {
		t.Fatal("stopping runtime admitted another read")
	}
	unblock()
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err = server.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatal("shutdown executed pending observer snapshots")
	}
}

func TestAdapterObserverTerminationIsContainedAndNeverRestarts(t *testing.T) {
	for _, kind := range []string{"panic", "goroutine exit"} {
		t.Run(kind, func(t *testing.T) {
			server, _, token := readDispatchFixture(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) { value := 22.5; return AdapterValue{Number: &value}, nil }))
			var calls atomic.Int32
			server.countObserver = newAdapterCountObserver(func(SimulatorCounts) {
				calls.Add(1)
				if kind == "panic" {
					panic("PRIVATE_OBSERVER_PAYLOAD")
				}
				runtime.Goexit()
			})
			server.ConnectionObserved()
			adapterRuntimeWait(t, server.countObserver.done)
			for n := 0; n < 20; n++ {
				server.ConnectionObserved()
			}
			if response := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); response.Code != http.StatusOK || calls.Load() != 1 {
				t.Fatal("observer crash affected provider or restarted callback")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			err := server.Close(ctx)
			if !errors.Is(err, errAdapterObserverTerminated) || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("observer termination was hidden or leaked panic data")
			}
		})
	}
}

func TestAdapterRuntimeCloseBoundsWaitAndPreservesDurableGrant(t *testing.T) {
	block := newReadDispatchBlock(t)
	server, repository, token := readDispatchFixture(t, block)
	before := cloneRepositoryIdentity(repository.value)
	response := readDispatchStart(server, context.Background(), token)
	providerCtx := readDispatchEntered(t, block)
	workerDone := readDispatchWorkerDone(t, server)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	err := server.Close(ctx)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("uncooperative provider was reported stopped")
	}
	adapterRuntimeWait(t, providerCtx.Done())
	select {
	case <-workerDone:
		t.Fatal("runtime claimed native completion before provider returned")
	default:
	}
	if denied := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); denied.Code != http.StatusServiceUnavailable || block.calls.Load() != 1 {
		t.Fatal("stop admitted work or replaced a retained worker")
	}
	block.unblock()
	adapterRuntimeWait(t, workerDone)
	if got := readDispatchAwait(t, response, time.Second); got.Code != http.StatusServiceUnavailable || readDispatchReply(t, got).Observation != nil {
		t.Fatal("stopped worker published a late reading")
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err = server.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err = server.Close(ctx); err != nil {
		t.Fatal("repeated close changed its completed outcome")
	}
	if repository.value.GrantHash != before.GrantHash || repository.value.GrantOperation != before.GrantOperation {
		t.Fatal("runtime stop changed durable permission")
	}
}

func TestAdapterRuntimeCloseIsBoundedWhileStateOwnerIsBlocked(t *testing.T) {
	server, _, token := readDispatchFixture(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
		t.Error("closed runtime reached provider")
		return AdapterValue{}, nil
	}))
	func() {
		server.mu.Lock()
		defer server.mu.Unlock()
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		if err := server.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("close waited indefinitely or claimed blocked state had stopped")
		}
		if denied := readDispatchQuickRequest(t, server, http.MethodGet, "read", token); denied.Code != http.StatusServiceUnavailable {
			t.Fatal("stop intent did not fail closed before state acquisition")
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := server.Close(ctx); err != nil {
		t.Fatal(err)
	}
}
