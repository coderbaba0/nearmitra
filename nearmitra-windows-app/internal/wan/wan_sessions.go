package wan

import (
	"context"
	"fmt"
	"time"
)

func (ws *WanService) RemoveTrustedDevice(id string) {
	_ = ws.RemoveTrustedDeviceContext(context.Background(), id)
}
func (ws *WanService) RemoveTrustedDeviceContext(ctx context.Context, id string) (err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			err = e
		}
	}()
	ws.mu.Lock()
	if err := op.check(); err != nil {
		ws.mu.Unlock()
		return err
	}
	ws.trustRevision++
	delete(ws.trustedDevices, id)
	ws.saveTrustedDevicesLocked()
	ws.mu.Unlock()
	if err := op.check(); err != nil {
		return err
	}
	request, cancel := op.timeout(6 * time.Second)
	defer cancel()
	_ = op.delete(request, fmt.Sprintf("trustedDevices/%s/%s", op.deviceID, id))
	if err := op.check(); err != nil {
		return err
	}
	_ = op.delete(request, fmt.Sprintf("trustedDevices/%s/%s", id, op.deviceID))
	return nil // Existing RAM-first removal and best-effort backend behavior.
}

func (ws *WanService) CreateSignalingSession(id, receiver string, offer map[string]interface{}) (string, error) {
	return ws.CreateSignalingSessionContext(context.Background(), id, receiver, offer)
}
func (ws *WanService) CreateSignalingSessionContext(ctx context.Context, id, receiver string, offer map[string]interface{}) (result string, err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return "", err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			result = ""
			err = e
		}
	}()
	if id == "" {
		id = fmt.Sprintf("session_%d", op.now().UnixNano())
	}
	request, cancel := op.timeout(8 * time.Second)
	defer cancel()
	err = op.put(request, "sessions/"+id, map[string]interface{}{"sessionId": id, "callerId": op.deviceID, "callerName": op.deviceName, "callerPlatform": "windows", "receiverId": receiver, "status": "calling", "offer": offer, "createdAt": op.now().UnixMilli()})
	if err != nil {
		return "", err
	}
	return id, nil
}
func (ws *WanService) AcceptSignalingSession(id string, answer map[string]interface{}) error {
	return ws.AcceptSignalingSessionContext(context.Background(), id, answer)
}
func (ws *WanService) AcceptSignalingSessionContext(ctx context.Context, id string, answer map[string]interface{}) (err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			err = e
		}
	}()
	request, cancel := op.timeout(8 * time.Second)
	defer cancel()
	return op.patch(request, "sessions/"+id, map[string]interface{}{"status": "accepted", "answer": answer})
}
func (ws *WanService) AddIceCandidate(id, role string, candidate map[string]interface{}) error {
	return ws.AddIceCandidateContext(context.Background(), id, role, candidate)
}
func (ws *WanService) AddIceCandidateContext(ctx context.Context, id, role string, candidate map[string]interface{}) (err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			err = e
		}
	}()
	request, cancel := op.timeout(6 * time.Second)
	defer cancel()
	return op.put(request, fmt.Sprintf("sessions/%s/candidates/%s/c_%d", id, role, op.now().UnixNano()), candidate)
}
func (ws *WanService) GetSession(id string) (map[string]interface{}, error) {
	return ws.GetSessionContext(context.Background(), id)
}
func (ws *WanService) GetSessionContext(ctx context.Context, id string) (data map[string]interface{}, err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return nil, err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			data = nil
			err = e
		}
	}()
	request, cancel := op.timeout(6 * time.Second)
	defer cancel()
	err = op.get(request, "sessions/"+id, &data)
	return data, err
}
func (ws *WanService) GetIncomingSessions() ([]map[string]interface{}, error) {
	return ws.GetIncomingSessionsContext(context.Background())
}
func (ws *WanService) GetIncomingSessionsContext(ctx context.Context) (incoming []map[string]interface{}, err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return nil, err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			incoming = nil
			err = e
		}
	}()
	request, cancel := op.timeout(6 * time.Second)
	defer cancel()
	var sessions map[string]map[string]interface{}
	if err := op.get(request, "sessions", &sessions); err != nil || sessions == nil {
		return []map[string]interface{}{}, nil
	}
	now := op.now().UnixMilli()
	for id, data := range sessions {
		receiver, _ := data["receiverId"].(string)
		status, _ := data["status"].(string)
		created, _ := data["createdAt"].(float64)
		if receiver == op.deviceID && status == "calling" && now-int64(created) < 90000 {
			data["sessionId"] = id
			incoming = append(incoming, data)
		}
	}
	return incoming, nil
}
func (ws *WanService) DeleteSession(id string) error {
	return ws.DeleteSessionContext(context.Background(), id)
}
func (ws *WanService) DeleteSessionContext(ctx context.Context, id string) (err error) {
	op, err := ws.beginOperation(ctx, false)
	if err != nil {
		return err
	}
	defer op.close()
	defer func() {
		if e := op.check(); e != nil {
			err = e
		}
	}()
	request, cancel := op.timeout(6 * time.Second)
	defer cancel()
	return op.delete(request, "sessions/"+id)
}
