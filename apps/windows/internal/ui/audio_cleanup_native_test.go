package ui

import (
	"reflect"
	"testing"
)

func TestNativeLoopbackCleanupChecksHRESULTAndReleasesEveryOwnedReference(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result uint64
		status loopbackStopStatus
	}{
		{"S_OK", 0, loopbackStopAcknowledged},
		{"S_FALSE", 1, loopbackStopAcknowledged},
		{"nonnegative audio status", 0x08890001, loopbackStopAcknowledged},
		{"E_FAIL", 0x80004005, loopbackStopFailed},
		{"device invalidated", 0x88890004, loopbackStopFailed},
		{"upper bits with low success", 0xDEADBEEF00000001, loopbackStopAcknowledged},
		{"sign extended failure", 0xFFFFFFFF80004005, loopbackStopFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// These objects have no vtable. Every operation uses the callbacks
			// below, so this test cannot call a native API or activate a device.
			capture, client, device := &audioCOM{}, &audioCOM{}, &audioCOM{}
			n := &nativeLoopback{capture: capture, client: client, device: device, started: true}
			var order []string
			stop := func(got *audioCOM) uintptr {
				if got != client || n.started || n.capture != nil || n.client != nil || n.device != nil || !n.cleanupClaimed || n.cleanupOutcome.LocalReferencesReleased {
					t.Fatal("cleanup did not detach its own handles before Stop")
				}
				order = append(order, "stop")
				return uintptr(tc.result)
			}
			release := func(got *audioCOM) {
				if n.cleanupOutcome.LocalReferencesReleased {
					t.Fatal("unfinished release calls were reported as complete")
				}
				switch got {
				case capture:
					order = append(order, "capture")
				case client:
					order = append(order, "client")
				case device:
					order = append(order, "device")
				default:
					t.Fatal("cleanup released an unowned object")
				}
			}
			out := n.closeWithOps(stop, release)
			if out.Stop != tc.status || out.HRESULT != uint32(tc.result) || !out.LocalReferencesReleased || !reflect.DeepEqual(order, []string{"stop", "capture", "client", "device"}) {
				t.Fatal("Stop result or complete release ordering was lost")
			}
			if !n.cleanupClaimed || n.started || n.capture != nil || n.client != nil || n.device != nil || n.cleanupOutcome != out {
				t.Fatal("native cleanup retained handles or failed to cache its outcome")
			}
			for i := 0; i < 2; i++ {
				again := n.closeWithOps(func(*audioCOM) uintptr { t.Fatal("Stop repeated"); return 0 }, func(*audioCOM) { t.Fatal("Release repeated") })
				if again != out {
					t.Fatal("repeated cleanup changed the observed native result")
				}
			}
		})
	}
}

func TestNativeLoopbackCleanupHandlesPartialStartupAndMissingCallbacks(t *testing.T) {
	for _, tc := range []struct {
		name        string
		started     bool
		withClient  bool
		withStop    bool
		withRelease bool
		status      loopbackStopStatus
		released    bool
		stopCalls   int
		releases    int
	}{
		{"partial initialization", false, true, true, true, loopbackStopNotAttempted, true, 0, 3},
		{"missing started client", true, false, true, true, loopbackStopUnknown, true, 0, 2},
		{"missing Stop callback", true, true, false, true, loopbackStopUnknown, true, 0, 3},
		{"missing release callback", true, true, true, false, loopbackStopAcknowledged, false, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := &nativeLoopback{capture: &audioCOM{}, device: &audioCOM{}, started: tc.started}
			if tc.withClient {
				n.client = &audioCOM{}
			}
			stopCalls, releases := 0, 0
			var stop func(*audioCOM) uintptr
			var release func(*audioCOM)
			if tc.withStop {
				stop = func(*audioCOM) uintptr { stopCalls++; return 0 }
			}
			if tc.withRelease {
				release = func(*audioCOM) { releases++ }
			}
			out := n.closeWithOps(stop, release)
			if out.Stop != tc.status || out.HRESULT != 0 || out.LocalReferencesReleased != tc.released || stopCalls != tc.stopCalls || releases != tc.releases || n.started || n.capture != nil || n.client != nil || n.device != nil {
				t.Fatal("partial native cleanup invented success or missed owned references")
			}
		})
	}
}

func TestNativeLoopbackCleanupNilAndEmptyStateDoesNotCallNative(t *testing.T) {
	var absent *nativeLoopback
	if out := absent.closeWithOutcome(); out.Stop != loopbackStopUnknown || out.LocalReferencesReleased {
		t.Fatal("nil native owner reported observed cleanup")
	}
	empty := &nativeLoopback{}
	out := empty.closeWithOps(func(*audioCOM) uintptr { t.Fatal("empty owner called Stop"); return 0 }, func(*audioCOM) { t.Fatal("empty owner called Release") })
	if out.Stop != loopbackStopNotAttempted || !out.LocalReferencesReleased || !empty.cleanupClaimed {
		t.Fatal("empty native owner did not distinguish unattempted Stop")
	}
}
