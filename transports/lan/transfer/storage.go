package transfer

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// StoreReceivedFile commits a complete transfer before making it visible in chat.
func StoreReceivedFile(dir, name string, folder bool, input io.Reader, size int64) (string, error) {
	return StoreReceivedFileContext(context.Background(), dir, name, folder, input, size)
}

// StoreReceivedFileContext checks cancellation between bounded reads and file
// operations. It cannot interrupt an already blocked reader or filesystem call.
// Cancellation can race publication: an error may accompany an already visible
// result path, and does not establish that committed files were rolled back.
func StoreReceivedFileContext(ctx context.Context, dir, name string, folder bool, input io.Reader, size int64) (string, error) {
	return storeReceivedFileContext(ctx, dir, name, folder, input, size, MaxTransferBytes)
}

func storeReceivedFileContext(ctx context.Context, dir, name string, folder bool, input io.Reader, size, limit int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := validateTransferSize(size, limit); err != nil {
		return "", err
	}
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || name == "." || name == ".." {
		return "", fmt.Errorf("invalid file name")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	staged, err := os.CreateTemp(dir, ".receive-*.part")
	if err != nil {
		return "", err
	}
	defer os.Remove(staged.Name())
	_, copyErr := io.CopyN(staged, &receiveContextReader{ctx, input}, size)
	var syncErr error
	if ctx.Err() == nil {
		syncErr = staged.Sync()
	}
	closeErr := staged.Close()
	if copyErr != nil {
		return "", fmt.Errorf("incomplete transfer: %w", copyErr)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if syncErr != nil {
		return "", syncErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if folder {
		base := strings.TrimSuffix(name, ".zip")
		dest, err := os.MkdirTemp(dir, ".folder-*")
		if err != nil {
			return "", err
		}
		defer os.RemoveAll(dest)
		if err := extractZipContextLimit(ctx, staged.Name(), dest, limit); err != nil {
			return "", err
		}
		target, err := uniquePathContext(ctx, dir, base)
		if err != nil {
			return "", err
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := os.Rename(dest, target); err != nil {
			return "", err
		}
		return target, ctx.Err()
	}
	target, err := uniquePathContext(ctx, dir, name)
	if err != nil {
		return "", err
	}
	// Reserve the destination atomically, so concurrent same-name transfers never overwrite.
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(err) {
			target, err = uniquePathContext(ctx, dir, name)
			if err != nil {
				return "", err
			}
			continue
		}
		if err != nil {
			return "", err
		}
		in, err := os.Open(staged.Name())
		if err != nil {
			out.Close()
			os.Remove(target)
			return "", err
		}
		_, err = io.Copy(out, &receiveContextReader{ctx, in})
		in.Close()
		closeErr := out.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil {
			err = ctx.Err()
		}
		if err != nil {
			os.Remove(target)
			return "", err
		}
		return target, nil
	}
}

func uniquePathContext(ctx context.Context, dir, name string) (string, error) {
	candidate := filepath.Join(dir, name)
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if _, err := os.Stat(candidate); err != nil {
			return candidate, nil
		}
		candidate = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
	}
}

func extractZipContext(ctx context.Context, src, dest string) error {
	return extractZipContextLimit(ctx, src, dest, MaxTransferBytes)
}

func extractZipContextLimit(ctx context.Context, src, dest string, limit int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	reader, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()
	// Metadata is untrusted: use subtraction before addition (no overflow),
	// then independently bound the actual decompressed writes below.
	declared := uint64(limit)
	for _, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.UncompressedSize64 > declared {
			return ErrTransferLimit
		}
		declared -= entry.UncompressedSize64
	}
	remaining := limit
	for _, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(dest, filepath.FromSlash(strings.ReplaceAll(entry.Name, "\\", "/")))
		rel, err := filepath.Rel(dest, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || entry.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("invalid archive path: %s", entry.Name)
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		src, err := entry.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
		if err != nil {
			src.Close()
			return err
		}
		_, copyErr := io.Copy(&transferBudgetWriter{dst, &remaining}, &receiveContextReader{ctx, src})
		src.Close()
		closeErr := dst.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return ctx.Err()
}

// Do not expose the input's WriterTo fast path: every copy must return here
// between bounded chunks, including local staging and decompressed ZIP data.
type receiveContextReader struct {
	ctx   context.Context
	input io.Reader
}

func (r *receiveContextReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	if len(data) > 32*1024 {
		data = data[:32*1024]
	}
	n, err := r.input.Read(data)
	if ctxErr := r.ctx.Err(); ctxErr != nil {
		return 0, ctxErr
	}
	return n, err
}
