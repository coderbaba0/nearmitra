package ui

import (
	"errors"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestSystemAudioDiscoveryMultipleEndpoints(t *testing.T) {
	devices := []renderDevice{{ID: "endpoint-a", Name: "Speakers", Default: true}, {ID: "endpoint-b", Name: "USB Headphones"}}
	calls := 0
	before := time.Now()
	got := discoverSystemAudio(func() ([]renderDevice, error) { calls++; return devices, nil })
	if calls != 1 || got.Status != audioEndpointsPresent || got.Err != nil || len(got.Endpoints) != 2 || got.ObservedAt.Before(before) || got.ObservedAt.After(time.Now()) {
		t.Fatalf("invalid discovery: calls=%d result=%+v", calls, got)
	}
	for i, endpoint := range got.Endpoints {
		if endpoint.ResourceID != devices[i].ID || endpoint.DisplayName != devices[i].Name || endpoint.DefaultOutput != devices[i].Default || !endpoint.ObservedAt.Equal(got.ObservedAt) {
			t.Fatalf("endpoint observation changed: %+v", endpoint)
		}
		if endpoint.OperationID != systemAudioCaptureID || endpoint.Owner != "windows" || endpoint.Provider != "wasapi" || endpoint.Presence != "present" || endpoint.CaptureReadiness != "unknown" {
			t.Fatalf("invalid capability: %+v", endpoint)
		}
	}
	if !reflect.DeepEqual(got.legacyDevices(), devices) {
		t.Fatalf("legacy projection changed: %+v", got.legacyDevices())
	}
	// Changing the default output must not create a new resource identity.
	devices[0].Default, devices[1].Default = false, true
	next := discoverSystemAudio(func() ([]renderDevice, error) { return devices, nil })
	for i, endpoint := range next.Endpoints {
		if endpoint.ResourceID != got.Endpoints[i].ResourceID || endpoint.DefaultOutput == got.Endpoints[i].DefaultOutput {
			t.Fatalf("default metadata changed identity: %+v", endpoint)
		}
	}
}

func TestSystemAudioDiscoveryEmptyAndFailureAreDistinct(t *testing.T) {
	for _, devices := range [][]renderDevice{nil, {}} {
		got := discoverSystemAudio(func() ([]renderDevice, error) { return devices, nil })
		if got.Status != audioEndpointsEmpty || got.Err != nil || got.Endpoints == nil || len(got.Endpoints) != 0 || got.legacyDevices() == nil {
			t.Fatalf("empty enumeration treated as failure: %+v", got)
		}
	}
	wantErr := errors.New("Windows audio enumeration failed")
	got := discoverSystemAudio(func() ([]renderDevice, error) {
		// A failed observation must not publish even a partial list as present.
		return []renderDevice{{ID: "partial"}}, wantErr
	})
	if got.Status != audioEnumerationFailed || got.Err != wantErr || len(got.Endpoints) != 0 || got.ObservedAt.IsZero() {
		t.Fatalf("enumeration error lost or published endpoints: %+v", got)
	}
}

func TestAudioDevicesHandlerCapabilityCompatibility(t *testing.T) {
	original := enumerateSystemAudioEndpoints
	t.Cleanup(func() { enumerateSystemAudioEndpoints = original })
	for _, tc := range []struct {
		name, method                    string
		devices                         []renderDevice
		err                             error
		status, calls                   int
		body, contentType, cacheControl string
	}{
		{"multiple", "GET", []renderDevice{{ID: "endpoint-a", Name: "Speakers", Default: true}, {ID: "endpoint-b", Name: "USB Headphones"}}, nil, 200, 1, "{\"devices\":[{\"id\":\"endpoint-a\",\"name\":\"Speakers\",\"is_default\":true},{\"id\":\"endpoint-b\",\"name\":\"USB Headphones\",\"is_default\":false}]}\n", "application/json", "no-store"},
		{"empty", "GET", []renderDevice{}, nil, 200, 1, "{\"devices\":[]}\n", "application/json", "no-store"},
		{"failure", "GET", nil, errors.New("COM unavailable"), 503, 1, "COM unavailable\n", "text/plain; charset=utf-8", ""},
		{"wrong method", "POST", nil, nil, 405, 0, "", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			enumerateSystemAudioEndpoints = func() ([]renderDevice, error) { calls++; return tc.devices, tc.err }
			w := httptest.NewRecorder()
			(&HTTPServer{}).routes().ServeHTTP(w, httptest.NewRequest(tc.method, "/api/audio/devices", nil))
			if calls != tc.calls || w.Code != tc.status || w.Body.String() != tc.body || w.Header().Get("Content-Type") != tc.contentType || w.Header().Get("Cache-Control") != tc.cacheControl {
				t.Fatalf("handler contract changed: calls=%d status=%d headers=%v body=%q", calls, w.Code, w.Header(), w.Body.String())
			}
		})
	}
}
