//go:build windows

package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nearmitra-windows-app/internal/resource"
)

func cachedCompositeFixture() resource.CompositeProfile {
	return resource.CompositeProfile{SchemaVersion: 1, ID: "saved-fahrenheit", Name: "Saved simulated temperature in Fahrenheit", Enabled: true, Output: "converted", Nodes: []resource.CompositeNode{
		{ID: "source", Kind: "saved_temperature", Inputs: []string{}},
		{ID: "converted", Kind: "celsius_to_fahrenheit", Inputs: []string{"source"}},
	}}
}

func cachedCompositeJSON(t *testing.T, profile resource.CompositeProfile) []byte {
	t.Helper()
	data, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func cachedCompositeInput(value float64, at time.Time) []CapabilityView {
	return []CapabilityView{{Capability: Capability{OperationID: TemperatureReadID, Name: "Read simulated temperature", Access: "read", ValueType: "number", Unit: "degC", Simulated: true},
		ExtensionID: SimulatorID, Owner: "simulator", Consumer: "windows", Device: DeviceIdentity{ID: deviceID, Simulated: true}, Route: Route{Kind: "in_process", ID: "builtin:sample-device"}, Connected: "connected", Readiness: "available", GrantedPermission: SensorReadPermission,
		LastObservation: &Observation{ExtensionID: SimulatorID, OperationID: TemperatureReadID, DeviceID: deviceID, SourceID: sourceID, ValueType: "number", Value: value, Unit: "degC", ObservedAt: at, Simulated: true}}}
}

func cachedCompositeDefinition(t *testing.T, reader CachedCapabilityReader, now time.Time) AdapterDefinition {
	t.Helper()
	definition, err := NewCachedCompositeAdapter(cachedCompositeFixture(), reader)
	if err != nil {
		t.Fatal("installed cached profile was not registered", err)
	}
	definition.Provider.(*cachedCompositeProvider).now = func() time.Time { return now }
	return definition
}

func TestCachedCompositeParserIsBoundedExactAndDataOnly(t *testing.T) {
	valid := cachedCompositeJSON(t, cachedCompositeFixture())
	profile, err := ParseCachedCompositeProfile(valid)
	if err != nil || !profile.Enabled || profile.Nodes[0].Kind != "saved_temperature" {
		t.Fatal("compatible local profile rejected", err)
	}
	bounded := append(bytes.Clone(valid), bytes.Repeat([]byte{' '}, CachedCompositeProfileLimit-len(valid))...)
	if _, err := ParseCachedCompositeProfile(bounded); err != nil {
		t.Fatal("exact supported byte ceiling rejected a valid declaration")
	}
	for name, data := range map[string][]byte{
		"trailing":            append(bytes.Clone(valid), []byte(` {}`)...),
		"duplicate top":       bytes.Replace(valid, []byte(`"enabled":true`), []byte(`"enabled":true,"enabled":false`), 1),
		"escaped duplicate":   bytes.Replace(valid, []byte(`"enabled":true`), []byte(`"enabled":true,"\u0065nabled":false`), 1),
		"case alias":          bytes.Replace(valid, []byte(`"schema_version"`), []byte(`"Schema_Version"`), 1),
		"unknown top":         bytes.Replace(valid, []byte(`"enabled":true`), []byte(`"enabled":true,"endpoint":"http://127.0.0.1/private"`), 1),
		"missing enabled":     bytes.Replace(valid, []byte(`"enabled":true,`), nil, 1),
		"null nodes":          bytes.Replace(valid, valid[bytes.Index(valid, []byte(`"nodes":`)):], []byte(`"nodes":null}`), 1),
		"unknown node":        bytes.Replace(valid, []byte(`"kind":"saved_temperature"`), []byte(`"kind":"saved_temperature","command":"run"`), 1),
		"node alias":          bytes.Replace(valid, []byte(`"kind":"saved_temperature"`), []byte(`"Kind":"saved_temperature"`), 1),
		"node duplicate":      bytes.Replace(valid, []byte(`"kind":"saved_temperature"`), []byte(`"kind":"saved_temperature","kind":"identity"`), 1),
		"node null inputs":    bytes.Replace(valid, []byte(`"inputs":[]`), []byte(`"inputs":null`), 1),
		"node missing inputs": bytes.Replace(valid, []byte(`,"inputs":[]`), nil, 1),
		"remote source":       bytes.Replace(valid, []byte(`saved_temperature`), []byte(`remote_temperature`), 1),
		"unsupported version": bytes.Replace(valid, []byte(`"schema_version":1`), []byte(`"schema_version":2`), 1),
		"invalid UTF8":        bytes.Replace(valid, []byte("Saved simulated temperature in Fahrenheit"), []byte{0xff}, 1),
		"oversize":            bytes.Repeat([]byte{' '}, CachedCompositeProfileLimit+1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseCachedCompositeProfile(data); !errors.Is(err, ErrCachedCompositeInvalid) || strings.Contains(err.Error(), "private") {
				t.Fatal("invalid profile did not return a static validation failure")
			}
		})
	}
	disabled := cachedCompositeFixture()
	disabled.Enabled = false
	if p, err := ParseCachedCompositeProfile(cachedCompositeJSON(t, disabled)); err != nil || p.Enabled {
		t.Fatal("valid disabled declaration could not be reviewed without execution")
	}
}

func TestCachedCompositeConstructionDoesNotQueryAndFreezesScope(t *testing.T) {
	var reads atomic.Int32
	reader := CachedCapabilityReader(func(context.Context) ([]CapabilityView, error) { reads.Add(1); return nil, nil })
	profile := cachedCompositeFixture()
	first, err := NewCachedCompositeAdapter(profile, reader)
	if err != nil {
		t.Fatal(err)
	}
	profile.Nodes[1].Kind = "identity"
	second, err := NewCachedCompositeAdapter(profile, reader)
	if err != nil {
		t.Fatal(err)
	}
	if reads.Load() != 0 || first.Manifest.ID != "nearmitra.cached-composite.saved-fahrenheit" || first.Manifest.Capabilities[0].Unit != "degF" || !first.Manifest.Capabilities[0].Simulated || first.Manifest.RequestedPermissions[0] != SensorReadPermission || first.registration.sourceKind != "derived_cached_report" || !first.registration.cachedInput || first.Manifest.Capabilities[0].OperationID == second.Manifest.Capabilities[0].OperationID || first.registration.sourceSuffix == second.registration.sourceSuffix {
		t.Fatal("construction queried the source, lost provenance or aliased changed configuration")
	}
	profile.Enabled = false
	if _, err := NewCachedCompositeAdapter(profile, reader); !errors.Is(err, ErrCachedCompositeDisabled) || reads.Load() != 0 {
		t.Fatal("disabled registration queried or enabled its dependency")
	}
	metadataOnly, err := NewCachedCompositeAdapter(cachedCompositeFixture(), nil)
	if err != nil {
		t.Fatal(err)
	}
	value, err := metadataOnly.Provider.Read(context.Background())
	if !errors.Is(err, ErrCachedCompositeUnavailable) || value.Number != nil || value.Job != nil {
		t.Fatal("metadata-only definition invented an executable source")
	}
	for _, kind := range []string{"cycle", "wrong unit", "unknown processor", "duplicate node", "missing output", "invalid disabled"} {
		invalid := cachedCompositeFixture()
		switch kind {
		case "cycle":
			invalid.Nodes[1].Inputs = []string{"converted"}
		case "wrong unit":
			invalid.Nodes[1].Kind = "fahrenheit_to_celsius"
		case "unknown processor":
			invalid.Nodes[1].Kind = "run_expression"
		case "duplicate node":
			invalid.Nodes[1].ID = "source"
		case "missing output":
			invalid.Output = "missing"
		case "invalid disabled":
			invalid.Enabled = false
			invalid.Nodes[1].Kind = "run_expression"
		}
		if _, err := NewCachedCompositeAdapter(invalid, reader); !errors.Is(err, ErrCachedCompositeInvalid) || reads.Load() != 0 {
			t.Fatal("invalid graph queried or granted its dependency", kind)
		}
	}
}

func TestCachedCompositeConvertsZeroUsingTwoSavedQueriesAndPreservesSourceAge(t *testing.T) {
	now := time.Now().UTC()
	for _, value := range []float64{0, 22.5} {
		var reads atomic.Int32
		at := now.Add(-45 * time.Second)
		definition := cachedCompositeDefinition(t, func(ctx context.Context) ([]CapabilityView, error) {
			reads.Add(1)
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > time.Second {
				t.Error("saved query did not receive a bounded child context")
			}
			return cachedCompositeInput(value, at), nil
		}, now)
		observed, sourceAt, err := definition.Provider.(*cachedCompositeProvider).ReadCached(context.Background())
		if err != nil || observed.Number == nil || *observed.Number != value*9/5+32 || observed.Job != nil || !sourceAt.Equal(at) || reads.Load() != 2 {
			t.Fatal("conversion made a fresh read, lost zero or refreshed the source timestamp", err)
		}
	}
}

func TestCachedCompositeInputSelectionRequiresExactSavedPermissionAndProvenance(t *testing.T) {
	now := time.Now().UTC()
	for name, mutate := range map[string]func(*CapabilityView){
		"extension":                  func(c *CapabilityView) { c.ExtensionID = ExternalSimulatorID },
		"operation":                  func(c *CapabilityView) { c.OperationID = ExternalTemperatureID },
		"owner":                      func(c *CapabilityView) { c.Owner = "external_adapter" },
		"consumer":                   func(c *CapabilityView) { c.Consumer = "other" },
		"permission":                 func(c *CapabilityView) { c.GrantedPermission = JobReadPermission },
		"readiness":                  func(c *CapabilityView) { c.Readiness = "unknown" },
		"stale":                      func(c *CapabilityView) { c.Stale = true },
		"capability simulation":      func(c *CapabilityView) { c.Simulated = false },
		"device simulation":          func(c *CapabilityView) { c.Device.Simulated = false },
		"device identity":            func(c *CapabilityView) { c.Device.ID = "same-name-replacement" },
		"route":                      func(c *CapabilityView) { c.Route.Kind = "authenticated_https" },
		"source kind":                func(c *CapabilityView) { c.LastObservation.SourceKind = "derived_cached_report" },
		"source identity":            func(c *CapabilityView) { c.LastObservation.SourceID += ".replacement" },
		"observation identity":       func(c *CapabilityView) { c.LastObservation.DeviceID += "-replacement" },
		"observation scope":          func(c *CapabilityView) { c.LastObservation.OperationID = ExternalTemperatureID },
		"observation simulation":     func(c *CapabilityView) { c.LastObservation.Simulated = false },
		"unit":                       func(c *CapabilityView) { c.LastObservation.Unit = "degF" },
		"job":                        func(c *CapabilityView) { c.LastObservation.Job = &JobStatus{} },
		"not a number":               func(c *CapabilityView) { c.LastObservation.Value = math.NaN() },
		"infinity":                   func(c *CapabilityView) { c.LastObservation.Value = math.Inf(1) },
		"old":                        func(c *CapabilityView) { c.LastObservation.ObservedAt = now.Add(-61 * time.Second) },
		"expired exactly 60 seconds": func(c *CapabilityView) { c.LastObservation.ObservedAt = now.Add(-time.Minute) },
		"future":                     func(c *CapabilityView) { c.LastObservation.ObservedAt = now.Add(6 * time.Second) },
		"minimum_future":             func(c *CapabilityView) { c.LastObservation.ObservedAt = now.Add(time.Nanosecond) },
		"absent":                     func(c *CapabilityView) { c.LastObservation = nil },
	} {
		t.Run(name, func(t *testing.T) {
			caps := cachedCompositeInput(22.5, now)
			mutate(&caps[0])
			if selected, ok := SelectCachedCompositeInput(caps, now); ok || selected != nil {
				t.Fatal("another source or unsupported permission was silently substituted")
			}
		})
	}
	caps := cachedCompositeInput(0, now)
	if input, ok := SelectCachedCompositeInput(caps, now); !ok || input.Value != 0 {
		t.Fatal("valid saved zero rejected")
	} else {
		input.Value = 5
	}
	if caps[0].LastObservation.Value != 0 {
		t.Fatal("selection returned the owner's mutable observation")
	}
	if _, ok := SelectCachedCompositeInput(append(caps, caps[0]), now); ok {
		t.Fatal("ambiguous duplicate source selected")
	}
	if _, ok := SelectCachedCompositeInput(make([]CapabilityView, 33), now); ok {
		t.Fatal("unbounded capability list accepted")
	}
}

func TestCachedCompositeRevalidatesChangedOrDisabledInputWithoutFreshCalls(t *testing.T) {
	now := time.Now().UTC()
	for _, kind := range []string{"disabled", "changed value", "changed timestamp", "stale", "query error"} {
		t.Run(kind, func(t *testing.T) {
			var reads atomic.Int32
			definition := cachedCompositeDefinition(t, func(context.Context) ([]CapabilityView, error) {
				caps := cachedCompositeInput(22.5, now.Add(-20*time.Second))
				if reads.Add(1) == 2 {
					switch kind {
					case "disabled":
						return nil, nil
					case "changed value":
						caps[0].LastObservation.Value = 23
					case "changed timestamp":
						caps[0].LastObservation.ObservedAt = now
					case "stale":
						caps[0].Stale = true
					case "query error":
						return nil, errors.New("PRIVATE_LOCAL_IPC_DIAGNOSTIC")
					}
				}
				return caps, nil
			}, now)
			value, at, err := definition.Provider.(*cachedCompositeProvider).ReadCached(context.Background())
			if !errors.Is(err, ErrCachedCompositeUnavailable) || value.Number != nil || !at.IsZero() || reads.Load() != 2 || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("invalidation accepted a derived reading or leaked a private error")
			}
		})
	}
}

func TestCachedCompositeCancellationAndDeadlineDoNotPublishValues(t *testing.T) {
	now := time.Now().UTC()
	var reads atomic.Int32
	definition := cachedCompositeDefinition(t, func(ctx context.Context) ([]CapabilityView, error) {
		reads.Add(1)
		<-ctx.Done()
		return cachedCompositeInput(22.5, now), nil
	}, now)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if value, err := definition.Provider.Read(ctx); !errors.Is(err, context.Canceled) || value.Number != nil || reads.Load() != 0 {
		t.Fatal("cancelled request started a saved query")
	}
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if value, err := definition.Provider.Read(ctx); !errors.Is(err, context.DeadlineExceeded) || value.Number != nil || reads.Load() != 1 {
		t.Fatal("deadline returned a derived value")
	}
	var cancelSecond context.CancelFunc
	ctx, cancelSecond = context.WithCancel(context.Background())
	definition = cachedCompositeDefinition(t, func(context.Context) ([]CapabilityView, error) {
		if reads.Add(1) == 3 {
			cancelSecond()
		}
		return cachedCompositeInput(22.5, now), nil
	}, now)
	defer cancelSecond()
	if value, err := definition.Provider.Read(ctx); !errors.Is(err, context.Canceled) || value.Number != nil {
		t.Fatal("cancelled second query published an already calculated value")
	}
}

func TestCachedCompositeFileFactoryUsesOneBoundedLocalFileWithoutQueries(t *testing.T) {
	var reads atomic.Int32
	reader := CachedCapabilityReader(func(context.Context) ([]CapabilityView, error) { reads.Add(1); return nil, nil })
	file := filepath.Join(t.TempDir(), "composite.json")
	if err := os.WriteFile(file, cachedCompositeJSON(t, cachedCompositeFixture()), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCachedCompositeAdapterFile(file, reader); err != nil || reads.Load() != 0 {
		t.Fatal("local file loading queried a source", err)
	}
	if err := os.WriteFile(file, bytes.Repeat([]byte{' '}, CachedCompositeProfileLimit+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewCachedCompositeAdapterFile(file, reader); !errors.Is(err, ErrCachedCompositeInvalid) || reads.Load() != 0 {
		t.Fatal("oversized local declaration was accepted")
	}
}
