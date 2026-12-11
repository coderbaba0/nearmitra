package resource

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func compositeProfileFixture() CompositeProfile {
	return CompositeProfile{SchemaVersion: 1, ID: "saved-temperature-fahrenheit", Name: "Saved simulated temperature", Enabled: true, Output: "fahrenheit", Nodes: []CompositeNode{
		{ID: "source", Kind: "saved_temperature"},
		{ID: "fahrenheit", Kind: "celsius_to_fahrenheit", Inputs: []string{"source"}},
	}}
}

func compileCompositeFixture(t *testing.T, profile CompositeProfile) *CompositePlan {
	t.Helper()
	plan, err := CompileComposite(profile)
	if err != nil || plan == nil {
		t.Fatal("valid bounded composite rejected", err)
	}
	return plan
}

func TestCompositeConversionPreservesOriginalObservation(t *testing.T) {
	plan := compileCompositeFixture(t, compositeProfileFixture())
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	observed := now.Add(-20 * time.Second)
	for _, tc := range []struct{ input, want float64 }{{22.5, 72.5}, {0, 32}, {-40, -40}} {
		result, err := plan.Evaluate(tc.input, "degC", observed, now)
		if err != nil || result.Value != tc.want || result.Unit != "degF" || plan.Unit() != "degF" || result.ObservedAt != observed {
			t.Fatal("conversion lost zero, units or the saved source timestamp", err)
		}
		if result.ObservedAt == now {
			t.Fatal("evaluation renewed the source observation")
		}
	}
}

func TestCompositeDiamondMemoizesOneSourceAndAllProcessors(t *testing.T) {
	profile := compositeProfileFixture()
	profile.Output = "mean"
	profile.Nodes = []CompositeNode{
		{ID: "mean", Kind: "mean", Inputs: []string{"left", "right-f"}},
		{ID: "left", Kind: "celsius_to_fahrenheit", Inputs: []string{"source"}},
		{ID: "right-f", Kind: "celsius_to_fahrenheit", Inputs: []string{"right"}},
		{ID: "right", Kind: "identity", Inputs: []string{"source"}},
		{ID: "source", Kind: "saved_temperature"},
	}
	plan := compileCompositeFixture(t, profile)
	sources := 0
	for i, instruction := range plan.instructions {
		if instruction.kind == "saved_temperature" {
			sources++
			continue
		}
		if instruction.inputs[0] >= i || instruction.kind == "mean" && instruction.inputs[1] >= i {
			t.Fatal("compiled instruction precedes its dependency")
		}
	}
	if sources != 1 || len(plan.instructions) != len(profile.Nodes) {
		t.Fatal("shared dependency was duplicated by compilation")
	}
	at := time.Unix(1800000000, 0)
	result, err := plan.Evaluate(22.5, "degC", at, at)
	if err != nil || result.Value != 72.5 || result.Unit != "degF" {
		t.Fatal("diamond produced a different conversion", err)
	}
	// The original declaration order is retained for local canonical hashing;
	// execution is separately compiled into a bounded topological order.
	if plan.Profile().Nodes[0].ID != "mean" {
		t.Fatal("compilation silently reordered operator declarations")
	}
}

func TestCompositeRejectsInvalidSchemaGraphAndUnitMappings(t *testing.T) {
	for _, kind := range []string{
		"version", "profile id", "long profile id", "blank name", "long name", "control name", "unicode control name", "invalid utf8 name", "output absent", "output is source", "one node", "too many nodes", "duplicate node", "invalid node id", "long node id", "unknown kind", "missing input", "source input", "second source", "identity arity", "mean arity", "mean duplicate input", "self cycle", "cycle", "unreachable", "celsius mapping", "fahrenheit mapping", "mean units", "too many edges",
	} {
		t.Run(kind, func(t *testing.T) {
			p := compositeProfileFixture()
			switch kind {
			case "version":
				p.SchemaVersion = 2
			case "profile id":
				p.ID = "UPPERCASE"
			case "long profile id":
				p.ID = strings.Repeat("a", 33)
			case "blank name":
				p.Name = " \t "
			case "long name":
				p.Name = strings.Repeat("a", 129)
			case "control name":
				p.Name = "private\nname"
			case "unicode control name":
				p.Name = "private\u0085name"
			case "invalid utf8 name":
				p.Name = string([]byte{'a', 0xff})
			case "output absent":
				p.Output = "missing"
			case "output is source":
				p.Output = "source"
			case "one node":
				p.Nodes = p.Nodes[:1]
			case "too many nodes":
				for i := 0; i < compositeMaxNodes; i++ {
					p.Nodes = append(p.Nodes, CompositeNode{ID: "node" + strings.Repeat("x", i), Kind: "identity", Inputs: []string{"source"}})
				}
			case "duplicate node":
				p.Nodes[1].ID = "source"
			case "invalid node id":
				p.Nodes[0].ID = "Private.Source"
			case "long node id":
				p.Nodes[0].ID = strings.Repeat("a", 33)
			case "unknown kind":
				p.Nodes[1].Kind = "eval"
			case "missing input":
				p.Nodes[1].Inputs = []string{"missing"}
			case "source input":
				p.Nodes[0].Inputs = []string{"fahrenheit"}
			case "second source":
				p.Nodes = append(p.Nodes, CompositeNode{ID: "another", Kind: "saved_temperature"})
			case "identity arity":
				p.Nodes[1].Kind = "identity"
				p.Nodes[1].Inputs = nil
			case "mean arity":
				p.Nodes[1].Kind = "mean"
			case "mean duplicate input":
				p.Nodes[1].Kind = "mean"
				p.Nodes[1].Inputs = []string{"source", "source"}
			case "self cycle":
				p.Nodes[1].Inputs = []string{"fahrenheit"}
			case "cycle":
				p.Nodes[1].Inputs = []string{"loop"}
				p.Nodes = append(p.Nodes, CompositeNode{ID: "loop", Kind: "identity", Inputs: []string{"fahrenheit"}})
			case "unreachable":
				p.Nodes = append(p.Nodes, CompositeNode{ID: "unused", Kind: "identity", Inputs: []string{"source"}})
			case "celsius mapping":
				p.Nodes = append(p.Nodes, CompositeNode{ID: "again", Kind: "celsius_to_fahrenheit", Inputs: []string{"fahrenheit"}})
				p.Output = "again"
			case "fahrenheit mapping":
				p.Nodes[1].Kind = "fahrenheit_to_celsius"
			case "mean units":
				p.Nodes = append(p.Nodes, CompositeNode{ID: "mean", Kind: "mean", Inputs: []string{"source", "fahrenheit"}})
				p.Output = "mean"
			case "too many edges":
				p.Nodes[1].Inputs = make([]string, compositeMaxEdges+1)
			}
			plan, err := CompileComposite(p)
			if plan != nil || !errors.Is(err, ErrCompositeInvalid) {
				t.Fatal("invalid profile acquired a plan or exposed a dynamic error", err)
			}
		})
	}
}

func TestCompositeDisabledAndInvalidPlansPerformNoEvaluation(t *testing.T) {
	p := compositeProfileFixture()
	p.Enabled = false
	if plan, err := CompileComposite(p); plan != nil || !errors.Is(err, ErrCompositeDisabled) {
		t.Fatal("disabled profile acquired an executable plan", err)
	}
	p.Nodes[1].Inputs = []string{"missing"}
	if _, err := CompileComposite(p); !errors.Is(err, ErrCompositeInvalid) {
		t.Fatal("disabled configuration bypassed structural validation", err)
	}
	for _, plan := range []*CompositePlan{nil, {}} {
		if plan.Unit() != "" || !reflect.DeepEqual(plan.Profile(), CompositeProfile{}) {
			t.Fatal("invalid plan exposed configured output metadata")
		}
		if result, err := plan.Evaluate(22.5, "degC", time.Now(), time.Now()); result != (CompositeResult{}) || !errors.Is(err, ErrCompositeInvalid) {
			t.Fatal("invalid plan produced an evaluation", err)
		}
	}
}

func TestCompositeAcceptsExactDeclarationBounds(t *testing.T) {
	p := compositeProfileFixture()
	p.ID, p.Name = strings.Repeat("a", 32), strings.Repeat("n", 128)
	p.Nodes = []CompositeNode{{ID: "source", Kind: "saved_temperature"}}
	previous := "source"
	for i := 1; i < compositeMaxNodes; i++ {
		id := "node" + strings.Repeat("x", i)
		p.Nodes = append(p.Nodes, CompositeNode{ID: id, Kind: "identity", Inputs: []string{previous}})
		previous = id
	}
	p.Output = previous
	plan := compileCompositeFixture(t, p)
	at := time.Unix(1800000000, 0)
	result, err := plan.Evaluate(22.5, "degC", at, at)
	if err != nil || result.Value != 22.5 || len(plan.instructions) != compositeMaxNodes {
		t.Fatal("exact bounded chain or declaration limits were rejected", err)
	}
}

func TestCompositeInputFreshnessFiniteNumbersAndFailedAfterSuccess(t *testing.T) {
	plan := compileCompositeFixture(t, compositeProfileFixture())
	now := time.Unix(1800000000, 0)
	first, err := plan.Evaluate(22.5, "degC", now.Add(-20*time.Second), now)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		value     float64
		unit      string
		at, now   time.Time
		available bool
	}{
		{name: "zero", value: 0, unit: "degC", at: now, now: now, available: true},
		{name: "nan", value: math.NaN(), unit: "degC", at: now, now: now},
		{name: "positive infinity", value: math.Inf(1), unit: "degC", at: now, now: now},
		{name: "negative infinity", value: math.Inf(-1), unit: "degC", at: now, now: now},
		{name: "wrong unit", value: 22.5, unit: "degF", at: now, now: now},
		{name: "missing unit", value: 22.5, at: now, now: now},
		{name: "missing source time", value: 22.5, unit: "degC", now: now},
		{name: "missing clock", value: 22.5, unit: "degC", at: now},
		{name: "stale", value: 22.5, unit: "degC", at: now.Add(-time.Minute - time.Nanosecond), now: now},
		{name: "future", value: 22.5, unit: "degC", at: now.Add(5*time.Second + time.Nanosecond), now: now},
		{name: "exact old boundary", value: 22.5, unit: "degC", at: now.Add(-time.Minute), now: now},
		{name: "exact now", value: 22.5, unit: "degC", at: now, now: now, available: true},
		{name: "minimum future", value: 22.5, unit: "degC", at: now.Add(time.Nanosecond), now: now},
		{name: "former remote clock allowance", value: 22.5, unit: "degC", at: now.Add(5 * time.Second), now: now},
		{name: "output overflow", value: math.MaxFloat64, unit: "degC", at: now, now: now},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := plan.Evaluate(tc.value, tc.unit, tc.at, tc.now)
			if tc.available {
				if err != nil || result.ObservedAt != tc.at || math.IsNaN(result.Value) || math.IsInf(result.Value, 0) {
					t.Fatal("valid boundary input was rejected or refreshed", err)
				}
			} else if !errors.Is(err, ErrCompositeInput) || result != (CompositeResult{}) {
				t.Fatal("invalid input reused an old result or returned nonstatic failure", err)
			}
		})
	}
	if first.Value != 72.5 || first.ObservedAt != now.Add(-20*time.Second) {
		t.Fatal("later evaluations mutated an earlier result")
	}
}

func TestCompositeMeanAndRoundTripAvoidFiniteOverflow(t *testing.T) {
	p := compositeProfileFixture()
	p.Output = "mean"
	p.Nodes = []CompositeNode{{ID: "source", Kind: "saved_temperature"}, {ID: "left", Kind: "identity", Inputs: []string{"source"}}, {ID: "right", Kind: "identity", Inputs: []string{"source"}}, {ID: "mean", Kind: "mean", Inputs: []string{"left", "right"}}}
	plan := compileCompositeFixture(t, p)
	at := time.Unix(1800000000, 0)
	for _, v := range []float64{math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, 0, 22.5} {
		result, err := plan.Evaluate(v, "degC", at, at)
		if err != nil || result.Value != v || result.Unit != "degC" {
			t.Fatal("mean overflowed or lost a representable finite input", err)
		}
	}
	p = compositeProfileFixture()
	p.Nodes = append(p.Nodes, CompositeNode{ID: "roundtrip", Kind: "fahrenheit_to_celsius", Inputs: []string{"fahrenheit"}})
	p.Output = "roundtrip"
	result, err := compileCompositeFixture(t, p).Evaluate(22.5, "degC", at, at)
	if err != nil || math.Abs(result.Value-22.5) > 1e-12 || result.Unit != "degC" || result.ObservedAt != at {
		t.Fatal("installed reverse conversion changed its unit or age", err)
	}
}

func TestCompositeProfileCopiesCanonicalizationAndDeterminism(t *testing.T) {
	p := compositeProfileFixture()
	p.Name = "Saved तापमान \ufffd"
	plan := compileCompositeFixture(t, p)
	first, _ := json.Marshal(plan.Profile())
	if !bytes.Contains(first, []byte(`"inputs":[]`)) || plan.Profile().Nodes[0].Inputs == nil {
		t.Fatal("nil source inputs were not normalized for canonical hashing")
	}
	p.Nodes[1].Inputs[0], p.Nodes[0].Kind = "missing", "eval"
	copy := plan.Profile()
	copy.Nodes[0].Inputs = append(copy.Nodes[0].Inputs, "unexpected")
	copy.Nodes[1].Inputs[0], copy.Nodes[1].Kind = "missing", "eval"
	second, _ := json.Marshal(plan.Profile())
	if !bytes.Equal(first, second) {
		t.Fatal("caller declaration copies modified the live plan")
	}
	var imported CompositeProfile
	if json.Unmarshal(first, &imported) != nil {
		t.Fatal("normalized profile was not JSON-compatible")
	}
	other := compileCompositeFixture(t, imported)
	third, _ := json.Marshal(other.Profile())
	if !bytes.Equal(first, third) {
		t.Fatal("normalized export/recompile changed canonical inputs")
	}
	at := time.Unix(1800000000, 0)
	for i := 0; i < 10; i++ {
		a, aErr := plan.Evaluate(22.5, "degC", at, at)
		b, bErr := other.Evaluate(22.5, "degC", at, at)
		if aErr != nil || bErr != nil || a != b {
			t.Fatal("the same immutable graph did not yield the same derived result")
		}
	}
}

func TestCompositePlanSupportsIndependentConcurrentEvaluations(t *testing.T) {
	plan := compileCompositeFixture(t, compositeProfileFixture())
	at := time.Unix(1800000000, 0)
	var workers sync.WaitGroup
	failures := make(chan bool, 8)
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for n := 0; n < 16; n++ {
				result, err := plan.Evaluate(22.5, "degC", at, at)
				copy := plan.Profile()
				copy.Nodes[1].Inputs[0] = "discarded-local-copy"
				if err != nil || result.Value != 72.5 || result.ObservedAt != at {
					failures <- true
					return
				}
			}
		}()
	}
	workers.Wait()
	close(failures)
	if len(failures) != 0 {
		t.Fatal("independent evaluations shared mutable result or profile state")
	}
}
