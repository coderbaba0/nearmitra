package network

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestExtensionDiscoveryCancellationJoinsActualClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	join := joinExtensionDiscoveryCancellation(ctx, func() { calls.Add(1); close(entered); <-release })
	cancel()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("close did not start")
	}
	joined := make(chan struct{})
	go func() { join(); close(joined) }()
	select {
	case <-joined:
		t.Fatal("Stopfalse falsely reported native completion")
	case <-time.After(15 * time.Millisecond):
	}
	close(release)
	select {
	case <-joined:
	case <-time.After(time.Second):
		t.Fatal("close completion not observed")
	}
	join()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
}

func TestExtensionDiscoveryCancellationStoppedBeforeCancelAndRepeatedJoins(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var calls atomic.Int32
	join := joinExtensionDiscoveryCancellation(ctx, func() { calls.Add(1) })
	join()
	cancel()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); join() }()
	}
	wg.Wait()
	if calls.Load() != 0 {
		t.Fatal("retired callback reopened native work")
	}
}

func TestExtensionDiscoveryCancellationThousandCycles(t *testing.T) {
	var calls atomic.Int32
	for i := 0; i < 1000; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		join := joinExtensionDiscoveryCancellation(ctx, func() { calls.Add(1) })
		if i%2 == 0 {
			cancel()
			join()
		} else {
			join()
			cancel()
		}
		join()
	}
	if calls.Load() != 500 {
		t.Fatal("duplicate or missing native cleanup", calls.Load())
	}
}

func TestExtensionDiscoveryPreCancelledStartsNoWindow(t *testing.T) {
	d := NewExtensionDiscovery()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	view, err := d.Find(ctx, "192.0.2.200")
	if !errors.Is(err, context.Canceled) || view.Scanning || view.WindowsStarted != 0 || len(view.Candidates) != 0 {
		t.Fatal("cancelled request reached interface/socket work", view, err)
	}
	if _, err = d.Find(nil, "192.0.2.200"); err == nil {
		t.Fatal("nil context accepted")
	}
}
