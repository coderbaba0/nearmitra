package audioipc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

func uiBootstrapPipePath(sid string) string { return `\\.\pipe\NearMitra.UIBootstrap.v1.` + sid }

// ListenUIBootstrap reuses the local-only, protected current-user DACL of the
// snapshot pipes. The callback runs only when a client explicitly attaches.
// Possession authorizes the current Windows user, not a trusted application
// identity; other processes running as that same user remain in this boundary.
func ListenUIBootstrap(bootstrap func() UIBootstrap) (net.Listener, error) {
	return ListenUIBootstrapContext(context.Background(), bootstrap)
}

func ListenUIBootstrapContext(ctx context.Context, bootstrap func() UIBootstrap) (net.Listener, error) {
	if err := snapshotListenerContextError(ctx); err != nil {
		return nil, err
	}
	sid, err := identity()
	if err != nil {
		return nil, err
	}
	return listenUIBootstrapAtContext(ctx, uiBootstrapPipePath(sid), sid, bootstrap)
}

func listenUIBootstrapAt(path, sid string, bootstrap func() UIBootstrap) (net.Listener, error) {
	return listenUIBootstrapAtContext(context.Background(), path, sid, bootstrap)
}

func listenUIBootstrapAtContext(ctx context.Context, path, sid string, bootstrap func() UIBootstrap) (net.Listener, error) {
	if bootstrap == nil {
		return nil, fmt.Errorf("UI bootstrap provider is unavailable")
	}
	return listenJSONAtContext(ctx, path, sid, func() any {
		value := bootstrap()
		if !validUIBootstrap(value, time.Now()) {
			return unavailableUIBootstrap("The desktop UI attachment is unavailable or invalid.")
		}
		return value
	})
}

// ReadUIBootstrap does not start the desktop. It verifies the actual pipe owner
// before accepting a bounded versioned response, using the existing two-second
// IPC timeout and current user's SID-scoped pipe name.
func ReadUIBootstrap(ctx context.Context) UIBootstrap {
	sid, err := identity()
	if err != nil {
		return unavailableUIBootstrap("The current Windows user could not be identified.")
	}
	return readUIBootstrapAt(ctx, uiBootstrapPipePath(sid), sid)
}

func readUIBootstrapAt(ctx context.Context, path, sid string) UIBootstrap {
	data, reason := readJSONAt(ctx, path, sid, maximumSnapshot)
	if reason != "" {
		return unavailableUIBootstrap(reason)
	}
	var result UIBootstrap
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&result) != nil {
		return unavailableUIBootstrap("The desktop returned an invalid or unsupported UI attachment.")
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF || !validUIBootstrap(result, time.Now()) {
		return unavailableUIBootstrap("The desktop returned an invalid or unsupported UI attachment.")
	}
	return result
}
