package ui

import (
	"errors"
	"net/http"
	"strconv"

	"nearmitra-windows-app/protocols/models"
)

const (
	incomingMediaEventCapacity  = 32
	incomingMediaEventBatchSize = 16
	// The existing browser client uses exact JSON integer cursors.
	incomingMediaEventMaxSequence = uint64(1<<53 - 1)
	incomingMediaEventsHeader     = "X-NearMitra-Media-Events"
)

// This journal belongs to one existing local authorization request. Peer claims
// and legacy empty session IDs remain continuity evidence, not authentication.
// All access is under the incomingMediaManager mutex; no second lifecycle owner.
type incomingMediaEvents struct {
	latest uint64
	ice    [incomingMediaEventCapacity]incomingMediaCandidate
}

type incomingMediaCandidate struct {
	candidate, mid string
	line           int
}

type incomingMediaEventBatch struct {
	requestID              string
	oldest, latest, cursor uint64
	resync                 bool
	ice                    []models.WireHeader
}

func (j *incomingMediaEvents) oldest() uint64 {
	if j.latest >= incomingMediaEventCapacity {
		return j.latest - incomingMediaEventCapacity + 1
	}
	return 1
}

func (j *incomingMediaEvents) append(h models.WireHeader) bool {
	if j.latest >= incomingMediaEventMaxSequence {
		return false
	}
	j.latest++
	// Retain only bounded candidate fields. Do not retain discovery/route data,
	// SDP, raw peer payloads or references to mutable transport state.
	j.ice[(j.latest-1)%incomingMediaEventCapacity] = incomingMediaCandidate{
		candidate: h.Candidate, mid: h.SDPMid, line: h.SDPMLineIdx,
	}
	return true
}

func (j *incomingMediaEvents) batch(requestID string, after uint64) *incomingMediaEventBatch {
	b := &incomingMediaEventBatch{requestID: requestID, oldest: j.oldest(), latest: j.latest, cursor: after}
	if after > j.latest || after < b.oldest-1 {
		b.resync = true
		return b
	}
	end := j.latest
	if end-after > incomingMediaEventBatchSize {
		end = after + incomingMediaEventBatchSize
	}
	for seq := after + 1; seq <= end; seq++ {
		ice := j.ice[(seq-1)%incomingMediaEventCapacity]
		b.ice = append(b.ice, models.WireHeader{Type: "stream_ice", Candidate: ice.candidate, SDPMid: ice.mid, SDPMLineIdx: ice.line})
	}
	b.cursor = end
	return b
}

func (m *incomingMediaManager) readEventsLocked(a incomingMediaAction, r *incomingMediaRequest) (incomingMediaReply, error) {
	// action() already checked exact live UI, request, binding and permissions.
	// Reads never renew either lease, consume approval or drain this journal.
	out := m.replyLocked()
	if r.events == nil || m.eventVersion != 1 {
		return out, errors.New("Incoming media events were not negotiated by this approval interface")
	}
	if r.State != "starting" && r.State != "active" {
		return out, errors.New("Consume the exact approved request before reading media events")
	}
	if a.After == nil || *a.After > incomingMediaEventMaxSequence {
		return out, errors.New("An exact non-negative incoming media event cursor is required")
	}
	out.events = r.events.batch(r.ID, *a.After)
	if out.events.resync {
		// One invalid/stale reader must not drain data or cancel other readers.
		// The owning browser closes its capture and requests new approval.
		return out, errors.New("Incoming media event resync required; stop and approve a new request")
	}
	out.ICE = out.events.ice
	return out, nil
}

func incomingMediaEventHeaders(w http.ResponseWriter, result incomingMediaReply) {
	if result.eventVersion != 1 {
		return
	}
	w.Header().Set(incomingMediaEventsHeader, "1")
	b := result.events
	if b == nil {
		return
	}
	w.Header().Set("X-NearMitra-Media-Request", b.requestID)
	w.Header().Set("X-NearMitra-Media-Oldest", strconv.FormatUint(b.oldest, 10))
	w.Header().Set("X-NearMitra-Media-Latest", strconv.FormatUint(b.latest, 10))
	w.Header().Set("X-NearMitra-Media-Cursor", strconv.FormatUint(b.cursor, 10))
	if b.resync {
		w.Header().Set("X-NearMitra-Media-Resync", "required")
	}
}
