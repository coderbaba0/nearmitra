package ui

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"nearmitra-windows-app/protocols/models"
)

func chatProgressSnapshot(hs *HTTPServer) []models.TransferProgress {
	hs.mu.RLock()
	defer hs.mu.RUnlock()
	return append([]models.TransferProgress(nil), hs.transfers...)
}

func TestChatTransferProgressPreservesDirectionAndExactPeerTuple(t *testing.T) {
	hs := &HTTPServer{}
	base := models.TransferProgress{ID: "same", PeerID: "peer", PeerIP: "192.0.2.17", Direction: "download", FileName: "incoming.bin", Active: true}
	hs.recordChatTransferProgress(base)
	upload := base
	upload.Direction = "upload"
	upload.FileName = "outgoing.bin"
	hs.recordChatTransferProgress(upload)
	other := base
	other.PeerIP = "192.0.2.18"
	hs.recordChatTransferProgress(other)
	otherPeer := base
	otherPeer.PeerID = "other"
	hs.recordChatTransferProgress(otherPeer)
	upload.BytesSent = 12
	hs.recordChatTransferProgress(upload)
	rows := chatProgressSnapshot(hs)
	if len(rows) != 4 || rows[0].FileName != "incoming.bin" || rows[1].BytesSent != 12 || rows[2].PeerIP != "192.0.2.18" || rows[3].PeerID != "other" {
		t.Fatal("transfer contexts collided", rows)
	}
	legacy := models.TransferProgress{Direction: "download", PeerIP: "192.0.2.19", FileName: "legacy.bin", BytesSent: 1}
	hs.recordChatTransferProgress(legacy)
	legacy.BytesSent = 2
	hs.recordChatTransferProgress(legacy)
	if rows := chatProgressSnapshot(hs); len(rows) != 5 || rows[4].BytesSent != 2 {
		t.Fatal("legacy tuple did not update", rows)
	}
}

func TestChatAttachmentProgressUsesActualBytesSpeedAndWaitsForFinalHistorySave(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "saved", true: "save failure"}[fail], func(t *testing.T) {
			store := &outgoingDataStore{blockAt: 2, entered: make(chan struct{}), release: make(chan struct{})}
			var releaseOnce sync.Once
			unblock := func() { releaseOnce.Do(func() { close(store.release) }) }
			defer unblock()
			if fail {
				store.failAt = 2
			}
			hs := outgoingDataHistory(t, store)
			msg := models.ChatMessage{ID: "message", PeerID: "peer", PeerIP: "192.0.2.17", FileName: "source.bin", FileSize: 8 << 20, Kind: "file"}
			progress := hs.newChatAttachmentProgress(msg, "Peer")
			done := make(chan error, 1)
			go func() {
				_, _, err := hs.persistOutgoingSend(context.Background(), msg, "Failed", func(pending models.ChatMessage) error {
					progress.start(pending)
					progress.report(models.TransferProgress{Active: true, BytesTotal: 8 << 20, BytesSent: 4 << 20, SpeedMBps: 2, StartTime: time.Now()})
					mid := chatProgressSnapshot(hs)
					if len(mid) != 1 || mid[0].ETASeconds != 2 || mid[0].ID != "message" || mid[0].PeerID != "peer" || mid[0].PeerIP != "192.0.2.17" || mid[0].PeerName != "Peer" || mid[0].Direction != "upload" {
						return errors.New("actual progress context/ETA lost")
					}
					progress.report(models.TransferProgress{BytesTotal: 8 << 20, BytesSent: 8 << 20, Complete: true})
					return nil
				})
				progress.finish(err)
				done <- err
			}()
			select {
			case <-store.entered:
			case err := <-done:
				t.Fatal(err)
			case <-time.After(time.Second):
				t.Fatal("final save did not begin")
			}
			rows := chatProgressSnapshot(hs)
			if len(rows) != 1 || !rows[0].Active || rows[0].Complete || rows[0].BytesSent != 8<<20 {
				t.Fatal("ACK callback falsely certified pending history save", rows)
			}
			unblock()
			select {
			case err := <-done:
				if (err != nil) != fail {
					t.Fatal("wrong saved result", err)
				}
			case <-time.After(time.Second):
				t.Fatal("final save did not finish")
			}
			rows = chatProgressSnapshot(hs)
			if rows[0].Active || rows[0].Complete == fail {
				t.Fatal("completion did not follow final persistence", rows)
			}
			if fail && (rows[0].Error == "" || strings.Contains(rows[0].Error, "private")) {
				t.Fatal("save failure exposed private cause or success", rows)
			}
		})
	}
}

func TestChatAttachmentProgressDoesNotInventTransferBeforeHistoryAdmission(t *testing.T) {
	hs := &HTTPServer{}
	p := hs.newChatAttachmentProgress(models.ChatMessage{ID: "not-started"}, "Peer")
	p.finish(errors.New("history unavailable"))
	if len(chatProgressSnapshot(hs)) != 0 {
		t.Fatal("failed admission fabricated progress")
	}
	p = hs.newChatAttachmentProgress(models.ChatMessage{ID: "pending", PeerID: "peer", PeerIP: "192.0.2.17", Kind: "folder"}, "Peer")
	p.start(p.message)
	rows := chatProgressSnapshot(hs)
	if rows[0].BytesTotal != 0 || rows[0].ETASeconds != -1 || rows[0].Complete {
		t.Fatal("unknown archive size/speed became measured facts", rows)
	}
	p.finish(errors.New("PRIVATE_NATIVE_ERROR"))
	rows = chatProgressSnapshot(hs)
	if rows[0].Complete || rows[0].Active || strings.Contains(rows[0].Error, "PRIVATE") {
		t.Fatal("failed native send fabricated success or raw error", rows)
	}
}
