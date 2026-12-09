package iot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// GatewayConfig describes an explicitly configured JSON HTTP hardware adapter.
// Relays acknowledge POST {"power":bool}; telemetry is returned by GET.
type GatewayConfig struct {
	Relays    [4]string `json:"relays"`
	SensorURL string    `json:"sensor_url"`
	NFCURL    string    `json:"nfc_url"`
	ScaleURL  string    `json:"scale_url"`
}

var gatewayState = struct {
	sync.RWMutex
	Config        GatewayConfig
	Path          string
	ScaleRevision uint64
	Storage       StorageObservation
	Repository    gatewayConfigRepository
	Used          bool
}{}
var hardwareHTTP = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
var relayOperations sync.Mutex

func LoadGatewayConfig(path string) error {
	return loadGatewayConfigWithRepository(path, fileGatewayConfigRepository{})
}

func loadGatewayConfigWithRepository(path string, repository gatewayConfigRepository) error {
	gatewayState.Lock()
	defer gatewayState.Unlock()
	return loadGatewayConfigLocked(path, repository)
}

func loadGatewayConfigLocked(path string, candidate gatewayConfigRepository) error {
	repository := gatewayRepositoryLocked(candidate)
	if guarded, ok := repository.(*guardedGatewayRepository); ok && (guarded.loaded || path != guarded.path) {
		// A rejected late/mismatched load cannot damage an active file owner.
		return errGatewayStorage
	}
	gatewayState.Used = true
	gatewayState.Path = path
	cfg, found, err := repository.Load(path)
	if err == nil && found {
		err = validateGateway(cfg)
	}
	gatewayState.Storage = observeStorage("gateway", "load", found, err)
	if err != nil || !found {
		return err
	}
	setGatewayConfigLocked(cfg)
	return nil
}
func GetGatewayConfig() GatewayConfig {
	cfg, _ := GetGatewayConfigWithStorageObservation()
	return cfg
}

func GetGatewayConfigWithStorageObservation() (GatewayConfig, StorageObservation) {
	gatewayState.RLock()
	defer gatewayState.RUnlock()
	return gatewayState.Config, storageNotice("gateway", gatewayState.Storage)
}
func validateGateway(cfg GatewayConfig) error {
	endpoints := append(cfg.Relays[:], cfg.SensorURL, cfg.NFCURL, cfg.ScaleURL)
	for _, endpoint := range endpoints {
		if endpoint == "" {
			continue
		}
		u, err := url.Parse(endpoint)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return fmt.Errorf("use a valid http(s) device URL without embedded credentials")
		}
	}
	return nil
}
func SaveGatewayConfig(cfg GatewayConfig) error {
	return saveGatewayConfigWithRepository(cfg, fileGatewayConfigRepository{})
}

func saveGatewayConfigWithRepository(cfg GatewayConfig, repository gatewayConfigRepository) error {
	_, err := saveGatewayConfigWithObservation(cfg, repository)
	return err
}

// Capture file health under the operation's existing lock. Invalid input does
// not acquire it just to produce an optional diagnostic.
func SaveGatewayConfigWithStorageObservation(cfg GatewayConfig) (StorageObservation, error) {
	return saveGatewayConfigWithObservation(cfg, nil)
}

func saveGatewayConfigWithObservation(cfg GatewayConfig, repository gatewayConfigRepository) (StorageObservation, error) {
	if err := validateGateway(cfg); err != nil {
		return StorageObservation{}, err
	}
	gatewayState.Lock()
	defer gatewayState.Unlock()
	gatewayState.Used = true
	repository = gatewayRepositoryLocked(repository)
	if gatewayState.Path == "" {
		err := fmt.Errorf("hardware configuration storage is unavailable")
		if guarded, ok := repository.(*guardedGatewayRepository); ok {
			err = guarded.Save("", cfg)
		}
		gatewayState.Storage = observeStorage("gateway", "save", false, err)
		return gatewayState.Storage, err
	}
	err := repository.Save(gatewayState.Path, cfg)
	gatewayState.Storage = observeStorage("gateway", "save", false, err)
	if _, guarded := repository.(*guardedGatewayRepository); guarded && err == errGatewayCommittedWarning {
		gatewayState.Storage.Outcome = "warning"
		gatewayState.Storage = storageNotice("gateway", gatewayState.Storage)
		setGatewayConfigLocked(cfg)
		return gatewayState.Storage, nil
	}
	if err != nil {
		return gatewayState.Storage, err
	}
	setGatewayConfigLocked(cfg)
	return gatewayState.Storage, nil
}

func setGatewayConfigLocked(cfg GatewayConfig) {
	if gatewayState.Config.ScaleURL != cfg.ScaleURL {
		gatewayState.ScaleRevision++
	}
	gatewayState.Config = cfg
}

// ScaleConfiguration is an internal request identity; never serialize Endpoint.
// Revision also detects an A -> B -> A configuration change during a read.
type ScaleConfiguration struct {
	Endpoint string `json:"-"`
	Revision uint64 `json:"-"`
}

func GetScaleConfiguration() ScaleConfiguration {
	gatewayState.RLock()
	defer gatewayState.RUnlock()
	return ScaleConfiguration{gatewayState.Config.ScaleURL, gatewayState.ScaleRevision}
}

type invalidGatewayData struct{ error }

func (e invalidGatewayData) Unwrap() error { return e.error }

func IsInvalidGatewayData(err error) bool {
	var invalid invalidGatewayData
	return errors.As(err, &invalid)
}
func gatewayRequest(ctx context.Context, endpoint string, body interface{}) (map[string]interface{}, error) {
	if endpoint == "" {
		return nil, fmt.Errorf("configure this device URL first")
	}
	method := http.MethodGet
	var input io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		input = bytes.NewReader(data)
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, input)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := hardwareHTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("device connection failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("device returned HTTP %d", response.StatusCode)
	}
	var state map[string]interface{}
	if err = json.NewDecoder(io.LimitReader(response.Body, 64*1024)).Decode(&state); err != nil {
		return nil, invalidGatewayData{fmt.Errorf("device did not return a JSON acknowledgement: %w", err)}
	}
	if state == nil {
		return nil, invalidGatewayData{fmt.Errorf("device returned an empty acknowledgement")}
	}
	return state, nil
}
func SetRelay(ctx context.Context, ch int, power bool) (map[string]interface{}, error) {
	if ch < 1 || ch > 4 {
		return nil, fmt.Errorf("relay channel must be 1–4")
	}
	relayOperations.Lock()
	defer relayOperations.Unlock()
	return setRelayEndpoint(ctx, GetGatewayConfig().Relays[ch-1], power)
}
func setRelayEndpoint(ctx context.Context, endpoint string, power bool) (map[string]interface{}, error) {
	state, err := gatewayRequest(ctx, endpoint, map[string]interface{}{"power": power})
	if err != nil {
		return nil, err
	}
	actual, ok := state["power"].(bool)
	if !ok || actual != power {
		return nil, fmt.Errorf("relay did not confirm requested power state")
	}
	return state, nil
}
func ReadGateway(ctx context.Context, kind string) (map[string]interface{}, error) {
	cfg := GetGatewayConfig()
	endpoint := ""
	switch kind {
	case "sensor":
		endpoint = cfg.SensorURL
	case "nfc":
		endpoint = cfg.NFCURL
	case "scale":
		return ReadScale(ctx, ScaleConfiguration{Endpoint: cfg.ScaleURL})
	default:
		return nil, fmt.Errorf("unknown hardware kind")
	}
	state, err := gatewayRequest(ctx, endpoint, nil)
	if err != nil {
		return nil, err
	}
	switch kind {
	case "sensor":
		v, ok := state["moisture_pct"].(float64)
		if !ok || v < 0 || v > 100 {
			return nil, fmt.Errorf("sensor response requires moisture_pct from 0 to 100")
		}
	case "nfc":
		uid, ok := state["tag_id"].(string)
		if !ok || strings.TrimSpace(uid) == "" {
			return nil, fmt.Errorf("no NFC tag is present")
		}
	}
	return state, nil
}

// ReadScale uses a captured configuration and can only issue a telemetry GET.
// The legacy IoT handler and Workspace share this validation and HTTP client.
func ReadScale(ctx context.Context, cfg ScaleConfiguration) (map[string]interface{}, error) {
	state, err := gatewayRequest(ctx, cfg.Endpoint, nil)
	if err != nil {
		return nil, err
	}
	v, ok := state["weight_kg"].(float64)
	if !ok || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, invalidGatewayData{fmt.Errorf("scale response requires a non-negative weight_kg")}
	}
	return state, nil
}

func TareScale(ctx context.Context) (map[string]interface{}, error) {
	state, err := gatewayRequest(ctx, GetGatewayConfig().ScaleURL, map[string]interface{}{"action": "tare"})
	if err != nil {
		return nil, err
	}
	weight, ok := state["weight_kg"].(float64)
	if !ok || weight != 0 {
		return nil, fmt.Errorf("scale did not confirm a zero reading")
	}
	return state, nil
}
