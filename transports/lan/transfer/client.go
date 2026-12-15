package transfer

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/transports/lan/network"
)

// SendTextMessage transmits chat text over TCP port 43889 to peer.
func SendTextMessage(targetIP, msgID, text string, metadata ...models.ChatMessage) error {
	return SendTextMessageContext(context.Background(), targetIP, msgID, text, metadata...)
}
func SendTextMessageContext(ctx context.Context, targetIP, msgID, text string, metadata ...models.ChatMessage) error {
	return GetServer().sendText(ctx, targetIP, msgID, text, metadata...)
}

// SendReaction transmits emoji reaction (👍, ❤️, 👎, 🤔, 😂) to peer.
func SendReaction(targetIP string, targetMsgID string, emoji string) error {
	return SendReactionContext(context.Background(), targetIP, targetMsgID, emoji)
}

func SendReactionContext(ctx context.Context, targetIP string, targetMsgID string, emoji string) error {
	header := models.WireHeader{
		Type:        "reaction",
		Reaction:    emoji,
		TargetMsgID: targetMsgID,
		MsgID:       targetMsgID,
	}
	return GetServer().sendControlHeader(ctx, targetIP, header)
}

// SendTypingStatus notifies peer whether user is typing.
func SendTypingStatus(targetIP string, isTyping bool) error {
	return SendTypingStatusContext(context.Background(), targetIP, isTyping)
}

func SendTypingStatusContext(ctx context.Context, targetIP string, isTyping bool) error {
	val := "false"
	if isTyping {
		val = "true"
	}
	header := models.WireHeader{
		Type:     "typing",
		IsTyping: isTyping,
		Message:  val,
	}
	return GetServer().sendControlHeader(ctx, targetIP, header)
}

// SendWebRTCSignal sends WebRTC stream negotiation payloads (stream_offer, stream_answer, stream_ice, stream_control) over TCP 43889.
func SendWebRTCSignal(targetIP string, payload map[string]interface{}) error {
	return SendWebRTCSignalContext(context.Background(), targetIP, payload)
}

// SendWebRTCSignalContext reuses the existing wire transport, with cancellation
// for an owner-authorized incoming Windows session. It adds no protocol or trust.
func SendWebRTCSignalContext(ctx context.Context, targetIP string, payload map[string]interface{}) error {
	return GetServer().sendSignal(ctx, targetIP, payload)
}

// SendCctvCommand sends remote camera control actions (torch, flip, mute) in Flutter StreamHub & NearMitra format.
func SendCctvCommand(targetIP string, action string, value interface{}) error {
	return SendCctvCommandContext(context.Background(), targetIP, action, value)
}

func SendCctvCommandContext(ctx context.Context, targetIP string, action string, value interface{}) error {

	// Normalize action for Flutter StreamHub
	flutterAction := action
	var boolVal interface{} = value

	if action == "torch_on" {
		flutterAction = "toggle_torch"
		boolVal = true
	} else if action == "torch_off" {
		flutterAction = "toggle_torch"
		boolVal = false
	} else if action == "flip_camera" || action == "flip" {
		flutterAction = "switch_camera"
	} else if action == "mute_mic" {
		flutterAction = "toggle_mic"
		boolVal = true
	} else if action == "unmute_mic" {
		flutterAction = "toggle_mic"
		boolVal = false
	}

	payload := map[string]interface{}{
		"type":        "stream_control",
		"action":      flutterAction,
		"cctv_action": action,
	}
	if boolVal != nil {
		payload["value"] = boolVal
	}

	return SendWebRTCSignalContext(ctx, targetIP, payload)
}

// SendFile streams a local file to remote peer with live progress updates.
func SendFile(targetIP, filePath string, onProgress func(models.TransferProgress), metadata ...models.ChatMessage) error {
	return SendFileContext(context.Background(), targetIP, filePath, onProgress, metadata...)
}
func SendFileContext(ctx context.Context, targetIP, filePath string, onProgress func(models.TransferProgress), metadata ...models.ChatMessage) error {
	return GetServer().sendFile(ctx, targetIP, filePath, onProgress, metadata...)
}

// SendFolder archives a folder to an owned temporary ZIP and streams it.
func SendFolder(targetIP, folderPath string, onProgress func(models.TransferProgress), metadata ...models.ChatMessage) error {
	return SendFolderContext(context.Background(), targetIP, folderPath, onProgress, metadata...)
}
func SendFolderContext(ctx context.Context, targetIP, folderPath string, onProgress func(models.TransferProgress), metadata ...models.ChatMessage) error {
	return GetServer().sendFolder(ctx, targetIP, folderPath, onProgress, metadata...)
}

// Own the temporary namespace until the consumer returns. The wire filename
// stays independent of this path, and no consumer sees an unfinished archive.
func withFolderArchive(folderPath string, archive func(string, string) error, consume func(string) error) (err error) {
	return withFolderArchiveCleanup(folderPath, archive, consume, os.RemoveAll)
}

func withFolderArchiveCleanup(folderPath string, archive func(string, string) error, consume func(string) error, remove func(string) error) (err error) {
	dir, err := os.MkdirTemp("", "nearmitra-folder-*")
	if err != nil {
		return err
	}
	defer func() {
		if cleanupErr := remove(dir); cleanupErr != nil {
			err = errors.Join(err, &archiveCleanupError{cause: cleanupErr})
		}
	}()
	tempZip := filepath.Join(dir, filepath.Base(folderPath)+".zip")
	if err := archive(folderPath, tempZip); err != nil {
		return err
	}
	return consume(tempZip)
}

func sendFolderArchive(targetIP, folderPath, tempZip string, onProgress func(models.TransferProgress), metadata ...models.ChatMessage) error {
	return GetServer().sendArchived(context.Background(), targetIP, folderPath, tempZip, onProgress, metadata...)
}

func sendJSONHeaderOnly(targetIP string, header models.WireHeader) (err error) {
	ts := GetServer()
	op, err := ts.beginDataSend(context.Background())
	if err != nil {
		return err
	}
	defer op.finishData(&err)
	if err = op.check(); err != nil {
		return err
	}
	_, id := op.identity()
	if err = op.prepareDelivery(&header, targetIP, id); err != nil {
		return err
	}
	return op.withConn(targetIP, 3*time.Second, func(conn net.Conn) error {
		if err := op.sendHeader(conn, header); err != nil {
			return err
		}
		return op.receiveDelivery(conn, header)
	})
}

func zipFolder(src, destZip string) error {
	return zipFolderContext(context.Background(), src, destZip)
}
func writeFolderArchive(src string, output io.WriteCloser) error {
	return writeFolderArchiveLimitContext(context.Background(), src, output, MaxTransferBytes)
}
func writeFolderArchiveLimit(src string, output io.WriteCloser, limit int64) error {
	return writeFolderArchiveLimitContext(context.Background(), src, output, limit)
}

func configureDelivery(header *models.WireHeader, ip string) {
	header.InternetDeviceID = config.Get().GetConfig().DeviceID
	header.SupportsDeliveryAck = true
	if header.Type != "chat" && header.Type != "file" {
		return
	}
	for _, peer := range network.GetDiscovery().GetPeers() {
		if peer.IP == ip {
			header.RequireAck = peer.SupportsDeliveryAck
			break
		}
	}
}

func confirmMessageRecipient(ip string, metadata []models.ChatMessage) error {
	if len(metadata) == 0 || metadata[0].PeerID == "" {
		return nil
	}
	return network.GetDiscovery().ConfirmTransferPeer(metadata[0].PeerID, ip)
}
func awaitDelivery(conn net.Conn, header models.WireHeader) error {
	return awaitDeliveryChecked(context.Background(), conn, header, func() error { return nil })
}

func awaitDeliveryChecked(ctx context.Context, conn net.Conn, header models.WireHeader, check func() error) error {
	if err := check(); err != nil {
		return err
	}
	// Keep payload identifiers on the protocol, outside the audit projection.
	operation := "control"
	if header.Type == "chat" || header.Type == "file" {
		operation = header.Type
	}
	if !header.RequireAck {
		if header.Type == "chat" || header.Type == "file" {
			log.Printf("[NearbyRoute] transport=tcp operation=%s local=%s remote=%s result=written_unconfirmed", operation, conn.LocalAddr(), conn.RemoteAddr())
		}
		return nil
	}
	deadline := time.Now().Add(60 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetReadDeadline(deadline)
	if err := check(); err != nil {
		return err
	}
	var reply models.WireHeader
	if err := json.NewDecoder(bufio.NewReader(io.LimitReader(conn, transferHeaderLimit))).Decode(&reply); err != nil {
		if cancelled := check(); cancelled != nil {
			return cancelled
		}
		return fmt.Errorf("receiver did not confirm delivery: %w", err)
	}
	if cancelled := check(); cancelled != nil {
		return cancelled
	}
	if reply.Type != "delivery_ack" || reply.Status != "delivered" {
		return fmt.Errorf("receiver could not save transfer: %s", reply.Error)
	}
	// Existing receivers echo msg_id. Empty-ID legacy sends remain uncorrelated;
	// a known transfer must not accept an ACK for another or unspecified ID.
	if header.MsgID != "" && reply.MsgID != header.MsgID {
		return fmt.Errorf("receiver returned a delivery acknowledgement for a different transfer")
	}
	log.Printf("[NearbyRoute] transport=tcp operation=%s local=%s remote=%s result=receiver_acknowledged", operation, conn.LocalAddr(), conn.RemoteAddr())
	return nil
}

// ArchiveFolder prepares a directory for a WAN transfer using the same LAN archive format.
func ArchiveFolder(source, destination string) error {
	return ArchiveFolderContext(context.Background(), source, destination)
}
func ArchiveFolderContext(ctx context.Context, source, destination string) error {
	return GetServer().archiveFolder(ctx, source, destination)
}

func applyMessageMetadata(header *models.WireHeader, metadata []models.ChatMessage) {
	if len(metadata) == 0 {
		return
	}
	m := metadata[0]
	header.MsgID = m.ID
	header.ReplyToID = m.ReplyToID
	header.ReplyToSender = m.ReplyToSender
	header.ReplyToText = m.ReplyToText
	header.IsForwarded = m.IsForwarded
	if header.Type == "file" && m.Kind == "folder" {
		header.Folder = true
	}
}
