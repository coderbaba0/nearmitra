package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/audioipc"
	"nearmitra-windows-app/runtime/extensions"
	"nearmitra-windows-app/runtime/runtimeoptions"
)

func forbidden(t *testing.T) dependencies {
	t.Helper()
	return dependencies{
		bootstrap: func(context.Context) audioipc.UIBootstrap { t.Fatal("unexpected IPC"); return audioipc.UIBootstrap{} },
		profiles: func([]string, []string) (*extensions.LocalAdapterCatalog, error) {
			t.Fatal("unexpected profile read")
			return nil, nil
		},
		newHost: func(*extensions.LocalAdapterCatalog) (coreHost, error) {
			t.Fatal("unexpected runtime construction")
			return nil, nil
		},
		command: func(context.Context, string, *extensions.ExternalSelection, io.Writer, io.Writer) int {
			t.Fatal("unexpected command execution")
			return 1
		},
	}
}

func TestCoreInvalidOptionsHaveNoIO(t *testing.T) {
	cases := [][]string{
		{"--tray"}, {"--nearby-control-init"}, {"--nearby-control-listen=127.0.0.1:49999"},
		{"--headless", "--headless"}, {"--headless=true"}, {"--headless", "--runtime-command=status"},
		{"--runtime-command=status", "--external-http-profile=private.json"},
		{"--runtime-command=read_selected"}, {"--runtime-command=pull_model"},
		{"--runtime-command=detach"}, {"--unknown"}, {"--external-http-profile"},
		{"--external-http-profile=private.json", "--external-composite-profile=PRIVATE.JSON"},
		{"--external-http-profile=private\x00.json"},
	}
	var overCount []string
	for i := 0; i < runtimeoptions.MaxExternalProfiles+1; i++ {
		overCount = append(overCount, fmt.Sprintf("--external-http-profile=%d.json", i))
	}
	cases = append(cases, overCount)
	for i, args := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			var out, diagnostics bytes.Buffer
			if code := run(context.Background(), args, &out, &diagnostics, forbidden(t)); code != 2 || out.Len() != 0 || diagnostics.Len() == 0 || strings.Contains(diagnostics.String(), "private") {
				t.Fatal("invalid mode touched IO, lost static failure or exposed a private path", code)
			}
		})
	}
}

type fakeHost struct {
	stop     func()
	trace    *[]string
	runError error
}

func (f *fakeHost) SetShutdownRequest(stop func()) {
	*f.trace = append(*f.trace, "shutdown-binding")
	f.stop = stop
}

func (f *fakeHost) Run(ctx context.Context) error {
	*f.trace = append(*f.trace, "run")
	f.stop()
	if ctx.Err() != context.Canceled {
		return errors.New("shutdown did not cancel this runtime's root")
	}
	return f.runError
}

func TestCoreDefaultAndExplicitHeadlessUseOneComposition(t *testing.T) {
	for _, args := range [][]string{nil, {"--headless"}, {"--external-http-profile=temperature.json", "--external-composite-profile=derived.json"}} {
		t.Run(fmt.Sprint(len(args)), func(t *testing.T) {
			deps := forbidden(t)
			var trace []string
			catalog := &extensions.LocalAdapterCatalog{}
			owner := &fakeHost{trace: &trace, runError: context.Canceled}
			deps.bootstrap = func(context.Context) audioipc.UIBootstrap {
				trace = append(trace, "bootstrap")
				return audioipc.UIBootstrap{}
			}
			deps.profiles = func(httpProfiles, composites []string) (*extensions.LocalAdapterCatalog, error) {
				trace = append(trace, "profiles")
				if len(args) == 2 && (!reflect.DeepEqual(httpProfiles, []string{"temperature.json"}) || !reflect.DeepEqual(composites, []string{"derived.json"})) {
					t.Fatal("canonical profile selection changed")
				}
				return catalog, nil
			}
			deps.newHost = func(got *extensions.LocalAdapterCatalog) (coreHost, error) {
				trace = append(trace, "construct")
				if got != catalog {
					t.Fatal("composition replaced the validated catalog")
				}
				return owner, nil
			}
			var out, diagnostics bytes.Buffer
			if code := run(context.Background(), args, &out, &diagnostics, deps); code != 0 || out.Len()+diagnostics.Len() != 0 {
				t.Fatal("headless startup/shutdown failed", code, diagnostics.String())
			}
			want := []string{"bootstrap", "profiles", "construct", "shutdown-binding", "run"}
			if !reflect.DeepEqual(trace, want) {
				t.Fatal("Core created competing or reordered owners", trace)
			}
		})
	}
}

func TestCoreCommandsDelegateWithoutStartingRuntime(t *testing.T) {
	selection := &extensions.ExternalSelection{Operation: resource.OperationRef{ExtensionID: "extension", OperationID: "temperature.read", DeviceID: "key", SourceID: "sensor"}, Incarnation: strings.Repeat("a", 64), PairingGeneration: 2}
	for _, operation := range []string{"status", "read_cached", "read_selected", "revoke_selected", "shutdown"} {
		t.Run(operation, func(t *testing.T) {
			args := []string{"--runtime-command=" + operation}
			var want *extensions.ExternalSelection
			if operation == "read_selected" || operation == "revoke_selected" {
				want = selection
				args = append(args, "--selection="+runtimeoptions.SelectionArgument(selection))
			}
			deps := forbidden(t)
			calls := 0
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			deps.command = func(got context.Context, command string, picked *extensions.ExternalSelection, out, diagnostics io.Writer) int {
				calls++
				if got != ctx || command != operation || !reflect.DeepEqual(picked, want) {
					t.Fatal("canonical command context/selection changed")
				}
				return 7
			}
			var out, diagnostics bytes.Buffer
			if code := run(ctx, args, &out, &diagnostics, deps); code != 7 || calls != 1 || out.Len()+diagnostics.Len() != 0 {
				t.Fatal("command was retried or started a competing runtime", code, calls)
			}
		})
	}
}

func TestCoreExistingAuthorityRefusesAnotherHost(t *testing.T) {
	deps := forbidden(t)
	deps.bootstrap = func(context.Context) audioipc.UIBootstrap { return audioipc.UIBootstrap{Available: true} }
	var out, diagnostics bytes.Buffer
	if code := run(context.Background(), nil, &out, &diagnostics, deps); code != 1 || out.Len() != 0 || diagnostics.Len() == 0 {
		t.Fatal("existing same-user runtime was replaced", code)
	}
}

func TestCoreCancelledStartupHasNoIO(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, diagnostics bytes.Buffer
	if code := run(ctx, nil, &out, &diagnostics, forbidden(t)); code != 0 || out.Len()+diagnostics.Len() != 0 {
		t.Fatal("pre-cancelled root started work", code)
	}
	if code := run(nil, nil, &out, &diagnostics, forbidden(t)); code != 1 {
		t.Fatal("nil context accepted", code)
	}
}

func TestCoreFailuresRemainStaticAndDoNotFallback(t *testing.T) {
	for _, stage := range []string{"profiles", "construct", "run", "joined_cleanup"} {
		t.Run(stage, func(t *testing.T) {
			deps := forbidden(t)
			deps.bootstrap = func(context.Context) audioipc.UIBootstrap { return audioipc.UIBootstrap{} }
			deps.profiles = func([]string, []string) (*extensions.LocalAdapterCatalog, error) {
				if stage == "profiles" {
					return nil, errors.New("PRIVATE profile body")
				}
				return nil, nil
			}
			deps.newHost = func(*extensions.LocalAdapterCatalog) (coreHost, error) {
				if stage == "construct" {
					return nil, errors.New("PRIVATE native path")
				}
				var trace []string
				runError := errors.New("PRIVATE provider error")
				if stage == "joined_cleanup" {
					runError = errors.Join(context.Canceled, errors.New("PRIVATE cleanup failure"))
				}
				return &fakeHost{trace: &trace, runError: runError}, nil
			}
			var out, diagnostics bytes.Buffer
			code := run(context.Background(), nil, &out, &diagnostics, deps)
			want := 1
			if stage == "profiles" {
				want = 2
			}
			if code != want || out.Len() != 0 || diagnostics.Len() == 0 || strings.Contains(diagnostics.String(), "PRIVATE") {
				t.Fatal("failed startup/run leaked private details or used a fallback", code)
			}
		})
	}
}
