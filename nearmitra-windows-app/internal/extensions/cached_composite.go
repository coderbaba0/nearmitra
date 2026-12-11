package extensions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"time"

	"nearmitra-windows-app/internal/resource"
)

const CachedCompositeProfileLimit = 4096

var (
	ErrCachedCompositeInvalid     = errors.New("invalid cached composite profile")
	ErrCachedCompositeDisabled    = errors.New("cached composite profile is disabled")
	ErrCachedCompositeUnavailable = errors.New("required saved simulated temperature is unavailable or changed")
)

// CachedCapabilityReader is a saved-state query port. Trusted host composition
// supplies the same-user Workspace snapshot reader; it must never start a
// provider, fetch a fresh reading, or widen the source's existing permission.
type CachedCapabilityReader func(context.Context) ([]CapabilityView, error)

// ParseCachedCompositeProfile accepts only the installed, bounded graph schema.
// It shares the strict JSON lexer with HTTP profiles, not arbitrary mappings,
// executable code, remote registration or a second permission framework.
func ParseCachedCompositeProfile(data []byte) (resource.CompositeProfile, error) {
	if len(data) > CachedCompositeProfileLimit {
		return resource.CompositeProfile{}, ErrCachedCompositeInvalid
	}
	parsed, err := decodeHTTPJSON(data)
	object, ok := parsed.(map[string]any)
	if err != nil || !ok || len(object) != 6 {
		return resource.CompositeProfile{}, ErrCachedCompositeInvalid
	}
	allowed := map[string]bool{"schema_version": true, "id": true, "name": true, "enabled": true, "output": true, "nodes": true}
	for key := range object {
		if !allowed[key] {
			return resource.CompositeProfile{}, ErrCachedCompositeInvalid
		}
	}
	if _, ok := object["enabled"].(bool); !ok {
		return resource.CompositeProfile{}, ErrCachedCompositeInvalid
	}
	nodes, ok := object["nodes"].([]any)
	if !ok {
		return resource.CompositeProfile{}, ErrCachedCompositeInvalid
	}
	for _, node := range nodes {
		fields, ok := node.(map[string]any)
		if !ok || len(fields) != 3 {
			return resource.CompositeProfile{}, ErrCachedCompositeInvalid
		}
		for key := range fields {
			if key != "id" && key != "kind" && key != "inputs" {
				return resource.CompositeProfile{}, ErrCachedCompositeInvalid
			}
		}
		if _, ok := fields["inputs"].([]any); !ok {
			return resource.CompositeProfile{}, ErrCachedCompositeInvalid
		}
	}
	var profile resource.CompositeProfile
	if json.Unmarshal(data, &profile) != nil {
		return resource.CompositeProfile{}, ErrCachedCompositeInvalid
	}
	plan, err := resource.CompileComposite(profile)
	if errors.Is(err, resource.ErrCompositeDisabled) {
		// Compilation validates the entire graph before its enabled gate.
		// Keep a valid disabled file as a declaration, never an executable plan.
		return profile, nil
	}
	if err != nil {
		return resource.CompositeProfile{}, ErrCachedCompositeInvalid
	}
	return plan.Profile(), nil
}

type cachedCompositeProvider struct {
	plan   *resource.CompositePlan
	reader CachedCapabilityReader
	now    func() time.Time
}

// NewCachedCompositeAdapter freezes an installed processor graph and performs
// no snapshot read. Nil reader supports metadata-only desktop registration;
// trying to execute such a definition fails explicitly without any I/O.
func NewCachedCompositeAdapter(profile resource.CompositeProfile, reader CachedCapabilityReader) (AdapterDefinition, error) {
	plan, err := resource.CompileComposite(profile)
	if errors.Is(err, resource.ErrCompositeDisabled) {
		return AdapterDefinition{}, ErrCachedCompositeDisabled
	}
	if err != nil {
		return AdapterDefinition{}, ErrCachedCompositeInvalid
	}
	canonical := plan.Profile()
	if !canonical.Enabled {
		return AdapterDefinition{}, ErrCachedCompositeDisabled
	}
	data, err := json.Marshal(canonical)
	if err != nil || len(data) > CachedCompositeProfileLimit {
		return AdapterDefinition{}, ErrCachedCompositeInvalid
	}
	digest := sha256.Sum256(data)
	scope := hex.EncodeToString(digest[:])
	manifest := Manifest{
		SchemaVersion: 1, ID: "nearmitra.cached-composite." + canonical.ID,
		Name: canonical.Name, Version: "1.0.0", Category: "software_adapter",
		SupportedHosts:       []string{"windows"},
		Capabilities:         []Capability{{OperationID: "composite.cached." + canonical.ID + "." + scope + ".read", Name: "Read derived saved temperature", Access: "read", ValueType: "number", Unit: plan.Unit(), Simulated: true}},
		RequestedPermissions: []string{SensorReadPermission},
	}
	registration := adapterRegistration{manifest: manifest, instancePrefix: "adapter.", sourceSuffix: "." + canonical.ID + "." + scope, sourceKind: "derived_cached_report", cachedInput: true}
	if _, err := newAdapterCatalog([]adapterRegistration{registration}); err != nil {
		return AdapterDefinition{}, ErrCachedCompositeInvalid
	}
	return AdapterDefinition{Manifest: resource.CloneExtensionManifest(manifest), Provider: &cachedCompositeProvider{plan: plan, reader: reader, now: time.Now}, registration: &registration}, nil
}

// SelectCachedCompositeInput accepts exactly the existing bundled simulated
// temperature observation. Names/routes are declarations, not authentication.
// An ambiguous or malformed row for this source fails closed; no other saved
// observation can substitute for it or inherit its permission.
func SelectCachedCompositeInput(caps []CapabilityView, now time.Time) (*Observation, bool) {
	if now.IsZero() || len(caps) > 32 {
		return nil, false
	}
	var selected *Observation
	for _, cap := range caps {
		if cap.ExtensionID != SimulatorID && cap.OperationID != TemperatureReadID {
			continue
		}
		o := cap.LastObservation
		if selected != nil || cap.ExtensionID != SimulatorID || cap.OperationID != TemperatureReadID || cap.Owner != "simulator" || cap.Consumer != "windows" || cap.Access != "read" || cap.ValueType != "number" || cap.Unit != "degC" || !cap.Simulated || cap.Device.ID != deviceID || !cap.Device.Simulated || cap.Route.Kind != "in_process" || cap.Route.ID != "builtin:sample-device" || cap.GrantedPermission != SensorReadPermission || cap.Readiness != "available" || cap.Stale || o == nil {
			return nil, false
		}
		if o.ExtensionID != SimulatorID || o.OperationID != TemperatureReadID || o.DeviceID != deviceID || o.SourceID != sourceID || o.ValueType != "number" || o.Unit != "degC" || !o.Simulated || o.Job != nil || o.SourceKind != "" || math.IsNaN(o.Value) || math.IsInf(o.Value, 0) || o.ObservedAt.IsZero() || now.Sub(o.ObservedAt) >= time.Minute || o.ObservedAt.After(now) {
			return nil, false
		}
		selected = resource.CloneObservation(o)
	}
	return selected, selected != nil
}

func (p *cachedCompositeProvider) snapshot(parent context.Context) ([]CapabilityView, error) {
	ctx, cancel := context.WithTimeout(parent, time.Second)
	defer cancel()
	caps, err := p.reader(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, ErrCachedCompositeUnavailable
	}
	return caps, nil
}

func (p *cachedCompositeProvider) Read(ctx context.Context) (AdapterValue, error) {
	value, _, err := p.ReadCached(ctx)
	return value, err
}

// ReadCached is used only by the installed cached-input registration. The
// original timestamp crosses the private worker seam; it is never refreshed to
// the adapter's processing time. Two saved queries guard source invalidation.
func (p *cachedCompositeProvider) ReadCached(ctx context.Context) (AdapterValue, time.Time, error) {
	if ctx == nil {
		return AdapterValue{}, time.Time{}, ErrCachedCompositeUnavailable
	}
	if err := ctx.Err(); err != nil {
		return AdapterValue{}, time.Time{}, err
	}
	if p.reader == nil || p.plan == nil {
		return AdapterValue{}, time.Time{}, ErrCachedCompositeUnavailable
	}
	caps, err := p.snapshot(ctx)
	if err != nil {
		return AdapterValue{}, time.Time{}, err
	}
	input, ok := SelectCachedCompositeInput(caps, p.now())
	if !ok {
		return AdapterValue{}, time.Time{}, ErrCachedCompositeUnavailable
	}
	result, err := p.plan.Evaluate(input.Value, input.Unit, input.ObservedAt, p.now())
	if err != nil {
		return AdapterValue{}, time.Time{}, ErrCachedCompositeUnavailable
	}
	caps, err = p.snapshot(ctx)
	if err != nil {
		return AdapterValue{}, time.Time{}, err
	}
	current, ok := SelectCachedCompositeInput(caps, p.now())
	if !ok || current.ExtensionID != input.ExtensionID || current.OperationID != input.OperationID || current.DeviceID != input.DeviceID || current.SourceID != input.SourceID || current.Value != input.Value || !current.ObservedAt.Equal(input.ObservedAt) {
		return AdapterValue{}, time.Time{}, ErrCachedCompositeUnavailable
	}
	if err := ctx.Err(); err != nil {
		return AdapterValue{}, time.Time{}, err
	}
	value := result.Value
	return AdapterValue{Number: &value}, result.ObservedAt, nil
}
