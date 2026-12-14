package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/transports/wan"
)

type wanRequestFake struct {
	call   func(context.Context, string, []interface{}) error
	health func() (string, string)
}

func (f *wanRequestFake) invoke(c context.Context, n string, a ...interface{}) error {
	if f.call != nil {
		return f.call(c, n, a)
	}
	return nil
}
func (f *wanRequestFake) GeneratePairCodeContext(c context.Context) (*wan.WanPairCode, error) {
	return &wan.WanPairCode{Code: "123456"}, f.invoke(c, "generate")
}
func (f *wanRequestFake) CancelPairCodeContext(c context.Context) error { return f.invoke(c, "cancel") }
func (f *wanRequestFake) ClaimPairCodeContext(c context.Context, s string) (*wan.WanDevice, error) {
	return &wan.WanDevice{ID: "peer"}, f.invoke(c, "claim", s)
}
func (f *wanRequestFake) SendDirectPairRequestContext(c context.Context, a, b, d, e string) (*wan.WanDevice, error) {
	return &wan.WanDevice{ID: "peer"}, f.invoke(c, "direct", a, b, d, e)
}
func (f *wanRequestFake) RespondPairRequestContext(c context.Context, a, b, d, e, g string, v bool) error {
	return f.invoke(c, "respond", a, b, d, e, g, v)
}
func (f *wanRequestFake) RemoveTrustedDeviceContext(c context.Context, s string) error {
	return f.invoke(c, "remove", s)
}
func (f *wanRequestFake) CreateSignalingSessionContext(c context.Context, a, b string, m map[string]interface{}) (string, error) {
	return "s-fixture", f.invoke(c, "create", a, b, m)
}
func (f *wanRequestFake) AcceptSignalingSessionContext(c context.Context, s string, m map[string]interface{}) error {
	return f.invoke(c, "accept", s, m)
}
func (f *wanRequestFake) AddIceCandidateContext(c context.Context, a, b string, m map[string]interface{}) error {
	return f.invoke(c, "candidate", a, b, m)
}
func (f *wanRequestFake) GetSessionContext(c context.Context, s string) (map[string]interface{}, error) {
	return map[string]interface{}{"status": "calling"}, f.invoke(c, "get", s)
}
func (f *wanRequestFake) GetIncomingSessionsContext(c context.Context) ([]map[string]interface{}, error) {
	return []map[string]interface{}{}, f.invoke(c, "incoming")
}
func (f *wanRequestFake) DeleteSessionContext(c context.Context, s string) error {
	return f.invoke(c, "delete", s)
}
func (f *wanRequestFake) TrustedStorageHealth() (string, string) {
	if f.health != nil {
		return f.health()
	}
	return "", ""
}

type wanHandlerCase struct {
	name, body, url string
	handler         func(*HTTPServer, http.ResponseWriter, *http.Request)
	args            []interface{}
	success         map[string]interface{}
}

func wanHandlerCases() []wanHandlerCase {
	return []wanHandlerCase{
		{"generate", "", "/", (*HTTPServer).handleWanPairCodeGenerate, nil, nil},
		{"cancel", "", "/", (*HTTPServer).handleWanPairCodeCancel, nil, map[string]interface{}{"status": "cancelled"}},
		{"claim", `{"code":"123456"}`, "/", (*HTTPServer).handleWanPairCodeClaim, []interface{}{"123456"}, nil},
		{"direct", `{"target_device_id":"peer","target_name":"Peer","target_platform":"android","target_avatar":"fixture"}`, "/", (*HTTPServer).handleWanRequestSend, []interface{}{"peer", "Peer", "android", "fixture"}, nil},
		{"respond", `{"request_id":"req","from_device_id":"peer","from_device_name":"Peer","from_platform":"android","from_avatar":"fixture","accept":true}`, "/", (*HTTPServer).handleWanRequestRespond, []interface{}{"req", "peer", "Peer", "android", "fixture", true}, map[string]interface{}{"status": "success"}},
		{"remove", `{"device_id":"peer"}`, "/", (*HTTPServer).handleWanTrustedRemove, []interface{}{"peer"}, map[string]interface{}{"status": "removed"}},
		{"create", `{"session_id":"s-fixture","receiver_id":"peer","offer":{"type":"offer"}}`, "/", (*HTTPServer).handleWanSessionCreate, []interface{}{"s-fixture", "peer", map[string]interface{}{"type": "offer"}}, map[string]interface{}{"session_id": "s-fixture"}},
		{"accept", `{"session_id":"s-fixture","answer":{"type":"answer"}}`, "/", (*HTTPServer).handleWanSessionAccept, []interface{}{"s-fixture", map[string]interface{}{"type": "answer"}}, map[string]interface{}{"status": "accepted"}},
		{"candidate", `{"session_id":"s-fixture","role":"caller","candidate":{"candidate":"fixture"}}`, "/", (*HTTPServer).handleWanSessionCandidate, []interface{}{"s-fixture", "caller", map[string]interface{}{"candidate": "fixture"}}, map[string]interface{}{"status": "candidate_added"}},
		{"get", "", "/?id=s-fixture", (*HTTPServer).handleWanSessionGet, []interface{}{"s-fixture"}, map[string]interface{}{"status": "calling"}},
		{"incoming", "", "/", (*HTTPServer).handleWanSessionIncoming, nil, nil},
		{"delete", `{"session_id":"s-fixture"}`, "/", (*HTTPServer).handleWanSessionDelete, []interface{}{"s-fixture"}, map[string]interface{}{"status": "deleted"}},
	}
}

func TestWANOperationHandlersForwardActualContextAndArguments(t *testing.T) {
	for _, tc := range wanHandlerCases() {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			hs := &HTTPServer{wanRequests: &wanRequestFake{call: func(c context.Context, name string, args []interface{}) error {
				calls++
				if c != ctx || name != tc.name || !reflect.DeepEqual(args, tc.args) {
					t.Error("request context/selection arguments changed", name, args)
				}
				return nil
			}}}
			r := httptest.NewRequest("POST", tc.url, strings.NewReader(tc.body)).WithContext(ctx)
			w := httptest.NewRecorder()
			tc.handler(hs, w, r)
			if calls != 1 || w.Code != 200 {
				t.Fatal("handler contract", calls, w.Code, w.Body.String())
			}
			if tc.success != nil {
				var got map[string]interface{}
				if json.Unmarshal(w.Body.Bytes(), &got) != nil || !reflect.DeepEqual(got, tc.success) {
					t.Fatal("legacy response changed", w.Body.String())
				}
			}
		})
	}
}

func TestWANOperationHandlersDoNotPublishAfterCancellation(t *testing.T) {
	for _, tc := range wanHandlerCases() {
		for _, when := range []string{"before", "during"} {
			t.Run(tc.name+"/"+when, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if when == "before" {
					cancel()
				}
				calls, health := 0, 0
				hs := &HTTPServer{wanRequests: &wanRequestFake{call: func(context.Context, string, []interface{}) error { calls++; cancel(); return context.Canceled }, health: func() (string, string) { health++; return "fixture health", "" }}}
				w := httptest.NewRecorder()
				tc.handler(hs, w, httptest.NewRequest("POST", tc.url, strings.NewReader(tc.body)).WithContext(ctx))
				want := 1
				if when == "before" {
					want = 0
				}
				if calls != want || health != 0 || w.Body.Len() != 0 {
					t.Fatal("cancelled handler did work or published", calls, health, w.Body.String())
				}
			})
		}
	}
}

func TestWANOperationHandlerRechecksCancellationAfterHealthRead(t *testing.T) {
	for _, tc := range wanHandlerCases() {
		if tc.name != "claim" && tc.name != "direct" && tc.name != "respond" && tc.name != "remove" {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			health := 0
			hs := &HTTPServer{wanRequests: &wanRequestFake{health: func() (string, string) { health++; cancel(); return "fixture warning", "" }}}
			w := httptest.NewRecorder()
			tc.handler(hs, w, httptest.NewRequest("POST", tc.url, strings.NewReader(tc.body)).WithContext(ctx))
			if health != 1 || w.Body.Len() != 0 {
				t.Fatal("late success after health lock wait", health, w.Body.String())
			}
		})
	}
}

func TestWANOperationHandlersPreserveOrdinaryErrorsAndBestEffortActions(t *testing.T) {
	for _, tc := range wanHandlerCases() {
		t.Run(tc.name, func(t *testing.T) {
			hs := &HTTPServer{wanRequests: &wanRequestFake{call: func(context.Context, string, []interface{}) error { return errors.New("fixture backend failure") }}}
			w := httptest.NewRecorder()
			tc.handler(hs, w, httptest.NewRequest("POST", tc.url, strings.NewReader(tc.body)))
			want := 400
			if tc.name == "generate" {
				want = 500
			}
			if tc.name == "cancel" || tc.name == "remove" || tc.name == "delete" {
				want = 200
			}
			if w.Code != want || w.Body.Len() == 0 {
				t.Fatal("ordinary error/status changed", w.Code, w.Body.String())
			}
		})
	}
}
