package ui

import (
	"encoding/binary"
	"math"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"
)

type p7CaptureCOM struct{ table *[16]uintptr }
type p7CaptureFixture struct {
	object                   *p7CaptureCOM
	data                     *byte
	address                  uintptr
	next, frames, flags      uint32
	getStatus, releaseStatus uintptr
	gets, releases           int
	releasedFrames           uint32
}

var p7CaptureTestMu sync.Mutex
var p7CaptureCurrent atomic.Pointer[p7CaptureFixture]
var p7CaptureCallbacksOnce sync.Once
var p7CaptureNext, p7CaptureGet, p7CaptureRelease uintptr

func p7CaptureCallbacks() {
	p7CaptureCallbacksOnce.Do(func() {
		p7CaptureNext = syscall.NewCallback(func(_ uintptr, out *uint32) uintptr { *out = p7CaptureCurrent.Load().next; return 0 })
		p7CaptureGet = syscall.NewCallback(func(_ uintptr, data **byte, frames, flags *uint32, _ *uint64, _ *uint64) uintptr {
			f := p7CaptureCurrent.Load()
			f.gets++
			*frames = f.frames
			*flags = f.flags
			if f.getStatus != 0 {
				return f.getStatus
			}
			*data = f.data
			runtime.GC()
			return 0
		})
		p7CaptureRelease = syscall.NewCallback(func(_ uintptr, frames uint32) uintptr {
			f := p7CaptureCurrent.Load()
			f.releases++
			f.releasedFrames = frames
			if f.data != nil {
				for i := range unsafe.Slice(f.data, 8) {
					unsafe.Slice(f.data, 8)[i] = 0
				}
			}
			return f.releaseStatus
		})
	})
}

func p7NativePCM(t *testing.T) (uintptr, *byte) {
	t.Helper()
	address, _, _ := explorerOLE.NewProc("CoTaskMemAlloc").Call(8)
	if address == 0 {
		t.Fatal("temporary native PCM allocation failed")
	}
	// The allocator returns a native LPVOID word, interpreted as its typed ABI
	// pointer slot. This is not a Go pointer saved as an integer.
	word := address
	data := *(**byte)(unsafe.Pointer(&word))
	bytes := unsafe.Slice(data, 8)
	binary.LittleEndian.PutUint32(bytes, math.Float32bits(.25))
	binary.LittleEndian.PutUint32(bytes[4:], math.Float32bits(-.5))
	t.Cleanup(func() { explorerOLE.NewProc("CoTaskMemFree").Call(address) })
	return address, data
}

func p7Capture(t *testing.T, f *p7CaptureFixture) *nativeLoopback {
	t.Helper()
	p7CaptureCallbacks()
	table := &[16]uintptr{}
	table[3] = p7CaptureGet
	table[4] = p7CaptureRelease
	table[5] = p7CaptureNext
	f.object = &p7CaptureCOM{table: table}
	var pins runtime.Pinner
	pins.Pin(f.object)
	pins.Pin(table)
	t.Cleanup(pins.Unpin)
	p7CaptureCurrent.Store(f)
	t.Cleanup(func() { p7CaptureCurrent.Store(nil) })
	return &nativeLoopback{capture: (*audioCOM)(unsafe.Pointer(f.object)), format: loopbackFormat{rate: 48000, channels: 1, align: 4, bits: 32, valid: 32, floating: true}}
}

func TestP7NativePacketCopiesBeforeReleaseAndHonorsSilentFlag(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p7CaptureTestMu.Lock()
	defer p7CaptureTestMu.Unlock()
	for _, silent := range []bool{false, true} {
		t.Run(map[bool]string{false: "native-data", true: "silent-no-data"}[silent], func(t *testing.T) {
			f := &p7CaptureFixture{next: 2, frames: 2}
			if silent {
				f.flags = 2
			} else {
				f.address, f.data = p7NativePCM(t)
			}
			n := p7Capture(t, f)
			out, err := n.packet()
			if err != nil || len(out) != 16 || f.gets != 1 || f.releases != 1 || f.releasedFrames != 2 {
				t.Fatal(len(out), err, f)
			}
			want := []float32{.25, .25, -.5, -.5}
			if silent {
				want = []float32{0, 0, 0, 0}
			}
			runtime.GC()
			for i, v := range want {
				if got := math.Float32frombits(binary.LittleEndian.Uint32(out[i*4:])); got != v {
					t.Fatal("native buffer retained after ReleaseBuffer", got, v)
				}
			}
		})
	}
}

func TestP7NativePacketEmptyAndReleaseFailure(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p7CaptureTestMu.Lock()
	defer p7CaptureTestMu.Unlock()
	t.Run("empty-is-not-silence-or-error", func(t *testing.T) {
		f := &p7CaptureFixture{next: 1, getStatus: 0x08890001}
		n := p7Capture(t, f)
		out, err := n.packet()
		if err != nil || len(out) != 0 || f.releases != 0 {
			t.Fatal("legal empty packet was treated as a sample/failure", len(out), err, f.releases)
		}
	})
	t.Run("release-failure-is-not-successful-packet", func(t *testing.T) {
		f := &p7CaptureFixture{next: 2, frames: 2, releaseStatus: 0x80004005}
		f.address, f.data = p7NativePCM(t)
		n := p7Capture(t, f)
		out, err := n.packet()
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "Release loopback audio") || f.releases != 1 {
			t.Fatal("native release failure hidden", len(out), err, f.releases)
		}
	})
}

func TestP7NativePacketInvalidDataRetainsExactRelease(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p7CaptureTestMu.Lock()
	defer p7CaptureTestMu.Unlock()
	for _, kind := range []string{"missing", "oversized", "native-failure", "no-packet"} {
		t.Run(kind, func(t *testing.T) {
			f := &p7CaptureFixture{next: 2, frames: 2}
			wantReleases := 1
			switch kind {
			case "oversized":
				f.frames = (1 << 20) + 1
			case "native-failure":
				f.getStatus = 0x80004005
				wantReleases = 0
			case "no-packet":
				f.next = 0
				wantReleases = 0
			}
			n := p7Capture(t, f)
			out, err := n.packet()
			if len(out) != 0 || f.releases != wantReleases || f.releasedFrames != 0 {
				t.Fatal("unread packet claimed consumed or wrong release", len(out), f.releases, f.releasedFrames)
			}
			if (kind == "no-packet") != (err == nil) {
				t.Fatal(kind, err)
			}
		})
	}
}

func p7NativeMixMemory(t *testing.T, size int) (*byte, func()) {
	t.Helper()
	address, _, _ := explorerOLE.NewProc("CoTaskMemAlloc").Call(uintptr(size))
	if address == 0 {
		t.Fatal("temporary mix allocation failed")
	}
	// Keep the allocator's ABI word and ownership here. Callers receive a typed
	// native pointer; Go1.25.0 otherwise panics lowering the adjacent bulk copy.
	word := address
	ptr := *(**byte)(unsafe.Pointer(&word))
	var once sync.Once
	free := func() { once.Do(func() { explorerOLE.NewProc("CoTaskMemFree").Call(address) }) }
	t.Cleanup(free)
	return ptr, free
}

func TestP7NativeMixFormatUsesPackedPrefixAndCopiesMetadata(t *testing.T) {
	if _, err := parseNativeLoopbackFormat(nil); err == nil {
		t.Fatal("nil native format accepted")
	}
	for _, bits := range []uint16{16, 32} {
		data := testWaveFormat(1, bits, 2, 48000)
		ptr, free := p7NativeMixMemory(t, len(data))
		copy(unsafe.Slice(ptr, len(data)), data)
		f, err := parseNativeLoopbackFormat(ptr)
		free()
		if err != nil || f.bits != bits || f.rate != 48000 || f.channels != 2 {
			t.Fatal("packed native format changed", f, err)
		}
	}
	data := testWaveFormat(1, 16, 2, 48000)
	binary.LittleEndian.PutUint16(data[16:18], 256)
	if _, err := parseNativeLoopbackFormat(&data[0]); err == nil {
		t.Fatal("oversized native format accepted")
	}
}
