package transfer

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

// RequestPhoneTelemetry uses the existing Nearby TCP connection. The phone must
// explicitly approve sharing in its foreground app; older apps return an error.
func RequestPhoneTelemetry(ip string) (map[string]interface{}, error) {
	return RequestPhoneTelemetryContext(context.Background(), ip)
}

var telemetryRequests = struct {
	sync.Mutex
	active map[string]bool
}{active: map[string]bool{}}

// TelemetryError identifies only outcomes established by the current companion
// response. Error preserves the legacy sensor handler's existing error text.
type TelemetryError struct {
	Kind    string
	message string
}

func (e *TelemetryError) Error() string { return e.message }

// RequestPhoneTelemetryContext uses the unchanged owner-approved sensor packet.
// Cancellation closes the Windows socket; the protocol has no dialog-cancel packet.
func RequestPhoneTelemetryContext(ctx context.Context, ip string) (map[string]interface{}, error) {
	telemetryRequests.Lock()
	if telemetryRequests.active[ip] {
		telemetryRequests.Unlock()
		return nil, &TelemetryError{Kind: "busy", message: "A sensor sharing request is already pending for this device"}
	}
	telemetryRequests.active[ip] = true
	telemetryRequests.Unlock()
	defer func() { telemetryRequests.Lock(); delete(telemetryRequests.active, ip); telemetryRequests.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{Timeout: 4 * time.Second}).DialContext(ctx, "tcp", net.JoinHostPort(ip, fmt.Sprint(models.TransferPort)))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	_ = conn.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	cfg := config.Get().GetConfig()
	return exchangeTelemetry(conn, ip, map[string]interface{}{"type": "sensor_request", "sender": cfg.DeviceName, "sender_id": cfg.DeviceID})
}
func exchangeTelemetry(conn io.ReadWriter, ip string, request map[string]interface{}) (map[string]interface{}, error) {
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return nil, err
	}
	var response struct {
		Type    string                 `json:"type"`
		Error   string                 `json:"error"`
		Sensors map[string]interface{} `json:"sensors"`
	}
	if err := json.NewDecoder(bufio.NewReader(io.LimitReader(conn, 64*1024))).Decode(&response); err != nil {
		return nil, fmt.Errorf("phone telemetry unavailable; update/open the mobile app and approve the request: %w", err)
	}
	if response.Error != "" {
		if response.Type == "sensor_response" {
			kind := "failed"
			if strings.Contains(response.Error, "Phone owner declined sensor sharing") {
				kind = "denied"
			}
			if strings.Contains(response.Error, "Phone owner cancelled sensor sharing") {
				kind = "cancelled"
			}
			return nil, &TelemetryError{Kind: kind, message: response.Error}
		}
		return nil, fmt.Errorf("%s", response.Error)
	}
	if response.Type != "sensor_response" || response.Sensors == nil {
		return nil, fmt.Errorf("phone does not support sensor telemetry")
	}
	response.Sensors["device_ip"] = ip
	return response.Sensors, nil
}
