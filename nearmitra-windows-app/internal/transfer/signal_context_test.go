package transfer

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestCanceledWebRTCSignalStopsBeforePayloadMutationAndDispatch(t *testing.T) {
	for _, state := range []string{"cancelled", "expired"} {
		t.Run(state, func(t *testing.T) {
			var ctx context.Context
			var cancel context.CancelFunc
			want := context.Canceled
			if state == "expired" {
				ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
				want = context.DeadlineExceeded
			} else {
				ctx, cancel = context.WithCancel(context.Background())
				cancel()
			}
			defer cancel()
			payload := map[string]any{"type": "stream_answer", "sdp": "fixture never dispatched"}
			before := map[string]any{"type": "stream_answer", "sdp": "fixture never dispatched"}
			if err := SendWebRTCSignalContext(ctx, "127.0.0.1", payload); !errors.Is(err, want) {
				t.Fatal("cancelled context not returned before transport", err)
			}
			if !reflect.DeepEqual(payload, before) {
				t.Fatal("cancelled request reached sender/config/transport preparation", payload)
			}
			// Nil would panic when inserting sender fields if the pre-dispatch
			// cancellation check were removed. No listener or peer is started.
			if err := SendWebRTCSignalContext(ctx, "127.0.0.1", nil); !errors.Is(err, want) {
				t.Fatal("cancelled nil payload reached transport", err)
			}
		})
	}
}
