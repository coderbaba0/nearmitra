package diagnosticlog

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
)

type fakeFile struct {
	data                  []byte
	sizeErr, writeErr     error
	syncErr, closeErr     error
	short                 bool
	writes, syncs, closes int
}

func (f *fakeFile) Size() (int64, error) { return int64(len(f.data)), f.sizeErr }
func (f *fakeFile) Write(p []byte) (int, error) {
	f.writes++
	if f.short {
		p = p[:len(p)/2]
	}
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	f.data = append(f.data, p...)
	return len(p), nil
}
func (f *fakeFile) Sync() error  { f.syncs++; return f.syncErr }
func (f *fakeFile) Close() error { f.closes++; return f.closeErr }

func fakeWriter(f *fakeFile, limit int64, warning *bytes.Buffer) *Writer {
	return &Writer{file: f, expected: int64(len(f.data)), limit: limit, warning: warning}
}

func TestWriterCompleteAppendAndNonDestructiveLimit(t *testing.T) {
	file := &fakeFile{data: []byte("old\n")}
	var warning bytes.Buffer
	w := fakeWriter(file, 8, &warning)
	if n, err := w.Write([]byte("new\n")); n != 4 || err != nil || string(file.data) != "old\nnew\n" || file.syncs != 1 {
		t.Fatal("complete append did not preserve and sync prior bytes")
	}
	for i := 0; i < 3; i++ {
		if n, err := w.Write([]byte("x")); n != 0 || !errors.Is(err, ErrLimit) {
			t.Fatal("full writer did not remain stopped")
		}
	}
	if string(file.data) != "old\nnew\n" || file.writes != 1 || warning.String() != warningText {
		t.Fatal("limit changed saved bytes, retried a write or repeated warning")
	}
}

func TestOversizeRecordDoesNotWritePrefixOrRetry(t *testing.T) {
	file := &fakeFile{data: []byte("prior")}
	var warning bytes.Buffer
	w := fakeWriter(file, 8, &warning)
	if n, err := w.Write([]byte("too-long")); n != 0 || !errors.Is(err, ErrLimit) {
		t.Fatal("oversize record was not rejected before writing")
	}
	if n, err := w.Write([]byte("x")); n != 0 || !errors.Is(err, ErrLimit) {
		t.Fatal("a stopped owner resumed appending")
	}
	if file.writes != 0 || string(file.data) != "prior" || warning.String() != warningText {
		t.Fatal("oversize record changed prior bytes or warning")
	}
}

func TestWriterUncertaintyLatchesAndRedacts(t *testing.T) {
	for _, scenario := range []string{"size failure", "changed size", "write failure", "short write", "sync failure"} {
		t.Run(scenario, func(t *testing.T) {
			private := errors.New("PRIVATE-PATH AND PROVIDER RESPONSE")
			file := &fakeFile{data: []byte("prior")}
			var warning bytes.Buffer
			w := fakeWriter(file, 64, &warning)
			switch scenario {
			case "size failure":
				file.sizeErr = private
			case "changed size":
				file.data = append(file.data, '!')
			case "write failure":
				file.writeErr = private
			case "short write":
				file.short = true
			case "sync failure":
				file.syncErr = private
			}
			if _, err := w.Write([]byte("record")); !errors.Is(err, ErrUnavailable) || strings.Contains(err.Error(), "PRIVATE") {
				t.Fatal("uncertainty did not return a static error")
			}
			before := append([]byte(nil), file.data...)
			calls := file.writes
			file.sizeErr, file.writeErr, file.syncErr, file.short = nil, nil, nil, false
			if n, err := w.Write([]byte("retry")); n != 0 || !errors.Is(err, ErrUnavailable) {
				t.Fatal("uncertain owner retried")
			}
			if !bytes.Equal(file.data, before) || file.writes != calls || warning.String() != warningText || !bytes.HasPrefix(file.data, []byte("prior")) {
				t.Fatal("failure lost prior bytes, retried or exposed error")
			}
		})
	}
}

func TestWriterConcurrentRecordsRespectLimit(t *testing.T) {
	file := &fakeFile{}
	var warning bytes.Buffer
	w := fakeWriter(file, 160, &warning)
	var group sync.WaitGroup
	for i := 0; i < 40; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if n, err := w.Write([]byte("one\n")); n != 4 || err != nil {
				t.Error("admitted complete record failed")
			}
		}()
	}
	group.Wait()
	if len(file.data) != 160 || bytes.Count(file.data, []byte("one\n")) != 40 || file.syncs != 40 || warning.Len() != 0 {
		t.Fatal("concurrent records were split, lost or not synced")
	}
	if _, err := w.Write([]byte("one\n")); !errors.Is(err, ErrLimit) || len(file.data) != 160 {
		t.Fatal("concurrent writer exceeded cap")
	}
}

func TestWriterCloseIsIdempotentAndSanitized(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "failure"}[fail], func(t *testing.T) {
			file := &fakeFile{}
			if fail {
				file.closeErr = errors.New("PRIVATE")
			}
			var warning bytes.Buffer
			w := fakeWriter(file, 32, &warning)
			err := w.Close()
			if fail && !errors.Is(err, ErrUnavailable) || !fail && err != nil {
				t.Fatal("close outcome changed")
			}
			if err := w.Close(); err != nil || file.closes != 1 {
				t.Fatal("close was not idempotent")
			}
			if n, err := w.Write([]byte("closed")); n != 0 || !errors.Is(err, ErrUnavailable) || file.writes != 0 {
				t.Fatal("closed writer wrote")
			}
			if fail && warning.String() != warningText || !fail && warning.Len() != 0 {
				t.Fatal("unexpected close warning")
			}
		})
	}
}

func TestNilAndZeroWriterFailClosed(t *testing.T) {
	for _, w := range []*Writer{nil, {}} {
		if n, err := w.Write([]byte("record")); n != 0 || !errors.Is(err, ErrUnavailable) {
			t.Fatal("uninitialized writer did not fail closed")
		}
		if err := w.Close(); err != nil {
			t.Fatal("uninitialized close failed")
		}
	}
}
