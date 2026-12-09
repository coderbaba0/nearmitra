package iot

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

type scheduleStagingNoNetwork struct{ calls *atomic.Int32 }

func (s scheduleStagingNoNetwork) RoundTrip(*http.Request) (*http.Response, error) {
	s.calls.Add(1)
	return nil, errors.New("generated schedule test forbids device requests")
}

func scheduleStagingPath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "relay-schedules.json")
	gatewayState.Lock()
	oldConfig, oldPath, oldRevision := gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision
	gatewayState.Config = GatewayConfig{Relays: [4]string{"http://127.0.0.1:1/generated-relay"}}
	gatewayState.Path, gatewayState.ScaleRevision = "", 0
	gatewayState.Unlock()
	scheduleState.Lock()
	oldItems, oldSchedulePath := scheduleState.Items, scheduleState.Path
	scheduleState.Items, scheduleState.Path = nil, path
	scheduleState.Unlock()
	oldHTTP := hardwareHTTP
	var requests atomic.Int32
	hardwareHTTP = &http.Client{Transport: scheduleStagingNoNetwork{calls: &requests}}
	t.Cleanup(func() {
		hardwareHTTP = oldHTTP
		scheduleState.Lock()
		scheduleState.Items, scheduleState.Path = oldItems, oldSchedulePath
		scheduleState.Unlock()
		gatewayState.Lock()
		gatewayState.Config, gatewayState.Path, gatewayState.ScaleRevision = oldConfig, oldPath, oldRevision
		gatewayState.Unlock()
		if requests.Load() != 0 {
			t.Error("saving a future timer made a device request")
		}
	})
	return path
}

func scheduleStagingNames(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal("cannot inspect generated schedule directory")
	}
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}
	return names
}

func assertScheduleStagingBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Error("schedule save modified or removed an unrelated generated file")
	}
}

func scheduleStagingFuture() RelaySchedule {
	return RelaySchedule{Channel: 1, At: time.Now().Add(2 * time.Hour).UTC(), DurationSeconds: 30}
}

func TestScheduleStagingPreservesPreexistingFixedTemp(t *testing.T) {
	for _, hardlink := range []bool{false, true} {
		t.Run(map[bool]string{false: "ordinary scratch file", true: "hardlinked scratch file"}[hardlink], func(t *testing.T) {
			path := scheduleStagingPath(t)
			fixedTemp := path + ".tmp"
			alias := filepath.Join(filepath.Dir(path), "independent.json")
			sentinel := []byte("generated independent bytes; not relay schedules")
			if hardlink {
				if err := os.WriteFile(alias, sentinel, 0600); err != nil {
					t.Fatal("cannot prepare generated alias")
				}
				if err := os.Link(alias, fixedTemp); err != nil {
					t.Skip("temporary volume cannot prepare hardlink fixture")
				}
			} else if err := os.WriteFile(fixedTemp, sentinel, 0600); err != nil {
				t.Fatal("cannot prepare generated scratch fixture")
			}
			beforeInfo, err := os.Stat(fixedTemp)
			if err != nil {
				t.Fatal("cannot inspect generated scratch identity")
			}
			timer := scheduleStagingFuture()
			if err := AddRelaySchedule(timer); err != nil {
				t.Fatal("explicit future schedule save failed")
			}
			rows := GetRelaySchedules()
			if len(rows) != 2 || !rows[0].Power || rows[1].Power || rows[0].ID == "" || rows[1].ID != rows[0].ID+"_off" || rows[0].Status != "pending" || rows[1].Status != "pending" || !rows[0].At.Equal(timer.At) || !rows[1].At.Equal(timer.At.Add(30*time.Second)) || rows[0].Endpoint != "http://127.0.0.1:1/generated-relay" || rows[1].Endpoint != rows[0].Endpoint {
				t.Fatal("persisted future ON/OFF recovery pair changed")
			}
			want, err := json.MarshalIndent(rows, "", "  ")
			if err != nil {
				t.Fatal("cannot encode generated expected schedules")
			}
			assertScheduleStagingBytes(t, path, want)
			assertScheduleStagingBytes(t, fixedTemp, sentinel)
			afterInfo, err := os.Stat(fixedTemp)
			if err != nil || !os.SameFile(beforeInfo, afterInfo) {
				t.Error("save replaced or removed preexisting scratch identity")
			}
			if hardlink {
				assertScheduleStagingBytes(t, alias, sentinel)
			}
			wantNames := []string{"relay-schedules.json", "relay-schedules.json.tmp"}
			if hardlink {
				wantNames = append([]string{"independent.json"}, wantNames...)
			}
			if !reflect.DeepEqual(scheduleStagingNames(t, filepath.Dir(path)), wantNames) {
				t.Error("successful save retained an owned stage or removed unrelated entries")
			}
			if err := LoadRelaySchedules(path); err != nil || !reflect.DeepEqual(GetRelaySchedules(), rows) {
				t.Fatal("saved schedule pair did not round-trip through the existing loader")
			}
		})
	}
}

func TestScheduleStagingRenameFailurePreservesItemsAndCleansOwnedStage(t *testing.T) {
	for _, scratchExists := range []bool{false, true} {
		t.Run(map[bool]string{false: "no scratch file", true: "preexisting scratch file"}[scratchExists], func(t *testing.T) {
			path := scheduleStagingPath(t)
			first := scheduleStagingFuture()
			if err := AddRelaySchedule(first); err != nil {
				t.Fatal("cannot prepare saved future schedule")
			}
			beforeItems := GetRelaySchedules()
			beforeBytes, err := os.ReadFile(path)
			if err != nil {
				t.Fatal("cannot read generated schedules")
			}
			blocked := filepath.Join(filepath.Dir(path), "directory-target")
			if err := os.Mkdir(blocked, 0700); err != nil {
				t.Fatal("cannot prepare directory-target fixture")
			}
			marker, markerBytes := filepath.Join(blocked, "keep.txt"), []byte("generated directory sentinel")
			if err := os.WriteFile(marker, markerBytes, 0600); err != nil {
				t.Fatal("cannot prepare directory sentinel")
			}
			scratchBytes := []byte("generated independent scratch")
			if scratchExists {
				if err := os.WriteFile(blocked+".tmp", scratchBytes, 0600); err != nil {
					t.Fatal("cannot prepare scratch sentinel")
				}
			}
			beforeNames := scheduleStagingNames(t, filepath.Dir(path))
			scheduleState.Lock()
			scheduleState.Path = blocked
			scheduleState.Unlock()
			second := first
			second.At = second.At.Add(time.Hour)
			if err := AddRelaySchedule(second); err == nil {
				t.Fatal("directory publication unexpectedly succeeded")
			}
			if !reflect.DeepEqual(GetRelaySchedules(), beforeItems) {
				t.Error("failed schedule publication changed previous ON/OFF items")
			}
			assertScheduleStagingBytes(t, path, beforeBytes)
			assertScheduleStagingBytes(t, marker, markerBytes)
			if scratchExists {
				assertScheduleStagingBytes(t, blocked+".tmp", scratchBytes)
			}
			if !reflect.DeepEqual(scheduleStagingNames(t, filepath.Dir(path)), beforeNames) {
				t.Error("failed save retained a stage or changed unrelated directory entries")
			}
		})
	}
}
