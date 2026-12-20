package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"nearmitra-windows-app/transports/lan/transfer"
)

// The existing multipart framing allowance also bounds the new local manifest.
// The source/ZIP byte limit remains transfer.MaxTransferBytes; no global disk,
// simultaneous-transfer, retention or ZIP entry-count policy is introduced.
const browserFolderManifestBytes = 1 << 20

type browserFolderFile struct {
	Path  string `json:"path"`
	Field string `json:"field"`
	Size  int64  `json:"size"`
}

type browserFolderManifest struct {
	Version     int                 `json:"version"`
	Name        string              `json:"name"`
	Files       []browserFolderFile `json:"files"`
	Directories []string            `json:"directories"`
}

var browserFolderReservedName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9¹²³]|lpt[1-9¹²³])(?:\.|$)`)

func browserFolderComponent(value string) error {
	units := 0
	for _, char := range value {
		units++
		if char > 0xffff {
			units++
		}
		if char < 32 || char == 127 || strings.ContainsRune(`\/:*?"<>|`, char) {
			return errors.New("invalid folder upload name")
		}
	}
	if value == "" || value == "." || value == ".." || units > 255 || strings.HasSuffix(value, ".") || strings.HasSuffix(value, " ") || browserFolderReservedName.MatchString(value) {
		return errors.New("invalid folder upload name")
	}
	return nil
}

func browserFolderRelative(value string) error {
	if len(value) > 32760 {
		return errors.New("invalid folder upload path")
	}
	for _, part := range strings.Split(value, "/") {
		if err := browserFolderComponent(part); err != nil {
			return err
		}
	}
	return nil
}

func validateBrowserFolderManifest(value browserFolderManifest) error {
	if value.Version != 1 || browserFolderComponent(value.Name) != nil {
		return errors.New("invalid folder upload manifest")
	}
	type node struct {
		name, kind string
		explicit   bool
		children   map[string]*node
	}
	// Store individual path components instead of every full ancestor prefix.
	// The latter grows quadratically for a valid deeply nested relative path,
	// even though the manifest itself remains below its existing byte bound.
	root := node{}
	add := func(path, kind string) error {
		if err := browserFolderRelative(path); err != nil {
			return err
		}
		parts := strings.Split(path, "/")
		parent := &root
		for i, name := range parts {
			key, actualKind, explicit := strings.ToLower(name), "directory", i == len(parts)-1
			if explicit {
				actualKind = kind
			}
			if parent.children == nil {
				parent.children = make(map[string]*node)
			}
			prior := parent.children[key]
			if prior != nil && (prior.name != name || prior.kind != actualKind || explicit && prior.explicit) {
				return errors.New("duplicate or conflicting folder upload path")
			}
			if prior == nil {
				prior = &node{name: name, kind: actualKind}
				parent.children[key] = prior
			}
			prior.explicit = explicit || prior.explicit
			parent = prior
		}
		return nil
	}
	for _, path := range value.Directories {
		if err := add(path, "directory"); err != nil {
			return err
		}
	}
	var total int64
	for i, file := range value.Files {
		if file.Field != fmt.Sprintf("file%d", i) || file.Size < 0 || file.Size > transfer.MaxTransferBytes-total {
			if file.Size >= 0 && file.Size > transfer.MaxTransferBytes-total {
				return transfer.ErrTransferLimit
			}
			return errors.New("invalid folder upload file")
		}
		total += file.Size
		if err := add(file.Path, "file"); err != nil {
			return err
		}
	}
	return nil
}

// Fresh request-owned directories contain only copied browser bytes. Verify each
// observed ancestor and use exclusive files; no imported filesystem path/symlink
// is accepted. As with native folder operations, this is not same-user TOCTOU or
// power-loss certification.
func browserFolderDirectory(ctx context.Context, root, relative string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if relative != "" {
		if err := browserFolderRelative(relative); err != nil {
			return "", err
		}
	}
	path := root
	for _, part := range strings.Split(relative, "/") {
		if part != "" {
			path = filepath.Join(path, part)
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("folder upload directory is unavailable")
		}
	}
	return path, nil
}

func removeBrowserFolderStage(parent, stage string) error {
	parentAbs, err := filepath.Abs(parent)
	if err != nil {
		return err
	}
	stageAbs, err := filepath.Abs(stage)
	if err != nil {
		return err
	}
	if filepath.Dir(stageAbs) != parentAbs || !strings.HasPrefix(filepath.Base(stageAbs), ".upload-folder-") {
		return errors.New("folder upload cleanup ownership mismatch")
	}
	info, err := os.Lstat(stageAbs)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("folder upload cleanup ownership unavailable")
	}
	return os.RemoveAll(stageAbs)
}

func receiveBrowserFolder(ctx context.Context, parent string, reader *multipart.Reader, tail io.Reader) (path string, err error) {
	if ctx == nil || reader == nil {
		return "", errors.New("folder upload context is required")
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	part, err := reader.NextPart()
	if err != nil {
		return "", err
	}
	if part.FormName() != "manifest" || part.FileName() != "" {
		return "", errors.New("folder upload manifest must be first")
	}
	raw, err := io.ReadAll(io.LimitReader(&receiveContextBody{ReadCloser: part, ctx: ctx}, browserFolderManifestBytes+1))
	if err != nil || len(raw) > browserFolderManifestBytes {
		return "", errors.New("folder upload manifest is unavailable or too large")
	}
	var manifest browserFolderManifest
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&manifest); err != nil {
		return "", errors.New("invalid folder upload manifest")
	}
	var trailing any
	if decoder.Decode(&trailing) != io.EOF {
		return "", errors.New("invalid folder upload manifest suffix")
	}
	if err = validateBrowserFolderManifest(manifest); err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if err = os.MkdirAll(parent, 0700); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(parent, ".upload-folder-")
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		if !complete {
			if cleanup := removeBrowserFolderStage(parent, stage); cleanup != nil {
				err = errors.Join(err, errors.New("incomplete folder upload cleanup failed"))
			}
		}
	}()
	root := filepath.Join(stage, manifest.Name)
	if _, err = browserFolderDirectory(ctx, root, ""); err != nil {
		return "", err
	}
	for _, directory := range manifest.Directories {
		if _, err = browserFolderDirectory(ctx, root, directory); err != nil {
			return "", err
		}
	}
	for _, file := range manifest.Files {
		if err = ctx.Err(); err != nil {
			return "", err
		}
		part, err = reader.NextPart()
		if err != nil || part.FormName() != file.Field || part.FileName() == "" {
			return "", errors.New("folder upload file does not match manifest")
		}
		relativeParent := filepath.ToSlash(filepath.Dir(filepath.FromSlash(file.Path)))
		if relativeParent == "." {
			relativeParent = ""
		}
		if _, err = browserFolderDirectory(ctx, root, relativeParent); err != nil {
			return "", err
		}
		target := filepath.Join(root, filepath.FromSlash(file.Path))
		out, openErr := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if openErr != nil {
			return "", openErr
		}
		input := &receiveContextBody{ReadCloser: part, ctx: ctx}
		_, copyErr := io.CopyN(out, input, file.Size)
		var extra [1]byte
		var n int
		var extentErr, syncErr error
		if copyErr == nil && ctx.Err() == nil {
			n, extentErr = io.ReadFull(input, extra[:])
		}
		if copyErr == nil && ctx.Err() == nil && n == 0 && extentErr == io.EOF {
			syncErr = out.Sync()
		}
		closeErr := out.Close()
		if copyErr != nil || n != 0 || extentErr != io.EOF || syncErr != nil || closeErr != nil {
			return "", errors.Join(errors.New("folder upload file is incomplete or has unexpected bytes"), copyErr, ctx.Err(), extentErr, syncErr, closeErr)
		}
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	if _, err = reader.NextPart(); err != io.EOF {
		return "", errors.Join(errors.New("unexpected folder upload part"), err)
	}
	if tail != nil {
		if _, err = io.Copy(io.Discard, &receiveContextBody{ReadCloser: io.NopCloser(tail), ctx: ctx}); err != nil {
			return "", err
		}
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	complete = true
	return root, nil
}

func (hs *HTTPServer) handleSendFolderUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !hs.requireChatStorage(w) {
		return
	}
	if r.Context().Err() != nil {
		http.Error(w, "Folder upload was cancelled", http.StatusBadRequest)
		return
	}
	ip, peerID := r.URL.Query().Get("ip"), r.URL.Query().Get("peer_id")
	if _, err := nearbyRecipient(hs.discovery.GetPeers(), peerID, ip); err != nil {
		http.Error(w, "Selected device is offline or changed", http.StatusServiceUnavailable)
		return
	}
	if r.ContentLength > transferMultipartBodyLimit {
		writeTransferQuotaError(w, transfer.ErrTransferLimit)
		return
	}
	r.Body = http.MaxBytesReader(w, &receiveContextBody{ReadCloser: r.Body, ctx: r.Context()}, transferMultipartBodyLimit)
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Invalid folder upload", http.StatusBadRequest)
		return
	}
	path, err := receiveBrowserFolder(r.Context(), hs.chatMgr.AttachmentDirectory(), reader, r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) || errors.Is(err, transfer.ErrTransferLimit) {
			writeTransferQuotaError(w, transfer.ErrTransferLimit)
			return
		}
		http.Error(w, "Folder upload could not be prepared", http.StatusBadRequest)
		return
	}
	// Complete user-selected source is retained with other chat attachments, even
	// if later send/storage confirmation is uncertain, so history/forwarding and
	// existing outbox review never point at an already deleted temporary directory.
	sent, err := hs.sendChatAttachmentContext(r.Context(), ip, path, true, peerID)
	if err != nil {
		http.Error(w, "Folder delivery or local saving could not be confirmed", outgoingSendHTTPStatus(r.Context(), err, http.StatusBadGateway))
		return
	}
	if r.Context().Err() != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"folder": filepath.Base(path), "message": sent})
}
