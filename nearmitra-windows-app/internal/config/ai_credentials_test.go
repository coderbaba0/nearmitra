package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/internal/credentials"
)

type credentialConfigRecord struct{ binding, provider, key string }

type credentialConfigStore struct {
	records    map[string]credentialConfigRecord
	staged     []credentialConfigRecord
	resolved   []string
	stageErr   error
	resolveErr map[string]error
	forcedRef  *credentials.Reference
	failAt     int
}

func (s *credentialConfigStore) Stage(binding, provider, key string) (credentials.Reference, error) {
	s.staged = append(s.staged, credentialConfigRecord{binding, provider, key})
	if s.stageErr != nil || (s.failAt != 0 && len(s.staged) == s.failAt) {
		if s.stageErr == nil {
			return credentials.Reference{}, credentials.ErrSave
		}
		return credentials.Reference{}, s.stageErr
	}
	ref := credentials.Reference{Version: credentials.Version, ID: fmt.Sprintf("%032x", len(s.staged))}
	if s.forcedRef != nil {
		ref = *s.forcedRef
	}
	if s.records == nil {
		s.records = make(map[string]credentialConfigRecord)
	}
	if _, exists := s.records[ref.ID]; !exists {
		s.records[ref.ID] = credentialConfigRecord{binding, provider, key}
	}
	return ref, nil
}

func (s *credentialConfigStore) Resolve(binding, provider string, ref credentials.Reference) (string, error) {
	s.resolved = append(s.resolved, provider)
	if err := s.resolveErr[provider]; err != nil {
		return "", err
	}
	record, present := s.records[ref.ID]
	if !present || record.binding != binding || record.provider != provider || !credentials.ValidReference(ref) {
		return "", credentials.ErrUnavailable
	}
	return record.key, nil
}

func credentialConfigFixture(t *testing.T) (*ConfigManager, *credentialConfigStore) {
	t.Helper()
	cm, _ := transactionFixture(t, true)
	store := &credentialConfigStore{}
	cm.aiCredentialStore = store
	cm.load()
	if cm.StartupError() != nil {
		t.Fatal("temporary config fixture failed to load")
	}
	return cm, store
}

func readCredentialConfig(t *testing.T, cm *ConfigManager) ([]byte, map[string]json.RawMessage) {
	t.Helper()
	body, err := os.ReadFile(cm.path)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		t.Fatal("saved configuration is invalid JSON")
	}
	return body, fields
}

func TestCredentialConfigLegacyLoadAndOrdinarySavesDoNotMigrate(t *testing.T) {
	cm, store := credentialConfigFixture(t)
	before, fields := readCredentialConfig(t, cm)
	expected, err := json.MarshalIndent(permissionSnapshotFixture(), "", "  ")
	if err != nil || !bytes.Equal(before, expected) || fields["ai_credentials"] != nil || len(store.staged) != 0 || len(store.resolved) != 0 {
		t.Fatal("legacy load changed JSON or touched credential storage")
	}
	ai := cm.GetConfig().AIConfig
	ai.Provider = "openai"
	if cm.SetAIConfigWithKeys(ai, nil) != nil || cm.SetThemeMode("light") != nil || len(store.staged) != 0 || len(store.resolved) != 0 {
		t.Fatal("provider/theme-only save implicitly migrated keys")
	}
	_, fields = readCredentialConfig(t, cm)
	if fields["ai_credentials"] != nil || cm.GetConfig().AIConfig.OpenAIAPIKey != permissionSnapshotFixture().AIConfig.OpenAIAPIKey || cm.GetConfig().AIConfig.CredentialRevision != "" {
		t.Fatal("legacy key compatibility or runtime flags changed")
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(cm.path), "ai-credentials-v1")); !os.IsNotExist(err) {
		t.Fatal("legacy load/save created a credential directory")
	}
}

func TestCredentialConfigExplicitKeyReferencesStayPrivateAndFresh(t *testing.T) {
	cm, store := credentialConfigFixture(t)
	ai := cm.GetConfig().AIConfig
	ai.Provider = "gemini"
	ai.GeminiAPIKey, ai.OpenAIAPIKey = "unselected-caller-secret", "must-not-replace-other-key"
	ai.CredentialUnavailable, ai.CredentialRevision = true, "caller-fake-revision"
	key := "synthetic-explicit-gemini-secret"
	if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": key}) != nil {
		t.Fatal("explicit key save failed")
	}
	first := cm.aiCredentialRefs["gemini"]
	active := cm.GetConfig().AIConfig
	if active.GeminiAPIKey != key || active.OpenAIAPIKey != permissionSnapshotFixture().AIConfig.OpenAIAPIKey || active.CredentialUnavailable || !credentials.ValidHex(active.CredentialRevision, 64) || cm.config.AIConfig.GeminiAPIKey != "" {
		t.Fatal("runtime and persisted key state were not separated")
	}
	if len(store.staged) != 1 || store.staged[0].provider != "gemini" || !credentials.ValidHex(store.staged[0].binding, 64) || len(store.resolved) != 0 {
		t.Fatal("explicit key was not staged exactly once in its profile/provider namespace")
	}
	if cm.SetAIConfig(active) != nil || cm.SetThemeMode("light") != nil || cm.Save() != nil {
		t.Fatal("ordinary saves after explicit key failed")
	}
	body, fields := readCredentialConfig(t, cm)
	if bytes.Contains(body, []byte(key)) || bytes.Contains(body, []byte("unselected-caller-secret")) || bytes.Contains(body, []byte("must-not-replace-other-key")) || fields["ai_credentials"] == nil || len(store.staged) != 1 {
		t.Fatal("an ordinary save persisted hydrated keys or staged a second read")
	}
	public, _ := json.Marshal(cm.GetConfig())
	if bytes.Contains(public, []byte("ai_credentials")) || bytes.Contains(public, []byte("CredentialRevision")) || bytes.Contains(public, []byte("CredentialUnavailable")) {
		t.Fatal("private references/runtime metadata entered AppConfig JSON")
	}
	for i := 0; i < 5; i++ {
		if cm.GetConfig().AIConfig.GeminiAPIKey != key {
			t.Fatal("saved runtime key changed during a cached read")
		}
	}
	if len(store.resolved) != 0 {
		t.Fatal("GetConfig opened the credential store")
	}
	if cm.SetAIConfigWithKeys(active, map[string]string{"gemini": key}) != nil || cm.aiCredentialRefs["gemini"] == first || cm.GetConfig().AIConfig.CredentialRevision == active.CredentialRevision || len(store.staged) != 2 || len(store.records) != 2 {
		t.Fatal("same-key explicit save reused a reference or removed old records")
	}
	t.Setenv("APPDATA", filepath.Dir(filepath.Dir(cm.path)))
	metadata, err := ReadAIConfig()
	if err != nil || metadata.GeminiAPIKey != "" || len(store.resolved) != 0 {
		t.Fatal("metadata-only configuration read resolved a key")
	}
}

func TestCredentialConfigReloadHealthAndEffectiveProviderIsolation(t *testing.T) {
	for _, scenario := range []string{"healthy", "missing", "corrupt", "binding mismatch", "provider mismatch"} {
		t.Run(scenario, func(t *testing.T) {
			cm, store := credentialConfigFixture(t)
			ai := cm.GetConfig().AIConfig
			ai.Provider = "gemini"
			if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "synthetic-gemini", "openai": "synthetic-openai"}) != nil {
				t.Fatal("cannot prepare referenced fixture")
			}
			ref := cm.aiCredentialRefs["gemini"]
			switch scenario {
			case "missing":
				delete(store.records, ref.ID)
			case "corrupt":
				store.resolveErr = map[string]error{"gemini": errors.New("private-protected-record-error")}
			case "binding mismatch":
				record := store.records[ref.ID]
				record.binding = strings.Repeat("f", 64)
				store.records[ref.ID] = record
			case "provider mismatch":
				record := store.records[ref.ID]
				record.provider = "openai"
				store.records[ref.ID] = record
			}
			restarted := &ConfigManager{path: cm.path, aiCredentialStore: store}
			restarted.load()
			got := restarted.GetConfig()
			if restarted.StartupError() != nil || got.DeviceID != cm.config.DeviceID || restarted.aiCredentialRefs["gemini"] != ref || len(store.staged) != 2 {
				t.Fatal("broken credential reset config identity or changed references")
			}
			if got.AIConfig.CredentialUnavailable != (scenario != "healthy") || (scenario == "healthy" && got.AIConfig.GeminiAPIKey != "synthetic-gemini") || (scenario != "healthy" && got.AIConfig.GeminiAPIKey != "") {
				t.Fatal("referenced credential health fell back to plaintext or lost a valid key")
			}
			for _, provider := range []string{"openai", "ollama", "unknown-provider", ""} {
				ai := restarted.GetConfig().AIConfig
				ai.Provider = provider
				if restarted.SetAIConfig(ai) != nil {
					t.Fatal("provider-only preference save failed")
				}
				got := restarted.GetConfig().AIConfig
				wantFailure := (provider == "unknown-provider" || provider == "") && scenario != "healthy"
				if got.CredentialUnavailable != wantFailure || got.Provider != provider || (provider == "openai" && got.OpenAIAPIKey != "synthetic-openai") {
					t.Fatal("provider isolation or existing Gemini fallback credential selection changed")
				}
				if (provider == "unknown-provider" || provider == "") && got.CredentialRevision == "" {
					t.Fatal("effective Gemini fallback lost its credential revision")
				}
			}
		})
	}
}

func TestCredentialConfigInvalidMetadataIsPreservedWithoutFallbackOrRepair(t *testing.T) {
	ref := `{"version":1,"id":"00000000000000000000000000000001"}`
	for _, raw := range []string{
		`null`, `{}`, `[]`, `{"version":2,"providers":{}}`, `{"version":1,"providers":null}`,
		`{"version":1,"providers":{"unknown":` + ref + `}}`,
		`{"version":1,"providers":{"gemini":{"version":1,"id":"invalid"}}}`,
		`{"version":1,"providers":{"gemini":` + ref + `},"future":true}`,
	} {
		t.Run(raw, func(t *testing.T) {
			cm, store := credentialConfigFixture(t)
			cfg := cm.config
			cfg.AIConfig.Provider = "gemini"
			body, _ := json.Marshal(struct {
				AppConfig
				Metadata json.RawMessage `json:"ai_credentials"`
			}{cfg, json.RawMessage(raw)})
			if os.WriteFile(cm.path, body, 0600) != nil {
				t.Fatal("cannot prepare invalid metadata fixture")
			}
			restarted := &ConfigManager{path: cm.path, aiCredentialStore: store}
			restarted.load()
			got := restarted.GetConfig().AIConfig
			if restarted.StartupError() != nil || !got.CredentialUnavailable || got.GeminiAPIKey != "" || got.OpenAIAPIKey != "" || len(store.resolved) != 0 || len(store.staged) != 0 {
				t.Fatal("invalid metadata repaired itself, reset config or enabled plaintext fallback")
			}
			if restarted.SetAIConfig(got) != nil || restarted.SetThemeMode("light") != nil || restarted.SetAIConfigWithKeys(got, map[string]string{"gemini": "replacement"}) != credentials.ErrSave {
				t.Fatal("invalid metadata was not retained or explicit save silently discarded it")
			}
			_, fields := readCredentialConfig(t, restarted)
			var original, retained interface{}
			if json.Unmarshal([]byte(raw), &original) != nil || json.Unmarshal(fields["ai_credentials"], &retained) != nil || !reflect.DeepEqual(original, retained) || len(store.staged) != 0 || restarted.config.AIConfig.GeminiAPIKey != cfg.AIConfig.GeminiAPIKey {
				t.Fatal("ordinary save changed unknown metadata or raw legacy preference")
			}
		})
	}
}

func TestCredentialConfigExplicitInputValidationAndBlockedOwnersDoNotStage(t *testing.T) {
	for _, scenario := range []string{"unknown provider", "empty key", "oversized", "invalid UTF8", "startup failed", "pending", "blocked disk", "zero owner", "empty path", "empty device ID", "missing disk", "unready disk"} {
		t.Run(scenario, func(t *testing.T) {
			cm, store := credentialConfigFixture(t)
			originalPath := cm.path
			keys := map[string]string{"gemini": "synthetic-explicit"}
			switch scenario {
			case "unknown provider":
				keys["unknown"] = "no"
			case "empty key":
				keys["gemini"] = ""
			case "oversized":
				keys["gemini"] = strings.Repeat("x", credentials.MaxKeyBytes+1)
			case "invalid UTF8":
				keys["gemini"] = "\xff"
			case "startup failed":
				cm.startupErr = errStartupConfig
			case "pending":
				if os.WriteFile(configPendingPath(cm.path), []byte("fixture"), 0600) != nil {
					t.Fatal("cannot prepare pending fixture")
				}
			case "blocked disk":
				cm.disk.blocked = errConfigRecovery
			case "zero owner":
				cm = &ConfigManager{aiCredentialStore: store}
			case "empty path":
				cm.path = ""
			case "empty device ID":
				cm.config.DeviceID = ""
			case "missing disk":
				cm.disk = nil
			case "unready disk":
				cm.disk.ready = false
			}
			before, _ := os.ReadFile(originalPath)
			if cm.SetAIConfigWithKeys(cm.GetConfig().AIConfig, keys) != credentials.ErrSave || len(store.staged) != 0 {
				t.Fatal("invalid or blocked key save reached Stage")
			}
			after, _ := os.ReadFile(originalPath)
			if !bytes.Equal(before, after) {
				t.Fatal("rejected key save changed configuration")
			}
		})
	}
}

func TestCredentialConfigFailedPublicationsKeepOldCredentialAndOrphans(t *testing.T) {
	for _, fault := range []string{"stage write", "1177", "marker cleanup", "postcommit inspect", "injected writer"} {
		t.Run(fault, func(t *testing.T) {
			cm, store := credentialConfigFixture(t)
			old := cm.GetConfig()
			if fault == "injected writer" {
				cm.writeFile = func(string, []byte, os.FileMode) error { return errors.New("private-config-path-and-error") }
			} else {
				cm.disk.ops = &faultDisk{fault: fault}
			}
			ai := old.AIConfig
			ai.Provider = "gemini"
			err := cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "new-explicit-secret"})
			wasCommitted := fault == "marker cleanup" || fault == "postcommit inspect"
			if len(store.staged) != 1 || len(store.records) != 1 || (wasCommitted && err != nil) || (!wasCommitted && err != credentials.ErrSave) {
				t.Fatal("config outcome lost staged-orphan or known-commit semantics")
			}
			if wasCommitted {
				if cm.GetConfig().AIConfig.GeminiAPIKey != "new-explicit-secret" || len(cm.aiCredentialRefs) != 1 || cm.disk.blocked == nil {
					t.Fatal("known commit warning failed to activate the committed credential")
				}
				beforeStages := len(store.staged)
				if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "another"}) != credentials.ErrSave || len(store.staged) != beforeStages {
					t.Fatal("blocked cleanup staged another credential")
				}
			} else if !reflect.DeepEqual(cm.GetConfig(), old) || cm.aiCredentialsRaw != nil || len(cm.aiCredentialRefs) != 0 || len(cm.aiCredentialKeys) != 0 {
				t.Fatal("failed config publication replaced active credentials or runtime preferences")
			}
		})
	}
}

func TestCredentialConfigStageFailureCollisionAndCurrentRevocation(t *testing.T) {
	t.Run("stage failure", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		old := cm.GetConfig()
		store.stageErr = errors.New("private-stage-error")
		if cm.SetAIConfigWithKeys(old.AIConfig, map[string]string{"gemini": "new"}) != credentials.ErrSave || !reflect.DeepEqual(cm.GetConfig(), old) {
			t.Fatal("failed Stage changed active preferences")
		}
	})
	t.Run("reference collision", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		ai := cm.GetConfig().AIConfig
		ai.Provider = "gemini"
		if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "old-protected"}) != nil {
			t.Fatal("cannot prepare protected fixture")
		}
		old := cm.GetConfig()
		ref := cm.aiCredentialRefs["gemini"]
		store.forcedRef = &ref
		if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "replacement"}) != credentials.ErrSave || !reflect.DeepEqual(cm.GetConfig(), old) {
			t.Fatal("collision inherited an old reference")
		}
	})
	t.Run("current revocation wins", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		stale := cm.GetConfig().AIConfig
		current := copyAIConfig(stale)
		current.Enabled, current.ShareAI, current.AllowedPeers, current.RevokedPeers = false, false, nil, []string{"allowed-a"}
		if cm.SetAIConfig(current) != nil || cm.SetAIConfigWithKeys(stale, map[string]string{"groq": "new-protected"}) != nil {
			t.Fatal("cannot save revoked fixture")
		}
		got := cm.GetConfig().AIConfig
		if got.Enabled || got.ShareAI || got.AllowedPeers != nil || !reflect.DeepEqual(got.RevokedPeers, current.RevokedPeers) || len(store.staged) != 1 {
			t.Fatal("stale key-save restored old permission state")
		}
	})
	t.Run("stale config owner", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		old := cm.GetConfig()
		other := &ConfigManager{path: cm.path}
		other.load()
		if other.SetThemeMode("light") != nil {
			t.Fatal("cannot prepare concurrent owner")
		}
		before, _ := os.ReadFile(cm.path)
		if cm.SetAIConfigWithKeys(old.AIConfig, map[string]string{"gemini": "orphan"}) != credentials.ErrSave || !reflect.DeepEqual(cm.GetConfig(), old) || len(store.staged) != 1 || len(store.records) != 1 {
			t.Fatal("stale owner replaced active configuration or removed staged orphan")
		}
		after, _ := os.ReadFile(cm.path)
		if !bytes.Equal(before, after) {
			t.Fatal("stale credential save overwrote a concurrent config")
		}
	})
}

func TestCredentialConfigStageOrderPartialFailureAndExplicitRepair(t *testing.T) {
	t.Run("deterministic provider order", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		if cm.SetAIConfigWithKeys(cm.GetConfig().AIConfig, map[string]string{"groq": "three", "openai": "two", "gemini": "one"}) != nil {
			t.Fatal("multi-provider save failed")
		}
		var order []string
		for _, staged := range store.staged {
			order = append(order, staged.provider)
		}
		if !reflect.DeepEqual(order, []string{"gemini", "openai", "groq"}) || len(cm.aiCredentialRefs) != 3 {
			t.Fatal("multi-provider staging order or complete publication changed")
		}
	})
	t.Run("partial stage leaves only orphan", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		old := cm.GetConfig()
		store.failAt = 2
		if cm.SetAIConfigWithKeys(old.AIConfig, map[string]string{"groq": "three", "openai": "two", "gemini": "one"}) != credentials.ErrSave || !reflect.DeepEqual(cm.GetConfig(), old) || len(cm.aiCredentialRefs) != 0 || len(store.staged) != 2 || len(store.records) != 1 {
			t.Fatal("partial Stage activated a prefix or deleted its orphan")
		}
	})
	t.Run("explicit repair of missing referenced record", func(t *testing.T) {
		cm, store := credentialConfigFixture(t)
		ai := cm.GetConfig().AIConfig
		ai.Provider = "gemini"
		if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "old-protected"}) != nil {
			t.Fatal("cannot prepare protected fixture")
		}
		oldRef := cm.aiCredentialRefs["gemini"]
		delete(store.records, oldRef.ID)
		restarted := &ConfigManager{path: cm.path, aiCredentialStore: store}
		restarted.load()
		if !restarted.GetConfig().AIConfig.CredentialUnavailable {
			t.Fatal("missing record appeared available")
		}
		if restarted.SetAIConfigWithKeys(restarted.GetConfig().AIConfig, map[string]string{"gemini": "repaired-protected"}) != nil || restarted.aiCredentialRefs["gemini"] == oldRef || restarted.GetConfig().AIConfig.GeminiAPIKey != "repaired-protected" || restarted.GetConfig().AIConfig.CredentialUnavailable {
			t.Fatal("explicit repair failed to replace only the broken reference")
		}
	})
}
