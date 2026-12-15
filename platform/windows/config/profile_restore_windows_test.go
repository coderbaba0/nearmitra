//go:build windows

package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/credentials"
)

const profileRestoreKey = "GENERATED_PROFILE_RESTORE_FIXTURE_NOT_A_REAL_API_KEY"

type profileRestoreBundle struct {
	directory, configPath, historyPath, recordPath string
	config, history, ciphertext                    []byte
	ref                                            credentials.Reference
	metadata                                       models.AIConfig
	rows                                           []models.ChatMessage
}

// The fixture uses the production native settings/history factories and actual
// current-user DPAPI. It never initializes Get, a desktop, a provider or hardware.
func profileRestoreFixture(t *testing.T) (*ConfigManager, profileRestoreBundle) {
	t.Helper()
	root := t.TempDir()
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "USERPROFILE"} {
		t.Setenv(key, root)
	}
	directory := filepath.Join(root, "NearMitra")
	if err := os.Mkdir(directory, 0700); err != nil {
		t.Fatal("cannot prepare generated restore profile")
	}
	path := filepath.Join(directory, "config.json")
	cfg := AppConfig{
		DeviceID: "generated-restore-profile", DeviceName: "Restore fixture", AvatarEmoji: "fixture",
		ThemeMode: "dark", SaveDirectory: filepath.Join(root, "generated-downloads"),
		AIConfig: models.AIConfig{Enabled: true, Provider: "openai", OpenAIModel: "restore-fixture-model"},
	}
	cm := &ConfigManager{path: path, config: cfg}
	cm.load()
	if cm.StartupError() != nil || cm.disk == nil || cm.disk.maxBytes != localfile.MaxSettingsBytes || cm.writeFile != nil {
		t.Fatal("generated settings owner did not use the production bounded native path")
	}
	if err := cm.SetAIConfigWithKeys(cm.GetConfig().AIConfig, map[string]string{"openai": profileRestoreKey}); err != nil {
		t.Fatal("cannot save generated explicit credential through native settings owner")
	}
	store, ok := cm.aiCredentialStore.(*aiCredentialStore)
	if !ok || store.ops != nil || store.newID != nil || len(cm.aiCredentialRefs) != 1 {
		t.Fatal("restore fixture substituted the native credential provider")
	}
	ref := cm.aiCredentialRefs["openai"]
	historyPath := filepath.Join(directory, "chat_history.json")
	history := guardedHistory(t, historyPath)
	message := models.ChatMessage{ID: "restore-row", PeerID: "generated-peer", Mine: true,
		At: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC), Text: "generated history, not user data",
		Attachment: map[string]interface{}{"weight": float64(0), "simulated": true}}
	if err := history.AddMessage(message); err != nil {
		t.Fatal("cannot save generated history through native repository")
	}
	bundle := profileRestoreBundle{
		directory: directory, configPath: path, historyPath: historyPath,
		recordPath: store.recordPath(ref), ref: ref, metadata: cm.config.AIConfig,
		rows: guardedRows(t, history),
	}
	bundle.config = profileRestoreRead(t, path)
	bundle.history = profileRestoreRead(t, historyPath)
	bundle.ciphertext = profileRestoreRead(t, bundle.recordPath)
	if bytes.Contains(bundle.config, []byte(profileRestoreKey)) || bytes.Contains(bundle.ciphertext, []byte(profileRestoreKey)) {
		t.Fatal("profile backup contains a plaintext generated provider key")
	}
	return cm, bundle
}

func profileRestoreRead(t *testing.T, path string) []byte {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot read generated restore artifact")
	}
	return body
}

func profileRestoreWrite(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil || os.WriteFile(path, body, 0600) != nil {
		t.Fatal("cannot copy generated restore artifact")
	}
}

func profileRestoreInventory(t *testing.T, directory string) map[string][32]byte {
	t.Helper()
	files := make(map[string][32]byte)
	err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(directory, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err == nil {
			files[relative] = sha256.Sum256(body)
		}
		return err
	})
	if err != nil {
		t.Fatal("cannot inventory generated restore artifacts")
	}
	return files
}

// These explicit byte copies model an operator restoring an offline synthetic
// bundle. They are not a production recovery API, automatic repair, portable
// backup format or permission to remove any genuine pending marker.
func profileRestoreCopy(t *testing.T, bundle profileRestoreBundle, directory string, records bool) {
	t.Helper()
	profileRestoreWrite(t, filepath.Join(directory, "config.json"), bundle.config)
	profileRestoreWrite(t, filepath.Join(directory, "chat_history.json"), bundle.history)
	if records {
		profileRestoreWrite(t, filepath.Join(directory, "ai-credentials-v1", filepath.Base(bundle.recordPath)), bundle.ciphertext)
	}
}

func profileRestoreMetadataUnchanged(t *testing.T, bundle profileRestoreBundle, directory string) {
	t.Helper()
	before := profileRestoreInventory(t, directory)
	metadata, err := ReadAIConfig()
	if err != nil || !reflect.DeepEqual(metadata, bundle.metadata) || metadata.OpenAIAPIKey != "" {
		t.Fatal("read-only configuration metadata changed or exposed a generated key")
	}
	if !reflect.DeepEqual(before, profileRestoreInventory(t, directory)) {
		t.Fatal("read-only metadata consumer repaired or rewrote a restored artifact")
	}
}

func TestProfileRestoreNativeBundleAtOriginalPath(t *testing.T) {
	cm, bundle := profileRestoreFixture(t)
	if cm.SetThemeMode("light") != nil || cm.SetAIConfigWithKeys(cm.GetConfig().AIConfig, map[string]string{"openai": "ANOTHER_GENERATED_RESTORE_KEY"}) != nil {
		t.Fatal("cannot prepare a later synthetic profile state")
	}
	changedHistory := guardedHistory(t, bundle.historyPath)
	if changedHistory.AddMessage(models.ChatMessage{ID: "later-row", PeerID: "generated-peer", Text: "later generated state"}) != nil {
		t.Fatal("cannot prepare later synthetic history")
	}
	if err := os.Remove(bundle.recordPath); err != nil {
		t.Fatal("cannot simulate loss of a backed-up generated record")
	}
	profileRestoreCopy(t, bundle, bundle.directory, true)
	// New owners simulate restart after the explicit offline copies. The old
	// configuration/history objects never run another operation in this test.
	restored := &ConfigManager{path: bundle.configPath}
	restored.load()
	ai := restored.GetConfig().AIConfig
	if restored.StartupError() != nil || restored.GetConfig().DeviceID != cm.GetConfig().DeviceID || restored.GetConfig().ThemeMode != "dark" || ai.CredentialUnavailable || ai.OpenAIAPIKey != profileRestoreKey {
		t.Fatal("same-path native bundle did not restore identity, preferences and protected credential")
	}
	if !reflect.DeepEqual(guardedRows(t, guardedHistory(t, bundle.historyPath)), bundle.rows) {
		t.Fatal("same-path history bundle did not restore its exact saved observations")
	}
	if !bytes.Equal(profileRestoreRead(t, bundle.configPath), bundle.config) || !bytes.Equal(profileRestoreRead(t, bundle.historyPath), bundle.history) || !bytes.Equal(profileRestoreRead(t, bundle.recordPath), bundle.ciphertext) {
		t.Fatal("loading the restored bundle rewrote canonical saved bytes")
	}
	profileRestoreMetadataUnchanged(t, bundle, bundle.directory)
}

func TestProfileRestoreConfigOnlyOrMovedProfileKeepsCredentialsUnavailable(t *testing.T) {
	for _, scenario := range []string{"config-only original path", "moved complete bundle"} {
		t.Run(scenario, func(t *testing.T) {
			original, bundle := profileRestoreFixture(t)
			directory, configPath := bundle.directory, bundle.configPath
			if scenario == "config-only original path" {
				if err := os.Remove(bundle.recordPath); err != nil {
					t.Fatal("cannot simulate missing generated credential record")
				}
				profileRestoreCopy(t, bundle, directory, false)
			} else {
				movedRoot := t.TempDir()
				t.Setenv("APPDATA", movedRoot)
				directory = filepath.Join(movedRoot, "NearMitra")
				configPath = filepath.Join(directory, "config.json")
				profileRestoreCopy(t, bundle, directory, true)
				// Prove this is binding refusal, not unusable ciphertext or ACL:
				// same-user DPAPI/native Resolve can read it with its OLD binding.
				oldBinding, err := original.aiCredentialBindingUnsafe()
				if err != nil {
					t.Fatal("cannot derive generated original binding")
				}
				store := newAICredentialStore(configPath)
				if key, err := store.Resolve(oldBinding, "openai", bundle.ref); err != nil || key != profileRestoreKey {
					t.Fatal("moved fixture did not retain valid same-user DPAPI data")
				}
			}
			before := profileRestoreInventory(t, directory)
			restored := &ConfigManager{path: configPath}
			restored.load()
			ai := restored.GetConfig().AIConfig
			if restored.StartupError() != nil || !ai.CredentialUnavailable || ai.OpenAIAPIKey != "" || restored.GetConfig().DeviceID != original.GetConfig().DeviceID || restored.aiCredentialRefs["openai"] != bundle.ref {
				t.Fatal("incomplete or wrong-path bundle inherited a usable provider credential or replaced its identity/reference")
			}
			if !bytes.Equal(profileRestoreRead(t, configPath), bundle.config) {
				t.Fatal("unavailable restored credential was repaired in saved configuration")
			}
			after := profileRestoreInventory(t, directory)
			// A native settings owner may create its ordinary stable lock when
			// opening a copied profile; it must not create or repair data/keys.
			delete(before, "config.json.lock-v1")
			delete(after, "config.json.lock-v1")
			if !reflect.DeepEqual(before, after) {
				t.Fatal("failed credential resolution changed a copied artifact or created replacement data")
			}
			// ReadAIConfig is metadata-only: it deliberately never validates or
			// resolves DPAPI references. Runtime failure above is authoritative.
			profileRestoreMetadataUnchanged(t, bundle, directory)
		})
	}
}

func TestProfileRestorePendingArtifactsRemainAuthoritative(t *testing.T) {
	for _, resource := range []string{"settings", "credential", "history"} {
		t.Run(resource, func(t *testing.T) {
			_, bundle := profileRestoreFixture(t)
			path := bundle.configPath
			if resource == "credential" {
				path = bundle.recordPath
			} else if resource == "history" {
				path = bundle.historyPath
			}
			profileRestoreWrite(t, configPendingPath(path), []byte("generated unresolved-save evidence; never auto-remove"))
			before := profileRestoreInventory(t, bundle.directory)
			restored := &ConfigManager{path: bundle.configPath}
			restored.load()
			switch resource {
			case "settings":
				if restored.StartupError() == nil || restored.GetConfig().DeviceID != "" || restored.Save() == nil {
					t.Fatal("pending settings published a restored profile/default identity")
				}
				if _, err := ReadAIConfig(); !errors.Is(err, errConfigRecovery) {
					t.Fatal("read-only metadata bypassed the pending-settings barrier")
				}
			case "credential":
				ai := restored.GetConfig().AIConfig
				if restored.StartupError() != nil || !ai.CredentialUnavailable || ai.OpenAIAPIKey != "" {
					t.Fatal("pending protected record returned a usable key")
				}
			case "history":
				owner := guardedHistory(t, bundle.historyPath)
				if owner.StorageError() == nil || owner.ClearAllChat() == nil {
					t.Fatal("pending history was accepted or automatically cleared")
				}
			}
			if !reflect.DeepEqual(before, profileRestoreInventory(t, bundle.directory)) {
				t.Fatal("a pending artifact was removed, repaired or overwritten during restart checks")
			}
		})
	}
}

func TestProfileRestoreDoesNotLetStaleOwnersOverwriteCopiedBundle(t *testing.T) {
	old, bundle := profileRestoreFixture(t)
	later := &ConfigManager{path: bundle.configPath}
	later.load()
	if later.StartupError() != nil || later.SetThemeMode("light") != nil {
		t.Fatal("cannot prepare a newer guarded settings owner")
	}
	profileRestoreCopy(t, bundle, bundle.directory, true)
	before := profileRestoreInventory(t, bundle.directory)
	for _, owner := range []*ConfigManager{old, later} {
		if err := owner.SetThemeMode("system"); !errors.Is(err, errConfigConflict) {
			t.Fatal("a stale owner overwrote the copied profile bundle")
		}
	}
	if !reflect.DeepEqual(before, profileRestoreInventory(t, bundle.directory)) {
		t.Fatal("conflicting owners changed canonical bytes or recovery artifacts")
	}
	restarted := &ConfigManager{path: bundle.configPath}
	restarted.load()
	if restarted.StartupError() != nil || restarted.GetConfig().ThemeMode != "dark" || restarted.GetConfig().AIConfig.OpenAIAPIKey != profileRestoreKey {
		t.Fatal("explicitly restored bundle cannot be read by a fresh owner")
	}
	var saved map[string]json.RawMessage
	if json.Unmarshal(profileRestoreRead(t, bundle.configPath), &saved) != nil || saved["ai_credentials"] == nil {
		t.Fatal("stale-owner refusal lost saved protected references")
	}
}
