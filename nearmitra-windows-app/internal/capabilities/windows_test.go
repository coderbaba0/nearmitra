package capabilities

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"nearmitra-windows-app/internal/models"
)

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
