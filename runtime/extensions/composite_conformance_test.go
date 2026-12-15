//go:build windows

package extensions

import (
	"context"
	"errors"
	"net"
	"net/http/httptest"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// Test-only executable contract, NOT a production composite feature, parser or
// public SDK. A future installed processor must pass equivalent cases before
// exposure. The driver uses actual pinned TLS, bearer grants, typed validation
// and AdapterServer's real ExclusiveAdmission/retained provider worker. It does
// not add grants, networking or another admission owner to production code.
const compositeContractMaxNodes, compositeContractMaxEdges = 8, 16

type compositeContractEdge struct {
	id       string
	required bool
}
type compositeContractNode struct {
	id   string
	deps []compositeContractEdge
	leaf *compositeContractLeaf
}
type compositeContractLeaf struct {
	server   *AdapterServer
	config   externalConfig
	source   string
	approved bool
	enabled  atomic.Bool
	metadata atomic.Int32
	starts   atomic.Int32
}
type compositeContractResult struct {
	status string
	value  *float64
	states map[string]string
}

func compositeContractSource(l *compositeContractLeaf) string {
	return defaultAdapterCatalog.instanceID(l.config.Pin, selectedOperation(l.config)) + defaultAdapterCatalog.sourceSuffix(selectedOperation(l.config))
}

// All references, limits, namespaces and cycles are checked before the first
// authority/provider call. Unreachable nodes and aliasing one source under two
// leaf IDs are rejected rather than silently expanding the requested batch.
func compositeContractPlan(nodes []compositeContractNode, root string) ([]int, error) {
	invalid := errors.New("invalid bounded composite fixture")
	if len(nodes) == 0 || len(nodes) > compositeContractMaxNodes {
		return nil, invalid
	}
	byID, sources, edges := map[string]int{}, map[string]bool{}, 0
	for i, n := range nodes {
		if n.id == "" {
			return nil, invalid
		}
		if _, duplicate := byID[n.id]; duplicate || n.leaf == nil && len(n.deps) == 0 || n.leaf != nil && len(n.deps) != 0 {
			return nil, invalid
		}
		byID[n.id] = i
		edges += len(n.deps)
		if edges > compositeContractMaxEdges {
			return nil, invalid
		}
		if n.leaf != nil {
			m, err := adapterManifest(selectedOperation(n.leaf.config))
			if err != nil || m.Capabilities[0].ValueType != "number" || !validPin(n.leaf.config.Pin) || n.leaf.source != compositeContractSource(n.leaf) || sources[n.leaf.source] {
				return nil, invalid
			}
			sources[n.leaf.source] = true
		}
	}
	rootIndex, ok := byID[root]
	if !ok {
		return nil, invalid
	}
	for _, n := range nodes {
		seen := map[string]bool{}
		for _, dep := range n.deps {
			if _, ok := byID[dep.id]; !ok || seen[dep.id] {
				return nil, invalid
			}
			seen[dep.id] = true
		}
	}
	marks, order := make([]uint8, len(nodes)), []int{}
	var visit func(int) bool
	visit = func(i int) bool {
		if marks[i] == 1 {
			return false
		}
		if marks[i] == 2 {
			return true
		}
		marks[i] = 1
		for _, dep := range nodes[i].deps {
			if !visit(byID[dep.id]) {
				return false
			}
		}
		marks[i] = 2
		order = append(order, i)
		return true
	}
	if !visit(rootIndex) || len(order) != len(nodes) {
		return nil, invalid
	}
	return order, nil
}

func (l *compositeContractLeaf) call(ctx context.Context, action string, body any) (externalReply, error) {
	r := newAdapterRequest(l.config, action, body)
	result, err := externalCall(ctx, r)
	if err != nil {
		return externalReply{}, err
	}
	return result.accept(r)
}

// A declared parent approval cannot supply a missing child grant. All required
// leaf metadata checks precede reads. One-shot reads are not a transaction:
// failure after an earlier read cannot undo that read; no complete output is
// returned unless the required dependencies succeeded in this run.
func runCompositeContract(ctx context.Context, nodes []compositeContractNode, root string, parentApproved bool) compositeContractResult {
	out := compositeContractResult{status: "invalid_graph", states: map[string]string{}}
	order, err := compositeContractPlan(nodes, root)
	if err != nil {
		return out
	}
	if !parentApproved {
		out.status = "denied"
		return out
	}
	required := map[string]bool{root: true}
	for i := len(order) - 1; i >= 0; i-- {
		n := nodes[order[i]]
		for _, dep := range n.deps {
			required[dep.id] = required[dep.id] || required[n.id] && dep.required
		}
	}
	for _, i := range order {
		n := nodes[i]
		if n.leaf != nil && (!n.leaf.enabled.Load() || !n.leaf.approved || !validSecret(n.leaf.config.Token)) {
			out.states[n.id] = "denied"
			if required[n.id] {
				out.status = "required_unavailable"
				return out
			}
		}
	}
	for _, i := range order {
		n := nodes[i]
		if n.leaf == nil || out.states[n.id] != "" {
			continue
		}
		n.leaf.metadata.Add(1)
		reply, err := n.leaf.call(ctx, "manifest", nil)
		if err != nil || validateExternalManifest(reply.Manifest) != nil || reply.OperationID != selectedOperation(n.leaf.config) {
			out.states[n.id] = "unavailable"
			if required[n.id] {
				out.status = "required_unavailable"
				return out
			}
		}
	}
	values, degraded := map[string]float64{}, false
	for _, i := range order {
		n := nodes[i]
		if ctx.Err() != nil {
			out.status = "cancelled"
			return out
		}
		if n.leaf != nil && out.states[n.id] == "" {
			if !n.leaf.enabled.Load() {
				out.states[n.id] = "disabled"
			} else {
				n.leaf.starts.Add(1)
				reply, err := n.leaf.call(ctx, "read", nil)
				m, _ := adapterManifest(selectedOperation(n.leaf.config))
				if err == nil && ctx.Err() == nil && n.leaf.enabled.Load() && validateAdapterObservation(m, reply.Observation, adapterInstanceID(n.leaf.config.Pin, selectedOperation(n.leaf.config))) == nil {
					values[n.id], out.states[n.id] = reply.Observation.Value, "available"
				} else {
					out.states[n.id] = "unavailable"
				}
			}
		} else if n.leaf == nil {
			value, complete := 0.0, true
			for _, dep := range n.deps {
				v, ok := values[dep.id]
				if !ok && dep.required {
					complete = false
				}
				degraded = degraded || !ok
				value += v
			}
			if complete {
				values[n.id], out.states[n.id] = value, "available"
			} else {
				out.states[n.id] = "unavailable"
			}
		}
		if _, ok := values[n.id]; !ok {
			degraded = true
			if required[n.id] {
				out.status = "required_unavailable"
				if ctx.Err() != nil {
					out.status = "cancelled"
				}
				return out
			}
		}
	}
	if ctx.Err() != nil {
		out.status = "cancelled"
		return out
	}
	value := values[root]
	out.value, out.status = &value, "available"
	if degraded {
		out.status = "degraded"
	}
	return out
}

func newCompositeContractLeaf(t *testing.T, provider AdapterProvider) *compositeContractLeaf {
	t.Helper()
	definition, _ := TemperatureAdapter("online")
	if provider != nil {
		definition.Provider = provider
	}
	s, err := newAdapterServerWithIdentityRepository("generated-composite-no-file", definition, nil, &protectedIdentityFixtureRepository{loadErr: os.ErrNotExist})
	if err != nil {
		t.Fatal("cannot construct generated composite leaf", err)
	}
	host := httptest.NewUnstartedServer(s)
	host.TLS = s.TLSConfig()
	host.StartTLS()
	t.Cleanup(host.Close)
	ip, portText, _ := net.SplitHostPort(host.Listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	l := &compositeContractLeaf{server: s, approved: true, config: externalConfig{Version: 1, Host: ip, Port: port, Pin: s.Fingerprint(), OperationID: ExternalTemperatureID}}
	l.enabled.Store(true)
	l.source = compositeContractSource(l)
	reply, err := l.call(context.Background(), "pair", pairRequest{Version: 1, OperationID: ExternalTemperatureID, PairingCode: s.PairingCode()})
	if err != nil || !validSecret(reply.GrantToken) {
		t.Fatal("independent composite leaf pairing failed", err)
	}
	l.config.Token = reply.GrantToken
	return l
}

func compositeContractPair(a, b *compositeContractLeaf, optional bool) []compositeContractNode {
	return []compositeContractNode{{id: "a", leaf: a}, {id: "b", leaf: b}, {id: "root", deps: []compositeContractEdge{{id: "a", required: true}, {id: "b", required: !optional}}}}
}

func TestCompositeConformanceInvalidDAGStartsNoAuthorityOrProvider(t *testing.T) {
	l := newCompositeContractLeaf(t, nil)
	for _, kind := range []string{"cycle", "missing", "duplicate", "too many nodes", "too many edges", "duplicate edge", "unreachable", "source alias", "unknown operation"} {
		t.Run(kind, func(t *testing.T) {
			nodes := []compositeContractNode{{id: "leaf", leaf: l}, {id: "root", deps: []compositeContractEdge{{id: "leaf", required: true}}}}
			savedOperation := l.config.OperationID
			defer func() { l.config.OperationID = savedOperation }()
			switch kind {
			case "cycle":
				nodes[1].deps = append(nodes[1].deps, compositeContractEdge{id: "root", required: true})
			case "missing":
				nodes[1].deps[0].id = "absent"
			case "duplicate":
				nodes[1].id = "leaf"
			case "too many nodes":
				for i := 0; i < compositeContractMaxNodes; i++ {
					nodes = append(nodes, compositeContractNode{id: strconv.Itoa(i), deps: []compositeContractEdge{{id: "leaf"}}})
				}
			case "too many edges":
				for i := 0; i <= compositeContractMaxEdges; i++ {
					nodes[1].deps = append(nodes[1].deps, compositeContractEdge{id: "leaf"})
				}
			case "duplicate edge":
				nodes[1].deps = append(nodes[1].deps, nodes[1].deps[0])
			case "unreachable":
				nodes = append(nodes, compositeContractNode{id: "unused", deps: []compositeContractEdge{{id: "leaf"}}})
			case "source alias":
				nodes = append(nodes, compositeContractNode{id: "alias", leaf: l})
				nodes[1].deps = append(nodes[1].deps, compositeContractEdge{id: "alias", required: true})
			case "unknown operation":
				l.config.OperationID = "unregistered.composite.read"
			}
			before := l.server.Counts()
			result := runCompositeContract(context.Background(), nodes, "root", true)
			if result.status != "invalid_graph" || result.value != nil || l.metadata.Load() != 0 || l.starts.Load() != 0 || l.server.Counts() != before {
				t.Fatal("invalid graph reached authority, provider or output")
			}
		})
	}
}

func TestCompositeConformanceDiamondReadsSharedDependencyOnce(t *testing.T) {
	l := newCompositeContractLeaf(t, nil)
	nodes := []compositeContractNode{{id: "leaf", leaf: l}, {id: "left", deps: []compositeContractEdge{{id: "leaf", required: true}}}, {id: "right", deps: []compositeContractEdge{{id: "leaf", required: true}}}, {id: "root", deps: []compositeContractEdge{{id: "left", required: true}, {id: "right", required: true}}}}
	result := runCompositeContract(context.Background(), nodes, "root", true)
	if result.status != "available" || result.value == nil || *result.value != 45 || l.server.Counts().Reads != 1 || l.metadata.Load() != 1 || l.starts.Load() != 1 {
		t.Fatal("diamond traversal duplicated a real leaf read or produced inconsistent output")
	}
}

func TestCompositeConformanceRequiredGrantsCannotBeInherited(t *testing.T) {
	for _, kind := range []string{"parent denied", "child denied", "child disabled", "child grant absent", "child revoked"} {
		t.Run(kind, func(t *testing.T) {
			a, b := newCompositeContractLeaf(t, nil), newCompositeContractLeaf(t, nil)
			if a.config.Pin == b.config.Pin || a.config.Token == b.config.Token {
				t.Fatal("independent leaf fixture reused identity or grant")
			}
			parentApproved := true
			switch kind {
			case "parent denied":
				parentApproved = false
			case "child denied":
				b.approved = false
			case "child disabled":
				b.enabled.Store(false)
			case "child grant absent":
				b.config.Token = ""
			case "child revoked":
				if _, err := b.call(context.Background(), "revoke", struct{}{}); err != nil {
					t.Fatal(err)
				}
			}
			result := runCompositeContract(context.Background(), compositeContractPair(a, b, false), "root", parentApproved)
			if result.value != nil || result.status != "denied" && result.status != "required_unavailable" || a.server.Counts().Reads != 0 || b.server.Counts().Reads != 0 {
				t.Fatal("parent approval inherited a child grant or a known required denial started a provider")
			}
		})
	}
}

func TestCompositeConformanceOptionalFailureAndIdentityIsolation(t *testing.T) {
	for _, kind := range []string{"optional provider error", "replacement key", "wrong source", "other instance grant"} {
		t.Run(kind, func(t *testing.T) {
			a := newCompositeContractLeaf(t, nil)
			b := newCompositeContractLeaf(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) { return AdapterValue{}, errors.New("fixture unavailable") }))
			optional := kind == "optional provider error"
			switch kind {
			case "replacement key":
				b.config.Pin = a.config.Pin
				b.source = compositeContractSource(b)
			case "wrong source":
				b.source = a.source
			case "other instance grant":
				b.config.Token = a.config.Token
			}
			before := b.server.Counts()
			result := runCompositeContract(context.Background(), compositeContractPair(a, b, optional), "root", true)
			if optional {
				if result.status != "degraded" || result.value == nil || *result.value != 22.5 || result.states["b"] != "unavailable" {
					t.Fatal("optional failure was presented as a complete result")
				}
			} else if result.value != nil || a.server.Counts().Reads != 0 || b.server.Counts().Reads != 0 {
				t.Fatal("invalid identity/source/grant produced a composite or started a provider")
			}
			if kind == "replacement key" && b.server.Counts().Requests != before.Requests {
				t.Fatal("replacement key reached the HTTP authority before pin verification")
			}
		})
	}
}

func TestCompositeConformanceCancellationRetainsRealProviderCapacity(t *testing.T) {
	for _, kind := range []string{"cancel", "disable"} {
		t.Run(kind, func(t *testing.T) {
			block := newReadDispatchBlock(t)
			l := newCompositeContractLeaf(t, block)
			nodes := []compositeContractNode{{id: "leaf", leaf: l}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			finished := make(chan compositeContractResult, 1)
			go func() { finished <- runCompositeContract(ctx, nodes, "leaf", true) }()
			readDispatchEntered(t, block)
			workerDone := readDispatchWorkerDone(t, l.server)
			select {
			case <-workerDone:
				t.Fatal("blocked provider was reported as stopped")
			default:
			}
			if kind == "cancel" {
				cancel()
			} else {
				l.enabled.Store(false)
				before := l.server.Counts()
				result := runCompositeContract(context.Background(), nodes, "leaf", true)
				if result.value != nil || l.server.Counts() != before {
					t.Fatal("disabled dependency performed metadata or a provider call")
				}
				// A valid old response that arrives after Disable cannot become
				// a composite result, even without transport cancellation.
				block.unblock()
			}
			select {
			case result := <-finished:
				if result.value != nil || kind == "cancel" && result.status != "cancelled" || kind == "disable" && result.status != "required_unavailable" {
					t.Fatal("cancelled/disabled run retained a confident late value")
				}
			case <-time.After(time.Second):
				t.Fatal("cancelled/disabled composite did not settle")
			}
			if kind == "cancel" {
				select {
				case <-workerDone:
					t.Fatal("HTTP cancellation claimed the actual provider stopped")
				default:
				}
				result := runCompositeContract(context.Background(), nodes, "leaf", true)
				if result.value != nil || result.status != "required_unavailable" || block.calls.Load() != 1 {
					t.Fatal("backpressure started another retained worker or reused the old value")
				}
				block.unblock()
			}
			readDispatchAwaitSignal(t, workerDone)
			l.enabled.Store(true)
			result := runCompositeContract(context.Background(), nodes, "leaf", true)
			if result.status != "available" || result.value == nil || *result.value != 22.5 || block.calls.Load() != 2 {
				t.Fatal("new run reused an old late result or could not recover after actual cleanup")
			}
		})
	}
}

func TestCompositeConformanceProviderPanicDoesNotContaminateIndependentLeaf(t *testing.T) {
	a := newCompositeContractLeaf(t, AdapterProviderFunc(func(context.Context) (AdapterValue, error) { panic("PRIVATE_COMPOSITE_FIXTURE") }))
	b := newCompositeContractLeaf(t, nil)
	result := runCompositeContract(context.Background(), compositeContractPair(b, a, true), "root", true)
	if result.status != "degraded" || result.value == nil || *result.value != 22.5 || b.server.Counts().Reads != 1 || a.server.Counts().Reads != 1 {
		t.Fatal("failed optional provider escaped containment or supplied another leaf's value")
	}
	result = runCompositeContract(context.Background(), []compositeContractNode{{id: "b", leaf: b}}, "b", true)
	if result.status != "available" || result.value == nil || *result.value != 22.5 || b.server.Counts().Reads != 2 {
		t.Fatal("independent provider could not continue after the other provider panicked")
	}
}
