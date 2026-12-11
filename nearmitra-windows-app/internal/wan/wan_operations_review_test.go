package wan

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWANOperationsReviewOFFCallFencesNewStart(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	ws, prefs, _ := wanFixture(t, false, func(r *http.Request) (*http.Response, error) {
		if strings.HasPrefix(r.URL.Path, "/sessions/") {
			close(entered)
			<-release
			return wanResponse(`{"fixture":true}`), nil
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	done := make(chan struct{})
	defer func() { unblock(); wanReviewJoin(t, h, nil); wanWait(t, done) }()
	go func() {
		defer close(done)
		_, err := ws.GetSessionContext(context.Background(), "off-fixture")
		finished <- err
	}()
	wanWait(t, entered)
	if err := ws.Start(); !errors.Is(err, errWANBusy) || len(prefs.saved) != 0 {
		t.Fatal("OFF operation permitted a new enable or preference write", err)
	}
	unblock()
	if err := wanWait(t, finished); err != nil {
		t.Fatal(err)
	}
	if err := ws.Start(); err != nil {
		t.Fatal("drained OFF operation kept enable blocked", err)
	}
	wanReviewJoin(t, h, nil)
}

func TestWANOperationsReviewSixteenPendingCallsRejectSeventeenthBeforeStart(t *testing.T) {
	entered, release := make(chan struct{}, maxWANOperations), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	var requests atomic.Int32
	ws, prefs, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		entered <- struct{}{}
		<-release
		return wanResponse(`{"fixture":true}`), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, maxWANOperations)
	var calls sync.WaitGroup
	defer func() { unblock(); calls.Wait(); wanReviewJoin(t, h, nil) }()
	for i := 0; i < maxWANOperations; i++ {
		calls.Add(1)
		go func() {
			defer calls.Done()
			_, err := ws.GetSessionContext(context.Background(), "capacity")
			results <- err
		}()
	}
	for i := 0; i < maxWANOperations; i++ {
		wanWait(t, entered)
	}
	if code, err := ws.GeneratePairCodeContext(context.Background()); code != nil || !errors.Is(err, errWANOperationsFull) || !IsOperationBusy(err) {
		t.Fatal("seventeenth operation was accepted", err)
	}
	if requests.Load() != maxWANOperations || len(prefs.saved) != 0 {
		t.Fatal("rejected implicit Start reached preferences or backend")
	}
	wanPending(t, h)
	unblock()
	for i := 0; i < maxWANOperations; i++ {
		if err := wanWait(t, results); !IsOperationCancellation(err) || !errors.Is(err, context.Canceled) {
			t.Fatal("late capacity result accepted", err)
		}
	}
	calls.Wait()
	wanReviewJoin(t, h, nil)
	ws.lifeMu.Lock()
	defer ws.lifeMu.Unlock()
	if ws.operations != 0 || ws.offOperations != 0 {
		t.Fatal("drained operations retained admission")
	}
}

func TestWANOperationsReviewCancelledNativeStartRetainsEstablishedPreference(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	var requests atomic.Int32
	var establishedON atomic.Bool
	ws, prefs, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ws.preferences = wanReviewPreferences{
		load: func() (WanConfig, bool, error) { return prefs.config, true, nil },
		save: func(cfg WanConfig) error {
			close(entered)
			<-release
			establishedON.Store(cfg.InternetModeEnabled)
			return nil
		},
	}
	caller, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	done := make(chan struct{})
	defer func() { cancel(); unblock(); wanWait(t, done); wanReviewJoin(t, h, nil) }()
	go func() { defer close(done); _, err := ws.GeneratePairCodeContext(caller); finished <- err }()
	wanWait(t, entered)
	cancel()
	select {
	case <-finished:
		t.Fatal("native preference work detached on caller cancellation")
	case <-time.After(15 * time.Millisecond):
	}
	wanPending(t, h)
	unblock()
	if err := wanWait(t, finished); !IsOperationCancellation(err) || !errors.Is(err, context.Canceled) {
		t.Fatal("canceled native Start accepted", err)
	}
	wanReviewJoin(t, h, nil)
	if !establishedON.Load() || requests.Load() != 0 || ws.activePairCode != nil {
		t.Fatal("established preference was rolled back or later pairing work started")
	}
}

func TestWANOperationsReviewNativeBodyCloseRemainsOwned(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	ws, _, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
		response := wanResponse(`{"fixture":true}`)
		response.Body = wanReviewClosingBody{Reader: strings.NewReader(`{"fixture":true}`), close: func() error { close(entered); <-release; return nil }}
		return response, nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	done := make(chan struct{})
	defer func() { unblock(); wanWait(t, done); wanReviewJoin(t, h, nil) }()
	go func() {
		defer close(done)
		_, err := ws.GetSessionContext(context.Background(), "close-fixture")
		finished <- err
	}()
	wanWait(t, entered)
	wanPending(t, h)
	unblock()
	if err := wanWait(t, finished); !IsOperationCancellation(err) {
		t.Fatal("late native Close accepted a result", err)
	}
	wanReviewJoin(t, h, nil)
}

func TestWANOperationsReviewOlderRespondCannotUndoLocalRemoval(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var enterOnce, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	ws, _, trust := wanFixture(t, false, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/trustedDevices/") {
			enterOnce.Do(func() { close(entered) })
			<-release
		}
		return wanResponse("null"), nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan error, 1)
	done := make(chan struct{})
	defer func() { unblock(); wanWait(t, done); wanReviewJoin(t, h, nil) }()
	go func() {
		defer close(done)
		finished <- ws.RespondPairRequestContext(context.Background(), "request", "peer", "Fixture peer", "android", "fixture", true)
	}()
	wanWait(t, entered)
	if err := ws.RemoveTrustedDeviceContext(context.Background(), "peer"); err != nil {
		t.Fatal(err)
	}
	unblock()
	if err := wanWait(t, finished); !errors.Is(err, errWANOperationChanged) {
		t.Fatal("older response accepted local trust after removal", err)
	}
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if ws.trustedDevices["peer"] != nil || trust.saves != 1 {
		t.Fatal("older response restored or saved removed local trust")
	}
}

type wanOperationsReviewPanicContext struct{ context.Context }

func (wanOperationsReviewPanicContext) Done() <-chan struct{} {
	panic("PRIVATE context constructor fixture")
}

func TestWANOperationsReviewConstructorPanicReleasesAdmission(t *testing.T) {
	ws, _, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) { return wanResponse("null"), nil })
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanReviewJoin(t, h, nil)
	func() {
		defer func() { _ = recover() }()
		op, _ := ws.beginOperation(wanOperationsReviewPanicContext{context.Background()}, false)
		if op != nil {
			op.close()
		}
	}()
	ws.lifeMu.Lock()
	operations, off := ws.operations, ws.offOperations
	ws.lifeMu.Unlock()
	if operations != 0 || off != 0 {
		t.Fatal("constructor panic stranded root operation ownership")
	}
	wanReviewJoin(t, h, nil)
}

func TestWANOperationsReviewPublicStartRejectsUnreadyInitialization(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	var requests atomic.Int32
	ws, prefs, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return wanResponse("null"), nil
	})
	ws.preferences = wanReviewPreferences{
		load: func() (WanConfig, bool, error) { close(entered); <-release; return prefs.config, true, nil },
		save: func(WanConfig) error { return nil },
	}
	parent, cancel := context.WithCancel(context.Background())
	initialized := make(chan struct{})
	go func() { defer close(initialized); _, _ = ws.InitContext(parent) }()
	var h *Runtime
	started := make(chan error, 1)
	startFinished := make(chan struct{})
	called := false
	defer func() {
		cancel()
		unblock()
		wanWait(t, initialized)
		if called {
			wanWait(t, startFinished)
		}
		if h == nil {
			ws.lifeMu.Lock()
			h = ws.owner
			ws.lifeMu.Unlock()
		}
		wanReviewJoin(t, h, nil)
	}()
	wanWait(t, entered)
	ws.lifeMu.Lock()
	h = ws.owner
	ws.lifeMu.Unlock()
	called = true
	go func() { defer close(startFinished); started <- ws.Start() }()
	select {
	case err := <-started:
		if !errors.Is(err, errWANBusy) {
			t.Fatal("unready initialization returned an admitted startup", err)
		}
	case <-time.After(time.Second):
		t.Fatal("public Start waited behind native initialization before its readiness gate")
	}
	if requests.Load() != 0 {
		t.Fatal("unready public Start reached backend")
	}
}
