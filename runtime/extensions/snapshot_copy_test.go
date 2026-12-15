package extensions

import (
	"reflect"
	"testing"
	"time"
)

func TestSnapshotCopyPreservesNilAndEmptyManifestSlices(t *testing.T) {
	for _, empty := range []bool{false, true} {
		m := &Manager{state: State{Manifest: Manifest{}}}
		if empty {
			m.state.Manifest.SupportedHosts = []string{}
			m.state.Manifest.RequestedPermissions = []string{}
			m.state.Manifest.Capabilities = []Capability{}
		}
		got := m.Snapshot().Manifest
		if (got.SupportedHosts != nil) != empty || (got.RequestedPermissions != nil) != empty || (got.Capabilities != nil) != empty {
			t.Fatalf("nil/empty slices changed: empty=%v got=%+v", empty, got)
		}
	}
}

func TestSnapshotCopyAllMutableStateFieldsAreDetached(t *testing.T) {
	for _, kind := range []string{"bundled", "external"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			bundled := snapshotContractBundled(&calls)
			external := snapshotContractExternal(&calls)
			start, done := snapshotContractTime.Add(-time.Second), snapshotContractTime
			bundled.state.LastCheck.StartedAt, bundled.state.LastCheck.CompletedAt = &start, &done
			external.state.LastCheck.StartedAt, external.state.LastCheck.CompletedAt = &start, &done
			snapshot := bundled.Snapshot
			if kind == "external" {
				snapshot = func() State { return external.Snapshot().State }
			}
			baseline := snapshot()
			for _, mutate := range []func(*State){
				func(s *State) { s.Manifest.SupportedHosts[0] = "modified" },
				func(s *State) { s.Manifest.RequestedPermissions[0] = "modified" },
				func(s *State) { s.Manifest.Capabilities[0].Name = "modified" },
				func(s *State) { *s.LastCheck.StartedAt = time.Time{} },
				func(s *State) { *s.LastCheck.CompletedAt = time.Time{} },
				func(s *State) { *s.LastObservationReceivedAt = time.Time{} },
				func(s *State) { s.LastObservation.SourceID = "modified" },
				func(s *State) { s.LastObservation.ObservedAt = time.Time{} },
				func(s *State) { s.LastObservation.Value = 42 },
				func(s *State) {
					if s.LastObservation.Job != nil {
						s.LastObservation.Job.JobID = "modified"
					}
				},
				func(s *State) {
					if s.LastObservation.Job != nil {
						s.LastObservation.Job.SourceTimestamp = time.Time{}
					}
				},
			} {
				copy := snapshot()
				mutate(&copy)
				if got := snapshot(); !reflect.DeepEqual(got, baseline) {
					t.Fatalf("returned state mutation reached owner\ngot=%+v\nwant=%+v", got, baseline)
				}
			}
			if calls != 0 {
				t.Fatalf("snapshot called provider %d times", calls)
			}
		})
	}
}

func TestSnapshotCopyCanonicalizesStructuredNumericFieldAndPreservesTime(t *testing.T) {
	calls := 0
	external := snapshotContractExternal(&calls)
	external.state.LastObservation.Value = 99 // Ignored by the existing job_status JSON contract.
	job := external.Snapshot().LastObservation
	if job.Value != 0 || external.state.LastObservation.Value != 99 || !job.ObservedAt.Equal(snapshotContractTime) || !job.Job.SourceTimestamp.Equal(snapshotContractTime.Add(-5*time.Second)) {
		t.Fatal("structured numeric omission, source time or owner changed", job)
	}
	snapshotContractJSON(t, external.Capabilities(), snapshotJobGolden)
	bundled := snapshotContractBundled(&calls)
	bundled.state.LastObservation.Value = 0
	at := time.Now() // Contains a monotonic reading on supported Go platforms.
	bundled.state.LastObservation.ObservedAt = at
	copy := bundled.Snapshot().LastObservation
	if copy.Value != 0 || !copy.ObservedAt.Equal(at) {
		t.Fatal("zero or time instant changed", copy)
	}
	if calls != 0 {
		t.Fatalf("snapshot called provider %d times", calls)
	}
}
