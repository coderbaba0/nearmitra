package ui

import (
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"unicode/utf16"
	"unsafe"
)

func explorerTestBSTR(t *testing.T, text string) *explorerVariant {
	t.Helper()
	units := utf16.Encode([]rune(text))
	var source *uint16
	if len(units) > 0 {
		source = &units[0]
	}
	address, _, _ := explorerAutomation.NewProc("SysAllocStringLen").Call(uintptr(unsafe.Pointer(source)), uintptr(len(units)))
	if address == 0 {
		t.Fatal("temporary native BSTR allocation failed")
	}
	v := &explorerVariant{Kind: 8, Value: address}
	t.Cleanup(v.clear)
	return v
}

func TestExplorerNativePointerUnionLayoutAndScalarGuards(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("existing Explorer ABI supports Windows amd64")
	}
	if unsafe.Sizeof(explorerVariant{}) != 24 || unsafe.Offsetof(explorerVariant{}.Value) != 8 || unsafe.Offsetof(explorerVariant{}.Extra) != 16 || unsafe.Sizeof(explorerParams{}) != 24 {
		t.Fatal("Windows amd64 Automation ABI changed")
	}
	for _, kind := range []uint16{0, 3, 20, 8 | 0x4000, 9 | 0x4000} {
		// Non-pointer tags may legally carry arbitrary integer bits. These must
		// never become Go pointers or be passed to SysStringLen/Release.
		v := explorerVariant{Kind: kind, Value: ^uintptr(0), Extra: ^uintptr(0)}
		if v.dispatch() != nil || v.text() != "" {
			t.Fatalf("scalar/by-reference payload interpreted as owned pointer: %d", kind)
		}
		runtime.GC()
		if v.Value != ^uintptr(0) || v.Extra != ^uintptr(0) {
			t.Fatal("scalar storage changed during GC")
		}
	}
	var nilVariant *explorerVariant
	if nilVariant.dispatch() != nil || nilVariant.text() != "" || (&explorerVariant{Kind: 8}).text() != "" || (&explorerVariant{Kind: 9}).dispatch() != nil {
		t.Fatal("nil native value not handled")
	}
}

func TestExplorerNativePointerBSTRExactLengthAndOwnedCopy(t *testing.T) {
	for _, text := range []string{"", "file:///C:/Research%20Lab", "हिंदी 😀", "prefix\x00suffix"} {
		t.Run(text, func(t *testing.T) {
			v := explorerTestBSTR(t, text)
			runtime.GC()
			copy := v.text()
			if copy != text {
				t.Fatalf("BSTR units lost: got %q want %q", copy, text)
			}
			v.clear()
			if v.Kind != 0 || v.text() != "" || v.dispatch() != nil {
				t.Fatal("cleared VARIANT exposed a borrowed pointer")
			}
			runtime.GC()
			if copy != text {
				t.Fatal("Go string retained native BSTR storage")
			}
		})
	}
}

func TestExplorerNativePointerBSTRLimitAndNULURLRejection(t *testing.T) {
	for _, n := range []int{32768, 32769} {
		v := explorerTestBSTR(t, strings.Repeat("a", n))
		got := v.text()
		if n == 32768 && len(got) != n || n > 32768 && got != "" {
			t.Fatal("existing bounded BSTR length changed", n, len(got))
		}
	}
	v := explorerTestBSTR(t, "file:///C:/Research\x00/Other")
	if text := v.text(); !strings.ContainsRune(text, 0) {
		t.Fatal("native URL silently truncated before validation")
	} else if path, err := explorerFolderFromURL(text); err == nil {
		t.Fatalf("embedded NUL matched a valid folder prefix: %q", path)
	}
}

// The object itself is temporary CoTaskMem memory, not a real Explorer object.
// Its synthetic vtable is explicitly pinned while native code can retain it.
// Callback thunks are bounded (two ownership callbacks plus an optional test
// callback per fixture), never created in the GC loop.
func explorerTestDispatch(t *testing.T, extra func(*[7]uintptr)) (*explorerVariant, *atomic.Int32) {
	t.Helper()
	var table [7]uintptr
	var pin runtime.Pinner
	pin.Pin(&table)
	t.Cleanup(pin.Unpin)
	var refs atomic.Int32
	refs.Store(1) // The initial reference belongs exclusively to the VARIANT.
	var freed atomic.Bool
	address, _, _ := explorerOLE.NewProc("CoTaskMemAlloc").Call(unsafe.Sizeof(explorerDispatch{}))
	if address == 0 {
		t.Fatal("temporary native COM backing allocation failed")
	}
	t.Cleanup(func() {
		if !freed.Load() {
			explorerOLE.NewProc("CoTaskMemFree").Call(address)
		}
	})
	table[1] = syscall.NewCallback(func(this uintptr) uintptr {
		if this != address {
			t.Error("AddRef received another native object")
		}
		return uintptr(refs.Add(1))
	})
	table[2] = syscall.NewCallback(func(this uintptr) uintptr {
		if this != address {
			t.Error("Release received another native object")
		}
		n := refs.Add(-1)
		if n == 0 {
			explorerOLE.NewProc("CoTaskMemFree").Call(this)
			freed.Store(true)
		}
		return uintptr(n)
	})
	if extra != nil {
		extra(&table)
	}
	v := &explorerVariant{Kind: 9, Value: address}
	object := v.dispatch()
	if object == nil {
		t.Fatal("tagged native dispatch pointer was lost")
	}
	object.table = &table
	t.Cleanup(v.clear)
	return v, &refs
}

func TestExplorerNativePointerDispatchBorrowAndVariantRelease(t *testing.T) {
	v, refs := explorerTestDispatch(t, nil)
	object := v.dispatch()
	if refs.Load() != 1 || object != v.dispatch() {
		t.Fatal("borrowing changed ownership")
	}
	for i := 0; i < 3; i++ {
		runtime.GC()
		if object.call(1) != 2 || object.call(2) != 1 {
			t.Fatal("native reference count or vtable corrupted")
		}
	}
	v.clear() // Exactly one Release for the VARIANT's original reference.
	if refs.Load() != 0 || v.Kind != 0 || v.dispatch() != nil {
		t.Fatal("VariantClear did not retire its one owned reference")
	}
	v.clear()
	if refs.Load() != 0 {
		t.Fatal("cleared VARIANT released the borrowed pointer twice")
	}
}

func TestExplorerNativePointerCallRetainsGoOutputAcrossGC(t *testing.T) {
	v, _ := explorerTestDispatch(t, func(table *[7]uintptr) {
		table[3] = syscall.NewCallback(func(_ uintptr, out *uint32) uintptr {
			runtime.GC()
			*out = 0x10203040
			return 0
		})
	})
	for i := 0; i < 25; i++ {
		var out uint32
		if hr := v.dispatch().call(3, uintptr(unsafe.Pointer(&out))); hr != 0 || out != 0x10203040 {
			t.Fatal("native call lost its Go output buffer", hr, out)
		}
	}
}
