package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/nearbycontrol"
	"nearmitra-windows-app/transports/nearbytransport"
)

func rfcommControlArgs() []string {
	return []string{"--nearby-control-rfcomm-check=01:23:45:67:89:AB", "--nearby-control-channel=7", "--nearby-control-server-pin=" + strings.Repeat("a", 64)}
}

func TestNearbyRFCOMMMaintenanceRequiresExplicitSelection(t *testing.T) {
	opts, err := parseNearbyControlOptions(append(rfcommControlArgs(), "--tray"))
	if err != nil || opts.mode != "rfcomm-check" || opts.address != "" || opts.serial.Port != "" || opts.rfcomm != (nearbytransport.RFCOMMEndpoint{Address: "01:23:45:67:89:AB", Channel: 7}) {
		t.Fatal("explicit RFCOMM selection failed", opts, err)
	}
	for _, change := range []struct {
		index int
		value string
	}{
		{0, "--nearby-control-rfcomm-check=00:00:00:00:00:00"},
		{0, "--nearby-control-rfcomm-check=01:23:45:67:89:ab"},
		{0, "--nearby-control-rfcomm-check=192.168.1.2:43921"},
		{1, "--nearby-control-channel=0"}, {1, "--nearby-control-channel=31"},
		{1, "--nearby-control-channel=257"}, {1, "--nearby-control-channel=-1"},
		{2, "--nearby-control-server-pin=invalid"},
	} {
		args := rfcommControlArgs()
		args[change.index] = change.value
		if opts, err := parseNearbyControlOptions(args); err == nil || opts != nil {
			t.Fatal("unsafe RFCOMM options accepted", args)
		}
	}
	for _, args := range [][]string{
		rfcommControlArgs()[:2], {rfcommControlArgs()[0], rfcommControlArgs()[2]},
		append(rfcommControlArgs(), "--nearby-control-channel=1"),
		append(rfcommControlArgs(), "--nearby-control-serial-check=COM7"),
		append(rfcommControlArgs(), "--nearby-control-check=127.0.0.1:43921"),
		append(controlListenArgs(), "--nearby-control-channel=7"),
	} {
		if opts, err := parseNearbyControlOptions(args); err == nil || opts != nil {
			t.Fatal("mixed or partial route selected", args)
		}
	}
}

func TestNearbyRFCOMMMaintenanceOneBoundedCheckWithoutFallback(t *testing.T) {
	opts, err := parseNearbyControlOptions(rfcommControlArgs())
	if err != nil {
		t.Fatal(err)
	}
	identity := &nearbycontrol.Identity{}
	var calls []string
	deps := nearbyControlDependencies{
		path: func() (string, error) { calls = append(calls, "path"); return "fixture-v1-namespace", nil },
		load: func(path string) (*nearbycontrol.Identity, error) {
			if path != "fixture-v1-namespace" {
				t.Fatal("changed identity namespace")
			}
			calls = append(calls, "load")
			return identity, nil
		},
		describe: func(context.Context, string, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			t.Fatal("RFCOMM fell back to TCP")
			return nearbycontrol.Description{}, nil
		},
		describeSerial: func(context.Context, nearbytransport.SerialEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			t.Fatal("RFCOMM fell back to serial")
			return nearbycontrol.Description{}, nil
		},
		describeRFCOMM: func(ctx context.Context, endpoint nearbytransport.RFCOMMEndpoint, got *nearbycontrol.Identity, pin string) (nearbycontrol.Description, error) {
			calls = append(calls, "rfcomm")
			until, ok := ctx.Deadline()
			if !ok || time.Until(until) > 5*time.Second || endpoint != opts.rfcomm || got != identity || pin != opts.serverPin {
				t.Fatal("route/key/deadline binding changed")
			}
			return nearbycontrol.Description{Version: 1, Operation: nearbycontrol.DescribeOperation}, nil
		},
	}
	var stdout, stderr bytes.Buffer
	if handled, code := runControlMaintenance(context.Background(), opts, deps, &stdout, &stderr); !handled || code != 0 || strings.Join(calls, ",") != "path,load,rfcomm" || !strings.Contains(stdout.String(), nearbycontrol.DescribeOperation) || stderr.Len() != 0 {
		t.Fatal("RFCOMM maintenance path failed", calls, stderr.String())
	}
	for _, failure := range []error{nearbytransport.ErrRFCOMMNotPaired, nearbytransport.ErrRFCOMMAmbiguousRadio, context.DeadlineExceeded, errors.New("fixture-private-route-details")} {
		deps.describeRFCOMM = func(context.Context, nearbytransport.RFCOMMEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			calls = append(calls, "rfcomm")
			return nearbycontrol.Description{}, failure
		}
		calls = nil
		stdout.Reset()
		stderr.Reset()
		if _, code := runControlMaintenance(context.Background(), opts, deps, &stdout, &stderr); code == 0 || stdout.Len() != 0 || strings.Contains(stderr.String(), "fixture-private") || strings.Join(calls, ",") != "path,load,rfcomm" {
			t.Fatal("failure reused result, leaked data or tried another route", failure)
		}
		if failure == nearbytransport.ErrRFCOMMNotPaired && !strings.Contains(stderr.String(), "cached Windows bond") || failure == nearbytransport.ErrRFCOMMAmbiguousRadio && !strings.Contains(stderr.String(), "multiple local radios") || failure == context.DeadlineExceeded && !strings.Contains(stderr.String(), "cleanup may still be pending") {
			t.Fatal("safe actionable failure reason was lost", stderr.String())
		}
	}
	deps.load = func(string) (*nearbycontrol.Identity, error) {
		calls = append(calls, "load")
		return nil, errors.New("invalid identity")
	}
	calls = nil
	if _, code := runControlMaintenance(context.Background(), opts, deps, &stdout, &stderr); code == 0 || strings.Join(calls, ",") != "path,load" {
		t.Fatal("invalid identity opened Bluetooth")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls = nil
	if _, code := runControlMaintenance(ctx, opts, deps, &stdout, &stderr); code == 0 || len(calls) != 0 {
		t.Fatal("cancelled check did native or identity work")
	}
}
