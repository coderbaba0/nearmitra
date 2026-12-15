//go:build windows

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/platform/windows/usersecret"
	"nearmitra-windows-app/runtime/credentials"
)

const credentialFixtureBinding = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
const credentialFixtureKey = "GENERATED_TEST_CREDENTIAL_NOT_A_REAL_PROVIDER_KEY_0123456789"

func credentialFixture(t *testing.T) *aiCredentialStore {
	t.Helper()
	return newAICredentialStore(filepath.Join(t.TempDir(), "config.json")).(*aiCredentialStore)
}

func credentialFiles(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal("cannot inspect generated credential fixtures")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func TestAICredentialStageRoundtripIsEncryptedPrivateAndImmutable(t *testing.T) {
	store := credentialFixture(t)
	if _, err := os.Stat(store.directory); !os.IsNotExist(err) {
		t.Fatal("credential factory created a directory")
	}
	for _, provider := range []string{"gemini", "openai", "groq"} {
		ref, err := store.Stage(credentialFixtureBinding, provider, credentialFixtureKey)
		if err != nil || !credentials.ValidReference(ref) {
			t.Fatal("generated explicit credential did not stage")
		}
		path := store.recordPath(ref)
		ciphertext, err := os.ReadFile(path)
		if err != nil || len(ciphertext) == 0 || bytes.Contains(ciphertext, []byte(credentialFixtureKey)) {
			t.Fatal("credential record missing or includes plaintext fixture key")
		}
		beforeInfo, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(path + ".lock-v1"); err != nil {
			t.Fatal("cannot remove generated idle sidecar for read-only proof")
		}
		beforeNames := credentialFiles(t, store.directory)
		for i := 0; i < 3; i++ {
			if key, err := store.Resolve(credentialFixtureBinding, provider, ref); err != nil || key != credentialFixtureKey {
				t.Fatal("DPAPI roundtrip did not preserve generated key")
			}
		}
		otherProvider := "groq"
		if provider == otherProvider {
			otherProvider = "openai"
		}
		if key, err := store.Resolve(strings.Repeat("f", 64), provider, ref); err != credentials.ErrUnavailable || key != "" {
			t.Fatal("another local-profile binding inherited credential access")
		}
		if key, err := store.Resolve(credentialFixtureBinding, otherProvider, ref); err != credentials.ErrUnavailable || key != "" {
			t.Fatal("another provider inherited credential access")
		}
		afterBytes, _ := os.ReadFile(path)
		afterInfo, statErr := os.Stat(path)
		if statErr != nil || !os.SameFile(beforeInfo, afterInfo) || !bytes.Equal(afterBytes, ciphertext) || !reflect.DeepEqual(credentialFiles(t, store.directory), beforeNames) {
			t.Fatal("credential resolution rewrote records or created artifacts")
		}
		target, inspectErr := (credentialDiskOps{}).inspect(path)
		security, securityErr := privateConfigSecurity()
		if inspectErr != nil || securityErr != nil || nativeAccessSignature(target.security) != nativeAccessSignature(security) {
			t.Fatal("new encrypted record did not retain private first-create access")
		}
		// Even a deliberate generator collision cannot update an old record.
		store.newID = func() (string, error) { return ref.ID, nil }
		if collided, err := store.Stage(credentialFixtureBinding, provider, "another generated key"); err != credentials.ErrSave || collided != (credentials.Reference{}) {
			t.Fatal("existing reference was selected for replacement")
		}
		unchanged, _ := os.ReadFile(path)
		if !bytes.Equal(unchanged, ciphertext) || !reflect.DeepEqual(credentialFiles(t, store.directory), beforeNames) {
			t.Fatal("collision changed immutable record or artifacts")
		}
		store.newID = nil
	}
}

func TestAICredentialInvalidArgumentsAndMissingResolveHaveNoEffects(t *testing.T) {
	store := credentialFixture(t)
	ref := credentials.Reference{Version: credentials.Version, ID: strings.Repeat("a", 32)}
	for _, input := range []struct{ binding, provider, key string }{
		{"bad binding", "openai", credentialFixtureKey},
		{credentialFixtureBinding, "ollama", credentialFixtureKey},
		{credentialFixtureBinding, "openai", ""},
		{credentialFixtureBinding, "openai", strings.Repeat("x", credentials.MaxKeyBytes+1)},
		{credentialFixtureBinding, "openai", "invalid\xff"},
	} {
		if got, err := store.Stage(input.binding, input.provider, input.key); err != credentials.ErrSave || got != (credentials.Reference{}) {
			t.Fatal("invalid input staged a credential or exposed a raw error")
		}
	}
	for _, input := range []struct {
		binding, provider string
		ref               credentials.Reference
	}{
		{credentialFixtureBinding, "openai", ref},
		{"bad binding", "openai", ref},
		{credentialFixtureBinding, "ollama", ref},
		{credentialFixtureBinding, "openai", credentials.Reference{Version: 2, ID: ref.ID}},
		{credentialFixtureBinding, "openai", credentials.Reference{Version: 1, ID: "../outside"}},
	} {
		if key, err := store.Resolve(input.binding, input.provider, input.ref); err != credentials.ErrUnavailable || key != "" {
			t.Fatal("invalid or missing reference returned a key or raw error")
		}
	}
	if _, err := os.Stat(store.directory); !os.IsNotExist(err) {
		t.Fatal("invalid input or missing resolve created a credential directory")
	}
	if err := os.Mkdir(store.directory, 0700); err != nil {
		t.Fatal(err)
	}
	if key, err := store.Resolve(credentialFixtureBinding, "openai", ref); err != credentials.ErrUnavailable || key != "" || len(credentialFiles(t, store.directory)) != 0 {
		t.Fatal("missing record resolution created a sidecar in an existing directory")
	}
	var absent *aiCredentialStore
	if _, err := absent.Stage(credentialFixtureBinding, "openai", credentialFixtureKey); err != credentials.ErrSave {
		t.Fatal("nil credential owner accepted a save")
	}
	if key, err := absent.Resolve(credentialFixtureBinding, "openai", ref); err != credentials.ErrUnavailable || key != "" {
		t.Fatal("nil credential owner returned a key")
	}
}

func TestAICredentialMaximumEscapedKeyRoundtrip(t *testing.T) {
	store := credentialFixture(t)
	key := strings.Repeat("\x00", credentials.MaxKeyBytes)
	ref, err := store.Stage(credentialFixtureBinding, "openai", key)
	if err != nil {
		t.Fatal("one-MiB input boundary was reduced by JSON escaping")
	}
	if got, err := store.Resolve(credentialFixtureBinding, "openai", ref); err != nil || got != key {
		t.Fatal("maximum escaped key did not roundtrip")
	}
}

func TestAICredentialRejectsBindingAndCiphertextReplacement(t *testing.T) {
	for _, change := range []string{"version", "reference", "reference version", "binding", "provider", "empty key", "oversized key", "unknown field", "trailing JSON", "invalid JSON", "invalid UTF8", "not DPAPI", "empty ciphertext"} {
		t.Run(change, func(t *testing.T) {
			store := credentialFixture(t)
			ref, err := store.Stage(credentialFixtureBinding, "openai", credentialFixtureKey)
			if err != nil {
				t.Fatal(err)
			}
			record := aiCredentialRecord{Version: 1, Reference: ref, Binding: credentialFixtureBinding, Provider: "openai", Key: credentialFixtureKey}
			switch change {
			case "version":
				record.Version = 2
			case "reference":
				record.Reference.ID = strings.Repeat("f", 32)
			case "reference version":
				record.Reference.Version = 2
			case "binding":
				record.Binding = strings.Repeat("f", 64)
			case "provider":
				record.Provider = "groq"
			case "empty key":
				record.Key = ""
			case "oversized key":
				record.Key = strings.Repeat("x", credentials.MaxKeyBytes+1)
			}
			plain, marshalErr := json.Marshal(record)
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			switch change {
			case "unknown field":
				plain = append(plain[:len(plain)-1], []byte(`,"unknown":true}`)...)
			case "trailing JSON":
				plain = append(plain, []byte(` {}`)...)
			case "invalid JSON":
				plain = []byte("not JSON")
			case "invalid UTF8":
				plain = []byte("\xff")
			}
			ciphertext, protectErr := usersecret.Protect(plain)
			clear(plain)
			if protectErr != nil {
				t.Fatal("cannot seal generated invalid record")
			}
			switch change {
			case "not DPAPI":
				ciphertext = []byte("not DPAPI")
			case "empty ciphertext":
				ciphertext = nil
			}
			path := store.recordPath(ref)
			if err := os.WriteFile(path, ciphertext, 0600); err != nil {
				t.Fatal(err)
			}
			beforeNames := credentialFiles(t, store.directory)
			if key, err := store.Resolve(credentialFixtureBinding, "openai", ref); err != credentials.ErrUnavailable || key != "" {
				t.Fatal("altered credential binding/schema/ciphertext returned a key")
			}
			got, readErr := os.ReadFile(path)
			if readErr != nil || !bytes.Equal(got, ciphertext) || !reflect.DeepEqual(credentialFiles(t, store.directory), beforeNames) {
				t.Fatal("failed resolution repaired or rewrote altered data")
			}
		})
	}
}

func TestAICredentialResolveRefusesUnsupportedAndRecoveryTargets(t *testing.T) {
	for _, scenario := range []string{"hardlink", "readonly", "pending existing", "pending absent", "oversized"} {
		t.Run(scenario, func(t *testing.T) {
			store := credentialFixture(t)
			ref, err := store.Stage(credentialFixtureBinding, "gemini", credentialFixtureKey)
			if err != nil {
				t.Fatal(err)
			}
			path := store.recordPath(ref)
			ciphertext, _ := os.ReadFile(path)
			switch scenario {
			case "hardlink":
				if err := os.Link(path, filepath.Join(store.directory, "unrelated-alias")); err != nil {
					t.Fatal(err)
				}
			case "readonly":
				if err := os.Chmod(path, 0400); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			case "pending existing", "pending absent":
				if err := os.WriteFile(configPendingPath(path), []byte("generated recovery marker"), 0600); err != nil {
					t.Fatal(err)
				}
				if scenario == "pending absent" {
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				}
			case "oversized":
				file, err := os.OpenFile(path, os.O_WRONLY, 0)
				if err != nil {
					t.Fatal(err)
				}
				err = file.Truncate(credentials.MaxRecordBytes + 1)
				closeErr := file.Close()
				if err != nil || closeErr != nil {
					t.Fatal("cannot prepare generated oversized ciphertext")
				}
			}
			beforeNames := credentialFiles(t, store.directory)
			if key, err := store.Resolve(credentialFixtureBinding, "gemini", ref); err != credentials.ErrUnavailable || key != "" {
				t.Fatal("unsupported/recovery target returned a key")
			}
			if !reflect.DeepEqual(credentialFiles(t, store.directory), beforeNames) {
				t.Fatal("refused resolution created or removed artifacts")
			}
			if scenario != "pending absent" && scenario != "oversized" {
				got, readErr := os.ReadFile(path)
				if readErr != nil || !bytes.Equal(got, ciphertext) {
					t.Fatal("refused resolution altered saved ciphertext")
				}
			}
		})
	}
}

func TestAICredentialStageNeverReturnsReferenceForFaultOrUnknownPublication(t *testing.T) {
	for _, fault := range []string{"marker create", "stage sync", "create race", "unknown first", "marker cleanup", "postcommit inspect"} {
		t.Run(fault, func(t *testing.T) {
			store := credentialFixture(t)
			id := strings.Repeat("b", 32)
			ref := credentials.Reference{Version: 1, ID: id}
			store.newID = func() (string, error) { return id, nil }
			ops := &faultDisk{fault: fault}
			store.ops = ops
			if got, err := store.Stage(credentialFixtureBinding, "openai", credentialFixtureKey); err != credentials.ErrSave || got != (credentials.Reference{}) {
				t.Fatal("failed/uncertain credential staging returned an active reference")
			}
			if key, err := store.Resolve(credentialFixtureBinding, "openai", ref); err != credentials.ErrUnavailable || key != "" {
				t.Fatal("failed/uncertain stage became readable credential authority")
			}
			if fault == "create race" {
				body, err := os.ReadFile(store.recordPath(ref))
				if err != nil || string(body) != "concurrent fixture owner" {
					t.Fatal("new-record publication overwrote a concurrent owner")
				}
			}
			if fault == "unknown first" || fault == "marker cleanup" || fault == "postcommit inspect" {
				if checkConfigPending(store.recordPath(ref)) != errConfigRecovery {
					t.Fatal("uncertain credential stage deleted recovery evidence")
				}
			}
		})
	}
	store := credentialFixture(t)
	store.newID = func() (string, error) { return "", errors.New("generated ID failure") }
	if ref, err := store.Stage(credentialFixtureBinding, "openai", credentialFixtureKey); err != credentials.ErrSave || ref != (credentials.Reference{}) || len(credentialFiles(t, store.directory)) != 0 {
		t.Fatal("reference generation failure created credential state")
	}
}
