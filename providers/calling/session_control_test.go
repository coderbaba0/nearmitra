package calling

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

// No socket, config, camera or microphone provider is used by these tests.
func sessionControlFixture(ip string, started time.Time) *CallState {
	return &CallState{PeerIP: ip, PeerName: "Synthetic peer", StartTime: started, Ringing: true, IsIncoming: true}
}

func replaceSessionControlFixture(cs *CallState, ip string, started time.Time) {
	cs.mu.Lock()
	cs.PeerIP, cs.StartTime, cs.PeerName = ip, started, "Replacement peer"
	cs.sessionStarted = started
	cs.Active, cs.Ringing, cs.IsIncoming = false, true, true
	cs.mu.Unlock()
}

func TestSessionControlRejectsStaleSameAndDifferentPeerReferences(t *testing.T) {
	for _, peer := range []string{"192.0.2.1", "192.0.2.2"} {
		t.Run(peer, func(t *testing.T) {
			cs := sessionControlFixture("192.0.2.1", time.Unix(100, 0))
			old := cs.SessionReference()
			if old.PeerIP() != "192.0.2.1" {
				t.Fatal("reference route changed")
			}
			replaceSessionControlFixture(cs, peer, time.Unix(101, 0))
			before := cs.Snapshot()
			callbacks, sends := 0, 0
			cs.OnStateChange = func() { callbacks++ }
			if cs.EndCallIfCurrent(old) || cs.DeclineCallIfCurrent(old) || !errors.Is(cs.AnswerCallIfCurrent(old), ErrCallSessionChanged) {
				t.Fatal("stale public operation accepted a replacement generation")
			}
			for _, decline := range []bool{false, true} {
				if cs.finishCall(old, true, decline, func(string, string) error { sends++; return nil }) {
					t.Fatal("stale cleanup was admitted")
				}
			}
			if sends != 0 || callbacks != 0 || !reflect.DeepEqual(before, cs.Snapshot()) {
				t.Fatal("stale operation invoked a provider/callback or changed replacement state")
			}
		})
	}
}

func TestSessionControlRejectsEmptyAndOtherOwnerReferences(t *testing.T) {
	cs := sessionControlFixture("192.0.2.1", time.Unix(100, 0))
	other := sessionControlFixture("192.0.2.1", time.Unix(100, 0))
	for _, ref := range []SessionReference{{}, other.SessionReference(), (&CallState{}).SessionReference()} {
		if cs.EndCallIfCurrent(ref) || cs.DeclineCallIfCurrent(ref) || !errors.Is(cs.AnswerCallIfCurrent(ref), ErrCallSessionChanged) {
			t.Fatal("an empty or other-owner reference authorized control")
		}
	}
}

func TestSessionControlAtomicClearAndCallbacksOutsideLock(t *testing.T) {
	for _, decline := range []bool{false, true} {
		cs := sessionControlFixture("192.0.2.1", time.Unix(100, 0))
		ref := cs.SessionReference()
		callbacks, sends := 0, 0
		cs.OnStateChange = func() {
			callbacks++
			if cs.Snapshot()["peer_ip"] != "" {
				t.Error("callback ran before state was cleared")
			}
			// Reentry proves the callback is outside the state mutex.
			replaceSessionControlFixture(cs, "192.0.2.2", time.Unix(101, 0))
		}
		if !cs.finishCall(ref, true, decline, func(ip, kind string) error {
			sends++
			want := "call_ended"
			if decline {
				want = "call_declined"
			}
			if ip != "192.0.2.1" || kind != want || cs.Snapshot()["peer_ip"] != "192.0.2.2" {
				t.Error("network operation used replacement state or ran under state lock")
			}
			return errors.New("synthetic send failed")
		}) || callbacks != 1 || sends != 1 || cs.Snapshot()["peer_ip"] != "192.0.2.2" {
			t.Fatal("old completion changed the callback's replacement generation")
		}
	}
}

func TestSessionControlAnswerLateCompletionCannotAcceptReplacement(t *testing.T) {
	for _, peer := range []string{"192.0.2.1", "192.0.2.2"} {
		for _, sendFailure := range []bool{false, true} {
			cs := sessionControlFixture("192.0.2.1", time.Unix(100, 0))
			ref := cs.SessionReference()
			entered, release, result := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			callbacks := 0
			cs.OnStateChange = func() { callbacks++ }
			providerError := errors.New("synthetic answer send failed")
			go func() {
				result <- cs.answerCallIfCurrent(ref, func(ip, kind string) error {
					if ip != ref.PeerIP() || kind != "call_accepted" {
						return errors.New("incorrect answer target")
					}
					close(entered)
					<-release
					if sendFailure {
						return providerError
					}
					return nil
				})
			}()
			<-entered
			replaceSessionControlFixture(cs, peer, time.Unix(101, 0))
			before := cs.Snapshot()
			close(release)
			err := <-result
			want := ErrCallSessionChanged
			if sendFailure {
				want = providerError
			}
			if !errors.Is(err, want) || callbacks != 0 || !reflect.DeepEqual(before, cs.Snapshot()) {
				t.Fatal("late answer changed another generation", err)
			}
		}
	}
}

func TestSessionControlAnswerSuccessAndFailurePreserveCurrentContract(t *testing.T) {
	for _, failure := range []bool{false, true} {
		cs := sessionControlFixture("192.0.2.1", time.Unix(100, 0))
		ref := cs.SessionReference()
		callbacks, sends := 0, 0
		cs.OnStateChange = func() { callbacks++; _ = cs.SessionReference() }
		providerError := errors.New("synthetic answer failure")
		err := cs.answerCallIfCurrent(ref, func(string, string) error {
			sends++
			_ = cs.Snapshot()
			if failure {
				return providerError
			}
			return nil
		})
		if sends != 1 || failure && (!errors.Is(err, providerError) || callbacks != 0 || cs.Active || !cs.Ringing) ||
			!failure && (err != nil || callbacks != 1 || !cs.Active || cs.Ringing) {
			t.Fatal("current answer contract changed", err)
		}
	}
	if err := (&CallState{}).AnswerCall(); err == nil || err.Error() != "no incoming call to answer" {
		t.Fatal("legacy empty answer error changed", err)
	}
}

func TestSessionControlInviteLateFailureAndAcknowledgmentDoNotEndReplacement(t *testing.T) {
	for _, peer := range []string{"192.0.2.1", "192.0.2.2"} {
		for _, failure := range []bool{false, true} {
			cs := &CallState{}
			entered, release, result := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			callbacks := 0
			cs.OnStateChange = func() { callbacks++; _ = cs.Snapshot() }
			providerError := errors.New("synthetic invitation failed")
			go func() {
				result <- cs.inviteCall("192.0.2.1", "synthetic-id", "Synthetic", true, func(ip string, header models.WireHeader) error {
					if ip != "192.0.2.1" || header.Type != "call_invite" || !header.RequireAck || !header.IsVideo || header.CallType != "video" || header.CallAction != "invite" {
						return errors.New("invitation contract changed")
					}
					close(entered)
					<-release
					if failure {
						return providerError
					}
					return nil
				})
			}()
			<-entered
			replaceSessionControlFixture(cs, peer, time.Unix(101, 0))
			before := cs.Snapshot()
			close(release)
			err := <-result
			want := ErrCallSessionChanged
			if failure {
				want = providerError
			}
			if !errors.Is(err, want) || callbacks != 1 || !reflect.DeepEqual(before, cs.Snapshot()) {
				t.Fatal("old invitation completion affected replacement", err)
			}
		}
	}
}

func TestSessionControlInviteFailureStillClearsItsOwnGeneration(t *testing.T) {
	cs := &CallState{}
	providerError := errors.New("synthetic invitation failed")
	callbacks := 0
	cs.OnStateChange = func() { callbacks++; _ = cs.Snapshot() }
	if err := cs.inviteCall("192.0.2.1", "id", "Synthetic", false, func(string, models.WireHeader) error { return providerError }); !errors.Is(err, providerError) || cs.PeerIP != "" || callbacks != 2 {
		t.Fatal("failed invitation retained its own generation", err)
	}
}

func TestSessionControlFastAcceptanceBeforeInviteAcknowledgmentRetainsGeneration(t *testing.T) {
	cs := &CallState{}
	var initial SessionReference
	err := cs.inviteCall("192.0.2.1", "id", "Synthetic", false, func(ip string, _ models.WireHeader) error {
		initial = cs.SessionReference()
		if !cs.ApplyRemote("call_accepted", ip) {
			t.Fatal("current invitation was not accepted")
		}
		return nil // The original invite's delivery ACK arrives after acceptance.
	})
	if err != nil || !cs.Active || cs.SessionReference() != initial {
		t.Fatal("acceptance was mistaken for a replacement generation", err)
	}
	if !cs.finishCall(initial, true, false, func(string, string) error { return nil }) {
		t.Fatal("pre-acceptance session reference cannot stop the same call")
	}
}
