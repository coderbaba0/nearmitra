//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func TestCachedCompositeConsumerRejectsLANBeforeTransportAndStorage(t *testing.T) {
	profile := compositeLifecycleProfile("celsius_to_fahrenheit")
	m, source := compositeLifecycleManager(t, profile, 22.5)
	var queries atomic.Int32
	server, c := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) { queries.Add(1); return m.Capabilities(), nil })
	before := server.Counts()
	const nonLocal = "10.0.0.22"
	_, err := m.External().PairForOperation(context.Background(), nonLocal, c.Port, "", "", c.OperationID)
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatal("pairing did not enforce cached-composite locality before other checks")
	}
	bad := c
	bad.Host, bad.Pin = nonLocal, ""
	// The deliberately invalid pin is a second pre-dial guard: a locality
	// regression must fail this assertion without contacting a real LAN host.
	request := newAdapterRequestWithCatalog(bad, "manifest", nil, m.External().approvedCatalog())
	result, err := externalCall(context.Background(), request)
	if err == nil || !strings.Contains(err.Error(), "loopback") || result.binding != nil {
		t.Fatal("direct client did not reject LAN before pin validation or I/O")
	}
	saved := m.External().config
	saved.Host = nonLocal
	if validExternalAccessWithCatalog(saved, m.External().approvedCatalog()) {
		t.Fatal("protected v1 access validation accepted a LAN composite grant")
	}
	// The restriction belongs to this new cached operation, not existing LAN
	// temperature/Job transports or their compatible protected record format.
	if err := m.External().approvedCatalog().validateEndpoint(nonLocal, c.Port, ExternalTemperatureID); err != nil {
		t.Fatal("cached locality rule changed the existing LAN operation")
	}
	if server.Counts() != before || queries.Load() != 0 || source.calls.Load() != 0 {
		t.Fatal("refused local setup reached pairing, a query or a source")
	}
}

func TestCachedCompositeRemoveAndRevokeDiscardUncooperativeLateQuery(t *testing.T) {
	for _, mode := range []string{"remove", "remote revoke"} {
		t.Run(mode, func(t *testing.T) {
			profile := compositeLifecycleProfile("celsius_to_fahrenheit")
			m, source := compositeLifecycleManager(t, profile, 22.5)
			input := compositeLifecycleEnableSource(t, m)
			entered, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			t.Cleanup(unblock)
			var queries atomic.Int32
			server, c := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) {
				captured := m.Capabilities()
				if queries.Add(1) == 3 {
					close(entered)
					<-release // Intentionally ignore cancellation; retain exactly one worker.
				}
				return captured, nil
			})
			initial, err := m.External().Read(context.Background())
			if err != nil || initial.LastObservation == nil || initial.LastObservation.Value != 72.5 || initial.Stale {
				t.Fatal("initial approved derivation failed", err)
			}
			done := make(chan ExternalState, 1)
			go func() { state, _ := m.External().Read(context.Background()); done <- state }()
			adapterRuntimeWait(t, entered)
			workerDone := readDispatchWorkerDone(t, server)
			if _, err := m.External().Read(context.Background()); !errors.Is(err, ErrBusy) || queries.Load() != 3 {
				t.Fatal("busy derived read dispatched duplicate cache work")
			}
			if mode == "remove" {
				if _, err := m.External().Remove(context.Background()); err != nil {
					t.Fatal(err)
				}
			} else {
				request := newAdapterRequestWithCatalog(m.External().config, "revoke", struct{}{}, m.External().approvedCatalog())
				result, err := externalCall(context.Background(), request)
				if err != nil {
					t.Fatal("actual remote revoke failed", err)
				}
				if _, err := result.accept(request); err != nil {
					t.Fatal("remote revoke lacked its actual TLS binding", err)
				}
			}
			select {
			case state := <-done:
				if state.LastObservation == nil || !state.Stale || !state.LastObservation.ObservedAt.Equal(initial.LastObservation.ObservedAt) || state.LastObservation.Value != 72.5 {
					t.Fatal("revocation accepted or refreshed an in-flight result")
				}
				if mode == "remove" && state.Enabled {
					t.Fatal("removed top-level permission remained enabled")
				}
			case <-time.After(time.Second):
				t.Fatal("revocation waited for uncooperative cache code")
			}
			select {
			case <-workerDone:
				t.Fatal("cancelled query was reported as actually stopped")
			default:
			}
			before := server.Counts().Reads
			_, _ = m.External().Read(context.Background())
			if server.Counts().Reads != before || queries.Load() != 3 {
				t.Fatal("removed/revoked scope dispatched another query")
			}
			unblock()
			adapterRuntimeWait(t, workerDone)
			caps := m.Capabilities()
			if len(caps) != 1 || caps[0].ExtensionID != SimulatorID || caps[0].LastObservation == nil || !caps[0].LastObservation.ObservedAt.Equal(input.ObservedAt) || source.calls.Load() != 1 || queries.Load() != 3 || server.Counts().Reads != 2 {
				t.Fatal("late derived cleanup changed the independent source or revived shared access")
			}
			if c.Pin != server.Fingerprint() {
				t.Fatal("fixture lost its verified key")
			}
		})
	}
}

func TestCachedCompositeSavedGrantRequiresExactLocalGraph(t *testing.T) {
	profile := compositeLifecycleProfile("celsius_to_fahrenheit")
	m, source := compositeLifecycleManager(t, profile, 22.5)
	var queries atomic.Int32
	server, _ := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) { queries.Add(1); return m.Capabilities(), nil })
	store := m.External().accessStore.(*guardedExternalAccess).store.(*localProfileStore)
	ciphertext := bytes.Clone(store.data)
	saved := accessGuardedDecode(t, ciphertext)
	wire, _ := json.Marshal(saved)
	var fields map[string]json.RawMessage
	if json.Unmarshal(wire, &fields) != nil || len(fields) != 6 || saved.Version != 1 || !validSecret(saved.Token) {
		t.Fatal("composite changed the existing v1 protected grant fields")
	}
	before := server.Counts()
	for _, mode := range []string{"same graph", "changed graph", "missing graph"} {
		t.Run(mode, func(t *testing.T) {
			var catalog *LocalAdapterCatalog
			if mode != "missing graph" {
				configured := profile
				if mode == "changed graph" {
					configured = compositeLifecycleProfile("identity")
				}
				var err error
				catalog, err = NewLocalAdapterCatalog(nil, []resource.CompositeProfile{configured})
				if err != nil {
					t.Fatal(err)
				}
			}
			copyStore := &localProfileStore{data: bytes.Clone(ciphertext)}
			reloaded := localProfileManager(t, catalog, copyStore)
			state := reloaded.External().Snapshot()
			if state.Enabled != (mode == "same graph") || state.LastObservation != nil || !bytes.Equal(copyStore.data, ciphertext) {
				t.Fatal("reload inherited a changed graph or modified protected access")
			}
			// Even a valid saved top-level grant cannot restore the source's
			// enabled preference or authorize a fresh source query at restart.
			state, _ = reloaded.External().Read(context.Background())
			if state.LastObservation != nil || server.Counts() != before || queries.Load() != 0 || source.calls.Load() != 0 || !bytes.Equal(copyStore.data, ciphertext) {
				t.Fatal("saved composite access bypassed source readiness or rewrote scope")
			}
		})
	}
}

func TestCachedCompositeStampedRegistrationNeverFallsBackToPlainRead(t *testing.T) {
	profile := compositeLifecycleProfile("celsius_to_fahrenheit")
	m, source := compositeLifecycleManager(t, profile, 22.5)
	compositeLifecycleEnableSource(t, m)
	var queries, plainReads atomic.Int32
	server, _ := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) { queries.Add(1); return m.Capabilities(), nil })
	installed := server.definition.Provider
	server.definition.Provider = AdapterProviderFunc(func(context.Context) (AdapterValue, error) {
		plainReads.Add(1)
		value := 72.5
		return AdapterValue{Number: &value}, nil
	})
	state, err := m.External().Read(context.Background())
	if err != nil || state.LastObservation != nil || state.LastCheck.Status != "read_error" || plainReads.Load() != 0 || queries.Load() != 0 || source.calls.Load() != 1 {
		t.Fatal("cached operation fell back to an unstamped provider or invented a fresh observation", err)
	}
	server.definition.Provider = installed
	state, err = m.External().Read(context.Background())
	if err != nil || state.LastObservation == nil || state.Stale || state.LastObservation.Value != 72.5 || plainReads.Load() != 0 || queries.Load() != 2 || source.calls.Load() != 1 {
		t.Fatal("refused unstamped provider retained admission or contaminated the next derivation", err)
	}
}

func TestCachedCompositeTLSScopedMismatchPreservesOnlyStaleHistory(t *testing.T) {
	for _, mode := range []string{"source", "unit", "provenance", "source kind", "binding", "replacement key"} {
		t.Run(mode, func(t *testing.T) {
			profile := compositeLifecycleProfile("celsius_to_fahrenheit")
			m, source := compositeLifecycleManager(t, profile, 22.5)
			compositeLifecycleEnableSource(t, m)
			server, _ := compositeLifecycleHost(t, m, profile, func(context.Context) ([]CapabilityView, error) { return m.Capabilities(), nil })
			initial, err := m.External().Read(context.Background())
			if err != nil || initial.LastObservation == nil || initial.Stale {
				t.Fatal("initial derivation failed", err)
			}
			var replacement *AdapterServer
			var replacementConfig externalConfig
			if mode == "replacement key" {
				other, _ := compositeLifecycleManager(t, profile, 22.5)
				replacement, replacementConfig = compositeLifecycleHost(t, other, profile, func(context.Context) ([]CapabilityView, error) {
					t.Error("wrong peer must not be queried")
					return nil, nil
				})
			}
			var replacementBefore SimulatorCounts
			if replacement != nil {
				replacementBefore = replacement.Counts()
			}
			// Identity/authorization/TLS execute through the real transport. The
			// fixture mutates only its completed payload to exercise the manager's
			// separate scope checks, rather than fabricating TLS evidence.
			m.External().call = func(ctx context.Context, request adapterRequest) (adapterCallResult, error) {
				if mode == "replacement key" {
					request.config.Host, request.config.Port = replacementConfig.Host, replacementConfig.Port
					return externalCall(ctx, request) // Keep the originally approved key.
				}
				result, err := externalCall(ctx, request)
				if err != nil {
					return result, err
				}
				if result.reply.Observation == nil {
					t.Error("actual TLS fixture did not return an observation")
					return result, nil
				}
				switch mode {
				case "source":
					result.reply.Observation.SourceID += ".substituted"
				case "unit":
					result.reply.Observation.Unit = "degC"
				case "provenance":
					result.reply.Observation.Simulated = false
				case "source kind":
					result.reply.Observation.SourceKind = "configured_http_report"
				case "binding":
					result.reply.InstanceID = "adapter." + strings.Repeat("a", 64)
				}
				return result, nil
			}
			failed, err := m.External().Read(context.Background())
			if err != nil || failed.LastObservation == nil || !failed.Stale || failed.LastObservation.Value != 72.5 || failed.LastObservation.Unit != "degF" || !failed.LastObservation.Simulated || failed.LastObservation.SourceKind != "derived_cached_report" || !failed.LastObservation.ObservedAt.Equal(initial.LastObservation.ObservedAt) || source.calls.Load() != 1 {
				t.Fatal("rejected scoped data replaced, relabeled or refreshed history", err)
			}
			if mode == "replacement key" {
				if failed.Pairing != "identity_mismatch" || replacement.Counts() != replacementBefore {
					t.Fatal("replacement received a bearer before proving its key")
				}
			} else if failed.Pairing != "paired" || failed.LastCheck.Status != "failed" || server.Counts().Reads != 2 {
				t.Fatal("invalid payload changed peer identity instead of retaining a stale result")
			}
		})
	}
}
