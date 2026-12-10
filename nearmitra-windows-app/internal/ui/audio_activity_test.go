package ui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
)

func activityPCM(rate, milliseconds int, amplitude float64) []byte {
	frames := rate * milliseconds / 1000
	pcm := make([]byte, frames*8)
	for frame := 0; frame < frames; frame++ {
		value := float32(amplitude * math.Sin(2*math.Pi*440*float64(frame)/float64(rate)))
		binary.LittleEndian.PutUint32(pcm[frame*8:], math.Float32bits(value))
		binary.LittleEndian.PutUint32(pcm[frame*8+4:], math.Float32bits(value))
	}
	return pcm
}

func TestAudioActivityTransitionsUseSustainedAudio(t *testing.T) {
	d := audioActivityDetector{rate: 48000}
	var events []string
	emit := func(event string) { events = append(events, event) }
	d.consume(activityPCM(48000, 1000, 0), emit)
	d.consume(activityPCM(48000, 40, .1), emit)
	d.consume(activityPCM(48000, 1000, 0), emit)
	if len(events) != 0 {
		t.Fatalf("initial quiet/spike emitted: %v", events)
	}
	d.consume(activityPCM(48000, 150, .1), emit)
	d.consume(activityPCM(48000, 500, .1), emit)
	if len(events) != 1 || events[0] != audioActivityStarted {
		t.Fatalf("start duplicated or missing: %v", events)
	}
	// In the hysteresis band: preserve active state, without accumulating quiet.
	d.consume(activityPCM(48000, 600, .01), emit)
	d.consume(activityPCM(48000, 499, 0), emit)
	if len(events) != 1 {
		t.Fatal("quiet emitted without its sustained duration")
	}
	d.consume(activityPCM(48000, 1, 0), emit)
	d.consume(activityPCM(48000, 1000, 0), emit)
	if len(events) != 2 || events[1] != audioActivityQuiet {
		t.Fatalf("quiet missing or duplicated: %v", events)
	}
}

func TestAudioActivityPacketSizesAndSampleRates(t *testing.T) {
	for _, rate := range []int{8000, 44100, 48000, 96000} {
		pcm := append(activityPCM(rate, 300, 0), activityPCM(rate, 500, .1)...)
		pcm = append(pcm, activityPCM(rate, 700, 0)...)
		for _, chunkFrames := range []int{1, 137, 480, 8192, len(pcm) / 8} {
			d := audioActivityDetector{rate: uint32(rate)}
			var events []string
			for offset := 0; offset < len(pcm); {
				end := offset + chunkFrames*8
				if end > len(pcm) {
					end = len(pcm)
				}
				d.consume(pcm[offset:end], func(event string) { events = append(events, event) })
				offset = end
			}
			if strings.Join(events, ",") != audioActivityStarted+","+audioActivityQuiet {
				t.Fatalf("packet/rate dependent: rate=%d chunk=%d events=%v", rate, chunkFrames, events)
			}
		}
	}
}

func TestAudioActivityUnknownSamplesAndCleanupAreNotQuiet(t *testing.T) {
	source := &fakeLoopbackCapture{}
	s := &systemAudioCaptureSession{Active: true, ResourceID: "resolved-endpoint", source: source, activity: audioActivityDetector{rate: 48000}}
	var logs []string
	log := func(line string) { logs = append(logs, line) }
	s.observeAudio(activityPCM(48000, 200, .1), log)
	s.observeAudio(nil, log)
	s.observeAudio([]byte{0}, log)
	invalid := make([]byte, 8)
	binary.LittleEndian.PutUint32(invalid, math.Float32bits(float32(math.NaN())))
	s.observeAudio(invalid, log)
	if len(logs) != 1 || !s.activity.active {
		t.Fatal("unknown samples fabricated quiet")
	}
	s.close()
	s.observeAudio(activityPCM(48000, 1000, 0), log)
	if len(logs) != 1 || s.activity != (audioActivityDetector{}) || source.closed != 1 {
		t.Fatalf("cleanup fabricated event or retained state: %v %+v", logs, s.activity)
	}
	fresh := audioActivityDetector{rate: 48000}
	fresh.consume(activityPCM(48000, 1000, 0), func(string) { t.Fatal("fresh session inherited active state") })
}

type activitySequenceCapture struct {
	fakeLoopbackCapture
	packets [][]byte
}

func (s *activitySequenceCapture) packet() ([]byte, error) {
	if len(s.packets) == 0 {
		return nil, errors.New("capture ended")
	}
	packet := s.packets[0]
	s.packets = s.packets[1:]
	return packet, nil
}

func TestWASAPIHandlerEmitsActivityForResolvedEndpointWithoutChangingPCM(t *testing.T) {
	original := openSystemAudioCapture
	t.Cleanup(func() { openSystemAudioCapture = original })
	quiet, tone := activityPCM(48000, 600, 0), activityPCM(48000, 300, .1)
	source := &activitySequenceCapture{fakeLoopbackCapture: fakeLoopbackCapture{device: renderDevice{ID: "resolved-default-id", Name: "Output"}}, packets: [][]byte{quiet, tone, tone, quiet}}
	openSystemAudioCapture = func(string) (loopbackCapture, error) { return source, nil }
	hs, w := &HTTPServer{}, httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/audio/loopback", nil)
	r.Header.Set("X-NearMitra-Audio", "loopback")
	hs.handleAudioLoopback(w, authorizedAudioFixtureRequest(r))
	logs := strings.Join(hs.logs, "\n")
	for _, event := range []string{audioActivityStarted, audioActivityQuiet} {
		if strings.Count(logs, event) != 1 || !strings.Contains(logs, event+": endpoint=resolved-default-id, observed=") {
			t.Fatalf("missing wired transition: %s", logs)
		}
	}
	want := bytes.Join([][]byte{quiet, tone, tone, quiet}, nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) || source.closed != 1 {
		t.Fatal("activity detection changed stream or cleanup")
	}
}
