package resource

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestMetadataQueryKeepsAudioAndDistinctAuthorityForEveryRuntimeStatus(t *testing.T) {
	for _, runtimeStatus := range []string{"available", "unavailable", "unknown"} {
		t.Run(runtimeStatus, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := []string{}
			audio := AudioObservation{Status: "endpoints_present", Endpoints: []AudioEndpoint{{ResourceID: "resolved-endpoint", Presence: "present", CaptureReadiness: "unknown"}}}
			started := time.Now()
			result := QueryWindowsMetadata(ctx, func(got context.Context) AudioObservation {
				if got != ctx {
					t.Fatal("audio provider lost caller cancellation context")
				}
				calls = append(calls, "audio")
				return audio
			}, func(got context.Context) LocalOllamaObservation {
				if got != ctx {
					t.Fatal("runtime provider lost caller cancellation context")
				}
				calls = append(calls, "ollama")
				return LocalOllamaObservation{OperationID: LocalOllamaInferenceID, Status: runtimeStatus, Reason: "Metadata observation only."}
			})
			if !reflect.DeepEqual(calls, []string{"audio", "ollama"}) || !reflect.DeepEqual(result.Audio, audio) || result.Ollama.Status != runtimeStatus || result.ObservedAt.Before(started) {
				t.Fatal("metadata query changed order/count, lost audio or altered runtime result", calls, result)
			}
			if result.DesktopCaptureSession.Status != "unknown" || result.Permissions.Status != "not_evaluated" {
				t.Fatal("presence/readiness was promoted to a session or permission", result)
			}
		})
	}
}

func TestMetadataQueryForwardsCancellationAndKeepsEmptyVersusFailedAudio(t *testing.T) {
	for _, status := range []string{"no_active_endpoints", "enumeration_failed"} {
		t.Run(status, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			calls := 0
			result := QueryWindowsMetadata(ctx, func(got context.Context) AudioObservation {
				calls++
				if got.Err() != context.Canceled {
					t.Fatal("audio metadata provider cannot observe cancellation")
				}
				return AudioObservation{Status: status, Endpoints: []AudioEndpoint{}}
			}, func(got context.Context) LocalOllamaObservation {
				calls++
				if got.Err() != context.Canceled {
					t.Fatal("runtime metadata provider cannot observe cancellation")
				}
				return LocalOllamaObservation{Status: "unknown", Reason: "Cancelled metadata check."}
			})
			if calls != 2 || result.Audio.Status != status || result.Audio.Endpoints == nil || result.Ollama.Status != "unknown" {
				t.Fatal("cancellation hid distinct metadata observations or retried a provider", calls, result)
			}
		})
	}
}
