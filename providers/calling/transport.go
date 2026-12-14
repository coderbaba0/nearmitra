package calling

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func SendControl(ip, kind string) error {
	return SendControlContext(context.Background(), ip, kind)
}

func SendControlContext(ctx context.Context, ip, kind string) error {
	return SendWireControlContext(ctx, ip, models.WireHeader{Type: kind})
}

func SendWireControl(ip string, header models.WireHeader) error {
	return SendWireControlContext(context.Background(), ip, header)
}

func SendWireControlContext(ctx context.Context, ip string, header models.WireHeader) error {
	op, err := callInstance.beginCallOperation(ctx)
	if err != nil {
		return err
	}
	defer op.complete()
	if !op.alive() {
		return op.err()
	}
	err = callInstance.sendCallWire(op.ctx, ip, header)
	if !op.alive() {
		return op.err()
	}
	return err
}

func (cs *CallState) sendCallControl(ctx context.Context, ip, kind string) error {
	return cs.sendCallWire(ctx, ip, models.WireHeader{Type: kind})
}

// The injected send is deliberately before settings access. Supplied identity
// and every other wire field remain intact; ordinary invites and controls use
// the same configured identity defaults as before.
func (cs *CallState) sendCallWire(ctx context.Context, ip string, header models.WireHeader) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if cs.runtimePorts != nil && cs.runtimePorts.send != nil {
		err := cs.runtimePorts.send(ctx, ip, header)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	if header.Sender == "" || header.SenderID == "" {
		cfg := config.Get().GetConfig()
		if header.Sender == "" {
			header.Sender = cfg.DeviceName
		}
		if header.SenderID == "" {
			header.SenderID = cfg.DeviceID
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return cs.sendJSONContext(ctx, ip, header)
}

// Retain the old exact-header helper as a lifetime-owned background facade.
func sendJSON(targetIP string, header models.WireHeader) error {
	op, err := callInstance.beginCallOperation(context.Background())
	if err != nil {
		return err
	}
	defer op.complete()
	err = callInstance.sendJSONContext(op.ctx, targetIP, header)
	if !op.alive() {
		return op.err()
	}
	return err
}

func (cs *CallState) sendJSONContext(ctx context.Context, targetIP string, header models.WireHeader) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	dial := (&net.Dialer{Timeout: 3 * time.Second}).DialContext
	if cs.runtimePorts != nil && cs.runtimePorts.dial != nil {
		dial = cs.runtimePorts.dial
	}
	conn, err := dial(ctx, "tcp", fmt.Sprintf("%s:%d", targetIP, models.TransferPort))
	if err != nil {
		if conn != nil {
			if cs.closeCallConn(conn) {
				return errCallFault
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	// The retained sending stack joins a cancellation Close. A provider whose
	// Close ignores cancellation keeps Shutdown pending until Close returns.
	closed := make(chan bool, 1)
	stopClose := context.AfterFunc(ctx, func() {
		closed <- cs.closeCallConn(conn)
	})
	defer func() {
		p := recover()
		if p != nil {
			cs.faultCallOwner() // Deny admission before possibly blocking Close.
		}
		var fault bool
		if stopClose() {
			fault = cs.closeCallConn(conn)
		} else {
			fault = <-closed
		}
		if fault {
			err = errCallFault
		} else if ctx.Err() != nil {
			err = ctx.Err()
		}
		if p != nil {
			panic(p)
		}
	}()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return writeCallPacketContext(ctx, conn, targetIP, header)
}

func (cs *CallState) closeCallConn(conn net.Conn) (fault bool) {
	defer func() {
		if recover() != nil {
			fault = true
			cs.faultCallOwner()
		}
	}()
	if err := conn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
		// The packet result keeps its legacy meaning. The retained owner is
		// terminally faulted and its completion reports cleanup uncertainty.
		cs.lifeMu.Lock()
		owner := cs.owner
		cs.lifeMu.Unlock()
		owner.markFault()
	}
	return false
}

func (cs *CallState) faultCallOwner() bool {
	cs.lifeMu.Lock()
	owner := cs.owner
	cs.lifeMu.Unlock()
	if owner != nil {
		owner.fault()
		return true
	}
	return false
}

// writeCallPacket retains its caller-owned connection and legacy ACK contract.
func writeCallPacket(conn net.Conn, targetIP string, header models.WireHeader) error {
	return writeCallPacketContext(nil, conn, targetIP, header)
}

func writeCallPacketContext(ctx context.Context, conn net.Conn, targetIP string, header models.WireHeader) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	data, _ := json.Marshal(header)
	_ = conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
	_, err := conn.Write(append(data, '\n'))
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	if header.Type == "call_invite" && header.RequireAck {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		var response struct {
			Type   string `json:"type"`
			Status string `json:"status"`
		}
		err = json.NewDecoder(bufio.NewReader(io.LimitReader(conn, 4096))).Decode(&response)
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && response.Type == "call_ringing" {
			if response.Status == "busy" {
				return fmt.Errorf("the Nearby phone is already in a call")
			}
			log.Printf("[CALL] operation=call_invite local=%s remote=%s result=ringing_acknowledged", conn.LocalAddr(), conn.RemoteAddr())
		} else {
			log.Printf("[CALL] operation=call_invite local=%s remote=%s result=written_unconfirmed", conn.LocalAddr(), conn.RemoteAddr())
		}
	}
	return nil
}
