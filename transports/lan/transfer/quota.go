package transfer

import (
	"errors"
	"fmt"
	"io"
)

// MaxTransferBytes is decimal 10 GB, approved for each file, the total source
// and expanded folder data, and its ZIP representation. It is not a disk quota
// across simultaneous transfers, an entry-count limit, or a retention policy.
const MaxTransferBytes int64 = 10_000_000_000

var ErrTransferLimit = errors.New("Transfer exceeds the 10 GB limit (10,000,000,000 bytes per file or folder, including ZIP data)")

func ValidateFileSize(size int64) error { return validateTransferSize(size, MaxTransferBytes) }

func validateTransferSize(size, limit int64) error {
	if size < 0 {
		return fmt.Errorf("invalid file size")
	}
	if size > limit {
		return ErrTransferLimit
	}
	return nil
}

// A shared budget counts bytes actually written, including repeated ZIP paths
// and sources that grow after Stat. Never forwards the byte beyond the limit.
// Do not expose WriterTo/ReaderFrom fast paths around this check.
type transferBudgetWriter struct {
	output    io.Writer
	remaining *int64
}

func (w *transferBudgetWriter) Write(data []byte) (int, error) {
	over := int64(len(data)) > *w.remaining
	if over {
		data = data[:int(*w.remaining)]
	}
	n, err := w.output.Write(data)
	*w.remaining -= int64(n)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil && over {
		err = ErrTransferLimit
	}
	return n, err
}
