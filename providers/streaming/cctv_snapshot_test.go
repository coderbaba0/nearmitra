package streaming

import (
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestStreamSnapshotIsDetachedAndContainsOnlyDisplayScalars(t *testing.T) {
	called := false
	s := &StreamState{
		Active: true, SelectedFilter: CVFilterMotionDetection, IsRecording: true,
		TorchOn: true, MotionScore: 42, CropHealthStatus: "observed diagnostic",
		PeerID: "private-id", PeerIP: "192.0.2.7", PeerName: "private name",
		FrameBytes: []byte("private frame"), RecordingPath: "private path",
		OnFrameReady:      func([]byte) { called = true },
		OnRecordingUpdate: func(bool, string) { called = true },
	}
	want := StreamSnapshot{true, CVFilterMotionDetection, true, true, 42, "observed diagnostic"}
	got := s.Snapshot()
	if got != want || called {
		t.Fatalf("snapshot = %#v, callbacks called = %v; want %#v without callbacks", got, called, want)
	}

	// A snapshot carries no aliases back into mutable stream state.
	s.mu.Lock()
	s.Active, s.SelectedFilter, s.IsRecording, s.TorchOn = false, CVFilterNone, false, false
	s.MotionScore, s.CropHealthStatus = 0, "changed"
	s.FrameBytes[0] = 'X'
	s.mu.Unlock()
	if got != want {
		t.Fatalf("saved snapshot changed after state mutation: %#v", got)
	}
	got.CropHealthStatus = "local copy"
	if next := s.Snapshot(); next.CropHealthStatus != "changed" {
		t.Fatalf("editing snapshot changed source state: %#v", next)
	}

	typ := reflect.TypeOf(StreamSnapshot{})
	fields := []struct {
		name string
		kind reflect.Kind
	}{
		{"Active", reflect.Bool}, {"SelectedFilter", reflect.String},
		{"IsRecording", reflect.Bool}, {"TorchOn", reflect.Bool},
		{"MotionScore", reflect.Int}, {"CropHealthStatus", reflect.String},
	}
	if typ.NumField() != len(fields) {
		t.Fatalf("snapshot has %d fields, want only %d display scalars", typ.NumField(), len(fields))
	}
	for i, wantField := range fields {
		field := typ.Field(i)
		if field.Name != wantField.name || field.Type.Kind() != wantField.kind || !field.IsExported() {
			t.Errorf("field %d = %s %s, want exported %s %s", i, field.Name, field.Type, wantField.name, wantField.kind)
		}
	}
}

func TestStreamSnapshotWaitsForCoherentLockedTuple(t *testing.T) {
	s := &StreamState{}
	s.mu.Lock()
	s.Active, s.SelectedFilter, s.IsRecording = true, CVFilterCropHealth, true
	entered := make(chan struct{})
	result := make(chan StreamSnapshot, 1)
	go func() {
		close(entered)
		result <- s.Snapshot()
	}()
	<-entered
	select {
	case got := <-result:
		s.mu.Unlock()
		t.Fatalf("snapshot escaped while the writer owned the state lock: %#v", got)
	case <-time.After(20 * time.Millisecond):
	}
	s.TorchOn, s.MotionScore, s.CropHealthStatus = true, 73, "complete tuple"
	s.mu.Unlock()
	select {
	case got := <-result:
		want := StreamSnapshot{true, CVFilterCropHealth, true, true, 73, "complete tuple"}
		if got != want {
			t.Fatalf("snapshot = %#v, want coherent %#v", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("snapshot did not return after the writer released the state lock")
	}
}

func TestStreamSnapshotConcurrentSetFilterUsesActualStateLock(t *testing.T) {
	s := &StreamState{SelectedFilter: CVFilterNone}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 1000; i++ {
			s.SetFilter(CVFilterMotionDetection)
			s.SetFilter(CVFilterCropHealth)
			s.SetFilter(CVFilterNone)
			runtime.Gosched()
		}
	}()
	for reader := 0; reader < 4; reader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 1000; i++ {
				got := s.Snapshot()
				switch got.SelectedFilter {
				case CVFilterNone:
				case CVFilterMotionDetection:
					if got.MotionScore != 42 {
						t.Errorf("motion filter observed without its same-update score: %#v", got)
						return
					}
				case CVFilterCropHealth:
					if got.CropHealthStatus != "AI Leaf Scan: Mild Leaf Spot Detected (Sector-B)" {
						t.Errorf("crop filter observed without its same-update diagnostic: %#v", got)
						return
					}
				default:
					t.Errorf("unexpected concurrent filter: %#v", got)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()
}
