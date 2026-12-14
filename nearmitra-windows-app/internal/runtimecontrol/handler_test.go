package runtimecontrol

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"nearmitra-windows-app/internal/extensions"
	"nearmitra-windows-app/internal/resource"
	"nearmitra-windows-app/internal/runtimeapi"
)

type externalMock struct {
	selection func() (extensions.ExternalSelection, error)
	read      func(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error)
	remove    func(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error)
}

func (m *externalMock) Selection() (extensions.ExternalSelection, error) { return m.selection() }
func (m *externalMock) ReadSelected(ctx context.Context, selection extensions.ExternalSelection) (extensions.ExternalState, error) {
	return m.read(ctx, selection)
}
func (m *externalMock) RemoveSelected(ctx context.Context, selection extensions.ExternalSelection) (extensions.ExternalState, error) {
	return m.remove(ctx, selection)
}

type controlFixture struct {
	ports     Ports
	manager   *externalMock
	selection extensions.ExternalSelection
	workspace resource.ResourceWorkspace
	events    []string
}

func newControlFixture(t *testing.T) *controlFixture {
	t.Helper()
	f := &controlFixture{
		selection: extensions.ExternalSelection{Operation: resource.OperationRef{ExtensionID: "extension.one", OperationID: "temperature.read", DeviceID: "device.one", SourceID: "source.one"}, Incarnation: strings.Repeat("a", 64), PairingGeneration: 1},
		workspace: resource.ResourceWorkspace{Version: 1, Available: true, ObservedAt: time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)},
	}
	f.manager = &externalMock{
		selection: func() (extensions.ExternalSelection, error) {
			f.events = append(f.events, "selection")
			return f.selection, nil
		},
		read: func(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error) {
			t.Error("unexpected fresh read")
			return extensions.ExternalState{}, errors.New("PRIVATE_UNEXPECTED_READ")
		},
		remove: func(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error) {
			t.Error("unexpected removal")
			return extensions.ExternalState{}, errors.New("PRIVATE_UNEXPECTED_REMOVE")
		},
	}
	f.ports = Ports{
		Mode:       "headless",
		Authorized: func(*http.Request) bool { f.events = append(f.events, "authorized"); return true },
		Detach:     func(*http.Request) bool { f.events = append(f.events, "detach"); return true },
		Consume:    func(string) string { f.events = append(f.events, "consume"); return "" },
		External:   func() External { f.events = append(f.events, "external"); return f.manager },
		Snapshot:   func() resource.ResourceWorkspace { f.events = append(f.events, "snapshot"); return f.workspace },
		Shutdown: func() func() {
			f.events = append(f.events, "shutdown-getter")
			return func() { f.events = append(f.events, "shutdown") }
		},
	}
	return f
}

func (f *controlFixture) request(operation string) runtimeapi.Request {
	r := runtimeapi.Request{Version: 1, RequestID: strings.Repeat("b", 64), Operation: operation}
	if operation == "read_selected" || operation == "revoke_selected" {
		r.Selection = &f.selection
	}
	return r
}

func controlRequest(t *testing.T, request runtimeapi.Request) *http.Request {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewRequest(http.MethodPost, runtimeapi.CommandPath, bytes.NewReader(body))
}

func decodeControlReply(t *testing.T, w *httptest.ResponseRecorder) runtimeapi.Response {
	t.Helper()
	var reply runtimeapi.Response
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal("command did not return the existing response envelope", err)
	}
	if reply.Version != 1 || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("response version or headers changed")
	}
	return reply
}

func (f *controlFixture) call(t *testing.T, operation string) (*httptest.ResponseRecorder, runtimeapi.Response) {
	t.Helper()
	w := httptest.NewRecorder()
	Handle(w, controlRequest(t, f.request(operation)), f.ports)
	return w, decodeControlReply(t, w)
}

func TestHandleInvalidRouteAndAbsentAuthorityDoNotDispatch(t *testing.T) {
	for _, variant := range []string{"method", "path", "raw-path", "query", "force-query", "nil-authority", "denied"} {
		t.Run(variant, func(t *testing.T) {
			f := newControlFixture(t)
			r := controlRequest(t, f.request("shutdown"))
			want := http.StatusBadRequest
			switch variant {
			case "method":
				r.Method = http.MethodGet
			case "path":
				r.URL.Path += "/other"
			case "raw-path":
				r.URL.RawPath = runtimeapi.CommandPath
			case "query":
				r.URL.RawQuery = "extra=1"
			case "force-query":
				r.URL.ForceQuery = true
			case "nil-authority":
				f.ports.Authorized = nil
				want = http.StatusUnauthorized
			case "denied":
				f.ports.Authorized = func(*http.Request) bool { return false }
				want = http.StatusUnauthorized
			}
			w := httptest.NewRecorder()
			Handle(w, r, f.ports)
			reply := decodeControlReply(t, w)
			if w.Code != want || len(f.events) != 0 || reply.RequestID != "" || reply.Workspace != nil {
				t.Fatal("invalid route or missing authority acquired a command owner")
			}
			if want == http.StatusUnauthorized && reply.Status != "unauthorized" {
				t.Fatal("absent authorization did not fail closed")
			}
		})
	}
}

func TestHandleInvalidModeFailsClosedWithoutReflection(t *testing.T) {
	for _, mode := range []string{"", "PRIVATE_MODE", strings.Repeat("PRIVATE_MODE", runtimeapi.ResponseLimit)} {
		f := newControlFixture(t)
		f.ports.Mode = mode
		w, reply := f.call(t, "shutdown")
		if w.Code != http.StatusServiceUnavailable || reply.Status != "unavailable" || reply.Mode != "" || len(f.events) != 0 || w.Body.Len() > runtimeapi.ResponseLimit || strings.Contains(w.Body.String(), "PRIVATE_MODE") {
			t.Fatal("invalid mode reached a callback or escaped into the bounded response")
		}
	}
}

type failedBody struct{}

func (failedBody) Read([]byte) (int, error) { return 0, errors.New("PRIVATE_BODY_FAILURE") }

func TestHandleInvalidInputIsBoundedAndPrecedesEffects(t *testing.T) {
	id := strings.Repeat("b", 64)
	for _, body := range []io.Reader{
		strings.NewReader(`{"version":1,"request_id":"` + id + `","operation":"arbitrary_url"}`),
		strings.NewReader(`{"version":1,"request_id":"` + id + `","operation":"shutdown","operation":"status"}`),
		strings.NewReader(`{"version":1,"request_id":"` + id + `","operation":"shutdown","extra":true}`),
		strings.NewReader(`{"version":1,"request_id":"` + id + `","operation":"read_selected"}`),
		strings.NewReader(`{"version":1,"request_id":"` + id + `","operation":"shutdown"} {}`),
		strings.NewReader(strings.Repeat(" ", runtimeapi.RequestLimit+1)),
		failedBody{},
	} {
		f := newControlFixture(t)
		w := httptest.NewRecorder()
		Handle(w, httptest.NewRequest(http.MethodPost, runtimeapi.CommandPath, body), f.ports)
		reply := decodeControlReply(t, w)
		if w.Code != http.StatusBadRequest || reply.Status != "invalid_request" || !reflect.DeepEqual(f.events, []string{"authorized"}) || strings.Contains(w.Body.String(), "PRIVATE") {
			t.Fatal("invalid input consumed an attempt, dispatched or exposed raw input failure")
		}
	}
}

func TestHandleCancelledRequestStopsBeforeOwners(t *testing.T) {
	f := newControlFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := controlRequest(t, f.request("shutdown")).WithContext(ctx)
	w := httptest.NewRecorder()
	Handle(w, r, f.ports)
	if w.Body.Len() != 0 || !reflect.DeepEqual(f.events, []string{"authorized"}) {
		t.Fatal("cancelled valid request reached an owner or wrote a result")
	}
}

func TestHandleCachedQueriesKeepSavedStateAndLazyPorts(t *testing.T) {
	for _, operation := range []string{"status", "read_cached"} {
		for _, paired := range []bool{false, true} {
			f := newControlFixture(t)
			f.ports.Consume, f.ports.Detach, f.ports.Shutdown = nil, nil, nil
			f.manager.selection = func() (extensions.ExternalSelection, error) {
				f.events = append(f.events, "selection")
				if !paired {
					return extensions.ExternalSelection{}, errors.New("PRIVATE_UNPAIRED")
				}
				return f.selection, nil
			}
			w, reply := f.call(t, operation)
			if w.Code != http.StatusOK || reply.Status != "ok" || reply.Mode != "headless" || reply.Workspace == nil || !reflect.DeepEqual(*reply.Workspace, f.workspace) || (reply.Selection != nil) != paired || reply.Observation != nil || strings.Contains(w.Body.String(), "PRIVATE") {
				t.Fatal("cached query changed saved state, selection or response")
			}
			if !reflect.DeepEqual(f.events, []string{"authorized", "external", "snapshot", "selection"}) {
				t.Fatal("cached query touched a fresh port or changed lazy ordering", f.events)
			}
		}
	}
}

func TestHandleMissingRequiredPortsFailBeforeEffects(t *testing.T) {
	for _, testCase := range []struct {
		operation string
		remove    func(*Ports)
	}{
		{"detach", func(p *Ports) { p.Detach = nil }},
		{"status", func(p *Ports) { p.External = nil }},
		{"read_cached", func(p *Ports) { p.Snapshot = nil }},
		{"read_selected", func(p *Ports) { p.Consume = nil }},
		{"revoke_selected", func(p *Ports) { p.Snapshot = nil }},
		{"shutdown", func(p *Ports) { p.Shutdown = nil }},
	} {
		f := newControlFixture(t)
		testCase.remove(&f.ports)
		w, reply := f.call(t, testCase.operation)
		if w.Code != http.StatusServiceUnavailable || reply.Status != "unavailable" || !reflect.DeepEqual(f.events, []string{"authorized"}) {
			t.Fatal("incomplete command composition dispatched an operation", testCase.operation, f.events)
		}
	}
	f := newControlFixture(t)
	f.ports.External = func() External { f.events = append(f.events, "external"); return nil }
	w, reply := f.call(t, "read_selected")
	if w.Code != http.StatusServiceUnavailable || reply.Status != "unavailable" || !reflect.DeepEqual(f.events, []string{"authorized", "consume", "external"}) {
		t.Fatal("nil manager dispatched or reordered its original post-fence acquisition")
	}
}

func TestHandleDetachUsesOnlyCallerAndNoOtherPorts(t *testing.T) {
	for _, allowed := range []bool{false, true} {
		f := newControlFixture(t)
		f.ports.Consume, f.ports.External, f.ports.Snapshot, f.ports.Shutdown = nil, nil, nil, nil
		r := controlRequest(t, f.request("detach"))
		f.ports.Detach = func(received *http.Request) bool {
			if received != r {
				t.Error("detach did not receive the authenticated caller request")
			}
			return allowed
		}
		w := httptest.NewRecorder()
		Handle(w, r, f.ports)
		reply := decodeControlReply(t, w)
		if allowed && (w.Code != http.StatusOK || reply.Status != "detached") || !allowed && (w.Code != http.StatusUnauthorized || reply.Status != "unauthorized") || !reflect.DeepEqual(f.events, []string{"authorized"}) {
			t.Fatal("detach acquired unrelated owners or changed caller outcome")
		}
	}
}

func TestHandleRejectedMutationDoesNotAcquireManager(t *testing.T) {
	for _, status := range []string{"duplicate_request", "busy"} {
		f := newControlFixture(t)
		f.ports.Consume = func(id string) string {
			if id != f.request("shutdown").RequestID {
				t.Error("fence received a different request identity")
			}
			f.events = append(f.events, "consume")
			return status
		}
		w, reply := f.call(t, "shutdown")
		if w.Code != http.StatusConflict || reply.Status != status || !reflect.DeepEqual(f.events, []string{"authorized", "consume"}) {
			t.Fatal("rejected mutation acquired a manager, snapshot or shutdown callback")
		}
	}
}

func TestHandleSelectedReadAndIncompleteObservation(t *testing.T) {
	for _, variant := range []string{"success", "stale", "failed-check", "missing-observation"} {
		t.Run(variant, func(t *testing.T) {
			f := newControlFixture(t)
			observation := resource.Observation{ExtensionID: f.selection.Operation.ExtensionID, OperationID: f.selection.Operation.OperationID, DeviceID: f.selection.Operation.DeviceID, SourceID: f.selection.Operation.SourceID, ValueType: "number", Value: 22.5, Unit: "degC", ObservedAt: f.workspace.ObservedAt, Simulated: true}
			f.manager.read = func(ctx context.Context, selection extensions.ExternalSelection) (extensions.ExternalState, error) {
				f.events = append(f.events, "read")
				if ctx.Err() != nil || selection != f.selection {
					t.Error("selected read lost its exact selection or request lifetime")
				}
				state := extensions.ExternalState{State: extensions.State{LastCheck: extensions.Check{Status: "success"}, LastObservation: &observation}}
				switch variant {
				case "stale":
					state.Stale = true
				case "failed-check":
					state.LastCheck.Status = "failed"
				case "missing-observation":
					state.LastObservation = nil
				}
				return state, nil
			}
			w, reply := f.call(t, "read_selected")
			if w.Code != http.StatusOK || reply.Workspace == nil || !reflect.DeepEqual(f.events, []string{"authorized", "consume", "external", "read", "snapshot"}) {
				t.Fatal("selected read dispatch, snapshot or ordering changed", f.events)
			}
			if variant == "success" {
				if reply.Status != "observed" || reply.Observation == nil || !reflect.DeepEqual(*reply.Observation, observation) {
					t.Fatal("accepted read lost typed simulated provenance or original observation time")
				}
			} else if reply.Status != "unavailable" || reply.Observation != nil {
				t.Fatal("incomplete or stale read claimed a fresh observation")
			}
		})
	}
}

func TestHandleSelectedErrorsAreMappedWithoutRawFailures(t *testing.T) {
	for _, testCase := range []struct {
		err    error
		status string
	}{
		{extensions.ErrSelectionChanged, "selection_changed"},
		{extensions.ErrReadApprovalRequired, "approval_required"},
		{extensions.ErrDisabled, "denied"},
		{extensions.ErrBusy, "busy"},
		{context.Canceled, "unknown"},
		{context.DeadlineExceeded, "unknown"},
		{errors.New("PRIVATE_PROVIDER_FAILURE"), "failed"},
	} {
		for _, operation := range []string{"read_selected", "revoke_selected"} {
			f := newControlFixture(t)
			fail := func(context.Context, extensions.ExternalSelection) (extensions.ExternalState, error) {
				f.events = append(f.events, "selected")
				return extensions.ExternalState{}, fmt.Errorf("PRIVATE_WRAPPER: %w", testCase.err)
			}
			f.manager.read, f.manager.remove = fail, fail
			w, reply := f.call(t, operation)
			if w.Code != http.StatusConflict || reply.Status != testCase.status || reply.Workspace == nil || reply.Observation != nil || strings.Contains(w.Body.String(), "PRIVATE") || !reflect.DeepEqual(f.events, []string{"authorized", "consume", "external", "selected", "snapshot"}) {
				t.Fatal("selected failure mapping, saved snapshot or sanitization changed", operation, reply.Status)
			}
		}
	}
}

func TestHandleRevokeReportsSelectedActionInsteadOfLatestState(t *testing.T) {
	f := newControlFixture(t)
	f.manager.remove = func(_ context.Context, selection extensions.ExternalSelection) (extensions.ExternalState, error) {
		f.events = append(f.events, "remove")
		if selection != f.selection {
			t.Error("removal changed the explicitly selected target")
		}
		return extensions.ExternalState{State: extensions.State{LastCheck: extensions.Check{Status: "some-later-pairing"}}}, nil
	}
	w, reply := f.call(t, "revoke_selected")
	if w.Code != http.StatusOK || reply.Status != "revoked_local" || reply.Workspace == nil || !reflect.DeepEqual(f.events, []string{"authorized", "consume", "external", "remove", "snapshot"}) {
		t.Fatal("selected removal outcome was taken from a later shared state")
	}
}

func TestHandleResponseFallbackPreservesBoundAndEnvelope(t *testing.T) {
	for _, scale := range []resource.ScaleResource{
		{LatestAttempt: resource.ScaleAttempt{Reason: strings.Repeat("synthetic", runtimeapi.ResponseLimit)}},
		{LastSuccess: &resource.ScaleReading{WeightKG: math.NaN()}},
	} {
		f := newControlFixture(t)
		f.workspace.Scale = scale
		w, reply := f.call(t, "read_cached")
		if w.Code != http.StatusServiceUnavailable || reply.Status != "unavailable" || reply.RequestID != f.request("read_cached").RequestID || reply.Mode != "headless" || reply.Workspace != nil || reply.Selection != nil || reply.Observation != nil || w.Body.Len() > runtimeapi.ResponseLimit {
			t.Fatal("unbounded or unencodable projection escaped the static fallback")
		}
	}
}

type orderedWriter struct {
	*httptest.ResponseRecorder
	events *[]string
}

func (w orderedWriter) WriteHeader(code int) {
	*w.events = append(*w.events, "write-header")
	w.ResponseRecorder.WriteHeader(code)
}
func (w orderedWriter) Write(data []byte) (int, error) {
	*w.events = append(*w.events, "write-body")
	return w.ResponseRecorder.Write(data)
}
func (w orderedWriter) Flush() {
	*w.events = append(*w.events, "flush")
	w.ResponseRecorder.Flush()
}

func TestHandleShutdownGetterIsLateAndAcknowledgmentPrecedesRootRequest(t *testing.T) {
	for _, configured := range []bool{false, true} {
		f := newControlFixture(t)
		f.ports.Snapshot, f.ports.Detach = nil, nil
		f.ports.Shutdown = func() func() {
			f.events = append(f.events, "shutdown-getter")
			if !configured {
				return nil
			}
			return func() { f.events = append(f.events, "shutdown") }
		}
		w := httptest.NewRecorder()
		Handle(orderedWriter{w, &f.events}, controlRequest(t, f.request("shutdown")), f.ports)
		reply := decodeControlReply(t, w)
		want := []string{"authorized", "consume", "external", "shutdown-getter", "write-header", "write-body"}
		if configured {
			want = append(want, "flush", "shutdown")
			if w.Code != http.StatusOK || reply.Status != "shutdown_requested" || !w.Flushed {
				t.Fatal("shutdown request lost its flushed acknowledgment")
			}
		} else if w.Code != http.StatusServiceUnavailable || reply.Status != "unavailable" || reply.Reason != "This host has no root shutdown request interface." {
			t.Fatal("unconfigured root interface behavior changed")
		}
		if !reflect.DeepEqual(f.events, want) {
			t.Fatal("shutdown getter or root request was evaluated out of order", f.events)
		}
	}
}

func TestHandleCancelledReadRetainsSynchronousOwnerUntilReturn(t *testing.T) {
	f := newControlFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, cancelled, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	f.manager.read = func(received context.Context, selection extensions.ExternalSelection) (extensions.ExternalState, error) {
		f.events = append(f.events, "read")
		if received != ctx || selection != f.selection {
			t.Error("read did not receive the original lifetime and selection")
		}
		close(entered)
		<-received.Done()
		close(cancelled)
		<-release
		return extensions.ExternalState{}, received.Err()
	}
	w := httptest.NewRecorder()
	r := controlRequest(t, f.request("read_selected")).WithContext(ctx)
	go func() { defer close(done); Handle(w, r, f.ports) }()
	waitControl(t, entered)
	cancel()
	waitControl(t, cancelled)
	select {
	case <-done:
		t.Fatal("cancelled handler abandoned an admitted read before actual return")
	default:
	}
	close(release)
	waitControl(t, done)
	reply := decodeControlReply(t, w)
	if w.Code != http.StatusConflict || reply.Status != "unknown" || reply.Observation != nil || reply.Workspace == nil {
		t.Fatal("cancelled read claimed fresh success or omitted the saved view")
	}
}

func waitControl(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("mock command did not reach its expected lifecycle point")
	}
}
