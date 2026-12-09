// Package audioipc exposes only the desktop-owned audio activity observation.
package audioipc

import (
	"sync"
	"time"

	"nearmitra-windows-app/internal/resource"
)

type Signal = resource.AudioSignal

const (
	Unknown Signal = resource.AudioUnknown
	Quiet   Signal = resource.AudioQuiet
	Active  Signal = resource.AudioActive
)

type Session = resource.AudioSession

type Snapshot = resource.AudioSnapshot

// State is owned by the desktop. A monotonic token protects a newer session
// from delayed transitions/cleanup associated with an earlier capture.
type State struct {
	mu      sync.RWMutex
	token   uint64
	session *Session
}

func (s *State) Start(endpoint string, started time.Time) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session != nil {
		return 0
	}
	s.token++
	s.session = &Session{EndpointID: endpoint, StartedAt: started, Activity: Unknown}
	return s.token
}

func (s *State) Transition(token uint64, signal Signal, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.session == nil || token == 0 || token != s.token || (signal != Quiet && signal != Active) {
		return
	}
	s.session.Activity = signal
	s.session.LatestTransitionAt = &at
}

func (s *State) End(token uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token != 0 && token == s.token {
		s.session = nil
	}
}

func (s *State) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := Snapshot{Version: 1, Available: true, Active: s.session != nil, ObservedAt: time.Now()}
	if s.session != nil {
		copy := *s.session
		if copy.LatestTransitionAt != nil {
			at := *copy.LatestTransitionAt
			copy.LatestTransitionAt = &at
		}
		result.Session = &copy
	}
	return result
}

func unavailable(reason string) Snapshot {
	return Snapshot{Version: 1, ObservedAt: time.Now(), Reason: reason}
}
