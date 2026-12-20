package ui

import (
	"math"
	"time"

	"nearmitra-windows-app/protocols/models"
)

// recordChatTransferProgress updates the existing desktop projection only. It
// creates no transport owner, worker, permission, retry or durable history store.
func (hs *HTTPServer) recordChatTransferProgress(progress models.TransferProgress) {
	hs.mu.Lock()
	defer hs.mu.Unlock()
	for i, prior := range hs.transfers {
		if prior.Direction != progress.Direction || prior.PeerID != progress.PeerID || prior.PeerIP != progress.PeerIP {
			continue
		}
		if progress.ID != "" && prior.ID == progress.ID || progress.ID == "" && prior.ID == "" && prior.FileName == progress.FileName {
			hs.transfers[i] = progress
			return
		}
	}
	hs.transfers = append(hs.transfers, progress)
}

// This projection is used only by the synchronous admitted send stack. Provider
// byte/ACK completion is held active until source/socket/archive cleanup and the
// original final history save return; it cannot certify those phases early.
type chatAttachmentProgress struct {
	server   *HTTPServer
	message  models.ChatMessage
	peerName string
	started  bool
	last     models.TransferProgress
}

func (hs *HTTPServer) newChatAttachmentProgress(message models.ChatMessage, peerName string) *chatAttachmentProgress {
	return &chatAttachmentProgress{server: hs, message: message, peerName: peerName}
}

func (p *chatAttachmentProgress) start(message models.ChatMessage) {
	p.message = message
	p.started = true
	p.report(models.TransferProgress{Active: true, FileName: message.FileName, BytesTotal: message.FileSize, StartTime: time.Now(), ETASeconds: -1})
}

func (p *chatAttachmentProgress) report(value models.TransferProgress) {
	value.ID, value.PeerID, value.PeerIP = p.message.ID, p.message.PeerID, p.message.PeerIP
	value.Direction, value.Kind, value.PeerName = "upload", p.message.Kind, p.peerName
	if value.FileName == "" {
		value.FileName = p.message.FileName
	}
	if value.StartTime.IsZero() {
		value.StartTime = p.last.StartTime
	}
	if value.StartTime.IsZero() {
		value.StartTime = time.Now()
	}
	if value.SpeedMBps < 0 || math.IsNaN(value.SpeedMBps) || math.IsInf(value.SpeedMBps, 0) {
		value.SpeedMBps = 0
	}
	if value.Complete {
		value.Active = true
		value.Complete = false
		value.ETASeconds = 0 // Payload sent; original owner and history save still pending.
	} else if value.SpeedMBps > 0 && value.BytesTotal >= value.BytesSent {
		value.ETASeconds = float64(value.BytesTotal-value.BytesSent) / (value.SpeedMBps * 1024 * 1024)
	} else {
		value.ETASeconds = -1
	}
	p.last = value
	p.server.recordChatTransferProgress(value)
}

func (p *chatAttachmentProgress) finish(err error) {
	if !p.started {
		return
	}
	value := p.last
	value.Active = false
	if err == nil {
		value.Complete = true
		value.BytesSent = value.BytesTotal
		value.ETASeconds = 0
		value.Error = ""
	} else {
		value.Complete = false
		value.ETASeconds = -1
		value.Error = "File delivery, cleanup or local saving could not be confirmed. Review saved history before sending again."
	}
	p.server.recordChatTransferProgress(value)
}
