// Package calling handles low-latency WebRTC voice signaling, Push-To-Talk Walkie-Talkie, and audio telemetry.
package calling

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/protocols/models"
)

// CallState tracks current call status, Walkie-Talkie PTT, and audio telemetry.
type CallState struct {
	mu                     sync.RWMutex
	lifeMu                 sync.Mutex
	managed                bool
	owner                  *Runtime
	activeOps              int
	runtimePorts           *callRuntimePorts
	sessionEpoch           uint64
	sessionCtx             context.Context
	sessionCancel          context.CancelFunc
	timer                  *callTimer
	sessionStarted         time.Time // Stable across acceptance; StartTime is the existing UI duration clock.
	Active                 bool
	IsIncoming             bool
	IsVideo                bool
	IsWalkieTalkie         bool
	Ringing                bool // true when incoming call notification is showing
	PTTActive              bool // Push-to-Talk active
	PeerID                 string
	PeerIP                 string
	PeerName               string
	Muted                  bool
	SpeakerOn              bool
	NoiseSuppressionActive bool
	AudioCodec             string
	LatencyMs              int
	AudioLevels            [8]int // 0 to 100 for audio visualizer waveform bars
	StartTime              time.Time
	OnStateChange          func()
}

// SessionReference is an opaque process-local observation of one CallState
// generation. It is not a remote identity, permission or wire session ID.
type SessionReference struct {
	owner   *CallState
	peerIP  string
	started time.Time
	epoch   uint64
}

var ErrCallSessionChanged = errors.New("call session is no longer current")

// PeerIP is the route observed with this reference, not an authenticated peer.
func (ref SessionReference) PeerIP() string { return ref.peerIP }

func (cs *CallState) SessionReference() SessionReference {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return SessionReference{owner: cs, peerIP: cs.PeerIP, started: cs.referenceStartLocked(), epoch: cs.sessionEpoch}
}

func (cs *CallState) referenceStartLocked() time.Time {
	if !cs.sessionStarted.IsZero() {
		return cs.sessionStarted
	}
	return cs.StartTime // Existing manually constructed states have no private observation.
}

// Caller holds cs.mu. Matching the owner as well as route/start prevents a
// reference from another state or an earlier same-address call from matching.
func (cs *CallState) currentReferenceLocked(ref SessionReference) bool {
	return ref.owner == cs && ref.epoch == cs.sessionEpoch && ref.peerIP != "" && !ref.started.IsZero() &&
		cs.PeerIP == ref.peerIP && cs.referenceStartLocked().Equal(ref.started)
}

// SetIncoming marks an incoming call ringing state.
func (cs *CallState) SetIncoming(peerIP, peerName string, isVideo bool) bool {
	return cs.SetIncomingContext(context.Background(), peerIP, peerName, isVideo)
}

func (cs *CallState) SetIncomingContext(ctx context.Context, peerIP, peerName string, isVideo bool) bool {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		return false
	}
	defer op.done()
	started := cs.callNow()
	cs.mu.Lock()
	if cs.PeerIP != "" || !op.alive() {
		cs.mu.Unlock()
		return false
	}
	cs.newCallSessionLocked()
	cs.Ringing = true
	cs.IsIncoming = true
	cs.IsVideo = isVideo
	cs.PeerIP = peerIP
	cs.PeerName = peerName
	cs.StartTime = started
	cs.sessionStarted = cs.StartTime
	ref := SessionReference{owner: cs, peerIP: peerIP, started: started, epoch: cs.sessionEpoch}
	cb := cs.OnStateChange
	cs.mu.Unlock()
	if cb != nil && op.alive() {
		cb()
	}
	cs.armCallTimer(op, ref, true)
	return op.alive()
}

// AnswerCall accepts the ringing incoming call.
func (cs *CallState) AnswerCall() error {
	return cs.AnswerCallContext(context.Background())
}

func (cs *CallState) AnswerCallContext(ctx context.Context) error {
	ref := cs.SessionReference()
	if ref.peerIP == "" {
		return fmt.Errorf("no incoming call to answer")
	}
	return cs.AnswerCallIfCurrentContext(ctx, ref)
}

// AnswerCallIfCurrent checks both before sending and before applying the
// result. A late successful send cannot accept a replacement call.
func (cs *CallState) AnswerCallIfCurrent(ref SessionReference) error {
	return cs.AnswerCallIfCurrentContext(context.Background(), ref)
}

func (cs *CallState) AnswerCallIfCurrentContext(ctx context.Context, ref SessionReference) error {
	return cs.answerCallCurrentContext(ctx, ref, cs.sendCallControl)
}

func (cs *CallState) answerCallIfCurrent(ref SessionReference, send func(string, string) error) error {
	return cs.answerCallCurrentContext(context.Background(), ref, func(_ context.Context, ip, kind string) error { return send(ip, kind) })
}

func (cs *CallState) answerCallCurrentContext(ctx context.Context, ref SessionReference, send func(context.Context, string, string) error) error {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		return err
	}
	defer op.done()
	cs.mu.RLock()
	current, ringing := cs.currentReferenceLocked(ref), cs.Ringing
	session := cs.sessionCtx
	cs.mu.RUnlock()
	if !op.alive() {
		return op.err()
	}
	if !current {
		return ErrCallSessionChanged
	}
	if !ringing {
		return fmt.Errorf("no incoming call to answer")
	}
	sendCtx, finishSend := op.sessionContext(session)
	defer finishSend()
	if err := send(sendCtx, ref.peerIP, "call_accepted"); err != nil {
		if !op.alive() {
			return op.err()
		}
		return err
	}
	if !op.alive() {
		return op.err()
	}
	acceptedAt := cs.callNow()
	cs.mu.Lock()
	if !op.alive() {
		cs.mu.Unlock()
		return op.err()
	}
	if !cs.currentReferenceLocked(ref) || !cs.Ringing {
		cs.mu.Unlock()
		return ErrCallSessionChanged
	}
	cb := cs.applyRemoteAtLocked("call_accepted", acceptedAt)
	cs.mu.Unlock()
	if cb != nil && op.alive() {
		cb()
	}
	if !op.alive() {
		return op.err()
	}
	return nil
}

// DeclineCall rejects the ringing incoming call.
func (cs *CallState) DeclineCall() {
	cs.DeclineCallContext(context.Background())
}

func (cs *CallState) DeclineCallContext(ctx context.Context) bool {
	return cs.finishCallContext(ctx, SessionReference{}, false, true, cs.sendCallControl)
}

func (cs *CallState) DeclineCallIfCurrent(ref SessionReference) bool {
	return cs.DeclineCallIfCurrentContext(context.Background(), ref)
}

func (cs *CallState) DeclineCallIfCurrentContext(ctx context.Context, ref SessionReference) bool {
	return cs.finishCallContext(ctx, ref, true, true, cs.sendCallControl)
}

var (
	callInstance = &CallState{
		SpeakerOn:              true,
		NoiseSuppressionActive: true,
		AudioCodec:             "Opus 48kHz HD (Low-Latency)",
		LatencyMs:              12,
		AudioLevels:            [8]int{15, 30, 65, 80, 70, 45, 25, 10},
	}
)

// GetCall returns the singleton CallState.
func GetCall() *CallState {
	return callInstance
}

// InviteCall initiates an outbound voice or video call invitation.
func (cs *CallState) InviteCall(targetIP, peerID, peerName string, isVideo bool) error {
	return cs.InviteCallContext(context.Background(), targetIP, peerID, peerName, isVideo)
}

func (cs *CallState) InviteCallContext(ctx context.Context, targetIP, peerID, peerName string, isVideo bool) error {
	return cs.inviteCallContext(ctx, targetIP, peerID, peerName, isVideo, cs.sendCallWire)
}

func (cs *CallState) inviteCall(targetIP, peerID, peerName string, isVideo bool, send func(string, models.WireHeader) error) error {
	return cs.inviteCallContext(context.Background(), targetIP, peerID, peerName, isVideo, func(_ context.Context, ip string, h models.WireHeader) error { return send(ip, h) })
}

func (cs *CallState) inviteCallContext(ctx context.Context, targetIP, peerID, peerName string, isVideo bool, send func(context.Context, string, models.WireHeader) error) error {
	if net.ParseIP(targetIP) == nil {
		return fmt.Errorf("a Nearby IP address is required")
	}
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		return err
	}
	defer op.done()
	started := cs.callNow()
	cs.mu.Lock()
	if !op.alive() {
		cs.mu.Unlock()
		return op.err()
	}
	if cs.PeerIP != "" {
		cs.mu.Unlock()
		return fmt.Errorf("another call is in progress")
	}
	cs.newCallSessionLocked()
	cs.Active = false
	cs.IsIncoming = false
	cs.IsVideo = isVideo
	cs.PeerID = peerID
	cs.PeerIP = targetIP
	cs.PeerName = peerName
	cs.StartTime = started
	cs.sessionStarted = cs.StartTime
	ref := SessionReference{owner: cs, peerIP: targetIP, started: started, epoch: cs.sessionEpoch}
	session := cs.sessionCtx
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil && op.alive() {
		cb()
	}

	callType := "audio"
	if isVideo {
		callType = "video"
	}

	header := models.WireHeader{
		Type:       "call_invite",
		RequireAck: true,
		CallType:   callType,
		CallAction: "invite",
		IsVideo:    isVideo,
	}
	cs.mu.RLock()
	current := cs.currentReferenceLocked(ref)
	cs.mu.RUnlock()
	if !current {
		return ErrCallSessionChanged
	}
	if !op.alive() {
		return op.err()
	}

	sendCtx, finishSend := op.sessionContext(session)
	defer finishSend()
	if err := send(sendCtx, targetIP, header); err != nil {
		if !op.alive() {
			return op.err()
		}
		if op.alive() && sendCtx.Err() == nil {
			cs.applyRemoteForOperation(op, ref, "call_ended")
		}
		return err
	}
	if !op.alive() {
		return op.err()
	}
	cs.mu.RLock()
	current = cs.currentReferenceLocked(ref)
	cs.mu.RUnlock()
	if !current {
		return ErrCallSessionChanged
	}
	cs.armCallTimer(op, ref, false)
	if !op.alive() {
		return op.err()
	}
	return nil
}

// SetPTT activates or releases Push-To-Talk transmission.
func (cs *CallState) SetPTT(transmitting bool) {
	cs.SetPTTContext(context.Background(), transmitting)
}

func (cs *CallState) SetPTTContext(ctx context.Context, transmitting bool) bool {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		return false
	}
	defer op.done()
	cs.mu.Lock()
	if !op.alive() {
		cs.mu.Unlock()
		return false
	}
	cs.PTTActive = transmitting
	if transmitting {
		for i := range cs.AudioLevels {
			cs.AudioLevels[i] = 30 + rand.Intn(65)
		}
	} else {
		for i := range cs.AudioLevels {
			cs.AudioLevels[i] = 5 + rand.Intn(10)
		}
	}
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil && op.alive() {
		cb()
	}
	return op.alive()
}

// ToggleMute switches microphone state.
func (cs *CallState) ToggleMute() bool {
	return cs.ToggleMuteContext(context.Background())
}

func (cs *CallState) ToggleMuteContext(ctx context.Context) bool {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		cs.mu.RLock()
		defer cs.mu.RUnlock()
		return cs.Muted
	}
	defer op.done()
	cs.mu.Lock()
	if !op.alive() {
		cur := cs.Muted
		cs.mu.Unlock()
		return cur
	}
	cs.Muted = !cs.Muted
	cur := cs.Muted
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil && op.alive() {
		cb()
	}
	return cur
}

// ToggleNoiseSuppression switches AI noise reduction filter.
func (cs *CallState) ToggleNoiseSuppression() bool {
	return cs.ToggleNoiseSuppressionContext(context.Background())
}

func (cs *CallState) ToggleNoiseSuppressionContext(ctx context.Context) bool {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		cs.mu.RLock()
		defer cs.mu.RUnlock()
		return cs.NoiseSuppressionActive
	}
	defer op.done()
	cs.mu.Lock()
	if !op.alive() {
		cur := cs.NoiseSuppressionActive
		cs.mu.Unlock()
		return cur
	}
	cs.NoiseSuppressionActive = !cs.NoiseSuppressionActive
	cur := cs.NoiseSuppressionActive
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil && op.alive() {
		cb()
	}
	return cur
}

// EndCall terminates active call and resets all ringing/calling states.
func (cs *CallState) EndCall() {
	cs.EndCallContext(context.Background())
}

func (cs *CallState) EndCallContext(ctx context.Context) bool {
	return cs.finishCallContext(ctx, SessionReference{}, false, false, cs.sendCallControl)
}

func (cs *CallState) EndCallIfCurrent(ref SessionReference) bool {
	return cs.EndCallIfCurrentContext(context.Background(), ref)
}

func (cs *CallState) EndCallIfCurrentContext(ctx context.Context, ref SessionReference) bool {
	return cs.finishCallContext(ctx, ref, true, false, cs.sendCallControl)
}

// Matching and clearing are atomic. Callbacks and network I/O execute after
// unlocking; the selected target is captured before another generation starts.
func (cs *CallState) finishCall(ref SessionReference, conditional, decline bool, send func(string, string) error) bool {
	return cs.finishCallContext(context.Background(), ref, conditional, decline, func(_ context.Context, ip, kind string) error { return send(ip, kind) })
}

func (cs *CallState) finishCallContext(ctx context.Context, ref SessionReference, conditional, decline bool, send func(context.Context, string, string) error) bool {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		return false
	}
	defer op.done()
	cs.mu.Lock()
	if !op.alive() || conditional && !cs.currentReferenceLocked(ref) {
		cs.mu.Unlock()
		return false
	}
	targetIP := cs.PeerIP
	cs.endCallSessionLocked()
	cs.sessionCtx, cs.sessionCancel = context.WithCancel(context.Background())
	epoch := cs.sessionEpoch
	if !decline {
		cs.Active = false
		cs.PTTActive = false
	}
	cs.Ringing = false
	cs.IsIncoming = false
	cs.PeerIP = ""
	cs.PeerName = ""
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil && op.alive() {
		cb()
	}

	if targetIP != "" && op.alive() {
		cs.mu.RLock()
		// A different installed peer cannot receive this captured target's
		// control. A same-address replacement must never receive the old one.
		selected := cs.sessionEpoch == epoch && cs.PeerIP == "" || cs.PeerIP != targetIP
		session := cs.sessionCtx
		cs.mu.RUnlock()
		if !selected {
			return op.alive()
		}
		kind := "call_ended"
		if decline {
			kind = "call_declined"
		}
		sendCtx, finishSend := op.sessionContext(session)
		defer finishSend()
		_ = send(sendCtx, targetIP, kind)
	}
	return op.alive()
}

// ApplyRemote changes state without echoing a control packet back to the caller.
func (cs *CallState) ApplyRemote(kind, ip string) bool {
	return cs.ApplyRemoteContext(context.Background(), kind, ip)
}

func (cs *CallState) ApplyRemoteContext(ctx context.Context, kind, ip string) bool {
	op, err := cs.beginCallOperation(ctx)
	if err != nil {
		return false
	}
	defer op.done()
	acceptedAt := time.Time{}
	if kind == "call_accepted" {
		acceptedAt = cs.callNow()
	}
	cs.mu.Lock()
	if !op.alive() || cs.PeerIP == "" || cs.PeerIP != ip {
		cs.mu.Unlock()
		return false
	}
	cb := cs.applyRemoteAtLocked(kind, acceptedAt)
	cs.mu.Unlock()
	if cb != nil && op.alive() {
		cb()
	}
	return op.alive()
}

func (cs *CallState) applyRemoteIfCurrent(ref SessionReference, kind string) bool {
	op, err := cs.beginCallOperation(context.Background())
	if err != nil {
		return false
	}
	defer op.done()
	return cs.applyRemoteForOperation(op, ref, kind)
}

func (cs *CallState) applyRemoteForOperation(op *callOperation, ref SessionReference, kind string) bool {
	acceptedAt := time.Time{}
	if kind == "call_accepted" {
		acceptedAt = cs.callNow()
	}
	cs.mu.Lock()
	if !op.alive() || !cs.currentReferenceLocked(ref) {
		cs.mu.Unlock()
		return false
	}
	cb := cs.applyRemoteAtLocked(kind, acceptedAt)
	cs.mu.Unlock()
	if cb != nil && op.alive() {
		cb()
	}
	return op.alive()
}

// Caller holds cs.mu; return the callback for invocation after unlocking.
func (cs *CallState) applyRemoteLocked(kind string) func() {
	return cs.applyRemoteAtLocked(kind, time.Now())
}

func (cs *CallState) applyRemoteAtLocked(kind string, acceptedAt time.Time) func() {
	if kind == "call_accepted" {
		cs.retireCallTimerLocked()
		cs.Active = true
		cs.Ringing = false
		cs.StartTime = acceptedAt
	} else {
		cs.endCallSessionLocked()
		cs.Active = false
		cs.Ringing = false
		cs.IsIncoming = false
		cs.PTTActive = false
		cs.PeerIP = ""
		cs.PeerID = ""
		cs.PeerName = ""
	}
	return cs.OnStateChange
}
func (cs *CallState) Snapshot() map[string]interface{} {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return map[string]interface{}{"active": cs.Active, "ptt": cs.PTTActive, "muted": cs.Muted, "is_video": cs.IsVideo, "peer_name": cs.PeerName, "peer_ip": cs.PeerIP, "ringing": cs.Ringing}
}

// Expire abandoned invitations when the browser window closes before cleanup.
func (cs *CallState) expireOutgoing(ip string, started time.Time) bool {
	op, err := cs.beginCallOperation(context.Background())
	if err != nil {
		return false
	}
	defer op.done()
	cs.mu.Lock()
	if !op.alive() || cs.PeerIP != ip || cs.IsIncoming || cs.Active || !cs.StartTime.Equal(started) {
		cs.mu.Unlock()
		return false
	}
	cs.endCallSessionLocked()
	cs.PeerIP = ""
	cs.PeerID = ""
	cs.PeerName = ""
	cs.Ringing = false
	cb := cs.OnStateChange
	cs.mu.Unlock()
	if cb != nil && op.alive() {
		cb()
	}
	return op.alive()
}
