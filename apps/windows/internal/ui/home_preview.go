package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"nearmitra-windows-app/runtime/localapi"
	"nearmitra-windows-app/runtime/localauthority"
	"nearmitra-windows-app/runtime/localingress"
	"nearmitra-windows-app/runtime/localserver"
)

const homePreviewPort = 43881

// This presentation-only developer host reuses the desktop's exact embedded
// assets, ingress/session owners and app-window launcher. It constructs no
// resource manager, config/store, bootstrap pipe, discovery or physical provider.
func homePreviewHandler(port int, authority *localauthority.Authority) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/local/session", func(w http.ResponseWriter, r *http.Request) {
		localapi.HandleSession(w, r, func() *localauthority.Authority { return authority })
	})
	unavailable := func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			localingress.Reject(w, "Unsupported preview method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Home preview does not host a resource runtime."})
	}
	mux.HandleFunc("/api/resources/workspace", unavailable)
	mux.HandleFunc("/api/extensions", unavailable)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawPath != "" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.Redirect(w, r, "/p8.html", http.StatusTemporaryRedirect)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasSuffix(r.URL.Path, ".html") && r.URL.Path != "/p8.html" {
			http.NotFound(w, r)
			return
		}
		serveEmbeddedUI(w, r)
	})
	return localingress.Wrap(mux, port, authority.Authorized, nil)
}

func homePreviewURL(authority *localauthority.Authority) (string, error) {
	url, err := localBootstrapURL(localapi.Bootstrap(authority))
	if err != nil {
		return "", err
	}
	return strings.Replace(url, "/#nm_bootstrap=", "/p8.html#nm_bootstrap=", 1), nil
}

// RunHomePreview hosts the real P8 entry without starting the production desktop
// composition. Ctrl+C cancels the same retained local HTTP owner and joins it.
func RunHomePreview(ctx context.Context) (result error) {
	if ctx == nil {
		return errors.New("Home preview requires a cancellation context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	authority := localauthority.New(homePreviewPort)
	server := &http.Server{Handler: homePreviewHandler(homePreviewPort, authority),
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: time.Minute, MaxHeaderBytes: http.DefaultMaxHeaderBytes}
	run, err := localserver.New(ctx, localserver.Config{Server: server, Port: homePreviewPort,
		Listen: func() (net.Listener, error) { return net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", homePreviewPort)) },
		Retry:  100 * time.Millisecond, Reject: localingress.Reject})
	if err != nil {
		return err
	}
	defer func() {
		run.RequestStop()
		stop, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if cleanup := run.Shutdown(stop); cleanup != nil {
			result = errors.Join(result, cleanup)
		}
	}()
	if err := run.Start(); err != nil {
		return errors.New("Home preview could not bind 127.0.0.1:43881; close the previous preview console or resolve the occupied port")
	}
	url, err := homePreviewURL(authority)
	if err != nil {
		return err
	}
	log.Println("[Home preview] http://127.0.0.1:43881/p8.html — presentation only; resource data unavailable. Ctrl+C stops this preview.")
	// The one-use fragment is delivered only to the existing trusted launcher.
	// Never print it, persist it or issue anonymous HTTP attachment credentials.
	LaunchStandaloneWindow(url)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-run.ServeDone():
		if err := ctx.Err(); err != nil {
			return err
		}
		return localserver.ErrStopped
	}
}
