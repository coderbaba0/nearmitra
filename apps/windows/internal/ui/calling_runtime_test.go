package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nearmitra-windows-app/providers/calling"
)

func TestCallRuntimeHandlersSuppressCancelledDispatchAndLateResult(t *testing.T) {
	for _, action := range []string{"invite", "answer", "decline", "end"} {
		for _, moment := range []string{"before", "success", "failure"} {
			t.Run(action+"/"+moment, func(t *testing.T) {
				hs := &HTTPServer{signaling: &calling.CallState{PeerIP: "192.0.2.1"}}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if moment == "before" {
					cancel()
				}
				r := httptest.NewRequest(http.MethodPost, "/api/call/"+action, strings.NewReader(`{"target_ip":"192.0.2.1"}`)).WithContext(ctx)
				w := httptest.NewRecorder()
				calls := 0
				provider := func() error {
					calls++
					cancel()
					if moment == "failure" {
						return errors.New("late result must not be published")
					}
					return nil
				}
				switch action {
				case "invite":
					hs.handleCallInviteWithProvider(w, r, func(string, string, string, bool) error { return provider() })
				case "answer":
					hs.handleCallAnswerWithProvider(w, r, provider)
				case "decline":
					hs.handleCallDeclineWithProvider(w, r, provider)
				case "end":
					hs.handleVoiceEndWithProvider(w, r, provider)
				}
				want := 1
				if moment == "before" {
					want = 0
				}
				if calls != want || w.Body.Len() != 0 {
					t.Fatalf("cancelled request calls=%d want=%d body=%q", calls, want, w.Body.String())
				}
			})
		}
	}
}

func TestCallRuntimeActualVoiceHandlersKeepCancelledState(t *testing.T) {
	for _, action := range []string{"ptt", "mute"} {
		t.Run(action, func(t *testing.T) {
			cs := &calling.CallState{}
			callbacks := 0
			cs.OnStateChange = func() { callbacks++ }
			hs := &HTTPServer{signaling: cs}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			r := httptest.NewRequest(http.MethodPost, "/api/voice/"+action, strings.NewReader(`{"active":true}`)).WithContext(ctx)
			w := httptest.NewRecorder()
			if action == "ptt" {
				hs.handleVoicePTT(w, r)
			} else {
				hs.handleVoiceMute(w, r)
			}
			if cs.PTTActive || cs.Muted || callbacks != 0 || w.Body.Len() != 0 {
				t.Fatalf("cancelled voice control mutated state or emitted response: %+v", cs.Snapshot())
			}
		})
	}
}
