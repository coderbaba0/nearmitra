package transfer

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type archiveContextOutput struct {
	bytes.Buffer
	writes, closes     int
	writeErr, closeErr error
	onWrite            func()
	onClose            func()
	order              *[]string
}

func (o *archiveContextOutput) Write(p []byte) (int, error) {
	o.writes++
	if o.order != nil {
		*o.order = append(*o.order, "write")
	}
	if o.onWrite != nil {
		o.onWrite()
	}
	if o.writeErr != nil {
		return 0, o.writeErr
	}
	return o.Buffer.Write(p)
}

func (o *archiveContextOutput) Close() error {
	o.closes++
	if o.order != nil {
		*o.order = append(*o.order, "close")
	}
	if o.onClose != nil {
		o.onClose()
	}
	return o.closeErr
}

func TestArchiveContextPreCancelledDoesNotCreateOrTruncate(t *testing.T) {
	root := t.TempDir()
	for _, exists := range []bool{false, true} {
		t.Run(map[bool]string{true: "existing", false: "absent"}[exists], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "experiment.zip")
			if exists {
				if err := os.WriteFile(path, []byte("previous contents"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := zipFolderContext(ctx, root, path); !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled archive dispatched", err)
			}
			data, err := os.ReadFile(path)
			if exists && (err != nil || string(data) != "previous contents") || !exists && !os.IsNotExist(err) {
				t.Fatal("cancelled archive changed its destination", err)
			}
		})
	}
}

func TestArchiveContextOwnsOutputOnInvalidOrCancelledContext(t *testing.T) {
	for _, name := range []string{"nil", "cancelled", "expired"} {
		t.Run(name, func(t *testing.T) {
			var ctx context.Context
			var want error = errArchiveContext
			if name == "cancelled" {
				c, cancel := context.WithCancel(context.Background())
				cancel()
				ctx = c
				want = context.Canceled
			}
			if name == "expired" {
				c, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
				defer cancel()
				ctx = c
				want = context.DeadlineExceeded
			}
			closeErr := errors.New("synthetic output close failure")
			out := &archiveContextOutput{closeErr: closeErr}
			err := writeFolderArchiveLimitContext(ctx, "missing-path", out, 1000)
			if !errors.Is(err, want) || !errors.Is(err, closeErr) || !isArchiveCleanupFailure(err) || out.closes != 1 || out.writes != 0 {
				t.Fatal("pre-cancelled output ownership lost", err, out.closes, out.writes)
			}
		})
	}
}

func TestArchiveContextFinalizesZIPBeforeOutputClose(t *testing.T) {
	order := []string{}
	closeErr := errors.New("synthetic output close failure")
	zipErr := errors.New("synthetic ZIP finalization failure")
	out := &archiveContextOutput{order: &order, writeErr: zipErr, closeErr: closeErr}
	err := writeFolderArchiveLimitContext(context.Background(), t.TempDir(), out, 1000)
	if !reflect.DeepEqual(order, []string{"write", "close"}) || out.closes != 1 || !errors.Is(err, zipErr) || !errors.Is(err, closeErr) || !isArchiveCleanupFailure(err) {
		t.Fatal("ZIP/output finalization order or joined causes lost", order, err)
	}
	if err.Error() != zipErr.Error()+"\n"+closeErr.Error() {
		t.Fatal("legacy finalization error text changed", err)
	}
	plain := &archiveContextOutput{writeErr: zipErr}
	if err := writeFolderArchiveLimitContext(context.Background(), t.TempDir(), plain, 1000); !errors.Is(err, zipErr) || isArchiveCleanupFailure(err) {
		t.Fatal("ZIP write failure was incorrectly treated as handle-close uncertainty", err)
	}
}

func TestArchiveContextValidArchiveAndQuotaBounds(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sizes []int
		limit int64
		fail  bool
	}{
		{"exact", []int{500, 500}, 1000, false},
		{"single-file", []int{1001}, 1000, true},
		{"source-total", []int{600, 600}, 1000, true},
		{"ZIP-overhead", nil, 10, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := t.TempDir()
			for i, n := range tc.sizes {
				if err := os.WriteFile(filepath.Join(src, string(rune('a'+i))+".txt"), bytes.Repeat([]byte("x"), n), 0600); err != nil {
					t.Fatal(err)
				}
			}
			out := new(archiveContextOutput)
			err := writeFolderArchiveLimitContext(context.Background(), src, out, tc.limit)
			if errors.Is(err, ErrTransferLimit) != tc.fail || !tc.fail && err != nil || out.closes != 1 || int64(out.Len()) > tc.limit {
				t.Fatal("archive exceeded existing source/compressed quota", err, out.Len(), out.closes)
			}
			if !tc.fail {
				z, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
				if err != nil || len(z.File) != len(tc.sizes) {
					t.Fatal("valid archive lost entries", err)
				}
				for i, f := range z.File {
					rc, err := f.Open()
					if err != nil {
						t.Fatal(err)
					}
					data, readErr := io.ReadAll(rc)
					closeErr := rc.Close()
					if errors.Join(readErr, closeErr) != nil || len(data) != tc.sizes[i] {
						t.Fatal("archive content changed", readErr, closeErr)
					}
				}
			}
		})
	}
}

func TestArchiveContextCancellationDuringZIPFinalization(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := &archiveContextOutput{onWrite: cancel}
	err := writeFolderArchiveLimitContext(ctx, t.TempDir(), out, 1000)
	if !errors.Is(err, context.Canceled) || out.closes != 1 || out.writes != 1 || isArchiveCleanupFailure(err) {
		t.Fatal("finalization cancellation became successful cleanup or lost output close", err, out.writes, out.closes)
	}
}

func TestArchiveContextBlockedCloseStaysOnCallerStack(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, release, returned, finished := make(chan struct{}), make(chan struct{}), make(chan error, 1), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	out := &archiveContextOutput{onClose: func() { close(entered); <-release }}
	defer func() {
		unblock()
		select {
		case <-finished:
		case <-time.After(time.Second):
			t.Error("archive close did not finish")
		}
	}()
	src := t.TempDir()
	go func() {
		defer close(finished)
		returned <- writeFolderArchiveLimitContext(ctx, src, out, 1000)
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("output Close not reached")
	}
	cancel()
	select {
	case <-returned:
		t.Fatal("cancel detached an unfinished native Close")
	case <-time.After(15 * time.Millisecond):
	}
	unblock()
	select {
	case err := <-returned:
		if !errors.Is(err, context.Canceled) || out.closes != 1 {
			t.Fatal("cancel during Close became success", err, out.closes)
		}
	case <-time.After(time.Second):
		t.Fatal("Close release did not finish archive")
	}
}

type archiveFastInput struct {
	*bytes.Reader
	closes   int
	closeErr error
	onRead   func()
}

func (r *archiveFastInput) Read(p []byte) (int, error) {
	if r.onRead != nil {
		r.onRead()
	}
	return r.Reader.Read(p)
}
func (r *archiveFastInput) Close() error { r.closes++; return r.closeErr }
func (*archiveFastInput) WriteTo(io.Writer) (int64, error) {
	panic("WriterTo bypassed archive context/budget")
}

type archiveFastOutput struct{ bytes.Buffer }

func (*archiveFastOutput) ReadFrom(io.Reader) (int64, error) {
	panic("ReaderFrom bypassed archive context/budget")
}

func TestArchiveContextCopyCannotBypassBudgetOrCancellation(t *testing.T) {
	t.Run("budget", func(t *testing.T) {
		in := &archiveFastInput{Reader: bytes.NewReader(bytes.Repeat([]byte("x"), 1001))}
		out := new(archiveFastOutput)
		remaining := int64(1000)
		err := copyArchiveInputContext(context.Background(), in, out, &remaining)
		if !errors.Is(err, ErrTransferLimit) || out.Len() != 1000 || remaining != 0 || in.closes != 1 {
			t.Fatal("copy fast path bypassed byte budget", err, out.Len(), remaining, in.closes)
		}
	})
	t.Run("cancelled-read-and-close-error", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		closeErr := errors.New("synthetic source close failure")
		in := &archiveFastInput{Reader: bytes.NewReader([]byte("must not be written")), onRead: cancel, closeErr: closeErr}
		out := new(archiveFastOutput)
		remaining := int64(1000)
		err := copyArchiveInputContext(ctx, in, out, &remaining)
		if !errors.Is(err, context.Canceled) || !errors.Is(err, closeErr) || !isArchiveCleanupFailure(err) || out.Len() != 0 || in.closes != 1 {
			t.Fatal("cancelled native Read forwarded data or lost source Close", err, out.Len(), in.closes)
		}
	})
}

func TestArchiveContextWalkFailureStillClosesOutput(t *testing.T) {
	out := new(archiveContextOutput)
	err := writeFolderArchiveLimitContext(context.Background(), filepath.Join(t.TempDir(), "missing"), out, 1000)
	if !errors.Is(err, os.ErrNotExist) || out.closes != 1 || out.writes != 1 || isArchiveCleanupFailure(err) {
		t.Fatal("walk failure lost legacy ZIP finalization/output cleanup", err, out.closes, out.writes)
	}
}

func TestArchiveContextOwnedZIPOrHookPanicFaultsBeforeBlockedOutputClose(t *testing.T) {
	for _, hookPanics := range []bool{false, true} {
		t.Run(map[bool]string{true: "fault-hook-panic", false: "ZIP-panic"}[hookPanics], func(t *testing.T) {
			entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
			returned := make(chan any, 1)
			original := errors.New("original synthetic ZIP panic")
			var faults atomic.Int32
			var once sync.Once
			unblock := func() { once.Do(func() { close(release) }) }
			out := &archiveContextOutput{
				onWrite: func() { panic(original) },
				onClose: func() { close(entered); <-release },
			}
			src := t.TempDir() // Empty: the writer panics during ZIP.Close.
			defer func() {
				unblock()
				select {
				case <-finished:
				case <-time.After(time.Second):
					t.Error("panicking archive was not joined")
				}
			}()
			go func() {
				defer close(finished)
				defer func() { returned <- recover() }()
				_ = writeFolderArchiveOwnedContext(context.Background(), src, out, 1000, func() {
					faults.Add(1)
					if hookPanics {
						panic("diagnostic hook must not replace action panic")
					}
				})
			}()
			select {
			case <-entered:
			case <-time.After(time.Second):
				t.Fatal("native output Close not reached")
			}
			if faults.Load() != 1 {
				t.Fatal("fault admission was not closed before native output Close")
			}
			select {
			case <-returned:
				t.Fatal("archive panic detached unfinished Close")
			case <-time.After(15 * time.Millisecond):
			}
			unblock()
			select {
			case p := <-returned:
				if p != original || out.closes != 1 {
					t.Fatal("original panic or exact output Close lost", p, out.closes)
				}
			case <-time.After(time.Second):
				t.Fatal("archive did not finish after Close returned")
			}
		})
	}
}

type archivePanicInput struct {
	original any
	entered  chan struct{}
	release  <-chan struct{}
	closes   atomic.Int32
}

func (r *archivePanicInput) Read([]byte) (int, error) { panic(r.original) }
func (r *archivePanicInput) Close() error             { r.closes.Add(1); close(r.entered); <-r.release; return nil }

func TestArchiveContextOwnedReadPanicFaultsBeforeBlockedSourceClose(t *testing.T) {
	entered, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	returned := make(chan any, 1)
	original := errors.New("original synthetic source Read panic")
	source := &archivePanicInput{original: original, entered: entered, release: release}
	var faults atomic.Int32
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer func() {
		unblock()
		select {
		case <-finished:
		case <-time.After(time.Second):
			t.Error("source Close did not finish")
		}
	}()
	go func() {
		defer close(finished)
		defer func() { returned <- recover() }()
		remaining := int64(1000)
		_ = copyArchiveInputOwnedContext(context.Background(), source, new(bytes.Buffer), &remaining, func() { faults.Add(1) })
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("native source Close not reached")
	}
	if faults.Load() != 1 {
		t.Fatal("read panic reached source Close before fault admission")
	}
	select {
	case <-returned:
		t.Fatal("read panic detached unfinished source Close")
	case <-time.After(15 * time.Millisecond):
	}
	unblock()
	select {
	case p := <-returned:
		if p != original || source.closes.Load() != 1 {
			t.Fatal("source panic was replaced or source Close repeated", p)
		}
	case <-time.After(time.Second):
		t.Fatal("source cleanup never finished")
	}
}

func TestArchiveContextOwnedCleanupPanicsKeepOriginalPrecedence(t *testing.T) {
	original := errors.New("original synthetic ZIP panic")
	var faults atomic.Int32
	out := &archiveContextOutput{onWrite: func() { panic(original) }, onClose: func() { panic("secondary synthetic output Close panic") }}
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		_ = writeFolderArchiveOwnedContext(context.Background(), t.TempDir(), out, 1000, func() { faults.Add(1) })
	}()
	if recovered != original || faults.Load() != 1 || out.closes != 1 {
		t.Fatal("cleanup panic replaced original action or repeated native Close", recovered, faults.Load(), out.closes)
	}
}

func TestArchiveContextRejectsObservedSourceSymlinkBeforeHeader(t *testing.T) {
	for _, directory := range []bool{false, true} {
		t.Run(map[bool]string{false: "file", true: "directory"}[directory], func(t *testing.T) {
			root := t.TempDir()
			selected := filepath.Join(root, "selected")
			outside := filepath.Join(root, "outside")
			for _, dir := range []string{selected, outside} {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			const publicFixture = "PUBLIC synthetic bytes outside the selected folder"
			publicFile := filepath.Join(outside, "public.txt")
			if err := os.WriteFile(publicFile, []byte(publicFixture), 0600); err != nil {
				t.Fatal(err)
			}
			target, name := publicFile, "alias.txt"
			if directory {
				target, name = outside, "alias-directory"
			}
			link := filepath.Join(selected, name)
			if err := os.Symlink(target, link); err != nil {
				// A skipped real-link fixture is not link/reparse containment
				// evidence. Never enable privileges or mutate global settings.
				if runtime.GOOS == "windows" && (errors.Is(err, syscall.Errno(1314)) || errors.Is(err, syscall.Errno(50)) || errors.Is(err, syscall.Errno(1))) {
					t.Skipf("actual temporary symlink unavailable: OS cause=%v; no containment PASS", errors.Unwrap(err))
				}
				t.Fatal(err)
			}
			info, err := os.Lstat(link)
			if err != nil || info.Mode()&os.ModeSymlink == 0 {
				t.Fatal("fixture did not create an actual observed source symlink", err)
			}
			out := new(archiveContextOutput)
			archiveErr := writeFolderArchiveLimitContext(context.Background(), selected, out, 4096)
			reader, zipErr := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
			if zipErr != nil || out.closes != 1 {
				t.Fatal("rejected source lost valid empty ZIP/output cleanup", zipErr, out.closes)
			}
			copiedPublicBytes := false
			for _, entry := range reader.File {
				source, err := entry.Open()
				if err != nil {
					t.Fatal(err)
				}
				data, readErr := io.ReadAll(source)
				closeErr := source.Close()
				if errors.Join(readErr, closeErr) != nil {
					t.Fatal(readErr, closeErr)
				}
				copiedPublicBytes = copiedPublicBytes || bytes.Equal(data, []byte(publicFixture))
			}
			if archiveErr == nil || len(reader.File) != 0 || copiedPublicBytes {
				t.Fatal("observed source symlink reached a ZIP header/target read", archiveErr, len(reader.File), copiedPublicBytes)
			}
			got, readErr := os.ReadFile(publicFile)
			if readErr != nil || string(got) != publicFixture {
				t.Fatal("read-only public target fixture changed", readErr)
			}
		})
	}
}

func TestArchiveContextSourceTypeGuardPreservesRegularEntries(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	const content = "ordinary generated file remains compatible"
	if err := os.WriteFile(filepath.Join(root, "nested", "value.txt"), []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	out := new(archiveContextOutput)
	if err := writeFolderArchiveLimitContext(context.Background(), root, out, 4096); err != nil || out.closes != 1 {
		t.Fatal("regular folder rejected or output lifetime changed", err, out.closes)
	}
	reader, err := zip.NewReader(bytes.NewReader(out.Bytes()), int64(out.Len()))
	if err != nil || len(reader.File) != 2 || reader.File[0].Name != "nested/" || reader.File[1].Name != "nested/value.txt" {
		t.Fatal("regular archive names/order changed", err)
	}
	source, err := reader.File[1].Open()
	if err != nil {
		t.Fatal(err)
	}
	data, readErr := io.ReadAll(source)
	closeErr := source.Close()
	if errors.Join(readErr, closeErr) != nil || string(data) != content {
		t.Fatal("regular file content changed", readErr, closeErr)
	}
}
