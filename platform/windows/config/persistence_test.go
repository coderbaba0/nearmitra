package config

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

var errDiskFixture = errors.New("private synthetic storage fault")

type faultStage struct {
	stagingFile
	fault, role string
}

func (f faultStage) Write(p []byte) (int, error) {
	if f.fault == f.role+" write" {
		return 0, errDiskFixture
	}
	if f.fault == f.role+" short" {
		return f.stagingFile.Write(p[:len(p)/2])
	}
	return f.stagingFile.Write(p)
}
func (f faultStage) Sync() error {
	if f.fault == f.role+" sync" {
		return errDiskFixture
	}
	return f.stagingFile.Sync()
}
func (f faultStage) Close() error {
	err := f.stagingFile.Close()
	if f.fault == f.role+" close" {
		return errors.Join(err, errDiskFixture)
	}
	return err
}

type faultDisk struct {
	nativeDiskOps
	fault     string
	mutations int
	published bool
}

func (f *faultDisk) inspect(path string) (diskTarget, error) {
	if f.published && f.fault == "postcommit inspect" {
		return diskTarget{}, errDiskFixture
	}
	return f.nativeDiskOps.inspect(path)
}
func (f *faultDisk) create(path string, security *windows.SECURITY_DESCRIPTOR) (stagingFile, error) {
	role := "stage"
	if strings.HasSuffix(path, ".pending-v1") {
		role = "marker"
	}
	if f.fault == role+" create" {
		return nil, errDiskFixture
	}
	file, err := f.nativeDiskOps.create(path, security)
	if err != nil {
		return nil, err
	}
	return faultStage{file, f.fault, role}, nil
}
func (f *faultDisk) replace(target, stage, backup string) error {
	f.mutations++
	if f.fault == "1175" {
		return syscall.Errno(1175)
	}
	if f.fault == "1176" {
		return syscall.Errno(1176)
	}
	if f.fault == "1177" || f.fault == "unknown partial" {
		if err := os.Rename(target, backup); err != nil {
			return err
		}
		if f.fault == "1177" {
			return syscall.Errno(1177)
		}
		return errDiskFixture
	}
	err := f.nativeDiskOps.replace(target, stage, backup)
	f.published = err == nil
	return err
}
func (f *faultDisk) publishNew(stage, target string) error {
	f.mutations++
	if f.fault == "create race" {
		if err := os.WriteFile(target, []byte("concurrent fixture owner"), 0600); err != nil {
			return err
		}
	}
	err := f.nativeDiskOps.publishNew(stage, target)
	f.published = err == nil
	if err == nil && f.fault == "unknown first" {
		return errDiskFixture
	}
	return err
}
func (f *faultDisk) remove(path string) error {
	if f.fault == "backup cleanup" && strings.HasSuffix(path, ".bak") {
		return errDiskFixture
	}
	if f.fault == "marker cleanup" && strings.HasSuffix(path, ".pending-v1") {
		return errDiskFixture
	}
	return f.nativeDiskOps.remove(path)
}

func transactionFixture(t *testing.T, existing bool) (*ConfigManager, []byte) {
	t.Helper()
	root := t.TempDir()
	path := filepath.Join(root, "NearMitra", "config.json")
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	cfg := permissionSnapshotFixture()
	body, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if existing {
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cm := &ConfigManager{config: cfg, path: path, disk: newConfigDiskStore(path)}
	if _, err := cm.disk.read(); err != nil {
		t.Fatal("fixture read failed", err)
	}
	return cm, body
}

func TestConfigTransactionPrecommitFaults(t *testing.T) {
	for _, fault := range []string{"marker create", "marker write", "marker short", "marker sync", "marker close", "stage create", "stage write", "stage short", "stage sync", "stage close", "1175", "1176"} {
		t.Run(fault, func(t *testing.T) {
			cm, old := transactionFixture(t, true)
			ops := &faultDisk{fault: fault}
			cm.disk.ops = ops
			err := cm.SetThemeMode("light")
			if err == nil || strings.Contains(err.Error(), "private") {
				t.Fatal("failed save did not return a redacted failure")
			}
			got, readErr := os.ReadFile(cm.path)
			if readErr != nil || !bytes.Equal(got, old) || cm.GetConfig().ThemeMode != "light" || cm.StartupError() != nil {
				t.Fatal("precommit failure changed old bytes or rolled back RAM")
			}
			if !strings.HasPrefix(fault, "117") && ops.mutations != 0 {
				t.Fatal("precommit fault reached canonical publication")
			}
		})
	}
}

func TestConfigTransactionRecoveryAndRAMRevocation(t *testing.T) {
	for _, fault := range []string{"1177", "unknown partial", "backup cleanup", "marker cleanup", "postcommit inspect"} {
		t.Run(fault, func(t *testing.T) {
			cm, old := transactionFixture(t, true)
			ops := &faultDisk{fault: fault}
			cm.disk.ops = ops
			err := cm.SetThemeMode("light")
			wasCommitted := fault == "backup cleanup" || fault == "marker cleanup" || fault == "postcommit inspect"
			if wasCommitted != (err == nil) {
				t.Fatal("committed warning was confused with failed publication")
			}
			if checkConfigPending(cm.path) != errConfigRecovery {
				t.Fatal("uncertain cleanup lost durable marker")
			}
			if !wasCommitted {
				if _, err := os.Stat(cm.path); !os.IsNotExist(err) {
					t.Fatal("partial fixture did not remove canonical name")
				}
				backups, _ := filepath.Glob(filepath.Join(filepath.Dir(cm.path), ".nearmitra-config-*.bak"))
				if len(backups) != 1 {
					t.Fatal("original backup was not retained")
				}
				data, _ := os.ReadFile(backups[0])
				if !bytes.Equal(data, old) {
					t.Fatal("original backup bytes changed")
				}
			}
			before := ops.mutations
			security := cm.GetStreamingSecurity()
			security.AllowCamera, security.AllowAudio, security.AlwaysTrust = false, false, false
			security.TrustedDevices = nil
			if cm.SetStreamingSecurity(security) != errConfigRecovery || cm.RemoveTrustedDevice("trusted-a") != errConfigRecovery {
				t.Fatal("blocked storage did not report recovery")
			}
			ai := cm.GetConfig().AIConfig
			ai.ShareAI = false
			if cm.SetAIConfig(ai) != errConfigRecovery || cm.GetConfig().AIConfig.ShareAI || cm.GetStreamingSecurity().AllowCamera || len(cm.GetStreamingSecurity().TrustedDevices) != 0 || ops.mutations != before || cm.StartupError() != nil {
				t.Fatal("runtime persistence block prevented revocation or tried another commit")
			}
			restarted := &ConfigManager{path: cm.path, config: permissionSnapshotFixture()}
			restarted.load()
			if restarted.StartupError() == nil || !reflect.DeepEqual(restarted.GetConfig(), AppConfig{}) {
				t.Fatal("restart consumed recovery as a fresh/valid configuration")
			}
			t.Setenv("APPDATA", filepath.Dir(filepath.Dir(cm.path)))
			if cfg, err := ReadAIConfig(); err != errConfigRecovery || !reflect.DeepEqual(cfg, AppConfig{}.AIConfig) {
				t.Fatal("read-only MCP config consumed an interrupted transaction")
			}
		})
	}
}

func TestConfigTransactionFirstCreateAndStaleOwner(t *testing.T) {
	t.Run("uncertain first publication", func(t *testing.T) {
		cm, _ := transactionFixture(t, false)
		cm.disk.ops = &faultDisk{fault: "unknown first"}
		if cm.Save() != errConfigRecovery || checkConfigPending(cm.path) != errConfigRecovery {
			t.Fatal("unknown first publication lost recovery marker")
		}
		fresh := &ConfigManager{path: cm.path, config: permissionSnapshotFixture()}
		fresh.load()
		if fresh.StartupError() == nil || fresh.GetConfig().DeviceID != "" {
			t.Fatal("uncertain publication was accepted on restart")
		}
		t.Setenv("APPDATA", filepath.Dir(filepath.Dir(cm.path)))
		if _, err := ReadAIConfig(); err != errConfigRecovery {
			t.Fatal("MCP config ignored uncertain first publication")
		}
	})
	t.Run("failed first identity publication", func(t *testing.T) {
		cm, _ := transactionFixture(t, false)
		cm.config.DeviceID = ""
		cm.disk.ops = &faultDisk{fault: "stage sync"}
		cm.load()
		if cm.StartupError() == nil || cm.GetConfig().DeviceID != "" {
			t.Fatal("failed first save exposed a non-durable identity")
		}
		if _, err := os.Stat(cm.path); !os.IsNotExist(err) {
			t.Fatal("failed first publication created canonical config")
		}
	})
	t.Run("first create race", func(t *testing.T) {
		cm, _ := transactionFixture(t, false)
		cm.disk.ops = &faultDisk{fault: "create race"}
		if cm.Save() == nil {
			t.Fatal("concurrent destination was overwritten")
		}
		got, _ := os.ReadFile(cm.path)
		if string(got) != "concurrent fixture owner" {
			t.Fatal("first publish changed the other destination")
		}
	})
	t.Run("stale writer", func(t *testing.T) {
		first, _ := transactionFixture(t, true)
		second := &ConfigManager{path: first.path, config: permissionSnapshotFixture()}
		second.load()
		if first.SetThemeMode("light") != nil {
			t.Fatal("first writer failed")
		}
		before, _ := os.ReadFile(first.path)
		if second.SetDeviceName("stale fixture name") != errConfigConflict || second.Save() != errConfigConflict {
			t.Fatal("stale owner overwrote a newer revision")
		}
		after, _ := os.ReadFile(first.path)
		if !bytes.Equal(before, after) {
			t.Fatal("stale-owner refusal changed current bytes")
		}
	})
}

func TestConfigPendingReadIsSideEffectFree(t *testing.T) {
	for _, canonical := range []bool{false, true} {
		cm, _ := transactionFixture(t, canonical)
		t.Setenv("APPDATA", filepath.Dir(filepath.Dir(cm.path)))
		if err := os.WriteFile(configPendingPath(cm.path), []byte("malformed fixture marker"), 0600); err != nil {
			t.Fatal(err)
		}
		before, _ := os.ReadDir(filepath.Dir(cm.path))
		if _, err := ReadAIConfig(); err != errConfigRecovery {
			t.Fatal("marker was ignored by metadata reader")
		}
		after, _ := os.ReadDir(filepath.Dir(cm.path))
		if len(before) != len(after) {
			t.Fatal("read-only metadata created or cleaned files")
		}
	}
}

// The child pauses INSIDE the real writer after its synced marker/staging or
// successful publication. Killing only that disposable child exercises actual
// restart barriers, not a manually fabricated marker or a power-loss claim.
type interruptedDisk struct {
	nativeDiskOps
	phase string
}

func pauseConfigChild() {
	_, _ = io.WriteString(os.Stdout, "MARKED\n")
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

type interruptedStage struct{ stagingFile }

func (s interruptedStage) Sync() error {
	if err := s.stagingFile.Sync(); err != nil {
		return err
	}
	pauseConfigChild()
	return nil
}

func (d interruptedDisk) create(path string, security *windows.SECURITY_DESCRIPTOR) (stagingFile, error) {
	if strings.HasSuffix(path, ".tmp") && d.phase == "marker" {
		pauseConfigChild()
	}
	file, err := d.nativeDiskOps.create(path, security)
	if err == nil && strings.HasSuffix(path, ".tmp") && d.phase == "stage" {
		return interruptedStage{file}, nil
	}
	return file, err
}

func (d interruptedDisk) remove(path string) error {
	if strings.HasSuffix(path, ".pending-v1") && d.phase == "commit" {
		pauseConfigChild()
	}
	return d.nativeDiskOps.remove(path)
}

func TestConfigLockAcrossProcess(t *testing.T) {
	if path := os.Getenv("NEARMITRA_CONFIG_LOCK_CHILD"); path != "" {
		store := newConfigDiskStore(path)
		if _, err := store.read(); err != nil {
			t.Fatal("child could not load fixture")
		}
		store.ops = interruptedDisk{phase: os.Getenv("NEARMITRA_CONFIG_INTERRUPT")}
		cfg := permissionSnapshotFixture()
		cfg.ThemeMode = "light"
		payload, _ := json.MarshalIndent(cfg, "", "  ")
		store.write(payload)
		t.Fatal("child writer did not pause at the requested boundary")
	}
	for _, phase := range []string{"marker", "stage", "commit"} {
		t.Run(phase, func(t *testing.T) { configInterruptedProcess(t, phase) })
	}
}

func configInterruptedProcess(t *testing.T, phase string) {
	cm, _ := transactionFixture(t, true)
	target, err := (nativeDiskOps{}).inspect(cm.path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestConfigLockAcrossProcess$")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "NEARMITRA_CONFIG_LOCK_CHILD="+cm.path, "NEARMITRA_CONFIG_INTERRUPT="+phase)
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal("could not start fixture child")
	}
	defer func() {
		_ = input.Close()
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	reader := bufio.NewReader(output)
	if line, _ := reader.ReadString('\n'); line != "MARKED\n" {
		t.Fatal("child lock fixture failed")
	}
	if other, err := (nativeDiskOps{}).lock(cm.path+".lock-v1", target.security); err == nil {
		_ = other.Close()
		t.Fatal("second process acquired an owned lock")
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if _, err := newConfigDiskStore(cm.path).read(); err != errConfigRecovery {
		t.Fatal("process death erased recovery barrier")
	}
	t.Setenv("APPDATA", filepath.Dir(filepath.Dir(cm.path)))
	if _, err := ReadAIConfig(); err != errConfigRecovery {
		t.Fatal("MCP settings read ignored crashed writer")
	}
}
