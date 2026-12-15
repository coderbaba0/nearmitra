package ui

import (
	"context"
	"encoding/json"
	"net"
	"strings"

	"nearmitra-windows-app/core/resource"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/capabilities"
	"nearmitra-windows-app/transports/lan/transfer"
)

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

// The caller supplies the copied batch from discovery's cache. Each visit starts
// afresh and projects only consumed values; acquisition never runs under the
// Workspace lock or inside this visitor.
func workspacePeerSnapshot(peers []*models.Peer) resource.PeerSnapshot {
	return func(visit func(resource.WorkspacePeer) bool) {
		for _, peer := range peers {
			if !visit(workspacePeer(peer)) {
				return
			}
		}
	}
}

func (hs *HTTPServer) resourceWorkspace() *resource.Workspace {
	hs.resourceWorkspaceOnce.Do(func() {
		hs.workspace = resource.NewWorkspace(hs.workspacePorts())
	})
	return hs.workspace
}

// workspacePorts supplies the existing provider and cached-source adapters.
// Binding callbacks performs no peer, phone, audio, scale or model probe.
func (hs *HTTPServer) workspacePorts() resource.WorkspacePorts {
	if hs.resourceMode {
		return hs.resourceOnlyPorts()
	}
	return resource.WorkspacePorts{
		Peers: func() resource.PeerSnapshot {
			if hs.discovery == nil {
				return nil
			}
			return workspacePeerSnapshot(hs.discovery.GetPeers())
		},
		Phone: workspacePhoneProvider(transfer.RequestPhoneTelemetryContext),
		Local: func(ctx context.Context) ai.LocalOllamaObservation {
			cfg := models.AIConfig{}
			if hs.cfgMgr != nil {
				cfg = hs.cfgMgr.GetConfig().AIConfig
			}
			return ai.DiscoverLocalOllama(ctx, cfg)
		},
		Audio:      hs.audioObservation,
		Scale:      func() capabilities.ScaleResource { return hs.resourceScale().snapshot() },
		Extensions: hs.extensionCenter(),
		Emit: func(result capabilities.DeviceCheckResult) {
			data, _ := json.Marshal(result)
			hs.AddLog("[DEVICE CHECK] " + string(data))
		},
	}
}
