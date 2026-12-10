// Package calling handles low-latency WebRTC voice signaling, Push-To-Talk Walkie-Talkie, and audio telemetry.
package calling

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"sync"
	"time"

	"nearmitra-windows-app/internal/config"
	"nearmitra-windows-app/internal/models"
)

// CallState tracks current call status, Walkie-Talkie PTT, and audio telemetry.
type CallState struct {
	mu                     sync.RWMutex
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
}

var ErrCallSessionChanged = errors.New("call session is no longer current")

// PeerIP is the route observed with this reference, not an authenticated peer.
func (ref SessionReference) PeerIP() string { return ref.peerIP }

func (cs *CallState) SessionReference() SessionReference {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return SessionReference{owner: cs, peerIP: cs.PeerIP, started: cs.referenceStartLocked()}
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
	return ref.owner == cs && ref.peerIP != "" && !ref.started.IsZero() &&
		cs.PeerIP == ref.peerIP && cs.referenceStartLocked().Equal(ref.started)
}

// SetIncoming marks an incoming call ringing state.
func (cs *CallState) SetIncoming(peerIP, peerName string, isVideo bool) bool {
	cs.mu.Lock()
	if cs.PeerIP != "" {
		cs.mu.Unlock()
		return false
	}
	cs.Ringing = true
	cs.IsIncoming = true
	cs.IsVideo = isVideo
	cs.PeerIP = peerIP
	cs.PeerName = peerName
	cs.StartTime = time.Now()
	cs.sessionStarted = cs.StartTime
	started := cs.StartTime
	cb := cs.OnStateChange
	cs.mu.Unlock()
	if cb != nil {
		cb()
	}
	time.AfterFunc(45*time.Second, func() {
		cs.mu.Lock()
		if !cs.Ringing || cs.PeerIP != peerIP || !cs.StartTime.Equal(started) {
			cs.mu.Unlock()
			return
		}
		cs.Ringing = false
		cs.IsIncoming = false
		cs.PeerIP = ""
		cs.PeerName = ""
		cb := cs.OnStateChange
		cs.mu.Unlock()
		if cb != nil {
			cb()
		}
		_ = SendControl(peerIP, "call_declined")
	})
	return true
}

// AnswerCall accepts the ringing incoming call.
func (cs *CallState) AnswerCall() error {
	ref := cs.SessionReference()
	if ref.peerIP == "" {
		return fmt.Errorf("no incoming call to answer")
	}
	return cs.AnswerCallIfCurrent(ref)
}

// AnswerCallIfCurrent checks both before sending and before applying the
// result. A late successful send cannot accept a replacement call.
func (cs *CallState) AnswerCallIfCurrent(ref SessionReference) error {
	return cs.answerCallIfCurrent(ref, SendControl)
}

func (cs *CallState) answerCallIfCurrent(ref SessionReference, send func(string, string) error) error {
	cs.mu.RLock()
	current, ringing := cs.currentReferenceLocked(ref), cs.Ringing
	cs.mu.RUnlock()
	if !current {
		return ErrCallSessionChanged
	}
	if !ringing {
		return fmt.Errorf("no incoming call to answer")
	}
	if err := send(ref.peerIP, "call_accepted"); err != nil {
		return err
	}
	cs.mu.Lock()
	if !cs.currentReferenceLocked(ref) || !cs.Ringing {
		cs.mu.Unlock()
		return ErrCallSessionChanged
	}
	cb := cs.applyRemoteLocked("call_accepted")
	cs.mu.Unlock()
	if cb != nil {
		cb()
	}
	return nil
}

// DeclineCall rejects the ringing incoming call.
func (cs *CallState) DeclineCall() {
	cs.finishCall(SessionReference{}, false, true, SendControl)
}

func (cs *CallState) DeclineCallIfCurrent(ref SessionReference) bool {
	return cs.finishCall(ref, true, true, SendControl)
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
	return cs.inviteCall(targetIP, peerID, peerName, isVideo, func(ip string, header models.WireHeader) error {
		cfg := config.Get().GetConfig()
		header.Sender, header.SenderID = cfg.DeviceName, cfg.DeviceID
		return sendJSON(ip, header)
	})
}

func (cs *CallState) inviteCall(targetIP, peerID, peerName string, isVideo bool, send func(string, models.WireHeader) error) error {
	if net.ParseIP(targetIP) == nil {
		return fmt.Errorf("a Nearby IP address is required")
	}
	cs.mu.Lock()
	if cs.PeerIP != "" {
		cs.mu.Unlock()
		return fmt.Errorf("another call is in progress")
	}
	cs.Active = false
	cs.IsIncoming = false
	cs.IsVideo = isVideo
	cs.PeerID = peerID
	cs.PeerIP = targetIP
	cs.PeerName = peerName
	cs.StartTime = time.Now()
	cs.sessionStarted = cs.StartTime
	started := cs.StartTime
	ref := SessionReference{owner: cs, peerIP: targetIP, started: started}
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil {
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

	if err := send(targetIP, header); err != nil {
		cs.applyRemoteIfCurrent(ref, "call_ended")
		return err
	}
	cs.mu.RLock()
	current = cs.currentReferenceLocked(ref)
	cs.mu.RUnlock()
	if !current {
		return ErrCallSessionChanged
	}
	time.AfterFunc(45*time.Second, func() {
		if cs.expireOutgoing(targetIP, started) {
			_ = SendControl(targetIP, "call_ended")
		}
	})
	return nil
}

// SetPTT activates or releases Push-To-Talk transmission.
func (cs *CallState) SetPTT(transmitting bool) {
	cs.mu.Lock()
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

	if cb != nil {
		cb()
	}
}

// ToggleMute switches microphone state.
func (cs *CallState) ToggleMute() bool {
	cs.mu.Lock()
	cs.Muted = !cs.Muted
	cur := cs.Muted
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil {
		cb()
	}
	return cur
}

// ToggleNoiseSuppression switches AI noise reduction filter.
func (cs *CallState) ToggleNoiseSuppression() bool {
	cs.mu.Lock()
	cs.NoiseSuppressionActive = !cs.NoiseSuppressionActive
	cur := cs.NoiseSuppressionActive
	cb := cs.OnStateChange
	cs.mu.Unlock()

	if cb != nil {
		cb()
	}
	return cur
}

// EndCall terminates active call and resets all ringing/calling states.
func (cs *CallState) EndCall() {
	cs.finishCall(SessionReference{}, false, false, SendControl)
}

func (cs *CallState) EndCallIfCurrent(ref SessionReference) bool {
	return cs.finishCall(ref, true, false, SendControl)
}

// Matching and clearing are atomic. Callbacks and network I/O execute after
// unlocking; the selected target is captured before another generation starts.
func (cs *CallState) finishCall(ref SessionReference, conditional, decline bool, send func(string, string) error) bool {
	cs.mu.Lock()
	if conditional && !cs.currentReferenceLocked(ref) {
		cs.mu.Unlock()
		return false
	}
	targetIP := cs.PeerIP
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

	if cb != nil {
		cb()
	}

	if targetIP != "" {
		kind := "call_ended"
		if decline {
			kind = "call_declined"
		}
		_ = send(targetIP, kind)
	}
	return true
}

func sendJSON(targetIP string, header models.WireHeader) error {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", targetIP, models.TransferPort), 3*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	return writeCallPacket(conn, targetIP, header)
}
func writeCallPacket(conn net.Conn, targetIP string, header models.WireHeader) error {
	data, _ := json.Marshal(header)
	_ = conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
	_, err := conn.Write(append(data, '\n'))
	if err != nil {
		return err
	}
	if header.Type == "call_invite" && header.RequireAck {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		var response struct {
			Type   string `json:"type"`
			Status string `json:"status"`
		}
		err = json.NewDecoder(bufio.NewReader(io.LimitReader(conn, 4096))).Decode(&response)
		if err == nil && response.Type == "call_ringing" {
			if response.Status == "busy" {
				return fmt.Errorf("the Nearby phone is already in a call")
			}
			log.Printf("[CALL] operation=call_invite local=%s remote=%s result=ringing_acknowledged", conn.LocalAddr(), conn.RemoteAddr())
		} else {
			log.Printf("[CALL] operation=call_invite local=%s remote=%s result=written_unconfirmed", conn.LocalAddr(), conn.RemoteAddr())
		}
	}
	return nil
}

// ApplyRemote changes state without echoing a control packet back to the caller.
func (cs *CallState) ApplyRemote(kind, ip string) bool {
	cs.mu.Lock()
	if cs.PeerIP == "" || cs.PeerIP != ip {
		cs.mu.Unlock()
		return false
	}
	cb := cs.applyRemoteLocked(kind)
	cs.mu.Unlock()
	if cb != nil {
		cb()
	}
	return true
}

func (cs *CallState) applyRemoteIfCurrent(ref SessionReference, kind string) bool {
	cs.mu.Lock()
	if !cs.currentReferenceLocked(ref) {
		cs.mu.Unlock()
		return false
	}
	cb := cs.applyRemoteLocked(kind)
	cs.mu.Unlock()
	if cb != nil {
		cb()
	}
	return true
}

// Caller holds cs.mu; return the callback for invocation after unlocking.
func (cs *CallState) applyRemoteLocked(kind string) func() {
	if kind == "call_accepted" {
		cs.Active = true
		cs.Ringing = false
		cs.StartTime = time.Now()
	} else {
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
func SendControl(ip, kind string) error {
	cfg := config.Get().GetConfig()
	return sendJSON(ip, models.WireHeader{Type: kind, Sender: cfg.DeviceName, SenderID: cfg.DeviceID})
}
func (cs *CallState) Snapshot() map[string]interface{} {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return map[string]interface{}{"active": cs.Active, "ptt": cs.PTTActive, "muted": cs.Muted, "is_video": cs.IsVideo, "peer_name": cs.PeerName, "peer_ip": cs.PeerIP, "ringing": cs.Ringing}
}

// Expire abandoned invitations when the browser window closes before cleanup.
func (cs *CallState) expireOutgoing(ip string, started time.Time) bool {
	cs.mu.Lock()
	if cs.PeerIP != ip || cs.IsIncoming || cs.Active || !cs.StartTime.Equal(started) {
		cs.mu.Unlock()
		return false
	}
	cs.PeerIP = ""
	cs.PeerID = ""
	cs.PeerName = ""
	cs.Ringing = false
	cb := cs.OnStateChange
	cs.mu.Unlock()
	if cb != nil {
		cb()
	}
	return true
}
