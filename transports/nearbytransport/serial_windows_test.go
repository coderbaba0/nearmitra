//go:build windows

package nearbytransport

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/protocols/nearbycontrol"
)

func TestSerialDCBWin32ABIAndFixedProfile(t *testing.T) {
	state := serialDCB{}
	if unsafe.Sizeof(state) != 28 || unsafe.Offsetof(state.Flags) != 8 ||
		unsafe.Offsetof(state.ByteSize) != 18 || unsafe.Offsetof(state.StopBits) != 20 ||
		unsafe.Offsetof(state.Reserved1) != 26 {
		t.Fatal("serial DCB does not match the Windows SDK ABI")
	}
	state.Flags, state.Reserved, state.Reserved1 = ^uint32(0), ^uint16(0), ^uint16(0)
	state.ByteSize, state.Parity, state.StopBits = 5, 2, 2
	configureSerialDCB(&state, 115200)
	if state.Length != 28 || state.Baud != 115200 || state.Flags != 1 ||
		state.ByteSize != 8 || state.Parity != 0 || state.StopBits != 0 ||
		state.Reserved != 0 || state.Reserved1 != 0 {
		t.Fatalf("profile must be fixed 8N1/binary, without flow control, DTR or RTS: %+v", state)
	}
}

func TestSelectedSerialPublicPathUsesStrictMutualTLS(t *testing.T) {
	for _, replacement := range []bool{false, true} {
		name := "approved"
		if replacement {
			name = "replacement"
		}
		t.Run(name, func(t *testing.T) {
			profile := t.TempDir()
			serverPath, clientPath := filepath.Join(profile, "server.dpapi"), filepath.Join(profile, "client.dpapi")
			serverPin, err := nearbycontrol.ProvisionIdentity(serverPath)
			if err != nil {
				t.Fatal(err)
			}
			clientPin, err := nearbycontrol.ProvisionIdentity(clientPath)
			if err != nil {
				t.Fatal(err)
			}
			serverID, err := nearbycontrol.LoadIdentity(serverPath)
			if err != nil {
				t.Fatal(err)
			}
			clientID, err := nearbycontrol.LoadIdentity(clientPath)
			if err != nil {
				t.Fatal(err)
			}
			server, err := nearbycontrol.Start(context.Background(), nearbycontrol.Config{Address: "127.0.0.1:0", ApprovedPeerPin: clientPin, Scope: nearbycontrol.DescribeOperation, Lifetime: time.Minute}, serverID)
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			// A loopback socket stands in for OS serial I/O. The public DialSerial
			// -> owned stream -> actual TLS/challenge path is exercised; COM is not.
			raw, err := net.DialTimeout("tcp4", server.Addr().String(), time.Second)
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			_ = raw.SetDeadline(time.Now().Add(2 * time.Second))
			device := &fakeSerial{readFn: func(p []byte, _ <-chan struct{}) (int, error) { return raw.Read(p) }, writeFn: func(p []byte, _ <-chan struct{}) (int, error) { return raw.Write(p) }, closeFn: raw.Close}
			previous := nativeSerialDialer
			nativeSerialDialer = serialDialer{open: func(endpoint SerialEndpoint) (streamDevice, error) {
				if endpoint != testEndpoint {
					t.Error("selected route changed")
				}
				return device, nil
			}, slots: make(chan struct{}, 1)}
			defer func() { nativeSerialDialer = previous }()
			stream, err := DialSerial(context.Background(), testEndpoint)
			if err != nil {
				t.Fatal(err)
			}
			if replacement {
				serverPin = clientPin
			}
			got, err := nearbycontrol.DescribeConn(context.Background(), stream, clientID, serverPin)
			if replacement {
				if err == nil || got != (nearbycontrol.Description{}) {
					t.Fatal("serial route substituted for server identity")
				}
			} else if err != nil || got.Operation != nearbycontrol.DescribeOperation || got.Profile != "nearmitra-nearby-control/1" {
				t.Fatalf("serial/TLS protocol path failed: %+v %v", got, err)
			}
			if device.closes.Load() != 1 || len(nativeSerialDialer.slots) != 0 {
				t.Fatal("consumed serial session escaped cleanup")
			}
		})
	}
}

func TestSerialOverlappedIOUsingOnlyTemporaryFile(t *testing.T) {
	// Exercise the real NULL-count Win32 syscall/completion boundary. This is a
	// disposable ordinary file, not a communications port or physical resource.
	path := filepath.Join(t.TempDir(), "overlapped-fixture.txt")
	if err := os.WriteFile(path, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		t.Fatal(err)
	}
	device := &windowsSerial{handle: h}
	defer device.close()
	buffer := make([]byte, 3)
	if n, err := device.transfer(buffer, make(chan struct{}), true); err != nil || n != 3 || string(buffer) != "abc" {
		t.Fatalf("native temporary-file read: %d %q %v", n, buffer, err)
	}
	if n, err := device.transfer([]byte("xyz"), make(chan struct{}), false); err != nil || n != 3 {
		t.Fatalf("native temporary-file write: %d %v", n, err)
	}
	if n, err := device.transfer(buffer, make(chan struct{}), true); err != nil || n != 3 || string(buffer) != "xyz" {
		t.Fatalf("native completion readback: %d %q %v", n, buffer, err)
	}
}

func TestSerialNativeCompletionUsesOverlappedResultForByteCount(t *testing.T) {
	for _, read := range []bool{false, true} {
		for _, pending := range []bool{false, true} {
			name := "write"
			if read {
				name = "read"
			}
			if pending {
				name += " pending"
			} else {
				name += " immediate"
			}
			t.Run(name, func(t *testing.T) {
				issued, completed := 0, 0
				issue := func(_ windows.Handle, p []byte, count *uint32, overlap *windows.Overlapped) error {
					issued++
					if count != nil || overlap == nil || overlap.HEvent == 0 {
						t.Error("async count pointer or completion event invalid")
					}
					if read {
						copy(p, "abc")
					}
					if pending {
						if err := windows.SetEvent(overlap.HEvent); err != nil {
							t.Fatal(err)
						}
						return windows.ERROR_IO_PENDING
					}
					return nil
				}
				calls := serialIOCalls{read: issue, write: issue, result: func(_ windows.Handle, _ *windows.Overlapped, count *uint32, wait bool) error {
					completed++
					if wait {
						t.Error("completion attempted unbounded wait")
					}
					*count = 3
					return nil
				}, cancel: func(windows.Handle, *windows.Overlapped) error { t.Error("completed operation cancelled"); return nil }}
				buffer := make([]byte, 8)
				n, err := (&windowsSerial{}).transferWith(buffer, make(chan struct{}), read, calls)
				if err != nil || n != 3 || issued != 1 || completed != 1 || read && string(buffer[:n]) != "abc" {
					t.Fatalf("count/completion mismatch: %d %v %d %d", n, err, issued, completed)
				}
			})
		}
	}
}

func TestSerialNativeCancellationWaitsForActualCompletion(t *testing.T) {
	cancel := make(chan struct{})
	var event windows.Handle
	requested, completed := 0, 0
	issue := func(_ windows.Handle, _ []byte, count *uint32, overlap *windows.Overlapped) error {
		if count != nil {
			t.Error("async byte count must be NULL")
		}
		event = overlap.HEvent
		close(cancel)
		return windows.ERROR_IO_PENDING
	}
	calls := serialIOCalls{read: issue, write: issue, cancel: func(_ windows.Handle, overlap *windows.Overlapped) error {
		requested++
		if completed != 0 || overlap.HEvent != event {
			t.Error("cancellation lost operation ownership")
		}
		return windows.SetEvent(event)
	}, result: func(_ windows.Handle, _ *windows.Overlapped, _ *uint32, wait bool) error {
		completed++
		if requested != 1 || wait {
			t.Error("completion skipped cancellation or used unbounded wait")
		}
		return windows.ERROR_OPERATION_ABORTED
	}}
	n, err := (&windowsSerial{}).transferWith(make([]byte, 8), cancel, true, calls)
	if !errors.Is(err, windows.ERROR_OPERATION_ABORTED) || n != 0 || requested != 1 || completed != 1 {
		t.Fatalf("cancellation/completion mismatch: %d %v %d %d", n, err, requested, completed)
	}
}
