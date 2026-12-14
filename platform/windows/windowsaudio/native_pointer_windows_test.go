package windowsaudio

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unicode/utf16"
	"unsafe"
)

// Only the Windows task allocator is real. No endpoint enumeration or capture.
type nativeStringAllocation struct {
	address uintptr
	ptr     *uint16
	owned   bool
}

func allocateNativeString(t *testing.T, units []uint16) *nativeStringAllocation {
	t.Helper()
	address, _, _ := ole.NewProc("CoTaskMemAlloc").Call(uintptr(len(units) * 2))
	if address == 0 {
		t.Fatal("temporary native allocation failed")
	}
	// Interpret the allocator's native LPVOID result as a pointer slot. This is
	// native pointer ABI storage, never a manufactured Go-heap address.
	value := stringPropVariant{kind: 31, value: address}
	a := &nativeStringAllocation{address: address, ptr: value.text(), owned: true}
	copy(unsafe.Slice(a.ptr, len(units)), units)
	t.Cleanup(func() {
		if a.owned {
			Free(a.address)
			a.owned = false
		}
	})
	return a
}

func TestP7NativeAudioStringCopiesNativeMemoryAndBounds(t *testing.T) {
	for _, text := range []string{"", "endpoint-{opaque-id}", "speaker \U0001f399 \u0928\u092f\u093e"} {
		units := append(utf16.Encode([]rune(text)), 0)
		a := allocateNativeString(t, units)
		got := audioString(a.ptr)
		for i := range units {
			unsafe.Slice(a.ptr, len(units))[i] = 0
		}
		runtime.GC()
		if got != text {
			t.Fatalf("native copy changed: %q", got)
		}
	}
	if audioString(nil) != "" {
		t.Fatal("nil metadata accepted")
	}
	units := make([]uint16, 32768)
	for i := range units {
		units[i] = 'x'
	}
	a := allocateNativeString(t, units)
	if got := audioString(a.ptr); got != "" {
		t.Fatal("unterminated metadata accepted")
	}
	units[len(units)-1] = 0
	a2 := allocateNativeString(t, units)
	if got := audioString(a2.ptr); len(got) != 32767 {
		t.Fatal("maximum bounded terminated string lost", len(got))
	}
}

func TestP7NativeAudioPropertyVariantLayoutAndTagGate(t *testing.T) {
	var value stringPropVariant
	if unsafe.Sizeof(value) != 24 || unsafe.Offsetof(value.value) != 8 || unsafe.Offsetof(value.extra) != 16 {
		t.Fatal("Windows amd64 PROPVARIANT layout changed")
	}
	var absent *stringPropVariant
	if absent.text() != nil {
		t.Fatal("nil variant has a pointer")
	}
	for _, kind := range []uint16{0, 3, 8, 9, 0x401f, 0x201f} {
		v := stringPropVariant{kind: kind, value: ^uintptr(0), extra: ^uintptr(0)}
		if v.text() != nil {
			t.Fatal("non-LPWSTR union interpreted as pointer", kind)
		}
		runtime.GC()
	}
	a := allocateNativeString(t, []uint16{'x', 0})
	value.kind = 31
	value.value = a.address
	if value.text() != a.ptr || audioString(value.text()) != "x" {
		t.Fatal("native string union lost its typed pointer")
	}
}

type audioPointerFixture struct {
	store                    *COM
	id, name                 *nativeStringAllocation
	idStatus, propertyStatus uintptr
	propertyKind             uint16
	releases                 int
	gc                       bool
}

var audioPointerFixtureLock sync.Mutex
var audioPointerCurrent atomic.Pointer[audioPointerFixture]
var audioPointerCallbacksOnce sync.Once
var audioPointerIDCallback, audioPointerStoreCallback, audioPointerValueCallback, audioPointerReleaseCallback uintptr

func audioPointerCallbacks() {
	audioPointerCallbacksOnce.Do(func() {
		audioPointerIDCallback = syscall.NewCallback(func(_ uintptr, out **uint16) uintptr {
			f := audioPointerCurrent.Load()
			if f.idStatus != 0 {
				return f.idStatus
			}
			if f.id != nil {
				*out = f.id.ptr
				f.id.owned = false
			}
			if f.gc {
				runtime.GC()
			}
			return 0
		})
		audioPointerStoreCallback = syscall.NewCallback(func(_ uintptr, _ uintptr, out **COM) uintptr { *out = audioPointerCurrent.Load().store; return 0 })
		audioPointerValueCallback = syscall.NewCallback(func(_ uintptr, _ unsafe.Pointer, out *stringPropVariant) uintptr {
			f := audioPointerCurrent.Load()
			if f.propertyStatus != 0 {
				return f.propertyStatus
			}
			out.kind = f.propertyKind
			if f.propertyKind == 31 && f.name != nil {
				out.value = f.name.address
				f.name.owned = false
			} else if f.propertyKind == 3 {
				out.value = 22
			}
			if f.gc {
				runtime.GC()
			}
			return 0
		})
		audioPointerReleaseCallback = syscall.NewCallback(func(_ uintptr) uintptr { audioPointerCurrent.Load().releases++; return 0 })
	})
}

func TestP7NativeAudioDeviceMetadataUsesTypedNativeOutParameters(t *testing.T) {
	audioPointerFixtureLock.Lock()
	defer audioPointerFixtureLock.Unlock()
	audioPointerCallbacks()
	for _, kind := range []string{"valid", "nil-id", "id-error", "wrong-property-type", "property-error"} {
		t.Run(kind, func(t *testing.T) {
			f := &audioPointerFixture{propertyKind: 31, gc: true}
			if kind != "nil-id" && kind != "id-error" {
				f.id = allocateNativeString(t, append(utf16.Encode([]rune("test-endpoint")), 0))
			}
			if kind == "id-error" {
				f.idStatus = 0x80004005
			}
			if kind == "wrong-property-type" {
				f.propertyKind = 3
			} else if kind == "property-error" {
				f.propertyStatus = 0x80004005
			} else {
				f.name = allocateNativeString(t, append(utf16.Encode([]rune("Native test speaker")), 0))
			}
			storeTable := &[16]uintptr{}
			storeTable[2] = audioPointerReleaseCallback
			storeTable[5] = audioPointerValueCallback
			f.store = &COM{vtable: storeTable}
			deviceTable := &[16]uintptr{}
			deviceTable[4] = audioPointerStoreCallback
			deviceTable[5] = audioPointerIDCallback
			device := &COM{vtable: deviceTable}
			var pins runtime.Pinner
			pins.Pin(device)
			pins.Pin(f.store)
			pins.Pin(deviceTable)
			pins.Pin(storeTable)
			t.Cleanup(pins.Unpin)
			audioPointerCurrent.Store(f)
			defer audioPointerCurrent.Store(nil)
			id := DeviceID(device)
			name := DeviceName(device)
			runtime.GC()
			wantID := "test-endpoint"
			if kind == "nil-id" || kind == "id-error" {
				wantID = ""
			}
			wantName := "Native test speaker"
			if kind == "wrong-property-type" || kind == "property-error" {
				wantName = "Windows playback device"
			}
			if id != wantID || name != wantName || f.releases != 1 {
				t.Fatal(id, name, f.releases)
			}
			runtime.KeepAlive(device)
			runtime.KeepAlive(f)
		})
	}
}
