package nearbytransport

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSharedStreamDialerPassesBoundedContextAndRouteMetadata(t *testing.T) {
	d := streamDialer{slots: make(chan struct{}, 1)}
	local := streamAddr{network: "rfcomm", value: "windows"}
	remote := streamAddr{network: "rfcomm", value: "01:23:45:67:89:AB:7"}
	called := 0
	conn, err := d.dial(context.Background(), func(ctx context.Context) (streamDevice, error) {
		called++
		deadline, ok := ctx.Deadline()
		if !ok || time.Until(deadline) > openTimeout || time.Until(deadline) <= 0 {
			t.Error("native open did not receive the bounded dial context")
		}
		return &fakeSerial{}, nil
	}, local, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if called != 1 || conn.LocalAddr() != local || conn.RemoteAddr() != remote {
		t.Fatal("provider or selected route metadata changed")
	}
	if conn.LocalAddr().Network() != "rfcomm" || conn.RemoteAddr().String() != remote.value {
		t.Fatal("route metadata was interpreted as an identity")
	}
}

func TestSharedStreamDialersShareNativeAdmission(t *testing.T) {
	slots := make(chan struct{}, 1)
	one, two := streamDialer{slots: slots}, streamDialer{slots: slots}
	local, remote := streamAddr{network: "serial", value: "windows:COM7"}, streamAddr{network: "serial", value: "selected:COM7"}
	conn, err := one.dial(context.Background(), func(context.Context) (streamDevice, error) { return &fakeSerial{}, nil }, local, remote)
	if err != nil {
		t.Fatal(err)
	}
	opens := 0
	if _, err := two.dial(context.Background(), func(context.Context) (streamDevice, error) { opens++; return &fakeSerial{}, nil }, local, remote); !errors.Is(err, ErrBusy) {
		t.Fatalf("second provider bypassed shared admission: %v", err)
	}
	if opens != 0 {
		t.Fatal("busy route reached a native provider")
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	if len(slots) != 0 {
		t.Fatal("completed close did not release shared admission")
	}
}
