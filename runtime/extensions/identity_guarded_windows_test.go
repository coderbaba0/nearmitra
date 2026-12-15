//go:build windows

package extensions

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
)

func nativeIdentityRepository(t *testing.T, path string) (*guardedAdapterIdentity, *nativeAccessCounts) {
	t.Helper()
	counts := new(nativeAccessCounts)
	return &guardedAdapterIdentity{path: path, factory: func(got string) (localfile.Store, error) {
		counts.factories++
		if got != path {
			t.Error("identity factory received a different path")
		}
		if err := config.PrepareLocalFileParent(got, 0700); err != nil {
			return nil, err
		}
		return nativeAccessStore{config.NewBoundedLocalFileStore(got, IdentityMaxBytes), counts}, nil
	}}, counts
}

func TestIdentityGuardedNativeFirstUseLegacyAndRestart(t *testing.T) {
	definition, _ := TemperatureAdapter("online")
	path := filepath.Join(t.TempDir(), "new-profile", "identity.dpapi")
	repository, counts := nativeIdentityRepository(t, path)
	server, err := newAdapterServerWithIdentityRepository(path, definition, nil, repository)
	if err != nil || server == nil || counts.factories != 1 || counts.reads != 1 || counts.writes != 1 {
		t.Fatal("first-use native identity did not use one store and one write")
	}
	before := mustReadProtectedFixture(t, path)
	if bytes.Contains(before, server.identity.Key) || bytes.Contains(before, server.identity.Certificate) {
		t.Fatal("native identity file exposed key/certificate plaintext")
	}
	var legacy simulatorIdentity
	if protectedLoad(path, &legacy) != nil || !reflect.DeepEqual(legacy, server.identity) {
		t.Fatal("new identity changed existing DPAPI/JSON compatibility")
	}
	if _, err := os.Stat(path + ".lock-v1"); err != nil {
		t.Fatal("actual native identity owner did not use its stable lock")
	}
	nativeAccessNoStages(t, path)
	freshRepository, freshCounts := nativeIdentityRepository(t, path)
	fresh, err := newAdapterServerWithIdentityRepository(path, definition, nil, freshRepository)
	if err != nil || fresh.Fingerprint() != server.Fingerprint() || fresh.Identity() != server.Identity() || freshCounts.reads != 1 || freshCounts.writes != 0 {
		t.Fatal("restart replaced the key/fingerprint or rewrote identity")
	}
	for i := 0; i < 4; i++ {
		fresh.Identity()
		fresh.Fingerprint()
		fresh.Counts()
		fresh.IdentityStorageWarning()
	}
	if freshCounts.reads != 1 || freshCounts.writes != 0 {
		t.Fatal("passive identity diagnostics read storage")
	}
	nativeAccessBytes(t, path, before)
	_, paired := identityGuardedPair(t, fresh)
	if !validSecret(paired.GrantToken) || fresh.ResetAccess() != nil {
		t.Fatal("native pair/reset did not save the scoped grant")
	}
	if protectedLoad(path, &legacy) != nil || legacy.GrantHash != "" || !bytes.Equal(legacy.Key, server.identity.Key) || legacy.GrantOperation != ExternalTemperatureID {
		t.Fatal("clearing access changed identity or legacy grant semantics")
	}
	nativeAccessNoStages(t, path)
}

func TestIdentityGuardedNativeCorruptAndPendingNeverRegenerate(t *testing.T) {
	value := guardedIdentityFixture(t)
	definition, _ := TemperatureAdapter("online")
	for _, kind := range []string{"legacy valid", "legacy cleared", "pending valid", "pending absent", "malformed", "empty", "invalid JSON", "invalid identity", "raw 64KiB", "raw over 64KiB"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "identity.dpapi")
			current := cloneRepositoryIdentity(value)
			current.GrantHash = tokenHash("generated-grant")
			if kind == "legacy cleared" {
				current.GrantHash, current.GrantOperation = "", ExternalTemperatureID
			}
			if kind != "pending absent" && protectedSave(path, current) != nil {
				t.Fatal("cannot prepare generated legacy identity")
			}
			switch kind {
			case "malformed":
				_ = os.WriteFile(path, []byte("generated invalid DPAPI"), 0600)
			case "empty":
				_ = os.WriteFile(path, nil, 0600)
			case "invalid JSON":
				_ = os.WriteFile(path, legacyProtectedBytes(t, []byte("{")), 0600)
			case "invalid identity":
				_ = protectedSave(path, simulatorIdentity{Version: 2})
			case "raw 64KiB":
				_ = os.WriteFile(path, bytes.Repeat([]byte{'x'}, IdentityMaxBytes), 0600)
			case "raw over 64KiB":
				_ = os.WriteFile(path, bytes.Repeat([]byte{'x'}, IdentityMaxBytes+1), 0600)
			case "pending valid", "pending absent":
				if os.WriteFile(path+".pending-v1", []byte("generated recovery evidence"), 0600) != nil {
					t.Fatal("cannot create generated pending marker")
				}
			}
			var before []byte
			var info os.FileInfo
			if kind != "pending absent" {
				before, info = mustReadProtectedFixture(t, path), mustIdentityInfo(t, path)
			}
			repository, counts := nativeIdentityRepository(t, path)
			server, err := newAdapterServerWithIdentityRepository(path, definition, nil, repository)
			valid := kind == "legacy valid" || kind == "legacy cleared"
			if (err == nil) != valid || (server != nil) != valid || counts.factories != 1 || counts.reads != 1 || counts.writes != 0 {
				t.Fatal("corrupt/pending identity was regenerated or valid legacy data was rejected")
			}
			if !valid && repository.Save(value) == nil {
				t.Fatal("refused identity load enabled a later write")
			}
			if kind == "pending absent" {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Fatal("recovery-pending absence generated a new key")
				}
			} else {
				nativeAccessBytes(t, path, before)
				if !os.SameFile(info, mustIdentityInfo(t, path)) {
					t.Fatal("identity refusal replaced the existing canonical object")
				}
			}
			if kind == "pending valid" || kind == "pending absent" {
				marker, err := os.ReadFile(path + ".pending-v1")
				if err != nil || string(marker) != "generated recovery evidence" {
					t.Fatal("identity load repaired or removed recovery evidence")
				}
			} else {
				nativeAccessNoStages(t, path)
			}
			if kind == "raw over 64KiB" && counts.lastReadBytes != 0 {
				t.Fatal("oversized native record returned ciphertext bytes")
			}
		})
	}
}

func mustIdentityInfo(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal("cannot inspect generated identity object")
	}
	return info
}

func TestIdentityGuardedNativeUnsupportedBeforeLoadAndSave(t *testing.T) {
	definition, _ := TemperatureAdapter("online")
	for _, kind := range []string{"readonly", "hardlink", "symlink", "sharing"} {
		for _, warm := range []bool{false, true} {
			t.Run(kind+map[bool]string{false: "/load", true: "/save"}[warm], func(t *testing.T) {
				value := guardedIdentityFixture(t)
				value.GrantHash = tokenHash("generated-grant")
				path := filepath.Join(t.TempDir(), "identity.dpapi")
				if protectedSave(path, value) != nil {
					t.Fatal("cannot seed generated identity")
				}
				before := mustReadProtectedFixture(t, path)
				repository, counts := nativeIdentityRepository(t, path)
				var server *AdapterServer
				if warm {
					var err error
					server, err = newAdapterServerWithIdentityRepository(path, definition, nil, repository)
					if err != nil {
						t.Fatal("ordinary identity failed before unsupported mutation")
					}
				}
				release := func() {}
				switch kind {
				case "readonly":
					if os.Chmod(path, 0400) != nil {
						t.Fatal("cannot create generated readonly identity")
					}
					t.Cleanup(func() { _ = os.Chmod(path, 0600) })
				case "hardlink":
					if os.Link(path, path+".alias") != nil {
						t.Fatal("cannot create generated identity hardlink")
					}
				case "symlink":
					target := path + ".target"
					if os.Rename(path, target) != nil {
						t.Fatal("cannot prepare generated identity link")
					}
					protectedAbsenceSymlink(t, target, path)
				case "sharing":
					name, _ := windows.UTF16PtrFromString(path)
					handle, err := windows.CreateFile(name, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
					if err != nil {
						t.Fatal("cannot create generated identity sharing denial")
					}
					closed := false
					release = func() {
						if !closed {
							closed = true
							if windows.CloseHandle(handle) != nil {
								t.Error("cannot release generated identity sharing denial")
							}
						}
					}
					defer release()
				}
				info := mustIdentityInfo(t, path)
				if warm {
					if server.ResetAccess() == nil || server.identity.GrantHash != value.GrantHash || counts.writes != 1 {
						t.Fatal("failed native reset changed the saved/RAM grant")
					}
					if server.ResetAccess() == nil || counts.writes != 1 {
						t.Fatal("failed native identity owner retried a write")
					}
				} else {
					var err error
					server, err = newAdapterServerWithIdentityRepository(path, definition, nil, repository)
					if err == nil || server != nil || counts.writes != 0 {
						t.Fatal("unsupported native identity load opened access")
					}
				}
				release()
				nativeAccessBytes(t, path, before)
				if !os.SameFile(info, mustIdentityInfo(t, path)) {
					t.Fatal("refused identity operation replaced a canonical object")
				}
				nativeAccessNoStages(t, path)
			})
		}
	}
}

func TestIdentityGuardedNativeStaleOwnerAndFailedResetRestart(t *testing.T) {
	for _, kind := range []string{"stale", "readonly reset"} {
		t.Run(kind, func(t *testing.T) {
			value := guardedIdentityFixture(t)
			token := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			value.GrantHash, value.GrantOperation = tokenHash(token), ExternalTemperatureID
			path := filepath.Join(t.TempDir(), "identity.dpapi")
			if protectedSave(path, value) != nil {
				t.Fatal("cannot seed generated identity revision")
			}
			definition, _ := TemperatureAdapter("online")
			currentRepository, _ := nativeIdentityRepository(t, path)
			staleRepository, counts := nativeIdentityRepository(t, path)
			current, err := newAdapterServerWithIdentityRepository(path, definition, nil, currentRepository)
			if err != nil {
				t.Fatal("cannot load generated current owner")
			}
			stale, err := newAdapterServerWithIdentityRepository(path, definition, nil, staleRepository)
			if err != nil {
				t.Fatal("cannot load generated stale owner")
			}
			if kind == "stale" {
				if current.ResetAccess() != nil {
					t.Fatal("current owner failed to save cleared access")
				}
			} else {
				if os.Chmod(path, 0400) != nil {
					t.Fatal("cannot create generated failed-reset fixture")
				}
				t.Cleanup(func() { _ = os.Chmod(path, 0600) })
			}
			before := mustReadProtectedFixture(t, path)
			if stale.ResetAccess() == nil || stale.identity.GrantHash != value.GrantHash || counts.writes != 1 {
				t.Fatal("stale/refused reset overwrote a new revision or changed RAM grant")
			}
			if stale.ResetAccess() == nil || counts.writes != 1 {
				t.Fatal("blocked identity owner retried saving")
			}
			nativeAccessBytes(t, path, before)
			if kind == "readonly reset" && os.Chmod(path, 0600) != nil {
				t.Fatal("cannot release generated readonly fixture")
			}
			freshRepository, _ := nativeIdentityRepository(t, path)
			fresh, err := newAdapterServerWithIdentityRepository(path, definition, nil, freshRepository)
			if err != nil || fresh.Fingerprint() != current.Fingerprint() {
				t.Fatal("restart changed identity after a failed reset")
			}
			code := protectedRepositoryRequest(fresh, http.MethodGet, "read", token, nil).Code
			want := 401
			if kind == "readonly reset" {
				want = 200
			}
			if code != want {
				t.Fatal("restart hid the persisted grant/revoke outcome")
			}
		})
	}
}
