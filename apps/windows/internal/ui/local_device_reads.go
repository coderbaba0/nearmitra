package ui

import (
	"context"
	"errors"
	"net/http"
	"os/exec"
	"time"

	"nearmitra-windows-app/providers/iot"
)

type localNFCResult struct {
	data map[string]interface{}
	err  error
}

type localNFCReadPorts struct {
	configured func() bool
	gateway    func(context.Context, string) (map[string]interface{}, error)
	local      func() (map[string]interface{}, error)
	timeout    time.Duration
}

func (hs *HTTPServer) handleIOTNFCReadWith(w http.ResponseWriter, r *http.Request, p localNFCReadPorts) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	var data map[string]interface{}
	var err error
	if p.configured() {
		// Preserve explicit gateway routing, even when a local native read is busy.
		data, err = p.gateway(r.Context(), "nfc")
	} else {
		lease, acquireErr := hs.backgroundRuntime().acquire(localNFCReadTask)
		if acquireErr != nil {
			http.Error(w, acquireErr.Error(), http.StatusServiceUnavailable)
			return
		}
		completed := make(chan localNFCResult, 1) // Owned by this attempt only.
		go func() {
			defer lease.release()
			defer func() {
				if recover() != nil {
					lease.fault()
					completed <- localNFCResult{err: errLocalBackgroundFault}
				}
			}()
			if lease.ctx.Err() != nil || r.Context().Err() != nil {
				return
			}
			d, e := p.local() // Includes the unchanged PC/SC provider's native cleanup.
			if lease.ctx.Err() == nil && r.Context().Err() == nil {
				completed <- localNFCResult{d, e}
			}
		}()
		timer := time.NewTimer(p.timeout)
		defer timer.Stop()
		select {
		case result := <-completed:
			data, err = result.data, result.err
		case <-timer.C:
			err = errors.New("NFC reader timed out; reconnect the reader and try again")
		case <-lease.owner.ctx.Done():
			if r.Context().Err() != nil {
				return
			}
			err = errLocalBackgroundStopped
		case <-r.Context().Done():
			return
		}
	}
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	writeIOTJSON(w, data)
}

func defaultNFCReadPorts() localNFCReadPorts {
	return localNFCReadPorts{
		configured: func() bool { return iot.GetGatewayConfig().NFCURL != "" },
		gateway:    iot.ReadGateway, local: iot.ReadLocalNFCTag, timeout: 8 * time.Second,
	}
}

type scannerProcess interface{ Release() error }

func startWindowsScanner() (scannerProcess, error) {
	cmd := exec.Command("wiaacmgr.exe")
	err := cmd.Start()
	if cmd.Process == nil {
		return nil, err
	}
	return cmd.Process, err
}

func (hs *HTTPServer) handleIOTScanWith(w http.ResponseWriter, r *http.Request, start func() (scannerProcess, error)) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "POST required", http.StatusMethodNotAllowed)
		return
	}
	if r.Context().Err() != nil {
		return
	}
	// Explicit operator handoff to the fixed Windows UI. No pipes, Wait worker,
	// Kill, capture, or scan-completion claim belongs to the desktop lifetime.
	process, err := start()
	if process != nil {
		err = errors.Join(err, process.Release())
	}
	if err != nil {
		http.Error(w, "Windows scanner launch or handle release failed; it may already be open: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	if process == nil {
		http.Error(w, "Windows scanner could not be opened", http.StatusServiceUnavailable)
		return
	}
	writeIOTJSON(w, map[string]interface{}{"opened": true})
}
