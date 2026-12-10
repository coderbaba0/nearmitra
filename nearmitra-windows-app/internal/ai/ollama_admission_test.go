package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func TestLocalOllamaSharedAdmissionBoundsTwentyActualMetadataRequests(t *testing.T) {
	gate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	defer release()
	started := make(chan struct{}, 20)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != "GET" || r.URL.Path != "/api/tags" || r.ContentLength > 0 || r.Header.Get("Authorization") != "" {
			t.Error("admission changed the metadata-only request contract")
		}
		started <- struct{}{}
		select {
		case <-gate:
			_, _ = w.Write([]byte(`{"models":[{"name":"qwen2.5:latest"}]}`))
		case <-r.Context().Done():
		}
	}))
	defer server.Close()
	// Release must run before server.Close even on an assertion failure.
	defer release()
	cfg := localProbeConfig(server.URL)
	before := cfg
	results := make(chan LocalOllamaObservation, 20)
	barrier := make(chan struct{})
	var workers sync.WaitGroup
	defer func() { release(); workers.Wait() }()
	for i := 0; i < 20; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-barrier
			results <- DiscoverLocalOllama(context.Background(), cfg)
		}()
	}
	close(barrier)
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for i := 0; i < 2; i++ {
		select {
		case <-started:
		case <-deadline.C:
			t.Fatal("two metadata requests did not start")
		}
	}
	for i := 0; i < 18; i++ {
		select {
		case got := <-results:
			if got.Status != "unknown" || !strings.Contains(got.Reason, "busy") || got.ModelFound || got.RuntimeAnswered || got.Model != cfg.OllamaModel || got.ObservedAt.IsZero() || !got.LocalEndpoint {
				t.Fatal("capacity refusal fabricated readiness or lost its model", got)
			}
		case <-deadline.C:
			t.Fatal("metadata admission queued instead of rejecting excess dispatch")
		}
	}
	// The shared capability engine still returns audio while compute is busy.
	audioCalls := 0
	view := resource.QueryWindowsMetadata(context.Background(), func(context.Context) resource.AudioObservation {
		audioCalls++
		return resource.AudioObservation{Status: "endpoints_present", Endpoints: []resource.AudioEndpoint{{ResourceID: "synthetic-endpoint", Presence: "present", CaptureReadiness: "unknown"}}}
	}, func(ctx context.Context) resource.LocalOllamaObservation { return DiscoverLocalOllama(ctx, cfg) })
	if audioCalls != 1 || view.Audio.Status != "endpoints_present" || len(view.Audio.Endpoints) != 1 || view.Ollama.Status != "unknown" || !strings.Contains(view.Ollama.Reason, "busy") {
		t.Fatal("busy compute hid the independent audio observation")
	}
	for _, kind := range []string{"disabled", "nonlocal", "cancelled"} {
		other, ctx := cfg, context.Background()
		switch kind {
		case "disabled":
			other.Enabled = false
		case "nonlocal":
			other.OllamaURL = "http://192.0.2.90:11434"
		case "cancelled":
			var cancel context.CancelFunc
			ctx, cancel = context.WithCancel(ctx)
			cancel()
		}
		got := DiscoverLocalOllama(ctx, other)
		if strings.Contains(got.Reason, "busy") || got.ModelFound || got.RuntimeAnswered || got.Status == "available" {
			t.Fatal("capacity hid an earlier configuration/cancellation boundary", kind, got)
		}
	}
	if requests.Load() != 2 || !reflect.DeepEqual(cfg, before) {
		t.Fatal("excess checks touched the provider or changed configuration")
	}
	if allowed, _ := SharedAccess(cfg, "ungranted"); allowed {
		t.Fatal("metadata admission granted peer access")
	}
	release()
	workers.Wait()
	for i := 0; i < 2; i++ {
		got := <-results
		if got.Status != "available" || !got.ModelFound || !got.RuntimeAnswered || strings.Contains(got.Reason, server.URL) {
			t.Fatal("admitted metadata result changed or leaked the endpoint", got)
		}
	}
	// Both completed leases must be reusable, with no previous observation cache.
	if got := DiscoverLocalOllama(context.Background(), cfg); got.Status != "available" || requests.Load() != 3 {
		t.Fatal("completed metadata probes retained their slots", got)
	}
}

func TestLocalOllamaSharedAdmissionFailureAfterSuccessDoesNotReuseReadiness(t *testing.T) {
	var invalid atomic.Bool
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if invalid.Load() {
			_, _ = w.Write([]byte("invalid metadata"))
		} else {
			_, _ = w.Write([]byte(`{"models":[{"name":"qwen2.5:latest"}]}`))
		}
	}))
	defer server.Close()
	cfg := localProbeConfig(server.URL)
	first := DiscoverLocalOllama(context.Background(), cfg)
	invalid.Store(true)
	second := DiscoverLocalOllama(context.Background(), cfg)
	if first.Status != "available" || second.Status != "unknown" || second.ModelFound || second.RuntimeAnswered || second.ObservedAt.Before(first.ObservedAt) || requests.Load() != 2 {
		t.Fatal("failed fresh metadata check reused a previous successful result")
	}
	invalid.Store(false)
	if got := DiscoverLocalOllama(context.Background(), cfg); got.Status != "available" || requests.Load() != 3 {
		t.Fatal("failed metadata probe did not release its slot")
	}
}

func TestLocalOllamaMetadataScopeBindsSnapshotAndSequenceCannotWrap(t *testing.T) {
	a, ok := localOllamaMetadataScope("http://127.0.0.1:11434", "model-a")
	if !ok {
		t.Fatal("metadata scope unavailable")
	}
	b, _ := localOllamaMetadataScope("http://127.0.0.1:11434", "model-a")
	c, _ := localOllamaMetadataScope("http://127.0.0.1:11435", "model-a")
	d, _ := localOllamaMetadataScope("http://127.0.0.1:11434", "model-b")
	if a.RequestID == b.RequestID || a.RequestedResourceID != b.RequestedResourceID || a.RequestedResourceID == c.RequestedResourceID || a.RequestedResourceID == d.RequestedResourceID || len(a.RequestedResourceID) != 64 || a.Action != "describe" || a.OperationID != LocalOllamaInferenceID {
		t.Fatal("probe scope lost configured endpoint/model identity or fresh request correlation")
	}
	// This package has no parallel tests. Restore the synthetic sequence before
	// returning; no real settings or persistent identity is involved.
	previous := localOllamaProbeSequence.Swap(^uint64(0))
	defer localOllamaProbeSequence.Store(previous)
	for i := 0; i < 2; i++ {
		if _, ok := localOllamaMetadataScope("http://127.0.0.1:11434", "model"); ok || localOllamaProbeSequence.Load() != ^uint64(0) {
			t.Fatal("request sequence wrapped or resumed after exhaustion")
		}
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { requests.Add(1) }))
	defer server.Close()
	got := DiscoverLocalOllama(context.Background(), localProbeConfig(server.URL))
	if got.Status != "unknown" || got.ModelFound || got.RuntimeAnswered || !got.LocalEndpoint || got.ObservedAt.IsZero() || requests.Load() != 0 {
		t.Fatal("exhausted correlation scope contacted the provider or fabricated readiness")
	}
}
