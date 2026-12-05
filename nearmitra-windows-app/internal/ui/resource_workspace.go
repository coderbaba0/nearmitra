package ui

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/internal/ai"
	"nearmitra-windows-app/internal/audioipc"
	"nearmitra-windows-app/internal/capabilities"
	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/transfer"
)

var errWorkspaceBusy = errors.New("A device check is already pending; wait for it to finish or cancel")

func newBatteryResource() capabilities.PhoneBatteryResource {
	return capabilities.PhoneBatteryResource{OperationID: capabilities.PhoneBatterySnapshotID, Owner: "phone", Consumer: "windows", Support: "unknown", Readiness: "unknown", LatestAttempt: capabilities.BatteryAttempt{Status: "not_requested", Permission: "unknown", Reason: "No owner-approved snapshot has been requested."}}
}
func unknownWorkspaceOllama() ai.LocalOllamaObservation {
	return ai.LocalOllamaObservation{OperationID: ai.LocalOllamaInferenceID, Owner: "windows", Provider: "ollama", Status: "unknown", Reason: "Local metadata has not been checked."}
}

type resourceWorkspace struct {
	extensions  func() []extensions.CapabilityView
	scale       *workspaceScale
	mu          sync.Mutex
	peers       func() []*models.Peer
	phone       func(context.Context, string) (map[string]interface{}, error)
	local       func(context.Context, models.AIConfig) ai.LocalOllamaObservation
	config      func() models.AIConfig
	audio       func() audioipc.Snapshot
	emit        func(capabilities.DeviceCheckResult)
	selected    *capabilities.WorkspacePeer
	battery     capabilities.PhoneBatteryResource
	ollama      ai.LocalOllamaObservation
	workflow    *capabilities.DeviceCheckResult
	epoch       uint64
	checkID     uint64
	busy        bool
	invalidated bool
	cancel      context.CancelFunc
}

func workspacePeer(p *models.Peer) capabilities.WorkspacePeer {
	identity := p.InternetDeviceID
	if identity == "" || identity == "unknown_device_id" {
		identity = p.ID
	}
	scope := "app_identity_unverified"
	if identity == "" || identity == "unknown_device_id" || net.ParseIP(identity) != nil || strings.HasPrefix(identity, "manual_") {
		identity = ""
		scope = "discovery_session"
	}
	return capabilities.WorkspacePeer{DiscoveryID: p.ID, IdentityID: identity, IdentityScope: scope, DiscoverySession: p.DiscoverySession, Name: p.Name, RouteIP: p.IP, Reachable: p.IsOnline}
}

func (w *resourceWorkspace) initLocked() {
	if w.scale == nil {
		w.scale = newWorkspaceScale()
	}
	if w.battery.OperationID == "" {
		w.battery = newBatteryResource()
		w.ollama = unknownWorkspaceOllama()
	}
}

func (w *resourceWorkspace) refreshLocked(peers []*models.Peer) {
	if w.selected == nil {
		return
	}
	old := *w.selected
	var current *capabilities.WorkspacePeer
	for _, p := range peers {
		candidate := workspacePeer(p)
		if candidate.DiscoveryID == old.DiscoveryID || old.IdentityID != "" && candidate.IdentityID == old.IdentityID {
			current = &candidate
			break
		}
	}
	if current == nil {
		w.selected.Reachable = false
		w.invalidated = true
		if old.IdentityScope == "discovery_session" {
			w.battery.LastSuccess = nil
		}
		return
	}
	changed := current.RouteIP != old.RouteIP || current.DiscoverySession != old.DiscoverySession || current.IdentityID != old.IdentityID
	if changed || !current.Reachable {
		w.invalidated = true
	}
	if current.IdentityID != old.IdentityID || old.IdentityScope == "discovery_session" && (changed || !current.Reachable) {
		w.battery = newBatteryResource()
		w.workflow = nil
		w.epoch++
		if w.cancel != nil {
			w.cancel()
		}
	}
	w.selected = current
}

func (w *resourceWorkspace) selectPeer(id string) error {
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
	var selected *capabilities.WorkspacePeer
	for _, p := range peers {
		candidate := workspacePeer(p)
		if candidate.DiscoveryID == id || candidate.IdentityID != "" && candidate.IdentityID == id {
			selected = &candidate
			break
		}
	}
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

func cloneWorkspace(value capabilities.ResourceWorkspace) capabilities.ResourceWorkspace {
	data, _ := json.Marshal(value)
	var result capabilities.ResourceWorkspace
	_ = json.Unmarshal(data, &result)
	return result
}

func (w *resourceWorkspace) viewLocked() capabilities.ResourceWorkspace {
	w.initLocked()
	battery := w.battery
	battery.Stale = battery.LastSuccess != nil && (w.invalidated || w.selected == nil || !w.selected.Reachable || battery.LatestAttempt.Status != "success" || time.Since(battery.LastSuccess.ObservedAt) > time.Minute)
	if battery.Stale {
		battery.Readiness = "unknown"
	}
	var extensionCapabilities []extensions.CapabilityView
	if w.extensions != nil {
		extensionCapabilities = w.extensions()
	}
	return cloneWorkspace(capabilities.ResourceWorkspace{ExtensionCapabilities: extensionCapabilities, Version: 1, Available: true, ObservedAt: time.Now(), SelectedPeer: w.selected, Battery: battery, Scale: w.scale.snapshot(), Audio: w.audio(), Ollama: w.ollama, Pending: w.busy, Workflow: w.workflow, Reason: "Peer identities and permission reports are application observations, not cryptographic authentication."})
}

// Snapshot reads only desktop state and discovery's existing cache. No provider
// request, phone approval prompt or Ollama probe is initiated by this method.
func (w *resourceWorkspace) snapshot() capabilities.ResourceWorkspace {
	peers := w.peers()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.initLocked()
	w.refreshLocked(peers)
	return w.viewLocked()
}

func (w *resourceWorkspace) check(parent context.Context) (<-chan capabilities.ResourceWorkspace, error) {
	peers := w.peers()
	w.mu.Lock()
	defer w.mu.Unlock()
	w.initLocked()
	w.refreshLocked(peers)
	if w.selected == nil {
		return nil, errors.New("Select a Nearby phone before checking devices")
	}
	if w.busy {
		return nil, errWorkspaceBusy
	}
	w.busy = true
	w.checkID++
	id, epoch, peer := w.checkID, w.epoch, *w.selected
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	w.cancel = cancel
	w.battery.LatestAttempt = capabilities.BatteryAttempt{Status: "pending", Permission: "unknown", Reason: "Waiting for the phone's owner-approved sensor response.", StartedAt: time.Now(), TargetIP: peer.RouteIP}
	w.battery.Readiness = "unknown"
	w.ollama = unknownWorkspaceOllama()
	w.ollama.Reason = "Checking local metadata."
	w.workflow = &capabilities.DeviceCheckResult{ID: id, CheckedPeer: peer, StartedAt: time.Now(), Status: "pending", Reason: "Each resource is checked independently.", Ollama: w.ollama, Battery: w.battery}
	updates := make(chan capabilities.ResourceWorkspace, 4)
	updates <- w.viewLocked()
	go w.runCheck(ctx, cancel, epoch, peer, updates)
	return updates, nil
}

type batteryReply struct {
	data map[string]interface{}
	err  error
}

func (w *resourceWorkspace) runCheck(ctx context.Context, cancel context.CancelFunc, epoch uint64, peer capabilities.WorkspacePeer, updates chan capabilities.ResourceWorkspace) {
	defer cancel()
	defer close(updates)
	local := make(chan ai.LocalOllamaObservation, 1)
	phone := make(chan batteryReply, 1)
	go func() { local <- w.local(ctx, w.config()) }()
	go func() {
		if !peer.Reachable {
			phone <- batteryReply{err: errors.New("disconnected")}
			return
		}
		data, err := w.phone(ctx, peer.RouteIP)
		phone <- batteryReply{data, err}
	}()
	for completed := 0; completed < 2; completed++ {
		var observation *ai.LocalOllamaObservation
		var reply *batteryReply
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

func (w *resourceWorkspace) applyBatteryLocked(ctx context.Context, peer capabilities.WorkspacePeer, reply batteryReply) {
	at := time.Now()
	attempt := &w.battery.LatestAttempt
	attempt.CompletedAt = &at
	attempt.Status = "failed"
	attempt.Permission = "unknown"
	attempt.Reason = "Phone sensor request failed; open/update the companion and retry."
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		attempt.Status = "timeout"
		attempt.Reason = "Phone approval/read timed out."
		return
	}
	if w.selected == nil || !w.selected.Reachable || !peer.Reachable || w.selected.RouteIP != peer.RouteIP || w.selected.DiscoverySession != peer.DiscoverySession {
		attempt.Status = "disconnected"
		attempt.Reason = "The checked peer or route disconnected/changed before the response could be associated."
		return
	}
	if reply.err != nil {
		var telemetry *transfer.TelemetryError
		var network net.Error
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(reply.err, context.DeadlineExceeded), errors.As(reply.err, &network) && network.Timeout():
			attempt.Status = "timeout"
			attempt.Reason = "Phone approval/read timed out."
		case errors.As(reply.err, &telemetry):
			attempt.Status = telemetry.Kind
			if telemetry.Kind == "denied" {
				attempt.Permission = "denied"
				attempt.Reason = "The phone reported that its owner declined sensor sharing."
			} else if telemetry.Kind == "cancelled" {
				attempt.Reason = "The phone reported cancellation of sensor sharing."
			} else if telemetry.Kind == "busy" {
				attempt.Reason = "A sensor request is already pending for this phone."
			}
		}
		return
	}
	battery, ok := reply.data["battery"].(map[string]interface{})
	if !ok {
		return
	}
	level, ok := battery["level"].(float64)
	if !ok || math.IsNaN(level) || math.IsInf(level, 0) || level < 0 || level > 100 || math.Trunc(level) != level {
		attempt.Reason = "The phone returned no valid battery percentage."
		return
	}
	charging, _ := battery["charging"].(bool)
	w.battery.LastSuccess = &capabilities.BatteryReading{Percent: int(level), Charging: charging, ObservedAt: at, TargetIP: peer.RouteIP}
	w.battery.Support = "observed_supported"
	w.battery.Readiness = "available_at_observation"
	w.invalidated = false
	attempt.Status = "success"
	attempt.Permission = "shared_response"
	attempt.Reason = "The phone returned a sensor snapshot; this is not a durable access grant."
}

func (hs *HTTPServer) resourceWorkspace() *resourceWorkspace {
	hs.resourceWorkspaceOnce.Do(func() {
		hs.workspace = &resourceWorkspace{
			peers: func() []*models.Peer {
				if hs.discovery == nil {
					return nil
				}
				return hs.discovery.GetPeers()
			},
			phone: transfer.RequestPhoneTelemetryContext, local: ai.DiscoverLocalOllama,
			config: func() models.AIConfig {
				if hs.cfgMgr == nil {
					return models.AIConfig{}
				}
				return hs.cfgMgr.GetConfig().AIConfig
			},
			audio:      hs.audioState.Snapshot,
			extensions: hs.extensionCenter().Capabilities,
			emit: func(result capabilities.DeviceCheckResult) {
				data, _ := json.Marshal(result)
				hs.AddLog("[DEVICE CHECK] " + string(data))
			},
		}
	})
	return hs.workspace
}
