//go:build windows

package wan

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
)

// Use the same native composition as main, exclusively on generated temporary
// files. No real backend, profile, credentials or adapter is used.
func guardedNativePreference(t *testing.T, ws *WanService, path string) *int {
	t.Helper()
	calls := new(int)
	if err := ws.ConfigurePreferenceStore(path, func(got string) (localfile.Store, error) {
		(*calls)++
		if got != path {
			t.Error("native preference factory received another path")
		}
		if err := config.PrepareLocalFileParent(got, 0755); err != nil {
			return nil, err
		}
		return config.NewBoundedLocalFileStore(got, PreferenceMaxBytes), nil
	}); err != nil || *calls != 0 {
		t.Fatal("native preference binding failed or performed early I/O")
	}
	return calls
}

func guardedPreferenceNames(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal("cannot inspect generated preference directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func writeGuardedPreferenceFixture(t *testing.T, path string, cfg WanConfig) []byte {
	t.Helper()
	body, err := json.Marshal(cfg)
	if err != nil || os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot prepare generated native preference")
	}
	return body
}

func assertGuardedPreferenceBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("guarded operation changed the preserved preference bytes")
	}
}

func TestGuardedPreferenceNativeFirstUseAndExactJSON(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	root := t.TempDir()
	path := filepath.Join(root, "new-profile", "NearMitra", "wan_config.json")
	calls := guardedNativePreference(t, ws, path)
	if len(guardedPreferenceNames(t, root)) != 0 {
		t.Fatal("native binding created the first-use parent")
	}
	loaded, err := ws.loadConfig()
	if err != nil || loaded || *calls != 1 || ws.running || requests.Load() != 0 {
		t.Fatal("native first-use read changed saved-absence semantics or started WAN")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("native first-use read wrote a canonical preference")
	}
	sentinel := []byte("unrelated predictable stage sentinel")
	if err := os.WriteFile(path+".tmp", sentinel, 0600); err != nil {
		t.Fatal("cannot prepare unrelated stage sentinel")
	}
	if ws.Stop() != nil || ws.SetDiscoveryMode(ModePrivateGhost) != nil || *calls != 1 {
		t.Fatal("native first publication or replacement failed")
	}
	wantCfg := WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: endpoint}
	want, _ := json.MarshalIndent(wantCfg, "", "  ")
	assertGuardedPreferenceBytes(t, path, want)
	assertGuardedPreferenceBytes(t, path+".tmp", sentinel)
	if names := guardedPreferenceNames(t, filepath.Dir(path)); !reflect.DeepEqual(names, []string{"wan_config.json", "wan_config.json.lock-v1", "wan_config.json.tmp"}) {
		t.Fatal("successful publication retained owned stages or recovery artifacts")
	}
	restarted := startupService(endpoint)
	t.Cleanup(restarted.Shutdown)
	guardedNativePreference(t, restarted, path)
	if loaded, err := restarted.loadConfig(); err != nil || !loaded || restarted.config != wantCfg || restarted.running || requests.Load() != 0 {
		t.Fatal("native restart changed the saved OFF/privacy preference")
	}
}

func TestGuardedPreferenceNativePendingBarrier(t *testing.T) {
	for _, existing := range []bool{false, true} {
		t.Run(map[bool]string{false: "absent canonical", true: "existing canonical"}[existing], func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			root := t.TempDir()
			path := filepath.Join(root, "wan_config.json")
			var before []byte
			if existing {
				before = writeGuardedPreferenceFixture(t, path, WanConfig{InternetModeEnabled: true, FirebaseRTDBUrl: endpoint})
			}
			marker := []byte("generated pending evidence; never automatically repaired")
			if err := os.WriteFile(path+".pending-v1", marker, 0600); err != nil {
				t.Fatal("cannot prepare temporary recovery marker")
			}
			names := guardedPreferenceNames(t, root)
			guardedNativePreference(t, ws, path)
			ws.Init()
			if ws.running || ws.config.InternetModeEnabled || requests.Load() != 0 || ws.Start() != ErrPreference || ws.Stop() != ErrPreference || ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference {
				t.Fatal("pending evidence allowed preference publication or WAN startup")
			}
			assertGuardedPreferenceBytes(t, path+".pending-v1", marker)
			if existing {
				assertGuardedPreferenceBytes(t, path, before)
			} else if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Fatal("pending evidence created an absent canonical preference")
			}
			if !reflect.DeepEqual(names, guardedPreferenceNames(t, root)) {
				t.Fatal("pending refusal changed or removed recovery artifacts")
			}
		})
	}
}

func TestGuardedPreferenceNativeStaleOwnerCannotOverwrite(t *testing.T) {
	first, endpoint, requests, _ := startupFixture(t)
	path := filepath.Join(t.TempDir(), "wan_config.json")
	writeGuardedPreferenceFixture(t, path, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint})
	second := startupService(endpoint)
	t.Cleanup(second.Shutdown)
	guardedNativePreference(t, first, path)
	guardedNativePreference(t, second, path)
	if _, err := first.loadConfig(); err != nil {
		t.Fatal("cannot establish first generated native revision")
	}
	if _, err := second.loadConfig(); err != nil {
		t.Fatal("cannot establish second generated native revision")
	}
	if first.SetDiscoveryMode(ModePrivateGhost) != nil {
		t.Fatal("first native owner could not publish")
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot inspect first owner's successful publication")
	}
	if second.SetDiscoveryMode(ModePinOnly) != ErrPreference || second.Stop() != ErrPreference || second.Start() != ErrPreference || second.config.DiscoveryMode != ModePinOnly || second.config.InternetModeEnabled || second.running || requests.Load() != 0 {
		t.Fatal("stale owner replaced current data or reverted its runtime safety choice")
	}
	assertGuardedPreferenceBytes(t, path, before)
}

func TestGuardedPreferenceNativeLinkedAndBusyFilesFailClosed(t *testing.T) {
	for _, scenario := range []string{"hardlink before load", "hardlink before save", "sharing before load", "sharing before save"} {
		t.Run(scenario, func(t *testing.T) {
			ws, endpoint, requests, _ := startupFixture(t)
			path := filepath.Join(t.TempDir(), "wan_config.json")
			before := writeGuardedPreferenceFixture(t, path, WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: endpoint})
			guardedNativePreference(t, ws, path)
			if strings.HasSuffix(scenario, "save") {
				if _, err := ws.loadConfig(); err != nil {
					t.Fatal("cannot load generated ordinary preference before mutation")
				}
			}
			if strings.HasPrefix(scenario, "hardlink") {
				if err := os.Link(path, path+".alias"); err != nil {
					t.Fatal("cannot create temporary hardlink fixture")
				}
			} else {
				name, err := windows.UTF16PtrFromString(path)
				if err != nil {
					t.Fatal(err)
				}
				handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
				if err != nil {
					t.Fatal("cannot acquire exclusive temporary preference handle")
				}
				defer windows.CloseHandle(handle)
				if strings.HasSuffix(scenario, "load") {
					if _, err := ws.loadConfig(); err != ErrPreference {
						t.Fatal("sharing denial became usable saved data")
					}
				} else if ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference {
					t.Fatal("sharing denial claimed a successful publication")
				}
				if err := windows.CloseHandle(handle); err != nil {
					t.Fatal("cannot release temporary sharing denial")
				}
			}
			if strings.HasPrefix(scenario, "hardlink") {
				if strings.HasSuffix(scenario, "load") {
					if _, err := ws.loadConfig(); err != ErrPreference {
						t.Fatal("hardlinked data became a usable preference")
					}
				} else if ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference {
					t.Fatal("hardlinked publication reported success")
				}
				assertGuardedPreferenceBytes(t, path+".alias", before)
			}
			if ws.Stop() != ErrPreference || ws.Start() != ErrPreference || ws.running || ws.config.InternetModeEnabled || requests.Load() != 0 {
				t.Fatal("unsupported or busy preference was retried or activated WAN")
			}
			assertGuardedPreferenceBytes(t, path, before)
		})
	}
}

func TestGuardedPreferenceNativeByteBoundAndExpansion(t *testing.T) {
	for _, over := range []bool{false, true} {
		t.Run(map[bool]string{false: "exact 8 MiB", true: "8 MiB plus one"}[over], func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			root := t.TempDir()
			path := filepath.Join(root, "wan_config.json")
			prefix := `{"internet_mode_enabled":false}`
			size := int(PreferenceMaxBytes)
			if over {
				size++
			}
			body := []byte(prefix + strings.Repeat(" ", size-len(prefix)))
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal("cannot prepare generated bounded preference")
			}
			guardedNativePreference(t, ws, path)
			loaded, err := ws.loadConfig()
			if over {
				if err != ErrPreference || loaded || ws.Stop() != ErrPreference || ws.Start() != ErrPreference {
					t.Fatal("oversized preference supplied partial data or was rewritten")
				}
				if names := guardedPreferenceNames(t, root); !reflect.DeepEqual(names, []string{"wan_config.json"}) {
					t.Fatal("known oversize reached publication artifacts")
				}
			} else if err != nil || !loaded || ws.config.InternetModeEnabled {
				t.Fatal("exact-limit saved OFF preference was rejected or changed")
			}
			assertGuardedPreferenceBytes(t, path, body)
			if ws.running || requests.Load() != 0 {
				t.Fatal("bounded read started a WAN worker")
			}
		})
	}
	t.Run("JSON escape expansion", func(t *testing.T) {
		ws, _, requests, _ := startupFixture(t)
		path := filepath.Join(t.TempDir(), "wan_config.json")
		// Literal '<' is valid saved JSON. MarshalIndent escapes each byte to
		// six bytes; a small valid input can exceed the save ceiling.
		body := []byte(`{"internet_mode_enabled":false,"firebase_rtdb_url":"` + strings.Repeat("<", int(PreferenceMaxBytes)/6+1) + `"}`)
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal("cannot prepare generated JSON expansion fixture")
		}
		writes := 0
		if err := ws.ConfigurePreferenceStore(path, func(got string) (localfile.Store, error) {
			if err := config.PrepareLocalFileParent(got, 0755); err != nil {
				return nil, err
			}
			return &guardedNativeWriteCounter{Store: config.NewBoundedLocalFileStore(got, PreferenceMaxBytes), writes: &writes}, nil
		}); err != nil {
			t.Fatal("cannot bind native expansion fixture")
		}
		if _, err := ws.loadConfig(); err != nil {
			t.Fatal("bounded input below the ceiling was rejected")
		}
		names := guardedPreferenceNames(t, filepath.Dir(path))
		if ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference || writes != 0 || ws.config.DiscoveryMode != ModePrivateGhost || ws.running || requests.Load() != 0 {
			t.Fatal("oversized serialized candidate reached native publication or reverted privacy")
		}
		if ws.Stop() != ErrPreference || writes != 0 || !reflect.DeepEqual(names, guardedPreferenceNames(t, filepath.Dir(path))) {
			t.Fatal("expansion refusal retried or changed publication artifacts")
		}
		assertGuardedPreferenceBytes(t, path, body)
	})
}

type guardedNativeWriteCounter struct {
	localfile.Store
	writes *int
}

func (s *guardedNativeWriteCounter) Write(data []byte) localfile.WriteResult {
	(*s.writes)++
	return s.Store.Write(data)
}
