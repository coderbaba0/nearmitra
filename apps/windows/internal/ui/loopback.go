package ui

// Native render-endpoint capture. No microphone, screen capture or third-party driver.
import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/platform/windows/windowsaudio"
)

type audioGUID = windowsaudio.GUID

var audioClientIID = audioGUID{A: 0x1cb9ad4c, B: 0xdbfa, C: 0x4c32, D: [8]byte{0xb1, 0x78, 0xc2, 0xf5, 0x68, 0xa7, 0x03, 0xb2}}
var audioCaptureIID = audioGUID{A: 0xc8adbd64, B: 0xe71e, C: 0x48a0, D: [8]byte{0xa4, 0xde, 0x18, 0x5c, 0x39, 0x5c, 0xd3, 0x17}}

type audioCOM = windowsaudio.COM

func audioCheck(hr uintptr, operation string) error { return windowsaudio.Check(hr, operation) }
func audioRelease(o *audioCOM)                      { windowsaudio.Release(o) }
func audioEnumerator() (*audioCOM, error)           { return windowsaudio.Enumerator() }

type renderDevice = windowsaudio.RenderDevice

func audioDeviceID(o *audioCOM) string           { return windowsaudio.DeviceID(o) }
func audioDeviceName(o *audioCOM) string         { return windowsaudio.DeviceName(o) }
func listRenderDevices() ([]renderDevice, error) { return windowsaudio.ListRenderDevices() }

type loopbackFormat struct {
	rate                         uint32
	channels, align, bits, valid uint16
	floating                     bool
}

func parseLoopbackFormat(data []byte) (loopbackFormat, error) {
	if len(data) < 18 {
		return loopbackFormat{}, fmt.Errorf("Truncated Windows audio format")
	}
	tag := binary.LittleEndian.Uint16(data)
	f := loopbackFormat{rate: binary.LittleEndian.Uint32(data[4:8]), channels: binary.LittleEndian.Uint16(data[2:4]), align: binary.LittleEndian.Uint16(data[12:14]), bits: binary.LittleEndian.Uint16(data[14:16])}
	f.valid = f.bits
	if tag == 0xfffe {
		if len(data) < 40 || binary.LittleEndian.Uint16(data[16:18]) < 22 {
			return f, fmt.Errorf("Truncated extended audio format")
		}
		f.valid = binary.LittleEndian.Uint16(data[18:20])
		tag = uint16(binary.LittleEndian.Uint32(data[24:28]))
		// KSDATAFORMAT_SUBTYPE_PCM / IEEE_FLOAT share the canonical GUID suffix.
		expected := []byte{0, 0, 0x10, 0, 0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71}
		for i, v := range expected {
			if data[28+i] != v {
				return f, fmt.Errorf("Unsupported audio subformat")
			}
		}
	}
	f.floating = tag == 3
	if (tag != 1 && tag != 3) || f.rate < 8000 || f.rate > 384000 || f.channels < 1 || f.channels > 32 || f.bits%8 != 0 || int(f.align) != int(f.channels)*int(f.bits/8) || f.valid > f.bits {
		return f, fmt.Errorf("Unsupported Windows audio format")
	}
	if f.floating && f.bits != 32 && f.bits != 64 {
		return f, fmt.Errorf("Unsupported floating audio format")
	}
	if !f.floating && f.bits != 16 && f.bits != 24 && f.bits != 32 {
		return f, fmt.Errorf("Unsupported PCM bit depth")
	}
	return f, nil
}
func (f loopbackFormat) sample(data []byte) float32 {
	var value float64
	if f.floating {
		if f.bits == 32 {
			value = float64(math.Float32frombits(binary.LittleEndian.Uint32(data)))
		} else {
			value = math.Float64frombits(binary.LittleEndian.Uint64(data))
		}
	} else {
		switch f.bits {
		case 16:
			value = float64(int16(binary.LittleEndian.Uint16(data))) / 32768
		case 24:
			value = float64(int32(uint32(data[0])|uint32(data[1])<<8|uint32(data[2])<<16)<<8) / 2147483648
		case 32:
			value = float64(int32(binary.LittleEndian.Uint32(data))) / 2147483648
		}
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return float32(math.Max(-1, math.Min(1, value)))
}
func (f loopbackFormat) encode(data []byte, frames uint32, silent bool) ([]byte, error) {
	if frames > 1<<20 {
		return nil, fmt.Errorf("Windows audio packet is too large")
	}
	if !silent && uint64(len(data)) < uint64(frames)*uint64(f.align) {
		return nil, fmt.Errorf("Truncated Windows audio packet")
	}
	out := make([]byte, int(frames)*8) // stereo float32 little-endian, always interleaved L/R
	if silent {
		return out, nil
	}
	step := int(f.bits / 8)
	for i := 0; i < int(frames); i++ {
		frame := data[i*int(f.align):]
		left := f.sample(frame)
		right := left
		if f.channels > 1 {
			right = f.sample(frame[step:])
		}
		if f.channels > 2 { // Include centre/surround channels while retaining headroom.
			sums := [2]float64{float64(left), float64(right)}
			weights := [2]float64{1, 1}
			for c := 2; c < int(f.channels); c++ {
				v := float64(f.sample(frame[c*step:]))
				if c == 2 {
					sums[0] += v * 0.707
					sums[1] += v * 0.707
					weights[0] += .707
					weights[1] += .707
				} else if c != 3 {
					side := c % 2
					sums[side] += v * .5
					weights[side] += .5
				}
			}
			left = float32(sums[0] / weights[0])
			right = float32(sums[1] / weights[1])
		}
		binary.LittleEndian.PutUint32(out[i*8:], math.Float32bits(left))
		binary.LittleEndian.PutUint32(out[i*8+4:], math.Float32bits(right))
	}
	return out, nil
}

type nativeLoopback struct {
	device, client, capture *audioCOM
	format                  loopbackFormat
	name                    string
	endpointID              string
	started                 bool
	cleanupClaimed          bool
	cleanupOutcome          loopbackCleanupOutcome
}

// GetMixFormat owns at least WAVEFORMATEX's packed 18-byte prefix and cbSize
// following bytes. The caller keeps that native allocation alive through this
// copy and IAudioClient.Initialize, then frees it with CoTaskMemFree.
func parseNativeLoopbackFormat(mix *byte) (loopbackFormat, error) {
	if mix == nil {
		return loopbackFormat{}, fmt.Errorf("Missing Windows audio format")
	}
	prefix := unsafe.Slice(mix, 18)
	size := 18 + int(binary.LittleEndian.Uint16(prefix[16:18]))
	if size > 256 {
		return loopbackFormat{}, fmt.Errorf("Invalid Windows audio format size")
	}
	return parseLoopbackFormat(unsafe.Slice(mix, size))
}

func openNativeLoopback(id string) (*nativeLoopback, error) {
	n := &nativeLoopback{}
	success := false
	defer func() {
		if !success {
			n.close()
		}
	}()
	enum, err := audioEnumerator()
	if err != nil {
		return nil, err
	}
	defer audioRelease(enum)
	if id == "" {
		err = audioCheck(enum.Call(4, 0, 1, uintptr(unsafe.Pointer(&n.device))), "Select default playback device")
	} else {
		ptr, e := syscall.UTF16PtrFromString(id)
		if e != nil {
			return nil, e
		}
		err = audioCheck(enum.Call(5, uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&n.device))), "Select playback device")
	}
	if err != nil {
		return nil, fmt.Errorf("%w. Select or connect a Windows playback output. Without speakers/headphones, a virtual playback device is required for Chrome and desktop players. Browser-tab audio remains available", err)
	}
	n.endpointID = audioDeviceID(n.device)
	if n.endpointID == "" {
		return nil, fmt.Errorf("Could not identify the selected Windows playback endpoint")
	}
	n.name = audioDeviceName(n.device)
	if err = audioCheck(n.device.Call(3, uintptr(unsafe.Pointer(&audioClientIID)), 23, 0, uintptr(unsafe.Pointer(&n.client))), "Activate system audio capture"); err != nil {
		return nil, err
	}
	var mix *byte
	if err = audioCheck(n.client.Call(8, uintptr(unsafe.Pointer(&mix))), "Read playback sample rate"); err != nil {
		return nil, err
	}
	defer windowsaudio.Free(uintptr(unsafe.Pointer(mix)))
	n.format, err = parseNativeLoopbackFormat(mix)
	if err != nil {
		return nil, err
	}
	// Shared mode + AUDCLNT_STREAMFLAGS_LOOPBACK. No guessed sample rate.
	if err = audioCheck(n.client.Call(3, 0, 0x20000, 1000000, 0, uintptr(unsafe.Pointer(mix)), 0), "Start playback loopback"); err != nil {
		return nil, err
	}
	if err = audioCheck(n.client.Call(14, uintptr(unsafe.Pointer(&audioCaptureIID)), uintptr(unsafe.Pointer(&n.capture))), "Open loopback packets"); err != nil {
		return nil, err
	}
	if err = audioCheck(n.client.Call(10), "Run playback capture"); err != nil {
		return nil, err
	}
	n.started = true
	success = true
	return n, nil
}
func (n *nativeLoopback) close() {
	_ = n.closeWithOutcome()
}
func (n *nativeLoopback) endpoint() renderDevice {
	return renderDevice{ID: n.endpointID, Name: n.name}
}
func (n *nativeLoopback) mixFormat() loopbackFormat { return n.format }
func (n *nativeLoopback) packet() (packet []byte, packetErr error) {
	var next uint32
	if err := audioCheck(n.capture.Call(5, uintptr(unsafe.Pointer(&next))), "Read loopback packet size"); err != nil {
		return nil, err
	}
	if next == 0 {
		return nil, nil
	}
	var data *byte
	var frames, flags uint32
	if err := audioCheck(n.capture.Call(3, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)), uintptr(unsafe.Pointer(&flags)), 0, 0), "Read loopback audio"); err != nil {
		return nil, err
	}
	// AUDCLNT_S_BUFFER_EMPTY leaves ppData unchanged. Zero frames establishes no
	// measured signal or silence, and ReleaseBuffer(0) is optional in this case.
	if frames == 0 {
		return nil, nil
	}
	defer func() {
		read := frames
		if packetErr != nil {
			read = 0
		} // Rejected metadata was never consumed.
		if err := audioCheck(n.capture.Call(4, uintptr(read)), "Release loopback audio"); err != nil {
			packet = nil
			packetErr = errors.Join(packetErr, err)
		}
	}()
	if frames > 1<<20 {
		return nil, fmt.Errorf("Invalid loopback packet size")
	}
	silent := flags&2 != 0
	var bytes []byte
	if !silent {
		if data == nil {
			return nil, fmt.Errorf("Missing loopback sample buffer")
		}
		bytes = unsafe.Slice(data, int(frames)*int(n.format.align))
	}
	return n.format.encode(bytes, frames, silent)
}
func withAudioCOM(fn func() error) error { return windowsaudio.WithCOM(fn) }
func (hs *HTTPServer) handleAudioDevices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	discovery := discoverSystemAudio(enumerateSystemAudioEndpoints)
	if discovery.Err != nil {
		http.Error(w, discovery.Err.Error(), 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(map[string]interface{}{"devices": discovery.legacyDevices()})
}
func allowLoopbackRequest(r *http.Request) bool {
	if r.Method != http.MethodPost || r.Header.Get("X-NearMitra-Audio") != "loopback" {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(u.Host, r.Host) {
			return false
		}
	}
	return true
}
func (hs *HTTPServer) handleAudioLoopback(w http.ResponseWriter, r *http.Request) {
	if !allowLoopbackRequest(r) {
		http.Error(w, "Start system audio from NearMitra", 403)
		return
	}
	if _, valid := localOperationPrincipal(r); !valid {
		http.Error(w, "Start system audio from NearMitra", 403)
		return
	}
	lease, admissionErr := acquireSystemAudio(r)
	if admissionErr != nil {
		if errors.Is(admissionErr, resource.ErrAdmissionBusy) {
			http.Error(w, "System audio is already being captured. Stop the previous wireless audio session", 409)
		} else {
			http.Error(w, "System audio request is no longer available", 503)
		}
		return
	}
	// Release only after request-owned native cleanup AND COM scope return.
	// Context cancellation cannot prove a blocked native operation has stopped.
	defer lease.Release()
	err := withAudioCOM(func() error {
		session, err := startSystemAudioCapture(r.URL.Query().Get("device"))
		if err != nil {
			return err
		}
		if err := lease.Activate(session.ResourceID, session.StartedAt); err != nil {
			hs.closeSystemAudioCapture(session, lease)
			return err
		}
		session.liveState = &hs.audioState
		session.liveToken = hs.audioState.Start(session.ResourceID, session.StartedAt)
		if session.liveToken == 0 {
			hs.closeSystemAudioCapture(session, lease)
			return fmt.Errorf("System audio session observation is unavailable")
		}
		session.workflow = hs.activityWorkflow()
		session.workflowSession = audioWorkflowSessionID(lease.ID(), session.StartedAt)
		session.workflow.startSession(session.workflowSession)
		defer func() {
			hs.closeSystemAudioCapture(session, lease)
		}()
		n := session.source
		format := n.mixFormat()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Audio-Sample-Rate", fmt.Sprint(format.rate))
		w.Header().Set("X-Audio-Channels", "2")
		w.Header().Set("X-Audio-Device", url.QueryEscape(session.DisplayName))
		hs.AddLog(fmt.Sprintf("[AUDIO] Native playback capture: %s, %d Hz, %d input channels; active endpoint=%s, started=%s (audibility unknown)", session.DisplayName, format.rate, format.channels, session.ResourceID, session.StartedAt.Format(time.RFC3339Nano)))
		w.WriteHeader(200)
		flusher, ok := w.(http.Flusher)
		if !ok {
			return fmt.Errorf("Streaming audio is unavailable")
		}
		flusher.Flush()
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-r.Context().Done():
				lease.RequestCancel()
				return nil
			case <-ticker.C:
				for i := 0; i < 32; i++ {
					packet, e := n.packet()
					if e != nil {
						hs.AddLog("[AUDIO] Native capture ended: " + e.Error())
						return nil
					}
					if len(packet) == 0 {
						break
					}
					// Observe the converted native PCM; no additional capture or buffering.
					session.observeAudio(packet, hs.AddLog)
					if _, e = w.Write(packet); e != nil {
						return nil
					}
					flusher.Flush()
				}
			}
		}
	})
	if err != nil {
		hs.AddLog("[AUDIO] Native capture failed: " + err.Error())
		http.Error(w, err.Error(), 503)
	}
}
