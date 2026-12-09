//go:build windows

package nearbytransport

import (
	"context"
	"fmt"
	"io"
	"net"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var nativeSerialDialer = serialDialer{open: openWindowsSerial, slots: nativeStreamSlots}

// DialSerial opens only the explicitly selected port. Caller waiting is capped
// at five seconds (or the earlier context deadline). A defective kernel driver
// can outlive cancellation; its admission slot is retained until actual cleanup.
// The context governs dialing. After success, use Conn deadlines and Close.
func DialSerial(ctx context.Context, endpoint SerialEndpoint) (net.Conn, error) {
	return nativeSerialDialer.dial(ctx, endpoint)
}

// serialDCB is the 28-byte Win32 DCB ABI. Go cannot express C bitfields, so
// Flags contains their DWORD. ABI size/offsets are checked by focused tests.
// https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-dcb
type serialDCB struct {
	Length, Baud, Flags                            uint32
	Reserved, XonLimit, XoffLimit                  uint16
	ByteSize, Parity, StopBits                     uint8
	XonChar, XoffChar, ErrorChar, EofChar, EvtChar byte
	Reserved1                                      uint16
}

var (
	serialKernel32  = windows.NewLazySystemDLL("kernel32.dll")
	getCommState    = serialKernel32.NewProc("GetCommState")
	setCommState    = serialKernel32.NewProc("SetCommState")
	serialReadFile  = serialKernel32.NewProc("ReadFile")
	serialWriteFile = serialKernel32.NewProc("WriteFile")
)

type windowsSerial struct{ handle windows.Handle }

func openWindowsSerial(endpoint SerialEndpoint) (streamDevice, error) {
	// Validation is repeated at the native boundary so no future internal caller
	// can turn the explicitly selected communications port into a file path.
	if err := ValidateSerialEndpoint(endpoint); err != nil {
		return nil, err
	}
	path, err := windows.UTF16PtrFromString(`\\.\` + endpoint.Port)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, 0,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, fmt.Errorf("open selected serial port: %w", err)
	}
	device := &windowsSerial{handle: handle}
	fail := func(err error) (streamDevice, error) {
		// The dialer owns cleanup, including retaining admission if Close
		// fails. Never lose an opened handle behind a configuration error.
		return device, err
	}
	state := serialDCB{Length: uint32(unsafe.Sizeof(serialDCB{}))}
	if err := callCommState(getCommState, handle, &state); err != nil {
		return fail(fmt.Errorf("read communications configuration: %w", err))
	}
	configureSerialDCB(&state, endpoint.Baud)
	if err := callCommState(setCommState, handle, &state); err != nil {
		return fail(fmt.Errorf("set selected serial 8N1 configuration: %w", err))
	}
	// Special first-byte timeout mode: buffered bytes return immediately; an
	// empty input waits up to 50ms. A timeout with no bytes is not EOF/silence.
	// Writes rely on cancellation and Conn deadlines instead of an implicit
	// baud-dependent write timeout.
	// https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-commtimeouts
	timeouts := windows.CommTimeouts{ReadIntervalTimeout: ^uint32(0),
		ReadTotalTimeoutMultiplier: ^uint32(0), ReadTotalTimeoutConstant: 50}
	if err := windows.SetCommTimeouts(handle, &timeouts); err != nil {
		return fail(fmt.Errorf("set bounded serial read interval: %w", err))
	}
	return device, nil
}

func configureSerialDCB(state *serialDCB, baud uint32) {
	state.Length = uint32(unsafe.Sizeof(serialDCB{}))
	state.Baud = baud
	state.Flags = 1                                        // fBinary only: no DTR/RTS, flow control, error substitution.
	state.ByteSize, state.Parity, state.StopBits = 8, 0, 0 // 8N1
	state.Reserved, state.Reserved1 = 0, 0
}

func callCommState(proc *windows.LazyProc, handle windows.Handle, state *serialDCB) error {
	// Direct, typed pointer syscall argument; never reconstruct a Go pointer
	// from an integer. The synchronous API retains no pointer after return.
	result, _, err := proc.Call(uintptr(handle), uintptr(unsafe.Pointer(state)))
	runtime.KeepAlive(state)
	if result != 0 {
		return nil
	}
	if err == syscall.Errno(0) {
		return syscall.EINVAL
	}
	return err
}

func (d *windowsSerial) close() error { return windows.CloseHandle(d.handle) }

func (d *windowsSerial) read(buffer []byte, cancel <-chan struct{}) (int, error) {
	for {
		n, err := d.transfer(buffer, cancel, true)
		if n != 0 || err != nil {
			return n, err
		}
		// A serial first-byte timeout does not establish disconnect. Continue
		// within this same admitted read until data, deadline, or logical Close.
		select {
		case <-cancel:
			return 0, net.ErrClosed
		default:
		}
	}
}

func (d *windowsSerial) write(buffer []byte, cancel <-chan struct{}) (int, error) {
	n, err := d.transfer(buffer, cancel, false)
	if n == 0 && err == nil {
		err = io.ErrNoProgress
	}
	return n, err
}

func (d *windowsSerial) transfer(buffer []byte, cancel <-chan struct{}, read bool) (int, error) {
	return d.transferWith(buffer, cancel, read, serialIOCalls{
		read: func(h windows.Handle, p []byte, count *uint32, overlap *windows.Overlapped) error {
			return issueSerialIO(serialReadFile, h, p, count, overlap)
		},
		write: func(h windows.Handle, p []byte, count *uint32, overlap *windows.Overlapped) error {
			return issueSerialIO(serialWriteFile, h, p, count, overlap)
		},
		result: windows.GetOverlappedResult, cancel: windows.CancelIoEx,
	})
}

func issueSerialIO(proc *windows.LazyProc, h windows.Handle, p []byte, count *uint32, overlap *windows.Overlapped) error {
	if len(p) == 0 || count != nil || overlap == nil {
		return syscall.EINVAL
	}
	// x/sys v0.10's ReadFile/WriteFile race wrappers dereference a nil count.
	// The asynchronous Win32 API needs NULL here; use the pinned buffers and
	// direct syscall, and retrieve the count only after native completion.
	result, _, err := proc.Call(uintptr(h), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), 0, uintptr(unsafe.Pointer(overlap)))
	runtime.KeepAlive(p)
	runtime.KeepAlive(overlap)
	if result != 0 {
		return nil
	}
	if err == syscall.Errno(0) {
		return syscall.EINVAL
	}
	return err
}

// The narrow syscall seam exercises the actual completion/pinning logic with
// temporary Win32 events, without opening a serial port in regression tests.
type serialIOCalls struct {
	read, write func(windows.Handle, []byte, *uint32, *windows.Overlapped) error
	result      func(windows.Handle, *windows.Overlapped, *uint32, bool) error
	cancel      func(windows.Handle, *windows.Overlapped) error
}

func (d *windowsSerial) transferWith(buffer []byte, cancel <-chan struct{}, read bool, calls serialIOCalls) (int, error) {
	select {
	case <-cancel:
		return 0, net.ErrClosed
	default:
	}
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return 0, fmt.Errorf("create serial completion event: %w", err)
	}
	// All Go memory retained by overlapped I/O is pinned until completion, even
	// after the caller has already returned a deadline/cancellation error.
	var pinned runtime.Pinner
	state := &struct {
		overlap windows.Overlapped
		done    uint32
	}{}
	state.overlap.HEvent = event
	pinned.Pin(state)
	pinned.Pin(&buffer[0])
	defer pinned.Unpin()
	defer windows.CloseHandle(event)
	if read {
		err = calls.read(d.handle, buffer, nil, &state.overlap)
	} else {
		err = calls.write(d.handle, buffer, nil, &state.overlap)
	}
	if err == nil {
		// With FILE_FLAG_OVERLAPPED, lpNumberOfBytesRead/Written must be NULL.
		// Even immediate success obtains its byte count from the completion API.
		// https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-readfile
		err = calls.result(d.handle, &state.overlap, &state.done, false)
		if err != windows.ERROR_IO_INCOMPLETE {
			return int(state.done), err
		}
	}
	if err != windows.ERROR_IO_PENDING && err != windows.ERROR_IO_INCOMPLETE {
		return 0, err
	}
	// CancelIoEx only requests cancellation. Keep event, OVERLAPPED and buffer
	// alive until the event signals real completion. An uncooperative driver
	// keeps its bounded operation/connection slot; timeout never proves stop.
	// https://learn.microsoft.com/en-us/windows/win32/api/ioapiset/nf-ioapiset-cancelioex
	cancelled := false
	for {
		if !cancelled {
			select {
			case <-cancel:
				cancelled = true
				_ = calls.cancel(d.handle, &state.overlap)
			default:
			}
		}
		status, waitErr := windows.WaitForSingleObject(event, 10)
		if waitErr != nil || status != windows.WAIT_OBJECT_0 {
			// A wait failure cannot establish native completion. Retain all
			// memory rather than freeing an outstanding OVERLAPPED structure.
			if waitErr != nil {
				time.Sleep(10 * time.Millisecond)
			}
			continue
		}
		err = calls.result(d.handle, &state.overlap, &state.done, false)
		if err == windows.ERROR_IO_INCOMPLETE {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		return int(state.done), err
	}
}
