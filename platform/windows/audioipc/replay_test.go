package audioipc

import (
	"strings"
	"testing"
	"time"
)

func TestReplaySnapshotLifecycleAndPrivacy(t *testing.T) {
	var s ReplayState
	if s.Snapshot().Status != "no_completed_replay" {
		t.Fatal("invented result")
	}
	count, w, d, tol, declared := 3, 12.75, 0.0, 0.1, true
	r := ReplayResult{SchemaVersion: 1, Mode: "replay", BatchID: `C:\Users\private\file.json`, Outcome: "MATCH", Reason: `C:\PRIVATE`, CameraCount: &count, ExpectedWeightKG: &w, MeasuredChangeKG: &w, DifferenceKG: &d, ToleranceKG: &tol, Source: "imported_file", CameraDeclaredVerified: &declared, RunTime: time.Now()}
	if !s.Store(r, "a", 1) {
		t.Fatal("valid result rejected")
	}
	count = 99
	first := s.Snapshot()
	if *first.Result.CameraCount != 3 || strings.Contains(first.Result.BatchID, `\`) || strings.Contains(first.Result.Reason, "PRIVATE") || first.Result.IndependentlyVerified {
		t.Fatal("state leaked or aliased")
	}
	*first.Result.CameraCount = 88
	if *s.Snapshot().Result.CameraCount != 3 {
		t.Fatal("snapshot mutation reached state")
	}
	r.BatchID = "older"
	r.RunTime = r.RunTime.Add(-time.Second)
	s.Store(r, "b", 2)
	if s.Snapshot().Result.BatchID == "older" {
		t.Fatal("stale publication overwrote current")
	}
	r.IndependentlyVerified = true
	if s.Store(r, "a", 3) {
		t.Fatal("trust escalation accepted")
	}
}
