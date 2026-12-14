package iot

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"testing"
)

func gatewayStagingPath(t *testing.T) string {
	t.Helper()
	gatewayState.Lock()
	config, path, revision := gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision
	gatewayState.Unlock()
	t.Cleanup(func() {
		gatewayState.Lock()
		gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision = config, path, revision
		gatewayState.Unlock()
	})
	fixture := filepath.Join(t.TempDir(), "hardware.json")
	if err := LoadGatewayConfig(fixture); err != nil {
		t.Fatal("cannot select generated gateway configuration")
	}
	return fixture
}

func gatewayStagingConfig(id string) GatewayConfig {
	return GatewayConfig{
		Relays:    [4]string{"http://127.0.0.1:1/relay/" + id},
		SensorURL: "http://127.0.0.1:1/sensor/" + id,
		NFCURL:    "http://127.0.0.1:1/nfc/" + id,
		ScaleURL:  "http://127.0.0.1:1/scale/" + id,
	}
}

func gatewayStagingNames(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal("cannot inspect generated gateway directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func assertGatewayStagingBytes(t *testing.T, path string, before []byte) {
	t.Helper()
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Error("gateway save modified or removed an unrelated generated file")
	}
}

func TestGatewayStagingPreservesPreexistingFixedTemp(t *testing.T) {
	for _, hardlink := range []bool{false, true} {
		t.Run(map[bool]string{false: "ordinary scratch file", true: "hardlinked scratch file"}[hardlink], func(t *testing.T) {
			path := gatewayStagingPath(t)
			if err := SaveGatewayConfig(gatewayStagingConfig("before")); err != nil {
				t.Fatal("cannot prepare initial gateway configuration")
			}
			fixedTemp := path + ".tmp"
			alias := filepath.Join(filepath.Dir(path), "unrelated.json")
			sentinel := []byte("generated unrelated bytes; not hardware configuration")
			if hardlink {
				if err := os.WriteFile(alias, sentinel, 0600); err != nil {
					t.Fatal("cannot prepare generated alias file")
				}
				if err := os.Link(alias, fixedTemp); err != nil {
					t.Skip("temporary volume cannot prepare hardlink fixture")
				}
			} else if err := os.WriteFile(fixedTemp, sentinel, 0600); err != nil {
				t.Fatal("cannot prepare generated scratch file")
			}
			beforeInfo, err := os.Stat(fixedTemp)
			if err != nil {
				t.Fatal("cannot inspect generated scratch identity")
			}
			beforeNames, beforeScale := gatewayStagingNames(t, filepath.Dir(path)), GetScaleConfiguration()
			wanted := gatewayStagingConfig("after")
			if err := SaveGatewayConfig(wanted); err != nil {
				t.Fatal("explicit gateway configuration save failed")
			}
			if GetGatewayConfig() != wanted || GetScaleConfiguration().Revision != beforeScale.Revision+1 {
				t.Fatal("successful save lost current configuration or scale revision")
			}
			canonical, _ := json.MarshalIndent(wanted, "", "  ")
			assertGatewayStagingBytes(t, path, canonical)
			assertGatewayStagingBytes(t, fixedTemp, sentinel)
			afterInfo, err := os.Stat(fixedTemp)
			if err != nil || !os.SameFile(beforeInfo, afterInfo) {
				t.Error("save replaced or removed the pre-existing scratch identity")
			}
			if hardlink {
				assertGatewayStagingBytes(t, alias, sentinel)
			}
			if !reflect.DeepEqual(gatewayStagingNames(t, filepath.Dir(path)), beforeNames) {
				t.Error("successful save removed unrelated entries or retained an owned stage")
			}
		})
	}
}

func TestGatewayStagingRenameFailurePreservesStateAndCleansOwnedStage(t *testing.T) {
	for _, scratchExists := range []bool{false, true} {
		t.Run(map[bool]string{false: "no scratch file", true: "pre-existing scratch file"}[scratchExists], func(t *testing.T) {
			path := gatewayStagingPath(t)
			wanted := gatewayStagingConfig("before-failure")
			if err := SaveGatewayConfig(wanted); err != nil {
				t.Fatal("cannot prepare initial gateway configuration")
			}
			canonical, _ := json.MarshalIndent(wanted, "", "  ")
			beforeScale := GetScaleConfiguration()
			blocked := filepath.Join(filepath.Dir(path), "directory-target")
			if err := os.Mkdir(blocked, 0700); err != nil {
				t.Fatal("cannot prepare directory-target fixture")
			}
			marker := filepath.Join(blocked, "keep.txt")
			markerBytes, scratchBytes := []byte("generated directory marker"), []byte("generated independent scratch")
			if err := os.WriteFile(marker, markerBytes, 0600); err != nil {
				t.Fatal("cannot prepare directory marker")
			}
			if scratchExists {
				if err := os.WriteFile(blocked+".tmp", scratchBytes, 0600); err != nil {
					t.Fatal("cannot prepare independent scratch fixture")
				}
			}
			beforeNames := gatewayStagingNames(t, filepath.Dir(path))
			// Existing Load semantics retain RAM on a failed read and select the
			// supplied path. The following save must fail at directory publication.
			if err := LoadGatewayConfig(blocked); err == nil {
				t.Fatal("directory target was accepted as configuration bytes")
			}
			if err := SaveGatewayConfig(gatewayStagingConfig("not-published")); err == nil {
				t.Fatal("directory publication unexpectedly succeeded")
			}
			if GetGatewayConfig() != wanted || GetScaleConfiguration() != beforeScale {
				t.Error("failed save published RAM configuration or advanced scale identity")
			}
			assertGatewayStagingBytes(t, path, canonical)
			assertGatewayStagingBytes(t, marker, markerBytes)
			if scratchExists {
				assertGatewayStagingBytes(t, blocked+".tmp", scratchBytes)
			}
			if !reflect.DeepEqual(gatewayStagingNames(t, filepath.Dir(path)), beforeNames) {
				t.Error("failed save retained an owned stage or removed an unrelated entry")
			}
		})
	}
}

func TestGatewayStagingConcurrentSavesRemainWhole(t *testing.T) {
	path := gatewayStagingPath(t)
	if err := SaveGatewayConfig(gatewayStagingConfig("initial")); err != nil {
		t.Fatal("cannot prepare initial gateway configuration")
	}
	sentinel := []byte("generated scratch sentinel")
	if err := os.WriteFile(path+".tmp", sentinel, 0600); err != nil {
		t.Fatal("cannot prepare unrelated scratch fixture")
	}
	beforeNames, beforeScale := gatewayStagingNames(t, filepath.Dir(path)), GetScaleConfiguration()
	const writers = 12
	start := make(chan struct{})
	results := make(chan error, writers)
	var finished sync.WaitGroup
	wanted := make(map[GatewayConfig]bool, writers)
	for i := 0; i < writers; i++ {
		cfg := gatewayStagingConfig(strconv.Itoa(i))
		wanted[cfg] = true
		finished.Add(1)
		go func() {
			defer finished.Done()
			<-start
			results <- SaveGatewayConfig(cfg)
		}()
	}
	close(start)
	finished.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Fatal("serialized generated save failed")
		}
	}
	current := GetGatewayConfig()
	if !wanted[current] || GetScaleConfiguration().Revision != beforeScale.Revision+writers {
		t.Fatal("serialized saves lost whole configuration or scale revisions")
	}
	canonical, _ := json.MarshalIndent(current, "", "  ")
	assertGatewayStagingBytes(t, path, canonical)
	assertGatewayStagingBytes(t, path+".tmp", sentinel)
	if !reflect.DeepEqual(gatewayStagingNames(t, filepath.Dir(path)), beforeNames) {
		t.Error("serialized saves retained stages or changed unrelated entries")
	}
}

func TestGatewayStagingInvalidConfigurationPerformsNoPublication(t *testing.T) {
	path := gatewayStagingPath(t)
	wanted := gatewayStagingConfig("valid")
	if err := SaveGatewayConfig(wanted); err != nil {
		t.Fatal("cannot prepare initial gateway configuration")
	}
	canonical, _ := json.MarshalIndent(wanted, "", "  ")
	beforeNames, beforeScale := gatewayStagingNames(t, filepath.Dir(path)), GetScaleConfiguration()
	invalid := gatewayStagingConfig("invalid")
	invalid.ScaleURL = "file:///generated-not-a-device"
	if err := SaveGatewayConfig(invalid); err == nil {
		t.Fatal("invalid device URL was accepted")
	}
	if GetGatewayConfig() != wanted || GetScaleConfiguration() != beforeScale {
		t.Error("validation failure changed configuration or scale revision")
	}
	assertGatewayStagingBytes(t, path, canonical)
	if !reflect.DeepEqual(gatewayStagingNames(t, filepath.Dir(path)), beforeNames) {
		t.Error("validation failure created a publication artifact")
	}
}
