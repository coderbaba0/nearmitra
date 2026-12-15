package capabilities

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func TestWindowsMetadataAdapterReadsConfigOnceAfterAudio(t *testing.T) {
	for _, configError := range []bool{false, true} {
		calls := []string{}
		ctx, cancel := context.WithCancel(context.Background())
		view := Discover(ctx, func(got context.Context) AudioObservation {
			if got != ctx {
				t.Fatal("compatibility adapter changed the audio context")
			}
			calls = append(calls, "audio")
			return AudioObservation{Status: "no_active_endpoints", Endpoints: []AudioEndpoint{}}
		}, func() (models.AIConfig, error) {
			calls = append(calls, "config")
			if configError {
				return models.AIConfig{}, errors.New("PRIVATE-CONFIG-DIAGNOSTIC")
			}
			return models.AIConfig{}, nil // Disabled: no runtime request is needed.
		})
		cancel()
		if !reflect.DeepEqual(calls, []string{"audio", "config"}) || view.Audio.Status != "no_active_endpoints" || view.Audio.Endpoints == nil {
			t.Fatal("adapter changed enumeration/config count or sequence", calls, view)
		}
		if configError && (view.Ollama.Status != "unknown" || view.Ollama.Reason != "Saved My AI configuration could not be read.") {
			t.Fatal("configuration failure changed status or leaked raw diagnostics", view.Ollama)
		}
		if !configError && view.Ollama.Status != "unavailable" {
			t.Fatal("disabled configuration changed behavior", view.Ollama)
		}
	}
}

func TestWindowsViewKeepsAudioWhenOllamaUnavailable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	unreachable := "http://" + listener.Addr().String()
	listener.Close()
	for _, scenario := range []string{"found", "missing", "unreachable", "timeout", "malformed", "configuration error"} {
		t.Run(scenario, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/tags" {
					t.Errorf("non-metadata request: %s %s", r.Method, r.URL)
				}
				switch scenario {
				case "timeout":
					<-r.Context().Done()
				case "found":
					_, _ = w.Write([]byte(`{"models":[{"name":"test:latest"}]}`))
				case "malformed":
					_, _ = w.Write([]byte(`invalid`))
				default:
					_, _ = w.Write([]byte(`{"models":[]}`))
				}
			}))
			defer server.Close()
			cfg := models.AIConfig{Enabled: true, Provider: "ollama", OllamaURL: server.URL, OllamaModel: "test"}
			if scenario == "unreachable" {
				cfg.OllamaURL = unreachable
			}
			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()
			view := Discover(ctx, func(context.Context) AudioObservation {
				return AudioObservation{Status: "endpoints_present", Endpoints: []AudioEndpoint{{ResourceID: "windows-endpoint", Presence: "present", CaptureReadiness: "unknown"}}}
			}, func() (models.AIConfig, error) {
				if scenario == "configuration error" {
					return models.AIConfig{}, errors.New("private config contents")
				}
				return cfg, nil
			})
			want := "unknown"
			if scenario == "found" {
				want = "available"
			}
			if scenario == "missing" || scenario == "unreachable" {
				want = "unavailable"
			}
			if view.Ollama.Status != want || view.Audio.Endpoints[0].ResourceID != "windows-endpoint" || view.Audio.Endpoints[0].CaptureReadiness != "unknown" || view.DesktopCaptureSession.Status != "unknown" || view.Permissions.Status != "not_evaluated" {
				t.Fatalf("observations conflated: %+v", view)
			}
		})
	}
}
