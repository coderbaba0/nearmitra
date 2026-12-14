//go:build windows

package config

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/protocols/models"
	"nearmitra-windows-app/runtime/credentials"
)

func TestMetadataLimitsEngineRejectsBeforeIOAndAllowsRetry(t *testing.T) {
	if localfile.MaxSettingsBytes != 8_388_608 || localfile.MaxHistoryBytes != 33_554_432 {
		t.Fatal("approved byte policy changed")
	}
	// A nil provider panics if the preflight ever attempts storage.
	store := &configDiskStore{maxBytes: 64}
	result := store.write(make([]byte, 65))
	if result.outcome != notCommitted || !errors.Is(result.err, errConfigReadLimit) || store.ready || store.blocked != nil {
		t.Fatal("oversize preflight touched or poisoned an uninitialized owner")
	}
	for _, size := range []int{0, 63, 64, 65} {
		t.Run(fmt.Sprintf("bytes_%d", size), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "metadata.json")
			owner := newMetadataDiskStore(path, 64)
			payload := bytes.Repeat([]byte("x"), size)
			result := owner.write(payload)
			if size > 64 {
				if result.outcome != notCommitted || !errors.Is(result.err, errConfigReadLimit) {
					t.Fatal("oversize write was published")
				}
				entries, _ := os.ReadDir(filepath.Dir(path))
				if len(entries) != 0 {
					t.Fatal("oversize first-use write created artifacts")
				}
				if owner.write([]byte("ok")).outcome != committed {
					t.Fatal("size refusal poisoned smaller retry")
				}
			} else {
				if result.outcome != committed || result.err != nil || result.warning != nil {
					t.Fatal("valid boundary failed", result)
				}
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, payload) {
					t.Fatal("published boundary differs")
				}
				before, _ := os.ReadDir(filepath.Dir(path))
				if owner.write(make([]byte, 65)).outcome != notCommitted {
					t.Fatal("oversize replacement committed")
				}
				after, _ := os.ReadDir(filepath.Dir(path))
				if len(before) != len(after) {
					t.Fatal("rejected replacement added artifacts")
				}
				got, _ = os.ReadFile(path)
				if !bytes.Equal(got, payload) {
					t.Fatal("rejected replacement changed prior bytes")
				}
			}
		})
	}
}

func TestMetadataLimitsBoundedInspectionAndOwnerSpecificHistory(t *testing.T) {
	for _, size := range []int{0, 64, 65} {
		path := filepath.Join(t.TempDir(), "metadata.json")
		body := bytes.Repeat([]byte("x"), size)
		if os.WriteFile(path, body, 0600) != nil {
			t.Fatal("fixture write failed")
		}
		before, err := (nativeDiskOps{}).inspect(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := (metadataDiskOps{maxBytes: 64}).inspect(path)
		if size > 64 {
			if !errors.Is(err, errConfigReadLimit) || got.exists || got.data != nil {
				t.Fatal("oversized read returned bytes/availability")
			}
		} else if err != nil || !bytes.Equal(got.data, body) || got.identity != before.identity {
			t.Fatal("bounded read changed identity/valid bytes")
		}
		after, err := (nativeDiskOps{}).inspect(path)
		if err != nil || after.identity != before.identity || !bytes.Equal(after.data, body) {
			t.Fatal("read changed original")
		}
	}
	// This real native file exceeds settings8MiB but belongs to history32MiB.
	path := filepath.Join(t.TempDir(), "chat_history.json")
	body := append([]byte("[]"), bytes.Repeat([]byte(" "), int(localfile.MaxSettingsBytes)-1)...)
	owner := NewLocalFileStore(path)
	if result := owner.Write(body); result.Outcome != localfile.Committed || result.Err != nil || result.Warning != nil {
		t.Fatal("history inherited the settings limit", result)
	}
	fresh := NewLocalFileStore(path)
	read, err := fresh.Read()
	if err != nil || !read.Exists || !bytes.Equal(read.Data, body) {
		t.Fatal("history above8MiB was not readable")
	}
	if _, err := inspectSettingsFile(path); !errors.Is(err, errConfigReadLimit) {
		t.Fatal("settings role did not enforce8MiB")
	}
}

func TestMetadataLimitsSparseOversizePreservesFileAndNoArtifacts(t *testing.T) {
	for _, limit := range []int64{localfile.MaxSettingsBytes, localfile.MaxHistoryBytes} {
		path := filepath.Join(t.TempDir(), "large.json")
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err != nil {
			t.Fatal(err)
		}
		var returned uint32
		handle := windows.Handle(file.Fd())
		if err := windows.DeviceIoControl(handle, windows.FSCTL_SET_SPARSE, nil, 0, nil, 0, &returned, nil); err != nil {
			file.Close()
			t.Skip("temporary volume lacks sparse support")
		}
		var info windows.ByHandleFileInformation
		if windows.GetFileInformationByHandle(handle, &info) != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_SPARSE_FILE == 0 {
			file.Close()
			t.Fatal("sparse fixture not established")
		}
		if file.Truncate(1<<32+17) != nil {
			file.Close()
			t.Fatal("cannot set sparse extent")
		}
		file.Close()
		before, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		owner := newMetadataDiskStore(path, limit)
		value, err := owner.read()
		if !errors.Is(err, errConfigReadLimit) || value.exists || value.data != nil || owner.ready {
			t.Fatal("large sparse file was read/accepted")
		}
		entries, _ := os.ReadDir(filepath.Dir(path))
		after, _ := os.Stat(path)
		if len(entries) != 1 || !os.SameFile(before, after) || after.Size() != before.Size() {
			t.Fatal("rejected read changed file or created lock/recovery state")
		}
	}
}

func TestMetadataLimitsSerializedConfigAndRuntimeRevocation(t *testing.T) {
	cm := permissionSnapshotManager(t, permissionSnapshotFixture())
	candidate := cm.config
	candidate.AIConfig.SystemPrompt = ""
	base, err := cm.encodeCandidateUnsafe(candidate, nil)
	if err != nil {
		t.Fatal(err)
	}
	candidate.AIConfig.SystemPrompt = strings.Repeat("x", int(localfile.MaxSettingsBytes)-len(base))
	body, err := cm.encodeCandidateUnsafe(candidate, nil)
	if err != nil || int64(len(body)) != localfile.MaxSettingsBytes {
		t.Fatal("exact serialized settings boundary rejected")
	}
	writes := 0
	cm.config = candidate
	cm.writeFile = func(string, []byte, os.FileMode) error { writes++; return nil }
	if cm.Save() != nil || writes != 1 {
		t.Fatal("exact candidate did not reach writer")
	}
	candidate.AIConfig.SystemPrompt += "x"
	if _, err := cm.encodeCandidateUnsafe(candidate, nil); !errors.Is(err, errSettingsSizeLimit) {
		t.Fatal("one encoded byte beyond the limit was accepted")
	}
	// Leave enough excess after the following revocation removes serialized
	// trusted-device entries; that shrink must not accidentally make it fit.
	candidate.AIConfig.SystemPrompt += strings.Repeat("x", 1024)
	if !errors.Is(cm.SetAIConfig(candidate.AIConfig), errSettingsSizeLimit) || writes != 1 {
		t.Fatal("oversized candidate reached write seam")
	}
	security := cm.GetStreamingSecurity()
	security.AllowCamera = false
	security.AlwaysTrust = false
	security.TrustedDevices = nil
	if !errors.Is(cm.SetStreamingSecurity(security), errSettingsSizeLimit) || cm.GetStreamingSecurity().AllowCamera || cm.GetStreamingSecurity().AlwaysTrust || writes != 1 {
		t.Fatal("limit failure rolled back RAM revocation or wrote disk")
	}
	ai := cm.GetConfig().AIConfig
	ai.SystemPrompt = "small retry"
	if cm.SetAIConfig(ai) != nil || writes != 2 || cm.StartupError() != nil {
		t.Fatal("size refusal poisoned smaller save")
	}
	// JSON escaping, rather than input character count, determines the ceiling.
	ai.SystemPrompt = strings.Repeat("<", int(localfile.MaxSettingsBytes)/6)
	candidate.AIConfig = ai
	if _, err := cm.encodeCandidateUnsafe(candidate, nil); !errors.Is(err, errSettingsSizeLimit) {
		t.Fatal("serialized escape overhead bypassed settings cap")
	}
}

func TestMetadataLimitsCredentialPreflightNoStageAndSmallerRetry(t *testing.T) {
	cm, store := credentialConfigFixture(t)
	before, fields := readCredentialConfig(t, cm)
	original := cm.GetConfig()
	ai := original.AIConfig
	ai.SystemPrompt = strings.Repeat("x", int(localfile.MaxSettingsBytes))
	ai.ShareAI = false
	if err := cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "synthetic-new"}); !errors.Is(err, errSettingsSizeLimit) {
		t.Fatal("aggregate size refusal lost its reason", err)
	}
	if len(store.staged) != 0 || !reflect.DeepEqual(cm.GetConfig(), original) || cm.disk.blocked != nil {
		t.Fatal("oversize staged a secret, changed runtime or blocked owner")
	}
	after, nextFields := readCredentialConfig(t, cm)
	if !bytes.Equal(after, before) || !reflect.DeepEqual(fields, nextFields) {
		t.Fatal("oversize altered saved keys/refs")
	}
	ai.SystemPrompt = "small"
	if cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "synthetic-new"}) != nil || len(store.staged) != 1 {
		t.Fatal("smaller key update failed")
	}
	saved, _ := readCredentialConfig(t, cm)
	if bytes.Contains(saved, []byte("synthetic-new")) || cm.GetConfig().AIConfig.GeminiAPIKey != "synthetic-new" {
		t.Fatal("key lost DPAPI-reference semantics")
	}
	if cm.GetConfig().AIConfig.ShareAI != original.AIConfig.ShareAI {
		t.Fatal("key preflight replayed changed permission")
	}
	// Existing valid refs are fixed width; replacing/adding two providers must
	// keep the same publication and permission behavior after preflight.
	if cm.SetAIConfigWithKeys(cm.GetConfig().AIConfig, map[string]string{"openai": "another", "groq": "third"}) != nil || len(store.staged) != 3 {
		t.Fatal("projected refs changed multi-provider staging")
	}
	for _, ref := range cm.aiCredentialRefs {
		if !credentials.ValidReference(ref) {
			t.Fatal("invalid ref published")
		}
	}
}

func TestMetadataLimitsCredentialProjectedExactBoundary(t *testing.T) {
	for _, extra := range []int{0, 1} {
		t.Run(fmt.Sprintf("extra_%d", extra), func(t *testing.T) {
			cm, store := credentialConfigFixture(t)
			original := cm.GetConfig()
			before, _ := os.ReadFile(cm.path)
			ai := original.AIConfig
			ai.SystemPrompt = ""
			refs := map[string]credentials.Reference{"gemini": {Version: credentials.Version, ID: strings.Repeat("f", 32)}}
			raw, err := json.Marshal(aiCredentialEnvelope{Version: credentials.Version, Providers: refs})
			if err != nil {
				t.Fatal(err)
			}
			base, err := cm.encodeCandidateUnsafe(cm.keyUpdateCandidateUnsafe(ai, refs), raw)
			if err != nil {
				t.Fatal(err)
			}
			ai.SystemPrompt = strings.Repeat("x", int(localfile.MaxSettingsBytes)-len(base)+extra)
			err = cm.SetAIConfigWithKeys(ai, map[string]string{"gemini": "synthetic-boundary-key"})
			if extra == 1 {
				if !errors.Is(err, errSettingsSizeLimit) || len(store.staged) != 0 || !reflect.DeepEqual(cm.GetConfig(), original) {
					t.Fatal("+1 projected candidate staged/activated a secret or changed permission state")
				}
				after, _ := os.ReadFile(cm.path)
				if !bytes.Equal(after, before) {
					t.Fatal("+1 projected candidate changed saved bytes")
				}
			} else {
				if err != nil || len(store.staged) != 1 {
					t.Fatal("exact projected boundary rejected", err)
				}
				saved, _ := os.ReadFile(cm.path)
				current := cm.GetConfig()
				if int64(len(saved)) != localfile.MaxSettingsBytes || bytes.Contains(saved, []byte("synthetic-boundary-key")) || current.AIConfig.GeminiAPIKey != "synthetic-boundary-key" || current.AIConfig.ShareAI != original.AIConfig.ShareAI {
					t.Fatal("fixed-width actual reference changed size, plaintext or permissions")
				}
			}
		})
	}
}

func TestMetadataLimitsReadAIAndStartupNoRewriteOrFallback(t *testing.T) {
	path, cfg, base := snapshotAIConfigFixture(t)
	for _, over := range []bool{false, true} {
		size := int(localfile.MaxSettingsBytes)
		if over {
			size++
		}
		body := append(bytes.Clone(base), bytes.Repeat([]byte(" "), size-len(base))...)
		if os.WriteFile(path, body, 0600) != nil {
			t.Fatal("fixture write failed")
		}
		beforeInfo, _ := os.Stat(path)
		names := snapshotDirectoryNames(t, path)
		ai, err := ReadAIConfig()
		if over {
			if !errors.Is(err, errSettingsSizeLimit) || !reflect.DeepEqual(ai, modelsZeroAI()) {
				t.Fatal("oversize MCP config used defaults/returned data", err)
			}
		} else if err != nil || ai.OllamaModel != cfg.AIConfig.OllamaModel {
			t.Fatal("exact config snapshot failed", err)
		}
		got, _ := os.ReadFile(path)
		afterInfo, _ := os.Stat(path)
		if !bytes.Equal(got, body) || !os.SameFile(beforeInfo, afterInfo) || !reflect.DeepEqual(names, snapshotDirectoryNames(t, path)) {
			t.Fatal("read-only metadata changed file/artifacts")
		}
	}
	cm := &ConfigManager{path: path, config: cfg}
	cm.load()
	if !errors.Is(cm.StartupError(), errSettingsSizeLimit) || !errors.Is(cm.StartupError(), errStartupConfig) || !reflect.DeepEqual(cm.GetConfig(), AppConfig{}) {
		t.Fatal("startup used defaults or lost limit reason")
	}
	if cm.SetThemeMode("light") == nil {
		t.Fatal("failed startup allowed save")
	}
	got, _ := os.ReadFile(path)
	if int64(len(got)) != localfile.MaxSettingsBytes+1 {
		t.Fatal("oversized startup file was rewritten")
	}
}

// Return the exact zero type without giving this fixture any model/provider.
func modelsZeroAI() (zero models.AIConfig) { return }

func TestMetadataLimitsGetPreflightDoesNotCreateDefaults(t *testing.T) {
	if os.Getenv("NEARMITRA_METADATA_GET_CHILD") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NEARMITRA_METADATA_GET_CHILD=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated config preflight failed: %v\n%s", err, output)
		}
		return
	}
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	t.Setenv("USERPROFILE", root)
	folder := filepath.Join(root, "NearMitra")
	if os.Mkdir(folder, 0700) != nil {
		t.Fatal("cannot prepare fixture")
	}
	path := filepath.Join(folder, "config.json")
	body := append([]byte(`{"device_id":"saved-no-fallback"}`), bytes.Repeat([]byte(" "), int(localfile.MaxSettingsBytes))...)
	if os.WriteFile(path, body, 0600) != nil {
		t.Fatal("fixture write failed")
	}
	cm := Get()
	if !errors.Is(cm.StartupError(), errSettingsSizeLimit) || cm.GetConfig().DeviceID != "" {
		t.Fatal("oversized preflight created a default identity")
	}
	got, _ := os.ReadFile(path)
	entries, _ := os.ReadDir(folder)
	if !bytes.Equal(got, body) || len(entries) != 1 {
		t.Fatal("preflight rewrote file or created artifacts")
	}
	if _, err := os.Stat(filepath.Join(root, "Downloads")); !os.IsNotExist(err) {
		t.Fatal("oversized preflight created default download directory")
	}
}

type metadataObservedReader struct {
	io.Reader
	bytes, reads int
}

func (r *metadataObservedReader) Read(p []byte) (int, error) {
	r.reads++
	n, err := r.Reader.Read(p)
	r.bytes += n
	return n, err
}

func TestMetadataLimitsStreamCountsTailAndPreservesReadErrors(t *testing.T) {
	for _, size := range []int{0, 64, 65, 8192} {
		input := &metadataObservedReader{Reader: strings.NewReader(strings.Repeat(" ", size))}
		body, err := readMetadataPayload(input, 64)
		if size > 64 {
			if !errors.Is(err, errConfigReadLimit) || body != nil || input.bytes != 65 {
				t.Fatal("growing stream bypassed bound or returned its prefix")
			}
		} else if err != nil || len(body) != size {
			t.Fatal("valid exact/zero stream was rejected")
		}
	}
	input := &metadataObservedReader{Reader: strings.NewReader(`{"device_id":"valid-prefix"}` + strings.Repeat(" ", 10000))}
	if _, err := readMetadataPayload(input, 64); !errors.Is(err, errConfigReadLimit) || input.bytes != 65 {
		t.Fatal("valid JSON prefix bypassed oversized tail")
	}
	for _, limit := range []int64{0, -1, 1<<63 - 1} {
		input := &metadataObservedReader{Reader: strings.NewReader("unread")}
		if _, err := readMetadataPayload(input, limit); !errors.Is(err, errConfigReadLimit) || input.reads != 0 {
			t.Fatal("invalid bound read input or overflowed")
		}
	}
	fault := errors.New("synthetic read failure")
	if _, err := readMetadataPayload(metadataFaultReader{fault}, 64); err != fault {
		t.Fatal("read failure was reported as ordinary oversize/success")
	}
}

type metadataFaultReader struct{ err error }

func (r metadataFaultReader) Read([]byte) (int, error) { return 0, r.err }
