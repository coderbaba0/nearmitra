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
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"nearmitra-windows-app/runtime/chat"
	"nearmitra-windows-app/transports/lan/transfer"
)

func folderUploadBody(t *testing.T, manifest browserFolderManifest, files map[string]string, suffix bool) (*bytes.Reader, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	raw, err := json.Marshal(manifest)
	if err != nil || writer.WriteField("manifest", string(raw)) != nil {
		t.Fatal("cannot prepare manifest")
	}
	for _, file := range manifest.Files {
		part, err := writer.CreateFormFile(file.Field, filepath.Base(file.Path))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(part, files[file.Path]); err != nil {
			t.Fatal(err)
		}
	}
	if suffix {
		if err = writer.WriteField("unexpected", "rejected"); err != nil {
			t.Fatal(err)
		}
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(body.Bytes()), writer.Boundary()
}

func TestBrowserFolderUploadPreservesNestedAndEmptyDirectories(t *testing.T) {
	manifest := browserFolderManifest{Version: 1, Name: "Selected Folder", Directories: []string{"nested", "empty"}, Files: []browserFolderFile{{Path: "nested/note.txt", Field: "file0", Size: 7}, {Path: "zero.bin", Field: "file1", Size: 0}}}
	body, boundary := folderUploadBody(t, manifest, map[string]string{"nested/note.txt": "fixture"}, false)
	parent := t.TempDir()
	path, err := receiveBrowserFolder(context.Background(), parent, multipart.NewReader(body, boundary), nil)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != manifest.Name || filepath.Dir(filepath.Dir(path)) != parent {
		t.Fatal("folder did not remain inside its owned attachment cache")
	}
	content, err := os.ReadFile(filepath.Join(path, "nested", "note.txt"))
	if err != nil || string(content) != "fixture" {
		t.Fatal("nested content changed")
	}
	if info, err := os.Stat(filepath.Join(path, "empty")); err != nil || !info.IsDir() {
		t.Fatal("empty directory was lost")
	}
	if info, err := os.Stat(filepath.Join(path, "zero.bin")); err != nil || info.Size() != 0 {
		t.Fatal("empty file was lost")
	}
	// Complete source remains available for the existing history/forward/outbox path.
	if _, err = os.Stat(path); err != nil {
		t.Fatal("complete attachment source was prematurely removed")
	}
}

func TestBrowserFolderUploadRejectsUnsafeNamesCollisionsAndExtent(t *testing.T) {
	base := browserFolderManifest{Version: 1, Name: "Root", Files: []browserFolderFile{{Path: "note.txt", Field: "file0", Size: 7}}}
	for _, path := range []string{"../escape", "C:/escape", "/absolute", `dir\escape`, "aux.txt", "COM¹", "trailing.", "trailing ", "a//b"} {
		copy := base
		copy.Files = []browserFolderFile{{Path: path, Field: "file0", Size: 7}}
		if validateBrowserFolderManifest(copy) == nil {
			t.Fatalf("unsafe path accepted: %q", path)
		}
	}
	for _, files := range [][]browserFolderFile{
		{{Path: "same", Field: "file0"}, {Path: "SAME", Field: "file1"}},
		{{Path: "node", Field: "file0"}, {Path: "node/child", Field: "file1"}},
		{{Path: "note", Field: "unexpected"}},
	} {
		copy := base
		copy.Files = files
		if validateBrowserFolderManifest(copy) == nil {
			t.Fatal("conflicting path or field accepted")
		}
	}
	for _, tc := range []struct {
		name, value string
		suffix      bool
	}{{"short", "fix", false}, {"long", "fixture-extra", false}, {"extra-part", "fixture", true}} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			body, boundary := folderUploadBody(t, base, map[string]string{"note.txt": tc.value}, tc.suffix)
			if path, err := receiveBrowserFolder(context.Background(), parent, multipart.NewReader(body, boundary), nil); err == nil || path != "" {
				t.Fatal("incomplete, extended or extra-part upload accepted")
			}
			if entries, _ := os.ReadDir(parent); len(entries) != 0 {
				t.Fatal("rejected upload left partial source in attachment cache")
			}
		})
	}
}

func TestBrowserFolderUploadExistingQuotaAndCancellationBeforePublication(t *testing.T) {
	manifest := browserFolderManifest{Version: 1, Name: "Root", Files: []browserFolderFile{{Path: "one", Field: "file0", Size: transfer.MaxTransferBytes}, {Path: "two", Field: "file1", Size: 1}}}
	if !errors.Is(validateBrowserFolderManifest(manifest), transfer.ErrTransferLimit) {
		t.Fatal("existing total folder byte cap was not enforced")
	}
	parent := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := receiveBrowserFolder(ctx, parent, multipart.NewReader(strings.NewReader(""), "fixture"), nil); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled request entered multipart work")
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 0 {
		t.Fatal("cancelled request created cache source")
	}
}

func TestBrowserFolderManifestDeepPathAllocationStaysLinear(t *testing.T) {
	// One valid relative path near the existing Windows path bound must not
	// materialize a copy of every full ancestor prefix. No filesystem work or
	// large file data is needed to establish the parser's allocation behavior.
	path := strings.Repeat("a/", 16379) + "a"
	manifest := browserFolderManifest{Version: 1, Name: "Root", Files: []browserFolderFile{{Path: path, Field: "file0"}}}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if err := validateBrowserFolderManifest(manifest); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	allocated := after.TotalAlloc - before.TotalAlloc
	t.Logf("validated %d-byte relative path with %d allocated bytes", len(path), allocated)
	// This generous implementation regression bound is not a new upload quota
	// or whole-process memory promise. The old prefix map used roughly 268 MB.
	if allocated >= 32<<20 {
		t.Fatalf("single bounded folder path retained quadratic ancestor copies: %d bytes", allocated)
	}
}

func TestBrowserFolderManifestAncestorCaseKindAndExplicitDuplicates(t *testing.T) {
	for _, tc := range []struct {
		name        string
		directories []string
		files       []string
		valid       bool
	}{
		{name: "shared implicit ancestor", files: []string{"a/b/one", "a/b/two"}, valid: true},
		{name: "implicit then explicit directory", directories: []string{"a/b", "a"}, files: []string{"a/c"}, valid: true},
		{name: "explicit then implicit directory", directories: []string{"a"}, files: []string{"a/b/one"}, valid: true},
		{name: "duplicate directory", directories: []string{"a", "a"}},
		{name: "ancestor case mismatch", files: []string{"a/one", "A/two"}},
		{name: "directory case mismatch", directories: []string{"Root/leaf"}, files: []string{"root/other"}},
		{name: "file then descendant", files: []string{"a", "a/b"}},
		{name: "descendant then file", files: []string{"a/b", "a"}},
		{name: "directory then file", directories: []string{"a"}, files: []string{"a"}},
		{name: "file duplicate", files: []string{"a/b", "a/b"}},
		{name: "leaf case mismatch", files: []string{"a/B", "a/b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manifest := browserFolderManifest{Version: 1, Name: "Root", Directories: tc.directories}
			for i, path := range tc.files {
				manifest.Files = append(manifest.Files, browserFolderFile{Path: path, Field: fmt.Sprintf("file%d", i)})
			}
			if err := validateBrowserFolderManifest(manifest); (err == nil) != tc.valid {
				t.Fatalf("valid=%v, got %v", tc.valid, err)
			}
		})
	}
}

func TestBrowserFolderUploadTailFailureCleansOnlyOwnedStage(t *testing.T) {
	manifest := browserFolderManifest{Version: 1, Name: "Root", Files: []browserFolderFile{{Path: "note", Field: "file0", Size: 7}}}
	body, boundary := folderUploadBody(t, manifest, map[string]string{"note": "fixture"}, false)
	parent := t.TempDir()
	keep := filepath.Join(parent, "existing-user-attachment")
	if err := os.WriteFile(keep, []byte("preserved"), 0600); err != nil {
		t.Fatal(err)
	}
	broken := &folderUploadBrokenTail{}
	if path, err := receiveBrowserFolder(context.Background(), parent, multipart.NewReader(body, boundary), broken); err == nil || path != "" {
		t.Fatal("failed body tail published source")
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 1 || entries[0].Name() != filepath.Base(keep) {
		t.Fatal("cleanup affected existing attachments or retained partial staging")
	}
	if err := removeBrowserFolderStage(parent, parent); err == nil {
		t.Fatal("cleanup accepted its parent as an owned stage")
	}
}

type folderUploadCancelReader struct {
	reader *bytes.Reader
	cancel context.CancelFunc
	reads  int
}

func (r *folderUploadCancelReader) Read(data []byte) (int, error) {
	if len(data) > 1024 {
		data = data[:1024]
	}
	r.reads++
	n, err := r.reader.Read(data)
	if r.reads == 2 {
		r.cancel()
	}
	return n, err
}

func TestBrowserFolderUploadCancelDuringFileClosesAndRemovesPartialSource(t *testing.T) {
	content := strings.Repeat("fixture", 3000)
	manifest := browserFolderManifest{Version: 1, Name: "Root", Files: []browserFolderFile{{Path: "note", Field: "file0", Size: int64(len(content))}}}
	body, boundary := folderUploadBody(t, manifest, map[string]string{"note": content}, false)
	parent := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reader := &folderUploadCancelReader{reader: body, cancel: cancel}
	if path, err := receiveBrowserFolder(ctx, parent, multipart.NewReader(reader, boundary), nil); path != "" || !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled file published a complete source or lost cancellation")
	}
	if reader.reads != 2 {
		t.Fatal("body continued reading after actual cancellation")
	}
	if entries, _ := os.ReadDir(parent); len(entries) != 0 {
		t.Fatal("cancelled file did not close/remove its owned partial source")
	}
}

type folderUploadBrokenTail struct{}

func (*folderUploadBrokenTail) Read([]byte) (int, error) {
	return 0, errors.New("synthetic tail failure")
}

func TestBrowserFolderUploadUnavailableHistoryAndWrongMethodDoNoWork(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	before := []byte(`[{"private":"malformed"`)
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	hs := &HTTPServer{chatMgr: chat.NewHistory(path)}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		w := httptest.NewRecorder()
		hs.handleSendFolderUpload(w, httptest.NewRequest(method, "/api/send-folder-upload?ip=invalid&peer_id=invalid", nil))
		want := http.StatusMethodNotAllowed
		if method == http.MethodPost {
			want = http.StatusInternalServerError
		}
		if w.Code != want || strings.Contains(w.Body.String(), "private") {
			t.Fatal("method/storage guard did not precede route/body/filesystem work")
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatal("guarded upload changed malformed history")
	}
}
