package resource

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"
	"testing"
	"time"
)

func TestSavedObservationRoundTripPreservesZeroAndStructuredAbsence(t *testing.T) {
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for _, observation := range []Observation{
		{ValueType: "number", Value: 0, Unit: "degC", ObservedAt: at, Simulated: true},
		{ValueType: "number", Value: -12.5, Unit: "degC", ObservedAt: at, Simulated: true},
		{ValueType: "job_status", Unit: "status", ObservedAt: at, Job: &JobStatus{JobID: "lab-1", Status: "completed", SourceTimestamp: at.Add(-time.Second)}, SourceKind: "operator_status_file"},
	} {
		data, err := json.Marshal(observation)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		if _, exists := fields["value"]; exists != (observation.ValueType == "number") {
			t.Fatal("numeric zero or structured absence changed", string(data))
		}
		var decoded Observation
		if err := json.Unmarshal(data, &decoded); err != nil || decoded.Value != observation.Value || !decoded.ObservedAt.Equal(at) {
			t.Fatal("typed observation round trip failed", decoded, err)
		}
		if observation.Job != nil && (decoded.Job == nil || *decoded.Job != *observation.Job) {
			t.Fatal("reported job identity/status/source time changed")
		}
	}
	if _, err := json.Marshal(Observation{ValueType: "number", Value: math.NaN()}); err == nil {
		t.Fatal("non-JSON number was silently normalized into a valid observation")
	}
}

func TestPortableResourceContractHasNoPlatformOrApplicationImports(t *testing.T) {
	set := token.NewFileSet()
	packages, err := parser.ParseDir(set, ".", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{"encoding/json": true, "time": true, "context": true, "regexp": true, "math": true, "errors": true, "sync": true, "net": true, "strings": true}
	for _, p := range packages {
		for name, file := range p.Files {
			// Keep the assertion about the production seam; test tooling is not
			// a runtime dependency. New domain dependencies need explicit review.
			if len(name) >= 8 && name[len(name)-8:] == "_test.go" {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if item, ok := n.(*ast.ImportSpec); ok {
					path, _ := strconv.Unquote(item.Path.Value)
					if !allowed[path] {
						t.Errorf("portable saved-resource contract imports %q", path)
					}
				}
				return true
			})
		}
	}
}
