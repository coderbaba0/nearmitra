//go:build windows

package ui

import (
	"context"
	"math"
	"net/http"
	"strings"
	"testing"

	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/runtimeapi"
)

func TestRuntimeCommandResponseReviewBoundsAndEncodingFailure(t *testing.T) {
	for _, scenario := range []struct {
		name  string
		scale resource.ScaleResource
	}{
		{"oversize_saved_reason", resource.ScaleResource{LatestAttempt: resource.ScaleAttempt{Reason: strings.Repeat("synthetic-saved-value", runtimeapi.ResponseLimit)}}},
		{"unencodable_saved_number", resource.ScaleResource{LastSuccess: &resource.ScaleReading{WeightKG: math.NaN()}}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			hs, authority, preferences, access := runtimeCommandFixture(t)
			session := runtimeCommandSession(t, authority, localCommandSessionPurpose)
			fresh := 0
			hs.resourceWorkspaceOnce.Do(func() {
				hs.workspace = resource.NewWorkspace(resource.WorkspacePorts{
					Peers: func() resource.PeerSnapshot { return nil },
					Phone: func(context.Context, string) resource.PhoneBatteryCompletion { fresh++; return nil },
					Local: func(context.Context) resource.LocalOllamaObservation {
						fresh++
						return resource.LocalOllamaObservation{}
					},
					Audio: func() resource.AudioSnapshot { return resource.AudioSnapshot{Version: 1} },
					Scale: func() resource.ScaleResource { return scenario.scale },
				})
			})
			request := runtimeCommandRequest(100, "read_cached", nil)
			w, reply := runtimeCommandCall(t, hs, session.Token, request)
			if w.Code != http.StatusServiceUnavailable || reply.Version != 1 || reply.RequestID != request.RequestID || reply.Mode != "headless" || reply.Status != "unavailable" || reply.Reason == "" {
				t.Fatal("unbounded or unencodable saved projection claimed success")
			}
			if w.Body.Len() > runtimeapi.ResponseLimit || reply.Workspace != nil || reply.Selection != nil || reply.Observation != nil || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("fallback response was unbounded or retained invalid saved payload")
			}
			if fresh != 0 || preferences.writes+access.writes != 0 || hs.runtimeCommands != nil {
				t.Fatal("response encoding fallback performed fresh work or mutated state")
			}
		})
	}
}
