package ui

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"nearmitra-windows-app/transports/lan/transfer"
)

// Keep an exact-limit payload valid with bounded multipart framing/metadata
// allowance. ParseMultipartForm's separate memory threshold is not a quota.
const transferMultipartBodyLimit = transfer.MaxTransferBytes + (1 << 20)

func parseTransferMultipart(w http.ResponseWriter, r *http.Request, memory int64) error {
	return parseTransferMultipartLimit(w, r, memory, transferMultipartBodyLimit)
}

func parseTransferMultipartLimit(w http.ResponseWriter, r *http.Request, memory, limit int64) error {
	if r.ContentLength > limit {
		return transfer.ErrTransferLimit
	}
	r.Body = http.MaxBytesReader(w, &receiveContextBody{ReadCloser: r.Body, ctx: r.Context()}, limit)
	err := r.ParseMultipartForm(memory)
	if err == nil {
		// Check chunked trailing bytes too, before a valid multipart prefix
		// can cause publication. This remains cooperatively cancellable.
		_, err = io.Copy(io.Discard, r.Body)
	}
	if err != nil && r.MultipartForm != nil {
		_ = r.MultipartForm.RemoveAll()
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return transfer.ErrTransferLimit
	}
	return err
}

func writeTransferQuotaError(w http.ResponseWriter, err error) bool {
	if !errors.Is(err, transfer.ErrTransferLimit) {
		return false
	}
	// Close rather than draining an oversized, potentially incomplete body.
	rejectLocalIngress(w, transfer.ErrTransferLimit.Error(), http.StatusRequestEntityTooLarge)
	return true
}

// Serve the opened file's bounded extent, rather than reopening a mutable path
// after validation. Later growth cannot enlarge this HTTP transfer.
func serveTransferFile(w http.ResponseWriter, r *http.Request, path string) {
	file, err := os.Open(path)
	if err != nil {
		http.Error(w, "Saved attachment is unavailable", http.StatusNotFound)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.Error(w, "Saved attachment is unavailable", http.StatusNotFound)
		return
	}
	if writeTransferQuotaError(w, transfer.ValidateFileSize(info.Size())) {
		return
	}
	http.ServeContent(w, r, filepath.Base(path), info.ModTime(), io.NewSectionReader(file, 0, info.Size()))
}
