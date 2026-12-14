//go:build windows

package wan

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
)

type nativeTrustedCounts struct{ factories, writes int }

type nativeTrustedStore struct {
	localfile.Store
	counts *nativeTrustedCounts
}

func (s nativeTrustedStore) Write(data []byte) localfile.WriteResult {
	s.counts.writes++
	return s.Store.Write(data)
}

// Exercise the production native composition on generated files only. The
// fixture's backend is loopback; no WAN workers or actual grants are started.
func bindNativeTrusted(t *testing.T, ws *WanService, path string) *nativeTrustedCounts {
	t.Helper()
	counts := new(nativeTrustedCounts)
	if err := ws.ConfigureTrustedStore(path, func(got string) (localfile.Store, error) {
		counts.factories++
		if got != path {
			t.Error("native trust factory received another path")
		}
		if err := config.PrepareLocalFileParent(got, 0755); err != nil {
			return nil, err
		}
		return nativeTrustedStore{config.NewBoundedLocalFileStore(got, TrustedMaxBytes), counts}, nil
	}); err != nil || counts.factories != 0 {
		t.Fatal("native trust binding failed or performed early I/O")
	}
	return counts
}

func nativeTrustedHealth(t *testing.T, ws *WanService, failed bool) {
	t.Helper()
	errText, warning := ws.TrustedStorageHealth()
	if (errText != "") != failed || warning != "" || strings.Contains(errText, "private-generated") || ws.preferenceErr != nil || ws.running {
		t.Fatal("local trust health was missing, raw, or changed preference/runtime state")
	}
}

func nativeTrustedBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("native trust operation changed preserved file bytes")
	}
}

func nativeTrustedDocument(t *testing.T, path string) []byte {
	t.Helper()
	body := []byte(`[{"id":"saved-peer","name":"private-generated-name","is_online":true,"is_trusted":false,"unread_count":7}]`)
	if err := os.WriteFile(path, body, 0600); err != nil {
		t.Fatal("cannot prepare generated native trust document")
	}
	return body
}

func TestGuardedTrustedNativeFirstUseExactJSONAndRestart(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	root := t.TempDir()
	path := filepath.Join(root, "new-profile", "NearMitra", "wan_trusted.json")
	counts := bindNativeTrusted(t, ws, path)
	if names := guardedPreferenceNames(t, root); len(names) != 0 {
		t.Fatal("native trust binding created a first-use parent")
	}
	ws.loadTrustedDevices()
	nativeTrustedHealth(t, ws, false)
	if counts.factories != 1 || counts.writes != 0 || len(ws.trustedDevices) != 0 {
		t.Fatal("first-use read created trust or wrote a document")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("first-use read created the canonical file")
	}
	sentinel := []byte("generated independent scratch; never a trusted record")
	if err := os.WriteFile(path+".tmp", sentinel, 0600); err != nil {
		t.Fatal("cannot prepare unrelated native scratch")
	}
	device := trustedRepositoryDevice("saved-peer", "generated saved peer")
	ws.AddTrustedDevice(device)
	nativeTrustedHealth(t, ws, false)
	want, err := json.MarshalIndent([]*WanDevice{device}, "", "  ")
	if err != nil || counts.writes != 1 || counts.factories != 1 || requests.Load() != 0 {
		t.Fatal("one local trust save repeated I/O or contacted a backend")
	}
	nativeTrustedBytes(t, path, want)
	nativeTrustedBytes(t, path+".tmp", sentinel)
	if names := guardedPreferenceNames(t, filepath.Dir(path)); !reflect.DeepEqual(names, []string{"wan_trusted.json", "wan_trusted.json.lock-v1", "wan_trusted.json.tmp"}) {
		t.Fatal("successful native trust save retained unexpected recovery stages")
	}
	restarted := startupService(endpoint)
	t.Cleanup(restarted.Shutdown)
	bindNativeTrusted(t, restarted, path)
	restarted.loadTrustedDevices()
	nativeTrustedHealth(t, restarted, false)
	loaded := restarted.trustedDevices[device.ID]
	if loaded == nil || loaded == device || !loaded.IsTrusted || loaded.IsOnline || loaded.Name != device.Name || loaded.UnreadCount != device.UnreadCount || requests.Load() != 0 {
		t.Fatal("native restart changed saved fields or local trust normalization")
	}
	nativeTrustedBytes(t, path, want)
}

func TestGuardedTrustedNativePendingAndInvalidInputsPreserveCache(t *testing.T) {
	for _, scenario := range []string{"pending absent", "pending existing", "invalid JSON", "null entry", "wrong entry type"} {
		t.Run(scenario, func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			path := filepath.Join(t.TempDir(), "wan_trusted.json")
			var before []byte
			if scenario != "pending absent" {
				before = nativeTrustedDocument(t, path)
			}
			switch scenario {
			case "invalid JSON":
				before = []byte(`[{"id":"partial"},`)
			case "null entry":
				before = []byte(`[{"id":"partial"},null]`)
			case "wrong entry type":
				before = []byte(`[{"id":"partial"},123]`)
			}
			if before != nil {
				if err := os.WriteFile(path, before, 0600); err != nil {
					t.Fatal("cannot prepare invalid generated trust input")
				}
			}
			marker := []byte("generated pending trust evidence; no automatic repair")
			if strings.HasPrefix(scenario, "pending") {
				if err := os.WriteFile(path+".pending-v1", marker, 0600); err != nil {
					t.Fatal("cannot prepare generated trust recovery barrier")
				}
			}
			cached := trustedRepositoryDevice("cached-peer", "existing cached value")
			ws.trustedDevices[cached.ID] = cached
			counts := bindNativeTrusted(t, ws, path)
			ws.loadTrustedDevices()
			nativeTrustedHealth(t, ws, true)
			if len(ws.trustedDevices) != 1 || ws.trustedDevices[cached.ID] != cached {
				t.Fatal("failed load published a prefix or cleared warm RAM trust")
			}
			ws.AddTrustedDevice(trustedRepositoryDevice("session-only", "current session choice"))
			ws.loadTrustedDevices()
			if ws.trustedDevices["session-only"] == nil || counts.factories != 1 || counts.writes != 0 || requests.Load() != 0 {
				t.Fatal("blocked trust owner retried disk, changed RAM-first behavior or started WAN")
			}
			if before == nil {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal("pending evidence created an absent canonical trust file")
				}
			} else {
				nativeTrustedBytes(t, path, before)
			}
			if strings.HasPrefix(scenario, "pending") {
				nativeTrustedBytes(t, path+".pending-v1", marker)
			}
		})
	}
}

func TestGuardedTrustedNativeStaleOwnerCannotOverwrite(t *testing.T) {
	first, endpoint, requests, _ := startupFixture(t)
	path := filepath.Join(t.TempDir(), "wan_trusted.json")
	nativeTrustedDocument(t, path)
	second := startupService(endpoint)
	t.Cleanup(second.Shutdown)
	bindNativeTrusted(t, first, path)
	secondCounts := bindNativeTrusted(t, second, path)
	first.loadTrustedDevices()
	second.loadTrustedDevices()
	first.AddTrustedDevice(trustedRepositoryDevice("first-new-peer", "first owner's choice"))
	nativeTrustedHealth(t, first, false)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot inspect first owner's saved trust")
	}
	second.AddTrustedDevice(trustedRepositoryDevice("stale-peer", "second current-session choice"))
	nativeTrustedHealth(t, second, true)
	second.AddTrustedDevice(trustedRepositoryDevice("later-peer", "no automatic save retry"))
	if second.trustedDevices["stale-peer"] == nil || second.trustedDevices["later-peer"] == nil || secondCounts.writes != 1 || secondCounts.factories != 1 || requests.Load() != 0 {
		t.Fatal("stale save overwrote data, retried publication or changed RAM-first trust")
	}
	nativeTrustedBytes(t, path, before)
}

func TestGuardedTrustedNativeUnsupportedAndBusyFiles(t *testing.T) {
	for _, kind := range []string{"hardlink", "readonly", "sharing", "symlink"} {
		for _, afterLoad := range []bool{false, true} {
			t.Run(kind+map[bool]string{false: " before load", true: " before save"}[afterLoad], func(t *testing.T) {
				ws, _, requests, _ := startupFixture(t)
				path := filepath.Join(t.TempDir(), "wan_trusted.json")
				before := nativeTrustedDocument(t, path)
				counts := bindNativeTrusted(t, ws, path)
				if afterLoad {
					ws.loadTrustedDevices()
					nativeTrustedHealth(t, ws, false)
				}
				release := func() {}
				switch kind {
				case "hardlink":
					if err := os.Link(path, path+".alias"); err != nil {
						t.Fatal("cannot prepare generated trust hardlink")
					}
				case "readonly":
					if err := os.Chmod(path, 0400); err != nil {
						t.Fatal("cannot prepare generated readonly trust file")
					}
					t.Cleanup(func() { _ = os.Chmod(path, 0600) })
				case "sharing":
					name, err := windows.UTF16PtrFromString(path)
					if err != nil {
						t.Fatal("cannot encode generated trust path")
					}
					handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
					if err != nil {
						t.Fatal("cannot acquire temporary trust sharing denial")
					}
					closed := false
					release = func() {
						if !closed {
							closed = true
							if err := windows.CloseHandle(handle); err != nil {
								t.Error("cannot release temporary trust sharing denial")
							}
						}
					}
					defer release()
				case "symlink":
					target := path + ".target"
					if err := os.Rename(path, target); err != nil {
						t.Fatal("cannot prepare generated trust link target")
					}
					if err := os.Symlink(target, path); err != nil {
						if errors.Is(err, windows.ERROR_PRIVILEGE_NOT_HELD) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
							t.Skip("temporary symlink fixture requires unavailable privilege or filesystem support")
						}
						t.Fatal("cannot prepare generated trust link")
					}
				}
				names := guardedPreferenceNames(t, filepath.Dir(path))
				if !afterLoad {
					ws.loadTrustedDevices()
				}
				ws.AddTrustedDevice(trustedRepositoryDevice("session-only", "current session choice"))
				nativeTrustedHealth(t, ws, true)
				writes := counts.writes
				ws.AddTrustedDevice(trustedRepositoryDevice("later-peer", "no write retry"))
				release()
				if counts.factories != 1 || counts.writes != writes || writes != map[bool]int{false: 0, true: 1}[afterLoad] || ws.trustedDevices["session-only"] == nil || requests.Load() != 0 {
					t.Fatal("unsupported trust storage retried I/O, fell back or lost RAM choice")
				}
				nativeTrustedBytes(t, path, before)
				if !reflect.DeepEqual(names, guardedPreferenceNames(t, filepath.Dir(path))) {
					t.Fatal("refused native trust operation changed directory artifacts")
				}
			})
		}
	}
}

func TestGuardedTrustedNativeReadLimitAndEncodedExpansion(t *testing.T) {
	for _, over := range []bool{false, true} {
		t.Run(map[bool]string{false: "exact 8 MiB", true: "8 MiB plus one"}[over], func(t *testing.T) {
			ws, _, requests, _ := startupFixture(t)
			path := filepath.Join(t.TempDir(), "wan_trusted.json")
			prefix := `[{"id":"bounded-peer","name":"generated"}]`
			size := int(TrustedMaxBytes)
			if over {
				size++
			}
			body := []byte(prefix + strings.Repeat(" ", size-len(prefix)))
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal("cannot prepare generated bounded trust file")
			}
			counts := bindNativeTrusted(t, ws, path)
			ws.loadTrustedDevices()
			nativeTrustedHealth(t, ws, over)
			if (ws.trustedDevices["bounded-peer"] != nil) == over || counts.writes != 0 || requests.Load() != 0 {
				t.Fatal("bounded trust read changed presence, wrote data or contacted a backend")
			}
			if over {
				ws.AddTrustedDevice(trustedRepositoryDevice("session-only", "not a disk repair"))
				if counts.writes != 0 || !reflect.DeepEqual(guardedPreferenceNames(t, filepath.Dir(path)), []string{"wan_trusted.json"}) {
					t.Fatal("known oversized trust input reached native publication artifacts")
				}
			}
			nativeTrustedBytes(t, path, body)
		})
	}
	t.Run("JSON escaping expansion", func(t *testing.T) {
		ws, _, requests, _ := startupFixture(t)
		path := filepath.Join(t.TempDir(), "wan_trusted.json")
		body := []byte(`[{"id":"expanding-peer","name":"` + strings.Repeat("<", int(TrustedMaxBytes)/6+1) + `"}]`)
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal("cannot prepare generated trust expansion input")
		}
		counts := bindNativeTrusted(t, ws, path)
		ws.loadTrustedDevices()
		nativeTrustedHealth(t, ws, false)
		names := guardedPreferenceNames(t, filepath.Dir(path))
		ws.AddTrustedDevice(trustedRepositoryDevice("session-only", "no oversized publication"))
		nativeTrustedHealth(t, ws, true)
		if counts.writes != 0 || requests.Load() != 0 || !reflect.DeepEqual(names, guardedPreferenceNames(t, filepath.Dir(path))) {
			t.Fatal("oversized encoded trust candidate reached native writes or a backend")
		}
		nativeTrustedBytes(t, path, body)
	})
}

func TestGuardedTrustedNativeFailedReloadKeepsWarmCache(t *testing.T) {
	ws, _, requests, _ := startupFixture(t)
	path := filepath.Join(t.TempDir(), "wan_trusted.json")
	before := nativeTrustedDocument(t, path)
	counts := bindNativeTrusted(t, ws, path)
	ws.loadTrustedDevices()
	nativeTrustedHealth(t, ws, false)
	cached := ws.trustedDevices["saved-peer"]
	marker := []byte("generated later pending evidence")
	if err := os.WriteFile(path+".pending-v1", marker, 0600); err != nil {
		t.Fatal("cannot prepare later generated recovery evidence")
	}
	ws.loadTrustedDevices()
	nativeTrustedHealth(t, ws, true)
	ws.AddTrustedDevice(trustedRepositoryDevice("session-only", "current session only"))
	if cached == nil || ws.trustedDevices["saved-peer"] != cached || counts.factories != 1 || counts.writes != 0 || requests.Load() != 0 {
		t.Fatal("failed native reread changed warm trust or retried publication")
	}
	nativeTrustedBytes(t, path, before)
	nativeTrustedBytes(t, path+".pending-v1", marker)
}

func TestGuardedTrustedNativeFailedRemovalCanReturnAfterRestart(t *testing.T) {
	ws, endpoint, requests, _ := startupFixture(t)
	path := filepath.Join(t.TempDir(), "wan_trusted.json")
	before := nativeTrustedDocument(t, path)
	counts := bindNativeTrusted(t, ws, path)
	ws.loadTrustedDevices()
	nativeTrustedHealth(t, ws, false)
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal("cannot encode temporary removal fixture path")
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal("cannot prepare temporary failed-removal sharing denial")
	}
	closed := false
	t.Cleanup(func() {
		if !closed {
			_ = windows.CloseHandle(handle)
		}
	})
	ws.RemoveTrustedDevice("saved-peer") // Exactly the existing two loopback deletion requests.
	if err := windows.CloseHandle(handle); err != nil {
		t.Fatal("cannot release temporary removal sharing denial")
	}
	closed = true
	nativeTrustedHealth(t, ws, true)
	if ws.trustedDevices["saved-peer"] != nil || counts.writes != 1 || requests.Load() != 2 {
		t.Fatal("failed durable removal changed RAM-first/backend behavior")
	}
	nativeTrustedBytes(t, path, before)
	restarted := startupService(endpoint)
	t.Cleanup(restarted.Shutdown)
	bindNativeTrusted(t, restarted, path)
	restarted.loadTrustedDevices()
	nativeTrustedHealth(t, restarted, false)
	if restarted.trustedDevices["saved-peer"] == nil || requests.Load() != 2 {
		t.Fatal("fixture failed to preserve the old saved-trust restart limitation")
	}
	nativeTrustedBytes(t, path, before)
}
