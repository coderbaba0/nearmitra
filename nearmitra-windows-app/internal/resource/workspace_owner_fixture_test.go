package resource

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Projected cache data only: discovery classification and raw transport decoding
// are tested at the UI boundary. These fixtures own no Windows objects or I/O.
type workspaceTestPeers struct {
	mu     sync.Mutex
	values []WorkspacePeer
}

func (p *workspaceTestPeers) get() []*WorkspacePeer {
	p.mu.Lock()
	defer p.mu.Unlock()
	values := make([]*WorkspacePeer, 0, len(p.values))
	for _, value := range p.values {
		copy := value
		values = append(values, &copy)
	}
	return values
}

func (p *workspaceTestPeers) change(index int, edit func(*WorkspacePeer)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	edit(&p.values[index])
}

func workspaceOwnerPeerSnapshot(values []*WorkspacePeer) PeerSnapshot {
	return func(yield func(WorkspacePeer) bool) {
		for _, value := range values {
			if !yield(*value) {
				return
			}
		}
	}
}

func bindWorkspacePeerSource(w *Workspace, source func() []*WorkspacePeer) {
	w.peers = func() PeerSnapshot { return workspaceOwnerPeerSnapshot(source()) }
}

func bindWorkspacePhoneSource(w *Workspace, source func(context.Context, string) PhoneBatteryCompletion) {
	w.phone = source
}

func workspaceOwnerCompletion(reply PhoneBatteryReply) PhoneBatteryCompletion {
	return func(context.Context) PhoneBatteryReply { return reply }
}

func workspaceOwnerBatteryCompletion(percent float64, charging bool) PhoneBatteryCompletion {
	return workspaceOwnerCompletion(PhoneBatteryReply{BatteryPresent: true, Level: &percent, Charging: charging})
}

func workspaceOwnerReportedFailure(status string) PhoneBatteryCompletion {
	return workspaceOwnerCompletion(PhoneBatteryReply{Failed: true, ReportedStatus: &status})
}

func batteryFixture() PhoneBatteryReply {
	level := float64(73)
	return PhoneBatteryReply{BatteryPresent: true, Level: &level, Charging: true}
}

func workspaceFixture() (*Workspace, *workspaceTestPeers) {
	peers := &workspaceTestPeers{values: []WorkspacePeer{
		{DiscoveryID: "phone-a", IdentityID: "phone-a", IdentityScope: "app_identity_unverified", Name: "Phone A", RouteIP: "192.0.2.4", DiscoverySession: 1, Reachable: true},
		{DiscoveryID: "phone-b", IdentityID: "phone-b", IdentityScope: "app_identity_unverified", Name: "Phone B", RouteIP: "192.0.2.5", DiscoverySession: 2, Reachable: true},
	}}
	w := NewWorkspace(WorkspacePorts{
		Peers: func() PeerSnapshot { return workspaceOwnerPeerSnapshot(peers.get()) },
		Phone: func(context.Context, string) PhoneBatteryCompletion {
			return workspaceOwnerCompletion(batteryFixture())
		},
		Local: func(context.Context) LocalOllamaObservation {
			return LocalOllamaObservation{Status: "unavailable", Reason: "Local runtime is unreachable.", ObservedAt: time.Now()}
		},
		Audio: func() AudioSnapshot { return AudioSnapshot{Version: 1, Available: true, ObservedAt: time.Now()} },
		Scale: func() ScaleResource {
			return ScaleResource{OperationID: ScaleReadWeightID, Owner: "gateway", Consumer: "windows", Provider: "http_gateway", Readiness: "unknown", Revision: 1, FreshForSeconds: 60, LatestAttempt: ScaleAttempt{Status: "not_requested", Reason: "Configure the scale gateway in IoT settings."}}
		},
	})
	return w, peers
}

func completeWorkspaceCheck(t *testing.T, w *Workspace) ResourceWorkspace {
	t.Helper()
	updates, err := w.Check(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var last ResourceWorkspace
	for view := range updates {
		last = view
	}
	return last
}

type workspaceOwnerSavedScale struct {
	value  ScaleResource
	onRead func()
}

func (s *workspaceOwnerSavedScale) Snapshot() ScaleResource            { return s.value }
func (s *workspaceOwnerSavedScale) Read(context.Context) ScaleResource { s.onRead(); return s.value }

const (
	workspaceBatteryFailedReason       = "Phone sensor request failed; open/update the companion and retry."
	workspaceBatteryTimeoutReason      = "Phone approval/read timed out."
	workspaceBatteryDisconnectedReason = "The checked peer or route disconnected/changed before the response could be associated."
)

func workspaceBatteryState() (*Workspace, WorkspacePeer) {
	at := time.Now().Add(-time.Second)
	peer := WorkspacePeer{DiscoveryID: "phone-a", IdentityID: "claimed-a", IdentityScope: "app_identity_unverified", DiscoverySession: 10, Name: "Phone A", RouteIP: "192.0.2.4", Reachable: true}
	w := &Workspace{
		selected: &peer, epoch: 41, checkID: 9, busy: true, invalidated: true,
		battery:       PhoneBatteryResource{OperationID: PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "observed_supported", Readiness: "available_at_observation", LastSuccess: &BatteryReading{Percent: 73, Charging: true, ObservedAt: at, TargetIP: peer.RouteIP}, LatestAttempt: BatteryAttempt{Status: "pending", Permission: "unknown", Reason: "Waiting for approval.", StartedAt: at, TargetIP: peer.RouteIP}},
		audio:         func() AudioSnapshot { return AudioSnapshot{Version: 1, Available: true} },
		scaleSnapshot: func() ScaleResource { return ScaleResource{OperationID: ScaleReadWeightID} },
		workflow:      &DeviceCheckResult{ID: 8, Status: "pending"},
	}
	return w, peer
}

func TestWorkspaceConstructorStoresPortsWithoutCallingThem(t *testing.T) {
	peerCalls, phoneCalls, localCalls, audioCalls, scaleCalls, emitCalls := 0, 0, 0, 0, 0, 0
	extensions := &workspaceCopySavedExtensions{}
	w := NewWorkspace(WorkspacePorts{
		Peers:      func() PeerSnapshot { peerCalls++; return nil },
		Phone:      func(context.Context, string) PhoneBatteryCompletion { phoneCalls++; return nil },
		Local:      func(context.Context) LocalOllamaObservation { localCalls++; return LocalOllamaObservation{} },
		Audio:      func() AudioSnapshot { audioCalls++; return AudioSnapshot{} },
		Scale:      func() ScaleResource { scaleCalls++; return ScaleResource{} },
		Extensions: extensions,
		Emit:       func(DeviceCheckResult) { emitCalls++ },
	})
	if w == nil || w.peers == nil || w.phone == nil || w.local == nil || w.audio == nil || w.scaleSnapshot == nil || w.emit == nil || w.extensions != extensions {
		t.Fatal("constructor did not retain the supplied composition ports")
	}
	if peerCalls != 0 || phoneCalls != 0 || localCalls != 0 || audioCalls != 0 || scaleCalls != 0 || emitCalls != 0 || extensions.queries != 0 || extensions.reads != 0 || w.selected != nil || w.battery.OperationID != "" || w.workflow != nil || w.busy || w.epoch != 0 || w.cancel != nil {
		t.Fatal("construction acquired a source, started a provider, emitted an event or restored active state")
	}
}
