package transfer

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type receiveFixtureReader struct {
	input      io.Reader
	reads      int
	largest    int
	cancelAt   int
	beforeStop func()
	cancel     context.CancelFunc
}

func (r *receiveFixtureReader) Read(data []byte) (int, error) {
	r.reads++
	if len(data) > r.largest {
		r.largest = len(data)
	}
	if len(data) > 4096 {
		data = data[:4096]
	}
	n, err := r.input.Read(data)
	if r.reads == r.cancelAt {
		if r.beforeStop != nil {
			r.beforeStop()
		}
		r.cancel()
	}
	return n, err
}

func requireReceiveEntries(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(names) {
		t.Fatalf("unexpected received files or staging artifacts: entries=%v error=%v", entries, err)
	}
	for i, name := range names {
		if entries[i].Name() != name {
			t.Fatalf("unexpected received artifact: %q, want %q", entries[i].Name(), name)
		}
	}
}

func TestReceiveContextPreCanceledDoesNotCreateRootOrRead(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		for _, input := range []struct {
			name   string
			folder bool
			size   int64
		}{{"payload.txt", false, 1}, {"zero.txt", false, 0}, {"empty.zip", true, 0}, {"", false, 0}} {
			t.Run(input.name+map[bool]string{false: "/cancel", true: "/deadline"}[deadline], func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				want := context.Canceled
				if deadline {
					cancel()
					ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Hour))
					want = context.DeadlineExceeded
				} else {
					cancel()
				}
				defer cancel()
				root := filepath.Join(t.TempDir(), "not-created")
				r := &receiveFixtureReader{input: strings.NewReader("x")}
				path, err := StoreReceivedFileContext(ctx, root, input.name, input.folder, r, input.size)
				if path != "" || !errors.Is(err, want) || r.reads != 0 {
					t.Fatalf("pre-cancelled receive did work: path=%q error=%v reads=%d", path, err, r.reads)
				}
				if _, err := os.Lstat(root); !os.IsNotExist(err) {
					t.Fatal("pre-cancelled receive created its root")
				}
			})
		}
	}
}

func TestReceiveContextMidStageCancellationRemovesPartial(t *testing.T) {
	root := t.TempDir()
	const sentinel = "existing synthetic content"
	if err := os.WriteFile(filepath.Join(root, "payload.txt"), []byte(sentinel), 0644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	observedPartial := int64(0)
	data := bytes.Repeat([]byte("s"), 128*1024)
	r := &receiveFixtureReader{input: bytes.NewReader(data), cancelAt: 3, cancel: cancel}
	r.beforeStop = func() {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".receive-") {
				info, err := os.Stat(filepath.Join(root, entry.Name()))
				if err != nil {
					t.Fatal(err)
				}
				observedPartial = info.Size()
			}
		}
	}
	path, err := StoreReceivedFileContext(ctx, root, "payload.txt", false, r, int64(len(data)))
	if path != "" || !errors.Is(err, context.Canceled) || r.reads != 3 || observedPartial <= 0 || r.largest > 32*1024 {
		t.Fatalf("staging cancellation failed: path=%q error=%v reads=%d partial=%d chunk=%d", path, err, r.reads, observedPartial, r.largest)
	}
	requireReceiveEntries(t, root, "payload.txt")
	before, err := os.ReadFile(filepath.Join(root, "payload.txt"))
	if err != nil || string(before) != sentinel {
		t.Fatal("cancelled staging changed the existing file")
	}
}

func TestReceiveContextFinalInputReadCancellationDoesNotPublish(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := &receiveFixtureReader{input: strings.NewReader("exact"), cancelAt: 1, cancel: cancel}
	path, err := StoreReceivedFileContext(ctx, root, "final.txt", false, r, 5)
	if path != "" || !errors.Is(err, context.Canceled) || r.reads != 1 {
		t.Fatalf("cancelled final read was published: path=%q error=%v reads=%d", path, err, r.reads)
	}
	requireReceiveEntries(t, root)
}

// This fixture cancels a real context on an observable file lifecycle condition,
// rather than depending on the implementation's number of Err calls.
type receiveConditionContext struct {
	context.Context
	cancel context.CancelFunc
	when   func() bool
}

func (c *receiveConditionContext) Err() error {
	if c.Context.Err() == nil && c.when() {
		c.cancel()
	}
	return c.Context.Err()
}

func TestReceiveContextCancellationDuringZIPDoesNotPublishFolder(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "batch"), 0755); err != nil {
		t.Fatal(err)
	}
	const sentinel = "existing batch must survive"
	sentinelPath := filepath.Join(root, "batch", "keep.txt")
	if err := os.WriteFile(sentinelPath, []byte(sentinel), 0644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	observedExpanded := int64(0)
	condition := &receiveConditionContext{Context: ctx, cancel: cancel}
	condition.when = func() bool {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".folder-") {
				info, err := os.Stat(filepath.Join(root, entry.Name(), "lane", "large.bin"))
				if err == nil && info.Size() > 0 {
					observedExpanded = info.Size()
					return true
				}
			}
		}
		return false
	}
	data := archive(t, "lane/large.bin", strings.Repeat("z", 128*1024))
	path, err := StoreReceivedFileContext(condition, root, "batch.zip", true, bytes.NewReader(data), int64(len(data)))
	if path != "" || !errors.Is(err, context.Canceled) || observedExpanded == 0 || observedExpanded > 32*1024 {
		t.Fatalf("ZIP cancellation failed: path=%q error=%v expanded=%d", path, err, observedExpanded)
	}
	requireReceiveEntries(t, root, "batch")
	content, err := os.ReadFile(sentinelPath)
	if err != nil || string(content) != sentinel {
		t.Fatal("cancelled ZIP extraction changed the existing batch")
	}
}

func TestReceiveContextCancellationDuringFinalCopyPreservesExistingFile(t *testing.T) {
	root := t.TempDir()
	const sentinel = "existing synthetic file"
	if err := os.WriteFile(filepath.Join(root, "payload.txt"), []byte(sentinel), 0644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	observed := int64(0)
	condition := &receiveConditionContext{Context: ctx, cancel: cancel, when: func() bool {
		info, err := os.Stat(filepath.Join(root, "payload (1).txt"))
		if err == nil && info.Size() > 0 {
			observed = info.Size()
			return true
		}
		return false
	}}
	data := bytes.Repeat([]byte("c"), 128*1024)
	path, err := StoreReceivedFileContext(condition, root, "payload.txt", false, bytes.NewReader(data), int64(len(data)))
	if path != "" || !errors.Is(err, context.Canceled) || observed == 0 || observed > 32*1024 {
		t.Fatalf("final-copy cancellation failed: path=%q error=%v copied=%d", path, err, observed)
	}
	requireReceiveEntries(t, root, "payload.txt")
	before, err := os.ReadFile(filepath.Join(root, "payload.txt"))
	if err != nil || string(before) != sentinel {
		t.Fatal("cancelled final copy changed the pre-existing destination")
	}
}

func TestReceiveContextEmptyZIPCancellationDoesNotPublish(t *testing.T) {
	root := t.TempDir()
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	condition := &receiveConditionContext{Context: ctx, cancel: cancel, when: func() bool {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".folder-") {
				return true
			}
		}
		return false
	}}
	path, err := StoreReceivedFileContext(condition, root, "empty.zip", true, bytes.NewReader(data.Bytes()), int64(data.Len()))
	if path != "" || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled empty ZIP was published: path=%q error=%v", path, err)
	}
	requireReceiveEntries(t, root)
}

func TestReceiveContextZeroByteCancellationAfterStagingDoesNotPublish(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	condition := &receiveConditionContext{Context: ctx, cancel: cancel, when: func() bool {
		entries, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".receive-") {
				return true
			}
		}
		return false
	}}
	r := &receiveFixtureReader{input: strings.NewReader("must not be read")}
	path, err := StoreReceivedFileContext(condition, root, "zero.txt", false, r, 0)
	if path != "" || !errors.Is(err, context.Canceled) || r.reads != 0 {
		t.Fatalf("zero-byte receive bypassed cancellation: path=%q error=%v reads=%d", path, err, r.reads)
	}
	requireReceiveEntries(t, root)
}

func TestReceiveContextCollisionSearchChecksCancellationBetweenCandidates(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"payload.txt", "payload (1).txt", "payload (2).txt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0644); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	checks := 0
	condition := &receiveConditionContext{Context: ctx, cancel: cancel, when: func() bool {
		checks++
		return checks == 3
	}}
	path, err := uniquePathContext(condition, root, "payload.txt")
	if path != "" || !errors.Is(err, context.Canceled) || checks != 3 {
		t.Fatalf("collision search ignored cancellation: path=%q error=%v checks=%d", path, err, checks)
	}
	requireReceiveEntries(t, root, "payload (1).txt", "payload (2).txt", "payload.txt")
}

func TestReceiveContextCancellationRacingFolderPublicationDoesNotDeleteCommittedResult(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	target := filepath.Join(root, "batch")
	condition := &receiveConditionContext{Context: ctx, cancel: cancel, when: func() bool {
		info, err := os.Stat(target)
		return err == nil && info.IsDir()
	}}
	data := archive(t, "value.txt", "completed synthetic batch")
	path, err := StoreReceivedFileContext(condition, root, "batch.zip", true, bytes.NewReader(data), int64(len(data)))
	if path != target || !errors.Is(err, context.Canceled) {
		t.Fatalf("publication race lost its path/error: path=%q error=%v", path, err)
	}
	content, err := os.ReadFile(filepath.Join(target, "value.txt"))
	if err != nil || string(content) != "completed synthetic batch" {
		t.Fatal("post-publication cancellation deleted or changed the committed result")
	}
	requireReceiveEntries(t, root, "batch")
}

func TestReceiveContextHealthyPreservesLegacyValues(t *testing.T) {
	for _, input := range []struct {
		name   string
		folder bool
		data   []byte
		leaf   string
		want   string
	}{{"plain.txt", false, []byte("plain"), "", "plain"}, {"zero.txt", false, nil, "", ""}, {"PhoneFolder", true, archive(t, "nested/value.txt", "folder"), "nested/value.txt", "folder"}} {
		t.Run(input.name, func(t *testing.T) {
			for _, legacy := range []bool{false, true} {
				root := t.TempDir()
				var path string
				var err error
				if legacy {
					path, err = StoreReceivedFile(root, input.name, input.folder, bytes.NewReader(input.data), int64(len(input.data)))
				} else {
					path, err = StoreReceivedFileContext(context.Background(), root, input.name, input.folder, bytes.NewReader(input.data), int64(len(input.data)))
				}
				if err != nil || filepath.Base(path) != input.name {
					t.Fatalf("healthy receive changed legacy identity: path=%q error=%v", path, err)
				}
				if input.folder {
					path = filepath.Join(path, filepath.FromSlash(input.leaf))
				}
				data, err := os.ReadFile(path)
				if err != nil || string(data) != input.want {
					t.Fatalf("healthy receive changed payload: %q error=%v", data, err)
				}
			}
		})
	}
}

func TestReceiveContextDoesNotClaimToInterruptBlockedReader(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	var once sync.Once
	releaseRead := func() { once.Do(func() { close(release) }) }
	t.Cleanup(func() {
		releaseRead()
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			t.Error("owned blocked reader did not finish after release")
		}
	})
	result := make(chan error, 1)
	go func() {
		defer close(finished)
		_, err := StoreReceivedFileContext(ctx, root, "blocked.txt", false, receiveBlockedReader{entered, release}, 1)
		result <- err
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("fixture never entered its owned blocking reader")
	}
	cancel()
	select {
	case err := <-result:
		t.Fatalf("receive returned before its blocked reader was released: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	releaseRead()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("released reader ignored cancellation: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("receive did not observe cancellation after read returned")
	}
	requireReceiveEntries(t, root)
}

type receiveBlockedReader struct {
	entered chan struct{}
	release chan struct{}
}

func (r receiveBlockedReader) Read(data []byte) (int, error) {
	close(r.entered)
	<-r.release
	data[0] = 'x'
	return 1, io.EOF
}
