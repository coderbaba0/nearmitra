package wan

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

type preferenceRepositoryFixture struct {
	config  WanConfig
	exists  bool
	loadErr error
	saveErr error
	loads   int
	saved   []WanConfig
}

func (r *preferenceRepositoryFixture) Load() (WanConfig, bool, error) {
	r.loads++
	return r.config, r.exists, r.loadErr
}

func (r *preferenceRepositoryFixture) Save(config WanConfig) error {
	r.saved = append(r.saved, config)
	return r.saveErr
}

func TestPreferenceRepositoryServiceLoadAndDefaults(t *testing.T) {
	for _, scenario := range []string{"absent", "saved-off", "missing-defaults"} {
		t.Run(scenario, func(t *testing.T) {
			previousDefault := DefaultFirebaseRTDBUrl
			DefaultFirebaseRTDBUrl = "https://compiled-fixture.invalid"
			t.Cleanup(func() { DefaultFirebaseRTDBUrl = previousDefault })
			before := WanConfig{InternetModeEnabled: true, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: "https://initial-fixture.invalid"}
			repo := &preferenceRepositoryFixture{exists: scenario != "absent", config: WanConfig{DiscoveryMode: ModePinOnly, FirebaseRTDBUrl: "https://saved-fixture.invalid"}}
			if scenario == "missing-defaults" {
				repo.config = WanConfig{}
			}
			ws := startupService(before.FirebaseRTDBUrl)
			ws.config, ws.preferences = before, repo
			previousClient := ws.client
			loaded, err := ws.loadConfig()
			if err != nil || loaded != repo.exists || repo.loads != 1 || len(repo.saved) != 0 || ws.preferenceErr != nil {
				t.Fatal("service did not consume exactly one typed preference read")
			}
			want := repo.config
			if scenario == "absent" {
				want = before
				if ws.client != previousClient {
					t.Fatal("first-use absence replaced the existing runtime client")
				}
			} else {
				if want.DiscoveryMode == "" {
					want.DiscoveryMode = ModePublicRadar
				}
				if want.FirebaseRTDBUrl == "" {
					want.FirebaseRTDBUrl = DefaultFirebaseRTDBUrl
				}
				if ws.client.baseURL != want.FirebaseRTDBUrl {
					t.Fatal("loaded preference did not configure the same client endpoint")
				}
			}
			if ws.config != want {
				t.Fatal("typed repository changed saved/default/absence semantics")
			}
		})
	}
}

func TestPreferenceRepositoryServiceReadFailureIsSticky(t *testing.T) {
	repo := &preferenceRepositoryFixture{exists: true, config: WanConfig{InternetModeEnabled: true}, loadErr: errors.New("private fixture read detail")}
	ws := startupService("https://unused-fixture.invalid")
	ws.preferences = repo
	before := ws.config
	if loaded, err := ws.loadConfig(); loaded || err != ErrPreference || ws.config != before {
		t.Fatal("failed read published typed contents or leaked a raw error")
	}
	repo.loadErr = nil
	if _, err := ws.loadConfig(); err != ErrPreference || ws.Start() != ErrPreference || ws.SetDiscoveryMode(ModePrivateGhost) != ErrPreference || ws.Stop() != ErrPreference {
		t.Fatal("later service actions ignored the sticky repository failure")
	}
	ws.Shutdown()
	if repo.loads != 1 || len(repo.saved) != 0 || ws.running || ws.config.InternetModeEnabled || ws.config.DiscoveryMode != ModePrivateGhost {
		t.Fatal("read failure retried I/O, started workers or reverted runtime OFF/privacy")
	}
}

func TestPreferenceRepositoryServiceSavesTypedCandidatesAndKeepsRuntimePolicy(t *testing.T) {
	t.Run("healthy mode and off", func(t *testing.T) {
		repo := &preferenceRepositoryFixture{exists: true, config: WanConfig{DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: "https://unused-fixture.invalid"}}
		ws := startupService(repo.config.FirebaseRTDBUrl)
		ws.preferences = repo
		if _, err := ws.loadConfig(); err != nil || ws.SetDiscoveryMode(ModePrivateGhost) != nil || ws.Stop() != nil {
			t.Fatal("healthy repository save changed service behavior")
		}
		ws.Shutdown()
		want := repo.config
		want.DiscoveryMode = ModePrivateGhost
		if !reflect.DeepEqual(repo.saved, []WanConfig{want, want}) || ws.config != want || ws.running {
			t.Fatal("mode/OFF did not save exact typed candidates or shutdown saved again")
		}
	})
	t.Run("failed on", func(t *testing.T) {
		repo := &preferenceRepositoryFixture{exists: true, config: WanConfig{DiscoveryMode: ModePublicRadar, FirebaseRTDBUrl: "https://unused-fixture.invalid"}, saveErr: errors.New("private fixture save detail")}
		ws := startupService(repo.config.FirebaseRTDBUrl)
		ws.preferences = repo
		if _, err := ws.loadConfig(); err != nil || ws.SetInternetMode(true) != ErrPreference {
			t.Fatal("failed repository save did not block ON")
		}
		if len(repo.saved) != 1 || !repo.saved[0].InternetModeEnabled || ws.running || ws.config.InternetModeEnabled {
			t.Fatal("failed ON started workers or missed the exact ON candidate")
		}
		repo.saveErr = nil
		if ws.SetDiscoveryMode(ModePinOnly) != ErrPreference || ws.Stop() != ErrPreference || ws.Start() != ErrPreference {
			t.Fatal("later actions ignored sticky save failure")
		}
		ws.Shutdown()
		if len(repo.saved) != 1 || ws.running || ws.config.InternetModeEnabled || ws.config.DiscoveryMode != ModePinOnly {
			t.Fatal("failed save retried or reverted runtime OFF/privacy")
		}
	})
}

func TestPreferenceRepositoryFileAdapterLegacyReadParity(t *testing.T) {
	for _, test := range []struct {
		name, body string
		valid      bool
	}{
		{"empty", "", false}, {"invalid", "not JSON", false}, {"null", "null", false}, {"missing required", "{}", false},
		{"null required", `{"internet_mode_enabled":null}`, false}, {"wrong required type", `{"internet_mode_enabled":"false"}`, false},
		{"trailing JSON", `{"internet_mode_enabled":false}{}`, false},
		{"minimal off", `{"internet_mode_enabled":false}`, true},
		{"minimal on", `{"internet_mode_enabled":true}`, true},
		{"unknown preserved compatibility", `{"internet_mode_enabled":false,"discovery_mode":"future-mode","future":{"a":1}}`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "wan_config.json")
			if err := os.WriteFile(path, []byte(test.body), 0600); err != nil {
				t.Fatal(err)
			}
			config, found, err := (filePreferenceRepository{path: path}).Load()
			if test.valid {
				var want WanConfig
				if json.Unmarshal([]byte(test.body), &want) != nil || config != want || !found || err != nil {
					t.Fatal("valid legacy document was changed or rejected")
				}
			} else if found || err != ErrPreference || config != (WanConfig{}) {
				t.Fatal("invalid existing file became valid preferences or first use")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, []byte(test.body)) {
				t.Fatal("preference read rewrote existing bytes")
			}
		})
	}
	t.Run("absent", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "wan_config.json")
		if _, found, err := (filePreferenceRepository{path: path}).Load(); found || err != nil {
			t.Fatal("absent file did not retain first-use semantics")
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal("read created an absent preference file")
		}
	})
	t.Run("unreadable directory", func(t *testing.T) {
		if _, found, err := (filePreferenceRepository{path: t.TempDir()}).Load(); found || err != ErrPreference {
			t.Fatal("unreadable existing path became first use")
		}
	})
	t.Run("dangling link", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "wan_config.json")
		if err := os.Symlink(filepath.Join(root, "missing-target"), path); err != nil {
			t.Skip("temporary symlink unavailable for this Windows user; unchanged Lstat branch reviewed")
		}
		if _, found, err := (filePreferenceRepository{path: path}).Load(); found || err != ErrPreference {
			t.Fatal("dangling link became first use")
		}
		if _, err := os.Lstat(path); err != nil {
			t.Fatal("read removed dangling-link evidence")
		}
	})
}

func TestPreferenceRepositoryFileAdapterExactWriteAndPartialFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wan_config.json")
	config := WanConfig{InternetModeEnabled: false, DiscoveryMode: ModePrivateGhost, FirebaseRTDBUrl: "https://fixture.invalid/example?auth=synthetic"}
	want, err := json.MarshalIndent(config, "", "  ")
	if err != nil || (filePreferenceRepository{path: path}).Save(config) != nil {
		t.Fatal("cannot save generated preferences")
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatal("saved bytes differ from the existing JSON contract")
	}
	loaded, found, err := (filePreferenceRepository{path: path}).Load()
	if err != nil || !found || loaded != config {
		t.Fatal("new adapter failed the actual file round trip")
	}
	partial := []byte(`{"internet_mode_enabled":`)
	calls := 0
	repo := filePreferenceRepository{path: path, writeFile: func(name string, body []byte, mode os.FileMode) error {
		calls++
		if name != path || mode != 0644 || !bytes.Equal(body, want) {
			t.Error("legacy writer callback contract changed")
		}
		if err := os.WriteFile(name, partial, mode); err != nil {
			t.Fatal(err)
		}
		return errors.New("private generated failure after partial write")
	}}
	if repo.Save(config) != ErrPreference || calls != 1 {
		t.Fatal("failed legacy write was retried or exposed a raw error")
	}
	got, err = os.ReadFile(path)
	if err != nil || !bytes.Equal(got, partial) {
		t.Fatal("adapter repaired partial evidence or falsely implied rollback")
	}
}

func TestPreferenceRepositoryDefaultAdapterKeepsLateWriterAndPathResolution(t *testing.T) {
	first := t.TempDir()
	t.Setenv("LOCALAPPDATA", first)
	ws := startupService("https://unused-fixture.invalid")
	if loaded, err := ws.loadConfig(); loaded || err != nil {
		t.Fatal("generated first-use owner did not load")
	}
	second := t.TempDir()
	t.Setenv("LOCALAPPDATA", second)
	writes := 0
	ws.writeConfigFile = func(name string, data []byte, mode os.FileMode) error {
		writes++
		if name != filepath.Join(second, "NearMitra", "wan_config.json") || mode != 0644 {
			t.Error("default adapter cached an old path or ignored the late writer seam")
		}
		var saved WanConfig
		if json.Unmarshal(data, &saved) != nil || saved.DiscoveryMode != ModePinOnly {
			t.Error("default adapter changed the actual service candidate")
		}
		return nil
	}
	if ws.SetDiscoveryMode(ModePinOnly) != nil || writes != 1 {
		t.Fatal("actual service did not consume the default adapter")
	}
}
