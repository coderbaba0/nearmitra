package ui

import (
	"context"
	"encoding/binary"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Opt-in controlled playback through one real, user-started HTTP capture.
// Only a VB-Audio default is used; this test does not switch Windows settings.
func TestAudioActivityLiveWASAPI(t *testing.T) {
	if os.Getenv("NEARMITRA_AUDIO_ACTIVITY_LIVE_TEST") != "1" {
		t.Skip("opt-in VB-Audio activity validation")
	}
	devices, err := enumerateSystemAudioEndpoints()
	if err != nil {
		t.Fatal(err)
	}
	var target renderDevice
	for _, device := range devices {
		if device.Default {
			target = device
			break
		}
	}
	if target.ID == "" || !strings.Contains(target.Name, "VB-Audio") {
		t.Skip("VB-Audio default endpoint not available; settings were not changed")
	}
	hs := &HTTPServer{}
	handlerDone := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(handlerDone)
		hs.handleAudioLoopback(w, authorizedAudioFixtureRequest(r))
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	request, _ := http.NewRequestWithContext(ctx, "POST", server.URL+"/api/audio/loopback?device="+url.QueryEscape(target.ID), nil)
	request.Header.Set("X-NearMitra-Audio", "loopback")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Fatalf("capture startup: %s", response.Status)
	}
	drained := make(chan struct{})
	go func() { defer close(drained); _, _ = io.Copy(io.Discard, response.Body) }()
	// A two-second mono PCM16 WAV: 400 ms measured quiet, 400 ms 440-Hz
	// tone, 1200 ms measured quiet. The zeros are actual rendered samples.
	rate, frames := 48000, 96000
	wav := make([]byte, 44+frames*2)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], uint32(rate))
	binary.LittleEndian.PutUint32(wav[28:], uint32(rate*2))
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], uint32(frames*2))
	for frame := rate * 400 / 1000; frame < rate*800/1000; frame++ {
		binary.LittleEndian.PutUint16(wav[44+frame*2:], uint16(int16(math.Sin(2*math.Pi*440*float64(frame)/float64(rate))*3200)))
	}
	played := make(chan uintptr, 1)
	go func() {
		result, _, _ := syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW").Call(uintptr(unsafe.Pointer(&wav[0])), 0, 6)
		runtime.KeepAlive(wav)
		played <- result
	}()
	if <-played == 0 {
		t.Fatal("Windows did not render the controlled sample")
	}
	snapshot := func() string { hs.mu.RLock(); defer hs.mu.RUnlock(); return strings.Join(hs.logs, "\n") }
	deadline := time.Now().Add(3 * time.Second)
	for !strings.Contains(snapshot(), audioActivityQuiet) && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	logs := snapshot()
	for _, event := range []string{audioActivityStarted, audioActivityQuiet} {
		if strings.Count(logs, event) != 1 || !strings.Contains(logs, event+": endpoint="+target.ID+", observed=") {
			t.Errorf("missing real transition %q: %s", event, logs)
		}
	}
	cancel()
	response.Body.Close()
	select {
	case <-handlerDone:
	case <-time.After(time.Second):
		t.Fatal("native handler did not clean up")
	}
	<-drained
	logs = snapshot()
	if !strings.Contains(logs, "Native capture inactive: endpoint="+target.ID) || strings.Count(logs, audioActivityQuiet) != 1 {
		t.Errorf("cleanup fabricated quiet or missed lifecycle end: %s", logs)
	}
	t.Logf("current-source HTTP capture on %s (%s):\n%s", target.Name, target.ID, logs)
}
