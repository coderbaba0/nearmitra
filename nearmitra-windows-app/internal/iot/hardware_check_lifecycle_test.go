package iot

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/pollcache"
)

func TestHardwareGetterUsesManagedDiagnosticsAndKeepsManagerSnapshot(t *testing.T) {
	original := hardwareDiagnostics
	defer func() { hardwareDiagnostics = original }()
	var calls atomic.Int32
	stamp := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	want := HardwareSupportMatrix{WiFiSupported: true, WiFiAdapterName: "fixture-only", LastDiagnostic: stamp}
	hardwareDiagnostics = pollcache.New(30*time.Second, func(context.Context) HardwareSupportMatrix { calls.Add(1); return want })
	r, err := StartHardwareDiagnostics(context.Background())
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
	mgr := &Manager{support: ProbeHardwareCapabilities()}
	got := mgr.GetSupportMatrix()
	if got != want {
		t.Fatalf("%+v", got)
	}
	got.WiFiAdapterName = "caller mutation"
	if mgr.RefreshDiagnostics() != want || mgr.GetSupportMatrix() != want || calls.Load() != 1 {
		t.Fatal("RefreshDiagnostics became an explicit rescan")
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 18 || fields["wifi_adapter_name"] != "fixture-only" || fields["last_diagnostic"] != stamp.Format(time.RFC3339) {
		t.Fatal("legacy matrix shape changed", string(data))
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if mgr.RefreshDiagnostics() != want || calls.Load() != 1 {
		t.Fatal("managed stopped getter restarted")
	}
}
