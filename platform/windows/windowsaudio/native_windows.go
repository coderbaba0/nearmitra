// Package windowsaudio provides Windows endpoint metadata and shared COM
// primitives. It owns no capture session, permission, UI or resource registry.
package windowsaudio

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var ole = syscall.NewLazyDLL("ole32.dll")
var coInit = ole.NewProc("CoInitializeEx")
var coUninit = ole.NewProc("CoUninitialize")
var coCreate = ole.NewProc("CoCreateInstance")
var coFree = ole.NewProc("CoTaskMemFree")
var propClear = ole.NewProc("PropVariantClear")

type GUID struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var enumeratorClass = GUID{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
var enumeratorIID = GUID{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}

// COM retains the existing ABI. Callers must hold the COM thread scope for the
// complete handle lifetime, including all calls and Release.
type COM struct{ vtable *[16]uintptr }

// Pointer arguments must escape and remain live across this variadic Go wrapper
// and its append, not just across the final SyscallN. Same rule as Proc.Call.
//
//go:uintptrescapes
func (o *COM) Call(method int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(o.vtable[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	runtime.KeepAlive(o)
	return r
}

func Check(hr uintptr, operation string) error {
	if int32(uint32(hr)) < 0 {
		return fmt.Errorf("%s failed (Windows audio 0x%08x)", operation, uint32(hr))
	}
	return nil
}

func Release(o *COM) {
	if o != nil {
		o.Call(2)
	}
}

func audioString(p *uint16) string {
	if p == nil {
		return ""
	}
	// LPWSTR is native, NUL-terminated memory owned by the caller. Find its
	// bounded length before making a slice; never declare a fictitious 64KiB
	// object over a short native string or retain the pointer after its owner.
	for length := 0; length < 32768; length++ {
		if *(*uint16)(unsafe.Add(unsafe.Pointer(p), length*2)) == 0 {
			return syscall.UTF16ToString(unsafe.Slice(p, length))
		}
	}
	return "" // Malformed/non-terminated metadata is not a device identifier.
}

// CreateCOM uses the existing in-process class context. This is an internal
// platform primitive, not an advertised operation or authorization decision.
func CreateCOM(class, iid *GUID, operation string) (*COM, error) {
	var o *COM
	hr, _, _ := coCreate.Call(uintptr(unsafe.Pointer(class)), 0, 1, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&o)))
	return o, Check(hr, operation)
}

func Enumerator() (*COM, error) {
	return CreateCOM(&enumeratorClass, &enumeratorIID, "Open Windows playback devices")
}

func Free(ptr uintptr) { coFree.Call(ptr) }

type RenderDevice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"is_default"`
}

func DeviceID(o *COM) string {
	var ptr *uint16
	if o.Call(5, uintptr(unsafe.Pointer(&ptr))) != 0 {
		return ""
	}
	defer Free(uintptr(unsafe.Pointer(ptr)))
	return audioString(ptr)
}

func DeviceName(o *COM) string {
	var store *COM
	if o.Call(4, 0, uintptr(unsafe.Pointer(&store))) != 0 {
		return "Windows playback device"
	}
	defer Release(store)
	key := struct {
		ID  GUID
		PID uint32
	}{GUID{0xa45c254e, 0xdf1c, 0x4efd, [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}}, 14}
	var value stringPropVariant
	if store.Call(5, uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&value))) != 0 {
		return "Windows playback device"
	}
	defer propClear.Call(uintptr(unsafe.Pointer(&value)))
	if value.kind != 31 { // VT_LPWSTR. Other union members are never Go pointers.
		return "Windows playback device"
	}
	return audioString(value.text())
}

// PROPVARIANT's union stays integer storage. Only an exact VT_LPWSTR tag allows
// the same-size pointer-slot view; scalar values never become GC pointer fields.
type stringPropVariant struct {
	kind     uint16
	reserved [3]uint16
	value    uintptr
	extra    uintptr
}

func (v *stringPropVariant) text() *uint16 {
	if v == nil || v.kind != 31 {
		return nil
	}
	return *(**uint16)(unsafe.Pointer(&v.value))
}

// ListRenderDevices assumes caller-owned COM initialization. It only observes
// active eRender endpoints and the eMultimedia default; no IAudioClient is
// activated and no audio stream is opened. Returned values own no COM handles.
func ListRenderDevices() ([]RenderDevice, error) {
	enum, err := Enumerator()
	if err != nil {
		return nil, err
	}
	defer Release(enum)
	var def *COM
	defaultID := ""
	if enum.Call(4, 0, 1, uintptr(unsafe.Pointer(&def))) == 0 {
		defaultID = DeviceID(def)
		Release(def)
	}
	var collection *COM
	if err = Check(enum.Call(3, 0, 1, uintptr(unsafe.Pointer(&collection))), "List active playback devices"); err != nil {
		return nil, err
	}
	defer Release(collection)
	var count uint32
	if err = Check(collection.Call(3, uintptr(unsafe.Pointer(&count))), "Read playback devices"); err != nil {
		return nil, err
	}
	devices := []RenderDevice{}
	for i := uint32(0); i < count; i++ {
		var device *COM
		if collection.Call(4, uintptr(i), uintptr(unsafe.Pointer(&device))) == 0 {
			id := DeviceID(device)
			devices = append(devices, RenderDevice{id, DeviceName(device), id == defaultID})
			Release(device)
		}
	}
	return devices, nil
}

// WithCOM preserves the existing apartment/error policy and thread lifetime.
// S_OK and S_FALSE both require balanced uninitialization. A caller using
// handles must release them inside fn, before this scope exits.
func WithCOM(fn func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 0)
	if err := Check(hr, "Initialize Windows audio"); err != nil {
		return err
	}
	defer coUninit.Call()
	return fn()
}

func Enumerate() ([]RenderDevice, error) {
	var devices []RenderDevice
	err := WithCOM(func() error {
		var err error
		devices, err = ListRenderDevices()
		return err
	})
	return devices, err
}
