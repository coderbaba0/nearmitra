package iot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

type scheduleGuardStore struct {
	read          localfile.ReadResult
	readErr       error
	outcome       localfile.WriteResult
	sequence      []localfile.WriteResult
	reads, writes int
	data          []byte
}

func (s *scheduleGuardStore) Read() (localfile.ReadResult, error) {
	s.reads++
	return s.read, s.readErr
}

func (s *scheduleGuardStore) Write(data []byte) localfile.WriteResult {
	s.writes++
	s.data = append([]byte(nil), data...)
	if s.writes <= len(s.sequence) {
		return s.sequence[s.writes-1]
	}
	return s.outcome
}

func scheduleGuardFixture(t *testing.T) string {
	t.Helper()
	scheduleState.Lock()
	priorItems, priorPath, priorStorage, priorRepository, priorUsed := scheduleState.Items, scheduleState.Path, scheduleState.Storage, scheduleState.Repository, scheduleState.Used
	scheduleState.Items, scheduleState.Path, scheduleState.Storage, scheduleState.Repository, scheduleState.Used = nil, "", StorageObservation{}, nil, false
	scheduleState.Unlock()
	gatewayState.Lock()
	priorGateway := gatewayState.Config
	gatewayState.Config = GatewayConfig{Relays: [4]string{"http://127.0.0.1:1/generated-schedule"}}
	gatewayState.Unlock()
	priorHTTP := hardwareHTTP
	hardwareHTTP = &http.Client{Transport: scheduleGuardTransport{t: t}}
	t.Cleanup(func() {
		hardwareHTTP = priorHTTP
		scheduleState.Lock()
		scheduleState.Items, scheduleState.Path, scheduleState.Storage, scheduleState.Repository, scheduleState.Used = priorItems, priorPath, priorStorage, priorRepository, priorUsed
		scheduleState.Unlock()
		gatewayState.Lock()
		gatewayState.Config = priorGateway
		gatewayState.Unlock()
	})
	return filepath.Join(t.TempDir(), "relay-schedules.json")
}

type scheduleGuardTransport struct {
	t       *testing.T
	powers  *[]bool
	failOff *bool
}

func (s scheduleGuardTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	s.t.Helper()
	if s.powers == nil {
		s.t.Error("storage fixture attempted a device request")
		return nil, errors.New("generated forbidden request")
	}
	var body struct{ Power bool }
	if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&body) != nil {
		s.t.Error("unexpected generated relay request")
	}
	*s.powers = append(*s.powers, body.Power)
	if !body.Power && s.failOff != nil && *s.failOff {
		return nil, errors.New("generated OFF unavailable")
	}
	data, _ := json.Marshal(map[string]bool{"power": body.Power})
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func scheduleGuardJSON(t *testing.T, rows []RelaySchedule) []byte {
	t.Helper()
	b, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		t.Fatal("cannot encode generated schedule rows")
	}
	return b
}

func scheduleGuardBind(t *testing.T, path string, store *scheduleGuardStore) *int {
	t.Helper()
	calls := new(int)
	if ConfigureRelayScheduleStore(path, func(got string) (localfile.Store, error) {
		*calls++
		if got != path {
			t.Error("schedule factory changed selected path")
		}
		return store, nil
	}) != nil {
		t.Fatal("cannot bind generated schedule store")
	}
	return calls
}

func TestScheduleGuardedCompositionAndPathOwnership(t *testing.T) {
	path := scheduleGuardFixture(t)
	store := &scheduleGuardStore{}
	calls := scheduleGuardBind(t, path, store)
	if *calls != 0 || store.reads != 0 || store.writes != 0 {
		t.Fatal("binding performs I/O")
	}
	if ConfigureRelayScheduleStore(path, nil) == nil {
		t.Fatal("duplicate binding accepted")
	}
	if LoadRelaySchedules(path+"-other") == nil || *calls != 0 {
		t.Fatal("mismatched load consumed selected store")
	}
	loadRelaySchedulesForManager(path+"-changed-directory", false)
	if *calls != 1 || store.reads != 1 || scheduleState.Path != path {
		t.Fatal("manager failed to honor bound path snapshot")
	}
	before := RelayScheduleStorageObservation()
	if LoadRelaySchedules(path) == nil || store.reads != 1 || RelayScheduleStorageObservation() != before {
		t.Fatal("duplicate load changed active owner")
	}
	if ConfigureRelayScheduleStore(path, nil) == nil {
		t.Fatal("late binding replaced consumed owner")
	}
}

func TestScheduleGuardedLoadFailuresBlockReadsAndSaves(t *testing.T) {
	for _, name := range []string{"factory", "nil", "read", "partial", "malformed", "wrong type", "oversized"} {
		t.Run(name, func(t *testing.T) {
			store := &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: []byte("[]")}}
			factory := func(string) (localfile.Store, error) { return store, nil }
			switch name {
			case "factory":
				factory = func(string) (localfile.Store, error) { return store, errors.New("generated factory failure") }
			case "nil":
				factory = func(string) (localfile.Store, error) { return nil, nil }
			case "read":
				store.readErr = errors.New("generated read failure")
			case "partial":
				store.read.Exists = false
			case "malformed":
				store.read.Data = []byte("[{")
			case "wrong type":
				store.read.Data = []byte(`[{"duration_seconds":"invalid"}]`)
			case "oversized":
				store.read.Data = bytes.Repeat([]byte(" "), RelayScheduleMaxBytes+1)
			}
			r := &guardedRelayScheduleRepository{path: "generated", factory: factory}
			if rows, found, err := r.Load("generated", nil); err == nil || found || len(rows) != 0 || r.ready() {
				t.Fatal("failed load established usable schedule state")
			}
			reads := store.reads
			if r.Save("generated", nil) == nil || store.writes != 0 {
				t.Fatal("failed load allowed save")
			}
			if _, _, err := r.Load("generated", nil); err == nil || store.reads != reads {
				t.Fatal("failed owner retried discovery")
			}
		})
	}
}

func TestScheduleGuardedCodecPreservesLegacyConventions(t *testing.T) {
	prior := scheduleLoadRows(time.Now().UTC())
	prior[0].Status, prior[1].Status = "completed", "completed"
	for _, body := range []string{"null", "[]", `[{"id":"first","id":"last","future":true}]`, `[{"id":"changed"}]`} {
		t.Run(body, func(t *testing.T) {
			before := append([]RelaySchedule(nil), prior...)
			legacy := append([]RelaySchedule(nil), prior...)
			if json.Unmarshal([]byte(body), &legacy) != nil {
				t.Fatal("invalid fixture")
			}
			store := &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: []byte(body)}}
			r := &guardedRelayScheduleRepository{path: "generated", factory: func(string) (localfile.Store, error) { return store, nil }}
			got, found, err := r.Load("generated", prior)
			if err != nil || !found || !reflect.DeepEqual(got, legacy) || !reflect.DeepEqual(prior, before) {
				t.Fatal("guard changed legacy decoding or mutated prior rows")
			}
		})
	}
}

func TestScheduleGuardedExactCommitOutcomes(t *testing.T) {
	for _, name := range []string{"committed", "warning", "not committed", "recovery", "contradictory", "unknown"} {
		t.Run(name, func(t *testing.T) {
			result := localfile.WriteResult{Outcome: localfile.Committed}
			switch name {
			case "warning":
				result.Warning = errors.New("generated cleanup warning")
			case "not committed":
				result.Outcome = localfile.NotCommitted
				result.Err = errors.New("generated noncommit")
			case "recovery":
				result.Outcome = localfile.RecoveryRequired
			case "contradictory":
				result.Err = errors.New("generated contradiction")
			case "unknown":
				result.Outcome = localfile.Outcome(99)
			}
			store := &scheduleGuardStore{outcome: result}
			r := &guardedRelayScheduleRepository{path: "generated", loaded: true, store: store}
			err := r.Save("generated", nil)
			if (err == nil) != (name == "committed") || (err == errScheduleCommittedWarning) != (name == "warning") {
				t.Fatal("invalid publication interpretation")
			}
			if r.ready() != (name == "committed") {
				t.Fatal("uncertain publication left admission ready")
			}
			if name != "committed" {
				if r.Save("generated", nil) == nil || store.writes != 1 {
					t.Fatal("blocked owner wrote again")
				}
			}
		})
	}
}

func TestScheduleGuardedCandidateFailureDoesNotConsumeRevision(t *testing.T) {
	store := &scheduleGuardStore{outcome: localfile.WriteResult{Outcome: localfile.Committed}}
	r := &guardedRelayScheduleRepository{path: "generated", loaded: true, store: store}
	for _, rows := range [][]RelaySchedule{{{At: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}}, {{Error: strings.Repeat("x", RelayScheduleMaxBytes)}}} {
		if r.Save("generated", rows) == nil || store.writes != 0 || !r.ready() {
			t.Fatal("candidate failure consumed a valid revision")
		}
	}
	if r.Save("generated", nil) != nil || store.writes != 1 {
		t.Fatal("corrected candidate did not save")
	}
}

func TestScheduleGuardedAddWarningAndFailedSave(t *testing.T) {
	for _, warning := range []bool{false, true} {
		t.Run(map[bool]string{false: "failed save", true: "known commit warning"}[warning], func(t *testing.T) {
			path := scheduleGuardFixture(t)
			store := &scheduleGuardStore{outcome: localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("generated failure")}}
			if warning {
				store.outcome = localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("generated cleanup")}
			}
			scheduleGuardBind(t, path, store)
			if LoadRelaySchedules(path) != nil {
				t.Fatal("missing first-use file refused")
			}
			input := RelaySchedule{Channel: 1, At: time.Now().Add(time.Minute), DurationSeconds: 30}
			obs, err := AddRelayScheduleWithStorageObservation(input)
			if (err == nil) != warning || (obs.Outcome == "warning") != warning {
				t.Fatal("Add did not preserve exact commit semantics")
			}
			if len(GetRelaySchedules()) != map[bool]int{false: 0, true: 2}[warning] {
				t.Fatal("Add published unknown state or discarded known commit")
			}
			if _, err = AddRelayScheduleWithStorageObservation(input); err == nil || store.writes != 1 {
				t.Fatal("blocked Add sent duplicate write")
			}
			RunRelaySchedules(input.At)
			if store.writes != 1 {
				t.Fatal("blocked ON attempted another write")
			}
		})
	}
}

func TestScheduleGuardedRunFailureKeepsKnownOffAndRetry(t *testing.T) {
	for _, warning := range []bool{false, true} {
		t.Run(map[bool]string{false: "failed save", true: "known commit warning"}[warning], func(t *testing.T) {
			path := scheduleGuardFixture(t)
			now := time.Now().UTC()
			rows := scheduleLoadRows(now.Add(-time.Hour))
			rows = append(rows, RelaySchedule{ID: "later", Endpoint: rows[0].Endpoint, Channel: 1, At: now.Add(time.Minute), DurationSeconds: 30, Power: true, Status: "pending"}, RelaySchedule{ID: "later_off", Endpoint: rows[0].Endpoint, Channel: 1, At: now.Add(90 * time.Second), Status: "pending"})
			store := &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: scheduleGuardJSON(t, rows)}, outcome: localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("generated failure")}}
			store.sequence = []localfile.WriteResult{{Outcome: localfile.Committed}}
			if warning {
				store.outcome = localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("generated cleanup")}
			}
			scheduleGuardBind(t, path, store)
			if LoadRelaySchedules(path) != nil {
				t.Fatal("valid plan load failed")
			}
			var powers []bool
			failOff := false
			hardwareHTTP = &http.Client{Transport: scheduleGuardTransport{t: t, powers: &powers, failOff: &failOff}}
			RunRelaySchedules(now)
			if !reflect.DeepEqual(powers, []bool{true}) || store.writes != 2 {
				t.Fatal("initial scheduled ON or save did not execute")
			}
			failOff = true
			RunRelaySchedules(now.Add(time.Minute))
			if !reflect.DeepEqual(powers, []bool{true, false}) || GetRelaySchedules()[1].Status != "pending" {
				t.Fatal("blocked storage lost OFF recovery or sent later ON")
			}
			failOff = false
			RunRelaySchedules(now.Add(71 * time.Second))
			if !reflect.DeepEqual(powers, []bool{true, false, false}) || GetRelaySchedules()[1].Status != "completed" || store.writes != 2 {
				t.Fatal("known OFF retry was inhibited or blocked store was rewritten")
			}
		})
	}
}

func TestScheduleGuardedCancelAndManualRelayRemainAvailable(t *testing.T) {
	path := scheduleGuardFixture(t)
	now := time.Now().UTC()
	rows := scheduleLoadRows(now.Add(-time.Hour))
	rows[0].Status = "completed"
	store := &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: scheduleGuardJSON(t, rows)}, outcome: localfile.WriteResult{Outcome: localfile.RecoveryRequired}}
	scheduleGuardBind(t, path, store)
	if LoadRelaySchedules(path) != nil {
		t.Fatal("valid plan refused")
	}
	scheduleState.Lock()
	_ = persistSchedules()
	scheduleState.Unlock()
	var powers []bool
	failOff := true
	hardwareHTTP = &http.Client{Transport: scheduleGuardTransport{t: t, powers: &powers, failOff: &failOff}}
	if CancelRelaySchedule(rows[0].ID) == nil || GetRelaySchedules()[1].Status != "pending" {
		t.Fatal("failed explicit OFF discarded recovery")
	}
	failOff = false
	if CancelRelaySchedule(rows[0].ID) == nil || GetRelaySchedules()[1].Status != "cancelled" {
		t.Fatal("successful OFF did not cancel RAM plan or concealed failed persistence")
	}
	if !reflect.DeepEqual(powers, []bool{false, false}) || store.writes != 1 {
		t.Fatal("cancel sent wrong command or wrote blocked store")
	}
	// Schedule storage policy does not widen to unrelated manual controls.
	if _, err := SetRelay(context.Background(), 1, true); err != nil {
		t.Fatal("manual relay was incorrectly gated by schedule storage")
	}
	if _, err := SetRelay(context.Background(), 1, false); err != nil {
		t.Fatal("manual OFF was inhibited")
	}
}

func TestScheduleGuardedColdCorruptionAndAmbiguousPlansNeverStartOn(t *testing.T) {
	for _, kind := range []string{"malformed", "missing OFF", "duplicate ON", "duplicate OFF", "wrong target", "early OFF", "late OFF"} {
		t.Run(kind, func(t *testing.T) {
			path := scheduleGuardFixture(t)
			now := time.Now().UTC()
			rows := scheduleLoadRows(now.Add(-time.Hour))
			switch kind {
			case "missing OFF":
				rows = rows[:1]
			case "duplicate ON":
				rows = append(rows, rows[0])
			case "duplicate OFF":
				rows = append(rows, rows[1])
			case "wrong target":
				rows[1].Endpoint += "-different"
			case "early OFF":
				rows[1].At = rows[0].At.Add(-time.Second)
			case "late OFF":
				rows[1].At = rows[0].At.Add(365 * 24 * time.Hour)
			}
			data := scheduleGuardJSON(t, rows)
			if kind == "malformed" {
				data = []byte("[{")
			}
			store := &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: data}, outcome: localfile.WriteResult{Outcome: localfile.Committed}}
			scheduleGuardBind(t, path, store)
			err := LoadRelaySchedules(path)
			if err == nil {
				t.Fatal("unexpected generated plan decode outcome")
			}
			var powers []bool
			hardwareHTTP = &http.Client{Transport: scheduleGuardTransport{t: t, powers: &powers}}
			RunRelaySchedules(now)
			for _, power := range powers {
				if power {
					t.Fatal("ambiguous or corrupt plan started ON")
				}
			}
			if len(powers) != 0 || len(GetRelaySchedules()) != 0 || store.writes != 0 {
				t.Fatal("cold corruption invented an OFF target or repaired input")
			}
		})
	}
}

func TestScheduleGuardedPreOnCommitFailureNeverActivates(t *testing.T) {
	for _, kind := range []string{"not committed", "recovery required", "cleanup warning", "contradictory"} {
		t.Run(kind, func(t *testing.T) {
			path := scheduleGuardFixture(t)
			now := time.Now().UTC()
			rows := scheduleLoadRows(now.Add(-time.Hour))
			result := localfile.WriteResult{Outcome: localfile.NotCommitted, Err: errors.New("generated pre-ON failure")}
			switch kind {
			case "recovery required":
				result = localfile.WriteResult{Outcome: localfile.RecoveryRequired}
			case "cleanup warning":
				result = localfile.WriteResult{Outcome: localfile.Committed, Warning: errors.New("generated pre-ON warning")}
			case "contradictory":
				result = localfile.WriteResult{Outcome: localfile.Committed, Err: errors.New("generated contradictory result")}
			}
			store := &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: scheduleGuardJSON(t, rows)}, outcome: result}
			scheduleGuardBind(t, path, store)
			if LoadRelaySchedules(path) != nil {
				t.Fatal("valid plan load failed")
			}
			var powers []bool
			hardwareHTTP = &http.Client{Transport: scheduleGuardTransport{t: t, powers: &powers}}
			RunRelaySchedules(now)
			if len(powers) != 0 || store.writes != 1 || GetRelaySchedules()[0].Status != "pending" || scheduleAdmissionErrorLocked() == nil {
				t.Fatal("pre-ON storage failure/warning activated relay or changed ON state")
			}
			if kind == "cleanup warning" && RelayScheduleStorageObservation().Outcome != "warning" {
				t.Fatal("pre-ON cleanup warning was concealed")
			}
		})
	}
}
