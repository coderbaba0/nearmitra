package iot

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type scheduleRepositoryFixture struct {
	load func(string, []RelaySchedule) ([]RelaySchedule, bool, error)
	save func(string, []RelaySchedule) error
}

func (r scheduleRepositoryFixture) Load(path string, prior []RelaySchedule) ([]RelaySchedule, bool, error) {
	return r.load(path, prior)
}

func (r scheduleRepositoryFixture) Save(path string, rows []RelaySchedule) error {
	return r.save(path, rows)
}

func TestScheduleRepositoryLoadPublishesOnlyFoundSuccessfulRows(t *testing.T) {
	for _, scenario := range []string{"missing", "partial result with error", "replacement", "null", "empty"} {
		t.Run(scenario, func(t *testing.T) {
			path := scheduleStagingPath(t)
			prior := make([]RelaySchedule, 3)
			copy(prior, scheduleLoadRows(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)))
			prior[2] = RelaySchedule{ID: "hidden-row"}
			original := append([]RelaySchedule(nil), prior...)
			scheduleState.Lock()
			scheduleState.Items = prior[:1]
			scheduleState.Unlock()
			selected := path + "-selected"
			failure := errors.New("generated schedule repository read failure")
			returned := []RelaySchedule{{ID: "replacement-row", Channel: 3}}
			found, wantErr := true, error(nil)
			want := returned
			switch scenario {
			case "missing":
				found, want = false, prior[:1]
			case "partial result with error":
				wantErr, want = failure, prior[:1]
			case "null":
				returned, want = nil, nil
			case "empty":
				returned, want = []RelaySchedule{}, []RelaySchedule{}
			}
			calls := 0
			repository := scheduleRepositoryFixture{load: func(gotPath string, borrowed []RelaySchedule) ([]RelaySchedule, bool, error) {
				calls++
				// The owner holds its mutex while invoking this synchronous port.
				if gotPath != selected || scheduleState.Path != selected || len(borrowed) != 1 || cap(borrowed) != cap(prior) || &borrowed[0] != &prior[0] || !reflect.DeepEqual(borrowed[:cap(borrowed)], original) {
					t.Error("load changed path selection or borrowed warm backing data")
				}
				if !reflect.DeepEqual(scheduleState.Items, prior[:1]) {
					t.Error("load published candidate rows before the repository returned")
				}
				return returned, found, wantErr
			}}
			if err := loadRelaySchedulesWithRepository(selected, repository); err != wantErr || calls != 1 {
				t.Fatal("load changed exact repository error or repeated the read")
			}
			scheduleState.Lock()
			got, gotPath := scheduleState.Items, scheduleState.Path
			scheduleState.Unlock()
			if gotPath != selected || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(prior, original) {
				t.Fatal("load changed typed publication, null/empty distinction or prior backing")
			}
			if _, err := os.Stat(selected); !os.IsNotExist(err) {
				t.Fatal("injected repository load touched the filesystem")
			}
		})
	}
}

func TestScheduleRepositorySavePreservesOwnerAndExactErrors(t *testing.T) {
	for _, scenario := range []string{"empty path", "write failure", "success"} {
		t.Run(scenario, func(t *testing.T) {
			path := scheduleStagingPath(t)
			rows := scheduleLoadRows(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))
			before := append([]RelaySchedule(nil), rows...)
			failure := errors.New("generated schedule repository save failure")
			wantErr := error(nil)
			if scenario == "write failure" {
				wantErr = failure
			}
			calls := 0
			repository := scheduleRepositoryFixture{save: func(gotPath string, borrowed []RelaySchedule) error {
				calls++
				if gotPath != path || &borrowed[0] != &rows[0] || !reflect.DeepEqual(borrowed, before) || !reflect.DeepEqual(scheduleState.Items, before) {
					t.Error("save changed the selected path, typed rows or current owner")
				}
				return wantErr
			}}
			scheduleState.Lock()
			scheduleState.Items = rows
			if scenario == "empty path" {
				scheduleState.Path = ""
			}
			err := persistSchedulesWithRepository(repository)
			got := append([]RelaySchedule(nil), scheduleState.Items...)
			scheduleState.Unlock()
			if scenario == "empty path" {
				if err == nil || err.Error() != "schedule storage unavailable" || calls != 0 {
					t.Fatal("empty-path save reached the repository or changed its error")
				}
			} else if err != wantErr || calls != 1 {
				t.Fatal("save wrapped the repository error or repeated the write")
			}
			if !reflect.DeepEqual(got, before) {
				t.Fatal("repository save changed the owner cache")
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("injected repository save touched the filesystem")
			}
		})
	}
}

func TestScheduleRepositoryFileLoadDoesNotMutateBorrowedBacking(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		t.Run(map[bool]string{false: "successful detached result", true: "type error discards prefix"}[invalid], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "relay-schedules.json")
			prior := make([]RelaySchedule, 3)
			copy(prior, scheduleLoadRows(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)))
			prior[2] = RelaySchedule{ID: "hidden-tail"}
			before := append([]RelaySchedule(nil), prior...)
			body := []byte(`[{"id":"updated-first"},{"id":"updated-second"}]`)
			if invalid {
				body = []byte(`[{"id":"updated-first"},{"channel":"wrong-type"}]`)
			}
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal("cannot prepare generated repository JSON")
			}
			legacyBacking := make([]RelaySchedule, len(before))
			copy(legacyBacking, before)
			legacy := legacyBacking[:1]
			legacyErr := json.Unmarshal(body, &legacy)
			loaded, found, err := (fileRelayScheduleRepository{}).Load(path, prior[:1])
			if invalid {
				var typeError *json.UnmarshalTypeError
				if !errors.As(err, &typeError) || found || loaded != nil {
					t.Fatal("file repository returned a usable partial decode")
				}
			} else {
				if err != nil || legacyErr != nil || !found || !reflect.DeepEqual(loaded[:cap(loaded)], legacy[:cap(legacy)]) || len(loaded) != len(legacy) {
					t.Fatal("file repository changed successful warm decoding")
				}
				loaded[0].ID = "caller-owned-result"
			}
			if !reflect.DeepEqual(prior, before) {
				t.Fatal("file repository mutated or aliased borrowed prior rows")
			}
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, body) {
				t.Fatal("file repository load rewrote its input")
			}
		})
	}
}

func TestScheduleRepositoryFileRoundTripKeepsNullAndEmptyJSON(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(map[bool]string{false: "null", true: "empty array"}[empty], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "new-parent", "relay-schedules.json")
			var rows []RelaySchedule
			if empty {
				rows = []RelaySchedule{}
			}
			repository := fileRelayScheduleRepository{}
			if err := repository.Save(path, rows); err != nil {
				t.Fatal("cannot save generated nil/empty schedules")
			}
			want, _ := json.MarshalIndent(rows, "", "  ")
			got, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("file repository changed existing JSON bytes")
			}
			loaded, found, err := repository.Load(path, nil)
			if err != nil || !found || !reflect.DeepEqual(loaded, rows) {
				t.Fatal("file repository changed null/empty round-trip")
			}
			entries, err := os.ReadDir(filepath.Dir(path))
			if err != nil || len(entries) != 1 || entries[0].Name() != "relay-schedules.json" {
				t.Fatal("successful save left a stage or unrelated file")
			}
		})
	}
}

func TestScheduleRepositoryEncodingFailureDoesNotCreateParent(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "must-remain-absent", "relay-schedules.json")
	rows := []RelaySchedule{{ID: "generated-invalid-time", At: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}}
	_, expected := json.MarshalIndent(rows, "", "  ")
	err := (fileRelayScheduleRepository{}).Save(path, rows)
	if expected == nil || err == nil || err.Error() != expected.Error() {
		t.Fatal("schedule file adapter changed encoding failure")
	}
	entries, readErr := os.ReadDir(root)
	if readErr != nil || len(entries) != 0 {
		t.Fatal("encoding failure created a parent or publication artifact")
	}
}
