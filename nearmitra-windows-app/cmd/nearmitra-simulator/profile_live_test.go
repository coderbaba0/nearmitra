//go:build windows

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
)

type liveProfileHost struct {
	cmd               *exec.Cmd
	port, pin, secret string
}

func startBuiltProfile(t *testing.T, exe, identity, file string) *liveProfileHost {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	listener.Close()
	cmd := exec.Command(exe, "--listen", "127.0.0.1:"+port, "--profile", identity, "--http-profile", file)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal("owned host did not start")
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	go io.Copy(io.Discard, stderr)
	ready := make(chan *liveProfileHost, 1)
	go func() {
		s := bufio.NewScanner(stdout)
		s.Buffer(make([]byte, 4096), 16384)
		host := &liveProfileHost{cmd: cmd, port: port}
		for s.Scan() {
			line := s.Text()
			if strings.HasPrefix(line, "Fingerprint: ") {
				host.pin = strings.TrimPrefix(line, "Fingerprint: ")
			}
			if strings.HasPrefix(line, "One-time pairing secret: ") {
				host.secret = strings.TrimPrefix(line, "One-time pairing secret: ")
			}
			if len(host.pin) == 64 && len(host.secret) == 64 {
				ready <- host
				return
			}
		}
		ready <- nil
	}()
	select {
	case host := <-ready:
		if host == nil {
			t.Fatal("host startup failed; no bootstrap data recorded")
		}
		return host
	case <-time.After(10 * time.Second):
		t.Fatal("owned host readiness timed out")
		return nil
	}
}
func (host *liveProfileHost) request(t *testing.T, action, token string, body any) (int, map[string]json.RawMessage) {
	t.Helper()
	transport := &http.Transport{Proxy: nil, DisableKeepAlives: true, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(state tls.ConnectionState) error {
		if len(state.PeerCertificates) == 0 {
			return errors.New("no certificate")
		}
		pin := sha256.Sum256(state.PeerCertificates[0].RawSubjectPublicKeyInfo)
		if hex.EncodeToString(pin[:]) != host.pin {
			return errors.New("fixture pin mismatch")
		}
		return nil
	}}}
	defer transport.CloseIdleConnections()
	var data []byte
	method := "GET"
	if body != nil {
		method = "POST"
		data, _ = json.Marshal(body)
	}
	request, _ := http.NewRequestWithContext(context.Background(), method, "https://127.0.0.1:"+host.port+"/extension/v1/"+action, bytes.NewReader(data))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := (&http.Client{Transport: transport, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect") }}).Do(request)
	if err != nil {
		t.Fatal("owned pinned fixture request failed")
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 16385))
	if err != nil || len(raw) > 16384 {
		t.Fatal("invalid bounded reply")
	}
	var reply map[string]json.RawMessage
	if json.Unmarshal(raw, &reply) != nil {
		t.Fatal("invalid reply JSON")
	}
	return response.StatusCode, reply
}
func (host *liveProfileHost) pair(t *testing.T, operation string) string {
	t.Helper()
	status, reply := host.request(t, "pair", "", map[string]any{"version": 1, "operation_id": operation, "pairing_code": host.secret})
	if status != 200 {
		t.Fatal("explicit fixture pairing failed", status)
	}
	var token string
	if json.Unmarshal(reply["grant_token"], &token) != nil || len(token) != 64 {
		t.Fatal("no grant")
	}
	return token
}

// Opt-in current-build test. Only owned processes, temporary profiles and
// loopback HTTP fixtures run; bootstrap/grant values never enter test output.
func TestHTTPProfileBuiltHostTwoConfigurations(t *testing.T) {
	exe := os.Getenv("NEARMITRA_HTTP_PROFILE_HOST_EXE")
	if exe == "" {
		t.Skip("opt-in current existing simulator EXE required")
	}
	if !filepath.IsAbs(exe) {
		t.Fatal("use an absolute owned EXE path")
	}
	var reads atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/temperature" {
			w.Write([]byte(`{"sensor":{"value":22.5}}`))
		} else {
			w.Write([]byte(`{"sensor":{"value":60}}`))
		}
	}))
	defer upstream.Close()
	var priorToken, priorPin string
	for _, test := range []struct {
		id, unit, path string
		value          float64
	}{{"temperature", "degC", "/temperature", 22.5}, {"humidity", "percent", "/humidity", 60}} {
		t.Run(test.id, func(t *testing.T) {
			p := extensions.HTTPProfile{SchemaVersion: 1, ID: test.id, Name: "Built fixture", Unit: test.unit, Endpoint: upstream.URL + test.path, ValuePath: []string{"sensor", "value"}, Simulated: true, Enabled: true}
			data, _ := json.Marshal(p)
			dir := t.TempDir()
			file := filepath.Join(dir, "profile.json")
			if err := os.WriteFile(file, data, 0600); err != nil {
				t.Fatal(err)
			}
			definition, err := extensions.NewHTTPProfileAdapter(p)
			if err != nil {
				t.Fatal(err)
			}
			before := reads.Load()
			host := startBuiltProfile(t, exe, filepath.Join(dir, "identity"), file)
			if reads.Load() != before {
				t.Fatal("startup read upstream")
			}
			if status, _ := host.request(t, "read", "", nil); status != 401 {
				t.Fatal("unauthorized read accepted")
			}
			if reads.Load() != before {
				t.Fatal("denied request read upstream")
			}
			token := host.pair(t, definition.Manifest.Capabilities[0].OperationID)
			if reads.Load() != before {
				t.Fatal("pairing read upstream")
			}
			if status, _ := host.request(t, "manifest", token, nil); status != 200 {
				t.Fatal("manifest failed")
			}
			if reads.Load() != before {
				t.Fatal("metadata read upstream")
			}
			if priorToken != "" {
				if status, _ := host.request(t, "read", priorToken, nil); status != 401 {
					t.Fatal("another instance inherited grant")
				}
				if host.pin == priorPin {
					t.Fatal("distinct identities merged")
				}
			}
			status, reply := host.request(t, "read", token, nil)
			if status != 200 {
				t.Fatal("approved read failed", status)
			}
			var observed extensions.Observation
			if json.Unmarshal(reply["observation"], &observed) != nil || observed.Value != test.value || observed.Unit != test.unit || !observed.Simulated || observed.SourceKind != "configured_http_report" || observed.ObservedAt.IsZero() || !strings.HasPrefix(observed.SourceID, "adapter."+host.pin+".") {
				t.Fatal("typed observation mismatch")
			}
			if reads.Load() != before+1 {
				t.Fatal("explicit read count mismatch")
			}
			if status, _ := host.request(t, "revoke", token, map[string]any{}); status != 200 {
				t.Fatal("revoke failed")
			}
			if status, _ := host.request(t, "read", token, nil); status != 401 {
				t.Fatal("revoked grant read")
			}
			if reads.Load() != before+1 {
				t.Fatal("revoke/denial read upstream")
			}
			priorToken, priorPin = token, host.pin
		})
	}
	if reads.Load() != 2 {
		t.Fatal("expected exactly two upstream reads")
	}
	t.Log("same-PC current host: two profile configurations; separate identities/units/grants; exactly2upstream reads; metadata/denied/revoked0; no hardware or desktop-profile claim")
}

func TestHTTPProfileBuiltHostRejectsImplicitIdentityAndDisabledLaunch(t *testing.T) {
	exe := os.Getenv("NEARMITRA_HTTP_PROFILE_HOST_EXE")
	if exe == "" {
		t.Skip("opt-in current existing simulator EXE required")
	}
	for _, disabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing_explicit_identity", true: "disabled"}[disabled], func(t *testing.T) {
			dir := t.TempDir()
			profile := extensions.HTTPProfile{SchemaVersion: 1, ID: "not-started", Name: "No startup", Unit: "degC", Endpoint: "http://127.0.0.1:1/reading", ValuePath: []string{"reading"}, Simulated: true, Enabled: !disabled}
			raw, _ := json.Marshal(profile)
			file := filepath.Join(dir, "profile.json")
			if err := os.WriteFile(file, raw, 0600); err != nil {
				t.Fatal(err)
			}
			args := []string{"--http-profile", file}
			identity := filepath.Join(dir, "identity")
			if disabled {
				args = append(args, "--profile", identity)
			} else {
				identity = filepath.Join(dir, "NearMitraSimulator")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, args...)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			cmd.Env = append(os.Environ(), "APPDATA="+dir, "LOCALAPPDATA="+dir, "USERPROFILE="+dir)
			output, err := cmd.CombinedOutput()
			if err == nil || ctx.Err() != nil {
				t.Fatal("invalid launch did not fail before listening")
			}
			expected := "--profile"
			if disabled {
				expected = "disabled"
			}
			if !bytes.Contains(output, []byte(expected)) || bytes.Contains(output, []byte("Fingerprint:")) || bytes.Contains(output, []byte("One-time pairing secret:")) {
				t.Fatal("invalid launch reached host bootstrap")
			}
			if _, err := os.Stat(identity); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("invalid launch created an identity directory")
			}
		})
	}
}
