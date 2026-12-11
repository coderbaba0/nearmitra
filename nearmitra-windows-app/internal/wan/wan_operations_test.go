package wan

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type wanOperationCall struct {
	name string
	call func(*WanService, context.Context) error
}

func wanOperationCalls() []wanOperationCall {
	return []wanOperationCall{
		{"generate", func(w *WanService, c context.Context) error { _, e := w.GeneratePairCodeContext(c); return e }},
		{"cancel", func(w *WanService, c context.Context) error { return w.CancelPairCodeContext(c) }},
		{"claim", func(w *WanService, c context.Context) error { _, e := w.ClaimPairCodeContext(c, "123456"); return e }},
		{"direct", func(w *WanService, c context.Context) error {
			_, e := w.SendDirectPairRequestContext(c, "peer", "Peer", "android", "fixture")
			return e
		}},
		{"respond", func(w *WanService, c context.Context) error {
			return w.RespondPairRequestContext(c, "request", "peer", "Peer", "android", "fixture", true)
		}},
		{"remove", func(w *WanService, c context.Context) error { return w.RemoveTrustedDeviceContext(c, "peer") }},
		{"create", func(w *WanService, c context.Context) error {
			_, e := w.CreateSignalingSessionContext(c, "session", "peer", map[string]interface{}{"type": "offer"})
			return e
		}},
		{"accept", func(w *WanService, c context.Context) error {
			return w.AcceptSignalingSessionContext(c, "session", map[string]interface{}{"type": "answer"})
		}},
		{"candidate", func(w *WanService, c context.Context) error {
			return w.AddIceCandidateContext(c, "session", "caller", map[string]interface{}{"candidate": "fixture"})
		}},
		{"get", func(w *WanService, c context.Context) error { _, e := w.GetSessionContext(c, "session"); return e }},
		{"incoming", func(w *WanService, c context.Context) error { _, e := w.GetIncomingSessionsContext(c); return e }},
		{"delete", func(w *WanService, c context.Context) error { return w.DeleteSessionContext(c, "session") }},
	}
}

func TestWANOperationPrecancelledAndNilAllAPIsPerformNoWork(t *testing.T) {
	for _, call := range wanOperationCalls() {
		t.Run(call.name, func(t *testing.T) {
			var requests atomic.Int32
			w, p, tr := wanFixture(t, false, func(*http.Request) (*http.Response, error) { requests.Add(1); return wanResponse("null"), nil })
			h, err := w.InitContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer wanStop(t, h)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := call.call(w, ctx); !errors.Is(err, context.Canceled) || !IsOperationCancellation(err) {
				t.Fatal("cancelled API", err)
			}
			if err := call.call(w, nil); err == nil {
				t.Fatal("nil context accepted")
			}
			if requests.Load() != 0 || len(p.saved) != 0 || tr.saves != 0 || w.activePairCode != nil || len(w.trustedDevices) != 0 || w.operations != 0 {
				t.Fatal("cancelled API admitted side effects")
			}
		})
	}
}

func TestWANOperationSavedOFFInventoryAndPayloads(t *testing.T) {
	for _, call := range wanOperationCalls() {
		if call.name == "generate" || call.name == "claim" || call.name == "direct" {
			continue
		}
		t.Run(call.name, func(t *testing.T) {
			var paths []string
			var bodies []map[string]interface{}
			w, p, tr := wanFixture(t, false, func(r *http.Request) (*http.Response, error) {
				paths = append(paths, r.Method+" "+r.URL.Path)
				if r.Body != nil {
					var b map[string]interface{}
					json.NewDecoder(r.Body).Decode(&b)
					bodies = append(bodies, b)
				}
				return wanResponse("null"), nil
			})
			h, err := w.InitContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer wanStop(t, h)
			w.activePairCode = &WanPairCode{Code: "123456"}
			if err := call.call(w, context.Background()); err != nil {
				t.Fatal(err)
			}
			if len(paths) == 0 || len(p.saved) != 0 || w.running {
				t.Fatal("OFF operation implicitly enabled WAN", paths, p.saved)
			}
			if call.name == "create" {
				if paths[0] != "PUT /sessions/session.json" || bodies[0]["callerId"] != "fixture-pc" || bodies[0]["receiverId"] != "peer" {
					t.Fatal("session source/route changed", paths, bodies)
				}
			}
			if call.name == "respond" {
				if !reflect.DeepEqual(paths, []string{"PATCH /pairRequests/fixture-pc/request.json", "PUT /trustedDevices/fixture-pc/peer.json", "PUT /trustedDevices/peer/fixture-pc.json"}) || tr.saves != 1 {
					t.Fatal("respond contract", paths, tr.saves)
				}
			}
			if call.name == "remove" {
				if !reflect.DeepEqual(paths, []string{"DELETE /trustedDevices/fixture-pc/peer.json", "DELETE /trustedDevices/peer/fixture-pc.json"}) || tr.saves != 1 {
					t.Fatal("remove contract", paths, tr.saves)
				}
			}
		})
	}
}

func TestWANOperationImplicitEnableAndPairAcceptanceUseOneSnapshot(t *testing.T) {
	for _, which := range []string{"generate", "claim", "direct"} {
		t.Run(which, func(t *testing.T) {
			now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
			var paths []string
			var payloads []map[string]interface{}
			w, p, tr := wanFixture(t, false, func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodGet && r.URL.Path == "/presence.json" {
					return nil, errors.New("fixture background refresh unavailable")
				}
				if strings.HasPrefix(r.URL.Path, "/presence") || strings.HasPrefix(r.URL.Path, "/public_presence") || r.URL.Path == "/trustedDevices/fixture-pc.json" {
					return wanResponse("null"), nil
				}
				paths = append(paths, r.Method+" "+r.URL.Path)
				if r.Body != nil {
					var body map[string]interface{}
					json.NewDecoder(r.Body).Decode(&body)
					payloads = append(payloads, body)
				}
				if r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/pairCodes/") {
					b, _ := json.Marshal(map[string]interface{}{"ownerDeviceId": "peer", "ownerDeviceName": "Peer", "platform": "android", "ownerPlatform": "android", "expiresAt": now.Add(time.Hour).UnixMilli()})
					return wanResponse(string(b)), nil
				}
				if r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/pairRequests/") {
					return wanResponse(`{"status":"accepted"}`), nil
				}
				return wanResponse("null"), nil
			})
			w.runtimePorts.now = func() time.Time { return now }
			w.runtimePorts.wait = func(ctx context.Context, d time.Duration) error { now = now.Add(d); return ctx.Err() }
			h, err := w.InitContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer wanStop(t, h)
			if which == "generate" {
				code, err := w.GeneratePairCodeContext(context.Background())
				if err != nil || code.OwnerDeviceID != "fixture-pc" || len(code.Code) != 6 || code.ExpiresAt-code.CreatedAt != 300000 {
					t.Fatal("code", code, err)
				}
			} else {
				var device *WanDevice
				if which == "claim" {
					device, err = w.ClaimPairCodeContext(context.Background(), "123456")
				} else {
					device, err = w.SendDirectPairRequestContext(context.Background(), "peer", "Peer", "android", "fixture")
				}
				if err != nil || device.ID != "peer" || !device.IsTrusted || tr.saves != 1 {
					t.Fatal("pair acceptance", device, err, tr.saves)
				}
			}
			if len(p.saved) != 1 || !p.saved[0].InternetModeEnabled || len(paths) == 0 {
				t.Fatal("implicit enable/pair path", p.saved, paths)
			}
		})
	}
}

func TestWANOperationCancellationDuringPollStopsAllLaterPhases(t *testing.T) {
	for _, which := range []string{"claim", "direct"} {
		t.Run(which, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var pairRequests atomic.Int32
			w, _, tr := wanFixture(t, false, func(r *http.Request) (*http.Response, error) {
				if strings.HasPrefix(r.URL.Path, "/pairCodes/") {
					return wanResponse(`{"ownerDeviceId":"peer","expiresAt":9999999999999}`), nil
				}
				if strings.HasPrefix(r.URL.Path, "/pairRequests/") {
					pairRequests.Add(1)
				}
				return wanResponse("null"), nil
			})
			w.runtimePorts.wait = func(context.Context, time.Duration) error { cancel(); return nil }
			h, err := w.InitContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer wanStop(t, h)
			if which == "claim" {
				_, err = w.ClaimPairCodeContext(ctx, "123456")
			} else {
				_, err = w.SendDirectPairRequestContext(ctx, "peer", "Peer", "android", "")
			}
			if !errors.Is(err, context.Canceled) || pairRequests.Load() != 1 || tr.saves != 0 || len(w.trustedDevices) != 0 {
				t.Fatal("canceled wait caused later request/trust", err, pairRequests.Load(), tr.saves)
			}
		})
	}
}

func TestWANOperationCallerAndRootCancellationRejectLateSession(t *testing.T) {
	for _, which := range []string{"caller", "root"} {
		t.Run(which, func(t *testing.T) {
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			w, _, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
				close(entered)
				<-release
				return wanResponse(`{"status":"accepted"}`), nil
			})
			h, err := w.InitContext(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { unblock(); wanStop(t, h) }()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				data, e := w.GetSessionContext(ctx, "session")
				if data != nil {
					t.Error("cancelled session accepted")
				}
				done <- e
			}()
			wanWait(t, entered)
			if which == "caller" {
				cancel()
			} else {
				wanPending(t, h)
			}
			select {
			case <-done:
				t.Fatal("uncooperative HTTP detached")
			case <-time.After(15 * time.Millisecond):
			}
			unblock()
			if err := wanWait(t, done); !errors.Is(err, context.Canceled) || !IsOperationCancellation(err) {
				t.Fatal("late response", err)
			}
		})
	}
}

func TestWANOperationMetadataTimeoutIsDifferentFromRequestCancellation(t *testing.T) {
	w, _, _ := wanFixture(t, false, func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded })
	h, err := w.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	_, err = w.GetSessionContext(context.Background(), "session")
	if !errors.Is(err, context.DeadlineExceeded) || IsOperationCancellation(err) {
		t.Fatal("provider deadline was misclassified", err)
	}
	if data, err := w.GetIncomingSessionsContext(context.Background()); err != nil || len(data) != 0 {
		t.Fatal("ordinary incoming error masking changed", data, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = w.GetSessionContext(ctx, "session")
	if !IsOperationCancellation(err) {
		t.Fatal("actual request cancellation lost")
	}
}

func TestWANOperationNoNewBackendPhaseAfterContextCancelledOnBodyClose(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var requests atomic.Int32
	w, _, tr := wanFixture(t, false, func(*http.Request) (*http.Response, error) {
		requests.Add(1)
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: &wanOpCloseBody{Reader: strings.NewReader("null"), close: func() error { cancel(); return nil }}}, nil
	})
	h, err := w.InitContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer wanStop(t, h)
	err = w.RespondPairRequestContext(ctx, "request", "peer", "Peer", "android", "", true)
	if !errors.Is(err, context.Canceled) || requests.Load() != 1 || tr.saves != 0 {
		t.Fatal("post-close phase admitted", err, requests.Load(), tr.saves)
	}
}

type wanOpCloseBody struct {
	io.Reader
	close func() error
}

func (b *wanOpCloseBody) Close() error { return b.close() }
