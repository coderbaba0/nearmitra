package ui

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/resource"
)

const (
	streamSignalRecordLimit   = 128
	streamSignalByteLimit     = 2 << 20
	streamSignalEventLimit    = 1 << 20
	streamSignalBatchLimit    = 16
	streamSignalReaderLimit   = 64
	streamSignalClaimLimit    = 256
	streamSignalFlowLimit     = 256
	streamSignalDispatchLimit = 64
	streamSignalMaxSequence   = uint64(1<<53 - 1)
	streamSignalReaderIdle    = 8 * time.Hour
	streamSignalHeader        = "X-NearMitra-Signal-"
	streamSignalLegacy        = "legacy-delivery"
)

// The journal owns LOCAL UI delivery, not remote identity, media approval or
// native resources. In particular a route or legacy wire ID is only continuity.
type streamSignalJournal struct {
	mu           sync.Mutex
	now          func() time.Time
	token        func() string
	records      []streamSignalRecord
	bytes        int
	latest       uint64
	gap          uint64
	exhausted    bool
	legacyAfter  uint64
	epoch        uint64
	readers      map[string]*streamSignalReader
	claims       map[string]*streamSignalClaim
	dispatches   int
	callControls int
}

type streamSignalRecord struct {
	seq        uint64
	data       json.RawMessage
	key, kind  string
	wireless   bool
	invitation bool
}

type streamSignalReader struct {
	principal resource.PrincipalRef
	ui, token string
	epoch     uint64
	last      time.Time
	start     uint64
	usedFlows map[string]struct{}
}

type streamSignalClaim struct {
	owner, flow   string
	start         uint64
	wireless      bool
	last          time.Time
	retiredAt     time.Time
	inFlight      int
	retirePending bool
}

type streamSignalReply struct {
	status                 int
	reason                 string
	modern, resync, attach bool
	ui, token              string
	epoch                  uint64
	oldest, latest, cursor uint64
	signals                []json.RawMessage
}

func newStreamSignalJournal() *streamSignalJournal {
	return &streamSignalJournal{now: time.Now, token: randomLocalToken,
		readers: make(map[string]*streamSignalReader), claims: make(map[string]*streamSignalClaim)}
}

func (hs *HTTPServer) streamSignalsJournal() *streamSignalJournal {
	hs.signalMu.Lock()
	defer hs.signalMu.Unlock()
	if hs.signalJournal == nil {
		hs.signalJournal = newStreamSignalJournal()
	}
	return hs.signalJournal
}

func validSignalToken(value string) bool { _, ok := localTokenKey(value); return ok }

func signalDecimal(value string) (uint64, bool) {
	n, err := strconv.ParseUint(value, 10, 64)
	return n, err == nil && n <= streamSignalMaxSequence && strconv.FormatUint(n, 10) == value
}

func signalField(r *http.Request, name string) (string, bool) {
	values := r.Header.Values(streamSignalHeader + name)
	if len(values) == 0 {
		return "", true
	}
	return values[0], len(values) == 1
}

func signalVersion(r *http.Request) (modern, valid bool) {
	values := r.Header.Values(streamSignalHeader + "Events")
	if len(values) == 0 {
		for name := range r.Header {
			if strings.HasPrefix(strings.ToLower(name), strings.ToLower(streamSignalHeader)) {
				return false, false
			}
		}
		return false, true
	}
	return true, len(values) == 1 && values[0] == "1"
}

func streamSignalFlow(peer string, h models.WireHeader) (key string, wireless, invitation bool) {
	ip := net.ParseIP(peer)
	if ip == nil {
		return "", false, false
	}
	peer = ip.String()
	switch {
	case strings.HasPrefix(h.Type, "wireless_audio_"):
		id := h.SessionID
		if !strings.HasPrefix(id, "wa-") || len(id) < 11 || len(id) > 83 {
			return "", true, false
		}
		for _, c := range id[3:] {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return "", true, false
			}
		}
		return "wireless/" + peer + "/" + id, true, h.Type == "wireless_audio_request" || h.Type == "wireless_audio_offer"
	case strings.HasPrefix(h.Type, "call_") || strings.HasPrefix(h.Type, "webrtc_"):
		return "call/" + peer, false, h.Type == "call_invite"
	case strings.HasPrefix(h.Type, "stream_") || h.Type == "cctv_ctrl":
		return "stream/" + peer, false, h.Type == "stream_offer"
	}
	return "", false, false
}

func (j *streamSignalJournal) oldestLocked() uint64 {
	if len(j.records) != 0 {
		return j.records[0].seq
	}
	return j.latest + 1
}

// Encoding occurs before taking the state mutex. Only detached JSON is retained;
// a provider's arbitrary MarshalJSON callback never executes under this mutex.
func (hs *HTTPServer) appendStreamSignalEvent(event StreamSignalEvent) {
	hs.streamSignalsJournal().append(event)
}

func (j *streamSignalJournal) append(event StreamSignalEvent) {
	data, err := json.Marshal(event)
	key, wireless, invitation := streamSignalFlow(event.PeerIP, event.Header)
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.latest == streamSignalMaxSequence {
		j.exhausted = true
		return
	}
	j.latest++
	if err != nil || len(data) > streamSignalEventLimit {
		j.gap = j.latest
		return
	}
	j.records = append(j.records, streamSignalRecord{seq: j.latest, data: data, key: key,
		kind: event.Header.Type, wireless: wireless, invitation: invitation})
	j.bytes += len(data)
	for len(j.records) > streamSignalRecordLimit || j.bytes > streamSignalByteLimit {
		j.bytes -= len(j.records[0].data)
		j.records[0] = streamSignalRecord{}
		j.records = j.records[1:]
	}
	j.reclaimClaimsLocked()
}

func (j *streamSignalJournal) retireLocked(token string) {
	for _, claim := range j.claims {
		if claim.owner == token {
			j.retireClaimLocked(claim)
		}
	}
}

func (j *streamSignalJournal) retireClaimLocked(claim *streamSignalClaim) {
	claim.retirePending = true
	if claim.inFlight == 0 {
		claim.owner, claim.start, claim.retiredAt = "", j.latest+1, j.now()
	}
}

func (j *streamSignalJournal) purgeLocked() {
	now := j.now()
	for token, reader := range j.readers {
		if !now.Before(reader.last.Add(streamSignalReaderIdle)) {
			j.retireLocked(token)
			delete(j.readers, token)
		}
	}
	for _, claim := range j.claims {
		if claim.owner == streamSignalLegacy && !now.Before(claim.last.Add(streamSignalReaderIdle)) {
			j.retireClaimLocked(claim)
		}
	}
	j.reclaimClaimsLocked()
}

func (j *streamSignalJournal) reclaimClaimsLocked() {
	now := j.now()
	for key, claim := range j.claims {
		if claim.inFlight == 0 && claim.owner == "" && !now.Before(claim.retiredAt.Add(streamSignalReaderIdle)) {
			delete(j.claims, key)
		}
	}
}

func (j *streamSignalJournal) baseLocked(reader *streamSignalReader) streamSignalReply {
	out := streamSignalReply{status: http.StatusOK, modern: true, oldest: j.oldestLocked(), latest: j.latest}
	if reader != nil {
		out.ui, out.epoch = reader.ui, reader.epoch
		out.cursor = j.latest
	}
	return out
}

func signalFailure(status int, reason string) streamSignalReply {
	return streamSignalReply{status: status, modern: true, resync: true, reason: reason}
}

func (j *streamSignalJournal) readerLocked(r *http.Request) (*streamSignalReader, streamSignalReply) {
	principal, authorized := localOperationPrincipal(r)
	ui, uiOK := signalField(r, "UI")
	token, tokenOK := signalField(r, "Token")
	epochText, epochOK := signalField(r, "Epoch")
	epoch, epochValid := signalDecimal(epochText)
	if !authorized || !uiOK || !tokenOK || !epochOK || !epochValid || !validSignalToken(ui) || !validSignalToken(token) {
		return nil, signalFailure(http.StatusConflict, "invalid_scope")
	}
	reader := j.readers[token]
	if reader == nil || reader.principal != principal || reader.ui != ui || reader.epoch != epoch {
		return nil, signalFailure(http.StatusConflict, "invalid_scope")
	}
	return reader, streamSignalReply{}
}

func (j *streamSignalJournal) attachLocked(r *http.Request) streamSignalReply {
	principal, authorized := localOperationPrincipal(r)
	ui, uiOK := signalField(r, "UI")
	token, tokenOK := signalField(r, "Token")
	after, afterOK := signalField(r, "After")
	epoch, epochOK := signalField(r, "Epoch")
	if !authorized || !uiOK || !tokenOK || !afterOK || !epochOK || token != "" || after != "" || epoch != "" || !validSignalToken(ui) {
		return signalFailure(http.StatusBadRequest, "invalid_attach")
	}
	for _, reader := range j.readers {
		if reader.principal == principal && reader.ui == ui {
			reader.last = j.now()
			out := j.baseLocked(reader)
			out.attach, out.token, out.cursor = true, reader.token, reader.start
			return out
		}
	}
	if len(j.readers) >= streamSignalReaderLimit || j.epoch == streamSignalMaxSequence {
		return signalFailure(http.StatusConflict, "delivery_capacity")
	}
	var issued string
	for attempt := 0; attempt < 3; attempt++ {
		candidate := j.token()
		if validSignalToken(candidate) && j.readers[candidate] == nil {
			issued = candidate
			break
		}
	}
	if issued == "" {
		return signalFailure(http.StatusConflict, "delivery_unavailable")
	}
	j.epoch++
	start := j.legacyAfter
	if oldest := j.oldestLocked(); start < oldest-1 {
		start = oldest - 1
	}
	if start < j.gap {
		start = j.gap
	}
	reader := &streamSignalReader{principal: principal, ui: ui, token: issued, epoch: j.epoch,
		last: j.now(), start: start, usedFlows: make(map[string]struct{})}
	j.readers[issued] = reader
	out := j.baseLocked(reader)
	out.attach, out.token, out.cursor = true, issued, start
	return out
}

func (j *streamSignalJournal) claimRecordLocked(record streamSignalRecord, reader *streamSignalReader) (deliver, capacity bool) {
	if record.key == "" {
		return !record.wireless, false
	}
	claim := j.claims[record.key]
	if claim != nil && record.seq < claim.start {
		return false, false
	}
	if claim != nil && claim.owner != "" {
		return claim.owner == reader.token, false
	}
	// Unowned early Wireless ICE is passive bounded browser staging only. It
	// cannot create a session, send a signal, approve a resource or start capture.
	// Dropping it while advancing a cursor would lose ICE preceding an offer.
	if record.wireless && record.kind == "wireless_audio_ice" && claim == nil {
		return true, false
	}
	if !record.invitation || record.wireless && claim != nil {
		return false, false
	}
	if claim == nil && len(j.claims) >= streamSignalClaimLimit {
		return false, true
	}
	j.claims[record.key] = &streamSignalClaim{owner: reader.token, start: record.seq, wireless: record.wireless, last: j.now()}
	return true, false
}

func (j *streamSignalJournal) readLocked(r *http.Request, reader *streamSignalReader) streamSignalReply {
	out := j.baseLocked(reader)
	afterText, fieldOK := signalField(r, "After")
	after, valid := signalDecimal(afterText)
	if !fieldOK || !valid || after < reader.start {
		out.status, out.resync, out.reason = http.StatusConflict, true, "invalid_cursor"
		return out
	}
	out.cursor = after
	if j.exhausted || after > j.latest || after < out.oldest-1 || after < j.gap {
		out.status, out.resync, out.reason = http.StatusConflict, true, "cursor_resync"
		return out
	}
	end := j.latest
	if end-after > streamSignalBatchLimit {
		end = after + streamSignalBatchLimit
	}
	for _, record := range j.records {
		if record.seq <= after || record.seq > end {
			continue
		}
		deliver, capacity := j.claimRecordLocked(record, reader)
		if capacity {
			out.status, out.resync, out.reason, out.signals = http.StatusConflict, true, "claim_capacity", nil
			return out
		}
		if deliver {
			// Add a sequence only to the modern envelope. The encoded legacy
			// event and every existing header field remain unchanged.
			data := []byte(`{"seq":` + strconv.FormatUint(record.seq, 10) + `,`)
			out.signals = append(out.signals, append(data, record.data[1:]...))
		}
	}
	out.cursor = end
	reader.last = j.now() // Delivery retention only; never a media/grant lease.
	return out
}

func (j *streamSignalJournal) flowActionLocked(r *http.Request, reader *streamSignalReader, action string) streamSignalReply {
	out := j.baseLocked(reader)
	peer, peerOK := signalField(r, "Peer")
	kind, kindOK := signalField(r, "Type")
	wire, wireOK := signalField(r, "Session")
	flow, flowOK := signalField(r, "Flow")
	key, wireless, _ := streamSignalFlow(peer, models.WireHeader{Type: kind, SessionID: wire})
	if !peerOK || !kindOK || !wireOK || !flowOK || key == "" || !wireless && !validSignalToken(flow) {
		out.status, out.resync, out.reason = http.StatusConflict, true, "invalid_flow"
		return out
	}
	claim := j.claims[key]
	if claim != nil && claim.owner != "" && claim.owner != reader.token {
		out.status, out.resync, out.reason = http.StatusConflict, true, "flow_conflict"
		return out
	}
	if action == "release" {
		if claim != nil && claim.owner == reader.token {
			if !wireless && claim.flow != flow {
				out.status, out.resync, out.reason = http.StatusConflict, true, "stale_flow"
				return out
			}
			j.retireClaimLocked(claim)
		}
	} else {
		if wireless || kind != "call_invite" && kind != "stream_offer" {
			out.status, out.resync, out.reason = http.StatusConflict, true, "invalid_begin"
			return out
		}
		if kind == "call_invite" && j.callControls != 0 {
			out.status, out.resync, out.reason = http.StatusConflict, true, "call_control_busy"
			return out
		}
		if claim != nil && claim.owner == reader.token && claim.flow == flow {
			if claim.retirePending {
				out.status, out.resync, out.reason = http.StatusConflict, true, "dispatch_busy"
				return out
			}
			reader.last = j.now()
			return out // Exact replay is idempotent; never move its barrier.
		}
		if claim != nil && claim.inFlight > 0 {
			out.status, out.resync, out.reason = http.StatusConflict, true, "dispatch_busy"
			return out
		}
		if _, used := reader.usedFlows[flow]; used || len(reader.usedFlows) >= streamSignalFlowLimit || claim == nil && len(j.claims) >= streamSignalClaimLimit {
			out.status, out.resync, out.reason = http.StatusConflict, true, "flow_replay_or_capacity"
			return out
		}
		reader.usedFlows[flow] = struct{}{}
		j.claims[key] = &streamSignalClaim{owner: reader.token, flow: flow, start: j.latest + 1, last: j.now()}
	}
	reader.last = j.now()
	return out
}

func (j *streamSignalJournal) legacyRecordLocked(record streamSignalRecord) bool {
	if record.key == "" {
		return !record.wireless
	}
	claim := j.claims[record.key]
	if claim != nil {
		if record.seq < claim.start || claim.owner != "" && claim.owner != streamSignalLegacy {
			return false
		}
		if claim.owner == "" {
			if record.wireless || !record.invitation {
				return false
			}
			claim.owner, claim.start, claim.last = streamSignalLegacy, record.seq, j.now()
		}
	} else if record.invitation {
		if len(j.claims) >= streamSignalClaimLimit {
			return false
		}
		claim = &streamSignalClaim{owner: streamSignalLegacy, start: record.seq, wireless: record.wireless, last: j.now()}
		j.claims[record.key] = claim
	}
	if claim != nil {
		claim.last = j.now()
		if terminalStreamSignal(record.kind) {
			j.retireClaimLocked(claim)
		}
	}
	return true
}

func (j *streamSignalJournal) poll(r *http.Request) streamSignalReply {
	modern, valid := signalVersion(r)
	if !valid {
		return signalFailure(http.StatusBadRequest, "unsupported_version")
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.purgeLocked()
	if modern && r.Context().Err() != nil {
		return signalFailure(http.StatusConflict, "request_cancelled")
	}
	if !modern {
		out := streamSignalReply{status: http.StatusOK}
		for _, record := range j.records {
			if record.seq > j.legacyAfter && j.legacyRecordLocked(record) {
				out.signals = append(out.signals, record.data)
			}
		}
		j.legacyAfter = j.latest
		return out
	}
	action, actionOK := signalField(r, "Action")
	token, tokenOK := signalField(r, "Token")
	if !actionOK || !tokenOK {
		return signalFailure(http.StatusBadRequest, "invalid_action")
	}
	if (action == "" || action == "attach") && token == "" {
		return j.attachLocked(r)
	}
	reader, failure := j.readerLocked(r)
	if reader == nil {
		return failure
	}
	switch action {
	case "", "read":
		return j.readLocked(r, reader)
	case "begin", "release":
		return j.flowActionLocked(r, reader, action)
	case "detach":
		out := j.baseLocked(reader)
		j.retireLocked(reader.token)
		delete(j.readers, reader.token)
		return out
	default:
		return signalFailure(http.StatusBadRequest, "invalid_action")
	}
}

func writeStreamSignalReply(w http.ResponseWriter, out streamSignalReply) {
	if out.modern {
		w.Header().Set(streamSignalHeader+"Events", "1")
		if out.ui != "" {
			w.Header().Set(streamSignalHeader+"UI", out.ui)
			w.Header().Set(streamSignalHeader+"Epoch", strconv.FormatUint(out.epoch, 10))
			w.Header().Set(streamSignalHeader+"Oldest", strconv.FormatUint(out.oldest, 10))
			w.Header().Set(streamSignalHeader+"Latest", strconv.FormatUint(out.latest, 10))
			w.Header().Set(streamSignalHeader+"Cursor", strconv.FormatUint(out.cursor, 10))
		}
		if out.attach {
			w.Header().Set(streamSignalHeader+"Token", out.token)
		}
		if out.resync {
			w.Header().Set(streamSignalHeader+"Resync", "required")
			w.Header().Set(streamSignalHeader+"Reason", out.reason)
		}
	}
	if out.signals == nil {
		out.signals = make([]json.RawMessage, 0)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(out.status)
	_ = json.NewEncoder(w).Encode(map[string]any{"signals": out.signals})
}

func (hs *HTTPServer) handleStreamSignalJournalPoll(w http.ResponseWriter, r *http.Request) {
	writeStreamSignalReply(w, hs.streamSignalsJournal().poll(r))
}

func terminalStreamSignal(kind string) bool {
	switch kind {
	case "wireless_audio_stop", "wireless_audio_reject", "call_ended", "call_declined", "stream_stopped", "stream_ended", "stream_reset", "stream_rejected":
		return true
	}
	return false
}

func streamSignalCallControl(kind string) bool {
	return kind == "call_invite" || kind == "call_accepted" || kind == "call_declined" || kind == "call_ended"
}

func (j *streamSignalJournal) holdDispatchLocked(key string, claim *streamSignalClaim, terminal, callControl bool) func() {
	j.dispatches++
	claim.inFlight++
	if callControl {
		j.callControls++
	}
	if terminal {
		claim.retirePending = true
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			j.mu.Lock()
			defer j.mu.Unlock()
			j.dispatches--
			claim.inFlight--
			if callControl {
				j.callControls--
			}
			if j.claims[key] == claim && claim.retirePending && claim.inFlight == 0 {
				j.retireClaimLocked(claim)
			}
		})
	}
}

// Called before the existing sender, never while holding a provider/state lock.
// Defer finish until ALL provider/state work returns. HTTP cancellation or local
// UI retirement cannot establish that the old operation actually stopped.
func (hs *HTTPServer) beginStreamSignalDispatch(w http.ResponseWriter, r *http.Request, peer, kind, wire string) (func(), bool) {
	modern, valid := signalVersion(r)
	if !valid {
		writeStreamSignalReply(w, signalFailure(http.StatusBadRequest, "unsupported_version"))
		return nil, false
	}
	j := hs.streamSignalsJournal()
	j.mu.Lock()
	j.purgeLocked()
	var finish func()
	if !modern {
		key, wireless, _ := streamSignalFlow(peer, models.WireHeader{Type: kind, SessionID: wire})
		claim := j.claims[key]
		reason := ""
		switch {
		case r.Context().Err() != nil:
			reason = "request_cancelled"
		case streamSignalCallControl(kind) && j.callControls != 0:
			reason = "call_control_busy"
		case j.dispatches >= streamSignalDispatchLimit:
			reason = "dispatch_capacity"
		case claim != nil && (claim.retirePending && claim.inFlight > 0 || claim.inFlight > 0 && claim.owner == ""):
			reason = "dispatch_busy"
		case claim != nil && claim.owner != "" && claim.owner != streamSignalLegacy:
			reason = "flow_conflict"
		case wireless && claim != nil && claim.owner == "" && !terminalStreamSignal(kind):
			reason = "retired_flow"
		case key != "" && claim == nil && len(j.claims) >= streamSignalClaimLimit:
			reason = "claim_capacity"
		default:
			if key != "" {
				if claim == nil {
					claim = &streamSignalClaim{wireless: wireless}
					j.claims[key] = claim
				}
				if claim.owner == "" {
					claim.start = j.latest + 1
				}
				claim.owner, claim.last, claim.retirePending = streamSignalLegacy, j.now(), false
				if claim.start == 0 || claim.start > j.latest+1 {
					claim.start = j.latest + 1
				}
				finish = j.holdDispatchLocked(key, claim, terminalStreamSignal(kind), streamSignalCallControl(kind))
			} else {
				// Preserve legacy/future wire payloads without giving them a
				// resource claim. Their actual sender still consumes bounded
				// dispatch capacity until completion, including unknown types.
				finish = j.holdDispatchLocked("", &streamSignalClaim{}, false, streamSignalCallControl(kind))
			}
		}
		j.mu.Unlock()
		if reason != "" {
			writeStreamSignalReply(w, signalFailure(http.StatusConflict, reason))
			return nil, false
		}
		if finish == nil {
			finish = func() {}
		}
		return finish, true
	}
	reader, out := j.readerLocked(r)
	if reader != nil {
		out = j.baseLocked(reader)
		key, wireless, _ := streamSignalFlow(peer, models.WireHeader{Type: kind, SessionID: wire})
		flow, flowOK := signalField(r, "Flow")
		claim := j.claims[key]
		switch {
		case r.Context().Err() != nil:
			out.status, out.resync, out.reason = http.StatusConflict, true, "request_cancelled"
		case streamSignalCallControl(kind) && j.callControls != 0:
			out.status, out.resync, out.reason = http.StatusConflict, true, "call_control_busy"
		case j.dispatches >= streamSignalDispatchLimit:
			out.status, out.resync, out.reason = http.StatusConflict, true, "dispatch_capacity"
		case claim != nil && claim.retirePending && claim.inFlight > 0:
			out.status, out.resync, out.reason = http.StatusConflict, true, "dispatch_busy"
		case key == "" || !flowOK || !wireless && !validSignalToken(flow):
			out.status, out.resync, out.reason = http.StatusConflict, true, "invalid_flow"
		case claim != nil && claim.owner != "" && claim.owner != reader.token:
			out.status, out.resync, out.reason = http.StatusConflict, true, "flow_conflict"
		case !wireless && (claim == nil || claim.owner != reader.token || claim.flow != flow):
			out.status, out.resync, out.reason = http.StatusConflict, true, "stale_flow"
		case wireless && claim != nil && claim.owner == "":
			out.status, out.resync, out.reason = http.StatusConflict, true, "retired_flow"
		case claim == nil && len(j.claims) >= streamSignalClaimLimit:
			out.status, out.resync, out.reason = http.StatusConflict, true, "claim_capacity"
		default:
			if claim == nil {
				claim = &streamSignalClaim{owner: reader.token, start: j.latest + 1, wireless: wireless, last: j.now()}
				j.claims[key] = claim
			}
			finish = j.holdDispatchLocked(key, claim, terminalStreamSignal(kind), streamSignalCallControl(kind))
			reader.last = j.now()
		}
	}
	j.mu.Unlock()
	if out.status != http.StatusOK {
		writeStreamSignalReply(w, out)
		return nil, false
	}
	if finish == nil {
		finish = func() {}
	}
	return finish, true
}
