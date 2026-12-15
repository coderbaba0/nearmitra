package resource

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
)

const compositeMaxNodes, compositeMaxEdges = 8, 16

var (
	ErrCompositeInvalid  = errors.New("invalid composite profile: check version, identifiers, dependencies, units and limits")
	ErrCompositeDisabled = errors.New("composite profile is disabled")
	ErrCompositeInput    = errors.New("saved composite input is unavailable, stale or invalid")
)

// CompositeProfile declares a bounded installed processor graph. It contains
// no endpoint, executable expression, provider handle, identity or permission.
// Compilation/evaluation performs no I/O and grants no authority to its source.
type CompositeProfile struct {
	SchemaVersion int             `json:"schema_version"`
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Enabled       bool            `json:"enabled"`
	Output        string          `json:"output"`
	Nodes         []CompositeNode `json:"nodes"`
}

type CompositeNode struct {
	ID     string   `json:"id"`
	Kind   string   `json:"kind"`
	Inputs []string `json:"inputs"`
}

type compositeInstruction struct {
	kind   string
	inputs [2]int
}

// CompositePlan is immutable compiled metadata. Each instruction is evaluated
// once in topological order, including a shared source in a diamond graph.
type CompositePlan struct {
	profile      CompositeProfile
	instructions []compositeInstruction
	unit         string
}

type CompositeResult struct {
	Value      float64   `json:"value"`
	Unit       string    `json:"unit"`
	ObservedAt time.Time `json:"observed_at"`
}

func validCompositeID(id string) bool {
	return len(id) <= 32 && ValidExtensionIdentifier(id)
}

func validCompositeName(name string) bool {
	if len(name) > 128 || strings.TrimSpace(name) == "" {
		return false
	}
	// A bounded JSON string round trip detects invalid UTF-8 without expanding
	// the portable contract's approved imports: invalid bytes are replaced by
	// encoding/json and therefore cannot round trip to the original string.
	encoded, err := json.Marshal(name)
	var roundTrip string
	if err != nil || json.Unmarshal(encoded, &roundTrip) != nil || roundTrip != name {
		return false
	}
	for _, r := range name {
		if r <= 0x1f || r >= 0x7f && r <= 0x9f {
			return false
		}
	}
	return true
}

func cloneCompositeProfile(profile CompositeProfile) CompositeProfile {
	nodes := make([]CompositeNode, len(profile.Nodes))
	for i, node := range profile.Nodes {
		nodes[i] = node
		// Canonical local configuration uses [] for source inputs, including a
		// nil Go slice. All declarations are detached from their caller.
		nodes[i].Inputs = append([]string{}, node.Inputs...)
	}
	profile.Nodes = nodes
	return profile
}

// CompileComposite accepts exactly one saved Celsius source and at least one
// installed processor. Invalid/unreachable graphs and incompatible units are
// rejected before any caller can use the plan to obtain a source observation.
func CompileComposite(profile CompositeProfile) (*CompositePlan, error) {
	if profile.SchemaVersion != 1 || !validCompositeID(profile.ID) || !validCompositeName(profile.Name) || !validCompositeID(profile.Output) || len(profile.Nodes) < 2 || len(profile.Nodes) > compositeMaxNodes {
		return nil, ErrCompositeInvalid
	}
	byID := make(map[string]int, len(profile.Nodes))
	sources, edges := 0, 0
	for i, node := range profile.Nodes {
		if !validCompositeID(node.ID) {
			return nil, ErrCompositeInvalid
		}
		if _, duplicate := byID[node.ID]; duplicate {
			return nil, ErrCompositeInvalid
		}
		byID[node.ID] = i
		edges += len(node.Inputs)
		if edges > compositeMaxEdges {
			return nil, ErrCompositeInvalid
		}
		switch node.Kind {
		case "saved_temperature":
			sources++
			if len(node.Inputs) != 0 {
				return nil, ErrCompositeInvalid
			}
		case "identity", "celsius_to_fahrenheit", "fahrenheit_to_celsius":
			if len(node.Inputs) != 1 {
				return nil, ErrCompositeInvalid
			}
		case "mean":
			if len(node.Inputs) != 2 || node.Inputs[0] == node.Inputs[1] {
				return nil, ErrCompositeInvalid
			}
		default:
			return nil, ErrCompositeInvalid
		}
	}
	output, present := byID[profile.Output]
	if !present || sources != 1 || profile.Nodes[output].Kind == "saved_temperature" {
		return nil, ErrCompositeInvalid
	}
	for _, node := range profile.Nodes {
		for _, input := range node.Inputs {
			if _, found := byID[input]; !found {
				return nil, ErrCompositeInvalid
			}
		}
	}
	marks, order := make([]uint8, len(profile.Nodes)), make([]int, 0, len(profile.Nodes))
	var visit func(int) bool
	visit = func(i int) bool {
		if marks[i] == 1 {
			return false
		}
		if marks[i] == 2 {
			return true
		}
		marks[i] = 1
		for _, input := range profile.Nodes[i].Inputs {
			if !visit(byID[input]) {
				return false
			}
		}
		marks[i] = 2
		order = append(order, i)
		return true
	}
	if !visit(output) || len(order) != len(profile.Nodes) {
		return nil, ErrCompositeInvalid
	}
	units, compiledIndexes := make([]string, len(profile.Nodes)), make([]int, len(profile.Nodes))
	instructions := make([]compositeInstruction, 0, len(profile.Nodes))
	for _, index := range order {
		node := profile.Nodes[index]
		instruction := compositeInstruction{kind: node.Kind}
		for i, input := range node.Inputs {
			instruction.inputs[i] = compiledIndexes[byID[input]]
		}
		unit := "degC"
		if len(node.Inputs) != 0 {
			unit = units[byID[node.Inputs[0]]]
		}
		switch node.Kind {
		case "celsius_to_fahrenheit":
			if unit != "degC" {
				return nil, ErrCompositeInvalid
			}
			unit = "degF"
		case "fahrenheit_to_celsius":
			if unit != "degF" {
				return nil, ErrCompositeInvalid
			}
			unit = "degC"
		case "mean":
			if unit != units[byID[node.Inputs[1]]] {
				return nil, ErrCompositeInvalid
			}
		}
		units[index], compiledIndexes[index] = unit, len(instructions)
		instructions = append(instructions, instruction)
	}
	if !profile.Enabled {
		return nil, ErrCompositeDisabled
	}
	return &CompositePlan{profile: cloneCompositeProfile(profile), instructions: instructions, unit: units[output]}, nil
}

// Profile returns normalized detached declarations for deterministic local
// hashing. It does not expose the plan's mutable storage to an adapter.
func (p *CompositePlan) Profile() CompositeProfile {
	if p == nil || len(p.instructions) == 0 {
		return CompositeProfile{}
	}
	return cloneCompositeProfile(p.profile)
}

func (p *CompositePlan) Unit() string {
	if p == nil {
		return ""
	}
	return p.unit
}

// Evaluate consumes one already saved source value. It does not fetch or renew
// that observation, and preserves its original timestamp in the result. The
// source is on this same PC: future timestamps cannot establish freshness.
// The adapter must independently authorize/select an enabled, simulated source.
func (p *CompositePlan) Evaluate(value float64, unit string, observedAt, now time.Time) (CompositeResult, error) {
	if p == nil || len(p.instructions) < 2 || len(p.instructions) > compositeMaxNodes || p.unit == "" {
		return CompositeResult{}, ErrCompositeInvalid
	}
	if unit != "degC" || math.IsNaN(value) || math.IsInf(value, 0) || observedAt.IsZero() || now.IsZero() || now.Sub(observedAt) >= time.Minute || observedAt.After(now) {
		return CompositeResult{}, ErrCompositeInput
	}
	var values [compositeMaxNodes]float64
	for i, instruction := range p.instructions {
		a := values[instruction.inputs[0]]
		switch instruction.kind {
		case "saved_temperature":
			values[i] = value
		case "identity":
			values[i] = a
		case "celsius_to_fahrenheit":
			values[i] = a*(9.0/5.0) + 32
		case "fahrenheit_to_celsius":
			values[i] = (a - 32) * (5.0 / 9.0)
		case "mean":
			b := values[instruction.inputs[1]]
			if math.Signbit(a) == math.Signbit(b) {
				values[i] = a + (b-a)/2
			} else {
				values[i] = (a + b) / 2
			}
		default:
			return CompositeResult{}, ErrCompositeInvalid
		}
		if math.IsNaN(values[i]) || math.IsInf(values[i], 0) {
			return CompositeResult{}, ErrCompositeInput
		}
	}
	return CompositeResult{Value: values[len(p.instructions)-1], Unit: p.unit, ObservedAt: observedAt}, nil
}
