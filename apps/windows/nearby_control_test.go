package main

import (
	"bytes"
	"context"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/nearbycontrol"
	"nearmitra-windows-app/transports/nearbytransport"
)

func controlListenArgs() []string {
	return []string{"--nearby-control-listen=127.0.0.1:43921", "--nearby-control-peer-pin=" + strings.Repeat("a", 64), "--nearby-control-scope=" + nearbycontrol.DescribeOperation, "--nearby-control-lifetime=1m"}
}

func TestNearbyControlOptionsAreExplicitAndSeparateFromLegacyStartup(t *testing.T) {
	for _, args := range [][]string{nil, {"--minimized"}, {"--tray", "--startup"}, {"old-unrelated-option"}} {
		opts, err := parseNearbyControlOptions(args)
		if err != nil || opts != nil {
			t.Fatal("ordinary startup selected a control identity/listener", err)
		}
	}
	opts, err := parseNearbyControlOptions(append(controlListenArgs(), "--tray"))
	if err != nil || opts.mode != "listen" || opts.scope != nearbycontrol.DescribeOperation || opts.lifetime != time.Minute || opts.peerPin != strings.Repeat("a", 64) {
		t.Fatal("explicit scoped startup was not preserved", err)
	}
	for _, args := range [][]string{{"--nearby-control-init"}, {"-nearby-control-init"}, {"--nearby-control-check", "127.0.0.1:43921", "--nearby-control-server-pin", strings.Repeat("b", 64)}} {
		if opts, err := parseNearbyControlOptions(args); err != nil || opts == nil {
			t.Fatal("explicit maintenance rejected", err)
		}
	}
}

func TestNearbyControlRejectsPartialAmbiguousOrUnsafeOptions(t *testing.T) {
	bad := [][]string{
		{"--nearby-control-init=false"}, {"--nearby-control-init", "false"}, {"--nearby-control-unknown=fixture"},
		{"--nearby-control-init", "--nearby-control-init"}, {"--nearby-control-init", "-nearby-control-init"},
		{"--nearby-control-listen=127.0.0.1:43921"},
		{"--nearby-control-check=127.0.0.1:43921"},
		{"--nearby-control-check=127.0.0.1:43921", "--nearby-control-server-pin=BAD"},
	}
	for _, field := range []struct {
		index int
		value string
	}{
		{0, "--nearby-control-listen=0.0.0.0:43921"}, {0, "--nearby-control-listen=8.8.8.8:43921"},
		{0, "--nearby-control-listen=localhost:43921"}, {0, "--nearby-control-listen=[::1]:43921"},
		{0, "--nearby-control-listen=[::ffff:127.0.0.1]:43921"}, {0, "--nearby-control-listen=127.0.0.1:0"},
		{0, "--nearby-control-listen=127.0.0.1:43880"}, {0, "--nearby-control-listen=127.0.0.1:43888"},
		{0, "--nearby-control-listen=127.0.0.1:43889"}, {1, "--nearby-control-peer-pin=" + strings.Repeat("A", 64)},
		{2, "--nearby-control-scope=camera.capture"}, {3, "--nearby-control-lifetime=0"},
		{3, "--nearby-control-lifetime=11m"},
	} {
		args := controlListenArgs()
		args[field.index] = field.value
		bad = append(bad, args)
	}
	bad = append(bad, append(controlListenArgs(), "--nearby-control-lifetime=2m"))
	for _, args := range bad {
		if opts, err := parseNearbyControlOptions(args); err == nil || opts != nil {
			t.Fatal("unsafe options selected a control operation")
		}
	}
}

func TestNearbyControlDefaultOffDoesNoNewWork(t *testing.T) {
	poison := func() { t.Fatal("disabled channel touched identity/storage/listener/provider") }
	deps := nearbyControlDependencies{
		path:      func() (string, error) { poison(); return "", nil },
		provision: func(string) (string, error) { poison(); return "", nil },
		load:      func(string) (*nearbycontrol.Identity, error) { poison(); return nil, nil },
		start: func(context.Context, nearbycontrol.Config, *nearbycontrol.Identity) (controlRuntime, error) {
			poison()
			return nil, nil
		},
		describe: func(context.Context, string, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			poison()
			return nearbycontrol.Description{}, nil
		},
		describeSerial: func(context.Context, nearbytransport.SerialEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			poison()
			return nearbycontrol.Description{}, nil
		},
		describeRFCOMM: func(context.Context, nearbytransport.RFCOMMEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			poison()
			return nearbycontrol.Description{}, nil
		},
	}
	var out bytes.Buffer
	if handled, code := runControlMaintenance(context.Background(), nil, deps, &out, &out); handled || code != 0 {
		t.Fatal("ordinary startup became a maintenance action")
	}
	if owner, err := startControlRuntime(context.Background(), nil, deps); owner != nil || err != nil || out.Len() != 0 {
		t.Fatal("ordinary startup opened a control channel", err)
	}
}

type fakeControlRuntime struct{ closes int }

func (s *fakeControlRuntime) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 43921}
}
func (s *fakeControlRuntime) Close() error { s.closes++; return nil }

func TestNearbyControlStartupOnlyLoadsExplicitNewIdentityAndScope(t *testing.T) {
	opts, err := parseNearbyControlOptions(controlListenArgs())
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	owner := &fakeControlRuntime{}
	identity := &nearbycontrol.Identity{}
	deps := nearbyControlDependencies{
		path: func() (string, error) { calls = append(calls, "path"); return "new-namespace-fixture", nil },
		load: func(path string) (*nearbycontrol.Identity, error) {
			calls = append(calls, "load")
			if path != "new-namespace-fixture" {
				t.Fatal("loaded a legacy store")
			}
			return identity, nil
		},
		provision: func(string) (string, error) { t.Fatal("startup must never create or repair identity"); return "", nil },
		start: func(ctx context.Context, cfg nearbycontrol.Config, got *nearbycontrol.Identity) (controlRuntime, error) {
			calls = append(calls, "start")
			if got != identity || cfg.Scope != nearbycontrol.DescribeOperation || cfg.ApprovedPeerPin != opts.peerPin || cfg.Address != opts.address || cfg.Lifetime != time.Minute {
				t.Fatal("explicit grant binding changed")
			}
			return owner, nil
		},
	}
	got, err := startControlRuntime(context.Background(), opts, deps)
	if err != nil || got != owner || strings.Join(calls, ",") != "path,load,start" {
		t.Fatal("explicit startup path changed", err)
	}
	calls = nil
	deps.load = func(string) (*nearbycontrol.Identity, error) {
		calls = append(calls, "load")
		return nil, errors.New("fixture-private-path-and-key")
	}
	got, err = startControlRuntime(context.Background(), opts, deps)
	if got != nil || err == nil || strings.Join(calls, ",") != "path,load" || strings.Contains(err.Error(), "fixture-private") {
		t.Fatal("failed identity load started transport or leaked raw error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls = nil
	if _, err := startControlRuntime(ctx, opts, deps); err == nil || len(calls) != 0 {
		t.Fatal("cancelled startup touched storage")
	}
}

func TestNearbyControlMaintenanceUsesRealProtectedIdentityAndTLS(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	deps := defaultNearbyControlDependencies()
	var out, diagnostics bytes.Buffer
	if handled, code := runControlMaintenance(context.Background(), &nearbyControlOptions{mode: "init"}, deps, &out, &diagnostics); !handled || code != 0 {
		t.Fatal("explicit init failed", diagnostics.String())
	}
	clientPin := strings.TrimSpace(out.String())
	clientPath, err := nearbyControlIdentityPath()
	if err != nil {
		t.Fatal(err)
	}
	if clientPath != filepath.Join(base, "NearMitra", "Identity", "nearby-control-v1.dpapi") {
		t.Fatal("identity entered a legacy namespace")
	}
	serverPath := filepath.Join(t.TempDir(), "server.dpapi")
	serverPin, err := nearbycontrol.ProvisionIdentity(serverPath)
	if err != nil {
		t.Fatal(err)
	}
	serverIdentity, err := nearbycontrol.LoadIdentity(serverPath)
	if err != nil {
		t.Fatal(err)
	}
	server, err := nearbycontrol.Start(context.Background(), nearbycontrol.Config{Address: "127.0.0.1:0", ApprovedPeerPin: clientPin, Scope: nearbycontrol.DescribeOperation, Lifetime: time.Minute}, serverIdentity)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	opts, err := parseNearbyControlOptions([]string{"--nearby-control-check=" + server.Addr().String(), "--nearby-control-server-pin=" + serverPin})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	diagnostics.Reset()
	if handled, code := runControlMaintenance(context.Background(), opts, deps, &out, &diagnostics); !handled || code != 0 {
		t.Fatal("actual protected identity/TLS metadata path failed", diagnostics.String())
	}
	if !strings.Contains(out.String(), nearbycontrol.DescribeOperation) || strings.Contains(out.String(), base) || strings.Contains(out.String(), serverPath) {
		t.Fatal("description omitted scope or exposed a local path")
	}
	out.Reset()
	diagnostics.Reset()
	if _, code := runControlMaintenance(context.Background(), &nearbyControlOptions{mode: "init"}, deps, &out, &diagnostics); code == 0 || out.Len() != 0 {
		t.Fatal("second init replaced identity")
	}
	loaded, err := nearbycontrol.LoadIdentity(clientPath)
	if err != nil || loaded.Fingerprint() != clientPin {
		t.Fatal("failed re-init changed saved key", err)
	}
}

func TestNearbyControlRefusesRelativeOrNetworkIdentityProfile(t *testing.T) {
	for _, base := range []string{"", "relative-fixture", `\\server\share`, "//server/share", `\\?\C:\fixture`} {
		t.Setenv("LOCALAPPDATA", base)
		if _, err := nearbyControlIdentityPath(); err == nil {
			t.Fatal("nonlocal profile accepted")
		}
	}
}
