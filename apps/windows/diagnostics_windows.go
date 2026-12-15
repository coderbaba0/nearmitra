package main

import (
	"fmt"
	"io"
	"path/filepath"
	"sync"
	"time"

	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/runtime/diagnosticlog"
)

// Logs are diagnostic output only. They never share a repository, recovery
// marker or retention policy with chat, credentials, media or observations.
type desktopDiagnostics struct {
	app       *diagnosticlog.Writer
	base      string
	warning   io.Writer
	panicOnce sync.Once
}

func openDesktopDiagnostics(base string, warning io.Writer) *desktopDiagnostics {
	if warning == nil {
		warning = io.Discard
	}
	d := &desktopDiagnostics{base: base, warning: warning}
	// Missing environment configuration must not redirect diagnostics into CWD.
	if !filepath.IsAbs(base) {
		fmt.Fprintln(warning, "[Storage] Diagnostic files unavailable; existing logs were kept.")
		d.base = ""
		return d
	}
	path := filepath.Join(base, "NearMitra", "app.log")
	if config.PrepareLocalFileParent(path, 0700) != nil {
		fmt.Fprintln(warning, "[Storage] Diagnostic files unavailable; existing logs were kept.")
		return d
	}
	d.app, _ = diagnosticlog.Open(path, diagnosticlog.MaxBytes, warning)
	return d
}

func (d *desktopDiagnostics) output() io.Writer {
	if d.app != nil {
		return d.app
	}
	return io.Discard
}

func (d *desktopDiagnostics) close() {
	if d.app != nil {
		_ = d.app.Close()
	}
}

func (d *desktopDiagnostics) recordPanic() {
	d.panicOnce.Do(func() {
		if d.base == "" {
			return
		}
		path := filepath.Join(d.base, "NearMitra", "panic.log")
		if config.PrepareLocalFileParent(path, 0700) != nil {
			fmt.Fprintln(d.warning, "[Storage] Panic diagnostic unavailable; existing logs were kept.")
			return
		}
		writer, err := diagnosticlog.Open(path, diagnosticlog.MaxBytes, d.warning)
		if err != nil {
			return
		}
		defer writer.Close()
		// Raw panic values and provider errors may contain private operator data.
		_, _ = fmt.Fprintf(writer, "%s Runtime failure; private diagnostic details omitted.\n", time.Now().UTC().Format(time.RFC3339Nano))
	})
}
