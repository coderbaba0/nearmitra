package iot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/core/storage/localfile"
)

type workerRelayTransport func(*http.Request) (*http.Response, error)

func (f workerRelayTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func workerRelayResponse(power bool) *http.Response {
	body, _ := json.Marshal(map[string]bool{"power": power})
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(body)))}
}
func workerScheduleRows(now time.Time) []RelaySchedule {
	return []RelaySchedule{
		{ID: "first", Channel: 1, Endpoint: "http://127.0.0.1:1/fixture", At: now, DurationSeconds: 60, Power: true, Status: "pending"},
		{ID: "first_off", Channel: 1, Endpoint: "http://127.0.0.1:1/fixture", At: now.Add(time.Minute), Power: false, Status: "pending"},
		{ID: "second", Channel: 1, Endpoint: "http://127.0.0.1:1/fixture", At: now, DurationSeconds: 60, Power: true, Status: "pending"},
		{ID: "second_off", Channel: 1, Endpoint: "http://127.0.0.1:1/fixture", At: now.Add(time.Minute), Power: false, Status: "pending"},
	}
}
func workerScheduleFixture(t *testing.T, now time.Time, owners ...func() *Manager) *[][]RelaySchedule {
	t.Helper()
	// Restore borrowed globals only after every fixture owner really returned.
	// On a drain regression retain the rejecting fake instead of real HTTP.
	priorHTTP := hardwareHTTP
	scheduleState.Lock()
	priorItems, priorPath, priorStorage, priorRepository, priorUsed := scheduleState.Items, scheduleState.Path, scheduleState.Storage, scheduleState.Repository, scheduleState.Used
	scheduleState.Items, scheduleState.Path, scheduleState.Storage, scheduleState.Repository, scheduleState.Used = nil, "", StorageObservation{}, nil, false
	scheduleState.Unlock()
	hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(*http.Request) (*http.Response, error) { return nil, errors.New("fixture read was not configured") })}
	t.Cleanup(func() {
		for _, get := range owners {
			if m := get(); m != nil && m.worker != nil {
				m.worker.cancel()
				select {
				case <-m.worker.done:
				case <-time.After(time.Second):
					t.Error("fixture worker remains pending; real HTTP and saved state not restored")
					return
				}
			}
		}
		hardwareHTTP = priorHTTP
		scheduleState.Lock()
		defer scheduleState.Unlock()
		scheduleState.Items, scheduleState.Path, scheduleState.Storage, scheduleState.Repository, scheduleState.Used = priorItems, priorPath, priorStorage, priorRepository, priorUsed
	})
	path := filepath.Join(t.TempDir(), "relay-schedules.json")
	saved := new([][]RelaySchedule)
	scheduleState.Lock()
	scheduleState.Path = path
	scheduleState.Items = workerScheduleRows(now)
	scheduleState.Repository = scheduleRepositoryFixture{save: func(_ string, rows []RelaySchedule) error {
		*saved = append(*saved, append([]RelaySchedule(nil), rows...))
		return nil
	}}
	scheduleState.Unlock()
	return saved
}

func TestIOTScheduleCancellationKeepsAdmittedResultAndOFFRecovery(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	saved := workerScheduleFixture(t, now)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var requests []bool
	hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(r *http.Request) (*http.Response, error) {
		var data struct{ Power bool }
		json.NewDecoder(r.Body).Decode(&data)
		requests = append(requests, data.Power)
		if data.Power {
			cancel()
			if r.Context().Err() != nil {
				t.Error("admitted relay was cancelled instead of retaining outcome")
			}
		}
		return workerRelayResponse(data.Power), nil
	})}
	runRelaySchedulesContext(ctx, now)
	rows := GetRelaySchedules()
	if !reflect.DeepEqual(requests, []bool{true}) || len(*saved) != 1 || rows[0].Status != "completed" || rows[1].Status != "pending" || rows[2].Status != "pending" {
		t.Fatal("current result/later admission/recovery changed", requests, rows)
	}
	// Recreate the saved plan without replaying any ON. A later owner admits
	// only its due OFF; the unrelated future ON is deliberately not due.
	scheduleState.Lock()
	scheduleState.Items = append([]RelaySchedule(nil), (*saved)[0]...)
	scheduleState.Items[2].At = now.Add(time.Hour)
	scheduleState.Items[3].At = now.Add(time.Hour + time.Minute)
	scheduleState.Unlock()
	RunRelaySchedules(now.Add(2 * time.Minute))
	rows = GetRelaySchedules()
	if !reflect.DeepEqual(requests, []bool{true, false}) || rows[1].Status != "completed" || rows[0].Status != "completed" {
		t.Fatal("OFF recovery lost or ON repeated", requests, rows)
	}
}

func TestIOTScheduleCancelledAtStateOrRelayLockAdmitsNoCommand(t *testing.T) {
	for _, which := range []string{"state", "relay"} {
		t.Run(which, func(t *testing.T) {
			now := time.Now()
			saved := workerScheduleFixture(t, now)
			var calls atomic.Int32
			hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(*http.Request) (*http.Response, error) { calls.Add(1); return workerRelayResponse(true), nil })}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan struct{})
			if which == "state" {
				scheduleState.Lock()
			} else {
				relayOperations.Lock()
			}
			var unlockOnce sync.Once
			unlock := func() {
				unlockOnce.Do(func() {
					if which == "state" {
						scheduleState.Unlock()
					} else {
						relayOperations.Unlock()
					}
				})
			}
			go func() { defer close(done); runRelaySchedulesContext(ctx, now) }()
			defer func() { cancel(); unlock(); workerWait(t, done) }()
			if which == "relay" {
				deadline := time.Now().Add(time.Second)
				for {
					if !scheduleState.TryLock() {
						break
					}
					scheduleState.Unlock()
					if time.Now().After(deadline) {
						t.Fatal("worker never acquired schedule ownership")
					}
					time.Sleep(time.Millisecond)
				}
			}
			cancel()
			unlock()
			workerWait(t, done)
			if calls.Load() != 0 || len(*saved) != 0 || !reflect.DeepEqual(GetRelaySchedules(), workerScheduleRows(now)) {
				t.Fatal("cancelled lock waiter changed plan or sent command")
			}
		})
	}
}

type workerCancelStore struct {
	*scheduleGuardStore
	cancel context.CancelFunc
}

func (s *workerCancelStore) Write(data []byte) localfile.WriteResult {
	result := s.scheduleGuardStore.Write(data)
	s.cancel()
	return result
}

func TestIOTScheduleCancellationDuringPreONCommitSendsNothing(t *testing.T) {
	now := time.Now()
	path := scheduleGuardFixture(t)
	rows := workerScheduleRows(now)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &workerCancelStore{scheduleGuardStore: &scheduleGuardStore{read: localfile.ReadResult{Exists: true, Data: scheduleGuardJSON(t, rows)}, outcome: localfile.WriteResult{Outcome: localfile.Committed}}, cancel: cancel}
	if err := ConfigureRelayScheduleStore(path, func(string) (localfile.Store, error) { return store, nil }); err != nil {
		t.Fatal(err)
	}
	if err := LoadRelaySchedules(path); err != nil {
		t.Fatal(err)
	}
	rows = GetRelaySchedules() // Compare against JSON-normalized observation.
	runRelaySchedulesContext(ctx, now)
	if store.writes != 1 || !reflect.DeepEqual(GetRelaySchedules(), rows) {
		t.Fatal("pre-ON cancellation changed plan", store.writes, GetRelaySchedules())
	}
}

func TestIOTScheduleWorkerRetainsHTTPAndPostActionSave(t *testing.T) {
	now := time.Now()
	var m *Manager
	workerScheduleFixture(t, now, func() *Manager { return m })
	ticks := make(chan time.Time, 1)
	ready, httpEntered, httpRelease, saveEntered, saveRelease := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	var releaseHTTP, releaseSave sync.Once
	unblock := func() { releaseHTTP.Do(func() { close(httpRelease) }); releaseSave.Do(func() { close(saveRelease) }) }
	hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(*http.Request) (*http.Response, error) {
		close(httpEntered)
		<-httpRelease
		return workerRelayResponse(true), nil
	})}
	scheduleState.Lock()
	scheduleState.Repository = scheduleRepositoryFixture{save: func(string, []RelaySchedule) error { close(saveEntered); <-saveRelease; return nil }}
	scheduleState.Unlock()
	p := managerFixturePorts()
	p.runSchedules = runRelaySchedulesContext
	p.ticks = func(time.Duration) (<-chan time.Time, func()) { close(ready); return ticks, func() {} }
	var err error
	m, err = newManagerContext(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { unblock(); workerStop(t, m) }()
	workerWait(t, ready)
	ticks <- now
	workerWait(t, httpEntered)
	workerPending(t, m)
	releaseHTTP.Do(func() { close(httpRelease) })
	workerWait(t, saveEntered)
	workerPending(t, m)
	releaseSave.Do(func() { close(saveRelease) })
	workerStop(t, m)
	rows := GetRelaySchedules()
	if rows[0].Status != "completed" || rows[2].Status != "pending" || rows[1].Status != "pending" {
		t.Fatal("late admitted result or OFF not retained", rows)
	}
}

func TestIOTScheduleProviderPanicUnlocksAndDoesNotRetryON(t *testing.T) {
	now := time.Now()
	var m *Manager
	saved := workerScheduleFixture(t, now, func() *Manager { return m })
	ticks := make(chan time.Time, 1)
	var calls atomic.Int32
	hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(*http.Request) (*http.Response, error) { calls.Add(1); panic("PRIVATE relay panic") })}
	p := managerFixturePorts()
	p.runSchedules = runRelaySchedulesContext
	p.ticks = func(time.Duration) (<-chan time.Time, func()) { return ticks, func() {} }
	var err error
	m, err = newManagerContext(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	ticks <- now
	workerWait(t, m.worker.done)
	if !errors.Is(m.Shutdown(context.Background()), errWorkerFailure) {
		t.Fatal("worker panic not retained")
	}
	if !relayOperations.TryLock() {
		t.Fatal("panic stranded relay lock")
	}
	relayOperations.Unlock()
	rows := GetRelaySchedules()
	if len(*saved) != 1 || rows[0].Status != "failed" || rows[1].Status != "pending" || rows[0].Error != "Relay result could not be established" {
		t.Fatal("uncertain ON retried or recovery lost", rows)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	runRelaySchedulesContext(ctx, now)
	if calls.Load() != 1 {
		t.Fatal("cancelled successor sent hardware command")
	}
	// A healthy subsequent owner also must not retry the uncertain ON.
	scheduleState.Lock()
	scheduleState.Items[2].At = now.Add(time.Hour)
	scheduleState.Items[3].At = now.Add(2 * time.Hour)
	scheduleState.Unlock()
	hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(*http.Request) (*http.Response, error) { calls.Add(1); return workerRelayResponse(true), nil })}
	RunRelaySchedules(now)
	if calls.Load() != 1 {
		t.Fatal("healthy successor retried uncertain ON")
	}
}

func TestIOTScheduleOFFFailureSurvivesStopForTenSecondRetry(t *testing.T) {
	now := time.Now()
	workerScheduleFixture(t, now)
	scheduleState.Lock()
	scheduleState.Items[0].Status = "completed"
	scheduleState.Items[1].At = now
	scheduleState.Items[2].At = now.Add(time.Hour)
	scheduleState.Items[3].At = now.Add(2 * time.Hour)
	scheduleState.Unlock()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	hardwareHTTP = &http.Client{Transport: workerRelayTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var body struct{ Power bool }
		json.NewDecoder(r.Body).Decode(&body)
		if body.Power {
			t.Error("ON retried")
		}
		if calls == 1 {
			cancel()
			return nil, errors.New("fixture OFF unavailable")
		}
		return workerRelayResponse(false), nil
	})}
	runRelaySchedulesContext(ctx, now)
	off := GetRelaySchedules()[1]
	if off.Status != "pending" || !off.At.Equal(now.Add(10*time.Second)) || calls != 1 {
		t.Fatal("OFF retry/recovery changed", off, calls)
	}
	runRelaySchedulesContext(ctx, now.Add(time.Minute))
	if calls != 1 {
		t.Fatal("stopped run retried OFF")
	}
	RunRelaySchedules(now.Add(9 * time.Second))
	if calls != 1 {
		t.Fatal("OFF retried too soon")
	}
	RunRelaySchedules(now.Add(11 * time.Second))
	if calls != 2 || GetRelaySchedules()[1].Status != "completed" {
		t.Fatal("next owner lost known OFF recovery")
	}
}
