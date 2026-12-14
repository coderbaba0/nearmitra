package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/credentials"
)

var aiCredentialProviders = [...]string{"gemini", "openai", "groq"}

type aiCredentialEnvelope struct {
	Version   int                              `json:"version"`
	Providers map[string]credentials.Reference `json:"providers"`
}

// Binding identifies the local profile namespace, not an authenticated device.
func (cm *ConfigManager) aiCredentialBindingUnsafe() (string, error) {
	path, err := filepath.Abs(cm.path)
	if err != nil {
		return "", credentials.ErrUnavailable
	}
	value := "nearmitra.ai-credentials.v1\x00" + strings.ToLower(filepath.Clean(path)) + "\x00" + cm.config.DeviceID
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:]), nil
}

func parseAICredentialEnvelope(raw json.RawMessage) (map[string]credentials.Reference, bool) {
	var envelope aiCredentialEnvelope
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&envelope) != nil || envelope.Version != credentials.Version || envelope.Providers == nil {
		return nil, false
	}
	if decoder.Decode(new(interface{})) != io.EOF {
		return nil, false
	}
	ids := make(map[string]bool, len(envelope.Providers))
	for provider, ref := range envelope.Providers {
		if !credentials.ValidProvider(provider) || !credentials.ValidReference(ref) || ids[ref.ID] {
			return nil, false
		}
		ids[ref.ID] = true
	}
	return envelope.Providers, true
}

func aiKey(ai models.AIConfig, provider string) string {
	switch provider {
	case "gemini":
		return ai.GeminiAPIKey
	case "openai":
		return ai.OpenAIAPIKey
	case "groq":
		return ai.GroqAPIKey
	}
	return ""
}

func setAIKey(ai *models.AIConfig, provider, key string) {
	switch provider {
	case "gemini":
		ai.GeminiAPIKey = key
	case "openai":
		ai.OpenAIAPIKey = key
	case "groq":
		ai.GroqAPIKey = key
	}
}

func (cm *ConfigManager) loadAICredentialsUnsafe(raw json.RawMessage) {
	cm.aiCredentialsRaw = bytes.Clone(raw)
	cm.aiCredentialRefs, cm.aiCredentialKeys = nil, nil
	cm.aiCredentialsInvalid = false
	if len(raw) == 0 {
		return
	}
	refs, valid := parseAICredentialEnvelope(raw)
	if !valid {
		cm.aiCredentialsInvalid = true
		return
	}
	cm.aiCredentialRefs = refs
	cm.aiCredentialKeys = make(map[string]string, len(refs))
	if len(refs) == 0 {
		return
	}
	if cm.aiCredentialStore == nil {
		cm.aiCredentialStore = newAICredentialStore(cm.path)
	}
	binding, err := cm.aiCredentialBindingUnsafe()
	if err != nil || cm.aiCredentialStore == nil {
		return
	}
	for _, provider := range aiCredentialProviders {
		ref, present := refs[provider]
		if !present {
			continue
		}
		key, err := cm.aiCredentialStore.Resolve(binding, provider, ref)
		if err == nil && key != "" && len(key) <= credentials.MaxKeyBytes && utf8.ValidString(key) {
			cm.aiCredentialKeys[provider] = key
		}
	}
}

// Called under the existing read lock: no credential I/O or mutation here.
func (cm *ConfigManager) aiConfigForReadUnsafe(ai models.AIConfig) models.AIConfig {
	ai = copyAIConfig(ai)
	ai.CredentialUnavailable, ai.CredentialRevision = false, ""
	for _, provider := range aiCredentialProviders {
		if cm.aiCredentialsInvalid {
			setAIKey(&ai, provider, "")
		} else if _, present := cm.aiCredentialRefs[provider]; present {
			setAIKey(&ai, provider, cm.aiCredentialKeys[provider])
		}
	}
	if ai.Provider == "ollama" {
		return ai
	}
	provider := ai.Provider
	if !credentials.ValidProvider(provider) {
		// AIService's existing default branch uses Gemini. Keep the original
		// preference while checking the credential that generation will use.
		provider = "gemini"
	}
	if cm.aiCredentialsInvalid {
		ai.CredentialUnavailable = true
		return ai
	}
	if ref, present := cm.aiCredentialRefs[provider]; present {
		ai.CredentialUnavailable = cm.aiCredentialKeys[provider] == ""
		body, _ := json.Marshal(struct {
			Provider  string
			Reference credentials.Reference
		}{provider, ref})
		hash := sha256.Sum256(body)
		ai.CredentialRevision = hex.EncodeToString(hash[:])
	}
	return ai
}

func (cm *ConfigManager) aiConfigForSaveUnsafe(ai models.AIConfig) models.AIConfig {
	ai = copyAIConfig(ai)
	ai.CredentialUnavailable, ai.CredentialRevision = false, ""
	for _, provider := range aiCredentialProviders {
		if _, present := cm.aiCredentialRefs[provider]; present || cm.aiCredentialsInvalid {
			setAIKey(&ai, provider, aiKey(cm.config.AIConfig, provider))
		}
	}
	return ai
}

// Persist the candidate without publishing it. Existing setters still update
// their RAM first; explicit credential replacement publishes only on commit.
func (cm *ConfigManager) encodeCandidateUnsafe(candidate AppConfig, raw json.RawMessage) ([]byte, error) {
	for provider := range cm.aiCredentialRefs {
		setAIKey(&candidate.AIConfig, provider, "")
	}
	if refs, valid := parseAICredentialEnvelope(raw); valid {
		for provider := range refs {
			setAIKey(&candidate.AIConfig, provider, "")
		}
	}
	var value interface{} = candidate
	if len(raw) != 0 {
		value = struct {
			AppConfig
			Credentials json.RawMessage `json:"ai_credentials"`
		}{candidate, raw}
	}
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > localfile.MaxSettingsBytes {
		return nil, errSettingsSizeLimit
	}
	return body, nil
}

func (cm *ConfigManager) persistCandidateUnsafe(candidate AppConfig, raw json.RawMessage) writeResult {
	body, err := cm.encodeCandidateUnsafe(candidate, raw)
	if err != nil {
		return writeResult{err: err}
	}
	if cm.writeFile != nil {
		if err := cm.writeFile(cm.path, body, 0644); err != nil {
			return writeResult{err: err}
		}
		return writeResult{outcome: committed}
	}
	if cm.disk == nil {
		cm.disk = newSettingsDiskStore(cm.path)
	}
	result := cm.disk.write(body)
	result.err = settingsLimitError(result.err)
	if result.warning != nil {
		log.Println("[Config] Settings were committed, but storage cleanup requires review; further disk writes are blocked.")
	}
	return result
}

// SetAIConfigWithKeys replaces only explicitly supplied keys. New immutable
// records precede the guarded config publication; failed publications leave
// orphan records but never activate their references in this runtime.
func (cm *ConfigManager) SetAIConfigWithKeys(ai models.AIConfig, keys map[string]string) error {
	if len(keys) == 0 {
		return cm.SetAIConfig(ai)
	}
	cm.mu.Lock()
	defer cm.mu.Unlock()
	// Credential staging requires an already validated profile owner. Never
	// derive a default location or initialize storage from a zero-value owner.
	if cm.startupErr != nil || cm.path == "" || cm.config.DeviceID == "" || cm.disk == nil || !cm.disk.ready || cm.disk.blocked != nil || cm.aiCredentialsInvalid || checkConfigPending(cm.path) != nil {
		return credentials.ErrSave
	}
	input := make(map[string]string, len(keys))
	for provider, key := range keys {
		if !credentials.ValidProvider(provider) || key == "" || len(key) > credentials.MaxKeyBytes || !utf8.ValidString(key) {
			return credentials.ErrSave
		}
		input[provider] = key
	}
	binding, err := cm.aiCredentialBindingUnsafe()
	if err != nil {
		return credentials.ErrSave
	}
	if cm.aiCredentialStore == nil {
		cm.aiCredentialStore = newAICredentialStore(cm.path)
	}
	if cm.aiCredentialStore == nil {
		return credentials.ErrSave
	}
	refs := make(map[string]credentials.Reference, len(cm.aiCredentialRefs)+len(input))
	for provider, ref := range cm.aiCredentialRefs {
		refs[provider] = ref
	}
	resolved := make(map[string]string, len(cm.aiCredentialKeys)+len(input))
	for provider, key := range cm.aiCredentialKeys {
		resolved[provider] = key
	}
	// Valid reference IDs have a fixed encoded width. Measure the exact
	// projected persisted representation before any immutable secret record
	// is staged; the authoritative encoder/store check it again afterward.
	projected := make(map[string]credentials.Reference, len(refs)+len(input))
	for provider, ref := range refs {
		projected[provider] = ref
	}
	sequence := 0
	for _, provider := range aiCredentialProviders {
		if _, present := input[provider]; !present {
			continue
		}
		for {
			sequence++
			id := fmt.Sprintf("%032x", sequence)
			collision := false
			for _, ref := range projected {
				if ref.ID == id {
					collision = true
					break
				}
			}
			if !collision {
				projected[provider] = credentials.Reference{Version: credentials.Version, ID: id}
				break
			}
		}
	}
	preview, err := json.Marshal(aiCredentialEnvelope{Version: credentials.Version, Providers: projected})
	if err != nil {
		return credentials.ErrSave
	}
	if _, err := cm.encodeCandidateUnsafe(cm.keyUpdateCandidateUnsafe(ai, projected), preview); err != nil {
		if errors.Is(err, errSettingsSizeLimit) {
			return errSettingsSizeLimit
		}
		return credentials.ErrSave
	}
	for _, provider := range aiCredentialProviders {
		key, present := input[provider]
		if !present {
			continue
		}
		ref, err := cm.aiCredentialStore.Stage(binding, provider, key)
		if err != nil || !credentials.ValidReference(ref) {
			return credentials.ErrSave
		}
		for _, previous := range refs {
			if previous.ID == ref.ID {
				return credentials.ErrSave
			}
		}
		refs[provider], resolved[provider] = ref, key
	}
	raw, err := json.Marshal(aiCredentialEnvelope{Version: credentials.Version, Providers: refs})
	if err != nil {
		return credentials.ErrSave
	}
	candidate := cm.keyUpdateCandidateUnsafe(ai, refs)
	result := cm.persistCandidateUnsafe(candidate, raw)
	if result.outcome != committed || result.err != nil {
		if errors.Is(result.err, errSettingsSizeLimit) {
			return errSettingsSizeLimit
		}
		return credentials.ErrSave
	}
	cm.config, cm.aiCredentialsRaw, cm.aiCredentialRefs, cm.aiCredentialKeys = candidate, raw, refs, resolved
	return nil
}

func (cm *ConfigManager) keyUpdateCandidateUnsafe(ai models.AIConfig, refs map[string]credentials.Reference) AppConfig {
	candidate := cm.config
	candidate.AIConfig = cm.aiConfigForSaveUnsafe(ai)
	// Key saves cannot replay a stale permission snapshot or regrant access.
	current := copyAIConfig(cm.config.AIConfig)
	candidate.AIConfig.Enabled, candidate.AIConfig.ShareAI = current.Enabled, current.ShareAI
	candidate.AIConfig.AllowedPeers, candidate.AIConfig.RevokedPeers = current.AllowedPeers, current.RevokedPeers
	for _, provider := range aiCredentialProviders {
		setAIKey(&candidate.AIConfig, provider, aiKey(current, provider))
		if _, present := refs[provider]; present {
			setAIKey(&candidate.AIConfig, provider, "")
		}
	}
	return candidate
}
