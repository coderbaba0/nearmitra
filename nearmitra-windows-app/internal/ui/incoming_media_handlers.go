package ui

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"

	"nearmitra-windows-app/internal/models"
	"nearmitra-windows-app/internal/transfer"
)

func (hs *HTTPServer) sendIncomingMedia(ctx context.Context, ip string, h map[string]any) error {
	if hs.incomingMediaSend != nil {
		return hs.incomingMediaSend(ctx, ip, h)
	}
	return transfer.SendWebRTCSignalContext(ctx, ip, h)
}
func (hs *HTTPServer) incomingMedia() *incomingMediaManager {
	hs.incomingMediaOnce.Do(func() {
		m := newIncomingMediaManager()
		m.policy = func() models.StreamingSecurityConfig {
			if hs.cfgMgr == nil {
				return models.StreamingSecurityConfig{}
			}
			return hs.cfgMgr.GetStreamingSecurity()
		}
		m.peerCurrent = func(b incomingMediaBinding) bool {
			if hs.discovery == nil {
				return false
			}
			for _, p := range hs.discovery.GetPeers() {
				if p.ID == b.ClaimedID && p.IP == b.PeerIP && p.IsOnline && p.DiscoverySession == b.DiscoverySession && (b.InternetID == "" || p.InternetDeviceID == b.InternetID) {
					return true
				}
			}
			return false
		}
		m.notify = func(b incomingMediaBinding, kind, reason string) {
			_ = hs.sendIncomingMedia(context.Background(), b.PeerIP, map[string]any{"type": kind, "reason": reason})
		}
		hs.mediaAuthorization = m
	})
	return hs.mediaAuthorization
}

func (hs *HTTPServer) incomingMediaBinding(ip string, h models.WireHeader) incomingMediaBinding {
	id := h.SenderID
	if id == "" {
		id = h.ID
	}
	b := incomingMediaBinding{PeerIP: ip, ClaimedID: id, InternetID: h.InternetDeviceID}
	if hs.discovery != nil {
		for _, p := range hs.discovery.GetPeers() {
			if p.ID == id && p.IP == ip && p.IsOnline {
				if b.InternetID != "" && p.InternetDeviceID != "" && b.InternetID != p.InternetDeviceID {
					return b
				}
				b.DiscoverySession = p.DiscoverySession
				if b.InternetID == "" {
					b.InternetID = p.InternetDeviceID
				}
				break
			}
		}
	}
	return b
}

// All offers are consumed here, never exposed as raw legacy stream_offer events.
// An old/stale browser cannot activate media merely by polling signals.
func (hs *HTTPServer) interceptIncomingMedia(ip string, h models.WireHeader) bool {
	if h.Type == "stream_offer" {
		m := hs.incomingMedia()
		if err := m.offer(hs.incomingMediaBinding(ip, h), h); err != nil {
			_ = hs.sendIncomingMedia(context.Background(), ip, map[string]any{"type": "stream_rejected", "reason": incomingMediaOfferError(err)})
		}
		return true
	}
	switch h.Type {
	case "stream_ice", "stream_stopped", "stream_ended", "stream_reset", "stream_rejected":
		owned, forward := hs.incomingMedia().remote(ip, h)
		return owned && !forward
	}
	return false
}

func (hs *HTTPServer) handleIncomingMedia(w http.ResponseWriter, r *http.Request) {
	if !resourceAction(w, r) {
		return
	}
	// The new surface stays local; this is not remote cryptographic identity or
	// application authentication against malicious code running as this user.
	host, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	remote, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !(strings.EqualFold(host, "localhost") || net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()) || net.ParseIP(remote) == nil || !net.ParseIP(remote).IsLoopback() {
		http.Error(w, "Use the local NearMitra approval interface", 403)
		return
	}
	var a incomingMediaAction
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 96*1024))
	d.DisallowUnknownFields()
	if d.Decode(&a) != nil {
		http.Error(w, "Invalid incoming media action", 400)
		return
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		http.Error(w, "Expected one media action", 400)
		return
	}
	if versions := r.Header.Values(incomingMediaEventsHeader); len(versions) != 0 {
		if a.Action != "attach" || len(versions) != 1 || versions[0] != "1" {
			http.Error(w, "Unsupported incoming media event negotiation; use version 1 on attach", 400)
			return
		}
		a.eventVersion = 1
	}
	result, err := hs.incomingMedia().action(a)
	incomingMediaEventHeaders(w, result)
	if err != nil {
		agentJSON(w, 409, map[string]any{"error": err.Error(), "request": result.Request})
		return
	}
	if result.send != nil {
		if err = hs.sendIncomingMedia(result.send.ctx, result.send.ip, result.send.header); err != nil {
			hs.incomingMedia().failRequest(a.RequestID, "Authorized signaling failed; incoming media stopped.")
			agentJSON(w, 502, map[string]any{"error": "Authorized media signaling failed; stop capture."})
			return
		}
	}
	agentJSON(w, 200, result)
}
