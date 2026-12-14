package resource

import (
	"context"
	"errors"
	"sync"
	"time"
)

// WorkspacePorts binds the existing cached sources and explicit check providers.
// Construction stores these callbacks without reading sources or starting work.
// Required callbacks are supplied by composition; Extensions and Emit are optional.
type WorkspacePorts struct {
	Peers      func() PeerSnapshot
	Phone      func(context.Context, string) PhoneBatteryCompletion
	Local      func(context.Context) LocalOllamaObservation
	Audio      func() AudioSnapshot
	Scale      func() ScaleResource
	Extensions SnapshotQuery
	Emit       func(DeviceCheckResult)
}

// NewWorkspace creates the sole owner of selection and the existing check state.
// It does not create providers, acquire snapshots or restore an active session.
func NewWorkspace(ports WorkspacePorts) *Workspace {
	return &Workspace{
		peers: ports.Peers, phone: ports.Phone, local: ports.Local,
		audio: ports.Audio, scaleSnapshot: ports.Scale,
		extensions: ports.Extensions, emit: ports.Emit,
	}
}

var ErrWorkspaceBusy = errors.New("A device check is already pending; wait for it to finish or cancel")

func newBatteryResource() PhoneBatteryResource {
	return PhoneBatteryResource{OperationID: PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "unknown", Readiness: "unknown", LatestAttempt: BatteryAttempt{Status: "not_requested", Permission: "unknown", Reason: "No owner-approved snapshot has been requested."}}
}
func unknownWorkspaceOllama() LocalOllamaObservation {
	return LocalOllamaObservation{OperationID: LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Status: "unknown", Reason: "Local metadata has not been checked."}
}

type Workspace struct {
	extensions SnapshotQuery
	// Required composition port: saved scale state only, never a gateway read.
	scaleSnapshot func() ScaleResource
	mu            sync.Mutex
	peers         func() PeerSnapshot
	phone         func(context.Context, string) PhoneBatteryCompletion
	local         func(context.Context) LocalOllamaObservation
	audio         func() AudioSnapshot
	emit          func(DeviceCheckResult)
	selected      *WorkspacePeer
	battery       PhoneBatteryResource
	ollama        LocalOllamaObservation
	workflow      *DeviceCheckResult
	epoch         uint64
	checkID       uint64
	busy          bool
	invalidated   bool
	cancel        context.CancelFunc
}

func (w *Workspace) initLocked() {
	if w.battery.OperationID == "" {
		w.battery = newBatteryResource()
		w.ollama = unknownWorkspaceOllama()
	}
}

func (w *Workspace) refreshLocked(peers PeerSnapshot) {
	if w.selected == nil {
		return
	}
	old := *w.selected
	var current *WorkspacePeer
	peers.Visit(func(candidate WorkspacePeer) bool {
		if candidate.DiscoveryID == old.DiscoveryID || old.IdentityID != "" && candidate.IdentityID == old.IdentityID {
			// Retain only the match. Taking the parameter's address makes every
			// visited candidate escape, even though it is otherwise discarded.
			matched := candidate
			current = &matched
			return false
		}
		return true
	})
	change := ReconcileWorkspaceSelection(&old, current)
	if change.Invalidate {
		w.invalidated = true
	}
	if change.ClearLastSuccess {
		w.battery.LastSuccess = nil
	}
	if change.ResetCheck {
		w.battery = newBatteryResource()
		w.workflow = nil
		w.epoch++
		if w.cancel != nil {
			w.cancel()
		}
	}
	w.selected = change.Selected
}

func (w *Workspace) SelectPeer(id string) error {
	if id == "" {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.cancel != nil {
			w.cancel()
		}
		w.epoch++
		w.selected = nil
		w.battery = newBatteryResource()
		w.workflow = nil
		w.invalidated = false
		return nil
	}
	peers := w.peers()
	var selected *WorkspacePeer
	peers.Visit(func(candidate WorkspacePeer) bool {
		if candidate.DiscoveryID == id || candidate.IdentityID != "" && candidate.IdentityID == id {
			matched := candidate
			selected = &matched
			return false
		}
		return true
	})
	if selected == nil {
		return errors.New("Select a discovered Nearby peer")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.initLocked()
	if w.selected != nil && w.selected.DiscoveryID == selected.DiscoveryID {
		w.refreshLocked(peers)
		return nil
	}
	if w.cancel != nil {
		w.cancel()
	}
	w.epoch++
	w.selected = selected
	w.battery = newBatteryResource()
	w.workflow = nil
	w.invalidated = false
	return nil
}

func cloneWorkspace(value ResourceWorkspace) ResourceWorkspace {
	return CloneWorkspace(value)
}

func (w *Workspace) viewLocked() ResourceWorkspace {
	w.initLocked()
	battery := w.battery
	battery.Stale = battery.LastSuccess != nil && (w.invalidated || w.selected == nil || !w.selected.Reachable || battery.LatestAttempt.Status != "success" || time.Since(battery.LastSuccess.ObservedAt) > time.Minute)
	if battery.Stale {
		battery.Readiness = "unknown"
	}
	var extensionCapabilities []CapabilityView
	if w.extensions != nil {
		extensionCapabilities = w.extensions.Capabilities()
	}
	return cloneWorkspace(ResourceWorkspace{ExtensionCapabilities: extensionCapabilities, Version: 1, Available: true, ObservedAt: time.Now(), SelectedPeer: w.selected, Battery: battery, Scale: w.scaleSnapshot(), Audio: w.audio(), Ollama: w.ollama, Pending: w.busy, Workflow: w.workflow, Reason: "Peer identities and permission reports are application observations, not cryptographic authentication."})
}

// Snapshot reads only desktop state and discovery's existing cache. No provider
// request, phone approval prompt or Ollama probe is initiated by this method.
func (w *Workspace) Snapshot() ResourceWorkspace {
	peers := w.peers()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.initLocked()
	w.refreshLocked(peers)
	return w.viewLocked()
}

func (w *Workspace) Check(parent context.Context) (<-chan ResourceWorkspace, error) {
	peers := w.peers()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.initLocked()
	w.refreshLocked(peers)
	if w.selected == nil {
		return nil, errors.New("Select a Nearby phone before checking devices")
	}
	if w.busy {
		return nil, ErrWorkspaceBusy
	}
	w.busy = true
	w.checkID++
	id, epoch, peer := w.checkID, w.epoch, *w.selected
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	w.cancel = cancel
	w.battery.LatestAttempt = BatteryAttempt{Status: "pending", Permission: "unknown", Reason: "Waiting for the phone's owner-approved sensor response.", StartedAt: time.Now(), TargetIP: peer.RouteIP}
	w.battery.Readiness = "unknown"
	w.ollama = unknownWorkspaceOllama()
	w.ollama.Reason = "Checking local metadata."
	w.workflow = &DeviceCheckResult{ID: id, CheckedPeer: peer, StartedAt: time.Now(), Status: "pending", Reason: "Each resource is checked independently.", Ollama: w.ollama, Battery: w.battery}
	updates := make(chan ResourceWorkspace, 4)
	updates <- w.viewLocked()
	go w.runCheck(ctx, cancel, epoch, peer, updates)
	return updates, nil
}

func (w *Workspace) runCheck(ctx context.Context, cancel context.CancelFunc, epoch uint64, peer WorkspacePeer, updates chan ResourceWorkspace) {
	defer cancel()
	defer close(updates)
	local := make(chan LocalOllamaObservation, 1)
	phone := make(chan PhoneBatteryCompletion, 1)
	go func() { local <- w.local(ctx) }()
	go func() {
		if !peer.Reachable {
			phone <- nil
			return
		}
		phone <- w.phone(ctx, peer.RouteIP)
	}()
	for completed := 0; completed < 2; completed++ {
		var observation *LocalOllamaObservation
		var reply *PhoneBatteryCompletion
		select {
		case value := <-local:
			observation = &value
		case value := <-phone:
			reply = &value
		}
		peers := w.peers()
		w.mu.Lock()
		w.refreshLocked(peers)
		if w.epoch == epoch && ctx.Err() != context.Canceled {
			if observation != nil {
				w.ollama = *observation
				w.workflow.Ollama = *observation
			}
			if reply != nil {
				w.applyBatteryLocked(ctx, peer, *reply)
				w.workflow.Battery = w.battery
			}
			updates <- w.viewLocked()
		}
		w.mu.Unlock()
	}
	w.mu.Lock()
	w.busy = false
	if w.epoch == epoch {
		at := time.Now()
		w.workflow.CompletedAt = &at
		w.workflow.Status = "complete"
		w.workflow.Reason = "Device checks finished; inspect each resource outcome independently."
		if ctx.Err() == context.Canceled {
			w.workflow.Status = "cancelled"
			w.workflow.Reason = "The Windows check was cancelled; unfinished resource checks were discarded."
			if w.battery.LatestAttempt.Status == "pending" {
				w.battery.LatestAttempt.Status = "cancelled"
				w.battery.LatestAttempt.Permission = "unknown"
				w.battery.LatestAttempt.Reason = "The Windows wait was cancelled; no new phone reading was accepted."
				w.battery.LatestAttempt.CompletedAt = &at
			}
			if w.ollama.Status == "unknown" {
				w.ollama.Reason = "The check was cancelled before local readiness was established."
				w.workflow.Ollama = w.ollama
			}
		}
		w.workflow.Battery = w.viewLocked().Battery
		updates <- w.viewLocked()
		if w.emit != nil {
			w.emit(*w.workflow)
		}
	}
	w.mu.Unlock()
}

// PeersSnapshot acquires the same cached peer batch used by existing consumers.
// Acquisition runs without the Workspace mutex; iteration retains its producer's
// ordering and lazy projection semantics and initiates no provider operation.
func (w *Workspace) PeersSnapshot() PeerSnapshot { return w.peers() }

func (w *Workspace) applyBatteryLocked(ctx context.Context, peer WorkspacePeer, reply PhoneBatteryCompletion) {
	at := time.Now()
	change := CompleteWorkspaceBattery(w.battery, w.selected, peer, reply, ctx, at)
	w.battery = change.Battery
	if change.ClearInvalidated {
		w.invalidated = false
	}
}

// CompleteWorkspaceBattery interprets an already-returned phone completion only
// after the existing deadline and route/session checks. It creates no owner or
// provider request; the caller supplies its current context and completion time.
func CompleteWorkspaceBattery(previous PhoneBatteryResource, selected *WorkspacePeer, checked WorkspacePeer, completion PhoneBatteryCompletion, ctx context.Context, at time.Time) BatteryCheckChange {
	deadline := errors.Is(ctx.Err(), context.DeadlineExceeded)
	var facts PhoneBatteryReply
	if !deadline && BatteryReplyMatchesSelection(selected, checked) && completion != nil {
		facts = completion(ctx)
	}
	return ApplyWorkspaceBatteryOutcome(previous, selected, checked, facts, deadline, at)
}
