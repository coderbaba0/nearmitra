package ui

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func testTrayOwner(t *testing.T, ctx context.Context, post func(uintptr, uintptr) bool) *trayRun {
	t.Helper()
	run := newTrayRun(ctx, post)
	t.Cleanup(func() { run.finish(nil) })
	return run
}

func TestRootTrayExitRequestsOnceWithoutLegacyExit(t *testing.T) {
	al := &AppLauncher{}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var requests, legacy, hooks atomic.Int32
	al.SetShutdownRequest(func() { requests.Add(1); cancel() })
	al.SetBeforeExitHook(func() { hooks.Add(1) })
	var callers sync.WaitGroup
	for i := 0; i < 20; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			al.requestProcessExit(func() { legacy.Add(1) }, func(int) { legacy.Add(1) })
		}()
	}
	callers.Wait()
	if ctx.Err() != context.Canceled || requests.Load() != 1 || legacy.Load() != 0 || hooks.Load() != 0 {
		t.Fatal("tray did not use the single root request instead of process exit")
	}
}

func TestRootTrayExitKeepsLegacyFallback(t *testing.T) {
	al := &AppLauncher{}
	var order []string
	al.SetBeforeExitHook(func() { order = append(order, "hook") })
	al.requestProcessExit(func() { order = append(order, "WAN") }, func(code int) {
		if code != 0 {
			t.Error("legacy exit code changed")
		}
		order = append(order, "exit")
	})
	if len(order) != 3 || order[0] != "hook" || order[1] != "WAN" || order[2] != "exit" {
		t.Fatal("legacy fallback order changed", order)
	}
}

func TestTrayOwnerCancellationBeforePublicationIsNotLost(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	posted := make(chan struct{})
	var posts atomic.Int32
	run := testTrayOwner(t, ctx, func(hwnd, cookie uintptr) bool {
		if hwnd != 123 || cookie == 0 {
			t.Error("wrong native stop binding")
		}
		posts.Add(1)
		close(posted)
		return true
	})
	cancel()
	run.requestStop() // deterministic observation of the same cancellation
	if !run.publishWindow(123) || run.publishWindow(456) {
		t.Fatal("window publication admitted more than one native owner")
	}
	localHostTestWait(t, posted)
	for i := 0; i < 20; i++ {
		run.requestStop()
	}
	run.finish(nil)
	if err := run.Shutdown(context.Background()); err != nil || posts.Load() != 1 {
		t.Fatal("duplicate stop or lost completion", err)
	}
}

func TestTrayOwnerCancellationAfterPublicationPostsOnce(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var posts atomic.Int32
	posted := make(chan struct{})
	run := testTrayOwner(t, ctx, func(hwnd, cookie uintptr) bool { posts.Add(1); close(posted); return true })
	run.publishWindow(123)
	if posts.Load() != 0 {
		t.Fatal("publishing an active tray requested shutdown")
	}
	cancel()
	localHostTestWait(t, posted)
	run.finish(nil)
	if err := run.Shutdown(context.Background()); err != nil || posts.Load() != 1 {
		t.Fatal(err)
	}
}

func TestTrayOwnerSlowPostingRetainsHandlesButBoundsCaller(t *testing.T) {
	entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releasePost := func() { releaseOnce.Do(func() { close(release) }) }
	defer releasePost()
	var posts atomic.Int32
	run := testTrayOwner(t, context.Background(), func(uintptr, uintptr) bool {
		posts.Add(1)
		close(entered)
		<-release
		return true
	})
	run.publishWindow(123)
	run.requestStop()
	localHostTestWait(t, entered)
	go func() { run.finish(nil); close(finished) }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 20; i++ {
		if err := run.Shutdown(ctx); !errors.Is(err, context.Canceled) {
			t.Fatal("pending post reported completion", err)
		}
	}
	select {
	case <-finished:
		t.Fatal("handle retired while a post still used it")
	default:
	}
	if run.publishWindow(456) {
		t.Fatal("closing owner accepted another HWND")
	}
	releasePost()
	localHostTestWait(t, finished)
	if err := run.Shutdown(context.Background()); err != nil || posts.Load() != 1 {
		t.Fatal("retained owner did not settle", err)
	}
}

func TestTrayOwnerPostFailureIsNotNativeCompletion(t *testing.T) {
	run := testTrayOwner(t, context.Background(), func(uintptr, uintptr) bool { return false })
	run.publishWindow(123)
	run.requestStop()
	localHostTestWait(t, run.postDone)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run.Shutdown(ctx); !errors.Is(err, context.Canceled) || !errors.Is(err, errTrayPost) {
		t.Fatal("failed post lost pending/failure distinction", err)
	}
	select {
	case <-run.done:
		t.Fatal("failed post fabricated native completion")
	default:
	}
	run.finish(nil)
	if err := run.Shutdown(context.Background()); !errors.Is(err, errTrayPost) {
		t.Fatal("cleanup failure was hidden", err)
	}
}

func TestTrayOwnerEarlyFailureAndFinishAreIdempotent(t *testing.T) {
	var posts atomic.Int32
	run := testTrayOwner(t, context.Background(), func(uintptr, uintptr) bool { posts.Add(1); return true })
	run.finish(errTrayNative)
	run.finish(nil)
	localHostTestWait(t, run.ready)
	if err := run.Shutdown(context.Background()); !errors.Is(err, errTrayNative) || posts.Load() != 0 || run.publishWindow(123) {
		t.Fatal("early native failure lost its terminal state", err)
	}
}
