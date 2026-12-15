package iot

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func scheduleLoadRows(now time.Time) []RelaySchedule {
	return []RelaySchedule{
		{ID: "saved_on", Endpoint: "http://127.0.0.1:1/saved-relay", Channel: 1, At: now.Add(time.Hour), DurationSeconds: 30, Power: true, Status: "pending", Error: "previous reported error"},
		{ID: "saved_on_off", Endpoint: "http://127.0.0.1:1/saved-relay", Channel: 1, At: now.Add(time.Hour + 30*time.Second), Power: false, Status: "pending"},
	}
}

func setScheduleLoadRows(rows []RelaySchedule) {
	scheduleState.Lock()
	defer scheduleState.Unlock()
	scheduleState.Items = append([]RelaySchedule(nil), rows...)
}

func TestScheduleLoadTypeErrorDoesNotPublishOrRunPartialRows(t *testing.T) {
	for _, warm := range []bool{false, true} {
		t.Run(map[bool]string{false: "cold owner", true: "previous saved rows"}[warm], func(t *testing.T) {
			path := scheduleStagingPath(t) // Temp-only state and a transport forbidding any device request.
			now := time.Now().UTC()
			if warm {
				setScheduleLoadRows(scheduleLoadRows(now))
			}
			before := GetRelaySchedules()
			body, err := json.Marshal([]map[string]any{
				{"id": "invalid-input-prefix", "endpoint": "http://127.0.0.1:1/not-approved-prefix", "channel": 1, "at": now.Add(-time.Second), "duration_seconds": 60, "power": true, "status": "pending"},
				{"id": "invalid-input-prefix_off", "endpoint": "http://127.0.0.1:1/not-approved-prefix", "channel": 1, "at": now.Add(time.Hour), "duration_seconds": "not-an-integer", "power": false, "status": "pending"},
			})
			if err != nil || os.WriteFile(path, body, 0600) != nil {
				t.Fatal("cannot prepare generated type-error schedule fixture")
			}
			if err := LoadRelaySchedules(path); err == nil {
				t.Fatal("type-error input was accepted")
			}
			if !reflect.DeepEqual(GetRelaySchedules(), before) {
				t.Error("failed load published a partial timer array or changed previous rows")
			}
			// Match the existing tick caller without starting Manager, diagnostics
			// or any goroutine. Existing warm rows are future operations, so the
			// only possible due operation is the refused input prefix.
			RunRelaySchedules(now)
			if !reflect.DeepEqual(GetRelaySchedules(), before) {
				t.Error("scheduler ran or retained rows from a failed load")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, body) {
				t.Error("failed schedule load/tick rewrote the generated invalid input")
			}
		})
	}
}

func TestScheduleLoadJSONCompatibilityAndFailurePreservation(t *testing.T) {
	for _, scenario := range []string{"missing", "read failure", "malformed", "wrong root type", "null", "empty array", "valid pair", "omitted fields", "duplicate field", "unknown field"} {
		t.Run(scenario, func(t *testing.T) {
			path := scheduleStagingPath(t)
			rows := scheduleLoadRows(time.Now().UTC())
			setScheduleLoadRows(rows)
			want := append([]RelaySchedule(nil), rows...)
			wantError, wantNil, absent := false, false, false
			var body []byte
			switch scenario {
			case "missing":
				path = filepath.Join(filepath.Dir(path), "missing.json")
				absent = true
			case "read failure":
				path += "-directory"
				if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal("cannot prepare directory read failure")
				}
				wantError = true
			case "malformed":
				body, wantError = []byte(`[{`), true
			case "wrong root type":
				body, wantError = []byte(`{"id":"not-an-array"}`), true
			case "null":
				body, want, wantNil = []byte("null"), nil, true
			case "empty array":
				body, want = []byte("[]"), []RelaySchedule{}
			case "valid pair":
				var err error
				body, err = json.Marshal(rows)
				if err != nil {
					t.Fatal("cannot encode valid generated timers")
				}
			case "omitted fields":
				body = []byte(`[{"id":"updated-id"}]`)
				want = want[:1]
				want[0].ID = "updated-id"
			case "duplicate field":
				body = []byte(`[{"id":"first-id","id":"last-id"}]`)
				want = want[:1]
				want[0].ID = "last-id"
			case "unknown field":
				body = []byte(`[{"id":"updated-id","future":"ignored"}]`)
				want = want[:1]
				want[0].ID = "updated-id"
			}
			if !absent && scenario != "read failure" {
				if err := os.WriteFile(path, body, 0600); err != nil {
					t.Fatal("cannot prepare generated schedule input")
				}
			}
			err := LoadRelaySchedules(path)
			if (err != nil) != wantError {
				t.Fatal("load changed missing/read/JSON error semantics")
			}
			scheduleState.Lock()
			gotPath, gotNil := scheduleState.Path, scheduleState.Items == nil
			scheduleState.Unlock()
			if gotPath != path || gotNil != wantNil {
				t.Error("load changed selected path or null/empty representation")
			}
			got := GetRelaySchedules()
			if want == nil {
				want = []RelaySchedule{}
			}
			if !reflect.DeepEqual(got, want) {
				t.Error("load changed compatible fields, ordering, duplicate handling or previous cache")
			}
			if absent {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Error("missing load created a file")
				}
			} else if scenario != "read failure" {
				after, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(after, body) {
					t.Error("load rewrote generated input")
				}
			}
		})
	}
}

func TestScheduleLoadWarmBackingCapacityCompatibility(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		t.Run(map[bool]string{false: "compatible omitted fields", true: "type error preserves full backing"}[invalid], func(t *testing.T) {
			path := scheduleStagingPath(t)
			rows := scheduleLoadRows(time.Now().UTC())
			backing := append(append([]RelaySchedule(nil), rows...), rows...)
			backing[1].ID, backing[2].ID, backing[3].ID = "hidden-one", "hidden-two", "hidden-three"
			original := append([]RelaySchedule(nil), backing...)
			scheduleState.Lock()
			scheduleState.Items = backing[:1]
			scheduleState.Unlock()
			body := []byte(`[{"id":"visible-update"},{"id":"tail-update"}]`)
			if invalid {
				body = []byte(`[{"id":"visible-update"},{"channel":"not-an-integer"}]`)
			}
			// The existing decoder can reuse hidden elements when extending a
			// warm slice. Preserve that valid-input behavior without aliasing
			// either visible rows or the hidden tail during a failed decode.
			legacyBacking := append([]RelaySchedule(nil), original...)
			legacy := legacyBacking[:1]
			legacyErr := json.Unmarshal(body, &legacy)
			if os.WriteFile(path, body, 0600) != nil {
				t.Fatal("cannot prepare generated capacity fixture")
			}
			err := LoadRelaySchedules(path)
			if (err != nil) != (legacyErr != nil) {
				t.Fatal("staged decode changed error semantics")
			}
			scheduleState.Lock()
			gotLength := len(scheduleState.Items)
			gotBacking := append([]RelaySchedule(nil), scheduleState.Items[:cap(scheduleState.Items)]...)
			scheduleState.Unlock()
			wantLength, wantBacking := len(legacy), legacy[:cap(legacy)]
			if invalid {
				wantLength, wantBacking = 1, original
			}
			if gotLength != wantLength || !reflect.DeepEqual(gotBacking, wantBacking) {
				t.Error("load changed valid warm inheritance or published failed-decode backing mutations")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(after, body) {
				t.Error("load changed generated capacity input")
			}
		})
	}
}
