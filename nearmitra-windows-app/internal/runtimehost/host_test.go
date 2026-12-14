package runtimehost

import (
	"context"
	"errors"
	"io"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type testCloser func() error

func (f testCloser) Close() error { return f() }

func waitHostTest(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("lifecycle operation did not complete")
	}
}

func shutdownHostTest(t *testing.T, host *Host) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return host.Shutdown(ctx)
}

func TestHostValidationAndPreCancellationStartNothing(t *testing.T) {
	var starts atomic.Int32
	stage := Stage{Start: func(context.Context) (io.Closer, error) { starts.Add(1); return nil, nil }}
	if host, err := Start(nil, []Stage{stage}); host != nil || err != ErrStart {
		t.Fatal("nil parent was accepted")
	}
	for _, stages := range [][]Stage{nil, {{}}, {stage, {}}, {stage, stage, stage, stage, stage, stage}} {
		if host, err := Start(context.Background(), stages); host != nil || err != ErrStart {
			t.Fatal("invalid composition was accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if host, err := Start(ctx, []Stage{stage}); host != nil || err != context.Canceled {
		t.Fatal("cancelled host initialized services")
	}
	if starts.Load() != 0 {
		t.Fatal("validation or pre-cancellation started a service")
	}
	if MaxStages != 5 || ErrStart.Error() != "required local service could not start" || ErrClose.Error() != "local service cleanup completed with an error" {
		t.Fatal("compiled composition bound or static errors changed")
	}
	host, err := Start(context.Background(), []Stage{stage, stage, stage, stage, stage})
	if err != nil || starts.Load() != MaxStages {
		t.Fatal("five-stage composition was not accepted", err)
	}
	if err := shutdownHostTest(t, host); err != nil {
		t.Fatal(err)
	}
}

func TestHostReverseRollbackIncludesPartialStage(t *testing.T) {
	var order []string
	var notifications atomic.Int32
	host, err := Start(context.Background(), []Stage{
		{Start: func(context.Context) (io.Closer, error) {
			order = append(order, "start:first")
			return testCloser(func() error { order = append(order, "close:first"); return nil }), nil
		}},
		{Start: func(context.Context) (io.Closer, error) {
			order = append(order, "start:required")
			return testCloser(func() error { order = append(order, "close:partial"); return nil }), errors.New("PRIVATE_PROVIDER_RESPONSE")
		}, OnUnavailable: func() { notifications.Add(1) }},
		{Start: func(context.Context) (io.Closer, error) { t.Error("started after required failure"); return nil, nil }},
	})
	if host == nil || err != ErrStart {
		t.Fatal("required failure lost cleanup ownership or returned the provider error")
	}
	if err := shutdownHostTest(t, host); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []string{"start:first", "start:required", "close:partial", "close:first"}) || notifications.Load() != 0 {
		t.Fatal("startup rollback order or required failure notification", order)
	}
}

func TestHostOptionalFailureContinuesAndConcurrentStopIsOnce(t *testing.T) {
	var starts, closes, notifications atomic.Int32
	var stageContext context.Context
	host, err := Start(context.Background(), []Stage{
		{Start: func(ctx context.Context) (io.Closer, error) {
			stageContext = ctx
			starts.Add(1)
			return testCloser(func() error { closes.Add(1); return nil }), nil
		}, OnUnavailable: func() { t.Error("successful stage reported unavailable") }},
		{Optional: true, Start: func(context.Context) (io.Closer, error) {
			starts.Add(1)
			return testCloser(func() error { closes.Add(1); return nil }), errors.New("PRIVATE_PROVIDER_RESPONSE")
		}, OnUnavailable: func() { notifications.Add(1) }},
		{Start: func(context.Context) (io.Closer, error) {
			starts.Add(1)
			return testCloser(func() error { closes.Add(1); return nil }), nil
		}},
	})
	if err != nil || starts.Load() != 3 || notifications.Load() != 1 || host.Context() != stageContext {
		t.Fatal("optional failure changed startup policy or shared context", err)
	}
	var callers sync.WaitGroup
	for i := 0; i < 20; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			host.RequestStop()
			if err := shutdownHostTest(t, host); err != nil {
				t.Error(err)
			}
		}()
	}
	callers.Wait()
	if closes.Load() != 3 || stageContext.Err() != context.Canceled {
		t.Fatal("shutdown duplicated cleanup or did not cancel requests")
	}
}

func TestHostBlockedCleanupCancelsFirstAndRetainsOneOwner(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseCleanup := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseCleanup()
	var closes atomic.Int32
	host, err := Start(context.Background(), []Stage{{Start: func(ctx context.Context) (io.Closer, error) {
		return testCloser(func() error {
			if ctx.Err() != context.Canceled {
				t.Error("cleanup began before request cancellation")
			}
			closes.Add(1)
			close(entered)
			<-release
			return nil
		}), nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := host.Shutdown(ctx); err != context.Canceled {
		t.Fatal("blocked cleanup reported completion")
	}
	waitHostTest(t, entered)
	if host.Context().Err() != context.Canceled {
		t.Fatal("slow cleanup blocked request cancellation")
	}
	for i := 0; i < 20; i++ {
		if host.Shutdown(ctx) != context.Canceled {
			t.Fatal("repeated stop fabricated completion")
		}
	}
	if closes.Load() != 1 {
		t.Fatal("repeated stop created duplicate cleanup workers")
	}
	releaseCleanup()
	if err := shutdownHostTest(t, host); err != nil {
		t.Fatal("real completion was not observable", err)
	}
}

func TestHostParentCancellationDuringStartupRetainsRootReason(t *testing.T) {
	for _, testCase := range []struct {
		name string
		err  error
	}{{"nil-error", nil}, {"cancellation-error", context.Canceled}, {"provider-error", errors.New("PRIVATE_PROVIDER_RESPONSE")}} {
		t.Run(testCase.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var closed, next, notifications atomic.Int32
			host, err := Start(ctx, []Stage{
				{Optional: true, Start: func(context.Context) (io.Closer, error) {
					cancel()
					return testCloser(func() error { closed.Add(1); return nil }), testCase.err
				}, OnUnavailable: func() { notifications.Add(1) }},
				{Start: func(context.Context) (io.Closer, error) { next.Add(1); return nil, nil }},
			})
			if err != context.Canceled || host == nil {
				t.Fatal("root cancellation became a provider fault or lost partial cleanup", err)
			}
			if err := shutdownHostTest(t, host); err != nil || closed.Load() != 1 || next.Load() != 0 || notifications.Load() != 0 {
				t.Fatal("cancelled startup leaked, advanced or reported optional failure", err)
			}
		})
	}
}

func TestHostParentCancellationStopsWithoutShutdownCall(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	closed := make(chan struct{})
	host, err := Start(ctx, []Stage{{Start: func(context.Context) (io.Closer, error) {
		return testCloser(func() error { close(closed); return nil }), nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	waitHostTest(t, closed)
	if err := shutdownHostTest(t, host); err != nil {
		t.Fatal(err)
	}
}

func TestHostCancellationWaitsForBlockedStartupBeforeCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release := make(chan struct{}), make(chan struct{})
	firstClosed := make(chan struct{})
	var releaseOnce sync.Once
	releaseStartup := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseStartup()
	var partialClosed, next atomic.Int32
	type result struct {
		host *Host
		err  error
	}
	returned := make(chan result, 1)
	go func() {
		host, err := Start(ctx, []Stage{
			{Start: func(context.Context) (io.Closer, error) {
				return testCloser(func() error { close(firstClosed); return nil }), nil
			}},
			{Start: func(stageContext context.Context) (io.Closer, error) {
				close(entered)
				<-stageContext.Done()
				<-release
				return testCloser(func() error { partialClosed.Add(1); return nil }), errors.New("PRIVATE_PROVIDER_RESPONSE")
			}},
			{Start: func(context.Context) (io.Closer, error) { next.Add(1); return nil, nil }},
		})
		returned <- result{host, err}
	}()
	waitHostTest(t, entered)
	cancel()
	select {
	case <-firstClosed:
		t.Fatal("cleanup read the owner list before blocked startup finished")
	case <-time.After(50 * time.Millisecond):
	}
	select {
	case <-returned:
		t.Fatal("startup returned while its stage was still blocked")
	default:
	}
	releaseStartup()
	select {
	case result := <-returned:
		if result.host == nil || result.err != context.Canceled {
			t.Fatal("blocked startup lost cancellation or cleanup ownership", result.err)
		}
		if err := shutdownHostTest(t, result.host); err != nil || partialClosed.Load() != 1 || next.Load() != 0 {
			t.Fatal("startup barrier lost the partial closer or started the next stage", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("released startup did not return")
	}
	waitHostTest(t, firstClosed)
}

func TestHostCloseFailureIsStaticAndDoesNotSkipOtherOwners(t *testing.T) {
	var closed atomic.Int32
	stage := Stage{Start: func(context.Context) (io.Closer, error) {
		return testCloser(func() error { closed.Add(1); return errors.New("PRIVATE_CLEANUP_DETAIL") }), nil
	}}
	host, err := Start(context.Background(), []Stage{stage, stage})
	if err != nil {
		t.Fatal(err)
	}
	if err := shutdownHostTest(t, host); err != ErrClose || closed.Load() != 2 {
		t.Fatal("cleanup did not retain the static error or drain the other owner", err)
	}
}

func TestHostNilShutdownContextDoesNotStopHost(t *testing.T) {
	var closed atomic.Int32
	host, err := Start(context.Background(), []Stage{{Start: func(context.Context) (io.Closer, error) {
		return testCloser(func() error { closed.Add(1); return nil }), nil
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if host.Shutdown(nil) != ErrClose || host.Context().Err() != nil || closed.Load() != 0 {
		t.Fatal("invalid shutdown changed an active host")
	}
	if err := shutdownHostTest(t, host); err != nil {
		t.Fatal(err)
	}
}
