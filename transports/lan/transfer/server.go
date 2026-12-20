// Package transfer implements the TCP port 43889 socket server and client for files, chat, and streaming.
package transfer

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/providers/ai"
	"nearmitra-windows-app/providers/calling"
	"nearmitra-windows-app/transports/lan/network"
)

// TransferCallbacks defines event hooks for incoming TCP events.
type TransferCallbacks struct {
	OnIncomingMessage  func(msg models.ChatMessage) error
	OnIncomingReaction func(targetMsgID string, reaction string, peerID string)
	OnTypingStatus     func(peerID string, isTyping bool)
	OnTransferProgress func(progress models.TransferProgress)
	OnAIRequest        func(prompt string, senderID string, senderName string, conn net.Conn)
	OnCallInvite       func(senderID string, senderName string, isVideo bool)
	OnCctvControl      func(action string, senderID string)
	OnStreamSignal     func(peerIP string, header models.WireHeader)
}

// TransferServer runs the inbound TCP server on port 43889.
type TransferServer struct {
	listener         net.Listener
	callbacks        TransferCallbacks
	mu               sync.RWMutex
	running          bool
	run              *transferRun
	connections      map[net.Conn]*transferRun
	limits           transferLimits
	runtimePorts     *transferPorts
	controlPorts     *outgoingControlPorts
	runtimeManaged   bool
	outgoingControls int
	controlFault     bool
	fileControls     map[string]*fileTransferControl // Exact existing owners; not a second transport.
}

var (
	serverInstance *TransferServer
	serverOnce     sync.Once
)

// GetServer returns the singleton TransferServer.
func GetServer() *TransferServer {
	serverOnce.Do(func() {
		serverInstance = &TransferServer{}
	})
	return serverInstance
}

// SetCallbacks configures event listeners for the transfer server.
func (ts *TransferServer) SetCallbacks(cb TransferCallbacks) {
	ts.mu.Lock()
	ts.callbacks = cb
	ts.mu.Unlock()
}

func (ts *TransferServer) handleConnection(conn net.Conn) {
	ts.handleConnectionContext(context.Background(), conn)
}

func (ts *TransferServer) handleConnectionContext(parent context.Context, conn net.Conn) {
	ts.handleConnectionObserved(parent, conn, nil, transferPorts{})
}
func (ts *TransferServer) handleConnectionObserved(parent context.Context, conn net.Conn, observe func(models.WireHeader, string), ports transferPorts) {
	var fileControl *fileTransferControl
	defer func() {
		closeErr := conn.Close()
		if fileControl != nil {
			fileControl.finish(closeErr)
		}
	}()
	if parent.Err() != nil {
		return
	}
	limits := ts.ingressLimits()
	_ = conn.SetReadDeadline(time.Now().Add(limits.headerTimeout))
	transportReader := &transferReader{conn: conn}
	reader := bufio.NewReader(transportReader)
	line, err := readTransferHeaderLimit(reader, limits.headerBytes)
	if err != nil || parent.Err() != nil {
		return
	}
	_ = conn.SetReadDeadline(time.Time{})
	_ = conn.SetWriteDeadline(time.Now().Add(limits.writeTimeout))

	var header models.WireHeader
	if err := json.Unmarshal(line, &header); err != nil {
		log.Printf("[TransferServer] Invalid JSON header from %s (payload omitted)", conn.RemoteAddr())
		return
	}
	if parent.Err() != nil {
		return
	}

	// Keep socket-derived route evidence; header fields are untrusted payloads.
	log.Printf("[TransferServer] Incoming TCP packet from %s: operation=header_receive result=decoded", conn.RemoteAddr())

	ts.mu.RLock()
	cb := ts.callbacks
	ts.mu.RUnlock()

	senderID := header.SenderID
	if senderID == "" {
		senderID = header.ID
	}
	senderName := header.Sender
	if senderName == "" {
		senderName = header.Name
	}

	peerIP, _, err := net.SplitHostPort(conn.RemoteAddr().String())
	if err != nil {
		peerIP = conn.RemoteAddr().String()
	}
	if senderID == "" {
		senderID = peerIP
	}

	if observe != nil {
		observe(header, peerIP)
	} else {
		// Always ensure peer is registered in discovery upon direct TCP connection
		if peerIP != "" && senderID != "" {
			avatarEmoji := header.AvatarEmoji
			if avatarEmoji == "" {
				avatarEmoji = header.Emoji
			}
			if avatarEmoji == "" {
				avatarEmoji = header.Avatar
			}
			network.GetDiscovery().RegisterPeer(senderID, senderName, peerIP, models.TransferPort, header.AIHost, avatarEmoji)
			network.GetDiscovery().SetPeerIdentity(senderID, header.InternetDeviceID, header.SupportsDeliveryAck)
		}

	}

	if parent.Err() != nil {
		return
	}
	switch header.Type {
	case "hello":
		// Respond with hello handshake to confirm presence & device identity
		cfg := config.Get().GetConfig()
		resp := models.WireHeader{
			Type:                "hello",
			SupportsDeliveryAck: true,
			InternetDeviceID:    cfg.DeviceID,
			Sender:              cfg.DeviceName,
			SenderID:            cfg.DeviceID,
			ID:                  cfg.DeviceID,
			Name:                cfg.DeviceName,
			AvatarEmoji:         cfg.AvatarEmoji,
			Emoji:               cfg.AvatarEmoji,
			Avatar:              cfg.AvatarEmoji,
		}
		respData, _ := json.Marshal(resp)
		_, _ = conn.Write(append(respData, '\n'))

	case "chat", "text":
		text := header.Message
		if text == "" {
			text = header.Text
		}
		msgID := header.MsgID
		if msgID == "" {
			msgID = header.TargetMsgID
		}
		if msgID == "" {
			msgID = fmt.Sprintf("msg_%d", time.Now().UnixNano())
		}
		if text != "" && cb.OnIncomingMessage != nil {
			storeErr := cb.OnIncomingMessage(models.ChatMessage{
				ID:     msgID,
				PeerID: senderID,
				PeerIP: peerIP,
				Sender: senderName,
				Text:   text,
				Mine:   false,
				At:     time.Now(),
				Kind:   "text",
				IsAi:   header.AIHost,
				Status: "Delivered", ReplyToID: header.ReplyToID, ReplyToSender: header.ReplyToSender, ReplyToText: header.ReplyToText, IsForwarded: header.IsForwarded,
			})
			if parent.Err() != nil {
				return
			}
			ts.writeDeliveryAck(conn, header, storeErr)
		}

	case "reaction":
		targetID := header.TargetMsgID
		if targetID == "" {
			targetID = header.MsgID
		}
		if cb.OnIncomingReaction != nil {
			cb.OnIncomingReaction(targetID, header.Reaction, senderID)
		}

	case "typing":
		isTyping := header.IsTyping || header.Message == "true"
		if cb.OnTypingStatus != nil {
			cb.OnTypingStatus(senderID, isTyping)
			if parent.Err() != nil {
				return
			}
			if peerIP != "" && peerIP != senderID {
				cb.OnTypingStatus(peerIP, isTyping)
			}
		}

	case "file", "folder":
		transportReader.idle = limits.fileIdleTimeout
		fileContext := parent
		receiveHeader := header // Keep the legacy ACK's original MsgID unchanged.
		if owned, ok := conn.(*ownedTransferConn); ok && owned.run != nil {
			if receiveHeader.MsgID == "" {
				receiveHeader.MsgID = fmt.Sprintf("msg_file_%d", time.Now().UnixNano())
			}
			var controlErr error
			fileContext, fileControl, controlErr = ts.beginIncomingFileControl(parent, owned, receiveHeader.MsgID, senderID, peerIP)
			if controlErr != nil {
				return
			}
		}
		receiveErr := ts.receiveFileStreamContext(fileContext, reader, receiveHeader, cb, senderID, senderName, peerIP)
		if parent.Err() != nil || fileContext.Err() != nil {
			return // A stopped run must not send a successful delivery ACK.
		}
		if receiveErr == nil {
			log.Printf("[NearbyRoute] transport=tcp operation=file_receive local=%s remote=%s result=saved", conn.LocalAddr(), conn.RemoteAddr())
		}
		ts.writeDeliveryAck(conn, header, receiveErr)

	case "ai_request", "ai_prompt", "ai_req", "ai_chat":
		cfg := config.Get().GetConfig()
		allowed, reason := ai.SharedAccess(cfg.AIConfig, senderID, header.InternetDeviceID, peerIP)
		reply := map[string]interface{}{"type": "ai_response", "sender": cfg.DeviceName + " AI", "sender_id": cfg.DeviceID, "done": true}
		if !allowed {
			reply["status"] = "disabled"
			reply["error_code"] = "ai_disabled"
			reply["reply"] = reason
			reply["message"] = reason
			_ = json.NewEncoder(conn).Encode(reply)
			return
		}
		prompt := header.Prompt
		if prompt == "" {
			prompt = header.Message
		}
		if prompt == "" {
			prompt = header.Text
		}
		if strings.TrimSpace(prompt) == "" {
			reply["status"] = "error"
			reply["error"] = "Prompt is empty"
			_ = json.NewEncoder(conn).Encode(reply)
			return
		}
		if cb.OnAIRequest != nil {
			cb.OnAIRequest(prompt, senderID, senderName, conn)
			return
		}
		ctx, cancel := context.WithTimeout(parent, 5*time.Minute)
		defer cancel()
		encoder := json.NewEncoder(conn)
		var outputMu sync.Mutex
		send := func(packet map[string]interface{}) error {
			outputMu.Lock()
			defer outputMu.Unlock()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			_ = conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
			return encoder.Encode(packet)
		}
		stopChildren := startTransferAIChildren(ctx, cancel, conn, send, ports.loadingInterval)
		defer stopChildren()
		stream := ports.stream
		if stream == nil {
			stream = ai.Get().StreamSharedResponse
		}

		err := stream(ctx, prompt, func(delta string) error {
			// Re-check revocations during a long answer, before sending another token.
			current := config.Get().GetConfig().AIConfig
			if ok, why := ai.SharedAccess(current, senderID, header.InternetDeviceID, peerIP); !ok {
				return fmt.Errorf("%s", why)
			}
			return send(map[string]interface{}{"type": "ai_stream", "sender": cfg.DeviceName + " AI", "sender_id": cfg.DeviceID, "reply": delta, "done": false, "status": "streaming", "provider": cfg.AIConfig.Provider})
		})
		reply["reply"] = ""
		if err != nil {
			reply["status"] = "error"
			reply["error"] = "Host AI request did not complete."
		} else {
			reply["status"] = "done"
		}
		_ = send(reply)

	case "call_invite", "call_accepted", "call_declined", "call_ended", "call_video_toggle":
		kind := header.Type
		if kind == "call_invite" {
			switch header.CallAction {
			case "end":
				kind = "call_ended"
			case "decline":
				kind = "call_declined"
			case "accept", "answer":
				kind = "call_accepted"
			}
		}
		if kind == "call_invite" {
			video := header.IsVideo || header.CallType == "video"
			if !calling.GetCall().SetIncomingContext(parent, peerIP, senderName, video) {
				_ = calling.SendControlContext(parent, peerIP, "call_declined")
				return
			}
			if parent.Err() != nil {
				return
			}
			if cb.OnCallInvite != nil {
				cb.OnCallInvite(senderID, senderName, video)
			}
		} else if kind != "call_video_toggle" {
			if !calling.GetCall().ApplyRemoteContext(parent, kind, peerIP) {
				return
			}
		}
		header.Type = kind
		if parent.Err() != nil {
			return
		}
		if cb.OnStreamSignal != nil {
			cb.OnStreamSignal(peerIP, header)
		}

	case "cctv_ctrl":
		if cb.OnCctvControl != nil {
			cb.OnCctvControl(header.CctvAction, senderID)
		}
		if parent.Err() != nil {
			return
		}
		if cb.OnStreamSignal != nil {
			cb.OnStreamSignal(peerIP, header)
		}

	case "wireless_audio_pending", "wireless_audio_request", "wireless_audio_offer", "wireless_audio_answer", "wireless_audio_ice", "wireless_audio_stop", "wireless_audio_reject":
		if cb.OnStreamSignal != nil {
			cb.OnStreamSignal(peerIP, header)
		}

	case "stream_offer", "stream_answer", "stream_ice", "stream_control", "stream_rejected", "stream_stopped", "webrtc_offer", "webrtc_answer", "webrtc_ice":
		if cb.OnStreamSignal != nil {
			cb.OnStreamSignal(peerIP, header)
		}
	}
}

func (ts *TransferServer) writeDeliveryAck(conn net.Conn, header models.WireHeader, err error) {
	if !header.RequireAck {
		return
	}
	_ = conn.SetWriteDeadline(time.Now().Add(ts.ingressLimits().writeTimeout))
	reply := models.WireHeader{Type: "delivery_ack", MsgID: header.MsgID, Status: "delivered"}
	if err != nil {
		reply.Status = "failed"
		reply.Error = err.Error()
	}
	_ = json.NewEncoder(conn).Encode(reply)
}

func (ts *TransferServer) receiveFileStream(reader *bufio.Reader, header models.WireHeader, cb TransferCallbacks, senderID, senderName, peerIP string) error {
	return ts.receiveFileStreamContext(context.Background(), reader, header, cb, senderID, senderName, peerIP)
}

func (ts *TransferServer) receiveFileStreamContext(ctx context.Context, reader *bufio.Reader, header models.WireHeader, cb TransferCallbacks, senderID, senderName, peerIP string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	started := time.Now()
	id := header.MsgID
	if id == "" {
		id = fmt.Sprintf("msg_file_%d", time.Now().UnixNano())
	}
	kind := "file"
	if header.Folder || header.Type == "folder" {
		kind = "folder"
	}
	progress := models.TransferProgress{ID: id, PeerID: senderID, PeerIP: peerIP, Kind: kind, Active: true, Direction: "download", PeerName: senderName, FileName: header.Name, BytesTotal: header.Size, StartTime: started, ETASeconds: -1}
	report := func() {
		if cb.OnTransferProgress != nil {
			cb.OnTransferProgress(progress)
		}
	}
	report()
	lastReport := started
	tracked := &progressReader{Reader: reader, OnRead: func(received int64) {
		progress.BytesSent = received
		seconds := time.Since(started).Seconds()
		if seconds > 0 {
			progress.SpeedMBps = float64(received) / (1024 * 1024) / seconds
		}
		if progress.SpeedMBps > 0 {
			progress.ETASeconds = float64(header.Size-received) / (progress.SpeedMBps * 1024 * 1024)
		}
		if time.Since(lastReport) >= 100*time.Millisecond || received == header.Size {
			report()
			lastReport = time.Now()
		}
	}}
	var path string
	err := ctx.Err()
	if err == nil {
		path, err = StoreReceivedFileContext(ctx, config.Get().GetConfig().SaveDirectory, header.Name, header.Folder || header.Type == "folder", tracked, header.Size)
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		log.Println("[TransferServer] operation=file_receive result=failed (details omitted)")
		if cb.OnTransferProgress != nil {
			progress.Active = false
			progress.Error = err.Error()
			report()
		}
		return err
	}
	if cb.OnIncomingMessage == nil {
		progress.Active = false
		progress.Error = "message storage is unavailable"
		report()
		return fmt.Errorf("message storage is unavailable")
	}
	err = cb.OnIncomingMessage(models.ChatMessage{ID: id, PeerID: senderID, PeerIP: peerIP, Sender: senderName,
		Mine: false, At: time.Now(), Kind: kind, FileName: header.Name, FileSize: header.Size, FilePath: path, Status: "Delivered", ReplyToID: header.ReplyToID, ReplyToSender: header.ReplyToSender, ReplyToText: header.ReplyToText, IsForwarded: header.IsForwarded})
	if err == nil {
		// The callback may already have committed history. Cancellation cannot
		// undo that work, but must not be projected as completed delivery.
		err = ctx.Err()
	}
	progress.Active = false
	if err == nil {
		progress.Complete = true
		progress.BytesSent = header.Size
		progress.ETASeconds = 0
	} else {
		progress.Error = err.Error()
	}
	report()
	return err
}

type progressReader struct {
	io.Reader
	received int64
	OnRead   func(int64)
}

func (r *progressReader) Read(buffer []byte) (int, error) {
	n, err := r.Reader.Read(buffer)
	r.received += int64(n)
	if n > 0 && r.OnRead != nil {
		r.OnRead(r.received)
	}
	return n, err
}
