//go:build windows

package adapterhost

import (
	"errors"
	"net/http"
	"sync"

	"nearmitra-windows-app/core/storage/localfile"
	"nearmitra-windows-app/platform/windows/config"
	"nearmitra-windows-app/runtime/extensions"
)

// This is the shared standalone host's composition root, separate from the
// desktop access record and from legacy constructor/test adapters.
func newHostedAdapter(path string, definition extensions.AdapterDefinition, counts func(extensions.SimulatorCounts)) (*extensions.AdapterServer, error) {
	return extensions.NewAdapterServerWithIdentityStore(path, definition, counts, func(path string) (localfile.Store, error) {
		if err := config.PrepareLocalFileParent(path, 0700); err != nil {
			return nil, err
		}
		return config.NewBoundedLocalFileStore(path, extensions.IdentityMaxBytes), nil
	})
}

func checkHostedIdentityStorage(server *extensions.AdapterServer) error {
	if server.IdentityStorageWarning() != "" {
		return errors.New("Adapter identity/access was saved, but storage cleanup requires review; refusing startup before listening")
	}
	return nil
}

type identityWarningSource interface {
	http.Handler
	IdentityStorageWarning() string
}

// Report at most one static notice outside AdapterServer's request mutex.
// No poller, queue, provider request or protocol field is introduced.
func withIdentityStorageNotice(server identityWarningSource, report func(string)) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		server.ServeHTTP(w, r)
		if notice := server.IdentityStorageWarning(); notice != "" && report != nil {
			once.Do(func() { report(notice) })
		}
	})
}
