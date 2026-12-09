package audioipc

import (
	"encoding/json"
	"math"
	"strings"
	"sync"
	"time"
)

// ReplayResult is a compact UI declaration, never independent verification.
// Source is a closed origin enum, not a filename or free-form imported label.
type ReplayResult struct {
	SchemaVersion          int       `json:"schema_version"`
	Mode                   string    `json:"mode"`
	BatchID                string    `json:"batch_id"`
	Outcome                string    `json:"outcome"`
	Reason                 string    `json:"reason"`
	CameraCount            *int      `json:"camera_count"`
	ExpectedWeightKG       *float64  `json:"expected_weight_kg"`
	MeasuredChangeKG       *float64  `json:"measured_change_kg"`
	DifferenceKG           *float64  `json:"difference_kg"`
	ToleranceKG            *float64  `json:"tolerance_kg"`
	Source                 string    `json:"source"`
	CameraDeclaredVerified *bool     `json:"camera_declared_verified"`
	IndependentlyVerified  bool      `json:"independently_verified_by_nearmitra"`
	VerificationBasis      string    `json:"verification_basis"`
	RunTime                time.Time `json:"run_time"`
}
type ReplaySnapshot struct {
	Version   int           `json:"version"`
	Available bool          `json:"available"`
	Status    string        `json:"status"`
	Reason    string        `json:"reason,omitempty"`
	Result    *ReplayResult `json:"result,omitempty"`
}
type ReplayState struct {
	mu        sync.Mutex
	result    *ReplayResult
	publisher string
	sequence  uint64
}

func ValidReplayResult(r ReplayResult) bool {
	if r.SchemaVersion != 1 || r.Mode != "replay" || len(r.BatchID) == 0 || len(r.BatchID) > 128 || len(r.Reason) == 0 || len(r.Reason) > 512 || r.RunTime.IsZero() || r.RunTime.After(time.Now().Add(time.Minute)) || r.IndependentlyVerified {
		return false
	}
	if r.Outcome != "MATCH" && r.Outcome != "MISMATCH" && r.Outcome != "INCONCLUSIVE" {
		return false
	}
	if r.Source != "bundled_fixture" && r.Source != "imported_file" {
		return false
	}
	if r.CameraCount != nil && (*r.CameraCount < 0 || *r.CameraCount > 256) {
		return false
	}
	for _, v := range []*float64{r.ExpectedWeightKG, r.MeasuredChangeKG, r.DifferenceKG, r.ToleranceKG} {
		if v != nil && (math.IsNaN(*v) || math.IsInf(*v, 0)) {
			return false
		}
	}
	if r.ExpectedWeightKG != nil && *r.ExpectedWeightKG < 0 || r.ToleranceKG != nil && *r.ToleranceKG < 0 {
		return false
	}
	return r.Outcome == "INCONCLUSIVE" || r.CameraCount != nil && r.ExpectedWeightKG != nil && r.MeasuredChangeKG != nil && r.DifferenceKG != nil && r.ToleranceKG != nil && r.CameraDeclaredVerified != nil && *r.CameraDeclaredVerified
}

// Free-form input text never enters the MCP reason. The browser's reason is
// classified into safe, readable observations; exact wording remains in export.
func replayReason(r ReplayResult) string {
	if r.Outcome == "MATCH" {
		return "Replay weight change is within the declared batch tolerance."
	}
	if r.Outcome == "MISMATCH" {
		return "Replay weight change exceeds the declared batch tolerance."
	}
	lower := strings.ToLower(r.Reason)
	for _, term := range []string{"another batch", "missing", "stale", "unverified", "incomplete", "conflicting", "future", "ordered", "invalid", "range"} {
		if strings.Contains(lower, term) {
			return "Replay is inconclusive: " + term + " input observation. Inspect the desktop result for details."
		}
	}
	return "Replay inputs did not establish a conclusive comparison. Inspect the desktop result."
}

func (s *ReplayState) Store(r ReplayResult, publisher string, sequence uint64) bool {
	if !ValidReplayResult(r) {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.result != nil && (r.RunTime.Before(s.result.RunTime) || publisher == s.publisher && sequence <= s.sequence) {
		return true
	}
	if strings.ContainsAny(r.BatchID, "/\\") || strings.Contains(r.BatchID, ":") {
		r.BatchID = "[path-like batch ID omitted]"
	}
	r.Reason = replayReason(r)
	r.VerificationBasis = "unverified_declaration"
	if r.CameraDeclaredVerified != nil && *r.CameraDeclaredVerified {
		if r.Source == "imported_file" {
			r.VerificationBasis = "file_declaration"
		} else {
			r.VerificationBasis = "fixture_declaration"
		}
	}
	data, _ := json.Marshal(r)
	var detached ReplayResult
	_ = json.Unmarshal(data, &detached)
	s.result = &detached
	s.publisher = publisher
	s.sequence = sequence
	return true
}
func (s *ReplayState) Snapshot() ReplaySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.result == nil {
		return ReplaySnapshot{Version: 1, Available: true, Status: "no_completed_replay", Reason: "No completed replay has been published by this desktop session."}
	}
	data, _ := json.Marshal(s.result)
	var copy ReplayResult
	_ = json.Unmarshal(data, &copy)
	return ReplaySnapshot{Version: 1, Available: true, Status: "completed", Result: &copy}
}
