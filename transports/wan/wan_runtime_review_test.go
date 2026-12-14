package wan

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type wanReviewPreferences struct {
	load func() (WanConfig, bool, error)
	save func(WanConfig) error
}

func (p wanReviewPreferences) Load() (WanConfig, bool, error) { return p.load() }
func (p wanReviewPreferences) Save(cfg WanConfig) error       { return p.save(cfg) }

func wanReviewJoin(t *testing.T, h *Runtime, want error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := h.Shutdown(ctx); !errors.Is(err, want) {
		t.Error("review fixture did not finish with its retained result", err)
	}
}

func TestWANRuntimeReviewNativePreferenceWorkRetainsRootOwner(t *testing.T) {
	for _, phase := range []string{"initial-load", "start-save"} {
		t.Run(phase, func(t *testing.T) {
			var requests atomic.Int32
			ws, prefs, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
				requests.Add(1)
				return wanResponse("null"), nil
			})
			entered, release := make(chan struct{}), make(chan struct{})
			var releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			parent, cancel := context.WithCancel(context.Background())
			var h *Runtime
			finished := make(chan struct{})
			result := make(chan error, 1)
			defer func() {
				cancel()
				unblock()
				wanWait(t, finished)
				if h == nil {
					ws.lifeMu.Lock()
					h = ws.owner
					ws.lifeMu.Unlock()
				}
				wanReviewJoin(t, h, nil)
			}()
			if phase == "initial-load" {
				ws.preferences = wanReviewPreferences{
					load: func() (WanConfig, bool, error) { close(entered); <-release; return prefs.config, true, nil },
					save: func(WanConfig) error { return nil },
				}
				go func() {
					defer close(finished)
					_, err := ws.InitContext(parent)
					result <- err
				}()
				wanWait(t, entered)
				ws.lifeMu.Lock()
				h = ws.owner
				ws.lifeMu.Unlock()
			} else {
				var err error
				h, err = ws.InitContext(parent)
				if err != nil {
					close(finished)
					t.Fatal(err)
				}
				ws.preferences = wanReviewPreferences{
					load: func() (WanConfig, bool, error) { return prefs.config, true, nil },
					save: func(WanConfig) error { close(entered); <-release; return nil },
				}
				go func() { defer close(finished); result <- ws.Start() }()
				wanWait(t, entered)
			}
			if h == nil {
				t.Fatal("native work lost its root owner")
			}
			wanPending(t, h)
			if err := ws.Start(); err != errWANStopped {
				t.Fatal("canceled root admitted a successor", err)
			}
			if requests.Load() != 0 {
				t.Fatal("unreturned native preference work reached backend")
			}
			unblock()
			err := wanWait(t, result)
			if phase == "initial-load" && !errors.Is(err, context.Canceled) || phase == "start-save" && err != errWANStopped {
				t.Fatal("canceled native work returned an accepted startup", err)
			}
			wanWait(t, finished)
			wanReviewJoin(t, h, nil)
			if requests.Load() != 0 {
				t.Fatal("late native result started backend work or cleanup")
			}
		})
	}
}

type wanReviewClosingBody struct {
	io.Reader
	close func() error
}

func (b wanReviewClosingBody) Close() error { return b.close() }

func TestWANRuntimeReviewOfflineBodyClosePanicRetainsStaticFault(t *testing.T) {
	var closes atomic.Int32
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		response := wanResponse("null")
		if r.Method == http.MethodPatch {
			response.Body = wanReviewClosingBody{Reader: strings.NewReader("null"), close: func() error { closes.Add(1); panic("PRIVATE offline cleanup fixture") }}
		}
		return response, nil
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanReviewJoin(t, h, errWANFault)
	wanReviewJoin(t, h, errWANFault)
	if closes.Load() != 1 {
		t.Fatal("native cleanup fault not retained exactly once")
	}
	if err := h.Shutdown(context.Background()); err != errWANFault || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("cleanup panic lost or leaked its static fault", err)
	}
}

func TestWANRuntimeReviewActionFaultCancelsBeforeBlockedTickerCleanup(t *testing.T) {
	type tickSlot struct {
		interval time.Duration
		ch       chan time.Time
	}
	slots := make(chan tickSlot, 4)
	panicked, stopEntered, stopRelease := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var panicOnce, stopOnce, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(stopRelease) }) }
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "/pairRequests/") {
			panicOnce.Do(func() { close(panicked) })
			panic("PRIVATE incoming fixture")
		}
		return wanResponse("null"), nil
	})
	ws.runtimePorts.ticks = func(interval time.Duration) (<-chan time.Time, func()) {
		ch := make(chan time.Time, 1)
		slots <- tickSlot{interval, ch}
		return ch, func() {
			if interval == 3*time.Second {
				stopOnce.Do(func() { close(stopEntered) })
				<-stopRelease
			}
		}
	}
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); wanReviewJoin(t, h, errWANFault) }()
	var ready []tickSlot
	for i := 0; i < 4; i++ {
		ready = append(ready, wanWait(t, slots))
	}
	r := ws.activeRun.Load()
	for _, slot := range ready {
		if slot.interval == 3*time.Second {
			slot.ch <- time.Time{}
		}
	}
	wanWait(t, panicked)
	wanWait(t, stopEntered)
	select {
	case <-r.ctx.Done():
	case <-time.After(15 * time.Millisecond):
		t.Fatal("action fault left other admission live behind native ticker cleanup")
	}
	wanPending(t, h)
	unblock()
	wanReviewJoin(t, h, errWANFault)
}

func TestWANRuntimeReviewTrustFallbackReleasesStateAndRejectsLateResult(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var enteredOnce, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	ws, _, trust := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/trustedDevices/fixture-pc.json":
			return wanResponse(`{"late-peer":{"deviceName":"late fixture","platform":"android"}}`), nil
		case "/presence.json", "/public_presence.json":
			return wanResponse(`{}`), nil
		case "/presence/late-peer.json":
			enteredOnce.Do(func() { close(entered) })
			<-release // Deliberately ignores cancellation until the fixture releases.
			return wanResponse(`{"online":true,"platform":"android","deviceName":"late fixture"}`), nil
		default:
			return wanResponse("null"), nil
		}
	})
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); wanReviewJoin(t, h, nil) }()
	wanWait(t, entered)
	deadline := time.Now().Add(time.Second)
	for !ws.mu.TryLock() {
		if time.Now().After(deadline) {
			t.Fatal("fallback HTTP retained the WAN state mutex")
		}
		time.Sleep(time.Millisecond)
	}
	ws.mu.Unlock()
	wanPending(t, h)
	unblock()
	wanReviewJoin(t, h, nil)
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if len(ws.trustedDevices) != 0 || trust.saves != 0 {
		t.Fatal("late fallback mutated trust or started durable publication")
	}
}

func TestWANRuntimeReviewLatePublicResultCannotReplaceCache(t *testing.T) {
	ready := make(chan struct{}, 4)
	entered, release := make(chan struct{}), make(chan struct{})
	var armed atomic.Bool
	var enteredOnce, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	ws, _, _ := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
		if armed.Load() && r.Method == http.MethodGet && r.URL.Path == "/public_presence.json" {
			enteredOnce.Do(func() { close(entered) })
			<-release
			return wanResponse(`{"late-peer":{"online":true,"platform":"android"}}`), nil
		}
		return wanResponse("null"), nil
	})
	ws.runtimePorts.ticks = func(time.Duration) (<-chan time.Time, func()) {
		ready <- struct{}{}
		return make(chan time.Time), func() {}
	}
	h, err := ws.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	finished := make(chan struct{})
	called := false
	defer func() {
		unblock()
		wanReviewJoin(t, h, nil)
		if called {
			wanWait(t, finished)
		}
	}()
	for i := 0; i < 4; i++ {
		wanWait(t, ready)
	}
	ws.mu.Lock()
	ws.config.DiscoveryMode = ModePublicRadar
	ws.mu.Unlock()
	armed.Store(true)
	called = true
	go func() { defer close(finished); ws.sweepPublicPresence() }()
	wanWait(t, entered)
	wanPending(t, h)
	unblock()
	wanWait(t, finished)
	wanReviewJoin(t, h, nil)
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if len(ws.publicDevices) != 0 {
		t.Fatal("old public response replaced stopped cache")
	}
}

func TestWANRuntimeReviewOlderTrustPollCannotUndoLocalRemoval(t *testing.T) {
	for _, phase := range []string{"trusted-map", "fallback"} {
		t.Run(phase, func(t *testing.T) {
			const peerID = "local-only-review-peer"
			entered, release := make(chan struct{}), make(chan struct{})
			var enteredOnce, releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(release) }) }
			ready := make(chan struct{}, 4)
			var deletes atomic.Int32
			var oldGrantRead atomic.Bool
			ws, _, trust := wanFixture(t, true, func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodDelete {
					if strings.Contains(r.URL.Path, "/trustedDevices/") {
						deletes.Add(1)
					}
					return wanResponse("null"), nil
				}
				switch r.URL.Path {
				case "/trustedDevices/fixture-pc.json":
					if phase == "trusted-map" && oldGrantRead.CompareAndSwap(false, true) {
						enteredOnce.Do(func() { close(entered) })
						<-release
						// This one response was observed before deletion. Later
						// reads return null after the acknowledged backend removal.
						return wanResponse(`{"local-only-review-peer":{"deviceName":"older backend observation","platform":"android"}}`), nil
					}
					// No backend grant exists in the fallback case; only the older
					// local snapshot can reintroduce that peer.
					return wanResponse("null"), nil
				case "/presence.json", "/public_presence.json":
					return wanResponse(`{}`), nil
				case "/presence/" + peerID + ".json":
					if phase == "fallback" {
						enteredOnce.Do(func() { close(entered) })
						<-release
					}
					return wanResponse(`{"online":true,"platform":"android","deviceName":"older local observation"}`), nil
				default:
					return wanResponse("null"), nil
				}
			})
			trust.list = []*WanDevice{{ID: peerID, Name: "saved local peer", Platform: "android", IsTrusted: true}}
			ws.runtimePorts.ticks = func(time.Duration) (<-chan time.Time, func()) {
				ready <- struct{}{}
				return make(chan time.Time), func() {}
			}
			h, err := ws.InitContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { unblock(); wanReviewJoin(t, h, nil) }()
			wanWait(t, entered)
			ws.RemoveTrustedDevice(peerID)
			ws.mu.RLock()
			removed := ws.trustedDevices[peerID] == nil
			ws.mu.RUnlock()
			if !removed || trust.saves != 1 || deletes.Load() != 2 {
				t.Fatal("explicit local removal did not finish before old poll was released")
			}
			unblock()
			for i := 0; i < 4; i++ {
				wanWait(t, ready) // Initial trust action finished before its ticker is created.
			}
			ws.mu.RLock()
			reimported := ws.trustedDevices[peerID] != nil
			ws.mu.RUnlock()
			if reimported || trust.saves != 1 {
				t.Fatal("older in-flight local observation undid removal or saved new trust", reimported, trust.saves)
			}
		})
	}
}
