package ui

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"nearmitra-windows-app/platform/windows/config"
)

func TestOutgoingControlHandlersSuppressCancelledDispatch(t *testing.T) {
	for _, kind := range []string{"signal", "remote"} {
		t.Run(kind, func(t *testing.T) {
			hs := &HTTPServer{}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			r := httptest.NewRequest("POST", "/api/cctv/signal", strings.NewReader(`{"target_ip":"192.0.2.17","type":"stream_offer","action":"flip"}`)).WithContext(ctx)
			w := httptest.NewRecorder()
			calls := 0
			if kind == "signal" {
				hs.handleCCTVSignalWithSender(w, r, func(string, map[string]interface{}) error { calls++; return nil })
			} else {
				hs.handleCCTVRemoteCtrlWithSender(w, r, func(string, string, interface{}) error { calls++; return nil })
			}
			if calls != 0 || w.Body.Len() != 0 {
				t.Fatal("cancelled control dispatched or published")
			}
		})
	}
}

func TestOutgoingControlHandlersSuppressLateProviderResult(t *testing.T) {
	if isolateMediaAuditConfig(t) {
		return
	}
	for _, kind := range []string{"signal", "remote"} {
		for _, failure := range []bool{false, true} {
			t.Run(kind+map[bool]string{true: "/failure", false: "/success"}[failure], func(t *testing.T) {
				hs := &HTTPServer{cfgMgr: config.Get()}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				r := httptest.NewRequest("POST", "/api/cctv/signal", strings.NewReader(`{"target_ip":"192.0.2.17","type":"wireless_audio_request","action":"flip"}`)).WithContext(ctx)
				w := httptest.NewRecorder()
				calls := 0
				provider := func() error {
					calls++
					cancel()
					if failure {
						return errors.New("late private result")
					}
					return nil
				}
				if kind == "signal" {
					hs.handleCCTVSignalWithSender(w, r, func(string, map[string]interface{}) error { return provider() })
				} else {
					hs.handleCCTVRemoteCtrlWithSender(w, r, func(string, string, interface{}) error { return provider() })
				}
				if calls != 1 || w.Body.Len() != 0 || len(hs.logs) != 0 {
					t.Fatal("cancelled late control published success/error/log", calls, w.Body.String(), hs.logs)
				}
			})
		}
	}
}
