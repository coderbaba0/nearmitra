//go:build windows

package nearbytransport

import (
	"context"
	"errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/protocols/nearbycontrol"
)

const fixtureLocalRadio uint64 = 0x102030405060
const fixtureRemoteRadio uint64 = 0xAABBCCDDEEFF

func rfcommFixtureEndpoint() RFCOMMEndpoint {
	return RFCOMMEndpoint{Address: "AA:BB:CC:DD:EE:FF", Channel: 7}
}

// The native-call seam never opens a Bluetooth socket or queries a real radio.
type fakeRFCOMMSockets struct {
	calls           []string
	fail            string
	bondErr         error
	bondCleanup     func() error
	connectErr      error
	startupErrOwned bool
	pollFn          func(bool) (bool, error)
	recvFn          func([]byte) (int, error)
	sendFn          func([]byte) (int, error)
	bound           windows.SockaddrBth
	connected       windows.SockaddrBth
}

func (f *fakeRFCOMMSockets) call(name string) error {
	f.calls = append(f.calls, name)
	if f.fail == name {
		return errors.New("synthetic native failure")
	}
	return nil
}
func (f *fakeRFCOMMSockets) pairedRadio(_ context.Context, remote uint64) (uint64, func() error, error) {
	if remote != fixtureRemoteRadio {
		return 0, nil, errors.New("wrong selected address")
	}
	_ = f.call("bond")
	return fixtureLocalRadio, f.bondCleanup, f.bondErr
}
func (f *fakeRFCOMMSockets) startup() (bool, error) {
	err := f.call("startup")
	if f.startupErrOwned {
		return true, errors.New("owned WSA version mismatch")
	}
	return err == nil, err
}
func (f *fakeRFCOMMSockets) cleanup() error { return f.call("cleanup") }
func (f *fakeRFCOMMSockets) socket() (windows.Handle, error) {
	if err := f.call("socket"); err != nil {
		return windows.InvalidHandle, err
	}
	return 123, nil
}
func (f *fakeRFCOMMSockets) nonblocking(windows.Handle) error { return f.call("nonblocking") }
func (f *fakeRFCOMMSockets) bind(_ windows.Handle, address *windows.SockaddrBth) error {
	f.bound = *address
	return f.call("bind")
}
func (f *fakeRFCOMMSockets) connect(_ windows.Handle, address *windows.SockaddrBth) error {
	f.connected = *address
	if err := f.call("connect"); err != nil {
		return err
	}
	return f.connectErr
}
func (f *fakeRFCOMMSockets) poll(_ windows.Handle, write bool) (bool, error) {
	if err := f.call("poll"); err != nil {
		return false, err
	}
	if f.pollFn != nil {
		return f.pollFn(write)
	}
	return true, nil
}
func (f *fakeRFCOMMSockets) socketError(windows.Handle) error { return f.call("socket error") }
func (f *fakeRFCOMMSockets) recv(_ windows.Handle, buffer []byte) (int, error) {
	if err := f.call("recv"); err != nil {
		return 0, err
	}
	if f.recvFn != nil {
		return f.recvFn(buffer)
	}
	return 0, windows.WSAEWOULDBLOCK
}
func (f *fakeRFCOMMSockets) send(_ windows.Handle, buffer []byte) (int, error) {
	if err := f.call("send"); err != nil {
		return 0, err
	}
	if f.sendFn != nil {
		return f.sendFn(buffer)
	}
	return len(buffer), nil
}
func (f *fakeRFCOMMSockets) closeSocket(windows.Handle) error { return f.call("close") }

func TestRFCOMMNativeOpenPinsLocalRadioRemoteAddressAndChannel(t *testing.T) {
	fake := &fakeRFCOMMSockets{connectErr: windows.WSAEWOULDBLOCK}
	device, err := openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
	if err != nil {
		t.Fatal(err)
	}
	if fake.bound.BtAddr != fixtureLocalRadio || fake.bound.Port != 0 || fake.bound.ServiceClassId != (windows.GUID{}) ||
		fake.connected.BtAddr != fixtureRemoteRadio || fake.connected.Port != 7 || fake.connected.ServiceClassId != (windows.GUID{}) {
		t.Fatal("cached radio or selected remote endpoint was substituted")
	}
	want := []string{"bond", "startup", "socket", "nonblocking", "bind", "connect", "poll", "socket error"}
	if !reflect.DeepEqual(fake.calls, want) {
		t.Fatal("native setup order changed", fake.calls)
	}
	if err := device.close(); err != nil {
		t.Fatal(err)
	}
	if err := device.close(); err != nil || !reflect.DeepEqual(fake.calls[len(want):], []string{"close", "cleanup"}) {
		t.Fatal("native cleanup was not exactly once", fake.calls, err)
	}
}

func TestRFCOMMNativeValidationAndCancellationAvoidSocketCalls(t *testing.T) {
	for _, mode := range []string{"invalid", "cancelled", "unpaired", "ambiguous", "bond cleanup"} {
		t.Run(mode, func(t *testing.T) {
			fake := &fakeRFCOMMSockets{}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			endpoint := rfcommFixtureEndpoint()
			switch mode {
			case "invalid":
				endpoint.Address = "aa:bb:cc:dd:ee:ff"
			case "cancelled":
				cancel()
			case "unpaired":
				fake.bondErr = ErrRFCOMMNotPaired
			case "ambiguous":
				fake.bondErr = ErrRFCOMMAmbiguousRadio
			case "bond cleanup":
				fake.bondCleanup = func() error { return errors.New("cleanup not established") }
			}
			device, err := openWindowsRFCOMMWith(ctx, endpoint, fake)
			if err == nil {
				t.Fatal("invalid, cancelled or unapproved native route opened")
			}
			if device != nil {
				closeErr := device.close()
				if (mode == "bond cleanup") != (closeErr != nil) {
					t.Fatal("metadata cleanup failure was lost", closeErr)
				}
			}
			for _, call := range fake.calls {
				if call != "bond" {
					t.Fatal("rejected selection touched Winsock", fake.calls)
				}
			}
		})
	}
}

func TestRFCOMMNativeSetupFailuresKeepCleanupOwner(t *testing.T) {
	for _, failure := range []string{"startup", "socket", "nonblocking", "bind", "connect", "poll", "socket error"} {
		t.Run(failure, func(t *testing.T) {
			fake := &fakeRFCOMMSockets{fail: failure, connectErr: windows.WSAEWOULDBLOCK}
			device, err := openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
			if err == nil || device == nil {
				t.Fatal("setup failure lost its admitted cleanup owner", device, err)
			}
			if err := device.close(); err != nil {
				t.Fatal(err)
			}
			closed, cleaned := false, false
			for _, call := range fake.calls {
				closed = closed || call == "close"
				cleaned = cleaned || call == "cleanup"
			}
			if closed != (failure != "startup" && failure != "socket") || cleaned != (failure != "startup") {
				t.Fatal("socket and WSA references were not matched", fake.calls)
			}
		})
	}
	for _, failure := range []string{"close", "cleanup"} {
		fake := &fakeRFCOMMSockets{}
		device, err := openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
		if err != nil {
			t.Fatal(err)
		}
		fake.fail = failure
		if device.close() == nil || device.close() == nil {
			t.Fatal("native cleanup failure was hidden")
		}
		if failure == "close" && fake.calls[len(fake.calls)-1] != "close" {
			t.Fatal("unconfirmed socket close released the WSA reference", fake.calls)
		}
	}
}

func TestRFCOMMNativeConnectCancellationAndNoFallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	fake := &fakeRFCOMMSockets{connectErr: windows.WSAEWOULDBLOCK}
	fake.pollFn = func(write bool) (bool, error) {
		if !write {
			t.Fatal("connect waited for the wrong readiness")
		}
		cancel()
		return true, nil
	}
	device, err := openWindowsRFCOMMWith(ctx, rfcommFixtureEndpoint(), fake)
	if !errors.Is(err, context.Canceled) || device == nil {
		t.Fatal("cancelled connect became a stream", err)
	}
	_ = device.close()
	for _, call := range fake.calls {
		if call == "socket error" {
			t.Fatal("new socket work was issued after cancellation")
		}
	}
}

func TestRFCOMMNativeReadCancellationEOFAndCloseSerialization(t *testing.T) {
	fake := &fakeRFCOMMSockets{}
	device, err := openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
	if err != nil {
		t.Fatal(err)
	}
	d := device.(*windowsRFCOMM)
	polled := make(chan struct{})
	release := make(chan struct{})
	fake.pollFn = func(write bool) (bool, error) {
		if write {
			t.Error("read selected write readiness")
		}
		close(polled)
		<-release
		return false, nil
	}
	cancel := make(chan struct{})
	done := make(chan error, 1)
	go func() { _, err := d.read(make([]byte, 3), cancel); done <- err }()
	<-polled
	close(cancel)
	closed := make(chan error, 1)
	go func() { closed <- d.close() }()
	select {
	case <-closed:
		t.Fatal("closesocket raced an outstanding Winsock select")
	default:
	}
	close(release)
	if err := <-done; !errors.Is(err, net.ErrClosed) {
		t.Fatal("cancelled read returned data", err)
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	before := len(fake.calls)
	if _, err := d.read(make([]byte, 2), make(chan struct{})); !errors.Is(err, net.ErrClosed) {
		t.Fatal("closed native stream accepted new I/O", err)
	}
	if _, err := d.write([]byte("late"), make(chan struct{})); !errors.Is(err, net.ErrClosed) || len(fake.calls) != before {
		t.Fatal("closed native stream issued another Winsock call", err, fake.calls)
	}
	fake = &fakeRFCOMMSockets{recvFn: func([]byte) (int, error) { return 0, nil }}
	device, err = openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
	if err != nil {
		t.Fatal(err)
	}
	defer device.close()
	if n, err := device.read(make([]byte, 4), make(chan struct{})); n != 0 || !errors.Is(err, io.EOF) {
		t.Fatal("remote stream closure was treated as valid data", n, err)
	}
}

func TestRFCOMMNativeWriteCompletesPartialSendsWithoutRepeatingPrefix(t *testing.T) {
	for _, cancelAfterPartial := range []bool{false, true} {
		t.Run(map[bool]string{false: "backpressure", true: "cancel after partial"}[cancelAfterPartial], func(t *testing.T) {
			fake := &fakeRFCOMMSockets{}
			device, err := openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
			if err != nil {
				t.Fatal(err)
			}
			defer device.close()
			cancel := make(chan struct{})
			var inputs []string
			fake.sendFn = func(buffer []byte) (int, error) {
				inputs = append(inputs, string(buffer))
				switch len(inputs) {
				case 1:
					if cancelAfterPartial {
						close(cancel)
					}
					return 2, nil
				case 2:
					return 0, windows.WSAEWOULDBLOCK
				default:
					return len(buffer), nil
				}
			}
			n, err := device.write([]byte("hello"), cancel)
			if cancelAfterPartial {
				if n != 2 || !errors.Is(err, net.ErrClosed) || !reflect.DeepEqual(inputs, []string{"hello"}) {
					t.Fatal("cancelled partial send was repeated or lost progress", n, err, inputs)
				}
			} else if n != 5 || err != nil || !reflect.DeepEqual(inputs, []string{"hello", "llo", "llo"}) {
				t.Fatal("native backpressure produced a short write or resent prefix", n, err, inputs)
			}
		})
	}
}

func TestRFCOMMNativeZeroProgressWriteIsFailure(t *testing.T) {
	fake := &fakeRFCOMMSockets{sendFn: func([]byte) (int, error) { return 0, nil }}
	device, err := openWindowsRFCOMMWith(context.Background(), rfcommFixtureEndpoint(), fake)
	if err != nil {
		t.Fatal(err)
	}
	defer device.close()
	if n, err := device.write([]byte("pending"), make(chan struct{})); n != 0 || !errors.Is(err, io.ErrNoProgress) {
		t.Fatal("zero-progress native write was treated as completed", n, err)
	}
}

func TestRFCOMMNativeCleanupFailureRetainsSharedAdmission(t *testing.T) {
	for _, mode := range []string{"socket close", "owned startup error"} {
		t.Run(mode, func(t *testing.T) {
			fake := &fakeRFCOMMSockets{}
			dialer := streamDialer{slots: make(chan struct{}, 1)}
			if mode == "owned startup error" {
				fake.startupErrOwned = true
				fake.fail = "cleanup"
			}
			conn, err := dialer.dial(context.Background(), func(ctx context.Context) (streamDevice, error) {
				return openWindowsRFCOMMWith(ctx, rfcommFixtureEndpoint(), fake)
			}, streamAddr{network: "rfcomm", value: "fixture"}, streamAddr{network: "rfcomm", value: "fixture"})
			if mode == "owned startup error" {
				if err == nil || conn != nil || len(dialer.slots) != 1 || fake.calls[len(fake.calls)-1] != "cleanup" {
					t.Fatal("failed owned initialization escaped cleanup retention", err, fake.calls)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			fake.fail = "close"
			if conn.Close() == nil || len(dialer.slots) != 1 || fake.calls[len(fake.calls)-1] != "close" {
				t.Fatal("unconfirmed socket close released admission or WSA reference", fake.calls)
			}
		})
	}
}

// Exact SDK layouts; no Bluetooth API is invoked by this test. SOCKADDR_BTH
// is packed to one byte, while BluetoothAPIs.h structures use default packing.
// https://raw.githubusercontent.com/microsoft/win32metadata/main/generation/WinSDK/RecompiledIdlHeaders/um/ws2bth.h
// https://raw.githubusercontent.com/microsoft/win32metadata/main/generation/WinSDK/RecompiledIdlHeaders/um/bluetoothapis.h
func TestRFCOMMWindowsSDKABI(t *testing.T) {
	var bth windows.RawSockaddrBth
	var device rfcommDeviceInfo
	var radio rfcommRadioInfo
	var set rfcommFDSet
	if unsafe.Sizeof(bth) != 30 || unsafe.Offsetof(bth.BtAddr) != 2 || unsafe.Offsetof(bth.ServiceClassId) != 10 || unsafe.Offsetof(bth.Port) != 26 {
		t.Fatal("existing x/sys Bluetooth sockaddr does not match SDK")
	}
	if unsafe.Sizeof(device) != 560 || unsafe.Offsetof(device.Address) != 8 || unsafe.Offsetof(device.Authenticated) != 28 || unsafe.Offsetof(device.Name) != 64 {
		t.Fatal("BLUETOOTH_DEVICE_INFO ABI mismatch")
	}
	if unsafe.Sizeof(radio) != 520 || unsafe.Offsetof(radio.Address) != 8 || unsafe.Offsetof(radio.Class) != 512 || unsafe.Offsetof(radio.LMPVersion) != 516 {
		t.Fatal("BLUETOOTH_RADIO_INFO ABI mismatch")
	}
	width := unsafe.Sizeof(windows.Handle(0))
	if unsafe.Offsetof(set.Sockets) != width || unsafe.Sizeof(set) != width+64*width || unsafe.Sizeof(windows.Timeval{}) != 8 {
		t.Fatal("Winsock fd_set/timeval ABI mismatch")
	}
}

type fakeRFCOMMRadios struct {
	radios        []windows.Handle
	index         int
	paired        map[windows.Handle]bool
	infoFailure   windows.Handle
	infoHook      func()
	closed        []windows.Handle
	findClosed    int
	closeFailure  bool
	queriedRadios []windows.Handle
	firstFailure  bool
	nextFailure   bool
}

func (f *fakeRFCOMMRadios) first() (windows.Handle, windows.Handle, error) {
	if len(f.radios) == 0 {
		return 0, 0, windows.ERROR_NO_MORE_ITEMS
	}
	if f.firstFailure {
		return 800, f.radios[0], windows.ERROR_ACCESS_DENIED
	}
	return 800, f.radios[0], nil
}
func (f *fakeRFCOMMRadios) next(windows.Handle) (windows.Handle, error) {
	f.index++
	if f.index == len(f.radios) {
		return 0, windows.ERROR_NO_MORE_ITEMS
	}
	if f.nextFailure {
		return f.radios[f.index], windows.ERROR_ACCESS_DENIED
	}
	return f.radios[f.index], nil
}
func (f *fakeRFCOMMRadios) deviceInfo(radio windows.Handle, remote uint64) (rfcommDeviceInfo, error) {
	f.queriedRadios = append(f.queriedRadios, radio)
	if f.infoHook != nil {
		f.infoHook()
	}
	if radio == f.infoFailure {
		return rfcommDeviceInfo{}, windows.ERROR_ACCESS_DENIED
	}
	info := rfcommDeviceInfo{Address: remote, Connected: 1, Remembered: 1}
	if f.paired[radio] {
		info.Authenticated = 1
	}
	return info, nil
}
func (f *fakeRFCOMMRadios) radioInfo(radio windows.Handle) (rfcommRadioInfo, error) {
	return rfcommRadioInfo{Address: fixtureLocalRadio + uint64(radio)}, nil
}
func (f *fakeRFCOMMRadios) closeRadio(radio windows.Handle) error {
	f.closed = append(f.closed, radio)
	if f.closeFailure {
		return errors.New("radio close not established")
	}
	return nil
}
func (f *fakeRFCOMMRadios) closeFind(windows.Handle) error { f.findClosed++; return nil }

func TestRFCOMMCachedBondRequiresUniqueRadioAndClosesEveryHandle(t *testing.T) {
	for _, mode := range []string{"one", "unpaired remembered", "ambiguous", "metadata failure", "cancelled", "cleanup failure", "no radios"} {
		t.Run(mode, func(t *testing.T) {
			fake := &fakeRFCOMMRadios{radios: []windows.Handle{41, 42}, paired: map[windows.Handle]bool{42: true}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var want error
			switch mode {
			case "unpaired remembered":
				fake.paired = nil
				want = ErrRFCOMMNotPaired
			case "ambiguous":
				fake.paired[41] = true
				want = ErrRFCOMMAmbiguousRadio
			case "metadata failure":
				fake.infoFailure = 41
				want = ErrRFCOMMUnavailable
			case "cancelled":
				fake.infoHook = cancel
				want = context.Canceled
			case "cleanup failure":
				fake.closeFailure = true
			case "no radios":
				fake.radios = nil
				want = ErrRFCOMMUnavailable
			}
			local, cleanup, err := cachedRFCOMMRadio(ctx, fixtureRemoteRadio, fake)
			if !errors.Is(err, want) || (err == nil && local != fixtureLocalRadio+42) || (err != nil && local != 0) {
				t.Fatal("cached metadata granted an ambiguous or wrong radio", local, err)
			}
			closeErr := cleanup()
			_ = cleanup()
			if (mode == "cleanup failure") != (closeErr != nil) || fake.findClosed != map[bool]int{false: 1, true: 0}[mode == "no radios"] {
				t.Fatal("search cleanup did not run once or lost failure", closeErr, fake.findClosed)
			}
			if mode != "no radios" && !reflect.DeepEqual(fake.closed, fake.radios[:len(fake.closed)]) {
				t.Fatal("radio handles were not all closed exactly once", fake.closed)
			}
			if mode == "cancelled" && len(fake.queriedRadios) != 1 {
				t.Fatal("new metadata queries issued after cancellation")
			}
		})
	}
}

func TestRFCOMMCachedBondEnumerationBoundsAndFailureHandles(t *testing.T) {
	for _, mode := range []string{"first failure", "next failure", "enumeration cap"} {
		t.Run(mode, func(t *testing.T) {
			fake := &fakeRFCOMMRadios{radios: []windows.Handle{41, 42}}
			wantClosed := 2
			switch mode {
			case "first failure":
				fake.firstFailure = true
				wantClosed = 1
			case "next failure":
				fake.nextFailure = true
			case "enumeration cap":
				fake.radios = make([]windows.Handle, 17)
				for i := range fake.radios {
					fake.radios[i] = windows.Handle(i + 1)
				}
				wantClosed = 17
			}
			local, cleanup, err := cachedRFCOMMRadio(context.Background(), fixtureRemoteRadio, fake)
			if local != 0 || !errors.Is(err, ErrRFCOMMUnavailable) || cleanup() != nil || cleanup() != nil {
				t.Fatal("failed/bounded enumeration authorized a route", local, err)
			}
			if len(fake.closed) != wantClosed || fake.findClosed != 1 || !reflect.DeepEqual(fake.closed, fake.radios[:wantClosed]) {
				t.Fatal("returned native handles escaped cleanup", fake.closed, fake.findClosed)
			}
			if mode == "enumeration cap" && len(fake.queriedRadios) != 16 {
				t.Fatal("cached catalogue work was not bounded", len(fake.queriedRadios))
			}
		})
	}
}

// Real Winsock binding/ABI test over temporary TCP loopback only. The Bluetooth
// catalogue/socket/address functions remain mocked; no radio is queried/opened.
type tcpRFCOMMFixture struct {
	systemRFCOMM
	port       int
	bound      windows.SockaddrBth
	connected  windows.SockaddrBth
	closeCount atomic.Int32
}

func (f *tcpRFCOMMFixture) pairedRadio(context.Context, uint64) (uint64, func() error, error) {
	return fixtureLocalRadio, nil, nil
}
func (f *tcpRFCOMMFixture) socket() (windows.Handle, error) {
	return windows.WSASocket(windows.AF_INET, windows.SOCK_STREAM, windows.IPPROTO_TCP, nil, 0, windows.WSA_FLAG_NO_HANDLE_INHERIT)
}
func (f *tcpRFCOMMFixture) bind(handle windows.Handle, address *windows.SockaddrBth) error {
	f.bound = *address
	return windows.Bind(handle, &windows.SockaddrInet4{Addr: [4]byte{127, 0, 0, 1}})
}
func (f *tcpRFCOMMFixture) connect(handle windows.Handle, address *windows.SockaddrBth) error {
	f.connected = *address
	return windows.Connect(handle, &windows.SockaddrInet4{Port: f.port, Addr: [4]byte{127, 0, 0, 1}})
}
func (f *tcpRFCOMMFixture) closeSocket(handle windows.Handle) error {
	f.closeCount.Add(1)
	return f.systemRFCOMM.closeSocket(handle)
}

func TestRFCOMMRealWinsockNonblockingIOOnLoopbackFixture(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	var workers sync.WaitGroup
	workers.Add(1)
	go func() {
		defer workers.Done()
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		_, _ = io.Copy(conn, conn)
	}()
	fake := &tcpRFCOMMFixture{port: listener.Addr().(*net.TCPAddr).Port}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	device, err := openWindowsRFCOMMWith(ctx, rfcommFixtureEndpoint(), fake)
	if err != nil {
		if device != nil {
			_ = device.close()
		}
		t.Fatal(err)
	}
	defer func() { _ = device.close(); _ = listener.Close(); workers.Wait() }()
	cancelIO := make(chan struct{})
	defer close(cancelIO)
	if n, err := device.write([]byte("fixture"), cancelIO); n != 7 || err != nil {
		t.Fatal("native nonblocking send failed", n, err)
	}
	buffer := make([]byte, 7)
	if n, err := device.read(buffer, cancelIO); n != 7 || err != nil || string(buffer) != "fixture" {
		t.Fatal("native nonblocking receive/select failed", n, err, string(buffer))
	}
	if fake.bound.BtAddr != fixtureLocalRadio || fake.connected.BtAddr != fixtureRemoteRadio || fake.connected.Port != 7 {
		t.Fatal("fixture bypassed explicit endpoint selection")
	}
	if err := device.close(); err != nil || fake.closeCount.Load() != 1 {
		t.Fatal("native closesocket/cleanup failed", err, fake.closeCount.Load())
	}
}

func TestSelectedRFCOMMPublicPathUsesStrictMutualTLSWithoutRadioCalls(t *testing.T) {
	for _, replacement := range []bool{false, true} {
		t.Run(map[bool]string{false: "approved", true: "replacement"}[replacement], func(t *testing.T) {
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
			server, err := nearbycontrol.Start(context.Background(), nearbycontrol.Config{
				Address: "127.0.0.1:0", ApprovedPeerPin: clientPin, Scope: nearbycontrol.DescribeOperation, Lifetime: time.Minute,
			}, serverID)
			if err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			_, portText, err := net.SplitHostPort(server.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			port, err := net.LookupPort("tcp", portText)
			if err != nil {
				t.Fatal(err)
			}
			fake := &tcpRFCOMMFixture{port: port}
			previousAPI, previousDialer := nativeRFCOMMSocketCalls, nativeRFCOMMDialer
			nativeRFCOMMSocketCalls = fake
			nativeRFCOMMDialer = streamDialer{slots: make(chan struct{}, 1)}
			defer func() { nativeRFCOMMSocketCalls, nativeRFCOMMDialer = previousAPI, previousDialer }()
			stream, err := DialRFCOMM(context.Background(), rfcommFixtureEndpoint())
			if err != nil {
				t.Fatal(err)
			}
			if replacement {
				serverPin = clientPin
			}
			result, err := nearbycontrol.DescribeConn(context.Background(), stream, clientID, serverPin)
			if replacement {
				if err == nil || result != (nearbycontrol.Description{}) {
					t.Fatal("OS route or bond replaced NearMitra key proof", result, err)
				}
			} else if err != nil || result.Profile != "nearmitra-nearby-control/1" || result.Operation != nearbycontrol.DescribeOperation {
				t.Fatal("public RFCOMM/native/shared-stream/TLS consumer failed", result, err)
			}
			if fake.closeCount.Load() != 1 || len(nativeRFCOMMDialer.slots) != 0 || fake.bound.BtAddr != fixtureLocalRadio || fake.connected.BtAddr != fixtureRemoteRadio || fake.connected.Port != 7 {
				t.Fatal("selected native route or consumed-session cleanup changed")
			}
		})
	}
}
