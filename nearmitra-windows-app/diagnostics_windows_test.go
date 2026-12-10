package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nearmitra-windows-app/internal/diagnosticlog"
)

func TestDesktopDiagnosticLogsPreserveFullFiles(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "NearMitra")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	app := filepath.Join(dir, "app.log")
	panicPath := filepath.Join(dir, "panic.log")
	old := bytes.Repeat([]byte{'x'}, int(diagnosticlog.MaxBytes)-2)
	if os.WriteFile(app, old, 0600) != nil || os.WriteFile(panicPath, append(append([]byte{}, old...), 'x', 'x'), 0600) != nil {
		t.Fatal("cannot seed generated logs")
	}
	var warning bytes.Buffer
	d := openDesktopDiagnostics(base, &warning)
	if n, err := d.output().Write([]byte("ok")); n != 2 || err != nil {
		t.Fatal("exact remaining log capacity was not usable")
	}
	if _, err := d.output().Write([]byte("private-overflow")); err == nil {
		t.Fatal("app log overflow was accepted")
	}
	d.recordPanic()
	d.recordPanic()
	d.close()
	got, err := os.ReadFile(app)
	if err != nil || !bytes.Equal(got, append(old, 'o', 'k')) {
		t.Fatal("app log overflow changed the retained bytes")
	}
	got, err = os.ReadFile(panicPath)
	if err != nil || !bytes.Equal(got, append(old, 'x', 'x')) {
		t.Fatal("full panic log was replaced or truncated")
	}
	if strings.Contains(warning.String(), base) || strings.Contains(warning.String(), "private-overflow") {
		t.Fatal("diagnostic warning leaked private content")
	}
}

func TestDesktopPanicDiagnosticIsLazyStaticAndOnceOnly(t *testing.T) {
	base := t.TempDir()
	d := openDesktopDiagnostics(base, io.Discard)
	defer d.close()
	path := filepath.Join(base, "NearMitra", "panic.log")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("normal startup created a panic record")
	}
	d.recordPanic()
	d.recordPanic()
	body, err := os.ReadFile(path)
	if err != nil || strings.Count(string(body), "Runtime failure; private diagnostic details omitted.") != 1 || bytes.Count(body, []byte{'\n'}) != 1 {
		t.Fatal("panic diagnostic did not append one projected record")
	}
}

func TestDesktopDiagnosticsRejectMissingOrRelativeBase(t *testing.T) {
	for _, base := range []string{"", "generated-relative-diagnostic-profile"} {
		t.Run(base, func(t *testing.T) {
			var warning bytes.Buffer
			d := openDesktopDiagnostics(base, &warning)
			defer d.close()
			if d.app != nil || d.base != "" || d.output() != io.Discard {
				t.Fatal("unsupported base retained a file output")
			}
			d.recordPanic()
			if warning.String() != "[Storage] Diagnostic files unavailable; existing logs were kept.\n" {
				t.Fatal("unsupported base did not produce one static warning")
			}
		})
	}
}
