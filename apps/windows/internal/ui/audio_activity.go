package ui

import (
	"encoding/binary"
	"fmt"
	"math"
	"nearmitra-windows-app/platform/windows/audioipc"
	"time"
)

// Levels are stereo RMS relative to full scale, measured over fixed ~10 ms
// windows. Hysteresis and sustained valid audio durations suppress short spikes.
const (
	audioActivityThreshold  = 0.01
	audioQuietThreshold     = 0.005
	audioActivityDurationMS = 150
	audioQuietDurationMS    = 500
	audioLevelWindowMS      = 10
	audioActivityStarted    = "Audio activity started"
	audioActivityQuiet      = "Audio activity returned to quiet"
)

// audioActivityDetector retains only bounded scalar measurements, never PCM.
// It is used by one successfully started capture session on its handler thread.
type audioActivityDetector struct {
	rate               uint32
	active             bool
	windowFrames       uint64
	energy             float64
	pendingFrames      uint64
	classified         bool
	initialQuietFrames uint64
}

type audioActivityTransition struct {
	Signal audioipc.Signal
	Event  string // Empty for initial measured quiet: it is classification, not a return.
}

func (d *audioActivityDetector) reset() { *d = audioActivityDetector{} }

func (d *audioActivityDetector) discardMeasurement() {
	d.windowFrames, d.pendingFrames, d.energy = 0, 0, 0
	d.initialQuietFrames = 0
}

// consume accepts converted stereo float32 LE (8 bytes/frame). Packet boundaries
// never define measurement windows. Empty reads contribute no audio duration.
// Invalid/missing samples cannot fabricate measured quiet or bridge a pending
// transition across invalid data. Current active state survives an unknown gap.
func (d *audioActivityDetector) consume(pcm []byte, emit func(string)) {
	d.measure(pcm, func(transition audioActivityTransition) {
		if transition.Event != "" {
			emit(transition.Event)
		}
	})
}

func (d *audioActivityDetector) measure(pcm []byte, publish func(audioActivityTransition)) {
	if len(pcm) == 0 {
		return
	}
	if d.rate == 0 || len(pcm)%8 != 0 {
		d.discardMeasurement()
		return
	}
	windowSize := uint64(d.rate) * audioLevelWindowMS / 1000
	if windowSize == 0 {
		return
	}
	for offset := 0; offset < len(pcm); offset += 8 {
		left := float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[offset:])))
		right := float64(math.Float32frombits(binary.LittleEndian.Uint32(pcm[offset+4:])))
		if math.IsNaN(left) || math.IsNaN(right) || math.IsInf(left, 0) || math.IsInf(right, 0) {
			d.discardMeasurement()
			continue
		}
		left = math.Max(-1, math.Min(1, left))
		right = math.Max(-1, math.Min(1, right))
		d.energy += (left*left + right*right) / 2
		d.windowFrames++
		if d.windowFrames != windowSize {
			continue
		}
		level := math.Sqrt(d.energy / float64(windowSize))
		d.energy, d.windowFrames = 0, 0
		if !d.classified {
			if level <= audioQuietThreshold {
				d.initialQuietFrames += windowSize
			} else {
				d.initialQuietFrames = 0
			}
			if d.initialQuietFrames*1000 >= uint64(d.rate)*audioQuietDurationMS {
				d.classified = true
				d.initialQuietFrames = 0
				publish(audioActivityTransition{Signal: audioipc.Quiet})
			}
		}
		threshold, duration := audioActivityThreshold, uint64(audioActivityDurationMS)
		qualifies := level >= threshold
		if d.active {
			duration = audioQuietDurationMS
			qualifies = level <= audioQuietThreshold
		}
		if !qualifies {
			d.pendingFrames = 0
			continue
		}
		d.pendingFrames += windowSize
		if d.pendingFrames*1000 < uint64(d.rate)*duration {
			continue
		}
		d.pendingFrames = 0
		d.active = !d.active
		d.classified = true
		d.initialQuietFrames = 0
		if d.active {
			publish(audioActivityTransition{Signal: audioipc.Active, Event: audioActivityStarted})
		} else {
			publish(audioActivityTransition{Signal: audioipc.Quiet, Event: audioActivityQuiet})
		}
	}
}

func (s *systemAudioCaptureSession) observeAudio(pcm []byte, log func(string)) {
	if !s.Active {
		return
	}
	s.activity.measure(pcm, func(transition audioActivityTransition) {
		at := time.Now()
		if s.liveState != nil {
			s.liveState.Transition(s.liveToken, transition.Signal, at)
		}
		if transition.Event != "" {
			log(fmt.Sprintf("[AUDIO] %s: endpoint=%s, observed=%s", transition.Event, s.ResourceID, at.Format(time.RFC3339Nano)))
		}
		if transition.Signal == audioipc.Active && s.workflow != nil {
			s.activitySequence++
			s.workflow.submit(audioWorkflowEvent{EndpointID: s.ResourceID, SessionID: s.workflowSession, Sequence: s.activitySequence, EventAt: at})
		}
	})
}
