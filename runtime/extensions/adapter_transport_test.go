package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// A real local pinned TLS exchange is used here; a manually constructed
// ConnectionState or successful certificate predicate is never the issuer.
func TestAdapterTransportResultIsBoundToOneRealRequest(t *testing.T) {
	sim, _, config := startExternal(t, filepath.Join(t.TempDir(), "server"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "access"))
	pairExternal(t, m, sim, config)
	request := newAdapterRequest(m.config, "manifest", nil)
	result, err := externalCall(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := result.accept(request)
	if err != nil || reply.Manifest == nil || reply.InstanceID != sim.Identity() || result.binding == nil {
		t.Fatal("completed pinned TLS result did not bind its validated reply", err)
	}
	for _, test := range []struct {
		name   string
		change func(*adapterRequest, *adapterCallResult)
	}{
		{"missing evidence", func(_ *adapterRequest, r *adapterCallResult) { r.binding = nil }},
		{"new attempt same route and scope", func(r *adapterRequest, _ *adapterCallResult) { *r = newAdapterRequest(r.config, r.action, r.body) }},
		{"missing attempt", func(r *adapterRequest, _ *adapterCallResult) { r.attempt = nil }},
		{"route", func(r *adapterRequest, _ *adapterCallResult) { r.config.Host = "127.0.0.2" }},
		{"port", func(r *adapterRequest, _ *adapterCallResult) { r.config.Port++ }},
		{"pin", func(r *adapterRequest, _ *adapterCallResult) { r.config.Pin = strings.Repeat("b", 64) }},
		{"operation", func(r *adapterRequest, _ *adapterCallResult) { r.config.OperationID = LabJobReadID }},
		{"action", func(r *adapterRequest, _ *adapterCallResult) { r.action = "read" }},
		{"changed wire instance", func(_ *adapterRequest, r *adapterCallResult) { r.reply.InstanceID = "simulator.untrusted-claim" }},
		{"changed binding instance", func(_ *adapterRequest, r *adapterCallResult) {
			b := *r.binding
			b.instance = "simulator.untrusted-claim"
			r.binding = &b
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			req, got := request, result
			test.change(&req, &got)
			value, err := got.accept(req)
			if !errors.Is(err, errInvalidTransportResult) || err.Error() != "invalid_transport_result" || !reflect.DeepEqual(value, externalReply{}) {
				t.Fatal("mismatched evidence exposed a reply or changed error category", err)
			}
		})
	}
	for _, value := range []any{request, result} {
		data, err := json.Marshal(value)
		if err != nil || string(data) != "{}" {
			t.Fatal("private transport envelope exposed wire/configuration/evidence fields", err)
		}
	}
}

func TestAdapterTransportFailuresProduceNoEvidence(t *testing.T) {
	sim, server, config := startExternal(t, filepath.Join(t.TempDir(), "server"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "access"))
	pairExternal(t, m, sim, config)
	config = m.config
	before := sim.Counts()
	wrong := config
	wrong.Pin = randomSecret()
	request := newAdapterRequest(wrong, "read", nil)
	result, err := externalCall(context.Background(), request)
	if err == nil || result.binding != nil || sim.Counts() != before {
		t.Fatal("replacement TLS key acquired evidence or received an HTTP request")
	}
	for _, test := range []struct {
		name string
		code int
		body string
	}{
		{"invalid JSON", 200, `not-json`},
		{"invalid version", 200, `{"version":2,"instance_id":"untrusted"}`},
		{"wrong instance", 200, `{"version":1,"instance_id":"simulator.untrusted"}`},
		{"HTTP failure", 503, `{"version":1,"error":"simulated_offline"}`},
		{"grant rejected", 401, `{"version":1,"error":"access_rejected"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.code)
				_, _ = w.Write([]byte(test.body))
			})
			request := newAdapterRequest(config, "manifest", nil)
			result, err := externalCall(context.Background(), request)
			if err == nil || result.binding != nil {
				t.Fatal("failed transport/metadata acquired successful evidence")
			}
			if _, err := result.accept(request); !errors.Is(err, errInvalidTransportResult) {
				t.Fatal("failed response remained acceptable")
			}
		})
	}
	var redirected atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { redirected.Add(1) }))
	defer target.Close()
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, http.StatusFound) })
	result, err = externalCall(context.Background(), newAdapterRequest(config, "manifest", nil))
	if err == nil || err.Error() != "redirect_refused" || result.binding != nil || redirected.Load() != 0 {
		t.Fatal("redirect acquired evidence or contacted another destination")
	}
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	result, err = externalCall(ctx, newAdapterRequest(config, "manifest", nil))
	if !errors.Is(err, context.DeadlineExceeded) || result.binding != nil {
		t.Fatal("timeout acquired successful evidence", err)
	}
}

func TestAdapterManagerRejectsMissingOrReplayedTransportResult(t *testing.T) {
	sim, _, config := startExternal(t, filepath.Join(t.TempDir(), "server"), "online", "")
	m := NewExternalManager(filepath.Join(t.TempDir(), "access"))
	pairExternal(t, m, sim, config)
	saved, err := m.Read(context.Background())
	if err != nil || saved.LastObservation == nil || saved.Stale || saved.LastObservationReceivedAt == nil {
		t.Fatal("fixture did not save an authenticated reading", err)
	}
	oldRequest := newAdapterRequest(m.config, "read", nil)
	old, err := externalCall(context.Background(), oldRequest)
	if err != nil {
		t.Fatal(err)
	}
	requests := sim.Counts()
	for _, test := range []struct {
		name   string
		result adapterCallResult
	}{
		{"missing", adapterCallResult{}},
		{"wire claim only", adapterCallResult{reply: old.reply}},
		{"replayed successful call", old},
	} {
		t.Run(test.name, func(t *testing.T) {
			m.call = func(context.Context, adapterRequest) (adapterCallResult, error) { return test.result, nil }
			got, err := m.Read(context.Background())
			if err != nil || got.LastCheck.Status != "failed" || got.Pairing != "paired" || !got.Enabled || !got.Stale || got.LastObservation == nil || !reflect.DeepEqual(got.LastObservation, saved.LastObservation) || got.LastObservationReceivedAt == nil || !got.LastObservationReceivedAt.Equal(*saved.LastObservationReceivedAt) || sim.Counts() != requests {
				t.Fatal("invalid internal evidence changed pairing, success, receipt or network count", err)
			}
		})
	}
	removed, err := m.Remove(context.Background())
	if err != nil || removed.Enabled || !strings.Contains(removed.LastCheck.Reason, "could not be confirmed") || len(m.Capabilities()) != 0 || sim.Counts() != requests {
		t.Fatal("unbound revoke response was mistaken for confirmed remote revocation", err)
	}
}
