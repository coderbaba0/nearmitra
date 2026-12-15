package wan

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nearmitra-windows-app/platform/windows/config"
)

// WanService manages Internet / WAN remote discovery, privacy modes, pair codes, and trusted peer relationships.
type WanService struct {
	lifeMu        sync.Mutex // Admission only; never held over state locks, I/O or waits.
	owner         *Runtime
	run           *wanRun
	managed       atomic.Bool
	activeRun     atomic.Pointer[wanRun]
	runtimePorts  *wanRuntimePorts
	operations    int // lifeMu; bounded synchronous explicit calls, no queue.
	offOperations int // lifeMu; prevent transition while a saved-OFF call drains.

	mu                  sync.RWMutex
	presenceMu          sync.Mutex
	presenceCancel      context.CancelFunc
	lastPresenceAt      time.Time
	client              *FirebaseClient
	config              WanConfig
	trustedDevices      map[string]*WanDevice
	publicDevices       map[string]*WanDevice
	pendingRequests     map[string]*WanPairRequest
	activePairCode      *WanPairCode
	isFirebaseConnected bool
	isPresenceOnline    bool
	stopChan            chan struct{}
	running             bool
	onStateChange       func(*WanState)
	preferenceErr       error
	preferenceWarning   string
	preferenceUsed      bool
	// Configure before use. The service remains the sole preference owner.
	preferences preferenceRepository
	// Configure before use; trust cache and policy still belong to this service.
	trusted        trustedRepository
	trustedUsed    bool
	trustedErr     error
	trustedWarning string
	// Process-local conflict fence for a poll staged before a local trust edit.
	// It is not persisted, an authenticated identity or a revocation guarantee.
	trustRevision uint64 // ws.mu
	// Test seam for WAN preferences only; set before use, never reenter mu.
	writeConfigFile func(string, []byte, os.FileMode) error
}

var (
	wanInstance   *WanService
	wanOnce       sync.Once
	ErrPreference = errors.New("WAN preferences could not be saved or loaded safely; this session may differ from the saved preference. Review the file before restarting.")
)

// GetWanService returns the singleton WanService instance.
func GetWanService() *WanService {
	wanOnce.Do(func() {
		wanInstance = &WanService{
			client:          NewFirebaseClient(DefaultFirebaseRTDBUrl),
			trustedDevices:  make(map[string]*WanDevice),
			publicDevices:   make(map[string]*WanDevice),
			pendingRequests: make(map[string]*WanPairRequest),
			config: WanConfig{
				InternetModeEnabled: DefaultFirebaseRTDBUrl != "",
				DiscoveryMode:       ModePublicRadar,
				FirebaseRTDBUrl:     DefaultFirebaseRTDBUrl,
			},
			stopChan: make(chan struct{}),
		}
	})
	return wanInstance
}

// Init loads persisted WAN configuration and trusted devices from disk.
func (ws *WanService) Init() {
	if ws.managed.Load() {
		return
	}
	ws.initialize(context.Background())
}

func (ws *WanService) initialize(ctx context.Context) {
	loaded, err := ws.loadConfig()
	if ctx.Err() != nil {
		return
	}
	ws.loadTrustedDevices()
	if ctx.Err() != nil {
		return
	}

	// An owner-supplied URL is required; local operation does not need Firebase.
	ws.mu.Lock()
	if endpoint := strings.TrimSpace(os.Getenv("NEARMITRA_FIREBASE_RTDB_URL")); endpoint != "" {
		ws.config.FirebaseRTDBUrl = endpoint
	}
	endpoint := ws.config.FirebaseRTDBUrl
	ws.mu.Unlock()
	client := ws.makeClient(endpoint)
	if ctx.Err() != nil {
		return
	}
	ws.mu.Lock()
	ws.client = client
	enabled := ws.config.InternetModeEnabled
	ws.mu.Unlock()
	if err != nil {
		ws.mu.Lock()
		ws.config.InternetModeEnabled = false
		ws.mu.Unlock()
		// A missing preference can use the configured owner default, but an
		// unreadable/invalid saved preference cannot authorize WAN startup.
		log.Println("[WanService] WAN disabled: saved configuration is unavailable or invalid; no automatic startup.")
		return
	}
	if ctx.Err() != nil {
		return
	}
	if client.baseURL != "" && (!loaded || enabled) {
		if ws.startRunContext(ctx, true) != nil {
			log.Println("[WanService] WAN startup refused: preferences could not be saved safely.")
		}
	}
}

func (ws *WanService) getAppDataDir() string {
	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "NearMitra")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func (ws *WanService) loadConfig() (bool, error) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.preferenceUsed = true
	if ws.preferenceErr != nil {
		return false, ws.preferenceErr
	}

	cfg, loaded, err := ws.preferenceRepositoryLocked().Load()
	if err != nil {
		ws.preferenceErr = ErrPreference
		return false, ws.preferenceErr
	}
	if !loaded {
		return false, nil
	}
	if cfg.DiscoveryMode == "" {
		cfg.DiscoveryMode = ModePublicRadar
	}
	if cfg.FirebaseRTDBUrl == "" {
		cfg.FirebaseRTDBUrl = DefaultFirebaseRTDBUrl
	}
	ws.config = cfg
	ws.client = NewFirebaseClient(cfg.FirebaseRTDBUrl)
	return true, nil
}

func (ws *WanService) saveConfigLocked() error {
	ws.preferenceUsed = true
	if ws.preferenceErr != nil {
		return ws.preferenceErr
	}
	if err := ws.preferenceRepositoryLocked().Save(ws.config); err == errPreferenceCommittedWarning {
		// Publication is established. A cleanup warning cannot turn it into a
		// failed save or discard the owner's proven choice. The store blocks
		// further writes and the existing local WAN view displays the warning.
		ws.preferenceWarning = preferenceCleanupWarning
	} else if err != nil {
		// The legacy writer may already have changed bytes. Preserve evidence
		// and never automatically retry or repair through another action.
		ws.preferenceErr = ErrPreference
	} else {
		ws.preferenceWarning = ""
	}
	return ws.preferenceErr
}

func (ws *WanService) loadTrustedDevices() {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.trustedUsed = true
	if _, guarded := ws.trusted.(*guardedTrustedRepository); guarded && ws.trustedErr != nil {
		return
	}

	list, err := ws.trustedRepositoryLocked().Load()
	if err != nil {
		if _, guarded := ws.trusted.(*guardedTrustedRepository); guarded {
			ws.trustedErr = errTrustedStorage
		}
		return // Preserve cached entries; guarded health reports the failure.
	}
	// Validate the complete staged list before changing any cached trust.
	// A JSON null entry must not panic or publish a valid prefix.
	for _, d := range list {
		if d == nil {
			log.Println("[WanService] Trusted devices were not loaded: saved list contains an invalid entry.")
			return
		}
	}
	for _, d := range list {
		copy := *d // The repository must not retain a pointer into this cache.
		copy.IsTrusted = true
		copy.IsOnline = false
		ws.trustedDevices[copy.ID] = &copy
	}
}

func (ws *WanService) saveTrustedDevicesLocked() {
	ws.trustedUsed = true
	_, guarded := ws.trusted.(*guardedTrustedRepository)
	if guarded && ws.trustedErr != nil {
		return // Never retry file I/O; RAM and backend policy remain independent.
	}
	list := make([]*WanDevice, 0, len(ws.trustedDevices))
	for _, d := range ws.trustedDevices {
		if d == nil {
			list = append(list, nil) // Retain legacy JSON-null serialization.
		} else {
			copy := *d
			list = append(list, &copy)
		}
	}
	err := ws.trustedRepositoryLocked().Save(list)
	if guarded {
		switch err {
		case errTrustedCommittedWarning:
			ws.trustedWarning = trustedCleanupWarning
		case nil:
			ws.trustedWarning = ""
		default:
			ws.trustedErr = errTrustedStorage
		}
	} // Legacy callers retain their void facade and RAM/backend ordering.
}

// Start initiates background WAN workers (presence heartbeat, pair request polling, public discovery sweep).
func (ws *WanService) Start() error { return ws.startOwnedRun() }

// Stop is explicit durable OFF. Shutdown changes runtime state only.
func (ws *WanService) Stop() error { return ws.stopOwnedRun(true) }
func (ws *WanService) Shutdown()   { _ = ws.stopOwnedRun(false) }

// SetInternetMode toggles the master WAN internet mesh.
func (ws *WanService) SetInternetMode(enable bool) error {
	if enable {
		return ws.Start()
	}
	return ws.Stop()
}

// SetDiscoveryMode updates the privacy & visibility mode (publicRadar, privateGhost, pinOnly).
func (ws *WanService) SetDiscoveryMode(mode WanDiscoveryMode) error {
	ws.mu.Lock()
	ws.config.DiscoveryMode = mode
	err := ws.saveConfigLocked()
	running := ws.running
	ws.mu.Unlock()

	if running {
		ws.requestPresenceRefresh()
	}
	return err
}

// SetOnStateChange registers a callback for WAN state notifications.
func (ws *WanService) SetOnStateChange(cb func(*WanState)) {
	ws.mu.Lock()
	ws.onStateChange = cb
	ws.mu.Unlock()
}

// GetState returns the current complete runtime snapshot.
func (ws *WanService) GetState() *WanState {
	ws.mu.RLock()
	defer ws.mu.RUnlock()

	cfg := config.Get().GetConfig()

	publicList := make([]*WanDevice, 0, len(ws.publicDevices))
	for _, d := range ws.publicDevices {
		if d.ID == cfg.DeviceID || ws.trustedDevices[d.ID] != nil {
			continue
		}
		cp := *d
		cp.IsOnline = presenceAlive(cp.IsOnline, cp.Platform, cp.LastSeen, cp.PresenceLeaseMs, time.Now())
		if !cp.IsOnline {
			continue
		}
		publicList = append(publicList, &cp)
	}

	trustedList := make([]*WanDevice, 0, len(ws.trustedDevices))
	for _, d := range ws.trustedDevices {
		cp := *d
		cp.IsOnline = presenceAlive(cp.IsOnline, cp.Platform, cp.LastSeen, cp.PresenceLeaseMs, time.Now())
		trustedList = append(trustedList, &cp)
	}

	reqList := make([]*WanPairRequest, 0, len(ws.pendingRequests))
	for _, r := range ws.pendingRequests {
		cp := *r
		reqList = append(reqList, &cp)
	}

	var activeCode *WanPairCode
	if ws.activePairCode != nil {
		if time.Now().UnixMilli() < ws.activePairCode.ExpiresAt && !ws.activePairCode.Used {
			cp := *ws.activePairCode
			activeCode = &cp
		}
	}

	return &WanState{
		TrustedStorageError:   ws.trustedStorageErrorLocked(),
		TrustedStorageWarning: ws.trustedWarning,
		PreferenceError:       ws.preferenceErrorLocked(),
		PreferenceWarning:     ws.preferenceWarning,
		InternetModeEnabled:   ws.config.InternetModeEnabled,
		DiscoveryMode:         ws.config.DiscoveryMode,
		IsFirebaseConnected:   ws.isFirebaseConnected && time.Since(ws.lastPresenceAt) < desktopPresenceLease,
		IsPresenceOnline:      ws.isPresenceOnline && time.Since(ws.lastPresenceAt) < desktopPresenceLease,
		MyDeviceID:            cfg.DeviceID,
		MyDeviceName:          cfg.DeviceName,
		MyAvatarEmoji:         cfg.AvatarEmoji,
		PublicDevices:         publicList,
		TrustedDevices:        trustedList,
		ActivePairCode:        activeCode,
		PendingRequests:       reqList,
	}
}

func (ws *WanService) preferenceErrorLocked() string {
	if ws.preferenceErr == nil {
		return ""
	}
	if _, guarded := ws.preferences.(*guardedPreferenceRepository); guarded {
		return guardedPreferenceFailure
	}
	return ErrPreference.Error()
}

// AddTrustedDevice adds a device to the trusted devices map and saves to disk.
func (ws *WanService) AddTrustedDevice(d *WanDevice) {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	ws.trustRevision++
	d.IsTrusted = true
	ws.trustedDevices[d.ID] = d
	delete(ws.publicDevices, d.ID)
	ws.saveTrustedDevicesLocked()
}
