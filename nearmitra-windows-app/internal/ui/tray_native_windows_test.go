package ui

import (
	"context"
	"os"
	"testing"
	"time"
)

// Opt-in creates only this test process's tray HWND/icon. It starts no desktop
// service, browser, network discovery, media provider or user configuration.
func TestTrayNativeContextStopsOwnedWindowAndReleasesClass(t *testing.T) {
	if os.Getenv("NEARMITRA_TRAY_LIFECYCLE_TEST") != "1" {
		t.Skip("opt-in native tray-only lifecycle fixture")
	}
	for round := 0; round < 2; round++ {
		ctx, cancel := context.WithCancel(context.Background())
		al := &AppLauncher{}
		run := al.startTrayContext(ctx, "")
		t.Cleanup(func() {
			cancel()
			stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer stopCancel()
			if err := run.Shutdown(stopCtx); err != nil {
				t.Error("native fixture cleanup", err)
			}
		})
		localHostTestWait(t, run.ready)
		run.mu.Lock()
		hwnd := run.hwnd
		run.mu.Unlock()
		if hwnd == 0 {
			cancel()
			t.Fatal("owned native window could not initialize", round)
		}
		if valid, _, _ := user32.NewProc("IsWindow").Call(hwnd); valid == 0 {
			cancel()
			t.Fatal("published HWND is not a native window")
		}
		cancel()
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := run.Shutdown(stopCtx)
		stopCancel()
		if err != nil {
			t.Fatal("native thread did not report clean completion", round, err)
		}
		if valid, _, _ := user32.NewProc("IsWindow").Call(hwnd); valid != 0 || al.currentTray() != nil {
			t.Fatal("completed native owner retained a window or published tray")
		}
		// Next round uses the same native class name; successful registration
		// proves that the previous thread released its class, not only HWND.
	}
}
