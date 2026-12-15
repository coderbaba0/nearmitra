package ui

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/protocols/models"
)

const incomingMediaLease = 6 * time.Second
const incomingMediaResource = "windows.media.capture"

// Peer claims and discovery generation are continuity checks, NOT authentication.
type incomingMediaBinding struct {
	PeerIP           string `json:"peer_ip"`
	ClaimedID        string `json:"claimed_id"`
	InternetID       string `json:"internet_id,omitempty"`
	DiscoverySession uint64 `json:"discovery_session"`
	ResourceID       string `json:"resource_id"`
	Camera           bool   `json:"camera"`
	Microphone       bool   `json:"microphone"`
	OfferHash        string `json:"offer_hash"`
}
type incomingMediaRequest struct {
	ID            string               `json:"id"`
	PeerName      string               `json:"peer_name"`
	IdentityTrust string               `json:"identity_trust"`
	Binding       incomingMediaBinding `json:"binding"`
	State         string               `json:"state"`
	Reason        string               `json:"reason"`
	ExpiresAt     time.Time            `json:"expires_at"`
	header        models.WireHeader
	approval      string
	answerSent    bool
	iceCount      int
	earlyICE      []models.WireHeader
	events        *incomingMediaEvents
	ctx           context.Context
	cancel        context.CancelFunc
	noticeCtx     context.Context
	noticeCancel  context.CancelFunc
	owner         *localBackgroundRuntime
}
type incomingMediaAction struct {
	Action        string               `json:"action"`
	UIID          string               `json:"ui_id"`
	RequestID     string               `json:"request_id"`
	Binding       incomingMediaBinding `json:"binding"`
	Allow         *bool                `json:"allow,omitempty"`
	ApprovalToken string               `json:"approval_token,omitempty"`
	Reason        string               `json:"reason,omitempty"`
	Signal        map[string]any       `json:"signal,omitempty"`
	After         *uint64              `json:"after,omitempty"`
	eventVersion  int
}
type incomingMediaReply struct {
	Revision      uint64                `json:"revision"`
	UIID          string                `json:"ui_id,omitempty"`
	LeaseMS       int                   `json:"lease_ms"`
	Request       *incomingMediaRequest `json:"request"`
	ApprovalToken string                `json:"approval_token,omitempty"`
	Offer         *models.WireHeader    `json:"offer,omitempty"`
	ICE           []models.WireHeader   `json:"ice,omitempty"`
	send          *incomingMediaDispatch
	eventVersion  int
	events        *incomingMediaEventBatch
}
type incomingMediaDispatch struct {
	ctx    context.Context
	ip     string
	header map[string]any
}

// A single incoming host session. Bounded replay tombstones; no durable grants,
// capture handles, generic kernel, or background listener belongs here.
type incomingMediaManager struct {
	mu            sync.Mutex
	lifeMu        sync.Mutex
	owner         *localBackgroundRuntime
	managed       bool
	legacyTimers  sync.WaitGroup
	legacyActive  int
	ownedTimer    *incomingMediaOwnedTimer
	timerFactory  func(time.Duration) incomingMediaTimer
	notifyContext func(context.Context, incomingMediaBinding, string, string)
	now           func() time.Time
	policy        func() models.StreamingSecurityConfig
	peerCurrent   func(incomingMediaBinding) bool
	notify        func(incomingMediaBinding, string, string)
	uiID          string
	uiUntil       time.Time
	request       *incomingMediaRequest
	seen          map[string]time.Time
	notice        *incomingMediaRequest
	revision      uint64
	eventVersion  int
}

func newIncomingMediaManager() *incomingMediaManager {
	return &incomingMediaManager{now: time.Now, seen: map[string]time.Time{}}
}
func incomingMediaID() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}
func (m *incomingMediaManager) unlock() {
	n := m.notice
	m.notice = nil
	var lease *localBackgroundLease
	if n != nil && m.managed {
		if n.owner != m.owner || m.request == nil || n.ID != m.request.ID {
			n = nil
		} else {
			var err error
			lease, err = m.owner.acquire(localMediaNoticeTask)
			if err != nil {
				n = nil
			}
		}
	}
	m.mu.Unlock()
	if lease != nil {
		defer lease.release()
		defer func() {
			if p := recover(); p != nil {
				lease.fault()
				panic(p)
			}
		}()
	}
	// Ordinary close already cancelled request.ctx. The separate notice context
	// remains live for this exact request until replacement or root shutdown.
	if n != nil && (n.noticeCtx == nil || n.noticeCtx.Err() == nil) {
		kind := "stream_stopped"
		if n.approval == "pending" {
			kind = "stream_rejected"
		}
		if m.notifyContext != nil && n.noticeCtx != nil {
			m.notifyContext(n.noticeCtx, n.Binding, kind, n.Reason)
		} else if m.notify != nil {
			m.notify(n.Binding, kind, n.Reason)
		}
	}
}
func (m *incomingMediaManager) closeLocked(reason string, notify bool) {
	r := m.request
	if r == nil || r.State == "closed" {
		return
	}
	old := r.State
	r.State, r.Reason, r.approval = "closed", reason, ""
	if r.cancel != nil {
		r.cancel()
	}
	r.earlyICE = nil
	r.events = nil
	r.header = models.WireHeader{}
	m.retireOwnedTimerLocked()
	if notify {
		n := *r
		if old == "pending" || old == "approved" {
			n.approval = "pending"
		}
		m.notice = &n
	}
}
func (m *incomingMediaManager) allowedLocked(b incomingMediaBinding) bool {
	if m.policy == nil || m.peerCurrent == nil || !m.peerCurrent(b) {
		return false
	}
	p := m.policy()
	return (!b.Camera || p.AllowCamera) && (!b.Microphone || p.AllowAudio)
}
func (m *incomingMediaManager) checkLocked() {
	if !m.aliveLocked() {
		m.closeLocked("Local runtime stopped.", false)
		return
	}
	r := m.request
	if r == nil || r.State == "closed" {
		return
	}
	now := m.now()
	if !now.Before(m.uiUntil) || m.uiID == "" {
		m.closeLocked("Approval interface unavailable or its lease expired.", true)
	} else if !now.Before(r.ExpiresAt) {
		m.closeLocked("Incoming media request or startup approval expired.", true)
	} else if !m.allowedLocked(r.Binding) {
		m.closeLocked("Peer continuity changed, disconnected, or media permission was revoked.", true)
	}
}
func (m *incomingMediaManager) armLocked() {
	r := m.request
	if r == nil || r.State == "closed" {
		return
	}
	until := m.uiUntil
	if r.ExpiresAt.Before(until) {
		until = r.ExpiresAt
	}
	delay := until.Sub(m.now())
	if delay < 0 {
		delay = 0
	}
	m.armOwnedTimerLocked(delay)
}
func (m *incomingMediaManager) replyLocked() incomingMediaReply {
	m.revision++
	// A decision/consume/signal reply does not renew the UI or request lease.
	// Report its actual remaining bound so a browser cannot extend authority by
	// receiving a later, non-renewing response. Round down milliseconds.
	remaining := m.uiUntil.Sub(m.now())
	if r := m.request; r != nil && r.State != "closed" {
		if requestRemaining := r.ExpiresAt.Sub(m.now()); requestRemaining < remaining {
			remaining = requestRemaining
		}
	}
	if remaining < 0 {
		remaining = 0
	} else if remaining > incomingMediaLease {
		remaining = incomingMediaLease
	}
	out := incomingMediaReply{Revision: m.revision, LeaseMS: int(remaining / time.Millisecond), eventVersion: m.eventVersion}
	if m.request != nil {
		r := *m.request
		r.header = models.WireHeader{}
		r.approval = ""
		r.earlyICE = nil
		r.events = nil
		r.ctx = nil
		r.cancel = nil
		out.Request = &r
	}
	return out
}

// SDP describes the remote receiver's requested local sources, never trust.
// Disabled/sendonly sections cannot authorize local capture. Unknown media fails
// closed instead of silently acquiring camera+microphone.
func incomingSDPScope(sdp string, sending bool) (camera, microphone bool, err error) {
	if len(sdp) == 0 || len(sdp) > 64*1024 || !strings.HasPrefix(sdp, "v=0") {
		return false, false, errors.New("Invalid or oversized media SDP")
	}
	type section struct {
		kind, direction string
		enabled         bool
		directionSet    bool
	}
	var sections []section
	defaultDirection := "sendrecv"
	defaultSet := false
	for _, raw := range strings.Split(sdp, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "m=") {
			f := strings.Fields(strings.TrimPrefix(line, "m="))
			if len(f) < 3 || (f[0] != "audio" && f[0] != "video") {
				return false, false, errors.New("Unsupported media section")
			}
			port, e := strconv.Atoi(f[1])
			if e != nil || port < 0 || port > 65535 {
				return false, false, errors.New("Invalid media port")
			}
			sections = append(sections, section{kind: f[0], direction: defaultDirection, enabled: port != 0})
		} else if line == "a=recvonly" || line == "a=sendonly" || line == "a=sendrecv" || line == "a=inactive" {
			d := strings.TrimPrefix(line, "a=")
			if len(sections) == 0 {
				if defaultSet {
					return false, false, errors.New("Ambiguous session media direction")
				}
				defaultSet = true
				defaultDirection = d
			} else {
				if sections[len(sections)-1].directionSet {
					return false, false, errors.New("Ambiguous media direction")
				}
				sections[len(sections)-1].directionSet = true
				sections[len(sections)-1].direction = d
			}
		}
	}
	for _, s := range sections {
		qualifies := s.direction == "sendrecv" || (!sending && s.direction == "recvonly") || (sending && s.direction == "sendonly")
		if !s.enabled || !qualifies {
			continue
		}
		if s.kind == "video" {
			camera = true
		} else {
			microphone = true
		}
	}
	if len(sections) == 0 {
		err = errors.New("Media SDP has no supported sections")
	}
	return
}

func (m *incomingMediaManager) offer(b incomingMediaBinding, h models.WireHeader) error {
	if !m.lock() {
		return errLocalBackgroundStopped
	}
	defer m.unlock()
	m.checkLocked()
	if len(b.ClaimedID) > 256 || len(b.InternetID) > 256 || len(h.SessionID) > 128 || len(h.Sender) > 512 || len(h.Name) > 512 {
		return errors.New("Oversized incoming peer/request metadata")
	}
	if m.uiID == "" || !m.now().Before(m.uiUntil) {
		return errors.New("Approval interface unavailable; no media authorized")
	}
	if h.SDPType != "" && h.SDPType != "offer" {
		return errors.New("Expected a media offer")
	}
	if h.StreamType != "" && h.StreamType != "camera" && h.StreamType != "audio" {
		return errors.New("Only incoming camera/microphone requests are supported")
	}
	camera, mic, err := incomingSDPScope(h.SDP, false)
	if err != nil {
		return err
	}
	if (!camera && !mic) || (h.StreamType == "audio" && camera) || (h.StreamType == "camera" && !camera) {
		return errors.New("Media scope is missing or contradicts the requested resource")
	}
	b.ResourceID, b.Camera, b.Microphone = incomingMediaResource, camera, mic
	data, _ := json.Marshal(struct {
		Binding            incomingMediaBinding
		SDP, Type, Session string
	}{b, h.SDP, h.StreamType, h.SessionID})
	hash := sha256.Sum256(data)
	b.OfferHash = hex.EncodeToString(hash[:])
	for k, at := range m.seen {
		if !m.now().Before(at) {
			delete(m.seen, k)
		}
	}
	if _, ok := m.seen[b.OfferHash]; ok {
		return errors.New("Duplicate media offer rejected")
	}
	if len(m.seen) >= 128 {
		return errors.New("Media request replay capacity reached; retry later")
	}
	if m.request != nil && m.request.State != "closed" {
		return errors.New("Another incoming media request/session is already pending")
	}
	if b.PeerIP == "" || b.ClaimedID == "" || !m.allowedLocked(b) {
		return errors.New("Peer continuity unavailable or requested media is disabled")
	}
	id := incomingMediaID()
	if id == "" {
		return errors.New("Cannot allocate media request")
	}
	if !m.aliveLocked() {
		return errLocalBackgroundStopped
	}
	if m.request != nil && m.request.noticeCancel != nil {
		m.request.noticeCancel()
	}
	parent := context.Background()
	if m.managed {
		parent = m.owner.ctx
	}
	noticeCtx, noticeCancel := context.WithCancel(parent)
	ctx, cancel := context.WithCancel(noticeCtx)
	storedOffer := models.WireHeader{Type: "stream_offer", SDP: h.SDP, SDPType: h.SDPType, StreamType: h.StreamType, SessionID: h.SessionID}
	m.request = &incomingMediaRequest{ID: id, PeerName: h.Sender, IdentityTrust: "unverified_peer_claim", Binding: b, State: "pending", Reason: "Explicit owner approval required. Peer identity is not authenticated.", ExpiresAt: m.now().Add(time.Minute), header: storedOffer, ctx: ctx, cancel: cancel, noticeCtx: noticeCtx, noticeCancel: noticeCancel, owner: m.owner}
	if m.eventVersion == 1 {
		m.request.events = &incomingMediaEvents{}
	}
	if m.request.PeerName == "" {
		m.request.PeerName = h.Name
	}
	if len(m.request.PeerName) > 128 {
		m.request.PeerName = m.request.PeerName[:128]
	}
	m.seen[b.OfferHash] = m.now().Add(10 * time.Minute)
	m.armLocked()
	if m.request.State == "closed" {
		return errLocalBackgroundStopped
	}
	return nil
}

func (m *incomingMediaManager) action(a incomingMediaAction) (incomingMediaReply, error) {
	if !m.lock() {
		return incomingMediaReply{}, errLocalBackgroundStopped
	}
	defer m.unlock()
	m.checkLocked()
	fail := func(reason string) (incomingMediaReply, error) { return m.replyLocked(), errors.New(reason) }
	if a.Action == "attach" {
		if a.eventVersion != 0 && a.eventVersion != 1 {
			return fail("Unsupported incoming media event version")
		}
		if m.uiID != "" && m.now().Before(m.uiUntil) {
			return fail("Another approval interface owns the current lease")
		}
		m.uiID = incomingMediaID()
		if m.uiID == "" {
			return fail("Cannot register approval interface")
		}
		m.uiUntil = m.now().Add(incomingMediaLease)
		m.eventVersion = a.eventVersion
		out := m.replyLocked()
		out.UIID = m.uiID
		return out, nil
	}
	if a.UIID == "" || a.UIID != m.uiID || !m.now().Before(m.uiUntil) {
		return fail("Approval interface lease unavailable")
	}
	if a.Action == "status" {
		m.uiUntil = m.now().Add(incomingMediaLease)
		if m.request != nil && m.request.State == "active" {
			m.request.ExpiresAt = m.uiUntil
		}
		m.armLocked()
		return m.replyLocked(), nil
	}
	if a.Action == "detach" {
		m.closeLocked("Approval interface closed.", true)
		m.uiID = ""
		m.uiUntil = time.Time{}
		m.eventVersion = 0
		return m.replyLocked(), nil
	}
	r := m.request
	if r == nil || a.RequestID != r.ID || a.Binding != r.Binding {
		return fail("Media request, peer, resource or scope mismatch")
	}
	if a.Action == "cancel" {
		m.closeLocked("Incoming media cancelled or stopped locally.", true)
		return m.replyLocked(), nil
	}
	if r.State == "closed" || !m.allowedLocked(r.Binding) {
		return fail("Media authorization is closed or revoked")
	}
	switch a.Action {
	case "decide":
		if r.State != "pending" || a.Allow == nil {
			return fail("Media decision is missing, expired or already consumed")
		}
		if !*a.Allow {
			m.closeLocked("Owner denied the incoming media request.", true)
			return m.replyLocked(), nil
		}
		r.approval = incomingMediaID()
		if r.approval == "" {
			return fail("Cannot allocate approval")
		}
		r.State, r.Reason, r.ExpiresAt = "approved", "Owner approved one exact camera/microphone request.", m.now().Add(10*time.Second)
		out := m.replyLocked()
		out.ApprovalToken = r.approval
		m.armLocked()
		if r.State == "closed" {
			return fail("Media timer unavailable; approval cancelled")
		}
		return out, nil
	case "consume":
		if r.State != "approved" || a.ApprovalToken == "" || a.ApprovalToken != r.approval {
			return fail("Approval missing, mismatched or previously consumed")
		}
		// A new browser must not start capture with an already incomplete
		// candidate history. No offer or candidate payload is released here.
		if r.events != nil && r.events.oldest() > 1 {
			return fail("Incoming media event history lost; stop and approve a new request")
		}
		r.approval = ""
		r.State = "starting"
		r.Reason = "Approval consumed; waiting for bounded browser startup."
		r.ExpiresAt = m.now().Add(30 * time.Second)
		out := m.replyLocked()
		h := r.header
		out.Offer = &h
		if r.events != nil {
			// Consume is approval, not event delivery. Its cursor stays zero;
			// stateless event reads deliver the retained early and later ICE.
			out.events = &incomingMediaEventBatch{requestID: r.ID, oldest: r.events.oldest(), latest: r.events.latest}
		} else {
			out.ICE = r.earlyICE
			r.earlyICE = nil
		}
		m.armLocked()
		if r.State == "closed" {
			return fail("Media timer unavailable; approval cancelled")
		}
		return out, nil
	case "events":
		return m.readEventsLocked(a, r)
	case "activate":
		if r.State != "starting" {
			return fail("Media startup is expired, cancelled or already active")
		}
		r.State, r.Reason = "active", "Owner-authorized browser session; signal/audibility not established."
		r.ExpiresAt = m.now().Add(incomingMediaLease)
		m.uiUntil = r.ExpiresAt
		m.armLocked()
		return m.replyLocked(), nil
	case "signal":
		if r.State != "active" {
			return fail("An active owner-authorized session is required")
		}
		kind, _ := a.Signal["type"].(string)
		if kind == "stream_answer" {
			if r.answerSent {
				return fail("Media answer already sent")
			}
			sdp, _ := a.Signal["sdp"].(string)
			if kind, ok := a.Signal["sdp_type"]; ok && kind != "answer" {
				return fail("Expected a media answer")
			}
			cam, mic, e := incomingSDPScope(sdp, true)
			if e != nil || (cam && !r.Binding.Camera) || (mic && !r.Binding.Microphone) {
				return fail("Answer exceeds the approved media scope")
			}
			r.answerSent = true
		} else if kind == "stream_ice" {
			candidate, _ := a.Signal["candidate"].(string)
			if len(candidate) == 0 || len(candidate) > 4096 || r.iceCount >= 64 {
				return fail("Invalid or excessive ICE signaling")
			}
			r.iceCount++
		} else {
			return fail("Unsupported incoming media signal")
		}
		if !m.aliveLocked() || r.ctx.Err() != nil {
			return fail("Media runtime stopped")
		}
		// Only WebRTC answer/ICE fields; never forward arbitrary UI wire commands.
		packet := map[string]any{"type": kind}
		keys := []string{"candidate", "sdp_mid", "sdp_mline_index"}
		if kind == "stream_answer" {
			keys = []string{"sdp", "sdp_type"}
			packet["sdp_type"] = "answer"
		}
		for _, k := range keys {
			if v, ok := a.Signal[k]; ok {
				packet[k] = v
			}
		}
		out := m.replyLocked()
		out.send = &incomingMediaDispatch{r.ctx, r.Binding.PeerIP, packet}
		return out, nil
	default:
		return fail("Unsupported incoming media action")
	}
}

func (m *incomingMediaManager) remote(ip string, h models.WireHeader) (owned, forward bool) {
	if !m.lock() {
		return true, false
	}
	defer m.unlock()
	m.checkLocked()
	r := m.request
	if r == nil || r.State == "closed" || ip != r.Binding.PeerIP {
		return false, false
	}
	id := h.SenderID
	if id == "" {
		id = h.ID
	}
	if id != "" && id != r.Binding.ClaimedID {
		return false, false
	}
	if h.InternetDeviceID != "" && r.Binding.InternetID != "" && h.InternetDeviceID != r.Binding.InternetID {
		return false, false
	}
	if h.SessionID != "" && h.SessionID != r.header.SessionID && h.SessionID != r.ID {
		return false, false
	}
	switch h.Type {
	case "stream_stopped", "stream_ended", "stream_reset", "stream_rejected":
		m.closeLocked("Remote peer stopped/cancelled the incoming session.", false)
		return true, false
	case "stream_ice":
		if len(h.Candidate) == 0 || len(h.Candidate) > 4096 || len(h.SDPMid) > 128 || h.SDPMLineIdx < 0 || h.SDPMLineIdx > 32 {
			return true, false
		}
		if r.events != nil {
			if !r.events.append(h) {
				m.closeLocked("Incoming media event sequence exhausted; approve a new request.", true)
			}
			return true, false
		}
		if r.State == "pending" || r.State == "approved" {
			if len(r.earlyICE) < 32 {
				r.earlyICE = append(r.earlyICE, models.WireHeader{Type: h.Type, Candidate: h.Candidate, SDPMid: h.SDPMid, SDPMLineIdx: h.SDPMLineIdx})
			}
			return true, false
		}
		return true, true
	}
	return false, false
}

func (m *incomingMediaManager) revoke(reason string) {
	if !m.lock() {
		return
	}
	defer m.unlock()
	m.closeLocked(reason, true)
}

func (m *incomingMediaManager) failRequest(id, reason string) {
	if !m.lock() {
		return
	}
	defer m.unlock()
	if m.request != nil && m.request.ID == id {
		m.closeLocked(reason, true)
	}
}

func (m *incomingMediaManager) blocksLegacySignal(ip, kind string) bool {
	if kind == "stream_answer" {
		return true
	}
	if kind != "stream_ice" {
		return false
	}
	if !m.lock() {
		return true
	}
	defer m.unlock()
	m.checkLocked()
	return m.request != nil && m.request.State != "closed" && m.request.Binding.PeerIP == ip
}

func incomingMediaOfferError(err error) string {
	return fmt.Sprintf("Incoming media request rejected: %v", err)
}
