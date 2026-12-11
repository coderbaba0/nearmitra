package network

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/pollcache"
)

func TestRouterGetterUsesManagedDiagnosticOwner(t *testing.T) {
	original := routerDiagnostics
	defer func() { routerDiagnostics = original }()
	var calls atomic.Int32
	stamp := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	want := models.RouterInfo{IPv4: "fixture", Interface: "fixture-only", Neighbors: 3, Updated: stamp}
	routerDiagnostics = pollcache.New(20*time.Second, func(context.Context) models.RouterInfo { calls.Add(1); return want })
	r, err := StartRouterDiagnostics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := r.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	if calls.Load() != 0 {
		t.Fatal("managed start enumerated")
	}
	got := GetRouterDiagnostics()
	if got != want {
		t.Fatalf("%+v", got)
	}
	got.IPv4 = "caller mutation"
	if GetRouterDiagnostics() != want {
		t.Fatal("cache alias")
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 15 || fields["IPv4"] != "fixture" || fields["Updated"] != stamp.Format(time.RFC3339) {
		t.Fatal("legacy RouterInfo shape changed", string(data))
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if GetRouterDiagnostics() != want || calls.Load() != 1 {
		t.Fatal("post-stop getter created a worker")
	}
}
