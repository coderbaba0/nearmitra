package fragmentprobe_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file is an ignored, explicit diagnostic, not an application fixture or
// a replacement for the historical failed maximum-fragment test.
type fragmentReader struct {
	reader        *strings.Reader
	chunk         int
	calls         atomic.Int64
	bytes         atomic.Int64
	copyNanos     atomic.Int64
	activeReads   atomic.Int64
	postCloseRead atomic.Int64
	closed        atomic.Int32
	startGate     chan struct{}
	gateOnce      sync.Once
}

func (r *fragmentReader) Read(p []byte) (int, error) {
	r.calls.Add(1)
	<-r.startGate
	if r.closed.Load() != 0 {
		r.postCloseRead.Add(1)
		return 0, io.ErrClosedPipe
	}
	r.activeReads.Add(1)
	defer r.activeReads.Add(-1)
	if r.chunk > 0 && len(p) > r.chunk {
		p = p[:r.chunk]
	}
	start := time.Now()
	n, err := r.reader.Read(p)
	r.copyNanos.Add(time.Since(start).Nanoseconds())
	r.bytes.Add(int64(n))
	return n, err
}

func (r *fragmentReader) releaseGate() { r.gateOnce.Do(func() { close(r.startGate) }) }
func (r *fragmentReader) Close() error { r.closed.Add(1); r.releaseGate(); return nil }

type discardWriter struct{ closed atomic.Int32 }

func (*discardWriter) Write(p []byte) (int, error) { return len(p), nil }
func (w *discardWriter) Close() error              { w.closed.Add(1); return nil }

// Byte-for-byte shape of the original sdkPaddedFrame helper. Padding belongs to
// params, so aggregate retained-input admission can independently reject it.
func paddedFrame(size int) string {
	const prefix = `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"padding":"`
	const suffix = `"}}`
	return prefix + strings.Repeat("x", size-len(prefix)-len(suffix)) + suffix
}

func stackSnapshot() (data []byte, complete bool) {
	for size := 64 << 10; size <= 8<<20; size *= 2 {
		data = make([]byte, size)
		n := runtime.Stack(data, true)
		if n < len(data) {
			return data[:n], true
		}
	}
	return data, false
}

func decoderOwners(stack []byte) int {
	count := 0
	for _, block := range bytes.Split(stack, []byte("\n\n")) {
		if bytes.Contains(block, []byte("mcp.newIOConnLimited.func1")) {
			count++
		}
	}
	return count
}

type boundedProfileWriter struct{ bytes.Buffer }

func (w *boundedProfileWriter) Write(p []byte) (int, error) {
	if w.Len()+len(p) > 2<<20 {
		return 0, io.ErrShortWrite
	}
	return w.Buffer.Write(p)
}

func labelledDecoderSnapshot(label string) ([]byte, int, error) {
	var output boundedProfileWriter
	if err := pprof.Lookup("goroutine").WriteTo(&output, 1); err != nil {
		return output.Bytes(), -1, err
	}
	count := 0
	for _, block := range bytes.Split(output.Bytes(), []byte("\n\n")) {
		if !bytes.Contains(block, []byte("mcp.newIOConnLimited.func1")) {
			continue
		}
		for _, line := range bytes.Split(block, []byte("\n")) {
			if !bytes.HasPrefix(line, []byte("# labels: ")) {
				continue
			}
			var labels map[string]string
			if err := json.Unmarshal(bytes.TrimPrefix(line, []byte("# labels: ")), &labels); err != nil {
				return output.Bytes(), -1, err
			}
			if labels["nearmitra_fragment_case"] == label {
				found := false
				for _, profileLine := range strings.Split(string(block), "\n") {
					fields := strings.Fields(profileLine)
					if len(fields) > 1 && fields[1] == "@" {
						n, err := strconv.Atoi(fields[0])
						if err != nil {
							return output.Bytes(), -1, err
						}
						count += n
						found = true
						break
					}
				}
				if !found {
					return output.Bytes(), -1, errors.New("labelled decoder profile count absent")
				}
			}
		}
	}
	return output.Bytes(), count, nil
}

func writeExclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	closeErr := f.Close()
	return errors.Join(err, closeErr)
}

func TestFragmentProbe(t *testing.T) {
	root := os.Getenv("NEARMITRA_FRAGMENT_EVIDENCE")
	stage := os.Getenv("NEARMITRA_FRAGMENT_STAGE")
	if root == "" || (stage != "normal" && stage != "race" && stage != "historic-control") {
		t.Fatal("explicit diagnostic evidence root/stage required")
	}
	if runtime.Version() != "go1.26.12" || mcp.DefaultMaxLineLength != 16<<20 {
		t.Fatal("approved compiler/frame contract changed")
	}
	cases := []struct {
		name  string
		size  int
		chunk int
	}{
		{"exact_natural", mcp.DefaultMaxLineLength, 0},
		{"over_natural", mcp.DefaultMaxLineLength + 1, 0},
		{"exact_4096", mcp.DefaultMaxLineLength, 4096},
		{"over_4096", mcp.DefaultMaxLineLength + 1, 4096},
	}
	for _, tc := range cases {
		if stage == "historic-control" && tc.chunk != 4096 {
			continue
		}
		retirementEstablished := false
		t.Run(tc.name, func(t *testing.T) {
			runtime.GC()
			frame := paddedFrame(tc.size)
			caseRoot := filepath.Join(root, tc.name)
			if err := os.Mkdir(caseRoot, 0700); err != nil {
				t.Fatal(err)
			}
			beforeStack, beforeComplete := stackSnapshot()
			beforeOwners := decoderOwners(beforeStack)
			label := stage + "/" + tc.name
			_, labelledBefore, labelledBeforeErr := labelledDecoderSnapshot(label)
			reader := &fragmentReader{reader: strings.NewReader(frame), chunk: tc.chunk, startGate: make(chan struct{})}
			writer := &discardWriter{}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			goroutinesBefore := runtime.NumGoroutine()
			profileFile, err := os.OpenFile(filepath.Join(caseRoot, "cpu.pprof"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				t.Fatal(err)
			}
			if err := pprof.StartCPUProfile(profileFile); err != nil {
				profileFile.Close()
				t.Fatal(err)
			}
			profileStopped := false
			defer func() {
				if !profileStopped {
					pprof.StopCPUProfile()
					profileFile.Close()
				}
			}()
			transport := &mcp.IOTransport{
				Reader: reader, Writer: writer,
				MaxLineLength:  mcp.DefaultMaxLineLength,
				IncomingLimits: &mcp.IncomingLimits{MaxMessages: 16, MaxBytes: 32 << 20},
			}
			if stage == "historic-control" {
				transport.IncomingLimits = nil // Historical diagnostic only, never app options.
			}
			var connection mcp.Connection
			pprof.Do(context.Background(), pprof.Labels("nearmitra_fragment_case", label), func(ctx context.Context) {
				connection, err = transport.Connect(ctx)
			})
			if err != nil {
				t.Fatal(err)
			}
			defer connection.Close()
			runningStack, runningComplete := stackSnapshot()
			ownersAfterConnect := decoderOwners(runningStack)
			labelledRunningStack, labelledRunning, labelledRunningErr := labelledDecoderSnapshot(label)
			if err := writeExclusive(filepath.Join(caseRoot, "decoder-running-profile.txt"), labelledRunningStack); err != nil {
				t.Error(err)
			}
			readBytesBeforeGate := reader.bytes.Load()
			if readBytesBeforeGate != 0 {
				t.Error("decoder read input before diagnostic start gate")
			}
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			start := time.Now()
			reader.releaseGate()
			message, readErr := connection.Read(ctx)
			elapsed := time.Since(start)
			cancel()
			class := "other_error"
			if readErr == nil {
				class = "message"
			} else if errors.Is(readErr, context.DeadlineExceeded) {
				class = "context_deadline"
			} else if errors.Is(readErr, context.Canceled) {
				class = "context_canceled"
			} else if errors.Is(readErr, mcp.ErrIncomingLimit) {
				class = "aggregate_admission_limit"
			} else if readErr.Error() == "inbound JSON-RPC frame exceeded the configured maximum line length" {
				class = "frame_limit"
			}
			isPing := false
			if request, ok := message.(*jsonrpc.Request); ok {
				isPing = request.Method == "ping" && request.IsCall()
			}
			deadlineFailure := class == "context_deadline" || class == "context_canceled"
			if deadlineFailure {
				stack, complete := stackSnapshot()
				if err := writeExclusive(filepath.Join(caseRoot, "deadline-goroutines.txt"), stack); err != nil {
					t.Error(err)
				}
				if !complete {
					t.Error("deadline stack truncated")
				}
			}
			pprof.StopCPUProfile()
			profileStopped = true
			if err := profileFile.Close(); err != nil {
				t.Error(err)
			}
			closeStart := time.Now()
			closeErr := connection.Close()
			secondCloseErr := connection.Close()
			closeElapsed := time.Since(closeStart)
			// Public Close returning is not decoder retirement. In this isolated
			// process, verify the exact SDK decoder goroutine disappears relative
			// to baseline; retain the final full stack for independent inspection.
			retirementEnd := time.Now().Add(2 * time.Second)
			var finalStack []byte
			var finalComplete bool
			remainingOwners := -1
			labelledRemaining := -1
			var labelledFinal []byte
			var labelledFinalErr error
			for {
				finalStack, finalComplete = stackSnapshot()
				remainingOwners = decoderOwners(finalStack)
				labelledFinal, labelledRemaining, labelledFinalErr = labelledDecoderSnapshot(label)
				if (finalComplete && remainingOwners == beforeOwners && labelledFinalErr == nil && labelledRemaining == 0) || !time.Now().Before(retirementEnd) {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := writeExclusive(filepath.Join(caseRoot, "after-close-goroutines.txt"), finalStack); err != nil {
				t.Error(err)
			}
			if err := writeExclusive(filepath.Join(caseRoot, "decoder-after-close-profile.txt"), labelledFinal); err != nil {
				t.Error(err)
			}
			retired := beforeComplete && runningComplete && finalComplete && beforeOwners == 0 && ownersAfterConnect == 1 && remainingOwners == 0 && reader.activeReads.Load() == 0 && labelledBeforeErr == nil && labelledRunningErr == nil && labelledFinalErr == nil && labelledBefore == 0 && labelledRunning == 1 && labelledRemaining == 0
			retirementEstablished = retired
			runtime.ReadMemStats(&after)
			result := map[string]any{
				"stage": stage, "case": tc.name, "goVersion": runtime.Version(), "frameBytes": len(frame), "chunkBytes": tc.chunk,
				"readContextSeconds": 30, "elapsedSeconds": elapsed.Seconds(), "readClass": class, "readError": fmt.Sprint(readErr), "isPingCall": isPing,
				"initialReadGate": true, "readBytesBeforeGate": readBytesBeforeGate,
				"readerType": "instrumented strings.Reader, matching historical payload/helper shape", "readCalls": reader.calls.Load(), "readBytes": reader.bytes.Load(), "readerCopyWallNanos": reader.copyNanos.Load(),
				"readerCloseCalls": reader.closed.Load(), "writerCloseCalls": writer.closed.Load(), "activeReadsAfterClose": reader.activeReads.Load(), "postCloseReadCalls": reader.postCloseRead.Load(),
				"closeSeconds": closeElapsed.Seconds(), "closeError": fmt.Sprint(closeErr), "secondCloseError": fmt.Sprint(secondCloseErr),
				"decoderOwnersBefore": beforeOwners, "decoderOwnersAfterConnect": ownersAfterConnect, "decoderOwnersAfterClose": remainingOwners,
				"caseLabel": label, "labelledDecoderBefore": labelledBefore, "labelledDecoderRunning": labelledRunning, "labelledDecoderAfterClose": labelledRemaining,
				"labelSnapshotErrors":    []string{fmt.Sprint(labelledBeforeErr), fmt.Sprint(labelledRunningErr), fmt.Sprint(labelledFinalErr)},
				"completeStackSnapshots": beforeComplete && runningComplete && finalComplete, "decoderRetirementObserved": retired,
				"goroutinesBefore": goroutinesBefore, "goroutinesAfter": runtime.NumGoroutine(), "allocatedBytesDelta": after.TotalAlloc - before.TotalAlloc, "allocationsDelta": after.Mallocs - before.Mallocs,
				"frameLimitBytes": mcp.DefaultMaxLineLength, "aggregateLimitsConfigured": stage != "historic-control", "configuredLimits": transport.IncomingLimits,
				"deadlineFailure": deadlineFailure, "CPUProfile": "cpu.pprof", "physicalResources": 0, "providers": 0, "listeners": 0, "desktopIPC": 0,
				"measurementScope": "Initial Reader gate blocks input during Connect/setup snapshots, verified0bytes; release immediately after30s context/timer creation beforeRead. Caller atomics/closed-channel gate/CPUprofile/stack sampling/harnessGC costs included. Copywall isnotCPU. Not capacity/peakRAM/hardCPU/native-stop proof.",
				"admissionScope":   "Original padding lives in params; conservative encoded+detached backing accounting may separately reject an exact frame. Aggregate rejection is not ping compatibility, bytecap bypass, or historical parser performance clearance.",
				"retirementScope":  "Complete runtime stacks plus inherited case-labelled goroutine profiles verify this decoder present beforeRead and absent afterClose, with no active underlying Read. Caller deadline/Close alone is not completion; no native-worker claim.",
			}
			data, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := writeExclusive(filepath.Join(caseRoot, "result.json"), append(data, '\n')); err != nil {
				t.Fatal(err)
			}
			t.Logf("frame=%d chunk=%d elapsed=%s class=%s calls=%d bytes=%d decoderRetired=%v", len(frame), tc.chunk, elapsed, class, reader.calls.Load(), reader.bytes.Load(), retired)
			if deadlineFailure {
				t.Error("historical 30s read budget failed; retained as FAIL")
			}
			if closeErr != nil || secondCloseErr != nil || reader.closed.Load() != 1 || writer.closed.Load() != 1 || !retired {
				t.Error("owned transport closure/decoder retirement not established")
			}
			if tc.size > mcp.DefaultMaxLineLength {
				if class != "frame_limit" || message != nil || reader.bytes.Load() != int64(mcp.DefaultMaxLineLength) {
					t.Error("oversize byte-cap disposition failed")
				}
			} else if !deadlineFailure && class != "aggregate_admission_limit" && (readErr != nil || !isPing) {
				t.Error("exact-frame protocol disposition failed")
			}
		})
		if !retirementEstablished {
			t.Fatal("decoder retirement uncertain; stop before another case can contaminate profiles")
		}
	}
}
