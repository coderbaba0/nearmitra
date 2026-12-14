//go:build windows

package resource_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"nearmitra-windows-app/internal/resource"
)

const p7WorkloadSamples, p7WorkloadWarmups = 64, 8

var p7WorkloadSink resource.ResourceWorkspace

// This is an injected detached cached projection, not an installed adapter
// catalog or a second registry. Its size deliberately exceeds current catalogs.
type p7SavedQuery struct{ values []resource.CapabilityView }

func (s p7SavedQuery) Capabilities() []resource.CapabilityView {
	return resource.CloneWorkspace(resource.ResourceWorkspace{ExtensionCapabilities: s.values}).ExtensionCapabilities
}

func p7SavedCapabilities(count int) []resource.CapabilityView {
	values := make([]resource.CapabilityView, count)
	for i := range values {
		id := fmt.Sprintf("p7.synthetic.%05d", i)
		observation := resource.Observation{ExtensionID: "p7.synthetic.adapter", OperationID: "p7.synthetic.temperature.read", DeviceID: id, SourceID: id + ".saved", ValueType: "number", Value: 22.5, Unit: "degC", ObservedAt: time.Unix(1700000000, 0), Simulated: true, SourceKind: "synthetic_saved_projection"}
		values[i] = resource.CapabilityView{
			Capability:  resource.Capability{OperationID: observation.OperationID, Name: "SIMULATED saved fixture", Access: "read", ValueType: "number", Unit: "degC", Simulated: true},
			ExtensionID: observation.ExtensionID, Owner: "synthetic_fixture", Consumer: "test", Device: resource.DeviceIdentity{ID: id, Name: "SIMULATED fixture", Simulated: true},
			Route: resource.Route{Kind: "fixture", ID: "not-a-network-route"}, Connected: "unknown", Readiness: "unknown", GrantedPermission: "synthetic declaration only", LastObservation: &observation, Stale: true,
		}
	}
	return values
}

func p7Workspace(peers int, values []resource.CapabilityView) (*resource.Workspace, *atomic.Int32, string) {
	batch := make([]resource.WorkspacePeer, peers)
	last := ""
	for i := range batch {
		last = fmt.Sprintf("p7.synthetic.peer.%05d", i)
		batch[i] = resource.WorkspacePeer{DiscoveryID: last, IdentityID: last, IdentityScope: "synthetic_unverified_claim", DiscoverySession: 1, Name: "SIMULATED peer", RouteIP: "not-a-network-route", Reachable: true}
	}
	calls := &atomic.Int32{}
	w := resource.NewWorkspace(resource.WorkspacePorts{
		Peers: func() resource.PeerSnapshot {
			return func(yield func(resource.WorkspacePeer) bool) {
				for _, peer := range batch {
					if !yield(peer) {
						return
					}
				}
			}
		},
		Phone: func(context.Context, string) resource.PhoneBatteryCompletion { calls.Add(1); return nil },
		Local: func(context.Context) resource.LocalOllamaObservation {
			calls.Add(1)
			return resource.LocalOllamaObservation{Status: "unknown"}
		},
		Audio: func() resource.AudioSnapshot {
			return resource.AudioSnapshot{Version: 1, Reason: "P7 synthetic fixture; no capture"}
		},
		Scale: func() resource.ScaleResource {
			return resource.ScaleResource{Readiness: "unknown", LatestAttempt: resource.ScaleAttempt{Status: "unavailable"}}
		},
		Extensions: p7SavedQuery{values: values},
		Emit:       func(resource.DeviceCheckResult) { calls.Add(1) },
	})
	return w, calls, last
}

func TestP7WorkloadDeviceCardinalities(t *testing.T) {
	for _, count := range []int{10, 100, 1000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			w, calls, last := p7Workspace(count, nil)
			if err := w.SelectPeer(last); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 3; i++ {
				view := w.Snapshot()
				if view.SelectedPeer == nil || view.SelectedPeer.DiscoveryID != last || view.Pending || view.Battery.LastSuccess != nil {
					t.Fatal("cached selection changed or claimed a reading")
				}
			}
			if calls.Load() != 0 {
				t.Fatal("saved selection activated a provider", calls.Load())
			}
		})
	}
}

func TestP7WorkloadInjectedProjectionCardinalities(t *testing.T) {
	for _, count := range []int{100, 1000, 10000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			values := p7SavedCapabilities(count)
			w, calls, _ := p7Workspace(0, values)
			for _, view := range []resource.ResourceWorkspace{w.Snapshot(), resource.CloneWorkspace(resource.ResourceWorkspace{ExtensionCapabilities: values})} {
				if len(view.ExtensionCapabilities) != count {
					t.Fatal("projection lost rows")
				}
				first, last := view.ExtensionCapabilities[0], view.ExtensionCapabilities[count-1]
				if !first.Simulated || !first.Stale || !last.Simulated || last.LastObservation == nil || last.LastObservation.DeviceID != values[count-1].Device.ID {
					t.Fatal("projection changed provenance or identity")
				}
				view.ExtensionCapabilities[0].LastObservation.Value = -99
				if values[0].LastObservation.Value != 22.5 {
					t.Fatal("saved projection was not detached")
				}
			}
			if calls.Load() != 0 {
				t.Fatal("snapshot activated a provider")
			}
		})
	}
}

type p7AdmissionAttempt struct {
	lease    *resource.AdmissionLease
	err      error
	duration time.Duration
}

// Real SharedAdmission owns capacity. This fixture coordinates attempts and
// acknowledges synthetic cleanup; it does not implement admission policy itself.
func p7AdmissionRound(count, round int, clock *p7CounterClock) ([]p7AdmissionAttempt, error) {
	owner := resource.NewSharedAdmission(32)
	attempts := make([]p7AdmissionAttempt, count)
	scopes := make([]resource.AdmissionScope, count)
	contexts, cancels := make([]context.Context, count), make([]context.CancelFunc, count)
	for i := range scopes {
		contexts[i], cancels[i] = context.WithCancel(context.Background())
		scopes[i] = resource.AdmissionScope{Principal: resource.PrincipalRef{Namespace: "p7.synthetic.approved", Key: [32]byte{1}}, RequestID: fmt.Sprintf("p7.round.%d.request.%d", round, i), OperationID: "p7.synthetic.read", Action: "read", RequestedResourceID: "p7.synthetic.source"}
	}
	defer func() {
		for i := range attempts {
			cancels[i]()
			if attempts[i].lease != nil {
				attempts[i].lease.Release()
			}
		}
	}()
	start := make(chan struct{})
	var workers sync.WaitGroup
	for i := range scopes {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			<-start
			var at int64
			if clock != nil {
				var err error
				at, err = clock.read()
				if err != nil {
					attempts[i].err = err
					return
				}
			}
			attempts[i].lease, attempts[i].err = owner.Acquire(contexts[i], scopes[i], resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: scopes[i]})
			if clock != nil {
				var err error
				attempts[i].duration, err = clock.elapsed(at)
				if err != nil {
					attempts[i].err = err
				}
			}
		}(i)
	}
	close(start)
	workers.Wait()
	accepted := 0
	var old *resource.AdmissionLease
	ids := map[uint64]bool{}
	for i, answer := range attempts {
		if answer.lease == nil {
			if !errors.Is(answer.err, resource.ErrAdmissionBusy) {
				return nil, fmt.Errorf("unexpected admission result: %w", answer.err)
			}
			continue
		}
		accepted++
		if answer.err != nil || ids[answer.lease.ID()] {
			return nil, errors.New("invalid or duplicate accepted lease")
		}
		ids[answer.lease.ID()] = true
		if err := answer.lease.Activate(scopes[i].RequestedResourceID, time.Unix(1700000000, 0)); err != nil {
			return nil, err
		}
		cancels[i]()
		answer.lease.RequestCancel()
		old = answer.lease
	}
	if accepted != min(count, 32) {
		return nil, errors.New("shared admission capacity changed")
	}
	probe := scopes[0]
	probe.RequestID += ".probe"
	if count >= 32 {
		lease, err := owner.Acquire(context.Background(), probe, resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: probe})
		if lease != nil {
			lease.Release()
			return nil, errors.New("cancellation released unfinished capacity")
		}
		if !errors.Is(err, resource.ErrAdmissionBusy) {
			return nil, errors.New("wrong saturated outcome")
		}
	}
	for _, answer := range attempts {
		if answer.lease != nil {
			answer.lease.Release()
		}
	}
	probe.RequestID += ".replacement"
	fresh, err := owner.Acquire(context.Background(), probe, resource.AdmissionDecision{Outcome: resource.AdmissionAllow, Scope: probe})
	if err != nil {
		return nil, err
	}
	defer fresh.Release()
	old.RequestCancel()
	old.Release()
	if err := fresh.Activate(probe.RequestedResourceID, time.Unix(1700000001, 0)); err != nil {
		return nil, errors.New("old lease affected replacement")
	}
	return attempts, nil
}

func TestP7WorkloadAdmissionContentionCardinalities(t *testing.T) {
	for _, requests := range []int{10, 50, 100} {
		t.Run(fmt.Sprint(requests), func(t *testing.T) {
			answers, err := p7AdmissionRound(requests, 1, nil)
			if err != nil {
				t.Fatal(err)
			}
			accepted, rejected := 0, 0
			for _, answer := range answers {
				if answer.lease != nil {
					accepted++
				} else {
					rejected++
				}
			}
			if accepted != min(requests, 32) || rejected != max(0, requests-32) {
				t.Fatal("wrong bounded result", accepted, rejected)
			}
		})
	}
}

type p7Latency struct {
	Samples       int   `json:"samples"`
	P50NS         int64 `json:"p50_ns"`
	P95NS         int64 `json:"p95_ns"`
	P99NS         int64 `json:"p99_ns"`
	ZeroSamples   int   `json:"zero_samples"`
	MinPositiveNS int64 `json:"min_positive_ns"`
}

func p7Quantiles(samples []time.Duration) p7Latency {
	if len(samples) == 0 {
		return p7Latency{}
	}
	copy := append([]time.Duration(nil), samples...)
	sort.Slice(copy, func(i, j int) bool { return copy[i] < copy[j] })
	at := func(q float64) int64 { return int64(copy[int(math.Ceil(q*float64(len(copy))))-1]) }
	result := p7Latency{Samples: len(copy), P50NS: at(.50), P95NS: at(.95), P99NS: at(.99)}
	for _, sample := range copy {
		if sample == 0 {
			result.ZeroSamples++
		} else if sample > 0 && result.MinPositiveNS == 0 {
			result.MinPositiveNS = int64(sample)
		}
	}
	return result
}

type p7CounterClock struct {
	frequency int64
	read      func() (int64, error)
}

// Integer conversion keeps fractional ticks without overflow or rounding up a
// sub-nanosecond observation. Zero is resolution-limited, not zero execution.
func p7ElapsedTicks(start, end, frequency int64) (time.Duration, error) {
	if frequency <= 0 || start < 0 || end < start {
		return 0, errors.New("invalid workload counter interval")
	}
	delta, freq := uint64(end-start), uint64(frequency)
	seconds := delta / freq
	if seconds > uint64(math.MaxInt64)/uint64(time.Second) {
		return 0, errors.New("workload counter interval overflow")
	}
	hi, lo := bits.Mul64(delta%freq, uint64(time.Second))
	fraction, _ := bits.Div64(hi, lo, freq)
	nanos := seconds*uint64(time.Second) + fraction
	if nanos > math.MaxInt64 {
		return 0, errors.New("workload counter interval overflow")
	}
	return time.Duration(nanos), nil
}
func (c *p7CounterClock) elapsed(start int64) (time.Duration, error) {
	end, err := c.read()
	if err != nil {
		return 0, err
	}
	return p7ElapsedTicks(start, end, c.frequency)
}

func p7NativeCounterClock() (*p7CounterClock, error) {
	var frequency int64
	if ok, _, _ := p7QueryFrequency.Call(uintptr(unsafe.Pointer(&frequency))); ok == 0 || frequency <= 0 {
		return nil, errors.New("QPC frequency unavailable")
	}
	return &p7CounterClock{frequency: frequency, read: func() (int64, error) {
		var ticks int64
		if ok, _, _ := p7QueryCounter.Call(uintptr(unsafe.Pointer(&ticks))); ok == 0 {
			return 0, errors.New("QPC counter unavailable")
		}
		return ticks, nil
	}}, nil
}

type p7ClockMetadata struct {
	Method             string    `json:"method"`
	FrequencyHz        int64     `json:"frequency_hz"`
	NominalTickNS      float64   `json:"nominal_tick_ns"`
	ProbePairs         int       `json:"probe_pairs"`
	QPCPairInterval    p7Latency `json:"qpc_pair_interval"`
	GoTimePairInterval p7Latency `json:"go_time_pair_interval"`
	Notes              string    `json:"notes"`
}

func p7ProbeClock(clock *p7CounterClock) (p7ClockMetadata, error) {
	const pairs = 256
	qpc, goTime := make([]time.Duration, pairs), make([]time.Duration, pairs)
	for i := range qpc {
		start, err := clock.read()
		if err != nil {
			return p7ClockMetadata{}, err
		}
		qpc[i], err = clock.elapsed(start)
		if err != nil {
			return p7ClockMetadata{}, err
		}
		at := time.Now()
		goTime[i] = time.Since(at)
	}
	metadata := p7ClockMetadata{Method: "Windows QueryPerformanceCounter", FrequencyHz: clock.frequency, NominalTickNS: 1e9 / float64(clock.frequency), ProbePairs: pairs, QPCPairInterval: p7Quantiles(qpc), GoTimePairInterval: p7Quantiles(goTime), Notes: "Back-to-back pair intervals include counter-call/FFI/loop overhead, not exact single-read cost or calibrated resolution; no subtraction, affinity or timer-resolution change. Zero means below observed granularity, not zero execution."}
	if metadata.QPCPairInterval.MinPositiveNS == 0 {
		return metadata, errors.New("QPC probe inconclusive: no positive pair intervals")
	}
	return metadata, nil
}

func TestP7WorkloadCounterConversionAndFakeClock(t *testing.T) {
	for _, row := range []struct {
		start, end, freq int64
		want             time.Duration
	}{{0, 10, 10000000, 1000}, {0, 1, 3, 333333333}, {0, 2, 3, 666666666}, {99, 99, 10000000, 0}, {0, 12345, 12000000000, 1028}, {math.MaxInt64 - 100, math.MaxInt64, 1000000000, 100}, {0, math.MaxInt64 - 1, math.MaxInt64, 999999999}} {
		got, err := p7ElapsedTicks(row.start, row.end, row.freq)
		if err != nil || got != row.want {
			t.Fatal(row, got, err)
		}
	}
	for _, row := range [][3]int64{{0, 1, 0}, {0, 1, -1}, {-1, 1, 1}, {2, 1, 1}, {0, math.MaxInt64, 1}} {
		if _, err := p7ElapsedTicks(row[0], row[1], row[2]); err == nil {
			t.Fatal("invalid interval accepted", row)
		}
	}
	var ticks atomic.Int64
	fake := &p7CounterClock{frequency: 1000000000, read: func() (int64, error) { return ticks.Add(100), nil }}
	if _, err := p7ProbeClock(fake); err != nil {
		t.Fatal(err)
	}
	if _, err := p7ProbeClock(&p7CounterClock{frequency: 1000000000, read: func() (int64, error) { return 1, nil }}); err == nil {
		t.Fatal("unchanging clock fabricated usable latency")
	}
	if _, err := p7AdmissionRound(10, 1, fake); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("synthetic clock unavailable")
	fake.read = func() (int64, error) { return 0, failure }
	if _, err := fake.elapsed(1); !errors.Is(err, failure) {
		t.Fatal("clock failure hidden", err)
	}
	if _, err := p7AdmissionRound(1, 1, fake); err == nil {
		t.Fatal("clock failure fabricated latency")
	}
}

var p7Kernel = syscall.NewLazyDLL("kernel32.dll")
var p7PSAPI = syscall.NewLazyDLL("psapi.dll")
var p7CurrentProcess = p7Kernel.NewProc("GetCurrentProcess")
var p7HandleCount = p7Kernel.NewProc("GetProcessHandleCount")
var p7ProcessTimes = p7Kernel.NewProc("GetProcessTimes")
var p7MemoryInfo = p7PSAPI.NewProc("GetProcessMemoryInfo")
var p7QueryCounter = p7Kernel.NewProc("QueryPerformanceCounter")
var p7QueryFrequency = p7Kernel.NewProc("QueryPerformanceFrequency")

type p7MemoryCounters struct {
	Size, PageFaults                                                                                                           uint32
	PeakWorkingSet, WorkingSet, PeakPagedPool, PagedPool, PeakNonPagedPool, NonPagedPool, PageFile, PeakPageFile, PrivateUsage uintptr
}
type p7ProcessSample struct {
	Goroutines   int     `json:"goroutines"`
	Handles      uint32  `json:"handles"`
	WorkingSet   uint64  `json:"working_set_bytes"`
	PrivateBytes uint64  `json:"private_bytes"`
	CPUSeconds   float64 `json:"cpu_seconds"`
	HeapAlloc    uint64  `json:"go_heap_alloc_bytes"`
	TotalAlloc   uint64  `json:"go_total_alloc_bytes"`
	Mallocs      uint64  `json:"go_mallocs"`
}

func p7ProcessSnapshot() (p7ProcessSample, error) {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	result := p7ProcessSample{Goroutines: runtime.NumGoroutine(), HeapAlloc: memory.HeapAlloc, TotalAlloc: memory.TotalAlloc, Mallocs: memory.Mallocs}
	handle, _, _ := p7CurrentProcess.Call() // Borrowed pseudo handle; never close it.
	counters := p7MemoryCounters{Size: uint32(unsafe.Sizeof(p7MemoryCounters{}))}
	if ok, _, _ := p7MemoryInfo.Call(handle, uintptr(unsafe.Pointer(&counters)), uintptr(counters.Size)); ok == 0 {
		return result, errors.New("own-process memory counters unavailable")
	}
	if ok, _, _ := p7HandleCount.Call(handle, uintptr(unsafe.Pointer(&result.Handles))); ok == 0 {
		return result, errors.New("own-process handle counters unavailable")
	}
	var created, exited, kernel, user syscall.Filetime
	if ok, _, _ := p7ProcessTimes.Call(handle, uintptr(unsafe.Pointer(&created)), uintptr(unsafe.Pointer(&exited)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); ok == 0 {
		return result, errors.New("own-process CPU counters unavailable")
	}
	ticks := func(t syscall.Filetime) uint64 { return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime) }
	result.CPUSeconds = float64(ticks(kernel)+ticks(user)) / 1e7
	result.WorkingSet, result.PrivateBytes = uint64(counters.WorkingSet), uint64(counters.PrivateUsage)
	return result, nil
}

type p7CaseMeasurement struct {
	Scenario        string          `json:"scenario"`
	Cardinality     int             `json:"cardinality"`
	Rounds          int             `json:"rounds"`
	Latency         p7Latency       `json:"latency"`
	AcceptedLatency p7Latency       `json:"accepted_latency"`
	RejectedLatency p7Latency       `json:"rejected_latency"`
	Accepted        int             `json:"accepted"`
	Rejected        int             `json:"rejected"`
	AllocatedBytes  uint64          `json:"allocated_bytes"`
	Allocations     uint64          `json:"allocations"`
	Before          p7ProcessSample `json:"before"`
	After           p7ProcessSample `json:"after"`
}

func p7Measure(t *testing.T, clock *p7CounterClock, name string, cardinality int, operation func() error) p7CaseMeasurement {
	t.Helper()
	for i := 0; i < p7WorkloadWarmups; i++ {
		if err := operation(); err != nil {
			t.Fatal(err)
		}
	}
	durations := make([]time.Duration, p7WorkloadSamples)
	before, err := p7ProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	for i := range durations {
		at, err := clock.read()
		if err != nil {
			t.Fatal(err)
		}
		err = operation()
		duration, timingErr := clock.elapsed(at)
		durations[i] = duration
		if timingErr != nil {
			t.Fatal(timingErr)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	after, err := p7ProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	return p7CaseMeasurement{Scenario: name, Cardinality: cardinality, Rounds: p7WorkloadSamples, Latency: p7Quantiles(durations), AllocatedBytes: after.TotalAlloc - before.TotalAlloc, Allocations: after.Mallocs - before.Mallocs, Before: before, After: after}
}

func p7MeasureAdmissions(t *testing.T, clock *p7CounterClock, requests int) p7CaseMeasurement {
	t.Helper()
	for i := 0; i < p7WorkloadWarmups; i++ {
		if _, err := p7AdmissionRound(requests, i, nil); err != nil {
			t.Fatal(err)
		}
	}
	accepted, rejected := make([]time.Duration, 0, p7WorkloadSamples*32), make([]time.Duration, 0, p7WorkloadSamples*requests)
	rounds := make([]time.Duration, p7WorkloadSamples)
	before, err := p7ProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	for i := range rounds {
		at, err := clock.read()
		if err != nil {
			t.Fatal(err)
		}
		answers, err := p7AdmissionRound(requests, i+p7WorkloadWarmups, clock)
		duration, timingErr := clock.elapsed(at)
		rounds[i] = duration
		if timingErr != nil {
			t.Fatal(timingErr)
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, answer := range answers {
			if answer.lease != nil {
				accepted = append(accepted, answer.duration)
			} else {
				rejected = append(rejected, answer.duration)
			}
		}
	}
	after, err := p7ProcessSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	return p7CaseMeasurement{Scenario: "shared_admission_contended_requests_capacity_32", Cardinality: requests, Rounds: p7WorkloadSamples, Latency: p7Quantiles(rounds), AcceptedLatency: p7Quantiles(accepted), RejectedLatency: p7Quantiles(rejected), Accepted: len(accepted), Rejected: len(rejected), AllocatedBytes: after.TotalAlloc - before.TotalAlloc, Allocations: after.Mallocs - before.Mallocs, Before: before, After: after}
}

func p7WriteReport(t *testing.T, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > 1<<20 {
		t.Fatal("bounded workload report exceeded1MiB")
	}
	output := os.Getenv("NEARMITRA_P7_WORKLOAD_OUTPUT")
	if output == "" {
		t.Log("P7_WORKLOAD_RESULT " + string(data))
		return
	}
	if !filepath.IsAbs(output) || filepath.Ext(output) != ".json" {
		t.Fatal("workload output must be an absolute JSON path inside repository build")
	}
	name := filepath.Base(output)
	if len(name) > 128 || strings.ContainsAny(name, `<>:"/\|?*`) || strings.TrimRight(name, ". ") != name {
		t.Fatal("workload output must be a plain JSON filename, without alternate streams")
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(filepath.Join(cwd, "../../.."))
	if err != nil {
		t.Fatal(err)
	}
	build := filepath.Join(root, "build")
	parent, err := filepath.EvalSymlinks(filepath.Dir(output))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(strings.ToLower(parent+string(filepath.Separator)), strings.ToLower(build+string(filepath.Separator))) {
		t.Fatal("workload output is outside repository build")
	}
	file, err := os.OpenFile(filepath.Join(parent, filepath.Base(output)), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.Write(append(data, '\n'))
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		t.Fatal(err)
	}
	t.Log("P7 workload JSON written; existing evidence was not overwritten")
}

func TestP7WorkloadMeasurements(t *testing.T) {
	if os.Getenv("NEARMITRA_P7_WORKLOAD_METRICS") != "1" {
		t.Skip("opt-in synthetic workload measurement; no hardware or model")
	}
	clock, err := p7NativeCounterClock()
	if err != nil {
		t.Fatal(err)
	}
	clockInfo, err := p7ProbeClock(clock)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p7ProcessSnapshot(); err != nil {
		t.Fatal(err)
	} // Warm counter DLL lookup before case baselines.
	cases := make([]p7CaseMeasurement, 0, 12)
	for _, count := range []int{10, 100, 1000} {
		w, calls, last := p7Workspace(count, nil)
		cases = append(cases, p7Measure(t, clock, "cached_peer_domain_select_last_and_snapshot", count, func() error {
			if err := w.SelectPeer(last); err != nil {
				return err
			}
			p7WorkloadSink = w.Snapshot()
			return nil
		}))
		if calls.Load() != 0 {
			t.Fatal("peer workload invoked provider")
		}
	}
	for _, count := range []int{100, 1000, 10000} {
		values := p7SavedCapabilities(count)
		w, calls, _ := p7Workspace(0, values)
		cases = append(cases, p7Measure(t, clock, "injected_detached_saved_projection_workspace_snapshot", count, func() error { p7WorkloadSink = w.Snapshot(); return nil }))
		input := resource.ResourceWorkspace{Version: 1, Available: true, ExtensionCapabilities: values}
		cases = append(cases, p7Measure(t, clock, "injected_saved_projection_clone_only", count, func() error { p7WorkloadSink = resource.CloneWorkspace(input); return nil }))
		if calls.Load() != 0 {
			t.Fatal("projection workload invoked provider")
		}
	}
	for _, count := range []int{10, 50, 100} {
		cases = append(cases, p7MeasureAdmissions(t, clock, count))
	}
	report := struct {
		Version             int                 `json:"version"`
		Mode                string              `json:"mode"`
		RunAt               time.Time           `json:"run_at"`
		Clock               p7ClockMetadata     `json:"clock"`
		Toolchain           string              `json:"toolchain"`
		GOOS                string              `json:"goos"`
		GOARCH              string              `json:"goarch"`
		SourceHead          string              `json:"source_head"`
		SourceState         string              `json:"source_state"`
		GOMAXPROCS          int                 `json:"gomaxprocs"`
		LogicalCPUs         int                 `json:"logical_cpus"`
		Warmups             int                 `json:"warmups"`
		MeasuredRounds      int                 `json:"measured_rounds"`
		ProviderCalls       int                 `json:"provider_calls"`
		PhysicalActivations int                 `json:"physical_activations"`
		Cases               []p7CaseMeasurement `json:"cases"`
		Limitations         []string            `json:"limitations"`
	}{Version: 1, Mode: "synthetic_saved_projection_and_admission_workloads", RunAt: time.Now().UTC(), Clock: clockInfo, Toolchain: runtime.Version(), GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, SourceHead: os.Getenv("NEARMITRA_P7_SOURCE_HEAD"), SourceState: os.Getenv("NEARMITRA_P7_SOURCE_STATE"), GOMAXPROCS: runtime.GOMAXPROCS(0), LogicalCPUs: runtime.NumCPU(), Warmups: p7WorkloadWarmups, MeasuredRounds: p7WorkloadSamples, Cases: cases, Limitations: []string{
		"Peer cases exclude discovery cache copy/sort, network discovery and authenticated-device scale.",
		"100/1000/10000 capability views are injected saved-projection stress, not installed catalog/registry support; no resource pagination exists here.",
		"10/50/100 are simultaneous admission attempts against32slots, not100active or physical sessions; synthetic startup/cleanup acknowledgements only.",
		"Process counters are before/after snapshots of the entire isolated Go test process, not per-case peaks or per-operation attribution; allocations include clock/counter sampling and test coordination overhead.",
		"Percentiles use64fixed rounds with nearest rank and include clock/scheduling overhead; not an SLA, production capacity, sustained-session, race or leak proof.",
		"No camera/microphone/capture, phone/gateway/provider/network/settings/model read or new transport is exercised.",
	}}
	p7WriteReport(t, report)
}
