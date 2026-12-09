//go:build windows

package nearbytransport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var nativeRFCOMMDialer = streamDialer{slots: nativeStreamSlots}
var nativeRFCOMMSocketCalls rfcommSocketAPI = systemRFCOMM{}

// DialRFCOMM uses one explicit remote address/channel and one unambiguous,
// already OS-paired local radio. Pairing/address metadata is not NearMitra
// identity or permission: callers must authenticate the resulting byte stream.
// No inquiry, SDP, authentication/pairing API, or route fallback is performed.
// Windows/remote policy may still reject a connection or display OS UI; this
// provider does not promise that an OS prompt is impossible.
func DialRFCOMM(ctx context.Context, endpoint RFCOMMEndpoint) (net.Conn, error) {
	if err := ValidateRFCOMMEndpoint(endpoint); err != nil {
		return nil, err
	}
	// Capture the provider before admitting an asynchronous open. In tests a
	// timed-out worker must never observe restoration of the real radio API.
	api := nativeRFCOMMSocketCalls
	return nativeRFCOMMDialer.dial(ctx, func(ctx context.Context) (streamDevice, error) {
		return openWindowsRFCOMMWith(ctx, endpoint, api)
	}, streamAddr{network: "rfcomm", value: "windows"},
		streamAddr{network: "rfcomm", value: endpoint.Address + ":" + strconv.Itoa(int(endpoint.Channel))})
}

// All injected socket operations are synchronous and retain no Go buffers.
// Open has one owner. Once exposed, select is bounded to 20ms and every Winsock
// call, including Close, is serialized by windowsRFCOMM.mu. closesocket must not race another Winsock
// call or leave an OVERLAPPED buffer whose completion has not been observed.
// https://learn.microsoft.com/en-us/windows/win32/api/winsock2/nf-winsock2-closesocket
type rfcommSocketAPI interface {
	pairedRadio(context.Context, uint64) (uint64, func() error, error)
	startup() (bool, error)
	cleanup() error
	socket() (windows.Handle, error)
	nonblocking(windows.Handle) error
	bind(windows.Handle, *windows.SockaddrBth) error
	connect(windows.Handle, *windows.SockaddrBth) error
	poll(windows.Handle, bool) (bool, error)
	socketError(windows.Handle) error
	recv(windows.Handle, []byte) (int, error)
	send(windows.Handle, []byte) (int, error)
	closeSocket(windows.Handle) error
}

type windowsRFCOMM struct {
	mu          sync.Mutex
	api         rfcommSocketAPI
	handle      windows.Handle
	started     bool
	closed      bool
	closeErr    error
	bondCleanup func() error
}

func openWindowsRFCOMMWith(ctx context.Context, endpoint RFCOMMEndpoint, api rfcommSocketAPI) (streamDevice, error) {
	if err := ValidateRFCOMMEndpoint(endpoint); err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, ErrRFCOMMUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	remote, _ := parseBluetoothAddress(endpoint.Address)
	device := &windowsRFCOMM{api: api, handle: windows.InvalidHandle}
	local, cleanup, err := api.pairedRadio(ctx, remote)
	device.bondCleanup = cleanup
	if cleanup != nil {
		if cleanupErr := cleanup(); cleanupErr != nil {
			return device, fmt.Errorf("%w: cached radio cleanup incomplete", ErrRFCOMMUnavailable)
		}
		device.bondCleanup = nil
	}
	if err != nil {
		return device, err
	}
	if local == 0 || local>>48 != 0 {
		return device, ErrRFCOMMUnavailable
	}
	if err := ctx.Err(); err != nil {
		return device, err
	}
	device.started, err = api.startup()
	if err != nil || !device.started {
		return device, fmt.Errorf("%w: Winsock initialization failed", ErrRFCOMMUnavailable)
	}
	if err := ctx.Err(); err != nil {
		return device, err
	}
	device.handle, err = api.socket()
	if err != nil || device.handle == windows.InvalidHandle {
		return device, fmt.Errorf("%w: RFCOMM socket unavailable", ErrRFCOMMUnavailable)
	}
	if err := ctx.Err(); err != nil {
		return device, err
	}
	if err := api.nonblocking(device.handle); err != nil {
		return device, fmt.Errorf("%w: nonblocking socket unavailable", ErrRFCOMMUnavailable)
	}
	if err := ctx.Err(); err != nil {
		return device, err
	}
	// A paired result from radio A must never be followed by OS selection of
	// radio B. Bind the exact local radio and an OS-assigned local client port.
	// https://learn.microsoft.com/en-us/windows/win32/bluetooth/bluetooth-and-bind
	if err := api.bind(device.handle, &windows.SockaddrBth{BtAddr: local, Port: 0}); err != nil {
		return device, fmt.Errorf("%w: selected local radio unavailable", ErrRFCOMMUnavailable)
	}
	if err := ctx.Err(); err != nil {
		return device, err
	}
	err = api.connect(device.handle, &windows.SockaddrBth{BtAddr: remote, Port: uint32(endpoint.Channel)})
	if err != nil && !errors.Is(err, windows.WSAEWOULDBLOCK) && !errors.Is(err, windows.WSAEINPROGRESS) {
		return device, fmt.Errorf("%w: selected RFCOMM connection failed", ErrRFCOMMUnavailable)
	}
	for err != nil {
		if err := ctx.Err(); err != nil {
			return device, err
		}
		ready, pollErr := api.poll(device.handle, true)
		if pollErr != nil {
			return device, fmt.Errorf("%w: RFCOMM connect observation failed", ErrRFCOMMUnavailable)
		}
		if ready {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return device, err
	}
	if err := api.socketError(device.handle); err != nil {
		return device, fmt.Errorf("%w: selected RFCOMM connection failed", ErrRFCOMMUnavailable)
	}
	return device, nil
}

func (d *windowsRFCOMM) read(buffer []byte, cancel <-chan struct{}) (int, error) {
	return d.transfer(buffer, cancel, true)
}

func (d *windowsRFCOMM) write(buffer []byte, cancel <-chan struct{}) (int, error) {
	// A successful nonblocking send may accept only part of the bounded private
	// buffer. Finish that same operation without resending its accepted prefix.
	// https://learn.microsoft.com/en-us/windows/win32/api/winsock2/nf-winsock2-wsasend
	sent := 0
	for sent < len(buffer) {
		n, err := d.transfer(buffer[sent:], cancel, false)
		if n < 0 || n > len(buffer)-sent {
			return sent, io.ErrUnexpectedEOF
		}
		sent += n
		if err != nil {
			return sent, err
		}
	}
	return sent, nil
}

func (d *windowsRFCOMM) transfer(buffer []byte, cancel <-chan struct{}, read bool) (int, error) {
	for {
		select {
		case <-cancel:
			return 0, net.ErrClosed
		default:
		}
		d.mu.Lock()
		if d.closed {
			d.mu.Unlock()
			return 0, net.ErrClosed
		}
		// Recheck after mutex acquisition: a prior finite select can have held
		// the mutex while the caller's deadline expired.
		select {
		case <-cancel:
			d.mu.Unlock()
			return 0, net.ErrClosed
		default:
		}
		var n int
		var err error
		if read {
			n, err = d.api.recv(d.handle, buffer)
		} else {
			n, err = d.api.send(d.handle, buffer)
		}
		if !errors.Is(err, windows.WSAEWOULDBLOCK) {
			d.mu.Unlock()
			if n == 0 && err == nil && len(buffer) != 0 {
				if read {
					return 0, io.EOF
				}
				return 0, io.ErrNoProgress
			}
			return n, err
		}
		_, err = d.api.poll(d.handle, !read)
		d.mu.Unlock()
		if err != nil {
			return 0, err
		}
	}
}

func (d *windowsRFCOMM) close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return d.closeErr
	}
	d.closed = true
	if d.handle != windows.InvalidHandle {
		if err := d.api.closeSocket(d.handle); err != nil {
			d.closeErr = err
		} else {
			d.handle = windows.InvalidHandle
		}
	}
	// A failed closesocket cannot establish cleanup. Never retry a possibly
	// reused native handle, and retain the WSA reference/admission on failure.
	if d.started && d.handle == windows.InvalidHandle {
		d.closeErr = errors.Join(d.closeErr, d.api.cleanup())
	}
	if d.bondCleanup != nil {
		d.closeErr = errors.Join(d.closeErr, d.bondCleanup())
	}
	return d.closeErr
}

type systemRFCOMM struct{}

func (systemRFCOMM) pairedRadio(ctx context.Context, remote uint64) (uint64, func() error, error) {
	return cachedRFCOMMRadio(ctx, remote, systemRFCOMMRadios{})
}
func (systemRFCOMM) startup() (bool, error) {
	var data windows.WSAData
	if err := windows.WSAStartup(0x0202, &data); err != nil {
		return false, err
	}
	if data.Version != 0x0202 {
		// Startup succeeded, so even a version mismatch owns a WSA reference.
		// Let the admitted owner observe matching cleanup before releasing it.
		return true, ErrRFCOMMUnavailable
	}
	return true, nil
}
func (systemRFCOMM) cleanup() error { return windows.WSACleanup() }
func (systemRFCOMM) socket() (windows.Handle, error) {
	return windows.WSASocket(windows.AF_BTH, windows.SOCK_STREAM, windows.BTHPROTO_RFCOMM,
		nil, 0, windows.WSA_FLAG_NO_HANDLE_INHERIT)
}
func (systemRFCOMM) bind(handle windows.Handle, address *windows.SockaddrBth) error {
	return windows.Bind(handle, address)
}
func (systemRFCOMM) connect(handle windows.Handle, address *windows.SockaddrBth) error {
	return windows.Connect(handle, address)
}
func (systemRFCOMM) socketError(handle windows.Handle) error {
	const soError = 0x1007 // SO_ERROR, WinSock2.h
	value, err := windows.GetsockoptInt(handle, windows.SOL_SOCKET, soError)
	if err == nil && value != 0 {
		err = syscall.Errno(value)
	}
	return err
}
func (systemRFCOMM) recv(handle windows.Handle, buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	buf := windows.WSABuf{Len: uint32(len(buffer)), Buf: &buffer[0]}
	var n, flags uint32
	err := windows.WSARecv(handle, &buf, 1, &n, &flags, nil, nil)
	runtime.KeepAlive(buffer)
	return int(n), err
}
func (systemRFCOMM) send(handle windows.Handle, buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	buf := windows.WSABuf{Len: uint32(len(buffer)), Buf: &buffer[0]}
	var n uint32
	err := windows.WSASend(handle, &buf, 1, &n, 0, nil, nil)
	runtime.KeepAlive(buffer)
	return int(n), err
}
func (systemRFCOMM) closeSocket(handle windows.Handle) error { return windows.Closesocket(handle) }

var (
	rfcommWinsock       = windows.NewLazySystemDLL("ws2_32.dll")
	rfcommIoctlSocket   = rfcommWinsock.NewProc("ioctlsocket")
	rfcommSelect        = rfcommWinsock.NewProc("select")
	rfcommGetLastError  = rfcommWinsock.NewProc("WSAGetLastError")
	rfcommBluetooth     = windows.NewLazySystemDLL("bthprops.cpl")
	rfcommFindRadio     = rfcommBluetooth.NewProc("BluetoothFindFirstRadio")
	rfcommNextRadio     = rfcommBluetooth.NewProc("BluetoothFindNextRadio")
	rfcommCloseFind     = rfcommBluetooth.NewProc("BluetoothFindRadioClose")
	rfcommGetDeviceInfo = rfcommBluetooth.NewProc("BluetoothGetDeviceInfo")
	rfcommGetRadioInfo  = rfcommBluetooth.NewProc("BluetoothGetRadioInfo")
)

// Invoke only while locked to the OS thread that made the failing Winsock call.
func rfcommWinsockError(result uintptr) error {
	if int32(result) != -1 {
		return nil
	}
	code, _, _ := rfcommGetLastError.Call()
	if code == 0 {
		return syscall.EINVAL
	}
	return syscall.Errno(code)
}

func (systemRFCOMM) nonblocking(handle windows.Handle) error {
	if rfcommIoctlSocket.Find() != nil || rfcommGetLastError.Find() != nil {
		return ErrRFCOMMUnavailable
	}
	const fionbio = 0x8004667e // WinSock2.h: _IOW('f',126,u_long)
	mode := uint32(1)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	result, _, _ := rfcommIoctlSocket.Call(uintptr(handle), fionbio, uintptr(unsafe.Pointer(&mode)))
	err := rfcommWinsockError(result)
	runtime.KeepAlive(&mode)
	return err
}

// WinSock2.h uses a count followed by SOCKET[64], not a Unix bitmap. Go's
// pointer-sized Handle gives the required 8-byte array alignment on Win64.
// https://raw.githubusercontent.com/microsoft/win32metadata/main/generation/WinSDK/RecompiledIdlHeaders/um/WinSock2.h
type rfcommFDSet struct {
	Count   uint32
	Sockets [64]windows.Handle
}

func (systemRFCOMM) poll(handle windows.Handle, write bool) (bool, error) {
	if rfcommSelect.Find() != nil || rfcommGetLastError.Find() != nil {
		return false, ErrRFCOMMUnavailable
	}
	ready := rfcommFDSet{Count: 1}
	ready.Sockets[0] = handle
	except := ready
	timeout := windows.Timeval{Usec: 20000}
	var readSet, writeSet *rfcommFDSet
	if write {
		writeSet = &ready
	} else {
		readSet = &ready
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	result, _, _ := rfcommSelect.Call(0, uintptr(unsafe.Pointer(readSet)), uintptr(unsafe.Pointer(writeSet)),
		uintptr(unsafe.Pointer(&except)), uintptr(unsafe.Pointer(&timeout)))
	err := rfcommWinsockError(result)
	runtime.KeepAlive(readSet)
	runtime.KeepAlive(writeSet)
	runtime.KeepAlive(&except)
	runtime.KeepAlive(&timeout)
	if err != nil {
		return false, err
	}
	if except.Count != 0 {
		if err := (systemRFCOMM{}).socketError(handle); err != nil {
			return false, err
		}
		return false, ErrRFCOMMUnavailable
	}
	return result != 0 && ready.Count != 0, nil
}

// BluetoothAPIs.h uses default Windows structure alignment, unlike the packed
// 30-byte SOCKADDR_BTH already supplied by x/sys/windows. Explicit padding keeps
// the 64-bit BLUETOOTH_ADDRESS at offset8 on both supported Windows ABIs.
// https://raw.githubusercontent.com/microsoft/win32metadata/main/generation/WinSDK/RecompiledIdlHeaders/um/bluetoothapis.h
type rfcommDeviceInfo struct {
	Size          uint32
	_             uint32
	Address       uint64
	Class         uint32
	Connected     int32
	Remembered    int32
	Authenticated int32
	LastSeen      windows.Systemtime
	LastUsed      windows.Systemtime
	Name          [248]uint16
}

type rfcommRadioInfo struct {
	Size         uint32
	_            uint32
	Address      uint64
	Name         [248]uint16
	Class        uint32
	LMPVersion   uint16
	Manufacturer uint16
}

type rfcommRadioAPI interface {
	first() (windows.Handle, windows.Handle, error)
	next(windows.Handle) (windows.Handle, error)
	deviceInfo(windows.Handle, uint64) (rfcommDeviceInfo, error)
	radioInfo(windows.Handle) (rfcommRadioInfo, error)
	closeRadio(windows.Handle) error
	closeFind(windows.Handle) error
}

// Read only cached metadata from explicit local-radio handles. Never perform
// an inquiry, choose the first eligible radio, or treat a remembered name as a
// bond. An error on another radio leaves uniqueness unknown and fails closed.
func cachedRFCOMMRadio(ctx context.Context, remote uint64, api rfcommRadioAPI) (local uint64, cleanup func() error, err error) {
	var find windows.Handle
	var radios []windows.Handle
	var once sync.Once
	var cleanupErr error
	cleanup = func() error {
		once.Do(func() {
			for _, radio := range radios {
				cleanupErr = errors.Join(cleanupErr, api.closeRadio(radio))
			}
			if find != 0 {
				cleanupErr = errors.Join(cleanupErr, api.closeFind(find))
			}
		})
		return cleanupErr
	}
	if err := ctx.Err(); err != nil {
		return 0, cleanup, err
	}
	var radio windows.Handle
	find, radio, err = api.first()
	if radio != 0 && radio != windows.InvalidHandle {
		radios = append(radios, radio)
	}
	if err != nil || find == 0 || radio == 0 || radio == windows.InvalidHandle {
		return 0, cleanup, ErrRFCOMMUnavailable
	}
	for checked := 0; ; checked++ {
		if checked >= 16 {
			return 0, cleanup, ErrRFCOMMUnavailable
		}
		if err := ctx.Err(); err != nil {
			return 0, cleanup, err
		}
		info, err := api.deviceInfo(radio, remote)
		if err != nil && !errors.Is(err, windows.ERROR_NOT_FOUND) {
			return 0, cleanup, ErrRFCOMMUnavailable
		}
		if err == nil && info.Address != remote {
			return 0, cleanup, ErrRFCOMMUnavailable
		}
		if err == nil && info.Address == remote && info.Authenticated != 0 {
			if local != 0 {
				return 0, cleanup, ErrRFCOMMAmbiguousRadio
			}
			if err := ctx.Err(); err != nil {
				return 0, cleanup, err
			}
			localInfo, err := api.radioInfo(radio)
			if err != nil || localInfo.Address == 0 || localInfo.Address>>48 != 0 {
				return 0, cleanup, ErrRFCOMMUnavailable
			}
			local = localInfo.Address
		}
		if err := ctx.Err(); err != nil {
			return 0, cleanup, err
		}
		radio, err = api.next(find)
		if radio != 0 && radio != windows.InvalidHandle {
			radios = append(radios, radio)
		}
		if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
			break
		}
		if err != nil || radio == 0 || radio == windows.InvalidHandle {
			return 0, cleanup, ErrRFCOMMUnavailable
		}
	}
	if local == 0 {
		return 0, cleanup, ErrRFCOMMNotPaired
	}
	return local, cleanup, nil
}

type systemRFCOMMRadios struct{}

func (systemRFCOMMRadios) first() (windows.Handle, windows.Handle, error) {
	if rfcommFindRadio.Find() != nil {
		return 0, 0, ErrRFCOMMUnavailable
	}
	params := struct{ Size uint32 }{4}
	var radio windows.Handle
	result, _, err := rfcommFindRadio.Call(uintptr(unsafe.Pointer(&params)), uintptr(unsafe.Pointer(&radio)))
	runtime.KeepAlive(&params)
	runtime.KeepAlive(&radio)
	if result == 0 {
		return 0, radio, err
	}
	return windows.Handle(result), radio, nil
}
func (systemRFCOMMRadios) next(find windows.Handle) (windows.Handle, error) {
	if rfcommNextRadio.Find() != nil {
		return 0, ErrRFCOMMUnavailable
	}
	var radio windows.Handle
	result, _, err := rfcommNextRadio.Call(uintptr(find), uintptr(unsafe.Pointer(&radio)))
	runtime.KeepAlive(&radio)
	if result == 0 {
		return radio, err
	}
	return radio, nil
}
func (systemRFCOMMRadios) deviceInfo(radio windows.Handle, address uint64) (rfcommDeviceInfo, error) {
	info := rfcommDeviceInfo{Size: uint32(unsafe.Sizeof(rfcommDeviceInfo{})), Address: address}
	if rfcommGetDeviceInfo.Find() != nil {
		return info, ErrRFCOMMUnavailable
	}
	result, _, _ := rfcommGetDeviceInfo.Call(uintptr(radio), uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(&info)
	if result != 0 {
		return info, syscall.Errno(result)
	}
	return info, nil
}
func (systemRFCOMMRadios) radioInfo(radio windows.Handle) (rfcommRadioInfo, error) {
	info := rfcommRadioInfo{Size: uint32(unsafe.Sizeof(rfcommRadioInfo{}))}
	if rfcommGetRadioInfo.Find() != nil {
		return info, ErrRFCOMMUnavailable
	}
	result, _, _ := rfcommGetRadioInfo.Call(uintptr(radio), uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(&info)
	if result != 0 {
		return info, syscall.Errno(result)
	}
	return info, nil
}
func (systemRFCOMMRadios) closeRadio(radio windows.Handle) error { return windows.CloseHandle(radio) }
func (systemRFCOMMRadios) closeFind(find windows.Handle) error {
	if rfcommCloseFind.Find() != nil {
		return ErrRFCOMMUnavailable
	}
	result, _, err := rfcommCloseFind.Call(uintptr(find))
	if result == 0 {
		if err == syscall.Errno(0) {
			return syscall.EINVAL
		}
		return err
	}
	return nil
}
