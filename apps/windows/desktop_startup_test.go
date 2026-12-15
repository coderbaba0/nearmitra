package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/nearbycontrol"
)

type fakeStartupConfiguration struct {
	err    error
	checks int
}

func (c *fakeStartupConfiguration) StartupError() error { c.checks++; return c.err }

func TestFailedConfigurationCannotStartControlOrContinueDesktop(t *testing.T) {
	options, err := parseNearbyControlOptions(controlListenArgs())
	if err != nil {
		t.Fatal(err)
	}
	deps := nearbyControlDependencies{
		path: func() (string, error) { t.Fatal("failed config reached control namespace"); return "", nil },
		load: func(string) (*nearbycontrol.Identity, error) {
			t.Fatal("failed config loaded an identity")
			return nil, nil
		},
		start: func(context.Context, nearbycontrol.Config, *nearbycontrol.Identity) (controlRuntime, error) {
			t.Fatal("failed config acquired listener")
			return nil, nil
		},
	}
	bad := &fakeStartupConfiguration{err: errors.New("private-config-path fixture-api-key invalid JSON")}
	var typedNil *config.ConfigManager
	for _, state := range []configurationStartupStatus{nil, typedNil, bad} {
		for _, opts := range []*nearbyControlOptions{nil, options} {
			owner, err := startConfiguredControlRuntime(context.Background(), state, opts, deps)
			if owner != nil || !errors.Is(err, errDesktopConfiguration) || strings.Contains(err.Error(), "fixture-api-key") || strings.Contains(err.Error(), "private-config-path") {
				t.Fatal("invalid state continued or exposed raw configuration error", err)
			}
		}
	}
	if bad.checks != 2 {
		t.Fatal("configuration status was not checked once per attempt", bad.checks)
	}
}

func TestValidConfigurationContinuesSelectedControlStartupOnce(t *testing.T) {
	options, err := parseNearbyControlOptions(controlListenArgs())
	if err != nil {
		t.Fatal(err)
	}
	state := &fakeStartupConfiguration{}
	identity := &nearbycontrol.Identity{}
	expected := &fakeControlRuntime{}
	var calls []string
	deps := nearbyControlDependencies{
		path: func() (string, error) {
			if state.checks != 1 {
				t.Fatal("control work preceded config gate")
			}
			calls = append(calls, "path")
			return "fixture-identity", nil
		},
		load: func(path string) (*nearbycontrol.Identity, error) {
			if path != "fixture-identity" {
				t.Fatal("identity path changed")
			}
			calls = append(calls, "load")
			return identity, nil
		},
		start: func(_ context.Context, cfg nearbycontrol.Config, got *nearbycontrol.Identity) (controlRuntime, error) {
			if cfg.Address != options.address || cfg.ApprovedPeerPin != options.peerPin || got != identity {
				t.Fatal("approved control binding changed")
			}
			calls = append(calls, "start")
			return expected, nil
		},
	}
	owner, err := startConfiguredControlRuntime(context.Background(), state, options, deps)
	if err != nil || owner != expected || state.checks != 1 || strings.Join(calls, ",") != "path,load,start" {
		t.Fatal("valid configuration did not continue exactly once", calls, err)
	}
	state.checks = 0
	calls = nil
	if owner, err := startConfiguredControlRuntime(context.Background(), state, nil, deps); owner != nil || err != nil || state.checks != 1 || len(calls) != 0 {
		t.Fatal("default-off desktop performed control work", err)
	}
}

func TestMetadataLimitStartupUsesTypedStaticReasonBeforeProviders(t *testing.T) {
	options, err := parseNearbyControlOptions(controlListenArgs())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		cause error
		typed bool
	}{
		{"typed", localfile.ErrSizeLimit, true},
		{"wrapped", fmt.Errorf("PRIVATE-path/key: %w", localfile.ErrSizeLimit), true},
		{"same_text", errors.New(localfile.ErrSizeLimit.Error()), false},
		{"unknown", errors.New("PRIVATE-unknown"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &fakeStartupConfiguration{err: tc.cause}
			deps := nearbyControlDependencies{path: func() (string, error) { t.Fatal("failed settings reached providers"); return "", nil }}
			for _, opts := range []*nearbyControlOptions{nil, options} {
				owner, err := startConfiguredControlRuntime(context.Background(), state, opts, deps)
				if owner != nil || !errors.Is(err, errDesktopConfiguration) || strings.Contains(err.Error(), "PRIVATE") || errors.Is(err, errDesktopMetadataLimit) != tc.typed {
					t.Fatal("typed limit reason or sanitization changed", err)
				}
				if strings.Contains(err.Error(), "8 MiB") != tc.typed {
					t.Fatal("raw error text was treated as a trusted limit")
				}
			}
			if state.checks != 2 {
				t.Fatal("startup status not checked once per attempt")
			}
		})
	}
}
