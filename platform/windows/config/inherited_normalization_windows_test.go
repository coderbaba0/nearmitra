//go:build windows

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

// Delegate to the actual native implementation. Diagnostics contain static
// operation names and numeric errno only, never settings, paths or credentials.
type observedNativeSettings struct {
	nativeDiskOps
	steps         []nativeSettingsStep
	replaceNative func(string, string, string) error
}

type nativeSettingsStep struct {
	Operation string
	Errno     uint32
	Failed    bool
}

func (o *observedNativeSettings) note(operation string, err error) {
	var errno syscall.Errno
	_ = errors.As(err, &errno)
	o.steps = append(o.steps, nativeSettingsStep{operation, uint32(errno), err != nil})
}

func (o *observedNativeSettings) inspect(path string) (diskTarget, error) {
	target, err := o.nativeDiskOps.inspect(path)
	o.note("inspect", err)
	return target, err
}

func (o *observedNativeSettings) lock(path string, sd *windows.SECURITY_DESCRIPTOR) (io.Closer, error) {
	file, err := o.nativeDiskOps.lock(path, sd)
	o.note("lock", err)
	if err != nil {
		return nil, err
	}
	return &observedSettingsCloser{file, o, "lock.close"}, nil
}

func (o *observedNativeSettings) create(path string, sd *windows.SECURITY_DESCRIPTOR) (stagingFile, error) {
	role := "stage"
	if strings.HasSuffix(path, ".pending-v1") {
		role = "marker"
	}
	file, err := o.nativeDiskOps.create(path, sd)
	o.note(role+".create", err)
	if err != nil {
		return nil, err
	}
	return &observedSettingsFile{file, o, role}, nil
}

func (o *observedNativeSettings) replace(target, stage, backup string) error {
	replace := o.nativeDiskOps.replace
	if o.replaceNative != nil {
		replace = o.replaceNative
	}
	err := replace(target, stage, backup)
	o.note("replace", err)
	return err
}

func (o *observedNativeSettings) publishNew(stage, target string) error {
	err := o.nativeDiskOps.publishNew(stage, target)
	o.note("publish", err)
	return err
}

func (o *observedNativeSettings) remove(path string) error {
	err := o.nativeDiskOps.remove(path)
	o.note("remove", err)
	return err
}

type observedSettingsCloser struct {
	io.Closer
	owner *observedNativeSettings
	role  string
}

func (f *observedSettingsCloser) Close() error {
	err := f.Closer.Close()
	f.owner.note(f.role, err)
	return err
}

type observedSettingsFile struct {
	stagingFile
	owner *observedNativeSettings
	role  string
}

func (f *observedSettingsFile) Write(data []byte) (int, error) {
	n, err := f.stagingFile.Write(data)
	f.owner.note(f.role+".write", err)
	return n, err
}

func (f *observedSettingsFile) Sync() error {
	err := f.stagingFile.Sync()
	f.owner.note(f.role+".sync", err)
	return err
}

func (f *observedSettingsFile) Close() error {
	err := f.stagingFile.Close()
	f.owner.note(f.role+".close", err)
	return err
}

func TestNativeConfigNormalizesInheritedACLFixture(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config.json")
	want := AppConfig{DeviceID: "normalization-fixture", DeviceName: "Fixture", AvatarEmoji: "fixture", ThemeMode: "dark", SaveDirectory: filepath.Join(root, "saved")}
	// An ordinary inherited-ACL file, deliberately not Go's canonical spacing.
	// Do not protect or rewrite its DACL as part of preparing the test.
	before, err := json.MarshalIndent(want, "", "    ")
	if err != nil {
		t.Fatal("cannot encode synthetic inherited-ACL fixture")
	}
	if os.WriteFile(path, before, 0600) != nil {
		t.Fatal("cannot prepare synthetic inherited-ACL fixture")
	}
	initial, err := (nativeDiskOps{}).inspect(path)
	if err != nil {
		t.Fatal("cannot inspect synthetic inherited-ACL fixture")
	}
	initialPrincipals := nativeTargetPrincipals(t, path, initial)
	ops := &observedNativeSettings{}
	cm := &ConfigManager{path: path, disk: &configDiskStore{path: path, ops: ops}}
	cm.load()
	if cm.StartupError() != nil {
		t.Fatalf("inherited-ACL normalization refused; native steps=%+v", ops.steps)
	}
	after, err := (nativeDiskOps{}).inspect(path)
	normalized, jsonErr := json.MarshalIndent(want, "", "  ")
	if err != nil || jsonErr != nil || !bytes.Equal(after.data, normalized) || bytes.Equal(after.data, before) {
		t.Fatalf("normalization did not publish expected synthetic bytes; native steps=%+v", ops.steps)
	}
	if nativeAccessSignature(initial.security) != nativeAccessSignature(after.security) {
		logNativeAccessDifference(t, initial.security, after.security)
		t.Fatal("normalization changed inherited access")
	}
	if nativeTargetPrincipals(t, path, after) != initialPrincipals {
		t.Fatal("normalization changed the inherited fixture owner/group")
	}
	if checkConfigPending(path) != nil {
		t.Fatal("successful normalization left a recovery marker")
	}
	t.Logf("inherited-ACL normalization native steps=%+v", ops.steps)
}

func TestNativeConfigReaderContentionRetainsRecoveryWithoutRetry(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config.json")
	want := AppConfig{DeviceID: "reader-contention-fixture", DeviceName: "Fixture", AvatarEmoji: "fixture", ThemeMode: "dark", SaveDirectory: filepath.Join(root, "saved")}
	before, err := json.MarshalIndent(want, "", "    ")
	if err != nil || os.WriteFile(path, before, 0600) != nil {
		t.Fatal("cannot prepare synthetic reader-contention fixture")
	}
	ops := &observedNativeSettings{}
	replaceCalls := 0
	var replacementErr error
	ops.replaceNative = func(target, stage, backup string) error {
		replaceCalls++
		name, err := windows.UTF16PtrFromString(target)
		if err != nil {
			t.Fatal("cannot encode synthetic target")
		}
		// A read-only observer that omits FILE_SHARE_DELETE may coexist with
		// configuration reads, but must block the actual native replacement.
		handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatal("cannot hold temporary read-only observer")
		}
		replacementErr = (nativeDiskOps{}).replace(target, stage, backup)
		if windows.CloseHandle(handle) != nil {
			t.Fatal("cannot close temporary read-only observer")
		}
		return replacementErr
	}
	cm := &ConfigManager{path: path, disk: &configDiskStore{path: path, ops: ops}}
	cm.load()
	if !errors.Is(replacementErr, windows.ERROR_SHARING_VIOLATION) || replaceCalls != 1 {
		t.Fatalf("reader did not establish native sharing violation32; native steps=%+v", ops.steps)
	}
	if cm.StartupError() == nil || cm.config.DeviceID != "" || cm.disk.blocked != errConfigRecovery || checkConfigPending(path) != errConfigRecovery {
		t.Fatal("uncertain replacement did not refuse startup behind the recovery barrier")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("contended native replacement changed original synthetic bytes")
	}
	markerBytes, err := os.ReadFile(configPendingPath(path))
	var marker struct {
		Version int    `json:"version"`
		Stage   string `json:"stage"`
		Backup  string `json:"backup"`
	}
	if err != nil || json.Unmarshal(markerBytes, &marker) != nil || marker.Version != 1 || filepath.Base(marker.Stage) != marker.Stage || filepath.Base(marker.Backup) != marker.Backup {
		t.Fatal("contended replacement did not retain its synthetic recovery marker")
	}
	staged, err := os.ReadFile(filepath.Join(root, marker.Stage))
	normalized, jsonErr := json.MarshalIndent(want, "", "  ")
	if err != nil || jsonErr != nil || !bytes.Equal(staged, normalized) {
		t.Fatal("contended replacement did not retain the finished staged version")
	}
	if _, err := os.Lstat(filepath.Join(root, marker.Backup)); !os.IsNotExist(err) {
		t.Fatal("sharing violation unexpectedly moved the original target")
	}
	for _, step := range ops.steps {
		if step.Operation == "publish" || step.Operation == "remove" {
			t.Fatal("contended replacement attempted fallback publication or evidence removal")
		}
	}
	stepCount := len(ops.steps)
	cm.load()
	if cm.Save() == nil {
		t.Fatal("failed startup owner retried a settings save")
	}
	result := cm.disk.write(normalized)
	if result.outcome != recoveryRequired || result.err != errConfigRecovery || len(ops.steps) != stepCount || replaceCalls != 1 {
		t.Fatal("released reader caused an automatic retry or recovery bypass")
	}
	t.Logf("reader contention native steps=%+v", ops.steps)
}
