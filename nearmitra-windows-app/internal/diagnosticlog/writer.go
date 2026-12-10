// Package diagnosticlog bounds local diagnostic appends without rotating,
// truncating or deleting existing files. It is not a recording store.
package diagnosticlog

import (
	"errors"
	"io"
	"sync"
)

const MaxBytes int64 = 8 << 20

var (
	ErrUnavailable = errors.New("diagnostic log writing stopped")
	ErrLimit       = errors.New("diagnostic log size limit reached; appending stopped")
)

const warningText = "NearMitra diagnostic log writing stopped; existing logs were retained.\n"

type appendFile interface {
	Size() (int64, error)
	Write([]byte) (int, error)
	Sync() error
	Close() error
}

// Writer owns one append handle. An uncertain append, changed file, full file
// or sync failure permanently stops further writes for this owner. An actual
// native write failure can leave a partial NEW record; old bytes are never
// rewritten or removed, and no retry is attempted.
type Writer struct {
	mu       sync.Mutex
	file     appendFile
	limit    int64
	expected int64
	warning  io.Writer
	blocked  error
	closed   bool
	warned   bool
}

// Open creates an absent leaf or opens an existing ordinary local file for
// append. It never creates directories. Unsupported or oversized files are
// retained. Errors and the optional one-time warning contain no path/content.
func Open(path string, limit int64, warning io.Writer) (*Writer, error) {
	if limit <= 0 {
		warn(warning)
		return nil, ErrUnavailable
	}
	file, size, err := openFile(path, limit)
	if err != nil {
		warn(warning)
		return nil, err
	}
	return &Writer{file: file, limit: limit, expected: size, warning: warning}, nil
}

func warn(destination io.Writer) {
	if destination != nil {
		_, _ = io.WriteString(destination, warningText)
	}
}

func (w *Writer) stop(err error) error {
	w.blocked = err
	if !w.warned {
		w.warned = true
		warn(w.warning)
	}
	return err
}

func (w *Writer) Write(p []byte) (int, error) {
	if w == nil {
		return 0, ErrUnavailable
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.file == nil {
		return 0, ErrUnavailable
	}
	if w.blocked != nil {
		return 0, w.blocked
	}
	if len(p) == 0 {
		return 0, nil
	}
	size, err := w.file.Size()
	if err != nil || size != w.expected || size < 0 {
		return 0, w.stop(ErrUnavailable)
	}
	if size > w.limit || int64(len(p)) > w.limit-size {
		return 0, w.stop(ErrLimit)
	}
	n, err := w.file.Write(p)
	if err != nil || n != len(p) {
		return n, w.stop(ErrUnavailable)
	}
	w.expected += int64(n)
	if err := w.file.Sync(); err != nil {
		return n, w.stop(ErrUnavailable)
	}
	return n, nil
}

func (w *Writer) Close() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	if w.file == nil {
		return nil
	}
	if err := w.file.Close(); err != nil {
		return w.stop(ErrUnavailable)
	}
	return nil
}
