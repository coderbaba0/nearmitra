package wan

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWANPreferenceCorruptionCannotBeRewrittenByLaterActions(t *testing.T) {
	for _, body := range []string{`not JSON`, `null`, `{}`, `{"internet_mode_enabled":"false"}`} {
		t.Run(body, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			path := filepath.Join(ws.getAppDataDir(), "wan_config.json")
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			ws.Init()
			ws.SetDiscoveryMode(ModePrivateGhost)
			ws.Stop()
			if ws.Start() != ErrPreference {
				t.Fatal("invalid preferences allowed WAN start")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, []byte(body)) || ws.running || ws.config.InternetModeEnabled || requests.Load() != 0 {
				t.Fatal("later WAN action repaired/overwrote invalid preferences or activated WAN")
			}
		})
	}
}

func TestWANPreferenceFailedOnNeverStartsOrRetriesWrites(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	path, before := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint})
	ws.Init()
	writes := 0
	ws.writeConfigFile = func(name string, body []byte, mode os.FileMode) error {
		writes++
		var candidate WanConfig
		if name != path || mode != 0644 || json.Unmarshal(body, &candidate) != nil || !candidate.InternetModeEnabled {
			t.Error("ON did not reach the existing preference writer contract")
		}
		return errors.New("private generated write failure")
	}
	if ws.SetInternetMode(true) != ErrPreference || ws.running || ws.config.InternetModeEnabled || writes != 1 || requests.Load() != 0 {
		t.Fatal("failed ON launched workers or hid its persistence failure")
	}
	if ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference || ws.config.DiscoveryMode != ModePrivateGhost || ws.Stop() != ErrPreference || ws.Start() != ErrPreference || writes != 1 {
		t.Fatal("failed owner retried writes or reverted runtime privacy/OFF")
	}
	ws.Shutdown()
	if writes != 1 || requests.Load() != 0 {
		t.Fatal("shutdown retried preferences or disabled WAN contacted backend")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("failed writer changed the original saved preferences")
	}
}

func TestWANPreferencePartialWriteStillStopsAndCleansPresence(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	path, _ := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint})
	ws.Init()
	ws.running, ws.config.InternetModeEnabled, ws.isFirebaseConnected, ws.isPresenceOnline = true, true, true, true
	ws.stopChan = make(chan struct{})
	stopped := ws.stopChan
	cancelled, writes := false, 0
	ws.presenceCancel = func() { cancelled = true }
	partial := []byte(`{"internet_mode_enabled":`)
	ws.writeConfigFile = func(name string, _ []byte, mode os.FileMode) error {
		writes++
		if err := os.WriteFile(name, partial, mode); err != nil {
			t.Fatal(err)
		}
		return errors.New("private partial write failure")
	}
	if ws.Stop() != ErrPreference || ws.running || ws.config.InternetModeEnabled || ws.isFirebaseConnected || ws.isPresenceOnline || !cancelled {
		t.Fatal("save failure prevented runtime OFF/cancellation")
	}
	select {
	case <-stopped:
	default:
		t.Fatal("save failure did not close the runtime generation")
	}
	if requests.Load() != 2 {
		t.Fatal("failed OFF did not attempt the existing offline presence cleanup")
	}
	if ws.SetDiscoveryMode(ModePinOnly) != ErrPreference || ws.SetInternetMode(true) != ErrPreference || ws.Stop() != ErrPreference || writes != 1 || requests.Load() != 2 {
		t.Fatal("partial-write owner retried, restarted or duplicated cleanup")
	}
	ws.Shutdown()
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, partial) || writes != 1 {
		t.Fatal("another action repaired or overwrote partial-write evidence")
	}
}

func TestWANPreferenceReadFailureRemainsBlockedAfterManualFileChange(t *testing.T) {
	ws, _, requests, _ := startupFixture(t)
	path := filepath.Join(ws.getAppDataDir(), "wan_config.json")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	ws.Init()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference || ws.Stop() != ErrPreference || ws.Start() != ErrPreference || requests.Load() != 0 {
		t.Fatal("unreadable preference owner retried after the path changed")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("failed preference owner recreated the removed fixture")
	}
}

func TestWANPreferenceSharingDenialIsStickyAndPreservesBytes(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	path, before := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint})
	ws.Init()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal("cannot hold generated preference fixture")
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = windows.CloseHandle(handle)
		}
	})
	if ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference {
		t.Fatal("sharing-denied writer reported success")
	}
	_ = windows.CloseHandle(handle)
	closed = true
	if ws.Stop() != ErrPreference || ws.Start() != ErrPreference || ws.config.DiscoveryMode != ModePrivateGhost || requests.Load() != 0 {
		t.Fatal("released sharing denial silently retried or reverted RAM")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("sharing-denied action changed saved bytes")
	}
}

func TestWANPreferenceFailedImplicitStartStopsPairingBeforeBackend(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
	ws.Init()
	ws.writeConfigFile = func(string, []byte, os.FileMode) error { return errors.New("generated failure") }
	if _, err := ws.GeneratePairCode(); err != ErrPreference {
		t.Fatal("pair-code generation ignored failed implicit start")
	}
	if _, err := ws.ClaimPairCode("123456"); err != ErrPreference {
		t.Fatal("claim ignored failed implicit start")
	}
	if _, err := ws.SendDirectPairRequest("generated-peer", "Generated", "windows", "PC"); err != ErrPreference {
		t.Fatal("direct pair ignored failed implicit start")
	}
	if requests.Load() != 0 || ws.activePairCode != nil || len(ws.pendingRequests) != 0 || ws.running {
		t.Fatal("failed implicit start caused backend or pairing state effects")
	}
}

func TestWANPreferenceShutdownNeverSavesAndFailedOffMayLeaveSavedOn(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	path, before := saveStartupFixture(t, ws, WanConfig{InternetModeEnabled: true, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint})
	// Model an already stopped runtime; shutdown preserves its saved ON choice.
	ws.config.InternetModeEnabled = true
	writes := 0
	ws.writeConfigFile = func(string, []byte, os.FileMode) error { writes++; return errors.New("generated failure") }
	ws.Shutdown()
	if writes != 0 || !ws.config.InternetModeEnabled {
		t.Fatal("shutdown changed the preference or wrote it")
	}
	if ws.Stop() != ErrPreference || ws.config.InternetModeEnabled || writes != 1 {
		t.Fatal("failed explicit OFF did not apply to this runtime")
	}
	ws.Shutdown()
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) || writes != 1 || requests.Load() != 0 {
		t.Fatal("failed OFF or shutdown rewrote the previous saved ON preference")
	}
}
