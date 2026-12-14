package transfer

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

var errArchiveContext = errors.New("archive context is required")
var errArchiveSourceType = errors.New("archive source contains an unsupported file type")

// A failed native Close does not establish that the handle was released. Keep
// its existing message/cause while allowing the retained sender to distinguish
// cleanup uncertainty from an ordinary walk, ZIP, quota or cancellation error.
type archiveCleanupError struct{ cause error }

func (e *archiveCleanupError) Error() string { return e.cause.Error() }
func (e *archiveCleanupError) Unwrap() error { return e.cause }

func isArchiveCleanupFailure(err error) bool {
	var failure *archiveCleanupError
	return errors.As(err, &failure)
}

func archiveCloseError(err error) error {
	if err == nil {
		return nil
	}
	return &archiveCleanupError{cause: err}
}

// No WriterTo/ReaderFrom methods are exposed: every copied chunk reaches the
// context and existing byte-budget checks, including ZIP finalization writes.
type archiveContextReader struct {
	ctx   context.Context
	input io.Reader
}

func (r *archiveContextReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.input.Read(data)
	return n, archiveCancellation(r.ctx, err)
}

type archiveContextWriter struct {
	ctx    context.Context
	output io.Writer
}

func (w *archiveContextWriter) Write(data []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := w.output.Write(data)
	return n, archiveCancellation(w.ctx, err)
}

func archiveCancellation(ctx context.Context, err error) error {
	if ctx != nil {
		if cancelled := ctx.Err(); cancelled != nil && !errors.Is(err, cancelled) {
			return errors.Join(err, cancelled)
		}
	}
	return err
}

func zipFolderContext(ctx context.Context, src, destZip string) error {
	return zipFolderOwnedContext(ctx, src, destZip, nil)
}

func zipFolderOwnedContext(ctx context.Context, src, destZip string, onFault func()) error {
	if ctx == nil {
		return errArchiveContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	output, err := os.Create(destZip)
	if err != nil {
		return archiveCancellation(ctx, err)
	}
	return writeFolderArchiveOwnedContext(ctx, src, output, MaxTransferBytes, onFault)
}

// This function owns the supplied output even if its context is invalid or
// already cancelled. Native reads/closes stay on the caller stack; cancellation
// prevents subsequent work but cannot claim an in-flight native call has ended.
func writeFolderArchiveLimitContext(ctx context.Context, src string, output io.WriteCloser, limit int64) (err error) {
	return writeFolderArchiveOwnedContext(ctx, src, output, limit, nil)
}

// The short fault notification closes the owning runtime's admission before
// potentially blocking cleanup. It cannot replace the original panic or skip
// the real ZIP/output cleanup if a diagnostic hook itself panics.
func archiveFaultHook(onFault func()) func() {
	if onFault == nil {
		return nil
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			defer func() { _ = recover() }()
			onFault()
		})
	}
}

func signalArchiveFault(onFault func()) {
	if onFault != nil {
		onFault()
	}
}

func attemptArchiveCleanup(close func() error, onFault func()) (err error, panicked any) {
	defer func() {
		if p := recover(); p != nil {
			panicked = p
			signalArchiveFault(onFault)
		}
	}()
	err = close()
	return err, nil
}

func writeFolderArchiveOwnedContext(ctx context.Context, src string, output io.WriteCloser, limit int64, onFault func()) (err error) {
	fault := archiveFaultHook(onFault)
	var w *zip.Writer
	defer func() {
		p := recover()
		if p != nil {
			signalArchiveFault(fault)
		}
		var zipErr error
		var zipPanic any
		if w != nil {
			zipErr, zipPanic = attemptArchiveCleanup(w.Close, fault)
		}
		closeErr, closePanic := attemptArchiveCleanup(output.Close, fault)
		if closeErr != nil {
			signalArchiveFault(fault)
		}
		err = errors.Join(err, zipErr, archiveCloseError(closeErr))
		err = archiveCancellation(ctx, err)
		if p == nil {
			p = zipPanic
		}
		if p == nil {
			p = closePanic
		}
		if p != nil {
			panic(p)
		}
	}()
	if ctx == nil {
		return errArchiveContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	compressed, actual, declared := limit, limit, limit
	w = zip.NewWriter(&archiveContextWriter{ctx: ctx, output: &transferBudgetWriter{output, &compressed}})

	err = filepath.Walk(src, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return archiveCancellation(ctx, walkErr)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		// Walk observes link metadata without following it. Reject unsupported
		// sources before creating a ZIP header or opening a link target.
		if info.Mode()&os.ModeSymlink != 0 || (!info.Mode().IsRegular() && !info.IsDir()) {
			return errArchiveSourceType
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if info.IsDir() {
			_, err := w.Create(filepath.ToSlash(rel) + "/")
			return err
		}
		if err := validateTransferSize(info.Size(), declared); err != nil {
			return err
		}
		declared -= info.Size()
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name, header.Method = filepath.ToSlash(rel), zip.Deflate
		writer, err := w.CreateHeader(header)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return copyArchiveSourceOwnedContext(ctx, path, writer, &actual, fault)
	})
	return archiveCancellation(ctx, err)
}

func copyArchiveSourceContext(ctx context.Context, path string, writer io.Writer, remaining *int64) (err error) {
	return copyArchiveSourceOwnedContext(ctx, path, writer, remaining, nil)
}

func copyArchiveSourceOwnedContext(ctx context.Context, path string, writer io.Writer, remaining *int64, onFault func()) (err error) {
	input, err := os.Open(path)
	if err != nil {
		return archiveCancellation(ctx, err)
	}
	return copyArchiveInputOwnedContext(ctx, input, writer, remaining, onFault)
}

func copyArchiveInputContext(ctx context.Context, input io.ReadCloser, writer io.Writer, remaining *int64) (err error) {
	return copyArchiveInputOwnedContext(ctx, input, writer, remaining, nil)
}

func copyArchiveInputOwnedContext(ctx context.Context, input io.ReadCloser, writer io.Writer, remaining *int64, onFault func()) (err error) {
	defer func() {
		p := recover()
		if p != nil {
			signalArchiveFault(onFault)
		}
		closeErr, closePanic := attemptArchiveCleanup(input.Close, onFault)
		if closeErr != nil {
			signalArchiveFault(onFault)
		}
		err = errors.Join(err, archiveCloseError(closeErr))
		err = archiveCancellation(ctx, err)
		if p == nil {
			p = closePanic
		}
		if p != nil {
			panic(p)
		}
	}()
	if ctx == nil {
		return errArchiveContext
	}
	_, err = io.Copy(
		&archiveContextWriter{ctx: ctx, output: &transferBudgetWriter{writer, remaining}},
		&archiveContextReader{ctx: ctx, input: input},
	)
	return err
}
