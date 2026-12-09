package wan

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type trustedRepositoryFixture struct {
	list    []*WanDevice
	loadErr error
	saveErr error
	loads   int
	saves   int
	saved   []*WanDevice
	onSave  func([]*WanDevice)
}

func (r *trustedRepositoryFixture) Load() ([]*WanDevice, error) {
	r.loads++
	return r.list, r.loadErr
}

func (r *trustedRepositoryFixture) Save(list []*WanDevice) error {
	r.saves++
	r.saved = list
	if r.onSave != nil {
		r.onSave(list)
	}
	return r.saveErr
}

func trustedRepositoryDevice(id, name string) *WanDevice {
	return &WanDevice{ID: id, Name: name, Platform: "windows", AvatarEmoji: "fixture", IsOnline: true, LastSeen: time.Date(2026, 12, 8, 8, 0, 0, 0, time.UTC), PresenceLeaseMs: 75000, UnreadCount: 3}
}

func TestTrustedRepositoryLoadDetachesAndPreservesCacheMerge(t *testing.T) {
	first := trustedRepositoryDevice("same", "first")
	last := trustedRepositoryDevice("same", "last")
	added := trustedRepositoryDevice("new", "added")
	repo := &trustedRepositoryFixture{list: []*WanDevice{first, added, last}}
	ws := startupService("https://unused-fixture.invalid")
	ws.trusted = repo
	untouched := trustedRepositoryDevice("untouched", "keep current flags")
	ws.trustedDevices[untouched.ID] = untouched
	ws.loadTrustedDevices()
	if repo.loads != 1 || repo.saves != 0 || len(ws.trustedDevices) != 3 || ws.trustedDevices[untouched.ID] != untouched || !untouched.IsOnline || untouched.IsTrusted {
		t.Fatal("load cleared or normalized unrelated cache entries or saved the list")
	}
	for id, source := range map[string]*WanDevice{"same": last, "new": added} {
		want := *source
		want.IsTrusted, want.IsOnline = true, false
		got := ws.trustedDevices[id]
		if got == source || !reflect.DeepEqual(*got, want) {
			t.Fatal("saved fields, last-duplicate-wins normalization or detachment changed")
		}
	}
	if last.IsTrusted || !last.IsOnline || added.IsTrusted || !added.IsOnline {
		t.Fatal("load normalization mutated repository-owned values")
	}
	last.Name = "repository mutation"
	if ws.trustedDevices["same"].Name != "last" {
		t.Fatal("retained repository pointer changed the cache")
	}
	ws.trustedDevices["new"].Name = "cache mutation"
	if added.Name != "added" {
		t.Fatal("cache pointer changed retained repository values")
	}
}

func TestTrustedRepositoryLoadFailureAndWholeListValidation(t *testing.T) {
	for _, scenario := range []string{"read failure with prefix", "null first", "null middle", "null last", "nil list", "empty list"} {
		t.Run(scenario, func(t *testing.T) {
			logs := capturePairingLogs(t)
			newRow := trustedRepositoryDevice("new", "not a valid prefix commit")
			repo := &trustedRepositoryFixture{list: []*WanDevice{newRow}}
			wantLog := ""
			switch scenario {
			case "read failure with prefix":
				repo.loadErr = errors.New("private fixture read failure")
			case "null first":
				repo.list = []*WanDevice{nil, newRow}
			case "null middle":
				repo.list = []*WanDevice{newRow, nil, newRow}
			case "null last":
				repo.list = []*WanDevice{newRow, nil}
			case "nil list":
				repo.list = nil
			case "empty list":
				repo.list = []*WanDevice{}
			}
			if scenario == "null first" || scenario == "null middle" || scenario == "null last" {
				wantLog = "[WanService] Trusted devices were not loaded: saved list contains an invalid entry.\n"
			}
			ws := startupService("https://unused-fixture.invalid")
			ws.trusted = repo
			existing := trustedRepositoryDevice("cached", "unchanged")
			before := *existing
			ws.trustedDevices[existing.ID] = existing
			ws.loadTrustedDevices()
			if len(ws.trustedDevices) != 1 || ws.trustedDevices[existing.ID] != existing || !reflect.DeepEqual(*existing, before) || repo.loads != 1 || repo.saves != 0 || logs.text() != wantLog || ws.preferenceErr != nil {
				t.Fatal("failed/no-op load changed cache, saved data, preference errors or diagnostics")
			}
			if scenario == "read failure with prefix" {
				repo.loadErr = nil
				ws.loadTrustedDevices()
				if repo.loads != 2 || ws.trustedDevices["new"] == nil {
					t.Fatal("legacy explicit trust reread was incorrectly made sticky")
				}
			}
		})
	}
}

func TestTrustedRepositorySaveDetachesAndRetainsSilentErrorFacade(t *testing.T) {
	logs := capturePairingLogs(t)
	ws := startupService("https://unused-fixture.invalid")
	repo := &trustedRepositoryFixture{saveErr: errors.New("private fixture save error"), onSave: func(list []*WanDevice) {
		list[0].Name = "changed by repository"
		list[0].IsTrusted = false
	}}
	ws.trusted = repo
	incoming := trustedRepositoryDevice("added", "original")
	ws.publicDevices[incoming.ID] = incoming
	ws.AddTrustedDevice(incoming) // Actual admission facade still has no error result.
	if repo.saves != 1 || len(repo.saved) != 1 || repo.saved[0] == incoming || ws.trustedDevices[incoming.ID] != incoming || incoming.Name != "original" || !incoming.IsTrusted || ws.publicDevices[incoming.ID] != nil || logs.text() != "" || ws.preferenceErr != nil {
		t.Fatal("save port mutated cache, widened error behavior or changed existing add semantics")
	}
	incoming.Name = "later cache mutation"
	if repo.saved[0].Name != "changed by repository" {
		t.Fatal("retained save pointer aliases the service cache")
	}
	ws.mu.Lock()
	ws.saveTrustedDevicesLocked()
	ws.mu.Unlock()
	if repo.saves != 2 {
		t.Fatal("legacy silent failure was made sticky or automatically retried")
	}
}

func TestTrustedRepositorySavePreservesEmptyAndNullEntryShape(t *testing.T) {
	ws := startupService("https://unused-fixture.invalid")
	repo := &trustedRepositoryFixture{}
	ws.trusted = repo
	ws.mu.Lock()
	ws.saveTrustedDevicesLocked()
	ws.mu.Unlock()
	if repo.saved == nil || len(repo.saved) != 0 {
		t.Fatal("empty cache no longer saves an empty array")
	}
	ws.trustedDevices["legacy-null"] = nil
	ws.mu.Lock()
	ws.saveTrustedDevicesLocked()
	ws.mu.Unlock()
	if len(repo.saved) != 1 || repo.saved[0] != nil {
		t.Fatal("nil cached row no longer retains its JSON-null representation")
	}
}

func TestTrustedRepositoryFileAdapterLegacyJSONParity(t *testing.T) {
	for _, scenario := range []struct {
		name, body string
		valid      bool
	}{
		{"top-level null", "null", true}, {"empty array", "[]", true}, {"null entry", "[null]", true},
		{"legacy fields", `[{"id":"same","name":"first","is_online":true,"is_trusted":false},{"id":"same","name":"last","future":7}]`, true},
		{"empty", "", false}, {"bad JSON", "invalid", false}, {"bad top-level", "{}", false},
		{"bad entry", `[{"id":"prefix"},123]`, false}, {"trailing", "[]{}", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "wan_trusted.json")
			if err := os.WriteFile(path, []byte(scenario.body), 0600); err != nil {
				t.Fatal(err)
			}
			list, err := (fileTrustedRepository{path: path}).Load()
			if scenario.valid {
				var want []*WanDevice
				if json.Unmarshal([]byte(scenario.body), &want) != nil || err != nil || !reflect.DeepEqual(list, want) {
					t.Fatal("adapter changed legacy JSON decoding or nil semantics")
				}
			} else if err != errTrustedStorage || list != nil {
				t.Fatal("invalid JSON exposed a partially decoded list")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, []byte(scenario.body)) {
				t.Fatal("trusted read rewrote existing bytes")
			}
		})
	}
	t.Run("missing and directory", func(t *testing.T) {
		root := t.TempDir()
		for _, path := range []string{filepath.Join(root, "absent.json"), root} {
			if list, err := (fileTrustedRepository{path: path}).Load(); list != nil || err != errTrustedStorage {
				t.Fatal("file read failure did not remain an unavailable list")
			}
		}
	})
}

func TestTrustedRepositoryFileAdapterExactSaveAndNoRepair(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wan_trusted.json")
	list := []*WanDevice{trustedRepositoryDevice("saved", "all supported fields"), nil}
	for _, rows := range [][]*WanDevice{list, nil, {}} {
		want, err := json.MarshalIndent(rows, "", "  ")
		if err != nil || (fileTrustedRepository{path: path}).Save(rows) != nil {
			t.Fatal("cannot save generated list")
		}
		actual, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(actual, want) {
			t.Fatal("adapter changed the existing encoded bytes")
		}
		loaded, err := (fileTrustedRepository{path: path}).Load()
		if err != nil || !reflect.DeepEqual(loaded, rows) {
			t.Fatal("actual file roundtrip changed saved device fields or nils")
		}
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	bad := trustedRepositoryDevice("bad-time", "marshal failure")
	bad.LastSeen = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
	if (fileTrustedRepository{path: path}).Save([]*WanDevice{bad}) != errTrustedStorage {
		t.Fatal("unserializable value was accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("failed encoding modified existing bytes")
	}
	if (fileTrustedRepository{path: t.TempDir()}).Save(list) != errTrustedStorage {
		t.Fatal("unwritable directory path was accepted")
	}
}

func TestTrustedRepositoryInjectedErrorsNeverFallBackToFile(t *testing.T) {
	profile := t.TempDir()
	t.Setenv("LOCALAPPDATA", profile)
	ws := startupService("https://unused-fixture.invalid")
	path := filepath.Join(ws.getAppDataDir(), "wan_trusted.json")
	before := []byte(`[{"id":"must-not-load","name":"original bytes"}]`)
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	repo := &trustedRepositoryFixture{loadErr: errors.New("private load fault"), saveErr: errors.New("private save fault")}
	ws.trusted = repo
	ws.loadTrustedDevices()
	ws.AddTrustedDevice(trustedRepositoryDevice("cached-only", "not saved"))
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) || repo.loads != 1 || repo.saves != 1 || ws.trustedDevices["must-not-load"] != nil || ws.trustedDevices["cached-only"] == nil {
		t.Fatal("failed injected repository used a file fallback or rolled back existing RAM behavior")
	}
}

func TestTrustedRepositoryDefaultAdapterUsesCurrentPath(t *testing.T) {
	first := t.TempDir()
	t.Setenv("LOCALAPPDATA", first)
	ws := startupService("https://unused-fixture.invalid")
	ws.loadTrustedDevices()
	second := t.TempDir()
	t.Setenv("LOCALAPPDATA", second)
	ws.AddTrustedDevice(trustedRepositoryDevice("new", "new profile path"))
	path := filepath.Join(second, "NearMitra", "wan_trusted.json")
	rows, err := (fileTrustedRepository{path: path}).Load()
	if err != nil || len(rows) != 1 || rows[0].ID != "new" || !rows[0].IsTrusted {
		t.Fatal("default repository retained an old path or changed add/save behavior")
	}
	if _, err := os.Lstat(filepath.Join(first, "NearMitra", "wan_trusted.json")); !os.IsNotExist(err) {
		t.Fatal("default save unexpectedly used the previous path")
	}
}
