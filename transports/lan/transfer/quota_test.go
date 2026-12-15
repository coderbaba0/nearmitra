package transfer

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/protocols/models"
)

func TestTransferQuotaDecimalBoundary(t *testing.T) {
	if MaxTransferBytes != 10_000_000_000 {
		t.Fatal("approved decimal GB policy changed")
	}
	for _, size := range []int64{-1, 0, 1, MaxTransferBytes, MaxTransferBytes + 1, math.MaxInt64} {
		err := ValidateFileSize(size)
		if (err != nil) != (size < 0 || size > MaxTransferBytes) || (size > MaxTransferBytes && !errors.Is(err, ErrTransferLimit)) {
			t.Fatalf("size=%d error=%v", size, err)
		}
	}
}

func TestTransferQuotaRejectBeforeReadOrCreate(t *testing.T) {
	for _, folder := range []bool{false, true} {
		root := filepath.Join(t.TempDir(), "absent")
		input := &receiveFixtureReader{input: strings.NewReader("unread")}
		path, err := StoreReceivedFileContext(context.Background(), root, "data.zip", folder, input, MaxTransferBytes+1)
		if path != "" || !errors.Is(err, ErrTransferLimit) || input.reads != 0 {
			t.Fatalf("oversize did work: path=%q error=%v reads=%d", path, err, input.reads)
		}
		if _, err := os.Stat(root); !os.IsNotExist(err) {
			t.Fatal("oversize created storage")
		}
	}
}

func quotaZIP(t *testing.T, values ...string) []byte {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for i, value := range values {
		entry, err := w.Create(string(rune('a'+i)) + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestTransferQuotaReceiveAndExpansion(t *testing.T) {
	const limit = int64(1000)
	for _, tc := range []struct {
		name         string
		data         []byte
		folder, fail bool
	}{
		{"zero", nil, false, false},
		{"exact_file", bytes.Repeat([]byte("x"), 1000), false, false},
		{"compressed_input", bytes.Repeat([]byte("x"), 1001), true, true},
		{"expanded_one", quotaZIP(t, strings.Repeat("x", 1001)), true, true},
		{"expanded_total", quotaZIP(t, strings.Repeat("x", 600), strings.Repeat("y", 600)), true, true},
		{"expanded_exact", quotaZIP(t, strings.Repeat("x", 500), strings.Repeat("y", 500)), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("previous"), 0600); err != nil {
				t.Fatal(err)
			}
			path, err := storeReceivedFileContext(context.Background(), root, "data.zip", tc.folder, bytes.NewReader(tc.data), int64(len(tc.data)), limit)
			if tc.fail {
				if path != "" || !errors.Is(err, ErrTransferLimit) {
					t.Fatalf("path=%q error=%v", path, err)
				}
				requireReceiveEntries(t, root, "keep.txt")
			} else if err != nil || path == "" {
				t.Fatalf("exact/zero boundary rejected: %v", err)
			}
			old, err := os.ReadFile(filepath.Join(root, "keep.txt"))
			if err != nil || string(old) != "previous" {
				t.Fatal("prior data changed")
			}
			// A failure must not poison the next transfer or reuse a prior result.
			if _, err := storeReceivedFileContext(context.Background(), root, "next.txt", false, strings.NewReader("ok"), 2, limit); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestTransferQuotaUntrustedZIPMetadata(t *testing.T) {
	for _, size := range []uint32{1, math.MaxUint32} {
		data := quotaZIP(t, strings.Repeat("x", 4000))
		pos := bytes.Index(data, []byte{'P', 'K', 1, 2})
		if pos < 0 {
			t.Fatal("central directory missing")
		}
		binary.LittleEndian.PutUint32(data[pos+24:pos+28], size)
		root := t.TempDir()
		path, err := storeReceivedFileContext(context.Background(), root, "data.zip", true, bytes.NewReader(data), int64(len(data)), 1000)
		if err == nil || path != "" {
			t.Fatal("untrusted metadata bypassed expansion bound")
		}
		requireReceiveEntries(t, root)
	}
}

type quotaOutput struct {
	bytes.Buffer
	closed int
}

func (q *quotaOutput) Close() error { q.closed++; return nil }

func TestTransferQuotaArchiveSourceAndOutput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		sizes []int
		limit int64
		fail  bool
	}{
		{"exact", []int{500, 500}, 1000, false},
		{"file", []int{1001}, 1000, true},
		{"total", []int{600, 600}, 1000, true},
		{"zip_overhead", nil, 10, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for i, n := range tc.sizes {
				if err := os.WriteFile(filepath.Join(root, string(rune('a'+i))), bytes.Repeat([]byte("x"), n), 0600); err != nil {
					t.Fatal(err)
				}
			}
			out := new(quotaOutput)
			err := writeFolderArchiveLimit(root, out, tc.limit)
			if errors.Is(err, ErrTransferLimit) != tc.fail || (!tc.fail && err != nil) || int64(out.Len()) > tc.limit || out.closed != 1 {
				t.Fatalf("bytes=%d close=%d error=%v", out.Len(), out.closed, err)
			}
		})
	}
}

func TestTransferQuotaActualWritesAndShortWrites(t *testing.T) {
	for _, parts := range [][]string{{"12", "345"}, {"123456"}, {"12345", "6"}} {
		var out bytes.Buffer
		remaining := int64(5)
		writer := &transferBudgetWriter{&out, &remaining}
		var last error
		for _, part := range parts {
			_, last = io.WriteString(writer, part)
		}
		if out.String() != "12345" || remaining != 0 || errors.Is(last, ErrTransferLimit) != (len(strings.Join(parts, "")) > 5) {
			t.Fatalf("budget bypass: %q %d %v", out.String(), remaining, last)
		}
	}
	remaining := int64(5)
	_, err := (&transferBudgetWriter{quotaShortWriter{}, &remaining}).Write([]byte("abc"))
	if !errors.Is(err, io.ErrShortWrite) || remaining != 3 {
		t.Fatal("short write lost")
	}
}

type quotaShortWriter struct{}

func (quotaShortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestTransferQuotaTCPFailedAckNoPublication(t *testing.T) {
	if os.Getenv("NEARMITRA_QUOTA_CHILD") != "tcp" {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NEARMITRA_QUOTA_CHILD=tcp")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated TCP test: %v\n%s", err, output)
		}
		return
	}
	t.Setenv("APPDATA", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	dir := filepath.Join(t.TempDir(), "not-created")
	if err := config.Get().SetSaveDirectory(dir); err != nil {
		t.Fatal(err)
	}
	h := models.WireHeader{Type: "file", Name: "huge.bin", Size: MaxTransferBytes + 1, MsgID: "quota", SenderID: "fixture", RequireAck: true}
	data, _ := json.Marshal(h)
	conn := &receiveContextConn{input: bytes.NewReader(append(data, '\n'))}
	ts := &TransferServer{callbacks: TransferCallbacks{OnIncomingMessage: func(models.ChatMessage) error { t.Fatal("oversize published history"); return nil }, OnTransferProgress: func(p models.TransferProgress) {
		if p.Complete {
			t.Fatal("oversize marked complete")
		}
	}}}
	ts.handleConnection(conn)
	var reply models.WireHeader
	if json.Unmarshal(bytes.TrimSpace(conn.output.Bytes()), &reply) != nil || reply.Type != "delivery_ack" || reply.Status != "failed" {
		t.Fatalf("bad ACK: %s", conn.output.String())
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("oversize TCP created storage")
	}
}
