package ui

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/providers/iot"
)

func nfcTestServer(r *localBackgroundRuntime) *HTTPServer {
	return &HTTPServer{serveRun: &localHTTPRun{background: r}}
}

// Exercise the production handler + existing gateway client in a fresh process:
// the IoT configuration singleton must never borrow another test/user's store.
func TestLocalNFCProductionGatewayContract(t *testing.T) {
	if endpoint := os.Getenv("NEARMITRA_TEST_NFC_GATEWAY"); endpoint != "" {
		path := filepath.Join(t.TempDir(), "hardware.json")
		if err := os.WriteFile(path, []byte(`{"nfc_url":"`+endpoint+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
		if err := iot.LoadGatewayConfig(path); err != nil {
			t.Fatal(err)
		}
		r := backgroundTestOwner(t)
		lease, err := r.acquire(localNFCReadTask)
		if err != nil {
			t.Fatal(err)
		}
		defer lease.release()
		w := httptest.NewRecorder()
		nfcTestServer(r).handleIOTNFCRead(w, httptest.NewRequest(http.MethodPost, "/api/iot/nfc-read", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"tag_id":"GW-PRODUCTION"`) {
			t.Fatal(w.Code, w.Body.String())
		}
		return
	}
	var gets, other atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			gets.Add(1)
		} else {
			other.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_id":"GW-PRODUCTION","reader":"fixture"}`))
	}))
	defer server.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestLocalNFCProductionGatewayContract$", "-test.count=1")
	cmd.Env = append(os.Environ(), "NEARMITRA_TEST_NFC_GATEWAY="+server.URL)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gateway subprocess: %v %s", err, output)
	}
	if gets.Load() != 1 || other.Load() != 0 {
		t.Fatal("gateway routing changed", gets.Load(), other.Load())
	}
}
func nfcTestPorts(local func() (map[string]interface{}, error)) localNFCReadPorts {
	return localNFCReadPorts{configured: func() bool { return false }, local: local, timeout: time.Second,
		gateway: func(context.Context, string) (map[string]interface{}, error) { panic("unexpected gateway fallback") }}
}
func nfcRequest(hs *HTTPServer, p localNFCReadPorts) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	hs.handleIOTNFCReadWith(w, httptest.NewRequest(http.MethodPost, "/api/iot/nfc-read", nil), p)
	return w
}
func waitBackgroundCount(t *testing.T, r *localBackgroundRuntime, n int) {
	t.Helper()
	until := time.Now().Add(time.Second)
	for time.Now().Before(until) {
		r.mu.Lock()
		actual := r.active
		r.mu.Unlock()
		if actual == n {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("background count did not settle", n)
}

func TestLocalNFCSuccessThenFailureCannotReuseUID(t *testing.T) {
	r := backgroundTestOwner(t)
	hs := nfcTestServer(r)
	var calls atomic.Int32
	p := nfcTestPorts(func() (map[string]interface{}, error) {
		if calls.Add(1) == 1 {
			return map[string]interface{}{"tag_id": "04AB", "reader": "Test PCSC Reader", "tag_type": "PC/SC contactless UID", "ndef_data": "test"}, nil
		}
		return nil, errors.New("tag removed")
	})
	w := nfcRequest(hs, p)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"reader":"Test PCSC Reader"`) || !strings.Contains(w.Body.String(), `"tag_id":"04AB"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	waitBackgroundCount(t, r, 0)
	w = nfcRequest(hs, p)
	if w.Code != 503 || strings.Contains(w.Body.String(), "04AB") || !strings.Contains(w.Body.String(), "tag removed") {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestLocalNFCTimeoutRetainsBusyAndDiscardsLateUID(t *testing.T) {
	r := backgroundTestOwner(t)
	hs := nfcTestServer(r)
	release := make(chan struct{})
	var calls atomic.Int32
	p := nfcTestPorts(func() (map[string]interface{}, error) {
		if calls.Add(1) == 1 {
			<-release
			return map[string]interface{}{"tag_id": "OLD"}, nil
		}
		return map[string]interface{}{"tag_id": "NEW"}, nil
	})
	p.timeout = 15 * time.Millisecond
	w := nfcRequest(hs, p)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "timed out") {
		t.Fatal(w.Code, w.Body.String())
	}
	w = nfcRequest(hs, p)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "busy") || calls.Load() != 1 {
		t.Fatal(w.Code, w.Body.String(), calls.Load())
	}
	close(release)
	waitBackgroundCount(t, r, 0)
	w = nfcRequest(hs, p)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "NEW") || strings.Contains(w.Body.String(), "OLD") || calls.Load() != 2 {
		t.Fatal(w.Code, w.Body.String())
	}
}

func TestLocalNFCShutdownAndCallerCancellationRetainNativeJob(t *testing.T) {
	for _, cancelRoot := range []bool{false, true} {
		t.Run(map[bool]string{false: "caller", true: "root"}[cancelRoot], func(t *testing.T) {
			r := backgroundTestOwner(t)
			hs := nfcTestServer(r)
			entered, release := make(chan struct{}), make(chan struct{})
			p := nfcTestPorts(func() (map[string]interface{}, error) {
				close(entered)
				<-release
				return map[string]interface{}{"tag_id": "LATE"}, nil
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			w := httptest.NewRecorder()
			done := make(chan struct{})
			go func() {
				defer close(done)
				hs.handleIOTNFCReadWith(w, httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx), p)
			}()
			localHostTestWait(t, entered)
			if cancelRoot {
				r.cancel()
			} else {
				cancel()
			}
			localHostTestWait(t, done)
			if strings.Contains(w.Body.String(), "LATE") {
				t.Fatal("late result published")
			}
			backgroundExpectPending(t, r.Shutdown)
			close(release)
			if err := r.Shutdown(context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLocalNFCGatewayRoutingAndUnavailableRoot(t *testing.T) {
	r := backgroundTestOwner(t)
	hs := nfcTestServer(r)
	lease, err := r.acquire(localNFCReadTask)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.release()
	var native, gateway atomic.Int32
	p := nfcTestPorts(func() (map[string]interface{}, error) { native.Add(1); return nil, nil })
	p.configured = func() bool { return true }
	p.gateway = func(ctx context.Context, kind string) (map[string]interface{}, error) {
		gateway.Add(1)
		if kind != "nfc" || ctx.Err() != nil {
			t.Error("gateway contract")
		}
		return map[string]interface{}{"tag_id": "GW"}, nil
	}
	w := nfcRequest(hs, p)
	if w.Code != 200 || gateway.Load() != 1 || native.Load() != 0 {
		t.Fatal(w.Code, gateway.Load(), native.Load())
	}
	p.gateway = func(context.Context, string) (map[string]interface{}, error) {
		gateway.Add(1)
		return nil, errors.New("gateway failure")
	}
	w = nfcRequest(hs, p)
	if w.Code != 503 || native.Load() != 0 || gateway.Load() != 2 {
		t.Fatal(w.Code)
	}
	p.configured = func() bool { return false }
	w = nfcRequest(&HTTPServer{}, p)
	if w.Code != 503 || native.Load() != 0 {
		t.Fatal(w.Code)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w = httptest.NewRecorder()
	hs.handleIOTNFCReadWith(w, httptest.NewRequest(http.MethodPost, "/", nil).WithContext(ctx), p)
	if native.Load() != 0 {
		t.Fatal("cancelled request began native read")
	}
	if defaultNFCReadPorts().timeout != 8*time.Second {
		t.Fatal("production timeout changed")
	}
}

type testScannerProcess struct {
	releases atomic.Int32
	err      error
}

func (p *testScannerProcess) Release() error { p.releases.Add(1); return p.err }
func TestScannerHandoffLaunchReleaseAndFailures(t *testing.T) {
	for _, kind := range []string{"success", "start", "partial-start", "release", "nil"} {
		t.Run(kind, func(t *testing.T) {
			p := &testScannerProcess{}
			var starts int
			start := func() (scannerProcess, error) {
				starts++
				switch kind {
				case "start":
					return nil, errors.New("start failure")
				case "partial-start":
					return p, errors.New("partial failure")
				case "release":
					p.err = errors.New("release failure")
				case "nil":
					return nil, nil
				}
				return p, nil
			}
			w := httptest.NewRecorder()
			(&HTTPServer{}).handleIOTScanWith(w, httptest.NewRequest(http.MethodPost, "/", nil), start)
			want := 503
			if kind == "success" {
				want = 200
			}
			if w.Code != want || starts != 1 {
				t.Fatal(w.Code, starts, w.Body.String())
			}
			wantRelease := int32(1)
			if kind == "start" || kind == "nil" {
				wantRelease = 0
			}
			if p.releases.Load() != wantRelease {
				t.Fatal(p.releases.Load())
			}
			w = httptest.NewRecorder()
			(&HTTPServer{}).handleIOTScanWith(w, httptest.NewRequest(http.MethodGet, "/", nil), start)
			if w.Code != 405 || starts != 1 {
				t.Fatal("GET launched scanner")
			}
		})
	}
}
