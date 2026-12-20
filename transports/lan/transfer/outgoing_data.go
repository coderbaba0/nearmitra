package transfer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/transports/lan/network"
)

// Internal application error markers, not new wire fields or retry instructions.
var (
	ErrDeliveryUncertain = errors.New("delivery or cleanup could not be confirmed; check before sending again")
	ErrSendCancelled     = errors.New("send was cancelled or not admitted")
	ErrDeliveryConfirmed = errors.New("receiver delivery was confirmed before later cleanup failed")
)

type sendFailure struct {
	cause                           error
	cancelled, uncertain, confirmed bool
}

func (e *sendFailure) Error() string { return e.cause.Error() }
func (e *sendFailure) Unwrap() error { return e.cause }
func (e *sendFailure) Is(target error) bool {
	return target == ErrSendCancelled && e.cancelled || target == ErrDeliveryUncertain && e.uncertain || target == ErrDeliveryConfirmed && e.confirmed
}
func IsDeliveryUncertain(err error) bool { return errors.Is(err, ErrDeliveryUncertain) }
func IsSendCancellation(err error) bool  { return errors.Is(err, ErrSendCancelled) }
func IsDeliveryConfirmed(err error) bool { return errors.Is(err, ErrDeliveryConfirmed) }

func (ts *TransferServer) beginDataSend(ctx context.Context) (*outgoingControl, error) {
	op, err := ts.beginOutgoingControl(ctx)
	if err == nil {
		return op, nil
	}
	// Backpressure and stopped/invalid runtime are local admission outcomes,
	// never permission to silently move a send onto another route.
	// Every error here is local admission, before any provider timeout or I/O.
	// A derived deadline can expire before its parent's Err is observed.
	return nil, &sendFailure{cause: err, cancelled: true}
}

func (op *outgoingControl) externalCancellation() error {
	if op.run != nil {
		if err := op.run.ctx.Err(); err != nil {
			return err
		}
	}
	err := op.parent.Err()
	// A supplied context method can itself wait. Recheck root cancellation
	// before accepting its returned observation.
	if op.run != nil {
		if rootErr := op.run.ctx.Err(); rootErr != nil {
			return rootErr
		}
	}
	if err == nil && op.fileControl != nil {
		op.server.mu.RLock()
		requested := op.fileControl.requested
		op.server.mu.RUnlock()
		if requested {
			return context.Canceled
		}
	}
	return err
}

// Native work and cancellation callbacks complete before the error is classified.
// Own cancel() during release is not evidence of caller cancellation.
func (op *outgoingControl) finishData(result *error) {
	p := recover()
	if p != nil {
		op.fault()
	}
	op.release(func() {
		cancelled := op.externalCancellation()
		if *result == nil && cancelled != nil {
			*result = cancelled
		}
		if *result != nil && (op.writeAttempted || cancelled != nil) {
			*result = &sendFailure{cause: *result, cancelled: cancelled != nil, uncertain: op.writeAttempted, confirmed: op.deliveryConfirmed}
		}
		// Fault before releasing admission, but after classifying the original
		// caller/root outcome. Our fault cancellation must not relabel cleanup
		// uncertainty as an independently requested send cancellation.
		if isArchiveCleanupFailure(*result) {
			op.fault()
		}
	})
	if p != nil {
		panic(p)
	}
}

func (op *outgoingControl) confirm(ip string, metadata []models.ChatMessage) error {
	if err := op.check(); err != nil {
		return err
	}
	var err error
	if op.ports.confirm != nil {
		err = op.ports.confirm(op.ctx, ip, metadata)
	} else if len(metadata) > 0 && metadata[0].PeerID != "" {
		err = network.GetDiscovery().ConfirmTransferPeerContext(op.ctx, metadata[0].PeerID, ip)
	}
	if cancelled := op.check(); cancelled != nil {
		return cancelled
	}
	return err
}

func (op *outgoingControl) prepareDelivery(header *models.WireHeader, ip, id string) error {
	if err := op.check(); err != nil {
		return err
	}
	header.InternetDeviceID, header.SupportsDeliveryAck = id, true
	if op.ports.delivery != nil {
		op.ports.delivery(header, ip)
	} else if header.Type == "chat" || header.Type == "file" {
		for _, peer := range network.GetDiscovery().GetPeers() {
			if peer.IP == ip {
				header.RequireAck = peer.SupportsDeliveryAck
				break
			}
		}
	}
	return op.check()
}

func (op *outgoingControl) writeData(conn net.Conn, data []byte) error {
	if err := op.check(); err != nil {
		return err
	}
	deadline := time.Now().Add(transferWriteTimeout)
	if d, ok := op.ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetWriteDeadline(deadline)
	if err := op.check(); err != nil {
		return err
	}
	op.writeAttempted = true
	n, err := conn.Write(data)
	if cancelled := op.check(); cancelled != nil {
		return cancelled
	}
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	return err
}

func (op *outgoingControl) sendHeader(conn net.Conn, header models.WireHeader) error {
	data, err := json.Marshal(header)
	if err != nil {
		return err
	}
	return op.writeData(conn, append(data, '\n'))
}

func (op *outgoingControl) receiveDelivery(conn net.Conn, header models.WireHeader) error {
	err := awaitDeliveryChecked(op.ctx, conn, header, op.check)
	if err == nil && header.RequireAck {
		op.deliveryConfirmed = true
	}
	return err
}

func (ts *TransferServer) sendText(ctx context.Context, ip, msgID, text string, metadata ...models.ChatMessage) (err error) {
	op, err := ts.beginDataSend(ctx)
	if err != nil {
		return err
	}
	defer op.finishData(&err)
	if err = op.confirm(ip, metadata); err != nil {
		return err
	}
	if err = op.check(); err != nil {
		return err
	}
	name, id := op.identity()
	if err = op.check(); err != nil {
		return err
	}
	header := models.WireHeader{Type: "chat", Sender: name, SenderID: id, Message: text, Text: text, TargetMsgID: msgID, MsgID: msgID}
	applyMessageMetadata(&header, metadata)
	if err = op.prepareDelivery(&header, ip, id); err != nil {
		return err
	}
	return op.withConn(ip, 3*time.Second, func(conn net.Conn) error {
		if err := op.sendHeader(conn, header); err != nil {
			return err
		}
		return op.receiveDelivery(conn, header)
	})
}

type uploadResult struct {
	name       string
	size, sent int64
}

func (op *outgoingControl) closeSource(source io.Closer) (err error) {
	defer func() {
		if p := recover(); p != nil {
			op.fault()
			panic(p)
		}
	}()
	if err = source.Close(); err != nil {
		op.fault()
	}
	return err
}

func (op *outgoingControl) streamFile(ip, path, wireName, progressName string, folder bool, onProgress func(models.TransferProgress), metadata []models.ChatMessage) (result uploadResult, err error) {
	if err = op.check(); err != nil {
		return result, err
	}
	open := func(p string) (outgoingSource, error) { return os.Open(p) }
	if op.ports.open != nil {
		open = op.ports.open
	}
	file, openErr := open(path)
	if file != nil {
		defer func() {
			p := recover()
			if p != nil {
				op.fault()
			}
			err = errors.Join(err, op.closeSource(file))
			if p != nil {
				panic(p)
			}
		}()
	}
	if err = op.check(); err != nil {
		return result, err
	}
	if openErr != nil {
		return result, openErr
	}
	if file == nil {
		return result, errRuntimeUnavailable
	}
	stat, err := file.Stat()
	if err != nil {
		return result, err
	}
	if err = op.check(); err != nil {
		return result, err
	}
	if err = ValidateFileSize(stat.Size()); err != nil {
		return result, err
	}
	name, id := op.identity()
	if err = op.check(); err != nil {
		return result, err
	}
	header := models.WireHeader{Type: "file", Sender: name, SenderID: id, Name: wireName, Size: stat.Size(), Folder: folder}
	applyMessageMetadata(&header, metadata)
	if err = op.prepareDelivery(&header, ip, id); err != nil {
		return result, err
	}
	result = uploadResult{name: progressName, size: stat.Size()}
	err = op.withConn(ip, 4*time.Second, func(conn net.Conn) error {
		if err := op.sendHeader(conn, header); err != nil {
			return err
		}
		buf := make([]byte, 64*1024)
		start := time.Now()
		payload := io.LimitReader(file, stat.Size())
		for {
			if err := op.check(); err != nil {
				return err
			}
			n, readErr := payload.Read(buf)
			if err := op.check(); err != nil {
				return err
			}
			if n > 0 {
				if err := op.writeData(conn, buf[:n]); err != nil {
					return err
				}
				result.sent += int64(n)
				if onProgress != nil {
					if err := op.check(); err != nil {
						return err
					}
					elapsed := time.Since(start).Seconds()
					var speed float64
					if elapsed > 0.1 {
						speed = float64(result.sent) / (1024 * 1024) / elapsed
					}
					onProgress(models.TransferProgress{Active: true, Direction: "upload", FileName: progressName, BytesTotal: stat.Size(), BytesSent: result.sent, SpeedMBps: speed, StartTime: start})
					if err := op.check(); err != nil {
						return err
					}
				}
			}
			if readErr != nil {
				if readErr == io.EOF {
					break
				}
				return readErr
			}
		}
		if result.sent != stat.Size() {
			return io.ErrUnexpectedEOF
		}
		return op.receiveDelivery(conn, header)
	})
	return result, err
}

func (op *outgoingControl) completeUpload(result uploadResult, progress func(models.TransferProgress)) error {
	if err := op.check(); err != nil {
		return err
	}
	if progress != nil {
		progress(models.TransferProgress{Active: false, Direction: "upload", FileName: result.name, BytesTotal: result.size, BytesSent: result.sent, Complete: true})
	}
	return op.check()
}

func (ts *TransferServer) sendFile(ctx context.Context, ip, path string, progress func(models.TransferProgress), metadata ...models.ChatMessage) (err error) {
	op, err := ts.beginDataSend(ctx)
	if err != nil {
		return err
	}
	defer op.finishFileControl(&err)
	defer op.finishData(&err)
	if op.fileControl, err = op.beginFileControl(ip, metadata); err != nil {
		return err
	}
	if err = op.confirm(ip, metadata); err != nil {
		return err
	}
	result, err := op.streamFile(ip, path, filepath.Base(path), filepath.Base(path), false, progress, metadata)
	if err != nil {
		return err
	}
	return op.completeUpload(result, progress)
}

func (ts *TransferServer) sendArchived(ctx context.Context, ip, folderPath, tempZip string, progress func(models.TransferProgress), metadata ...models.ChatMessage) (err error) {
	op, err := ts.beginDataSend(ctx)
	if err != nil {
		return err
	}
	defer op.finishFileControl(&err)
	defer op.finishData(&err)
	if op.fileControl, err = op.beginFileControl(ip, metadata); err != nil {
		return err
	}
	result, err := op.streamFile(ip, tempZip, filepath.Base(folderPath)+".zip", filepath.Base(folderPath), true, progress, metadata)
	if err != nil {
		return err
	}
	return op.completeUpload(result, progress)
}

func (ts *TransferServer) sendFolder(ctx context.Context, ip, path string, progress func(models.TransferProgress), metadata ...models.ChatMessage) (err error) {
	op, err := ts.beginDataSend(ctx)
	if err != nil {
		return err
	}
	defer op.finishFileControl(&err)
	defer op.finishData(&err)
	if op.fileControl, err = op.beginFileControl(ip, metadata); err != nil {
		return err
	}
	if err = op.confirm(ip, metadata); err != nil {
		return err
	}
	archive := func(ctx context.Context, src, dest string) error {
		return zipFolderOwnedContext(ctx, src, dest, op.fault)
	}
	if op.ports.archive != nil {
		archive = op.ports.archive
	}
	var result uploadResult
	remove := os.RemoveAll
	if op.ports.removeTemp != nil {
		remove = op.ports.removeTemp
	}
	err = withFolderArchiveCleanup(path, func(src, dest string) error {
		defer func() {
			if p := recover(); p != nil {
				op.fault()
				panic(p)
			}
		}()
		if err := op.check(); err != nil {
			return err
		}
		err := archive(op.ctx, src, dest)
		if isArchiveCleanupFailure(err) {
			op.fault()
		}
		if err != nil {
			return err
		}
		return op.check()
	}, func(temp string) error {
		defer func() {
			if p := recover(); p != nil {
				op.fault()
				panic(p)
			}
		}()
		// A long archive must not use a selected route that changed meanwhile.
		if err := op.confirm(ip, metadata); err != nil {
			return err
		}
		var sendErr error
		result, sendErr = op.streamFile(ip, temp, filepath.Base(path)+".zip", filepath.Base(path), true, progress, metadata)
		return sendErr
	}, remove)
	if err != nil {
		return err
	}
	return op.completeUpload(result, progress)
}

func (ts *TransferServer) archiveFolder(ctx context.Context, source, destination string) (err error) {
	op, err := ts.beginDataSend(ctx)
	if err != nil {
		return err
	}
	defer op.finishData(&err)
	if err = op.check(); err != nil {
		return err
	}
	err = zipFolderOwnedContext(op.ctx, source, destination, op.fault)
	if isArchiveCleanupFailure(err) {
		op.fault()
	}
	return err
}
