package wan

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"path/filepath"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

func pairingContextError(ctx context.Context) error {
	if ctx == nil {
		return errWANContext
	}
	return operationCancelled(ctx.Err())
}

func (ws *WanService) GeneratePairCode() (*WanPairCode, error) {
	return ws.GeneratePairCodeContext(context.Background())
}

func (ws *WanService) GeneratePairCodeContext(ctx context.Context) (code *WanPairCode, err error) {
	if err := pairingContextError(ctx); err != nil {
		return nil, err
	}
	op, err := ws.beginOperation(ctx, true)
	if err != nil {
		return nil, err
	}
	defer op.close()
	defer func() {
		if canceled := op.check(); canceled != nil {
			code, err = nil, canceled
		}
	}()
	ws.mu.Lock()
	if err := op.check(); err != nil {
		ws.mu.Unlock()
		return nil, err
	}
	number, err := rand.Int(rand.Reader, big.NewInt(900000))
	if canceled := op.check(); canceled != nil {
		ws.mu.Unlock()
		return nil, canceled
	}
	if err != nil {
		ws.mu.Unlock()
		return nil, err
	}
	value := fmt.Sprintf("%06d", number.Int64()+100000)
	now := op.now()
	code = &WanPairCode{
		Code: value, OwnerDeviceID: op.deviceID, OwnerName: op.deviceName,
		Platform: "windows", CreatedAt: now.UnixMilli(),
		ExpiresAt: now.Add(5 * time.Minute).UnixMilli(), Used: false,
	}
	if err := op.check(); err != nil {
		ws.mu.Unlock()
		return nil, err
	}
	// Preserve the existing RAM-first code even if its ordinary PUT fails.
	ws.activePairCode = code
	ws.mu.Unlock()
	requestCtx, cancel := op.timeout(8 * time.Second)
	defer cancel()
	err = op.put(requestCtx, "pairCodes/"+value, map[string]interface{}{
		"code": value, "ownerDeviceId": op.deviceID, "ownerDeviceName": op.deviceName,
		"platform": "windows", "createdAt": code.CreatedAt, "expiresAt": code.ExpiresAt, "used": false,
	})
	if canceled := op.check(); canceled != nil {
		return nil, canceled
	}
	if err != nil {
		log.Println("[WanService] Pairing code could not be saved to the configured backend.")
		return nil, err
	}
	log.Println("[WanService] Generated a pairing code; expires in 5m.")
	return code, nil
}

func (ws *WanService) CancelPairCode() {
	_ = ws.CancelPairCodeContext(context.Background())
}

func (ws *WanService) CancelPairCodeContext(ctx context.Context) (err error) {
	if err := pairingContextError(ctx); err != nil {
		return err
	}
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return err
	}
	defer op.close()
	defer func() {
		if canceled := op.check(); canceled != nil {
			err = canceled
		}
	}()
	ws.mu.Lock()
	if err := op.check(); err != nil {
		ws.mu.Unlock()
		return err
	}
	code := ""
	if ws.activePairCode != nil {
		code = ws.activePairCode.Code
		ws.activePairCode = nil
	}
	ws.mu.Unlock()
	if code != "" {
		return pairingCleanup(op, "pairCodes/"+code)
	}
	return op.check()
}

func (ws *WanService) ClaimPairCode(code string) (*WanDevice, error) {
	return ws.ClaimPairCodeContext(context.Background(), code)
}

func (ws *WanService) ClaimPairCodeContext(ctx context.Context, code string) (device *WanDevice, err error) {
	if err := pairingContextError(ctx); err != nil {
		return nil, err
	}
	code = filepath.Clean(code)
	if len(code) != 6 {
		return nil, fmt.Errorf("please enter a valid 6-digit pairing code")
	}
	op, err := ws.beginOperation(ctx, true)
	if err != nil {
		return nil, err
	}
	defer op.close()
	defer func() {
		if canceled := op.check(); canceled != nil {
			device, err = nil, canceled
		}
	}()
	initialCtx, initialCancel := op.timeout(10 * time.Second)
	defer initialCancel()
	var record map[string]interface{}
	readErr := op.get(initialCtx, "pairCodes/"+code, &record)
	if err := op.check(); err != nil {
		return nil, err
	}
	if readErr != nil || record == nil {
		return nil, fmt.Errorf("invalid or expired 6-digit pairing code")
	}
	used, _ := record["used"].(bool)
	if used {
		return nil, fmt.Errorf("this pairing code has already been used")
	}
	expires, _ := record["expiresAt"].(float64)
	if op.now().UnixMilli() > int64(expires) {
		return nil, fmt.Errorf("pairing code has expired. Please ask peer to generate a new code")
	}
	targetID, _ := record["ownerDeviceId"].(string)
	targetName, _ := record["ownerDeviceName"].(string)
	targetPlatform, _ := record["platform"].(string)
	if targetID == op.deviceID {
		return nil, fmt.Errorf("cannot pair the same device with itself")
	}
	requestID := fmt.Sprintf("req_%d", op.now().UnixNano())
	requestPath := fmt.Sprintf("pairRequests/%s/%s", targetID, requestID)
	putErr := op.put(initialCtx, requestPath, map[string]interface{}{
		"requestId": requestID, "fromDeviceId": op.deviceID, "fromDeviceName": op.deviceName,
		"fromPlatform": "windows", "fromAvatarEmoji": op.avatar, "toDeviceId": targetID,
		"code": code, "createdAt": op.now().UnixMilli(), "status": "pending",
	})
	if err := op.check(); err != nil {
		return nil, err
	}
	if putErr != nil {
		return nil, fmt.Errorf("failed to send pairing request: %v", putErr)
	}
	log.Println("[WanService] Pairing request sent; awaiting response.")
	started := op.now()
	for op.now().Sub(started) < 45*time.Second {
		if err := op.wait(1500 * time.Millisecond); err != nil {
			return nil, err
		}
		pollCtx, pollCancel := op.timeout(5 * time.Second)
		var statusCheck map[string]interface{}
		_ = op.get(pollCtx, requestPath, &statusCheck)
		pollCancel()
		if err := op.check(); err != nil {
			return nil, err
		}
		status, _ := statusCheck["status"].(string)
		if status == "accepted" {
			if err := pairingMutualTrust(op, targetID, targetName, targetPlatform, "", false); err != nil {
				return nil, err
			}
			if err := pairingCleanup(op, requestPath, "pairCodes/"+code); err != nil {
				return nil, err
			}
			device = &WanDevice{ID: targetID, Name: targetName, Platform: targetPlatform, IsOnline: true, IsTrusted: true, LastSeen: op.now()}
			if err := op.commitTrusted(device); err != nil {
				return nil, err
			}
			return device, nil
		}
		if status == "rejected" {
			if err := pairingCleanup(op, requestPath); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("pairing request was declined by remote device")
		}
	}
	return nil, fmt.Errorf("pairing request timed out. Please try again")
}

func (ws *WanService) SendDirectPairRequest(targetID, targetName, targetPlatform, targetAvatar string) (*WanDevice, error) {
	return ws.SendDirectPairRequestContext(context.Background(), targetID, targetName, targetPlatform, targetAvatar)
}

func (ws *WanService) SendDirectPairRequestContext(ctx context.Context, targetID, targetName, targetPlatform, targetAvatar string) (device *WanDevice, err error) {
	if err := pairingContextError(ctx); err != nil {
		return nil, err
	}
	if targetID == config.Get().GetConfig().DeviceID {
		return nil, fmt.Errorf("cannot connect to your own device")
	}
	if err := ctx.Err(); err != nil {
		return nil, operationCancelled(err)
	}
	op, err := ws.beginOperation(ctx, true)
	if err != nil {
		return nil, err
	}
	defer op.close()
	defer func() {
		if canceled := op.check(); canceled != nil {
			device, err = nil, canceled
		}
	}()
	if targetID == op.deviceID {
		return nil, fmt.Errorf("cannot connect to your own device")
	}
	requestID := fmt.Sprintf("direct_%d", op.now().UnixNano())
	requestPath := fmt.Sprintf("pairRequests/%s/%s", targetID, requestID)
	initialCtx, initialCancel := op.timeout(8 * time.Second)
	putErr := op.put(initialCtx, requestPath, map[string]interface{}{
		"requestId": requestID, "fromDeviceId": op.deviceID, "fromDeviceName": op.deviceName,
		"fromPlatform": "windows", "fromAvatarEmoji": op.avatar, "toDeviceId": targetID,
		"code": "", "isDirectRadar": true, "createdAt": op.now().UnixMilli(), "status": "pending",
	})
	initialCancel()
	if err := op.check(); err != nil {
		return nil, err
	}
	if putErr != nil {
		return nil, fmt.Errorf("failed to send pairing request: %v", putErr)
	}
	log.Println("[WanService] Direct pairing request sent; awaiting acceptance.")
	started := op.now()
	for op.now().Sub(started) < 45*time.Second {
		if err := op.wait(1200 * time.Millisecond); err != nil {
			return nil, err
		}
		pollCtx, pollCancel := op.timeout(5 * time.Second)
		var statusCheck map[string]interface{}
		_ = op.get(pollCtx, requestPath, &statusCheck)
		pollCancel()
		if err := op.check(); err != nil {
			return nil, err
		}
		status, _ := statusCheck["status"].(string)
		accepted, rejected := status == "accepted", status == "rejected"
		if !accepted && !rejected {
			trustCtx, trustCancel := op.timeout(4 * time.Second)
			var trustedCheck map[string]interface{}
			_ = op.get(trustCtx, fmt.Sprintf("trustedDevices/%s/%s", op.deviceID, targetID), &trustedCheck)
			trustCancel()
			if err := op.check(); err != nil {
				return nil, err
			}
			accepted = len(trustedCheck) > 0
		}
		if accepted {
			if err := pairingMutualTrust(op, targetID, targetName, targetPlatform, targetAvatar, true); err != nil {
				return nil, err
			}
			if err := pairingCleanup(op, requestPath); err != nil {
				return nil, err
			}
			device = &WanDevice{ID: targetID, Name: targetName, Platform: targetPlatform, AvatarEmoji: targetAvatar, IsOnline: true, IsTrusted: true, LastSeen: op.now()}
			if err := op.commitTrusted(device); err != nil {
				return nil, err
			}
			if err := op.check(); err != nil {
				return nil, err
			}
			log.Println("[WanService] Direct pairing succeeded; peer added to trusted peers.")
			return device, nil
		}
		if rejected {
			if err := pairingCleanup(op, requestPath); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("connection request was declined by %s", targetName)
		}
	}
	if err := pairingCleanup(op, requestPath); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("connection request timed out. Please try again")
}

func (ws *WanService) RespondPairRequest(requestID, fromID, fromName, fromPlatform, fromAvatar string, accept bool) error {
	return ws.RespondPairRequestContext(context.Background(), requestID, fromID, fromName, fromPlatform, fromAvatar, accept)
}

func (ws *WanService) RespondPairRequestContext(ctx context.Context, requestID, fromID, fromName, fromPlatform, fromAvatar string, accept bool) (err error) {
	if err := pairingContextError(ctx); err != nil {
		return err
	}
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return err
	}
	defer op.close()
	defer func() {
		if canceled := op.check(); canceled != nil {
			err = canceled
		}
	}()
	status := "rejected"
	if accept {
		status = "accepted"
	}
	requestCtx, requestCancel := op.timeout(8 * time.Second)
	_ = op.patch(requestCtx, fmt.Sprintf("pairRequests/%s/%s", op.deviceID, requestID), map[string]interface{}{"status": status})
	requestCancel()
	if err := op.check(); err != nil {
		return err
	}
	ws.mu.Lock()
	if err := op.check(); err != nil {
		ws.mu.Unlock()
		return err
	}
	delete(ws.pendingRequests, requestID)
	ws.mu.Unlock()
	if accept {
		if err := pairingMutualTrust(op, fromID, fromName, fromPlatform, fromAvatar, true); err != nil {
			return err
		}
		return op.commitTrusted(&WanDevice{ID: fromID, Name: fromName, Platform: fromPlatform, AvatarEmoji: fromAvatar, IsOnline: true, IsTrusted: true, LastSeen: op.now()})
	}
	return op.check()
}

// Mutual trust writes and cleanup retain their existing best-effort treatment
// of ordinary backend failures. Operation cancellation always stops later phases.
func pairingMutualTrust(op *wanOperation, peerID, name, platform, avatar string, includeAvatar bool) error {
	if err := op.check(); err != nil {
		return err
	}
	ctx, cancel := op.timeout(6 * time.Second)
	defer cancel()
	peer := map[string]interface{}{"deviceId": peerID, "deviceName": name, "platform": platform, "pairedAt": op.now().UnixMilli()}
	if includeAvatar {
		peer["avatarEmoji"] = avatar
	}
	_ = op.put(ctx, fmt.Sprintf("trustedDevices/%s/%s", op.deviceID, peerID), peer)
	if err := op.check(); err != nil {
		return err
	}
	_ = op.put(ctx, fmt.Sprintf("trustedDevices/%s/%s", peerID, op.deviceID), map[string]interface{}{
		"deviceId": op.deviceID, "deviceName": op.deviceName, "platform": "windows", "avatarEmoji": op.avatar, "pairedAt": op.now().UnixMilli(),
	})
	return op.check()
}

func pairingCleanup(op *wanOperation, paths ...string) error {
	if err := op.check(); err != nil {
		return err
	}
	ctx, cancel := op.timeout(5 * time.Second)
	defer cancel()
	for _, path := range paths {
		_ = op.delete(ctx, path)
		if err := op.check(); err != nil {
			return err
		}
	}
	return nil
}
