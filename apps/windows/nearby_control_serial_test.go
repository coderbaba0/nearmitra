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

func serialControlArgs() []string {
	return []string{"--nearby-control-serial-check=COM7", "--nearby-control-baud=115200", "--nearby-control-server-pin=" + strings.Repeat("a", 64)}
}

func TestNearbySerialMaintenanceRequiresExplicitSelection(t *testing.T) {
	opts, err := parseNearbyControlOptions(append(serialControlArgs(), "--tray"))
	if err != nil || opts.mode != "serial-check" || opts.address != "" || opts.serial != (nearbytransport.SerialEndpoint{Port: "COM7", Baud: 115200}) {
		t.Fatal("explicit serial route selection failed", opts, err)
	}
	for _, change := range []struct {
		index int
		value string
	}{
		{0, "--nearby-control-serial-check=COM0"},
		{0, "--nearby-control-serial-check=COM257"},
		{0, "--nearby-control-serial-check=\\\\.\\COM7"},
		{0, "--nearby-control-serial-check=192.168.1.2:43921"},
		{1, "--nearby-control-baud=0"},
		{1, "--nearby-control-baud=4295082496"}, // must not wrap to 115200
		{1, "--nearby-control-baud=-1"},
		{2, "--nearby-control-server-pin=invalid"},
	} {
		args := serialControlArgs()
		args[change.index] = change.value
		if opts, err := parseNearbyControlOptions(args); err == nil || opts != nil {
			t.Fatal("invalid serial selection accepted", args)
		}
	}
	for _, args := range [][]string{
		serialControlArgs()[:2],
		{serialControlArgs()[0], serialControlArgs()[2]},
		append(serialControlArgs(), "--nearby-control-check=127.0.0.1:43921"),
		append(serialControlArgs(), "--nearby-control-baud=9600"),
		append(controlListenArgs(), "--nearby-control-baud=115200"),
	} {
		if opts, err := parseNearbyControlOptions(args); err == nil || opts != nil {
			t.Fatal("mixed or incomplete authorization accepted", args)
		}
	}
}

func TestNearbySerialMaintenanceOneBoundedCheckUsesSeparateRouteAndKey(t *testing.T) {
	opts, err := parseNearbyControlOptions(serialControlArgs())
	if err != nil {
		t.Fatal(err)
	}
	id := &nearbycontrol.Identity{}
	var calls []string
	deps := nearbyControlDependencies{
		path: func() (string, error) { calls = append(calls, "path"); return "fixture-new-namespace", nil },
		load: func(path string) (*nearbycontrol.Identity, error) {
			if path != "fixture-new-namespace" {
				t.Fatal("unexpected identity namespace")
			}
			calls = append(calls, "load")
			return id, nil
		},
		describe: func(context.Context, string, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
			t.Fatal("serial check fell back to TCP")
			return nearbycontrol.Description{}, nil
		},
		describeSerial: func(ctx context.Context, endpoint nearbytransport.SerialEndpoint, got *nearbycontrol.Identity, pin string) (nearbycontrol.Description, error) {
			calls = append(calls, "serial")
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > 5*time.Second || got != id || endpoint != opts.serial || pin != opts.serverPin {
				t.Fatal("lost timeout, selected route or approved identity")
			}
			return nearbycontrol.Description{Version: 1, Operation: nearbycontrol.DescribeOperation}, nil
		},
	}
	var stdout, stderr bytes.Buffer
	if handled, code := runControlMaintenance(context.Background(), opts, deps, &stdout, &stderr); !handled || code != 0 || strings.Join(calls, ",") != "path,load,serial" || !strings.Contains(stdout.String(), nearbycontrol.DescribeOperation) || stderr.Len() != 0 {
		t.Fatal("explicit maintenance sequence failed", calls, stdout.String(), stderr.String())
	}
	deps.describeSerial = func(context.Context, nearbytransport.SerialEndpoint, *nearbycontrol.Identity, string) (nearbycontrol.Description, error) {
		calls = append(calls, "serial")
		return nearbycontrol.Description{}, errors.New("fixture-private-route-and-driver-details")
	}
	calls, stdout, stderr = nil, bytes.Buffer{}, bytes.Buffer{}
	if _, code := runControlMaintenance(context.Background(), opts, deps, &stdout, &stderr); code == 0 || stdout.Len() != 0 || strings.Contains(stderr.String(), "fixture-private") || strings.Join(calls, ",") != "path,load,serial" {
		t.Fatal("failed serial read leaked data, retried, or fell back")
	}
	deps.load = func(string) (*nearbycontrol.Identity, error) {
		calls = append(calls, "load")
		return nil, errors.New("invalid identity")
	}
	calls = nil
	if _, code := runControlMaintenance(context.Background(), opts, deps, &stdout, &stderr); code == 0 || strings.Join(calls, ",") != "path,load" {
		t.Fatal("failed identity load opened serial transport")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls = nil
	if _, code := runControlMaintenance(ctx, opts, deps, &stdout, &stderr); code == 0 || len(calls) != 0 {
		t.Fatal("cancelled check touched identity or port")
	}
}
