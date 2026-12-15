//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/usersecret"
)

type accessCompositionStore struct {
	read    localfile.ReadResult
	readErr error
	reads   int
	writes  int
}

func (s *accessCompositionStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.read, s.readErr
}

func (s *accessCompositionStore) Write([]byte) localfile.WriteResult {
	s.writes++
	return localfile.WriteResult{Outcome: localfile.Committed}
}

func accessCompositionCipher(t *testing.T, value externalConfig) []byte {
	t.Helper()
	plain, err := json.Marshal(value)
	if err != nil {
		t.Fatal("cannot encode generated access fixture")
	}
	defer clear(plain)
	ciphertext, err := usersecret.Protect(plain)
	if err != nil {
		t.Fatal("cannot protect generated access fixture")
	}
	return ciphertext
}

func TestAccessCompositionUsesSeparateFactoriesAndSingleOwners(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "uncreated", "extensions.json")
	accessPath := filepath.Join(filepath.Dir(path), "external-extension.dpapi")
	preferences := &accessCompositionStore{}
	access := &accessCompositionStore{read: localfile.ReadResult{Exists: true, Data: accessCompositionCipher(t, protectedAccessFixture())}}
	var events []string
	manager := NewWithStores(path, func(got string) localfile.Store {
		if got != path {
			t.Error("bundled factory received another role's path")
		}
		events = append(events, "bundled")
		return preferences
	}, func(got string) (localfile.Store, error) {
		if got != accessPath {
			t.Error("access factory received another role's path")
		}
		events = append(events, "access")
		return access, nil
	})
	external := manager.External()
	if external == nil || manager.External() != external || !reflect.DeepEqual(events, []string{"bundled", "access"}) || preferences.reads != 1 || access.reads != 1 {
		t.Fatal("composition recreated an owner, mixed role factories or repeated initialization")
	}
	if manager.Snapshot().Enabled || !external.Snapshot().Enabled || external.Snapshot().Pairing != "paired" {
		t.Fatal("separate bundled enable and saved external access were not preserved")
	}
	for i := 0; i < 3; i++ {
		manager.Snapshot()
		manager.Capabilities()
		external.Snapshot()
		external.Capabilities()
	}
	if preferences.reads != 1 || access.reads != 1 || preferences.writes != 0 || access.writes != 0 || len(events) != 2 {
		t.Fatal("cached observations repeated file initialization or saved preferences")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("injected composition touched a default file or created a parent")
	}
}

func TestAccessCompositionGuardedFailureDoesNotUseLegacySavedGrant(t *testing.T) {
	for _, name := range []string{"nil factory", "factory error", "nil store", "partial read error"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "extensions.json")
			accessPath := filepath.Join(filepath.Dir(path), "external-extension.dpapi")
			ciphertext := accessCompositionCipher(t, protectedAccessFixture())
			if err := os.WriteFile(accessPath, ciphertext, 0600); err != nil {
				t.Fatal("cannot prepare generated legacy grant fixture")
			}
			preferences := &accessCompositionStore{}
			access := &accessCompositionStore{read: localfile.ReadResult{Exists: true, Data: ciphertext}}
			calls := 0
			factory := AccessStoreFactory(func(string) (localfile.Store, error) {
				calls++
				switch name {
				case "factory error":
					return nil, errors.New("private-generated-access-path")
				case "nil store":
					return nil, nil
				default:
					access.readErr = errors.New("private-generated-access-read")
					return access, nil
				}
			})
			if name == "nil factory" {
				factory = nil
			}
			manager := NewWithStores(path, func(string) localfile.Store { return preferences }, factory)
			external := manager.External()
			state := external.Snapshot()
			if state.Enabled || state.Pairing != "unpaired" || state.PreferenceError == "" || strings.Contains(state.PreferenceError, "private-generated") {
				t.Fatal("failed guarded load used a legacy grant or exposed raw storage data")
			}
			if _, err := external.Remove(context.Background()); err == nil || access.writes != 0 {
				t.Fatal("failed guarded owner repaired or saved through a fallback")
			}
			if calls != map[bool]int{true: 0, false: 1}[name == "nil factory"] || preferences.reads != 1 || manager.External() != external {
				t.Fatal("failure recreated storage or changed the existing owner")
			}
			after, err := os.ReadFile(accessPath)
			if err != nil || !bytes.Equal(after, ciphertext) {
				t.Fatal("guarded failure changed the generated saved grant")
			}
			// The unchanged legacy constructor still reads its existing adapter;
			// the new production policy is selected only by NewWithStores.
			legacy := NewWithPreferenceStore(path, func(string) localfile.Store { return &accessCompositionStore{} })
			if !legacy.External().Snapshot().Enabled {
				t.Fatal("new composition silently changed the legacy constructor")
			}
		})
	}
}

func TestAccessCompositionEmptyPathCannotResolveDefaultStores(t *testing.T) {
	calls := 0
	manager := NewWithStores("", func(string) localfile.Store {
		calls++
		return &accessCompositionStore{}
	}, func(string) (localfile.Store, error) {
		calls++
		return &accessCompositionStore{}, nil
	})
	if calls != 0 || manager.Snapshot().Enabled || manager.Snapshot().PreferenceError == "" || manager.External().Snapshot().Enabled || manager.External().Snapshot().PreferenceError == "" {
		t.Fatal("missing role paths reached a factory or enabled an extension")
	}
}
