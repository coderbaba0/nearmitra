//go:build windows

package adapterhost

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
)

func TestCachedWorkspaceReaderValidatesEnvelopeAndReturnsOnlyDetachedCapabilities(t *testing.T) {
	observation := &resource.Observation{ValueType: "number", Value: 0, Unit: "degC", ObservedAt: time.Now(), Simulated: true}
	snapshot := resource.ResourceWorkspace{Version: 1, Available: true, ExtensionCapabilities: []resource.CapabilityView{{Capability: resource.Capability{OperationID: extensions.TemperatureReadID, ValueType: "number", Unit: "degC", Simulated: true}, ExtensionID: extensions.SimulatorID, LastObservation: observation}}}
	encoded, _ := json.Marshal(snapshot)
	calls := 0
	read := func(ctx context.Context) ([]byte, string) {
		calls++
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > time.Second {
			t.Error("snapshot read was not bounded")
		}
		return encoded, ""
	}
	caps, err := readCachedWorkspaceCapabilities(context.Background(), read)
	if err != nil || len(caps) != 1 || caps[0].LastObservation.Value != 0 || calls != 1 {
		t.Fatal("typed cached zero was not preserved", err)
	}
	caps[0].LastObservation.Value = 999
	again, err := readCachedWorkspaceCapabilities(context.Background(), read)
	if err != nil || again[0].LastObservation.Value != 0 || calls != 2 {
		t.Fatal("a caller mutated another saved snapshot", err)
	}
}

func TestCachedWorkspaceReaderRejectsInvalidOrUnavailableDataWithoutRawDetails(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   []byte
		reason string
	}{
		{"closed", nil, "PRIVATE_PIPE_ERROR"},
		{"invalid", []byte("PRIVATE_RAW_BODY"), ""},
		{"version", []byte(`{"version":2,"available":true}`), ""},
		{"unavailable", []byte(`{"version":1,"available":false,"reason":"PRIVATE_RAW_BODY"}`), ""},
		{"missing", []byte(`{"available":true}`), ""},
		{"trailing", []byte(`{"version":1,"available":true}{}`), ""},
		{"oversize", []byte(strings.Repeat(" ", 16385)), ""},
		{"utf8", []byte{'{', 0xff, '}'}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caps, err := readCachedWorkspaceCapabilities(context.Background(), func(context.Context) ([]byte, string) { return tc.data, tc.reason })
			if !errors.Is(err, errCachedWorkspaceUnavailable) || caps != nil || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("invalid IPC data leaked a result or raw error")
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	if _, err := readCachedWorkspaceCapabilities(ctx, func(context.Context) ([]byte, string) { calls++; return nil, "" }); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal("cancelled request opened IPC")
	}
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if _, err := readCachedWorkspaceCapabilities(ctx, func(ctx context.Context) ([]byte, string) { <-ctx.Done(); return nil, "PRIVATE_TIMEOUT" }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("IPC deadline did not propagate cancellation")
	}
}

func TestCachedCompositeHostOptionsFailBeforeFactoryAndIdentity(t *testing.T) {
	oldArgs, oldFlags := os.Args, flag.CommandLine
	defer func() { os.Args, flag.CommandLine = oldArgs, oldFlags }()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"identity_required", []string{"--composite-profile=PRIVATE_INPUT.json"}},
		{"empty", []string{"--composite-profile="}},
		{"duplicate", []string{"--composite-profile=a.json", "--composite-profile=b.json"}},
		{"http_conflict", []string{"--profile=unused", "--composite-profile=a.json", "--http-profile=b.json"}},
		{"file_conflict", []string{"--profile=unused", "--composite-profile=a.json", "--status-file=b.json"}},
		{"LAN_forbidden", []string{"--profile=unused", "--composite-profile=a.json", "--listen=192.168.4.1:43917"}},
		{"announce_forbidden", []string{"--profile=unused", "--composite-profile=a.json", "--announce-interface=127.0.0.1"}},
		{"ignored_trailing_flag", []string{"ignored-positional", "--profile=unused", "--composite-profile=a.json"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			os.Args = append([]string{"owned-fixture"}, tc.args...)
			flag.CommandLine = flag.NewFlagSet("owned-fixture", flag.ContinueOnError)
			called := false
			err := Run("unused", "127.0.0.1:43917", func(Options) (extensions.AdapterDefinition, error) {
				called = true
				return extensions.AdapterDefinition{}, errors.New("factory must not run")
			})
			if err == nil || called || strings.Contains(err.Error(), "PRIVATE_INPUT") {
				t.Fatal("invalid composite startup reached factory/identity or exposed a path")
			}
		})
	}
	for _, options := range []Options{{Mode: "online"}, {Mode: "online", CompositeProfile: "saved.json"}} {
		os.Args = []string{"owned-fixture"}
		if options.CompositeProfile != "" {
			os.Args = append(os.Args, "--profile=explicit-generated", "--composite-profile=saved.json")
		}
		flag.CommandLine = flag.NewFlagSet("owned-fixture", flag.ContinueOnError)
		sentinel := errors.New("stop before identity")
		var got Options
		err := Run("unused", "127.0.0.1:43917", func(o Options) (extensions.AdapterDefinition, error) {
			got = o
			return extensions.AdapterDefinition{}, sentinel
		})
		if !errors.Is(err, sentinel) || !reflect.DeepEqual(got, options) {
			t.Fatal("old default or new explicit options changed", err)
		}
	}
	os.Args = []string{"owned-fixture", "--name", "--composite-profile"}
	flag.CommandLine = flag.NewFlagSet("owned-fixture", flag.ContinueOnError)
	reached := false
	_ = Run("unused", "127.0.0.1:43917", func(Options) (extensions.AdapterDefinition, error) {
		reached = true
		return extensions.AdapterDefinition{}, errors.New("stop before identity")
	})
	if !reached {
		t.Fatal("flag-like display name was reinterpreted as a profile selection")
	}
}
